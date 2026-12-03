package main

import "math"

type humanPose struct {
	walk   float64
	attack float64
	sit    bool
	fight  bool
}

func ternRGB(c bool, a, b RGB) RGB {
	if c {
		return a
	}
	return b
}

func hairOf(st *ArtStyle) RGB {
	switch st.Key {
	case "nordic":
		return hexc(0xc8a060)
	case "west", "central", "easteu":
		return hexc(0x6a4a2a)
	case "roman", "med", "caucasus":
		return hexc(0x3a2a1a)
	}
	return hexc(0x1e1a16)
}

func beardOf(st *ArtStyle) bool {
	switch st.Key {
	case "nordic", "mideast", "steppe", "caucasus", "easteu", "central":
		return true
	}
	return false
}

func (m *Mesh) limb(a, b V3, r0, r1 float64, c RGB) {
	if hdModels {

		ax := b.Sub(a)
		mid := (r0*0.6 + r1*0.4) * 1.14
		m.LatheAxis(a, ax, ax.Len(), [][2]float64{{0, r0 * 0.92}, {0.32, mid}, {0.75, r1 * 1.02}, {1, r1 * 0.86}}, 10, c, true)
		return
	}
	m.Rod(a, b, r0, r1, 6, c)
}

func humanMesh(m *Mesh, st *ArtStyle, l Look, pc RGB, base V3, pose humanPose) {
	s := l.Scale
	if s == 0 {
		s = 1
	}
	P := func(x, y, z float64) V3 { return base.Add(v3(x*s, y*s, z*s)) }
	skin := st.Skin
	if l.HasPnt {
		skin = skin.Mix(l.Paint, 0.55)
	}
	cloth := pc.Mix(st.Cloth, 0.22)
	lr, hs, tw := 1.0, 1.0, 1.0
	if hdModels {
		lr, hs, tw = 1.38, 1.14, 1.1
		cloth = pc.Mix(st.Cloth, 0.38)
	}
	metal := st.Metal
	mail := metal.Scale(0.82)
	pants := st.Pants
	boots := hexc(0x3a2a1c)
	leather := hexc(0x6a4a2c)
	armored := l.Armor > 0.5
	body := cloth
	if armored {
		body = metal
	} else if l.Armor > 0.2 {
		body = mail
	}
	if l.Bare {
		body = skin
	}

	cos := cNone
	if !l.Robe && !l.Bare && l.Weapon != WTool && l.Weapon != WNone {
		cos = costumeOf(st)
	}
	coat := coatColor(cos, st, pc)

	metalLimbs := armored && l.EA == eaNone
	feet := boots
	if l.EA != eaNone && cos != cNone {
		coat = eaCoat(l.EA, st, pc, l.Armor > 0.2)
		boots, feet = eaBoots(l)
	}
	clothArmor := false
	chestMetal := false
	switch cos {
	case cDujeong, cChilta, cQuilt:
		body, clothArmor = coat, true
	case cHan:
		body, clothArmor = coat, true
		if l.Armor > 0.2 {
			body, chestMetal = eaLamColor(eaHan, st), true
		}
	case cJapan:
		if l.Armor > 0.2 || l.EA != eaNone {
			body, clothArmor = coat, true
		}
	case cKaftan, cAndes, cAfrica:
		if !armored {
			body, clothArmor = coat, true
		}
	case cSteppe:
		if !armored {
			body, clothArmor = coat, true
		} else {
			body = hexc(0x5a4030).Mix(metal, 0.35)
		}
	}
	qs := pose.walk

	hipZ := 0.33
	if pose.sit {
		hipZ = 0
		for _, d := range []float64{-1, 1} {
			m.Begin(1)
			m.SetMat(MatCloth)
			knee := P(0.1, d*0.1, -0.06)
			foot := P(0.06, d*0.11, -0.22)
			m.limb(P(0, d*0.045, 0.01), knee, 0.034, 0.03, pants)
			m.SetMat(MatFlat)
			m.limb(knee, foot, 0.03, 0.026, boots)
		}
	} else if !l.Robe {
		for _, d := range []float64{-1, 1} {
			a := qs * 0.42 * d
			hip := P(0, d*0.045, hipZ)
			bend := math.Max(0, -a) * 0.6
			knee := P(math.Sin(a)*0.165, d*0.048, hipZ-math.Cos(a)*0.165)
			ankle := knee.Add(v3(math.Sin(a-bend)*0.15*s, 0, -math.Cos(a-bend)*0.15*s))
			if ankle.Z < base.Z+0.02*s {
				ankle.Z = base.Z + 0.02*s
			}
			m.Begin(1)
			m.SetMat(MatCloth)
			m.limb(hip, knee, 0.036*s*lr, 0.031*s*lr, pants)
			m.SetMat(MatFlat)
			m.limb(knee, ankle, 0.031*s*lr, 0.028*s*lr, ternRGB(metalLimbs, metal.Scale(0.9), boots))
			if hdModels {
				hdBootCuff(m, knee, ankle, s*lr, ternRGB(metalLimbs, metal, boots))
			}

			if hdModels {
				m.Ellipsoid(v3(ankle.X-0.02*s, ankle.Y, base.Z+0.018*s), v3(ankle.X+0.06*s, ankle.Y, base.Z+0.014*s), 0.024*s*lr, 8, feet)
			} else {
				m.Box(ankle.X-0.025*s, ankle.Y-0.022*s, base.Z, ankle.X+0.05*s, ankle.Y+0.022*s, ankle.Z+0.012*s, feet.Scale(0.85), feet)
			}
		}
	}

	torso0 := len(m.Parts)
	m.Begin(1)
	waist := P(0, 0, hipZ+0.05)
	if l.Robe {

		robe := st.Cloth.Mix(hexc(0x8a6a44), 0.55)
		if l.Weapon == WMace {
			robe = hexc(0x5a2a2a)
		}
		m.SetMat(MatCloth)
		m.Lathe(base.X, base.Y, base.Z+0.005, (hipZ+0.3)*s, [][2]float64{{0, 0.105 * s}, {0.35, 0.085 * s}, {0.7, 0.07 * s}, {0.92, 0.08 * s}, {1, 0.05 * s}}, 10, robe, true)
		m.SetMat(MatFlat)
		m.Lathe(base.X, base.Y, waist.Z, 0.018*s, [][2]float64{{0, 0.074 * s}, {1, 0.074 * s}}, 10, hexc(0xc8b080), false)
		body = robe
	} else {

		if l.Armor > 0.2 && !l.Bare {
			m.SetMat(MatMetal)
		} else {
			m.SetMat(MatCloth)
		}
		skirt := cloth
		if l.Armor > 0.2 && !l.Bare {
			skirt = mail
		}
		if l.Bare {
			skirt = pants.Mix(hexc(0x8a6a3a), 0.4)
		}
		switch {
		case cos.longCoat():

			m.SetMat(MatCloth)
			m.Lathe(base.X, base.Y, base.Z+(hipZ-0.24)*s, 0.3*s, [][2]float64{{0, 0.095 * s}, {0.5, 0.08 * s}, {1, 0.062 * s}}, 10, coat, false)
		case cos == cJapan || cos == cQuilt:
			m.Lathe(base.X, base.Y, base.Z+(hipZ-0.11)*s, 0.17*s, [][2]float64{{0, 0.075 * s}, {0.6, 0.064 * s}, {1, 0.06 * s}}, 10, ternRGB(cos == cJapan, pants.Mix(hexc(0x3a3040), 0.5), pc.Mix(hexc(0xe8e0cc), 0.5)), false)
		default:
			m.Lathe(base.X, base.Y, base.Z+(hipZ-0.11)*s, 0.17*s, [][2]float64{{0, 0.075 * s}, {0.6, 0.064 * s}, {1, 0.06 * s}}, 10, skirt, false)
		}
	}

	m.Begin(1)
	if armored && !clothArmor || chestMetal {
		m.SetMat(MatMetal)
	} else if l.Bare {
		m.SetMat(MatSkin)
	} else {
		m.SetMat(MatCloth)
	}
	chestZ := hipZ + 0.04
	m.Lathe(base.X, base.Y, base.Z+chestZ*s, 0.24*s, [][2]float64{{0, 0.062 * s * tw}, {0.35, 0.066 * s * tw}, {0.75, 0.08 * s * tw}, {0.92, 0.074 * s * tw}, {1, 0.04 * s}}, 10, body, true)

	if !l.Robe {

		m.SetMat(MatFlat)
		bz := base.Z + (chestZ+0.03)*s
		m.Lathe(base.X, base.Y, bz, 0.022*s, [][2]float64{{0, 0.066 * s}, {1, 0.067 * s}}, 10, leather, false)
		m.Box(base.X+0.062*s, base.Y-0.012*s, bz+0.002*s, base.X+0.072*s, base.Y+0.012*s, bz+0.02*s, hexc(0xd8b040), hexc(0xe8c860))
		if st.Tunic != (RGB{}) && !armored && !l.Bare && (cos == cNone || cos == cSurcoat) {

			m.SetMat(MatCloth)
			c0 := base.Add(v3(0.066*s, 0, (chestZ+0.05)*s))
			m.Face(st.Tunic, c0.Add(v3(0, -0.014*s, 0)), c0.Add(v3(0, 0.014*s, 0)), c0.Add(v3(0.012*s, 0.014*s, 0.18*s)), c0.Add(v3(0.012*s, -0.014*s, 0.18*s)))
			nk := base.Add(v3(0, 0, (chestZ+0.235)*s))
			m.Lathe(nk.X, nk.Y, nk.Z-0.012*s, 0.018*s, [][2]float64{{0, 0.07 * s}, {1, 0.05 * s}}, 10, st.Tunic, false)
			m.SetMat(MatFlat)
		}
	}
	if cos != cNone {
		costumeExtras(m, st, l, cos, base, s, hipZ, chestZ, coat, pc)
	}
	if armored && !l.Robe && (cos == cNone || cos == cSurcoat) {

		m.Begin(1)
		m.SetMat(MatCloth)
		c0 := base.Add(v3(0.069*s, 0, (chestZ+0.04)*s))
		m.Face(pc, c0.Add(v3(0, -0.05*s, 0)), c0.Add(v3(0, 0.05*s, 0)), c0.Add(v3(0.008*s, 0.045*s, 0.17*s)), c0.Add(v3(0.008*s, -0.045*s, 0.17*s)))
		if _, ok := civTune[st.Civ]; ok && cos == cSurcoat {
			surcoatCharge(m, st, c0.Add(v3(0.009*s, 0, 0.09*s)), s, pc)
		} else {
			m.Face(pc.Mix(hexc(0xffffff), 0.6), c0.Add(v3(0.002*s, -0.012*s, 0.02*s)), c0.Add(v3(0.002*s, 0.012*s, 0.02*s)), c0.Add(v3(0.01*s, 0.012*s, 0.16*s)), c0.Add(v3(0.01*s, -0.012*s, 0.16*s)))
		}
	}
	if l.Bare && l.HasPnt {

		m.SetMat(MatFlat)
		c0 := base.Add(v3(0.07*s, 0, (chestZ+0.08)*s))
		m.Face(l.Paint, c0.Add(v3(0, -0.05*s, 0)), c0.Add(v3(0, 0.05*s, 0)), c0.Add(v3(0.005*s, 0.05*s, 0.025*s)), c0.Add(v3(0.005*s, -0.05*s, 0.025*s)))
	}
	if hdModels && !l.Robe {
		hdTorso(m, st, l, pc, base, s, hipZ, chestZ, metalLimbs, l.Bare, cos)
	}
	if hdModels {

		for _, pt := range m.Parts[torso0:] {
			for i := range pt.F {
				for j, q := range pt.F[i].P {
					pt.F[i].P[j] = v3(base.X+(q.X-base.X)*0.84, base.Y+(q.Y-base.Y)*1.16, q.Z)
				}
			}
		}
	}
	neck := P(0, 0, chestZ+0.25)

	if l.Cape {
		m.Begin(1)
		m.SetMat(MatCloth)
		fl := 0.04 + math.Abs(qs)*0.05
		m.Face(pc.Scale(0.8), neck.Add(v3(-0.06*s, 0.075*s, -0.02*s)), neck.Add(v3(-0.06*s, -0.075*s, -0.02*s)), neck.Add(v3(-(0.1+fl)*s, -0.1*s, -0.38*s)), neck.Add(v3(-(0.1+fl)*s, 0.1*s, -0.38*s)))
	}

	if l.Rockets {
		m.Begin(1)
		m.SetMat(MatBark)
		bot := neck.Add(v3(-0.09*s, 0.03*s, -0.3*s))
		top := neck.Add(v3(-0.12*s, -0.05*s, 0.04*s))
		m.Rod(bot, top, 0.035*s, 0.04*s, 6, hexc(0x7a5a34))
		m.SetMat(MatFlat)
		for i := 0; i < 5; i++ {
			a := float64(i) / 5 * 2 * math.Pi
			o := v3(0, math.Cos(a)*0.022*s, math.Sin(a)*0.012*s)
			q := top.Add(o)
			tip := q.Add(v3(-0.02*s, -0.03*s, 0.12*s))
			m.Rod(q, tip, 0.005*s, 0.005*s, 3, hexc(0xc8b080))
			m.Rod(tip.Add(v3(0.004*s, 0.006*s, -0.04*s)), tip, 0.012*s, 0.01*s, 4, hexc(0xb03020))
		}
	}
	if l.Sashi {
		sashimono(m, neck, s, pc)
	}

	if l.Wings {
		m.Begin(1)
		m.SetMat(MatFlat)
		for _, d := range []float64{-1, 1} {
			p := neck.Add(v3(-0.07*s, d*0.04*s, -0.08*s))
			top := p.Add(v3(-0.06*s, d*0.03*s, 0.36*s))
			m.Rod(p, top, 0.01*s, 0.008*s, 4, hexc(0x5a3a1a))
			for i := 0; i < 6; i++ {
				t := float64(i) / 6
				q := lerp3(p, top, t)
				m.Face(hexc(0xf4f0e8), q, q.Add(v3(-0.07*s, d*0.02*s, 0.02*s)), q.Add(v3(-0.06*s, d*0.02*s, 0.07*s)))
			}
		}
	}

	{
		s := s * hs
		m.Begin(1)
		m.SetMat(MatSkin)
		m.Rod(neck.Add(v3(0, 0, -0.02*s)), neck.Add(v3(0, 0, 0.03*s)), 0.026*s, 0.026*s, 6, skin.Scale(0.92))
		head := neck.Add(v3(0.005*s, 0, 0.075*s))
		m.Ellipsoid(head.Add(v3(0, 0, -0.058*s)), head.Add(v3(0, 0, 0.06*s)), 0.05*s, 9, skin)
		m.SetMat(MatFlat)

		m.Face(skin.Scale(0.85), head.Add(v3(0.05*s, -0.01*s, -0.005*s)), head.Add(v3(0.05*s, 0.01*s, -0.005*s)), head.Add(v3(0.064*s, 0, -0.022*s)))
		for _, d := range []float64{-1, 1} {
			e := head.Add(v3(0.047*s, d*0.02*s, 0.008*s))
			m.Face(hexc(0x1a1410), e.Add(v3(0, -0.007*s, -0.005*s)), e.Add(v3(0, 0.007*s, -0.005*s)), e.Add(v3(0, 0.007*s, 0.004*s)), e.Add(v3(0, -0.007*s, 0.004*s)))
		}
		hair := hairOf(st)
		if l.Helm == HelmNone || l.Helm == HelmStraw || l.Helm == HelmCap || l.Helm == HelmFeather || l.Helm == HelmJeonrip || l.Helm == HelmJingasa || l.Helm == HelmNuanmao {
			if !(l.Robe && l.Weapon == WStaff) {
				m.Lathe(head.X-0.006*s, head.Y, head.Z+0.0*s, 0.062*s, [][2]float64{{0, 0.054 * s}, {0.5, 0.05 * s}, {1, 0.012 * s}}, 9, hair, false)
			} else {

				m.Lathe(head.X-0.004*s, head.Y, head.Z-0.005*s, 0.04*s, [][2]float64{{0, 0.054 * s}, {1, 0.046 * s}}, 9, hair.Mix(hexc(0x6a5a4a), 0.4), false)
			}
		}
		if beardOf(st) && !l.Robe && l.Weapon != WTool && st.Key != "steppe" || (st.Key == "steppe" && l.Armor > 0.3) {
			m.Face(hair.Scale(0.9), head.Add(v3(0.04*s, -0.035*s, -0.025*s)), head.Add(v3(0.04*s, 0.035*s, -0.025*s)), head.Add(v3(0.055*s, 0.015*s, -0.075*s)), head.Add(v3(0.052*s, -0.015*s, -0.075*s)))
		}
		helmet(m, st, l, head, s, pc)
	}

	sh := neck.Add(v3(0, 0, -0.035*s))
	shR := sh.Add(v3(0, -0.085*s*tw, 0))
	shL := sh.Add(v3(0, 0.085*s*tw, 0))
	if l.EA != eaNone {
		eaShoulders(m, st, l, shR, shL, s, coat, pc)
	} else if armored || l.Tier >= 2 && l.Armor > 0.4 {

		m.Begin(1)
		m.SetMat(MatMetal)
		pr := (0.033 + 0.005*float64(min(l.Tier, 4))) * s
		pm := metal
		if l.Elite {
			pm = metal.Mix(hexc(0xd8b040), 0.3)
		}
		m.Sphere(shR.X, shR.Y, shR.Z, pr, 7, pm)
		m.Sphere(shL.X, shL.Y, shL.Z, pr, 7, pm)
		if l.Tier >= 3 || l.Elite {

			c0 := base.Add(v3(0.07*s, 0, (chestZ+0.06)*s))
			m.Rod(c0, c0.Add(v3(0.008*s, 0, 0.15*s)), 0.008*s, 0.006*s, 4, pm.Scale(1.1))
		}
	}
	sleeve := ternRGB(l.Bare, skin, ternRGB(armored, metal, ternRGB(l.Armor > 0.2, mail, cloth)))
	if l.Robe || clothArmor {
		sleeve = body
	}
	forearm := ternRGB(metalLimbs, metal, ternRGB(l.Robe, sleeve, skin))
	switch {
	case cos == cHan:
		sleeve, forearm = coat, coat
	case l.EA == eaJapan:
		sleeve = ternRGB(l.Helm == HelmKabuto, hexc(0x26262a), hexc(0x2a3048))
		forearm = sleeve
	case l.EA != eaNone && cos != cNone:
		forearm = sleeve
	}
	att := pose.attack
	rest := !pose.fight
	var elR, hR, elL, hL V3

	hang := func(shd V3, side, ang, bend float64) (V3, V3) {
		el := shd.Add(v3(math.Sin(ang)*0.13*s, side*0.016*s, -math.Cos(ang)*0.13*s))
		h := el.Add(v3(math.Sin(ang+bend)*0.12*s, side*0.004*s, -math.Cos(ang+bend)*0.12*s))
		return el, h
	}
	armQs := qs * 0.32
	if pose.sit {
		armQs = 0
	}
	switch {
	case rest && pose.sit:

		elR, hR = hang(shR, -1, 0.15, 1.1)
		elL, hL = hang(shL, 1, 0.2, 1.25)
		hL = hL.Add(v3(0, -0.035*s, 0))
		if l.Weapon == WBow || l.Weapon == WLongbow {
			elL, hL = hang(shL, 1, 0.25, 0.9)
		}
	case rest:
		switch l.Weapon {
		case WBow, WLongbow:

			elL, hL = hang(shL, 1, 0.12-armQs*0.5, 0.35)
			elR, hR = hang(shR, -1, armQs, 0.15)
		case WCrossbow, WGun:

			elR = shR.Add(v3(0.0, -0.012*s, -0.125*s))
			hR = shR.Add(v3(0.075*s, 0.035*s, -0.19*s))
			elL = shL.Add(v3(0.035*s, 0.012*s, -0.115*s))
			hL = shL.Add(v3(0.145*s, -0.055*s, -0.16*s))
		case WSpear, WPike, WHalberd, WJavelin, WStaff, WLance:

			elR, hR = hang(shR, -1, 0.05, 1.35)
			elL, hL = hang(shL, 1, -armQs, 0.2)
		case WNone:
			elR, hR = hang(shR, -1, armQs, 0.15)
			elL, hL = hang(shL, 1, -armQs, 0.15)
		default:

			elR, hR = hang(shR, -1, armQs*0.7, 0.75)
			elL, hL = hang(shL, 1, -armQs, 0.15)
		}
		if l.Shield > 0 {

			elL, hL = hang(shL, 1, 0.1-armQs*0.4, 0.55)
			hL = hL.Add(v3(0, 0.03*s, 0))
		}
	default:
		switch l.Weapon {
		case WBow, WLongbow, WCrossbow, WGun:

			elL = shL.Add(v3(0.1*s, -0.01*s, -0.02*s))
			hL = shL.Add(v3(0.2*s, -0.05*s, 0.0*s))
			pull := 0.04 + att*0.06
			elR = shR.Add(v3(0.02*s, 0.0, -0.07*s))
			hR = shR.Add(v3((0.12-pull)*s, 0.05*s, 0.0*s))
			if l.Weapon == WCrossbow || l.Weapon == WGun {
				hR = shR.Add(v3(0.12*s, 0.05*s, -0.03*s))
				hL = shL.Add(v3(0.2*s, -0.07*s, -0.02*s))
			}
		default:

			swingA := -1.9 + att*2.0
			ua := v3(math.Cos(swingA+math.Pi/2)*0.13*s, -0.02*s, -math.Sin(swingA+math.Pi/2)*0.13*s)
			elR = shR.Add(v3(ua.X*0.55, -0.01*s, ua.Z*0.55))
			hR = shR.Add(ua.Add(v3(0.04*s, 0, 0)))
			if hR.Z < base.Z+0.05*s {
				hR.Z = base.Z + 0.05*s
			}

			if l.Shield > 0 {
				elL = shL.Add(v3(0.04*s, 0.02*s, -0.1*s))
				hL = shL.Add(v3(0.12*s, 0.0, -0.13*s))
			} else {
				elL, hL = hang(shL, 1, 0.35, 0.5)
			}
		}
	}
	if !rest && l.WLen >= 1.4 && l.Shield == 0 && (l.Weapon == WSword || l.Weapon == WKatana) {

		hL = hR.Add(v3(-0.03*s, 0.035*s, -0.035*s))
		elL = lerp3(shL, hL, 0.5).Add(v3(0.02*s, 0.02*s, -0.06*s))
	}
	for _, arm := range [][3]V3{{shR, elR, hR}, {shL, elL, hL}} {
		m.Begin(1)
		switch {
		case l.Bare:
			m.SetMat(MatSkin)
		case metalLimbs:
			m.SetMat(MatMetal)
		default:
			m.SetMat(MatCloth)
		}
		m.limb(arm[0], arm[1], 0.026*s*lr, 0.023*s*lr, sleeve)
		m.limb(arm[1], arm[2], 0.023*s*lr, 0.02*s*lr, forearm)
		if hdModels && !l.Bare && !l.Robe {
			hdBracer(m, arm[1], arm[2], s*lr, ternRGB(metalLimbs, metal.Scale(1.1), hexc(0x6a4a2c)))
		}
		m.SetMat(MatSkin)
		m.Sphere(arm[2].X, arm[2].Y, arm[2].Z, 0.02*s*ternF(hdModels, 1.3, 1), 6, ternRGB(metalLimbs, metal.Scale(0.9), skin))
	}
	ws := s * ternF(hdModels, 1.12, 1)
	weaponMesh(m, st, l, hR, hL, ws, att, pc, rest, ternF(pose.sit, hR.Z-0.25*s, base.Z+0.01*s))
	if l.Shield > 0 {
		shieldMesh(m, l.Shield, hL.Add(v3(0.02*s, 0.03*s, 0.02*s)), ws, pc, st)
	}
	m.SetMat(MatFlat)
}

