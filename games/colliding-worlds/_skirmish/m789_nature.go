package main

import "math"

// Terrain generation and gathering statistics must not depend on rendering.
// Region is updated alongside curPlanet on both NewGame and LoadGameFrom.
// Separate cache slots prevent foliage bleeding between two terrestrial maps.
type woodland35 struct {
	slot         int16
	leaves, rock uint32
	width, drop  float64
}

var region35 woodland35
var terrestrial35 = func() map[string]woodland35 {
	out := map[string]woodland35{}
	group := func(leaves, rock uint32, width, drop float64, keys ...string) {
		for _, key := range keys {
			out[key] = woodland35{int16(len(out) + 1), leaves, rock, width, drop}
		}
	}
	group(0x98b9ac, 0xb5c5d2, .16, .56, "siberia", "norway")
	group(0x748344, 0xb99872, .28, .08, "iberia", "italy", "aegean", "byzantium", "anatolia", "levant")
	group(0xb3a064, 0xe2bc89, .13, .04, "mideast", "egypt", "hornofafrica", "aralsea")
	group(0x49964b, 0x976748, .45, .34, "amazon", "india", "indochina", "centralamerica", "caribbean", "westafrica")
	group(0x63824b, 0x9c755f, .24, .18, "mexico", "texas", "blacksea", "caucasus")
	group(0x458563, 0x858787, .30, .39, "japan", "korea", "eastsea", "china")
	group(0x79a14d, 0x8e9391, .33, .26, "france", "britain", "basidek", "nomad", "megarandom")
	return out
}()

func landscapeSlot35() int16 {
	if curPlanet == nil {
		return -region35.slot
	}
	return int16(sfPlanetIdx())
}
func regionalTint35(m *Mesh) {
	if region35.slot == 0 || curPlanet != nil {
		return
	}
	for _, part := range m.Parts {
		for i := range part.F {
			f := &part.F[i]
			switch f.M {
			case MatLeaf:
				f.C = f.C.Mix(hexc(region35.leaves), .19)
			case MatRock, MatStone, MatGround:
				f.C = f.C.Mix(hexc(region35.rock), .22)
			}
		}
	}
}

// Keep all relief within the original model envelope. Limit displacement along
// the intended direction instead of deforming or rescaling the base object.
type confines35 struct{ lo, hi V3 }

func (b confines35) offset(p, d V3) V3 {
	t := 1.
	for _, a := range [][4]float64{{p.X, d.X, b.lo.X, b.hi.X}, {p.Y, d.Y, b.lo.Y, b.hi.Y}, {p.Z, d.Z, b.lo.Z, b.hi.Z}} {
		if a[1] > 0 {
			t = math.Min(t, (a[3]-a[0])/a[1])
		} else if a[1] < 0 {
			t = math.Min(t, (a[2]-a[0])/a[1])
		}
	}
	return p.Add(d.Mul(math.Max(0, t) * .999))
}

func refineNature35(m *Mesh, k NatKind, v int) {
	slot := 0
	if curPlanet != nil {
		slot = sfPlanetIdx()
	}
	refineNaturePlanet35(m, k, v, curPlanet, slot)
}

