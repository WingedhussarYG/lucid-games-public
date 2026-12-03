package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type r24uView struct {
	w            *ContinentWorld
	m            *r24uMap
	img, fx, min *ebiten.Image
	key, fxKey   string
	ps           *r24uPolitics
	zoom, cx, cy float64
	tz, tx, ty   float64
	drag         bool
	dx, dy       float64
	f, bw, bh    float64
	mr, mini     rect
	placed       bool
}

const r24uRatio = float64(continentWidth) / continentHeight

func (v *r24uView) setRect(mr rect, gx *Galaxy) {
	v.mr = mr
	v.f = math.Min(mr.W, mr.H*r24uRatio)
	v.bw, v.bh = mr.W/v.f, mr.H*r24uRatio/v.f
	if !v.placed {
		v.placed = true
		v.tz, v.tx, v.ty = v.cover(), .5, .5
		if h := gx.Fac[0].Home; h >= 0 && h < len(v.m.Site) {
			v.tx, v.ty = v.m.Site[h][0]/float64(v.w.Width), v.m.Site[h][1]/float64(v.w.Height)
		}
		if r24uShotHome {
			v.focus(gx, 0)
		}
		v.clampTarget()
		v.zoom, v.cx, v.cy = v.tz, v.tx, v.ty
	}
}

func (v *r24uView) cover() float64 { return math.Max(v.bw, v.bh) }

func r24uClampC(c, half float64) float64 {
	if half >= .5 {
		return .5
	}
	return math.Max(half, math.Min(1-half, c))
}

func (v *r24uView) wheelAt(mx, my, wy float64) {
	px, py := (mx-v.mr.X-v.mr.W/2)/v.f, (my-v.mr.Y-v.mr.H/2)/(v.f/r24uRatio)
	ax, ay := v.tx+px/v.tz, v.ty+py/v.tz
	v.tz = math.Max(1, math.Min(6, v.tz*math.Pow(1.22, wy)))
	v.tx, v.ty = ax-px/v.tz, ay-py/v.tz
	v.clampTarget()
}

func (v *r24uView) panBy(dx, dy float64) {
	v.tx -= dx / (v.f * v.zoom)
	v.ty -= dy / (v.f / r24uRatio * v.zoom)
	v.clampTarget()
	v.cx, v.cy = v.tx, v.ty
}

func (v *r24uView) miniClick(mx, my float64) {
	v.tx, v.ty = (mx-v.mini.X)/v.mini.W, (my-v.mini.Y)/v.mini.H
	if v.tz < v.cover()*1.3 {
		v.tz = v.cover() * 1.8
	}
	v.clampTarget()
}

const r24uCellKm = 8

var r24uShotHome bool

func (a *App) r24uViewFor() *r24uView {
	gu, gx := &a.gxu, a.gx
	v := gu.cv
	if v == nil || v.w != gx.Continent {
		if v != nil {
			v.free()
		}
		v = &r24uView{w: gx.Continent, zoom: 1, cx: .5, cy: .5, tz: 1, tx: .5, ty: .5, f: 1, bw: 1, bh: 1}
		v.m = r24uBuildMap(gx.Continent, gx.Seed)
		gu.cv = v
	}

	ps := r24uPoliticsOf(gx)
	var key strings.Builder
	for _, o := range ps.Owner {
		fmt.Fprintf(&key, "%d,", o)
	}
	for _, r := range ps.Rel {
		fmt.Fprintf(&key, "%d;", r)
	}
	if v.img == nil || v.key != key.String() {
		v.ps = ps
		if v.img == nil {
			v.img = ebiten.NewImage(v.m.W, v.m.H)
			v.fx = ebiten.NewImage(v.m.W, v.m.H)
			v.min = ebiten.NewImage(v.w.Width, v.w.Height)
		}
		v.img.WritePixels(v.m.Compose(ps))
		v.min.WritePixels(r24uMini(v.w, ps))
		v.key, v.fxKey = key.String(), ""
	}
	if fk := fmt.Sprint(v.key, gx.SelP); v.fxKey != fk {
		v.fx.WritePixels(v.m.Fx(v.ps, gx.SelP))
		v.fxKey = fk
	}
	return v
}

