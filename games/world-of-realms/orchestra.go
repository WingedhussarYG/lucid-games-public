package main

import (
	"strconv"
)

// 관현악 음악과 녹음 대사: 웹 화면의 soundtrack.mjs가 받아서 재생한다(orchestra_js.go).
// 받지 못하거나 웹이 아니면 거짓이 돌아오고, 그때는 이 엔진이 즉석에서 합성한 음악과 말을 쓴다.

// 대사 종류(3 이후는 주민의 일)
const (
	lineSelect = iota
	lineMove
	lineAttack
	lineWood
	lineFarm
	lineBuild
)

var lineKeys = []string{"s", "m", "a", "wood", "farm", "build"}

// workLine: 주민이 받은 명령에 맞는 대답
func workLine(g *Game, e *Ent) int {
	if !e.IsVillager() {
		return lineMove
	}
	switch e.Ord {
	case OBuild:
		return lineBuild
	case OGather:
		t := g.E(e.Tgt)
		if t == nil {
			return lineMove
		}
		if t.T == EBuilding && isFieldK(t.BK) {
			return lineFarm
		}
		if t.T != EBuilding && t.NK == NTree {
			return lineWood
		}
	}
	return lineMove
}

// orchLang: 문명이 쓰는 말
func orchLang(civ string) string {
	if l := civLang[civ]; l != "" {
		return l
	}
	return "en"
}

// recordedVoice: 녹음된 대사를 튼다. 거짓이면 합성 목소리로.
func recordedVoice(civ string, line, pick, spk int, vol, pan, pitch float64) bool {
	key := lineKeys[line]
	if line <= lineAttack {
		key = strconv.Itoa(spk) + "-" + key + strconv.Itoa(1+pick%2)
	}
	return orchSay(orchLang(civ), key, vol, pan, pitch)
}
