package main

import (
	"image/color"
	"math"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const colonySpriteLimit = 96
const colonySpriteScale = 2.0

const colonyEffectLimit = 32

type colonySpriteKey struct {
	civ, env                    string
	color, kind, level, variant int
}
type colonyCachedSprite struct {
	sprite *Sprite
	used   uint64
}
type colonyGroundKey struct {
	city                                    *ColonyCity
	env, civ                                string
	revision, width, height, traffic, owner int
}
type colonyRoadEdge struct{ x0, y0, x1, y1 float64 }
type colonyDrawItem struct {
	x, y, depth                float64
	kind, level, variant, tile int
}

type ColonyView struct {
	frame, ground *ebiten.Image
	groundKey     colonyGroundKey
	sprites       map[colonySpriteKey]colonyCachedSprite
	serial        uint64
	edges         []colonyRoadEdge
	items         []colonyDrawItem
	HoverSize     int
}

func (v *ColonyView) Reset() {
	if v.frame != nil {
		v.frame.Deallocate()
	}
	if v.ground != nil {
		v.ground.Deallocate()
	}
	for _, s := range v.sprites {
		s.sprite.Img.Deallocate()
	}
	*v = ColonyView{}
}

type colonyProjection struct {
	hx, hy, ox, oy float64
	n              int
}

func (p colonyProjection) project(x, y, z float64) (float64, float64) {
	return p.ox + (x-y)*p.hx, p.oy + (x+y)*p.hy - z*isoZ*p.hx/isoHX
}

func (p colonyProjection) pick(x, y float64) (int, int) {
	a, b := (x-p.ox)/p.hx, (y-p.oy)/p.hy
	ix, iy := int(math.Floor((a+b)*.5)), int(math.Floor((b-a)*.5))
	if ix < 0 || iy < 0 || ix >= p.n || iy >= p.n {
		return -1, -1
	}
	return ix, iy
}

func colonyPolygon(dst *ebiten.Image, c color.Color, points ...[2]float64) {
	if len(points) < 3 {
		return
	}
	var path vector.Path
	path.MoveTo(float32(points[0][0]), float32(points[0][1]))
	for _, p := range points[1:] {
		path.LineTo(float32(p[0]), float32(p[1]))
	}
	path.Close()
	vector.FillPath(dst, &path, nil, &vector.DrawPathOptions{ColorScale: colorScaleOf(color.NRGBAModel.Convert(c).(color.NRGBA))})
}

func colonyDiamond(dst *ebiten.Image, p colonyProjection, x, y float64, c color.Color) {
	x0, y0 := p.project(x, y, 0)
	x1, y1 := p.project(x+1, y, 0)
	x2, y2 := p.project(x+1, y+1, 0)
	x3, y3 := p.project(x, y+1, 0)
	colonyPolygon(dst, c, [2]float64{x0, y0}, [2]float64{x1, y1}, [2]float64{x2, y2}, [2]float64{x3, y3})
}

func colonyCityTile(c *ColonyCity, x, y int) ColonyTile {
	if x < 0 || y < 0 || x >= c.Size || y >= c.Size || y*c.Size+x >= len(c.Tiles) {
		return ColonyTile{}
	}
	return c.Tiles[y*c.Size+x]
}

func (v *ColonyView) sprite(key colonySpriteKey, civ *CivData, pc RGB) *Sprite {
	if v.sprites == nil {
		v.sprites = make(map[colonySpriteKey]colonyCachedSprite)
	}
	if s, ok := v.sprites[key]; ok {
		s.used = v.serial
		v.sprites[key] = s
		return s.sprite
	}
	if len(v.sprites) >= colonySpriteLimit {
		var old colonySpriteKey
		age := ^uint64(0)
		for k, s := range v.sprites {
			if s.used < age {
				old, age = k, s.used
			}
		}
		v.sprites[old].sprite.Img.Deallocate()
		delete(v.sprites, old)
	}
	var mesh *Mesh
	switch key.kind {
	case -5, -6, -7, -8:
		mesh = colonySceneryMesh(key.env, key.kind, key.variant)
	case -1:
		p := colonyModelPlanet(civ, key.env)
		mesh = colonyFitMesh(sfPlantMesh(p.Plant, p.PlantA, p.PlantB, key.variant), .33, .48)
	case -2:
		p := colonyModelPlanet(civ, key.env)
		mesh = colonyFitMesh(sfOreMesh(p.Ore, key.variant), .69, .3)
	case -3, -4:
		mesh = colonyTrafficMesh(civ, pc, key.kind == -4, key.variant)
	case -9, -10:
		mesh = r24cGateMesh(civ, pc, key.kind == -10, key.variant)
	case -11, -12:
		mesh = r24tTradeMesh(civ, pc, key.kind == -12, key.variant)
	default:
		mesh = colonyBuildingMesh(civ, pc, key.env, key.kind, key.level)
	}
	s := RenderMesh(mesh, colonySpriteScale, true, .23)
	v.sprites[key] = colonyCachedSprite{s, v.serial}
	return s
}

func (v *ColonyView) drawGround(gx *Galaxy, pi, ri int, c *ColonyCity, p colonyProjection, civ *CivData) {
	dst := v.ground
	qf := qfCityFaction(civ)
	base := hexc(0x4a6a66)
	water := hexc(0x285367)
	soil := hexc(0x495e57)
	if planet := sfPlanetByKey[gx.Planets[pi].Env]; planet != nil {
		base, water, soil = planet.Pal[0][0], planet.Water[0], planet.Pal[2][0]
	}
	gates := gx.r24cGates(pi, ri)
	v.drawLandscape(gx.Planets[pi].Env, pi*31+ri, p, gates, func() { v.r24cDrawGateRoads(p, gates, qf, water) })
	n := c.Size
	v.edges = v.edges[:0]
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			i := y*n + x
			tile := colonyCityTile(c, x, y)
			land := base.Mix(soil, .2+.15*fxHash(x, y, pi)).Scale(.86 + .14*fxHash(x, y, ri+7))
			terrain := uint8(0)
			if i < len(c.Terrain) {
				terrain = c.Terrain[i]
			}
			if terrain == 1 {
				land = water.Scale(.78 + .2*fxHash(x, y, 2))
			}
			if terrain == 2 {
				land = soil.Mix(hexc(0x82959d), .32)
			}
			if tile.Kind != cbEmpty && tile.Kind != cbRoad {
				land = land.Mix(hexc(0x3a484d), .45)
			}
			colonyDiamond(dst, p, float64(x), float64(y), rgba(land, 255))
			sx, sy := p.project(float64(x), float64(y), 0)
			vector.StrokeLine(dst, float32(sx), float32(sy), float32(sx+p.hx), float32(sy+p.hy), .5, color.NRGBA{180, 217, 222, 20}, false)
			vector.StrokeLine(dst, float32(sx), float32(sy), float32(sx-p.hx), float32(sy+p.hy), .5, color.NRGBA{10, 26, 31, 45}, false)
			cx, cy := p.project(float64(x)+.5, float64(y)+.5, 0)
			if terrain == 1 && tile.Kind == cbEmpty {
				vector.StrokeLine(dst, float32(cx-p.hx*.23), float32(cy), float32(cx+p.hx*.23), float32(cy), .6, color.NRGBA{136, 205, 215, 70}, false)
			}
			if tile.Kind != cbRoad {
				if tile.Kind == cbEmpty && r24cGateTile(c, x, y) {
					r24cGateHint(dst, p, x, y)
				}
				continue
			}
			road := hexc(0x25343f)
			if c.Traffic > 75 {
				road = road.Mix(hexc(0x70513a), .25)
			}
			if qf != nil {
				qfCityStoneRoad(dst, p, x, y, qf)
			} else {
				colonyDiamond(dst, p, float64(x), float64(y), rgba(road, 255))
			}
			for _, dd := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if colonyCityTile(c, x+dd[0], y+dd[1]).Kind != cbRoad {
					continue
				}
				ex, ey := p.project(float64(x)+.5+float64(dd[0])*.52, float64(y)+.5+float64(dd[1])*.52, 0)
				if qf == nil {
					vector.StrokeLine(dst, float32(cx), float32(cy), float32(ex), float32(ey), float32(math.Max(2, p.hy*.36)), color.NRGBA{75, 93, 102, 255}, false)
					vector.StrokeLine(dst, float32(cx), float32(cy), float32((cx+ex)*.5), float32((cy+ey)*.5), .65, color.NRGBA{190, 210, 194, 150}, false)
				}
				if dd[0] > 0 || dd[1] > 0 {
					v.edges = append(v.edges, colonyRoadEdge{float64(x) + .5, float64(y) + .5, float64(x+dd[0]) + .5, float64(y+dd[1]) + .5})
				}
			}
		}
	}
}

