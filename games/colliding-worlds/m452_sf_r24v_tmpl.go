package main

import (
	"fmt"
	"math"
	"math/rand"
)

type r24vDef struct {
	id    int
	name  string
	insp  string
	cats  []int
	core  int
	build func(rng *rand.Rand) *r24uTemplate
	half  func(rng *rand.Rand) *r24uTemplate
}

var r24vForce = [3]int{0, 0, -1}

var r24vDefs = []r24vDef{
	{1, "잔물결 단층", "잔물결 단층", []int{3}, 1, func(rng *rand.Rand) *r24uTemplate {
		return publicShelf(1, "잔물결 단층", [][]r24uPt{r24uP(29, 57, 21, 57, 46, 30, 86, 67, 21, 120, 79, 14), r24uP(100, 123, 24, 137, 110, 19, 163, 95, 16, 191, 82, 21, 217, 93, 17), r24uP(172, 39, 19, 192, 26, 13)}, rng)
	}, nil},
	{2, "물총새 여울", "물총새 여울", []int{4}, 1, func(rng *rand.Rand) *r24uTemplate {
		return publicShelf(2, "물총새 여울", [][]r24uPt{r24uP(32, 46, 16, 56, 58, 20), r24uP(87, 41, 16, 114, 63, 15), r24uP(80, 112, 23, 104, 97, 13), r24uP(135, 91, 17, 150, 114, 16), r24uP(165, 43, 19, 190, 50, 17), r24uP(199, 104, 18, 225, 120, 12)}, rng)
	}, nil},
	{3, "그늘강 상류", "그늘강 상류", []int{2}, 1, func(rng *rand.Rand) *r24uTemplate {
		return publicShelf(3, "그늘강 상류", [][]r24uPt{r24uP(38, 84, 29, 72, 73, 26, 99, 60, 28, 135, 74, 26, 177, 55, 22), r24uP(74, 75, 18, 70, 101, 18, 97, 124, 19), r24uP(154, 76, 16, 169, 101, 21, 208, 118, 27)}, rng)
	}, nil},
	{4, "벼랑새 평원", "벼랑새 평원", []int{2}, 1, func(rng *rand.Rand) *r24uTemplate {
		return publicShelf(4, "벼랑새 평원", [][]r24uPt{r24uP(30, 117, 22, 65, 100, 25, 85, 63, 18), r24uP(92, 63, 23, 123, 86, 26, 157, 76, 24, 181, 50, 19), r24uP(174, 41, 20, 202, 42, 26, 225, 62, 19)}, rng)
	}, nil},
	{5, "아른소금 고원", "아른소금 고원", []int{5}, 1, func(rng *rand.Rand) *r24uTemplate {
		return publicShelf(5, "아른소금 고원", [][]r24uPt{r24uP(45, 45, 24, 73, 61, 27, 115, 54, 24, 157, 36, 21), r24uP(91, 64, 22, 96, 105, 22, 140, 124, 21), r24uP(144, 124, 20, 174, 96, 31, 212, 92, 18)}, rng)
	}, nil},
	{6, "박달곶", "박달곶", []int{1}, 1, func(rng *rand.Rand) *r24uTemplate {
		return publicShelf(6, "박달곶", [][]r24uPt{r24uP(39, 120, 20, 69, 102, 27, 97, 71, 23, 136, 60, 21, 161, 36, 18), r24uP(90, 81, 15, 70, 53, 19, 44, 43, 13), r24uP(154, 114, 23, 183, 102, 18, 219, 90, 17)}, rng)
	}, nil},
	{7, "반달우물 분지", "반달우물 분지", []int{2}, 1, func(rng *rand.Rand) *r24uTemplate {
		return publicShelf(7, "반달우물 분지", [][]r24uPt{r24uP(47, 57, 25, 83, 46, 30, 119, 57, 24), r24uP(79, 52, 21, 67, 84, 20, 84, 115, 24, 120, 124, 21, 153, 110, 24), r24uP(158, 100, 21, 175, 67, 23, 212, 63, 23)}, rng)
	}, nil},
	{8, "검푸른 이랑", "검푸른 이랑", []int{5}, 1, func(rng *rand.Rand) *r24uTemplate {
		return publicShelf(8, "검푸른 이랑", [][]r24uPt{r24uP(35, 80, 21, 65, 68, 28, 94, 87, 23, 127, 80, 28), r24uP(104, 79, 24, 121, 47, 20, 154, 32, 16), r24uP(128, 85, 20, 164, 106, 23, 199, 115, 21, 219, 103, 12)}, rng)
	}, nil},
	{9, "솔방울 군도", "솔방울 군도", []int{4}, 1, func(rng *rand.Rand) *r24uTemplate {
		return publicShelf(9, "솔방울 군도", [][]r24uPt{r24uP(31, 74, 17, 53, 55, 19), r24uP(67, 107, 20, 95, 117, 16), r24uP(101, 50, 19, 129, 71, 16), r24uP(155, 98, 17, 174, 83, 16), r24uP(179, 40, 20, 207, 55, 18), r24uP(208, 122, 17)}, rng)
	}, nil},
	{10, "메아릿돌 지협", "메아릿돌 지협", []int{5}, 1, func(rng *rand.Rand) *r24uTemplate {
		return publicShelf(10, "메아릿돌 지협", [][]r24uPt{r24uP(37, 92, 30, 65, 113, 25, 100, 113, 20, 124, 90, 11), r24uP(127, 87, 12, 141, 62, 20, 168, 44, 27, 206, 54, 25), r24uP(152, 65, 19, 170, 88, 19, 205, 91, 14)}, rng)
	}, nil},
	{11, "횃불둑", "횃불둑", []int{1}, 1, func(rng *rand.Rand) *r24uTemplate {
		return publicShelf(11, "횃불둑", [][]r24uPt{r24uP(29, 58, 16, 62, 66, 19, 93, 87, 25, 124, 111, 24, 158, 111, 24, 192, 82, 18), r24uP(65, 75, 13, 59, 107, 16), r24uP(160, 102, 14, 160, 74, 16, 176, 46, 19, 206, 38, 14)}, rng)
	}, nil},
	{12, "비늘자갈 협만", "비늘자갈 협만", []int{6, 2}, 1, func(rng *rand.Rand) *r24uTemplate {
		return publicShelf(12, "비늘자갈 협만", [][]r24uPt{r24uP(38, 92, 28, 70, 62, 24, 95, 44, 21, 123, 50, 17), r24uP(77, 72, 17, 100, 97, 14, 119, 103, 11), r24uP(147, 115, 23, 172, 88, 22, 193, 71, 20, 217, 81, 17)}, rng)
	}, nil},
	{13, "새벽종 환초", "새벽종 환초", []int{6}, 1, func(rng *rand.Rand) *r24uTemplate {
		return publicShelf(13, "새벽종 환초", [][]r24uPt{r24uP(39, 56, 16, 62, 74, 18), r24uP(71, 114, 20, 93, 121, 13), r24uP(107, 64, 15, 131, 53, 20), r24uP(137, 103, 18, 165, 115, 22), r24uP(182, 54, 18, 205, 74, 16), r24uP(208, 107, 12)}, rng)
	}, nil},
	{14, "높은밀물 곶", "높은밀물 곶", []int{3, 1}, 1, func(rng *rand.Rand) *r24uTemplate {
		return publicShelf(14, "높은밀물 곶", [][]r24uPt{r24uP(34, 105, 23, 67, 88, 26, 85, 56, 21, 111, 40, 18), r24uP(65, 91, 15, 82, 115, 14), r24uP(136, 117, 18, 167, 102, 23, 179, 73, 31, 204, 51, 19, 222, 59, 13)}, rng)
	}, nil},
}

