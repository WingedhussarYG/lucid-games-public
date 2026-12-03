package main

import (
	"math"
	"sort"
)

func pwcBurrowDeco(m *Mesh, P fwaBP) {
	age := P.age
	cx := -.03
	m.SetMat(MatRock)
	for i := 0; i < 16; i++ {
		a := (float64(i) + .5*dtHash(i, 3)) / 16 * 2 * math.Pi
		if math.Abs(math.Remainder(a, 2*math.Pi)) < .3 {
			continue
		}
		m.BevelBox(WorldFrame().At(cx+math.Cos(a)*.42, math.Sin(a)*.42, .05).Yaw(a+.3*dtHash(i, 5)), .035+.012*dtHash(i, 1), .028, .024, .01, P.stoneD.Scale(.85+.3*dtHash(i, 7)), P.stone)
	}
	prof := [][2]float64{{.06, .39}, {.13, .36}, {.2, .3}, {.26, .2}}
	for i := 0; i < 10; i++ {
		a0, a1 := float64(i)/10*2*math.Pi+.15, float64(i+1)/10*2*math.Pi+.05
		if math.Abs(math.Remainder((a0+a1)/2, 2*math.Pi)) < .35 {
			continue
		}
		for k := 0; k < 3; k++ {
			if dtHash(i, k+20) < .45 {
				continue
			}
			z0, r0, z1, r1 := prof[k][0], prof[k][1]+.006, prof[k+1][0], prof[k+1][1]+.006
			col := ternRGB(dtHash(i, k) < .5, P.hide, hexc(0x5a4a32))
			m.SetMat(MatCloth)
			P0 := v3(cx+math.Cos(a0)*r0, math.Sin(a0)*r0, z0+.03)
			P1 := v3(cx+math.Cos(a1)*r0, math.Sin(a1)*r0, z0+.03)
			Q1 := v3(cx+math.Cos(a1)*r1, math.Sin(a1)*r1, z1+.03)
			Q0 := v3(cx+math.Cos(a0)*r1, math.Sin(a0)*r1, z1+.03)
			m.Face(col.Scale(.9+.15*dtHash(i, k+5)), P0, P1, Q1, Q0)
			m.SetMat(MatFlat)
			fwaStitch(m, P0, Q0, v3(math.Cos(a0), math.Sin(a0), .6).Norm(), 3, hexc(0x2a1a10))
		}
	}
	m.SetMat(MatLog)
	for i := 0; i < 6; i++ {
		a := float64(i)/6*2*math.Pi + .52
		var pts []V3
		for k := 0; k <= 5; k++ {
			t := float64(k) / 5
			r := .43 * math.Cos(t*math.Pi/2*.92)
			pts = append(pts, v3(cx+math.Cos(a)*r, math.Sin(a)*r, .04+.29*math.Sin(t*math.Pi/2)+.012))
		}
		pts = append(pts, v3(cx-math.Cos(a)*.05, -math.Sin(a)*.05, .4))
		m.TubePath(pts, .014, .01, 6, P.timber)
	}
	m.SetMat(MatPlank)
	for _, s := range []float64{-1, 1} {
		m.Face(P.wood.Scale(.95), v3(.2, s*.11, .17), v3(.42, s*.11, .17), v3(.42, 0, .24), v3(.2, 0, .24))
		for k := 0; k < 4; k++ {
			x := .22 + .06*float64(k)
			m.Groove(v3(x, s*.11, .17), v3(x, 0, .24), v3(0, s, 1).Norm(), .004, P.timber)
		}
	}
	fwaOTusks(m, P, .45, 0, 0, .13, .26+.03*float64(min(age, 2)), .022)
	for _, a := range []float64{1.3, -1.3, math.Pi} {
		d := v3(math.Cos(a), math.Sin(a), 0)
		t := v3(-d.Y, d.X, 0)
		p := v3(cx, 0, .14).Add(d.Mul(.37))
		m.SetMat(MatFlat)
		m.Face(P.dark, p.Add(t.Mul(-.04)), p.Add(t.Mul(.04)), p.Add(t.Mul(.035)).Add(v3(0, 0, .035)).Add(d.Mul(-.01)), p.Add(t.Mul(-.035)).Add(v3(0, 0, .035)).Add(d.Mul(-.01)))
		m.SetMat(MatLog)
		fwaBeam(m, p.Add(t.Mul(-.05)).Add(d.Mul(.006)), p.Add(t.Mul(.05)).Add(d.Mul(.006)), .008, P.timber)
		fwaBeam(m, p.Add(t.Mul(-.045)).Add(v3(0, 0, .042)), p.Add(t.Mul(.045)).Add(v3(0, 0, .042)), .007, P.timber)
	}
	n := 6
	if age >= 1 {
		n = 12
	}
	m.SetMat(MatLog)
	for i := 0; i < n; i++ {
		a := (float64(i) + .5) / float64(n) * 2 * math.Pi
		if math.Abs(math.Remainder(a, 2*math.Pi)) < .4 {
			continue
		}
		d := v3(math.Cos(a), math.Sin(a), 0)
		b := v3(cx, 0, 0).Add(d.Mul(.47))
		m.Tube(b, b.Add(d.Mul(.05)).Add(v3(0, 0, .14)), .01, 5, P.wood)
		m.SetMat(MatFlat)
		xpcSpike(m, b.Add(d.Mul(.05)).Add(v3(0, 0, .14)), b.Add(d.Mul(.065)).Add(v3(0, 0, .18)), .016, hexc(0xc89a60))
		m.SetMat(MatLog)
	}
	if age >= 3 {
		m.SetMat(MatMetal)
		m.Lathe(cx, 0, .2, .016, [][2]float64{{0, .31}, {1, .305}}, 12, P.iron, false)
		dwcaODrum(m, P, .3, -.3, .03)
	}
}

func pwcRoostDeco(m *Mesh, P fwaBP) {
	m.SetMat(MatCloth)
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * 2 * math.Pi
		for _, t := range []float64{.32, .68} {
			p := v3(math.Cos(a)*(.3-.16*t), math.Sin(a)*(.3-.16*t), .5*t)
			m.Torus(p, v3(-math.Cos(a)*.14, -math.Sin(a)*.14, .5).Norm(), .024, .006, 8, 3, hexc(0x8a6a42))
		}
	}
	m.SetMat(MatLog)
	for i := 0; i < 26; i++ {
		a := float64(i) / 26 * 2 * math.Pi
		b := a + .5
		r0, r1 := .24+.06*dtHash(i, 3), .26+.05*dtHash(i, 4)
		m.Tube(v3(math.Cos(a)*r0, math.Sin(a)*r0, .52+.03*dtHash(i, 1)), v3(math.Cos(b)*r1, math.Sin(b)*r1, .58+.03*dtHash(i, 2)), .006, 4, hexc(0x6a4a2a).Scale(.85+.3*dtHash(i, 5)))
	}
	m.SetMat(MatFlat)
	for i := 0; i < 6; i++ {
		a := float64(i) * 1.1
		p := v3(math.Cos(a)*.12, math.Sin(a)*.12, .545)
		d := v3(math.Cos(a+1), math.Sin(a+1), .2).Norm()
		pwcFeather(m, p, p.Add(d.Mul(.07)), v3(0, 0, 1).Cross(d).Norm(), .012, ternRGB(i%2 == 0, hexc(0x8a4a2a), hexc(0xc89a50)))
	}
	for i := 0; i < 3; i++ {
		a := float64(i)*2.1 + .4
		p := v3(math.Cos(a)*.2, math.Sin(a)*.2, .5)
		m.SetMat(MatMetal)
		m.Tube(p, p.Add(v3(0, 0, -.06)), .003, 3, P.iron)
		m.SetMat(MatSkin)
		m.Ellipsoid(p.Add(v3(0, 0, -.07)), p.Add(v3(0, 0, -.16)), .028, 8, hexc(0x9a3a2a))
		m.SetMat(MatFlat)
		m.Tube(p.Add(v3(0, 0, -.15)), p.Add(v3(0, 0, -.19)), .008, 4, P.bone)
	}
	m.SetMat(MatPlank)
	fwaBx(m, WorldFrame(), -.42, -.24, .3, .4, 0, .05, .005, P.wood)
	m.SetMat(MatSkin)
	for k := 0; k < 3; k++ {
		m.Stud(v3(-.38+.06*float64(k), .35, .05), v3(0, 0, 1), .022, .015, hexc(0x8a2a22))
	}
	dwcaOBones(m, P, .36, .36)
	dwcaOBones(m, P, -.3, -.4)
}

func pwcEmbassyDeco(m *Mesh, P fwaBP) {
	age := P.age
	fx, fy := .36, -.3
	m.SetMat(MatRock)
	for k := 0; k < 7; k++ {
		a := float64(k) / 7 * 2 * math.Pi
		m.Stud(v3(fx+math.Cos(a)*.05, fy+math.Sin(a)*.05, .036), v3(0, 0, 1), .014, .014, P.stoneD.Scale(.9+.2*dtHash(k, 2)))
	}
	dwcbFlame(m, v3(fx, fy, .045), .035, .09, hexc(0xff9a40))
	m.SetMat(MatLog)
	for _, d := range []float64{-1, 1} {
		m.LatheAxis(v3(fx-.06, fy+d*.1, .05), v3(1, 0, 0), .13, [][2]float64{{0, .018}, {1, .018}}, 8, P.wood, true)
	}
	m.SetMat(MatCloth)
	m.Face(P.red.Mix(P.hide, .3), v3(.16, -.46, .037), v3(.48, -.46, .037), v3(.48, -.12, .037), v3(.16, -.12, .037))
	m.SetMat(MatFlat)
	m.Face(P.hide.Scale(.8), v3(.18, -.44, .038), v3(.46, -.44, .038), v3(.46, -.42, .038), v3(.18, -.42, .038))
	if age >= 1 {
		x, y := .37, .34
		m.SetMat(MatMetal)
		for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			m.Lathe(x+q[0]*.07, y+q[1]*.07, .036, .17, [][2]float64{{0, .009}, {1, .007}}, 6, hexc(0xd9aa3c), true)
		}
		m.SetMat(MatCloth)
		m.Lathe(x, y, .2, .1, [][2]float64{{0, .12}, {.3, .09}, {1, .01}}, 8, hexc(0xa8241e), false)
		m.SetMat(MatMetal)
		xpcSpike(m, v3(x, y, .29), v3(x, y, .4), .012, hexc(0xd9aa3c))
		m.GlowDot(hexc(0x80ff80), v3(x, y, .33), .012)
	}
	if age >= 2 {
		x, y := .08, -.42
		m.SetMat(MatLog)
		for k := 0; k < 3; k++ {
			a := float64(k) / 3 * 2 * math.Pi
			m.Tube(v3(x+math.Cos(a)*.07, y+math.Sin(a)*.07, 0), v3(x-math.Cos(a)*.01, y-math.Sin(a)*.01, .22), .006, 4, P.timber)
		}
		m.SetMat(MatCloth)
		for k := 0; k < 3; k++ {
			a0, a1 := float64(k)/3*2*math.Pi, float64(k+1)/3*2*math.Pi
			m.Face(hexc(0x4a3a5a).Scale(.9+.1*float64(k)), v3(x, y, .2), v3(x+math.Cos(a0)*.075, y+math.Sin(a0)*.075, .03), v3(x+math.Cos((a0+a1)/2)*.06, y+math.Sin((a0+a1)/2)*.06, .06), v3(x+math.Cos(a1)*.075, y+math.Sin(a1)*.075, .03))
		}
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0x90ff60), v3(x+.06, y-.03, .05), .01)
	}
	if age >= 3 {
		m.SetMat(MatFlat)
		for i := 0; i < 3; i++ {
			a0, a1 := (float64(i)-1.5)*.7, (float64(i)-.5)*.7
			p, q := v3(.4*math.Cos(a0)-.02, .44*math.Sin(a0), .22), v3(.4*math.Cos(a1)-.02, .44*math.Sin(a1), .22)
			m.Tube(p, lerp3(p, q, .5).Add(v3(0, 0, -.04)), .002, 3, hexc(0x2a2018))
			m.Tube(lerp3(p, q, .5).Add(v3(0, 0, -.04)), q, .002, 3, hexc(0x2a2018))
			m.GlowDot(P.glow, lerp3(p, q, .5).Add(v3(0, 0, -.055)), .012)
		}
	}
}

func pwcBigTotem(m *Mesh, P fwaBP, x, y, z, h, r float64) {
	old := m.SetMat(MatRock)
	for k := 0; k < 9; k++ {
		a := float64(k) / 9 * 2 * math.Pi
		m.BevelBox(WorldFrame().At(x+math.Cos(a)*r*1.5, y+math.Sin(a)*r*1.5, z+.02).Yaw(a), r*.45, r*.35, r*.3, r*.1, P.stoneD.Scale(.85+.3*dtHash(k, 4)), P.stone)
	}
	cols := []RGB{P.wood, P.red, P.wood.Scale(1.2), hexc(0x3a6a8a), P.wood.Scale(.9)}
	const n = 5
	seg := h * .82 / n
	for i := 0; i < n; i++ {
		z0 := z + seg*float64(i)
		rr := r * (1.08 - .05*float64(i))
		m.SetMat(MatBark)
		m.Lathe(x, y, z0, seg, [][2]float64{{0, rr * .86}, {.12, rr}, {.82, rr * .97}, {1, rr * .84}}, 10, cols[i%5], true)
		m.SetMat(MatFlat)
		m.Lathe(x, y, z0+seg*.06, seg*.06, [][2]float64{{0, rr * .99}, {1, rr * .99}}, 10, ternRGB(i%2 == 0, hexc(0xe8d8b0), P.red), false)
		f := WorldFrame().At(x+rr*.92, y, z0+seg*.62)
		m.SetMat(MatBark)
		m.BevelBox(f.At(.01, 0, 0), rr*.18, rr*.62, rr*.1, rr*.04, cols[(i+1)%5], cols[(i+1)%5])
		m.SetMat(MatFlat)
		for _, s := range []float64{-1, 1} {
			m.GlowDot(P.glow, v3(x+rr*1.02, y+s*rr*.32, z0+seg*.5), rr*.13)
		}
		if i%2 == 0 {
			m.SetMat(MatBark)
			xpcSpike(m, v3(x+rr*.95, y, z0+seg*.42), v3(x+rr*1.6, y, z0+seg*.22), rr*.35, hexc(0xd8b040))
		} else {
			m.Groove(v3(x+rr*1.0, y-rr*.35, z0+seg*.25), v3(x+rr*1.0, y+rr*.35, z0+seg*.25), v3(1, 0, 0), rr*.08, hexc(0x1a1210))
		}
	}
	wz := z + h*.78
	for _, s := range []float64{-1, 1} {
		for k := 0; k < 7; k++ {
			b := v3(x, y+s*r*.9, wz-.012*float64(k))
			d := v3(-.1, s, .55-.13*float64(k)).Norm()
			pwcFeather(m, b, b.Add(d.Mul(r*(3.2-.2*float64(k)))), v3(1, 0, 0), r*.32, ternRGB(k%2 == 0, P.red, hexc(0xe8d8b0)))
		}
	}
	m.SetMat(MatBark)
	hz := z + h*.82
	m.Lathe(x, y, hz, r*1.6, [][2]float64{{0, r * .8}, {.6, r * .7}, {1, r * .3}}, 8, P.red, true)
	xpcSpike(m, v3(x+r*.6, y, hz+r*.9), v3(x+r*1.9, y, hz+r*.5), r*.45, hexc(0xd8b040))
	m.SetMat(MatFlat)
	for _, s := range []float64{-1, 1} {
		m.GlowDot(P.glow, v3(x+r*.72, y+s*r*.3, hz+r*1.05), r*.14)
	}
	xpcSpike(m, v3(x, y, hz+r*1.5), v3(x-r*.3, y, hz+r*2.6), r*.4, P.bone)
	m.SetMat(old)
}

