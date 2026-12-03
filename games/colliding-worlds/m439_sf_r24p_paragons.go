package main

import "math"

const (
	r24pTizebas = "irc_tizebas"
	r24pLion    = "irc_lion"
	r24pSizeRef = "sn_league/sn_fed_zobe_custom"
)

func r24pBombardRadius() float64 { return float64(bdefs[BTownCenter].Size) }

func init() {
	sfR24SizeMatch[r24pTizebas] = r24pSizeRef
	sfR24SizeMatch[r24pLion] = r24pSizeRef

	supSkyMesh["r24p_sesugiv"] = func() *Mesh { return r24pSkyGunship(false) }
	supSkyMesh["r24p_suganal"] = func() *Mesh { return r24pSkyGunship(true) }

	sfAddUnits("ironcohort", func(f *SFFaction) {

		f.U(SFUnit{Key: r24pTizebas, Name: "항목", Role: RSuper, Bld: BTownCenter, Age: 3, H: 1.6, R: 0.48, Pow: 1.1, AA: 1,
			HP: 5800, Atk: 100, Rng: .9, Spd: .95, Hero: true, Src: "mod", Note: "",
			Desc: "",
			Tune: v21KdauxVaziredStats})
		f.U(SFUnit{Key: r24pLion, Name: "항목", Role: RSuper, Bld: BTownCenter, Age: 3, H: 1.6, R: 0.48, Pow: 1.1, AA: 1,
			HP: 6000, Atk: 125, Rng: .9, Spd: 1.0, Hero: true, Src: "mod", Note: "",
			Desc: "",
			Tune: v21KdauxVaziredStats})
		f.BldDesc[BTownCenter] = ""
	})

	add := v17OtherAdd
	R := r24pBombardRadius()
	bomb := func(key, name, orig string, col RGB) SFAbility {
		return SFAbility{Key: key, Name: name, Orig: orig, Kind: AbCustom, Tgt: AtGround, Cool: 90, Range: 12, Radius: R,
			Dmg: 380, Dur: 2.5, Count: 10, Age: 3, Col: col, Add: true,
			Desc: ""}
	}

	add(r24pTizebas,
		SFAbility{Key: "r24p_zobe_sword", Name: "항목", Kind: AbBlast, Tgt: AtSelf,
			Cool: 22, Radius: 3.5, Dmg: 320, Stun: 1, Bld: true, Col: hexc(0xff8a20), Est: true},
		SFAbility{Key: "r24p_zobe_hand", Name: "항목", Kind: AbBolt, Tgt: AtEnemy,
			Cool: 14, Range: 7, Dmg: 300, Col: hexc(0xffd070), Est: true},
		SFAbility{Key: "r24p_zobe_aura", Name: "항목", Kind: AbBuff, Tgt: AtSelf,
			Cool: 50, Radius: 7, Dur: 15, Mul: 1.35, Spd: 1.15, Taken: .75, Col: hexc(0x6aa8ff), Est: true},
		bomb("r24p_zobe_bombard", "항목", "", hexc(0xffa040)))

	leap := SFAbility{Key: "r24p_lion_leap", Name: "항목", Kind: AbCustom, Tgt: AtGround,
		Cool: 18, Range: 8, Radius: 2.2, Dmg: 300, Stun: 1.5, Col: hexc(0x40e0c8), Add: true,
		Desc: ""}
	add(r24pLion,
		SFAbility{Key: "r24p_lion_whirl", Name: "항목", Kind: AbBlast, Tgt: AtSelf,
			Cool: 20, Radius: 3.5, Dmg: 380, Stun: 1.5, Bld: true, Col: hexc(0x40e0c8), Est: true},
		leap,
		SFAbility{Key: "r24p_lion_shield", Name: "항목", Kind: AbBuff, Tgt: AtSelf,
			Cool: 40, Dur: 10, Taken: .45, Col: hexc(0xffe0a0), Est: true},
		bomb("r24p_lion_bombard", "항목", "", hexc(0x60ffb0)))

	sfAbCustom["r24p_zobe_bombard"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		return r24pBombard(g, e, a, x, y, "r24p_sesugiv")
	}
	sfAbCustom["r24p_lion_bombard"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		return r24pBombard(g, e, a, x, y, "r24p_suganal")
	}
	sfAbCustom["r24p_lion_leap"] = r24pLeap
	sfAbCustomAI["r24p_zobe_bombard"] = r24pBombardAI
	sfAbCustomAI["r24p_lion_bombard"] = r24pBombardAI
	sfAbCustomAI["r24p_lion_leap"] = r24pLeapAI
}

func r24pBombardShots(R float64, n int) (rs float64, pts [][2]float64) {
	rs = R * 0.3
	for i := 0; i < n; i++ {
		a := float64(i) * 2.39996
		d := (R - rs) * math.Sqrt((float64(i)+0.5)/float64(n))
		pts = append(pts, [2]float64{math.Cos(a) * d, math.Sin(a) * d})
	}
	return rs, pts
}