func shieldMesh(m *Mesh, kind int, c V3, s float64, pc RGB, st *ArtStyle) {
	m.Begin(1)
	m.SetMat(MatPlank)
	light := pc.Mix(hexc(0xf0e8d0), 0.65)
	rim := hexc(0x8a7a5a)
	n := v3(0.25, 1, 0).Norm()
	u := v3(1, -0.25, 0).Norm()
	w := v3(0, 0, 1)
	at := func(a, b float64) V3 { return c.Add(u.Mul(a * s)).Add(w.Mul(b * s)).Add(n.Mul(0.012 * s)) }
	aer := 0.0
	switch kind {
	case 4, 5, 6, 7:
		aer = ancientShield(m, kind, at, n, s, pc, light, rim, st)
	case 8, 9:
		eaShield(m, st, kind, at, n, s, pc)
		return
	case 1:
		r := 0.085
		var pts, half []V3
		for i := 0; i < 14; i++ {
			a := float64(i) / 14 * 2 * math.Pi
			pts = append(pts, at(math.Cos(a)*r, math.Sin(a)*r))
		}
		m.Face(rim, pts...)
		for i := 0; i <= 7; i++ {
			a := float64(i)/14*2*math.Pi + math.Pi/2
			half = append(half, at(math.Cos(a)*r*0.86, math.Sin(a)*r*0.86).Add(n.Mul(0.003*s)))
		}
		m.Face(pc, half...)
		var half2 []V3
		for i := 7; i <= 14; i++ {
			a := float64(i)/14*2*math.Pi + math.Pi/2
			half2 = append(half2, at(math.Cos(a)*r*0.86, math.Sin(a)*r*0.86).Add(n.Mul(0.003*s)))
		}
		m.Face(light, half2...)
		m.SetMat(MatMetal)
		b := at(0, 0).Add(n.Mul(0.01 * s))
		m.Sphere(b.X, b.Y, b.Z, 0.022*s, 6, st.Metal)
	case 2:
		pts := []V3{at(-0.055, 0.1), at(0.055, 0.1), at(0.06, 0.03), at(0, -0.15), at(-0.06, 0.03)}
		m.Face(rim, pts...)
		in := []V3{at(-0.045, 0.09), at(0.045, 0.09), at(0.05, 0.03), at(0, -0.13), at(-0.05, 0.03)}
		for i := range in {
			in[i] = in[i].Add(n.Mul(0.003 * s))
		}
		m.Face(pc, in...)

		if st.Emblem != eNone {
			break
		}
		m.Face(light, at(-0.008, 0.08).Add(n.Mul(0.005*s)), at(0.008, 0.08).Add(n.Mul(0.005*s)), at(0.008, -0.1).Add(n.Mul(0.005*s)), at(-0.008, -0.1).Add(n.Mul(0.005*s)))
		m.Face(light, at(-0.045, 0.035).Add(n.Mul(0.005*s)), at(0.045, 0.035).Add(n.Mul(0.005*s)), at(0.045, 0.02).Add(n.Mul(0.005*s)), at(-0.045, 0.02).Add(n.Mul(0.005*s)))
	case 3:
		m.Face(rim, at(-0.07, 0.13), at(0.07, 0.13), at(0.07, -0.13), at(-0.07, -0.13))
		m.Face(pc, at(-0.06, 0.12).Add(n.Mul(0.003*s)), at(0.06, 0.12).Add(n.Mul(0.003*s)), at(0.06, -0.12).Add(n.Mul(0.003*s)), at(-0.06, -0.12).Add(n.Mul(0.003*s)))
		m.Face(light, at(-0.06, 0.02).Add(n.Mul(0.005*s)), at(0.06, 0.02).Add(n.Mul(0.005*s)), at(0.06, -0.02).Add(n.Mul(0.005*s)), at(-0.06, -0.02).Add(n.Mul(0.005*s)))
		m.SetMat(MatMetal)
		b := at(0, 0).Add(n.Mul(0.01 * s))
		m.Sphere(b.X, b.Y, b.Z, 0.02*s, 6, st.Metal)
	}
	if st.Emblem != eNone && (kind < 4 || aer > 0) {
		er := map[int]float64{1: 0.065, 2: 0.055, 3: 0.075}[kind]
		if kind >= 4 {
			er = aer
		}
		ec := st.EmCol
		if ec == (RGB{}) {
			ec = light
		}
		emblemOn(m, st.Emblem, ec, func(a, b float64) V3 { return at(a, b).Add(n.Mul(0.007 * s)) }, er)
	}
}