func colonyTrafficCount(c *ColonyCity, roads int) int {
	if roads == 0 || c.Population < 1 {
		return 0
	}
	return min(20, min(roads, 3+int(c.Population/140)+int(c.Traffic/12)))
}

func (v *ColonyView) Draw(dst *ebiten.Image, gx *Galaxy, pi, ri int, area rect, mouseX, mouseY, zoom, panX, panY, clock float64) (int, int) {
	if gx == nil || pi < 0 || pi >= len(gx.Planets) || ri < 0 || ri >= len(gx.Planets[pi].Regions) || area.W < 4 || area.H < 4 {
		return -1, -1
	}
	c := gx.Planets[pi].Regions[ri].City
	if c == nil || c.Size < 1 || c.Size > colonySide || len(c.Tiles) < c.Size*c.Size {
		return -1, -1
	}
	w, h := int(area.W), int(area.H)
	if v.frame == nil || v.frame.Bounds().Dx() != w || v.frame.Bounds().Dy() != h {
		if v.frame != nil {
			v.frame.Deallocate()
			v.ground.Deallocate()
		}
		v.frame, v.ground = ebiten.NewImage(w, h), ebiten.NewImage(w, h)
		v.groundKey = colonyGroundKey{}
	}
	v.serial++
	owner := gx.Planets[pi].Regions[ri].Owner
	if owner < 0 || owner >= len(gx.Fac) {
		owner = 0
	}
	civ := GD.CivByKey[gx.Fac[owner].Civ]
	if civ == nil {
		return -1, -1
	}
	col := gx.Fac[owner].Color % len(playerColors)
	pc := playerColors[col]
	zoom = colonyZoom(zoom)
	panX, panY = colonyPan(w, h, zoom, panX, panY)
	proj := colonyCameraProjection(c.Size, w, h, zoom, panX, panY)
	qf := qfCityFaction(civ)
	key := colonyGroundKey{c, gx.Planets[pi].Env, civ.Key, c.Revision, w, h, int(c.Traffic / 25), owner}
	if v.groundKey != key {
		v.drawGround(gx, pi, ri, c, colonyProjectionFor(c.Size, w, h, 1), civ)
		v.groundKey = key
	}
	v.frame.Clear()
	groundOptions := &ebiten.DrawImageOptions{}
	groundOptions.GeoM.Scale(zoom, zoom)
	groundOptions.GeoM.Translate(float64(w)*(1-zoom)/2+panX, float64(h)*(1-zoom)/2+panY)
	groundOptions.Filter = ebiten.FilterLinear
	v.frame.DrawImage(v.ground, groundOptions)
	mx, my := mouseX-area.X, mouseY-area.Y
	hx, hy := -1, -1
	if mx >= 0 && my >= 0 && mx < area.W && my < area.H {
		hx, hy = proj.pick(mx, my)
	}
	if hx >= 0 {
		for dy := 0; dy < max(1, v.HoverSize); dy++ {
			for dx := 0; dx < max(1, v.HoverSize); dx++ {
				if hx+dx < c.Size && hy+dy < c.Size {
					colonyDiamond(v.frame, proj, float64(hx+dx), float64(hy+dy), color.NRGBA{116, 236, 220, 65})
				}
			}
		}
	}
	v.items = v.items[:0]
	for y := 0; y < c.Size; y++ {
		for x := 0; x < c.Size; x++ {
			i := y*c.Size + x
			t := c.Tiles[i]
			kind := t.Kind
			if kind == cbEmpty {
				if i < len(c.Terrain) && c.Terrain[i] == 2 {
					kind = -2
				} else if i < len(c.Terrain) && c.Terrain[i] == 0 && fxHash(x, y, pi+3) > .91 {
					kind = -1
				} else {
					continue
				}
			}
			if kind == cbRoad || kind == cbPart {
				continue
			}
			if size := float64(colonyFootprint(kind)); size > 1 {

				v.items = append(v.items, colonyDrawItem{float64(x) + size/2, float64(y) + size/2, float64(x+y) + size, kind, 1, 0, i})
				continue
			}
			v.items = append(v.items, colonyDrawItem{float64(x) + .5, float64(y) + .5, float64(x+y) + 1, kind, max(1, t.Level), (x + y) % 3, i})
		}
	}
	for i := 0; i < colonyTrafficCount(c, len(v.edges)); i++ {
		e := v.edges[(i*17+ri*3)%len(v.edges)]
		t := math.Mod(clock*(.18-math.Min(.1, c.Traffic*.001))+float64(i)*.618, 1)
		dir := 0
		if e.y1 != e.y0 {
			dir = 1
		}
		if i%2 == 1 {
			t = 1 - t
			dir += 2
		}
		x, y := e.x0+(e.x1-e.x0)*t, e.y0+(e.y1-e.y0)*t
		v.items = append(v.items, colonyDrawItem{x, y, x + y + .02, -3, 1, dir, -1})
	}
	gates := gx.r24cGates(pi, ri)
	for gi, g := range gates {
		if g.Kind == r24cGateAir {
			continue
		}

		x, y := float64(g.X)+.5+g.DX*.85, float64(g.Y)+.5+g.DY*.85
		variant := 0
		if math.Abs(g.DY) > math.Abs(g.DX) {
			variant = 1
		}
		if qf != nil {
			variant += 2
		}
		v.items = append(v.items, colonyDrawItem{x, y, x + y, -9 - g.Kind, 1, variant, -2 - gi})
	}
	v.items = gx.r24tTradeItems(v.items, pi, ri, c, clock)
	sort.Slice(v.items, func(i, j int) bool { return v.items[i].depth < v.items[j].depth })
	scale := proj.hx / (isoHX * colonySpriteScale)
	effects := 0
	for _, it := range v.items {
		sk := colonySpriteKey{civ.Key, gx.Planets[pi].Env, col, it.kind, it.level, it.variant}
		if it.kind >= cbHome {
			sk.variant = 0
		}
		s := v.sprite(sk, civ, pc)
		x, y := proj.project(it.x, it.y, 0)
		op := &ebiten.DrawImageOptions{}
		scaleY := scale
		if it.tile >= 0 && it.kind >= cbHome {
			t := c.Tiles[it.tile]
			if t.Work > 0 {
				scaleY *= .28 + .72*(1-math.Min(1, t.Work/colonyBuildMonths(t.Kind)))
				op.ColorScale.Scale(.55, .66, .67, .72)
			}
			if t.Damage > .05 {
				q := float32(1 - math.Min(.5, t.Damage*.6))
				op.ColorScale.Scale(q, q, q, 1)
			}
			if len(c.Connected) == len(c.Tiles) && !c.Connected[it.tile] {
				op.ColorScale.Scale(.68, .68, .72, 1)
			}
		}
		op.GeoM.Scale(scale, scaleY)
		op.GeoM.Translate(x-s.AX*scale, y-s.AY*scaleY)
		op.Filter = ebiten.FilterLinear
		v.frame.DrawImage(s.Img, op)
		if it.tile <= -2 && effects < colonyEffectLimit {

			lamp := color.NRGBA{240, 170, 70, 235}
			if r24cGateOpen(c, gates[-2-it.tile]) {
				lamp = color.NRGBA{110, 240, 150, 235}
			}
			vector.FillCircle(v.frame, float32(x), float32(y-proj.hx*.62), float32(math.Max(1.2, proj.hx*.075)), lamp, true)
			effects++
		}
		if it.tile >= 0 && it.kind >= cbHome {
			t := c.Tiles[it.tile]
			if t.Work > 0 {
				if qf != nil {
					qfCityScaffold(v.frame, x, y, proj.hx, clock+float64(it.tile), qf.Pal.Glow, effects < colonyEffectLimit)
					if effects < colonyEffectLimit {
						effects++
					}
				} else {
					colonyCrane(v.frame, x, y, proj.hx, clock+float64(it.tile))
				}
			}
			if qf == nil && (t.Kind == cbFactory || t.Kind == cbPower || t.Damage > .4) && t.Work == 0 {
				for j := 0; j < 2 && effects < colonyEffectLimit; j++ {
					a := math.Mod(clock*.3+float64(j)*.5+float64(it.tile)*.13, 1)
					vector.FillCircle(v.frame, float32(x+proj.hx*.1+a*8), float32(y-proj.hx*.72-a*18), float32(1.5+a*3), color.NRGBA{164, 174, 170, uint8((1 - a) * 37)}, true)
					effects++
				}
			}

			connected := len(c.Connected) != len(c.Tiles) || c.Connected[it.tile]
			if effects < colonyEffectLimit && t.Work == 0 && t.Damage < .5 && connected &&
				(t.Kind == cbPower || t.Kind == cbResearch || t.Kind == cbSpaceport || t.Kind >= cbMegaTower) {
				alpha := uint8(150 + 80*(.5+.5*math.Sin(clock*2+float64(it.tile))))
				vector.FillCircle(v.frame, float32(x-proj.hx*.22), float32(y-proj.hx*.14), float32(math.Max(.8, proj.hx*.055)), color.NRGBA{119, 246, 204, alpha}, true)
				effects++
			}
		}
	}

	air := 0
	for _, t := range c.Tiles {
		if (t.Kind == cbSpaceport || t.Kind == cbOrbitalLift) && t.Work == 0 {
			air = 4
			break
		}
	}
	for i := 0; i < air; i++ {
		t := math.Mod(clock*.027+float64(i)*.25, 1)
		x, y := proj.project(t*float64(c.Size), float64(c.Size)*(.2+.17*float64(i)), 1.2+.3*float64(i%2))
		s := v.sprite(colonySpriteKey{civ.Key, gx.Planets[pi].Env, col, -4, 1, 0}, civ, pc)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(x-s.AX*scale, y-s.AY*scale)
		op.Filter = ebiten.FilterLinear
		if qf == nil {
			vector.StrokeLine(v.frame, float32(x-12), float32(y-5), float32(x-3), float32(y-1), 1, color.NRGBA{126, 218, 228, 50}, true)
		}
		v.frame.DrawImage(s.Img, op)
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(area.X, area.Y)
	dst.DrawImage(v.frame, op)
	return hx, hy
}

func DrawOrbitMarker(dst *ebiten.Image, gx *Galaxy, pi int, x, y, r, clock float64) {
	if gx == nil || pi < 0 || pi >= len(gx.Planets) || len(gx.Planets[pi].Orbital) == 0 || r < 1 {
		return
	}
	rx, ry := r+9, r*.7+5
	colonyOrbitArc(dst, x, y, rx, ry, 0, 2*math.Pi, 24, .8, color.NRGBA{113, 214, 220, 90})
	for i, pr := range gx.Planets[pi].Orbital {
		if i >= 4 {
			break
		}
		a := -math.Pi*.5 + float64(pr.Kind)*math.Pi*.5 + clock*.012
		px, py := x+math.Cos(a)*rx, y+math.Sin(a)*ry
		col := color.NRGBA{130, 241, 213, 240}
		if pr.Stage < 3 {
			col = color.NRGBA{236, 182, 87, 220}
		}
		vector.FillCircle(dst, float32(px), float32(py), 3.7, color.NRGBA{12, 24, 34, 230}, true)
		switch pr.Kind {
		case 0:
			vector.StrokeCircle(dst, float32(px), float32(py), 2.2, 1.1, col, true)
		case 1:
			vector.StrokeRect(dst, float32(px)-2.4, float32(py)-1.8, 4.8, 3.6, 1.2, col, true)
		case 2:
			vector.FillCircle(dst, float32(px), float32(py), 2.2, col, true)
			if pr.Stage >= 3 {
				colonyOrbitArc(dst, x, y, rx+2.5, ry+1.8, 0, 2*math.Pi, 24, .7, color.NRGBA{130, 241, 213, 100})
			}
		default:
			vector.StrokeLine(dst, float32(px)-2.8, float32(py), float32(px)+2.8, float32(py), 1.5, col, true)
			vector.StrokeLine(dst, float32(px), float32(py)-2.8, float32(px), float32(py)+2.8, 1.5, col, true)
		}
		if pr.Stage < 3 {
			progress := math.Max(.035, math.Min(1, (float64(pr.Stage)+pr.Progress)/3))
			colonyOrbitArc(dst, px, py, 4.5, 4.5, -math.Pi*.5, -math.Pi*.5+2*math.Pi*progress, 12, 1.1, col)
		}
	}
}

func colonyOrbitArc(dst *ebiten.Image, x, y, rx, ry, start, end float64, segments int, width float32, col color.NRGBA) {
	var path vector.Path
	for i := 0; i <= segments; i++ {
		a := start + (end-start)*float64(i)/float64(segments)
		px, py := float32(x+math.Cos(a)*rx), float32(y+math.Sin(a)*ry)
		if i == 0 {
			path.MoveTo(px, py)
		} else {
			path.LineTo(px, py)
		}
	}
	vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: width}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleOf(col)})
}

