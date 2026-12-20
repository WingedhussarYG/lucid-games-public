package main

import (
	"strings"
	"testing"
)

var objKinds = map[string]bool{"ragnar59": true, "conquer": true, "destroy": true, "kill": true, "escort": true, "reach": true, "survive": true,
	"gather": true, "army": true, "age": true, "relics": true, "wonder": true, "build": true, "defend": true, "units": true, "event": true, "extract": true, "deliver56": true, "hold56": true, "tribute56": true, "choice56": true, "capture56": true, "harvest56": true, "clear56": true}

// TestCampaignData: 시나리오 자료의 이름·문명·지도·목표가 서로 맞는지 본다.
func TestCampaignData(t *testing.T) {
	n := 0
	conts := map[string]int{}
	for ci, c := range campData {
		conts[c.Cont]++
		if GD.CivByKey[c.Civ] == nil {
			t.Errorf("unknown civ %s in %s", c.Civ, c.Name)
		}
		for mi, sc := range c.Ms {
			n++
			where := c.Name + "/" + sc.Title
			if mapDefOf(sc.Map).Key != sc.Map {
				t.Errorf("%s: unknown map %q", where, sc.Map)
			}
			if sc.CivK != "" && GD.CivByKey[sc.CivK] == nil {
				t.Errorf("%s: unknown civ %q", where, sc.CivK)
			}
			names := map[string]bool{"me": true, "": true}
			for _, f := range sc.Facs {
				if GD.CivByKey[f.Civ] == nil {
					t.Errorf("%s: unknown faction civ %q", where, f.Civ)
				}
				names[f.Name] = true
				names[f.Name+" 중심 회당"] = true
			}
			ids := map[string]bool{}
			for _, o := range sc.Objs {
				if !objKinds[o.Kind] {
					t.Errorf("%s: unknown objective kind %q", where, o.Kind)
				}
				ids[o.ID] = true
			}
			heroes := map[string]bool{"any": true}
			for _, h := range sc.Heroes {
				heroes[h.Name] = true
			}
			for _, f := range sc.Facs {
				if f.Leader != "" {
					heroes[f.Leader] = true
				}
			}
			if len(sc.Guide) < 2 {
				t.Errorf("%s: 공략(Tip)이 %d줄뿐이다", where, len(sc.Guide))
			}
			for _, o := range sc.Objs {
				for _, a := range strings.Split(o.After, ",") {
					if o.After != "" && !ids[a] {
						t.Errorf("%s: objective %s after unknown %s", where, o.ID, a)
					}
				}
				switch o.Kind {
				case "conquer":
					for _, a := range o.Args {
						if !names[a] {
							t.Errorf("%s: conquer unknown faction %q", where, a)
						}
					}
				case "destroy":
					if !names[arg(o.Args, 0)] {
						t.Errorf("%s: destroy unknown faction %q", where, arg(o.Args, 0))
					}
					if len(bldKinds(arg(o.Args, 1))) == 0 {
						t.Errorf("%s: destroy unknown kinds %q", where, arg(o.Args, 1))
					}
				case "kill":
					if !heroes[arg(o.Args, 0)] {
						t.Errorf("%s: kill unknown %q", where, arg(o.Args, 0))
					}
				case "escort", "reach", "extract":
					if !heroes[arg(o.Args, 0)] {
						t.Errorf("%s: %s unknown who %q", where, o.Kind, arg(o.Args, 0))
					}
				case "defend":
					a := arg(o.Args, 0)
					if !names[a] && !heroes[a] {
						t.Errorf("%s: defend unknown %q", where, a)
					}
				case "build":
					if len(bldKinds(arg(o.Args, 0))) == 0 {
						t.Errorf("%s: build unknown kind %q", where, arg(o.Args, 0))
					}
				}
			}
			for _, ev := range sc.Evs {
				if ev.Trig == "obj" && !ids[arg(ev.Args, 0)] {
					t.Errorf("%s: event on unknown objective %q", where, arg(ev.Args, 0))
				}
				if ev.Trig == "defeated" && !names[arg(ev.Args, 0)] {
					t.Errorf("%s: event on unknown faction %q", where, arg(ev.Args, 0))
				}
				for _, a := range ev.Acts {
					switch a.Kind {
					case "spawn", "wave", "attack", "join", "betray", "ally", "ageup", "build", "wallline":
						if !names[arg(a.Args, 0)] {
							t.Errorf("%s: action %s unknown faction %q", where, a.Kind, arg(a.Args, 0))
						}
					case "show", "complete":
						if !ids[arg(a.Args, 0)] {
							t.Errorf("%s: action %s unknown objective %q", where, a.Kind, arg(a.Args, 0))
						}
					}
				}
			}
			// 유닛 이름
			check := func(units string) {
				for _, f := range strings.Fields(units) {
					k := strings.SplitN(f, ":", 2)[0]
					if _, ok := unitKeys[k]; !ok && k != "uu" && k != "euu" && k != "uu2" {
						t.Errorf("%s: unknown unit key %q", where, k)
					}
				}
			}
			check(sc.UnitsS)
			for _, f := range sc.Facs {
				check(f.Units)
			}
			for _, ev := range sc.Evs {
				for _, a := range ev.Acts {
					switch a.Kind {
					case "spawn", "wave":
						check(arg(a.Args, 1))
					case "mine":
						check(arg(a.Args, 0))
					}
				}
			}
			_ = ci
			_ = mi
		}
	}
	t.Logf("campaigns=%d missions=%d by continent=%v", len(campData), n, conts)
}

