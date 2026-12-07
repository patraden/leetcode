package problems

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEvalRPN(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		tokens   []string
		expected int
	}{
		{
			"test case 1",
			[]string{"2", "1", "+", "3", "*"},
			9,
		},
		{
			"test case 2",
			[]string{"4", "13", "5", "/", "+"},
			6,
		},
		{
			"test case 3",
			[]string{"10", "6", "9", "3", "+", "-11", "*", "/", "*", "17", "+", "5", "+"},
			22,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			res := evalRPN(tc.tokens)
			require.Equal(t, tc.expected, res)
		})
	}
}
