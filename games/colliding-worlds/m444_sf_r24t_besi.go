package main

func r24tGroundCart(id int) bool {
	su := sfUnitByID[id]
	return su != nil && su.Role == RTrader && su.Bld == BMarket && r24tFantasySF(su.f)
}

func r24tShipTune(u *UnitData) {
	u.Cat = "ship"
	u.Fly = false
	u.Armors = [][2]int{{clsMelee, int(u.MA)}, {clsPierce, int(u.PA)}, {clsShip, 0}}
}

func init() {
	ship := func(faction, name, desc string, h float64) {
		sfAddUnitsLast(faction, func(f *SFFaction) {
			for _, su := range f.Units {
				if su.Role == RTrader && su.Bld == BDock {
					return
				}
			}
			key := f.Key
			if key == "hellhost" {
				key = "gada"
			}
			f.U(SFUnit{Key: key + "_tradeboat", Name: name, Desc: desc, Role: RTrader, Bld: BDock, H: h, Size: 1, Src: "game",
				Note: "", Tune: r24tShipTune})
		})
	}
	ship("fva_valentine", "항목", "항목", 2.0)
	ship("fva_tribes", "항목", "항목", 2.0)
	for _, k := range []string{"fva_warlords", "fva_nightwood", "fva_infernal"} {
		ship(k, "항목", "항목", 2.0)
	}
	ship("hellhost", "항목", "항목", 2.0)

}
