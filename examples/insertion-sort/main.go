// Insertion sort, recorded as it runs.
//
//	go run ./examples/insertion-sort -o sort.svg
//	go run ./examples/insertion-sort -check examples/insertion-sort/insertion-sort.kgf
package main

import "github.com/jwarner112/koreograf"

func main() {
	rec := koreograf.NewAlgorithm("Insertion sort, recorded")
	a := koreograf.NewArray(rec, "a", []int{5, 2, 8, 1})
	i := a.Pointer("i", 1)
	j := a.Pointer("j", 1)

	for n := 1; n < a.Len(); n++ {
		rec.Stepf("Insert %d", a.At(n))
		i.PointAt(n)
		j.PointAt(n)
		a.Highlight(n)

		for k := n; k > 0 && a.At(k) < a.At(k-1); k-- {
			rec.Stepf("%d is smaller than %d: swap", a.At(k), a.At(k-1))
			a.Highlight(k)
			a.Swap(k, k-1)
			j.PointAt(k - 1)
		}
	}

	rec.Step("Sorted")
	for n := range a.Len() {
		a.Highlight(n)
	}
	koreograf.Main(rec)
}
