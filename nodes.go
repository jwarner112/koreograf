package koreograf

import "fmt"

// Before the first Step, New and the Set link methods build the starting
// state. After it, they are recorded as part of the current step.

// core is what list and tree nodes have in common.
type core[T any] struct {
	rec   *Recorder
	cell  Cell
	value T
}

func newCore[T any](r *Recorder, structure int, v T) core[T] {
	return core[T]{r, Cell{structure, r.scene.addNode(structure, r.makeName("n"), fmt.Sprint(v))}, v}
}

// Value reads the node's value. Reads are not recorded.
func (n *core[T]) Value() T { return n.value }

// String formats the value, so that nodes can be shown in other structures.
func (n *core[T]) String() string { return fmt.Sprint(n.value) }

// SetValue changes the node's value in place.
func (n *core[T]) SetValue(v T) {
	n.check()
	n.rec.change()
	n.value = v
	n.rec.scene.write(n.cell, fmt.Sprint(v), none)
}

// Highlight marks the node's value for the current step.
func (n *core[T]) Highlight() { n.emphasize(highlight, "") }

// Mark marks the node's value until it is unmarked.
func (n *core[T]) Mark() { n.emphasize(mark, Teal) }

// MarkAs is Mark in another color. Marking again changes the color.
func (n *core[T]) MarkAs(color Color) { n.emphasize(mark, color) }

// Unmark removes the mark.
func (n *core[T]) Unmark() { n.emphasize(unmark, "") }

func (n *core[T]) emphasize(how emphasis, color Color) {
	n.check()
	n.rec.marking(how, color).emphasize(how, color, n.cell)
}

func (n *core[T]) copyFrom(from *core[T]) {
	n.check()
	from.check()
	f := n.rec.change()
	n.value = from.value
	id := f.Order[from.cell.Structure][from.cell.Index]
	n.rec.scene.write(n.cell, n.rec.scene.Values[id], id)
}

func (n *core[T]) link(field, to int) {
	n.check()
	n.rec.scene.current().Links[n.cell.Structure][n.cell.Index][field] = to
}

func (n *core[T]) remove() {
	n.check()
	n.rec.change()
	if err := n.rec.scene.removeNode(n.cell); err != nil {
		panic("koreograf: " + err.Error())
	}
}

func (n *core[T]) check() {
	if !n.rec.scene.current().alive(n.cell.Structure, n.cell.Index) {
		panic(fmt.Sprintf("koreograf: node %v has been removed", n.value))
	}
}

// indexIn returns the index of a possible link or pointer target.
func (n *core[T]) indexIn(r *Recorder, structure int) int {
	if n.rec != r || n.cell.Structure != structure {
		panic(fmt.Sprintf("koreograf: node %v belongs to another structure", n.value))
	}
	n.check()
	return n.cell.Index
}

// List is a singly linked list. It only creates and draws nodes: the list
// itself is whatever your links make it.
type List[T any] struct {
	rec  *Recorder
	id   int
	head *ListNode[T]
}

type ListNode[T any] struct {
	core[T]
	next *ListNode[T]
}

// NewList declares a list with one node per value, linked in order.
func NewList[T any](r *Recorder, name string, values []T) *List[T] {
	name = r.declare(name, "list")
	l := &List[T]{rec: r, id: r.scene.addStructure(KindList, name)}
	var last *ListNode[T]
	for _, v := range values {
		n := l.New(v)
		if last == nil {
			l.head = n
		} else {
			last.SetNext(n)
		}
		last = n
	}
	return l
}

// Head returns the first node the list was created with, or nil. It does not
// follow later changes; keep your own head variable, as in a real list.
func (l *List[T]) Head() *ListNode[T] { return l.head }

// New creates an unlinked node at the end of the row.
func (l *List[T]) New(v T) *ListNode[T] {
	return &ListNode[T]{core: newCore(l.rec, l.id, v)}
}

// Remove deletes a node that no node or pointer refers to any more.
func (l *List[T]) Remove(n *ListNode[T]) { n.remove(); n.next = nil }

// Tidy lines the nodes up in link order. It changes only the drawing.
func (l *List[T]) Tidy() {
	l.rec.change()
	l.rec.scene.tidy(l.id)
}

// Pointer declares a named pointer to a node, or to nil.
func (l *List[T]) Pointer(name string, n *ListNode[T]) *NodePointer[*ListNode[T]] {
	return newNodePointer(l.rec, l.id, name, n)
}

