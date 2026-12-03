package main

import "os"

func (a *App) r24tShot() {
	mode := os.Getenv("SHOT_R24T")
	gx := a.gx
	if mode == "" || gx == nil || !gx.isContinent() {
		return
	}
	w := gx.Continent
	sp, sq := -1, -1
	for i, t := range w.Terrain {
		for _, j := range t.Sea {
			if sp < 0 || len(w.Regions[i].Adj) > len(w.Regions[sp].Adj) && !gxHas(w.Regions[i].Adj, j) {
				sp, sq = i, j
			}
		}
	}
	if sp < 0 {
		return
	}
	mine := append([]int{sp, sq}, w.Regions[sp].Adj...)
	for _, q := range mine {
		if w.Regions[q].Owner != 0 {
			gx.capture(q, 0, 0)
		}
	}
	gx.Over, gx.Pending = false, nil
	f := &gx.Colony.Factions[0]
	f.Treasury, f.Tech = 1e6, [3]int{1, 1, 1}
	for n := 0; n < 50; n++ {
		for _, q := range mine {
			colonyConnect(gx.colonyCity(q, 0))
			gx.r24cAIGate(0, q, 0)
			gx.r24tAICity(0, q)
		}
	}
	for _, q := range []int{sp, sq} {
		gx.colonyAIBuild(0, q, 0, cbHarbor)
		c := gx.colonyCity(q, 0)
		for i := range c.Tiles {
			c.Tiles[i].Work = 0
		}
		colonyConnect(c)
	}
	c := gx.colonyCity(sp, 0)
	c.Food, c.Ore, c.Goods, c.Alloys = 900, 900, 900, 900
	for _, q := range mine[1:] {
		o := gx.colonyCity(q, 0)
		o.Food, o.Ore, o.Goods, o.Alloys = 0, 0, 0, 0
	}
	gx.colonyTrade()
	a.openColony(sp, 0)
	a.colu.Speed = 0
	a.colu.Zoom = colonyZoom(1)
	if mode == "tab" {
		a.colu.Tab = 5
	}
	if mode == "harbour" || mode == "cart" {

		kind := ternI(mode == "harbour", cbHarbor, cbSpaceport)
		for i, t := range c.Tiles {
			if t.Kind != kind {
				continue
			}
			z := 2.6
			pr := colonyProjectionFor(c.Size, 884, 555, 1)
			x, y := pr.project(float64(i%c.Size)+.5, float64(i/c.Size)+.5, 0)
			a.colu.Zoom, a.colu.PanX, a.colu.PanY = z, -(x-442)*z, -(y-277.5)*z
			break
		}
	}
}
