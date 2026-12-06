package main

import "testing"

// 가장자리 스크롤 회귀 시험: 위쪽 HUD 단추 위·게임 화면 밖에서는 카메라가 움직이지 않고,
// 가장자리 띠(위쪽 막대 줄 포함)에서는 잠깐 기다린 뒤 움직인다.
func TestEdgeScrollHUDAndOutside(t *testing.T) {
	const w, h, sc = 1280, 720, 1.0
	u := &UI{W: w, H: h, Sc: sc}
	hud := &HUD{g: &Game{}}
	top := hud.topRect(u)
	run := func(s *edgeScroll, ticks int, in edgeInput) (sx, sy int) {
		for i := 0; i < ticks; i++ {
			s.tick(1.0 / 60)
			dx, dy := s.step(in)
			sx, sy = sx+dx, sy+dy
		}
		return
	}
	base := edgeInput{w: w, h: h, sc: sc, inside: true, focused: true, topBar: top.H}
	// 1) 위쪽 막대의 단추 자리(막대 안, 가장자리 폭 안): 2초 동안 머물러도 움직이지 않는다.
	for _, x := range []float64{w - 150, w - 400} {
		in := base
		in.mx, in.my = x, 6
		in.overHUD = top.In(in.mx, in.my)
		in.overBtn = hud.overTopButtons(u, in.mx, in.my)
		if !in.overHUD || !in.overBtn {
			t.Fatalf("test point (%v,%v) should be on the top bar buttons", in.mx, in.my)
		}
		var s edgeScroll
		if dx, dy := run(&s, 120, in); dx != 0 || dy != 0 {
			t.Errorf("camera moved over the top HUD button at x=%v: %d,%d", x, dx, dy)
		}
		// 단추를 누른 채(클릭) 있어도 그대로
		in.pressed, in.justPressed = true, true
		if dx, dy := run(&s, 30, in); dx != 0 || dy != 0 {
			t.Errorf("camera moved while clicking the top HUD button: %d,%d", dx, dy)
		}
	}
	// 2) 커서가 게임 화면 밖(웹: 사이트 막대 위)이면 마지막 위치가 가장자리여도 움직이지 않는다.
	for _, p := range [][2]float64{{640, 0}, {640, -40}, {-30, 300}, {w + 20, 300}, {640, h + 50}} {
		in := base
		in.mx, in.my = p[0], p[1]
		in.inside = cursorInside(in.mx, in.my, w, h)
		if p[1] == 0 {
			in.inside = false // 웹: 브라우저가 틀을 떠났다고 알린 경우(좌표는 화면 안에 남아 있다)
		}
		var s edgeScroll
		if dx, dy := run(&s, 120, in); dx != 0 || dy != 0 {
			t.Errorf("camera moved with the cursor outside the game at %v: %d,%d", p, dx, dy)
		}
	}
	// 3) HUD 가 없는 왼쪽·오른쪽 가장자리(지도 위)는 움직인다. 들어온 직후 edgeScrollDelay 동안은 쉰다.
	in := base
	in.mx, in.my = 2, 360
	var s edgeScroll
	delay := int(edgeScrollDelay*60) - 1
	if dx, _ := run(&s, delay, in); dx != 0 {
		t.Errorf("edge scroll started before the resume delay")
	}
	if dx, _ := run(&s, 60, in); dx >= 0 {
		t.Errorf("edge scroll at the free left edge did not move the camera left: %d", dx)
	}
	in.mx = w - 3
	if dx, _ := run(&s, 30, in); dx <= 0 {
		t.Errorf("edge scroll at the free right edge did not move the camera right: %d", dx)
	}
	// 4) 위쪽 막대 줄(단추가 없는 곳)은 위쪽 띠: 맨 위 줄도, 막대 아래쪽 끝도 위로 스크롤한다. 위쪽 두 모서리도 막대 줄로.
	for _, p := range [][3]float64{{640, 0, 0}, {640, top.H - 1, 0}, {3, top.H / 2, -1}, {w - 3, top.H / 2, 1}, {w - edgeBand(w, h), 2, 1}} {
		in = base
		in.mx, in.my = p[0], p[1]
		in.overHUD = top.In(in.mx, in.my)
		in.overBtn = hud.overTopButtons(u, in.mx, in.my)
		s = edgeScroll{}
		if dx, dy := run(&s, 60, in); in.overBtn || dy >= 0 || sign(dx) != int(p[2]) {
			t.Errorf("top bar row at %v should scroll up (and sideways %v): over=%v %d,%d", p[:2], p[2], in.overBtn, dx, dy)
		}
	}
	// 4b) 아래쪽 띠는 아래 HUD 위라도 스크롤하고, 띠 바로 안쪽(HUD 위)은 하지 않는다.
	in = base
	in.mx, in.my, in.overHUD = 640, h-edgeBand(w, h), true
	s = edgeScroll{}
	if _, dy := run(&s, 60, in); dy <= 0 {
		t.Errorf("bottom band over the bottom HUD should scroll down: %d", dy)
	}
	in.my = h - edgeBand(w, h) - 2
	s = edgeScroll{}
	if dx, dy := run(&s, 60, in); dx != 0 || dy != 0 {
		t.Errorf("HUD just inside the bottom band scrolled: %d,%d", dx, dy)
	}
	// 5) HUD 위에서 누른 단추를 지도 가장자리로 끌고 와도 떼기 전에는 움직이지 않는다.
	in = base
	s = edgeScroll{}
	in.mx, in.my, in.overHUD, in.pressed, in.justPressed = 900, 15, true, true, true
	run(&s, 1, in)
	in.mx, in.my, in.overHUD, in.justPressed = 2, 360, false, false
	if dx, _ := run(&s, 60, in); dx != 0 {
		t.Errorf("edge scroll while a HUD press is held: %d", dx)
	}
	in.pressed = false
	run(&s, int(edgeScrollDelay*60)+1, in)
	if dx, _ := run(&s, 10, in); dx >= 0 {
		t.Errorf("edge scroll did not resume after releasing the HUD press")
	}
	// 6) 창·메뉴가 열려 step 을 건너뛴 틱이 있으면 다시 기다린다.
	s.tick(1.0 / 60) // step 없이 한 틱
	s.tick(1.0 / 60)
	if dx, _ := s.step(in); dx != 0 {
		t.Errorf("edge scroll resumed immediately after a menu closed")
	}
}

