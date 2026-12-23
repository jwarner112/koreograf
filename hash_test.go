package koreograf

import (
	"reflect"
	"strings"
	"testing"
)

func TestHashParse(t *testing.T) {
	s := mustParse(t, `algorithm
		hash h[3] = [2: [5, apple: 7], 0: []]
		pointer p -> h[bucket 0]
		step "s" { highlight h[bucket 2]; new h[bucket] = 1; set h[bucket 0] = h[bucket]; set h[5].next = nil }
		step "t" { move p -> h[apple]; mark h[bucket 0]; set h[bucket 2] = nil }`)
	first, one, two := s.Frames[0].Links[0], s.Frames[1], s.Frames[2]
	// Buckets are nodes 0 to 2, then come 5, apple and one named "bucket".
	if first[0][next] != none || first[2][next] != 3 || first[3][next] != 4 || first[4][next] != none {
		t.Errorf("starting links: %v", first)
	}
	if one.Links[0][0][next] != 5 || one.Links[0][3][next] != none || !one.Highlight[one.Order[0][2]] {
		t.Errorf("after s: %+v", one)
	}
	if two.Links[0][2][next] != none || two.Targets[0] != (Cell{0, 4}) || !two.Marked[two.Order[0][0]] {
		t.Errorf("after t: %+v", two)
	}
	checkSVG(t, Render(s))
	checkSVG(t, Render(mustParse(t, "algorithm\nhash h[1]")))
	checkSVG(t, Render(mustParse(t, "algorithm\nhash h[2] = []")))
}

func TestHashErrors(t *testing.T) {
	const head = "algorithm\nhash h[2] = [1: [a, b]]\nlist l = [1]\nstack s = []\n"
	for body, want := range map[string]string{
		"highlight h[bucket 2]":         "h has buckets 0 to 1",
		"highlight h[bucket a]":         "a bucket number",
		"highlight h[\"bucket 1\"]":     "no node called",
		"highlight h[c]":                "no node called",
		"highlight l[bucket 1]":         "no node called",
		"new h[a]":                      "already a node",
		"remove h[a]":                   "bucket 1 still links to it",
		"remove h[b]":                   "a still links to it",
		"remove h[bucket 0]":            "buckets cannot be removed",
		"swap h[a], h[bucket 0]":        "buckets hold links",
		"swap h[bucket 0], h[bucket 1]": "buckets hold links",
		"set h[bucket 0] = 5":           "expected a node or nil",
		"set h[bucket 0] = l[1]":        "within one structure",
		"set h[bucket 0].next = h[a]":   "itself a link",
		"set h[a].next = h[bucket 0]":   "not a bucket",
		"set h[a].left = nil":           "no link named",
		"push s h[bucket 0]":            "no value to copy",
		"tidy h":                        "only lists",
		"push h 1":                      "no stack",
	} {
		_, err := Parse(head + "step \"s\" { " + body + " }")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", body, err, want)
		}
	}
	for src, want := range map[string]string{
		"hash h = [1]":               "expected \"[\"",
		"hash h[0]":                  "at least one bucket",
		"hash h[1.5]":                "whole number",
		"hash h[2] = [2: [a]]":       "buckets 0 to 1",
		"hash h[2] = [1: [a, a]]":    "already a node",
		"hash h[2] = [1: a]":         "expected \"[\"",
		"hash h[2] = [1: [a], 1: b]": "already filled",
	} {
		if _, err := Parse("algorithm\n" + src); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", src, err, want)
		}
	}
}

func TestHashLayout(t *testing.T) {
	s := mustParse(t, `algorithm
		hash h[3] = [0: [a, b], 2: [c]]
		step "detach a" { set h[bucket 0] = h[b] }
		step "front" { new h[d]; set h[d].next = h[c]; set h[bucket 2] = h[d] }`)
	l := newLayout(s)
	at := func(k, i int) point { return l.pos[0][k][i] }
	const a, b, c, d = 3, 4, 5, 6
	for k := range s.Frames {
		for i := range 3 { // buckets stay in one column
			if at(k, i) != at(0, i) || at(k, i).x != at(k, 0).x || i > 0 && at(k, i).y < at(k, i-1).y+cellH {
				t.Errorf("frame %d: bucket %d is at %v", k, i, at(k, i))
			}
		}
	}
	if at(0, a).y != at(0, 0).y || at(0, b).x <= at(0, a).x || at(0, c).y != at(0, 2).y {
		t.Error("chains should run along their bucket's row")
	}
	if at(1, b) != at(0, a) || at(1, a).y <= at(1, 2).y {
		t.Errorf("b should close the gap and a should wait below: %v, %v", at(1, b), at(1, a))
	}
	if at(2, d) != at(1, c) || at(2, c).x <= at(2, d).x {
		t.Error("d should push c along")
	}
	for k := range s.Frames {
		for i := range l.pos[0][k] {
			for j := range i {
				if s.Frames[k].alive(0, i) && s.Frames[k].alive(0, j) && at(k, i) == at(k, j) {
					t.Errorf("frame %d: %d and %d overlap", k, i, j)
				}
			}
		}
	}
	checkSVG(t, Render(s))
}

