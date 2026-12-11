package pgstore_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/asinrus/distributed_go_limiter/core"
	"github.com/asinrus/distributed_go_limiter/pgstore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAC60_ConcurrentFirstWritesOnFreshKeysAllComplete(t *testing.T) {
	pool := startPostgres(t)
	ctx := context.Background()
	pm := pgstore.NewProxyManager(pool)
	cfg := core.NewConfig(core.NewBandwidth(100).RefillGreedy(1, time.Hour))
	// 20 keys make a lost create race near-certain; a single key does not reliably produce one, so the test would not fail at 1 attempt.
	const keys, n = 20, 50
	for k := 0; k < keys; k++ {
		b, err := pm.Bucket(fmt.Sprintf("ac60-fresh-key-%d", k), cfg)
		require.NoError(t, err)

		start := make(chan struct{})
		oks := make([]bool, n)
		errs := make([]error, n)
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				oks[i], errs[i] = b.TryConsume(ctx, 1)
			}()
		}
		close(start)
		wg.Wait()

		for i := 0; i < n; i++ {
			assert.NoError(t, errs[i], "key %d call %d", k, i)
			assert.True(t, oks[i], "key %d call %d", k, i)
		}
		av, err := b.AvailableTokens(ctx)
		require.NoError(t, err)
		assert.Equal(t, int64(50), av, "key %d", k)
	}
}
