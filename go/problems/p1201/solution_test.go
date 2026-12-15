package p1201

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNthUglyNumber(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		n    int
		a    int
		b    int
		c    int
		want int
	}{
		{
			name: "example 1",
			n:    3,
			a:    2,
			b:    3,
			c:    5,
			want: 4,
		},
		{
			name: "example 2",
			n:    4,
			a:    2,
			b:    3,
			c:    4,
			want: 6,
		},
		{
			name: "example 3",
			n:    5,
			a:    2,
			b:    11,
			c:    13,
			want: 10,
		},
		{
			name: "example 4",
			n:    5,
			a:    2,
			b:    3,
			c:    3,
			want: 8,
		},
		{
			name: "example 5",
			n:    6,
			a:    2,
			b:    1,
			c:    3,
			want: 6,
		},
		{
			name: "example 6",
			n:    25,
			a:    2,
			b:    4,
			c:    7,
			want: 44,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := nthUglyNumber(tt.n, tt.a, tt.b, tt.c)
			require.Equal(t, tt.want, got)
		})
	}
}
