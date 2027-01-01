// Package koreograf compiles a small step notation for data structures into a
// self-contained animated SVG. It can also record a real algorithm: start with [NewAlgorithm].
//
// A program that records its own algorithms with this package can have any license. koreograf itself is under the GPL,
// version 3 or later, and so is any program that contains it and draws what its users write or describe. For a summary
// and the exact terms, see https://github.com/jwarner112/koreograf#license.
package koreograf

import (
	"fmt"
	"maps"
	"slices"
)

// Scene is a compiled program: what exists, and a full snapshot per step.
// The renderer animates by comparing consecutive snapshots.
type Scene struct {
	Mode          Mode
	Title         string
	Structures    []Structure
	Pointers      []string     // names
	PointerLabels []string     // by pointer: what is shown instead of its name, or empty
	Values        []string     // element text, indexed by element ID
	Origins       []int        // by element ID: the element it was copied from, or -1
	Empty         map[int]bool // by element ID: it stands for an array's empty cell
	Messages      []Message    // by message ID; only in a system
	Inspectors    []string     // names; only in a system
	Groups        []Group      // only in a system
	Scenarios     []Scenario   // or none, if the drawing is one path; see scenario.go
	Frames        []Frame      // Frames[0] is the initial state
}

// Mode is the type of drawing, which decides what it can contain. A source file
// names its mode first.
type Mode string

const (
	ModeAlgorithm Mode = "algorithm"
	ModeSystem    Mode = "system"    // see system.go
	ModeFlowchart Mode = "flowchart" // see flowchart.go
)

var modes = []Mode{ModeAlgorithm, ModeSystem, ModeFlowchart}

// part is what a mode that draws one graph calls its nodes.
func (m Mode) part() string {
	if m == ModeFlowchart {
		return "box"
	}
	return "component"
}

type Kind int

const (
	KindArray Kind = iota
	KindList
	KindTree
	KindStack
	KindQueue
	KindHeap
	KindGraph
	KindHash
	KindMatrix
	KindProperties // of a component or message, which has the same name; see system.go
)

// linked reports whether cells are named nodes, not places in a row.
func (k Kind) linked() bool {
	return k == KindList || k == KindTree || k == KindGraph || k == KindHash
}

// ends reports whether only the ends can change, through push and pop.
func (k Kind) ends() bool { return k == KindStack || k == KindQueue }

// grows reports whether push and pop apply.
func (k Kind) grows() bool { return k.ends() || k == KindHeap }

var kindNames = map[Kind]string{
	KindArray: "array", KindList: "list", KindTree: "tree",
	KindStack: "stack", KindQueue: "queue", KindHeap: "heap", KindGraph: "graph", KindHash: "hash", KindMatrix: "matrix",
	KindProperties: "properties",
}

// Structure is anything that holds elements in cells. The cells of lists and
// trees are nodes, which also have links. A hash table is a list per bucket, and
// a bucket is a node whose next is the first in its chain. A heap is an array that is also drawn
// as the tree its indexes imply.
type Structure struct {
	Name     string
	Label    string // what an algorithm shows instead of the name, or empty
	Kind     Kind
	Nodes    []string         // node names, in creation order, or the names of properties; else nil
	Labels   []string         // of an algorithm's nodes, for readers: each is empty or goes with the node, whatever its value
	Edges    []Edge           // of a graph, in creation order
	Buckets  int              // of a hash table: its first nodes, which hold no value
	Sections []string         // of properties: the section that each is in, or empty; nil if there are none
	Columns  int              // of a matrix, whose cells are in order row by row
	Answers  [][]string       // of a flowchart: the labels that share each edge, which is drawn once; else nil
	Shapes   []ComponentShape // of a system's components or a flowchart's boxes, by node; else nil
}

// Links are the node indexes that a node points to, or none.
type Links [2]int

// A list's next shares a slot with right, so one traversal serves both kinds.
const (
	left  = 0
	right = 1
	next  = 1
	none  = -1
)

// linkNames are the notation's names for each link slot, by kind.
var linkNames = map[Kind][]string{KindList: {"", "next"}, KindTree: {"left", "right"}, KindHash: {"", "next"}}

