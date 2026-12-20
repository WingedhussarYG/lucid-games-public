package main

import "math"

func deremevCrown27(m *Mesh, center V3, rx, ry, h, phase float64, color RGB) {
	const sides = 11
	rad := []float64{.12, .67, 1, .94, .57, .09}
	zs := []float64{-.53, -.37, -.03, .25, .60, .73}
	var prev [sides]V3
	for i, r := range rad {
		var row [sides]V3
		for j := range row {
			ang := 2 * math.Pi * float64(j) / sides
			s, c := math.Sincos(ang)
			lobes := 1 + .083*math.Sin(3*ang+phase) + .059*math.Sin(5*ang+phase*.73)
			row[j] = center.Add(v3(rx*c*r*lobes+.10*rx*zs[i], ry*s*r*lobes, h*(zs[i]+.074*r*math.Sin(4*ang+.83*phase))))
		}
		if i > 0 {
			for j := range row {
				k := (j + 1) % sides
				shade := .66 + .072*float64(i) + .028*math.Cos(phase+float64(j)*1.77)
				m.Face(color.Scale(shade), prev[j], prev[k], row[k], row[j])
			}
		}
		prev = row
	}
	m.Face(color.Scale(1.08), prev[:]...)
}
func deremevWorldTree27(m *Mesh, variant int) {
	bark, wood, moss, leaf := hexc(0x645052), hexc(0x8e715c), hexc(0x527b52), hexc(0x538e65)
	pool := hexc(0x72b9b2)
	f := WorldFrame()
	phase := .07 * float64(variant%3)
	m.Begin(1)
	m.SetMat(MatBark)
	spine := []V3{v3(-.015, .003, .009), v3(-.006, .008, .133), v3(.018, -.004, .255), v3(.020, -.010, .418), v3(-.015, -.006, .561), v3(-.033, .026, .687), v3(-.013, .039, .798), v3(.027, .040, .929)}
	deremevLimb27(m, spine, []float64{.113, .093, .077, .063, .071, .061, .045, .018}, 12, bark, .3)

	for j := 0; j < 10; j++ {
		t := float64(j)
		ang := t*2.39996 + phase
		sin, cos := math.Sincos(ang)
		u, v := v3(cos, sin, 0), v3(-sin, cos, 0)
		reach := .268 + .086*(.5+.5*math.Sin(t*1.64+.5))
		base := u.Mul(.060).Add(v3(.009, 0, .16+.060*math.Sin(t*.87)))
		elbow := u.Mul(.135).Add(v.Mul(.026 * math.Sin(t))).Add(v3(0, 0, .115+.03*math.Cos(t)))
		arch := u.Mul(.196).Add(v.Mul(.036)).Add(v3(0, 0, .036+.040*float64(j%3)/2))
		toe := u.Mul(reach).Add(v.Mul(.023 * math.Sin(t+.6))).Add(v3(0, 0, .013))
		tip := u.Mul(reach + .056).Add(v.Mul(-.024)).Add(v3(0, 0, .007))
		m.SetMat(MatBark)
		deremevLimb27(m, []V3{base, elbow, arch, toe, tip}, []float64{.044, .033, .025, .017, .002}, 8, bark.Scale(1.03), t)
		off := v.Mul(.015)
		deremevLimb27(m, []V3{base.Add(off), elbow.Add(off).Add(v3(0, 0, .012)), arch.Add(v3(0, 0, .019)), toe.Add(v.Mul(.027))}, []float64{.009, .009, .006, .001}, 5, wood, t)
		if j%2 == 0 {
			m.SetMat(MatLeaf)
			deremevCrown27(m, arch.Add(v3(0, 0, .035)), .035, .028, .026, t, moss)
			m.SetMat(MatBark)
			b := arch.Add(v.Mul(.048))
			deremevLimb27(m, []V3{arch, b.Add(v3(0, 0, -.011)), b.Add(v.Mul(.057)).Add(v3(0, 0, -.027))}, []float64{.010, .006, .001}, 5, wood, t)
		}
	}
	for j := 0; j < 7; j++ {
		t := float64(j)
		ang := t*2*math.Pi/7 + .36
		path := make([]V3, 6)
		for n := range path {
			z := .098 + float64(n)*.101
			s, c := math.Sincos(ang + .58*math.Sin(z*4.7+phase))
			r := .080 - .020*(float64(n)/5)
			if n == 0 {
				r = .098
			}
			path[n] = v3(c*r+.010*math.Sin(z*6), s*r, z)
		}
		m.SetMat(MatBark)
		deremevLimb27(m, path, []float64{.010, .013, .012, .010, .009, .003}, 6, wood.Scale(.89), t)
	}
	for tier := 0; tier < 3; tier++ {
		count := []int{7, 6, 4}[tier]
		reach := []float64{.32, .26, .154}[tier]
		for j := 0; j < count; j++ {
			t := float64(j)
			ang := 2*math.Pi*t/float64(count) + float64(tier)*1.13 + phase
			sn, cs := math.Sincos(ang)
			u, v := v3(cs, sn, 0), v3(-sn, cs, 0)
			height := .46 + float64(tier)*.152 + .04*math.Sin(2.24*t)
			start := v3(-.012, .007, height)
			fork := start.Add(u.Mul(reach * .45)).Add(v.Mul(.034)).Add(v3(0, 0, .102))
			terminal := start.Add(u.Mul(reach)).Add(v.Mul(.062 * math.Sin(t))).Add(v3(0, 0, .19+.022*math.Cos(t)))
			m.Begin(2)
			m.SetMat(MatBark)
			deremevLimb27(m, []V3{start, lerp3(start, fork, .5).Add(v3(0, 0, .017)), fork, lerp3(fork, terminal, .58), terminal}, []float64{.042 - .007*float64(tier), .035 - .005*float64(tier), .026, .018, .007}, 8, bark, float64(tier)+t)
			for _, sg := range []float64{-1, 1} {
				tip := terminal.Add(v.Mul(sg * (.077 - .015*float64(tier)))).Add(u.Mul(.025)).Add(v3(0, 0, .058+.017*sg))
				m.SetMat(MatBark)
				deremevLimb27(m, []V3{fork, lerp3(fork, tip, .69), tip}, []float64{.020, .012, .003}, 6, bark.Scale(1.05), sg+t)
				m.SetMat(MatLeaf)
				rx := .12 - .017*float64(tier) + .014*math.Sin(t+.8*sg)
				col := leaf.Mix(hexc(0x7aa75f), .2+.12*math.Sin(t+sg))
				deremevCrown27(m, tip, rx, rx*.87, .098, t+.76*sg, col)
				deremevCrown27(m, tip.Add(v.Mul(sg*.055)).Add(v3(0, 0, -.028)), rx*.72, rx*.63, .061, t*1.62, col.Scale(.96))
			}
			if tier == 0 && j%2 == 0 {
				m.SetMat(MatLeaf)
				q := lerp3(fork, terminal, .76)
				deremevLimb27(m, []V3{q, q.Add(v.Mul(.012)).Add(v3(0, 0, -.07)), q.Add(v.Mul(-.012)).Add(v3(0, 0, -.16)), q.Add(v.Mul(.008)).Add(v3(0, 0, -.237))}, []float64{.006, .004, .004, .001}, 4, moss, t)
			}
		}
	}
	m.Begin(2)
	m.SetMat(MatLeaf)
	deremevCrown27(m, v3(-.01, .024, 1.004), .156, .146, .131, 1.7, hexc(0x74a366))
	deremevCrown27(m, v3(.047, -.032, .973), .115, .108, .075, .3, leaf)

	m.Begin(1)
	m.SetMat(MatGlass)
	for j := 0; j < 10; j++ {
		a0 := -1.47 + .22*float64(j)
		a1 := a0 + .22
		p := func(an, r float64) V3 { return f.P(.012+r*math.Cos(an), -.011+r*math.Sin(an), .006) }
		m.Face(pool.Scale(.85+.08*math.Cos(a0)), p(a0, .11), p(a0, .234), p(a1, .243), p(a1, .11))
	}
}

