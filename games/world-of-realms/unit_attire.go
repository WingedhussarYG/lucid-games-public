package main

import "math"

// A visual vocabulary for the field models. The combinations are art direction,
// not claims about a surviving portrait, uniform or the owner's actual equipment.
// The base Look is copied by unitMesh. None of these choices enter game data.
type roleAttire struct {
	id         int
	leader     string
	step       float64
	anim       int
	mountScale float64
}

func fitRoleAttire(u *UnitData, st *ArtStyle, l *Look, walk float64, anim int) {
	if l.Ship != "" || l.Cart != "" || l.Siege != "" {
		return
	}
	a := roleAttire{id: u.ID, step: walk, anim: anim, mountScale: l.Scale}
	switch {
	case u.ID >= 98000 && u.ID < 98000+len(GD.Civs):
		// Use the commander's country even in a converted army.
		a.leader = GD.Civs[u.ID-98000].Key
		switch a.leader {
		case "gothia":
			l.Helm, l.Shield = HelmSpangen, 6
		case "reich", "castile", "sicily":
			l.Helm = HelmNasal
		case "denmark", "heptarchy", "rusnorse":
			l.Helm, l.Shield = HelmNasal, 1
		case "bohemia":
			l.Helm = HelmKettle
		case "osman", "eranshahr", "maghreb", "bengal", "paurava", "rajput":
			l.Helm = HelmTurban
		case "slavia", "timurid", "kipchaks":
			l.Helm = HelmFur
		case "nihon":
			l.Sashi = false
		}
		switch a.leader {
		case "gothia", "hunnic", "denmark", "heptarchy", "rusnorse", "nusantara", "kipchaks", "rajput":
			l.Barding = false
		}
	case u.ID >= 95100 && u.ID <= 95151:
		// Preserve the original command flag but replace the identical
		// rectangular cloak and plume with each character's own garments.
		l.Cape, l.Plume = false, false
		if u.ID == 95102 {
			l.Helm = HelmTurban
		}
	case u.ID == aClub || u.ID == aAxe:
		switch st.Civ {
		case "shuhan":
			l.Shield = 8
		case "caowei":
			l.Shield = 9
		case "dongwu":
			l.Shield = 1
		default:
			return
		}
	case u.ID == 751 || u.ID == 752 || u.ID == 753:
		if st.Civ != "tawantin" && st.Civ != "zipa" {
			return
		}
		l.Helm = HelmCap
	case u.ID == aPriest:
		switch st.Civ {
		case "goguryeo", "baekje", "silla", "zhongyuan", "gothia", "ulus", "comuni":
		default:
			return
		}
	case u.ID == aBowman:
		switch st.Civ {
		case "zhongyuan", "nihon", "ulus":
		default:
			return
		}
	case u.ID == aHorseArcher || u.ID == 11 || u.ID == 283:
		switch st.Civ {
		case "ulus", "jurchen_jin", "khitan_liao":
		default:
			return
		}
	case u.ID == aHeavyHorseArcher:
		if st.Civ != "achaemenid" && st.Civ != "hatti" {
			return
		}
	case u.ID == aCamel2:
		if st.Civ != "achaemenid" && st.Civ != "palmyra" {
			return
		}
	case u.ID == 9243:
	case u.ID == 6 || u.ID == 546 || u.ID == aCenturion || u.ID == aImpBowman || u.ID == aArmorEle || u.ID == aCataphract:
	case u.ID == aImmortal || u.ID == aImmortalE || u.ID == aEpibatai || u.ID == aEpibataiE || u.ID == aPauravaEle || u.ID == aPauravaEleE:
	case u.ID == 879 || u.ID == 1968 || u.ID == 9247 || u.ID == 9273 || u.ID == 9287 || u.ID == 9291 || u.ID == 9293:
	default:
		return
	}
	l.attire = a
}

var (
	roleGold  = hexc(0xe6ba58)
	roleIvory = hexc(0xf7eacd)
	roleHide  = hexc(0x6e422c)
	roleIron  = hexc(0x35454e)
	roleRed   = hexc(0xb33528)
)

