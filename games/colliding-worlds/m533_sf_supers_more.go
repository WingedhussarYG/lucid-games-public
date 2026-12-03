package main

func sfsupAir(key, name, desc string, col RGB) SFSuper {
	return SFSuper{Key: key, Name: name, Desc: desc, Bld: BAirbase, Age: 2, Cost: Cost{G: 100}, Cool: 150,
		Kind: SupStrike, Dmg: 130, Radius: 3.5, Delay: 3, Count: 6, Col: col}
}

func sfsupOrbit(key, name, desc string, col RGB) SFSuper {
	return SFSuper{Key: key, Name: name, Desc: desc, Bld: BWonder, Age: 3, Cost: Cost{G: 300}, Cool: 360,
		Kind: SupStrike, Dmg: 300, Radius: 6, Delay: 4, Count: 10, Col: col}
}

func sfsupBig(key, name, desc string, dmg, rad, delay float64, col RGB) SFSuper {
	return SFSuper{Key: key, Name: name, Desc: desc, Bld: BWonder, Age: 3, Cost: Cost{G: 300, S: 300}, Cool: 420,
		Kind: SupStrike, Dmg: dmg, Radius: rad, Delay: delay, Count: 1, Col: col}
}

func sfsupBuff(key, name, desc string, col RGB) SFSuper {
	return SFSuper{Key: key, Name: name, Desc: desc, Bld: BCastle, Age: 2, Cost: Cost{G: 100}, Cool: 150,
		Kind: SupBuff, Dmg: 1.3, Radius: 6, Dur: 15, Col: col}
}

func sfsupStun(key, name, desc string, bk BKind, age int, rad, dur float64, col RGB) SFSuper {
	return SFSuper{Key: key, Name: name, Desc: desc, Bld: bk, Age: age, Cost: Cost{G: 150}, Cool: 240,
		Kind: SupStun, Radius: rad, Dur: dur, Col: col}
}

func sfsupCall(key, name, desc, unit string, n int, col RGB) SFSuper {
	return SFSuper{Key: key, Name: name, Desc: desc, Bld: BCastle, Age: 2, Cost: Cost{F: 150, G: 150}, Cool: 240,
		Kind: SupSummon, Unit: unit, Count: n, Dur: 45, Delay: 1, Col: col}
}

