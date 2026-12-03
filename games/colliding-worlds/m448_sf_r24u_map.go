package main

import (
	"math"
	"runtime"
	"sort"
	"sync"
)

const r24uK = 6

type r24uMap struct {
	W, H   int
	Rel    *r24uRelief
	Reg    []int16
	Bd     []uint8
	Bn     []int16
	Base   []byte
	Site   [][2]float64
	Area   []int
	wet    []bool
	labels []r24uLabel
}

const r24uBand = 14

var r24uEnvIndex = map[string]int{"e_temperate": 0, "e_agri": 1, "e_jungle": 2, "e_desert": 3, "e_ice": 4, "e_mining": 5, "e_forge": 6, "e_zikikar": 7}

var r24uEnvCol = [8][3]float64{
	{186, 196, 134}, {210, 202, 128}, {134, 170, 106}, {228, 202, 142},
	{234, 238, 238}, {180, 164, 134}, {124, 108, 102}, {140, 188, 162},
}

func r24uBil(f []float32, W, H int, u, v float64) float64 {
	u, v = u-.5, v-.5
	x0, y0 := int(math.Floor(u)), int(math.Floor(v))
	tx, ty := u-float64(x0), v-float64(y0)
	x1, y1 := x0+1, y0+1
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 < 0 {
		x1 = 0
	}
	if y1 < 0 {
		y1 = 0
	}
	if x0 >= W {
		x0 = W - 1
	}
	if x1 >= W {
		x1 = W - 1
	}
	if y0 >= H {
		y0 = H - 1
	}
	if y1 >= H {
		y1 = H - 1
	}
	a, b := float64(f[y0*W+x0]), float64(f[y0*W+x1])
	c, d := float64(f[y1*W+x0]), float64(f[y1*W+x1])
	return (a+(b-a)*tx)*(1-ty) + (c+(d-c)*tx)*ty
}

func r24uBlur(f []float32, W, H, r int) {
	tmp := make([]float32, len(f))
	n := float32(2*r + 1)
	for y := 0; y < H; y++ {
		var s float32
		for x := -r; x <= r; x++ {
			s += f[y*W+clampi(x, 0, W-1)]
		}
		for x := 0; x < W; x++ {
			tmp[y*W+x] = s / n
			s += f[y*W+clampi(x+r+1, 0, W-1)] - f[y*W+clampi(x-r, 0, W-1)]
		}
	}
	for x := 0; x < W; x++ {
		var s float32
		for y := -r; y <= r; y++ {
			s += tmp[clampi(y, 0, H-1)*W+x]
		}
		for y := 0; y < H; y++ {
			f[y*W+x] = s / n
			s += tmp[clampi(y+r+1, 0, H-1)*W+x] - tmp[clampi(y-r, 0, H-1)*W+x]
		}
	}
}

func r24uSat(x float64) float64 { return math.Max(0, math.Min(1, x)) }
func r24uMix3(a, b [3]float64, t float64) [3]float64 {
	return [3]float64{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t, a[2] + (b[2]-a[2])*t}
}

func r24uReliefFor(w *ContinentWorld, seed int64) *r24uRelief {
	land := make([]bool, len(w.Cells))
	for i, id := range w.Cells {
		land[i] = id >= 0
	}
	if w.Version >= 2 {
		t := r24uTemplateFor(seed, w.Kind)
		if w.Version >= 3 {
			t = r24vTemplateOf(w)
		}
		landness, ridge := r24uTemplateField(seed, t)
		rl := r24uBuildRelief(seed, land, ridge, nil, t)
		for i := range landness {
			if land[i] || rl.Sdf[i] > -1.6 {
				landness[i] = -1
			}
		}
		rl.Decor = landness
		return rl
	}
	bonus := make([]float32, len(w.Cells))
	for i, id := range w.Cells {
		if id >= 0 {
			switch w.Terrain[id].Env {
			case "e_mining":
				bonus[i] = .24
			case "e_forge":
				bonus[i] = .16
			case "e_ice":
				bonus[i] = .05
			}
		}
	}
	r24uBlur(bonus, w.Width, w.Height, 3)
	rl := r24uBuildRelief(seed, land, nil, bonus, nil)
	rl.Tmpl = r24uFitLegacy(w, seed, rl)
	return rl
}

func r24uFitLegacy(w *ContinentWorld, seed int64, rl *r24uRelief) *r24uTemplate {
	t := &r24uTemplate{bothCold: true}
	var names [3]string
	for _, l := range r24uTemplateFor(seed, w.Kind).labels {
		if names[l.kind] == "" {
			names[l.kind] = l.name
		}
	}
	W := w.Width

	bi, bv := -1, float32(0)
	for i, sd := range rl.Sdf {
		x, y := i%W, i/W
		if x > 34 && x < W-34 && y > 22 && y < w.Height-22 && -sd > bv {
			bi, bv = i, -sd
		}
	}
	if bi >= 0 && names[0] != "" {
		t.labels = append(t.labels, r24uLabel{names[0], float64(bi % W), float64(bi / W), 0})
	}

	bi, bv = -1, .55
	for i, e := range rl.Elev {
		if rl.Land[i] && e > bv {
			bi, bv = i, e
		}
	}
	if bi >= 0 && names[1] != "" {
		t.labels = append(t.labels, r24uLabel{names[1], float64(bi % W), float64(bi/W) - 4, 1})
	}

	var sx, sy, n float64
	for i, id := range w.Cells {
		if id >= 0 && w.Terrain[id].Landmass == 0 {
			sx, sy, n = sx+float64(i%W), sy+float64(i/W), n+1
		}
	}
	if n > 0 && names[2] != "" {
		t.labels = append(t.labels, r24uLabel{names[2], sx / n, sy / n, 2})
	}
	return t
}

