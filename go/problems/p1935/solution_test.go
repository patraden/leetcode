package p1935

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCanBeTypedWords(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		text          string
		brokenLetters string
		want          int
	}{
		{name: "Test1", text: "hello world", brokenLetters: "ad", want: 1},
		{name: "Test2", text: "leet code", brokenLetters: "lt", want: 1},
		{name: "Test3", text: "leet code", brokenLetters: "e", want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := canBeTypedWords(tt.text, tt.brokenLetters)
			require.Equal(t, tt.want, got)
		})
	}
}
