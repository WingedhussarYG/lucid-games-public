package main

import "math"

// capOn은 나라별 탑 지붕을 얹는다(망루·성 모서리 탑·중심 회당 탑). 처리했으면 꼭대기까지의 높이를 돌려준다.
func capOn(m *Mesh, st *ArtStyle, cx, cy, r, z float64, round bool, wall RGB) (float64, bool) {
	old := m.SetMat(st.RoofM)
	defer m.SetMat(old)
	gold := hexc(0xd8b040)
	ring := func(rr, h float64, c RGB) {
		if round {
			m.Cylinder(cx, cy, z, h, rr, 12, c)
		} else {
			m.Box(cx-rr, cy-rr, z, cx+rr, cy+rr, z+h, c, c)
		}
	}
	switch st.Cap {
	case cPepper:
		ring(r*1.08, 0.05, wall.Scale(0.95))
		m.SetMat(st.RoofM)
		m.Lathe(cx, cy, z+0.05, r*4.2, [][2]float64{{0, r * 1.18}, {0.12, r * 1.02}, {1, 0}}, 12, ternRGB(st.Has(FPattern), st.Roof.Mix(st.Roof2, 0.3), st.Roof), false)
		m.SetMat(MatMetal)
		m.Rod(v3(cx, cy, z+0.05+r*4.2), v3(cx, cy, z+0.05+r*4.2+0.12), 0.01, 0.006, 4, gold)
		return r*4.2 + 0.17, true
	case cHelm:
		// 라인 투구: 네 면 박공 + 마름모 첨탑
		ring(r, 0.02, wall)
		h := r * 1.0
		for _, d := range [][2]float64{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
			a := v3(cx+d[0]*r-d[1]*r, cy+d[1]*r-d[0]*r, z)
			b := v3(cx+d[0]*r+d[1]*r, cy+d[1]*r+d[0]*r, z)
			tip := v3(cx+d[0]*r, cy+d[1]*r, z+h)
			m.SetMat(wallM(st, 2))
			m.Face(wall, a, b, tip)
		}
		m.SetMat(st.RoofM)
		top := v3(cx, cy, z+h+r*2.2)
		for _, d := range [][2]float64{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
			tip := v3(cx+d[0]*r, cy+d[1]*r, z+h)
			c1 := v3(cx+(d[0]-d[1])*r, cy+(d[1]-d[0])*r, z)
			c2 := v3(cx+(d[0]+d[1])*r, cy+(d[1]+d[0])*r, z)
			m.Face(st.Roof, c1, tip, top)
			m.Face(st.Roof.Scale(0.92), tip, c2, top)
		}
		return h + r*2.2, true
	case cSaddle:
		ring(r*1.02, 0.03, wall)
		m.SetMat(st.RoofM)
		m.GableX(cx-r, cy-r, cx+r, cy+r, z+0.03, r*1.3, 0.04, st.Roof, wall)
		return r*1.3 + 0.03, true
	case cSpire4:
		ring(r*1.05, 0.05, wall.Scale(0.95))
		m.SetMat(st.RoofM)
		m.Lathe(cx, cy, z+0.05, r*4.0, [][2]float64{{0, r * 0.8}, {1, 0}}, 8, st.Roof, false)
		for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			px, py := cx+d[0]*r*0.85, cy+d[1]*r*0.85
			m.Cylinder(px, py, z, 0.12, r*0.2, 6, wall)
			m.Cone(px, py, z+0.12, r*1.4, r*0.24, 6, st.Roof)
		}
		m.SetMat(MatMetal)
		m.Sphere(cx, cy, z+0.05+r*4.0, 0.02, 5, gold)
		return r*4.0 + 0.08, true
	case cTent:
		// 높은 팔각 천막 지붕(샤툐르) + 작은 양파 꼭지
		ring(r*1.05, 0.06, wall)
		m.SetMat(MatPlank)
		m.Lathe(cx, cy, z+0.06, r*3.0, [][2]float64{{0, r * 1.15}, {0.1, r * 0.95}, {1, r * 0.12}}, 8, st.Roof, false)
		m.SetMat(MatTile)
		m.Onion(cx, cy, z+0.06+r*3.0, r*0.22, r*0.6, 8, st.Roof2)
		return r*3.7 + 0.06, true
	case cAttic:
		// 폴란드 아티카: 장식 난간 + 낮은 지붕
		ring(r*1.02, 0.08, wall)
		m.SetMat(wallM(st, 2))
		n := 8
		for i := 0; i < n; i++ {
			a := float64(i) / float64(n) * 2 * math.Pi
			px, py := cx+math.Cos(a)*r*0.95, cy+math.Sin(a)*r*0.95
			m.Lathe(px, py, z+0.08, 0.16, [][2]float64{{0, 0.035}, {0.6, 0.05}, {1, 0.0}}, 6, wall.Mix(hexc(0xf0ece0), 0.3), false)
		}
		m.SetMat(st.RoofM)
		m.Pyramid(cx-r*0.8, cy-r*0.8, cx+r*0.8, cy+r*0.8, z+0.08, r*0.6, st.Roof2)
		return 0.25 + r*0.6, true
	case cBartizan:
		m.Crenel(cx-r, cy-r, cx+r, cy+r, z, 0.07, wall)
		m.SetMat(wallM(st, 2))
		for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			px, py := cx+d[0]*r, cy+d[1]*r
			m.Lathe(px, py, z-0.15, 0.3, [][2]float64{{0, 0.02}, {0.4, 0.07}, {1, 0.07}}, 8, wall, false)
			m.SetMat(st.RoofM)
			m.Cone(px, py, z+0.15, 0.14, 0.085, 8, ternRGB(st.Civ == "portugal", st.Roof, wall.Scale(0.9)))
			m.SetMat(wallM(st, 2))
		}
		return 0.3, true
	case cSwallow:
		swallowTail(m, wall, cx-r, cy-r, cx+r, cy+r, z)
		return 0.15, true
	case cIrish:
		m.SetMat(MatStone)
		m.Lathe(cx, cy, z, r*2.6, [][2]float64{{0, r * 1.02}, {1, 0}}, 10, wall.Scale(0.85), false)
		return r * 2.6, true
	case cDome:
		m.SetMat(wallM(st, 2))
		m.Prism(cx, cy, z, 0.14, r*0.85, 10, wall)
		m.SetMat(MatTile)
		m.Dome(cx, cy, z+0.14, r*0.9, r*0.85, 10, ternRGB(st.Roof2 != RGB{}, st.Roof2, st.Roof))
		m.SetMat(MatMetal)
		m.Rod(v3(cx, cy, z+0.14+r*0.85), v3(cx, cy, z+0.25+r*0.85), 0.01, 0.006, 4, gold)
		return 0.25 + r*0.85, true
	case cSvan:
		svanTop(m, st, cx, cy, r, z)
		return 0.22 + r*0.9, true
	case cBulb:
		// 바로크 구근 첨탑: 구근 - 등롱 - 작은 구근 - 첨침
		ring(r*1.02, 0.05, wall)
		m.SetMat(MatMetal)
		c := ternRGB(st.Roof2 != RGB{}, st.Roof2, st.Roof)
		m.Onion(cx, cy, z+0.05, r*1.0, r*1.6, 10, c)
		m.Cylinder(cx, cy, z+0.05+r*1.4, r*0.5, r*0.28, 8, wall)
		m.Onion(cx, cy, z+0.05+r*1.9, r*0.4, r*0.8, 8, c)
		m.Rod(v3(cx, cy, z+0.05+r*2.6), v3(cx, cy, z+0.05+r*3.4), 0.012, 0.004, 4, gold)
		return r*3.4 + 0.05, true
	case cBrickPyr:
		m.SetMat(MatBrick)
		ring(r*1.02, 0.08, st.Stone)
		m.SetMat(MatTile)
		m.Pyramid(cx-r*1.08, cy-r*1.08, cx+r*1.08, cy+r*1.08, z+0.08, r*2.2, st.Roof)
		return r*2.2 + 0.08, true
	case cMamluk:
		m.SetMat(wallM(st, 2))
		m.Prism(cx, cy, z, 0.18, r*0.7, 8, wall)
		m.Cylinder(cx, cy, z+0.18, 0.04, r*0.85, 8, wall.Scale(1.05))
		m.Prism(cx, cy, z+0.22, 0.14, r*0.45, 8, wall)
		m.Onion(cx, cy, z+0.36, r*0.45, r*1.1, 10, wall.Scale(1.05))
		m.SetMat(MatMetal)
		m.Rod(v3(cx, cy, z+0.36+r*1.1), v3(cx, cy, z+0.48+r*1.1), 0.01, 0.006, 4, gold)
		return 0.48 + r*1.1, true
	case cTileDome:
		m.Crenel(cx-r, cy-r, cx+r, cy+r, z, 0.06, wall)
		m.SetMat(MatTile)
		m.Lathe(cx, cy, z, r*1.3, [][2]float64{{0, r * 0.75}, {0.3, r * 0.82}, {0.7, r * 0.55}, {1, 0.01}}, 12, ternRGB(st.Roof2 != RGB{}, st.Roof2, st.Accent), false)
		return r * 1.3, true
	case cPagoda2:
		ring(r*1.02, 0.12, st.Trim)
		m.SetMat(MatTile)
		m.CurvedHip(cx-r, cy-r, cx+r, cy+r, z+0.12, r*0.7, 0.06, st.Roof)
		m.SetMat(MatPlank)
		m.Box(cx-r*0.6, cy-r*0.6, z+0.12+r*0.45, cx+r*0.6, cy+r*0.6, z+0.12+r*0.45+0.14, st.Trim, st.Trim)
		m.SetMat(MatTile)
		m.CurvedHip(cx-r*0.6, cy-r*0.6, cx+r*0.6, cy+r*0.6, z+0.26+r*0.45, r*0.8, 0.05, st.Roof)
		return 0.26 + r*1.25, true
	case cPavilion:
		m.SetMat(MatPlank)
		for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			m.Rod(v3(cx+d[0]*r*0.9, cy+d[1]*r*0.9, z), v3(cx+d[0]*r*0.9, cy+d[1]*r*0.9, z+0.22), 0.02, 0.02, 5, st.Trim)
		}
		m.SetMat(MatTile)
		m.CurvedHip(cx-r, cy-r, cx+r, cy+r, z+0.22, r*0.9, 0.08, st.Roof)
		return 0.22 + r*0.9, true
	case cOctPagoda:
		m.SetMat(MatBrick)
		zz := z
		rr := r
		for i := 0; i < 4; i++ {
			m.Prism(cx, cy, zz, 0.12, rr, 8, st.Stone)
			m.Prism(cx, cy, zz+0.12, 0.03, rr*1.18, 8, st.Roof)
			zz += 0.15
			rr *= 0.85
		}
		m.SetMat(MatMetal)
		m.Rod(v3(cx, cy, zz), v3(cx, cy, zz+0.2), 0.012, 0.006, 4, gold)
		return zz - z + 0.2, true
	case cChhatri:
		chhatri(m, st, cx, cy, z, r*0.9)
		return r * 2.6, true
	case cShikhara:
		shikhara(m, st, cx, cy, z, r*0.85, r*2.6)
		return r*2.6 + 0.18, true
	case cPyatthat:
		ring(r*1.02, 0.06, wall)
		goldTiers(m, st, cx, cy, z+0.06, r*0.95)
		return 0.06 + r*2.6, true
	case cPrangCap:
		prang(m, st, cx, cy, z, r*0.85, r*3.0)
		return r * 3.0, true
	case cHornCap:
		m.SetMat(MatPlank)
		m.Box(cx-r*1.15, cy-r*1.15, z, cx+r*1.15, cy+r*1.15, z+0.05, st.Wood, st.Wood)
		for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			m.Rod(v3(cx+d[0]*r, cy+d[1]*r, z+0.05), v3(cx+d[0]*r, cy+d[1]*r, z+0.25), 0.015, 0.015, 4, st.Wood)
		}
		saddleRoof(m, cx-r*1.1, cy-r*1.1, cx+r*1.1, cy+r*1.1, z+0.25, r*1.1, 0.06, -0.6, st.Roof, st.Wood)
		return 0.25 + r*1.6, true
	case cVietCap:
		ring(r*1.02, 0.14, st.Wall)
		m.SetMat(MatTile)
		m.CurvedHip(cx-r, cy-r, cx+r, cy+r, z+0.14, r*0.55, 0.06, st.Roof)
		eaveTips(m, cx-r-0.1, cy-r-0.1, cx+r+0.1, cy+r+0.1, z+0.2, 1.6, st.Roof)
		m.SetMat(MatPlaster)
		m.Box(cx-r*0.55, cy-r*0.55, z+0.14+r*0.4, cx+r*0.55, cy+r*0.55, z+0.14+r*0.4+0.12, st.Wall, st.Wall)
		m.SetMat(MatTile)
		m.CurvedHip(cx-r*0.55, cy-r*0.55, cx+r*0.55, cy+r*0.55, z+0.26+r*0.4, r*0.7, 0.05, st.Roof)
		eaveTips(m, cx-r*0.55-0.08, cy-r*0.55-0.08, cx+r*0.55+0.08, cy+r*0.55+0.08, z+0.3+r*0.4, 1.6, st.Roof)
		return 0.26 + r*1.1, true
	case cOvoo:
		// 나무 망대 + 말총 깃발 장대(술데)
		m.SetMat(MatPlank)
		m.Box(cx-r*1.1, cy-r*1.1, z, cx+r*1.1, cy+r*1.1, z+0.05, st.Wood, st.Wood)
		for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			m.Rod(v3(cx+d[0]*r, cy+d[1]*r, z), v3(cx+d[0]*r, cy+d[1]*r, z+0.2), 0.015, 0.015, 4, st.Wood)
		}
		m.SetMat(MatCloth)
		m.Lathe(cx, cy, z+0.2, r*1.0, [][2]float64{{0, r * 1.15}, {1, 0.02}}, 10, st.Wall, false)
		m.SetMat(MatPlank)
		m.Rod(v3(cx, cy, z+0.2), v3(cx, cy, z+0.2+r*2.4), 0.012, 0.008, 4, st.Wood)
		m.SetMat(MatFur)
		m.Lathe(cx, cy, z+0.2+r*2.0, r*0.35, [][2]float64{{0, 0.01}, {0.5, r * 0.25}, {1, 0.01}}, 6, hexc(0x2a2018), false)
		return 0.2 + r*2.4, true
	}
	return 0, false
}