func r24vDefOf(id int) *r24vDef {
	if id >= 1 && id <= len(r24vDefs) {
		return &r24vDefs[id-1]
	}
	return nil
}

func r24vValid(w *ContinentWorld) bool {
	return r24vDefOf(w.Tmpl) != nil && (w.Tmpl2 == 0 || r24vDefOf(w.Tmpl2) != nil && w.Tmpl2 != w.Tmpl) && w.Var >= 0
}

func r24vKindOf(kind, tmpl, tmpl2 int) int {
	d := r24vDefOf(tmpl)
	if d == nil {
		return clampi(kind, 1, len(continentKinds)-1)
	}
	for _, c := range d.cats {
		if c == kind {
			return kind
		}
	}
	if tmpl2 > 0 {
		return 3
	}
	return d.cats[0]
}

func r24vPick(rng *rand.Rand, kind int) (k, tmpl, tmpl2, vr int) {
	var pool []int
	for _, d := range r24vDefs {
		for _, c := range d.cats {
			if kind == 0 || c == kind {
				pool = append(pool, d.id)
				break
			}
		}
	}
	if len(pool) == 0 {
		pool = []int{1}
	}
	tmpl = pool[rng.Intn(len(pool))]
	blend := rng.Intn(100)
	if kind == 0 && blend < 22 || kind == 3 && blend < 40 {
		tmpl2 = 1 + rng.Intn(len(r24vDefs))
		if kind == 3 {
			tmpl = 1 + rng.Intn(len(r24vDefs))
		}
		if tmpl2 == tmpl {
			tmpl2 = tmpl%len(r24vDefs) + 1
		}
	}
	vr = rng.Intn(1 << 20)
	return r24vKindOf(kind, tmpl, tmpl2), tmpl, tmpl2, vr
}