// Body pieces use the hip as origin for both seated and standing poses.
// Hands and elbows are the actual joints from the current walk/attack frame.
// Tack uses the animal's own coordinates, never the rider's scale.
type roleKit struct {
	*Mesh
	roleAttire
	st                     *ArtStyle
	pose                   humanPose
	pc, cloth, metal, trim RGB
	right, left, er, el    V3
	ws                     float64
}

func roleEquipment(m *Mesh, st *ArtStyle, l *Look, pc RGB, pose humanPose, hip V3, s float64, er, hr, el, hl *V3) {
	local := func(p V3) V3 { return p.Sub(hip).Mul(1 / s) }
	world := func(p V3) V3 { return hip.Add(p.Mul(s)) }
	k := roleKit{Mesh: NewMesh(), roleAttire: l.attire, st: st, pose: pose,
		pc: pc, cloth: st.Cloth.Mix(pc, .4), metal: st.Metal, trim: st.Trim.Mix(roleGold, .55),
		right: local(*hr), left: local(*hl), er: local(*er), el: local(*el), ws: ternF(hdModels, 1.12, 1)}
	if k.leader != "" {
		k.commander()
	} else if k.id >= 95100 && k.id <= 95151 {
		k.campaign()
		// Tie the common campaign standard to the upper back or saddle,
		// using the same unscaled flag anchor as campaignHeroDecoration.
		anchor := local(v3(-.12, .12, ternF(l.Mount == MElephant, 1.4, .78)))
		k.SetMat(MatFlat)
		k.Rod(v3(-.042, .059, .205), anchor, .011, .009, 5, roleHide)
		k.Rod(v3(-.052, .046, .058), anchor, .009, .009, 5, roleHide)
	} else {
		k.trooper(l)
	}
	if len(k.Mesh.Parts) > 1 || len(k.Mesh.cur.F) > 0 {
		k.Transform(world)
		m.Append(k.Mesh)
	}
	// Avoid a local/world round trip on unchanged joints.
	for _, j := range []struct {
		out *V3
		pos V3
	}{{er, k.er}, {hr, k.right}, {el, k.el}, {hl, k.left}} {
		if local(*j.out) != j.pos {
			*j.out = world(j.pos)
		}
	}
	if l.Mount == MElephant {
		k.elephant(m)
	}
}

func (k *roleKit) band(z, r, h float64, c RGB) {
	k.SetMat(MatCloth)
	k.Frustum(0, 0, z, h, r, r+.005, 12, c)
}

// A swept, folded feather with a quill. A group can be transverse,
// parted, or trailing. Bending follows the current gait and thrust.
func (k *roleKit) feather(start, tip V3, width float64, c RGB) {
	tip.X -= .025*math.Abs(k.step) + .021*k.pose.attack
	tip.Y += .017 * k.step
	mid := lerp3(start, tip, .55).Add(v3(0, 0, .036))
	ax := tip.Sub(start).Norm()
	w := ax.Cross(v3(0, 1, 0)).Norm().Mul(width)
	if math.Abs(ax.Y) > .65 {
		w = ax.Cross(v3(1, 0, 0)).Norm().Mul(width)
	}
	k.SetMat(MatCloth)
	k.Face(c, start, mid.Add(w), tip, mid)
	k.Face(c.Scale(.72), start, mid, tip, mid.Sub(w))
	k.Rod(start, mid, .009, .007, 4, c)
	k.Rod(mid, tip, .007, .002, 4, c.Scale(1.18))
}
func (k *roleKit) plume(count int, back, span, z float64, c RGB) {
	for j := 0; j < count; j++ {
		t := 0.
		if count > 1 {
			t = 2*float64(j)/float64(count-1) - 1
		}
		k.feather(v3(-.004, .032*t, .415), v3(-back, span*t, z-.024*t*t), .024, c.Mix(k.pc, .12*math.Abs(t)))
	}
}
func (k *roleKit) crown() {
	k.band(.375, .073, .022, roleGold)
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		k.Cone(.075*math.Cos(a), .075*math.Sin(a), .394, .023, .011, 5, roleGold)
	}
}
func (k *roleKit) helmGuard(depth float64, cheek bool) {
	k.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		a, b := v3(.026, d*.063, .37), v3(-.067, d*.049, .37)
		c, e := v3(-.082, d*.107, .36-depth), v3(.017, d*.093, .37-depth)
		k.Face(k.metal.Scale(.77), a, b, c, e)
		k.Face(k.metal.Scale(.66), b, v3(-.068, 0, .37), v3(-.116, 0, .36-depth), c)
		k.Rod(c, e, .008, .007, 4, k.trim)
		if cheek {
			k.Face(k.metal, v3(.003, d*.068, .37), v3(.047, d*.054, .367), v3(.052, d*.048, .299), v3(.022, d*.07, .286))
		}
	}
}
func (k *roleKit) tails(start V3, count int, length, span float64, c RGB) {
	k.SetMat(MatCloth)
	for j := 0; j < count; j++ {
		d := float64(j) - float64(count-1)*.5
		p := start.Add(v3(0, .02*d, 0))
		q := p.Add(v3(-.09-.05*math.Abs(k.step), span*d+.024*k.step, -length))
		e := v3(0, .011, 0)
		k.Face(c, p.Sub(e), p.Add(e), q.Add(e), q.Sub(e))
		k.Rod(q, q.Add(v3(-.02, 0, -.042)), .006, .014, 5, k.trim)
	}
}

