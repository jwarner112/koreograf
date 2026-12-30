// Command siteexamples makes what the website's Examples page needs from docs/guide/_examples, where each
// example is a markdown file with its notation in a code fence. Jekyll reads the text itself, but it can neither
// draw nor write base64. So this draws each example, and lists the text for the playground links.
package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/jwarner112/koreograf"
)

const site = "docs/guide/"

var fence = regexp.MustCompile("(?ms)^```kgf\n(.*?)^```$")

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	files, _ := filepath.Glob(site + "_examples/*.md")
	if len(files) == 0 {
		return fmt.Errorf("no examples found in %s_examples", site)
	}
	drawings := map[string][]byte{}
	links := map[string]string{} // what follows #diagram= in each link, as the playground's Share writes it
	for _, f := range files {
		text, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		blocks := fence.FindAllStringSubmatch(string(text), -1)
		if len(blocks) != 1 {
			return fmt.Errorf("%s: want one kgf code block, found %d", f, len(blocks))
		}
		src := blocks[0][1]
		drawing, err := koreograf.Parse(src)
		if err != nil {
			return fmt.Errorf("%w\n(lines count from the start of the code block)", err.(koreograf.Errors).In(f))
		}
		name := strings.TrimSuffix(filepath.Base(f), ".md")
		drawings[name] = drawing.Render()
		links[name] = base64.RawURLEncoding.EncodeToString([]byte(src))
	}

	// Start afresh, so that nothing is left of an example that was removed.
	if err := os.RemoveAll(site + "examples"); err != nil {
		return err
	}
	for _, dir := range []string{"examples", "_data"} {
		if err := os.MkdirAll(site+dir, 0o755); err != nil {
			return err
		}
	}
	for name, svg := range drawings {
		if err := os.WriteFile(site+"examples/"+name+".svg", svg, 0o644); err != nil {
			return err
		}
	}
	data, err := json.MarshalIndent(links, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(site+"_data/diagrams.json", append(data, '\n'), 0o644)
}