func (v *r24uView) free() {
	for _, im := range []*ebiten.Image{v.img, v.fx, v.min} {
		if im != nil {
			im.Deallocate()
		}
	}
	v.img, v.fx, v.min = nil, nil, nil
}

func r24uCol(c RGB) [3]float64 { return [3]float64{c.R * 255, c.G * 255, c.B * 255} }

func r24uPoliticsOf(gx *Galaxy) *r24uPolitics {
	w := gx.Continent
	ps := &r24uPolitics{Me: 0}
	for _, r := range w.Regions {
		ps.Owner = append(ps.Owner, r.Owner)
		ps.Capital = append(ps.Capital, r.Capital)
		ps.Value = append(ps.Value, r.Value)
	}
	for i, f := range gx.Fac {
		ps.Col = append(ps.Col, r24uCol(playerColors[f.Color%len(playerColors)]))
		ps.Rel = append(ps.Rel, gx.colonyRelation(0, i))
	}
	return ps
}

func (v *r24uView) focus(gx *Galaxy, f int) {
	x0, y0, x1, y1 := 1.0, 1.0, 0.0, 0.0
	for i, r := range v.w.Regions {
		if r.Owner != f {
			continue
		}
		rad := math.Sqrt(float64(v.m.Area[i])) * .75
		sx, sy := v.m.Site[i][0], v.m.Site[i][1]
		x0, x1 = math.Min(x0, (sx-rad)/float64(v.w.Width)), math.Max(x1, (sx+rad)/float64(v.w.Width))
		y0, y1 = math.Min(y0, (sy-rad)/float64(v.w.Height)), math.Max(y1, (sy+rad)/float64(v.w.Height))
	}
	if x1 <= x0 {
		v.tz, v.tx, v.ty = v.cover(), .5, .5
		return
	}
	v.tx, v.ty = (x0+x1)/2, (y0+y1)/2
	v.tz = math.Max(v.cover()*1.5, math.Min(4, math.Min(v.bw/(x1-x0), v.bh/(y1-y0))*.6))
	v.clampTarget()
}

func (v *r24uView) clampTarget() {
	v.tz = math.Max(1, math.Min(6, v.tz))
	v.tx, v.ty = r24uClampC(v.tx, v.bw/(2*v.tz)), r24uClampC(v.ty, v.bh/(2*v.tz))
}

func (v *r24uView) update(a *App, mr rect) {
	u := &a.ui
	v.setRect(mr, a.gx)
	if mr.In(u.mx, u.my) {
		if _, wy := ebiten.Wheel(); wy != 0 {
			v.wheelAt(u.mx, u.my, wy)
		}
	}
	down := ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonMiddle)
	if down && !v.drag && mr.In(u.mx, u.my) {
		v.drag, v.dx, v.dy = true, u.mx, u.my
	}
	if !down {
		v.drag = false
	}
	if v.drag {
		v.panBy(u.mx-v.dx, u.my-v.dy)
		v.dx, v.dy = u.mx, u.my
	}
	st := .012 / v.tz
	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		v.tx -= st
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		v.tx += st
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
		v.ty -= st * 1.6
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
		v.ty += st * 1.6
	}
	if u.keyPressed(ebiten.KeyHome) {
		v.focus(a.gx, 0)
	}
	a.r24uShotStep(v)
	v.clampTarget()
	v.zoom += (v.tz - v.zoom) * .22
	v.cx += (v.tx - v.cx) * .22
	v.cy += (v.ty - v.cy) * .22
	if math.Abs(v.tz-v.zoom) < .002 {
		v.zoom = v.tz
	}
	v.cx, v.cy = r24uClampC(v.cx, v.bw/(2*v.zoom)), r24uClampC(v.cy, v.bh/(2*v.zoom))
}

var (
	r24uDashShader *ebiten.Shader
	r24uDashTried  bool
)

