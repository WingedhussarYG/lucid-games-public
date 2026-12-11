//go:build js && wasm

package main

import "syscall/js"

// 웹: 커서가 어디 있는지 브라우저 이벤트로 직접 따라간다.
//
// 쓰는 값은 이벤트의 clientX/clientY 와, 그때 잰 캔버스의 실제 표시 자리(getBoundingClientRect)·뷰포트 크기(innerWidth/Height)뿐이다.
// screen.width/height, outerWidth/Height, screenX/Y(창·이벤트)는 쓰지 않는다. 브레이브 같은 브라우저는 지문 방지를 위해
// 그 값들을 실제와 다르게 돌려준다.
//
//   - 게임 문서 안: 마지막 마우스 이벤트 자리를 캔버스 표시 크기에 맞춰 게임 좌표로 바꾼다(platformCursor).
//     캔버스가 문서 몸통과 다른 크기·자리로 보일 때(전체 화면 전환 중, 문서가 밀렸을 때)도 누른 자리가 어긋나지 않는다.
//   - 게임 틀 밖(사이트·런처의 위쪽 막대 등): 바깥 문서(같은 출처일 때)의 마우스 이벤트로 커서가 맨 위 창의 어디 있는지 안다.
//     화면을 가득 채운 상태(전체 화면)에서는 커서가 화면 끝에 닿아 있으면 그 방향으로 계속 스크롤한다(platformEdgeOut).
//     전체 화면에서도 게임 틀 위에 사이트 막대가 남는 곳이 있어, 커서를 화면 끝까지 밀면 틀을 벗어나 스크롤이 멈췄다.
//     창 모드에서는 틀을 벗어나면 곧바로 멈춘다.
//   - 창이 포커스를 잃는 것(blur)은 커서가 나간 것이 아니다. 예전에는 blur 가 오면 다음 마우스 움직임까지 틀 밖으로 쳐서,
//     커서를 가장자리에 댄 채 가만히 있으면 브라우저 알림 하나에도 스크롤이 멈췄다.
var webPtr struct {
	in         bool    // 커서가 게임 문서 안
	have       bool    // cx, cy 를 한 번이라도 받았다
	cx, cy     float64 // 게임 문서 안 마지막 자리(clientX/Y)
	rl, rt     float64 // 그때 캔버스 표시 자리
	rw, rh     float64 // 그때 캔버스 표시 크기(0 이면 모름)
	outKnown   bool    // 틀 밖에서 맨 위 창 기준 자리를 안다
	tx, ty     float64 // 맨 위 창 뷰포트 기준 자리
	tw, th     float64 // 맨 위 창 뷰포트 크기
	fill       bool    // 화면을 가득 채운 상태(전체 화면)
	canvas     js.Value
	wins       []js.Value // 바깥 창들(가까운 쪽부터, 같은 출처인 데까지)
	reachedTop bool       // wins 가 맨 위 창까지 닿았다
}

func jsOK(v js.Value) bool { return !v.IsUndefined() && !v.IsNull() }

// jsTry: 다른 출처의 창에 닿으면 브라우저가 예외를 던진다. 그때는 없는 것으로 친다.
func jsTry(f func()) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	f()
	return true
}

func webCanvasRect() {
	p := &webPtr
	if !jsOK(p.canvas) {
		p.canvas = js.Global().Get("document").Call("querySelector", "canvas")
	}
	if !jsOK(p.canvas) {
		p.rw, p.rh = 0, 0
		return
	}
	r := p.canvas.Call("getBoundingClientRect")
	p.rl, p.rt, p.rw, p.rh = r.Get("left").Float(), r.Get("top").Float(), r.Get("width").Float(), r.Get("height").Float()
}

// webFillNow: 화면을 가득 채웠는가. 이 문서나 바깥 문서에 전체 화면 요소가 있거나, 브라우저 창 자체가 전체 화면(F11)이다.
func webFillNow() bool {
	fill := false
	check := func(w js.Value) {
		jsTry(func() {
			d := w.Get("document")
			if jsOK(d.Get("fullscreenElement")) || jsOK(d.Get("webkitFullscreenElement")) {
				fill = true
			}
		})
	}
	check(js.Global())
	for _, w := range webPtr.wins {
		check(w)
	}
	if !fill {
		jsTry(func() {
			if m := js.Global().Call("matchMedia", "(display-mode: fullscreen)"); jsOK(m) && m.Get("matches").Bool() {
				fill = true
			}
		})
	}
	return fill
}

