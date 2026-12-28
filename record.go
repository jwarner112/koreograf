package koreograf

import (
	"fmt"
	"slices"
)

// Recorder builds a Scene from a running algorithm. Declare
// structures and pointers first, then call Step or Stepf before each group of changes.
//
// Like slice indexing, misuse (a bad index, a change before the first Step)
// is a bug in the calling code, so it panics.
type Recorder struct {
	scene  *Scene
	placer placer
	counts map[string]int // names made up so far, by their letter
}

// NewAlgorithm starts recording an algorithm. The title may be empty. So may the name of anything declared
// later, which is then made up, as in a1 for an array.
func NewAlgorithm(title string) *Recorder {
	return &Recorder{scene: newScene(ModeAlgorithm, title), counts: map[string]int{}}
}

// Scene returns what has been recorded so far.
func (r *Recorder) Scene() *Scene {
	r.settle()
	return r.scene
}

// settle lays out graphs once everything in the newest frame is known.
func (r *Recorder) settle() {
	if err := r.placer.settle(r.scene); err != nil {
		panic("koreograf: " + err.Error())
	}
}

// Step starts a new step. Later changes belong to it and animate together.
// The caption is shown exactly as written.
func (r *Recorder) Step(caption string) {
	r.settle()
	r.scene.addFrame(caption)
}

// Stepf is Step with a caption formatted as by fmt.Sprintf.
func (r *Recorder) Stepf(format string, args ...any) { r.Step(fmt.Sprintf(format, args...)) }

// declare checks the name of something new, and returns it. If it is empty, a name is made up from
// what it is, as in a1 for an array.
func (r *Recorder) declare(name, what string) string {
	if len(r.scene.Frames) > 1 {
		panic(fmt.Sprintf("koreograf: declare %q before the first Step", name))
	}
	if r.scene.structure(name) >= 0 || r.scene.pointer(name) >= 0 {
		panic(fmt.Sprintf("koreograf: %q is already declared", name))
	}
	if name == "" {
		return r.makeName(what[:1])
	}
	return name
}

// makeName returns a letter and the next number, as in n24. Each letter has one count for the whole
// drawing, which skips names that are in use.
func (r *Recorder) makeName(letter string) string {
	for {
		r.counts[letter]++
		name := fmt.Sprintf("%s%d", letter, r.counts[letter])
		inUse := slices.ContainsFunc(r.scene.Structures, func(st Structure) bool { return st.Name == name || slices.Contains(st.Nodes, name) })
		if !inUse && r.scene.pointer(name) < 0 {
			return name
		}
	}
}

// change returns the current step's frame for modification.
func (r *Recorder) change() *Frame {
	if len(r.scene.Frames) == 1 {
		panic("koreograf: call Step before making changes")
	}
	return r.scene.current()
}

// marking returns the frame that a highlight, mark or unmark applies to. Marks
// may also be made before the first Step, to choose how things start.
func (r *Recorder) marking(how emphasis, color Color) *Frame {
	if how != mark {
		return r.change()
	}
	if !slices.Contains(colors, color) {
		panic(fmt.Sprintf("koreograf: unknown color %q", color))
	}
	return r.scene.current()
}

// Array is a fixed-size array whose changes are recorded.
type Array[T any] struct {
	rec    *Recorder
	id     int
	values []T
}

// NewArray declares an array holding a copy of values.
func NewArray[T any](r *Recorder, name string, values []T) *Array[T] {
	return newRow(r, KindArray, name, values)
}

// NewEmptyArray declares an array of empty cells. Set some before the first
// Step to choose how it starts.
func NewEmptyArray[T any](r *Recorder, name string, size int) *Array[T] {
	a := newRow(r, KindArray, name, make([]T, size))
	for i := range size {
		a.Clear(i)
	}
	return a
}

func newRow[T any](r *Recorder, kind Kind, name string, values []T) *Array[T] {
	name = r.declare(name, kindNames[kind])
	text := make([]string, len(values))
	for i, v := range values {
		text[i] = fmt.Sprint(v)
	}
	return &Array[T]{r, r.scene.addRow(kind, name, text), append([]T(nil), values...)}
}

func (a *Array[T]) Len() int { return len(a.values) }

// At reads a value. Reads are not recorded. An empty cell reads as T's zero value.
func (a *Array[T]) At(i int) T { return a.values[i] }

// Swap exchanges two cells.
func (a *Array[T]) Swap(i, j int) {
	f := a.rec.change()
	a.values[i], a.values[j] = a.values[j], a.values[i]
	o := f.Order[a.id]
	o[i], o[j] = o[j], o[i]
}

// Set writes a new value into cell i, which changes in place. Before the first
// Step, it chooses a starting value.
func (a *Array[T]) Set(i int, v T) {
	a.values[i] = v
	a.rec.scene.write(Cell{a.id, i}, fmt.Sprint(v), none)
}

// Clear empties cell i. Like Set, it also works before the first Step.
func (a *Array[T]) Clear(i int) {
	if st := a.rec.scene.Structures[a.id]; st.Kind != KindArray {
		panic(fmt.Sprintf("koreograf: %s is a %s, and only arrays have empty cells", st.Name, kindNames[st.Kind]))
	}
	var zero T
	a.values[i] = zero
	a.rec.scene.clear(Cell{a.id, i})
}

