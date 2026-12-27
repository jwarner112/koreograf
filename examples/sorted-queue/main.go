// A priority queue kept as a sorted queue, recorded as it runs.
//
//	go run ./examples/sorted-queue -o queue.svg
//	go run ./examples/sorted-queue -check examples/sorted-queue/sorted-queue.kgf
package main

import "github.com/jwarner112/koreograf"

func main() {
	rec := koreograf.NewAlgorithm("Priority queue as a sorted queue, recorded")
	q := koreograf.NewQueue(rec, "q", []int{1, 3, 7})
	i := q.Pointer("i", 0)

	const v = 5
	for i.Index() < q.Len() && q.At(i.Index()) <= v {
		rec.Stepf("%d goes after %d", v, q.At(i.Index()))
		q.HighlightAt(i.Index())
		i.PointAt(i.Index() + 1)
	}
	rec.Stepf("Insert %d here", v)
	q.Insert(i.Index(), v)

	rec.Stepf("Serve the most urgent: %d", q.Peek())
	q.Highlight()
	q.Pop()

	koreograf.Main(rec)
}
