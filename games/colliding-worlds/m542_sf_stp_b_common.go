package main

const qsBOrigin = ""

func qsBBldNames(over map[BKind]string) map[BKind]string {
	n := map[BKind]string{
		BTownCenter: "시설", BHouse: "시설", BMill: "시설", BLumber: "시설", BMining: "시설",
		BFarm: "시설", BNursery: "시설", BBarracks: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설",
		BDock: "시설", BMonastery: "시설", BCastle: "시설", BBlacksmith: "시설", BUniversity: "시설", BMarket: "시설",
		BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BWall: "시설", BGate: "시설", BSpecA: "시설",
	}
	for k, v := range over {
		n[k] = v
	}
	return n
}

func qsBBldDescs(over map[BKind]string) map[BKind]string {
	n := map[BKind]string{
		BTownCenter: "시설",
		BHouse:      "시설",
		BMill:       "시설",
		BLumber:     "시설",
		BMining:     "시설",
		BFarm:       "시설",
		BNursery:    "시설",
		BBarracks:   "시설",
		BStable:     "시설",
		BSiege:      "시설",
		BAirbase:    "시설",
		BDock:       "시설",
		BMonastery:  "시설",
		BCastle:     "시설",
		BBlacksmith: "시설",
		BUniversity: "시설",
		BMarket:     "시설",
		BTower:      "시설",
		BDefInf:     "시설",
		BDefVeh:     "시설",
		BDefAir:     "시설",
		BSpecA:      "시설",
		BWonder:     "시설",
	}
	for k, v := range over {
		n[k] = v
	}
	return n
}
