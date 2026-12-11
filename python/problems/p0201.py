def b(num):
    num |= num >> 1
    num |= num >> 2
    num |= num >> 4
    num |= num >> 8
    num |= num >> 16
    return num - (num >> 1)


class Solution:
    def rangeBitwiseAnd(self, left: int, right: int) -> int:
        bit_left = b(left)
        bit_right = b(right)
        if bit_right > bit_left:
            return 0

        mask = bit_left
        while bit_left & left == bit_left & right and bit_left > 0:
            bit_left >>= 1
            mask |= bit_left
        return left & mask
