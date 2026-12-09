package problems

func matchReplacement(s string, sub string, mappings [][]byte) bool {

	m := make(map[byte]map[byte]any, 128)
	for _, p := range mappings {
		v, w := p[0], p[1]
		if _, ok := m[v]; !ok {
			b := make(map[byte]any)
			m[v] = b
		}
		m[v][w] = struct{}{}
	}

	for i := 0; i < len(s)-len(sub)+1; i++ {
		match := true
		for j := range sub {
			w := sub[j]
			v := s[i+j]

			if v == w {
				continue
			}

			if _, ok := m[w]; ok {
				if _, ok := m[w][v]; ok {
					continue
				}
			}

			match = false
			break
		}

		if match {
			return true
		}
	}

	return false
}
