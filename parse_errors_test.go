package koreograf

import (
	"errors"
	"testing"
)

func TestEveryError(t *testing.T) {
	const start = "algorithm\narray a = [1, 2]\nlist l = [A, B]\nqueue q = [1]\n"
	for _, c := range []struct{ name, src, want string }{
		{"one in each statement and action", "algorithm\narray a = [1 2]\nlist l = [A, A]\nstep \"x\" { swap b[0], b[1]; pop z }\nstep \"y\" { jump }",
			`2:14: expected "]", found "2"
3:14: there is already a node called "A"; give this one another name
4:17: nothing named "b" has been declared
4:33: no stack, queue or heap named "z"
5:12: unknown action "jump" (want highlight, mark, unmark, swap, set, point, push, pop, insert, new, remove, tidy or layout)`},
		{"characters that mean nothing", start + "step \"x\" { swap a[?], a[1]; highlight a[0] & }",
			"5:19: unexpected character '?'\n5:44: unexpected character '&'"},
		{"a list that is never closed", "algorithm\narray a = [1,\nlist l = [A]\nstep \"x\" { mark l{B} }",
			`3:6: expected "]", found "l"`},
		{"a step that is never closed", start + "step \"x\" { mark a[0]\nstep \"y\" { mark a[9] }",
			"6:1: expected an action or \"}\", found \"step\"\n6:19: index 9 is out of range: a has cells 0 to 1"},
		{"a step with a brace too many", start + "step \"x\" { mark a[0 }\n  mark a[1]\n}\nstep \"y\" { mark a[9] }",
			"5:21: expected \"]\", found \"}\"\n8:19: index 9 is out of range: a has cells 0 to 1"},
		{"a misplaced declaration after a broken step", start + "step \"x\" { jump }\narray b = [1]",
			`5:12: unknown action "jump" (want highlight, mark, unmark, swap, set, point, push, pop, insert, new, remove, tidy or layout)
6:1: declare every array before the first step`},
		{"a name whose declaration is wrong", "algorithm\narray a = [1 2]\nstep \"x\" { mark a[9]; mark b[0] }",
			"2:14: expected \"]\", found \"2\"\n3:28: nothing named \"b\" has been declared"},
		{"a node that could not be added", start + "step \"x\" { new l{C} = ; set l{C}.next = l{A}; mark a[9] }",
			"5:23: expected a value, found end of line\n5:54: index 9 is out of range: a has cells 0 to 1"},
		{"a push that failed", start + "step \"x\" { push q a[7]; mark q[1]; mark a[7] }",
			"5:21: index 7 is out of range: a has cells 0 to 1\n5:43: index 7 is out of range: a has cells 0 to 1"},
		{"a system", "system\nA: service\nB: servce\nC: queue\nA -> B\nA -> D\nstep \"x\" { send \"m\" from A to B; send \"m\" from A to E }",
			`3:4: expected service, database, queue, person, message or inspector, found "servce"
6:6: there is no component called D: declare it first, as in D: service
7:53: there is no component called E: declare it first, as in E: service`},
		{"no type of drawing", "array a = [1 2]\nlist l = [",
			`1:1: start with the type of drawing, as in: algorithm "My title", system "My title" or flowchart "My title"; found "array"`},
	} {
		s, err := Parse(c.src)
		if s != nil || err == nil || err.Error() != c.want {
			t.Errorf("%s: got\n%v\nwant\n%s", c.name, err, c.want)
		}
	}
}

func TestErrorsInFile(t *testing.T) {
	_, err := Parse("algorithm\narray a = []\narray = [1]")
	var all Errors
	if !errors.As(err, &all) || len(all) != 2 {
		t.Fatalf("got %v", err)
	}
	want := `x.kgf:2:12: expected a value, found "]"` + "\n" + `x.kgf:3:7: expected structure name, found "="`
	if got := all.In("x.kgf").Error(); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
