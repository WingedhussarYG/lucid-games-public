package main

// These yards had support craft but lost their four combat lines when the
// public units were separated from their original art. Keep the roster
// independent of mesh availability, localisation and file loading order.
var publicFleetYards = [...]string{
	"automata", "barbarians", "blightform", "capasia", "columbia", "eltha",
	"eva", "exilefleet", "fallenhet", "guard", "hellhost", "hetebozan",
	"ibrebel", "iloin", "irkein", "ironcohort", "kabilafleet", "kabilareap",
	"kabilavanguard", "kdaux", "krasia", "leonard", "pactguard", "synod", "velokia",
}

var publicFleetTiers = map[string]int{}

func init() {
	for _, key := range publicFleetYards {
		sfAddUnitsLast(key, publicBuildFleet)
	}
}

// A tier is an upgrade of the same dock button. Age 0 is the opening age.
// The two siege hulls are both available in the final age, in sequence.
func publicBuildFleet(f *SFFaction) {
	type hull struct {
		age    int
		height float64
	}
	add := func(suffix string, role Role, versions ...hull) {
		line := f.Key + "_" + suffix
		for i, v := range versions {
			key := line + [...]string{"", "_2", "_3"}[i]
			f.U(SFUnit{Key: key, Role: role, Bld: BDock, Age: v.age, Line: line, H: v.height, Pow: 1 + float64(i)*.25})
			publicFleetTiers[key] = i + 1
		}
	}
	add("coastal", RNavalLight, hull{1, 2.8}, hull{2, 2.9}, hull{3, 3})
	add("surface", RNaval, hull{2, 3.2}, hull{3, 3.2})
	add("siege_ship", RNavalHeavy, hull{3, 4}, hull{3, 4.2})
	add("escort_aa", RNavalAA, hull{2, 3}, hull{3, 3})
}

func publicFleetTier(su *SFUnit) int {
	if su == nil {
		return 0
	}
	return publicFleetTiers[su.Key]
}

func publicWarship(su *SFUnit) bool {
	return su != nil && su.Bld == BDock && su.Role >= RNavalLight && su.Role <= RNavalAA && su.U != nil && su.U.Cat == "ship" && su.U.Atk > 0 && !su.U.Fly
}

// The dock AI formerly looked for historical "galley" lines, which never
// match the faction line keys. Fill the least represented available combat
// line. Include pending construction so simultaneous orders can differ.
func publicFleetOrder(g *Game, p *Player, s *aiState, lines []Line) int {
	counts := map[string]int{}
	n := 0
	count := func(uid int) {
		su := sfUnitByID[uid]
		if !publicWarship(su) {
			return
		}
		key := su.Line
		if key == "" {
			key = su.Key
		}
		counts["sf:"+key]++
		n++
	}
	for _, e := range s.ships {
		if !e.Dead && e.U != nil {
			count(e.U.ID)
		}
	}
	for _, b := range s.bld[BDock] {
		for _, q := range b.BQueue {
			if q.Unit != 0 {
				count(q.Unit)
			}
		}
	}
	if n >= 4+3*p.Age {
		return 0
	}
	best, least := 0, n+1
	for _, l := range lines {
		if l.Bld != BDock || counts[l.Key] >= least {
			continue
		}
		tier := p.Tier[l.Key]
		if tier < 0 || tier >= len(l.Ages) || p.Age < l.Ages[tier] {
			continue
		}
		uid := p.LineUnit(l)
		su := sfUnitByID[uid]
		if !publicWarship(su) || !p.Civ.HasUnit(uid) || !p.CanAfford(p.UnitCost(su.U)) {
			continue
		}
		if ok, _ := g.unitNeed(p, uid); !ok {
			continue
		}
		best, least = uid, counts[l.Key]
	}
	return best
}
