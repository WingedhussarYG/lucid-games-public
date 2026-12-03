package main

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func r24cGatePoint(g r24cGate, t float64) (float64, float64) {
	bend := .8 * math.Sin(t*.3+float64(g.X+g.Y)) * math.Min(1, math.Max(0, t-1.5)/4)
	return float64(g.X) + .5 + g.DX*t - g.DY*bend, float64(g.Y) + .5 + g.DY*t + g.DX*bend
}

const r24cGateRoadLen = 44

func r24cNearGateRoad(gates []r24cGate, x, y float64) bool {
	for _, g := range gates {
		if g.Kind == r24cGateAir {
			continue
		}
		clear := 1.4
		if g.Kind == r24cGateSea {
			clear = 2.6
		}
		for t := 0.0; t <= r24cGateRoadLen; t++ {
			px, py := r24cGatePoint(g, t)
			if math.Hypot(px-x, py-y) < clear {
				return true
			}
		}
	}
	return false
}

func r24cStrip(dst *ebiten.Image, p colonyProjection, g r24cGate, t0, t1, half float64, col RGB) {
	ax, ay := r24cGatePoint(g, t0)
	bx, by := r24cGatePoint(g, t1)
	l := math.Hypot(bx-ax, by-ay)
	if l < 1e-9 {
		return
	}
	nx, ny := -(by-ay)/l*half, (bx-ax)/l*half
	colonyWorldPolygon(dst, p, col, [2]float64{ax + nx, ay + ny}, [2]float64{bx + nx, by + ny}, [2]float64{bx - nx, by - ny}, [2]float64{ax - nx, ay - ny})
}

func (v *ColonyView) r24cDrawGateRoads(p colonyProjection, gates []r24cGate, qf *SFFaction, water RGB) {
	dst := v.ground
	for _, g := range gates {
		if g.Kind == r24cGateAir {
			continue
		}
		const step = .5
		if g.Kind == r24cGateSea {
			for t := .45; t < r24cGateRoadLen; t += step {
				r24cStrip(dst, p, g, t, t+step+.05, 1.55, water.Mix(hexc(0xd8d2a6), .45))
			}
			for t := .45; t < r24cGateRoadLen; t += step {
				r24cStrip(dst, p, g, t, t+step+.05, 1.25, water.Scale(.92+.1*fxHash(int(t*2), g.X, g.Y)))
			}
			for t := 1.5; t < r24cGateRoadLen; t += 3 {
				x, y := r24cGatePoint(g, t)
				sx, sy := p.project(x-g.DY*.9, y+g.DX*.9, 0)
				vector.FillCircle(dst, float32(sx), float32(sy), float32(math.Max(1, p.hx*.07)), color.NRGBA{236, 120, 70, 255}, true)
			}
			continue
		}
		edge, body, line := hexc(0x4b5d66), hexc(0x25343f), hexc(0xbed2c2)
		if qf != nil {
			stone := hexc(0x958d7a).Mix(qf.Pal.Main, .18)
			edge, body, line = stone.Scale(.5), stone.Scale(.78), stone.Scale(1.05)
		}
		for t := .45; t < r24cGateRoadLen; t += step {
			r24cStrip(dst, p, g, t, t+step+.05, .36, edge)
		}
		for t := .45; t < r24cGateRoadLen; t += step {
			r24cStrip(dst, p, g, t, t+step+.05, .27, body)
		}
		for t := .6; t < r24cGateRoadLen; t += 1.2 {
			r24cStrip(dst, p, g, t, t+.5, .028, line)
		}
	}
}

func r24cGateHint(dst *ebiten.Image, p colonyProjection, x, y int) {
	colonyDiamond(dst, p, float64(x), float64(y), color.NRGBA{240, 180, 70, 70})
	pts := [][2]float64{{.08, .08}, {.92, .08}, {.92, .92}, {.08, .92}}
	for i := range pts {
		ax, ay := p.project(float64(x)+pts[i][0], float64(y)+pts[i][1], 0)
		b := pts[(i+1)%4]
		bx, by := p.project(float64(x)+b[0], float64(y)+b[1], 0)
		vector.StrokeLine(dst, float32(ax), float32(ay), float32(bx), float32(by), 1.4, color.NRGBA{250, 200, 90, 230}, true)
	}
}

