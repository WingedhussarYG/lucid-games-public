package main

import (
	"fmt"
	"math"
	"strings"
)

var kabuMorphTo = map[string]string{}

func kabuMorphAb(key, name, unit string) SFAbility {
	kabuMorphTo[key] = unit
	desc := fmt.Sprintf("%s(으)로 형태를 바꿈(체력 비율 유지)", strings.TrimSuffix(name, "로 변신"))
	switch unit {
	case "kabu_dugiru", "kabu_giga":
		desc += "항목"
	case "kabu_striker", "kabu_keteki":
		desc += "항목"
	}
	return SFAbility{Key: key, Name: name, Desc: desc, Kind: AbCustom, Tgt: AtSelf, Cool: 4, Col: kabuGlowC}
}

func init() {
	for k := range map[string]bool{"kabu_to_chopper": true, "kabu_to_striker": true, "kabu_to_jet": true, "kabu_to_mecha": true,
		"kabu_to_bezaba": true, "kabu_to_dugiru": true, "kabu_to_giga_air": true, "kabu_to_giga_sea": true} {
		sfAbCustom[k] = kabuMorph
		sfAbCustomAI[k] = kabuMorphAI
	}
	sfAbCustom["kabu_capture"] = kabuCapture
	sfAbCustomAI["kabu_capture"] = kabuCaptureAI
	sfAbCustom["kabu_bunker"] = kabuBunker
	sfAbCustom["kabu_burst_emp"] = kabuBurstEMP
	sfAbCustomAI["kabu_burst_emp"] = kabuBurstAI
	sfAbCustom["kabu_infiltrate"] = kabuInfiltrate
	sfAbCustomAI["kabu_infiltrate"] = kabuInfiltrateAI
	sfAbCustom["kabu_deploy"] = kabuDeploy
	sfAbCustom["kabu_bullrush"] = kabuDash
	sfAbCustomAI["kabu_bullrush"] = kabuDashAI
	sfAbCustom["kabu_ram"] = kabuDash
	sfAbCustomAI["kabu_ram"] = kabuDashAI
	sfAbCustom["kabu_ratunum"] = kabuWaveBeam
	sfAbCustomAI["kabu_ratunum"] = kabuDashAI
	sfAbCustom["kabu_final_assault"] = kabuFinalAssault
	sfAbCustomAI["kabu_final_assault"] = kabuFinalAssaultAI
	sfAddUnits("cw_panasia", func(f *SFFaction) {
		f.Supers = append(f.Supers, kabuSupers...)
		f.Techs = append(f.Techs, kabuTechs...)
	})
}

var kabuSupers = []SFSuper{
	{Key: "kabu_balloon", Name: "작전", Desc: "작전",
		Bld: BBlacksmith, Age: 1, Cost: Cost{G: 100}, Cool: 150, Kind: SupStrike, Dmg: 110, Radius: 4, Delay: 7, Count: 8, Col: hexc(0xffb060), Sky: "kabu_balloons"},
	{Key: "kabu_final_squadron", Name: "작전", Desc: "작전",
		Bld: BCastle, Age: 2, Cost: Cost{G: 150}, Cool: 200, Kind: SupStrike, Dmg: 260, Radius: 3.5, Delay: 3, Count: 6, Col: hexc(0xff7040), Sky: "kabu_final"},
	{Key: "kabu_febukav", Name: "작전", Desc: "작전",
		Bld: BUniversity, Age: 2, Cost: Cost{G: 150}, Cool: 240, Kind: SupStun, Radius: 4.5, Dur: 18, Col: hexc(0x60e0ff), Sky: "kabu_febukav"},
	{Key: "kabu_decimator", Name: "작전", Desc: "작전",
		Bld: BSpecA, Age: 3, Cost: Cost{G: 300, S: 300}, Cool: 420, Kind: SupStrike, Dmg: 2300, Radius: 6, Delay: 6, Count: 1, Col: kabuMind, Sky: "kabu_sipifa"},
}