func r24vTitle(w *ContinentWorld) string {
	k := continentKinds[clampi(w.Kind, 1, len(continentKinds)-1)]
	if w.Version < 3 || r24vDefOf(w.Tmpl) == nil {
		return k
	}
	return fmt.Sprintf("%s · %s", k, r24vSubtitle(w))
}

func r24vSubtitle(w *ContinentWorld) string {
	a, b := r24vDefOf(w.Tmpl), r24vDefOf(w.Tmpl2)
	if a == nil {
		return ""
	}
	if b == nil {
		return a.name
	}
	return fmt.Sprintf("%s / %s", a.name, b.name)
}

func r24vTemplateOf(w *ContinentWorld) *r24uTemplate {
	if w.Tmpl2 <= 0 || r24vDefOf(w.Tmpl2) == nil {
		return r24vBuild(w.Tmpl, w.Var, false)
	}
	t, e := r24vBuild(w.Tmpl, w.Var, true), r24vBuild(w.Tmpl2, w.Var^0x5bd1e, true)

	half := float64(continentWidth) / 2
	pol := func(p float64) float64 {
		if p <= 0 {
			return 1
		}
		return p
	}
	out := &r24uTemplate{land: t.land, cut: t.cut, ranges: t.ranges, east: e, rough: t.rough, warp: t.warp, squeeze: r24vSqueeze,
		bothCold: t.bothCold || e.bothCold, polar: (pol(t.polar) + pol(e.polar)) / 2}
	for i, p := range []*r24uTemplate{t, e} {
		c := half / 2
		if i == 1 {
			c = half * 3 / 2
		}
		mx := func(x float64) float64 { return c + (x-half)/r24vSqueeze }
		in := func(x, m float64) bool { return math.Abs(x-c) < half/2-m }
		for _, z := range p.zones {
			z.x, z.rx = mx(z.x), z.rx/r24vSqueeze
			if in(z.x, 0) {
				out.zones = append(out.zones, z)
			}
		}
		for _, l := range p.labels {
			l.x = mx(l.x)
			if in(l.x, 14) {
				out.labels = append(out.labels, l)
			}
		}
		for _, v := range p.volcano {
			if v[0] = mx(v[0]); in(v[0], 4) {
				out.volcano = append(out.volcano, v)
			}
		}
		for _, v := range p.whirl {
			if v[0] = mx(v[0]); in(v[0], 6) {
				out.whirl = append(out.whirl, v)
			}
		}
	}
	out.labels = append(out.labels, r24uLabel{"가름 바다", half, 80, 0})
	return out
}

const r24vSqueeze = 1.75

func r24vMap(t *r24uTemplate, k float64, fn func(x, y float64) (float64, float64)) {
	sh := func(s [][]r24uPt) {
		for i := range s {
			for j := range s[i] {
				s[i][j].x, s[i][j].y = fn(s[i][j].x, s[i][j].y)
				s[i][j].r *= k
			}
		}
	}
	sh(t.land)
	sh(t.cut)
	for i := range t.ranges {
		for j := range t.ranges[i].pts {
			p := &t.ranges[i].pts[j]
			p.x, p.y = fn(p.x, p.y)
			p.r *= math.Max(k, .8)
		}
	}
	for i := range t.zones {
		z := &t.zones[i]
		z.x, z.y = fn(z.x, z.y)
		z.rx, z.ry = z.rx*k, z.ry*k
	}
	for i := range t.labels {
		t.labels[i].x, t.labels[i].y = fn(t.labels[i].x, t.labels[i].y)
	}
	for i := range t.volcano {
		t.volcano[i][0], t.volcano[i][1] = fn(t.volcano[i][0], t.volcano[i][1])
	}
	for i := range t.whirl {
		t.whirl[i][0], t.whirl[i][1] = fn(t.whirl[i][0], t.whirl[i][1])
	}
}

