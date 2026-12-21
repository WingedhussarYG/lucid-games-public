package main

import (
	"math"
)

// 공개판의 표기명은 같은 식생 이름을 공유한다. 형태는 언어와 별개로 지도 ID에 연결한다.
type plantVariant uint8

const (
	plantDefault plantVariant = iota
	plantFrost
	plantCarnivorous
	plantBlade
	plantOrchard
	plantDead
	plantRock
	plantGlow
	plantSpotted
	plantVein
	plantDepot
	plantExtractor
	plantObelisk
	plantPillar
	plantJunk
)

// 같은 수종의 변형이 필요한 환경만 기록한다.
var planetPlantVariants = map[string]plantVariant{
	"p_nusolov": plantFrost,
	"p_dunoriv": plantCarnivorous,
	"p_lagavir": plantBlade,
	"e_agri":    plantOrchard,
	"p_nakisu":  plantOrchard,
	"p_desebeb": plantOrchard,
	"p_naruvit": plantDead,
	"p_tapezuk": plantRock,
	"p_ravogal": plantGlow,
	"p_lemutol": plantSpotted,
	"p_ludipar": plantVein,
	"p_simupa":  plantVein,
	"p_vireluk": plantDepot,
	"p_pagumaz": plantExtractor,
	"p_zezofal": plantObelisk,
	"e_senike":  plantPillar,
	"p_pebivo":  plantPillar,
	"p_dadotev": plantJunk,
	"e_forge":   plantJunk,
	"e_city":    plantJunk,
	"p_pirefaf": plantJunk,
	"c_hive":    plantJunk,
}

func xtePlant(kind int, a, b RGB, v int) *Mesh {
	return xtePlantFor36(kind, a, b, v, curPlanet)
}

func xtePlantFor36(kind int, a, b RGB, v int, p *Planet) *Mesh {
	if xteOld {
		return nil
	}
	m := NewMesh()
	m.ZBuf = true
	seed := v*7919 + kind*131 + 17
	r := func(i int) float64 { return 0.5 + 0.5*math.Sin(float64(v*13+i*7)) }
	h := 1.0 + 0.4*r(1)
	variant := plantDefault
	snow := false
	fruit := RGB{}
	if p != nil {
		variant = planetPlantVariants[p.Key]
		snow = p.Biome == bSnow
		fruit = p.Fruit
	}
	switch kind {
	case plConifer:
		xtePlConifer(m, a, b, h*1.4, seed, snow || variant == plantFrost)
	case plRedwood:
		xtePlRedwood(m, a, b, h*2.4, seed)
	case plPalm:
		xtePlPalm(m, a, b, h, seed)
	case plJungle:
		xtePlJungle(m, a, b, h, seed, fruit, variant == plantCarnivorous)
	case plGiant:
		xtePlGiant(m, a, b, h*3.2, seed)
	case plScrub:
		xtePlScrub(m, a, b, seed)
		xteScale(m, 1.45)
	case plFungus:
		xtePlFungus(m, a, b, h, seed, variant)
	case plIce:
		xtePlIce(m, a, b, seed)
	case plSwamp:
		xtePlSwamp(m, a, b, h, seed)
	case plScrap:
		xtePlScrap(m, a, b, seed, variant, p != nil && p.Lava)
		xteScale(m, 1.3)
	case plCrystalTree:
		xtePlCrystal(m, a, b, h, seed, variant)
	case plThorn:
		xtePlThorn(m, a, b, h, seed, variant == plantBlade)
	case plTentacle:
		xtePlTentacle(m, a, b, h, seed)
	case plReromi:
		xtePlReromi(m, a, b, h, seed, fruit)
	case plAcacia:
		xtePlAcacia(m, a, b, h, seed)
	case plPlanter:
		xtePlPlanter(m, a, b, seed)
	default:
		xtePlBroad(m, a, b, h, seed, fruit, variant == plantOrchard, variant == plantDead)
	}
	return m
}

func xteCrown(m *Mesh, c V3, R, Rz float64, n int, seed int, col RGB, leaf float64) {
	m.SetMat(MatLeaf)
	xteBlob(m, c, R*0.72, R*0.72, Rz*0.7, 5, 9, 0.25, seed, col.Scale(0.62), 0.5, 0.06)
	for i := 0; i < n; i++ {
		u, w := xteH(seed, i*3+40), xteH(seed, i*3+41)
		la := math.Asin(w*1.5-0.5) * 0.85
		lo := 2*math.Pi*u + float64(i)*0.3
		d := xteDir(la, lo)
		k := 0.62 + 0.25*xteH(seed, i*3+42)
		q := v3(c.X+d.X*R*k, c.Y+d.Y*R*k, c.Z+d.Z*Rz*k)
		rr := R * (0.3 + 0.12*xteH(seed, i+60))
		tone := 0.78 + 0.34*(d.Z*0.5+0.5) + 0.1*xteS(seed, i+70)
		cc := col.Scale(tone).Mix(hexc(0xd8d070), 0.1*math.Max(0, d.Z)*xteH(seed, i+80))
		xteBlob(m, q, rr, rr, rr*0.82, 4, 7, 0.3, seed+i*11, cc, 0.45, 0.07)
	}
	if leaf > 0 {
		xteLeaves(m, c, R*1.0, R*1.0, Rz*0.98, int(float64(n)*5*leaf), R*0.2, 0.35, 0.3, seed+5, col)
	}
}

func xtePlBroad(m *Mesh, a, b RGB, h float64, seed int, fruit RGB, orchard, dead bool) {
	m.SetMat(MatBark)
	la := 0.5 * xteS(seed, 1)
	lx, ly := math.Cos(la)*0.07, math.Sin(la)*0.07
	top := v3(lx, ly, h*0.58)
	xteTube(m, []V3{v3(0, 0, 0), v3(lx*0.2, ly*0.3, h*0.25), top}, 4, 0.085, 0.05, 8, 0.14, b)
	xteRoots(m, v3(0, 0, 0), 4, 0.07, 0.14, seed, b.Scale(0.9))
	nb := 3 + seed%2
	for i := 0; i < nb; i++ {
		ang := 2*math.Pi*float64(i)/float64(nb) + xteS(seed, i+5)
		e := v3(lx+math.Cos(ang)*0.3, ly+math.Sin(ang)*0.3, h*(0.86+0.1*xteH(seed, i+9)))
		mid := lerp3(top, e, 0.5).Add(v3(0, 0, -0.04))
		xteTube(m, []V3{top.Add(v3(0, 0, -0.05)), mid, e}, 3, 0.04, 0.014, 5, 0, b.Scale(0.95))
	}
	c := v3(lx, ly, h*0.98)
	if dead {

		for i := 0; i < 6; i++ {
			ang := float64(i)*1.1 + xteS(seed, i+20)
			s := c.Add(v3(math.Cos(ang)*0.12, math.Sin(ang)*0.12, -0.1))
			e := s.Add(v3(math.Cos(ang)*0.3, math.Sin(ang)*0.3, 0.22+0.1*xteH(seed, i)))
			xteTube(m, []V3{s, lerp3(s, e, 0.5).Add(v3(0, 0, 0.05)), e}, 3, 0.022, 0.006, 4, 0, b)
		}
		m.SetMat(MatLeaf)
		for i := 0; i < 4; i++ {
			ang := float64(i)*1.7 + xteS(seed, i+30)
			q := c.Add(v3(math.Cos(ang)*0.25, math.Sin(ang)*0.25, 0.08*xteS(seed, i+31)))
			xteBlob(m, q, 0.13, 0.13, 0.1, 4, 6, 0.35, seed+i*7, a.Scale(0.9), 0.4, 0.08)
		}
		xteLeaves(m, c, 0.4, 0.4, 0.3, 30, 0.07, 0.4, 0.2, seed+3, a.Mix(hexc(0x8a7a40), 0.4))
		return
	}
	xteCrown(m, c, 0.5, 0.42, 15, seed, a, 1)
	if orchard {
		m.SetMat(MatFlat)
		for i := 0; i < 12; i++ {
			q := xteSpot(c, 0.5, 0.5, 0.42, math.Asin(xteH(seed, i+90)*1.2-0.4), 2*math.Pi*xteH(seed, i+91))
			m.Sphere(q.X, q.Y, q.Z, 0.032, 6, fruit.Scale(0.85+0.3*xteH(seed, i+92)))
		}
	}
}

