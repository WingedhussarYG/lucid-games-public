package main

import "math"

// A campaign faction's stance is relative to the human side. Bystanders can
// still be threatened by an invading army. Some belong to a defended city.
func (g *Game) setStance(a, b, stance int) {
	g.P[a].Diplomacy[b], g.P[b].Diplomacy[a] = stance, stance
}

func (m *Mission) initialCampaignDiplomacy(g *Game) {
	for i, f := range m.facs {
		if f.Stance != 2 {
			continue
		}
		pid := i + 1
		for _, ally := range g.P {
			if g.Allied(g.Human, ally.ID) {
				g.setStance(ally.ID, pid, 2)
			}
		}
		if other := m.facPID(f.PeaceWith); f.PeaceWith != "" && other > 0 {
			g.setStance(pid, other, 2)
		}
	}
}

func (m *Mission) changeSide(g *Game, pid, stance int) {
	// Read the other parties' current stances: an enemy bloc may already
	// have split and two initially opposing cities may have signed a truce.
	for _, other := range g.P {
		if other.ID == pid {
			continue
		}
		relation := g.P[g.Human].Diplomacy[other.ID]
		if stance == 1 {
			g.setStance(pid, other.ID, relation)
		} else if relation == 1 {
			g.setStance(pid, other.ID, 0)
		}
	}
}

// Neutral orders in random maps retain the human player's existing controls.
func (g *Game) canAimAt(owner int, target *Ent) bool {
	if target == nil || !target.Alive() || owner < 0 || owner >= len(g.P) {
		return false
	}
	if target.T == ENature {
		return true
	}
	if target.Owner < 0 || target.Owner >= len(g.P) {
		return false
	}
	return g.P[owner].Enemy(target.Owner) || g.S.Campaign == nil && g.P[owner].Human && !g.Allied(owner, target.Owner)
}

func (m *Mission) labelLandmark(g *Game, pid int, at fpt, create bool) {
	f := m.facs[pid-1]
	if f.Landmark == BTownCenter { // zero means a normal faction base
		return
	}
	var best *Ent
	dist := math.Inf(1)
	for _, e := range g.Ents {
		if !e.Alive() || e.T != EBuilding || e.BK != f.Landmark || (e.Owner != pid && !(e.Owner == g.Human && e.ScenarioOrigin == pid)) {
			continue
		}
		d := math.Hypot(e.CX()-at.X, e.CY()-at.Y)
		if d < dist || d == dist && best != nil && e.ID < best.ID {
			best, dist = e, d
		}
	}
	if best == nil && create {
		// Scenario landmarks are present even before their normal build age.
		// Search deterministically when the template had no suitable plot.
		size := bldSize(g.P[pid].Civ, f.Landmark)
		bx, by := -1, -1
		for y := 1; y+size < g.Map.H; y++ {
			for x := 1; x+size < g.Map.W; x++ {
				d := math.Hypot(float64(x)+float64(size)/2-at.X, float64(y)+float64(size)/2-at.Y)
				if d < dist && g.canPlaceFree(x, y, size) && !g.waterIn(x, y, size) {
					bx, by, dist = x, y, d
				}
			}
		}
		if bx >= 0 {
			best = g.PlaceBuilding(pid, f.Landmark, bx, by, true)
			best.Age = g.P[pid].Age
		}
	}
	if best != nil {
		best.Label = f.Name
	}
}

// Old saves retain diplomacy changes and fired events; never replay their
// rewards or reset an intentional raid. Current saves already store the labels.
func (m *Mission) repairCampaignSave(g *Game) {
	betrayed := map[string]bool{}
	for i, ev := range m.scn.Evs {
		if ev.Trig == "elapsed" {
			// Older saves counted timed raids even while the traders were peaceful.
			j := m.objIndex(arg(ev.Args, 0))
			count := 0
			if j >= 0 && !m.Obj[j].Hidden && m.objT[j] > 0 {
				elapsed := g.Time - m.objT[j] - atof(ev.Args, 1, 0)
				if elapsed >= 0 && ev.Every > 0 {
					count = min(ev.Times, 1+int(elapsed/ev.Every))
				}
			}
			m.fired[i] = count
		}
		if m.fired[i] == 0 {
			continue
		}
		for _, a := range ev.Acts {
			if a.Kind == "betray" {
				betrayed[arg(a.Args, 0)] = true
				pid, other := m.facPID(arg(a.Args, 0)), m.facPID(arg(a.Args, 1))
				if pid > 0 && other > 0 && pid < len(g.P) && other < len(g.P) && g.P[g.Human].Enemy(pid) {
					g.setStance(pid, other, 1)
				}
			}
		}
	}
	for i, f := range m.facs {
		pid := i + 1
		if pid >= len(g.P) {
			continue
		}
		if f.Stance == 2 && !m.isRagnar59() && !betrayed[f.Name] && g.P[g.Human].Enemy(pid) {
			g.setStance(g.Human, pid, 2)
		}
		if other := m.facPID(f.PeaceWith); f.PeaceWith != "" && other > 0 && other < len(g.P) && g.P[g.Human].Diplomacy[pid] == 2 && g.P[g.Human].Enemy(other) {
			g.setStance(pid, other, 2)
		}
		// Medieval-era templates could not place this building in the Feudal Age.
		missingAtStart := f.Landmark == BMonastery && m.scn.AgeN < 2 && f.Base == "monastery" && g.facAlive(pid)
		m.labelLandmark(g, pid, m.facAt[i], missingAtStart)
	}
	// Previously the Bronze Age event applied the opposite action.
	if m.Campaign == "페르시아 제국" && m.Title == "메디아의 멍에" && m.Obj[m.objIndex("o1")].Done && !g.Flags["joined:메디아 본군"] {
		m.run(g, []ScnAct{Join("메디아 본군")})
	}
	for i, f := range m.facs {
		pid := i + 1
		if pid < len(g.P) && (g.Allied(g.Human, pid) || g.Flags["joined:"+f.Name]) {
			m.changeSide(g, pid, 1)
		}
	}
	if m.Campaign == "타리크 이븐 지야드" && originalMissionTitle(m.Campaign, m.Title) == "과달레테" && g.Allied(g.Human, m.facPID("위티자의 아들들")) && !g.Over {
		m.run(g, []ScnAct{alliedAttack56("위티자의 아들들", "로데리크의 대군")})
	}
	for i, o := range m.scn.Objs {
		if o.Kind == "defend" && o.Optional && m.Obj[i].Done && m.objFailed(g, i) != "" && !g.Over {
			m.Obj[i].Done = false
		}
	}
}
