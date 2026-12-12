package main

var r24aFortress = map[string][]string{
	"cw_allies":   {"sofi_gesupo", "sofi_frogman", "sofi_dapina", "sofi_mezogi", "sofi_ccommando"},
	"cw_soviets":  {"poza_gizatob", "poza_lulana", "poza_dozasa", "poza_vampcorps", "poza_mindcommando", "poza_zulekan"},
	"cw_vampires": {"cwv_prime", "cwv_virus"},
	"cw_panasia":  {"kabu_mapugu", "kabu_sibubu", "kabu_duvinok"},
}

var r24aMerged = map[string]BKind{
	"sofi_tisavav": BBarracks, "sofi_javelin": BBarracks,
	"sofi_great_suit": BStable, "sofi_vozake": BStable, "sofi_teforu": BStable, "sofi_pafuguz": BStable, "sofi_sovizog": BStable,
}

var r24aLegacy = map[string]BKind{
	"sofi_tisavav": BArchery, "sofi_javelin": BArchery,
	"sofi_great_suit": BSiege, "sofi_vozake": BSiege, "sofi_teforu": BSiege, "sofi_pafuguz": BSiege, "sofi_sovizog": BSiege,
}

var sfMergedBld = map[string]map[BKind]BKind{
	"cw_allies": {BArchery: BBarracks, BSiege: BStable},
}

func sfMergedInto(f *SFFaction, k BKind) (BKind, bool) {
	if f == nil {
		return 0, false
	}
	to, ok := sfMergedBld[f.Key][k]
	return to, ok
}

func sfTechAtMerged(c *CivData, tb, k BKind) bool {
	to, ok := sfMergedInto(sfOf(c), tb)
	return ok && to == k
}

func sfLegacyLineAt(c *CivData, l Line, k BKind) bool {
	to, ok := sfMergedInto(sfOf(c), k)
	if !ok || l.Bld != to || len(l.Tiers) == 0 || len(l.Tiers[0]) == 0 {
		return false
	}
	su := sfUnitByID[l.Tiers[0][0]]
	if su == nil {
		return false
	}
	old, ok := r24aLegacy[su.Key]
	return ok && old == k
}

func sfAgeNeedMerged(f *SFFaction, kinds []BKind) []BKind {
	if f == nil || len(sfMergedBld[f.Key]) == 0 {
		return kinds
	}
	n := 0
	for _, k := range kinds {
		if sfBldOK(f, k) {
			n++
		}
	}
	if n >= 2 {
		return kinds
	}
	out := make([]BKind, 0, len(kinds))
	have := map[BKind]bool{}
	for _, k := range kinds {
		if to, ok := sfMergedInto(f, k); ok {
			k = to
		}
		if !have[k] {
			have[k] = true
			out = append(out, k)
		}
	}
	return out
}

// sfAgeNeedSubs: buildings that stand in for the tier-up list when a faction can build fewer than
// two of its entries (e.g. the 3→4 list for factions without a siege works, shrine or special hall).
// Ordered from the most "late-tier" building down; only kinds the faction can build by then are used.
var sfAgeNeedSubs = []BKind{BTech, BShieldGen, BAirbase, BPowerGen, BMarket, BBlacksmith, BStable, BArchery, BDock}

// sfBldReachable: the civ can build k at this tier, and so can it build every prerequisite on the way.
func sfBldReachable(c *CivData, age int, k BKind) bool {
	for depth := 0; k >= 0 && depth < 8; depth++ {
		if k != BTownCenter && !c.HasBuilding(sfBldData(k)) || bdefs[k].Age > age {
			return false
		}
		req := bdefs[k].Req
		if f := sfOf(c); f != nil {
			if r, ok := f.BldReq[k]; ok {
				req = r
			}
		}
		k = req
	}
	return k < 0
}

// sfAgeNeedBuildable: the tier-up "2 of these" list an SF faction actually gets. The list shown and the
// list AgeReady counts are both this one: kinds the civ cannot build (or not yet at this tier) are
// dropped (prerequisites included), and if fewer than two remain, buildable substitutes are added so the requirement can be met
// without falling back to the stronghold alternative.
func sfAgeNeedBuildable(c *CivData, age int, kinds []BKind) []BKind {
	if c == nil || len(kinds) == 0 {
		return kinds
	}
	kinds = sfAgeNeedMerged(sfOf(c), kinds)
	// an entry counts only when the faction can build it by this tier together with its own
	// prerequisites: e.g. the 비룡 둥지 / 맹금 횃대 of fwc_talons, fwc_aurelian, fwc_transylvania and
	// fwc_veinguard needs their shrine, a tier-3 building, so it is not offered for tier 2→3
	f := sfOf(c)
	can := func(k BKind) bool {
		return c.HasBuilding(sfBldData(k)) && bdefs[k].Age <= age && sfBldReachable(c, age, k) && (f == nil || sfBldOK(f, k))
	}
	out := make([]BKind, 0, len(kinds)+2)
	have := map[BKind]bool{}
	for _, k := range kinds {
		if can(k) && !have[k] {
			have[k] = true
			out = append(out, k)
		}
	}
	for _, k := range sfAgeNeedSubs {
		if len(out) >= 2 {
			break
		}
		if can(k) && !have[k] {
			have[k] = true
			out = append(out, k)
		}
	}
	return out
}

func init() {
	for fac := range r24aFortress {
		sfAddUnitsLast(fac, r24aZRAFinal)
	}
}

func r24aZRAFinal(f *SFFaction) {
	for _, key := range r24aFortress[f.Key] {
		if su := f.byKey[key]; su != nil {
			su.Bld = BCastle
			su.Note = ""
		}
	}
	switch f.Key {
	case "cw_allies":
		for key, b := range r24aMerged {
			if su := f.byKey[key]; su != nil {
				su.Bld = b
				su.Note = ""
			}
		}
		if f.NoBld == nil {
			f.NoBld = map[BKind]bool{}
		}
		f.NoBld[BArchery], f.NoBld[BSiege] = true, true
		delete(f.BldReq, BArchery)
		delete(f.BldReq, BSiege)
		f.BldDesc[BCastle] = ""
		f.BldDesc[BBarracks] = ""
		f.BldDesc[BStable] = ""
		f.BldDesc[BArchery] = ""
		f.BldDesc[BSiege] = ""
	case "cw_soviets":
		f.BldDesc[BCastle] = ""
	case "cw_vampires":
		f.BldDesc[BCastle] = ""
		f.BldDesc[BBarracks] = ""
	case "cw_panasia":
		f.BldDesc[BCastle] = ""
		f.BldDesc[BBarracks] = ""
	}
}