func r24uBuildMap(w *ContinentWorld, seed int64) *r24uMap {
	CW, CH := w.Width, w.Height
	m := &r24uMap{W: CW * r24uK, H: CH * r24uK}
	rl := r24uReliefFor(w, seed)
	m.Rel = rl
	if rl.Tmpl != nil {
		m.labels = rl.Tmpl.labels
	}
	n := len(w.Regions)
	sites := r24uSites(w.Cells, n, rl)
	m.Site = make([][2]float64, n)
	m.Area = make([]int, n)
	for i, c := range sites {
		if c < 0 {
			m.Site[i] = [2]float64{w.Regions[i].X * float64(CW), w.Regions[i].Y * float64(CH)}
			continue
		}
		m.Site[i] = [2]float64{float64(c%CW) + .5, float64(c/CW) + .5}
	}
	for _, id := range w.Cells {
		if id >= 0 {
			m.Area[id]++
		}
	}

	var bw [8][]float32
	for k := range bw {
		bw[k] = make([]float32, CW*CH)
	}
	envOf := make([]int, n)
	for i := range envOf {
		envOf[i] = r24uEnvIndex[w.Terrain[i].Env]
	}
	for i, id := range w.Cells {
		if id >= 0 {
			bw[envOf[id]][i] = 1
		}
	}
	for k := range bw {
		r24uBlur(bw[k], CW, CH, 2)
		r24uBlur(bw[k], CW, CH, 2)
	}
	m.Reg = make([]int16, m.W*m.H)
	m.Base = make([]byte, m.W*m.H*4)
	s := uint64(seed)*0x9e3779b97f4a7c15 + 0x4d41
	tmpl := rl.Tmpl
	paper := [3]float64{228, 211, 172}
	ink := [3]float64{66, 47, 30}
	row := func(Y int) {
		v := (float64(Y) + .5) / r24uK
		for X := 0; X < m.W; X++ {
			u := (float64(X) + .5) / r24uK
			p := Y*m.W + X
			sd := r24uBil(rl.Sdf, CW, CH, u, v)
			var c [3]float64
			reg := int16(-1)
			if sd > -4.5 && sd < 3 {
				sd += 1.15 * r24uFbm(s+1, u/3.4, v/3.4, 5) * r24uSat(1.6-math.Abs(sd)/2.6)
			}
			if sd > 0 {

				wu := u + .5*r24uFbm(s+2, u/2.1, v/2.1, 2) - .5
				wv := v + .5*r24uFbm(s+3, u/2.1, v/2.1, 2) - .5
				x0, y0 := int(math.Floor(wu)), int(math.Floor(wv))
				tx, ty := wu-float64(x0), wv-float64(y0)
				var ids [4]int16
				wts := [4]float64{(1 - tx) * (1 - ty), tx * (1 - ty), (1 - tx) * ty, tx * ty}
				for k := 0; k < 4; k++ {
					xx, yy := clampi(x0+k%2, 0, CW-1), clampi(y0+k/2, 0, CH-1)
					ids[k] = w.Cells[yy*CW+xx]
				}
				best := -1.0
				for k := 0; k < 4; k++ {
					if ids[k] < 0 {
						continue
					}
					sum := 0.0
					for j := 0; j < 4; j++ {
						if ids[j] == ids[k] {
							sum += wts[j]
						}
					}
					if sum > best {
						best, reg = sum, ids[k]
					}
				}
				if reg < 0 {
					bd := 99.0
					cx, cy := int(u), int(v)
					for dy := -2; dy <= 2; dy++ {
						for dx := -2; dx <= 2; dx++ {
							xx, yy := cx+dx, cy+dy
							if xx < 0 || yy < 0 || xx >= CW || yy >= CH || w.Cells[yy*CW+xx] < 0 {
								continue
							}
							if d := math.Hypot(float64(xx)+.5-u, float64(yy)+.5-v); d < bd {
								bd, reg = d, w.Cells[yy*CW+xx]
							}
						}
					}
				}
				if reg < 0 {
					reg = -2
				}
			}
			grain := 1 + .05*r24uFbm(s+4, u/19, v/19, 2) + .028*(r24uHash(s+5, X, Y)-.5)
			if reg == -1 {
				d := -sd

				isl := 0.0
				if d > .9 && d < 3.4 {
					isl = r24uFbm(s+6, u/1.9, v/1.9, 2)
				}
				dec := -1.0
				if rl.Decor != nil && d > 1.2 {
					dec = r24uBil(rl.Decor, CW, CH, u, v) + .22*r24uFbm(s+9, u/2.2, v/2.2, 3)
				}
				if dec > 0 {
					reg = -2
					c = r24uMix3([3]float64{188, 192, 138}, [3]float64{222, 208, 160}, r24uSat(1-dec*5))
					c = r24uMix3(c, [3]float64{150, 176, 118}, r24uSat(r24uFbm(s+7, u/11, v/11, 3)*2)*.5)
					if dec < .05 {
						c = r24uMix3(c, ink, .85)
					}
				} else if isl > .56 {
					reg = -2
					c = r24uMix3([3]float64{206, 198, 150}, ink, r24uSat((.6-isl)/.04))
				} else {
					sh, mid, deep := [3]float64{176, 204, 196}, [3]float64{134, 172, 178}, [3]float64{98, 138, 158}
					c = r24uMix3(sh, mid, r24uSat(d/2.6))
					c = r24uMix3(c, deep, r24uSat((d-2.6)/10))

					for k, d0 := range [3]float64{.5, 1.15, 2.0} {
						if a := 1 - math.Abs(d-d0)/.075; a > 0 {
							c = r24uMix3(c, [3]float64{64, 100, 118}, math.Min(1, a*1.6)*[3]float64{.55, .4, .27}[k])
						}
					}
					c = r24uMix3(c, paper, .16)
				}
			} else {
				var wsum float64
				var ws [8]float64
				for k := range bw {
					ws[k] = r24uBil(bw[k], CW, CH, u, v)
					wsum += ws[k]
				}
				if wsum < 1e-6 {
					ws[0], wsum = 1, 1
				}
				for k := range ws {
					f := ws[k] / wsum
					c[0] += r24uEnvCol[k][0] * f
					c[1] += r24uEnvCol[k][1] * f
					c[2] += r24uEnvCol[k][2] * f
				}
				wet := (ws[0] + ws[1] + ws[2] + ws[7]) / wsum
				mo := r24uFbm(s+7, u/11, v/11, 3)
				e := r24uBil(rl.Elev, CW, CH, u, v) + .035*r24uFbm(s+8, u/1.7, v/1.7, 2)
				if wet > .4 {
					if mo > .12 {
						c = r24uMix3(c, [3]float64{142, 172, 108}, r24uSat((mo-.12)*4)*.6*wet)
					} else if mo < -.22 {
						c = r24uMix3(c, [3]float64{212, 198, 130}, r24uSat((-.22-mo)*4)*.6*wet)
					}
					if e < .2 && mo > .3 && sd > 1 {
						c = r24uMix3(c, [3]float64{120, 146, 112}, .55)
					}
				}

				if tmpl != nil {
					lat := v / float64(CH)
					if tmpl.bothCold {
						lat = 1 - math.Abs(lat*2-1)
					}
					lat = tmpl.coldLat(lat + .03*mo)
					if lat < .15 {
						c = r24uMix3(c, [3]float64{240, 243, 244}, r24uSat((.15-lat)/.06)*.85)
					}
				}

				if e > .46 {
					c = r24uMix3(c, [3]float64{164, 148, 124}, r24uSat((e-.46)/.16)*.7)
				}
				if e > .8 {
					c = r24uMix3(c, [3]float64{246, 247, 249}, r24uSat((e-.8)/.1)*.8)
				}

				gx := r24uBil(rl.Elev, CW, CH, u+.6, v+.6) - r24uBil(rl.Elev, CW, CH, u-.6, v-.6)
				sh := 1 - gx*2.6
				sh = math.Max(.72, math.Min(1.2, sh))
				c[0], c[1], c[2] = c[0]*sh, c[1]*sh, c[2]*sh
				c = r24uMix3(c, paper, .22)
				if sd < .5 {
					c = r24uMix3(c, [3]float64{236, 222, 182}, r24uSat((.5-sd)/.5)*.6)
				}
				if sd < .13 {
					c = r24uMix3(c, ink, .85)
				}
			}

			ed := math.Min(math.Min(float64(X), float64(m.W-1-X)), math.Min(float64(Y), float64(m.H-1-Y)))
			if ed < 70 {
				k := (70 - ed) / 70
				c = r24uMix3(c, [3]float64{120, 92, 58}, k*k*.42)
			}
			m.Reg[p] = reg
			m.Base[p*4] = uint8(math.Max(0, math.Min(255, c[0]*grain)))
			m.Base[p*4+1] = uint8(math.Max(0, math.Min(255, c[1]*grain)))
			m.Base[p*4+2] = uint8(math.Max(0, math.Min(255, c[2]*grain)))
			m.Base[p*4+3] = 255
		}
	}
	nw := max(1, min(8, runtime.NumCPU()))
	var wg sync.WaitGroup
	for k := 0; k < nw; k++ {
		wg.Add(1)
		go func(k int) {
			defer wg.Done()
			for Y := k; Y < m.H; Y += nw {
				row(Y)
			}
		}(k)
	}
	wg.Wait()
	m.borders()
	cv := &r24uCanvas{W: m.W, H: m.H, Pix: m.Base}
	m.wet = make([]bool, m.W*m.H)
	m.drawRivers(cv, s)
	m.drawRoads(cv, w)
	m.drawGlyphs(cv, w, s, envOf)
	m.drawSeaRoutes(cv, w)
	m.drawOrnaments(cv, s)
	return m
}