func helmet(m *Mesh, st *ArtStyle, l Look, head V3, s float64, pc RGB) {
	metal := st.Metal.Mix(hexc(0xffffff), 0.08)
	m.SetMat(MatMetal)
	if l.Armor > 0.4 && l.Helm != HelmTurban && l.Helm != HelmNone && l.Helm != HelmFeather && l.Helm != HelmStraw && !ancientHelm(l.Helm) && !eaHelm(l.Helm) && !softHelm(l.Helm) && l.EA == eaNone {

		m.Lathe(head.X-0.005*s, head.Y, head.Z-0.07*s, 0.08*s, [][2]float64{{0, 0.062 * s}, {0.5, 0.057 * s}, {1, 0.054 * s}}, 9, metal.Scale(0.78), false)
	}
	switch l.Helm {
	case HelmKettle:
		m.Lathe(head.X, head.Y, head.Z+0.005*s, 0.075*s, [][2]float64{{0, 0.105 * s}, {0.12, 0.095 * s}, {0.18, 0.058 * s}, {0.8, 0.05 * s}, {1, 0.012 * s}}, 12, metal, false)
	case HelmNasal, HelmConical:
		m.Lathe(head.X, head.Y, head.Z-0.005*s, 0.13*s, [][2]float64{{0, 0.058 * s}, {0.35, 0.056 * s}, {1, 0.004 * s}}, 10, metal, false)
		m.Lathe(head.X, head.Y, head.Z-0.008*s, 0.012*s, [][2]float64{{0, 0.06 * s}, {1, 0.06 * s}}, 10, metal.Scale(0.8), false)
		if l.Helm == HelmNasal {
			m.Box(head.X+0.055*s, head.Y-0.006*s, head.Z-0.04*s, head.X+0.062*s, head.Y+0.006*s, head.Z+0.0*s, metal, metal)
		}
	case HelmGreat:
		m.Lathe(head.X, head.Y, head.Z-0.07*s, 0.145*s, [][2]float64{{0, 0.066 * s}, {0.8, 0.064 * s}, {1, 0.05 * s}}, 12, metal, true)
		m.SetMat(MatFlat)
		m.Face(hexc(0x141414), head.Add(v3(0.067*s, -0.045*s, 0.005*s)), head.Add(v3(0.067*s, 0.045*s, 0.005*s)), head.Add(v3(0.067*s, 0.045*s, 0.018*s)), head.Add(v3(0.067*s, -0.045*s, 0.018*s)))
		m.Face(hexc(0xd8b040), head.Add(v3(0.068*s, -0.005*s, -0.06*s)), head.Add(v3(0.068*s, 0.005*s, -0.06*s)), head.Add(v3(0.068*s, 0.005*s, 0.0)), head.Add(v3(0.068*s, -0.005*s, 0.0)))
	case HelmTurban:
		m.SetMat(MatCloth)
		tc := hexc(0xf2eee2).Mix(pc, 0.18)
		if st.Civ == "Gurjaras" {
			tc = hexc(0xd8902a).Mix(pc, 0.15)
		}
		m.Lathe(head.X-0.005*s, head.Y, head.Z+0.0*s, 0.09*s, [][2]float64{{0, 0.064 * s}, {0.25, 0.078 * s}, {0.55, 0.08 * s}, {0.85, 0.06 * s}, {1, 0.02 * s}}, 12, tc, false)
		m.Lathe(head.X-0.005*s, head.Y, head.Z+0.03*s, 0.015*s, [][2]float64{{0, 0.079 * s}, {1, 0.081 * s}}, 12, tc.Scale(0.85), false)
		m.SetMat(MatFlat)
		m.Sphere(head.X+0.074*s, head.Y, head.Z+0.045*s, 0.012*s, 5, hexc(0xc83a3a))
	case HelmKabuto:
		k := hexc(0x2a2a30)
		m.Lathe(head.X, head.Y, head.Z-0.04*s, 0.12*s, [][2]float64{{0, 0.11 * s}, {0.15, 0.095 * s}, {0.3, 0.064 * s}, {0.85, 0.05 * s}, {1, 0.01 * s}}, 12, k, false)
		m.SetMat(MatFlat)
		m.Face(hexc(0xe0b840), head.Add(v3(0.05*s, 0, 0.04*s)), head.Add(v3(0.075*s, -0.07*s, 0.14*s)), head.Add(v3(0.064*s, 0, 0.07*s)), head.Add(v3(0.075*s, 0.07*s, 0.14*s)))
	case HelmFeather:
		m.SetMat(MatFlat)
		m.Lathe(head.X, head.Y, head.Z+0.015*s, 0.035*s, [][2]float64{{0, 0.062 * s}, {1, 0.06 * s}}, 10, hexc(0xc8a040), false)
		for i := -3; i <= 3; i++ {
			a := float64(i) * 0.3
			p := head.Add(v3(-0.03*s, 0, 0.045*s))
			col := []RGB{hexc(0x2a9a5a), hexc(0xd83a2a), hexc(0xe8c040), hexc(0x2a6ab0)}[(i+3)%4]
			m.Face(col, p, p.Add(v3(-0.05*s, math.Sin(a)*0.12*s, 0.2*s)), p.Add(v3(-0.075*s, math.Sin(a)*0.12*s+0.025*s, 0.16*s)))
		}
	case HelmFur:
		m.SetMat(MatFur)
		m.Lathe(head.X, head.Y, head.Z-0.01*s, 0.11*s, [][2]float64{{0, 0.072 * s}, {0.3, 0.074 * s}, {0.7, 0.06 * s}, {1, 0.02 * s}}, 10, hexc(0x6a4a2a), false)
		m.SetMat(MatCloth)
		m.Cone(head.X, head.Y, head.Z+0.07*s, 0.06*s, 0.035*s, 8, pc.Mix(hexc(0x8a2a2a), 0.4))
	case HelmCap:
		m.SetMat(MatCloth)
		m.Lathe(head.X-0.005*s, head.Y, head.Z+0.008*s, 0.065*s, [][2]float64{{0, 0.06 * s}, {0.6, 0.05 * s}, {1, 0.02 * s}}, 10, pc.Mix(hexc(0x7a5a3a), 0.45), false)
	case HelmRoman:
		m.Lathe(head.X, head.Y, head.Z-0.01*s, 0.09*s, [][2]float64{{0, 0.07 * s}, {0.4, 0.062 * s}, {1, 0.02 * s}}, 10, metal.Mix(hexc(0xd8a840), 0.4), false)
		m.SetMat(MatFur)
		for i := 0; i < 5; i++ {
			x := -0.06 + float64(i)*0.03
			m.Face(hexc(0xb82a2a), head.Add(v3(x*s, -0.008*s, 0.07*s)), head.Add(v3(x*s, 0.008*s, 0.07*s)), head.Add(v3((x+0.015)*s, 0.008*s, 0.14*s)), head.Add(v3((x+0.015)*s, -0.008*s, 0.14*s)))
		}
	case HelmStraw:
		m.SetMat(MatThatch)
		m.Lathe(head.X, head.Y, head.Z+0.02*s, 0.07*s, [][2]float64{{0, 0.14 * s}, {0.2, 0.11 * s}, {1, 0.004 * s}}, 14, hexc(0xd8c070), false)
	}
	helmetExtra(m, l, head, s, metal, pc)
	if eaHelm(l.Helm) {
		eaHelmet(m, st, l, head, s, pc)
	}
	if l.Elite && l.Helm != HelmNone && l.Helm != HelmFeather && l.Helm != HelmStraw && !eaHelm(l.Helm) && !softHelm(l.Helm) {
		m.SetMat(MatMetal)
		m.Lathe(head.X, head.Y, head.Z+0.015*s, 0.014*s, [][2]float64{{0, 0.064 * s}, {1, 0.064 * s}}, 10, hexc(0xd8b040), false)
	}
	if l.Plume {
		m.SetMat(MatFur)
		p := head.Add(v3(-0.01*s, 0, 0.11*s))
		pl := pc.Mix(hexc(0xffffff), 0.25)
		m.Face(pl, p, p.Add(v3(-0.14*s, 0.01*s, 0.07*s)), p.Add(v3(-0.1*s, 0, -0.02*s)))
		m.Face(pl.Scale(0.85), p, p.Add(v3(-0.13*s, -0.02*s, 0.05*s)), p.Add(v3(-0.09*s, -0.01*s, -0.03*s)))
	}
	m.SetMat(MatFlat)
}

