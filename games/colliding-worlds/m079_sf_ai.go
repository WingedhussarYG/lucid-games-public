package main

import "strings"

type aiStep struct {
	k    BKind
	n    int
	cond bool
}

func sfAIPrefs(f *SFFaction) []string {
	rank := func(r Role) int {
		switch r {
		case RTrooper, RMelee, RBeast:
			return 0
		case RAntiArmor, RMounted, RLightVeh, RWalker, RHeavyInf:
			return 1
		case RFighter, RTank, RAntiAir, RGunship:
			return 2
		case RBomber, RArtillery, RMobileAA, RAssault, RDuelist, RElite, RSniper:
			return 3
		case RCapital, RSuper, RHero:
			return 5
		case RNavalLight, RNaval, RNavalHeavy, RNavalAA:
			return 4
		}
		return -1
	}
	type kr struct {
		k string
		r int
	}
	var ks []kr
	for _, l := range f.lines {
		su := sfUnitByID[l.Tiers[0][0]]
		if su == nil {
			continue
		}
		r := rank(su.Role)
		if r < 0 || l.Bld == BNursery {
			continue
		}
		ks = append(ks, kr{l.Key, r})
	}
	var out []string
	for r := 0; r <= 5; r++ {
		for _, x := range ks {
			if x.r == r {
				out = append(out, x.k)
			}
		}
	}
	return out
}

func (a *AI) sfBuildSteps(g *Game, p *Player, s *aiState, nv int, water bool, prodN int) []aiStep {
	ore := p.Res[RStone]
	pk := sfPowerGenKind(p)
	if pk < 0 {
		pk = BPowerGen
	}
	return []aiStep{
		{BMill, 1, nv >= 9},
		{BBarracks, 1, nv >= 12},
		{BNursery, 1, nv >= 14 && len(s.herds) > 0},
		{BDock, 1, water && nv >= 15},
		{BBlacksmith, 1, p.Age >= 1},
		{BMonastery, 1, p.Age >= bdefs[BMonastery].Age && g8RelicMode(g)},
		{BStable, 1, p.Age >= 1},
		{BAirbase, 1, p.Age >= 1 && nv >= 22},
		{BDefInf, 1 + a.Diff/2, p.Age >= 1 && ore > 150},
		{BMarket, 1, p.Age >= 1 && nv >= 26},
		{pk, 1, p.Age >= max(1, bdefs[pk].Age) && nv >= 24},
		{BTownCenter, 1 + a.Diff/2, p.Age >= 2 && nv >= 30},
		{BMonastery, 1, p.Age >= 2},
		{BWonder, 1, p.Age >= 3 && a.culture},
		{BUniversity, 1, p.Age >= 2 && nv >= 32},
		{BTech, 1, p.Age >= 1 && nv >= 28},
		{BSiege, 1, p.Age >= 2 && !a.wonderMode},
		{BShieldGen, 1, p.Age >= 2},
		{BDefAir, 1 + a.Diff/2, p.Age >= 2 && ore > 200},
		{BDefVeh, 1 + a.Diff/2, p.Age >= 2 && ore > 250},
		{BCastle, 1, p.Age >= 2 && a.Diff >= 1 && !a.wonderMode},
		{BSpecA, 1, p.Age >= 2 && a.Diff >= 1 && nv >= 30},

		{BWonder, 1, p.Age >= 3 && (a.wonderMode || a.culture || a.Diff >= 2 && p.Res[3] > 1200 && p.Res[2] > 1500 && len(sfSupers(p)) > 0)},
		{BStable, prodN, p.Age >= 2},
		{BAirbase, prodN, p.Age >= 2},
		{BBarracks, prodN, p.Age >= 2},
		{BSpecB, 1, p.Age >= 3 && a.Diff >= 2},
		{BShieldGen, 2, p.Age >= 3 && ore > 300},
		{BPowerGen, 2, p.Age >= 2},
		{BSiege, prodN, p.Age >= 3},
		{BDefVeh, 2 + a.Diff, p.Age >= 3 && ore > 400},
		{BDefAir, 2 + a.Diff, p.Age >= 3 && ore > 400},
	}
}

func sfAIPrio() {
	for _, t := range sfTechSpecs {
		pr := 12
		switch t.bld {
		case BTownCenter, BMill, BLumber, BMining:
			pr = 2 + t.age
		case BMarket:
			pr = 9
		}
		if strings.Contains(t.name, "방어 시설") || t.id == 70083 {
			pr = 14
		}
		aiTechPrio[t.id] = pr
	}
}