func pwcTotemDeco(m *Mesh, P fwaBP) {
	m.SetMat(MatLog)
	for _, y := range []float64{-.1, .1} {
		fwaBeam(m, v3(.3, y-.08, 0), v3(.3, y-.08, .18), .007, P.timber)
		fwaBeam(m, v3(.3, y+.08, 0), v3(.3, y+.08, .18), .007, P.timber)
		fwaBeam(m, v3(.3, y-.09, .17), v3(.3, y+.09, .17), .006, P.timber)
		m.SetMat(MatCloth)
		m.Face(P.hide.Scale(.95), v3(.302, y-.07, .16), v3(.302, y+.07, .16), v3(.304, y+.06, .05), v3(.304, y-.065, .04))
		m.SetMat(MatLog)
	}
	fwaBeam(m, v3(.12, .42, 0), v3(.12, .42, .2), .01, P.timber)
	fwaOSkull(m, P, v3(.15, .42, .22), Frame{v3(0, 0, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, .03)
	for _, s := range []float64{-1, 1} {
		fwaSpike(m, v3(.15, .42+s*.02, .25), v3(.18, .42+s*.09, .3), v3(0, 0, .02), .01, P.bone)
	}
	dwcaODrum(m, P, .14, -.42, .03)
}

func pwcNeStone(b *fwbB, x, y, h, yaw float64) {
	m := b.m
	old := m.SetMat(MatCut)
	b.tier(x, y, yaw, [][4]float64{{.02, .07, .05, .01}, {.04, .065, .045, .01}, {h * .85, .05, .035, .01}, {h, .025, .02, .008}}, b.stone)
	f := fwbWF(x, y, 0, yaw).At(0, .02, 0)
	b.slit(f, 0, h*.5, .014, h*.45, b.glow)
	m.SetMat(MatMetal)
	neCrescent(m, v3(x, y, h+.03), v3(math.Cos(yaw), math.Sin(yaw), 0), v3(0, 0, 1), .025, .006, b.trim)
	m.SetMat(old)
}

func pwcNeLampTree(b *fwbB, x, y, h, an float64) {
	m := b.m
	old := m.SetMat(MatBark)
	dx, dy := math.Cos(an), math.Sin(an)
	fwbPath(m, []V3{v3(x, y, .02), v3(x, y, h*.6), v3(x+dx*.03, y+dy*.03, h*.95), v3(x+dx*.08, y+dy*.08, h)}, .014, .007, 1, 6, b.wood)
	for i := 0; i < 3; i++ {
		a := an + float64(i)*2.1
		fwbClaw(m, []V3{v3(x, y, .05), v3(x+math.Cos(a)*.03, y+math.Sin(a)*.03, .03), v3(x+math.Cos(a)*.06, y+math.Sin(a)*.06, .022)}, .008, b.woodD)
	}
	neLantern(b, v3(x+dx*.09, y+dy*.09, h-.04), .025)
	dwcbLeafClump(m, v3(x+dx*.04, y+dy*.04, h+.01), .035, 8, b.leaf)
	m.SetMat(old)
}

func pwcNeArch(b *fwbB, x, y, yaw, w, h float64) {
	m := b.m
	old := m.SetMat(MatBark)
	f := fwbWF(x, y, 0, yaw)
	for _, s := range []float64{-1, 1} {
		fwbPath(m, []V3{f.P(s*w/2, 0, .02), f.P(s*w*.55, 0, h*.5), f.P(s*w*.3, 0, h*.9), f.P(0, 0, h)}, .022, .012, 1, 6, b.wood)
		fwbClaw(m, []V3{f.P(s*w/2, 0, .05), f.P(s*w*.6, .03, .02), f.P(s*w*.7, .05, .02)}, .012, b.woodD)
		dwcbLeafClump(m, f.P(s*w*.32, 0, h*.88), .05, 10, b.leaf.Scale(1.05))
	}
	m.SetMat(MatMetal)
	neCrescent(m, f.P(0, 0, h+.05), f.Y, v3(0, 0, 1), .05, .01, b.trim)
	neLantern(b, f.P(0, .0, h*.78), .025)
	m.SetMat(MatCloth)
	m.Face(b.team, f.P(-w*.15, .01, h*.92), f.P(w*.15, .01, h*.92), f.P(w*.1, .01, h*.6), f.P(0, .01, h*.66), f.P(-w*.1, .01, h*.6))
	m.SetMat(old)
}

func pwcNePave(b *fwbB, r0, r1 float64, n int) {
	m := b.m
	old := m.SetMat(MatCut)
	for i := 0; i < n; i++ {
		an := (float64(i) + .3*b.rnd()) / float64(n) * 2 * math.Pi
		r := r0 + (r1-r0)*b.rnd()
		x, y := math.Cos(an)*r, math.Sin(an)*r
		s := .028 + .016*b.rnd()
		b.poly(x, y, 6, an, [][2]float64{{.02, s}, {.028, s * .9}}, b.stone.Scale(.85+.15*b.rnd()))
	}
	m.SetMat(old)
}

func pwcNeBush(b *fwbB, x, y, s float64) {
	for i := 0; i < 3; i++ {
		an := float64(i)*2.1 + b.rnd()
		dwcbLeafClump(b.m, v3(x+math.Cos(an)*s*.5, y+math.Sin(an)*s*.5, .03+s*.4), s*(.7+.3*b.rnd()), 8, b.leaf.Scale(.85+.25*b.rnd()))
	}
}

func pwcNeGlaive(b *fwbB, p, n V3, r float64) {
	m := b.m
	old := m.SetMat(MatMetal)
	u := n.Cross(v3(0, 0, 1))
	if u.Len() < .2 {
		u = v3(1, 0, 0)
	}
	u = u.Norm()
	w := n.Cross(u).Norm()
	for i := 0; i < 3; i++ {
		a := float64(i) * 2 * math.Pi / 3
		d := u.Mul(math.Cos(a)).Add(w.Mul(math.Sin(a)))
		neCrescent(m, p.Add(d.Mul(r*.55)), n.Cross(d), d, r*.55, r*.08, b.metal)
	}
	m.LatheAxis(p.Sub(n.Mul(r*.06)), n, r*.12, [][2]float64{{0, r * .18}, {1, r * .18}}, 10, b.trim, true)
	m.SetMat(old)
}

func pwcNeAncientYard(b *fwbB) {
	m := b.m
	k, a := b.k, b.age
	if a >= 1 {
		pwcNeStone(b, .36, -.28, .16, -.6)
		pwcNeStone(b, -.28, .36, .16, 2.2)
	}
	{
		x, y := .3, -.34
		switch k {
		case BTownCenter:
			m.SetMat(MatCut)
			b.poly(.3, .3, 14, 0, [][2]float64{{.02, .11}, {.05, .12}, {.055, .1}}, b.stone)
			m.SetMat(MatFlat)
			var w []V3
			for i := 0; i < 14; i++ {
				an := float64(i) / 14 * 2 * math.Pi
				w = append(w, v3(.3+math.Cos(an)*.095, .3+math.Sin(an)*.095, .052))
			}
			m.Glow(hexc(0x7ab8f0), w...)
			m.GlowDot(hexc(0xe8f4ff), v3(.3, .3, .06), .03)
		case BBarracks:
			m.SetMat(MatPlank)
			fwbBeam(m, v3(x-.08, y, .02), v3(x-.08, y, .2), .018, .018, b.woodD)
			fwbBeam(m, v3(x+.08, y, .02), v3(x+.08, y, .2), .018, .018, b.woodD)
			fwbBeam(m, v3(x-.09, y, .18), v3(x+.09, y, .18), .016, .016, b.wood)
			for i := 0; i < 3; i++ {
				fwbRod(m, v3(x-.05+.05*float64(i), y+.02, .02), v3(x-.05+.05*float64(i), y-.01, .26), .006, .005, 5, b.wood)
				fwbCrystalTip(m, v3(x-.05+.05*float64(i), y-.01, .26), v3(0, -.1, 1), .04, b.metal)
			}
			pwcNeGlaive(b, v3(x, y-.03, .12), v3(0, 1, 0), .06)
			m.SetMat(MatPlank)
			fwbRod(m, v3(-.36, -.08, .02), v3(-.36, -.08, .22), .01, .009, 5, b.woodD)
			fwbBeam(m, v3(-.36, -.16, .17), v3(-.36, 0, .17), .012, .012, b.woodD)
			m.SetMat(MatThatch)
			b.poly(-.36, -.08, 7, 0, [][2]float64{{.1, .03}, {.14, .045}, {.2, .035}, {.24, .015}}, hexc(0xb09a60))
		case BStable:
			m.SetMat(MatCut)
			b.tier(x, y, .3, [][4]float64{{.02, .1, .08, .01}, {.05, .08, .06, .01}, {.12, .05, .04, .008}, {.14, .12, .09, .01}, {.16, .12, .09, .01}}, b.stone)
			m.SetMat(MatCloth)
			b.boxA(x, y, .16, .08, .06, .015, .003, .3, hexc(0x4a3a6a), hexc(0xe8e0c8))
			m.SetMat(MatFlat)
			m.GlowDot(b.glow, v3(x, y, .19), .02)
			m.SetMat(MatThatch)
			b.poly(x-.12, y+.04, 7, 0, [][2]float64{{.02, .03}, {.07, .04}, {.08, .035}}, hexc(0xa08a5a))
			m.SetMat(MatCloth)
			for i := 0; i < 3; i++ {
				fwbRod(m, v3(x-.13+.01*float64(i), y+.03, .07), v3(x-.11+.01*float64(i), y+.05, .12), .008, .008, 5, hexc(0xe8dcc0))
			}
		case BMarket:
			m.SetMat(MatPlank)
			for _, q := range [][2]float64{{-.09, -.06}, {.09, -.06}, {-.09, .06}, {.09, .06}} {
				fwbRod(m, v3(x+q[0], y+q[1], .02), v3(x+q[0], y+q[1], .22), .007, .006, 5, b.woodD)
			}
			m.SetMat(MatCloth)
			m.Face(b.team.Mix(hexc(0xc8b8f0), .4), v3(x-.11, y-.08, .22), v3(x+.11, y-.08, .2), v3(x+.11, y+.08, .2), v3(x-.11, y+.08, .22))
			m.SetMat(MatPlank)
			b.box(x, y, .02, .18, .1, .07, .006, b.wood, b.wood.Scale(1.2))
			for i := 0; i < 3; i++ {
				fwbCrystal(m, v3(x-.05+.05*float64(i), y, .09), .015, .05, []RGB{hexc(0xb080ff), b.glow, hexc(0x80e0c0)}[i])
			}
		case BAirbase:
			m.SetMat(MatBark)
			b.poly(x, y, 9, 0, [][2]float64{{.02, .08}, {.1, .07}, {.12, .075}}, b.wood)
			m.SetMat(MatThatch)
			b.poly(x, y, 10, 0, [][2]float64{{.12, .06}, {.15, .11}, {.18, .1}, {.17, .06}}, hexc(0x8a7a4a))
			m.SetMat(MatCeramic)
			for i := 0; i < 3; i++ {
				an := float64(i) * 2.1
				dtBlobAt(m, v3(x+math.Cos(an)*.03, y+math.Sin(an)*.03, .19), .022, .022, .03, 8, hexc(0xe8e0f0))
			}
			m.SetMat(MatFlat)
			for i := 0; i < 4; i++ {
				an := float64(i)*1.6 + .3
				p := v3(x+math.Cos(an)*.13, y+math.Sin(an)*.13, .023)
				m.Face(hexc(0xd8e0f0), p, p.Add(v3(math.Cos(an)*.06, math.Sin(an)*.06, .002)), p.Add(v3(math.Cos(an+.3)*.05, math.Sin(an+.3)*.05, .002)))
			}
		case BTower, BDefVeh:
			m.SetMat(MatRock)
			for i := 0; i < 5; i++ {
				an := float64(i) * 1.3
				b.poly(x+math.Cos(an)*.05, y+math.Sin(an)*.05, 6, an, [][2]float64{{.02, .04}, {.06 + .02*float64(i%2), .045}, {.1 + .02*float64(i%2), .02}}, b.stoneD.Scale(.9+.1*float64(i%3)))
			}
		case BDefInf:
			m.SetMat(MatBark)
			for i := 0; i < 9; i++ {
				an := float64(i) * .7
				p := v3(x+math.Cos(an)*.06, y+math.Sin(an)*.06, .02)
				fwbClaw(m, []V3{p, p.Add(v3(math.Cos(an)*.05, math.Sin(an)*.05, .08)), p.Add(v3(math.Cos(an)*.09, math.Sin(an)*.09, .1))}, .01, b.trim.Mix(b.woodD, .5))
			}
		case BDefAir:
			m.SetMat(MatCut)
			b.poly(x, y, 8, 0, [][2]float64{{.02, .06}, {.08, .04}, {.1, .05}}, b.stone)
			fwbCrystal(m, v3(x, y, .14), .03, .1, b.glow)
		}
	}
	if a >= 2 {
		pwcNeLampTree(b, .4, .1, .26, math.Pi)
		pwcNeLampTree(b, .1, .4, .26, -math.Pi/2)
	}
	if a >= 3 {
		pwcNeArch(b, -.3, -.3, -3*math.Pi/4, .28, .34)
		b.flag(-.42, .12, .02, .3)
	}
}

func pwcNeBld(b *fwbB) {
	if b.fac != 1 {
		return
	}
	m := b.m
	k, a := b.k, b.age
	pwc3NeBody(b)
	if k == BMill || k == BDock || k == BBlacksmith || k == BSiege || k == BSpecA {
		return
	}
	if neAncientKind(k) {
		pwcNePave(b, .3, .44, 16)
		pwcNeAncientYard(b)
		return
	}
	if a >= 2 && (k == BMill || k == BDock || k == BBlacksmith || k == BSiege) {
		pwcNeLampTree(b, -.42, -.05, .26, 0)
		pwcNeBush(b, -.4, -.42, .045)
	}
	switch k {
	case BHouse:
		pwcNePave(b, .32, .44, 18)
		pwcNeBush(b, .38, -.3, .05)
		pwcNeBush(b, -.3, .38, .05)
		if a >= 1 {
			pwcNeLampTree(b, .38, .2, .24, math.Pi)
			pwcNeLampTree(b, .2, .38, .24, -math.Pi/2)
		}
		if a >= 2 {
			pwcNeStone(b, -.36, -.12, .16, 3.4)
			pwcNeStone(b, -.12, -.36, .16, -1.9)
		}
		if a >= 3 {
			pwcNeArch(b, -.3, -.3, -3*math.Pi/4, .26, .3)
		}
	case BLumber:
		pwcNePave(b, .36, .44, 10)
		pwcNeBush(b, -.38, .3, .05)
		if a >= 1 {
			m.SetMat(MatLog)
			for i := 0; i < 4; i++ {
				fwbRod(m, v3(-.4, .02+.05*float64(i%2), .05+.05*float64(i/2)), v3(-.4, .3+.05*float64(i%2), .05+.05*float64(i/2)), .025, .025, 7, b.wood.Scale(1.1))
			}
		}
		if a >= 2 {
			pwcNeArch(b, .36, .36, math.Pi/4, .24, .3)
		}
		if a >= 3 {
			neTree(b, -.36, -.36, .3, b.leaf.Scale(1.1))
			neTree(b, .36, -.42, .26, b.leaf.Scale(.95))
		}
	case BMining:
		pwcNePave(b, .38, .46, 8)
		if a >= 1 {
			m.SetMat(MatPlank)
			for i := 0; i < 5; i++ {
				t := float64(i) / 4
				b.boxA(.3+.12*t, -.02-.14*t, .02, .03, .12, .012, .002, .5, b.woodD, b.wood)
			}
			m.SetMat(MatMetal)
			for _, s := range []float64{-1, 1} {
				fwbBeam(m, v3(.3+s*.04, -.02+s*.03, .036), v3(.42+s*.04, -.16+s*.03, .036), .008, .008, b.metal)
			}
		}
		if a >= 2 {
			pwcNeArch(b, .27, .05, .5, .2, .3)
		}
		if a >= 3 {
			pwcNeLampTree(b, .42, .3, .26, math.Pi)
			m.SetMat(MatPlank)
			b.boxA(.4, -.2, .04, .1, .07, .05, .006, .5, b.wood, b.wood.Scale(1.15))
			for i := 0; i < 3; i++ {
				fwbCrystal(m, v3(.38+.02*float64(i), -.2, .09), .012, .035, hexc(0xe8c860))
			}
		}
	case BMill:
		pwcNePave(b, .36, .45, 10)
		if a >= 1 {
			m.SetMat(MatPlank)
			for _, y := range []float64{.3, .44} {
				fwbRod(m, v3(-.4, y, .02), v3(-.4, y, .2), .008, .007, 5, b.woodD)
			}
			fwbBeam(m, v3(-.4, .29, .18), v3(-.4, .45, .18), .01, .01, b.wood)
			m.SetMat(MatLeaf)
			for i := 0; i < 5; i++ {
				p := v3(-.4, .31+.03*float64(i), .17)
				m.Face(hexc(0x6a8a3a).Scale(.9+.05*float64(i%3)), p, p.Add(v3(.015, .01, -.07)), p.Add(v3(-.015, .01, -.06)))
			}
		}
		{
			m.SetMat(MatPlank)
			b.poly(.3, -.34, 10, 0, [][2]float64{{.02, .09}, {.04, .1}, {.22, .095}, {.24, .1}}, b.wood)
			m.SetMat(MatFlat)
			for i := 0; i < 5; i++ {
				an := float64(i)/5*2*math.Pi + .2
				b.line(v3(.3+math.Cos(an)*.101, -.34+math.Sin(an)*.101, .04), v3(.3+math.Cos(an)*.097, -.34+math.Sin(an)*.097, .22), v3(math.Cos(an), math.Sin(an), 0), .005, b.woodD)
			}
			neCanopy(b, v3(.3, -.34, .28), .12, .1, b.leaf)
		}
		if a >= 3 {
			m.SetMat(MatPlank)
			b.boxA(-.3, -.38, .06, .14, .08, .05, .006, .2, b.wood, b.wood.Scale(1.15))
			for _, s := range []float64{-1, 1} {
				m.Torus(v3(-.3+s*.04, -.38-.05, .06), v3(0, 1, 0), .04, .008, 10, 4, b.woodD)
			}
			m.SetMat(MatFlat)
			for i := 0; i < 5; i++ {
				m.GlowDot([]RGB{hexc(0xb04a5a), hexc(0x7a5aa0), hexc(0xd8b04a)}[i%3], v3(-.34+.02*float64(i), -.38, .12), .014)
			}
			pwcNeLampTree(b, .42, .1, .26, math.Pi)
		}
	case BFarm:
		pwcNePave(b, .44, .47, 14)
		m.SetMat(MatCut)
		b.poly(-.38, .38, 10, 0, [][2]float64{{.02, .06}, {.04, .065}}, b.stone)
		m.SetMat(MatFlat)
		var w []V3
		for i := 0; i < 10; i++ {
			an := float64(i) / 10 * 2 * math.Pi
			w = append(w, v3(-.38+math.Cos(an)*.05, .38+math.Sin(an)*.05, .042))
		}
		m.Glow(hexc(0x7ab8f0), w...)
		pwcNeBush(b, .4, -.38, .04)
		if a >= 3 {
			m.SetMat(MatPlank)
			for _, q := range [][2]float64{{.3, .3}, {.42, .3}, {.3, .42}, {.42, .42}} {
				fwbRod(m, v3(q[0], q[1], .02), v3(q[0], q[1], .2), .008, .007, 5, b.woodD)
			}
			neCanopy(b, v3(.36, .36, .24), .1, .08, b.leaf.Scale(1.1))
		}
	case BDock:
		if a >= 1 {
			m.SetMat(MatPlank)
			hf := Frame{v3(.34, .36, .06), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
			m.LoftF(hf, []float64{-.16, -.1, .06, .16}, [][][2]float64{secOctC(.02, .04, .008), secOctC(.08, .05, .015), secOctC(.08, .05, .015), secOctC(.02, .05, .008)}, b.wood, true)
			m.SetMat(MatMetal)
			neCrescent(m, v3(.5, .36, .1), v3(0, 1, 0), v3(0, 0, 1), .04, .008, b.trim)
			m.SetMat(MatCloth)
			fwbRod(m, v3(.34, .36, .08), v3(.34, .36, .3), .005, .004, 4, b.woodD)
			m.Face(b.team.Mix(hexc(0xd8d8f0), .5), v3(.34, .36, .29), v3(.34, .36, .12), v3(.25, .36, .14))
		}
		{
			m.SetMat(MatPlank)
			for _, q := range [][2]float64{{.36, -.36}, {.46, -.36}, {.36, -.26}, {.46, -.26}} {
				fwbRod(m, v3(q[0], q[1], .05), v3(q[0], q[1], .38), .01, .008, 5, b.woodD)
			}
			b.box(.41, -.31, .36, .14, .14, .02, .004, b.wood, b.wood.Scale(1.2))
			b.roofHip(.41, -.31, .18, .18, .38, .1, 2, 0, b.roof)
			neLantern(b, v3(.41, -.22, .34), .025)
		}
		if a >= 3 {
			pwcNeArch(b, .36, 0, 0, .28, .34)
			b.flag(-.42, .24, .02, .3)
			b.flag(-.42, -.42, .02, .3)
		}
	case BBlacksmith:
		pwcNePave(b, .38, .46, 10)
		if a >= 1 {
			for i, q := range [][2]float64{{-.38, .3}, {-.38, .42}} {
				m.SetMat(MatPlank)
				fwbRod(m, v3(q[0]-.03, q[1], .02), v3(q[0], q[1], .16), .006, .006, 4, b.woodD)
				fwbRod(m, v3(q[0]+.03, q[1], .02), v3(q[0], q[1], .16), .006, .006, 4, b.woodD)
				m.SetMat(MatThatch)
				m.LatheAxis(v3(q[0]+.01, q[1], .15), v3(1, 0, 0), .025, [][2]float64{{0, .05}, {1, .05}}, 12, hexc(0xc0a868), true)
				m.SetMat(MatFlat)
				m.LatheAxis(v3(q[0]+.036, q[1], .15), v3(1, 0, 0), .001, [][2]float64{{0, .03}, {1, .03}}, 12, hexc(0xb83a2a), true)
				m.LatheAxis(v3(q[0]+.038, q[1], .15), v3(1, 0, 0), .001, [][2]float64{{0, .012}, {1, .012}}, 10, hexc(0xf0e8c8), true)
				_ = i
			}
		}
		{
			m.SetMat(MatPlank)
			b.poly(.37, -.37, 8, 0, [][2]float64{{.02, .08}, {.05, .075}, {.42, .06}, {.44, .08}}, b.wood)
			m.SetMat(MatFlat)
			for i := 0; i < 4; i++ {
				an := float64(i)/4*2*math.Pi + math.Pi/8
				b.line(v3(.37+math.Cos(an)*.075, -.37+math.Sin(an)*.075, .06), v3(.37+math.Cos(an)*.062, -.37+math.Sin(an)*.062, .42), v3(math.Cos(an), math.Sin(an), 0), .006, b.woodD)
			}
			b.roofHip(.37, -.37, .2, .2, .44, .14, 2, 0, b.roof)
			m.SetMat(MatRock)
			for _, s := range []float64{-1, 1} {
				fwbClaw(m, []V3{v3(.37, -.37+s*.05, .5), v3(-.3, -.34+s*.14, .56), v3(-.32, -.34+s*.2, .66)}, .012, b.bone)
			}
			neLantern(b, v3(.3, -.29, .38), .022)
		}
		if a >= 3 {
			m.SetMat(MatPlank)
			fwbBeam(m, v3(-.42, .02, .02), v3(-.42, .02, .26), .016, .016, b.woodD)
			fwbBeam(m, v3(-.42, .24, .02), v3(-.42, .24, .26), .016, .016, b.woodD)
			fwbBeam(m, v3(-.42, .01, .24), v3(-.42, .25, .24), .014, .014, b.wood)
			m.SetMat(MatFur)
			m.Face(hexc(0x8a6a48), v3(-.41, .04, .23), v3(-.41, .14, .23), v3(-.41, .13, .1), v3(-.41, .05, .08))
			m.Face(hexc(0x6a5a50), v3(-.41, .15, .23), v3(-.41, .23, .23), v3(-.41, .22, .12), v3(-.41, .16, .1))
			m.SetMat(MatRock)
			for _, s := range []float64{-1, 1} {
				fwbClaw(m, []V3{v3(-.41, .13, .26), v3(-.4, .13+s*.06, .32), v3(-.41, .13+s*.1, .38)}, .008, b.bone)
			}
		}
	case BUniversity:
		pwcNePave(b, .42, .47, 8)
		if a >= 1 {
			m.SetMat(MatGround)
			b.box(-.38, .36, .02, .1, .16, .025, .006, hexc(0x4a3a2a), hexc(0x5a4632))
			m.SetMat(MatLeaf)
			for i := 0; i < 6; i++ {
				p := v3(-.4+.04*float64(i%2), .3+.03*float64(i), .045)
				m.Face(b.leaf.Scale(.9+.06*float64(i%3)), p, p.Add(v3(.02, .01, .05)), p.Add(v3(-.02, .01, .04)))
			}
		}
		if a >= 2 {
			m.SetMat(MatCut)
			b.poly(-.34, -.36, 8, math.Pi/8, [][2]float64{{.02, .1}, {.04, .095}, {.18, .09}, {.2, .1}}, b.stone)
			neCanopy(b, v3(-.34, -.36, .26), .12, .1, b.leaf.Scale(1.05))
			neMoonWin(b, fwbWF(-.34, -.36+.09, 0, math.Pi/2), 0, .11, .025)
		}
		if a >= 3 {
			pwcNeArch(b, .4, -.34, 0, .18, .3)
			m.SetMat(MatFur)
			dtBlobAt(m, v3(.4, -.34, .37), .025, .022, .035, 8, hexc(0x8a7a6a))
			m.SetMat(MatFlat)
			for _, s := range []float64{-1, 1} {
				m.GlowDot(hexc(0xffd040), v3(.42, -.34+s*.01, .38), .006)
			}
		}
	case BSiege:
		pwcNePave(b, .38, .46, 8)
		for i := 0; i < 3; i++ {
			pwcNeGlaive(b, v3(.36, -.38, .03+.012*float64(i)), v3(0, 0, 1), .06)
		}
		if a >= 1 {
			m.SetMat(MatPlank)
			fwbBeam(m, v3(.42, .3, .02), v3(.42, .3, .22), .016, .016, b.woodD)
			fwbBeam(m, v3(.42, .46, .02), v3(.42, .46, .22), .016, .016, b.woodD)
			fwbBeam(m, v3(.42, .29, .2), v3(.42, .47, .2), .014, .014, b.wood)
			pwcNeGlaive(b, v3(.43, .34, .13), v3(1, 0, 0), .045)
			pwcNeGlaive(b, v3(.43, .42, .13), v3(1, 0, 0), .045)
		}
		{
			m.SetMat(MatPlank)
			fwbBeam(m, v3(-.4, -.4, .02), v3(-.38, -.38, .5), .02, .02, b.woodD)
			fwbBeam(m, v3(-.38, -.38, .48), v3(-.2, -.2, .44), .016, .016, b.wood)
			m.SetMat(MatCloth)
			fwbRod(m, v3(-.21, -.21, .44), v3(-.21, -.21, .3), .003, .003, 4, hexc(0xd8c8a0))
			pwcNeGlaive(b, v3(-.21, -.21, .27), v3(1, -1, 0).Norm(), .05)
		}
		if a >= 3 {
			m.SetMat(MatPlank)
			b.boxA(-.32, .34, .06, .18, .1, .04, .006, .3, b.wood, b.wood.Scale(1.2))
			for _, s := range []float64{-1, 1} {
				m.Torus(v3(-.32+s*.06, .34-.06, .06), v3(0, 1, 0), .045, .01, 10, 4, b.woodD)
			}
			fwbBeam(m, v3(-.38, .34, .1), v3(-.24, .34, .26), .02, .02, b.woodD)
			pwcNeGlaive(b, v3(-.23, .34, .28), v3(0, 1, 0), .06)
		}
	case BCastle:
		pwcNePave(b, .4, .47, 12)
		pwcNeBush(b, .4, -.4, .045)
		pwcNeBush(b, -.4, .4, .045)
		if a >= 1 {
			pwcNeLampTree(b, .42, .25, .24, math.Pi)
		}
		if a >= 2 {
			pwcNeStone(b, -.4, -.1, .18, 3.3)
			pwcNeStone(b, -.1, -.4, .18, -1.8)
		}
		if a >= 3 {
			pwcNeArch(b, -.34, -.34, -3*math.Pi/4, .24, .34)
		}
	case BNursery:
		m.SetMat(MatCut)
		b.poly(.1, -.3, 12, 0, [][2]float64{{.02, .1}, {.04, .11}}, b.stone)
		m.SetMat(MatFlat)
		var w []V3
		for i := 0; i < 12; i++ {
			an := float64(i) / 12 * 2 * math.Pi
			w = append(w, v3(.1+math.Cos(an)*.09, -.3+math.Sin(an)*.09, .042))
		}
		m.Glow(hexc(0x6aa8d8), w...)
		pwcNePave(b, .2, .36, 10)
		pwcNeBush(b, -.36, .1, .05)
		if a >= 1 {
			m.SetMat(MatPlank)
			for _, q := range [][2]float64{{-.38, -.02}, {-.2, -.02}} {
				fwbRod(m, v3(q[0], q[1], .02), v3(q[0], q[1], .2), .009, .008, 5, b.woodD)
			}
			m.SetMat(MatLeaf)
			m.Face(b.leaf, v3(-.42, -.02, .22), v3(-.16, -.02, .22), v3(-.16, -.2, .1), v3(-.42, -.2, .1))
			m.Face(b.leaf.Scale(.8), v3(-.42, -.2, .1), v3(-.16, -.2, .1), v3(-.16, -.02, .22), v3(-.42, -.02, .22))
		}
		if a >= 2 {
			m.SetMat(MatThatch)
			b.poly(.34, .1, 8, 0, [][2]float64{{.02, .07}, {.08, .065}, {.13, .02}}, hexc(0xa08a5a))
		}
		if a >= 3 {
			pwcNeLampTree(b, .1, .1, .26, 0)
			pwcNeArch(b, .3, -.1, 0, .2, .28)
		}
	case BSpecA:
		if a >= 1 {
			m.SetMat(MatPlank)
			b.poly(.38, -.3, 8, 0, [][2]float64{{.02, .02}, {.08, .015}, {.09, .06}, {.1, .06}}, b.wood)
			for i := 0; i < 3; i++ {
				an := float64(i) * 2.1
				b.poly(.38+math.Cos(an)*.08, -.3+math.Sin(an)*.08, 6, 0, [][2]float64{{.02, .02}, {.06, .022}}, b.woodD)
			}
		}
		if a >= 2 {
			m.SetMat(MatPlank)
			fwbBeam(m, v3(.44, .38, .02), v3(.44, .38, .34), .014, .014, b.woodD)
			fwbBeam(m, v3(.44, .38, .32), v3(.44, .26, .32), .012, .012, b.woodD)
			b.box(.44, .27, .2, .012, .1, .08, .003, b.wood, b.wood)
			m.SetMat(MatFlat)
			m.Face(hexc(0xd8b04a), v3(.447, .25, .22), v3(.447, .3, .22), v3(.447, .3, .26), v3(.447, .25, .26))
			neLantern(b, v3(.44, .33, .28), .02)
		}
		{
			m.SetMat(MatPlank)
			b.poly(-.37, .37, 8, 0, [][2]float64{{.02, .08}, {.04, .08}, {.16, .072}}, b.wood)
			b.roofHip(-.37, .37, .19, .19, .16, .1, 2, 0, b.roof)
			neMoonWin(b, fwbWF(-.37+.072, .37, 0, 0), 0, .09, .02)
		}
		if a >= 3 {
			pwcNeLampTree(b, .42, .1, .26, math.Pi)
		}
	case BSpecB:
		pwcNePave(b, .36, .46, 14)
		pwcNeBush(b, .4, -.34, .045)
		m.SetMat(MatRock)
		for i := 0; i < 3; i++ {
			fwbClaw(m, []V3{v3(-.38+.03*float64(i), .3, .025), v3(-.34+.03*float64(i), .34, .04), v3(-.3+.03*float64(i), .36, .025)}, .008, b.bone)
		}
		if a >= 1 {
			m.SetMat(MatPlank)
			fwbBeam(m, v3(.4, .3, .02), v3(.4, .3, .3), .016, .016, b.woodD)
			fwbBeam(m, v3(.4, .1, .02), v3(.4, .1, .3), .016, .016, b.woodD)
			fwbBeam(m, v3(.4, .08, .28), v3(.4, .32, .28), .018, .018, b.wood)
		}
		if a >= 2 {
			m.SetMat(MatCut)
			b.poly(-.36, -.36, 6, 0, [][2]float64{{.02, .05}, {.05, .04}, {.36, .035}, {.38, .05}}, b.stone)
			m.SetMat(MatThatch)
			b.poly(-.36, -.36, 9, 0, [][2]float64{{.38, .05}, {.42, .1}, {.44, .09}, {.42, .05}}, hexc(0x8a7a4a))
			m.SetMat(MatCeramic)
			dtBlobAt(m, v3(-.36, -.36, .45), .025, .025, .032, 8, hexc(0xb9a8d8))
		}
		if a >= 3 {
			b.flag(.42, -.42, .02, .34)
			pwcNeLampTree(b, -.42, .1, .26, 0)
		}
	case BTech:
		pwcNePave(b, .38, .47, 12)
		if a >= 1 {
			for i := 0; i < 7; i++ {
				an := float64(i)/7*2*math.Pi + .2
				x, y := math.Cos(an)*.3, math.Sin(an)*.3
				m.SetMat(MatSkin)
				fwbRod(m, v3(x, y, .02), v3(x, y, .06), .006, .006, 5, hexc(0xe8e0d0))
				b.poly(x, y, 8, 0, [][2]float64{{.055, .006}, {.06, .025}, {.075, .012}}, hexc(0x60c8a0))
				m.SetMat(MatFlat)
				m.GlowDot(hexc(0x8affc8), v3(x, y, .08), .008)
			}
		}
		if a >= 2 {
			m.SetMat(MatBark)
			for _, q := range [][2]float64{{-.4, .3}, {.3, -.4}} {
				fwbPath(m, []V3{v3(q[0], q[1], .02), v3(q[0]*.95, q[1]*.95, .2), v3(q[0]*.7, q[1]*.7, .28)}, .025, .012, 1, 6, b.wood)
				dwcbLeafClump(m, v3(q[0]*.7, q[1]*.7, .3), .05, 10, b.leaf)
			}
		}
		if a >= 3 {
			m.SetMat(MatCut)
			b.tier(-.36, -.36, -3*math.Pi/4, [][4]float64{{.02, .16, .05, .01}, {.05, .14, .04, .01}, {.3, .12, .035, .01}, {.34, .06, .03, .01}}, b.stone)
			m.SetMat(MatFlat)
			f := fwbWF(-.36, -.36, 0, math.Pi/4).At(0, .022, 0)
			m.Glow(hexc(0x4ae890), f.P(-.04, 0, .06), f.P(.04, 0, .06), f.P(.04, 0, .24), f.P(0, 0, .28), f.P(-.04, 0, .24))
		}
	case BShieldGen:
		pwcNePave(b, .3, .46, 16)
		if a >= 1 {
			pwcNeLampTree(b, .4, -.3, .24, math.Pi*.8)
		}
		if a >= 2 {
			for i := 0; i < 4; i++ {
				an := float64(i)*math.Pi/2 + math.Pi/4
				pwcNeStone(b, math.Cos(an)*.3, math.Sin(an)*.3, .14, an)
			}
		}
		if a >= 3 {
			m.SetMat(MatFlat)
			m.Torus(v3(0, 0, .5), v3(0, 0, 1), .2, .008, 20, 3, b.glow)
		}
	case BPowerGen:
		pwcNePave(b, .3, .46, 18)
		pwcNeStone(b, .34, -.3, .14, -.6)
		if a >= 1 {
			pwcNeLampTree(b, -.3, .36, .24, -.5)
		}
		if a >= 2 {
			pwcNeStone(b, -.3, -.34, .14, 3.8)
		}
		if a >= 3 {
			pwcNeBush(b, .38, .3, .05)
			b.flag(-.4, -.1, .02, .3)
		}
	}
}

func pwcNeWallSeg(b *fwbB, F Frame, l, h float64) {
	m := b.m
	pwc3NeWallGrow(b, F, l, h)
	for i := 0; i < 3; i++ {
		x := -l/2 + l*(float64(i)+.5)/3
		dwcbLeafClump(m, F.P(x, .05*float64(i%2*2-1), h*(.55+.15*float64(i%2))), .07, 8, b.leaf.Scale(.9+.08*float64(i)))
	}
	if b.age >= 1 {
		m.SetMat(MatFlat)
		for i := 0; i < 5; i++ {
			x := -l/2 + l*(float64(i)+.5)/5
			m.GlowDot([]RGB{hexc(0xd8a0f0), hexc(0xf0e0ff), hexc(0xa0c8ff)}[i%3], F.P(x, .075, h*(.35+.1*float64(i%3))), .018)
		}
	}
	if b.age >= 2 {
		m.SetMat(MatBark)
		fwbClaw(m, []V3{F.P(0, 0, h), F.P(.04, .08, h*1.05), F.P(.06, .14, h*.95)}, .02, b.woodD)
		neLantern(b, F.P(.06, .15, h*.88), .05)
	}
	if b.age >= 3 {
		m.SetMat(MatCut)
		b.tier(F.P(-l*.3, .14, 0).X, F.P(-l*.3, .14, 0).Y, 0, [][4]float64{{0, .08, .06, .01}, {h * .4, .06, .045, .01}, {h * .48, .03, .02, .006}}, b.stone)
		m.SetMat(MatFlat)
		m.GlowDot(b.glow, F.P(-l*.3, .175, h*.25), .015)
	}
}

func pwcUdMausoleum(b *fwbB, x, y, w, h float64) {
	m := b.m
	m.SetMat(MatCut)
	b.tier(x, y, 0, [][4]float64{{.02, w * 1.3, w * 1.3, .03}, {.05, w * 1.3, w * 1.3, .03}, {.055, w * 1.15, w * 1.15, .02}, {.08, w * 1.15, w * 1.15, .02}}, b.stoneD)
	m.SetMat(MatStone)
	b.tier(x, y, 0, [][4]float64{{.08, w, w, .012}, {h, w * .96, w * .96, .01}}, b.stone)
	b.courses(x, y, w, w, .08, h-.02, .96, b.stoneD.Scale(.75))
	b.cornice(x, y, w*.96, w*.96, h, b.stoneD, 3)
	m.SetMat(MatSlate)
	b.poly(x, y, 4, math.Pi/4, [][2]float64{{h, w * .78}, {h + .02, w * .74}, {h + w*1.3, .004}}, b.roof)
	b.crystalOrb(x, y, h+w*1.3, .02, .06)
	f := fwbWF(x+w/2, y, 0, 0)
	b.door(f, 0, .08, w*.42, h*.62, b.stoneD, b.wood)
	b.skull(f, 0, h*.85, h*.18)
	fy := fwbWF(x, y+w/2, 0, math.Pi/2)
	b.lancet(fy, 0, h*.35, w*.16, h*.42, b.dark, b.glow)
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			p := v3(x+sx*w*.5, y+sy*w*.5, 0)
			fwbClaw(m, []V3{p.Add(v3(0, 0, h*.6)), p.Add(v3(sx*.05, sy*.05, h*.9)), p.Add(v3(sx*.03, sy*.03, h+.1))}, .014, b.bone)
		}
	}
}

func pwcUdGargoyle(b *fwbB, x, y, z, s, yaw float64) {
	m := b.m
	m.SetMat(MatCut)
	b.box(x, y, .02, s*.9, s*.9, z-.02, .006, b.stoneD, b.stone)
	f := WorldFrame().At(x, y, z).Yaw(yaw)
	m.SetMat(MatRock)
	col := b.stone.Scale(.85)
	dtBlob(m, f.At(0, 0, s*.5), s*.45, s*.32, s*.5, 8, col)
	fwbSkull(m, f.P(s*.25, 0, s*1.05), f.X, s*.45, col, b.glow)
	for _, d := range []float64{-1, 1} {
		fwbClaw(m, []V3{f.P(-s*.1, d*s*.25, s*.8), f.P(-s*.3, d*s*.7, s*1.3), f.P(-s*.5, d*s*.6, s*.7)}, s*.1, col.Scale(.9))
		fwbClaw(m, []V3{f.P(s*.3, d*s*.12, s*1.3), f.P(s*.2, d*s*.2, s*1.6)}, s*.06, b.bone)
	}
}

func pw2SmallKind(k BKind) bool {
	switch k {
	case BHouse, BLumber, BMining, BMill, BTower, BDefInf, BDefVeh, BDefAir, BWall, BGate:
		return true
	}
	return false
}

func pw2Box(m *Mesh, P func(d, z, out float64) V3, d0, z0, d1, z1, o0, o1 float64, side, top RGB) {
	a, c := P(d0, z0, o0), P(d1, z1, o1)
	m.Box(math.Min(a.X, c.X), math.Min(a.Y, c.Y), math.Min(a.Z, c.Z), math.Max(a.X, c.X), math.Max(a.Y, c.Y), math.Max(a.Z, c.Z), side, top)
}

func (b *fwoB) pw2Fine(x0, y0, x1, y1, z0, h float64, door int) {
	m := b.m
	st := b.st
	q := b.stone.Scale(1.1)
	ty := ternMat(st == fwoSElf, MatMarble, ternMat(st == fwoSEmp, MatStone, MatCut))
	for f := 0; f < 2; f++ {
		P, L := b.plane(f, x0, y0, x1, y1)
		if L < 0.12 || h < 0.08 {
			continue
		}
		m.SetMat(ty)
		nq := int(math.Max(3, math.Round(h/0.06)))
		for i := 0; i < nq; i++ {
			za := z0 + h*float64(i)/float64(nq)
			zb := za + h/float64(nq)*0.86
			w := ternF(i%2 == 0, 0.065, 0.04)
			pw2Box(m, P, L-w, za, L+0.006, zb, 0, 0.012, q.Scale(0.96+0.04*float64(i%2)), q)
			pw2Box(m, P, -0.006, za, w, zb, 0, 0.012, q.Scale(0.94+0.04*float64(i%2)), q)
		}
		nb := int(math.Max(2, math.Round(L/0.11)))
		for i := 0; i < nb; i++ {
			d0 := L * float64(i) / float64(nb)
			pw2Box(m, P, d0+0.004, z0, d0+L/float64(nb)-0.004, z0+0.045, 0, 0.016, b.stone.Scale(0.82+0.08*float64(i%2)), b.stone.Scale(0.95))
		}
		nc := int(math.Max(3, math.Round(L/0.075)))
		cc := ternRGB(st == fwoSEmp || st == fwoSCat, b.wood, b.stone.Scale(1.05))
		if st == fwoSCat {
			cc = hexc(0xa8322a)
		}
		m.SetMat(ternMat(st == fwoSEmp || st == fwoSCat, MatPlank, ty))
		for i := 0; i <= nc; i++ {
			d := 0.03 + (L-0.06)*float64(i)/float64(nc)
			pw2Box(m, P, d-0.009, z0+h-0.05, d+0.009, z0+h-0.004, 0, 0.03, cc.Scale(0.85), cc)
			pw2Box(m, P, d-0.007, z0+h-0.07, d+0.007, z0+h-0.05, 0, 0.016, cc.Scale(0.8), cc.Scale(0.95))
		}
		m.SetMat(ty)
		for i := 0; i < 10; i++ {
			d := 0.08 + (L-0.16)*dtHash(i+f*17, 3)
			z := z0 + 0.08 + (h-0.18)*dtHash(i+f*17, 7)
			w := 0.012 + 0.012*dtHash(i, 5)
			col := b.wall.Scale(0.86 + 0.1*dtHash(i, 9))
			if st == fwoSElf {
				col = b.trim.Scale(0.9)
			}
			pw2Box(m, P, d-w, z-w*0.6, d+w, z+w*0.6, 0, 0.006, col, col.Scale(1.05))
		}
		m.SetMat(MatMetal)
		pc := ternRGB(st == fwoSDwf, b.trim.Scale(0.8), hexc(0x5a5a5e))
		dp := L - 0.085
		m.Tube(P(dp, z0+0.02, 0.022), P(dp, z0+h-0.02, 0.022), 0.009, 6, pc)
		m.Tube(P(dp, z0+h-0.02, 0.022), P(dp-0.05, z0+h-0.01, 0.03), 0.009, 6, pc)
		for j := 0; j < 3; j++ {
			z := z0 + 0.1 + (h-0.2)*float64(j)/2
			pw2Box(m, P, dp-0.012, z, dp+0.012, z+0.01, 0, 0.03, pc.Scale(0.8), pc)
		}
		lx := L * 0.3
		if door == f+1 {
			lx = L*0.5 - 0.12
		}
		m.Tube(P(lx, z0+h*0.55, 0), P(lx, z0+h*0.55, 0.05), 0.005, 4, pc)
		m.Lathe(P(lx, 0, 0.06).X, P(lx, 0, 0.06).Y, z0+h*0.5, 0.06, [][2]float64{{0, 0.012}, {0.3, 0.02}, {0.8, 0.02}, {1, 0.006}}, 6, pc.Scale(0.9), true)
		m.SetMat(MatFlat)
		m.GlowDot(b.glowC, P(lx, z0+h*0.52, 0.06), 0.022)
		if f == 0 {
			m.SetMat(MatFur)
			lc := ternRGB(st == fwoSElf, b.trim.Mix(hexc(0x6a9a4a), 0.4), hexc(0x3a6a2a))
			for i := 0; i < 36; i++ {
				d := L - 0.03 - 0.22*dtHash(i, 11)*dtHash(i, 13)
				z := z0 + 0.04 + (h*0.85)*dtHash(i, 17)
				lf := 0.022 + 0.012*dtHash(i, 19)
				a := P(d, z, 0.008)
				m.Face(lc.Scale(0.8+0.3*dtHash(i, 23)), a, P(d+lf, z+lf*0.4, 0.01+0.006*dtHash(i, 29)), P(d+lf*0.3, z+lf, 0.012))
			}
		}
	}
}

func (b *fwoB) pw2FineTower(x, y, z0, r, h float64) {
	m := b.m
	ty := ternMat(b.st == fwoSElf, MatMarble, ternMat(b.st == fwoSEmp, MatStone, MatCut))
	m.SetMat(ty)
	q := b.stone.Scale(1.1)
	if b.st == fwoSElf || b.st == fwoSDwf {
		prof := [][2]float64{{0, r * 1.25}, {0.12, r * 1.08}, {0.8, r}}
		col := b.wall
		if b.st == fwoSElf {
			prof = [][2]float64{{0, r * 1.12}, {0.06, r}, {0.8, r * 0.78}}
		}
		rad := func(u float64) float64 {
			u *= 0.8
			for i := 1; i < len(prof); i++ {
				if u <= prof[i][0] {
					t := (u - prof[i-1][0]) / (prof[i][0] - prof[i-1][0])
					return prof[i-1][1] + (prof[i][1]-prof[i-1][1])*t
				}
			}
			return prof[len(prof)-1][1]
		}
		b.pw2RoundRelief(x, y, z0+h*0.1, h*0.7, func(u float64) float64 {
			return rad(0.125 + u*0.875)
		}, col)
		return
	}
	for f := 0; f < 2; f++ {
		P, L := b.plane(f, x-r, y-r, x+r, y+r)
		if b.st != fwoSCat {
			b.pw2Relief(P, L, z0+0.05, z0+h-0.07, 0.044, 0.085, b.stone)
		}
		for _, fz := range []float64{0.3, 0.62} {
			z := z0 + h*fz
			pw2Box(m, P, -0.01, z, L+0.01, z+0.025, 0, 0.014, b.stone.Scale(0.9), q)
		}
		nq := int(math.Max(3, math.Round(h/0.08)))
		for i := 0; i < nq; i++ {
			za := z0 + h*float64(i)/float64(nq)
			w := ternF(i%2 == 0, 0.06, 0.035)
			pw2Box(m, P, L-w, za, L+0.006, za+h/float64(nq)*0.86, 0, 0.01, q.Scale(0.96), q)
		}
		for _, fz := range []float64{0.5, 0.82} {
			z := z0 + h*fz
			pw2Box(m, P, L/2-0.03, z-0.012, L/2-0.016, z+0.13, 0, 0.016, q, q)
			pw2Box(m, P, L/2+0.016, z-0.012, L/2+0.03, z+0.13, 0, 0.016, q, q)
			pw2Box(m, P, L/2-0.03, z+0.12, L/2+0.03, z+0.14, 0, 0.016, q, q)
		}
		nc := int(math.Max(3, math.Round(L/0.07)))
		for i := 0; i <= nc; i++ {
			d := L * float64(i) / float64(nc)
			pw2Box(m, P, d-0.01, z0+h-0.06, d+0.01, z0+h, 0, 0.035, b.stone.Scale(0.88), q)
		}
	}
}

func (b *fwoB) pw2FineWall(a, dir V3, l, h, th float64) {
	m := b.m
	side := v3(-dir.Y, dir.X, 0)
	ty := ternMat(b.st == fwoSElf, MatMarble, ternMat(b.st == fwoSEmp, MatStone, MatCut))
	m.SetMat(ty)
	q := b.stone.Scale(1.08)
	for _, sg := range []float64{-1, 1} {
		o := side.Mul(sg * th)
		if b.st != fwoSCat {
			P := func(d, z, out float64) V3 {
				return a.Add(dir.Mul(d)).Add(side.Mul(sg * (th + out))).Add(v3(0, 0, z))
			}
			nr := int(math.Max(3, math.Round(h/0.06)))
			for i := 0; i < nr; i++ {
				za := h * float64(i) / float64(nr)
				off := ternF(i%2 == 0, 0, 0.055)
				for d := -off; d < l; d += 0.11 {
					d0, d1 := math.Max(0.004, d+0.004), math.Min(l-0.004, d+0.106)
					if d1-d0 < 0.03 {
						continue
					}
					c := P((d0+d1)/2, za+h/float64(nr)*0.41, 0.004)
					m.OBox(c, dir, (d1-d0)/2, 0.005, h/float64(nr)*0.41, b.stone.Scale(0.9+0.14*dtHash(i, int(d*100))), q)
				}
			}
		}
		n := int(math.Max(1, math.Round(l/0.25)))
		for i := 0; i <= n; i++ {
			p := a.Add(dir.Mul(l * float64(i) / float64(n))).Add(o)
			m.OBox(p.Add(side.Mul(sg*0.02)).Add(v3(0, 0, h*0.45)), dir, 0.035, 0.02, h*0.45, b.stone.Scale(0.95), q)
			m.OBox(p.Add(side.Mul(sg*0.035)).Add(v3(0, 0, 0.06)), dir, 0.05, 0.035, 0.06, b.stone.Scale(0.88), q)
		}
		for i := 0; i < n; i++ {
			p := a.Add(dir.Mul(l * (float64(i) + 0.5) / float64(n))).Add(o.Mul(1.02)).Add(v3(0, 0, h*0.62))
			m.OBox(p, dir, 0.018, 0.006, 0.075, q, q)
			m.SetMat(MatFlat)
			m.OBox(p.Add(side.Mul(sg*0.005)), dir, 0.007, 0.004, 0.06, hexc(0x16181c), hexc(0x16181c))
			m.SetMat(ty)
		}
		m.OBox(a.Add(dir.Mul(l/2)).Add(o).Add(side.Mul(sg*0.008)).Add(v3(0, 0, h*0.85)), dir, l/2, 0.01, 0.014, b.stone.Scale(0.9), q)
	}
}

func (b *fwoB) pw2Relief(P func(d, z, out float64) V3, L, z0, z1, rh, bl float64, col RGB) {
	m := b.m
	nr := int(math.Max(1, math.Round((z1-z0)/rh)))
	for i := 0; i < nr; i++ {
		za := z0 + (z1-z0)*float64(i)/float64(nr)
		zb := za + (z1-z0)/float64(nr)*0.82
		off := ternF(i%2 == 0, 0, bl*0.5)
		for d := -off; d < L-0.004; d += bl {
			d0, d1 := math.Max(0.004, d+0.004), math.Min(L-0.004, d+bl-0.004)
			if d1-d0 < bl*0.25 {
				continue
			}
			o := 0.004 + 0.004*dtHash(i*31+int(d*100), 7)
			pw2Box(m, P, d0, za, d1, zb, 0, o, col.Scale(0.9+0.14*dtHash(i, int(d*100))), col.Scale(1.04))
		}
	}
}

func (b *fwoB) pw2RoundRelief(x, y, z0, h float64, rad func(u float64) float64, col RGB) {
	m := b.m
	nr := int(math.Max(3, math.Round(h/0.036)))
	for i := 0; i < nr; i++ {
		u := (float64(i) + 0.5) / float64(nr)
		r := rad(u)
		nb := int(math.Max(4, math.Round(r*math.Pi/0.055)))
		for j := 0; j < nb; j++ {
			a := -0.35 + (math.Pi/2+0.7)*(float64(j)+0.5*float64(i%2))/float64(nb)
			c := v3(x+math.Cos(a)*(r+0.004), y+math.Sin(a)*(r+0.004), z0+h*u)
			m.OBox(c, v3(-math.Sin(a), math.Cos(a), 0), r*math.Pi/float64(nb)*0.42, 0.006, h/float64(nr)*0.4, col.Scale(0.9+0.12*dtHash(i, j)), col.Scale(1.05))
		}
	}
}

func (b *fwoB) pw2FineLumber() {
	m, s := b.m, b.s
	m.SetMat(MatPlank)
	for i := 0; i < 14; i++ {
		y := -s*0.06 + (s*0.46)*(float64(i)+0.5)/14
		m.Box(-s*0.4, y-s*0.014, 0.05, -s*0.393, y+s*0.014, s*(0.29-0.01*dtHash(i, 3)), b.wood.Scale(0.9+0.14*dtHash(i, 5)), b.wood)
	}
	for i := 0; i < 7; i++ {
		y := -s*0.05 + s*0.44*float64(i)/6
		m.Tube(v3(-s*0.42, y, s*0.31), v3(-s*0.05, y, s*0.21), 0.008, 4, b.wood.Scale(0.8))
	}
	m.SetMat(MatMetal)
	for i := 0; i < 3; i++ {
		y := s*0.02 + s*0.1*float64(i)
		m.Box(-s*0.392, y-0.03, s*0.16, -s*0.388, y+0.03, s*0.18, hexc(0xa8acb0), hexc(0xb8bcc0))
		m.Box(-s*0.392, y-0.004, s*0.12, -s*0.386, y+0.004, s*0.2, b.wood, b.wood)
	}
	m.SetMat(MatLog)
	for j := 0; j < 6; j++ {
		for i := 0; i < 8-j; i++ {
			y := s*0.18 + s*0.045*float64(i) + s*0.022*float64(j)
			m.LatheAxis(v3(s*0.22, y, 0.05+s*0.025+s*0.042*float64(j)), v3(1, 0, 0), s*0.16, [][2]float64{{0, s * 0.022}, {1, s * 0.022}}, 7, hexc(0x8a6a44).Scale(0.9+0.1*dtHash(i, j)), true)
		}
	}
	m.SetMat(MatPlank)
	for j := 0; j < 8; j++ {
		for i := 0; i < 3; i++ {
			y0 := -s*0.42 + s*0.042*float64(i)
			m.Box(s*0.06, y0, 0.05+s*0.02*float64(j), s*0.4, y0+s*0.038, 0.05+s*0.02*float64(j+1)-0.003, hexc(0xc8a878).Scale(0.9+0.06*dtHash(i, j)), hexc(0xd8b888))
		}
	}
	m.Torus(v3(-s*0.38, s*0.42, s*0.14), v3(0.2, 1, 0).Norm(), s*0.09, 0.01, 12, 3, b.wood)
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * 2 * math.Pi
		m.Tube(v3(-s*0.38, s*0.42, s*0.14), v3(-s*0.38+math.Cos(a)*s*0.09*0.2, s*0.42-math.Cos(a)*0.0, s*0.14+math.Sin(a)*s*0.09), 0.005, 3, b.wood)
	}
}