// A colony may be rendered between two battles, so its mesh must use
// the requested planet even if the last battle used a terrestrial map.
func refineNaturePlanet35(m *Mesh, k NatKind, v int, p *Planet, slot int) {
	if meshFaces(m) == 0 {
		return
	}
	lo, hi := meshBounds(m)
	span := hi.Sub(lo)
	bounds := confines35{lo, hi}
	m.MapDetail = true
	if k == NSheep || k == NDeer || k == NBoar || k == NCarcass {
		coat35(m, k, v, lo, span)
		return
	}
	if k == NFish {
		return
	}
	if p == nil {
		regionalTint35(m)
	}
	width, drop := .31, .18
	seed := v*101 + int(k)*37
	ice := false
	if p != nil {
		seed += slot * 971
		ice = p.Biome == bSnow || planetPlantVariants[p.Key] == plantFrost
		switch p.Plant {
		case plRedwood, plConifer:
			width, drop = .16, .45
		case plSwamp, plPalm:
			width, drop = .21, .69
		case plGiant, plJungle:
			width, drop = .49, .32
		case plThorn, plScrub:
			width, drop = .11, -.27
		}
	} else if region35.slot != 0 {
		width, drop = region35.width, region35.drop
		seed += int(region35.slot) * 971
	}
	// From each band and azimuth choose the outwardmost live leaf, rather than
	// attaching sprays to the centres of branches or to buried leaf clusters.
	type bud struct {
		pos   V3
		col   RGB
		score float64
	}
	var buds [5][13]bud
	centre := lerp3(lo, hi, .5)
	extra := NewMesh()
	budget := 54
	if k == NTree {
		budget = 92
	}
	serial := 0
	for _, p := range m.Parts {
		for i := range p.F {
			f := &p.F[i]
			if f.Glow || f.Alpha < .92 || len(f.P) < 3 {
				continue
			}
			serial++
			c := V3{}
			for _, q := range f.P {
				c = c.Add(q)
			}
			c = c.Mul(1 / float64(len(f.P)))
			z := (c.Z - lo.Z) / math.Max(.0001, span.Z)
			if f.M == MatLeaf {
				axis := c.Sub(centre)
				axis.Z = 0
				theta := math.Atan2(axis.Y, axis.X) + math.Pi
				band := min(4, max(0, int(z*5)))
				sector := int(theta*13/(2*math.Pi)) % 13
				target := &buds[band][sector]
				r := axis.Len()
				if r > target.score {
					*target = bud{c, f.C, r}
				}
				// Dark inner foliage with sunlit edges. Preserve autumn and frost colours.
				f.C = f.C.Scale(.87 + .18*z + .11*r/math.Max(.02, span.X))
				continue
			}
			if budget <= 0 || f.M == MatFlat {
				continue
			}
			normal := faceNormal(f.P)
			if normal.Dot(viewDir) < 0 {
				normal = normal.Mul(-1)
			}
			if normal.Dot(viewDir) < .13 {
				continue
			}
			// Construct a local surface basis using the longest edge. All marks
			// originate on this face, even for leaning crystal or fungal specimens.
			edge := V3{}
			length := 0.
			for j, a := range f.P {
				d := a.Sub(f.P[(j+1)%len(f.P)])
				if l := d.Dot(d); l > length {
					edge = d
					length = l
				}
			}
			if length < .0016 {
				continue
			}
			along := edge.Norm()
			across := normal.Cross(along).Norm()
			rx, ry := 0., 0.
			for _, a := range f.P {
				d := a.Sub(c)
				rx = math.Max(rx, math.Abs(d.Dot(along)))
				ry = math.Max(ry, math.Abs(d.Dot(across)))
			}
			if ry < .011 {
				continue
			}
			if (serial+seed)%3 == 1 && k == NTree && f.M == MatBark {
				continue
			}
			at := func(u, w, h float64) V3 {
				return bounds.offset(c, along.Mul(rx*u).Add(across.Mul(ry*w)).Add(normal.Mul(h)))
			}
			t := xteH(seed, serial)
			e := math.Min(.014, .29*ry)
			dark := f.C.Scale(.54)
			light := f.C.Mix(hexc(0xfff4d1), .32)
			extra.SetMat(f.M)
			switch f.M {
			case MatBark, MatLog, MatPlank:
				// Bark splits curl away on one edge, revealing pale cambium.
				a, b := at(-.69, -.2, .001), at(.73, .12, .001)
				notch := at(t*.45-.3, .13, e)
				extra.Face(dark, a, at(.08, -.27, .002), notch)
				extra.Face(light, notch, at(.08, -.27, .002), b)
				extra.Face(f.C.Scale(.83), a, notch, at(-.14, .31, .001))
			case MatSkin, MatChitin:
				// A raised two-tone scale or a pale fleck on a fungus cap.
				a, b := at(-.47, 0, .002), at(.55, 0, .002)
				extra.Face(light, a, b, at(-.03, .59, e))
				extra.Face(f.C.Scale(.83), a, at(-.03, -.48, e*.52), b)
			case MatCrystal, MatRock, MatGround, MatStone:
				// Interlocking mineral veins and glints on the broken edge.
				a, b, d := at(-.77, -.21, .001), at(.11, t*.65-.24, e), at(.75, .31, .001)
				inner := at(-.02, -.31, e*.55)
				if f.M == MatCrystal || ice {
					light = f.C.Mix(hexc(0xe4faff), .51)
				}
				if k == NGold && f.M == MatRock {
					light = f.C.Mix(hexc(0xf5cd6d), .53)
				}
				extra.Face(dark, a, inner, b)
				extra.Face(light, inner, d, b)
				extra.Face(f.C.Scale(1.16), b, d, at(.16, .52, .002))
				if t > .53 {
					extra.Face(light, a, b, at(-.28, .17, .003))
				}
			default:
				// Inlaid lock on a reliquary, recessed vent on a salvage or hydroponic site.
				if k == NRelic || k == NMonument {
					a, b, d, four := at(-.58, 0, .003), at(0, -.57, .003), at(.58, 0, .003), at(0, .57, .003)
					crown := at(0, 0, e)
					extra.Face(dark, a, b, crown)
					extra.Face(f.C, b, d, crown)
					extra.Face(light, d, four, crown)
					extra.Face(f.C.Scale(1.23), four, a, crown)
				} else {
					extra.Quad(dark, at(-.51, -.37, .001), at(.51, -.37, .001), at(.51, .37, .001), at(-.51, .37, .001))
					for _, row := range []float64{-.21, .13} {
						extra.Quad(light, at(-.43, row, .002), at(.43, row, .002), at(.43, row+.14, .006), at(-.43, row+.14, .006))
					}
				}
			}
			budget--
		}
	}
	extra.SetMat(MatLeaf)
	for band, row := range buds {
		for i, b := range row {
			if b.score == 0 {
				continue
			}
			out := b.pos.Sub(centre)
			out.Z = 0
			out = out.Norm()
			side := v3(-out.Y, out.X, 0)
			n := seed + band*47 + i
			length := math.Min(.156, span.X*.13) * (.69 + .5*xteH(n, 32))
			// Link outer sprays to the inner canopy with a tapering twig.
			seat := lerp3(b.pos, centre, .38)
			seat.Z = b.pos.Z + (centre.Z-b.pos.Z)*.12
			delta := side.Mul(.083 * length)
			l, r := bounds.offset(seat, delta), bounds.offset(seat, delta.Mul(-1))
			knot := bounds.offset(seat, v3(0, 0, length*.115))
			twig := b.col.Mix(hexc(0x473323), .62)
			extra.SetMat(MatBark)
			extra.Face(twig.Scale(.72), l, r, b.pos)
			extra.Face(twig, r, knot, b.pos)
			extra.Face(twig.Scale(1.32), knot, l, b.pos)
			extra.SetMat(MatLeaf)
			for j := -1; j <= 1; j++ {
				axis := out.Add(side.Mul(float64(j) * .87))
				axis.Z = .42 - drop + .41*xteS(n, j)
				tip := bounds.offset(b.pos, axis.Mul(length))
				mid := lerp3(b.pos, tip, .48)
				tangent := v3(-axis.Y, axis.X, 0).Norm().Mul(width * length)
				left, right := bounds.offset(mid, tangent), bounds.offset(mid, tangent.Mul(-1))
				rib := bounds.offset(mid, v3(0, 0, length*.21))
				tone := b.col.Scale(.97 + .16*xteH(n, j))
				if ice && j == 0 {
					tone = tone.Mix(hexc(0xe3f4ff), .45)
				}
				extra.Face(tone.Scale(.78), b.pos, left, rib)
				extra.Face(tone, left, tip, rib)
				extra.Face(tone.Scale(1.22), tip, right, rib)
				extra.Face(tone.Scale(.95), right, b.pos, rib)
			}
		}
	}
	// A tip against the envelope can collapse into its neighbour.
	for _, p := range extra.Parts {
		valid := p.F[:0]
		for _, f := range p.F {
			if f.P[1].Sub(f.P[0]).Cross(f.P[2].Sub(f.P[0])).Len() > 1e-9 {
				valid = append(valid, f)
			}
		}
		if len(valid) > 0 {
			p.F = valid
			m.Parts = append(m.Parts, p)
		}
	}
}

