package koreograf

import (
	"reflect"
	"strings"
	"testing"
)

// The notation used to be written in other ways, which people and AIs may still know.
func TestOldFormsSayWhatToWrite(t *testing.T) {
	const start = "algorithm\na: array = [1, 2]\nl: list = {x: 3, y: 7}\ng: graph = {A-B}\nq: queue = []\nh: hash[2] = [0: {6}]\np: pointer at a[0]\n"
	const system = "system\nA: service\nB: service\nA -> B\n"
	for _, c := range []struct{ src, want string }{
		{start + "array b = [1]", `8:1: the name comes first, as in b: array = [1, 2]`},
		{start + "list m = [3, 7]", `8:1: the name comes first, as in m: list = {a: 3, b: 7}`},
		{start + "graph m = [A-B]", `8:1: the name comes first, as in m: graph = {A-B, C}`},
		{start + "matrix m[2][2]", `8:1: the name comes first, as in m: matrix = [[1, 2], [3, 4]]`},
		{start + "hash m[2]", `8:1: the name comes first, as in m: hash[3]`},
		{start + "pointer i -> a[0]", `8:1: the name comes first, as in i: pointer at a[0]`},
		{start + "i: pointer -> a[0]", `8:12: expected "at", as in i: pointer at a[0], found "->"`},
		{start + "m: list = [3, 7]", `8:11: a list's nodes have names, which go in braces, as in {a: 3, b: 7}`},
		{start + "m: list = {3, 7}", `8:12: a node needs a name and a value, as in a: 3`},
		{start + "m: list = {c, d}", `8:12: a node in a list needs a value, as in c: 9`},
		{start + "m: tree = [8, _, 10]", `8:11: a tree's nodes have names, which go in braces, as in {a: 3, b: 7}`},
		{start + "m: graph = [A-B]", `8:12: a graph's nodes have names, which go in braces, as in {A-B: 4, C}`},
		{start + "m: graph = {1-2}", `8:13: a name starts with a letter, as in n1; found "1"`},
		{start + "m: graph = {\"C D\"}", `8:13: a name is one word without quotes, as in n1; found "C D"`},
		{start + "m: hash[2] = [0: [6]]", `8:18: a hash table's nodes have keys, which go in braces, as in 0: {ann: 41}`},
		{start + "m: hash[2] = {0: {6}}", `8:14: buckets have numbers, which go in square brackets, as in [0: {ann: 41}]`},
		{start + "m: array = {1, 2}", `8:12: braces hold names, and this has positions, which go in square brackets, as in [1, 2]`},
		{start + "m: array = [x, y]", `8:13: text goes in quotes: write "x", not x`},
		{start + "layout g at [A: 0 0, B: 1 0]", `8:13: names go in braces, as in at {A: 0 0}`},
		{start + `step "" { push q A }`, `8:18: for text, write "A" in quotes; for a cell or node, name its structure too, as in a[0] or g{A}`},
		{start + `step "" { set a[0] = x }`, `8:22: for text, write "x" in quotes; for a cell or node, name its structure too, as in a[0] or g{x}`},
		{start + `step "" { highlight l{3} }`, `8:23: nodes go by name: the one that shows 3 is l{x}`},
		{start + `step "" { highlight l[0] }`, `8:22: nodes go in braces, as in l{A}`},
		{start + `step "" { new l{4} }`, `8:17: a name starts with a letter, as in n1; found "4"`},
		{start + `step "" { new l{z} }`, `8:17: a node in a list needs a value, as in new l{z} = 9`},
		{start + `step "" { set l{3}.next = _ }`, `8:17: nodes go by name: the one that shows 3 is l{x}`},
		{system + `C: service "The C"`, `5:12: a label comes before the colon, as in C "The C": service`},
		{system + `C: message "Hi" { a: 1 }`, `5:12: a label comes before the colon, as in C "Hi": message`},
		{system + "B -> A: yes", `5:9: text goes in quotes: write "yes", not yes`},
		{system + "C: service { a: b }", `5:17: text goes in quotes: write "b", not b`},
		{"flowchart\n" + `C: decision "Ok?"`, `2:13: a label comes before the colon, as in C "Ok?": decision`},
	} {
		_, err := Parse(c.src)
		if err == nil || err.Error() != c.want {
			t.Errorf("%s\ngot  %v\nwant %s", c.src[strings.LastIndex(c.src, "\n")+1:], err, c.want)
		}
	}
}