func xtePlConifer(m *Mesh, a, b RGB, hh float64, seed int, snow bool) {
	m.SetMat(MatBark)
	lean := v3(0.03*xteS(seed, 1), 0.03*xteS(seed, 2), 0)
	xteTube(m, []V3{v3(0, 0, 0), lean.Mul(0.5).Add(v3(0, 0, hh*0.5)), lean.Add(v3(0, 0, hh))}, 3, 0.07, 0.012, 7, 0.12, b)
	xteRoots(m, v3(0, 0, 0), 3, 0.06, 0.1, seed, b.Scale(0.9))
	m.SetMat(MatLeaf)
	nt := 6 + seed%2
	g := a.Scale(1.25).Mix(hexc(0x3a6a4a), 0.2)
	white := hexc(0xeef3f8)
	for i := 0; i < nt; i++ {
		t := float64(i) / float64(nt)
		z := hh * (0.2 + 0.74*t)
		ax := lean.Mul(z / hh)
		R := 0.52*math.Pow(1-t, 0.85) + 0.07
		th := hh * (0.2 - 0.05*t)
		k := 14
		apex := v3(ax.X, ax.Y, z+th)
		rot := float64(i)*0.45 + xteS(seed, i)
		var mid, edge []V3
		for j := 0; j < k; j++ {
			ang := 2*math.Pi*float64(j)/float64(k) + rot
			rr := R * (0.88 + 0.24*xteH(seed, i*31+j))
			ez := z - 0.06*R
			if j%2 == 1 {
				rr *= 0.7
				ez = z + 0.05*R
			}
			d := v3(math.Cos(ang), math.Sin(ang), 0)
			edge = append(edge, v3(ax.X, ax.Y, 0).Add(d.Mul(rr)).Add(v3(0, 0, ez)))
			mid = append(mid, v3(ax.X, ax.Y, 0).Add(d.Mul(rr*0.52)).Add(v3(0, 0, z+th*0.5+0.02*xteS(seed, i*17+j))))
		}
		col := g.Scale(0.78 + 0.32*t)
		for j := 0; j < k; j++ {
			q := (j + 1) % k
			ct := col.Scale(1.1 + 0.08*xteS(seed, 500+i*k+j))
			cm := col.Scale(0.95 + 0.08*xteS(seed, 600+i*k+j))
			if snow {
				ct = ct.Mix(white, 0.78)
				if j%3 == 0 {
					cm = cm.Mix(white, 0.55)
				}
			}
			m.Face(ct, apex, mid[j], mid[q])
			m.Face(cm, mid[j], edge[j], edge[q], mid[q])
			m.Face(col.Scale(0.5), edge[j], v3(ax.X, ax.Y, z+th*0.15), edge[q])
		}

		for j := 0; j < k; j += 2 {
			e := edge[j]
			d := e.Sub(v3(ax.X, ax.Y, e.Z)).Norm()
			side := v3(-d.Y, d.X, 0).Mul(0.035)
			tip := e.Add(d.Mul(0.07)).Add(v3(0, 0, -0.06))
			m.Face(col.Scale(0.85), e.Add(side), tip, e.Sub(side))
		}
	}
	tip := lean.Add(v3(0, 0, hh*1.08))
	m.Face(g.Scale(1.1), lean.Add(v3(-0.04, 0, hh*0.92)), lean.Add(v3(0.04, 0, hh*0.92)), tip)
	m.Face(g.Scale(1.0), lean.Add(v3(0, -0.04, hh*0.92)), lean.Add(v3(0, 0.04, hh*0.92)), tip)
}

func xtePlRedwood(m *Mesh, a, b RGB, hh float64, seed int) {
	m.SetMat(MatBark)
	xteTube(m, []V3{v3(0, 0, 0), v3(0.02, 0, hh*0.4), v3(0.04*xteS(seed, 1), 0.03, hh)}, 4, 0.16, 0.045, 12, 0.2, b)
	xteRoots(m, v3(0, 0, 0), 6, 0.14, 0.2, seed, b.Scale(0.85))

	for i := 0; i < 3; i++ {
		ang := float64(i)*2.2 + xteS(seed, i)
		z := hh * (0.25 + 0.1*float64(i))
		s := v3(math.Cos(ang)*0.08, math.Sin(ang)*0.08, z)
		xteTube(m, []V3{s, s.Add(v3(math.Cos(ang)*0.14, math.Sin(ang)*0.14, 0.05))}, 1, 0.025, 0.012, 5, 0, b.Scale(0.8))
	}
	m.SetMat(MatLeaf)
	nt := 5
	for i := 0; i < nt; i++ {
		t := float64(i) / float64(nt-1)
		z := hh * (0.5 + 0.46*t)
		R := 0.42 - 0.24*t
		k := 4 - i/2
		for j := 0; j < k; j++ {
			ang := 2*math.Pi*float64(j)/float64(k) + float64(i)*0.9 + xteS(seed, i*7+j)
			q := v3(math.Cos(ang)*R*0.65, math.Sin(ang)*R*0.65, z)
			cc := a.Scale(0.8 + 0.3*t + 0.08*xteS(seed, i*5+j))
			xteBlob(m, q, R*0.65, R*0.6, 0.11, 4, 8, 0.35, seed+i*13+j, cc, 0.6, 0.07)
			xteLeaves(m, q, R*0.65, R*0.6, 0.11, 10, 0.06, 0.6, 0.6, seed+i*7+j, cc)
		}
		if i < nt-1 {
			for j := 0; j < 2; j++ {
				ang := float64(i)*1.9 + float64(j)*3.1
				s := v3(0, 0, z-0.03)
				xteTube(m, []V3{s, s.Add(v3(math.Cos(ang)*R*0.6, math.Sin(ang)*R*0.6, 0.02))}, 1, 0.022, 0.01, 4, 0, b.Scale(0.85))
			}
		}
	}
	xteBlob(m, v3(0.03, 0.02, hh*1.0), 0.12, 0.12, 0.16, 4, 7, 0.3, seed+99, a.Scale(1.08), 0.5, 0.06)
}

