package p3408

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTaskManager_Empty(t *testing.T) {
	t.Parallel()

	tm := Constructor([][]int{})

	tm.Add(4, 104, 5)
	require.Equal(t, 4, tm.ExecTop())
	require.Equal(t, -1, tm.ExecTop())
}

func TestTaskManager_EditRemove(t *testing.T) {
	t.Parallel()

	tm := Constructor([][]int{
		{1, 101, 10},
		{2, 102, 20},
		{3, 103, 15},
	})

	tm.Add(4, 104, 5)
	tm.Edit(102, 8)
	require.Equal(t, 3, tm.ExecTop())

	tm.Rmv(101)
	tm.Add(5, 105, 15)
	require.Equal(t, 5, tm.ExecTop())
}

func TestTaskManager_InternalState(t *testing.T) {
	t.Parallel()

	tm := Constructor([][]int{
		{10, 10, 50},
		{9, 29, 17},
		{1, 21, 3},
		{7, 17, 6},
	})
	require.Equal(t, 4, tm.pq.Len())
	require.Len(t, tm.tasks, 4)

	require.Equal(t, 10, tm.ExecTop())

	tm.Rmv(29)
	require.Equal(t, 2, tm.pq.Len())
	require.Len(t, tm.tasks, 2)

	tm.Add(4, 10, 7)
	require.Equal(t, 3, tm.pq.Len())
	require.Len(t, tm.tasks, 3)

	require.Equal(t, 4, tm.ExecTop())

	tm.Add(5, 105, 15)
	require.Equal(t, 5, tm.ExecTop())
}
