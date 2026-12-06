package main

import (
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// 위 막대 단추 회귀 시험(topbar.go): 보이는 픽셀은 모두 그 단추로 눌리고, 창이 열려 있어도 눌리며,
// 단추 줄 위에서는 가장자리 스크롤을 하지 않는다.

func topTestUI(w, h int) *UI {
	return &UI{W: w, H: h, Sc: math.Max(0.7, math.Min(3.2, float64(h)/1080)) * 1.14} // 기본 글자 크기 설정 1.14
}

func TestTopBarEveryVisiblePixelClicks(t *testing.T) {
	for _, sz := range [][2]int{{1280, 720}, {1366, 768}, {1920, 1080}, {1280, 1000}, {2560, 1440}, {800, 600}} {
		u := topTestUI(sz[0], sz[1])
		h := &HUD{g: &Game{}}
		bs := h.topBtnLayout(u)
		if len(bs) < 5 || bs[len(bs)-1].key != "speed" || bs[1].key != "civ" {
			t.Fatalf("layout %v: %+v", sz, bs)
		}
		top := h.topRect(u)
		for i, b := range bs {
			hit := h.topBtnHit(u, b.r)
			if hit.Y > top.Y || hit.Y+hit.H < top.Y+top.H {
				t.Errorf("%v %s: hit area %v does not span the bar %v", sz, b.key, hit, top)
			}
			// 그린 단추: 칸 + 테두리 선(1.5배율, 가장자리에 반씩 걸침)
			s := 0.75 * u.Sc
			x0, y0 := int(math.Floor(b.r.X-s)), int(math.Floor(b.r.Y-s))
			x1, y1 := int(math.Ceil(b.r.X+b.r.W+s)), int(math.Ceil(b.r.Y+b.r.H+s))
			for py := y0; py < y1; py++ {
				for px := x0; px < x1; px++ {
					x, y := float64(px)+0.5, float64(py)+0.5 // 픽셀 가운데; 브라우저 커서 좌표는 정수(픽셀 왼쪽 위)
					for _, c := range [][2]float64{{x, y}, {float64(px), float64(py)}} {
						cx, cy, ok := topSnap(hit, b.r, c[0], c[1])
						if !ok || !b.r.In(cx, cy) {
							t.Fatalf("%v %s: visible pixel (%v,%v) does not press the button", sz, b.key, c[0], c[1])
						}
						for j, o := range bs {
							if j != i && h.topBtnHit(u, o.r).In(c[0], c[1]) {
								t.Fatalf("%v: pixel (%v,%v) of %s also presses %s", sz, c[0], c[1], b.key, o.key)
							}
						}
					}
				}
			}
			// 단추 사이 틈에도 빈 곳이 없다(이웃 단추 둘 중 하나)
			if i+1 < len(bs) {
				n := bs[i+1]
				for x := n.r.X + n.r.W; x < b.r.X; x += 0.5 {
					if !hit.In(x, top.Y+top.H/2) && !h.topBtnHit(u, n.r).In(x, top.Y+top.H/2) {
						t.Fatalf("%v: dead gap at x=%v between %s and %s", sz, x, b.key, n.key)
					}
				}
			}
			// 단추 줄 위로 친다(가장자리 스크롤을 하지 않는 곳)
			if !h.overTopButtons(u, b.r.X+1, 0) || !h.overTopButtons(u, b.r.X+b.r.W/2, top.H-1) {
				t.Errorf("%v %s: not counted as over the top buttons", sz, b.key)
			}
		}
		if h.overTopButtons(u, bs[len(bs)-1].r.X-60*u.Sc, 1) || h.overTopButtons(u, float64(u.W)-20, top.H+2) {
			t.Errorf("%v: points away from the buttons counted as over them", sz)
		}
	}
}

func TestTopBarWorksWhileWindowOpen(t *testing.T) {
	u := topTestUI(1280, 720)
	h := &HUD{g: &Game{}}
	top := h.topRect(u)
	b := h.topBtnLayout(u)[2] // 통계
	c := click{b.r.X + 2, b.r.Y + 2, ebiten.MouseButtonLeft, true}
	if !topBarTakes(true, false, c, top) {
		t.Fatal("top bar click withheld while a window is open")
	}
	if topBarTakes(true, true, c, top) {
		t.Fatal("top bar took a click over the game-over screen")
	}
	if topBarTakes(false, false, c, top) {
		t.Fatal("top bar took the click away from the normal path (no window open)")
	}
	if below := (click{b.r.X + 2, top.H + 40, ebiten.MouseButtonLeft, true}); topBarTakes(true, false, below, top) {
		t.Fatal("click inside the window given to the top bar")
	}
	// 같은 단추는 닫고, 다른 단추는 창을 바꾼다
	h.topWindow(&h.statsOn)
	if !h.statsOn {
		t.Fatal("stats did not open")
	}
	h.topWindow(&h.diploOn)
	if !h.diploOn || h.statsOn {
		t.Fatalf("switching windows: diplo=%v stats=%v", h.diploOn, h.statsOn)
	}
	h.topWindow(&h.diploOn)
	if h.diploOn {
		t.Fatal("same button did not close its window")
	}
	h.menuOn, h.sndOn = true, true
	h.topWindow(&h.civInfo)
	if !h.civInfo || h.menuOn || h.sndOn {
		t.Fatal("문명 button did not replace the menu")
	}
	h.topWindow(&h.menuOn)
	if !h.menuOn || h.civInfo {
		t.Fatal("menu button did not open the menu")
	}
}

func TestEdgeScrollNotOverTopButtons(t *testing.T) {
	for _, sz := range [][2]int{{1280, 720}, {1366, 768}, {1920, 1080}, {800, 600}, {2560, 1440}} {
		u := topTestUI(sz[0], sz[1])
		h := &HUD{g: &Game{}}
		tr := h.topRect(u)
		run := func(in edgeInput) (sx, sy int) {
			var s edgeScroll
			for i := 0; i < 120; i++ {
				s.tick(1.0 / 60)
				dx, dy := s.step(in)
				sx, sy = sx+dx, sy+dy
			}
			return
		}
		at := func(x, y float64) edgeInput {
			return edgeInput{w: u.W, h: u.H, sc: u.Sc, inside: true, focused: true, topBar: tr.H, mx: x, my: y, overHUD: true, overBtn: h.overTopButtons(u, x, y)}
		}
		// 단추가 눌리는 자리(단추 사이 틈, 막대 맨 위 줄 포함)는 어디서도 스크롤하지 않는다
		for _, b := range h.topBtnLayout(u) {
			hit := h.topBtnHit(u, b.r)
			for _, p := range [][2]float64{{hit.X + 0.5, 0.5}, {hit.X + hit.W/2, 0}, {hit.X + hit.W - 0.5, tr.H - 0.5}, {hit.X + hit.W/2, tr.H / 2}} {
				in := at(p[0], p[1])
				if dx, dy := run(in); !in.overBtn || dx != 0 || dy != 0 {
					t.Fatalf("%v: scrolled over button %s at %v: over=%v %d,%d", sz, b.key, p, in.overBtn, dx, dy)
				}
			}
		}
		// 오른쪽 모서리 띠는 단추 자리와 겹치지 않고, 막대 줄에서 위·오른쪽으로 스크롤한다
		e := edgeBand(u.W, u.H)
		for _, b := range h.topBtnLayout(u) {
			if hit := h.topBtnHit(u, b.r); hit.X+hit.W > float64(u.W)-e {
				t.Fatalf("%v: button %s hit area reaches into the right edge band", sz, b.key)
			}
		}
		in := at(float64(u.W)-e/2, tr.H/2)
		if dx, dy := run(in); in.overBtn || dx <= 0 || dy >= 0 {
			t.Fatalf("%v: top-right corner band should scroll up-right: over=%v %d,%d", sz, in.overBtn, dx, dy)
		}
		// 단추 줄 왼쪽의 막대 줄은 위로 스크롤한다
		in = at(float64(u.W)/4, tr.H/2)
		if _, dy := run(in); in.overBtn || dy >= 0 {
			t.Fatalf("%v: top bar row left of the buttons should scroll up: over=%v dy=%d", sz, in.overBtn, dy)
		}
		// 틀을 벗어나면(마지막 자리가 막대 줄이어도) 스크롤하지 않는다
		in.inside = false
		if dx, dy := run(in); dx != 0 || dy != 0 {
			t.Fatalf("%v: scrolled outside the frame: %d,%d", sz, dx, dy)
		}
	}
}