// A hyphen joins two names, so order-api looks like a line.
func TestNamesWithHyphens(t *testing.T) {
	for src, want := range map[string]string{
		"system\norder-api: service":                      "2:1: a name cannot contain hyphens: write order_api, not order-api",
		"system\nthe-order-api-2 \"Order API\": database": "2:1: a name cannot contain hyphens: write the_order_api_2, not the-order-api-2",
		"system\nmy-order: message { a: 1 }":              "2:1: a name cannot contain hyphens: write my_order, not my-order",
		"flowchart\nis-done \"Done?\": decision":          "2:1: a name cannot contain hyphens: write is_done, not is-done",
		"algorithm\nmy-list: list = {a: 1}":               "2:1: a name cannot contain hyphens: write my_list, not my-list",
		"algorithm\nl: list = {first-node: 1}":            "2:12: a name cannot contain hyphens: write first_node, not first-node",
		"system\nA: service { content-type: 1 }":          `2:14: a name cannot contain hyphens: write "content-type" in quotes, or content_type`,
		// One mistake is reported once, although the name is used again.
		"system\norder-api: service\nDB: database\norder-api -> DB\nstep \"x\" { highlight order-api; mark DB }":       "2:1: a name cannot contain hyphens: write order_api, not order-api",
		"algorithm\nmy-list: list = {a-b: 1}\nstep \"x\" { set my-list{a} = 2; mark my-list }":                         "2:1: a name cannot contain hyphens: write my_list, not my-list",
		"flowchart\nis-done: decision\nB: process\nis-done -> B\nstep \"x\" { visit is-done }\nstep \"y\" { visit Z }": "2:1: a name cannot contain hyphens: write is_done, not is-done\n6:18: there is no box called Z: declare it first, as in Z: process",
		// These are lines.
		"system\nA: service\nB: service\nA-B: \"TLS\"\nstep \"x\" { }": "",
		"system\nA: service\nB: service\nA - B\nstep \"x\" { }":        "",
		"system\nA: service\nB: service\nA-B: TLS":                     `4:6: text goes in quotes: write "TLS", not TLS`,
		"algorithm\ng: graph = {order-api: 4}":                         "",
	} {
		_, err := Parse(src)
		if want == "" && err != nil || want != "" && (err == nil || err.Error() != want) {
			t.Errorf("%s\ngot  %v\nwant %s", src, err, want)
		}
	}
}

// Only arrays have empty cells, but anything can be left blank.
func TestBlankValues(t *testing.T) {
	const start = "algorithm\nm: matrix = [[1, 2]]\nl: list = {a: 1}\ng: graph = {A}\nh: hash[1] = [0: {k: 5}]\nq: queue = [1]\n"
	const want = `only arrays have empty cells: write "" to leave this blank, or "_" for an underscore`
	for _, action := range []string{"set m[0][1] = %", "set l{a} = %", "set g{A} = %", "set h{k} = %", "push q %", "new l{b} = %"} {
		write := func(value string) string {
			return start + `step "s" { ` + strings.Replace(action, "%", value, 1) + " }"
		}
		if _, err := Parse(write("_")); err == nil || !strings.HasSuffix(err.Error(), want) {
			t.Errorf("%s: got %v", action, err)
		}
		d, err := Parse(write(`""`))
		if err != nil {
			t.Errorf("%s: %v", action, err)
			continue
		}
		checkSVG(t, d.Render())
	}
}

func TestRecordedNames(t *testing.T) {
	r := NewAlgorithm("")
	NewArray(r, "a1", []int{5})
	a := NewArray(r, "", []int{6})
	NewList(r, "n2", []int{7, 7})
	tr := NewTree[int](r, "", nil)
	h := NewHeap(r, "", []int{1})
	NewHash[int, int](r, "", 1)
	a.Pointer("", 0)
	r.Step("x")
	tr.New(7)
	h.Push(2)
	var names []string
	for _, st := range r.Scene().Structures {
		names = append(names, st.Name)
		if len(st.Nodes) > 0 && !strings.HasPrefix(st.Name, "h") {
			names = append(names, st.Nodes...)
		}
	}
	names = append(names, r.Scene().Pointers[0])
	if want := strings.Fields("a1 a2 n2 n1 n3 t1 n4 h1 h2 p1"); !reflect.DeepEqual(names, want) {
		t.Errorf("got %v, want %v", names, want)
	}
}

func TestRecordedGraphNamesAreWords(t *testing.T) {
	for _, f := range []func(*Recorder){
		func(r *Recorder) { NewGraph(r, "g", "1-2") },
		func(r *Recorder) { NewGraph(r, "g", "A").AddNode("C D") },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("a graph's node needs a word for a name")
				}
			}()
			f(NewAlgorithm(""))
		}()
	}
}

// The names of a recorded list's nodes are made up, so the checker must not suggest one that the
// hand-written steps use for another node.
func TestSuggestedNamesAreFree(t *testing.T) {
	r := NewAlgorithm("")
	l := NewList(r, "l", []int{3})
	r.Step("add")
	l.New(9)
	hand := mustParse(t, "algorithm\nl: list = {n2: 3}\nstep \"s\" { set l{n2} = 4 }")
	if err := Check(hand, r.Scene()); err == nil || !strings.Contains(err.Error(), "new l{n1} = 9") {
		t.Errorf("got %v", err)
	}
}
