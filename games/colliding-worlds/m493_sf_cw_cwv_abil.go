package main

import "math"

func init() {
	sfAbCustom["cwv_mc"] = rayAbMC
	sfAbCustom["cwv_capture"] = rayAbCapture
	sfAbCustom["cwv_repair"] = rayAbRepair
	sfAbCustom["cwv_toxin"] = rayAbToxin
	sfAbCustom["cwv_mm_control"] = rayAbMMControl
	sfAbCustom["cwv_bld_control"] = rayAbBldControl
	sfAbCustom["cwv_drain_power"] = rayAbDrainPower
	sfAbCustom["cwv_drain_ore"] = rayAbDrainOre
	sfAbCustom["cwv_deploy_miner"] = rayAbDeployMiner
	sfAbCustom["cwv_deploy_loru"] = rayAbDeployLORU
	sfAbCustomAI["cwv_mc"] = rayAIMC
	sfAbCustomAI["cwv_capture"] = rayAICapture
	sfAbCustomAI["cwv_repair"] = rayAIRepair
	sfAbCustomAI["cwv_toxin"] = rayAIToxin
	sfAbCustomAI["cwv_mm_control"] = rayAIMM
	sfAbCustomAI["cwv_bld_control"] = rayAICapture
	sfAbCustomAI["cwv_drain_power"] = rayAIDrain
	sfAbCustomAI["cwv_drain_ore"] = rayAIDrain
	sfAbCustomAI["cwv_deploy_miner"] = rayAIDeployMiner
	sfTickHooks = append(sfTickHooks, rayTick)
	prevG := sfGarrisonRule
	sfGarrisonRule = func(g *Game, u, b *Ent) (int, bool) {
		if n, ok := rayGarrison(g, u, b); ok {
			return n, true
		}
		return prevG(g, u, b)
	}
	supSkyMesh["cwv_overseer"] = rayDomSky
	supSkyMesh["cwv_patote"] = rayMutSky
}

func rayIsMine(g *Game, owner int) bool {
	if owner < 0 || owner >= len(g.P) {
		return false
	}
	f := sfOf(g.P[owner].Civ)
	return f != nil && f.Key == "cw_vampires"
}

func rayBldAt(g *Game, x, y, rad float64, ok func(b *Ent) bool) *Ent {
	var best *Ent
	bd := math.Inf(1)
	g.near(x, y, rad+3, func(o *Ent) bool {
		if o.T != EBuilding || o.Dead || o.Owner < 0 || !ok(o) {
			return false
		}
		d := math.Max(0, math.Hypot(o.CX()-x, o.CY()-y)-float64(o.fw())*0.5)
		if d <= rad && d < bd {
			best, bd = o, d
		}
		return false
	})
	return best
}

func rayTakeBuilding(g *Game, b *Ent, to int, col RGB, text string) {
	old := b.Owner
	if len(b.Inside) > 0 {
		g.eject(b, 0)
	}
	b.BQueue = nil
	g.convertOwner(b, to)
	g.dirty = true
	g.FX = append(g.FX, &FX{X: b.CX(), Y: b.CY(), Z: 1.5, Dur: 1.6, Kind: 2, Text: text, Col: g.P[to].Color})
	g.FX = append(g.FX, &FX{X: b.CX(), Y: b.CY(), Dur: 0.9, Kind: 5, Col: col})
	g.abFXAdd(afxBeve, b.CX(), b.CY(), b.CX(), b.CY(), float64(b.fw())*0.6, col, 0.9)
	g.snd(sConvert, b.CX(), b.CY(), to)
	if old == g.Human {
		g.msg("건물을 빼앗겼습니다!", hexc(0xff8080))
	}
}

func rayAbCapture(g *Game, e *Ent, a *SFAbility, x, y float64, _ *Ent) bool {
	p := g.P[e.Owner]
	b := rayBldAt(g, x, y, a.Radius+0.6, func(o *Ent) bool { return p.Enemy(o.Owner) && o.Built && o.BK != BWall && o.BK != BGate })
	if b == nil {
		if e.Owner == g.Human {
			g.msg("점령할 적 건물이 없습니다.", hexc(0xff9070))
		}
		return false
	}
	rayTakeBuilding(g, b, e.Owner, rayMind, "점령")
	g.removeQuiet(e)
	return true
}

