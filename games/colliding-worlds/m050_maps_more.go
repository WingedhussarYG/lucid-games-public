package main

import "math"

// Additional skirmish layouts: coasts, straits, bays and a few distinct land types.
// Every layout that is not flagged Naval keeps all start positions joined by land or shallows.

func (c *mapCtx) fixedStarts() bool { return len(c.g.S.Starts) == len(c.starts) }

// axis returns the coordinates of a tile centre along (u) and across (v) a line through the map centre.
func (c *mapCtx) axis(a float64, x, y float64) (u, v float64) {
	dx, dy := x-c.c, y-c.c
	ca, sa := math.Cos(a), math.Sin(a)
	return dx*ca + dy*sa, -dx*sa + dy*ca
}

func (c *mapCtx) setStart(i int, p fpt) {
	c.starts[i] = Pt{clampi(int(p.X)-2, 4, c.n-9), clampi(int(p.Y)-2, 4, c.n-9)}
}

// pushFromLine moves start positions that sit closer than minD to the line through the centre at angle a.
func (c *mapCtx) pushFromLine(a, minD float64) {
	if c.fixedStarts() {
		return
	}
	side := 1.0
	for _, i := range c.order {
		p := c.center(i)
		_, v := c.axis(a, p.X, p.Y)
		if math.Abs(v) >= minD {
			continue
		}
		s := side
		if math.Abs(v) > 1.5 {
			s = math.Copysign(1, v)
		} else {
			side = -side
		}
		d := s*minD - v
		c.setStart(i, fpt{p.X - math.Sin(a)*d, p.Y + math.Cos(a)*d})
	}
}

// arcStarts spreads the players, in team order, over an arc centred on angle mid.
func (c *mapCtx) arcStarts(mid, span, rad float64) {
	if c.fixedStarts() {
		return
	}
	np := len(c.order)
	for k, i := range c.order {
		a := mid - span/2 + span*(float64(k)+0.5)/float64(np)
		c.setStart(i, c.polar(a, rad))
	}
}

func (c *mapCtx) landPath(a, b fpt, w float64, t Terrain) {
	L := math.Hypot(b.X-a.X, b.Y-a.Y)
	nz := newNoise(c.r, 16, 6)
	for s := 0.0; s <= L; s += 0.5 {
		f := s / math.Max(L, 0.01)
		x, y := a.X+(b.X-a.X)*f, a.Y+(b.Y-a.Y)*f
		c.stamp(x, y, w*(0.8+0.4*nz.at(x, y)), t, nil)
	}
}

func (c *mapCtx) farFromStarts(p fpt, d float64) bool {
	for i := range c.starts {
		q := c.center(i)
		if math.Hypot(p.X-q.X, p.Y-q.Y) < d {
			return false
		}
	}
	return true
}

