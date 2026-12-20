package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// 기술 아이콘 그림(벡터로 그린 상징). 같은 계열 기술은 로마 숫자로 단계를 표시한다.

type glyph int

const (
	gScroll glyph = iota
	gAge
	gThread
	gWheel
	gEye
	gAxe
	gPick
	gWheat
	gSword
	gArrow
	gHelmet
	gHorseshoe
	gVest
	gBoot
	gFlame
	gRing
	gHorse
	gBrick
	gTarget
	gFlask
	gTower
	gGear
	gCross
	gBook
	gBanner
	gCrown
	gAnchor
	gCoin
	gShield
)

var techGlyph = map[int][2]int{
	101: {int(gAge), 2}, 102: {int(gAge), 3}, 103: {int(gAge), 4},
	22: {int(gThread), 0}, 213: {int(gWheel), 1}, 249: {int(gWheel), 2}, 8: {int(gEye), 1}, 280: {int(gEye), 2},
	48:  {int(gWheel), 0},
	202: {int(gAxe), 1}, 203: {int(gAxe), 2}, 221: {int(gAxe), 3},
	55: {int(gPick), 1}, 182: {int(gPick), 2}, 278: {int(gPick), -1}, 279: {int(gPick), -2},
	14: {int(gWheat), 1}, 13: {int(gWheat), 2}, 12: {int(gWheat), 3},
	techDomestic: {int(gHorse), 1}, techPastoralism: {int(gHorse), 2}, techTranshum: {int(gHorse), 3},
	67: {int(gSword), 1}, 68: {int(gSword), 2}, 75: {int(gSword), 3},
	199: {int(gArrow), 1}, 200: {int(gArrow), 2}, 201: {int(gArrow), 3},
	74: {int(gHelmet), 1}, 76: {int(gHelmet), 2}, 77: {int(gHelmet), 3},
	81: {int(gHorseshoe), 1}, 82: {int(gHorseshoe), 2}, 80: {int(gHorseshoe), 3},
	211: {int(gVest), 1}, 212: {int(gVest), 2}, 219: {int(gVest), 3},
	215: {int(gBoot), 0}, 602: {int(gFlame), 0}, 437: {int(gRing), 0}, 436: {int(gArrow), 0},
	435: {int(gHorse), 1}, 39: {int(gHorse), 2}, techArrowheads: {int(gArrow), 0},
	93: {int(gTarget), 0}, 50: {int(gBrick), 1}, 51: {int(gBrick), 2}, 47: {int(gFlask), 0}, 140: {int(gTower), 1}, 63: {int(gTower), 2},
	322: {int(gTower), 0}, 377: {int(gGear), 0}, 54: {int(gGear), 1},
	608: {int(gArrow), 0}, 380: {int(gFlame), 2}, 194: {int(gBrick), 3}, 64: {int(gFlask), 1},
	231: {int(gCross), 1}, 252: {int(gCross), 2}, 230: {int(gBook), 0}, 316: {int(gCross), 3}, 45: {int(gBook), 1}, 439: {int(gFlame), 1},
	315: {int(gBanner), 0},
}

func glyphFor(id int, b BKind) (glyph, int) {
	if g, ok := techGlyph[id]; ok {
		return glyph(g[0]), g[1]
	}
	switch b {
	case BCastle:
		return gCrown, 0
	case BDock:
		return gAnchor, 0
	case BMarket:
		return gCoin, 0
	case BMonastery:
		return gCross, 0
	case BUniversity:
		return gBook, 0
	case BBlacksmith:
		return gShield, 0
	}
	return gScroll, 0
}

var romans = []string{"", "I", "II", "III", "IV"}