func (b *fwoB) pw2FineMine() {
	m, s := b.m, b.s
	m.SetMat(MatRock)
	rock := hexc(0x6e706c)
	for i := 0; i < 40; i++ {
		a := -0.4 + 2.2*dtHash(i, 3)
		u := 0.1 + 0.6*dtHash(i, 5)
		r := s * (0.3 - 0.2*u)
		c := v3(-s*0.18+math.Cos(a)*r, -s*0.12+math.Sin(a)*r, 0.05+s*0.46*u)
		w := s * (0.025 + 0.025*dtHash(i, 7))
		m.OBox(c, v3(-math.Sin(a), math.Cos(a), 0), w, w*0.7, w*0.6, rock.Scale(0.85+0.2*dtHash(i, 9)), rock.Scale(1.08))
	}
	m.SetMat(MatMetal)
	for _, y := range []float64{-0.06, 0.06} {
		m.Box(s*0.1, s*y-0.006, 0.05, s*0.46, s*y+0.006, 0.05+0.014, hexc(0x5a5a60), hexc(0x7a7a80))
	}
	m.SetMat(MatPlank)
	for i := 0; i < 8; i++ {
		x := s*0.12 + s*0.045*float64(i)
		m.Box(x, -s*0.1, 0.05, x+0.02, s*0.1, 0.05+0.008, b.wood.Scale(0.8), b.wood)
	}
	for _, y := range []float64{-0.15, 0.15} {
		m.Box(s*0.08, s*y-0.015, 0.05, s*0.11, s*y+0.015, 0.05+s*0.3, b.wood, b.wood.Scale(1.1))
	}
	m.Box(s*0.07, -s*0.17, 0.05+s*0.3, s*0.12, s*0.17, 0.05+s*0.33, b.wood.Scale(0.9), b.wood.Scale(1.1))
	m.SetMat(MatMetal)
	m.Lathe(s*0.13, s*0.15, 0.05+s*0.22, 0.05, [][2]float64{{0, 0.012}, {0.3, 0.02}, {0.8, 0.02}, {1, 0.005}}, 6, hexc(0x4a4a50), true)
	m.SetMat(MatFlat)
	m.GlowDot(b.glowC, v3(s*0.13, s*0.15, 0.05+s*0.245), 0.02)
}

func (b *fwoB) pw2FineMill() {
	if b.st != fwoSEmp && b.st != fwoSElf {
		return
	}
	s := b.s
	tx, ty, r := s*0.08, s*0.1, s*0.16
	h := s * (0.42 + 0.05*float64(b.age))
	prof := [][2]float64{{0, r * 1.08}, {0.05, r}, {0.4, r * 0.86}, {0.94, r * 0.66}}
	rad := func(u float64) float64 {
		for i := 1; i < len(prof); i++ {
			if u <= prof[i][0] {
				t := (u - prof[i-1][0]) / (prof[i][0] - prof[i-1][0])
				return prof[i-1][1] + (prof[i][1]-prof[i-1][1])*t
			}
		}
		return prof[len(prof)-1][1]
	}
	b.m.SetMat(ternMat(b.st == fwoSEmp, MatStone, MatMarble))
	b.pw2RoundRelief(tx, ty, 0.05, h*0.92, rad, ternRGB(b.st == fwoSEmp, b.stone, b.wall))
}

func pw2Grows(key string, k BKind) bool {
	for _, x := range pw2GrowList[key] {
		if x == k {
			return true
		}
	}
	return false
}

func (b *fwoB) pw2Grow(k BKind) {
	if b.age < 2 {
		return
	}
	s := b.s
	big := k == BWonder || k == BTownCenter
	ith := ternF(big, 0.75, 1.0)
	w := s * 0.2 * ith
	cx, cy := -s*0.5+w*0.6+s*0.02, s*0.5-w*0.6-s*0.02
	h1 := s * 0.17 * ith
	if b.age >= 3 {
		b.hall2(cx, cy, w, w, h1, s*0.12*ith, 1, 1)
		r := s * 0.06 * ith
		tx, ty := -s*0.5+r+s*0.04, -s*0.5+r+s*0.04
		b.tower(tx, ty, 0.05, r, s*(0.5+0.1*ith), true)
		b.banner(tx+r, ty+r, 0.05, s*0.32*ith)
	} else {
		b.hall(cx, cy, w, w, h1, 1, 1)
	}
}

func pw3Bld(k BKind) bool {
	switch k {
	case BTownCenter, BDock, BBarracks, BArchery, BStable, BBlacksmith, BMarket, BMonastery, BUniversity, BSiege, BCastle, BWonder, BAirbase, BNursery, BSpecA, BSpecB, BTech:
		return true
	}
	return false
}

const pw3Target = 2080

type pw3Side struct {
	P    func(d, z, out float64) V3
	L    float64
	N    V3
	vis  float64
	main bool
}

func (s pw3Shell) sides() []pw3Side {
	var out []pw3Side
	view := v3(0.7071, 0.7071, 0)
	if s.R > 0 {
		const n = 12
		hl := s.R * math.Sin(math.Pi/n)
		hn := s.R * math.Cos(math.Pi/n)
		for i := 0; i < n; i++ {
			a := float64(i) / n * 2 * math.Pi
			nn := v3(math.Cos(a), math.Sin(a), 0)
			v := nn.Dot(view)
			if v < 0.2 {
				continue
			}
			o, ta, py, H := s.F.O, v3(-nn.Y, nn.X, 0), s.Pyr, s.H
			P := func(d, z, out float64) V3 {
				k := 1.0
				if py > 0 && py < 1 {
					k = 1 - (1-py)*math.Min(1, math.Max(0, z/H))
				}
				return o.Add(nn.Mul(hn*k + out)).Add(ta.Mul((d - hl) * k)).Add(v3(0, 0, z))
			}
			out = append(out, pw3Side{P: P, L: 2 * hl, N: nn, vis: v, main: i == 1})
		}
		return out
	}
	for i, n := range []V3{s.F.X, s.F.X.Mul(-1), s.F.Y, s.F.Y.Mul(-1)} {
		hn, hl := s.HX, s.HY
		if i >= 2 {
			hn, hl = s.HY, s.HX
		}
		a := v3(-n.Y, n.X, 0)
		o, sl, H, py := s.F.O, s.Slope, s.H, s.Pyr
		nn := n
		P := func(d, z, out float64) V3 {
			e := sl * (1 - z/H)
			if py > 0 && py < 1 {
				k := 1 - (1-py)*math.Min(1, math.Max(0, z/H))
				return o.Add(nn.Mul(hn*k + out)).Add(a.Mul((d - hl) * k)).Add(v3(0, 0, z))
			}
			return o.Add(nn.Mul(hn + out + e)).Add(a.Mul(d - hl)).Add(v3(0, 0, z))
		}
		v := n.Dot(view)
		if v > 0.15 {
			out = append(out, pw3Side{P: P, L: 2 * hl, N: n, vis: v})
		}
	}
	best := -1
	for i := range out {
		if best < 0 || out[i].vis*out[i].L > out[best].vis*out[best].L {
			best = i
		}
	}
	if best >= 0 {
		out[best].main = true
	}
	return out
}

func pw3WB(m *Mesh, P func(d, z, out float64) V3, d0, z0, d1, z1, o0, o1 float64, side, top RGB) {
	c := func(d, z, o float64) V3 {
		return P(d, z, o)
	}
	m.Face(side, c(d0, z0, o1), c(d1, z0, o1), c(d1, z1, o1), c(d0, z1, o1))
	m.Face(top, c(d0, z1, o0), c(d1, z1, o0), c(d1, z1, o1), c(d0, z1, o1))
	m.Face(side.Scale(0.75), c(d0, z0, o0), c(d1, z0, o0), c(d1, z0, o1), c(d0, z0, o1))
	m.Face(side.Scale(0.88), c(d0, z0, o0), c(d0, z1, o0), c(d0, z1, o1), c(d0, z0, o1))
	m.Face(side.Scale(0.92), c(d1, z0, o0), c(d1, z1, o0), c(d1, z1, o1), c(d1, z0, o1))
}

func pw3Deco(m *Mesh, st0 *pw3Sty, shells []pw3Shell, age int, dens float64, n int) {
	emb := false
	order := make([]int, len(shells))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		return shells[order[a]].HX*shells[order[a]].HY*(shells[order[a]].H+0.1) > shells[order[b]].HX*shells[order[b]].HY*(shells[order[b]].H+0.1)
	})
	if n < len(order) {
		order = order[:n]
	}
	big := -1
	if len(order) > 0 {
		big = order[0]
	}
	for _, i := range order {
		s := shells[i]
		if s.HX < 0.06 || s.HY < 0.06 || s.H < 0.05 {
			continue
		}
		sides := s.sides()
		st := st0
		if s.Sty > 0 {
			c := *st0
			c.fac = st0.id + 1
			c.id = s.Sty - 1
			if dtHas(s.Col) {
				c.wood, c.wall = s.Col, s.Col
			}
			st = &c
		}
		low := s.H < 0.2 || s.Pyr > 0
		for _, sd := range sides {
			if sd.L < 0.12 {
				continue
			}
			st.grain(m, sd, s, dens)
			if low {
				st.ledge(m, sd, s, dens)
				if sd.main && i == big && !emb && s.Pyr > 0 {
					st.emblem(m, sd, s, age)
					emb = true
				}
				continue
			}
			st.brackets(m, sd, s, dens)
			if s.R > 0 && !s.NoWin && s.H > 0.2 && sd.L > 0.14 && sd.main {
				st.window(m, sd, s, sd.L*0.5)
			}
			if s.R == 0 && !s.NoWin && s.H > 0.2 && sd.L > 0.3 {
				ws := []float64{0.2, 0.8}
				if sd.L < 0.62 {
					ws = []float64{0.24}
				}
				for _, u := range ws {
					st.window(m, sd, s, sd.L*u)
				}
			}
			if s.H > 0.16 {
				st.decor(m, sd, s, sd.L*ternF(sd.main, 0.36, 0.5))
			}
			if sd.main && i == big && !emb && s.H > 0.14 {
				st.emblem(m, sd, s, age)
				emb = true
			}
		}
		if s.R == 0 && !low {
			st.posts(m, s, sides)
		}
		if s.Roof > 0 && s.R == 0 {
			st.roofGrain(m, s, dens)
		}
	}
}

func pw3Apply(m *Mesh, st *pw3Sty, shells []pw3Shell, age int, key string, base0 func() (int, []pw3Shell)) {
	if len(shells) == 0 || pw3Off || pw3Skip[key] {
		return
	}
	pw3Mu.Lock()
	pl, ok := pw3Plans[key]
	pw3Mu.Unlock()
	if !ok {
		b0, sh0 := meshFaces(m), shells
		if age != 0 {
			pw3Off = true
			b0, sh0 = base0()
			pw3Off = false
		}
		pl = pw3Plan{}
		if b0 < pw3Target && len(sh0) > 0 {
			pl = pw3Plan{len(sh0), len(sh0), 4.2}
		search:
			for _, d := range []float64{0.08, 0.15, 0.25, 0.4, 0.65, 0.9, 1.2, 1.6, 2.1, 2.6, 3.3, 4.2} {
				for n := 1; n <= len(sh0); n++ {
					t := NewMesh()
					pw3Deco(t, st, sh0, 0, d, n)
					if b0+meshFaces(t) >= pw3Target {
						pl = pw3Plan{n, len(sh0), d}
						break search
					}
				}
			}
		}
		pw3Mu.Lock()
		pw3Plans[key] = pl
		pw3Mu.Unlock()
	}
	if pl.n == 0 {
		return
	}
	t := NewMesh()
	t.ZBuf = true
	pw3Deco(t, st, shells, age, pl.dens, pl.n+max(0, len(shells)-pl.n0))
	m.Append(t)
}

func pw3Attach(shells []pw3Shell, rc V3, z float64, ax int, eo, ez, rz, rl float64) {
	for i := len(shells) - 1; i >= 0; i-- {
		s := &shells[i]
		if math.Abs(s.F.O.Z+s.H-z) > 0.05 || s.Roof != 0 {
			continue
		}
		if math.Abs(s.F.O.X-rc.X) > s.HX+0.05 || math.Abs(s.F.O.Y-rc.Y) > s.HY+0.05 {
			continue
		}
		alongX := math.Abs(s.F.X.X) > 0.7
		if (ax == 0) == alongX {
			s.Roof = 1
		} else {
			s.Roof = 2
		}
		s.EO, s.EZ, s.RZ, s.RL = eo, ez, rz, rl
		s.RC = v3(rc.X, rc.Y, s.F.O.Z)
		return
	}
}

func (b *fwoB) pw3RecBlock(x0, y0, x1, y1, z0, h float64) {
	if !b.rec {
		return
	}
	sl := 0.0
	if b.st == fwoSDwf {
		sl = math.Min(0.07, h*0.14)
	}
	b.shells = append(b.shells, pw3Shell{F: WorldFrame().At((x0+x1)/2, (y0+y1)/2, z0), HX: (x1 - x0) / 2, HY: (y1 - y0) / 2, H: h, Slope: sl})
}

func (b *fwoB) roofOn(x0, y0, x1, y1, z0 float64, ax int, rh float64) float64 {
	h := b.roofOn0(x0, y0, x1, y1, z0, ax, rh)
	if b.rec && (b.st == fwoSEmp || b.st == fwoSDwf) {
		o := ternF(b.st == fwoSEmp, 0.07, 0.05)
		hu, hv := (x1-x0)/2, (y1-y0)/2
		if ax == 1 {
			hu, hv = hv, hu
		}
		pw3Attach(b.shells, v3((x0+x1)/2, (y0+y1)/2, 0), z0, ax, hv+o, -o*0.4, h, hu+o)
	}
	return h
}

func (b *fwoB) pw3Sty() *pw3Sty {
	st := &pw3Sty{wall: b.wall, stone: b.stone, wood: b.wood, trim: b.trim, roof: b.roofC(), glow: b.glowC, pc: b.c.PC, bone: hexc(0xd8ccb0), iron: hexc(0x3a3a40), win: b.win, roofMat: MatTile, wallMat: MatPlaster, lift: 0.032}
	switch b.st {
	case fwoSEmp:
		st.id = pw3Emp
	case fwoSCat:
		st.id = pw3Cat
	case fwoSElf:
		st.id, st.glow = pw3Elf, b.win
	case fwoSDwf:
		st.id, st.roofMat = pw3Dwf, MatMetal
		st.lift = 0.02
	}
	return st
}

func (b *fwoB) pw3Finish(k BKind) {
	if !b.rec {
		return
	}
	if b.st == fwoSElf && k == BMonastery {
		b.pw3ElfRotunda()
	}
	if pw3Off {
		pw3Last = b.shells
		return
	}
	c := b.c
	pw3Apply(b.m, b.pw3Sty(), b.shells, b.age, c.F.Key+"/"+itoa(int(k)), func() (int, []pw3Shell) {
		c0 := *c
		c0.Age = 0
		t := NewMesh()
		fwoBuilding(t, k, &c0)
		return meshFaces(t), pw3Last
	})
}

func (k *fwdBK) pw3Rec(x0, y0, x1, y1, z0, z1 float64) {
	if !k.rec {
		return
	}
	k.shells = append(k.shells, pw3Shell{F: WorldFrame().At((x0+x1)/2, (y0+y1)/2, z0), HX: (x1 - x0) / 2, HY: (y1 - y0) / 2, H: z1 - z0})
}

func (k *fwdBK) pw3Box(x0, y0, x1, y1, z0, z1 float64, low bool) *pw3Shell {
	if !k.rec {
		return nil
	}
	k.pw3Rec(x0, y0, x1, y1, z0, z1)
	s := &k.shells[len(k.shells)-1]
	if low {
		s.Pyr = 1
	}
	return s
}

func (k *fwdBK) pw3RoofX(x0, y0, x1, y1, z, h, o float64, ax int) {
	if !k.rec || k.noRec {
		return
	}
	hu, hv := (x1-x0)/2, (y1-y0)/2
	if ax == 1 {
		hu, hv = hv, hu
	}
	pw3Attach(k.shells, v3((x0+x1)/2, (y0+y1)/2, 0), z, ax, hv+o, -o*0.4, h, hu+o)
}

func (k *fwdBK) pw3Sty() *pw3Sty {
	st := &pw3Sty{wall: k.stone, stone: k.stone, wood: fwdWood, trim: k.trim, roof: k.roof, glow: k.glow, pc: k.c.PC, bone: fwdBone, iron: fwdIron, roofMat: k.roofMat, wallMat: k.stoneMat, lift: 0.024}
	switch k.c.F.Key {
	case "fhb_cults":
		st.id, st.iron, st.trim = pw3Ch, fwdCHIron, fwdBrass
		if st.roofMat == MatThatch {
			st.id = pw3Bm
		}
	case "fhb_horned":
		st.id, st.wood = pw3Bm, fwdBMBranch
	default:
		st.id = pw3Ud
		if k.stoneMat == MatCut && k.trim == fwdGold {
			st.id, st.trim = pw3Lz, fwdGold
		}
	}
	return st
}

func (k *fwdBK) pw3Finish(kind BKind) {
	if !k.rec {
		return
	}
	if pw3Off {
		pw3Last = k.shells
		return
	}
	c := k.c
	fn := fwdBldFn(c.F.Key)
	pw3Apply(k.m, k.pw3Sty(), k.shells, int(k.age), c.F.Key+"/"+itoa(int(kind)), func() (int, []pw3Shell) {
		c0 := *c
		c0.Age = 0
		t := NewMesh()
		fn(t, kind, &c0)
		return meshFaces(t), pw3Last
	})
}

func (b *fwwB) pw3Hall(x, y, hx, hy, exu, a float64) {
	if !b.rec {
		return
	}
	f := WorldFrame().At(x, y, 0).Yaw(a)
	add := func(o V3, sx, sy, z0, h float64) *pw3Shell {
		g := Frame{v3(o.X, o.Y, z0), f.X, f.Y, f.Z}
		b.shells = append(b.shells, pw3Shell{F: g, HX: sx, HY: sy, H: h})
		return &b.shells[len(b.shells)-1]
	}
	roof := func(s *pw3Shell, rhy, rhx, rh float64) {
		s.Roof, s.EO, s.EZ, s.RZ, s.RL, s.RC = 1, rhy+0.07, -0.05, rh, rhx+0.07, s.F.O
	}
	round := func(o V3, r, z0, h float64) {
		b.shells = append(b.shells, pw3Shell{F: Frame{v3(o.X, o.Y, z0), f.X, f.Y, f.Z}, HX: r, HY: r, H: h, R: r})
	}
	switch b.v {
	case 0:
		switch b.fac {
		case fwwFSk:
			roof(add(f.O, hx, hy, 0.04, exu), hy*1.1, hx*1.05, hy*1.1)
		case fwwFLz:
			add(f.O, hx, hy, 0.12, exu)
		case fwwFOg:
			round(f.O, math.Min(hx, hy)*1.1, 0.04, exu)
		default:
			lr := math.Max(0.03, math.Min(0.05, exu/12))
			roof(add(f.O, hx+lr*0.5, hy+lr, 0.05, exu), hy, hx, hy*0.95)
		}
	case 1:
		switch b.fac {
		case fwwFGs:
			add(f.O, hx, hy, 0.05, exu*0.6)
		case fwwFSk:
			add(f.O, math.Min(hx, hy)*0.85, math.Min(hx, hy)*0.85*0.9, 0.04, exu*0.6).NoWin = true
		case fwwFLz:
			s := add(f.O, hx*0.92, hy*0.9, 0.16, exu*0.6)
			roof(s, hy*1.05, hx, hy*1.5)
		case fwwFOg:
			add(f.O, hx, hy*1.07, 0.04, hy*1.5*0.5).Pyr = 0.86
		}
	case 2:
		switch b.fac {
		case fwwFGs:
			s := add(f.O, hx*0.9, hy*0.85, exu*0.45+0.06, exu*0.75)
			roof(s, hy*0.9, hx*0.92, hy*1.3)
		case fwwFSk:
			c := f.P(-hx*0.1, 0, 0)
			b.shells = append(b.shells, pw3Shell{F: Frame{v3(c.X, c.Y, 0.03), f.X, f.Y, f.Z}, HX: hx * 1.1, HY: hx * 1.1, H: exu * 0.6, R: hx * 1.1, Pyr: 0.73, Sty: pw3Ud + 1, Col: b.stoneD.Scale(1.1)})
			add(f.P(hx*0.75, 0, 0), 0.04, hy*0.6, 0.04, exu*0.66).NoWin = true
		case fwwFLz:
			r := math.Max(hx, hy) * 1.05
			wt := r * (1 - 0.45*2/3)
			add(f.O, wt*0.6, wt*0.6, exu*1.1, exu*0.4)
		case fwwFOg:
			add(f.O, hx, hy, 0.04, exu*0.8)
		}
	case 3:
		switch b.fac {
		case fwwFGs:
			round(f.O, math.Min(hx, hy)*1.1, 0.04, exu*0.85)
		case fwwFSk:
			add(f.O, hx, hy, 0.04, exu)
		case fwwFOg:
			round(f.P(-hx*0.3, 0, 0), math.Min(hx, hy), 0.04, exu)
		case fwwFLz:
			add(f.O, hx*1.15, hy*1.15, 0.04, 0.16).Pyr = 1
			add(f.O, hx*1.12, hy*1.12, 0.2+exu, 0.12).Pyr = 1
		}
	}
}

func (b *fwwB) pw3Sty() *pw3Sty {
	st := &pw3Sty{wall: b.wood, stone: b.stone, wood: b.wood, trim: b.gold, roof: b.roof, glow: b.glow, pc: b.pc, bone: b.bone, iron: b.iron, roofMat: MatThatch, wallMat: MatPlank, lift: 0.046}
	switch b.fac {
	case fwwFSk:
		st.id, st.roofMat, st.glow = pw3Sk, MatTile, fwwWarp
	case fwwFLz:
		st.id, st.wall, st.roofMat = pw3Lz, b.stone, MatThatch
	case fwwFOg:
		st.id, st.wood = pw3Og, b.hide
	default:
		st.id, st.glow = pw3Gs, hexc(0xffb050)
	}
	return st
}

func (b *fwwB) pw3Finish(k BKind) {
	if !b.rec {
		return
	}
	if pw3Off {
		pw3Last = b.shells
		return
	}
	c := b.c
	pw3Apply(b.m, b.pw3Sty(), b.shells, b.age, c.F.Key+"/"+itoa(int(k)), func() (int, []pw3Shell) {
		c0 := *c
		c0.Age = 0
		t := NewMesh()
		fwwBld(t, k, &c0)
		return meshFaces(t), pw3Last
	})
}

func (b *fwwB) pw3RecLean(f Frame, ww, fh float64) {
	if !b.rec {
		return
	}
	b.shells = append(b.shells, pw3Shell{F: f, HX: ww, HY: ww * 0.9, H: fh, NoWin: true})
}

func (b *fwwB) pw3RecRound(x, y, z0, r, h, top float64) {
	if !b.rec {
		return
	}
	b.shells = append(b.shells, pw3Shell{F: WorldFrame().At(x, y, z0), HX: r, HY: r, H: h, R: r, Pyr: top})
}

func pw3RockLedges(m *Mesh, x, y, z0, h, w float64, lean V3, col RGB, seed int) {
	m.SetMat(MatRock)
	base := v3(x, y, z0)
	at := func(u float64) V3 {
		return base.Add(v3(lean.X*h*u, lean.Y*h*u, h*u))
	}
	n := 14
	for i := 0; i < n; i++ {
		u := 0.06 + 0.86*float64(i)/float64(n)
		a := -0.4 + 2.4*dtHash(i, seed)
		r := w * (0.95 - 0.45*u)
		c := at(u).Add(v3(math.Cos(a)*r, math.Sin(a)*r, 0))
		t := v3(-math.Sin(a), math.Cos(a), 0)
		m.BevelBox(Frame{c, t, v3(math.Cos(a), math.Sin(a), 0), v3(0, 0, 1)}, w*0.22*(1-0.4*u), w*0.08, 0.025, 0.008, col.Scale(0.9+0.15*dtHash(i, seed+3)), col.Scale(1.12))
	}
	m.SetMat(MatFlat)
	for j := 0; j < 4; j++ {
		a := 0.1 + 0.45*float64(j)
		u0 := 0.15 + 0.15*float64(j%2)
		var pts []V3
		for q := 0; q < 4; q++ {
			u := u0 + 0.12*float64(q)
			r := w * (0.98 - 0.45*u)
			pts = append(pts, at(u).Add(v3(math.Cos(a+0.05*float64(q%2))*r, math.Sin(a+0.05*float64(q%2))*r, 0)))
		}
		for q := 0; q+1 < len(pts); q++ {
			m.Face(hexc(0x141216), pts[q], pts[q+1], pts[q+1].Add(v3(0, 0, 0.015)), pts[q].Add(v3(0, 0, 0.015)))
		}
	}
	m.SetMat(MatRock)
	for i := 0; i < 6; i++ {
		a := -0.5 + 2.6*float64(i)/6
		c := base.Add(v3(math.Cos(a)*w*1.15, math.Sin(a)*w*1.15, 0.05))
		m.BevelBox(WorldFrame().At(c.X, c.Y, c.Z).Yaw(a*1.7), w*0.14, w*0.11, 0.05, 0.02, col.Scale(0.85+0.1*float64(i%2)), col)
	}
}