func rayAbBldControl(g *Game, e *Ent, a *SFAbility, x, y float64, _ *Ent) bool {
	p := g.P[e.Owner]
	b := rayBldAt(g, x, y, a.Radius+0.6, func(o *Ent) bool {
		return p.Enemy(o.Owner) && o.Built && o.BK != BWall && o.BK != BGate && o.BK != BWonder
	})
	if b == nil {
		if e.Owner == g.Human {
			g.msg("지배할 적 건물이 없습니다.", hexc(0xff9070))
		}
		return false
	}
	ctl := rayCtlOf(g)
	for _, k := range rayAlive(g, e.Owner, ctl[e.ID]) {
		if u := g.E(k.id); u != nil && k.from >= 0 && k.from < len(g.P) && !g.P[k.from].Defeated {
			zraV17St(g, u).Controller = 0
			g.abSetOwner(u, k.from)
		}
	}
	from := b.Owner
	g.abFXAdd(afxBeam, e.X, e.Y, b.CX(), b.CY(), 0, rayMind, 0.8)
	rayTakeBuilding(g, b, e.Owner, rayMind, "정신 지배")
	zraV17St(g, b).Controller, zraV17St(g, b).ControlFrom = e.ID, from
	ctl[e.ID] = []rayCtl{{b.ID, from}}
	return true
}

func rayAbRepair(g *Game, e *Ent, a *SFAbility, x, y float64, _ *Ent) bool {
	b := rayBldAt(g, x, y, a.Radius+0.6, func(o *Ent) bool { return g.Allied(e.Owner, o.Owner) && o.Built && o.HP < o.St.HP })
	if b == nil {
		if e.Owner == g.Human {
			g.msg("고칠 건물이 없습니다.", hexc(0xff9070))
		}
		return false
	}
	b.HP = math.Min(b.St.HP, b.HP+b.St.HP*a.Dmg)
	g.FX = append(g.FX, &FX{X: b.CX(), Y: b.CY(), Dur: 0.8, Kind: 5, Col: a.Col})
	g.snd(sChime, b.CX(), b.CY(), e.Owner)
	return true
}

func rayAbToxin(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if t == nil {
		return false
	}
	g.abFXAdd(afxBeam, e.X, e.Y, t.X, t.Y, 0, a.Col, 0.5)
	g.abHurt(e.Owner, e.ID, t, a.Dmg)
	g.ab.fields = append(g.ab.fields, &abField{Owner: e.Owner, Caster: e.ID, Key: "cwv_toxin_cloud", X: t.X, Y: t.Y, Rad: a.Radius,
		DPS: 14, Spd: 0.8, Only: OnlyBio, T0: g.Time, T1: g.Time + 6, Col: a.Col})
	g.abFXAdd(afxBeve, t.X, t.Y, t.X, t.Y, a.Radius, a.Col, 1.2)
	g.snd(sPlasma, t.X, t.Y, e.Owner)
	return true
}

type rayCtl struct{ id, from int }

var (
	rayCtlBy   = map[*Game]map[int][]rayCtl{}
	raySupSeen = map[*SupFX]bool{}
	raySpin    = map[*Game]map[int]float64{}
	rayKnown   = map[*Game]map[int]bool{}
	rayTickT   = map[*Game]float64{}
	rayPopAdd  = map[*Player]int{}
)

func rayCtlOf(g *Game) map[int][]rayCtl {
	m := rayCtlBy[g]
	if m == nil {
		if len(rayCtlBy) > 8 {
			rayCtlBy, raySpin, rayKnown, rayTickT = map[*Game]map[int][]rayCtl{}, map[*Game]map[int]float64{}, map[*Game]map[int]bool{}, map[*Game]float64{}
		}
		m = map[int][]rayCtl{}
		for _, u := range g.Kuli {
			if u.Ab != nil && u.Ab.ZRA != nil && u.Ab.ZRA.Controller != 0 {
				r := u.Ab.ZRA
				m[r.Controller] = append(m[r.Controller], rayCtl{u.ID, r.ControlFrom})
			}
		}
		rayCtlBy[g] = m
	}
	return m
}

