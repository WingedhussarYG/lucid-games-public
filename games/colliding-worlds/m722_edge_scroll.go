package main

import "math"

// 화면 가장자리 스크롤 판정.
//
// 예전에는 커서가 화면 가장자리 폭 안이면 무조건 카메라를 움직였다. 위쪽 HUD 막대의 단추(메뉴·외교·통계 등)가 그 폭 안에
// 걸쳐 있어 단추를 누르려고 하면 카메라가 미끄러졌고, 웹에서는 커서가 게임 틀 밖으로 나가도 마지막 위치가 가장자리에 남아
// 카메라가 지도 끝까지 내달렸다. 이제는:
//   - 커서가 게임 화면 안에 있을 때만(웹: 게임 틀 안에 있다는 브라우저 신호까지 확인) 한다. 틀 밖으로 나가면 바로 멈춘다.
//   - 가장자리 띠는 화면 안쪽 edgeBand 폭이다(네 변 모두). 위쪽은 띠에 더해 HUD 위쪽 막대 줄 전체가 위로 스크롤하는 띠다
//     (게임 틀이 화면 끝에 붙어 있지 않아도 틀을 벗어나지 않고 위로 스크롤할 수 있게).
//   - 전체 화면(웹)에서는 위쪽 막대 줄을 띠로 치지 않는다(화면 맨 위 끝의 띠만). 막대의 단추를 누르러 가는 동안 화면이 움직이지 않는다.
//     게임 틀 위에 사이트 막대가 남는 전체 화면에서는 커서가 틀을 벗어나도 화면 끝에 닿아 있으면 그 방향으로 계속 간다(edgeInput.out).
//   - 누른 자리와 가장자리 판정은 마우스 이벤트의 clientX/Y 와 캔버스의 실제 표시 크기만으로 한다(m723).
//   - 위쪽 막대 단추의 누르는 자리(m742) 위에서는 하지 않는다. 아래쪽 막대의 명령판·미니맵·정보판, 점수판·분대 목록·목표 창처럼
//     누르는 HUD 패널 위에서도 하지 않는다(막대의 빈 테두리는 띠로 친다).
//   - HUD 위에서 누른 마우스 단추를 떼기 전까지는 하지 않는다.
//   - 막혔다가 다시 돌아오면 edgeScrollDelay 동안 기다렸다가 다시 한다(들어오자마자 튀지 않게).

const edgeScrollDelay = 0.3 // 초

type edgeScroll struct {
	t, hold float64
	n, last int  // 틱 번호, 마지막으로 step 한 틱
	hudDown bool // HUD 위에서 누른 왼쪽·오른쪽 단추를 아직 떼지 않았다
}

// tick: HUD 갱신마다(창·메뉴가 열려 카메라 처리를 건너뛰는 틱에도) 맨 먼저 부른다.
func (s *edgeScroll) tick(dt float64) {
	s.t += dt
	s.n++
}

// edgeInput: 가장자리 스크롤 판정에 쓰는 한 틱의 입력.
type edgeInput struct {
	mx, my               float64
	w, h                 int
	sc                   float64
	inside, overHUD      bool   // 커서가 게임 화면 안인가, HUD(막대 포함) 위인가
	topBar               bool   // 커서가 위쪽 막대 줄 위(단추 자리 밖이면 위로 스크롤하는 띠)
	onButton             bool   // 커서가 위쪽 막대 단추의 누르는 자리 위(스크롤하지 않는다)
	overPanel            bool   // 커서가 누르는 HUD 패널 위(명령판·미니맵·정보판·점수판·분대 목록·목표 창)
	out                  [2]int // 웹 전체 화면: 커서가 게임 틀 밖에서 화면 끝에 닿아 있는 방향(가로·세로 -1, 0, 1)
	focused              bool
	pressed, justPressed bool // 왼쪽·오른쪽 단추
}

// step: 이번 틱에 카메라를 움직일 방향(-1, 0, 1)을 돌려준다. 바로 앞 틱에 step 하지 않았으면
// (메뉴·창·채팅이 열려 있었으면) 다시 기다렸다가 움직인다.
func (s *edgeScroll) step(in edgeInput) (dx, dy int) {
	if s.last == 0 || s.last != s.n-1 { // 첫 틱(게임 시작·불러오기 직후)도 기다린다
		s.hold = s.t + edgeScrollDelay
	}
	s.last = s.n
	if in.justPressed && in.overHUD {
		s.hudDown = true
	}
	if !in.pressed {
		s.hudDown = false
	}
	// 전체 화면인데 게임 틀 위에 사이트 막대가 남아 있는 곳: 커서를 화면 끝까지 밀면 틀을 벗어난다. 화면 끝에 닿아 있는 동안은 그 방향으로 간다
	if !in.inside && in.focused && !s.hudDown && in.out != [2]int{} {
		if s.t < s.hold {
			return 0, 0
		}
		return in.out[0], in.out[1]
	}
	if !in.focused || !in.inside || s.hudDown || in.onButton || in.overPanel {
		s.hold = s.t + edgeScrollDelay
		return 0, 0
	}
	if s.t < s.hold {
		return 0, 0
	}
	W, H := float64(in.w), float64(in.h)
	e := edgeBand(in.w, in.h)
	if in.mx <= e {
		dx = -1
	} else if in.mx >= W-e-1 {
		dx = 1
	}
	if in.my <= e || in.topBar {
		dy = -1
	} else if in.my >= H-e-1 {
		dy = 1
	}
	return dx, dy
}

// edgeBand: 가장자리 띠 폭(게임 픽셀, 웹에서는 CSS 픽셀과 같다). 최소 10px.
func edgeBand(w, h int) float64 { return math.Max(10, math.Min(float64(w), float64(h))*0.014) }

// cursorInside: 커서가 게임 화면(w×h) 안에 있는가. 웹에서는 브라우저가 커서가 게임 틀을 떠났다고 알린 뒤로는 거짓이다.
func cursorInside(mx, my float64, w, h int) bool {
	return platformPointerIn() && mx >= 0 && my >= 0 && mx < float64(w) && my < float64(h)
}

// edgeOutDir: 뷰포트(w×h) 안 자리 (x,y)가 닿아 있는 화면 끝의 방향. 띠 폭 band, 뷰포트 밖이면 0.
func edgeOutDir(x, y, w, h, band float64) (dx, dy int) {
	if x < -band || y < -band || x > w+band || y > h+band {
		return 0, 0
	}
	if x < band {
		dx = -1
	} else if x >= w-band {
		dx = 1
	}
	if y < band {
		dy = -1
	} else if y >= h-band {
		dy = 1
	}
	return dx, dy
}

// cursorFromClient: 마우스 이벤트의 clientX/Y 를 캔버스의 표시 자리(left, top, rw×rh)에 맞춰 게임 좌표(w×h)로 바꾼다.
func cursorFromClient(cx, cy, left, top, rw, rh float64, w, h int) (float64, float64) {
	return math.Floor((cx - left) * float64(w) / rw), math.Floor((cy - top) * float64(h) / rh)
}

// edgeOut: 커서가 게임 틀 밖에서 화면 끝에 닿아 있는 방향(웹 전체 화면에서만 0 이 아니다).
func edgeOut(w, h int) [2]int {
	dx, dy := platformEdgeOut(edgeBand(w, h))
	return [2]int{dx, dy}
}
