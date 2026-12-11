package main

import "testing"

// 전체 화면(웹) 가장자리 스크롤 회귀 시험.
//   - 위쪽 막대 줄은 창 모드에서만 위로 스크롤하는 띠다. 전체 화면에서는 막대 위(단추로 가는 길)에서 움직이지 않는다.
//   - 전체 화면에서 커서가 게임 틀을 벗어나도(틀 위에 사이트 막대가 남는 곳) 화면 끝에 닿아 있으면 그 방향으로 간다.
//     창 모드에서는 틀을 벗어나면 곧바로 멈춘다.
//   - 누른 자리는 clientX/Y 와 캔버스 표시 크기로만 계산한다(브라우저가 screen.*·outer* 를 다르게 알려 줘도 같다).
func TestEdgeScrollFullscreen(t *testing.T) {
	const w, h = 1920, 1080
	run := func(s *edgeScroll, ticks int, in edgeInput) (sx, sy int) {
		for i := 0; i < ticks; i++ {
			s.tick(1.0 / 60)
			dx, dy := s.step(in)
			sx, sy = sx+dx, sy+dy
		}
		return
	}
	base := edgeInput{w: w, h: h, sc: 1, inside: true, focused: true}
	// 위쪽 막대 줄 위(단추 왼쪽 빈 곳, 맨 위 끝의 띠 아래): 전체 화면(topBar 0)에서는 움직이지 않는다
	in := base
	in.mx, in.my, in.overHUD = 700, 20, true
	var s edgeScroll
	if dx, dy := run(&s, 120, in); dx != 0 || dy != 0 {
		t.Errorf("fullscreen: camera moved on the top bar row: %d,%d", dx, dy)
	}
	// 창 모드(topBar = 막대 높이)에서는 같은 자리가 위쪽 띠다
	in.topBar = 30
	s = edgeScroll{}
	if _, dy := run(&s, 120, in); dy >= 0 {
		t.Errorf("windowed: top bar row should scroll up, got %d", dy)
	}
	// 화면 맨 위 끝의 띠는 전체 화면에서도 위로 간다(단추 자리 밖)
	in = base
	in.mx, in.my, in.overHUD = 700, 2, true
	s = edgeScroll{}
	if _, dy := run(&s, 120, in); dy >= 0 {
		t.Errorf("fullscreen: top edge band should scroll up, got %d", dy)
	}
	// 네 끝 모두
	for _, c := range []struct {
		x, y   float64
		dx, dy int
	}{{0, 500, -1, 0}, {w - 1, 500, 1, 0}, {900, h - 1, 0, 1}} {
		in = base
		in.mx, in.my = c.x, c.y
		s = edgeScroll{}
		dx, dy := run(&s, 120, in)
		if sgn(dx) != c.dx || sgn(dy) != c.dy {
			t.Errorf("fullscreen edge (%v,%v): moved %d,%d", c.x, c.y, dx, dy)
		}
	}
	// 틀 밖 + 화면 끝(out): 그 방향으로 간다. 누른 HUD 단추를 떼기 전·포커스 없음에서는 가지 않는다
	in = base
	in.inside, in.mx, in.my, in.out = false, 700, 3, [2]int{0, -1}
	s = edgeScroll{}
	if dx, dy := run(&s, 120, in); dx != 0 || dy >= 0 {
		t.Errorf("fullscreen, outside the frame at the screen top: moved %d,%d", dx, dy)
	}
	in.focused = false
	s = edgeScroll{}
	if dx, dy := run(&s, 120, in); dx != 0 || dy != 0 {
		t.Errorf("unfocused: moved %d,%d", dx, dy)
	}
	// 틀 밖 + 화면 끝 아님(out 없음): 멈춘다
	in = base
	in.inside, in.mx, in.my = false, 700, 3
	s = edgeScroll{}
	if dx, dy := run(&s, 120, in); dx != 0 || dy != 0 {
		t.Errorf("outside the frame: moved %d,%d", dx, dy)
	}
}

func TestEdgeOutDirAndCursor(t *testing.T) {
	b := 10.0
	for _, c := range []struct {
		x, y   float64
		dx, dy int
	}{
		{0, 500, -1, 0}, {1919, 500, 1, 0}, {900, 0, 0, -1}, {900, 1079, 0, 1}, {1915, 3, 1, -1},
		{900, 24, 0, 0}, {900, 500, 0, 0}, {-200, 500, 0, 0}, {900, 1300, 0, 0},
	} {
		if dx, dy := edgeOutDir(c.x, c.y, 1920, 1080, b); dx != c.dx || dy != c.dy {
			t.Errorf("edgeOutDir(%v,%v) = %d,%d, want %d,%d", c.x, c.y, dx, dy, c.dx, c.dy)
		}
	}
	// 캔버스가 문서 몸통과 같은 크기로 보일 때: clientX/Y 그대로
	if x, y := cursorFromClient(1820, 19, 0, 0, 1920, 1080, 1920, 1080); x != 1820 || y != 19 {
		t.Errorf("cursor 1:1 = %v,%v", x, y)
	}
	// 캔버스가 밀리거나(문서 스크롤) 다른 크기로 보일 때도 보이는 자리와 게임 좌표가 맞는다
	if x, y := cursorFromClient(1000, 110, 40, 10, 960, 540, 1920, 1080); x != 1920 || y != 200 {
		t.Errorf("cursor scaled = %v,%v", x, y)
	}
	if x, y := cursorFromClient(520, 280, 40, 10, 960, 540, 1920, 1080); x != 960 || y != 540 {
		t.Errorf("cursor centre = %v,%v", x, y)
	}
}

func sgn(v int) int {
	switch {
	case v < 0:
		return -1
	case v > 0:
		return 1
	}
	return 0
}