func rayAlive(g *Game, owner int, l []rayCtl) []rayCtl {
	k := l[:0]
	for _, c := range l {
		if u := g.E(c.id); u != nil && !u.Dead && u.Owner == owner {
			k = append(k, c)
		}
	}
	return k
}

func rayAbMC(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if t == nil || abBig(t) {
		return false
	}
	ctl := rayCtlOf(g)
	for _, k := range rayAlive(g, e.Owner, ctl[e.ID]) {
		if u := g.E(k.id); u != nil && k.from >= 0 && k.from < len(g.P) && !g.P[k.from].Defeated {
			zraV17St(g, u).Controller = 0
			g.abSetOwner(u, k.from)
			g.FX = append(g.FX, &FX{X: u.X, Y: u.Y, Z: 1, Dur: 1.2, Kind: 2, Text: "지배 해제", Col: g.P[k.from].Color})
		}
	}
	from := t.Owner
	g.abFXAdd(afxBeam, e.X, e.Y, t.X, t.Y, 0, a.Col, 0.6)
	g.abTakeOver(e, t, 0, a.Col)
	zraV17St(g, t).Controller, zraV17St(g, t).ControlFrom = e.ID, from
	ctl[e.ID] = []rayCtl{{t.ID, from}}
	return true
}

func rayAbMMControl(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if t == nil || abBig(t) {
		return false
	}
	ctl := rayCtlOf(g)
	from := t.Owner
	g.abFXAdd(afxBeam, e.X, e.Y, t.X, t.Y, 0, a.Col, 0.6)
	g.abTakeOver(e, t, 0, a.Col)
	zraV17St(g, t).Controller, zraV17St(g, t).ControlFrom = e.ID, from
	ctl[e.ID] = append(rayAlive(g, e.Owner, ctl[e.ID]), rayCtl{t.ID, from})
	if n := len(ctl[e.ID]); n > a.Count && e.Owner == g.Human {
		g.msg("지배 장치 과부하!", hexc(0xffa060))
	}
	return true
}

func rayAbDrainPower(g *Game, e *Ent, a *SFAbility, x, y float64, _ *Ent) bool {
	p := g.P[e.Owner]
	b := rayBldAt(g, x, y, a.Radius, func(o *Ent) bool { return p.Enemy(o.Owner) && o.Built })
	if b == nil {
		if e.Owner == g.Human {
			g.msg("흡수할 적 건물이 없습니다.", hexc(0xff9070))
		}
		return false
	}
	stop := func(o *Ent) {
		o.StunT = math.Max(o.StunT, g.Time+a.Dur)
		g.abFXAdd(afxPulse, o.CX(), o.CY(), o.CX(), o.CY(), 0.8, a.Col, 1)
	}
	stop(b)
	if b.BK == BHouse {
		for _, o := range g.Kuli {
			if o.T == EBuilding && !o.Dead && o.Owner == b.Owner && (sfBldShoots(o.BK) || o.BK == BTower || o.BK == BCastle) &&
				math.Hypot(o.CX()-b.CX(), o.CY()-b.CY()) < 16 {
				stop(o)
			}
		}
		if b.Owner == g.Human {
			g.msg("전력이 끊겼습니다! 방어 시설이 멈춥니다.", hexc(0xff8080))
		}
	}
	g.abFXAdd(afxBeam, e.X, e.Y, b.CX(), b.CY(), 0, a.Col, 1.2)
	g.snd(sLaserH, b.CX(), b.CY(), e.Owner)
	return true
}

func rayAbDrainOre(g *Game, e *Ent, a *SFAbility, x, y float64, _ *Ent) bool {
	p := g.P[e.Owner]
	b := rayBldAt(g, x, y, a.Radius, func(o *Ent) bool {
		return p.Enemy(o.Owner) && o.Built && (o.BK == BTownCenter || o.BK == BMining || o.BK == BMill || o.BK == BLumber)
	})
	if b == nil {
		if e.Owner == g.Human {
			g.msg("자원을 흡수할 적 건물(본부·하차 건물)이 없습니다.", hexc(0xff9070))
		}
		return false
	}
	q := g.P[b.Owner]
	left := a.Dmg
	for _, r := range []int{2, 3, 0, 1} {
		take := math.Min(left, math.Max(0, q.Res[r]))
		q.Res[r] -= take
		p.Res[r] += take
		left -= take
		if left <= 0 {
			break
		}
	}
	g.abFXAdd(afxBeam, b.CX(), b.CY(), e.X, e.Y, 0, a.Col, 1.2)
	g.FX = append(g.FX, &FX{X: e.X, Y: e.Y, Z: 1.5, Dur: 1.4, Kind: 2, Text: "자원 탈취", Col: a.Col})
	g.snd(sChime, e.X, e.Y, e.Owner)
	return true
}

