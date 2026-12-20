package main

import (
	"math"
	"strings"
)

// 유닛 외형 설계도. 범주별 기본형 + 고유 유닛 덧씌우기.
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
	WGe           // 상나라 과: 옆으로 뻗는 청동 날
	WBronzeDagger // 고조선 세형동검
	WIronBomb     // 진천뢰 투척병의 철제 탄체
)

type Mount int

const (
	MFoot Mount = iota
	MHorse
	MCamel
	MElephant
)

type Look struct {
	Equipment fieldEquipment // 무기 계통은 그대로 두고 특정 병종의 형태와 쥐는 법만 구분한다.
	FireTube  bool           // 장창과 화창을 구분한다. 동아시아 투구·복식과는 무관하다.
	attire    roleAttire     // 렌더링에만 쓰는 복식과 장비 정보
	Mount     Mount
	Weapon    Weapon
	Offhand   Weapon // 두 번째 손에 든 무기(0이면 없음)
	Shield    int    // 0 없음, 1 둥근, 2 연(카이트), 3 큰 사각
	Helm      HelmKind
	Armor     float64 // 0~1 금속 갑옷 정도
	Barding   bool    // 말 갑옷
	Scale     float64
	Paint     RGB // 몸 칠(갈로글러 등)
	HasPnt    bool
	Robe      bool
	Plume     bool
	Wings     bool // 윙드 후사르
	Cape      bool
	Howdah    int // 코끼리: 0 없음, 1 궁수 가마, 2 노포
	Siege     string
	Ship      string
	Cart      string
	Bare      bool    // 웃통 벗음
	Tier      int     // 업그레이드 단계(0 기본, 높을수록 강화형)
	Elite     bool    // 정예(금 장식)
	WLen      float64 // 무기 길이 배율(0이면 1)
	Rockets   bool    // 등에 진 신기전 로켓 화살 통
	EA        eaKind  // 동북아 복식 계통(eastasia_look.go). 0이면 일반 모형
	Sashi     bool    // 등에 꽂은 깃발(일본 사시모노)
	Repeater  bool    // 연노(쇠뇌 위 화살 통)
	Lacquer   bool    // 검은 옻칠 찰갑(백제 결사대, 공산성 옻칠 갑옷)
	Gun       int     // 1편 치트 우주병 총: 1 레이저 소총, 2 핵탄 발사기
	Suit      bool    // 몸에 붙는 우주복(자락 없음)
}