func (b *fwoB) pw3ElfRotunda() {
	m, s := b.m, b.s
	cx, cy := -s*0.06, 0.0
	R := s * 0.29
	h := s * 0.32
	for i := 0; i < 10; i++ {
		a := float64(i) / 10 * 2 * math.Pi
		if math.Cos(a-math.Pi/4) < -0.2 {
			continue
		}
		p := v3(cx+math.Cos(a)*R, cy+math.Sin(a)*R, 0)
		n := v3(math.Cos(a), math.Sin(a), 0)
		t := v3(-n.Y, n.X, 0)
		m.SetMat(MatMarble)
		for _, o := range []float64{-0.9, -0.55, -0.2, 0.2, 0.55, 0.9} {
			q := p.Add(t.Mul(o * s * 0.012)).Add(n.Mul(s * 0.02))
			m.Box(q.X-0.003, q.Y-0.003, 0.11+h*0.06, q.X+0.003, q.Y+0.003, 0.11+h*0.94, b.wall.Scale(1.05), b.wall.Scale(1.05))
		}
		m.SetMat(MatMetal)
		m.Lathe(p.X, p.Y, 0.11+h*0.9, h*0.1, [][2]float64{{0, s * 0.024}, {0.5, s * 0.03}, {1, s * 0.036}}, 8, b.trim, true)
		m.Lathe(p.X, p.Y, 0.11, h*0.05, [][2]float64{{0, s * 0.036}, {1, s * 0.028}}, 8, b.trim.Scale(0.85), true)
	}
	if b.rec {
		b.shells = append(b.shells, pw3Shell{F: WorldFrame().At(cx, cy, 0.05), HX: s * 0.36, HY: s * 0.36, H: 0.06, R: s * 0.36, Pyr: 0.96})
	}
	z := 0.11 + h + 0.025
	for i := 0; i < 48; i++ {
		a := -0.6 + (math.Pi/2+1.2)*float64(i)/47
		n := v3(math.Cos(a), math.Sin(a), 0)
		c := v3(cx, cy, z).Add(n.Mul(s*0.352 + 0.004))
		t := v3(-n.Y, n.X, 0)
		sg := ternF(i%2 == 0, 1, -1)
		m.Face(b.trim, c.Add(t.Mul(-0.02)), c.Add(t.Mul(0.02)), c.Add(v3(0, 0, sg*0.02)))
	}
	z0 := 0.16 + h
	prof := [][2]float64{{0, s * 0.33}, {0.3, s * 0.27}, {0.65, s * 0.15}, {1, 0.01}}
	rad := func(u float64) float64 {
		for i := 1; i < len(prof); i++ {
			if u <= prof[i][0] {
				t := (u - prof[i-1][0]) / (prof[i][0] - prof[i-1][0])
				return prof[i-1][1] + (prof[i][1]-prof[i-1][1])*t
			}
		}
		return 0.01
	}
	H := s * 0.38
	m.SetMat(MatMetal)
	for i := 0; i < 7; i++ {
		a := -0.5 + (math.Pi/2+1.0)*float64(i)/6
		var path []V3
		for q := 0; q <= 6; q++ {
			u := float64(q) / 6
			r := rad(u) + 0.008
			path = append(path, v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, z0+H*u))
		}
		m.TubePath(path, 0.008, 0.004, 4, b.trim)
	}
	m.SetMat(MatSlate)
	rc := b.roofC()
	for row := 0; row < 10; row++ {
		u := 0.03 + 0.092*float64(row)
		r := rad(u) + 0.006
		nt := int(math.Max(5, r*26))
		for j := 0; j < nt; j++ {
			a := -0.55 + (math.Pi/2+1.1)*(float64(j)+0.5*float64(row%2))/float64(nt)
			n := v3(math.Cos(a), math.Sin(a), 0)
			t := v3(-n.Y, n.X, 0)
			c := v3(cx, cy, z0+H*u).Add(n.Mul(r))
			w := r * (math.Pi/2 + 1.1) / float64(nt) * 0.5
			m.Face(rc.Scale(0.85+0.2*dtHash(row, j)), c.Add(t.Mul(-w)), c.Add(t.Mul(w)), c.Add(v3(0, 0, H*0.08)).Add(n.Mul(-0.015)).Add(t.Mul(w*0.8)), c.Add(v3(0, 0, -0.012)), c.Add(v3(0, 0, H*0.08)).Add(n.Mul(-0.015)).Add(t.Mul(-w*0.8)))
			m.Face(rc.Scale(0.6), c.Add(t.Mul(-w)), c.Add(t.Mul(w)), c.Add(t.Mul(w)).Add(n.Mul(-0.012)), c.Add(t.Mul(-w)).Add(n.Mul(-0.012)))
		}
	}
}

func (k *fwdBK) pw3BoneForge(g, hk float64) {
	m := k.m
	ob := hexc(0xddd6c0)
	m.SetMat(MatPaint)
	for i := -2; i <= 2; i++ {
		x := float64(i) * g * 0.3
		for _, d := range []float64{-1, 1} {
			pts := Spline([]V3{v3(x, d*g*0.7, 0.14), v3(x, d*g*0.72, 0.7*hk), v3(x, d*g*0.45, 1.2*hk), v3(x, d*g*0.06, 1.42*hk)}, 4)
			for q := 1; q < len(pts)-1; q += 2 {
				p := pts[q]
				m.Stud(p.Add(v3(0.06, 0, 0)), v3(1, 0, 0), 0.04, 0.025, ob.Scale(0.9))
				m.Stud(p.Add(v3(0, d*0.05, 0.02)), v3(0, d, 0.3), 0.03, 0.02, ob.Scale(0.85))
			}
		}
	}
	for i := 0; i < 11; i++ {
		x := -g*0.7 + g*1.4*float64(i)/10
		m.Stud(v3(x, 0, 1.44*hk+0.05), v3(0, 0, 1), 0.035, 0.05, ob.Scale(0.95))
		for _, d := range []float64{-1, 1} {
			dtTaper(m, v3(x, d*0.04, 1.44*hk), v3(x, d*0.11, 1.44*hk-0.03), V3{}, 0.016, 0.006, 5, ob.Scale(0.9))
		}
	}
}

func pw3PitRim(m *Mesh, x, y, z, r float64, stone, bone, glow RGB) {
	m.SetMat(MatRock)
	n := 18
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		c := v3(x+math.Cos(a)*r, y+math.Sin(a)*r, z+0.03)
		m.BevelBox(WorldFrame().At(c.X, c.Y, c.Z).Yaw(a), 0.05+0.02*dtHash(i, 3), r*math.Pi/float64(n)*0.9, 0.035+0.015*dtHash(i, 5), 0.015, stone.Scale(0.85+0.2*dtHash(i, 7)), stone)
	}
	m.SetMat(MatSkin)
	for i := 0; i < 8; i++ {
		a := float64(i)*0.8 + 0.3
		c := v3(x+math.Cos(a)*r*1.18, y+math.Sin(a)*r*1.18, z+0.02)
		dtTaper(m, c, c.Add(v3(math.Cos(a+1.4)*0.12, math.Sin(a+1.4)*0.12, 0.01)), V3{}, 0.012, 0.01, 5, bone.Scale(0.9))
	}
	m.SetMat(MatFlat)
	for i := 0; i < 10; i++ {
		a := float64(i) * 2.3
		rr := r * 0.75 * dtHash(i, 11)
		m.GlowDot(glow.Scale(0.8+0.3*dtHash(i, 13)), v3(x+math.Cos(a)*rr, y+math.Sin(a)*rr, z+0.02), 0.02+0.02*dtHash(i, 17))
	}
}

const (
	_ = iota
	_
	_
	_
	_
	_
	_
	pw3Og
	_
	_
	_
)

type pw3Sty struct {
	id                                      int
	wall, stone, wood, trim, roof, glow, pc RGB
	bone, iron, win                         RGB
	roofMat, wallMat                        Mat
	lift                                    float64
	fac                                     int
}

func (st *pw3Sty) eid() int {
	if st.fac > 0 {
		return st.fac - 1
	}
	return st.id
}

func pw3Rel(m *Mesh, P func(d, z, out float64) V3, L, z0, z1, rh, bl, o float64, col RGB, seed int) {
	nr := int(math.Max(1, math.Round((z1-z0)/rh)))
	for i := 0; i < nr; i++ {
		za := z0 + (z1-z0)*float64(i)/float64(nr)
		zb := za + (z1-z0)/float64(nr)*0.84
		off := ternF(i%2 == 0, 0, bl*0.5)
		for d := -off; d < L-0.004; d += bl {
			d0, d1 := math.Max(0.004, d+0.004), math.Min(L-0.004, d+bl-0.004)
			if d1-d0 < bl*0.25 {
				continue
			}
			h := dtHash(i*31+seed, int(d*97)+seed)
			pw3WB(m, P, d0, za, d1, zb, 0, o*(0.6+0.8*h), col.Scale(0.88+0.16*h), col.Scale(1.04))
		}
	}
}

func (st *pw3Sty) grain(m *Mesh, sd pw3Side, s pw3Shell, dens float64) {
	P, L, H := sd.P, sd.L, s.H
	q := math.Sqrt(dens)
	sd0 := int(L*100 + H*37)
	switch st.id {
	case pw3Emp:
		m.SetMat(MatStone)
		hs := math.Min(H*0.36, 0.3)
		pw3Rel(m, P, L, 0.01, hs-0.01, 0.05/q, 0.11/q, 0.008, st.stone, sd0)
		m.SetMat(MatPlank)
		n := int(math.Round(L / 0.09 * q))
		for i := 0; i < n; i++ {
			d := L * (float64(i) + 0.5) / float64(n)
			pw3WB(m, P, d-0.006, H-0.024, d+0.006, H-0.012, 0.012, 0.02, st.wood.Scale(1.25), st.wood.Scale(1.3))
			pw3WB(m, P, d-0.006, hs+0.012, d+0.006, hs+0.024, 0.012, 0.02, st.wood.Scale(1.25), st.wood.Scale(1.3))
		}
	case pw3Cat:
		m.SetMat(MatPaint)
		nb := int(math.Max(1, math.Round(L/0.42)))
		bay := L / float64(nb)
		z0, z1 := 0.08, 0.08+math.Min(0.16, H*0.26)
		ns := int(math.Round(4 * q))
		for i := 0; i < nb; i++ {
			a, b := bay*float64(i)+0.05, bay*float64(i+1)-0.05
			pw3WB(m, P, a, z0, b, z0+0.012, 0.004, 0.012, st.wood, st.wood.Scale(1.1))
			pw3WB(m, P, a, z1-0.012, b, z1, 0.004, 0.012, st.wood, st.wood.Scale(1.1))
			for j := 0; j <= ns; j++ {
				d := a + (b-a)*float64(j)/float64(ns)
				pw3WB(m, P, d-0.005, z0, d+0.005, z1, 0.004, 0.01, st.wood.Scale(0.9), st.wood)
			}
			pw3WB(m, P, a, (z0+z1)/2-0.004, b, (z0+z1)/2+0.004, 0.004, 0.01, st.trim, st.trim)
		}
	case pw3Elf:
		m.SetMat(MatMarble)
		n := int(math.Round(L / 0.07 * q))
		for i := 1; i < n; i++ {
			d := L * float64(i) / float64(n)
			pw3WB(m, P, d-0.004, 0.09, d+0.004, H*0.82, 0, 0.005, st.wall.Scale(0.9), st.wall)
		}
		m.SetMat(MatMetal)
		for _, zc := range []float64{H * 0.86, 0.075} {
			nl := int(math.Round(L / 0.045 * q))
			for i := 0; i < nl; i++ {
				d := L * (float64(i) + 0.5) / float64(nl)
				z := zc + 0.012*math.Sin(float64(i)*1.3)
				sg := ternF(i%2 == 0, 1, -1)
				m.Face(st.trim, P(d-0.016, z, 0.012), P(d+0.016, z, 0.012), P(d+0.004, z+sg*0.018, 0.014))
			}
			pw3WB(m, P, 0.01, zc-0.003, L-0.01, zc+0.003, 0.004, 0.01, st.trim.Scale(0.85), st.trim)
		}
	case pw3Dwf:
		m.SetMat(MatCut)
		pw3Rel(m, P, L, 0.02, H*0.9, 0.08/q, 0.17/q, 0.01, st.wall, sd0)
	case pw3Gs:
		m.SetMat(MatPlank)
		n := int(math.Round(L / 0.065 * q))
		for i := 0; i < n; i++ {
			d0, d1 := L*float64(i)/float64(n)+0.004, L*float64(i+1)/float64(n)-0.004
			h := dtHash(i, sd0)
			pw3WB(m, P, d0, 0.01, d1, H*(0.86+0.12*h), 0.003, 0.008+0.008*h, st.wood.Scale(0.85+0.25*h), st.wood)
		}
		m.SetMat(MatScrap)
		for j := 0; j < 2; j++ {
			d := L * (0.3 + 0.4*float64(j))
			z := H * (0.3 + 0.25*float64(j))
			pw3WB(m, P, d-0.06, z-0.05, d+0.06, z+0.05, 0.016, 0.022, fwwRust.Scale(0.9+0.2*float64(j)), fwwRust)
			for _, c := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
				pw3WB(m, P, d+c[0]*0.05-0.005, z+c[1]*0.04-0.005, d+c[0]*0.05+0.005, z+c[1]*0.04+0.005, 0.022, 0.028, st.iron, st.iron)
			}
		}
	case pw3Sk:
		m.SetMat(MatPlank)
		rh := 0.05 / q
		nr := int(math.Max(2, math.Round(H*0.9/rh)))
		for i := 0; i < nr; i++ {
			z := H*0.05 + H*0.88*float64(i)/float64(nr)
			h := dtHash(i, sd0)
			a := 0.01 + 0.06*h
			pw3WB(m, P, a, z, L-0.01-0.05*(1-h), z+H*0.88/float64(nr)*0.82, 0.003, 0.01+0.008*h, st.wood.Scale(0.8+0.3*h), st.wood)
		}
		m.SetMat(MatMetal)
		for _, u := range []float64{0.18, 0.62} {
			d := L * u
			pw3WB(m, P, d-0.014, 0.02, d+0.014, H*0.94, 0.016, 0.022, st.iron.Mix(fwwRust, 0.5), st.iron)
		}
	case pw3Lz:
		m.SetMat(MatCut)
		pw3Rel(m, P, L, 0.02, H*0.88, 0.09/q, 0.18/q, 0.01, st.stone, sd0)
		m.SetMat(MatFlat)
		n := int(math.Round(L / 0.2 * q))
		for i := 0; i < n; i++ {
			d := L * (float64(i) + 0.5) / float64(n)
			z := H * (0.35 + 0.3*float64(i%2))
			c := st.stone.Scale(0.6)
			m.Face(c, P(d-0.03, z-0.03, 0.017), P(d+0.03, z-0.03, 0.017), P(d+0.03, z+0.03, 0.017), P(d-0.03, z+0.03, 0.017))
			m.Face(st.stone.Scale(1.15), P(d-0.012, z-0.012, 0.018), P(d+0.012, z-0.012, 0.018), P(d+0.012, z+0.012, 0.018), P(d-0.012, z+0.012, 0.018))
		}
	case pw3Og:
		m.SetMat(MatRock)
		pw3Rel(m, P, L, 0.01, H*0.38, 0.06/q, 0.1/q, 0.014, st.stone, sd0)
		m.SetMat(MatCloth)
		n := int(math.Round(L / 0.16 * q))
		for i := 0; i < n; i++ {
			d := L * (float64(i) + 0.5) / float64(n)
			z := H * (0.55 + 0.2*dtHash(i, sd0))
			w := 0.05 + 0.02*dtHash(i, 3)
			c := st.wood.Scale(0.8 + 0.3*dtHash(i, 5))
			pw3WB(m, P, d-w, z-w*0.8, d+w, z+w*0.8, 0.006, 0.01, c, c)
			m.SetMat(MatFlat)
			for j := 0; j < 4; j++ {
				zz := z - w*0.6 + w*0.4*float64(j)
				m.Face(st.bone.Scale(0.8), P(d-w-0.006, zz, 0.011), P(d-w+0.01, zz+0.006, 0.011), P(d-w+0.01, zz+0.012, 0.011), P(d-w-0.006, zz+0.006, 0.011))
			}
			m.SetMat(MatCloth)
		}
	case pw3Ud:
		m.SetMat(MatStone)
		pw3Rel(m, P, L, 0.08, H*0.92, 0.07/q, 0.14/q, 0.008, st.stone, sd0)
		m.SetMat(MatFlat)
		for j := 0; j < 3; j++ {
			d := L * (0.2 + 0.3*float64(j))
			z := H * (0.3 + 0.2*float64(j%2))
			pts := []V3{P(d, z, 0.012), P(d+0.03, z+0.05, 0.012), P(d+0.01, z+0.1, 0.012), P(d+0.04, z+0.15, 0.012)}
			for i := 0; i+1 < len(pts); i++ {
				a, b := pts[i], pts[i+1]
				m.Face(hexc(0x18161c), a, b, b.Add(v3(0, 0, 0.006)), a.Add(v3(0, 0, 0.006)))
			}
		}
	case pw3Ch:
		m.SetMat(MatMetal)
		nx := int(math.Max(1, math.Round(L/0.24*q)))
		nz := int(math.Max(1, math.Round(H/0.22*q)))
		for i := 0; i < nx; i++ {
			for j := 0; j < nz; j++ {
				d0, d1 := L*float64(i)/float64(nx)+0.008, L*float64(i+1)/float64(nx)-0.008
				z0, z1 := 0.04+(H-0.08)*float64(j)/float64(nz)+0.006, 0.04+(H-0.08)*float64(j+1)/float64(nz)-0.006
				h := dtHash(i+7*j, sd0)
				pw3WB(m, P, d0, z0, d1, z1, 0.003, 0.009, st.iron.Scale(0.85+0.25*h), st.iron)
				for _, c := range [][2]float64{{d0 + 0.014, z0 + 0.014}, {d1 - 0.014, z0 + 0.014}, {d1 - 0.014, z1 - 0.014}, {d0 + 0.014, z1 - 0.014}} {
					pw3WB(m, P, c[0]-0.005, c[1]-0.005, c[0]+0.005, c[1]+0.005, 0.009, 0.016, st.trim.Scale(0.8), st.trim)
				}
			}
		}
	case pw3Bm:
		m.SetMat(MatBark)
		rh := 0.055 / q
		nr := int(math.Max(2, math.Round(H*0.92/rh)))
		for i := 0; i < nr; i++ {
			z := 0.02 + H*0.9*float64(i)/float64(nr)
			h := dtHash(i, sd0)
			pw3WB(m, P, -0.02, z, L+0.02, z+H*0.9/float64(nr)*0.9, 0.004, 0.016+0.006*h, st.wood.Scale(0.75+0.3*h), st.wood.Scale(0.9))
		}
		m.SetMat(MatFur)
		for i := 0; i < int(10*q); i++ {
			d := L * dtHash(i, sd0+3)
			z := H * 0.9 * dtHash(i, sd0+5)
			c := hexc(0x4a6a2a).Scale(0.8 + 0.4*dtHash(i, 7))
			m.Face(c, P(d, z, 0.024), P(d+0.03, z+0.01, 0.026), P(d+0.01, z+0.03, 0.028))
		}
	}
}

func (st *pw3Sty) brackets(m *Mesh, sd pw3Side, s pw3Shell, dens float64) {
	P, L, H := sd.P, sd.L, s.H
	n := int(math.Max(3, math.Round(L/0.15*math.Sqrt(dens))))
	for i := 0; i <= n; i++ {
		d := 0.03 + (L-0.06)*float64(i)/float64(n)
		switch st.id {
		case pw3Emp:
			m.SetMat(MatPlank)
			m.Tube(P(d, H-0.1, 0.01), P(d, H-0.01, 0.07), 0.008, 4, st.wood)
			pw3WB(m, P, d-0.01, H-0.016, d+0.01, H, 0, 0.08, st.wood.Scale(0.9), st.wood)
		case pw3Cat:
			m.SetMat(MatPaint)
			pw3WB(m, P, d-0.012, H-0.1, d+0.012, H-0.075, 0, 0.05, st.wood, st.wood.Scale(1.1))
			pw3WB(m, P, d-0.013, H-0.1, d+0.013, H-0.074, 0.05, 0.058, st.trim, st.trim)
		case pw3Elf:
			m.SetMat(MatMarble)
			pw3WB(m, P, d-0.01, H-0.05, d+0.01, H-0.02, 0, 0.022, st.wall.Scale(0.95), st.wall)
			pw3WB(m, P, d-0.006, H-0.07, d+0.006, H-0.05, 0, 0.012, st.wall.Scale(0.9), st.wall)
			m.SetMat(MatMetal)
			pw3WB(m, P, d-0.004, H-0.042, d+0.004, H-0.032, 0.022, 0.026, st.trim, st.trim)
		case pw3Dwf, pw3Lz:
			m.SetMat(MatCut)
			pw3WB(m, P, d-0.022, H-0.05, d+0.022, H-0.01, 0, 0.03, st.stone.Scale(0.95), st.stone)
			pw3WB(m, P, d-0.015, H-0.09, d+0.015, H-0.05, 0, 0.018, st.stone.Scale(0.88), st.stone)
			if st.id == pw3Lz {
				m.SetMat(MatMetal)
				pw3WB(m, P, d-0.023, H-0.016, d+0.023, H-0.008, 0.03, 0.034, st.trim, st.trim)
			}
		case pw3Gs:
			m.SetMat(MatLog)
			m.LatheAxis(P(d, H-0.03, 0), P(1, 0, 1).Sub(P(1, 0, 0)), 0.06+0.02*dtHash(i, 3), [][2]float64{{0, 0.016}, {1, 0.015}}, 6, st.wood.Scale(0.9+0.2*dtHash(i, 5)), true)
		case pw3Sk, pw3Ch:
			m.SetMat(MatMetal)
			c := ternRGB(st.id == pw3Sk, st.iron.Mix(fwwRust, 0.4), st.iron)
			pw3WB(m, P, d-0.006, H-0.07, d+0.006, H-0.01, 0, 0.012, c, c)
			pw3WB(m, P, d-0.006, H-0.02, d+0.006, H-0.008, 0.012, 0.05, c, c)
			if st.id == pw3Ch {
				xpcSpike(m, P(d, H-0.02, 0.05), P(d, H-0.07, 0.07), 0.008, st.iron.Scale(1.2))
			}
		case pw3Og, pw3Bm:
			m.SetMat(MatSkin)
			xpcSpike(m, P(d, H-0.04, 0), P(d, H-0.02, 0.07), 0.012, st.bone.Scale(0.9+0.1*float64(i%2)))
		case pw3Ud:
			m.SetMat(MatStone)
			pw3WB(m, P, d-0.016, H-0.04, d+0.016, H-0.005, 0, 0.026, st.stone.Scale(0.95), st.stone)
			m.Face(st.stone.Scale(0.85), P(d-0.016, H-0.04, 0.026), P(d+0.016, H-0.04, 0.026), P(d, H-0.08, 0.008))
		}
	}
}

func (st *pw3Sty) window(m *Mesh, sd pw3Side, s pw3Shell, d float64) {
	P, H := sd.P, s.H
	ww := math.Min(0.075, sd.L*0.1)
	z0 := math.Max(0.1, H*0.38)
	exu := math.Min(0.2, H*0.38)
	z1 := z0 + exu
	g := st.glow
	switch st.id {
	case pw3Emp:
		m.SetMat(MatPlank)
		pw3WB(m, P, d-ww-0.01, z0-0.014, d+ww+0.01, z0, 0, 0.022, st.wood, st.wood.Scale(1.1))
		pw3WB(m, P, d-ww-0.008, z1, d+ww+0.008, z1+0.014, 0, 0.018, st.wood, st.wood.Scale(1.1))
		for _, sg := range []float64{-1, 1} {
			pw3WB(m, P, d+sg*ww-0.008, z0, d+sg*ww+0.008, z1, 0, 0.016, st.wood, st.wood)
			m.SetMat(MatPaint)
			pw3WB(m, P, d+sg*(ww+0.01), z0, d+sg*(ww+0.01+ww*0.9), z1, 0.004, 0.012, st.pc.Mix(st.wood, 0.4), st.pc)
			m.SetMat(MatPlank)
		}
		m.SetMat(MatFlat)
		m.Glow(g, P(d-ww, z0, 0.006), P(d+ww, z0, 0.006), P(d+ww, z1, 0.006), P(d-ww, z1, 0.006))
		m.SetMat(MatPlank)
		pw3WB(m, P, d-0.004, z0, d+0.004, z1, 0.006, 0.012, st.wood, st.wood)
		pw3WB(m, P, d-ww, (z0+z1)/2-0.004, d+ww, (z0+z1)/2+0.004, 0.006, 0.012, st.wood, st.wood)
		pw3WB(m, P, d-ww, z0-0.04, d+ww, z0-0.014, 0.01, 0.04, st.wood.Scale(0.8), st.wood)
		m.SetMat(MatFur)
		for i := 0; i < 5; i++ {
			dd := d - ww + 2*ww*(float64(i)+0.5)/5
			m.Face(hexc(0x4a7a2a).Mix(st.pc, 0.2*float64(i%2)), P(dd-0.012, z0-0.014, 0.03), P(dd+0.012, z0-0.014, 0.03), P(dd, z0+0.008, 0.034))
		}
	case pw3Cat:
		m.SetMat(MatFlat)
		m.Glow(g, P(d-ww, z0, 0.006), P(d+ww, z0, 0.006), P(d+ww, z1, 0.006), P(d-ww, z1, 0.006))
		m.SetMat(MatPaint)
		for i := 1; i < 4; i++ {
			dd := d - ww + 2*ww*float64(i)/4
			pw3WB(m, P, dd-0.003, z0, dd+0.003, z1, 0.006, 0.01, st.wood, st.wood)
			zz := z0 + exu*float64(i)/4
			pw3WB(m, P, d-ww, zz-0.003, d+ww, zz+0.003, 0.006, 0.01, st.wood, st.wood)
		}
		m.SetMat(MatMetal)
		pw3WB(m, P, d-ww-0.012, z0-0.012, d+ww+0.012, z0, 0, 0.016, st.trim, st.trim)
		pw3WB(m, P, d-ww-0.012, z1, d+ww+0.012, z1+0.012, 0, 0.016, st.trim, st.trim)
		for _, sg := range []float64{-1, 1} {
			pw3WB(m, P, d+sg*ww-0.006, z0, d+sg*ww+0.006, z1, 0, 0.016, st.trim, st.trim)
		}
	case pw3Elf:
		ww *= 0.7
		m.SetMat(MatFlat)
		m.Glow(g, P(d-ww, z0, 0.006), P(d+ww, z0, 0.006), P(d+ww, z1, 0.006), P(d, z1+ww*1.4, 0.006), P(d-ww, z1, 0.006))
		m.SetMat(MatMetal)
		m.TubePath([]V3{P(d-ww-0.006, z0, 0.012), P(d-ww-0.006, z1, 0.012), P(d-ww*0.5, z1+ww*1.0, 0.012), P(d, z1+ww*1.5, 0.012), P(d+ww*0.5, z1+ww*1.0, 0.012), P(d+ww+0.006, z1, 0.012), P(d+ww+0.006, z0, 0.012)}, 0.006, 0.006, 4, st.trim)
		m.SetMat(MatMarble)
		pw3WB(m, P, d-ww-0.014, z0-0.014, d+ww+0.014, z0, 0, 0.022, st.wall, st.wall.Scale(1.05))
		pw3WB(m, P, d-0.003, z0, d+0.003, z1+ww, 0.006, 0.01, st.wall, st.wall)
	case pw3Dwf:
		m.SetMat(MatFlat)
		m.Glow(g, P(d-ww, z0, 0.006), P(d+ww, z0, 0.006), P(d+ww, z1, 0.006), P(d-ww, z1, 0.006))
		m.SetMat(MatCut)
		pw3WB(m, P, d-ww-0.03, z1, d+ww+0.03, z1+0.04, 0, 0.024, st.stone.Scale(0.95), st.stone)
		pw3WB(m, P, d-ww-0.016, z0-0.02, d+ww+0.016, z0, 0, 0.026, st.stone.Scale(0.9), st.stone)
		m.SetMat(MatMetal)
		for i := 1; i < 4; i++ {
			dd := d - ww + 2*ww*float64(i)/4
			pw3WB(m, P, dd-0.004, z0, dd+0.004, z1, 0.006, 0.014, st.trim.Scale(0.85), st.trim)
		}
		m.SetMat(MatFlat)
		for i := 0; i < 3; i++ {
			dd := d - ww*0.6 + ww*0.6*float64(i)
			m.Glow(g, P(dd-0.006, z1+0.01, 0.026), P(dd+0.006, z1+0.01, 0.026), P(dd+0.002, z1+0.03, 0.026), P(dd-0.008, z1+0.03, 0.026))
		}
	case pw3Gs:
		m.SetMat(MatFlat)
		m.Glow(g.Scale(0.8), P(d-ww, z0, 0.006), P(d+ww, z0, 0.006), P(d+ww*0.9, z1, 0.006), P(d-ww*0.85, z1, 0.006))
		m.SetMat(MatPlank)
		m.Face(st.wood.Scale(1.1), P(d-ww, z0, 0.014), P(d-ww+0.02, z0, 0.014), P(d+ww, z1, 0.014), P(d+ww-0.02, z1, 0.014))
		m.Face(st.wood.Scale(1.05), P(d+ww, z0, 0.016), P(d+ww-0.02, z0, 0.016), P(d-ww, z1, 0.016), P(d-ww+0.02, z1, 0.016))
		pw3WB(m, P, d-ww-0.01, z0-0.015, d+ww+0.01, z0, 0, 0.018, st.wood.Scale(0.8), st.wood)
	case pw3Sk:
		r := math.Min(ww, exu*0.45)
		c := (z0 + z1) / 2
		var pts []V3
		for i := 0; i < 10; i++ {
			a := float64(i) / 10 * 2 * math.Pi
			pts = append(pts, P(d+math.Cos(a)*r, c+math.Sin(a)*r, 0.006))
		}
		m.SetMat(MatFlat)
		m.Glow(fwwWarp, pts...)
		m.SetMat(MatMetal)
		m.Torus(P(d, c, 0.01), sd.N, r, 0.008, 10, 3, st.iron.Mix(fwwRust, 0.4))
		pw3WB(m, P, d-0.003, c-r, d+0.003, c+r, 0.008, 0.012, st.iron, st.iron)
	case pw3Lz:
		m.SetMat(MatFlat)
		m.Glow(g, P(d-ww, z0, 0.006), P(d+ww, z0, 0.006), P(d+ww*0.45, z1, 0.006), P(d-ww*0.45, z1, 0.006))
		m.SetMat(MatCut)
		for i := 0; i < 3; i++ {
			w := ww * (1 - 0.25*float64(i))
			zz := z1 - 0.01 + 0.02*float64(i)
			pw3WB(m, P, d-w-0.02, zz, d+w+0.02, zz+0.02, 0, 0.02-0.004*float64(i), st.stone.Scale(0.95), st.stone)
		}
		m.SetMat(MatMetal)
		pw3WB(m, P, d-ww-0.014, z0-0.014, d+ww+0.014, z0, 0, 0.02, st.trim, st.trim)
	case pw3Og:
		m.SetMat(MatFlat)
		m.Glow(g.Scale(0.85), P(d-ww, z0, 0.006), P(d+ww, z0, 0.006), P(d+ww, z1, 0.006), P(d-ww, z1, 0.006))
		m.SetMat(MatCloth)
		m.Face(st.wood.Scale(0.9), P(d-ww-0.01, z1+0.01, 0.014), P(d+ww+0.01, z1+0.01, 0.014), P(d+ww, z1-exu*0.45, 0.02), P(d-ww, z1-exu*0.4, 0.02))
		m.SetMat(MatSkin)
		for _, sg := range []float64{-1, 1} {
			m.Tube(P(d+sg*(ww+0.008), z0-0.01, 0.012), P(d+sg*(ww+0.004), z1+0.02, 0.012), 0.008, 5, st.bone)
		}
		m.Tube(P(d-ww-0.02, z0-0.01, 0.012), P(d+ww+0.02, z0-0.01, 0.012), 0.008, 5, st.bone)
	case pw3Ud:
		ww *= 0.75
		m.SetMat(MatFlat)
		m.Glow(g, P(d-ww, z0, 0.006), P(d+ww, z0, 0.006), P(d+ww, z1, 0.006), P(d, z1+ww*1.3, 0.006), P(d-ww, z1, 0.006))
		m.SetMat(MatStone)
		m.TubePath([]V3{P(d-ww-0.008, z0, 0.012), P(d-ww-0.008, z1, 0.012), P(d, z1+ww*1.5, 0.012), P(d+ww+0.008, z1, 0.012), P(d+ww+0.008, z0, 0.012)}, 0.009, 0.009, 4, st.stone.Scale(1.1))
		pw3WB(m, P, d-ww-0.016, z0-0.016, d+ww+0.016, z0, 0, 0.024, st.stone, st.stone.Scale(1.05))
		m.SetMat(MatMetal)
		for i := 1; i < 3; i++ {
			dd := d - ww + 2*ww*float64(i)/3
			pw3WB(m, P, dd-0.003, z0, dd+0.003, z1+ww*0.6, 0.008, 0.012, st.iron, st.iron)
		}
	case pw3Ch:
		ww *= 0.5
		m.SetMat(MatFlat)
		m.Glow(g, P(d-ww, z0, 0.006), P(d+ww, z0, 0.006), P(d+ww, z1, 0.006), P(d-ww, z1, 0.006))
		m.SetMat(MatMetal)
		for _, sg := range []float64{-1, 1} {
			pw3WB(m, P, d+sg*ww-0.008, z0-0.01, d+sg*ww+0.008, z1+0.01, 0, 0.02, st.iron.Scale(1.1), st.iron)
			xpcSpike(m, P(d+sg*ww, z1+0.01, 0.012), P(d+sg*(ww+0.02), z1+0.06, 0.02), 0.008, st.iron.Scale(1.2))
		}
		pw3WB(m, P, d-ww-0.02, z0-0.02, d+ww+0.02, z0-0.006, 0, 0.022, st.iron, st.iron)
	case pw3Bm:
		m.SetMat(MatFlat)
		m.Glow(g.Scale(0.8), P(d-ww, z0, 0.006), P(d+ww*0.8, z0+0.01, 0.006), P(d+ww, z1, 0.006), P(d-ww*0.7, z1-0.01, 0.006))
		m.SetMat(MatBark)
		m.Tube(P(d-ww-0.02, z1+0.012, 0.016), P(d+ww+0.02, z1+0.004, 0.016), 0.009, 5, st.wood.Scale(0.8))
		m.Tube(P(d-ww-0.015, z0-0.01, 0.016), P(d+ww+0.015, z0-0.006, 0.016), 0.009, 5, st.wood.Scale(0.8))
		m.SetMat(MatSkin)
		dtBlobAt(m, P(d, z1+0.035, 0.02), 0.016, 0.014, 0.016, 6, st.bone)
	}
}