func moreMaps() []MapDef {
	return []MapDef{
		{Key: "twinseas", Name: "두 바다 사이 땅", Cat: "물", Biome: bTemperate, Forest: 0.72,
			Desc: "양쪽 옆구리가 바다인 긴 땅입니다. 가운데는 육지 정면 승부, 두 바다는 우회 상륙로가 됩니다.",
			Shape: func(c *mapCtx) {
				a := c.divideAngle()
				nz := newNoise(c.r, 16, 9)
				for y := 0; y < c.n; y++ {
					for x := 0; x < c.n; x++ {
						u, _ := c.axis(a, float64(x)+0.5, float64(y)+0.5)
						if math.Abs(u)/float64(c.n)+(nz.at(float64(x), float64(y))-0.5)*0.1 > 0.31 {
							c.set(x, y, TWater)
						}
					}
				}
			}},
		{Key: "isthmus", Name: "좁은 지협", Cat: "물", Biome: bTemperate, Forest: 0.72,
			Desc: "두 땅덩이가 가운데 좁은 지협 하나로만 이어집니다. 지협을 막거나 바다로 돌아가야 합니다.",
			Shape: func(c *mapCtx) {
				a := c.divideAngle()
				c.pushFromLine(a, c.sc(0.2))
				nz := newNoise(c.r, 16, 8)
				neck := c.sc(0.075)
				for y := 0; y < c.n; y++ {
					for x := 0; x < c.n; x++ {
						u, v := c.axis(a, float64(x)+0.5, float64(y)+0.5)
						au := math.Abs(u)
						w := c.sc(0.035) + (au-neck)*0.42 + (nz.at(float64(x), float64(y))-0.5)*5
						if au > neck && math.Abs(v) < w {
							c.set(x, y, TWater)
						}
					}
				}
			}},
		{Key: "strait", Name: "깊은 해협", Cat: "물", Biome: bTemperate, Forest: 0.7, Naval: true,
			Desc: "깊은 해협이 두 대륙을 완전히 갈라놓습니다. 수송선이나 비행 병력 없이는 건널 수 없습니다.",
			Shape: func(c *mapCtx) {
				a := c.divideAngle()
				c.pushFromLine(a, c.sc(0.27))
				nz := newNoise(c.r, 16, 10)
				for y := 0; y < c.n; y++ {
					for x := 0; x < c.n; x++ {
						u, v := c.axis(a, float64(x)+0.5, float64(y)+0.5)
						w := c.sc(0.11) + math.Abs(u)*0.1 + (nz.at(float64(x), float64(y))-0.5)*7
						if math.Abs(v) < w {
							c.set(x, y, TWater)
						}
					}
				}
				for k := 0; k < 2; k++ {
					p := c.polar(a+float64(k)*math.Pi, c.sc(0.2+0.12*c.r.Float64()))
					c.blob(p.X, p.Y, 3.5, TGrass2, 0.3)
				}
			},
			Res: func(c *mapCtx) {
				for k := 0; k < len(c.starts); k++ {
					if x, y, ok := c.g.spotNear(c.starts[k], 20, 30, c.starts, c.resv, 1); ok {
						c.g.cluster(NGold, x, y, 4, 800, c.resv)
					}
				}
			}},
		{Key: "peninsulas", Name: "갈래 반도", Cat: "물", Biome: bTemperate, Forest: 0.7, Rad: 0.37,
			Desc: "가운데 본토에서 반도가 갈래갈래 뻗어 나가고, 반도마다 한 세력이 자리 잡습니다. 반도 사이 만은 배가 다닙니다.",
			Shape: func(c *mapCtx) {
				c.fill(TWater)
				c.blob(c.c, c.c, c.sc(0.21), TGrass, 0.25)
				mid := fpt{c.c, c.c}
				for i := range c.starts {
					p := c.center(i)
					c.landPath(mid, p, math.Max(6.5, c.sc(0.07)), TGrass)
					c.blob(p.X, p.Y, math.Max(14, c.sc(0.145)), TGrass, 0.25)
				}
				c.reForest(0.7)
			}},
		{Key: "atoll", Name: "고리 환초", Cat: "물", Biome: bTropical, Forest: 0.7, Rad: 0.35,
			Desc: "고리 모양 땅이 가운데 석호를 감싸고, 물길 하나가 석호와 바깥 바다를 잇습니다.",
			Shape: func(c *mapCtx) {
				nz := newNoise(c.r, 16, 8)
				for y := 0; y < c.n; y++ {
					for x := 0; x < c.n; x++ {
						d := math.Hypot(float64(x)+0.5-c.c, float64(y)+0.5-c.c)/float64(c.n) + (nz.at(float64(x), float64(y))-0.5)*0.07
						if d < 0.215 || d > 0.47 {
							c.set(x, y, TWater)
						}
					}
				}
				g := c.betweenAngles()
				a := g[c.r.Intn(len(g))]
				c.river([]fpt{c.polar(a, c.sc(0.15)), c.polar(a, c.sc(0.75))}, math.Max(3, c.sc(0.028)), 0, TWater)
			}},
		{Key: "fjords", Name: "긴 물굽이 해안", Cat: "물", Biome: bSnow, Forest: 0.68, Rad: 0.33,
			Desc: "바깥 바다에서 좁고 긴 물굽이가 세력 사이로 깊숙이 파고듭니다. 가운데 땅은 모두 이어져 있습니다.",
			Shape: func(c *mapCtx) {
				c.outerSea(0.88)
				for _, a := range c.betweenAngles() {
					c.river([]fpt{c.polar(a, c.c*1.5), c.polar(a+0.22, c.sc(0.3)), c.polar(a, c.sc(0.15))}, math.Max(2.8, c.sc(0.024)), 0, TWater)
				}
			}},
		{Key: "greatbay", Name: "말굽 만", Cat: "물", Biome: bTemperate, Forest: 0.72,
			Desc: "지도 한쪽에서 큰 만이 깊이 들어옵니다. 세력들은 만을 말굽 모양으로 둘러싸고, 만 안쪽 바다를 다툽니다.",
			Shape: func(c *mapCtx) {
				a := c.a0
				c.arcStarts(a+math.Pi, 4.5, c.sc(0.36))
				p, q := c.polar(a, c.sc(0.13)), c.polar(a, c.sc(0.46))
				c.blob(p.X, p.Y, c.sc(0.19), TWater, 0.3)
				c.blob(q.X, q.Y, c.sc(0.26), TWater, 0.3)
			}},
		{Key: "skerries", Name: "암초 연안", Cat: "물", Biome: bTemperate, Forest: 0.7, Rad: 0.29,
			Desc: "대륙 둘레 바다에 작은 암초섬이 흩어져 있습니다. 섬마다 금과 석재가 묻혀 있어 배로 건너가 캐야 합니다.",
			Shape: func(c *mapCtx) {
				c.outerSea(0.76)
				for k := 0; k < 9+c.n/14; k++ {
					p := c.polar(c.r.Float64()*2*math.Pi, c.sc(0.45+0.2*c.r.Float64()))
					if p.X < 6 || p.Y < 6 || p.X > float64(c.n)-6 || p.Y > float64(c.n)-6 {
						continue
					}
					c.blob(p.X, p.Y, 3.5+c.r.Float64()*3, TGrass2, 0.3)
				}
			},
			Res: func(c *mapCtx) {
				comp := landLabels(c.m)
				main := comp[c.m.I(int(c.c), int(c.c))]
				placed := map[int32]bool{}
				for try, n := 0, 0; try < 4000 && n < 6+len(c.starts)*2; try++ {
					x, y := c.r.Intn(c.n), c.r.Intn(c.n)
					l := comp[c.m.I(x, y)]
					if l == 0 || l == main || placed[l] || !c.g.freeLand(x, y, c.resv) {
						continue
					}
					placed[l] = true
					k := NGold
					if n%3 == 2 {
						k = NStone
					}
					c.g.cluster(k, x, y, 4, map[NatKind]float64{NGold: 800, NStone: 350}[k], c.resv)
					n++
				}
				for k := 0; k < len(c.starts); k++ {
					x, y := c.n/3+c.r.Intn(c.n/3), c.n/3+c.r.Intn(c.n/3)
					c.g.cluster(NGold, x, y, 4, 800, c.resv)
				}
			}},
		{Key: "delta", Name: "강어귀 삼각주", Cat: "물", Biome: bTemperate, Forest: 0.74,
			Desc: "큰 강이 여러 갈래로 갈라져 바다로 흘러듭니다. 물줄기마다 여울이 있고, 하구 바다는 배가 차지합니다.",
			Shape: func(c *mapCtx) {
				a := c.a0
				c.arcStarts(a+math.Pi, 4.3, c.sc(0.36))
				nz := newNoise(c.r, 16, 8)
				for y := 0; y < c.n; y++ {
					for x := 0; x < c.n; x++ {
						u, _ := c.axis(a, float64(x)+0.5, float64(y)+0.5)
						if u/float64(c.n)+(nz.at(float64(x), float64(y))-0.5)*0.1 > 0.33 {
							c.set(x, y, TWater)
						}
					}
				}
				head := c.polar(a+math.Pi, c.sc(0.08))
				c.river([]fpt{c.polar(a+math.Pi, c.c*1.5), head}, 2.6, 17, TWater)
				for _, da := range []float64{-0.55, 0, 0.55} {
					c.river([]fpt{head, c.polar(a+da, c.sc(0.2)), c.polar(a+da*1.2, c.sc(0.4))}, 2.2, 13, TWater)
				}
			}},
		{Key: "canals", Name: "격자 수로", Cat: "물", Biome: bTemperate, Forest: 0.74,
			Desc: "곧게 뻗은 수로가 땅을 바둑판처럼 나눕니다. 건널목 여울을 지키고, 수로로는 배를 띄울 수 있습니다.",
			Shape: func(c *mapCtx) {
				a := c.a0 + math.Pi/4
				off := c.sc(0.16)
				for k := 0; k < 2; k++ {
					b := a + float64(k)*math.Pi/2
					for _, s := range []float64{-1, 1} {
						ox, oy := -math.Sin(b)*off*s, math.Cos(b)*off*s
						p0, p1 := c.polar(b, c.c*1.5), c.polar(b+math.Pi, c.c*1.5)
						c.river([]fpt{{p0.X + ox, p0.Y + oy}, {p1.X + ox, p1.Y + oy}}, 3.1, c.sc(0.16), TWater)
					}
				}
			}},
		{Key: "moats", Name: "해자 성채", Cat: "물", Biome: bTemperate, Forest: 0.74,
			Desc: "거점마다 물 해자가 둘러 있고 건널목은 셋뿐입니다. 가운데에는 작은 못이 있습니다.",
			Shape: func(c *mapCtx) {
				for i := range c.starts {
					p := c.center(i)
					t := c.towardCenter(i)
					c.ring(p.X, p.Y, 13, 18.5, TWater, []float64{t, t + 2.2, t - 2.2}, 3)
				}
				c.blob(c.c, c.c, c.sc(0.05)+1, TWater, 0.3)
			},
			Res: func(c *mapCtx) { c.perPlayer(NStone, 1, 5, 350, 18, 24); c.pondFish(3) }},
		{Key: "lanes", Name: "세 갈래 길", Cat: "숲·닫힌 지형", Biome: bTemperate, Forest: 0.78,
			Desc: "긴 숲 능선 두 줄이 전장을 세 갈래 길로 나눕니다. 길마다 병력을 나눌지 한 길에 모을지 골라야 합니다.",
			Shape: func(c *mapCtx) {
				b := c.divideAngle() + math.Pi/2
				for _, s := range []float64{-1, 1} {
					ox, oy := -math.Sin(b)*c.sc(0.15)*s, math.Cos(b)*c.sc(0.15)*s
					p0, p1 := c.polar(b, c.sc(0.23)), c.polar(b+math.Pi, c.sc(0.23))
					c.forestLine(fpt{p0.X + ox, p0.Y + oy}, fpt{p1.X + ox, p1.Y + oy}, 3.2, 1)
				}
			}},
		{Key: "ridgemaze", Name: "능선 미로", Cat: "숲·닫힌 지형", Biome: bArid, Forest: 0.8,
			Desc: "짧은 능선이 이리저리 놓여 미로를 이룹니다. 곧은 길이 없어 매복과 우회가 잦습니다.",
			Shape: func(c *mapCtx) {
				for k := 0; k < 12+c.n/8; k++ {
					p := c.polar(c.r.Float64()*2*math.Pi, c.r.Float64()*c.sc(0.46))
					if !c.farFromStarts(p, 15) {
						continue
					}
					a := c.r.Float64() * math.Pi
					l := c.sc(0.07 + 0.09*c.r.Float64())
					q := fpt{p.X + math.Cos(a)*l, p.Y + math.Sin(a)*l}
					if !c.farFromStarts(q, 15) {
						continue
					}
					c.forestLine(p, q, 1.9, 0)
				}
			}},
		{Key: "groves", Name: "바둑판 숲", Cat: "숲·닫힌 지형", Biome: bTemperate, Forest: 0.9,
			Desc: "네모난 숲 덩어리가 바둑판처럼 늘어서 있습니다. 숲 사이 곧은 길이 사방으로 통합니다.",
			Shape: func(c *mapCtx) {
				P := 13 + c.r.Intn(3)
				ox, oy := c.r.Intn(P), c.r.Intn(P)
				for gy := -1; gy*P < c.n+P; gy++ {
					for gx := -1; gx*P < c.n+P; gx++ {
						if c.r.Float64() < 0.22 {
							continue
						}
						x0, y0 := gx*P+ox, gy*P+oy
						h := 3 + c.r.Intn(2)
						for y := y0 - h; y <= y0+h; y++ {
							for x := x0 - h; x <= x0+h; x++ {
								if c.in(x, y) && isLandT(c.at(x, y)) {
									c.set(x, y, TForest)
								}
							}
						}
					}
				}
			}},
		{Key: "craters", Name: "구덩이 평원", Cat: "표준", Biome: bSteppe, Forest: 0.84,
			Desc: "트인 평원 곳곳에 둥근 구덩이가 패어 있고, 구덩이마다 금이나 석재가 조금씩 묻혀 있습니다.",
			Shape: func(c *mapCtx) {
				var pts [][3]float64
				for k, n := 0, 0; k < 400 && n < 6+2*len(c.starts); k++ {
					p := c.polar(c.r.Float64()*2*math.Pi, c.r.Float64()*c.sc(0.43))
					if !c.farFromStarts(p, 19) {
						continue
					}
					ok := true
					for _, f := range pts {
						if math.Hypot(f[0]-p.X, f[1]-p.Y) < 15 {
							ok = false
						}
					}
					if !ok {
						continue
					}
					r := 4 + c.r.Float64()*2.5
					c.stamp(p.X, p.Y, r+1.6, TGrass2, func(t Terrain) bool { return t == TForest })
					c.blob(p.X, p.Y, r, TDirt, 0.15)
					g0 := c.r.Float64() * 2 * math.Pi
					c.ring(p.X, p.Y, r, r+1.6, TForest, []float64{g0, g0 + 2.1, g0 + 4.2}, 2.4)
					pts = append(pts, [3]float64{p.X, p.Y, r})
					n++
				}
				c.craterPts = pts
			},
			Res: func(c *mapCtx) {
				for k, f := range c.craterPts {
					kind, amt := NGold, 800.0
					if k%3 == 2 {
						kind, amt = NStone, 350
					}
					c.g.cluster(kind, int(f[0]), int(f[1]), 3, amt, c.resv)
				}
			}},
	}
}

