package main

import "math"

// The concept pack has four ground silhouettes. Only these mounts use the
// dinosaur skeleton. In particular, some riders have a second pair of limb
// groups for the animal's arms, and the flying reptiles also have four groups.
func kkrDinoKind(id int) (publicDinoKind, bool) {
	switch id {
	case 51182, 51183, 51184, 51188:
		return publicTheropod, true
	case 51189, 51190, 51197, 51198:
		return publicStego, true // lighter quadrupeds
	case 51191, 51192, 51199, 51200:
		return publicStego, true // club-tailed
	case 51193, 51194, 51201:
		return publicCeratops, true
	case 51195, 51196, 51221:
		return publicSauropod, true
	}
	return 0, false
}

type kkrRig struct {
	kind              publicDinoKind
	hip, shoulder     V3 // paired sockets, positive Y on the left
	hide, nail, belly RGB
	tail              float64
}

// Only edit the freshly decoded Kakaruku pack, before publishing it to the
// sprite cache. Keep the original bounds, head, rider, tack and colours.
func kkrBindRig(u *bakedUnit, kind publicDinoKind) {
	if u.dinosaur != nil || !u.living || u.stationary || len(u.groups) < 3 {
		return
	}
	pair := kind == publicTheropod
	var legs [5]bool
	var rear, front int
	rig := &kkrRig{kind: kind}
	for i, g := range u.groups {
		if i == 0 {
			continue
		}
		if i >= len(legs) || g.kind != 1 {
			return
		}
		p := g.pivot
		p.Y = math.Abs(p.Y)
		if p.X > 1.25 {
			if pair {
				continue
			}
			front++
			rig.shoulder = rig.shoulder.Add(p.Mul(.5))
		} else {
			rear++
			rig.hip = rig.hip.Add(p.Mul(.5))
		}
		legs[i] = true
	}
	if rear != 2 || (!pair && front != 2) {
		return
	}
	for _, sb := range u.subs {
		if !legs[sb.group] {
			continue
		}
		col := u.colors[sb.color]
		switch col.class {
		case 3:
			rig.hide = col.c.Scale(.86)
		case 9:
			rig.nail = col.c.Scale(.86)
		}
	}
	if rig.hide == (RGB{}) || rig.nail == (RGB{}) {
		return
	}
	rig.belly = rig.hide.Scale(.76)
	out := make([]bakedSub, 0, len(u.subs))
	for _, sb := range u.subs {
		if legs[sb.group] {
			continue
		}
		if sb.group == 0 && u.colors[sb.color].class == 3 {
			kkrCleanHide(u, &sb, rig)
		}
		if len(sb.t) > 0 {
			out = append(out, sb)
		}
	}
	if rig.tail >= -2 { // unrecognised pack, retain the original model
		return
	}
	u.subs = out
	u.dinosaur = rig
}