func rayDeploy(g *Game, e *Ent, k BKind) *Ent {
	p := g.P[e.Owner]
	s := bldSize(p.Civ, k)
	bx, by := int(e.X)-s/2, int(e.Y)-s/2
	var offs [][2]int
	for r := 0; r <= 3; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if max(abs(dx), abs(dy)) == r {
					offs = append(offs, [2]int{dx, dy})
				}
			}
		}
	}
	for _, d := range offs {
		if g.CanPlace(p, k, bx+d[0], by+d[1]) {
			x, y := bx+d[0], by+d[1]
			g.removeQuiet(e)
			b := g.PlaceBuilding(e.Owner, k, x, y, true)
			g.FX = append(g.FX, &FX{X: b.CX(), Y: b.CY(), Dur: 0.9, Kind: 5, Col: rayMind})
			g.snd(sChime, b.CX(), b.CY(), e.Owner)
			return b
		}
	}
	if e.Owner == g.Human {
		g.msg("여기에는 전개할 수 없습니다.", hexc(0xff9070))
	}
	return nil
}

func rayAbDeployMiner(g *Game, e *Ent, a *SFAbility, x, y float64, _ *Ent) bool {
	owner := e.Owner
	f := sfOf(g.P[owner].Civ)
	b := rayDeploy(g, e, BMining)
	if b == nil {
		return false
	}
	if f != nil {
		if sid := f.ID("cwv_slave"); sid != 0 {
			for i := 0; i < a.Count; i++ {
				if fx, fy, ok := g.Map.FreeNear(int(b.CX())+2, int(b.CY())+1, false); ok {
					g.SpawnUnit(owner, sid, float64(fx)+0.5, float64(fy)+0.5)
				}
			}
		}
	}
	return true
}

func rayAbDeployLORU(g *Game, e *Ent, _ *SFAbility, x, y float64, _ *Ent) bool {
	return rayDeploy(g, e, BTownCenter) != nil
}

func rayNearEnemyBld(g *Game, p *Player, e *Ent, r float64, ok func(b *Ent) bool) *Ent {
	return rayBldAt(g, e.X, e.Y, r, func(o *Ent) bool { return p.Enemy(o.Owner) && o.Built && g.VisibleTo(p, o) && ok(o) })
}

func rayAICapture(a *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
	b := rayNearEnemyBld(g, p, e, 6, func(o *Ent) bool { return o.BK != BWall && o.BK != BGate && o.BK != BWonder })
	return b != nil && g.CmdAbility(e, ab.Key, b.CX(), b.CY(), nil)
}

func rayAIRepair(a *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
	b := rayBldAt(g, e.X, e.Y, 8, func(o *Ent) bool { return o.Owner == p.ID && o.Built && o.HP < o.St.HP*0.5 })
	return b != nil && g.CmdAbility(e, ab.Key, b.CX(), b.CY(), nil)
}

func rayAIToxin(a *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
	var best *Ent
	bn := 0
	g.near(e.X, e.Y, ab.Range, func(o *Ent) bool {
		if g.abValidTarget(e, ab, o) && math.Hypot(o.X-e.X, o.Y-e.Y) <= ab.Range {
			n := 0
			g.near(o.X, o.Y, ab.Radius, func(q *Ent) bool {
				if q.T == EUnit && !q.Dead && p.Enemy(q.Owner) && abOnlyOK(OnlyBio, q) {
					n++
				}
				return false
			})
			if n > bn {
				best, bn = o, n
			}
		}
		return false
	})
	return best != nil && g.CmdAbility(e, ab.Key, 0, 0, best)
}

func rayAIMC(a *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
	if len(rayAlive(g, e.Owner, rayCtlOf(g)[e.ID])) > 0 {
		return false
	}
	return rayAIMM(a, g, p, e, ab)
}

