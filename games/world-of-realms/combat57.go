package main

import "math"

func unitID57(e *Ent, ids ...int) bool {
	if e == nil || e.U == nil {
		return false
	}
	// a unit can also have one of these rules from a user mod (mods.go: abilities)
	return inInts(ids, e.U.ID) || modCarrier(e.U, ids)
}
func chargeUnit57(e *Ent) bool { return unitID57(e, 232, 534, 9278, 9279, 9280, 9281) }
func infantry57(e *Ent) bool {
	return e != nil && e.U != nil && e.U.Cat == "infantry"
}
func frontGuard57(e *Ent) bool {
	return unitID57(e, 2708, 2709) || unitID57(e, 1751, 1753) && e.ShieldMode57
}

func copyStats57(s *Stats) *Stats {
	c := *s
	c.Attacks = map[int]float64{}
	c.Armors = map[int]float64{}
	for k, v := range s.Attacks {
		c.Attacks[k] = v
	}
	for k, v := range s.Armors {
		c.Armors[k] = v
	}
	return &c
}
func (g *Game) allyNear57(e *Ent, r float64, pred func(*Ent) bool) bool {
	if e == nil || e.In != 0 {
		return false
	}
	found := false
	g.near(e.CX(), e.CY(), r+2, func(o *Ent) bool {
		if o.ID != e.ID && o.Alive() && o.In == 0 && g.Allied(e.Owner, o.Owner) && edgeDist(e, o) <= r && pred(o) {
			found = true
			return true
		}
		return false
	})
	return found
}
func (g *Game) attack57(e *Ent, s *Stats) *Stats {
	if e == nil || e.U == nil || e.In != 0 {
		return s
	}
	c := copyStats57(s)
	c.SourceUnit57 = e.U.ID
	bonus := 0.0
	if e.FearUntil57 > g.Time {
		applyMod(c, Mod{Stat: "atk", Val: .8, Mul: true})
	}
	if e.RallyUntil57 > g.Time {
		bonus += c.Atk * .1
	}
	if unitID57(e, 725, 726) {
		bonus += math.Min(float64(e.JaguarKills57), s.Atk*.3)
	}
	if infantry57(e) && g.allyNear57(e, 3, func(o *Ent) bool { return unitID57(o, 1811) }) {
		bonus += e.U.Atk * .1
	}
	if unitID57(e, 9270, 9271) {
		n := 1
		g.near(e.X, e.Y, 3, func(o *Ent) bool {
			if o.ID != e.ID && o.Alive() && o.In == 0 && unitID57(o, 9270, 9271) && g.Allied(o.Owner, e.Owner) && math.Hypot(o.X-e.X, o.Y-e.Y) <= 3 {
				n++
			}
			return n >= 3
		})
		if n >= 3 {
			bonus += s.Atk * .15
		}
	}
	if isRam(e) && g.allyNear57(e, 3, func(o *Ent) bool { return unitID57(o, 9276, 9277) }) {
		bonus += s.Atk * .15
	}
	if chargeUnit57(e) && !e.ChargeUsed57 {
		bonus += s.Atk * (abilP(e, "charge").Damage / 100) // 50%
	}
	if isGaema60(e.U) && !e.ChargeUsed57 {
		bonus += s.Atk * .2
	}
	if m := g.commandAttackMul(e); m != 1 {
		bonus += s.Atk * (m - 1) // 지휘 효과·지휘관 전사(commander_aura.go)
	}
	if bonus != 0 {
		applyMod(c, Mod{Stat: "atk", Val: bonus})
	}
	return c
}
func (g *Game) defence57(e *Ent) *Stats {
	if e == nil {
		return nil
	}
	s := e.St
	if s == nil {
		return nil
	}
	ma, pa := 0.0, 0.0
	if infantry57(e) {
		if g.allyNear57(e, 2, func(o *Ent) bool { return unitID57(o, 1790, 1792) }) {
			ma += 5
			pa += 5
		}
		if g.allyNear57(e, 3, func(o *Ent) bool { return unitID57(o, 1811) }) {
			ma += e.U.MA * .1
			pa += e.U.PA * .1
		}
	}
	if unitID57(e, 1751, 1753) && e.ShieldMode57 {
		ma += abilP(e, "shield-mode").Damage // 10
		pa += abilP(e, "shield-mode").Damage
	}
	if unitID57(e, 9294, 9295) && g.allyNear57(e, 2, func(o *Ent) bool {
		return o.T == EBuilding && o.BK == BCastle && o.Built || o.U != nil && o.U.Cat == "archer"
	}) {
		ma += 2
		pa += 2
	}
	if e.IsTrader() && g.allyNear57(e, 3, func(o *Ent) bool { return unitID57(o, 9296, 9297) }) {
		ma += 3
		pa += 3
	}
	if e.T == EBuilding && (e.BK == BCastle || e.BK == BTower) {
		for _, id := range e.Inside {
			if unitID57(g.E(id), 9274, 9275) {
				pa += 2
				break
			}
		}
	}
	if e.ArmorUntil57 > g.Time {
		ma -= math.Min(e.ArmorLoss57, math.Max(0, s.MA+ma+1))
		pa -= math.Min(e.ArmorLoss57, math.Max(0, s.PA+pa+1))
	}
	if ma == 0 && pa == 0 {
		return s
	}
	c := copyStats57(s)
	applyMod(c, Mod{Stat: "ma", Val: ma})
	applyMod(c, Mod{Stat: "pa", Val: pa})
	return c
}