var kabuTechs = []SFTech{
	{ID: 79960, Bld: BBlacksmith, Age: 1, Name: "연구", Desc: "연구",
		Cost: Cost{W: 150, G: 150}, Time: 45, Bonus: []string{"항목", "항목"}},
	{ID: 79961, Bld: BBlacksmith, Age: 2, Name: "연구", Desc: "연구",
		Cost: Cost{W: 200, G: 200}, Time: 50, Bonus: []string{""}},
	{ID: 79962, Bld: BBarracks, Age: 2, Name: "연구", Desc: "연구",
		Cost: Cost{F: 200, G: 150}, Time: 45, Bonus: []string{"항목"}},
}

func init() {
	supSkyMesh["kabu_balloons"] = kabuBalloonSky
	supSkyMesh["kabu_final"] = kabuFinalSky
	supSkyMesh["kabu_sipifa"] = kabuMindSky
}

func kabuMindSky() *Mesh {
	m := NewMesh()
	m.ZBuf = true
	r := 1.1
	pts := []V3{v3(r, 0, 0), v3(0, r, 0), v3(-r, 0, 0), v3(0, -r, 0)}
	up, dn := v3(0, 0, r*1.3), v3(0, 0, -r*1.3)
	m.SetMat(MatFlat)
	for k := 0; k < 4; k++ {
		j := (k + 1) % 4
		m.Glow(kabuMind.Scale(1-0.12*float64(k%2)), pts[k], pts[j], up)
		m.Glow(kabuMind.Scale(0.8-0.1*float64(k%2)), pts[j], pts[k], dn)
	}
	m.SetMat(MatMetal)
	for i, a := range []float64{0, 1.0, -1.0} {
		ax := v3(math.Sin(a), 0, math.Cos(a))
		m.Torus(v3(0, 0, 0), ax, 1.7+0.25*float64(i), 0.06, 16, 4, kabuSilver)
	}
	m.SetMat(MatPaint)
	return m
}

func kabuMorph(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	to := kabuMorphTo[a.Key]
	nu := GD.Units[g.abUnitID(e, to)]
	if nu == nil {
		return false
	}

	tx, ty := int(e.X), int(e.Y)
	if nu.Cat == "ship" && (!g.Map.In(tx, ty) || g.Map.T[g.Map.I(tx, ty)] != TWater) {
		if e.Owner == g.Human {
			g.msg("물 위에서만 바꿀 수 있습니다.", hexc(0xff9070))
		}
		return false
	}
	if !nu.Fly && nu.Cat != "ship" && !g.Map.Passable(tx, ty, false) {
		if e.Owner == g.Human {
			g.msg("땅 위에서만 내려앉을 수 있습니다.", hexc(0xff9070))
		}
		return false
	}
	return zraV17Morph(g, e, to, a.Col)
}

func kabuMorphAI(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
	if g.Time < kabuAINext(e, 6) {
		return false
	}
	kabuAIMark(g, e, 6)
	air, ground := 0, 0
	g.near(e.X, e.Y, 9, func(o *Ent) bool {
		if o.T == EUnit && !o.Dead && o.Owner >= 0 && p.Enemy(o.Owner) && g.VisibleTo(p, o) {
			if o.Flies() {
				air++
			} else {
				ground++
			}
		}
		return false
	})
	to := GD.Units[g.abUnitID(e, kabuMorphTo[ab.Key])]
	if to == nil {
		return false
	}
	want := false
	switch ab.Key {
	case "kabu_to_striker", "kabu_to_jet":
		want = air > 0 && air >= ground
	case "kabu_to_chopper", "kabu_to_mecha":
		want = ground > 0 && air == 0
	case "kabu_to_bezaba", "kabu_to_giga_air":
		want = ground > 2 || air > 0 && ab.Key == "kabu_to_bezaba"
	case "kabu_to_dugiru", "kabu_to_giga_sea":
		want = ground == 0 && air == 0
	}
	if !want {
		return false
	}
	return g.CmdAbility(e, ab.Key, e.X, e.Y, nil)
}

func kabuAINext(e *Ent, gap float64) float64 {
	if e.Ab == nil || e.Ab.Cool == nil {
		return 0
	}
	return e.Ab.Cool["kabu_ai"]
}

func kabuAIMark(g *Game, e *Ent, gap float64) {
	s := g.abSt(e)
	if s.Cool == nil {
		s.Cool = map[string]float64{}
	}
	s.Cool["kabu_ai"] = g.Time + gap
}