func xtePlPalm(m *Mesh, a, b RGB, h float64, seed int) {
	m.SetMat(MatBark)
	ang := 2 * math.Pi * xteH(seed, 1)
	d := v3(math.Cos(ang), math.Sin(ang), 0)
	lean := 0.12 + 0.1*xteH(seed, 2)
	top := d.Mul(lean).Add(v3(0, 0, h*1.3))
	path := Spline([]V3{v3(0, 0, 0), d.Mul(lean * 0.15).Add(v3(0, 0, h*0.5)), top}, 8)
	m.SweepF(path, v3(1, 0, 0), func(i int, t float64) [][2]float64 {
		r := 0.075 - 0.025*t
		if (i/2)%2 == 0 {
			r *= 1.08
		}
		return secCirc(r, r, 8)
	}, b, true)
	m.SetMat(MatLeaf)
	nf := 9
	for i := 0; i < nf; i++ {
		fa := 2*math.Pi*float64(i)/float64(nf) + 0.3*xteS(seed, i+10)
		fd := v3(math.Cos(fa), math.Sin(fa), 0)
		up := 0.14 - 0.1*float64(i%3)
		L := 0.62 + 0.1*xteH(seed, i+20)
		rib := Spline([]V3{top, top.Add(fd.Mul(L * 0.35)).Add(v3(0, 0, up)), top.Add(fd.Mul(L * 0.75)).Add(v3(0, 0, up*0.3-0.08)), top.Add(fd.Mul(L)).Add(v3(0, 0, -0.32))}, 3)
		col := a.Scale(0.85 + 0.2*xteH(seed, i+30))
		if i%4 == 3 {
			col = col.Mix(hexc(0x9a8a4a), 0.45)
		}
		side := v3(-fd.Y, fd.X, 0)
		for k := 1; k < len(rib); k++ {
			t := float64(k) / float64(len(rib)-1)
			w := 0.2 * math.Sin(math.Pi*math.Min(1, t*1.15))
			p0, p1 := rib[k-1], rib[k]
			for _, s := range []float64{-1, 1} {
				q := p1.Add(side.Mul(s * w)).Add(v3(0, 0, -0.07-0.05*t))
				m.Face(col.Scale(0.9+0.15*float64(k%2)), p0, q, p1)
			}
		}
		m.SetMat(MatBark)
		xteTube(m, rib, 1, 0.014, 0.004, 4, 0, col.Mix(b, 0.4))
		m.SetMat(MatLeaf)
	}
	m.SetMat(MatBark)
	for i := 0; i < 4; i++ {
		q := top.Add(v3(math.Cos(float64(i)*1.6)*0.06, math.Sin(float64(i)*1.6)*0.06, -0.07))
		m.Sphere(q.X, q.Y, q.Z, 0.045, 7, b.Mix(hexc(0x6a7a30), 0.3*float64(i%2)))
	}
}

func xtePlJungle(m *Mesh, a, b RGB, h float64, seed int, flower RGB, maw bool) {
	hh := h * 1.45
	m.SetMat(MatBark)
	top := v3(0.06*xteS(seed, 1), 0.06*xteS(seed, 2), hh*0.8)
	xteTube(m, []V3{v3(0, 0, 0), v3(0, 0, hh*0.4), top}, 3, 0.1, 0.06, 9, 0.12, b)
	for i := 0; i < 5; i++ {
		ang := 2*math.Pi*float64(i)/5 + xteS(seed, i+3)*0.4
		d := v3(math.Cos(ang), math.Sin(ang), 0)
		xteTube(m, []V3{d.Mul(0.05).Add(v3(0, 0, hh*0.3)), d.Mul(0.14).Add(v3(0, 0, hh*0.1)), d.Mul(0.32).Add(v3(0, 0, -0.01))}, 3, 0.045, 0.015, 5, 0, b.Scale(0.88))
	}
	for i := 0; i < 4; i++ {
		ang := float64(i)*1.6 + xteS(seed, i+7)
		e := top.Add(v3(math.Cos(ang)*0.38, math.Sin(ang)*0.38, 0.14))
		xteTube(m, []V3{top.Add(v3(0, 0, -0.1)), lerp3(top, e, 0.5), e}, 3, 0.04, 0.015, 5, 0, b)
	}
	c := top.Add(v3(0, 0, 0.18))
	xteCrown(m, c, 0.62, 0.32, 16, seed, a, 0.9)
	xteBlob(m, c.Add(v3(0.15, -0.1, 0.18)), 0.32, 0.3, 0.2, 4, 8, 0.3, seed+7, a.Scale(1.05), 0.5, 0.07)

	m.SetMat(MatLeaf)
	for i := 0; i < 5; i++ {
		ang := float64(i)*1.3 + xteS(seed, i+40)
		s := c.Add(v3(math.Cos(ang)*0.45, math.Sin(ang)*0.42, -0.2))
		e := s.Add(v3(0.03*xteS(seed, i), 0.03, -(0.4 + 0.35*xteH(seed, i+41))))
		xteTube(m, []V3{s, lerp3(s, e, 0.5).Add(v3(0.04, 0, 0)), e}, 3, 0.012, 0.006, 4, 0, a.Scale(0.6))
	}

	for i := 0; i < 4; i++ {
		ang := float64(i)*1.57 + 0.5 + xteS(seed, i+50)*0.4
		d := v3(math.Cos(ang), math.Sin(ang), 0)
		side := v3(-d.Y, d.X, 0)
		s := d.Mul(0.16)
		e := d.Mul(0.42).Add(v3(0, 0, 0.16))
		mid := lerp3(s, e, 0.5).Add(v3(0, 0, 0.1))
		cc := a.Scale(1.1)
		m.Face(cc, s, mid.Add(side.Mul(0.1)), e, mid)
		m.Face(cc.Scale(0.88), s, mid, e, mid.Sub(side.Mul(0.1)))
	}
	m.SetMat(MatFlat)
	nfl := 6
	rad := 0.035
	if maw {
		nfl, rad = 4, 0.06
	}
	for i := 0; i < nfl; i++ {
		q := xteSpot(c, 0.62, 0.62, 0.32, math.Asin(xteH(seed, i+60)*1.0-0.2), 2*math.Pi*xteH(seed, i+61))
		m.Sphere(q.X, q.Y, q.Z, rad, 6, flower)
		if maw {
			m.Sphere(q.X, q.Y, q.Z+rad*0.4, rad*0.55, 6, hexc(0x3a0a10))
		}
	}
}

