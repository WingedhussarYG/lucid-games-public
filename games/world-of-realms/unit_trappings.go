package main

import (
	"math"
	"strings"
)

// Horse tack in local coordinates around the saddle. The animal keeps the
// original gait, leg geometry, withers and seat. Split cloth opens on turns.
func (k *roleKit) barding(panels int, drop float64, pointed bool, c RGB) {
	k.SetMat(MatCloth)
	for _, d := range []float64{-1, 1} {
		for i := 0; i < panels; i++ {
			x := -.309 + .63*float64(i)/float64(panels)
			w := .63 / float64(panels)
			at := func(u, v float64) V3 {
				t := x + w*(u+.08*(1-2*u)*v)
				z := -.044 - drop*v + .017*math.Cos(16*t)
				if pointed {
					z -= .069 * (1 - 2*math.Abs(.5-u)) * v
				}
				return v3(t-.019*v*math.Abs(k.step), d*(.09+.08*math.Sin(1.5*v)+.015*v*d*k.step), z)
			}
			for _, u := range []float64{0, .5} {
				for _, v := range []float64{0, .33, .88} {
					t := ternF(v == 0, .33, ternF(v == .33, .88, 1))
					k.Face(ternRGB(v == .88, k.trim, c.Scale(.9+.18*u)), at(u, v), at(u+.5, v), at(u+.5, t), at(u, t))
				}
			}
		}
	}
}
func (k *roleKit) chestStraps(count int, width float64, c RGB) {
	k.SetMat(MatFlat)
	for _, side := range []float64{-1, 1} {
		for j := 0; j < count; j++ {
			h := .055 * float64(j)
			a, b, p := v3(.12, .137*side, -.058-h), v3(.276, .123*side, -.119-h), v3(.358, 0, -.116-h)
			k.Rod(a, b, width, width, 6, c)
			k.Rod(b, p, width, width, 6, c)
		}
	}
}
func (k *roleKit) breast(depth float64, c RGB) {
	k.chestStraps(1, .017, k.trim)
	k.SetMat(MatCloth)
	for _, side := range []float64{-1, 1} {
		a, b := v3(.373, 0, -.087), v3(.272, side*.14, -.091)
		p, q := v3(.365, 0, -.087-depth), v3(.29, side*.137, -.092-depth*.63)
		k.Face(c, a, b, q, p)
		k.Rod(p, q, .011, .011, 5, k.trim)
	}
}
func (k *roleKit) rosettes(count int, r float64) {
	k.chestStraps(1, .018, roleHide)
	k.SetMat(MatMetal)
	for j := 0; j < count; j++ {
		d := (float64(j) - float64(count-1)*.5) * .047
		p := v3(.38-.62*math.Abs(d), d, -.129)
		k.Rod(p.Sub(v3(.021, 0, 0)), p, r, r, 9, roleGold)
		k.Sphere(p.X+.004, d, p.Z, .48*r, 5, k.cloth)
	}
}
func (k *roleKit) fringes(count int, length float64, c RGB) {
	k.chestStraps(1, .017, roleHide)
	for _, d := range []float64{-1, 1} {
		for j := 0; j < count; j++ {
			t := float64(j) / float64(count)
			a := v3(.28-.124*t, d*.134, -.114+.033*t)
			b := a.Add(v3(-.032*k.step*d-.03, 0, -length*(1-.35*t)))
			k.SetMat(MatCloth)
			k.Rod(a, b, .009, .023, 6, c)
			k.Rod(a, lerp3(a, b, .24), .015, .014, 6, roleGold)
		}
	}
}
func (k *roleKit) horseCrest(count int, span, length float64) {
	for i := 0; i < count; i++ {
		d := 0.
		if count > 1 {
			d = float64(2*i)/float64(count-1) - 1
		}
		k.feather(v3(.431, d*.021, .185), v3(.39, d*span, .18+length-.021*d*d), .022, k.trim)
	}
}
func (k *roleKit) chanfron(c RGB) {
	k.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		k.Face(c, v3(.404, 0, .219), v3(.411, .041*d, .177), v3(.513, .029*d, .093), v3(.526, 0, .127))
	}
	k.Rod(v3(.404, 0, .22), v3(.526, 0, .127), .009, .007, 5, k.trim)
}
func (k *roleKit) crinet(rows int, width float64, c RGB) {
	k.SetMat(MatMetal)
	for j := 0; j < rows; j++ {
		t := float64(j) / float64(rows)
		a := lerp3(v3(.34, 0, .19), v3(.17, 0, .004), t)
		b := a.Add(v3(.097, 0, -.096))
		for _, d := range []float64{-1, 1} {
			w := d * width * (.65 + t*.46)
			p := lerp3(a, b, .54).Add(v3(0, w, 0))
			q := v3(-.194/float64(rows), .005*d, -.223/float64(rows))
			q.Z += .009 * d * k.step * t
			k.Face(c, a, p, p.Add(q), a.Add(q))
			k.Face(c.Scale(.77), p, b, b.Add(q), p.Add(q))
			k.Rod(a, p, .005, .005, 4, k.trim)
			k.Rod(p, b, .005, .005, 4, k.trim)
		}
	}
}
func (k *roleKit) saddleShield(d float64, r float64) {
	k.SetMat(MatPlank)
	a := v3(-.182, d*.166, -.058)
	b := a.Add(v3(0, d*.018, 0))
	k.Rod(a, b, r, r, 12, roleHide)
	k.Rod(b, b.Add(v3(0, d*.006, 0)), r*.87, r*.87, 12, k.pc)
	k.Sphere(b.X, b.Y+d*.008, b.Z, r*.33, 7, k.trim)
}
func (k *roleKit) saddleBags(pairs int) {
	for _, d := range []float64{-1, 1} {
		for i := 0; i < pairs; i++ {
			k.pack(v3(-.14-.144*float64(i), d*.153, -.09), roleHide)
		}
	}
}
func (k *roleKit) elephant(m *Mesh) {
	t := NewMesh()
	s := k.mountScale
	armor := k.id == aArmorEle
	fan := k.id == aPauravaEle || k.id == aPauravaEleE || k.id == 95118
	if armor {
		c := k.metal.Mix(roleHide, .5)
		if k.st.Civ == "babylon" {
			k.trim = hexc(0x3263aa)
		}
		w := .132
		if k.st.Civ == "phoenicia" {
			w = .082
		}
		for _, d := range []float64{-1, 1} {
			t.SetMat(MatMetal)
			a, b, e := v3(.356, 0, .906), v3(.479, 0, .832), v3(.574, 0, .615)
			u, v, q := v3(.343, d*w, .834), v3(.462, d*w, .771), v3(.55, d*w*.64, .59)
			t.Face(c, a, b, v, u)
			t.Face(c, b, e, q, v)
			t.Rod(u, v, .016, .016, 6, k.trim)
			t.Rod(v, q, .016, .013, 6, k.trim)
			// Overlapping side panels and a soft double-layer breast drape.
			for i := 0; i < 4; i++ {
				x := -.257 + .126*float64(i)
				z := .672 + .013*d*k.step*math.Cos(9*x)
				for j := 0; j < 2; j++ {
					y := d * (.277 + .016*float64(j))
					top := z - .145*float64(j)
					t.Face(c, v3(x, y, top), v3(x+.128, y, top), v3(x+.112, y+d*.021, top-.169), v3(x+.009, y+d*.021, top-.169))
					t.Rod(v3(x, y, top), v3(x+.126, y, top), .009, .009, 4, k.trim)
				}
			}
			t.Face(k.cloth, v3(.252, d*.262, .67), v3(.433, d*.144, .605), v3(.398, d*.106, .34), v3(.255, d*.255, .406))
		}
	}
	if fan {
		t.SetMat(MatCloth)
		n := 7
		if k.id == 95118 {
			n = 3
		}
		for i := 0; i < n; i++ {
			u, v := float64(i)*2/float64(n)-1, float64(i+1)*2/float64(n)-1
			at := func(q float64) V3 { return v3(.572-.089*q*q, .171*q, .589+.053*q*q+.015*k.step*q) }
			p := at((u + v) * .5).Add(v3(.012, 0, -.069))
			a, b := v3(.378, .122*u, .892-.055*u*u), v3(.378, .122*v, .892-.055*v*v)
			c, e := v3(.526, .148*u, .792-.056*u*u), v3(.526, .148*v, .792-.056*v*v)
			col := ternRGB(i%2 == 0, k.pc, k.trim)
			t.Face(col, a, b, e, c)
			t.Face(col, c, e, at(v), p, at(u))
			t.Rod(at(u), p, .009, .009, 4, roleGold)
		}
	}
	for _, d := range []float64{-1, 1} {
		if k.id == 95119 {
			t.SetMat(MatPlank)
			t.Rod(v3(-.065, d*.115, .812), v3(-.125, d*.135, 1.024), .022, .018, 7, k.trim)
			t.Face(roleHide, v3(-.065, d*.115, .812), v3(-.125, d*.135, 1.024), v3(-.125, 0, 1.024), v3(-.065, 0, .812))
		}
		if k.id == 95119 || k.id == aPauravaEle || k.id == aPauravaEleE {
			n := ternI(k.id == 95119, 5, 2)
			for i := 0; i < n; i++ {
				a := v3(.31-.064*float64(i), d*.267, .688)
				if k.id == 95119 {
					a = v3(.20-.10*float64(i), d*.29, .616)
				}
				b := a.Add(v3(.05*d*k.step, -.01*d, ternF(k.id == 95119, -.162, -.302)))
				t.SetMat(MatCloth)
				t.Rod(a, b, .008, .014, 5, roleGold)
				t.Rod(lerp3(a, b, .68), b, .02, .033, 6, k.cloth)
			}
		}
	}
	if k.id == 95118 {
		t.Flag(-.193, -.115, .81, .715, k.pc)
	}
	t.Transform(func(p V3) V3 { return p.Mul(s) })
	m.Append(t)
}

