package main

import "strings"

// 업그레이드 단계별 외형: 같은 계열 유닛은 단계가 오를수록 갑옷·투구·무기·장식이 점점 무거워진다.

// tierOf는 일반 유닛 계열과 단계(0부터)를 돌려준다. 계열이 없으면 "".
var tierOf = map[string]struct {
	line string
	tier int
}{
	"levy_footman": {"levy", 0}, "mailed_footman": {"levy", 1}, "sword_footman": {"levy", 2}, "greatsword_footman": {"levy", 3}, "guard_swordsman": {"levy", 4},
	"spear_and_shield_footman": {"spear", 0}, "long_spear_footman": {"spear", 1}, "polearm_footman": {"spear", 2},
	"spear_and_shield_footman_2": {"spear", 0}, "long_spear_footman_2": {"spear", 1}, "polearm_footman_2": {"spear", 2},
	"bowman": {"archer", 0}, "crossbow_soldier": {"archer", 1}, "heavy_crossbow_soldier": {"archer", 2},
	"javelineer": {"javelin", 0}, "javelineer_v": {"javelin", 1}, "guard_javelineer": {"javelin", 2},
	"mounted_bowman": {"mountedbow", 0}, "armoured_mounted_bowman": {"mountedbow", 1},
	"outrider": {"scout", 0}, "light_horseman": {"scout", 1}, "raider_horseman": {"scout", 2}, "winged_lancer": {"scout", 3},
	"knight": {"knight", 0}, "senior_knight": {"knight", 1}, "guard_knight": {"knight", 2},
	"camel_trooper": {"camel", 0}, "armoured_camel_trooper": {"camel", 1}, "guard_camel_trooper": {"camel", 2},
	"feathered_runner": {"runner", 0}, "feathered_warrior": {"runner", 1}, "feathered_warrior_v": {"runner", 2},
	"battle_tusker": {"elephant", 0}, "battle_tusker_v": {"elephant", 1},
	"ram_wagon": {"siege", 0}, "plated_ram_wagon": {"siege", 1}, "great_ram_wagon": {"siege", 2},
	"stone_engine": {"siege", 0}, "heavy_stone_engine": {"siege", 1}, "siege_stone_engine": {"siege", 2},
	"HWACHA": {"siege", 0}, "HHWACHA": {"siege", 1},
	"fire_arrow_cart": {"siege", 0}, "heavy_fire_arrow_cart": {"siege", 1},
	"ramming_tusker": {"elephant", 0}, "siege_ramming_tusker": {"elephant", 1},
	"bolt_engine": {"siege", 0}, "heavy_bolt_engine": {"siege", 1},
	"light_oarship": {"ship", 0}, "war_oarship": {"ship", 1}, "great_sail_oarship": {"ship", 2},
	"flame_oarship": {"ship", 0}, "flame_ship": {"ship", 1}, "swift_flame_ship": {"ship", 2},
	"powder_raft": {"ship", 0}, "powder_ship": {"ship", 1}, "great_powder_ship": {"ship", 2},
	"cannon_sailer": {"ship", 0}, "cannon_sailer_v": {"ship", 1},
	"round_hull_sailer": {"ship", 0}, "war_round_hull_sailer": {"ship", 1},
}

func applyTier(u *UnitData, l *Look, st *ArtStyle) {
	t, ok := tierOf[u.Int]
	if !ok {
		// 고유 유닛: 정예는 갑옷을 더 두르고 금 장식·깃털을 단다
		if strings.HasPrefix(u.Name, "숙련") {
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
	case "levy":
		switch t.tier {
		case 0: // 민병: 누빈 옷, 짧은 칼, 방패 없음
			l.Armor, l.Shield, l.Helm, l.WLen = 0.05, 0, HelmCap, 0.85
		case 1: // 갑옷 보병: 사슬 갑옷, 둥근 방패
			l.Armor, l.Shield, l.WLen = 0.3, max(1, st.ShieldK), 1
		case 2: // 검병: 사슬 + 판금 일부, 큰 방패, 긴 칼
			l.Armor, l.Shield, l.WLen = 0.55, max(2, st.ShieldK), 1.15
		case 3: // 대검병: 판금, 양손 대검
			l.Armor, l.Shield, l.WLen = 0.75, 0, 1.5
		case 4: // 근위 검병: 전신 판금, 깃털, 망토, 대검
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
		case 2: // 아바레스트: 무거운 쇠뇌, 갑옷, 망토
			l.Armor, l.WLen, l.Cape = 0.5, 1.3, true
		}
	case "javelin":
		switch t.tier {
		case 0:
			l.Armor, l.Helm, l.Shield = 0, HelmCap, 1
		case 1:
			l.Armor, l.Shield = 0.2, 1
		case 2:
			l.Armor, l.Shield, l.Plume, l.WLen = 0.4, 2, true, 1.15
		}
	case "mountedbow":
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
		case 1: // 상급 기사: 깃털 장식
			l.Armor, l.Plume, l.Cape = 0.88, true, false
		case 2: // 근위 기사: 금 장식, 망토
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
	case "runner":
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
		// 크기·쇠 장식은 siegeMesh/shipMesh가 Tier로 처리한다
	}
}

func ternS(c bool, a, b string) string {
	if c {
		return a
	}
	return b
}