func weaponMesh(m *Mesh, st *ArtStyle, l Look, hand, handL V3, s, swing float64, pc RGB, rest bool, gz float64) {
	metal := st.Metal.Mix(hexc(0xffffff), 0.25)
	wood := hexc(0x6a4a2a)
	gold := hexc(0xd8b040)
	wl := l.WLen
	if wl == 0 {
		wl = 1
	}
	m.Begin(1)
	m.SetMat(MatMetal)

	a := -1.6 + swing*2.1
	dirQs := v3(math.Cos(a+math.Pi/2), -0.08, -math.Sin(a+math.Pi/2)).Norm()
	if rest {
		switch l.Weapon {
		case WSword, WScimitar, WKatana:
			dirQs = v3(0.45, -0.06, -0.89).Norm()
			if wl >= 1.4 {
				dirQs = v3(-0.3, 0.12, 0.95).Norm()
			}
			if gz < hand.Z-0.2*s {
				dirQs = v3(0.3, -0.04, 0.95).Norm()
			}
		case WSling:
			dirQs = v3(0.08, 0, -1).Norm()
		default:
			dirQs = v3(0.22, -0.05, 0.97).Norm()
		}
	}
	side := v3(0, 1, 0)
	blade := func(base, tip V3, w float64, col RGB, curve float64) {

		d := tip.Sub(base)
		nrm := d.Cross(side).Norm()
		if nrm.Len() == 0 {
			nrm = v3(0, 0, 1)
		}
		mid := lerp3(base, tip, 0.55).Add(nrm.Mul(curve * s))
		p1, p2 := base.Add(nrm.Mul(w*s)), base.Sub(nrm.Mul(w*s*0.6))
		q1, q2 := mid.Add(nrm.Mul(w*s*0.9)), mid.Sub(nrm.Mul(w*s*0.6))
		m.Face(col, p1, q1, tip, q2, p2)
		m.Face(col.Mix(hexc(0xffffff), 0.35), base, mid, tip)
	}
	switch l.Weapon {
	case WSword, WScimitar, WKatana:
		ln := 0.26 * s * wl
		curve := 0.0
		w := 0.011
		if l.Weapon == WScimitar {
			curve, w = 0.035, 0.014
		}
		if l.Weapon == WKatana {
			ln, curve, w = 0.3*s*wl, 0.015, 0.009
		}

		eaQs := l.EA != eaNone && (l.Weapon == WSword || l.Weapon == WKatana)
		if eaQs && l.Weapon == WSword {
			switch l.EA {
			case eaHan:
				curve, w = 0, 0.009
			case eaJapan:
				ln, curve, w = 0.28*s*wl, 0.015, 0.009
			default:
				curve, w = 0.022, 0.0105
			}
		}
		if wl >= 1.4 {
			w *= 1.25
		}
		tip := hand.Add(dirQs.Mul(ln))
		blade(hand.Add(dirQs.Mul(0.03*s)), tip, w, metal, curve)
		m.SetMat(MatFlat)
		gd := hand.Add(dirQs.Mul(0.025 * s))
		if eaQs {

			dark := hexc(0x2a2220)
			m.Rod(hand.Sub(dirQs.Mul(0.04*s)), gd, 0.008*s, 0.008*s, 4, dark)
			if l.EA == eaHan {
				m.Rod(gd.Add(v3(0, -0.014*s, 0)), gd.Add(v3(0, 0.014*s, 0)), 0.006*s, 0.006*s, 4, gold)
				c := hand.Sub(dirQs.Mul(0.058 * s))
				v := dirQs.Cross(side).Norm()
				var prev V3
				for i := 0; i <= 6; i++ {
					a := float64(i) / 6 * 2 * math.Pi
					p := c.Add(dirQs.Mul(math.Cos(a) * 0.014 * s)).Add(v.Mul(math.Sin(a) * 0.014 * s))
					if i > 0 {
						m.Rod(prev, p, 0.0035*s, 0.0035*s, 3, gold)
					}
					prev = p
				}
			} else {
				m.SetMat(MatMetal)
				m.LatheAxis(gd.Sub(dirQs.Mul(0.003*s)), dirQs, 0.006*s, [][2]float64{{0, 0.02 * s}, {1, 0.02 * s}}, 8, ternRGB(l.EA == eaJapan, hexc(0x2a2a2a), gold.Scale(0.85)), true)
			}
		} else {
			m.Rod(gd.Add(v3(0, -0.035*s, 0)), gd.Add(v3(0, 0.035*s, 0)), 0.008*s, 0.008*s, 4, ternRGB(l.Weapon == WKatana, hexc(0x2a2a2a), gold))
			m.Sphere(hand.X-dirQs.X*0.03*s, hand.Y-dirQs.Y*0.03*s, hand.Z-dirQs.Z*0.03*s, 0.011*s, 5, gold)
		}
	case WAxe, WMace, WClub:
		tip := hand.Add(dirQs.Mul(0.27 * s * wl))
		m.SetMat(MatPlank)
		m.Rod(hand.Add(dirQs.Mul(-0.05*s)), tip, 0.011*s, 0.012*s, 5, wood)
		m.SetMat(MatMetal)
		switch l.Weapon {
		case WAxe:
			back := tip.Add(dirQs.Mul(-0.03 * s))
			fw := v3(dirQs.Z, 0, -dirQs.X)
			if fw.X < 0 {
				fw = fw.Mul(-1)
			}
			m.Face(metal, tip, tip.Add(fw.Mul(0.05*s)).Add(dirQs.Mul(0.035*s)), tip.Add(fw.Mul(0.09*s)).Add(dirQs.Mul(0.01*s)), tip.Add(fw.Mul(0.085*s)).Add(dirQs.Mul(-0.075*s)), back.Add(fw.Mul(0.03*s)), back)
			m.Face(metal.Mix(hexc(0xffffff), 0.4), tip.Add(fw.Mul(0.085*s)).Add(dirQs.Mul(0.01*s)), tip.Add(fw.Mul(0.09*s)).Add(dirQs.Mul(0.01*s)), tip.Add(fw.Mul(0.09*s)).Add(dirQs.Mul(-0.07*s)), tip.Add(fw.Mul(0.085*s)).Add(dirQs.Mul(-0.07*s)))
		case WMace:
			m.Sphere(tip.X, tip.Y, tip.Z, 0.032*s, 8, metal)
			for i := 0; i < 6; i++ {
				ang := float64(i) / 6 * 2 * math.Pi
				o := v3(math.Cos(ang)*0.045*s, math.Sin(ang)*0.045*s, 0)
				m.Cone(tip.X+o.X, tip.Y+o.Y, tip.Z-0.01*s, 0.03*s, 0.008*s, 4, metal.Scale(0.85))
			}
		default:
			m.SetMat(MatPlank)
			m.Rod(tip.Add(dirQs.Mul(-0.1*s)), tip, 0.022*s, 0.032*s, 7, hexc(0x4a3424))

			for i := 0; i < 3; i++ {
				q := tip.Add(dirQs.Mul(-0.03 * s * float64(i)))
				m.SetMat(MatFlat)
				m.Face(hexc(0x1a1a22), q.Add(v3(0, 0.03*s, 0)), q.Add(v3(0, 0.055*s, 0.01*s)), q.Add(v3(0, 0.03*s, 0.025*s)))
			}
		}
	case WSpear, WPike, WLance, WHalberd, WJavelin:
		ln := map[Weapon]float64{WSpear: 0.6, WPike: 0.9, WLance: 0.75, WHalberd: 0.7, WJavelin: 0.42}[l.Weapon] * s * wl
		d := lerp3(v3(0.25, -0.05, 1).Norm(), v3(1, 0, 0.12).Norm(), swing).Norm()
		if l.Weapon == WLance {
			d = v3(1, -0.08, 0.3).Norm()
		}
		base := hand.Add(d.Mul(-ln * 0.35))
		if rest {

			d = v3(0.05, -0.02, 1).Norm()
			down := math.Min(hand.Z-gz, ln*0.7)
			base = hand.Add(d.Mul(-down / d.Z))
		}
		tip := base.Add(d.Mul(ln))
		m.SetMat(MatPlank)
		m.Rod(base, tip, 0.009*s, 0.008*s, 5, ternRGB(l.EA == eaJapan, hexc(0x2a2018), wood))
		m.SetMat(MatMetal)
		fw := v3(d.Z, 0, -d.X)
		if fw.X < 0 {
			fw = fw.Mul(-1)
		}
		eaW := l.EA != eaNone && (l.Weapon == WHalberd || l.Weapon == WLance)
		switch {
		case l.EA != eaNone && l.Weapon == WHalberd:
			switch l.EA {
			case eaHan:
				blade(tip, tip.Add(d.Mul(0.075*s)), 0.014, metal, 0)
				m.Face(metal, tip.Add(d.Mul(-0.004*s)), tip.Add(fw.Mul(0.068*s)).Add(d.Mul(0.012*s)), tip.Add(fw.Mul(0.072*s)).Add(d.Mul(-0.006*s)), tip.Add(d.Mul(-0.026*s)))
			case eaJapan:
				blade(tip, tip.Add(d.Mul(0.13*s)), 0.015, metal, 0.022)
			default:
				blade(tip, tip.Add(d.Mul(0.13*s)), 0.026, metal, 0.03)
			}
		case l.EA != eaNone && l.Weapon == WLance:

			blade(tip, tip.Add(d.Mul(0.075*s)), 0.016, metal, 0)
			m.SetMat(MatPlank)
			t0 := tip.Add(d.Mul(-0.02 * s)).Add(fw.Mul(0.014 * s))
			m.Rod(t0, t0.Add(d.Mul(-0.1*s)), 0.013*s, 0.013*s, 6, hexc(0x7a5a3a))
			m.SetMat(MatFlat)
			m.Rod(t0.Add(d.Mul(-0.04*s)), t0.Add(d.Mul(-0.055*s)), 0.0145*s, 0.0145*s, 6, hexc(0xa82a24))
		case l.EA == eaJapan:
			blade(tip, tip.Add(d.Mul(0.1*s)), 0.013, metal, 0)
		default:
			blade(tip, tip.Add(d.Mul(0.075*s)), 0.016, metal, 0)
		}
		if l.EA != eaNone && l.EA != eaJapan && l.EA != eaHan {

			m.SetMat(MatFur)
			m.LatheAxis(tip.Add(d.Mul(-0.042*s)), d, 0.042*s, [][2]float64{{0, 0.024 * s}, {0.6, 0.016 * s}, {1, 0.006 * s}}, 7, hexc(0xc8241c), true)
			m.SetMat(MatMetal)
		}
		switch {
		case eaW:
		case l.Weapon == WHalberd:
			m.Face(metal, tip, tip.Add(fw.Mul(0.07*s)).Add(d.Mul(0.02*s)), tip.Add(fw.Mul(0.075*s)).Add(d.Mul(-0.08*s)), tip.Add(d.Mul(-0.06*s)))
		case l.Weapon == WLance:
			m.SetMat(MatCloth)
			p := tip.Add(d.Mul(-0.03 * s))
			m.Face(pc, p, p.Add(d.Mul(-0.14*s)), p.Add(d.Mul(-0.1*s)).Add(v3(0, 0.02*s, -0.06*s)))
			m.SetMat(MatMetal)
			g := hand.Add(d.Mul(0.02 * s))
			m.Lathe(g.X, g.Y, g.Z-0.03*s, 0.05*s, [][2]float64{{0, 0.01 * s}, {1, 0.035 * s}}, 8, metal, false)
		}
	case WBow, WLongbow:
		h := 0.2 * s * wl
		if l.Weapon == WLongbow {
			h = 0.32 * s
		}
		c := handL.Add(v3(0.01*s, 0, 0.01*s))
		hT, hB := h, h
		if l.EA == eaJapan {
			hT, hB = 0.36*s, 0.18*s
		}
		top := c.Add(v3(-0.035*s, 0, hT))
		bot := c.Add(v3(-0.035*s, 0, -hB))
		m.SetMat(MatPlank)
		k := 6
		var prev V3
		for i := 0; i <= k; i++ {
			t := float64(i)/float64(k)*2 - 1
			p := c.Add(v3(0.03*s*(1-t*t)-0.035*s*t*t, 0, ternF(t > 0, hT, hB)*t))
			if l.Weapon == WBow {
				p = p.Add(v3(-0.015*s*math.Abs(t*t*t), 0, 0))
			}
			if i > 0 {
				m.Rod(prev, p, 0.008*s, 0.008*s, 4, wood.Scale(0.85))
			}
			prev = p
		}
		m.SetMat(MatFlat)
		nock := hand.Add(v3(-0.01*s, -0.02*s, 0))
		qb := hand.Add(v3(-0.12*s, 0.0, -0.05*s))
		if rest {

			nock = lerp3(top, bot, 0.5)
			qb = hand.Add(v3(-0.12*s, 0.02*s, 0.13*s))
		}
		m.Rod(top, nock, 0.002*s, 0.002*s, 3, hexc(0xe8e4d8))
		m.Rod(nock, bot, 0.002*s, 0.002*s, 3, hexc(0xe8e4d8))
		if !rest {

			m.Rod(nock, c.Add(v3(0.06*s, 0, 0)), 0.003*s, 0.003*s, 3, hexc(0xb89a6a))
		}

		m.SetMat(MatCloth)
		m.Rod(qb, qb.Add(v3(-0.03*s, 0.02*s, 0.17*s)), 0.022*s, 0.024*s, 6, hexc(0x6a4a2a))
	case WCrossbow:
		c := lerp3(hand, handL, 0.5).Add(v3(0.02*s, 0, 0.02*s))
		k := s * wl
		m.SetMat(MatPlank)
		m.Box(c.X-0.13*k, c.Y-0.013*k, c.Z-0.014*k, c.X+0.1*k, c.Y+0.013*k, c.Z+0.012*k, wood, wood.Scale(1.1))
		m.SetMat(MatMetal)
		pr := c.Add(v3(0.08*k, 0, 0.005*k))
		m.Rod(pr.Add(v3(-0.02*k, -0.11*k, 0)), pr, 0.007*k, 0.008*k, 4, metal.Scale(0.8))
		m.Rod(pr, pr.Add(v3(-0.02*k, 0.11*k, 0)), 0.008*k, 0.007*k, 4, metal.Scale(0.8))
		if l.Repeater {

			m.SetMat(MatPlank)
			m.Box(c.X-0.07*k, c.Y-0.012*k, c.Z+0.012*k, c.X+0.07*k, c.Y+0.012*k, c.Z+0.06*k, wood.Scale(0.9), wood.Scale(1.15))
			m.Rod(c.Add(v3(-0.06*k, 0, 0.04*k)), c.Add(v3(-0.14*k, 0, -0.03*k)), 0.007*k, 0.007*k, 4, wood)
			m.SetMat(MatMetal)
		}
		if wl > 1.2 {

			m.LatheAxis(c.Add(v3(-0.13*k, -0.03*k, 0)), v3(0, 1, 0), 0.06*k, [][2]float64{{0, 0.018 * k}, {1, 0.018 * k}}, 6, metal.Scale(0.7), true)
		}
		m.SetMat(MatFlat)
		m.Rod(pr.Add(v3(-0.02*k, -0.11*k, 0)), c.Add(v3(-0.03*k, 0, 0.01*k)), 0.002*s, 0.002*s, 3, hexc(0xe8e4d8))
		m.Rod(pr.Add(v3(-0.02*k, 0.11*k, 0)), c.Add(v3(-0.03*k, 0, 0.01*k)), 0.002*s, 0.002*s, 3, hexc(0xe8e4d8))
	case WGun:
		c := lerp3(hand, handL, 0.5).Add(v3(0, 0, 0.03*s))
		d := v3(1, 0, 0.12).Norm()
		if rest {
			d = v3(0.55, -0.1, 0.83).Norm()
		}
		m.SetMat(MatMetal)
		m.Rod(c.Add(d.Mul(-0.06*s)), c.Add(d.Mul(0.3*s)), 0.011*s, 0.01*s, 6, hexc(0x3a3a3c))
		m.SetMat(MatPlank)
		m.Rod(c.Add(d.Mul(-0.17*s)).Add(v3(0, 0, -0.02*s)), c.Add(d.Mul(0.02*s)), 0.02*s, 0.014*s, 5, wood)
		if swing > 0.6 {
			m.SetMat(MatFlat)
			mz := c.Add(d.Mul(0.32 * s))
			m.Glow(hexc(0xffd060), mz, mz.Add(v3(0.06*s, -0.02*s, 0.01*s)), mz.Add(v3(0.06*s, 0.02*s, 0.01*s)))
		}
	case WSling:
		m.SetMat(MatFlat)
		m.Rod(hand, hand.Add(dirQs.Mul(0.16*s)), 0.004*s, 0.004*s, 3, hexc(0xc8b080))
		p := hand.Add(dirQs.Mul(0.16 * s))
		m.Sphere(p.X, p.Y, p.Z, 0.02*s, 5, hexc(0x8a8a8a))
	case WTool:

		tip := hand.Add(dirQs.Mul(0.23 * s))
		m.SetMat(MatPlank)
		m.Rod(hand.Add(dirQs.Mul(-0.05*s)), tip, 0.01*s, 0.01*s, 5, wood)
		m.SetMat(MatMetal)
		fw := v3(dirQs.Z, 0, -dirQs.X)
		if fw.X < 0 {
			fw = fw.Mul(-1)
		}
		m.Face(metal.Scale(0.85), tip, tip.Add(fw.Mul(0.06*s)).Add(dirQs.Mul(0.01*s)), tip.Add(fw.Mul(0.065*s)).Add(dirQs.Mul(-0.05*s)), tip.Add(dirQs.Mul(-0.035*s)))
	case WStaff:
		m.SetMat(MatPlank)
		bot := hand.Add(v3(0, 0, -0.3*s))
		if rest && hand.Z-gz > 0.3*s {
			bot.Z = gz
		}
		m.Rod(bot, hand.Add(v3(0.01*s, 0, 0.22*s)), 0.011*s, 0.01*s, 5, wood)
		m.SetMat(MatMetal)
		t := hand.Add(v3(0.01*s, 0, 0.22*s))
		m.Rod(t.Add(v3(0, -0.03*s, 0)), t.Add(v3(0, 0.03*s, 0)), 0.006*s, 0.006*s, 4, gold)
		m.Rod(t, t.Add(v3(0, 0, 0.05*s)), 0.006*s, 0.006*s, 4, gold)
	case WTorch:
		tip := hand.Add(dirQs.Mul(0.2 * s))
		m.SetMat(MatPlank)
		m.Rod(hand, tip, 0.012*s, 0.015*s, 5, wood)
		m.SetMat(MatFlat)
		m.Glow(hexc(0xff9020), tip.Add(v3(-0.035*s, 0, 0)), tip.Add(v3(0.035*s, 0, 0)), tip.Add(v3(0, 0, 0.11*s)))
		m.Glow(hexc(0xffe080), tip.Add(v3(-0.015*s, 0, 0.01*s)), tip.Add(v3(0.015*s, 0, 0.01*s)), tip.Add(v3(0, 0, 0.06*s)))
	case WChakram:
		m.LatheAxis(hand.Add(v3(0.03*s, 0, 0.06*s)), v3(0, 1, 0.2), 0.01*s, [][2]float64{{0, 0.06 * s}, {1, 0.06 * s}}, 12, metal, true)
	case WWhip:
		p := hand
		for i := 0; i < 5; i++ {
			q := p.Add(v3(0.06*s, -0.02*s+float64(i%2)*0.04*s, -0.02*s+swing*0.04*s))
			m.Rod(p, q, 0.005*s, 0.005*s, 3, metal)
			p = q
		}
	}
	m.SetMat(MatFlat)
}

