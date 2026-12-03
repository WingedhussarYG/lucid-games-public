package main

import "math"

// 건축 계열별 중심 회당(4.8): 같은 '본관 + 회랑 + 탑' 틀에 색만 바꾸던 것을 계열마다 다른 배치로.
// 본관·탑은 hall·towerMesh를 그대로 써서 시대별 재료(흙·나무 → 돌 → 다듬은 돌)가 따라 바뀐다.
// 좌표: 4×4칸, +x·+y 면이 화면 앞쪽.

// liftParts: p0 이후에 만든 부품을 dz만큼 올린다(기단 위에 짓기)
func liftParts(m *Mesh, p0 int, dx, dy, dz float64) {
	for _, pt := range m.Parts[p0:] {
		for i := range pt.F {
			for j, q := range pt.F[i].P {
				pt.F[i].P[j] = v3(q.X+dx, q.Y+dy, q.Z+dz)
			}
		}
	}
}

// hallH: hall이 실제로 쓰는 벽 높이(시대 배율)
func hallH(h float64, age int) float64 {
	return h * [4]float64{0.82, 1, 1.08, 1.22}[max(0, min(age, 3))]
}

// tcFamily: 계열 고유 중심 회당을 그렸으면 true
func tcFamily(m *Mesh, st *ArtStyle, civ *CivData, age int, pc RGB) bool {
	if !hdModels {
		return false
	}
	switch st.Key {
	case "west":
		tcWest(m, st, age)
	case "central":
		tcCentral(m, st, age)
	case "med":
		if civ.Key == "eastrome" {
			tcByzantine(m, st, age)
		} else {
			tcPalazzo(m, st, age)
		}
	case "nordic":
		tcNordic(m, st, age)
	case "easteu":
		tcEastEu(m, st, age)
	case "mideast":
		tcMideast(m, st, civ, age)
	case "southasia":
		tcSouthAsia(m, st, civ, age)
	case "eastasia":
		tcEastAsia(m, st, age)
	case "africa":
		if civ.Key == "abyssinia" {
			tcGondar(m, st, age)
		} else {
			tcSahel(m, st, age)
		}
	case "caucasus":
		tcCaucasus(m, st, age)
	case "hellenic", "thrace":
		tcHellenic(m, st, civ, age)
	case "roman":
		tcRoman(m, st, age)
	case "egypt":
		tcEgypt(m, st, age)
	case "mesopotamia", "anatolia_anc":
		tcMesopotamia(m, st, civ, age)
	case "persia_anc":
		tcApadana(m, st, age)
	case "levant_anc":
		tcLevant(m, st, civ, age)
	case "minoan":
		tcMinoan(m, st, age)
	case "yamato":
		tcYamato(m, st, age)
	case "dongson", "eastasia_anc", "india_anc":
		tcAncEast(m, st, civ, age)
	default:
		return false
	}
	m.Begin(3)
	m.SetMat(MatCloth)
	m.Flag(3.7, 3.7, 0.1, 1.6, pc)
	m.Flag(0.3, 3.7, 0.1, 1.2, pc)
	return true
}

// clockFace: 탑 앞면(+x)의 시계
func clockFace(m *Mesh, x, y, z, r float64) {
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	m.LatheAxis(v3(x, y, z), v3(1, 0, 0), 0.012, [][2]float64{{0, r * 1.15}, {1, r * 1.12}}, 14, hexc(0xc8a040), true)
	m.LatheAxis(v3(x+0.012, y, z), v3(1, 0, 0), 0.004, [][2]float64{{0, r}, {1, r}}, 14, hexc(0xf2eedc), true)
	m.Face(hexc(0x1a1a1a), v3(x+0.018, y-0.006, z), v3(x+0.018, y+0.006, z), v3(x+0.018, y+0.004, z+r*0.8), v3(x+0.018, y-0.004, z+r*0.8))
	m.Face(hexc(0x1a1a1a), v3(x+0.018, y, z-0.006), v3(x+0.018, y, z+0.006), v3(x+0.018, y+r*0.6, z+0.004), v3(x+0.018, y+r*0.6, z-0.004))
}

// ---- 서유럽: 고딕 시청(앞 종탑·시장 회랑 날개·계단 탑) ----
func tcWest(m *Mesh, st *ArtStyle, age int) {
	hall(m, st, age, 0.7, 0.55, 2.55, 3.15, 1.3, true)
	// 시장 회랑 날개(+y): 1층은 아치 회랑, 위층은 회의실
	if age >= 1 {
		hall(m, st, age, 0.85, 3.15, 2.35, 3.72, 0.8, false)
		arcade(m, st, 0.85, 3.15, 2.35, 3.72, 0, hallH(0.8, age)*0.48)
	}
	// 앞 종탑(+x 면 가운데로 튀어나옴)
	m.Begin(2)
	th := 2.3 + 0.25*float64(min(age, 3))
	top := towerMesh(m, st, age, 2.88, 1.85, 0.36, th, false)
	_ = top
	if age >= 2 {
		clockFace(m, 3.25, 1.85, th*0.72, 0.13)
	}
	// 뒤 모서리의 둥근 계단 탑
	if age >= 2 {
		m.Begin(2)
		towerMesh(m, st, age, 0.72, 0.58, 0.22, 1.95, true)
	}
}

// ---- 중부 유럽: 계단 박공 시청(앞 박공 양옆 쌍탑, 뒤 날개) ----
func tcCentral(m *Mesh, st *ArtStyle, age int) {
	h := 1.35
	top := hall(m, st, age, 0.55, 1.05, 3.25, 2.95, h, true)
	if age >= 1 && !st.Has(FStepGable) {
		hh := hallH(h, age)
		c := wallOfZ(st)
		if age >= 2 {
			c = st.Stone
		}
		stepGable(m, c, true, 0.55, 1.05, 3.25, 2.95, hh, top-hh)
	}
	// 뒤 날개(+y 뒤쪽 낮은 집)
	hall(m, st, age, 0.5, 2.95, 1.95, 3.7, 0.95, false)
	// 앞 쌍탑
	m.Begin(2)
	if age >= 2 {
		for _, y := range []float64{0.78, 3.22} {
			towerMesh(m, st, age, 3.1, y, 0.26, 2.15+0.15*float64(age-2), false)
		}
	} else {
		towerMesh(m, st, age, 3.1, 3.22, 0.24, 1.7, false)
	}
}