func colonyCrane(dst *ebiten.Image, x, y, hx, clock float64) {
	c := color.NRGBA{229, 185, 83, 230}
	cx, cy := x-hx*.34, y-hx*1.2
	vector.StrokeLine(dst, float32(cx), float32(y), float32(cx), float32(cy), 1.4, c, true)
	vector.StrokeLine(dst, float32(cx-hx*.12), float32(cy), float32(cx+hx*.65), float32(cy-hx*.12), 1.3, c, true)
	lineX := cx + hx*(.25+.15*math.Sin(clock*.3))
	vector.StrokeLine(dst, float32(lineX), float32(cy-hx*.08), float32(lineX), float32(cy+hx*.43), .8, c, true)
}

func (v *ColonyView) DrawOrbit(dst *ebiten.Image, gx *Galaxy, pi int, area rect, clock float64) {
	if gx == nil || pi < 0 || pi >= len(gx.Planets) {
		return
	}
	pl := &gx.Planets[pi]
	cx, cy := area.X+area.W*.5, area.Y+area.H*.56
	pc := hexc(0x4b8e9c)
	if p := sfPlanetByKey[pl.Env]; p != nil {
		pc = p.Pal[0][0]
	}
	vector.FillCircle(dst, float32(cx), float32(cy), float32(area.H*.24), rgba(pc.Scale(.6), 255), true)
	vector.FillCircle(dst, float32(cx-4), float32(cy-3), float32(area.H*.18), rgba(pc, 255), true)
	for i, pr := range pl.Orbital {
		if i >= 4 {
			break
		}
		a := float64(pr.Kind)*math.Pi*.5 + clock*.015
		x, y := cx+math.Cos(a)*area.W*.37, cy+math.Sin(a)*area.H*.34
		vector.StrokeLine(dst, float32(cx), float32(cy), float32(x), float32(y), .6, color.NRGBA{103, 204, 212, 60}, true)
		col := color.NRGBA{111, 229, 226, 230}
		if pr.Stage < 3 {
			col = color.NRGBA{203, 169, 92, 180}
		}
		sz := 4 + float32(min(3, pr.Stage))
		switch pr.Kind {
		case 0:
			vector.StrokeCircle(dst, float32(x), float32(y), sz, 2, col, true)
		case 1:
			vector.StrokeRect(dst, float32(x)-sz, float32(y)-sz*.6, sz*2, sz*1.2, 2, col, true)
			vector.FillRect(dst, float32(x)-sz-4, float32(y)-1, sz*2+8, 2, col, false)
		case 2:
			vector.StrokeCircle(dst, float32(cx), float32(cy), float32(area.H*.29), 2, col, true)
			vector.FillCircle(dst, float32(x), float32(y), sz*.5, col, true)
		default:
			vector.FillCircle(dst, float32(x), float32(y), sz*.6, col, true)
			for j := 0; j < 4; j++ {
				aa := float64(j) * math.Pi * .5
				vector.StrokeLine(dst, float32(x+math.Cos(aa)*float64(sz)), float32(y+math.Sin(aa)*float64(sz)), float32(x+math.Cos(aa)*float64(sz+4)), float32(y+math.Sin(aa)*float64(sz+4)), 2, col, true)
			}
		}
		if pr.Stage < 3 {
			vector.FillRect(dst, float32(x)-9, float32(y)+sz+3, float32(18*(float64(pr.Stage)+pr.Progress)/3), 2, col, false)
		}
	}
}
