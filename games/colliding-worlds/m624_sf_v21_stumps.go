package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

func v21StumpMesh(variant int) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	m.SetMat(MatBark)
	bark, cut := hexc(0x59402f), hexc(0xaa8a5a)
	r := .16 + float64(variant%3)*.025
	m.Rod(v3(0, 0, 0), v3(.015, 0, .16), r*1.1, r, 8, bark)
	m.Rod(v3(.015, 0, .16), v3(.015, 0, .17), r*.83, r*.83, 8, cut)
	m.Rod(v3(.015, 0, .17), v3(.015, 0, .175), r*.4, r*.4, 8, cut.Scale(.72))
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + float64(variant)*.6
		m.Rod(v3(0, 0, .04), v3(math.Cos(a)*r*1.9, math.Sin(a)*r*1.9, .015), .05, .015, 4, bark)
	}
	return m
}

func (r *Renderer) drawV21Stumps(dst *ebiten.Image, g *Game, zb int) {
	p := g.P[g.Human]
	for _, stump := range g.TreeStumps {
		x, y := int(stump.X), int(stump.Y)
		if !g.Map.In(x, y) {
			continue
		}
		i := g.Map.I(x, y)
		if g.Map.Occ[i] != 0 || !p.NoFog && p.Explored != nil && !p.Explored[i] {
			continue
		}
		sx, sy := r.ToScreen(stump.X, stump.Y, 0)
		if sx < float64(r.OX)-40 || sx > float64(r.OX+r.W)+40 || sy < float64(r.OY)-40 || sy > float64(r.OY+r.H)+40 {
			continue
		}
		v := stump.Var % 3
		s := r.sprite(sprKey{k: 21, id: int32(v), zb: int8(zb)}, func() *Mesh { return v21StumpMesh(v) }, false)
		dark := !p.NoFog && p.Visible != nil && !p.Visible[i]
		r.drawSprite(dst, s, stump.X, stump.Y, 0, zb, 1, RGB{1, 1, 1}, dark)
	}
}
