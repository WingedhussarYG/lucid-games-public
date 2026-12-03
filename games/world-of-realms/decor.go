package main

import (
	"math"
	"math/rand"
)

// 건물 꾸미기: 흙 토대, 벽 하단 기단과 위 띠, 주변 소품(통·상자·자루·건초·무기 걸이·깃발).

var wallMats = map[Mat]bool{MatStone: true, MatCut: true, MatBrick: true, MatPlaster: true, MatMud: true, MatPlank: true, MatLog: true, MatMarble: true}

// decorateSample: 견본 건물은 기단·소품을 스스로 갖춘다: 흙 토대만 깐다(decorateBuilding과 같은 난수 순서)
func decorateSample(m *Mesh, k BKind, st *ArtStyle, age int, size float64) {
	if k == BFarm || k == BPasture {
		return
	}
	rng := rand.New(rand.NewSource(int64(k)*131 + int64(age)*17 + int64(len(st.Key))))
	m.Parts = append([]*Part{apronPart(size, age, k, rng)}, m.Parts...)
}

func decorateBuilding(m *Mesh, k BKind, st *ArtStyle, pc RGB, age int, size float64) {
	if k == BFarm || k == BPasture {
		return
	}
	rng := rand.New(rand.NewSource(int64(k)*131 + int64(age)*17 + int64(len(st.Key))))
	// 1) 벽 꾸미기: 큰 수직 사각 벽면에 기단(아래)과 처마 띠(위)
	var extra []Face
	for _, pt := range m.Parts {
		for _, f := range pt.F {
			if len(f.P) != 4 || !wallMats[f.M] || f.Glow {
				continue
			}
			n := faceNormal(f.P)
			if math.Abs(n.Z) > 0.05 {
				continue
			}
			z0, z1 := math.Inf(1), math.Inf(-1)
			for _, p := range f.P {
				z0, z1 = math.Min(z0, p.Z), math.Max(z1, p.Z)
			}
			// 바닥 두 점과 위 두 점으로 이뤄진 직사각형만
			var bot, top []V3
			for _, p := range f.P {
				if math.Abs(p.Z-z0) < 1e-6 {
					bot = append(bot, p)
				} else if math.Abs(p.Z-z1) < 1e-6 {
					top = append(top, p)
				}
			}
			if len(bot) != 2 || len(top) != 2 {
				continue
			}
			w := math.Hypot(bot[0].X-bot[1].X, bot[0].Y-bot[1].Y)
			h := z1 - z0
			if w < 0.5 || h < 0.3 || z0 > 0.05 {
				continue
			}
			out := n.Mul(0.018)
			if n.Dot(v3(1, 1, 0)) < 0 && math.Abs(n.X)+math.Abs(n.Y) > 0 {
				// 바깥 방향 추정: 법선은 그리기 방향에 따라 뒤집혀 있을 수 있다
			}
			bh := math.Min(0.1, h*0.18)
			plinth := f.C.Scale(0.72)
			pm := MatStone
			if f.M == MatPlank || f.M == MatLog {
				pm = MatStone
				plinth = st.Stone.Scale(0.75)
			}
			b0, b1 := bot[0].Add(out), bot[1].Add(out)
			extra = append(extra, Face{P: []V3{b0, b1, b1.Add(v3(0, 0, bh)), b0.Add(v3(0, 0, bh))}, C: plinth, Alpha: 1, M: pm})
			// 처마 아래 띠(돌·회벽·흙벽)
			if f.M != MatPlank && f.M != MatLog && h > 0.45 {
				t0, t1 := top[0], top[1]
				// 아래 순서와 맞춘다
				if math.Hypot(t0.X-b0.X, t0.Y-b0.Y) > math.Hypot(t1.X-b0.X, t1.Y-b0.Y) {
					t0, t1 = t1, t0
				}
				t0, t1 = t0.Add(out), t1.Add(out)
				extra = append(extra, Face{P: []V3{t0.Add(v3(0, 0, -0.05)), t1.Add(v3(0, 0, -0.05)), t1, t0}, C: f.C.Scale(1.08), Alpha: 1, M: MatCut})
			}
		}
	}
	if len(extra) > 0 {
		p := &Part{Layer: 1, F: extra}
		m.Parts = append(m.Parts, p)
	}
	// 2) 흙 토대(맨 아래, 그림자 없음)
	if k != BDock {
		m.Parts = append([]*Part{apronPart(size, age, k, rng)}, m.Parts...)
	}
	// 3) 담쟁이·걸개 깃발(decor2.go)
	if k != BDock && k != BWonder {
		ivyAndBanners(m, k, st, pc, age, size, rng)
	}
	// 4) 소품
	m.Begin(1)
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	e := size - 0.18
	switch k {
	case BTownCenter:
		barrel(m, e, 0.35, st)
		barrel(m, e-0.18, 0.3, st)
		crate(m, e-0.05, size-0.6, 0.16, st)
		sack(m, 0.3, e, hexc(0xd8c8a0))
		sack(m, 0.48, e+0.02, hexc(0xc8b890))
		bannerPole(m, e, e, 1.1, pc)
		bannerPole(m, 0.18, 0.18, 1.1, pc)
	case BHouse:
		if rng.Intn(2) == 0 {
			barrel(m, e, 0.3, st)
		} else {
			woodpile(m, e-0.1, 0.25, st)
		}
		if st.RoofK == RoofThatch || st.RoofK == RoofMud {
			pot(m, 0.25, e)
		} else {
			crate(m, 0.3, e, 0.12, st)
		}
	case BLumber:
		sawhorse(m, e-0.1, e-0.1, st)
	case BMining:
		minecart(m, e-0.15, e-0.2, st)
	case BMill:
		sack(m, e, 0.3, hexc(0xd8c8a0))
		sack(m, e-0.15, 0.22, hexc(0xc8b890))
		sack(m, e, 0.48, hexc(0xd0c098))
		barrel(m, 0.25, e, st)
	case BBarracks:
		weaponRack(m, e, 0.4, st)
		dummy(m, e-0.1, size-0.55, st, pc)
		bannerPole(m, 0.2, e, 1.0, pc)
	case BArchery:
		barrel(m, 0.25, e, st)
		bannerPole(m, 0.2, 0.2, 1.0, pc)
	case BStable:
		hay(m, e, 0.35)
		hay(m, e-0.2, 0.25)
		trough(m, e-0.25, e-0.1, st)
	case BBlacksmith:
		barrel(m, 0.25, e, st)
		crate(m, e, 0.3, 0.14, st)
		weaponRack(m, 0.25, 0.25, st)
	case BMarket:
		barrel(m, 0.3, 0.3, st)
		sack(m, 0.5, 0.25, hexc(0xc8a060))
		crate(m, size-0.3, 0.3, 0.16, st)
	case BMonastery:
		pot(m, e, 0.3)
		pot(m, e-0.14, 0.24)
	case BUniversity:
		crate(m, e, 0.3, 0.14, st)
		bannerPole(m, e, e, 1.1, pc)
	case BSiege:
		woodpile(m, 0.4, e-0.05, st)
		barrel(m, e, 0.3, st)
	case BCastle:
		bannerPole(m, e, 0.2, 1.6, pc)
		bannerPole(m, 0.2, e, 1.6, pc)
	}
}

