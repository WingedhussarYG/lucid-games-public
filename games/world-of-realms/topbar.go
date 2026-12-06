package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// 위 막대 오른쪽 단추(속도·외교·통계·문명·메뉴) 누르기 수정.
//
// 예전에는
//   - 단추를 누르는 곳이 그린 칸과 똑같았다. 테두리 선(1.5배율)은 칸 가장자리에 반씩 걸쳐 그려지므로 테두리 바깥쪽 반은
//     보이는데 눌리지 않았고, 단추 위아래(막대 안 4배율씩)와 단추 사이 틈(6배율)은 아무 단추도 아니어서 빗나가기 쉬웠다.
//   - 창(문명 정보·통계·외교·메뉴)이 열려 있으면 위 막대가 클릭을 아예 받지 못했다. 단추는 밝아지는데(마우스를 따라감)
//     눌러도 열린 창을 닫거나 다른 창으로 바꾸지 못했다.
//   - 단추를 누르려다 막대 맨 위 띠(2배율)에 닿거나 틀 밖(런처 막대)으로 지나치면 화면이 위로 미끄러졌다.
// 이제는
//   - 누르는 곳(topBtnHit)이 막대 높이 전체, 옆으로는 틈의 절반까지다. 보이는 픽셀은 모두 그 단추로 눌린다.
//   - 창이 열려 있어도(결과 화면만 빼고) 위 막대 단추는 눌린다. 같은 단추는 그 창을 닫고, 다른 단추는 창을 바꾼다.
//   - 단추 줄 위(틀을 벗어났으면 벗어나기 직전 자리가 단추 줄)에서는 가장자리 스크롤을 하지 않는다(overTopButtons).

// topBtn: 위 막대 단추 하나(그린 칸).
type topBtn struct {
	key, label string
	r          rect
}

// topBtnRow: 단추를 오른쪽에서 왼쪽으로 놓는다(첫 단추는 x 에서 끝나고, 다음 단추마다 6배율 틈).
type topBtnRow struct {
	h      *HUD
	u      *UI
	right  float64
	out    []topBtn
	placed bool
}

func (b *topBtnRow) add(key, label string, w float64) {
	tr := b.h.topRect(b.u)
	if b.placed {
		b.right -= 6 * b.u.Sc
	}
	b.placed = true
	b.right -= w
	b.out = append(b.out, topBtn{key, label, rect{b.right, tr.Y + 4*b.u.Sc, w, tr.H - 8*b.u.Sc}})
}

// topBtnGap: 단추 사이 틈의 절반(누르는 곳을 옆으로 넓히는 만큼).
func topBtnGap(u *UI) float64 { return 3 * u.Sc }

// topBtnHit: 단추의 누르는 곳. 위아래로는 막대 전체, 옆으로는 틈의 절반까지(이웃 단추와 겹치지 않는다).
func (h *HUD) topBtnHit(u *UI, r rect) rect {
	tr := h.topRect(u)
	g := topBtnGap(u)
	return rect{r.X - g, tr.Y, r.W + 2*g, tr.H}
}

// topSnap: (x,y)가 누르는 곳 hit 안이면 그린 칸 r 안의 가장 가까운 점으로 옮긴다(단추 그리기·판정은 r 로 한다).
func topSnap(hit, r rect, x, y float64) (float64, float64, bool) {
	if !hit.In(x, y) {
		return x, y, false
	}
	e := 1e-6
	return math.Max(r.X, math.Min(r.X+r.W-e, x)), math.Max(r.Y, math.Min(r.Y+r.H-e, y)), true
}

// topButton: 위 막대 단추를 그리고 눌렸는지 돌려준다. 누르는 곳은 topBtnHit(밝아지는 것도 같다).
func (h *HUD) topButton(dst *ebiten.Image, u *UI, r rect, label string) bool {
	hit := h.topBtnHit(u, r)
	mx, my := u.mx, u.my
	u.mx, u.my, _ = topSnap(hit, r, mx, my)
	if u.clk.ok && u.clk.button == ebiten.MouseButtonLeft {
		u.clk.x, u.clk.y, _ = topSnap(hit, r, u.clk.x, u.clk.y)
	}
	ok := u.button(dst, r, label, true)
	u.mx, u.my = mx, my
	return ok
}

// topBarTakes: 창이 열려 있을 때 이 클릭을 위 막대 단추에 먼저 줄 것인가(결과 화면에서는 주지 않는다).
func topBarTakes(modal, overScreen bool, c click, top rect) bool {
	return modal && !overScreen && c.ok && c.button == ebiten.MouseButtonLeft && top.In(c.x, c.y)
}

// overTopButtons: 커서가 위 막대의 단추 줄(맨 왼쪽 단추부터 오른쪽 끝까지, 막대 높이) 위에 있는가.
func (h *HUD) overTopButtons(u *UI, x, y float64) bool {
	l := h.topBtnLayout(u)
	x0 := l[len(l)-1].r.X - topBtnGap(u)
	return y >= 0 && y < h.topRect(u).H && x >= x0-8*u.Sc && x < float64(u.W)-edgeBand(u.W, u.H)
}

// topRightPad: 위 막대 맨 오른쪽 단추(언어·메뉴)와 화면 오른쪽 끝 사이. 오른쪽 가장자리 띠(위쪽 모서리 스크롤)는 단추가 눌리는 자리와 겹치지 않는다.
func topRightPad(u *UI) float64 {
	return math.Max(8*u.Sc, edgeBand(u.W, u.H)+topBtnGap(u)+1)
}

// topBtnLayout: 위 막대 오른쪽 단추 자리(오른쪽부터: 메뉴·문명·통계·외교·목표·속도). 맨 끝은 언어 고르기 지구본 자리다.
func (h *HUD) topBtnLayout(u *UI) []topBtn {
	bw := 92 * u.Sc
	b := topBtnRow{h: h, u: u, right: h.hudLangRect(u).X - 6*u.Sc}
	b.add("menu", "메뉴 (F10)", bw)
	b.add("civ", "문명 (F1)", bw)
	b.add("stats", "통계 (F2)", bw)
	b.add("diplo", "외교 (F6)", bw)
	if len(h.objectives()) > 0 {
		b.add("obj", "목표 (F4)", bw)
	}
	b.add("speed", "", bw)
	return b.out
}

// topWindow: 위 막대 단추로 창 하나를 열거나 닫는다. 열 때는 다른 창(문명 정보·통계·외교·메뉴)을 닫는다.
func (h *HUD) topWindow(on *bool) {
	open := !*on
	h.civInfo, h.statsOn, h.diploOn, h.menuOn = false, false, false, false
	h.sndOn, h.guideOn = false, false
	*on = open
}
