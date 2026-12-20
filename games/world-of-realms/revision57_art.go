package main

import "math"

// 비교 시트 안에서만 잠시 끈다. 실제 게임의 규칙·저장·생산 조건에는 관여하지 않는다.
var revision57ArtEnabled = true

func revision57UnitStyle(u *UnitData, st *ArtStyle) *ArtStyle {
	if !revision57ArtEnabled {
		return st
	}
	key := ""
	if u.ID == 9630 {
		key = "haedong"
	} else if u.ID == 9631 {
		key = "osman"
	}
	if c := GD.CivByKey[key]; c != nil {
		return styleOf(c)
	}
	return st
}

// 기존 유닛 ID와 무관한 일반 병종의 외형은 그대로 둔다.
func revision57UnitLook(u *UnitData, l *Look, st *ArtStyle) {
	if !revision57ArtEnabled {
		return
	}
	switch u.ID {
	case 232, 534: // 갤로글래스: 사슬 갑옷, 두 손으로 쥔 긴 도끼
		l.Mount, l.Weapon, l.Offhand, l.Shield = MFoot, WAxe, WNone, 0
		l.Helm, l.Armor, l.Bare, l.HasPnt, l.Cape = HelmNasal, .48, false, false, true
		l.WLen = 1.12
	case 282, 556: // 맘루크: 말 위의 중장 돌격병
		l.Mount, l.Weapon, l.Shield, l.Helm = MHorse, WScimitar, 1, HelmTurban
		l.Armor, l.Barding, l.Bare, l.Robe = .78, true, false, false
	case 1751, 1753: // 프라티하라: 마갑과 큰 방패를 갖춘 중기병
		l.Mount, l.Weapon, l.Shield, l.Helm = MHorse, WScimitar, 3, HelmTurban
		l.Armor, l.Barding, l.Bare, l.Robe = .86, true, false, false
	case 1790, 1792: // 첸투리온: 기마가 아닌 방패 보병
		l.Mount, l.Weapon, l.Shield, l.Helm = MFoot, WSword, 3, HelmRoman
		l.Armor, l.Plume, l.Cape, l.Barding = .88, true, true, false
	case 755, 757, 886, 887: // 훈족 철퇴 기병(성/기마 훈련장 별칭 모두)
		l.Mount, l.Weapon, l.Shield, l.Helm = MHorse, WMace, 1, HelmConical
		l.Armor, l.WLen = .48, 1.12
	case 9630:
		l.Ship, l.Siege, l.Cart, l.Tier = "galley", "", "", 2
	case 9631: // 근위 기사의 중장 말 + 오스만 투구·원형 방패·곡도
		l.Mount, l.Weapon, l.Shield, l.Helm = MHorse, WScimitar, 1, HelmTurban
		l.Armor, l.Barding, l.Elite, l.Tier, l.EA = .95, true, true, 3, eaNone
	}
	if u.ID < 9270 || u.ID > 9297 {
		return
	}
	// 고대 고유 병종은 고대 복식 위에 역할별 장비만 얹는다.
	*l = Look{Scale: 1, Mount: MFoot, Helm: HelmNone, Tier: 1, Elite: u.ID%2 == 1}
	if l.Elite {
		l.Tier = 2
	}
	switch u.ID / 2 {
	case 9270 / 2: // 테베 신성대
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Cape = WSpear, 4, HelmCorinth, .76, true
		l.WLen = 1.2
	case 9272 / 2: // 메자이 정찰병: 경장 창·작은 가죽 방패
		l.Weapon, l.Shield, l.Armor, l.Bare = WJavelin, 5, .05, true
	case 9274 / 2: // 성벽 궁수: 긴 활과 비늘 갑옷
		l.Weapon, l.Helm, l.Armor = WLongbow, HelmConical, .42
	case 9276 / 2: // 아시리아 공성 공병: 연장과 등짐 사다리
		l.Weapon, l.Helm, l.Armor = WTool, HelmConical, .38
	case 9278 / 2: // 수메르 4륜 전투 수레: 기존 오나거·통바퀴 모형
		l.Cart, l.Weapon, l.Shield, l.Armor = "chariot", WSpear, 3, .26
	case 9280 / 2: // 히타이트 중전차: 3인승·6살 바퀴
		l.Cart, l.Weapon, l.Shield, l.Helm, l.Armor = "chariot", WSpear, 5, HelmCrest, .65
	case 9282 / 2: // 미노아의 8자 방패
		l.Weapon, l.Shield, l.Helm, l.Armor = WSpear, 7, HelmBoar, .22
	case 9284 / 2: // 티레 화공 수비병: 횃불·방패와 허리의 화공 항아리
		l.Weapon, l.Shield, l.Helm, l.Armor = WTorch, 4, HelmConical, .3
	case 9286 / 2: // 발레아레스 물매병
		l.Weapon, l.Shield, l.Armor, l.Bare = WSling, 0, .08, true
	case 9288 / 2: // 상나라 과 보병
		l.Weapon, l.Shield, l.Helm, l.Armor = WGe, 3, HelmShang, .45
	case 9290 / 2: // 고조선 세형동검 전사
		l.Weapon, l.Shield, l.Helm, l.Armor = WBronzeDagger, 1, HelmNone, .3
	case 9292 / 2: // 꼬로아 쇠뇌병: 연노가 아닌 단발 쇠뇌
		l.Weapon, l.Shield, l.Helm, l.Armor = WCrossbow, 0, HelmNone, .2
	case 9294 / 2: // 고분 시대 갑주 보병: 어두운 철판·차양 투구·직검
		l.Weapon, l.Shield, l.Helm, l.Armor = WSword, 3, HelmMabizashi, .82
		l.WLen = .86
	case 9296 / 2: // 팔미라 단봉 낙타병
		l.Mount, l.Weapon, l.Shield, l.Helm, l.Armor = MCamel, WSpear, 1, HelmHood, .4
	}
}

