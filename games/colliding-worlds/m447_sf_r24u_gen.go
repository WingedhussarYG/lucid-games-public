package main

import (
	"math"
	"math/rand"
)

type r24uPt struct{ x, y, r float64 }

type r24uRange struct {
	pts []r24uPt
	h   float64
}

type r24uZone struct {
	x, y, rx, ry float64
	env          string
	p            int
}

type r24uLabel struct {
	name string
	x, y float64
	kind int
}

type r24uTemplate struct {
	land, cut [][]r24uPt
	ranges    []r24uRange
	zones     []r24uZone
	labels    []r24uLabel
	volcano   [][2]float64
	whirl     [][2]float64
	bothCold  bool
	mixed     bool

	rough, warp, squeeze, polar float64
	east                        *r24uTemplate
}

func (t *r24uTemplate) coldLat(lat float64) float64 {
	if t != nil && t.polar > 0 {
		return lat / t.polar
	}
	return lat
}

func r24uP(v ...float64) []r24uPt {
	var out []r24uPt
	for i := 0; i+2 < len(v); i += 3 {
		out = append(out, r24uPt{v[i], v[i+1], v[i+2]})
	}
	return out
}

func r24uTemplateFor(seed int64, kind int) *r24uTemplate {
	rng := rand.New(rand.NewSource(seed*7919 + int64(kind)*104729 + 24))
	_, id, _, variant := r24vPick(rng, kind)
	return r24vBuild(id, variant, false)
}
func r24uHash(seed uint64, x, y int) float64 {
	h := seed + uint64(int64(x))*0x9e3779b185ebca87 + uint64(int64(y))*0xc2b2ae3d27d4eb4f
	h = (h ^ (h >> 30)) * 0xbf58476d1ce4e5b9
	h = (h ^ (h >> 27)) * 0x94d049bb133111eb
	return float64((h^(h>>31))&0xffffff) / float64(0xffffff)
}

func r24uNoise(seed uint64, x, y float64) float64 {
	fx, fy := math.Floor(x), math.Floor(y)
	ix, iy := int(fx), int(fy)
	tx, ty := x-fx, y-fy
	tx, ty = tx*tx*(3-2*tx), ty*ty*(3-2*ty)
	a, b := r24uHash(seed, ix, iy), r24uHash(seed, ix+1, iy)
	c, d := r24uHash(seed, ix, iy+1), r24uHash(seed, ix+1, iy+1)
	return ((a+(b-a)*tx)+((c+(d-c)*tx)-(a+(b-a)*tx))*ty)*2 - 1
}

func r24uFbm(seed uint64, x, y float64, oct int) float64 {
	s, amp, norm := 0.0, 1.0, 0.0
	for o := 0; o < oct; o++ {
		s += amp * r24uNoise(seed+uint64(o)*977, x, y)
		norm += amp
		amp *= .5
		x, y = x*2+17.3, y*2+9.1
	}
	return s / norm
}

func r24uSegF(s []r24uPt, x, y float64) float64 {
	best := -1e9
	if len(s) == 1 {
		return 1 - math.Hypot(x-s[0].x, y-s[0].y)/s[0].r
	}
	for i := 0; i+1 < len(s); i++ {
		a, b := s[i], s[i+1]
		dx, dy := b.x-a.x, b.y-a.y
		t := 0.0
		if l := dx*dx + dy*dy; l > 0 {
			t = math.Max(0, math.Min(1, ((x-a.x)*dx+(y-a.y)*dy)/l))
		}
		f := 1 - math.Hypot(x-a.x-dx*t, y-a.y-dy*t)/(a.r+(b.r-a.r)*t)
		if f > best {
			best = f
		}
	}
	return best
}

