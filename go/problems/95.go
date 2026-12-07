package problems

func generateTreesHelper(i, j int) []*TreeNode {
	var res []*TreeNode
	m := i
	for m < j {
		l := generateTreesHelper(i, m)
		r := generateTreesHelper(m+1, j)

		switch {
		case len(l) == 0 && len(r) == 0:
			res = append(res, &TreeNode{Val: m})
		case len(l) > 0 && len(r) == 0:
			for _, w := range l {
				res = append(res, &TreeNode{
					Val:  m,
					Left: w,
				})
			}
		case len(l) == 0 && len(r) > 0:
			for _, w := range r {
				res = append(res, &TreeNode{
					Val:   m,
					Right: w,
				})

			}
		default:
			for _, x := range l {
				for _, y := range r {
					res = append(res, &TreeNode{
						Val:   m,
						Left:  x,
						Right: y,
					})
				}
			}
		}

		m++
	}

	return res
}

func generateTrees(n int) []*TreeNode {
	return generateTreesHelper(1, n+1)
}
