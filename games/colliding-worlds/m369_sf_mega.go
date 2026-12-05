package main

import (
	"math"
	"sort"
)

const megaOcc int32 = -7

const (
	mkTree    = 1
	mkTemple  = 2
	mkRuin    = 3
	mkMount   = 4
	mkSoridas = 5
	mkOrvane  = 6
)

type megaObj struct {
	X, Y int16
	FP   int8
	K    int8
	V    int8
	H    int8
	Big  bool
}

var megaMountPlanets = map[string]bool{
	"p_makura": true, "p_zurimad": true, "p_lemutol": true, "p_latusep": true, "p_pebivo": true,
	"p_fuzumuz": true, "p_zefogi": true, "p_foburor": true, "p_nusolov": true, "e_ice": true,
}

func megaKindFor(p *Planet) int {
	if p == nil {
		return 0
	}
	switch p.Key {
	case "e_zikikar":
		return mkTree
	case "e_senike":
		return mkTemple
	case "p_rulezim":
		return mkSoridas
	case "e_ruins":
		return mkRuin
	}
	if megaMountPlanets[p.Key] {
		return mkMount
	}
	return 0
}

func megaCells(o megaObj) []Pt {
	if o.K == mkOrvane {
		return orvaneCells(o)
	}
	fp := int(o.FP)
	c := float64(fp) / 2
	r := c * 0.92
	switch o.K {
	case mkTree:
		r = float64(fp) * 0.3
	case mkTemple, mkSoridas:
		r = 99
	case mkRuin:
		switch o.V % 4 {
		case 1:
			r = c * 0.8
		case 2:
			r = c * 0.75
		}
	case mkMount:
		r = c * 0.9
	}
	var out []Pt
	for dy := 0; dy < fp; dy++ {
		for dx := 0; dx < fp; dx++ {
			if math.Hypot(float64(dx)+0.5-c, float64(dy)+0.5-c) <= r {
				out = append(out, Pt{int(o.X) + dx, int(o.Y) + dy})
			}
		}
	}
	return out
}

func megaHeight(o megaObj) float64 {
	if o.K >= mkTerovak {
		return skirmishLandmarkHeight(o)
	}
	fp := float64(o.FP)
	switch o.K {
	case mkOrvane:
		return orvanePeak * float64(o.H) / 16
	case mkTree:
		return fp * 1.2
	case mkTemple, mkSoridas:
		return fp * 0.75
	case mkRuin:
		return fp * 0.9
	case mkMount:
		return fp * (0.55 + 0.12*float64(o.H))
	}
	return fp
}

type megaPlacer struct {
	g      *Game
	m      *Map
	n      int
	starts []Pt
	keep   []bool
	space  []int16
	base   []int
	reach  int
	group  int16
	clear  float64
}