// Construct a shoulder wrap out of panels, leaving a real gap at the
// hem of split garments. Single-sided versions use the opposite clasp.
func (k *roleKit) wrap(side, back, width, drop float64, split bool, c RGB) {
	k.SetMat(MatCloth)
	flutter := .045*math.Abs(k.step) + .026*k.pose.attack
	for _, d := range []float64{-1, 1} {
		if side != 0 && d != side {
			continue
		}
		at := func(u, v float64) V3 {
			gap := ternF(split, .046*v*v, 0)
			y := d*(u*(.105+v*(width-.105))+(1-u)*gap) + .02*k.step*v
			fold := math.Sin(3 * math.Pi * u)
			x := -.049 - (back+flutter-.049)*v - .017*fold - .043*math.Sin(v*math.Pi) + .048*u*u*v
			z := .277 - v*drop - .018*u - .046*u*v + .023*fold*v
			return v3(x, y, z)
		}
		for i := 0; i < 4; i++ {
			a, b := float64(i)/4, float64(i+1)/4
			shade := c.Scale(.89 + .11*float64(i%2))
			k.Face(shade, at(a, 0), at(b, 0), at(b, .45), at(a, .45))
			k.Face(shade, at(a, .45), at(b, .45), at(b, .91), at(a, .91))
			k.Face(k.trim, at(a, .91), at(b, .91), at(b, 1), at(a, 1))
		}
		k.Face(c, at(0, 0), at(1, 0), v3(.018, .118*d, .271), v3(.052, .055*d, .25))
		k.Sphere(.051, .055*d, .25, .014, 5, k.trim)
	}
}
func (k *roleKit) shoulders(side float64, rows int, span float64, c RGB) {
	k.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		if side != 0 && d != side {
			continue
		}
		for j := 0; j < rows; j++ {
			t := float64(j)
			top := v3(.006, d*(.09+t*.012), .292-t*.029)
			tip := v3(-.015, d*(span+t*.01), .241-t*.029)
			q := v3(.059, 0, -.009)
			k.Face(c, top.Sub(q), top.Add(q), tip.Add(q), tip.Sub(q))
			k.Face(c.Scale(.76), top.Add(q), tip.Add(q), tip.Add(v3(.029, -d*.024, -.027)))
			k.Rod(tip.Sub(q), tip.Add(q), .007, .007, 4, k.trim)
		}
	}
}
func (k *roleKit) sleeves(wide bool, c RGB) {
	for _, a := range [][2]V3{{k.er, k.right}, {k.el, k.left}} {
		r := .035
		k.SetMat(MatMetal)
		if wide {
			r = .062
			k.SetMat(MatCloth)
		}
		k.Rod(a[0], lerp3(a[0], a[1], .85), .033, r, 8, c)
		k.Rod(lerp3(a[0], a[1], .74), lerp3(a[0], a[1], .86), r, r+.002, 8, k.trim)
	}
}
func (k *roleKit) highGrip() {
	if !k.pose.fight {
		k.er = v3(.012, -.122, .132)
		k.right = v3(.116, -.13, .212)
	}
}