type ice27Ring struct{ z, rx, ry float64 }

func ice27Tier(m *Mesh, x, y float64, sides int, angle float64, body, trim RGB, tiers ...ice27Ring) {
	var prev []V3
	for i, ring := range tiers {
		cur := make([]V3, sides)
		for j := range cur {
			s, c := math.Sincos(angle + 2*math.Pi*float64(j)/float64(sides))
			cur[j] = v3(x+c*ring.rx, y+s*ring.ry, ring.z)
		}
		if i > 0 {
			col := body
			if i%3 == 0 {
				col = trim
			}
			for j := range cur {
				k := (j + 1) % len(cur)
				m.Face(col.Scale(.94+.06*math.Cos(.8*float64(j))), prev[j], prev[k], cur[k], cur[j])
			}
		}
		prev = cur
	}
	m.Face(trim, prev...)
}
func ice27SpirePost(m *Mesh, p V3, height, radius float64, body, rim, glow RGB) {
	m.Begin(1)
	m.SetMat(MatCeramic)
	R := func(z, r float64) ice27Ring { return ice27Ring{p.Z + z*height, r * radius, r * radius} }
	ice27Tier(m, p.X, p.Y, 8, math.Pi/8, body, rim, R(0, 1.12), R(.12, 1), R(.18, 1.10), R(.23, .85), R(.57, .58), R(.62, .73), R(.68, .57), R(.88, .28), R(1, .022))
	for j := 0; j < 4; j++ {
		s, c := math.Sincos(float64(j) * math.Pi / 2)
		P := func(rad, t, z float64) V3 { return p.Add(v3(radius*(rad*c-t*s), radius*(rad*s+t*c), height*z)) }
		m.SetMat(MatMetal)
		m.Face(rim, P(.88, 0, .21), P(.73, -.26, .43), P(.73, 0, .78), P(.73, .26, .43))
		m.Face(body.Scale(.75), P(.66, -.23, .52), P(.95, -.09, .63), P(1.09, -.02, .78), P(.69, .09, .61))
		m.SetMat(MatGlass)
		m.Glow(glow, P(.81, -.07, .29), P(.79, 0, .53), P(.80, .07, .29), P(.83, 0, .236))
	}
}
func ice27Spike(m *Mesh, start, mid, tip V3, width float64, body RGB) {
	deremevLimb27(m, []V3{start, mid, tip}, []float64{width, width * .56, .001}, 5, body, .7)
}
func frostwardWall27(m *Mesh, gate bool, variant int) {
	body, rim, rune := hexc(0x334550), hexc(0x637e8d), hexc(0x75b9d3)
	m.Begin(1)
	m.SetMat(MatSlate)
	box := func(x, y, z, w, d, h float64, col RGB) {
		m.BevelBox(WorldFrame().At(x, y, z), w, d, h, .010, col, col.Mix(rim, .47))
	}
	sections := [][2]float64{{-.50, .50}}
	if gate {
		sections = [][2]float64{{-.50, -.151}, {.151, .50}}
	}
	for _, seg := range sections {
		x := (seg[0] + seg[1]) * .5
		w := (seg[1] - seg[0]) * .5
		box(x, 0, .026, w, .116, .026, body)
		box(x, 0, .101, w, .097, .073, body)
		box(x, 0, .181, w, .079, .052, body)
		box(x, 0, .231, w, .096, .015, rim)
		// Shallow cladding follows each segment, including the open archway.
		for _, side := range []float64{-1, 1} {
			for row := 0; row < 3; row++ {
				n := max(4, int(w*18)) + row%2
				for i := 0; i < n; i++ {
					u := x - w + (2*float64(i)+1)*w/float64(n)
					m.BevelBox(WorldFrame().At(u, side*.096, .071+.038*float64(row)), w*.976/float64(n), .005, .018, .002, rim, body.Scale(.92+.065*float64((i+row)%4)))
				}
			}
		}
		for i := 0; i < 3; i++ {
			t := (float64(i) + .5) / 3
			p := seg[0] + t*(seg[1]-seg[0])
			for _, sg := range []float64{-1, 1} {
				a := v3(p, sg*.11, .018)
				mid := v3(p, sg*.084, .157)
				tip := v3(p-.032, sg*.071, .294+.020*math.Sin(float64(i+variant)))
				m.SetMat(MatMetal)
				ice27Spike(m, a, mid, tip, .022, rim)
				m.SetMat(MatGlass)
				u := v3(p+.03, sg*.097, .130)
				m.Glow(rune, u.Add(v3(-.005, 0, 0)), u.Add(v3(0, 0, .035)), u.Add(v3(.006, 0, .008)), u.Add(v3(0, 0, -.009)))
			}
		}
	}
	if !gate {
		for _, x := range []float64{-.469, .469} {
			ice27SpirePost(m, v3(x, 0, 0), .358, .053, body, rim, rune)
		}
		return
	}
	for _, sg := range []float64{-1, 1} {
		ice27SpirePost(m, v3(sg*.207, 0, .001), .532, .094, body, rim, rune)
	}

	inner := []V3{v3(-.153, 0, .178), v3(-.133, 0, .252), v3(-.075, 0, .317), v3(0, 0, .372), v3(.075, 0, .317), v3(.133, 0, .252), v3(.153, 0, .178)}
	for i := 1; i < len(inner); i++ {
		p, q := inner[i-1], inner[i]
		var near, far [4]V3
		for j, sg := range []float64{-1, 1} {
			a, b := p.Add(v3(0, .069*sg, 0)), q.Add(v3(0, .069*sg, 0))
			a2, b2 := a.Add(v3(0, 0, .042)), b.Add(v3(0, 0, .042))
			if j == 0 {
				near = [4]V3{a, b, b2, a2}
			} else {
				far = [4]V3{a, b, b2, a2}
			}
			m.SetMat(MatMetal)
			m.Face(rim, a, b, b2, a2)
		}
		m.Face(body, near[0], near[1], far[1], far[0])
		m.Face(rim, near[2], near[3], far[3], far[2])
	}
	m.SetMat(MatMetal)
	ice27Spike(m, v3(0, 0, .362), v3(0, 0, .417), v3(0, 0, .509), .035, rim)
}

