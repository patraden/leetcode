import pytest

from lc.binarytree import tree_from, tree_to
from lc.linkedlist import list_from, list_to


@pytest.mark.parametrize(
    "s",
    [
        "[]",
        "[1]",
        "[4,2,7,1,3,6,9]",
        "[1,null,2,null,3]",
        "[5,4,8,11,null,13,4,7,2,null,null,null,1]",
        "[-10,9,20,null,null,15,7]",
    ],
)
def test_tree_round_trip(s):
    assert tree_to(tree_from(s)) == s


def test_tree_shape():
    root = tree_from("[1, null, 2, 3]")

    assert root.val == 1
    assert root.left is None
    assert root.right.val == 2
    assert root.right.left.val == 3
    assert root.right.right is None


@pytest.mark.parametrize("values", [[], [1], [1, 2, 3]])
def test_list_round_trip(values):
    assert list_to(list_from(values)) == values