func rayAIMM(a *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
	if ab.Key == "cwv_mm_control" && len(rayAlive(g, e.Owner, rayCtlOf(g)[e.ID])) >= ab.Count {
		return false
	}
	var best *Ent
	bv := 0.0
	g.near(e.X, e.Y, ab.Range+1, func(o *Ent) bool {
		if g.abValidTarget(e, ab, o) && !abBig(o) {
			if v := o.St.HP + o.U.Cost.W + o.U.Cost.G; v > bv {
				best, bv = o, v
			}
		}
		return false
	})
	return best != nil && g.CmdAbility(e, ab.Key, 0, 0, best)
}

func rayAIDrain(a *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
	b := rayNearEnemyBld(g, p, e, 7, func(o *Ent) bool {
		if ab.Key == "cwv_drain_ore" {
			return o.BK == BTownCenter || o.BK == BMining
		}
		return o.BK == BHouse || sfBldShoots(o.BK)
	})
	return b != nil && g.CmdAbility(e, ab.Key, b.CX(), b.CY(), nil)
}

func rayAIDeployMiner(a *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
	near := false
	for _, o := range g.Kuli {
		if o.T == EBuilding && !o.Dead && o.Owner == p.ID && (o.BK == BMining || o.BK == BTownCenter) && math.Hypot(o.CX()-e.X, o.CY()-e.Y) < 9 {
			near = true
			break
		}
	}
	if near {
		return false
	}
	res := 0
	g.near(e.X, e.Y, 5, func(o *Ent) bool {
		if o.T == ENature && (o.ResK == RGold || o.ResK == RStone) && o.Amount > 0 {
			res++
		}
		return false
	})
	return res >= 3 && g.CmdAbility(e, ab.Key, e.X, e.Y, nil)
}

func rayTick(g *Game, dt float64) {
	any := false
	for _, p := range g.P {
		if rayIsMine(g, p.ID) {
			any = true
		}
	}
	if !any {
		return
	}
	rayShotTick(g)
	raySuperTick(g)
	raySpinTick(g, dt)
	rayTickT[g] += dt
	if rayTickT[g] < 0.5 {
		return
	}
	step := rayTickT[g]
	rayTickT[g] = 0
	rayConvertTick(g)
	rayControlTick(g, step)
	rayBuildingTick(g, step)
	rayCloneTick(g)
}

func raySuperTick(g *Game) {
	live := map[*SupFX]bool{}
	for _, f := range g.Sup {
		if f.Kind != SupSky || (f.Sky != "cwv_reveal" && f.Sky != "cwv_patote" && f.Sky != "cwv_overseer") {
			continue
		}
		live[f] = true
		if raySupSeen[f] {
			continue
		}
		var s *SFSuper
		for i, q := range sfSupers(g.P[f.Owner]) {
			if q.Sky == f.Sky {
				s = &sfSupers(g.P[f.Owner])[i]
			}
		}
		if s == nil {
			raySupSeen[f] = true
			continue
		}
		if g.Time < f.T0+s.Delay {
			continue
		}
		raySupSeen[f] = true
		switch f.Sky {
		case "cwv_reveal":
			g.ab.reveals = append(g.ab.reveals, abReveal{Owner: f.Owner, X: f.X, Y: f.Y, Rad: s.Radius, T1: g.Time + s.Dur})
			g.abFXAdd(afxBeve, f.X, f.Y, f.X, f.Y, s.Radius, s.Col, 1.4)
			g.ab.detT = 0
			g.abMarkVisible(f.Owner, f.X, f.Y, s.Radius)
			g.snd(sChime, f.X, f.Y, f.Owner)
		case "cwv_patote":
			rayMutate(g, f.Owner, f.X, f.Y, s.Radius, s.Col)
		case "cwv_overseer":
			rayDominate(g, f.Owner, f.X, f.Y, s.Radius, s.Col)
		}
	}
	for f := range raySupSeen {
		if !live[f] {
			delete(raySupSeen, f)
		}
	}
}

