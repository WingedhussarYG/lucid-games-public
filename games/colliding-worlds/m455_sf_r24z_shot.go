package main

import "os"

func (a *App) r24zShotFrame() {
	sc := os.Getenv("SHOT_R24Z")
	if sc == "" || a.game == nil || shotFrames != 3 {
		return
	}
	g := a.game
	p := g.P[g.Human]
	f := sfByKey["kabilavanguard"]
	if f == nil {
		return
	}
	p.Age = 3
	p.Res = [4]float64{9000, 9000, 9000, 9000}
	x, y := g9ShotSite(g, p, 14, 10)
	spawn := func(key string, dx, dy float64) *Ent {
		e := g.SpawnUnit(p.ID, f.ID(key), x+dx, y+dy)
		if e != nil {
			e.Dir = 0.6
		}
		return e
	}
	a.r.CenterOn(x, y-0.8)
	switch sc {
	case "cocoon", "cocoonsel":
		morph := func(key, to string, dx, dy float64, warm int) *Ent {
			e := spawn(key, dx, dy)
			if e == nil {
				return nil
			}
			pre := "ith17_evolve_"
			if key == ith17Grub {
				pre = "ith17_grub_"
			}
			if ab := abFind(e, pre+to); ab != nil {
				ith17MorphStart(g, e, ab, false)
				if key == ith17Grub {
					e.Ab.Cool[ith17MorphDue] = g.Time + 17
					e.StunT = g.Time + 17
				}
			}
			for i := 0; i < warm; i++ {
				g.Update(0.05)
			}
			return e
		}

		morph("kvg_shalewing", "kvg_bombardwing", 3.4, -2.6, 60)
		morph("kvg_meranez", "kvg_dekudom", 0.4, -3.0, 60)
		morph("kvg_nabofez", "kvg_tomogeg", -3.0, -2.4, 40)
		morph("kvg_barbstrider", "kvg_luguri", 2.6, 1.2, 40)
		ribike := morph("kvg_ribike", "kvg_donoze", 0.6, 1.6, 20)
		morph("kvg_kavilastrider", "kvg_vigaboz", -1.2, 1.4, 20)
		morph("kvg_kavilastrider", "kvg_vigaboz", -1.9, 2.0, 30)
		morph(ith17Grub, "kvg_kavilastrider", -3.2, 1.0, 20)
		spawn("kvg_kavilastrider", -0.4, 2.8)
		spawn("kvg_vigaboz", 0.5, 2.9)
		spawn("kvg_shalewing", 4.6, -0.6)
		a.ui.hud.zoom = 1.6
		if sc == "cocoonsel" && ribike != nil {
			a.ui.hud.selectOnly(ribike)
		}
	case "tomogeg", "info":
		spawn("kvg_nabofez", -1.8, 0)
		ov := spawn("kvg_tomogeg", 1.8, 0)
		spawn("kvg_kavilastrider", 0, 1.6)
		a.ui.hud.zoom = 1.6
		if sc == "info" && ov != nil {
			a.ui.hud.selectOnly(ov)
		}
	}
}
