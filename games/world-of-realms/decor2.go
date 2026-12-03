package main

import (
	"math"
	"math/rand"
)

// '생활감' 눈속임: 앞쪽(화면 쪽) 큰 벽에 담쟁이와 플레이어 색 걸개 깃발을 붙인다.
// 모두 스프라이트를 만들 때 한 번만 그려지므로 실행 중 비용은 없다.

// 걸개 깃발을 다는 건물
var wallBannerK = map[BKind]bool{BTownCenter: true, BCastle: true, BBarracks: true, BArchery: true, BStable: true,
	BMonastery: true, BUniversity: true, BMarket: true, BSiege: true, BBlacksmith: true, BWonder: true}

// frontWalls: 화면 쪽을 보는 큰 수직 사각 벽(아래 두 점, 위 두 점, 바깥 법선)
type wallQuad struct {
	b0, b1, t0, t1 V3
	n              V3
	w, h, z0       float64
	m              Mat
}

func frontWalls(m *Mesh, size float64) []wallQuad {
	var out []wallQuad
	c := v3(size/2, size/2, 0)
	for _, pt := range m.Parts {
		if pt.Layer < 0 {
			continue
		}
		for _, f := range pt.F {
			if len(f.P) != 4 || !wallMats[f.M] || f.Glow || f.Alpha < 1 {
				continue
			}
			n := faceNormal(f.P)
			if math.Abs(n.Z) > 0.05 {
				continue
			}
			// 바깥 방향: 건물 가운데에서 벽 쪽(그리기 방향은 믿을 수 없다)
			if centroid(f.P).Sub(c).Dot(n) < 0 {
				n = n.Mul(-1)
			}
			if n.Dot(viewDir) < 0.05 {
				continue // 화면 반대쪽 벽
			}
			z0, z1 := math.Inf(1), math.Inf(-1)
			for _, p := range f.P {
				z0, z1 = math.Min(z0, p.Z), math.Max(z1, p.Z)
			}
			var bot, top []V3
			for _, p := range f.P {
				if math.Abs(p.Z-z0) < 1e-6 {
					bot = append(bot, p)
				} else if math.Abs(p.Z-z1) < 1e-6 {
					top = append(top, p)
				}
			}
			if len(bot) != 2 || len(top) != 2 || z0 > 0.3 {
				continue
			}
			w := math.Hypot(bot[0].X-bot[1].X, bot[0].Y-bot[1].Y)
			h := z1 - z0
			if w < 0.5 || h < 0.35 {
				continue
			}
			// 앞쪽 벽만(건물 가운데보다 화면 쪽)
			wc := centroid(f.P)
			if wc.Sub(c).Dot(v3(1, 1, 0)) < 0.1 {
				continue
			}
			t0, t1 := top[0], top[1]
			if math.Hypot(t0.X-bot[0].X, t0.Y-bot[0].Y) > math.Hypot(t1.X-bot[0].X, t1.Y-bot[0].Y) {
				t0, t1 = t1, t0
			}
			out = append(out, wallQuad{bot[0], bot[1], t0, t1, n, w, h, z0, f.M})
		}
	}
	// 더 바깥에 같은 방향 벽이 겹쳐 있으면(성벽 안쪽 면 등) 가려지므로 뺀다
	var vis []wallQuad
	for i, a := range out {
		hidden := false
		ac := a.b0.Add(a.b1).Mul(0.5)
		dir := a.b1.Sub(a.b0).Mul(1 / a.w)
		for j, b := range out {
			if i == j || a.n.Dot(b.n) < 0.99 {
				continue
			}
			bc := b.b0.Add(b.b1).Mul(0.5)
			d := bc.Sub(ac).Dot(a.n)
			if d < 0.03 || d > 1.2 {
				continue
			}
			// 벽 방향으로 겹치는가
			if math.Abs(bc.Sub(ac).Dot(dir)) < (a.w+b.w)/2 && b.h > 0.2 {
				hidden = true
				break
			}
		}
		if !hidden {
			vis = append(vis, a)
		}
	}
	return vis
}