func (m *r24uMap) borders() {
	n := m.W * m.H
	m.Bd, m.Bn = make([]uint8, n), make([]int16, n)
	for i := range m.Bd {
		m.Bd[i] = 255
	}
	q := make([]int32, 0, n/4)
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			p := y*m.W + x
			r := m.Reg[p]
			o := r
			if x > 0 && m.Reg[p-1] != r {
				o = m.Reg[p-1]
			} else if x+1 < m.W && m.Reg[p+1] != r {
				o = m.Reg[p+1]
			} else if y > 0 && m.Reg[p-m.W] != r {
				o = m.Reg[p-m.W]
			} else if y+1 < m.H && m.Reg[p+m.W] != r {
				o = m.Reg[p+m.W]
			}
			if o != r {
				m.Bd[p], m.Bn[p] = 0, o
				q = append(q, int32(p))
			}
		}
	}
	for h := 0; h < len(q); h++ {
		p := int(q[h])
		d := m.Bd[p]
		if d >= r24uBand {
			continue
		}
		x, y := p%m.W, p/m.W
		for _, dd := range r24uDir8[:4] {
			xx, yy := x+dd[0], y+dd[1]
			if xx < 0 || yy < 0 || xx >= m.W || yy >= m.H {
				continue
			}
			j := yy*m.W + xx
			if m.Bd[j] == 255 && m.Reg[j] == m.Reg[p] {
				m.Bd[j], m.Bn[j] = d+1, m.Bn[p]
				q = append(q, int32(j))
			}
		}
	}
}

type r24uCanvas struct {
	W, H int
	Pix  []byte
}

func (c *r24uCanvas) blend(x, y int, col [3]float64, a float64) {
	if x < 0 || y < 0 || x >= c.W || y >= c.H || a <= 0 {
		return
	}
	if a > 1 {
		a = 1
	}
	p := (y*c.W + x) * 4
	c.Pix[p] = uint8(float64(c.Pix[p]) + (col[0]-float64(c.Pix[p]))*a)
	c.Pix[p+1] = uint8(float64(c.Pix[p+1]) + (col[1]-float64(c.Pix[p+1]))*a)
	c.Pix[p+2] = uint8(float64(c.Pix[p+2]) + (col[2]-float64(c.Pix[p+2]))*a)
}

func (c *r24uCanvas) disc(cx, cy, r float64, col [3]float64, a float64) {
	for y := int(cy - r - 1); y <= int(cy+r+1); y++ {
		for x := int(cx - r - 1); x <= int(cx+r+1); x++ {
			d := math.Hypot(float64(x)+.5-cx, float64(y)+.5-cy)
			c.blend(x, y, col, a*r24uSat(r-d+.5))
		}
	}
}

func (c *r24uCanvas) line(x0, y0, x1, y1, w float64, col [3]float64, a float64) {
	h := w / 2
	dx, dy := x1-x0, y1-y0
	l := dx*dx + dy*dy
	for y := int(math.Min(y0, y1) - h - 1); y <= int(math.Max(y0, y1)+h+1); y++ {
		for x := int(math.Min(x0, x1) - h - 1); x <= int(math.Max(x0, x1)+h+1); x++ {
			px, py := float64(x)+.5-x0, float64(y)+.5-y0
			t := 0.0
			if l > 0 {
				t = r24uSat((px*dx + py*dy) / l)
			}
			d := math.Hypot(px-dx*t, py-dy*t)
			c.blend(x, y, col, a*r24uSat(h-d+.5))
		}
	}
}

func (c *r24uCanvas) tri(x0, y0, x1, y1, x2, y2 float64, col [3]float64, a float64) {
	minx, maxx := int(math.Min(x0, math.Min(x1, x2))), int(math.Max(x0, math.Max(x1, x2)))+1
	miny, maxy := int(math.Min(y0, math.Min(y1, y2))), int(math.Max(y0, math.Max(y1, y2)))+1
	ar := (x1-x0)*(y2-y0) - (x2-x0)*(y1-y0)
	if ar == 0 {
		return
	}
	for y := miny; y <= maxy; y++ {
		for x := minx; x <= maxx; x++ {
			px, py := float64(x)+.5, float64(y)+.5
			a0 := ((x1-px)*(y2-py) - (x2-px)*(y1-py)) / ar
			a1 := ((x2-px)*(y0-py) - (x0-px)*(y2-py)) / ar
			a2 := 1 - a0 - a1
			if a0 >= 0 && a1 >= 0 && a2 >= 0 {
				c.blend(x, y, col, a)
			}
		}
	}
}