// Chains pass through broken shapes while relinking; drawing must cope.
func TestBrokenChainsRender(t *testing.T) {
	checkSVG(t, Render(mustParse(t, `algorithm
		hash h[2] = [0: [a, b], 1: [c]]
		step "shared" { set h[c].next = h[b] }
		step "one node, two buckets" { set h[bucket 1] = h[a] }
		step "cycle" { set h[b].next = h[a] }
		step "loose cycle" { set h[bucket 0] = nil; set h[bucket 1] = nil }
		step "itself" { set h[b].next = h[b] }`)))
}

func TestRecordedHashMatchesNotation(t *testing.T) {
	r := NewAlgorithm("")
	h := NewHash[string, int](r, "h", 2)
	a, b := h.New("a", 1), h.New("b", 2)
	h.SetBucket(1, a)
	a.SetNext(b)
	p := h.Pointer("p", a)
	r.Step("s")
	h.HighlightBucket(0)
	h.MarkBucket(1)
	c := h.New("c", 3)
	h.SetBucket(0, c)
	c.CopyValue(b)
	r.Step("t")
	h.UnmarkBucket(1)
	p.Move(nil)
	h.SetBucket(1, b)
	a.SetNext(nil)
	h.Remove(a)
	b.SetValue(9)
	want := mustParse(t, `algorithm
		hash h[2] = [1: [a: 1, b: 2]]
		pointer p -> h[a]
		step "s" { highlight h[bucket 0]; mark h[bucket 1]; new h[c] = 3; set h[bucket 0] = h[c]; set h[c] = h[b] }
		step "t" { unmark h[bucket 1]; move p -> nil; set h[bucket 1] = h[b]; set h[a].next = nil; remove h[a]; set h[b] = 9 }`)
	if !reflect.DeepEqual(r.Scene(), want) {
		t.Errorf("got %+v\nwant %+v", r.Scene(), want)
	}
	if h.Bucket(1) != b || h.Bucket(0) != c || c.Value() != 2 || c.Key() != "c" || h.Len() != 2 {
		t.Error("changes should apply to the real table")
	}
}

func TestCheckHash(t *testing.T) {
	// Recorded in another order: b was put in front of a.
	r := NewAlgorithm("")
	h := NewHash[string, int](r, "h", 2)
	a, b := h.New("a", 1), h.New("b", 2)
	h.SetBucket(1, b)
	b.SetNext(a)
	r.Step("add")
	n := h.New("c", 3)
	h.SetBucket(0, n)
	r.Step("drop")
	b.SetNext(nil)
	h.Remove(a)

	const head = "algorithm\nhash h[2] = [1: [b: 2, a: 1]]\n"
	const drop = "\nstep \"y\" { set h[b].next = nil; remove h[a] }"
	for _, c := range []struct{ name, src, want string }{
		{"same", head + `step "x" { new h[c] = 3; set h[bucket 0] = h[c] }` + drop, ""},
		{"highlights are ignored", head + `step "look" { highlight h[bucket 1] }
			step "x" { new h[c] = 3; set h[bucket 0] = h[c] }` + drop, ""},
		{"wrong end", head + `step "x" { new h[c] = 3; set h[a].next = h[c] }`,
			"you, step 1 \"x\": new h[c] = 3; set h[a].next = h[c]\n  algorithm, step 1 \"add\": new h[c] = 3; set h[bucket 0] = h[c]"},
		{"wrong key", head + `step "x" { new h[d] = 3; set h[bucket 0] = h[d] }`, "you, step 1 \"x\": new h[d] = 3"},
		{"wrong value", head + `step "x" { new h[c] = 4; set h[bucket 0] = h[c] }`, "new h[c] = 4"},
		{"other size", "algorithm\nhash h[3]", "h has 3 buckets, but the algorithm has 2"},
		{"other order", "algorithm\nhash h[2] = [1: [a: 1, b: 2]]", "you have [1: [a: 1, b: 2]], the algorithm has [1: [b: 2, a: 1]]"},
		{"other bucket", "algorithm\nhash h[2] = [0: [b: 2, a: 1]]", "you have [0: [b: 2, a: 1]]"},
		{"other start key", "algorithm\nhash h[2] = [1: [b: 2, z: 1]]", "z: 1"},
	} {
		err := Check(mustParse(t, c.src), r.Scene())
		if c.want == "" && err != nil {
			t.Errorf("%s: %v", c.name, err)
		} else if c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: got %v, want %q", c.name, err, c.want)
		}
	}
}