func r24uTemplateField(seed int64, t *r24uTemplate) (landness, ridge []float32) {
	W, H := continentWidth, continentHeight
	landness, ridge = make([]float32, W*H), make([]float32, W*H)
	s := uint64(seed)*0x9e3779b97f4a7c15 + 0x24
	rough, warp := .56, 10.0
	if t.rough > 0 {
		rough = t.rough
	}
	if t.warp > 0 {
		warp = t.warp
	}
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			fx, fy := float64(x), float64(y)

			wx := fx + warp*r24uFbm(s+11, fx/46, fy/46, 2)
			wy := fy + warp*r24uFbm(s+12, fx/46, fy/46, 2)
			f := -1e9
			tt, qx := t, wx
			if t.east != nil && wx >= float64(W)/2 {
				tt = t.east
			}
			if t.east != nil && t.squeeze > 0 {
				c := float64(W) / 4
				if tt == t.east {
					c = float64(W) * 3 / 4
				}
				qx = float64(W)/2 + (wx-c)*t.squeeze
			}
			for _, sh := range tt.land {
				if v := r24uSegF(sh, qx, wy); v > f {
					f = v
				}
			}
			if f > 1 {
				f = 1
			}
			for _, sh := range tt.cut {
				if v := r24uSegF(sh, qx, wy); v > 0 && -v*1.3 < f {
					f = -v * 1.3
				}
			}
			if t.east != nil {
				if v := 1 - math.Abs(wx-float64(W)/2)/9; v > 0 && -v*1.3 < f {
					f = -v * 1.3
				}
				if t.squeeze > 0 {
					d := math.Abs(wx-float64(W)/2) + 7*r24uFbm(s+17, fx/18, fy/18, 3)
					f -= math.Max(0, 19-d) * .11
				}
			}
			if f > -1.2 {
				f += rough * r24uFbm(s+13, fx/34, fy/34, 5)
			}
			if f > -.9 && f < .7 {

				if fj := 1 - math.Abs(r24uFbm(s+15, fx/15, fy/15, 3))*5; fj > 0 {
					f -= .5 * fj * math.Max(0, 1-math.Abs(f-.15)/.6)
				}

				if is := r24uFbm(s+16, fx/8, fy/8, 3); is > .2 && f < .1 {
					f += (is - .2) * 1.7 * math.Max(0, math.Min(1, (f+.75)/.5))
				}
			}

			e := math.Min(math.Min(fx-4, float64(W-5)-fx), math.Min(fy-4, float64(H-5)-fy))
			if e < 6 {
				f -= (6 - e) * .22
			}
			landness[y*W+x] = float32(f)
			if f > -.3 {
				r := 0.0
				for _, rg := range tt.ranges {
					if v := r24uSegF(rg.pts, qx, wy); v > 0 {
						r = math.Max(r, rg.h*(1-(1-v)*(1-v)))
					}
				}
				if r > 0 {
					r *= .48 + .52*(1-math.Abs(r24uFbm(s+14, fx/9, fy/9, 3))*1.7)
				}
				ridge[y*W+x] = float32(math.Max(0, r))
			}
		}
	}
	return
}

type r24uRelief struct {
	W, H   int
	Seed   int64
	Land   []bool
	Sdf    []float32
	Elev   []float32
	Down   []int32
	Flux   []float32
	Tmpl   *r24uTemplate
	RiverT float32
	Decor  []float32
}

func r24uChamfer(d []float32, W, H int) {
	const a, b = 1, 1.4142
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			i := y*W + x
			v := d[i]
			if x > 0 && d[i-1]+a < v {
				v = d[i-1] + a
			}
			if y > 0 {
				if d[i-W]+a < v {
					v = d[i-W] + a
				}
				if x > 0 && d[i-W-1]+b < v {
					v = d[i-W-1] + b
				}
				if x+1 < W && d[i-W+1]+b < v {
					v = d[i-W+1] + b
				}
			}
			d[i] = v
		}
	}
	for y := H - 1; y >= 0; y-- {
		for x := W - 1; x >= 0; x-- {
			i := y*W + x
			v := d[i]
			if x+1 < W && d[i+1]+a < v {
				v = d[i+1] + a
			}
			if y+1 < H {
				if d[i+W]+a < v {
					v = d[i+W] + a
				}
				if x+1 < W && d[i+W+1]+b < v {
					v = d[i+W+1] + b
				}
				if x > 0 && d[i+W-1]+b < v {
					v = d[i+W-1] + b
				}
			}
			d[i] = v
		}
	}
}

func r24uSDF(land []bool, W, H int) []float32 {
	in, out := make([]float32, W*H), make([]float32, W*H)
	for i, l := range land {
		if l {
			out[i] = 1e6
		} else {
			in[i] = 1e6
		}
	}
	r24uChamfer(in, W, H)
	r24uChamfer(out, W, H)
	sdf := make([]float32, W*H)
	for i, l := range land {
		if l {
			sdf[i] = out[i] - .5
		} else {
			sdf[i] = -(in[i] - .5)
		}
	}
	return sdf
}

