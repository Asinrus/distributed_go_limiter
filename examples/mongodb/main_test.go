package main

import (
	"bytes"
	"context"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/asinrus/distributed_go_limiter/core"
	"github.com/asinrus/distributed_go_limiter/mongostore"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func unreachableManager(t *testing.T) *core.ProxyManager {
	client, err := mongo.Connect(context.Background(), options.Client().
		ApplyURI("mongodb://127.0.0.1:1").SetServerSelectionTimeout(300*time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Disconnect(context.Background()) })
	return mongostore.NewProxyManager(client.Database("limiter").Collection("bucket"))
}

func TestAC66_RetryAfterRoundsUp(t *testing.T) {
	for _, c := range []struct {
		nanos, want int64
	}{
		{int64(12 * time.Second), 12},
		{int64(11*time.Second + 1), 12},
		{int64(500 * time.Millisecond), 1},
		{1, 1},
		{0, 1},
	} {
		if got := retryAfterSeconds(c.nanos); got != c.want {
			t.Errorf("retryAfterSeconds(%d) = %d, want %d", c.nanos, got, c.want)
		}
	}
}

func TestAC66_RejectionCarriesRetryAfter(t *testing.T) {
	h := limitHandler(core.NewInMemoryProxyManager(), core.NewConfig(core.NewBandwidth(1).RefillGreedy(1, time.Minute)))
	do := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/", nil)
		req.RemoteAddr = "203.0.113.7:4321"
		rec := httptest.NewRecorder()
		h(rec, req)
		return rec
	}
	if rec := do(); rec.Code != http.StatusOK {
		t.Fatalf("first request: %d, want 200", rec.Code)
	}
	rec := do()
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("second request: %d, want 429", rec.Code)
	}
	if n, err := strconv.Atoi(rec.Header().Get("Retry-After")); err != nil || n < 1 || n > 60 {
		t.Errorf("Retry-After = %q, want an integer in [1,60]", rec.Header().Get("Retry-After"))
	}
}

func TestAC65_StoreFailureBodyIsFixed(t *testing.T) {
	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)

	pm := unreachableManager(t)
	h := limitHandler(pm, core.NewConfig(core.NewBandwidth(5).RefillGreedy(5, time.Minute)))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req := httptest.NewRequest("GET", "/", nil).WithContext(ctx)
	req.RemoteAddr = "203.0.113.7:4321"
	rec := httptest.NewRecorder()
	h(rec, req)

	if rec.Code != http.StatusServiceUnavailable && rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d, want 503 or 500", rec.Code)
	}
	body := rec.Body.String()
	if strings.Contains(body, "203.0.113.7") || strings.Contains(body, "127.0.0.1") || strings.Contains(body, "core:") {
		t.Errorf("body leaks internals: %q", body)
	}
	if !strings.Contains(logs.String(), "203.0.113.7") {
		t.Errorf("error not logged: %q", logs.String())
	}
}
