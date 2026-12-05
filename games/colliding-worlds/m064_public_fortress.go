package main

func publicStaffFortress(f *SFFaction) {
	for _, unit := range f.Units {
		if unit.Bld == BCastle && publicFortressUnit(unit) && unit.Role != RLeader && unit.Role != RHerd && !zraV17MorphOnly(unit.Key) && !ith17MorphOnly[unit.Key] {
			return
		}
	}
	f.U(SFUnit{Key: "public_field_officer_" + f.Key, Role: RHero, Hero: true, Bld: BCastle, Age: 2, HP: 260, Atk: 14, Time: 65, Cost: &Cost{F: 120, G: 95}})
}

func publicFortressUnit(su *SFUnit) bool {
	return su.Hero || su.Role == RHero || g8SingleKeys[su.Key] || v17LimitedArmour(su)
}

func publicBranchFacility(f *SFFaction, su *SFUnit) BKind {
	kind := BBarracks
	switch su.Role {
	case RFighter, RBomber, RGunship, RAirTrans, RCapital:
		kind = BAirbase
	case RNavalLight, RNaval, RNavalHeavy, RNavalAA, RTransport, RFisher:
		kind = BDock
	case RArtillery, RMobileAA, RTank, RWalker, RAssault, RSuper:
		kind = BSiege
	case RScout, RMounted, RBeast, RLightVeh:
		kind = BStable
	case RHeavyInf, RAntiAir, RAntiArmor, RSniper:
		kind = BArchery
	case RDuelist, RCaster, RMedic:
		kind = BMonastery
	}
	if !f.NoBld[kind] {
		return kind
	}
	for _, other := range []BKind{BBarracks, BArchery, BStable, BSiege, BAirbase, BDock, BTownCenter} {
		if !f.NoBld[other] {
			return other
		}
	}
	return BTownCenter
}

func publicCastleRecruit(p *Player, b *Ent, uid int) bool {
	su := sfUnitByID[uid]
	if su == nil || !publicFortressUnit(su) || b.BK != BCastle || !p.Civ.HasUnit(uid) {
		return false
	}
	for _, line := range LinesFor(p.Civ) {
		tier := p.Tier[line.Key]
		if line.Bld != b.BK || tier < 0 || tier >= len(line.Tiers) || p.Age < line.Ages[tier] {
			continue
		}
		for _, id := range line.Tiers[tier] {
			if id == uid {
				return true
			}
		}
	}
	return false
}
