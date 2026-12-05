package main

import "math"

func init() {
	sfAddUnits("kabilavanguard", func(f *SFFaction) {
		delete(f.NoBld, BHouse)
		if f.BldName == nil {
			f.BldName = map[BKind]string{}
		}
		if f.BldDesc == nil {
			f.BldDesc = map[BKind]string{}
		}
		if f.BldTune == nil {
			f.BldTune = map[BKind]func(d *BuildingData){}
		}
		f.BldName[BHouse] = "항목"
		f.BldDesc[BHouse] = ""
		f.BldTune[BHouse] = func(d *BuildingData) {
			d.Cost = Cost{W: 75}
			d.HP, d.Time, d.LOS = 400, 20, 7
		}
	})

}

func g8NoPopK(c *CivData, k BKind) bool {
	return k == BHouse && c != nil && c.SF != nil && c.SF.Key == "kabilavanguard"
}

func (a *AI) g8BiomatColonyAI(g *Game, p *Player, s *aiState) {
	if !sfBiomatFac(p) || s.tc == nil || p.Age < 1 || a.tick%45 != 17 || len(s.vils) < 16 {
		return
	}
	if len(s.bld[BHouse]) >= min(1+p.Age, 4) || !p.CanAfford(p.BldCost(BHouse)) {
		return
	}
	for _, b := range s.unbuilt {
		if b.BK == BHouse {
			return
		}
	}
	if ok, _ := g.CanBuildKind(p, BHouse); !ok {
		return
	}
	tx, ty := g.g8BiomatTarget(p, s)
	if b := a.place(g, p, BHouse, int(tx)-1, int(ty)-1, 0, 4, a.oneVil(s, tx, ty)); b != nil {
		s.unbuilt = append(s.unbuilt, b)
		s.bld[BHouse] = append(s.bld[BHouse], b)
	}
}

func (g *Game) g8BiomatTarget(p *Player, s *aiState) (float64, float64) {
	cx, cy := s.tc.CX(), s.tc.CY()
	n := float64(g.Map.W)
	tx, ty := n/2, n/2
	bd := math.Inf(1)
	for _, e := range g.Kuli {
		if e.Dead || e.T != ENature || (e.NK != NGold && e.NK != NStone) {
			continue
		}
		d := math.Hypot(e.X-cx, e.Y-cy)
		if d < biomatTC+4 || d > 45 || g.onBiomat(int(e.X), int(e.Y), 1) || !g.walkOK(p, int(e.X), int(e.Y), 1, 1) {
			continue
		}
		near := false
		for _, b := range s.bld[BHouse] {
			if math.Hypot(b.CX()-e.X, b.CY()-e.Y) < biomatTC {
				near = true
				break
			}
		}
		if !near && d < bd {
			tx, ty, bd = e.X, e.Y, d
		}
	}
	dx, dy := tx-cx, ty-cy
	l := math.Max(1, math.Hypot(dx, dy))
	r := math.Min(l, biomatTC+3+float64(len(s.bld[BHouse]))*2)
	return cx + dx/l*r, cy + dy/l*r
}
