package main

import "math"

const v19EMPResearch = 79390

func init() {

	a := v17OtherAbility("v17_etr_grenade", "항목", "", AbCustom, AtGround, 30, 7)
	a.Radius, a.Dur, a.ReqTech = 2.2, 6, v19EMPResearch
	a.Desc = ""
	v17OtherAdd("iloin_grenadier", a)
	sfExtraUnits["iloin"] = append(sfExtraUnits["iloin"], func(f *SFFaction) {
		f.Techs = append(f.Techs, SFTech{ID: v19EMPResearch, Bld: BBlacksmith, Age: 2, Name: "항목", Cost: Cost{W: 150, G: 150}, Time: 45,
			Desc: ""})
	})
	a = v17OtherAbility("v19_glider", "항목", "", AbCustom, AtSelf, 1, 0)
	a.Desc = ""
	v17OtherAdd("ibrebel_shadow", a)
	sfAbCustom[a.Key] = v19GliderCast
	sfAbCustomAI[a.Key] = func(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
		near := g.aiAbTarget(p, e, &SFAbility{Tgt: AtEnemy}, 7, func(o *Ent) float64 { return 1 }) != nil
		if v19Gliding(e) && near || !v19Gliding(e) && e.Ord == OMove && math.Hypot(e.GoalX-e.X, e.GoalY-e.Y) > 10 {
			return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
		}
		return false
	}
	g9AllCast[a.Key] = true

	v17OtherAdd("cap_scout", SFAbility{Key: "v17_stationary_cloak", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Passive: true,
		Desc: ""})
	a = v17OtherAbility("v17_deploy", "항목", "", AbCustom, AtSelf, 2, 0)
	a.Desc = ""
	v17OtherAdd("cap_kindjal", a)
	v17OtherAdd("cap_sonic", SFAbility{Key: "v19_sonic_wave", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Passive: true,
		Desc: ""})
}

func v19Gliding(e *Ent) bool {
	return e != nil && e.V17Other != nil && e.V17Other.Gliding && v17OtherKey(e) == "ibrebel_shadow"
}

func v19RypScout(e *Ent) bool {
	k := v17OtherKey(e)
	return k == "cap_scout" || k == "vel_scout"
}

func v19GliderCast(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	s := v17OtherState(e)
	if s.Gliding && !v18CanLand(g, e) {
		return false
	}
	s.Gliding = !s.Gliding
	e.St = entStats(g.P[e.Owner], e)
	e.Path = nil

	if e.Ord != OMove {
		e.Ord, e.Moving = OIdle, false
	}
	g.v17OtherStats(e)
	return true
}

func v19SyncAttack(st *Stats, before float64) {
	if st.Atk == before {
		return
	}
	attacks := make(map[int]float64, len(st.Attacks))
	if before > 0 {
		for k, v := range st.Attacks {
			attacks[k] = v * st.Atk / before
		}
	} else if st.Atk > 0 {
		attacks[clsPierce] = st.Atk
	}
	st.Attacks = attacks
}

func v19SonicFire(g *Game, e, target *Ent) bool {
	if v17OtherKey(e) != "cap_sonic" {
		return false
	}
	if e.Moving || target == nil || target.Flies() {
		return true
	}
	dx, dy := target.CX()-e.X, target.CY()-e.Y
	d := math.Hypot(dx, dy)
	if d < .01 {
		return true
	}
	dx, dy = dx/d, dy/d
	rangeMax := e.St.Rng + .5
	for _, o := range g.Kuli {
		if o == e || o.Dead || o.In != 0 || o.Flies() || o.Owner < 0 || o.T != EUnit && o.T != EBuilding {
			continue
		}
		ox, oy := o.CX()-e.X, o.CY()-e.Y
		along := ox*dx + oy*dy
		radius := .3
		if o.U != nil {
			radius = o.U.Radius
		} else {
			radius = float64(o.fw()) * .5
		}
		if along <= 0 || along > rangeMax+radius || math.Abs(ox*dy-oy*dx) > .45+radius {
			continue
		}

		ord, tgt, auto := o.Ord, o.Tgt, o.AutoTgt
		g.dealDamage(e.Owner, e.ID, e.St, o, 1)
		if g.Allied(e.Owner, o.Owner) && !o.Dead {
			o.Ord, o.Tgt, o.AutoTgt = ord, tgt, auto
		}
	}
	g.abFXAdd(afxBeam, e.X, e.Y, e.X+dx*rangeMax, e.Y+dy*rangeMax, .9, hexc(0xc8f0ff), .55)
	g.snd(shootSnd(e.U, 9), e.X, e.Y, e.Owner)
	return true
}

func v19GliderMesh(u *UnitData, civ *CivData, pc RGB, dir float64) *Mesh {
	m := unitMesh(u, civ, pc, 0, 0, 0)
	su := sfUnitByID[u.ID]
	k := sfH * sfDisplaySize(su)
	p := func(x, y, z float64) V3 { return v3(x*k, y*k, z*k) }
	m.Begin(40)
	m.SetMat(MatPaint)
	for _, side := range []float64{-1, 1} {
		a, b, c := p(.8, 0, 1.35), p(-.5, side*1.7, 1.22), p(-.55, 0, 1.22)
		m.Face(hexc(0x4c4c55).Mix(pc, .15), a, b, c)
		m.Face(hexc(0x34343d), c, b, a)
		m.Rod(a, b, .018*k, .012*k, 5, hexc(0x909098))
		m.Rod(p(0, 0, .9), b, .01*k, .008*k, 4, hexc(0x707078))
	}
	m.Transform(func(p V3) V3 { return rotZ(p, dir) })
	return m
}
