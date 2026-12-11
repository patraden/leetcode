from collections import deque
from typing import Optional


class TreeNode:
    def __init__(self, val=0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def tree_from(s: str) -> Optional[TreeNode]:
    """Build a tree from LeetCode level-order notation, e.g. "[1,null,2,3]"."""
    tokens = [t.strip() for t in s.strip().strip("[]").split(",") if t.strip()]
    if not tokens or tokens[0] == "null":
        return None

    nodes = [None if t == "null" else TreeNode(int(t)) for t in tokens]
    queue = deque([nodes[0]])
    i = 1
    while queue and i < len(nodes):
        cur = queue.popleft()
        cur.left = nodes[i]
        i += 1
        if cur.left:
            queue.append(cur.left)
        if i < len(nodes):
            cur.right = nodes[i]
            i += 1
            if cur.right:
                queue.append(cur.right)
    return nodes[0]


def tree_to(root: Optional[TreeNode]) -> str:
    """Return the tree in LeetCode level-order notation, e.g. "[1,null,2,3]"."""
    out = []
    queue = deque([root])
    while queue:
        node = queue.popleft()
        if node is None:
            out.append("null")
            continue
        out.append(str(node.val))
        queue.extend([node.left, node.right])
    while out and out[-1] == "null":
        out.pop()
    return "[" + ",".join(out) + "]"
