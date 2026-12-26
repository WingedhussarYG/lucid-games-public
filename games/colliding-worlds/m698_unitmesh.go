package main

import (
	"math"
	"strings"
)

type Weapon int

const (
	WNone Weapon = iota
	WSword
	WSpear
	WPike
	WAxe
	WMace
	WBow
	WLongbow
	WCrossbow
	WJavelin
	WGun
	WSling
	WLance
	WScimitar
	WKatana
	WTool
	WStaff
	WTorch
	WHalberd
	WChakram
	WClub
	WWhip
)

type Mount int

const (
	MFoot Mount = iota
	MHorse
	MCamel
	MElephant
)

type Look struct {
	Mount    Mount
	Weapon   Weapon
	Shield   int
	Helm     HelmKind
	Armor    float64
	Barding  bool
	Scale    float64
	Paint    RGB
	HasPnt   bool
	Robe     bool
	Plume    bool
	Wings    bool
	Cape     bool
	Howdah   int
	Siege    string
	Ship     string
	Cart     string
	Bare     bool
	Tier     int
	Elite    bool
	WLen     float64
	Rockets  bool
	EA       eaKind
	Sashi    bool
	Repeater bool
}

func baseLook(u *UnitData, st *ArtStyle) Look {
	l := Look{Helm: st.Helm, Scale: 1}
	switch u.Cat {
	case "villager":
		l.Weapon, l.Helm = WTool, HelmNone
		if st.Helm == HelmTurban {
			l.Helm = HelmTurban
		}
		if st.Helm == HelmKabuto || st.Helm == HelmConical {
			l.Helm = HelmStraw
		}
		if st.VilHat != 0 {
			l.Helm = HelmKind(st.VilHat - 1)
		}
	case "infantry":
		l.Weapon, l.Shield, l.Armor = WSword, 1, 0.3
	case "archer":
		l.Weapon, l.Armor = WBow, 0.1
	case "gunner":
		l.Weapon, l.Armor = WGun, 0.2
	case "cavalry":
		l.Mount, l.Weapon, l.Armor = MHorse, WSword, 0.5
	case "horsearcher":
		l.Mount, l.Weapon, l.Armor = MHorse, WBow, 0.1
	case "camel":
		l.Mount, l.Weapon, l.Armor = MCamel, WScimitar, 0.2
	case "elephant":
		l.Mount, l.Weapon, l.Howdah = MElephant, WSpear, 0
	case "monk":
		l.Robe, l.Weapon, l.Helm = true, WStaff, HelmNone
	case "ship":
		l.Ship = "galley"
	case "siege":
		l.Siege = "ram"
	}
	switch u.Int {
	case "h_levy_footman", "h_mailed_footman":
		l.Armor = 0.15
	case "h_sword_footman", "h_greatsword_footman", "h_guard_swordsman":
		l.Armor = 0.6
		l.Shield = 2
	case "h_spear_and_shield_footman", "h_long_spear_footman", "h_polearm_footman", "h_spear_and_shield_footman_2", "h_long_spear_footman_2", "h_polearm_footman_2":
		l.Weapon, l.Shield, l.Armor = WPike, 0, 0.25
		if u.Int == "h_polearm_footman" || u.Int == "h_polearm_footman_2" {
			l.Weapon = WHalberd
		}
	case "h_feathered_runner", "h_feathered_warrior", "h_feathered_warrior_v":
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Bare = WClub, 1, HelmFeather, 0, true
	case "h_javelineer", "h_javelineer_v", "h_guard_javelineer":
		l.Weapon, l.Shield = WJavelin, 1
	case "h_crossbow_soldier", "h_heavy_crossbow_soldier":
		l.Weapon = WCrossbow
		l.Armor = 0.25
	case "h_outrider", "h_light_horseman", "h_raider_horseman":
		l.Weapon, l.Armor = WSword, 0.1
		l.Helm = HelmCap
	case "h_knight", "h_senior_knight", "h_guard_knight":
		l.Weapon, l.Barding, l.Armor, l.Shield = WLance, true, 0.9, 2
		switch st.Key {
		case "west", "central", "med", "nordic":
			l.Helm = HelmGreat
			if st.Civ == "Byzantines" {
				l.Helm = HelmConical
			}
		default:

			if st.Helm != HelmNone && st.Helm != HelmStraw && st.Helm != HelmCap {
				l.Helm = st.Helm
			} else {
				l.Helm = HelmConical
			}
			l.Shield = 1
		}
		if u.Int == "h_guard_knight" {
			l.Plume, l.Cape = true, true
		}
	case "h_plains_lancer", "Eh_plains_lancer":
		l.Weapon, l.Helm = WLance, HelmFur
	case "h_battle_tusker", "Eh_battle_tusker":
		l.Howdah = 0
	case "h_howdah_bowman", "h_howdah_bowman_v":
		l.Howdah, l.Weapon = 1, WBow
	case "h_cleric":
		l.Robe = true
	case "h_matchlock_soldier":
		l.Weapon = WGun
	case "h_powder_sapper":
		l.Weapon, l.Shield, l.Helm = WTorch, 0, HelmCap
	case "h_trade_wagon":
		l.Cart = "trade"
	case "h_supply_cart":
		l.Cart = "goli"

	case "h_ram_wagon", "h_plated_ram_wagon", "h_great_ram_wagon":
		l.Siege = "ram"
	case "h_stone_engine", "h_heavy_stone_engine", "h_siege_stone_engine":
		l.Siege = "mangonel"
	case "HWACHA", "HHWACHA":
		l.Siege = "hwacha"
	case "h_bolt_engine", "h_heavy_bolt_engine":
		l.Siege = "scorpion"
	case "h_stone_shot_gun":
		l.Siege = "cannon"
	case "h_counterweight_engine_2", "h_counterweight_engine":
		l.Siege = "trebuchet"
	case "h_rolling_assault_tower":
		l.Siege = "tower"

	case "h_fishing_skiff":
		l.Ship = "fishing"
	case "h_merchant_sailer":
		l.Ship = "cog"
	case "h_troop_ferry":
		l.Ship = "transport"
	case "h_flame_oarship", "h_flame_ship", "h_swift_flame_ship":
		l.Ship = "fire"
	case "h_powder_raft", "h_powder_ship", "h_great_powder_ship":
		l.Ship = "demo"
	case "h_cannon_sailer", "h_cannon_sailer_v":
		l.Ship = "cannon"
	case "h_light_oarship", "h_war_oarship", "h_great_sail_oarship":
		l.Ship = "galley"
	case "h_fire_siphon_ship":
		l.Ship = "dromon"
	case "h_dragon_prow_longboat", "h_dragon_prow_longboat_v":
		l.Ship = "longboat"
	case "h_dragon_head_flame_ship":
		l.Ship = "dragon"
	case "h_storeyed_tower_ship":
		l.Ship = "louchuan"
	case "h_hulk", "h_war_hulk":
		l.Ship = "hulk"
	case "h_carrack":
		l.Ship = "carrack"
	case "h_stone_engine_sailer":
		l.Ship = "catgalleon"
	}
	if strings2(u.Int, "h_shieldwall_vanguard_v", "h_shieldwall_vanguard", "h_shieldwall_vanguard_2", "h_shieldwall_vanguard_v_2") {
		l.Weapon, l.Shield, l.Helm, l.Armor = WAxe, 3, HelmNasal, 0.4
	}
	if st.ShieldK != 0 && l.Shield == 1 && u.Cat == "infantry" {
		l.Shield = st.ShieldK
	}
	applyUULook(u, &l)
	if strings.HasPrefix(u.Int, "A_") {
		ancientLook(u, &l, st)
	}
	applyTier(u, &l, st)
	eaLook(u, &l, st)
	civLookTweak(u, &l, st)
	return l
}