func rayMutate(g *Game, owner int, x, y, rad float64, col RGB) {
	p := g.P[owner]
	f := sfOf(p.Civ)
	if f == nil {
		return
	}
	bid := f.ID("cwv_vivani")
	var vic []*Ent
	for _, o := range g.Kuli {
		if o.T == EUnit && !o.Dead && o.In == 0 && o.Owner >= 0 && p.Enemy(o.Owner) && !abBig(o) && !abMech(o) && !o.IsHerd() &&
			math.Hypot(o.X-x, o.Y-y) <= rad {
			vic = append(vic, o)
		}
	}
	for _, o := range vic {
		ox, oy := o.X, o.Y
		g.kill(o, owner)
		if b := g.SpawnUnit(owner, bid, ox, oy); b != nil {
			g.FX = append(g.FX, &FX{X: ox, Y: oy, Dur: 0.9, Kind: 5, Col: col})
		}
	}
	g.abFXAdd(afxBeve, x, y, x, y, rad, col, 1.5)
	g.FX = append(g.FX, &FX{X: x, Y: y, Dur: 1.2, Kind: 4, Col: col})
	g.snd(sPlasma, x, y, owner)
}

func rayDominate(g *Game, owner int, x, y, rad float64, col RGB) {
	p := g.P[owner]
	var units, blds []*Ent
	for _, o := range g.Kuli {
		if o.Dead || o.Owner < 0 || o.In != 0 || !p.Enemy(o.Owner) {
			continue
		}
		switch o.T {
		case EUnit:
			if math.Hypot(o.X-x, o.Y-y) <= rad && !o.IsHerd() {
				units = append(units, o)
			}
		case EBuilding:
			if math.Hypot(o.CX()-x, o.CY()-y)-float64(o.fw())*0.35 <= rad {
				blds = append(blds, o)
			}
		}
	}
	src := &Ent{Owner: owner}
	for _, o := range units {
		if abBig(o) {
			g.abHurt(owner, 0, o, o.St.HP*0.4)
			continue
		}
		g.abTakeOver(src, o, 0, col)
	}
	for _, b := range blds {
		g.abHurt(owner, 0, b, b.St.HP*0.45)
	}
	g.abFXAdd(afxBeve, x, y, x, y, rad, col, 2)
	g.abFXAdd(afxBeve, x, y, x, y, rad*0.6, hexc(0xffa0ff), 1.4)
	g.FX = append(g.FX, &FX{X: x, Y: y, Dur: 1.6, Kind: 4, Col: col})
	g.addScorch(x, y, rad*0.7)
	g.snd(sExplode, x, y, owner)
}

func raySpinTick(g *Game, dt float64) {
	sp := raySpin[g]
	if sp == nil {
		sp = map[int]float64{}
		raySpin[g] = sp
	}
	for _, e := range g.Kuli {
		if e.Dead || !rayIsMine(g, e.Owner) {
			continue
		}
		gat := e.T == EBuilding && e.BK == BDefAir && e.Built
		if e.T == EUnit {
			if su := sfUnitByID[e.U.ID]; su != nil && su.Key == "cwv_kusodom" {
				gat = true
			}
		}
		if !gat {
			continue
		}
		v := sp[e.ID]
		if e.T == EBuilding && e.Cool > 0 || e.Tgt != 0 && e.Ord == OAttack && g.E(e.Tgt) != nil {
			v = math.Min(4, v+dt)
		} else {
			v = math.Max(0, v-dt*2)
		}
		sp[e.ID] = v
		if v > 0 {
			s := g.abSt(e)
			s.AtkT, s.AtkMul = g.Time+dt+0.05, 1+0.2*v
		}
	}
}

func rayConvertTick(g *Game) {
	for _, e := range g.Kuli {
		if e.T != EUnit || e.Dead || e.Ord != OConvert || !rayIsMine(g, e.Owner) {
			continue
		}
		key := ""
		for _, a := range abList(e) {
			if a.Key == "cwv_mc" || a.Key == "cwv_mm_control" {
				key = a.Key
			}
		}
		if key == "" {
			continue
		}
		t := g.E(e.Tgt)
		e.Ord, e.Tgt, e.ConvT = OIdle, 0, 0
		if t != nil && !t.Dead {
			if !g.CmdAbility(e, key, 0, 0, t) {
				g.CmdMove(e, t.X, t.Y)
			}
		}
	}
}