type r24uHeap struct {
	k []float32
	v []int32
}

func (h *r24uHeap) push(k float32, v int32) {
	h.k, h.v = append(h.k, k), append(h.v, v)
	i := len(h.k) - 1
	for i > 0 {
		p := (i - 1) / 2
		if h.k[p] < h.k[i] || h.k[p] == h.k[i] && h.v[p] <= h.v[i] {
			break
		}
		h.k[p], h.k[i], h.v[p], h.v[i] = h.k[i], h.k[p], h.v[i], h.v[p]
		i = p
	}
}
func (h *r24uHeap) less(a, b int) bool {
	return h.k[a] < h.k[b] || h.k[a] == h.k[b] && h.v[a] < h.v[b]
}
func (h *r24uHeap) pop() (float32, int32) {
	k, v := h.k[0], h.v[0]
	n := len(h.k) - 1
	h.k[0], h.v[0] = h.k[n], h.v[n]
	h.k, h.v = h.k[:n], h.v[:n]
	i := 0
	for {
		l, r, m := 2*i+1, 2*i+2, i
		if l < n && h.less(l, m) {
			m = l
		}
		if r < n && h.less(r, m) {
			m = r
		}
		if m == i {
			break
		}
		h.k[m], h.k[i], h.v[m], h.v[i] = h.k[i], h.k[m], h.v[i], h.v[m]
		i = m
	}
	return k, v
}

var r24uDir8 = [8][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}}

func r24uBuildRelief(seed int64, land []bool, ridge, bonus []float32, t *r24uTemplate) *r24uRelief {
	W, H := continentWidth, continentHeight
	rl := &r24uRelief{W: W, H: H, Seed: seed, Land: land, Tmpl: t, RiverT: 42}
	rl.Sdf = r24uSDF(land, W, H)
	rl.Elev = make([]float32, W*H)
	s := uint64(seed)*0x9e3779b97f4a7c15 + 0x77
	for i, l := range land {
		if !l {
			continue
		}
		x, y := float64(i%W), float64(i/W)
		d := float64(rl.Sdf[i])
		e := .08 + .22*math.Min(1, d/18) + .15*r24uFbm(s, x/17, y/17, 3) + .05*r24uFbm(s+2, x/5, y/5, 2)
		if ridge != nil {
			e += float64(ridge[i]) * .78 * math.Min(1, (d+1.5)/4)
		} else {
			m := math.Max(0, math.Min(1, (r24uFbm(s+5, x/40, y/40, 2)-.12)*3))
			r := 1 - math.Abs(r24uFbm(s+6, x/13, y/13, 3))*1.8
			e += m * math.Max(0, r) * .56 * math.Min(1, d/5)
		}
		if bonus != nil {
			e += float64(bonus[i]) * math.Min(1, d/3)
		}
		rl.Elev[i] = float32(math.Max(.02, math.Min(1, e)))
	}

	rl.Down = make([]int32, W*H)
	rl.Flux = make([]float32, W*H)
	done := make([]bool, W*H)
	var hp r24uHeap
	for i, l := range land {
		rl.Down[i] = -1
		if l {
			continue
		}
		done[i] = true
		x, y := i%W, i/W
		for _, d := range r24uDir8[:4] {
			xx, yy := x+d[0], y+d[1]
			if xx >= 0 && yy >= 0 && xx < W && yy < H && land[yy*W+xx] {
				hp.push(0, int32(i))
				break
			}
		}
	}
	order := make([]int32, 0, W*H/2)
	for len(hp.k) > 0 {
		k, ci := hp.pop()
		i := int(ci)
		x, y := i%W, i/W
		for di, d := range r24uDir8 {
			xx, yy := x+d[0], y+d[1]
			if xx < 0 || yy < 0 || xx >= W || yy >= H {
				continue
			}
			j := yy*W + xx
			if done[j] {
				continue
			}
			done[j] = true
			rl.Down[j] = int32(i)
			order = append(order, int32(j))
			e := rl.Elev[j]
			if di >= 4 {
				e += .004
			}
			if e < k {
				e = k + .0004 + .004*float32(r24uHash(s+9, xx, yy))
			}
			hp.push(e, int32(j))
		}
	}
	for i := len(order) - 1; i >= 0; i-- {
		j := order[i]
		rl.Flux[j] += .6 + rl.Elev[j]*1.2
		if d := rl.Down[j]; d >= 0 && land[d] {
			rl.Flux[d] += rl.Flux[j]
		}
	}
	return rl
}

