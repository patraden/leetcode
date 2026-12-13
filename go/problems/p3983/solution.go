package p3983

func canMakeSubsequence(s string, t string) bool {
	if len(t) < len(s) {
		return false
	}

	if len(s) == 1 {
		return true
	}

	pref := make([]int, len(s))
	suff := make([]int, len(s))
	for i := range len(s) {
		pref[i] = len(t)
		suff[i] = -1
	}

	i, j := 0, 0
	for i < len(s) && j < len(t) {
		if s[i] != t[j] {
			j++
			continue
		}
		pref[i] = j
		i++
		j++
	}

	i, j = len(s)-1, len(t)-1
	for i > -1 && j > -1 {
		if s[i] != t[j] {
			j--
			continue
		}
		suff[i] = j
		i--
		j--
	}

	if pref[len(s)-1] < len(t) || suff[0] > -1 {
		return true
	}

	for i := range len(s) {
		if i == 0 && suff[i+1] > 0 {
			return true
		}
		if i == len(s)-1 && pref[i-1] < len(t)-1 {
			return true
		}
		if i > 0 && i < len(s)-1 && pref[i-1]+1 < suff[i+1] {
			return true
		}
		i++
	}

	return false
}
