package problems

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSimplifyPath(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name string
		path string
		want string
	}{
		{"TestCase1", "/home/", "/home"},
		{"TestCase2", "/home//foo/", "/home/foo"},
		{"TestCase3", "/home/user/Documents/../Pictures", "/home/user/Pictures"},
		{"TestCase4", "/../", "/"},
		{"TestCase5", "/.../a/../b/c/../d/./", "/.../b/d"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			res := simplifyPath(tt.path)
			require.Equal(t, tt.want, res)
		})
	}

}
