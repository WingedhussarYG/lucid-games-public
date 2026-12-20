package main

import (
	"strings"
	"testing"
)

func levPlace(e *Ent, p fpt) {
	if e != nil {
		e.X, e.Y = p.X, p.Y
		e.Ord = OIdle
		e.Path = nil
		e.Tgt = 0
	}
}
func levArrange(o *operation, pid int, p fpt, n int, filter func(e *Ent) bool) {
	for _, e := range o.g.Ents {
		if e.Owner == pid && e.T == EUnit && e.Alive() && e.In == 0 && filter(e) {
			levPlace(e, p)
			n--
			if n == 0 {
				return
			}
		}
	}
}

// Supply actual commands and unit positions to the engine's accelerated
// objective walker; no objective flags or win states are assigned here.
func solveLevant(o *operation, id string) {
	g, v := o.g, o.v
	switch o.ci*100 + o.ch {
	case 2103:
		v["choice:cargo"] = 1
	case 2104:
		v["choice:ship"] = 1
	case 2207:
		v["choice:release"] = 1
	case 2303:
		port := o.at("리마솔")
		levArrange(o, g.Human, port, 5, levTroop)
		e := g.byLabel("이사키오스 콤네노스")
		if e != nil {
			if e.Owner == g.Human {
				levPlace(e, port)
			} else if id == "o2" {
				levArrange(o, g.Human, o.at(e.Label), 5, levTroop)
			}
		}
		v["choice:ransom"] = 1
	case 2305:
		v["choice:horn0"] = 1
		for _, label := range []string{"보급 수레", "리처드", "구호 기사단장 가르니에"} {
			levPlace(g.byLabel(label), o.at("야파"))
		}
		levArrange(o, g.Human, o.at("야파"), 10, levTroop)
	case 2603:
		v["choice:water"] = 1
		for _, name := range []string{"기 드 뤼지냥", "르노 드 샤티용"} {
			e := g.byLabel(name)
			if e == nil {
				continue
			}
			if e.Owner != g.Human {
				levArrange(o, g.Human, o.at(name), 6, levTroop)
				break
			}
			if name == "기 드 뤼지냥" {
				levPlace(e, o.at("home"))
			}
		}
	case 2604:
		v["choice:shell0"] = 1
		switch id {
		case "o1":
			levArrange(o, g.Human, o.at(classicalZone(o, "grain", "0.37,0.59", false)), 12, levTroop)
		case "council":
			levArrange(o, g.Human, o.at(classicalZone(o, "lane", "0.30,0.65", false)), 12, levTroop)
			for _, name := range []string{"살라딘", "이벨린의 발리앙", "성안의 사절", "술탄의 사절"} {
				levPlace(g.byLabel(name), o.at(classicalZone(o, "tent", "0.305,0.39", false)))
			}
		case "return":
			levPlace(g.byLabel("성안의 사절"), o.at(classicalZone(o, "gate", "0.155,0.45", false)))
			levPlace(g.byLabel("술탄의 사절"), o.at("home"))
		}
	case 2605:
		if id == "o1" {
			bait := o.at("0.42,0.48")
			levArrange(o, o.m.facPID("구호 기사단 후위"), bait, 40, levTroop)
			levArrange(o, g.Human, bait, 1, func(e *Ent) bool { return e.U.ID == unitKeys["mountedbow"] })
		} else {
			p := o.at(classicalZone(o, "retreat", "0.54,0.5", false))
			levArrange(o, g.Human, p, 14, func(e *Ent) bool { return e.U.ID == unitKeys["mountedbow"] })
			levPlace(g.byLabel("살라딘"), p)
		}
	case 2707:
		levPlace(g.byLabel("수부타이"), o.at("0.85,0.5"))
		levPlace(g.byLabel("제베"), o.at(classicalZone(o, "flank", "0.7,0.69", false)))
	}
	o.update()
}

func levGame(t *testing.T, ci, ch int) *operation {
	t.Helper()
	m := buildMission(ci, ch-1)
	g := NewGame(m.Settings(1))
	if m.op == nil || g.Over {
		t.Fatalf("operation did not start %s: %s", m.Title, g.WinText)
	}
	return m.op
}