func (rl *r24uRelief) river(i int) bool { return rl.Land[i] && rl.Flux[i] >= rl.RiverT }

func r24uGenerate(seed int64, t *r24uTemplate, count int, w *ContinentWorld, rng *rand.Rand) {
	W, H := w.Width, w.Height
	landness, ridge := r24uTemplateField(seed, t)
	land := make([]bool, W*H)
	for i, f := range landness {
		x, y := i%W, i/W
		land[i] = f > 0 && x > 3 && x < W-4 && y > 3 && y < H-4
		w.Cells[i] = -1
	}

	comp := make([]int, W*H)
	for i := range comp {
		comp[i] = -1
	}
	var components [][]int
	for i, b := range land {
		if !b || comp[i] >= 0 {
			continue
		}
		id := len(components)
		q := []int{i}
		comp[i] = id
		for h := 0; h < len(q); h++ {
			continentNeighbours(q[h], func(j int) {
				if land[j] && comp[j] < 0 {
					comp[j] = id
					q = append(q, j)
				}
			})
		}
		components = append(components, q)
	}

	for i := range comp {
		comp[i] = -1
	}
	var kept [][]int
	used := make([]bool, len(components))
	for len(kept) < 8 {
		best := -1
		for i, c := range components {
			if !used[i] && len(c) >= 110 && (best < 0 || len(c) > len(components[best])) {
				best = i
			}
		}
		if best < 0 {
			break
		}
		used[best] = true
		for _, j := range components[best] {
			comp[j] = len(kept)
		}
		kept = append(kept, components[best])
	}
	if len(kept) == 0 {
		var c []int
		for y := 25; y < 135; y++ {
			for x := 35; x < 220; x++ {
				comp[y*W+x] = 0
				c = append(c, y*W+x)
			}
		}
		kept = [][]int{c}
	}
	for i := range land {
		land[i] = comp[i] >= 0
	}
	rl := r24uBuildRelief(seed, land, ridge, nil, t)

	var seeds []int
	for _, c := range kept {
		best, bd := c[0], float32(-1)
		for _, j := range c {
			if d := rl.Sdf[j] - rl.Elev[j]*4; d > bd {
				best, bd = j, d
			}
		}
		seeds = append(seeds, best)
	}
	dist := make([]float32, W*H)
	for i := range dist {
		dist[i] = 1e9
	}
	upd := func(s int) {
		sx, sy := s%W, s/W
		for _, j := range kept[comp[s]] {
			dx, dy := float32(j%W-sx), float32(j/W-sy)
			if d := dx*dx + dy*dy; d < dist[j] {
				dist[j] = d
			}
		}
	}
	for _, s := range seeds {
		upd(s)
	}
	for len(seeds) < count {
		best, score := -1, float32(-1)
		for i, c := range comp {
			if c < 0 {
				continue
			}

			sc := dist[i] * (1 - .45*rl.Elev[i])
			if rl.Sdf[i] < 2 {
				sc *= .55 + .2*rl.Sdf[i]
			}
			if sc > score {
				best, score = i, sc
			}
		}
		seeds = append(seeds, best)
		upd(best)
	}

	cost := make([]float32, W*H)
	for i := range cost {
		cost[i] = 1e9
	}
	var hp r24uHeap
	for id, s := range seeds {
		cost[s] = 0
		w.Cells[s] = int16(id)
		hp.push(0, int32(s))
	}
	for len(hp.k) > 0 {
		k, ci := hp.pop()
		i := int(ci)
		if k > cost[i] {
			continue
		}
		continentNeighbours(i, func(j int) {
			if comp[j] < 0 {
				return
			}
			c := k + 1 + 7*float32(math.Max(0, float64(rl.Elev[j])-.42))
			if rl.river(j) {
				c += 2.2
			}
			if c < cost[j] {
				cost[j] = c
				w.Cells[j] = w.Cells[i]
				hp.push(c, int32(j))
			}
		})
	}

	r24uFixRegions(w, seeds, comp)
	w.Regions = make([]GxRegion, count)
	w.Terrain = make([]ContinentTerrain, count)
	names := append([]string(nil), gxPlanetNames...)
	rng.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
	sites := r24uSites(w.Cells, count, rl)

	sum, cnt := make([]float64, count), make([]float64, count)
	for i, id := range w.Cells {
		if id >= 0 {
			sum[id] += float64(rl.Elev[i])
			cnt[id]++
		}
	}
	s := uint64(seed)*0x9e3779b97f4a7c15 + 0xb10e
	for id := range seeds {
		c := sites[id]
		x, y := c%W, c/W
		fx, fy := float64(x), float64(y)
		lat := fy / float64(H)
		temp := lat
		if t.bothCold {
			temp = 1 - math.Abs(lat*2-1)
		}
		temp += .07 * r24uFbm(s+1, fx/40, fy/40, 2)
		moist := .5 + .5*r24uFbm(s+2, fx/34, fy/34, 3) + .12*math.Max(0, 1-float64(rl.Sdf[c])/8)
		h := r24uHash(s+3, x, y)
		env := "e_temperate"
		switch {
		case t.coldLat(temp) < .17:
			env = "e_ice"
		case sum[id]/cnt[id] > .43:
			env = "e_mining"
		case temp > .62 && moist < .5:
			env = "e_desert"
		case temp > .5 && moist > .68:
			env = "e_jungle"
		case h > .955:
			env = "e_zikikar"
		case moist > .52 && sum[id]/cnt[id] < .3:
			env = "e_agri"
		case moist > .74:
			env = "e_jungle"
		case moist < .3:
			env = "e_desert"
		}
		if t.mixed {
			n := int((r24uFbm(s+4, fx/26, fy/26, 2)*.5+.5)*9+h*2) % 6
			env = []string{"e_forge", "e_mining", "e_zikikar", "e_desert", "e_ice", "e_temperate"}[n]
		}
		for _, z := range t.zones {
			dx, dy := (fx-z.x)/z.rx, (fy-z.y)/z.ry
			if dx*dx+dy*dy < 1 && int(h*100) < z.p && (env != "e_ice" || z.env == "e_forge") {
				env = z.env
			}
		}
		w.Regions[id] = GxRegion{Name: names[id%len(names)] + " " + gxRegionNames[(id/len(names)+id)%len(gxRegionNames)], Owner: -1, X: (fx + .5) / float64(W), Y: (fy + .5) / float64(H), Value: 1 + rng.Intn(3)}
		w.Terrain[id] = ContinentTerrain{Env: env, Landmass: comp[c]}
	}
}

