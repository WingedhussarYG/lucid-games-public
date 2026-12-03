package main

const (
	v19StratoResearch  = 79391
	v19SensorResearch  = 79392
	v19ScannerResearch = 79393
)

var v19BDACCapacities = map[string]int{
	"iloin_apc": 1, "iloin_hammerhead": 1, "iloin_behemoth": 1,
	"iloin_maka": 1, "iloin_timeza": 1, "ibrebel_reckoner": 2,
	"iloin_valo": 4, "ibrebel_redeemer": 2, "khv_hexapod": 3,
}

func init() {
	a := v17OtherAbility("v19_pulse_scan", "항목", "", AbReveal, AtSelf, 25, 0)
	a.Radius, a.Dur = 6, 10
	v17OtherAdd("iloin_momo", a)
	a = v17OtherAbility("v19_sensor_pod", "항목", "", AbReveal, AtGround, 30, 8)
	a.Radius, a.Dur, a.ReqTech = 6, 120, v19SensorResearch
	v17OtherAdd("iloin_momo", a)
	a = v17OtherAbility("v19_bosusas", "항목", "", AbBlink, AtGround, 60, 999)
	a.ReqTech = v19StratoResearch
	a.Desc = ""
	v17OtherAdd("iloin_nazegap", a)
	v17OtherAdd("iloin_zone", SFAbility{Key: "v19_scanner", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Passive: true, ReqTech: v19ScannerResearch, Desc: ""})
	v17OtherAdd("iloin_pobeta", SFAbility{Key: "v19_scanner", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Passive: true, Desc: ""})
	sfExtraUnits["iloin"] = append(sfExtraUnits["iloin"], func(f *SFFaction) {
		f.Techs = append(f.Techs,
			SFTech{ID: v19StratoResearch, Bld: BUniversity, Age: 3, Name: "항목", Cost: Cost{W: 200, G: 200}, Time: 60, Desc: ""},
			SFTech{ID: v19SensorResearch, Bld: BUniversity, Age: 2, Name: "항목", Cost: Cost{W: 100, G: 150}, Time: 40, Desc: ""},
			SFTech{ID: v19ScannerResearch, Bld: BBlacksmith, Age: 2, Name: "항목", Cost: Cost{W: 100, G: 100}, Time: 35, Desc: ""},
		)
	})
	for _, faction := range []string{"iloin", "ibrebel", "kabilareap"} {
		sfExtraUnits[faction] = append(sfExtraUnits[faction], func(f *SFFaction) {
			for _, u := range f.Units {
				if u.Key == "iloin_rig" {
					u.AA = 1
				}
				if n := v19BDACCapacities[u.Key]; n > 0 {
					old, key := u.Tune, u.Key
					u.Tune = func(d *UnitData) {
						if old != nil {
							old(d)
						}
						d.Garrison = n
						if key == "ibrebel_reckoner" {
							d.Atk, d.Attacks = 0, nil
						}
					}
				}
			}
		})
	}
	a = v17OtherAbility("v17_deploy", "항목", "", AbCustom, AtSelf, 2, 0)
	a.Desc = ""
	sc17Set("ibrebel_reckoner", a)
}

func v19BDACCapacity(e *Ent) int {
	n := v19BDACCapacities[v17OtherKey(e)]
	if n > 0 && v17OtherKey(e) == "ibrebel_reckoner" && e.V17Other != nil && e.V17Other.Deployed {
		n++
	}
	return n
}

func v19BDACEpic(e *Ent) bool {
	k := v17OtherKey(e)
	return k == "iloin_valo" || k == "ibrebel_redeemer" || k == "khv_hexapod"
}

func (g *Game) v19PassengerFire(e, carrier *Ent, dt float64) {
	if v19BDACCapacity(carrier) == 0 || carrier.StunT > g.Time || e.StunT > g.Time || g.S.Treaty > g.Time {
		return
	}
	if v17OtherKey(carrier) == "ibrebel_reckoner" && (carrier.V17Other == nil || !carrier.V17Other.Deployed) {
		return
	}
	if e.IsVillager() && v19BDACEpic(carrier) {
		carrier.HP = min(carrier.St.HP, carrier.HP+dt*3)
		return
	}
	if e.St.Atk <= 0 || e.St.Rng < 1.5 {
		return
	}
	e.Cool -= dt
	if e.Cool > 0 {
		return
	}
	if target := g.findEnemy(e, e.St.Rng); target != nil {
		g.fire(e, target)
		e.Cool = e.St.Reload
	}
}