// ---- 지중해: 종탑(캄파닐레)이 높이 솟은 궁전 + 앞 로지아 ----
func tcPalazzo(m *Mesh, st *ArtStyle, age int) {
	hall(m, st, age, 0.8, 0.75, 2.75, 3.0, 1.45, true)
	// 가는 종탑: 뒤 모서리에서 높이 솟는다(흉벽 + 작은 사각뿔 지붕)
	m.Begin(2)
	ch := 2.9 + 0.3*float64(min(age, 3))
	cx, cy := 0.72, 0.68
	r := 0.24
	wm := wallM(st, age)
	wall := wallOf(st, age)
	if age < 1 {
		towerMesh(m, st, age, cx, cy, r, 2.0, false)
	} else {
		m.SetMat(wm)
		m.Box(cx-r, cy-r, 0, cx+r, cy+r, ch, wall, wall)
		quoins(m, wall.Mix(hexc(0xfff8ec), 0.2), cx-r, cy-r, cx+r, cy+r, 0, ch)
		// 종 칸(두 쌍 아치 창)
		for _, f := range []wface{{'x', cx + r}, {'y', cy + r}} {
			c := cx
			if f.axis == 'x' {
				c = cy
			}
			opening(m, st, f, c-0.08, ch-0.42, ch-0.12, 0.1, true, false)
			opening(m, st, f, c+0.08, ch-0.42, ch-0.12, 0.1, true, false)
			opening(m, st, f, c, ch*0.45, ch*0.55, 0.06, true, false)
		}
		m.SetMat(MatCut)
		mr := r * 1.12
		m.Box(cx-mr, cy-mr, ch, cx+mr, cy+mr, ch+0.06, wall.Scale(1.05), wall.Scale(1.05))
		m.Crenel(cx-mr, cy-mr, cx+mr, cy+mr, ch+0.06, 0.07, wall)
		m.SetMat(st.RoofM)
		m.Pyramid(cx-r*0.8, cy-r*0.8, cx+r*0.8, cy+r*0.8, ch+0.06, 0.32, st.Roof)
	}
	// 앞 로지아(+x 앞 오른쪽): 아치 기둥 위 낮은 지붕
	if age >= 1 {
		m.Begin(2)
		x0, y0, x1, y1 := 2.95, 0.55, 3.65, 1.95
		lh := 0.62
		m.SetMat(MatCut)
		col := st.Stone.Mix(hexc(0xfff8ec), 0.3)
		for _, y := range []float64{y0 + 0.05, (y0 + y1) / 2, y1 - 0.05} {
			for _, x := range []float64{x0 + 0.05, x1 - 0.05} {
				m.Cylinder(x, y, 0.1, lh-0.1, 0.045, 10, col)
			}
		}
		m.Box(x0, y0, lh, x1, y1, lh+0.08, col, col)
		m.SetMat(st.RoofM)
		m.Hip(x0, y0, x1, y1, lh+0.08, 0.22, 0.05, 0.5, st.Roof)
	}
}

// ---- 비잔티움: 십자형 홀 위 둥근 돔(북 위) + 네 모서리 작은 돔 + 앞 회랑 ----
func tcByzantine(m *Mesh, st *ArtStyle, age int) {
	top := hall(m, st, age, 0.85, 0.85, 3.0, 3.1, 1.2, true)
	if age < 1 {
		return
	}
	hh := hallH(1.2, age)
	_ = top
	m.Begin(2)
	cx, cy := 1.92, 1.97
	wm := wallM(st, age)
	m.SetMat(wm)
	dr := 0.48
	m.Cylinder(cx, cy, hh, 0.42, dr, 16, st.Wall)
	m.SetMat(MatFlat)
	for i := 0; i < 12; i++ {
		a := float64(i) / 12 * 2 * math.Pi
		if math.Cos(a)+math.Sin(a) < -0.3 {
			continue
		}
		p := v3(cx+math.Cos(a)*dr*1.01, cy+math.Sin(a)*dr*1.01, hh+0.12)
		t := v3(-math.Sin(a)*0.035, math.Cos(a)*0.035, 0)
		m.Face(st.Win, p.Sub(t), p.Add(t), p.Add(t).Add(v3(0, 0, 0.2)), p.Sub(t).Add(v3(0, 0, 0.2)))
	}
	m.SetMat(MatMetal)
	m.Dome(cx, cy, hh+0.42, dr*1.04, dr*0.9, 16, st.Roof2)
	m.Rod(v3(cx, cy, hh+0.42+dr*0.9), v3(cx, cy, hh+0.6+dr*0.9), 0.014, 0.01, 4, hexc(0xd8b040))
	for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		px, py := cx+d[0]*0.82, cy+d[1]*0.82
		m.SetMat(wm)
		m.Cylinder(px, py, hh-0.05, 0.2, 0.19, 12, st.Wall)
		m.SetMat(MatMetal)
		m.Dome(px, py, hh+0.15, 0.2, 0.18, 12, st.Roof2)
	}
	// 앞 회랑(나르텍스)
	hall(m, st, age, 3.0, 1.15, 3.55, 2.8, 0.75, false)
	arcade(m, st, 3.0, 1.15, 3.55, 2.8, 0, hallH(0.75, age)*0.6)
}

