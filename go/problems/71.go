package problems

import (
	"strings"
)

func simplifyPath(path string) string {
	tokens := strings.Split(path, "/")
	stack := []string{}
	for _, tok := range tokens {
		switch tok {
		case ".", "":
		case "..":
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		default:
			stack = append(stack, tok)
		}
	}

	if len(stack) == 0 {
		return "/"
	}

	var b strings.Builder
	for _, t := range stack {
		b.WriteString("/")
		b.WriteString(t)
	}

	return b.String()
}