func (g *Game) genMegas(starts []Pt) {
	if len(g.Map.Relief) > 0 {
		return
	}
	if g.Map.Kind != "p_pebivo" {
		g.megas = nil
	}
	k := megaKindFor(curPlanet)
	if k == 0 || g.S.Campaign != nil || voidMap() {
		return
	}
	m := g.Map
	n := m.W
	mp := &megaPlacer{g: g, m: m, n: n, starts: starts, clear: 18}
	if n < 110 {
		mp.clear = 16
	}
	mp.keep = make([]bool, n*n)
	for _, e := range g.Kuli {
		if e.Dead || e.T == ENature && e.NK == NTree {
			continue
		}
		r := 2
		if e.T == EBuilding {
			r = 3
		}
		x0, y0 := int(e.X), int(e.Y)
		x1, y1 := x0+e.fw(), y0+e.fh()
		if e.T != EBuilding {
			x1, y1 = x0+1, y0+1
		}
		for y := y0 - r; y < y1+r; y++ {
			for x := x0 - r; x < x1+r; x++ {
				if m.In(x, y) {
					mp.keep[m.I(x, y)] = true
				}
			}
		}
	}
	for _, temple := range g.megas {
		if temple.K == mkOrvane {
			half := int(temple.FP) / 2
			mp.orvaneKeep(int(temple.X)+half, int(temple.Y)+half, half+3)
			if temple.Big {
				mp.orvaneClearings(temple)
			}
		}
	}
	mp.space = make([]int16, n*n)
	mp.base, mp.reach = mp.conn()
	a := float64(n*n) / 14400
	r := g.rng
	switch k {
	case mkSoridas:

		mp.placeCenter(megaObj{FP: int8(soridasTempleSpan(n)), K: mkSoridas, Big: true})
	case mkTree, mkTemple:

		if g.S.Mode != "koth" {
			fp := 14
			if k == mkTemple {
				fp = 12
			}
			if n < 140 {
				fp -= 2
			}
			mp.placeCenter(megaObj{FP: int8(fp), K: int8(k), V: 0, Big: true})
		}
		cnt := int(math.Round(4 * a))
		if k == mkTemple {
			cnt = int(math.Round(3.5 * a))
		}
		for i, try := 0, 0; i < cnt && try < cnt*60; try++ {
			fp := 8 + r.Intn(2)
			if k == mkTemple {
				fp = 7 + r.Intn(2)
			}
			o := megaObj{FP: int8(fp), K: int8(k), V: int8(1 + r.Intn(3))}
			o.X, o.Y = int16(3+r.Intn(n-6-fp)), int16(3+r.Intn(n-6-fp))
			if mp.try(o, fp/2+1, 0) {
				i++
			}
		}
	case mkRuin:

		blocks := int(math.Max(2, math.Round(3*a)))
		for b, try := 0, 0; b < blocks && try < blocks*40; try++ {
			cx, cy := 8+r.Intn(n-16), 8+r.Intn(n-16)
			if !mp.farFromStarts(float64(cx), float64(cy), 6) {
				continue
			}
			got := 0
			for j := 0; j < 5+r.Intn(3); j++ {
				fp := 4 + r.Intn(6)
				o := megaObj{FP: int8(fp), K: mkRuin, V: int8(r.Intn(8))}
				ox := cx + r.Intn(19) - 9 - fp/2
				oy := cy + r.Intn(19) - 9 - fp/2
				o.X, o.Y = int16(ox), int16(oy)
				if mp.try(o, 2, 0) {
					got++
				}
			}
			if got > 0 {
				b++
			}
		}

		for i, try := 0, 0; i < int(math.Round(3*a)) && try < 200; try++ {
			fp := 4 + r.Intn(5)
			o := megaObj{FP: int8(fp), K: mkRuin, V: int8(r.Intn(8))}
			o.X, o.Y = int16(3+r.Intn(n-6-fp)), int16(3+r.Intn(n-6-fp))
			if mp.try(o, 3, 0) {
				i++
			}
		}
	case mkMount:

		ranges := int(math.Max(2, math.Round(2.5*a)))
		for k2, try := 0, 0; k2 < ranges && try < ranges*40; try++ {
			cx, cy := 10+r.Intn(n-20), 10+r.Intn(n-20)
			ang := r.Float64() * math.Pi
			L := 3 + r.Intn(4)
			mp.group++
			g0 := mp.group
			got := 0
			for j := 0; j < L; j++ {
				t := float64(j) - float64(L-1)/2
				mid := 1 - math.Abs(t)/float64(L)
				fp := 5 + int(mid*4) + r.Intn(2)
				px := float64(cx) + math.Cos(ang)*t*4.2 + (r.Float64()-0.5)*2
				py := float64(cy) + math.Sin(ang)*t*4.2 + (r.Float64()-0.5)*2
				o := megaObj{FP: int8(fp), K: mkMount, V: int8(r.Intn(4)), H: int8(clampi(int(mid*3.2+r.Float64()*0.8), 0, 3))}
				o.X, o.Y = int16(int(px)-fp/2), int16(int(py)-fp/2)
				if mp.try(o, 4, g0) {
					got++
				}
			}
			if got > 0 {
				k2++
			}
		}
		for i, try := 0, 0; i < int(math.Round(2*a)) && try < 150; try++ {
			fp := 4 + r.Intn(4)
			o := megaObj{FP: int8(fp), K: mkMount, V: int8(r.Intn(4)), H: int8(r.Intn(3))}
			o.X, o.Y = int16(3+r.Intn(n-6-fp)), int16(3+r.Intn(n-6-fp))
			if mp.try(o, 4, 0) {
				i++
			}
		}
	}

	sort.SliceStable(g.megas, func(i, j int) bool {
		a, b := g.megas[i], g.megas[j]
		return int(a.X)+int(a.Y)+int(a.FP) < int(b.X)+int(b.Y)+int(b.FP)
	})
}

func (mp *megaPlacer) farFromStarts(x, y, extra float64) bool {
	for _, s := range mp.starts {
		if math.Hypot(float64(s.X)+2-x, float64(s.Y)+2-y) < mp.clear+extra {
			return false
		}
	}
	return true
}

