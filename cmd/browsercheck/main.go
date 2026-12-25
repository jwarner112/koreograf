// Command browsercheck opens animated SVGs in real browsers and checks that they
// show what the file says and that the playback controls work.
//
//	go run ./cmd/browsercheck                      every example, Firefox and Safari
//	go run ./cmd/browsercheck -browsers firefox a.svg
//	go run ./cmd/browsercheck -browsers ios        Safari on an iOS simulator
package main

import (
	_ "embed"
	"flag"
	"fmt"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

//go:embed probe.js
var probe string

func main() {
	names := flag.String("browsers", "firefox,safari", "browsers to use, separated by commas")
	flag.StringVar(&simulator, "simulator", "", "name of the running iOS simulator to use, if there are several")
	flag.Parse()
	if err := run(strings.Split(*names, ","), flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(names, files []string) error {
	if len(files) == 0 {
		files, _ = filepath.Glob("examples/*/*.svg")
	}
	if len(files) == 0 {
		return fmt.Errorf("no SVG files: name some, or run this from the project folder")
	}
	for _, file := range files {
		if _, err := os.Stat(file); err != nil {
			return err
		}
	}
	for _, name := range names {
		if browsers[name] == nil {
			return fmt.Errorf("unknown browser %q: use firefox, safari or ios", name)
		}
	}
	base, err := serve(files)
	if err != nil {
		return err
	}
	// Firefox needs no window, so it can run beside the others. Safari and the
	// simulator both have to be in front, so they take turns.
	var wg sync.WaitGroup
	var hidden, visible int
	wg.Go(func() {
		if slices.Contains(names, "firefox") {
			hidden = checkBrowser("firefox", base, files)
		}
	})
	for _, name := range names {
		if name != "firefox" {
			visible += checkBrowser(name, base, files)
		}
	}
	wg.Wait()
	total := hidden + visible
	if total > 0 {
		return fmt.Errorf("%d checks failed", total)
	}
	return nil
}

// serve offers file i at /i.svg, and at /i.html inside an <img>, an <object> or the page itself.
func serve(files []string) (string, error) {
	mux := http.NewServeMux()
	for i, file := range files {
		mux.HandleFunc(fmt.Sprintf("/%d.svg", i), func(w http.ResponseWriter, r *http.Request) {
			http.ServeFile(w, r, file)
		})
		mux.HandleFunc(fmt.Sprintf("/%d.html", i), func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, `<!DOCTYPE html><meta name="viewport" content="width=device-width"><body style="margin: 0">`)
			switch r.URL.RawQuery {
			case "img":
				// All of it has to be in view, as at first only the progress bar moves.
				fmt.Fprintf(w, `<img src="%d.svg" style="max-width: 100vw; max-height: 100vh">`, i)
			case "object":
				fmt.Fprintf(w, `<object type="image/svg+xml" data="%d.svg"></object>`, i)
			case "inline":
				svg, _ := os.ReadFile(file)
				w.Write(svg)
			}
		})
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	go http.Serve(l, mux)
	return "http://" + l.Addr().String(), nil
}

func checkBrowser(name, base string, files []string) (failed int) {
	report := func(what string, err error) {
		if err != nil {
			failed++
			fmt.Printf("%-8s FAIL %s: %v\n", name, what, err)
		} else {
			fmt.Printf("%-8s ok   %s\n", name, what)
		}
	}
	b, err := browsers[name]()
	if err != nil {
		report("start", err)
		return failed
	}
	defer b.close()
	for i, file := range files {
		url := fmt.Sprintf("%s/%d.svg", base, i)
		values, err := checkValues(b, url)
		if err == nil {
			if b.pointer() == "touch" {
				// A phone zooms out from a bare SVG, and simulated touches then miss.
				url = fmt.Sprintf("%s/%d.html?inline", base, i)
			}
			err = checkFocused(b, url)
		}
		report(fmt.Sprintf("%s (%d values)", file, values), err)
	}
	// Embedding does not depend on what is drawn, so one file is enough.
	report("<img> plays", checkImage(b, base+"/0.html?img"))
	report("<object> has controls", checkObject(b, base+"/0.html?object"))
	return failed
}

func checkValues(b browser, url string) (int, error) {
	if err := b.navigate(url); err != nil {
		return 0, err
	}
	var result struct {
		Checked  int
		Problems []string
	}
	if err := b.script(probe, &result); err != nil {
		return 0, err
	}
	if n := len(result.Problems); n > 0 {
		shown := result.Problems[:min(n, 5)]
		return result.Checked, fmt.Errorf("%d wrong values\n\t%s", n, strings.Join(shown, "\n\t"))
	}
	if result.Checked == 0 {
		return 0, fmt.Errorf("nothing is animated")
	}
	return result.Checked, nil
}

// page is what the control checks need to know, in window pixels.
type page struct {
	Settle     []float64
	Duration   float64
	Play, Next [2]float64
	Back       [2]float64
	Scrub      struct{ Left, Y, Width float64 }
}

// The drawing is scaled to fit the window, so that the mouse can reach everything.
const readPage = `
const root = document.querySelector("svg");
root.style.width = "95vw";
root.style.height = "95vh";
window.onclick = (e) => { window.clicked = e.target.closest(".button")?.dataset.action ?? "nothing"; };
const middle = (name) => {
  const b = root.querySelector("[data-action=" + name + "]").getBoundingClientRect();
  return [b.left + b.width / 2, b.top + b.height / 2];
};
const s = root.querySelector(".scrub").getBoundingClientRect();
return {
  settle: root.dataset.settle.split(" ").map(Number),
  duration: Number(root.dataset.duration),
  play: middle("play"), next: middle("next"), back: middle("back"),
  scrub: { left: s.left, y: s.top + s.height / 2, width: s.width },
};`

// checkFocused runs checkControls, again if another app took the focus meanwhile:
// Safari then ignores the simulated mouse and keys. Other failures are final.
func checkFocused(b browser, url string) error {
	for range 3 {
		if err := b.focus(); err != nil {
			return err
		}
		err := checkControls(b, url)
		if err == nil {
			return nil
		}
		if focused, ferr := b.focused(); ferr != nil || focused {
			return err
		}
	}
	return fmt.Errorf("the browser window keeps losing the focus: leave the computer alone while this runs")
}

func checkControls(b browser, url string) error {
	if err := b.navigate(url); err != nil {
		return err
	}
	// A browser's toolbar can still be moving the page just after it opens.
	var p, before page
	still := time.Now() // since when nothing has moved
	err := waitFor(5*time.Second, "the page to stop moving", func() bool {
		before, p = p, page{}
		if b.script(readPage, &p) != nil || p.Scrub.Width == 0 || p.Scrub != before.Scrub || p.Play != before.Play {
			still = time.Now()
		}
		return time.Since(still) > 250*time.Millisecond
	})
	if err != nil {
		return err
	}
	if len(p.Settle) < 2 {
		return fmt.Errorf("there are no steps to play")
	}
	last := p.Settle[len(p.Settle)-1]
	c := &controls{b: b}
	c.plays("after opening", true)
	c.click("play", func(p page) [2]float64 { return p.Play })
	c.plays("after clicking pause", false)
	c.focus(".scrub")
	c.key(keyHome)
	c.stopsAt("the Home key", 0)
	c.click("next", func(p page) [2]float64 { return p.Next })
	c.stopsAt("next", p.Settle[1])
	c.click("back", func(p page) [2]float64 { return p.Back })
	c.stopsAt("back", 0)
	c.focus(".scrub") // the click moved the focus to the button
	c.key(keyEnd)
	c.stopsAt("the End key", last)
	at := func(f float64) [2]float64 {
		p := c.measure()
		return [2]float64{p.Scrub.Left + f*p.Scrub.Width, p.Scrub.Y}
	}
	for range 3 {
		before := at(0.25)
		c.point(move(before), object{"type": "pointerDown", "button": 0})
		if c.err != nil || at(0.25) == before {
			break
		}
		c.point(object{"type": "pointerUp", "button": 0}) // the page moved meanwhile, so press again
	}
	c.near("pressing the progress bar", 0.25*p.Duration, 0.01*p.Duration)
	c.point(move(at(0.75)), object{"type": "pointerUp", "button": 0})
	c.near("dragging the progress bar", 0.75*p.Duration, 0.01*p.Duration)
	c.focus("[data-action=play]")
	c.key(keyEnter)
	c.plays("after pressing Enter on play", true)
	return c.err
}

// WebDriver's codes for keys that type nothing.
const keyEnter, keyEnd, keyHome = "\ue007", "\ue010", "\ue011"

// controls uses the player as a person would. After a failure it does nothing more.
type controls struct {
	b   browser
	err error
}

func (c *controls) time() (t float64) {
	if c.err == nil {
		c.err = c.b.script("return document.querySelector('svg').getCurrentTime()", &t)
	}
	return t
}

// measure finds where the controls are now. Do it just before each press: about 2
// seconds after opening a page, Safari slides a bar in that moves everything up.
func (c *controls) measure() (p page) {
	if c.err != nil {
		return p
	}
	var before page
	var failed error
	c.err = waitFor(5*time.Second, "the controls to stop moving", func() bool {
		before, p = p, page{}
		if failed = c.b.script(readPage, &p); failed != nil {
			return true
		}
		if p.Scrub.Width > 0 && p.Scrub == before.Scrub && p.Play == before.Play {
			return true
		}
		return false
	})
	if failed != nil {
		c.err = failed
	}
	return p
}

func (c *controls) focus(selector string) {
	if c.err == nil {
		c.err = c.b.script(fmt.Sprintf("document.querySelector(%q).focus()", selector), nil)
	}
}

func (c *controls) key(k string) {
	if c.err == nil {
		c.err = c.b.perform([]any{object{"type": "key", "id": "keyboard", "actions": []any{
			object{"type": "keyDown", "value": k}, object{"type": "keyUp", "value": k},
		}}})
	}
}

func (c *controls) point(actions ...any) {
	if c.err == nil {
		c.err = c.b.perform([]any{object{"type": "pointer", "id": "pointer",
			"parameters": object{"pointerType": c.b.pointer()}, "actions": actions}})
	}
}

func move(to [2]float64) object {
	return object{"type": "pointerMove", "duration": 0, "x": int(math.Round(to[0])), "y": int(math.Round(to[1]))}
}

// click presses a button. The simulated tap is sometimes lost on iOS, so it asks
// the page whether the click arrived, to tell that apart from a button that fails.
// Holding the tap for longer is worse: safaridriver then taps the previous position.
func (c *controls) click(button string, find func(page) [2]float64) {
	for range 3 {
		if c.err == nil {
			c.err = c.b.script(`window.clicked = ""`, nil)
		}
		at := find(c.measure())
		c.point(move(at), object{"type": "pointerDown", "button": 0}, object{"type": "pointerUp", "button": 0})
		if c.err != nil {
			return
		}
		var clicked string
		waitFor(time.Second/2, "the click", func() bool {
			c.err = c.b.script(`return window.clicked`, &clicked)
			return c.err != nil || clicked != ""
		})
		if c.err != nil || clicked == button {
			return
		}
		if clicked != "" {
			if find(c.measure()) != at {
				continue // the page moved between measuring and clicking
			}
			c.err = fmt.Errorf("a click on %s landed on %s", button, clicked)
			return
		}
	}
	c.err = fmt.Errorf("clicks on %s do not reach it", button)
}

func (c *controls) plays(when string, want bool) {
	before := c.time()
	time.Sleep(100 * time.Millisecond)
	if after := c.time(); c.err == nil && (after != before) != want {
		c.err = fmt.Errorf("%s: playing is %v, want %v", when, !want, want)
	}
}

// stopsAt waits for the animation to come to rest.
func (c *controls) stopsAt(what string, want float64) {
	previous := c.time()
	for range 100 {
		time.Sleep(50 * time.Millisecond)
		now := c.time()
		if now == previous {
			break
		}
		previous = now
	}
	c.near(what, want, 0.01)
}

func (c *controls) near(what string, want, tolerance float64) {
	if got := c.time(); c.err == nil && math.Abs(got-want) > tolerance {
		c.err = fmt.Errorf("%s: the animation is at %.2fs, want %.2fs", what, got, want)
	}
}

// checkImage looks for movement in screenshots, as scripts cannot see into an <img>.
func checkImage(b browser, url string) error {
	if err := b.navigate(url); err != nil {
		return err
	}
	before, err := b.screenshot()
	if err != nil {
		return err
	}
	time.Sleep(time.Second)
	after, err := b.screenshot()
	if err != nil {
		return err
	}
	if before == after {
		return fmt.Errorf("the picture did not change in a second")
	}
	return nil
}

func checkObject(b browser, url string) error {
	if err := b.navigate(url); err != nil {
		return err
	}
	var shown bool
	err := b.script(`const c = document.querySelector("object").contentDocument?.querySelector(".controls");
return !!c && !c.hasAttribute("display");`, &shown)
	if err == nil && !shown {
		err = fmt.Errorf("the controls are missing")
	}
	return err
}