func r24cGateKindName(k int) string {
	return []string{"도로 진출입로", "항만 진출입로(해로)", "공중 항로(비행장)"}[clampi(k, 0, 2)]
}

func r24cLinkText(state int) string {
	switch state {
	case 0:
		return "교류 중"
	case 1:
		return "미연결"
	case 2:
		return "상대 쪽 미연결"
	}
	return "교류 불가"
}

func (gx *Galaxy) r24cGateState(p, r, gi int) (state, active int) {
	gates := gx.r24cGates(p, r)
	state = 3
	for _, to := range gates[gi].To {
		s := gx.r24cLinkState(r24cRef{p, r}, gi, to)
		if s == 0 {
			active++
		}
		state = min(state, s)
	}
	if !r24cGateOpen(gx.colonyCity(p, r), gates[gi]) {
		state = 1
	}
	return
}

func (a *App) r24cExchangePanel(dst *ebiten.Image, r rect, c *ColonyCity) {
	u, cu, gx := &a.ui, &a.colu, a.gx
	y := r.Y
	line := func(s string, size float64, col color.Color) bool {
		for _, l := range u.wrap(s, r.W, size) {
			if y > r.Y+r.H-16*u.Sc {
				return false
			}
			u.text(dst, l, r.X, y, size, col, alignLeft)
			y += (size + 5) * u.Sc
		}
		return true
	}
	u.textB(dst, fmt.Sprintf("%s 간 교류", gx.r24cRegionWord()), r.X, y, 17, colGold, alignLeft)
	y += 27 * u.Sc
	gates := gx.r24cGates(cu.P, cu.R)
	for gi, g := range gates {
		var names []string
		for i, to := range g.To {
			if i >= 3 {
				names = append(names, fmt.Sprintf("외 %d곳", len(g.To)-3))
				break
			}
			names = append(names, gx.r24cRegionName(to))
		}
		state, active := gx.r24cGateState(cu.P, cu.R, gi)
		flow := 0.0
		if c.Exch != nil && gi < len(c.Exch.Gate) {
			flow = c.Exch.Gate[gi]
		}
		col := color.Color(colGreen)
		status := fmt.Sprintf("%s(%d곳) · 이번 달 %.0f", r24cLinkText(state), active, flow)
		if state != 0 {
			col, status = colRed, r24cLinkText(state)
			if state == 1 && g.Kind == r24cGateAir {
				status = "미연결 — 도로에 연결된 우주 항구가 필요합니다"
			} else if state == 1 && g.Dock {
				status = "미연결 — 바다로 이어진 물가에 항구를 지으세요"
			} else if state == 1 {
				status = "미연결 — 주황색 가장자리 필지까지 도로를 이으세요"
			}
		}
		if !line(fmt.Sprintf("%s → %s", r24cGateKindName(g.Kind), strings.Join(names, ", ")), 13, colText) || !line(status, 12, col) {
			return
		}
		y += 3 * u.Sc
	}
	if len(gates) == 0 {
		line("이웃한 곳이 없어 진출입로가 없습니다.", 13, colTextDim)
	}
	y += 6 * u.Sc
	e := c.Exch
	if e == nil {
		e = &ColonyExchange{}
	}
	in, out := "", ""
	for k := 0; k < 4; k++ {
		in += fmt.Sprintf(" %s %.0f", r24cGoodsNames[k], e.In[k])
		out += fmt.Sprintf(" %s %.0f", r24cGoodsNames[k], e.Out[k])
	}
	if !line(fmt.Sprintf("월 반입:%s", in), 12, colText) || !line(fmt.Sprintf("월 반출:%s", out), 12, colText) ||
		!line(fmt.Sprintf("통근 유입 %.0f · 유출 %.0f / 이주 유입 %.0f · 유출 %.0f", e.CommuteIn, e.CommuteOut, e.MigrIn, e.MigrOut), 12, colText) {
		return
	}
	owner := gx.Planets[cu.P].Regions[cu.R].Owner
	if owner >= 0 {
		hops, partners, _, _ := gx.r24cTradeProfile(cu.P, owner)
		trade := []string{fmt.Sprintf("우주 항구 교역: 항로 %s · 동시 상대 %s", r24cHopText(hops), r24cPartnerText(partners))}
		if gx.isContinent() {
			trade = gx.r24tTradeLines(cu.P, cu.R, hops, partners)
		}
		for _, s := range trade {
			if !line(s, 12, colGold) {
				return
			}
		}
	}
	for _, l := range gx.r24cMods(cu.P, cu.R).Lines {
		if !line(l, 12, colGold) {
			return
		}
	}
	if gx.isContinent() {
		line("교역 수레는 교역소에서 도로를 따라 도로 진출입로로, 교역선은 항구에서 바다 진출입로로 나갑니다.", 11, colTextDim)
	}
	line("가장자리의 진출입로까지 도로를 이으면 같은 세력·교역 협정·동맹의 이웃과 남는 물자를 부족한 곳으로 보내고, 일자리가 남는 곳으로 통근·이주합니다. 잇지 않은 진출입로로는 교류하지 않습니다.", 11, colTextDim)
}