func kabuBldAt(g *Game, x, y, r float64, fn func(b *Ent) bool) *Ent {
	var best *Ent
	bd := math.Inf(1)
	for _, b := range g.Kuli {
		if b.T != EBuilding || b.Dead || b.Owner < 0 || !fn(b) {
			continue
		}
		dx := math.Max(0, math.Max(b.X-x, x-(b.X+float64(b.fw()))))
		dy := math.Max(0, math.Max(b.Y-y, y-(b.Y+float64(b.fw()))))
		if d := math.Hypot(dx, dy); d <= r && d < bd {
			best, bd = b, d
		}
	}
	return best
}

func kabuCapture(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	p := g.P[e.Owner]
	b := kabuBldAt(g, x, y, 1.2, func(b *Ent) bool {
		return p.Enemy(b.Owner) && b.Built && b.BK != BWonder && b.HP <= b.St.HP*0.5
	})
	if b == nil || edgeDist(e, b) > a.Range+0.5 {
		if e.Owner == g.Human {
			g.msg("체력이 절반 아래인 적 건물에 가까이 가야 점령할 수 있습니다.", hexc(0xff9070))
		}
		return false
	}
	old := b.Owner
	g.convertOwner(b, e.Owner)
	b.BQueue = nil
	g.FX = append(g.FX, &FX{X: b.CX(), Y: b.CY(), Z: 1, Dur: 1.5, Kind: 2, Text: "항목", Col: p.Color})
	g.snd(sConvert, b.CX(), b.CY(), e.Owner)
	if old == g.Human {
		g.msg("건물을 빼앗겼습니다!", hexc(0xff8080))
	}
	g.removeQuiet(e)
	g.dirty = true
	return true
}

func kabuCaptureAI(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
	if g.Time < kabuAINext(e, 5) {
		return false
	}
	kabuAIMark(g, e, 5)
	b := kabuBldAt(g, e.X, e.Y, 7, func(b *Ent) bool {
		return p.Enemy(b.Owner) && b.Built && b.BK != BWonder && b.HP <= b.St.HP*0.5 && g.VisibleTo(p, b)
	})
	if b == nil {
		return false
	}
	return g.CmdAbility(e, ab.Key, b.CX(), b.CY(), nil)
}

func kabuBunker(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	p := g.P[e.Owner]
	cx, cy := int(e.X), int(e.Y)
	for r := 1; r <= 3; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if max(abs(dx), abs(dy)) != r {
					continue
				}
				bx, by := cx+dx, cy+dy
				if !g.Map.In(bx, by) || !g.Map.Passable(bx, by, false) || g.Map.Occ[g.Map.I(bx, by)] != 0 {
					continue
				}
				b := g.PlaceBuilding(p.ID, BTower, bx, by, true)
				if b == nil {
					continue
				}
				g.FX = append(g.FX, &FX{X: b.CX(), Y: b.CY(), Dur: 0.8, Kind: 5, Col: a.Col})
				g.snd(sChime, b.CX(), b.CY(), e.Owner)
				g.dirty = true
				return true
			}
		}
	}
	return false
}

func kabuBurstEMP(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	p := g.P[e.Owner]
	n := 0
	for _, o := range g.abEnemiesIn(p, e.X, e.Y, a.Radius, OnlyMech, false) {
		o.StunT = math.Max(o.StunT, g.Time+a.Stun)
		o.Moving = false
		g.abFXAdd(afxPulse, o.X, o.Y, o.X, o.Y, 0.5, a.Col, 0.8)
		n++
	}
	g.abFXAdd(afxBeve, e.X, e.Y, e.X, e.Y, a.Radius, a.Col, 0.7)
	g.FX = append(g.FX, &FX{X: e.X, Y: e.Y, Dur: 0.6, Kind: 5, Col: a.Col})
	g.snd(sPlasma, e.X, e.Y, e.Owner)
	g.kill(e, -1)
	_ = n
	return true
}

func kabuBurstAI(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
	n := len(g.abEnemiesIn(p, e.X, e.Y, ab.Radius, OnlyMech, false))
	if n >= 2 || n >= 1 && e.HP < e.St.HP*0.35 {
		return g.CmdAbility(e, ab.Key, e.X, e.Y, nil)
	}
	return false
}

