package main

// 문명 고유 건물 모형(uniques.go). 좌표는 건물 한쪽 모서리 기준 칸 단위, +x·+y 면이 앞(화면 쪽)이다.

// uniqueBldMesh: 고유 건물이면 모형을 그리고 true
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

// Raised trade houses, relay yards and fortified refuges use native tile units.
// The flag base stays within each building's simulation footprint.
func realmsStore(m *Mesh, x, y, w, d, base, h float64, wall, roof RGB) {
	m.SetMat(MatPlaster)
	m.Box(x, y, base, x+w, y+d, base+h, wall, wall)
	m.SetMat(MatFlat)
	m.WinY(y+d, x+w*.38, base+.035, base+h*.68, w*.20, wall.Scale(.37), false)
	m.WinX(x+w, y+d*.60, base+h*.34, base+h*.75, d*.16, wall.Scale(.42), false)
	m.SetMat(MatTile)
	m.GableX(x, y, x+w, y+d, base+h, h*.42, .046, roof, wall)
}

// Two perpendicular trading sheds face a raised weighing quay. The tall timber
// gantry is visible above cargo awnings from either side of the harbour.
func feitoriaMesh(m *Mesh, st *ArtStyle, age int, pc RGB) {
	stone := st.Stone.Mix(hexc(0xada295), .48)
	lime := hexc(0xe1d3b9)
	wood := hexc(0x805e45)
	roof := hexc(0xa86549)
	m.Begin(0)
	m.SetMat(MatCut)
	m.Box(.16, .16, 0, 3.78, 3.78, .10, stone.Scale(.75), stone)
	m.Begin(1)
	realmsStore(m, .30, .42, .98, 2.33, .10, .97, lime, roof)
	realmsStore(m, 1.49, .36, 1.86, .86, .10, .70, lime, roof)
	m.SetMat(MatPlank)
	m.Box(1.72, 1.66, .10, 3.63, 2.36, .33, wood, wood.Scale(1.24))
	for _, x := range []float64{2.05, 3.15} {
		m.Box(x, 1.85, .30, x+.095, 1.97, 1.97, wood, wood)
		m.Rod(v3(x, 1.91, 1.47), v3(x+.26, 1.91, 1.93), .041, .04, 5, wood)
	}
	m.Box(1.88, 1.84, 1.91, 3.56, 1.98, 2.04, wood, wood)
	m.Rod(v3(2.66, 1.91, 1.92), v3(2.66, 1.91, .80), .014, .014, 5, stone.Scale(.45))
	m.Box(2.43, 1.73, .68, 2.90, 2.10, .80, wood, wood)
	for i := 0; i < 3; i++ {
		x := 1.90 + .53*float64(i)
		m.Box(x, 2.62, .10, x+.38, 3.04, .44, wood, wood.Scale(1.17))
	}
	m.Flag(1.65, .47, 1.07, .53, pc)
}

func caravanseraiMesh(m *Mesh, st *ArtStyle, age int, pc RGB) {
	mud := st.Stone.Mix(hexc(0xc69669), .65)
	wood := hexc(0x705745)
	cloth := pc.Mix(hexc(0xddba8b), .70)
	m.Begin(0)
	m.SetMat(MatMud)
	m.Box(.10, .13, 0, 2.88, 2.86, .065, mud.Scale(.72), mud)
	m.Begin(1)
	realmsStore(m, .18, .24, 1.67, .62, .07, .59, mud, hexc(0x8b6554))
	realmsStore(m, .20, 1.06, .70, 1.32, .07, .73, mud, hexc(0x9b7456))
	m.SetMat(MatPlank)
	for _, x := range []float64{1.35, 2.14, 2.71} {
		m.Rod(v3(x, 1.10, .07), v3(x, 1.10, 1.12), .033, .026, 6, wood)
		m.Rod(v3(x, 2.27, .07), v3(x, 2.27, .77), .034, .026, 6, wood)
	}
	for i := 0; i < 2; i++ {
		x0 := []float64{1.33, 2.13}[i]
		x1 := []float64{2.14, 2.74}[i]
		paint := cloth
		if i == 1 {
			paint = mud.Scale(1.07)
		}
		m.Face(paint, v3(x0, 1.07, 1.12), v3(x1, 1.07, 1.12), v3(x1, 1.69, .87), v3(x0, 1.69, .87))
		m.Face(paint.Scale(.89), v3(x0, 1.69, .87), v3(x1, 1.69, .87), v3(x1, 2.30, .77), v3(x0, 2.30, .77))
	}
	m.SetMat(MatCut)
	m.Frustum(1.16, 2.53, .07, .28, .24, .20, 9, mud.Scale(.75))
	m.Cylinder(1.16, 2.53, .35, .027, .16, 9, hexc(0x488381))
	m.Flag(.47, .35, .94, .47, pc)
}