func (m *Mesh) drape(x0, x1, cz, ry, rz, a0, bottom float64, c, trim RGB) {
	m.drapeM(MatCloth, x0, x1, cz, ry, rz, a0, bottom, c, trim)
}

func (m *Mesh) drapeM(mat Mat, x0, x1, cz, ry, rz, a0, bottom float64, c, trim RGB) {
	old := m.SetMat(mat)
	nA, nX := 10, 4
	pt := func(x, a float64) V3 {

		t := (x - x0) / (x1 - x0)
		k := 1 - 0.18*math.Pow(2*t-1, 2)
		return v3(x, math.Sin(a)*ry*k, cz+math.Cos(a)*rz*k)
	}
	for i := 0; i < nA; i++ {
		a := -a0 + 2*a0*float64(i)/float64(nA)
		b := -a0 + 2*a0*float64(i+1)/float64(nA)
		for j := 0; j < nX; j++ {
			xa := x0 + (x1-x0)*float64(j)/float64(nX)
			xb := x0 + (x1-x0)*float64(j+1)/float64(nX)
			m.Face(c, pt(xa, a), pt(xb, a), pt(xb, b), pt(xa, b))
		}
	}
	for _, sd := range []float64{-1, 1} {
		for j := 0; j < nX; j++ {
			xa := x0 + (x1-x0)*float64(j)/float64(nX)
			xb := x0 + (x1-x0)*float64(j+1)/float64(nX)
			ta, tb := pt(xa, sd*a0), pt(xb, sd*a0)
			ba, bb := v3(ta.X, ta.Y*1.04, bottom), v3(tb.X, tb.Y*1.04, bottom)
			m.Face(c.Scale(0.92), ta, tb, bb, ba)

			m.SetMat(MatFlat)
			o := v3(0, sd*0.004, 0)
			m.Face(trim, ba.Add(o).Add(v3(0, 0, 0.025)), bb.Add(o).Add(v3(0, 0, 0.025)), bb.Add(o), ba.Add(o))
			m.SetMat(mat)
		}
	}
	m.SetMat(old)
}