func xtePlGiant(m *Mesh, a, b RGB, hh float64, seed int) {
	m.SetMat(MatBark)
	xteTube(m, []V3{v3(0, 0, 0), v3(0.03, 0, hh*0.35), v3(-0.02, 0.03, hh*0.7), v3(0.02, 0, hh*0.95)}, 4, 0.3, 0.1, 14, 0.12, b)
	for i := 0; i < 6; i++ {
		ang := 2*math.Pi*float64(i)/6 + xteS(seed, i)*0.3
		d := v3(math.Cos(ang), math.Sin(ang), 0)
		xteTube(m, []V3{d.Mul(0.12).Add(v3(0, 0, 0.55)), d.Mul(0.3).Add(v3(0, 0, 0.18)), d.Mul(0.62).Add(v3(0, 0, -0.01))}, 3, 0.12, 0.03, 6, 0, b.Scale(0.88))
	}
	lv := []float64{0.42, 0.6, 0.78}
	for li, z0 := range lv {
		for j := 0; j < 3; j++ {
			ang := 2*math.Pi*float64(j)/3 + float64(li)*1.05 + xteS(seed, li*3+j)*0.3
			d := v3(math.Cos(ang), math.Sin(ang), 0)
			L := 0.75 - 0.15*float64(li)
			s := v3(0, 0, hh*z0)
			e := s.Add(d.Mul(L)).Add(v3(0, 0, 0.18))
			xteTube(m, []V3{s, s.Add(d.Mul(L * 0.5)).Add(v3(0, 0, 0.02)), e}, 3, 0.09-0.015*float64(li), 0.035, 7, 0.1, b)
			m.SetMat(MatLeaf)
			c := e.Add(v3(0, 0, 0.1))
			R := 0.42 - 0.06*float64(li)
			cc := a.Scale(0.85 + 0.12*float64(li))
			xteBlob(m, c, R, R*0.9, 0.16, 4, 9, 0.3, seed+li*7+j, cc.Scale(0.75), 0.5, 0.06)
			for k := 0; k < 4; k++ {
				ka := float64(k)*1.6 + xteS(seed, li*11+j*5+k)
				q := c.Add(v3(math.Cos(ka)*R*0.55, math.Sin(ka)*R*0.5, 0.06))
				xteBlob(m, q, R*0.45, R*0.42, 0.13, 4, 7, 0.3, seed+li*31+j*7+k, cc.Scale(0.95+0.1*xteS(seed, k)), 0.5, 0.07)
			}
			xteLeaves(m, c, R*1.05, R*0.95, 0.18, 18, 0.08, 0.5, 0.5, seed+li*5+j, cc)

			for k := 0; k < 2; k++ {
				q := c.Add(v3(math.Cos(float64(k)*2.5)*R*0.7, math.Sin(float64(k)*2.5)*R*0.6, -0.08))
				xteTube(m, []V3{q, q.Add(v3(0.02, 0, -0.18)), q.Add(v3(0, 0.02, -0.38))}, 2, 0.012, 0.005, 4, 0, cc.Scale(0.6))
			}
			m.SetMat(MatBark)
		}
	}
	xteCrown(m, v3(0.02, 0, hh*1.02), 0.5, 0.34, 12, seed+3, a.Scale(1.05), 0.8)
}

func xtePlScrub(m *Mesh, a, b RGB, seed int) {
	m.SetMat(MatRock)
	for i := 0; i < 2; i++ {
		ang := float64(i)*2.6 + xteS(seed, i+90)
		xteRock(m, v3(math.Cos(ang)*0.2, math.Sin(ang)*0.18, 0), 0.07, 0.06, seed+i, hexc(0x8a7a64))
	}
	m.SetMat(MatBark)
	n := 8
	type tip struct {
		p V3
		r float64
	}
	var tips []tip
	for i := 0; i < n; i++ {
		ang := 2*math.Pi*float64(i)/float64(n) + xteS(seed, i)*0.4
		d := v3(math.Cos(ang), math.Sin(ang), 0)
		L := 0.18 + 0.12*xteH(seed, i+10)
		z := 0.28 + 0.24*xteH(seed, i+20)
		e := d.Mul(L).Add(v3(0, 0, z))
		xteTube(m, []V3{d.Mul(0.02), d.Mul(L * 0.5).Add(v3(0, 0, z*0.45)), e}, 3, 0.022, 0.007, 4, 0, b)
		tips = append(tips, tip{e, 0.08 + 0.04*xteH(seed, i+30)})
	}
	for i := 0; i < 3; i++ {
		ang := float64(i)*2.1 + 0.5
		d := v3(math.Cos(ang), math.Sin(ang), 0)
		e := d.Mul(0.32).Add(v3(0, 0, 0.42))
		xteTube(m, []V3{d.Mul(0.03), d.Mul(0.15).Add(v3(0, 0, 0.22)), e}, 3, 0.014, 0.004, 4, 0, b.Scale(1.15))
		xteTube(m, []V3{lerp3(d.Mul(0.15), e, 0.5).Add(v3(0, 0, 0.1)), e.Add(v3(-d.Y*0.1, d.X*0.1, 0.02))}, 1, 0.008, 0.003, 3, 0, b.Scale(1.15))
	}
	m.SetMat(MatLeaf)
	xteBlob(m, v3(0, 0, 0.16), 0.2, 0.2, 0.13, 4, 8, 0.35, seed, a.Scale(0.7), 0.5, 0.08)
	for i, t := range tips {
		cc := a.Scale(0.85 + 0.25*xteH(seed, i+40))
		if i%3 == 2 {
			cc = cc.Mix(hexc(0x9a7a4a), 0.4)
		}
		xteBlob(m, t.p, t.r, t.r, t.r*0.8, 3, 6, 0.4, seed+i*5, cc, 0.5, 0.1)
		xteLeaves(m, t.p, t.r, t.r, t.r*0.8, 6, 0.04, 0.3, 0.3, seed+i*3, cc)
	}
}

func xtePlFungus(m *Mesh, a, b RGB, h float64, seed int, variant plantVariant) {
	rocky := variant == plantRock
	glow := variant == plantGlow
	spots := variant == plantSpotted
	m.SetMat(MatSkin)
	if rocky {
		m.SetMat(MatRock)
	}
	lean := v3(0.08*xteS(seed, 1), 0.08*xteS(seed, 2), 0)
	top := lean.Add(v3(0, 0, h*1.0))
	xteTube(m, []V3{v3(0, 0, 0), lean.Mul(0.3).Add(v3(0, 0, h*0.45)), top}, 4, 0.14, 0.085, 10, 0.05, b)
	m.Sphere(0, 0, 0.04, 0.16, 8, b.Scale(0.9))
	xteCap(m, top.Add(v3(0, 0, -0.04)), 0.56, 0.3, seed, a, b.Scale(0.75), spots, glow)
	for i := 0; i < 3; i++ {
		ang := float64(i)*2.1 + xteS(seed, i+10)
		d := v3(math.Cos(ang), math.Sin(ang), 0)
		hz := 0.22 + 0.16*xteH(seed, i+11)
		base := d.Mul(0.3 + 0.08*xteH(seed, i+12))
		m.SetMat(MatSkin)
		if rocky {
			m.SetMat(MatRock)
		}
		xteTube(m, []V3{base, base.Add(d.Mul(0.04)).Add(v3(0, 0, hz))}, 1, 0.04, 0.03, 6, 0, b)
		xteCap(m, base.Add(d.Mul(0.04)).Add(v3(0, 0, hz-0.01)), 0.13+0.05*xteH(seed, i+13), 0.08, seed+i*9, a.Scale(1.08), b.Scale(0.75), spots, glow)
	}
}

func xteCap(m *Mesh, c V3, R, H float64, seed int, top, gill RGB, spots, glow bool) {
	m.SetMat(MatSkin)
	n := 10
	rings := []float64{1.0, 0.85, 0.6, 0.3, 0}
	zs := []float64{0, 0.45, 0.8, 0.97, 1.0}
	var pts [][]V3
	for ri, rr := range rings {
		row := make([]V3, n)
		for j := 0; j < n; j++ {
			ang := 2 * math.Pi * float64(j) / float64(n)
			w := 1 + (0.06*math.Sin(float64(j)*2.3+float64(seed))+0.07*float64(j%2))*float64(1-ri/4)
			z := c.Z + H*zs[ri]
			if ri == 0 {
				z -= H * 0.12 * (1 + 0.5*math.Sin(float64(j)*1.7+float64(seed)))
			}
			row[j] = v3(c.X+math.Cos(ang)*R*rr*w, c.Y+math.Sin(ang)*R*rr*w, z)
		}
		pts = append(pts, row)
	}
	for ri := 0; ri+1 < len(pts); ri++ {
		for j := 0; j < n; j++ {
			k := (j + 1) % n
			cc := top.Scale(0.82 + 0.1*float64(ri) + 0.05*xteS(seed, ri*n+j))
			m.Face(cc, pts[ri][j], pts[ri][k], pts[ri+1][k], pts[ri+1][j])
		}
	}

	hub := v3(c.X, c.Y, c.Z+H*0.12)
	for j := 0; j < n; j++ {
		k := (j + 1) % n
		m.Face(gill.Scale(0.75+0.35*float64(j%2)), pts[0][j], hub, pts[0][k])
	}
	if spots || glow {
		m.SetMat(MatFlat)
		for i := 0; i < 7; i++ {
			ri := 1 + i%3
			j := (i*5 + seed) % n
			q := pts[ri][j].Add(v3(0, 0, 0.01))
			if glow {
				m.GlowDot(top.Mix(hexc(0xffffff), 0.6), q, R*0.05)
			} else {
				m.Sphere(q.X, q.Y, q.Z, R*0.07, 6, hexc(0xf0e8d8))
			}
		}
	}
}

