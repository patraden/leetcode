class Solution:
    def removeKdigits(self, num: str, k: int) -> str:
        nums = [int(c) for c in num]
        nums.append(-1)
        stack, n = [], len(nums)
        for i in range(n):
            while stack and stack[-1] > nums[i] and k > 0:
                stack.pop()
                k -= 1
            stack.append(nums[i])

        stack.pop()
        res = "".join([str(num) for num in stack]).lstrip("0")
        return res if res else "0"
