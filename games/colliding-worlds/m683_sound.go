package main

import "strings"

type SndEv struct {
	K      SndK
	X, Y   float64
	Owner  int
	ID     int
	Line   int
	Global bool
}

func (g *Game) snd(k SndK, x, y float64, owner int) {
	if len(g.Snd) >= 160 {
		return
	}
	g.Snd = append(g.Snd, SndEv{K: k, X: x, Y: y, Owner: owner})
}

func (g *Game) sndAlert(k SndK, owner int) {
	if owner != g.Human || len(g.Snd) >= 160 {
		return
	}
	g.Snd = append(g.Snd, SndEv{K: k, Owner: owner, Global: true})
}

func (g *Game) sndEvery(e *Ent, k SndK, gap float64) {
	if g.Time < e.sndT {
		return
	}
	e.sndT = g.Time + gap*(0.85+0.3*float64(e.ID%7)/7)
	g.snd(k, e.X, e.Y, e.Owner)
}

type sndProf struct {
	melee, shoot, death SndK
	mount               Mount
	siege, ship         bool
}

var sndProfs = map[*UnitData]*sndProf{}

func profOf(u *UnitData) *sndProf {
	if p := sndProfs[u]; p != nil {
		return p
	}
	p := &sndProf{melee: sSword, shoot: sBow, death: sScream}
	if u.FacKey != "" || sfUnitByID[u.ID] != nil {
		p = sfProfOf(u)
		sndProfs[u] = p
		return p
	}
	if len(GD.Civs) > 0 {
		l := baseLook(u, styleOf(GD.Civs[0]))
		applyUULook(u, &l)
		p.mount = l.Mount
		p.siege = l.Siege != "" || u.Cat == "siege"
		p.ship = u.Cat == "ship"
		switch l.Weapon {
		case WSpear, WPike, WHalberd, WLance, WJavelin:
			p.melee = sStab
		case WClub, WMace, WTool, WStaff, WAxe:
			p.melee = sBlunt
		}
		switch l.Weapon {
		case WCrossbow:
			p.shoot = sXbow
		case WGun:
			p.shoot = sGun
		case WJavelin, WSling, WChakram:
			p.shoot = sStab
		}
		if l.Bare {
			p.melee = sBlunt
		}
		switch l.Mount {
		case MHorse:
			p.death = sHorseDie
		case MCamel:
			p.death = sCamelDie
		case MElephant:
			p.death, p.melee = sElephant, sBlunt
		}
	}
	switch {
	case p.ship:
		p.death = sShipSink
	case p.siege:
		p.death, p.melee = sSiegeBreak, sBldHit
	case u.Cat == "herdable" || u.Cat == "other":
		p.death = sNone
	}
	sndProfs[u] = p
	return p
}

func shootSnd(u *UnitData, kind int) SndK {
	switch kind {
	case 1:
		return sCatapult
	case 2:
		if u != nil && (u.Cat == "siege" || u.Cat == "ship") {
			return sCannon
		}
		return sGun
	case 3:
		return sScorpion
	case 5, 7, 10:
		return sRocket
	case 6, 9, 11:
		return sfLaserSnd(u)
	case 12:
		return sCannon
	case 8:
		return sCatapult
	}
	if u == nil {
		return sBow
	}
	if strings.Contains(u.Name, "석궁") || strings.Contains(u.Name, "쇠뇌") {
		return sXbow
	}
	return profOf(u).shoot
}

func ternSnd(c bool, a, b SndK) SndK {
	if c {
		return a
	}
	return b
}

func (g *Game) gatherSnd(e *Ent, t *Ent) {
	if t.T == EBuilding {
		if t.BK == BFishTrap {
			g.sndEvery(e, sSplash, 4)
		} else {
			g.sndEvery(e, sFarm, 2.6)
		}
		return
	}
	switch t.NK {
	case NTree:
		g.sndEvery(e, sChop, 0.95)
	case NStone, NGold:
		g.sndEvery(e, sMine, 1.05)
	case NBerry:
		g.sndEvery(e, sForage, 2.2)
	case NFish:
		g.sndEvery(e, sSplash, 3.5)
	case NCarcass:
		if t.Prey == NSheep {
			g.sndEvery(e, sSheep, 9)
		} else {
			g.sndEvery(e, sChop, 2.4)
		}
	}
}
