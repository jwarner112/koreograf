// Merge sort, recorded as it runs.
//
//	go run ./examples/merge-sort -o sort.svg
//	go run ./examples/merge-sort -check examples/merge-sort/merge-sort.kgf
package main

import "github.com/jwarner112/koreograf"

func main() {
	rec := koreograf.NewAlgorithm("Merge sort, recorded")
	a := koreograf.NewArray(rec, "a", []int{5, 2, 8, 1})
	out := koreograf.NewArray(rec, "out", make([]int, a.Len()))

	var sort func(lo, hi int)
	sort = func(lo, hi int) { // sorts a[lo:hi]
		if hi-lo < 2 {
			return
		}
		mid := (lo + hi) / 2
		sort(lo, mid)
		sort(mid, hi)

		l, r := lo, mid
		for k := lo; k < hi; k++ {
			// Take from the left half on ties, which keeps the sort stable.
			if r == hi || l < mid && a.At(l) <= a.At(r) {
				rec.Stepf("Take %d from the left half", a.At(l))
				a.Highlight(l)
				out.Copy(k, a, l)
				l++
			} else {
				rec.Stepf("Take %d from the right half", a.At(r))
				a.Highlight(r)
				out.Copy(k, a, r)
				r++
			}
		}
		rec.Step("Copy the merged part back")
		for k := lo; k < hi; k++ {
			a.Copy(k, out, k)
		}
	}
	sort(0, a.Len())

	koreograf.Main(rec)
}
