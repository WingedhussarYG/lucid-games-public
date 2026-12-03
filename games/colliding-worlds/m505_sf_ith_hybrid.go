package main

func scpHybrids(f *SFFaction) {
	h := func(u SFUnit) {
		u.Bld = BSpecB
		if u.Src == "" {
			u.Src = "campaign"
		}
		if u.Age == 0 {
			u.Age = 3
		}
		f.U(u)
	}
	pur := hexc(0xa080ff)
	h(SFUnit{Key: "irk_hybrid_pefele", Name: "항목", Role: RMelee, H: 2.0, Pow: 4.5, HP: 520, ProjCol: pur, Note: "",
		Desc: ""})
	h(SFUnit{Key: "irk_hybrid_destroyer", Name: "항목", Role: RHeavyInf, H: 2.0, Pow: 4, HP: 480, AA: 1, Blast: 1.0, Proj: 11, ProjCol: pur, Hover: true, Note: "",
		Desc: ""})
	h(SFUnit{Key: "irk_hybrid_dominator", Name: "항목", Role: RMelee, H: 2.6, Pow: 7, HP: 950, Blast: 0.6, ProjCol: pur, Note: "",
		Desc: ""})
	h(SFUnit{Key: "irk_hybrid_nemesis", Name: "항목", Role: RCaster, H: 2.0, Pow: 3, Hover: true, Src: "coop", Note: "",
		Desc: ""})
	h(SFUnit{Key: "irk_hybrid_behemoth", Name: "항목", Role: RSuper, H: 6.0, Pow: 0.9, Rng: 1.5, ProjCol: pur, Note: "",
		Desc: ""})
	h(SFUnit{Key: "irk_maar", Name: "항목", Role: RHero, Hero: true, H: 2.5, Pow: 1.8, Rng: 5, Proj: 11, AA: 1, ProjCol: hexc(0xd060ff), Hover: true, Note: "",
		Desc: ""})
	h(SFUnit{Key: "irk_pafogu", Name: "항목", Role: RHero, Hero: true, Pow: 1.4, Rng: 5, Proj: 9, AA: 1, ProjCol: pur, Note: "",
		Desc: ""})
	h(SFUnit{Key: "irk_gibu", Name: "항목", Role: RSuper, Hero: true, H: 8.0, Pow: 1.3, Rng: 8, Proj: 9, AA: 1, ProjCol: hexc(0xff3020), Hover: true, Note: "",
		Desc: ""})
	h(SFUnit{Key: "irk_null_thrasher", Name: "항목", Role: RArtillery, H: 4.2, Pow: 2.5, Spd: 0.25, AA: 1, Proj: 9, ProjCol: hexc(0xff3020), Note: "",
		Desc: ""})
	x := func(u SFUnit) {
		if u.Src == "" {
			u.Src = "coop"
		}
		if u.Age == 0 {
			u.Age = 3
		}
		u.Bld = BSpecB
		f.U(u)
	}
	teal := hexc(0x40f0d0)
	x(SFUnit{Key: "irk_xn_ambusher", Name: "항목", Role: RAntiArmor, AA: 1, H: 1.3, Pow: 1.8, Hover: true, Proj: 9, ProjCol: teal, Note: "",
		Desc: ""})
	x(SFUnit{Key: "irk_xn_nubigof", Name: "항목", Role: RWalker, H: 1.5, Pow: 1.8, Arm: [2]float64{2, 3}, Proj: 9, ProjCol: teal, Note: "",
		Desc: ""})
	x(SFUnit{Key: "irk_xn_void_array", Name: "항목", Role: RAirTrans, H: 1.5, Note: "",
		Desc: ""})
	x(SFUnit{Key: "irk_xn_watcher", Name: "항목", Role: RDetector, H: 0.75, Note: "",
		Desc: ""})
	x(SFUnit{Key: "irk_xn_abductor", Name: "항목", Role: RGunship, AA: 1, H: 1.5, Pow: 1.2, Proj: 9, ProjCol: hexc(0xc070ff), Src: "campaign", Note: "",
		Desc: ""})
	x(SFUnit{Key: "irk_xn_caretaker", Name: "항목", Role: RWorker, H: 0.9, Hover: true, Src: "campaign", Note: "",
		Desc: ""})
	x(SFUnit{Key: "irk_xn_construct", Name: "항목", Role: RAssault, H: 3.6, Pow: 1.1, AA: 1, Proj: 9, ProjCol: teal, Src: "campaign", Note: "",
		Desc: ""})
}