const r24uDashSrc = `//kage:unit pixels
package main

var Time float
var Pulse float

func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
	c := imageSrc0At(srcPos)
	core := step(0.6, c.a)
	on := step(0.5, fract((srcPos.x+srcPos.y)/18.0-Time))
	lit := c * mix(Pulse, 1.0, core)
	dark := vec4(c.rgb*0.22, c.a)
	return mix(lit, dark, core*(1.0-on))
}
`

func (u *UI) r24uInk(dst *ebiten.Image, s string, x, y, size float64, c color.NRGBA, bold bool) {
	s = u.translate(s)
	f := u.face(size, bold)
	for _, d := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}, {0, 0}} {
		op := &text.DrawOptions{}
		op.PrimaryAlign = text.AlignCenter
		op.GeoM.Translate(x+d[0]*1.2*u.Sc, y+d[1]*1.2*u.Sc)
		if d[0] != 0 {
			op.ColorScale.ScaleWithColor(color.NRGBA{244, 234, 204, 150})
		} else {
			op.ColorScale.ScaleWithColor(c)
		}
		text.Draw(dst, s, f, op)
	}
}

func r24uRelName(v int) string {
	switch v {
	case -1:
		return "전쟁 중"
	case 1:
		return "교역 협정"
	case 2:
		return "동맹"
	}
	return "평화"
}

