package main

import (
	"regexp"
	"strings"
	"testing"
)

// helpHangulOK: 다른 언어 도움말에 일부러 한국어로 남기는 고유명사. 지금은 없다.
// (있으면 여기에 정확한 글자로 적는다. 적힌 것만 지우고 검사한다.)
var helpHangulOK = []string{}

// 도움말(제목·본문·치트 목록)과 F7 치트 목록을 고른 언어로 바꾼 글에 한글이 남지 않는지,
// 처리기가 받는 치트가 모두 설명과 함께 실렸는지 본다.
// placeholderRe: 번역 뒤에 남은 서식 자리(%s, {0} 같은 것)
var placeholderRe = regexp.MustCompile(`%[-+#0-9.]*[sdvfgq]|\{[0-9]+\}`)

func TestHelpTextNoHangul(t *testing.T) {
	old := curLang
	defer setLang(old)
	for _, lang := range langs[1:] {
		setLang(lang.Code)
		lines := append([]string{"도움말 · 치트키", "마우스 휠로 스크롤", "뒤로", "치트키 (Enter로 채팅창을 열고 입력)", "닫기"}, helpText()...)
		for _, c := range sfCheatHelp {
			lines = append(lines, sfCheatCode(c.Code), c.Desc)
		}
		for _, l := range lines {
			s := tr(l)
			for _, ok := range helpHangulOK {
				s = strings.ReplaceAll(s, ok, "")
			}
			if hasHangul(s) {
				t.Errorf("%s: help text still has Korean: %q -> %q", lang.Code, l, s)
			}
			if leftover := placeholderRe.FindString(s); leftover != "" {
				t.Errorf("%s: help text has an unfilled placeholder %q: %q -> %q", lang.Code, leftover, l, s)
			}
		}
	}
	setLang("ko")
	var all []string
	for _, c := range sfCheatHelp {
		if strings.TrimSpace(c.Desc) == "" {
			t.Errorf("cheat %q has no description", c.Code)
		}
		all = append(all, strings.Split(c.Code, " / ")...)
	}
	listed := " " + strings.Join(all, " | ") + " "
	for _, code := range []string{"grant food", "grant wood", "grant gold", "grant stone", "grant all", "reveal map", "lift fog", "instant work",
		"invincible", "무적", "age up", "시대 발전", "win now", "resign", "self destruct", "clear enemies", "remove player N",
		"supply food", "supply fiber", "supply aether", "supply ore", "instant ops", "scan sector", "clear fog", "claim victory",
		"order surrender", "dismiss rival N", "boost firepower", "focus forward batteries", "fast interceptors", "extend command",
		"train duelists", "free energy"} {
		if !strings.Contains(listed, code) {
			t.Errorf("cheat %q missing from help", code)
		}
	}
	for code := range sfCheatSpawns {
		if !strings.Contains(strings.ToLower(listed), code) {
			t.Errorf("summon cheat %q missing from help", code)
		}
	}
	// 목록의 코드는 모두 처리기가 받아야 한다(판을 끝내는 코드는 새 판에서)
	g := tacGame(tmap(0), 120, 1, 2, tcv(0, 0), tcv(0, 1))
	for _, code := range all {
		code = strings.Replace(code, " N", " 2", 1)
		gg := g
		switch code {
		case "resign", "self destruct", "claim victory", "win now", "order surrender", "clear enemies", "remove player 2", "dismiss rival 2":
			gg = tacGame(tmap(0), 120, 1, 2, tcv(0, 0), tcv(0, 1))
		}
		if _, ok := gg.Cheat(0, code); !ok {
			t.Errorf("help lists %q but the cheat handler rejects it", code)
		}
	}
}