func (st *pw3Sty) decor(m *Mesh, sd pw3Side, s pw3Shell, d float64) {
	P, H := sd.P, s.H
	z := H * 0.74
	switch st.eid() {
	case pw3Emp, pw3Dwf, pw3Ud:
		m.SetMat(MatMetal)
		ic := ternRGB(st.id == pw3Dwf, st.trim.Scale(0.85), hexc(0x2a2a2e))
		m.Tube(P(d, z, 0), P(d, z, 0.07), 0.005, 4, ic)
		m.Tube(P(d, z-0.04, 0), P(d, z, 0.05), 0.004, 4, ic)
		if st.id == pw3Dwf {
			m.Lathe(P(d, z, 0.08).X, P(d, z, 0.08).Y, z-0.02, 0.03, [][2]float64{{0, 0.012}, {0.6, 0.026}, {1, 0.028}}, 8, ic, true)
			m.SetMat(MatFlat)
			m.GlowDot(st.glow, P(d, z+0.016, 0.08), 0.02)
			return
		}
		if st.id == pw3Ud {
			for j := 0; j < 3; j++ {
				m.Torus(P(d, z-0.012*float64(j), 0.07), ternV3(j%2 == 0, sd.N, v3(0, 0, 1)), 0.006, 0.0018, 6, 3, ic)
			}
		}
		lp := P(d, z-0.06, 0.07)
		m.Lathe(lp.X, lp.Y, lp.Z, 0.05, [][2]float64{{0, 0.014}, {0.2, 0.02}, {0.8, 0.02}, {1, 0.006}}, 6, ic, true)
		m.SetMat(MatFlat)
		m.GlowDot(st.glow, lp.Add(v3(0, 0, 0.025)), 0.018)
	case pw3Cat:
		m.SetMat(MatMetal)
		m.Tube(P(d, z+0.04, 0), P(d, z+0.04, 0.06), 0.004, 4, st.trim)
		lp := P(d, z-0.04, 0.06)
		m.SetMat(MatCloth)
		m.Lathe(lp.X, lp.Y, lp.Z, 0.07, [][2]float64{{0, 0.012}, {0.15, 0.03}, {0.5, 0.036}, {0.85, 0.03}, {1, 0.012}}, 10, hexc(0xd8322a), true)
		m.SetMat(MatMetal)
		m.Lathe(lp.X, lp.Y, lp.Z+0.065, 0.012, [][2]float64{{0, 0.014}, {1, 0.01}}, 8, st.trim, true)
		m.Tube(lp, lp.Add(v3(0, 0, -0.04)), 0.003, 3, st.trim)
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xffa060), lp.Add(v3(0, 0, 0.035)), 0.022)
	case pw3Elf:
		m.SetMat(MatMetal)
		pw3WB(m, P, d-0.012, z-0.02, d+0.012, z, 0, 0.04, st.trim.Scale(0.9), st.trim)
		m.SetMat(MatFlat)
		c := P(d, z+0.04, 0.03)
		m.Glow(st.glow, c.Add(v3(0, 0, 0.035)), c.Add(sd.N.Mul(0.014)), c.Add(v3(0, 0, -0.03)))
		m.Glow(st.glow.Scale(0.85), c.Add(v3(0, 0, 0.035)), c.Add(v3(-sd.N.Y, sd.N.X, 0).Mul(0.014)), c.Add(v3(0, 0, -0.03)))
		m.Glow(st.glow.Scale(0.75), c.Add(v3(0, 0, 0.035)), c.Add(v3(sd.N.Y, -sd.N.X, 0).Mul(0.014)), c.Add(v3(0, 0, -0.03)))
	case pw3Gs, pw3Ch:
		m.SetMat(MatMetal)
		m.Tube(P(d, z-0.04, 0), P(d, z+0.02, 0.06), 0.005, 4, st.iron)
		fwdSkull(m, P(d, z+0.03, 0.065), 0.32, st.bone, ternRGB(st.id == pw3Ch, st.glow, RGB{}))
		if st.id == pw3Ch {
			for j := 0; j < 5; j++ {
				m.Torus(P(d+0.04, z-0.02-0.016*float64(j), 0.01), ternV3(j%2 == 0, sd.N, v3(-sd.N.Y, sd.N.X, 0)), 0.008, 0.0025, 6, 3, st.iron.Scale(1.1))
			}
		}
	case pw3Sk:
		m.SetMat(MatMetal)
		m.Tube(P(d, z, 0), P(d, z, 0.06), 0.005, 4, st.iron)
		lp := P(d, z-0.05, 0.06)
		for j := 0; j < 4; j++ {
			a := float64(j) * math.Pi / 2
			m.Tube(lp.Add(v3(math.Cos(a)*0.016, math.Sin(a)*0.016, 0)), lp.Add(v3(math.Cos(a)*0.016, math.Sin(a)*0.016, 0.045)), 0.003, 3, st.iron.Mix(fwwRust, 0.4))
		}
		m.SetMat(MatFlat)
		m.GlowDot(fwwWarp, lp.Add(v3(0, 0, 0.022)), 0.017)
	case pw3Lz:
		m.SetMat(MatCut)
		a := P(d, z, 0)
		b := P(d, z+0.01, 0.07)
		dtTaper(m, a, b, V3{}, 0.026, 0.014, 6, st.stone.Scale(1.05))
		m.SetMat(MatFlat)
		up := v3(0, 0, 1)
		side := up.Cross(sd.N)
		m.GlowDot(st.glow, b.Add(side.Mul(0.012)).Add(v3(0, 0, 0.008)), 0.006)
		m.GlowDot(st.glow, b.Add(side.Mul(-0.012)).Add(v3(0, 0, 0.008)), 0.006)
	case pw3Og:
		m.SetMat(MatMetal)
		m.Tube(P(d, z+0.02, 0), P(d, z+0.02, 0.05), 0.005, 4, st.iron)
		m.Tube(P(d, z+0.02, 0.05), P(d, z-0.03, 0.05), 0.004, 4, st.iron)
		m.SetMat(MatSkin)
		dtBlobAt(m, P(d, z-0.07, 0.05), 0.022, 0.02, 0.04, 8, hexc(0x8a3a30))
		dtBlobAt(m, P(d, z-0.04, 0.05), 0.012, 0.012, 0.012, 6, st.bone)
	case pw3Bm:
		m.SetMat(MatCloth)
		m.Tube(P(d-0.05, z+0.02, 0.01), P(d+0.05, z+0.02, 0.01), 0.003, 3, fwdLeath)
		for j := 0; j < 4; j++ {
			dd := d - 0.036 + 0.024*float64(j)
			m.SetMat(MatSkin)
			dtBlobAt(m, P(dd, z-0.01, 0.014), 0.007, 0.007, 0.014, 6, st.bone)
			m.SetMat(MatFur)
			m.Face(ternRGB(j%2 == 0, st.pc, hexc(0x2a2420)), P(dd, z-0.02, 0.016), P(dd+0.008, z-0.06, 0.018), P(dd-0.006, z-0.055, 0.018))
		}
	}
}

func (st *pw3Sty) emblem(m *Mesh, sd pw3Side, s pw3Shell, age int) {
	P, H, L := sd.P, s.H, sd.L
	e := math.Min(0.11, math.Min(H*0.26, L*0.13))
	d, z := L*0.5, H*0.78
	if z+e > H-0.02 {
		z = H - 0.02 - e
	}
	up := v3(0, 0, 1)
	F := Frame{P(d, z, 0.022), v3(-sd.N.Y, sd.N.X, 0), up, sd.N}
	ex := func(prof [][2]float64, t0, t1 float64, side, top RGB) {
		m.Extrude(Frame{F.O, F.X, F.Z.Mul(-1), F.Y}, prof, -t1, -t0, 0.002, side, top)
	}
	ith := func(pts [][2]float64, k float64) [][2]float64 {
		out := make([][2]float64, len(pts))
		for i, p := range pts {
			out[i] = [2]float64{p[0] * k, p[1] * k}
		}
		return out
	}
	circ := func(r float64, n int) [][2]float64 {
		var o [][2]float64
		for i := 0; i < n; i++ {
			a := float64(i) / float64(n) * 2 * math.Pi
			o = append(o, [2]float64{math.Cos(a) * r, math.Sin(a) * r})
		}
		return o
	}
	switch st.eid() {
	case pw3Emp:
		m.SetMat(MatPaint)
		sh := [][2]float64{{-1, 1}, {1, 1}, {1, 0.1}, {0.6, -0.6}, {0, -1}, {-0.6, -0.6}, {-1, 0.1}}
		ex(ith(sh, e*1.08), -0.004, 0.006, st.trim, st.trim)
		ex(ith(sh, e*0.95), 0.006, 0.01, st.pc, st.pc.Scale(1.1))
		m.SetMat(MatMetal)
		ex(ith(circ(0.22, 8), e), 0.01, 0.014, st.trim, st.trim)
		for _, sg := range []float64{-1, 1} {
			ex([][2]float64{{0.1 * e, sg * 0.05 * e}, {-0.2 * e, sg * 0.35 * e}, {-0.6 * e, sg * 0.25 * e}, {-0.75 * e, sg * 0.5 * e}, {-0.3 * e, sg * 0.5 * e}, {0.05 * e, sg * 0.15 * e}}, 0.01, 0.013, st.trim, st.trim)
		}
	case pw3Cat:
		m.SetMat(MatMetal)
		ex(circ(e*1.05, 16), -0.004, 0.006, st.trim, st.trim)
		m.SetMat(MatMarble)
		ex(circ(e*0.86, 16), 0.006, 0.01, hexc(0x3aa088), hexc(0x4ab098))
		m.SetMat(MatMetal)
		var sp [][2]float64
		for i := 0; i < 10; i++ {
			a := float64(i) * 0.6
			r := e * (0.15 + 0.06*float64(i))
			sp = append(sp, [2]float64{math.Cos(a) * r, math.Sin(a) * r})
		}
		for i := 0; i+1 < len(sp); i++ {
			a, b := F.P(sp[i][0], sp[i][1], 0.012), F.P(sp[i+1][0], sp[i+1][1], 0.012)
			m.Tube(a, b, 0.004, 3, st.trim)
		}
		ex(circ(e*0.12, 6), 0.01, 0.016, hexc(0xd8322a), hexc(0xd8322a))
	case pw3Elf:
		m.SetMat(MatMetal)
		var star [][2]float64
		for i := 0; i < 16; i++ {
			a := float64(i)/16*2*math.Pi + math.Pi/2
			r := ternF(i%2 == 0, e, e*0.38)
			star = append(star, [2]float64{math.Cos(a) * r, math.Sin(a) * r})
		}
		ex(star, -0.002, 0.008, st.trim, st.trim.Scale(1.1))
		m.SetMat(MatFlat)
		m.GlowDot(st.glow, F.P(0, 0, 0.012), e*0.18)
	case pw3Dwf:
		m.SetMat(MatCut)
		ex([][2]float64{{-e, e}, {e, e}, {e, -e * 1.1}, {-e, -e * 1.1}}, -0.004, 0.008, st.stone.Scale(0.9), st.stone)
		m.SetMat(MatMetal)
		ex([][2]float64{{-e * 0.8, e * 0.45}, {e * 0.8, e * 0.45}, {e * 0.7, e * 0.3}, {-e * 0.7, e * 0.3}}, 0.008, 0.016, st.trim, st.trim)
		ex([][2]float64{{-e * 0.1, e * 0.3}, {e * 0.1, e * 0.3}, {e * 0.16, -e * 0.1}, {-e * 0.16, -e * 0.1}}, 0.008, 0.018, st.trim.Scale(0.9), st.trim)
		for i := 0; i < 5; i++ {
			x := -e*0.6 + e*0.3*float64(i)
			ex([][2]float64{{x - e*0.11, -e * 0.15}, {x + e*0.11, -e * 0.15}, {x + e*0.06, -e * 1.0}, {x - e*0.06, -e * 1.0}}, 0.008, 0.014, st.trim.Scale(0.8+0.05*float64(i%2)), st.trim)
		}
		m.SetMat(MatFlat)
		for _, sg := range []float64{-1, 1} {
			m.GlowDot(st.glow, F.P(sg*e*0.38, e*0.18, 0.016), e*0.1)
		}
	case pw3Gs:
		m.SetMat(MatPlank)
		ex([][2]float64{{-e, e * 0.9}, {e * 0.9, e}, {e, -e * 0.9}, {-e * 0.85, -e}}, -0.004, 0.008, st.wood.Scale(1.1), st.wood.Scale(1.2))
		m.SetMat(MatFlat)
		ex([][2]float64{{-e * 0.6, e * 0.5}, {e * 0.6, e * 0.5}, {e * 0.45, -e * 0.2}, {e * 0.2, -e * 0.6}, {-e * 0.2, -e * 0.6}, {-e * 0.45, -e * 0.2}}, 0.008, 0.01, hexc(0xb82a20), hexc(0xb82a20))
		for _, sg := range []float64{-1, 1} {
			ex([][2]float64{{sg*e*0.3 - e*0.12, e * 0.2}, {sg*e*0.3 + e*0.12, e * 0.2}, {sg * e * 0.3, -e * 0.05}}, 0.01, 0.012, hexc(0x1a1410), hexc(0x1a1410))
		}
		m.SetMat(MatMetal)
		for _, c := range [][2]float64{{-0.8, 0.75}, {0.75, 0.8}, {0.8, -0.75}, {-0.7, -0.8}} {
			nail := ith(circ(0.07, 5), e)
			for i := range nail {
				nail[i][0] += c[0] * e
				nail[i][1] += c[1] * e
			}
			ex(nail, 0.008, 0.013, st.iron, st.iron)
		}
	case pw3Sk:
		m.SetMat(MatPlank)
		ex([][2]float64{{0, e * 1.1}, {e * 1.0, -e * 0.7}, {-e * 1.0, -e * 0.7}}, -0.004, 0.008, st.wood, st.wood.Scale(1.1))
		m.SetMat(MatPaint)
		for _, c := range [][2]float64{{0, 0.45}, {0.42, -0.3}, {-0.42, -0.3}} {
			ex([][2]float64{{c[0]*e - e*0.08, c[1]*e - e*0.2}, {c[0]*e + e*0.08, c[1]*e - e*0.2}, {c[0] * e, c[1]*e + e*0.25}}, 0.008, 0.012, st.pc, st.pc)
		}
		m.SetMat(MatFlat)
		m.GlowDot(fwwWarp, F.P(0, 0, 0.012), e*0.14)
	case pw3Lz:
		m.SetMat(MatCut)
		ex(circ(e*0.95, 12), -0.004, 0.006, st.stone.Scale(0.9), st.stone)
		m.SetMat(MatMetal)
		var sun [][2]float64
		for i := 0; i < 24; i++ {
			a := float64(i) / 24 * 2 * math.Pi
			r := ternF(i%2 == 0, e*0.8, e*0.5)
			sun = append(sun, [2]float64{math.Cos(a) * r, math.Sin(a) * r})
		}
		ex(sun, 0.006, 0.01, st.trim, st.trim)
		ex(circ(e*0.32, 10), 0.01, 0.014, st.trim.Scale(1.1), st.trim)
		m.SetMat(MatFlat)
		m.GlowDot(st.glow, F.P(0, 0, 0.016), e*0.12)
	case pw3Og:
		m.SetMat(MatMetal)
		ex(circ(e, 12), -0.004, 0.008, st.iron, st.iron.Scale(1.1))
		m.SetMat(MatFlat)
		ex([][2]float64{{-e * 0.75, e * 0.15}, {e * 0.75, e * 0.15}, {e * 0.5, -e * 0.45}, {-e * 0.5, -e * 0.45}}, 0.008, 0.01, hexc(0x2a0e0c), hexc(0x2a0e0c))
		m.SetMat(MatSkin)
		for i := 0; i < 5; i++ {
			x := -e*0.55 + e*0.275*float64(i)
			ex([][2]float64{{x - e*0.08, e * 0.15}, {x + e*0.08, e * 0.15}, {x, -e * 0.08}}, 0.01, 0.014, st.bone, st.bone)
			ex([][2]float64{{x - e*0.06, -e * 0.45}, {x + e*0.06, -e * 0.45}, {x, -e * 0.25}}, 0.01, 0.014, st.bone, st.bone)
		}
	case pw3Ud:
		m.SetMat(MatStone)
		for _, sg := range []float64{-1, 1} {
			ex([][2]float64{{sg * e * 0.2, e * 0.2}, {sg * e * 1.2, e * 0.55}, {sg * e * 1.05, e * 0.1}, {sg * e * 1.15, -e * 0.15}, {sg * e * 0.8, -e * 0.05}, {sg * e * 0.6, -e * 0.3}, {sg * e * 0.2, -e * 0.1}}, -0.002, 0.008, st.stone.Scale(0.8), st.stone.Scale(0.9))
		}
		fwdSkull(m, F.P(0, 0, 0.02), e*3.2, st.bone, st.glow)
	case pw3Ch:
		m.SetMat(MatMetal)
		ex(circ(e*0.28, 10), -0.002, 0.01, st.trim, st.trim)
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			c, s2 := math.Cos(a), math.Sin(a)
			rot := func(x, y float64) [2]float64 {
				return [2]float64{x*c - y*s2, x*s2 + y*c}
			}
			ex([][2]float64{rot(e*0.2, -e*0.05), rot(e*0.75, -e*0.05), rot(e*0.72, -e*0.16), rot(e*1.05, 0), rot(e*0.72, e*0.16), rot(e*0.75, e*0.05), rot(e*0.2, e*0.05)}, 0, 0.008, st.trim, st.trim.Scale(1.1))
		}
		m.SetMat(MatFlat)
		m.GlowDot(st.glow, F.P(0, 0, 0.012), e*0.12)
	case pw3Bm:
		m.SetMat(MatBark)
		ex([][2]float64{{-e, e}, {e, e}, {e * 0.9, -e}, {-e * 0.95, -e * 0.9}}, -0.004, 0.006, st.wood.Scale(0.8), st.wood)
		m.SetMat(MatFlat)
		ex([][2]float64{{-e * 0.05, e * 0.8}, {e * 0.05, e * 0.8}, {e * 0.05, -e * 0.8}, {-e * 0.05, -e * 0.8}}, 0.006, 0.008, st.pc, st.pc)
		ex([][2]float64{{0, e * 0.85}, {e * 0.3, e * 0.5}, {-e * 0.3, e * 0.5}}, 0.006, 0.008, st.pc, st.pc)
		fwdSkull(m, F.P(0, -e*0.2, 0.02), e*2.6, st.bone, RGB{})
		m.SetMat(MatSkin)
		for _, sg := range []float64{-1, 1} {
			xpcSpike(m, F.P(sg*e*0.25, e*0.05, 0.03), F.P(sg*e*0.9, e*0.6, 0.04), e*0.12, hexc(0x3a2a20))
		}
	}
	if age >= 3 && st.eid() != pw3Ud && st.eid() != pw3Bm {
		m.SetMat(MatMetal)
		m.Torus(F.P(0, 0, -0.002), F.Z, e*1.18, 0.004, 14, 3, st.trim)
	}
}

func (st *pw3Sty) posts(m *Mesh, s pw3Shell, sides []pw3Side) {
	view := v3(0.7071, 0.7071, 0)
	H := s.H
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			dir := s.F.X.Mul(sx).Add(s.F.Y.Mul(sy))
			if dir.Dot(view) < -0.3 {
				continue
			}
			c := s.F.O.Add(s.F.X.Mul(sx * (s.HX + s.Slope*0.5))).Add(s.F.Y.Mul(sy * (s.HY + s.Slope*0.5)))
			out := dir.Norm()
			switch st.id {
			case pw3Emp:
				m.SetMat(MatPlank)
				m.OBox(c.Add(out.Mul(0.012)).Add(v3(0, 0, H/2)), out, 0.022, 0.022, H/2, st.wood, st.wood.Scale(1.1))
				m.Tube(c.Add(out.Mul(0.02)).Add(v3(0, 0, H*0.7)), c.Add(out.Mul(0.06)).Add(v3(0, 0, H)), 0.008, 4, st.wood)
			case pw3Cat:
				p := c.Add(out.Mul(0.03))
				m.SetMat(MatCut)
				m.Lathe(p.X, p.Y, 0+s.F.O.Z, 0.05, [][2]float64{{0, 0.05}, {0.6, 0.045}, {1, 0.036}}, 8, st.stone, true)
				m.SetMat(MatPaint)
				m.Lathe(p.X, p.Y, s.F.O.Z+0.05, H-0.05, [][2]float64{{0, 0.032}, {1, 0.03}}, 10, st.wood, false)
				m.SetMat(MatMetal)
				for _, u := range []float64{0.15, 0.85} {
					m.Lathe(p.X, p.Y, s.F.O.Z+H*u, 0.016, [][2]float64{{0, 0.035}, {1, 0.035}}, 10, st.trim, false)
				}
			case pw3Elf:
				p := c.Add(out.Mul(0.025))
				m.SetMat(MatMarble)
				m.Lathe(p.X, p.Y, s.F.O.Z, H, [][2]float64{{0, 0.034}, {0.05, 0.024}, {0.5, 0.02}, {0.9, 0.022}, {0.94, 0.032}, {1, 0.03}}, 8, st.wall, true)
				m.SetMat(MatMetal)
				m.Lathe(p.X, p.Y, s.F.O.Z+H*0.9, 0.02, [][2]float64{{0, 0.025}, {1, 0.03}}, 8, st.trim, false)
			case pw3Dwf, pw3Lz:
				m.SetMat(MatCut)
				for j := 0; j < 3; j++ {
					w := 0.05 - 0.01*float64(j)
					m.OBox(c.Add(out.Mul(0.01)).Add(v3(0, 0, H*(0.17+0.33*float64(j)))), out, w, w, H*0.165, st.stone.Scale(0.92+0.04*float64(j)), st.stone)
				}
				m.SetMat(MatMetal)
				m.OBox(c.Add(out.Mul(0.01)).Add(v3(0, 0, H+0.012)), out, 0.04, 0.04, 0.012, st.trim, st.trim)
			case pw3Gs:
				p := c.Add(out.Mul(0.03))
				m.SetMat(MatLog)
				m.Tube(p, p.Add(v3(0.01, 0.005, H+0.1)), 0.03, 6, st.wood.Scale(0.85))
				m.SetMat(MatCloth)
				for _, u := range []float64{0.3, 0.8} {
					m.Torus(p.Add(v3(0.002, 0.001, H*u)), v3(0, 0, 1), 0.032, 0.006, 8, 3, hexc(0x8a7a50))
				}
				xpcSpike(m, p.Add(v3(0.01, 0.005, H+0.1)), p.Add(v3(0.012, 0.006, H+0.18)), 0.02, st.wood.Scale(0.9))
			case pw3Sk:
				p := c.Add(out.Mul(0.025))
				m.SetMat(MatPlank)
				m.Tube(p, p.Add(out.Mul(0.03)).Add(v3(0, 0, H+0.05)), 0.022, 4, st.wood.Scale(0.8))
				m.SetMat(MatMetal)
				for _, u := range []float64{0.25, 0.6, 0.9} {
					m.Torus(p.Add(out.Mul(0.03*u)).Add(v3(0, 0, H*u)), v3(0, 0, 1), 0.025, 0.005, 6, 3, st.iron.Mix(fwwRust, 0.5))
				}
			case pw3Og:
				p := c.Add(out.Mul(0.04))
				m.SetMat(MatSkin)
				m.TubePath([]V3{p, p.Add(out.Mul(0.04)).Add(v3(0, 0, H*0.5)), p.Add(out.Mul(0.02)).Add(v3(0, 0, H*0.95)), p.Add(out.Mul(-0.04)).Add(v3(0, 0, H*1.2))}, 0.03, 0.006, 6, st.bone)
				m.SetMat(MatCloth)
				m.Torus(p.Add(out.Mul(0.035)).Add(v3(0, 0, H*0.4)), v3(0, 0, 1), 0.033, 0.007, 8, 3, st.wood.Scale(0.7))
			case pw3Ud:
				m.SetMat(MatStone)
				f := Frame{c, out, v3(-out.Y, out.X, 0), v3(0, 0, 1)}
				m.Extrude(f, [][2]float64{{0, 0}, {0.1, 0}, {0.05, H * 0.6}, {0.04, H * 0.95}, {0, H * 0.95}}, -0.03, 0.03, 0.006, st.stone.Scale(0.92), st.stone.Scale(1.05))
				m.Lathe(c.Add(out.Mul(0.02)).X, c.Add(out.Mul(0.02)).Y, s.F.O.Z+H*0.95, 0.14, [][2]float64{{0, 0.03}, {0.3, 0.022}, {1, 0.002}}, 4, st.stone.Scale(1.1), true)
			case pw3Ch:
				p := c.Add(out.Mul(0.025))
				m.SetMat(MatMetal)
				m.OBox(p.Add(v3(0, 0, H/2+0.03)), out, 0.026, 0.026, H/2+0.03, st.iron, st.iron.Scale(1.15))
				for j := 0; j < 3; j++ {
					z := H * (0.3 + 0.3*float64(j))
					xpcSpike(m, p.Add(out.Mul(0.026)).Add(v3(0, 0, z)), p.Add(out.Mul(0.09)).Add(v3(0, 0, z+0.04)), 0.012, st.iron.Scale(1.25))
				}
				xpcSpike(m, p.Add(v3(0, 0, H+0.06)), p.Add(v3(0, 0, H+0.2)), 0.02, st.iron.Scale(1.2))
			case pw3Bm:
				p := c.Add(out.Mul(0.03))
				m.SetMat(MatBark)
				m.Tube(p, p.Add(v3(0, 0, H+0.06)), 0.028, 6, st.wood.Scale(0.8))
				m.SetMat(MatSkin)
				side := v3(-out.Y, out.X, 0)
				for _, sg := range []float64{-1, 1} {
					m.TubePath([]V3{p.Add(v3(0, 0, H+0.04)), p.Add(side.Mul(sg * 0.06)).Add(v3(0, 0, H+0.1)), p.Add(side.Mul(sg * 0.08)).Add(out.Mul(0.03)).Add(v3(0, 0, H+0.18))}, 0.012, 0.003, 5, hexc(0x4a3a2a))
				}
				dtBlobAt(m, p.Add(out.Mul(0.03)).Add(v3(0, 0, H*0.7)), 0.02, 0.018, 0.022, 6, st.bone)
			}
		}
	}
}

func (st *pw3Sty) roofGrain(m *Mesh, s pw3Shell, dens float64) {
	if st.id == pw3Cat || st.id == pw3Elf {
		return
	}
	view := v3(0.7071, 0.7071, 0)
	A, B := s.F.X, s.F.Y
	if s.Roof == 2 {
		A, B = s.F.Y, s.F.X
	}
	q := math.Sqrt(dens)
	top := s.F.O.Z + s.H
	O := s.F.O
	if s.RC != (V3{}) {
		O = s.RC
	}
	m.SetMat(st.roofMat)
	for _, sg := range []float64{-1, 1} {
		n := B.Mul(sg)
		if n.Dot(view) < 0.1 {
			continue
		}
		eave := func(u float64) V3 {
			return O.Add(A.Mul(u)).Add(n.Mul(s.EO)).Add(v3(0, 0, top+s.EZ-O.Z))
		}
		ridge := func(u float64) V3 {
			return O.Add(A.Mul(u)).Add(v3(0, 0, top+s.RZ-O.Z))
		}
		slope := ridge(0).Sub(eave(0))
		nrm := A.Cross(slope).Norm()
		if nrm.Z < 0 {
			nrm = nrm.Mul(-1)
		}
		lift := st.lift
		Q := func(u, t, o float64) V3 {
			return lerp3(eave(u), ridge(u), t).Add(nrm.Mul(lift + o))
		}
		nr := int(math.Max(3, math.Round(slope.Len()/0.07*q)))
		nt := int(math.Max(3, math.Round(2*s.RL/0.1*q)))
		for i := 0; i < nr; i++ {
			t0, t1 := float64(i)/float64(nr), float64(i+1)/float64(nr)+0.15/float64(nr)
			t1 = math.Min(t1, 0.98)
			off := ternF(i%2 == 0, 0, 0.5)
			for j := 0; j < nt; j++ {
				u0 := -s.RL + 2*s.RL*(float64(j)+off)/float64(nt)
				u1 := u0 + 2*s.RL/float64(nt)*0.9
				if u0 < -s.RL || u1 > s.RL {
					continue
				}
				h := dtHash(i*13+j, int(s.HX*100))
				c := st.roof.Scale(0.86 + 0.2*h)
				o := 0.004 * h
				switch st.id {
				case pw3Ch, pw3Dwf:
					m.Face(c, Q(u0, t0, o), Q(u1, t0, o), Q(u1, t1, o), Q(u0, t1, o))
					m.Face(c.Scale(0.6), Q(u0, t0, o), Q(u1, t0, o), Q(u1, t0, o-0.01), Q(u0, t0, o-0.01))
					pc := Q((u0+u1)/2, t0+0.1/float64(nr), o+0.004)
					m.Face(st.trim.Scale(0.8), pc.Add(A.Mul(-0.006)), pc.Add(A.Mul(0.006)), pc.Add(slope.Norm().Mul(0.01)))
				case pw3Gs, pw3Bm, pw3Og:
					m.Face(c, Q(u0, t0-0.02*h, o), Q(u1, t0-0.02*(1-h), o), Q(u1, t1, o), Q(u0, t1, o))
					m.Face(c.Scale(0.62), Q(u0, t0-0.02*h, o), Q(u1, t0-0.02*(1-h), o), Q(u1, t0, o-0.012), Q(u0, t0, o-0.012))
				default:
					um := (u0 + u1) / 2
					m.Face(c, Q(u0, t0+0.02, o), Q(um, t0, o), Q(u1, t0+0.02, o), Q(u1, t1, o), Q(u0, t1, o))
					m.Face(c.Scale(0.6), Q(u0, t0+0.02, o), Q(um, t0, o), Q(um, t0, o-0.012), Q(u0, t0+0.02, o-0.012))
					m.Face(c.Scale(0.65), Q(um, t0, o), Q(u1, t0+0.02, o), Q(u1, t0+0.02, o-0.012), Q(um, t0, o-0.012))
				}
			}
		}
	}
	nr := int(math.Max(3, math.Round(2*s.RL/0.09*q)))
	rc := st.roof.Scale(0.75)
	if st.id == pw3Dwf || st.id == pw3Ch {
		rc = st.trim.Scale(0.8)
	}
	for i := 0; i < nr; i++ {
		u := -s.RL + 2*s.RL*(float64(i)+0.5)/float64(nr)
		p := O.Add(A.Mul(u)).Add(v3(0, 0, s.H+s.RZ+st.lift+0.006))
		m.OBox(p, A, s.RL/float64(nr)*0.92, 0.024, 0.014, rc.Scale(0.9+0.1*float64(i%2)), rc)
	}
}