// ivyAndBanners: 담쟁이(도시 성장기부터, 돌·회벽 벽)와 걸개 깃발
func ivyAndBanners(m *Mesh, k BKind, st *ArtStyle, pc RGB, age int, size float64, rng *rand.Rand) {
	walls := frontWalls(m, size)
	if len(walls) == 0 {
		return
	}
	// 담쟁이: 벽 아래에서 위로 들쭉날쭉 번진다
	if age >= 1 && st.RoofK != RoofMud && st.RoofK != RoofThatch {
		for _, w := range walls {
			if w.m == MatPlank || w.m == MatLog || rng.Float64() > 0.45 {
				continue
			}
			t := 0.12 + rng.Float64()*0.6
			wid := math.Min(0.3, w.w*(0.12+rng.Float64()*0.12))
			hh := w.h * (0.35 + rng.Float64()*0.45)
			ivyPatch(m, w, t, wid/w.w, hh, rng)
		}
	}
	// 걸개 깃발: 큰 건물의 앞쪽 벽 1~2곳
	if !wallBannerK[k] || age < 1 {
		return
	}
	n := 0
	for i, w := range walls {
		if w.h < 0.45 || w.w < 0.7 || n >= 2 {
			continue
		}
		t := []float64{0.3, 0.7}[i%2]
		hangBanner(m, w, t, pc, st)
		n++
	}
}

func ivyPatch(m *Mesh, w wallQuad, t, tw, hh float64, rng *rand.Rand) {
	p := &Part{Layer: 1, NoShad: true}
	out := w.n.Mul(0.022)
	along := w.b1.Sub(w.b0)
	at := func(u, z float64) V3 { return w.b0.Add(along.Mul(u)).Add(v3(0, 0, z+w.z0*0)).Add(out) }
	greens := []RGB{hexc(0x3e5a22), hexc(0x4c6a28), hexc(0x587a30), hexc(0x355020)}
	// 세로 띠 3~4줄, 위로 갈수록 좁고 들쭉날쭉
	cols := 3 + rng.Intn(2)
	for c := 0; c < cols; c++ {
		u0 := t + tw*float64(c)/float64(cols)
		u1 := u0 + tw/float64(cols)*1.15
		top := w.z0 + hh*(0.55+rng.Float64()*0.45)
		segs := 3
		for s := 0; s < segs; s++ {
			z0 := w.z0 + (top-w.z0)*float64(s)/float64(segs)
			z1 := w.z0 + (top-w.z0)*float64(s+1)/float64(segs)
			sh := float64(s) / float64(segs) * 0.35 * (u1 - u0)
			j := (rng.Float64() - 0.5) * 0.3 * (u1 - u0)
			col := greens[rng.Intn(len(greens))]
			p.F = append(p.F, Face{P: []V3{at(u0+sh+j, z0), at(u1-sh+j, z0), at(u1-sh*1.6, z1), at(u0+sh*1.6, z1)}, C: col, Alpha: 1, M: MatLeaf})
		}
	}
	m.Parts = append(m.Parts, p)
}

// hangBanner: 처마 아래에 걸린 세로 깃발(플레이어 색, 금색 띠, 아래 제비꼬리)
func hangBanner(m *Mesh, w wallQuad, t float64, pc RGB, st *ArtStyle) {
	p := &Part{Layer: 1, NoShad: true}
	out := w.n.Mul(0.03)
	along := w.b1.Sub(w.b0).Mul(1 / w.w)
	base := w.b0.Add(w.b1.Sub(w.b0).Mul(t)).Add(out)
	topZ := w.t0.Z - 0.06
	bw := 0.075
	L := math.Min(0.42, (topZ-w.z0)*0.55)
	at := func(u, z float64) V3 { return v3(base.X+along.X*u, base.Y+along.Y*u, z) }
	trim := hexc(0xd8b040)
	// 막대
	p.F = append(p.F, Face{P: []V3{at(-bw-0.02, topZ), at(bw+0.02, topZ), at(bw+0.02, topZ-0.025), at(-bw-0.02, topZ-0.025)}, C: hexc(0x4a3520), Alpha: 1, M: MatFlat})
	// 천(아래 V자)
	p.F = append(p.F, Face{P: []V3{at(-bw, topZ-0.02), at(bw, topZ-0.02), at(bw, topZ-L), at(0, topZ-L+0.06), at(-bw, topZ-L)}, C: pc, Alpha: 1, M: MatCloth})
	// 금색 띠와 문장 점
	p.F = append(p.F, Face{P: []V3{at(-bw, topZ-0.05), at(bw, topZ-0.05), at(bw, topZ-0.07), at(-bw, topZ-0.07)}, C: trim, Alpha: 1, M: MatFlat})
	cz := topZ - L*0.45
	p.F = append(p.F, Face{P: []V3{at(0, cz+0.035), at(0.03, cz), at(0, cz-0.035), at(-0.03, cz)}, C: trim, Alpha: 1, M: MatFlat})
	m.Parts = append(m.Parts, p)
}