func r24vBuild(id, vr int, half bool) *r24uTemplate {
	d := r24vDefOf(id)
	if d == nil {
		d = &r24vDefs[0]
	}
	rng := rand.New(rand.NewSource(int64(d.id)*1000003 + int64(vr)*7919 + 24))
	t := d.build(rng)
	if half && d.half != nil {
		t = d.half(rng)
	}

	mirror := vr&1 == 1
	ang := (rng.Float64()*2 - 1) * .085
	k := .93 + rng.Float64()*.12
	ox, oy := (rng.Float64()*2-1)*5, (rng.Float64()*2-1)*4
	cs, sn := math.Cos(ang), math.Sin(ang)
	cx, cy := float64(continentWidth)/2, float64(continentHeight)/2
	r24vMap(t, k, func(x, y float64) (float64, float64) {
		if mirror {
			x = 2*cx - x
		}
		x, y = (x-cx)*k, (y-cy)*k
		return cx + x*cs - y*sn + ox, cy + x*sn + y*cs + oy
	})

	jx := func(s [][]r24uPt, dd float64) {
		for i := range s {
			px, py, pk := (rng.Float64()*2-1)*dd, (rng.Float64()*2-1)*dd*.8, .88+rng.Float64()*.24
			for j := range s[i] {
				s[i][j].x += px + (rng.Float64()*2-1)*dd*.4
				s[i][j].y += py + (rng.Float64()*2-1)*dd*.4
				s[i][j].r *= pk
			}
		}
	}
	jx(t.land, 4.5)
	jx(t.cut, 3)

	var rs []r24uRange
	for i, rg := range t.ranges {
		amp := 3.0
		if i >= d.core {
			if rng.Intn(100) < 30 {
				continue
			}
			amp = 5.5
			rg.h = math.Min(1, rg.h*(.85+rng.Float64()*.3))
		}
		for j := range rg.pts {
			rg.pts[j].x += (rng.Float64()*2 - 1) * amp
			rg.pts[j].y += (rng.Float64()*2 - 1) * amp
		}
		rs = append(rs, rg)
	}
	for n := 1 + rng.Intn(2); n > 0 && len(t.land) > 0; n-- {
		sh := t.land[rng.Intn(len(t.land))]
		if len(sh) < 2 {
			continue
		}
		i := rng.Intn(len(sh) - 1)
		a, b := sh[i], sh[i+1]
		dx, dy := b.x-a.x, b.y-a.y
		l := math.Hypot(dx, dy)
		if l < 12 {
			continue
		}
		off := (rng.Float64()*2 - 1) * .55 * math.Min(a.r, b.r)
		nx, ny := -dy/l*off, dx/l*off
		u0, u1 := .1+rng.Float64()*.25, .65+rng.Float64()*.25
		rs = append(rs, r24uRange{r24uP(a.x+dx*u0+nx, a.y+dy*u0+ny, 4, a.x+dx*u1+nx, a.y+dy*u1+ny, 4), .5 + rng.Float64()*.2})
	}
	t.ranges = rs
	t.rough = .46 + rng.Float64()*.2
	t.warp = 8 + rng.Float64()*5
	return t
}

func publicShelf(id int, label string, land [][]r24uPt, rng *rand.Rand) *r24uTemplate {
	t := &r24uTemplate{land: land, bothCold: id%3 == 0, polar: .77}
	biomes := [...]string{"e_temperate", "e_desert", "e_agri", "e_jungle", "e_ice"}
	for i, shelf := range land {
		midpoint := shelf[len(shelf)/2]
		first, last := shelf[0], shelf[len(shelf)-1]
		if len(shelf) > 1 {
			t.ranges = append(t.ranges, r24uRange{r24uP(first.x+2, first.y-3, 4, midpoint.x+1, midpoint.y-4, 4, last.x-3, last.y-2, 3), .55 + rng.Float64()*.28})
		}
		t.zones = append(t.zones, r24uZone{midpoint.x, midpoint.y, midpoint.r * 1.3, midpoint.r, biomes[(id+i)%len(biomes)], 80})
		if i == 0 {
			t.labels = append(t.labels, r24uLabel{label, midpoint.x, midpoint.y, 2})
		}
	}
	return t
}

func r24vPreview(seed int64, kind int) string {
	if kind < 1 || kind >= len(continentKinds) {
		kind = 0
	}
	k, a, b, _ := r24vPick(rand.New(rand.NewSource(seed^0x176241)), kind)
	return fmt.Sprintf("지도 틀: %s", r24vSubtitle(&ContinentWorld{Version: 3, Kind: k, Tmpl: a, Tmpl2: b}))
}
