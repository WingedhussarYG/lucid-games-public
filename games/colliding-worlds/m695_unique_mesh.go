package main

import "math"

func uniqueBldMesh(m *Mesh, k BKind, civ *CivData, st *ArtStyle, age int, pc RGB) bool {
	switch k {
	case BFeitoria:
		feitoriaMesh(m, st, age, pc)
		return true
	case BCaravanserai:
		caravanseraiMesh(m, st, age, pc)
		return true
	case BKrepost:
		krepostMesh(m, st, age, pc)
		return true
	}
	switch civVariant(civ, k) {
	case bDonjon:
		donjonMesh(m, st, age, pc)
	case bFolwark:
		folwarkMesh(m, st, age, pc)
	case bSettlement:
		settlementMesh(m, st, civ, age, pc)
	case bFortChurch:
		fortChurchMesh(m, st, civ, age, pc)
	case bHarbor:
		dockMesh(m, st, civ, age, pc)
		harborTower(m, st, age, pc)
	default:
		return false
	}
	return true
}

func feitoriaMesh(m *Mesh, st *ArtStyle, age int, pc RGB) {
	white := hexc(0xeee6d6)
	trim := hexc(0xc8b48a)
	tile := hexc(0xb0522c)
	dark := hexc(0x2a2018)
	m.Begin(0)
	m.SetMat(MatCut)
	m.Box(0.1, 0.1, 0, 3.9, 3.9, 0.06, hexc(0xb8ab90), hexc(0xc8bca0))

	m.Begin(1)
	m.SetMat(MatPlaster)
	m.Box(0.15, 0.15, 0, 3.85, 0.27, 0.3, white, trim)
	m.Box(0.15, 0.15, 0, 0.27, 3.85, 0.3, white, trim)

	m.Box(0.35, 0.35, 0, 3.0, 1.55, 1.0, white, white)
	m.SetMat(MatCut)
	m.Box(0.33, 0.33, 0.95, 3.02, 1.57, 1.02, trim, trim)
	m.SetMat(MatFlat)
	for _, x := range []float64{0.8, 1.4, 2.0, 2.6} {
		m.WinY(1.55, x, 0.55, 0.8, 0.14, dark, false)
	}
	m.Begin(2)
	m.SetMat(MatTile)
	m.Hip(0.35, 0.35, 3.0, 1.55, 1.02, 0.55, 0.08, 0.6, tile)

	m.Begin(1)
	m.SetMat(MatPlaster)
	m.Box(0.35, 1.55, 0.62, 3.0, 2.05, 0.72, white, white)
	for i := 0; i < 6; i++ {
		x := 0.45 + float64(i)*0.5
		m.Box(x-0.05, 1.95, 0, x+0.05, 2.05, 0.62, white, white)
	}
	m.SetMat(MatFlat)
	for i := 0; i < 5; i++ {
		x := 0.7 + float64(i)*0.5
		m.WinY(2.05, x, 0.0, 0.58, 0.4, hexc(0x4a3a2a), true)
	}
	m.Begin(2)
	m.SetMat(MatTile)
	m.Face(tile, v3(0.3, 1.55, 1.0), v3(3.05, 1.55, 1.0), v3(3.05, 2.12, 0.7), v3(0.3, 2.12, 0.7))

	m.Begin(1)
	m.SetMat(MatPlaster)
	m.Box(3.1, 2.3, 0, 3.75, 3.6, 0.85, white, white)
	m.Box(3.75, 2.75, 0.7, 3.8, 3.15, 1.45, white, white)
	m.SetMat(MatFlat)
	m.WinX(3.8, 2.95, 1.05, 1.32, 0.16, dark, true)
	m.Sphere(3.82, 2.95, 1.15, 0.05, 6, hexc(0xb08a3a))
	m.WinX(3.75, 2.95, 0, 0.5, 0.26, hexc(0x5a3a22), true)
	m.Rod(v3(3.78, 2.95, 1.45), v3(3.78, 2.95, 1.68), 0.012, 0.012, 4, dark)
	m.Rod(v3(3.78, 2.88, 1.6), v3(3.78, 3.02, 1.6), 0.012, 0.012, 4, dark)
	m.Begin(2)
	m.SetMat(MatTile)
	m.GableX(3.1, 2.3, 3.75, 3.6, 0.85, 0.35, 0.05, tile, white)

	m.Begin(1)
	m.SetMat(MatCut)
	m.Box(1.0, 3.0, 0, 1.3, 3.3, 0.12, trim, trim)
	m.Rod(v3(1.15, 3.15, 0.12), v3(1.15, 3.15, 0.9), 0.05, 0.045, 8, hexc(0xd8ccb0))
	m.Box(1.08, 3.08, 0.9, 1.22, 3.22, 1.0, hexc(0xd8ccb0), hexc(0xd8ccb0))
	m.Rod(v3(1.15, 3.15, 1.0), v3(1.15, 3.15, 1.18), 0.015, 0.015, 4, hexc(0xb83a2a))
	m.Rod(v3(1.15, 3.07, 1.11), v3(1.15, 3.23, 1.11), 0.015, 0.015, 4, hexc(0xb83a2a))

	for _, p := range [][2]float64{{1.9, 2.7}, {2.15, 2.75}, {2.0, 3.0}} {
		crate(m, p[0], p[1], 0.18, st)
	}
	barrel(m, 2.5, 2.6, st)
	barrel(m, 2.6, 2.85, st)
	sack(m, 1.6, 2.5, hexc(0xd0b070))
	sack(m, 2.7, 3.3, hexc(0x8a6a3a))
	m.Flag(0.45, 0.45, 1.0, 1.0, pc)
}

