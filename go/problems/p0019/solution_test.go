package p0019

import (
	"testing"

	"github.com/stretchr/testify/require"

	"leetcode/datastructures/linkedlist"
)

func TestRemoveNthFromEnd(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		head []int
		n    int
		want []int
	}{
		{name: "test 1", head: []int{1, 2, 3, 4, 5}, n: 2, want: []int{1, 2, 3, 5}},
		{name: "test 2", head: []int{1}, n: 1, want: []int{}},
		{name: "test 3", head: []int{1, 2, 3, 4, 5}, n: 5, want: []int{2, 3, 4, 5}},
		{name: "test 4", head: []int{1, 2, 3, 4, 5}, n: 3, want: []int{1, 2, 4, 5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := removeNthFromEnd(linkedlist.ArrayToList(tt.head), tt.n)
			require.Equal(t, tt.want, linkedlist.ListToArray(got))
		})
	}
}
