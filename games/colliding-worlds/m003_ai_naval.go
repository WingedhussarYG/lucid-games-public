package main

import "math"

type aiNav struct {
	done bool
	on   bool
	home int32
	expo int32
	jobs map[int]*navJob
	t    float64
	away map[int32]struct{}
}

type navJob struct {
	phase    int
	riders   []int
	to       int32
	px, py   int
	tx, ty   int
	t        float64
	tries    int
	military bool
}

func (a *AI) naval(g *Game, p *Player, s *aiState) {
	if s.tc == nil || voidMap() {
		return
	}
	n := a.nav
	if n == nil {
		n = &aiNav{jobs: map[int]*navJob{}}
		a.nav = n
	}
	if !n.done {
		n.done = true
		a.navSurvey(g, p, s)
	}
	if !n.on {
		return
	}

	mil := s.mil[:0]
	for _, e := range s.mil {
		if e.U.Int != "h_troop_ferry" {
			mil = append(mil, e)
		}
	}
	s.mil = mil
	a.navAwayVils(g, p, s)
	if g.Time-n.t < 1.5 {
		return
	}
	n.t = g.Time
	a.navDock(g, p, s)
	a.navShips(g, p, s)
}

func (a *AI) navSurvey(g *Game, p *Player, s *aiState) {
	n := a.nav
	m := g.Map
	comp := m.landComp()
	n.home = m.landAt(int(s.tc.CX()), int(s.tc.CY()))
	if n.home == 0 {
		return
	}
	size := map[int32]int{}
	for _, c := range comp {
		if c != 0 {
			size[c]++
		}
	}
	res := map[int32]int{}
	for _, e := range g.Kuli {
		if e.Dead || e.T != ENature {
			continue
		}
		c := comp[m.I(clampi(int(e.X), 0, m.W-1), clampi(int(e.Y), 0, m.H-1))]
		switch e.NK {
		case NGold, NStone:
			res[c] += 4
		case NTree:
			res[c]++
		}
	}
	enemyComp := map[int32]bool{}
	away := false
	for _, q := range g.P {
		if q.ID == p.ID || !p.Enemy(q.ID) {
			continue
		}
		if tc := g.townCenter(q.ID); tc != nil {
			c := m.landAt(int(tc.CX()), int(tc.CY()))
			enemyComp[c] = true
			if c != n.home {
				away = true
			}
		}
	}

	best, bs := int32(0), 0.0
	for c, sz := range size {
		if c == n.home || enemyComp[c] || sz < 250 || sz*3 < size[n.home] || res[c] < 60 {
			continue
		}
		if sc := float64(res[c]) + float64(sz)/20; sc > bs {
			best, bs = c, sc
		}
	}
	n.expo = best
	n.on = away || best != 0
}

func (a *AI) navAwayVils(g *Game, p *Player, s *aiState) {
	n := a.nav
	m := g.Map
	n.away = map[int32]struct{}{}
	byComp := map[int32][]*Ent{}
	for _, v := range s.vils {
		if v.In != 0 {
			continue
		}
		c := m.landAt(int(v.X), int(v.Y))
		if c == 0 || c == n.home {
			continue
		}
		n.away[c] = struct{}{}
		byComp[c] = append(byComp[c], v)
	}

	for _, b := range s.unbuilt {
		bc := m.landAt(int(b.CX()), int(b.CY()))
		if bc == 0 {
			continue
		}
		have := 0
		for _, v := range s.vils {
			if v.Ord == OBuild && v.Tgt == b.ID && v.In == 0 {
				if m.landAt(int(v.X), int(v.Y)) == bc {
					have++
				} else {
					v.Ord, v.Path = OIdle, nil
					s.builders[b.ID]--
				}
			}
		}
		if bc == n.home {
			continue
		}
		if have == 0 {
			var best *Ent
			bd := math.Inf(1)
			for _, v := range byComp[bc] {
				if v.Ord == OBuild {
					continue
				}
				d := math.Hypot(v.X-b.CX(), v.Y-b.CY())
				if v.Ord != OIdle {
					d += 20
				}
				if d < bd {
					best, bd = v, d
				}
			}
			if best != nil {
				g.CmdBuild(best, b)
			}
		}
		s.builders[b.ID] = 99
	}
	for c, vs := range byComp {
		cnt := [4]int{}
		for _, v := range vs {
			if v.Ord == OGather || v.Ord == OReturn {
				cnt[v.Task]++
			}
		}
		for _, v := range vs {
			stuck := false
			switch v.Ord {
			case OIdle:
				stuck = true
			case OGather, OReturn, OBuild:
				if t := g.E(v.Tgt); t != nil && m.landAt(int(t.CX()), int(t.CY())) != c {
					stuck = true
				}
			case OMove:
				stuck = v.Path == nil && !v.Moving
			}
			if stuck {
				a.navWork(g, p, s, v, c, &cnt)
			}
		}
		if a.tick%8 == 0 {
			a.navAwayBuild(g, p, s, c, vs)
		}
	}
}

