package redisstore

import (
	"github.com/asinrus/distributed_go_limiter/core"
	"github.com/redis/go-redis/v9"
)

// NewTestStore hands the unexported store to the external test package, so
// AC-52 can assert on it directly without widening the public API.
func NewTestStore(rdb redis.Cmdable) core.CASStore { return newStore(rdb, "") }
