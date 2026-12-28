package koreograf

import (
	"bytes"
	"math"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestLineStyles(t *testing.T) {
	for symbol, want := range map[string]Edge{
		"-": {}, "==": {Style: Thick}, "--": {Style: Dashed}, "..": {Style: Dotted},
		"->": {Directed: true}, "=>": {Directed: true, Style: Thick}, "-->": {Directed: true, Style: Dashed}, "..>": {Directed: true, Style: Dotted},
		"<->": {Both: true}, "<=>": {Both: true, Style: Thick}, "<-->": {Both: true, Style: Dashed}, "<..>": {Both: true, Style: Dotted},
		"-->>": {Directed: true, Style: Dashed, Moves: true}, "..>>": {Directed: true, Style: Dotted, Moves: true},
	} {
		want.To = 1
		sources := map[string]string{"system": "system\nA: service\nB: service\nA" + symbol + "B: 1\nstep \"\" { mark from A to B; send \"m\" from A to B }"}
		if !want.Both {
			sources["algorithm"] = "algorithm\ng: graph = {A" + symbol + "B: 1}\nstep \"\" { mark g{from A to B} }"
		}
		if want.Directed {
			sources["flowchart"] = "flowchart\nA: process\nB: process\nA" + symbol + "B: 1\nstep \"\" { visit A }\nstep \"\" { visit B; highlight from A to B }"
		}
		for mode, src := range sources {
			s := mustParse(t, src)
			if got := s.Structures[0].Edges; !reflect.DeepEqual(got, []Edge{want}) {
				t.Errorf("%s, %s: got %+v, want %+v", mode, symbol, got, want)
			}
			svg := Render(s)
			checkSVG(t, svg)
			if styled := bytes.Contains(svg, []byte(`class="link `+string(want.Style)+`"`)); styled != (want.Style != "") {
				t.Errorf("%s, %s: the line's style is drawn: %v", mode, symbol, styled)
			}
			if moves := bytes.Contains(svg, []byte(`attributeName="stroke-dashoffset"`)); moves != want.Moves {
				t.Errorf("%s, %s: the line moves: %v", mode, symbol, moves)
			}
		}
	}
}

// Dashes move forwards, and by a whole number of them, or the loop would jump.
func TestMovingLinesLoop(t *testing.T) {
	for symbol, period := range map[string]float64{"-->>": 14, "..>>": 6} {
		svg := string(Render(mustParse(t, "system\nA: service\nB: service\nA "+symbol+" B")))
		m := regexp.MustCompile(`attributeName="stroke-dashoffset".*? values="0;(.*?)"`).FindStringSubmatch(svg)
		if m == nil {
			t.Fatalf("%s does not move", symbol)
		}
		far, err := strconv.ParseFloat(m[1], 64)
		if err != nil || far >= 0 || math.Mod(far, period) != 0 {
			t.Errorf("%s moves by %s, want a negative multiple of %v", symbol, m[1], period)
		}
	}
	for _, rule := range []string{".dashed { stroke-dasharray: 8 6;", ".dotted { stroke-dasharray: 0 6;"} {
		if !strings.Contains(styleCSS, rule) {
			t.Errorf("the style has no %q, which flow relies on", rule)
		}
	}
}

func TestOnlyBrokenOneWayLinesMove(t *testing.T) {
	for _, symbol := range []string{"->>", "=>>", "<->>", "<=>>", "<-->>", "<..>>"} {
		_, err := Parse("system\nA: service\nB: service\nA " + symbol + " B")
		if err == nil || !strings.HasPrefix(err.Error(), "4:3: only a dashed or dotted line that goes one way can move") {
			t.Errorf("%s: got %v", symbol, err)
		}
	}
}

// A message can come before or after where it goes, whatever things are called.
func TestSendEitherWayRound(t *testing.T) {
	const head = "system\nA: service\nB: service\nfrom: service\nto: service\nM: message\nA - B\nfrom - to\n"
	for a, b := range map[string]string{
		`send "m" from A to B`:     `send from A to B "m"`,
		`send M from B to A`:       `send from B to A M`,
		`send "m" from from to to`: `send from from to to "m"`,
		`send M from to to from`:   `send from to to from M`,
	} {
		one, two := mustParse(t, head+`step "s" { `+a+" }"), mustParse(t, head+`step "s" { `+b+" }")
		if !reflect.DeepEqual(one, two) || len(one.Frames[1].Sends) != 1 {
			t.Errorf("%s and %s differ", a, b)
		}
	}
	s := mustParse(t, "system\nA: service\nB: service\nfrom: message\nA - B\nstep \"s\" { send from from A to B }")
	if m := s.Messages[s.Frames[1].Sends[0].Message].Name; m != "from" {
		t.Errorf("sent %q, want the message called from", m)
	}
}

// A step says which way with the order of the names, and a line without a direction has either.
func TestStepsNameLines(t *testing.T) {
	s := mustParse(t, "algorithm\ng: graph = {A-->B, B->A, B..C}\nstep \"s\" { mark g{from B to A}, g{from C to B}; new g{C..>>A} }")
	for i, want := range []Color{"", Teal, Teal, ""} {
		if got := s.Frames[1].Edges[0][i].Marked; got != want {
			t.Errorf("edge %d is marked %q, want %q", i, got, want)
		}
	}
	if got, want := s.Structures[0].Edges[3], (Edge{From: 2, To: 0, Directed: true, Style: Dotted, Moves: true}); got != want {
		t.Errorf("the new edge is %+v, want %+v", got, want)
	}
}

// Two dots without a space are still two gaps on a map.
func TestMapGaps(t *testing.T) {
	const head = "algorithm\ng: graph = {A-B}\nlayout g map { "
	if a, b := mustParse(t, head+"A . . B }"), mustParse(t, head+"A..B }"); !reflect.DeepEqual(a, b) {
		t.Error("A..B and A . . B are not the same map")
	}
}

func TestRecordedLineStyles(t *testing.T) {
	r := NewAlgorithm("")
	NewGraph(r, "g", "A-->B, B..C, C..>>A")
	want := mustParse(t, "algorithm\ng: graph = {A-->B, B..C, C..>>A}")
	if got := r.Scene(); !reflect.DeepEqual(got, want) {
		t.Errorf("recorded %+v\nwant %+v", got, want)
	}
}

// A thick line has an arrowhead of its own, which other drawings do without.
func TestThickLines(t *testing.T) {
	const src = "system\nA: service\nB: service\nC: service\nA => B\nB -> C\nstep \"s\" { mark from A to B; send \"m\" from A to B; send \"m\" from B to C }"
	thick, thin := string(Render(mustParse(t, src))), string(Render(mustParse(t, strings.Replace(src, "=>", "->", 1))))
	for _, part := range []string{`<path class="link-mark thick"`, `<path class="trail thick"`, `<path class="trail"`} {
		if strings.Count(thick, part) != 1 {
			t.Errorf("%d of %s, want 1", strings.Count(thick, part), part)
		}
	}
	marker := regexp.MustCompile(`<marker id="([^"]*-arrow-thick)"`).FindStringSubmatch(thick)
	if marker == nil || strings.Count(thick, `marker-end="url(#`+marker[1]+`)"`) != 1 {
		t.Errorf("want one line that ends in the thick arrowhead, defined as %v", marker)
	}
	if strings.Contains(thin, "-arrow-thick") {
		t.Error("a drawing without thick lines should not define their arrowhead")
	}
}

// Words are not reserved, so a part or node can be called from or to.
func TestLinesFromFrom(t *testing.T) {
	const head = "system\nfrom: service\nto: service\nred: service\nfrom -> to\nred -> to\n"
	s := mustParse(t, head+"mark from red\nstep \"s\" { highlight from, from from to to; mark from red to to blue }")
	f := s.Frames[1]
	if got := f.Edges[0]; !got[0].Highlight || got[0].Marked != "" || got[1].Highlight || got[1].Marked != Blue {
		t.Errorf("lines %+v", got)
	}
	if got := s.Frames[0].Edges[0]; got[0].Marked != "" || got[1].Marked != "" {
		t.Errorf("mark from red should mark the part, not a line: %+v", got)
	}
	s = mustParse(t, "algorithm\ng: graph = {from->to}\nstep \"s\" { mark g{from}, g{to}; highlight g{from from to to} }")
	if got := s.Frames[1].Edges[0][0]; !got.Highlight || got.Marked != "" {
		t.Errorf("edge %+v", got)
	}
}

// Only a system has thick lines with an arrowhead at each end, which need one of their own.
func TestThickBothWays(t *testing.T) {
	const src = "system\nA: service\nB: service\nA <=> B\nstep \"s\" { send \"m\" from B to A }"
	svg := string(Render(mustParse(t, src)))
	for _, part := range []string{`marker-start="url(#`, `-arrow-back-thick" viewBox`, `-arrow-back-thick)"`, `-arrow-thick)"`} {
		if strings.Count(svg, part) != 1 {
			t.Errorf("%d of %s, want 1", strings.Count(svg, part), part)
		}
	}
	if plain := string(Render(mustParse(t, strings.Replace(src, "<=>", "==", 1)))); strings.Contains(plain, "marker-") || !strings.Contains(plain, `class="link thick"`) {
		t.Error("== should be thick, without arrowheads")
	}
}

func TestPointErrors(t *testing.T) {
	const head = "algorithm\na: array = [1, 2]\ni: pointer at a[0]\nstep \"s\" { "
	for src, want := range map[string]string{
		"move i to a[1]":  `4:12: a pointer moves with "point", as in point i at a[0]`,
		"point i to a[1]": `4:20: expected "at", as in point i at a[0], found "to"`,
		"point i -> a[1]": `4:20: expected "at", as in point i at a[0], found "->"`,
		"point a at a[1]": "no pointer",
	} {
		if _, err := Parse(head + src + " }"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %s", src, err, want)
		}
	}
}

// Emphasis goes between a line and its arrowheads, and ends inside them.
func TestArrowheadsOverEmphasis(t *testing.T) {
	const algorithm, system = "algorithm\ng: graph = {A%sB}\n", "system\nA: service\nB: service\nA %s B\n"
	for _, c := range []struct {
		head, joint, action string
		starts, ends        int
	}{
		{algorithm, "->", "highlight g{from A to B}", 0, 1},
		{algorithm, "-", "mark g{from A to B}", 0, 0},
		{system, "..>>", "highlight from A to B", 0, 1},
		{system, "=>", "mark from A to B red", 0, 1},
		{system, "<-->", "mark from A to B; highlight from A to B", 1, 1},
		{"flowchart\nA: process\nB: process\nA %s B\n", "->", "highlight from A to B", 0, 1},
	} {
		s := mustParse(t, strings.Replace(c.head, "%s", c.joint, 1)+`step "x" { `+c.action+" }")
		svg := string(Render(s))
		checkSVG(t, []byte(svg))
		if a, b := strings.Count(svg, "marker-start="), strings.Count(svg, "marker-end="); a != c.starts || b != c.ends {
			t.Errorf("%s: %d arrowheads at the start and %d at the end, want %d and %d", c.joint, a, b, c.starts, c.ends)
		}
		lit := max(strings.LastIndex(svg, `<path class="link-mark`), strings.LastIndex(svg, `<path class="link-glow`))
		if at := strings.Index(svg, `<path class="heads"`); at < lit != (c.ends == 0) {
			t.Errorf("%s: arrowheads at %d, and emphasis at %d", c.joint, at, lit)
		}
	}
	e := Edge{Both: true}
	line := curve{{0, 0}, {40, 0}, {80, 0}, {120, 0}}
	if got, want := line.inside(e), e.head()/2; math.Abs(got[0].x-want) > 0.01 || math.Abs(got[3].x-120+want) > 0.01 {
		t.Errorf("the color goes from %v to %v, want %v short of each end", got[0].x, got[3].x, want)
	}
	// Without emphasis, a line keeps its own arrowheads.
	if svg := string(Render(mustParse(t, "algorithm\ng: graph = {A->B}"))); strings.Contains(svg, `class="heads"`) {
		t.Error("an unlit line needs no second path")
	}
}
