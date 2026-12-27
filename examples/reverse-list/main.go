// Reversing a linked list, recorded as it runs.
//
//	go run ./examples/reverse-list -o reverse.svg
//	go run ./examples/reverse-list -check examples/reverse-list/reverse-list.kgf
package main

import "github.com/jwarner112/koreograf"

func main() {
	rec := koreograf.NewAlgorithm("Reverse a linked list, recorded")
	l := koreograf.NewList(rec, "l", []int{1, 2, 3, 4})

	var prev *koreograf.ListNode[int]
	cur := l.Head()
	next := cur
	showPrev := l.Pointer("prev", prev)
	showCur := l.Pointer("cur", cur)
	showNext := l.Pointer("next", next)

	for cur != nil {
		rec.Stepf("Remember what follows %d", cur.Value())
		next = cur.Next()
		showNext.PointAt(next)

		rec.Stepf("Point %d backwards", cur.Value())
		cur.Highlight()
		cur.SetNext(prev)

		rec.Step("Advance")
		prev, cur = cur, next
		showPrev.PointAt(prev)
		showCur.PointAt(cur)
	}
	rec.Step("Done: prev is the new head")
	l.Tidy()

	koreograf.Main(rec)
}
