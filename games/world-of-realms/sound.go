package main

import "strings"

// 게임 속 소리 사건: 시뮬레이션은 무슨 소리가 어디서 났는지만 적고,
// 화면(App)이 카메라 위치·시야·음량 설정에 맞춰 실제로 들려준다.

type SndEv struct {
	K      SndK
	X, Y   float64
	Owner  int
	ID     int  // 대사를 할 유닛
	Line   int  // 대사 종류(0 고르기 1 이동 2 공격)
	Global bool // 위치와 상관없이 들림(알림)
}

func (g *Game) snd(k SndK, x, y float64, owner int) {
	if len(g.Snd) >= 160 {
		return // 아무도 소리를 가져가지 않는 경우(시험·서버)
	}
	g.Snd = append(g.Snd, SndEv{K: k, X: x, Y: y, Owner: owner})
}

// sndAlert: 사람 플레이어에게만 들리는 알림
func (g *Game) sndAlert(k SndK, owner int) {
	if owner != g.Human || len(g.Snd) >= 160 {
		return
	}
	g.Snd = append(g.Snd, SndEv{K: k, Owner: owner, Global: true})
}

// sndEvery: 일하는 소리처럼 되풀이되는 소리는 유닛마다 간격을 둔다.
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

// shootSnd: 쏘는 소리(발사체 종류에 따라)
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
	case 5:
		return sRocket
	case 6:
		return sCannon
	case projRocket:
		return sRocket
	case projLaser, projBlaster:
		return sLaser
	case projNuke:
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

// gatherSnd: 자원 종류에 따라 도끼질·곡괭이질·밭일·물소리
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