func horseMesh(m *Mesh, coat RGB, barding bool, pc RGB, walk float64, s float64) V3 {
	old := m.SetMat(MatFur)
	defer m.SetMat(old)
	s *= 1.14
	P := func(x, y, z float64) V3 { return v3(x*s, y*s, z*s) }
	leg := coat.Scale(0.82)
	mane := coat.Scale(0.45)
	hoof := hexc(0x2a221a)
	h := 0.31

	for _, lg := range [][3]float64{{0.17, 0.06, 1}, {0.17, -0.06, -1}, {-0.16, 0.06, -1}, {-0.16, -0.06, 1}} {
		m.Begin(1)
		a := walk * lg[2] * 0.38
		top := P(lg[0], lg[1], h+0.02)
		knee := top.Add(v3(math.Sin(a)*0.15*s, 0, -math.Cos(a)*0.15*s))
		bend := math.Max(0, -a) * 0.9
		if lg[0] < 0 {
			bend = math.Max(0, a) * -0.5
		}
		foot := knee.Add(v3(math.Sin(a+bend)*0.14*s, 0, -math.Cos(a+bend)*0.14*s))
		if foot.Z < 0.02*s {
			foot.Z = 0.02 * s
		}
		m.SetMat(MatFur)
		lk := ternF(hdModels, 1.3, 1)
		m.Rod(top, knee, 0.03*s*lk, 0.02*s*lk, 6, leg)
		m.Rod(knee, foot, 0.017*s*lk, 0.015*s*lk, 6, leg.Scale(0.9))
		m.SetMat(MatFlat)
		m.Frustum(foot.X, foot.Y, foot.Z-0.022*s, 0.025*s, 0.021*s, 0.016*s, 6, hoof)
	}
	bc := coat
	m.Begin(1)
	m.SetMat(MatFur)

	m.Ellipsoid(P(-0.24, 0, h+0.1), P(0.25, 0, h+0.1), 0.105*s, 12, bc)
	m.Sphere(0.18*s, 0, (h+0.105)*s, 0.1*s, 10, bc)
	m.Sphere(-0.17*s, 0, (h+0.12)*s, 0.108*s, 10, bc)

	m.Begin(1)
	n0, n1 := P(0.22, 0, h+0.15), P(0.34, 0, h+0.34)
	m.Rod(n0, n1, 0.058*s, 0.038*s, 8, bc)
	m.SetMat(MatFur)
	for i := 0; i < 5; i++ {
		t := float64(i) / 5
		p := lerp3(n0, n1, t).Add(v3(-0.04*s, 0, 0.04*s))
		q := lerp3(n0, n1, t+0.22).Add(v3(-0.04*s, 0, 0.045*s))
		m.Face(mane, p.Add(v3(0, -0.012*s, 0)), q.Add(v3(0, -0.012*s, 0)), q.Add(v3(-0.04*s, 0, -0.03*s)), p.Add(v3(-0.04*s, 0, -0.03*s)))
		m.Face(mane, p.Add(v3(0, 0.012*s, 0)), q.Add(v3(0, 0.012*s, 0)), q.Add(v3(-0.04*s, 0, -0.03*s)), p.Add(v3(-0.04*s, 0, -0.03*s)))
	}

	m.Begin(1)
	hd := P(0.35, 0, h+0.36)
	m.Ellipsoid(hd.Add(v3(-0.03*s, 0, 0.01*s)), hd.Add(v3(0.13*s, 0, -0.06*s)), 0.036*s, 8, bc)
	m.Sphere(hd.X+0.12*s, hd.Y, hd.Z-0.055*s, 0.028*s, 7, bc.Scale(0.75))
	for _, d := range []float64{-1, 1} {
		m.Cone(hd.X-0.01*s, hd.Y+d*0.018*s, hd.Z+0.02*s, 0.05*s, 0.012*s, 4, bc.Scale(0.9))
		m.SetMat(MatFlat)
		m.Sphere(hd.X+0.03*s, hd.Y+d*0.031*s, hd.Z-0.0*s, 0.007*s, 4, hexc(0x0a0a0a))
		m.SetMat(MatFur)
	}

	m.SetMat(MatFlat)
	m.Rod(hd.Add(v3(0.1*s, -0.03*s, -0.05*s)), P(0.08, -0.07, h+0.22), 0.003*s, 0.003*s, 3, hexc(0x3a2414))
	m.Rod(hd.Add(v3(0.1*s, 0.03*s, -0.05*s)), P(0.08, 0.07, h+0.22), 0.003*s, 0.003*s, 3, hexc(0x3a2414))

	m.Begin(1)
	m.SetMat(MatFur)
	tw := walk * 0.03
	m.Rod(P(-0.27, 0, h+0.16), P(-0.36, tw, h+0.02), 0.026*s, 0.016*s, 6, mane)
	m.Rod(P(-0.36, tw, h+0.02), P(-0.38, tw*1.5, h-0.12), 0.016*s, 0.006*s, 6, mane)

	m.Begin(1)
	m.SetMat(MatCloth)
	cloth := pc
	if barding && horseKit.lam != (RGB{}) {
		lamellarBarding(m, s, h, hd, n0, n1, horseKit.lam, horseKit.lace)
	} else if barding {

		m.drape(-0.3*s, 0.3*s, (h+0.1)*s, 0.122*s, 0.12*s, 1.75, (h-0.1)*s, cloth, hexc(0xd8b040))
		m.SetMat(MatMetal)

		m.Ellipsoid(hd.Add(v3(0.0, 0, 0.015*s)), hd.Add(v3(0.12*s, 0, -0.045*s)), 0.038*s, 8, hexc(0xb8b8c0))
	} else {

		m.drape(-0.1*s, 0.08*s, (h+0.1)*s, 0.112*s, 0.112*s, 1.2, (h+0.05)*s, cloth, hexc(0xe0c050))
		if horseKit.tassel {
			eaTack(m, s, h)
		}
	}
	m.SetMat(MatFlat)
	m.Box(-0.08*s, -0.07*s, (h+0.2)*s, 0.07*s, 0.07*s, (h+0.23)*s, hexc(0x5a3a1e), hexc(0x6a4424))
	if hdModels {
		hdHorse(m, s, h, hd, bc, mane, pc, barding)
	}
	return P(-0.01, 0, h+0.23)
}

