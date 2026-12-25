package main

func (g *Game) sfVolleyLaunch(e *Ent, su *SFUnit, i int, ox, oy, z float64, t *Ent, k int) {
	g.launch(e.Owner, e.ID, e.St, ox, oy, z, t, k, e.St.Blast)
	if su != nil && len(su.VolleyLook) > 0 {
		g.Proj[len(g.Proj)-1].Look = su.VolleyLook[i%len(su.VolleyLook)]
	}
}

func sfCheatSheetKeys() []string {
	var keys []string
	for i := range publicSummons {
		keys = append(keys, publicSummons[i].unit.Key)
	}
	return keys
}
