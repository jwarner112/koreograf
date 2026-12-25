//go:build js && wasm

// Command playground is koreograf for the browser. It gives JavaScript one function,
// koreograf(source), which returns { svg } or { error }. See build.sh.
package main

import (
	"fmt"
	"syscall/js"

	"github.com/jwarner112/koreograf"
)

func main() {
	js.Global().Set("koreograf", js.FuncOf(func(_ js.Value, args []js.Value) any {
		svg, err := draw(args[0].String())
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