func barrel(m *Mesh, x, y float64, st *ArtStyle) {
	m.Begin(1)
	m.SetMat(MatPlank)
	c := st.Wood.Mix(hexc(0x8a5a30), 0.4)
	m.Lathe(x, y, 0, 0.16, [][2]float64{{0, 0.055}, {0.5, 0.068}, {1, 0.055}}, 10, c, true)
	m.SetMat(MatMetal)
	for _, z := range []float64{0.03, 0.13} {
		m.Lathe(x, y, z, 0.012, [][2]float64{{0, 0.064}, {1, 0.064}}, 10, hexc(0x4a4a4a), false)
	}
}

func crate(m *Mesh, x, y, sz float64, st *ArtStyle) {
	m.Begin(1)
	m.SetMat(MatPlank)
	c := st.Wood.Mix(hexc(0xb08a5a), 0.4)
	m.Box(x-sz/2, y-sz/2, 0, x+sz/2, y+sz/2, sz, c, c.Scale(1.1))
	m.SetMat(MatFlat)
	m.Face(c.Scale(0.6), v3(x+sz/2+0.002, y-sz/2, 0.0), v3(x+sz/2+0.002, y-sz/2+0.02, 0), v3(x+sz/2+0.002, y+sz/2, sz-0.02), v3(x+sz/2+0.002, y+sz/2-0.02, sz))
}