var (
	iceBlueSteel251 = hexc(0x293849)
	iceSteel251     = hexc(0x647789)
	iceFrost251     = hexc(0x74bde3)
	iceRune251      = hexc(0x5fc8ff)
	iceSnow251      = hexc(0xd0dce1)
)

func iceBlade251(m *Mesh, a, b, c V3, width float64, col RGB) {
	dir := c.Sub(a).Norm()
	w := dir.Cross(v3(0, 0, 1))
	if w.Len() < .002 {
		w = v3(1, 0, 0)
	}
	w = w.Norm()
	d := w.Cross(dir).Norm()
	var last [4]V3
	for j, p := range []V3{a, b} {
		r := width * []float64{1, .59}[j]
		row := [4]V3{p.Add(w.Mul(r)), p.Add(d.Mul(r * .46)), p.Sub(w.Mul(r)), p.Sub(d.Mul(r * .46))}
		if j > 0 {
			for i := range row {
				k := (i + 1) % 4
				m.Face(col.Scale([]float64{1.25, .88, .76, 1.07}[i]), last[i], last[k], row[k], row[i])
			}
		}
		last = row
	}
	for i := range last {
		m.Face(col.Scale([]float64{1.25, .87, .75, 1.08}[i]), last[i], last[(i+1)%4], c)
	}
}

