package main

import "math"

func publicHall(m *Mesh, p publicArtProfile, x, y, base, rad, h float64, body, roof, trim RGB) {
	n := 5 + p.pattern%4
	switch p.culture {
	case publicHive:
		m.Frustum(x, y, base, .56*h, rad, rad*.79, n, body)
		m.Frustum(x, y, base+.56*h, .33*h, rad*.79, rad*.37, n, roof)
		for i := 0; i < n; i++ {
			a := publicCircle(i, n, rad*.95, base)
			b := publicCircle(i, n, rad*.42, base+h*.85)
			publicBeam(m, v3(x+a.X, y+a.Y, a.Z), v3(x+b.X, y+b.Y, b.Z), rad*.11, rad*.055, trim)
		}
		m.Cone(x, y, base+.89*h, h*.35, rad*.24, n, body)
	case publicVampire:
		m.Box(x-rad*.8, y-rad*.64, base, x+rad*.8, y+rad*.64, base+h*.62, body, roof)
		m.GableX(x-rad*.84, y-rad*.69, x+rad*.84, y+rad*.69, base+h*.62, .31*h, .04, roof, body)
		for _, side := range []float64{-1, 1} {
			xx := x + rad*.69*side
			yy := y + rad*.56
			m.Frustum(xx, yy, base, .83*h, .19*rad, .15*rad, 6, body)
			m.Cone(xx, yy, base+.83*h, .35*h, .19*rad, 6, roof)
			for _, k := range []float64{-.29, .29} {
				wy := y + k*rad
				m.Box(xx+.13*rad, wy-.049*rad, base+.24*h, xx+.15*rad, wy+.049*rad, base+.56*h, trim, trim)
			}
		}
	case publicSpire:
		m.Frustum(x, y, base, h*.70, rad*.83, rad*.62, n, body)
		m.Cone(x, y, base+h*.70, h*.64, rad*.69, n, roof)
		for i := 0; i < 4; i++ {
			a := publicCircle(i, 4, rad, base)
			b := publicCircle(i, 4, rad*.56, base+h*.64)
			publicBeam(m, v3(x+a.X, y+a.Y, a.Z), v3(x+b.X, y+b.Y, b.Z), rad*.15, rad*.074, trim)
		}
	case publicCourt:
		m.Frustum(x, y, base, .48*h, .77*rad, .63*rad, 8, body)
		m.Frustum(x, y, base+.48*h, .10*h, .79*rad, .78*rad, 8, trim)
		m.Frustum(x, y, base+.58*h, .35*h, .52*rad, .41*rad, 8, roof)
		m.Frustum(x, y, base+.93*h, .28*h, .34*rad, .16*rad, 6, body)
		for i := 0; i < 3; i++ {
			a := publicCircle(i, 3, rad*.82, 0)
			m.Frustum(x+a.X, y+a.Y, base, .49*h, rad*.12, rad*.10, 6, body)
			publicBeam(m, v3(x+a.X, y+a.Y, base+.46*h), v3(x+a.X*.44, y+a.Y*.44, base+.58*h), .044*rad, .04*rad, trim)
		}
	case publicCanopy:
		m.Frustum(x, y, base, h*.35, rad*.37, rad*.28, n, body)
		for i := 0; i < 3; i++ {
			a := publicCircle(i, 3, rad*.78, base)
			b := publicCircle(i, 3, rad*.52, base+h*.44)
			publicBeam(m, v3(x+a.X, y+a.Y, a.Z), v3(x+b.X, y+b.Y, b.Z), rad*.10, rad*.044, trim)
		}
		m.Frustum(x, y, base+h*.34, .14*h, rad*.61, rad, n, trim)
		m.Frustum(x, y, base+h*.48, .25*h, rad, rad*.74, n, body)
		m.Frustum(x, y, base+h*.73, .17*h, rad*.89, rad*.33, n, roof)
		m.Cone(x, y, base+h*.9, .32*h, rad*.21, n, trim)
	case publicGarden:
		tiers := 1
		if h > .9 {
			tiers = 2
		}
		publicKakarukuHall(m, x, y, base, rad, h, body, roof, trim, tiers)
	case publicSteppe:
		publicSeonhwanHall(m, x, y, base, rad, h, body, roof, trim)
	case publicMeso:
		publicMesoHall(m, x, y, base, rad, h, body, roof, trim)
	case publicJoseon:
		m.Box(x-rad*.87, y-rad*.73, base, x+rad*.87, y+rad*.73, base+h*.68, body, body)
		for _, s := range []float64{-.8, .8} {
			m.Box(x+rad*s-.036, y-rad*.76, base, x+rad*s+.036, y-rad*.69, base+h*.69, trim, trim)
		}
		for _, dy := range []float64{-.36, 0, .36} {
			m.Box(x+.867*rad, y+(dy-.092)*rad, base+.21*h, x+.879*rad, y+(dy+.092)*rad, base+.46*h, trim.Scale(.62), trim)
		}
		if p.culture == publicSteppe {
			for _, side := range []float64{-1, 1} {
				xx := x + side*.68*rad
				m.Cone(xx, y+.61*rad, base+.65*h, .27*h, .13*rad, 6, trim)
			}
			m.Hip(x-rad*.90, y-rad*.83, x+rad*.9, y+rad*.83, base+h*.65, .45*h, .06, .32, roof)
		} else {
			m.CurvedHip(x-rad*.89, y-rad*.81, x+rad*.89, y+rad*.81, base+h*.65, .35*h, .07, roof)
		}
	case publicMachine, publicOutpost:
		m.Box(x-rad, y-rad*.74, base, x+rad, y+rad*.74, base+h*.57, body, roof)
		m.Box(x-rad*.95, y-rad*.79, base+h*.53, x+rad*.95, y+rad*.79, base+h*.66, trim, roof)
		for i := 0; i < 2+p.pattern%3; i++ {
			a := float64(i)*.30 - .38
			m.Box(x+a*rad, y-rad*.41, base+h*.65, x+(a+.18)*rad, y+rad*.38, base+h*.79, body, roof)
		}
		for _, dy := range []float64{-.45, 0, .45} {
			m.Box(x+.993*rad, y+(dy-.11)*rad, base+.25*h, x+1.005*rad, y+(dy+.11)*rad, base+.44*h, trim.Scale(.58), trim)
		}
		if p.culture == publicMachine {
			m.Cylinder(x-rad*.42, y+.30*rad, base+h*.72, h*.32, rad*.12, 7, trim)
		}
	case publicTundra:
		snow := hexc(0xeef2f4)
		m.Frustum(x, y, base, h*.18, rad*.95, rad*.92, 9, body)
		m.Cone(x, y, base+h*.18, h*.62, rad*.92, 9, roof.Mix(snow, .55))
		m.Cone(x, y, base+h*.50, h*.30, rad*.40, 9, snow)
		for i := 0; i < 5; i++ {
			a := publicCircle(i, 5, rad*.2, 0)
			publicBeam(m, v3(x+a.X, y+a.Y, base+h*.72), v3(x+a.X*2.2, y+a.Y*2.2, base+h*1.02), rad*.035, rad*.025, trim)
		}
		m.Box(x+rad*.82, y-rad*.16, base, x+rad*1.02, y+rad*.16, base+h*.22, body.Scale(.7), roof)
	case publicKiln:
		m.Frustum(x, y, base, h*.50, rad*.81, rad, n, body)
		m.Frustum(x, y, base+h*.50, h*.28, rad, rad*.61, n, roof)
		m.Frustum(x, y, base+h*.76, h*.27, rad*.40, rad*.26, n, body)
		m.Frustum(x, y, base+h, h*.05, rad*.34, rad*.34, n, trim)
	case publicArcade:
		for i := 0; i < 6; i++ {
			a := publicCircle(i, 6, rad*.73, base)
			m.Cylinder(x+a.X, y+a.Y, base, h*.5, rad*.12, 7, body)
		}
		m.Frustum(x, y, base+h*.49, h*.22, rad, rad*.94, 8, body)
		m.Frustum(x, y, base+h*.71, h*.14, rad*.98, rad*.83, 8, trim)
		m.Cone(x, y, base+h*.85, h*.35, rad*.77, 8, roof)
	default:
		m.Box(x-rad, y-rad*.78, base, x+rad, y+rad*.78, base+h*.49, body, roof)
		m.Box(x-rad*.76, y-rad*.59, base+h*.49, x+rad*.76, y+rad*.59, base+h*.79, body, trim)
		m.Hip(x-rad*.74, y-rad*.59, x+rad*.74, y+rad*.59, base+h*.79, h*.24, .045, .64, roof)
	}
}

