//go:build js && wasm

package main

import (
	"github.com/rhornedo/target-check/engine"
	"syscall/js"
)

func main() {
	js.Global().Set("checkCaptions", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return engine.Handle(args[0].String())
	}))
	select {}
}