func iceLancet251(m *Mesh, f Frame, w, h, depth float64, glow RGB) {
	pts := [][2]float64{{-1, 0}, {1, 0}, {.97, .53}, {.65, .75}, {0, 1}, {-.65, .75}, {-.97, .53}}
	in := make([]V3, len(pts))
	outer := make([]V3, len(pts))
	front := make([]V3, len(pts))
	for i, p := range pts {
		outer[i] = f.P(w*p[0], 0, h*p[1])
		front[i] = f.P(w*.76*p[0], -.0015, h*(.065+.825*p[1]))
		in[i] = f.P(w*.76*p[0], depth, h*(.065+.825*p[1]))
	}
	m.SetMat(MatMetal)
	for j := range pts {
		k := (j + 1) % len(pts)
		m.Face(iceSteel251.Scale(.86), outer[j], outer[k], front[k], front[j])
		m.Face(iceBlueSteel251.Scale(.68), front[j], front[k], in[k], in[j])
	}

	m.Face(hexc(0x142131), in...)
	m.SetMat(MatCrystal)
	for _, sg := range []float64{-1, 1} {
		for _, x := range []float64{.19, .43} {
			p := func(xx, zz float64) V3 { return f.P(sg*w*xx, depth-.002, h*zz) }
			m.Glow(glow.Scale(1.06-.42*x), p(x-.073, .16), p(x+.072, .2), p(x+.065, .57-.18*x), p(x-.018, .68-.27*x), p(x-.08, .49))
		}
	}
}

