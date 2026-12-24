package main

import (
	"strconv"
	"strings"
)

// 우주 진영의 일곱 계열: 계열마다 세 목소리(병사 0, 조종사 1, 지휘관 2)를 둔다. 음악은 모든 진영이 함께 쓴다.
const (
	pplPowers  = "powers"  // 인류 열강
	pplHoly    = "holy"    // 신성 종족
	pplSwarm   = "swarm"   // 군체와 변종
	pplDead    = "dead"    // 킹덤과 언데드
	pplMachine = "machine" // 기계와 기업
	pplTribe   = "tribe"   // 부족과 용
	pplCrown   = "crown"   // 왕국과 제국군
)

var sfPeople = map[string]string{}

func init() {
	for g, keys := range map[string]string{
		pplPowers:  "republic empire krasia guard capasia crownsquad velokia marchleague reconcorps remnant resistance rebels eva leonard ironcohort cw_allies cw_panasia cw_soviets",
		pplHoly:    "hetebozan eltha irkein gavin exilefleet synod pactguard fallenhet fva_nightwood fhb_silien fwc_aurelian",
		pplSwarm:   "kabilareap kabilavanguard kabilafleet blightform",
		pplDead:    "hellhost kdaux fwc_iron fwc_north fva_warlords fva_infernal fhb_sect fhb_cults fhb_deep cw_vampires",
		pplMachine: "obsidianguild spacecorp automata sn_league sn_rebels bronzex",
		pplTribe:   "barbarians yamin kakaruku amberhivers sn_council fva_tribes fwc_cavern fhb_horned fhb_wasteland fhb_giants fwc_talons",
		pplCrown:   "fhb_romulia fwc_transylvania fwc_atlantica iloin ibrebel columbia fhb_orius fva_valentine fhb_halfmen fwc_veinguard fhb_seonhwan",
	} {
		for _, k := range strings.Fields(keys) {
			sfPeople[k] = g
		}
	}
}

// sfGroup: 우주 진영이면 그 계열, 역사 문명이면 빈 문자열. 표에 없는 새 진영은 인류 열강으로 본다.
func sfGroup(civ string) string {
	for _, f := range sfDefs {
		if f.civ != nil && f.civ.Key == civ || f.Key == civ {
			if g := sfPeople[f.Key]; g != "" {
				return g
			}
			return pplPowers
		}
	}
	return ""
}

// voiceGroup: 역사 문명은 왕국과 제국군의 목소리를 쓴다.
func voiceGroup(civ string) string {
	if g := sfGroup(civ); g != "" {
		return g
	}
	return pplCrown
}

func peopleKey(civ, key string) string { return voiceGroup(civ) + "-" + key }

// orchLang: 녹음 묶음. 이 게임의 대사는 게임 언어로 한다.
func orchLang(string) string {
	switch curLang {
	case "ko", "en", "de", "fr", "es", "ja", "zh":
		return "sf-" + curLang
	}
	return "sf-en"
}

// recordedUnit: 병과에 따라 계열의 세 목소리로 말하고, 가끔 진영의 구호를 외친다.
func recordedUnit(e *Ent, civ string, line, pick, spk int, vol, pan, pitch float64) bool {
	who, cry := 0, ""
	if u := sfUnitByID[e.U.ID]; u != nil && u.f != nil {
		civ, cry = u.f.Key, "cry-"+u.f.Key+"|"
		switch u.Role {
		case RHero, RLeader:
			who = 2
		case RLightVeh, RTank, RWalker, RAssault, RSuper, RArtillery, RMobileAA, RFighter, RBomber, RGunship, RAirTrans,
			RCapital, RNavalLight, RNaval, RNavalHeavy, RNavalAA, RTransport, RFisher, RTrader, RHarvester:
			who = 1
		}
	} else if spk == 4 {
		who = 2 // 왕과 장수
	} else if spk < 3 {
		who = spk & 1
	}
	g := voiceGroup(civ) + "-"
	if line > lineAttack {
		return orchSay(orchLang(civ), g+"work|"+g+"0-m1", vol, pan, pitch)
	}
	key := g + strconv.Itoa(who) + "-" + lineKeys[line] + strconv.Itoa(1+pick%2)
	if line == lineAttack && pick%3 == 0 {
		key = cry + key
	}
	return orchSay(orchLang(civ), key, vol, pan, pitch)
}
