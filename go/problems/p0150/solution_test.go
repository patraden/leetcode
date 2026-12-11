package p0150

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEvalRPN(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		tokens []string
		want   int
	}{
		{name: "test case 1", tokens: []string{"2", "1", "+", "3", "*"}, want: 9},
		{name: "test case 2", tokens: []string{"4", "13", "5", "/", "+"}, want: 6},
		{
			name:   "test case 3",
			tokens: []string{"10", "6", "9", "3", "+", "-11", "*", "/", "*", "17", "+", "5", "+"},
			want:   22,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := evalRPN(tt.tokens)
			require.Equal(t, tt.want, got)
		})
	}
}
