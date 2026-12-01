// Command etcd-example rate-limits a net/http handler with the etcd backend.
//
//	docker compose up -d
//	go run .                     # PORT=8081 go run . for a second, concurrent replica
//	curl localhost:8080          # 200 five times, then 429
package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/asinrus/distributed_go_limiter/core"
	"github.com/asinrus/distributed_go_limiter/etcdstore"
	clientv3 "go.etcd.io/etcd/client/v3"
)

func main() {
	endpoints := os.Getenv("ETCD_ENDPOINTS")
	if endpoints == "" {
		endpoints = "localhost:2379"
	}
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   strings.Split(endpoints, ","),
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		log.Fatalf("etcd connect: %v", err)
	}
	defer cli.Close()

	pm := etcdstore.NewProxyManager(cli, etcdstore.WithTTL(time.Hour))

	// One token back every 12s, so the limit is reachable by hand.
	limit := core.NewConfig(core.NewBandwidth(5).RefillGreedy(5, time.Minute))

	http.HandleFunc("/", limitHandler(pm, limit))

	listenAddr := ":8080"
	if p := os.Getenv("PORT"); p != "" {
		listenAddr = ":" + p
	}
	log.Println("listening on " + listenAddr)
	log.Fatal(http.ListenAndServe(listenAddr, nil))
}

// clientKey strips the port from RemoteAddr. Every TCP connection gets a
// different ephemeral port, so keying on RemoteAddr as-is would put every
// request in its own bucket and the limit would never trigger.
func clientKey(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// limitHandler consumes one token per request, answering 429 with Retry-After
// when the bucket is empty and 503 when the store fails (fail closed; fail open
// is equally defensible and endpoint-dependent).
func limitHandler(pm *core.ProxyManager, limit core.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := clientKey(r)
		b, err := pm.Bucket(key, limit)
		if err != nil {
			// The error text carries the bucket key (the client IP): log it, don't send it.
			log.Printf("bucket %q: %v", key, err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		probe, err := b.TryConsumeAndReturnRemaining(r.Context(), 1)
		if err != nil {
			log.Printf("consume %q: %v", key, err)
			http.Error(w, "rate limiter unavailable", http.StatusServiceUnavailable)
			return
		}
		if !probe.Consumed {
			w.Header().Set("Retry-After", strconv.FormatInt(retryAfterSeconds(probe.NanosToWaitForRefill), 10))
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}

		fmt.Fprintln(w, "ok")
	}
}

// retryAfterSeconds rounds nanos up to whole seconds, never below 1: a
// rejection must not tell the client to retry immediately.
func retryAfterSeconds(nanos int64) int64 {
	return max(1, (nanos+int64(time.Second)-1)/int64(time.Second))
}
