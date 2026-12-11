package p0071

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSimplifyPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		path string
		want string
	}{
		{name: "TestCase1", path: "/home/", want: "/home"},
		{name: "TestCase2", path: "/home//foo/", want: "/home/foo"},
		{name: "TestCase3", path: "/home/user/Documents/../Pictures", want: "/home/user/Pictures"},
		{name: "TestCase4", path: "/../", want: "/"},
		{name: "TestCase5", path: "/.../a/../b/c/../d/./", want: "/.../b/d"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := simplifyPath(tt.path)
			require.Equal(t, tt.want, got)
		})
	}
}
