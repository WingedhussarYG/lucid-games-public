package main

import "math"

// 화면 가장자리 스크롤 판정(HUD 막대 위 오작동 수정).
//
// 예전에는 커서가 화면 가장자리 폭(약 10~15px) 안이면 무조건 카메라를 움직였다. 위쪽 HUD 막대의 단추(메뉴·외교·통계 등)가
// 그 폭 안에 걸쳐 있어 단추를 누르려고 하면 카메라가 위로 미끄러졌고, 웹에서는 커서가 게임 틀 밖(사이트 위쪽 막대)으로
// 나가면 마지막 위치가 가장자리에 남아 카메라가 지도 끝까지 내달렸다. 창 밖 160px까지도 가장자리로 쳤다.
// 이제는:
//   - 커서가 게임 화면 안에 있을 때만(웹: 게임 틀 안에 있다는 브라우저 신호까지 확인) 가장자리 스크롤을 한다.
//   - HUD(위·아래 막대, 점수판·패널 등) 위에서는 하지 않는다. 다만 화면 맨 바깥 띠(2px, 단추가 없는 곳)는 가장자리로 친다.
//   - HUD 위에서 누른 마우스 단추를 떼기 전까지는 하지 않는다.
//   - 막혔다가 다시 지도 위로 돌아오면 edgeScrollDelay 동안 기다렸다가 다시 한다(들어오자마자 튀지 않게).
//   - 웹: 커서가 게임 틀의 가장자리를 넘어 밖으로 나갔으면(런처의 위쪽 막대 위, 창 밖) 그 방향으로 계속 스크롤한다.
//     게임 틀은 화면 끝에 붙어 있지 않을 때가 많아(런처 막대 아래) 커서를 화면 끝까지 밀면 틀을 벗어났고, 그러면 스크롤이 멈췄다.
//     창이 포커스를 잃으면(바깥을 누르면) 멈추고, 틀 안으로 돌아오면 보통 판정으로 돌아간다.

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
	inside, overHUD      bool   // 커서가 게임 화면 안인가, HUD 위인가
	exit                 [2]int // 웹: 커서가 게임 틀을 벗어난 방향(가로·세로 -1, 0, 1). 안에 있거나 모르면 0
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
	W, H := float64(in.w), float64(in.h)
	bare := math.Max(2, 2*in.sc)
	atBare := in.mx < bare || in.my < bare || in.mx >= W-bare || in.my >= H-bare
	if !in.inside && in.focused && !s.hudDown && (in.exit[0] != 0 || in.exit[1] != 0) {
		if s.t < s.hold {
			return 0, 0
		}
		return in.exit[0], in.exit[1] // 틀 밖으로 나간 방향으로 계속
	}
	if !in.focused || !in.inside || s.hudDown || in.overHUD && !atBare {
		s.hold = s.t + edgeScrollDelay
		return 0, 0
	}
	if s.t < s.hold {
		return 0, 0
	}
	e := math.Max(10, math.Min(W, H)*0.014)
	if in.mx <= e {
		dx = -1
	} else if in.mx >= W-e-1 {
		dx = 1
	}
	if in.my <= e {
		dy = -1
	} else if in.my >= H-e-1 {
		dy = 1
	}
	return dx, dy
}

// cursorInside: 커서가 게임 화면(w×h) 안에 있는가. 웹에서는 브라우저가 커서가 게임 틀을 떠났다고 알린 뒤로는 거짓이다.
func cursorInside(mx, my float64, w, h int) bool {
	return platformPointerIn() && mx >= 0 && my >= 0 && mx < float64(w) && my < float64(h)
}
