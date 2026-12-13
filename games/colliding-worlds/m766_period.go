package main

import (
	"math"
	"strings"
	"sync"
)

// Fit to the neutral pose once, so the volume doesn't pulse as legs and rotors move.
var periodSpans sync.Map

func periodUnit41(u *UnitData, civ *CivData, pc RGB, dir float64, anim, frame int) *Mesh {
	s := sfUnitByID[u.ID]
	if s == nil || s.f == nil || (s.f.Key != "cw_allies" && s.f.Key != "cw_soviets") {
		return nil
	}
	m := NewMesh()
	m.Unit = true
	m.ZBuf = true
	m.SetMat(MatMetal)
	eastern := s.f.Key == "cw_soviets"
	coat, trim, accent := hexc(0xb3a47e), hexc(0x706c56), hexc(0x37567d)
	if eastern {
		coat, trim, accent = hexc(0x707b4c), hexc(0x414934), hexc(0xa33826)
	}
	steel, ink, glass, white := hexc(0x66777f), hexc(0x24292b), hexc(0x28495a), hexc(0xe0ddcb)
	mark := pc.Mix(accent, .32)
	box := func(x, y, z, w, d, h float64, c RGB) { m.Box(x-w/2, y-d/2, z, x+w/2, y+d/2, z+h, c, c.Scale(1.12)) }
	bar := func(a, b V3, r float64, c RGB) { m.Rod(a, b, r, r, 7, c) }
	sides := []float64{-1, 1}
	v := 0
	for _, r := range s.Key {
		v = (v*31 + int(r)) % 997
	}
	j := float64(v) / 996
	coat = coat.Mix(trim, j*.35)
	if s.Age == 3 {
		coat = coat.Mix(steel, .25)
	}
	role := s.Role
	walk := 0.
	if anim == 1 {
		walk = math.Sin(float64(frame) * 2 * math.Pi / float64(walkFrames))
	}
	lean := 0.
	if anim == 2 {
		lean = .06 * math.Sin(float64(frame%4)*math.Pi/4)
	}
	foot := false
	switch {
	case role == RHerd || strings.HasSuffix(s.Key, "_dog") || s.Key == "poza_ginoze":
		if role == RHerd {
			for _, y := range sides {
				bar(v3(.34, y*.086, .54), v3(.34, y*.247, .667), .029, white)
			}
			coat = white
		}
		m.Ellipsoid(v3(-.38, 0, .36), v3(.28, 0, .36), .17, 8, trim)
		m.Dome(.33, 0, .43, .15, .19, 8, coat)
		box(.45, 0, .39, .24, .18, .12, coat)
		for _, y := range sides {
			for _, x := range sides {
				bar(v3(.28*x, .09*y, .34), v3(.28*x+.11*x*y*walk, .09*y, .034), .046, coat)
			}
			m.Frustum(.3, .08*y, .52, .18, .065, .006, 5, trim)
		}
		bar(v3(-.35, 0, .36), v3(-.58, 0, .55+.09*walk), .03, trim)
		box(.16, 0, .26, .085, .36, .22, mark)
	case s.Key == "sofi_dolphin":
		m.Ellipsoid(v3(-.46, 0, .06), v3(.49, 0, .08), .14, 10, steel)
		bar(v3(-.12, 0, .09), v3(-.24, 0, .31), .045, steel)
		for _, y := range sides {
			bar(v3(-.4, 0, .06), v3(-.5, .17*y, .08), .045, steel)
		}
	case u.Fly:
		hull := steel.Mix(white, .36)
		if eastern {
			hull = coat.Mix(steel, .45)
		}
		rotor := role == RGunship
		radius := .068 + j*.021
		if role == RAirTrans || role == RCapital || rotor {
			radius = .13
		}
		m.Rod(v3(-.5, 0, .14), v3(-.12, 0, .14), .035, radius, 10, hull)
		m.Rod(v3(-.12, 0, .14), v3(.32, 0, .14), radius, radius*.84, 10, hull)
		m.Rod(v3(.32, 0, .14), v3(.53, 0, .14), radius*.84, .012, 10, hull)
		m.Ellipsoid(v3(.18, 0, .14+radius*.77), v3(.38, 0, .14+radius*.5), radius*.57, 8, glass)
		for _, y := range sides {
			tip := .39 + j*.11
			sweep := .18 + j*.12
			if role == RFighter {
				sweep = .37
			}
			if rotor {
				tip = .215
				sweep = .09
			}
			if role == RCapital || role == RAirTrans {
				tip = .52
				sweep = .09
			}
			a, b, c, d := v3(.22, 0, .14), v3(.18-sweep, y*tip, .15), v3(-.01-sweep, y*tip, .15), v3(-.23, 0, .14)
			if y < 0 {
				a, d = d, a
				b, c = c, b
			}
			m.Face(hull, a, b, c, d)
			bar(b, c, .014, mark)
			box(-.39, y*.105, .14, .145, .21, .024, hull)
			if !rotor && (eastern || role == RFighter || y > 0) {
				off := y * .075
				if !eastern && role != RFighter {
					off = 0
				}
				bar(v3(-.35, off, .14), v3(-.45, off, .295), .036, hull)
				box(-.445, off, .275, .068, .026, .041, accent)
			}
			if !rotor {
				n := 1
				if role == RBomber || role == RCapital {
					n = 2
				}
				for i := 0; i < n; i++ {
					dy := y * (.156 + .137*float64(i))
					bar(v3(-.21, dy, .102), v3(.048, dy, .102), .043, trim)
					bar(v3(.046, dy, .102), v3(.06, dy, .102), .036, ink)
				}
			}
			if rotor {
				bar(v3(-.12, y*.105, .018), v3(.3, y*.105, .018), .019, ink)
				bar(v3(.06, 0, .14), v3(.06, y*.105, .018), .021, ink)
			}
		}
		if rotor {
			bar(v3(.04, 0, .21), v3(.04, 0, .36), .019, steel)
			for i := 0; i < 4; i++ {
				p := rotZ(v3(.44, 0, 0), float64(i)*math.Pi/2+.45*float64(frame))
				bar(v3(.04, 0, .36), v3(.04, 0, .36).Add(p), .016, ink)
			}
			bar(v3(-.46, 0, .04), v3(-.46, 0, .29), .018, mark)
		}
		if role == RAirTrans {
			for i := 0; i < 6; i++ {
				box(-.18+float64(i)*.065, 0, .156, .031, .265, .036, glass)
			}
			box(-.38, 0, .205, .093, .033, .149, mark)
		}
		if role == RBomber && s.Age >= 3 {
			for _, y := range sides {
				box(-.195, y*.258, .18, .198, .065, .041, mark)
			}
			m.Dome(.036, 0, .247, .095, .041, 10, hull)
		}
		if role == RCapital {
			for _, y := range sides {
				box(-.07, y*.29, .145, .57, .114, .09, hull)
				box(-.19, y*.29, .235, .09, .114, .01, mark)
			}
		}
	case u.Cat == "ship" || s.Bld == BDock:
		deck := steel.Mix(white, .32)
		if eastern {
			deck = steel.Mix(trim, .45)
		}
		width := .13 + j*.035
		box(-.085, 0, .02, .8, width*2, .145, steel)
		for _, y := range sides {
			bar(v3(.30, width*y, .13), v3(.54, 0, .13), .035, steel)
		}
		m.Face(deck, v3(.29, -width, .165), v3(.54, 0, .165), v3(.29, width, .165))
		if strings.Contains(s.Key, "carrier") {
			box(0, 0, .165, 1, .39, .04, ink)
			box(0, -.052, .206, .91, .01, .006, white)
			box(-.1, .12, .205, .23, .105, .12, deck)
			box(-.1, .12, .31, .235, .11, .04, glass)
		} else {
			h := .07 + j*.09
			box(-.12, 0, .165, .33, width*1.46, h, deck)
			box(-.085, 0, .165+h, .21, width*1.3, .047, glass)
			box(-.085, 0, .212+h, .22, width*1.4, .02, mark)
			bar(v3(-.12, 0, .215+h), v3(-.12, 0, .365+h), .012, ink)
			if role == RFisher || role == RTransport {
				for i := 0; i < 3; i++ {
					box(.085+.09*float64(i), 0, .164, .08, .19, .08, coat)
				}
			} else {
				m.Cylinder(.20, 0, .165, .06, .074, 8, deck)
				bar(v3(.21, 0, .21), v3(.398, 0, .24), .018, ink)
			}
			switch role {
			case RNavalHeavy:
				box(-.15, 0, .194, .268, .255, .227, deck)
				box(-.163, 0, .42, .266, .254, .047, glass)
				for _, y := range sides {
					box(.127, y*.116, .183, .173, .071, .09, mark)
					box(-.245, y*.165, .162, .303, .111, .102, steel)
				}
			case RNavalAA:
				m.Dome(.176, 0, .215, .094, .111, 10, white)
				box(-.12, 0, .359+h, .037, .229, .057, mark)
			case RNavalLight:
				for _, y := range sides {
					bar(v3(-.38, y*.172, .059), v3(.32, y*.172, .059), .052, accent)
				}
			case RFisher:
				bar(v3(.22, 0, .19), v3(.28, 0, .518), .021, coat)
				bar(v3(.28, 0, .518), v3(-.08, 0, .375), .014, ink)
			case RTransport:
				for _, y := range sides {
					box(.111, y*.121, .178, .48, .044, .111, trim)
				}
				box(.352, 0, .181, .06, .231, .146, mark)
			case RNaval:
				if j < .52 {
					box(-.081, 0, .18, .42, .179, .137, steel)
					m.Cylinder(-.264, 0, .30, .182, .051, 9, mark)
				} else {
					m.Dome(-.125, 0, .323, .102, .104, 10, steel)
				}
			}
			if eastern {
				m.Cylinder(-.32, 0, .165, .15, .043, 8, ink)
			}
		}
	case s.Bld != BStable && s.Bld != BSiege && s.H < 1.55 && role != RTrader:
		foot = true
		if role == RMedic {
			coat = white
		}
		if role == RElite || role == RScout {
			coat = hexc(0x49525b)
		}
		if role == RLeader || role == RHero {
			coat = accent
		}
		for _, y := range sides {
			step := .129 * walk * y
			bar(v3(0, .081*y, .455), v3(step, .094*y, .085), .072, trim)
			box(step+.028, .094*y, .008, .2, .127, .111, ink)
			bar(v3(.015, .151*y, .71), v3(.16-step*.48, .135*y, .54+lean), .064, coat)
			box(.01, .165*y, .645, .148, .095, .069, mark)
		}
		box(0, 0, .405, .225, .29, .34, coat)
		box(.02, 0, .495, .247, .304, .205, trim)
		box(-.151, 0, .466, .115, .244, .232+j*.08, coat)
		m.Cylinder(.029, 0, .738, .167, .105, 8, hexc(0xb78967))
		m.Dome(.015, 0, .852, .144, .118, 9, coat)
		if eastern {
			m.Cylinder(0, 0, .845, .047, .157, 10, trim)
		} else {
			box(.135, 0, .83, .059, .177, .059, glass)
		}
		switch role {
		case RSniper:
			m.Frustum(-.04, 0, .46, .337, .25, .147, 10, trim)
			m.Dome(0, 0, .853, .168, .139, 10, trim)
		case RElite, RHero, RLeader:
			m.Cylinder(.046, 0, .901, .083, .149, 9, accent)
			box(.13, 0, .83, .168, .237, .023, ink)
		case RScout:
			box(0, 0, .178, .253, .341, .413, steel)
		case RWorker:
			if s.Bld == BBarracks {
				m.Dome(0, 0, .864, .157, .132, 10, hexc(0xd6a947))
			}
		case RHeavyInf:
			for _, y := range sides {
				box(.023, y*.183, .624, .22, .126, .156, trim)
			}
		}
		if role == RWorker || role == RMedic {
			box(.19, -.147, .31, .193, .131, .158, mark)
			if role == RMedic {
				box(.29, -.147, .373, .01, .11, .031, white)
				box(.29, -.147, .335, .01, .032, .11, white)
			}
		} else {
			size := .346 + j*.09
			if role == RSniper {
				size = .59
			}
			bar(v3(.018, -.125, .585+lean), v3(size, -.086, .586+lean), .034, ink)
			if role == RAntiAir || role == RAntiArmor || role == RHeavyInf {
				bar(v3(-.25, -.185, .775), v3(.42, -.185, .775+lean), .071, trim)
			}
		}
	default:
		truck := role == RTrader || role == RHarvester || role == RWorker || role == RLightVeh
		body := .71 + j*.094
		for _, y := range sides {
			if !truck {
				box(-.046, y*.215, .024, body+.035, .119, .154, ink)
			}
			count := 5 + v%3
			if truck {
				count = 3
			}
			for i := 0; i < count; i++ {
				x := -.054 + body*(float64(i)/float64(count-1)-.5)*.81
				bar(v3(x, y*.17, .099), v3(x, y*.281, .099), .091, ink)
				bar(v3(x, y*.281, .099), v3(x, y*.294, .099), .057, trim)
			}
			box(-.045, y*.222, .185, body, .112, .046, trim)
			box(-.19, y*.28, .189, .105, .012, .042, mark)
		}
		box(-.05, 0, .13, body, .398, .143, coat)
		if truck {
			box(.175, 0, .232, .244, .36, .186, coat)
			box(.203, 0, .338, .215, .369, .064, glass)
			box(.169, 0, .414, .245, .39, .025, mark)
			box(-.219, 0, .26, .434, .363, .132, trim)
			if role == RTrader {
				m.Rod(v3(-.424, 0, .371), v3(.003, 0, .371), .177, .177, 10, steel)
				box(-.222, 0, .547, .155, .167, .021, mark)
			} else if role == RLightVeh {
				box(-.202, 0, .388, .186, .207, .103, coat)
				m.Dome(-.199, 0, .481, .092, .079, 9, glass)
			} else if role == RHarvester {
				for _, y := range sides {
					box(-.213, y*.159, .39, .46, .05, .114, coat)
				}
			} else {
				box(-.214, 0, .39, .431, .36, .104, coat)
			}
		} else {
			if eastern {
				m.Dome(-.044, 0, .266, .194, .157, 12, trim)
			} else {
				box(-.052, 0, .27, .39, .334, .122, coat)
				box(-.116, 0, .38, .242, .267, .038, trim)
			}
			m.Cylinder(-.121, .052, .411, .035, .073, 9, mark)
			if role == RWalker || role == RBeast {
				box(-.049, 0, .304, .389, .304, .17, steel)
				box(.089, 0, .423, .129, .316, .042, glass)
			} else if role == RMobileAA {
				m.Dome(-.061, 0, .426, .106, .139, 9, steel)
			} else {
				if role == RTank {
					switch v % 4 {
					case 0:
						for _, y := range sides {
							box(-.104, y*.192, .278, .38, .078, .084, trim)
						}
					case 1:
						box(-.238, 0, .296, .162, .25, .15, coat)
						m.Dome(-.14, 0, .425, .094, .093, 10, steel)
					case 2:
						box(-.165, 0, .366, .207, .254, .162, trim)
						box(-.162, 0, .515, .17, .179, .028, mark)
					case 3:
						for _, y := range sides {
							bar(v3(-.31, y*.146, .306), v3(.01, y*.146, .371), .055, steel)
						}
					}
				}
				dz := .026
				if role == RArtillery {
					dz = .195 + j*.181
					box(-.201, 0, .251, .278, .351, .209, trim)
				}
				bar(v3(.024, 0, .335), v3(.527+j*.09-lean, 0, .335+dz), .031+j*.008, ink)
				if role == RAssault || role == RSuper {
					box(-.018, 0, .28, .39, .44, .11, trim)
					box(-.19, 0, .39, .12, .34, .036, mark)
					for _, y := range sides {
						box(-.038, y*.214, .236, .626, .12, .096, coat)
					}
					if role == RSuper {
						box(-.063, 0, .405, .28, .264, .115, coat)
						box(-.073, 0, .51, .239, .183, .052, glass)
					}
				}
			}
			bar(v3(-.2, -.106, .342), v3(-.25, -.106, .595), .009, ink)
		}
	}
	// Moving poses never define the neutral dimensions.
	if _, ok := periodSpans.Load(s.ID); !ok && (anim != 0 || frame != 0) {
		periodUnit41(u, civ, pc, 0, 0, 0)
	}
	span, ok := periodSpans.Load(s.ID)
	if !ok {
		a, b := meshBounds(sfUnitMesh(u, civ, pc, 0, 0, 0))
		length := math.Max(b.X-a.X, b.Y-a.Y)
		if !foot {
			lo, hi := meshBounds(m)
			length /= math.Max(.01, math.Max(hi.X-lo.X, hi.Y-lo.Y))
		}
		if foot {
			length = b.Z - a.Z
		}
		span, _ = periodSpans.LoadOrStore(s.ID, length)
	}
	k := span.(float64)

	m.Transform(func(p V3) V3 { return rotZ(p.Mul(k), dir) })
	return m
}
