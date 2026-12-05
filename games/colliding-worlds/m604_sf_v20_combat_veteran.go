package main

import (
	"math"
	"strconv"
	"strings"
)

var v20ChampionShells = map[string]string{
	"irk_zavasef": "irk_legionnaire",
	"irk_dinaka":  "irk_ruvobe",
	"irk_nugeges": "irk_undying",
	"irk_mojo":    "irk_scout",
	"irk_pugazif": "irk_labudur",
	"irk_sanemev": "irk_carrier",
}

func init() {
	a := v20CombatAbility("v20_champion_ai", "항목", "항목", AbCustom, AtSelf, 0, 0)
	a.Passive = true
	a.Desc = ""
	v20CombatBind("irk_zavasef irk_dinaka irk_nugeges irk_mojo irk_pugazif irk_sanemev", a)
}

func v20CombatChampionHost(g *Game, owner int, champion string, x, y float64) *Ent {
	var host *Ent
	best := math.Inf(1)
	for _, o := range g.Kuli {
		if !o.Dead && o.Owner == owner && o.T == EBuilding {
			for _, q := range o.BQueue {
				if su := sfUnitByID[q.Unit]; su != nil && su.Key == champion {
					return nil
				}
			}
		}
		if o.Dead || o.Owner != owner || o.T != EUnit || o.Ab != nil && o.Ab.Illu {
			continue
		}
		if ith17Key(o) == champion {
			return nil
		}
		if o.In != 0 || o.Expire > 0 || o.StunT > g.Time {
			continue
		}
		if ith17Key(o) == v20ChampionShells[champion] && !o.Hero {
			if d := math.Hypot(o.X-x, o.Y-y); d < best {
				host, best = o, d
			}
		}
	}
	return host
}

func v20CombatChampionTransfer(g *Game, host *Ent, champion string, previous *Ent) {
	su := sfByKey["irkein"].byKey[champion]
	ratio := host.HP / math.Max(1, host.St.HP)
	shield := 1.0
	if host.St.Shield > 0 {
		shield = host.Shield / host.St.Shield
	}
	host.U, host.Hero = su.U, true
	host.St = entStats(g.P[host.Owner], host)
	host.HP, host.Shield = host.St.HP*ratio, host.St.Shield*shield
	s := ith17St(g, host)
	if previous != nil {
		host.Sel = host.Sel || previous.Sel
		if previous.Ab != nil {
			for _, a := range abList(host) {
				if due := previous.Ab.Cool[a.Key]; due > g.Time {
					s.Cool[a.Key] = due
				}
			}
		}
	}
	s.Cool["_v20_avenging_end"] = g.Time + 10
	g.abMods(host, &SFAbility{Dur: 10, Spd: 1.25})
	host.Ord, host.Path, host.Tgt = OIdle, nil, 0
	g.abFXAdd(afxPulse, host.X, host.Y, host.X, host.Y, 1.5, abcGold, 1)
	g.dirty = true
	g.updatePop()
}

func v20CombatChampionDeath(g *Game, e *Ent) {
	key := ith17Key(e)
	if v20ChampionShells[key] == "" || e.Owner < 0 || e.Ab != nil && e.Ab.Illu {
		return
	}
	if host := v20CombatChampionHost(g, e.Owner, key, e.X, e.Y); host != nil {
		v20CombatChampionTransfer(g, host, key, e)
		return
	}
	var carrier *Ent
	for _, o := range g.Kuli {
		if o.Dead || o.Owner != e.Owner || o == e || o.Expire > 0 || o.In != 0 || o.Ab != nil && o.Ab.Illu {
			continue
		}
		if ith17Key(o) == key {
			return
		}
		if carrier == nil || o.T == EBuilding && carrier.T != EBuilding {
			carrier = o
		}
	}
	if carrier != nil {
		ith17St(g, carrier).Cool["_v20_ai_pending_"+strconv.Itoa(e.Owner)+"_"+strconv.Itoa(e.U.ID)] = g.Time + 2
	}
}

func v20CombatMasedeQueues(g *Game) {
	for _, carrier := range g.Kuli {
		if carrier.Dead || carrier.Owner < 0 || carrier.Ab == nil {
			continue
		}
		for k, due := range carrier.Ab.Cool {
			if !strings.HasPrefix(k, "_v20_ai_pending_") || due > g.Time {
				continue
			}
			owner, id, ok := v20CombatPendingAI(k)
			if !ok || owner < 0 || owner >= len(g.P) || sfUnitByID[id] == nil {
				delete(carrier.Ab.Cool, k)
				continue
			}
			if carrier.Owner != owner {
				v20CombatRehomeAI(g, carrier, owner, k, due)
				delete(carrier.Ab.Cool, k)
				continue
			}
			champion := sfUnitByID[id].Key
			if host := v20CombatChampionHost(g, owner, champion, carrier.X, carrier.Y); host != nil {
				v20CombatChampionTransfer(g, host, champion, nil)
				delete(carrier.Ab.Cool, k)
			}
		}
	}
}

func v20CombatChampionMemory(g *Game, dead *Ent) {
	if dead.Owner < 0 || dead.Ab == nil {
		return
	}
	for k, due := range dead.Ab.Cool {
		if !strings.HasPrefix(k, "_v20_ai_pending_") {
			continue
		}
		owner, _, ok := v20CombatPendingAI(k)
		if ok {
			v20CombatRehomeAI(g, dead, owner, k, due)
		}
	}
}

func v20CombatPendingAI(key string) (owner, id int, ok bool) {
	parts := strings.Split(strings.TrimPrefix(key, "_v20_ai_pending_"), "_")
	if len(parts) != 2 {
		return 0, 0, false
	}
	owner, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, false
	}
	id, err = strconv.Atoi(parts[1])
	return owner, id, err == nil
}

func v20CombatRehomeAI(g *Game, old *Ent, owner int, key string, due float64) {
	var carrier *Ent
	for _, o := range g.Kuli {
		if !o.Dead && o.Owner == owner && o != old && o.Expire <= 0 && o.In == 0 && (o.Ab == nil || !o.Ab.Illu) {
			if carrier == nil || o.T == EBuilding && carrier.T != EBuilding {
				carrier = o
			}
		}
	}
	if carrier != nil {
		ith17St(g, carrier).Cool[key] = due
	}
}
