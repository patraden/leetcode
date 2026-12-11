package queue

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestQueueFIFO(t *testing.T) {
	t.Parallel()

	q := New[int](3)
	require.True(t, q.IsEmpty())

	q.Push(1)
	q.Push(2)
	q.Push(3)
	require.Equal(t, 3, q.Len())

	for _, want := range []int{1, 2, 3} {
		got, ok := q.Pop()
		require.True(t, ok)
		require.Equal(t, want, got)
	}
	require.True(t, q.IsEmpty())
}

func TestQueuePopEmpty(t *testing.T) {
	t.Parallel()

	q := New[string](0)

	got, ok := q.Pop()
	require.False(t, ok)
	require.Empty(t, got)
}

func TestQueueGrowsAfterWrap(t *testing.T) {
	t.Parallel()

	q := New[int](2)
	q.Push(1)
	q.Push(2)
	_, _ = q.Pop()
	q.Push(3)
	q.Push(4)
	q.Push(5)

	var got []int
	for !q.IsEmpty() {
		x, _ := q.Pop()
		got = append(got, x)
	}
	require.Equal(t, []int{2, 3, 4, 5}, got)
}

func TestQueueGrowsFromZeroCapacity(t *testing.T) {
	t.Parallel()

	q := New[[]int](0)
	q.Push([]int{0, 0})
	q.Push([]int{0, 1})

	got, ok := q.Pop()
	require.True(t, ok)
	require.Equal(t, []int{0, 0}, got)
	require.Equal(t, 1, q.Len())
}