func (k *roleKit) shieldPoint(x, z float64) V3 {
	return k.left.Add(v3(.02, .03, .02)).Add(v3(.97*x+.009, .036-.242*x, z).Mul(k.ws))
}
func (k *roleKit) shieldBand(x1, z1, x2, z2, w float64, c RGB) {
	k.SetMat(MatMetal)
	k.Rod(k.shieldPoint(x1, z1), k.shieldPoint(x2, z2), w, w, 5, c)
}
func (k *roleKit) rim(radius float64, c RGB) {
	for i := 0; i < 14; i++ {
		a, b := math.Pi*float64(i)/7, math.Pi*float64(i+1)/7
		k.shieldBand(radius*math.Cos(a), radius*math.Sin(a), radius*math.Cos(b), radius*math.Sin(b), .007, c)
	}
}
func (k *roleKit) boss(radius float64) {
	p := k.shieldPoint(0, 0)
	k.SetMat(MatMetal)
	k.Ellipsoid(p.Add(v3(0, -.026, 0)), p.Add(v3(.012, .046, 0)), radius, 7, k.trim)
}
func (k *roleKit) sash(side float64, c RGB) {
	k.SetMat(MatCloth)
	k.Face(c, v3(.054, -.089*side, .257), v3(.069, -.047*side, .267), v3(.065, .094*side, .054), v3(.058, .057*side, .036))
	k.tails(v3(.042, .081*side, .053), 2, .168, .05, c)
}
func (k *roleKit) bundle(a, b V3, r float64, c RGB) {
	k.SetMat(MatCloth)
	k.Rod(a, b, r, r, 8, c)
	for _, t := range []float64{.15, .76} {
		k.Rod(lerp3(a, b, t), lerp3(a, b, t+.075), r+.004, r+.004, 8, roleHide)
	}
}
func (k *roleKit) pack(p V3, c RGB) {
	k.SetMat(MatFlat)
	k.Box(p.X-.066, p.Y-.032, p.Z-.06, p.X+.066, p.Y+.032, p.Z+.049, c, c.Scale(1.25))
	k.Box(p.X-.071, p.Y-.035, p.Z+.021, p.X+.071, p.Y+.035, p.Z+.051, c.Scale(.72), c.Scale(1.2))
	k.Box(p.X-.01, p.Y-.037, p.Z-.018, p.X+.01, p.Y+.037, p.Z+.03, k.trim, k.trim)
}
func (k *roleKit) scabbards(n int) {
	k.SetMat(MatFlat)
	for i := 0; i < n; i++ {
		t := float64(i)
		b := v3(.018, -.107-.014*t, .049)
		e := b.Add(v3(-.22+.032*t, -.045, -.04-.067*t))
		k.Rod(b, e, .019, .011, 5, roleHide)
		k.Rod(lerp3(b, e, .9), e, .014, .014, 5, k.trim)
		k.Rod(b, b.Add(b.Sub(e).Norm().Mul(.056)), .009, .009, 5, k.metal)
	}
}
func (k *roleKit) signal(side float64) {
	a, b := v3(-.105, side*.085, -.045), v3(-.36, side*.14, .206)
	k.bundle(a, b, .025, k.pc)
	k.Rod(b, b.Add(v3(-.043, 0, .043)), .009, .002, 4, k.trim)
}
func (k *roleKit) banner(side float64, c RGB) {
	a, b := v3(-.093, side*.057, .032), v3(-.119, side*.075, .584)
	k.SetMat(MatPlank)
	k.Rod(a, b, .009, .007, 5, roleHide)
	k.SetMat(MatCloth)
	at := func(u, v float64) V3 { return b.Add(v3(-.213*u, .032*math.Sin(6*u+k.step), -.025-.18*v-.026*u)) }
	for i := 0; i < 5; i++ {
		u, v := float64(i)/5, float64(i+1)/5
		k.Face(c, at(u, 0), at(v, 0), at(v, .8), at(u, .8))
		k.Face(k.trim, at(u, .8), at(v, .8), at(v, 1), at(u, 1))
	}
}