func kabuInfiltrate(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	p := g.P[e.Owner]
	b := kabuBldAt(g, x, y, 1.2, func(b *Ent) bool { return p.Enemy(b.Owner) && b.Built })
	if b == nil || edgeDist(e, b) > a.Range+0.5 {
		return false
	}
	b.StunT = math.Max(b.StunT, g.Time+a.Dur)
	g.FX = append(g.FX, &FX{X: b.CX(), Y: b.CY(), Z: 1, Dur: 1.5, Kind: 2, Text: "항목", Col: p.Color})
	g.FX = append(g.FX, &FX{X: b.CX(), Y: b.CY(), Dur: 0.8, Kind: 5, Col: a.Col})
	if b.Owner == g.Human {
		g.msg("적 닌자가 건물에 잠입했습니다!", hexc(0xff8080))
	}
	return true
}

func kabuInfiltrateAI(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
	if g.Time < kabuAINext(e, 6) {
		return false
	}
	kabuAIMark(g, e, 6)
	b := kabuBldAt(g, e.X, e.Y, 6, func(b *Ent) bool {
		return p.Enemy(b.Owner) && b.Built && g.VisibleTo(p, b) && (b.BK == BBarracks || b.BK == BStable || b.BK == BSiege || b.BK == BAirbase ||
			b.BK == BDock || sfBldShoots(b.BK) || b.BK == BTownCenter)
	})
	if b == nil {
		return false
	}
	return g.CmdAbility(e, ab.Key, b.CX(), b.CY(), nil)
}

func kabuDeploy(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	p := g.P[e.Owner]
	s := bdefs[BTownCenter].Size
	cx, cy := int(e.X)-s/2, int(e.Y)-s/2
	for r := 0; r <= 2; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if max(abs(dx), abs(dy)) != r {
					continue
				}
				bx, by := cx+dx, cy+dy
				if !kabuFree(g, bx, by, s, e) {
					continue
				}
				g.removeQuiet(e)
				b := g.PlaceBuilding(p.ID, BTownCenter, bx, by, true)
				if b == nil {
					return true
				}
				g.FX = append(g.FX, &FX{X: b.CX(), Y: b.CY(), Dur: 1.0, Kind: 5, Col: a.Col})
				g.snd(sChime, b.CX(), b.CY(), e.Owner)
				g.dirty = true
				return true
			}
		}
	}
	if e.Owner == g.Human {
		g.msg("건설소를 펼칠 빈 땅이 없습니다.", hexc(0xff9070))
	}
	return false
}

func kabuFree(g *Game, x, y, s int, me *Ent) bool {
	for ty := y; ty < y+s; ty++ {
		for tx := x; tx < x+s; tx++ {
			if !g.Map.In(tx, ty) || !g.Map.Passable(tx, ty, false) {
				return false
			}
			if o := g.Map.Occ[g.Map.I(tx, ty)]; o != 0 {
				return false
			}
		}
	}
	block := false
	g.near(float64(x)+float64(s)/2, float64(y)+float64(s)/2, float64(s), func(o *Ent) bool {
		if o.T == EUnit && !o.Dead && o != me && o.In == 0 && !o.Flies() && o.X >= float64(x) && o.X < float64(x+s) && o.Y >= float64(y) && o.Y < float64(y+s) {
			block = true
			return true
		}
		return false
	})
	return !block
}

