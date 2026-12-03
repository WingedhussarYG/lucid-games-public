package main

import "math"

func isWallK(k BKind) bool { return k == BPalisade || k == BWall }
func isGateK(k BKind) bool { return k == BPalGate || k == BGate }

func wallFam(k BKind) int {
	switch k {
	case BPalisade, BPalGate:
		return 1
	case BWall, BGate:
		return 2
	}
	return 0
}

func gateLen(k BKind) int {
	if k == BGate {
		return 4
	}
	return 3
}

func footprint(k BKind, axis int) (int, int) {
	if isGateK(k) {
		L := gateLen(k)
		if axis == 1 {
			return 1, L
		}
		return L, 1
	}
	s := bdefs[k].Size
	return s, s
}

func (e *Ent) fw() int {
	if e.FW > 0 {
		return e.FW
	}
	return e.Size
}

func (e *Ent) fh() int {
	if e.FH > 0 {
		return e.FH
	}
	return e.Size
}

func (g *Game) gateMark(e *Ent, on bool) {
	m := g.Map
	if len(m.Gate) != m.W*m.H {
		m.Gate = make([]int8, m.W*m.H)
	}
	v := int8(0)
	if on && e.Built && !e.Dead {
		if e.Locked {
			v = -1
		} else {
			v = int8(e.Owner + 1)
		}
	}
	for y := int(e.Y); y < int(e.Y)+e.fh(); y++ {
		for x := int(e.X); x < int(e.X)+e.fw(); x++ {
			if m.In(x, y) {
				m.Gate[m.I(x, y)] = v
			}
		}
	}
}

func (g *Game) ToggleGateLock(e *Ent, lock bool) {
	if !isGateK(e.BK) {
		return
	}
	e.Locked = lock
	g.occupy(e, true)
}