func rayControlTick(g *Game, dt float64) {
	ctl := rayCtlOf(g)
	for id, l := range ctl {
		c := g.E(id)
		if c == nil || c.Dead {
			for _, k := range l {
				if u := g.E(k.id); u != nil && !u.Dead && k.from >= 0 && k.from < len(g.P) && !g.P[k.from].Defeated && u.Owner != k.from {
					zraV17St(g, u).Controller = 0
					g.abSetOwner(u, k.from)
					g.FX = append(g.FX, &FX{X: u.X, Y: u.Y, Z: 1, Dur: 1.2, Kind: 2, Text: "지배 해제", Col: g.P[k.from].Color})
				}
			}
			delete(ctl, id)
			continue
		}
		ctl[id] = rayAlive(g, c.Owner, l)
		if c.T == EUnit && len(ctl[id]) > 3 {
			g.abHurt(c.Owner, 0, c, c.St.HP*0.03*dt*float64(len(ctl[id])-3))
			if int(g.Time) != int(g.Time-dt) {
				g.abFXAdd(afxPulse, c.X, c.Y, c.X, c.Y, 0.9, hexc(0xffa060), 0.6)
			}
		}
	}
	for _, b := range g.Kuli {
		if b.T != EBuilding || b.Dead || !b.Built || b.BK != BDefInf || b.StunT > g.Time || !rayIsMine(g, b.Owner) {
			continue
		}
		l := rayAlive(g, b.Owner, ctl[b.ID])
		ctl[b.ID] = l
		if len(l) >= 3 {
			continue
		}
		p := g.P[b.Owner]
		var best *Ent
		bd := 6.0
		g.near(b.CX(), b.CY(), bd+1, func(o *Ent) bool {
			if o.T == EUnit && !o.Dead && o.In == 0 && o.Owner >= 0 && p.Enemy(o.Owner) && !abBig(o) && !o.IsHerd() && g.VisibleTo(p, o) && !g.abHidden(p, o) {
				if d := math.Hypot(o.X-b.CX(), o.Y-b.CY()); d < bd {
					best, bd = o, d
				}
			}
			return false
		})
		if best == nil {
			continue
		}
		s := g.abSt(b)
		if s.Cool == nil {
			s.Cool = map[string]float64{}
		}
		if s.Cool["cwv_tower"] > g.Time {
			continue
		}
		s.Cool["cwv_tower"] = g.Time + 4
		from := best.Owner
		g.abFXAdd(afxBeam, b.CX(), b.CY(), best.X, best.Y, 0, rayMind, 0.7)
		g.abTakeOver(b, best, 0, rayMind)
		zraV17St(g, best).Controller, zraV17St(g, best).ControlFrom = b.ID, from
		ctl[b.ID] = append(l, rayCtl{best.ID, from})
	}
}

func rayGarrison(g *Game, u, b *Ent) (int, bool) {
	if b != nil && b.T == EBuilding && b.BK == BDefVeh && rayIsMine(g, b.Owner) {
		if u == nil {
			return 1, true
		}
		if u.T == EUnit && u.Owner == b.Owner && zraV17BunkerTank(u) {
			return 1, true
		}
		return 0, true
	}

	if b == nil || b.T != EBuilding || (b.BK != BHouse && b.BK != BMill) || !rayIsMine(g, b.Owner) {
		return 0, false
	}
	n := ternI(b.BK == BHouse, 5, 10)
	if u == nil {
		return n, true
	}
	if u.T != EUnit || u.Owner != b.Owner || u.IsVillager() || u.Hero || u.King || u.Flies() || u.IsShip() || u.IsHerd() {
		return 0, true
	}
	if b.BK == BHouse && abMech(u) {
		return 0, true
	}
	return n, true
}

