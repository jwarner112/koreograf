// Kahn's topological sort, recorded as it runs: an order to put clothes on. Nodes show how many things
// must still go on before them.
//
//	go run ./examples/getting-dressed -o getting-dressed.svg
//	go run ./examples/getting-dressed -check examples/getting-dressed/getting-dressed.kgf
package main

import "github.com/jwarner112/koreograf"

func main() {
	rec := koreograf.NewAlgorithm("Getting dressed, recorded")
	g := koreograf.NewGraph(rec, "g", `socks "Socks", trousers "Trousers", shoes "Shoes", belt "Belt",
		socks->shoes, trousers->shoes, trousers->belt`)
	g.SetLabel("Clothes")
	g.Layout(koreograf.Map(`
		socks    shoes
		trousers belt
	`))
	ready := koreograf.NewQueue[string](rec, "ready", nil)
	ready.SetLabel("Can go on now")
	order := koreograf.NewQueue[string](rec, "order", nil)
	order.SetLabel("In order")

	label := map[string]string{"socks": "Socks", "trousers": "Trousers", "shoes": "Shoes", "belt": "Belt"}
	node := map[string]*koreograf.GraphNode{}
	waits := map[*koreograf.GraphNode]int{}
	for _, n := range g.Nodes() {
		node[label[n.Name()]] = n
		for _, e := range n.Edges() {
			waits[e.To()]++
		}
	}
	for _, n := range g.Nodes() {
		n.Show(waits[n])
	}

	rec.Step("These wait for nothing")
	for _, n := range g.Nodes() {
		if waits[n] == 0 {
			ready.Push(label[n.Name()])
		}
	}
	for ready.Len() > 0 {
		rec.Stepf("Put on: %s", ready.Peek())
		name := ready.Pop()
		order.Push(name)
		n := node[name]
		n.Mark()
		for _, e := range n.Edges() {
			to := e.To()
			waits[to]--
			rec.Stepf("%s: still waits for %d", label[to.Name()], waits[to])
			e.Highlight()
			to.Show(waits[to])
			if waits[to] == 0 {
				ready.Push(label[to.Name()])
			}
		}
	}

	koreograf.Main(rec)
}