func wallLine(x0, y0, x1, y1 int) []Pt {
	var out []Pt
	dx, dy := abs(x1-x0), -abs(y1-y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	for {
		out = append(out, Pt{x0, y0})
		if x0 == x1 && y0 == y1 || len(out) > 400 {
			break
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
	return out
}

func (g *Game) PlaceWallLine(p *Player, k BKind, x0, y0, x1, y1 int, builders []*Ent) int {
	if ok, _ := g.CanBuildKind(p, k); !ok {
		return 0
	}
	n := 0
	var first *Ent
	for _, t := range wallLine(x0, y0, x1, y1) {
		if !g.CanPlace(p, k, t.X, t.Y) {
			continue
		}
		if !p.Pay(p.BldCost(k)) {
			break
		}
		b := g.PlaceBuilding(p.ID, k, t.X, t.Y, false)
		if first == nil {
			first = b
		}
		n++
	}
	if first != nil {
		for _, v := range builders {
			g.CmdBuild(v, g.nearestFoundation(v.X, v.Y, p.ID, 999, wallFam(k)))
		}
	}
	return n
}

func (g *Game) nearestFoundation(x, y float64, owner int, r float64, fam int) *Ent {
	var best *Ent
	bd := r
	for _, e := range g.Kuli {
		if e.Dead || e.T != EBuilding || e.Built || e.Owner != owner || wallFam(e.BK) == 0 || fam != 0 && wallFam(e.BK) != fam {
			continue
		}
		if g.v21SelfBuilding(e) && e.Progress > 0 {
			continue
		}
		if d := math.Hypot(e.CX()-x, e.CY()-y); d < bd {
			best, bd = e, d
		}
	}
	return best
}

func (g *Game) gateAxisAt(p *Player, k BKind, cx, cy, def int) int {
	fam := wallFam(k)
	cnt := func(dx, dy int) int {
		n := 0
		for s := -2; s <= 2; s++ {
			x, y := cx+dx*s, cy+dy*s
			if !g.Map.In(x, y) {
				continue
			}
			if id := g.Map.Occ[g.Map.I(x, y)]; id != 0 {
				if o := g.byID[int(id)]; o != nil && o.Owner == p.ID && isWallK(o.BK) && wallFam(o.BK) == fam {
					n++
				}
			}
		}
		return n
	}
	ax, ay := cnt(1, 0), cnt(0, 1)
	switch {
	case ax > ay:
		return 0
	case ay > ax:
		return 1
	}
	return def
}

func gateOrigin(k BKind, cx, cy, axis int) (int, int) {
	L := gateLen(k)
	if axis == 1 {
		return cx, cy - L/2
	}
	return cx - L/2, cy
}

func (g *Game) CanPlaceGate(p *Player, k BKind, x, y, axis int) bool {
	w, h := footprint(k, axis)
	fam := wallFam(k)
	for ty := y; ty < y+h; ty++ {
		for tx := x; tx < x+w; tx++ {
			if !g.Map.In(tx, ty) {
				return false
			}
			i := g.Map.I(tx, ty)
			if !p.NoFog && p.Explored != nil && !p.Explored[i] {
				return false
			}
			if g.Map.T[i] == TWater {
				return false
			}
			if id := g.Map.Occ[i]; id != 0 {
				o := g.byID[int(id)]
				if o == nil || o.Owner != p.ID || !isWallK(o.BK) || wallFam(o.BK) != fam {
					return false
				}
			}
			for _, id := range g.grid[i] {
				if o := g.byID[int(id)]; o != nil && o.T == EUnit && !o.Dead && o.Owner != p.ID && o.In == 0 {
					return false
				}
			}
		}
	}
	return true
}

func (g *Game) PlaceGateOrder(p *Player, k BKind, x, y, axis int, builders []*Ent) *Ent {
	if ok, _ := g.CanBuildKind(p, k); !ok {
		return nil
	}
	if !g.CanPlaceGate(p, k, x, y, axis) {
		return nil
	}
	if !p.Pay(p.BldCost(k)) {
		return nil
	}
	w, h := footprint(k, axis)
	for ty := y; ty < y+h; ty++ {
		for tx := x; tx < x+w; tx++ {
			if id := g.Map.Occ[g.Map.I(tx, ty)]; id != 0 {
				if o := g.byID[int(id)]; o != nil {
					g.removeQuiet(o)
				}
			}
		}
	}
	b := g.PlaceBuildingA(p.ID, k, x, y, false, axis)
	for _, v := range builders {
		g.CmdBuild(v, b)
	}
	return b
}

func (g *Game) removeQuiet(e *Ent) {
	if e.Dead {
		return
	}
	e.Dead = true
	e.HP = 0
	e.Sel = false
	e.DeadT = 1e9
	g.occupy(e, false)
	g.dirty = true
}

func (g *Game) wallMask(e *Ent) int {
	fam := wallFam(e.BK)
	x, y := int(e.X), int(e.Y)
	link := func(dx, dy int) bool {
		nx, ny := x+dx, y+dy
		if !g.Map.In(nx, ny) {
			return false
		}
		id := g.Map.Occ[g.Map.I(nx, ny)]
		if id == 0 {
			return false
		}
		o := g.byID[int(id)]
		return o != nil && o.Owner == e.Owner && wallFam(o.BK) == fam && o.ID != e.ID
	}
	mask := 0
	for d := 0; d < 4; d++ {
		if link(dirs8[d][0], dirs8[d][1]) {
			mask |= 1 << d
		}
	}
	for d := 4; d < 8; d++ {
		dx, dy := dirs8[d][0], dirs8[d][1]
		if link(dx, dy) && !link(dx, 0) && !link(0, dy) {
			mask |= 1 << d
		}
	}
	return mask
}

func (g *Game) gateOpen(e *Ent) bool {
	if !e.Built || e.Locked {
		return false
	}
	open := false
	g.near(e.CX(), e.CY(), float64(gateLen(e.BK))/2+1.6, func(o *Ent) bool {
		if o.T == EUnit && !o.Dead && o.In == 0 && g.Allied(o.Owner, e.Owner) && o.Moving {
			open = true
			return true
		}
		return false
	})
	return open
}

func prism(m *Mesh, ax, ay, bx, by, hw, z0, z1 float64, side, top RGB) {
	dx, dy := bx-ax, by-ay
	l := math.Hypot(dx, dy)
	if l < 1e-6 {
		return
	}
	nx, ny := -dy/l*hw, dx/l*hw
	p := [4][2]float64{{ax + nx, ay + ny}, {bx + nx, by + ny}, {bx - nx, by - ny}, {ax - nx, ay - ny}}
	m.Face(top, v3(p[0][0], p[0][1], z1), v3(p[1][0], p[1][1], z1), v3(p[2][0], p[2][1], z1), v3(p[3][0], p[3][1], z1))
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		m.Face(side, v3(p[i][0], p[i][1], z0), v3(p[j][0], p[j][1], z0), v3(p[j][0], p[j][1], z1), v3(p[i][0], p[i][1], z1))
	}
}

func wallMesh(k BKind, st *ArtStyle, pc RGB, mask int, fort bool) *Mesh {
	m := NewMesh()
	m.Edges = true
	cx, cy := 0.5, 0.5
	var arms [][2]float64
	for d := 0; d < 8; d++ {
		if mask&(1<<d) != 0 {
			arms = append(arms, [2]float64{float64(dirs8[d][0]) * 0.5, float64(dirs8[d][1]) * 0.5})
		}
	}
	if k == BPalisade {
		m.Begin(1)
		m.SetMat(MatBark)
		log := st.Wood.Mix(hexc(0x8a6a44), 0.35)
		h := 0.72
		post := func(x, y float64, i int) {
			hh := h * (0.92 + 0.08*math.Sin(float64(i)*2.3+x*7+y*5))
			c := log.Scale(0.9 + 0.12*math.Sin(float64(i)*1.7+x*3))
			m.Rod(v3(x, y, 0), v3(x, y, hh), 0.075, 0.07, 6, c)
			m.Cone(x, y, hh, 0.12, 0.07, 6, c.Scale(1.1))
		}
		post(cx, cy, 0)
		for ai, a := range arms {
			l := math.Hypot(a[0], a[1])
			n := int(l/0.14 + 0.5)
			for i := 1; i <= n; i++ {
				f := float64(i) / float64(n)
				post(cx+a[0]*f, cy+a[1]*f, ai*10+i)
			}

			m.Rod(v3(cx, cy, h*0.35), v3(cx+a[0], cy+a[1], h*0.35), 0.025, 0.025, 4, st.Wood.Scale(0.75))
		}
		if len(arms) == 0 {
			post(cx+0.14, cy, 1)
			post(cx, cy+0.14, 2)
		}
		return m
	}

	stone := st.Stone
	if fort {
		stone = stone.Scale(0.92)
	}
	hw, h := 0.2, 0.78
	if fort {
		hw, h = 0.24, 0.92
	}
	m.Begin(1)
	m.SetMat(MatStone)
	if fort {
		m.SetMat(MatCut)
	}

	ph := h + 0.06
	m.Box(cx-hw-0.02, cy-hw-0.02, 0, cx+hw+0.02, cy+hw+0.02, ph, stone, stone.Scale(1.04))
	for _, a := range arms {
		prism(m, cx, cy, cx+a[0], cy+a[1], hw, 0, h, stone, stone.Scale(1.05))

		l := math.Hypot(a[0], a[1])
		n := int(l / 0.16)
		nx, ny := -a[1]/l, a[0]/l
		for i := 0; i < n; i++ {
			f0 := (float64(i) + 0.55) / float64(n)
			f1 := f0 + 0.45/float64(n)
			for _, sd := range []float64{-1, 1} {
				ox, oy := nx*(hw-0.035)*sd, ny*(hw-0.035)*sd
				prism(m, cx+a[0]*f0+ox, cy+a[1]*f0+oy, cx+a[0]*math.Min(1, f1)+ox, cy+a[1]*math.Min(1, f1)+oy, 0.035, h, h+0.1, stone.Scale(0.97), stone.Scale(1.08))
			}
		}
	}
	m.Crenel(cx-hw-0.02, cy-hw-0.02, cx+hw+0.02, cy+hw+0.02, ph, 0.07, stone)
	if len(arms) == 0 {
		m.Box(cx-hw-0.05, cy-hw-0.05, ph, cx+hw+0.05, cy+hw+0.05, ph+0.04, stone.Scale(0.95), stone)
	}
	return m
}

func gateMesh(k BKind, st *ArtStyle, pc RGB, axis int, open bool, fort bool) *Mesh {
	m := NewMesh()
	m.Edges = true
	L := float64(gateLen(k))

	box := func(u0, v0, z0, u1, v1, z1 float64, side, top RGB) {
		if axis == 1 {
			m.Box(v0, u0, z0, v1, u1, z1, side, top)
		} else {
			m.Box(u0, v0, z0, u1, v1, z1, side, top)
		}
	}
	pt := func(u, v, z float64) V3 {
		if axis == 1 {
			return v3(v, u, z)
		}
		return v3(u, v, z)
	}
	door := hexc(0x6a4a2a)
	if k == BPalGate {
		log := st.Wood.Mix(hexc(0x8a6a44), 0.35)
		m.Begin(1)
		m.SetMat(MatBark)

		for _, u := range []float64{0.5, L - 0.5} {
			for _, d := range [][2]float64{{-0.22, -0.22}, {0.22, -0.22}, {-0.22, 0.22}, {0.22, 0.22}} {
				p0, p1 := pt(u+d[0], 0.5+d[1], 0), pt(u+d[0], 0.5+d[1], 1.15)
				m.Rod(p0, p1, 0.07, 0.065, 6, log)
			}
			box(u-0.32, 0.18, 0.95, u+0.32, 0.82, 1.02, st.Wood, st.Wood.Scale(1.1))
			for _, d := range [][2]float64{{-0.25, -0.25}, {0.25, -0.25}, {-0.25, 0.25}, {0.25, 0.25}, {0, -0.27}, {0, 0.27}, {-0.27, 0}, {0.27, 0}} {
				p0 := pt(u+d[0], 0.5+d[1], 1.02)
				m.Rod(p0, p0.Add(v3(0, 0, 0.22)), 0.04, 0.03, 5, log.Scale(1.05))
			}
		}

		box(0.8, 0.38, 0.95, L-0.8, 0.62, 1.05, st.Wood.Scale(0.85), st.Wood)
		m.SetMat(MatPlank)
		dl := (L - 2) / 2
		if open {
			box(1.0, 0.1, 0, 1.08, 0.1+dl, 0.88, door, door.Scale(1.1))
			box(L-1.08, 0.1, 0, L-1.0, 0.1+dl, 0.88, door, door.Scale(1.1))
		} else {
			box(1.0, 0.46, 0, L/2-0.02, 0.54, 0.88, door, door.Scale(1.1))
			box(L/2+0.02, 0.46, 0, L-1.0, 0.54, 0.88, door, door.Scale(1.1))
		}
		m.Flag(pt(0.5, 0.5, 0).X, pt(0.5, 0.5, 0).Y, 1.2, 0.6, pc)
		return m
	}
	stone := st.Stone
	if fort {
		stone = stone.Scale(0.92)
	}
	m.Begin(1)
	m.SetMat(MatCut)
	th := 1.45
	if fort {
		th = 1.6
	}
	for _, u := range []float64{0.5, L - 0.5} {
		box(u-0.45, 0.05, 0, u+0.45, 0.95, th, stone, stone.Scale(1.05))
		box(u-0.5, 0.0, th, u+0.5, 1.0, th+0.06, stone.Scale(0.95), stone)
		if axis == 1 {
			m.Crenel(0, u-0.5, 1, u+0.5, th+0.06, 0.09, stone)
		} else {
			m.Crenel(u-0.5, 0, u+0.5, 1, th+0.06, 0.09, stone)
		}

		w := pt(u, 0.96, 0)
		if axis == 1 {
			m.WinX(w.X, w.Y, th*0.55, th*0.75, 0.06, hexc(0x1a1612), false)
		} else {
			m.WinY(w.Y, w.X, th*0.55, th*0.75, 0.06, hexc(0x1a1612), false)
		}
	}

	box(0.95, 0.12, 0.95, L-0.95, 0.88, 1.2, stone, stone.Scale(1.06))
	if axis == 1 {
		m.Crenel(0.12, 0.95, 0.88, L-0.95, 1.2, 0.08, stone)
	} else {
		m.Crenel(0.95, 0.12, L-0.95, 0.88, 1.2, 0.08, stone)
	}
	m.SetMat(MatPlank)
	dl := (L - 2) / 2
	if open {
		box(1.0, 0.12, 0, 1.08, 0.12+dl*0.9, 0.92, door, door.Scale(1.1))
		box(L-1.08, 0.12, 0, L-1.0, 0.12+dl*0.9, 0.92, door, door.Scale(1.1))
	} else {
		box(0.95, 0.45, 0, L/2-0.02, 0.55, 0.95, door, door.Scale(1.1))
		box(L/2+0.02, 0.45, 0, L-0.95, 0.55, 0.95, door, door.Scale(1.1))

		for _, z := range []float64{0.25, 0.65} {
			box(0.95, 0.44, z, L-0.95, 0.56, z+0.05, hexc(0x3a3a3a), hexc(0x4a4a4a))
		}
	}
	m.SetMat(MatFlat)
	f := pt(0.5, 0.5, 0)
	m.Flag(f.X, f.Y, th+0.06, 0.7, pc)
	return m
}

func bombardMesh(st *ArtStyle, pc RGB) *Mesh {
	m := NewMesh()
	m.Edges = true
	m.Begin(1)
	m.SetMat(MatCut)
	stone := st.Stone.Scale(0.95)
	h := 1.35
	if st.RoundTower {
		m.Cylinder(0.5, 0.5, 0, h, 0.42, 14, stone)
		m.Cylinder(0.5, 0.5, h, 0.08, 0.47, 14, stone.Scale(0.95))
	} else {
		m.Box(0.08, 0.08, 0, 0.92, 0.92, h, stone, stone.Scale(1.04))
		m.Box(0.03, 0.03, h, 0.97, 0.97, h+0.08, stone.Scale(0.95), stone)
	}
	m.Crenel(0.05, 0.05, 0.95, 0.95, h+0.08, 0.1, stone)
	m.WinX(0.93, 0.5, h*0.45, h*0.62, 0.08, hexc(0x1a1612), true)
	m.WinY(0.93, 0.5, h*0.45, h*0.62, 0.08, hexc(0x1a1612), true)

	m.Begin(2)
	m.SetMat(MatFlat)
	iron := hexc(0x2e3034)
	m.Box(0.36, 0.36, h+0.08, 0.64, 0.64, h+0.2, st.Wood, st.Wood.Scale(1.1))
	m.Rod(v3(0.5, 0.5, h+0.26), v3(0.98, 0.98, h+0.36), 0.08, 0.055, 10, iron)
	m.Sphere(0.5, 0.5, h+0.26, 0.09, 8, iron)

	m.Rod(v3(0.25, 0.7, h+0.08), v3(0.25, 0.7, h+0.25), 0.07, 0.07, 8, st.Wood.Scale(0.8))
	m.Flag(0.2, 0.2, h+0.08, 0.7, pc)
	return m
}
