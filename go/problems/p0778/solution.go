package p0778

import "fmt"

func swimInWater(grid [][]int) int {
	n, m := len(grid), len(grid[0])
	if n == 1 && m == 1 {
		return 0
	}

	visited := make([][]int, n)
	for i := range visited {
		visited[i] = make([]int, m)
	}

	generation := 0
	bfs := func(target int) bool {
		if grid[0][0] > target {
			return false
		}

		generation++

		q := NewQueue(n * m)
		q.Push([]int{0, 0})
		visited[0][0] = generation

		for !q.IsEmpty() {
			u := q.Pop()
			i, j := u[0], u[1]
			if i == n-1 && j == m-1 {
				return true
			}

			for _, d := range [][]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
				ic, jc := i+d[0], j+d[1]
				if ic >= 0 && ic < n && jc >= 0 && jc < m && visited[ic][jc] < generation && grid[ic][jc] <= target {
					q.Push([]int{ic, jc})
					visited[ic][jc] = generation
				}
			}
		}

		return false
	}

	l, r := 0, 2500
	for l < r {
		m := (l + r) / 2
		if bfs(m) {
			r = m
		} else {
			l = m + 1
		}
	}

	return r
}

type Queue struct {
	queue [][]int
	head  int
	tail  int
	maxN  int
	size  int
}

func NewQueue(n int) *Queue {
	return &Queue{
		queue: make([][]int, n),
		head:  0,
		tail:  0,
		maxN:  n,
		size:  0,
	}
}

func (q *Queue) IsEmpty() bool {
	return q.size == 0
}

func (q *Queue) Push(x []int) error {

	if q.size == q.maxN {
		return fmt.Errorf("queue is out of capacity %v", q.maxN)
	}

	q.queue[q.tail] = x
	q.tail = (q.tail + 1) % q.maxN
	q.size += 1
	return nil

}

func (q *Queue) Pop() []int {
	if q.IsEmpty() {
		return nil
	}
	x := q.queue[q.head]
	q.queue[q.head] = nil
	q.head = (q.head + 1) % q.maxN
	q.size -= 1
	return x
}
