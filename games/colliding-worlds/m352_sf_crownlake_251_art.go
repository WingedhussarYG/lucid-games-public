package main

import (
	"math"
	"math/rand"
)

func deremevLandmarkMesh251(m *Mesh, o megaObj) bool {
	if o.K < mkDeremevPorubul251 || o.K > mkDeremevCinders251 {
		return false
	}
	m.ZBuf = true
	span := float64(o.FP)
	switch o.K {
	case mkDeremevCrag251:

		p := Planet{Key: "p_zefogi"}
		p.Pal[TDirt][1] = hexc(0x767768)
		r := rand.New(rand.NewSource(20713 + int64(o.FP)*997 + int64(o.V)*239 + int64(o.H)*31))
		megaMountain(m, &p, o, r)
		for _, part := range m.Parts {
			for j := range part.F {
				f := &part.F[j]
				q := centroid(f.P)
				normal := faceNormal(f.P)
				scrub := clamp01(1.55-q.Z/(span*.26)) * clamp01((normal.Z-.21)*1.65)
				f.C = f.C.Mix(hexc(0x46553c), scrub*.7)
			}
		}
		m.Transform(func(v V3) V3 { return v3(v.X, v.Y, v.Z*.79) })
		return true
	case mkDeremevCliff251:
		deremevCliffArt251(m, int(o.H))
	case mkDeremevPorubul251:
		deremevPorubul251(m)
	case mkDeremevShrine251:
		deremevShrine251(m, int(o.V))
	case mkDeremevCinders251:
		deremevCinderRing251(m)
	}
	a := 0.
	if o.K == mkDeremevCliff251 {
		a = 2 * math.Pi * float64(o.V) / 24
	}
	m.Transform(func(v V3) V3 { return rotZ(v.Mul(span), a) })
	return true
}

func deremevCliffArt251(m *Mesh, level int) {
	basalt, rim, lichen := hexc(0x50534a), hexc(0x87816a), hexc(0x657649)
	const sides = 13
	var foot, ledge, back [sides]V3
	m.SetMat(MatRock)
	for i := range foot {
		t := float64(i) / (sides - 1)
		xi := t - .5
		env := math.Pow(math.Sin(math.Pi*t), .52)
		p := float64(level) * .81
		front := env * (.070 + .038*math.Sin(t*15+p) + .013*math.Sin(t*41))
		h := env * (.211 + .030*float64(level) + .045*math.Sin(t*13.4+p) + .023*math.Cos(t*26-p))
		foot[i] = v3(xi, front+.013*env, .002)
		ledge[i] = v3(xi+.016*env*math.Sin(t*29), front-.027*env, h)
		back[i] = v3(xi, -.113*env, h*.62)
		if i == 0 {
			continue
		}
		a, b := foot[i-1], foot[i]
		c, d := ledge[i], ledge[i-1]
		step := lerp3(a, d, .45).Add(v3(.009, .011, 0))
		other := lerp3(b, c, .41).Add(v3(-.008, .013, 0))
		m.SetMat(MatRock)
		m.Face(basalt.Scale(.82+.08*float64(i%3)), a, b, other, step)
		m.Face(rim.Scale(.72+.12*float64(i%3)), step, other, c, d)
		m.Face(lichen.Mix(rim, .2+.17*float64(i%4)), d, c, back[i], back[i-1])
		m.Face(basalt, back[i-1], back[i], v3(xi, -.12*env, 0), v3(foot[i-1].X, -.13*env, 0))
	}
}

func deremevRadial251(a, r, z float64) V3 { return v3(r*math.Cos(a), r*math.Sin(a), z) }
func deremevDisk251(m *Mesh, center V3, height float64, rings [][2]float64, sides int, col RGB) {
	m.LatheAxis(center, v3(0, 0, 1), height, rings, sides, col, true)
}

func deremevPorubul251(m *Mesh) {
	m.ZBuf = true
	rock := hexc(0x546064)
	edge := hexc(0x818b85)
	tile := hexc(0x373c52)
	m.Box(-.32, -.26, 0, .28, .26, .05, rock, edge)
	m.Box(-.26, -.21, .05, .17, .22, .17, rock, edge)
	m.Box(-.16, -.16, .17, .09, .17, .38, rock, edge)
	m.Pyramid(-.19, -.19, .12, .20, .38, .16, tile)
	m.Cylinder(.19, -.15, .05, .24, .072, 7, rock)
	m.Cone(.19, -.15, .29, .15, .09, 7, tile)
	for i := 0; i < 5; i++ {
		y := -.18 + float64(i)*.082
		m.Box(.16, y, .10, .20, y+.045, .21, rock, edge)
	}
}
