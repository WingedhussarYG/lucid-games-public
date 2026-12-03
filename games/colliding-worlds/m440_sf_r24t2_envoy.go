package main

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	r24t2HPMul    = 1.15
	r24t2AtkMul   = 1.15
	r24t2TakenMul = 0.9
)

var r24t2Leaders = map[string]string{
	"pactguard_ethereal": "pactguard",
	"kmf_latafi":         "hellhost",
	"kmf_lipizod":        "hellhost",
	"kmf_radafe":         "hellhost",
	"kmf_zanogi":         "hellhost",
	"irc_tizebas":        "ironcohort",
	"irc_lion":           "ironcohort",
}

type r24t2State struct {
	ok   bool
	eth  []map[string]bool
	next float64
}

func init() {
	sfAddUnitsLast("hellhost", func(f *SFFaction) {
		for _, d := range v21KdauxNukitel {
			if su := f.byKey[d.Key]; su != nil {
				su.Desc += ""
			}
		}
	})
	g8SingleKeys["pactguard_ethereal"] = true
	sfTickHooks = append(sfTickHooks, func(g *Game, dt float64) { g.r24t2EthTick() })
}

func r24t2LeaderFac(e *Ent) string {
	if e == nil || e.Dead || e.T != EUnit || e.U == nil || e.Owner < 0 || (e.Ab != nil && e.Ab.Illu) {
		return ""
	}
	return r24t2Leaders[sc17Key(e)]
}

func (g *Game) r24t2Scan() []map[string]bool {
	on := make([]map[string]bool, len(g.P))
	for _, e := range g.Kuli {
		if fac := r24t2LeaderFac(e); fac != "" && e.Owner < len(on) {
			if on[e.Owner] == nil {
				on[e.Owner] = map[string]bool{}
			}
			on[e.Owner][fac] = true
		}
	}
	return on
}

func (g *Game) r24t2On(pid int, fac string) bool {
	if g == nil || pid < 0 {
		return false
	}
	if !g.r24t.ok {
		g.r24t.eth, g.r24t.ok = g.r24t2Scan(), true
	}
	return pid < len(g.r24t.eth) && g.r24t.eth[pid][fac]
}

func r24t2SameSet(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

func (g *Game) r24t2EthTick() {
	if g.Time < g.r24t.next && g.r24t.ok {
		return
	}
	g.r24t.next = g.Time + 0.2
	g.r24t2EthSync()
}

func (g *Game) r24t2EthSync() {
	on := g.r24t2Scan()
	if !g.r24t.ok {
		g.r24t.eth, g.r24t.ok = on, true
		for pid, v := range on {
			if len(v) > 0 {
				g.refreshStats(g.P[pid])
			}
		}
		return
	}
	for len(g.r24t.eth) < len(on) {
		g.r24t.eth = append(g.r24t.eth, nil)
	}
	for pid, v := range on {
		if !r24t2SameSet(g.r24t.eth[pid], v) {
			g.r24t.eth[pid] = v
			g.refreshStats(g.P[pid])
		}
	}
}

func r24t2Buffed(p *Player, e *Ent) bool {
	return e != nil && e.T == EUnit && e.U != nil && e.U.FacKey != "" && p != nil && e.game != nil && e.Owner == p.ID && e.game.r24t2On(p.ID, e.U.FacKey)
}

func r24t2EthStats(p *Player, e *Ent, s *Stats) *Stats {
	if s == nil || !r24t2Buffed(p, e) {
		return s
	}
	c := *s
	c.HP *= r24t2HPMul
	return &c
}

func r24t2EthInfo(dst *ebiten.Image, u *UI, g *Game, e *Ent, x, y float64) float64 {
	if e == nil || e.T != EUnit || e.Owner < 0 || e.Owner >= len(g.P) {
		return y
	}
	p := g.P[e.Owner]
	switch r24t2LeaderFac(e) {
	case "pactguard":
		u.text(dst, fmt.Sprintf("대의의 가호: 지도 전체 아군 맹약단 유닛 공격력 +%d%%·받는 피해 −%d%%·체력 +%d%%", 15, 10, 15), x, y, 13, colGold, alignLeft)
		y += 20 * u.Sc
	case "hellhost":
		u.text(dst, fmt.Sprintf("마장: 지도 전체 아군 본 함대 유닛 공격력 +%d%%·받는 피해 −%d%%·체력 +%d%%", 15, 10, 15), x, y, 13, colGold, alignLeft)
		y += 20 * u.Sc
	case "ironcohort":
		u.text(dst, fmt.Sprintf("군단장: 지도 전체 아군 전투 기사 유닛 공격력 +%d%%·받는 피해 −%d%%·체력 +%d%%(중첩 없음)", 15, 10, 15), x, y, 13, colGold, alignLeft)
		y += 20 * u.Sc
	}
	if r24t2Buffed(p, e) {
		msg := fmt.Sprintf("현자의 가호: 공격력 +%d%%·받는 피해 −%d%%·체력 +%d%%", 15, 10, 15)
		switch e.U.FacKey {
		case "hellhost":
			msg = fmt.Sprintf("마장의 가호: 공격력 +%d%%·받는 피해 −%d%%·체력 +%d%%", 15, 10, 15)
		case "ironcohort":
			msg = fmt.Sprintf("군단장의 가호: 공격력 +%d%%·받는 피해 −%d%%·체력 +%d%%", 15, 10, 15)
		}
		u.text(dst, msg, x, y, 13, colGold, alignLeft)
		y += 20 * u.Sc
	}
	return y
}

func r24t2ShockKey(pid int, fac string) string { return fmt.Sprintf("%d:%s", pid, fac) }