func (n *ListNode[T]) Next() *ListNode[T] { return n.next }

func (n *ListNode[T]) SetNext(to *ListNode[T]) {
	n.link(next, to.index(n.rec, n.cell.Structure))
	n.next = to
}

func (n *ListNode[T]) where() (*Recorder, Cell, bool) {
	if n == nil {
		return nil, Cell{}, false
	}
	return n.rec, n.cell, true
}

// CopyValue is SetValue(from.Value()), shown sliding over from its source.
func (n *ListNode[T]) CopyValue(from *ListNode[T]) { n.copyFrom(&from.core) }

func (n *ListNode[T]) index(r *Recorder, structure int) int {
	if n == nil {
		return none
	}
	return n.indexIn(r, structure)
}

// Tree is a binary tree. It only creates and draws nodes: the tree itself is
// whatever your links make it.
type Tree[T any] struct {
	rec  *Recorder
	id   int
	root *TreeNode[T]
}

type TreeNode[T any] struct {
	core[T]
	left, right *TreeNode[T]
}

// NewTree declares a tree filled from values in level order, without gaps. For
// other shapes, pass nil and use New, SetLeft and SetRight before the first Step.
func NewTree[T any](r *Recorder, name string, values []T) *Tree[T] {
	name = r.declare(name, "tree")
	t := &Tree[T]{rec: r, id: r.scene.addStructure(KindTree, name)}
	var nodes []*TreeNode[T]
	for i, v := range values {
		n := t.New(v)
		nodes = append(nodes, n)
		switch {
		case i == 0:
			t.root = n
		case i%2 == 1:
			nodes[(i-1)/2].SetLeft(n)
		default:
			nodes[(i-1)/2].SetRight(n)
		}
	}
	return t
}

// Root returns the root the tree was created with, or nil. It does not follow
// later changes; keep your own root variable, as in a real tree.
func (t *Tree[T]) Root() *TreeNode[T] { return t.root }

// New creates an unlinked node, drawn beside the tree until it is linked.
func (t *Tree[T]) New(v T) *TreeNode[T] {
	return &TreeNode[T]{core: newCore(t.rec, t.id, v)}
}

// Remove deletes a node that no node or pointer refers to any more.
func (t *Tree[T]) Remove(n *TreeNode[T]) { n.remove(); n.left, n.right = nil, nil }

// Pointer declares a named pointer to a node, or to nil.
func (t *Tree[T]) Pointer(name string, n *TreeNode[T]) *NodePointer[*TreeNode[T]] {
	return newNodePointer(t.rec, t.id, name, n)
}

func (n *TreeNode[T]) Left() *TreeNode[T]  { return n.left }
func (n *TreeNode[T]) Right() *TreeNode[T] { return n.right }

func (n *TreeNode[T]) SetLeft(to *TreeNode[T]) {
	n.link(left, to.index(n.rec, n.cell.Structure))
	n.left = to
}

func (n *TreeNode[T]) SetRight(to *TreeNode[T]) {
	n.link(right, to.index(n.rec, n.cell.Structure))
	n.right = to
}

func (n *TreeNode[T]) where() (*Recorder, Cell, bool) {
	if n == nil {
		return nil, Cell{}, false
	}
	return n.rec, n.cell, true
}

// CopyValue is SetValue(from.Value()), shown sliding over from its source.
func (n *TreeNode[T]) CopyValue(from *TreeNode[T]) { n.copyFrom(&from.core) }

func (n *TreeNode[T]) index(r *Recorder, structure int) int {
	if n == nil {
		return none
	}
	return n.indexIn(r, structure)
}

// NodePointer is a labelled arrow to a list or tree node.
type NodePointer[N interface {
	index(*Recorder, int) int
}] struct {
	rec           *Recorder
	id, structure int
}

func newNodePointer[N interface {
	index(*Recorder, int) int
}](r *Recorder, structure int, name string, n N) *NodePointer[N] {
	name = r.declare(name, "pointer")
	p := &NodePointer[N]{r, len(r.scene.Pointers), structure}
	r.scene.Pointers = append(r.scene.Pointers, name)
	f := r.scene.current()
	f.Targets = append(f.Targets, Cell{structure, n.index(r, structure)})
	return p
}

// PointAt points p at a node, or at nil.
func (p *NodePointer[N]) PointAt(n N) {
	p.rec.change().Targets[p.id] = Cell{p.structure, n.index(p.rec, p.structure)}
}
