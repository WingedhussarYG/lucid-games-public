package main

import (
	"math"
	"strings"
)

func (m *Mission) isRagnar59() bool { return m != nil && m.Campaign == ragnarCampaign59 }
func ragnarAgeCap59(ch int) int {
	if ch == 1 || ch == 3 || ch == 4 {
		return 1
	}
	return 2
}
func cloneRewards59(in map[string]bool) map[string]bool {
	out := map[string]bool{}
	for k, v := range in {
		out[k] = v
	}
	return out
}
func (m *Mission) done59(id string) bool { i := m.objIndex(id); return i >= 0 && m.Obj[i].Done }
func (m *Mission) age59(g *Game, id string) float64 {
	i := m.objIndex(id)
	if i < 0 || m.Obj[i].Hidden || m.objT[i] == 0 {
		return 0
	}
	return g.Time - m.objT[i]
}
func rgFlag59(key string) string { return "ragnar59:" + key }
func (g *Game) restoreRagnar59() {
	if m := g.S.Campaign; m.isRagnar59() {
		g.P[g.Human].RagnarChapter59 = m.MI + 1
		g.P[g.Human].RagnarHorses59 = g.Flags[rgFlag59("horses")]
	}
}
func (c *Config) recordRagnar59(g *Game) {
	m := g.S.Campaign
	if !m.isRagnar59() || !g.Over || !strings.HasPrefix(g.WinText, "승리") {
		return
	}
	if c.CampaignRewards59 == nil {
		c.CampaignRewards59 = map[string]bool{}
	}
	// Retain the rewards that travelled with an imported mid-campaign save.
	for k, v := range g.S.CampaignRewards59 {
		if v {
			c.CampaignRewards59[k] = true
		}
	}
	switch m.MI {
	case 0:
		c.CampaignRewards59["ragnar:fleet"] = m.done59("rival")
	case 2:
		c.CampaignRewards59["ragnar:king"] = m.done59("king")
	case 3:
		c.CampaignRewards59["ragnar:horses"] = m.done59("agreement") && !g.Flags[rgFlag59("raided")]
	case 4:
		c.CampaignRewards59["ragnar:york"] = m.done59("preserve")
	}
}

