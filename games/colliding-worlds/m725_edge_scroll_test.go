package main

import "testing"

// 가장자리 스크롤 회귀 시험(m722): 안쪽 띠(네 변)와 위쪽 막대 줄(단추 자리 밖)에서는 잠깐 기다린 뒤 움직이고,
// 위쪽 막대 단추·누르는 HUD 패널 위, 게임 틀 밖에서는 움직이지 않는다. 틀 밖으로 나가면 바로 멈춘다.

type edgeRig struct {
	u *UI
	h *HUD
}

func newEdgeRig(t *testing.T) edgeRig {
	t.Helper()
	g := tacGame(tmap(0), 96, 5, 1, tcv(0, 0), tcv(0, 1))
	u := &UI{W: 1280, H: 720, Sc: 0.7 * defaultUIScale}
	return edgeRig{u, &HUD{g: g, app: &App{speed: 1}, placing: -1}}
}

// at: (x,y) 에서의 한 틱 입력(HUD 판정은 실제 HUD 와 같다).
func (r edgeRig) at(x, y float64) edgeInput {
	u, h := r.u, r.h
	return edgeInput{mx: x, my: y, w: u.W, h: u.H, sc: u.Sc, inside: cursorInside(x, y, u.W, u.H), focused: true,
		overHUD: h.overHUD(u, x, y), topBar: h.topRect(u).In(x, y), onButton: h.topButtonAt(u, x, y), overPanel: h.overPanel(u, x, y)}
}

func edgeRun(s *edgeScroll, ticks int, in edgeInput) (sx, sy int) {
	for i := 0; i < ticks; i++ {
		s.tick(1.0 / 60)
		dx, dy := s.step(in)
		sx, sy = sx+dx, sy+dy
	}
	return
}

func edgeSign(v int) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}

func TestEdgeScrollBands(t *testing.T) {
	r := newEdgeRig(t)
	W, H := float64(r.u.W), float64(r.u.H)
	e := edgeBand(r.u.W, r.u.H)
	if e < 8 || e > 16 {
		t.Fatalf("edge band %v px: want 8-16", e)
	}
	bar := r.h.topRect(r.u)
	bs := r.h.topButtons(r.u)
	left := bs[len(bs)-1].hit.X // 맨 왼쪽 단추의 누르는 자리
	// 왼쪽·오른쪽 띠를 볼 높이: 분대 목록(전술 전투, 왼쪽 위)과 아래쪽 막대 사이
	tp := r.h.tacPanelRect(r.u)
	my := (tp.Y + tp.H + r.h.bottomRect(r.u).Y) / 2
	cases := []struct {
		name   string
		x, y   float64
		dx, dy int
	}{
		{"map centre", W / 2, H / 2, 0, 0},
		{"top band row 0, away from buttons", 400, 0, 0, -1},
		{"top bar row, middle of the bar", 400, bar.H - 1, 0, -1},
		{"top bar row, just left of the buttons", left - 1, bar.H / 2, 0, -1},
		{"top-left corner (bar row)", 2, bar.H / 2, -1, -1},
		{"top-left corner (row 0)", 0, 0, -1, -1},
		{"top-right corner, right of the menu button", W - 1, 0, 1, -1},
		{"left band", e, my, -1, 0},
		{"right band", W - e - 1, my, 1, 0},
		{"bottom band (bottom bar rim)", W / 2, H - 2, 0, 1},
		{"bottom-left corner", 1, H - 1, -1, 1},
		{"bottom-right corner", W - 1, H - 1, 1, 1},
		{"just inside the left band", e + 1, my, 0, 0},
		{"just below the top bar", 400, bar.H + 1, 0, 0},
	}
	for _, c := range cases {
		in := r.at(c.x, c.y)
		var s edgeScroll
		if dx, dy := edgeRun(&s, int(edgeScrollDelay*60)-1, in); dx != 0 || dy != 0 {
			t.Errorf("%s: moved during the start delay", c.name)
		}
		dx, dy := edgeRun(&s, 60, in)
		if edgeSign(dx) != c.dx || edgeSign(dy) != c.dy {
			t.Errorf("%s (%v,%v): moved %d,%d, want direction %d,%d", c.name, c.x, c.y, dx, dy, c.dx, c.dy)
		}
	}
	// 위쪽 막대 단추의 누르는 자리 위(맨 위 줄 포함)에서는 움직이지 않는다
	for _, b := range bs {
		for _, y := range []float64{0, 1, b.draw.Y, b.draw.Y + b.draw.H/2, bar.H - 1} {
			for _, x := range []float64{b.hit.X, b.draw.X + b.draw.W/2, b.hit.X + b.hit.W - 0.5} {
				var s edgeScroll
				if dx, dy := edgeRun(&s, 120, r.at(x, y)); dx != 0 || dy != 0 {
					t.Errorf("camera moved on %q at (%v,%v): %d,%d", b.label, x, y, dx, dy)
				}
			}
		}
	}
	// 누르는 HUD 패널(미니맵) 위의 가장자리 근처는 움직이지 않는다
	mm := r.h.miniRect(r.u)
	var s edgeScroll
	if dx, dy := edgeRun(&s, 120, r.at(mm.X+mm.W-1, mm.Y+mm.H/2)); dx != 0 || dy != 0 {
		t.Errorf("camera moved over the minimap: %d,%d", dx, dy)
	}
}