var sfMoreSupers = map[string][]SFSuper{

	"empire": {
		sfsupAir("stp_etr_bomb", "항목", "항목", hexc(0xff8040)),
		sfsupBig("stp_etr_boundless", "항목", "항목", 2400, 6.5, 6, hexc(0x60ff70)),
	},
	"rebels": {
		sfsupStun("stp_elb_ion", "항목", "항목", BCastle, 2, 5, 10, hexc(0x70c0ff)),
		sfsupOrbit("stp_elb_fleet", "항목", "항목", hexc(0xff6050)),
	},
	"republic": {
		sfsupAir("stp_dmc_bomb", "항목", "항목", hexc(0x80b8ff)),
		sfsupOrbit("stp_dmc_tanufe", "항목", "항목", hexc(0x5aa0ff)),
	},
	"marchleague": {
		sfsupAir("stp_marchleague_bomb", "항목", "항목", hexc(0xffa040)),
		sfsupOrbit("stp_marchleague_pasesog", "항목", "항목", hexc(0xff5030)),
	},
	"spacecorp": {
		sfsupAir("stp_spc_bomb", "항목", "항목", hexc(0xffb050)),
		sfsupOrbit("stp_spc_sipugar", "항목", "항목", hexc(0xff7030)),
	},
	"obsidianguild": {
		sfsupAir("stp_obg_bomb", "항목", "항목", hexc(0xff6020)),
		sfsupOrbit("stp_obg_contract", "항목", "항목", hexc(0xffa020)),
	},
	"crownsquad": {
		sfsupAir("stp_ecs_bomb", "항목", "항목", hexc(0xff5040)),
		sfsupBig("stp_ecs_zuzorad", "항목", "항목", 2400, 6.5, 7, hexc(0xff3020)),
	},
	"amberhivers": {
		sfsupAir("stp_kdc_bomb", "항목", "항목", hexc(0xd0a050)),
		sfsupOrbit("stp_kdc_sonic", "항목", "항목", hexc(0xe0c060)),
	},
	"kakaruku": {
		sfsupBuff("stp_kkr_rally", "항목", "항목", hexc(0x80e0ff)),
		sfsupOrbit("stp_kkr_bufari", "항목", "항목", hexc(0x50a0ff)),
	},
	"gavin": {
		sfsupAir("stp_gvn_strike", "항목", "항목", hexc(0xffe070)),
		sfsupOrbit("stp_gvn_defense", "항목", "항목", hexc(0xfff0a0)),
	},
	"reconcorps": {
		sfsupAir("stp_drc_bomb", "항목", "항목", hexc(0xff9050)),
		sfsupOrbit("stp_drc_cruiser", "항목", "항목", hexc(0xff6050)),
	},
	"remnant": {
		sfsupAir("stp_emg_bomb", "항목", "항목", hexc(0xff8040)),
		sfsupOrbit("stp_emg_starkingcit", "항목", "항목", hexc(0x60ff70)),
	},
	"resistance": {
		sfsupAir("stp_dfs_bomb", "항목", "항목", hexc(0xffa040)),
		{Key: "stp_dfs_patumi", Name: "항목", Desc: "", Bld: BWonder, Age: 3,
			Cost: Cost{G: 300}, Cool: 360, Kind: SupBeam, Dmg: 600, Radius: 2.5, Delay: 2, Dur: 4, Col: hexc(0xd0e8ff)},
	},
	"yamin": {
		sfsupBuff("stp_yam_roar", "항목", "항목", hexc(0xd09050)),
		sfsupOrbit("stp_yam_mamosab", "항목", "항목", hexc(0xffb060)),
	},
	"bronzex": {
		sfsupStun("stp_bronzex_buzz", "항목", "항목", BAirbase, 2, 4, 8, hexc(0xa0ff60)),
		sfsupOrbit("stp_bronzex_aggressor", "항목", "항목", hexc(0x90ff40)),
	},

	"iloin": {
		sfsupAir("bdac_iloin_orbital", "항목", "항목", hexc(0xffd070)),
		sfsupBig("bdac_iloin_ion", "항목", "항목", 2200, 6, 6, hexc(0x60c0ff)),
	},
	"ibrebel": {
		sfsupAir("bdac_ibrebel_vapor", "항목", "항목", hexc(0x80ff40)),
		sfsupBig("bdac_ibrebel_nuke", "항목", "항목", 2200, 6, 8, hexc(0xffe0a0)),
	},
	"kabilareap": {
		sfsupAir("bdac_khv_storm", "항목", "항목", hexc(0xc080ff)),
		sfsupBig("bdac_khv_rift", "항목", "항목", 2200, 6, 6, hexc(0xa040ff)),
	},

	"capasia": {
		sfsupCall("ryp_cap_muzobi", "항목", "항목", "cap_muzobi", 4, hexc(0xe0c080)),
		sfsupStun("ryp_cap_hawk", "항목", "항목", BWonder, 3, 6, 15, hexc(0x70e090)),
	},
	"velokia": {
		sfsupBuff("ryp_vel_terror", "항목", "항목", hexc(0xff5030)),
		sfsupBig("ryp_vel_defedin", "항목", "항목", 2000, 6, 7, hexc(0xff8030)),
	},
	"eva": {
		sfsupCall("ryp_evx_manisez", "항목", "항목", "evx_manisez_elite", 4, hexc(0xff5040)),
		{Key: "ryp_evx_beamgun", Name: "항목", Desc: "", Bld: BWonder, Age: 3,
			Cost: Cost{G: 250}, Cool: 300, Kind: SupBeam, Dmg: 450, Radius: 2.5, Delay: 2, Dur: 6, Col: hexc(0xffd040)},
	},
}

func init() {
	for key, list := range sfMoreSupers {
		list := list
		sfAddUnits(key, func(f *SFFaction) {
			f.Supers = append(f.Supers, list...)
		})
	}
}
