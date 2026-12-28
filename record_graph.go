package koreograf

import (
	"fmt"
	"strconv"
)

// Graph is a recorded graph. Nodes are known by name and may show any value.
type Graph struct {
	rec   *Recorder
	id    int
	nodes []*GraphNode
	edges []*GraphEdge
}

// GraphNode is a node of a Graph. Printed or pushed onto a stack or queue, it
// shows its name.
type GraphNode struct {
	graph *Graph
	at    int
	name  string
}

// GraphEdge is an edge of a Graph.
type GraphEdge struct {
	graph    *Graph
	index    int
	from, to *GraphNode
	directed bool
}

// NewGraph declares a graph from the notation's list of edges and nodes, such
// as "A-B: 4, B->C, D". It is drawn as a Circle unless Layout is called.
func NewGraph(r *Recorder, name, spec string) *Graph {
	name = r.declare(name, "graph")
	g := &Graph{rec: r, id: r.scene.addStructure(KindGraph, name)}
	toks, err := lex("{" + spec + "}")
	if err == nil {
		p := &parser{reader: reader{toks: toks}, scene: r.scene}
		items, bad := p.readGraphItems()
		err = statement{bad: bad}.outcome(p.graphItems(g.id, items))
	}
	if err != nil {
		panic(fmt.Sprintf("koreograf: graph %s: %v", name, err))
	}
	for i, n := range g.structure().Nodes {
		g.nodes = append(g.nodes, &GraphNode{g, i, n})
	}
	for i, e := range g.structure().Edges {
		g.edges = append(g.edges, &GraphEdge{g, i, g.nodes[e.From], g.nodes[e.To], e.Directed})
	}
	return g
}

func (g *Graph) structure() *Structure { return &g.rec.scene.Structures[g.id] }

// Layout arranges the nodes. Before the first Step it sets the starting
// layout; later it is part of the current step, and the nodes glide over.
func (g *Graph) Layout(l Layout) { g.rec.placer.set(g.id, l) }

// Nodes returns the current nodes, in the order they were first mentioned.
func (g *Graph) Nodes() []*GraphNode {
	var out []*GraphNode
	for _, n := range g.nodes {
		if g.rec.scene.current().alive(g.id, n.at) {
			out = append(out, n)
		}
	}
	return out
}

// Node returns the node with this name, or nil.
func (g *Graph) Node(name string) *GraphNode {
	for _, n := range g.Nodes() {
		if n.name == name {
			return n
		}
	}
	return nil
}

// AddNode creates a node without edges. The layout runs again to fit it in.
func (g *Graph) AddNode(name string) *GraphNode {
	if !is(name, ident) {
		panic(fmt.Sprintf("koreograf: %q cannot be a node's name, which is one word that starts with a letter", name))
	}
	if g.Node(name) != nil {
		panic(fmt.Sprintf("koreograf: there is already a node called %s", name))
	}
	n := &GraphNode{g, g.rec.scene.addNode(g.id, name, name), name}
	g.nodes = append(g.nodes, n)
	return n
}

// RemoveNode deletes a node that has no edges and no pointers.
func (g *Graph) RemoveNode(n *GraphNode) {
	n.check(g)
	g.rec.change()
	if err := g.rec.scene.removeNode(Cell{g.id, n.at}); err != nil {
		panic("koreograf: " + err.Error())
	}
}

// AddEdge joins two nodes both ways. The label, often a weight, may be "".
func (g *Graph) AddEdge(from, to *GraphNode, label string) *GraphEdge {
	return g.addEdge(from, to, false, label)
}

// AddArrow joins two nodes one way.
func (g *Graph) AddArrow(from, to *GraphNode, label string) *GraphEdge {
	return g.addEdge(from, to, true, label)
}

func (g *Graph) addEdge(from, to *GraphNode, directed bool, label string) *GraphEdge {
	from.check(g)
	to.check(g)
	i, err := g.rec.scene.addEdge(g.id, Edge{From: from.at, To: to.at, Directed: directed}, label)
	if err != nil {
		panic("koreograf: " + err.Error())
	}
	e := &GraphEdge{g, i, from, to, directed}
	g.edges = append(g.edges, e)
	return e
}

// RemoveEdge deletes an edge.
func (g *Graph) RemoveEdge(e *GraphEdge) {
	e.check()
	g.rec.change()
	g.rec.scene.removeEdge(g.id, e.index)
}

// Pointer declares a named pointer to a node, or to nil.
func (g *Graph) Pointer(name string, n *GraphNode) *NodePointer[*GraphNode] {
	return newNodePointer(g.rec, g.id, name, n)
}

