package main

import (
	"math"
	"strings"
)

const (
	sc17Larva     = "kvg_injected_larva"
	sc17Tumor     = "kvg_growth_node"
	sc17InjectDue = "_sc17_inject_due"
	sc17MorphDue  = "_sc17_morph_due"
	sc17MorphUID  = "_sc17_morph_uid"
)

var sc17MorphOnly = map[string]bool{}

func sc17Set(keys string, a SFAbility) {
	for _, key := range strings.Fields(keys) {
		found := false
		for i := range g7Abil[key] {
			if g7Abil[key][i].Key == a.Key {
				g7Abil[key][i] = a
				found = true
			}
		}
		if !found {
			g7Abil[key] = append(g7Abil[key], a)
		}
	}
}
func sc17Key(e *Ent) string {
	if e != nil && e.U != nil {
		if su := sfUnitByID[e.U.ID]; su != nil {
			return su.Key
		}
	}
	return ""
}
func sc17St(g *Game, e *Ent) *AbState {
	s := g.abSt(e)
	if s.Cool == nil {
		s.Cool = map[string]float64{}
	}
	return s
}
func sc17State(e *Ent, key string) float64 {
	if e == nil || e.Ab == nil {
		return 0
	}
	return e.Ab.Cool[key]
}
func init() {
	for _, d := range []struct {
		keys, key string
		r         float64
	}{
		{"irk_tarulu irk_masede_tarulu", "tarulu_cloak", 4},
		{"irk_semavir irk_tafidar_semavir", "cloak_field", 5},
	} {
		sc17Set(d.keys, SFAbility{Key: d.key, Name: "항목", Kind: AbCustom, Tgt: AtSelf, Passive: true, Radius: d.r, Col: abcCloak, Desc: ""})
	}
	sc17Set("irk_observer", SFAbility{Key: "perma_cloak", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Passive: true, Col: abcCloak})
	for _, a := range []SFAbility{
		{Key: "inject_larva", Name: "기술", Kind: AbCustom, Tgt: AtGround, Energy: 25, Cool: 1, Range: 7, Dur: 29, Count: 3, Col: abcKabilavanguard, Desc: "기술"},
		{Key: "growth_node", Name: "기술", Kind: AbCustom, Tgt: AtGround, Energy: 25, Cool: 1, Range: 7, Col: abcKabilavanguard, Desc: "기술"},
		{Key: "transfuse", Name: "기술", Kind: AbCustom, Tgt: AtGround, Energy: 50, Cool: 1, Range: 7, Dmg: 75, Dur: 7, Col: abcHeal, Desc: "기술"},
	} {
		sc17Set("kvg_queen kvg_swarm_queen", a)
		sfAbCustomAI[a.Key] = sc17QueenAI
	}
	sfAbCustom["inject_larva"] = sc17Inject
	sfAbCustom["growth_node"] = sc17PlantTumor
	sfAbCustom["transfuse"] = sc17Transfuse
	sfAbCustom["spread_creep"] = sc17PlantTumor
	sfAbCustomAI["spread_creep"] = sc17QueenAI
	sc17Set(sc17Tumor, SFAbility{Key: "spread_creep", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 1, Range: 10, Col: abcKabilavanguard, Desc: ""})
	sc17Set(sc17Tumor, SFAbility{Key: "perma_cloak", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Passive: true, Col: abcKabilavanguard})
	sfAddUnits("kabilavanguard", func(f *SFFaction) {
		f.U(SFUnit{Key: sc17Larva, Name: "항목", Role: RScout, Bld: NumBKinds, H: .45, HP: 25, Cost: &Cost{}, Src: "base", Tune: sc17Still, Desc: ""})
		f.U(SFUnit{Key: sc17Tumor, Name: "항목", Role: RScout, Bld: NumBKinds, H: .45, HP: 50, Cost: &Cost{}, Src: "base", Tune: sc17Still, Desc: ""})
		sc17MorphOnly[sc17Larva], sc17MorphOnly[sc17Tumor] = true, true
		for _, key := range strings.Fields("kvg_drone kvg_kavilastrider kvg_ribike kvg_barbstrider kvg_nabofez kvg_shalewing kvg_meranez kvg_rumemon kvg_brood_bearer kvg_armourback kvg_viper") {
			su := f.byKey[key]
			if su == nil {
				continue
			}
			a := SFAbility{Key: "sc17_larva_" + key, Name: su.Name + " 변태", Kind: AbCustom, Tgt: AtSelf, Cool: 1, Unit: key, Age: su.Age, Col: abcKabilavanguard, Desc: ""}
			sc17Set(sc17Larva, a)
			sfAbCustom[a.Key] = sc17PaidMorph
			sfAbCustomAI[a.Key] = sc17MorphAI
		}
	})
	sfTickHooks = append(sfTickHooks, sc17Tick)
}
func sc17Still(u *UnitData) { u.Atk = 0; u.Attacks = nil; u.Spd = 0; u.LOS = 3 }

