package main

import "fmt"

func v201RosterDetectR(e *Ent) float64 {
	if e == nil || e.Dead || e.In != 0 || e.game == nil || e.Owner < 0 || e.Owner >= len(e.game.P) || e.Ab != nil && e.Ab.Illu {
		return 0
	}
	p := e.game.P[e.Owner]
	if e.T == EUnit {
		switch ith17Key(e) {
		case "kmn_nemiko":
			return 8
		case "kmn_kosuler":
			return 4
		case "kmn_momimuf", "kmn_dekudom", "kmn_tyrant", "kmn_zorapot":
			if p.Age >= 2 {
				return 4
			}
		}
	} else if e.T == EBuilding && e.Built && p.Civ.SF != nil && p.Civ.SF.Key == "kabilafleet" {
		switch e.BK {
		case BTownCenter, BWonder:
			return 8
		case BMining:
			if p.Age >= 1 {
				return 8
			}
		}
	}
	return 0
}

func v201RosterMiasmaBuilding(k BKind) bool {
	switch k {
	case BTownCenter, BMill, BLumber, BMining, BBarracks, BArchery, BStable, BSiege, BAirbase, BBlacksmith, BUniversity, BMonastery, BCastle, BSpecA, BSpecB, BWonder:
		return true
	}
	return false
}

func v201RosterMiasmaRadius(g *Game, e *Ent) float64 {
	if e == nil || e.Dead || e.In != 0 || e.Owner < 0 || e.Owner >= len(g.P) || e.Ab != nil && e.Ab.Illu {
		return 0
	}
	p := g.P[e.Owner]
	if e.T == EBuilding {
		if e.Built && p.Civ.SF != nil && p.Civ.SF.Key == "kabilafleet" && v201RosterMiasmaBuilding(e.BK) {
			return 4
		}
	} else if a := abFind(e, "v201_miasma"); a != nil && p.Age >= a.Age {
		return a.Radius
	}
	return 0
}

func v201RosterMiasmaTick(g *Game, e *Ent) {
	r := v201RosterMiasmaRadius(g, e)
	if r == 0 || ith17State(e, "_v201_miasma_next") > g.Time {
		return
	}
	ith17St(g, e).Cool["_v201_miasma_next"] = g.Time + .5
	for _, o := range g.abEnemiesIn(g.P[e.Owner], e.CX(), e.CY(), r, OnlyAll, false) {
		if !o.Flies() && !ith17Protected(g, o) {
			ith17St(g, o).Cool["_v201_miasma_until"] = g.Time + .8
		}
	}
}

func v201RosterSpeedMul(g *Game, e *Ent) float64 {
	if ith17State(e, "_v201_miasma_until") > g.Time {
		return .8
	}
	return 1
}

func v201RosterNifatiLeap(g *Game, e *Ent, a *SFAbility, x, y float64, target *Ent) bool {
	move := *a
	move.Kind = AbBlink
	if !g.abApply(e, &move, x, y, nil, a.Col) {
		return false
	}

	for _, o := range g.abEnemiesIn(g.P[e.Owner], e.X, e.Y, a.Radius, OnlyBio, false) {
		if !o.Flies() {
			g.abMods(o, &SFAbility{Dur: 3, Mul: .85})
		}
	}
	return true
}

func init() {
	const konodot = "KONODOT-0.45-README"
	const ua = "UA-1.89.54-CHANGELOG"
	passive := func(key, name, desc string, age int) SFAbility {
		a := v20RosterAbility(key, name, AbCustom, AtSelf, 0, 0, desc)
		a.Passive, a.Age = true, age
		a.Orig = "세계관"
		return a
	}
	a := passive("v201_kmn_detection", "항목", "항목", 0)
	v20RosterAdd("kmn_nemiko", a, "author", konodot, a.Desc)
	a = passive("v201_kmn_detection", "항목", "항목", 0)
	v20RosterAdd("kmn_kosuler", a, "author", konodot, a.Desc)
	a = passive("v201_kmn_detection", "항목", "항목", 2)
	v20RosterAdd("kmn_momimuf kmn_dekudom kmn_tyrant kmn_zorapot", a, "author", konodot, a.Desc)
	a = passive("v201_miasma", "항목", "항목", 0)
	a.Radius = 4
	v20RosterAdd("kmn_kosuler", a, "author", konodot, a.Desc)
	a.Age = 2
	a.Desc = ""
	v20RosterAdd("kmn_tyrant kmn_zorapot", a, "author", konodot, a.Desc)
	a = v20RosterAbility("v17_gidaram", "항목", AbBolt, AtEnemy, 20, 10, "")
	a.Dur, a.Taken = 15, 1.4
	a.Orig = "세계관"
	v20RosterAdd("pactguard_remora", a, "author", ua, a.Desc)
	a = v20RosterAbility("v201_nifati_leap", "항목", AbCustom, AtGround, 60, 8, "")
	a.Radius = 2
	a.Orig = "세계관"
	v20RosterAdd("kmn_nifati", a, "author", ua, a.Desc)
	sfAbCustom[a.Key] = v201RosterNifatiLeap
	sfAbCustomAI[a.Key] = func(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
		if target := g.aiNearestEnemy(p, e, a.Range); target != nil && !target.Flies() && edgeDist(e, target) > 3 {
			return g.CmdAbility(e, a.Key, target.X, target.Y, nil)
		}
		return false
	}
	sfAddUnits("kabilafleet", func(f *SFFaction) {
		for kind := range f.BldName {
			if v201RosterMiasmaBuilding(kind) {
				f.BldDesc[kind] = fmt.Sprintf("%s %s", f.BldDesc[kind], "완성되면 주변 4칸 적 지상 유닛의 이동 속도 20%·일반 공격 피해 15% 감소. 같은 독기는 중첩되지 않습니다.")
			}
		}
		f.BldDesc[BTownCenter] = fmt.Sprintf("%s %s", f.BldDesc[BTownCenter], "은폐·땅속 은신 탐지 반경 8칸.")
		f.BldDesc[BWonder] = fmt.Sprintf("%s %s", f.BldDesc[BWonder], "은폐·땅속 은신 탐지 반경 8칸.")
		f.BldDesc[BMining] = fmt.Sprintf("%s %s", f.BldDesc[BMining], "기술 레벨 2부터 은폐·땅속 은신 탐지 반경 8칸.")
	})
}
