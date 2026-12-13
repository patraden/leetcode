package p1844

import (
	"strings"
)

func replaceDigits(s string) string {
	var b strings.Builder

	for i := range s {
		if i%2 == 1 {
			b.WriteByte(s[i-1] + s[i] - '0')
		} else {
			b.WriteByte(s[i])
		}
	}

	return b.String()
}
