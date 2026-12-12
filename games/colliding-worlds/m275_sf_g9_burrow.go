package main

import (
	"fmt"
	"math"
	"strings"
)

type SFDig struct {
	Tech       int
	MustAttack bool
	Attack     bool
	Move       bool
	MoveAge    int // >0: moves underground once the owner reaches this age (tech level MoveAge+1)
	Cast       bool
	Speed      float64
	RegenHP    float64
	Age        int
	Down, Up   float64
	Mine       *SFMine
	Name       string
	Orig       string
	Est        bool
	Add        bool
}

var sfBurrowers = map[string]SFDig{}

func sfAddBurrower(key string, b SFDig) { sfBurrowers[key] = b }

var g9BurUID = map[int]*SFDig{}

const (
	burUp int8 = iota
	burGoing
	burDown
	burRising
)

const g9BurSpd = 0.9

func init() {
	// Digging in needs no research: the dig and tunnel researches these units once used were
	// dropped with the faction's research list, so tying the ability to them left it locked.
	zg := SFDig{}
	for _, k := range strings.Fields("kvg_drone kvg_mecha_drone kvg_matron kvg_swarm_matron kvg_kavilastrider kvg_kavilastrider2 kvg_vavosuk kvg_raptor kvg_mecha_fise " +
		"kvg_vigaboz kvg_hunter_bane kvg_splitter kvg_mecha_bane kvg_donoze kvg_barbstrider kvg_mecha_mafedo kvg_armourback kvg_noxious_boferi kvg_mecha_boferi kvg_kubogem") {
		sfAddBurrower(k, zg)
	}
	sfAddBurrower("kvg_brood_bearer", SFDig{Attack: true})
	for _, k := range []string{"kvg_ribike", "kvg_vile_ribike", "kvg_dedonu_ribike"} {

		sfAddBurrower(k, SFDig{MoveAge: 1, Speed: 0.89, RegenHP: 7})
	}
	for _, k := range []string{"kvg_luguri", "kvg_mecha_luguri", "kvg_impaler"} {
		sfAddBurrower(k, SFDig{MustAttack: true})
	}
	for _, k := range []string{"kvg_rumemon", "kvg_mecha_rumemon"} {
		sfAddBurrower(k, SFDig{Move: true, Cast: true})
	}
	sfAddBurrower("subu_roposem", SFDig{Mine: &g9TapikeMine, Down: 1.07})
	sfAbCustom["dig"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool { return g.g9ToggleDig(e) }

}

func g9DigAb(su *SFUnit, b *SFDig) SFAbility {
	a := SFAbility{Key: "dig", Name: "땅속 은신", Kind: AbCustom, Tgt: AtSelf, Cool: 0.5, Age: b.Age, Unit: su.Key, Col: hexc(0x9a8060),
		Est: b.Est, Add: b.Add}
	if b.Name != "" {
		a.Name = b.Name
	}
	if b.Orig != "" {
		a.Orig = b.Orig
	}
	return a
}

func g9DigAssign(su *SFUnit) []SFAbility {
	b := su.Dig
	if b == nil {
		r, ok := sfBurrowers[su.Key]
		if !ok {
			return nil
		}
		b = &r
	}
	if su.U == nil || su.U.Fly || su.U.Cat == "ship" {
		return nil
	}
	g9BurUID[su.ID] = b
	out := []SFAbility{g9DigAb(su, b)}
	if g9KeyIn(su.Key, "kvg_vigaboz kvg_hunter_bane kvg_splitter kvg_mecha_bane") {
		out = append(out, g9Explode)
	}
	return out
}

func g9KeyIn(k string, list string) bool {
	for _, w := range strings.Fields(list) {
		if w == k {
			return true
		}
	}
	return false
}

func g9BurDef(key string) *SFDig {
	if su := abUnitDef(key); su != nil && su.Dig != nil {
		return su.Dig
	}
	if b, ok := sfBurrowers[key]; ok {
		return &b
	}
	return &SFDig{}
}

func g9DigDesc(a *SFAbility) []string {
	b := g9BurDef(a.Unit)
	var out []string
	if b.Mine != nil {
		m := b.Mine
		// one entry per " · " piece: the joined description is translated piece by piece
		return []string{fmt.Sprintf("땅에 파고들어 무장(%.1f초)", abOr(b.Down, 1)),
			fmt.Sprintf("사거리 %.0f칸 안 첫 적을 %.2f초 겨눠 미사일: 피해 %.0f(보호막 +%.0f), 둘레 %.2f칸 피해 %.0f(보호막 +%.0f, 아군도 맞음)",
				m.Range, m.Lock, m.Dmg, m.DmgSh, m.Splash, m.SplashDmg, m.SplashSh),
			fmt.Sprintf("다시 쏘기까지 %.0f초 — 그동안 적에게 드러남", m.Cool), "땅속 은신 중 못 움직임"}
	}
	out = append(out, "땅속에 숨어 적에게 보이지 않음(탐지 유닛에는 드러남)")
	switch {
	case b.MustAttack:
		out = append(out, "땅속에 숨어 있을 때만 공격함")
	case b.Attack:
		out = append(out, "땅속에 숨은 채 공격할 수 있음")
	default:
		out = append(out, "땅속 은신 중 공격하지 못함")
	}
	switch {
	case b.Move:
		out = append(out, fmt.Sprintf("땅속에 숨은 채 움직임(속도 %d%%)", int(math.Round(abOr(b.Speed, g9BurSpd)*100))))
	case b.MoveAge > 0:
		out = append(out, fmt.Sprintf("땅속 은신 중 못 움직임(기술 레벨 %d부터 땅속 이동, 속도 %d%%)", b.MoveAge+1, int(math.Round(abOr(b.Speed, g9BurSpd)*100))))
	default:
		out = append(out, "땅속 은신 중 못 움직임")
	}
	if b.Cast {
		out = append(out, "땅속에 숨은 채 능력을 쓸 수 있음")
	}
	if b.RegenHP > 0 {
		out = append(out, fmt.Sprintf("땅속에 숨으면 초당 체력 %.0f 회복", b.RegenHP))
	}
	if b.Tech != 0 {
		out = append(out, fmt.Sprintf("%s 연구 필요", g9TechName(b.Tech)))
	}
	return out
}

// g9TechName names a research; burrowers only point at researches that exist (TestDigUsable).
func g9TechName(id int) string {
	if t := GD.Techs[id]; t != nil {
		return t.Name
	}
	return "?"
}

func g9Bur(e *Ent) *SFDig {
	if e.U == nil {
		return nil
	}
	return g9BurUID[e.U.ID]
}

func g9BurTime(e *Ent, down bool) float64 {
	b := g9Bur(e)
	if down {
		if b != nil && b.Down > 0 {
			return b.Down
		}
		return 1.0
	}
	if b != nil && b.Up > 0 {
		return b.Up
	}
	return 0.5
}

func (g *Game) g9BurHidden(e *Ent) bool {
	s := e.Ab
	if s == nil || s.Bur != burDown {
		return false
	}
	return !(s.MineT > g.Time && g9Bur(e) != nil && g9Bur(e).Mine != nil)
}

func (g *Game) g9ToggleDig(e *Ent) bool {
	if e.Flies() || e.IsShip() || e.In != 0 || g9Bur(e) == nil {
		return false
	}
	s := g.abSt(e)
	switch s.Bur {
	case burUp:
		s.Bur, s.BurT = burGoing, g.Time+g9BurTime(e, true)
		e.Path, e.Tgt, e.Moving, e.Ord = nil, 0, false, OIdle
		g.FX = append(g.FX, &FX{X: e.X, Y: e.Y, Dur: 0.7, Kind: 3})
	case burDown:
		s.Bur, s.BurT = burRising, g.Time+g9BurTime(e, false)
		s.MineTgt = 0
		g.FX = append(g.FX, &FX{X: e.X, Y: e.Y, Dur: 0.5, Kind: 3})
	default:
		return false
	}
	g.ab.detT = 0
	return true
}

func (g *Game) g9Block(e *Ent, a *SFAbility) string {
	s := e.Ab
	if a.Key == "dig" {
		if b := g9Bur(e); b != nil && b.Tech != 0 && (s == nil || s.Bur == burUp) && !g.P[e.Owner].Techs[b.Tech] {
			return fmt.Sprintf("%s 연구 필요", g9TechName(b.Tech))
		}
	}
	if s == nil || s.Bur == burUp {
		return ""
	}
	switch a.Key {
	case "dig":
		if s.Bur == burGoing || s.Bur == burRising {
			return "땅속으로 숨는 중"
		}
		return ""
	case "explode":
		return ""
	}
	if b := g9Bur(e); s.Bur == burDown && b != nil && b.Cast {
		return ""
	}
	return "땅속 은신 중"
}

func g9Label(c *Ent, a *SFAbility, label string) string {
	if a.Key == "dig" && c.Ab != nil && (c.Ab.Bur == burDown || c.Ab.Bur == burGoing) {
		return "땅 위로 나오기"
	}
	return label
}

func g9Slot(abs []*SFAbility, i int) int {
	has := false
	for _, a := range abs {
		if a.Key == "dig" {
			has = true
		}
	}
	if !has {
		return i
	}
	if abs[i].Key == "dig" {
		return 3
	}
	n := 0
	for j := 0; j < i; j++ {
		if abs[j].Key != "dig" {
			n++
		}
	}
	if n >= 3 {
		n++
	}
	return n
}

func (g *Game) g9PressAll(a *SFAbility, cs []*Ent) {
	if a.Key != "dig" {
		for _, c := range cs {
			if !c.Dead {
				g.CmdAbility(c, a.Key, c.X, c.Y, nil)
			}
		}
		return
	}
	want := false
	for _, c := range cs {
		if c.Ab == nil || c.Ab.Bur == burUp {
			want = true
		}
	}
	n := 0
	why := ""
	for _, c := range cs {
		up := c.Ab == nil || c.Ab.Bur == burUp
		if want && up || !want && c.Ab != nil && c.Ab.Bur == burDown {
			if g.CmdAbility(c, a.Key, c.X, c.Y, nil) {
				n++
			} else if w := g.g9Block(c, a); w != "" {
				why = w
			}
		}
	}
	if n == 0 {
		if why == "" {
			why = "여기서는 땅속에 숨을 수 없음"
		}
		g.msg(why, hexc(0xff9070))
	}
}

func g9CanAttack(a *Ent) bool {
	b := g9BurUID[a.U.ID]
	if b == nil {
		return a.Ab == nil || a.Ab.Bur == burUp
	}
	switch {
	case b.Mine != nil:
		return false
	case b.MustAttack:
		return a.Ab != nil && a.Ab.Bur == burDown
	case b.Attack:
		return a.Ab == nil || a.Ab.Bur == burUp || a.Ab.Bur == burDown
	}
	return a.Ab == nil || a.Ab.Bur == burUp
}

func (g *Game) g9Rooted(e *Ent) bool {
	if e.Ab.Bur != burDown {
		return true
	}
	b := g9Bur(e)
	if b == nil {
		return false
	}
	return !(b.Move || b.MoveAge > 0 && g.P[e.Owner].Age >= b.MoveAge)
}

func (g *Game) g9BurSpeed(e *Ent) float64 {
	if e.Ab.Bur != burDown {
		return 1
	}
	if b := g9Bur(e); b != nil {
		return abOr(b.Speed, g9BurSpd)
	}
	return 1
}

func (g *Game) g9DigStep(e *Ent, s *AbState, dt float64) {
	switch s.Bur {
	case burGoing:
		if g.Time >= s.BurT {
			s.Bur = burDown
			g.ab.detT = 0
		}
		return
	case burRising:
		if g.Time >= s.BurT {
			s.Bur = burUp
			g.ab.detT = 0
		}
		return
	}
	b := g9Bur(e)
	if b != nil && b.RegenHP > 0 && e.St != nil && e.HP < e.St.HP {
		e.HP = math.Min(e.St.HP, e.HP+b.RegenHP*dt)
	}
	if b != nil && b.Mine != nil {
		g.g9MineStep(e, s, b.Mine)
	}
	if !g.g9Rooted(e) {
		return
	}
	must := b != nil && (b.MustAttack || b.Mine != nil)
	switch e.Ord {
	case OIdle, OAttack:
		if e.Ord == OAttack && b != nil && b.MustAttack {

			if t := g.E(e.Tgt); t == nil || edgeDist(e, t) > e.St.Rng+0.3 {
				if g.P[e.Owner].AI != nil || e.AutoTgt {
					e.Ord, e.Tgt, e.Path = OIdle, 0, nil
				}
			}
		}
		return
	}

	if g.P[e.Owner].AI != nil {
		r := 9.0
		if b != nil && b.MustAttack {
			r = e.St.Rng + 1
		}
		if must && g.g9GroundFoeNear(g.P[e.Owner], e, r) || s.MineT > g.Time {
			e.Ord, e.Path = OIdle, nil
			return
		}
		s.Bur, s.BurT = burRising, g.Time+g9BurTime(e, false)
		s.MineTgt = 0
		g.ab.detT = 0
		return
	}
	e.Ord, e.Path = OIdle, nil
}
