// Breadth-first traversal of a tree, recorded as it runs.
//
//	go run ./examples/bfs -o bfs.svg
//	go run ./examples/bfs -check examples/bfs/bfs.kgf
package main

import "github.com/jwarner112/koreograf"

func main() {
	rec := koreograf.NewAlgorithm("Breadth-first traversal, recorded")
	t := koreograf.NewTree(rec, "t", []int{1, 2, 3, 4, 5, 6})
	queue := koreograf.NewQueue[*koreograf.TreeNode[int]](rec, "queue", nil)
	order := koreograf.NewQueue[int](rec, "order", nil)

	rec.Step("Start with the root")
	queue.Push(t.Root())

	for queue.Len() > 0 {
		rec.Stepf("Visit %v", queue.Peek())
		queue.Highlight()
		n := queue.Pop()
		n.Highlight()
		order.Push(n.Value())

		if n.Left() == nil && n.Right() == nil {
			continue
		}
		rec.Stepf("Queue the children of %v", n)
		for _, child := range []*koreograf.TreeNode[int]{n.Left(), n.Right()} {
			if child != nil {
				queue.Push(child)
			}
		}
	}

	koreograf.Main(rec)
}