func sc17CreepSource(e *Ent) bool {
	return e != nil && !e.Dead && e.T == EUnit && sc17Key(e) == sc17Tumor
}
func sc17NoPop(e *Ent) bool {
	if sc17Key(e) == sc17Tumor || sc17Key(e) == "irk_stasis_ward" || sc17State(e, "_sc17_spawn_parent") > 0 {
		return true
	}
	if sc17Key(e) != sc17Larva {
		return false
	}
	uid := int(sc17State(e, sc17MorphUID))
	return uid == 0 || sfPopGive(GD.Units[uid]) > 0
}
func sc17TrainBlock(uid int) string {
	if su := sfUnitByID[uid]; su != nil && sc17MorphOnly[su.Key] {
		return "능력·변신으로 생성"
	}
	return ""
}
func sc17AbilityBlock(g *Game, e *Ent, a *SFAbility) string {
	if sc17State(e, sc17MorphDue) > g.Time {
		return "변태·변신 중"
	}
	if a.Key == "spread_creep" {
		if sc17State(e, "_sc17_tumor_used") > 0 {
			return "이미 점막을 퍼뜨림"
		}
		if sc17State(e, "_sc17_tumor_ready") > g.Time {
			return "점막 종양 성장 중"
		}
	}
	return ""
}
func sc17FindAt(g *Game, x, y float64, accept func(*Ent) bool) *Ent {
	var best *Ent
	bd := 2.0
	for _, e := range g.Kuli {
		if e.Dead || e.In != 0 || !accept(e) {
			continue
		}
		x0, y0, x1, y1 := bounds(e)
		d := math.Hypot(math.Max(0, math.Max(x0-x, x-x1)), math.Max(0, math.Max(y0-y, y-y1)))
		if d < bd {
			best, bd = e, d
		}
	}
	return best
}
func sc17LarvaCount(g *Game, b *Ent) int {
	n := 0
	for _, e := range g.Kuli {
		if !e.Dead && e.Owner == b.Owner && sc17Key(e) == sc17Larva && int(sc17State(e, "_sc17_hatchery")) == b.ID {
			n++
		}
	}
	return n
}
func sc17Inject(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	b := sc17FindAt(g, x, y, func(o *Ent) bool {
		return o.T == EBuilding && o.BK == BTownCenter && o.Built && o.Owner == e.Owner && sfCreepFac(g.P[o.Owner])
	})
	if b == nil || sc17State(b, sc17InjectDue) > g.Time || sc17LarvaCount(g, b) >= 19 {
		return false
	}
	sc17St(g, b).Cool[sc17InjectDue] = g.Time + a.Dur
	g.abFXAdd(afxBeam, e.X, e.Y, b.CX(), b.CY(), 0, abcKabilavanguard, .7)
	return true
}
func sc17PlantTumor(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if sc17AbilityBlock(g, e, a) != "" || !g.Map.In(int(x), int(y)) || !g.onCreep(int(x), int(y), 1) || !g.Map.Passable(int(x), int(y), false) {
		return false
	}
	for _, o := range g.Kuli {
		if sc17CreepSource(o) && math.Hypot(o.X-x, o.Y-y) < 1.2 {
			return false
		}
	}
	n := g.SpawnUnit(e.Owner, sfByKey["kabilavanguard"].ID(sc17Tumor), x, y)
	if n == nil {
		return false
	}
	sc17St(g, n).Cool["_sc17_tumor_ready"] = g.Time + 13.6
	if a.Key == "spread_creep" {
		sc17St(g, e).Cool["_sc17_tumor_used"] = 1
	}
	g.abFXAdd(afxPulse, x, y, x, y, .7, abcKabilavanguard, .7)
	return true
}
func sc17Bio(g *Game, e *Ent) bool {
	if e.T == EBuilding {
		return e.Owner >= 0 && sfCreepFac(g.P[e.Owner])
	}
	if e.U == nil {
		return false
	}
	if e.U.FacKey == "kabilavanguard" {
		return !strings.Contains(sc17Key(e), "mecha")
	}
	return !abMech(e)
}
func sc17Transfuse(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if t == nil {
		t = sc17FindAt(g, x, y, func(o *Ent) bool {
			return o.Owner >= 0 && g.Allied(e.Owner, o.Owner) && sc17Bio(g, o) && o.HP < o.St.HP
		})
	}
	if t == nil || t.Dead || !g.Allied(e.Owner, t.Owner) || !sc17Bio(g, t) || t.HP >= t.St.HP || g9InStasis(g, t) {
		return false
	}
	t.HP = math.Min(t.St.HP, t.HP+a.Dmg)
	sc17St(g, t).Cool["_sc17_transfuse_until"] = g.Time + 7
	g.abFXAdd(afxBeam, e.X, e.Y, t.CX(), t.CY(), 0, abcHeal, .6)
	return true
}
func sc17CloakRadius(e *Ent) float64 {
	for _, a := range abList(e) {
		if a.Passive && (a.Key == "tarulu_cloak" || a.Key == "cloak_field") {
			return a.Radius
		}
	}
	return 0
}
func sc17Tick(g *Game, dt float64) {
	var emitters []*Ent
	for _, e := range g.Kuli {
		if e.Dead {
			continue
		}
		if e.Ab != nil {
			if until := sc17State(e, "_sc17_transfuse_until"); until > g.Time-dt {
				e.HP = math.Min(e.St.HP, e.HP+50.0/7*math.Min(dt, math.Max(0, until-(g.Time-dt))))
			}
			if due := sc17State(e, sc17InjectDue); due > 0 && due <= g.Time {
				delete(e.Ab.Cool, sc17InjectDue)
				for i, n := 0, sc17LarvaCount(g, e); i < 3 && n+i < 19; i++ {
					x, y, ok := g.Map.FreeNear(int(e.CX()+float64(i)), int(e.CY()+float64(e.Size)/2+1), false)
					if !ok {
						continue
					}
					o := g.SpawnUnit(e.Owner, sfByKey["kabilavanguard"].ID(sc17Larva), float64(x)+.5, float64(y)+.5)
					sc17St(g, o).Cool["_sc17_hatchery"] = float64(e.ID)
				}
			}
			if due := sc17State(e, sc17MorphDue); due > 0 && due <= g.Time {
				sc17FinishMorph(g, e)
			}
			if sc17State(e, "_sc17_stim_until") > g.Time {
				e.Cool = math.Max(0, e.Cool-dt*.5)
			}
		}
		if e.T == EUnit && e.In == 0 && e.StunT <= g.Time && sc17CloakRadius(e) > 0 {
			emitters = append(emitters, e)
		}
		if sc17Key(e) == "subu_dumono" && g.Time-e.HitT > 10 {
			e.HP = math.Min(e.St.HP, e.HP+2*dt)
		}
	}
	for _, e := range emitters {
		r := sc17CloakRadius(e)
		for _, o := range g.Kuli {
			if o == e || o.Dead || o.T != EUnit || o.In != 0 || o.Owner < 0 || !g.Allied(e.Owner, o.Owner) || sc17CloakRadius(o) > 0 || math.Hypot(e.X-o.X, e.Y-o.Y) > r {
				continue
			}
			s := sc17St(g, o)
			s.HideT = math.Max(s.HideT, g.Time+dt*1.5)
		}
	}
	if len(emitters) > 0 {
		g.abRefreshDetect()
	}
	sc17CombatTick(g, dt)
}
func sc17QueenAI(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
	if a.Key == "transfuse" {
		for _, o := range g.Kuli {
			if !o.Dead && o.Owner == e.Owner && sc17Bio(g, o) && o.HP < o.St.HP-40 && edgeDist(e, o) <= a.Range {
				return g.CmdAbility(e, a.Key, o.CX(), o.CY(), nil)
			}
		}
		return false
	}
	if a.Key == "inject_larva" {
		for _, b := range g.Kuli {
			if !b.Dead && b.Owner == e.Owner && b.T == EBuilding && b.BK == BTownCenter && b.Built && sc17State(b, sc17InjectDue) <= g.Time && sc17LarvaCount(g, b) < 6 && edgeDist(e, b) <= a.Range {
				return g.CmdAbility(e, a.Key, b.CX(), b.CY(), nil)
			}
		}
		return false
	}
	near := 0
	for _, o := range g.Kuli {
		if sc17CreepSource(o) && math.Hypot(o.X-e.X, o.Y-e.Y) < 8 {
			near++
		}
	}
	if a.Key == "growth_node" && near >= 2 {
		return false
	}
	for i := 0; i < 12; i++ {
		ang := float64(i) * math.Pi / 6
		x, y := e.X+math.Cos(ang)*6, e.Y+math.Sin(ang)*6
		if !g.Map.In(int(x), int(y)) || !g.Map.Passable(int(x), int(y), false) || !g.onCreep(int(x), int(y), 1) {
			continue
		}
		crowded := false
		for _, o := range g.Kuli {
			if sc17CreepSource(o) && math.Hypot(o.X-x, o.Y-y) < 5 {
				crowded = true
				break
			}
		}
		if !crowded {
			return g.CmdAbility(e, a.Key, x, y, nil)
		}
	}
	return false
}

func sc17Protected(g *Game, e *Ent) bool { return sc17State(e, "_sc17_stasis_until") > g.Time }
