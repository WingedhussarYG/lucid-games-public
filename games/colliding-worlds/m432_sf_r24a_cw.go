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