func r24pBombard(g *Game, e *Ent, a *SFAbility, x, y float64, sky string) bool {
	if !g.Map.In(int(x), int(y)) {
		return false
	}
	R := a.Radius
	rs, pts := r24pBombardShots(R, max(1, a.Count))
	t0 := g.Time + a.Dur
	for i, q := range pts {
		g.Sup = append(g.Sup, &SupFX{Kind: SupStrike, Owner: e.Owner, X: x + q[0], Y: y + q[1], T0: g.Time, T1: t0 + 0.12*float64(i),
			Dmg: a.Dmg * 0.4, Rad: rs, Col: a.Col})
	}
	end := t0 + 0.12*float64(len(pts)) + 0.2
	g.Sup = append(g.Sup, &SupFX{Kind: SupStrike, Owner: e.Owner, X: x, Y: y, T0: g.Time, T1: end, Dmg: a.Dmg, Rad: R, Col: a.Col})
	g.Sup = append(g.Sup, &SupFX{Kind: SupSky, Owner: e.Owner, X: x, Y: y, T0: g.Time, T1: end + 2, Col: a.Col, Sky: sky})
	g.abFXAdd(afxBeam, e.X, e.Y, x, y, 0, a.Col, 1.0)
	if e.Owner == g.Human {
		g.msg("공중 폭격 요청!", a.Col.Mix(hexc(0xffffff), 0.4))
	}
	return true
}

func r24pBombardAI(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
	reach := ab.Range + 4
	if x, y, sc := g.aiAbCluster(p, e, ab, reach); sc >= 4 {
		return g.CmdAbility(e, ab.Key, x, y, nil)
	}
	var best *Ent
	bd := math.MaxFloat64
	g.near(e.X, e.Y, ab.Range+2, func(o *Ent) bool {
		if o.T == EBuilding && !o.Dead && o.Owner >= 0 && p.Enemy(o.Owner) && g.VisibleTo(p, o) {
			if d := math.Hypot(o.CX()-e.X, o.CY()-e.Y); d < bd {
				best, bd = o, d
			}
		}
		return false
	})
	if best != nil {
		return g.CmdAbility(e, ab.Key, best.CX(), best.CY(), nil)
	}
	return false
}

func r24pLeap(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	dx, dy := x-e.X, y-e.Y
	if d := math.Hypot(dx, dy); d > a.Range && d > 0 {
		x, y = e.X+dx/d*a.Range, e.Y+dy/d*a.Range
	}
	if !g.Map.In(int(x), int(y)) {
		return false
	}
	if !e.Flies() && !g.Map.Passable(int(x), int(y), e.IsShip()) {
		fx, fy, ok := g.Map.FreeNear(int(x), int(y), e.IsShip())
		if !ok {
			return false
		}
		x, y = float64(fx)+0.5, float64(fy)+0.5
	}
	g.FX = append(g.FX, &FX{X: e.X, Y: e.Y, Dur: 0.5, Kind: 5, Col: a.Col})
	e.X, e.Y = x, y
	e.Path = nil
	if e.Ord == OMove {
		e.Ord = OIdle
	}
	for _, o := range g.abEnemiesIn(g.P[e.Owner], x, y, a.Radius, a.Only, true) {
		g.abHit(e, a, o, x, y)
	}
	g.abFXAdd(afxBeve, x, y, x, y, a.Radius, a.Col, 0.7)
	g.FX = append(g.FX, &FX{X: x, Y: y, Dur: 0.6, Kind: 5, Col: a.Col})
	g.snd(sExplode, x, y, e.Owner)
	return true
}

func r24pLeapAI(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
	if e.Ord == OAttack {
		if tg := g.E(e.Tgt); tg != nil && tg.T == EUnit && !tg.Dead {
			if d := math.Hypot(tg.X-e.X, tg.Y-e.Y); d > 3 && d <= ab.Range {
				tid := tg.ID
				ok := g.CmdAbility(e, ab.Key, tg.X, tg.Y, nil)
				if ok {
					e.Ord, e.Tgt = OAttack, tid
				}
				return ok
			}
		}
	}
	if x, y, sc := g.aiAbCluster(p, e, ab, ab.Range); sc >= 2 && math.Hypot(x-e.X, y-e.Y) > 2.5 {
		return g.CmdAbility(e, ab.Key, x, y, nil)
	}
	return false
}

func r24pSkyGunship(dark bool) *Mesh {
	m := NewMesh()
	f := sfByKey["ironcohort"]
	if f == nil {
		return m
	}
	sfBuildUnits(f)
	su := f.byKey["irc_sesugiv"]
	if su == nil {
		return m
	}
	paint := hexc(0x1f3f8f)
	if dark {
		paint = hexc(0x173a24)
	}
	c := &SFCtx{U: su, F: f, PC: paint, Anim: 1}
	p := f.Pal
	c.Main, c.Sec, c.Acc, c.Metal, c.Glow, c.Dark = paint, p.Sec, p.Acc, p.Metal, p.Glow, p.Dark
	m.Unit = true
	publicUnitModel(m, c)
	lo, hi := meshBounds(m)
	if span := math.Max(hi.X-lo.X, hi.Y-lo.Y); span > 0 {
		k := 3.6 / span
		m.Transform(func(q V3) V3 { return q.Mul(k) })
	}
	return m
}