func xtePlIce(m *Mesh, a, b RGB, seed int) {
	m.SetMat(MatRock)
	xteRock(m, v3(0, 0, 0), 0.2, 0.16, seed, b)
	m.SetMat(MatFlat)
	xteBlob(m, v3(0.01, 0, 0.14), 0.16, 0.14, 0.05, 3, 8, 0.3, seed+1, hexc(0xf2f6fa), 0.3, 0.03)
	m.SetMat(MatCrystal)
	n := 7
	for i := 0; i < n; i++ {
		ang := 2*math.Pi*float64(i)/float64(n) + xteS(seed, i)*0.5
		tilt := 0.25 + 0.35*xteH(seed, i+10)
		d := v3(math.Cos(ang)*math.Sin(tilt), math.Sin(ang)*math.Sin(tilt), math.Cos(tilt))
		L := 0.35 + 0.5*xteH(seed, i+20)
		base := v3(math.Cos(ang)*0.08, math.Sin(ang)*0.08, 0.06)
		xtePrism(m, base, d, L, 0.05+0.03*xteH(seed, i+30), 0.3, 6, a.Scale(0.9+0.15*xteH(seed, i+40)), false)
	}
	xtePrism(m, v3(0, 0, 0.1), v3(0.05, 0.02, 1), 0.85, 0.075, 0.25, 6, a.Mix(hexc(0xffffff), 0.25), false)
	m.SetMat(MatBark)
	for i := 0; i < 2; i++ {
		ang := float64(i)*2.7 + 1
		d := v3(math.Cos(ang), math.Sin(ang), 0)
		e := d.Mul(0.28).Add(v3(0, 0, 0.36))
		xteTube(m, []V3{d.Mul(0.1).Add(v3(0, 0, 0.1)), d.Mul(0.18).Add(v3(0, 0, 0.24)), e}, 3, 0.014, 0.004, 4, 0, hexc(0x4a4a50))
	}
}

func xtePlSwamp(m *Mesh, a, b RGB, h float64, seed int) {
	m.SetMat(MatBark)
	base := v3(0, 0, h*0.3)
	for i := 0; i < 6; i++ {
		ang := 2*math.Pi*float64(i)/6 + xteS(seed, i)*0.4
		d := v3(math.Cos(ang), math.Sin(ang), 0)
		R := 0.32 + 0.12*xteH(seed, i+10)
		xteTube(m, []V3{base.Add(d.Mul(0.04)), d.Mul(R * 0.5).Add(v3(0, 0, h*0.32)), d.Mul(R).Add(v3(0, 0, -0.01))}, 3, 0.045, 0.018, 5, 0, b.Scale(0.85+0.1*xteH(seed, i)))
	}
	top := v3(0.14, 0.06, h*0.95)
	xteTube(m, []V3{base, v3(-0.05, 0.04, h*0.55), v3(0.08, -0.02, h*0.75), top}, 4, 0.11, 0.055, 8, 0.15, b)
	for i := 0; i < 3; i++ {
		ang := float64(i)*2.2 + xteS(seed, i+20)
		s := lerp3(base, top, 0.75)
		e := s.Add(v3(math.Cos(ang)*0.4, math.Sin(ang)*0.4, 0.18))
		xteTube(m, []V3{s, lerp3(s, e, 0.5).Add(v3(0, 0, 0.1)), e}, 3, 0.04, 0.012, 5, 0, b)
	}
	c := top.Add(v3(-0.05, 0, 0.12))
	m.SetMat(MatLeaf)
	for i := 0; i < 7; i++ {
		ang := float64(i)*0.9 + xteS(seed, i+30)
		q := c.Add(v3(math.Cos(ang)*0.3, math.Sin(ang)*0.28, -0.04*float64(i%3)))
		xteBlob(m, q, 0.24, 0.22, 0.12, 4, 7, 0.35, seed+i*7, a.Scale(0.75+0.25*xteH(seed, i+31)), 0.5, 0.07)
	}
	xteBlob(m, c, 0.3, 0.28, 0.14, 4, 8, 0.3, seed+2, a.Scale(0.65), 0.5, 0.05)
	moss := a.Mix(hexc(0x8a9a7a), 0.35)
	for i := 0; i < 9; i++ {
		ang := float64(i)*0.7 + xteS(seed, i+40)
		s := c.Add(v3(math.Cos(ang)*0.4, math.Sin(ang)*0.36, -0.1))
		L := 0.2 + 0.3*xteH(seed, i+41)
		w := 0.03
		side := v3(-math.Sin(ang), math.Cos(ang), 0).Mul(w)
		m.Face(moss.Scale(0.75+0.3*xteH(seed, i+42)), s.Add(side), s.Sub(side), s.Add(v3(0.02, 0, -L)))
	}
}