func revision57UnitDecoration(m *Mesh, u *UnitData, st *ArtStyle, l Look, pc RGB) {
	if !revision57ArtEnabled {
		return
	}
	switch u.ID {
	case 9276, 9277, 9284, 9285, 9286, 9287:
	default:
		return
	}
	m.Begin(1)
	switch u.ID {
	case 9276, 9277:
		// 등에 멘 짧은 사다리와 공구함. 움직이는 팔과 겹치지 않는 몸 뒤쪽이다.
		m.SetMat(MatPlank)
		wood := hexc(0x745134)
		for _, y := range []float64{-.065, .065} {
			m.Rod(v3(-.105, y, .14), v3(-.145, y, .69), .011, .011, 5, wood)
		}
		for i := 0; i < 5; i++ {
			z := .21 + float64(i)*.09
			x := -.11 - (z-.14)*.07
			m.Rod(v3(x, -.065, z), v3(x, .065, z), .009, .009, 4, wood.Scale(1.15))
		}
		m.Box(-.13, .075, .2, -.045, .13, .29, wood.Scale(.8), wood)
	case 9284, 9285:
		m.SetMat(MatMud)
		m.Lathe(-.035, .12, .21, .12, [][2]float64{{0, .025}, {.2, .043}, {.65, .04}, {.82, .018}, {1, .018}}, 8, hexc(0x8c492d), true)
		m.SetMat(MatCloth)
		m.Rod(v3(-.035, .12, .33), v3(-.015, .12, .355), .007, .005, 4, hexc(0xd6c29a))
	case 9286, 9287:
		m.SetMat(MatCloth)
		m.Sphere(-.035, .11, .27, .045, 7, hexc(0x8c6a46))
	}
}

// rev57FortKit는 기존 기본 도형으로 작은 성벽·문·회랑을 조합하는 도구다.
// 문명별 평면·높이·지붕·방어 구조는 아래의 개별 설계에 남겨 둔다.
type rev57FortKit struct {
	m          *Mesh
	st         *ArtStyle
	wall, roof RGB
	mat        Mat
}

func (f rev57FortKit) block(x0, y0, x1, y1, z, h float64) {
	f.m.Begin(1)
	f.m.SetMat(f.mat)
	f.m.Box(x0, y0, z, x1, y1, z+h, f.wall, f.wall.Scale(1.08))
}

func (f rev57FortKit) curtain(x0, y0, x1, y1, z, h, width float64, cren bool) {
	m := f.m
	m.Begin(1)
	m.SetMat(f.mat)
	a, b := v3(x0, y0, z), v3(x1, y1, z)
	n := v3(-(y1 - y0), x1-x0, 0).Norm().Mul(width / 2)
	pts := []V3{a.Add(n), b.Add(n), b.Sub(n), a.Sub(n)}
	for i := 0; i < 4; i++ {
		p, q := pts[i], pts[(i+1)%4]
		m.Face(f.wall, p, q, q.Add(v3(0, 0, h)), p.Add(v3(0, 0, h)))
	}
	m.Face(f.wall.Scale(1.08), pts[0].Add(v3(0, 0, h)), pts[1].Add(v3(0, 0, h)), pts[2].Add(v3(0, 0, h)), pts[3].Add(v3(0, 0, h)))
	if cren {
		num := max(2, int(b.Sub(a).Len()/.26))
		for i := 0; i < num; i++ {
			p := lerp3(a, b, (float64(i)+.5)/float64(num))
			m.Box(p.X-.065, p.Y-.065, z+h, p.X+.065, p.Y+.065, z+h+.16, f.wall, f.wall.Scale(1.08))
		}
	}
}

func (f rev57FortKit) rect(x0, y0, x1, y1, z, h, w float64) {
	f.curtain(x0, y0, x1, y0, z, h, w, true)
	f.curtain(x0, y0, x0, y1, z, h, w, true)
	f.curtain(x1, y0, x1, y1, z, h, w, true)
	cx := (x0 + x1) / 2
	f.curtain(x0, y1, cx-.3, y1, z, h, w, true)
	f.curtain(cx+.3, y1, x1, y1, z, h, w, true)
}

func (f rev57FortKit) ring(cx, cy, rx, ry, z, h, w float64, n int, cren bool) {
	for i := 0; i < n; i++ {
		if i == n/4 { // 동남쪽 출입구
			continue
		}
		a, b := float64(i)*2*math.Pi/float64(n), float64(i+1)*2*math.Pi/float64(n)
		f.curtain(cx+rx*math.Cos(a), cy+ry*math.Sin(a), cx+rx*math.Cos(b), cy+ry*math.Sin(b), z, h, w, cren)
	}
}

func (f rev57FortKit) tower(x, y, z, h, r float64, round, roof bool) {
	m := f.m
	m.Begin(2)
	m.SetMat(f.mat)
	if round {
		m.Cylinder(x, y, z, h, r, 12, f.wall)
		m.Cylinder(x, y, z+h-.05, .13, r*1.1, 12, f.wall.Scale(1.07))
		if !roof {
			for i := 0; i < 8; i++ {
				a := float64(i) * math.Pi / 4
				px, py := x+math.Cos(a)*r*.9, y+math.Sin(a)*r*.9
				m.Box(px-.07, py-.07, z+h+.08, px+.07, py+.07, z+h+.22, f.wall, f.wall)
			}
		}
	} else {
		f.block(x-r, y-r, x+r, y+r, z, h)
		if !roof {
			m.Crenel(x-r, y-r, x+r, y+r, z+h, .075, f.wall)
		}
	}
	if roof {
		m.SetMat(MatThatch)
		m.Pyramid(x-r-.08, y-r-.08, x+r+.08, y+r+.08, z+h, r*.85, f.roof)
	}
	m.SetMat(MatFlat)
	m.WinY(y+r+.002, x, z+h*.54, z+h*.8, .065, hexc(0x33271f), false)
}

