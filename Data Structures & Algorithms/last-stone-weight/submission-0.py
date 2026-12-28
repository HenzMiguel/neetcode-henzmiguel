class Solution:
    import heapq
    def lastStoneWeight(self, stones: List[int]) -> int:
        heapq.heapify_max(stones) 
        heap = stones

        while len(heap) > 1:
            y = heapq.heappop_max(heap)
            x = heapq.heappop_max(heap)

            if x < y:
                heapq.heappush_max(heap, y - x)
            
        return heap[0] if len(heap) == 1 else 0