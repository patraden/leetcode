---
name: py-problem
description: Scaffold a Python LeetCode problem file with a stub solution and pytest cases built from the examples.
disable-model-invocation: true
---

# py-problem

Creates `python/problems/pNNNN.py` for one LeetCode problem. Commands run from `python/`, where `venv/` holds pytest.

## Steps

1. Get the problem number and the LeetCode Python3 code template. Take them from the arguments. Ask for what is missing.
2. Set `FILE` to `python/problems/p` plus the number padded to 4 digits: 92 → `p0092.py`. If `FILE` exists, stop and tell the user.
3. Write the solution stub per **Solution stub**.
4. Ask the user to paste the examples as the problem page shows them ("Input: … Output: …"), or to type `skip`. Wait for the answer.
5. Append the tests per **Test**. Each pasted example becomes one case.
6. From `python/`, run `venv/bin/pytest FILE`. If `venv/` is missing, tell the user to create it per `python/README.md`.
   Done when pytest collects the file without errors. Tests that fail against the stub are the expected result.
7. Report the file path and the test result. Leave git untouched.

## Solution stub

- The template exactly as given: class name, method names, `List[...]` and `Optional[...]` annotations.
- Replace each `pass` or empty body with one `return` of the zero value: `0`, `False`, `""`, `[]`, `None`.
- Imports go at the top: `from typing import List, Optional` as the template needs, and `from lc.binarytree import TreeNode` or `from lc.linkedlist import ListNode` when the template's comment block defines one. Delete that comment block.
- For any other node class in the comment block (`Node` with `next`, `random`, `children`), define it in the file as the comment shows it.

## Test

```python
import pytest


@pytest.mark.parametrize(
    ("s", "t", "want"),
    [
        ("abc", "ac", True),
    ],
)
def test_can_make_subsequence(s, t, want):
    assert Solution().canMakeSubsequence(s, t) == want
```

- Test name: `test_` plus the method name in snake case.
- One parameter per method argument, same names, then `want`.
- On `skip`, write the test with an empty case list.

Pick the conversion and the check from the types:

| Case | Case value | Call or check |
|---|---|---|
| `ListNode` argument | Python list | `list_from(head)` |
| `TreeNode` argument | LeetCode literal string `"[1,null,2]"` | `tree_from(root)` |
| `ListNode` result | Python list | `assert list_to(got) == want` |
| `TreeNode` result | LeetCode literal string | `assert tree_to(got) == want` |
| `float` result | number | `assert got == pytest.approx(want)` |
| Statement says "in any order" | as the result | `assert sorted(got) == sorted(want)` |
| No return value, argument changed in place | the expected argument | check the argument after the call |

`tree_from` and `tree_to` come from `lc.binarytree`, `list_from` and `list_to` from `lc.linkedlist`.

If the statement accepts several valid answers, ask the user how to check the result.

Design problems: one test function per example, `test_<class_snake>_<n>`. Create the object, then call each operation in order. After each call with a non-null expected output, `assert` the result.