func caravanseraiMesh(m *Mesh, st *ArtStyle, age int, pc RGB) {
	wall := hexc(0xd2b48a)
	if st.Stone != (RGB{}) {
		wall = wall.Mix(st.Stone, 0.25)
	}
	tileC := hexc(0x2a7aa8)
	dark := hexc(0x2a1e16)
	m.Begin(0)
	m.SetMat(MatMud)
	m.Box(0.1, 0.1, 0, 2.9, 2.9, 0.05, wall.Scale(0.85), hexc(0xc8b088))
	m.Begin(1)
	m.SetMat(MatBrick)
	t, h := 0.3, 0.75
	m.Box(0.2, 0.2, 0, 2.8, 0.2+t, h, wall, wall)
	m.Box(0.2, 0.2, 0, 0.2+t, 2.8, h, wall, wall)
	m.Box(0.2, 2.8-t, 0, 2.8, 2.8, h, wall, wall)
	m.Box(2.8-t, 0.2, 0, 2.8, 2.8, h, wall, wall)

	m.SetMat(MatFlat)
	for _, y := range []float64{0.75, 1.2, 1.8, 2.25} {
		m.WinX(2.8, y, 0.25, 0.55, 0.16, dark, true)
	}
	for _, x := range []float64{0.75, 1.2, 1.8, 2.25} {
		m.WinY(2.8, x, 0.25, 0.55, 0.16, dark, true)
	}

	m.SetMat(MatBrick)
	for _, p := range [][2]float64{{0.3, 0.3}, {2.7, 0.3}, {0.3, 2.7}, {2.7, 2.7}} {
		m.Cylinder(p[0], p[1], 0, h+0.18, 0.2, 10, wall.Scale(0.95))
		m.Dome(p[0], p[1], h+0.18, 0.2, 0.12, 10, wall)
	}

	m.Box(2.55, 1.1, 0, 2.95, 1.9, 1.35, wall, wall)
	m.SetMat(MatFlat)
	m.WinX(2.95, 1.5, 0, 1.05, 0.5, hexc(0x3a2a1e), true)
	m.Face(tileC, v3(2.962, 1.12, 1.12), v3(2.962, 1.88, 1.12), v3(2.962, 1.88, 1.3), v3(2.962, 1.12, 1.3))
	for _, y := range []float64{1.17, 1.83} {
		m.Face(tileC, v3(2.962, y-0.04, 0.1), v3(2.962, y+0.04, 0.1), v3(2.962, y+0.04, 1.1), v3(2.962, y-0.04, 1.1))
	}
	m.Begin(2)
	m.SetMat(MatTile)
	m.Cylinder(2.35, 1.5, 0.75, 0.15, 0.3, 12, wall)
	m.Dome(2.35, 1.5, 0.9, 0.3, 0.32, 12, tileC)

	m.Begin(1)
	m.SetMat(MatCut)
	m.Cylinder(1.4, 1.4, 0.05, 0.12, 0.16, 10, hexc(0xb8a888))
	m.SetMat(MatFlat)
	m.Cylinder(1.4, 1.4, 0.16, 0.012, 0.12, 10, hexc(0x3a6a8a))
	for _, p := range [][2]float64{{0.8, 0.9}, {0.95, 2.0}, {1.9, 0.85}} {
		sack(m, p[0], p[1], hexc(0xc89a5a))
	}
	crate(m, 2.0, 2.1, 0.16, st)
	m.Flag(0.3, 0.3, h+0.3, 0.8, pc)
}

