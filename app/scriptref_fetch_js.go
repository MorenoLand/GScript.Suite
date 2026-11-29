//go:build js

package app

import (
	"errors"
	"fmt"
	"syscall/js"
)

func fetchBytes(url string) ([]byte, error) {
	type result struct {
		data []byte
		err  error
	}
	done := make(chan result, 1)
	response := js.FuncOf(func(this js.Value, args []js.Value) any {
		if !args[0].Get("ok").Bool() {
			return js.Global().Get("Promise").Call("reject", fmt.Sprintf("%s: HTTP %d", url, args[0].Get("status").Int()))
		}
		return args[0].Call("text")
	})
	body := js.FuncOf(func(this js.Value, args []js.Value) any {
		done <- result{data: []byte(args[0].String())}
		return nil
	})
	failed := js.FuncOf(func(this js.Value, args []js.Value) any {
		done <- result{err: errors.New(js.Global().Get("String").Invoke(args[0]).String())}
		return nil
	})
	defer response.Release()
	defer body.Release()
	defer failed.Release()
	js.Global().Call("fetch", url).Call("then", response).Call("then", body).Call("catch", failed)
	r := <-done
	return r.data, r.err
}