func (mp *megaPlacer) try(o megaObj, gap int, grp int16) bool {
	cells := megaCells(o)
	if !mp.cellsOK(o, cells, grp, false) {
		return false
	}
	return mp.commit(o, cells, gap, grp)
}

func (mp *megaPlacer) cellsOK(o megaObj, cells []Pt, grp int16, center bool) bool {
	m := mp.m
	fp := float64(o.FP)
	if !mp.farFromStarts(float64(o.X)+fp/2, float64(o.Y)+fp/2, fp*0.5) {
		return false
	}
	koth := mp.g.S.Mode == "koth"
	for _, c := range cells {
		if c.X < 2 || c.Y < 2 || c.X >= mp.n-2 || c.Y >= mp.n-2 {
			return false
		}
		if koth && o.K != mkSoridas && abs(c.X-mp.n/2) < 9 && abs(c.Y-mp.n/2) < 9 {
			return false
		}
		i := m.I(c.X, c.Y)
		if t := m.T[i]; t == TWater || t == TShallow {
			return false
		}
		if !center && mp.keep[i] {
			return false
		}
		if s := mp.space[i]; s != 0 && (grp == 0 || s != grp) {
			return false
		}
		if id := m.Occ[i]; id != 0 {
			if id == megaOcc {
				if grp == 0 {
					return false
				}
				continue
			}
			e := mp.g.byID[int(id)]
			if e == nil || e.T != ENature || e.NK != NTree && !center {
				return false
			}
		}
	}
	return true
}

func (mp *megaPlacer) commit(o megaObj, cells []Pt, gap int, grp int16) bool {
	m := mp.m
	old := make([]int32, len(cells))
	added := 0
	for k, c := range cells {
		i := m.I(c.X, c.Y)
		old[k] = m.Occ[i]
		if old[k] != megaOcc {
			added++
		}
		m.Occ[i] = megaOcc
	}
	lab, reach := mp.conn()
	ok := reach >= mp.reach-added-40
	for i := range mp.base {
		for j := i + 1; j < len(mp.base) && ok; j++ {
			if mp.base[i] == mp.base[j] && lab[i] != lab[j] {
				ok = false
			}
		}
	}
	if !ok {
		for k, c := range cells {
			m.Occ[m.I(c.X, c.Y)] = old[k]
		}
		return false
	}
	mp.reach = reach

	for k := range cells {
		if id := old[k]; id > 0 {
			if e := mp.g.byID[int(id)]; e != nil {
				e.Dead, e.HP, e.DeadT = true, 0, 1e9
			}
		}
	}

	g0 := grp
	if g0 == 0 {
		mp.group++
		g0 = mp.group
	}
	for _, c := range cells {
		for dy := -gap; dy <= gap; dy++ {
			for dx := -gap; dx <= gap; dx++ {
				if m.In(c.X+dx, c.Y+dy) && dx*dx+dy*dy <= gap*gap {
					j := m.I(c.X+dx, c.Y+dy)
					if mp.space[j] == 0 {
						mp.space[j] = g0
					}
				}
			}
		}
	}
	mp.g.megas = append(mp.g.megas, o)
	mp.g.dirty = true
	return true
}

func (mp *megaPlacer) conn() ([]int, int) {
	m := mp.m
	lab := make([]int32, len(m.T))
	out := make([]int, len(mp.starts))
	total := 0
	var st []int
	for si, s := range mp.starts {
		x, y := clampi(s.X+2, 0, m.W-1), clampi(s.Y+2, 0, m.H-1)
		i0 := m.I(x, y)
		if lab[i0] != 0 {
			out[si] = int(lab[i0])
			continue
		}
		if m.T[i0] == TWater || m.Occ[i0] == megaOcc {
			out[si] = -1 - si
			continue
		}
		id := int32(si + 1)
		lab[i0] = id
		out[si] = int(id)
		st = append(st[:0], i0)
		for len(st) > 0 {
			j := st[len(st)-1]
			st = st[:len(st)-1]
			total++
			jx, jy := j%m.W, j/m.W
			for _, d := range dirs8[:4] {
				nx, ny := jx+d[0], jy+d[1]
				if !m.In(nx, ny) {
					continue
				}
				q := m.I(nx, ny)
				if lab[q] == 0 && m.T[q] != TWater && m.Occ[q] != megaOcc {
					lab[q] = id
					st = append(st, q)
				}
			}
		}
	}
	return out, total
}