func TestLevantOpsPlay(t *testing.T) {
	for _, id := range []int{2103, 2104, 2202, 2206, 2207, 2303, 2304, 2305, 2401, 2403, 2504, 2505, 2603, 2604, 2605, 2705, 2707, 2708, 2709} {
		t.Run(itoa(id), func(t *testing.T) {
			o := levGame(t, id/100, id%100)
			m, g := o.m, o.g
			for step := 0; step < 40 && !g.Over; step++ {
				for k := 0; k < 10; k++ {
					g.Update(.05)
				}
				autoSolve(g, m)
				g.rebuildGrid()
				g.Time += 20
			}
			if !g.Over || !strings.HasPrefix(g.WinText, "승리") {
				t.Fatalf("unresolved %s: %s %+v %v", m.Title, g.WinText, m.Obj, o.v)
			}
		})
	}
}

func TestLevantOpsJerusalem(t *testing.T) {
	o := levGame(t, 26, 4)
	g := o.g
	pid := o.m.facPID("예루살렘")
	towers := g.countKind(pid, BTower)
	if towers == 0 {
		t.Fatal("no towers")
	}
	solveLevant(o, "o1")
	g.Time = 41
	o.update()
	if !o.done("o1") || g.P[g.Human].Enemy(pid) {
		t.Fatal("blockade did not open talks")
	}
	solveLevant(o, "council")
	if o.done("council") {
		t.Fatal("no interval for negotiation")
	}
	g.Time += 23
	o.update()
	if !o.done("council") || o.done("return") {
		t.Fatal("emissaries must return separately", o.v)
	}
	solveLevant(o, "return")
	if !o.done("return") || g.countKind(pid, BTower) != towers || !g.Allied(g.Human, pid) {
		t.Fatal("intact city did not surrender")
	}
}

func TestLevantOpsNoTimedCharge(t *testing.T) {
	for _, ci := range []int{23, 26} {
		o := levGame(t, ci, 5)
		g := o.g
		g.Time = 320
		scnTick(g, o.m)
		if o.done("o1") || g.Over {
			t.Fatal("unexpected timer charge")
		}
		if ci == 23 {
			o.v["choice:horn0"] = 1
			levPlace(g.byLabel("보급 수레"), o.at("야파"))
			levPlace(g.byLabel("리처드"), o.at("야파"))
			levArrange(o, g.Human, o.at("야파"), 10, levTroop)
			levPlace(g.byLabel("구호 기사단장 가르니에"), o.at("home"))
			o.update()
			if o.done("o2") {
				t.Fatal("left the rearguard behind")
			}
		} else {
			solveLevant(o, "o1")
			solveLevant(o, "withdraw")
			if !o.done("withdraw") || g.count(o.m.facPID("십자군 행군 대열"), func(e *Ent) bool { return e.T == EUnit && e.U.ID == unitKeys["tradecart"] }) == 0 {
				t.Fatal("withdrawal while supply carts survived failed")
			}
		}
	}
}

func TestLevantOpsTruceBreak(t *testing.T) {
	o := levGame(t, 26, 4)
	g := o.g
	city := o.m.facPID("예루살렘")
	for _, e := range g.Ents {
		if e.Alive() && e.Owner == city && e.T == EBuilding && wallFam(e.BK) != 0 && e.CY() <= o.m.facAt[city-1].Y-12 {
			g.kill(e, g.Human)
			break
		}
	}
	o.update()
	if !o.done("o1") || o.v["assault"] == 0 || g.P[g.Human].Enemy(city) {
		t.Fatalf("no council after breach %v", o.v)
	}
	o.v["choice:shell0"] = 2
	o.update()
	if o.v["breaches"] != 1 || !g.P[g.Human].Enemy(city) || o.done("council") {
		t.Fatal("attack did not stop talks")
	}
	g.Time += 26
	o.update()
	if g.P[g.Human].Enemy(city) || o.v["pin/detour"] == 0 {
		t.Fatal("safe passage did not change")
	}
}

func TestLevantOpsKalka(t *testing.T) {
	for _, split := range []bool{true, false} {
		o := levGame(t, 27, 7)
		g := o.g
		for i, f := range []string{"갈리치의 므스티슬라프", "쾨텐의 쿠만"} {
			at := "0.47,0.5"
			if split && i == 1 {
				at = "0.28,0.5"
			}
			levArrange(o, o.m.facPID(f), o.at(at), 200, (*Ent).IsMilitary)
		}
		levPlace(g.byLabel("제베"), o.at("0.85,0.5"))
		g.rebuildGrid()
		g.Time = 1
		scnTick(g, o.m)
		o.update()
		if !o.done("o1") || o.done("turn") != split {
			t.Fatalf("wrong pursuit branch for split=%t, %v", split, o.v)
		}
		if !split {
			solveLevant(o, "turn")
			if !o.done("turn") {
				t.Fatal("coordinated flank did not resolve")
			}
		}
	}
}
