//go:build js && wasm

package main

import "syscall/js"

// bakedFetch downloads meshes/u_<pack>.cwm next to the game page and hands the bytes to done
// (nil on any failure). The callback runs later, on the event loop.
func bakedFetch(pack string, done func([]byte)) {
	w := js.Global()
	if w.Get("fetch").Type() != js.TypeFunction {
		done(nil)
		return
	}
	var ok, bad, buf js.Func
	release := func() { ok.Release(); bad.Release(); buf.Release() }
	bad = js.FuncOf(func(js.Value, []js.Value) any { release(); done(nil); return nil })
	buf = js.FuncOf(func(_ js.Value, a []js.Value) any {
		defer release()
		if len(a) == 0 || a[0].Type() != js.TypeObject {
			done(nil)
			return nil
		}
		u8 := w.Get("Uint8Array").New(a[0])
		n := u8.Get("byteLength").Int()
		if n <= 0 || n > 32<<20 {
			done(nil)
			return nil
		}
		b := make([]byte, n)
		js.CopyBytesToGo(b, u8)
		done(b)
		return nil
	})
	ok = js.FuncOf(func(_ js.Value, a []js.Value) any {
		if len(a) == 0 || !a[0].Get("ok").Bool() {
			release()
			done(nil)
			return nil
		}
		a[0].Call("arrayBuffer").Call("then", buf, bad)
		return nil
	})
	w.Call("fetch", "meshes/u_"+pack+".cwm").Call("then", ok, bad)
}