// A trading cart retains its chassis, animal and wheel spacing. Cargo
// types and lashings are independent of faction colours and player ID.
type roleFreight struct{ roof, load, tie int }

// roof: rolled cloth, peaked, shallow bow, flat, stepped, open pitched
// load: jar, bales, long rolls, coffer, grain, timber, basket, cloth bolts
// tie: crossed cords, wide straps, paired ropes, net, upright stakes
var roleRoutes = map[string]roleFreight{
	"england": {1, 4, 0}, "eastrome": {2, 0, 0}, "gaels": {0, 1, 1}, "zhongyuan": {4, 7, 2},
	"francia": {2, 3, 1}, "gothia": {0, 5, 2}, "nihon": {5, 2, 4}, "ulus": {2, 1, 2},
	"eranshahr": {4, 0, 3}, "caliphate": {3, 2, 0}, "reich": {1, 3, 4}, "osman": {4, 2, 2},
	"norse": {0, 5, 0}, "mexica": {5, 6, 2}, "hunnic": {0, 1, 2}, "haedong": {1, 0, 3},
	"maya_cities": {0, 6, 1}, "castile": {2, 4, 1}, "tawantin": {0, 7, 0}, "hindsultan": {4, 1, 3},
	"comuni": {1, 7, 4}, "hungary": {2, 4, 4}, "slavia": {1, 1, 2}, "maghreb": {3, 0, 0},
	"abyssinia": {3, 4, 1}, "manden": {0, 6, 0}, "portugal": {2, 0, 3}, "irrawaddy": {5, 4, 2},
	"angkor_realm": {3, 6, 4}, "nusantara": {0, 6, 3}, "daiviet": {5, 0, 2}, "bulgaria": {0, 2, 0},
	"kipchaks": {2, 5, 2}, "lithuania": {1, 5, 4}, "timurid": {4, 7, 1}, "burgundy": {1, 2, 3},
	"sicily": {3, 3, 2}, "bohemia": {1, 3, 0}, "poland": {2, 2, 4}, "bengal": {4, 6, 2},
	"tamil": {5, 7, 4}, "rajput": {3, 1, 1}, "roma": {3, 0, 2}, "armenia": {1, 0, 4},
	"georgia": {1, 5, 3}, "jurchen_jin": {2, 5, 0}, "khitan_liao": {2, 1, 3}, "shuhan": {1, 4, 4},
	"caowei": {4, 5, 2}, "dongwu": {5, 0, 3}, "arauco": {0, 5, 1}, "zipa": {3, 6, 0},
	"tupinamba": {0, 2, 3}, "denmark": {2, 1, 4}, "heptarchy": {1, 4, 2}, "rusnorse": {0, 3, 0},
	"achaemenid": {3, 2, 3}, "athens": {5, 0, 0}, "lakedaimon": {0, 0, 2}, "makedon": {3, 1, 4},
	"thracia": {0, 4, 1}, "paurava": {3, 7, 1}, "ashur": {5, 2, 0}, "babylon": {3, 0, 4},
	"carthage": {2, 0, 1}, "gojoseon": {0, 4, 4}, "kemet": {3, 6, 3}, "hellas": {0, 0, 3},
	"hatti": {1, 5, 0}, "aulac": {5, 6, 3}, "knossos": {0, 0, 0}, "palmyra": {3, 7, 2},
	"phoenicia": {3, 5, 2}, "yinshang": {4, 3, 2}, "sumer": {0, 6, 4}, "yamato_court": {5, 5, 4},
	"siam_realm": {4, 6, 3}, "goguryeo": {1, 2, 4}, "baekje": {5, 7, 2}, "silla": {4, 3, 4},
}