func (c *r24uCanvas) poly(pts [][2]float64, w float64, col [3]float64, a, dash, gap float64) {
	acc := 0.0
	for i := 0; i+1 < len(pts); i++ {
		x0, y0, x1, y1 := pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1]
		if dash <= 0 {
			c.line(x0, y0, x1, y1, w, col, a)
			continue
		}
		l := math.Hypot(x1-x0, y1-y0)
		for t := 0.0; t < l; {
			ph := math.Mod(acc+t, dash+gap)
			if ph < dash {
				e := math.Min(l, t+dash-ph)
				c.line(x0+(x1-x0)*t/l, y0+(y1-y0)*t/l, x0+(x1-x0)*e/l, y0+(y1-y0)*e/l, w, col, a)
				t = e + 1e-6
			} else {
				t += dash + gap - ph + 1e-6
			}
		}
		acc += l
	}
}

func r24uChaikin(p [][2]float64, n int) [][2]float64 {
	for ; n > 0 && len(p) > 2; n-- {
		q := make([][2]float64, 0, len(p)*2)
		q = append(q, p[0])
		for i := 0; i+1 < len(p); i++ {
			a, b := p[i], p[i+1]
			q = append(q, [2]float64{a[0]*.75 + b[0]*.25, a[1]*.75 + b[1]*.25}, [2]float64{a[0]*.25 + b[0]*.75, a[1]*.25 + b[1]*.75})
		}
		p = append(q, p[len(p)-1])
	}
	return p
}

func (m *r24uMap) reg(x, y float64) int16 {
	X, Y := int(x), int(y)
	if X < 0 || Y < 0 || X >= m.W || Y >= m.H {
		return -1
	}
	return m.Reg[Y*m.W+X]
}

func (m *r24uMap) markWet(x, y, r float64) {
	for Y := int(y - r); Y <= int(y+r); Y++ {
		for X := int(x - r); X <= int(x+r); X++ {
			if X >= 0 && Y >= 0 && X < m.W && Y < m.H {
				m.wet[Y*m.W+X] = true
			}
		}
	}
}

func (m *r24uMap) drawRivers(cv *r24uCanvas, s uint64) {
	rl := m.Rel
	CW := rl.W
	pt := func(i int) [2]float64 {
		x, y := i%CW, i/CW
		return [2]float64{(float64(x) + .5 + (r24uHash(s+21, x, y)-.5)*.56) * r24uK, (float64(y) + .5 + (r24uHash(s+22, x, y)-.5)*.56) * r24uK}
	}
	up := make([]bool, len(rl.Land))
	var cells []int
	for i := range rl.Land {
		if rl.river(i) {
			cells = append(cells, i)
			if d := int(rl.Down[i]); d >= 0 && rl.river(d) {
				up[d] = true
			}
		}
	}
	water := [3]float64{74, 116, 142}
	drawn := make([]bool, len(rl.Land))
	type lake struct{ x, y, r float64 }
	var lakes []lake
	for _, src := range cells {
		if up[src] {
			continue
		}
		var pts [][2]float64
		var fl []float64
		i := src
		for {
			pts = append(pts, pt(i))
			fl = append(fl, float64(rl.Flux[i]))
			if drawn[i] {
				break
			}
			drawn[i] = true

			x, y := i%CW, i/CW
			if rl.Elev[i] < .34 && rl.Sdf[i] > 4 && rl.Flux[i] > rl.RiverT*1.3 && r24uHash(s+23, x, y) < .06 && len(lakes) < 8 {
				p := pt(i)
				ok := true
				for _, l := range lakes {
					if math.Hypot(l.x-p[0], l.y-p[1]) < 14*r24uK {
						ok = false
					}
				}
				if ok {
					lakes = append(lakes, lake{p[0], p[1], (1 + r24uHash(s+24, x, y)*1.1) * r24uK})
				}
			}
			d := int(rl.Down[i])
			if d < 0 {
				break
			}
			if !rl.Land[d] {
				q, e := pt(i), pt(d)
				pts = append(pts, [2]float64{(q[0] + e[0]) / 2, (q[1] + e[1]) / 2})
				fl = append(fl, float64(rl.Flux[i]))
				break
			}
			i = d
		}
		if len(pts) < 2 {
			continue
		}
		sm := r24uChaikin(pts, 2)

		ph, arc := r24uHash(s+26, src%CW, src/CW)*6.28, 0.0
		for k := 1; k+1 < len(sm); k++ {
			dx, dy := sm[k+1][0]-sm[k-1][0], sm[k+1][1]-sm[k-1][1]
			l := math.Hypot(dx, dy)
			if l < 1e-6 {
				continue
			}
			arc += l / 2
			amp := .42 * r24uK * math.Min(1, math.Min(float64(k), float64(len(sm)-1-k))/5)
			off := amp * (math.Sin(arc/(2.9*r24uK)+ph) + .5*math.Sin(arc/(1.3*r24uK)+ph*2))
			sm[k][0] += -dy / l * off
			sm[k][1] += dx / l * off
		}
		for k := 0; k+1 < len(sm); k++ {
			f := fl[min(len(fl)-1, k*len(fl)/len(sm))]
			wd := math.Min(3.4, 1.1+.55*math.Log2(math.Max(1, f/float64(rl.RiverT))))
			cv.line(sm[k][0], sm[k][1], sm[k+1][0], sm[k+1][1], wd, water, .9)
			m.markWet(sm[k][0], sm[k][1], wd/2+2)
		}
	}
	for _, l := range lakes {
		for Y := int(l.y - l.r*1.5); Y <= int(l.y+l.r*1.5); Y++ {
			for X := int(l.x - l.r*1.5); X <= int(l.x+l.r*1.5); X++ {
				if m.reg(float64(X), float64(Y)) < 0 {
					continue
				}
				d := math.Hypot(float64(X)-l.x, float64(Y)-l.y)/l.r + .3*r24uFbm(s+25, float64(X)/7, float64(Y)/7, 2)
				if d < 1 {
					cv.blend(X, Y, [3]float64{150, 190, 194}, .95)
					if d > .84 {
						cv.blend(X, Y, [3]float64{62, 92, 110}, .8)
					}
					m.wet[Y*m.W+X] = true
				}
			}
		}
	}
}

