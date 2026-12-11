package p2749

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMakeTheIntegerZero(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		num1 int
		num2 int
		want int
	}{
		{name: "test 1", num1: 3, num2: -2, want: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := makeTheIntegerZero(tt.num1, tt.num2)
			require.Equal(t, tt.want, got)
		})
	}
}