func (a *AI) navWork(g *Game, p *Player, s *aiState, v *Ent, c int32, cnt *[4]int) {
	m := g.Map
	tot := 0
	for _, k := range cnt {
		tot += k
	}
	want := [4]float64{0.15, 0.4, 0.3, 0.15}
	if p.Age == 0 {
		want = [4]float64{0.3, 0.6, 0.1, 0}
	}
	kinds := map[ResKind][]NatKind{RFood: {NCarcass, NSheep, NBerry, NDeer}, RWood: {NTree}, RGold: {NGold}, RStone: {NStone}}
	same := func(e *Ent) bool { return m.landAt(int(e.X), int(e.Y)) == c }
	for range 4 {
		best, bd := -1, -1e9
		for k := 0; k < 4; k++ {
			if d := want[k]*float64(tot+1) - float64(cnt[k]); d > bd && want[k] > 0 {
				best, bd = k, d
			}
		}
		if best < 0 {
			break
		}
		r := ResKind(best)
		res := g.nearestResF(v.X, v.Y, kinds[r], 60, 0, same)
		if res == nil && r == RFood && a.navFarm(g, p, s, v, c) {
			cnt[best]++
			return
		}
		if res == nil {
			want[best] = 0
			continue
		}
		if b := a.navDrop(g, p, s, r, res, c); b != nil {
			if !b.Built {
				g.CmdBuild(v, b)
				s.builders[b.ID]++
				return
			}
		}
		g.CmdGather(v, res)
		cnt[best]++
		return
	}
}

func (a *AI) navDrop(g *Game, p *Player, s *aiState, r ResKind, res *Ent, c int32) *Ent {
	m := g.Map
	for k, list := range s.bld {
		if k == BDock || !dropOKFor(p.Civ, k, r) {
			continue
		}
		for _, b := range list {
			if math.Hypot(b.CX()-res.X, b.CY()-res.Y) < 8 && m.landAt(int(b.CX()), int(b.CY())) == c {
				return b
			}
		}
	}
	bk := BMining
	switch r {
	case RWood:
		bk = BLumber
	case RFood:
		bk = BMill
	}
	if ok, _ := g.CanBuildKind(p, bk); !ok || !dropOKFor(p.Civ, bk, r) {
		bk = BMill
		if ok, _ := g.CanBuildKind(p, bk); !ok || !dropOKFor(p.Civ, bk, r) {
			return nil
		}
	}
	if !p.CanAfford(p.BldCost(bk)) {
		return nil
	}
	b := a.navPlace(g, p, bk, int(res.X)-1, int(res.Y)-1, 1, 5, c)
	if b != nil {
		s.bld[bk] = append(s.bld[bk], b)
		s.unbuilt = append(s.unbuilt, b)
	}
	return b
}