func (n *GraphNode) Name() string   { return n.name }
func (n *GraphNode) String() string { return n.name }

// Edges returns the edges that can be followed from n, in creation order.
func (n *GraphNode) Edges() []*GraphEdge {
	var out []*GraphEdge
	for _, e := range n.graph.edges {
		if e.exists() && (e.from == n || e.to == n && !e.directed) {
			out = append(out, e)
		}
	}
	return out
}

// Show changes the value displayed in the node. The name then appears beside it.
func (n *GraphNode) Show(value any) {
	n.check(n.graph)
	if len(n.graph.rec.scene.Frames) == 1 {
		s := n.graph.rec.scene
		s.Values[s.current().Order[n.graph.id][n.at]] = fmt.Sprint(value)
		return
	}
	n.graph.rec.scene.write(Cell{n.graph.id, n.at}, fmt.Sprint(value), none)
}

// Highlight marks the node for the current step.
func (n *GraphNode) Highlight() { n.emphasize(highlight, "") }

// Mark marks the node until it is unmarked.
func (n *GraphNode) Mark() { n.emphasize(mark, Teal) }

// MarkAs is Mark in another color. Marking again changes the color.
func (n *GraphNode) MarkAs(color Color) { n.emphasize(mark, color) }

// Unmark removes the mark.
func (n *GraphNode) Unmark() { n.emphasize(unmark, "") }

func (n *GraphNode) emphasize(how emphasis, color Color) {
	n.check(n.graph)
	n.graph.rec.marking(how, color).emphasize(how, color, Cell{n.graph.id, n.at})
}

func (n *GraphNode) check(g *Graph) {
	if n == nil {
		panic("koreograf: nil graph node")
	}
	if n.graph != g {
		panic(fmt.Sprintf("koreograf: node %s belongs to another graph", n.name))
	}
	if !g.rec.scene.current().alive(g.id, n.at) {
		panic(fmt.Sprintf("koreograf: node %s has been removed", n.name))
	}
}

func (n *GraphNode) where() (*Recorder, Cell, bool) {
	if n == nil {
		return nil, Cell{}, false
	}
	return n.graph.rec, Cell{n.graph.id, n.at}, true
}

func (n *GraphNode) index(r *Recorder, structure int) int {
	if n == nil {
		return none
	}
	if n.graph.rec != r || n.graph.id != structure {
		panic(fmt.Sprintf("koreograf: node %s belongs to another structure", n.name))
	}
	n.check(n.graph)
	return n.at
}

// From and To are the edge's ends as declared.
func (e *GraphEdge) From() *GraphNode { return e.from }
func (e *GraphEdge) To() *GraphNode   { return e.to }

// Other returns the end that is not n.
func (e *GraphEdge) Other(n *GraphNode) *GraphNode {
	if n == e.from {
		return e.to
	}
	return e.from
}

func (e *GraphEdge) state() *EdgeState {
	return &e.graph.rec.scene.current().Edges[e.graph.id][e.index]
}

func (e *GraphEdge) exists() bool { return e.state().Exists }

func (e *GraphEdge) check() {
	if !e.exists() {
		panic(fmt.Sprintf("koreograf: the edge between %s and %s has been removed", e.from, e.to))
	}
}

func (e *GraphEdge) Label() string { return e.state().Label }

// Weight is the label as a whole number, or 1 for an edge without a label.
func (e *GraphEdge) Weight() int {
	e.check()
	if e.Label() == "" {
		return 1
	}
	w, err := strconv.Atoi(e.Label())
	if err != nil {
		panic(fmt.Sprintf("koreograf: the edge between %s and %s has label %q, not a whole number", e.from, e.to, e.Label()))
	}
	return w
}

// SetLabel changes the edge's label.
func (e *GraphEdge) SetLabel(label string) {
	e.check()
	e.graph.rec.change()
	e.state().Label = label
}

// Highlight marks the edge for the current step.
func (e *GraphEdge) Highlight() { e.emphasize(highlight, "") }

// Mark marks the edge until it is unmarked.
func (e *GraphEdge) Mark() { e.emphasize(mark, Teal) }

// MarkAs is Mark in another color. Marking again changes the color.
func (e *GraphEdge) MarkAs(color Color) { e.emphasize(mark, color) }

// Unmark removes the mark.
func (e *GraphEdge) Unmark() { e.emphasize(unmark, "") }

func (e *GraphEdge) emphasize(how emphasis, color Color) {
	e.check()
	e.graph.rec.marking(how, color)
	e.state().emphasize(how, color)
}