func krepostMesh(m *Mesh, st *ArtStyle, age int, pc RGB) {
	stone := st.Stone.Mix(hexc(0xb8ad98), 0.4)
	roof := hexc(0x5a3a26)
	dark := hexc(0x221a14)
	m.Begin(0)
	m.SetMat(MatStone)
	m.Box(0.05, 0.05, 0, 2.95, 2.95, 0.06, stone.Scale(0.85), stone.Scale(0.9))
	m.Begin(1)
	t, h := 0.22, 0.85
	m.Box(0.3, 0.3, 0, 2.7, 0.3+t, h, stone, stone)
	m.Box(0.3, 0.3, 0, 0.3+t, 2.7, h, stone, stone)
	m.Box(0.3, 2.7-t, 0, 2.7, 2.7, h, stone, stone)
	m.Box(2.7-t, 0.3, 0, 2.7, 2.7, h, stone, stone)
	m.Crenel(0.3, 0.3, 2.7, 2.7, h, 0.08, stone)
	m.SetMat(MatFlat)
	m.WinX(2.7, 1.5, 0, 0.55, 0.4, dark, true)
	m.SetMat(MatPlank)
	m.Face(hexc(0x6a4a2a), v3(2.715, 1.32, 0), v3(2.715, 1.68, 0), v3(2.715, 1.68, 0.4), v3(2.715, 1.32, 0.4))

	for _, p := range [][2]float64{{0.35, 0.35}, {2.65, 0.35}, {0.35, 2.65}, {2.65, 2.65}} {
		m.Begin(1)
		m.SetMat(MatStone)
		m.Cylinder(p[0], p[1], 0, h+0.35, 0.26, 12, stone.Scale(0.97))
		m.SetMat(MatFlat)
		m.WinX(p[0]+0.255, p[1], h*0.6, h*0.6+0.14, 0.04, dark, false)
		m.Begin(2)
		m.SetMat(MatSlate)
		m.Cone(p[0], p[1], h+0.35, 0.5, 0.31, 12, roof)
	}

	m.Begin(1)
	m.SetMat(MatStone)
	m.Box(1.05, 1.05, 0, 1.95, 1.95, 1.55, stone, stone)
	m.SetMat(MatFlat)
	m.WinX(1.95, 1.5, 1.05, 1.3, 0.1, dark, true)
	m.WinY(1.95, 1.5, 1.05, 1.3, 0.1, dark, true)
	m.Begin(2)
	m.SetMat(MatSlate)
	m.Hip(1.05, 1.05, 1.95, 1.95, 1.55, 0.55, 0.06, 0, roof)
	m.Flag(1.5, 1.5, 2.1, 0.7, pc)
}

func donjonMesh(m *Mesh, st *ArtStyle, age int, pc RGB) {
	stone := st.Stone.Mix(hexc(0xd2c4a2), 0.45)
	dark := hexc(0x221a14)
	h := 1.7
	if age >= 3 {
		h = 1.95
	}
	m.Begin(0)
	m.SetMat(MatCut)
	m.Box(0.05, 0.05, 0, 1.95, 1.95, 0.05, stone.Scale(0.85), stone.Scale(0.9))
	m.Begin(1)
	m.SetMat(MatCut)
	m.Box(0.3, 0.3, 0, 1.6, 1.6, h, stone, stone)

	for _, p := range []float64{0.3, 0.95, 1.6} {
		m.Box(p-0.05, 1.6, 0, p+0.05, 1.65, h-0.05, stone.Scale(0.96), stone)
		m.Box(1.6, p-0.05, 0, 1.65, p+0.05, h-0.05, stone.Scale(0.96), stone)
	}
	m.Crenel(0.3, 0.3, 1.6, 1.6, h, 0.08, stone)

	m.Box(1.4, 1.4, h, 1.65, 1.65, h+0.3, stone, stone)
	m.Crenel(1.4, 1.4, 1.65, 1.65, h+0.3, 0.06, stone)
	m.SetMat(MatFlat)
	for _, z := range []float64{h * 0.45, h * 0.75} {
		m.WinX(1.6, 0.65, z, z+0.18, 0.08, dark, true)
		m.WinX(1.6, 1.25, z, z+0.18, 0.08, dark, true)
		m.WinY(1.6, 0.95, z, z+0.18, 0.08, dark, true)
	}

	m.SetMat(MatCut)
	m.Box(1.6, 0.55, 0, 1.92, 1.05, 0.55, stone.Scale(0.95), stone)
	for i := 0; i < 4; i++ {
		z := float64(i) * 0.12
		m.Box(1.62, 1.05+float64(i)*0.1, 0, 1.9, 1.15+float64(i)*0.1, z+0.12, stone.Scale(0.9), stone)
	}
	m.SetMat(MatFlat)
	m.WinY(1.05, 1.76, 0.55, 0.85, 0.16, hexc(0x4a3220), true)
	m.Flag(0.5, 0.5, h, 0.7, pc)
}

