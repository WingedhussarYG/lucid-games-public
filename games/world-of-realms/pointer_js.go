//go:build js && wasm

package main

import "syscall/js"

// 웹: 커서가 게임 틀(iframe 문서) 안에 있는지 브라우저 이벤트로 따라간다.
// 틀 밖(사이트 위쪽 막대 등)으로 나가면 Ebiten 은 마지막 커서 위치를 그대로 돌려주므로 따로 알아야 한다.
// 처음에는 밖으로 본다(커서가 한 번 움직여 들어와야 안).
var webPointerIn bool

// webExit: 커서가 게임 틀(문서)을 벗어난 방향. 나갈 때의 좌표가 틀 가장자리 근처(webExitMargin 안)면 그쪽, 아니면 0.
// 다시 들어오거나 창이 포커스를 잃으면 0.
var webExit [2]int

const webExitMargin = 24 // CSS px

func init() {
	win, doc := js.Global(), js.Global().Get("document")
	if win.IsUndefined() || doc.IsUndefined() || doc.IsNull() {
		webPointerIn = true
		return
	}
	in := js.FuncOf(func(this js.Value, args []js.Value) any { webPointerIn, webExit = true, [2]int{}; return nil })
	exitDir := func(args []js.Value) [2]int {
		var d [2]int
		if len(args) == 0 || args[0].IsUndefined() || args[0].IsNull() || args[0].Get("clientX").IsUndefined() {
			return d
		}
		x, y := args[0].Get("clientX").Float(), args[0].Get("clientY").Float()
		w, h := win.Get("innerWidth").Float(), win.Get("innerHeight").Float()
		if x <= webExitMargin {
			d[0] = -1
		} else if x >= w-1-webExitMargin {
			d[0] = 1
		}
		if y <= webExitMargin {
			d[1] = -1
		} else if y >= h-1-webExitMargin {
			d[1] = 1
		}
		return d
	}
	out := js.FuncOf(func(this js.Value, args []js.Value) any {
		if webPointerIn {
			webExit = exitDir(args)
		}
		webPointerIn = false
		return nil
	})
	blur := js.FuncOf(func(this js.Value, args []js.Value) any { webPointerIn, webExit = false, [2]int{}; return nil })
	// 문서 밖으로 나갈 때만(관련 요소가 없을 때) 밖으로 본다. 문서 안 요소 사이를 오갈 때는 그대로.
	outDoc := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) > 0 {
			if r := args[0].Get("relatedTarget"); !r.IsNull() && !r.IsUndefined() {
				return nil
			}
		}
		if webPointerIn {
			webExit = exitDir(args)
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

// platformPointerExit: 커서가 게임 틀을 벗어난 방향(edgeScroll 이 그쪽으로 계속 스크롤한다).
func platformPointerExit() [2]int {
	if webPointerIn {
		return [2]int{}
	}
	return webExit
}