func (a *App) drawContinent(dst *ebiten.Image) {
	gx, u := a.gx, &a.ui
	w := gx.Continent
	dst.Fill(color.NRGBA{18, 27, 30, 255})
	n, _ := gx.count(0)
	u.textB(dst, fmt.Sprintf("대륙 정복 — %d개월", gx.Turn), 18*u.Sc, 14*u.Sc, 22, colGold, alignLeft)
	u.text(dst, fmt.Sprintf("%s · 영지 %d / %d", gxFacName(gx, 0), n, len(w.Regions)), 300*u.Sc, 20*u.Sc, 15, colText, alignLeft)
	if u.button(dst, rect{float64(u.W) - 170*u.Sc, 10 * u.Sc, 156 * u.Sc, 38 * u.Sc}, "메인 메뉴", true) {
		if a.colonySave() {
			a.toMenu()
		}
		return
	}
	mr := a.continentMapRect()
	v := a.r24uViewFor()
	v.update(a, mr)
	clock := float64(time.Now().UnixMilli()%600000) / 1000
	pulse := .5 + .5*math.Sin(clock*4.2)
	u.textB(dst, r24vTitle(w), mr.X, mr.Y-32*u.Sc, 17, colGold, alignLeft)
	u.text(dst, fmt.Sprintf("시드 %d", gx.Seed), mr.X+mr.W, mr.Y-27*u.Sc, 12, colTextDim, alignRight)

	clip := dst.SubImage(image.Rect(int(mr.X), int(mr.Y), int(mr.X+mr.W), int(mr.Y+mr.H))).(*ebiten.Image)
	mapW := v.f * v.zoom
	mapH := mapW / r24uRatio
	sc := mapW / float64(v.m.W)
	ox, oy := mr.X+mr.W/2-v.cx*mapW, mr.Y+mr.H/2-v.cy*mapH
	clip.Fill(color.NRGBA{84, 112, 124, 255})
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(sc, sc)
	op.GeoM.Translate(ox, oy)
	op.Filter = ebiten.FilterLinear
	clip.DrawImage(v.img, op)
	if !r24uDashTried {
		r24uDashTried = true
		r24uDashShader, _ = ebiten.NewShader([]byte(r24uDashSrc))
	}
	if r24uDashShader != nil {
		sop := &ebiten.DrawRectShaderOptions{}
		sop.GeoM = op.GeoM
		sop.Images[0] = v.fx
		sop.Uniforms = map[string]any{"Time": float32(math.Mod(clock*1.1, 1)), "Pulse": float32(.45 + .55*pulse)}
		clip.DrawRectShader(v.m.W, v.m.H, r24uDashShader, sop)
	} else {
		op.ColorScale.ScaleAlpha(float32(.45 + .55*pulse))
		clip.DrawImage(v.fx, op)
	}
	pos := func(cx, cy float64) (float64, float64) {
		return ox + cx/float64(w.Width)*mapW, oy + cy/float64(w.Height)*mapH
	}
	a.r24cContinentOverlay(clip, pos, mr.W*v.zoom/float64(w.Width))

	lw := 250 * u.Sc
	rows := len(gx.Fac) + 1
	legend := rect{mr.X + 8*u.Sc, mr.Y + 8*u.Sc, lw, float64(rows)*19*u.Sc + 40*u.Sc}
	mw := 200 * u.Sc
	mini := rect{mr.X + mr.W - mw - 8*u.Sc, mr.Y + mr.H - mw*float64(w.Height)/float64(w.Width) - 8*u.Sc, mw, mw * float64(w.Height) / float64(w.Width)}
	v.mini = mini
	bw := 132 * u.Sc
	btnHome := rect{mr.X + mr.W - bw - 8*u.Sc, mr.Y + 8*u.Sc, bw, 32 * u.Sc}
	btnAll := rect{btnHome.X - 104*u.Sc, btnHome.Y, 98 * u.Sc, 32 * u.Sc}
	btnIn := rect{btnAll.X - 40*u.Sc, btnHome.Y, 34 * u.Sc, 32 * u.Sc}
	btnOut := rect{btnIn.X - 40*u.Sc, btnHome.Y, 34 * u.Sc, 32 * u.Sc}
	overUI := legend.In(u.mx, u.my) || mini.In(u.mx, u.my) || u.my < btnHome.Y+btnHome.H+4*u.Sc && u.mx > btnOut.X-4*u.Sc
	hover := -1
	if mr.In(u.mx, u.my) && !overUI {
		hx, hy := (u.mx-ox)/sc, (u.my-oy)/sc
		if r := v.m.reg(hx, hy); r >= 0 {
			hover = int(r)
		}
	}

	if v.zoom < 2.4*v.cover() {
		for _, l := range v.m.labels {
			x, y := pos(l.x, l.y)
			if !mr.In(x, y) {
				continue
			}
			c := color.NRGBA{40, 78, 108, 235}
			if l.kind == 1 {
				c = color.NRGBA{98, 58, 30, 235}
			} else if l.kind == 2 {
				c = color.NRGBA{70, 52, 34, 215}
			}
			u.r24uInk(clip, l.name, x, y-9*u.Sc, 13+2*v.zoom, c, true)
		}
	}

	cellPx := mapW / float64(w.Width)
	for i, r := range w.Regions {
		x, y := pos(v.m.Site[i][0], v.m.Site[i][1])
		if x < mr.X-40 || y < mr.Y-20 || x > mr.X+mr.W+40 || y > mr.Y+mr.H+20 {
			continue
		}
		size := math.Sqrt(float64(v.m.Area[i])) * cellPx
		if size < 92*u.Sc && !r.Capital && i != gx.SelP && i != hover {
			continue
		}
		c := color.NRGBA{52, 34, 20, 255}
		if r.Owner == 0 {
			c = color.NRGBA{16, 30, 96, 255}
		}
		u.r24uInk(clip, r.Name, x, y+(9*sc+3*u.Sc), ternF(r.Capital, 12, 11), c, r.Capital || r.Owner == 0)
		if i == hover && i != gx.SelP {
			vector.StrokeCircle(clip, float32(x), float32(y), float32(11*u.Sc), float32(1.5*u.Sc), color.NRGBA{255, 250, 220, 220}, true)
		}
	}

	for fi, f := range gx.Fac {
		if !f.Alive || f.Home < 0 || f.Home >= len(w.Regions) || w.Regions[f.Home].Owner != fi {
			continue
		}
		x, y := pos(v.m.Site[f.Home][0], v.m.Site[f.Home][1])
		fc := rgba(playerColors[f.Color%len(playerColors)], 255)
		if fi != 0 {
			u.textB(clip, "★", x-13*sc-6*u.Sc, y-16*sc-10*u.Sc, 13, fc, alignCenter)
			continue
		}
		r24uBanner(clip, x, y-8*sc, u.Sc, fc, clock)
		vector.StrokeCircle(clip, float32(x), float32(y), float32((20+7*pulse)*u.Sc), float32(2.5*u.Sc), color.NRGBA{255, 255, 255, uint8(120 + 120*pulse)}, true)
		u.textB(clip, "★", x, y-66*u.Sc, 24, color.NRGBA{255, 222, 90, 255}, alignCenter)
		u.r24uInk(clip, "내 수도", x, y-88*u.Sc, 13, color.NRGBA{16, 30, 96, 255}, true)
	}

	r24uScaleBar(dst, u, mr, cellPx)

	vector.FillRect(dst, float32(legend.X), float32(legend.Y), float32(legend.W), float32(legend.H), color.NRGBA{24, 18, 12, 214}, false)
	vector.StrokeRect(dst, float32(legend.X), float32(legend.Y), float32(legend.W), float32(legend.H), float32(1.5*u.Sc), colGoldDim, false)
	lx, ly := legend.X+10*u.Sc, legend.Y+8*u.Sc
	myc := rgba(playerColors[gx.Fac[0].Color%len(playerColors)], 255)
	vector.FillRect(dst, float32(lx), float32(ly), float32(22*u.Sc), float32(22*u.Sc), myc, false)
	vector.StrokeRect(dst, float32(lx-1), float32(ly-1), float32(22*u.Sc+2), float32(22*u.Sc+2), float32(2.5*u.Sc), color.NRGBA{255, 255, 255, uint8(110 + 145*pulse)}, false)
	u.textRaw(dst, u.clip(fmt.Sprintf("내 세력: %s", gxFacName(gx, 0)), legend.W-48*u.Sc, 15, true), lx+30*u.Sc, ly, 15, colGold, alignLeft, true)
	ly += 30 * u.Sc
	for fi := 1; fi < len(gx.Fac); fi++ {
		f := gx.Fac[fi]
		vector.FillRect(dst, float32(lx+3*u.Sc), float32(ly+3*u.Sc), float32(13*u.Sc), float32(13*u.Sc), rgba(playerColors[f.Color%len(playerColors)], 255), false)
		rel, rc := r24uRelName(gx.colonyRelation(0, fi)), colTextDim
		switch gx.colonyRelation(0, fi) {
		case -1:
			rc = colRed
		case 2:
			rc = colGreen
		}
		if !f.Alive {
			rel, rc = "멸망", colTextDim
		}
		u.textRaw(dst, u.clip(gxFacName(gx, fi), legend.W-112*u.Sc, 12, false), lx+24*u.Sc, ly+1*u.Sc, 12, ternC(f.Alive, colText, colTextDim), alignLeft, false)
		u.text(dst, rel, legend.X+legend.W-10*u.Sc, ly+1*u.Sc, 12, rc, alignRight)
		ly += 19 * u.Sc
	}
	vector.FillRect(dst, float32(lx+3*u.Sc), float32(ly+3*u.Sc), float32(13*u.Sc), float32(13*u.Sc), color.NRGBA{214, 200, 160, 255}, false)
	u.text(dst, "주인 없는 영지", lx+24*u.Sc, ly+1*u.Sc, 12, colTextDim, alignLeft)

	if u.button(dst, btnHome, "내 세력 (Home)", true) {
		v.focus(gx, 0)
	}
	if u.button(dst, btnAll, "전체 지도", v.tz > 1.01) {
		v.tz, v.tx, v.ty = 1, .5, .5
	}
	if u.button(dst, btnIn, "+", v.tz < 5.99) {
		v.tz = math.Min(6, v.tz*1.4)
	}
	if u.button(dst, btnOut, "−", v.tz > 1.01) {
		v.tz = math.Max(1, v.tz/1.4)
	}

	mop := &ebiten.DrawImageOptions{}
	mop.GeoM.Scale(mini.W/float64(w.Width), mini.H/float64(w.Height))
	mop.GeoM.Translate(mini.X, mini.Y)
	mop.Filter = ebiten.FilterLinear
	dst.DrawImage(v.min, mop)
	vector.StrokeRect(dst, float32(mini.X), float32(mini.Y), float32(mini.W), float32(mini.H), float32(2*u.Sc), colGold, false)
	if hw, hh := math.Min(.5, v.bw/(2*v.zoom)), math.Min(.5, v.bh/(2*v.zoom)); hw < .499 || hh < .499 {
		vector.StrokeRect(dst, float32(mini.X+(v.cx-hw)*mini.W), float32(mini.Y+(v.cy-hh)*mini.H), float32(2*hw*mini.W), float32(2*hh*mini.H), float32(1.5*u.Sc), color.NRGBA{255, 255, 255, 255}, false)
	}
	if h := gx.Fac[0].Home; h >= 0 && h < len(w.Regions) {
		hx, hy := mini.X+v.m.Site[h][0]/float64(w.Width)*mini.W, mini.Y+v.m.Site[h][1]/float64(w.Height)*mini.H
		vector.StrokeCircle(dst, float32(hx), float32(hy), float32((5+5*pulse)*u.Sc), float32(1.6*u.Sc), color.NRGBA{255, 255, 255, uint8(255 - 150*pulse)}, true)
		vector.FillCircle(dst, float32(hx), float32(hy), float32(2.6*u.Sc), color.NRGBA{255, 236, 120, 255}, true)
	}
	if u.clicked(mini) {
		v.miniClick(u.mx, u.my)
	}

	if hover >= 0 {
		r := w.Regions[hover]
		who := "주인 없는 영지"
		switch {
		case r.Owner == 0:
			who = "내 영지"
		case r.Owner > 0:
			who = fmt.Sprintf("%s (%s)", gxFacName(gx, r.Owner), r24uRelName(gx.colonyRelation(0, r.Owner)))
		}
		u.textB(dst, fmt.Sprintf("%s · %s", r.Name, who), mr.X, mr.Y+mr.H+10*u.Sc, 14, colText, alignLeft)
	} else {
		u.text(dst, "영지를 선택해 도시를 관리하거나 이웃 영지를 공격하세요. 휠: 확대 · 오른쪽 단추 끌기: 이동 · Home: 내 세력", mr.X, mr.Y+mr.H+10*u.Sc, 13, colTextDim, alignLeft)
	}
	if !overUI && u.clicked(mr) && hover >= 0 {
		gx.SelP, gx.SelR = hover, 0
		a.colu.RegionPage = 0
	}
	if gx.Over {
		msg := "모든 영지를 잃었습니다."
		if gx.Won {
			msg = "대륙 통일! 계속 개발하거나 남은 영지를 정복할 수 있습니다."
		}
		u.textB(dst, msg, mr.X, mr.Y+mr.H+36*u.Sc, 14, colGold, alignLeft)
	}
	a.drawColonyGalaxyPanel(dst)
	if gx.saveBlocked {
		r := rect{mr.X, mr.Y - 4*u.Sc, mr.W, 40 * u.Sc}
		if u.button(dst, r, "저장 재시도", true) {
			a.colonySave()
		}
	}
}