func (a *App) r24cGateLabels(dst *ebiten.Image, area rect, c *ColonyCity) {
	u, cu, gx := &a.ui, &a.colu, a.gx
	proj := colonyCameraProjection(c.Size, int(area.W), int(area.H), cu.Zoom, cu.PanX, cu.PanY)
	for gi, g := range gx.r24cGates(cu.P, cu.R) {
		if g.Kind == r24cGateAir || len(g.To) == 0 {
			continue
		}
		x, y := proj.project(float64(g.X)+.5+g.DX*.4, float64(g.Y)+.5+g.DY*.4, 0)
		x, y = area.X+x, area.Y+y-proj.hx*1.05
		if x < area.X+40*u.Sc || y < area.Y+4*u.Sc || x > area.X+area.W-40*u.Sc || y > area.Y+area.H-18*u.Sc {
			continue
		}
		name := gx.r24cRegionName(g.To[0])
		if g.Kind == r24cGateSea {
			name = fmt.Sprintf("해로 %d곳", len(g.To))
		}
		state, _ := gx.r24cGateState(cu.P, cu.R, gi)
		col := color.Color(colGreen)
		if state != 0 {
			col = colGold
		}
		u.textB(dst, fmt.Sprintf("%s · %s", name, r24cLinkText(state)), x, y, 11, col, alignCenter)
	}
}

func (a *App) r24cMapSummary(dst *ebiten.Image, x, y, w float64, p, r int) float64 {
	u, gx := &a.ui, a.gx
	owner := gx.Planets[p].Regions[r].Owner
	if owner < 0 {
		return y
	}
	hops, partners, _, _ := gx.r24cTradeProfile(p, owner)
	trade := []string{fmt.Sprintf("우주 항구 교역: 항로 %s · 동시 상대 %s", r24cHopText(hops), r24cPartnerText(partners))}
	if gx.isContinent() {
		trade = gx.r24tTradeLines(p, r, hops, partners)[:1]
		if gx.r24cCoastal(p, r) {
			trade = append(trade, fmt.Sprintf("항구 교역(교역선·해로): %s · 동시 상대 %s", r24cHopText(hops), r24cPartnerText(partners)))
		}
	}
	for _, s := range trade {
		u.text(dst, s, x, y, 12, colTextDim, alignLeft)
		y += 19 * u.Sc
	}
	for i, l := range gx.r24cMods(p, r).Lines {
		for j, part := range u.wrap(l, w, 11) {
			if i >= 3 || j >= 2 {
				break
			}
			u.text(dst, part, x, y, 11, colGold, alignLeft)
			y += 15 * u.Sc
		}
	}
	return y + 4*u.Sc
}

