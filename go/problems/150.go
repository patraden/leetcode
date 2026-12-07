package problems

import (
	"strconv"
)

func evalRPN(tokens []string) int {
	stack := []int{}

	for _, s := range tokens {

		if s != "+" && s != "-" && s != "*" && s != "/" {
			d, _ := strconv.Atoi(s)
			stack = append(stack, d)
		} else if len(stack) > 1 {
			e1 := stack[len(stack)-1]
			e2 := stack[len(stack)-2]
			stack = stack[:len(stack)-2]

			switch s {
			case "+":
				stack = append(stack, e2+e1)
			case "-":
				stack = append(stack, e2-e1)
			case "*":
				stack = append(stack, e2*e1)
			case "/":
				stack = append(stack, e2/e1)
			}
		}
	}

	if len(stack) == 1 {
		return stack[0]
	}

	return 0
}
