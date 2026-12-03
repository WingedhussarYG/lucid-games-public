package main

var r24bScout = map[string]string{

	"eva": "evx_scout",

	"exilefleet": "hxf_chopper",
	"synod":      "has_ghost",

	"cw_allies":   "sofi_dog",
	"cw_soviets":  "poza_dog",
	"cw_panasia":  "kabu_burst",
	"cw_vampires": "cwv_initiate",

	"kabilavanguard": "kvg_kavilastrider",

	"obsidianguild": "obg_scout",
	"marchleague":   "marchleague_scout",
	"empire":        "etr_scout",
	"crownsquad":    "ecs_scout",
	"amberhivers":   "kdc_scout",
	"reconcorps":    "drc_scout",
	"rebels":        "elb_scout",
	"remnant":       "emg_scout",
	"republic":      "dmc_scout",
	"resistance":    "dfs_scout",
	"bronzex":       "bronzex_scout",

	"fva_tribes": "fva_tribes_raider",

	"kdaux":       "kax_cultist",
	"fallenhet":   "fhr_rusitet",
	"hetebozan":   "het_ranger",
	"guard":       "enf_sentinel",
	"krasia":      "krs_servo_skull",
	"automata":    "sac_reromi",
	"kabilafleet": "kmn_nemiko",
	"barbarians":  "barbarian_takitib",
	"eltha":       "elt_sasokim",
}

func init() {
	for fac, key := range r24bScout {
		fac, key := fac, key
		sfAddUnits(fac, func(f *SFFaction) {
			if fac == "eva" && f.byKey["evx_scout"] == nil {
				publicRegisterUnit(f, 654451186, "evx_scout", "")
			}
			f.ScoutKey = key
		})
	}

	g9FootTab["evx_scout"] = 0.33
}

func r24bScoutPick(su *SFUnit) bool {
	return su != nil && su.f != nil && su.U != nil && r24bScout[su.f.Key] == su.Key &&
		su.U.Spd > 0 && su.U.Cat != "ship" && su.Bld >= 0 && su.Bld < NumBKinds
}