// Hill watch with a wedge-shaped earthwork supporting a recessed signal battery.
func krepostMesh(m *Mesh, st *ArtStyle, age int, pc RGB) {
	stone := st.Stone.Mix(hexc(0x9b9791), .57)
	wood := hexc(0x735749)
	m.Begin(0)
	m.SetMat(MatStone)
	m.Frustum(1.48, 1.47, 0, .57, 1.37, 1.12, 6, stone.Scale(.8))
	m.Frustum(1.48, 1.47, .57, .27, 1.12, 1.09, 6, stone)
	m.Begin(1)
	realmsStore(m, .79, .74, 1.40, .76, .84, .70, stone, wood)
	for _, q := range [][2]float64{{.60, 1.63}, {2.26, 1.30}} {
		m.Frustum(q[0], q[1], .61, 1.18, .26, .20, 6, stone)
		m.Frustum(q[0], q[1], 1.79, .12, .28, .28, 6, wood)
		m.Cone(q[0], q[1], 1.91, .27, .31, 6, wood)
	}
	for i := 0; i < 4; i++ {
		y := 2.05 + .17*float64(i)
		m.Box(1.16, y, 0, 1.73, y+.18, .65-.145*float64(i), stone.Scale(.72), stone)
	}
	m.Flag(.60, 1.63, 2.16, .50, pc)
}

// A low, inhabited ringwall encloses a tall timber observation gallery.
func donjonMesh(m *Mesh, st *ArtStyle, age int, pc RGB) {
	stone := st.Stone.Mix(hexc(0xc1ad94), .55)
	timber := hexc(0x705345)
	h := 1.23 + .05*float64(age)
	m.Begin(0)
	m.SetMat(MatCut)
	m.Frustum(.98, .97, 0, .24, .87, .80, 8, stone.Scale(.83))
	m.Begin(1)
	m.Frustum(.91, .91, .24, .72, .70, .63, 8, stone)
	for _, x := range []float64{.55, 1.24} {
		for _, y := range []float64{.62, 1.15} {
			m.Rod(v3(x, y, .83), v3(x, y, h+.37), .070, .046, 6, timber)
		}
	}
	m.SetMat(MatPlank)
	m.Box(.40, .48, h-.06, 1.39, 1.30, h+.06, timber, timber.Scale(1.22))
	for _, y := range []float64{.52, 1.27} {
		m.Box(.42, y, h+.10, 1.34, y+.035, h+.19, timber, timber)
	}
	m.SetMat(MatTile)
	m.GableX(.37, .46, 1.42, 1.34, h+.39, .36, .05, st.Roof, timber)
	m.SetMat(MatPlank)
	m.Box(1.27, 1.17, .22, 1.69, 1.61, .62, timber, timber)
	m.Flag(.47, .52, h+.51, .47, pc)
}