func camelMesh(m *Mesh, walk float64, s float64) V3 {
	old := m.SetMat(MatFur)
	defer m.SetMat(old)
	P := func(x, y, z float64) V3 { return v3(x*s, y*s, z*s) }
	coat := hexc(0xc8a46a)
	h := 0.4
	for _, lg := range [][3]float64{{0.16, 0.06, 1}, {0.16, -0.06, -1}, {-0.15, 0.06, -1}, {-0.15, -0.06, 1}} {
		m.Begin(1)
		a := walk * lg[2] * 0.35
		top := P(lg[0], lg[1], h)
		knee := top.Add(v3(math.Sin(a)*0.2*s, 0, -math.Cos(a)*0.2*s))
		foot := knee.Add(v3(math.Sin(a*0.5)*0.19*s, 0, -math.Cos(a*0.5)*0.19*s))
		m.Rod(top, knee, 0.026*s, 0.018*s, 6, coat.Scale(0.88))
		m.Rod(knee, foot, 0.016*s, 0.016*s, 6, coat.Scale(0.85))
		m.Sphere(foot.X+0.01*s, foot.Y, foot.Z+0.008*s, 0.022*s, 6, coat.Scale(0.7))
	}
	m.Begin(1)
	m.Ellipsoid(P(-0.22, 0, h+0.06), P(0.22, 0, h+0.06), 0.1*s, 12, coat)
	m.Sphere(-0.03*s, 0, (h+0.16)*s, 0.09*s, 10, coat.Scale(1.04))

	m.SetMat(MatCloth)
	for _, d := range []float64{-1, 1} {
		m.Face(hexc(0xa83a2a), P(-0.14, d*0.09, h+0.18), P(0.08, d*0.09, h+0.18), P(0.07, d*0.11, h+0.02), P(-0.13, d*0.11, h+0.02))
	}
	m.SetMat(MatFur)

	m.Begin(1)
	n0, n1, n2 := P(0.2, 0, h+0.08), P(0.32, 0, h+0.15), P(0.33, 0, h+0.38)
	m.Rod(n0, n1, 0.045*s, 0.035*s, 7, coat)
	m.Rod(n1, n2, 0.035*s, 0.03*s, 7, coat)
	m.Ellipsoid(n2.Add(v3(-0.02*s, 0, 0.02*s)), n2.Add(v3(0.12*s, 0, -0.02*s)), 0.032*s, 8, coat)
	m.Rod(P(-0.22, 0, h+0.1), P(-0.27, 0, h-0.08), 0.012*s, 0.006*s, 4, coat.Scale(0.6))
	return P(-0.05, 0, h+0.24)
}

func elephantMesh(m *Mesh, walk float64, s float64, howdah int, st *ArtStyle, pc RGB) V3 {
	old := m.SetMat(MatRock)
	defer m.SetMat(old)
	P := func(x, y, z float64) V3 { return v3(x*s, y*s, z*s) }
	skin := hexc(0x8a8680)
	h := 0.44
	for _, lg := range [][3]float64{{0.2, 0.12, 1}, {0.2, -0.12, -1}, {-0.22, 0.12, -1}, {-0.22, -0.12, 1}} {
		m.Begin(1)
		a := walk * lg[2] * 0.22
		top := P(lg[0], lg[1], h)
		foot := top.Add(v3(math.Sin(a)*h*s, 0, -math.Cos(a)*h*s))
		m.Rod(top, foot, 0.068*s, 0.06*s, 9, skin.Scale(0.92))
		m.SetMat(MatFlat)
		for _, t := range []float64{-0.5, 0, 0.5} {
			m.Sphere(foot.X+0.055*s, foot.Y+t*0.06*s, foot.Z+0.015*s, 0.012*s, 4, hexc(0xe8e0d0))
		}
		m.SetMat(MatRock)
	}
	m.Begin(1)
	m.Ellipsoid(P(-0.36, 0, h+0.14), P(0.32, 0, h+0.16), 0.23*s, 14, skin)

	m.Begin(1)
	m.Sphere(0.38*s, 0, (h+0.27)*s, 0.15*s, 12, skin)
	for _, d := range []float64{-1, 1} {
		var ear []V3
		for i := 0; i < 8; i++ {
			a := float64(i) / 7 * math.Pi
			ear = append(ear, P(0.3-0.06*math.Sin(a), d*(0.12+0.16*math.Sin(a)), h+0.38-0.3*float64(i)/7))
		}
		m.Face(skin.Scale(0.88), ear...)
		m.SetMat(MatFlat)
		m.Rod(P(0.44, d*0.06, h+0.16), P(0.6, d*0.09, h+0.1), 0.022*s, 0.006*s, 6, hexc(0xf0ead8))
		m.SetMat(MatRock)
	}
	trunk := []V3{P(0.5, 0, h+0.25), P(0.57, 0, h+0.05), P(0.6, 0, h-0.15), P(0.62+walk*0.02, 0, h-0.33)}
	for i := 0; i+1 < len(trunk); i++ {
		r0 := 0.055 - float64(i)*0.012
		m.Rod(trunk[i], trunk[i+1], r0*s, (r0-0.012)*s, 8, skin.Scale(0.95))
	}
	m.Rod(P(-0.38, 0, h+0.2), P(-0.44, 0, h-0.05), 0.014*s, 0.008*s, 4, skin.Scale(0.8))

	m.Begin(1)
	m.SetMat(MatCloth)
	m.drape(-0.26*s, 0.22*s, (h+0.14)*s, 0.24*s, 0.24*s, 1.35, (h+0.02)*s, pc, hexc(0xd8b040))
	if howdah > 0 {
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Box(-0.17*s, -0.15*s, (h+0.37)*s, 0.13*s, 0.15*s, (h+0.52)*s, st.Wood, st.Wood.Scale(1.1))
		for _, c := range [][2]float64{{-0.16, -0.14}, {0.12, -0.14}, {-0.16, 0.14}, {0.12, 0.14}} {
			m.Rod(P(c[0], c[1], h+0.52), P(c[0], c[1], h+0.72), 0.01*s, 0.01*s, 4, st.Wood)
		}
		m.SetMat(MatCloth)
		m.Pyramid(-0.19*s, -0.17*s, 0.15*s, 0.17*s, (h+0.72)*s, 0.12*s, pc.Mix(hexc(0xd8b040), 0.3))
		if howdah == 2 {
			m.SetMat(MatPlank)
			m.Rod(P(-0.05, -0.2, h+0.62), P(-0.05, 0.2, h+0.62), 0.015*s, 0.015*s, 4, st.Wood)
			m.Box(-0.2*s, -0.02*s, (h+0.56)*s, 0.3*s, 0.02*s, (h+0.6)*s, st.Wood, st.Wood)
		}
		return P(-0.02, 0, h+0.38)
	}
	return P(0.12, 0, h+0.37)
}

func wheel(m *Mesh, c V3, r float64, col RGB) {
	old := m.SetMat(MatPlank)
	m.Begin(1)
	n := 12
	for i := 0; i < n; i++ {
		a0 := float64(i) / float64(n) * 2 * math.Pi
		a1 := float64(i+1) / float64(n) * 2 * math.Pi
		p0 := c.Add(v3(math.Cos(a0)*r, 0, math.Sin(a0)*r))
		p1 := c.Add(v3(math.Cos(a1)*r, 0, math.Sin(a1)*r))
		q0 := c.Add(v3(math.Cos(a0)*r*0.8, 0, math.Sin(a0)*r*0.8))
		q1 := c.Add(v3(math.Cos(a1)*r*0.8, 0, math.Sin(a1)*r*0.8))
		for _, dy := range []float64{-0.012, 0.012} {
			o := v3(0, dy, 0)
			m.Face(col, p0.Add(o), p1.Add(o), q1.Add(o), q0.Add(o))
		}
		m.Face(col.Scale(0.85), p0.Add(v3(0, -0.012, 0)), p1.Add(v3(0, -0.012, 0)), p1.Add(v3(0, 0.012, 0)), p0.Add(v3(0, 0.012, 0)))
	}
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * math.Pi
		m.Rod(c.Add(v3(math.Cos(a)*r*0.82, 0, math.Sin(a)*r*0.82)), c.Add(v3(-math.Cos(a)*r*0.82, 0, -math.Sin(a)*r*0.82)), r*0.06, r*0.06, 4, col.Scale(0.9))
	}
	m.SetMat(MatMetal)
	m.LatheAxis(c.Add(v3(0, -0.02, 0)), v3(0, 1, 0), 0.04, [][2]float64{{0, r * 0.18}, {1, r * 0.18}}, 8, hexc(0x4a4a4a), true)
	m.SetMat(old)
}