func (a *App) r24cGalaxyOverlay(dst *ebiten.Image) {
	gx, u := a.gx, &a.ui
	if gx == nil || gx.Colony == nil || gx.isContinent() {
		return
	}
	for _, it := range gx.r24cWideItems() {
		x, y, rad := a.gxPlanetPos(it.P)
		col := rgba(playerColors[gx.Fac[it.Owner].Color%8], 255)
		if !it.Done {
			col.A = 120
		}
		off := float64(it.Kind-cbSpaceCenter) * 15 * u.Sc
		u.textB(dst, r24cWideDefs[it.Kind].Mark, x-rad-12*u.Sc+off, y-rad-24*u.Sc, 12, col, alignCenter)
	}
	p := gx.SelP
	if p < 0 || p >= len(gx.Planets) {
		return
	}
	f := -1
	for _, g := range gx.Planets[p].Regions {
		if g.Owner == 0 || f < 0 && g.Owner > 0 {
			f = g.Owner
		}
		if g.Owner == 0 {
			break
		}
	}
	if f < 0 || gx.colonyPlanetCount(p, f, cbSpaceport) <= 0 {
		return
	}
	hops, partners, _, _ := gx.r24cTradeProfile(p, f)
	dist := gx.r24cHopMap(f, p)
	col := rgba(playerColors[gx.Fac[f].Color%8], 200)
	for i, pl := range gx.Planets {
		if dist[i] < 0 || dist[i] > hops {
			continue
		}
		x0, y0, rad := a.gxPlanetPos(i)
		for _, l := range pl.Lanes {
			if l > i && dist[l] >= 0 && dist[l] <= hops && abs(dist[l]-dist[i]) == 1 {
				x1, y1, _ := a.gxPlanetPos(l)
				vector.StrokeLine(dst, float32(x0), float32(y0), float32(x1), float32(y1), float32(3.5*u.Sc), col, true)
			}
		}
		if i != p {
			vector.StrokeCircle(dst, float32(x0), float32(y0), float32(rad+15*u.Sc), float32(1.6*u.Sc), col, true)
		}
	}
	mr := a.gxMapRect()
	u.textB(dst, fmt.Sprintf("%s 교역 범위: 항로 %s · 동시 상대 %s", gx.Planets[p].Name, r24cHopText(hops), r24cPartnerText(partners)), mr.X+8*u.Sc, mr.Y+mr.H-24*u.Sc, 13, rgba(playerColors[gx.Fac[f].Color%8].Mix(hexc(0xffffff), .55), 255), alignLeft)
}

func (a *App) r24cContinentOverlay(clip *ebiten.Image, pos func(cx, cy float64) (float64, float64), cellPx float64) {
	gx, u := a.gx, &a.ui
	if gx == nil || gx.Colony == nil || !gx.isContinent() {
		return
	}
	for _, it := range gx.r24cWideItems() {
		if !r24cMonument(it.Kind) {
			continue
		}
		g := gx.Continent.Regions[it.P]
		x, y := pos(g.X*continentWidth, g.Y*continentHeight)
		rad := r24cWideDefs[it.Kind].Range * cellPx
		pc := playerColors[gx.Fac[it.Owner].Color%8]
		if it.Done {
			vector.FillCircle(clip, float32(x), float32(y), float32(rad), rgba(pc, 26), true)
			vector.StrokeCircle(clip, float32(x), float32(y), float32(rad), float32(2*u.Sc), rgba(pc.Mix(hexc(0xffffff), .35), 210), true)
		} else {
			vector.StrokeCircle(clip, float32(x), float32(y), float32(rad), float32(1*u.Sc), rgba(pc, 90), true)
		}
		off := float64(it.Kind-cbMonFaction) * 15 * u.Sc
		vector.FillCircle(clip, float32(x-40*u.Sc+off), float32(y-18*u.Sc), float32(8*u.Sc), color.NRGBA{20, 18, 14, 220}, true)
		u.textB(clip, r24cWideDefs[it.Kind].Mark, x-40*u.Sc+off, y-25*u.Sc, 10, ternC(it.Done, colGold, colTextDim), alignCenter)
	}
}