func (f rev57FortKit) gate(x, y, z, h, w float64, arch bool) {
	f.block(x-w/2-.19, y-.17, x-w/2, y+.17, z, h)
	f.block(x+w/2, y-.17, x+w/2+.19, y+.17, z, h)
	f.block(x-w/2-.19, y-.17, x+w/2+.19, y+.17, z+h-.19, .19)
	f.m.SetMat(MatPlank)
	f.m.Box(x-w/2, y+.02, z, x+w/2, y+.035, z+h-.2, f.st.Wood.Scale(.65), f.st.Wood)
	if arch {
		f.m.SetMat(MatFlat)
		f.m.WinY(y+.175, x, z+.03, z+h-.2, w*.82, hexc(0x2b211a), true)
	}
}

func (f rev57FortKit) hall(x0, y0, x1, y1, z, h, pitch float64, mat Mat) {
	f.block(x0, y0, x1, y1, z, h)
	f.m.Begin(2)
	f.m.SetMat(mat)
	f.m.GableX(x0, y0, x1, y1, z+h, pitch, .1, f.roof, f.wall)
	f.m.SetMat(MatFlat)
	f.m.WinX(x1+.002, (y0+y1)/2, z+.03, z+h*.72, .22, hexc(0x35271e), false)
}

func (f rev57FortKit) columns(x0, y, x1, z, h float64, n int, col RGB) {
	f.m.Begin(2)
	f.m.SetMat(MatCut)
	for i := 0; i < n; i++ {
		x := x0 + (x1-x0)*float64(i)/float64(max(n-1, 1))
		f.m.Cylinder(x, y, z, h, .065, 8, col)
		f.m.Box(x-.1, y-.1, z+h-.04, x+.1, y+.1, z+h+.04, col, col)
	}
	f.m.Box(x0-.12, y-.13, z+h+.03, x1+.12, y+.13, z+h+.17, col, col)
}

func (f rev57FortKit) stairs(x0, y0, w, length, z, h float64, n int) {
	f.m.Begin(0)
	f.m.SetMat(f.mat)
	for i := 0; i < n; i++ {
		y := y0 + float64(i)*length/float64(n)
		top := z + h*(1-float64(i)/float64(n))
		f.m.Box(x0, y, z, x0+w, y+length/float64(n)+.01, top, f.wall, f.wall.Scale(1.1))
	}
}

func (f rev57FortKit) stakes(cx, cy, rx, ry, z, h float64, n int) {
	f.m.Begin(1)
	f.m.SetMat(MatPlank)
	for i := 0; i < n; i++ {
		if i == n/4 || i == n/4+1 {
			continue
		}
		a := float64(i) * 2 * math.Pi / float64(n)
		x, y := cx+rx*math.Cos(a), cy+ry*math.Sin(a)
		f.m.Rod(v3(x, y, z), v3(x, y, z+h), .045, .035, 5, f.st.Wood)
		f.m.Cone(x, y, z+h, .12, .035, 5, f.st.Wood.Scale(1.1))
	}
}