func r24uBanner(dst *ebiten.Image, x, y, sc float64, c color.NRGBA, clock float64) {
	top := y - 46*sc
	vector.StrokeLine(dst, float32(x), float32(y), float32(x), float32(top), float32(3.4*sc), color.NRGBA{30, 20, 12, 255}, true)
	vector.StrokeLine(dst, float32(x), float32(y), float32(x), float32(top), float32(1.6*sc), color.NRGBA{236, 214, 150, 255}, true)
	var p, o vector.Path
	const n = 10
	wave := func(t float64) float64 { return math.Sin(clock*5-t*5) * 3.2 * sc * t }
	for i := 0; i <= n; i++ {
		t := float64(i) / n
		px, py := x+t*34*sc, top+wave(t)
		if i == 0 {
			p.MoveTo(float32(px), float32(py))
			o.MoveTo(float32(px), float32(py))
		} else {
			p.LineTo(float32(px), float32(py))
			o.LineTo(float32(px), float32(py))
		}
	}
	for i := n; i >= 0; i-- {
		t := float64(i) / n
		p.LineTo(float32(x+t*34*sc), float32(top+20*sc+wave(t)))
		o.LineTo(float32(x+t*34*sc), float32(top+20*sc+wave(t)))
	}
	p.Close()
	o.Close()
	vector.FillPath(dst, &p, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleOf(c)})
	vector.StrokePath(dst, &o, &vector.StrokeOptions{Width: float32(2 * sc)}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleOf(color.NRGBA{255, 255, 255, 255})})
}

