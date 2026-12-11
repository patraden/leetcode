package disjointunion

// Weighted keeps ratios between keys in the same set, as in LeetCode 399.
type Weighted[K comparable] struct {
	parent map[K]K
	weight map[K]float64
}

func NewWeighted[K comparable]() *Weighted[K] {
	return &Weighted[K]{
		parent: map[K]K{},
		weight: map[K]float64{},
	}
}

func (d *Weighted[K]) Add(k K) {
	if _, ok := d.parent[k]; !ok {
		d.parent[k] = k
		d.weight[k] = 1
	}
}

// Find returns the root of k and the ratio k / root.
func (d *Weighted[K]) Find(k K) (K, float64, bool) {
	if _, ok := d.parent[k]; !ok {
		return k, 0, false
	}

	var path []K
	root := k
	for d.parent[root] != root {
		path = append(path, root)
		root = d.parent[root]
	}

	w := 1.0
	for i := len(path) - 1; i >= 0; i-- {
		w *= d.weight[path[i]]
		d.parent[path[i]] = root
		d.weight[path[i]] = w
	}

	return root, d.weight[k], true
}

// Union records a / b = w.
func (d *Weighted[K]) Union(a, b K, w float64) {
	d.Add(a)
	d.Add(b)
	ra, wa, _ := d.Find(a)
	rb, wb, _ := d.Find(b)
	if ra == rb {
		return
	}

	d.parent[ra] = rb
	d.weight[ra] = w * wb / wa
}

// Ratio returns a / b, or false when a and b are not in the same set.
func (d *Weighted[K]) Ratio(a, b K) (float64, bool) {
	ra, wa, okA := d.Find(a)
	rb, wb, okB := d.Find(b)
	if !okA || !okB || ra != rb {
		return 0, false
	}

	return wa / wb, true
}
