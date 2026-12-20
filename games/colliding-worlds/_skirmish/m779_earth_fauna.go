package main

import "math"

// Reuse the anatomical sections, skinning, eyes and hoof joints of the detailed
// fauna. The dimensions below are local to a single resource tile.
func earthGrazer(kind NatKind, v int) *Mesh {
	m := landscapeMesh()
	f := wildForm{0xe7dfcf, 0xfff8ed, .32, .171, .347, .167, .367, .153, .09, wildShape{14, 10, 7, 6, 6, 6, 8, 85, 0}}
	size := .52
	if kind == NDeer {
		f = wildForm{0xab6b39, 0xf0d7b7, .37, .113, .547, .139, .833, .182, .124, wildShape{14, 10, 7, 6, 6, 6, 7, 34, 0}}
		size = .615
	}
	if kind == NBoar {
		f = wildForm{0x584135, 0x835d43, .346, .153, .316, .179, .301, .251, .122, wildShape{16, 12, 7, 6, 6, 6, 7, 106, 0}}
		size = .584
	}
	coat := hexc(f.coat).Scale(.96 + .042*float64(v%3))
	accent := hexc(f.trim)
	a := wildArtist{m, 991*int(kind) + 13*v, nil, coat, coat.Mix(accent, .63), accent, hexc(0x342a27)}
	z, w, d, l := f.height, f.width, f.depth, f.length
	sway := float64(v%3 - 1)
	h, x, b := f.head+.024*sway, l*.93, w*.66
	if kind == NDeer {
		x += .028
	}
	m.SetMat(MatFur)
	a.tube(f.shape.body, coat,
		wildSection{-l, 0, z, .35 * w, .46 * d}, wildSection{-.91 * l, 0, z, .80 * w, .83 * d}, wildSection{-.69 * l, 0, z, w, d},
		wildSection{-.45 * l, 0, z, .97 * w, .99 * d}, wildSection{-.12 * l, 0, z, .99 * w, .95 * d}, wildSection{.17 * l, 0, z, w, d},
		wildSection{.42 * l, 0, z + .018, w, 1.07 * d}, wildSection{.59 * l, 0, z + .024, .91 * w, d},
		wildSection{.74 * l, 0, lerpWild(z, h, .36), .71 * w, .74 * d}, wildSection{.78 * l, 0, lerpWild(z, h, .74), .58 * w, .61 * d},
		wildSection{x, 0, h, .66 * b, .69 * b})
	face := coat
	if kind == NSheep {
		face = hexc(0x413430)
	}
	n := f.snout
	a.tube(f.shape.head, face,
		wildSection{x - .059, 0, h, .72 * b, .72 * b}, wildSection{x, 0, h + .003, b, b},
		wildSection{x + .27*n, 0, h, b, .96 * b}, wildSection{x + .59*n, 0, h - .016, .8 * b, .69 * b},
		wildSection{x + .82*n, 0, h - .033, .57 * b, .53 * b}, wildSection{x + n, 0, h - .041, .47 * b, .407 * b})
	a.muzzle(x, n, h, b, false)
	a.mantle(f, -1)
	if kind == NSheep {
		for j := 0; j < 33; j++ {
			q, normal := a.pelt(1.1+6.22*xteH(a.seed, j), math.Pi/2+1.87*xteS(a.seed, j+46))
			q = q.Sub(normal.Mul(.011))
			xteBlob(m, q, .066, .055, .057, 3, 6, .14, a.seed+j, coat.Scale(.95+.09*xteH(a.seed, 73+j)), .26, .04)
		}
	} else if kind == NBoar {
		for j := 0; j < 22; j++ {
			q, _ := a.pelt(1.9+5.51*float64(j)/22, math.Pi/2+.16*xteS(a.seed, 31+j))
			tip := q.Add(v3(-.057, 0, .045+.02*xteH(a.seed, j)))
			m.Face(a.dark, q.Add(v3(0, -.018, 0)), tip, q.Add(v3(0, .018, 0)))
		}
	}
	for _, side := range []float64{-1, 1} {
		a.eye(x+.271*n, side*b*.997, h+.013, b*.233, hexc(0xcb9950))
		m.SetMat(MatFur)
		ear := v3(x-.071, b*side*1.82, h+b*1.44)
		if kind == NSheep {
			ear = v3(x-.016, side*b*1.65, h-.026)
		}
		base := v3(x, b*side*.72, h+b*.31)
		m.Ellipsoid(base, ear, .029, 7, face)
		m.Ellipsoid(base.Add(v3(.019, 0, 0)), lerp3(base, ear, .86).Add(v3(.019, 0, 0)), .013, 6, hexc(0xbf8366))
		switch kind {
		case NDeer:
			m.SetMat(MatBark)
			horn := hexc(0xe0c496)
			path := []V3{v3(x-.015, side*b*.53, h+.047), v3(x-.058, side*.114, h+.175), v3(x-.13, side*.163, h+.254), v3(x-.178, side*.188, h+.347)}
			xteTube(m, path, 3, .021, .005, 7, .1, horn)
			for i := 1; i <= 2; i++ {
				q := path[i]
				xteTube(m, []V3{q, q.Add(v3(.055, side*.023, .032)), q.Add(v3(.081, side*.015, .107))}, 2, .012, .003, 6, 0, horn)
			}
		case NBoar:
			m.SetMat(MatCut)
			q := v3(x+n*.73, side*b*.47, h-.061)
			xteTube(m, []V3{q, q.Add(v3(.047, side*.04, .025)), q.Add(v3(.059, side*.053, .081))}, 4, .014, .002, 7, 0, hexc(0xffedcf))
		}
		for _, front := range []bool{false, true} {
			a.leg(f, side, front, sway, false, false)
		}
	}
	m.SetMat(MatFur)
	q := v3(-l+.012, 0, z+.046)
	end := q.Add(v3(-f.tail, .027*sway, -.073))
	if kind == NBoar {
		xteTube(m, []V3{q, q.Add(v3(-.066, .032, -.065)), end, end.Add(v3(.008, -.026, .039))}, 3, .013, .005, 6, 0, coat)
	} else {
		m.Ellipsoid(q, end, .049, 7, accent)
	}
	m.Transform(func(p V3) V3 { return p.Mul(size) })
	return m
}

