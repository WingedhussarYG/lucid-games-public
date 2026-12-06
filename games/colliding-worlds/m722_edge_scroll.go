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
	inside, overHUD      bool // 커서가 게임 화면 안인가, HUD(막대 포함) 위인가
	topBar               bool // 커서가 위쪽 막대 줄 위(단추 자리 밖이면 위로 스크롤하는 띠)
	onButton             bool // 커서가 위쪽 막대 단추의 누르는 자리 위(스크롤하지 않는다)
	overPanel            bool // 커서가 누르는 HUD 패널 위(명령판·미니맵·정보판·점수판·분대 목록·목표 창)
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
