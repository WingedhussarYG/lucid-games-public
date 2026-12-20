package main

import "math"

// 대기념물 56종. 실제 건축물의 대표 형태(실루엣, 재질, 색)를 기본 도형으로 재구성한다.
// 차지 영역은 5x5칸, 원점은 위쪽 모서리.

var (
	cWhite  = hexc(0xeee8da)
	cMarble = hexc(0xf2eee4)
	cSand   = hexc(0xdcc28c)
	cBrick  = hexc(0xa8583a)
	cGrey   = hexc(0xa8a49c)
	cDark   = hexc(0x5a5650)
	cGold   = hexc(0xd8b040)
	cLead   = hexc(0x6a7078)
	cTerra  = hexc(0xb85a32)
	cTeal   = hexc(0x2f8f8a)
	cBlueT  = hexc(0x2a5a9a)
	cRed    = hexc(0xa8342a)
	cWoodD  = hexc(0x4a3220)
	cGreen  = hexc(0x4a7a3a)
	cMud    = hexc(0xb07a4a)
)

func wplatform(m *Mesh, c RGB, h float64) {
	m.Begin(0)
	m.Box(0.1, 0.1, 0, 4.9, 4.9, h, c, c.Scale(1.04))
}

func spire(m *Mesh, cx, cy, z0, r, h float64, body, roof RGB) {
	m.Prism(cx, cy, z0, h*0.45, r, 8, body)
	m.Cone(cx, cy, z0+h*0.45, h*0.55, r*1.05, 8, roof)
}

func minaret(m *Mesh, cx, cy, h, r float64, body, cap RGB) {
	m.Begin(2)
	m.Cylinder(cx, cy, 0, h, r, 10, body)
	m.Cylinder(cx, cy, h*0.72, 0.06, r*1.5, 10, body.Scale(0.95))
	m.Cone(cx, cy, h, h*0.18, r*1.1, 10, cap)
}

func gothicNave(m *Mesh, x0, y0, x1, y1, h float64, wall, roof RGB) {
	m.Begin(1)
	m.Box(x0, y0, 0, x1, y1, h, wall, wall)
	for x := x0 + 0.3; x < x1-0.1; x += 0.45 {
		m.WinY(y1, x, h*0.3, h*0.85, 0.16, hexc(0x2a3a5a), true)
		m.Box(x-0.06, y1, 0, x+0.06, y1+0.25, h*0.75, wall.Scale(0.95), wall)
	}
	m.Begin(2)
	m.GableX(x0, y0, x1, y1, h, (y1-y0)*0.7, 0.05, roof, wall)
}

func pagodaTier(m *Mesh, cx, cy, z, r, h float64, wall, roof RGB, curved bool) {
	m.Box(cx-r*0.8, cy-r*0.8, z, cx+r*0.8, cy+r*0.8, z+h, wall, wall)
	if curved {
		m.CurvedHip(cx-r*0.8, cy-r*0.8, cx+r*0.8, cy+r*0.8, z+h, h*0.6, 0.12, roof)
	} else {
		m.Hip(cx-r*0.8, cy-r*0.8, cx+r*0.8, cy+r*0.8, z+h, h*0.5, 0.15, 0, roof)
	}
}

func steppedPyramid(m *Mesh, x0, y0, x1, y1 float64, steps int, stepH float64, c RGB) float64 {
	inset := math.Min(x1-x0, y1-y0) * 0.35 / float64(steps)
	for i := 0; i < steps; i++ {
		f := inset * float64(i)
		m.Box(x0+f, y0+f, float64(i)*stepH, x1-f, y1-f, float64(i+1)*stepH, c, c.Scale(1.05))
	}
	return float64(steps) * stepH
}

func stupa(m *Mesh, cx, cy, z0, r, h float64, c, finial RGB) {
	m.Lathe(cx, cy, z0, h, [][2]float64{{0, r}, {0.12, r}, {0.18, r * 0.85}, {0.45, r * 0.75}, {0.6, r * 0.35}, {0.7, r * 0.2}, {0.95, r * 0.05}, {1, 0}}, 16, c, false)
	m.Rod(v3(cx, cy, z0+h), v3(cx, cy, z0+h+h*0.15), 0.02, 0.004, 4, finial)
}

func shikharaTower(m *Mesh, cx, cy, z0, r, h float64, c RGB) {
	m.Lathe(cx, cy, z0, h, [][2]float64{{0, r}, {0.4, r * 0.95}, {0.7, r * 0.75}, {0.88, r * 0.45}, {0.95, r * 0.3}, {1, 0.02}}, 8, c, false)
	m.Lathe(cx, cy, z0+h, h*0.08, [][2]float64{{0, r * 0.35}, {0.5, r * 0.4}, {1, 0}}, 12, c.Scale(1.05), false)
	m.Rod(v3(cx, cy, z0+h*1.08), v3(cx, cy, z0+h*1.18), 0.03, 0.005, 4, cGold)
}

func onionChurch(m *Mesh, cx, cy, z0, r float64, wall, dome RGB) {
	m.Cylinder(cx, cy, z0, r*1.2, r*0.7, 10, wall)
	m.Onion(cx, cy, z0+r*1.2, r*0.85, r*1.8, 12, dome)
	m.Rod(v3(cx, cy, z0+r*3.0), v3(cx, cy, z0+r*3.4), 0.015, 0.01, 4, cGold)
}

func wonderMesh(m *Mesh, civ *CivData, pc RGB) {
	if heritageWonder(m, civ, pc) {
		return
	}
	if wonder60On {
		if f := wonderFine60[civ.Key]; f != nil {
			f(m, civ, pc) // 6.0.0 세밀화한 대기념물(wonder60_*.go)
			return
		}
	}
	wonderBase60(m, civ, pc)
}