// 웹: 커서가 게임 틀을 벗어나면(런처 위쪽 막대·창 밖) 마지막 자리가 가장자리 띠여도 곧바로 멈춘다(나간 방향으로 계속 스크롤하지 않는다).
func TestEdgeScrollLeavesFrame(t *testing.T) {
	const w, h, sc = 1280, 720, 1.0
	u := &UI{W: w, H: h, Sc: sc}
	top := (&HUD{g: &Game{}}).topRect(u)
	run := func(s *edgeScroll, ticks int, in edgeInput) (sx, sy int) {
		for i := 0; i < ticks; i++ {
			s.tick(1.0 / 60)
			dx, dy := s.step(in)
			sx, sy = sx+dx, sy+dy
		}
		return
	}
	// 띠 안에서 스크롤하던 커서가 그 방향으로 틀을 벗어난다(Ebiten 은 마지막 자리를 그대로 돌려준다)
	for _, p := range [][2]float64{{640, 0}, {640, top.H / 2}, {640, h - 1}, {0, 360}, {w - 1, 360}, {0, 0}, {w - 1, h - 1}} {
		in := edgeInput{w: w, h: h, sc: sc, inside: true, focused: true, topBar: top.H, mx: p[0], my: p[1], overHUD: top.In(p[0], p[1])}
		var s edgeScroll
		if dx, dy := run(&s, 60, in); dx == 0 && dy == 0 {
			t.Fatalf("control: band at %v should scroll", p)
		}
		in.inside = false
		if dx, dy := s.step(in); dx != 0 || dy != 0 {
			t.Errorf("kept scrolling on the tick the cursor left the frame at %v: %d,%d", p, dx, dy)
		}
		if dx, dy := run(&s, 120, in); dx != 0 || dy != 0 {
			t.Errorf("scrolled outside the frame (left at %v): %d,%d", p, dx, dy)
		}
		// 돌아오면 잠깐 기다렸다가 다시
		in.inside = true
		if dx, dy := run(&s, int(edgeScrollDelay*60)-1, in); dx != 0 || dy != 0 {
			t.Errorf("resumed without the delay after coming back at %v", p)
		}
		if dx, dy := run(&s, 30, in); dx == 0 && dy == 0 {
			t.Errorf("did not resume after coming back at %v", p)
		}
	}
	// 창이 포커스를 잃어도 멈춘다
	in := edgeInput{w: w, h: h, sc: sc, inside: true, focused: false, topBar: top.H, mx: 0, my: 360}
	var s edgeScroll
	if dx, dy := run(&s, 60, in); dx != 0 || dy != 0 {
		t.Errorf("scrolled without focus: %d,%d", dx, dy)
	}
}

func sign(v int) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}
