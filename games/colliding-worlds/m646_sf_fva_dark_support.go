package main

func init() {
	for _, entry := range []struct {
		fac, pen string
		support  SFSuper
	}{
		{"fva_warlords", "", SFSuper{
			Key: "wcD_plaguehost_march", Name: "항목", Desc: "",
			Bld: BWonder, Age: 3, Cost: Cost{F: 150, G: 200}, Cool: 240,
			Kind: SupSummon, Unit: "fva_warlords_ravener", Count: 6, Dur: 60, Col: hexc(0x55e9ae),
		}},
		{"fva_nightwood", "", SFSuper{
			Key: "wcD_zikikar_guard", Name: "항목", Desc: "",
			Bld: BWonder, Age: 3, Cost: Cost{F: 150, G: 200}, Cool: 240,
			Kind: SupSummon, Unit: "fva_nightwood_segiku", Count: 4, Dur: 60, Col: hexc(0xa3c7ff),
		}},
		{"fva_infernal", "", SFSuper{
			Key: "wcD_kafa_bombardment", Name: "항목", Desc: "",
			Bld: BWonder, Age: 3, Cost: Cost{W: 100, G: 250}, Cool: 240,
			Kind: SupStrike, Dmg: 240, Radius: 4, Delay: 2.5, Count: 1, Col: hexc(0x9cf43d),
		}},
	} {
		entry := entry
		sfAddUnits(entry.fac, func(f *SFFaction) {
			f.Supers = append(f.Supers, entry.support)
			if f.BldDesc == nil {
				f.BldDesc = map[BKind]string{}
			}
			f.BldDesc[BNursery] = sfPenDesc(entry.pen)
		})
	}
}