// autoSolve: 보이는 목표를 하나씩 억지로 이루어 임무를 끝까지 이길 수 있는지 본다.
func autoSolve(g *Game, m *Mission) {
	sc := m.scn
	for i, o := range sc.Objs {
		if m.Obj[i].Done || m.Obj[i].Hidden || o.Optional {
			continue
		}
		if autoSolveRagnar59(g, m, i) {
			continue
		}
		if autoSolve56(g, m, i) {
			continue
		}
		a := o.Args
		switch o.Kind {
		case "event":
			if op := m.op; op != nil {
				switch {
				case op.ci < 10:
					solveWest(op, o.ID)
				case op.ci < 21:
					solveNorth(op, o.ID)
				case op.ci < 28:
					solveLevant(op, o.ID)
				case op.ci < 49:
					solveEast(op, o.ID)
				case op.ci < 62:
					solveOcean(op, o.ID)
				case op.ci < 76:
					solveClassical(op, o.ID)
				default:
					solveFrontier(op, o.ID)
				}
			}
		case "conquer":
			names := a
			if len(names) == 0 {
				for _, f := range m.facs {
					if f.Stance != 1 {
						names = append(names, f.Name)
					}
				}
			}
			for _, nm := range names {
				pid := m.facPID(nm)
				for _, e := range g.Ents {
					if !e.Dead && e.Owner == pid && pid > 0 {
						g.kill(e, 0)
					}
				}
			}
		case "destroy":
			pid := m.facPID(arg(a, 0))
			kinds := bldKinds(arg(a, 1))
			for _, e := range g.Ents {
				if !e.Dead && e.T == EBuilding && kinds[e.BK] && (pid > 0 && e.Owner == pid || pid <= 0 && e.Owner > 0 && !g.Allied(e.Owner, 0)) {
					g.kill(e, 0)
				}
			}
		case "kill":
			if e := g.byLabel(arg(a, 0)); e != nil {
				g.kill(e, 0)
			}
		case "escort", "reach", "extract":
			who := arg(a, 0)
			p := m.target(g, arg(a, 1))
			var u *Ent
			if who == "any" {
				for _, e := range g.Ents {
					if !e.Dead && e.Owner == 0 && e.T == EUnit && e.In == 0 {
						u = e
						break
					}
				}
			} else {
				u = g.byLabel(who)
			}
			if u != nil {
				x, y, _ := g.Map.FreeNear(int(p.X), int(p.Y), u.IsShip())
				u.X, u.Y = float64(x)+0.5, float64(y)+0.5
				u.Ord, u.Path = OIdle, nil
			}
			if o.Kind == "extract" {
				g.spawnGroup(0, 74, atoi(a, 2, 8), int(p.X), int(p.Y))
			}
		case "survive", "defend":
			if m.objT[i] != 0 {
				m.objT[i] -= 100000
			}
		case "gather":
			g.P[0].Res[clampi(atoi(a, 0, 2), 0, 3)] += atof(a, 1, 1000)
		case "army":
			tc := m.humanCenter(g)
			g.spawnGroup(0, 74, atoi(a, 0, 20), int(tc.X), int(tc.Y))
		case "age":
			g.quietAge(g.P[0], atoi(a, 0, 2))
		case "relics":
			tc := m.humanCenter(g)
			x, y, _ := g.Map.FreeNear(int(tc.X)+4, int(tc.Y)+4, false)
			b := g.PlaceBuilding(0, BMonastery, x, y, true)
			for k := 0; k < atoi(a, 0, 3); k++ {
				b.Garrison = append(b.Garrison, -1)
			}
		case "wonder", "build":
			kinds := map[BKind]bool{BWonder: true}
			n := 1
			if o.Kind == "build" {
				kinds = bldKinds(arg(a, 0))
				n = atoi(a, 1, 1)
			}
			tc := m.humanCenter(g)
			for k := range kinds {
				for j := 0; j < n; j++ {
					if b := g.placeNear(0, k, int(tc.X), int(tc.Y), 4, 70, true); b != nil {
						b.Built = true
					}
				}
				break
			}
		case "units":
			tc := m.humanCenter(g)
			g.spawnGroup(0, unitID(g.P[0].Civ, arg(a, 0)), atoi(a, 1, 1), int(tc.X), int(tc.Y))
		}
	}
}