// IsEmpty reports whether cell i is empty.
func (a *Array[T]) IsEmpty(i int) bool {
	return a.rec.scene.Empty[a.rec.scene.current().Order[a.id][i]]
}

// filled panics if cell i is empty, so that there is nothing to copy from it.
func (a *Array[T]) filled(i int) {
	if a.IsEmpty(i) {
		panic(fmt.Sprintf("koreograf: %s[%d] is empty, so there is nothing to copy", a.rec.scene.Structures[a.id].Name, i))
	}
}

// Copy writes from[j] into cell i. It is Set(i, from.At(j)), except that the
// value is shown sliding over from its source.
func (a *Array[T]) Copy(i int, from *Array[T], j int) {
	if a.rec != from.rec {
		panic("koreograf: Copy between arrays of different recorders")
	}
	f := a.rec.change()
	from.filled(j)
	a.values[i] = from.values[j]
	id := f.Order[from.id][j]
	a.rec.scene.write(Cell{a.id, i}, a.rec.scene.Values[id], id)
}

// Highlight marks the elements now at these indexes for the current step.
func (a *Array[T]) Highlight(indexes ...int) { a.emphasize(highlight, "", indexes) }

// Mark marks the elements now at these indexes until they are unmarked. Marks
// follow their elements through swaps.
func (a *Array[T]) Mark(indexes ...int) { a.emphasize(mark, Teal, indexes) }

// MarkAs is Mark in another color. Marking again changes the color.
func (a *Array[T]) MarkAs(color Color, indexes ...int) { a.emphasize(mark, color, indexes) }

// Unmark removes marks from the elements now at these indexes.
func (a *Array[T]) Unmark(indexes ...int) { a.emphasize(unmark, "", indexes) }

// HighlightRange highlights every element from one index to another, including both.
func (a *Array[T]) HighlightRange(from, to int) { a.Highlight(span(from, to)...) }

// MarkRange marks every element from one index to another, including both. The
// marks belong to the elements, so they leave the range if swapped out of it.
func (a *Array[T]) MarkRange(from, to int) { a.Mark(span(from, to)...) }

// MarkRangeAs is MarkRange in another color.
func (a *Array[T]) MarkRangeAs(color Color, from, to int) { a.MarkAs(color, span(from, to)...) }

// UnmarkRange removes marks from every element from one index to another, including both.
func (a *Array[T]) UnmarkRange(from, to int) { a.Unmark(span(from, to)...) }

// span lists the indexes of a range that includes both ends.
func span(from, to int) (indexes []int) {
	if to < from {
		panic(fmt.Sprintf("koreograf: this range runs backwards, from %d to %d", from, to))
	}
	for i := from; i <= to; i++ {
		indexes = append(indexes, i)
	}
	return indexes
}

func (a *Array[T]) emphasize(how emphasis, color Color, indexes []int) {
	f := a.rec.marking(how, color)
	for _, i := range indexes {
		f.emphasize(how, color, Cell{a.id, i})
	}
}

// Pointer declares a named pointer to cell i. It may also sit one cell before
// the start (-1) or one past the end (Len).
func (a *Array[T]) Pointer(name string, i int) *Pointer {
	name = a.rec.declare(name, "pointer")
	p := &Pointer{a.rec, len(a.rec.scene.Pointers)}
	c := p.at(a, i)
	a.rec.scene.Pointers = append(a.rec.scene.Pointers, name)
	f := a.rec.scene.current()
	f.Targets = append(f.Targets, c)
	return p
}

func (a *Array[T]) place() (*Recorder, int) { return a.rec, a.id }

// Row is an array, stack, queue or heap.
type Row interface {
	place() (*Recorder, int)
}

// Pointer is a labelled arrow into a row. In a stack or queue it follows the
// element it points at; elsewhere it stays at its index.
type Pointer struct {
	rec *Recorder
	id  int
}

// at checks that a pointer may point at index i of row.
func (p *Pointer) at(row Row, i int) Cell {
	rec, a := row.place()
	if rec != p.rec {
		panic("koreograf: pointer into a row of another recorder")
	}
	size := len(rec.scene.current().Order[a])
	if i < -1 || i > size {
		panic(fmt.Sprintf("koreograf: pointer index %d is out of range for %d cells", i, size))
	}
	return Cell{a, i}
}

// Index returns the pointer's current index in its row.
func (p *Pointer) Index() int { return p.rec.scene.current().Targets[p.id].Index }

// PointAt points p at cell i of the row it is in.
func (p *Pointer) PointAt(i int) {
	f := p.rec.change()
	f.Targets[p.id] = p.at(rowOf{p.rec, f.Targets[p.id].Structure}, i)
}

// MoveTo points p at cell i of any row.
func (p *Pointer) MoveTo(row Row, i int) {
	p.rec.change().Targets[p.id] = p.at(row, i)
}

// rowOf is a Row known only by its ID.
type rowOf struct {
	rec *Recorder
	id  int
}

func (r rowOf) place() (*Recorder, int) { return r.rec, r.id }
