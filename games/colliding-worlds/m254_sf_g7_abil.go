package main

import (
	"fmt"
	"math"
)

const (
	AtSelf = iota
	AtGround
	AtEnemy
	AtAlly
)

const (
	AbStorm = iota
	AbBlast
	AbBolt
	AbControl
	AbHeal
	AbBuff
	AbDebuff
	AbCloak
	AbSummon
	AbBlink
	AbRecall
	AbReveal
	AbMorph
	AbCustom
	NumAbKinds
)

var sfAbCustom = map[string]func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool{}

var sfAbCustomAI = map[string]func(a *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool{}

var sfAbCustomDesc = map[string]string{}

const (
	OnlyAll = iota
	OnlyBio
	OnlyMech
	OnlyEnergy
	OnlyAir
)

type SFAbility struct {
	Key, Name string
	Kind, Tgt int
	Energy    float64
	Cool      float64
	Range     float64
	Radius    float64
	Dmg       float64
	Dur       float64
	Stun      float64
	Mul       float64
	Spd       float64
	Taken     float64
	Drain     float64
	PerE      float64
	Push      float64
	Only      int
	Bld       bool
	Passive   bool
	Unit      string
	Count     int
	Age       int
	ReqTech   int
	Col       RGB
	Orig      string
	Est       bool
	Add       bool
	Desc      string
}

const (
	abEMax   = 200.0
	abEStart = 50.0
	abERegen = 0.8
)

type AbState struct {
	ZRA      *zraV17State
	Energy   float64
	Cool     map[string]float64
	Cloak    bool
	HideT    float64
	AtkT     float64
	AtkMul   float64
	SpdT     float64
	SpdMul   float64
	TakenT   float64
	TakenMul float64
	CtrlT    float64
	CtrlFrom int

	PKey     string
	PX, PY   float64
	PTgt     int
	PGX, PGY float64
	PT       float64
	detBy    uint32
	aiT      float64

	Illu  bool
	Bur   int8
	BurT  float64
	ConsB int
	ConsT float64

	MineT     float64
	MineTgt   int
	MineLockT float64
}

type abWorld struct {
	fields  []*abField
	reveals []abReveal
	fx      []abFX
	detT    float64
	hidden  bool
	g9      g9World
}

type abField struct {
	Owner, Caster int
	Key           string
	X, Y, Rad     float64
	DPS, Spd      float64
	Only          int
	T0, T1        float64
	Col           RGB
}

type abReveal struct {
	Owner     int
	X, Y, Rad float64
	T1        float64
}

const (
	afxBeam = iota
	afxBolt
	afxBeve
	afxPulse
)

type abFX struct {
	Kind           int
	X0, Y0, X1, Y1 float64
	Z0, Z1         float64
	T0, T1         float64
	Rad            float64
	Col            RGB
}

var abByUID = map[int][]*SFAbility{}

func abList(e *Ent) []*SFAbility {
	if e == nil || e.T != EUnit || e.U == nil || e.Ab != nil && e.Ab.Illu {
		return nil
	}
	return abByUID[e.U.ID]
}

func abFind(e *Ent, key string) *SFAbility {
	for _, a := range abList(e) {
		if a.Key == key {
			return a
		}
	}
	return nil
}

func abUsesEnergy(e *Ent) bool {
	for _, a := range abList(e) {
		if a.Energy > 0 || a.Kind == AbCloak && a.Drain > 0 {
			return true
		}
	}
	return false
}

func (g *Game) abSt(e *Ent) *AbState {
	if e.Ab == nil {
		e.Ab = &AbState{}
		if len(abList(e)) > 0 {
			e.Ab.Energy = abEStart
		}
	}
	return e.Ab
}

func abOr(v, d float64) float64 {
	if v == 0 {
		return d
	}
	return v
}

func abHasArmor(e *Ent, cl int) bool {
	if e.St == nil {
		return false
	}
	_, ok := e.St.Armors[cl]
	return ok
}

func abMech(e *Ent) bool {
	if e.T != EUnit {
		return true
	}
	if v21FantasyUnit(e.U) {
		return v21FantasyMachine(e.U)
	}
	return e.Flies() || e.IsShip() || abHasArmor(e, clsHeavy) || abHasArmor(e, clsSiege) || e.U.Cat == "vehicle" || e.U.Cat == "siege"
}

func abOnlyOK(only int, t *Ent) bool {
	switch only {
	case OnlyBio:
		return t.T == EUnit && !abMech(t)
	case OnlyMech:
		return abMech(t)
	case OnlyEnergy:
		return t.T == EUnit && t.Ab != nil && abUsesEnergy(t)
	case OnlyAir:
		return t.T == EUnit && t.Flies()
	}
	return true
}

func abBig(t *Ent) bool {
	if t.Hero || t.King || t.CheatUnit != "" || t.Label != "" {
		return true
	}
	if r, ok := sfRoleOf(t.U); ok && (r == RHero || r == RLeader || r == RSuper) {
		return true
	}
	return false
}

func (g *Game) abValidTarget(e *Ent, a *SFAbility, t *Ent) bool {
	if ith17Protected(g, t) {
		return false
	}
	if t == nil || t.Dead || (t.T != EUnit && !v201CombatBuildingTarget(a, t)) || t.In != 0 || t.Owner < 0 {
		return false
	}
	p := g.P[e.Owner]
	switch a.Tgt {
	case AtEnemy:
		if !p.Enemy(t.Owner) || !g.VisibleTo(p, t) {
			return false
		}
		if a.Kind == AbControl && (abBig(t) || v20RosterControlImmune(t)) {
			return false
		}
		if v20RosterControlImmune(t) {
			switch a.Key {
			case "kabilareap_mc", "cultist_mc", "cwv_mc", "cwv_mm_control", "v20_blightform_infect":
				return false
			}
		}
		if a.Drain > 0 && a.Dmg == 0 && (t.Ab == nil || t.Ab.Energy < 1) {
			return false
		}
	case AtAlly:
		if !g.Allied(e.Owner, t.Owner) {
			return false
		}
		if a.Kind == AbHeal && a.Radius == 0 && t.HP >= t.St.HP && a.Drain == 0 {
			return false
		}
	}
	return abOnlyOK(a.Only, t)
}

func (g *Game) AbilityState(e *Ent, a *SFAbility) (ok bool, why string, left float64) {
	if why := ith17AbilityBlock(g, e, a); why != "" {
		return false, why, 0
	}
	p := g.P[e.Owner]
	if a.Passive {
		return false, "늘 켜져 있음", 0
	}
	if a.ReqTech != 0 && !p.Techs[a.ReqTech] {
		return false, techNameFor(p, a.ReqTech) + " 필요", 0
	}
	if v19Gliding(e) && a.Key != "v19_glider" {
		return false, "착륙 후 사용", 0
	}
	if v17OtherKey(e) == "ibrebel_reckoner" && a.Key == "v17_deploy" && e.V17Other != nil && e.V17Other.Deployed {
		return false, "전개 완료", 0
	}
	if p.Age < a.Age {
		return false, p.AgeName(a.Age) + " 필요", 0
	}
	if why := g.g9Block(e, a); why != "" {
		return false, why, 0
	}
	s := g.abSt(e)
	if a.Kind == AbCloak && a.Dur == 0 && s.Cloak {
		return true, "", 0
	}
	if t, has := s.Cool[a.Key]; has && t > g.Time {
		return false, "재사용 대기", t - g.Time
	}
	if s.Energy < a.Energy && !g8FreeEnergy(p) {
		return false, fmt.Sprintf("에너지 부족 (%d/%d)", int(s.Energy), int(a.Energy)), 0
	}
	if e.StunT > g.Time {
		return false, "기절함", 0
	}
	return true, "", 0
}

func (g *Game) abInRange(e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	r := a.Range + 0.3
	if a.Key == "v17_capture" || a.Key == "v17_demolish" || a.Key == "v17_shred" || a.Key == "v20_field_repair" {
		if b := v17OtherBuilding(g, x, y); b != nil {
			return edgeDist(e, b) <= r
		}
	}
	if t != nil {
		return edgeDist(e, t) <= r
	}
	return math.Hypot(x-e.X, y-e.Y) <= r+0.2
}

func (g *Game) CmdAbility(e *Ent, key string, x, y float64, t *Ent) bool {
	a := abFind(e, key)
	if a == nil || e.Dead || e.In != 0 {
		return false
	}
	if ok, _, _ := g.AbilityState(e, a); !ok {
		return false
	}
	s := g.abSt(e)
	switch a.Tgt {
	case AtSelf:
		return g.abCast(e, a, e.X, e.Y, nil)
	case AtEnemy, AtAlly:
		if !g.abValidTarget(e, a, t) {
			return false
		}
		x, y = t.X, t.Y
	default:
		if !g.Map.In(int(x), int(y)) {
			return false
		}
	}
	if g.abInRange(e, a, x, y, t) {
		e.Path = nil
		if e.Ord == OMove {
			e.Ord = OIdle
		}
		return g.abCast(e, a, x, y, t)
	}
	s.PKey, s.PX, s.PY, s.PT = a.Key, x, y, g.Time
	s.PTgt = 0
	if t != nil {
		s.PTgt = t.ID
	}
	g.CmdMove(e, x, y)
	s.PGX, s.PGY = e.GoalX, e.GoalY
	return true
}

func (g *Game) abPending(e *Ent, s *AbState) {
	a := abFind(e, s.PKey)
	if a == nil || g.Time-s.PT > 15 {
		s.PKey = ""
		return
	}
	if e.Ord != OIdle && !(e.Ord == OMove && e.GoalX == s.PGX && e.GoalY == s.PGY) {
		s.PKey = ""
		return
	}
	if e.StunT > g.Time {
		return
	}
	x, y := s.PX, s.PY
	var t *Ent
	if a.Tgt == AtEnemy || a.Tgt == AtAlly {
		t = g.E(s.PTgt)
		if !g.abValidTarget(e, a, t) {
			s.PKey = ""
			if e.Ord == OMove {
				e.Ord, e.Path = OIdle, nil
			}
			return
		}
		x, y = t.X, t.Y
	}
	if ok, _, _ := g.AbilityState(e, a); !ok {
		s.PKey = ""
		return
	}
	if g.abInRange(e, a, x, y, t) {
		s.PKey = ""
		e.Ord, e.Path = OIdle, nil
		g.abCast(e, a, x, y, t)
		return
	}
	if e.Ord == OIdle || math.Hypot(e.GoalX-x, e.GoalY-y) > 1.5 {
		g.CmdMove(e, x, y)
		s.PGX, s.PGY = e.GoalX, e.GoalY
	}
}

func (g *Game) abCast(e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	s := g.abSt(e)
	col := a.Col
	if col == (RGB{}) {
		col = hexc(0x80b0ff)
	}
	toggleOff := a.Kind == AbCloak && a.Dur == 0 && s.Cloak
	if !toggleOff {
		if !g.abApply(e, a, x, y, t, col) {
			return false
		}
		if !g.g8FreeEnergyOf(e) {
			s.Energy -= a.Energy
		}
		if a.Cool > 0 {
			if s.Cool == nil {
				s.Cool = map[string]float64{}
			}
			s.Cool[a.Key] = g.Time + a.Cool
		}
	} else {
		s.Cloak = false
	}
	if t != nil {
		g.face(e, t)
	} else if math.Hypot(x-e.X, y-e.Y) > 0.2 {
		e.Dir = math.Atan2(y-e.Y, x-e.X)
	}
	e.Anim, e.AnimT = 2, 0
	return true
}

func (g *Game) abApply(e *Ent, a *SFAbility, x, y float64, t *Ent, col RGB) bool {
	p := g.P[e.Owner]
	switch a.Kind {
	case AbStorm:
		g.ab.fields = append(g.ab.fields, &abField{Owner: e.Owner, Caster: e.ID, Key: a.Key, X: x, Y: y, Rad: a.Radius,
			DPS: a.Dmg / math.Max(0.1, a.Dur), Spd: abOr(a.Spd, 1), Only: a.Only, T0: g.Time, T1: g.Time + a.Dur, Col: col})
		g.snd(sPlasma, x, y, e.Owner)
	case AbBlast:
		for _, o := range g.abEnemiesIn(p, x, y, a.Radius, a.Only, a.Bld && a.Dmg > 0) {
			g.abHit(e, a, o, e.X, e.Y)
		}
		g.abFXAdd(afxBeve, x, y, x, y, a.Radius, col, 0.7)
		g.FX = append(g.FX, &FX{X: x, Y: y, Dur: 0.6, Kind: 5, Col: col})
		g.snd(ternSnd(a.Dmg > 40, sExplode, sPlasma), x, y, e.Owner)
	case AbBolt:
		if t == nil {
			return false
		}
		g.abFXAdd(ternI(a.Drain > 0 || a.Push != 0, afxBeam, afxBolt), e.X, e.Y, t.X, t.Y, 0, col, 0.8)
		g.abHit(e, a, t, e.X, e.Y)
		g.snd(sLaserH, t.X, t.Y, e.Owner)
	case AbControl:
		var ts []*Ent
		if a.Radius > 0 {
			for _, o := range g.abEnemiesIn(p, x, y, a.Radius, a.Only, false) {
				if !abBig(o) {
					ts = append(ts, o)
				}
			}
			g.abFXAdd(afxBeve, x, y, x, y, a.Radius, col, 0.8)
		} else if t != nil {
			ts = []*Ent{t}
			g.abFXAdd(afxBeam, e.X, e.Y, t.X, t.Y, 0, col, 0.6)
		}
		for _, o := range ts {
			g.abTakeOver(e, o, a.Dur, col)
		}
		g.snd(sConvert, x, y, e.Owner)
	case AbHeal:
		var ts []*Ent
		if a.Radius > 0 {
			g.near(x, y, a.Radius+1, func(o *Ent) bool {
				if o.T == EUnit && !o.Dead && o.In == 0 && g.Allied(e.Owner, o.Owner) && math.Hypot(o.X-x, o.Y-y) <= a.Radius && abOnlyOK(a.Only, o) {
					ts = append(ts, o)
				}
				return false
			})
		} else if t != nil {
			ts = []*Ent{t}
		} else if a.Tgt == AtSelf {
			ts = []*Ent{e}
		}
		for _, o := range ts {
			o.HP = math.Min(o.St.HP, o.HP+a.Dmg)
			if a.Drain > 0 && len(abList(o)) > 0 {
				so := g.abSt(o)
				so.Energy = math.Min(abEMax, so.Energy+a.Drain)
			}
			g.abFXAdd(afxPulse, o.X, o.Y, o.X, o.Y, 0.5, col, 0.8)
		}
		if t != nil && a.Radius == 0 {
			g.abFXAdd(afxBeam, e.X, e.Y, t.X, t.Y, 0, col, 0.5)
		}
		g.snd(sChime, x, y, e.Owner)
	case AbBuff:
		var ts []*Ent
		cx, cy := x, y
		if a.Range == 0 {
			cx, cy = e.X, e.Y
		}
		if a.Radius == 0 {
			ts = []*Ent{e}
			if t != nil {
				ts = []*Ent{t}
			}
		} else {
			g.near(cx, cy, a.Radius+1, func(o *Ent) bool {
				if o.T == EUnit && !o.Dead && o.In == 0 && g.Allied(e.Owner, o.Owner) && math.Hypot(o.X-cx, o.Y-cy) <= a.Radius && abOnlyOK(a.Only, o) {
					ts = append(ts, o)
				}
				return false
			})
		}
		for _, o := range ts {
			g.abMods(o, a)
		}
		g.abFXAdd(afxBeve, cx, cy, cx, cy, math.Max(0.8, a.Radius), col, 0.6)
		g.snd(sChime, cx, cy, e.Owner)
	case AbDebuff:
		for _, o := range g.abEnemiesIn(p, x, y, a.Radius, a.Only, false) {
			g.abMods(o, a)
			g.abFXAdd(afxPulse, o.X, o.Y, o.X, o.Y, 0.45, col, 0.7)
		}
		g.abFXAdd(afxBeve, x, y, x, y, a.Radius, col, 0.7)
		g.snd(sPlasma, x, y, e.Owner)
	case AbCloak:
		s := g.abSt(e)
		if a.Dur == 0 {
			s.Cloak = true
		} else {
			ts := []*Ent{e}
			if a.Radius > 0 {
				ts = nil
				g.near(e.X, e.Y, a.Radius+1, func(o *Ent) bool {
					if o.T == EUnit && !o.Dead && o.In == 0 && o.Owner == e.Owner && math.Hypot(o.X-e.X, o.Y-e.Y) <= a.Radius {
						ts = append(ts, o)
					}
					return false
				})
			}
			for _, o := range ts {
				so := g.abSt(o)
				so.HideT = math.Max(so.HideT, g.Time+a.Dur)
			}
		}
		g.abFXAdd(afxPulse, e.X, e.Y, e.X, e.Y, 0.6, col, 0.6)
		g.ab.detT = 0
	case AbSummon:
		uid := g.abUnitID(e, a.Unit)
		if uid == 0 {
			return false
		}
		n := max(1, a.Count)
		for i := 0; i < n; i++ {
			ang := float64(i)*2.4 + e.Dir
			d := 0.55 * math.Sqrt(float64(i))
			sx, sy := x+math.Cos(ang)*d, y+math.Sin(ang)*d
			if !GD.Units[uid].Fly && !g.Map.Passable(int(sx), int(sy), false) {
				if fx, fy, ok := g.Map.FreeNear(int(x), int(y), false); ok {
					sx, sy = float64(fx)+0.5, float64(fy)+0.5
				}
			}
			o := g.SpawnUnit(e.Owner, uid, sx, sy)
			if o == nil {
				continue
			}
			if a.Dur > 0 {
				o.Expire = g.Time + a.Dur
			}
			g.FX = append(g.FX, &FX{X: o.X, Y: o.Y, Dur: 0.6, Kind: 5, Col: col})
		}
		g.snd(sPlasma, x, y, e.Owner)
	case AbBlink:
		dx, dy := x-e.X, y-e.Y
		if d := math.Hypot(dx, dy); d > a.Range && d > 0 {
			x, y = e.X+dx/d*a.Range, e.Y+dy/d*a.Range
		}
		if !e.Flies() && !g.Map.Passable(int(x), int(y), e.IsShip()) {
			fx, fy, ok := g.Map.FreeNear(int(x), int(y), e.IsShip())
			if !ok {
				return false
			}
			x, y = float64(fx)+0.5, float64(fy)+0.5
		}
		g.FX = append(g.FX, &FX{X: e.X, Y: e.Y, Dur: 0.5, Kind: 5, Col: col})
		e.X, e.Y = x, y
		e.Path, e.Ord = nil, OIdle
		g.FX = append(g.FX, &FX{X: x, Y: y, Dur: 0.6, Kind: 5, Col: col})
		g.snd(sPlasma, x, y, e.Owner)
	case AbRecall:
		var ts []*Ent
		g.near(x, y, a.Radius+1, func(o *Ent) bool {
			if o.T == EUnit && !o.Dead && o.In == 0 && o.Owner == e.Owner && o.ID != e.ID && math.Hypot(o.X-x, o.Y-y) <= a.Radius {
				ts = append(ts, o)
			}
			return false
		})
		for i, o := range ts {
			ang := float64(i)*2.4 + 0.5
			d := 0.9 + 0.45*math.Sqrt(float64(i))
			nx, ny := e.X+math.Cos(ang)*d, e.Y+math.Sin(ang)*d
			if !o.Flies() && !g.Map.Passable(int(nx), int(ny), o.IsShip()) {
				if fx, fy, ok := g.Map.FreeNear(int(e.X), int(e.Y), o.IsShip()); ok {
					nx, ny = float64(fx)+0.5, float64(fy)+0.5
				}
			}
			g.FX = append(g.FX, &FX{X: o.X, Y: o.Y, Dur: 0.5, Kind: 5, Col: col})
			o.X, o.Y = nx, ny
			o.Path, o.Ord, o.Tgt = nil, OIdle, 0
			g.FX = append(g.FX, &FX{X: nx, Y: ny, Dur: 0.6, Kind: 5, Col: col})
		}
		g.abFXAdd(afxBeve, x, y, x, y, a.Radius, col, 0.6)
		g.snd(sPlasma, e.X, e.Y, e.Owner)
	case AbReveal:
		g.ab.reveals = append(g.ab.reveals, abReveal{Owner: e.Owner, X: x, Y: y, Rad: a.Radius, T1: g.Time + a.Dur})
		g.abFXAdd(afxBeve, x, y, x, y, a.Radius, col, 1.0)
		g.ab.detT = 0
		g.abMarkVisible(e.Owner, x, y, a.Radius)
		g.snd(sChime, x, y, e.Owner)
	case AbMorph:
		return g.abMorph(e, a, col)
	case AbCustom:
		fn := sfAbCustom[a.Key]
		return fn != nil && fn(g, e, a, x, y, t)
	default:
		return false
	}
	return true
}

func (g *Game) abEnemiesIn(p *Player, x, y, rad float64, only int, bld bool) []*Ent {
	var out []*Ent
	g.near(x, y, rad+2, func(o *Ent) bool {
		if o.Dead || o.In != 0 || o.Owner < 0 || !p.Enemy(o.Owner) {
			return false
		}
		switch o.T {
		case EUnit:
			if math.Hypot(o.X-x, o.Y-y) > rad+unitRadius(o)*0.5 || !abOnlyOK(only, o) || o.IsHerd() {
				return false
			}
		case EBuilding:
			if !bld || math.Hypot(o.CX()-x, o.CY()-y)-float64(o.fw())*0.35 > rad {
				return false
			}
		default:
			return false
		}
		out = append(out, o)
		return false
	})
	return out
}

func (g *Game) abHit(e *Ent, a *SFAbility, o *Ent, cx, cy float64) {
	if ith17Protected(g, o) {
		return
	}
	dmg := a.Dmg
	if a.Drain > 0 && o.Ab != nil && o.Ab.Energy > 0 {
		burn := math.Min(o.Ab.Energy, a.Drain)
		o.Ab.Energy -= burn
		dmg += burn * a.PerE
		if o.Ab.Energy <= 0 {
			o.Ab.Cloak = false
		}
	}
	if a.Drain > 0 && a.Kind == AbBlast && o.Shield > 0 {
		o.Shield = math.Max(0, o.Shield-a.Drain)
	}
	if o.T == EUnit {
		if a.Stun > 0 {
			o.StunT = math.Max(o.StunT, g.Time+a.Stun)
			o.Moving = false
		}
		if a.Spd != 0 || a.Mul != 0 || a.Taken != 0 {
			g.abMods(o, a)
		}
		if a.Push != 0 {
			g.abPush(o, cx, cy, a.Push, e)
		}
	}
	if dmg > 0 {
		g.abHurt(e.Owner, e.ID, o, dmg)
	}
	if o.T == EUnit && !o.Dead && a.Kind != AbBlast {
		g.abFXAdd(afxPulse, o.X, o.Y, o.X, o.Y, 0.5, abOrC(a.Col), 0.5)
	}
}

func abOrC(c RGB) RGB {
	if c == (RGB{}) {
		return hexc(0x80b0ff)
	}
	return c
}

func (g *Game) abMods(o *Ent, a *SFAbility) {
	if ith17Protected(g, o) {
		return
	}
	s := g.abSt(o)
	end := g.Time + math.Max(0.5, a.Dur)
	if a.Mul != 0 {
		s.AtkT, s.AtkMul = end, a.Mul
	}
	if a.Spd != 0 {
		s.SpdT, s.SpdMul = end, a.Spd
	}
	if a.Taken != 0 {
		s.TakenT, s.TakenMul = end, a.Taken
	}
}

func (g *Game) abPush(o *Ent, cx, cy, d float64, by *Ent) {
	dx, dy := o.X-cx, o.Y-cy
	if d < 0 && by != nil {
		dx, dy = by.X-o.X, by.Y-o.Y
		d = math.Min(-d, math.Max(0, math.Hypot(dx, dy)-1.0))
	}
	l := math.Hypot(dx, dy)
	if l < 0.01 {
		dx, dy, l = math.Cos(o.Dir+math.Pi), math.Sin(o.Dir+math.Pi), 1
	}
	dx, dy = dx/l, dy/l
	for s := 0.0; s < d; s += 0.25 {
		nx, ny := o.X+dx*0.25, o.Y+dy*0.25
		if !g.Map.In(int(nx), int(ny)) || !o.Flies() && !g.Map.Passable(int(nx), int(ny), o.IsShip()) {
			break
		}
		o.X, o.Y = nx, ny
	}
	o.Path = nil
}

func (g *Game) abHurt(owner, src int, t *Ent, dmg float64) {
	if t.Dead || t.Owner < 0 || t.St == nil || g.P[t.Owner].Eco.Invincible {
		return
	}
	dmg *= g.abTakenMul(t) * g.v17OtherOutgoing(src)
	actual := g.shieldAbsorb(t, dmg)
	t.HP -= actual
	g.v20CombatAfterDamage(src, t, actual)
	v21AfterDamage(g, src, t, actual)
	if t.HP <= 0 {
		g.kill(t, owner)
		return
	}
	if t.T == EUnit && t.Ord == OIdle && t.IsMilitary() && t.St.Atk > 0 {
		if a := g.E(src); a != nil && g.VisibleTo(g.P[t.Owner], a) {
			t.Ord, t.Tgt, t.AutoTgt = OAttack, a.ID, true
		}
	}
	if ai := g.P[t.Owner].AI; ai != nil {
		ai.notifyAttack(g, t, src)
	}
}

func (g *Game) abTakeOver(e, t *Ent, dur float64, col RGB) {
	if ith17Protected(g, t) || v20RosterControlImmune(t) {
		return
	}
	old := t.Owner
	if old == e.Owner {
		return
	}
	s := g.abSt(t)
	if dur > 0 {
		if s.CtrlT == 0 {
			s.CtrlFrom = old
		}
		s.CtrlT = g.Time + dur
	} else {
		s.CtrlT = 0
	}
	g.abSetOwner(t, e.Owner)
	g.FX = append(g.FX, &FX{X: t.X, Y: t.Y, Z: 1, Dur: 1.5, Kind: 2, Text: "정신 지배", Col: g.P[e.Owner].Color})
	if old == g.Human {
		g.msg("유닛이 정신 지배당했습니다!", hexc(0xff8080))
	}
	_ = col
}

func (g *Game) abSetOwner(t *Ent, to int) {
	if t.Owner != to {
		g.v21MobileLost(t)
	}
	if len(t.Inside) > 0 {
		g.eject(t, 0)
	}
	t.Owner = to
	t.St = entStats(g.P[to], t)
	t.St = v20CombatPermanentStats(g.P[to], t, t.St)
	t.HP = math.Min(t.HP, t.St.HP)
	t.Ord, t.Tgt, t.Path = OIdle, 0, nil
	t.Sel = false
	if t.Ab != nil {
		t.Ab.PKey = ""
	}
	for _, o := range g.Kuli {
		if !o.Dead && o.Tgt == t.ID && (o.Ord == OAttack || o.Ord == OConvert) && !g.P[o.Owner].Enemy(to) {
			o.Ord, o.Tgt, o.Path = OIdle, 0, nil
		}
	}
	g.dirty = true
}

func (g *Game) abUnitID(e *Ent, key string) int {
	if f := sfByKey[e.U.FacKey]; f != nil {
		if id := f.ID(key); id != 0 {
			return id
		}
	}
	if f := sfOf(g.P[e.Owner].Civ); f != nil {
		return f.ID(key)
	}
	return 0
}

func (g *Game) abMorph(e *Ent, a *SFAbility, col RGB) bool {
	uid := g.abUnitID(e, a.Unit)
	if uid == 0 {
		return false
	}
	x, y := e.X, e.Y
	hp := e.HP / math.Max(1, e.St.HP)
	sel := e.Sel
	if a.Count >= 2 {
		var best *Ent
		bd := 8.0
		for _, o := range g.Kuli {
			if o.Dead || o.T != EUnit || o.ID == e.ID || o.Owner != e.Owner || o.U.ID != e.U.ID || o.In != 0 || o.StunT > g.Time {
				continue
			}
			d := math.Hypot(o.X-e.X, o.Y-e.Y)
			if o.Sel == e.Sel {
				d -= 2
			}
			if d < bd {
				best, bd = o, d
			}
		}
		if best == nil {
			if e.Owner == g.Human {
				g.msg("합체할 짝이 곁에 없습니다.", hexc(0xff9070))
			}
			return false
		}
		x, y = (e.X+best.X)/2, (e.Y+best.Y)/2
		hp = (hp + best.HP/math.Max(1, best.St.HP)) / 2
		sel = sel || best.Sel
		g.FX = append(g.FX, &FX{X: best.X, Y: best.Y, Dur: 0.8, Kind: 5, Col: col})
		g.removeQuiet(best)
	}
	g.removeQuiet(e)
	n := g.SpawnUnit(e.Owner, uid, x, y)
	if n == nil {
		return true
	}
	n.HP = math.Max(1, n.St.HP*math.Min(1, hp+0.25))
	n.Dir, n.Sel = e.Dir, sel
	g.abFXAdd(afxBeve, x, y, x, y, 1.6, col, 0.9)
	g.FX = append(g.FX, &FX{X: x, Y: y, Dur: 1.0, Kind: 5, Col: col})
	g.snd(sPlasma, x, y, e.Owner)
	return true
}

func (g *Game) abFXAdd(kind int, x0, y0, x1, y1, rad float64, col RGB, dur float64) {
	if len(g.ab.fx) > 400 {
		return
	}
	g.ab.fx = append(g.ab.fx, abFX{Kind: kind, X0: x0, Y0: y0, X1: x1, Y1: y1, Z0: 0.5, Z1: 0.45, T0: g.Time, T1: g.Time + dur, Rad: rad, Col: col})
}

func (g *Game) updateAbilities(dt float64) {
	for _, e := range g.Kuli {
		if e.Dead || e.T != EUnit {
			continue
		}
		abs := abList(e)
		if len(abs) > 0 {
			s := g.abSt(e)
			if !v20CombatVefe(e) {
				s.Energy = math.Min(abEMax, s.Energy+abERegen*dt)
			}
			if s.Cloak && !g.g8FreeEnergyOf(e) {
				drain := 0.0
				for _, a := range abs {
					if a.Kind == AbCloak && a.Dur == 0 && !a.Passive {
						drain = a.Drain
					}
				}
				if s.Energy -= drain * dt; s.Energy <= 0 {
					s.Energy, s.Cloak = 0, false
					if e.Owner == g.Human {
						g.msg("에너지가 다해 은폐가 풀렸습니다.", hexc(0xff9070))
					}
				}
			}
			if s.PKey != "" {
				g.abPending(e, s)
			}
		}
		if s := e.Ab; s != nil && s.CtrlT > 0 && g.Time >= s.CtrlT {
			s.CtrlT = 0
			if s.CtrlFrom >= 0 && s.CtrlFrom < len(g.P) && !g.P[s.CtrlFrom].Defeated && s.CtrlFrom != e.Owner {
				g.abSetOwner(e, s.CtrlFrom)
				g.FX = append(g.FX, &FX{X: e.X, Y: e.Y, Dur: 0.6, Kind: 5, Col: g.P[e.Owner].Color})
			}
		}
	}

	w := &g.ab
	k := 0
	var seen map[string]map[int]bool
	if len(w.fields) > 1 {
		seen = map[string]map[int]bool{}
	}
	for _, f := range w.fields {
		if g.Time >= f.T1 {
			continue
		}
		w.fields[k] = f
		k++
		if v20RypOwnField(f) {
			continue
		}
		p := g.P[f.Owner]
		var hit []*Ent
		g.near(f.X, f.Y, f.Rad+1, func(o *Ent) bool {
			if o.T != EUnit || o.Dead || o.In != 0 || o.Owner < 0 || !p.Enemy(o.Owner) || o.IsHerd() || !v20CombatFieldAccept(f.Key, o) {
				return false
			}
			if math.Hypot(o.X-f.X, o.Y-f.Y) > f.Rad+unitRadius(o)*0.5 || !abOnlyOK(f.Only, o) {
				return false
			}
			if seen != nil {
				m := seen[f.Key]
				if m == nil {
					m = map[int]bool{}
					seen[f.Key] = m
				}
				if m[o.ID] {
					return false
				}
				m[o.ID] = true
			}
			hit = append(hit, o)
			return false
		})
		for _, o := range hit {
			if f.Spd < 1 {
				s := g.abSt(o)
				s.SpdT, s.SpdMul = math.Max(s.SpdT, g.Time+0.3), f.Spd
			}
			g.abHurt(f.Owner, f.Caster, o, f.DPS*dt)
		}
	}
	for i := k; i < len(w.fields); i++ {
		w.fields[i] = nil
	}
	w.fields = w.fields[:k]

	k = 0
	for _, r := range w.reveals {
		if g.Time < r.T1 {
			w.reveals[k] = r
			k++
		}
	}
	w.reveals = w.reveals[:k]
	k = 0
	for _, f := range w.fx {
		if g.Time < f.T1 {
			w.fx[k] = f
			k++
		}
	}
	w.fx = w.fx[:k]
	if g.Time >= w.detT {
		w.detT = g.Time + 0.25
		g.abRefreshDetect()
	}
	g.g9Update(dt)
}

func (s *AbState) cloaked(now float64) bool {
	return s != nil && (s.Cloak || s.HideT > now)
}

func abPassiveCloak(e *Ent) bool {
	for _, a := range abList(e) {
		if a.Kind == AbCloak && a.Passive {
			return true
		}
	}
	return false
}

func (g *Game) abIsHidden(e *Ent) bool {
	if hidden, handled := g.v17OtherHidden(e); handled {
		return hidden
	}
	if e.T != EUnit || e.Dead {
		return false
	}
	return e.Ab.cloaked(g.Time) || abPassiveCloak(e) || g.g9BurHidden(e)
}

func (g *Game) abHidden(p *Player, e *Ent) bool {
	if !g.ab.hidden || e.T != EUnit || e.Ab == nil || g.Allied(p.ID, e.Owner) || !g.abIsHidden(e) {
		return false
	}
	m := e.Ab.detBy
	if m == 0 {
		return true
	}
	for _, q := range g.P {
		if m&(1<<uint(q.ID)) != 0 && g.Allied(p.ID, q.ID) {
			return false
		}
	}
	return true
}

func abDetectR(e *Ent) float64 {
	if r := v201RosterDetectR(e); r > 0 {
		return r
	}
	if r := v17OtherDetectR(e); r > 0 {
		return r
	}
	switch e.T {
	case EUnit:
		if r, ok := sfRoleOf(e.U); ok && r == RDetector {
			return math.Min(11, math.Max(7, e.St.LOS))
		}
	case EBuilding:
		if e.Built && (e.BK == BTower || e.BK == BDefAir || e.BK == BCastle) {
			return g8BldDetectR(e)
		}
	}
	return 0
}

func (g *Game) abRefreshDetect() {
	var hid []*Ent
	for _, e := range g.Kuli {
		if e.T != EUnit || e.Dead {
			continue
		}
		if abPassiveCloak(e) {
			g.abSt(e)
		}
		if e.Ab != nil {
			e.Ab.detBy = 0
			if g.abIsHidden(e) {
				hid = append(hid, e)
			}
		}
	}
	g.ab.hidden = len(hid) > 0
	if !g.ab.hidden {
		return
	}
	type det struct {
		owner      int
		x, y, r    float64
		reveal     bool
		detectSelf bool
	}
	var ds []det
	for _, e := range g.Kuli {
		if e.Dead || e.Owner < 0 || e.In != 0 {
			continue
		}
		if r := abDetectR(e); r > 0 {
			ds = append(ds, det{owner: e.Owner, x: e.CX(), y: e.CY(), r: r})
		}
	}
	for _, rv := range g.ab.reveals {
		ds = append(ds, det{owner: rv.Owner, x: rv.X, y: rv.Y, r: rv.Rad, reveal: true})
	}
	for _, h := range hid {
		var m uint32
		for _, d := range ds {
			if d.owner < 32 && math.Hypot(h.X-d.x, h.Y-d.y) <= d.r {
				m |= 1 << uint(d.owner)
			}
		}
		h.Ab.detBy = m
	}
	for _, e := range g.Kuli {
		if e.Dead || e.Tgt == 0 || e.Owner < 0 || e.Ord != OAttack && e.Ord != OConvert {
			continue
		}
		if t := g.byID[e.Tgt]; t != nil && t.T == EUnit && t.Ab != nil && g.abHidden(g.P[e.Owner], t) {
			e.Ord, e.Tgt, e.Path = OIdle, 0, nil
		}
	}
}

func (g *Game) abVisibility() {
	for _, r := range g.ab.reveals {
		g.abMarkVisible(r.Owner, r.X, r.Y, r.Rad)
	}
}

func (g *Game) abMarkVisible(owner int, x, y, rad float64) {
	if owner < 0 || owner >= len(g.P) {
		return
	}
	ri := int(math.Ceil(rad))
	for _, q := range g.P {
		if q.Visible == nil || !(q.ID == owner || g.P[owner].Team != 0 && q.Team == g.P[owner].Team) {
			continue
		}
		for dy := -ri; dy <= ri; dy++ {
			for dx := -ri; dx <= ri; dx++ {
				if float64(dx*dx+dy*dy) > rad*rad+0.5 {
					continue
				}
				tx, ty := int(x)+dx, int(y)+dy
				if g.Map.In(tx, ty) {
					i := g.Map.I(tx, ty)
					q.Visible[i], q.Explored[i] = true, true
				}
			}
		}
	}
}

func (g *Game) abSpeedMul(e *Ent) float64 {
	m := 1.0
	if s := e.Ab; s != nil && s.SpdT > g.Time {
		m = s.SpdMul
	}
	if s := e.Ab; s != nil && s.Bur != burUp {
		m *= g.g9BurSpeed(e)
	}
	return m * v201RosterSpeedMul(g, e) * v201CombatDapinaMoveMul(g, e)
}

func (g *Game) abTakenMul(t *Ent) float64 {
	m := 1.0
	if g.v17OtherTaken(t) == 0 {
		return 0
	}
	if s := t.Ab; s != nil && s.TakenT > g.Time {
		m = s.TakenMul
	}
	if s := t.Ab; s != nil && s.Illu {
		m *= 2
	}
	return m * g.v17OtherTaken(t) * v20RosterTakenMul(g, t)
}

func (g *Game) abDmgMul(src int, t *Ent) float64 {
	m := g.abTakenMul(t) * g.v17OtherDamageMul(src, t) * v20RypDamageMul(g, src, t) * v20RosterDamageMul(g, src, t)
	a := g.byID[src]
	if a != nil && a.Ab != nil && a.Ab.AtkT > g.Time {
		m *= a.Ab.AtkMul
	}
	if a != nil && (a.Ab != nil && a.Ab.Illu || len(g.ab.g9.shrouds) > 0) {
		m *= g.g9DmgMul(a, t)
	}
	return m
}

func (g *Game) abAlpha(e *Ent) float64 {
	if (e.Ab != nil || abPassiveCloak(e)) && g.abIsHidden(e) {
		return 0.42
	}
	return 1
}
