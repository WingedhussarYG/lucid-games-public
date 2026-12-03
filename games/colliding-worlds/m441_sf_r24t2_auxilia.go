package main

import "math"

type r24t2Line struct {
	key, src, name, desc string
	line                 string
	wpn                  string
}

var r24t2Lines = []r24t2Line{

	{"pactguard_gv_zasekus", "enf_zasekus", "항목", "",
		"pactguard_gv_zobe", "pactguard_fire_warrior"},
	{"pactguard_gv_veteran", "enf_zasekus_vet", "항목", "",
		"pactguard_gv_zobe", "pactguard_fire_warrior"},
	{"pactguard_gv_repufuf", "enf_repufuf", "항목", "",
		"", "pactguard_fire_warrior"},
	{"pactguard_gv_vox", "enf_vox", "항목", "",
		"", "pactguard_fire_warrior"},
	{"pactguard_gv_medic", "enf_medic", "항목", "",
		"", ""},
	{"pactguard_gv_misa", "enf_misa", "항목", "",
		"", "pactguard_pathfinder"},
	{"pactguard_gv_special", "enf_support_weapons", "항목", "",
		"", "pactguard_pathfinder"},
	{"pactguard_gv_captain", "enf_lieutenant", "항목", "",
		"", "pactguard_fire_warrior"},

	{"pactguard_gv_sentinel", "enf_sentinel", "항목", "", "", ""},
	{"pactguard_gv_zidugo", "enf_zidugo", "항목", "", "", ""},
	{"pactguard_gv_pizamif", "enf_pizamif", "항목", "", "", ""},
	{"pactguard_gv_nake", "enf_nake", "항목", "", "", ""},
	{"pactguard_gv_milebot", "enf_milebot", "항목", "", "", ""},
	{"pactguard_gv_griffon", "enf_griffon", "항목", "", "", ""},
	{"pactguard_gv_mafedo", "enf_mafedo", "항목", "", "", ""},
	{"pactguard_gv_posagiz", "enf_posagiz", "항목", "", "", ""},
	{"pactguard_gv_bovotig", "enf_bovotig", "항목", "", "", ""},
}

func init() {
	for _, q := range r24t2Lines {
		if q.wpn == "" && q.key != "pactguard_gv_medic" {
			sfR24SizeMatch[q.key] = "guard/" + q.src
		}

	}
	sfAddUnits("pactguard", r24t2AddPoluba)
}

func r24t2AddPoluba(f *SFFaction) {
	ig := sfByKey["guard"]
	if ig == nil {
		return
	}
	sfBuildUnits(ig)
	if f.BldName == nil {
		f.BldName = map[BKind]string{}
	}
	if f.BldDesc == nil {
		f.BldDesc = map[BKind]string{}
	}
	if f.BldReq == nil {
		f.BldReq = map[BKind]BKind{}
	}
	f.BldName[BTech] = "항목"
	f.BldDesc[BTech] = ""
	f.BldReq[BTech] = BBarracks
	for _, q := range r24t2Lines {
		src := ig.byKey[q.src]
		if src == nil {
			continue
		}
		n := *src
		n.Key, n.Name, n.Desc = q.key, q.name, q.desc
		n.Bld, n.Line = BTech, q.line
		n.Src, n.Note = "game", ""

		n.Abilities, n.Burrow = nil, nil
		n.Size = 0
		if n.ProjCol == (RGB{}) {
			n.ProjCol = ig.ProjCol
		}
		n.Tune = r24t2Tune(f, src.Tune, q.wpn)
		f.U(n)
	}
}

func r24t2Tune(f *SFFaction, prev func(u *UnitData), wpn string) func(u *UnitData) {
	return func(u *UnitData) {
		if prev != nil {
			prev(u)
		}
		if wpn == "" {
			return
		}
		ws := f.byKey[wpn]
		if ws == nil || ws.U == nil {
			return
		}
		r24t2CopyWeapon(u, ws.U)
	}
}

func r24t2CopyWeapon(u, w *UnitData) {
	u.Atk = w.Atk
	u.Attacks = append([][2]int(nil), w.Attacks...)
	u.Rng, u.MinR, u.Reload, u.Blast = w.Rng, w.MinR, w.Reload, w.Blast
	u.Proj, u.ProjCol, u.AA, u.Acc = w.Proj, w.ProjCol, w.AA, w.Acc
	u.LOS = math.Max(u.LOS, w.Rng+2)
}
