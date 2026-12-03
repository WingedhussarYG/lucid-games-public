package main

import (
	"image/color"
	"math"
	"math/rand"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const r24uPrevW, r24uPrevH = 640, 360

var r24uPrev [2]*ebiten.Image

func (a *App) openCampaignMode() { a.scene = sCampMode }

type r24uModeCard struct {
	title, desc, note string
	open              func()
}

func (a *App) drawCampaignMode(dst *ebiten.Image) {
	u := &a.ui
	pw := math.Min(1240*u.Sc, float64(u.W)-20*u.Sc)
	ph := math.Min(700*u.Sc, float64(u.H)-20*u.Sc)
	r := rect{(float64(u.W) - pw) / 2, (float64(u.H) - ph) / 2, pw, ph}
	u.panel(dst, r)
	u.textB(dst, "캠페인", r.X+24*u.Sc, r.Y+18*u.Sc, 24, colGold, alignLeft)
	u.text(dst, "진행할 캠페인 모드를 고르세요. 두 모드의 진행 상황은 따로 저장됩니다.", r.X+24*u.Sc, r.Y+56*u.Sc, 14, colTextDim, alignLeft)
	cards := []r24uModeCard{
		{"은하 정복 (행성 개척)", "SF 진영으로 행성을 개척해 도시를 세우고, 생산·교역·연구로 성장하며 성계 지도의 행성을 차례로 정복합니다.", "SF 진영 · 성계 지도 · 행성 도시 경영 · 구역 전투", a.openGalaxy},
		{"대륙 정복 (판타지)", "판타지 진영으로 산맥과 강, 바다가 그려진 대륙 지도에서 이웃 영지를 정복하고 도시를 경영합니다.", "판타지 진영 · 대륙 지도 · 영지 도시 경영 · 육로와 바닷길", a.openContinent},
	}
	bh := 46 * u.Sc
	by := r.Y + r.H - bh - 20*u.Sc
	top := r.Y + 92*u.Sc
	gap := 24 * u.Sc
	cw := (r.W - 3*gap) / 2
	ch := by - 16*u.Sc - top
	for i, c := range cards {
		cr := rect{r.X + gap + float64(i)*(cw+gap), top, cw, ch}
		hov := u.hover(cr)
		bg := color.NRGBA{22, 18, 14, 235}
		if hov {
			bg = color.NRGBA{48, 38, 24, 245}
		}
		vector.FillRect(dst, float32(cr.X), float32(cr.Y), float32(cr.W), float32(cr.H), bg, false)
		bc, bwid := colGoldDim, 1.5*u.Sc
		if hov {
			bc, bwid = colGold, 3*u.Sc
		}
		vector.StrokeRect(dst, float32(cr.X), float32(cr.Y), float32(cr.W), float32(cr.H), float32(bwid), bc, false)

		pad := 12 * u.Sc
		iw := cr.W - 2*pad
		ih := math.Min(iw*r24uPrevH/r24uPrevW, cr.H-190*u.Sc)
		if ih > 40*u.Sc {
			iw2 := ih * r24uPrevW / r24uPrevH
			ix := cr.X + (cr.W-iw2)/2
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Scale(iw2/r24uPrevW, ih/r24uPrevH)
			op.GeoM.Translate(ix, cr.Y+pad)
			op.Filter = ebiten.FilterLinear
			dst.DrawImage(r24uPreview(i), op)
			vector.StrokeRect(dst, float32(ix), float32(cr.Y+pad), float32(iw2), float32(ih), float32(1.5*u.Sc), colGoldDim, false)
		} else {
			ih = 0
		}
		y := cr.Y + pad + ih + 14*u.Sc
		u.textB(dst, c.title, cr.X+cr.W/2, y, 22, colGold, alignCenter)
		y += 38 * u.Sc
		for _, l := range u.wrap(c.desc, cr.W-2*pad-8*u.Sc, 14) {
			u.text(dst, l, cr.X+cr.W/2, y, 14, colText, alignCenter)
			y += 21 * u.Sc
		}
		y += 4 * u.Sc
		for _, l := range u.wrap(c.note, cr.W-2*pad-8*u.Sc, 12) {
			u.text(dst, l, cr.X+cr.W/2, y, 12, colTextDim, alignCenter)
			y += 17 * u.Sc
		}
		sb := rect{cr.X + cr.W/2 - 130*u.Sc, cr.Y + cr.H - 56*u.Sc, 260 * u.Sc, 42 * u.Sc}
		pick := u.button(dst, sb, "이 모드로 진입", true)
		if !pick && u.clicked(cr) {
			uiClick()
			pick = true
		}
		if pick || u.keyPressed(ebiten.Key1+ebiten.Key(i)) {
			c.open()
			return
		}
	}
	if u.button(dst, rect{r.X + 24*u.Sc, by, 200 * u.Sc, bh}, "뒤로", true) {
		a.scene = sMenu
	}
}

func r24uPreview(i int) *ebiten.Image {
	if r24uPrev[i] == nil {
		r24uPrev[i] = ebiten.NewImage(r24uPrevW, r24uPrevH)
		if i == 0 {
			r24uGalaxyPreview(r24uPrev[i])
		} else {
			r24uPrev[i].Fill(color.NRGBA{214, 198, 160, 255})
		}
	}

	if i == 1 && !r24uPrevDone {
		if pix := r24uPreviewPixels(); pix != nil {
			r24uPrev[i].WritePixels(pix)
			r24uPrevDone = true
		}
	}
	return r24uPrev[i]
}

var r24uPrevDone bool

func r24uGalaxyPreview(im *ebiten.Image) {
	im.Fill(color.NRGBA{6, 8, 16, 255})
	r := rand.New(rand.NewSource(24))
	for k := 0; k < 26; k++ {
		cx, cy := r.Float64()*r24uPrevW, r.Float64()*r24uPrevH
		vector.FillCircle(im, float32(cx), float32(cy), float32(40+r.Float64()*70), color.NRGBA{uint8(30 + r.Intn(50)), uint8(16 + r.Intn(30)), uint8(50 + r.Intn(70)), 9}, true)
	}
	for k := 0; k < 420; k++ {
		b := uint8(110 + r.Intn(145))
		vector.FillCircle(im, float32(r.Float64()*r24uPrevW), float32(r.Float64()*r24uPrevH), float32(0.5+r.Float64()*1.1), color.NRGBA{b, b, uint8(min(255, int(b)+20)), 255}, true)
	}
	type pl struct {
		x, y, rad float64
		c, ring   color.NRGBA
	}
	pal := []color.NRGBA{{196, 150, 86, 255}, {86, 150, 200, 255}, {120, 176, 104, 255}, {206, 220, 232, 255}, {190, 96, 70, 255}, {150, 120, 190, 255}, {214, 196, 120, 255}}
	var ps []pl
	for len(ps) < 11 {
		p := pl{60 + r.Float64()*(r24uPrevW-120), 46 + r.Float64()*(r24uPrevH-92), 13 + r.Float64()*13, pal[len(ps)%len(pal)], color.NRGBA{90, 90, 90, 220}}
		ok := true
		for _, q := range ps {
			if math.Hypot(p.x-q.x, p.y-q.y) < 92 {
				ok = false
			}
		}
		if ok {
			if len(ps) < 6 {
				p.ring = rgba(playerColors[[]int{0, 0, 1, 2, 3, 1}[len(ps)]], 240)
			}
			ps = append(ps, p)
		}
	}
	for i, p := range ps {
		for j := i + 1; j < len(ps); j++ {
			if q := ps[j]; math.Hypot(p.x-q.x, p.y-q.y) < 190 {
				vector.StrokeLine(im, float32(p.x), float32(p.y), float32(q.x), float32(q.y), 1.6, color.NRGBA{80, 150, 220, 120}, true)
			}
		}
	}
	for _, p := range ps {
		vector.StrokeCircle(im, float32(p.x), float32(p.y), float32(p.rad+5), 3.5, p.ring, true)
		d := color.NRGBA{p.c.R / 3, p.c.G / 3, p.c.B / 3, 255}
		vector.FillCircle(im, float32(p.x), float32(p.y), float32(p.rad), d, true)
		vector.FillCircle(im, float32(p.x-p.rad*0.12), float32(p.y-p.rad*0.12), float32(p.rad*0.88), p.c, true)
		vector.FillCircle(im, float32(p.x-p.rad*0.35), float32(p.y-p.rad*0.35), float32(p.rad*0.3), color.NRGBA{255, 255, 255, 50}, true)
	}
}

func init() {
	add := []string{
		"[캠페인] 메인 메뉴의 '캠페인'을 누르면 은하 정복(행성 개척)과 대륙 정복(판타지) 가운데 하나를 골라 들어갑니다. 두 모드의 진행 상황은 따로 저장됩니다.",
		"[대륙 지도] 휠: 확대/축소 · 오른쪽(또는 가운데) 단추 끌기·화살표: 지도 이동 · Home 또는 '내 세력' 단추: 내 영지로 이동 · 작은 지도 클릭: 그곳으로 이동. 내 영지는 밝게 깜박이는 굵은 테두리와 빗금으로 표시됩니다.",
	}
	at := len(helpLines)
	for i, l := range helpLines {
		if strings.HasPrefix(l, "[은하 전쟁]") {
			at = i
			break
		}
	}
	out := append([]string(nil), helpLines[:at]...)
	out = append(out, add...)
	helpLines = append(out, helpLines[at:]...)
}