func sack(m *Mesh, x, y float64, c RGB) {
	m.Begin(1)
	m.SetMat(MatCloth)
	m.Lathe(x, y, 0, 0.15, [][2]float64{{0, 0.05}, {0.5, 0.065}, {0.85, 0.045}, {1, 0.015}}, 8, c, true)
}

func hay(m *Mesh, x, y float64) {
	m.Begin(1)
	m.SetMat(MatThatch)
	m.Box(x-0.1, y-0.07, 0, x+0.1, y+0.07, 0.12, hexc(0xd8b860), hexc(0xe8c870))
}

func pot(m *Mesh, x, y float64) {
	m.Begin(1)
	m.SetMat(MatMud)
	m.Lathe(x, y, 0, 0.14, [][2]float64{{0, 0.03}, {0.4, 0.06}, {0.8, 0.035}, {1, 0.04}}, 9, hexc(0xb86a3a), false)
}

func woodpile(m *Mesh, x, y float64, st *ArtStyle) {
	m.Begin(1)
	m.SetMat(MatBark)
	c := st.Wood.Mix(hexc(0x7a5a3a), 0.4)
	for i, p := range [][2]float64{{0, 0}, {0, 0.08}, {0, 0.16}, {0.07, 0.04}, {0.07, 0.12}} {
		z := 0.035 + float64(i/3)*0.06
		m.LatheAxis(v3(x+p[0]-0.12, y+p[1], z), v3(1, 0, 0), 0.26, [][2]float64{{0, 0.035}, {1, 0.035}}, 6, c, true)
	}
}

func sawhorse(m *Mesh, x, y float64, st *ArtStyle) {
	m.Begin(1)
	m.SetMat(MatPlank)
	c := st.Wood
	for _, dx := range []float64{-0.12, 0.12} {
		m.Rod(v3(x+dx, y-0.06, 0), v3(x+dx, y, 0.14), 0.012, 0.012, 4, c)
		m.Rod(v3(x+dx, y+0.06, 0), v3(x+dx, y, 0.14), 0.012, 0.012, 4, c)
	}
	m.SetMat(MatBark)
	m.LatheAxis(v3(x-0.2, y, 0.17), v3(1, 0, 0), 0.4, [][2]float64{{0, 0.04}, {1, 0.04}}, 7, c.Mix(hexc(0x8a6a44), 0.3), true)
}

func minecart(m *Mesh, x, y float64, st *ArtStyle) {
	m.Begin(1)
	m.SetMat(MatPlank)
	c := st.Wood.Scale(0.85)
	m.Box(x-0.12, y-0.08, 0.05, x+0.12, y+0.08, 0.15, c, c)
	m.SetMat(MatRock)
	m.Sphere(x, y, 0.15, 0.06, 6, hexc(0x9a9690))
	m.Sphere(x+0.05, y+0.02, 0.15, 0.04, 6, hexc(0xd8b040))
	for _, dx := range []float64{-0.08, 0.08} {
		for _, dy := range []float64{-0.085, 0.085} {
			m.SetMat(MatFlat)
			m.LatheAxis(v3(x+dx, y+dy-0.008, 0.04), v3(0, 1, 0), 0.016, [][2]float64{{0, 0.04}, {1, 0.04}}, 8, hexc(0x3a3a3a), true)
		}
	}
}

func weaponRack(m *Mesh, x, y float64, st *ArtStyle) {
	m.Begin(1)
	m.SetMat(MatPlank)
	m.Rod(v3(x, y-0.14, 0), v3(x, y-0.14, 0.24), 0.012, 0.012, 4, st.Wood)
	m.Rod(v3(x, y+0.14, 0), v3(x, y+0.14, 0.24), 0.012, 0.012, 4, st.Wood)
	m.Rod(v3(x, y-0.15, 0.2), v3(x, y+0.15, 0.2), 0.01, 0.01, 4, st.Wood)
	m.SetMat(MatMetal)
	for i := -2; i <= 2; i++ {
		yy := y + float64(i)*0.05
		m.Rod(v3(x+0.02, yy, 0.0), v3(x-0.02, yy, 0.42), 0.006, 0.005, 4, hexc(0x6a4a2a))
		m.Cone(x-0.022, yy, 0.42, 0.05, 0.012, 4, hexc(0xc8c8d0))
	}
}

