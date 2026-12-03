package main

import (
	"fmt"
)

func qgBuildingNames(key string) map[BKind]string {
	prefix := ""
	hq := ""
	wonder := ""
	if key == "sn_rebels" {
		prefix = ""
		hq = ""
		wonder = ""
	}
	if key == "sn_council" {
		prefix = ""
		hq = ""
		wonder = ""
	}
	named := func(s string) string { return fmt.Sprintf("%s %s", prefix, s) }
	n := map[BKind]string{BTownCenter: hq, BHouse: named("항목"), BLumber: named("항목"), BMining: named("항목"), BMill: named("항목"), BFarm: named("항목"), BDock: named("항목"), BBarracks: named("항목"), BArchery: named("항목"), BStable: named("항목"), BBlacksmith: named("항목"), BMarket: named("항목"), BMonastery: named("항목"), BUniversity: named("항목"), BSiege: named("항목"), BCastle: named("항목"), BTower: named("항목"), BWonder: wonder, BPalisade: named("항목"), BPalGate: named("항목"), BWall: named("항목"), BGate: named("항목"), BBombard: named("항목"), BFishTrap: named("항목"), BPasture: named("항목"), BFeitoria: named("항목"), BCaravanserai: named("항목"), BKrepost: named("항목"), BAirbase: named("항목"), BNursery: named("항목"), BDefInf: named("항목"), BDefVeh: named("항목"), BDefAir: named("항목"), BSpecA: named("항목"), BSpecB: named("항목"), BTech: named("항목"), BShieldGen: named("항목"), BPowerGen: named("항목"), BRANuclear: named("항목"), BRAVacuum: named("항목")}
	return n
}
func qgBuildingDescs(key string) map[BKind]string {
	d := map[BKind]string{}
	for k, n := range qgBuildingNames(key) {
		d[k] = fmt.Sprintf("%s. 유인 기동병기 진영에 맞춘 시설이며, 경제·생산·연구 기능은 해당 건물 역할을 따릅니다.", n)
	}
	d[BTownCenter] = ""
	d[BBarracks] = ""
	d[BMonastery] = ""
	d[BTech] = ""
	d[BAirbase] = ""
	d[BShieldGen] = ""
	d[BPowerGen] = ""

	switch key {
	case "sn_league":
		d[BNursery] = sfPenDesc("항목")
	case "sn_rebels":
		d[BNursery] = sfPenDesc("항목")
	case "sn_council":
		d[BNursery] = sfPenDesc("항목")
	}
	switch key {
	case "sn_league":
		d[BWonder] = ""
	case "sn_rebels":
		d[BWonder] = ""
	case "sn_council":
		d[BWonder] = ""
	}
	return d
}
