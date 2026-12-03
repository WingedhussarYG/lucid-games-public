package main

import "strconv"

var publicAbilities = [...]string{
	"지역 교란",
	"충격 방출",
	"집중 타격",
	"지휘권 탈취",
	"응급 회복",
	"전력 증강",
	"상태 교란",
	"광학 차폐",
	"지원 호출",
	"위치 도약",
	"집결 유도",
	"노출 탐색",
	"구조 전환",
	"현장 작전",
}
var publicSupers = [...]string{
	"광역 포격",
	"직선 방사",
	"예비대 파견",
	"합동 작전",
	"신호 억제",
	"상공 지원",
}

func publicAbilityTitles() {
	registry := map[string]int{}
	sequence := map[int]int{}
	for _, f := range sfDefs {
		for _, u := range f.Units {
			for _, a := range u.Abilities {
				if a == nil || a.Kind < 0 || a.Kind >= len(publicAbilities) {
					continue
				}
				idx, ok := registry[a.Key]
				if !ok {
					sequence[a.Kind]++
					idx = sequence[a.Kind]
					registry[a.Key] = idx
				}
				a.Name = publicAbilities[a.Kind] + " · " + strconv.Itoa(idx)
				if special, ok := publicModeTitles[a.Key]; ok {
					a.Name = special
				}
				a.Orig = f.Origin
				a.Desc = ""
			}
		}
		for i := range f.Supers {
			a := &f.Supers[i]
			if a.Kind >= 0 && a.Kind < len(publicSupers) {
				a.Name = f.Name + " · " + publicSupers[a.Kind] + " · " + strconv.Itoa(i+1)
				a.Desc = publicSupers[a.Kind]
			}
		}
	}
}
