// Inserting into a binary search tree, recorded as it runs.
//
//	go run ./examples/bst-insert -o insert.svg
//	go run ./examples/bst-insert -check examples/bst-insert/bst-insert.kgf
package main

import "github.com/jwarner112/koreograf"

func main() {
	rec := koreograf.NewAlgorithm("Binary search tree insert, recorded")
	t := koreograf.NewTree(rec, "t", []int{8, 3, 10, 1, 6})
	root := t.Root()
	showCur := t.Pointer("cur", root)

	insert := func(v int) {
		cur := root
		for {
			child, set := cur.Left, cur.SetLeft
			if v > cur.Value() {
				rec.Stepf("%d is bigger than %d: go right", v, cur.Value())
				child, set = cur.Right, cur.SetRight
			} else {
				rec.Stepf("%d is not bigger than %d: go left", v, cur.Value())
			}
			cur.Highlight()
			if child() == nil {
				rec.Stepf("There is a gap, so add %d", v)
				set(t.New(v))
				return
			}
			cur = child()
			showCur.PointAt(cur)
		}
	}
	insert(4)

	koreograf.Main(rec)
}
