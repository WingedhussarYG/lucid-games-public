package main

import (
	"math"
	"strings"
)

const (
	ith17Grub      = "kvg_injected_grub"
	ith17Bud       = "kvg_growth_node"
	ith17InjectDue = "_ith17_inject_due"
	ith17MorphDue  = "_ith17_morph_due"
	ith17MorphUID  = "_ith17_morph_uid"
)

var ith17MorphOnly = map[string]bool{}

func ith17Set(keys string, a SFAbility) {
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
func ith17Key(e *Ent) string {
	if e != nil && e.U != nil {
		if su := sfUnitByID[e.U.ID]; su != nil {
			return su.Key
		}
	}
	return ""
}
func ith17St(g *Game, e *Ent) *AbState {
	s := g.abSt(e)
	if s.Cool == nil {
		s.Cool = map[string]float64{}
	}
	return s
}
func ith17State(e *Ent, key string) float64 {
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
		ith17Set(d.keys, SFAbility{Key: d.key, Name: "항목", Kind: AbCustom, Tgt: AtSelf, Passive: true, Radius: d.r, Col: abcCloak, Desc: ""})
	}
	ith17Set("irk_watcher", SFAbility{Key: "perma_cloak", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Passive: true, Col: abcCloak})
	for _, a := range []SFAbility{
		{Key: "inject_grub", Name: "기술", Kind: AbCustom, Tgt: AtGround, Energy: 25, Cool: 1, Range: 7, Dur: 29, Count: 3, Col: abcKabilavanguard, Desc: "기술"},
		{Key: "growth_node", Name: "기술", Kind: AbCustom, Tgt: AtGround, Energy: 25, Cool: 1, Range: 7, Col: abcKabilavanguard, Desc: "기술"},
		{Key: "transfuse", Name: "기술", Kind: AbCustom, Tgt: AtGround, Energy: 50, Cool: 1, Range: 7, Dmg: 75, Dur: 7, Col: abcHeal, Desc: "기술"},
	} {
		ith17Set("kvg_matron kvg_swarm_matron", a)
		sfAbCustomAI[a.Key] = ith17MatronAI
	}
	sfAbCustom["inject_grub"] = ith17Inject
	sfAbCustom["growth_node"] = ith17PlantBud
	sfAbCustom["transfuse"] = ith17Transfuse
	sfAbCustom["spread_biomat"] = ith17PlantBud
	sfAbCustomAI["spread_biomat"] = ith17MatronAI
	ith17Set(ith17Bud, SFAbility{Key: "spread_biomat", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 1, Range: 10, Col: abcKabilavanguard, Desc: ""})
	ith17Set(ith17Bud, SFAbility{Key: "perma_cloak", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Passive: true, Col: abcKabilavanguard})
	sfAddUnits("kabilavanguard", func(f *SFFaction) {
		f.U(SFUnit{Key: ith17Grub, Name: "항목", Role: RScout, Bld: NumBKinds, H: .45, HP: 25, Cost: &Cost{}, Src: "base", Tune: ith17Still, Desc: ""})
		f.U(SFUnit{Key: ith17Bud, Name: "항목", Role: RScout, Bld: NumBKinds, H: .45, HP: 50, Cost: &Cost{}, Src: "base", Tune: ith17Still, Desc: ""})
		ith17MorphOnly[ith17Grub], ith17MorphOnly[ith17Bud] = true, true
		for _, key := range strings.Fields("kvg_drone kvg_kavilastrider kvg_ribike kvg_barbstrider kvg_nabofez kvg_shalewing kvg_meranez kvg_rumemon kvg_brood_bearer kvg_armourback kvg_lasher") {
			su := f.byKey[key]
			if su == nil {
				continue
			}
			a := SFAbility{Key: "ith17_grub_" + key, Name: su.Name + " 변태", Kind: AbCustom, Tgt: AtSelf, Cool: 1, Unit: key, Age: su.Age, Col: abcKabilavanguard, Desc: ""}
			ith17Set(ith17Grub, a)
			sfAbCustom[a.Key] = ith17PaidMorph
			sfAbCustomAI[a.Key] = ith17MorphAI
		}
	})
	sfTickHooks = append(sfTickHooks, ith17Tick)
}
func ith17Still(u *UnitData) { u.Atk = 0; u.Attacks = nil; u.Spd = 0; u.LOS = 3 }