func iceSpire251(m *Mesh, p V3, r, h float64, crown bool) {
	shell, rim := iceBlueSteel251, iceSteel251
	ring := func(z, k float64) ice27Ring { return ice27Ring{p.Z + z*h, r * k, r * k} }
	m.SetMat(MatMetal)
	walls := []ice27Ring{
		ring(0, 1.04), ring(.055, 1.13), ring(.12, .98), ring(.18, 1.04),
		ring(.215, .87), ring(.51, .74), ring(.565, .94), ring(.625, .89), ring(.665, .65),
	}
	if !crown {
		walls = append(walls, ring(.76, .49), ring(.79, .51), ring(.92, .24), ring(1, .012))
	}
	ice27Tier(m, p.X, p.Y, 8, math.Pi/8, shell, rim, walls...)
	if crown {

		m.SetMat(MatCrystal)
		ice27Tier(m, p.X, p.Y, 6, math.Pi/6, hexc(0x3d8aa8), iceFrost251,
			ring(.662, .44), ring(.706, .53), ring(.82, .38), ring(.9, .13))
		m.SetMat(MatMetal)
		ice27Tier(m, p.X, p.Y, 8, math.Pi/8, shell, rim, ring(.901, .25), ring(.917, .31), ring(1, .009))
	}
	for j := 0; j < 4; j++ {
		a := float64(j) * math.Pi / 2
		f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(a)
		P := func(x, y, z float64) V3 { return f.P(x*r, y*r, z*h) }
		iceBlade251(m, P(0, -1.06, .045), P(0, -1.14, .255), P(0, -.81, .57), r*.135, rim)

		iceBlade251(m, P(.15, -.86, .48), P(.13, -1.09, .601), P(.14, -1.04, .715), r*.20, rim)
		iceLancet251(m, f.At(0, -.897*r, .275*h), r*.305, h*.26, r*.027, iceFrost251)
		if crown {
			m.SetMat(MatMetal)
			iceBlade251(m, P(0, -.58, .646), P(0, -.90, .785), P(0, -.69, 1.023), r*.20, rim)
			iceBlade251(m, P(0, -.45, .69), P(0, -.58, .80), P(0, -.20, .919), r*.075, rim)
			m.SetMat(MatCrystal)
			m.Glow(iceRune251, P(-.105, -.484, .705), P(.095, -.476, .722), P(.103, -.339, .823), P(-.015, -.214, .87), P(-.09, -.342, .815))
		}
	}
}