func folwarkMesh(m *Mesh, st *ArtStyle, age int, pc RGB) {
	wood := st.Wood.Mix(hexc(0x856444), .68)
	roof := hexc(0x8c7356)
	m.Begin(0)
	m.SetMat(MatMud)
	m.Box(.10, .10, 0, 1.90, 1.90, .05, wood, hexc(0xa19872))
	m.Begin(1)
	realmsStore(m, .15, .24, .65, 1.17, .08, .54, hexc(0xc8b995), roof)
	for _, q := range [][2]float64{{1.22, .56}, {1.63, .93}, {1.57, 1.53}} {
		x, y := q[0], q[1]
		m.SetMat(MatStone)
		m.Cylinder(x, y, .05, .19, .16, 7, hexc(0x857d6c))
		m.SetMat(MatPlank)
		m.Frustum(x, y, .24, .47, .17, .23, 9, wood)
		m.SetMat(MatThatch)
		m.Cone(x, y, .71, .28, .27, 9, roof.Scale(1.18))
	}
	// The loading doors face the field and the open aisle between the bins.
	m.Begin(1)
	m.SetMat(MatPlank)
	for _, x := range []float64{.30, .46} {
		m.Box(x, 1.405, .05, x+.15, 1.44, .48, wood.Scale(.70), wood)
		for _, z := range []float64{.14, .39} {
			m.Box(x, 1.44, z, x+.15, 1.457, z+.027, wood.Scale(1.25), wood)
		}
	}
	m.Box(.25, 1.4, .49, .67, 1.52, .55, wood, wood.Scale(1.17))
	m.Box(.25, 1.4, .05, .67, 1.61, .12, wood, wood.Scale(1.22))
	for _, x := range []float64{.18, .76} {
		m.Box(x, .25, .05, x+.038, 1.4, .1, wood, wood)
		m.Box(x, 1.4, .05, x+.038, 1.45, .62, wood, wood)
	}
	m.Flag(.22, .35, .75, .43, pc)
}

func settlementMesh(m *Mesh, st *ArtStyle, civ *CivData, age int, pc RGB) {
	stone := st.Stone.Mix(hexc(0x9d9480), .5)
	wood := hexc(0x745c48)
	plaster := hexc(0xc0a17d)
	m.Begin(0)
	m.SetMat(MatStone)
	m.Box(.09, .13, 0, 1.87, 1.66, .13, stone.Scale(.82), stone)
	if civ != nil && civ.Key == "tawantin" {
		m.Box(.16, .15, .13, 1.03, 1.52, .34, stone, stone.Scale(1.1))
		realmsStore(m, .21, .22, .71, 1.10, .34, .51, stone, wood)
		for i := 0; i < 3; i++ {
			y := .43 + .43*float64(i)
			m.Box(1.12, y, .13, 1.76, y+.23, .31, stone.Scale(.83), plaster)
		}
	} else {
		for _, q := range [][2]float64{{.38, .40}, {.91, .40}, {.38, 1.15}, {.91, 1.15}} {
			m.Rod(v3(q[0], q[1], .12), v3(q[0], q[1], .48), .048, .048, 5, wood)
		}
		m.SetMat(MatPlank)
		m.Box(.22, .26, .43, 1.07, 1.36, .51, wood, wood.Scale(1.2))
		m.Box(.27, .32, .51, 1.01, 1.18, .95, wood, wood)
		door(m, wface{'y', 1.18}, .64, .23, .51, .36)
		m.SetMat(MatThatch)
		m.GableX(.22, .29, 1.06, 1.23, .95, .33, .045, hexc(0xa18455), wood)
		loadingLadder(m, .63, 1.35, .51, .43, wood)
		m.Begin(1)
		m.SetMat(MatBark)
		for i := 0; i < 3; i++ {
			z := .16 + .084*float64(i)
			m.Rod(v3(.14, 1.46, z), v3(.40, 1.46, z), .043, .043, 6, wood)
		}
		m.SetMat(MatRock)
		for _, x := range []float64{1.51, 1.71} {
			m.Sphere(x, 1.42, .20, .10, 6, stone.Scale(.83))
		}
		m.SetMat(MatMud)
		for _, x := range []float64{1.21, 1.42} {
			grainJar(m, x, 1.13, .13, .24, plaster)
		}
		m.SetMat(MatThatch)
		m.Cone(1.44, .72, .43, .39, .31, 7, hexc(0xa18455))
		m.Cylinder(1.44, .72, .13, .30, .24, 7, wood)
	}
	m.Flag(.32, .27, 1.02, .39, pc)
}

