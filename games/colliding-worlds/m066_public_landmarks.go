package main

import "math"

func publicMapLandmark(m *Mesh, o megaObj) {
	v := int(o.V)
	stone := hexc(0x747a79)
	edge := hexc(0xa8ada1)
	roof := hexc(0x506174)
	metal := hexc(0x667982)
	if o.K == mkFrostward || o.K >= mkIceVault251 && o.K <= mkIceHarbor251 {
		stone = hexc(0x80949b)
		edge = hexc(0xcad6d7)
		roof = hexc(0x497584)
	}
	m.ZBuf = true
	switch o.K {
	case mkTemplePrime, mkStuttgartBlock, mkIbrebelRuin, mkStuttgartPower:

		for j := 0; j < 2; j++ {
			y := -.22 + .40*float64(j)
			h := .14 + .07*float64((j+v)%3)
			m.Box(-.35, y, 0, .25, y+.16, h, stone, edge)
			m.Box(-.32, y+.02, h-.015, .12, y+.14, h+.025, metal, metal)
			m.Cylinder(.30, y+.09, 0, h+.17, .043, 8, metal)
		}
		m.Rod(v3(-.25, -.13, .15), v3(.16, .17, .10), .025, .027, 7, metal)
	case mkThresholdTower:

		for j := 0; j < 3; j++ {
			a := float64(j)*2.094 + .34
			x, y := .26*math.Cos(a), .26*math.Sin(a)
			h := .52 + .21*float64(j)
			m.Cylinder(x, y, 0, h, .077, 8, metal)
			m.Box(x-.10, y-.09, h, x+.10, y+.09, h+.055, stone, edge)
			m.Rod(v3(x, y, .26), v3(0, 0, .19), .023, .033, 7, metal)
		}
		m.Cylinder(0, 0, 0, .21, .14, 7, stone)
	case mkLigiSpire:
		for j := 0; j < 6; j++ {
			a := float64(j) * .96
			x, y := .18*math.Cos(a), .18*math.Sin(a)
			m.Cone(x, y, 0, .17+.045*float64(j%4), .086, 5, hexc(0x83babe))
		}
	case mkPlaguehostWall, mkPlaguehostGate:
		for _, side := range []float64{-1, 1} {
			x := side * .28
			m.Box(x-.19, -.055, 0, x+.19, .065, .18, stone, edge)
			m.Cylinder(x, 0, 0, .25, .07, 8, stone)
		}
		if o.K == mkPlaguehostGate {
			m.Box(-.21, -.075, .22, .21, .075, .30, stone, edge)
		} else {
			m.Box(-.13, -.055, 0, .13, .065, .17, stone, edge)
		}
	case mkIceCliff251, mkTusevoRock251, mkTusevoCairn251, mkTerovak:
		for i := 0; i < 5; i++ {
			a := float64(i) * 1.28
			h := .21 + .11*float64(i%3)
			m.Cone(.22*math.Cos(a), .20*math.Sin(a), 0, h, .16, 6, stone)
		}
	case mkTusevoBridge251:
		m.Box(-.43, -.12, .11, .43, .12, .15, stone, edge)
		for _, x := range []float64{-.29, .29} {
			m.Box(x-.05, -.17, 0, x+.05, .17, .12, stone, edge)
		}
	case mkIceHarbor251:
		m.Box(-.34, -.30, .03, .30, -.06, .08, stone, edge)
		m.Box(-.30, -.08, .04, -.16, .34, .09, stone, edge)
		m.Box(.02, -.23, .08, .22, -.11, .21, stone, roof)
		m.Rod(v3(-.24, .17, .08), v3(-.24, .17, .43), .018, .013, 6, metal)
	case mkIceLists251, mkTusevoFarm251, mkTusevoLogging251:
		for i := 0; i < 4; i++ {
			y := -.28 + float64(i)*.13
			m.Box(-.18, y, 0, .34, y+.055, .029, hexc(0x79755a), hexc(0x888e64))
		}
		m.Box(-.38, -.08, 0, -.19, .16, .12, stone, roof)
		m.Pyramid(-.40, -.10, -.17, .18, .12, .085, roof)
	default:

		if o.K == mkTifelit {
			stone = hexc(0x8e735d)
			edge = hexc(0xb89d79)
			roof = hexc(0x645952)
		}
		h := .18 + .045*float64(v%3)
		if o.K == mkFrostward || o.K == mkRainkeep {
			h = .31
		}
		m.Box(-.38, -.30, 0, .32, .29, .045, stone, edge)
		m.Box(-.24, -.18, .045, .11, .12, h, stone, edge)
		m.Pyramid(-.27, -.21, .14, .15, h, .11, roof)
		m.Cylinder(.22, .16, .045, h+.14, .068, 8, stone)
		m.Cone(.22, .16, h+.185, .13, .09, 8, roof)
		for _, y := range []float64{-.25, .24} {
			m.Box(-.32, y, .04, .28, y+.034, .13, stone, edge)
		}
		m.Box(-.31, -.22, .04, -.28, .20, .135, stone, edge)
	}
}
