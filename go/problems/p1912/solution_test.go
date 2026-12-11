package p1912

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func countUnrented(mrs MovieRentingSystem) int {
	total := 0
	for _, q := range mrs.unrented {
		total += q.Len()
	}

	return total
}

func TestMovieRentingSystem(t *testing.T) {
	t.Parallel()

	entries := [][]int{
		{0, 1, 5},
		{0, 2, 6},
		{0, 3, 7},
		{1, 1, 4},
		{1, 2, 7},
		{2, 1, 5},
	}

	mrs := Constructor(3, entries)
	require.Equal(t, 6, countUnrented(mrs))
	require.Equal(t, 0, mrs.rented.Len())

	require.Equal(t, []int{1, 0, 2}, mrs.Search(1))

	mrs.Rent(0, 1)
	mrs.Rent(1, 2)
	require.Equal(t, 2, mrs.rented.Len())
	require.Equal(t, 4, countUnrented(mrs))

	require.Equal(t, [][]int{{0, 1}, {1, 2}}, mrs.Report())

	mrs.Drop(1, 2)
	require.Equal(t, 1, mrs.rented.Len())
	require.Equal(t, 5, countUnrented(mrs))

	require.Equal(t, []int{0, 1}, mrs.Search(2))
}
