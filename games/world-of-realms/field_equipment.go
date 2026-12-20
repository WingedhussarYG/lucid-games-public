package main

// 무기 분류·전투 수치와 별개로, 같은 무기를 다르게 쥐거나 장식하는 병종.
type fieldEquipment uint8

const (
	kitLongAxe fieldEquipment = iota + 1
	kitDaneAxe
	kitFrancisca
	kitRoyalAxe
	kitOrder
	kitJaguar
	kitJade
	kitUnku
	kitPavise
	kitHussar
	kitAdarga
	kitShotel
	kitArambai
	kitKarambit
	kitRattan
	kitHammer
	kitBomb
	kitEarlyTiger
	kitBolas
	kitAtlatl
	kitEbony
	kitPaddle
	kitArcherGuard
	kitMarine
	kitSarissa
	kitRhomphaia
	kitSling
	kitCoLoa
	kitTanko
	kitCheonbo
	kitTaj
	kitLadder
	kitShock
	kitBoltCrew
)

func fieldLook(u *UnitData, l *Look, st *ArtStyle) {
	switch u.ID {
	case 232, 534:
		l.Equipment = kitLongAxe
	case 2712:
		l.Equipment = kitDaneAxe
	case 281, 531:
		l.Equipment = kitFrancisca
	case 25, 554:
		l.Equipment = kitOrder
	case 46, 557:
		l.Helm, l.Plume = HelmBork, false
	case 726:
		l.Equipment, l.Bare, l.HasPnt, l.Plume = kitJaguar, false, false, false
	case 763, 765:
		l.Equipment = kitJade
	case 881:
		l.Equipment = kitUnku
	case 866, 868:
		l.Equipment = kitPavise
	case 869, 871:
		l.Equipment = kitHussar
	case 1012:
		l.Equipment = kitAdarga
	case 1016, 1018:
		l.Equipment = kitShotel
	case 1126, 1128:
		l.Equipment = kitArambai
	case 1123, 1125:
		l.Equipment = kitKarambit
	case 1129, 1131:
		l.Equipment = kitRattan
	case 1655, 1657:
		l.Equipment = kitShock
	case 1701, 1703:
		l.Equipment = kitHammer
	case 1738, 1740:
		l.Weapon = WSpear
	case 1911:
		l.Weapon, l.Equipment = WIronBomb, kitBomb
	case 1949:
		l.Barding, l.Equipment = false, kitEarlyTiger
	case 2566, 2568:
		l.Weapon = WSpear
	case 2569, 2571:
		l.Equipment = kitBolas
	case 2562, 2564:
		l.Equipment = kitAtlatl
	case 2579, 2581:
		l.Equipment = kitEbony
	case 2582, 2584:
		l.Equipment = kitPaddle
	case 41, 555, 759, 761:
		l.Shield = 1
	case aImmortal, aImmortalE:
		l.Equipment = kitArcherGuard
	case aEpibatai, aEpibataiE:
		l.Equipment = kitMarine
	case aPhalanx:
		if st.Civ == "makedon" {
			l.Equipment = kitSarissa
		}
	case aRhomphaia, aRhomphaiaE:
		l.Equipment = kitRhomphaia
	case 1923, 9286, 9287:
		l.Equipment = kitSling
	case 9292, 9293:
		l.Equipment = kitCoLoa
	case 9294, 9295:
		l.Equipment = kitTanko
	}
}

// 별도 유닛 ID나 저장 필드 없이 현재 임무와 연구 상태를 그림 캐시에 반영한다.
type fieldVariant int8

const (
	fieldCheonbo fieldVariant = iota + 1
	fieldSafavid
	fieldRoundShield
	fieldAdarga
	fieldRoyalAxe
	fieldEarlyRider
	fieldDart
	fieldRaiseLadder
	fieldPaddedArcher
)

func fieldVariantFor(g *Game, e *Ent, p *Player) fieldVariant {
	if isNodang60(e.U) && p.Techs[utCheonbo60] {
		return fieldCheonbo
	}
	if (e.U.ID == 9276 || e.U.ID == 9277) && e.Anim == 2 {
		if t := g.E(e.Tgt); t != nil && t.T == EBuilding {
			return fieldRaiseLadder
		}
	}
	if g.Script == nil {
		return 0
	}
	switch p.Civ.Key {
	case "eranshahr":
		if g.Script.Civ == "eranshahr" && p.Civ.heritageYear >= 1500 && p.Civ.heritageYear <= 1514 && (e.U.Cat == "cavalry" || e.U.Cat == "horsearcher") && g.Allied(e.Owner, g.Human) {
			return fieldSafavid
		}
	case "zipa":
		if p.Name != "판체족" && e.U.Int == "bowman" && g.Script.Civ == "zipa" {
			return fieldDart
		}
	}
	return 0
}

// 연도만으로 결정되는 장비는 아이콘과 전장 모형에 똑같이 적용한다.
// 연도 0은 일반전이므로 단계별 기본 장비를 유지한다.
func fieldPeriod(u *UnitData, c *CivData) fieldVariant {
	y := c.heritageYear
	if y == 0 {
		return 0
	}
	switch c.Key {
	case "england":
		if (u.ID == 8 || u.ID == 530) && y >= 1337 && y <= 1453 {
			return fieldPaddedArcher
		}
	case "francia":
		if (u.ID == 281 || u.ID == 531) && y >= 1200 {
			return fieldRoyalAxe
		}
	case "maghreb":
		if u.ID == 1010 || u.ID == 1012 {
			if y < 1200 {
				return fieldRoundShield
			}
			return fieldAdarga
		}
	case "lithuania", "poland":
		if u.ID == 1707 && y < 1569 {
			return fieldEarlyRider
		}
	case "maya_cities":
		if y >= 250 && y <= 900 && (u.Int == "bowman" || u.Int == "javelineer" || u.Int == "javelineer_v") {
			return fieldDart
		}
	}
	return 0
}

func (v fieldVariant) apply(l *Look) {
	switch v {
	case fieldCheonbo:
		l.Equipment = kitCheonbo
	case fieldSafavid:
		if l.Mount == MHorse {
			l.Equipment, l.Plume = kitTaj, false
		}
	case fieldRoundShield:
		l.Equipment, l.Shield = 0, 1
	case fieldAdarga:
		l.Equipment = kitAdarga
	case fieldRoyalAxe:
		l.Equipment = kitRoyalAxe
	case fieldEarlyRider:
		l.Wings, l.Barding, l.Shield, l.Plume = false, true, 2, false
	case fieldDart:
		l.Weapon, l.Equipment = WJavelin, kitAtlatl
	case fieldRaiseLadder:
		l.Equipment, l.Weapon = kitLadder, WNone
	case fieldPaddedArcher:
		l.Helm, l.Plume, l.Armor = HelmKettle, false, .23
	}
}
