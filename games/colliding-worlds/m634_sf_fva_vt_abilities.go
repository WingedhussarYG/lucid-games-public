package main

import "strings"

var qfAHOps = map[string]string{}

func qfAHa(name, original, op string, target int, energy, cool, reach, radius, magnitude, duration float64) SFAbility {
	return SFAbility{Key: op, Name: name, Orig: original + "", Kind: AbCustom, Tgt: target, Energy: energy, Cool: cool, Range: reach, Radius: radius, Dmg: magnitude, Dur: duration, Col: hexc(0x82cfff)}
}
func qfAHSet(f *SFFaction, suffix string, aa ...SFAbility) {
	u := f.byKey[f.Key+"_"+suffix]
	if u == nil {
		return
	}
	for i := range aa {
		a := &aa[i]
		op := a.Key
		a.Key = u.Key + "_" + strings.ReplaceAll(op, ":", "_")
		qfAHOps[a.Key] = op
		a.Desc = qfAHDescription(op)
		if op == "passive:frost" || op == "passive:mebotot" || op == "passive:incinerate" {
			a.Energy = 4
		}
		if a.Cool >= 70 {
			a.Age = 2
		}
		if op == "passive:animal" || op == "passive:strength" {
			u.HP += a.Dmg
		}
		if op == "passive:longrifle" {
			u.Rng += a.Dmg
		}
		switch op {
		case "bolt":
			a.Kind = AbBolt
		case "blast":
			a.Kind = AbBlast
		case "storm":
			a.Kind = AbStorm
		case "heal":
			a.Kind = AbHeal
		case "reveal":
			a.Kind = AbReveal
		case "blink":
			a.Kind = AbBlink
		}
		if strings.HasPrefix(op, "summon:") {
			a.Kind = AbSummon
			a.Unit = f.Key + "_" + strings.TrimPrefix(op, "summon:")
			a.Count = int(a.Dmg)
			a.Dmg = 0
		}
		if strings.HasPrefix(op, "passive:") {
			a.Passive = true
		}
		if a.Kind == AbCustom {
			sfAbCustom[a.Key] = qfAHCast
			sfAbCustomAI[a.Key] = qfAHAI
			sfAbCustomDesc[a.Key] = a.Desc
		}
	}
	u.Abilities = nil
	for i := range aa {
		u.Abilities = append(u.Abilities, &aa[i])
	}
}
func qfAHDescription(op string) string {
	switch op {
	case "holy":
		return "축복의 손길: 다친 아군 하나의 체력을 단번에 채워 줍니다. 적에게는 쓸 수 없습니다."
	case "invulnerable":
		return "맹세의 장벽: 짧은 동안 어떤 피해도 받지 않습니다."
	case "resurrect":
		return "회귀의 기도: 둘레에서 막 쓰러진 아군 병사를 최대 6명까지 다시 일으킵니다. 영웅과 이미 일으킨 자리는 빼고요."
	case "teleport":
		return "집결 관문: 곁에 있는 아군과 함께 고른 곳으로 한꺼번에 건너갑니다."
	case "siphon":
		return "기력 착취: 적의 에너지를 빼앗아 자기 것으로 삼습니다."
	case "dispel":
		return "정화의 물결: 둘레 아군에게 걸린 나쁜 효과와 적에게 걸린 좋은 효과를 씻어 내고, 소환된 것들에게 피해를 줍니다."
	case "steal":
		return "기세 가로채기: 적이 받은 강화 하나(공격·속도·방어)를 걷어 와 자신에게 겁니다."
	case "polymorph", "hex":
		return "변이 저주: 영웅이 아닌 적 병사 하나를 잠시 아무것도 못 하는 짐승꼴로 묶어 둡니다."
	case "dadebal":
		return "운명 엮기: 둘레 아군을 하나로 엮어, 한 명이 받은 피해를 엮인 동료들이 나눠 받습니다."
	case "ancestral":
		return "선조의 부름: 막 쓰러진 아군 대형 전사 하나를 다시 일으킵니다."
	case "devour":
		return "통째로 삼키기: 영웅이 아닌 지상 병사 하나를 물고 놓지 않으며 계속 피해를 줍니다. 삼킨 쪽이 쓰러지면 풀려납니다."
	case "mirror":
		return "잔상 분신: 공격력이 없는 잔상 둘을 만듭니다. 잔상은 약하고 곧 흩어집니다."
	case "sarolik":
		return "그림자 걸음: 잠시 모습을 감추고 빨라지며, 숨은 채 처음 때리는 공격이 더 아픕니다."
	case "rebirth":
		return "불사의 서약: 쓰러질 만큼 다치면 잠시 뒤 같은 몸으로 다시 일어섭니다. 다시 쓸 수 있을 때까지는 발동하지 않습니다."
	case "split":
		return "세 갈래 분신: 성질이 다른 정령 셋으로 갈라져 싸웁니다. 정령이 하나라도 남으면 시간이 다 된 뒤 원래 모습으로 돌아오고, 모두 쓰러지면 함께 쓰러집니다."
	case "factory":
		return "야전 조립대: 잠깐 서 있는 조립대를 세웁니다. 조립대는 작은 자동 공병을 일정 간격으로 내보냅니다."
	case "doom":
		return "업화 낙인: 대상을 계속 태웁니다. 낙인이 찍힌 채 쓰러지면 그 자리에서 화염 사도가 일어나 시전자 편에서 싸웁니다. 영웅과 건물에는 걸 수 없습니다."
	case "transmute":
		return "황금 저주: 영웅이 아닌 적 병사 하나에게 최대 체력의 60%만큼 피해를 줍니다. 이 저주로 쓰러지면 그 몸값만큼 금을 얻습니다."
	case "nobubut":
		return "작업 외골격: 무거운 작업 외골격을 입거나 벗습니다. 체력 비율·인구·재사용 대기는 그대로 이어집니다."
	case "passive:resistance":
		return "단단한 가죽: 받는 모든 피해가 30% 줄어듭니다."
	case "buff:ethereal":
		return "넋 띄우기: 잠시 몸을 흐리게 만들어 받는 피해가 70% 줄지만, 그동안 일반 공격을 할 수 없습니다."
	case "militia":
		return "비상 소집: 일꾼이 30초 동안 무기를 들고 싸웁니다. 시간이 지나면 다시 일꾼으로 돌아갑니다."
	case "chain", "rivozir":
		return "튀는 번개: 가까운 대상에게 차례로 옮겨 가며 최대 4명을 칩니다. 같은 대상은 두 번 맞지 않고, 옮길 때마다 위력이 20% 줄어듭니다."
	}
	if strings.HasPrefix(op, "passive:") {
		return "지속 효과. 전투·시간·자원 체계에 맞춰 상시 적용됩니다."
	}
	if strings.HasPrefix(op, "summon:") {
		return "한시적인 지원 병력을 소환합니다. 소환 개체도 실제 유닛으로 전투에 참여합니다."
	}
	if strings.HasPrefix(op, "buff:") {
		return "일정 시간 동안 공격·이동·방어 능력을 강화합니다."
	}
	return "전투 수치와 시대 체계에 맞춰 적용되는 고유 기술입니다."
}
func qfAHConfigure(f *SFFaction) {
	A := qfAHa
	if f.Key == "fva_valentine" {
		qfAHSet(f, "peasant", A("항목", "", "militia", AtSelf, 0, 35, 0, 0, 0, 30))
		qfAHSet(f, "militia", A("항목", "", "peasant", AtSelf, 0, 1, 0, 0, 0, 0))
		qfAHSet(f, "zuvefi", A("항목", "", "buff:defend", AtSelf, 0, 18, 0, 0, 0, 12))
		qfAHSet(f, "rifleman", A("항목", "", "passive:longrifle", AtSelf, 0, 0, 0, 0, 1, 0))
		qfAHSet(f, "knight", A("항목", "", "passive:animal", AtSelf, 0, 0, 0, 0, 60, 0))
		qfAHSet(f, "priest", A("항목", "", "heal", AtAlly, 8, 3, 7, 0, 45, 0), A("항목", "", "dispel", AtGround, 35, 10, 7, 3, 100, 0), A("항목", "", "buff:dogevef", AtAlly, 25, 12, 7, 0, 0, 25))
		qfAHSet(f, "sorceress", A("항목", "", "slow", AtEnemy, 20, 8, 7, 0, 0, 16), A("항목", "", "invisibility", AtAlly, 35, 18, 7, 0, 0, 30), A("항목", "", "polymorph", AtEnemy, 65, 28, 7, 0, 0, 8))
		qfAHSet(f, "dofazuz", A("항목", "", "steal", AtEnemy, 25, 8, 7, 0, 0, 15), A("항목", "", "control_summon", AtEnemy, 55, 30, 7, 0, 0, 25), A("항목", "", "passive:feedback", AtSelf, 0, 0, 0, 0, 16, 0), A("항목", "", "passive:resistance", AtSelf, 0, 0, 0, 0, .7, 0))
		qfAHSet(f, "gyrocraft", A("항목", "", "passive:detection", AtSelf, 0, 0, 0, 0, 9, 0), A("항목", "", "blast", AtGround, 0, 9, 5, 2, 65, 0), A("항목", "", "passive:sifavir", AtSelf, 0, 0, 0, 0, 15, 0))
		qfAHSet(f, "mortar", A("항목", "", "reveal", AtGround, 0, 30, 20, 7, 0, 15), A("항목", "", "passive:splash", AtSelf, 0, 0, 0, 0, 15, 0))
		qfAHSet(f, "siege_ram", A("항목", "", "passive:sifavir", AtSelf, 0, 0, 0, 0, 25, 0))
		qfAHSet(f, "gryphon", A("항목", "", "passive:splash", AtSelf, 0, 0, 0, 0, 18, 0), A("항목", "", "passive:animal", AtSelf, 0, 0, 0, 0, 60, 0))
		qfAHSet(f, "molozus", A("항목", "", "shackle", AtEnemy, 45, 18, 7, 0, 120, 6), A("항목", "", "cloud", AtGround, 45, 25, 7, 3, 0, 12), A("항목", "", "passive:animal", AtSelf, 0, 0, 0, 0, 50, 0))
		qfAHSet(f, "paladin", A("항목", "", "holy", AtGround, 35, 8, 7, 1, 180, 0), A("항목", "", "invulnerable", AtSelf, 40, 40, 0, 0, 0, 9), A("항목", "", "passive:armor_aura", AtSelf, 0, 0, 0, 7, .82, 0), A("항목", "", "resurrect", AtGround, 100, 100, 8, 6, 6, 0))
		qfAHSet(f, "lizolim", A("항목", "", "storm", AtGround, 55, 15, 8, 3, 180, 6), A("항목", "", "summon:water_elemental", AtGround, 50, 25, 6, 0, 1, 45), A("항목", "", "passive:mana_aura", AtSelf, 0, 0, 0, 7, 1.3, 0), A("항목", "", "teleport", AtGround, 90, 70, 30, 5, 0, 0))
		qfAHSet(f, "hill_thane", A("항목", "", "riluzat", AtEnemy, 40, 10, 7, 0, 110, 3), A("항목", "", "stomp", AtSelf, 50, 16, 0, 3, 90, 3), A("항목", "", "passive:bash", AtSelf, 0, 0, 0, 0, 25, 1.2), A("항목", "", "buff:effigy", AtSelf, 85, 90, 0, 0, 0, 25))
		qfAHSet(f, "ember_mage", A("항목", "", "storm", AtGround, 55, 15, 8, 3, 210, 6), A("항목", "", "banish", AtEnemy, 30, 13, 7, 0, 0, 7), A("항목", "", "siphon", AtEnemy, 10, 12, 7, 0, 65, 0), A("항목", "", "flamebird", AtGround, 100, 100, 6, 0, 1, 70))
		qfAHSet(f, "flamebird", A("항목", "", "passive:flamebird", AtSelf, 0, 0, 0, 3, 12, 0))
		qfAHSet(f, "flamebird_egg", A("항목", "", "passive:egg", AtSelf, 0, 0, 0, 0, 0, 8))
	} else {
		qfAHSet(f, "bapo", A("항목", "", "passive:pillage", AtSelf, 0, 0, 0, 0, 2, 0))
		qfAHSet(f, "grunt", A("항목", "", "passive:strength", AtSelf, 0, 0, 0, 0, 35, 0), A("항목", "", "passive:pillage", AtSelf, 0, 0, 0, 0, 2, 0))
		qfAHSet(f, "taririf", A("항목", "", "passive:regen", AtSelf, 0, 0, 0, 0, 1.2, 0))
		qfAHSet(f, "berserker", A("항목", "", "buff:berserk", AtSelf, 0, 25, 0, 0, 0, 10), A("항목", "", "passive:regen", AtSelf, 0, 0, 0, 0, 1.8, 0))
		qfAHSet(f, "demolisher", A("항목", "", "passive:oil", AtSelf, 0, 0, 0, 2, 14, 4))
		qfAHSet(f, "shaman", A("항목", "", "purge", AtEnemy, 25, 8, 7, 0, 80, 5), A("항목", "", "vasivov", AtAlly, 35, 16, 7, 2, 16, 12), A("항목", "", "buff:battlerage", AtAlly, 35, 12, 7, 0, 0, 25))
		qfAHSet(f, "fetish_doctor", A("항목", "", "summon:watch_totem", AtGround, 20, 12, 6, 0, 1, 75), A("항목", "", "summon:still_totem", AtGround, 35, 18, 6, 0, 1, 45), A("항목", "", "summon:mend_totem", AtGround, 45, 25, 6, 0, 1, 25))
		qfAHSet(f, "ghost_strider", A("항목", "", "dadebal", AtGround, 35, 18, 7, 4, .35, 25), A("항목", "", "dispel", AtGround, 40, 13, 7, 3, 140, 0), A("항목", "", "ancestral", AtGround, 70, 35, 7, 4, 1, 0), A("항목", "", "buff:ethereal", AtSelf, 0, 15, 0, 0, 0, 10), A("항목", "", "passive:resistant_skin", AtSelf, 0, 0, 0, 0, 0, 0))
		qfAHSet(f, "raider", A("항목", "", "entangle", AtEnemy, 0, 14, 6, 0, 0, 7), A("항목", "", "passive:pillage", AtSelf, 0, 0, 0, 0, 2, 0))
		qfAHSet(f, "fova", A("항목", "", "devour", AtEnemy, 0, 30, 2, 0, 35, 20), A("항목", "", "passive:attack_aura", AtSelf, 0, 0, 0, 7, 1.2, 0))
		qfAHSet(f, "gale_rider", A("항목", "", "passive:poison", AtSelf, 0, 0, 0, 0, 7, 5))
		qfAHSet(f, "luguvit", A("항목", "", "concoction", AtEnemy, 0, 1, 3, 3, 250, 0), A("항목", "", "passive:oil", AtSelf, 0, 0, 0, 2, 12, 5))
		qfAHSet(f, "miberi", A("항목", "", "passive:splash", AtSelf, 0, 0, 0, 2, 25, 0))
		qfAHSet(f, "sesibar", A("항목", "", "sarolik", AtSelf, 35, 18, 0, 0, 70, 12), A("항목", "", "mirror", AtSelf, 50, 28, 0, 0, 2, 25), A("항목", "", "passive:critical", AtSelf, 0, 0, 0, 0, 1, 0), A("항목", "", "zofemiv", AtSelf, 90, 85, 0, 3, 300, 6))
		qfAHSet(f, "dosire", A("항목", "", "chain", AtEnemy, 45, 12, 7, 4, 100, 0), A("항목", "", "reveal", AtGround, 30, 25, 35, 9, 0, 20), A("항목", "", "wolves", AtGround, 50, 25, 6, 0, 2, 50), A("항목", "", "earthquake", AtGround, 90, 85, 9, 5, 280, 10))
		qfAHSet(f, "zufafos", A("항목", "", "nutadod", AtGround, 40, 12, 8, 2, 120, 0), A("항목", "", "stomp", AtSelf, 45, 16, 0, 3, 90, 3), A("항목", "", "passive:endurance_aura", AtSelf, 0, 0, 0, 7, 1.15, 0), A("항목", "", "passive:rebirth", AtSelf, 0, 0, 0, 0, 0, 120))
		qfAHSet(f, "shade_stalker", A("항목", "", "rivozir", AtAlly, 40, 12, 7, 4, 150, 0), A("항목", "", "hex", AtEnemy, 35, 15, 7, 0, 0, 7), A("항목", "", "summon:fang_totem", AtGround, 30, 12, 6, 0, 1, 40), A("항목", "", "voodoo", AtSelf, 100, 95, 0, 5, 0, 12))
		qfAHSet(f, "mend_totem", A("항목", "", "passive:heal_aura", AtSelf, 0, 0, 0, 5, 8, 0))
		qfAHSet(f, "still_totem", A("항목", "", "passive:trap", AtSelf, 0, 0, 0, 3, 0, 5), A("항목", "", "passive:invisible", AtSelf, 0, 0, 0, 0, 0, 0))
		qfAHSet(f, "watch_totem", A("항목", "", "passive:detection", AtSelf, 0, 0, 0, 0, 11, 0), A("항목", "", "passive:invisible", AtSelf, 0, 0, 0, 0, 0, 0))
		qfAHSet(f, "shadow_wolf", A("항목", "", "passive:invisible", AtSelf, 0, 0, 0, 0, 0, 0))
		qfAHSet(f, "dire_wolf", A("항목", "", "passive:critical", AtSelf, 0, 0, 0, 0, .6, 0))
	}
	qfAHConfigureRaces(f)
}