func (mp *megaPlacer) placeCenter(o megaObj) {
	fp := int(o.FP)
	c := mp.n/2 - fp/2
	maxRadius := mp.n / 8
	if o.K == mkSoridas {
		maxRadius = 0
	}
	for rad := 0; rad <= maxRadius; rad++ {
		for dy := -rad; dy <= rad; dy++ {
			for dx := -rad; dx <= rad; dx++ {
				if abs(dx) != rad && abs(dy) != rad {
					continue
				}
				o.X, o.Y = int16(c+dx), int16(c+dy)
				cells := megaCells(o)

				if !mp.cellsOK(o, cells, 0, true) || mp.unitsNear(cells) {
					continue
				}
				moved := mp.liftRes(cells)
				if mp.commit(o, cells, 4, 0) {
					mp.dropRes(moved, cells)
					return
				}
				mp.dropRes(moved, nil)
			}
		}
	}
}

func (mp *megaPlacer) unitsNear(cells []Pt) bool {
	in := map[Pt]bool{}
	for _, c := range cells {
		in[c] = true
	}
	for _, e := range mp.g.Kuli {
		if e.Dead || e.T == ENature {
			continue
		}
		x, y := int(e.X), int(e.Y)
		for dy := -3; dy <= 3; dy++ {
			for dx := -3; dx <= 3; dx++ {
				if in[Pt{x + dx, y + dy}] {
					return true
				}
			}
		}
	}
	return false
}

type liftedRes struct {
	k      NatKind
	amount float64
	x, y   int
}

func (mp *megaPlacer) liftRes(cells []Pt) []liftedRes {
	in := map[Pt]bool{}
	for _, c := range cells {
		for _, d := range dirs8 {
			in[Pt{c.X + d[0], c.Y + d[1]}] = true
		}
		in[c] = true
	}
	var out []liftedRes
	g := mp.g
	for _, e := range g.Kuli {
		if e.Dead || e.T != ENature || e.NK == NTree || e.NK == NFish {
			continue
		}
		p := Pt{int(e.X), int(e.Y)}
		if !in[p] {
			continue
		}
		out = append(out, liftedRes{e.NK, e.Amount, p.X, p.Y})
		g.removeQuiet(e)
		if e.NK == NRelic {
			g.relics--
		}
	}
	return out
}

func (mp *megaPlacer) dropRes(rs []liftedRes, cells []Pt) {
	if len(rs) == 0 {
		return
	}
	g, m := mp.g, mp.m
	blocked := map[Pt]bool{}
	for _, c := range cells {
		blocked[c] = true
	}
	resv := make([]bool, len(m.T))
	byK := map[NatKind][]liftedRes{}
	var ks []NatKind
	for _, r := range rs {
		if _, ok := byK[r.k]; !ok {
			ks = append(ks, r.k)
		}
		byK[r.k] = append(byK[r.k], r)
	}
	for _, k := range ks {
		list := byK[k]

		sx, sy := 0, 0
		for _, r := range list {
			sx += r.x
			sy += r.y
		}
		sx, sy = sx/len(list), sy/len(list)
		x, y, ok := mp.freeNearOutside(sx, sy, blocked)
		if !ok {
			continue
		}
		switch k {
		case NGold, NStone, NBerry:
			g.cluster(k, x, y, len(list), list[0].amount, resv)
		default:
			for _, r := range list {
				if x2, y2, ok := mp.freeNearOutside(x, y, blocked); ok {
					if g.AddNature(r.k, x2, y2, r.amount) != nil && r.k == NRelic {
						g.relics++
					}
				}
			}
		}
	}
}

func (mp *megaPlacer) freeNearOutside(x, y int, blocked map[Pt]bool) (int, int, bool) {
	m := mp.m
	for r := 0; r < 30; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if abs(dx) != r && abs(dy) != r {
					continue
				}
				px, py := x+dx, y+dy
				if !m.In(px, py) || blocked[Pt{px, py}] {
					continue
				}
				i := m.I(px, py)
				if t := m.T[i]; m.Occ[i] == 0 && t != TWater && t != TShallow && t != TForest {
					return px, py, true
				}
			}
		}
	}
	return 0, 0, false
}