func r24uFixRegions(w *ContinentWorld, seeds []int, comp []int) {
	ok := make([]bool, len(w.Cells))
	q := make([]int, 0, len(w.Cells)/2)
	for id, s := range seeds {
		if w.Cells[s] != int16(id) {
			w.Cells[s] = int16(id)
		}
		ok[s] = true
		q = append(q, s)
	}
	for h := 0; h < len(q); h++ {
		i := q[h]
		continentNeighbours(i, func(j int) {
			if !ok[j] && w.Cells[j] == w.Cells[i] {
				ok[j] = true
				q = append(q, j)
			}
		})
	}

	for h := 0; h < len(q); h++ {
		i := q[h]
		continentNeighbours(i, func(j int) {
			if !ok[j] && comp[j] >= 0 {
				ok[j] = true
				w.Cells[j] = w.Cells[i]
				q = append(q, j)
			}
		})
	}
}

func r24uSites(cells []int16, count int, rl *r24uRelief) []int {
	W := continentWidth
	d := make([]float32, len(cells))
	for i, id := range cells {
		if id < 0 {
			continue
		}
		d[i] = 1e6
		continentNeighbours(i, func(j int) {
			if cells[j] != id {
				d[i] = 0
			}
		})
	}
	r24uChamfer(d, W, len(cells)/W)
	sites := make([]int, count)
	best := make([]float32, count)
	for i := range best {
		best[i], sites[i] = -1e9, -1
	}
	for i, id := range cells {
		if id < 0 {
			continue
		}
		sc := d[i] - 5*float32(math.Max(0, float64(rl.Elev[i])-.4))
		if rl.river(i) {
			sc -= 1.5
		}
		if sc > best[id] {
			best[id], sites[id] = sc, i
		}
	}
	return sites
}