func siegeMesh(m *Mesh, kind string, st *ArtStyle, pc RGB, anim float64, tier int) {
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	wood := st.Wood.Mix(hexc(0x8a6a44), 0.3)
	iron := hexc(0x4a4a4e)
	switch kind {
	case "hwacha":
		hwachaMesh(m, st, pc, anim, tier)
	case "ram":
		for _, x := range []float64{-0.22, 0.22} {
			for _, y := range []float64{-0.17, 0.17} {
				wheel(m, v3(x, y, 0.09), 0.09, wood.Scale(0.8))
			}
		}
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Box(-0.32, -0.15, 0.09, 0.32, 0.15, 0.32, wood, wood)

		switch {
		case tier >= 2:
			m.SetMat(MatMetal)
			m.GableX(-0.32, -0.17, 0.32, 0.17, 0.32, 0.24, 0.05, hexc(0x5a5a60), wood)
			for _, x := range []float64{-0.24, -0.08, 0.08, 0.24} {
				m.Sphere(x, 0.11, 0.42, 0.012, 4, hexc(0x2a2a2a))
			}
		case tier == 1:
			m.SetMat(MatPlank)
			m.GableX(-0.32, -0.17, 0.32, 0.17, 0.32, 0.23, 0.045, wood.Scale(0.8), wood)
			m.SetMat(MatMetal)
			for _, x := range []float64{-0.2, 0.0, 0.2} {
				m.Face(iron, v3(x-0.02, 0.215, 0.3), v3(x+0.02, 0.215, 0.3), v3(x+0.02, 0, 0.555), v3(x-0.02, 0, 0.555))
			}
		default:
			m.SetMat(MatFur)
			m.GableX(-0.32, -0.17, 0.32, 0.17, 0.32, 0.22, 0.04, hexc(0x7a5a3a), wood)
		}
		m.SetMat(MatFlat)
		m.Flag(-0.28, 0, 0.5, 0.3, pc)
		m.Begin(1)
		m.SetMat(MatLog)
		m.Rod(v3(0.1+anim*0.1, 0, 0.22), v3(0.5+anim*0.1, 0, 0.22), 0.055, 0.055, 8, wood.Scale(0.85))
		m.SetMat(MatMetal)
		m.Lathe(0.5+anim*0.1, 0, 0.16, 0.12, [][2]float64{{0, 0.06}, {0.5, 0.07}, {1, 0.06}}, 8, iron, true)
		m.Sphere(0.56+anim*0.1, 0, 0.22, 0.06, 8, iron)
	case "mangonel":
		for _, x := range []float64{-0.18, 0.18} {
			for _, y := range []float64{-0.17, 0.17} {
				wheel(m, v3(x, y, 0.07), 0.07, wood.Scale(0.8))
			}
		}
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Box(-0.28, -0.15, 0.07, 0.28, 0.15, 0.15, wood, wood)
		for _, y := range []float64{-0.12, 0.12} {
			m.Rod(v3(0.06, y, 0.15), v3(0.06, y, 0.42), 0.022, 0.02, 5, wood)
			m.Rod(v3(-0.12, y, 0.15), v3(0.06, y, 0.42), 0.018, 0.018, 4, wood.Scale(0.9))
		}
		m.Rod(v3(0.06, -0.14, 0.42), v3(0.06, 0.14, 0.42), 0.025, 0.025, 6, wood.Scale(0.85))

		m.SetMat(MatLog)
		m.LatheAxis(v3(-0.18, -0.13, 0.2), v3(0, 1, 0), 0.26, [][2]float64{{0, 0.04}, {1, 0.04}}, 8, wood.Scale(0.75), true)
		m.Begin(1)
		m.SetMat(MatPlank)
		a := 0.3 + anim*1.2
		tip := v3(0.08-math.Cos(a)*0.46, 0, 0.18+math.Sin(a)*0.46)
		m.Rod(v3(0.12, 0, 0.18), tip, 0.026, 0.02, 5, wood)
		m.SetMat(MatCloth)
		m.Lathe(tip.X, tip.Y, tip.Z-0.03, 0.06, [][2]float64{{0, 0.01}, {0.5, 0.06}, {1, 0.05}}, 8, hexc(0x6a4a2a), false)
		m.SetMat(MatRock)
		m.Sphere(tip.X, tip.Y, tip.Z+0.03, 0.04+0.008*float64(tier), 6, hexc(0x8a8a86))
		if tier >= 1 {

			m.SetMat(MatMetal)
			for _, t := range []float64{0.3, 0.6} {
				p := lerp3(v3(0.12, 0, 0.18), tip, t)
				m.LatheAxis(p.Add(tip.Sub(v3(0.12, 0, 0.18)).Norm().Mul(-0.01)), tip.Sub(v3(0.12, 0, 0.18)), 0.025, [][2]float64{{0, 0.03}, {1, 0.03}}, 6, iron, true)
			}
			for _, y := range []float64{-0.151, 0.151} {
				m.Face(iron, v3(-0.2, y, 0.07), v3(-0.16, y, 0.07), v3(-0.16, y, 0.15), v3(-0.2, y, 0.15))
				m.Face(iron, v3(0.16, y, 0.07), v3(0.2, y, 0.07), v3(0.2, y, 0.15), v3(0.16, y, 0.15))
			}
		}
	case "scorpion":
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Rod(v3(0, 0, 0), v3(0, 0, 0.22), 0.03, 0.03, 6, wood)
		for _, d := range [][2]float64{{0.16, 0.15}, {0.16, -0.15}, {-0.18, 0}} {
			m.Rod(v3(0, 0, 0.13), v3(d[0], d[1], 0), 0.02, 0.02, 4, wood)
		}
		m.Begin(1)
		m.Box(-0.24, -0.035, 0.22, 0.26, 0.035, 0.28, wood, wood.Scale(1.1))
		m.SetMat(MatMetal)
		m.Box(0.1, -0.06, 0.2, 0.18, 0.06, 0.3, iron, iron)
		m.SetMat(MatPlank)
		m.Rod(v3(0.14, -0.06, 0.26), v3(0.08, -0.26, 0.27), 0.016, 0.012, 4, wood)
		m.Rod(v3(0.14, 0.06, 0.26), v3(0.08, 0.26, 0.27), 0.016, 0.012, 4, wood)
		m.SetMat(MatFlat)
		m.Rod(v3(0.08, -0.26, 0.27), v3(-0.18+anim*0.1, 0, 0.29), 0.003, 0.003, 3, hexc(0xe8e0d0))
		m.Rod(v3(0.08, 0.26, 0.27), v3(-0.18+anim*0.1, 0, 0.29), 0.003, 0.003, 3, hexc(0xe8e0d0))
		m.SetMat(MatMetal)
		m.Rod(v3(-0.15, 0, 0.3), v3(0.38, 0, 0.3), 0.008, 0.006, 4, st.Metal)
		if tier >= 1 {

			m.Face(iron, v3(0.2, -0.12, 0.2), v3(0.2, 0.12, 0.2), v3(0.2, 0.1, 0.42), v3(0.2, -0.1, 0.42))
			m.Face(iron.Scale(1.2), v3(0.201, -0.02, 0.27), v3(0.201, 0.02, 0.27), v3(0.201, 0.02, 0.33), v3(0.201, -0.02, 0.33))
		}
	case "cannon", "organ":
		wheel(m, v3(-0.02, 0.17, 0.13), 0.13, wood.Scale(0.7))
		wheel(m, v3(-0.02, -0.17, 0.13), 0.13, wood.Scale(0.7))
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Box(-0.42, -0.06, 0.06, 0.12, 0.06, 0.17, wood, wood)
		m.Box(-0.08, -0.15, 0.1, 0.06, 0.15, 0.16, wood.Scale(0.9), wood)
		m.Begin(1)
		m.SetMat(MatMetal)
		if kind == "organ" {
			for i := -2; i <= 2; i++ {
				m.Rod(v3(-0.08, float64(i)*0.04, 0.21), v3(0.32, float64(i)*0.04, 0.23), 0.017, 0.015, 6, iron)
			}
			m.Box(-0.1, -0.11, 0.17, 0.0, 0.11, 0.25, wood, wood)
		} else {
			bronze := hexc(0x5a5040)
			m.LatheAxis(v3(-0.14, 0, 0.19), v3(1, 0, 0.12), 0.58, [][2]float64{{0, 0.04}, {0.05, 0.075}, {0.25, 0.068}, {0.3, 0.075}, {0.85, 0.055}, {0.92, 0.062}, {1, 0.058}}, 10, bronze, true)
			m.SetMat(MatFlat)
			m.Sphere(-0.15, 0, 0.19, 0.03, 5, bronze)
		}
	case "trebuchet":
		m.Begin(1)
		m.SetMat(MatLog)
		m.Box(-0.45, -0.28, 0.04, 0.45, 0.28, 0.12, wood, wood)
		m.SetMat(MatPlank)
		for _, y := range []float64{-0.2, 0.2} {
			m.Rod(v3(-0.28, y, 0.12), v3(0, y, 0.95), 0.03, 0.026, 5, wood)
			m.Rod(v3(0.28, y, 0.12), v3(0, y, 0.95), 0.03, 0.026, 5, wood)
			m.Rod(v3(-0.15, y, 0.5), v3(0.15, y, 0.5), 0.018, 0.018, 4, wood.Scale(0.9))
		}
		m.SetMat(MatMetal)
		m.LatheAxis(v3(0, -0.24, 0.95), v3(0, 1, 0), 0.48, [][2]float64{{0, 0.025}, {1, 0.025}}, 6, iron, true)
		m.Begin(1)
		m.SetMat(MatPlank)
		a := 0.6 + anim*1.6
		tip := v3(-math.Cos(a)*0.9, 0, 0.95+math.Sin(a)*0.9)
		cw := v3(math.Cos(a)*0.26, 0, 0.95-math.Sin(a)*0.26)
		m.Rod(cw, tip, 0.035, 0.02, 6, wood)
		m.Box(cw.X-0.12, -0.12, cw.Z-0.24, cw.X+0.12, 0.12, cw.Z-0.02, wood.Scale(0.7), wood.Scale(0.8))
		m.SetMat(MatMetal)
		m.Box(cw.X-0.125, -0.125, cw.Z-0.16, cw.X+0.125, 0.125, cw.Z-0.13, iron, iron)
		m.SetMat(MatFlat)
		m.Rod(tip, tip.Add(v3(0.05, 0, -0.25)), 0.004, 0.004, 3, hexc(0xc8b080))
		m.Flag(0.4, 0.25, 0.12, 0.35, pc)
	case "trebpacked":

		m.Begin(1)
		m.SetMat(MatLog)
		m.Box(-0.55, -0.24, 0.16, 0.55, 0.24, 0.26, wood, wood)
		for _, x := range []float64{-0.38, 0.38} {
			for _, y := range []float64{-0.27, 0.27} {
				wheel(m, v3(x, y, 0.15), 0.15, wood.Scale(0.75))
			}
		}
		m.SetMat(MatPlank)
		for _, y := range []float64{-0.16, 0.16} {
			m.Rod(v3(-0.45, y, 0.28), v3(0.2, y, 0.52), 0.028, 0.024, 5, wood)
			m.Rod(v3(0.45, y, 0.28), v3(0.2, y, 0.52), 0.028, 0.024, 5, wood)
		}
		m.Rod(v3(-0.7, 0, 0.36), v3(0.75, 0, 0.6), 0.035, 0.022, 6, wood.Scale(0.95))
		m.Box(-0.42, -0.13, 0.26, -0.18, 0.13, 0.46, wood.Scale(0.7), wood.Scale(0.8))
		m.SetMat(MatMetal)
		m.Box(-0.425, -0.135, 0.36, -0.175, 0.135, 0.39, iron, iron)
		m.SetMat(MatFlat)
		m.Flag(0.5, 0.2, 0.26, 0.35, pc)
	case "tower":
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Box(-0.32, -0.32, 0.06, 0.32, 0.32, 1.25, wood, wood)
		m.SetMat(MatFur)
		for z := 0.3; z < 1.2; z += 0.3 {
			m.Box(-0.33, -0.33, z, 0.33, 0.33, z+0.04, hexc(0x6a4a2a), hexc(0x6a4a2a))
		}
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Crenel(-0.32, -0.32, 0.32, 0.32, 1.25, 0.07, wood)
		m.SetMat(MatFlat)
		m.Flag(0, 0, 1.25, 0.4, pc)
		for _, x := range []float64{-0.26, 0.26} {
			for _, y := range []float64{-0.33, 0.33} {
				wheel(m, v3(x, y, 0.08), 0.08, wood.Scale(0.7))
			}
		}
	}
}

func ternF(c bool, a, b float64) float64 {
	if c {
		return a
	}
	return b
}