func TestCampaignSolvable(t *testing.T) {
	bad := 0
	for ci := range campData {
		for mi := range campData[ci].Ms {
			m := buildMission(ci, mi)
			g := NewGame(m.Settings(1))
			for step := 0; step < 40 && !g.Over; step++ {
				for k := 0; k < 10; k++ {
					g.Update(0.05)
				}
				// 영웅이 죽지 않게
				for _, h := range m.scn.Heroes {
					if e := g.byLabel(h.Name); e != nil {
						e.HP = e.St.HP
					}
				}
				autoSolve(g, m)
				g.rebuildGrid()
				// 시간이 지나야 드러나는 목표(사건)도 보도록 시계를 앞당긴다
				g.Time += 20
			}
			if !g.Over || !strings.HasPrefix(g.WinText, "승리") {
				bad++
				var left []string
				for i, o := range m.Obj {
					if !o.Done && !o.Optional && !o.Protect {
						left = append(left, m.scn.Objs[i].ID+":"+o.Text)
					}
				}
				t.Errorf("%s/%s not solvable: over=%v %q left=%v", campData[ci].Name, m.Title, g.Over, g.WinText, left)
			}
		}
	}
	t.Logf("unsolvable missions: %d", bad)
}

// TestCampaignPlacement: 배는 물 위에, 기지가 있는 세력은 건물을 갖고 시작한다.
func TestCampaignPlacement(t *testing.T) {
	bad := 0
	for ci, c := range campData {
		for mi := range c.Ms {
			m := buildMission(ci, mi)
			g := NewGame(m.Settings(1))
			where := c.Name + "/" + c.Ms[mi].Title
			for _, e := range g.Ents {
				if e.Dead || !e.IsShip() {
					continue
				}
				tx, ty := int(e.X), int(e.Y)
				if !g.Map.In(tx, ty) || !g.Map.T[g.Map.I(tx, ty)].Water() {
					t.Errorf("%s: %s(%d번)가 물 밖(%d,%d)에 있다", where, e.U.Name, e.Owner, tx, ty)
					bad++
					break
				}
				if n := waterArea(g, tx, ty, 300); n < 300 {
					t.Errorf("%s: %s(%d번)가 좁은 물(%d칸)에 갇혀 있다", where, e.U.Name, e.Owner, n)
					bad++
					break
				}
			}
			// 내 배와 적 배는 같은 바다에 있어야 싸울 수 있다
			comp, _ := g.waterComps()
			mine, foe := map[int32]bool{}, map[int32]bool{}
			for _, e := range g.Ents {
				if e.Dead || !e.IsShip() || !g.Map.In(int(e.X), int(e.Y)) {
					continue
				}
				c := comp[g.Map.I(int(e.X), int(e.Y))]
				if e.Owner == g.Human {
					mine[c] = true
				} else if g.P[e.Owner].Diplomacy[g.Human] == 0 {
					foe[c] = true
				}
			}
			if len(mine) > 0 && len(foe) > 0 {
				shared := false
				for c := range mine {
					shared = shared || foe[c]
				}
				if !shared {
					t.Errorf("%s: 내 함대와 적 함대가 서로 다른 물에 있다", where)
					bad++
				}
			}
			for i, f := range m.facs {
				if f.Base == "none" {
					continue
				}
				if g.count(i+1, func(e *Ent) bool { return e.T == EBuilding && wallFam(e.BK) == 0 && !isFieldK(e.BK) }) == 0 {
					t.Errorf("%s: 세력 %s(%s)에 건물이 없다", where, f.Name, f.Base)
					bad++
				}
			}
			if bad > 40 {
				t.Fatal("너무 많음")
			}
		}
	}
}

// waterArea: 여울을 포함한 연결 수역 칸 수(limit에서 멈춘다)
func waterArea(g *Game, x, y, limit int) int {
	m := g.Map
	seen := map[int]bool{}
	st := []Pt{{x, y}}
	for len(st) > 0 && len(seen) < limit {
		p := st[len(st)-1]
		st = st[:len(st)-1]
		if !m.In(p.X, p.Y) || !m.T[m.I(p.X, p.Y)].Water() || seen[m.I(p.X, p.Y)] {
			continue
		}
		seen[m.I(p.X, p.Y)] = true
		st = append(st, Pt{p.X + 1, p.Y}, Pt{p.X - 1, p.Y}, Pt{p.X, p.Y + 1}, Pt{p.X, p.Y - 1})
	}
	return len(seen)
}
