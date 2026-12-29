package koreograf

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Check compares hand-written steps with a recorded run and returns an error
// describing the first difference, or nil if they agree.
//
// It compares swaps, writes, pushes, pops, inserts, removals, links, new nodes
// and pointer moves.
// Captions, highlights, marks, tidying, layouts and steps that change nothing are ignored, as
// is anything recorded under a name that the hand-written version does not
// declare.
func Check(hand, recorded *Scene) error {
	if hand.Mode != recorded.Mode {
		return fmt.Errorf("cannot compare different types of drawing: %s and %s", hand.Mode, recorded.Mode)
	}
	if hand.Mode != ModeAlgorithm {
		return fmt.Errorf("only an algorithm can be checked: a %s has no recorded run", hand.Mode)
	}
	if len(hand.Scenarios) > 0 || len(recorded.Scenarios) > 0 {
		return fmt.Errorf("a drawing with scenarios cannot be checked yet: a recording is one run")
	}
	// The structures and pointers to compare, as IDs in each scene.
	var hs, rs, hp, rp []int
	for a, st := range hand.Structures {
		i := recorded.structure(st.Name)
		if i < 0 || recorded.Structures[i].Kind != st.Kind {
			return fmt.Errorf("the algorithm has no %s named %q", kindNames[st.Kind], st.Name)
		}
		hs, rs = append(hs, a), append(rs, i)
	}
	for p, name := range hand.Pointers {
		i := recorded.pointer(name)
		if i < 0 {
			return fmt.Errorf("the algorithm has no pointer named %q", name)
		}
		hp, rp = append(hp, p), append(rp, i)
	}
	c := checker{hand}
	mine, theirs := states(hand, hs, hp), states(recorded, rs, rp)

	for a, st := range hand.Structures {
		if st.Kind == KindHash {
			if n := recorded.Structures[rs[a]].Buckets; n != st.Buckets {
				return fmt.Errorf("%s has %d buckets, but the algorithm has %d", st.Name, st.Buckets, n)
			}
			if m, t := chains(hand, a), chains(recorded, rs[a]); m != t {
				return fmt.Errorf("%s starts differently: you have [%s], the algorithm has [%s]", st.Name, m, t)
			}
		}
		m, t := mine[0].parts[a], theirs[0].parts[a]
		if st.Kind == KindMatrix {
			columns := recorded.Structures[rs[a]].Columns
			if m, t := grid(m.start, st.Columns), grid(t.start, columns); m != t {
				return fmt.Errorf("%s starts differently: you have %s, the algorithm has %s", st.Name, m, t)
			}
		}
		if st.Kind != KindGraph && !slices.Equal(m.start, t.start) {
			return fmt.Errorf("%s starts differently: you have [%s], the algorithm has [%s]",
				st.Name, strings.Join(m.start, ", "), strings.Join(t.start, ", "))
		}
		if st.Kind == KindGraph && !slices.Equal(m.names, t.names) {
			return fmt.Errorf("%s starts differently: you have nodes [%s], the algorithm has [%s]",
				st.Name, strings.Join(m.names, ", "), strings.Join(t.names, ", "))
		}
		if !slices.Equal(m.start, t.start) { // graphs only; others were compared above
			return fmt.Errorf("%s starts differently: you show [%s] in nodes [%s], the algorithm shows [%s]",
				st.Name, strings.Join(m.start, ", "), strings.Join(m.names, ", "), strings.Join(t.start, ", "))
		}
		if !slices.Equal(m.edges, t.edges) {
			return fmt.Errorf("%s starts differently: you have edges [%s], the algorithm has [%s]",
				st.Name, joinEdges(m.edges), joinEdges(t.edges))
		}
		if !slices.Equal(m.links, t.links) {
			return fmt.Errorf("%s starts differently: it has the same values, linked in another way", st.Name)
		}
	}
	for p, name := range hand.Pointers {
		if m, t := mine[0].targets[p], theirs[0].targets[p]; m != t {
			return fmt.Errorf("%s starts differently: you have %s, the algorithm has %s",
				name, c.cell(mine[0], mine[0], m), c.cell(mine[0], mine[0], t))
		}
	}
	for k := 1; k < max(len(mine), len(theirs)); k++ {
		before := mine[k-1] // both agree up to here
		switch {
		case k >= len(mine):
			return fmt.Errorf("your steps end too early\n  algorithm, %s: %s", theirs[k].where, c.describe(before, theirs[k]))
		case k >= len(theirs):
			return fmt.Errorf("the algorithm had already finished\n  you, %s: %s", mine[k].where, c.describe(before, mine[k]))
		case !mine[k].equal(theirs[k]):
			return fmt.Errorf("first difference\n  you, %s: %s\n  algorithm, %s: %s",
				mine[k].where, c.describe(before, mine[k]), theirs[k].where, c.describe(before, theirs[k]))
		}
	}
	return nil
}