func xtePlScrap(m *Mesh, a, b RGB, seed int, variant plantVariant, lava bool) {
	switch {
	case variant == plantVein:
		m.SetMat(MatRock)
		xteRock(m, v3(0, 0, 0), 0.3, 0.14, seed, b.Scale(1.2))
		m.SetMat(MatCrystal)
		glow := hexc(0xff7a20)
		if !lava {
			glow = hexc(0x80c0ff)
		}
		for i := 0; i < 8; i++ {
			ang := float64(i)*0.8 + xteS(seed, i)*0.4
			tilt := 0.2 + 0.5*xteH(seed, i+10)
			d := v3(math.Cos(ang)*math.Sin(tilt), math.Sin(ang)*math.Sin(tilt), math.Cos(tilt))
			base := v3(math.Cos(ang)*0.12, math.Sin(ang)*0.1, 0.06)
			xtePrism(m, base, d, 0.25+0.35*xteH(seed, i+20), 0.06+0.03*xteH(seed, i+30), 0.35, 5, a.Scale(0.55+0.2*xteH(seed, i+40)), false)
		}
		m.SetMat(MatFlat)
		for i := 0; i < 5; i++ {
			ang := float64(i)*1.3 + 0.4
			p := v3(math.Cos(ang)*0.2, math.Sin(ang)*0.17, 0.05)
			q := p.Add(v3(math.Cos(ang+1.4)*0.1, math.Sin(ang+1.4)*0.1, 0.04))
			m.Glow(glow, p, q, q.Add(v3(0, 0, 0.012)), p.Add(v3(0, 0, 0.012)))
		}
	case variant == plantDepot:
		m.SetMat(MatPaint)
		W := WorldFrame()
		xteTank(m, v3(-0.08, 0, 0), 0.2, 0.58, a, b)
		xteTank(m, v3(0.22, 0.14, 0), 0.12, 0.36, a.Scale(0.92), b)
		m.SetMat(MatMetal)
		xteTube(m, []V3{v3(-0.08, 0, 0.45), v3(0.1, 0.07, 0.48), v3(0.22, 0.14, 0.3)}, 3, 0.025, 0.025, 6, 0, b.Scale(1.2))
		m.SetMat(MatPaint)
		m.BevelBox(W.At(0.1, -0.24, 0.08).Yaw(0.3), 0.12, 0.09, 0.08, 0.015, b.Scale(1.1), b.Scale(1.25))
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0x80e0ff), v3(-0.08, -0.2, 0.36), 0.02)
	case variant == plantExtractor:
		m.SetMat(MatScrap)
		xteBlob(m, v3(0, 0, 0), 0.34, 0.3, 0.12, 3, 9, 0.3, seed, b.Scale(1.3), 0.4, 0.1)
		m.SetMat(MatPaint)
		W := WorldFrame()
		tow := W.At(-0.05, 0, 0.1).Yaw(0.4).Roll(0.35)
		for _, s := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
			m.BevelBox(tow.At(s[0]*0.08, s[1]*0.08, 0.25), 0.015, 0.015, 0.26, 0.004, hexc(0xb08030), hexc(0xc89040))
		}
		for k := 0; k < 4; k++ {
			m.BevelBox(tow.At(0, 0, 0.08+0.12*float64(k)), 0.1, 0.1, 0.01, 0.004, hexc(0xa07028), hexc(0xb88838))
		}
		m.SetMat(MatMetal)
		d := tow.P(0, 0, 0.62).Sub(tow.O).Norm()
		m.LatheAxis(tow.P(0, 0, 0.5), d, 0.18, [][2]float64{{0, 0.06}, {1, 0}}, 8, hexc(0x7a7470), true)
		m.BevelBox(W.At(0.22, -0.12, 0.06).Yaw(1.1).Roll(0.3), 0.14, 0.06, 0.05, 0.01, a, a.Scale(1.15))
	default:
		xteScrapHeap(m, a, b, seed)
	}
}

func xteTank(m *Mesh, c V3, r, H float64, body, band RGB) {
	m.LatheAxis(c, v3(0, 0, 1), H, [][2]float64{{0, r}, {0.88, r}, {0.96, r * 0.8}, {1, r * 0.4}}, 8, body, true)
	for _, z := range []float64{0.2, 0.62} {
		m.LatheAxis(c.Add(v3(0, 0, H*z)), v3(0, 0, 1), 0.035, [][2]float64{{0, r * 1.04}, {1, r * 1.04}}, 8, band, false)
	}
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.Rod(c.Add(v3(r*0.8, d*0.025, 0)), c.Add(v3(r*0.8, d*0.025, H*0.9)), 0.006, 0.006, 4, band.Scale(1.2))
	}
	m.SetMat(MatPaint)
}

func xteScrapHeap(m *Mesh, a, b RGB, seed int) {
	W := WorldFrame()
	rust := a.Mix(hexc(0x8a5a3a), 0.35)
	m.SetMat(MatScrap)
	xteBlob(m, v3(0, 0, 0), 0.38, 0.32, 0.2, 4, 10, 0.35, seed, rust.Scale(0.85), 0.5, 0.1)
	m.SetMat(MatPaint)
	for i := 0; i < 3; i++ {
		ang := float64(i)*2.1 + xteS(seed, i)*0.5
		f := W.At(math.Cos(ang)*0.12, math.Sin(ang)*0.1, 0.18).Yaw(ang + 1.2).Pitch(0.35 + 0.3*xteH(seed, i+3))
		L := 0.24 + 0.1*xteH(seed, i+5)
		c := a.Scale(0.85 + 0.2*xteH(seed, i+6))
		m.BevelBox(f, L, 0.012, 0.035, 0.004, c, c.Scale(1.1))
		m.BevelBox(f.At(0, 0, 0.032), L, 0.035, 0.008, 0.003, c.Scale(1.05), c.Scale(1.15))
		m.BevelBox(f.At(0, 0, -0.032), L, 0.035, 0.008, 0.003, c.Scale(0.95), c)
	}
	for i := 0; i < 4; i++ {
		ang := float64(i)*1.6 + 0.4
		f := W.At(math.Cos(ang)*0.2, math.Sin(ang)*0.17, 0.1).Yaw(ang).Roll(0.6 * xteS(seed, i+10)).Pitch(0.4 * xteS(seed, i+11))
		c := b.Scale(0.9 + 0.3*xteH(seed, i+12))
		if i == 1 {
			c = hexc(0x8a6a3a)
		}
		m.BevelBox(f, 0.1, 0.075, 0.008, 0.004, c, c.Scale(1.12))
	}
	m.SetMat(MatMetal)
	xteTube(m, []V3{v3(-0.25, 0.05, 0.06), v3(-0.05, 0.12, 0.2), v3(0.18, 0.2, 0.12)}, 3, 0.03, 0.03, 7, 0, b.Scale(1.15))
	m.Wheel(W.At(0.16, -0.16, 0.1).Yaw(0.9).Roll(1.1), v3(0.16, -0.16, 0.1), 0.08, 0.04, 10, hexc(0x2a2826), hexc(0x6a6460))
	m.SetMat(MatFlat)
	xteTube(m, []V3{v3(0.05, -0.2, 0.1), v3(0.12, -0.3, 0.05), v3(0.25, -0.28, 0.01)}, 3, 0.008, 0.008, 4, 0, hexc(0x2a2a2a))
	m.GlowDot(hexc(0xffa040), v3(-0.06, -0.1, 0.27), 0.012)
}