// 모든 고대 성은 같은 생산 건물 BCastle이며, 여기서는 외형만 교체한다.
// 유적의 축소 복제가 아니라 시대의 재료와 방어 평면을 이용한 게임용 재구성이다.
func revision57Fortress(m *Mesh, civ *CivData, st *ArtStyle, pc RGB) bool {
	if !revision57ArtEnabled || civ == nil || civ.Ancient == 0 {
		return false
	}
	f := rev57FortKit{m: m, st: st, wall: st.Wall, roof: st.Roof, mat: MatStone}
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.08, .08, 0, 3.92, 3.92, .08, hexc(0x8b7956), hexc(0xa89670))
	switch civ.Key {
	case "roma": // 정방형 카스트룸, 기와 망루와 넓은 중앙문
		f.wall, f.roof, f.mat = hexc(0xc0b49c), hexc(0x9f4a32), MatCut
		f.rect(.38, .48, 3.62, 3.58, .08, .85, .22)
		for _, p := range [][2]float64{{.4, .5}, {3.6, .5}, {.4, 3.5}, {3.6, 3.5}} {
			f.tower(p[0], p[1], .08, 1.4, .27, false, true)
		}
		f.gate(2, 3.59, .08, 1.28, .65, true)
		f.hall(1.08, .82, 2.9, 1.8, .08, 1.15, .35, MatTile)
		f.columns(1.15, 2.0, 2.85, .08, .75, 5, f.wall)
	case "athens": // 암반 위의 불규칙 높은 성벽과 작은 주랑
		f.wall, f.roof, f.mat = hexc(0xd3cabc), hexc(0xa65a40), MatCut
		m.SetMat(MatRock)
		m.Lathe(1.95, 1.85, .05, .7, [][2]float64{{0, 1.87}, {.5, 1.65}, {1, 1.42}}, 7, hexc(0x8e8a76), true)
		f.ring(1.95, 1.85, 1.43, 1.35, .65, .66, .24, 7, true)
		f.tower(.78, 1.05, .48, 1.25, .3, false, false)
		f.hall(1.25, 1.05, 2.78, 1.95, .73, .85, .28, MatTile)
		f.columns(1.2, 2.12, 2.85, .73, .68, 5, f.wall)
		f.stairs(1.58, 2.95, .7, .85, .08, .64, 8)
	case "lakedaimon": // 낮은 석축과 길게 나란한 병영
		f.wall, f.roof = hexc(0x92917b), hexc(0x854333)
		f.rect(.3, .45, 3.7, 3.55, .08, .57, .32)
		f.hall(.65, .75, 3.35, 1.5, .08, .82, .32, MatTile)
		f.hall(.65, 1.85, 2.65, 2.55, .08, .67, .28, MatTile)
		f.tower(3.45, 2.95, .08, 1.25, .28, false, true)
		f.gate(2, 3.55, .08, .83, .6, false)
	case "makedon": // 원형 쌍문탑과 뒤쪽 높은 왕성
		f.wall, f.roof, f.mat = hexc(0xbcb5a2), hexc(0x7f4a42), MatCut
		f.rect(.45, .45, 3.55, 3.5, .08, 1, .23)
		f.tower(1.35, 3.35, .08, 1.55, .37, true, false)
		f.tower(2.65, 3.35, .08, 1.55, .37, true, false)
		f.gate(2, 3.51, .08, 1.03, .6, true)
		f.block(.9, .75, 3.1, 1.9, .08, .55)
		f.hall(1.08, .86, 2.92, 1.78, .63, 1.05, .42, MatTile)
		f.tower(.58, .58, .08, 1.6, .3, false, false)
	case "hellas": // 삼각형 미케네식 거석 성채와 메가론
		f.wall, f.roof = hexc(0xb6ae93), hexc(0x9a4b34)
		f.curtain(.38, 3.45, 1.6, .35, .08, 1.02, .42, true)
		f.curtain(1.6, .35, 3.65, 3.45, .08, 1.02, .42, true)
		f.curtain(.38, 3.45, 1.42, 3.45, .08, 1.02, .42, true)
		f.curtain(2.12, 3.45, 3.65, 3.45, .08, 1.02, .42, true)
		f.gate(1.77, 3.46, .08, 1.36, .7, false)
		f.hall(1.22, 1.55, 2.5, 2.4, .08, 1.12, .4, MatTile)
		f.columns(1.2, 2.6, 2.55, .08, .8, 3, f.wall)
		if st.Age >= 2 {
			f.mat = MatCut
			for _, x := range []float64{.68, 3.32} {
				f.tower(x, 3.31, .08, 1.44, .303, false, true)
			}
			m.SetMat(MatTile)
			m.GableX(1.25, 3.11, 2.27, 3.76, 1.46, .27, .06, terraTil, f.wall)
			m.SetMat(MatCut)
			for _, x := range []float64{1.29, 2.25} {
				m.Box(x-.08, 3.21, 1.06, x+.08, 3.68, 1.46, f.wall, f.wall)
			}
		}
	case "thracia": // 타원형 토루·목책, 한쪽에 돌 망루
		f.wall, f.roof, f.mat = hexc(0x8d7b57), hexc(0xa18c57), MatMud
		f.ring(2, 1.9, 1.6, 1.35, .08, .42, .45, 12, false)
		f.stakes(2, 1.9, 1.58, 1.33, .46, .58, 42)
		f.hall(.9, 1.15, 2.9, 2.1, .08, .75, .65, MatThatch)
		f.mat, f.wall = MatStone, hexc(0x8d8e7f)
		f.tower(3.25, 2.75, .08, 1.5, .35, false, true)
	case "achaemenid": // 세 단 기단과 계단형 여장, 열주 전면
		f.wall, f.roof, f.mat = hexc(0xb9a58b), hexc(0x8c6f49), MatCut
		f.block(.22, .4, 3.78, 3.5, .08, .3)
		f.block(.42, .55, 3.58, 3.1, .38, .28)
		f.rect(.55, .65, 3.45, 3.05, .66, .85, .24)
		for _, p := range [][2]float64{{.62, .72}, {3.38, .72}, {.62, 2.96}, {3.38, 2.96}} {
			f.tower(p[0], p[1], .66, 1.15, .27, false, false)
		}
		f.block(1.05, .95, 2.95, 1.88, .66, 1.1)
		f.columns(1.12, 2.12, 2.88, .66, .95, 5, hexc(0xd3c4a8))
		f.stairs(1.55, 3.1, .9, .75, .08, .58, 8)
	case "AncPersians": // 구 저장용 메디아식 다중 단 성벽
		f.wall, f.mat = hexc(0xb88d64), MatMud
		for i := 0; i < 3; i++ {
			a := float64(i) * .38
			f.rect(.3+a, .3+a, 3.7-a, 3.7-a, .08+float64(i)*.38, .55, .25)
		}
		f.tower(1.7, 1.5, .08, 2.05, .48, false, false)
	case "kemet": // 부헨 계열의 두꺼운 진흙 벽돌 요새와 기울어진 문탑
		f.wall, f.mat = hexc(0xc5a36b), MatMud
		f.rect(.42, .42, 3.58, 3.55, .08, 1.02, .38)
		for _, p := range [][2]float64{{.48, .48}, {3.5, .48}, {.48, 3.45}, {3.5, 3.45}} {
			f.tower(p[0], p[1], .08, 1.42, .33, false, false)
		}
		m.Begin(2)
		pylon(m, 1.05, 3.05, 1.7, 3.72, 1.52, f.wall)
		pylon(m, 2.3, 3.05, 2.95, 3.72, 1.52, f.wall)
		f.gate(2, 3.53, .08, 1.08, .6, false)
		f.block(1.0, .85, 2.96, 1.8, .08, .9)
		for _, x := range []float64{.9, 1.5, 2.1, 2.7, 3.3} {
			f.block(x-.08, .18, x+.08, .65, .08, .98)
		}
	case "ashur": // 높고 긴 궁성, 쌍 문탑과 라마수
		f.wall, f.mat = hexc(0xb69772), MatBrick
		f.rect(.35, .45, 3.65, 3.5, .08, 1.2, .32)
		f.tower(.4, .52, .08, 1.75, .3, false, false)
		f.tower(3.6, .52, .08, 1.75, .3, false, false)
		f.tower(1.13, 3.4, .08, 1.8, .36, false, false)
		f.tower(2.87, 3.4, .08, 1.8, .36, false, false)
		f.gate(2, 3.53, .08, 1.38, .7, true)
		f.block(.95, .9, 3.05, 1.88, .08, 1.6)
		m.Begin(2)
		lamassu(m, 1.55, 3.63, hexc(0xd1c4ab))
		lamassu(m, 2.38, 3.63, hexc(0xd1c4ab))
	case "babylon": // 청색 유약 성문과 황토 벽돌 부벽
		f.wall, f.mat = hexc(0xb99a68), MatBrick
		f.rect(.3, .5, 3.7, 3.45, .08, .95, .3)
		for _, x := range []float64{.4, 1.05, 2.95, 3.6} {
			f.tower(x, .57, .08, 1.5, .22, false, false)
		}
		for _, y := range []float64{1.2, 1.9, 2.6, 3.3} {
			f.block(.14, y-.1, .49, y+.1, .08, 1.12)
			f.block(3.51, y-.1, 3.86, y+.1, .08, 1.12)
		}
		f.block(1.25, 1.02, 2.85, 2.05, .08, .98)
		blue := f
		blue.wall = hexc(0x336482)
		blue.mat = MatTile
		blue.tower(1.22, 3.36, .08, 1.65, .34, false, false)
		blue.tower(2.78, 3.36, .08, 1.65, .34, false, false)
		blue.gate(2, 3.52, .08, 1.3, .68, true)
		m.SetMat(MatFlat)
		for _, s := range []float64{-1, 1} {
			for i, z := range []float64{.39, .76, 1.13} {
				glazedBeast(m, 2+.78*s, 3.718, z, .51, s, i == 1, ternRGB(i == 1, cWhite, cGold))
			}
		}
	case "sumer": // 타원 진흙 성벽과 높은 백색 계단 성소
		f.wall, f.mat = hexc(0xa98759), MatMud
		f.ring(2, 2, 1.65, 1.45, .08, .85, .35, 12, true)
		f.block(1.03, .78, 2.97, 2.35, .08, .55)
		f.block(1.23, .93, 2.77, 2.15, .63, .45)
		f.stairs(1.65, 2.15, .7, .95, .08, 1.0, 9)
		f.wall = hexc(0xd8cdb3)
		f.block(1.4, 1.03, 2.6, 1.9, 1.08, .68)
	case "hatti": // 경사진 거석 기단과 돌출 사각 문탑
		f.wall = hexc(0x999b87)
		m.SetMat(MatRock)
		m.Lathe(2, 1.9, .05, .55, [][2]float64{{0, 1.94}, {1, 1.62}}, 6, hexc(0x8f927e), true)
		f.ring(2, 1.9, 1.6, 1.4, .54, .8, .38, 6, true)
		f.tower(1.22, 3.14, .25, 1.4, .4, false, false)
		f.tower(2.78, 3.14, .25, 1.4, .4, false, false)
		f.gate(2, 3.45, .08, 1.2, .7, false)
		f.hall(1.15, .92, 2.9, 1.9, .55, .82, .2, MatPlank)
		for _, x := range []float64{1.52, 2.48} {
			m.SetMat(MatRock)
			m.Box(x-.12, 3.6, .1, x+.12, 3.84, .55, f.wall, f.wall)
			m.Sphere(x, 3.84, .57, .14, 7, f.wall)
		}
	case "knossos": // 적색 기둥·밝은 회벽·단차가 있는 궁전 성채
		f.wall, f.mat = hexc(0xe1cdae), MatPlaster
		f.rect(.3, .4, 3.7, 3.5, .08, .48, .3)
		f.block(.55, .65, 1.3, 2.85, .08, 1.55)
		f.block(1.3, .65, 3.4, 1.6, .08, 1.15)
		f.block(2.85, 1.6, 3.4, 2.85, .08, .85)
		f.block(.62, .72, 1.25, 1.65, 1.63, .45)
		f.columns(1.5, 1.8, 2.7, .08, .95, 4, hexc(0x9f3d2b))
		f.columns(.65, 3.05, 1.28, .08, .95, 3, hexc(0x9f3d2b))
		f.stairs(1.42, 2.1, .65, 1.08, .08, .7, 8)
		m.SetMat(MatFlat)
		m.Box(.55, .64, .72, 1.31, .66, .9, hexc(0x3e7386), hexc(0x3e7386))
	case "carthage": // 긴 삼중 수비 구획과 둥근 해안 보루
		f.wall, f.roof, f.mat = hexc(0xc7bda6), hexc(0xa7543e), MatCut
		f.rect(.4, .42, 3.6, 3.45, .08, .96, .27)
		for _, x := range []float64{.65, 2, 3.35} {
			f.tower(x, 3.4, .08, 1.42, .32, true, false)
		}
		f.hall(.75, .75, 3.25, 1.62, .08, 1.1, .36, MatTile)
		f.columns(.86, 1.87, 3.15, .08, .78, 6, f.wall)
		f.gate(2, 2.65, .08, .95, .6, true)
		f.curtain(.55, 2.55, 1.55, 2.55, .08, .58, .2, false)
		f.curtain(2.45, 2.55, 3.45, 2.55, .08, .58, .2, false)
	case "phoenicia": // 바위 위의 비대칭 해안 성채와 높은 한쪽 망루
		f.wall, f.mat = hexc(0xc9b99a), MatCut
		m.SetMat(MatRock)
		m.Lathe(2, 1.85, .04, .44, [][2]float64{{0, 1.9}, {1, 1.52}}, 7, hexc(0x8a867c), true)
		f.rect(.62, .65, 3.38, 3.15, .42, .82, .3)
		f.tower(.86, .9, .42, 2.02, .38, false, false)
		f.tower(3.12, 2.91, .42, 1.25, .29, false, false)
		f.block(1.45, .9, 2.97, 1.85, .42, 1.12)
		f.columns(1.5, 2.1, 2.95, .42, .86, 4, f.wall)
		f.stairs(1.65, 3.1, .7, .75, .08, .36, 6)
	case "palmyra": // 사막의 다각 성곽·탑형 중앙 건물·열주
		f.wall, f.mat = hexc(0xd6bd91), MatCut
		f.ring(2, 2, 1.65, 1.46, .08, .78, .28, 10, true)
		f.tower(.52, 1.58, .08, 1.28, .25, true, false)
		f.tower(3.36, 2.8, .08, 1.25, .25, true, false)
		f.block(1.14, .84, 2.2, 1.93, .08, 1.8)
		f.block(1.27, .97, 2.07, 1.8, 1.88, .2)
		f.columns(2.43, 1.05, 3.03, .08, .95, 3, f.wall)
		f.columns(1.02, 2.4, 2.9, .08, .72, 6, f.wall)
	case "yinshang": // 판축 고대와 높은 초가 문루, 청동 기둥
		f.wall, f.roof, f.mat = hexc(0xb79863), hexc(0x816c3e), MatMud
		f.block(.32, .4, 3.68, 3.3, .08, .52)
		f.rect(.5, .6, 3.5, 3.1, .6, .58, .25)
		f.hall(.94, .94, 3.06, 2.0, .6, .78, .68, MatThatch)
		f.tower(.62, 2.94, .6, 1.02, .29, false, true)
		f.tower(3.38, 2.94, .6, 1.02, .29, false, true)
		f.stairs(1.55, 3.1, .9, .78, .08, .52, 7)
		m.SetMat(MatMetal)
		for _, x := range []float64{1.35, 2.65} {
			m.Cylinder(x, 2.45, .6, .9, .06, 8, hexc(0x6d7050))
		}
	case "goguryeo":
		goguryeoFortress(m, eaCivs[civ.Key], pc)
		return true // 군기는 동쪽 치성에 세운다.
	case "gojoseon": // 낮은 산성 토루와 목책·서로 다른 높이의 망루
		f.wall, f.roof, f.mat = hexc(0x8e815a), hexc(0x80734a), MatMud
		f.ring(2, 1.95, 1.64, 1.43, .08, .45, .4, 9, false)
		f.stakes(2, 1.95, 1.61, 1.4, .49, .48, 40)
		f.hall(1.1, 1.05, 2.7, 1.92, .08, .68, .5, MatThatch)
		f.mat = MatPlank
		f.wall = hexc(0x94734f)
		f.tower(.8, 1.0, .08, 1.65, .27, false, true)
		f.tower(3.25, 2.75, .08, 1.1, .27, false, true)
		m.SetMat(MatRock)
		m.Box(.72, 2.65, .08, .86, 2.9, .4, cGrey, cGrey)
		m.Box(1.09, 2.65, .08, 1.23, 2.9, .4, cGrey, cGrey)
		m.Box(.61, 2.58, .4, 1.34, 2.97, .56, cGrey, cGrey.Scale(1.1))
	case "aulac": // 꼬로아의 세 겹 토루, 대나무 목책과 고상 가옥
		f.wall, f.roof, f.mat = hexc(0x938351), hexc(0x8c8048), MatMud
		for i := 0; i < 3; i++ {
			a := float64(i) * .31
			f.ring(2, 2, 1.72-a, 1.5-a, .08, .25+float64(i)*.1, .18, 12, false)
		}
		f.stakes(2, 2, 1.04, .83, .42, .5, 28)
		m.SetMat(MatPlank)
		for _, x := range []float64{1.25, 2.75} {
			for _, y := range []float64{1.35, 2.05} {
				m.Rod(v3(x, y, .08), v3(x, y, .65), .045, .045, 5, st.Wood)
			}
		}
		f.mat, f.wall = MatPlank, hexc(0x9c8050)
		f.hall(1.18, 1.28, 2.82, 2.12, .65, .5, .54, MatThatch)
		f.stairs(1.75, 2.2, .5, .58, .08, .57, 6)
	case "yamato_court": // 목책 구획, 네 고상 망루와 중앙 창고(중세 천수각 없음)
		f.wall, f.roof, f.mat = hexc(0x897247), hexc(0x8c7950), MatMud
		f.rect(.42, .45, 3.58, 3.5, .08, .27, .33)
		f.stakes(2, 1.98, 1.52, 1.42, .35, .57, 44)
		f.mat, f.wall = MatPlank, hexc(0xa28b62)
		for _, p := range [][2]float64{{.72, .72}, {3.28, .72}, {.72, 3.15}, {3.28, 3.15}} {
			for _, dx := range []float64{-.18, .18} {
				for _, dy := range []float64{-.18, .18} {
					m.SetMat(MatPlank)
					m.Rod(v3(p[0]+dx, p[1]+dy, .08), v3(p[0]+dx, p[1]+dy, .83), .035, .035, 5, st.Wood)
				}
			}
			f.hall(p[0]-.25, p[1]-.25, p[0]+.25, p[1]+.25, .8, .35, .3, MatThatch)
		}
		f.hall(1.22, 1.22, 2.78, 2.3, .45, .8, .64, MatThatch)
		f.stairs(1.75, 2.3, .5, .6, .08, .37, 6)
	case "paurava": // 토축·목책 위의 둥근 보루와 넓은 초가 중앙 전각
		f.wall, f.roof, f.mat = hexc(0xb58c55), hexc(0x897345), MatMud
		f.ring(2, 2, 1.65, 1.48, .08, .55, .4, 8, false)
		f.stakes(2, 2, 1.62, 1.45, .6, .45, 40)
		for _, p := range [][2]float64{{.6, 1.1}, {3.4, 1.1}, {3.2, 3.05}} {
			f.tower(p[0], p[1], .08, 1.33, .33, true, true)
		}
		f.hall(.98, 1.05, 3.02, 2.2, .08, .95, .75, MatThatch)
		f.gate(2, 3.5, .08, 1.1, .6, false)
	case "caowei": // 북방 판축 장방형 성벽, 축선 위의 넓은 이층 문루
		f.wall, f.roof, f.mat = hexc(0xb99f76), hexc(0x55534d), MatMud
		f.rect(.35, .48, 3.65, 3.55, .08, .96, .4)
		for _, p := range [][2]float64{{.43, .55}, {3.57, .55}} {
			f.tower(p[0], p[1], .08, 1.35, .3, false, false)
		}
		f.block(1.03, 2.8, 1.6, 3.65, .08, 1.4)
		f.block(2.4, 2.8, 2.97, 3.65, .08, 1.4)
		f.gate(2, 3.58, .08, 1.2, .8, false)
		wood := f
		wood.mat = MatPlank
		wood.wall = hexc(0x816549)
		wood.block(1.05, 2.79, 2.95, 3.67, 1.45, .65)
		m.SetMat(MatTile)
		m.Hip(.94, 2.68, 3.06, 3.78, 2.1, .43, .08, .12, f.roof)
		f.hall(1.1, .9, 2.9, 1.84, .08, .8, .4, MatTile)
		m.SetMat(MatFlat)
		for _, x := range []float64{1.32, 1.66, 2, 2.34, 2.68} {
			m.WinY(3.672, x, 1.58, 1.92, .12, hexc(0x292522), false)
		}
	case "shuhan": // 사천의 돌 축대, 어긋난 두 단 내성과 가파른 통로
		f.wall, f.roof, f.mat = hexc(0xa6a18a), hexc(0x4e5b4a), MatStone
		m.SetMat(MatRock)
		m.Lathe(2, 1.9, .06, .58, [][2]float64{{0, 1.92}, {1, 1.56}}, 7, hexc(0x7d8271), true)
		f.ring(2, 1.9, 1.56, 1.38, .55, .65, .3, 8, true)
		f.block(.83, .74, 2.68, 1.78, .56, .42)
		f.hall(1, .87, 2.5, 1.64, .98, .7, .42, MatTile)
		f.hall(2.55, 1.85, 3.22, 2.8, .56, .68, .45, MatTile)
		f.gate(1.75, 3.3, .12, 1, .56, false)
		f.stairs(1.48, 2.55, .56, 1.05, .08, .5, 9)
		m.Begin(3)
		m.SetMat(MatPlank)
		for _, x := range []float64{1.18, 2.35} {
			m.Rod(v3(x, 2.2, .56), v3(x, 2.2, 1.7), .045, .04, 5, hexc(0x75452e))
		}
		m.SetMat(MatTile)
		m.GableX(1.05, 2.05, 2.48, 2.4, 1.7, .28, .06, f.roof, f.wall)
	case "dongwu": // 강남 수성: 얕은 해자, 말뚝 회랑과 서로 떨어진 두 문루
		f.wall, f.roof, f.mat = hexc(0xa88b62), hexc(0x56534a), MatMud
		m.Begin(0)
		m.SetMat(MatFlat)
		m.Box(.12, .12, .08, 3.88, 3.88, .09, hexc(0x527f84), hexc(0x527f84))
		f.block(.66, .62, 3.34, 3.24, .09, .2)
		wood := f
		wood.mat = MatPlank
		wood.wall = hexc(0x815938)
		wood.rect(.75, .72, 3.25, 3.16, .3, .63, .18)
		for _, p := range [][2]float64{{.78, .78}, {3.22, 3.02}} {
			for _, dx := range []float64{-.21, .21} {
				for _, dy := range []float64{-.21, .21} {
					m.SetMat(MatPlank)
					m.Rod(v3(p[0]+dx, p[1]+dy, .1), v3(p[0]+dx, p[1]+dy, 1.18), .04, .035, 5, wood.wall)
				}
			}
			wood.hall(p[0]-.32, p[1]-.32, p[0]+.32, p[1]+.32, 1.08, .43, .35, MatTile)
		}
		wood.hall(1.13, 1.03, 2.87, 2.02, .29, .8, .44, MatTile)
		wood.block(1.66, 3.0, 2.34, 3.9, .16, .08)
		for _, x := range []float64{1.68, 2.32} {
			m.SetMat(MatPlank)
			m.Rod(v3(x, 3.12, .3), v3(x, 3.86, .3), .025, .025, 4, wood.wall)
		}
	default: // 고대 캠페인에서 시대 변환한 문명: 본래 재질을 보존한 지역 성채
		h := 0
		for _, c := range civ.Key {
			h = h*31 + int(c)
		}
		if h < 0 {
			h = -h
		}
		n := 6 + h%5
		f.ring(2, 2, 1.55, 1.4, .08, .78, .3, n, true)
		f.tower(.75, 1.05, .08, 1.1+float64(h%4)*.18, .32, h%2 == 0, true)
		f.hall(1.1, 1.05, 3, 2.1, .08, .95, .4, MatThatch)
	}
	m.Begin(3)
	m.SetMat(MatFlat)
	m.Flag(3.25, 1.7, 1.05, .72, pc)
	return true
}

