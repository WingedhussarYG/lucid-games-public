package main

func (g *Game) v19RepairStartingWard(e *Ent) {
	if e.Dead || ith17Key(e) != "irk_still_totem" || e.Expire != 0 || ith17State(e, "_ith17_ward_ready") != 0 {
		return
	}
	f := sfOf(g.P[e.Owner].Civ)
	if f == nil || f.Key != "irkein" {
		return
	}
	ratio := 1.0
	if old := entStats(g.P[e.Owner], e); old.HP > 0 {
		ratio = clamp01(e.HP / old.HP)
	}
	e.U = GD.Units[f.Scout]
	e.Ab, e.V17Other = nil, nil
	e.St = entStats(g.P[e.Owner], e)
	e.HP, e.Shield = e.St.HP*ratio, e.St.Shield*ratio
	e.Ord, e.Path, e.Tgt, e.Moving = OIdle, nil, 0, false
	e.stuckT, e.Anim, e.AnimT = 0, 0, 0
}