// topUpStarts gives every start a floor of gold and stone it can walk to, so that cramped
// islands and walled-in bases are not left without the basics.
func (c *mapCtx) topUpStarts() {
	g, m := c.g, c.m
	for _, st := range c.starts {
		cx, cy := st.X+2, st.Y+2
		// tiles this base can walk to without felling trees
		const R = 26
		reach := map[int]bool{}
		x0, y0, ok := m.FreeNear(cx+4, cy+4, false)
		if !ok {
			continue
		}
		q := []int{m.I(x0, y0)}
		reach[q[0]] = true
		for k := 0; k < len(q); k++ {
			x, y := q[k]%m.W, q[k]/m.W
			for _, d := range dirs8[:4] {
				nx, ny := x+d[0], y+d[1]
				if !m.In(nx, ny) || abs(nx-cx) > R || abs(ny-cy) > R {
					continue
				}
				if j := m.I(nx, ny); !reach[j] && m.T[j] != TWater && m.Occ[j] == 0 {
					reach[j] = true
					q = append(q, j)
				}
			}
		}
		gold, stone := 0, 0
		for _, e := range g.Kuli {
			if e.Dead || e.T != ENature || (e.NK != NGold && e.NK != NStone) {
				continue
			}
			near := false
			for _, d := range dirs8 {
				if x, y := int(e.X)+d[0], int(e.Y)+d[1]; m.In(x, y) && reach[m.I(x, y)] {
					near = true
				}
			}
			if !near {
				continue
			}
			if e.NK == NGold {
				gold++
			} else {
				stone++
			}
		}
		add := func(k NatKind, size int, amount float64) {
			for try := 0; try < 600; try++ {
				a := c.r.Float64() * 2 * math.Pi
				d := 7 + c.r.Float64()*(8+float64(try)/40)
				x, y := cx+int(math.Cos(a)*d), cy+int(math.Sin(a)*d)
				if !m.In(x, y) || !reach[m.I(x, y)] || !g.freeLand(x, y, c.resv) || !g.freeLand(x+1, y, c.resv) || !g.freeLand(x, y+1, c.resv) {
					continue
				}
				near := false
				for _, o := range c.starts {
					if o != st && math.Hypot(float64(o.X+2-x), float64(o.Y+2-y)) < d+2 {
						near = true
					}
				}
				if !near && g.cluster(k, x, y, size, amount, c.resv) > 0 {
					return
				}
			}
		}
		if gold < 11 {
			add(NGold, 11-gold, 800)
		}
		if stone < 5 {
			add(NStone, 5-stone, 350)
		}
	}
}
