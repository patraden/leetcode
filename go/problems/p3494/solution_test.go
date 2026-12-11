package p3494

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMinTime(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		skill []int
		mana  []int
		want  int64
	}{
		{name: "test 1", skill: []int{1, 5, 2, 4}, mana: []int{5, 1, 4, 2}, want: 110},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := minTime(tt.skill, tt.mana)
			require.Equal(t, tt.want, got)
		})
	}
}