// 투사체와 피격 순간의 방어를 분리한다. 날아간 투사체는 사수 사망 뒤에도 속성을 유지한다.
func (g *Game) damage57(src int, st, def *Stats, t *Ent) (*Stats, *Stats, float64) {
	uid := st.SourceUnit57
	if uid == 0 {
		if a := g.byID[src]; a != nil && a.U != nil {
			uid = a.U.ID
		}
	}
	att := GD.Units[uid]
	if (unitID57(t, 282, 556, sipahi57) && att != nil && att.Cat == "camel") || (unitID57(t, 282, 556) && inInts([]int{282, 556}, uid)) {
		st = copyStats57(st)
		delete(st.Attacks, 8)
		delete(st.Attacks, 30)
		delete(st.Attacks, 39)
	}
	if inInts([]int{9290, 9291}, uid) && infantry57(t) && t.U.MA <= 1 {
		st = copyStats57(st)
		applyMod(st, Mod{Stat: "atk", Val: 4})
	}
	f := 1.0
	if st.Projectile57 && t.T == EUnit {
		if t.U != nil && t.U.Cat == "archer" && g.allyNear57(t, 2, func(o *Ent) bool { return unitID57(o, 9282, 9283) }) {
			f = .75
		}
		if st.Projectile57 {
			ax, ay := st.SourceX57, st.SourceY57
			g.near(t.X, t.Y, 3.6, func(o *Ent) bool {
				if !unitID57(o, 2708, 2709) || !o.Alive() || o.In != 0 || !g.Allied(o.Owner, t.Owner) || o.ID == t.ID {
					return false
				}
				fx, fy := math.Cos(o.Dir), math.Sin(o.Dir)
				dx, dy := t.X-o.X, t.Y-o.Y
				behind := -(dx*fx + dy*fy)
				side := math.Abs(-dx*fy + dy*fx)
				if behind > 0 && behind <= 3 && side <= .7 && (ax-o.X)*fx+(ay-o.Y)*fy > 0 {
					f = math.Min(f, .5)
					return true
				}
				return false
			})
		}
	}
	if v := g.commandAuraValue(t, auraGuard); v > 0 {
		f *= 1 - v // 철벽 지휘(commander_aura.go)
	}
	return st, def, f
}

func (g *Game) hit57(a, t *Ent, owner, uid int) {
	if t == nil || t.Owner < 0 || owner < 0 || owner >= len(g.P) || !g.P[owner].Enemy(t.Owner) {
		return
	}
	if chargeUnit57(a) || a != nil && isGaema60(a.U) {
		a.ChargeUsed57 = true
	}
	if unitID57(a, 2586, 2587) {
		if a.GuardUntil57 <= g.Time {
			a.GuardHits57 = 0
		}
		a.GuardHits57 = min(6, a.GuardHits57+1)
		a.GuardUntil57 = g.Time + abilP(a, "battle-rhythm").Duration // 8
	}
	if t.T != EUnit {
		return
	}
	if unitID57(a, 1701, 1703) && !t.Dead {
		ab := abilP(a, "armor-break") // 1 per hit, 30 s
		if t.ArmorUntil57 <= g.Time {
			t.ArmorLoss57 = 0
		}
		t.ArmorLoss57 += ab.Damage
		t.ArmorUntil57 = g.Time + ab.Duration
	}
	if unitID57(t, 2562, 2564) {
		ab := abilP(t, "rally-cry") // radius 3, 8 s
		g.near(t.X, t.Y, ab.Radius, func(o *Ent) bool {
			if o.Alive() && o.In == 0 && o.T == EUnit && o.IsMilitary() && g.Allied(t.Owner, o.Owner) && math.Hypot(o.X-t.X, o.Y-t.Y) <= ab.Radius {
				o.RallyUntil57 = g.Time + ab.Duration
			}
			return false
		})
	}
	if t.Dead {
		if inInts([]int{2711, 2712}, uid) {
			for r := 0; r < 3; r++ {
				g.P[owner].Res[r]++
			}
		}
		if unitID57(a, 725, 726) && t.IsMilitary() {
			a.JaguarKills57++
		}
	}
}