// grid arranges a matrix's values, already in notation, as the notation would.
func grid(values []string, columns int) string {
	var rows []string
	for row := range slices.Chunk(values, columns) {
		var items []string
		for _, v := range row {
			items = append(items, v)
		}
		rows = append(rows, "["+strings.Join(items, ", ")+"]")
	}
	return "[" + strings.Join(rows, ", ") + "]"
}

// chains writes a hash table's starting contents as the notation would.
func chains(s *Scene, a int) string {
	st, f := s.Structures[a], s.Frames[0]
	var out []string
	for _, chain := range f.walk(a) {
		var items []string
		for _, v := range chain {
			if v.node < st.Buckets {
				continue
			}
			name, value := st.Nodes[v.node], s.Values[f.Order[a][v.node]]
			item := nodeText(name)
			if value != name {
				item += ": " + literal(value)
			}
			items = append(items, item)
		}
		switch first := chain[0].node; {
		case first >= st.Buckets:
			out = append(out, "unlinked: {"+strings.Join(items, ", ")+"}")
		case items != nil:
			out = append(out, fmt.Sprintf("%d: {%s}", first, strings.Join(items, ", ")))
		}
	}
	return strings.Join(out, ", ")
}

// state is a frame reduced to what is compared, numbered the same way for both
// scenes.
type state struct {
	where   string
	parts   []part // one per compared structure
	targets []Cell
}

// part is the state of one structure.
type part struct {
	cells  []content
	writes []int // to each cell so far, so rewriting the same value counts
	links  []Links
	names  []string // node names
	keyed  bool     // names are part of the data, so compare them
	edges  []edgeText
	start  []string // starting values, as the notation would write them
}

// edgeText is an edge in the notation's terms, so that it does not matter which
// end of an undirected edge comes first.
type edgeText struct {
	ends, label string
	called      string // as a step names it
}

func joinEdges(edges []edgeText) string {
	var out []string
	for _, e := range edges {
		if e.label != "" {
			e.ends += ": " + literal(e.label)
		}
		out = append(out, e.ends)
	}
	return strings.Join(out, ", ")
}

// edgeTexts lists a graph's current edges in alphabetical order.
func edgeTexts(s *Scene, f Frame, a int) []edgeText {
	var out []edgeText
	for i, st := range f.Edges[a] {
		if !st.Exists {
			continue
		}
		e := s.Structures[a].Edges[i]
		from, to, joint := s.Structures[a].Nodes[e.From], s.Structures[a].Nodes[e.To], "->"
		if !e.Directed {
			joint = "-"
			from, to = min(from, to), max(from, to)
		}
		out = append(out, edgeText{from + joint + to, st.Label, "from " + from + " to " + to})
	}
	slices.SortFunc(out, func(a, b edgeText) int { return strings.Compare(a.ends, b.ends) })
	return out
}

// content is what a cell holds: the element that started at an index, so equal
// values stay distinct, or a value written later.
type content struct {
	start   int    // written or removed if negative
	written string // as the notation would write it
}

const (
	isWritten = -1
	isRemoved = -2
)

func (s state) equal(o state) bool {
	return slices.Equal(s.targets, o.targets) && slices.EqualFunc(s.parts, o.parts, func(a, b part) bool {
		return slices.Equal(a.cells, b.cells) && slices.Equal(a.writes, b.writes) && slices.Equal(a.links, b.links) &&
			slices.Equal(a.edges, b.edges) && (!a.keyed || slices.Equal(a.names, b.names))
	})
}