func (r *Renderer) visibleSpiresMega(g *Game, hp *Player) []spireDraw {
	out := r.visibleSpires(g, hp)
	if len(g.megas) == 0 {
		return out
	}
	m := g.Map
	x0, x1 := float64(r.OX), float64(r.OX+r.W)
	y0, y1 := float64(r.OY), float64(r.OY+r.H)
	added := false
	for _, o := range g.megas {
		fp := float64(o.FP)
		cx, cy := float64(o.X)+fp/2, float64(o.Y)+fp/2
		sx, sy := r.ToScreen(cx, cy, 0)
		hw := (fp*isoHX*1.2 + 10) * r.S
		top := sy - (megaHeight(o)*isoZ+fp*isoHY*0.8+30)*r.S
		bot := sy + (fp*isoHY*0.8+10)*r.S
		if o.K == mkWolfKeep { // 요새 정문 다리는 발자국 밖 해자까지 내려온다
			bot = sy + (fp*isoHY*1.7+10)*r.S
			hw *= 1.2
		}
		if sx+hw < x0 || sx-hw > x1 || top > y1 || bot < y0 {
			continue
		}
		dark := false
		if !hp.NoFog && hp.Explored != nil {
			ex, vis := false, false
			for _, p := range [5][2]float64{{0, 0}, {-0.3, 0}, {0.3, 0}, {0, -0.3}, {0, 0.3}} {
				x, y := clampi(int(cx+p[0]*fp), 0, m.W-1), clampi(int(cy+p[1]*fp), 0, m.H-1)
				j := m.I(x, y)
				ex = ex || hp.Explored[j]
				vis = vis || hp.Visible[j]
			}
			if !ex {
				continue
			}
			dark = !vis
		}
		out = append(out, spireDraw{cityTower{x: o.X, y: o.Y, fp: o.FP, h: o.H, v: o.V, depth: cx + cy, mega: o.K, big: o.Big}, dark})
		added = true
	}
	if added {
		sort.SliceStable(out, func(i, j int) bool { return out[i].s.depth < out[j].s.depth })
	}
	spireCache.vis = out
	return out
}

func spireZB(d spireDraw, zb int) int {
	if d.s.mega == 0 {
		return zb
	}
	o := megaObj{FP: d.s.fp, K: d.s.mega, H: d.s.h}
	w := float64(o.FP) * isoHX * 2.6
	if hh := (megaHeight(o)*isoZ + float64(o.FP)*isoHY*1.3) * 1.15; hh > w {
		w = hh
	}
	for zb > 0 && w*zoomBuckets[zb] > 2600 {
		zb--
	}
	return zb
}

func (r *Renderer) megaSprite(d spireDraw, zb int) *Sprite {
	s := d.s
	zb = spireZB(d, zb)
	big := int8(0)
	if s.big {
		big = 1
	}
	k := sprKey{k: 13, id: int32(s.mega)<<16 | int32(s.fp)<<8 | int32(s.v), fr: s.h, anim: big, zb: int8(zb), civ: int16(sfPlanetIdx())}
	p := curPlanet
	o := megaObj{FP: s.fp, K: s.mega, V: s.v, H: s.h, Big: s.big}
	return r.sprite(k, func() *Mesh { return megaMesh(p, o) }, false)
}

func (r *Renderer) miniExtra(g *Game, hp *Player, set func(x, y int, c RGB)) {
	miniRelics = miniRelics[:0]
	if len(g.megas) == 0 {
		return
	}
	col := megaMiniColor(megaKindFor(curPlanet))
	m := g.Map
	for i, id := range m.Occ {
		if id != megaOcc {
			continue
		}
		c := col
		if m.Kind == "p_fogarof" && m.T[i] == TSand {
			c = hexc(0xe96a18)
		}
		if !hp.NoFog && hp.Explored != nil {
			if !hp.Explored[i] {
				continue
			}
			if !hp.Visible[i] {
				c = c.Scale(0.7)
			}
		}
		set(i%m.W, i/m.W, c)
	}
}

func megaMiniColor(k int) RGB {
	switch k {
	case mkTree:
		return hexc(0x10261e)
	case mkTemple:
		return hexc(0x1e1426)
	case mkSoridas:
		return hexc(0x18485a)
	case mkRuin:
		return hexc(0x2e2a24)
	}
	return hexc(0x26262a)
}

func megaShotCenter(g *Game, k int) (float64, float64, bool) {
	if len(g.megas) == 0 {
		return 0, 0, false
	}
	idx := make([]int, len(g.megas))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(i, j int) bool { return g.megas[idx[i]].FP > g.megas[idx[j]].FP })
	o := g.megas[idx[clampi(k, 0, len(idx)-1)]]
	c := float64(o.FP) / 2
	up := megaHeight(o) * 0.45
	return float64(o.X) + c - up, float64(o.Y) + c - up, true
}
