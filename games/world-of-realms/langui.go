package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// 언어 고르기(Languages): 메뉴 화면은 오른쪽 위 구석의 [지구본 Languages] 단추,
// 게임 중에는 위 막대 오른쪽 끝의 지구본 단추. 펼친 목록에서 고르면 바로 바뀌고 설정 파일에 저장한다.

var langOpen bool

// menuLangRect: 메뉴 화면의 Languages 단추 자리
func menuLangRect(u *UI) rect {
	w, h := 150*u.Sc, 32*u.Sc
	return rect{float64(u.W) - w - 12*u.Sc, 10 * u.Sc, w, h}
}

// langListRect: 펼친 목록 자리(단추 아래, 오른쪽 맞춤)
func langListRect(u *UI, btn rect) rect {
	w, rh := 210*u.Sc, 32*u.Sc
	return rect{btn.X + btn.W - w, btn.Y + btn.H + 4*u.Sc, w, rh*float64(len(langs)) + 8*u.Sc}
}

// langCapture: 단추·목록 위의 클릭을 아래 화면의 위젯이 먼저 가로채지 않게 잠시 빼 둔다.
// 목록이 열린 채 바깥을 누르면 목록만 닫는다.
func langCapture(u *UI, btn rect) (click, bool) {
	c := u.clk
	if !c.ok || c.button != ebiten.MouseButtonLeft {
		return c, false
	}
	if btn.In(c.x, c.y) || (langOpen && langListRect(u, btn).In(c.x, c.y)) {
		u.clk.ok = false
		return c, true
	}
	if langOpen {
		langOpen = false
		u.clk.ok = false
	}
	return c, false
}

// drawGlobe: 지구본 그림(원 + 경선·위선)
func drawGlobe(dst *ebiten.Image, cx, cy, r float64, c color.Color) {
	w := float32(math.Max(1, r*0.14))
	vector.StrokeCircle(dst, float32(cx), float32(cy), float32(r), w, c, true)
	vector.StrokeLine(dst, float32(cx-r), float32(cy), float32(cx+r), float32(cy), w, c, true)
	vector.StrokeLine(dst, float32(cx), float32(cy-r), float32(cx), float32(cy+r), w, c, true)
	// 경선 둘(타원)과 위선 둘
	for _, k := range []float64{0.5} {
		var px, py float64
		for i := 0; i <= 16; i++ {
			t := float64(i) / 16 * math.Pi * 2
			x, y := cx+math.Cos(t)*r*k, cy+math.Sin(t)*r
			if i > 0 {
				vector.StrokeLine(dst, float32(px), float32(py), float32(x), float32(y), w, c, true)
			}
			px, py = x, y
		}
	}
	for _, s := range []float64{-1, 1} {
		y := cy + s*r*0.5
		hw := r * math.Sqrt(1-0.25)
		vector.StrokeLine(dst, float32(cx-hw), float32(y), float32(cx+hw), float32(y), w, c, true)
	}
}

// drawLangButton: compact면 지구본만(게임 위 막대), 아니면 지구본 + "Languages"
func (a *App) drawLangButton(dst *ebiten.Image, btn rect, compact bool) {
	u := &a.ui
	h := u.hover(btn) || langOpen
	bg := colPanel2
	if h {
		bg = color.NRGBA{82, 64, 40, 250}
	}
	vector.FillRect(dst, float32(btn.X), float32(btn.Y), float32(btn.W), float32(btn.H), bg, false)
	bc := colGoldDim
	if h {
		bc = colGold
	}
	vector.StrokeRect(dst, float32(btn.X), float32(btn.Y), float32(btn.W), float32(btn.H), float32(1.5*u.Sc), bc, false)
	gr := btn.H * 0.3
	gx := btn.X + btn.H*0.5
	if compact {
		gx = btn.X + btn.W/2
	}
	drawGlobe(dst, gx, btn.Y+btn.H/2, gr, colGold)
	if !compact {
		_, th := u.measure("Languages", 15, true)
		u.textB(dst, "Languages", gx+gr+8*u.Sc, btn.Y+(btn.H-th)/2, 15, colText, alignLeft)
	} else if u.hover(btn) {
		u.tooltip = append(u.tooltip[:0], "Languages · "+langName(curLang))
	}
	if u.clicked(btn) {
		langOpen = !langOpen
		uiClick()
	}
}

// drawLangList: 펼친 언어 목록. 고르면 바로 바꾸고 저장한다.
func (a *App) drawLangList(dst *ebiten.Image, btn rect) {
	if !langOpen {
		return
	}
	u := &a.ui
	r := langListRect(u, btn)
	u.panel(dst, r)
	for i, l := range langs {
		row := rect{r.X + 4*u.Sc, r.Y + 4*u.Sc + float64(i)*32*u.Sc, r.W - 8*u.Sc, 30 * u.Sc}
		if u.hover(row) {
			vector.FillRect(dst, float32(row.X), float32(row.Y), float32(row.W), float32(row.H), color.NRGBA{255, 230, 160, 30}, false)
		}
		col := colText
		if l.Code == curLang {
			col = colGold
			vector.FillCircle(dst, float32(row.X+12*u.Sc), float32(row.Y+row.H/2), float32(4*u.Sc), colGold, true)
		}
		u.textB(dst, l.Name, row.X+26*u.Sc, row.Y+5*u.Sc, 15, col, alignLeft)
		if u.clicked(row) {
			a.pickLang(l.Code)
			langOpen = false
			uiClick()
		}
	}
}

func (a *App) pickLang(code string) {
	setLang(code)
	a.cfg.Lang = curLang
	a.cfg.save()
}

// hudLangRect: 게임 중 위 막대 오른쪽 끝의 지구본 단추 자리
func (h *HUD) hudLangRect(u *UI) rect {
	tr := h.topRect(u)
	s := tr.H - 8*u.Sc
	return rect{float64(u.W) - s - topRightPad(u), tr.Y + 4*u.Sc, s, s} // 오른쪽 모서리 띠는 비운다(topbar)
}