func (a *AI) navAwayBuild(g *Game, p *Player, s *aiState, c int32, vs []*Ent) {
	m := g.Map
	if len(vs) < 3 {
		return
	}
	cx, cy := 0.0, 0.0
	for _, v := range vs {
		cx += v.X
		cy += v.Y
	}
	cx, cy = cx/float64(len(vs)), cy/float64(len(vs))
	on := func(k BKind) (built, unbuilt int) {
		for _, b := range s.bld[k] {
			if m.landAt(int(b.CX()), int(b.CY())) == c {
				if b.Built {
					built++
				} else {
					unbuilt++
				}
			}
		}
		return
	}
	builder := func(b *Ent) {
		best, bd := (*Ent)(nil), math.Inf(1)
		for _, v := range vs {
			if v.Ord == OBuild {
				continue
			}
			if d := math.Hypot(v.X-b.CX(), v.Y-b.CY()); d < bd {
				best, bd = v, d
			}
		}
		if best != nil {
			g.CmdBuild(best, b)
			s.builders[b.ID]++
		}
	}

	if tb, tu := on(BTownCenter); tb+tu == 0 && len(vs) >= 6 {
		if ok, _ := g.CanBuildKind(p, BTownCenter); ok && p.CanAfford(p.BldCost(BTownCenter)) {
			x, y := int(cx), int(cy)
			if zobe := g.nearestResF(cx, cy, []NatKind{NGold}, 25, 0, func(e *Ent) bool { return m.landAt(int(e.X), int(e.Y)) == c }); zobe != nil {
				x, y = int(zobe.X), int(zobe.Y)
			}
			if b := a.navPlace(g, p, BTownCenter, x-2, y-2, 4, 10, c); b != nil {
				s.bld[BTownCenter] = append(s.bld[BTownCenter], b)
				for range 3 {
					builder(b)
				}
				return
			}
		}
	}

	if !p.Eco.NoHouses && p.PopCap < p.PopMax && p.PopCap-p.Pop <= 5 {
		if _, hu := on(BHouse); hu < 2 && p.CanAfford(p.BldCost(BHouse)) {
			if b := a.navPlace(g, p, BHouse, int(cx)-1, int(cy)-1, 3, 10, c); b != nil {
				s.bld[BHouse] = append(s.bld[BHouse], b)
				builder(b)
			}
		}
	}
}

func (a *AI) navPlace(g *Game, p *Player, k BKind, cx, cy int, r0, r1 float64, c int32) *Ent {
	sz := bldSize(p.Civ, k)
	for try := 0; try < 60; try++ {
		ang := g.rng.Float64() * 2 * math.Pi
		d := r0 + g.rng.Float64()*(r1-r0) + float64(try)*0.1
		x := cx + int(math.Round(math.Cos(ang)*d))
		y := cy + int(math.Round(math.Sin(ang)*d))
		if !g.CanPlace(p, k, x, y) || g.Map.landAt(x+sz/2, y+sz/2) != c || !a.gapOK(g, x, y, sz) {
			continue
		}
		return g.PlaceOrder(p, k, x, y, nil)
	}
	return nil
}

func (a *AI) navDock(g *Game, p *Player, s *aiState) {
	if len(s.bld[BDock]) > 0 || len(s.vils) < 7 || !a.waterNear(g, s.tc) {
		return
	}
	if ok, _ := g.CanBuildKind(p, BDock); ok && p.CanAfford(p.BldCost(BDock)) {
		a.placeDock(g, p, s)
	}
}

func (a *AI) navShips(g *Game, p *Player, s *aiState) {
	n := a.nav
	m := g.Map
	var ships []*Ent
	for _, e := range g.Kuli {
		if !e.Dead && e.Owner == p.ID && e.T == EUnit && e.U.Int == "h_troop_ferry" {
			ships = append(ships, e)
		}
	}
	for id := range n.jobs {
		if e := g.E(id); e == nil {
			delete(n.jobs, id)
		}
	}

	awayN := 0
	for _, v := range s.vils {
		if c := m.landAt(int(v.X), int(v.Y)); c != 0 && c != n.home {
			awayN++
		}
	}
	riding := 0
	for _, j := range n.jobs {
		if !j.military {
			riding += len(j.riders)
		}
	}
	wantAway := 0
	if n.expo != 0 && g.Time > 90 {
		f := 0.45
		if a.homePoor(g, p, s) {
			f = 0.75
		}
		wantAway = clampi(int(float64(len(s.vils))*f), 4, 45)
	}

	tx, ty, tok := 0.0, 0.0, false
	if a.attacking {
		tx, ty, tok = a.target(g, p, s)
	}
	tcomp := int32(0)
	if tok {
		tcomp = m.landAt(int(tx), int(ty))
	}

	want := 0
	if wantAway > awayN+riding {
		want = 1
	}
	if tok && tcomp != 0 && tcomp != n.home {
		want = 1 + clampi(len(s.mil)/12, 0, 2)
	}
	if len(ships) == 0 && n.on && p.Age >= 1 {
		want = max(want, 1)
	}
	if len(ships) < want {
		for _, d := range s.bld[BDock] {
			if d.Built && len(d.BQueue) < 2 {
				if g.CmdTrain(p, d, 545, false) {
					break
				}
			}
		}
	}
	for _, sh := range ships {
		j := n.jobs[sh.ID]
		if j == nil && sh.In == 0 {
			if tok && tcomp != 0 && g.Time-a.threatT > 10 {
				j = a.navMilJob(g, p, s, sh, tcomp, tx, ty)
			}
			if j == nil && wantAway > awayN+riding {
				j = a.navVilJob(g, p, s, sh, wantAway-awayN-riding)
				if j != nil {
					riding += len(j.riders)
				}
			}
			if j == nil {
				continue
			}
			n.jobs[sh.ID] = j
		}
		a.navStep(g, p, s, sh, j)
	}
}

