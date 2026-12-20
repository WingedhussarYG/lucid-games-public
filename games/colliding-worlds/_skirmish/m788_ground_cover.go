package main

import "math"

// 기존 장식의 배치·회전·외곽을 그대로 사용한다. 지형이나 점유 격자에는 쓰지 않는다.
func refineDoodad35(m *Mesh, p *Planet, kind, v int) {
	if m == nil || xteOld || meshFaces(m) == 0 {
		return
	}
	m.MapDetail = true
	if kind == kabuDPetals {
		// 지면에 붙은 평면 꽃잎은 겹치는 면을 얹지 않고 갈라진 두 잎과 맥으로 교체.
		for _, part := range m.Parts {
			old := part.F
			part.F = nil
			for _, f := range old {
				if len(f.P) != 4 {
					part.F = append(part.F, f)
					continue
				}
				a, b, c, d := f.P[0], f.P[1], f.P[2], f.P[3]
				t := lerp3(a, c, .74)
				for i, r := range []V3{b, d} {
					u := c.Add(r.Sub(lerp3(a, c, .5)).Mul(.27))
					end := lerp3(c, r, .54)
					q := lerp3(a, r, .78).Add(a.Sub(c).Mul(.077))
					g := f
					g.C = f.C.Scale(.83 + .23*float64(i))
					g.P = []V3{a, q, r, end}
					part.F = append(part.F, g)
					g.C = f.C.Mix(hexc(0xffedfa), .68)
					g.P = []V3{a, end, u, t}
					part.F = append(part.F, g)
				}
			}
		}
		return
	}
	lo, hi := meshBounds(m)
	d := NewMesh()
	d.SetMat(MatMetal)
	seed := v*613 + kind*97 + 11
	at := qhmAt(qhmID)
	if p != nil && kind < sdExtra {
		yaw := float64(v)*1.57 + .35*xteS(seed, 1)
		at = func(x, y, z float64) V3 { return rotZ(v3(x, y, z), yaw) }
	} else if kind >= pozaDHedgehog {
		at = qhmRot(v, .4)
	} else if kind >= kabuDLantern {
		at = qhmRot(v, .3)
	} else if kind >= sdExtra {
		at = qhmRot(v, .35)
	}
	dk, iron, rust := hexc(0x302929), hexc(0x9c9784), hexc(0x985437)
	up := v3(0, 0, 1)
	both := [2]float64{-1, 1}
	// 좌표계는 본체 생성기의 지역 좌표계. 추가 부품만 마지막에 회전한다.
	bar := func(a, b V3, r float64, c RGB) { d.Rod(a, b, r, r, 5, c) }
	switch kind {
	case dTuft, dFlowers, dReeds, qhmDWheat:
		d.SetMat(MatLeaf)
		green := xteGrassCol(p)
		if kind == qhmDWheat {
			green = hexc(0xd4ab53)
			at = qhmID
		}
		for i := 0; i < 4; i++ {
			dir := radialXY(2.4*float64(i) + float64(v))
			side := v3(-dir.Y, dir.X, 0)
			h := hi.Z * (.52 + .26*xteH(seed, i+16))
			b := dir.Mul(.018)
			t := dir.Mul(.061).Add(up.Mul(h))
			bar(b, t, .004, green.Scale(.83))
			for _, s := range both {
				q := lerp3(b, t, .42+.19*s)
				tip := q.Add(side.Mul(.065 * s)).Add(up.Mul(h * .18))
				foldedLeaf(d, q, tip, dir.Mul(.017), .017, green.Mix(hexc(0xeec679), .28))
			}
			if kind == dFlowers {
				d.Rod(t, t.Add(up.Mul(.018)), .013, .006, 5, hexc(0xffb575))
			} else {
				for j := 0; j < 4; j++ {
					q := lerp3(b, t, .71+.073*float64(j))
					k := side.Mul((.024 - .003*float64(j)) * both[j%2])
					foldedLeaf(d, q, q.Add(k).Add(up.Mul(.027)), dir.Mul(.008), .006, green.Mix(hexc(0xffdf99), .66))
				}
			}
		}
	case dFern:
		// 말린 고사리 새순
		d.SetMat(MatLeaf)
		c := xteGrassCol(p).Mix(hexc(0xbacf69), .55)
		for i := 0; i < 3; i++ {
			dir := radialXY(2.094*float64(i) + float64(v))
			q := v3(0, 0, 0)
			for j := 0; j < 8; j++ {
				a := -.65 + .82*float64(j)
				end := dir.Mul(.038 + .022*math.Cos(a)).Add(up.Mul(hi.Z * (.71 + .2*math.Sin(a))))
				bar(q, end, .006, c.Scale(.77+.05*float64(j)))
				q = end
			}
		}
	case dPebbles, dRock:
		// 깨진 암편의 가파른 절리와 밝은 절단면
		d.SetMat(MatRock)
		c := xteRockCol(p)
		if p != nil && xteSnowy(p) {
			c = c.Mix(hexc(0xdce5ef), .6)
		}
		for i := 0; i < 6; i++ {
			dir := radialXY(float64(v) + 2.4*float64(i))
			a := dir.Mul(.057 + .032*xteH(seed, i+10))
			t := a.Add(dir.Mul(.014)).Add(up.Mul(hi.Z * (.32 + .32*xteH(seed, i))))
			d.Rod(a, t, .028, .019, 5, c.Scale(.68+.46*xteH(seed, i+21)))
			d.Rod(t, t.Add(up.Mul(hi.Z*.14)), .019, .009, 5, c.Mix(hexc(0xf5e8cb), .45))
		}
	case sdWreck, pozaDWreck:
		x, w, h := -.125, .053, .092
		if kind == pozaDWreck {
			x, w, h = .204, .11, .153
		}
		d.Box(x-.027, -w, h-.015, x+.027, w, h, dk, dk)
		for k := -2; k <= 2; k++ {
			y := w * .35 * float64(k)
			bar(v3(x-.025, y, h), v3(x+.025, y, h+.005), .005, iron)
		}
		if kind == pozaDWreck {
			for _, s := range both {
				for j := -2; j <= 2; j++ {
					x := .091 * float64(j)
					d.Rod(v3(x, .149*s, .057), v3(x, .169*s, .057), .045, .045, 8, dk)
					bar(v3(x, .169*s, .057), v3(x, .176*s, .057), .021, rust)
				}
			}
		}
	case sdCrate, qhmDCrate:
		// 화물 받침대와 포크가 들어가는 홈
		for _, y := range []float64{-.061, .04} {
			d.Box(-.14, y-.024, .002, .114, y+.024, .024, dk, iron)
			for _, x := range []float64{-.074, .048} {
				d.Box(x-.019, y-.027, .003, x+.019, y+.027, .021, rust, dk)
			}
		}
		// 잠금쇠는 각 상자의 실제 회전과 높이에 맞춘다.
		if kind == sdCrate {
			for i := 0; i < 2; i++ {
				r := .055 + .02*xteH(seed, i)
				x, y := -.07+.12*float64(i), .05*float64(i)-.02
				w := WorldFrame().At(x, y, r).Yaw(.25 * xteS(seed, i+5))
				for _, s := range both {
					bar(w.P(-.018, s*.9*r, r*.72), w.P(.018, s*.9*r, r*.72), .011, iron)
				}
			}
		} else if v < 2 {
			for i := 0; i < 2; i++ {
				x, y := -.07+.13*float64(i), .05*float64(i)-.03
				z := .09 + .02*qhmRnd(v, i)
				for _, s := range both {
					bar(v3(x-.023, y+.05*s, z*.83), v3(x+.023, y+.05*s, z*.83), .009, dk)
				}
			}
		} else {
			// Both faces of each concrete barrier need their own reflective
			// chevrons. A stripe on the reverse face vanishes after a quarter turn.
			d.Begin(3)
			d.SetMat(MatPaint)
			for _, row := range []struct{ cx, cy, w float64 }{{-.02, -.06, .16}, {.06, .08, .10}} {
				for _, s := range both {
					for x := -row.w + .009; x < row.w-.048; x += .057 {
						u := row.cx + x
						bottom, top := row.cy+.047*s, row.cy+.024*s
						d.Quad(hexc(0xffc339), v3(u, bottom, .019), v3(u+.027, bottom, .019), v3(u+.049, top, .094), v3(u+.022, top, .094))
					}
				}
			}
			d.SetMat(MatMetal)
			d.Box(-.16, .067, .088, -.08, .081, .09, dk, dk)
			d.Box(-.16, .118, .088, -.08, .132, .09, dk, dk)
		}
	case sdPipe:
		for _, x := range []float64{-.186, .182} {
			d.Rod(v3(x-.018, 0, .03), v3(x+.018, 0, .03), .053, .053, 8, hexc(0xcd932c))
			bar(v3(x-.006, 0, .03), v3(x+.006, 0, .03), .054, dk)
		}
	case sdBones:
		d.SetMat(MatSkin)
		for _, s := range both {
			k := v3(-.114, .119*s, .018)
			bar(v3(.066, .078*s, .014), k, .012, hexc(0xb99e74))
			d.Rod(k, k.Add(v3(-.044, .028*s, .003)), .019, .008, 5, hexc(0xe5cf9f))
		}
	case sdRuin:
		d.SetMat(MatCut)
		d.Prism(0, 0, .065, .024, .07, 10, hexc(0x675a4d))
		for _, z := range []float64{.067, .09} {
			d.Prism(0, 0, z, .009, .074, 10, hexc(0xbeb39c))
		}
	case sdShard:
		d.SetMat(MatCrystal)
		for i := 0; i < 5; i++ {
			a := radialXY(float64(i)*1.257 + .31)
			b := a.Mul(.044)
			c := xteRockCol(p).Mix(hexc(0xb7cece), .5)
			d.Rod(b, b.Add(a.Mul(.043)).Add(up.Mul(.073)), .019, .004, 5, c)
		}
	case sdVent:
		for _, x := range both {
			d.Box(x*.039-.005, -.062, .027, x*.039+.005, .062, .041, dk, iron)
		}
	case sdDebris:
		d.SetMat(MatScrap)
		for _, s := range both {
			q := v3(-.07, .076*s, .036)
			bar(v3(.052, 0, .036), q, .009, rust)
			bar(q, v3(-.102, .13*s, .008), .006, iron)
		}
	case sdPod, qhmDBlightform, qhmDTendril:
		d.SetMat(MatSkin)
		if kind != sdPod {
			at = qhmID
		}
		for i := 0; i < 6; i++ {
			dir := radialXY(1.047*float64(i) + float64(v))
			b := dir.Mul(.029).Add(up.Mul(.035))
			t := dir.Mul(.096).Add(up.Mul(math.Min(.122, hi.Z*.78)))
			d.Rod(b, t, .019, .008, 5, hexc(0x895835))
			d.Rod(t, t.Add(dir.Mul(-.014)).Add(up.Mul(.022)), .014, .004, 5, hexc(0xd5cd72))
		}
	case qhmDSagepe, qhmDSpire:
		for _, s := range both {
			b := v3(-s*.072, 0, .038)
			t := v3(-s*.032, 0, .28)
			d.Rod(b, t, .023, .009, 4, qhmFRCol().Scale(.72))
			bar(b.Add(v3(-s*.021, 0, 0)), lerp3(b, t, .75).Add(v3(-s*.013, 0, 0)), .006, qhmGlowC)
			if kind == qhmDSpire {
				q := v3(0, s*.086, .061)
				bar(q, v3(.01, s*.073, .237), .014, qhmFRCol().Scale(.63))
			}
		}
	case qhmDBlock, qhmDPod:
		if kind == qhmDPod && v%2 == 1 {
			for _, t := range []float64{.31, .62} {
				q := lerp3(v3(-.02, 0, 0), v3(.12, .05, .4), t)
				bar(q, q.Add(v3(.006, .002, .018)), .088, iron)
			}
		} else {
			a, z, h := .3+.25*qhmRnd(v, 1), .04, .025
			if kind == qhmDPod {
				a, z, h = .28, .07, .07
			}
			for _, x := range []float64{-.096, -.049, .003} {
				c := v3(x*math.Cos(a)-h*math.Sin(a), 0, z+x*math.Sin(a)+h*math.Cos(a))
				for _, s := range both {
					bar(c.Add(v3(0, .016*s, 0)), c.Add(v3(0, .082*s, 0)), .01, dk)
				}
			}
		}
	case qhmDPlate:
		for i := 0; i < 8; i++ {
			a := radialXY(float64(v)*.4 + .39 + float64(i)*.7854)
			q := a.Mul(.13)
			d.Prism(q.X, q.Y, .024, .009, .024, 6, dk)
			d.Prism(q.X, q.Y, .032, .006, .013, 6, iron)
		}
	case qhmDSentinel:
		for _, s := range both {
			bar(v3(-.04, .012*s, .057), v3(-.09, .09*s, .032), .016, dk)
			bar(v3(-.09, .09*s, .032), v3(-.131, .09*s, .027), .024, iron)
		}
	case qhmDWreck, kabuDWreck:
		x, z := .084, .111
		if kind == qhmDWreck && v%2 == 1 {
			x, z = -.11, .112
		}
		if kind == kabuDWreck {
			f := at
			at = func(x, y, z float64) V3 { return f.p(rotZ(v3(x, y, z), qhmRnd(v, 1)*3)) }
			x, z = .12, .143
			for _, s := range both {
				bar(v3(-.108, .098*s, .07), v3(.085, .098*s, .07), .013, dk)
				bar(v3(-.099, .098*s, .081), v3(-.042, .098*s, .081), .011, rust)
			}
		}
		d.Box(x-.042, -.046, z-.025, x+.042, .046, z, dk, dk)
		for _, s := range both {
			bar(v3(x-.04, s*.04, z), v3(x+.04, s*.04, z+.008), .008, iron)
		}
		bar(v3(x-.032, -.033, z), v3(x+.04, .031, z+.012), .009, rust)
	case qhmDSive, qhmDSivePod:
		for _, s := range both {
			d.Rod(v3(.004, s*.062, .015), v3(.065, s*.116, .074), .022, .007, 5, qhmSiveCol())
			bar(v3(.002, s*.051, .032), v3(.061, s*.103, .079), .005, qhmSiveG)
		}
	case qhmDExilefleet:
		bar(v3(.12, -.1, .216), v3(-.103, -.073, .023), .006, rust)
		bar(v3(.12, -.1, .216), v3(.12, .054, .021), .006, iron)
		d.Prism(.12, -.1, 0, .055, .03, 6, dk)
	case qhmDFarm:
		d.SetMat(MatPlank)
		wood := hexc(0xa37b4e)
		switch v {
		case 1:
			bar(v3(-.18, .006, .092), v3(-.06, .006, .01), .009, wood)
			bar(v3(-.06, .006, .01), v3(.06, .006, .09), .009, wood)
		case 2:
			for _, s := range both {
				bar(v3(.047*s, -.053, .001), v3(.047*s, -.053, .13), .009, wood)
				bar(v3(.047*s, -.084, .001), v3(.047*s, -.084, .13), .009, wood)
			}
			bar(v3(-.061, -.056, .123), v3(.061, -.056, .123), .01, wood)
		case 3:
			d.SetMat(MatMetal)
			for _, y := range both {
				bar(v3(.083, y*.023, 0), v3(.083, y*.023, .31), .006, rust)
			}
			for i := 1; i <= 6; i++ {
				z := .048 * float64(i)
				bar(v3(.085, -.024, z), v3(.085, .024, z), .004, iron)
			}
		default:
			bar(v3(-.169, .056, .08), v3(-.139, -.097, .23), .014, wood)
			bar(v3(.013, -.112, .195), v3(.123, .021, .009), .012, wood)
		}
	case qhmDHay:
		d.SetMat(MatThatch)
		twine := hexc(0x805121)
		if v == 3 {
			for _, x := range []float64{-.034, .034} {
				for _, y := range both {
					bar(v3(x, .037*y, 0), v3(x, .037*y, .136), .007, twine)
				}
			}
		} else {
			for i := 0; i < 2+v%2; i++ {
				x, y, r := -.08+.13*float64(i), .06*float64(i%2)-.02, .065+.01*qhmRnd(v, i)
				for _, s := range both {
					for j := 0; j < 6; j++ {
						q := func(j int) V3 {
							a := float64(j) * math.Pi / 6
							return v3(x+r*.97*math.Cos(a), y+s*.027, r+r*.97*math.Sin(a))
						}
						bar(q(j), q(j+1), .005, twine)
					}
				}
			}
		}
	case qhmDJotun:
		for _, y := range both {
			d.Rod(v3(.166, .09*y, .08), v3(.166, .111*y, .08), .085, .085, 10, dk)
			bar(v3(-.12, .112*y, .072), v3(-.09, .121*y, .072), .067, dk)
		}
	case qhmDColony:
		switch v {
		case 1:
			d.SetMat(MatPlank)
			for _, x := range []float64{-.077, .117} {
				bar(v3(x, .088, .042), v3(x, .088, .08), .007, dk)
			}
			bar(v3(-.094, .088, .079), v3(.13, .088, .079), .01, hexc(0xbb8754))
		case 2:
			d.Prism(0, 0, 0, .051, .027, 6, dk)
			for _, s := range both {
				bar(v3(0, 0, .138), v3(0, s*.073, .24), .007, iron)
			}
		default:
			for _, x := range []float64{-.11, -.026, .066, .146} {
				bar(v3(x, -.086, .256), v3(x+.03, .143, .035), .008, dk)
			}
		}
	case qhmDLamp:
		h := v3(0, 0, .5)
		k := v3(.1, 0, .02)
		if v%2 == 1 {
			h, k = v3(.18, .05, .3), v3(.1, 0, -.04)
		}
		bar(lerp3(v3(0, 0, .04), h, .73), h.Add(k.Mul(.87)), .007, iron)
		q := h.Add(k)
		d.Rod(q.Add(v3(0, 0, -.024)), q.Add(v3(0, 0, -.042)), .021, .011, 6, hexc(0xdcb376))
	case kabuDLantern:
		x, y := .1*(qhmRnd(v, 1)-.5), .1*(qhmRnd(v, 2)-.5)
		d.SetMat(MatStone)
		for _, s := range both {
			for _, t := range both {
				q := v3(x+.053*s, y+.053*t, .293)
				bar(q, q.Add(up.Mul(.092)), .009, hexc(0x645f55))
			}
			d.SetMat(MatGlass)
			d.Box(x-.032, y+.056*s-.002, .313, x+.032, y+.056*s+.002, .369, hexc(0xf6b762), iron)
			d.Box(x+.056*s-.002, y-.032, .313, x+.056*s+.002, y+.032, .369, hexc(0xf6b762), iron)
			d.SetMat(MatStone)
		}
	case kabuDTorii:
		at = qhmRot(v%2, 0)
		d.SetMat(MatPlank)
		for _, s := range both {
			d.Prism(.175*s, 0, 0, .072, .054, 8, dk)
			d.Prism(.175*s, 0, .065, .015, .056, 8, iron)
			bar(v3(.167*s, 0, .27), v3(.069*s, 0, .33), .012, kabuPillar)
		}
		d.Box(-.034, -.042, .294, .034, .042, .392, hexc(0x5a3426), iron)
	case kabuDBamboo:
		at = qhmID
		d.SetMat(MatBark)
		for i := 0; i < 4+v; i++ {
			a := 2.3*float64(i) + qhmRnd(v, 3)
			b := radialXY(a).Mul(.06 + .12*qhmRnd(v, i+4))
			ax := v3(.04*(qhmRnd(v, i)-.5), .04*(qhmRnd(v, i+1)-.5), .4+.35*qhmRnd(v, i+9))
			for j := 1; j <= 4; j++ {
				q := b.Add(ax.Mul(.18 * float64(j)))
				d.Rod(q, q.Add(up.Mul(.017)), .017, .015, 6, hexc(0xc1bd65))
			}
		}
	case pozaDHedgehog:
		for _, s := range both {
			d.Box(-.048, s*.026-.007, .064, .048, s*.026+.007, .147, dk, iron)
			for _, x := range both {
				bar(v3(x*.03, s*.024, .11), v3(x*.03, s*.042, .11), .013, iron)
			}
		}
	case pozaDLamp:
		for _, s := range both {
			bar(v3(0, 0, .416), v3(0, s*.073, .513), .006, dk)
			d.Rod(v3(0, s*.093, .521), v3(0, s*.093, .502), .013, .027, 6, dk)
			d.Rod(v3(0, s*.093, .502), v3(0, s*.093, .472), .02, .012, 6, hexc(0xf7cf76))
		}
	case pozaDFlag:
		// 깃대와 깃봉, 고리에 걸린 끈. 별 문양이 있는 천은 유지.
		d.Prism(0, 0, 0, .063, .025, 6, dk)
		for _, h := range []float64{.543, .678} {
			d.Prism(0, 0, h, .015, .016, 6, pozaGold)
		}
		bar(v3(0, .008, .083), v3(0, .023, .451), .004, iron)
		bar(v3(0, .023, .451), v3(0, .008, .545), .004, iron)
	case pozaDSnow:
		d.SetMat(MatFlat)
		r := .12 + .04*float64(v%3)
		for i := 0; i < 5; i++ {
			dir := radialXY(1.26 * float64(i))
			q := dir.Mul(.67 * r)
			d.Rod(q, q.Add(dir.Mul(.04*r)).Add(up.Mul(.29*r)), .38*r, .15*r, 6, hexc(0xd1deee).Scale(1+.04*float64(i%3)))
		}
	case pozaDBags:
		d.SetMat(MatCloth)
		for i := 0; i < 3; i++ {
			a := -.9 + .6*float64(i)
			f := FrameAlong(radialXY(a).Mul(.22), radialXY(a+.6).Mul(.22), up)
			for _, x := range []float64{.035, .094} {
				for _, s := range both {
					bar(f.P(x-.033, s*.038, .077), f.P(x+.033, s*.038, .077), .005, hexc(0xc2ac74))
					bar(f.P(x, s*.038, .077), f.P(x, s*.02, .105), .004, hexc(0x644825))
				}
			}
		}
	case pozaDPaving:
		d.SetMat(MatStone)
		for i := 0; i < 3; i++ {
			x := -.135 + .13*float64(i)
			d.Box(x-.007, -.169, .003, x+.007, .182, .011, dk, hexc(0x443f3c))
			y := -.13 + .13*float64((i+v)%3)
			d.Face(hexc(0xabb3b6), v3(x-.011, y, .015), v3(x, y-.051, .012), v3(x+.011, y+.014, .014), v3(x+.005, y+.056, .014))
			for _, s := range both {
				bar(v3(x-.041, .065*s, .011), v3(x+.045, .065*s, .01), .004, hexc(0xc9d5d6))
			}
		}
	}
	if meshFaces(d) == 0 {
		return
	}
	d.Transform(func(q V3) V3 { return at.p(q) })
	// 한 축에 넘친 양만큼 움직인다. 양 끝을 모두 넘긴 축만 비례 축소한다.
	dl, dh := meshBounds(d)
	fit := func(a, b, l, h float64) func(float64) float64 {
		if b-a > h-l {
			return func(t float64) float64 { return l + (h-l)*((t-a)/(b-a)) }
		}
		delta := math.Max(0, l-a) + math.Min(0, h-b)
		return func(t float64) float64 { return math.Max(l, math.Min(h, t+delta)) }
	}
	x, y, z := fit(dl.X, dh.X, lo.X, hi.X), fit(dl.Y, dh.Y, lo.Y, hi.Y), fit(dl.Z, dh.Z, lo.Z, hi.Z)
	d.Transform(func(q V3) V3 { return v3(x(q.X), y(q.Y), z(q.Z)) })
	m.Append(d)
}
