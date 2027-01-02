package koreograf

import (
	"reflect"
	"testing"
)

const continueAlgorithm = "algorithm\na: array = [1, 2, 3]\ng: graph = {A-B}\n"
const continueSystem = "system\nA: service\nmark: service\nA -> mark\n"
const continueFlowchart = "flowchart\nA: process\nB: process\nA -> B\n"

// A line break after a comma means nothing.
func TestCommaContinuesLine(t *testing.T) {
	for _, c := range []struct{ long, short string }{
		{continueAlgorithm + "step \"x\" {\n highlight a[0],\n  a[1],\n\n g{A}, # why\n  g{from A to B}\n}", continueAlgorithm + `step "x" { highlight a[0], a[1], g{A}, g{from A to B} }`},
		{continueAlgorithm + "mark a[0],\n a[1] red\nstep \"x\" { unmark a[0],\n a[1]; swap a[0],\n a[2] }", continueAlgorithm + "mark a[0], a[1] red\nstep \"x\" { unmark a[0], a[1]; swap a[0], a[2] }"},
		{continueSystem + "mark A,\n mark red\nstep \"x\" { highlight A,\n from A to mark }", continueSystem + "mark A, mark red\nstep \"x\" { highlight A, from A to mark }"},
		{continueFlowchart + "step \"x\" { mark A,\n B blue }", continueFlowchart + `step "x" { mark A, B blue }`},
	} {
		if a, b := mustParse(t, c.long), mustParse(t, c.short); !reflect.DeepEqual(a, b) {
			t.Errorf("not the same as on one line:\n%s", c.long)
		}
	}
}

func TestCommaErrors(t *testing.T) {
	const more = `: expected more after this ",": write it on the next line, or remove the ","`
	for _, c := range []struct{ src, want string }{
		{continueAlgorithm + "step \"x\" {\n highlight a[0],\n}", "5:16" + more},
		{continueAlgorithm + "step \"x\" {\n highlight a[0],\n mark a[9]\n}", "5:16" + more + "\n6:9: index 9 is out of range: a has cells 0 to 2"},
		{continueAlgorithm + "step \"x\" {\n swap a[0],\n mark a[1]\n}", "5:11" + more},
		{continueAlgorithm + "mark a[0],\nstep \"x\" { mark a[9] }", "4:10" + more + "\n5:19: index 9 is out of range: a has cells 0 to 2"},
		{continueSystem + "step \"x\" {\n highlight A,\n send \"m\" from A to mark\n}", "6:13" + more},
		{continueAlgorithm + `step "x" { highlight a[0], }`, `4:28: expected a cell like a[0], found "}"`},
		{continueAlgorithm + `step "x" { highlight a[0],; mark a[1] }`, `4:27: expected a cell like a[0], found end of line`},
		// The rest of a list is not taken for new actions once something in it is wrong.
		{continueAlgorithm + "step \"x\" {\n highlight a[x],\n  a[1]\n mark a[9]\n}", "5:14: expected an index, found \"x\"\n7:9: index 9 is out of range: a has cells 0 to 2"},
		{continueAlgorithm + "mark a[x],\n a[1]\na: array = [1]", "4:8: expected an index, found \"x\"\n6:1: \"a\" is already declared"},
	} {
		if _, err := Parse(c.src); err == nil || err.Error() != c.want {
			t.Errorf("%s\ngot\n%v\nwant\n%s", c.src, err, c.want)
		}
	}
}

// The last item of a list in brackets may have a comma, but only if the bracket closes on a later line.
func TestLastComma(t *testing.T) {
	for _, c := range []struct{ long, short string }{
		{"algorithm\na: array = [\n 1,\n 2, # two\n\n]", "algorithm\na: array = [1, 2]"},
		{"algorithm\nm: matrix = [\n [1, 2],\n [3,\n 4,\n ],\n]", "algorithm\nm: matrix = [[1, 2], [3, 4]]"},
		{"algorithm\nh: hash[2] = [\n 0: {\n 2,\n },\n]", "algorithm\nh: hash[2] = [0: {2}]"},
		{"algorithm\ng: graph = {\n A-B: 1,\n}\nlayout g at {\n A: 0 0,\n B: 1 0,\n}", "algorithm\ng: graph = {A-B: 1}\nlayout g at {A: 0 0, B: 1 0}"},
		{"system\nA: service\nG: group {\n A,\n}", "system\nA: service\nG: group { A }"},
	} {
		if a, b := mustParse(t, c.long), mustParse(t, c.short); !reflect.DeepEqual(a, b) {
			t.Errorf("not the same as on one line:\n%s", c.long)
		}
	}
	for _, src := range []string{"a: array = [1, 2,]", "a: array = [1, 2\n,]", "a: array = [1,\n,\n]", "a: array = [1,;\n]", "q: queue = [\n,\n]"} {
		if _, err := Parse("algorithm\n" + src); err == nil {
			t.Errorf("should be a mistake:\n%s", src)
		}
	}
}
