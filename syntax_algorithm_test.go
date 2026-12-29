package koreograf

import (
	"strings"
	"testing"
)

// As TestFirstErrorWins, for algorithms. What a cell's brackets may hold depends
// on the structure, so those errors are found only once its kind is known.
func TestFirstErrorWinsInAlgorithms(t *testing.T) {
	const start = "algorithm\na: array = [1, _]\nm: matrix = [[1, 2]]\ns: stack = [1]\nl: list = {x: \"x\", y: \"y\"}\nh: hash[2] = [1: {k}]\ng: graph = {A-B}\n"
	for _, c := range []struct{ name, src, want string }{
		{"meaning, on an earlier line", start + "p: pointer at b[0]\nq: pointer ,", `8:15: nothing named "b" has been declared`},
		{"syntax, on an earlier line", start + "q: pointer ,\np: pointer at b[0]", `8:12: expected "at"`},
		{"meaning, before a list is cut short", start + "n: list = {x: \"x\", x: ,}", `8:20: there is already a node called "x"`},
		{"meaning, earlier in an action", start + `step "" { set l{z}.next 5 }`, `8:17: l has no node called "z"`},
		{"a graph without a name", start + "= {A}", "8:1: expected a structure"},
		{"a word for another structure's index", start + "p: pointer at a[top]", `8:17: expected an index, found "top"`},
		{"a row that is not closed", start + `step "" { highlight m[0 [1] }`, "8:25: expected a row and a column"},
		{"a row without a column", start + `step "" { set m[0] = 5 }`, "8:20: expected a row and a column"},
		{"a second index where nothing may follow", start + `step "" { highlight a[0][1] }`, `8:25: expected end of line or "}", found "["`},
		{"the same, before the first step", start + "mark a[0][1]", `8:10: expected end of line, found "["`},
		{"the same, where = should follow", start + `step "" { set a[0][1] = 5 }`, `8:19: expected "=", found "["`},
		{"the same, but the stack matters first", start + `step "" { set s[0][1] = 5 }`, "8:15: stack and queue elements cannot be changed"},
		{"a value where a bucket needs a node", start + `step "" { set h[0] = 5 }`, "8:22: expected a node or _"},
		{"a semicolon in a list", start + "n: array = [1;, 2]", `8:14: separate the items of a list with ",", not ";"`},
		{"_ as a name", start + "_: array = [1]", `8:1: _ means that nothing is there, so it cannot be a name`},
		{"a hexadecimal number", start + "n: array = [0x1p4]", `8:13: invalid number "0x1p4"`},
		{"a range of buckets", start + `step "" { highlight h[0..1] }`, "8:24: nodes and buckets have no ranges"},
	} {
		if _, err := Parse(c.src); err == nil || !strings.HasPrefix(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %s", c.name, err, c.want)
		}
	}
}

// The tree can be built without a scene, for names that mean nothing.
func TestAlgorithmSyntaxTree(t *testing.T) {
	tree := mustRead(t, "algorithm\nl: list = {x: \"z\", y: 5}\nstep \"s\" { mark m[0..1][2] red; set l{x}.next = _ }")
	if len(tree) != 2 {
		t.Fatalf("got %d statements, want 2", len(tree))
	}
	if l, ok := tree[0].body.(*nodesSyntax); !ok || len(l.items) != 2 || l.items[0].value.text != "z" || l.items[1].value.text != "5" {
		t.Errorf("list: got %+v", tree[0])
	}
	step, ok := tree[1].body.(*stepSyntax)
	if !ok || len(step.actions) != 2 || tree[1].bad != nil {
		t.Fatalf("step: got %+v", tree[1])
	}
	if m, ok := step.actions[0].body.(*markSyntax); !ok || m.color.text != "red" || m.parts[0].cell.first.to.text != "1" || m.parts[0].cell.second.from.text != "2" {
		t.Errorf("mark: got %+v", step.actions[0])
	}
	if s, ok := step.actions[1].body.(*assignSyntax); !ok || s.link.text != "next" || s.source.first.kind != nothing {
		t.Errorf("set: got %+v", step.actions[1])
	}
	tree = mustRead(t, "algorithm\nl: list = {x: \"x\"}\np: pointer at")
	if p, ok := tree[1].body.(*pointerSyntax); !ok || p.name.text != "p" || p.target.cell.name.found() || tree[1].bad == nil {
		t.Errorf("unfinished pointer: got %+v", tree[1])
	}
}

func mustRead(t *testing.T, src string) []statement {
	t.Helper()
	_, tree, err := read(scan(src))
	if err != nil {
		t.Fatal(err)
	}
	return tree
}
