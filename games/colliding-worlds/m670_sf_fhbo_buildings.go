package main

func gaviBuildingNames(key string) map[BKind]string {
	n := map[BKind]string{BTownCenter: "시설", BHouse: "시설", BMill: "시설", BLumber: "시설", BMining: "시설", BFarm: "시설", BNursery: "시설", BDock: "시설", BBarracks: "시설", BArchery: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설", BBlacksmith: "시설", BUniversity: "시설", BMarket: "시설", BMonastery: "시설", BCastle: "시설", BSpecA: "시설", BSpecB: "시설", BTech: "시설", BWonder: "시설", BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BPalisade: "시설", BPalGate: "시설", BWall: "시설", BGate: "시설", BPowerGen: "시설", BShieldGen: "시설"}
	var changes map[BKind]string
	switch key {
	case "fhb_romulia":
		changes = map[BKind]string{BTownCenter: "시설", BBarracks: "시설", BArchery: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설", BMonastery: "시설", BCastle: "시설", BSpecA: "시설", BSpecB: "시설", BTech: "시설", BWonder: "시설", BDefVeh: "시설", BPowerGen: "시설", BShieldGen: "시설"}
	case "fhb_seonhwan":
		changes = map[BKind]string{BTownCenter: "시설", BHouse: "시설", BMill: "시설", BMining: "시설", BBarracks: "시설", BArchery: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설", BMonastery: "시설", BCastle: "시설", BSpecA: "시설", BSpecB: "시설", BTech: "시설", BWonder: "시설", BWall: "시설", BGate: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BPowerGen: "시설", BShieldGen: "시설"}
	case "fhb_silien":
		changes = map[BKind]string{BTownCenter: "시설", BHouse: "시설", BLumber: "시설", BMining: "시설", BBarracks: "시설", BArchery: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설", BMonastery: "시설", BCastle: "시설", BSpecA: "시설", BSpecB: "시설", BTech: "시설", BWonder: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BPowerGen: "시설", BShieldGen: "시설"}
	case "fhb_halfmen":
		changes = map[BKind]string{BTownCenter: "시설", BHouse: "시설", BMill: "시설", BMining: "시설", BBarracks: "시설", BArchery: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설", BBlacksmith: "시설", BMonastery: "시설", BCastle: "시설", BSpecA: "시설", BSpecB: "시설", BTech: "시설", BWonder: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BPowerGen: "시설", BShieldGen: "시설"}
	}
	for k, v := range changes {
		n[k] = v
	}
	return n
}
