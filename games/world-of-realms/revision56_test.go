package main

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// 기존 그래프 검사의 새 목표 지원. 이것은 실제 플레이/밸런스 시험이 아니다.
func autoSolve56(g *Game, m *Mission, i int) bool {
	o := m.scn.Objs[i]
	a := o.Args
	switch o.Kind {
	case "capture56":
		if e := g.byLabel(arg(a, 0)); e != nil {
			g.kill(e, 0)
		}
	case "deliver56":
		p := m.target(g, arg(a, 0))
		for _, name := range a[2:] {
			if e := g.byLabel(name); e != nil {
				e.X, e.Y = p.X, p.Y
				e.In = 0
				g.Flags["disabled56:"+name] = false
			}
		}
	case "hold56":
		p := m.target(g, arg(a, 0))
		r := atof(a, 2, 10)
		for _, e := range g.Ents {
			if !e.Dead && e.Owner > 0 && !g.Allied(e.Owner, 0) && math.Hypot(e.X-p.X, e.Y-p.Y) <= r {
				g.kill(e, 0)
			}
		}
		uid := aLongSword
		if g.Map.T[g.Map.I(int(p.X), int(p.Y))].Water() {
			uid = aTrireme
		}
		g.spawnGroup(0, uid, atoi(a, 3, 3)+4, int(p.X), int(p.Y))
		m.objT[i] = g.Time - 100000
	case "tribute56":
		p := m.target(g, arg(a, 0))
		g.spawnGroup(0, aLongSword, 1, int(p.X), int(p.Y))
		for k := 0; k < 3; k++ {
			g.P[0].Res[k] += atof(a, k+1, 0)
		}
	case "choice56":
		for _, id := range a[1:] {
			j := m.objIndex(id)
			if j >= 0 && !m.Obj[j].Done {
				m.complete(g, j)
				m.fireObj(g, id)
			}
		}
	case "harvest56":
		g.P[0].Gathered[0] = atof(a, 0, 600)
	case "clear56":
		pid := m.facPID(arg(a, 0))
		for _, e := range g.Ents {
			if !e.Dead && e.Owner == pid && e.IsMilitary() {
				g.kill(e, 0)
			}
		}
	default:
		return false
	}
	return true
}
func mission56(t *testing.T, code string, diff int) (*Game, *Mission) {
	t.Helper()
	for ci, c := range campData {
		for mi, s := range c.Ms {
			if s.Code56 == code {
				m := buildMission(ci, mi)
				return NewGame(m.Settings(diff)), m
			}
		}
	}
	t.Fatal(code)
	return nil, nil
}
func TestAncientIdentity56(t *testing.T) {
	for _, d := range ancUnitDefs {
		if hasArmor(GD.Units[d.id], 23) {
			t.Fatalf("고대 유닛에 화약 분류 잔류: %s", d.name)
		}
	}
	want := map[string]int{"광개토대왕": 9, "고구려의 마지막 불꽃": 9, "로마, 제국으로의 길": 4, "제갈공명": 10}
	if len(campData) != 90 {
		t.Fatalf("campaign count %d", len(campData))
	}
	for ci, c := range campData {
		if n, ok := want[c.Name]; ok {
			if ci < 85 || len(c.Ms) != n || c.Cont != ancientCont {
				t.Fatal(c.Name, ci, len(c.Ms))
			}
			delete(want, c.Name)
		}
		if c.Name == "신라의 삼국 통일" {
			order := missionOrder56(c)
			years := []string{}
			for _, mi := range order {
				years = append(years, c.Ms[mi].Year)
			}
			if fmt.Sprint(years) != "[642 660 660 663 668 675 676]" {
				t.Fatal(years)
			}
			if nextMissionIndex56(c, 2) != 6 || nextMissionIndex56(c, 6) != 3 || missionKey(ci, 3) != "신라의 삼국 통일/3" {
				t.Fatal("legacy index changed")
			}
			if loadCampaign56(ci, 3, 55, false).scn != legacyPyongyang56 {
				t.Fatal("legacy script lost")
			}
		}
	}
	if len(want) != 0 {
		t.Fatal(want)
	}
	for _, name := range []string{"트라야누스", "알라리크", "아틸라", "유비", "조조", "손씨 가문"} {
		found := false
		for _, c := range campData {
			if c.Name == name {
				found = c.Cont == ancientCont
			}
		}
		if !found {
			t.Fatal(name)
		}
	}
}
func TestAncientOperations56(t *testing.T) {
	for _, code := range []string{"GW05", "GK12", "BG01", "ZG10"} {
		g, m := mission56(t, code, 1)
		if !g.S.Ancient || g.P[0].Civ.Ancient == AncientNone {
			t.Fatal("not ancient", code)
		}
		for _, h := range m.scn.Heroes {
			e := g.byLabel(h.Name)
			if e == nil || campaignHeroID(h.Name) != e.U.ID {
				t.Fatal("missing hero", h.Name)
			}
		}
		if code == "GW05" {
			pid := m.facPID("신라 구원 도시")
			n := g.count(pid, func(e *Ent) bool { return e.IsVillager() })
			res := g.P[0].Res
			m.fireObj(g, "city")
			if !g.Flags["joined:신라 구원 도시"] || g.P[0].Res[0]-res[0] != 600 {
				t.Fatal("city transfer/gift")
			}
			if g.count(0, func(e *Ent) bool { return e.ScenarioOrigin == pid && e.IsVillager() }) != n || n < 16 {
				t.Fatal("villagers missing")
			}
			m.fireObj(g, "city")
			if g.P[0].Res[0]-res[0] != 600 {
				t.Fatal("repeat gift")
			}
		}
		if code == "GK12" {
			m.fireObj(g, "supply")
			pid := m.facPID("이세적의 당군")
			n := g.count(pid, func(e *Ent) bool { return e.IsMilitary() && e.Ord == OAttackMove })
			if n < 10 {
				t.Fatal("inactive Tang army")
			}
			e := g.byLabel("연남건")
			g.kill(e, 0)
			if e.Dead || e.Owner != 0 || !g.Flags["captured56:연남건"] {
				t.Fatal("capture became execution")
			}
		}
		if code == "BG01" {
			pid := m.facPID("유인궤의 함대")
			before := g.count(pid, func(e *Ent) bool { return e.IsShip() })
			m.fireObj(g, "landing")
			after := g.count(pid, func(e *Ent) bool { return e.IsShip() })
			if after-before != 8 {
				t.Fatal("fleet reinforcement", before, after)
			}
			if g.count(pid, func(e *Ent) bool { return e.IsShip() && (e.Ord == OAttack || e.Ord == OAttackMove) }) == 0 {
				t.Fatal("inactive fleet")
			}
		}
		if code == "ZG10" {
			if g.byLabel("승상의 운구 수레") != nil {
				t.Fatal("coffin before death")
			}
			m.fireObj(g, "hold")
			if g.byLabel("제갈량") != nil || g.byLabel("승상의 운구 수레") == nil || !g.Flags["retired56:제갈량"] {
				t.Fatal("succession failed")
			}
			g.Time = 500
			scnTick(g, m)
			if g.Over {
				t.Fatal("scripted death failed mission", g.WinText)
			}
		}
	}
}
func TestAncientConvoy56(t *testing.T) {
	m := operationLoad(SaveGame{CI: 86, MI: 0, RulesRevision: 61, OperationRevision: 1})
	g := NewGame(m.Settings(1))
	e := g.byLabel("요서 군량 수레 1")
	g.kill(e, 1)
	if e.Dead || !g.Flags["disabled56:"+e.Label] {
		t.Fatal("lost convoy")
	}
	for _, v := range g.Ents {
		if !v.Dead && v.Owner == 0 && v.IsVillager() {
			v.X, v.Y = e.X+1, e.Y+1
			break
		}
	}
	m.tickAncient56(g)
	if g.Flags["disabled56:"+e.Label] || e.HP != e.St.HP {
		t.Fatal("recovery failed")
	}
}
func TestAncientHold56(t *testing.T) {
	g, m := mission56(t, "BG01", 1)
	i := m.objIndex("landing")
	p := m.target(g, "0.45,0.55")
	g.Time = 100
	m.objT[i] = 1
	if ok, _ := m.checkAncient56(g, i); ok {
		t.Fatal("empty zone counted")
	}
	es := g.spawnGroup(0, aLongSword, 8, int(p.X), int(p.Y))
	for _, e := range es {
		e.X, e.Y = p.X, p.Y
	}
	g.Time = 120
	if ok, _ := m.checkAncient56(g, i); ok {
		t.Fatal("timer skipped")
	}
	g.Time = 150
	if ok, _ := m.checkAncient56(g, i); !ok {
		t.Fatal("held zone not counted")
	}
	e := g.SpawnUnit(1, aLongSword, p.X, p.Y)
	e.X, e.Y = p.X, p.Y
	if ok, _ := m.checkAncient56(g, i); ok {
		t.Fatal("enemy contest ignored")
	}
}
func TestAncientCampaignGraph56(t *testing.T) {
	for ci, c := range campData {
		for mi, s := range c.Ms {
			if s.Code56 == "" {
				continue
			}
			for diff := 0; diff < 4; diff++ {
				t.Run(fmt.Sprintf("%s/%d/%d", s.Code56, ci, diff), func(t *testing.T) {
					m := buildMission(ci, mi)
					g := NewGame(m.Settings(diff))
					for step := 0; step < 60 && !g.Over; step++ {
						autoSolve(g, m)
						g.Time += 20
						g.rebuildGrid()
						scnTick(g, m)
					}
					if !g.Over || !strings.HasPrefix(g.WinText, "승리") {
						left := []string{}
						for i, o := range m.Obj {
							if !o.Done && !o.Protect && !o.Optional {
								left = append(left, o.Text)
								_ = i
							}
						}
						t.Fatalf("graph blocked %v %q", left, g.WinText)
					}
				})
			}
		}
	}
}

