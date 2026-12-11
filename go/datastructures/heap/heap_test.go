package heap

import (
	"math/rand"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"
)

func drain[T any](h *Heap[T]) []T {
	var out []T
	for h.Len() > 0 {
		x, _ := h.Pop()
		out = append(out, x)
	}
	return out
}

func TestHeapMinOrder(t *testing.T) {
	t.Parallel()

	r := rand.New(rand.NewSource(1))
	h := New(func(a, b int) bool { return a < b })
	want := make([]int, 200)
	for i := range want {
		want[i] = r.Intn(50)
		h.Push(want[i])
	}
	sort.Ints(want)

	require.Equal(t, want, drain(h))
}

func TestHeapMaxWithTieBreak(t *testing.T) {
	t.Parallel()

	type food struct {
		name   string
		rating int
	}
	h := New(func(a, b food) bool {
		if a.rating == b.rating {
			return a.name < b.name
		}
		return a.rating > b.rating
	})
	h.Push(food{"miso", 5})
	h.Push(food{"sushi", 20})
	h.Push(food{"ramen", 20})

	top, ok := h.Peek()
	require.True(t, ok)
	require.Equal(t, food{"ramen", 20}, top)
	require.Equal(t, []food{{"ramen", 20}, {"sushi", 20}, {"miso", 5}}, drain(h))
}

func TestHeapEmpty(t *testing.T) {
	t.Parallel()

	h := New(func(a, b int) bool { return a < b })

	_, ok := h.Peek()
	require.False(t, ok)
	_, ok = h.Pop()
	require.False(t, ok)
}
