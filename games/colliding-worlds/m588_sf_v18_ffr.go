package main

import "math"

func init() {
	a := v17OtherAbility("v18_predatory_leap", "항목", "", AbBlink, AtGround, 25, 7)
	v17OtherAdd("hxf_pefele", a)
	a = v17OtherAbility("v17_ram", "항목", "", AbCustom, AtEnemy, 25, 6)
	a.Dmg, a.Stun = 100, 2
	v17OtherAdd("hxf_ghost", a)
	a = v17OtherAbility("sesazum", "항목", "", AbBuff, AtSelf, 25, 0)
	a.Radius, a.Dur, a.Taken = 4, 15, .6
	a.Desc = ""
	v17OtherAdd("hxf_engineer", a)
	a = v17OtherAbility("v17_deploy", "항목", "", AbCustom, AtSelf, 2, 0)
	a.Desc = ""
	v17OtherAdd("hxf_gofegak", a)
	sfExtraUnits["exilefleet"] = append(sfExtraUnits["exilefleet"], func(f *SFFaction) {
		for _, u := range f.Units {
			if u.Key == "hxf_gofegak" {
				u.AA = 1
			}
			if u.Key == "hxf_engineer" {
				u.Fly, u.Hover = true, false
				u.Bld = BAirbase
			}
		}
	})
}

func v18GofegakLanded(e *Ent) bool {
	return e != nil && e.V17Other != nil && e.V17Other.Deployed && v17OtherKey(e) == "hxf_gofegak"
}

func v18CanLand(g *Game, e *Ent) bool {
	r := math.Max(.2, e.U.Radius)
	for y := int(math.Floor(e.Y - r)); y <= int(math.Floor(e.Y+r)); y++ {
		for x := int(math.Floor(e.X - r)); x <= int(math.Floor(e.X+r)); x++ {
			if !g.Map.In(x, y) {
				return false
			}
			i := g.Map.I(x, y)
			if g.Map.T[i] == TWater || g.Map.Occ[i] != 0 || g.Map.ff != nil && g.Map.ff[i] != 0 {
				return false
			}
		}
	}
	return true
}
