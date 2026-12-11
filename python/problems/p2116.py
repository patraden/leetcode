class Solution:
    def canBeValid(self, s: str, locked: str) -> bool:
        n = len(s)
        if n % 2 == 1:
            return False

        stack = list(zip(s, locked))
        locks = 0
        for i in range(n):
            if stack[i] == (")", "1"):
                locks += 1
                if 2 * locks > i + 1:
                    return False

        locks = 0
        for i in range(n - 1, -1, -1):
            if stack[i] == ("(", "1"):
                locks += 1
                if 2 * locks > len(stack) - i:
                    return False

        return True