func dummy(m *Mesh, x, y float64, st *ArtStyle, pc RGB) {
	m.Begin(1)
	m.SetMat(MatPlank)
	m.Rod(v3(x, y, 0), v3(x, y, 0.42), 0.015, 0.015, 5, st.Wood)
	m.Rod(v3(x, y-0.1, 0.32), v3(x, y+0.1, 0.32), 0.012, 0.012, 4, st.Wood)
	m.SetMat(MatThatch)
	m.Lathe(x, y, 0.18, 0.18, [][2]float64{{0, 0.04}, {0.5, 0.055}, {1, 0.04}}, 8, hexc(0xc8a860), true)
	m.Sphere(x, y, 0.42, 0.04, 6, hexc(0xc8a860))
}

func trough(m *Mesh, x, y float64, st *ArtStyle) {
	m.Begin(1)
	m.SetMat(MatPlank)
	m.Box(x-0.16, y-0.05, 0, x+0.16, y+0.05, 0.08, st.Wood, st.Wood)
	m.SetMat(MatFlat)
	m.Face(hexc(0x3a6a8a), v3(x-0.14, y-0.035, 0.07), v3(x+0.14, y-0.035, 0.07), v3(x+0.14, y+0.035, 0.07), v3(x-0.14, y+0.035, 0.07))
}

func bannerPole(m *Mesh, x, y, h float64, pc RGB) {
	m.Begin(1)
	m.SetMat(MatPlank)
	m.Rod(v3(x, y, 0), v3(x, y, h), 0.014, 0.012, 5, hexc(0x4a3520))
	m.SetMat(MatMetal)
	m.Cone(x, y, h, 0.05, 0.016, 5, hexc(0xd8b040))
	m.SetMat(MatCloth)
	// 세로로 늘어진 깃발(제비꼬리)
	top := h - 0.04
	m.Face(pc, v3(x, y, top), v3(x+0.01, y-0.16, top), v3(x+0.01, y-0.16, top-0.32), v3(x+0.005, y-0.08, top-0.26), v3(x, y, top-0.32))
	m.SetMat(MatFlat)
	m.Face(hexc(0xe8d070), v3(x+0.006, y-0.05, top-0.06), v3(x+0.006, y-0.11, top-0.06), v3(x+0.006, y-0.11, top-0.12), v3(x+0.006, y-0.05, top-0.12))
}

// apronPart: 건물 밑 흙 토대(맨 아래, 그림자 없음)
func apronPart(size float64, age int, k BKind, rng *rand.Rand) *Part {
	apron := &Part{Layer: -1, NoShad: true}
	c := size / 2
	var in, out []V3
	nv := 20
	for i := 0; i < nv; i++ {
		a := float64(i) / float64(nv) * 2 * math.Pi
		// 사각형에 가까운 둥근 모양 + 들쭉날쭉
		ca, sa := math.Cos(a), math.Sin(a)
		sq := 1 / math.Max(math.Abs(ca), math.Abs(sa))
		r := (c + 0.04 + rng.Float64()*0.1) * (0.8*sq + 0.2)
		in = append(in, v3(c+ca*r*0.92, c+sa*r*0.92, 0.004))
		out = append(out, v3(c+ca*(r+0.22), c+sa*(r+0.22), 0.004))
	}
	dirt := hexc(0xa08a64)
	if age >= 2 && (k == BTownCenter || k == BCastle || k == BWonder || k == BMarket || k == BMonastery || k == BUniversity) {
		dirt = hexc(0xa89c86)
	}
	apron.F = append(apron.F, Face{P: in, C: dirt, Alpha: 0.9, M: MatGround})
	for i := 0; i < nv; i++ {
		j := (i + 1) % nv
		apron.F = append(apron.F, Face{P: []V3{in[i], in[j], out[j], out[i]}, C: dirt, Alpha: 0.9, M: MatGround, VA: []float64{1, 1, 0, 0}})
	}
	return apron
}
