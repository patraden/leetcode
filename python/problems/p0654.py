from typing import List, Optional

from lc.binarytree import TreeNode


class Solution:
    def constructMaximumBinaryTree(self, nums: List[int]) -> Optional[TreeNode]:
        n = len(nums)
        nodes = [None] * n
        stack = []
        left = [-1] * n
        mx = 0
        for i in range(n):
            #  aux actions for find max value index and map nums to nodes
            if nums[i] > nums[mx]:
                mx = i
            nodes[i] = TreeNode(val=nums[i])
            #  end of aux actions

            while stack and nums[stack[-1]] < nums[i]:
                stack.pop()
            if stack:
                left[i] = stack[-1]
            stack.append(i)

        stack = []
        right = [n] * n
        for i in range(n - 1, -1, -1):
            while stack and nums[stack[-1]] < nums[i]:
                stack.pop()
            if stack:
                right[i] = stack[-1]
            stack.append(i)

        for i in range(n):
            l, r = left[i], right[i]
            if l > -1 and r < n:
                if nums[l] < nums[r]:
                    nodes[l].right = nodes[i]
                else:
                    nodes[r].left = nodes[i]
            elif l > -1:
                nodes[l].right = nodes[i]
            elif r < n:
                nodes[r].left = nodes[i]

        return nodes[mx]
