package disjointunion

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWeightedRatio(t *testing.T) {
	t.Parallel()

	d := NewWeighted[string]()
	d.Union("a", "b", 2)
	d.Union("b", "c", 3)
	d.Union("x", "y", 4)
	d.Union("y", "c", 0.5)

	tests := []struct {
		name string
		a    string
		b    string
		want float64
		ok   bool
	}{
		{name: "chain", a: "a", b: "c", want: 6, ok: true},
		{name: "inverse", a: "b", b: "a", want: 0.5, ok: true},
		{name: "self", a: "a", b: "a", want: 1, ok: true},
		{name: "merged sets", a: "a", b: "x", want: 3, ok: true},
		{name: "unknown key", a: "a", b: "e", ok: false},
		{name: "unknown self", a: "e", b: "e", ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := d.Ratio(tt.a, tt.b)
			require.Equal(t, tt.ok, ok)
			require.InDelta(t, tt.want, got, 1e-9)
		})
	}
}
