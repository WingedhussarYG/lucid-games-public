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
	paint := fieldPainter{m, eastern, coat, trim, mark, steel, ink, glass, white, float64(frame) * .72, lean}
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
	case u.Fly || s.Key == "poza_siege_d":
		paint.aircraft(s)
	case u.Cat == "ship" || s.Bld == BDock:
		deck := steel.Mix(white, .32)
		if eastern {
			deck = steel.Mix(trim, .45)
		}
		width := .13 + j*.035
		paint.ships42(s, width)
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

		// Deck fittings and port/starboard lights are also present on support ships.
		for _, side := range sides {
			for i := 0; i < 8; i++ {
				x := -.425 + .092*float64(i)
				box(x, side*width, .089, .051, .011, .021, glass)
				bar(v3(x, side*width, .16), v3(x, side*width, .205), .005, steel)
			}
			bar(v3(-.425, side*width, .205), v3(.24, side*width, .205), .005, white)
			paint.light(.274, side*width, .182, .014, mark)
		}
		if role != RFisher && role != RTransport {
			box(-.152, 0, .384, .055, .105, .091, trim)
			bar(v3(-.152, 0, .433), v3(-.152, 0, .579), .011, steel)
			d := rotZ(v3(.014, .121, 0), paint.phase)
			bar(v3(-.152, 0, .538).Sub(d), v3(-.152, 0, .538).Add(d), .014, mark)
			paint.light(-.152, 0, .584, .013, hexc(0xffc27c))
		}
	case s.Bld != BStable && s.Bld != BSiege && s.H < 1.55 && role != RTrader && s.Key != "poza_mortar":
		foot = true
		paint.infantry(s, walk)
	default:
		paint.ground(s, j)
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
			lo, hi := meshBounds(m)
			length = (b.Z - a.Z) / math.Max(.01, hi.Z-lo.Z)
		}
		span, _ = periodSpans.LoadOrStore(s.ID, length)
	}
	k := span.(float64)

	m.Transform(func(p V3) V3 { return rotZ(p.Mul(k), dir) })
	return m
}

func (p fieldPainter) ships42(s *SFUnit, w float64) {
	m := p.m
	for _, k := range flank42 {
		p.plate(p.shade, .068, v3(.307, k*w, .158), v3(.535, 0, .158), v3(.282, k*w*.34, .158))
		p.rod(v3(.283, k*w, .198), v3(.52, 0, .198), .005, p.ivory)
		for j := 0; j < 4; j++ {
			x := -.314 + .132*float64(j)
			p.rod(v3(x, k*w, .047), v3(x+.044, k*w, .047), .011, p.band)
		}
		p.bevel(-.376, k*w*.765, .165, .155, .059, .052, .018, p.shade)
	}
	switch s.Key {
	case "sofi_carrier":
		p.rod(v3(-.152, 0, .205), v3(-.152, 0, .424), .026, p.metal)
		p.panel(-.145, .118, .351, .254, .122, .026, p.band)
		p.panel(0, -.156, .207, .974, .01, .006, p.ivory)
		for j := 0; j < 9; j++ {
			p.panel(-.408+.104*float64(j), -.101, .21, .058, .008, .007, hexc(0xf6be58))
		}
		for j := 0; j < 3; j++ {
			x := .092 + .137*float64(j)
			p.plate(p.ivory, .014, v3(x+.051, .075, .241), v3(x-.041, .02, .241), v3(x-.04, .137, .241))
			p.panel(x, .075, .234, .119, .016, .015, p.metal)
		}
	case "sofi_hydrofoil", "poza_stingray":
		for _, k := range flank42 {
			for _, x := range flank42 {
				p.rod(v3(x*.223, .103*k, .081), v3(x*.223, .222*k, .022), .021, p.metal)
			}
			p.bevel(.011, k*.223, .012, .738, .077, .052, .034, p.shade)
		}
	case "poza_rulisi", "sofi_sisugos":
		for _, k := range flank42 {
			for j := 0; j < 3; j++ {
				x := -.039 + .087*float64(j)
				m.Rod(v3(x, .113*k, .163), v3(x+.083, .123*k, .306), .041, .041, 8, p.shade)
			}
		}
	case "poza_zodatu", "sofi_destroyer":
		for _, x := range []float64{-.33, -.25} {
			m.Frustum(x, 0, .164, .207, .065, .048, 9, p.metal)
			m.Cylinder(x, 0, .362, .021, .049, 9, p.dark)
		}
		m.Torus(v3(.193, 0, .217), v3(0, 0, 1), .081, .008, 10, 4, p.shade)
	case "poza_dozusa":
		m.Dome(-.12, 0, .412, .084, .107, 10, p.ivory)
	case "poza_bulwark":
		for _, k := range flank42 {
			p.rod(v3(.068, k*.091, .255), v3(.319, k*.091, .317), .021, p.dark)
		}
	}
}
