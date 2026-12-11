package p2353

import (
	"container/heap"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFoodRatings(t *testing.T) {
	t.Parallel()

	foods := []string{"kimchi", "miso", "sushi", "moussaka", "ramen", "bulgogi"}
	cuisines := []string{"korean", "japanese", "japanese", "greek", "japanese", "korean"}
	ratings := []int{9, 12, 8, 15, 14, 7}

	fr := Constructor(foods, cuisines, ratings)

	require.Equal(t, "kimchi", fr.HighestRated("korean"))
	require.Equal(t, "ramen", fr.HighestRated("japanese"))
	fr.ChangeRating("sushi", 16)
	require.Equal(t, "sushi", fr.HighestRated("japanese"))
	fr.ChangeRating("ramen", 16)
	require.Equal(t, "ramen", fr.HighestRated("japanese"))
}

func TestPriorityQueue_PushPop(t *testing.T) {
	t.Parallel()

	pq := &PriorityQueue{}
	heap.Init(pq)

	pItem, ok := pq.Pop().(*Item)
	require.False(t, ok)
	require.Nil(t, pItem)

	item := NewItem("miso", 10)
	heap.Push(pq, item)

	pItem, ok = heap.Pop(pq).(*Item)
	require.True(t, ok)

	require.Equal(t, item.priority, pItem.priority)
	require.Equal(t, -1, pItem.index)
	require.Equal(t, "miso", pItem.name)
}

func TestPriorityQueue_PushMultiplePopFirst(t *testing.T) {
	t.Parallel()

	pq := &PriorityQueue{}
	heap.Init(pq)

	item1 := NewItem("miso", 5)
	item2 := NewItem("ramen", 20)
	item3 := NewItem("sushi", 20)

	heap.Push(pq, item1)
	heap.Push(pq, item2)
	heap.Push(pq, item3)

	pItem, ok := heap.Pop(pq).(*Item)
	require.True(t, ok)

	require.Equal(t, item2.priority, pItem.priority)
	require.Equal(t, item2.name, pItem.name)
	require.Equal(t, -1, pItem.index)
}

func TestPriorityQueue_UpdateFix(t *testing.T) {
	t.Parallel()

	pq := &PriorityQueue{}
	heap.Init(pq)

	item1 := NewItem("miso", 5)
	item2 := NewItem("ramen", 20)
	item3 := NewItem("sushi", 20)

	heap.Push(pq, item1)
	heap.Push(pq, item2)
	heap.Push(pq, item3)

	item3.Set(30)
	heap.Fix(pq, item3.index)

	pItem, ok := heap.Pop(pq).(*Item)
	require.True(t, ok)

	require.Equal(t, item3.priority, pItem.priority)
	require.Equal(t, item3.name, pItem.name)
	require.Equal(t, -1, pItem.index)
}
