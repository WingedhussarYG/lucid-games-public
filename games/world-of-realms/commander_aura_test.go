package main

import (
	"math"
	"strings"
	"testing"
)

// TestCommanderNames: 모든 문명의 지휘관은 역사 인물 이름이고(그냥 '지휘관'이 아님), 7개 언어 모두 번역이 있다.
func TestCommanderNames(t *testing.T) {
	old := curLang
	defer setLang(old)
	seen := map[string]string{}
	for _, c := range GD.Civs {
		land, _ := commanderIDs(c)
		u := GD.Units[land]
		if u == nil || u.Name == "" || strings.Contains(u.Name, "지휘관") {
			t.Fatalf("%s: commander %d has no historical name: %+v", c.Key, land, u)
		}
		if other, ok := seen[u.Name]; ok && other != c.Key {
			t.Errorf("%s and %s share the commander name %q", c.Key, other, u.Name)
		}
		seen[u.Name] = c.Key
	}
	for _, lang := range langs[1:] {
		setLang(lang.Code)
		lines := append([]string{commandLossText, commandHelpLine}, auraNames[:]...)
		lines = append(lines, auraLand[:]...)
		lines = append(lines, auraSea[:]...)
		for _, c := range GD.Civs {
			land, sea := commanderIDs(c)
			lines = append(lines, GD.Units[land].Name, TCiv(c.Name))
			if sea != 0 {
				lines = append(lines, GD.Units[sea].Name)
			}
			if d, ok := commanderLegend[c.Key]; ok {
				lines = append(lines, d)
			}
		}
		for _, f := range []string{Tf("지휘 효과 — %s", auraNames[0]), Tf("지휘 효과 — %s (반경 안)", auraNames[1]), Tf("지휘 효과 — %s (맵 전체)", auraNames[2]), Tf("지휘관 전사 — 공격력 -10%% (%d초)", 12)} {
			if hasHangul(f) || strings.Contains(f, "%!") {
				t.Errorf("%s: %q", lang.Code, f)
			}
		}
		for _, l := range lines {
			if s := T(l); hasHangul(s) {
				t.Errorf("%s: untranslated %q -> %q", lang.Code, l, s)
			}
		}
	}
}

// TestCommanderAura: 다섯 가지 지휘 효과(반경 안·맵 전체), 지휘관 전사 벌칙, 컴퓨터의 지휘관 생산.
func TestCommanderAura(t *testing.T) {
	near := func(got, want float64, what string) {
		t.Helper()
		if math.Abs(got-want) > 1e-6 {
			t.Fatalf("%s: got %v want %v", what, got, want)
		}
	}
	for k := auraKind(0); k < numAuraKinds; k++ {
		var civ *CivData
		for _, c := range GD.Civs {
			if commanderAuraKind(c) == k && c.Ancient != AncientOnly {
				civ = c
				break
			}
		}
		if civ == nil {
			t.Fatal("no civilisation with aura", k)
		}
		g := accessGame55(civ.Key)
		p := g.P[0]
		land, _ := commanderIDs(p.Civ)
		sol := g.SpawnUnit(0, 74, 30, 30)
		cmd := g.SpawnUnit(0, land, 33, 30)
		if sol == nil || cmd == nil {
			t.Fatal(civ.Key, "spawn")
		}
		g.updateCommandAura()
		if kind, in, ok := g.commandAuraOn(sol); !ok || !in || kind != k {
			t.Fatal(civ.Key, "aura not on", kind, in, ok)
		}
		if _, _, ok := g.commandAuraOn(cmd); ok {
			t.Fatal(civ.Key, "commander buffs itself")
		}
		check := func(v float64) {
			t.Helper()
			switch k {
			case auraAttack:
				near(g.attack57(sol, sol.St).Atk, sol.St.Atk*(1+v), "attack")
			case auraGuard:
				_, _, f := g.damage57(cmd.ID, copyStats57(sol.St), sol.St, sol)
				near(f, 1-v, "guard")
			case auraMarch:
				near(g.speed57(sol), 1+v, "march")
			case auraDrums:
				near(g.attackRate57(sol), 1+v, "drums")
			case auraSupply:
				sol.HP = 10
				g.tick57(sol, 1)
				near(sol.HP, math.Min(sol.St.HP, 10+sol.St.HP*v), "supply")
			}
		}
		if k == auraSupply {
			check(commandRegenNear)
		} else {
			check(commandAuraNear)
		}
		cmd.X = 30 + commandAuraRadius + 5
		g.updateCommandAura()
		if k == auraSupply {
			check(commandRegenFar)
		} else {
			check(commandAuraFar)
		}
		if g.commandInfoLine(sol) == "" || g.commandInfoLine(cmd) == "" || len(g.commanderTipLines(p.Civ, land)) != 3 {
			t.Fatal(civ.Key, "info lines")
		}
		// 지휘관 전사: 효과가 사라지고 20초 동안 공격력 -10%
		g.kill(cmd, -1)
		g.updateCommandAura()
		if _, _, ok := g.commandAuraOn(sol); ok || !g.commandLossOn(sol) {
			t.Fatal(civ.Key, "aura after death")
		}
		near(g.attack57(sol, sol.St).Atk, sol.St.Atk*(1-commandLossPenalty), "loss penalty")
		g.Time += commandLossTime + 1
		near(g.attack57(sol, sol.St).Atk, sol.St.Atk, "penalty ends")
		// 캠페인·전술 전투에서는 없다
		cmd2 := g.SpawnUnit(0, land, 31, 30)
		g.Tac = &TacState{}
		g.updateCommandAura()
		if _, _, ok := g.commandAuraOn(sol); ok || g.commanderTipLines(p.Civ, land) != nil {
			t.Fatal(civ.Key, "aura in a tactical battle")
		}
		g.Tac = nil
		g.updateCommandAura()
		if _, _, ok := g.commandAuraOn(sol); !ok {
			t.Fatal(civ.Key, "aura back in a standard game")
		}
		// 컴퓨터는 요새(성)에서 지휘관을 부르고, 살아 있으면 다시 부르지 않는다
		p.Age = 3
		p.Res = [4]float64{5000, 5000, 5000, 5000}
		b := accessBuilding55(p, BCastle)
		b.HP = 100
		g.Ents = append(g.Ents, b)
		ai := &AI{}
		if uid := ai.aiCommander(g, p, b, LinesFor(p.Civ)); uid != 0 {
			t.Fatal(civ.Key, "AI recalls a living commander", uid)
		}
		g.kill(cmd2, -1)
		cmd2.HP = 0
		g.Ents = []*Ent{b}
		if uid := ai.aiCommander(g, p, b, LinesFor(p.Civ)); uid != land {
			t.Fatal(civ.Key, "AI commander", uid, land)
		}
	}
}