// numbering lists a structure's cells in a scene-independent order. Two trees
// may be equal but built in a different order, so starting nodes are numbered
// by position; later nodes follow in order of creation.
func numbering(s *Scene, a int) []int {
	var out []int
	if !s.Structures[a].Kind.linked() {
		for i := range s.size(a) {
			out = append(out, i)
		}
		return out
	}
	if s.Structures[a].Kind == KindGraph { // named nodes need no traversal
		for i := range s.Frames[0].Order[a] {
			out = append(out, i)
		}
		slices.SortFunc(out, func(i, j int) int {
			return strings.Compare(s.Structures[a].Nodes[i], s.Structures[a].Nodes[j])
		})
	} else {
		for _, tree := range s.Frames[0].walk(a) {
			for _, v := range tree {
				out = append(out, v.node)
			}
		}
	}
	// Buckets go first, so that they keep their numbers.
	slices.SortStableFunc(out, func(i, j int) int {
		n := s.Structures[a].Buckets
		return min(i, n) - min(j, n)
	})
	for i := len(s.Frames[0].Order[a]); i < len(s.Structures[a].Nodes); i++ {
		out = append(out, i)
	}
	return out
}

// states lists the distinct consecutive states of the given structures and
// pointers.
func states(s *Scene, structures, pointers []int) []state {
	order := make([][]int, len(structures))
	writes := make([][]int, len(structures))
	for n, a := range structures {
		order[n] = numbering(s, a)
	}
	renumber := func(n, i int) int {
		if at := slices.Index(order[n], i); at >= 0 {
			return at
		}
		return i // nil, or just outside an array
	}

	var out []state
	for k, f := range s.Frames {
		st := state{where: fmt.Sprintf("step %d %q", k, f.Caption)}
		for n, a := range structures {
			kind := s.Structures[a].Kind
			p := part{keyed: kind == KindGraph || kind == KindHash}
			for at, i := range order[n] {
				if i >= len(f.Order[a]) {
					break // not created yet, or popped
				}
				if at >= len(writes[n]) {
					writes[n] = append(writes[n], 0)
				}
				el := f.Order[a][i]
				value := content{start: isRemoved}
				if el != none {
					started := slices.Index(s.Frames[0].Order[a], el)
					value.start = isWritten
					if started >= 0 {
						value.start = renumber(n, started)
					} else {
						value.written = notation(s, el)
					}
					// Swaps only move elements; writes bring new ones.
					if k > 0 && i < len(s.Frames[k-1].Order[a]) && !slices.Contains(s.Frames[k-1].Order[a], el) {
						writes[n][at]++
					}
				}
				p.cells = append(p.cells, value)
				if s.Structures[a].Kind.linked() {
					l := f.Links[a][i]
					for field := range l {
						l[field] = renumber(n, l[field])
					}
					if s.Structures[a].Kind != KindGraph {
						p.links = append(p.links, l)
					}
					p.names = append(p.names, s.Structures[a].Nodes[i])
				}
			}
			for _, i := range order[n] { // even those popped since
				if i < len(s.Frames[0].Order[a]) {
					p.start = append(p.start, notation(s, s.Frames[0].Order[a][i]))
				}
			}
			p.edges = edgeTexts(s, f, a)
			p.writes = slices.Clone(writes[n])
			st.parts = append(st.parts, p)
		}
		for _, p := range pointers {
			t := f.Targets[p]
			t.Structure = slices.Index(structures, t.Structure) // -1: undeclared by hand
			if t.Structure >= 0 {
				t.Index = renumber(t.Structure, t.Index)
			}
			st.targets = append(st.targets, t)
		}
		if k == 0 || !st.equal(out[len(out)-1]) {
			out = append(out, st)
		}
	}
	return out
}

// checker describes states in the notation's own terms, using the names from
// the hand-written version wherever it has one.
type checker struct{ hand *Scene }