func (m *r24uMap) drawRoads(cv *r24uCanvas, w *ContinentWorld) {
	rl := m.Rel
	CW, CH := rl.W, rl.H
	dist := make([]float32, CW*CH)
	from := make([]int32, CW*CH)
	stamp := make([]int32, CW*CH)
	cur := int32(0)
	road := [3]float64{112, 74, 44}
	for a := range w.Regions {
		for _, b := range w.Regions[a].Adj {
			if b < a {
				continue
			}
			cur++
			sa := int(m.Site[a][1])*CW + int(m.Site[a][0])
			sb := int(m.Site[b][1])*CW + int(m.Site[b][0])
			var hp r24uHeap
			dist[sa], from[sa], stamp[sa] = 0, -1, cur
			hp.push(0, int32(sa))
			found := false
			for len(hp.k) > 0 {
				k, ci := hp.pop()
				i := int(ci)
				if i == sb {
					found = true
					break
				}
				if k > dist[i] {
					continue
				}
				x, y := i%CW, i/CW
				for di, d := range r24uDir8 {
					xx, yy := x+d[0], y+d[1]
					if xx < 0 || yy < 0 || xx >= CW || yy >= CH {
						continue
					}
					j := yy*CW + xx
					if id := int(w.Cells[j]); id != a && id != b {
						continue
					}
					st := float32(1)
					if di >= 4 {
						st = 1.414
					}
					c := k + st*(1+10*float32(math.Max(0, float64(rl.Elev[j])-.38)))
					if rl.river(j) {
						c += 1.5
					}
					if stamp[j] != cur || c < dist[j] {
						dist[j], from[j], stamp[j] = c, int32(i), cur
						hp.push(c, int32(j))
					}
				}
			}
			if !found {
				continue
			}
			var pts [][2]float64
			for i, k := sb, 0; i >= 0; i, k = int(from[i]), k+1 {
				if k%2 == 0 || from[i] < 0 {
					pts = append(pts, [2]float64{(float64(i%CW) + .5) * r24uK, (float64(i/CW) + .5) * r24uK})
				}
			}
			cv.poly(r24uChaikin(pts, 2), 1.25, road, .62, 4.5, 3.5)
		}
	}
}

func (m *r24uMap) drawSeaRoutes(cv *r24uCanvas, w *ContinentWorld) {
	for i, t := range w.Terrain {
		for _, j := range t.Sea {
			if j < i {
				continue
			}
			x0, y0 := m.Site[i][0]*r24uK, m.Site[i][1]*r24uK
			x1, y1 := m.Site[j][0]*r24uK, m.Site[j][1]*r24uK
			l := math.Hypot(x1-x0, y1-y0)
			mx, my := (x0+x1)/2-(y1-y0)*.14, (y0+y1)/2+(x1-x0)*.14
			for d := 0.0; d < l; d += 6 {
				t := d / l
				x := (1-t)*(1-t)*x0 + 2*t*(1-t)*mx + t*t*x1
				y := (1-t)*(1-t)*y0 + 2*t*(1-t)*my + t*t*y1
				if m.reg(x, y) == -1 {
					cv.disc(x, y, 1.25, [3]float64{36, 62, 92}, .85)
				}
			}
		}
	}
}

type r24uGlyph struct {
	x, y, s float64
	kind    int
	h       float64
}