func r24uScaleBar(dst *ebiten.Image, u *UI, mr rect, cellPx float64) {
	km := 50
	for _, k := range []int{50, 100, 200, 400, 800} {
		km = k
		if float64(k)/r24uCellKm*cellPx >= 110*u.Sc {
			break
		}
	}
	l := float64(km) / r24uCellKm * cellPx
	x, y := mr.X+14*u.Sc, mr.Y+mr.H-22*u.Sc
	vector.FillRect(dst, float32(x-8*u.Sc), float32(y-22*u.Sc), float32(l+62*u.Sc), float32(38*u.Sc), color.NRGBA{236, 222, 186, 190}, false)
	for i := 0; i < 4; i++ {
		c := color.NRGBA{48, 34, 22, 255}
		if i%2 == 1 {
			c = color.NRGBA{244, 236, 210, 255}
		}
		vector.FillRect(dst, float32(x+l*float64(i)/4), float32(y), float32(l/4), float32(6*u.Sc), c, false)
	}
	vector.StrokeRect(dst, float32(x), float32(y), float32(l), float32(6*u.Sc), 1, color.NRGBA{48, 34, 22, 255}, false)
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y-19*u.Sc)
	op.ColorScale.ScaleWithColor(color.NRGBA{48, 34, 22, 255})
	text.Draw(dst, fmt.Sprintf("0          %d km", km), u.face(11, true), op)
}