func r24cForcePlace(c *ColonyCity, x, y, kind int, work float64) {
	n := colonyFootprint(kind)
	i := y*c.Size + x
	for yy := y; yy < y+n; yy++ {
		for xx := x; xx < x+n; xx++ {
			j := yy*c.Size + xx
			c.Terrain[j] = 0
			c.Tiles[j] = ColonyTile{Kind: cbPart, Level: 1, Anchor: i + 1}
		}
	}
	c.Tiles[i] = ColonyTile{Kind: kind, Level: 1, Work: work}

	for xx := min(x, 7+colonyPad); xx <= max(x+n, 13+colonyPad) && xx < c.Size; xx++ {
		if j := (y+n)*c.Size + xx; y+n < c.Size && c.Tiles[j].Kind == cbEmpty {
			c.Terrain[j] = 0
			c.Tiles[j] = ColonyTile{Kind: cbRoad, Level: 1}
		}
	}
	for yy := min(y+n, c.Size/2); yy <= max(y+n, c.Size/2) && yy < c.Size; yy++ {
		if j := yy*c.Size + 7 + colonyPad; c.Tiles[j].Kind == cbEmpty {
			c.Terrain[j] = 0
			c.Tiles[j] = ColonyTile{Kind: cbRoad, Level: 1}
		}
	}
	c.Revision++
	colonyConnect(c)
}

func (a *App) r24cShot(p, r int) {
	mode := os.Getenv("SHOT_R24C")
	gx := a.gx
	if mode == "" || gx == nil {
		return
	}
	c := gx.colonyCity(p, r)
	gx.Colony.Factions[0].Treasury = 90000
	gx.Colony.Factions[0].Tech = [3]int{3, 3, 3}
	switch mode {
	case "gate":
		for _, g := range gx.r24cGates(p, r) {
			for _, to := range g.To {
				if gx.Planets[to.P].Regions[to.R].Owner != 0 {
					gx.capture(to.P, to.R, 0)
				}
			}
		}
		for n := 0; n < 40; n++ {
			for _, q := range append([]r24cRef{{p, r}}, gx.r24cLandNeighbours(p, r)...) {
				colonyConnect(gx.colonyCity(q.P, q.R))
				gx.r24cAIGate(0, q.P, q.R)
			}
		}
		c.Food, c.Population = 480, 520
		for n := 0; n < 3; n++ {
			gx.colonyStep()
		}
		gx.Pending, gx.Over = nil, false
		a.colu.Tab = 5
	case "mega", "monument":
		kinds := r24cMegaKinds
		if gx.isContinent() {
			kinds = r24cMonumentKinds
		}
		spots := [][2]int{{2, 2}, {26, 2}, {2, 26}, {26, 26}, {14, 26}, {2, 14}, {27, 14}}
		if !gx.isContinent() {
			spots = [][2]int{{3, 4}, {25, 5}, {13, 25}}
		}
		for i, k := range kinds {
			work := 0.0
			if os.Getenv("SHOT_R24C_WORK") != "" && i == 0 {
				work = 5
			}
			r24cForcePlace(c, spots[i][0], spots[i][1], k, work)
		}
		c.Population = 900
		a.colu.Tab, a.colu.Category = 0, 4
	case "map":
		kinds := r24cMegaKinds[:2]
		if gx.isContinent() {
			kinds = r24cMonumentKinds[:4]
		}
		for i, k := range kinds {
			r24cForcePlace(c, 2+i%2*24, 2+i/2*24, k, float64(i/3)*4)
		}
		if gx.isContinent() {

			for q := range gx.Planets {
				if g := gx.Planets[q].Regions[0]; g.Owner > 0 && g.City != nil {
					r24cForcePlace(g.City, 1, 1, cbMonTree, 0)
					break
				}
			}
		}
		gx.SelP, gx.SelR = p, r
		a.scene = sGalaxy
	}
}
