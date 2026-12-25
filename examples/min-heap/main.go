// Adding to a min-heap and removing its minimum, recorded as it runs.
//
//	go run ./examples/min-heap -o heap.svg
//	go run ./examples/min-heap -check examples/min-heap/min-heap.kgf
package main

import "github.com/jwarner112/koreograf"

func main() {
	rec := koreograf.NewAlgorithm("Min-heap, recorded")
	h := koreograf.NewHeap(rec, "h", []int{2, 4, 3, 9, 7})

	push(rec, h, 1)
	popMin(rec, h)

	koreograf.Main(rec)
}

func push(rec *koreograf.Recorder, h *koreograf.Heap[int], v int) {
	rec.Stepf("Add %d in the last place", v)
	h.Push(v)
	for i := h.Len() - 1; i > 0; {
		parent := (i - 1) / 2
		if h.At(parent) <= h.At(i) {
			return
		}
		rec.Stepf("%d is smaller than its parent %d: swap", h.At(i), h.At(parent))
		h.Highlight(i)
		h.Swap(i, parent)
		i = parent
	}
}

func popMin(rec *koreograf.Recorder, h *koreograf.Heap[int]) int {
	last := h.Len() - 1
	rec.Stepf("To remove %d, swap it with the last cell", h.At(0))
	h.Highlight(0)
	h.Swap(0, last)
	rec.Step("Remove it")
	lowest := h.Pop()

	for i := 0; ; {
		child := 2*i + 1
		if child >= h.Len() {
			return lowest
		}
		if child+1 < h.Len() && h.At(child+1) < h.At(child) {
			child++
		}
		if h.At(i) <= h.At(child) {
			return lowest
		}
		rec.Stepf("%d is bigger than its smaller child %d: swap", h.At(i), h.At(child))
		h.Highlight(i)
		h.Swap(i, child)
		i = child
	}
}