func (st *pw3Sty) ledge(m *Mesh, sd pw3Side, s pw3Shell, dens float64) {
	P, L, H := sd.P, sd.L, s.H
	q := math.Sqrt(dens)
	metal := st.id == pw3Lz || st.id == pw3Elf || st.id == pw3Cat || st.id == pw3Dwf || st.id == pw3Ch
	tc := ternRGB(metal, st.trim, st.stone.Scale(1.12))
	m.SetMat(ternMat(metal, MatMetal, MatCut))
	pw3WB(m, P, -0.01, H-math.Min(0.03, H*0.2), L+0.01, H, 0, 0.018, tc.Scale(0.9), tc)
	n := int(math.Max(3, math.Round(L/0.1*q)))
	zc := H * 0.5
	m.SetMat(MatCut)
	for i := 0; i < n; i++ {
		d := L * (float64(i) + 0.5) / float64(n)
		w := math.Min(0.03, L/float64(n)*0.32)
		hh := math.Min(0.03, H*0.2)
		col := ternRGB(i%2 == 0, st.stone.Scale(0.8), tc)
		switch st.eid() {
		case pw3Ud, pw3Bm, pw3Og, pw3Gs:
			m.SetMat(MatSkin)
			dtBlobAt(m, P(d, zc, 0.012), w*0.7, w*0.7, hh*0.8, 6, st.bone.Scale(0.85+0.1*float64(i%2)))
			m.SetMat(MatCut)
		case pw3Ch, pw3Sk:
			m.SetMat(MatMetal)
			pw3WB(m, P, d-w*1.5, zc-hh, d+w*1.5, zc+hh, 0, 0.008, st.iron, st.iron.Scale(1.1))
			pw3WB(m, P, d-0.005, zc-0.005, d+0.005, zc+0.005, 0.008, 0.014, st.trim, st.trim)
			m.SetMat(MatCut)
		default:
			pw3WB(m, P, d-w, zc-hh, d+w, zc+hh, 0, 0.008, col, col.Scale(1.1))
			pw3WB(m, P, d-w*0.4, zc-hh*0.4, d+w*0.4, zc+hh*0.4, 0.008, 0.012, col.Scale(0.8), col)
		}
	}
	if s.Pyr == 0 && sd.main && L > 0.4 && H > 0.08 {
		m.SetMat(MatCut)
		ns := 4
		for i := 0; i < ns; i++ {
			z1 := H * float64(ns-i) / float64(ns)
			o := 0.035 * float64(i+1)
			pw3WB(m, P, L*0.38, 0, L*0.62, z1, o-0.035, o, st.stone.Scale(1.05+0.03*float64(i%2)), st.stone.Scale(1.15))
		}
	}
}

func pw3WallAge() int {
	return max(0, min(3, sfWallAge))
}

func pw3StyFor(key string, pc, glow RGB) *pw3Sty {
	st := &pw3Sty{pc: pc, glow: glow, bone: hexc(0xd8ccb0), iron: hexc(0x3a3a40), trim: hexc(0xd8b04a), roofMat: MatThatch, lift: 0.02}
	switch key {
	case "fhb_romulia":
		st.id, st.stone, st.wall, st.wood, st.roof = pw3Emp, hexc(0xa29c8e), hexc(0xe4d8ba), hexc(0x4a3422), hexc(0x8e3c30).Mix(pc, 0.2)
	case "fhb_seonhwan":
		st.id, st.stone, st.wall, st.wood, st.roof = pw3Cat, hexc(0xb4ac9c), hexc(0xece4d4), hexc(0xa8322a), hexc(0x2f7a6a).Mix(pc, 0.18)
	case "fhb_silien":
		st.id, st.stone, st.wall, st.wood, st.roof = pw3Elf, hexc(0xd4d8da), hexc(0xf2f2ec), hexc(0xcfc8b0), hexc(0x3f6f9a).Mix(pc, 0.25)
	case "fhb_wasteland":
		st.id, st.stone, st.wall, st.wood, st.roof = pw3Gs, hexc(0x7e7a6a), fwwWood, fwwWood, hexc(0x8e7a4c)
	case "fhb_deep":
		st.id, st.stone, st.wall, st.wood, st.roof, st.iron = pw3Sk, hexc(0x6a665a), hexc(0x5e4a38), hexc(0x5e4a38), hexc(0x5a4034), hexc(0x6e4a36)
	case "fhb_orius":
		st.id, st.stone, st.wall, st.wood, st.roof, st.trim = pw3Lz, hexc(0x8f9a86), hexc(0x8f9a86), fwwWood, hexc(0x8a8a4a), fwwGold
	case "fhb_sect":
		st.id, st.stone, st.wall, st.wood, st.roof, st.iron = pw3Ud, hexc(0x5c5a66), hexc(0x5c5a66), fwdWood, hexc(0x3e3350), fwdIron
	case "fhb_cults":
		st.id, st.stone, st.wall, st.wood, st.roof, st.iron, st.trim = pw3Ch, hexc(0x5a5862), fwdCHIron, fwdNorWood, fwdCHIronD, fwdCHIron, fwdBrass
	case "fhb_horned":
		st.id, st.stone, st.wall, st.wood, st.roof = pw3Bm, fwdBMRock, fwdBMBranch, fwdBMBranch, fwdBMHide
	}
	st.bone = ternRGB(st.id >= pw3Gs, fwdBone, st.bone)
	return st
}

func pw3Banner(m *Mesh, st *pw3Sty, top, n V3, w, l float64) {
	side := v3(-n.Y, n.X, 0)
	m.SetMat(MatMetal)
	m.Tube(top.Add(side.Mul(-w*0.6)), top.Add(side.Mul(w*0.6)), 0.007, 4, ternRGB(st.id >= pw3Gs, st.iron, st.trim))
	m.SetMat(MatCloth)
	const nz = 4
	for i := 0; i < nz; i++ {
		z0, z1 := float64(i)/nz*l, float64(i+1)/nz*l
		stp := 0.008 * math.Sin(float64(i)*1.7)
		a, b := top.Add(n.Mul(0.006+stp)).Add(v3(0, 0, -z0)), top.Add(n.Mul(0.006-stp)).Add(v3(0, 0, -z1))
		col := ternRGB(i == 1, st.trim, st.pc)
		if st.id >= pw3Gs && i == 1 {
			col = st.bone.Scale(0.9)
		}
		m.Face(col, a.Add(side.Mul(-w/2)), a.Add(side.Mul(w/2)), b.Add(side.Mul(w/2)), b.Add(side.Mul(-w/2)))
	}
	bt := top.Add(n.Mul(0.006)).Add(v3(0, 0, -l))
	m.Face(st.pc.Scale(0.85), bt.Add(side.Mul(-w/2)), bt.Add(side.Mul(w/2)), bt.Add(v3(0, 0, -w*0.4)))
}

func pw3Flag(m *Mesh, st *pw3Sty, base V3, h float64) {
	m.SetMat(MatMetal)
	m.Tube(base, base.Add(v3(0, 0, h)), 0.008, 5, ternRGB(st.id >= pw3Gs, st.iron, st.trim.Scale(0.9)))
	m.SetMat(MatCloth)
	t := base.Add(v3(0, 0, h-0.02))
	m.Face(st.pc, t, t.Add(v3(0.12, 0.12, -0.02)), t.Add(v3(0.1, 0.1, -0.1)), t.Add(v3(0, 0, -0.12)))
	m.Face(st.trim, t.Add(v3(0.12, 0.12, -0.02)), t.Add(v3(0.17, 0.17, -0.05)), t.Add(v3(0.1, 0.1, -0.1)))
	m.SetMat(MatMetal)
	m.Lathe(base.X, base.Y, base.Z+h, 0.03, [][2]float64{{0, 0.012}, {0.5, 0.014}, {1, 0.002}}, 6, st.trim, true)
}

func pw3Buttress(m *Mesh, st *pw3Sty, p, n V3, h float64) {
	side := v3(-n.Y, n.X, 0)
	f := Frame{p, n, side, v3(0, 0, 1)}
	switch st.id {
	case pw3Gs, pw3Bm:
		m.SetMat(MatLog)
		for _, sg := range []float64{-1, 1} {
			m.Tube(p.Add(n.Mul(0.16)).Add(side.Mul(sg*0.03)), p.Add(side.Mul(sg*0.02)).Add(v3(0, 0, h*0.75)), 0.022, 6, st.wood.Scale(0.9))
		}
		m.SetMat(MatCloth)
		m.Torus(p.Add(n.Mul(0.04)).Add(v3(0, 0, h*0.55)), v3(0, 0, 1), 0.035, 0.006, 8, 3, hexc(0x8a7a50))
	case pw3Sk, pw3Ch:
		m.SetMat(MatMetal)
		c := ternRGB(st.id == pw3Sk, st.iron.Mix(fwwRust, 0.5), st.iron)
		m.Extrude(f, [][2]float64{{0, 0}, {0.14, 0}, {0.14, 0.03}, {0.02, h * 0.8}, {0, h * 0.8}}, -0.02, 0.02, 0.004, c, c.Scale(1.15))
		m.BevelBox(f.At(0.12, 0, 0.02), 0.04, 0.05, 0.02, 0.005, c.Scale(0.9), c)
		if st.id == pw3Ch {
			xpcSpike(m, f.P(0.07, 0, h*0.4), f.P(0.16, 0, h*0.48), 0.012, st.iron.Scale(1.3))
		}
	case pw3Og:
		m.SetMat(MatRock)
		m.BevelBox(f.At(0.08, 0, 0.09).Yaw(0.3), 0.09, 0.1, 0.09, 0.04, st.stone, st.stone.Scale(1.1))
		m.BevelBox(f.At(0.05, 0.01, 0.24).Yaw(-0.4), 0.065, 0.07, 0.065, 0.03, st.stone.Scale(0.92), st.stone)
	default:
		m.SetMat(ternMat(st.id == pw3Elf, MatMarble, MatStone))
		col := ternRGB(st.id == pw3Elf, st.wall, st.stone)
		m.Extrude(f, [][2]float64{{0, 0}, {0.13, 0}, {0.13, h * 0.3}, {0.06, h * 0.75}, {0, h * 0.82}}, -0.045, 0.045, 0.008, col.Scale(0.94), col.Scale(1.06))
		m.BevelBox(f.At(0.1, 0, h*0.3), 0.035, 0.05, 0.012, 0.004, col.Scale(1.08), col.Scale(1.12))
		if st.id == pw3Lz || st.id == pw3Elf || st.id == pw3Dwf {
			m.SetMat(MatMetal)
			m.BevelBox(f.At(0.055, 0, h*0.62), 0.03, 0.05, 0.008, 0.003, st.trim, st.trim)
		}
	}
}

func pw3WallGrow(m *Mesh, st *pw3Sty, p0, p1 V3, h, th float64, age int) {
	if age < 1 {
		return
	}
	d := p1.Sub(p0)
	l := d.Len()
	if l < 0.1 {
		return
	}
	dir := d.Mul(1 / l)
	side := v3(-dir.Y, dir.X, 0)
	mid := p0.Add(dir.Mul(l * 0.62))
	for _, sg := range []float64{-1, 1} {
		n := side.Mul(sg)
		pw3Buttress(m, st, mid.Add(n.Mul(th)), n, h)
	}
	if age >= 2 {
		top := p0.Add(dir.Mul(l / 2)).Add(v3(0, 0, h))
		switch st.id {
		case pw3Emp, pw3Dwf, pw3Ud:
			for _, sg := range []float64{-1, 1} {
				n := side.Mul(sg)
				c := top.Add(n.Mul(th + 0.05)).Add(v3(0, 0, -0.02))
				m.SetMat(MatPlank)
				m.OBox(c, dir, l/2*0.9, 0.05, 0.05, st.wood, st.wood.Scale(1.1))
				nb := int(math.Max(2, math.Round(l/0.14)))
				for i := 0; i <= nb; i++ {
					q := p0.Add(dir.Mul(l * (0.05 + 0.9*float64(i)/float64(nb)))).Add(n.Mul(th)).Add(v3(0, 0, h-0.14))
					m.Tube(q, q.Add(n.Mul(0.09)).Add(v3(0, 0, 0.07)), 0.008, 4, st.wood.Scale(0.85))
				}
				m.SetMat(ternMat(st.id == pw3Dwf, MatMetal, MatTile))
				r0 := c.Add(n.Mul(-0.05)).Add(v3(0, 0, 0.14))
				r1 := c.Add(n.Mul(0.07)).Add(v3(0, 0, 0.05))
				m.Face(st.roof, r0.Add(dir.Mul(-l*0.47)), r0.Add(dir.Mul(l*0.47)), r1.Add(dir.Mul(l*0.47)), r1.Add(dir.Mul(-l*0.47)))
			}
		case pw3Gs, pw3Og, pw3Bm, pw3Sk, pw3Ch:
			n := int(math.Max(3, math.Round(l/0.08)))
			for i := 0; i < n; i++ {
				q := p0.Add(dir.Mul(l * (float64(i) + 0.5) / float64(n))).Add(v3(0, 0, h-0.02))
				lean := side.Mul(0.04 * float64(i%2*2-1))
				c := st.wood.Scale(1.05)
				m.SetMat(MatLog)
				switch st.id {
				case pw3Sk, pw3Ch:
					c = st.iron.Scale(1.2)
					m.SetMat(MatMetal)
				case pw3Og:
					c = st.bone
					m.SetMat(MatSkin)
				}
				xpcSpike(m, q, q.Add(lean).Add(v3(0, 0, 0.14)), 0.016, c)
			}
		default:
			n := int(math.Max(2, math.Round(l/0.16)))
			m.SetMat(MatMetal)
			for i := 0; i < n; i++ {
				q := p0.Add(dir.Mul(l * (float64(i) + 0.5) / float64(n))).Add(v3(0, 0, h+0.1))
				m.Lathe(q.X, q.Y, q.Z, 0.08, [][2]float64{{0, 0.022}, {0.4, 0.018}, {0.6, 0.026}, {1, 0.002}}, 6, st.trim, true)
			}
		}
	}
	if age >= 3 {
		for _, sg := range []float64{-1, 1} {
			n := side.Mul(sg)
			top := p0.Add(dir.Mul(l * 0.3)).Add(n.Mul(th + 0.01)).Add(v3(0, 0, h-0.06))
			pw3Banner(m, st, top, n, 0.12, h*0.45)
			if st.id >= pw3Gs && st.id != pw3Lz {
				fwdSkull(m, p0.Add(dir.Mul(l*0.8)).Add(n.Mul(th+0.03)).Add(v3(0, 0, h*0.7)), 0.5, st.bone, ternRGB(st.id == pw3Ud || st.id == pw3Ch, st.glow, RGB{}))
			}
		}
	}
}

func pw3PostGrow(m *Mesh, st *pw3Sty, c V3, r, h float64, age int) {
	if age >= 2 {
		m.SetMat(ternMat(st.id == pw3Sk || st.id == pw3Ch || st.id == pw3Dwf, MatMetal, MatCut))
		col := ternRGB(st.id == pw3Sk || st.id == pw3Ch, st.iron, ternRGB(st.id == pw3Dwf || st.id == pw3Lz || st.id == pw3Elf || st.id == pw3Cat, st.trim, st.stone.Scale(1.1)))
		switch st.id {
		case pw3Gs, pw3Bm:
			col = st.wood.Scale(1.1)
			m.SetMat(MatPlank)
		case pw3Og:
			col = st.bone
			m.SetMat(MatSkin)
		}
		n := 8
		for i := 0; i < n; i++ {
			a := float64(i)/float64(n)*2*math.Pi + math.Pi/8
			p := c.Add(v3(math.Cos(a)*r*1.02, math.Sin(a)*r*1.02, h*0.82))
			m.OBox(p, v3(-math.Sin(a), math.Cos(a), 0), r*0.36, 0.02, 0.025, col.Scale(0.95), col)
		}
	}
	if age >= 3 {
		pw3Flag(m, st, c.Add(v3(0, 0, h+0.12)), 0.32)
	}
}

func pw3GateGrow(m *Mesh, st *pw3Sty, f Frame, L, h, r float64, age int) {
	if age < 1 {
		return
	}
	for _, x := range []float64{0.42, L - 0.42} {
		for _, sg := range []float64{-1, 1} {
			n := f.Y.Mul(sg)
			pw3Buttress(m, st, f.P(x, sg*(r+0.005), 0), n, h*0.7)
		}
	}
	if age >= 2 {
		for _, sg := range []float64{-1, 1} {
			n := f.Y.Mul(sg)
			c := f.P(L/2, sg*(0.26), h*0.86)
			m.SetMat(ternMat(st.id == pw3Sk || st.id == pw3Ch, MatMetal, MatPlank))
			col := ternRGB(st.id == pw3Sk || st.id == pw3Ch, st.iron, st.wood)
			m.OBox(c, f.X, (L-1.4)/2, 0.06, 0.07, col, col.Scale(1.1))
			nb := int(math.Max(2, math.Round((L-1.4)/0.2)))
			for i := 0; i <= nb; i++ {
				q := f.P(0.7+(L-1.4)*float64(i)/float64(nb), sg*0.22, h*0.7)
				m.Tube(q, q.Add(n.Mul(0.08)).Add(v3(0, 0, 0.09)), 0.009, 4, col.Scale(0.85))
			}
			m.SetMat(MatTile)
			r0 := c.Add(n.Mul(-0.06)).Add(v3(0, 0, 0.17))
			r1 := c.Add(n.Mul(0.08)).Add(v3(0, 0, 0.07))
			hl := (L - 1.4) / 2
			m.Face(st.roof, r0.Add(f.X.Mul(-hl)), r0.Add(f.X.Mul(hl)), r1.Add(f.X.Mul(hl)), r1.Add(f.X.Mul(-hl)))
		}
	}
	if age >= 3 {
		for _, x := range []float64{0.42, L - 0.42} {
			for _, sg := range []float64{-1, 1} {
				n := f.Y.Mul(sg)
				pw3Banner(m, st, f.P(x, sg*(r+0.012), h*0.95), n, 0.18, h*0.55)
			}
			pw3Flag(m, st, f.P(x, 0, h+0.25), 0.35)
		}
	}
}

func pw3Farm(m *Mesh, st *pw3Sty, s float64, age int, barn, scare bool, z float64) {
	e := s * 0.47
	segs := [][4]float64{{-e, -e, e, -e}, {-e, e, e, e}, {-e, -e, -e, e}, {e, -e, e, -e * 0.15}, {e, e * 0.15, e, e}}
	for _, sgm := range segs {
		pw3Fence(m, st, v3(sgm[0], sgm[1], z), v3(sgm[2], sgm[3], z))
	}
	if barn {
		pw3Barn(m, st, -s*0.32, -s*0.04, s*0.11, s*0.14, z)
	}
	if age >= 1 && scare {
		pw3Scare(m, st, v3(s*0.06, s*0.1, z))
	}
	if age >= 2 {
		m.SetMat(MatThatch)
		for i := 0; i < 2; i++ {
			p := v3(-s*0.06+s*0.12*float64(i), -s*0.38, z)
			m.Lathe(p.X, p.Y, p.Z, 0.14, [][2]float64{{0, 0.09}, {0.5, 0.08}, {1, 0.01}}, 8, hexc(0xc8a850).Scale(0.95+0.08*float64(i)), true)
		}
	}
	if age >= 3 {
		m.SetMat(MatCloth)
		for i := 0; i < 3; i++ {
			dtBlobAt(m, v3(s*0.18+0.07*float64(i), -s*0.37, z+0.05), 0.04, 0.035, 0.05, 6, hexc(0xb89a6a).Scale(0.9+0.05*float64(i)))
		}
	}
}

func pw3Fence(m *Mesh, st *pw3Sty, a, b V3) {
	d := b.Sub(a)
	l := d.Len()
	dir := d.Mul(1 / l)
	n := int(math.Max(2, math.Round(l/0.22)))
	switch st.id {
	case pw3Dwf, pw3Lz, pw3Ch:
		m.SetMat(MatCut)
		nb := int(math.Max(2, math.Round(l/0.12)))
		for i := 0; i < nb; i++ {
			p := a.Add(dir.Mul(l * (float64(i) + 0.5) / float64(nb)))
			for j := 0; j < 2; j++ {
				m.OBox(p.Add(dir.Mul(0.03*float64(j))).Add(v3(0, 0, 0.035+0.06*float64(j))), dir, l/float64(nb)*0.46, 0.04, 0.03, st.stone.Scale(0.9+0.12*dtHash(i, j)), st.stone)
			}
		}
		return
	case pw3Bm:
		m.SetMat(MatBark)
		for i := 0; i < n*2; i++ {
			p := a.Add(dir.Mul(l * (float64(i) + 0.5) / float64(n*2)))
			m.Tube(p, p.Add(dir.Mul(0.08)).Add(v3(0, 0.03*float64(i%2*2-1), 0.14)), 0.01, 4, st.wood.Scale(0.8))
		}
		m.Tube(a.Add(v3(0, 0, 0.08)), b.Add(v3(0, 0, 0.09)), 0.012, 4, st.wood.Scale(0.75))
		return
	}
	pc := st.wood
	mat := MatPlank
	switch st.id {
	case pw3Cat:
		pc, mat = hexc(0x8aa040), MatBark
	case pw3Elf:
		pc, mat = st.wall, MatMarble
	case pw3Sk, pw3Ch, pw3Ud:
		pc, mat = st.iron, MatMetal
		if st.id == pw3Sk {
			pc = st.iron.Mix(fwwRust, 0.5)
		}
	case pw3Og:
		pc, mat = st.bone, MatSkin
	}
	m.SetMat(mat)
	for i := 0; i <= n; i++ {
		p := a.Add(dir.Mul(l * float64(i) / float64(n)))
		if st.id == pw3Og || st.id == pw3Ch || st.id == pw3Gs {
			xpcSpike(m, p, p.Add(v3(0, 0, 0.2)), 0.02, pc)
		} else {
			m.Tube(p, p.Add(v3(0, 0, 0.16)), 0.012, 5, pc)
			if st.id == pw3Elf {
				m.SetMat(MatMetal)
				m.Lathe(p.X, p.Y, p.Z+0.16, 0.03, [][2]float64{{0, 0.014}, {1, 0.002}}, 5, st.trim, true)
				m.SetMat(mat)
			}
		}
	}
	for _, z := range []float64{0.07, 0.13} {
		m.Tube(a.Add(v3(0, 0, z)), b.Add(v3(0, 0, z)), 0.008, 4, pc.Scale(0.92))
	}
}

func pw3Barn(m *Mesh, st *pw3Sty, x, y, hx, hy, z0 float64) {
	h := 0.26
	wall, wm := st.wood, MatPlank
	switch st.id {
	case pw3Dwf, pw3Ud, pw3Lz:
		wall, wm = st.stone, MatCut
	case pw3Cat, pw3Elf:
		wall, wm = st.wall, MatPlaster
	case pw3Ch:
		wall = fwdNorWood
	case pw3Og:
		wall, wm = st.wall, MatCloth
	}
	m.SetMat(wm)
	m.Box(x-hx, y-hy, z0, x+hx, y+hy, z0+h, wall, wall.Scale(1.1))
	if wm == MatPlank {
		for i := 1; i < 6; i++ {
			yy := y - hy + 2*hy*float64(i)/6
			m.Box(x+hx, yy-0.004, z0, x+hx+0.006, yy+0.004, z0+h, wall.Scale(0.8), wall.Scale(0.8))
		}
	}
	m.SetMat(ternMat(st.id == pw3Dwf || st.id == pw3Sk, MatMetal, ternMat(st.id == pw3Cat || st.id == pw3Ud || st.id == pw3Elf, MatTile, MatThatch)))
	m.GableY(x-hx, y-hy, x+hx, y+hy, z0+h, hx*0.9, 0.04, st.roof, wall)
	m.SetMat(MatPlank)
	m.Box(x+hx, y-hy*0.4, z0, x+hx+0.008, y+hy*0.4, z0+h*0.75, st.wood.Scale(0.7), st.wood.Scale(0.7))
	m.Face(st.wood.Scale(1.1), v3(x+hx+0.01, y-hy*0.38, z0+0.02), v3(x+hx+0.01, y-hy*0.3, z0+0.02), v3(x+hx+0.01, y+hy*0.38, z0+h*0.7), v3(x+hx+0.01, y+hy*0.3, z0+h*0.7))
	switch st.id {
	case pw3Gs, pw3Og, pw3Bm, pw3Ud, pw3Ch:
		fwdSkull(m, v3(x+hx+0.03, y, z0+h*0.88), 0.45, st.bone, RGB{})
	case pw3Sk:
		m.SetMat(MatFlat)
		m.GlowDot(fwwWarp, v3(x+hx+0.02, y+hy*0.6, z0+h*0.8), 0.02)
	default:
		m.SetMat(MatFlat)
		m.GlowDot(st.glow, v3(x+hx+0.01, y+hy*0.6, z0+h*0.6), 0.016)
	}
}

func pw3Scare(m *Mesh, st *pw3Sty, p V3) {
	m.SetMat(MatBark)
	m.Tube(p, p.Add(v3(0, 0, 0.42)), 0.011, 5, st.wood)
	m.Tube(p.Add(v3(0, -0.13, 0.31)), p.Add(v3(0, 0.13, 0.31)), 0.009, 4, st.wood)
	m.SetMat(MatCloth)
	cl := st.pc.Mix(hexc(0x8a7a5a), 0.5)
	m.Face(cl, p.Add(v3(0.012, -0.11, 0.32)), p.Add(v3(0.012, 0.11, 0.32)), p.Add(v3(0.016, 0.07, 0.16)), p.Add(v3(0.016, -0.08, 0.17)))
	head := p.Add(v3(0, 0, 0.45))
	switch st.id {
	case pw3Gs, pw3Og, pw3Ud, pw3Sk, pw3Bm, pw3Ch:
		fwdSkull(m, head, 0.6, st.bone, ternRGB(st.id == pw3Ud, st.glow, RGB{}))
		if st.id == pw3Bm || st.id == pw3Ch {
			m.SetMat(MatSkin)
			for _, sg := range []float64{-1, 1} {
				xpcSpike(m, head.Add(v3(0, sg*0.025, 0.025)), head.Add(v3(-0.01, sg*0.08, 0.09)), 0.012, hexc(0x3a2a20))
			}
		}
	default:
		m.SetMat(MatCloth)
		dtBlobAt(m, head, 0.035, 0.035, 0.04, 8, hexc(0xc8b070))
		m.SetMat(ternMat(st.id == pw3Dwf || st.id == pw3Elf, MatMetal, MatThatch))
		switch st.id {
		case pw3Cat:
			m.Lathe(head.X, head.Y, head.Z+0.02, 0.05, [][2]float64{{0, 0.08}, {1, 0.004}}, 10, hexc(0xc8a860), true)
		case pw3Dwf:
			m.Lathe(head.X, head.Y, head.Z+0.01, 0.05, [][2]float64{{0, 0.045}, {0.6, 0.04}, {1, 0.01}}, 8, hexc(0x8a9094), true)
		case pw3Elf:
			for j := 0; j < 3; j++ {
				q := p.Add(v3(0.01, -0.1+0.1*float64(j), 0.28))
				m.Tube(q, q.Add(v3(0, 0, -0.05)), 0.003, 3, st.trim)
			}
			m.Lathe(head.X, head.Y, head.Z+0.02, 0.04, [][2]float64{{0, 0.05}, {1, 0.004}}, 8, st.trim, true)
		default:
			m.Lathe(head.X, head.Y, head.Z+0.02, 0.05, [][2]float64{{0, 0.07}, {0.2, 0.04}, {1, 0.03}}, 8, hexc(0xb89a50), true)
		}
	}
}

func pwCatTiles(m *Mesh, x0, y0, x1, y1, z0, h, o float64, col RGB, all bool) {
	if x1-x0 < 0.16 || y1-y0 < 0.16 {
		return
	}
	old := m.SetMat(MatTile)
	lo := o * 1.6
	ze, zm := z0+h*0.22, z0+h*0.3
	e := []V3{v3(x0-lo, y0-lo, ze), v3(x1+lo, y0-lo, ze), v3(x1+lo, y1+lo, ze), v3(x0-lo, y1+lo, ze)}
	mid := []V3{v3(x0+0.05, y0+0.05, zm), v3(x1-0.05, y0+0.05, zm), v3(x1-0.05, y1-0.05, zm), v3(x0+0.05, y1-0.05, zm)}
	hx0, hy0, hx1, hy1 := x0+0.05, y0+0.05, x1-0.05, y1-0.05
	cx, cy := (hx0+hx1)/2, (hy0+hy1)/2
	w, d := hx1-hx0, hy1-hy0
	zt := z0 + h
	var r0, r1 V3
	if w >= d {
		r0, r1 = v3(cx-w*0.225, cy, zt), v3(cx+w*0.225, cy, zt)
	} else {
		r0, r1 = v3(cx, cy-d*0.225, zt), v3(cx, cy+d*0.225, zt)
	}
	near := func(p V3) V3 {
		if math.Hypot(p.X-r0.X, p.Y-r0.Y) <= math.Hypot(p.X-r1.X, p.Y-r1.Y) {
			return r0
		}
		return r1
	}
	lift := v3(0, 0, 0.011)
	rowC, gutC, capC, endC := col.Scale(1.32), col.Scale(0.55), col.Scale(0.72), col.Scale(0.62)
	sides := []int{1, 2}
	if all {
		sides = []int{0, 1, 2, 3}
	}
	for _, i := range sides {
		j := (i + 1) % 4
		ri, rj := near(mid[i]), near(mid[j])
		cont := []V3{mid[i], ri}
		if rj != ri {
			cont = append(cont, rj)
		}
		cont = append(cont, mid[j])
		dir := v3(mid[j].X-mid[i].X, mid[j].Y-mid[i].Y, 0)
		L := dir.Len()
		dir = dir.Mul(1 / L)
		sOf := func(p V3) float64 {
			return (p.X-mid[i].X)*dir.X + (p.Y-mid[i].Y)*dir.Y
		}
		top := func(s float64) V3 {
			for k := 1; k < len(cont); k++ {
				a, b := sOf(cont[k-1]), sOf(cont[k])
				if s >= math.Min(a, b)-1e-9 && s <= math.Max(a, b)+1e-9 {
					if math.Abs(b-a) < 1e-9 {
						return cont[k]
					}
					return lerp3(cont[k-1], cont[k], (s-a)/(b-a))
				}
			}
			return cont[len(cont)-1]
		}
		mi := lerp3(e[i], e[j], 0.5)
		mi.Z = z0
		eave := func(u float64) V3 {
			if u < 0.5 {
				return lerp3(e[i], mi, u*2)
			}
			return lerp3(mi, e[j], u*2-1)
		}
		n := int(L / 0.062)
		if n < 3 {
			n = 3
		}
		for k := 1; k < n; k++ {
			u := float64(k) / float64(n)
			s := u * L
			t := top(s)
			if t.Z < zm+0.01 {
				continue
			}
			m.TubePath([]V3{eave(u).Add(lift), lerp3(mid[i], mid[j], u).Add(lift), t.Add(lift.Mul(0.6))}, 0.0095, 0.0085, 3, rowC)
			if k+1 < n {
				u2 := (float64(k) + 0.5) / float64(n)
				t2 := top(u2 * L)
				if t2.Z > zm+0.01 {
					g := lift.Mul(0.25)
					m.TubePath([]V3{eave(u2).Add(g), lerp3(mid[i], mid[j], u2).Add(g), t2.Add(g)}, 0.006, 0.006, 3, gutC)
				}
			}
		}
		m.TubePath([]V3{e[i].Add(lift), mi.Add(lift), e[j].Add(lift)}, 0.011, 0.011, 4, endC)
	}
	for _, k := range []int{1, 2, 3} {
		m.TubePath([]V3{e[k].Add(lift.Mul(1.4)), mid[k].Add(lift.Mul(1.4)), near(mid[k]).Add(lift)}, 0.016, 0.014, 5, capC)
	}
	if r0 != r1 {
		ext := r1.Sub(r0).Norm().Mul(0.03)
		m.Tube(r0.Sub(ext).Add(lift), r1.Add(ext).Add(lift), 0.02, 6, capC)
	} else {
		m.Lathe(r0.X, r0.Y, r0.Z, 0.03, [][2]float64{{0, 0.03}, {1, 0.012}}, 8, capC, true)
	}
	m.SetMat(old)
}