var (
	r24uPrevOnce sync.Once
	r24uPrevMu   sync.Mutex
	r24uPrevPix  []byte
)

func r24uPreviewPixels() []byte {
	r24uPrevOnce.Do(func() {
		go func() {
			pix := r24uRenderPreview()
			r24uPrevMu.Lock()
			r24uPrevPix = pix
			r24uPrevMu.Unlock()
		}()
	})
	r24uPrevMu.Lock()
	defer r24uPrevMu.Unlock()
	return r24uPrevPix
}

func r24uRenderPreview() []byte {
	w := generateContinent(2400, 5, 36)
	ps := &r24uPolitics{Me: 0, Owner: make([]int, len(w.Regions)), Capital: make([]bool, len(w.Regions)), Value: make([]int, len(w.Regions))}
	for i := range ps.Owner {
		ps.Owner[i] = -1
		ps.Value[i] = w.Regions[i].Value
	}
	for f := 0; f < 5; f++ {
		ps.Col = append(ps.Col, r24uCol(playerColors[f]))
		ps.Rel = append(ps.Rel, 0)
		h := (f*7 + 3) % len(w.Regions)
		if ps.Owner[h] >= 0 {
			continue
		}
		ps.Owner[h], ps.Capital[h] = f, true
		for k, j := range w.Regions[h].Adj {
			if k < 2 && ps.Owner[j] < 0 {
				ps.Owner[j] = f
			}
		}
	}
	m := r24uBuildMap(w, 2400)
	src := m.Compose(ps)

	out := make([]byte, r24uPrevW*r24uPrevH*4)
	sh := m.W * r24uPrevH / r24uPrevW
	y0 := (m.H - sh) / 2
	for j := 0; j < r24uPrevH; j++ {
		for i := 0; i < r24uPrevW; i++ {
			var acc [3]int
			for k := 0; k < 4; k++ {
				x := min(m.W-1, i*m.W/r24uPrevW+k%2)
				y := min(m.H-1, y0+j*sh/r24uPrevH+k/2)
				p := (y*m.W + x) * 4
				acc[0] += int(src[p])
				acc[1] += int(src[p+1])
				acc[2] += int(src[p+2])
			}
			q := (j*r24uPrevW + i) * 4
			out[q], out[q+1], out[q+2], out[q+3] = uint8(acc[0]/4), uint8(acc[1]/4), uint8(acc[2]/4), 255
		}
	}
	return out
}
