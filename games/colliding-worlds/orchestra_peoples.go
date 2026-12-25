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

// ---- accents
// 진영마다 억양과 목소리 결이 다르다. 표에 없는 진영은 동방계 목소리(기본 녹음)로 말한다.
// 앞 두 글자는 억양, 셋째 글자는 결: b 거침, e 사악함, f 긁음, m 기계음.
var sfAccent = map[string]string{}

func init() {
	for v, keys := range map[string]string{
		"GB":  "amberhivers crownsquad eltha empire eva exilefleet fallenhet fhb_romulia fva_valentine fwc_aurelian fwc_transylvania gavin hetebozan irkein marchleague obsidianguild pactguard rebels reconcorps remnant republic synod", // 영국식·카스티야식·프랑스식
		"GBb": "barbarians fhb_giants kakaruku",                                                                                                                                                                                           // 굵고 허스키한 야만족 (GB)
		"GBe": "fhb_cults fhb_deep fhb_sect fva_infernal fva_warlords fwc_iron fwc_north hellhost kdaux",                                                                                                                                  // 사악한 킹덤과 지옥 군단 (GB)
		"GBf": "fhb_horned fhb_wasteland fva_tribes fwc_cavern",                                                                                                                                                                           // 목을 긁는 변종 (GB)
		"GBm": "automata sn_league sn_rebels",                                                                                                                                                                                             // 기계음 (GB)
		"RU":  "cw_soviets",                                                                                                                                                                                                               // 모든 언어판에서 러시아 억양
		"SC":  "fhb_halfmen fwc_veinguard sn_council",                                                                                                                                                                                     // 영어판만 스코틀랜드 억양
		"US":  "bronzex capasia columbia cw_allies fhb_orius fhb_silien fva_nightwood fwc_atlantica fwc_talons guard ironcohort krasia leonard resistance spacecorp velokia",                                                              // 미국식·중남미식·캐나다식
		"USb": "yamin",                                                                                                                                                                                                                    // 굵고 허스키한 야만족 (US)
	} {
		for _, k := range strings.Fields(keys) {
			sfAccent[k] = v
		}
	}
}

// sfRepublic: 왕관이 아니라 자유를 외치는 공화국들
var sfRepublic = map[string]bool{"columbia": true, "iloin": true, "fhb_romulia": true}

// voiceGroup: 역사 문명은 왕국과 제국군의 목소리를 쓴다.
func voiceGroup(civ string) string {
	g := sfGroup(civ)
	if g == "" {
		return pplCrown
	}
	if a := sfAccent[sfKeyOf(civ)]; a != "" {
		return g + "." + a
	}
	return g
}

// sfKeyOf: 문명 키를 진영 키로 바꾼다.
func sfKeyOf(civ string) string {
	for _, f := range sfDefs {
		if f.civ != nil && f.civ.Key == civ {
			return f.Key
		}
	}
	return civ
}

// peopleKey: 시대 발전·피습·승리를 알리는 말. 군체는 둥지가 함께 울부짖는다.
func peopleKey(civ, key string) string {
	g := voiceGroup(civ)
	if g == pplSwarm && key == "alarm" {
		return "beast-alarm"
	}
	return g + "-" + key
}

// orchLang: 녹음 묶음. 이 게임의 대사는 게임 언어로 한다.
func orchLang(string) string {
	switch curLang {
	case "ko", "en", "de", "fr", "es", "ja", "zh":
		return "sf-" + curLang
	}
	return "sf-en"
}

// recordedUnit: 병과에 따라 계열의 세 목소리로 말하고, 가끔 진영의 구호를 외친다. 군체는 왕만 말하고 나머지는 운다.
func recordedUnit(e *Ent, civ string, line, pick, spk int, vol, pan, pitch float64) bool {
	if u := sfUnitByID[e.U.ID]; u != nil && u.f == sfCheatFac {
		return summonVoice(u, line, vol, pan)
	}
	who, cry, size, king := 0, "", 0, e.King
	if u := sfUnitByID[e.U.ID]; u != nil && u.f != nil {
		civ, cry = u.f.Key, "cry-"+u.f.Key+"|"
		switch u.Role {
		case RHero, RLeader:
			who, size, king = 2, 2, king || u.Role == RLeader
		case RSuper, RAssault, RCapital, RNavalHeavy, RBomber:
			who, size = 1, 2
		case RLightVeh, RTank, RWalker, RArtillery, RMobileAA, RFighter, RGunship, RAirTrans,
			RNavalLight, RNaval, RNavalAA, RTransport, RFisher, RTrader, RHarvester:
			who, size = 1, 1
		}
	} else if spk == 4 {
		who = 2 // 왕과 장수
	} else if spk < 3 {
		who = spk & 1
	}
	g := voiceGroup(civ)
	order := lineMove // 주민의 일은 이동과 같은 소리로 운다
	if line <= lineAttack {
		order = line
	}
	if g == pplSwarm && !king {
		return orchSay(orchLang(civ), "beast-"+strconv.Itoa(size)+"-"+lineKeys[order]+"1", vol, pan, pitch*(.88+.08*float64(pick%4)))
	}
	if king && g == pplSwarm {
		who = 2
	}
	pre := g + "-"
	if line > lineAttack {
		return orchSay(orchLang(civ), pre+"work|"+pre+"0-m1", vol, pan, pitch)
	}
	key := pre + strconv.Itoa(who) + "-" + lineKeys[line] + strconv.Itoa(1+pick%2)
	if line == lineAttack {
		if sfRepublic[sfKeyOf(civ)] && pick%2 == 0 {
			key = pre + strconv.Itoa(who) + "-f1|" + key
		}
		if pick%3 == 0 {
			key = cry + key
		}
	}
	return orchSay(orchLang(civ), key, vol, pan, pitch)
}