func (c checker) describe(from, to state) string {
	var parts []string
	add := func(format string, args ...any) { parts = append(parts, fmt.Sprintf(format, args...)) }
	for a, st := range c.hand.Structures {
		old, now := from.parts[a], to.parts[a]
		cell := func(i int) string { return c.cell(from, to, Cell{a, i}) }

		if st.Kind.ends() {
			for _, change := range describeEnds(st, old, now) {
				add("%s", change)
			}
			continue
		}

		var moved []int
		onlyWrites := true
		for i := range now.cells {
			switch {
			case i >= len(old.cells) && st.Kind == KindHeap:
				add("push %s %s", st.Name, now.text(old, i))
			case i >= len(old.cells):
				if v := now.cells[i].written; !now.keyed || literal(now.names[i]) != v {
					add("new %s = %s", cell(i), v)
				} else {
					add("new %s", cell(i))
				}
			case old.cells[i] == now.cells[i] && old.writes[i] == now.writes[i]:
			case now.cells[i].start == isRemoved:
				add("remove %s", cell(i))
			default:
				moved = append(moved, i)
				onlyWrites = onlyWrites && now.cells[i].start == isWritten
			}
		}
		value := func(i int) string { return now.text(old, i) }
		if len(moved) == 2 && slices.Equal(old.writes, now.writes[:len(old.writes)]) &&
			now.cells[moved[0]] == old.cells[moved[1]] && now.cells[moved[1]] == old.cells[moved[0]] {
			add("swap %s, %s", cell(moved[0]), cell(moved[1]))
		} else if onlyWrites {
			for _, i := range moved {
				add("set %s = %s", cell(i), value(i))
			}
		} else {
			var changed []string
			for _, i := range moved {
				changed = append(changed, cell(i)+" becomes "+value(i))
			}
			add("%s", strings.Join(changed, ", "))
		}

		if n := len(old.cells) - len(now.cells); n > 0 {
			add("pop %s%s", st.Name, times(n))
		}
		for _, e := range old.edges {
			if !slices.ContainsFunc(now.edges, func(n edgeText) bool { return n.ends == e.ends }) {
				add("remove %s{%s}", st.Name, e.called)
			}
		}
		for _, e := range now.edges {
			i := slices.IndexFunc(old.edges, func(o edgeText) bool { return o.ends == e.ends })
			switch {
			case i < 0 && e.label == "":
				add("new %s{%s}", st.Name, e.ends)
			case i < 0:
				add("new %s{%s} = %s", st.Name, e.ends, literal(e.label))
			case old.edges[i].label != e.label:
				add("set %s{%s} = %s", st.Name, e.called, literal(e.label))
			}
		}
		for i := range now.links {
			before := Links{none, none}
			if i < len(old.links) {
				before = old.links[i]
			}
			if now.cells[i].start == isRemoved {
				continue
			}
			for field, target := range now.links[i] {
				if target != before[field] && i < st.Buckets {
					add("set %s = %s", cell(i), cell(target))
				} else if target != before[field] {
					add("set %s.%s = %s", cell(i), linkNames[st.Kind][field], cell(target))
				}
			}
		}
	}
	for p, name := range c.hand.Pointers {
		if from.targets[p] != to.targets[p] && !c.carried(from, to, from.targets[p], to.targets[p]) {
			add("point %s at %s", name, c.cell(from, to, to.targets[p]))
		}
	}
	return strings.Join(parts, "; ")
}

// describeEnds explains a change to a stack or queue, whose elements never
// change order: what went, then what came.
func describeEnds(st Structure, old, now part) []string {
	if slices.Equal(old.cells, now.cells) && slices.Equal(old.writes, now.writes) {
		return nil
	}
	same := func(i, j int) bool { return old.cells[i] == now.cells[j] }
	if st.Kind == KindStack {
		same = func(i, j int) bool {
			return i == j && slices.Equal(old.cells[:i+1], now.cells[:j+1]) &&
				slices.Equal(old.writes[:i+1], now.writes[:j+1])
		}
	} else if slices.Equal(old.cells, now.cells) {
		// Something was replaced by an equal value. Say pop and push.
		same = func(i, j int) bool { return i == j+1 }
	}
	kept := commonCells(len(old.cells), len(now.cells), same)

	var out []string
	pops, removes := 0, []string{}
	for i, gone := 0, 0; i < len(old.cells); i++ {
		if slices.ContainsFunc(kept, func(k [2]int) bool { return k[0] == i }) {
			continue
		}
		if st.Kind == KindStack || i == gone {
			pops++
		} else {
			removes = append(removes, fmt.Sprintf("remove %s[%d]", st.Name, i-gone))
		}
		gone++
	}
	if pops > 0 {
		out = append(out, "pop "+st.Name+times(pops))
	}
	out = append(out, removes...)
	last := none // the last kept cell; anything after it was pushed
	if len(kept) > 0 {
		last = kept[len(kept)-1][1]
	}
	for j := range now.cells {
		if slices.ContainsFunc(kept, func(k [2]int) bool { return k[1] == j }) {
			continue
		}
		if j > last {
			out = append(out, fmt.Sprintf("push %s %s", st.Name, now.text(old, j)))
		} else {
			out = append(out, fmt.Sprintf("insert %s[%d] %s", st.Name, j, now.text(old, j)))
		}
	}
	return out
}