func revision57Wonder(m *Mesh, civ *CivData, pc RGB) bool {
	if !revision57ArtEnabled || civ.Key != "denmark" {
		return false
	}
	// 옐링: 남북의 두 봉분 사이에 교회와 룬스톤. 타원 석렬은 배 모양 묘역을 암시한다.
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, 4.9, .08, hexc(0x748150), hexc(0x84945b))
	for _, p := range [][3]float64{{1.12, 1.45, .92}, {3.86, 3.4, .84}} {
		m.Begin(1)
		m.SetMat(MatGround)
		m.Lathe(p[0], p[1], .08, p[2], [][2]float64{{0, .98}, {.18, .92}, {.58, .64}, {.88, .32}, {1, .14}}, 14, hexc(0x678447), true)
	}
	m.Begin(1)
	m.SetMat(MatRock)
	for i := 0; i < 22; i++ {
		a := float64(i) * math.Pi * 2 / 22
		x, y := 2.5+math.Cos(a)*2.15, 2.5+math.Sin(a)*1.62
		m.Lathe(x, y, .08, .2, [][2]float64{{0, .095}, {.6, .08}, {1, .025}}, 5, hexc(0xa4a293), true)
	}
	// 하랄드 시대의 소규모 목조 교회. 오늘날의 회벽 교회·종탑을 과거로 옮기지 않는다.
	m.Begin(2)
	m.SetMat(MatPlank)
	w := hexc(0x846044)
	r := hexc(0x594632)
	m.Box(1.73, 2.05, .08, 3.22, 2.82, .85, w, w)
	m.Box(3.22, 2.17, .08, 3.68, 2.7, .65, w, w)
	m.GableX(1.73, 2.05, 3.22, 2.82, .85, .48, .055, r, w)
	m.GableX(3.22, 2.17, 3.68, 2.7, .65, .32, .045, r, w)
	m.SetMat(MatFlat)
	m.WinY(2.823, 2.3, .34, .65, .12, hexc(0x403a31), true)
	m.WinY(2.823, 2.84, .34, .65, .12, hexc(0x403a31), true)
	m.WinX(1.727, 2.43, .08, .58, .2, hexc(0x3d3026), true)
	// 큰 하랄드 룬스톤, 작은 고름 룬스톤: 회색 석면 위 붉은 새김 띠.
	for i, p := range [][3]float64{{2.14, 3.2, .52}, {2.85, 3.1, .37}} {
		m.Begin(3)
		m.SetMat(MatRock)
		x, y, h := p[0], p[1], p[2]
		rw := .16 - float64(i)*.025
		m.Lathe(x, y, .08, h, [][2]float64{{0, rw}, {.45, rw * 1.06}, {.84, rw * .7}, {1, rw * .35}}, 5, hexc(0xa8a49b), true)
		m.SetMat(MatFlat)
		for k := 0; k < 4; k++ {
			z := .18 + float64(k)*h*.15
			m.Rod(v3(x-.06, y+rw*.92, z), v3(x+.06, y+rw*.92, z+.014), .007, .007, 3, hexc(0x944b36))
		}
	}
	m.Begin(1)
	m.SetMat(MatPlank)
	for i := 0; i < 20; i++ {
		x := .35 + float64(i)*.225
		m.Rod(v3(x, .35, .08), v3(x, .35, .42), .018, .016, 4, hexc(0x766348))
	}
	m.Flag(4.53, .6, .08, .85, pc)
	return true
}