func folwarkMesh(m *Mesh, st *ArtStyle, age int, pc RGB) {
	wood := hexc(0x7a5a38)
	if st.Wood != (RGB{}) {
		wood = st.Wood.Mix(wood, 0.5)
	}
	white := hexc(0xe8e0cc)
	shingle := hexc(0x5a4a3a)
	m.Begin(1)
	m.SetMat(MatCut)
	m.Box(0.25, 0.25, 0, 1.55, 1.25, 0.1, hexc(0xa8a090), hexc(0xb8b0a0))
	m.SetMat(MatPlaster)
	m.Box(0.3, 0.3, 0.1, 1.5, 1.2, 0.62, white, white)
	m.SetMat(MatPlank)
	for _, x := range []float64{0.3, 0.7, 1.1, 1.5} {
		m.Box(x-0.025, 1.2, 0.1, x+0.025, 1.23, 0.62, wood, wood)
	}
	m.SetMat(MatFlat)
	m.WinY(1.23, 0.9, 0.1, 0.48, 0.26, hexc(0x4a3220), false)

	m.SetMat(MatBark)
	for _, x := range []float64{0.35, 0.75, 1.15, 1.5} {
		m.Rod(v3(x, 1.55, 0), v3(x, 1.55, 0.6), 0.03, 0.03, 5, wood)
	}
	m.Begin(2)
	m.SetMat(MatSlate)
	m.Hip(0.3, 0.3, 1.5, 1.55, 0.62, 0.85, 0.08, 0.45, shingle)

	m.Begin(3)
	m.SetMat(MatPlank)
	m.Box(0.75, 1.2, 0.85, 1.05, 1.3, 1.05, wood, wood)
	m.GableY(0.75, 1.15, 1.05, 1.3, 1.05, 0.15, 0.02, shingle, wood)

	hay(m, 1.75, 0.45)
	hay(m, 1.75, 0.85)
	sack(m, 0.5, 1.75, hexc(0xd0b878))
	sack(m, 0.75, 1.8, hexc(0xc8a868))
	fence(m, st, 1.62, 0.2, 1.92, 1.3)
	m.Flag(0.35, 0.35, 0.62, 0.9, pc)
}