func roleCartCargo(m *Mesh, st *ArtStyle, pc RGB, u *UnitData, l Look, variant fieldVariant) {
	if l.Cart == "chariot" && u.ID == 9279 {
		cs := chariotStyleOf(st.Civ)
		w, z := cs.carW*.5, cs.wheelR+.015+cs.frontH
		m.Begin(2)
		m.SetMat(MatPlank)
		m.Box(.004, -w, z-.013, .032, w, z+.054, cs.siding, cs.trim)
		for _, d := range []float64{-1, 1} {
			a, b := v3(-.047, d*w, z-.164), v3(-.089, d*(w+.054), z+.019)
			m.Rod(a, b, .022, .037, 6, roleHide)
			for j := -1; j <= 1; j++ {
				p := b.Add(v3(.013*float64(j), 0, 0))
				t := p.Add(v3(-.031+.031*float64(j), d*.039, .164-.018*math.Abs(float64(j))))
				m.Rod(p, t, .006, .005, 4, st.Wood)
				m.Rod(t, t.Add(v3(0, 0, .037)), .013, .001, 5, st.Metal)
			}
		}
		return
	}
	if l.Cart != "trade" {
		return
	}
	f := roleRoutes[st.Civ]
	m.Begin(2)
	wood := st.Wood.Mix(roleHide, .5)
	rope := hexc(0xe0c697)
	c := pc.Mix(st.Cloth, .58)
	m.SetMat(MatFlat)
	for _, d := range []float64{-1, 1} {
		m.Rod(v3(-.36, d*.14, .208), v3(.234, d*.104, .376), .012, .01, 5, wood)
		m.Rod(v3(.234, d*.104, .376), v3(.39, d*.073, .411), .01, .009, 5, roleHide)
	}
	if variant >= roleDispatch && variant <= roleIronLoad {
		missionFreight(m, variant, pc, wood)
		return
	}
	// Loads sit on the existing crate. A half hood leaves cargo visible.
	switch f.load {
	case 0, 6:
		m.SetMat(MatMud)
		for _, y := range []float64{-.061, .061} {
			if f.load == 0 {
				m.Lathe(-.108, y, .38, .135, [][2]float64{{0, .025}, {.58, .051}, {.79, .04}, {.92, .017}, {1, .023}}, 7, hexc(0xbb6642), true)
			} else {
				m.Frustum(-.111, y, .38, .094, .045, .057, 8, wood)
				m.Cylinder(-.111, y, .469, .013, .06, 8, rope)
			}
		}
	case 1, 4:
		m.SetMat(MatCloth)
		for i := 0; i < 3; i++ {
			y := .074 * float64(i-1)
			if f.load == 1 {
				m.Box(-.165, y-.033, .379, -.034, y+.033, .465, c, rope)
			} else {
				m.Ellipsoid(v3(-.108, y, .371), v3(-.092, y, .501), .047, 7, rope)
			}
		}
	case 2, 5, 7:
		m.SetMat(MatPlank)
		for j := -1; j <= 1; j++ {
			y := .073 * float64(j)
			p, q := v3(-.363, y, .412), v3(-.013, y, .412)
			if f.load == 7 {
				p, q = v3(-.096+.046*float64(j), -.117, .409), v3(-.096+.046*float64(j), .117, .409)
			}
			if f.load == 2 {
				p.Z += .03
				q.Z += .03
			}
			m.Rod(p, q, .03, .03, 7, ternRGB(f.load == 5, wood, c.Mix(rope, .27*float64(j+1))))
		}
	default:
		m.Box(-.158, -.108, .378, -.038, .108, .482, roleHide, wood)
		m.Box(-.164, -.111, .459, -.034, .111, .478, st.Trim, rope)
	}
	m.SetMat(MatCloth)
	h := .49
	if f.roof == 0 {
		m.Rod(v3(-.302, -.132, .443), v3(-.302, .132, .443), .059, .059, 9, c)
		h = .41
	} else {
		for _, d := range []float64{-1, 1} {
			for _, x := range []float64{-.352, -.194} {
				m.Rod(v3(x, d*.125, .237), v3(x, d*.125, h), .01, .009, 4, wood)
			}
			at := func(x, t float64) V3 {
				z := h
				switch f.roof {
				case 1:
					z += .107 * (1 - t)
				case 2:
					z += .094 * math.Sqrt(1-t*t)
				case 4:
					z += .082*math.Min(1, 2*(1-t)) + .017*t*t
				case 5:
					z += .112*(1-t) + .054*(x+.371)/.207
				}
				return v3(x, d*.157*t, z)
			}
			for i := 0; i < 4; i++ {
				u, v := float64(i)/4, float64(i+1)/4
				m.Face(ternRGB(i == 3, pc, c), at(-.371, u), at(-.164, u), at(-.164, v), at(-.371, v))
			}
		}
	}
	for _, d := range []float64{-1, 1} {
		for _, x := range []float64{-.348, -.193} {
			a, b := v3(x, d*.143, .213), v3(x, d*.133, h)
			switch f.tie {
			case 0:
				b.X = -.541 - x
			case 1:
				m.Rod(a, b, .018, .018, 5, roleHide)
			case 2:
				m.Rod(a.Add(v3(.022, 0, 0)), b.Add(v3(.022, 0, 0)), .006, .006, 4, rope)
			case 3:
				for t := 1; t <= 3; t++ {
					z := .216 + (h-.216)*float64(t)/4
					m.Rod(v3(x, d*.146, z), v3(-.271, d*.149, z+.021), .006, .006, 4, rope)
				}
			case 4:
				b.Z += .052
				m.Rod(a, b, .014, .014, 4, wood)
				continue
			}
			m.Rod(a, b, .007, .007, 4, rope)
		}
	}
}

