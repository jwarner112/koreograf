// Edit distance by dynamic programming, recorded as it runs.
//
//	go run ./examples/edit-distance -o edit.svg
//	go run ./examples/edit-distance -check examples/edit-distance/edit-distance.kgf
package main

import "github.com/jwarner112/koreograf"

func main() {
	rec := koreograf.NewAlgorithm("Edit distance: turn cat into cut, recorded")
	from := koreograf.NewArray(rec, "from", []string{"c", "a", "t"})
	to := koreograf.NewArray(rec, "to", []string{"c", "u", "t"})
	d := koreograf.NewBlankMatrix[int](rec, "d", from.Len()+1, to.Len()+1)

	rec.Step("No letters to j letters: add all j")
	for j := range d.Columns() {
		d.Set(0, j, j)
	}
	rec.Step("i letters to no letters: remove all i")
	for i := 1; i < d.Rows(); i++ {
		d.Set(i, 0, i)
	}
	for i := 1; i < d.Rows(); i++ {
		for j := 1; j < d.Columns(); j++ {
			a, b := from.At(i-1), to.At(j-1)
			if a == b {
				rec.Stepf("%s and %s match: copy the diagonal", a, b)
				d.Copy(i, j, d, i-1, j-1)
			} else {
				diagonal, up, left := d.At(i-1, j-1), d.At(i-1, j), d.At(i, j-1)
				rec.Stepf("%s and %s differ: 1 + the smallest of %d, %d and %d", a, b, diagonal, up, left)
				d.Highlight(i-1, j-1)
				d.Highlight(i-1, j)
				d.Highlight(i, j-1)
				d.Set(i, j, 1+min(diagonal, up, left))
			}
			from.Highlight(i - 1)
			to.Highlight(j - 1)
		}
	}
	last, end := d.Rows()-1, d.Columns()-1
	rec.Stepf("The last cell is the answer: %d", d.At(last, end))
	d.Mark(last, end)

	koreograf.Main(rec)
}