func qfAHConfigureRaces(f *SFFaction) {
	A := qfAHa

	for _, u := range f.Units {
		look := qfAHLooks[u.Key]
		if u.Bld != BSpecB || len(u.Abilities) > 0 {
			continue
		}
		var a SFAbility
		switch look.Race {
		case "gnome", "goblin":
			a = A("항목", "", "blast", AtGround, 0, 18, 7, 2, 90, 0)
		case "lumema", "ligokab":
			a = A("항목", "", "heal", AtAlly, 20, 18, 7, 2, 100, 0)
		case "dabigi":
			a = A("항목", "", "buff:sprint", AtSelf, 0, 20, 0, 0, 0, 8)
		case "lolefis":
			a = A("항목", "", "heal", AtAlly, 25, 12, 7, 3, 65, 0)
		case "temezoz":
			a = A("항목", "", "storm", AtGround, 35, 16, 7, 2.5, 140, 4)
		case "bakolo":
			a = A("항목", "", "blink", AtGround, 0, 25, 9, 0, 0, 0)
		case "momeveg":
			a = A("항목", "", "buff:rage", AtSelf, 0, 25, 0, 0, 0, 12)
		case "dukosep":
			a = A("항목", "", "rivozir", AtAlly, 35, 16, 7, 4, 100, 0)
		case "cogsmith":
			a = A("항목", "", "repair", AtAlly, 0, 8, 6, 0, 90, 0)
		case "earthen":
			a = A("항목", "", "blast", AtGround, 30, 20, 7, 2.5, 110, 0)
		case "kibomo":
			a = A("항목", "", "roots", AtEnemy, 25, 14, 7, 0, 50, 5)
		case "undead":
			a = A("항목", "", "storm", AtGround, 0, 20, 7, 2.5, 120, 6)
		case "zudofev":
			a = A("항목", "", "dispel", AtGround, 25, 20, 6, 3, 100, 0)
		case "pokoneg":
			a = A("항목", "", "stomp", AtSelf, 35, 18, 0, 3, 90, 2)
		case "nitugez":
			a = A("항목", "", "nutadod", AtGround, 0, 18, 6, 2, 90, 0)
		case "putena":
			a = A("항목", "", "buff:rage", AtSelf, 0, 25, 0, 0, 0, 15)
		case "pumimel":
			a = A("항목", "", "buff:dogevef", AtSelf, 0, 25, 0, 0, 0, 20)
		case "lesusi":
			a = A("항목", "", "bolt", AtEnemy, 0, 18, 7, 0, 100, 0)
		default:
			a = A("항목", "", "buff:rage", AtSelf, 0, 20, 0, 0, 0, 12)
		}
		a.Add = true
		a.Orig = strings.TrimSuffix(a.Orig, "") + ""
		qfAHSet(f, strings.TrimPrefix(u.Key, f.Key+"_"), a)
	}
}