func settlementMesh(m *Mesh, st *ArtStyle, civ *CivData, age int, pc RGB) {
	thatch := hexc(0xb89a5a)
	if civ != nil && civ.Key == "Incas" {
		stone := hexc(0xa89c88)
		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(0.15, 0.15, 0, 1.85, 0.27, 0.28, stone, stone)
		m.Box(0.15, 0.15, 0, 0.27, 1.85, 0.28, stone, stone)
		for _, p := range [][3]float64{{0.65, 0.65, 0.34}, {1.35, 0.6, 0.3}, {0.6, 1.35, 0.3}} {
			m.Begin(1)
			m.SetMat(MatStone)
			m.Cylinder(p[0], p[1], 0, 0.5, p[2], 12, stone)
			m.SetMat(MatFlat)
			m.WinX(p[0]+p[2]*0.98, p[1], 0.05, 0.3, 0.1, hexc(0x2a2018), false)
			m.Begin(2)
			m.SetMat(MatThatch)
			m.Cone(p[0], p[1], 0.5, 0.42, p[2]+0.05, 12, thatch)
		}

		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(1.1, 1.1, 0, 1.7, 1.6, 0.42, stone.Scale(0.95), stone)
		m.Begin(2)
		m.SetMat(MatThatch)
		m.Hip(1.1, 1.1, 1.7, 1.6, 0.42, 0.3, 0.05, 0.4, thatch)
		orePile(m, 1.75, 1.8, hexc(0xd8b040))
		orePile(m, 1.4, 1.85, hexc(0x9a9a9a))
		m.Flag(0.3, 0.3, 0.3, 0.9, pc)
		return
	}
	roundHouse(m, st, 0.75, 0.75, 0.48, 0.42, MatMud, st.Wall)

	m.Begin(1)
	m.SetMat(MatBark)
	for _, p := range [][2]float64{{1.25, 1.25}, {1.75, 1.25}, {1.25, 1.75}, {1.75, 1.75}} {
		m.Rod(v3(p[0], p[1], 0), v3(p[0], p[1], 0.35), 0.025, 0.025, 4, st.Wood)
	}
	m.SetMat(MatPlank)
	m.Box(1.18, 1.18, 0.35, 1.82, 1.82, 0.4, st.Wood, st.Wood)
	m.Box(1.25, 1.25, 0.4, 1.75, 1.75, 0.62, st.Wood.Scale(1.1), st.Wood)
	m.Begin(2)
	m.SetMat(MatThatch)
	m.Hip(1.25, 1.25, 1.75, 1.75, 0.62, 0.32, 0.08, 0.3, thatch)

	m.Begin(1)
	m.SetMat(MatBark)
	for i := 0; i < 4; i++ {
		y := 0.25 + float64(i)*0.07
		m.Rod(v3(1.3, y, 0.05+float64(i%2)*0.06), v3(1.8, y, 0.05+float64(i%2)*0.06), 0.03, 0.03, 5, st.Wood.Scale(0.85))
	}
	orePile(m, 0.4, 1.7, hexc(0xd8b040))
	orePile(m, 0.75, 1.8, hexc(0x9a9a9a))
	sack(m, 1.75, 0.75, hexc(0xc8a060))
	m.Flag(0.25, 1.3, 0, 1.0, pc)
}

func fortChurchMesh(m *Mesh, st *ArtStyle, civ *CivData, age int, pc RGB) {
	stone := hexc(0xd8ccb0)
	if civ != nil && civ.Key == "Armenians" {
		stone = hexc(0xc89a86)
	}
	roof := stone.Scale(0.8)
	dark := hexc(0x241a14)
	m.Begin(0)
	m.SetMat(MatCut)
	m.Box(0.05, 0.05, 0, 2.95, 2.95, 0.05, stone.Scale(0.8), stone.Scale(0.85))

	m.Begin(1)
	m.SetMat(MatStone)
	t, h := 0.14, 0.45
	m.Box(0.15, 0.15, 0, 2.85, 0.15+t, h, stone.Scale(0.92), stone)
	m.Box(0.15, 0.15, 0, 0.15+t, 2.85, h, stone.Scale(0.92), stone)
	m.Box(0.15, 2.85-t, 0, 2.85, 2.85, h, stone.Scale(0.92), stone)
	m.Box(2.85-t, 0.15, 0, 2.85, 2.85, h, stone.Scale(0.92), stone)
	m.Crenel(0.15, 0.15, 2.85, 2.85, h, 0.06, stone.Scale(0.92))

	m.Box(2.6, 1.25, 0, 2.95, 1.75, 1.0, stone, stone)
	m.SetMat(MatFlat)
	m.WinX(2.95, 1.5, 0, 0.4, 0.22, dark, true)
	m.WinX(2.95, 1.5, 0.68, 0.88, 0.1, dark, true)
	m.Begin(2)
	m.SetMat(MatCut)
	m.Pyramid(2.6, 1.25, 2.95, 1.75, 1.0, 0.25, roof)

	m.Begin(1)
	m.SetMat(MatCut)
	c := 1.4
	m.Box(0.55, c-0.35, 0, 2.25, c+0.35, 0.9, stone, stone)
	m.Box(c-0.35, 0.55, 0, c+0.35, 2.25, 0.9, stone, stone)
	m.SetMat(MatFlat)
	m.WinX(2.25, c, 0.45, 0.72, 0.08, dark, true)
	m.WinY(2.25, c, 0.45, 0.72, 0.08, dark, true)
	m.WinX(2.25, c, 0, 0.35, 0.18, hexc(0x4a3220), true)
	m.Begin(2)
	m.SetMat(MatCut)
	m.GableX(0.55, c-0.35, 2.25, c+0.35, 0.9, 0.28, 0.04, roof, stone)
	m.GableY(c-0.35, 0.55, c+0.35, 2.25, 0.9, 0.28, 0.04, roof, stone)

	m.Begin(3)
	m.SetMat(MatCut)
	m.Prism(c, c, 1.1, 0.45, 0.24, 8, stone)
	m.SetMat(MatFlat)
	for _, a := range []float64{math.Pi / 8, 3 * math.Pi / 8} {
		x, y := c+math.Cos(a)*0.235, c+math.Sin(a)*0.235
		m.Rod(v3(x, y, 1.24), v3(x, y, 1.42), 0.025, 0.025, 4, dark)
	}
	m.SetMat(MatCut)
	m.Lathe(c, c, 1.55, 0.38, [][2]float64{{0, 0.27}, {1, 0.0}}, 8, roof, true)
	m.Rod(v3(c, c, 1.93), v3(c, c, 2.1), 0.012, 0.012, 4, hexc(0xc8a040))
	m.Rod(v3(c, c-0.06, 2.04), v3(c, c+0.06, 2.04), 0.012, 0.012, 4, hexc(0xc8a040))
	m.Flag(0.3, 0.3, h, 0.8, pc)
}

