// A hash table with chaining, recorded as it runs.
//
//	go run ./examples/hash-table -o hash.svg
//	go run ./examples/hash-table -check examples/hash-table/hash-table.kgf
package main

import "github.com/jwarner112/koreograf"

type node = koreograf.HashNode[int, int]

func main() {
	rec := koreograf.NewAlgorithm("Hash table with chaining, recorded")
	h := koreograf.NewHash[int, int](rec, "h", 5)
	hash := func(key int) int { return key % h.Len() }
	pushFront := func(b, key int) {
		n := h.New(key, key)
		n.SetNext(h.Bucket(b))
		h.SetBucket(b, n)
	}
	for _, key := range []int{11, 6, 8} {
		pushFront(hash(key), key)
	}
	showCur := h.Pointer("cur", nil)

	// find returns the key's bucket, its node if it has one, and the node before.
	find := func(verb string, key int) (b int, before, cur *node) {
		b = hash(key)
		cur = h.Bucket(b)
		rec.Stepf("%s %d: %d mod %d = %d, so look in bucket %d", verb, key, key, h.Len(), b, b)
		h.HighlightBucket(b)
		showCur.PointAt(cur)
		for cur != nil && cur.Key() != key {
			rec.Stepf("%d is not %d: follow the link", cur.Key(), key)
			cur.Highlight()
			before, cur = cur, cur.Next()
			showCur.PointAt(cur)
		}
		return b, before, cur
	}
	insert := func(key int) {
		b, _, found := find("Add", key)
		if found == nil {
			rec.Stepf("%d is not there yet, so put it at the front", key)
			pushFront(b, key)
		}
	}
	remove := func(key int) {
		b, before, found := find("Remove", key)
		if found == nil {
			return
		}
		rec.Stepf("Found %d: link past it", key)
		found.Highlight()
		if before == nil {
			h.SetBucket(b, found.Next())
		} else {
			before.SetNext(found.Next())
		}
		rec.Stepf("Nothing in the table leads to %d, so remove it", key)
		showCur.PointAt(nil)
		h.Remove(found)
	}
	insert(16)
	insert(4)
	remove(6)

	koreograf.Main(rec)
}
