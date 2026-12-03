package main

import "math"

func groundSiege58(e *Ent) bool {
	if e == nil || e.T != EUnit || e.U == nil {
		return false
	}
	switch e.U.Int {
	case "stone_engine", "heavy_stone_engine", "siege_stone_engine", "A_rock_hurler", "A_great_rock_hurler", "A_siege_rock_hurler", "counterweight_engine_2", "counterweight_engine", "pull_rope_engine":
		return true
	}
	return false
}

func (g *Game) CmdAttackGround58(e *Ent, x, y float64) bool {
	if !groundSiege58(e) || !e.Alive() || e.In != 0 || math.IsNaN(x) || math.IsNaN(y) || math.IsInf(x, 0) || math.IsInf(y, 0) || !g.Map.In(int(math.Floor(x)), int(math.Floor(y))) {
		return false
	}
	e.Ord, e.Tgt, e.TgtX, e.TgtY, e.Path, e.AutoTgt = OAttackGround, 0, x, y, nil, false
	return true
}

func (g *Game) attackGroundStep58(e *Ent, dt float64) {
	if !groundSiege58(e) {
		e.Ord = OIdle
		return
	}
	x, y := e.TgtX, e.TgtY
	d := math.Hypot(x-e.X, y-e.Y)
	target := &Ent{T: ENature, NK: NStump, X: x, Y: y, HP: 1}
	if d > e.St.Rng+.05 {
		if isTreb(e) && !g.trebStep(e, dt, true) {
			return
		}
		g.chase(e, target, dt)
		return
	}
	if d < e.St.MinR {
		if isTreb(e) && !g.trebStep(e, dt, true) {
			return
		}
		dx, dy := e.X-x, e.Y-y
		if d < .01 {
			dx, dy, d = 1, 0, 1
		}
		if e.Path == nil {
			g.pathTo(e, e.X+dx/d*(e.St.MinR+1-d), e.Y+dy/d*(e.St.MinR+1-d))
		}
		g.moveAlong(e, dt)
		return
	}
	if isTreb(e) && !g.trebStep(e, dt, false) {
		return
	}
	e.Path = nil
	g.face(e, target)
	e.Anim = 2
	if e.Cool > 0 {
		return
	}
	e.Cool, e.AnimT = e.St.Reload, 0
	// 목표 좌표에 쏘는 돌은 고정 지점에 착탄한다. 엔티티 자동 추적과 분리한다.
	st := *e.St
	st.Acc = 100
	g.launch(e.Owner, e.ID, &st, e.X, e.Y, .5, target, 1, math.Max(.75, e.St.Blast))
	shot := g.Proj[len(g.Proj)-1]
	shot.Ground58, shot.Miss, shot.Tgt = true, false, 0
	shot.TX, shot.TY = x, y
	g.snd(shootSnd(e.U, 1), e.X, e.Y, e.Owner)
}

func (g *Game) groundImpact58(p *Projectile) {
	r := p.Splash
	g.snd(sImpact, p.TX, p.TY, p.Owner)
	g.FX = append(g.FX, &FX{X: p.TX, Y: p.TY, Dur: .6, Kind: 1})
	// 자연물은 군사용 공간 격자에서 제외하므로 점유 타일만 국소적으로 조회한다.
	for y := int(math.Floor(p.TY - r)); y <= int(math.Floor(p.TY+r)); y++ {
		for x := int(math.Floor(p.TX - r)); x <= int(math.Floor(p.TX+r)); x++ {
			if !g.Map.In(x, y) {
				continue
			}
			i := g.Map.I(x, y)
			tree := g.byID[int(g.Map.Occ[i])]
			if tree == nil || !tree.Alive() || tree.T != ENature || tree.NK != NTree || math.Hypot(tree.X-p.TX, tree.Y-p.TY) > r {
				continue
			}
			// 1회 착탄으로 파괴. 장식 그루터기는 자원·충돌·건설 점유가 없다.
			tree.NK, tree.Amount, tree.Size, tree.HP, tree.Sel = NStump, 0, 0, 1, false
			g.Map.Occ[i] = 0
			g.Map.T[i] = TGrass2
			g.dirty = true
		}
	}
	if g.S.Treaty > g.Time {
		return
	}
	g.near(p.TX, p.TY, r+4, func(o *Ent) bool {
		if !o.Alive() || o.T == ENature || o.In != 0 || o.Owner == p.Owner {
			return false
		}
		x0, y0, x1, y1 := bounds(o)
		x, y := math.Max(x0, math.Min(x1, p.TX)), math.Max(y0, math.Min(y1, p.TY))
		if math.Hypot(x-p.TX, y-p.TY) <= r {
			g.dealDamage(p.Owner, p.Src, p.St, o, .6)
		}
		return false
	})
}

func stumpMesh58(variant int) *Mesh {
	m := NewMesh()
	m.SetMat(MatBark)
	r := .13 + float64(variant%3)*.025
	m.Cylinder(0, 0, 0, .17, r, 9, hexc(0x5b3e27))
	m.SetMat(MatPlank)
	m.Cylinder(0, 0, .17, .012, r*.92, 9, hexc(0xc79b62))
	m.SetMat(MatBark)
	for i := 0; i < 5; i++ {
		a := float64(i)*math.Pi*2/5 + float64(variant)
		m.Rod(v3(math.Cos(a)*r*.5, math.Sin(a)*r*.5, .09), v3(math.Cos(a)*r*1.8, math.Sin(a)*r*1.8, .01), .045, .012, 5, hexc(0x5b3e27))
	}
	return m
}

func (g *Game) clearStumps58(x, y, w, h int) {
	for _, e := range g.Ents {
		if !e.Dead && e.T == ENature && e.NK == NStump && e.X >= float64(x) && e.X < float64(x+w) && e.Y >= float64(y) && e.Y < float64(y+h) {
			e.Dead = true
			g.dirty = true
		}
	}
}
