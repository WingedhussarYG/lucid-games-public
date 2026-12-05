package main

import (
	"regexp"
	"strings"
	"testing"
)

// helpHangulOK: 다른 언어 도움말에 일부러 한국어로 남기는 고유명사. 지금은 없다.
// (있으면 여기에 정확한 글자로 적는다. 적힌 것만 지우고 검사한다.)
var helpHangulOK = []string{}

// 도움말(제목·본문·치트 목록·버튼)을 고른 언어로 바꾼 글에 한글이 남지 않는지, 치트마다 설명이 붙는지 본다.
// placeholderRe: 번역 뒤에 남은 서식 자리(%s, {0} 같은 것)
var placeholderRe = regexp.MustCompile(`%[-+#0-9.]*[sdvfgq]|\{[0-9]+\}`)

func TestHelpTextNoHangul(t *testing.T) {
	old := curLang
	defer setLang(old)
	for _, lang := range langs[1:] {
		setLang(lang.Code)
		lines := append([]string{"도움말 · 치트키", "마우스 휠로 스크롤", "뒤로"}, helpText()...)
		for _, l := range lines {
			s := T(l)
			for _, ok := range helpHangulOK {
				s = strings.ReplaceAll(s, ok, "")
			}
			if hasHangul(s) {
				t.Errorf("%s: help line still has Korean: %q -> %q", lang.Code, l, s)
			}
			if leftover := placeholderRe.FindString(s); leftover != "" {
				t.Errorf("%s: help line has an unfilled placeholder %q: %q -> %q", lang.Code, leftover, l, s)
			}
		}
	}
	setLang("ko")
	got := strings.Join(cheatHelpLines(), "\n")
	for _, code := range []string{"stock food", "stock wood", "stock gold", "stock stone", "stock all", "survey land", "clear mist", "swift work",
		"invincible", "age up", "claim victory", "resign", "stand down", "end opposition", "remove player"} {
		if !strings.Contains(got, code) {
			t.Errorf("cheat %q missing from help", code)
		}
	}
	for code := range reserveCodes {
		if !strings.Contains(got, code+" — ") {
			t.Errorf("unit cheat %q missing from help", code)
		}
	}
	for _, l := range cheatHelpLines()[1:] {
		if i := strings.Index(l, " — "); i < 0 || len(strings.TrimSpace(l[i+len(" — "):])) == 0 {
			t.Errorf("cheat help line without a description: %q", l)
		}
	}
	// 처리기가 받는 코드인지(도움말에 없는 코드를 적지 않았는지)
	g := tacGame(tmap(0), 120, 1, 2, tcv(0), tcv(1))
	for _, c := range cheatHelp {
		code := strings.Split(c.Code, " / ")[0]
		if code == "remove player N" {
			code = "remove player 2"
		}
		gg := g
		if code == "resign" || code == "stand down" || code == "claim victory" || code == "end opposition" || code == "remove player 2" {
			gg = tacGame(tmap(0), 120, 1, 2, tcv(0), tcv(1)) // 판을 끝내는 코드는 새 판에서
		}
		if _, ok := gg.Cheat(0, code); !ok {
			t.Errorf("help lists %q but the cheat handler rejects it", code)
		}
	}
}
