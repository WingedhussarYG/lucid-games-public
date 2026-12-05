package main

import "testing"

// 가장자리 스크롤 회귀 시험: 위쪽 HUD 단추 위·게임 화면 밖에서는 카메라가 움직이지 않고,
// 단추가 없는 진짜 화면 가장자리에서는 잠깐 기다린 뒤 움직인다.
func TestEdgeScrollHUDAndOutside(t *testing.T) {
	const w, h, sc = 1280, 720, 1.0
	u := &UI{W: w, H: h, Sc: sc}
	hud := &HUD{}
	top := hud.topRect(u)
	run := func(s *edgeScroll, ticks int, in edgeInput) (sx, sy int) {
		for i := 0; i < ticks; i++ {
			s.tick(1.0 / 60)
			dx, dy := s.step(in)
			sx, sy = sx+dx, sy+dy
		}
		return
	}
	base := edgeInput{w: w, h: h, sc: sc, inside: true, focused: true}
	// 1) 위쪽 막대의 단추 자리(막대 안, 가장자리 폭 안): 2초 동안 머물러도 움직이지 않는다.
	for _, x := range []float64{w - 150, w - 400, w / 2} {
		in := base
		in.mx, in.my = x, 6
		in.overHUD = top.In(in.mx, in.my)
		if !in.overHUD {
			t.Fatalf("test point (%v,%v) should be on the top bar", in.mx, in.my)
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
	// 4) 맨 바깥 띠(2px)는 위쪽 막대 위라도 가장자리로 친다.
	in = base
	in.mx, in.my = 640, 0
	in.overHUD = true
	s = edgeScroll{}
	if _, dy := run(&s, 60, in); dy >= 0 {
		t.Errorf("outermost top strip should still scroll up: %d", dy)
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

// 웹: 커서가 게임 틀의 가장자리를 넘어 나가면(런처 위쪽 막대·창 밖) 그 방향으로 계속 스크롤한다.
// 나간 방향을 모르면(가장자리가 아닌 곳으로 나갔으면) 움직이지 않고, 창이 포커스를 잃거나 HUD 에서 누른 단추를 떼지 않았으면 멈춘다.
func TestEdgeScrollLeavesFrame(t *testing.T) {
	const w, h, sc = 1280, 720, 1.0
	run := func(s *edgeScroll, ticks int, in edgeInput) (sx, sy int) {
		for i := 0; i < ticks; i++ {
			s.tick(1.0 / 60)
			dx, dy := s.step(in)
			sx, sy = sx+dx, sy+dy
		}
		return
	}
	base := edgeInput{w: w, h: h, sc: sc, inside: false, focused: true, mx: 640, my: 0}
	for _, d := range [][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}, {-1, -1}, {1, 1}} {
		in := base
		in.exit = d
		var s edgeScroll
		dx, dy := run(&s, 120, in)
		if sign(dx) != d[0] || sign(dy) != d[1] || dx*d[0] < 60 && d[0] != 0 || dy*d[1] < 60 && d[1] != 0 {
			t.Errorf("left the frame toward %v: camera moved %d,%d", d, dx, dy)
		}
		in.focused = false
		if dx, dy := run(&s, 60, in); dx != 0 || dy != 0 {
			t.Errorf("kept scrolling toward %v after the window lost focus: %d,%d", d, dx, dy)
		}
	}
	var s edgeScroll
	if dx, dy := run(&s, 120, base); dx != 0 || dy != 0 {
		t.Errorf("scrolled outside the frame with no exit edge: %d,%d", dx, dy)
	}
	// HUD 위에서 누른 단추를 떼지 않은 채 나가면 움직이지 않는다
	in := base
	in.exit = [2]int{0, -1}
	in.inside, in.overHUD, in.mx, in.my, in.pressed, in.justPressed = true, true, 640, 6, true, true
	s = edgeScroll{}
	run(&s, 2, in)
	in.inside, in.overHUD, in.justPressed = false, false, false
	if dx, dy := run(&s, 120, in); dx != 0 || dy != 0 {
		t.Errorf("scrolled after dragging out of a HUD button: %d,%d", dx, dy)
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
