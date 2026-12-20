package main

// The yard builds a hull, not an enlarged support craft. The X axis runs
// from stern to bow. publicShipMesh fits the finished neutral hull to the
// reference length, beam and height, then applies the current heading.
func publicCombatHull(s *SFUnit, tier int, pc RGB, dir float64, anim, frame int) *Mesh {
	m := NewMesh()
	m.Unit, m.ZBuf = true, true
	m.SetMat(MatMetal)
	pal := s.f.Pal
	steel := hexc(0x748693).Mix(pal.Metal, .51)
	paint := pal.Main.Mix(steel, .29)
	dark := hexc(0x162332).Mix(pal.Dark, .35)
	trim := pal.Sec.Mix(hexc(0xddd8b8), .33)
	band := pc.Mix(pal.Acc, .20)
	glass := hexc(0x236079).Mix(pal.Glow, .45)
	p := fieldPainter{m: m, base: paint, shade: dark, band: band, metal: steel, dark: dark, canopy: glass, ivory: trim}
	group := bGroupOf[s.f.Key]
	seed := pubKeySeed(s.f.Key)
	beam := .128 + float64(seed%6)*.004
	bridge := -.044 - .011*float64((seed>>4)%6)
	heavy := s.Role == RNavalHeavy
	if heavy {
		beam += .029
		bridge -= .038
	}
	// Keel, flared sides, contrasting waterline and weather deck.
	hull := func(y, length, width, z, height float64, coat RGB) {
		xs := []float64{-.50, -.43, -.24, .09, .29, .43, .525}
		var sections [][][2]float64
		for i, w := range []float64{.54, .81, 1, 1, .78, .44, .025} {
			xs[i] *= length
			w *= width
			h := z + height
			if i >= 4 {
				h += float64(i-3) * height * .09
			}
			sections = append(sections, [][2]float64{
				{y - .51*w, z}, {y + .51*w, z}, {y + .94*w, z + height*.48},
				{y + w, h - .014}, {y + .84*w, h}, {y - .84*w, h}, {y - w, h - .014}, {y - .94*w, z + height*.48},
			})
		}
		m.Loft(xs, sections, coat, true)
		for i := 1; i < len(xs); i++ {
			a, b := sections[i-1], sections[i]
			at := func(i int, q [2]float64) V3 { return v3(xs[i], q[0], q[1]+.001) }
			m.Quad(coat.Mix(trim, .28), at(i-1, a[5]), at(i, b[5]), at(i, b[4]), at(i-1, a[4]))
			for _, j := range []int{2, 7} {
				p.rod(at(i-1, a[j]), at(i, b[j]), .005, band)
			}
		}
	}
	hull(0, 1, beam, 0, .115, paint)
	rank := float64(tier - 1)
	recoil := 0.
	if anim == 2 {
		recoil = []float64{0, .016, .032, .012}[frame%4]
	}
	// Rotating mounts, breech shields and individual lined barrels.
	turret := func(x, y, z, aim, reach float64, n int) {
		m.Cylinder(x, y, z, .022, .057, 10, dark)
		p.bevel(x, y, z+.020, .114, .102, .042, .026, steel)
		p.panel(x-.013*aim, y, z+.061, .057, .089, .008, band)
		for i := 0; i < n; i++ {
			dy := y + (float64(i)-float64(n-1)*.5)*.025
			b := v3(x+(reach-recoil)*aim, dy, z+.082)
			a := v3(x+.034*aim, dy, z+.045)
			m.Rod(a, b, .012, .008, 7, dark)
			p.rod(b.Sub(v3(.026*aim, 0, .006)), b, .012, trim)
		}
	}
	// Side propulsion, ventilation and paired navigation lamps.
	for _, side := range flank42 {
		y := side * beam
		p.engine(-.35, y*.70, .063, .038, .241, steel)
		p.bevel(-.22, y*.75, .109, .242, .048, .027, .014, dark)
		for i := 0; i < 5; i++ {
			p.panel(-.307+.038*float64(i), y*.75, .136, .017, .045, .008, steel)
		}
		p.light(.256, y*.71, .133, .012, glass)
		for i := 0; i < tier; i++ {
			p.panel(.023+.029*float64(i), y*.75, .117, .015, .038, .009, band)
		}
	}
	switch s.Role {
	case RNavalLight:
		// Twin sponsons and a low bow gun.
		for _, side := range flank42 {
			p.bevel(-.062, side*beam, .055, .43, .117, .044, .035, steel)
			hull(side*beam*1.19, .76, .037, .008, .089, band)
			if tier > 1 {
				p.bevel(.059, side*beam*1.15, .106, .124, .046, .031, .013, trim)
			}
		}
		turret(.206, 0, .117, 1, .164, tier)
		if tier == 3 {
			turret(-.314, 0, .117, -1, .146, 1)
		}
	case RNaval:
		turret(.206, 0, .117, 1, .202, tier+1)
		turret(-.32, 0, .117, -1, .156, tier)
		for _, side := range flank42 {
			for i := 0; i < 3+tier; i++ {
				x := .078 - .046*float64(i)
				m.Rod(v3(x, side*.081, .128), v3(x+.046, side*.127, .193), .022, .018, 6, dark)
				p.panel(x+.046, side*.127, .189, .026, .027, .012, trim)
			}
		}
	case RNavalHeavy:
		p.bevel(.09, 0, .115, .186, .183, .062, .028, steel)
		turret(.278, 0, .128, 1, .215, 3)
		turret(.092, 0, .177, 1, .206, tier+1)
		turret(-.353, 0, .118, -1, .166, tier+1)
		for _, side := range flank42 {
			p.bevel(-.016, side*beam*.94, .058, .563, .073, .069, .035, band)
			for i := 0; i < 3; i++ {
				p.bevel(-.213+.156*float64(i), side*beam, .124, .127, .062, .038, .012, steel)
			}
		}
	case RNavalAA:
		// Elevated launch racks and a phased array behind the bridge.
		for _, side := range flank42 {
			for i := 0; i < 3+tier; i++ {
				x := .074 + .047*float64(i)
				a := v3(x, side*.057, .119)
				b := a.Add(v3(.052, side*.043, .102))
				p.rod(a, b, .025, steel)
				p.rod(b, b.Add(v3(.009, side*.007, .017)), .021, dark)
			}
		}
		p.rod(v3(-.296, 0, .118), v3(-.296, 0, .268), .019, steel)
		p.bevel(-.296, 0, .235, .044, .264, .086, .019, dark)
		for i := -3; i <= 3; i++ {
			p.panel(-.272, .034*float64(i), .247, .006, .023, .059, glass)
		}
	}
	// The bridge silhouette follows the faction's existing architecture.
	top := .202 + rank*.014
	p.bevel(bridge, 0, .113, .236, .162, top-.113, .044, paint)
	p.bevel(bridge+.014, 0, top, .168, .159, .033, .031, glass)
	p.bevel(bridge, 0, top+.033, .187, .167, .018, .033, trim)
	p.panel(bridge, 0, top+.051, .112, .044, .006, band)
	switch group {
	case bgHive:
		for i := 0; i < 5; i++ {
			x := -.245 + .071*float64(i)
			m.Dome(x, 0, top+.044-.020*float64(i), .063, .065+.008*float64(5-i), 9, paint.Mix(band, .14*float64(i)))
			for _, side := range flank42 {
				a := v3(x, side*beam*.59, .152)
				b := v3(x-.055, side*beam*1.12, .192)
				m.Rod(a, b, .031, .023, 6, trim)
				m.Rod(b, b.Add(v3(-.072, side*.017, .072)), .023, .002, 6, band)
			}
		}
	case bgCrystal:
		for _, side := range flank42 {
			p.fin(bridge-.065, side*.072, top+.044, .097, .137, -.062, pal.Acc)
			p.plate(band, .026, v3(-.395, side*.102, .112), v3(-.468, side*.207, .184), v3(.048, side*.089, .158))
		}
		m.Dome(bridge, 0, top+.05, .057, .061, 8, glass)
	case bgKnight, bgTribal:
		for _, side := range flank42 {
			p.rod(v3(bridge, side*.08, top+.05), v3(bridge-.03, side*.08, top+.174), .007, dark)
			m.Face(band, v3(bridge-.03, side*.08, top+.174), v3(bridge-.18, side*.08, top+.145), v3(bridge-.021, side*.08, top+.103))
		}
		m.Frustum(bridge, 0, top+.05, .074, .068, .013, 6, paint)
	default:
		h := top + .155 + float64((seed>>8)%4)*.009
		p.rod(v3(bridge, 0, top+.05), v3(bridge, 0, h), .011, dark)
		p.bevel(bridge, 0, h-.038, .037, .164, .023, .009, band)
		p.light(bridge, 0, h, .015, pal.Glow)
		for _, side := range flank42 {
			p.fin(-.232, side*.059, .119, .073, .118, .047, paint)
			p.panel(bridge+.071, side*.041, top, .021, .009, .036, dark)
		}
	}
	if dir != 0 {
		m.Transform(func(p V3) V3 { return rotZ(p, dir) })
	}
	return m
}
