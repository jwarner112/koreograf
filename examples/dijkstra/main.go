// Dijkstra's shortest paths, recorded as it runs. Nodes show the best distance
// found so far.
//
//	go run ./examples/dijkstra -o dijkstra.svg
//	go run ./examples/dijkstra -check examples/dijkstra/dijkstra.kgf
package main

import "github.com/jwarner112/koreograf"

func main() {
	rec := koreograf.NewAlgorithm("Dijkstra's shortest paths from A, recorded")
	g := koreograf.NewGraph(rec, "g", "A-B: 4, A-C: 1, C-B: 2, B-D: 5, C-D: 8, D-E: 3")
	g.Layout(koreograf.Map(`
		. B . D .
		A . . . E
		. C . . .
	`))
	done := koreograf.NewQueue[*koreograf.GraphNode](rec, "done", nil)

	start := g.Node("A")
	dist := map[*koreograf.GraphNode]int{start: 0}
	for _, n := range g.Nodes() {
		n.Show("∞")
	}
	start.Show(0)
	via := map[*koreograf.GraphNode]*koreograf.GraphEdge{} // the last edge of each best path
	finished := map[*koreograf.GraphNode]bool{}

	for {
		// The closest unfinished node. A heap would find it faster.
		var cur *koreograf.GraphNode
		for _, n := range g.Nodes() {
			d, seen := dist[n]
			if seen && !finished[n] && (cur == nil || d < dist[cur]) {
				cur = n
			}
		}
		if cur == nil {
			break
		}
		rec.Stepf("%s is closest, so its distance %d is final", cur, dist[cur])
		cur.Mark()
		done.Push(cur)
		finished[cur] = true

		for _, e := range cur.Edges() {
			n := e.Other(cur)
			if finished[n] {
				continue
			}
			through := dist[cur] + e.Weight()
			if best, seen := dist[n]; seen && best <= through {
				rec.Stepf("%s through %s is %d: no better", n, cur, through)
			} else {
				rec.Stepf("%s through %s is %d: better", n, cur, through)
				dist[n] = through
				via[n] = e
				n.Show(through)
			}
			e.Highlight()
		}
	}

	rec.Step("The shortest path from A to E")
	for n := g.Node("E"); n != start; n = via[n].Other(n) {
		via[n].Mark()
	}

	koreograf.Main(rec)
}
