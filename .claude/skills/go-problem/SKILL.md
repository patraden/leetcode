---
name: go-problem
description: Scaffold a Go LeetCode problem package with a stub solution and a table test built from the examples.
disable-model-invocation: true
---

# go-problem

Creates `go/problems/pNNNN/` for one LeetCode problem. The Go module root is `go/`.

## Steps

1. Get the problem number and the LeetCode Go code template. Take them from the arguments. Ask for what is missing.
2. Set `PKG` to `p` plus the number padded to 4 digits: 92 → `p0092`. If `go/problems/PKG/` exists, stop and tell the user.
3. Write `go/problems/PKG/solution.go` per **Solution stub**.
4. If the template uses a node type, write `go/problems/PKG/types.go` per **Node types**.
5. Ask the user to paste the examples as the problem page shows them ("Input: … Output: …"), or to type `skip`. Wait for the answer.
6. Write `go/problems/PKG/solution_test.go` per **Test**. Each pasted example becomes one row, named `example 1`, `example 2`, ….
7. From `go/`, run `gofmt -l ./problems/PKG/`, `go vet ./problems/PKG/` and `go test ./problems/PKG/`.
   Done when gofmt lists no files, vet is clean, and the test compiles. A test that fails against the stub is the expected result.
8. Report the created file paths and the test result. Leave git untouched.

## Solution stub

- First line: `package PKG`. After it, the template exactly as given, comment block included.
- Fill each empty body with one `return` of the zero value: `0`, `false`, `""`, `nil`. Struct return types get `T{}`.
- Design problems (a struct, `Constructor`, methods): keep the struct empty, `Constructor` returns `T{}`, each method returns its zero value.
- Keep LeetCode's names: `Constructor`, `this` receivers, unexported functions. The file must paste back into LeetCode unchanged.

## Node types

`types.go` holds aliases, so the solution uses LeetCode's unqualified names:

```go
package PKG

import "leetcode/datastructures/linkedlist"

type ListNode = linkedlist.ListNode
```

| Template type | Alias |
|---|---|
| `ListNode` | `linkedlist.ListNode` |
| `TreeNode` | `binarytree.TreeNode` |
| `Node` with `Val`, `Left`, `Right`, `Next` | `binarytree.NodeR` |

For any other type in the template's comment block, define the struct in `types.go` as the comment shows it.

## Test

Package `PKG`, so the test calls the unexported solution. Shape:

```go
package p3983

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCanMakeSubsequence(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		s    string
		t    string
		want bool
	}{
		{
			name: "example 1",
			s:    "abc",
			t:    "ac",
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := canMakeSubsequence(tt.s, tt.t)
			require.Equal(t, tt.want, got)
		})
	}
}
```

- Test name: `Test` plus the function name with its first letter in upper case.
- One field per parameter, same name and Go type as the signature. A parameter named `name` or `want` gets the field `inName` or `inWant`.
- Write every row as a multi-line block with one field per line, also for short rows.
- On `skip`, leave the table with zero rows.
- Write each example value as a Go literal of the parameter's type: `[[1,2],[3]]` → `[][]int{{1, 2}, {3}}`, `[["a"]]` in a `[][]byte` → `[][]byte{{'a'}}`.

Pick the input conversion and the check from the types:

| Case | Field type | Call or check |
|---|---|---|
| `ListNode` parameter | `[]int` | `linkedlist.ArrayToList(tt.head)` |
| `TreeNode` parameter | `string`, the LeetCode literal `"[1,null,2]"` | `binarytree.Parse(tt.root)` |
| `ListNode` result | `want []int`, empty list `[]int{}` | `require.Equal(t, tt.want, linkedlist.ListToArray(got))` |
| `TreeNode` result | `want string` | `require.Equal(t, tt.want, binarytree.Format(got))` |
| `float64` result | `want float64` | `require.InDelta(t, tt.want, got, 1e-5)` |
| Statement says "in any order" | as the result | `require.ElementsMatch(t, tt.want, got)` |
| No return value, argument changed in place | `want` of the argument's type | check the changed argument after the call |
| Any other result | as the result | `require.Equal(t, tt.want, got)` |

If the statement accepts several valid answers, ask the user how to check the result.

Design problems: one test function per example. Call `Constructor`, then each operation in order. After each call with a non-null expected output, `require.Equal` the result.
