package main

import "math"

const (
	sdWreck = numDoodads + iota
	sdCrate
	sdPipe
	sdBones
	sdRuin
	sdShard
	sdVent
	sdDebris
	sdPod
)

const sdExtra = numDoodads + 100

var (
	sfDoodadPick  = map[string]func(t Terrain, r, v int) (int, int){}
	sfDoodadMeshX func(kind, v int) *Mesh
	sfAnimalX     = map[int]func(v int, beast bool) *Mesh{}
)

func sfDoodadAt(t Terrain, x, y int) (int, int) {
	fx := curPlanetFX()
	h := uint32(x*83492791) ^ uint32(y*29348387)
	h ^= h >> 13
	h *= 0x5bd1e995
	h ^= h >> 15
	r := int(h % 1000)
	v := int(h>>10) % 4
	if !isLandT(t) {
		return -1, 0
	}
	if p := curPlanet; p != nil {
		if f := sfDoodadPick[p.Key]; f != nil {
			return f(t, r, v)
		}
	}
	switch fx.Detail {
	case dtDeck:
		switch {
		case r < 14:
			return sdCrate, v
		case r < 24:
			return sdDebris, v
		case r < 30:
			return sdPipe, v
		case r < 34:
			return sdVent, v
		}
		return -1, 0
	case dtSand:
		switch {
		case r < 6:
			return sdBones, v
		case r < 9:
			return sdWreck, v
		case r < 30:
			return dPebbles, v
		case r < 38:
			return dRock, v
		case r < 46:
			return dTuft, v
		}
		return -1, 0
	case dtVolcano:
		switch {
		case r < 18:
			return sdShard, v
		case r < 26:
			return sdVent, v
		case r < 50:
			return dRock, v
		case r < 70:
			return dPebbles, v
		}
		return -1, 0
	case dtSnow, dtIce:
		switch {
		case r < 14:
			return sdShard, v
		case r < 30:
			return dRock, v
		case r < 33:
			return sdWreck, v
		}
		return -1, 0
	case dtBiomat:
		switch {
		case r < 30:
			return dFern, v
		case r < 42:
			return sdPod, v
		case r < 70:
			return dTuft, v
		}
		return -1, 0
	case dtRubble:
		switch {
		case r < 10:
			return sdRuin, v
		case r < 22:
			return sdDebris, v
		case r < 26:
			return sdWreck, v
		case r < 50:
			return dRock, v
		case r < 80:
			return dPebbles, v
		}
		return -1, 0
	}
	return doodadAt(t, x, y)
}