// ---- 북유럽: 긴 대회당(교차 박공판 끝 용머리, 벽에 건 둥근 방패) + 겹지붕 스타브 탑 + 기둥 창고 ----
func tcNordic(m *Mesh, st *ArtStyle, age int) {
	x0, y0, x1, y1 := 0.6, 1.0, 3.35, 2.8
	wh := 0.5 + 0.05*float64(age)
	rh := 0.95 + 0.06*float64(age)
	ym := (y0 + y1) / 2
	m.Begin(1)
	if age >= 2 {
		// 돌 기단
		m.SetMat(MatStone)
		m.Box(x0-0.05, y0-0.05, 0.1, x1+0.05, y1+0.05, 0.2, st.Stone, st.Stone.Scale(1.05))
	}
	zb := ternF(age >= 2, 0.2, 0.1)
	m.SetMat(MatPlank)
	m.Box(x0, y0, zb, x1, y1, wh, st.Wall, st.Wall)
	// 모서리·벽 기둥(스타브)
	m.SetMat(MatBark)
	for _, x := range []float64{x0, x0 + (x1-x0)/3, x0 + 2*(x1-x0)/3, x1} {
		m.Rod(v3(x, y1+0.01, zb), v3(x, y1+0.01, wh), 0.035, 0.035, 6, st.Wood.Scale(0.8))
	}
	m.Rod(v3(x1+0.01, y0, zb), v3(x1+0.01, y0, wh), 0.035, 0.035, 6, st.Wood.Scale(0.8))
	// 정면(+x 박공벽) 문과 조각 문틀
	f := wface{'x', x1}
	m.SetMat(MatPlank)
	f.quad(m, st.Trim, ym-0.2, zb, ym+0.2, wh*0.95, 0.01)
	f.quad(m, st.Wood.Scale(0.5), ym-0.14, zb, ym+0.14, wh*0.85, 0.016)
	// 지붕: 가파른 너와 박공, 박공벽 삼각
	m.Begin(2)
	m.SetMat(st.RoofM)
	o := 0.13
	m.GableX(x0, y0, x1, y1, wh, rh, o, st.Roof, st.Wall)
	ridgeCap(m, v3(x0-o, ym, wh+rh+0.005), v3(x1+o, ym, wh+rh+0.005), st.Wood.Scale(0.8))
	// 교차 박공판과 용머리(양 끝)
	for _, s := range []float64{-1, 1} {
		x := ternF(s > 0, x1+o+0.01, x0-o-0.01)
		ap := v3(x, ym, wh+rh)
		m.SetMat(MatPlank)
		for _, d := range []float64{-1, 1} {
			eave := v3(x, ym+d*((y1-y0)/2+o), wh-o*0.4)
			top := ap.Add(v3(0, -d*0.12, 0.2))
			m.Rod(eave, top, 0.022, 0.018, 5, st.Trim)
		}
		head := ap.Add(v3(s*0.06, 0, 0.24))
		m.Rod(ap.Add(v3(0, 0, 0.1)), head, 0.03, 0.026, 6, st.Trim)
		m.Rod(head, head.Add(v3(s*0.13, 0, 0.02)), 0.026, 0.012, 6, st.Trim)
		m.SetMat(MatFlat)
		m.Sphere(head.X+s*0.05, head.Y+0.022, head.Z+0.02, 0.007, 4, hexc(0xd8b040))
	}
	// 벽에 건 둥근 방패(+y 긴 벽)
	m.SetMat(MatPlank)
	cols := []RGB{hexc(0xb83a2a), hexc(0xe8dcc0), hexc(0x2a4a8a), hexc(0xd8a040)}
	for i := 0; i < 6; i++ {
		x := x0 + 0.25 + float64(i)*(x1-x0-0.5)/5
		c := v3(x, y1+0.02, wh*0.62)
		m.LatheAxis(c, v3(0, 1, 0), 0.015, [][2]float64{{0, 0.11}, {0.5, 0.1}, {1, 0.04}}, 12, cols[i%4], true)
		m.SetMat(MatMetal)
		m.Sphere(c.X, c.Y+0.02, c.Z, 0.025, 6, hexc(0x9a9a9a))
		m.SetMat(MatPlank)
	}
	// 스타브 탑: 여러 겹 지붕이 겹쳐 오르는 나무 탑(봉건 이후, 통치 개혁기에 한 층 더)
	if age >= 1 {
		m.Begin(2)
		cx, cy := 1.0, 3.3
		z := 0.1
		w := 0.4
		tiers := 2 + min(age, 3)/2
		for k := 0; k < tiers; k++ {
			hh := []float64{0.5, 0.42, 0.36, 0.32}[k]
			m.SetMat(MatPlank)
			m.Box(cx-w, cy-w, z, cx+w, cy+w, z+hh, st.Wood, st.Wood)
			m.SetMat(st.RoofM)
			m.Hip(cx-w, cy-w, cx+w, cy+w, z+hh, 0.16, 0.1, 0, st.Roof)
			z += hh + 0.07
			w *= 0.72
		}
		m.SetMat(MatPlank)
		m.Box(cx-w, cy-w, z-0.07, cx+w, cy+w, z+0.12, st.Wood, st.Wood)
		m.SetMat(st.RoofM)
		m.Cone(cx, cy, z+0.12, 0.5+0.1*float64(age), w*1.3, 8, st.Roof)
		m.SetMat(MatPlank)
		for _, d := range [][2]float64{{1, 0}, {0, 1}} {
			p := v3(cx+d[0]*0.32, cy+d[1]*0.32, 0.6+0.12)
			m.Rod(p, p.Add(v3(d[0]*0.15, d[1]*0.15, 0.15)), 0.018, 0.01, 4, st.Trim)
		}
	}
	// 기둥 위 창고
	m.Begin(2)
	m.SetMat(MatBark)
	for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.Rod(v3(3.2+d[0]*0.18, 3.3+d[1]*0.18, 0.1), v3(3.2+d[0]*0.18, 3.3+d[1]*0.18, 0.32), 0.035, 0.03, 6, st.Wood.Scale(0.85))
	}
	m.SetMat(MatLog)
	m.Box(2.95, 3.05, 0.32, 3.45, 3.55, 0.65, st.Wood, st.Wood)
	m.SetMat(st.RoofM)
	m.GableX(2.95, 3.05, 3.45, 3.55, 0.65, 0.3, 0.08, st.Roof, st.Wood)
}

// ---- 동유럽: 통나무 궁(테렘) + 천막 지붕 탑(샤티오르)과 양파 꼭지 + 앞 계단 현관 ----
func tcEastEu(m *Mesh, st *ArtStyle, age int) {
	hall(m, st, age, 0.8, 0.85, 2.7, 3.0, 1.2, true)
	m.Begin(2)
	cx, cy := 3.05, 3.15
	wm := wallM(st, age)
	wall := wallOf(st, age)
	th := 1.35 + 0.15*float64(age)
	if age < 2 {
		wm, wall = MatLog, st.Wood
	}
	m.SetMat(wm)
	m.Prism(cx, cy, 0, th, 0.32, 8, wall)
	m.SetMat(MatPlank)
	m.Prism(cx, cy, th, 0.12, 0.38, 8, st.Wood.Scale(0.9))
	m.SetMat(st.RoofM)
	m.Cone(cx, cy, th+0.12, 0.95+0.1*float64(age), 0.4, 8, st.Roof)
	m.SetMat(MatMetal)
	oz := th + 0.12 + 0.95 + 0.1*float64(age)
	m.Cylinder(cx, cy, oz-0.05, 0.12, 0.06, 10, st.Wall)
	m.Onion(cx, cy, oz+0.06, 0.1, 0.24, 12, st.Roof2)
	m.Rod(v3(cx, cy, oz+0.3), v3(cx, cy, oz+0.42), 0.01, 0.006, 4, hexc(0xd8b040))
	// 앞 계단 현관(크릴초): 뾰족 박공 지붕
	if age >= 1 {
		m.Begin(2)
		x0, y0, x1, y1 := 2.7, 1.55, 3.35, 2.3
		m.SetMat(MatPlank)
		for _, p := range [][2]float64{{x1, y0}, {x1, y1}} {
			m.Rod(v3(p[0], p[1], 0.1), v3(p[0], p[1], 0.7), 0.04, 0.035, 8, st.Wood)
		}
		m.Box(x0, y0, 0.1, x1, y1, 0.22, st.Wood.Scale(0.9), st.Wood)
		m.SetMat(st.RoofM)
		m.GableX(x0, y0, x1, y1, 0.7, 0.42, 0.06, st.Roof, st.Wood)
	}
}