func iceThrone251(m *Mesh) {
	shell, rim := iceBlueSteel251, iceSteel251
	m.SetMat(MatSlate)

	ice27Tier(m, 0, .035, 10, .16, hexc(0x3f5265), hexc(0x8393a0),
		ice27Ring{.002, .465, .399}, ice27Ring{.053, .476, .402}, ice27Ring{.114, .412, .368}, ice27Ring{.139, .406, .355})
	ice27Tier(m, 0, .038, 8, math.Pi/8, shell, rim,
		ice27Ring{.115, .369, .320}, ice27Ring{.164, .374, .325}, ice27Ring{.228, .328, .29}, ice27Ring{.251, .340, .302}, ice27Ring{.272, .313, .275})

	for j := 0; j < 10; j++ {
		k := float64(j)
		y := -.469 + k*.0193
		z := .010 + k*.0128
		m.Box(-.109, y-.011, .002, .109, y+.011, z+.009, rim.Scale(.81), iceSnow251.Mix(rim, .38))
	}
	for _, s := range []float64{-1, 1} {
		for j := 0; j < 4; j++ {
			k := float64(j)
			y := -.439 + .050*k
			z := .03 + .031*k
			m.BevelBox(WorldFrame().At(s*.117, y, z), .013, .025, z*.71, .004, shell, rim)
		}

		iceSpire251(m, v3(.165*s, -.268, .06), .038, .253, false)
	}

	for j := 0; j < 4; j++ {
		a := float64(j) * math.Pi / 2
		f := WorldFrame().At(0, .032, .131).Yaw(a)
		m.SetMat(MatMetal)
		m.BevelBox(f.At(0, -.204, .063), .083, .102, .063, .011, shell, rim)
		for _, s := range []float64{-1, 1} {
			m.Face(rim.Scale(.82), f.P(s*.114, -.298, .11), f.P(s*.115, -.092, .11), f.P(0, -.088, .269), f.P(0, -.29, .228))
			iceBlade251(m, f.P(s*.128, -.242, .021), f.P(s*.116, -.221, .159), f.P(s*.083, -.143, .287), .019, rim)
		}
		iceLancet251(m, f.At(0, -.308, .006), .072, .219, .009, iceRune251)
	}

	for _, q := range [][4]float64{{-.238, .150, .067, .551}, {.231, .150, .071, .641}, {-.265, -.079, .063, .444}, {.259, -.090, .065, .482}, {-.118, -.208, .048, .344}, {.119, -.208, .047, .348}} {
		iceSpire251(m, v3(q[0], q[1], .164), q[2], q[3], false)
	}
	iceSpire251(m, v3(-.097, .167, .235), .064, .722, false)
	iceSpire251(m, v3(.140, .103, .272), .063, .653, false)

	ice27Tier(m, 0, .036, 8, math.Pi/8, shell, rim, ice27Ring{.236, .211, .192},
		ice27Ring{.401, .192, .177}, ice27Ring{.429, .218, .196}, ice27Ring{.475, .207, .186}, ice27Ring{.502, .162, .15})
	for j := 0; j < 8; j++ {
		a := (float64(j) + .5) * math.Pi / 4
		f := WorldFrame().At(0, .037, 0).Yaw(a)
		iceBlade251(m, f.P(0, -.31, .187), f.P(0, -.245, .378), f.P(0, -.15, .544), .030, rim)
		iceBlade251(m, f.P(0, -.163, .438), f.P(0, -.226, .551), f.P(0, -.246, .692), .023, rim)
		iceLancet251(m, f.At(0, -.183, .296), .03, .100, .005, iceFrost251)
	}

	iceSpire251(m, v3(0, .035, .471), .130, .869, true)
	// A broken diadem and suspended ice prisms stand above the central lantern.
	for i := 0; i < 5; i++ {
		a := float64(i)*2*math.Pi/5 + .21
		f := WorldFrame().At(0, .035, 0).Yaw(a)
		z := 1.255 + .046*math.Cos(a+.49)
		m.SetMat(MatMetal)
		iceBlade251(m, f.P(.082, 0, 1.002), f.P(.158, 0, 1.124), f.P(.139, 0, z), .026, rim)
		m.SetMat(MatCrystal)
		q := f.P(.139, 0, z+.06)
		m.Frustum(q.X, q.Y, q.Z-.044, .044, .001, .021, 5, iceRune251)
		m.Frustum(q.X, q.Y, q.Z, .056, .021, .001, 5, iceSnow251)
	}
}

