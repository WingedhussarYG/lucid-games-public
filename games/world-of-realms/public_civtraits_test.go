package main

import (
	"strings"
	"testing"
)

// 모든 문명이 고유 특성 표를 쓰고, 문구가 7개 언어로 준비되어 있으며, 효과가 실제로 적용되는지 확인한다.
func TestPublicCivTraits(t *testing.T) {
	seen := map[string]string{}
	for _, c := range GD.Civs {
		tr, ok := civTraits[c.Key]
		if !ok {
			t.Fatalf("%s: 특성 표 없음", c.Key)
		}
		if c.Type != tr.Type || len(c.Bonuses) != len(tr.Personal) || c.Team != tr.Team.Text {
			t.Fatalf("%s: 화면 문구와 특성 표가 다름", c.Key)
		}
		sig := strings.Join(c.Bonuses, "|") + "#" + c.Team
		if other, dup := seen[sig]; dup {
			t.Fatalf("%s와 %s의 보너스가 같음", c.Key, other)
		}
		seen[sig] = c.Key
		texts := append([]string{c.Type, c.Team}, c.Bonuses...)
		for _, lang := range []string{"en", "es", "fr", "de", "ja", "zh"} {
			setLang(lang)
			for _, s := range texts {
				if hasHangul(T(s)) {
					setLang("ko")
					t.Fatalf("%s: %q의 %s 번역 없음", c.Key, s, lang)
				}
			}
		}
		setLang("ko")
		p := newTeamPlayer58()
		bonusProfile58(c).PersonalAdd(p)
		bonusProfile58(c).ApplyTeam(p)
	}
	if len(seen) != len(GD.Civs) {
		t.Fatal("문명 수가 맞지 않음")
	}
}

// 문구와 효과가 일치하는지 대표 문명으로 확인한다.
func TestPublicCivTraitEffects(t *testing.T) {
	p := newTeamPlayer58()
	bonusProfile58(GD.CivByKey["angkor_realm"]).PersonalAdd(p)
	if p.Eco.FarmFood != 60 || !nearTrait(p.Eco.BuildSpeed, .08) {
		t.Fatalf("앙코르 개인 보너스 %+v", p.Eco)
	}
	q := newTeamPlayer58()
	bonusProfile58(GD.CivByKey["ulus"]).ApplyTeam(q)
	ha := GD.CivByKey["ulus"].UU[0].ID
	if u := GD.Units[ha]; u == nil || !nearTrait(q.Stats(u).Spd, u.Spd*1.04) {
		t.Fatal("울루스 팀 보너스(기마 궁병 이동 속도 +4%) 미적용")
	}
}

// 삭제한 문명 규칙(건물 선행 조건 면제, 두 번째 시대 추가 중심 회당)이 돌아오지 않았는지 확인한다.
func TestPublicCivRulesRemoved(t *testing.T) {
	civGame := func(key string) *Game {
		s := Settings{Mode: "random", MapType: "aruen_plain", MapSize: 80, Seed: 71}
		s.Players = []PlayerSetup{{CivKey: key, Human: true}, {CivKey: "francia", Color: 1}}
		return NewGame(s)
	}
	g := civGame("angkor_realm")
	if ok, _ := g.AgeReady(g.P[0]); ok {
		t.Fatal("앙코르가 건물 없이 시대를 올릴 수 있음")
	}
	k := civGame("kipchaks")
	kp := k.P[0]
	kp.Age = 1
	kp.Res = [4]float64{9999, 9999, 9999, 9999}
	if ok, _ := k.CanBuildKind(kp, BTownCenter); ok {
		t.Fatal("킵차크가 두 번째 시대에 중심 회당을 더 지을 수 있음")
	}
}

func nearTrait(a, b float64) bool { d := a - b; return d < 1e-9 && d > -1e-9 }