func publicSettlement(m *Mesh, k BKind, c *SFBCtx) {
	m.ZBuf = true
	p := publicStyle(c.F)
	s := c.S
	if s <= 0 {
		s = 1
	}
	body := c.Main.Mix(hexc(0xa59985), .36)
	roof := c.Sec.Mix(hexc(0x5e6664), .40)
	trim := c.PC.Mix(c.Acc, .50)
	h := .65 + .10*float64(c.Age) + .03*float64(p.pattern%5)
	pattern := p.pattern + c.Variant
	m.Box(.06, .06, 0, s-.06, s-.06, .07, c.Dark, body.Scale(.65))
	hall := func(x, y, r, height float64) { publicHall(m, p, x*s, y*s, .075, r*s, height*h, body, roof, trim) }
	switch k {
	case BFarm, BPasture, BFishTrap:
		for i := 0; i < 5; i++ {
			y := s * (.18 + .16*float64(i))
			row := hexc(0x568057)
			if k == BFishTrap {
				row = hexc(0x72785c)
			}
			m.Box(.14*s, y, .07, .86*s, y+.06*s, .13, c.Dark, row)
		}
		if k == BPasture || k == BFishTrap {
			for _, y := range []float64{.14, .88} {
				publicBeam(m, v3(.11*s, y*s, .23), v3(.88*s, y*s, .23), .025, .025, roof)
			}
		}
		if k == BFarm {
			hall(.19, .74, .12, .43)
		}
	case BDock:
		hall(.24, .48, .19, .77)
		for _, y := range []float64{.24, .69} {
			m.Box(.30*s, y*s, .10, .94*s, (y+.12)*s, .26, roof, body)
		}
		publicBeam(m, v3(.44*s, .22*s, .16), v3(.44*s, .22*s, .79*h), .045, .04, trim)
	case BTower, BBombard, BDefInf, BDefVeh, BDefAir:
		hall(.5, .5, .32, .95)
		z := 1.30 * h
		m.Frustum(s*.50, s*.50, .68*h, .62*h, .21*s, .14*s, 7, body)
		m.Cylinder(.50*s, .50*s, z, .13, .21*s, 8, roof)
		if k == BTower {
			m.Cone(.5*s, .5*s, z+.13, .30*h, .23*s, 7, trim)
		} else {
			for i := 0; i < 1+(int(k)%3); i++ {
				y := s * (.46 + .06*float64(i))
				publicBeam(m, v3(.48*s, y, z+.13), v3(.90*s, y, z+.20+.06*float64(i)), .05, .027, roof)
			}
		}
	case BTownCenter, BCastle, BKrepost, BWonder:
		hall(.5, .50, .28, 1.55)
		arms := 3 + p.pattern%3
		if k == BWonder {
			arms++
		}
		for i := 0; i < arms; i++ {
			a := 2*math.Pi*float64(i)/float64(arms) + float64(pattern%6)*.18
			x, y := .5+.34*math.Cos(a), .5+.34*math.Sin(a)
			publicBeam(m, v3(.5*s, .50*s, .35*h), v3(x*s, y*s, .35*h), .08*s, .065*s, body)
			hall(x, y, .105, .68+.16*float64(i%2))
		}
		if k == BWonder {
			m.Torus(v3(.5*s, .5*s, 1.59*h), v3(0, 0, 1), .20*s, .032, 15, 5, trim)
		}
	case BPowerGen, BShieldGen, BRANuclear, BRAVacuum, BTech:
		hall(.46, .53, .27, 1.)
		for i := 0; i < 2+int(k)%3; i++ {
			a := publicCircle(i, 2+int(k)%3, .33*s, 0)
			x, y := .5*s+a.X, .5*s+a.Y
			m.Frustum(x, y, .08, .57*h, .11*s, .075*s, 7, body)
			m.Torus(v3(x, y, .61*h), v3(0, 0, 1), .08*s, .028, 10, 4, trim)
			m.Cone(x, y, .67*h, .24*h, .065*s, 6, roof)
		}
	case BMining, BLumber, BBlacksmith, BSiege, BMill:
		hall(.35, .46, .25, .95)
		hall(.70, .72, .13, .56)
		if k == BMill {
			m.Cylinder(.68*s, .32*s, .08, .26*h, .15*s, 8, roof)
		}
		if k == BBlacksmith || k == BMining {
			m.Frustum(.68*s, .26*s, .08, .96*h, .10*s, .061*s, 7, body)
		}
		publicBeam(m, v3(.51*s, .31*s, .43*h), v3(.80*s, .31*s, .79*h), .047, .033, trim)
	case BAirbase, BBarracks, BArchery, BStable, BSpecA, BSpecB, BNursery:
		hall(.36, .53, .25, 1.)
		hall(.70, .72, .14, .64)
		bays := 2 + (int(k)+pattern)%3
		for i := 0; i < bays; i++ {
			x := (.56 + .105*float64(i)) * s
			m.Box(x, .17*s, .08, x+.065*s, .40*s, .19, roof, trim)
		}
		if k == BAirbase {
			m.Box(.08*s, .08*s, .081, .92*s, .15*s, .12, c.Dark, roof)
		}
	case BMarket, BFeitoria, BCaravanserai:
		hall(.51, .64, .24, .84)
		for i := 0; i < 3; i++ {
			hall(.19+.30*float64(i), .27, .11, .45)
		}
	case BMonastery, BUniversity:
		hall(.5, .52, .25, 1.27)
		for _, x := range []float64{.20, .80} {
			hall(x, .52, .12, .78)
			publicBeam(m, v3(x*s, .53*s, .37*h), v3(.50*s, .53*s, .37*h), .075, .075, body)
		}
	default:
		hall(.50, .50, .34, .86)
	}
}
func publicWall(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	p := publicStyle(f)
	h := .70
	if fort {
		h = .96
	}
	body := f.Pal.Main
	roof := f.Pal.Sec
	publicHall(m, p, .5, .5, 0, .22, h, body, roof, pc)
	for i, dir := range dirs8 {
		if mask&(1<<i) == 0 {
			continue
		}
		x, y := float64(dir[0])*.50, float64(dir[1])*.50
		l := math.Hypot(x, y)
		aim := v3(x/l, y/l, 0)
		centre := v3(.5+x/2, .5+y/2, h*.29)
		m.OBox(centre, aim, l/2, .11, h*.29, body, roof)
		m.OBox(centre.Add(v3(0, 0, h*.33)), aim, l/2, .13, .045, roof, pc.Mix(roof, .7))
	}
	return m
}
func publicGate(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	p := publicStyle(f)
	l := float64(gateLen(BGate))
	h := .96
	if fort {
		h = 1.23
	}
	roof, body := f.Pal.Sec, f.Pal.Main
	for _, x := range []float64{.37, l - .37} {
		publicHall(m, p, x, .50, 0, .33, h, body, roof, pc)
	}
	if open {
		for _, x := range []float64{.63, l - .63} {
			m.Box(x-.05, .25, 0, x+.05, .73, h*.70, roof, body)
		}
	} else {
		m.Box(.61, .41, 0, l-.61, .59, h*.67, roof, body)
		m.Box(.63, .395, h*.36, l-.63, .605, h*.42, pc, roof)
	}
	if axis == 1 {
		m.Transform(func(v V3) V3 { return v3(v.Y, v.X, v.Z) })
	}
	return m
}