// The summit marker still describes the rock and its collision footprint.
// Recover the map size before rounding the independent canopy scale. Scaling
// the already-rounded marker would give a different result on most maps.
func summitTreeSpan(rock float64) float64 {
	for _, size := range mapSizes {
		n := float64(size.N)
		if math.Round(n*.142) == rock {
			return math.Round(n * .325)
		}
	}
	return math.Round(rock * .325 / .142)
}

// Older saves used a large footprint for the tree instead of a smaller
// footprint for the rock. Convert a copy for local mesh coordinates and
// draw bounds only. World position, fog and pathing use the saved footprint.
func summitRenderMarker(o megaObj) megaObj {
	if o.K != mkTerovak {
		return o
	}
	o.K, o.H, o.V = mkDeremevCrag251, 0, 0
	old := float64(o.FP)
	for _, size := range mapSizes {
		n := float64(size.N)
		if math.Round(n*.311) == old {
			o.FP = int8(math.Round(n * .142))
			return o
		}
	}
	o.FP = int8(math.Round(old * .142 / .311))
	return o
}

func isSummitMarker(o megaObj) bool {
	return o.FP > 0 && (o.K == mkTerovak || o.K == mkDeremevCrag251 && o.H == 0 && o.V == 0)
}

func summitDrawSpan(o megaObj) float64 {
	if isSummitMarker(o) {
		return summitTreeSpan(float64(summitRenderMarker(o).FP))
	}
	return float64(o.FP)
}

