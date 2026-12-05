package main

import "math"

const (
	mkTerovak int8 = 7 + iota
	mkTemplePrime
	mkIbrebelRuin
	mkStuttgartBlock
	mkThresholdTower
	mkLigiSpire
	mkRainkeep
	mkTifelit
	mkGyeongbok
	mkSeoulBlock
	mkFrostward
	mkPlaguehostWall
	mkPlaguehostGate
	mkStuttgartPower
)

func skirmishLandmarkHeight(o megaObj) float64 {
	if o.K == mkThresholdTower {
		return float64(o.FP) * 2.02
	}
	if o.K == mkPlaguehostWall {
		return float64(o.FP) * .45
	}
	if o.K == mkPlaguehostGate {
		return float64(o.FP) * .60
	}
	if o.K == mkWolfKeep {
		return float64(o.FP) * .8
	}
	return float64(o.FP) * 1.55
}
func skirmishLandmarkMesh(m *Mesh, o megaObj) {
	if deremevLandmarkMesh251(m, o) {
		return
	}
	v := int(o.V)
	switch o.K {
	case mkGyeongbok:
		seoulPalace(m)
	case mkSeoulBlock:
		seoulCityBlock(m, v)
	case mkWolfKeep:
		wolfKeepMesh(m)
	default:
		publicMapLandmark(m, o)
	}
	angle := 0.
	if o.K == mkPlaguehostWall || o.K == mkPlaguehostGate {
		angle = float64(v%4) * math.Pi / 2
		if v >= 24 && v < 56 {
			angle = float64(v-24) * math.Pi / 16
		}
	}
	span := float64(o.FP)
	m.Transform(func(p V3) V3 { return rotZ(p.Mul(span), angle) })
}

func seoulRoof(m *Mesh, x, y, z, w, d, h float64) {
	slate := hexc(0x37434b)
	edge := hexc(0x67737a)
	var prev [9]V3
	for k := 0; k <= 2; k++ {
		var a, b, zz float64
		switch k {
		case 0:
			a, b, zz = w, d, z
		case 1:
			a, b, zz = w*.71, d*.52, z+h*.24
		case 2:
			a, b, zz = w*.48, d*.025, z+h
		}
		ring := [9]V3{v3(x-a, y-b, zz), v3(x, y-b, zz), v3(x+a, y-b, zz), v3(x+a, y, zz), v3(x+a, y+b, zz), v3(x, y+b, zz), v3(x-a, y+b, zz), v3(x-a, y, zz), v3(x-a, y-b, zz)}
		if k == 0 {
			for i := 0; i < 9; i += 2 {
				ring[i].Z += h * .19
			}
		}
		if k > 0 {
			for i := 0; i < 8; i++ {
				m.Face(slate.Scale(.95+.07*float64(i%3)), prev[i], prev[i+1], ring[i+1], ring[i])
			}
		}
		if k == 2 {
			m.Rod(v3(x-a, y, zz), v3(x+a, y, zz), .007, .007, 5, edge)
		}
		prev = ring
	}
}
func seoulHall(m *Mesh, x, y, z, w, d, h float64, royal bool) {
	stone, wood, paint := hexc(0xafaaa0), hexc(0x9a4434), hexc(0x326355)
	m.Box(x-w*1.08, y-d*1.08, z, x+w*1.08, y+d*1.08, z+.018, stone, stone)
	m.Box(x-w*.82, y-d*.79, z+.018, x+w*.82, y+d*.79, z+h*.88, hexc(0x82664d), paint)
	for i := -2; i <= 2; i++ {
		for _, s := range []float64{-1, 1} {
			px, py := x+float64(i)*w*.43, y+s*d*.90
			m.Box(px-.006, py-.006, z+.017, px+.006, py+.006, z+h, wood, wood)
		}
	}
	m.Box(x-w, y-d, z+h*.8, x+w, y+d, z+h, paint, wood)
	seoulRoof(m, x, y, z+h, w*1.22, d*1.27, h*.60)
	if royal {
		m.Box(x-w*.52, y-d*.54, z+h*1.24, x+w*.52, y+d*.54, z+h*1.47, paint, wood)
		seoulRoof(m, x, y, z+h*1.45, w*.79, d*.81, h*.5)
	}
}
func seoulPalace(m *Mesh) {
	stone := hexc(0xaea99c)
	sand := hexc(0xc4b69e)
	wall := hexc(0xbcae9a)
	m.Box(-.47, -.45, 0, .47, .45, .012, stone, sand)
	for _, s := range []float64{-1, 1} {
		x := s * .46
		m.Box(x-.009, -.44, .012, x+.009, .44, .064, wall, hexc(0x536168))
		y := s * .44
		m.Box(-.46, y-.009, .012, .46, y+.009, .064, wall, hexc(0x536168))
	}

	m.Box(-.158, .364, .013, .158, .438, .066, stone, stone)
	seoulHall(m, 0, .394, .065, .142, .036, .055, true)
	m.Box(-.175, -.052, .013, .175, .135, .032, stone, stone)
	m.Box(-.15, -.04, .032, .15, .115, .05, stone, stone)
	seoulHall(m, 0, .034, .05, .124, .065, .09, true)
	m.Box(-.426, -.271, .016, -.197, -.061, .022, hexc(0x507973), hexc(0x729993))
	seoulHall(m, -.307, -.166, .03, .082, .048, .064, false)
	for _, p := range [][4]float64{{.025, -.189, .116, .052}, {.21, -.31, .085, .031}, {-.095, -.315, .103, .034}, {.312, .035, .035, .136}, {-.315, .192, .036, .087}, {.312, .215, .034, .083}} {
		seoulHall(m, p[0], p[1], .018, p[2], p[3], .046, false)
	}
}
func seoulCityBlock(m *Mesh, v int) {
	glass := [4]RGB{hexc(0x646e77), hexc(0x577985), hexc(0x70878b), hexc(0x727b86)}
	base := hexc(0x888680)
	for i, s := range [][4]float64{{-.22, -.18, .16, .21}, {.18, -.14, .17, .15}, {-.16, .235, .19, .094}, {.22, .20, .09, .14}} {
		x, y, dx, dy := s[0], s[1], s[2], s[3]
		f := WorldFrame().At(x, y, 0)
		h := .27 + .085*float64((v*5+i*7)%11)
		coat := glass[(v+i)%4]
		m.Box(x-dx*1.11, y-dy*1.11, 0, x+dx*1.11, y+dy*1.11, .055, base, base)
		m.Box(x-dx, y-dy, .055, x+dx, y+dy, h, coat, hexc(0xb1afaa))
		for k := 1; k <= int(h/.06); k++ {
			z := float64(k) * .057
			m.Box(x-dx-.001, y-dy-.001, z, x+dx+.001, y+dy+.001, z+.006, coat.Scale(.61), coat)
		}
		m.BevelBox(f.At(dx*.25, 0, h+.033), dx*.43, dy*.41, .033, .009, hexc(0x989995), hexc(0xc4c1b7))
	}
}