// Place a named scenario building on a cleared, reachable site without changing water or other buildings.
func rgBuilding59(g *Game, pid int, k BKind, label, at string) *Ent {
	p := regionAt(g.Map.W, at)
	for _, e := range g.Ents {
		if !e.Dead && e.T == ENature && math.Hypot(e.X-p.X, e.Y-p.Y) < 7 {
			g.removeQuiet(e)
		}
	}
	b := g.placeNear(pid, k, int(p.X), int(p.Y), 0, 6, true)
	if b != nil {
		b.Label = label
		g.Flags["ragnar59:placed:"+label] = true
	}
	return b
}
func rgBase59(g *Game, at, label string, barracks bool) {
	rgBuilding59(g, 0, BTownCenter, label, at)
	p := regionAt(g.Map.W, at)
	houses := (g.count(0, func(e *Ent) bool { return e.T == EUnit }) + 14) / 5
	for j := 0; j < houses; j++ {
		g.placeNear(0, BHouse, int(p.X), int(p.Y), 7, 21, true)
	}
	if barracks {
		g.placeNear(0, BBarracks, int(p.X), int(p.Y), 5, 12, true)
	}
}
func rgDock59(g *Game, pid int, label, at string) {
	p := regionAt(g.Map.W, at)
	if x, y, ok := g.dockSpotFor(pid, int(p.X), int(p.Y)); ok {
		b := g.PlaceBuilding(pid, BDock, x, y, true)
		b.Label = label
	}
}
func rgOwned59(g *Game, label string) bool {
	e := g.byLabel(label)
	return e != nil && e.Owner == g.Human && e.Built
}
func rgGone59(g *Game, labels ...string) bool {
	for _, s := range labels {
		if g.byLabel(s) != nil {
			return false
		}
	}
	return true
}
func rgLandArmy59(g *Game) int {
	return g.count(g.Human, func(e *Ent) bool { return e.T == EUnit && e.IsMilitary() && !e.Hero && !e.IsShip() })
}
func rgBuildingsNear59(g *Game, k BKind, at string, radius float64) int {
	p := regionAt(g.Map.W, at)
	return g.count(g.Human, func(e *Ent) bool {
		return e.T == EBuilding && e.BK == k && e.Built && math.Hypot(e.CX()-p.X, e.CY()-p.Y) <= radius
	})
}
func rgLandNear59(g *Game, at string, radius float64, villagers bool) int {
	p := regionAt(g.Map.W, at)
	return g.count(g.Human, func(e *Ent) bool {
		return e.T == EUnit && e.In == 0 && !e.IsShip() && ((villagers && e.IsVillager()) || (!villagers && e.IsMilitary() && !e.Hero)) && math.Hypot(e.X-p.X, e.Y-p.Y) <= radius
	})
}
func (m *Mission) setupRagnar59(g *Game) {
	if !m.isRagnar59() {
		return
	}
	g.restoreRagnar59()
	switch m.MI {
	case 0:
		rgBase59(g, "0.16,0.52", "북해 정착지", true)
		rgDock59(g, 0, "북해 선착장", "0.16,0.66")
		rgBuilding59(g, 1, BTownCenter, "해협 항구", "0.83,0.52")
		rgDock59(g, 1, "해협 선착장", "0.83,0.66")
		rgBuilding59(g, 3, BTownCenter, "서쪽 중심 회당", "0.38,0.50")
		rgBuilding59(g, 4, BTownCenter, "북쪽 중심 회당", "0.62,0.27")
	case 1:
		for j, at := range []string{"0.34,0.39", "0.54,0.61", "0.72,0.39"} {
			rgBuilding59(g, 1, BTower, []string{"센강 제1요새", "센강 제2요새", "센강 제3요새"}[j], at)
		}
		rgBuilding59(g, 2, BBarracks, "파리 서부 진지", "0.79,0.29")
		rgBuilding59(g, 2, BArchery, "파리 동부 진지", "0.90,0.31")
		rgBuilding59(g, 2, BMining, "파리 보급소", "0.86,0.19")
		rgBuilding59(g, 1, BMining, "원정 보급 창고 1", "0.45,0.25")
		rgBuilding59(g, 3, BMining, "원정 보급 창고 2", "0.71,0.75")
		if g.S.CampaignRewards59["ragnar:fleet"] {
			m.run(g, []ScnAct{Reinforce("longship:1", "0.13,0.50"), Say("", "앞선 원정의 보상으로 용머리 장선 1척이 합류했습니다.")})
		}
	case 2:
		for _, e := range g.Ents {
			if e.Owner == 0 && e.IsShip() && !e.Dead {
				p := regionAt(g.Map.W, "0.65,0.74")
				x, y, _ := g.Map.FreeNear(int(p.X), int(p.Y), true)
				e.X, e.Y = float64(x)+.5, float64(y)+.5
				e.HP = e.St.HP * .4
			}
		}
	case 3:
		rgBase59(g, "0.20,0.54", "대군세 겨울 캠프", false)
		rgDock59(g, 0, "대군세 임시 항구", "0.20,0.66")
		rgBuilding59(g, 1, BStable, "이스트앵글리아 기마 훈련장", "0.51,0.47")
		if g.S.CampaignRewards59["ragnar:king"] {
			m.run(g, []ScnAct{Say("이바르", "지난 항해에서는 아버지도 돌아왔다. 그러나 뒤이은 포로 생활과 죽음에 관한 이야기가 바다를 건너 전해졌다.")})
		} else {
			m.run(g, []ScnAct{Say("이바르", "돌아온 생존자들은 왕의 마지막 싸움을 전했다. 아버지의 이름을 부르는 군대가 이제 해안에 모였다.")})
		}
	case 4:
		rgBase59(g, "0.17,0.52", "요크 외곽 캠프", true)
		rgBuilding59(g, 1, BTownCenter, "요크 중심부", "0.51,0.49")
		rgBuilding59(g, 1, BMarket, "요크 시장", "0.47,0.42")
		rgBuilding59(g, 1, BMining, "요크 북쪽 창고", "0.55,0.40")
		rgBuilding59(g, 1, BMining, "요크 남쪽 창고", "0.55,0.57")
		p := regionAt(g.Map.W, "0.51,0.49")
		g.wallRing(1, int(p.X), int(p.Y), 18, 2)
		g.P[2].Diplomacy[3], g.P[3].Diplomacy[2] = 0, 0
		if g.S.CampaignRewards59["ragnar:horses"] {
			m.run(g, []ScnAct{Reinforce("footman:5 lighthorse:3", "0.19,0.48"), Say("", "이스트앵글리아 협정으로 보병 5명과 기병 3명이 합류했습니다.")})
		}
	case 5:
		rgBase59(g, "0.22,0.49", "노팅엄 마을", true)
		rgBuilding59(g, 0, BCastle, "노팅엄 중앙 진지", "0.28,0.49")
		rgBuilding59(g, 1, BMining, "원정 보급 창고 1", "0.42,0.23")
		rgBuilding59(g, 2, BMining, "원정 보급 창고 2", "0.41,0.76")
		if g.S.CampaignRewards59["ragnar:york"] {
			m.run(g, []ScnAct{Gift(600, 500, 300, 0), Say("", "보존한 요크의 시장과 창고에서 식량 600·목재 500·금 300을 보냈습니다.")})
		}
	case 6:
		rgBase59(g, "0.17,0.75", "원정대 임시 캠프", true)
		rgBuilding59(g, 0, BMarket, "렙턴 시장", "0.35,0.38")
		rgBuilding59(g, 0, BBlacksmith, "렙턴 대장간", "0.45,0.38")
	case 7:
		rgBase59(g, "0.22,0.57", "에딩턴 전진 캠프", true)
		rgBuilding59(g, 0, BMining, "전진 보급 창고 1", "0.17,0.66")
		rgBuilding59(g, 0, BMining, "전진 보급 창고 2", "0.29,0.65")
		rgBuilding59(g, 1, BTower, "웨식스 전초 진지", "0.52,0.48")
		rgBuilding59(g, 1, BMining, "웨식스 보급소", "0.58,0.40")
	}
	// Scripted names must be discoverable even before scouts uncover the site.
	for _, at := range m.ragnarPoints59() {
		m.run(g, []ScnAct{Reveal(at)})
	}
}