func (a *AI) homePoor(g *Game, p *Player, s *aiState) bool {
	m := g.Map
	left := 0
	for _, e := range g.Kuli {
		if !e.Dead && e.T == ENature && (e.NK == NGold || e.NK == NStone) && m.landAt(int(e.X), int(e.Y)) == a.nav.home {
			left++
		}
	}
	return left < 8
}

func (a *AI) navVilJob(g *Game, p *Player, s *aiState, sh *Ent, k int) *navJob {
	n := a.nav
	m := g.Map
	k = min(k, g.garrisonCap(sh), 10)
	var riders []int
	taken := map[int]bool{}
	for _, j := range n.jobs {
		for _, id := range j.riders {
			taken[id] = true
		}
	}

	for pass := 0; pass < 3 && len(riders) < k; pass++ {
		for _, v := range s.vils {
			if len(riders) >= k {
				break
			}
			if taken[v.ID] || v.In != 0 || m.landAt(int(v.X), int(v.Y)) != n.home {
				continue
			}
			ok := false
			switch pass {
			case 0:
				ok = v.Ord == OIdle
			case 1:
				ok = (v.Ord == OGather || v.Ord == OReturn) && v.Task == RWood
			case 2:
				if t := g.E(v.Tgt); (v.Ord == OGather || v.Ord == OReturn) && (v.Task == RGold || v.Task == RStone || t != nil && t.T == ENature) {
					ok = true
				}
			}
			if ok {
				riders = append(riders, v.ID)
				taken[v.ID] = true
			}
		}
	}
	if len(riders) < min(3, k) {
		return nil
	}
	j := &navJob{phase: 1, riders: riders, to: n.expo, t: g.Time}

	if !a.navRoute(g, sh, j, n.home, s.tc.CX(), s.tc.CY(), n.expo, s.tc.CX(), s.tc.CY()) {
		return nil
	}
	return j
}

func (a *AI) navMilJob(g *Game, p *Player, s *aiState, sh *Ent, tcomp int32, tx, ty float64) *navJob {
	n := a.nav
	m := g.Map
	taken := map[int]bool{}
	for _, j := range n.jobs {
		for _, id := range j.riders {
			taken[id] = true
		}
	}
	byComp := map[int32][]*Ent{}
	for _, e := range s.mil {
		if e.In != 0 || e.Flies() || e.IsShip() || taken[e.ID] {
			continue
		}
		if !(e.Ord == OIdle || e.Ord == OMove || e.Ord == OAttackMove && (e.Path == nil || e.noPath)) {
			continue
		}
		c := m.landAt(int(e.X), int(e.Y))
		if c == 0 || c == tcomp {
			continue
		}
		byComp[c] = append(byComp[c], e)
	}
	var from int32
	for c, l := range byComp {
		if from == 0 || len(l) > len(byComp[from]) {
			from = c
		}
	}
	list := byComp[from]
	if len(list) < 4 {
		return nil
	}
	cap := g.garrisonCap(sh)
	var riders []int
	cx, cy := 0.0, 0.0
	for _, e := range list {
		if len(riders) >= cap {
			break
		}
		riders = append(riders, e.ID)
		cx += e.X
		cy += e.Y
	}
	cx, cy = cx/float64(len(riders)), cy/float64(len(riders))
	j := &navJob{phase: 1, riders: riders, to: tcomp, t: g.Time, military: true}
	if !a.navRoute(g, sh, j, from, cx, cy, tcomp, tx, ty) {
		return nil
	}
	return j
}

