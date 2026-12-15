package p1201

func gcd(a, b int) int {
	if b > a {
		a, b = b, a
	}

	for a%b > 0 {
		a, b = b, a%b
	}

	return b
}

func gcf(a, b int) int {
	return a * b / gcd(a, b)
}

func uglies(k, a, b, c int) int {
	res := 0
	res += k / a
	res += k / b
	res += k / c
	res -= k / gcf(a, b)
	res -= k / gcf(a, c)
	res -= k / gcf(b, c)
	res += k / gcf(a, gcf(b, c))
	return res
}

func nthUglyNumber(n int, a int, b int, c int) int {
	l := 0
	r := max(a, b, c) * n
	for l < r {
		m := (l + r) / 2
		if uglies(m, a, b, c) >= n {
			r = m
		} else {
			l = m + 1
		}
	}

	return l
}