// Named carts are mobile scenario tokens. The internal label survives
// localisation and save/load. Unnamed carts keep the regional trade load.
const (
	roleDispatch fieldVariant = 32 + iota
	roleProvisions
	roleRefugees
	roleLitter
	roleStone
	roleIronLoad
)

func missionFreightVariant(g *Game, e *Ent, base fieldVariant) fieldVariant {
	if e.U == nil || e.U.ID != 128 || e.Label == "" || g.Script == nil {
		return base
	}
	has := func(key string) bool { return strings.Contains(e.Label, key) }
	switch {
	case has("대관석"):
		return roleStone
	case has("철 소재"):
		return roleIronLoad
	case has("피란") || has("백성"):
		return roleRefugees
	case has("부상자") || has("운구"):
		return roleLitter
	case has("군량") || has("보급") || has("밀가루") || has("군수"):
		return roleProvisions
	default:
		return roleDispatch
	}
}
func missionFreight(m *Mesh, v fieldVariant, pc, wood RGB) {
	m.Begin(2)
	switch v {
	case roleProvisions:
		m.SetMat(MatCloth)
		for _, x := range []float64{-.29, -.145} {
			for _, y := range []float64{-.066, .066} {
				m.Ellipsoid(v3(x, y, .365), v3(x, y, .546), .07, 8, roleIvory)
				m.Frustum(x, y, .529, .036, .014, .036, 6, roleIvory)
				m.Cylinder(x, y, .525, .016, .024, 6, pc)
			}
		}
	case roleRefugees:
		m.SetMat(MatCloth)
		for i := -5; i < 5; i++ {
			at := func(x float64, j int) V3 {
				a := float64(j) * math.Pi / 10
				return v3(x, .154*math.Sin(a), .379+.214*math.Cos(a))
			}
			m.Face(ternRGB(i%3 == 0, pc, roleIvory), at(-.394, i), at(-.031, i), at(-.031, i+1), at(-.394, i+1))
			for _, x := range []float64{-.394, -.031} {
				m.Rod(at(x, i), at(x, i+1), .009, .009, 5, wood)
			}
		}
	case roleLitter:
		m.SetMat(MatCloth)
		m.Box(-.387, -.123, .371, -.033, .123, .456, pc, roleIvory)
		m.Rod(v3(-.29, -.101, .474), v3(-.29, .101, .474), .047, .047, 8, roleIvory)
		for _, d := range []float64{-1, 1} {
			m.Rod(v3(-.417, .127*d, .423), v3(.006, .127*d, .423), .015, .015, 6, wood)
		}
	case roleStone:
		m.SetMat(MatStone)
		m.Box(-.352, -.117, .369, -.048, .117, .516, hexc(0x997254), hexc(0xba9276))
		for _, x := range []float64{-.305, -.095} {
			m.Rod(v3(x, -.125, .519), v3(x, .125, .519), .014, .014, 5, roleHide)
		}
	case roleIronLoad:
		m.SetMat(MatMetal)
		for i := 0; i < 3; i++ {
			y := -.117 + .08*float64(i)
			m.Box(-.338, y, .379, -.051, y+.066, .432, roleIron, hexc(0x81898b))
			if i < 2 {
				m.Box(-.338, y+.04, .432, -.051, y+.106, .484, roleIron, hexc(0x81898b))
			}
		}
	case roleDispatch:
		m.SetMat(MatPlank)
		m.Box(-.324, -.116, .374, -.064, .116, .53, wood, roleHide)
		m.Box(-.336, -.124, .489, -.052, .124, .531, pc, wood)
		for _, x := range []float64{-.29, -.098} {
			m.Rod(v3(x, -.124, .542), v3(x, .124, .542), .011, .011, 5, roleGold)
		}
	}
	// Knotted cords and a round seal on both visible long faces.
	for _, d := range []float64{-1, 1} {
		p := v3(-.204, d*.153, .334)
		m.SetMat(MatCloth)
		m.Rod(v3(-.355, d*.133, .385), p, .009, .009, 5, roleIvory)
		m.Rod(v3(-.053, d*.133, .385), p, .009, .009, 5, roleIvory)
		m.Face(pc, p.Add(v3(-.021, 0, 0)), p.Add(v3(.021, 0, 0)), p.Add(v3(.015, 0, -.101)), p.Add(v3(-.017, 0, -.08)))
		m.Rod(p, p.Add(v3(0, d*.016, 0)), .036, .036, 8, roleRed)
	}
}