func fortChurchMesh(m *Mesh, st *ArtStyle, civ *CivData, age int, pc RGB) {
	stone := hexc(0xc08878)
	roof := hexc(0x983d2d)
	pave(m, .12, .12, 2.88, 2.88, st.Stone)
	armenianChurch(m, 1.42, 1.17, .94, stone, 1)
	m.SetMat(MatTile)
	m.Cone(1.42, 1.17, 1.052, .321, .234, 12, roof)
	m.Begin(1)
	meBox(m, .50, 1.78, 2.28, 2.35, .46, MatCut, stone.Scale(.94), parLip, 1)
	wallLoop(m, .17, .17, 2.83, 2.83, .39, .105, MatCut, stone, parSquare, .055, 0, 0, 0, 0, RGB{}, .58)
	for _, x := range []float64{1.12, 1.84} {
		m.SetMat(MatCut)
		m.Box(x-.094, 2.48, 0, x+.094, 2.91, .71, stone, stone)
		m.WinY(2.915, x, .28, .51, .055, darkDoor, false)
	}
	m.Box(.97, 2.45, .62, 1.99, 2.92, .85, stone, stone.Scale(1.12))
	m.SetMat(MatTile)
	m.GableX(.95, 2.43, 2.01, 2.92, .86, .22, .04, roof, stone)
	m.SetMat(MatMetal)
	m.Frustum(1.48, 2.67, .35, .18, .091, .042, 8, hexc(0xa9793d))
	m.Rod(v3(1.48, 2.67, .53), v3(1.48, 2.67, .63), .011, .011, 6, st.Wood)
	m.SetMat(MatCut)
	m.Box(2.45, 2.20, 0, 2.61, 2.28, .44, stone, stone)
	f := wface{'y', 2.28}
	f.quad(m, stone.Scale(.62), 2.51, .09, 2.55, .37, .008)
	f.quad(m, stone.Scale(.62), 2.47, .25, 2.59, .29, .008)
	flagAt(m, .28, 2.69, .94, pc)
}

// A double-frame harbour signal crane with a suspended lantern and timber deck.
func harborTower(m *Mesh, st *ArtStyle, age int, pc RGB) {
	wood := st.Wood.Mix(hexc(0x775c43), .68)
	light := hexc(0xcca366)
	m.Begin(1)
	m.SetMat(MatPlank)
	m.Box(1.99, .14, .19, 2.85, .91, .34, wood, wood.Scale(1.16))
	for _, x := range []float64{2.12, 2.68} {
		m.Rod(v3(x, .33, .33), v3(x+.060, .39, 1.53), .054, .046, 6, wood)
		m.Rod(v3(x, .72, .33), v3(x+.060, .39, 1.53), .054, .046, 6, wood)
	}
	m.Rod(v3(1.92, .39, 1.52), v3(2.87, .39, 1.52), .06, .056, 6, wood)
	m.Rod(v3(1.95, .39, 1.52), v3(1.95, .39, 1.12), .012, .012, 5, wood)
	m.SetMat(MatMetal)
	m.Frustum(1.95, .39, .97, .15, .058, .079, 6, light)
	m.Flag(2.73, .39, 1.53, .49, pc)
}

// 짐수레: 노새 한 마리가 끄는 두 바퀴 짐수레(통나무·광석)
func muleCartMesh(m *Mesh, st *ArtStyle, pc RGB, walk float64) {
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