func baseLook(u *UnitData, st *ArtStyle) Look {
	l := Look{Helm: st.Helm, Scale: 1}
	switch u.Cat {
	case "villager":
		l.Weapon, l.Helm = WTool, HelmNone
		if st.Helm == HelmTurban {
			l.Helm = HelmTurban
		}
		// 삿갓은 동아시아·동남아 주민만. 원뿔 투구를 쓰는 유럽·중동 문명(비잔티움·리투아니아·아시리아·팔미라)에 씌우던 잘못을 바로잡는다(6.0.0)
		if (st.Helm == HelmKabuto || st.Helm == HelmConical) && (st.Key == "eastasia" || st.Key == "seasia" || st.Key == "ayutthaya") {
			l.Helm = HelmStraw
		}
		if st.VilHat != 0 {
			l.Helm = HelmKind(st.VilHat - 1) // 나라별 주민 모자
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
	case "levy_footman", "mailed_footman":
		l.Armor = 0.15
	case "sword_footman", "greatsword_footman", "guard_swordsman":
		l.Armor = 0.6
		l.Shield = 2
	case "spear_and_shield_footman", "long_spear_footman", "polearm_footman", "spear_and_shield_footman_2", "long_spear_footman_2", "polearm_footman_2":
		l.Weapon, l.Shield, l.Armor = WPike, 0, 0.25
		if u.Int == "polearm_footman" || u.Int == "polearm_footman_2" {
			l.Weapon = WHalberd
		}
	case "feathered_runner", "feathered_warrior", "feathered_warrior_v":
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Bare = WClub, 1, HelmFeather, 0, true
	case "javelineer", "javelineer_v", "guard_javelineer":
		l.Weapon, l.Shield = WJavelin, 1
	case "crossbow_soldier", "heavy_crossbow_soldier":
		l.Weapon = WCrossbow
		l.Armor = 0.25
	case "sling_thrower":
		l.Weapon, l.Shield, l.Helm, l.Armor = WSling, 0, HelmNone, 0
	case "captured_horse_warrior":
		l.Weapon, l.Shield, l.Helm, l.Armor = WClub, 1, HelmFeather, .2
	case "outrider", "light_horseman", "raider_horseman":
		l.Weapon, l.Armor = WSword, 0.1
		l.Helm = HelmCap
	case "knight", "senior_knight", "guard_knight":
		l.Weapon, l.Barding, l.Armor, l.Shield = WLance, true, 0.9, 2
		switch st.Key {
		case "west", "central", "med", "nordic":
			l.Helm = HelmGreat // 유럽 기사의 통투구
			if st.Civ == "eastrome" {
				l.Helm = HelmConical // 카타프락토이: 사슬 드림 달린 원뿔 투구
			}
		default:
			// 그 밖의 중기병은 제 지역 투구와 둥근 방패
			if st.Helm != HelmNone && st.Helm != HelmStraw && st.Helm != HelmCap {
				l.Helm = st.Helm
			} else {
				l.Helm = HelmConical
			}
			l.Shield = 1
		}
		if u.Int == "guard_knight" {
			l.Plume, l.Cape = true, true
		}
	case "plains_lancer", "plains_lancer_v":
		l.Weapon, l.Helm = WLance, HelmFur
	case "battle_tusker", "battle_tusker_v":
		l.Howdah = 0
	case "howdah_bowman", "howdah_bowman_v":
		l.Howdah, l.Weapon = 1, WBow
	case "ramming_tusker", "siege_ramming_tusker":
		l.Mount, l.Siege, l.Howdah, l.Weapon, l.Armor = MElephant, "", 0, WSpear, .75
	case "cleric":
		l.Robe = true
	case "matchlock_soldier":
		l.Weapon = WGun
	case "powder_sapper":
		l.Weapon, l.Shield, l.Helm = WTorch, 0, HelmCap
	case "trade_wagon":
		l.Cart = "trade"
	case "MULECART":
		l.Cart = "mule"
	// 공성
	case "ram_wagon", "plated_ram_wagon", "great_ram_wagon":
		l.Siege = "ram"
	case "stone_engine", "heavy_stone_engine", "siege_stone_engine":
		l.Siege = "stonecart"
	case "HWACHA", "HHWACHA", "fire_arrow_cart", "heavy_fire_arrow_cart":
		l.Siege = "hwacha"
	case "bolt_engine", "heavy_bolt_engine":
		l.Siege = "boltcart"
	case "stone_shot_gun":
		l.Siege = "cannon"
	case "counterweight_engine_2", "counterweight_engine":
		l.Siege = "counterweight"
	case "pull_rope_engine":
		l.Siege = "pullrope"
	case "rolling_assault_tower":
		l.Siege = "tower"
	// 배
	case "fishing_skiff":
		l.Ship = "fishing"
	case "merchant_sailer":
		l.Ship = "cog"
	case "troop_ferry":
		l.Ship = "transport"
	case "flame_oarship", "flame_ship", "swift_flame_ship":
		l.Ship = "fire"
	case "powder_raft", "powder_ship", "great_powder_ship":
		l.Ship = "demo"
	case "cannon_sailer", "cannon_sailer_v":
		l.Ship = "cannon"
	case "light_oarship", "war_oarship", "great_sail_oarship":
		l.Ship = "galley"
	case "fire_siphon_ship":
		l.Ship = "siphonship"
	case "dragon_prow_longboat", "dragon_prow_longboat_v":
		l.Ship = "dragonboat"
	case "dragon_head_flame_ship":
		l.Ship = "dragon"
	case "storeyed_tower_ship":
		l.Ship = "louchuan"
	case "round_hull_sailer", "war_round_hull_sailer":
		l.Ship = "roundhull"
	case "high_castle_sailer":
		l.Ship = "carrack"
	case "stone_engine_sailer":
		l.Ship = "catgalleon"
	}
	if strings2(u.Int, "shieldwall_vanguard_v", "shieldwall_vanguard", "shieldwall_vanguard_2", "shieldwall_vanguard_v_2") {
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
	campaignHeroLook(u, &l)
	siamUnitLook(u, &l, st)
	revision57UnitLook(u, &l, st)
	samgukUnitLook60(u, &l, st)
	fieldLook(u, &l, st)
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

// applyUULook은 고유 유닛의 외형 특징(무기, 투구, 탈것, 장식)을 역사 복식 자료에 맞춘다.
func applyUULook(u *UnitData, l *Look) {
	n := uniqueModelCode58(u)
	is := func(xs ...string) bool { return strings2(n, xs...) }
	switch {
	case is("yew_bow_company", "yew_bow_company_v"):
		l.Weapon, l.Helm, l.Armor, l.Scale = WLongbow, HelmCap, 0.05, 1.05
	case is("full_mail_lancer", "full_mail_lancer_v"):
		l.Weapon, l.Barding, l.Armor, l.Helm, l.Shield = WLance, true, 1, HelmConical, 1
	case is("gallowglass_axeman", "gallowglass_axeman_v"):
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Bare, l.HasPnt, l.Paint = WSword, 0, HelmNone, 0, true, true, hexc(0x3a5ab0)
	case is("repeating_crossbow_soldier", "repeating_crossbow_soldier_v"):
		l.Weapon, l.Helm, l.Armor, l.Repeater = WCrossbow, HelmConical, 0.4, true
	case is("francisca_warrior", "francisca_warrior_v"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WAxe, 1, HelmNasal, 0.2
	case is("clan_swordmaster", "clan_swordmaster_v"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WKatana, 0, HelmKabuto, 0.8
	case is("vanguard_horse_bowman", "vanguard_horse_bowman_v"):
		l.Weapon, l.Helm, l.Armor = WBow, HelmFur, 0.15
	case is("royal_war_tusker", "royal_war_tusker_2"):
		l.Howdah, l.Weapon, l.Scale = 1, WSpear, 1.15
	case is("court_heavy_rider"):
		l.Weapon, l.Barding, l.Armor, l.Helm, l.Plume = WMace, true, 1, HelmConical, true
	case is("court_camel_lancer", "court_camel_lancer_v"):
		l.Weapon, l.Helm, l.Armor = WScimitar, HelmTurban, 0.3
	case is("order_heavy_footman", "order_heavy_footman_v"):
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Scale, l.Cape = WSword, 2, HelmGreat, 1, 1.1, true
	case is("sultans_matchlock_corps", "UJANN"):
		l.Weapon, l.Helm, l.Armor = WGun, HelmBork, 0.1
	case is("wolfskin_warrior", "UVBRS"):
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Bare = WAxe, 1, HelmFur, 0, true
	case is("obsidian_blade_warrior", "UJAGUAR"):
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Bare, l.HasPnt, l.Paint = WClub, 1, HelmFur, 0, true, true, hexc(0xc89a3a)
	case is("steppe_raider", "steppe_raider_v"):
		l.Weapon, l.Helm, l.Armor = WTorch, HelmFur, 0.4
	case is("armoured_war_wagon", "armoured_war_wagon_v"):
		l.Mount, l.Cart, l.Weapon = MFoot, "wagon", WBow
	case is("armoured_tortoise_ship", "armoured_tortoise_ship_v"):
		l.Ship = "turtle"
	case is("jade_plume_bowman", "jade_plume_bowman_v"):
		l.Weapon, l.Helm, l.Armor, l.Bare = WBow, HelmFeather, 0, true
	case is("expedition_mounted_gunner", "expedition_mounted_gunner_v"):
		l.Weapon, l.Helm, l.Armor = WGun, HelmKettle, 0.8
	case is("itinerant_cleric"):
		l.Mount, l.Robe, l.Weapon, l.Armor, l.Helm = MHorse, true, WStaff, 0, HelmNone
	case is("huacaychaq_spearman", "UKAMAY"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WPike, 0, HelmCap, 0.1
	case is("court_spearblade", "court_spearblade_v"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WSpear, 1, HelmConical, 0.5
	case is("guard_camel_trooper"):
		l.Weapon, l.Helm, l.Armor = WScimitar, HelmTurban, 0.7
	case is("ligurian_crossbow_mercenary", "UGENO"):
		l.Weapon, l.Helm, l.Armor, l.Shield = WCrossbow, HelmKettle, 0.4, 3
	case is("contract_footman"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WSword, 0, HelmKettle, 0.5
	case is("plains_light_lancer", "MAGYAR", "UMAGYAR"):
		l.Weapon, l.Helm, l.Armor, l.Shield = WScimitar, HelmFur, 0.3, 2
	case is("princes_retinue_rider", "UBOYAR"):
		l.Weapon, l.Barding, l.Armor, l.Helm = WMace, true, 1, HelmConical
	case is("camel_bowman", "UCAMAR"):
		l.Mount, l.Weapon, l.Helm = MCamel, WBow, HelmTurban
	case is("light_javelin_rider", "UGENITO"):
		l.Weapon, l.Shield, l.Helm = WJavelin, 1, HelmTurban
	case is("sickle_sword_warrior", "USHOTEL"):
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Bare = WScimitar, 0, HelmNone, 0, true
	case is("mande_sofa_warrior", "UGBETO"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WJavelin, 0, HelmCap, 0
	case is("volley_gun_cart", "UORGAN"):
		l.Siege = "organ"
	case is("explorer_sailer", "UCARAV"):
		l.Ship = "caravel"
	case is("dart_horse_skirmisher", "UARAMBAI"):
		l.Weapon, l.Helm = WJavelin, HelmConical
	case is("bolt_tusker", "UELEBALI"):
		l.Mount, l.Howdah, l.Siege = MElephant, 2, ""
	case is("fire_lance_trooper", "fire_lance_trooper_v"):
		// 화창 돌격병: 창 끝에 화약 통을 단 기병
		l.FireTube = true
		l.Mount, l.Weapon, l.Armor, l.Shield = MHorse, WLance, 0.5, 0
	case is("black_lacquer_rider", "armoured_black_lacquer_rider"):
		l.Mount, l.Weapon, l.Armor, l.Barding, l.Shield = MHorse, WSpear, 0.85, true, 0
	case is("star_mace_warrior", "star_mace_warrior_v", "star_mace_runner"):
		l.Weapon, l.Shield, l.Armor, l.Helm = WClub, 1, 0.1, HelmCap
	case is("star_mace_pathfinder"):
		l.Weapon, l.Shield, l.Armor = WJavelin, 1, 0.05
	case is("axe_bearing_guard", "axe_bearing_guard_v"):
		l.Weapon, l.Shield, l.Armor, l.Helm = WAxe, 2, 0.6, HelmConical
	case is("mounted_crossbow_soldier", "armoured_mounted_crossbow_soldier"):
		l.Mount, l.Weapon, l.Armor = MHorse, WCrossbow, 0.35
	case is("hook_dagger_warrior", "UKARAM"):
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Scale = WSword, 1, HelmCap, 0, 0.92
	case is("cane_shield_bowman", "URATAN"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WBow, 1, HelmStraw, 0
	case is("SINGIJEON", "ESINGIJEON"):
		l.Weapon, l.Shield, l.Armor, l.Helm, l.Rockets = WBow, 0, 0.15, HelmStraw, true
	case is("tsars_horse_guard", "tsars_horse_guard_v"):
		l.Weapon, l.Barding, l.Armor, l.Helm = WSword, true, 0.8, HelmConical
	case is("tsars_horse_guard_on_foot", "tsars_horse_guard_on_foot_v"):
		l.Mount, l.Weapon, l.Shield, l.Armor = MFoot, WSword, 1, 0.6
	case is("steppe_volley_horse_bowman", "steppe_volley_horse_bowman_v", "steppe_volley_horse_bowman_v_2"):
		l.Weapon, l.Helm = WBow, HelmFur
	case is("grand_dukes_household_rider", "grand_dukes_household_rider_v"):
		l.Weapon, l.Barding, l.Armor, l.Helm, l.Shield = WLance, true, 0.8, HelmConical, 2
	case is("winged_lancer"):
		l.Weapon, l.Wings, l.Armor, l.Helm = WLance, true, 0.6, HelmConical
	case is("khans_guard_rider", "khans_guard_rider_v"):
		l.Weapon, l.Armor, l.Helm = WScimitar, 0.6, HelmFur
	case is("fire_laden_camel"):
		l.Weapon, l.Helm, l.Cart = WTorch, HelmNone, "firecamel"
	case is("shock_lancer", "shock_lancer_v"):
		l.Weapon, l.Barding, l.Armor, l.Helm, l.Plume = WSword, true, 0.9, HelmGreat, true
	case is("commune_pike_band", "FLEMISHPIKEMAN"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WPike, 0, HelmKettle, 0.2
	case is("tower_builder_footman", "tower_builder_footman_v", "tower_builder_footman_2", "tower_builder_footman_v_2"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WSpear, 2, HelmNasal, 0.6
	case is("wagon_fort_gun_cart", "wagon_fort_gun_cart_v"):
		l.Cart, l.Siege = "hussite", ""
	case is("great_siege_gun"):
		l.Siege = "cannon"
	case is("war_hammer_footman", "war_hammer_footman_v"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WMace, 1, HelmConical, 0.5
	case is("pala_royal_guard_chariot", "pala_royal_guard_chariot_v", "pala_royal_guard_chariot_2", "pala_royal_guard_chariot_v_2"):
		l.Mount, l.Cart, l.Weapon = MFoot, "chariot", WBow
	case is("whip_blade_warrior", "whip_blade_warrior_v"):
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Bare = WWhip, 1, HelmTurban, 0, true
	case is("ocean_expedition_ship"):
		l.Ship = "thirisadai"
	case is("disc_blade_thrower", "disc_blade_thrower_v"):
		l.Weapon, l.Helm, l.Armor = WChakram, HelmTurban, 0.1
	case is("pratihara_picked_rider", "pratihara_picked_rider_v"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WJavelin, 1, HelmTurban, 0
	case is("camel_outrider"):
		l.Weapon, l.Helm = WSpear, HelmTurban
	case is("shield_cohort_captain", "shield_cohort_captain_v"):
		l.Weapon, l.Armor, l.Helm, l.Plume, l.Cape = WSword, 0.9, HelmRoman, true, true
	case is("cohort_footman"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WSword, 3, HelmRoman, 0.8
	case is("horn_bow_bowman", "horn_bow_bowman_v"):
		l.Weapon, l.Helm, l.Armor = WBow, HelmConical, 0.3
	case is("royal_standing_rider", "royal_standing_rider_v"):
		l.Weapon, l.Barding, l.Armor, l.Helm, l.Shield = WLance, true, 0.9, HelmConical, 1
	case is("chained_heavy_rider", "chained_heavy_rider_v"):
		l.Weapon, l.Barding, l.Armor, l.Helm = WMace, true, 1, HelmConical
	case is("thunder_bomb_thrower"):
		l.Weapon, l.Helm, l.Armor = WIronBomb, HelmCap, 0.3
	case is("two_hand_glaive_footman", "two_hand_glaive_footman_v"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WHalberd, 0, HelmConical, 0.6
	case is("camel_stone_engine"):
		l.Mount, l.Siege, l.Weapon = MCamel, "", WSling
	case is("white_plume_guard", "white_plume_guard_v"):
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Plume = WSword, 1, HelmConical, 0.5, true
	case is("war_chariot", "WARCHAR2"):
		l.Cart, l.Siege = "warchariot", ""
	case is("liu_bei", "cao_cao", "sun_jian"):
		l.Weapon, l.Armor, l.Helm, l.Cape, l.Plume, l.Scale = WSword, 1, HelmConical, true, true, 1.12
	case is("tiger_and_leopard_rider", "tiger_and_leopard_rider_v"):
		l.Weapon, l.Barding, l.Armor, l.Helm = WLance, true, 0.9, HelmConical
	case is("northern_horseback_shooter"):
		l.Weapon, l.Helm = WBow, HelmFur
	case is("fire_arrow_bowman", "fire_arrow_bowman_v"):
		l.Weapon, l.Helm = WBow, HelmConical
	case is("danyang_picked_soldier"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WSword, 1, HelmConical, 0.5
	case is("mounted_lance_brave", "mounted_lance_brave_v"):
		l.Weapon, l.Helm, l.Armor = WSpear, HelmNone, 0
	case is("thong_stone_rider", "thong_stone_rider_v"):
		l.Weapon, l.Helm = WSling, HelmNone
	case is("highland_dart_warrior", "highland_dart_warrior_v"):
		l.Weapon, l.Shield, l.Helm, l.Bare = WJavelin, 0, HelmFeather, true
	case is("shrine_warden", "ETemple Guard"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WClub, 1, HelmFeather, 0.4
	case is("ebony_bow_hunter", "ebony_bow_hunter_v"):
		l.Weapon, l.Helm, l.Bare, l.HasPnt, l.Paint = WLongbow, HelmFeather, true, true, hexc(0x2a2a2a)
	case is("paddle_club_warrior", "paddle_club_warrior_v"):
		l.Weapon, l.Helm, l.Bare, l.Scale = WClub, HelmFeather, true, 1.08
	case is("royal_axe_retainer", "EJomsviking"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WAxe, 1, HelmNasal, 0.5
	case is("household_shieldman", "EHearth Troop"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WSpear, 1, HelmNasal, 0.6
	case is("gothic_noble_horse", "EJarl"):
		l.Weapon, l.Helm, l.Armor, l.Cape = WAxe, HelmNasal, 0.7, true
	case is("VARANGIAN", "EVARANGIAN", "VARG", "EVARG"):
		l.Weapon, l.Shield, l.Helm, l.Armor = WAxe, 1, HelmNasal, 0.6
	}
	// 정예 접두어로 시작하는 고유 유닛은 갑옷을 조금 더 두껍게
	if strings.HasPrefix(u.Name, "숙련") {
		l.Armor = math.Min(1, l.Armor+0.15)
	}
}

func cartMesh(m *Mesh, kind string, st *ArtStyle, pc RGB, l Look, walk float64, attack humanPose) {
	wood := st.Wood.Mix(hexc(0x8a6a44), 0.3)
	switch kind {
	case "mule":
		muleCartMesh(m, st, pc, walk)
	case "trade":
		horseMesh(m, hexc(0x8a6a4a), false, pc, walk, 0.8)
		m.Transform(func(p V3) V3 { return p.Add(v3(0.25, 0, 0)) })
		m.Begin(2)
		wheel(m, v3(-0.2, 0.16, 0.1), 0.1, wood)
		wheel(m, v3(-0.2, -0.16, 0.1), 0.1, wood)
		m.Box(-0.4, -0.15, 0.12, 0.02, 0.15, 0.25, wood, wood)
		m.Box(-0.35, -0.12, 0.25, -0.05, 0.12, 0.38, hexc(0xc8a870), hexc(0xd8b880))
	case "chariot", "warchariot", "scythe":
		chariotMesh(m, kind, st, pc, l, walk, attack)
	case "wagon":
		horseMesh(m, hexc(0x6a4a3a), false, pc, walk, 0.85)
		m.Transform(func(p V3) V3 { return p.Add(v3(0.3, 0, 0)) })
		m.Begin(2)
		wheel(m, v3(-0.15, 0.2, 0.12), 0.12, wood.Scale(0.8))
		wheel(m, v3(-0.15, -0.2, 0.12), 0.12, wood.Scale(0.8))
		m.Box(-0.4, -0.18, 0.12, 0.05, 0.18, 0.2, wood, wood)
		m.Box(-0.4, -0.18, 0.2, 0.05, -0.15, 0.4, wood, wood)
		m.Box(-0.4, 0.15, 0.2, 0.05, 0.18, 0.4, wood, wood)
		m.GableX(-0.4, -0.18, 0.05, 0.18, 0.4, 0.15, 0.02, hexc(0x9a3a2a), wood)
	case "firecamel":
		top := camelMesh(m, walk, 1)
		m.Begin(3)
		m.Box(top.X-0.1, -0.08, top.Z, top.X+0.08, 0.08, top.Z+0.1, wood, wood)
		m.Glow(hexc(0xff8a1a), top.Add(v3(-0.05, 0, 0.1)), top.Add(v3(0.05, 0, 0.1)), top.Add(v3(0, 0, 0.25)))
	}
}

// unitMesh는 유닛 하나의 3D 모형을 만든다(+x 방향을 바라봄). dir은 회전각(라디안).
func unitMesh(u *UnitData, civ *CivData, pc RGB, dir float64, anim int, frame int) *Mesh {
	return fieldUnitMesh(u, civ, pc, dir, anim, frame, 0)
}

func fieldUnitMesh(u *UnitData, civ *CivData, pc RGB, dir float64, anim int, frame int, variant fieldVariant) *Mesh {
	if b := modAddedUnit(u); b != nil {
		u = b // a unit a user mod added looks like the unit it is based on (mods.go)
	}
	inUnitMesh = true
	defer func() { inUnitMesh = false }()
	st := styleOf(civ)
	st = revision57UnitStyle(u, st)
	l := baseLook(u, st)
	fieldPeriod(u, civ).apply(&l)
	variant.apply(&l)
	m := NewMesh()
	m.Unit = true
	walk, atk := 0.0, 0.0
	switch anim {
	case 1: // 걷기
		walk = math.Sin(float64(frame) / float64(walkFrames) * 2 * math.Pi)
	case 2: // 공격·채집
		atk = []float64{0, 0.5, 1, 0.5}[frame%4]
	}
	fight := anim == 2
	fitRoleAttire(u, st, &l, walk, anim)
	if sm := specialMesh(u, civ, pc, walk, atk, fight); sm != nil {
		sm.Unit = true
		if dir != 0 {
			sm.Transform(func(p V3) V3 { return rotZ(p, dir) })
		}
		return sm
	}
	defer func() {
		// 사람 키에 견준 실제 크기(말·낙타는 사람보다 길고 크며, 공성 무기는 수레·집채만 하다)
		if k := sizeScale(l); k != 1 {
			m.Transform(func(p V3) V3 { return p.Mul(k) })
		}
	}()
	switch {
	case l.Ship != "":
		drawShip(m, l.Ship, st, pc, walk, l.Tier, u.ID, atk)
	case l.Cart == "hussite":
		hussiteWagon(m, st, pc, anim, walk, atk, u.ID == 1706)
	case l.Cart != "":
		cartMesh(m, l.Cart, st, pc, l, walk, humanPose{attack: atk, fight: fight})
		roleCartCargo(m, st, pc, u, l, variant)
	case l.Siege == "counterweight" && anim == 3:
		siegeMesh(m, "trebpacked", st, pc, 0, 0) // 해체해 수레에 실은 모습
	case l.Siege == "pullrope" && st.Civ == "yinshang":
		shangSlingTeam(m, st, pc, walk, atk)
	case l.Siege == "pullrope":
		tractionTrebuchetMesh58(m, st, pc, walk, atk)
		tractionBindings(m, st, pc)
	case l.Siege == "hwacha" && st.Civ == "haedong" && civ.heritageYear > 0 && civ.heritageYear < 1451:
		volleyBowCart(m, st, pc, atk, l.Tier)
	case l.Siege == "stonecart" && u.ID >= 9229 && u.ID <= 9231:
		slingCart(m, st, pc, atk, l.Tier)
	case l.Siege == "cannon" && u.ID == 1709:
		haufniceMesh(m, st, pc, atk)
	case l.Siege != "":
		siegeMesh(m, l.Siege, st, pc, atk, l.Tier)
		if u.ID == 9233 {
			towerBoltDeck(m, st, atk)
		}
	case l.Mount == MHorse:
		coat := hexc(0x6a4a32)
		if u.Int == "outrider" || u.Int == "light_horseman" {
			coat = hexc(0x9a7a5a)
		}
		horseKit = eaHorseKit(u, l, st)
		seat := horseMesh(m, coat, l.Barding, pc, walk, 1)
		horseKit = horseKitT{}
		fieldHorseGear(m, l, pc, seat)
		humanMesh(m, st, l, pc, seat, humanPose{attack: atk, sit: true, fight: fight})
	case l.Mount == MCamel:
		seat := camelMesh(m, walk, 1)
		humanMesh(m, st, l, pc, seat, humanPose{attack: atk, sit: true, fight: fight})
	case l.Mount == MElephant:
		seat := elephantMesh(m, walk, l.Scale, l.Howdah, st, pc)
		siamElephantTack(m, l, st, pc)
		if u.Int == "ramming_tusker" || u.Int == "siege_ramming_tusker" {
			armoredElephant58(m, l, st)
		}
		if l.Howdah == 2 {
			boltElephantCrew(m, st, l, pc, seat, atk)
		} else {
			hl := l
			hl.Scale = 0.85
			humanMesh(m, st, hl, pc, seat, humanPose{attack: atk, sit: true, fight: fight})
		}
	default:
		humanMesh(m, st, l, pc, v3(0, 0, 0), humanPose{walk: walk, attack: atk, fight: fight})
	}
	campaignHeroDecoration(m, u, pc)
	if variant == fieldRaiseLadder {
		raiseSiegeLadder(m, st, l, pc, atk)
	} else {
		revision57UnitDecoration(m, u, st, l, pc)
	}
	if dir != 0 {
		m.Transform(func(p V3) V3 { return rotZ(p, dir) })
	}
	return m
}

// sizeScale: 유닛 종류별 모형 배율
func sizeScale(l Look) float64 {
	return sizeScale0(l) * (1 + 0.07*float64(l.Tier)*ternF(l.Siege != "" || l.Ship != "", 1, 0))
}

// shipScale: 배는 사람에 견줘 실제처럼 크다(고깃배 1.5배 ~ 갤리온·전함 2배 이상)
func shipScale(kind string) float64 {
	k := 1.8
	switch kind {
	case "fishing", "demo":
		k = 1.5
	case "transport", "cog":
		k = 1.8
	case "galley", "fire", "thirisadai", "dragonboat", "dragon":
		k = 1.9
	case "cannon", "caravel", "turtle", "roundhull", "catgalleon":
		k = 2.0
	case "siphonship", "carrack", "louchuan":
		k = 2.1
	}
	return k * 1.2
}

func sizeScale0(l Look) float64 {
	if l.Ship != "" {
		return shipScale(l.Ship)
	}
	// 공성 무기는 사람보다 훨씬 크다(이전 크기의 두 배)
	switch l.Siege {
	case "ram":
		return 2.24 // 충차: 3.2의 70%
	case "stonecart":
		return 2.45 // 망고넬 투석기·오나거: 3.5의 70%
	case "hwacha":
		return 1.6 // 신기전 화차: 3.2의 절반
	case "boltcart":
		return 3.2
	case "cannon":
		return 1.7 // 사석포·호우프니체: 3.4의 절반
	case "organ":
		return 1.5 // 오르간포: 3.0의 절반
	case "tower":
		return 2.5
	case "counterweight", "pullrope":
		return 2.0
	}
	switch l.Cart {
	case "wagon", "hussite":
		return 2.6 // 조선 화차·전차, 후스 전투 마차도 공성 무기처럼 크게
	case "":
	default:
		return 1.3
	}
	switch l.Mount {
	case MHorse, MCamel:
		return 1.3
	case MElephant:
		return 1.725 // 코끼리는 말보다 훨씬 크다(이전의 1.5배)
	}
	return 1
}