func kabuDash(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	dx, dy := x-e.X, y-e.Y
	d := math.Hypot(dx, dy)
	if d < 0.5 {
		return false
	}
	dx, dy = dx/d, dy/d
	d = math.Min(d, a.Range)
	ship := e.IsShip()
	p := g.P[e.Owner]
	hit := map[int]bool{}
	nx, ny := e.X, e.Y
	for s := 0.0; s <= d; s += 0.25 {
		px, py := e.X+dx*s, e.Y+dy*s
		if !g.Map.In(int(px), int(py)) || !g.Map.Passable(int(px), int(py), ship) {
			break
		}
		nx, ny = px, py
		for _, o := range g.abEnemiesIn(p, px, py, a.Radius, OnlyAll, false) {
			if hit[o.ID] {
				continue
			}
			hit[o.ID] = true
			g.abHurt(e.Owner, e.ID, o, a.Dmg)
			if !o.Dead && a.Push > 0 {
				g.abPush(o, px-dy*0.01, py+dx*0.01, a.Push, e)
			}
		}
	}
	if math.Hypot(nx-e.X, ny-e.Y) < 0.3 {
		return false
	}
	g.FX = append(g.FX, &FX{X: e.X, Y: e.Y, Dur: 0.5, Kind: 5, Col: a.Col})
	g.abFXAdd(afxBeam, e.X, e.Y, nx, ny, 0, a.Col, 0.5)
	e.X, e.Y = nx, ny
	e.Dir = math.Atan2(dy, dx)
	e.Path, e.Ord = nil, OIdle
	g.abFXAdd(afxBeve, nx, ny, nx, ny, a.Radius+0.6, a.Col, 0.6)
	g.snd(sExplode, nx, ny, e.Owner)
	return true
}

func kabuDashAI(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
	if g.Time < kabuAINext(e, 4) {
		return false
	}
	kabuAIMark(g, e, 4)
	var best *Ent
	bs := 0
	g.near(e.X, e.Y, ab.Range, func(o *Ent) bool {
		if o.T != EUnit || o.Dead || o.Owner < 0 || !p.Enemy(o.Owner) || o.Flies() || !g.VisibleTo(p, o) {
			return false
		}
		if d := math.Hypot(o.X-e.X, o.Y-e.Y); d < 1.5 || d > ab.Range {
			return false
		}
		n := len(g.abEnemiesIn(p, o.X, o.Y, ab.Radius+0.8, OnlyAll, false))
		if abMech(o) {
			n++
		}
		if n > bs {
			best, bs = o, n
		}
		return false
	})
	if best == nil || bs < 3 {
		return false
	}
	return g.CmdAbility(e, ab.Key, best.X, best.Y, nil)
}

func kabuWaveBeam(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	dx, dy := x-e.X, y-e.Y
	d := math.Hypot(dx, dy)
	if d < 0.5 {
		return false
	}
	dx, dy = dx/d, dy/d
	p := g.P[e.Owner]
	hit := map[int]bool{}
	ex, ey := e.X, e.Y
	for s := 0.5; s <= a.Range; s += 0.4 {
		px, py := e.X+dx*s, e.Y+dy*s
		if !g.Map.In(int(px), int(py)) {
			break
		}
		ex, ey = px, py
		for _, o := range g.abEnemiesIn(p, px, py, a.Radius, OnlyAll, true) {
			if !hit[o.ID] {
				hit[o.ID] = true
				g.abHurt(e.Owner, e.ID, o, a.Dmg)
			}
		}
	}
	g.abFXAdd(afxBeam, e.X, e.Y, ex, ey, 0, a.Col, 0.9)
	g.abFXAdd(afxBeve, ex, ey, ex, ey, 1.0, a.Col, 0.5)
	g.snd(sLaserH, e.X, e.Y, e.Owner)
	e.Dir = math.Atan2(dy, dx)
	return true
}

func kabuFinalAssault(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if t == nil || t.Dead {
		return false
	}
	g.abFXAdd(afxBeam, e.X, e.Y, t.X, t.Y, 0, a.Col, 0.5)
	g.abHurt(e.Owner, e.ID, t, a.Dmg)
	g.FX = append(g.FX, &FX{X: t.X, Y: t.Y, Dur: 1.0, Kind: 4, Col: a.Col})
	g.snd(sExplode, t.X, t.Y, e.Owner)
	g.kill(e, -1)
	return true
}

func kabuFinalAssaultAI(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
	if e.HP > e.St.HP*0.4 {
		return false
	}
	var best *Ent
	g.near(e.X, e.Y, ab.Range, func(o *Ent) bool {
		if o.T == EUnit && !o.Dead && o.IsShip() && o.Owner >= 0 && p.Enemy(o.Owner) && g.VisibleTo(p, o) && (best == nil || o.St.HP > best.St.HP) {
			best = o
		}
		return false
	})
	if best == nil {
		return false
	}
	return g.CmdAbility(e, ab.Key, best.X, best.Y, best)
}