// Capture replaces destruction only for explicitly listed objectives attacked by the player.
func (g *Game) captureRagnar59(e *Ent, by int) bool {
	m := g.S.Campaign
	if !m.isRagnar59() || e.Owner == g.Human || by != g.Human || e.Label == "" {
		return false
	}
	key := ""
	switch m.MI {
	case 0:
		switch e.Label {
		case "해협 항구":
			key = "harbor"
		case "서쪽 중심 회당":
			key = "village1"
		case "북쪽 중심 회당":
			key = "village2"
		}
	case 1, 5:
		if e.Label == "원정 보급 창고 1" {
			key = "store1"
		}
		if e.Label == "원정 보급 창고 2" {
			key = "store2"
		}
	case 3:
		if e.Label == "이스트앵글리아 기마 훈련장" {
			key = "horses"
			g.Flags[rgFlag59("raided")] = true
		}
	case 4:
		if e.Label == "요크 중심부" {
			key = "city"
		}
	}
	if key == "" {
		return false
	}
	g.convertOwner(e, g.Human)
	e.HP = math.Max(1, e.St.HP*.4)
	e.King = false
	g.Flags[rgFlag59(key)] = true
	g.restoreRagnar59()
	return true
}
func rgShips59(g *Game, at string, r float64) (ships, people int, ragnar bool) {
	p := regionAt(g.Map.W, at)
	for _, e := range g.Ents {
		if e.Dead || e.Owner != g.Human || !e.IsShip() || e.In != 0 || math.Hypot(e.X-p.X, e.Y-p.Y) > r {
			continue
		}
		ships++
		for _, id := range e.Inside {
			u := g.E(id)
			if u == nil || u.In != e.ID || u.Owner != g.Human || u.IsShip() || u.IsHerd() {
				continue
			}
			people++
			if u.Label == ragnarCampaign59 {
				ragnar = true
			}
		}
	}
	return
}
func (m *Mission) checkRagnar59(g *Game, i int) (bool, bool) {
	o := m.scn.Objs[i]
	if !m.isRagnar59() || o.Kind != "ragnar59" {
		return false, false
	}
	a := o.Args
	p := g.P[g.Human]
	ok := false
	switch arg(a, 0) {
	case "flag":
		ok = g.Flags[rgFlag59(arg(a, 1))]
	case "owned":
		ok = rgOwned59(g, arg(a, 1))
	case "harvest":
		ok = p.Gathered[0] >= 500 && p.Gathered[1] >= 400
	case "muster":
		ok = g.count(0, func(e *Ent) bool { return e.U != nil && e.U.Cat == "infantry" && !e.Hero }) >= 20 && g.count(0, func(e *Ent) bool { return e.U != nil && (e.U.ID == 250 || e.U.ID == 533) }) >= 3
	case "ships":
		n, _, _ := rgShips59(g, arg(a, 1), 12)
		ok = n >= atoi(a, 2, 1)
	case "forts":
		n := 0
		for _, l := range []string{"센강 제1요새", "센강 제2요새", "센강 제3요새"} {
			if g.byLabel(l) == nil {
				n++
			}
		}
		ok = n >= 2
	case "paris":
		ok = rgGone59(g, "파리 서부 진지", "파리 동부 진지", "파리 보급소")
	case "stores":
		ok = rgOwned59(g, "원정 보급 창고 1") && rgOwned59(g, "원정 보급 창고 2")
	case "seineEscape":
		n, _, king := rgShips59(g, "0.08,0.50", 13)
		need := 3
		if m.done59("stores") {
			need = 2
		}
		ok = n >= need && king
	case "lastEscape":
		_, n, _ := rgShips59(g, "0.92,0.86", 14)
		ok = n >= 5
	case "kingEscape":
		_, _, king := rgShips59(g, "0.92,0.86", 14)
		ok = king && m.done59("escape")
	case "campBuild":
		ok = g.countKind(0, BBarracks) >= 1 && g.countKind(0, BTower) >= 2 && g.countKind(0, BLumber) >= 1
	case "march":
		pt := regionAt(g.Map.W, "0.75,0.15")
		ok = rgLandNear59(g, "0.75,0.15", 13, false) >= 12 && (g.whoAt("이바르", pt, 13) || g.whoAt("할프단", pt, 13))
	case "agreement":
		ok = m.done59("march") && g.Flags[rgFlag59("horsePact")] && !g.Flags[rgFlag59("raided")] && g.Allied(0, 1)
	case "yorkHold":
		ok = rgOwned59(g, "요크 중심부") && m.age59(g, o.ID) >= 180
	case "yorkPreserve":
		ok = m.done59("aella") && m.done59("osberht") && m.done59("hold") && g.byLabel("요크 시장") != nil && g.byLabel("요크 북쪽 창고") != nil && g.byLabel("요크 남쪽 창고") != nil
	case "nottingham":
		ok = rgOwned59(g, "노팅엄 중앙 진지") && m.age59(g, o.ID) >= 300
	case "repton":
		ok = rgBuildingsNear59(g, BTownCenter, "0.40,0.40", 16) >= 1 && rgBuildingsNear59(g, BBarracks, "0.40,0.40", 16) >= 1 && rgBuildingsNear59(g, BLumber, "0.40,0.40", 16) >= 1
	case "reptonWinter":
		ok = rgBuildingsNear59(g, BTownCenter, "0.40,0.40", 16) >= 1 && m.age59(g, o.ID) >= 300 && p.Res[0] >= 800 && p.Res[1] >= 600
	case "settlements":
		ok = true
		for _, at := range []string{"0.30,0.16", "0.62,0.16"} {
			ok = ok && rgBuildingsNear59(g, BTownCenter, at, 13) >= 1 && rgBuildingsNear59(g, BFarm, at, 13) >= 3 && rgLandNear59(g, at, 13, true) >= 3
		}
	case "craft":
		ok = m.done59("settle") && rgOwned59(g, "렙턴 시장") && rgOwned59(g, "렙턴 대장간")
	case "wessexPosts":
		ok = rgGone59(g, "웨식스 전초 진지", "웨식스 보급소")
	case "edington":
		ok = g.Flags[rgFlag59("defeat")] && m.age59(g, o.ID) >= 90
	case "finalSupplies":
		ok = m.done59("peace") && (rgOwned59(g, "전진 보급 창고 1") || rgOwned59(g, "전진 보급 창고 2"))
	}
	return ok, true
}
func (m *Mission) tickRagnar59(g *Game) {
	if !m.isRagnar59() || g.Time < 1 {
		return
	}
	g.restoreRagnar59()
	lose := ""
	switch m.MI {
	case 0:
		if g.townCenter(0) == nil && g.count(0, func(e *Ent) bool { return e.IsVillager() }) == 0 {
			lose = "중심 회당과 주민을 모두 잃었습니다."
		}
	case 1:
		ships := g.count(0, func(e *Ent) bool { return e.IsShip() })
		transports := g.count(0, func(e *Ent) bool { return e.U != nil && e.U.ID == 545 })
		if ships < 2 || transports == 0 {
			lose = "철수에 필요한 함선을 잃었습니다."
		}
	case 2:
		survivors := g.count(0, func(e *Ent) bool { return e.T == EUnit && !e.IsShip() && !e.IsHerd() })
		if !m.done59("rally") {
			survivors += g.count(1, func(e *Ent) bool { return e.T == EUnit && !e.IsShip() })
		}
		if survivors < 5 || g.count(0, func(e *Ent) bool { return e.U != nil && e.U.ID == 545 }) == 0 {
			lose = "승선 가능한 생존자나 탈출선을 잃었습니다."
		}
	case 3:
		if !rgOwned59(g, "대군세 겨울 캠프") {
			lose = "겨울 캠프의 중심을 잃었습니다."
		}
		if g.Flags[rgFlag59("horsePact")] && !g.Allied(0, 1) {
			g.Flags[rgFlag59("raided")] = true
		}
		if m.done59("camp") && m.done59("horses") && !m.done59("winter") {
			m.winterCost59(g, "winter", 60, 100)
		}
	case 4:
		if g.Flags[rgFlag59("city")] && !rgOwned59(g, "요크 중심부") {
			lose = "점령한 요크 중심부가 파괴되었습니다."
		}
	case 5:
		if !rgOwned59(g, "노팅엄 중앙 진지") {
			lose = "노팅엄 중앙 진지를 잃었습니다."
		}
		if m.done59("peace") && m.done59("stores") && !g.Flags[rgFlag59("eastReward")] {
			g.Flags[rgFlag59("eastReward")] = true
			m.run(g, []ScnAct{Gift(500, 400, 300, 0)})
		}
	case 6:
		if m.done59("repton") && !m.done59("mercia") && rgBuildingsNear59(g, BTownCenter, "0.40,0.40", 16) == 0 {
			lose = "렙턴의 겨울 캠프를 잃었습니다."
		}
		if m.done59("mercia") && g.townCenter(0) == nil && g.count(0, func(e *Ent) bool { return e.IsVillager() }) == 0 {
			lose = "정착할 회관과 주민을 모두 잃었습니다."
		}
		if m.done59("repton") && !m.done59("winter") {
			m.winterCost59(g, "winter", 60, 80)
			m.phaseWave59(g, "winter", 100, "부르그레드의 군대", "footman:5 archer:3", "0.68,0.48", 3)
		}
	case 7:
		if m.done59("raid") {
			m.phaseWave59(g, "battle", 45, "알프레드의 집결군", "footman:12 archer:7 lighthorse:4", "0.64,0.38", 6)
			if m.age59(g, "battle") >= 90 && !g.Flags[rgFlag59("defeat")] {
				g.Flags[rgFlag59("defeat")] = true
				if b := g.byLabel("에딩턴 전진 캠프"); b != nil {
					g.kill(b, 2)
				}
				m.run(g, []ScnAct{Say("구스룸", "에딩턴의 싸움은 끝났다. 남은 병력을 살려 남쪽으로 물러난다.")})
			}
			if rgLandArmy59(g) < 10 {
				lose = "철수에 필요한 전투 병력이 남아 있지 않습니다."
			}
		}
	}
	if m.MI >= 3 && m.MI <= 5 && g.byLabel("이바르") == nil && g.byLabel("할프단") == nil {
		lose = "이바르와 할프단을 모두 잃었습니다."
	}
	if lose != "" {
		m.lose(g, lose)
	}
}
func (m *Mission) winterCost59(g *Game, id string, period float64, cost float64) {
	key := -101
	target := int(m.age59(g, id) / period)
	for m.fired[key] < target {
		m.fired[key]++
		g.P[0].Res[0] = math.Max(0, g.P[0].Res[0]-cost)
		m.run(g, []ScnAct{Say("", "겨울 주둔군이 비축 식량을 소비했습니다.")})
	}
}
func (m *Mission) phaseWave59(g *Game, id string, period float64, fac, units, at string, limit int) {
	key := -102
	target := min(limit, int(m.age59(g, id)/period))
	for m.fired[key] < target {
		m.fired[key]++
		m.run(g, []ScnAct{Wave(fac, units, at)})
	}
}
func (m *Mission) runRagnar59(g *Game, a ScnAct) bool {
	if a.Kind != "ragnar59" {
		return false
	}
	if !m.isRagnar59() {
		return true
	}
	switch arg(a.Args, 0) {
	case "repair":
		for _, e := range g.Ents {
			if e.Owner == 0 && e.IsShip() && !e.Dead {
				e.HP = e.St.HP
			}
		}
		m.run(g, []ScnAct{Say("", "생존자들이 목재로 탈출선의 선체를 보수했습니다.")})
	case "york":
		g.P[2].Diplomacy[3], g.P[3].Diplomacy[2] = 1, 1
		for _, e := range g.Ents {
			if !e.Dead && e.Owner == 1 && e.T == EBuilding {
				g.convertOwner(e, 0)
			}
		}
		m.run(g, []ScnAct{Attack("앨라의 군대"), Attack("오스베르흐트의 군대")})
	case "east":
		m.run(g, []ScnAct{Gift(300, 300, 100, 0), Reinforce("ram:2", "0.30,0.48"), Attack("이스트앵글리아 왕군")})
	case "winterRaid":
		m.run(g, []ScnAct{Attack("부르그레드의 군대")})
	case "edington":
		m.run(g, []ScnAct{Attack("알프레드의 집결군")})
	}
	return true
}