func rayBuildingTick(g *Game, dt float64) {
	add := map[*Player]int{}
	for _, b := range g.Kuli {
		if b.T != EBuilding || b.Dead || !b.Built || len(b.Inside) == 0 || !rayIsMine(g, b.Owner) {
			continue
		}
		p := g.P[b.Owner]
		switch b.BK {
		case BHouse:
			add[p] += 2 * len(b.Inside)
		case BMill:
			for _, id := range append([]int(nil), b.Inside...) {
				u := g.E(id)
				if u == nil || u.Dead {
					continue
				}
				c := p.UnitCost(u.U)
				p.Res[0] += c.F * 0.5
				p.Res[1] += c.W * 0.5
				p.Res[2] += c.G * 0.5
				p.Res[3] += c.S * 0.5
				g.removeQuiet(u)
				g.FX = append(g.FX, &FX{X: b.CX(), Y: b.CY(), Z: 1.2, Dur: 1.2, Kind: 2, Text: "재활용", Col: hexc(0xffb060)})
			}
			b.Inside = b.Inside[:0]
		}
	}
	for _, p := range g.P {
		if !rayIsMine(g, p.ID) {
			continue
		}
		if d := add[p] - rayPopAdd[p]; d != 0 {
			p.Eco.PopBonus += d
			rayPopAdd[p] = add[p]
		}
	}
}

func rayCloneTick(g *Game) {
	kn := rayKnown[g]
	first := kn == nil
	if first {
		kn = map[int]bool{}
		rayKnown[g] = kn
	}
	vats := map[int]bool{}
	for _, b := range g.Kuli {
		if b.T == EBuilding && !b.Dead && b.Built && b.BK == BUniversity && rayIsMine(g, b.Owner) {
			vats[b.Owner] = true
		}
	}
	var born []*Ent
	for _, e := range g.Kuli {
		if e.T != EUnit || e.Dead || kn[e.ID] {
			continue
		}
		kn[e.ID] = true
		if !first && vats[e.Owner] {
			born = append(born, e)
		}
	}
	for _, e := range born {
		su := sfUnitByID[e.U.ID]
		if su == nil || su.Bld != BBarracks || su.Hero || su.f == nil || su.f.Key != "cw_vampires" || su.Role == RWorker || e.Expire > 0 {
			continue
		}
		bar := rayBldAt(g, e.X, e.Y, 3.5, func(o *Ent) bool { return o.Owner == e.Owner && o.BK == BBarracks })
		if bar == nil {
			continue
		}
		if fx, fy, ok := g.Map.FreeNear(int(e.X)+1, int(e.Y), false); ok {
			if n := g.SpawnUnit(e.Owner, e.U.ID, float64(fx)+0.5, float64(fy)+0.5); n != nil {
				kn[n.ID] = true
				n.Ord, n.TgtX, n.TgtY = e.Ord, e.TgtX, e.TgtY
				if e.Ord == OMove {
					g.CmdMove(n, e.GoalX, e.GoalY)
				}
				g.FX = append(g.FX, &FX{X: n.X, Y: n.Y, Dur: 0.6, Kind: 5, Col: rayGreen})
			}
		}
	}
	if len(kn) > 4000 {
		for id := range kn {
			if g.E(id) == nil {
				delete(kn, id)
			}
		}
	}
}

func rayDomSky() *Mesh {
	m := NewMesh()
	m.ZBuf = true
	for i := 0; i < 3; i++ {
		r := 1.6 - float64(i)*0.45
		z := float64(i) * 0.25
		m.SetMat(MatFlat)
		for k := 0; k < 12; k++ {
			a0, a1 := float64(k)/12*2*math.Pi+float64(i)*0.3, float64(k+1)/12*2*math.Pi+float64(i)*0.3
			col := hexc(0xc050ff).Scale(0.7 + 0.3*float64(k%2))
			m.Glow(col, v3(math.Cos(a0)*r, math.Sin(a0)*r, z), v3(math.Cos(a1)*r, math.Sin(a1)*r, z), v3(math.Cos(a1)*r*0.8, math.Sin(a1)*r*0.8, z+0.08), v3(math.Cos(a0)*r*0.8, math.Sin(a0)*r*0.8, z+0.08))
		}
	}
	rayGlowOrb(m, v3(0, 0, 0.6), 0.5, hexc(0xffa0ff))
	return m
}

func rayMutSky() *Mesh {
	m := NewMesh()
	m.ZBuf = true
	rayGlowOrb(m, v3(0, 0, 0), 0.7, rayGreen)
	for k := 0; k < 6; k++ {
		a := float64(k) / 6 * 2 * math.Pi
		rayGlowOrb(m, v3(math.Cos(a)*1.0, math.Sin(a)*1.0, -0.2), 0.22, rayGreen.Scale(0.8))
	}
	return m
}
