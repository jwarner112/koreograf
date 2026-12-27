//go:build js && wasm

// Command playground is koreograf for the browser. It gives JavaScript one function,
// koreograf(source), which returns { svg }, or { problems } with a { line, column, message }
// for each mistake in the source, or { error } if koreograf itself failed. See build.sh.
package main

import (
	"errors"
	"fmt"
	"syscall/js"

	"github.com/jwarner112/koreograf"
)

func main() {
	js.Global().Set("koreograf", js.FuncOf(func(_ js.Value, args []js.Value) any {
		svg, err := draw(args[0].String())
		var all koreograf.Errors
		if errors.As(err, &all) {
			problems := make([]any, len(all))
			for i, e := range all {
				problems[i] = map[string]any{"line": e.Line, "column": e.Col, "message": e.Msg}
			}
			return map[string]any{"problems": problems}
		}
		if err != nil {
			return map[string]any{"error": err.Error()}
		}
		return map[string]any{"svg": svg}
	}))
	select {} // stay available
}

func draw(src string) (svg string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("koreograf failed on this file: %v", r)
		}
	}()
	scene, err := koreograf.Parse(src)
	if err != nil {
		return "", err
	}
	return string(koreograf.Render(scene)), nil
}
