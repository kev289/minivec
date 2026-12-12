package index

import "testing"

func TestMinHeapOffer(t *testing.T) {
	h := &minHeap{}
	scores := []float32{0.1, 0.9, 0.5, 0.7, 0.3}

	for _, s := range scores {
		h.offer(Result{Score: s}, 3)
	}
	if h.Len() != 3 {
		t.Fatalf("len = %d, want 3", h.Len())
	}
	if (*h)[0].Score != 0.5 {
		t.Fatalf("root = %v, want 0.5", (*h)[0].Score)
	}
}
