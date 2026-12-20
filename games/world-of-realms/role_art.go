package main

import "strings"

// The scenario label and tactical role are saved separately from the building.
// Cache by a small visual role, never by the translated label or entity ID.
const (
	artKeep int8 = 1 + iota
	artHQ
	artForward
	artDepot
	artStores
	artWharf
	artRiverFort
)

func buildingArtRole(e *Ent) int8 {
	switch e.TacRole {
	case tacRoleHQTower:
		return artKeep
	case tacRoleHQ:
		return artHQ
	case tacRoleFwd:
		return artForward
	}
	if e.Label == "" {
		return 0
	}
	switch e.BK {
	case BMining:
		if strings.HasSuffix(e.Label, "보급소") {
			return artDepot
		}
		if strings.Contains(e.Label, "창고") {
			return artStores
		}
	case BTownCenter:
		if e.Label == "해협 항구" {
			return artWharf
		}
	case BTower:
		if strings.HasPrefix(e.Label, "센강 제") && strings.HasSuffix(e.Label, "요새") {
			return artRiverFort
		}
	}
	return 0
}
func roleBuildingMesh(k BKind, c *CivData, pc RGB, age, v int, role int8) *Mesh {
	if role == 0 {
		return buildingMeshV(k, c, pc, age, v)
	}
	st := ageStyle(styleOf(c), age)
	var m *Mesh
	wood, dark, sail := st.Wood, st.Wood.Scale(.56), hexc(0xe7d9af)
	beam := func(a, b V3, r float64) { m.Rod(a, b, r, r, 6, wood) }
	crate := func(x, y, z, s float64) {
		m.SetMat(MatPlank)
		m.Box(x, y, z, x+s, y+s, z+s, wood, wood.Scale(1.18))
		for _, d := range []float64{.14, .82} {
			m.Box(x+d*s, y-.004, z, x+(d+.07)*s, y+s+.004, z+s+.006, dark, dark)
		}
	}
	pennant := func(x, y, z, h float64) {
		m.SetMat(MatPlank)
		beam(v3(x, y, z), v3(x, y, z+h), .019)
		m.SetMat(MatCloth)
		t := z + h
		for i := 0; i < 2; i++ {
			b := t - float64(i)*.125
			m.Face(pc, v3(x, y, b), v3(x+.14, y-.34, b-.072), v3(x, y, b-.106))
		}
	}
	if role == artDepot || role == artStores {
		m = NewMesh()
		m.Edges = true
		pave(m, .04, .04, 1.96, 1.96, hexc(0x93795d))
		m.Begin(1)
		m.SetMat(MatPlank)
		// Front stays open on the distribution shed. The warehouse has lockable doors.
		for _, x := range []float64{.19, 1.19} {
			for _, y := range []float64{.19, 1.12} {
				beam(v3(x, y, 0), v3(x, y, .83), .047)
			}
		}
		m.Box(.15, .15, .02, 1.25, .22, .82, wood, wood)
		if role == artStores {
			m.Box(.17, .19, .025, 1.2, 1.14, .81, dark, wood)
			for j := 0; j < 9; j++ {
				x := .18 + .113*float64(j)
				m.Box(x, 1.13, .05, x+.102, 1.166, .77, wood.Scale(1+.05*float64(j%3)), wood)
			}
			for _, z := range []float64{.19, .58} {
				m.Box(.32, 1.165, z, 1.1, 1.19, z+.047, dark, dark)
			}
			beam(v3(.32, 1.19, .2), v3(1.1, 1.19, .59), .026)
			crate(1.37, .68, .03, .34)
			crate(1.36, .30, .03, .34)
			crate(1.35, .51, .38, .29)
		} else {
			crate(.25, .39, .03, .37)
			crate(.68, .46, .03, .31)
			for _, y := range []float64{1.24, 1.70} {
				wheel(m, v3(1.4, y, .19), .18, dark)
				beam(v3(.53, y, .17), v3(1.49, y, .25), .024)
			}
			m.Box(1.13, 1.23, .23, 1.76, 1.71, .32, wood, dark)
			crate(1.28, 1.29, .32, .28)
		}
		m.SetMat(MatCloth)
		for j := 0; j < 4; j++ {
			x := .32 + .215*float64(j)
			y := 1.38 + .23*float64(j%2)
			m.Frustum(x, y, 0, .21, .125, .092, 8, sail)
			m.Cone(x, y, .21, .085, .10, 8, sail.Scale(.9))
		}
		m.Begin(2)
		m.SetMat(MatThatch)
		for _, y := range []float64{.07, 1.26} {
			roof := hexc(0x84613f)
			if role == artDepot {
				roof = pc.Mix(sail, .42)
				m.SetMat(MatCloth)
			}
			m.Face(roof, v3(.08, y, .8), v3(1.33, y, .8), v3(1.33, .66, 1.18), v3(.08, .66, 1.18))
			beam(v3(.08, y, .8), v3(1.33, y, .8), .029)
		}
		beam(v3(.06, .66, 1.18), v3(1.34, .66, 1.18), .038)
		pennant(.22, .64, 1.1, .48)
		ageShape60(m, k, c, st, age, pc, 2)
		delete(aged60, m)
		return m
	}
	m = buildingMeshV(k, c, pc, age, v)
	m.Begin(3)
	m.SetMat(MatPlank)
	switch role {
	case artKeep:
		// An external two-tier gallery, clear of the existing roof.
		z := .71 + .095*float64(age)
		for _, h := range []float64{z, z + .19} {
			for _, x := range []float64{.045, .955} {
				m.Box(x-.035, .015, h, x+.035, .985, h+.067, dark, wood)
				m.Box(.015, x-.035, h, .985, x+.035, h+.067, dark, wood)
			}
		}
		for _, x := range []float64{.05, .35, .65, .95} {
			for _, y := range []float64{.05, .95} {
				beam(v3(x, y, z-.22), v3(x, y, z+.28), .032)
				beam(v3(y, x, z-.22), v3(y, x, z+.28), .032)
			}
		}
		pennant(.08, .9, z+.23, .85)
		pennant(.79, .9, z+.23, 1.04)
	case artHQ:
		n := float64(bdefs[k].Size)
		for _, x := range []float64{.5, n - .55} {
			pennant(x, n-.45, 0, 2.35)
		}
		for _, d := range []float64{.8, 1.08} {
			crate(d, n-.49, 0, .25)
		}
	case artForward:
		for j := 0; j < 3; j++ {
			crate(3.09-.35*float64(j), 3.58, .02, .32)
		}
		pennant(3.59, 3.57, 0, 1.45)
	case artRiverFort:
		for j := 0; j < 7; j++ {
			for _, y := range []float64{.09, .92} {
				x := .09 + float64(j)*.137
				z := .49 + .05*float64(j%2)
				beam(v3(x, y, 0), v3(x, y, z), .058)
				m.Cone(x, y, z, .106, .058, 6, wood.Scale(1.2))
			}
		}
	case artWharf:
		for j := 0; j < 12; j++ {
			y := 2.86 + .09*float64(j)
			m.Box(2.82, y, .13, 3.91, y+.084, .18, wood, wood.Scale(1.12))
		}
		for _, x := range []float64{2.83, 3.89} {
			for _, y := range []float64{2.93, 3.89} {
				beam(v3(x, y, 0), v3(x, y, .49), .056)
			}
		}
		crate(3.04, 3.26, .18, .36)
		pennant(3.65, 3.45, .18, 1.36)
	}
	return m
}
