package main

import "math"

func reserveCarrier(m *Mesh, pc RGB, kind string, walk, atk float64) {
	shell := pc.Mix(hexc(0x637261), .68)
	dark := hexc(0x292e32)
	metal := hexc(0x657179)
	m.SetMat(MatMetal)
	m.Begin(1)
	for _, side := range []float64{-1, 1} {
		y := side * .31
		m.Box(-.56, y-.075, .05, .55, y+.075, .24, dark, dark)
		for j := -2; j <= 2; j++ {
			x := float64(j) * .205
			m.Rod(v3(x, y, .15), v3(x, y+side*.09, .15), .095, .091, 9, metal)
			m.Rod(v3(x, y+side*.091, .15), v3(x+.048*math.Cos(walk), y+side*.094, .15+.048*math.Sin(walk)), .015, .014, 4, dark)
		}
	}
	m.Begin(2)
	m.Box(-.54, -.28, .14, .49, .28, .34, shell, shell.Scale(1.14))
	m.Face(shell.Scale(1.13), v3(.48, -.28, .34), v3(.66, -.22, .23), v3(.66, .22, .23), v3(.48, .28, .34))
	m.Box(-.38, -.21, .34, -.17, .21, .38, dark, metal)
	m.Begin(3)
	origin := v3(.11, 0, .52)
	switch kind {
	case "ROCKET":
		for _, y := range []float64{-.14, 0, .14} {
			for _, z := range []float64{.45, .55} {
				m.Rod(v3(-.32, y, z), v3(.38, y, z+.12), .063, .063, 6, metal)
			}
		}
	case "AIRDEF":
		m.Prism(0, 0, .35, .15, .23, 8, shell)
		for _, y := range []float64{-.12, .12} {
			m.Rod(v3(0, y, .48), v3(.57, y, .85), .035, .027, 7, metal)
		}
		m.Rod(v3(-.36, 0, .34), v3(-.36, 0, .72), .023, .022, 6, dark)
		m.Box(-.42, -.17, .68, -.35, .17, .87, shell, pc)
	case "MORTAR":
		m.Prism(0, 0, .34, .1, .22, 10, shell)
		m.Rod(v3(0, 0, .39), v3(.30, 0, .83), .12, .10, 9, metal)
	case "PATROL", "RECON":
		m.Box(-.22, -.23, .34, .29, .23, .54, shell, shell.Scale(1.20))
		m.Box(.19, -.18, .49, .30, .18, .53, dark, dark)
		m.Rod(v3(-.31, -.2, .34), v3(-.33, -.2, .82), .012, .005, 4, dark)
		m.Rod(origin, v3(.54, 0, .55), .036, .024, 6, metal)
		if kind == "RECON" {
			m.Sphere(-.1, 0, .58, .085, 8, dark)
		}
	case "HOVER":
		m.Box(-.62, -.4, .05, .64, .4, .18, dark, dark)
		for _, y := range []float64{-.18, .18} {
			m.Cylinder(-.40, y, .32, .17, .13, 12, metal)
		}
		m.Prism(.26, 0, .33, .2, .15, 8, shell)
		m.Rod(v3(.29, 0, .49), v3(.81, 0, .5), .05, .035, 6, metal)
	default:
		m.Frustum(.04, 0, .34, .16, .29, .21, 8, shell.Scale(1.15))
		reach := 1.02
		if kind == "BREACH" {
			reach = .72
			m.Box(.55, -.41, .02, .66, .41, .31, metal, metal.Scale(1.15))
		}
		m.Rod(origin, v3(reach-.075*math.Sin(atk), 0, .54), .054, .036, 8, metal)
		m.Cylinder(-.03, -.09, .5, .03, .075, 8, dark)
	}
}
func reserveAircraft(m *Mesh, pc RGB, rotor bool, phase float64) {
	body := pc.Mix(hexc(0x657888), .65)
	glass := hexc(0x314854)
	z := .55
	m.Begin(1)
	m.SetMat(MatMetal)
	m.Box(-.48, -.095, z, .45, .095, z+.12, body, body)
	m.Face(body.Scale(1.18), v3(.45, -.095, z), v3(.8, 0, z+.04), v3(.45, .095, z), v3(.36, 0, z+.17))
	m.Box(.19, -.083, z+.12, .40, .083, z+.2, glass, glass)
	m.Begin(2)
	for _, s := range []float64{-1, 1} {
		m.Face(body, v3(.21, 0, z+.04), v3(-.24, s*.75, z+.025), v3(-.37, s*.69, z+.025), v3(-.36, 0, z+.04))
		m.Face(body.Scale(.93), v3(-.37, 0, z), v3(-.68, s*.31, z+.1), v3(-.75, s*.26, z+.11), v3(-.58, 0, z+.09))
		m.Rod(v3(-.29, s*.31, z-.025), v3(.04, s*.31, z-.025), .047, .025, 7, body)
	}
	m.Face(body.Scale(.9), v3(-.37, 0, z+.09), v3(-.72, 0, z+.36), v3(-.70, 0, z+.09))
	if rotor {
		m.Begin(3)
		m.Rod(v3(0, 0, z+.12), v3(0, 0, z+.35), .036, .027, 6, glass)
		for j := 0; j < 4; j++ {
			a := float64(j)*math.Pi/2 + phase
			m.Rod(v3(0, 0, z+.36), v3(.80*math.Cos(a), .80*math.Sin(a), z+.36), .04, .018, 4, glass)
		}
	}
}