func revision57Sheet(kind string) (cells []*Sprite, labels []string) {
	if fontSrc == nil {
		initFonts()
	}
	old := revision57ArtEnabled
	defer func() { revision57ArtEnabled = old }()
	pc := playerColors[0]
	if kind == "revision57wonder" {
		for _, on := range []bool{false, true} {
			revision57ArtEnabled = on
			c := *GD.CivByKey["denmark"]
			if !on {
				c.Wonder.Recipe = "ash_tree"
			}
			cells = append(cells, RenderMesh(buildingMesh(BWonder, &c, pc, 3), 1.8, true, .3))
			labels = append(labels, ternS(on, "5.7 Jelling", "5.6.1 Yggdrasil"))
		}
		return
	}
	if kind == "revision57fortresses" {
		for _, c := range GD.Civs {
			if c.Ancient == 0 {
				continue
			}
			for _, on := range []bool{false, true} {
				revision57ArtEnabled = on
				cells = append(cells, RenderMesh(buildingMesh(BCastle, c, pc, 3), 1.35, true, .3))
				labels = append(labels, c.Key+ternS(on, " / 5.7", " / 5.6.1"))
			}
		}
		return
	}
	// 각 줄은 이전 역할 기본형 / 이전 역할 정예형 / 새 기본형 / 새 정예형이다.
	for _, row := range []struct {
		civ        string
		ids, prior [2]int
	}{
		{"gaels", [2]int{232, 534}, [2]int{232, 534}}, {"caliphate", [2]int{282, 556}, [2]int{282, 556}},
		{"rajput", [2]int{1751, 1753}, [2]int{1751, 1753}},
		{"roma", [2]int{1790, 1792}, [2]int{1790, 1792}}, {"hunnic", [2]int{755, 757}, [2]int{755, 757}},
		{"gothia", [2]int{2708, 2709}, [2]int{2708, 2709}},
		{"hellas", [2]int{9270, 9271}, [2]int{aHoplite, aPhalanx}}, {"kemet", [2]int{9272, 9273}, [2]int{aShortSword, aLongSword}},
		{"babylon", [2]int{9274, 9275}, [2]int{aImpBowman, aCompBowman}}, {"ashur", [2]int{9276, 9277}, [2]int{83, 83}},
		{"sumer", [2]int{9278, 9279}, [2]int{aChariot, aScythe}}, {"hatti", [2]int{9280, 9281}, [2]int{aChariot, aScythe}},
		{"knossos", [2]int{9282, 9283}, [2]int{aHoplite, aPhalanx}}, {"phoenicia", [2]int{9284, 9285}, [2]int{aShortSword, aLongSword}},
		{"carthage", [2]int{9286, 9287}, [2]int{aSlinger, aSlinger}}, {"yinshang", [2]int{9288, 9289}, [2]int{aHoplite, aPhalanx}},
		{"gojoseon", [2]int{9290, 9291}, [2]int{aShortSword, aLongSword}}, {"aulac", [2]int{9292, 9293}, [2]int{aImpBowman, aCompBowman}},
		{"yamato_court", [2]int{9294, 9295}, [2]int{aLongSword, aLegion}}, {"palmyra", [2]int{9296, 9297}, [2]int{aCamel, aCamel}},
		{"haedong", [2]int{9630, 9630}, [2]int{442, 442}}, {"osman", [2]int{9631, 9631}, [2]int{569, 569}},
	} {
		c := GD.CivByKey[row.civ]
		if c == nil {
			continue
		}
		for _, on := range []bool{false, true} {
			for elite := 0; elite < 2; elite++ {
				revision57ArtEnabled = on
				id := row.prior[elite]
				if on {
					id = row.ids[elite]
				}
				u := GD.Units[id]
				if u == nil {
					u = &UnitData{ID: id, Int: "REV57_PREVIEW", Name: row.civ, Cat: "infantry"}
				}
				copyU := *u
				previewCiv := c
				if !on && row.civ == "gothia" {
					previewCiv = GD.CivByKey["rusnorse"]
				}
				if !on && row.civ == "caliphate" {
					copyU.Cat = "camel"
				}
				if !on && row.civ == "roma" {
					copyU.Cat = "cavalry"
				}
				sc := 4.1
				l := baseLook(&copyU, styleOf(c))
				if l.Mount != MFoot {
					sc = 3
				}
				if l.Cart != "" {
					sc = 1.9
				}
				if l.Ship != "" {
					sc = 1.4
				}
				cells = append(cells, RenderMesh(unitMesh(&copyU, previewCiv, pc, .5, 0, 0), sc, true, .3))
				labels = append(labels, row.civ+ternS(on, " / 5.7", " / prior")+ternS(elite == 1, " elite", " base"))
			}
		}
	}
	return
}
