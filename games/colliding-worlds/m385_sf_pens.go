package main

import "fmt"

var sfPenFlavor = map[string][2]string{
	"capasia":     {"항목", ""},
	"velokia":     {"항목", ""},
	"eva":         {"항목", ""},
	"crownsquad":  {"", ""},
	"reconcorps":  {"", ""},
	"remnant":     {"", ""},
	"resistance":  {"", ""},
	"irkein":      {"", ""},
	"leonard":     {"", ""},
	"kdaux":       {"", ""},
	"hellhost":    {"", ""},
	"fallenhet":   {"", ""},
	"hetebozan":   {"", ""},
	"guard":       {"", ""},
	"krasia":      {"", ""},
	"ironcohort":  {"", ""},
	"eltha":       {"", "항목"},
	"automata":    {"", ""},
	"kabilafleet": {"", ""},
	"barbarians":  {"", ""},
	"pactguard":   {"", ""},
}

func sfPenDesc(flavor string) string {
	return fmt.Sprintf("%s 가축을 넣어 두면 식량이 꾸준히 늡니다(우리 안에서 새끼는 태어나지 않습니다). 식량을 받습니다.", flavor)
}

func init() {
	for key, fl := range sfPenFlavor {
		fl := fl
		sfAddUnits(key, func(f *SFFaction) {
			delete(f.NoBld, BNursery)
			if f.BldName == nil {
				f.BldName = map[BKind]string{}
			}
			if f.BldDesc == nil {
				f.BldDesc = map[BKind]string{}
			}
			if fl[0] != "" {
				f.BldName[BNursery] = fl[0]
			}
			f.BldDesc[BNursery] = sfPenDesc(fl[1])
		})
	}
}
