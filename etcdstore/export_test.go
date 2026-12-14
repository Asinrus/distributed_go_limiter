package etcdstore

import (
	"github.com/asinrus/distributed_go_limiter/core"
	clientv3 "go.etcd.io/etcd/client/v3"
)

// NewTestStore hands the unexported store to the external test package, so
// AC-52 can assert on it directly without widening the public API.
func NewTestStore(cli *clientv3.Client) core.CASStore {
	return newStore(cli, "")
}
