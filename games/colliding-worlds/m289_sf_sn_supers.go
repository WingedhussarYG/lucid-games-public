package main

func init() {
	for _, key := range []string{"sn_league", "sn_rebels", "sn_council"} {
		sfAddUnits(key, qgMonumentSupers)
	}
}

func qgMonumentSupers(f *SFFaction) {
	switch f.Key {
	case "sn_league":
		f.Supers = append(f.Supers, SFSuper{
			Key: "sn_fed_solar_system", Name: "항목", Bld: BWonder, Age: 3,
			Desc: "",
			Cost: Cost{W: 150, G: 300}, Cool: 360, Kind: SupBeam, Dmg: 320, Radius: 2.5, Delay: 5, Dur: 6, Col: hexc(0xffdf80),
		})
	case "sn_rebels":
		f.Supers = append(f.Supers, SFSuper{
			Key: "sn_nz_solar_ray", Name: "항목", Bld: BWonder, Age: 3,
			Desc: "",
			Cost: Cost{G: 350, S: 250}, Cool: 420, Kind: SupBeam, Dmg: 480, Radius: 2.1, Delay: 6, Dur: 5, Col: hexc(0xff74ae),
		})
	case "sn_council":
		f.Supers = append(f.Supers, SFSuper{
			Key: "sn_bt_satellite_support", Name: "항목", Bld: BWonder, Age: 3,
			Desc: "",
			Cost: Cost{W: 150, G: 300}, Cool: 360, Kind: SupStrike, Dmg: 600, Radius: 3.5, Delay: 5, Count: 2, Col: hexc(0x8cecff),
		})
	}
}