type ragnarChoice59 struct {
	ID, Text string
	OK       bool
}

func (m *Mission) choicesRagnar59(g *Game) []ragnarChoice59 {
	if !m.isRagnar59() || g.Over {
		return nil
	}
	p := g.P[g.Human]
	var out []ragnarChoice59
	add := func(id, text string, ok bool) { out = append(out, ragnarChoice59{id, text, ok}) }
	switch m.MI {
	case 0:
		for j, fac := range []string{"서쪽 해안 마을", "북쪽 해안 마을"} {
			id := []string{"village1", "village2"}[j]
			if g.Flags[rgFlag59(id)] {
				continue
			}
			near := g.whoAt("any", m.target(g, fac), 13)
			if g.P[m.facPID(fac)].Diplomacy[0] != 0 {
				add(id, []string{"서쪽 마을 협정: 식량 150·금 100", "북쪽 마을 협정: 식량 150·금 100"}[j], near && p.Res[0] >= 150 && p.Res[2] >= 100)
				add("raid"+id, []string{"서쪽 마을에 전쟁 선포", "북쪽 마을에 전쟁 선포"}[j], near)
			}
		}
	case 1:
		if m.done59("paris") && !g.Flags[rgFlag59("tribute")] {
			add("tribute", "공물을 받고 철수", true)
			if !g.Flags[rgFlag59("refused")] {
				add("refuse", "협상 거절: 적 증원군 출현", true)
			}
		}
	case 3:
		if !g.Flags[rgFlag59("horses")] && !g.Flags[rgFlag59("raided")] {
			near := g.whoAt("any", m.target(g, "이스트앵글리아 마을"), 13)
			add("horses", "말 협정: 식량 300", near && p.Res[0] >= 300)
			add("raidHorses", "기마 훈련장 강탈: 전쟁 선포", near)
		}
	case 5:
		if m.done59("hold") && !g.Flags[rgFlag59("merciaPeace")] {
			add("merciaPeace", "머시아와 화의", true)
		}
	case 7:
		if m.done59("withdraw") && !g.Flags[rgFlag59("wessexPeace")] {
			add("wessexPeace", "항복과 철수 약속", g.whoAt("구스룸", regionAt(g.Map.W, "0.17,0.84"), 13))
		}
	}
	return out
}
func (m *Mission) chooseRagnar59(g *Game, id string) bool {
	valid := false
	for _, c := range m.choicesRagnar59(g) {
		if c.ID == id && c.OK {
			valid = true
		}
	}
	if !valid {
		return false
	}
	p := g.P[0]
	switch id {
	case "village1", "village2":
		fac := "서쪽 해안 마을"
		label := "서쪽 중심 회당"
		if id == "village2" {
			fac = "북쪽 해안 마을"
			label = "북쪽 중심 회당"
		}
		p.Res[0] -= 150
		p.Res[2] -= 100
		g.Flags[rgFlag59(id)] = true
		if b := g.byLabel(label); b != nil {
			g.convertOwner(b, 0)
		}
		m.run(g, []ScnAct{MakeAlly(fac), Reinforce("villager:3", m.facs[m.facPID(fac)-1].At), Say("", "협정이 맺어졌다. 서쪽 프랑크의 강에는 부유한 도시들이 있다고 주민들이 전한다.")})
	case "raidvillage1":
		m.run(g, []ScnAct{Betray("서쪽 해안 마을")})
	case "raidvillage2":
		m.run(g, []ScnAct{Betray("북쪽 해안 마을")})
	case "horses":
		p.Res[0] -= 300
		g.Flags[rgFlag59("horsePact")] = true
		g.Flags[rgFlag59("horses")] = true
		m.run(g, []ScnAct{MakeAlly("이스트앵글리아 마을")})
	case "raidHorses":
		g.Flags[rgFlag59("raided")] = true
		m.run(g, []ScnAct{Betray("이스트앵글리아 마을"), Attack("이스트앵글리아 마을")})
	case "tribute":
		g.Flags[rgFlag59("tribute")] = true
		m.run(g, []ScnAct{Gift(0, 0, 700, 0), MakeAlly("센강 수비대"), MakeAlly("파리 수비대"), MakeAlly("프랑크 증원군")})
	case "refuse":
		g.Flags[rgFlag59("refused")] = true
		m.run(g, []ScnAct{Wave("프랑크 증원군", "knight:6 archer:6", "0.82,0.78"), Say("프랑크 사절", "제안은 아직 유효하오. 마음이 바뀌면 다시 답하시오.")})
	case "merciaPeace":
		g.Flags[rgFlag59(id)] = true
	case "wessexPeace":
		g.Flags[rgFlag59(id)] = true
		m.run(g, []ScnAct{MakeAlly("알프레드의 집결군"), MakeAlly("웨식스 전초군")})
	}
	g.restoreRagnar59()
	return true
}
func (m *Mission) ragnarPoints59() []string {
	if !m.isRagnar59() {
		return nil
	}
	return [][]string{
		{"0.38,0.50", "0.62,0.27", "0.83,0.52"},
		{"0.42,0.50", "0.34,0.39", "0.54,0.61", "0.72,0.39", "0.84,0.28", "0.45,0.25", "0.71,0.75", "0.08,0.50"},
		{"0.43,0.45", "0.57,0.56", "0.65,0.74", "0.92,0.86"},
		{"0.51,0.47", "0.75,0.15"},
		{"0.51,0.49"},
		{"0.28,0.49", "0.42,0.23", "0.41,0.76", "0.83,0.49"},
		{"0.23,0.48", "0.40,0.40", "0.30,0.16", "0.62,0.16"},
		{"0.52,0.48", "0.58,0.40", "0.17,0.84"},
	}[m.MI]
}