func highTree31(m *Mesh, rock float64) {
	var tip V3
	for _, p := range m.Parts {
		for _, f := range p.F {
			for _, v := range f.P {
				if v.Z > tip.Z {
					tip = v
				}
			}
		}
	}
	span := summitTreeSpan(rock)
	// The ridges below the roots are part of the summit, not the tree.
	// Keep the root plane level and build the shoulder up underneath it.
	tip.Z *= .82
	const segments = 80
	var prev [segments]V3
	m.Begin(1)
	for i := 0; i < 5; i++ {
		var row [segments]V3
		for j := range row {
			a := float64(j) * 2 * math.Pi / segments
			sn, cs := math.Sincos(a)
			ridge := .5 + .24*math.Cos(7*a) + .18*math.Sin(11*a+.6) + .08*math.Cos(21*a)
			reach := .216 + .044*ridge
			for k := 0; k < 10; k++ {
				t := float64(k)
				az := t * 2.39996
				toe := .268 + .086*(.5+.5*math.Sin(t*1.64+.5)) + .064
				reach = math.Max(reach, toe-2.8*(1-math.Cos(a-az+.045)))
			}
			r := [5]float64{.225, reach, reach + .029*ridge, reach + .074*ridge, reach + .043 + .084*ridge}[i]
			z := [5]float64{.001, .002 + .002*ridge, -.036 + .025*ridge, -.084 + .037*ridge, -tip.Z / span}[i]
			row[j] = tip.Add(v3(cs*r, sn*r, z).Mul(span))
		}
		for j := range row {
			k := (j + 1) % segments
			tone := .82 + .22*xteH(j, 61+i) + .075*math.Sin(float64(j)*.53)
			if i == 0 {
				m.SetMat(MatGround)
				m.Face(hexc(0x576c43).Scale(tone), tip, row[j], row[k])
				continue
			}
			m.SetMat(MatRock)
			col := [5]uint32{0, 0x617840, 0x515f3d, 0x726e5f, 0x5d6051}[i]
			m.Face(hexc(col).Scale(tone), prev[j], row[j], row[k], prev[k])
		}
		if i == 2 {
			// Split rock faces and wind-stunted evergreens break up the rim.
			for j, p := range row {
				a := float64(j) * 2 * math.Pi / segments
				sn, cs := math.Sincos(a)
				u := xteH(j, 812)
				w := span * (.025 + .043*u)
				h := p.Z * (.63 + .51*xteH(j, 341))
				x, y := p.X+w*cs*.44, p.Y+w*sn*.44
				m.SetMat(MatRock)
				cliff := WorldFrame().At(x, y, 0).Yaw(a)
				quarry27Rock(m, cliff, w, w*.77, h, float64(j), hexc(0x655f53), hexc(0x838268))
				if j%3 != 0 {
					continue
				}
				x += w * cs * .57
				y += w * sn * .57
				size := .015 * span * (.65 + xteH(j, 831))
				m.SetMat(MatBark)
				m.Cylinder(x, y, .44*h, .27*h+size, .09*size, 6, hexc(0x503d30))
				m.SetMat(MatLeaf)
				for n := 0; n < 4; n++ {
					m.Frustum(x, y, .63*h+float64(n)*.53*size, size*1.55, size*(.92-.13*float64(n)), .04*size, 9, hexc(0x365849).Scale(.91+.115*float64(n)))
				}
			}
		}
		prev = row
	}
	tree := NewMesh()
	deremevWorldTree27(tree, 0)
	tree.Transform(func(p V3) V3 {
		q := p.Mul(span)
		q.Z = math.Max(0, q.Z)
		return tip.Add(q)
	})
	m.Append(tree)
}

// Keep the normal starting zoom. On this one map a player can keep
// scrolling out to frame the entire tree, including its rocky base.
func summitCamera(g *Game) (megaObj, bool) {
	if g.Map.Kind == "p_fogarof" {
		for _, o := range g.megas {
			if isSummitMarker(o) {
				// Keep the original centre, even if the two footprints
				// differ by an odd number of tiles.
				return o, true
			}
		}
	}
	return megaObj{}, false
}

func mapZoomFloor(g *Game, w, h int, base float64) float64 {
	o, ok := summitCamera(g)
	if !ok || base <= 0 || w <= 0 || h <= 0 {
		return .45
	}
	span := summitDrawSpan(o)
	// Reserve space for the top strip and the lower command panel.
	width := 1.55 * span * isoHX
	height := 1.68 * span * isoZ
	fit := math.Min(.88*float64(w)/width, .47*float64(h)/height) / base
	return math.Min(.45, fit)
}

// Allow vertical panning above the northern edge only near the crown.
// At full zoom-out the ordinary map boundary is sufficient.
func summitCameraTop(g *Game, r *Renderer) float64 {
	o, ok := summitCamera(g)
	if !ok || r.S <= 0 {
		return 0
	}
	half := float64(o.FP) / 2
	x, y := float64(o.X)+half, float64(o.Y)+half
	cx, cy := projIso(v3(x, y, g.Map.groundZ(x, y)))
	span := summitDrawSpan(o)
	// The front of the crown projects higher than the tallest vertex.
	// The maximum projected rise across all five sizes is 1.4587 spans.
	top := cy - 1.46*span*isoZ
	outside := math.Max(0, math.Abs(r.CamX-cx)-span*isoHX*.45)
	return math.Min(0, top+.31*float64(r.H)/r.S+outside*1.9)
}