// The animals' poses, skeletal landmarks and silhouettes are shared with
// captured herds. Colour the original hide without adding a second surface.
func coat35(m *Mesh, k NatKind, variant int, lo, span V3) {
	for _, p := range m.Parts {
		for i := range p.F {
			f := &p.F[i]
			if f.Glow || len(f.P) == 0 {
				continue
			}
			switch f.M {
			case MatSkin, MatFur, MatChitin, MatPaint, MatMetal:
			default:
				continue
			}
			c := V3{}
			for _, q := range f.P {
				c = c.Add(q)
			}
			c = c.Mul(1 / float64(len(f.P))).Sub(lo)
			x, z := c.X/math.Max(.001, span.X), c.Z/math.Max(.001, span.Z)
			if z < .2 || z > .96 {
				continue
			}
			phase := 2 * float64(variant)
			shade := .94 + .13*z
			if z < .47 {
				f.C = f.C.Mix(hexc(0xe2ceb0), .13)
			}
			if x > .15 && x < .7 && z > .43 {
				switch k {
				case NDeer:
					if math.Cos(43*x+phase)*math.Sin(41*z-3*x) > .54 {
						shade += .24
					}
				case NBoar:
					if math.Cos(29*x-7*z+phase) > .64 {
						shade -= .17
					}
				case NSheep:
					shade += .07 * math.Sin(x*42+z*28+phase)
				}
			}
			f.C = f.C.Scale(shade)
		}
	}
}