func (g *Game) tick57(e *Ent, dt float64) {
	if e.In != 0 || e.Owner < 0 {
		return
	}
	g.commandRegen(e, dt) // 군수와 치료(commander_aura.go)
	if unitID57(e, sipahi57) && e.HP < e.St.HP && g.allyNear57(e, 2, func(o *Ent) bool { return unitID57(o, sipahi57) }) {
		e.HP = math.Min(e.St.HP, e.HP+.5*dt)
	}
	if unitID57(e, 755, 757, 886, 887) && e.FearNext57 <= g.Time {
		ab := abilP(e, "terror") // radius 1, 5 s, every 12 s
		hit := false
		g.near(e.X, e.Y, ab.Radius+.5, func(o *Ent) bool {
			if o.Alive() && o.In == 0 && o.T == EUnit && g.P[e.Owner].Enemy(o.Owner) && math.Hypot(o.X-e.X, o.Y-e.Y) <= ab.Radius && o.FearImmuneUntil57 <= g.Time {
				o.FearUntil57 = g.Time + ab.Duration
				o.FearImmuneUntil57 = g.Time + ab.Cooldown
				hit = true
			}
			return false
		})
		if hit {
			e.FearNext57 = g.Time + ab.Cooldown
		}
	}
}

func (g *Game) attackRate57(e *Ent) float64 {
	f := 1.0
	if e.RallyUntil57 > g.Time {
		f += .1
	}
	if unitID57(e, 2586, 2587) && e.GuardUntil57 > g.Time {
		f += float64(e.GuardHits57) * (abilP(e, "battle-rhythm").Damage / 100) // 5% per hit
	}
	if unitID57(e, 2586, 2587) {
		f = math.Min(f, 1.3)
	}
	return f + g.commandAuraValue(e, auraDrums) // 북소리 독전(commander_aura.go)
}

func (g *Game) speed57(e *Ent) float64 {
	if e.FearUntil57 > g.Time {
		return 0
	}
	f := 1.0
	if (unitID57(e, 9272, 9273, 9296, 9297)) && g.Map.In(int(e.X), int(e.Y)) && g.Map.At(int(e.X), int(e.Y)) == TSand {
		f *= 1.2
	}
	if chargeUnit57(e) && !e.ChargeUsed57 && (e.Ord == OAttack || e.Ord == OAttackMove) {
		if t := g.E(e.Tgt); t != nil && edgeDist(e, t) <= abilP(e, "charge").Range { // 2.5
			f *= 2.5
		}
	}
	return f * (1 + g.commandAuraValue(e, auraMarch)) // 신속 행군(commander_aura.go)
}

func (g *Game) switchShield57(e *Ent, defend bool) {
	if !unitID57(e, 1751, 1753) || e.Dead {
		return
	}
	e.ShieldMode57 = defend
	e.Cool = math.Max(e.Cool, abilP(e, "shield-mode").Cooldown) // 1.5
	if defend {
		e.Tgt = 0
		if e.Ord == OAttack || e.Ord == OAttackMove {
			e.Ord = OIdle
			e.Path = nil
		}
	}
}

// 방진을 포함한 모든 대형에서 방패 기병은 전방 전용 줄을 차지한다.
func placeFront57(units []*Ent, slots []fpt, fx, fy, sp float64) {
	front := math.Inf(-1)
	guards := []int{}
	for i, e := range units {
		front = math.Max(front, slots[i].X*fx+slots[i].Y*fy)
		if frontGuard57(e) {
			guards = append(guards, i)
		}
	}
	if len(guards) == 0 {
		return
	}
	var centre float64
	for _, p := range slots {
		centre += -p.X*fy + p.Y*fx
	}
	centre /= float64(len(slots))
	for j, i := range guards {
		r := centre + (float64(j)-float64(len(guards)-1)/2)*sp
		f := front + sp
		slots[i] = fpt{fx*f - fy*r, fy*f + fx*r}
	}
}