// The source also contains fixed kneecaps and dark shin markings in the
// torso layer. Replace the connected pieces of the old limbs, torso and
// underside together. This runs once at load, not once per pose.
func kkrCleanHide(u *bakedUnit, sb *bakedSub, r *kkrRig) {
	n := len(sb.v) / 3
	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	root := func(i int) int {
		for i != parent[i] {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	for i := 0; i < len(sb.t); i += 3 {
		a := root(int(sb.t[i]))
		parent[root(int(sb.t[i+1]))] = a
		parent[root(int(sb.t[i+2]))] = a
	}
	type region struct {
		low         bool
		left, right float64
	}
	parts := make([]region, n)
	for i := range parent {
		p := &parts[root(i)]
		x := u.lo.X + u.size.X*float64(sb.v[i*3])/65535
		p.left = math.Min(p.left, x)
		p.right = math.Max(p.right, x)
		z := u.lo.Z + u.size.Z*float64(sb.v[i*3+2])/65535
		p.low = p.low || z < r.hip.Z*.64
	}
	out := make([]uint16, 0, len(sb.t))
	for i := 0; i < len(sb.t); i += 3 {
		p := parts[root(int(sb.t[i]))]
		// Only the spine spans the tail base and the entire rib cage.
		// Side panels on the armoured variant also span both sockets.
		if p.left < -2 && p.right > r.hip.X+1 {
			r.tail = p.left
			continue
		}
		if p.low {
			continue
		}
		out = append(out, sb.t[i:i+3]...)
	}
	sb.t = out
}

// The original skin has a single low-poly shell from tail to neck.
// Use its measured endpoints as sockets for a continuous, tapered trunk.
// Each section gives x, lower/upper outline and half-width in pack units.
func (r *kkrRig) trunk(m *Mesh, point func(V3) V3) {
	type slice struct{ x, low, high, half float64 }
	long := r.kind == publicSauropod
	biped := r.kind == publicTheropod
	dx, dz := r.tail+3.245, 0.
	breadth := 1.
	if r.hip.Y > .7 {
		breadth = 1.44
	}
	if biped {
		dz = .452
	}
	tail := []slice{
		{-3.245, 1.18, 1.22, .026}, {-2.92, 1.138, 1.285, .082}, {-2.52, 1.117, 1.366, .137},
		{-2.03, 1.11, 1.491, .207}, {-1.55, 1.113, 1.654, .288}, {-1.15, 1.12, 1.848, .38},
		{-.85, 1.094, 2.027, .459}, {-.59, 1.049, 2.139, .532}, {-.30, .977, 2.218, .607},
	}
	if long {
		dx = r.tail + 4.32
		tail = []slice{
			{-4.32, 1.19, 1.23, .022}, {-3.85, 1.15, 1.289, .082}, {-3.33, 1.13, 1.376, .141},
			{-2.76, 1.135, 1.497, .211}, {-2.08, 1.163, 1.705, .318}, {-1.51, 1.135, 1.95, .413},
			{-1.11, 1.06, 2.105, .538}, {-.82, .958, 2.19, .63}, {-.50, .85, 2.245, .703},
		}
	}
	if biped {
		for i := range tail {
			p := &tail[i]
			t := -p.x / 3.245
			p.low += .245*t - .078*math.Sin(math.Pi*t)
			p.high += .245 * t
			p.half *= 1 + .16*math.Sin(math.Pi*t)
		}
	}
	trunk := []slice{
		{-.05, .921, 2.259, .671}, {.26, .848, 2.277, .708}, {.59, .815, 2.268, .733},
		{.88, .811, 2.24, .72}, {1.135, .858, 2.203, .666}, {1.38, .974, 2.163, .566},
		{1.56, 1.112, 2.133, .471}, {1.75, 1.298, 2.117, .379},
		{1.955, 1.504, 2.132, .316}, {2.173, 1.652, 2.147, .271}, {2.364, 1.73, 2.143, .232}, {2.524, 1.8, 2.061, .157},
	}
	if long {
		trunk = []slice{
			{-.175, .798, 2.278, .756}, {.24, .755, 2.276, .784}, {.67, .747, 2.235, .795},
			{1, .79, 2.17, .754}, {1.29, .881, 2.137, .689}, {1.559, 1.004, 2.133, .579},
			{1.805, 1.186, 2.185, .492}, {2.034, 1.435, 2.314, .413}, {2.231, 1.724, 2.514, .371},
			{2.412, 2.052, 2.76, .336}, {2.604, 2.398, 3.026, .306}, {2.813, 2.714, 3.255, .279},
			{3.009, 2.897, 3.391, .252}, {3.215, 2.999, 3.463, .234}, {3.420, 3.041, 3.475, .22}, {3.58, 3.082, 3.434, .163},
		}
	}
	// The tail club and facial features stay in their original groups.
	m.dtBegin(1, DtOrganic)
	const count = 20
	var prev, row [count]V3
	for i, s := range append(tail, trunk...) {
		b := 1 + (breadth-1)*clamp01((s.x+2.6)/1.55)*clamp01((2.23-s.x)/.94)
		low, high := s.low+dz, s.high+dz
		if biped && s.x > -.3 {
			low += .073 * clamp01(1.3-math.Abs(s.x-.63))
		}
		for j := range row {
			sn, cs := math.Sincos(2 * math.Pi * float64(j) / count)
			row[j] = point(v3(dx+s.x, s.half*b*cs, (high+low)*.5+(high-low)*.5*sn))
		}
		if i == 0 {
			for j := 1; j < count-1; j++ {
				m.Face(r.hide, row[0], row[j+1], row[j])
			}
		} else {
			for j := range row {
				n := (j + 1) % count
				v := math.Sin(2 * math.Pi * (float64(j) + .5) / count)
				col := r.hide.Mix(r.belly, clamp01((-v-.48)*2.1))
				m.Face(col, prev[j], prev[n], row[n], row[j])
			}
		}
		prev = row
	}
	m.Face(r.hide, prev[:]...)
}
func (r *kkrRig) draw(m *Mesh, c *SFCtx, point func(V3) V3, ground, scale, offsetX float64) {
	save := m.SetMat(MatPaint)
	r.trunk(m, point)
	for _, side := range []float64{-1, 1} {
		socket := func(p V3, front bool) {
			p.Y *= side
			pos := point(p)
			// Keep the soles under the resting sockets while the torso leans.
			restX := offsetX + p.X*scale
			kkrLeg(m, c, r.kind, pos, restX, ground, p.Z*scale, front, side, r.hide, r.nail)
		}
		socket(r.hip, false)
		if r.kind != publicTheropod {
			socket(r.shoulder, true)
		}
	}
	m.SetMat(save)
}

type kkrSection struct{ x, y, z, depth, width float64 }

// Continuous sections from the muscle belly to the sole; depth is the
// fore-aft radius. Adjacent sections share the same ring of vertices.
func kkrLoft(m *Mesh, base V3, h, size float64, rings []kkrSection, skin RGB, n int) {
	m.dtBegin(1, DtOrganic)
	var a, b [16]V3
	for i, r := range rings {
		r.depth *= size
		r.width *= size
		r.y *= size
		for j := 0; j < n; j++ {
			sn, cs := math.Sincos(2 * math.Pi * float64(j) / float64(n))
			b[j] = base.Add(v3(r.x+r.depth*cs, r.y+r.width*sn, r.z).Mul(h))
		}
		if i == 0 {
			m.Face(skin, b[:n]...)
		} else {
			col := skin.Scale(.87 + .13*clamp01(r.z*2.5))
			for j := 0; j < n; j++ {
				k := (j + 1) % n
				m.Face(col, a[j], b[j], b[k], a[k])
			}
		}
		a = b
	}
	for j := 0; j < n/2; j++ {
		a[j], a[n-1-j] = a[n-1-j], a[j]
	}
	m.Face(skin.Scale(.76), a[:n]...)
}

// An alternating stance/swing cycle. Phase is required at the two
// mid-stride frames where both legs have the same horizontal displacement.
func kkrStep(c *SFCtx, side float64, front bool, kind publicDinoKind) (stride, lift float64) {
	if c.Anim != 1 {
		return 0, 0
	}
	phase := 2 * math.Pi * float64(c.Frame) / float64(walkFrames)
	if side < 0 {
		phase += math.Pi
	}
	reach, rise := .155, .074
	if kind == publicTheropod {
		reach, rise = .215, .114
	}
	if kind == publicSauropod {
		reach, rise = .118, .056
	}
	if front {
		phase += math.Pi * .78
	}
	sn, cs := math.Sincos(phase)
	return reach * sn, rise * math.Pow(math.Max(0, cs), 2)
}

// Coordinates are proportions of the animal's socket height. Each row
// follows the leg downwards; the elbow bends back and the knee bends forward.
func kkrLeg(m *Mesh, c *SFCtx, kind publicDinoKind, p V3, restX, ground, restHeight float64, front bool, side float64, skin, nail RGB) {
	h := p.Z - ground
	if h <= 0 {
		return
	}
	base := v3(p.X, p.Y, ground)
	step, lift := kkrStep(c, side, front, kind)
	// Plant the same sole through all attack poses, including the full lean.
	size := restHeight / h
	dx := step + (restX-p.X)/h
	if kind == publicTheropod {
		// Femur slopes forward, the tibia slopes back to an elevated ankle.
		// Three separate digits carry the weight. The middle one is longest.
		knee := .155 + .48*dx + .44*lift
		ankle := -.066 + .83*dx - .45*lift
		toe := .047*size + dx
		y := -.038 * side
		kkrLoft(m, base, h, size, []kkrSection{
			{-.044, -.04 * side, 1.106, .111, .092},
			{-.06, -.023 * side, 1.023, .229, .154},
			{-.033 + .06*dx, 0, .926, .264, .183},
			{.021 + .17*dx, .009 * side, .813, .249, .178},
			{.082 + .32*dx + .22*lift, .011 * side, .703 + .35*lift, .203, .148},
			{knee - .021, .006 * side, .601 + .62*lift, .152, .112},
			{knee, 0, .538 + .72*lift, .126, .105},
			{knee - .037, -.004 * side, .483 + .80*lift, .126, .103},
			{knee*.49 + ankle*.51, -.011 * side, .403 + .9*lift, .119, .094},
			{ankle + .029, -.02 * side, .308 + lift, .084, .069},
			{ankle, -.023 * side, .254 + lift, .079, .067},
			{ankle*.62 + toe*.38, -.029 * side, .173 + lift, .062, .058},
			{toe - .018, y, .093 + lift, .075, .074},
			{toe + .007, y, .061 + lift, .095, .083},
			{toe + .012, y, .022 + lift, .086, .077},
			{toe + .014, y, lift, .066, .062},
		}, skin, 14)
		pos := func(x, off, z float64) V3 { return base.Add(v3(toe+x*size, (y+off)*size, lift+z*size).Mul(h)) }
		for i := -1; i <= 1; i++ {
			d := float64(i)
			end := .227 - .05*math.Abs(d)
			a, b, e := pos(.018, .036*d, .044), pos(.105, .065*d, .038), pos(end, .108*d, .028)
			m.Rod(a, b, .041*restHeight, .036*restHeight, 9, skin.Scale(.90))
			m.Rod(b, e, .036*restHeight, .027*restHeight, 9, skin.Scale(.86))
			m.Rod(e, pos(end+.058, .121*d, .008), .025*restHeight, .004*restHeight, 8, nail.Scale(.76))
		}
		return
	}
	// Heavy quadrupeds have a broad, elevated shoulder, fuller haunches,
	// a short metapodium and a wide pad. Long-necked animals stand straighter.
	long := kind == publicSauropod
	horn := kind == publicCeratops
	k := 1.
	if long {
		k = 1.07
	}
	if horn {
		k = 1.08
	}
	y := -.054 * side
	knee, ankle, toe := .102+.47*dx+.31*lift, -.043+.83*dx, .026*size+dx
	if long {
		knee = .052 + .47*dx + .3*lift
		ankle = -.021 + .83*dx
		y = -.037 * side
	}
	if front {
		// A gently everted elbow and a narrower wrist, under the shoulder.
		k *= .88
		if horn {
			k *= 1.1
		}
		elbow := -.106 + .49*dx - .44*lift
		if long {
			elbow = -.046 + .49*dx - .25*lift
		}
		wrist := .067 + .91*dx
		toe = .055*size + dx
		if long {
			wrist = .035 + .91*dx
		}
		kkrLoft(m, base, h, size, []kkrSection{
			{-.081, -.08 * side, 1.188, .112 * k, .103 * k},
			{-.072, -.05 * side, 1.105, .210 * k, .163 * k},
			{-.045, -.016 * side, .990, .250 * k, .194 * k},
			{-.028 + .10*dx, .012 * side, .874, .251 * k, .191 * k},
			{-.045 + .26*dx, .029 * side, .739 + .23*lift, .213 * k, .166 * k},
			{elbow + .012, .042 * side, .605 + .63*lift, .175 * k, .134 * k},
			{elbow, .044 * side, .535 + .77*lift, .164 * k, .134 * k},
			{.65*elbow + .35*wrist, .026 * side, .457 + .9*lift, .156 * k, .130 * k},
			{.26*elbow + .74*wrist, -.004 * side, .326 + lift, .129 * k, .109 * k},
			{wrist, .67 * y, .223 + lift, .115 * k, .102 * k},
			{wrist, y, .166 + lift, .134 * k, .119 * k},
			{toe + .013, y, .112 + lift, .161 * k, .141 * k},
			{toe + .023, y, .046 + lift, .182 * k, .162 * k},
			{toe + .023, y, lift, .167 * k, .150 * k},
		}, skin, 14)
	} else {
		kkrLoft(m, base, h, size, []kkrSection{
			{-.081, -.058 * side, 1.135, .152 * k, .098 * k},
			{-.079, -.036 * side, 1.07, .255 * k, .174 * k},
			{-.058, -.01 * side, .977, .307 * k, .211 * k},
			{-.043 + .103*dx, 0, .846, .306 * k, .218 * k},
			{.011 + .22*dx, .011 * side, .731 + .2*lift, .267 * k, .200 * k},
			{knee - .041, .009 * side, .619 + .47*lift, .208 * k, .159 * k},
			{knee, 0, .537 + .62*lift, .168 * k, .141 * k},
			{knee - .033, -.009 * side, .449 + .81*lift, .169 * k, .138 * k},
			{knee*.27 + .73*ankle, -.018 * side, .352 + lift, .149 * k, .121 * k},
			{ankle, .65 * y, .257 + lift, .128 * k, .112 * k},
			{ankle + .018, .87 * y, .182 + lift, .133 * k, .116 * k},
			{toe - .013, y, .125 + lift, .161 * k, .139 * k},
			{toe + .016, y, .066 + lift, .204 * k, .163 * k},
			{toe + .019, y, .024 + lift, .212 * k, .171 * k},
			{toe + .021, y, lift, .194 * k, .157 * k},
		}, skin, 14)
	}
	// Rounded keratin tips along the front of the pad. Sauropod forefeet
	// bear weight on a compact arc instead of a row of long toes.
	if long && front {
		return
	}
	tip := .207
	if front {
		tip = .18
	}
	for i := -1; i <= 1; i++ {
		d := float64(i)
		x := toe + .021 + (tip-.03*math.Abs(d))*k*size
		center := base.Add(v3(x, (y+.083*d*k)*size, lift+.042*k*size).Mul(h))
		q := v3(1, .31*d, -.13).Mul(restHeight * k)
		m.Rod(center.Sub(q.Mul(.057)), center.Add(q.Mul(.024)), .043*restHeight*k, .025*restHeight*k, 9, nail.Scale(.72))
	}
}
