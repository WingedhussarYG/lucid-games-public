//go:build js && wasm

package main

import "syscall/js"

// 웹: 커서가 게임 틀(iframe 문서) 안에 있는지 브라우저 이벤트로 따라간다.
// 틀 밖(사이트 위쪽 막대 등)으로 나가면 Ebiten 은 마지막 커서 위치를 그대로 돌려주므로 따로 알아야 한다.
// 처음에는 밖으로 본다(커서가 한 번 움직여 들어와야 안).
var webPointerIn bool

func init() {
	win, doc := js.Global(), js.Global().Get("document")
	if win.IsUndefined() || doc.IsUndefined() || doc.IsNull() {
		webPointerIn = true
		return
	}
	in := js.FuncOf(func(this js.Value, args []js.Value) any { webPointerIn = true; return nil })
	out := js.FuncOf(func(this js.Value, args []js.Value) any { webPointerIn = false; return nil })
	blur := js.FuncOf(func(this js.Value, args []js.Value) any { webPointerIn = false; return nil })
	// 문서 밖으로 나갈 때만(관련 요소가 없을 때) 밖으로 본다. 문서 안 요소 사이를 오갈 때는 그대로.
	outDoc := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) > 0 {
			if r := args[0].Get("relatedTarget"); !r.IsNull() && !r.IsUndefined() {
				return nil
			}
		}
		webPointerIn = false
		return nil
	})
	for _, ev := range []string{"mousemove", "pointermove", "mousedown", "pointerdown", "wheel"} {
		win.Call("addEventListener", ev, in)
	}
	doc.Call("addEventListener", "mouseout", outDoc)
	if de := doc.Get("documentElement"); !de.IsUndefined() && !de.IsNull() {
		de.Call("addEventListener", "mouseleave", out)
		de.Call("addEventListener", "pointerleave", out)
	}
	win.Call("addEventListener", "blur", blur)
}

func platformPointerIn() bool { return webPointerIn }