// Keep school size, offsets, four tail beats and the direction of the old shoal.
func earthShoal(variant, frame int) *Mesh {
	m := landscapeMesh()
	for i := 0; i < 3; i++ {
		fm := landscapeMesh()
		col := []RGB{hexc(0x769b91), hexc(0x90ada5), hexc(0x658b98)}[(variant+i)%3]
		a := wildArtist{mesh: fm, seed: i + variant*71, coat: col, belly: hexc(0xc8d7cc)}
		sway := math.Sin(float64(frame)*math.Pi/2+float64(i)) * .06
		fm.SetMat(MatSkin)
		a.tube(10, col, wildSection{-.321, sway * .4, .01, .016, .023}, wildSection{-.244, sway * .15, .012, .04, .047},
			wildSection{-.17, 0, .013, .065, .081}, wildSection{-.02, 0, .015, .089, .098}, wildSection{.092, 0, .019, .086, .083},
			wildSection{.18, 0, .02, .067, .061}, wildSection{.243, 0, .017, .044, .037}, wildSection{.307, 0, .003, .008, .01})
		for _, s := range []float64{-1, 1} {
			a.eye(.224, .054*s, .032, .015, hexc(0xf5cf67))
			tail := v3(-.475, sway, .017+s*.093)
			fm.Face(col.Scale(.73), v3(-.277, sway*.26, .012), tail, v3(-.397, sway, .02))
			fm.Face(col.Scale(.87), v3(-.277, sway*.26, .012), tail, v3(-.316, sway*.35, .015+.025*s))
			fm.Face(col.Scale(.69), v3(.091, s*.08, .012), v3(-.075, s*.151, -.043), v3(-.046, s*.084, .015))
			fm.Face(col.Scale(.56), v3(.147, s*.079, .053), v3(.128, s*.082, .018), v3(.156, s*.077, -.013), v3(.144, s*.083, .022))
			for j := 0; j < 5; j++ {
				x := .082 - .048*float64(j)
				w := (.089 - .016*float64(j)/5) * s
				fm.Face(col.Scale(1.27), v3(x, w, .045), v3(x-.013, w, .019), v3(x-.03, w, .043))
			}
		}
		fm.Face(col.Scale(.7), v3(-.163, 0, .078), v3(-.069, 0, .19), v3(.111, 0, .076))
		// Dorsal spines are anchored at the fin's base. The narrow
		// operculum and anal fins follow the local cross-sections.
		for j := 0; j < 5; j++ {
			x := -.145 + .048*float64(j)
			fm.Face(col.Mix(hexc(0xd9f3e6), .54), v3(x, .002, .078), v3(x+.013, .002, .078), v3(-.069, 0, .19))
		}
		for _, s := range []float64{-1, 1} {
			edge := v3(.153, s*.081, .023)
			fm.Face(col.Scale(1.48), v3(.153, s*.073, .053), v3(.127, s*.083, .014), edge)
			fm.Face(col.Scale(.74), v3(.127, s*.083, .014), v3(.153, s*.073, -.018), edge)
			fm.Face(col.Scale(.70), v3(-.152, s*.016, -.052), v3(-.228, s*.018, -.077), v3(-.207, s*.015, -.031))
			fm.Face(col.Mix(hexc(0xbde7ce), .57), v3(-.228, s*.018, -.077), v3(-.19, s*.023, -.054), v3(-.152, s*.016, -.052))
		}
		scale, yaw := .6+float64(i)*.06, float64(variant)*.35+.4
		off := v3(float64(i-1)*.27, float64(i%2)*.3-.15, -.02)
		fm.Transform(func(p V3) V3 { return rotZ(p.Mul(scale), yaw).Add(off) })
		m.Parts = append(m.Parts, fm.Parts...)
	}
	return m
}