func drawGlyph(dst *ebiten.Image, g glyph, tier int, sz float64, u *UI) {
	s := float32(sz)
	c := s / 2
	ink := color.NRGBA{250, 236, 196, 255}
	dark := color.NRGBA{60, 40, 20, 255}
	metal := color.NRGBA{214, 218, 226, 255}
	gold := color.NRGBA{236, 196, 80, 255}
	wood := color.NRGBA{150, 104, 60, 255}
	poly := func(col color.Color, pts ...float32) {
		var p vector.Path
		p.MoveTo(pts[0]*s, pts[1]*s)
		for i := 2; i+1 < len(pts); i += 2 {
			p.LineTo(pts[i]*s, pts[i+1]*s)
		}
		p.Close()
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(col)
		vector.FillPath(dst, &p, nil, op)
		so := &vector.DrawPathOptions{AntiAlias: true}
		so.ColorScale.ScaleWithColor(color.NRGBA{20, 14, 8, 200})
		vector.StrokePath(dst, &p, &vector.StrokeOptions{Width: s * 0.025}, so)
	}
	line := func(col color.Color, w float32, x0, y0, x1, y1 float32) {
		vector.StrokeLine(dst, x0*s, y0*s, x1*s, y1*s, w*s, color.NRGBA{20, 14, 8, 200}, true)
		vector.StrokeLine(dst, x0*s, y0*s, x1*s, y1*s, w*s*0.6, col, true)
	}
	circ := func(col color.Color, x, y, r float32) {
		vector.FillCircle(dst, x*s, y*s, r*s, color.NRGBA{20, 14, 8, 200}, true)
		vector.FillCircle(dst, x*s, y*s, r*s*0.85, col, true)
	}
	switch g {
	case gAge:
		poly(gold, 0.22, 0.62, 0.3, 0.34, 0.4, 0.5, 0.5, 0.28, 0.6, 0.5, 0.7, 0.34, 0.78, 0.62)
		poly(gold, 0.22, 0.64, 0.78, 0.64, 0.78, 0.74, 0.22, 0.74)
		circ(color.NRGBA{200, 40, 50, 255}, 0.5, 0.52, 0.045)
	case gThread:
		poly(color.NRGBA{200, 180, 140, 255}, 0.35, 0.3, 0.65, 0.3, 0.6, 0.38, 0.6, 0.62, 0.65, 0.7, 0.35, 0.7, 0.4, 0.62, 0.4, 0.38)
		for y := float32(0.4); y < 0.62; y += 0.05 {
			line(color.NRGBA{170, 60, 50, 255}, 0.03, 0.4, y, 0.6, y+0.02)
		}
	case gWheel:
		vector.StrokeCircle(dst, c, c, s*0.25, s*0.06, wood, true)
		for i := 0; i < 4; i++ {
			a := float64(i) * math.Pi / 4
			line(wood, 0.04, 0.5+float32(math.Cos(a))*0.25, 0.5+float32(math.Sin(a))*0.25, 0.5-float32(math.Cos(a))*0.25, 0.5-float32(math.Sin(a))*0.25)
		}
		circ(metal, 0.5, 0.5, 0.06)
	case gEye:
		poly(ink, 0.2, 0.5, 0.35, 0.36, 0.65, 0.36, 0.8, 0.5, 0.65, 0.64, 0.35, 0.64)
		circ(color.NRGBA{70, 110, 170, 255}, 0.5, 0.5, 0.11)
		circ(color.NRGBA{10, 10, 10, 255}, 0.5, 0.5, 0.05)
	case gAxe:
		line(wood, 0.07, 0.3, 0.78, 0.62, 0.26)
		poly(metal, 0.55, 0.22, 0.78, 0.18, 0.82, 0.42, 0.66, 0.4)
	case gPick:
		line(wood, 0.07, 0.3, 0.78, 0.6, 0.3)
		poly(metal, 0.36, 0.22, 0.6, 0.27, 0.82, 0.48, 0.62, 0.36)
		if tier < 0 {
			circ(color.NRGBA{170, 170, 166, 255}, 0.3, 0.38, 0.09)
			tier = -tier
		} else {
			circ(gold, 0.3, 0.38, 0.08)
		}
	case gWheat:
		line(color.NRGBA{200, 170, 70, 255}, 0.04, 0.5, 0.8, 0.5, 0.3)
		for i := 0; i < 5; i++ {
			y := 0.28 + float32(i)*0.08
			poly(gold, 0.5, y, 0.4, y+0.03, 0.44, y+0.08)
			poly(gold, 0.5, y, 0.6, y+0.03, 0.56, y+0.08)
		}
	case gSword:
		poly(metal, 0.47, 0.18, 0.53, 0.18, 0.54, 0.62, 0.5, 0.68, 0.46, 0.62)
		line(gold, 0.06, 0.34, 0.64, 0.66, 0.64)
		line(wood, 0.06, 0.5, 0.66, 0.5, 0.8)
		circ(gold, 0.5, 0.82, 0.035)
	case gArrow:
		line(wood, 0.05, 0.22, 0.78, 0.74, 0.26)
		poly(metal, 0.82, 0.18, 0.7, 0.22, 0.78, 0.3)
		poly(color.NRGBA{220, 220, 220, 255}, 0.22, 0.78, 0.3, 0.66, 0.34, 0.7, 0.26, 0.82)
	case gHelmet:
		poly(metal, 0.3, 0.6, 0.32, 0.38, 0.5, 0.26, 0.68, 0.38, 0.7, 0.6, 0.6, 0.66, 0.58, 0.5, 0.42, 0.5, 0.4, 0.66)
		line(color.NRGBA{30, 30, 30, 255}, 0.04, 0.38, 0.45, 0.62, 0.45)
	case gHorseshoe:
		vector.StrokeCircle(dst, c, c*0.95, s*0.22, s*0.09, metal, true)
		vector.FillRect(dst, s*0.24, s*0.55, s*0.52, s*0.25, color.NRGBA{0, 0, 0, 0}, false)
		poly(color.NRGBA{60, 50, 40, 255}, 0.3, 0.58, 0.7, 0.58, 0.7, 0.78, 0.3, 0.78)
		line(metal, 0.08, 0.3, 0.5, 0.3, 0.75)
		line(metal, 0.08, 0.7, 0.5, 0.7, 0.75)
	case gVest:
		poly(color.NRGBA{150, 100, 60, 255}, 0.32, 0.3, 0.42, 0.26, 0.5, 0.34, 0.58, 0.26, 0.68, 0.3, 0.7, 0.74, 0.3, 0.74)
		line(dark, 0.03, 0.5, 0.36, 0.5, 0.72)
	case gBoot:
		poly(color.NRGBA{120, 80, 50, 255}, 0.38, 0.22, 0.56, 0.22, 0.56, 0.6, 0.76, 0.66, 0.76, 0.76, 0.38, 0.76)
	case gFlame:
		poly(color.NRGBA{240, 120, 30, 255}, 0.5, 0.18, 0.66, 0.44, 0.7, 0.62, 0.6, 0.78, 0.4, 0.78, 0.3, 0.62, 0.36, 0.44)
		poly(color.NRGBA{255, 220, 100, 255}, 0.5, 0.42, 0.58, 0.58, 0.55, 0.74, 0.45, 0.74, 0.42, 0.58)
	case gRing:
		vector.StrokeCircle(dst, c, c, s*0.2, s*0.08, gold, true)
		circ(color.NRGBA{200, 40, 50, 255}, 0.5, 0.3, 0.06)
	case gHorse:
		poly(color.NRGBA{140, 96, 60, 255}, 0.3, 0.78, 0.36, 0.48, 0.48, 0.3, 0.6, 0.22, 0.74, 0.32, 0.72, 0.4, 0.6, 0.38, 0.56, 0.5, 0.62, 0.78)
		line(color.NRGBA{50, 30, 20, 255}, 0.05, 0.46, 0.32, 0.36, 0.56)
	case gBrick:
		for r := 0; r < 3; r++ {
			for k := 0; k < 3; k++ {
				x := 0.24 + float32(k)*0.18 + float32(r%2)*0.09
				y := 0.32 + float32(r)*0.13
				if x+0.16 > 0.8 {
					continue
				}
				poly(color.NRGBA{180, 110, 80, 255}, x, y, x+0.16, y, x+0.16, y+0.11, x, y+0.11)
			}
		}
	case gTarget:
		circ(ink, 0.5, 0.5, 0.26)
		circ(color.NRGBA{200, 50, 50, 255}, 0.5, 0.5, 0.18)
		circ(ink, 0.5, 0.5, 0.1)
		line(wood, 0.04, 0.78, 0.22, 0.52, 0.48)
	case gFlask:
		poly(color.NRGBA{120, 200, 120, 255}, 0.44, 0.22, 0.56, 0.22, 0.56, 0.42, 0.74, 0.76, 0.26, 0.76, 0.44, 0.42)
		circ(color.NRGBA{255, 255, 255, 180}, 0.45, 0.62, 0.04)
	case gTower:
		poly(color.NRGBA{170, 166, 156, 255}, 0.36, 0.78, 0.38, 0.34, 0.62, 0.34, 0.64, 0.78)
		for i := 0; i < 3; i++ {
			x := 0.34 + float32(i)*0.12
			poly(color.NRGBA{170, 166, 156, 255}, x, 0.34, x+0.08, 0.34, x+0.08, 0.24, x, 0.24)
		}
		poly(color.NRGBA{30, 24, 18, 255}, 0.47, 0.5, 0.53, 0.5, 0.53, 0.6, 0.47, 0.6)
	case gGear:
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			line(metal, 0.1, 0.5, 0.5, 0.5+float32(math.Cos(a))*0.28, 0.5+float32(math.Sin(a))*0.28)
		}
		circ(metal, 0.5, 0.5, 0.2)
		circ(color.NRGBA{60, 60, 70, 255}, 0.5, 0.5, 0.07)
	case gCross:
		poly(gold, 0.45, 0.2, 0.55, 0.2, 0.55, 0.36, 0.7, 0.36, 0.7, 0.46, 0.55, 0.46, 0.55, 0.8, 0.45, 0.8, 0.45, 0.46, 0.3, 0.46, 0.3, 0.36, 0.45, 0.36)
	case gBook:
		poly(color.NRGBA{140, 40, 40, 255}, 0.24, 0.3, 0.5, 0.36, 0.76, 0.3, 0.76, 0.72, 0.5, 0.78, 0.24, 0.72)
		poly(ink, 0.28, 0.33, 0.48, 0.38, 0.48, 0.72, 0.28, 0.68)
		poly(ink, 0.52, 0.38, 0.72, 0.33, 0.72, 0.68, 0.52, 0.72)
	case gBanner:
		line(wood, 0.04, 0.32, 0.18, 0.32, 0.82)
		poly(color.NRGBA{190, 50, 50, 255}, 0.34, 0.22, 0.74, 0.22, 0.74, 0.58, 0.54, 0.5, 0.34, 0.58)
	case gCrown:
		poly(gold, 0.24, 0.66, 0.26, 0.34, 0.38, 0.48, 0.5, 0.28, 0.62, 0.48, 0.74, 0.34, 0.76, 0.66)
		circ(color.NRGBA{60, 120, 220, 255}, 0.5, 0.58, 0.05)
		circ(color.NRGBA{200, 40, 50, 255}, 0.34, 0.6, 0.035)
		circ(color.NRGBA{200, 40, 50, 255}, 0.66, 0.6, 0.035)
	case gAnchor:
		line(metal, 0.06, 0.5, 0.24, 0.5, 0.76)
		line(metal, 0.06, 0.36, 0.34, 0.64, 0.34)
		vector.StrokeCircle(dst, c, s*0.6, s*0.18, s*0.05, metal, true)
		vector.FillRect(dst, s*0.3, s*0.4, s*0.4, s*0.2, color.NRGBA{0, 0, 0, 0}, false)
	case gCoin:
		circ(gold, 0.42, 0.56, 0.18)
		circ(color.NRGBA{250, 220, 110, 255}, 0.58, 0.44, 0.18)
	case gShield:
		poly(metal, 0.3, 0.26, 0.7, 0.26, 0.68, 0.56, 0.5, 0.78, 0.32, 0.56)
		poly(color.NRGBA{180, 50, 50, 255}, 0.36, 0.32, 0.5, 0.32, 0.5, 0.7, 0.36, 0.54)
	default:
		poly(color.NRGBA{230, 210, 160, 255}, 0.3, 0.24, 0.7, 0.24, 0.7, 0.76, 0.3, 0.76)
		for y := float32(0.34); y < 0.7; y += 0.08 {
			line(dark, 0.02, 0.36, y, 0.64, y)
		}
	}
	if tier > 0 && tier < len(romans) && u != nil {
		u.textF(dst, romans[tier], float64(s)*0.93, float64(s)*0.66, float64(s)*0.2/u.Sc, colGold, alignRight, true)
	}
}