func strings2(s string, list ...string) bool {
	for _, x := range list {
		if s == x {
			return true
		}
	}
	return false
}

func applyUULook(u *UnitData, l *Look) {
	n := u.Int
	is := func(xs ...string) bool { return strings2(n, xs...) }
	switch {
	case is("h_yew_bow_company", "h_dragon_prow_longboat_v"):
		l.Weapon, l.Helm, l.Armor, l.Scale = WLongbow, HelmCap, 0.05, 1.05
	case is("h_full_mail_lancer", "h_full_mail_lancer_v"):
		l.Weapon, l.Barding, l.Armor, l.Helm, l.Shield = WLance, true, 1, HelmConical, 1
	case is("h_gallowglass_axeman", "h_gallowglass_axeman_v"):
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Bare, l.HasPnt, l.Paint = WSword, 0, HelmNone, 0, true, true, hexc(0x3a5ab0)
	case is("h_repeating_crossbow_soldier", "h_repeating_crossbow_soldier_v"):
		l.Weapon, l.Helm, l.Armor, l.Repeater = WCrossbow, HelmConical, 0.4, true
	case is("h_francisca_warrior", "h_francisca_warrior_v"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WAxe, 1, HelmNasal, 0.2
	case is("h_clan_swordmaster", "h_clan_swordmaster_v"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WKatana, 0, HelmKabuto, 0.8
	case is("h_vanguard_horse_bowman", "h_vanguard_horse_bowman_v"):
		l.Weapon, l.Helm, l.Armor = WBow, HelmFur, 0.15
	case is("h_royal_war_tusker", "Uh_royal_war_tusker"):
		l.Howdah, l.Weapon, l.Scale = 1, WSpear, 1.15
	case is("h_court_heavy_rider"):
		l.Weapon, l.Barding, l.Armor, l.Helm, l.Plume = WMace, true, 1, HelmConical, true
	case is("h_court_camel_lancer", "h_court_camel_lancer_v"):
		l.Weapon, l.Helm, l.Armor = WScimitar, HelmTurban, 0.3
	case is("h_order_heavy_footman", "h_order_heavy_footman_v"):
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Scale, l.Cape = WSword, 2, HelmGreat, 1, 1.1, true
	case is("h_sultans_matchlock_corps", "UJANN"):
		l.Weapon, l.Helm, l.Armor = WGun, HelmTurban, 0.1
	case is("h_wolfskin_warrior", "UVBRS"):
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Bare = WAxe, 1, HelmFur, 0, true
	case is("h_obsidian_blade_warrior", "Uh_obsidian_blade_warrior"):
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Bare, l.HasPnt, l.Paint = WClub, 1, HelmFur, 0, true, true, hexc(0xc89a3a)
	case is("h_steppe_raider", "h_steppe_raider_v"):
		l.Weapon, l.Helm, l.Armor = WTorch, HelmFur, 0.4
	case is("h_armoured_war_wagon", "h_armoured_war_wagon_v"):
		l.Mount, l.Cart, l.Weapon = MFoot, "wagon", WBow
	case is("h_armoured_tortoise_ship", "h_armoured_tortoise_ship_v"):
		l.Ship = "turtle"
	case is("h_maya_bowman", "h_maya_bowman_v"):
		l.Weapon, l.Helm, l.Armor, l.Bare = WBow, HelmFeather, 0, true
	case is("h_expedition_mounted_gunner", "h_expedition_mounted_gunner_v"):
		l.Weapon, l.Helm, l.Armor = WGun, HelmKettle, 0.8
	case is("h_itinerant_cleric"):
		l.Mount, l.Robe, l.Weapon, l.Armor, l.Helm = MHorse, true, WStaff, 0, HelmNone
	case is("h_huacaychaq_spearman", "Uh_huacaychaq_spearman"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WPike, 0, HelmCap, 0.1
	case is("h_court_spearblade", "Eh_court_spearblade"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WSpear, 1, HelmConical, 0.5
	case is("h_guard_camel_trooper"):
		l.Weapon, l.Helm, l.Armor = WScimitar, HelmTurban, 0.7
	case is("h_ligurian_crossbow_mercenary", "UGENO"):
		l.Weapon, l.Helm, l.Armor, l.Shield = WCrossbow, HelmKettle, 0.4, 3
	case is("h_contract_footman"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WSword, 0, HelmKettle, 0.5
	case is("h_plains_light_lancer", "h_steppe_rider", "Uh_steppe_rider"):
		l.Weapon, l.Helm, l.Armor, l.Shield = WScimitar, HelmFur, 0.3, 2
	case is("h_princes_retinue_rider", "Uh_princes_retinue_rider"):
		l.Weapon, l.Barding, l.Armor, l.Helm = WMace, true, 1, HelmConical
	case is("h_camel_bowman", "Uh_camel_bowman"):
		l.Mount, l.Weapon, l.Helm = MCamel, WBow, HelmTurban
	case is("h_light_javelin_rider", "Uh_light_javelin_rider"):
		l.Weapon, l.Shield, l.Helm = WJavelin, 1, HelmTurban
	case is("h_sickle_sword_warrior", "Uh_sickle_sword_warrior"):
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Bare = WScimitar, 0, HelmNone, 0, true
	case is("h_mande_sofa_warrior", "Uh_mande_sofa_warrior"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WJavelin, 0, HelmCap, 0
	case is("h_volley_gun_cart", "Uh_volley_gun_cart"):
		l.Siege = "organ"
	case is("h_explorer_sailer", "Uh_explorer_sailer"):
		l.Ship = "caravel"
	case is("h_dart_horse_skirmisher", "Uh_dart_horse_skirmisher"):
		l.Weapon, l.Helm = WJavelin, HelmConical
	case is("h_bolt_tusker", "Uh_bolt_tusker"):
		l.Mount, l.Howdah, l.Siege = MElephant, 2, ""
	case is("h_fire_lance_trooper", "Eh_fire_lance_trooper"):

		l.Mount, l.Weapon, l.Armor, l.Shield = MHorse, WLance, 0.5, 0
	case is("h_black_lacquer_rider", "h_armoured_black_lacquer_rider"):
		l.Mount, l.Weapon, l.Armor, l.Barding, l.Shield = MHorse, WSpear, 0.85, true, 0
	case is("h_star_mace_warrior", "Eh_star_mace_warrior", "h_star_mace_runner"):
		l.Weapon, l.Shield, l.Armor, l.Helm = WClub, 1, 0.1, HelmCap
	case is("h_star_mace_pathfinder"):
		l.Weapon, l.Shield, l.Armor = WJavelin, 1, 0.05
	case is("h_axe_retinue", "h_axe_retinue_v"):
		l.Weapon, l.Shield, l.Armor, l.Helm = WAxe, 2, 0.6, HelmConical
	case is("h_horse_crossbow", "h_horse_crossbow_v"):
		l.Mount, l.Weapon, l.Armor = MHorse, WCrossbow, 0.35
	case is("h_hook_dagger_warrior", "Uh_hook_dagger_warrior"):
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Scale = WSword, 1, HelmCap, 0, 0.92
	case is("h_cane_shield_bowman", "Uh_cane_shield_bowman"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WBow, 1, HelmStraw, 0
	case is("SINGIJEON", "ESINGIJEON"):
		l.Weapon, l.Shield, l.Armor, l.Helm, l.Rockets = WBow, 0, 0.15, HelmStraw, true
	case is("h_tsars_horse_guard", "Eh_tsars_horse_guard"):
		l.Weapon, l.Barding, l.Armor, l.Helm = WSword, true, 0.8, HelmConical
	case is("h_tsars_horse_guard_on_foot", "Eh_tsars_horse_guard_on_foot"):
		l.Mount, l.Weapon, l.Shield, l.Armor = MFoot, WSword, 1, 0.6
	case is("h_steppe_volley_horse_bowman", "Eh_steppe_volley_horse_bowman", "h_steppe_volley_horse_bowman_v_2"):
		l.Weapon, l.Helm = WBow, HelmFur
	case is("h_grand_dukes_household_rider", "Eh_grand_dukes_household_rider"):
		l.Weapon, l.Barding, l.Armor, l.Helm, l.Shield = WLance, true, 0.8, HelmConical, 2
	case is("h_winged_lancer"):
		l.Weapon, l.Wings, l.Armor, l.Helm = WLance, true, 0.6, HelmConical
	case is("h_khans_guard_rider", "Eh_khans_guard_rider"):
		l.Weapon, l.Armor, l.Helm = WScimitar, 0.6, HelmFur
	case is("h_incendiary_camel"):
		l.Weapon, l.Helm, l.Cart = WTorch, HelmNone, "firecamel"
	case is("h_shock_lancer", "Eh_shock_lancer"):
		l.Weapon, l.Barding, l.Armor, l.Helm, l.Plume = WSword, true, 0.9, HelmGreat, true
	case is("h_commune_pike_band", "h_burgher_pikeman"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WPike, 0, HelmKettle, 0.2
	case is("h_tower_builder_footman", "Eh_tower_builder_footman", "h_tower_builder_footman_2", "Eh_tower_builder_footman_2"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WSpear, 2, HelmNasal, 0.6
	case is("h_wagon_fort_gun_cart", "Eh_wagon_fort_gun_cart"):
		l.Cart = "hussite"
	case is("h_great_siege_gun"):
		l.Siege = "cannon"
	case is("h_war_hammer_footman", "Eh_war_hammer_footman"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WMace, 1, HelmConical, 0.5
	case is("h_pala_royal_guard_chariot", "Eh_pala_royal_guard_chariot", "h_pala_royal_guard_chariot_2", "Eh_pala_royal_guard_chariot_2"):
		l.Mount, l.Cart, l.Weapon = MFoot, "chariot", WBow
	case is("h_whip_blade_warrior", "Eh_whip_blade_warrior"):
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Bare = WWhip, 1, HelmTurban, 0, true
	case is("h_ocean_expedition_ship"):
		l.Ship = "thirisadai"
	case is("h_disc_blade_thrower", "Eh_disc_blade_thrower"):
		l.Weapon, l.Helm, l.Armor = WChakram, HelmTurban, 0.1
	case is("h_pratihara_picked_rider", "Eh_pratihara_picked_rider"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WJavelin, 1, HelmTurban, 0
	case is("h_camel_outrider"):
		l.Weapon, l.Helm = WSpear, HelmTurban
	case is("h_shield_cohort_captain", "Eh_shield_cohort_captain"):
		l.Weapon, l.Armor, l.Helm, l.Plume, l.Cape = WSword, 0.9, HelmRoman, true, true
	case is("h_cohort_footman"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WSword, 3, HelmRoman, 0.8
	case is("h_horn_bow_bowman", "Eh_horn_bow_bowman"):
		l.Weapon, l.Helm, l.Armor = WBow, HelmConical, 0.3
	case is("h_malkhazian_regiment"):
		l.Weapon, l.Robe, l.Helm, l.Armor = WMace, true, HelmNone, 0
	case is("h_royal_standing_rider", "Eh_royal_standing_rider"):
		l.Weapon, l.Barding, l.Armor, l.Helm, l.Shield = WLance, true, 0.9, HelmConical, 1
	case is("h_chained_heavy_rider", "Eh_chained_heavy_rider"):
		l.Weapon, l.Barding, l.Armor, l.Helm = WMace, true, 1, HelmConical
	case is("h_thunder_bomb_thrower"):
		l.Weapon, l.Helm, l.Armor = WTorch, HelmCap, 0.3
	case is("h_two_hand_glaive_footman", "Eh_two_hand_glaive_footman"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WHalberd, 0, HelmConical, 0.6
	case is("h_camel_stone_engine"):
		l.Mount, l.Siege, l.Weapon = MCamel, "", WSling
	case is("h_white_plume_guard", "Eh_white_plume_guard"):
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Plume = WSword, 1, HelmConical, 0.5, true
	case is("h_war_chariot", "WARCHAR2"):
		l.Cart = "warchariot"
	case is("h_liu_bei", "h_cao_cao", "h_sun_jian"):
		l.Weapon, l.Armor, l.Helm, l.Cape, l.Plume, l.Scale = WSword, 1, HelmConical, true, true, 1.12
	case is("h_tiger_and_leopard_rider", "Eh_tiger_and_leopard_rider"):
		l.Weapon, l.Barding, l.Armor, l.Helm = WLance, true, 0.9, HelmConical
	case is("h_northern_horseback_shooter"):
		l.Weapon, l.Helm = WBow, HelmFur
	case is("h_fire_arrow_bowman", "Eh_fire_arrow_bowman"):
		l.Weapon, l.Helm = WBow, HelmConical
	case is("h_danyang_picked_soldier"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WSword, 1, HelmConical, 0.5
	case is("h_mounted_lance_brave", "Eh_mounted_lance_brave"):
		l.Weapon, l.Helm, l.Armor = WClub, HelmNone, 0
	case is("h_thong_stone_rider", "Eh_thong_stone_rider"):
		l.Weapon, l.Helm = WSling, HelmNone
	case is("h_highland_dart_warrior", "Eh_highland_dart_warrior"):
		l.Weapon, l.Shield, l.Helm, l.Bare = WJavelin, 0, HelmFeather, true
	case is("h_shrine_guard", "h_shrine_guard_v"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WClub, 1, HelmFeather, 0.4
	case is("h_ebony_bow_hunter", "Eh_ebony_bow_hunter"):
		l.Weapon, l.Helm, l.Bare, l.HasPnt, l.Paint = WLongbow, HelmFeather, true, true, hexc(0x2a2a2a)
	case is("h_paddle_club_warrior", "Eh_paddle_club_warrior"):
		l.Weapon, l.Helm, l.Bare, l.Scale = WClub, HelmFeather, true, 1.08
	case is("Jomsviking", "EJomsviking"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WAxe, 1, HelmNasal, 0.5
	case is("h_hearth_guard", "h_hearth_guard_v"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WSpear, 1, HelmNasal, 0.6
	case is("Jarl", "EJarl"):
		l.Weapon, l.Helm, l.Armor, l.Cape = WAxe, HelmNasal, 0.7, true
	case is("h_axe_guard", "h_axe_guard_v", "h_wolf_rider", "h_wolf_rider_v"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WAxe, 1, HelmNasal, 0.6
	}

	if strings.HasPrefix(u.Name, "정예") {
		l.Armor = math.Min(1, l.Armor+0.15)
	}
}

func cartMesh(m *Mesh, kind string, st *ArtStyle, pc RGB, l Look, walk float64) {
	wood := st.Wood.Mix(hexc(0x8a6a44), 0.3)
	switch kind {
	case "goli":
		goliCartMesh(m, st, pc, walk)
	case "trade":
		horseMesh(m, hexc(0x8a6a4a), false, pc, walk, 0.8)
		m.Transform(func(p V3) V3 { return p.Add(v3(0.25, 0, 0)) })
		m.Begin(2)
		wheel(m, v3(-0.2, 0.16, 0.1), 0.1, wood)
		wheel(m, v3(-0.2, -0.16, 0.1), 0.1, wood)
		m.Box(-0.4, -0.15, 0.12, 0.02, 0.15, 0.25, wood, wood)
		m.Box(-0.35, -0.12, 0.25, -0.05, 0.12, 0.38, hexc(0xc8a870), hexc(0xd8b880))
	case "wagon", "chariot", "warchariot", "hussite", "scythe":
		if kind != "hussite" {
			horseMesh(m, hexc(0x6a4a3a), false, pc, walk, 0.85)
			m.Transform(func(p V3) V3 { return p.Add(v3(0.3, 0, 0)) })
		}
		m.Begin(2)
		wheel(m, v3(-0.15, 0.2, 0.12), 0.12, wood.Scale(0.8))
		wheel(m, v3(-0.15, -0.2, 0.12), 0.12, wood.Scale(0.8))
		m.Box(-0.4, -0.18, 0.12, 0.05, 0.18, 0.2, wood, wood)
		if kind == "wagon" || kind == "hussite" {
			m.Box(-0.4, -0.18, 0.2, 0.05, -0.15, 0.4, wood, wood)
			m.Box(-0.4, 0.15, 0.2, 0.05, 0.18, 0.4, wood, wood)
			m.GableX(-0.4, -0.18, 0.05, 0.18, 0.4, 0.15, 0.02, ternRGB(kind == "hussite", wood.Scale(0.8), hexc(0x9a3a2a)), wood)
		} else {
			hl := l
			hl.Mount = MFoot
			hl.Scale = 0.85
			humanMesh(m, st, hl, pc, v3(-0.15, 0, 0.2), humanPose{})
			if kind == "scythe" {

				m.Begin(2)
				m.SetMat(MatMetal)
				for _, sd := range []float64{-1, 1} {
					m.Rod(v3(-0.15, sd*0.22, 0.12), v3(-0.15, sd*0.42, 0.1), 0.012, 0.004, 4, hexc(0xb0b4b8))
				}
			}
		}
	case "firecamel":
		top := camelMesh(m, walk, 1)
		m.Begin(3)
		m.Box(top.X-0.1, -0.08, top.Z, top.X+0.08, 0.08, top.Z+0.1, wood, wood)
		m.Glow(hexc(0xff8a1a), top.Add(v3(-0.05, 0, 0.1)), top.Add(v3(0.05, 0, 0.1)), top.Add(v3(0, 0, 0.25)))
	}
}

func factionUnitMesh(u *UnitData, civ *CivData, pc RGB, dir float64, anim, frame int) *Mesh {
	if s := sfUnitByID[u.ID]; publicFleetTier(s) > 0 && kabilaKind(s.f) > 0 {
		return kabilaWarship(s, publicFleetTier(s), pc, dir, anim, frame)
	} else if publicFleetTier(s) > 0 {
		return publicCombatHull(s, publicFleetTier(s), pc, dir, anim, frame)
	}
	if m := publicSummonMesh(sfUnitByID[u.ID], pc, dir, anim, frame); m != nil {
		return m
	}
	if m := kabilaShipMesh(sfUnitByID[u.ID], pc, dir, anim, frame); m != nil {
		return m
	}
	m := orbitFort42(sfUnitByID[u.ID], civ, pc, dir, anim, frame)
	if m == nil {
		m = periodUnit41(u, civ, pc, dir, anim, frame)
	}
	if m == nil {
		m = sfUnitMesh(u, civ, pc, dir, anim, frame)
	}
	if k := fleetScale41(sfUnitByID[u.ID]); k != 1 {
		m.Transform(func(p V3) V3 { return p.Mul(k) })
	}
	return m
}

func unitMesh(u *UnitData, civ *CivData, pc RGB, dir float64, anim int, frame int) *Mesh {
	if b := modAddedUnit(u); b != nil {
		u = b // a unit a user mod added looks like the unit it is based on (m734_mods.go)
	}
	if su := sfUnitByID[u.ID]; su != nil {
		if dim, ok := publicShipDimensions(su); ok {
			return publicShipMesh(u, civ, pc, dir, anim, frame, dim)
		}
		return factionUnitMesh(u, civ, pc, dir, anim, frame)
	}
	inUnitMesh = true
	defer func() { inUnitMesh = false }()
	st := styleOf(civ)
	l := baseLook(u, st)
	m := NewMesh()
	m.Unit = true
	walk, atk := 0.0, 0.0
	switch anim {
	case 1:
		walk = math.Sin(float64(frame) / float64(walkFrames) * 2 * math.Pi)
	case 2:
		atk = []float64{0, 0.5, 1, 0.5}[frame%4]
	}
	fight := anim == 2
	if sm := specialMesh(u, civ, pc, walk, atk, fight); sm != nil {
		sm.Unit = true
		if dir != 0 {
			sm.Transform(func(p V3) V3 { return rotZ(p, dir) })
		}
		return sm
	}
	defer func() {

		if k := sizeScale(l); k != 1 {
			m.Transform(func(p V3) V3 { return p.Mul(k) })
		}
	}()
	switch {
	case l.Ship != "":
		shipMesh(m, l.Ship, st, pc, walk, l.Tier)
	case l.Cart != "":
		cartMesh(m, l.Cart, st, pc, l, walk)
	case l.Siege == "trebuchet" && anim == 3:
		siegeMesh(m, "trebpacked", st, pc, 0, 0)
	case l.Siege != "":
		siegeMesh(m, l.Siege, st, pc, atk, l.Tier)
	case l.Mount == MHorse:
		coat := hexc(0x6a4a32)
		if u.Int == "h_outrider" || u.Int == "h_light_horseman" {
			coat = hexc(0x9a7a5a)
		}
		horseKit = eaHorseKit(u, l, st)
		seat := horseMesh(m, coat, l.Barding, pc, walk, 1)
		horseKit = horseKitT{}
		humanMesh(m, st, l, pc, seat, humanPose{attack: atk, sit: true, fight: fight})
	case l.Mount == MCamel:
		seat := camelMesh(m, walk, 1)
		humanMesh(m, st, l, pc, seat, humanPose{attack: atk, sit: true, fight: fight})
	case l.Mount == MElephant:
		seat := elephantMesh(m, walk, l.Scale, l.Howdah, st, pc)
		if l.Howdah != 2 {
			hl := l
			hl.Scale = 0.85
			humanMesh(m, st, hl, pc, seat, humanPose{attack: atk, sit: true, fight: fight})
		}
	default:
		humanMesh(m, st, l, pc, v3(0, 0, 0), humanPose{walk: walk, attack: atk, fight: fight})
	}
	if dir != 0 {
		m.Transform(func(p V3) V3 { return rotZ(p, dir) })
	}
	return m
}

func sizeScale(l Look) float64 {
	return sizeScale0(l) * (1 + 0.07*float64(l.Tier)*ternF(l.Siege != "" || l.Ship != "", 1, 0))
}

func shipScale(kind string) float64 {
	k := 1.8
	switch kind {
	case "fishing", "demo":
		k = 1.5
	case "transport", "cog":
		k = 1.8
	case "galley", "fire", "thirisadai", "longboat", "dragon":
		k = 1.9
	case "cannon", "caravel", "turtle", "hulk", "catgalleon":
		k = 2.0
	case "dromon", "carrack", "louchuan":
		k = 2.1
	}
	return k * 1.2
}

func sizeScale0(l Look) float64 {
	if l.Ship != "" {
		return shipScale(l.Ship)
	}

	switch l.Siege {
	case "ram":
		return 3.2
	case "mangonel":
		return 2.45
	case "hwacha":
		return 1.6
	case "scorpion":
		return 3.2
	case "cannon":
		return 1.7
	case "organ":
		return 1.5
	case "tower":
		return 2.5
	case "trebuchet":
		return 2.0
	}
	switch l.Cart {
	case "wagon", "hussite":
		return 2.6
	case "":
	default:
		return 1.3
	}
	switch l.Mount {
	case MHorse, MCamel:
		return 1.3
	case MElephant:
		return 1.725
	}
	return 1
}