// ---- 중동: 둥근 돔 홀 + 높은 이완 정문 + 아치 회랑 날개 + 문명별 첨탑 ----
func tcMideast(m *Mesh, st *ArtStyle, civ *CivData, age int) {
	top := hall(m, st, age, 0.75, 0.75, 2.75, 2.85, 1.2, true)
	hh := hallH(1.2, age)
	// 회랑 날개(+y)
	if age >= 1 {
		hall(m, st, age, 0.85, 2.85, 2.75, 3.65, 0.62, false)
		arcade(m, st, 0.85, 2.85, 2.75, 3.65, 0, hallH(0.62, age)*0.75)
	}
	m.Begin(2)
	// 가운데 돔(북 위)
	cx, cy := 1.75, 1.8
	if age >= 1 {
		wm := wallM(st, age)
		m.SetMat(wm)
		dr := 0.5
		m.Prism(cx, cy, top-0.05, 0.28, dr, 16, st.Wall)
		m.SetMat(MatFlat)
		for i := 0; i < 16; i++ {
			a := float64(i) / 16 * 2 * math.Pi
			if math.Cos(a)+math.Sin(a) < -0.2 || i%2 == 1 {
				continue
			}
			p := v3(cx+math.Cos(a)*dr*1.01, cy+math.Sin(a)*dr*1.01, top+0.03)
			t := v3(-math.Sin(a)*0.03, math.Cos(a)*0.03, 0)
			m.Face(st.Win, p.Sub(t), p.Add(t), p.Add(t).Add(v3(0, 0, 0.14)), p.Sub(t).Add(v3(0, 0, 0.14)))
		}
		m.SetMat(MatTile)
		dc := st.Roof2
		if civ.Key == "eranshahr" {
			dc = hexc(0x2a7ab8) // 푸른 타일 돔
		}
		m.Lathe(cx, cy, top+0.23, dr*1.15, [][2]float64{{0, dr * 1.02}, {0.25, dr * 1.04}, {0.5, dr * 0.92}, {0.75, dr * 0.66}, {0.92, dr * 0.3}, {1, 0}}, 16, dc, false)
		m.SetMat(MatMetal)
		m.Rod(v3(cx, cy, top+0.23+dr*1.15), v3(cx, cy, top+0.4+dr*1.15), 0.014, 0.008, 4, hexc(0xd8b040))
	}
	// 이완 정문: 본관보다 높게
	iwan(m, st, 2.75, 1.8, 0.5, hh+0.45)
	// 첨탑
	switch civ.Key {
	case "osman":
		pencilMinaret(m, st, 3.35, 0.55, 2.4+0.2*float64(age))
		if age >= 3 {
			pencilMinaret(m, st, 0.55, 3.35, 2.4+0.2*float64(age))
		}
	case "eranshahr":
		for _, y := range []float64{1.2, 2.4} {
			m.SetMat(MatTile)
			mh := hh + 0.75
			m.Prism(3.0, y, 0, mh, 0.1, 12, st.Accent.Mix(st.Stone, 0.35))
			m.SetMat(MatCut)
			m.Cylinder(3.0, y, mh, 0.05, 0.14, 12, st.Stone)
			m.Cone(3.0, y, mh+0.05, 0.12, 0.08, 10, st.Roof2)
		}
		windCatcher(m, st, 0.95, 0.95, hh, 0.55)
		windCatcher(m, st, 0.95, 2.55, hh, 0.45)
	case "maghreb":
		// 마그레브식 네모 첨탑(위 작은 탑과 흉벽)
		mh := 2.4 + 0.2*float64(age)
		wall := wallOf(st, age)
		m.SetMat(wallM(st, age))
		m.Box(3.1, 0.35, 0, 3.6, 0.85, mh, wall, wall)
		m.Box(3.22, 0.47, mh, 3.48, 0.73, mh+0.32, wall, wall)
		m.SetMat(MatTile)
		m.Box(3.08, 0.33, mh-0.25, 3.62, 0.87, mh-0.18, st.Accent, st.Accent)
		m.SetMat(MatMetal)
		m.Dome(3.35, 0.6, mh+0.32, 0.12, 0.12, 10, st.Roof2)
		kasbahCrenel(m, wall, 0.75, 0.75, 2.75, 2.85, hh)
		kasbahCrenel(m, wall, 3.1, 0.35, 3.6, 0.85, mh)
	default:
		// 둥근 첨탑(발코니 둘, 꼭대기 작은 돔)
		mh := 2.4 + 0.2*float64(age)
		m.SetMat(MatCut)
		m.Cylinder(3.35, 3.3, 0, mh, 0.13, 12, st.Stone)
		for _, f := range []float64{0.62, 0.86} {
			m.Cylinder(3.35, 3.3, mh*f, 0.05, 0.19, 12, st.Stone.Scale(1.05))
		}
		m.SetMat(MatMetal)
		m.Onion(3.35, 3.3, mh, 0.14, 0.3, 12, st.Roof2)
	}
}

// ---- 남아시아: 높은 돌 기단 위 기둥 홀(만다파) + 문명별 지붕 탑·정자·탑문 ----
func tcSouthAsia(m *Mesh, st *ArtStyle, civ *CivData, age int) {
	pz := 0.18 + 0.06*float64(min(age, 3))
	m.Begin(1)
	m.SetMat(MatCut)
	m.Box(0.45, 0.45, 0.1, 3.55, 3.55, pz, st.Stone, st.Stone.Scale(1.06))
	// 앞 계단
	for k := 0; k < 3; k++ {
		f := float64(k) / 3
		m.Box(3.55, 1.6+0.0, 0.1, 3.55+0.3*(1-f), 2.4, 0.1+(pz-0.1)*(f+1/3.0), st.Stone.Scale(0.95), st.Stone)
	}
	p0 := len(m.Parts)
	top := hall(m, st, age, 1.0, 1.0, 3.0, 3.0, 1.05, true)
	liftParts(m, p0, 0, 0, pz)
	top += pz
	hh := hallH(1.05, age) + pz
	m.Begin(2)
	switch civ.Key {
	case "tamil":
		if age >= 1 {
			gopuram(m, st, 3.35, 2.0, pz, 0.7, 0.55, 1.5+0.25*float64(age))
		}
	case "rajput":
		if age >= 1 {
			shikhara(m, st, 2.0, 2.0, top-0.25, 0.48, 1.2+0.2*float64(age))
		}
	default:
		if age >= 1 {
			// 가운데 양파 돔과 네 모서리 정자(차트리)
			m.SetMat(MatCut)
			m.Cylinder(2.0, 2.0, hh, 0.25, 0.42, 14, st.Wall)
			m.SetMat(MatMetal)
			m.Onion(2.0, 2.0, hh+0.25, 0.44, 0.75, 16, st.Roof2)
			m.Rod(v3(2, 2, hh+1.0), v3(2, 2, hh+1.15), 0.014, 0.008, 4, hexc(0xd8b040))
		}
		if age >= 2 {
			for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
				chhatri(m, st, 2.0+d[0]*1.3, 2.0+d[1]*1.3, pz, 0.16)
			}
		}
	}
}