func init() {
	win, doc := js.Global(), js.Global().Get("document")
	p := &webPtr
	if !jsOK(win) || !jsOK(doc) || !jsOK(win.Get("addEventListener")) {
		p.in = true
		return
	}
	// 바깥 창들: 같은 출처인 데까지 올라간다
	for cur := win; ; {
		var par js.Value
		if !jsTry(func() { par = cur.Get("parent") }) || !jsOK(par) || par.Equal(cur) {
			p.reachedTop = true
			break
		}
		if !jsTry(func() { _ = par.Get("document").Get("documentElement") }) {
			break
		}
		p.wins = append(p.wins, par)
		cur = par
	}
	inside := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) == 0 {
			return nil
		}
		e := args[0]
		x, y := e.Get("clientX"), e.Get("clientY")
		if x.Type() != js.TypeNumber || y.Type() != js.TypeNumber {
			return nil
		}
		p.in, p.have, p.outKnown = true, true, false
		p.cx, p.cy = x.Float(), y.Float()
		webCanvasRect()
		return nil
	})
	left := js.FuncOf(func(this js.Value, args []js.Value) any { p.in = false; return nil })
	// 문서 밖으로 나갈 때만(관련 요소가 없을 때) 밖으로 본다. 문서 안 요소 사이를 오갈 때는 그대로.
	leftDoc := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) > 0 {
			if r := args[0].Get("relatedTarget"); jsOK(r) {
				return nil
			}
		}
		p.in = false
		return nil
	})
	for _, ev := range []string{"mousemove", "mousedown", "mouseup", "wheel", "mouseover"} {
		win.Call("addEventListener", ev, inside, true)
	}
	doc.Call("addEventListener", "mouseout", leftDoc)
	if de := doc.Get("documentElement"); jsOK(de) {
		de.Call("addEventListener", "mouseleave", left)
		de.Call("addEventListener", "mouseenter", inside)
	}
	refill := js.FuncOf(func(this js.Value, args []js.Value) any { p.fill = webFillNow(); return nil })
	for _, ev := range []string{"fullscreenchange", "webkitfullscreenchange"} {
		doc.Call("addEventListener", ev, refill)
	}
	win.Call("addEventListener", "resize", refill)
	var undo []func()
	win.Call("addEventListener", "pagehide", js.FuncOf(func(this js.Value, args []js.Value) any {
		for _, f := range undo { // 게임 틀이 사라진 뒤 바깥 문서에 걸어 둔 것이 남지 않게
			jsTry(f)
		}
		undo = nil
		return nil
	}))
	// 바깥 문서: 거기서 마우스 이벤트가 오면 커서는 게임 틀 밖이다(틀 위에서는 이벤트가 안쪽 문서로 간다)
	top := win
	if n := len(p.wins); n > 0 {
		top = p.wins[n-1]
	}
	for i := range p.wins {
		w, depth := p.wins[i], i
		outside := js.FuncOf(func(this js.Value, args []js.Value) any {
			if len(args) == 0 {
				return nil
			}
			e := args[0]
			p.in, p.outKnown = false, false
			jsTry(func() {
				x, y := e.Get("clientX").Float(), e.Get("clientY").Float()
				// 이 창이 맨 위 창 안에서 놓인 자리를 더한다
				for j := depth; j+1 < len(p.wins); j++ {
					r := p.wins[j].Get("frameElement").Call("getBoundingClientRect")
					x, y = x+r.Get("left").Float(), y+r.Get("top").Float()
				}
				p.tx, p.ty = x, y
				p.tw, p.th = top.Get("innerWidth").Float(), top.Get("innerHeight").Float()
				p.outKnown = p.reachedTop && p.tw > 0 && p.th > 0
			})
			return nil
		})
		gone := js.FuncOf(func(this js.Value, args []js.Value) any { p.outKnown = false; return nil })
		jsTry(func() {
			d := w.Get("document")
			listen := func(t js.Value, ev string, f js.Func, capture bool) {
				t.Call("addEventListener", ev, f, capture)
				undo = append(undo, func() { t.Call("removeEventListener", ev, f, capture) })
			}
			listen(w, "mousemove", outside, true)
			for _, ev := range []string{"fullscreenchange", "webkitfullscreenchange"} {
				listen(d, ev, refill, false)
			}
			listen(w, "resize", refill, false)
			if w.Equal(top) { // 브라우저 뷰포트를 아예 벗어났다(다른 창·다른 모니터)
				listen(d.Get("documentElement"), "mouseleave", gone, false)
			}
		})
	}
	p.fill = webFillNow()
}

func platformPointerIn() bool { return webPtr.in }

// platformScreenFill: 게임이 화면을 가득 채운 상태(전체 화면)인가.
func platformScreenFill() bool { return webPtr.fill }

// platformTopRowBand: 위쪽 HUD 막대 줄 전체를 위로 스크롤하는 띠로 칠 것인가. 게임 틀 위에 사이트 막대가 있는 창 모드에서만 그렇다
// (틀 맨 위의 얇은 띠에 커서를 멈추기 어렵다). 전체 화면에서는 화면 맨 위 끝에 대면 되므로, 막대 위에서는 움직이지 않는다.
func platformTopRowBand() bool { return !webPtr.fill }

// platformEdgeOut: 커서가 게임 틀 밖에 있을 때 스크롤할 방향. 전체 화면이고 커서가 화면(맨 위 창 뷰포트) 끝의 띠 안에 있을 때만 0 이 아니다.
func platformEdgeOut(band float64) (dx, dy int) {
	p := &webPtr
	if p.in || !p.fill || !p.outKnown {
		return 0, 0
	}
	return edgeOutDir(p.tx, p.ty, p.tw, p.th, band)
}

// platformCursor: 게임 좌표의 커서 자리. x, y 는 Ebiten 이 준 자리, w×h 는 게임 화면 크기.
func platformCursor(x, y, w, h int) (float64, float64) {
	p := &webPtr
	if !p.in || !p.have || p.rw < 1 || p.rh < 1 || w < 1 || h < 1 {
		return float64(x), float64(y)
	}
	return cursorFromClient(p.cx, p.cy, p.rl, p.rt, p.rw, p.rh, w, h)
}