func (b *fwoB) pwCatRoof(x0, y0, x1, y1, z0, h, o float64, col RGB) {
	b.m.CurvedHip(x0, y0, x1, y1, z0, h, o, col)
	pwCatTiles(b.m, x0, y0, x1, y1, z0, h, o, col, false)
}

func (k *fwdBK) pwBMDen(x, y, g, hk float64) {
	k.hut(x, y, g*0.34, 0.62*hk)
	k.hut(x+g*0.42, y-g*0.18, g*0.22, 0.42*hk)
	k.hut(x-g*0.12, y+g*0.44, g*0.2, 0.38*hk)
	m := k.m
	m.SetMat(MatFur)
	a, b := v3(x+g*0.2, y+g*0.1, 0.06+0.4*hk), v3(x+g*0.36, y-g*0.02, 0.06+0.28*hk)
	m.Face(fwdBMHide.Scale(0.8), a, b, b.Add(v3(0.12, 0.16, -0.18)), a.Add(v3(0.1, 0.18, -0.22)))
	m.SetMat(MatBark)
	m.Rod(a.Add(v3(0.1, 0.18, -0.22)), a.Add(v3(0.1, 0.18, -0.4*hk)), 0.01, 0.008, 4, fwdBMBranch)
}

func (k *fwdBK) pwBMShed(x, y, l, w, h float64) {
	m := k.m
	hi, lo := 0.06+h, 0.06+h*0.62
	m.SetMat(MatBark)
	for _, sx := range []float64{-1, 1} {
		k.log(v3(x+sx*l/2, y-w/2, 0.06), v3(x+sx*l/2*0.98, y-w/2, hi), 0.025, fwdBMBranch)
		k.log(v3(x+sx*l/2, y+w/2, 0.06), v3(x+sx*l/2*0.98, y+w/2, lo), 0.022, fwdBMBranch)
	}
	k.log(v3(x-l/2-0.04, y-w/2, hi), v3(x+l/2+0.04, y-w/2, hi), 0.02, fwdBMBranch)
	k.log(v3(x-l/2-0.04, y+w/2, lo), v3(x+l/2+0.04, y+w/2, lo), 0.02, fwdBMBranch)
	n := int(l/0.12) + 2
	for i := 0; i < n; i++ {
		xx := x - l/2 + l*float64(i)/float64(n-1)
		m.Rod(v3(xx, y-w/2-0.06, hi+0.02), v3(xx, y+w/2+0.08, lo-0.03), 0.01, 0.008, 4, fwdBMBranch.Scale(0.9+0.15*float64(i%2)))
	}
	m.SetMat(MatFur)
	for i := 0; i < n-1; i++ {
		x0 := x - l/2 + l*float64(i)/float64(n-1)
		x1 := x - l/2 + l*float64(i+1)/float64(n-1)
		col := fwdBMHide.Scale(0.8 + 0.25*dtHash(i, 4))
		m.Face(col, v3(x0, y-w/2-0.05, hi+0.035), v3(x1, y-w/2-0.05, hi+0.035), v3(x1, y+w/2+0.07, lo-0.015), v3(x0, y+w/2+0.07, lo-0.015))
	}
	m.SetMat(MatPlank)
	for _, xx := range []float64{x - l*0.25, x + l*0.25} {
		m.BevelBox(WorldFrame().At(xx, y, 0.1), l*0.18, 0.05, 0.04, 0.01, fwdWoodD, fwdWood)
		m.SetMat(MatFlat)
		m.Face(hexc(0x8a7a40), v3(xx-l*0.16, y-0.04, 0.141), v3(xx+l*0.16, y-0.04, 0.141), v3(xx+l*0.16, y+0.04, 0.141), v3(xx-l*0.16, y+0.04, 0.141))
		m.SetMat(MatPlank)
	}
	m.SetMat(MatThatch)
	m.Lathe(x+l/2-0.1, y+w/2-0.08, 0.06, 0.16, [][2]float64{{0, 0.13}, {0.6, 0.11}, {1, 0.03}}, 8, hexc(0x9a8a50), true)
}

func (k *fwdBK) pwBMForge(x, y, r, h float64, fire RGB) {
	m := k.m
	m.SetMat(MatGround)
	m.Lathe(x, y, 0.05, h, [][2]float64{{0, r}, {0.4, r * 0.92}, {0.75, r * 0.6}, {1, r * 0.2}}, 12, hexc(0x5a4a34), true)
	m.SetMat(MatRock)
	for i := 0; i < 14; i++ {
		a := float64(i) / 14 * 2 * math.Pi
		m.BevelBox(WorldFrame().At(x+math.Cos(a)*r*1.02, y+math.Sin(a)*r*1.02, 0.09).Yaw(a), 0.05, 0.04, 0.04, 0.015, fwdBMRock.Scale(0.85+0.2*dtHash(i, 2)), fwdBMRock)
	}
	for i := 0; i < 9; i++ {
		a := float64(i)*2.3 + 0.4
		u := 0.3 + 0.4*dtHash(i, 6)
		rr := r * (1 - u*0.65)
		m.BevelBox(WorldFrame().At(x+math.Cos(a)*rr, y+math.Sin(a)*rr, 0.05+h*u).Yaw(a), 0.035, 0.03, 0.02, 0.01, fwdBMRock.Scale(0.9), fwdBMRock)
	}
	m.BevelBox(WorldFrame().At(x+r*0.92, y-0.08, 0.15), 0.04, 0.03, 0.1, 0.012, fwdBMRock, fwdBMRock.Scale(1.1))
	m.BevelBox(WorldFrame().At(x+r*0.92, y+0.08, 0.15), 0.04, 0.03, 0.1, 0.012, fwdBMRock, fwdBMRock.Scale(1.1))
	m.BevelBox(WorldFrame().At(x+r*0.92, y, 0.27), 0.045, 0.12, 0.025, 0.01, fwdBMRock.Scale(0.9), fwdBMRock)
	m.SetMat(MatFlat)
	m.Glow(fire, v3(x+r*0.95, y-0.05, 0.06), v3(x+r*0.95, y+0.05, 0.06), v3(x+r*0.95, y+0.05, 0.23), v3(x+r*0.95, y-0.05, 0.23))
	m.GlowDot(fire, v3(x, y, 0.05+h+0.02), r*0.18)
	m.GlowDot(hexc(0xffd070), v3(x+r*0.97, y, 0.12), 0.05)
	m.SetMat(MatFur)
	dtBlobAt(m, v3(x+r*0.7, y+r*0.85, 0.12), 0.08, 0.05, 0.05, 8, fwdBMHide.Scale(0.85))
	m.SetMat(MatBark)
	m.Rod(v3(x+r*0.7, y+r*0.85, 0.16), v3(x+r*0.75, y+r*1.1, 0.3), 0.01, 0.008, 4, fwdBMBranch)
}

func (k *fwdBK) pwBMGreatTent(x, y, r, h float64) {
	k.tent(x, y, 0.06, r, h, 12, fwdBMHide.Mix(fwdBMBranch, 0.15), k.c.PC)
	m := k.m
	top := v3(x, y, 0.06+h*1.05)
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * 2 * math.Pi
		d := v3(math.Cos(a), math.Sin(a), 0)
		fwdHorn(m, []V3{top.Add(d.Mul(r * 0.08)), top.Add(d.Mul(r * 0.22)).Add(v3(0, 0, 0.1)), top.Add(d.Mul(r * 0.28)).Add(v3(0, 0, 0.26))}, 0.03, fwdHornCol)
	}
	fwdSkull(m, top.Add(v3(0, 0, 0.06)), 0.9, fwdBone, k.glow)
	a := math.Pi/4 + (11.0/12)*2*math.Pi
	ex, ey := math.Cos(a), math.Sin(a)
	for q := 0; q < 2; q++ {
		rr := r * (1.05 + 0.12*float64(q))
		c := v3(x+ex*rr, y+ey*rr, 0.06)
		side := v3(-ey, ex, 0)
		var path []V3
		for j := 0; j <= 8; j++ {
			t := math.Pi * float64(j) / 8
			path = append(path, c.Add(side.Mul(math.Cos(t)*r*0.32)).Add(v3(0, 0, math.Sin(t)*h*0.55)).Add(v3(ex, ey, 0).Mul(0.03*math.Sin(t))))
		}
		m.SetMat(MatSkin)
		m.TubePath(path, 0.03, 0.022, 6, fwdBone.Scale(0.95-0.05*float64(q)))
	}
	for i := 0; i < 8; i++ {
		b := a + 0.6 + float64(i)*0.62
		p := v3(x+math.Cos(b)*r*1.25, y+math.Sin(b)*r*1.25, 0.06)
		m.SetMat(MatBark)
		m.Rod(p, p.Add(v3(0, 0, 0.32)), 0.012, 0.009, 4, fwdBMBranch)
		fwdSkull(m, p.Add(v3(0, 0, 0.35)), 0.5, fwdBone, RGB{})
	}
}

func (k *fwdBK) pwDarkSmall(kind BKind) {
	m, g, ag := k.m, k.s/2, k.age
	und := k.c.F.Key == "fhb_sect"
	stone := ternRGB(und, hexc(0x6a6660), hexc(0x4a4446))
	trim := ternRGB(und, fwdBone, hexc(0x8a7040))
	glow := k.glow
	switch kind {
	case BTower, BDefAir, BTech, BShieldGen, BPowerGen, BDock:
	default:
		return
	}
	if kind == BTech || kind == BShieldGen || kind == BPowerGen {
		k.lamp(g*0.62, g*0.88, 0.42, glow)
		k.lamp(g*0.88, g*0.62, 0.42, glow)
		for _, c := range [][3]float64{{0.88, 0.2, math.Pi}, {0.2, 0.88, -math.Pi / 2}} {
			m.SetMat(MatCut)
			m.BevelBox(WorldFrame().At(g*c[0], g*c[1], 0.06+0.09), 0.06, 0.06, 0.09, 0.01, stone, stone.Scale(1.1))
			k.gargoyle(g*c[0], g*c[1], 0.24, 0.9, c[2])
		}
	}
	m.SetMat(MatCut)
	for i := 0; i < 10; i++ {
		t := float64(i) / 9
		p := v3(g*(0.35+0.5*t), g*(0.82-0.05*math.Sin(t*6)), 0.065)
		m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z).Yaw(0.3*dtHash(i, 1)), 0.05, 0.04, 0.008, 0.004, stone.Scale(0.85+0.2*dtHash(i, 3)), stone)
	}
	for _, c := range [][2]float64{{0.82, -0.82}, {-0.82, 0.82}} {
		x, y := g*c[0], g*c[1]
		if und {
			k.grave(x, y, 0.06, 1, int(dtHash(int(x*10), 2)*3))
		} else {
			m.SetMat(MatMetal)
			m.Lathe(x, y, 0.06, 0.32, [][2]float64{{0, 0.035}, {0.85, 0.025}, {1, 0.01}}, 6, hexc(0x3a3436), true)
			xpcSpike(m, v3(x, y, 0.38), v3(x, y, 0.5), 0.02, trim)
		}
	}
	k.skulls(g*0.75, g*0.55, 0.06, 4, 0.8)
	if ag >= 1 {
		k.brazier(-g*0.7, -g*0.72, 0.06, 0.8, ternRGB(und, glow, hexc(0xff6a20)))
	}
	if ag >= 2 {
		x, y := -g*0.72, g*0.1
		m.SetMat(MatCut)
		m.BevelBox(WorldFrame().At(x, y, 0.06+0.16), 0.11, 0.11, 0.16, 0.012, stone, stone.Scale(1.08))
		for d := 0; d < 2; d++ {
			n := v3(1, 0, 0)
			if d == 1 {
				n = v3(0, 1, 0)
			}
			p := v3(x, y, 0.06+0.2).Add(n.Mul(0.112))
			m.SetMat(MatFlat)
			m.Glow(glow.Scale(0.8), p.Add(v3(0, 0, 0.05)), p.Add(n.Cross(v3(0, 0, 1)).Mul(0.025)), p.Add(v3(0, 0, -0.04)), p.Add(n.Cross(v3(0, 0, 1)).Mul(-0.025)))
		}
		m.SetMat(ternMat(und, MatSlate, MatMetal))
		m.Lathe(x, y, 0.38, 0.22, [][2]float64{{0, 0.14}, {0.2, 0.12}, {1, 0.01}}, 4, ternRGB(und, hexc(0x3a3a44), hexc(0x2e2a2c)), true)
		m.SetMat(MatMetal)
		xpcSpike(m, v3(x, y, 0.58), v3(x, y, 0.7), 0.015, trim)
	}
	if ag >= 3 {
		k.flag(g*0.85, -g*0.3, 0.06, 0.8)
		m.SetMat(MatMetal)
		for i := 0; i < 3; i++ {
			p := v3(-g*0.2+g*0.3*float64(i), -g*0.86, 0.06)
			m.Lathe(p.X, p.Y, p.Z, 0.28, [][2]float64{{0, 0.025}, {1, 0.018}}, 6, hexc(0x2e2a2c), true)
			if i < 2 {
				fwdRope(m, p.Add(v3(0, 0, 0.26)), p.Add(v3(g*0.3, 0, 0.26)), hexc(0x3a3a3e))
			}
		}
	}
}

func pwWildGrow(b *fwwB, k BKind) {
	switch k {
	case BTower, BDefInf, BDefVeh, BDefAir, BFarm, BWall, BGate, BDock, BPalisade, BPalGate, BShieldGen:
		return
	}
	if b.age < 2 {
		return
	}
	s := b.s
	corners := [][2]float64{{0.34, -0.36}, {-0.36, 0.36}, {0.36, 0.34}, {-0.37, -0.36}}
	v := int(k) % 4
	ax, ay := s*corners[v][0], s*corners[v][1]
	tv := (v + 1 + int(k)/4%2) % 4
	tx, ty := s*corners[tv][0], s*corners[tv][1]
	ks := 0.85 + 0.3*dtHash(int(k), 7)
	switch k {
	case BTownCenter, BCastle, BSpecA:
		ax, ay = s*0.33, -s*0.37
	}
	ov := b.v
	b.v = 0
	switch b.fac {
	case fwwFOg:
		b.yurt(ax, ay, s*0.09*ks, 0.22*ks, 0.2*ks)
	case fwwFLz:
		b.ziggurat(ax, ay, s*0.1*ks, 0.3*ks, 3, 0.55, int(k)%2 == 0)
	default:
		b.hall(ax, ay, s*0.1*ks, s*0.085*ks, 0.28*ks, float64(int(k)%2)*math.Pi/2)
	}
	b.v = ov
	if b.age < 3 || int(k)%3 == 2 {
		pwWildProps(b, ax, ay, s)
		return
	}
	switch b.fac {
	case fwwFSk:
		cx, cy, z := b.lean(tx, ty, 0.04, s*0.07, 3, 0.32, tx*5+ty*3)
		b.tinRoof(cx, cy, z, s*0.06, 0.2, 0.3)
		b.warpLamp(v3(tx+s*0.09, ty-s*0.02, 0.04), 0.5)
	case fwwFLz:
		top := b.towerBody(tx, ty, s*0.07, 0.85)
		b.shrine(top.X, top.Y, top.Z, s*0.05, 0.12)
	case fwwFOg:
		top := b.towerBody(tx, ty, s*0.07, 0.9)
		b.meatRack(v3(tx+s*0.12, ty-s*0.04, 0.04), 0.2, 0.3)
		_ = top
	default:
		top := b.towerBody(tx, ty, s*0.07, 0.95)
		b.m.SetMat(MatThatch)
		b.stack(top.X, top.Y, top.Z+0.12, 4, math.Pi/4, b.roof, [2]float64{0, s * 0.09}, [2]float64{0.2, 0.02})
		b.flagTop(v3(top.X, top.Y, top.Z+0.3), 0.25)
	}
	pwWildProps(b, ax, ay, s)
}

func pwWildProps(b *fwwB, ax, ay, s float64) {
	if b.age < 3 {
		return
	}
	dx, dy := -math.Copysign(s*0.12, ax), -math.Copysign(s*0.12, ay)
	b.barrel(v3(ax+dx, ay, 0.04), 0.05, 0.12)
	b.crate(v3(ax+dx, ay+dy*0.6, 0.04), 0.045, 0.3)
	b.torch(v3(ax, ay+dy, 0.04), 0.3)
}

func (b *fwwB) pwStall(f Frame, i int) bool {
	m := b.m
	goods := []RGB{hexc(0xc8a040), hexc(0x9a3a2a), b.acc, hexc(0x6a8a3a)}
	switch b.fac {
	case fwwFSk:
		m.SetMat(MatBark)
		for _, sx := range []float64{-1, 1} {
			for _, sy := range []float64{-1, 1} {
				b.pole(f.P(sx*0.2, sy*0.15, 0), f.P(sx*0.2+0.02, sy*0.15, 0.4+0.06*sx), 0.016, b.woodD)
			}
		}
		m.SetMat(MatPlank)
		m.BevelBox(f.At(0.04, 0, 0.15).Roll(0.04), 0.09, 0.16, 0.05, 0.01, b.wood, b.wood.Scale(1.1))
		m.SetMat(MatScrap)
		m.Face(b.roof.Mix(fwwRust, 0.4), f.P(-0.24, -0.19, 0.36), f.P(-0.24, 0.19, 0.38), f.P(0.25, 0.2, 0.48), f.P(0.25, -0.18, 0.46))
		for k := 0; k < 3; k++ {
			y := -0.12 + 0.12*float64(k)
			m.Groove(f.P(-0.23, y, 0.371), f.P(0.24, y, 0.475), v3(-0.2, 0, 1), 0.012, b.iron.Scale(0.6))
		}
		b.warpLamp(f.P(0.24, 0.16, 0), 0.42)
		b.cage(f.P(-0.14, -0.06, 0), 0.06, 0.14)
		m.SetMat(MatFlat)
		for j := 0; j < 3; j++ {
			m.GlowDot(fwwWarp.Scale(0.8+0.1*float64(j)), f.P(0.05, -0.1+0.1*float64(j), 0.22), 0.02)
		}
	case fwwFLz:
		m.SetMat(MatCut)
		m.BevelBox(f.At(0.04, 0, 0.1), 0.1, 0.17, 0.1, 0.012, b.stone, b.stone.Scale(1.08))
		b.glyph(f.P(0.145, 0, 0.1), f.X, 0.045)
		for _, sx := range []float64{-1, 1} {
			for _, sy := range []float64{-1, 1} {
				m.Lathe(f.P(sx*0.2, sy*0.16, 0).X, f.P(sx*0.2, sy*0.16, 0).Y, 0.04, 0.42, [][2]float64{{0, 0.025}, {0.9, 0.02}, {1, 0.03}}, 8, b.stone.Scale(0.95), true)
			}
		}
		m.SetMat(MatCloth)
		for k := 0; k < 6; k++ {
			y := -0.19 + 0.076*float64(k)
			col := ternRGB(k%2 == 0, b.pc, ternRGB(k%3 == 0, b.gold, hexc(0x3ab05a)))
			m.Face(col, f.P(-0.25, y, 0.46), f.P(-0.25, y+0.07, 0.46), f.P(0.27, y+0.07, 0.42), f.P(0.3, y+0.035, 0.38), f.P(0.27, y, 0.42))
		}
		m.SetMat(MatMetal)
		m.BevelBox(f.At(0.0, 0, 0.47), 0.26, 0.2, 0.012, 0.004, b.gold, b.gold)
		m.SetMat(MatPaint)
		for j := 0; j < 3; j++ {
			m.Lathe(f.P(0.05, -0.1+0.1*float64(j), 0.2).X, f.P(0.05, -0.1+0.1*float64(j), 0.2).Y, 0.2, 0.05, [][2]float64{{0, 0.03}, {0.5, 0.04}, {1, 0.02}}, 8, goods[(i+j)%4], true)
		}
	case fwwFOg:
		m.SetMat(MatSkin)
		for _, sx := range []float64{-1, 1} {
			for _, sy := range []float64{-1, 1} {
				b.tusk(f.P(sx*0.22, sy*0.17, 0), v3(-sx*0.15, -sy*0.1, 1), 0.48, 0.03)
			}
		}
		m.SetMat(MatBark)
		m.LatheAxis(f.P(-0.06, -0.18, 0.13), f.Y, 0.36, [][2]float64{{0, 0.07}, {1, 0.065}}, 10, b.wood, true)
		m.SetMat(MatCloth)
		m.Face(b.hide.Scale(0.9), f.P(-0.26, -0.21, 0.42), f.P(-0.26, 0.21, 0.42), f.P(0.18, 0.22, 0.5), f.P(0.3, 0.0, 0.47), f.P(0.18, -0.22, 0.5))
		m.SetMat(MatBark)
		b.pole(f.P(-0.2, -0.17, 0.4), f.P(-0.2, 0.17, 0.4), 0.014, b.woodD)
		m.SetMat(MatSkin)
		for j := 0; j < 3; j++ {
			p := f.P(-0.2, -0.12+0.12*float64(j), 0.39)
			m.Tube(p, p.Add(v3(0, 0, -0.06)), 0.004, 3, b.iron)
			m.Lathe(p.X, p.Y, p.Z-0.17, 0.11, [][2]float64{{0, 0.02}, {0.4, 0.045}, {1, 0.02}}, 7, hexc(0x9a3a2a).Scale(0.9+0.1*float64(j%2)), true)
		}
		b.skull(f.P(0.24, 0, 0.3), 0.04)
	default:
		m.SetMat(MatBark)
		for _, sx := range []float64{-1, 1} {
			for _, sy := range []float64{-1, 1} {
				b.pole(f.P(sx*0.2, sy*0.15, 0), f.P(sx*0.21, sy*0.16, 0.42+0.05*sx), 0.02, b.woodD)
			}
		}
		m.SetMat(MatPlank)
		b.bxF(f.At(0.05, 0, 0.16), 0.08, 0.15, 0.04, b.wood)
		m.SetMat(MatCloth)
		cols := []RGB{b.pc, b.hide, b.pc.Mix(b.hide, 0.5)}
		for k := 0; k < 3; k++ {
			y0 := -0.19 + 0.127*float64(k)
			m.Face(cols[(k+i)%3], f.P(-0.24, y0, 0.37), f.P(-0.24, y0+0.127, 0.37), f.P(0.25, y0+0.127, 0.47+0.01*float64(k%2)), f.P(0.25, y0, 0.47))
		}
		m.Face(b.hide.Scale(0.8), f.P(0.25, -0.19, 0.47), f.P(0.25, 0.19, 0.47), f.P(0.3, 0.12, 0.38), f.P(0.29, -0.02, 0.36), f.P(0.3, -0.16, 0.39))
		m.SetMat(MatMetal)
		for j := 0; j < 3; j++ {
			p := f.P(0.05, -0.1+0.1*float64(j), 0.2)
			m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z+0.01).Yaw(0.3*float64(j)), 0.05, 0.02, 0.006, 0.002, b.iron.Scale(1.2), b.iron.Scale(1.3))
		}
		b.skull(f.P(0.21, 0.16, 0.44), 0.03)
	}
	return true
}

func (b *fwwB) pwWallSeg3(fr Frame, hl, h float64, seed int, fort bool) {
	m := b.m
	n := int(math.Max(2, math.Round(hl*2/0.16)))
	switch b.fac {
	case fwwFLz:
		m.SetMat(MatCut)
		for _, d := range []float64{-1, 1} {
			for r := 0; r < 4; r++ {
				z := h * (0.15 + 0.17*float64(r))
				y := d * (0.22 - 0.07*z/h)
				m.Groove(fr.P(-hl, y, z), fr.P(hl, y, z), fr.Y.Mul(d).Add(v3(0, 0, 0.3)), 0.006, b.stoneD)
				for q := 0; q < n/2+1; q++ {
					x := -hl + (float64(q)+0.5*float64(r%2))*hl*4/float64(n+1)
					if x > hl {
						continue
					}
					m.Groove(fr.P(x, y, z), fr.P(x, y, z+h*0.17), fr.Y.Mul(d), 0.005, b.stoneD)
				}
			}
		}
		m.SetMat(MatLeaf)
		for q := 0; q < 3; q++ {
			x := -hl + hl*2*(float64(q)+0.3)/3
			m.Face(hexc(0x3a6a2a), fr.P(x, 0.205, h*0.7), fr.P(x+0.06, 0.205, h*0.6), fr.P(x+0.03, 0.21, h*0.2), fr.P(x-0.02, 0.21, h*0.35))
		}
		if fort || seed%2 == 1 {
			b.serpent(fr.P(0, 0.2, h*0.82), fr.Y, 0.05)
		}
	case fwwFSk:
		m.SetMat(MatPlank)
		for q := 0; q < n; q++ {
			x := -hl + hl*2*(float64(q)+0.5)/float64(n)
			c := b.wood.Scale(0.85 + 0.2*dtHash(q, seed))
			m.BevelBox(fr.At(x, 0.145, h*0.75).Roll(0.08*(dtHash(q, 3)-0.5)), 0.03, 0.008, h*0.17, 0.003, c, c)
			m.SetMat(MatMetal)
			m.Stud(fr.P(x, 0.155, h*0.85), fr.Y, 0.008, 0.005, b.iron)
			m.SetMat(MatPlank)
		}
		m.SetMat(MatMetal)
		b.pole(fr.P(-hl, 0.18, h*0.62), fr.P(hl, 0.18, h*0.58), 0.008, b.iron)
		if seed%2 == 1 {
			b.warpLamp(fr.P(hl*0.5, 0.25, 0), h*0.75)
		}
		b.skull(fr.P(-hl*0.5, 0.17, h*0.95), 0.035)
	case fwwFOg:
		m.SetMat(MatRock)
		for _, d := range []float64{-1, 1} {
			for q := 1; q < 3; q++ {
				x := -hl + hl*2*float64(q)/3
				m.Groove(fr.P(x, d*0.225, 0.02), fr.P(x+0.04, d*0.225, h*0.48), fr.Y.Mul(d), 0.01, b.stone.Scale(0.6))
			}
		}
		m.SetMat(MatCloth)
		for q := 0; q < 2; q++ {
			z := h * (0.62 + 0.25*float64(q))
			b.pole(fr.P(-hl, 0.05, z), fr.P(hl, 0.05, z+0.02), 0.012, fwwLeath)
		}
		m.SetMat(MatMetal)
		for q := 0; q < 2; q++ {
			x := -hl*0.5 + hl*float64(q)
			b.pole(fr.P(x, 0.08, h*0.8), fr.P(x, 0.1, h*0.62), 0.006, b.iron)
		}
		b.skull(fr.P(hl*0.3, 0.08, h*0.95), 0.045)
	default:
		m.SetMat(MatCloth)
		for _, z := range []float64{h * 0.35, h * 0.8} {
			b.pole(fr.P(-hl, 0.05, z), fr.P(hl, 0.05, z+0.01), 0.01, fwwLeath.Scale(0.7))
		}
		m.SetMat(MatPlank)
		b.bxF(fr.At(0, -0.13, h*0.6), hl, 0.07, 0.015, b.wood)
		for q := 0; q < 3; q++ {
			x := -hl + hl*2*(float64(q)+0.5)/3
			b.pole(fr.P(x, -0.18, h*0.6), fr.P(x, -0.06, h*0.38), 0.015, b.woodD)
		}
		m.SetMat(MatMetal)
		for q := 0; q < 4; q++ {
			x := -hl + hl*2*(float64(q)+0.5)/4
			m.Stud(fr.P(x, 0.07, h*0.45), fr.Y, 0.008, 0.005, b.iron)
		}
		if seed%2 == 1 {
			m.SetMat(MatPlank)
			m.LatheAxis(fr.P(-hl*0.3, 0.06, h*0.62), fr.Y, 0.02, [][2]float64{{0, 0.09}, {1, 0.085}}, 10, b.pc.Mix(b.wood, 0.4), true)
			m.SetMat(MatMetal)
			m.Stud(fr.P(-hl*0.3, 0.08, h*0.62), fr.Y, 0.025, 0.02, b.iron)
		}
		b.skull(fr.P(hl*0.4, 0.07, h+0.02), 0.04)
	}
}

func (b *fwwB) pwGate3(fr Frame, L, h float64) {
	m := b.m
	w := L/2 - 0.75
	dh := h * 0.72
	m.SetMat(ternMat(b.fac == fwwFLz, MatCut, MatPlank))
	m.BevelBox(fr.At(L/2, 0, 0.015), w+0.05, 0.16, 0.015, 0.005, b.stone.Scale(0.85), b.stone)
	if b.fac != fwwFSk {
		m.SetMat(MatMetal)
		for _, s := range []float64{-1, 1} {
			cx := L/2 + s*w/2
			for r := 0; r < 4; r++ {
				z := dh * (0.15 + 0.23*float64(r))
				for q := -1; q <= 1; q++ {
					m.Stud(fr.P(cx+float64(q)*w*0.28, 0.075, z), fr.Y, 0.012, 0.008, ternRGB(b.fac == fwwFLz, b.gold, b.iron.Scale(1.2)))
				}
			}
			if b.fac != fwwFLz {
				m.SetMat(MatPlank)
				m.BevelBox(FrameAlong(fr.P(cx-s*w*0.4, 0.075, dh*0.2), fr.P(cx+s*w*0.4, 0.075, dh*0.75), fr.Y.Mul(-1)).At(math.Hypot(w*0.8, dh*0.55)/2, 0, 0), math.Hypot(w*0.8, dh*0.55)/2, 0.02, 0.01, 0.004, b.woodD, b.woodD)
				m.SetMat(MatMetal)
			}
		}
	}
	switch b.fac {
	case fwwFGs:
		b.banner(fr.P(L/2-w-0.2, 0.3, 0), h*1.2, 0.25, b.icon())
	case fwwFOg:
		for _, s := range []float64{-1, 1} {
			b.skull(fr.P(L/2+s*w*0.7, 0.12, h*0.95), 0.06)
		}
	case fwwFLz:
		b.glyph(fr.P(L/2, 0.31, h*0.85), fr.Y, 0.12)
	case fwwFSk:
		b.bell(fr.P(L/2, 0.15, h*1.05), 0.08)
	}
}

var (
	raaWall  = hexc(0xb6bcc2)
	raaWallD = hexc(0x8c949c)
	raaRoof  = hexc(0x5e6c7c)
	raaYel   = hexc(0xe8c030)
)

var raaBld = map[BKind]func(m *Mesh, c *SFBCtx){}

