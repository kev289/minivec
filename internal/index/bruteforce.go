package index

import (
	"cmp"
	"runtime"
	"slices"
	"sync"

	"github.com/kev289/minivec/internal/vector"
)

type entry struct {
	id  string
	vec []float32
}
type BruteForce struct {
	dim     int
	entries []entry
	pos     map[string]int
	workers int 
}

var _ Index = (*BruteForce)(nil)

func NewBruteForce(dim int) *BruteForce {
	return &BruteForce{
		dim: dim,
		pos: make(map[string]int),
		workers: runtime.NumCPU(),
	}
}

func (b *BruteForce) Add(id string, vec []float32) error {
	if len(vec) != b.dim {
		return vector.ErrDimMismatch
	}

	stored := make([]float32, len(vec))
	copy(stored, vec)

	if i, ok := b.pos[id]; ok {
		b.entries[i].vec = stored
		return nil
	}

	b.pos[id] = len(b.entries)
	b.entries = append(b.entries, entry{id: id, vec: stored})
	return nil
}

func (b *BruteForce) Len() int {
	return len(b.entries)
}

func (b *BruteForce) SetWorkers(n int) {
	if n < 1 {
		n = 1
	}
	b.workers = n
}

func (b *BruteForce) Search(query []float32, k int) ([]Result, error) {
	if len(query) != b.dim {
		return nil, vector.ErrDimMismatch
	}
	if k <= 0 {
		return []Result{}, nil
	}

	n := len(b.entries)

	workers := b.workers
	chunk := (n + workers - 1) / workers
	heaps := make([]minHeap, workers)
	errs := make([]error, workers)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		start := w * chunk
		end := min(start+chunk, n)
		if start >= end {
			break
		}

		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := start; i < end; i++ {
				score, err := vector.Cosine(query, b.entries[i].vec)
				if err != nil {
					errs[w] = err
					return
				}
				heaps[w].offer(Result{ID: b.entries[i].id, Score: score}, k)
			}
		}()
	}
	wg.Wait()

	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}

	var results []Result
	for _, h := range heaps {
		results = append(results, h...)
	}

	slices.SortFunc(results, func(a, b Result) int {
		return cmp.Compare(b.Score, a.Score)
	})

	if k < len(results) {
		results = results[:k]
	}
	return results, nil
}
