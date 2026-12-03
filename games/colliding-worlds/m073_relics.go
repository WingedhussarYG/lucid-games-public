package main

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func relicStoreDesc(k BKind, d string) string {
	if k != BMonastery || strings.Contains(d, "유물을 보관") {
		return d
	}
	return fmt.Sprintf("%s 유물을 보관할 수 있습니다.", d)
}

func drawRelicIcon(dst *ebiten.Image, cx, cy, s float64) {
	vector.FillCircle(dst, float32(cx), float32(cy), float32(s*1.08), color.NRGBA{24, 18, 8, 200}, true)
	dia := func(r float64, c color.NRGBA) {
		var p vector.Path
		p.MoveTo(float32(cx), float32(cy-r))
		p.LineTo(float32(cx+r*0.72), float32(cy))
		p.LineTo(float32(cx), float32(cy+r))
		p.LineTo(float32(cx-r*0.72), float32(cy))
		p.Close()
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(c)
		vector.FillPath(dst, &p, nil, op)
	}
	dia(s*0.88, color.NRGBA{232, 188, 72, 255})
	dia(s*0.5, color.NRGBA{255, 238, 160, 255})
	vector.FillCircle(dst, float32(cx), float32(cy), float32(math.Max(1, s*0.16)), color.NRGBA{255, 255, 235, 255}, true)
	vector.StrokeCircle(dst, float32(cx), float32(cy), float32(s*1.08), float32(math.Max(1, s*0.14)), color.NRGBA{250, 214, 110, 230}, true)
}

func (r *Renderer) drawRelicCarry(dst *ebiten.Image, e *Ent) {
	h := 0.9
	if e.U != nil && e.U.SFH > 1.2 {
		h = math.Max(h, 0.3+e.U.SFH*sfH*0.95)
	}
	if e.Flies() {
		h += airAltitude(e, r.clock)
	}
	sx, sy := r.ToScreen(e.X, e.Y, h)
	s := math.Max(5, 7*r.S)
	bob := math.Sin(r.clock*3+float64(e.ID)) * 1.5 * r.S
	drawRelicIcon(dst, sx, sy-s-6*r.S+bob, s)
}

func (r *Renderer) drawRelicBadge(dst *ebiten.Image, g *Game, e *Ent, ui *UI) {
	n := len(e.Garrison)
	if n == 0 {
		return
	}
	sx, sy := r.ToScreen(e.CX(), e.CY(), 0.6+float64(e.Size)*0.7)
	bw, bh := 34*r.S, 15*r.S
	x := sx - bw/2
	if len(e.Inside) > 0 && g.Allied(e.Owner, g.Human) {
		x = sx - 11*r.S - bw - 3*r.S
	}
	y := sy - 17*r.S
	vector.FillRect(dst, float32(x), float32(y), float32(bw), float32(bh), color.NRGBA{20, 16, 10, 215}, false)
	vector.StrokeRect(dst, float32(x), float32(y), float32(bw), float32(bh), float32(math.Max(1, r.S)), color.NRGBA{200, 160, 70, 200}, false)
	drawRelicIcon(dst, x+bh/2+1*r.S, y+bh/2, bh*0.42)
	ui.textB(dst, itoa(n), x+bh+(bw-bh)/2, y-1*r.S, 10*r.S/ui.Sc, colGold, alignCenter)
}