// ---- 동아시아: 관아 마당(뒤 본전, 앞 문루, 양옆 곁채, 담장) ----
func tcEastAsia(m *Mesh, st *ArtStyle, age int) {
	m.Begin(1)
	m.SetMat(MatCut)
	m.Box(0.3, 0.3, 0.1, 3.7, 3.7, 0.13, st.Stone.Scale(0.95), st.Stone.Scale(1.02))
	hall(m, st, age, 0.45, 0.75, 2.05, 3.25, 1.25, true)
	if age >= 1 {
		// 곁채
		hall(m, st, age, 2.2, 3.0, 3.0, 3.62, 0.7, false)
		hall(m, st, age, 2.2, 0.38, 3.0, 1.0, 0.7, false)
	}
	// 앞 문루(+x)
	hall(m, st, age, 3.08, 1.45, 3.62, 2.55, ternF(age >= 2, 0.95, 0.7), false)
	// 담장: 문루 양옆을 잇는 기와 얹은 낮은 담
	if age >= 1 {
		m.Begin(2)
		wm := wallM(st, age)
		wall := st.Wall
		for _, s := range [][4]float64{{3.5, 0.3, 3.62, 1.45}, {3.5, 2.55, 3.62, 3.7}} {
			m.SetMat(wm)
			m.Box(s[0], s[1], 0.1, s[2], s[3], 0.42, wall, wall)
			m.SetMat(st.RoofM)
			m.GableY(s[0]-0.03, s[1], s[2]+0.03, s[3], 0.42, 0.08, 0.04, st.Roof, wall)
		}
	}
}

// ---- 말리: 흙벽 궁(나무 말뚝 토론, 원뿔 버팀 기둥) + 가운데 높은 탑 ----
func tcSahel(m *Mesh, st *ArtStyle, age int) {
	top := hall(m, st, age, 0.75, 0.75, 2.85, 3.15, 1.15, true)
	hh := hallH(1.15, age)
	_ = top
	toron(m, st, 0.75, 0.75, 2.85, 3.15, hh)
	// 앞(+x·+y) 벽을 따라 원뿔 버팀 기둥
	m.Begin(2)
	m.SetMat(MatMud)
	wall := st.Wall.Scale(1.02)
	for _, y := range []float64{0.85, 1.55, 2.35, 3.05} {
		m.Box(2.85, y-0.07, 0, 2.97, y+0.07, hh+0.12, wall, wall)
		m.Cone(2.91, y, hh+0.12, 0.2, 0.07, 8, wall)
	}
	for _, x := range []float64{0.85, 1.8, 2.75} {
		m.Box(x-0.07, 3.15, 0, x+0.07, 3.27, hh+0.12, wall, wall)
		m.Cone(x, 3.21, hh+0.12, 0.2, 0.07, 8, wall)
	}
	// 정면 탑(젠네 대모스크처럼 위로 좁아지는 흙탑)
	if age >= 1 {
		th := hh + 0.75 + 0.2*float64(age)
		m.Lathe(3.25, 1.95, 0, th, [][2]float64{{0, 0.34}, {0.8, 0.25}, {1, 0.2}}, 4, wall, true)
		m.Cone(3.25, 1.95, th, 0.28, 0.13, 8, wall)
		m.SetMat(MatFlat)
		m.Sphere(3.25, 1.95, th+0.3, 0.035, 6, hexc(0xf0ead8)) // 꼭대기 타조알
		m.SetMat(MatBark)
		for z := 0.4; z < th-0.1; z += 0.3 {
			for _, d := range [][2]float64{{1, 0}, {0, 1}} {
				p := v3(3.25+d[0]*0.24, 1.95+d[1]*0.24, z)
				m.Rod(p, p.Add(v3(d[0]*0.1, d[1]*0.1, 0)), 0.012, 0.012, 4, st.Wood)
			}
		}
	}
}

// ---- 에티오피아: 곤다르식 돌 성채(네모 몸채 + 돔 얹은 둥근 모서리 탑 + 흉벽) ----
func tcGondar(m *Mesh, st *ArtStyle, age int) {
	h := 1.3
	top := hall(m, st, age, 0.9, 0.9, 3.0, 3.0, h, true)
	_ = top
	if age < 1 {
		return
	}
	hh := hallH(h, age)
	m.Begin(2)
	wm := wallM(st, age)
	wall := wallOf(st, age)
	for _, p := range [][2]float64{{3.0, 3.0}, {0.9, 3.0}, {3.0, 0.9}} {
		m.SetMat(wm)
		th := hh + 0.4
		if p[0] == 3.0 && p[1] == 3.0 {
			th += 0.35
		}
		m.Cylinder(p[0], p[1], 0, th, 0.3, 14, wall)
		m.Frustum(p[0], p[1], th, 0.06, 0.3, 0.33, 14, wall.Scale(1.04))
		m.SetMat(MatFlat)
		m.WinX(p[0]+0.3, p[1], th*0.55, th*0.7, 0.06, st.Win, true)
		m.SetMat(MatMud)
		m.Dome(p[0], p[1], th+0.06, 0.3, 0.3, 14, wall.Scale(0.92))
	}
	m.SetMat(wm)
	m.Crenel(0.9, 0.9, 3.0, 3.0, hh, 0.08, wall)
}