func qfAHConfigureTavern(f *SFFaction) {
	A := qfAHa
	qfAHSet(f, "tavern_furo", A("항목", "", "fork", AtEnemy, 45, 12, 7, 3, 100, 0), A("항목", "", "passive:frost", AtSelf, 0, 0, 0, 0, .65, 4), A("항목", "", "nodugal", AtSelf, 0, 1, 0, 0, 0, 0), A("항목", "", "summon:tavern_tornado", AtGround, 90, 90, 7, 0, 1, 25))
	qfAHSet(f, "tavern_tedufef", A("항목", "", "silence", AtGround, 35, 14, 7, 3, 0, 7), A("항목", "", "passive:mebotot", AtSelf, 0, 0, 0, 0, 10, 8), A("항목", "", "levizas", AtEnemy, 40, 14, 7, 0, 140, 6), A("항목", "", "charm", AtEnemy, 90, 80, 7, 0, 0, 0))
	qfAHSet(f, "tavern_vozovam", A("항목", "", "breath", AtGround, 45, 12, 7, 2.5, 120, 0), A("항목", "", "haze", AtGround, 35, 15, 7, 3, 0, 10), A("항목", "", "passive:brawler", AtSelf, 0, 0, 0, 0, .7, 0), A("항목", "", "split", AtSelf, 90, 100, 0, 0, 0, 30))
	qfAHSet(f, "tavern_gerigiv", A("항목", "", "summon:tavern_bear", AtGround, 50, 25, 6, 0, 1, 50), A("항목", "", "summon:tavern_spinehog", AtGround, 40, 20, 6, 0, 1, 45), A("항목", "", "summon:tavern_hawk", AtGround, 40, 20, 6, 0, 1, 45), A("항목", "", "stampede", AtGround, 90, 90, 9, 4, 300, 8))
	qfAHSet(f, "tavern_genero", A("항목", "", "storm", AtGround, 50, 15, 8, 3, 180, 6), A("항목", "", "howl", AtSelf, 35, 16, 0, 4, .65, 12), A("항목", "", "passive:cleave", AtSelf, 0, 0, 0, 2, 30, 0), A("항목", "", "doom", AtEnemy, 90, 90, 7, 0, 18, 25))
	qfAHSet(f, "tavern_bodeza", A("항목", "", "factory", AtGround, 50, 30, 6, 0, 0, 35), A("항목", "", "rockets", AtGround, 50, 16, 8, 3, 130, 2), A("항목", "", "passive:engineering", AtSelf, 0, 0, 0, 0, 1.15, 0), A("항목", "", "nobubut", AtSelf, 0, 8, 0, 0, 0, 0))
	qfAHSet(f, "tavern_nobubut", A("항목", "", "factory", AtGround, 50, 30, 6, 0, 0, 35), A("항목", "", "rockets", AtGround, 50, 16, 8, 3, 130, 2), A("항목", "", "passive:engineering", AtSelf, 0, 0, 0, 0, 1.15, 0), A("항목", "", "nobubut", AtSelf, 0, 8, 0, 0, 0, 0))
	qfAHSet(f, "tavern_rosenut", A("항목", "", "kizoduf", AtEnemy, 40, 14, 7, 0, 15, 8), A("항목", "", "summon:tavern_lava", AtGround, 50, 25, 6, 0, 1, 50), A("항목", "", "passive:incinerate", AtSelf, 0, 0, 0, 2, 12, 5), A("항목", "", "volcano", AtGround, 90, 90, 9, 4, 300, 10))
	qfAHSet(f, "tavern_alchemist", A("항목", "", "heal", AtGround, 40, 13, 7, 3, 130, 0), A("항목", "", "buff:rage", AtSelf, 35, 20, 0, 0, 0, 15), A("항목", "", "acid", AtEnemy, 35, 14, 7, 2.5, 12, 10), A("항목", "", "transmute", AtEnemy, 90, 80, 7, 0, 80, 0))

	var lostborn = []SFAbility{A("항목", "", "holy", AtGround, 35, 8, 7, 1, 160, 0), A("항목", "", "invulnerable", AtSelf, 40, 40, 0, 0, 0, 8), A("항목", "", "passive:armor_aura", AtSelf, 0, 0, 0, 7, .85, 0), A("항목", "", "resurrect", AtGround, 100, 100, 8, 5, 4, 0)}
	for i := range lostborn {
		lostborn[i].Add = true
		lostborn[i].Orig = strings.TrimSuffix(lostborn[i].Orig, "") + ""
	}
	qfAHSet(f, "tavern_lozikez", lostborn...)
	qfAHSet(f, "tavern_bear", A("항목", "", "passive:bash", AtSelf, 0, 0, 0, 0, 15, 1), A("항목", "", "blink", AtGround, 0, 12, 7, 0, 0, 0))
	qfAHSet(f, "tavern_spinehog", A("항목", "", "buff:berserk", AtSelf, 0, 20, 0, 0, 0, 10))
	qfAHSet(f, "tavern_hawk", A("항목", "", "passive:detection", AtSelf, 0, 0, 0, 0, 10, 0), A("항목", "", "passive:invisible", AtSelf, 0, 0, 0, 0, 0, 0))
	qfAHSet(f, "tavern_factory", A("항목", "", "passive:factory", AtSelf, 0, 0, 0, 0, 0, 6))
	qfAHSet(f, "tavern_sokevas", A("항목", "", "passive:kogope", AtSelf, 0, 0, 0, 2, 60, 0))
	qfAHSet(f, "tavern_lava", A("항목", "", "passive:burosof", AtSelf, 0, 0, 0, 0, 12, 0))
	qfAHSet(f, "tavern_tornado", A("항목", "", "passive:tornado", AtSelf, 0, 0, 0, 3, 20, 0))
	qfAHSet(f, "tavern_storm", A("항목", "", "dispel", AtGround, 20, 10, 7, 3, 100, 0), A("항목", "", "hex", AtEnemy, 25, 15, 7, 0, 0, 6))
	qfAHSet(f, "tavern_earth", A("항목", "", "taunt", AtSelf, 0, 12, 0, 5, 0, 5), A("항목", "", "passive:bash", AtSelf, 0, 0, 0, 0, 20, 1.2))
	qfAHSet(f, "tavern_fire", A("항목", "", "passive:immolation", AtSelf, 0, 0, 0, 2, 12, 0))
	qfAHSet(f, "tavern_bidinet", A("항목", "", "stomp", AtSelf, 35, 18, 0, 3, 70, 2), A("항목", "", "dispel", AtGround, 30, 15, 7, 3, 100, 0))
}
