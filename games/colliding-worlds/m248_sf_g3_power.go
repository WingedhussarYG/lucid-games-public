package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const powerR = 6.5

func sfPowerFac(p *Player) bool { return p != nil && p.Civ.SF != nil && p.Civ.SF.Key == "irkein" }

func powerNeedK(k BKind) bool {
	switch k {
	case BTownCenter, BHouse, BMining, BMill, BLumber, BDock, BFishTrap:
		return false
	}
	return !isFieldK(k) && wallFam(k) == 0
}

func (g *Game) pylons(owner int) []*Ent {
	x := &g.sfx
	if !x.pylOK || x.pylT != g.Time || x.pylN != g.nextID {
		x.pylOK, x.pylT, x.pylN = true, g.Time, g.nextID
		if x.pyl == nil {
			x.pyl = map[int][]*Ent{}
		}
		for k := range x.pyl {
			x.pyl[k] = x.pyl[k][:0]
		}
		for _, e := range g.Kuli {
			if e.T == EBuilding && e.BK == BHouse && e.Built && !e.Dead && e.Owner >= 0 && e.Owner < len(g.P) && sfPowerFac(g.P[e.Owner]) {
				x.pyl[e.Owner] = append(x.pyl[e.Owner], e)
			}
		}
	}
	return x.pyl[owner]
}

func (g *Game) powerAt(owner int, x, y float64) bool {
	if ith17PowerAt(g, owner, x, y) {
		return true
	}
	for _, e := range g.pylons(owner) {
		if !e.Dead && e.Built && math.Hypot(e.CX()-x, e.CY()-y) <= powerR {
			return true
		}
	}
	return false
}

func (g *Game) sfPowered(b *Ent) bool {
	if g.Tac != nil || b.Owner < 0 || b.Owner >= len(g.P) || !powerNeedK(b.BK) || !sfPowerFac(g.P[b.Owner]) {
		return true
	}
	return g.powerAt(b.Owner, b.CX(), b.CY())
}

func (a *AI) sfPowerAI(g *Game, p *Player, k BKind, cx, cy int, r0, r1 float64) {
	if !sfPowerFac(p) || !powerNeedK(k) || !p.CanAfford(p.BldCost(BHouse)) {
		return
	}
	for _, e := range g.Kuli {
		if e.T == EBuilding && e.Owner == p.ID && e.BK == BHouse && !e.Built && !e.Dead {
			return
		}
	}
	var vil []*Ent
	for _, e := range g.Kuli {
		if e.Owner == p.ID && !e.Dead && e.IsVillager() && e.In == 0 && (e.Ord == OIdle || e.Ord == OGather || e.Ord == OReturn) {
			vil = []*Ent{e}
			if e.Ord == OIdle {
				break
			}
		}
	}
	a.place(g, p, BHouse, cx, cy, r0, r1, vil)
}

func (g *Game) sfDrawPlaceFields(dst *ebiten.Image, r *Renderer, p *Player, k BKind, px, py int) {
	if !sfPowerFac(p) || (!powerNeedK(k) && k != BHouse) {
		return
	}
	n := g.Map.W
	seen := map[int]bool{}

	tiles := func(path *vector.Path, cx, cy float64, mark bool) {
		for y := int(cy - powerR - 1); y <= int(cy+powerR+1); y++ {
			for x := int(cx - powerR - 1); x <= int(cx+powerR+1); x++ {
				if x < 0 || y < 0 || x >= n || y >= g.Map.H || math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy) > powerR {
					continue
				}
				if !p.NoFog && !p.Explored[y*n+x] {
					continue
				}
				if i := y*n + x; mark {
					if seen[i] {
						continue
					}
					seen[i] = true
				}
				fx, fy := float64(x), float64(y)
				for j, c := range [4][2]float64{{fx, fy}, {fx + 1, fy}, {fx + 1, fy + 1}, {fx, fy + 1}} {
					sx, sy := r.ToScreen(c[0], c[1], 0)
					if j == 0 {
						path.MoveTo(float32(sx), float32(sy))
					} else {
						path.LineTo(float32(sx), float32(sy))
					}
				}
				path.Close()
			}
		}
	}
	fillPath := func(path *vector.Path, c color.Color) {
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(c)
		vector.FillPath(dst, path, &vector.FillOptions{}, op)
	}
	var field vector.Path
	for _, e := range g.Kuli {
		if e.T != EBuilding || e.BK != BHouse || e.Owner != p.ID || e.Dead {
			continue
		}
		if e.Built {
			tiles(&field, e.CX(), e.CY(), true)
		}
	}
	fillPath(&field, color.NRGBA{60, 150, 255, 78})
	for _, e := range g.Kuli {
		if e.T != EBuilding || e.BK != BHouse || e.Owner != p.ID || e.Dead {
			continue
		}
		if e.Built {
			r.drawWorldCircle(dst, e.CX(), e.CY(), powerR, color.NRGBA{110, 190, 255, 200}, 1.6)
		} else {
			r.drawWorldCircle(dst, e.CX(), e.CY(), powerR, color.NRGBA{110, 190, 255, 90}, 1)
		}
	}
	if k == BHouse {
		s := float64(bldSize(p.Civ, k))
		cx, cy := float64(px)+s/2, float64(py)+s/2
		var pv vector.Path
		tiles(&pv, cx, cy, false)
		fillPath(&pv, color.NRGBA{90, 170, 255, 34})
		r.drawWorldCircle(dst, cx, cy, powerR, color.NRGBA{150, 210, 255, 170}, 1.2)
	}
}

func (g *Game) sfDrawUnpowered(dst *ebiten.Image, r *Renderer) {
	p := g.P[g.Human]
	if !sfPowerFac(p) {
		return
	}
	for _, e := range g.Kuli {
		if e.T != EBuilding || e.Owner != p.ID || e.Dead || !e.Built || g.sfPowered(e) {
			continue
		}
		sx, sy := r.ToScreen(e.CX(), e.CY(), 0.6+float64(e.Size)*0.75)
		s := float32(7 * r.S)
		x, y := float32(sx), float32(sy)
		vector.FillCircle(dst, x, y, s*1.25, color.NRGBA{10, 20, 40, 190}, true)
		var path vector.Path
		path.MoveTo(x+s*0.2, y-s*0.95)
		path.LineTo(x-s*0.45, y+s*0.1)
		path.LineTo(x-s*0.02, y+s*0.1)
		path.LineTo(x-s*0.25, y+s*0.95)
		path.LineTo(x+s*0.45, y-s*0.15)
		path.LineTo(x+s*0.02, y-s*0.15)
		path.Close()
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(color.NRGBA{115, 190, 255, 255})
		vector.FillPath(dst, &path, &vector.FillOptions{}, op)
		vector.StrokeLine(dst, x-s, y+s, x+s, y-s, float32(1.6*r.S), color.NRGBA{255, 80, 60, 230}, true)
	}
}