func (m *r24uMap) drawGlyphs(cv *r24uCanvas, w *ContinentWorld, s uint64, envOf []int) {
	rl := m.Rel
	CW, CH := rl.W, rl.H
	var gl []r24uGlyph
	cold := func(v float64) bool {
		if rl.Tmpl == nil {
			return false
		}
		lat := v / float64(CH)
		if rl.Tmpl.bothCold {
			lat = 1 - math.Abs(lat*2-1)
		}
		return rl.Tmpl.coldLat(lat) < .2
	}
	env := func(x, y float64) int {
		r := m.reg(x, y)
		if r < 0 {
			return -1
		}
		return envOf[r]
	}

	for gy := 0; gy*9 < m.H; gy++ {
		for gx := 0; gx*14 < m.W; gx++ {
			x := float64(gx)*14 + r24uHash(s+31, gx, gy)*9 + float64(gy%2)*7
			y := float64(gy)*9 + r24uHash(s+32, gx, gy)*6
			ev := env(x, y)
			if ev < 0 || m.wet[clampi(int(y), 0, m.H-1)*m.W+clampi(int(x), 0, m.W-1)] {
				continue
			}
			u, v := x/r24uK, y/r24uK
			e := r24uBil(rl.Elev, CW, CH, u, v) + .05*(r24uHash(s+33, gx, gy)-.5)
			if r24uBil(rl.Sdf, CW, CH, u, v) < 1 {
				continue
			}
			switch {
			case e > .55:
				k := 1
				if ev == 6 && e > .7 && r24uHash(s+34, gx, gy) < .18 {
					k = 3
				}
				gl = append(gl, r24uGlyph{x, y, 8 + 30*(e-.55), k, e})
			case e > .43 && r24uHash(s+35, gx, gy) < .55:
				gl = append(gl, r24uGlyph{x, y, 3.5 + 12*(e-.43), 2, e})
			}
		}
	}
	if rl.Tmpl != nil {
		for _, vc := range rl.Tmpl.volcano {
			if env(vc[0]*r24uK, vc[1]*r24uK) >= 0 {
				gl = append(gl, r24uGlyph{vc[0] * r24uK, vc[1] * r24uK, 19, 3, 1})
			}
		}
	}

	for gy := 0; gy*6 < m.H; gy++ {
		for gx := 0; gx*7 < m.W; gx++ {
			x := float64(gx)*7 + r24uHash(s+41, gx, gy)*6 + float64(gy%2)*3.5
			y := float64(gy)*6 + r24uHash(s+42, gx, gy)*5
			ev := env(x, y)
			if ev < 0 || m.wet[clampi(int(y), 0, m.H-1)*m.W+clampi(int(x), 0, m.W-1)] {
				continue
			}
			u, v := x/r24uK, y/r24uK
			if r24uBil(rl.Sdf, CW, CH, u, v) < .8 {
				continue
			}
			e := r24uBil(rl.Elev, CW, CH, u, v)
			if e > .52 {
				continue
			}
			mo := r24uFbm(s+7, u/11, v/11, 3)
			h := r24uHash(s+43, gx, gy)
			h2 := r24uHash(s+44, gx, gy)
			isCold := cold(v) || ev == 4
			switch ev {
			case 0, 1:
				dens := r24uSat((mo-.1)*5) * .9
				if ev == 1 {
					dens *= .35
				}
				switch {
				case e < .2 && mo > .3:
					if h < .5 {
						gl = append(gl, r24uGlyph{x, y, 3, 8, h2})
					}
				case h < dens:
					gl = append(gl, r24uGlyph{x, y, 2.6 + h2*1.2, ternI(isCold, 5, 4), h2})
				case mo < -.22 && h < .3:
					gl = append(gl, r24uGlyph{x, y, 3, 7, h2})
				case ev == 1 && h > .8:
					gl = append(gl, r24uGlyph{x, y, 4, 9, h2})
				case h > .97:
					gl = append(gl, r24uGlyph{x, y, 2.6, 4, h2})
				}
			case 2:
				if h < .82 {
					gl = append(gl, r24uGlyph{x, y, 2.9 + h2*1.3, 10, h2})
				}
			case 3:
				if h < .2 {
					gl = append(gl, r24uGlyph{x, y, 4 + h2*3, 6, h2})
				} else if h > .985 {
					gl = append(gl, r24uGlyph{x, y, 2.8, 10, h2})
				}
			case 4:
				if h < .16+r24uSat(mo*3)*.3 {
					gl = append(gl, r24uGlyph{x, y, 2.6 + h2, 5, h2})
				} else if h > .93 {
					gl = append(gl, r24uGlyph{x, y, 4, 11, h2})
				}
			case 5:
				if h < .14 {
					gl = append(gl, r24uGlyph{x, y, 2.6 + h2, ternI(isCold, 5, 4), h2})
				} else if h > .9 {
					gl = append(gl, r24uGlyph{x, y, 3, 12, h2})
				}
			case 6:
				if h < .1 {
					gl = append(gl, r24uGlyph{x, y, 3, 13, h2})
				} else if h > .88 {
					gl = append(gl, r24uGlyph{x, y, 5, 14, h2})
				}
			case 7:
				if h < .5 {
					gl = append(gl, r24uGlyph{x, y, 3.2 + h2*1.6, 15, h2})
				}
			}
		}
	}
	sort.SliceStable(gl, func(i, j int) bool { return gl[i].y < gl[j].y })
	ink := [3]float64{66, 47, 30}
	for _, g := range gl {
		x, y, sz := g.x, g.y, g.s
		switch g.kind {
		case 1, 3:
			px, py := x+sz*.08, y-sz*1.12
			lx, rx := x-sz*.82, x+sz*.86
			cv.tri(lx, y, px, py, x+sz*.18, y, [3]float64{238, 228, 202}, .96)
			cv.tri(x+sz*.18, y, px, py, rx, y, [3]float64{150, 128, 104}, .96)
			if g.h > .76 || cold(y/r24uK) {
				k := .42
				cv.tri(lx+(px-lx)*(1-k), y+(py-y)*(1-k), px, py, x+sz*.18+(px-x-sz*.18)*(1-k), y+(py-y)*(1-k), [3]float64{250, 251, 253}, .95)
				cv.tri(x+sz*.18+(px-x-sz*.18)*(1-k), y+(py-y)*(1-k), px, py, rx+(px-rx)*(1-k), y+(py-y)*(1-k), [3]float64{196, 204, 214}, .95)
			}
			cv.line(lx, y, px, py, 1.1, ink, .9)
			cv.line(px, py, rx, y, 1.1, ink, .9)
			cv.line(px, py, x+sz*.3, y-sz*.45, 1, ink, .7)
			cv.line(x+sz*.3, y-sz*.45, x+sz*.18, y, 1, ink, .7)
			for k := 1; k <= int(sz/5); k++ {
				t := float64(k) / (sz/5 + 1)
				cv.line(px+(rx-px)*t, py+(y-py)*t, px+(rx-px)*t-sz*.14, py+(y-py)*t+sz*.2, .9, ink, .5)
			}
			if g.kind == 3 {
				cv.tri(px-sz*.2, py+sz*.24, px, py-1, px+sz*.2, py+sz*.24, [3]float64{214, 74, 36}, .95)
				cv.line(px-sz*.16, py+sz*.1, px+sz*.16, py+sz*.1, 1.2, [3]float64{250, 190, 80}, .9)
				for k := 0; k < 4; k++ {
					cv.disc(px+float64(k)*sz*.16, py-sz*.2-float64(k)*sz*.2, sz*(.12+.05*float64(k)), [3]float64{92, 84, 84}, .5)
				}
			}
		case 2:
			for k := 0; k < 6; k++ {
				a0, a1 := math.Pi*float64(k)/6, math.Pi*float64(k+1)/6
				cv.line(x-sz*math.Cos(a0), y-sz*.6*math.Sin(a0), x-sz*math.Cos(a1), y-sz*.6*math.Sin(a1), 1, ink, .62)
			}
			cv.line(x+sz*.35, y-sz*.4, x+sz*.6, y-sz*.05, .9, ink, .4)
		case 4:
			cv.line(x, y, x, y+sz*.8, 1, ink, .7)
			cv.disc(x, y-sz*.3, sz, [3]float64{58, 92, 52}, .95)
			cv.disc(x-sz*.25, y-sz*.5, sz*.62, [3]float64{112, 150, 84}, .95)
		case 10:
			cv.line(x, y, x, y+sz*.7, 1, ink, .7)
			cv.disc(x, y-sz*.3, sz, [3]float64{38, 86, 54}, .95)
			cv.disc(x-sz*.25, y-sz*.5, sz*.6, [3]float64{84, 146, 88}, .95)
		case 15:
			cv.line(x, y, x, y+sz*.9, 1.2, [3]float64{92, 70, 48}, .8)
			cv.disc(x, y-sz*.3, sz, [3]float64{44, 112, 104}, .95)
			cv.disc(x-sz*.25, y-sz*.5, sz*.6, [3]float64{128, 204, 170}, .95)
			cv.disc(x+sz*.3, y-sz*.1, sz*.22, [3]float64{236, 214, 120}, .9)
		case 5:
			cv.line(x, y, x, y+sz*.6, 1, ink, .7)
			cv.tri(x-sz*.75, y, x, y-sz*1.9, x+sz*.75, y, [3]float64{52, 84, 62}, .95)
			cv.tri(x-sz*.75, y, x, y-sz*1.9, x, y, [3]float64{92, 128, 96}, .9)
		case 6:
			for k := 0; k < 5; k++ {
				a0, a1 := math.Pi*(.15+.7*float64(k)/5), math.Pi*(.15+.7*float64(k+1)/5)
				cv.line(x-sz*math.Cos(a0), y-sz*.45*math.Sin(a0), x-sz*math.Cos(a1), y-sz*.45*math.Sin(a1), .9, [3]float64{150, 112, 62}, .6)
			}
			for k := 0; k < 4; k++ {
				cv.blend(int(x+(r24uHash(uint64(k)+3, int(x), int(y))-.5)*sz*2.4), int(y+2+r24uHash(uint64(k)+9, int(x), int(y))*4), [3]float64{140, 104, 60}, .6)
			}
		case 7:
			cv.line(x, y, x-1.2, y-sz, .9, [3]float64{124, 116, 60}, .6)
			cv.line(x+1.5, y, x+2.2, y-sz*.9, .9, [3]float64{124, 116, 60}, .6)
		case 8:
			cv.line(x-sz, y, x+sz, y, .9, [3]float64{70, 104, 110}, .65)
			cv.line(x-sz*.5, y+2, x+sz*.6, y+2, .9, [3]float64{70, 104, 110}, .5)
			cv.line(x-1, y, x-1.4, y-sz, .9, [3]float64{74, 96, 52}, .7)
			cv.line(x+1.2, y, x+1.6, y-sz*.8, .9, [3]float64{74, 96, 52}, .7)
		case 9:
			a := g.h * math.Pi
			dx, dy := math.Cos(a), math.Sin(a)*.6
			for k := -1; k <= 1; k++ {
				ox, oy := -dy*float64(k)*2.2, dx*float64(k)*2.2
				cv.line(x+ox-dx*sz, y+oy-dy*sz, x+ox+dx*sz, y+oy+dy*sz, .9, [3]float64{150, 124, 64}, .5)
			}
		case 11:
			cv.line(x-sz, y, x, y-1.5, .9, [3]float64{130, 170, 196}, .6)
			cv.line(x, y-1.5, x+sz*.8, y+1, .9, [3]float64{130, 170, 196}, .6)
		case 12:
			cv.tri(x-sz, y, x-sz*.2, y-sz*.9, x+sz, y, [3]float64{140, 126, 108}, .9)
			cv.line(x-sz, y, x-sz*.2, y-sz*.9, .9, ink, .6)
			cv.line(x-sz*.2, y-sz*.9, x+sz, y, .9, ink, .6)
		case 13:
			cv.line(x, y, x, y-sz, 1, [3]float64{52, 40, 36}, .8)
			cv.line(x, y-sz*.6, x-sz*.5, y-sz*1.1, .9, [3]float64{52, 40, 36}, .8)
			cv.line(x, y-sz*.5, x+sz*.5, y-sz, .9, [3]float64{52, 40, 36}, .8)
		case 14:
			cv.line(x-sz, y-1, x-sz*.2, y+1, 1.2, [3]float64{222, 96, 40}, .75)
			cv.line(x-sz*.2, y+1, x+sz*.7, y-1.5, 1.2, [3]float64{222, 96, 40}, .75)
		}
	}
}

