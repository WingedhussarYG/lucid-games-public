package main

import "strings"

var tierOf = map[string]struct {
	line string
	tier int
}{
	"h_levy_footman": {"militia", 0}, "h_mailed_footman": {"militia", 1}, "h_sword_footman": {"militia", 2}, "h_greatsword_footman": {"militia", 3}, "h_guard_swordsman": {"militia", 4},
	"h_spear_and_shield_footman": {"spear", 0}, "h_long_spear_footman": {"spear", 1}, "h_polearm_footman": {"spear", 2},
	"h_spear_and_shield_footman_2": {"spear", 0}, "h_long_spear_footman_2": {"spear", 1}, "h_polearm_footman_2": {"spear", 2},
	"h_bowman": {"archer", 0}, "h_crossbow_soldier": {"archer", 1}, "h_heavy_crossbow_soldier": {"archer", 2},
	"h_javelineer": {"skirm", 0}, "h_javelineer_v": {"skirm", 1}, "h_guard_javelineer": {"skirm", 2},
	"h_mounted_bowman": {"cavarcher", 0}, "h_armoured_mounted_bowman": {"cavarcher", 1},
	"h_outrider": {"scout", 0}, "h_light_horseman": {"scout", 1}, "h_raider_horseman": {"scout", 2}, "h_winged_lancer": {"scout", 3},
	"h_knight": {"knight", 0}, "h_senior_knight": {"knight", 1}, "h_guard_knight": {"knight", 2},
	"h_camel_trooper": {"camel", 0}, "h_armoured_camel_trooper": {"camel", 1}, "h_guard_camel_trooper": {"camel", 2},
	"h_feathered_runner": {"eagle", 0}, "h_feathered_warrior": {"eagle", 1}, "h_feathered_warrior_v": {"eagle", 2},
	"h_battle_tusker": {"elephant", 0}, "Eh_battle_tusker": {"elephant", 1},
	"h_ram_wagon": {"siege", 0}, "h_plated_ram_wagon": {"siege", 1}, "h_great_ram_wagon": {"siege", 2},
	"h_stone_engine": {"siege", 0}, "h_heavy_stone_engine": {"siege", 1}, "h_siege_stone_engine": {"siege", 2},
	"HWACHA": {"siege", 0}, "HHWACHA": {"siege", 1},
	"h_bolt_engine": {"siege", 0}, "h_heavy_bolt_engine": {"siege", 1},
	"h_light_oarship": {"ship", 0}, "h_war_oarship": {"ship", 1}, "h_great_sail_oarship": {"ship", 2},
	"h_flame_oarship": {"ship", 0}, "h_flame_ship": {"ship", 1}, "h_swift_flame_ship": {"ship", 2},
	"h_powder_raft": {"ship", 0}, "h_powder_ship": {"ship", 1}, "h_great_powder_ship": {"ship", 2},
	"h_cannon_sailer": {"ship", 0}, "h_cannon_sailer_v": {"ship", 1},
}

func applyTier(u *UnitData, l *Look, st *ArtStyle) {
	t, ok := tierOf[u.Int]
	if !ok {

		if strings.HasPrefix(u.Name, "정예") {
			l.Elite = true
			l.Tier = 1
			if !l.Bare && !l.Robe {
				l.Armor = min(1, l.Armor+0.15)
			}
			if l.Helm != HelmNone && l.Helm != HelmFeather && l.Helm != HelmStraw && l.Helm != HelmTurban && l.Siege == "" && l.Ship == "" {
				l.Plume = true
			}
			if l.Scale == 0 {
				l.Scale = 1
			}
			l.Scale *= 1.04
		}
		return
	}
	l.Tier = t.tier
	switch t.line {
	case "militia":
		switch t.tier {
		case 0:
			l.Armor, l.Shield, l.Helm, l.WLen = 0.05, 0, HelmCap, 0.85
		case 1:
			l.Armor, l.Shield, l.WLen = 0.3, max(1, st.ShieldK), 1
		case 2:
			l.Armor, l.Shield, l.WLen = 0.55, max(2, st.ShieldK), 1.15
		case 3:
			l.Armor, l.Shield, l.WLen = 0.75, 0, 1.5
		case 4:
			l.Armor, l.Shield, l.WLen, l.Plume, l.Cape, l.Elite = 0.95, 0, 1.6, true, true, true
		}
	case "spear":
		switch t.tier {
		case 0:
			l.Armor, l.Helm = 0.1, HelmCap
		case 1:
			l.Armor, l.WLen = 0.35, 1.1
		case 2:
			l.Armor, l.WLen, l.Plume = 0.6, 1.15, true
		}
	case "archer":
		switch t.tier {
		case 0:
			l.Armor, l.Helm = 0, HelmCap
		case 1:
			l.Armor = 0.25
		case 2:
			l.Armor, l.WLen, l.Cape = 0.5, 1.3, true
		}
	case "skirm":
		switch t.tier {
		case 0:
			l.Armor, l.Helm, l.Shield = 0, HelmCap, 1
		case 1:
			l.Armor, l.Shield = 0.2, 1
		case 2:
			l.Armor, l.Shield, l.Plume, l.WLen = 0.4, 2, true, 1.15
		}
	case "cavarcher":
		if t.tier == 0 {
			l.Armor, l.Helm = 0.1, HelmCap
		} else {
			l.Armor, l.Cape = 0.45, true
		}
	case "scout":
		switch t.tier {
		case 0:
			l.Armor, l.Helm = 0, HelmCap
		case 1:
			l.Armor, l.Helm = 0.2, HelmConical
		case 2:
			l.Armor, l.Plume, l.WLen = 0.35, true, 1.1
		case 3:
			l.Armor, l.Plume, l.Wings, l.WLen = 0.5, true, true, 1.1
		}
	case "knight":
		switch t.tier {
		case 0:
			l.Armor, l.Plume, l.Cape = 0.75, false, false
		case 1:
			l.Armor, l.Plume, l.Cape = 0.88, true, false
		case 2:
			l.Armor, l.Plume, l.Cape, l.Elite = 1, true, true, true
		}
	case "camel":
		switch t.tier {
		case 0:
			l.Armor = 0.15
		case 1:
			l.Armor, l.Helm = 0.4, HelmConical
		case 2:
			l.Armor, l.Helm, l.Plume, l.Elite = 0.7, HelmConical, true, true
		}
	case "eagle":
		switch t.tier {
		case 0:
			l.Shield, l.WLen = 0, 0.9
		case 1:
			l.Shield = 1
		case 2:
			l.Shield, l.Scale, l.Elite = 1, 1.05, true
		}
	case "elephant":
		if t.tier >= 1 {
			l.Elite = true
			l.Scale = 1.08
		}
	case "siege", "ship":

	}
}

func ternS(c bool, a, b string) string {
	if c {
		return a
	}
	return b
}
