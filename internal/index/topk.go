package index

import "container/heap"

type minHeap []Result

func (h minHeap) Len() int { return len(h) }

func (h minHeap) Less(i, j int) bool { return h[i].Score < h[j].Score }

func (h minHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *minHeap) Push(x any) {
	r := x.(Result)
	*h = append(*h, r)
}

func (h *minHeap) Pop() any {
	old := *h
	n := len(old)
	last := old[n-1]
	*h = old[:n-1]
	return last
}

var _ heap.Interface = (*minHeap)(nil)

func (h *minHeap) offer(r Result, k int) {
	if k <= 0 {
		return
	}
	if h.Len() < k {
		heap.Push(h, r)
	} else if r.Score > (*h)[0].Score {
		(*h)[0] = r
		heap.Fix(h, 0)
	}
}