func (m *r24uMap) drawOrnaments(cv *r24uCanvas, s uint64) {
	rl := m.Rel
	CW, CH := rl.W, rl.H
	wave := [3]float64{78, 116, 136}
	for gy := 0; gy*30 < m.H; gy++ {
		for gx := 0; gx*38 < m.W; gx++ {
			x := float64(gx)*38 + r24uHash(s+51, gx, gy)*30
			y := float64(gy)*30 + r24uHash(s+52, gx, gy)*22
			if r24uHash(s+53, gx, gy) > .42 || r24uBil(rl.Sdf, CW, CH, x/r24uK, y/r24uK) > -3.2 || m.reg(x, y) != -1 || m.reg(x+8, y) != -1 {
				continue
			}
			cv.poly([][2]float64{{x, y}, {x + 2.5, y - 2}, {x + 5, y}, {x + 7.5, y - 2}, {x + 10, y}}, 1, wave, .5, 0, 0)
		}
	}
	if rl.Tmpl != nil {
		for _, qw := range rl.Tmpl.whirl {
			cx, cy := qw[0]*r24uK, qw[1]*r24uK
			if m.reg(cx, cy) != -1 {
				continue
			}
			for arm := 0; arm < 3; arm++ {
				var pts [][2]float64
				for k := 0; k <= 40; k++ {
					a := float64(k)*.24 + float64(arm)*2.094
					r := 3 + float64(k)*.95
					x, y := cx+r*math.Cos(a), cy+r*.8*math.Sin(a)
					if m.reg(x, y) != -1 {
						break
					}
					pts = append(pts, [2]float64{x, y})
				}
				cv.poly(pts, 1.3, [3]float64{52, 88, 112}, .7, 0, 0)
			}
			cv.disc(cx, cy, 3, [3]float64{40, 66, 90}, .8)
		}
	}

	bx, by, bs := 0.0, 0.0, -1
	for k := 0; k < 4; k++ {
		cx, cy := 96.0, 96.0
		if k%2 == 1 {
			cx = float64(m.W) - 96
		}
		if k >= 2 {
			cy = float64(m.H) - 96
		}
		n := 0
		for dy := -70; dy <= 70; dy += 7 {
			for dx := -70; dx <= 70; dx += 7 {
				if m.reg(cx+float64(dx), cy+float64(dy)) == -1 {
					n++
				}
			}
		}
		if k == 0 || k == 3 {
			n -= 70
		}
		if n > bs {
			bx, by, bs = cx, cy, n
		}
	}
	ink := [3]float64{66, 47, 30}
	for k := 0; k < 64; k++ {
		a0, a1 := float64(k)/64*2*math.Pi, float64(k+1)/64*2*math.Pi
		cv.line(bx+44*math.Cos(a0), by+44*math.Sin(a0), bx+44*math.Cos(a1), by+44*math.Sin(a1), 1.2, ink, .75)
		cv.line(bx+30*math.Cos(a0), by+30*math.Sin(a0), bx+30*math.Cos(a1), by+30*math.Sin(a1), .9, ink, .5)
	}
	for k := 0; k < 8; k++ {
		a := float64(k) * math.Pi / 4
		l := 50.0
		if k%2 == 1 {
			l = 27
		}
		tx, ty := bx+l*math.Sin(a), by-l*math.Cos(a)
		lx, ly := bx+6.5*math.Sin(a-math.Pi/2), by-6.5*math.Cos(a-math.Pi/2)
		rx, ry := bx+6.5*math.Sin(a+math.Pi/2), by-6.5*math.Cos(a+math.Pi/2)
		cv.tri(bx, by, lx, ly, tx, ty, [3]float64{240, 228, 196}, .95)
		cv.tri(bx, by, tx, ty, rx, ry, r24uTernV(k == 0, [3]float64{168, 44, 34}, [3]float64{84, 62, 42}), .95)
		cv.line(lx, ly, tx, ty, .9, ink, .8)
		cv.line(rx, ry, tx, ty, .9, ink, .8)
	}

	ny := by - 58
	cv.line(bx-4, ny+5, bx-4, ny-5, 1.5, ink, .9)
	cv.line(bx-4, ny-5, bx+4, ny+5, 1.5, ink, .9)
	cv.line(bx+4, ny+5, bx+4, ny-5, 1.5, ink, .9)

	for i := 0; i < m.W; i++ {
		for k := 0; k < 3; k++ {
			cv.blend(i, k, ink, .9)
			cv.blend(i, m.H-1-k, ink, .9)
		}
		cv.blend(i, 7, ink, .7)
		cv.blend(i, m.H-8, ink, .7)
	}
	for j := 0; j < m.H; j++ {
		for k := 0; k < 3; k++ {
			cv.blend(k, j, ink, .9)
			cv.blend(m.W-1-k, j, ink, .9)
		}
		cv.blend(7, j, ink, .7)
		cv.blend(m.W-8, j, ink, .7)
	}
}

func r24uTernV(c bool, a, b [3]float64) [3]float64 {
	if c {
		return a
	}
	return b
}

type r24uPolitics struct {
	Owner   []int
	Col     [][3]float64
	Rel     []int
	Me      int
	Capital []bool
	Value   []int
}

func (ps *r24uPolitics) owner(r int16) int {
	if r < 0 {
		return -1
	}
	return ps.Owner[r]
}