func ith17BiomatSource(e *Ent) bool {
	return e != nil && !e.Dead && e.T == EUnit && ith17Key(e) == ith17Bud
}
func ith17NoPop(e *Ent) bool {
	if ith17Key(e) == ith17Bud || ith17Key(e) == "irk_still_totem" || ith17State(e, "_ith17_spawn_parent") > 0 {
		return true
	}
	if ith17Key(e) != ith17Grub {
		return false
	}
	uid := int(ith17State(e, ith17MorphUID))
	return uid == 0 || sfPopGive(GD.Units[uid]) > 0
}
func ith17TrainBlock(uid int) string {
	if su := sfUnitByID[uid]; su != nil && ith17MorphOnly[su.Key] {
		return "능력·변신으로 생성"
	}
	return ""
}
func ith17AbilityBlock(g *Game, e *Ent, a *SFAbility) string {
	if ith17State(e, ith17MorphDue) > g.Time {
		return "변태·변신 중"
	}
	if a.Key == "spread_biomat" {
		if ith17State(e, "_ith17_bud_used") > 0 {
			return "이미 군락 살막을 퍼뜨림"
		}
		if ith17State(e, "_ith17_bud_ready") > g.Time {
			return "살막 포자낭 자라는 중"
		}
	}
	return ""
}
func ith17FindAt(g *Game, x, y float64, accept func(*Ent) bool) *Ent {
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
func ith17GrubCount(g *Game, b *Ent) int {
	n := 0
	for _, e := range g.Kuli {
		if !e.Dead && e.Owner == b.Owner && ith17Key(e) == ith17Grub && int(ith17State(e, "_ith17_broodpit")) == b.ID {
			n++
		}
	}
	return n
}
func ith17Inject(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	b := ith17FindAt(g, x, y, func(o *Ent) bool {
		return o.T == EBuilding && o.BK == BTownCenter && o.Built && o.Owner == e.Owner && sfBiomatFac(g.P[o.Owner])
	})
	if b == nil || ith17State(b, ith17InjectDue) > g.Time || ith17GrubCount(g, b) >= 19 {
		return false
	}
	ith17St(g, b).Cool[ith17InjectDue] = g.Time + a.Dur
	g.abFXAdd(afxBeam, e.X, e.Y, b.CX(), b.CY(), 0, abcKabilavanguard, .7)
	return true
}
func ith17PlantBud(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if ith17AbilityBlock(g, e, a) != "" || !g.Map.In(int(x), int(y)) || !g.onBiomat(int(x), int(y), 1) || !g.Map.Passable(int(x), int(y), false) {
		return false
	}
	for _, o := range g.Kuli {
		if ith17BiomatSource(o) && math.Hypot(o.X-x, o.Y-y) < 1.2 {
			return false
		}
	}
	n := g.SpawnUnit(e.Owner, sfByKey["kabilavanguard"].ID(ith17Bud), x, y)
	if n == nil {
		return false
	}
	ith17St(g, n).Cool["_ith17_bud_ready"] = g.Time + 13.6
	if a.Key == "spread_biomat" {
		ith17St(g, e).Cool["_ith17_bud_used"] = 1
	}
	g.abFXAdd(afxPulse, x, y, x, y, .7, abcKabilavanguard, .7)
	return true
}
func ith17Bio(g *Game, e *Ent) bool {
	if e.T == EBuilding {
		return e.Owner >= 0 && sfBiomatFac(g.P[e.Owner])
	}
	if e.U == nil {
		return false
	}
	if e.U.FacKey == "kabilavanguard" {
		return !strings.Contains(ith17Key(e), "mecha")
	}
	return !abMech(e)
}
func ith17Transfuse(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if t == nil {
		t = ith17FindAt(g, x, y, func(o *Ent) bool {
			return o.Owner >= 0 && g.Allied(e.Owner, o.Owner) && ith17Bio(g, o) && o.HP < o.St.HP
		})
	}
	if t == nil || t.Dead || !g.Allied(e.Owner, t.Owner) || !ith17Bio(g, t) || t.HP >= t.St.HP || g9InStillness(g, t) {
		return false
	}
	t.HP = math.Min(t.St.HP, t.HP+a.Dmg)
	ith17St(g, t).Cool["_ith17_transfuse_until"] = g.Time + 7
	g.abFXAdd(afxBeam, e.X, e.Y, t.CX(), t.CY(), 0, abcHeal, .6)
	return true
}
func ith17CloakRadius(e *Ent) float64 {
	for _, a := range abList(e) {
		if a.Passive && (a.Key == "tarulu_cloak" || a.Key == "cloak_field") {
			return a.Radius
		}
	}
	return 0
}
func ith17Tick(g *Game, dt float64) {
	var emitters []*Ent
	for _, e := range g.Kuli {
		if e.Dead {
			continue
		}
		if e.Ab != nil {
			if until := ith17State(e, "_ith17_transfuse_until"); until > g.Time-dt {
				e.HP = math.Min(e.St.HP, e.HP+50.0/7*math.Min(dt, math.Max(0, until-(g.Time-dt))))
			}
			if due := ith17State(e, ith17InjectDue); due > 0 && due <= g.Time {
				delete(e.Ab.Cool, ith17InjectDue)
				for i, n := 0, ith17GrubCount(g, e); i < 3 && n+i < 19; i++ {
					x, y, ok := g.Map.FreeNear(int(e.CX()+float64(i)), int(e.CY()+float64(e.Size)/2+1), false)
					if !ok {
						continue
					}
					o := g.SpawnUnit(e.Owner, sfByKey["kabilavanguard"].ID(ith17Grub), float64(x)+.5, float64(y)+.5)
					ith17St(g, o).Cool["_ith17_broodpit"] = float64(e.ID)
				}
			}
			if due := ith17State(e, ith17MorphDue); due > 0 && due <= g.Time {
				ith17FinishMorph(g, e)
			}
			if ith17State(e, "_ith17_rush_until") > g.Time {
				e.Cool = math.Max(0, e.Cool-dt*.5)
			}
		}
		if e.T == EUnit && e.In == 0 && e.StunT <= g.Time && ith17CloakRadius(e) > 0 {
			emitters = append(emitters, e)
		}
		if ith17Key(e) == "subu_dumono" && g.Time-e.HitT > 10 {
			e.HP = math.Min(e.St.HP, e.HP+2*dt)
		}
	}
	for _, e := range emitters {
		r := ith17CloakRadius(e)
		for _, o := range g.Kuli {
			if o == e || o.Dead || o.T != EUnit || o.In != 0 || o.Owner < 0 || !g.Allied(e.Owner, o.Owner) || ith17CloakRadius(o) > 0 || math.Hypot(e.X-o.X, e.Y-o.Y) > r {
				continue
			}
			s := ith17St(g, o)
			s.HideT = math.Max(s.HideT, g.Time+dt*1.5)
		}
	}
	if len(emitters) > 0 {
		g.abRefreshDetect()
	}
	ith17CombatTick(g, dt)
}
func ith17MatronAI(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
	if a.Key == "transfuse" {
		for _, o := range g.Kuli {
			if !o.Dead && o.Owner == e.Owner && ith17Bio(g, o) && o.HP < o.St.HP-40 && edgeDist(e, o) <= a.Range {
				return g.CmdAbility(e, a.Key, o.CX(), o.CY(), nil)
			}
		}
		return false
	}
	if a.Key == "inject_grub" {
		for _, b := range g.Kuli {
			if !b.Dead && b.Owner == e.Owner && b.T == EBuilding && b.BK == BTownCenter && b.Built && ith17State(b, ith17InjectDue) <= g.Time && ith17GrubCount(g, b) < 6 && edgeDist(e, b) <= a.Range {
				return g.CmdAbility(e, a.Key, b.CX(), b.CY(), nil)
			}
		}
		return false
	}
	near := 0
	for _, o := range g.Kuli {
		if ith17BiomatSource(o) && math.Hypot(o.X-e.X, o.Y-e.Y) < 8 {
			near++
		}
	}
	if a.Key == "growth_node" && near >= 2 {
		return false
	}
	for i := 0; i < 12; i++ {
		ang := float64(i) * math.Pi / 6
		x, y := e.X+math.Cos(ang)*6, e.Y+math.Sin(ang)*6
		if !g.Map.In(int(x), int(y)) || !g.Map.Passable(int(x), int(y), false) || !g.onBiomat(int(x), int(y), 1) {
			continue
		}
		crowded := false
		for _, o := range g.Kuli {
			if ith17BiomatSource(o) && math.Hypot(o.X-x, o.Y-y) < 5 {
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

func ith17Protected(g *Game, e *Ent) bool { return ith17State(e, "_ith17_stillness_until") > g.Time }
