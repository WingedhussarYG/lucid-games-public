package main

import (
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// 위쪽 막대 단추 회귀 시험(m742): 그려진 단추의 모든 픽셀(테두리 포함)이 한 번의 클릭으로 그 단추를 누르고,
// 창이 열려 있어도 단추가 눌리며, 단추 위에서는 가장자리 스크롤을 하지 않는다.
func TestTopBarButtonsClick(t *testing.T) {
	g := tacGame(tmap(0), 96, 5, 1, tcv(0, 0), tcv(0, 1))
	app := &App{speed: 1}
	for _, sc := range []float64{0.7, 0.7 * defaultUIScale, 1, 1.5, 2.2} {
		for _, size := range [][2]int{{1280, 720}, {1920, 1080}, {1024, 640}} {
			u := &UI{W: size[0], H: size[1], Sc: sc}
			h := &HUD{g: g, app: app, placing: -1}
			bs := h.topButtons(u)
			if len(bs) < 5 {
				t.Fatalf("only %d top-bar buttons", len(bs))
			}
			tr := h.topRect(u)
			for i, b := range bs {
				// 누르는 자리: 막대 높이 전체, 막대 안, 이웃 단추와 겹치지 않는다
				if b.hit.Y > tr.Y || b.hit.Y+b.hit.H < tr.Y+tr.H || b.hit.X+b.hit.W > float64(u.W) {
					t.Errorf("sc %.2f %v %q: hit %+v does not span the bar %+v", sc, size, b.label, b.hit, tr)
				}
				if i > 0 && b.hit.X+b.hit.W > bs[i-1].hit.X+1e-9 {
					t.Errorf("sc %.2f %v: %q overlaps %q", sc, size, b.label, bs[i-1].label)
				}
				// 그려지는 픽셀: 테두리(1.5*Sc 굵기)가 사각형 밖으로 반만큼 나간다. 커서 좌표는 정수 픽셀이다.
				s := 1.5 * sc / 2
				x0, x1 := int(math.Floor(b.draw.X-s)), int(math.Ceil(b.draw.X+b.draw.W+s))-1
				y0, y1 := int(math.Floor(b.draw.Y-s)), int(math.Ceil(b.draw.Y+b.draw.H+s))-1
				for y := y0; y <= y1; y++ {
					for x := x0; x <= x1; x++ {
						if !b.hit.In(float64(x), float64(y)) {
							t.Fatalf("sc %.2f %v %q: drawn pixel (%d,%d) is not clickable (hit %+v)", sc, size, b.label, x, y, b.hit)
						}
					}
				}
			}
		}
	}

	u := &UI{W: 1280, H: 720, Sc: 0.7 * defaultUIScale}
	h := &HUD{g: g, app: app, placing: -1}
	find := func(prefix string) topButton {
		for _, b := range h.topButtons(u) {
			if len(b.label) >= len(prefix) && b.label[:len(prefix)] == prefix {
				return b
			}
		}
		t.Fatalf("no %q button", prefix)
		return topButton{}
	}
	clickAt := func(x, y float64) bool {
		u.clk = click{x, y, ebiten.MouseButtonLeft, true}
		return h.topButtonsClick(u, h.topButtons(u))
	}
	// 한 번의 클릭으로: 가운데·네 귀퉁이·막대 맨 위 줄·막대 맨 아래 줄
	panels := []struct {
		prefix string
		on     *bool
	}{{"메뉴", &h.menuOn}, {"진영 (", &h.civInfo}, {"통계", &h.statsOn}, {"외교", &h.diploOn}}
	for _, p := range panels {
		b := find(p.prefix)
		for _, pt := range [][2]float64{{b.draw.X + b.draw.W/2, b.draw.Y + b.draw.H/2}, {math.Floor(b.draw.X), math.Floor(b.draw.Y)},
			{math.Ceil(b.draw.X + b.draw.W), math.Ceil(b.draw.Y + b.draw.H)}, {b.draw.X + 2, 0}, {b.draw.X + 2, h.topRect(u).H - 0.5}} {
			h.civInfo, h.statsOn, h.diploOn, h.menuOn = false, false, false, false
			if !clickAt(pt[0], pt[1]) || !*p.on {
				t.Errorf("%s: click at %v did not open it", p.prefix, pt)
			}
			*p.on = false
		}
	}
	sp := find("속도")
	before := app.speed
	if !clickAt(sp.draw.X+1, sp.draw.Y+sp.draw.H) || app.speed == before {
		t.Errorf("speed button: speed %v -> %v", before, app.speed)
	}
	// 창이 열려 있어도 단추가 받는다: 같은 단추는 닫고, 다른 단추는 그 창으로 바꾼다. 속도도 바뀐다.
	h.statsOn = true
	st := find("통계")
	c := click{st.draw.X + 5, st.draw.Y + 5, ebiten.MouseButtonLeft, true}
	if !h.topBarTakes(u, c) {
		t.Fatal("top bar does not take a click while the statistics panel is open")
	}
	if clickAt(c.x, c.y); h.statsOn {
		t.Error("statistics button did not close its panel")
	}
	h.statsOn = true
	dp := find("외교")
	if clickAt(dp.draw.X+5, dp.draw.Y+5); h.statsOn || !h.diploOn {
		t.Errorf("diplomacy button with statistics open: stats %v diplo %v", h.statsOn, h.diploOn)
	}
	h.diploOn, h.menuOn, h.sndOn = false, true, true
	cv := find("진영 (")
	if clickAt(cv.draw.X+5, cv.draw.Y+5); h.menuOn || h.sndOn || !h.civInfo {
		t.Errorf("faction button with the menu open: menu %v sound %v civ %v", h.menuOn, h.sndOn, h.civInfo)
	}
	h.civInfo = false
	// 게임이 끝난 화면에서는 받지 않는다. 막대의 단추 아닌 곳(자원 표시)도 받지 않는다.
	g.Over, h.overSeen = true, false
	if h.topBarTakes(u, c) {
		t.Error("top bar took a click over the game-over screen")
	}
	g.Over = false
	if h.topBarTakes(u, click{40, 10, ebiten.MouseButtonLeft, true}) {
		t.Error("the resource strip is not a button")
	}

	// 가장자리 스크롤: 단추의 누르는 자리 위(맨 위 줄 포함)에서는 2초 머물러도 움직이지 않는다. 단추가 없는 맨 위 줄은 움직인다.
	run := func(in edgeInput) (sx, sy int) {
		var s edgeScroll
		for i := 0; i < 120; i++ {
			s.tick(1.0 / 60)
			dx, dy := s.step(in)
			sx, sy = sx+dx, sy+dy
		}
		return
	}
	for _, b := range h.topButtons(u) {
		for _, y := range []float64{0, 1, b.draw.Y, b.draw.Y + b.draw.H/2} {
			for _, x := range []float64{b.hit.X, b.draw.X + b.draw.W/2, b.hit.X + b.hit.W - 0.5} {
				in := edgeInput{mx: x, my: y, w: u.W, h: u.H, sc: u.Sc, inside: true, focused: true, overHUD: h.overHUD(u, x, y), onButton: h.topButtonAt(u, x, y)}
				if !in.onButton {
					t.Fatalf("(%v,%v) should be on %q", x, y, b.label)
				}
				if dx, dy := run(in); dx != 0 || dy != 0 {
					t.Errorf("camera moved with the cursor on %q at (%v,%v): %d,%d", b.label, x, y, dx, dy)
				}
			}
		}
	}
	if _, dy := run(edgeInput{mx: 640, my: 0, w: u.W, h: u.H, sc: u.Sc, inside: true, focused: true, overHUD: true}); dy >= 0 {
		t.Errorf("top row away from the buttons should still scroll up: %d", dy)
	}
}