// wonderBase60: 5.x까지의 대기념물 모형(비교용 REALMS_WONDER60=0, 세밀화 모형이 밑그림으로도 쓴다)
func wonderBase60(m *Mesh, civ *CivData, pc RGB) {
	if wonder60(m, civ, pc) {
		return
	}
	if revision57Wonder(m, civ, pc) {
		return
	}
	if wonderRevision52(m, civ, pc) {
		return
	}
	defer wonderDetails52(m, civ)
	st := styleOf(civ)
	m.SetMat(wonderMat(civ.Wonder.Recipe))
	switch civ.Wonder.Recipe {
	case "gothic_cathedral", "reims", "norman_cathedral":
		wplatform(m, cGrey, 0.12)
		wall := hexc(0xc8c0ae)
		if civ.Wonder.Recipe == "norman_cathedral" {
			wall = hexc(0xd8c49a)
		}
		gothicNave(m, 0.8, 1.6, 4.2, 3.2, 1.6, wall, cLead)
		m.Begin(2)
		m.Box(2.0, 0.6, 0, 3.0, 4.3, 1.6, wall, wall)
		m.GableY(2.0, 0.6, 3.0, 4.3, 1.6, 0.7, 0.05, cLead, wall)
		m.Begin(3)
		if civ.Wonder.Recipe == "reims" {
			for _, y := range []float64{1.6, 2.8} {
				m.Box(3.9, y, 0, 4.6, y+0.6, 2.8, wall, wall)
				m.Crenel(3.9, y, 4.6, y+0.6, 2.8, 0.08, wall)
			}
			m.WinX(4.6, 2.4, 0.6, 1.8, 0.7, hexc(0x2a3a5a), true)
		} else if civ.Wonder.Recipe == "norman_cathedral" {
			for _, y := range []float64{1.5, 2.8} {
				m.Box(3.9, y, 0, 4.5, y+0.6, 2.4, wall, wall)
				m.Pyramid(3.85, y-0.05, 4.55, y+0.65, 2.4, 0.3, cTerra)
			}
			m.Cylinder(2.5, 2.4, 2.1, 0.3, 0.5, 14, wall)
			m.Dome(2.5, 2.4, 2.4, 0.5, 0.45, 14, cTerra)
		} else {
			spire(m, 2.5, 2.4, 1.6, 0.4, 3.2, wall, cLead)
			m.Box(3.9, 2.0, 0, 4.6, 2.8, 2.2, wall, wall)
			m.Crenel(3.9, 2.0, 4.6, 2.8, 2.2, 0.08, wall)
		}
	case "dome_minarets":
		// 하기아 소피아(537): 비잔틴 때는 첨탑이 없었다. 황토·분홍 회벽, 창 띠를 두른 낮고 넓은 큰 돔,
		// 동서로 반돔 둘, 네 귀퉁이의 육중한 버팀벽, 서쪽 앞 나르텍스
		wplatform(m, cGrey, 0.1)
		w := hexc(0xd29a78)
		m.Begin(1)
		m.Box(1.0, 1.1, 0, 4.0, 3.9, 1.15, w, w)
		m.Box(4.0, 1.4, 0, 4.55, 3.6, 0.85, w.Scale(0.95), w)
		m.Hip(4.0, 1.4, 4.55, 3.6, 0.85, 0.2, 0.05, 0.05, cLead)
		for _, p := range [][2]float64{{1.25, 1.35}, {3.75, 1.35}, {1.25, 3.65}, {3.75, 3.65}} {
			m.Box(p[0]-0.32, p[1]-0.32, 0, p[0]+0.32, p[1]+0.32, 1.55, w.Scale(0.92), w)
			m.Pyramid(p[0]-0.32, p[1]-0.32, p[0]+0.32, p[1]+0.32, 1.55, 0.18, cLead)
		}
		m.Begin(2)
		m.Cylinder(2.5, 2.5, 1.15, 0.32, 1.25, 28, w)
		m.SetMat(MatFlat)
		for i := 0; i < 40; i++ {
			a := float64(i) / 40 * 2 * math.Pi
			if math.Cos(a)+math.Sin(a) > -0.2 {
				x, y := 2.5+math.Cos(a)*1.26, 2.5+math.Sin(a)*1.26
				m.Face(hexc(0x2a2018), v3(x, y, 1.2), v3(x, y, 1.4), v3(x+0.02*math.Cos(a), y+0.02*math.Sin(a), 1.4), v3(x+0.02*math.Cos(a), y+0.02*math.Sin(a), 1.2))
			}
		}
		m.SetMat(MatStone)
		m.Dome(2.5, 2.5, 1.47, 1.25, 0.62, 28, cLead)
		for _, x := range []float64{1.25, 3.75} {
			m.Dome(x, 2.5, 1.0, 0.85, 0.5, 18, cLead) // 동서 반돔
		}
		for _, p := range [][2]float64{{1.0, 1.9}, {1.0, 3.1}, {4.0, 1.9}, {4.0, 3.1}} {
			m.Dome(p[0], p[1], 0.75, 0.38, 0.26, 12, cLead) // 엑세드라
		}
		m.Rod(v3(2.5, 2.5, 2.08), v3(2.5, 2.5, 2.45), 0.025, 0.02, 4, cGold)
		m.Rod(v3(2.5, 2.4, 2.35), v3(2.5, 2.6, 2.35), 0.02, 0.02, 4, cGold)
	case "rock_of_cashel":
		m.Begin(0)
		m.Lathe(2.5, 2.5, 0, 0.5, [][2]float64{{0, 2.4}, {0.6, 2.1}, {1, 1.8}}, 10, hexc(0x8a8a78), true)
		w := hexc(0xb0aa98)
		m.Begin(1)
		m.Box(1.2, 1.6, 0.5, 3.8, 2.6, 1.6, w, w)
		m.GableX(1.2, 1.6, 3.8, 2.6, 1.6, 0.6, 0.04, cDark, w)
		m.Box(2.4, 2.6, 0.5, 3.4, 3.7, 1.4, w, w)
		m.GableY(2.4, 2.6, 3.4, 3.7, 1.4, 0.5, 0.04, cDark, w)
		m.Begin(3)
		m.Cylinder(3.9, 3.4, 0.5, 2.6, 0.28, 12, w)
		m.Cone(3.9, 3.4, 3.1, 0.6, 0.3, 12, cDark)
		m.Crenel(1.2, 1.6, 2.2, 2.6, 1.6, 0.08, w)
	case "temple_heaven":
		m.Begin(0)
		for i := 0; i < 3; i++ {
			m.Cylinder(2.5, 2.5, float64(i)*0.15, 0.15, 2.3-float64(i)*0.3, 24, cMarble)
		}
		m.Begin(1)
		z := 0.45
		for i, r := range []float64{1.25, 0.95, 0.65} {
			m.Cylinder(2.5, 2.5, z, 0.45, r*0.8, 20, cRed)
			m.Lathe(2.5, 2.5, z+0.45, 0.35, [][2]float64{{0, r * 1.15}, {0.5, r * 0.8}, {1, r * 0.55 * float64(2-i) / 2}}, 20, cBlueT, true)
			z += 0.7
		}
		m.Sphere(2.5, 2.5, z+0.05, 0.12, 8, cGold)
	case "theodoric":
		wplatform(m, cGrey, 0.1)
		w := hexc(0xd8d0bc)
		m.Begin(1)
		m.Prism(2.5, 2.5, 0.1, 1.0, 1.5, 10, w)
		for i := 0; i < 10; i++ {
			a := (float64(i) + 0.5) / 10 * 2 * math.Pi
			if math.Cos(a)+math.Sin(a) > -0.3 {
				m.Face(hexc(0x2a2620), v3(2.5+math.Cos(a)*1.42, 2.5+math.Sin(a)*1.42, 0.2), v3(2.5+math.Cos(a)*1.42, 2.5+math.Sin(a)*1.42, 0.85), v3(2.5+math.Cos(a)*1.43, 2.5+math.Sin(a)*1.43, 0.95), v3(2.5+math.Cos(a)*1.44, 2.5+math.Sin(a)*1.44, 0.85))
			}
		}
		m.Begin(2)
		m.Prism(2.5, 2.5, 1.1, 0.8, 1.05, 10, w)
		m.Lathe(2.5, 2.5, 1.9, 0.35, [][2]float64{{0, 1.1}, {0.6, 0.9}, {1, 0.2}}, 20, hexc(0xc8c0ae), false)
	case "great_hall": // 도다이지
		wplatform(m, hexc(0xc8c0b0), 0.2)
		m.Begin(1)
		m.Box(0.6, 1.0, 0.2, 4.4, 4.0, 1.3, hexc(0xe8dcc0), hexc(0xe8dcc0))
		for x := 0.8; x < 4.3; x += 0.5 {
			m.Rod(v3(x, 4.02, 0.2), v3(x, 4.02, 1.3), 0.04, 0.04, 6, cRed)
		}
		for y := 1.2; y < 4.0; y += 0.5 {
			m.Rod(v3(4.42, y, 0.2), v3(4.42, y, 1.3), 0.04, 0.04, 6, cRed)
		}
		m.Begin(2)
		m.CurvedHip(0.6, 1.0, 4.4, 4.0, 1.3, 0.8, 0.2, hexc(0x3a4048))
		m.Begin(3)
		m.Box(1.1, 1.5, 1.7, 3.9, 3.5, 2.2, hexc(0xe8dcc0), hexc(0xe8dcc0))
		m.CurvedHip(1.1, 1.5, 3.9, 3.5, 2.2, 1.0, 0.15, hexc(0x3a4048))
		m.Rod(v3(1.9, 2.5, 3.1), v3(3.1, 2.5, 3.1), 0.05, 0.05, 4, cGold)
	case "golden_tent":
		m.Begin(0)
		m.Cylinder(2.5, 2.5, 0, 0.1, 2.3, 20, hexc(0x9a8a6a))
		m.Begin(1)
		m.Cylinder(2.5, 2.5, 0.1, 1.0, 1.8, 20, cGold.Mix(cWhite, 0.4))
		for i := 0; i < 20; i += 2 {
			a := float64(i) / 20 * 2 * math.Pi
			x, y := 2.5+math.Cos(a)*1.81, 2.5+math.Sin(a)*1.81
			m.Face(hexc(0xa8342a), v3(x, y, 0.7), v3(x, y, 0.85), v3(x+0.01, y+0.01, 0.85), v3(x+0.01, y+0.01, 0.7))
		}
		m.Begin(2)
		m.Lathe(2.5, 2.5, 1.1, 1.3, [][2]float64{{0, 1.9}, {0.5, 1.0}, {0.8, 0.45}, {1, 0.1}}, 20, cGold, true)
		m.Rod(v3(2.5, 2.5, 2.4), v3(2.5, 2.5, 3.1), 0.04, 0.02, 6, cWoodD)
		m.Face(hexc(0xf0f0f0), v3(2.5, 2.5, 3.0), v3(2.5, 2.0, 2.8), v3(2.5, 2.5, 2.6))
	case "taq_kasra":
		wplatform(m, cSand, 0.1)
		w := hexc(0xc8a878)
		m.Begin(1)
		m.Box(0.6, 3.6, 0, 4.4, 4.2, 2.6, w, w)
		m.Box(3.6, 0.6, 0, 4.2, 3.6, 2.6, w, w)
		for i := 0; i < 5; i++ {
			for j := 0; j < 3; j++ {
				m.WinY(4.2, 0.9+float64(i)*0.75, 0.5+float64(j)*0.7, 0.9+float64(j)*0.7, 0.18, hexc(0x5a4630), true)
			}
		}
		m.Begin(2)
		// 거대 아치(이완)
		for i := 0; i <= 8; i++ {
			a := float64(i) / 8 * math.Pi
			x := 2.1 - math.Cos(a)*1.0
			z := 0.0 + math.Sin(a)*2.3
			_ = x
			_ = z
		}
		pts := []V3{}
		for i := 0; i <= 10; i++ {
			a := float64(i) / 10 * math.Pi
			pts = append(pts, v3(4.21, 2.1-math.Cos(a)*1.1, math.Sin(a)*2.2+0.05))
		}
		m.Face(hexc(0x2a2018), append([]V3{v3(4.21, 3.2, 0.05)}, pts...)...)
	case "samarra":
		wplatform(m, cSand, 0.08)
		m.Begin(1)
		w := hexc(0xc89a68)
		m.Lathe(2.5, 2.5, 0.08, 3.4, [][2]float64{{0, 1.5}, {0.2, 1.25}, {0.4, 0.98}, {0.6, 0.72}, {0.8, 0.46}, {0.92, 0.3}, {1, 0.22}}, 16, w, true)
		for k := 0; k < 30; k++ {
			t := float64(k) / 30
			a := t * 5 * 2 * math.Pi
			r := 1.5 - t*1.28 + 0.03
			z := 0.08 + t*3.3
			m.Rod(v3(2.5+math.Cos(a)*r, 2.5+math.Sin(a)*r, z), v3(2.5+math.Cos(a+0.2)*r, 2.5+math.Sin(a+0.2)*r, z+0.02), 0.03, 0.03, 4, w.Scale(0.85))
		}
		m.Begin(2)
		m.Cylinder(2.5, 2.5, 3.48, 0.35, 0.25, 10, w)
	case "maria_laach":
		wplatform(m, cGrey, 0.1)
		w := hexc(0xc8b890)
		gothicNave(m, 0.9, 1.8, 4.1, 3.2, 1.5, w, cLead)
		m.Begin(3)
		for _, p := range [][2]float64{{1.0, 1.5}, {1.0, 3.5}, {4.0, 1.5}, {4.0, 3.5}} {
			m.Box(p[0]-0.3, p[1]-0.3, 0, p[0]+0.3, p[1]+0.3, 2.4, w, w)
			m.Pyramid(p[0]-0.32, p[1]-0.32, p[0]+0.32, p[1]+0.32, 2.4, 0.8, cLead)
		}
		m.Prism(2.5, 2.5, 1.5, 0.9, 0.5, 8, w)
		m.Cone(2.5, 2.5, 2.4, 0.7, 0.55, 8, cLead)
	case "ottoman_mosque":
		wplatform(m, cWhite, 0.1)
		w := hexc(0xe8dcc4)
		m.Begin(1)
		m.Box(1.0, 1.0, 0, 4.0, 4.0, 1.0, w, w)
		m.Begin(2)
		m.Prism(2.5, 2.5, 1.0, 0.4, 1.3, 8, w)
		m.Dome(2.5, 2.5, 1.4, 1.3, 0.95, 20, cLead)
		for _, p := range [][2]float64{{1.2, 1.2}, {3.8, 1.2}, {3.8, 3.8}, {1.2, 3.8}} {
			m.Dome(p[0], p[1], 1.0, 0.35, 0.3, 10, cLead)
		}
		for _, p := range [][2]float64{{0.4, 0.4}, {4.6, 0.4}, {4.6, 4.6}, {0.4, 4.6}} {
			minaret(m, p[0], p[1], 3.6, 0.12, w, cLead)
		}
	case "stave_church":
		wplatform(m, hexc(0x8a8070), 0.1)
		wd := hexc(0x4a2e1a)
		m.Begin(1)
		m.Box(1.4, 1.4, 0.1, 3.6, 3.6, 0.7, wd, wd)
		m.Hip(1.4, 1.4, 3.6, 3.6, 0.7, 0.45, 0.15, 0.3, wd.Scale(0.8))
		m.Begin(2)
		m.Box(1.8, 1.8, 0.9, 3.2, 3.2, 1.5, wd, wd)
		m.Hip(1.8, 1.8, 3.2, 3.2, 1.5, 0.5, 0.12, 0.2, wd.Scale(0.8))
		m.Begin(3)
		m.Box(2.2, 2.2, 1.8, 2.8, 2.8, 2.3, wd, wd)
		m.Hip(2.2, 2.2, 2.8, 2.8, 2.3, 0.4, 0.1, 0.1, wd.Scale(0.8))
		m.Cone(2.5, 2.5, 2.6, 1.0, 0.2, 8, wd.Scale(0.8))
		for _, d := range [][2]float64{{0.35, 0}, {0, 0.35}, {-0.35, 0}, {0, -0.35}} {
			p := v3(2.5+d[0], 2.5+d[1], 2.6)
			m.Rod(p, p.Add(v3(d[0]*0.6, d[1]*0.6, 0.35)), 0.04, 0.015, 4, wd)
		}
	case "templo_mayor":
		m.Begin(1)
		top := steppedPyramid(m, 0.3, 0.3, 4.7, 4.7, 5, 0.42, hexc(0xc8bca0))
		m.Face(hexc(0x8a7a60), v3(4.71, 1.6, 0), v3(4.71, 2.2, 0), v3(3.2, 2.2, top), v3(3.2, 1.6, top))
		m.Face(hexc(0x8a7a60), v3(4.71, 2.8, 0), v3(4.71, 3.4, 0), v3(3.2, 3.4, top), v3(3.2, 2.8, top))
		m.Begin(2)
		for i, y := range []float64{1.4, 2.6} {
			c := []RGB{hexc(0xb83a2a), hexc(0x2a6aa8)}[i]
			m.Box(1.6, y, top, 2.6, y+0.9, top+0.6, cWhite, cWhite)
			m.Box(1.6, y, top+0.6, 2.6, y+0.9, top+0.95, c, c)
		}
	case "triumphal_arch":
		wplatform(m, cGrey, 0.1)
		w := hexc(0xe8e0cc)
		m.Begin(1)
		m.Box(1.4, 0.6, 0, 3.6, 4.4, 2.2, w, w)
		m.Box(1.3, 0.5, 2.2, 3.7, 4.5, 2.6, w.Scale(0.95), w)
		pts := []V3{}
		for i := 0; i <= 10; i++ {
			a := float64(i) / 10 * math.Pi
			pts = append(pts, v3(3.61, 2.5-math.Cos(a)*0.7, 0.9+math.Sin(a)*0.7))
		}
		m.Face(hexc(0x3a3428), append([]V3{v3(3.61, 3.2, 0), v3(3.61, 1.8, 0)}, pts...)...)
		for _, y := range []float64{0.9, 4.1} {
			m.Face(hexc(0x3a3428), v3(3.61, y-0.2, 0), v3(3.61, y+0.2, 0), v3(3.61, y+0.2, 0.9), v3(3.61, y-0.2, 0.9))
		}
		m.Begin(3)
		m.Box(2.2, 2.2, 2.6, 2.8, 2.8, 2.9, cGold, cGold)
	case "hwangnyong", "fogong":
		m.Begin(0)
		m.Box(1.0, 1.0, 0, 4.0, 4.0, 0.25, cGrey, cGrey)
		m.Begin(1)
		tiers := 9
		curved := true
		wall := cRed.Mix(cWhite, 0.2)
		roof := hexc(0x3a4048)
		if civ.Wonder.Recipe == "fogong" {
			tiers = 5
			wall = hexc(0x8a6a44)
		}
		z := 0.25
		for i := 0; i < tiers; i++ {
			r := 1.3 - float64(i)*0.8/float64(tiers)
			h := 0.45 - float64(i)*0.01
			pagodaTier(m, 2.5, 2.5, z, r, h, wall, roof, curved)
			z += h + h*0.45
		}
		m.Rod(v3(2.5, 2.5, z), v3(2.5, 2.5, z+0.8), 0.04, 0.02, 6, cGold)
	case "tikal":
		m.Begin(1)
		top := steppedPyramid(m, 0.6, 0.6, 4.4, 4.4, 8, 0.38, hexc(0xc8bca0))
		m.Face(hexc(0x9a8a6a), v3(4.41, 2.2, 0), v3(4.41, 2.8, 0), v3(3.1, 2.8, top), v3(3.1, 2.2, top))
		m.Begin(2)
		m.Box(1.9, 1.9, top, 3.1, 3.1, top+0.6, hexc(0xd8ccb0), hexc(0xd8ccb0))
		m.Box(2.1, 2.2, top+0.6, 2.9, 2.8, top+1.4, hexc(0xb8442a).Mix(cWhite, 0.4), hexc(0xb8442a))
	case "torre_del_oro":
		wplatform(m, cSand, 0.1)
		m.Begin(1)
		m.Prism(2.5, 2.5, 0.1, 1.8, 1.2, 12, hexc(0xd8b878))
		m.Crenel(1.4, 1.4, 3.6, 3.6, 1.9, 0.12, hexc(0xd8b878))
		m.Begin(2)
		m.Prism(2.5, 2.5, 1.9, 0.9, 0.65, 12, hexc(0xe0c890))
		m.Begin(3)
		m.Prism(2.5, 2.5, 2.8, 0.4, 0.35, 8, cGold.Mix(cWhite, 0.3))
		m.Dome(2.5, 2.5, 3.2, 0.35, 0.4, 10, cGold)
	case "inca_temple":
		m.Begin(0)
		for i := 0; i < 3; i++ {
			f := float64(i) * 0.4
			m.Box(0.2+f, 0.2+f, float64(i)*0.35, 4.8-f, 4.8-f, float64(i)*0.35+0.35, hexc(0x9c9282), hexc(0x7a8a5a))
		}
		m.Begin(1)
		m.Lathe(2.5, 2.5, 1.05, 1.1, [][2]float64{{0, 1.2}, {1, 1.1}}, 14, hexc(0xa89a84), true)
		for i := 0; i < 6; i++ {
			a := float64(i)/6*math.Pi/2 + 0.2
			m.WinY(2.5+math.Sin(a)*1.1, 2.5+math.Cos(a)*1.1, 1.4, 1.9, 0.15, hexc(0x2a2018), false)
		}
		m.Begin(2)
		m.Cone(2.5, 2.5, 2.15, 1.4, 1.35, 14, hexc(0xc8a456))
	case "humayun":
		m.Begin(0)
		m.Box(0.2, 0.2, 0, 4.8, 4.8, 0.7, hexc(0xb85a3a), hexc(0xc8684a))
		for x := 0.6; x < 4.5; x += 0.6 {
			m.WinY(4.8, x, 0.15, 0.55, 0.3, hexc(0xe8dcc8), true)
			m.WinX(4.8, x, 0.15, 0.55, 0.3, hexc(0xe8dcc8), true)
		}
		m.Begin(1)
		m.Box(1.1, 1.1, 0.7, 3.9, 3.9, 1.8, hexc(0xc06040), hexc(0xc06040))
		m.WinY(3.9, 2.5, 0.8, 1.6, 0.8, hexc(0xf0ece0), true)
		m.WinX(3.9, 2.5, 0.8, 1.6, 0.8, hexc(0xf0ece0), true)
		m.Begin(2)
		m.Cylinder(2.5, 2.5, 1.8, 0.4, 0.9, 20, cMarble)
		m.Lathe(2.5, 2.5, 2.2, 1.3, [][2]float64{{0, 0.9}, {0.2, 1.0}, {0.55, 0.85}, {0.85, 0.4}, {1, 0.05}}, 20, cMarble, false)
		for _, p := range [][2]float64{{1.4, 1.4}, {3.6, 1.4}, {3.6, 3.6}, {1.4, 3.6}} {
			chhatri(m, st, p[0], p[1], 1.8, 0.3)
		}
	case "genoa":
		wplatform(m, cGrey, 0.1)
		w := hexc(0xe8e4dc)
		gothicNave(m, 0.9, 1.7, 4.1, 3.3, 1.5, w, cLead)
		m.Begin(3)
		for z := 0.1; z < 1.5; z += 0.2 {
			m.Face(hexc(0x2a2a2a), v3(4.11, 1.7, z), v3(4.11, 3.3, z), v3(4.11, 3.3, z+0.09), v3(4.11, 1.7, z+0.09))
		}
		m.Box(3.6, 3.3, 0, 4.3, 4.0, 2.7, w, w)
		for z := 0.1; z < 2.7; z += 0.2 {
			m.Face(hexc(0x2a2a2a), v3(4.31, 3.3, z), v3(4.31, 4.0, z), v3(4.31, 4.0, z+0.09), v3(4.31, 3.3, z+0.09))
		}
		m.Pyramid(3.55, 3.25, 4.35, 4.05, 2.7, 0.6, cLead)
	case "corvin":
		wplatform(m, hexc(0x8a8070), 0.15)
		w := hexc(0xd8ccb0)
		m.Begin(1)
		m.Box(0.8, 1.0, 0, 4.2, 3.8, 1.6, w, w)
		m.GableX(0.8, 1.0, 4.2, 3.8, 1.6, 0.9, 0.05, cRed, w)
		m.Begin(3)
		for i, p := range [][2]float64{{0.8, 1.0}, {4.2, 1.0}, {4.2, 3.8}, {0.8, 3.8}, {2.5, 4.2}} {
			r := 0.32
			h := 2.4 + float64(i%2)*0.5
			m.Cylinder(p[0], p[1], 0, h, r, 12, w)
			m.Cone(p[0], p[1], h, 1.0, r*1.15, 12, cRed)
		}
	case "kizhi":
		m.Begin(0)
		m.Box(1.0, 1.0, 0, 4.0, 4.0, 0.2, hexc(0x8a7a60), hexc(0x8a7a60))
		wd := hexc(0x7a5a38)
		m.Begin(1)
		m.Prism(2.5, 2.5, 0.2, 1.2, 1.3, 8, wd)
		m.Begin(2)
		m.Prism(2.5, 2.5, 1.4, 0.8, 0.9, 8, wd)
		m.Prism(2.5, 2.5, 2.2, 0.6, 0.55, 8, wd)
		m.Begin(3)
		dome := hexc(0xb8c0c8)
		for _, p := range [][3]float64{{2.5, 2.5, 2.8}, {1.7, 2.5, 2.0}, {3.3, 2.5, 2.0}, {2.5, 1.7, 2.0}, {2.5, 3.3, 2.0}, {1.6, 1.6, 1.4}, {3.4, 3.4, 1.4}, {1.6, 3.4, 1.4}, {3.4, 1.6, 1.4}} {
			r := 0.2
			if p[2] > 2.5 {
				r = 0.32
			}
			m.Cylinder(p[0], p[1], p[2], r*1.2, r*0.6, 8, wd)
			m.Onion(p[0], p[1], p[2]+r*1.2, r, r*2.0, 10, dome)
		}
	case "hassan_tower":
		wplatform(m, cSand, 0.08)
		w := hexc(0xc89a68)
		m.Begin(1)
		m.Box(1.6, 1.6, 0.08, 3.4, 3.4, 3.6, w, w)
		for z := 0.6; z < 3.4; z += 0.8 {
			m.WinY(3.4, 2.5, z, z+0.5, 0.35, hexc(0x5a4028), true)
			m.WinX(3.4, 2.5, z, z+0.5, 0.35, hexc(0x5a4028), true)
		}
		m.Crenel(1.6, 1.6, 3.4, 3.4, 3.6, 0.15, w)
		m.Begin(2)
		for x := 0.4; x < 4.7; x += 0.7 {
			m.Rod(v3(x, 4.5, 0), v3(x, 4.5, 0.8), 0.08, 0.08, 6, w.Scale(0.9))
			m.Rod(v3(4.5, x, 0), v3(4.5, x, 0.8), 0.08, 0.08, 6, w.Scale(0.9))
		}
	case "rock_church":
		m.Begin(0)
		m.Box(0.2, 0.2, 0, 4.8, 4.8, 0.05, hexc(0x8a5a3a), hexc(0x8a5a3a))
		m.Face(hexc(0x3a2a1a), v3(0.8, 0.8, 0.06), v3(4.2, 0.8, 0.06), v3(4.2, 4.2, 0.06), v3(0.8, 4.2, 0.06))
		m.Begin(1)
		c := hexc(0xa8684a)
		m.Box(1.4, 1.2, 0, 3.6, 3.8, 1.1, c, c)
		for x := 1.6; x < 3.5; x += 0.4 {
			m.WinY(3.8, x, 0.3, 0.8, 0.14, hexc(0x2a1a10), true)
		}
		m.Begin(2)
		m.Box(1.3, 1.1, 1.1, 3.7, 3.9, 1.25, c.Scale(1.05), c.Scale(1.05))
	case "sankore":
		wplatform(m, cMud, 0.1)
		m.Begin(1)
		m.Box(0.8, 0.8, 0.1, 4.2, 4.2, 1.0, cMud, cMud)
		m.Begin(2)
		m.Lathe(2.5, 2.5, 1.0, 2.2, [][2]float64{{0, 1.0}, {0.75, 0.55}, {1, 0.2}}, 4, cMud.Scale(1.05), true)
		for z := 1.3; z < 3.0; z += 0.35 {
			r := 1.0 - (z-1.0)/2.2*0.75
			for _, d := range [][2]float64{{0.7, 0.7}, {0.7, -0.7}, {-0.7, 0.7}} {
				p := v3(2.5+d[0]*r, 2.5+d[1]*r, z)
				m.Rod(p, p.Add(v3(d[0]*0.35, d[1]*0.35, 0)), 0.025, 0.025, 4, cWoodD)
			}
		}
	case "belem":
		m.Begin(0)
		m.Box(0.4, 0.4, 0, 4.6, 4.6, 0.8, hexc(0xe8dcc0), hexc(0xe8dcc0))
		m.Crenel(0.4, 0.4, 4.6, 4.6, 0.8, 0.12, hexc(0xe8dcc0))
		m.Begin(1)
		m.Box(1.6, 1.6, 0.8, 3.4, 3.4, 2.8, hexc(0xeee4cc), hexc(0xeee4cc))
		m.Crenel(1.6, 1.6, 3.4, 3.4, 2.8, 0.1, hexc(0xeee4cc))
		m.WinY(3.4, 2.5, 1.5, 2.2, 0.5, hexc(0x3a3020), true)
		m.WinX(3.4, 2.5, 1.5, 2.2, 0.5, hexc(0x3a3020), true)
		m.Begin(2)
		for _, p := range [][2]float64{{1.6, 1.6}, {3.4, 1.6}, {3.4, 3.4}, {1.6, 3.4}} {
			m.Cylinder(p[0], p[1], 2.8, 0.3, 0.12, 8, cWhite)
			m.Dome(p[0], p[1], 3.1, 0.13, 0.18, 8, cWhite)
		}
	case "shwezigon":
		m.Begin(0)
		steppedPyramid(m, 0.4, 0.4, 4.6, 4.6, 3, 0.3, hexc(0xe8dcc0))
		m.Begin(1)
		stupa(m, 2.5, 2.5, 0.9, 1.4, 3.0, cGold, cGold)
	case "angkor":
		m.Begin(0)
		steppedPyramid(m, 0.2, 0.2, 4.8, 4.8, 3, 0.35, hexc(0xa89878))
		m.Begin(1)
		for _, p := range [][3]float64{{1.2, 1.2, 0.6}, {3.8, 1.2, 0.6}, {3.8, 3.8, 0.6}, {1.2, 3.8, 0.6}, {2.5, 2.5, 1.0}} {
			h := 1.6 + p[2]
			m.Begin(2)
			m.Lathe(p[0], p[1], 1.05, h, [][2]float64{{0, 0.42 * p[2] / 0.6 * 0.8}, {0.3, 0.4 * p[2] / 0.6 * 0.8}, {0.55, 0.32 * p[2] / 0.6 * 0.8}, {0.8, 0.2 * p[2] / 0.6 * 0.8}, {1, 0.02}}, 8, hexc(0x9a8a6a), false)
		}
	case "kalasan":
		m.Begin(0)
		m.Box(0.6, 0.6, 0, 4.4, 4.4, 0.4, hexc(0x9a9488), hexc(0x9a9488))
		m.Begin(1)
		m.Box(1.4, 1.4, 0.4, 3.6, 3.6, 1.6, hexc(0xa8a094), hexc(0xa8a094))
		m.Box(1.1, 2.1, 0.4, 3.9, 2.9, 1.3, hexc(0xa8a094), hexc(0xa8a094))
		m.Box(2.1, 1.1, 0.4, 2.9, 3.9, 1.3, hexc(0xa8a094), hexc(0xa8a094))
		m.Begin(2)
		steppedPyramid(m, 1.5, 1.5, 3.5, 3.5, 3, 0.25, hexc(0xa8a094))
		m.Transform(func(p V3) V3 { return p })
		m.Begin(3)
		stupa(m, 2.5, 2.5, 1.6+0.75, 0.55, 1.1, hexc(0xa8a094), hexc(0xa8a094))
	case "but_thap":
		wplatform(m, hexc(0x9a9488), 0.15)
		m.Begin(1)
		m.Box(0.6, 1.4, 0.15, 3.0, 3.6, 0.8, hexc(0xd8ccb0), hexc(0xd8ccb0))
		m.CurvedHip(0.6, 1.4, 3.0, 3.6, 0.8, 0.6, 0.15, hexc(0x8a4a2a))
		m.Begin(2)
		z := 0.15
		for i := 0; i < 5; i++ {
			r := 0.5 - float64(i)*0.06
			m.Prism(3.8, 2.5, z, 0.4, r, 8, hexc(0xb8b0a0))
			m.Lathe(3.8, 2.5, z+0.4, 0.08, [][2]float64{{0, r * 1.3}, {1, r * 1.1}}, 8, hexc(0x9a9488), true)
			z += 0.48
		}
		m.Sphere(3.8, 2.5, z+0.1, 0.12, 8, hexc(0xb8b0a0))
	case "round_church":
		wplatform(m, cGrey, 0.1)
		w := hexc(0xd8b888)
		m.Begin(1)
		m.Cylinder(2.5, 2.5, 0.1, 1.2, 1.4, 20, w)
		for i := 0; i < 12; i++ {
			a := float64(i) / 12 * 2 * math.Pi
			if math.Cos(a)+math.Sin(a) > -0.2 {
				x, y := 2.5+math.Cos(a)*1.45, 2.5+math.Sin(a)*1.45
				m.Rod(v3(x, y, 0.1), v3(x, y, 1.0), 0.06, 0.06, 6, w.Scale(1.08))
			}
		}
		m.Begin(2)
		m.Cylinder(2.5, 2.5, 1.3, 0.6, 0.85, 16, w)
		m.Dome(2.5, 2.5, 1.9, 0.85, 0.75, 16, cTerra)
		m.Rod(v3(2.5, 2.5, 2.65), v3(2.5, 2.5, 3.0), 0.02, 0.02, 4, cGold)
	case "sarkel":
		m.Begin(0)
		m.Box(0.2, 0.2, 0, 4.8, 4.8, 0.08, cBrick, cBrick)
		m.Begin(1)
		t := 0.35
		for _, b := range [][4]float64{{0.4, 0.4, 4.6, 0.4 + t}, {0.4, 4.6 - t, 4.6, 4.6}, {0.4, 0.4, 0.4 + t, 4.6}, {4.6 - t, 0.4, 4.6, 4.6}} {
			m.Box(b[0], b[1], 0, b[2], b[3], 1.3, cBrick, cBrick)
		}
		m.Crenel(0.4, 0.4, 4.6, 4.6, 1.3, 0.12, cBrick)
		m.Begin(2)
		for _, p := range [][2]float64{{0.6, 0.6}, {4.4, 0.6}, {4.4, 4.4}, {0.6, 4.4}} {
			m.Box(p[0]-0.35, p[1]-0.35, 0, p[0]+0.35, p[1]+0.35, 1.9, cBrick, cBrick)
			m.Crenel(p[0]-0.35, p[1]-0.35, p[0]+0.35, p[1]+0.35, 1.9, 0.09, cBrick)
		}
		m.Box(1.8, 1.8, 0, 3.2, 3.2, 2.4, cBrick.Scale(1.05), cBrick.Scale(1.05))
		m.Crenel(1.8, 1.8, 3.2, 3.2, 2.4, 0.1, cBrick)
	case "trakai":
		m.Begin(0)
		m.Box(0.1, 0.1, 0, 4.9, 4.9, 0.05, hexc(0x3a6a9a), hexc(0x3a6a9a))
		m.Begin(1)
		m.Box(0.6, 0.6, 0, 4.4, 4.4, 1.2, cBrick, cBrick)
		m.Begin(2)
		m.Box(1.4, 1.4, 1.2, 3.6, 3.6, 2.2, cBrick, cBrick)
		m.GableX(1.4, 1.4, 3.6, 3.6, 2.2, 0.9, 0.05, cTerra, cBrick)
		m.Begin(3)
		m.Box(3.2, 3.2, 0, 4.2, 4.2, 3.4, cBrick, cBrick)
		m.Pyramid(3.15, 3.15, 4.25, 4.25, 3.4, 0.9, cTerra)
		for _, p := range [][2]float64{{0.6, 0.6}, {4.4, 0.6}, {0.6, 4.4}} {
			m.Cylinder(p[0], p[1], 0, 1.6, 0.3, 12, cBrick)
			m.Cone(p[0], p[1], 1.6, 0.6, 0.34, 12, cTerra)
		}
	case "observatory":
		wplatform(m, cSand, 0.1)
		m.Begin(1)
		m.Cylinder(2.5, 2.5, 0.1, 1.5, 1.9, 24, hexc(0xd8c49a))
		for i := 0; i < 24; i += 2 {
			a := float64(i) / 24 * 2 * math.Pi
			if math.Cos(a)+math.Sin(a) > -0.3 {
				x, y := 2.5+math.Cos(a)*1.91, 2.5+math.Sin(a)*1.91
				m.Face(cTeal, v3(x, y, 0.4), v3(x, y, 1.4), v3(x+0.02, y+0.02, 1.4), v3(x+0.02, y+0.02, 0.4))
			}
		}
		m.Begin(2)
		m.Lathe(2.5, 2.5, 1.6, 0.5, [][2]float64{{0, 1.6}, {1, 1.5}}, 24, cTeal, true)
		m.Box(2.4, 0.4, 0.1, 2.6, 2.5, 1.9, hexc(0xd8c49a), hexc(0xd8c49a))
	case "town_hall":
		wplatform(m, cGrey, 0.1)
		w := hexc(0xd8ccb0)
		m.Begin(1)
		m.Box(0.6, 1.4, 0, 4.4, 3.4, 1.6, w, w)
		for x := 0.9; x < 4.3; x += 0.38 {
			m.WinY(3.4, x, 0.3, 0.7, 0.14, hexc(0x2a2a3a), true)
			m.WinY(3.4, x, 0.95, 1.35, 0.14, hexc(0x2a2a3a), true)
		}
		m.Begin(2)
		m.GableX(0.6, 1.4, 4.4, 3.4, 1.6, 1.0, 0.05, cLead, w)
		m.Begin(3)
		m.Box(2.2, 2.9, 0, 2.9, 3.6, 2.8, w, w)
		m.Prism(2.55, 3.25, 2.8, 0.9, 0.3, 8, w)
		m.Prism(2.55, 3.25, 3.7, 0.6, 0.2, 8, w)
		m.Cone(2.55, 3.25, 4.3, 0.9, 0.18, 8, cLead)
	case "powder_tower":
		wplatform(m, cGrey, 0.1)
		w := hexc(0x5a5650)
		m.Begin(1)
		m.Box(1.6, 1.6, 0.1, 3.4, 3.4, 2.8, w, w)
		m.WinX(3.4, 2.5, 0.1, 1.1, 0.8, hexc(0x1a1a1a), true)
		m.Begin(2)
		m.Box(1.5, 1.5, 2.8, 3.5, 3.5, 2.95, w.Scale(1.1), w)
		m.Pyramid(1.7, 1.7, 3.3, 3.3, 2.95, 1.2, cLead.Scale(0.8))
		for _, p := range [][2]float64{{1.6, 1.6}, {3.4, 1.6}, {3.4, 3.4}, {1.6, 3.4}} {
			m.Cone(p[0], p[1], 2.95, 0.6, 0.12, 8, w)
		}
	case "wawel":
		wplatform(m, cGrey, 0.15)
		w := hexc(0xd8ccb0)
		gothicNave(m, 0.9, 1.8, 4.1, 3.2, 1.5, w, hexc(0x3a6a4a))
		m.Begin(3)
		m.Box(3.3, 3.2, 0, 4.1, 4.0, 1.4, w, w)
		m.Cylinder(3.7, 3.6, 1.4, 0.3, 0.38, 14, w)
		m.Dome(3.7, 3.6, 1.7, 0.4, 0.45, 14, cGold)
		m.Box(1.0, 1.0, 0, 1.7, 1.7, 2.6, w, w)
		m.Onion(1.35, 1.35, 2.6, 0.38, 0.8, 12, hexc(0x3a6a4a))
	case "mahavihara":
		// 승방이 네모나게 둘러싼 안뜰 가운데 십자형 사원
		m.Begin(0)
		m.Box(0.2, 0.2, 0, 4.8, 4.8, 0.04, cBrick.Scale(0.85), cBrick.Scale(0.9))
		m.Begin(1)
		for _, b := range [][4]float64{{0.2, 0.2, 4.8, 0.62}, {0.2, 4.38, 4.8, 4.8}, {0.2, 0.62, 0.62, 4.38}, {4.38, 0.62, 4.8, 4.38}} {
			m.Box(b[0], b[1], 0, b[2], b[3], 0.5, cBrick, cBrick.Scale(1.04))
		}
		m.SetMat(MatFlat)
		for t := 0.8; t < 4.3; t += 0.28 {
			m.Face(hexc(0x2a1a12), v3(t-0.06, 0.621, 0.05), v3(t+0.06, 0.621, 0.05), v3(t+0.06, 0.621, 0.26), v3(t-0.06, 0.621, 0.26))
			m.Face(hexc(0x2a1a12), v3(0.621, t-0.06, 0.05), v3(0.621, t+0.06, 0.05), v3(0.621, t+0.06, 0.26), v3(0.621, t-0.06, 0.26))
		}
		m.SetMat(wonderMat(civ.Wonder.Recipe))
		m.Begin(1)
		steppedPyramid(m, 0.9, 0.9, 4.1, 4.1, 3, 0.4, cBrick.Scale(1.05))
		m.Box(1.9, 0.6, 0, 3.1, 4.4, 0.9, cBrick, cBrick)
		m.Box(0.6, 1.9, 0, 4.4, 3.1, 0.9, cBrick, cBrick)
		m.Begin(2)
		m.Box(2.0, 2.0, 1.2, 3.0, 3.0, 2.0, cBrick, cBrick)
		stupa(m, 2.5, 2.5, 2.0, 0.5, 0.9, cBrick.Scale(1.1), cGold)
	case "vimana":
		wplatform(m, hexc(0xc8b088), 0.25)
		m.Begin(1)
		w := hexc(0xc8a878)
		m.Box(1.2, 1.2, 0.25, 3.8, 3.8, 1.0, w, w)
		m.Begin(2)
		top := 1.0
		for i := 0; i < 10; i++ {
			f := float64(i) * 0.11
			m.Box(1.3+f, 1.3+f, top, 3.7-f, 3.7-f, top+0.28, w.Scale(1-float64(i%2)*0.06), w)
			top += 0.28
		}
		m.Lathe(2.5, 2.5, top, 0.5, [][2]float64{{0, 0.3}, {0.5, 0.36}, {1, 0}}, 10, w, false)
		m.Rod(v3(2.5, 2.5, top+0.5), v3(2.5, 2.5, top+0.7), 0.03, 0.005, 4, cGold)
	case "shikhara":
		wplatform(m, hexc(0xd8c8a8), 0.3)
		m.Begin(1)
		w := hexc(0xe0d0b0)
		m.Box(0.8, 1.6, 0.3, 2.4, 3.4, 1.0, w, w)
		m.Pyramid(0.8, 1.6, 2.4, 3.4, 1.0, 0.7, w)
		m.Begin(2)
		shikharaTower(m, 3.3, 2.5, 0.3, 1.0, 3.0, w)
	case "roman_temple":
		wplatform(m, cMarble, 0.4)
		m.Begin(1)
		m.Box(1.0, 1.4, 0.4, 4.2, 3.6, 1.6, cMarble, cMarble)
		for y := 1.5; y < 3.6; y += 0.42 {
			m.Rod(v3(4.5, y, 0.4), v3(4.5, y, 1.6), 0.08, 0.07, 8, cWhite)
		}
		for x := 1.2; x < 4.6; x += 0.42 {
			m.Rod(v3(x, 3.8, 0.4), v3(x, 3.8, 1.6), 0.08, 0.07, 8, cWhite)
		}
		m.Begin(2)
		m.Box(0.9, 1.2, 1.6, 4.7, 3.95, 1.75, cWhite, cWhite)
		m.GableX(0.9, 1.2, 4.7, 3.95, 1.75, 0.6, 0.05, cTerra, cWhite)
	case "armenian_church":
		// 즈바르트노츠 대성당(7세기): 분홍 응회암의 3층 원형 성당, 층마다 아치 창
		wplatform(m, hexc(0xa8907a), 0.12)
		w := hexc(0xd6a090)
		z := 0.12
		for i, t := range [][2]float64{{1.95, 1.0}, {1.35, 0.85}, {0.75, 0.75}} {
			m.Begin(1 + i)
			m.Prism(2.5, 2.5, z, t[1], t[0], 32, w.Scale(1-0.03*float64(i)))
			m.SetMat(MatFlat)
			n := 16 - i*4
			for k := 0; k < n; k++ {
				a := (float64(k) + 0.5) / float64(n) * 2 * math.Pi
				if math.Cos(a)+math.Sin(a) < -0.3 {
					continue
				}
				r := t[0] + 0.01
				x, y := 2.5+math.Cos(a)*r, 2.5+math.Sin(a)*r
				dx, dy := -math.Sin(a)*0.09, math.Cos(a)*0.09
				m.Face(hexc(0x3a2a24), v3(x-dx, y-dy, z+t[1]*0.3), v3(x+dx, y+dy, z+t[1]*0.3), v3(x+dx, y+dy, z+t[1]*0.72), v3(x, y, z+t[1]*0.82), v3(x-dx, y-dy, z+t[1]*0.72))
			}
			m.SetMat(MatStone)
			z += t[1]
			if i < 2 {
				m.Lathe(2.5, 2.5, z, 0.12, [][2]float64{{0, t[0] + 0.08}, {1, t[0] * 0.75}}, 32, cGrey.Scale(0.85), true)
				z += 0.12
			}
		}
		m.Cone(2.5, 2.5, z, 0.6, 0.82, 24, cGrey.Scale(0.85))
		m.Rod(v3(2.5, 2.5, z+0.6), v3(2.5, 2.5, z+0.9), 0.02, 0.02, 4, cGold)
	case "georgian_church":
		// 스베티츠호벨리 대성당(1029): 노란 사암의 긴 십자형 돔 성당, 높은 원통 북과 원뿔 지붕, 둘레 성벽과 망루
		wplatform(m, hexc(0x9a9078), 0.08)
		w := hexc(0xd8c48a)
		m.Begin(1)
		wl := hexc(0xb8a888)
		for _, s := range [][4]float64{{0.25, 0.25, 4.75, 0.45}, {0.25, 4.55, 4.75, 4.75}, {0.25, 0.25, 0.45, 4.75}, {4.55, 0.25, 4.75, 4.75}} {
			m.Box(s[0], s[1], 0, s[2], s[3], 0.7, wl, wl)
		}
		m.Crenel(0.25, 0.25, 4.75, 4.75, 0.7, 0.07, wl)
		for _, p := range [][2]float64{{0.35, 0.35}, {4.65, 0.35}, {0.35, 4.65}, {4.65, 4.65}} {
			m.Cylinder(p[0], p[1], 0, 1.0, 0.28, 12, wl.Scale(0.95))
			m.Cone(p[0], p[1], 1.0, 0.35, 0.32, 12, cTerra.Scale(0.8))
		}
		m.Box(2.2, 4.5, 0, 2.8, 4.8, 1.0, wl.Scale(1.05), wl)
		m.Begin(2)
		m.Box(1.0, 2.0, 0, 4.1, 3.0, 1.5, w, w)
		m.Box(2.1, 1.3, 0, 3.0, 3.7, 1.5, w, w)
		m.GableX(1.0, 2.0, 4.1, 3.0, 1.5, 0.45, 0.03, hexc(0x5a6a5a), w)
		m.GableY(2.1, 1.3, 3.0, 3.7, 1.5, 0.45, 0.03, hexc(0x5a6a5a), w)
		m.Begin(3)
		m.Prism(2.55, 2.5, 1.7, 1.45, 0.45, 12, w)
		m.Cone(2.55, 2.5, 3.15, 0.75, 0.52, 12, hexc(0x5a6a5a))
		m.Rod(v3(2.55, 2.5, 3.9), v3(2.55, 2.5, 4.2), 0.02, 0.02, 4, cGold)
	case "pagoda_forest":
		m.Begin(0)
		m.Box(0.2, 0.2, 0, 4.8, 4.8, 0.1, cGrey, cGrey)
		for i, p := range [][2]float64{{1.0, 1.0}, {2.5, 1.0}, {4.0, 1.0}, {1.0, 2.5}, {2.5, 2.5}, {4.0, 2.5}, {1.0, 4.0}, {2.5, 4.0}, {4.0, 4.0}} {
			m.Begin(1 + i%3)
			n := 5 + (i*3)%4
			z := 0.1
			for k := 0; k < n; k++ {
				r := 0.3 - float64(k)*0.02
				m.Prism(p[0], p[1], z, 0.22, r*0.7, 8, hexc(0xb8aea0))
				m.Lathe(p[0], p[1], z+0.22, 0.06, [][2]float64{{0, r}, {1, r * 0.8}}, 8, hexc(0x7a7468), true)
				z += 0.28
			}
			m.Rod(v3(p[0], p[1], z), v3(p[0], p[1], z+0.3), 0.02, 0.005, 4, hexc(0x7a7468))
		}
	case "wuhou":
		wplatform(m, cGrey, 0.15)
		m.Begin(1)
		m.Box(0.3, 0.3, 0, 4.7, 0.5, 0.9, cRed, cRed)
		m.Box(0.3, 0.3, 0, 0.5, 4.7, 0.9, cRed, cRed)
		m.Begin(2)
		x0, hallW := 1.2, 2.6
		m.Box(x0, 1.4, 0.15, x0+hallW, 3.6, 1.2, hexc(0xe8dcc0), hexc(0xe8dcc0))
		for x := x0 + 0.2; x < x0+hallW; x += 0.4 {
			m.Rod(v3(x, 3.62, 0.15), v3(x, 3.62, 1.2), 0.04, 0.04, 6, cRed)
		}
		m.CurvedHip(x0, 1.4, x0+hallW, 3.6, 1.2, 0.9, 0.2, hexc(0x3a4a40))
	case "wei_palace":
		// 업성 동작대(210, 조조): 다져 쌓은 높은 흙 대(두 단)와 계단, 그 위 2층 누각, 지붕 위 청동 참새
		earth := hexc(0xb89a70)
		m.Begin(1)
		m.Box(0.4, 0.6, 0, 4.6, 4.4, 1.1, earth, earth.Scale(1.05))
		m.SetMat(MatFlat)
		for z := 0.18; z < 1.1; z += 0.18 {
			m.Face(earth.Scale(0.85), v3(4.61, 0.6, z), v3(4.61, 4.4, z), v3(4.61, 4.4, z+0.02), v3(4.61, 0.6, z+0.02))
			m.Face(earth.Scale(0.85), v3(0.4, 4.41, z), v3(4.6, 4.41, z), v3(4.6, 4.41, z+0.02), v3(0.4, 4.41, z+0.02))
		}
		m.SetMat(MatCut)
		// 앞 계단
		for i := 0; i < 8; i++ {
			x := 4.6 + 0.3 - float64(i)*0.04
			m.Box(4.6, 2.2, 0, x+0.02, 2.8, 1.1*float64(i+1)/8, cGrey, cGrey.Scale(1.05))
		}
		m.Begin(2)
		m.SetMat(MatMud)
		m.Box(1.2, 1.4, 1.1, 3.8, 3.6, 1.7, earth.Scale(0.95), earth)
		m.SetMat(MatPlaster)
		m.Box(1.6, 1.8, 1.7, 3.4, 3.2, 2.35, hexc(0xe8dcc0), hexc(0xe8dcc0))
		for x := 1.75; x < 3.4; x += 0.3 {
			m.Rod(v3(x, 3.22, 1.7), v3(x, 3.22, 2.35), 0.035, 0.035, 6, cRed)
		}
		m.CurvedHip(1.45, 1.65, 3.55, 3.35, 2.35, 0.55, 0.18, hexc(0x2e3238))
		m.Begin(3)
		m.Box(1.95, 2.15, 2.75, 3.05, 2.85, 3.2, hexc(0xe8dcc0), hexc(0xe8dcc0))
		m.CurvedHip(1.8, 2.0, 3.2, 3.0, 3.2, 0.5, 0.15, hexc(0x2e3238))
		// 청동 참새
		m.SetMat(MatMetal)
		bz := 3.75
		m.Ellipsoid(v3(2.4, 2.5, bz), v3(2.65, 2.5, bz+0.05), 0.07, 8, hexc(0x5a8a6a))
		m.Face(hexc(0x5a8a6a), v3(2.45, 2.5, bz+0.04), v3(2.35, 2.75, bz+0.12), v3(2.6, 2.5, bz+0.05))
		m.Face(hexc(0x5a8a6a), v3(2.45, 2.5, bz+0.04), v3(2.35, 2.25, bz+0.12), v3(2.6, 2.5, bz+0.05))
		m.Rod(v3(2.5, 2.5, bz-0.35), v3(2.5, 2.5, bz-0.04), 0.02, 0.02, 4, hexc(0x5a8a6a))
	case "wu_tower":
		wplatform(m, cGrey, 0.2)
		m.Begin(1)
		z := 0.2
		for i := 0; i < 5; i++ {
			r := 1.2 - float64(i)*0.15
			pagodaTier(m, 2.5, 2.5, z, r, 0.55, cRed.Mix(cWhite, 0.15), cGold.Mix(hexc(0x8a6a2a), 0.4), true)
			z += 0.8
		}
		m.Sphere(2.5, 2.5, z+0.15, 0.15, 8, cGold)
	case "chemamull":
		m.Begin(0)
		m.Lathe(2.5, 2.5, 0, 0.9, [][2]float64{{0, 2.4}, {0.5, 1.8}, {1, 0.6}}, 16, hexc(0x6a8a3a), true)
		m.Begin(1)
		for i, p := range [][2]float64{{2.5, 2.5}, {2.0, 2.2}, {3.0, 2.2}, {2.2, 3.0}, {2.8, 2.9}} {
			z := 0.9
			if i > 0 {
				z = 0.75
			}
			m.Begin(1 + i%2)
			m.Rod(v3(p[0], p[1], z), v3(p[0], p[1], z+1.3), 0.12, 0.1, 8, hexc(0x5a3a22))
			m.Sphere(p[0], p[1], z+1.4, 0.13, 8, hexc(0x5a3a22))
			m.Face(hexc(0x2a1a10), v3(p[0]+0.11, p[1]+0.03, z+1.0), v3(p[0]+0.13, p[1]+0.03, z+1.0), v3(p[0]+0.13, p[1]-0.03, z+1.15), v3(p[0]+0.11, p[1]-0.03, z+1.15))
		}
	case "sogamoso":
		m.Begin(0)
		m.Cylinder(2.5, 2.5, 0, 0.2, 2.3, 20, hexc(0x9a8a6a))
		m.Begin(1)
		for i := 0; i < 16; i++ {
			a := float64(i) / 16 * 2 * math.Pi
			m.Rod(v3(2.5+math.Cos(a)*1.6, 2.5+math.Sin(a)*1.6, 0.2), v3(2.5+math.Cos(a)*1.6, 2.5+math.Sin(a)*1.6, 1.3), 0.07, 0.07, 6, hexc(0x6a4a2a))
		}
		m.Cylinder(2.5, 2.5, 0.2, 1.1, 1.5, 20, hexc(0xd8c8a0))
		m.Begin(2)
		m.Cone(2.5, 2.5, 1.25, 2.4, 1.9, 20, hexc(0xc8a456))
		m.Sphere(2.5, 2.5, 3.7, 0.12, 8, cGold)
	case "iguazu", "tupinamba60":
		m.Begin(0)
		m.Box(0.2, 0.2, 0, 4.8, 4.8, 0.05, hexc(0x3a7aa8), hexc(0x3a7aa8))
		m.Begin(1)
		m.Box(0.2, 0.2, 0.05, 4.8, 2.0, 1.4, hexc(0x5a6a3a), hexc(0x3a7a3a))
		m.Box(0.2, 0.2, 0.05, 2.0, 4.8, 1.4, hexc(0x5a6a3a), hexc(0x3a7a3a))
		m.Begin(2)
		for i := 0; i < 8; i++ {
			x := 2.1 + float64(i)*0.32
			m.Glow(hexc(0xe0f0ff), v3(x, 2.02, 0.05), v3(x+0.25, 2.02, 0.05), v3(x+0.25, 2.02, 1.38), v3(x, 2.02, 1.38))
			m.Glow(hexc(0xe0f0ff), v3(2.02, x, 0.05), v3(2.02, x+0.25, 0.05), v3(2.02, x+0.25, 1.38), v3(2.02, x, 1.38))
		}
		m.Begin(3)
		for _, p := range [][2]float64{{0.7, 0.7}, {1.5, 0.6}, {0.6, 1.5}, {1.3, 1.4}} {
			m.Rod(v3(p[0], p[1], 1.4), v3(p[0], p[1], 2.0), 0.05, 0.04, 5, cWoodD)
			m.Sphere(p[0], p[1], 2.1, 0.3, 8, cGreen)
		}
	case "ash_tree":
		m.Begin(0)
		m.Lathe(2.5, 2.5, 0, 0.3, [][2]float64{{0, 2.2}, {1, 1.8}}, 16, hexc(0x5a7a3a), true)
		m.Begin(1)
		m.Rod(v3(2.5, 2.5, 0.3), v3(2.5, 2.5, 2.4), 0.3, 0.2, 10, hexc(0x5a4632))
		for _, d := range [][3]float64{{0.8, 0.3, 2.2}, {-0.6, 0.6, 2.4}, {0.2, -0.8, 2.3}} {
			m.Rod(v3(2.5, 2.5, 1.8), v3(2.5+d[0], 2.5+d[1], d[2]+0.4), 0.1, 0.06, 6, hexc(0x5a4632))
		}
		m.Begin(2)
		for _, s := range [][4]float64{{2.5, 2.5, 3.0, 1.1}, {3.3, 2.8, 2.8, 0.7}, {1.9, 3.1, 2.9, 0.75}, {2.7, 1.7, 2.8, 0.7}} {
			m.Sphere(s[0], s[1], s[2], s[3], 10, hexc(0x3a6a2a))
		}
		m.Begin(3)
		for i := 0; i < 6; i++ {
			a := float64(i) / 6 * 2 * math.Pi
			x, y := 2.5+math.Cos(a)*1.7, 2.5+math.Sin(a)*1.7
			m.Box(x-0.1, y-0.06, 0.2, x+0.1, y+0.06, 0.8, hexc(0x8a8a82), hexc(0x9a9a92))
		}
	case "saxon_tower":
		wplatform(m, cGrey, 0.1)
		w := hexc(0xd8ccb0)
		m.Begin(1)
		m.Box(0.8, 1.8, 0, 2.6, 3.2, 1.2, w, w)
		m.GableX(0.8, 1.8, 2.6, 3.2, 1.2, 0.7, 0.05, cLead, w)
		m.Begin(2)
		m.Box(2.8, 1.8, 0, 4.2, 3.2, 3.2, w, w)
		for z := 0.2; z < 3.1; z += 0.5 {
			m.Face(hexc(0x8a7a5a), v3(4.21, 1.9, z), v3(4.21, 3.1, z), v3(4.21, 3.1, z+0.06), v3(4.21, 1.9, z+0.06))
			for _, y := range []float64{2.1, 2.5, 2.9} {
				m.Face(hexc(0x8a7a5a), v3(4.21, y, z), v3(4.21, y+0.05, z), v3(4.21, y+0.05, z+0.45), v3(4.21, y, z+0.45))
			}
		}
		m.Crenel(2.8, 1.8, 4.2, 3.2, 3.2, 0.1, w)
	case "ship_mound":
		m.Begin(0)
		m.Lathe(2.5, 2.5, 0, 1.0, [][2]float64{{0, 2.3}, {0.6, 1.6}, {1, 0.5}}, 18, hexc(0x5a7a3a), true)
		m.Begin(1)
		sm := NewMesh()
		shipMesh(sm, "galley", styles["nordic"], pc, 0, 0)
		sm.Transform(func(p V3) V3 { return p.Mul(2.4).Add(v3(2.5, 2.5, 0.95)) })
		m.Append(sm)
		m.Begin(3)
		for i := 0; i < 5; i++ {
			a := float64(i) / 5 * 2 * math.Pi
			x, y := 2.5+math.Cos(a)*2.1, 2.5+math.Sin(a)*2.1
			m.Box(x-0.08, y-0.05, 0.1, x+0.08, y+0.05, 0.7, hexc(0x8a8a82), hexc(0x9a9a92))
		}
	default:
		if !ancientWonder(m, civ, pc) {
			wplatform(m, st.Stone, 0.2)
			hall(m, st, 3, 1, 1, 4, 4, 1.6, true)
		}
	}
	m.Begin(5)
	m.Flag(4.7, 4.7, 0, 1.4, pc)
	retexByColor(m)
}