func xtePlCrystal(m *Mesh, a, b RGB, h float64, seed int, variant plantVariant) {
	switch {
	case variant == plantObelisk:
		W := WorldFrame()
		m.SetMat(MatPaint)
		m.BevelBox(W.At(0, 0, 0.06), 0.24, 0.24, 0.06, 0.02, b.Scale(0.9), b)
		H := h * 1.5
		m.LoftF(W.At(0, 0, 0.12).Pitch(math.Pi/2), []float64{0, H}, [][][2]float64{secOctC(0.26, 0.26, 0.05), secOctC(0.14, 0.14, 0.03)}, b.Scale(1.1), false)
		m.SetMat(MatMetal)
		m.Pyramid(-0.07, -0.07, 0.07, 0.07, 0.12+H, 0.16, b.Scale(1.3))
		m.SetMat(MatFlat)
		for _, s := range []float64{-1, 1} {
			for k := 0; k < 6; k++ {
				z0 := 0.2 + float64(k)*H*0.14
				w := 0.13 - 0.06*(z0-0.12)/H
				m.Glow(a, v3(s*w*1.01, -0.02, z0), v3(s*w*1.01, 0.02, z0), v3(s*w*0.98, 0.02, z0+H*0.09), v3(s*w*0.98, -0.02, z0+H*0.09))
				m.Glow(a, v3(-0.02, s*w*1.01, z0+0.04), v3(0.02, s*w*1.01, z0+0.04), v3(0.02, s*w*0.98, z0+0.04+H*0.06), v3(-0.02, s*w*0.98, z0+0.04+H*0.06))
			}
		}
		m.GlowDot(a, v3(0, 0, 0.12+H+0.17), 0.035)
	case variant == plantPillar:
		m.SetMat(MatRock)
		xteRock(m, v3(0, 0, 0), 0.26, 0.12, seed, b)
		m.SetMat(MatCrystal)
		xtePrism(m, v3(0, 0, 0.05), v3(0.04, 0.02, 1), h*1.35, 0.11, 0.18, 6, a, true)
		for i := 0; i < 5; i++ {
			ang := 2*math.Pi*float64(i)/5 + xteS(seed, i)*0.4
			tilt := 0.3 + 0.3*xteH(seed, i+10)
			d := v3(math.Cos(ang)*math.Sin(tilt), math.Sin(ang)*math.Sin(tilt), math.Cos(tilt))
			xtePrism(m, v3(math.Cos(ang)*0.1, math.Sin(ang)*0.1, 0.04), d, 0.3+0.35*xteH(seed, i+20), 0.05+0.025*xteH(seed, i+30), 0.3, 6, a.Scale(0.85+0.2*xteH(seed, i)), i%2 == 0)
		}
	default:
		m.SetMat(MatBark)
		top := v3(0.05*xteS(seed, 1), 0.05*xteS(seed, 2), h*1.0)
		xteTube(m, []V3{v3(0, 0, 0), v3(-0.04, 0.02, h*0.45), top}, 4, 0.08, 0.04, 7, 0.1, b)
		xteRoots(m, v3(0, 0, 0), 3, 0.07, 0.12, seed, b.Scale(0.9))
		type br struct{ e V3 }
		var ends []V3
		for i := 0; i < 4; i++ {
			ang := 2*math.Pi*float64(i)/4 + xteS(seed, i+5)*0.5
			s := lerp3(v3(0, 0, h*0.45), top, 0.4+0.15*float64(i%2))
			e := s.Add(v3(math.Cos(ang)*0.32, math.Sin(ang)*0.32, 0.28))
			xteTube(m, []V3{s, lerp3(s, e, 0.5).Add(v3(0, 0, -0.03)), e}, 3, 0.03, 0.012, 5, 0, b)
			ends = append(ends, e)
		}
		ends = append(ends, top)
		m.SetMat(MatCrystal)
		for i, e := range ends {
			for k := 0; k < 4; k++ {
				ang := float64(k)*1.6 + float64(i)
				d := v3(math.Cos(ang)*0.5, math.Sin(ang)*0.5, 1)
				xtePrism(m, e.Add(v3(0, 0, -0.03)), d, 0.16+0.12*xteH(seed, i*5+k), 0.03, 0.4, 5, a.Scale(0.85+0.25*xteH(seed, i*7+k)), k == 0)
			}
		}
		m.SetMat(MatFlat)
		m.GlowDot(a.Mix(hexc(0xffffff), 0.4), top.Add(v3(0, 0, 0.1)), 0.04)
	}
}

func xtePlThorn(m *Mesh, a, b RGB, h float64, seed int, blade bool) {
	if blade {
		m.SetMat(MatPaint)
		m.SetMat(MatMetal)
		xteRock(m, v3(0, 0, 0), 0.18, 0.08, seed, b)
		for i := 0; i < 7; i++ {
			ang := 2*math.Pi*float64(i)/7 + xteS(seed, i)*0.3
			d := v3(math.Cos(ang), math.Sin(ang), 0)
			side := v3(-d.Y, d.X, 0)
			L := 0.5 + 0.5*xteH(seed, i+10)
			bend := 0.18 + 0.1*xteH(seed, i+20)
			var spine []V3
			for k := 0; k <= 6; k++ {
				t := float64(k) / 6
				spine = append(spine, d.Mul(0.06+bend*t*t).Add(v3(0, 0, 0.04+L*t)))
			}
			c := a.Scale(0.9 + 0.3*xteH(seed, i+30))
			for k := 1; k < len(spine); k++ {
				t := float64(k) / 6
				w0, w1 := 0.05*(1-float64(k-1)/6), 0.05*(1-t)
				p0, p1 := spine[k-1], spine[k]
				m.Face(c, p0.Add(side.Mul(w0)), p1.Add(side.Mul(w1)), p1.Add(d.Mul(0.025)), p0.Add(d.Mul(0.025)))
				m.Face(c.Scale(0.8), p0.Sub(side.Mul(w0)), p0.Add(d.Mul(0.025)), p1.Add(d.Mul(0.025)), p1.Sub(side.Mul(w1)))
			}
		}
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xc060ff), v3(0, 0, 0.12), 0.03)
		return
	}
	m.SetMat(MatBark)
	top := v3(0.1*xteS(seed, 1), 0.1*xteS(seed, 2), h*0.75)
	xteTube(m, []V3{v3(0, 0, 0), v3(-0.05, 0.03, h*0.3), top}, 4, 0.08, 0.045, 7, 0.18, b)
	xteRoots(m, v3(0, 0, 0), 4, 0.07, 0.14, seed, b.Scale(0.9))
	var branch func(s, d V3, L, r float64, depth, id int)
	branch = func(s, d V3, L, r float64, depth, id int) {
		e := s.Add(d.Mul(L))
		mid := lerp3(s, e, 0.5).Add(v3(0.04*xteS(seed, id), 0.04*xteS(seed, id+1), 0.02))
		xteTube(m, []V3{s, mid, e}, 2, r, r*0.55, 5, 0, a.Scale(0.9+0.15*float64(depth)))
		for k := 0; k < 2; k++ {
			q := lerp3(s, e, 0.35+0.4*float64(k))
			sd := v3(-d.Y, d.X, 0.3).Norm().Mul(ternF(k == 0, 1, -1))
			m.LatheAxis(q, sd, 0.05, [][2]float64{{0, r * 0.5}, {1, 0}}, 4, a.Scale(1.1), false)
		}
		if depth >= 2 {
			return
		}
		for k := 0; k < 2; k++ {
			ang := ternF(k == 0, 0.6, -0.6) + 0.3*xteS(seed, id+k+5)
			nd := rotZ(d, ang).Add(v3(0, 0, 0.25)).Norm()
			branch(e, nd, L*0.62, r*0.55, depth+1, id*3+k+7)
		}
	}
	for i := 0; i < 3; i++ {
		ang := 2*math.Pi*float64(i)/3 + xteS(seed, i+40)*0.4
		d := v3(math.Cos(ang), math.Sin(ang), 0.7).Norm()
		branch(lerp3(v3(0, 0, h*0.3), top, 0.6+0.2*float64(i)/2), d, 0.32, 0.035, 0, i*11+3)
	}
}

func xtePlTentacle(m *Mesh, a, b RGB, h float64, seed int) {
	m.SetMat(MatSkin)
	xteBlob(m, v3(0, 0, 0.04), 0.28, 0.26, 0.14, 4, 9, 0.3, seed, b, 0.5, 0.08)
	glow := a.Mix(hexc(0xffffff), 0.4)
	for i := 0; i < 5; i++ {
		ang := 2*math.Pi*float64(i)/5 + xteS(seed, i)*0.4
		d := v3(math.Cos(ang), math.Sin(ang), 0)
		side := v3(-d.Y, d.X, 0)
		H := h * (0.6 + 0.45*xteH(seed, i+10))
		pts := []V3{d.Mul(0.1).Add(v3(0, 0, 0.08)), d.Mul(0.2).Add(v3(0, 0, H*0.35)), d.Mul(0.08).Add(side.Mul(0.1)).Add(v3(0, 0, H*0.7)), d.Mul(0.2).Add(side.Mul(0.05)).Add(v3(0, 0, H)), d.Mul(0.32).Add(v3(0, 0, H*0.95)), d.Mul(0.3).Add(side.Mul(-0.05)).Add(v3(0, 0, H*0.85))}
		c := a.Scale(0.85 + 0.2*xteH(seed, i+20))
		path := Spline(pts, 4)
		m.SweepF(path, v3(1, 0, 0), func(k int, t float64) [][2]float64 {
			r := 0.065*(1-t) + 0.008
			r *= 1 + 0.12*math.Sin(t*30)
			return secCirc(r, r, 7)
		}, c, true)
		for k := 1; k < 3; k++ {
			q := path[k*len(path)/4]
			m.SetMat(MatFlat)
			n0 := len(m.cur.F)
			m.Sphere(q.X+d.X*0.05, q.Y+d.Y*0.05, q.Z, 0.045, 7, glow)
			xteGlowFrom(m, n0)
			m.GlowDot(glow, v3(q.X+d.X*0.08, q.Y+d.Y*0.08, q.Z+0.02), 0.02)
			m.SetMat(MatSkin)
		}
	}
}

