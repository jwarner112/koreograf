package koreograf

import (
	"fmt"
	"slices"
)

// Stack is a last-in, first-out stack.
type Stack[T any] struct{ ends[T] }

// NewStack declares a stack, from bottom to top.
func NewStack[T any](r *Recorder, name string, values []T) *Stack[T] {
	return &Stack[T]{ends[T]{newRow(r, KindStack, name, values)}}
}

// Peek returns the top value.
func (s *Stack[T]) Peek() T { return s.row.At(s.Len() - 1) }

// Pop removes and returns the top value.
func (s *Stack[T]) Pop() T { return s.row.pop() }

// Highlight marks the top value for the current step.
func (s *Stack[T]) Highlight() { s.row.Highlight(s.Len() - 1) }

// Queue is a first-in, first-out queue.
type Queue[T any] struct{ ends[T] }

// NewQueue declares a queue, from front to back.
func NewQueue[T any](r *Recorder, name string, values []T) *Queue[T] {
	return &Queue[T]{ends[T]{newRow(r, KindQueue, name, values)}}
}

// Peek returns the front value.
func (q *Queue[T]) Peek() T { return q.row.At(0) }

// Pop removes and returns the front value.
func (q *Queue[T]) Pop() T { return q.row.pop() }

// Highlight marks the front value for the current step.
func (q *Queue[T]) Highlight() { q.row.Highlight(0) }

// Insert puts v before the element at index i, or at the back if i is Len.
func (q *Queue[T]) Insert(i int, v T) {
	f := q.row.rec.change()
	origin := q.row.origin(f, v)
	q.row.values = slices.Insert(q.row.values, i, v)
	q.row.rec.scene.insert(Cell{q.row.id, i}, fmt.Sprint(v), origin)
}

// Remove takes out the element at index i, wherever it is, and returns it.
func (q *Queue[T]) Remove(i int) T { return q.row.takeOut(i) }

// ends is what stacks and queues share. It hides the array's other methods.
type ends[T any] struct{ row *Array[T] }

func (e *ends[T]) Len() int { return e.row.Len() }

// At reads the value at index i, counting from the bottom or the front.
func (e *ends[T]) At(i int) T { return e.row.At(i) }

// HighlightAt marks the elements now at these indexes for the current step.
func (e *ends[T]) HighlightAt(indexes ...int) { e.row.Highlight(indexes...) }

// MarkAt marks the elements now at these indexes until they are unmarked.
func (e *ends[T]) MarkAt(indexes ...int) { e.row.Mark(indexes...) }

// MarkAs is MarkAt in another color. Marking again changes the color.
func (e *ends[T]) MarkAs(color Color, indexes ...int) { e.row.MarkAs(color, indexes...) }

// UnmarkAt removes marks from the elements now at these indexes.
func (e *ends[T]) UnmarkAt(indexes ...int) { e.row.Unmark(indexes...) }

// HighlightRange highlights every element from one index to another, including both.
func (e *ends[T]) HighlightRange(from, to int) { e.row.HighlightRange(from, to) }

// MarkRange marks every element from one index to another, including both.
func (e *ends[T]) MarkRange(from, to int) { e.row.MarkRange(from, to) }

// MarkRangeAs is MarkRange in another color.
func (e *ends[T]) MarkRangeAs(color Color, from, to int) { e.row.MarkRangeAs(color, from, to) }

// UnmarkRange removes marks from every element from one index to another, including both.
func (e *ends[T]) UnmarkRange(from, to int) { e.row.UnmarkRange(from, to) }

// Pointer declares a named pointer to index i, or just outside, like Array's.
// It follows its element, which cannot be removed while pointed at.
func (e *ends[T]) Pointer(name string, i int) *Pointer { return e.row.Pointer(name, i) }

func (e *ends[T]) place() (*Recorder, int) { return e.row.place() }

// Push adds a value. A list or tree node is shown by its value, sliding over
// from the node itself.
func (e *ends[T]) Push(v T) { e.row.push(v) }

// PushFrom is Push(from.At(i)), shown sliding over from its source.
func (e *ends[T]) PushFrom(from *Array[T], i int) { e.row.pushFrom(from, i) }

// Heap is an array drawn both as a row and as a tree, in which the children of
// cell i are 2i+1 and 2i+2. It does not order itself: that is the algorithm's
// job, using the methods of Array.
type Heap[T any] struct{ *Array[T] }

// NewHeap declares a heap holding a copy of values, in the order given.
func NewHeap[T any](r *Recorder, name string, values []T) *Heap[T] {
	return &Heap[T]{newRow(r, KindHeap, name, values)}
}

// Push adds a value in a new last cell.
func (h *Heap[T]) Push(v T) { h.push(v) }

// PushFrom is Push(from.At(i)), shown sliding over from its source.
func (h *Heap[T]) PushFrom(from *Array[T], i int) { h.pushFrom(from, i) }

// Pop removes the last cell, not the root, and returns its value.
func (h *Heap[T]) Pop() T { return h.pop() }

// located is implemented by list and tree nodes.
type located interface {
	where() (*Recorder, Cell, bool)
}

// origin is the element that v slides over from: a node's own, or none.
func (a *Array[T]) origin(f *Frame, v T) int {
	if n, ok := any(v).(located); ok {
		if rec, c, ok := n.where(); ok && rec == a.rec && f.alive(c.Structure, c.Index) {
			return f.Order[c.Structure][c.Index]
		}
	}
	return none
}

func (a *Array[T]) push(v T) {
	origin := a.origin(a.rec.change(), v)
	a.values = append(a.values, v)
	a.rec.scene.push(a.id, fmt.Sprint(v), origin)
}

func (a *Array[T]) pushFrom(from *Array[T], i int) {
	if a.rec != from.rec {
		panic("koreograf: PushFrom between different recorders")
	}
	f := a.rec.change()
	from.filled(i)
	a.values = append(a.values, from.values[i])
	id := f.Order[from.id][i]
	a.rec.scene.push(a.id, a.rec.scene.Values[id], id)
}

func (a *Array[T]) pop() T {
	if a.Len() == 0 {
		panic(fmt.Sprintf("koreograf: pop from empty %s", a.rec.scene.Structures[a.id].Name))
	}
	if a.rec.scene.Structures[a.id].Kind == KindQueue {
		return a.takeOut(0)
	}
	return a.takeOut(a.Len() - 1)
}

func (a *Array[T]) takeOut(i int) T {
	a.rec.change()
	v := a.values[i]
	if err := a.rec.scene.takeOut(Cell{a.id, i}); err != nil {
		panic("koreograf: " + err.Error())
	}
	a.values = slices.Delete(a.values, i, i+1)
	return v
}