// Frame is the state once a step has finished.
type Frame struct {
	Caption   string
	Order     [][]int       // Order[structure][cell] is an element ID, or none if removed
	Links     [][]Links     // Links[structure][node]; empty for arrays
	Edges     [][]EdgeState // Edges[structure][edge]; empty unless a graph
	Places    [][]Point     // Places[structure][node]; empty unless a graph
	Slots     [][]int       // Slots[structure][node] is a list node's place in the row
	Targets   []Cell        // Targets[pointer]
	Highlight map[int]bool  // by element ID; lasts for this step only
	Marked    map[int]Color // by element ID; lasts until unmarked
	Sends     []Send        // the messages that travel; for this step only
	Inspects  []int         // Inspects[inspector] is the structure it shows, or none; lasts until closed
	At        int           // in a flowchart, the box that is being visited, or none
	Via       int           // the edge that led there in this step, or none
	Answer    int           // which of that edge's answers was taken, or none
}

// Cell is a position in a structure. As a pointer target, index -1 means nothing
// for nodes; rows allow one cell before the start and one past the end.
type Cell struct{ Structure, Index int }

func newScene(mode Mode, title string) *Scene {
	return &Scene{Mode: mode, Title: title, Empty: map[int]bool{}, Frames: []Frame{{Highlight: map[int]bool{}, Marked: map[int]Color{}, At: none, Via: none, Answer: none}}}
}

func (s *Scene) structure(name string) int {
	return slices.IndexFunc(s.Structures, func(st Structure) bool { return st.Name == name })
}

func (s *Scene) pointer(name string) int { return slices.Index(s.Pointers, name) }

func (s *Scene) addPointer(name string) {
	s.Pointers = append(s.Pointers, name)
	s.PointerLabels = append(s.PointerLabels, "")
}

func (s *Scene) current() *Frame { return &s.Frames[len(s.Frames)-1] }

func (s *Scene) addStructure(kind Kind, name string) int {
	s.Structures = append(s.Structures, Structure{Name: name, Kind: kind})
	f := s.current()
	f.Order = append(f.Order, nil)
	f.Links = append(f.Links, nil)
	f.Slots = append(f.Slots, nil)
	f.Edges = append(f.Edges, nil)
	f.Places = append(f.Places, nil)
	return len(s.Structures) - 1
}

// addRow adds a structure that has no links. It gives each value its own ID, so equal values stay distinguishable.
func (s *Scene) addRow(kind Kind, name string, values []string) int {
	a := s.addStructure(kind, name)
	for _, v := range values {
		s.current().Order[a] = append(s.current().Order[a], s.addElement(v, none))
	}
	return a
}

// addMatrix adds a matrix from its values, row by row.
func (s *Scene) addMatrix(name string, columns int, values []string) int {
	a := s.addRow(KindMatrix, name, values)
	s.Structures[a].Columns = columns
	return a
}

// addHash adds a hash table with empty buckets.
func (s *Scene) addHash(name string, buckets int) int {
	a := s.addStructure(KindHash, name)
	s.Structures[a].Buckets = buckets
	for i := range buckets {
		s.addNode(a, fmt.Sprintf("bucket %d", i), "")
	}
	return a
}

// isBucket reports whether c is a hash table's bucket, not one of its nodes.
func (s *Scene) isBucket(c Cell) bool {
	return c.Index >= 0 && c.Index < s.Structures[c.Structure].Buckets
}

// addNode creates an unlinked node in the newest frame.
func (s *Scene) addNode(a int, name, text string) int {
	f := s.current()
	s.Structures[a].Nodes = append(s.Structures[a].Nodes, name)
	s.Structures[a].Labels = append(s.Structures[a].Labels, "")
	f.Order[a] = append(f.Order[a], s.addElement(text, none))
	f.Links[a] = append(f.Links[a], Links{none, none})
	slot := 0
	if len(f.Slots[a]) > 0 {
		slot = slices.Max(f.Slots[a]) + 1
	}
	f.Slots[a] = append(f.Slots[a], slot)
	return len(f.Order[a]) - 1
}

// removeNode deletes a node from the newest frame. Like a garbage collector,
// it only accepts nodes that nothing refers to.
func (s *Scene) removeNode(c Cell) error {
	f := s.current()
	names := s.Structures[c.Structure].Nodes
	for i, l := range f.Links[c.Structure] {
		if i != c.Index && slices.Contains(l[:], c.Index) {
			return fmt.Errorf("cannot remove %s: %s still links to it", names[c.Index], names[i])
		}
	}
	for i, e := range s.Structures[c.Structure].Edges {
		if f.Edges[c.Structure][i].Exists && (e.From == c.Index || e.To == c.Index) {
			return fmt.Errorf("cannot remove %s: it still has an edge to %s", names[c.Index], names[e.From+e.To-c.Index])
		}
	}
	for p, t := range f.Targets {
		if t == c {
			return fmt.Errorf("cannot remove %s: pointer %s still points at it", names[c.Index], s.Pointers[p])
		}
	}
	f.Order[c.Structure][c.Index] = none
	f.Links[c.Structure][c.Index] = Links{none, none}
	f.Slots[c.Structure][c.Index] = none
	return nil
}

