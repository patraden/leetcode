# Go solutions

## Layout

```
problems/pNNNN/        one package per problem, NNNN padded to 4 digits
  solution.go          paste-ready: LeetCode names and signatures, imports only the standard library
  solution_test.go     table test, same package
  types.go             aliases for LeetCode node types, only when the signature uses one
datastructures/        LeetCode node types, test helpers, reference implementations
```

## Rules

- `solution.go` imports nothing from `leetcode/...`. `golangci-lint` (depguard) fails on such an import.
- Node types come from `types.go`: `type ListNode = linkedlist.ListNode`, so the signature stays LeetCode's.
- A helper or data structure the solution needs lives in `solution.go`. Copy it from `datastructures/` or insert it with a snippet from `.vscode/go.code-snippets`.
- Use builtin `min`/`max` and `slices` before writing a helper.

## Tests

- Table-driven, `t.Parallel()` at both levels, checks with `require`.
- Trees as LeetCode literals: `binarytree.Parse("[1,null,2]")`, `binarytree.Format(got)`.
- Lists as slices: `linkedlist.ArrayToList`, `linkedlist.ListToArray`.

## Workflow

- `/go-problem <number>` with the LeetCode template scaffolds the package and the test.
- `go test ./problems/pNNNN/` runs one problem.
