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
		return "아군을 치유합니다. 적 언데드를 겨냥하면 절반의 피해를 줍니다."
	case "invulnerable":
		return "자신을 일시적으로 완전히 무적 상태로 만듭니다."
	case "resurrect":
		return "범위 안 최근에 사망한 아군 생체 병력 최대 6기를 되살립니다. 이미 소모된 시체·영웅은 제외합니다."
	case "teleport":
		return "시전자와 주변 아군을 지정 지점으로 함께 순간이동시킵니다."
	case "siphon":
		return "적 에너지를 흡수해 시전자에게 옮깁니다."
	case "dispel":
		return "범위 내 아군의 해로운 효과와 적의 이로운 효과를 제거하고 소환물에 피해를 줍니다."
	case "steal":
		return "적의 공격·속도·방어 강화 중 하나를 제거하고 시전자에게 옮깁니다."
	case "polymorph", "hex":
		return "영웅 이외의 적 생체 병력을 일시적으로 무력화합니다."
	case "dadebal":
		return "근처 아군에게 방어를 나누며 받은 체력 피해 일부를 연결된 아군에게 분산합니다."
	case "ancestral":
		return "최근 사망한 아군 뿔거인 1기를 되살립니다."
	case "devour":
		return "비영웅 지상 생체 1기를 제압해 곁에 붙잡고 지속 피해를 줍니다. 포식자가 죽으면 풀려납니다."
	case "mirror":
		return "공격 피해가 없는 분신 2기를 만듭니다. 분신은 더 많은 피해를 받고 시간이 지나면 사라집니다."
	case "sarolik":
		return "일시적으로 은폐하고 빨라집니다. 다음 타격에 추가 피해를 줍니다."
	case "reincarnation":
		return "치명상을 입으면 같은 개체가 잠시 후 체력을 되찾아 부활합니다. 재사용 대기 중에는 발동하지 않습니다."
	case "split":
		return "폭풍·대지·불 정령으로 나뉩니다. 정령이 남아 있으면 지속 종료 시 영웅이 되돌아오며 전멸하면 영웅도 사망합니다."
	case "factory":
		return "한시적인 휴대용 공장을 세웁니다. 공장은 태엽 고블린을 주기적으로 생산합니다."
	case "doom":
		return "지속 피해를 걸고 대상이 죽으면 재앙 수호병을 소환합니다. 영웅과 건물에는 쓸 수 없습니다."
	case "transmute":
		return "비영웅 적 병력을 처치하고 금을 얻습니다."
	case "nobubut":
		return "같은 영웅의 태엽 기갑 형태로 전환합니다. 체력 비율·개체 제한·재사용 대기를 보존합니다."
	case "passive:resistance":
		return "마법 저항 특성: 받는 모든 피해가 30% 감소합니다."
	case "buff:ethereal":
		return "영체 형상 동안 받는 피해 70% 감소, 기본 공격 무력화. 별도 물리/마법 피해 계층 대신 피해 배율을 사용합니다."
	case "militia":
		return "농부가 30초 동안 민병대로 전환합니다. 시간이 지나면 같은 농부로 되돌아옵니다."
	case "chain", "rivozir":
		return "같은 대상을 중복하지 않고 가까운 대상 최대 4명에게 연쇄적으로 전해집니다. 단계마다 효과가 20% 감소합니다."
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
		qfAHSet(f, "zuvefi", A("항목", "Defend", "buff:defend", AtSelf, 0, 18, 0, 0, 0, 12))
		qfAHSet(f, "rifleman", A("항목", "", "passive:longrifle", AtSelf, 0, 0, 0, 0, 1, 0))
		qfAHSet(f, "knight", A("항목", "", "passive:animal", AtSelf, 0, 0, 0, 0, 60, 0))
		qfAHSet(f, "priest", A("항목", "Heal", "heal", AtAlly, 8, 3, 7, 0, 45, 0), A("항목", "", "dispel", AtGround, 35, 10, 7, 3, 100, 0), A("항목", "", "buff:dogevef", AtAlly, 25, 12, 7, 0, 0, 25))
		qfAHSet(f, "sorceress", A("항목", "Slow", "slow", AtEnemy, 20, 8, 7, 0, 0, 16), A("항목", "Invisibility", "invisibility", AtAlly, 35, 18, 7, 0, 0, 30), A("항목", "Polymorph", "polymorph", AtEnemy, 65, 28, 7, 0, 0, 8))
		qfAHSet(f, "dofazuz", A("항목", "", "steal", AtEnemy, 25, 8, 7, 0, 0, 15), A("항목", "", "control_summon", AtEnemy, 55, 30, 7, 0, 0, 25), A("항목", "Feedback", "passive:feedback", AtSelf, 0, 0, 0, 0, 16, 0), A("항목", "", "passive:resistance", AtSelf, 0, 0, 0, 0, .7, 0))
		qfAHSet(f, "flying_machine", A("항목", "", "passive:detection", AtSelf, 0, 0, 0, 0, 9, 0), A("항목", "", "blast", AtGround, 0, 9, 5, 2, 65, 0), A("항목", "", "passive:sifavir", AtSelf, 0, 0, 0, 0, 15, 0))
		qfAHSet(f, "mortar", A("항목", "Flare", "reveal", AtGround, 0, 30, 20, 7, 0, 15), A("항목", "", "passive:splash", AtSelf, 0, 0, 0, 0, 15, 0))
		qfAHSet(f, "siege_ram", A("항목", "Barrage", "passive:sifavir", AtSelf, 0, 0, 0, 0, 25, 0))
		qfAHSet(f, "gryphon", A("항목", "", "passive:splash", AtSelf, 0, 0, 0, 0, 18, 0), A("항목", "", "passive:animal", AtSelf, 0, 0, 0, 0, 60, 0))
		qfAHSet(f, "molozus", A("항목", "", "shackle", AtEnemy, 45, 18, 7, 0, 120, 6), A("항목", "Cloud", "cloud", AtGround, 45, 25, 7, 3, 0, 12), A("항목", "", "passive:animal", AtSelf, 0, 0, 0, 0, 50, 0))
		qfAHSet(f, "paladin", A("항목", "", "holy", AtGround, 35, 8, 7, 1, 180, 0), A("항목", "", "invulnerable", AtSelf, 40, 40, 0, 0, 0, 9), A("항목", "", "passive:armor_aura", AtSelf, 0, 0, 0, 7, .82, 0), A("항목", "Resurrection", "resurrect", AtGround, 100, 100, 8, 6, 6, 0))
		qfAHSet(f, "lizolim", A("항목", "Blizzard", "storm", AtGround, 55, 15, 8, 3, 180, 6), A("항목", "", "summon:water_elemental", AtGround, 50, 25, 6, 0, 1, 45), A("항목", "", "passive:mana_aura", AtSelf, 0, 0, 0, 7, 1.3, 0), A("항목", "", "teleport", AtGround, 90, 70, 30, 5, 0, 0))
		qfAHSet(f, "mountain_king", A("항목", "", "riluzat", AtEnemy, 40, 10, 7, 0, 110, 3), A("항목", "", "stomp", AtSelf, 50, 16, 0, 3, 90, 3), A("항목", "Bash", "passive:bash", AtSelf, 0, 0, 0, 0, 25, 1.2), A("항목", "Avatar", "buff:avatar", AtSelf, 85, 90, 0, 0, 0, 25))
		qfAHSet(f, "blood_mage", A("항목", "", "storm", AtGround, 55, 15, 8, 3, 210, 6), A("항목", "Banish", "banish", AtEnemy, 30, 13, 7, 0, 0, 7), A("항목", "", "siphon", AtEnemy, 10, 12, 7, 0, 65, 0), A("항목", "Phoenix", "phoenix", AtGround, 100, 100, 6, 0, 1, 70))
		qfAHSet(f, "phoenix", A("항목", "", "passive:phoenix", AtSelf, 0, 0, 0, 3, 12, 0))
		qfAHSet(f, "phoenix_egg", A("항목", "", "passive:egg", AtSelf, 0, 0, 0, 0, 0, 8))
	} else {
		qfAHSet(f, "bapo", A("항목", "Pillage", "passive:pillage", AtSelf, 0, 0, 0, 0, 2, 0))
		qfAHSet(f, "grunt", A("항목", "", "passive:strength", AtSelf, 0, 0, 0, 0, 35, 0), A("항목", "Pillage", "passive:pillage", AtSelf, 0, 0, 0, 0, 2, 0))
		qfAHSet(f, "taririf", A("항목", "", "passive:regen", AtSelf, 0, 0, 0, 0, 1.2, 0))
		qfAHSet(f, "berserker", A("항목", "Berserk", "buff:berserk", AtSelf, 0, 25, 0, 0, 0, 10), A("항목", "", "passive:regen", AtSelf, 0, 0, 0, 0, 1.8, 0))
		qfAHSet(f, "demolisher", A("항목", "", "passive:oil", AtSelf, 0, 0, 0, 2, 14, 4))
		qfAHSet(f, "shaman", A("항목", "Purge", "purge", AtEnemy, 25, 8, 7, 0, 80, 5), A("항목", "", "vasivov", AtAlly, 35, 16, 7, 2, 16, 12), A("항목", "Bloodlust", "buff:bloodlust", AtAlly, 35, 12, 7, 0, 0, 25))
		qfAHSet(f, "witch_doctor", A("항목", "", "summon:sentry_ward", AtGround, 20, 12, 6, 0, 1, 75), A("항목", "", "summon:stasis_ward", AtGround, 35, 18, 6, 0, 1, 45), A("항목", "", "summon:healing_ward", AtGround, 45, 25, 6, 0, 1, 25))
		qfAHSet(f, "spirit_walker", A("항목", "", "dadebal", AtGround, 35, 18, 7, 4, .35, 25), A("항목", "Disenchant", "dispel", AtGround, 40, 13, 7, 3, 140, 0), A("항목", "", "ancestral", AtGround, 70, 35, 7, 4, 1, 0), A("항목", "", "buff:ethereal", AtSelf, 0, 15, 0, 0, 0, 10), A("항목", "", "passive:resistant_skin", AtSelf, 0, 0, 0, 0, 0, 0))
		qfAHSet(f, "raider", A("항목", "Ensnare", "ensnare", AtEnemy, 0, 14, 6, 0, 0, 7), A("항목", "Pillage", "passive:pillage", AtSelf, 0, 0, 0, 0, 2, 0))
		qfAHSet(f, "fova", A("항목", "Devour", "devour", AtEnemy, 0, 30, 2, 0, 35, 20), A("항목", "", "passive:attack_aura", AtSelf, 0, 0, 0, 7, 1.2, 0))
		qfAHSet(f, "wind_rider", A("항목", "", "passive:poison", AtSelf, 0, 0, 0, 0, 7, 5))
		qfAHSet(f, "luguvit", A("항목", "", "concoction", AtEnemy, 0, 1, 3, 3, 250, 0), A("항목", "", "passive:oil", AtSelf, 0, 0, 0, 2, 12, 5))
		qfAHSet(f, "miberi", A("항목", "Pulverize", "passive:splash", AtSelf, 0, 0, 0, 2, 25, 0))
		qfAHSet(f, "sesibar", A("항목", "", "sarolik", AtSelf, 35, 18, 0, 0, 70, 12), A("항목", "", "mirror", AtSelf, 50, 28, 0, 0, 2, 25), A("항목", "", "passive:critical", AtSelf, 0, 0, 0, 0, 1, 0), A("항목", "Zofemiv", "zofemiv", AtSelf, 90, 85, 0, 3, 300, 6))
		qfAHSet(f, "dosire", A("항목", "", "chain", AtEnemy, 45, 12, 7, 4, 100, 0), A("항목", "", "reveal", AtGround, 30, 25, 35, 9, 0, 20), A("항목", "", "wolves", AtGround, 50, 25, 6, 0, 2, 50), A("항목", "Earthquake", "earthquake", AtGround, 90, 85, 9, 5, 280, 10))
		qfAHSet(f, "zufafos", A("항목", "Nutadod", "nutadod", AtGround, 40, 12, 8, 2, 120, 0), A("항목", "", "stomp", AtSelf, 45, 16, 0, 3, 90, 3), A("항목", "", "passive:endurance_aura", AtSelf, 0, 0, 0, 7, 1.15, 0), A("항목", "Reincarnation", "passive:reincarnation", AtSelf, 0, 0, 0, 0, 0, 120))
		qfAHSet(f, "shadow_hunter", A("항목", "", "rivozir", AtAlly, 40, 12, 7, 4, 150, 0), A("항목", "Hex", "hex", AtEnemy, 35, 15, 7, 0, 0, 7), A("항목", "", "summon:serpent_ward", AtGround, 30, 12, 6, 0, 1, 40), A("항목", "", "voodoo", AtSelf, 100, 95, 0, 5, 0, 12))
		qfAHSet(f, "healing_ward", A("항목", "", "passive:heal_aura", AtSelf, 0, 0, 0, 5, 8, 0))
		qfAHSet(f, "stasis_ward", A("항목", "", "passive:trap", AtSelf, 0, 0, 0, 3, 0, 5), A("항목", "Invisibility", "passive:invisible", AtSelf, 0, 0, 0, 0, 0, 0))
		qfAHSet(f, "sentry_ward", A("항목", "", "passive:detection", AtSelf, 0, 0, 0, 0, 11, 0), A("항목", "Invisibility", "passive:invisible", AtSelf, 0, 0, 0, 0, 0, 0))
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
			a = A("항목", "Engineering", "blast", AtGround, 0, 18, 7, 2, 90, 0)
		case "lumema", "ligokab":
			a = A("항목", "", "heal", AtAlly, 20, 18, 7, 2, 100, 0)
		case "dabigi":
			a = A("항목", "Pefaruf", "buff:sprint", AtSelf, 0, 20, 0, 0, 0, 8)
		case "lolefis":
			a = A("항목", "", "heal", AtAlly, 25, 12, 7, 3, 65, 0)
		case "temezoz":
			a = A("항목", "", "storm", AtGround, 35, 16, 7, 2.5, 140, 4)
		case "bakolo":
			a = A("항목", "", "blink", AtGround, 0, 25, 9, 0, 0, 0)
		case "momeveg":
			a = A("항목", "Gopimuz", "buff:rage", AtSelf, 0, 25, 0, 0, 0, 12)
		case "dukosep":
			a = A("항목", "", "rivozir", AtAlly, 35, 16, 7, 4, 100, 0)
		case "cogsmith":
			a = A("항목", "", "repair", AtAlly, 0, 8, 6, 0, 90, 0)
		case "earthen":
			a = A("항목", "", "blast", AtGround, 30, 20, 7, 2.5, 110, 0)
		case "kibomo":
			a = A("항목", "Rootwarden", "roots", AtEnemy, 25, 14, 7, 0, 50, 5)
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
	qfAHSet(f, "tavern_furo", A("항목", "", "fork", AtEnemy, 45, 12, 7, 3, 100, 0), A("항목", "", "passive:frost", AtSelf, 0, 0, 0, 0, .65, 4), A("항목", "", "nodugal", AtSelf, 0, 1, 0, 0, 0, 0), A("항목", "Tornado", "summon:tavern_tornado", AtGround, 90, 90, 7, 0, 1, 25))
	qfAHSet(f, "tavern_tedufef", A("항목", "Silence", "silence", AtGround, 35, 14, 7, 3, 0, 7), A("항목", "", "passive:mebotot", AtSelf, 0, 0, 0, 0, 10, 8), A("항목", "", "levizas", AtEnemy, 40, 14, 7, 0, 140, 6), A("항목", "Charm", "charm", AtEnemy, 90, 80, 7, 0, 0, 0))
	qfAHSet(f, "tavern_vozovam", A("항목", "", "breath", AtGround, 45, 12, 7, 2.5, 120, 0), A("항목", "", "haze", AtGround, 35, 15, 7, 3, 0, 10), A("항목", "", "passive:brawler", AtSelf, 0, 0, 0, 0, .7, 0), A("항목", "", "split", AtSelf, 90, 100, 0, 0, 0, 30))
	qfAHSet(f, "tavern_gerigiv", A("항목", "", "summon:tavern_bear", AtGround, 50, 25, 6, 0, 1, 50), A("항목", "", "summon:tavern_spinehog", AtGround, 40, 20, 6, 0, 1, 45), A("항목", "", "summon:tavern_hawk", AtGround, 40, 20, 6, 0, 1, 45), A("항목", "Stampede", "stampede", AtGround, 90, 90, 9, 4, 300, 8))
	qfAHSet(f, "tavern_genero", A("항목", "", "storm", AtGround, 50, 15, 8, 3, 180, 6), A("항목", "", "howl", AtSelf, 35, 16, 0, 4, .65, 12), A("항목", "", "passive:cleave", AtSelf, 0, 0, 0, 2, 30, 0), A("항목", "Doom", "doom", AtEnemy, 90, 90, 7, 0, 18, 25))
	qfAHSet(f, "tavern_bodeza", A("항목", "", "factory", AtGround, 50, 30, 6, 0, 0, 35), A("항목", "", "rockets", AtGround, 50, 16, 8, 3, 130, 2), A("항목", "", "passive:engineering", AtSelf, 0, 0, 0, 0, 1.15, 0), A("항목", "", "nobubut", AtSelf, 0, 8, 0, 0, 0, 0))
	qfAHSet(f, "tavern_nobubut", A("항목", "", "factory", AtGround, 50, 30, 6, 0, 0, 35), A("항목", "", "rockets", AtGround, 50, 16, 8, 3, 130, 2), A("항목", "", "passive:engineering", AtSelf, 0, 0, 0, 0, 1.15, 0), A("항목", "", "nobubut", AtSelf, 0, 8, 0, 0, 0, 0))
	qfAHSet(f, "tavern_rosenut", A("항목", "", "kizoduf", AtEnemy, 40, 14, 7, 0, 15, 8), A("항목", "", "summon:tavern_lava", AtGround, 50, 25, 6, 0, 1, 50), A("항목", "Incinerate", "passive:incinerate", AtSelf, 0, 0, 0, 2, 12, 5), A("항목", "Volcano", "volcano", AtGround, 90, 90, 9, 4, 300, 10))
	qfAHSet(f, "tavern_alchemist", A("항목", "", "heal", AtGround, 40, 13, 7, 3, 130, 0), A("항목", "", "buff:rage", AtSelf, 35, 20, 0, 0, 0, 15), A("항목", "", "acid", AtEnemy, 35, 14, 7, 2.5, 12, 10), A("항목", "Transmute", "transmute", AtEnemy, 90, 80, 7, 0, 80, 0))

	var forsaken = []SFAbility{A("항목", "", "holy", AtGround, 35, 8, 7, 1, 160, 0), A("항목", "", "invulnerable", AtSelf, 40, 40, 0, 0, 0, 8), A("항목", "", "passive:armor_aura", AtSelf, 0, 0, 0, 7, .85, 0), A("항목", "", "resurrect", AtGround, 100, 100, 8, 5, 4, 0)}
	for i := range forsaken {
		forsaken[i].Add = true
		forsaken[i].Orig = strings.TrimSuffix(forsaken[i].Orig, "") + ""
	}
	qfAHSet(f, "tavern_lozikez", forsaken...)
	qfAHSet(f, "tavern_bear", A("항목", "Bash", "passive:bash", AtSelf, 0, 0, 0, 0, 15, 1), A("항목", "Blink", "blink", AtGround, 0, 12, 7, 0, 0, 0))
	qfAHSet(f, "tavern_spinehog", A("항목", "Frenzy", "buff:berserk", AtSelf, 0, 20, 0, 0, 0, 10))
	qfAHSet(f, "tavern_hawk", A("항목", "", "passive:detection", AtSelf, 0, 0, 0, 0, 10, 0), A("항목", "Invisibility", "passive:invisible", AtSelf, 0, 0, 0, 0, 0, 0))
	qfAHSet(f, "tavern_factory", A("항목", "", "passive:factory", AtSelf, 0, 0, 0, 0, 0, 6))
	qfAHSet(f, "tavern_sokevas", A("항목", "Kogope", "passive:kogope", AtSelf, 0, 0, 0, 2, 60, 0))
	qfAHSet(f, "tavern_lava", A("항목", "", "passive:burosof", AtSelf, 0, 0, 0, 0, 12, 0))
	qfAHSet(f, "tavern_tornado", A("항목", "Tornado", "passive:tornado", AtSelf, 0, 0, 0, 3, 20, 0))
	qfAHSet(f, "tavern_storm", A("항목", "", "dispel", AtGround, 20, 10, 7, 3, 100, 0), A("항목", "Nigoro", "hex", AtEnemy, 25, 15, 7, 0, 0, 6))
	qfAHSet(f, "tavern_earth", A("항목", "Taunt", "taunt", AtSelf, 0, 12, 0, 5, 0, 5), A("항목", "Bash", "passive:bash", AtSelf, 0, 0, 0, 0, 20, 1.2))
	qfAHSet(f, "tavern_fire", A("항목", "", "passive:immolation", AtSelf, 0, 0, 0, 2, 12, 0))
	qfAHSet(f, "tavern_bidinet", A("항목", "", "stomp", AtSelf, 35, 18, 0, 3, 70, 2), A("항목", "", "dispel", AtGround, 30, 15, 7, 3, 100, 0))
}