func TestAncientRoutesAndSave56(t *testing.T) {
	for ci, c := range campData {
		for mi, s := range c.Ms {
			if s.Code56 == "" {
				continue
			}
			t.Run(fmt.Sprintf("%s-%d", s.Code56, ci), func(t *testing.T) {
				m := buildMission(ci, mi)
				g := NewGame(m.Settings(1))
				h := g.byLabel(s.Heroes[0].Name)
				g.Map.Who = 0
				for _, o := range s.Objs {
					at := ""
					r := 8
					ship := h.IsShip()
					x, y := int(h.X), int(h.Y)
					switch o.Kind {
					case "escort", "extract":
						at = arg(o.Args, 1)
					case "hold56", "tribute56":
						at = arg(o.Args, 0)
					case "deliver56":
						at = arg(o.Args, 0)
						if e := g.byLabel(arg(o.Args, 2)); e != nil {
							x, y = int(e.X), int(e.Y)
							ship = e.IsShip()
						} else {
							continue
						}
					default:
						continue
					}
					p := m.target(g, at)
					g.Map.FindPath(x, y, int(p.X)-r, int(p.Y)-r, int(p.X)+r, int(p.Y)+r, ship, false, 80000)
					if !g.Map.LastFound {
						t.Errorf("blocked %s at %s ship=%v", o.ID, at, ship)
					}
				}
				if s.Code56 == "GW05" {
					m.fireObj(g, "city")
				}
				if s.Code56 == "ZG10" {
					m.fireObj(g, "hold")
				}
				for _, token := range s.Tokens56 {
					if e := g.byLabel(token.Name); e != nil {
						g.kill(e, 1)
						break
					}
				}
				name, err := SaveGameTo(g)
				if err != nil {
					t.Fatal(err)
				}
				loaded, err := LoadGameFrom(name)
				DeleteSave(name)
				if err != nil {
					t.Fatal(err)
				}
				lm := loaded.Script
				if lm == nil || lm.CI != ci || lm.MI != mi || lm.scn.Code56 != s.Code56 {
					t.Fatal("identity lost")
				}
				for k, v := range g.Flags {
					if loaded.Flags[k] != v {
						t.Fatal("flag lost", k)
					}
				}
				for k, v := range m.fired {
					if lm.fired[k] != v {
						t.Fatal("event state lost")
					}
				}
				for _, token := range s.Tokens56 {
					a, b := g.byLabel(token.Name), loaded.byLabel(token.Name)
					if (a == nil) != (b == nil) || a != nil && (a.HP != b.HP || a.X != b.X || a.Y != b.Y) {
						t.Fatal("convoy state lost", token.Name)
					}
				}
			})
		}
	}
}
