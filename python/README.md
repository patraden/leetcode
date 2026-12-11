# Python solutions

## Layout

```
problems/pNNNN.py    one file per problem, NNNN padded to 4 digits: solution class + pytest tests
lc/binarytree.py     TreeNode, tree_from, tree_to
lc/linkedlist.py     ListNode, list_from, list_to
misc/                practice code that is not a LeetCode problem
```

## Rules

- `class Solution` (or the design class) pastes into LeetCode as is: LeetCode's class, method names and signatures.
- Node types come from `lc`: `from lc.binarytree import TreeNode`, `from lc.linkedlist import ListNode`. LeetCode predefines them, so the import never reaches the paste.
- A second approach to the same problem is another class in the same file, e.g. `SolutionMemo`, with the same method name.
- Signatures keep LeetCode's `List[...]` and `Optional[...]`.

## Tests

- `@pytest.mark.parametrize` with `assert got == want`, in the problem file below the solution.
- Trees as LeetCode literals: `tree_from("[1,null,2]")`, `tree_to(root)`.
- Lists as Python lists: `list_from([1, 2])`, `list_to(head)`.

## Setup

```
python3 -m venv venv
venv/bin/pip install -r requirements.txt
```

## Workflow

- `/py-problem <number>` with the LeetCode template scaffolds the file and its tests.
- `venv/bin/pytest problems/pNNNN.py` runs one problem. `venv/bin/pytest` runs all of them.
