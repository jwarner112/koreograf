package koreograf

import (
	"reflect"
	"regexp"
	"strings"
	"testing"
)

const twoWays = `algorithm "Two ways"
a: array = [1, 2]
g: graph = {A-B}
l: list = {x: 1}
p: pointer at a[0]
mark a[0] red
scenario "First"
step "one" { swap a[0], a[1]; mark a[1]; point p at a[1]; new g{D}; new g{A-D}; new l{y} = 2; layout g layers from A }
step "two" { set l{x}.next = l{y}; remove g{from A to B}; highlight a[0] }
scenario "Second"
step "three" { new g{D}; new g{B-D}; new l{y} = 3; set l{x}.next = l{y} }
`

func TestScenariosStartAfresh(t *testing.T) {
	s := mustParse(t, twoWays)
	if want := []Scenario{{"First", 0}, {"Second", 3}}; !reflect.DeepEqual(s.Scenarios, want) {
		t.Fatalf("got %v, want %v", s.Scenarios, want)
	}
	if len(s.Frames) != 5 {
		t.Fatalf("got %d frames, want 5", len(s.Frames))
	}
	first, again := s.Frames[0], s.Frames[3]
	if !reflect.DeepEqual(first.Order[0], again.Order[0]) || !reflect.DeepEqual(first.Marked, again.Marked) || !reflect.DeepEqual(first.Targets, again.Targets) {
		t.Errorf("the second scenario starts from %+v, not %+v", again, first)
	}
	if len(again.Highlight) > 0 || !again.Edges[1][0].Exists || again.Edges[1][1].Exists || again.alive(1, 2) || again.alive(2, 1) {
		t.Errorf("something from the first scenario is left: %+v", again)
	}
	if !reflect.DeepEqual(again.Places[1][:2], first.Places[1]) {
		t.Errorf("the graph starts at %v, not %v", again.Places[1], first.Places[1])
	}
	// A layout chosen in one scenario does not arrange the next.
	alone := mustParse(t, strings.Replace(twoWays, twoWays[strings.Index(twoWays, "scenario \"First\""):strings.Index(twoWays, "scenario \"Second\"")], "", 1))
	if got, want := s.Frames[4].Places[1], alone.Frames[1].Places[1]; got[0] != want[0] || got[1] != want[1] || got[3] != want[2] {
		t.Errorf("the second scenario places nodes at %v, but alone at %v", got, want)
	}
	checkSVG(t, render(s))
}

func TestScenarioErrors(t *testing.T) {
	const box = "flowchart\nA: process\n"
	for src, want := range map[string]string{
		box + "step \"s\" {}\nscenario \"x\"\nstep \"s\" {}\nscenario \"y\"": "4:1: if there are scenarios, every step belongs to one: put a scenario before the first step too",
		box + "scenario \"x\" {\n  step \"s\" { visit A }\n}":                `3:14: a scenario is a heading, without braces: the steps after it belong to it, up to the next scenario`,
		box + "scenario":                                     "3:9: expected a quoted name for the scenario, found end of file",
		box + "scenario \" \"":                               "3:10: a scenario needs a name, which is shown under the title",
		box + "scenario \"x\"\nB: process":                   "4:1: declare every box before the first scenario: scenarios share everything that is declared",
		box + "scenario \"w\"\nstep \"s\" {\nscenario \"x\"": "5:1: expected an action or \"}\", found \"scenario\"",
		box + "scenario \"x\"\nstep \"s\" { visit B }\nscenario \"y\"\nstep \"s\" { visit C }":                                                                                         "4:18: there is no box called B: declare it first, as in B: process\n6:18: there is no box called C: declare it first, as in C: process",
		"system\nA: service\nB: service\nA -> B\nM: message { a: 1 }\nI: inspector\nscenario \"x\"\nstep \"s\" { send M from A to B }\nscenario \"y\"\nstep \"s\" { inspect M via I }": "10:20: M",
	} {
		_, err := Parse(src)
		if err == nil || !strings.HasPrefix(err.Error(), want) || strings.Count(err.Error(), "\n") != strings.Count(want, "\n") {
			t.Errorf("%s\ngot  %v\nwant %s", src, err, want)
		}
	}
	mustParse(t, "flowchart\nscenario \"S\": process\nstep: process\nscenario -> step\nscenario \"x\"\nstep \"s\" { visit scenario }")
}

func TestScenariosAreDrawnApart(t *testing.T) {
	const chart = "flowchart \"T\"\nA: process\nB: process\nA -> B\n"
	const steps = "step \"a\" { visit A }\nstep \"b\" { visit B }\n"
	plain := string(render(mustParse(t, chart+steps)))
	if strings.Contains(plain, `class="marker"`) || strings.Contains(plain, `class="subtitle"`) || strings.Contains(plain, `<g class="jump"`) {
		t.Error("a drawing without scenarios has their marks")
	}
	one := string(render(mustParse(t, chart+"scenario \"X\"\n"+steps)))
	if strings.Contains(one, `<g class="scenario"`) || strings.Count(one, `class="marker"`) != 1 {
		t.Error("a single scenario needs only its name and one line in the progress bar")
	}
	svg := render(mustParse(t, chart+"scenario \"X\"\n"+steps+"scenario \"Y & Z\"\n"+steps))
	checkSVG(t, svg)
	two := string(svg)
	for what, want := range map[string]int{`<g class="scenario"`: 2, `class="subtitle"`: 2, `class="marker"`: 2, `<g class="jump"`: 2,
		`aria-label="Y &amp; Z"`: 1, `data-step="3"`: 1, `<desc>X: a; b. Y &amp; Z: a; b</desc>`: 1, `class="walked"`: 2} {
		if n := strings.Count(two, what); n != want {
			t.Errorf("found %s %d times, want %d", what, n, want)
		}
	}
	checkIDs(t, two)
}

// checkIDs verifies that every ID is unique, and that whatever refers to one finds it.
func checkIDs(t *testing.T, svg string) {
	t.Helper()
	ids := map[string]bool{}
	for _, m := range regexp.MustCompile(` id="([^"]+)"`).FindAllStringSubmatch(svg, -1) {
		if ids[m[1]] {
			t.Errorf("svg elements have the ID %s", m[1])
		}
		ids[m[1]] = true
	}
	for _, m := range regexp.MustCompile(`url\(#([^)]+)\)`).FindAllStringSubmatch(svg, -1) {
		if !ids[m[1]] {
			t.Errorf("nothing has the ID %s", m[1])
		}
	}
}

func TestScenariosCannotBeChecked(t *testing.T) {
	hand, r := mustParse(t, "algorithm\na: array = [1]\nscenario \"x\""), NewAlgorithm("")
	NewArray(r, "a", []int{1})
	if err := Check(hand, r.Scene()); err == nil || !strings.Contains(err.Error(), "scenarios") {
		t.Errorf("got %v", err)
	}
}
