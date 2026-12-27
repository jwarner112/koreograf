package koreograf

import (
	"strings"
	"testing"
)

// The reader finds errors in syntax before anything is checked for meaning. What
// is reported must still be whichever comes first in the source.
func TestFirstErrorWins(t *testing.T) {
	const start = "system\nA: service\nB: queue\nA -> B\n"
	for _, c := range []struct{ name, src, want string }{
		{"meaning, on an earlier line", start + "A -> C\nmark ,", "5:6: there is no component called C"},
		{"syntax, on an earlier line", start + "mark ,\nA -> C", "5:6: expected the name of a component"},
		{"meaning, earlier in a line", start + `C -> A: ,`, "5:1: there is no component called C"},
		{"meaning, earlier in a step", start + `step "x" { send A->C "hi"; swap }`, "5:20: there is no component called C"},
		{"meaning, earlier in an action", start + `step "x" { set C.x 5 }`, "5:16: expected the name of a component or message"},
		{"meaning, before text left over", start + "A -> B B", "5:1: A and B are already joined"},
		{"syntax, inside a line joined already", start + "A -> B: ,", "5:9: expected a value"},
		{"a missing arrow, before an unknown name", start + `step "x" { send C B }`, `5:19: expected "->"`},
		{"a step cut short, before what its end would check", start + "M: message { a: 1 }\nL: inspector\nstep \"x\" { inspect M via L", `7:27: expected end of line or "}"`},
	} {
		if _, err := Parse(c.src); err == nil || !strings.HasPrefix(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %s", c.name, err, c.want)
		}
	}
}

// The tree can be built without a scene, for names that mean nothing.
func TestSystemSyntaxTree(t *testing.T) {
	toks, err := lex("X -> Y: 5\nstep \"s\" { send X->Y Z; mark X.k red }\nX <->")
	if err != nil {
		t.Fatal(err)
	}
	tree := (&reader{toks: toks}).readSystem()
	if len(tree) != 3 {
		t.Fatalf("got %d statements, want 3", len(tree))
	}
	if l, ok := tree[0].body.(*lineSyntax); !ok || l.ends.to.text != "Y" || l.label.text != "5" || tree[0].bad != nil {
		t.Errorf("line: got %+v", tree[0])
	}
	step, ok := tree[1].body.(*stepSyntax)
	if !ok || len(step.actions) != 2 {
		t.Fatalf("step: got %+v", tree[1])
	}
	if e, ok := step.actions[1].body.(*emphasisSyntax); !ok || e.color.text != "red" || e.parts[0].owned.key.text != "k" || e.parts[0].owned.key.line != 2 {
		t.Errorf("mark: got %+v", step.actions[1])
	}
	if l, ok := tree[2].body.(*lineSyntax); !ok || !l.ends.joint.found() || l.ends.to.found() || tree[2].bad == nil {
		t.Errorf("unfinished line: got %+v", tree[2])
	}
}
