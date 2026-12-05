package main

import "strings"

func scifiFootUnit(su *SFUnit) bool {
	if strings.HasSuffix(su.Key, "_loru") {
		return false
	}
	switch su.Key {

	case "kkr_shield", "kkr_shield2", "iloin_rig", "iloin_maka", "khv_droneship", "cap_repair",
		"subu_kalu", "subu_laborer", "subu_malado", "subu_geripop", "irk_masede_difavu",
		"cfw_cyclops", "cfw_naroti", "poza_fasane", "cwv_bodigek", "cwv_prime",
		"irc_weapon_pomefor", "krs_pomefor_weapon",
		"pactguard_ks30", "pactguard_assault_suit", "pactguard_dugaki", "pactguard_ks9", "pactguard_heavy_suit", "pactguard_kigivo", "pactguard_ks89", "pactguard_commander":
		return false

	case "ibrebel_drone", "khv_drone", "khv_bodigek", "khv_zomili", "khv_foreman", "vel_baron",
		"irk_sage_warden", "irk_ludivek", "irk_venupud", "irk_velisar", "kvg_drone", "kvg_mecha_drone",
		"cfw_fobudo", "mut_proto_tefures", "sofi_mezogi", "kabu_mapugu", "kmf_soul":
		return false

	case "hxf_pedotil", "kmf_juggernaut", "enf_lance_riders", "pactguard_tufore_rider", "cap_ramafun":
		return false

	case "cap_scout", "vel_scout", "evx_scout", "sofi_spy", "subu_dumono", "irc_scout", "barbarian_takitib", "kmn_nemiko",
		"ibrebel_fanatic", "poza_terrorist", "hxf_suicide", "has_suicide", "barbarian_lokezeb":
		return true

	case "kkr_dinomuv", "kkr_dinomuv2", "kkr_gatara", "kkr_gatara2",
		"irk_fused_behemoth", "irk_xn_construct", "kvg_vegisut", "kvg_rokubog", "kvg_timomik", "kvg_gifefu",
		"kvg_finegi", "kvg_ruputi", "kvg_malopup", "kvg_donoze", "kvg_brood_bearer", "kvg_carrion_host",
		"kvg_creeper_bearer", "kvg_primal_host", "kvg_creeper_host2", "kvg_primal_bombardwing", "kvg_vigaboz", "kvg_splitter",
		"kvg_hunter_bane", "kvg_mecha_bane", "kvg_volatile", "hxf_polasa", "mut_bapabi", "mut_stitchbrute", "mut_carrier",
		"mut_burster", "kmf_vumu", "kmf_latafi", "kmf_lipizod", "kmf_radafe", "kmf_zanogi", "kmf_mutofer",
		"het_divanum", "het_divanum_ancient", "het_soul_walker",
		"irc_tizebas", "irc_lion", "kmn_kosagi", "kmn_katugo", "kmn_zorapot", "kmn_pazadet", "kmn_kifiza",
		"kmn_temorop", "kmn_munipi", "kmn_nobumap":
		return true
	}
	return usualFootRole(su.Role) || su.Role == RBeast || su.Role == RHerd
}