// tidy lines a list's nodes up in link order.
func (s *Scene) tidy(a int) {
	f, slot := s.current(), 0
	for _, chain := range f.walk(a) {
		for _, v := range chain {
			f.Slots[a][v.node] = slot
			slot++
		}
	}
}

func (s *Scene) addElement(text string, origin int) int {
	s.Values = append(s.Values, text)
	s.Origins = append(s.Origins, origin)
	return len(s.Values) - 1
}

// write replaces the element at c in the newest frame with a new one, so an
// element's text never changes. origin is the element copied from, or none.
// Before the first step there is nothing to replace yet, so it only corrects
// the starting value.
func (s *Scene) write(c Cell, text string, origin int) {
	f := s.current()
	old := f.Order[c.Structure][c.Index]
	if len(s.Frames) == 1 {
		s.Values[old] = text
		delete(s.Empty, old)
		return
	}
	id := s.addElement(text, s.settled(origin))
	f.Order[c.Structure][c.Index] = id
	// The cell keeps its emphasis when its value changes.
	if f.Highlight[old] {
		delete(f.Highlight, old)
		f.Highlight[id] = true
	}
	if color, ok := f.Marked[old]; ok {
		delete(f.Marked, old)
		f.Marked[id] = color
	}
}

// clear empties an array's cell. An empty cell still holds an element, so that
// it can be highlighted, marked and swapped like any other.
func (s *Scene) clear(c Cell) {
	s.write(c, "", none)
	s.Empty[s.current().Order[c.Structure][c.Index]] = true
}

// settled finds where an element copied during this step slides from. Animation
// starts from the previous frame, so if the source was itself written during
// this step, that is wherever its value came from.
func (s *Scene) settled(origin int) int {
	if origin >= 0 {
		if _, ok := s.Frames[len(s.Frames)-2].find(origin); !ok {
			return s.Origins[origin]
		}
	}
	return origin
}

// push appends an element to a stack, queue or heap. origin is as for write.
func (s *Scene) push(a int, text string, origin int) {
	id := s.addElement(text, s.settled(origin))
	f := s.current()
	f.Order[a] = append(f.Order[a], id)
}

// pop removes the front of a queue, or the last cell of a stack or heap.
func (s *Scene) pop(a int) error {
	st, n := s.Structures[a], len(s.current().Order[a])
	if n == 0 {
		return fmt.Errorf("cannot pop: %s is empty", st.Name)
	}
	if st.Kind == KindQueue {
		return s.takeOut(Cell{a, 0})
	}
	return s.takeOut(Cell{a, n - 1})
}

// takeOut removes a cell from a row, closing the gap. Pointers into stacks and
// queues follow their elements; those into a heap keep their index.
func (s *Scene) takeOut(c Cell) error {
	f, st := s.current(), s.Structures[c.Structure]
	if st.Kind.ends() {
		for p, t := range f.Targets {
			if t == c {
				return fmt.Errorf("cannot remove %s[%d]: pointer %s still points at it", st.Name, c.Index, s.Pointers[p])
			}
		}
		s.shiftPointers(c, -1)
	}
	f.Order[c.Structure] = slices.Delete(f.Order[c.Structure], c.Index, c.Index+1)
	return nil
}

// insert puts a new element into a queue before the one at c, or at the back.
// origin is as for write.
func (s *Scene) insert(c Cell, text string, origin int) {
	id := s.addElement(text, s.settled(origin))
	s.shiftPointers(c, 1)
	f := s.current()
	f.Order[c.Structure] = slices.Insert(f.Order[c.Structure], c.Index, id)
}

// shiftPointers moves pointers at or after c along with their elements.
func (s *Scene) shiftPointers(c Cell, by int) {
	for p := range s.current().Targets {
		if t := &s.current().Targets[p]; t.Structure == c.Structure && t.Index >= c.Index {
			t.Index += by
		}
	}
}

// size is the largest number of cells a structure ever has.
func (s *Scene) size(a int) int {
	n := 0
	for _, f := range s.Frames {
		n = max(n, len(f.Order[a]))
	}
	return n
}

