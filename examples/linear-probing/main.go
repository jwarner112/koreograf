// A hash table with linear probing, recorded as it runs.
//
//	go run ./examples/linear-probing -o probing.svg
//	go run ./examples/linear-probing -check examples/linear-probing/linear-probing.kgf
package main

import "github.com/jwarner112/koreograf"

func main() {
	rec := koreograf.NewAlgorithm("Hash table with linear probing, recorded")
	t := koreograf.NewEmptyArray[int](rec, "t", 7)
	hash := func(key int) int { return key % t.Len() }
	after := func(i int) int { return (i + 1) % t.Len() }
	for _, key := range []int{8, 10} { // these do not collide
		t.Set(hash(key), key)
	}
	showI := t.Pointer("i", 0)

	// find returns the key's cell, or the empty one where it would go. The table
	// must never be full, or this would not end.
	find := func(verb string, key int) int {
		i := hash(key)
		rec.Stepf("%s %d: %d mod %d = %d, so try cell %d", verb, key, key, t.Len(), i, i)
		t.Highlight(i)
		showI.PointAt(i)
		for !t.IsEmpty(i) && t.At(i) != key {
			rec.Stepf("%d is in the way: try the next cell", t.At(i))
			i = after(i)
			t.Highlight(i)
			showI.PointAt(i)
		}
		return i
	}
	insert := func(key int) {
		if i := find("Add", key); t.IsEmpty(i) {
			rec.Stepf("Cell %d is empty, so put %d there", i, key)
			t.Set(i, key)
		}
	}
	remove := func(key int) {
		gap := find("Remove", key)
		if t.IsEmpty(gap) {
			return
		}
		rec.Stepf("Found %d: empty its cell", key)
		t.Clear(gap)
		// A search stops at an empty cell, so close the gap if it cuts a key off.
		for i := after(gap); ; i = after(i) {
			if t.IsEmpty(i) {
				rec.Stepf("Cell %d is empty, so nothing else can be hidden", i)
				t.Highlight(i)
				showI.PointAt(i)
				return
			}
			other := t.At(i)
			home := hash(other)
			back := func(to int) int { return (i - to + t.Len()) % t.Len() } // steps back from i
			hidden := back(home) >= back(gap)
			if hidden {
				rec.Stepf("%d belongs in cell %d, and the gap would hide it", other, home)
			} else {
				rec.Stepf("%d belongs in cell %d, so it can stay", other, home)
			}
			t.Highlight(gap, i)
			showI.PointAt(i)
			if hidden {
				rec.Stepf("Move %d into the gap", other)
				t.Swap(gap, i)
				gap = i
			}
		}
	}
	insert(15)
	insert(22)
	remove(8)

	koreograf.Main(rec)
}
