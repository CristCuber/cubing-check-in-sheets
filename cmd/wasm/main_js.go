//go:build js && wasm

// Command wasm is the check-in list generator built for the browser, for the
// GitHub Pages site in site/. Build it with site/build.sh.
//
// It sets a global wcaList object with three methods that return promises:
//
//	wcaList.load(idOrLink) → JSON of a view (see view.go)
//	wcaList.pdf(key)       → Uint8Array of that file of the last loaded competition
//	wcaList.zip()          → Uint8Array of a zip with all its files
//
// then calls window.wcaListReady() if the page defined it.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"syscall/js"

	"cubing-check-in-sheets/generater"
)

// current is the last loaded competition, whose files pdf and zip make.
var current *generater.Result

// loads counts the calls of load. An older call that ends after a newer one
// must not replace its competition: the page also loads by itself.
var loads int

func main() {
	js.Global().Set("wcaList", js.ValueOf(map[string]any{
		"load": js.FuncOf(func(_ js.Value, args []js.Value) any {
			input := arg(args)
			loads++
			call := loads
			return promise(func() (any, error) {
				res, err := load(input)
				if err != nil {
					return nil, err
				}
				if call == loads {
					current = res
				}
				b, err := json.Marshal(newView(res))
				return string(b), err
			})
		}),
		"pdf": js.FuncOf(func(_ js.Value, args []js.Value) any {
			key := arg(args)
			return promise(func() (any, error) {
				if current == nil {
					return nil, errors.New("no competition loaded")
				}
				f, ok := current.File(key)
				if !ok {
					return nil, errors.New("unknown file " + key)
				}
				var buf bytes.Buffer
				if err := generater.WritePDF(&buf, f); err != nil {
					return nil, err
				}
				return bytesToJS(buf.Bytes()), nil
			})
		}),
		"zip": js.FuncOf(func(js.Value, []js.Value) any {
			return promise(func() (any, error) {
				if current == nil {
					return nil, errors.New("no competition loaded")
				}
				var buf bytes.Buffer
				if err := generater.WriteZip(&buf, current.Files); err != nil {
					return nil, err
				}
				return bytesToJS(buf.Bytes()), nil
			})
		}),
	}))
	if ready := js.Global().Get("wcaListReady"); ready.Type() == js.TypeFunction {
		ready.Invoke()
	}
	select {} // keep the functions alive
}

// load downloads the public data of a competition with the browser's fetch
// (the WCA API allows any site to) and builds the check-in files.
func load(input string) (*generater.Result, error) {
	id := generater.ParseCompetitionID(input)
	if id == "" {
		return nil, generater.ErrNoID
	}
	registrations := make(chan generater.Answer, 1)
	go func() {
		// The WCIF can do without it, so do not wait long.
		a, _ := fetch(generater.RegistrationsAPIURL(id), 10_000)
		registrations <- a
	}()
	wcif, err := fetch(generater.WCIFURL(id), 30_000)
	if err != nil {
		return nil, fmt.Errorf("call wcif: %w", err)
	}
	return generater.Parse(id, wcif, <-registrations)
}

// fetch downloads url, giving up after timeout milliseconds.
//
// "no-store" keeps the browser's cache out of it. When a name changes, WCA
// still tells the browser that the WCIF it has is up to date (it only looks
// at the competition itself), so the browser would go on using the old name.
func fetch(url string, timeout int) (generater.Answer, error) {
	options := map[string]any{"cache": "no-store"}
	if s := js.Global().Get("AbortSignal"); s.Truthy() && s.Get("timeout").Truthy() {
		options["signal"] = s.Call("timeout", timeout)
	}
	resp, err := await(js.Global().Call("fetch", url, options))
	if err != nil {
		return generater.Answer{}, err
	}
	body, err := await(resp.Call("text"))
	if err != nil {
		return generater.Answer{}, err
	}
	return generater.Answer{Status: resp.Get("status").Int(), Body: strings.NewReader(body.String())}, nil
}

// await waits for a JavaScript Promise. Call it from a goroutine only.
func await(p js.Value) (js.Value, error) {
	done := make(chan js.Value, 1)
	failed := make(chan error, 1)
	onDone := js.FuncOf(func(_ js.Value, args []js.Value) any {
		done <- args[0]
		return nil
	})
	onFail := js.FuncOf(func(_ js.Value, args []js.Value) any {
		failed <- errors.New(args[0].Call("toString").String())
		return nil
	})
	defer onDone.Release()
	defer onFail.Release()
	p.Call("then", onDone, onFail)
	select {
	case v := <-done:
		return v, nil
	case err := <-failed:
		return js.Value{}, err
	}
}

func arg(args []js.Value) string {
	if len(args) == 0 || args[0].Type() != js.TypeString {
		return ""
	}
	return args[0].String()
}

// promise runs fn in a goroutine, so it may block (the WCIF request does),
// and settles a JavaScript Promise with its result.
func promise(fn func() (any, error)) js.Value {
	var handler js.Func
	handler = js.FuncOf(func(_ js.Value, args []js.Value) any {
		resolve, reject := args[0], args[1]
		go func() {
			defer handler.Release()
			v, err := fn()
			if err != nil {
				reject.Invoke(js.Global().Get("Error").New(err.Error()))
				return
			}
			resolve.Invoke(v)
		}()
		return nil
	})
	return js.Global().Get("Promise").New(handler)
}

func bytesToJS(b []byte) js.Value {
	a := js.Global().Get("Uint8Array").New(len(b))
	js.CopyBytesToJS(a, b)
	return a
}