// ---- 캅카스: 돌 홀 + 팔각 북 위 원뿔 지붕(굼베트) + 앞 회랑 + 작은 종루 ----
func tcCaucasus(m *Mesh, st *ArtStyle, age int) {
	top := hall(m, st, age, 0.8, 0.85, 2.85, 3.05, 1.2, true)
	hh := hallH(1.2, age)
	_ = top
	if age >= 1 {
		m.Begin(2)
		cx, cy := 1.82, 1.95
		wm := wallM(st, age)
		m.SetMat(wm)
		dz := hh + 0.25
		m.Prism(cx, cy, hh-0.1, 0.35+0.6, 0.36, 8, st.Wall)
		m.SetMat(MatFlat)
		for i := 0; i < 8; i++ {
			a := float64(i)/8*2*math.Pi + math.Pi/8
			if math.Cos(a)+math.Sin(a) < -0.3 {
				continue
			}
			p := v3(cx+math.Cos(a)*0.335, cy+math.Sin(a)*0.335, dz+0.25)
			t := v3(-math.Sin(a)*0.025, math.Cos(a)*0.025, 0)
			m.Face(st.Win, p.Sub(t), p.Add(t), p.Add(t).Add(v3(0, 0, 0.22)), p.Sub(t).Add(v3(0, 0, 0.22)))
		}
		m.SetMat(st.RoofM)
		m.Cone(cx, cy, hh+0.85, 0.55, 0.4, 8, st.Roof)
		// 앞 회랑과 종루
		hall(m, st, age, 2.85, 1.2, 3.45, 2.7, 0.7, false)
		arcade(m, st, 2.85, 1.2, 3.45, 2.7, 0, hallH(0.7, age)*0.65)
		m.Begin(2)
		m.SetMat(wm)
		bx, by := 3.25, 3.3
		m.Box(bx-0.2, by-0.2, 0, bx+0.2, by+0.2, 1.3, st.Wall, st.Wall)
		for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			m.Box(bx+d[0]*0.15-0.04, by+d[1]*0.15-0.04, 1.3, bx+d[0]*0.15+0.04, by+d[1]*0.15+0.04, 1.62, st.Wall, st.Wall)
		}
		m.SetMat(st.RoofM)
		m.Cone(bx, by, 1.62, 0.4, 0.27, 8, st.Roof)
	}
}

// ---- 고대 그리스: 의회당(앞 기둥 현관과 박공) + 마당을 두른 주랑(스토아) + 기념 조각 ----
func tcHellenic(m *Mesh, st *ArtStyle, civ *CivData, age int) {
	h := 1.0
	hall(m, st, age, 0.7, 0.75, 2.55, 2.95, h, true)
	hh := hallH(h, age)
	if age >= 1 {
		m.Begin(2)
		colonnade(m, st, 2.55, 0.85, 2.85, hh)
		// 박공(페디먼트)
		c := st.Stone.Mix(hexc(0xfffaf0), 0.3)
		m.SetMat(MatMarble)
		m.Face(c, v3(2.92, 0.82, hh+0.05), v3(2.92, 2.88, hh+0.05), v3(2.92, 1.85, hh+0.42))
		m.SetMat(st.RoofM)
		m.GableY(2.55, 0.82, 2.92, 2.88, hh+0.05, 0.37, 0.04, st.Roof, c)
	}
	// 주랑(스토아): +y 쪽 긴 지붕 회랑
	if age >= 1 {
		m.Begin(2)
		x0, x1, yb, yf := 0.5, 3.0, 3.1, 3.62
		sh := 0.6 + 0.05*float64(age)
		c := st.Stone.Mix(hexc(0xfff6e4), 0.2)
		m.SetMat(wallM(st, age))
		m.Box(x0, yb, 0.1, x1, yb+0.12, sh, st.Wall, st.Wall)
		m.SetMat(MatMarble)
		n := 8
		for i := 0; i <= n; i++ {
			x := x0 + 0.06 + (x1-x0-0.12)*float64(i)/float64(n)
			m.Lathe(x, yf, 0.1, sh-0.1, [][2]float64{{0, 0.035}, {0.9, 0.03}, {1, 0.042}}, 10, c, true)
		}
		m.Box(x0-0.03, yb, sh, x1+0.03, yf+0.04, sh+0.05, c, c)
		m.SetMat(st.RoofM)
		m.GableX(x0-0.03, yb, x1+0.03, yf+0.04, sh+0.05, 0.18, 0.05, st.Roof, c)
	}
	// 기념 기둥 위 조각상(헤르메스 기둥 대신 단순 입상)
	if age >= 2 {
		m.Begin(2)
		m.SetMat(MatMarble)
		c := st.Stone.Mix(hexc(0xfffaf0), 0.35)
		m.Box(3.3, 0.45, 0.1, 3.6, 0.75, 0.45, c.Scale(0.95), c)
		m.SetMat(MatMetal)
		m.Lathe(3.45, 0.6, 0.45, 0.32, [][2]float64{{0, 0.06}, {0.4, 0.05}, {0.75, 0.06}, {0.85, 0.035}, {1, 0.04}}, 10, hexc(0x8a6a3a), true)
		m.Sphere(3.45, 0.6, 0.82, 0.04, 8, hexc(0x8a6a3a))
	}
}

// ---- 로마: 바실리카(높은 고창) + 앞 기둥 현관 박공 + 옆 주랑 + 기념 원주 ----
func tcRoman(m *Mesh, st *ArtStyle, age int) {
	h := 1.15
	hall(m, st, age, 0.65, 0.8, 2.75, 2.85, h, true)
	hh := hallH(h, age)
	c := st.Stone.Mix(hexc(0xfffaf0), 0.3)
	if age >= 1 {
		m.Begin(2)
		colonnade(m, st, 2.75, 1.05, 2.6, hh*0.9)
		m.SetMat(MatCut)
		m.Face(c, v3(3.12, 1.02, hh*0.9+0.05), v3(3.12, 2.63, hh*0.9+0.05), v3(3.12, 1.825, hh*0.9+0.36))
		m.SetMat(st.RoofM)
		m.GableY(2.75, 1.02, 3.12, 2.63, hh*0.9+0.05, 0.31, 0.04, st.Roof, c)
		// 옆 주랑(+y)
		hall(m, st, age, 0.7, 2.95, 2.7, 3.6, 0.6, false)
		arcade(m, st, 0.7, 2.95, 2.7, 3.6, 0, hallH(0.6, age)*0.72)
	}
	if age >= 2 {
		// 기념 원주(나선 띠)와 꼭대기 조각
		m.Begin(2)
		m.SetMat(MatMarble)
		m.Box(3.3, 3.3, 0.1, 3.62, 3.62, 0.3, c.Scale(0.95), c)
		m.Cylinder(3.46, 3.46, 0.3, 1.5, 0.09, 12, c)
		m.SetMat(MatFlat)
		for z := 0.4; z < 1.75; z += 0.14 {
			m.Lathe(3.46, 3.46, z, 0.025, [][2]float64{{0, 0.094}, {1, 0.094}}, 12, c.Scale(0.85), false)
		}
		m.SetMat(MatMetal)
		m.Lathe(3.46, 3.46, 1.8, 0.25, [][2]float64{{0, 0.05}, {0.75, 0.05}, {0.85, 0.03}, {1, 0.035}}, 10, hexc(0xb89a5a), true)
	}
}

