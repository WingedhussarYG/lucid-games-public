package main

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// 위쪽 막대 단추(속도·목표·진영 전환·외교·통계·진영·메뉴) 누르기 수정.
//
// 예전에는 단추가 그려진 사각형만 눌렸다. 기본 글자 크기에서 단추는 높이 21px 남짓이고 위·아래 3px, 단추 사이 5px 는
// 막대이지만 눌리지 않았으며, 테두리 선은 사각형 밖으로 반 픽셀 넘게 그려져 보이는 테두리를 눌러도 반응이 없었다.
// 또 외교·통계·진영·메뉴 창이 열려 있으면 위쪽 막대 단추가 마우스를 올리면 밝아지면서도 전혀 눌리지 않았다
// (같은 단추로 닫거나 다른 창으로 바꿀 수 없었다).
// 이제는:
//   - 단추마다 누르는 자리가 막대 높이 전체(맨 위 줄부터 막대 아래 끝까지)와 양옆 단추 사이 간격의 절반까지다.
//     그려진 단추와 테두리의 모든 픽셀이 그 안에 든다.
//   - 창이 열려 있어도 위쪽 막대 단추는 눌린다. 외교·통계·진영·메뉴 단추는 자기 창을 열고 닫으며 다른 창은 닫는다.
//     (게임이 끝난 화면에서는 예전처럼 눌리지 않는다.)
//   - 누르는 자리 위에서는 화면 가장자리 스크롤을 하지 않는다(위쪽 막대의 나머지 줄은 위로 스크롤하는 띠다, m722).

// topButton: 위쪽 막대 단추 하나. draw 는 그리는 사각형, hit 은 누르는 자리.
type topButton struct {
	draw, hit rect
	label     string
	act       func()
}

// topButtons: 오른쪽부터 차례로(메뉴, 진영, 통계, 외교, [진영 전환], [목표], 속도).
func (h *HUD) topButtons(u *UI) []topButton {
	g := h.g
	tr := h.topRect(u)
	bw, gap := 92*u.Sc, 6*u.Sc
	bx := float64(u.W) - bw - 8*u.Sc
	var out []topButton
	add := func(w float64, label string, act func()) {
		d := rect{bx, tr.Y + 4*u.Sc, w, tr.H - 8*u.Sc}
		out = append(out, topButton{draw: d, hit: rect{d.X - gap/2, tr.Y, d.W + gap, tr.H}, label: label, act: act})
	}
	add(bw, "메뉴 (F10)", func() { h.togglePanel(&h.menuOn) })
	bx -= bw + gap
	add(bw, "진영 (F1)", func() { h.togglePanel(&h.civInfo) })
	bx -= bw + gap
	add(bw, "통계 (F2)", func() { h.togglePanel(&h.statsOn) })
	bx -= bw + gap
	add(bw, "외교 (F6)", func() { h.togglePanel(&h.diploOn) })
	if g.S.Sandbox {
		bx -= bw*1.5 + gap
		add(bw*1.5, "진영 전환 (Tab)", func() { h.switchFaction(1) })
	}
	if len(h.objectives()) > 0 {
		bx -= bw + gap
		add(bw, "목표 (F4)", func() { h.objOn = !h.objOn })
	}
	bx -= bw + gap
	add(bw, "속도 ×"+fmt.Sprintf("%.1f", h.app.speed), func() {
		sp := []float64{1, 1.5, 1.7, 2, 3}
		for i, s := range sp {
			if math.Abs(s-h.app.speed) < 0.01 {
				h.app.speed = sp[(i+1)%len(sp)]
				break
			}
		}
	})
	return out
}

// togglePanel: 외교·통계·진영·메뉴 창 하나를 열거나 닫는다. 열 때는 다른 창(치트 창 포함)을 닫는다.
func (h *HUD) togglePanel(p *bool) {
	on := !*p
	h.civInfo, h.cheatOn, h.statsOn, h.diploOn = false, false, false, false
	if h.menuOn && p != &h.menuOn || !on {
		h.sndOn, h.guideOn = false, false
	}
	h.menuOn = false
	*p = on
}

// topButtonAt: (x,y) 가 위쪽 막대 단추의 누르는 자리인가.
func (h *HUD) topButtonAt(u *UI, x, y float64) bool {
	for _, b := range h.topButtons(u) {
		if b.hit.In(x, y) {
			return true
		}
	}
	return false
}

// drawTopButtons: 단추를 그리고 눌렸으면 할 일을 한다. 그려진 단추 왼쪽 끝(시계 자리 계산용)을 돌려준다.
func (h *HUD) drawTopButtons(dst *ebiten.Image, u *UI) float64 {
	bs := h.topButtons(u)
	left := float64(u.W)
	for _, b := range bs {
		u.drawButtonHit(dst, b.draw, b.hit, b.label)
		left = math.Min(left, b.draw.X)
	}
	h.topButtonsClick(u, bs)
	return left
}

// topButtonsClick: 왼쪽 클릭이 단추의 누르는 자리에 있으면 그 단추의 일을 하고 클릭을 쓴다.
func (h *HUD) topButtonsClick(u *UI, bs []topButton) bool {
	if !u.clk.ok || u.clk.button != ebiten.MouseButtonLeft {
		return false
	}
	for _, b := range bs {
		if b.hit.In(u.clk.x, u.clk.y) {
			u.clk.ok = false
			uiClick()
			b.act()
			return true
		}
	}
	return false
}

// topBarTakes: 창이 열려 있을 때도 위쪽 막대 단추가 이 클릭을 받는가(게임이 끝난 화면은 빼고).
func (h *HUD) topBarTakes(u *UI, c click) bool {
	return c.ok && c.button == ebiten.MouseButtonLeft && !(h.g.Over && !h.overSeen) && h.topButtonAt(u, c.x, c.y)
}

// drawButtonHit: draw 에 단추를 그린다. 마우스를 올렸는지(밝아짐)는 누르는 자리 hit 으로 본다. 클릭은 쓰지 않는다.
func (u *UI) drawButtonHit(dst *ebiten.Image, draw, hit rect, label string) {
	mx, my, clk := u.mx, u.my, u.clk
	if hit.In(mx, my) {
		u.mx, u.my = draw.X+draw.W/2, draw.Y+draw.H/2
	} else {
		u.mx, u.my = -1, -1
	}
	u.clk.ok = false
	u.buttonX(dst, draw, u.translate(label), true)
	u.mx, u.my, u.clk = mx, my, clk
}