func xtePlReromi(m *Mesh, a, b RGB, h float64, seed int, flower RGB) {
	m.SetMat(MatCeramic)
	top := v3(-0.04, 0.05, h*1.2)
	xteTube(m, []V3{v3(0, 0, 0), v3(0.14, 0, h*0.45), v3(-0.02, 0.03, h*0.85), top}, 4, 0.075, 0.03, 9, 0, b)
	xteRoots(m, v3(0, 0, 0), 3, 0.06, 0.12, seed, b.Scale(0.95))
	c := top.Add(v3(0, 0, 0.05))
	xteCrown(m, c, 0.42, 0.28, 10, seed, a.Scale(1.15), 0.6)
	m.SetMat(MatLeaf)
	for i := 0; i < 16; i++ {
		ang := 2*math.Pi*float64(i)/16 + xteS(seed, i)*0.2
		s := c.Add(v3(math.Cos(ang)*0.4, math.Sin(ang)*0.38, -0.08))
		L := 0.4 + 0.35*xteH(seed, i+10)
		out := v3(math.Cos(ang), math.Sin(ang), 0).Mul(0.06)
		side := v3(-math.Sin(ang), math.Cos(ang), 0).Mul(0.04)
		e := s.Add(out).Add(v3(0, 0, -L))
		mid := lerp3(s, e, 0.4).Add(out)
		cc := a.Scale(0.8 + 0.3*xteH(seed, i+20))
		m.Face(cc, s.Add(side), mid.Add(side.Mul(0.8)), mid.Sub(side.Mul(0.8)), s.Sub(side))
		m.Face(cc.Scale(0.92), mid.Add(side.Mul(0.8)), e, mid.Sub(side.Mul(0.8)))
	}
	m.SetMat(MatFlat)
	for i := 0; i < 6; i++ {
		q := xteSpot(c, 0.42, 0.42, 0.28, math.Asin(xteH(seed, i+60)*1.2-0.2), 2*math.Pi*xteH(seed, i+61))
		m.GlowDot(flower, q, 0.025)
	}
}

func xtePlAcacia(m *Mesh, a, b RGB, h float64, seed int) {
	m.SetMat(MatBark)
	fork := v3(0.03, 0, h*0.5)
	xteTube(m, []V3{v3(0, 0, 0), v3(0.02, 0, h*0.25), fork}, 3, 0.07, 0.05, 7, 0.12, b)
	xteRoots(m, v3(0, 0, 0), 3, 0.06, 0.1, seed, b.Scale(0.9))
	R := 0.66
	topz := h * 1.08
	for i := 0; i < 3; i++ {
		ang := 2*math.Pi*float64(i)/3 + xteS(seed, i)*0.5
		e := v3(math.Cos(ang)*R*0.55, math.Sin(ang)*R*0.5, topz-0.04)
		xteTube(m, []V3{fork, lerp3(fork, e, 0.5).Add(v3(0, 0, 0.04)), e}, 3, 0.045, 0.02, 6, 0.1, b)
		for k := 0; k < 2; k++ {
			ka := ang + ternF(k == 0, 0.7, -0.7)
			q := e.Add(v3(math.Cos(ka)*0.18, math.Sin(ka)*0.18, 0.02))
			xteTube(m, []V3{lerp3(fork, e, 0.7), q}, 1, 0.018, 0.01, 4, 0, b)
		}
	}
	m.SetMat(MatLeaf)
	c := v3(0, 0, topz)
	xteBlob(m, c, R*0.8, R*0.75, 0.09, 3, 10, 0.2, seed, a.Scale(0.6), 0.6, 0.05)
	for i := 0; i < 11; i++ {
		ang := 2*math.Pi*xteH(seed, i+30) + float64(i)
		rr := R * (0.25 + 0.6*math.Sqrt(xteH(seed, i+31)))
		q := c.Add(v3(math.Cos(ang)*rr, math.Sin(ang)*rr*0.92, 0.04+0.04*(1-rr/R)))
		cc := a.Scale(0.85 + 0.25*xteH(seed, i+32))
		xteBlob(m, q, 0.22, 0.2, 0.08, 3, 7, 0.3, seed+i*7, cc, 0.7, 0.07)
	}
	xteLeaves(m, c, R*0.98, R*0.92, 0.1, 50, 0.07, 0.5, 0.1, seed+5, a)
}

func xtePlPlanter(m *Mesh, a, b RGB, seed int) {
	W := WorldFrame()
	m.SetMat(MatPaint)
	m.BevelBox(W.At(0, 0, 0.09), 0.36, 0.24, 0.09, 0.02, b, b.Scale(1.12))
	m.BevelBox(W.At(0, 0, 0.185), 0.38, 0.26, 0.012, 0.008, b.Scale(1.2), b.Scale(1.3))
	m.SetMat(MatFlat)
	m.Face(hexc(0x3a2c20), v3(-0.34, -0.22, 0.19), v3(0.34, -0.22, 0.19), v3(0.34, 0.22, 0.19), v3(-0.34, 0.22, 0.19))
	for _, c := range [][2]float64{{-0.34, -0.22}, {0.34, -0.22}, {-0.34, 0.22}, {0.34, 0.22}} {
		m.GlowDot(hexc(0x9ad8ff), v3(c[0]*1.08, c[1]*1.08, 0.2), 0.012)
	}
	m.SetMat(MatBark)
	for i, x := range []float64{-0.18, 0.17} {
		hz := 0.5 + 0.08*xteH(seed, i)
		xteTube(m, []V3{v3(x, 0, 0.19), v3(x+0.01, 0, hz)}, 1, 0.025, 0.018, 6, 0, hexc(0x5a4a3a))
		m.SetMat(MatLeaf)
		xteBlob(m, v3(x, 0, hz+0.08), 0.16, 0.16, 0.15, 5, 9, 0.12, seed+i*7, a.Scale(0.95+0.12*float64(i)), 0.6, 0.05)
		xteLeaves(m, v3(x, 0, hz+0.08), 0.16, 0.16, 0.15, 18, 0.035, 0.2, 0.4, seed+i, a)
		m.SetMat(MatBark)
	}
	m.SetMat(MatLeaf)
	for i := 0; i < 3; i++ {
		x := -0.24 + 0.24*float64(i)
		xteBlob(m, v3(x, 0.12, 0.23), 0.08, 0.07, 0.06, 3, 7, 0.3, seed+i*3, a.Scale(0.8), 0.5, 0.08)
	}
}

func xteScale(m *Mesh, k float64) {
	m.Transform(func(q V3) V3 { return q.Mul(k) })
}
