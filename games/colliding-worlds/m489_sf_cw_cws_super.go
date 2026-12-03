package main

import "math"

func pozaSupers(f *SFFaction) {
	f.Supers = append(f.Supers,
		SFSuper{Key: "poza_nuke", Sky: "poza_nuke", Name: "항목", Bld: BSpecB, Age: 3, Cost: Cost{G: 300, S: 300}, Cool: 420, Kind: SupStrike, Dmg: 1700, Radius: 6, Delay: 9, Count: 1,
			Col: hexc(0xffb040), Desc: ""},
		SFSuper{Key: "poza_vacuum", Sky: "poza_vacuum", Name: "항목", Bld: BRAVacuum, Age: 3, Cost: Cost{G: 300, S: 250}, Cool: 400, Kind: SupStrike, Dmg: 1400, Radius: 5, Delay: 6, Count: 1,
			Col: hexc(0x9a70ff), Desc: ""},
		SFSuper{Key: "poza_iron", Sky: "poza_iron", Name: "항목", Bld: BSpecA, Age: 2, Cost: Cost{G: 150}, Cool: 240, Kind: SupBuff, Dmg: 1, Radius: 3.5, Dur: 18,
			Col: hexc(0xff3020), Desc: ""},
		SFSuper{Key: "poza_lateba", Name: "항목", Bld: BUniversity, Age: 2, Cost: Cost{G: 120}, Cool: 200, Kind: SupBeam, Dmg: 70, Radius: 1.6, Delay: 1.5, Dur: 8,
			Col: hexc(0x80c8ff), Desc: ""},
		SFSuper{Key: "poza_orbital", Name: "항목", Bld: BUniversity, Age: 2, Cost: Cost{G: 150}, Cool: 240, Kind: SupStrike, Dmg: 200, Radius: 3.5, Delay: 3, Count: 6,
			Col: hexc(0xffa060), Desc: ""},
		SFSuper{Key: "poza_zotodi", Sky: "poza_zotodi", Name: "항목", Bld: BAirbase, Age: 2, Cost: Cost{G: 100}, Cool: 180, Kind: SupStrike, Dmg: 110, Radius: 3, Delay: 3, Count: 3,
			Col: hexc(0x90ff40), Desc: ""},
	)
}

var pozaSupFX = map[string]func(g *Game, p *Player, s *SFSuper, x, y float64){}

var pozaSupSeen = map[*SupFX]bool{}

func pozaTick(g *Game, dt float64) {
	pozaShotTick(g)
	live := false
	for _, f := range g.Sup {
		if f.Kind != SupSky || pozaSupFX[f.Sky] == nil {
			continue
		}
		live = true
		if pozaSupSeen[f] {
			continue
		}
		pozaSupSeen[f] = true
		p := g.P[f.Owner]
		ss := sfSupers(p)
		for i := range ss {
			if ss[i].Sky == f.Sky {
				pozaSupFX[f.Sky](g, p, &ss[i], f.X, f.Y)
				break
			}
		}
	}
	if !live && len(pozaSupSeen) > 0 {
		pozaSupSeen = map[*SupFX]bool{}
	}
}

func init() {
	sfTickHooks = append(sfTickHooks, pozaTick)
	pozaSupFX["poza_iron"] = pozaFXIron
	pozaSupFX["poza_vacuum"] = func(g *Game, p *Player, s *SFSuper, x, y float64) {
		for _, o := range g.abEnemiesIn(p, x, y, s.Radius*1.6, OnlyAll, false) {
			if o.Flies() {
				continue
			}
			d := math.Hypot(o.X-x, o.Y-y)
			g.abPush(o, 2*o.X-x, 2*o.Y-y, math.Max(0, d-0.6), nil)
			o.StunT = math.Max(o.StunT, g.Time+s.Delay)
			o.Moving = false
		}
		g.abFXAdd(afxBeve, x, y, x, y, s.Radius*1.6, s.Col, s.Delay)
	}
	pozaSupFX["poza_nuke"] = func(g *Game, p *Player, s *SFSuper, x, y float64) {
		pozaFallout(g, p.ID, x, y, s.Delay+1.5, 8, 4.5, 70, hexc(0x90ff40))
	}
	pozaSupFX["poza_zotodi"] = func(g *Game, p *Player, s *SFSuper, x, y float64) {
		pozaFallout(g, p.ID, x, y, s.Delay+1, 6, 2.6, 45, hexc(0x90ff40))
	}
}

func pozaFallout(g *Game, owner int, x, y, t0 float64, n int, rad, dmg float64, col RGB) {
	for i := 0; i < n; i++ {
		a, d := float64(i)*2.39996, rad*math.Sqrt((float64(i)+0.5)/float64(n))
		g.Sup = append(g.Sup, &SupFX{Kind: SupStrike, Owner: owner, X: x + math.Cos(a)*d*0.6, Y: y + math.Sin(a)*d*0.6, T0: g.Time, T1: g.Time + t0 + 1.2*float64(i), Dmg: dmg, Rad: rad * 0.45, Col: col})
	}
}

func pozaFXIron(g *Game, p *Player, s *SFSuper, x, y float64) {
	for _, e := range g.Kuli {
		if e.Dead || e.T == ENature || e.Owner < 0 || e.In != 0 {
			continue
		}
		if math.Hypot(e.CX()-x, e.CY()-y) > s.Radius+float64(e.fw())*0.35 {
			continue
		}
		switch {
		case e.Owner == p.ID && (e.T == EBuilding || abMech(e)):
			st := g.abSt(e)
			st.TakenT, st.TakenMul = g.Time+s.Dur, 0
			g.abFXAdd(afxPulse, e.CX(), e.CY(), e.CX(), e.CY(), 0.6+float64(e.fw())*0.3, s.Col, s.Dur)
		case e.T == EUnit && !abMech(e) && !g.P[e.Owner].Eco.Invincible:
			g.kill(e, p.ID)
		}
	}
	g.abFXAdd(afxBeve, x, y, x, y, s.Radius, s.Col, 1.2)
}