func (a *AI) navRoute(g *Game, sh *Ent, j *navJob, from int32, fx, fy float64, to int32, tx, ty float64) bool {
	m := g.Map

	sea := make([]bool, len(m.T))
	sx, sy := int(sh.X), int(sh.Y)
	if !m.In(sx, sy) || !shipWaterT(m.T[m.I(sx, sy)]) {
		return false
	}
	q := []int{m.I(sx, sy)}
	sea[q[0]] = true
	for k := 0; k < len(q); k++ {
		x, y := q[k]%m.W, q[k]/m.W
		for _, d := range dirs8 {
			nx, ny := x+d[0], y+d[1]
			if m.In(nx, ny) {
				i := m.I(nx, ny)
				if !sea[i] && shipWaterT(m.T[i]) {
					sea[i] = true
					q = append(q, i)
				}
			}
		}
	}
	shore := func(c int32, px, py float64) (Pt, bool) {
		best, bd := Pt{}, math.Inf(1)
		for _, i := range q {
			x, y := i%m.W, i/m.W
			d := math.Hypot(float64(x)+0.5-px, float64(y)+0.5-py)
			if d >= bd || m.Occ[i] != 0 {
				continue
			}
			for _, dd := range dirs8 {
				nx, ny := x+dd[0], y+dd[1]
				if m.Passable(nx, ny, false) && m.landAt(nx, ny) == c {
					best, bd = Pt{x, y}, d
					break
				}
			}
		}
		return best, !math.IsInf(bd, 1)
	}
	pk, ok1 := shore(from, fx, fy)
	dp, ok2 := shore(to, tx, ty)
	if !ok1 || !ok2 {
		return false
	}
	j.px, j.py, j.tx, j.ty = pk.X, pk.Y, dp.X, dp.Y
	return true
}

func (a *AI) navStep(g *Game, p *Player, s *aiState, sh *Ent, j *navJob) {
	n := a.nav
	el := g.Time - j.t

	alive := j.riders[:0]
	for _, id := range j.riders {
		if e := g.E(id); e != nil && (e.In == 0 || e.In == sh.ID) {
			alive = append(alive, id)
		}
	}
	j.riders = alive
	park := func(x, y int) float64 { return math.Hypot(sh.X-float64(x)-0.5, sh.Y-float64(y)-0.5) }
	switch j.phase {
	case 1:
		if len(j.riders) == 0 {
			delete(n.jobs, sh.ID)
			return
		}
		if park(j.px, j.py) < 2.5 || el > 60 && sh.Ord == OIdle {
			j.phase, j.t = 2, g.Time
			for _, id := range j.riders {
				if e := g.E(id); e != nil && e.In == 0 {
					e.LastRes = 0
					g.CmdGarrison(e, sh)
				}
			}
			return
		}
		if sh.Ord != OMove {
			g.CmdMove(sh, float64(j.px)+0.5, float64(j.py)+0.5)
		}
	case 2:
		in := len(sh.Inside)
		if in >= len(j.riders) || el > 45 || in >= g.garrisonCap(sh) {
			if in == 0 {
				delete(n.jobs, sh.ID)
				return
			}

			for _, id := range j.riders {
				if e := g.E(id); e != nil && e.In == 0 && e.Ord == OGarrison {
					e.Ord = OIdle
				}
			}
			j.phase, j.t, j.tries = 3, g.Time, 0
			a.navUnload(g, sh, j)
			return
		}
		for _, id := range j.riders {
			if e := g.E(id); e != nil && e.In == 0 && e.Ord != OGarrison {
				g.CmdGarrison(e, sh)
			}
		}
	case 3:
		if len(sh.Inside) == 0 {
			j.phase, j.t = 4, g.Time
			if s.tc != nil {
				if pk, ok := a.navHomeShore(g, sh); ok {
					g.CmdMove(sh, float64(pk.X)+0.5, float64(pk.Y)+0.5)
				}
			}
			return
		}
		if sh.Ord == OIdle || el > 150 {
			j.tries++
			j.t = g.Time
			if j.tries > 3 {
				g.eject(sh, 0)
				if len(sh.Inside) > 0 {
					delete(n.jobs, sh.ID)
				}
				return
			}
			a.navUnload(g, sh, j)
		}
	case 4:
		if sh.Ord == OIdle || el > 90 {
			delete(n.jobs, sh.ID)
		}
	}
}