// retexByColor는 지붕·돔 색을 보고 알맞은 재질로 바꾼다.
func retexByColor(m *Mesh) {
	roofs := map[RGB]Mat{cLead: MatSlate, cTerra: MatTile, cGold: MatMetal, cBlueT: MatTile, hexc(0x3a4048): MatTile,
		hexc(0x3a4a40): MatTile, hexc(0x3a6a4a): MatSlate, cTeal: MatTile, cDark: MatSlate, cGreen: MatLeaf, hexc(0x3a6a2a): MatLeaf,
		hexc(0x5a7a3a): MatLeaf, hexc(0x6a8a3a): MatLeaf, hexc(0x5a3a22): MatBark, hexc(0x5a4632): MatBark, cWoodD: MatPlank, hexc(0xc8a456): MatThatch}
	for _, p := range m.Parts {
		for i := range p.F {
			if t, ok := roofs[p.F[i].C]; ok {
				p.F[i].M = t
			} else if t, ok := roofs[p.F[i].C.Scale(1/0.98)]; ok {
				p.F[i].M = t
			}
		}
	}
}

// 대기념물별 주 재질
func wonderMat(r string) Mat {
	if m, ok := ancientWonderMat(r); ok {
		return m
	}
	switch r {
	case "temple_heaven", "great_hall", "wuhou", "wei_palace", "wu_tower", "hwangnyong", "fogong", "humayun", "ottoman_mosque", "dome_minarets", "town_hall", "genoa", "corvin", "belem":
		return MatCut
	case "stave_church", "kizhi":
		return MatPlank
	case "golden_tent":
		return MatCloth
	case "sarkel", "trakai", "mahavihara":
		return MatBrick
	case "sankore", "rock_church", "samarra":
		return MatMud
	case "roman_temple", "theodoric":
		return MatMarble
	case "sogamoso":
		return MatThatch
	case "tupinamba60":
		return MatLog
	case "chemamull", "ash_tree", "iguazu", "ship_mound":
		return MatRock
	}
	return MatStone
}
