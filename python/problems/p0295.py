import heapq


class MedianFinder:
    def __init__(self):
        self.left = []
        self.right = []

    def addNum(self, num: int) -> None:
        if len(self.left) == len(self.right) == 0:
            self.left.append(-num)
            return

        left = -self.left[0]

        # should go to left
        if num <= left and len(self.left) <= len(self.right):
            heapq.heappush(self.left, -num)
            return

        # should go to left but balanced
        if num <= left and len(self.left) > len(self.right):
            heapq.heappush(self.left, -num)
            top = -heapq.heappop(self.left)
            heapq.heappush(self.right, top)
            return

        # should go to right
        if num > left and len(self.left) >= len(self.right):
            heapq.heappush(self.right, num)
            return

        # should go to right but balanced
        if num > left and len(self.left) < len(self.right):
            heapq.heappush(self.right, num)
            top = heapq.heappop(self.right)
            heapq.heappush(self.left, -top)
            return

    def findMedian(self) -> float:
        if len(self.left) > len(self.right):
            return -self.left[0]
        if len(self.left) < len(self.right):
            return self.right[0]
        return (self.right[0] - self.left[0]) / 2