func (m *r24uMap) Compose(ps *r24uPolitics) []byte {
	out := make([]byte, len(m.Base))
	copy(out, m.Base)
	white := [3]float64{255, 250, 232}
	for p, r := range m.Reg {
		if r < 0 {
			continue
		}
		o := ps.Owner[r]
		d := float64(m.Bd[p])
		q := p * 4
		c := [3]float64{float64(out[q]), float64(out[q+1]), float64(out[q+2])}
		if o < 0 {
			if d < 1 && (p%m.W+p/m.W)%5 < 3 {
				c = r24uMix3(c, [3]float64{88, 66, 44}, .5)
				out[q], out[q+1], out[q+2] = uint8(c[0]), uint8(c[1]), uint8(c[2])
			}
			continue
		}
		fc := ps.Col[o]
		me := o == ps.Me
		dark := [3]float64{fc[0] * .42, fc[1] * .42, fc[2] * .42}
		c = r24uMix3(c, fc, ternF(me, .30, .17))
		if me && (p%m.W+p/m.W)%11 < 2 {
			c = r24uMix3(c, fc, .34)
		}
		if m.Bd[p] == 255 {

		} else if ps.owner(m.Bn[p]) != o {
			bw := ternF(me, 12, 8)
			if d < bw {
				k := 1 - d/bw
				c = r24uMix3(c, fc, k*k*ternF(me, .9, .72))
			}
			if d < 2 {
				c = r24uMix3(c, dark, .92)
			} else if me && d < 5 {
				c = r24uMix3(c, white, .86)
			} else if !me && d >= 3 && d < 4.5 {
				switch ps.Rel[o] {
				case -1:
					if (p%m.W+p/m.W)%8 < 5 {
						c = r24uMix3(c, [3]float64{214, 38, 30}, .9)
					}
				case 2:
					c = r24uMix3(c, [3]float64{60, 190, 80}, .85)
				}
			}
		} else if d < 1 && (p%m.W+p/m.W)%4 < 3 {
			c = r24uMix3(c, dark, .5)
		}
		out[q], out[q+1], out[q+2] = uint8(c[0]), uint8(c[1]), uint8(c[2])
	}
	cv := &r24uCanvas{W: m.W, H: m.H, Pix: out}
	for i := range m.Site {
		m.drawTown(cv, i, ps)
	}
	return out
}

func (m *r24uMap) drawTown(cv *r24uCanvas, i int, ps *r24uPolitics) {
	x, y := m.Site[i][0]*r24uK, m.Site[i][1]*r24uK
	ink := [3]float64{40, 28, 18}
	fc := [3]float64{236, 226, 198}
	if o := ps.Owner[i]; o >= 0 {
		fc = ps.Col[o]
	}
	if !ps.Capital[i] {
		r := 3.2
		if ps.Value[i] >= 3 {
			r = 4.4
		}
		cv.disc(x, y, r+1.4, ink, .95)
		cv.disc(x, y, r, [3]float64{246, 238, 214}, 1)
		cv.disc(x, y, r-1.6, fc, 1)
		if ps.Value[i] >= 3 {
			cv.disc(x, y, 1, ink, .9)
		}
		return
	}

	wall := [3]float64{240, 232, 208}
	box := func(x0, y0, x1, y1 float64, c [3]float64) {
		for Y := int(y0); Y < int(y1); Y++ {
			for X := int(x0); X < int(x1); X++ {
				cv.blend(X, Y, c, 1)
			}
		}
	}
	box(x-10, y-7, x+10, y+6, ink)
	box(x-9, y-6, x+9, y+5, wall)
	for _, tx := range []float64{-10, 6} {
		box(x+tx-1, y-12, x+tx+5, y+6, ink)
		box(x+tx, y-11, x+tx+4, y+5, wall)
	}
	box(x-2, y-1, x+2, y+5, ink)
	box(x-9, y+2, x+9, y+3, [3]float64{180, 168, 140})
	cv.line(x, y-7, x, y-21, 1.6, ink, 1)
	cv.tri(x+1, y-21, x+13, y-17.5, x+1, y-14, ink, 1)
	cv.tri(x+1.5, y-20, x+11, y-17.5, x+1.5, y-15, fc, 1)
}

func (m *r24uMap) Fx(ps *r24uPolitics, sel int) []byte {
	out := make([]byte, len(m.Base))
	set := func(p int, c [3]float64, a float64) {
		if a <= 0 {
			return
		}
		q := p * 4
		if float64(out[q+3]) >= a*255 {
			return
		}
		out[q], out[q+1], out[q+2], out[q+3] = uint8(c[0]*a), uint8(c[1]*a), uint8(c[2]*a), uint8(a*255)
	}
	var glow [3]float64
	if ps.Me >= 0 && ps.Me < len(ps.Col) {
		glow = r24uMix3(ps.Col[ps.Me], [3]float64{255, 255, 255}, .62)
	}
	gold := [3]float64{255, 218, 96}
	for p, r := range m.Reg {
		d := float64(m.Bd[p])
		if m.Bd[p] == 255 {
			if int(r) == sel && r >= 0 {
				set(p, gold, .13)
			}
			continue
		}
		o, on := ps.owner(r), ps.owner(m.Bn[p])
		if o == ps.Me && ps.Me >= 0 && on != o {
			set(p, glow, r24uSat(1-d/8))
		} else if on == ps.Me && ps.Me >= 0 && o != on && d < 6 {
			set(p, glow, .8*(1-d/6))
		}
		if int(r) == sel && r >= 0 {
			set(p, gold, math.Max(.13, 1-d/5))
		} else if int(m.Bn[p]) == sel && sel >= 0 && d < 3 {
			set(p, gold, .7*(1-d/3))
		}
	}
	return out
}

func r24uMini(w *ContinentWorld, ps *r24uPolitics) []byte {
	out := make([]byte, w.Width*w.Height*4)
	for i, id := range w.Cells {
		c := [3]float64{58, 84, 98}
		if id >= 0 {
			c = [3]float64{176, 160, 124}
			if o := ps.Owner[id]; o >= 0 {
				c = r24uMix3(ps.Col[o], [3]float64{40, 34, 28}, ternF(o == ps.Me, 0, .45))
			}
			edge := false
			continentNeighbours(i, func(j int) {
				if ps.owner(w.Cells[j]) != ps.Owner[id] || w.Cells[j] < 0 {
					edge = true
				}
			})
			if edge {
				if ps.Owner[id] == ps.Me && ps.Me >= 0 {
					c = [3]float64{255, 255, 255}
				} else {
					c = r24uMix3(c, [3]float64{20, 16, 12}, .55)
				}
			}
		}
		out[i*4], out[i*4+1], out[i*4+2], out[i*4+3] = uint8(c[0]), uint8(c[1]), uint8(c[2]), 255
	}
	return out
}
