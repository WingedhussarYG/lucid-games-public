package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"
	"math"
)

func ancientMarkers56(g *Game) []fpt {
	m := g.S.Campaign
	var points []fpt
	if m != nil && m.op != nil {
		for _, p := range m.op.points {
			points = append(points, p.pos)
		}
	}
	if m == nil || m.scn == nil || m.scn.Code56 == "" {
		return points
	}
	if m.isRagnar59() {
		for _, at := range m.ragnarPoints59() {
			points = append(points, regionAt(g.Map.W, at))
		}
		return points
	}
	for i, o := range m.scn.Objs {
		if m.Obj[i].Done || m.Obj[i].Hidden {
			continue
		}
		at := ""
		switch o.Kind {
		case "escort", "reach", "extract":
			at = arg(o.Args, 1)
		case "hold56", "tribute56", "deliver56":
			at = arg(o.Args, 0)
		}
		if at != "" {
			points = append(points, m.target(g, at))
		}
	}
	return points
}
func (r *Renderer) drawAncientMarkers56(dst *ebiten.Image, g *Game) {
	for _, p := range ancientMarkers56(g) {
		var path vector.Path
		for j := 0; j <= 24; j++ {
			a := float64(j) * math.Pi / 12
			x, y := r.ToScreen(p.X+3*math.Cos(a), p.Y+3*math.Sin(a), .03)
			if j == 0 {
				path.MoveTo(float32(x), float32(y))
			} else {
				path.LineTo(float32(x), float32(y))
			}
		}
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(color.NRGBA{255, 210, 75, 210})
		vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: 2}, op)
	}
}
