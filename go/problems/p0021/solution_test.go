package p0021

import (
	"testing"

	"github.com/stretchr/testify/require"

	"leetcode/datastructures/linkedlist"
)

func TestMergeTwoLists(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		list1 []int
		list2 []int
		want  []int
	}{
		{name: "case 1", list1: []int{4, 5, 5}, list2: []int{1, 3, 4}, want: []int{1, 3, 4, 4, 5, 5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := mergeTwoLists(linkedlist.ArrayToList(tt.list1), linkedlist.ArrayToList(tt.list2))
			require.Equal(t, tt.want, linkedlist.ListToArray(got))
		})
	}
}
