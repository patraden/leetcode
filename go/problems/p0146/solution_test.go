package p0146

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type cacheOp struct {
	op  string
	key int
	val int
}

func runCacheOps(t *testing.T, cache *LRUCache, ops []cacheOp) {
	t.Helper()

	for _, o := range ops {
		switch o.op {
		case "put":
			cache.Put(o.key, o.val)
		case "get":
			require.Equal(t, o.val, cache.Get(o.key))
		}
	}
}

func TestLRUCache_HappyPath(t *testing.T) {
	t.Parallel()

	cache := Constructor(2)
	runCacheOps(t, &cache, []cacheOp{
		{"put", 1, 1},
		{"put", 2, 2},
		{"get", 1, 1},
		{"put", 3, 3},
		{"get", 2, -1},
		{"put", 4, 4},
		{"get", 1, -1},
		{"get", 3, 3},
		{"get", 4, 4},
	})
}

func TestLRUCache_CapacityOne(t *testing.T) {
	t.Parallel()

	cache := Constructor(1)
	runCacheOps(t, &cache, []cacheOp{
		{"put", 1, 1},
		{"put", 2, 2},
		{"get", 1, -1},
		{"put", 3, 3},
		{"get", 2, -1},
		{"get", 3, 3},
	})

	require.Equal(t, 3, cache.lru.v)
	require.Equal(t, 3, cache.mru.v)
}
