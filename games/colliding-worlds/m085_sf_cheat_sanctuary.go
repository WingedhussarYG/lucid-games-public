package main

import (
	"math"
	"sort"
	"strings"
)

func (g *Game) sfVolleyLaunch(e *Ent, su *SFUnit, i int, ox, oy, z float64, t *Ent, k int) {
	if su != nil && len(su.VolleyPts) > 0 {
		p := su.VolleyPts[i%len(su.VolleyPts)]
		sc := sfH * sfDisplaySize(su)
		s, c := math.Sincos(e.Dir)
		x, y := p[0]*sc, p[1]*sc
		ox, oy, z = e.X+x*c-y*s, e.Y+x*s+y*c, z+p[2]*sc
	}
	g.launch(e.Owner, e.ID, e.St, ox, oy, z, t, k, e.St.Blast)
	if su != nil && len(su.VolleyLook) > 0 {
		g.Proj[len(g.Proj)-1].Look = su.VolleyLook[i%len(su.VolleyLook)]
		g.hwacVolleyFX(e, su, i, t)
	}
}

func sfCheatSheetKeys() []string {
	keys := []string{"daybreak", "silverwing", "boundless", "starkingcit", "siriuscit", "firstlight", "azuredragon", "celestialsea", "starking", "astroforgeship", "abyssdev"}
	old := " " + strings.Join(keys, " ") + " "
	var more []string
	for k := range sfCheatUnits {
		if !strings.Contains(old, " "+k+" ") {
			more = append(more, k)
		}
	}
	sort.Strings(more)
	return append(keys, more...)
}

type sfXYZs = [][3]float64