// addFrame appends a copy of the last frame, without its highlights.
func (s *Scene) addFrame(caption string) *Frame {
	f := s.current().next()
	f.Caption = caption
	s.Frames = append(s.Frames, f)
	return s.current()
}

// next is a copy of a frame without what lasts for one step only.
func (last *Frame) next() Frame {
	f := Frame{Targets: slices.Clone(last.Targets), Highlight: map[int]bool{}, Marked: maps.Clone(last.Marked),
		Inspects: slices.Clone(last.Inspects), At: last.At, Via: none, Answer: none}
	for a := range last.Order {
		f.Order = append(f.Order, slices.Clone(last.Order[a]))
		f.Links = append(f.Links, slices.Clone(last.Links[a]))
		f.Slots = append(f.Slots, slices.Clone(last.Slots[a]))
		f.Places = append(f.Places, slices.Clone(last.Places[a]))
		f.Edges = append(f.Edges, slices.Clone(last.Edges[a]))
		for i := range f.Edges[a] {
			f.Edges[a][i].Highlight = false
		}
	}
	return f
}

// emphasis is what the notation's highlight, mark and unmark do.
type emphasis string

const (
	highlight emphasis = "highlight"
	mark      emphasis = "mark"
	unmark    emphasis = "unmark"
)

// Color is the color of a mark. Highlights have a color of their own.
type Color string

const (
	Teal   Color = "teal" // the usual color
	Red    Color = "red"
	Blue   Color = "blue"
	Purple Color = "purple"
	Black  Color = "black"
)

var colors = []Color{Teal, Red, Blue, Purple, Black}

// emphasize changes how a cell's element looks. Only marks have a color.
func (f *Frame) emphasize(how emphasis, color Color, c Cell) {
	id := f.Order[c.Structure][c.Index]
	switch how {
	case highlight:
		f.Highlight[id] = true
	case mark:
		f.Marked[id] = color
	case unmark:
		delete(f.Marked, id)
	}
}

// all lists everything in a structure that can be emphasized.
func (f *Frame) all(structure int) (cells []Cell, edges []*EdgeState) {
	for i, id := range f.Order[structure] {
		if id != none {
			cells = append(cells, Cell{structure, i})
		}
	}
	for i := range f.Edges[structure] {
		if e := &f.Edges[structure][i]; e.Exists {
			edges = append(edges, e)
		}
	}
	return cells, edges
}

// unmarkAll clears every mark in the drawing.
func (f *Frame) unmarkAll() {
	clear(f.Marked)
	for _, edges := range f.Edges {
		for i := range edges {
			edges[i].Marked = ""
		}
	}
}

func (e *EdgeState) emphasize(how emphasis, color Color) {
	switch how {
	case highlight:
		e.Highlight = true
	case mark:
		e.Marked = color
	case unmark:
		e.Marked = ""
	}
}

// find returns the cell holding an element.
func (f *Frame) find(id int) (Cell, bool) {
	for a, order := range f.Order {
		if i := slices.Index(order, id); i >= 0 {
			return Cell{a, i}, true
		}
	}
	return Cell{}, false
}

// alive reports whether a cell exists in this frame.
func (f *Frame) alive(a, i int) bool {
	return i >= 0 && i < len(f.Order[a]) && f.Order[a][i] != none
}

type visit struct{ node, depth int }

// walk visits every node once: each tree in order (left, node, right), and so
// each list in link order. It tolerates the shared nodes and cycles that occur
// while an algorithm is part-way through relinking.
func (f *Frame) walk(a int) [][]visit {
	hasParent := make([]bool, len(f.Links[a]))
	for _, l := range f.Links[a] {
		for _, to := range l {
			if to != none {
				hasParent[to] = true
			}
		}
	}
	seen := make([]bool, len(f.Links[a]))
	var out [][]visit
	var tree []visit
	var descend func(i, depth int)
	descend = func(i, depth int) {
		if i == none || seen[i] {
			return
		}
		seen[i] = true
		descend(f.Links[a][i][left], depth+1)
		tree = append(tree, visit{i, depth})
		descend(f.Links[a][i][right], depth+1)
	}
	for _, cyclic := range []bool{false, true} { // cycles have no root, so go last
		for i := range f.Links[a] {
			if f.alive(a, i) && !seen[i] && (cyclic || !hasParent[i]) {
				tree = nil
				descend(i, 0)
				out = append(out, tree)
			}
		}
	}
	return out
}