// commonCells pairs up the longest run of cells found in both, in order.
func commonCells(n, m int, same func(i, j int) bool) [][2]int {
	best := make([][]int, n+1) // best[i][j]: most pairs from i and j onwards
	for i := range best {
		best[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			best[i][j] = max(best[i+1][j], best[i][j+1])
			if same(i, j) {
				best[i][j] = max(best[i][j], best[i+1][j+1]+1)
			}
		}
	}
	var out [][2]int
	for i, j := 0, 0; i < n && j < m; {
		switch {
		case same(i, j) && best[i][j] == best[i+1][j+1]+1:
			out = append(out, [2]int{i, j})
			i, j = i+1, j+1
		case best[i][j] == best[i+1][j]:
			i++
		default:
			j++
		}
	}
	return out
}

// carried reports whether a pointer only moved along with its element, as
// pointers into stacks and queues do.
func (c checker) carried(from, to state, before, after Cell) bool {
	if before.Structure != after.Structure || after.Structure < 0 ||
		!c.hand.Structures[after.Structure].Kind.ends() {
		return false
	}
	old, now := from.parts[after.Structure].cells, to.parts[after.Structure].cells
	if slices.Equal(old, now) {
		return false
	}
	if before.Index == len(old) || after.Index == len(now) {
		return before.Index == len(old) && after.Index == len(now)
	}
	return before.Index >= 0 && after.Index >= 0 && old[before.Index] == now[after.Index]
}

func times(n int) string {
	if n == 1 {
		return ""
	}
	return fmt.Sprintf(" (%d times)", n)
}

// text is a cell's value as the notation would write it.
func (p part) text(before part, i int) string {
	if v := p.cells[i]; v.start < 0 {
		return v.written
	}
	return before.start[p.cells[i].start]
}

func (c checker) cell(from, to state, t Cell) string {
	if t.Structure < 0 {
		return "a structure you have not declared"
	}
	st := c.hand.Structures[t.Structure]
	if st.Columns > 0 {
		return fmt.Sprintf("%s[%d][%d]", st.Name, t.Index/st.Columns, t.Index%st.Columns)
	}
	if !st.Kind.linked() {
		return fmt.Sprintf("%s[%d]", st.Name, t.Index)
	}
	if t.Index < 0 {
		return "_"
	}
	if t.Index < st.Buckets {
		return fmt.Sprintf("%s[%d]", st.Name, t.Index)
	}
	names := from.parts[t.Structure].names
	if t.Index >= len(names) {
		names = suggested(names, to.parts[t.Structure].names)
	}
	return fmt.Sprintf("%s{%s}", st.Name, nodeText(names[t.Index]))
}

// suggested names the nodes that are new in to. The recorder made up those of lists and trees, so
// one that the hand-written steps use already becomes the next that is free.
func suggested(from, to []string) []string {
	names := slices.Clone(to)
	for i := len(from); i < len(to); i++ {
		for n := 1; slices.Contains(from, names[i]) || n > 1 && slices.Contains(names[len(from):i], names[i]); n++ {
			names[i] = fmt.Sprintf("n%d", n)
		}
	}
	return names
}

// notation writes an element as the notation would: _ if it is an empty cell.
func notation(s *Scene, id int) string {
	if s.Empty[id] {
		return "_"
	}
	return literal(s.Values[id])
}

// literal writes a value as the notation would: a number, or text in quotes.
func literal(v string) string {
	if is(v, number) {
		return v
	}
	return strconv.Quote(v)
}

// nodeText writes a node's name as the notation would. In a hash table that may be any value.
func nodeText(name string) string {
	if is(name, ident) {
		return name
	}
	return literal(name)
}

// is reports whether text is one token of this kind.
func is(text string, k kind) bool {
	toks, err := lex(text)
	return err == nil && len(toks) == 2 && toks[0].kind == k && toks[0].text == text
}

// literal writes the token as it was.
func (t token) literal() string {
	if t.kind == str {
		return strconv.Quote(t.text)
	}
	return t.text
}
