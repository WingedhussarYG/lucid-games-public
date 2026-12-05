package main

import "strings"

const sfR24InfantryMul = 1.2

var sfR24NotInfantry = map[string]bool{
	"subu_kalu": true, "subu_goli": true, "subu_zudalaz": true, "subu_roposem": true, "subu_nikimi": true,
	"irk_drudge": true, "irk_warder": true, "irk_masede_difavu": true, "irk_xn_caretaker": true,
	"kvg_drone": true, "kvg_mecha_drone": true, "kvg_toxic_nest": true,
	"sac_builder_bogale": true, "sac_bogale": true, "kmn_ripper": true, "khv_zipove": true,
	"kabu_likugun": true, "pactguard_sniper_drone": true, "pactguard_ks30": true, "mut_remuvab": true,
}

func sfR24Infantry(su *SFUnit) bool {
	if su == nil || int(su.Role) >= len(roleTmpls) {
		return false
	}
	if su.f != nil && su.f.Franchise == "skyframe" {
		return false
	}
	if strings.HasSuffix(su.Key, "_loru") {
		return false
	}
	switch su.Role {
	case RWorker:
		return true
	case RFisher, RTransport:
		return !su.Fly && !roleTmpls[su.Role].fly && su.Key != "kvg_omega_burrower"
	}
	if sfR24NotInfantry[su.Key] || strings.Contains(su.Key, "power") {
		return false
	}
	t := roleTmpls[su.Role]
	if su.Fly || t.fly || t.cat == "ship" || su.Bld == BDock {
		return false
	}
	inf := false
	for _, c := range t.cls {
		if c == clsInf {
			inf = true
		}
	}
	if !inf {
		return false
	}
	h := su.H
	if h <= 0 {
		h = t.h
	}
	return h <= 2
}
