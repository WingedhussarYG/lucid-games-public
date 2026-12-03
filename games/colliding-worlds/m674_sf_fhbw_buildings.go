package main

func vupoBuildingNames(fac string) map[BKind]string {
	m := map[BKind]string{BTownCenter: "시설", BHouse: "시설", BMill: "시설", BLumber: "시설", BMining: "시설", BFarm: "시설", BNursery: "시설", BDock: "시설", BBarracks: "시설", BArchery: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설", BBlacksmith: "시설", BUniversity: "시설", BMarket: "시설", BMonastery: "시설", BCastle: "시설", BSpecA: "시설", BSpecB: "시설", BTech: "시설", BWonder: "시설", BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BWall: "시설", BGate: "시설", BPalisade: "시설", BPalGate: "시설", BPowerGen: "시설", BShieldGen: "시설"}
	var extra map[BKind]string
	switch fac {
	case "fhb_deep":
		extra = map[BKind]string{BTownCenter: "시설", BHouse: "시설", BMill: "시설", BLumber: "시설", BMining: "시설", BFarm: "시설", BNursery: "시설", BDock: "시설", BBarracks: "시설", BArchery: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설", BBlacksmith: "시설", BUniversity: "시설", BMarket: "시설", BMonastery: "시설", BCastle: "시설", BSpecA: "시설", BSpecB: "시설", BTech: "시설", BWonder: "시설", BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BWall: "시설", BGate: "시설", BPowerGen: "시설", BShieldGen: "시설"}
	case "fhb_orius":
		extra = map[BKind]string{BTownCenter: "시설", BHouse: "시설", BMill: "시설", BLumber: "시설", BMining: "시설", BFarm: "시설", BNursery: "시설", BDock: "시설", BBarracks: "시설", BArchery: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설", BBlacksmith: "시설", BUniversity: "시설", BMarket: "시설", BMonastery: "시설", BCastle: "시설", BSpecA: "시설", BSpecB: "시설", BTech: "시설", BWonder: "시설", BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BWall: "시설", BGate: "시설", BPowerGen: "시설", BShieldGen: "시설"}
	case "fhb_giants":
		extra = map[BKind]string{BTownCenter: "시설", BHouse: "시설", BMill: "시설", BLumber: "시설", BMining: "시설", BFarm: "시설", BNursery: "시설", BDock: "시설", BBarracks: "시설", BArchery: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설", BBlacksmith: "시설", BUniversity: "시설", BMarket: "시설", BMonastery: "시설", BCastle: "시설", BSpecA: "시설", BSpecB: "시설", BTech: "시설", BWonder: "시설", BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BWall: "시설", BGate: "시설", BPowerGen: "시설", BShieldGen: "시설"}
	}
	for k, n := range extra {
		m[k] = n
	}
	return m
}

func vupoBuildingDescs() map[BKind]string {
	return map[BKind]string{
		BMonastery: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설", BSpecA: "시설", BSpecB: "시설", BTech: "시설", BBlacksmith: "시설", BPowerGen: "시설", BShieldGen: "시설", BNursery: sfPenDesc("항목"),
	}
}
