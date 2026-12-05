package main

import (
	"fmt"
)

const qsAOrigin = ""

const (
	qsAEmp = iota
	qsAReb
	qsARep
	qsACIS
)

func qsAU(f *SFFaction, key string, name string, r Role, b BKind, age int, line string, h float64, pow float64, desc string) *SFUnit {
	return f.U(SFUnit{Key: key, Name: name, Role: r, Bld: b, Age: age, Line: line, H: h, Pow: pow, Desc: desc})
}

func qsABldNames(temple, wonder string) map[BKind]string {
	return map[BKind]string{
		BTownCenter: "시설", BHouse: "시설", BMill: "시설", BLumber: "시설", BMining: "시설",
		BFarm: "시설", BNursery: "시설", BBarracks: "시설", BStable: "시설", BSiege: "시설",
		BAirbase: "시설", BDock: "시설", BMonastery: temple, BCastle: "시설", BBlacksmith: "시설",
		BUniversity: "시설", BMarket: "시설", BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설",
		BWall: "시설", BGate: "시설", BWonder: wonder, BSpecA: "시설",
	}
}

func qsABldDesc(temple, wonder string) map[BKind]string {
	return map[BKind]string{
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
		BMonastery:  temple + "",
		BCastle:     "시설",
		BBlacksmith: "시설",
		BUniversity: "시설",
		BMarket:     "시설",
		BTower:      "시설",
		BDefInf:     "시설",
		BDefVeh:     "시설",
		BDefAir:     "시설",
		BWonder:     fmt.Sprintf("%s. 문화 승리 모드에서는 가장 먼저 완성한 플레이어가 승리합니다.", wonder),
		BSpecA:      "시설",
	}
}
