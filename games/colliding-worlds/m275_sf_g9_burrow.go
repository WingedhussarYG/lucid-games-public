package main

import (
	"fmt"
	"math"
	"strings"
)

type SFBurrow struct {
	Tech       int
	MustAttack bool
	Attack     bool
	Move       bool
	MoveTech   int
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

var sfBurrowers = map[string]SFBurrow{}

func sfAddBurrower(key string, b SFBurrow) { sfBurrowers[key] = b }

var g9BurUID = map[int]*SFBurrow{}

const (
	burUp int8 = iota
	burGoing
	burDown
	burRising
)

const (
	g9BurrowTech = 79191
	g9TunnelTech = 79190
)

const g9BurSpd = 0.9

func init() {
	zg := SFBurrow{Tech: g9BurrowTech}
	for _, k := range strings.Fields("kvg_drone kvg_mecha_drone kvg_queen kvg_swarm_queen kvg_kavilastrider kvg_kavilastrider2 kvg_vavosuk kvg_raptor kvg_mecha_fise " +
		"kvg_vigaboz kvg_hunter_bane kvg_splitter kvg_mecha_bane kvg_donoze kvg_barbstrider kvg_mecha_mafedo kvg_armourback kvg_noxious_boferi kvg_mecha_boferi kvg_kubogem") {
		sfAddBurrower(k, zg)
	}
	sfAddBurrower("kvg_brood_bearer", SFBurrow{Tech: g9BurrowTech, Attack: true})
	for _, k := range []string{"kvg_ribike", "kvg_vile_ribike", "kvg_dedonu_ribike"} {

		sfAddBurrower(k, SFBurrow{Tech: g9BurrowTech, MoveTech: g9TunnelTech, Speed: 0.89, RegenHP: 7})
	}
	for _, k := range []string{"kvg_luguri", "kvg_mecha_luguri", "kvg_impaler"} {
		sfAddBurrower(k, SFBurrow{MustAttack: true})
	}
	for _, k := range []string{"kvg_rumemon", "kvg_mecha_rumemon"} {
		sfAddBurrower(k, SFBurrow{Tech: g9BurrowTech, Move: true, Cast: true})
	}
	sfAddBurrower("subu_roposem", SFBurrow{Mine: &g9TapikeMine, Down: 1.07, Name: "항목"})
	sfAbCustom["burrow"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool { return g.g9ToggleBurrow(e) }

	sfExtraUnits["kabilavanguard"] = append(sfExtraUnits["kabilavanguard"], func(f *SFFaction) {
		have := map[int]bool{}
		for _, t := range f.Techs {
			have[t.ID] = true
		}
		if !have[g9BurrowTech] {
			f.Techs = append(f.Techs, SFTech{ID: g9BurrowTech, Bld: BTownCenter, Age: 0, Name: "항목", Cost: Cost{F: 100, G: 100}, Time: 71,
				Desc: ""})
		}
		if !have[g9TunnelTech] {
			f.Techs = append(f.Techs, SFTech{ID: g9TunnelTech, Bld: BArchery, Age: 1, Req: g9BurrowTech, Name: "항목", Cost: Cost{F: 100, G: 100}, Time: 110,
				Desc: ""})
		}
	})
}

func g9BurrowAb(su *SFUnit, b *SFBurrow) SFAbility {
	a := SFAbility{Key: "burrow", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 0.5, Age: b.Age, Unit: su.Key, Col: hexc(0x9a8060),
		Est: b.Est, Add: b.Add}
	if b.Name != "" {
		a.Name = b.Name
	}
	if b.Orig != "" {
		a.Orig = b.Orig
	}
	return a
}

func g9BurrowAssign(su *SFUnit) []SFAbility {
	b := su.Burrow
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
	out := []SFAbility{g9BurrowAb(su, b)}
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

func g9BurDef(key string) *SFBurrow {
	if su := abUnitDef(key); su != nil && su.Burrow != nil {
		return su.Burrow
	}
	if b, ok := sfBurrowers[key]; ok {
		return &b
	}
	return &SFBurrow{}
}

func g9BurrowDesc(a *SFAbility) []string {
	b := g9BurDef(a.Unit)
	var out []string
	if b.Mine != nil {
		m := b.Mine
		return []string{fmt.Sprintf("땅에 파고들어 무장(%.1f초) · 사거리 %.0f칸 안 첫 적을 %.2f초 겨눠 미사일: 피해 %.0f(보호막 +%.0f), 둘레 %.2f칸 피해 %.0f(보호막 +%.0f, 아군도 맞음)",
			abOr(b.Down, 1), m.Range, m.Lock, m.Dmg, m.DmgSh, m.Splash, m.SplashDmg, m.SplashSh),
			fmt.Sprintf("다시 쏘기까지 %.0f초 — 그동안 적에게 드러남 · 잠복 중 못 움직임", m.Cool)}
	}
	out = append(out, "")
	switch {
	case b.MustAttack:
		out = append(out, "항목")
	case b.Attack:
		out = append(out, "항목")
	default:
		out = append(out, "항목")
	}
	switch {
	case b.Move:
		out = append(out, fmt.Sprintf("잠복한 채 움직임(속도 %d%%)", int(math.Round(abOr(b.Speed, g9BurSpd)*100))))
	case b.MoveTech != 0:
		out = append(out, fmt.Sprintf("잠복 중 못 움직임(%s 연구 뒤 잠복 이동)", g9TechName(b.MoveTech)))
	default:
		out = append(out, "항목")
	}
	if b.Cast {
		out = append(out, "항목")
	}
	if b.RegenHP > 0 {
		out = append(out, fmt.Sprintf("잠복하면 초당 체력 %.0f 회복", b.RegenHP))
	}
	if b.Tech != 0 {
		out = append(out, fmt.Sprintf("%s 연구 필요", g9TechName(b.Tech)))
	}
	return out
}

func g9TechName(id int) string {
	if t := GD.Techs[id]; t != nil {
		return t.Name
	}
	return "연구"
}

func g9Bur(e *Ent) *SFBurrow {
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

func (g *Game) g9ToggleBurrow(e *Ent) bool {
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
	if a.Key == "burrow" {
		if b := g9Bur(e); b != nil && b.Tech != 0 && (s == nil || s.Bur == burUp) && !g.P[e.Owner].Techs[b.Tech] {
			return fmt.Sprintf("%s 연구 필요", g9TechName(b.Tech))
		}
	}
	if s == nil || s.Bur == burUp {
		return ""
	}
	switch a.Key {
	case "burrow":
		if s.Bur == burGoing || s.Bur == burRising {
			return "잠복하는 중"
		}
		return ""
	case "explode":
		return ""
	}
	if b := g9Bur(e); s.Bur == burDown && b != nil && b.Cast {
		return ""
	}
	return "잠복 중"
}

func g9Label(c *Ent, a *SFAbility, label string) string {
	if a.Key == "burrow" && c.Ab != nil && (c.Ab.Bur == burDown || c.Ab.Bur == burGoing) {
		return "잠복 해제"
	}
	return label
}

func g9Slot(abs []*SFAbility, i int) int {
	has := false
	for _, a := range abs {
		if a.Key == "burrow" {
			has = true
		}
	}
	if !has {
		return i
	}
	if abs[i].Key == "burrow" {
		return 3
	}
	n := 0
	for j := 0; j < i; j++ {
		if abs[j].Key != "burrow" {
			n++
		}
	}
	if n >= 3 {
		n++
	}
	return n
}

func (g *Game) g9PressAll(a *SFAbility, cs []*Ent) {
	if a.Key != "burrow" {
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
			why = "항목"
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
	return !(b.Move || b.MoveTech != 0 && g.P[e.Owner].Techs[b.MoveTech])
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

func (g *Game) g9BurrowStep(e *Ent, s *AbState, dt float64) {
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
