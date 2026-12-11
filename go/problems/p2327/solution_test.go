package p2327

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPeopleAwareOfSecret(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		n      int
		delay  int
		forget int
		want   int
	}{
		{name: "test 1", n: 6, delay: 2, forget: 4, want: 5},
		{name: "test 2", n: 4, delay: 1, forget: 3, want: 6},
		{name: "test 3", n: 6, delay: 1, forget: 2, want: 2},
		{name: "test 4", n: 684, delay: 18, forget: 496, want: 653668527},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := peopleAwareOfSecret(tt.n, tt.delay, tt.forget)
			require.Equal(t, tt.want, got)
		})
	}
}
