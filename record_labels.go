package koreograf

// A label is for people who watch, and is shown instead of a name or above a node. The checker
// ignores labels. They do not change during steps, so set one before the first Step, or for a new
// node in the step that adds it.

func (r *Recorder) labelStructure(a int, label string) {
	r.beforeSteps()
	r.scene.Structures[a].Label = label
}

func (r *Recorder) labelPointer(p int, label string) {
	r.beforeSteps()
	r.scene.PointerLabels[p] = label
}

func (r *Recorder) beforeSteps() {
	if len(r.scene.Frames) > 1 {
		panic("koreograf: set a label before the first Step")
	}
}

func (r *Recorder) labelNode(c Cell, label string) {
	if k := len(r.scene.Frames) - 2; k >= 0 && c.Index < len(r.scene.Frames[k].Order[c.Structure]) {
		panic("koreograf: set a node's label in the step that adds it")
	}
	r.scene.Structures[c.Structure].Labels[c.Index] = label
}

// SetLabel shows a label instead of the array's name.
func (a *Array[T]) SetLabel(label string) { a.rec.labelStructure(a.id, label) }

// SetLabel shows a label instead of the name.
func (e *ends[T]) SetLabel(label string) { e.row.SetLabel(label) }

// SetLabel shows a label instead of the matrix's name.
func (m *Matrix[T]) SetLabel(label string) { m.cells.SetLabel(label) }

// SetLabel shows a label instead of the list's name.
func (l *List[T]) SetLabel(label string) { l.rec.labelStructure(l.id, label) }

// SetLabel shows a label instead of the tree's name.
func (t *Tree[T]) SetLabel(label string) { t.rec.labelStructure(t.id, label) }

// SetLabel shows a label instead of the hash table's name.
func (h *Hash[K, V]) SetLabel(label string) { h.rec.labelStructure(h.id, label) }

// SetLabel shows a label instead of the graph's name.
func (g *Graph) SetLabel(label string) { g.rec.labelStructure(g.id, label) }

// SetLabel shows a label instead of the pointer's name.
func (p *Pointer) SetLabel(label string) { p.rec.labelPointer(p.id, label) }

// SetLabel shows a label instead of the pointer's name.
func (p *MatrixPointer) SetLabel(label string) { p.pointer.SetLabel(label) }

// SetLabel shows a label instead of the pointer's name.
func (p *NodePointer[N]) SetLabel(label string) { p.rec.labelPointer(p.id, label) }

// SetLabel shows a label above the node.
func (n *core[T]) SetLabel(label string) {
	n.check()
	n.rec.labelNode(n.cell, label)
}

// SetLabel shows a label instead of the node's name: inside the node, or above it once it shows a value.
// The labels of nodes in NewGraph can also be part of its spec, as in api "Order API".
func (n *GraphNode) SetLabel(label string) {
	n.check(n.graph)
	n.graph.rec.labelNode(Cell{n.graph.id, n.at}, label)
}