func harborTower(m *Mesh, st *ArtStyle, age int, pc RGB) {
	stone := st.Stone.Mix(hexc(0xb8ae98), 0.3)
	m.Begin(1)
	m.SetMat(MatStone)
	m.Cylinder(2.6, 0.4, 0, 1.15, 0.24, 12, stone)
	m.Frustum(2.6, 0.4, 1.15, 0.06, 0.24, 0.29, 12, stone.Scale(0.95))
	m.Cylinder(2.6, 0.4, 1.21, 0.14, 0.29, 12, stone)
	m.SetMat(MatFlat)
	m.WinX(2.84, 0.4, 0.7, 0.9, 0.05, hexc(0x221a14), false)
	m.Begin(2)
	m.SetMat(st.RoofM)
	m.Cone(2.6, 0.4, 1.35, 0.42, 0.33, 12, st.Roof)
	m.Flag(2.6, 0.4, 1.75, 0.5, pc)
}

func goliCartMesh(m *Mesh, st *ArtStyle, pc RGB, walk float64) {
	wood := st.Wood.Mix(hexc(0x8a6a44), 0.3)
	horseMesh(m, hexc(0x6a5a4a), false, pc, walk, 0.7)
	m.Transform(func(p V3) V3 { return p.Add(v3(0.25, 0, 0)) })
	m.Begin(2)
	m.SetMat(MatPlank)
	wheel(m, v3(-0.2, 0.17, 0.11), 0.11, wood.Scale(0.85))
	wheel(m, v3(-0.2, -0.17, 0.11), 0.11, wood.Scale(0.85))
	m.Box(-0.45, -0.15, 0.12, 0.0, 0.15, 0.18, wood, wood)
	m.Box(-0.45, -0.15, 0.18, -0.42, 0.15, 0.28, wood, wood)
	m.Box(-0.45, 0.12, 0.18, 0.0, 0.15, 0.26, wood, wood)
	m.Box(-0.45, -0.15, 0.18, 0.0, -0.12, 0.26, wood, wood)
	m.Rod(v3(0.0, 0.1, 0.16), v3(0.18, 0.08, 0.3), 0.012, 0.012, 4, wood)
	m.Rod(v3(0.0, -0.1, 0.16), v3(0.18, -0.08, 0.3), 0.012, 0.012, 4, wood)
	m.SetMat(MatBark)
	for i := 0; i < 3; i++ {
		y := -0.08 + float64(i)*0.08
		m.Rod(v3(-0.43, y, 0.24), v3(-0.05, y, 0.24), 0.035, 0.035, 5, st.Wood.Scale(0.8))
	}
	m.SetMat(MatRock)
	m.Sphere(-0.15, 0.05, 0.3, 0.05, 5, hexc(0xc8a040))
	m.Sphere(-0.3, -0.04, 0.3, 0.045, 5, hexc(0x9a9a9a))
	m.SetMat(MatCloth)
	m.Box(-0.44, -0.14, 0.27, -0.36, 0.14, 0.33, pc, pc)
}