// ---- 이집트: 탑문 둘 사이 정문 + 뒤 기둥 홀 + 오벨리스크 한 쌍 ----
func tcEgypt(m *Mesh, st *ArtStyle, age int) {
	hall(m, st, age, 0.55, 0.8, 2.6, 3.2, 0.95, true)
	stone := st.Stone
	m.Begin(2)
	ph := 1.25 + 0.15*float64(age)
	pylon(m, 2.7, 0.55, 3.45, 1.7, ph, stone)
	pylon(m, 2.7, 2.3, 3.45, 3.45, ph, stone)
	// 정문(두 탑문 사이)
	m.SetMat(MatCut)
	m.Box(2.8, 1.7, 0, 3.3, 2.3, ph*0.72, stone.Scale(0.95), stone)
	m.SetMat(MatFlat)
	m.Face(hexc(0x241c14), v3(3.301, 1.85, 0), v3(3.301, 2.15, 0), v3(3.301, 2.15, ph*0.5), v3(3.301, 1.85, ph*0.5))
	// 탑문 깃대 홈의 깃발 기둥과 채색 띠
	m.SetMat(MatPlank)
	for _, y := range []float64{0.95, 1.4, 2.6, 3.05} {
		m.Rod(v3(3.4, y, 0), v3(3.4, y, ph+0.5), 0.02, 0.015, 4, st.Wood)
	}
	m.SetMat(MatFlat)
	for _, yy := range [][2]float64{{0.7, 1.55}, {2.45, 3.3}} {
		m.Face(st.Roof2, v3(3.338, yy[0], ph*0.6), v3(3.338, yy[1], ph*0.6), v3(3.338, yy[1], ph*0.66), v3(3.338, yy[0], ph*0.66))
	}
	if age >= 1 {
		m.SetMat(MatCut)
		obelisk(m, 3.72, 1.55, 1.3+0.2*float64(age), stone.Mix(hexc(0xd8a080), 0.25))
		obelisk(m, 3.72, 2.45, 1.3+0.2*float64(age), stone.Mix(hexc(0xd8a080), 0.25))
	}
}

// ---- 메소포타미아·아나톨리아: 흙벽돌 궁(층진 흉벽) + 탑 둘 사이 높은 성문 + 나라별 장식 ----
func tcMesopotamia(m *Mesh, st *ArtStyle, civ *CivData, age int) {
	h := 1.1
	hall(m, st, age, 0.7, 0.7, 2.7, 3.2, h, true)
	hh := hallH(h, age)
	wall := wallOf(st, age)
	m.Begin(2)
	kasbahCrenel(m, wall, 0.7, 0.7, 2.7, 3.2, hh)
	// 성문: 앞(+x)으로 나온 두 탑과 아치 통로
	gh := hh + 0.35
	m.SetMat(wallM(st, age))
	for _, y := range []float64{1.25, 2.65} {
		m.Box(2.7, y-0.3, 0, 3.35, y+0.3, gh, wall, wall)
		kasbahCrenel(m, wall, 2.7, y-0.3, 3.35, y+0.3, gh)
	}
	m.Box(2.7, 1.55, 0, 3.2, 2.35, gh-0.25, wall, wall)
	gate := st.Roof2 // 유약 벽돌(바빌로니아 푸른 문)
	if civ.Key != "babylon" {
		gate = wall.Scale(0.92)
	}
	m.SetMat(MatTile)
	m.Face(gate, v3(3.205, 1.55, 0), v3(3.205, 2.35, 0), v3(3.205, 2.35, gh-0.25), v3(3.205, 1.55, gh-0.25))
	for _, y := range []float64{0.95, 2.35} {
		m.Face(gate, v3(3.355, y, gh*0.3), v3(3.355, y+0.6, gh*0.3), v3(3.355, y+0.6, gh*0.75), v3(3.355, y, gh*0.75))
	}
	m.SetMat(MatFlat)
	m.Face(hexc(0x241a12), v3(3.21, 1.75, 0), v3(3.21, 2.15, 0), v3(3.21, 2.15, gh*0.5), v3(3.21, 1.95, gh*0.62), v3(3.21, 1.75, gh*0.5))
	if civ.Key == "babylon" || civ.Key == "sumer" {
		// 노란 사자·용 띠(유약 벽돌 무늬)
		for _, y := range []float64{1.0, 1.2, 2.5, 2.7} {
			m.Face(hexc(0xe0b040), v3(3.358, y-0.06, gh*0.48), v3(3.358, y+0.06, gh*0.48), v3(3.358, y+0.06, gh*0.6), v3(3.358, y-0.06, gh*0.6))
		}
	}
	switch civ.Key {
	case "ashur":
		lamassu(m, 3.55, 1.35, st.Stone)
		lamassu(m, 3.55, 2.55, st.Stone)
	case "hatti":
		lion(m, 3.5, 1.4, 0, st.Stone)
		lion(m, 3.5, 2.5, 0, st.Stone)
	}
	if civ.Key == "sumer" && age >= 2 {
		// 뒤 작은 지구라트
		m.SetMat(MatBrick)
		for i := 0; i < 3; i++ {
			f := float64(i) * 0.14
			m.Box(0.3+f, 0.3+f, float64(i)*0.22, 1.1-f, 1.1-f, float64(i+1)*0.22+hh*0.6, st.Stone, st.Stone.Scale(1.05))
		}
	}
}

// ---- 아케메네스: 높은 기단과 두 갈래 계단 위 기둥 홀(아파다나), 앞 불 제단 ----
func tcApadana(m *Mesh, st *ArtStyle, age int) {
	pz := 0.28 + 0.06*float64(min(age, 3))
	stone := st.Stone
	m.Begin(1)
	m.SetMat(MatCut)
	m.Box(0.4, 0.4, 0.1, 3.4, 3.6, pz, stone, stone.Scale(1.05))
	// 두 갈래 계단(+x)
	for _, y := range []float64{1.1, 2.6} {
		for k := 0; k < 4; k++ {
			f := float64(k) / 4
			m.Box(3.4, y-0.25, 0.1, 3.4+0.38*(1-f), y+0.25, 0.1+(pz-0.1)*(f+0.25), stone.Scale(0.95), stone)
		}
	}
	p0 := len(m.Parts)
	hall(m, st, age, 0.7, 0.7, 2.6, 3.3, 1.15, true)
	if age >= 1 {
		m.Begin(2)
		colonnade(m, st, 2.6, 0.75, 3.25, hallH(1.15, age)+0.05)
	}
	liftParts(m, p0, 0, 0, pz-0.05)
	if age >= 1 {
		m.Begin(2)
		fireAltar(m, 3.6, 1.85, stone)
	}
}