func sfDoodadMesh(kind, v int) *Mesh {
	if kind >= sdExtra && sfDoodadMeshX != nil {
		return sfDoodadMeshX(kind, v)
	}
	if hm := xteDoodad(kind, v); hm != nil {
		return hm
	}
	p := curPlanet
	if kind < numDoodads {
		m := doodadMesh(kind, v)
		if p != nil && (kind == dTuft || kind == dFern || kind == dReeds || kind == dFlowers) {
			c := p.PlantA
			if curPlanetFX().Detail == dtSand {
				c = hexc(0x9a8a5a)
			}
			for _, pt := range m.Parts {
				for i := range pt.F {
					f := &pt.F[i]
					l := (f.C.R + f.C.G + f.C.B) / 3
					f.C = c.Scale(0.6 + l*1.2)
				}
			}
		}
		return m
	}
	m := NewMesh()
	rnd := func(i int) float64 { return math.Abs(math.Sin(float64(i*17+v*31) * 1.13)) }
	rot := float64(v) * 1.57
	R := func(x, y float64) (float64, float64) {
		return x*math.Cos(rot) - y*math.Sin(rot), x*math.Sin(rot) + y*math.Cos(rot)
	}
	at := func(x, y, z float64) V3 { a, b := R(x, y); return v3(a, b, z) }
	ore := hexc(0x707070)
	cry := hexc(0x80d0ff)
	if p != nil {
		ore, cry = p.Ore, p.Crystal
	}
	switch kind {
	case sdWreck:
		m.SetMat(MatPanel)
		burnt := hexc(0x3a3430)
		fwd := at(1, 0, 0).Sub(at(0, 0, 0))
		m.OBox(at(0, 0, 0.06), fwd, 0.2, 0.12, 0.06, burnt, burnt.Scale(1.15))
		m.OBox(at(-0.02, 0.02, 0.15), at(1, 0.4, 0).Sub(at(0, 0, 0)), 0.08, 0.07, 0.035, burnt.Scale(0.9), burnt.Scale(1.1))
		m.SetMat(MatMetal)
		m.Rod(at(0.04, 0.03, 0.16), at(0.24, 0.12, 0.1), 0.012, 0.012, 5, burnt.Scale(0.8))
	case sdCrate:
		m.SetMat(MatPanel)
		cols := []RGB{hexc(0x6a6a5a), hexc(0x7a5a3a), hexc(0x4a5a6a), hexc(0x8a7a3a)}
		for i := 0; i < 2+v%2; i++ {
			c := cols[(v+i)%4]
			x, y := R(-0.06+0.1*float64(i), 0.04*float64(i%2))
			s := 0.06 + 0.02*rnd(i)
			z0 := 0.0
			if i == 2 {
				x, y = R(0, 0.02)
				z0 = 0.12
			}
			m.Box(x-s, y-s, z0, x+s, y+s, z0+s*1.8, c, c.Scale(1.15))
		}
	case sdPipe:
		m.SetMat(MatMetal)
		c := hexc(0x6a6660)
		a, b := at(-0.22, 0, 0.05), at(0.22, 0, 0.05)
		m.Rod(a, b, 0.055, 0.055, 8, c)
		for _, t := range []float64{0.2, 0.8} {
			m.Rod(lerp3(a, b, t-0.02), lerp3(a, b, t+0.02), 0.065, 0.065, 8, c.Scale(0.8))
		}
	case sdBones:
		bone := hexc(0xd8ccb0)
		m.SetMat(MatSkin)
		m.Rod(at(-0.25, 0, 0.02), at(0.2, 0, 0.03), 0.025, 0.02, 6, bone)
		for i := 0; i < 4; i++ {
			x := -0.18 + 0.11*float64(i)
			for _, d := range []float64{-1, 1} {
				m.Rod(at(x, 0, 0.03), at(x+0.02, d*0.1, 0.12-0.02*float64(i)), 0.012, 0.006, 5, bone)
				m.Rod(at(x+0.02, d*0.1, 0.12-0.02*float64(i)), at(x+0.05, d*0.16, 0.02), 0.006, 0.003, 4, bone.Scale(0.95))
			}
		}
	case sdRuin:
		m.SetMat(MatCut)
		st := hexc(0x9a948a)
		x, y := R(0, 0)
		m.Lathe(x, y, 0, 0.28+0.12*rnd(1), [][2]float64{{0, 0.07}, {0.1, 0.06}, {1, 0.06}}, 8, st, true)
		m.Box(x+0.06, y-0.08, 0, x+0.2, y+0.02, 0.07, st.Scale(0.9), st)
	case sdShard:
		m.SetMat(MatCrystal)
		c := cry
		if curPlanetFX().Detail == dtVolcano {
			c = hexc(0x2a2630)
		} else if fd := curPlanetFX().Detail; fd == dtSnow || fd == dtIce {
			c = hexc(0xc8e0f0)
		}
		for i := 0; i < 3; i++ {
			a := float64(i)*2.1 + rot
			b := v3(math.Cos(a)*0.05, math.Sin(a)*0.05, 0)
			tip := b.Add(v3(math.Cos(a)*0.06, math.Sin(a)*0.06, 0.16+0.1*rnd(i)))
			m.Rod(b, tip, 0.035, 0.004, 5, c.Scale(0.85+0.3*rnd(i+2)))
		}
	case sdVent:
		m.SetMat(MatGrate)
		m.Lathe(0, 0, 0, 0.03, [][2]float64{{0, 0.12}, {1, 0.1}}, 10, hexc(0x4a4844), true)
		glow := hexc(0xffa040)
		if curPlanetFX().Detail == dtDeck {
			glow = hexc(0x80c0ff)
		}
		m.SetMat(MatFlat)
		m.Glow(glow, v3(-0.06, -0.06, 0.035), v3(0.06, -0.06, 0.035), v3(0.06, 0.06, 0.035), v3(-0.06, 0.06, 0.035))
	case sdDebris:
		m.SetMat(MatScrap)
		c := ore.Mix(hexc(0x6a6460), 0.6)
		for i := 0; i < 4; i++ {
			a := float64(i)*1.7 + rot
			cx, cy := math.Cos(a)*0.09, math.Sin(a)*0.09
			s := 0.04 + 0.03*rnd(i)
			m.Face(c.Scale(0.8+0.3*rnd(i+5)), v3(cx-s, cy-s*0.6, 0.01), v3(cx+s, cy-s*0.4, 0.03+0.03*rnd(i)), v3(cx+s*0.8, cy+s, 0.02), v3(cx-s*0.7, cy+s*0.7, 0.005))
		}
	case sdPod:
		m.SetMat(MatSkin)
		c := hexc(0xa06080)
		if p != nil {
			c = p.PlantB.Mix(p.PlantA, 0.4)
		}
		for i := 0; i < 3; i++ {
			a := float64(i)*2.1 + rot
			x, y := math.Cos(a)*0.06, math.Sin(a)*0.06
			m.Ellipsoid(v3(x, y, 0), v3(x, y, 0.1+0.05*rnd(i)), 0.035, 6, c.Scale(0.85+0.3*rnd(i)))
			m.GlowDot(cry, v3(x, y, 0.13+0.05*rnd(i)), 0.012)
		}
	}
	return m
}