func (a *AI) navUnload(g *Game, sh *Ent, j *navJob) {
	x, y := j.tx, j.ty
	if j.tries > 0 {
		x += g.rng.Intn(9) - 4
		y += g.rng.Intn(9) - 4
	}
	sh.Ord, sh.Path = OUnload, nil
	sh.TgtX, sh.TgtY = float64(x)+0.5, float64(y)+0.5
	if g.Map.Passable(x, y, true) {
		g.pathTo(sh, float64(x)+0.5, float64(y)+0.5)
	} else {
		g.CmdUnload(sh, float64(x)+0.5, float64(y)+0.5)
	}
}

func (a *AI) navHomeShore(g *Game, sh *Ent) (Pt, bool) {
	m := g.Map
	tc := g.townCenter(sh.Owner)
	if tc == nil {
		return Pt{}, false
	}
	cx, cy := int(tc.CX()), int(tc.CY())
	for _, d := range g.Kuli {
		if !d.Dead && d.Owner == sh.Owner && d.T == EBuilding && d.BK == BDock {
			cx, cy = int(d.CX()), int(d.CY())
			break
		}
	}
	for r := 1; r < 30; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if abs(dx) != r && abs(dy) != r {
					continue
				}
				if m.Passable(cx+dx, cy+dy, true) {
					return Pt{cx + dx, cy + dy}, true
				}
			}
		}
	}
	return Pt{}, false
}

func (a *AI) navPlaceAway(g *Game, p *Player, k BKind) *Ent {
	n := a.nav
	if n == nil || !n.on || n.expo == 0 || isFarmK(k) || bdefs[k].Water || k == BWonder {
		return nil
	}
	m := g.Map
	var vs []*Ent
	cx, cy := 0.0, 0.0
	for _, e := range g.Kuli {
		if !e.Dead && e.Owner == p.ID && e.In == 0 && e.IsVillager() && m.landAt(int(e.X), int(e.Y)) == n.expo {
			vs = append(vs, e)
			cx += e.X
			cy += e.Y
		}
	}
	if len(vs) < 3 {
		return nil
	}
	cx, cy = cx/float64(len(vs)), cy/float64(len(vs))
	for _, e := range g.Kuli {
		if !e.Dead && e.Owner == p.ID && e.T == EBuilding && e.BK == BTownCenter && m.landAt(int(e.CX()), int(e.CY())) == n.expo {
			cx, cy = e.CX(), e.CY()
			break
		}
	}
	sz := bldSize(p.Civ, k)
	b := a.navPlace(g, p, k, int(cx)-sz/2, int(cy)-sz/2, 5, 15, n.expo)
	if b == nil {
		return nil
	}
	var best *Ent
	bd := math.Inf(1)
	for _, v := range vs {
		if v.Ord == OBuild {
			continue
		}
		if d := math.Hypot(v.X-b.CX(), v.Y-b.CY()); d < bd {
			best, bd = v, d
		}
	}
	if best != nil {
		g.CmdBuild(best, b)
	}
	return b
}

func (a *AI) navFarm(g *Game, p *Player, s *aiState, v *Ent, c int32) bool {
	m := g.Map
	fk := farmKindOf(p)
	for _, f := range s.bld[fk] {
		if f.Built && f.FoodLeft > 0 && m.landAt(int(f.CX()), int(f.CY())) == c && g.fieldFree(f, v) {
			g.CmdGather(v, f)
			return true
		}
	}
	if !p.CanAfford(p.BldCost(fk)) {
		return false
	}
	for _, k := range []BKind{BTownCenter, BMill} {
		for _, b := range s.bld[k] {
			if b.Built && m.landAt(int(b.CX()), int(b.CY())) == c {
				sz := bldSize(p.Civ, fk)
				for try := 0; try < 40; try++ {
					ang := g.rng.Float64() * 2 * math.Pi
					d := 2 + g.rng.Float64()*7 + float64(try)*0.1
					x := int(b.CX()) - sz/2 + int(math.Round(math.Cos(ang)*d))
					y := int(b.CY()) - sz/2 + int(math.Round(math.Sin(ang)*d))
					if g.CanPlace(p, fk, x, y) && m.landAt(x+sz/2, y+sz/2) == c && a.farmGapOK(g, x, y, sz) {
						if f := g.PlaceOrder(p, fk, x, y, []*Ent{v}); f != nil {
							s.bld[fk] = append(s.bld[fk], f)
							return true
						}
						return false
					}
				}
			}
		}
	}
	return false
}
