// Binary search, recorded as it runs.
//
//	go run ./examples/binary-search -o search.svg
//	go run ./examples/binary-search -check examples/binary-search/binary-search.kgf
package main

import "github.com/jwarner112/koreograf"

func main() {
	const target = 9
	rec := koreograf.NewAlgorithm("Binary search for 9, recorded")
	a := koreograf.NewArray(rec, "a", []int{1, 3, 4, 7, 9, 12, 15})
	lo, hi := 0, a.Len()-1
	loAt := a.Pointer("lo", lo)
	midAt := a.Pointer("mid", (lo+hi)/2)
	hiAt := a.Pointer("hi", hi)

	for lo <= hi {
		mid := (lo + hi) / 2
		rec.Stepf("%d is in the middle", a.At(mid))
		midAt.PointAt(mid)
		a.HighlightRange(lo, hi)

		if a.At(mid) == target {
			rec.Step("Found it")
			a.Mark(mid)
			break
		}
		if a.At(mid) < target {
			rec.Stepf("%d is smaller than %d: search the right half", a.At(mid), target)
			lo = mid + 1
			loAt.PointAt(lo)
		} else {
			rec.Stepf("%d is larger than %d: search the left half", a.At(mid), target)
			hi = mid - 1
			hiAt.PointAt(hi)
		}
		if lo <= hi {
			a.HighlightRange(lo, hi)
		}
	}
	koreograf.Main(rec)
}