// ---- 레반트: 평지붕 상관 + 이집트풍 코니스 탑 + (팔미라) 기둥 거리 ----
func tcLevant(m *Mesh, st *ArtStyle, civ *CivData, age int) {
	hall(m, st, age, 0.65, 0.75, 2.6, 3.05, 1.05, true)
	wall := wallOf(st, age)
	m.Begin(2)
	m.SetMat(wallM(st, age))
	th := 1.7 + 0.2*float64(age)
	m.Box(2.8, 0.45, 0, 3.45, 1.1, th, wall, wall)
	c := st.Stone.Mix(hexc(0xfff4dc), 0.15)
	m.Face(c, v3(3.45, 0.45, th-0.05), v3(3.45, 1.1, th-0.05), v3(3.51, 1.16, th+0.08), v3(3.51, 0.39, th+0.08))
	m.Face(c, v3(2.8, 1.1, th-0.05), v3(3.45, 1.1, th-0.05), v3(3.51, 1.16, th+0.08), v3(2.74, 1.16, th+0.08))
	m.Box(2.74, 0.39, th+0.08, 3.51, 1.16, th+0.12, c, c)
	opening(m, st, wface{'x', 3.45}, 0.78, th*0.55, th*0.72, 0.1, false, false)
	if civ.Key == "palmyra" && age >= 1 {
		// 기둥 거리(+y 앞)와 기둥 위 받침
		m.SetMat(MatCut)
		for i := 0; i < 7; i++ {
			x := 0.6 + float64(i)*0.42
			m.Lathe(x, 3.5, 0.1, 0.95, [][2]float64{{0, 0.05}, {0.9, 0.045}, {1, 0.06}}, 10, c, true)
			m.Box(x-0.06, 3.44, 0.62, x+0.06, 3.47, 0.7, c, c)
		}
		m.Box(0.55, 3.42, 1.05, 3.15, 3.58, 1.12, c, c)
	} else if age >= 1 {
		// 항구 상관의 나무 차양과 항아리
		m.SetMat(MatCloth)
		aw := st.Roof2.Mix(hexc(0xe8dcc0), 0.4)
		m.Face(aw, v3(0.8, 3.05, 0.75), v3(2.5, 3.05, 0.75), v3(2.5, 3.6, 0.55), v3(0.8, 3.6, 0.55))
		m.SetMat(MatPlank)
		for _, x := range []float64{0.8, 2.5} {
			m.Rod(v3(x, 3.6, 0.1), v3(x, 3.6, 0.55), 0.02, 0.02, 4, st.Wood)
		}
	}
}

// ---- 미노아: 층층 궁(아래가 가는 붉은 기둥 주랑) + 지붕 위 황소 뿔 장식 ----
func tcMinoan(m *Mesh, st *ArtStyle, age int) {
	hall(m, st, age, 0.6, 0.7, 2.5, 3.2, 1.05, true)
	hh := hallH(1.05, age)
	hall(m, st, age, 1.0, 1.1, 2.1, 2.6, 1.6, false)
	if age >= 1 {
		m.Begin(2)
		colonnade(m, st, 2.5, 0.8, 3.1, hh)
	}
	m.Begin(2)
	m.SetMat(MatCut)
	c := st.Stone.Mix(hexc(0xfff4e8), 0.3)
	for _, p := range [][2]float64{{0.8, 2.95}, {2.3, 0.9}, {2.3, 2.95}} {
		z := hh + 0.1
		m.Box(p[0]-0.08, p[1]-0.03, z, p[0]+0.08, p[1]+0.03, z+0.04, c, c)
		for _, d := range []float64{-1, 1} {
			m.Rod(v3(p[0]+d*0.06, p[1], z+0.04), v3(p[0]+d*0.09, p[1], z+0.16), 0.022, 0.012, 5, c)
		}
	}
	if age >= 2 {
		labrys(m, 3.4, 3.4, 0, 1.0, hexc(0xd8b040))
	}
}

// ---- 야마토: 높은 마루 위 신전식 궁(지기·가쓰오기) + 앞 도리이 + 울타리 ----
func tcYamato(m *Mesh, st *ArtStyle, age int) {
	m.Begin(1)
	m.SetMat(MatBark)
	x0, y0, x1, y1 := 0.8, 1.0, 2.9, 3.0
	fz := 0.35
	for _, x := range []float64{x0, (x0 + x1) / 2, x1} {
		for _, y := range []float64{y0, y1} {
			m.Rod(v3(x, y, 0.1), v3(x, y, fz), 0.04, 0.04, 6, st.Wood)
		}
	}
	m.SetMat(MatPlank)
	m.Box(x0-0.12, y0-0.12, fz, x1+0.12, y1+0.12, fz+0.05, st.Wood, st.Wood.Scale(1.1))
	p0 := len(m.Parts)
	hall(m, st, age, x0, y0, x1, y1, 0.85, true)
	liftParts(m, p0, 0, 0, fz)
	// 앞 계단과 도리이
	m.Begin(2)
	m.SetMat(MatPlank)
	m.Box(x1+0.12, 1.75, 0.1, x1+0.45, 2.25, fz*0.5, st.Wood, st.Wood)
	m.SetMat(MatCut)
	torii(m, 3.55, 2.0, 0.95, hexc(0xb83a24))
	// 울타리(다마가키)
	m.SetMat(MatPlank)
	for t := 0.4; t < 3.6; t += 0.2 {
		m.Rod(v3(t, 3.65, 0.1), v3(t, 3.65, 0.42), 0.015, 0.015, 4, st.Wood)
		if t < 1.6 || t > 2.4 {
			m.Rod(v3(3.65, t, 0.1), v3(3.65, t, 0.42), 0.015, 0.015, 4, st.Wood)
		}
	}
}

// ---- 동선·고조선·상·고대 인도: 다진 흙 기단 위 큰 집 + 앞 상징물(청동북·솥·탑문) ----
func tcAncEast(m *Mesh, st *ArtStyle, civ *CivData, age int) {
	pz := 0.22
	m.Begin(1)
	m.SetMat(MatMud)
	m.Box(0.5, 0.5, 0.1, 3.4, 3.5, pz, st.Wall.Scale(0.85), st.Wall.Scale(0.95))
	p0 := len(m.Parts)
	hall(m, st, age, 0.85, 0.9, 2.85, 3.1, 1.0, true)
	liftParts(m, p0, 0, 0, pz-0.1)
	m.Begin(2)
	switch st.Key {
	case "dongson":
		bronzeDrum(m, 3.45, 2.0, 0.1, 0.18, 0.22, hexc(0x8a6a3a))
	case "eastasia_anc":
		ding(m, 3.45, 2.0, 0.1, 0.22, hexc(0x5a7a5a))
	case "india_anc":
		torana(m, 3.55, 2.0, 1.1, st.Stone)
		// 작은 탑(스투파)과 둘레 난간
		m.SetMat(MatCut)
		m.Cylinder(3.3, 3.3, 0.1, 0.12, 0.26, 14, st.Stone)
		m.Dome(3.3, 3.3, 0.22, 0.24, 0.24, 14, st.Stone.Scale(1.05))
		m.Box(3.26, 3.26, 0.46, 3.34, 3.34, 0.56, st.Stone, st.Stone)
		vedika(m, 3.3, 3.3, 0.34, 0.2, st.Stone)
	}
}