func raaConYard(m *Mesh, c *SFBCtx) {
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.05*a
	pc := c.PC
	raaPad(m, c, 0.05, 0.05, s-0.05, s-0.05, 0.08)
	hccHazard(m, v3(s-0.15, 0.3, 0.081), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1), s-0.6, 0.08, 14, raaYel, raaBlack)
	f1 := raaBlock(m, 1.55, 2.2, 0.08, 0.08+0.75*g, 1.3, 1.55, raaWall, raaRoof)
	f2 := raaBlock(m, 1.2, 2.5, 0.08+0.75*g, 0.08+1.25*g, 0.85, 1.1, raaWall, raaRoof)
	_, _ = f1, f2
	for _, z := range []float64{0.45 * g, 1.05 * g} {
		xm := ternF(z > 0.8, 2.05, 2.85)
		m.SetMat(MatGlass)
		m.Face(raaGlass, v3(xm+0.004, 0.8, z), v3(xm+0.004, ternF(z > 0.8, 3.55, 3.7), z), v3(xm+0.004, ternF(z > 0.8, 3.55, 3.7), z+0.16), v3(xm+0.004, 0.8, z+0.16))
	}
	raaWinRow(m, Frame{v3(0, 3.75, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.4, 0.45*g, 0.22, 0.14, 8, 0.31, c.Age >= 2)
	m.Face(pc, v3(2.855, 0.7, 0.66*g), v3(2.855, 3.72, 0.66*g), v3(2.855, 3.72, 0.74*g), v3(2.855, 0.7, 0.74*g))
	m.Face(pc, v3(0.3, 3.755, 0.66*g), v3(2.8, 3.755, 0.66*g), v3(2.8, 3.755, 0.74*g), v3(0.3, 3.755, 0.74*g))
	raaDoor(m, Frame{v3(2.85, 1.0, 0.08), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0, 1.2, 0.55*g)
	rz := 0.08 + 1.25*g
	raaEagle(m, Frame{v3(1.2, 2.5, rz+0.004), v3(1, 0, 0), v3(0, 0, 1), v3(0, -1, 0)}, 0.4, raaBlue, raaWhite)
	raaVents(m, 0.6, 1.25, 0.08+0.75*g, 3, 0.25)
	raaDish(m, v3(1.8, 3.2, rz+0.12), v3(0.6, 0.3, 1), 0.28+0.04*a, raaWall)
	m.SetMat(MatMetal)
	m.Tube(v3(1.8, 3.2, rz), v3(1.8, 3.2, rz+0.12), 0.04, 6, raaGun)
	raaFlag(m, v3(0.5, 3.4, rz), 0.7+0.1*a, pc)
	cx, cy := 3.4, 0.55
	ch := 1.9 + 0.2*a
	hccLattice(m, v3(cx, cy, 0.08), v3(cx, cy, ch), 0.16, raaYel)
	m.SetMat(MatPaint)
	m.BevelBox(raaFr(cx, cy, ch+0.08), 0.12, 0.12, 0.08, 0.02, raaYel, raaYel)
	m.SetMat(MatGlass)
	m.BevelBox(raaFr(cx+0.1, cy, ch+0.08), 0.03, 0.09, 0.05, 0.01, raaGlass, raaGlass)
	hccLattice(m, v3(cx+0.3, cy, ch+0.18), v3(cx-1.9, cy+1.4, ch+0.18), 0.12, raaYel)
	m.SetMat(MatPaint)
	m.BevelBox(raaFr(cx+0.4, cy-0.06, ch+0.18), 0.12, 0.1, 0.1, 0.02, raaConcD, raaConcD)
	hp := v3(cx-1.2, cy+0.95, ch+0.12)
	m.SetMat(MatMetal)
	m.Tube(hp, hp.Add(v3(0, 0, -0.9)), 0.008, 4, raaBlack)
	m.BevelBox(raaFr(hp.X, hp.Y, hp.Z-0.95), 0.05, 0.03, 0.05, 0.01, raaGun, raaGun)
	m.GlowDot(hexc(0xff3020), v3(cx, cy, ch+0.2), 0.04)
}

func raaPowerPlant(m *Mesh, c *SFBCtx) {
	s := c.S
	a := float64(c.Age)
	raaPad(m, c, 0.04, 0.04, s-0.04, s-0.04, 0.06)
	raaBlock(m, 0.75, 1.0, 0.06, 0.62, 0.45, 0.6, raaWall, raaRoof)
	m.Face(c.PC, v3(1.205, 0.45, 0.42), v3(1.205, 1.55, 0.42), v3(1.205, 1.55, 0.5), v3(1.205, 0.45, 0.5))
	raaWinRow(m, Frame{v3(1.2, 0, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.55, 0.27, 0.14, 0.12, 4, 0.24, true)
	for i, q := range [][2]float64{{1.55, 0.45}, {1.55, 1.05}, {1.55, 1.62}} {
		h := 0.75 + 0.06*a + float64(i%2)*0.05
		m.SetMat(MatPaint)
		raaPrismN(m, q[0], q[1], 0.06, h, 0.27, 0.24, 8, raaWallD, raaRoof)
		raaPrismN(m, q[0], q[1], 0.06+h*0.55, 0.05, 0.28, 0.28, 8, c.PC, c.PC)
		m.SetMat(MatGrate)
		raaPrismN(m, q[0], q[1], 0.06+h, 0.02, 0.2, 0.2, 8, raaBlack, raaBlack)
		m.SetMat(MatMetal)
		m.Tube(v3(1.2, q[1]*0.6+0.4, 0.4), v3(q[0]-0.24, q[1], 0.4), 0.04, 6, raaSteel)
	}
	for _, y := range []float64{0.55, 1.45} {
		hccLattice(m, v3(0.45, y, 0.62), v3(0.45, y, 1.05+0.08*a), 0.08, raaGun)
		n0 := len(m.cur.F)
		m.BevelBox(raaFr(0.45, y, 1.08+0.08*a), 0.05, 0.05, 0.03, 0.01, c.Glow, c.Glow)
		raaGlowFrom(m, n0)
	}
	m.SetMat(MatMetal)
	m.Tube(v3(0.45, 0.55, 1.0+0.08*a), v3(0.45, 1.45, 1.0+0.08*a), 0.008, 4, raaBlack)
}

func raaBarracks(m *Mesh, c *SFBCtx) {
	s := c.S
	a := float64(c.Age)
	raaPad(m, c, 0.05, 0.05, s-0.05, s-0.05, 0.06)
	h := 0.85 + 0.08*a
	raaBlock(m, 1.3, 1.5, 0.06, 0.06+h, 0.95, 1.2, raaWall, raaRoof)
	raaRoofEdge(m, 0.35, 0.3, 2.25, 2.7, 0.06+h, raaWallD)
	raaVents(m, 0.7, 1.0, 0.06+h, 3, 0.3)
	wf := Frame{v3(2.25, 0, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	raaWinRow(m, Frame{wf.O, wf.X, wf.Y, wf.Z}, 0.45, 0.32, 0.18, 0.12, 6, 0.35, c.Age >= 1)
	raaWinRow(m, Frame{wf.O, wf.X, wf.Y, wf.Z}, 0.45, 0.66, 0.18, 0.12, 6, 0.35, c.Age >= 1)
	m.Face(c.PC, v3(2.256, 0.3, 0.48), v3(2.256, 2.7, 0.48), v3(2.256, 2.7, 0.52), v3(2.256, 0.3, 0.52))
	m.SetMat(MatPaint)
	m.BevelBox(raaFr(2.45, 1.5, 0.52), 0.22, 0.34, 0.03, 0.01, raaRoof, raaRoof)
	for _, d := range []float64{-1, 1} {
		raaPrismN(m, 2.6, 1.5+d*0.28, 0.06, 0.45, 0.04, 0.04, 6, raaWall, raaWall)
	}
	m.SetMat(MatFlat)
	m.Face(raaNavy, v3(2.256, 1.32, 0.06), v3(2.256, 1.68, 0.06), v3(2.256, 1.68, 0.42), v3(2.256, 1.32, 0.42))
	raaEagle(m, Frame{v3(2.258, 1.5, 0.72), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.13, raaBlue, raaWhite)
	raaFlag(m, v3(0.6, 2.4, 0.06+h), 0.9+0.1*a, c.PC)
	m.SetMat(MatCloth)
	for i := 0; i < 5; i++ {
		ang := float64(i) * 0.55
		x, y := 2.65+math.Cos(ang)*0.25, 0.45+math.Sin(ang)*0.25
		m.BevelBox(Frame{v3(x, y, 0.11), v3(-math.Sin(ang), math.Cos(ang), 0), v3(-math.Cos(ang), -math.Sin(ang), 0), v3(0, 0, 1)}, 0.08, 0.05, 0.05, 0.02, raaKhaki, raaKhaki.Scale(1.1))
	}
	if c.Age >= 1 {
		hccLattice(m, v3(0.4, 0.45, 0.06), v3(0.4, 0.45, 1.25), 0.14, raaGun)
		raaBlock(m, 0.4, 0.45, 1.25, 1.4, 0.14, 0.14, raaWallD, raaRoof)
		m.GlowDot(raaLamp, v3(0.55, 0.45, 1.35), 0.05)
	}
}

func raaRefinery(m *Mesh, c *SFBCtx) {
	s := c.S
	a := float64(c.Age)
	raaPad(m, c, 0.03, 0.03, s-0.03, s-0.03, 0.05)
	m.SetMat(MatFlat)
	m.Face(hexc(0x4a4c4e), v3(1.2, 0.15, 0.052), v3(1.95, 0.15, 0.052), v3(1.95, 1.1, 0.052), v3(1.2, 1.1, 0.052))
	hccHazard(m, v3(1.2, 0.15, 0.054), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1), 0.75, 0.06, 6, raaYel, raaBlack)
	raaBlock(m, 0.6, 0.9, 0.05, 0.75, 0.5, 0.75, raaWall, raaRoof)
	n0 := len(m.cur.F)
	m.SetMat(MatGlass)
	m.Face(hexc(0xffc040), v3(1.105, 0.35, 0.35), v3(1.105, 1.45, 0.35), v3(1.105, 1.45, 0.5), v3(1.105, 0.35, 0.5))
	raaGlowFrom(m, n0)
	m.Face(c.PC, v3(1.106, 0.2, 0.6), v3(1.106, 1.6, 0.6), v3(1.106, 1.6, 0.66), v3(1.106, 0.2, 0.66))
	for i, y := range []float64{1.3, 1.72} {
		h := 1.05 + 0.08*a + float64(i)*0.1
		m.SetMat(MatPaint)
		raaPrismN(m, 1.55, y, 0.05, h, 0.2, 0.18, 8, raaWallD, raaRoof)
		raaPrismN(m, 1.55, y, 0.05+h*0.7, 0.05, 0.205, 0.2, 8, c.PC, c.PC)
	}
	m.SetMat(MatMetal)
	f := FrameAlong(v3(1.6, 0.6, 0.1), v3(0.9, 0.6, 0.85), v3(0, 0, 1))
	m.BevelBox(Frame{lerp3(f.O, v3(0.9, 0.6, 0.85), 0.5), f.X, f.Y, f.Z}, 0.52, 0.1, 0.03, 0.01, raaSteel, raaGun)
	raaVents(m, 0.35, 0.4, 0.75, 2, 0.3)
	raaFlag(m, v3(0.2, 1.7, 0.75), 0.55, c.PC)
}

func raaWarFactory(m *Mesh, c *SFBCtx) {
	s := c.S
	a := float64(c.Age)
	raaPad(m, c, 0.04, 0.04, s-0.04, s-0.04, 0.06)
	h := 0.95 + 0.06*a
	raaBlock(m, 1.35, 1.5, 0.06, 0.06+h, 1.1, 1.3, raaWall, raaRoof)
	m.SetMat(MatPaint)
	m.Extrude(Frame{v3(0, 0, 0), v3(0, 1, 0), v3(1, 0, 0).Mul(-1), v3(0, 0, 1)}, [][2]float64{{0.25, 0.06 + h}, {2.75, 0.06 + h}, {2.55, 0.36 + h}, {0.45, 0.36 + h}}, -2.4, -0.3, 0.02, raaRoof, raaRoof.Scale(1.08))
	for i := 0; i < 4; i++ {
		y := 0.55 + float64(i)*0.55
		m.SetMat(MatGlass)
		m.Face(raaGlass, v3(0.55, y, 0.37+h), v3(2.25, y, 0.37+h), v3(2.25, y+0.18, 0.37+h), v3(0.55, y+0.18, 0.37+h))
	}
	raaDoor(m, Frame{v3(2.45, 0.6, 0.06), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0, 1.8, 0.72*h)
	m.Face(c.PC, v3(2.455, 0.25, 0.08+0.8*h), v3(2.455, 2.75, 0.08+0.8*h), v3(2.455, 2.75, 0.08+0.88*h), v3(2.455, 0.25, 0.08+0.88*h))
	raaEagle(m, Frame{v3(1.35, 2.805, 0.6*h), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.22, raaBlue, raaWhite)
	for _, y := range []float64{0.3, 2.7} {
		m.SetMat(MatMetal)
		hccLattice(m, v3(2.85, y, 0.06), v3(2.85, y, 1.1+0.05*a), 0.1, raaYel)
	}
	hccLattice(m, v3(2.85, 0.3, 1.15+0.05*a), v3(2.85, 2.7, 1.15+0.05*a), 0.1, raaYel)
	raaVents(m, 0.45, 2.55, 0.06+h, 2, 0.3)
	if c.Age >= 2 {
		m.GlowDot(hexc(0xffb030), v3(2.47, 0.45, 0.9*h), 0.05)
		m.GlowDot(hexc(0xffb030), v3(2.47, 2.55, 0.9*h), 0.05)
	}
}

func raaAirCommand(m *Mesh, c *SFBCtx) {
	s := c.S
	a := float64(c.Age)
	raaPad(m, c, 0.04, 0.04, s-0.04, s-0.04, 0.06)
	raaBlock(m, 0.85, 2.0, 0.06, 0.8, 0.65, 1.7, raaWall, raaRoof)
	raaWinRow(m, Frame{v3(1.5, 0, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.5, 0.48, 0.2, 0.14, 9, 0.34, c.Age >= 1)
	m.Face(c.PC, v3(1.505, 0.35, 0.62), v3(1.505, 3.65, 0.62), v3(1.505, 3.65, 0.68), v3(1.505, 0.35, 0.68))
	m.SetMat(MatPaint)
	raaPrismN(m, 0.55, 0.65, 0.8, 0.55+0.1*a, 0.2, 0.17, 8, raaWall, raaWall)
	m.SetMat(MatGlass)
	tz := 1.35 + 0.1*a
	raaPrismN(m, 0.55, 0.65, tz, 0.16, 0.24, 0.28, 8, raaGlass, raaRoof)
	m.SetMat(MatPaint)
	raaPrismN(m, 0.55, 0.65, tz+0.16, 0.04, 0.3, 0.26, 8, raaRoof, raaRoof)
	m.SetMat(MatMetal)
	m.Tube(v3(0.85, 2.4, 0.8), v3(0.85, 2.4, 1.05), 0.05, 6, raaGun)
	raaDish(m, v3(0.85, 2.4, 1.1), v3(math.Cos(a*0.7), math.Sin(a*0.7), 0.8), 0.45, raaWall)
	for i := 0; i < 4; i++ {
		px, py := 2.25+float64(i/2)*0.95, 1.0+float64(i%2)*2.0
		if i/2 == 1 {
			px = 3.25
		}
		m.SetMat(MatPaint)
		raaPrismN(m, px, py, 0.06, 0.05, 0.46, 0.44, 8, raaRoof.Scale(0.8), hexc(0x3c444c))
		m.SetMat(MatFlat)
		z := 0.112
		m.Face(raaWhite, v3(px-0.18, py-0.14, z), v3(px+0.18, py-0.14, z), v3(px+0.18, py-0.08, z), v3(px-0.18, py-0.08, z))
		m.Face(raaWhite, v3(px-0.18, py+0.08, z), v3(px+0.18, py+0.08, z), v3(px+0.18, py+0.14, z), v3(px-0.18, py+0.14, z))
		m.Face(raaWhite, v3(px-0.03, py-0.14, z+0.001), v3(px+0.03, py-0.14, z+0.001), v3(px+0.03, py+0.14, z+0.001), v3(px-0.03, py+0.14, z+0.001))
		m.Face(c.PC, v3(px-0.4, py+0.36, z), v3(px+0.4, py+0.36, z), v3(px+0.4, py+0.4, z), v3(px-0.4, py+0.4, z))
		m.GlowDot(raaLamp, v3(px+0.4, py, 0.13), 0.035)
	}
	raaFlag(m, v3(0.3, 3.6, 0.8), 0.6, c.PC)
}

func raaShipyard(m *Mesh, c *SFBCtx) {
	s := c.S
	a := float64(c.Age)
	m.SetMat(MatFerro)
	m.BevelBox(raaFr(0.35, s/2, 0.08), 0.32, s/2-0.05, 0.12, 0.03, raaConcD, raaConc)
	for _, y := range []float64{0.32, s - 0.32} {
		m.BevelBox(raaFr(s/2+0.2, y, 0.08), s/2-0.25, 0.27, 0.12, 0.03, raaConcD, raaConc)
		hccHazard(m, v3(0.7, y-0.27, 0.201), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1), s-0.8, 0.05, 10, raaYel, raaBlack)
		for _, x := range []float64{1.2, 2.0, 2.8} {
			m.SetMat(MatMetal)
			raaPrismN(m, x, y, 0.2, 0.08, 0.04, 0.035, 6, raaGun, raaGun)
		}
	}
	raaBlock(m, 0.35, 0.5, 0.2, 0.85+0.06*a, 0.25, 0.3, raaWall, raaRoof)
	raaWinRow(m, Frame{v3(0.6, 0, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.28, 0.65, 0.12, 0.1, 3, 0.16, true)
	m.Face(c.PC, v3(0.605, 0.22, 0.45), v3(0.605, 0.78, 0.45), v3(0.605, 0.78, 0.5), v3(0.605, 0.22, 0.5))
	gx := 1.7 + 0.15*math.Sin(a)
	for _, y := range []float64{0.32, s - 0.32} {
		hccLattice(m, v3(gx, y, 0.2), v3(gx, y, 1.2), 0.12, raaYel)
	}
	hccLattice(m, v3(gx, 0.32, 1.25), v3(gx, s-0.32, 1.25), 0.14, raaYel)
	m.SetMat(MatPaint)
	m.BevelBox(raaFr(gx, s/2, 1.16), 0.1, 0.14, 0.08, 0.02, raaYel, raaYel)
	m.SetMat(MatMetal)
	m.Tube(v3(gx, s/2, 1.08), v3(gx, s/2, 0.5), 0.008, 4, raaBlack)
	raaFlag(m, v3(0.2, s-0.2, 0.2), 0.7, c.PC)
	raaEagle(m, Frame{v3(0.35, 0.5, 0.86+0.06*a), v3(1, 0, 0), v3(0, 0, 1), v3(0, -1, 0)}, 0.18, raaBlue, raaWhite)
}

func raaServiceDepot(m *Mesh, c *SFBCtx) {
	s := c.S
	a := float64(c.Age)
	raaPad(m, c, 0.05, 0.05, s-0.05, s-0.05, 0.06)
	m.SetMat(MatPaint)
	raaPrismN(m, s/2, s/2, 0.06, 0.1, 1.25, 1.22, 8, raaRoof.Scale(0.85), hexc(0x464c54))
	for i := 0; i < 8; i++ {
		an := float64(i)*math.Pi/4 + math.Pi/8
		m.GlowDot(raaLamp, v3(s/2+math.Cos(an)*1.2, s/2+math.Sin(an)*1.2, 0.17), 0.035)
	}
	hccHazard(m, v3(0.45, 0.6, 0.162), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1), 2.1, 0.06, 12, raaYel, raaBlack)
	m.SetMat(MatPaint)
	raaPrismN(m, s/2, s/2, 0.16, 1.0+0.05*a, 0.12, 0.1, 8, raaWallD, raaWallD)
	top := v3(s/2, s/2, 1.16+0.05*a)
	raaPrismN(m, top.X, top.Y, top.Z, 0.12, 0.22, 0.18, 8, raaYel, raaYel)
	for i := 0; i < 4; i++ {
		an := float64(i)*math.Pi/2 + 0.3*a
		tip := top.Add(v3(math.Cos(an)*0.8, math.Sin(an)*0.8, -0.25))
		m.HDLimb(top.Add(v3(0, 0, 0.06)), tip, v3(0, 0, 1), 0.1, 0.08, 0.08, 0.07, 0.06, 0.06, 0.02, raaYel)
		m.SetMat(MatMetal)
		m.Tube(tip, tip.Add(v3(0, 0, -0.3)), 0.025, 6, raaGun)
		n0 := len(m.cur.F)
		m.BevelBox(raaFr(tip.X, tip.Y, tip.Z-0.33), 0.03, 0.03, 0.03, 0.01, hexc(0x80d0ff), hexc(0x80d0ff))
		raaGlowFrom(m, n0)
	}
	raaBlock(m, 0.45, s-0.45, 0.06, 0.5, 0.3, 0.3, raaWall, raaRoof)
	m.Face(c.PC, v3(0.755, s-0.7, 0.35), v3(0.755, s-0.2, 0.35), v3(0.755, s-0.2, 0.4), v3(0.755, s-0.7, 0.4))
}

func raaBattleLab(m *Mesh, c *SFBCtx) {
	s := c.S
	a := float64(c.Age)
	raaPad(m, c, 0.05, 0.05, s-0.05, s-0.05, 0.06)
	raaBlock(m, s/2, s/2, 0.06, 0.6, 1.2, 1.2, raaWall, raaRoof)
	raaRoofEdge(m, 0.3, 0.3, s-0.3, s-0.3, 0.6, raaWallD)
	for _, d := range []float64{0, 1} {
		f := Frame{v3(s-0.3, 0, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
		if d == 1 {
			f = Frame{v3(0, s-0.3, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
		}
		raaWinRow(m, f, 0.5, 0.34, 0.2, 0.14, 6, 0.34, true)
		m.Face(c.PC, f.P(0.4, 0.004, 0.48), f.P(2.6, 0.004, 0.48), f.P(2.6, 0.004, 0.53), f.P(0.4, 0.004, 0.53))
	}
	base := v3(s/2-0.1, s/2-0.1, 0.6)
	m.SetMat(MatPaint)
	raaPrismN(m, base.X, base.Y, base.Z, 0.08, 0.95, 0.92, 8, raaWallD, raaWallD)
	m.SetMat(MatGlass)
	dome := [][2]float64{{0, 0.9}, {0.3, 0.84}, {0.62, 0.62}, {0.86, 0.32}, {1, 0.0}}
	n0 := len(m.cur.F)
	m.LatheAxis(base.Add(v3(0, 0, 0.08)), v3(0, 0, 1), 0.75+0.05*a, dome, 8, hexc(0x5a8ab8), true)
	if c.Age >= 2 {
		raaGlowFrom(m, n0)
		raaAlphaFrom(m, n0, 0.9)
	}
	m.SetMat(MatMetal)
	for i := 0; i < 8; i++ {
		an := float64(i) * math.Pi / 4
		var pts []V3
		for _, q := range dome {
			r := q[1] + 0.01
			pts = append(pts, base.Add(v3(math.Cos(an)*r, math.Sin(an)*r, 0.08+q[0]*(0.75+0.05*a))))
		}
		m.TubePath(pts, 0.018, 0.018, 4, raaGun)
	}
	m.SetMat(MatPaint)
	raaPrismN(m, s-0.5, 0.5, 0.6, 0.6+0.15*a, 0.15, 0.12, 6, raaWall, raaRoof)
	n1 := len(m.cur.F)
	raaPrismN(m, s-0.5, 0.5, 1.22+0.15*a, 0.1, 0.1, 0.0, 6, c.Glow, c.Glow)
	raaGlowFrom(m, n1)
	m.SetMat(MatMetal)
	m.Tube(v3(0.5, s-0.5, 0.6), v3(0.5, s-0.5, 1.4+0.1*a), 0.012, 4, raaBlack)
	m.GlowDot(hexc(0xff3020), v3(0.5, s-0.5, 1.42+0.1*a), 0.04)
}

func raaSpySat(m *Mesh, c *SFBCtx) {
	s := c.S
	a := float64(c.Age)
	raaPad(m, c, 0.05, 0.05, s-0.05, s-0.05, 0.06)
	raaBlock(m, s/2, s/2+0.3, 0.06, 0.5, 1.1, 0.8, raaWall, raaRoof)
	raaWinRow(m, Frame{v3(s/2+1.1, 0, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.8, 0.3, 0.18, 0.12, 5, 0.3, true)
	m.Face(c.PC, v3(s/2+1.105, 0.75, 0.42), v3(s/2+1.105, 2.3, 0.42), v3(s/2+1.105, 2.3, 0.46), v3(s/2+1.105, 0.75, 0.46))
	m.SetMat(MatPaint)
	raaPrismN(m, s/2, s/2+0.2, 0.5, 0.25, 0.4, 0.32, 8, raaWallD, raaRoof)
	m.SetMat(MatMetal)
	m.Tube(v3(s/2, s/2+0.2, 0.75), v3(s/2, s/2+0.2, 1.0), 0.08, 6, raaGun)
	ax := v3(0.5*math.Cos(a), 0.5*math.Sin(a)+0.2, 1).Norm()
	raaDish(m, v3(s/2, s/2+0.2, 1.05), ax, 0.95, raaWall)
	m.SetMat(MatPaint)
	raaPrismN(m, 0.5, 0.45, 0.06, 1.0, 0.1, 0.06, 6, raaWallD, raaWallD)
	m.GlowDot(c.Glow, v3(0.5, 0.45, 1.08), 0.05)
}

func raaPurifier(m *Mesh, c *SFBCtx) {
	s := c.S
	a := float64(c.Age)
	raaPad(m, c, 0.04, 0.04, s-0.04, s-0.04, 0.05)
	raaBlock(m, 0.55, 1.4, 0.05, 0.45, 0.4, 0.45, raaWall, raaRoof)
	m.Face(c.PC, v3(0.955, 1.0, 0.32), v3(0.955, 1.8, 0.32), v3(0.955, 1.8, 0.37), v3(0.955, 1.0, 0.37))
	h := 1.15 + 0.1*a
	m.SetMat(MatPaint)
	raaPrismN(m, 1.25, 0.8, 0.05, h, 0.42, 0.32, 8, raaWallD, raaRoof)
	n0 := len(m.cur.F)
	for i := 0; i < 3; i++ {
		raaRingZ(m, 1.25, 0.8, 0.3+float64(i)*0.3, 0.38-float64(i)*0.03, 0.44-float64(i)*0.03, 0.05, 8, hexc(0xffc040))
	}
	raaGlowFrom(m, n0)
	m.SetMat(MatMetal)
	m.Tube(v3(0.95, 1.2, 0.3), v3(1.0, 0.9, 0.3), 0.06, 6, raaSteel)
	m.Tube(v3(1.25, 0.8, 0.05+h), v3(1.25, 0.8, 0.25+h), 0.05, 6, raaGun)
}

func raaSupplyDepot(m *Mesh, c *SFBCtx) {
	s := c.S
	raaPad(m, c, 0.04, 0.04, s-0.04, s-0.04, 0.05)
	m.SetMat(MatPaint)
	prof := [][2]float64{{0.15, 0.05}, {1.25, 0.05}, {1.25, 0.4}, {1.1, 0.68}, {0.7, 0.8}, {0.3, 0.68}, {0.15, 0.4}}
	m.Extrude(Frame{v3(0, 0, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, prof, 0.25, 1.75, 0.02, raaRoof, raaWall)
	m.SetMat(MatFlat)
	m.Face(raaNavy, v3(1.252, 0.6, 0.05), v3(1.252, 1.4, 0.05), v3(1.252, 1.4, 0.4), v3(1.252, 0.6, 0.4))
	m.Face(c.PC, v3(1.253, 0.3, 0.42), v3(1.253, 1.7, 0.42), v3(1.253, 1.7, 0.47), v3(1.253, 0.3, 0.47))
	for i, q := range [][3]float64{{1.55, 0.4, 0}, {1.55, 0.75, 0}, {1.75, 0.55, 0}, {1.6, 0.58, 1}} {
		f := raaFr(q[0], q[1], 0.05+0.1+q[2]*0.2)
		col := raaTernC(i%2 == 0, hexc(0x6a7a4a), hexc(0x8a6a3a))
		m.SetMat(MatPaint)
		m.BevelBox(f, 0.1, 0.1, 0.1, 0.012, col, col.Scale(1.1))
	}
	raaFlag(m, v3(0.2, 1.85, 0.05), 0.6, c.PC)
}

func raaFarm(m *Mesh, c *SFBCtx) {
	s := c.S
	m.SetMat(MatGround)
	m.Box(0.05, 0.05, 0, s-0.05, s-0.05, 0.03, hexc(0x6a5034), hexc(0x7a5e3a))
	m.SetMat(MatLeaf)
	for i := 0; i < 6; i++ {
		y := 0.25 + float64(i)*0.36
		m.BevelBox(raaFr(1.1, y, 0.07), 0.9, 0.08, 0.04, 0.02, hexc(0x5a8a32), hexc(0x78a840))
	}
	m.SetMat(MatPlank)
	m.Extrude(Frame{v3(0, 0, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{0.4, 0.03}, {1.4, 0.03}, {1.4, 0.45}, {0.9, 0.75}, {0.4, 0.45}}, -2.9, -2.25, 0.01, hexc(0xa03a2a), hexc(0xa83e2c))
	m.SetMat(MatPaint)
	m.Extrude(Frame{v3(0, 0, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{0.36, 0.43}, {0.9, 0.77}, {1.44, 0.43}, {1.44, 0.48}, {0.9, 0.82}, {0.36, 0.48}}, -2.92, -2.23, 0.005, hexc(0x4a4a4a), hexc(0x5a5a5a))
	m.SetMat(MatFlat)
	m.Face(hexc(0xe8e0d0), v3(2.903, 0.75, 0.03), v3(2.903, 1.05, 0.03), v3(2.903, 1.05, 0.35), v3(2.903, 0.75, 0.35))
	m.SetMat(MatMetal)
	raaPrismN(m, 2.55, 2.4, 0.03, 0.95, 0.22, 0.22, 8, hexc(0xb8bcc0), hexc(0xb8bcc0))
	raaPrismN(m, 2.55, 2.4, 0.98, 0.12, 0.22, 0.04, 8, hexc(0x9aa0a6), hexc(0x9aa0a6))
	raaFlag(m, v3(2.85, 1.7, 0.03), 0.5, c.PC)
}

func raaPen(m *Mesh, c *SFBCtx) {
	s := c.S
	m.SetMat(MatGround)
	m.Box(0.05, 0.05, 0, s-0.05, s-0.05, 0.02, hexc(0x7a6a48), hexc(0x8a7a50))
	m.SetMat(MatPlank)
	wood := hexc(0xe0dcd0)
	n := 6
	for side := 0; side < 4; side++ {
		for i := 0; i <= n; i++ {
			t := 0.15 + (s-0.3)*float64(i)/float64(n)
			x, y := t, 0.15
			switch side {
			case 1:
				x, y = s-0.15, t
			case 2:
				x, y = t, s-0.15
			case 3:
				x, y = 0.15, t
			}
			m.BevelBox(raaFr(x, y, 0.2), 0.03, 0.03, 0.2, 0.008, wood, wood)
		}
		for _, z := range []float64{0.18, 0.32} {
			a0, a1 := v3(0.15, 0.15, z), v3(s-0.15, 0.15, z)
			switch side {
			case 1:
				a0, a1 = v3(s-0.15, 0.15, z), v3(s-0.15, s-0.15, z)
			case 2:
				a0, a1 = v3(0.15, s-0.15, z), v3(s-0.15, s-0.15, z)
			case 3:
				a0, a1 = v3(0.15, 0.15, z), v3(0.15, s-0.15, z)
			}
			if side == 0 && z < 0.2 {
				continue
			}
			f := FrameAlong(a0, a1, v3(0, 0, 1))
			m.BevelBox(Frame{lerp3(a0, a1, 0.5), f.X, f.Y, f.Z}, a1.Sub(a0).Len()/2, 0.015, 0.025, 0.006, wood, wood)
		}
	}
	m.SetMat(MatPlank)
	m.BevelBox(raaFr(1.5, 0.5, 0.1), 0.4, 0.1, 0.08, 0.02, hexc(0x7a5a3a), hexc(0x8a6a4a))
	m.Extrude(Frame{v3(0, 0, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{1.9, 0.02}, {2.7, 0.02}, {2.7, 0.42}, {2.3, 0.6}, {1.9, 0.42}}, -2.75, -2.15, 0.01, hexc(0xa03a2a), hexc(0xa83e2c))
	raaFlag(m, v3(0.3, 2.7, 0.02), 0.6, c.PC)
}
