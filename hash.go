package koreograf

import "fmt"

// Hash is a hash table that keeps each bucket's nodes in a linked list. It only
// creates and draws them: the hash function, and the links, are up to you.
type Hash[K, V any] struct {
	rec     *Recorder
	id      int
	buckets []*HashNode[K, V]
}

type HashNode[K, V any] struct {
	core[V]
	key  K
	next *HashNode[K, V]
}

// NewHash declares a hash table with empty buckets. Fill it before the first
// Step to choose how it starts.
func NewHash[K, V any](r *Recorder, name string, buckets int) *Hash[K, V] {
	if buckets < 1 {
		panic("koreograf: a hash table needs at least one bucket")
	}
	name = r.declare(name, "hash")
	return &Hash[K, V]{r, r.scene.addHash(name, buckets), make([]*HashNode[K, V], buckets)}
}

// Len returns the number of buckets.
func (h *Hash[K, V]) Len() int { return len(h.buckets) }

// Bucket returns the first node in bucket i, or nil. Reads are not recorded.
func (h *Hash[K, V]) Bucket(i int) *HashNode[K, V] { return h.buckets[i] }

// SetBucket makes n, which may be nil, the first node in bucket i.
func (h *Hash[K, V]) SetBucket(i int, n *HashNode[K, V]) {
	h.buckets[i] = n
	h.rec.scene.current().Links[h.id][i][next] = n.index(h.rec, h.id)
}

// HighlightBucket marks bucket i for the current step.
func (h *Hash[K, V]) HighlightBucket(i int) { h.emphasize(highlight, "", i) }

// MarkBucket marks bucket i until it is unmarked.
func (h *Hash[K, V]) MarkBucket(i int) { h.emphasize(mark, Teal, i) }

// MarkBucketAs is MarkBucket in another color. Marking again changes the color.
func (h *Hash[K, V]) MarkBucketAs(color Color, i int) { h.emphasize(mark, color, i) }

// UnmarkBucket removes the mark from bucket i.
func (h *Hash[K, V]) UnmarkBucket(i int) { h.emphasize(unmark, "", i) }

func (h *Hash[K, V]) emphasize(how emphasis, color Color, i int) {
	_ = h.buckets[i] // panics if out of range
	h.rec.marking(how, color).emphasize(how, color, Cell{h.id, i})
}

// New creates an unlinked node, drawn as "key: value". If every key in the table is the
// same as its value, as in a set, only the keys are shown.
func (h *Hash[K, V]) New(key K, v V) *HashNode[K, V] {
	i := h.rec.scene.addNode(h.id, fmt.Sprint(key), fmt.Sprint(v))
	return &HashNode[K, V]{core: core[V]{h.rec, Cell{h.id, i}, v}, key: key}
}

// Remove deletes a node that no bucket, node or pointer refers to any more.
func (h *Hash[K, V]) Remove(n *HashNode[K, V]) { n.remove(); n.next = nil }

// Pointer declares a named pointer to a node, or to nil.
func (h *Hash[K, V]) Pointer(name string, n *HashNode[K, V]) *NodePointer[*HashNode[K, V]] {
	return newNodePointer(h.rec, h.id, name, n)
}

func (n *HashNode[K, V]) Key() K { return n.key }

func (n *HashNode[K, V]) Next() *HashNode[K, V] { return n.next }

func (n *HashNode[K, V]) SetNext(to *HashNode[K, V]) {
	n.link(next, to.index(n.rec, n.cell.Structure))
	n.next = to
}

func (n *HashNode[K, V]) where() (*Recorder, Cell, bool) {
	if n == nil {
		return nil, Cell{}, false
	}
	return n.rec, n.cell, true
}

// CopyValue is SetValue(from.Value()), shown sliding over from its source.
func (n *HashNode[K, V]) CopyValue(from *HashNode[K, V]) { n.copyFrom(&from.core) }

func (n *HashNode[K, V]) index(r *Recorder, structure int) int {
	if n == nil {
		return none
	}
	return n.indexIn(r, structure)
}