// Add a hinged gill plate, silver lateral line and individual fin rays before
// the school transform. Tail rays follow the same four beats as the membrane.
func refineFish35(m *Mesh, c RGB, sway float64) {
	m.SetMat(MatSkin)
	light := c.Mix(hexc(0xfff8dc), .68)
	for _, s := range []float64{-1, 1} {
		g := v3(.166, s*.068, .014)
		a, b, d := v3(.179, s*.04, .048), v3(.132, s*.075, .006), v3(.173, s*.049, -.022)
		m.Face(light, a, b, g)
		m.Face(c.Scale(.52), b, d, g)
		m.Face(c.Scale(.86), d, a, g)
		edge := v3(-.17, s*.071, 0)
		flank := v3(.05, s*.091, 0)
		m.Quad(light, edge, flank, flank.Add(v3(0, -s*.009, .014)), edge.Add(v3(0, -s*.009, .013)))
		m.Face(light, flank, b, flank.Add(v3(0, -s*.009, .014)))
		for j := 0; j < 4; j++ {
			u := float64(j) * .217
			tip := lerp3(v3(-.48, sway-.08, .12), v3(-.41, sway, .03), u)
			if s < 0 {
				tip = lerp3(v3(-.48, sway+.08, -.06), v3(-.41, sway, .03), u)
			}
			base := v3(-.28, 0, .01)
			m.Face(c.Scale(1.25), base, tip, lerp3(tip, v3(-.41, sway, .03), .11))
			along := lerp3(v3(.03, s*.07, .01), v3(-.13, s*.06, .01), u)
			m.Face(c.Scale(.92), along, along.Sub(v3(.008, 0, 0)), v3(-.09, s*.15, -.035))
		}
	}
	for i := 0; i < 5; i++ {
		x := -.157 + .053*float64(i)
		m.Face(light, v3(x, 0, .07), v3(x+.014, 0, .07), v3(-.08, 0, .19))
	}
}