func TestEdgeScrollStopsOutside(t *testing.T) {
	r := newEdgeRig(t)
	W, H := float64(r.u.W), float64(r.u.H)
	tp := r.h.tacPanelRect(r.u)
	my := (tp.Y + tp.H + r.h.bottomRect(r.u).Y) / 2
	// 띠에서 스크롤하던 중 틀 밖으로 나가면(웹: 브라우저가 틀을 떠났다고 알린다. 좌표는 마지막 가장자리 값으로 남는다)
	// 바로 다음 틱부터 멈추고, 밖에 있는 동안 계속 멈춰 있다.
	for _, p := range [][2]float64{{400, 0}, {W - 1, 0}, {0, 0}, {0, my}, {W - 1, my}, {W / 2, H - 1}, {0, H - 1}, {W - 1, H - 1}} {
		in := r.at(p[0], p[1])
		var s edgeScroll
		if dx, dy := edgeRun(&s, 60, in); dx == 0 && dy == 0 {
			t.Fatalf("(%v,%v) should scroll while inside", p[0], p[1])
		}
		in.inside = false
		s.tick(1.0 / 60)
		if dx, dy := s.step(in); dx != 0 || dy != 0 {
			t.Errorf("left the frame at (%v,%v): still scrolling on the next tick %d,%d", p[0], p[1], dx, dy)
		}
		if dx, dy := edgeRun(&s, 120, in); dx != 0 || dy != 0 {
			t.Errorf("left the frame at (%v,%v): scrolled %d,%d while outside", p[0], p[1], dx, dy)
		}
		// 다시 들어오면 기다렸다가 다시 한다
		in.inside = true
		if dx, dy := edgeRun(&s, int(edgeScrollDelay*60)-1, in); dx != 0 || dy != 0 {
			t.Errorf("re-entered at (%v,%v): moved before the delay", p[0], p[1])
		}
	}
	// 좌표가 화면 밖이면(데스크톱: 창 밖) 움직이지 않는다
	for _, p := range [][2]float64{{640, -40}, {-30, 300}, {W + 20, 300}, {640, H + 50}} {
		var s edgeScroll
		if dx, dy := edgeRun(&s, 120, r.at(p[0], p[1])); dx != 0 || dy != 0 {
			t.Errorf("cursor outside at %v: moved %d,%d", p, dx, dy)
		}
	}
	// 창이 포커스를 잃으면 멈춘다
	in := r.at(400, 0)
	in.focused = false
	var s edgeScroll
	if dx, dy := edgeRun(&s, 120, in); dx != 0 || dy != 0 {
		t.Errorf("scrolled without focus: %d,%d", dx, dy)
	}
	// HUD 위에서 누른 단추를 띠로 끌고 와도 떼기 전에는 움직이지 않고, 떼면 기다렸다가 다시 한다
	s = edgeScroll{}
	b := r.h.topButtons(r.u)[0]
	in = r.at(b.draw.X+5, b.draw.Y+5)
	in.pressed, in.justPressed = true, true
	edgeRun(&s, 1, in)
	in = r.at(2, my)
	in.pressed = true
	if dx, _ := edgeRun(&s, 60, in); dx != 0 {
		t.Errorf("edge scroll while a HUD press is held: %d", dx)
	}
	in.pressed = false
	edgeRun(&s, int(edgeScrollDelay*60)+1, in)
	if dx, _ := edgeRun(&s, 10, in); dx >= 0 {
		t.Errorf("edge scroll did not resume after releasing the HUD press")
	}
	// 창·메뉴가 열려 step 을 건너뛴 틱이 있으면 다시 기다린다
	s.tick(1.0 / 60)
	s.tick(1.0 / 60)
	if dx, _ := s.step(in); dx != 0 {
		t.Errorf("edge scroll resumed immediately after a menu closed")
	}
}
