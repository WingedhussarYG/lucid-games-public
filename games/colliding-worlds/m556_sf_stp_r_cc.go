package main

import (
	"strings"
)

const qsRPowerNote = ""

func qsRPower(u *SFUnit) *SFUnit {
	u.Role, u.Bld, u.Age = RWorker, BSpecA, 0
	if u.H == 0 {
		u.H = 0.8
	}
	u.Pow = 0.8
	u.Cost, u.Time = &Cost{W: 65}, 35
	if u.Note == "" || u.Src == "expansion" {
		u.Note = qsRPowerNote
	}
	qsRAddCCTechs(u.f)
	return u
}

var qsRTechBase = map[string]int{
	"republic": 79400, "marchleague": 79410,
	"empire": 79420, "rebels": 79422, "kakaruku": 79424, "gavin": 79426, "spacecorp": 79428, "yamin": 79430,
	"crownsquad": 79440, "reconcorps": 79442, "remnant": 79444, "resistance": 79446, "obsidianguild": 79448, "bronzex": 79450, "amberhivers": 79452,
}

func qsRAddCCTechs(f *SFFaction) {
	if f == nil {
		return
	}
	base, ok := qsRTechBase[f.Key]
	if !ok {
		return
	}
	for _, t := range f.Techs {
		if t.ID == base {
			return
		}
	}
	f.Techs = append(f.Techs, SFTech{ID: base, Bld: BSpecA, Age: 2, Name: "항목", Cost: Cost{W: 150, S: 50}, Time: 40,
		Desc: "", Bonus: []string{"항목"}})
	switch f.Key {
	case "republic":
		f.Techs = append(f.Techs, SFTech{ID: base + 1, Bld: BAirbase, Age: 3, Name: "항목", Cost: Cost{W: 200, G: 300}, Time: 60,
			Desc: "", Bonus: []string{""}})
	case "marchleague":
		f.Techs = append(f.Techs,
			SFTech{ID: base + 1, Bld: BSiege, Age: 3, Name: "항목", Cost: Cost{F: 450, G: 500}, Time: 60,
				Desc: "", Bonus: []string{""}},
			SFTech{ID: base + 2, Bld: BTownCenter, Age: 2, Name: "항목", Cost: Cost{F: 300, G: 150}, Time: 50,
				Desc: "", Bonus: []string{"항목"}})
	}
}

func qsRAddPower(f *SFFaction, key, desc, src string, body, acc RGB) *SFUnit {
	u := f.U(SFUnit{Key: key, Name: "항목", H: 0.8, Src: src, Desc: desc})
	qsRPower(u)
	if src == "mod" {
		u.Note = "" + qsRPowerNote
	}
	return u
}

func qsRDecimator(u *SFUnit) *SFUnit {
	u.Role, u.Bld, u.Age = RAssault, BStable, 3
	u.Pow, u.Blast, u.AA = 1.4, 0, 1
	u.Arm = [2]float64{1, 2}
	u.Src = "expansion"
	u.Desc += ""
	note := ""
	if strings.Contains(u.Note, "외형 추정") {
		note += ""
	}
	u.Note = note
	return u
}

func qsRAirCruiser(u *SFUnit) *SFUnit {
	u.Src = "expansion"
	u.Tune = func(ud *UnitData) { ud.AA = 0 }
	if u.Note == "" {
		u.Note = ""
	}
	return u
}
