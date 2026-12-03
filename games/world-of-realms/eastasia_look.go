package main

import "math"

// 동북아 군사 복식(4.5). 문명마다 따로 그린다.
//   조선: 두정갑(놋쇠 징을 박은 무릎 길이 갑옷 외투) + 첨주형 투구(챙, 긴 꼭지, 붉은 상모, 징 박은 드림).
//         경무장은 철릭 위에 검은 전복을 걸치고 전대를 매며 전립(검은 털벙거지와 상모)을 쓴다.
//   명: 붉은 포면갑(천 겉감에 징), 가슴의 호심경, 팔판 첨두 투구와 큰 붉은 술, 목 드림. 장수는 봉시 날개.
//       경무장은 붉은 원앙전오와 술 달린 둥근 투구.
//   한·삼국(위·촉·오): 긴 포 위의 찰갑(미늘 조끼)과 두무(미늘 투구), 경무장은 붉은 책(두건). 극(戟)과 환두도.
//   일본: 아시가루는 오케가와도(옻칠 가로판 동), 진가사, 등의 사시모노. 가문 검사는 엮은 미늘과 투구·소데.
//   여진(금): 검은 두정 외투와 쇠 징, 쇠 투구와 징 박은 드림. 경무장은 털 테 난모. 철부도는 쇠 미늘 마갑.
//   거란(요): 갈색 외투, 가슴 미늘 띠, 크게 벌어진 목 드림 투구. 경무장은 곤발과 접섭대(늘어진 띠).
//   몽골: 징 박은 델(하탕구 데겔)과 털 깃·털 단, 가죽 미늘 어깨, 털 테 투구. 경무장은 몽골 털모자.
// 방패는 서양식 연·사각 대신 등패(둥근 등나무 방패), 한은 칠한 장방패, 일본은 방패 없음.

// 동북아 투구·모자(고대 투구 번호와 겹치지 않게 100부터)
const (
	HelmCheomju  HelmKind = iota + 100 // 조선 첨주형 투구: 챙, 긴 꼭지와 붉은 상모, 징 박은 드림
	HelmJeonrip                        // 조선 전립: 검은 털벙거지, 둥근 꼭대기와 붉은 상모
	HelmMing                           // 명 팔판 첨두 투구: 큰 붉은 술, 징 박은 목 드림(장수는 봉시 날개)
	HelmMingL                          // 명 경보병: 붉은 술 단 둥근 쇠 투구(드림 없음)
	HelmHan                            // 한·삼국 찰갑 투구(두무): 미늘 테, 볼·목 미늘, 짧은 술
	HelmZe                             // 한·삼국 책: 머리를 감싼 붉은 천 두건
	HelmJingasa                        // 일본 진가사: 낮고 넓은 옻칠 삿갓과 금 문장
	HelmSteppeEA                       // 금·요·몽골 투구: 꼭지, 드림(나라마다 다름)
	HelmKun                            // 거란 곤발: 정수리를 깎고 귀밑머리를 늘어뜨림
	HelmNuanmao                        // 여진 난모: 털 테를 위로 접은 둥근 모자와 붉은 술
)

type eaKind int

const (
	eaNone eaKind = iota
	eaKorea
	eaMing
	eaHan
	eaJapan
	eaJurchen
	eaKhitan
	eaMongol
)

func eaOf(st *ArtStyle) eaKind {
	if samgukCiv60(st.Civ) {
		return eaHan // 고구려·백제·신라: 한·삼국 찰갑 그리기에 문명별 색·투구(samguk60_art.go)
	}
	if st.Key != "eastasia" && st.Key != "steppe" {
		return eaNone // 고대 양식(고조선·상·야마토)은 그대로
	}
	switch st.Civ {
	case "haedong":
		return eaKorea
	case "zhongyuan":
		return eaMing
	case "caowei", "shuhan", "dongwu":
		return eaHan
	case "nihon":
		return eaJapan
	case "jurchen_jin":
		return eaJurchen
	case "khitan_liao":
		return eaKhitan
	case "ulus":
		return eaMongol
	}
	return eaNone
}

func ternH(c bool, a, b HelmKind) HelmKind {
	if c {
		return a
	}
	return b
}

// eaHelm: 동북아 전용 투구(helmet()이 사슬 두건·금테를 덧대지 않는다)
func eaHelm(h HelmKind) bool { return h >= HelmCheomju && h <= HelmNuanmao || samgukHelmKind60(h) }

// eaLook: 범주·단계로 정한 외형을 동북아 복식으로 바꾼다(baseLook 마지막).
func eaLook(u *UnitData, l *Look, st *ArtStyle) {
	k := eaOf(st)
	if k == eaNone || l.Ship != "" || l.Siege != "" || l.Cart != "" || l.Robe || l.Bare || l.Weapon == WTool || l.Weapon == WNone {
		return
	}
	l.EA = k
	hero := strings2(u.Int, "liu_bei", "cao_cao", "sun_jian")
	heavy := l.Armor >= 0.3
	l.Plume, l.Wings = false, false
	if !hero {
		l.Cape = false
	}
	if l.Mount != MFoot {
		l.Shield = 0
	} else if l.Shield > 0 && l.Shield < 4 {
		switch k {
		case eaJapan:
			l.Shield = 0
		case eaHan:
			l.Shield = 9
		default:
			l.Shield = 8
		}
	}
	if l.Weapon == WLance && !strings2(u.Int, "fire_lance_trooper", "fire_lance_trooper_v") {
		l.Weapon = WSpear // 서양 기창(손잡이 덮개·깃발) 대신 술 단 창
	}
	if l.Barding {
		switch {
		case k == eaJurchen || k == eaKhitan || k == eaMongol:
		case k == eaHan && strings2(u.Int, "tiger_and_leopard_rider", "tiger_and_leopard_rider_v", "black_lacquer_rider", "armoured_black_lacquer_rider"):
		default:
			l.Barding = false // 천 마갑 대신 가슴걸이 붉은 술
		}
	}
	switch k {
	case eaKorea:
		l.Helm = ternH(heavy, HelmCheomju, HelmJeonrip)
	case eaMing:
		l.Helm = ternH(heavy, HelmMing, HelmMingL)
	case eaHan:
		l.Helm = ternH(heavy || hero, HelmHan, HelmZe)
		if strings2(u.Int, "northern_horseback_shooter") {
			l.Helm = HelmFur // 선비족 말 탄 사수
		}
	case eaJapan:
		samurai := strings2(u.Int, "clan_swordmaster", "clan_swordmaster_v") || (l.Mount == MHorse && heavy) || l.Armor >= 0.75
		l.Helm = ternH(samurai, HelmKabuto, HelmJingasa)
		l.Sashi = true
	case eaJurchen:
		l.Helm = ternH(heavy, HelmSteppeEA, HelmNuanmao)
	case eaKhitan:
		l.Helm = ternH(heavy, HelmSteppeEA, HelmKun)
	case eaMongol:
		l.Helm = ternH(heavy, HelmSteppeEA, HelmFur)
	}
	samgukHelm60(st, l, heavy)
}

// eaCoat: 외투(갑옷 겉감) 색. 플레이어 색에 나라 색을 섞는다.
func eaCoat(k eaKind, st *ArtStyle, pc RGB, armed bool) RGB {
	switch k {
	case eaKorea:
		if armed {
			return pc.Mix(hexc(0x22305a), 0.35) // 두정갑(쪽빛 섞인 겉감)
		}
		return pc.Mix(hexc(0x3a4a6a), 0.45) // 철릭
	case eaMing:
		if armed {
			return pc.Mix(hexc(0x9a1c16), 0.4)
		}
		return pc.Mix(hexc(0xb02a1c), 0.5) // 붉은 원앙전오
	case eaHan:
		if c, ok := samgukCoat60(st.Civ, pc, armed); ok {
			return c
		}
		return pc.Mix(st.Trim, 0.3)
	case eaJapan:
		return hexc(0x2c2622) // 검은 옻칠
	case eaJurchen:
		return pc.Mix(hexc(0x26262c), 0.45)
	case eaKhitan:
		return pc.Mix(hexc(0x3a5a4a), 0.45) // 요 벽화의 녹갈색 단령포
	case eaMongol:
		return pc.Mix(hexc(0x5a4028), 0.45)
	}
	return pc
}

// eaStud: 징(놋쇠·쇠·청동)
func eaStud(k eaKind) RGB {
	switch k {
	case eaJurchen, eaMongol:
		return hexc(0xb8bcc4)
	case eaKhitan:
		return hexc(0xb88a4a)
	}
	return hexc(0xe0c060)
}

// eaLamColor: 미늘(찰갑) 색
func eaLamColor(k eaKind, st *ArtStyle) RGB {
	switch k {
	case eaHan:
		if c, ok := samgukLam60(st.Civ); ok {
			return c
		}
		return hexc(0x3e3e46).Mix(st.Metal, 0.25)
	case eaKhitan:
		return hexc(0x8a6a3a)
	case eaMongol:
		return hexc(0x6a4a2a)
	}
	return hexc(0x6a6a72)
}

// eaBoots: 장화(정강이) 색과 발 색
func eaBoots(l Look) (RGB, RGB) {
	switch l.EA {
	case eaJapan:
		if l.Helm == HelmKabuto {
			return hexc(0x26262a), hexc(0x3a2a1c) // 스네아테(검은 정강이 판)
		}
		return hexc(0x2a2e40), hexc(0xa89670) // 각반과 짚신
	case eaJurchen, eaKhitan, eaMongol:
		return hexc(0x4a3020), hexc(0x3a2416)
	}
	return hexc(0x1c1a1e), hexc(0x141216) // 목화(검은 장화)
}

// profR: 회전체 단면 프로필 보간
func profR(prof [][2]float64, t float64) float64 {
	if t <= prof[0][0] {
		return prof[0][1]
	}
	for i := 1; i < len(prof); i++ {
		if t <= prof[i][0] {
			a, b := prof[i-1], prof[i]
			return a[1] + (b[1]-a[1])*(t-a[0])/(b[0]-a[0])
		}
	}
	return prof[len(prof)-1][1]
}

var (
	eaChestProf = [][2]float64{{0, 0.062}, {0.35, 0.066}, {0.75, 0.08}, {0.92, 0.074}, {1, 0.04}}
	eaCoatProf  = [][2]float64{{0, 0.095}, {0.5, 0.08}, {1, 0.062}}
)

// studArc: a0~a1 각도에 n개의 징
func studArc(m *Mesh, cx, cy, z, r, a0, a1 float64, n int, sz float64, col RGB) {
	for i := 0; i < n; i++ {
		a := a0 + (a1-a0)*(float64(i)+0.5)/float64(n)
		ca, sa := math.Cos(a), math.Sin(a)
		p := v3(cx+ca*r, cy+sa*r, z)
		t := v3(-sa*sz, ca*sz, 0)
		u := v3(0, 0, sz)
		m.Face(col, p.Sub(t).Sub(u), p.Add(t).Sub(u), p.Add(t).Add(u), p.Sub(t).Add(u))
	}
}

// arcWrap: 몸을 a0~a1 각도로 감싸는 천(전복·띠). prof는 {z, r}.
func arcWrap(m *Mesh, cx, cy float64, prof [][2]float64, a0, a1 float64, n int, col RGB) {
	for j := 0; j+1 < len(prof); j++ {
		for i := 0; i < n; i++ {
			a := a0 + (a1-a0)*float64(i)/float64(n)
			b := a0 + (a1-a0)*float64(i+1)/float64(n)
			P := func(ang float64, q [2]float64) V3 { return v3(cx+math.Cos(ang)*q[1], cy+math.Sin(ang)*q[1], q[0]) }
			m.Face(col, P(a, prof[j]), P(b, prof[j]), P(b, prof[j+1]), P(a, prof[j+1]))
		}
	}
}

// eaCostume: 동북아 복식 장식(몸통 변환 전, costumeExtras에서 부른다)
func eaCostume(m *Mesh, st *ArtStyle, l Look, base V3, s, hipZ, chestZ float64, coat, pc RGB) {
	cx, cy := base.X, base.Y
	tw := ternF(hdModels, 1.1, 1)
	Z := func(z float64) float64 { return base.Z + z*s }
	armed := l.Armor > 0.2
	stud := eaStud(l.EA)
	coat0 := hipZ - 0.24
	rAt := func(z float64) float64 {
		r := 0.0
		if z <= coat0+0.3 {
			r = profR(eaCoatProf, (z-coat0)/0.3)
		}
		if z >= chestZ {
			r = math.Max(r, profR(eaChestProf, (z-chestZ)/0.24)*tw)
		}
		return r
	}
	studs := func(z0, z1 float64, rows, n int, a float64, col RGB) {
		for k := 0; k < rows; k++ {
			z := z0 + (z1-z0)*(float64(k)+0.5)/float64(rows)
			studArc(m, cx, cy, Z(z), (rAt(z)+0.003)*s, -a, a, n, 0.0058*s, col)
		}
	}
	band := func(z, h float64, col RGB, out float64) {
		bodyBand(m, cx, cy, Z(z), h*s, (rAt(z)+out)*s, (rAt(z+h)+out)*s, col)
	}
	// 앞섶: 가운데(또는 비스듬히) 여민 선
	front := func(y0, z0, y1, z1, w float64, col RGB) {
		a := v3(cx+(rAt(z0)+0.004)*s, cy+y0*s, Z(z0))
		b := v3(cx+(rAt(z1)+0.004)*s, cy+y1*s, Z(z1))
		m.Face(col, a.Add(v3(0, -w*s, 0)), a.Add(v3(0, w*s, 0)), b.Add(v3(0, w*s, 0)), b.Add(v3(0, -w*s, 0)))
	}
	// 가슴판 둥근 거울(호심경)·문장
	disc := func(z, r float64, col, rim RGB) {
		p := v3(cx+(rAt(z)+0.002)*s, cy, Z(z))
		old := m.SetMat(MatMetal)
		m.LatheAxis(p, v3(1, 0, 0.1), 0.006*s, [][2]float64{{0, r * s}, {1, r * 0.9 * s}}, 10, rim, true)
		m.LatheAxis(p.Add(v3(0.004*s, 0, 0)), v3(1, 0, 0.1), 0.004*s, [][2]float64{{0, r * 0.75 * s}, {1, r * 0.7 * s}}, 10, col, true)
		m.SetMat(old)
	}
	// 동정(흰 깃)과 교차 깃(오른섶이 위)
	crossCollar := func(col RGB) {
		n0 := chestZ + 0.215
		front(0.035, n0, -0.012, chestZ+0.13, 0.008, col)
		front(-0.035, n0, -0.004, chestZ+0.15, 0.007, col.Scale(0.9))
	}
	steppeClose := func(left bool, col RGB) {
		d := 1.0
		if left {
			d = -1
		}
		front(d*0.045, chestZ+0.2, -d*0.05, chestZ+0.05, 0.009, col)
	}
	sash := func(col RGB, ends bool) {
		band(chestZ+0.01, 0.035, col, 0.006)
		if ends {
			e := v3(cx+(rAt(chestZ)+0.008)*s, cy+0.03*s, Z(chestZ+0.01))
			m.Face(col.Scale(0.9), e, e.Add(v3(0, 0.016*s, 0)), e.Add(v3(0.006*s, 0.024*s, -0.12*s)), e.Add(v3(0.006*s, 0.006*s, -0.12*s)))
		}
	}
	fur := hexc(0x8a7050)
	switch l.EA {
	case eaKorea:
		if armed {
			rows := 3 + int(l.Armor*3)
			studs(chestZ+0.025, chestZ+0.2, rows, 11, 2.5, stud)
			studs(coat0+0.02, hipZ+0.03, rows+1, 13, 2.7, stud)
			front(0, coat0, 0, chestZ+0.21, 0.006, stud.Scale(0.85)) // 앞 여밈 놋쇠 테
			band(chestZ+0.205, 0.04, coat.Scale(0.7), 0.002)         // 높은 깃
			band(coat0, 0.022, coat.Mix(hexc(0x1a1a1a), 0.5), 0.004) // 단
		} else {
			// 전복(검은 소매 없는 겉옷, 앞이 트였고 붉은 안감 단)
			var prof [][2]float64
			for _, z := range []float64{coat0 + 0.04, coat0 + 0.14, hipZ, chestZ + 0.04, chestZ + 0.12, chestZ + 0.2} {
				prof = append(prof, [2]float64{Z(z), (rAt(z) + 0.004) * s})
			}
			vest := hexc(0x1e1e28)
			arcWrap(m, cx, cy, prof, 0.42, 2*math.Pi-0.42, 10, vest)
			for _, a := range []float64{0.42, -0.42} {
				var pts []V3
				for _, q := range prof {
					pts = append(pts, v3(cx+math.Cos(a)*(q[1]+0.0015*s), cy+math.Sin(a)*(q[1]+0.0015*s), q[0]))
				}
				for i := 0; i+1 < len(pts); i++ {
					w := v3(0, math.Copysign(0.007*s, a), 0)
					m.Face(hexc(0xa82a24), pts[i], pts[i+1], pts[i+1].Add(w), pts[i].Add(w))
				}
			}
			sash(pc.Mix(hexc(0xb83028), 0.5), true) // 전대
			crossCollar(hexc(0xf2efe6))             // 흰 동정
		}
	case eaMing:
		if armed {
			rows := 3 + int(l.Armor*3)
			studs(chestZ+0.025, chestZ+0.2, rows, 11, 2.5, stud)
			studs(coat0+0.02, hipZ+0.03, rows+1, 13, 2.7, stud)
			band(chestZ+0.205, 0.035, coat.Scale(0.7), 0.002)
			// 앞자락 가운데 트임(두 폭 치마)
			front(0, coat0, 0, hipZ, 0.004, coat.Scale(0.55))
			disc(chestZ+0.14, 0.032, hexc(0xd8dce4), hexc(0xd8b040)) // 호심경
			band(coat0, 0.02, hexc(0xd8b040), 0.004)
		} else {
			crossCollar(hexc(0x2a2020))
			sash(pc.Mix(hexc(0x2a2a3a), 0.4), false)
			band(coat0, 0.02, hexc(0x2a2020), 0.004)
		}
	case eaJurchen:
		band(chestZ+0.2, 0.04, fur.Scale(0.8), 0.006) // 털 깃
		if armed {
			rows := 2 + int(l.Armor*3)
			studs(chestZ+0.025, chestZ+0.19, rows, 9, 2.4, stud)
			studs(coat0+0.03, hipZ+0.02, rows, 11, 2.6, stud)
			front(0, coat0, 0, chestZ+0.2, 0.006, stud.Scale(0.8))
			if l.Armor >= 0.95 {
				// 철부도: 가슴·치마를 쇠 미늘로 덮는다
				for k := 0; k < 6; k++ {
					band(chestZ+0.03+float64(k)*0.03, 0.006, hexc(0x8a8a92), 0.006)
				}
				for k := 0; k < 4; k++ {
					band(coat0+0.06+float64(k)*0.05, 0.007, hexc(0x8a8a92), 0.006)
				}
			}
		} else {
			steppeClose(true, fur)
			sash(hexc(0x3a2a1a), false)
		}
		band(coat0, 0.025, fur, 0.004)
	case eaKhitan:
		lam := eaLamColor(eaKhitan, st)
		steppeClose(true, coat.Scale(0.6))
		if armed {
			for k := 0; k < 5; k++ { // 가슴 미늘 띠
				band(chestZ+0.035+float64(k)*0.034, 0.012, ternRGB(k%2 == 0, lam, lam.Scale(0.75)), 0.005)
			}
			studs(coat0+0.03, hipZ+0.02, 2+int(l.Armor*3), 11, 2.6, stud)
		}
		// 접섭대: 허리띠에 늘어뜨린 가는 가죽 띠
		sash(hexc(0x3a2818), false)
		for i := 0; i < 4; i++ {
			a := -1.2 + float64(i)*0.8
			r := (rAt(chestZ) + 0.009) * s
			p := v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, Z(chestZ+0.01))
			t := v3(-math.Sin(a)*0.005*s, math.Cos(a)*0.005*s, 0)
			q := p.Add(v3(math.Cos(a)*0.01*s, math.Sin(a)*0.01*s, -0.1*s))
			m.Face(hexc(0x3a2818), p.Sub(t), p.Add(t), q.Add(t), q.Sub(t))
			m.Face(hexc(0xc8a050), q.Sub(t.Mul(1.4)), q.Add(t.Mul(1.4)), q.Add(t.Mul(1.4)).Add(v3(0, 0, -0.012*s)), q.Sub(t.Mul(1.4)).Add(v3(0, 0, -0.012*s)))
		}
		band(coat0, 0.02, coat.Scale(0.6), 0.004)
	case eaMongol:
		band(chestZ+0.2, 0.04, fur, 0.006)
		steppeClose(false, fur.Scale(0.9))
		if armed {
			rows := 2 + int(l.Armor*3)
			studs(chestZ+0.025, chestZ+0.18, rows, 9, 2.3, stud)
			studs(coat0+0.03, hipZ+0.02, rows, 11, 2.5, stud)
		} else {
			sash(pc.Mix(hexc(0xd8b040), 0.35), true)
		}
		band(coat0, 0.028, fur, 0.004)
	case eaHan:
		trim := st.Trim.Scale(0.6)
		band(coat0, 0.022, trim, 0.004) // 포 자락 단
		if armed {
			lam := lamFor60(l, eaHan, st)
			lace := st.Trim.Mix(hexc(0xc8a060), 0.3)
			// 찰갑 조끼: 미늘 줄과 세로 엮음
			for k := 0; k < 6; k++ {
				band(chestZ+0.03+float64(k)*0.03, 0.005, lace, 0.003)
			}
			for i := 0; i < 7; i++ {
				a := -1.5 + float64(i)*0.5
				z0, z1 := chestZ+0.02, chestZ+0.19
				r0, r1 := (rAt(z0)+0.003)*s, (rAt(z1)+0.003)*s
				t := v3(-math.Sin(a)*0.0018*s, math.Cos(a)*0.0018*s, 0)
				p := v3(cx+math.Cos(a)*r0, cy+math.Sin(a)*r0, Z(z0))
				q := v3(cx+math.Cos(a)*r1, cy+math.Sin(a)*r1, Z(z1))
				m.Face(lam.Scale(0.6), p.Sub(t), p.Add(t), q.Add(t), q.Sub(t))
			}
			if l.Armor >= 0.5 {
				// 미늘 치마(허리~허벅지)
				old := m.SetMat(MatMetal)
				m.Lathe(cx, cy, Z(hipZ-0.12), 0.15*s, [][2]float64{{0, (rAt(hipZ-0.12) + 0.008) * s}, {1, (rAt(hipZ+0.03) + 0.006) * s}}, 10, lam, false)
				m.SetMat(old)
				for k := 0; k < 4; k++ {
					band(hipZ-0.11+float64(k)*0.037, 0.005, lace, 0.01)
				}
			}
		} else {
			crossCollar(hexc(0xe8e2d2))
			sash(st.Trim.Mix(hexc(0x2a2a2a), 0.4), true)
		}
	case eaJapan:
		lace := pc.Mix(hexc(0xc04030), 0.3)
		if l.Helm == HelmKabuto {
			// 가문 검사: 미늘을 엮은 가로 끈(플레이어 색)
			for k := 0; k < 4; k++ {
				z := chestZ + 0.04 + float64(k)*0.045
				band(z, 0.008, lace, 0.002)
			}
		} else {
			// 아시가루 오케가와도: 매끈한 가로 판 이음새와 가슴 문장
			for k := 0; k < 5; k++ {
				z := chestZ + 0.035 + float64(k)*0.034
				band(z, 0.003, coat.Mix(hexc(0x8a7a60), 0.5), 0.0025)
			}
			disc(chestZ+0.145, 0.026, pc.Mix(hexc(0xf0e8d0), 0.3), hexc(0xd8b040))
		}
		// 구사즈리: 허리 아래로 늘어진 미늘 판 다섯
		for i := 0; i < 5; i++ {
			a := -2.0 + 4.0*float64(i)/4
			ca, sa := math.Cos(a), math.Sin(a)
			top := v3(cx+ca*0.074*s, cy+sa*0.074*s, Z(hipZ-0.02))
			bot := v3(cx+ca*0.097*s, cy+sa*0.097*s, Z(hipZ-0.16))
			t := v3(-sa*0.03*s, ca*0.03*s, 0)
			m.Face(coat, top.Sub(t), top.Add(t), bot.Add(t.Mul(1.2)), bot.Sub(t.Mul(1.2)))
			for k := 1; k < 3; k++ {
				p := lerp3(top, bot, float64(k)/3).Add(v3(ca*0.002*s, sa*0.002*s, 0))
				m.Face(lace, p.Sub(t), p.Add(t), p.Add(t).Add(v3(0, 0, 0.008*s)), p.Sub(t).Add(v3(0, 0, 0.008*s)))
			}
		}
	}
}

// eaShoulders: 어깨 덮개(서양 쇠 어깨받이 대신). 무장한 병사만.
//
//	조선·명·여진: 징 박은 천 어깨 드림 / 한·몽골: 미늘 어깨 / 거란: 넓게 벌어진 미늘 / 가문 검사: 소데
func eaShoulders(m *Mesh, st *ArtStyle, l Look, shR, shL V3, s float64, coat, pc RGB) {
	if l.Armor <= 0.35 || (l.EA == eaJapan && l.Helm != HelmKabuto) {
		return
	}
	m.Begin(1)
	old := m.SetMat(MatCloth)
	defer m.SetMat(old)
	col := coat
	studs, lines := 0, 0
	var line RGB
	out, drop := 0.055, 0.075
	switch l.EA {
	case eaKorea, eaMing, eaJurchen:
		studs = 2
	case eaHan, eaMongol:
		col, lines, line = lamFor60(l, l.EA, st), 3, st.Trim.Mix(hexc(0xc8a060), 0.3)
		if l.EA == eaMongol {
			line = hexc(0xb89a5a)
		}
		m.SetMat(MatMetal)
	case eaKhitan:
		col, lines, line = eaLamColor(eaKhitan, st), 3, hexc(0x3a2a1a)
		out, drop = 0.075, 0.065
		m.SetMat(MatMetal)
	case eaJapan:
		col, lines, line = coat, 4, pc.Mix(hexc(0xc04030), 0.3)
		out, drop = 0.05, 0.1
	}
	if l.EA == eaMing && l.Elite {
		col = col.Mix(hexc(0xd8b040), 0.15)
	}
	stud := eaStud(l.EA)
	for _, side := range []struct {
		sh V3
		d  float64
	}{{shR, -1}, {shL, 1}} {
		sh, d := side.sh, side.d
		T := sh.Add(v3(0, -d*0.01*s, 0.05*s))
		M := sh.Add(v3(0, d*0.045*s, 0.022*s))
		B := sh.Add(v3(0, d*out*s, -drop*s))
		x0, x1, x2 := 0.036*s, 0.042*s, 0.046*s
		X := func(p V3, w float64) (V3, V3) { return p.Add(v3(-w, 0, 0)), p.Add(v3(w, 0, 0)) }
		t0, t1 := X(T, x0)
		m0, m1 := X(M, x1)
		b0, b1 := X(B, x2)
		m.Face(col, t0, t1, m1, m0)
		m.Face(col.Scale(0.95), m0, m1, b1, b0)
		nrm := m1.Sub(m0).Cross(b0.Sub(m0)).Norm()
		if nrm.Y*d < 0 {
			nrm = nrm.Mul(-1)
		}
		off := nrm.Mul(0.003 * s)
		old2 := m.SetMat(MatFlat)
		for r := 0; r < studs; r++ {
			f := 0.3 + 0.4*float64(r)
			for i := 0; i < 3; i++ {
				g := 0.2 + 0.3*float64(i)
				p := lerp3(lerp3(m0, b0, f), lerp3(m1, b1, f), g).Add(off)
				w := v3(0.0055*s, 0, 0)
				u := lerp3(m0, b0, f+0.04).Sub(lerp3(m0, b0, f)).Norm().Mul(0.0055 * s)
				m.Face(stud, p.Sub(w).Sub(u), p.Add(w).Sub(u), p.Add(w).Add(u), p.Sub(w).Add(u))
			}
		}
		for r := 1; r <= lines; r++ {
			f := float64(r) / float64(lines+1)
			a0, a1 := lerp3(m0, b0, f).Add(off), lerp3(m1, b1, f).Add(off)
			m.Face(line, a0, a1, a1.Add(v3(0, 0, 0.007*s)), a0.Add(v3(0, 0, 0.007*s)))
		}
		if l.EA == eaKorea || l.EA == eaMing {
			// 단(붉은·금 테)
			e := ternRGB(l.EA == eaMing, hexc(0xd8b040), hexc(0xa82a24))
			m.Face(e, b0.Add(off), b1.Add(off), b1.Add(off).Add(v3(0, 0, 0.012*s)), b0.Add(off).Add(v3(0, 0, 0.012*s)))
		}
		m.SetMat(old2)
	}
}

// sashimono: 등에 꽂은 깃발(일본). 장대 끝 가로대에 플레이어 색 깃발과 흰 문장.
func sashimono(m *Mesh, neck V3, s float64, pc RGB) {
	m.Begin(1)
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	bot := neck.Add(v3(-0.08*s, 0, -0.2*s))
	top := neck.Add(v3(-0.09*s, 0, 0.36*s))
	m.Rod(bot, top, 0.006*s, 0.005*s, 4, hexc(0x2a2018))
	m.Rod(top.Add(v3(0, -0.004*s, -0.005*s)), top.Add(v3(0, 0.08*s, -0.005*s)), 0.004*s, 0.004*s, 3, hexc(0x2a2018))
	m.SetMat(MatCloth)
	f0 := top.Add(v3(0, 0.002*s, -0.008*s))
	m.Face(pc, f0, f0.Add(v3(0, 0.076*s, 0)), f0.Add(v3(0, 0.076*s, -0.2*s)), f0.Add(v3(0, 0, -0.2*s)))
	m.SetMat(MatFlat)
	c := f0.Add(v3(-0.002*s, 0.038*s, -0.07*s))
	var pts []V3
	for i := 0; i < 10; i++ {
		a := float64(i) / 10 * 2 * math.Pi
		pts = append(pts, c.Add(v3(0, math.Cos(a)*0.022*s, math.Sin(a)*0.022*s)))
	}
	m.Face(pc.Mix(hexc(0xffffff), 0.75), pts...)
}

// eaFlaps: 투구 드림(옆·뒤로 늘어진 천·미늘). 앞쪽 ±a0는 비운다.
func eaFlaps(m *Mesh, head V3, s, a0, r0, z0, r1, z1 float64, n int, col, stud RGB, studRows int, lines int, line RGB) {
	P := func(a, r, z float64) V3 { return head.Add(v3(math.Cos(a)*r*s, math.Sin(a)*r*s, z*s)) }
	span := 2*math.Pi - 2*a0
	for i := 0; i < n; i++ {
		a := a0 + span*float64(i)/float64(n)
		b := a0 + span*float64(i+1)/float64(n)
		m.Face(col, P(a, r0, z0), P(b, r0, z0), P(b, r1, z1), P(a, r1, z1))
		mid := (a + b) / 2
		for k := 0; k < studRows; k++ {
			f := (float64(k) + 0.6) / (float64(studRows) + 0.4)
			p := P(mid, r0+(r1-r0)*f+0.003, z0+(z1-z0)*f)
			t := v3(-math.Sin(mid)*0.0055*s, math.Cos(mid)*0.0055*s, 0)
			u := v3(0, 0, 0.0055*s)
			m.Face(stud, p.Sub(t).Sub(u), p.Add(t).Sub(u), p.Add(t).Add(u), p.Sub(t).Add(u))
		}
		for k := 1; k <= lines; k++ {
			f := float64(k) / float64(lines+1)
			r, z := r0+(r1-r0)*f+0.002, z0+(z1-z0)*f
			m.Face(line, P(a, r, z), P(b, r, z), P(b, r, z+0.006), P(a, r, z+0.006))
		}
	}
}

// eaTassel: 붉은 술(상모·투구 술). z0에서 아래로 넓게 퍼진다.
func eaTassel(m *Mesh, c V3, s, z0, h, r float64, col RGB) {
	old := m.SetMat(MatFur)
	m.Lathe(c.X, c.Y, c.Z+z0*s, h*s, [][2]float64{{0, r * s}, {0.55, r * 0.75 * s}, {1, 0.006 * s}}, 10, col, true)
	m.SetMat(old)
}

// eaHelmet: 동북아 투구·모자
func eaHelmet(m *Mesh, st *ArtStyle, l Look, head V3, s float64, pc RGB) {
	if samgukHelmet60(m, l, head, s, pc) {
		return
	}
	red := hexc(0xc8241c)
	gold := hexc(0xd8b040)
	coat := eaCoat(l.EA, st, pc, true)
	stud := eaStud(l.EA)
	L := func(dz, h float64, prof [][2]float64, n int, col RGB, mat Mat, cap bool) {
		old := m.SetMat(mat)
		p := make([][2]float64, len(prof))
		for i, q := range prof {
			p[i] = [2]float64{q[0], q[1] * s}
		}
		m.Lathe(head.X, head.Y, head.Z+dz*s, h*s, p, n, col, cap)
		m.SetMat(old)
	}
	// finial: 꼭지(가는 쇠 대)
	finial := func(z0, z1 float64, col RGB) {
		old := m.SetMat(MatMetal)
		m.Rod(head.Add(v3(0, 0, z0*s)), head.Add(v3(-0.004*s, 0, z1*s)), 0.006*s, 0.004*s, 4, col)
		m.SetMat(old)
	}
	// 투구 세로 테(금·놋쇠)
	ribs := func(n int, rRim, zRim, rTop, zTop float64, col RGB) {
		old := m.SetMat(MatMetal)
		for i := 0; i < n; i++ {
			a := float64(i)/float64(n)*2*math.Pi + 0.3
			p := head.Add(v3(math.Cos(a)*rRim*s, math.Sin(a)*rRim*s, zRim*s))
			q := head.Add(v3(math.Cos(a)*rTop*s, math.Sin(a)*rTop*s, zTop*s))
			mid := lerp3(p, q, 0.5).Add(v3(math.Cos(a)*0.012*s, math.Sin(a)*0.012*s, 0.004*s))
			m.Rod(p, mid, 0.0045*s, 0.0045*s, 3, col)
			m.Rod(mid, q, 0.0045*s, 0.004*s, 3, col)
		}
		m.SetMat(old)
	}
	// 앞 차양(미비): 앞쪽 반원만
	visor := func(z, r0, r1, a float64, col RGB) {
		old := m.SetMat(MatMetal)
		n := 6
		for i := 0; i < n; i++ {
			a0 := -a + 2*a*float64(i)/float64(n)
			a1 := -a + 2*a*float64(i+1)/float64(n)
			P := func(ang, r, dz float64) V3 {
				return head.Add(v3(math.Cos(ang)*r*s, math.Sin(ang)*r*s, (z+dz)*s))
			}
			m.Face(col, P(a0, r0, 0), P(a1, r0, 0), P(a1, r1, -0.012), P(a0, r1, -0.012))
		}
		m.SetMat(old)
	}
	switch l.Helm {
	case HelmCheomju:
		// 첨주형 투구: 검게 그을린 쇠 사발 + 금테 + 둘레 챙 + 긴 꼭지와 붉은 상모 + 징 박은 드림
		bowl := hexc(0x34343a)
		eaFlaps(m, head, s, 1.3, 0.063, 0.016, 0.074, -0.1, 9, coat, stud, 2, 0, RGB{})
		L(0.016, 0.084, [][2]float64{{0, 0.063}, {0.35, 0.061}, {0.72, 0.045}, {1, 0.012}}, 10, bowl, MatMetal, true)
		ribs(4, 0.063, 0.02, 0.02, 0.095, gold)
		L(0.012, 0.01, [][2]float64{{0, 0.088}, {1, 0.063}}, 12, bowl.Scale(1.15), MatMetal, false) // 챙
		L(0.01, 0.005, [][2]float64{{0, 0.089}, {1, 0.089}}, 12, gold.Scale(0.85), MatMetal, false)
		finial(0.096, 0.19, gold)
		tr := 0.034
		if l.Elite || l.Tier >= 2 {
			tr = 0.042
		}
		eaTassel(m, head, s, 0.1, 0.05, tr, red)
		old := m.SetMat(MatMetal)
		m.Sphere(head.X-0.004*s, head.Y, head.Z+0.195*s, 0.008*s, 5, gold)
		m.SetMat(old)
	case HelmJeonrip:
		// 전립: 검은 털벙거지. 넓은 챙, 둥근 꼭대기, 붉은 상모와 꼭대기 장식
		blk := hexc(0x1c1a20)
		L(0.016, 0.014, [][2]float64{{0, 0.124}, {0.5, 0.1}, {1, 0.062}}, 14, blk, MatCloth, false)
		L(0.024, 0.062, [][2]float64{{0, 0.06}, {0.45, 0.058}, {0.85, 0.042}, {1, 0.004}}, 10, blk, MatCloth, true)
		L(0.026, 0.01, [][2]float64{{0, 0.0615}, {1, 0.0605}}, 10, hexc(0x8a6a2a), MatFlat, false)
		eaTassel(m, head, s, 0.06, 0.032, 0.048, red)
		old := m.SetMat(MatMetal)
		m.Sphere(head.X, head.Y, head.Z+0.094*s, 0.009*s, 5, gold)
		m.SetMat(old)
	case HelmMing:
		// 명 팔판 첨두 투구: 밝은 쇠, 금 능선, 앞 미비, 높은 꼭지와 큰 붉은 술, 벌어진 목 드림
		iron := st.Metal.Mix(hexc(0xffffff), 0.15)
		eaFlaps(m, head, s, 1.3, 0.065, 0.006, 0.094, -0.085, 8, coat, stud, 2, 0, RGB{})
		L(0.006, 0.112, [][2]float64{{0, 0.065}, {0.3, 0.063}, {0.62, 0.047}, {0.88, 0.02}, {1, 0.008}}, 10, iron, MatMetal, true)
		ribs(8, 0.065, 0.01, 0.012, 0.112, gold)
		visor(0.01, 0.064, 0.084, 0.95, iron.Scale(0.9))
		finial(0.112, 0.23, gold)
		old := m.SetMat(MatMetal)
		m.Lathe(head.X-0.002*s, head.Y, head.Z+0.126*s, 0.008*s, [][2]float64{{0, 0.02 * s}, {1, 0.02 * s}}, 8, gold, true)
		m.SetMat(old)
		eaTassel(m, head, s, 0.132, 0.07, 0.05, red)
		if l.Elite {
			// 봉시(봉황 날개) 장식: 옆으로 솟은 금 날개
			m.SetMat(MatMetal)
			for _, d := range []float64{-1, 1} {
				p := head.Add(v3(0, d*0.06*s, 0.02*s))
				m.Face(gold, p, p.Add(v3(0.01*s, d*0.035*s, 0.05*s)), p.Add(v3(-0.03*s, d*0.06*s, 0.12*s)), p.Add(v3(-0.03*s, d*0.03*s, 0.05*s)))
			}
			m.SetMat(MatFlat)
		}
	case HelmMingL:
		lac := hexc(0x3a2620)
		L(0.008, 0.078, [][2]float64{{0, 0.063}, {0.45, 0.058}, {0.85, 0.036}, {1, 0.006}}, 10, lac, MatMetal, true)
		L(0.006, 0.012, [][2]float64{{0, 0.066}, {1, 0.065}}, 10, gold.Scale(0.8), MatMetal, false)
		finial(0.084, 0.14, gold)
		eaTassel(m, head, s, 0.09, 0.045, 0.04, red)
	case HelmHan:
		// 두무(찰갑 투구): 미늘 테가 도는 둥근 투구, 볼·목을 감싸는 미늘, 짧은 술
		lam := lamFor60(l, eaHan, st)
		lace := st.Trim.Mix(hexc(0xc8a060), 0.3)
		eaFlaps(m, head, s, 0.85, 0.064, 0.008, 0.07, -0.08, 10, lam, RGB{}, 0, 2, lace)
		L(0.008, 0.082, [][2]float64{{0, 0.065}, {0.4, 0.063}, {0.8, 0.046}, {1, 0.02}}, 10, lam, MatMetal, true)
		for _, z := range []float64{0.026, 0.048, 0.068} {
			L(z, 0.005, [][2]float64{{0, 0.0665 - (z-0.008)*0.3}, {1, 0.066 - (z-0.008)*0.3}}, 10, lace, MatFlat, false)
		}
		old := m.SetMat(MatMetal)
		m.Rod(head.Add(v3(0, 0, 0.08*s)), head.Add(v3(0, 0, 0.11*s)), 0.01*s, 0.008*s, 6, lam.Scale(1.2))
		m.SetMat(old)
		eaTassel(m, head, s, 0.106, 0.03, 0.022, st.Trim.Mix(red, 0.5))
		if l.Elite || l.Cape {
			// 갈관: 꿩 꼬리 깃 두 개
			m.SetMat(MatFlat)
			for _, d := range []float64{-1, 1} {
				p := head.Add(v3(-0.012*s, d*0.03*s, 0.07*s))
				q := p.Add(v3(-0.035*s, d*0.025*s, 0.16*s))
				w := v3(0.007*s, 0, 0)
				m.Face(hexc(0x6a4a2a), p.Sub(w), p.Add(w), q.Add(w.Mul(0.5)), q.Sub(w.Mul(0.5)))
				for k := 1; k < 4; k++ {
					c := lerp3(p, q, float64(k)/4).Add(v3(0.001*s, 0, 0))
					m.Face(hexc(0xe8e0d0), c.Sub(w), c.Add(w), c.Add(w).Add(v3(0, 0, 0.01*s)), c.Sub(w).Add(v3(0, 0, 0.01*s)))
				}
			}
		}
	case HelmZe:
		// 책: 머리를 감싼 붉은 두건과 뒤로 솟은 덮개
		ze := hexc(0xa82a22).Mix(st.Trim, 0.35)
		L(-0.004, 0.07, [][2]float64{{0, 0.058}, {0.6, 0.055}, {1, 0.028}}, 10, ze, MatCloth, true)
		L(-0.002, 0.012, [][2]float64{{0, 0.0595}, {1, 0.059}}, 10, ze.Scale(0.6), MatCloth, false)
		old := m.SetMat(MatCloth)
		m.Box(head.X-0.045*s, head.Y-0.026*s, head.Z+0.035*s, head.X-0.012*s, head.Y+0.026*s, head.Z+0.09*s, ze.Scale(0.9), ze)
		m.SetMat(old)
	case HelmJingasa:
		// 진가사: 낮고 넓은 옻칠 삿갓, 앞에 금 문장
		blk := hexc(0x1e1c1c)
		L(0.028, 0.052, [][2]float64{{0, 0.126}, {0.15, 0.114}, {1, 0.006}}, 14, blk, MatMetal, false)
		L(0.026, 0.006, [][2]float64{{0, 0.127}, {1, 0.127}}, 14, blk.Scale(0.7), MatFlat, false)
		// 문장(앞 비탈)
		old := m.SetMat(MatFlat)
		rr := 0.064
		c := head.Add(v3(rr*s, 0, (0.028+0.052*(0.15+0.85*(0.114-rr)/0.108)+0.002)*s))
		v1 := v3(0, 1, 0)
		v2 := v3(-0.108, 0, 0.052*0.85).Norm()
		var pts []V3
		for i := 0; i < 10; i++ {
			a := float64(i) / 10 * 2 * math.Pi
			pts = append(pts, c.Add(v1.Mul(math.Cos(a)*0.024*s)).Add(v2.Mul(math.Sin(a)*0.024*s)))
		}
		m.Face(gold, pts...)
		m.SetMat(old)
	case HelmSteppeEA:
		switch l.EA {
		case eaMongol:
			// 몽골: 조금 뾰족한 쇠 사발, 털 테, 앞 미비, 꼭지와 작은 깃, 가죽 미늘 드림
			lam := eaLamColor(eaMongol, st)
			eaFlaps(m, head, s, 1.2, 0.066, 0.004, 0.085, -0.095, 8, lam, RGB{}, 0, 2, hexc(0xb89a5a))
			L(0.008, 0.118, [][2]float64{{0, 0.064}, {0.35, 0.061}, {0.7, 0.04}, {0.9, 0.016}, {1, 0.006}}, 10, st.Metal.Scale(0.85), MatMetal, true)
			L(0.002, 0.022, [][2]float64{{0, 0.071}, {1, 0.069}}, 10, hexc(0x7a5a3a), MatFur, false)
			visor(0.006, 0.07, 0.088, 0.8, st.Metal.Scale(0.75))
			finial(0.122, 0.18, hexc(0xd8b040))
			eaTassel(m, head, s, 0.14, 0.04, 0.018, pc.Mix(red, 0.5))
		case eaJurchen:
			// 여진: 밝은 쇠 둥근 투구, 볼까지 덮는 징 박은 드림, 꼭지와 붉은 술
			iron := st.Metal.Mix(hexc(0xffffff), 0.2)
			eaFlaps(m, head, s, 1.05, 0.065, 0.008, 0.076, -0.1, 10, coat, stud, 2, 0, RGB{})
			L(0.008, 0.094, [][2]float64{{0, 0.065}, {0.5, 0.059}, {0.85, 0.036}, {1, 0.008}}, 10, iron, MatMetal, true)
			ribs(4, 0.065, 0.014, 0.016, 0.1, iron.Scale(0.75))
			visor(0.01, 0.064, 0.082, 0.7, iron.Scale(0.9))
			finial(0.1, 0.17, iron)
			eaTassel(m, head, s, 0.11, 0.045, 0.034, red)
		default:
			// 거란: 앞뒤로 능선이 선 둥근 투구, 크게 벌어진 미늘 목 드림, 작은 꼭지
			lam := eaLamColor(eaKhitan, st)
			iron := st.Metal.Mix(hexc(0xb88a4a), 0.25)
			eaFlaps(m, head, s, 1.3, 0.066, 0.006, 0.105, -0.07, 8, lam, RGB{}, 0, 2, hexc(0x3a2a1a))
			L(0.006, 0.09, [][2]float64{{0, 0.065}, {0.55, 0.06}, {0.9, 0.034}, {1, 0.01}}, 10, iron, MatMetal, true)
			old := m.SetMat(MatMetal)
			var crest []V3
			for i := 0; i <= 6; i++ {
				a := -math.Pi/2 + math.Pi*float64(i)/6
				x := math.Sin(a) * 0.058
				z := 0.01 + 0.09*math.Cos(a)
				crest = append(crest, head.Add(v3(x*s, 0, (z+0.012)*s)))
			}
			for i := 0; i+1 < len(crest); i++ {
				m.Rod(crest[i], crest[i+1], 0.006*s, 0.006*s, 3, iron.Scale(1.15))
			}
			m.Sphere(head.X, head.Y, head.Z+0.112*s, 0.012*s, 5, hexc(0xc8a050))
			m.SetMat(old)
		}
	case HelmKun:
		// 곤발: 정수리를 깎고 귀밑머리만 늘어뜨린다(머리 위는 맨살)
		hair := hairOf(st)
		old := m.SetMat(MatFlat)
		for _, d := range []float64{-1, 1} {
			p := head.Add(v3(0.012*s, d*0.048*s, 0.02*s))
			m.Rod(p, p.Add(v3(0.004*s, d*0.006*s, -0.085*s)), 0.009*s, 0.005*s, 4, hair)
		}
		m.SetMat(old)
	case HelmNuanmao:
		// 난모: 털 테를 위로 접은 둥근 모자와 붉은 술
		L(0.0, 0.074, [][2]float64{{0, 0.06}, {0.5, 0.056}, {0.85, 0.04}, {1, 0.004}}, 10, hexc(0x2a2228), MatCloth, true)
		L(-0.006, 0.036, [][2]float64{{0, 0.062}, {1, 0.076}}, 10, hexc(0x5a4030), MatFur, false)
		eaTassel(m, head, s, 0.05, 0.03, 0.05, red)
	}
}

// eaShield: 8 등패(둥근 등나무 방패), 9 한의 칠한 장방패
func eaShield(m *Mesh, st *ArtStyle, kind int, at func(a, b float64) V3, n V3, s float64, pc RGB) {
	switch kind {
	case 8:
		rat := hexc(0xb89a5a)
		if eaOf(st) == eaMongol || eaOf(st) == eaKhitan || eaOf(st) == eaJurchen {
			rat = hexc(0x9a7a4a) // 버들가지
		}
		c := at(0, 0)
		old := m.SetMat(MatThatch)
		m.LatheAxis(c.Sub(n.Mul(0.004*s)), n, 0.04*s, [][2]float64{{0, 0.092 * s}, {0.35, 0.08 * s}, {0.75, 0.048 * s}, {1, 0.004 * s}}, 12, rat, false)
		m.SetMat(MatFlat)
		for _, f := range []float64{0.2, 0.55} {
			r := 0.092 - (0.092-0.048)*f/0.75
			m.LatheAxis(c.Add(n.Mul((0.04*f*0.9)*s)), n, 0.004*s, [][2]float64{{0, (r + 0.002) * s}, {1, (r + 0.001) * s}}, 12, rat.Scale(0.7), false)
		}
		// 가운데 붉은(플레이어 색) 꼭지
		m.LatheAxis(c.Add(n.Mul(0.034*s)), n, 0.012*s, [][2]float64{{0, 0.02 * s}, {1, 0.004 * s}}, 8, pc.Mix(hexc(0xa82a24), 0.4), true)
		m.SetMat(old)
	case 9:
		// 한 방패: 위가 둥글고 허리가 잘록한 긴 방패, 검은 옻칠에 붉은 무늬
		blk := hexc(0x2a2224)
		pts := []V3{at(-0.05, 0.12), at(-0.02, 0.14), at(0.02, 0.14), at(0.05, 0.12), at(0.058, 0.03), at(0.05, -0.02), at(0.058, -0.13), at(-0.058, -0.13), at(-0.05, -0.02), at(-0.058, 0.03)}
		m.Face(blk, pts...)
		off := n.Mul(0.003 * s)
		red := pc.Mix(hexc(0xa82a24), 0.45)
		m.Face(red, at(-0.006, 0.12).Add(off), at(0.006, 0.12).Add(off), at(0.006, -0.11).Add(off), at(-0.006, -0.11).Add(off))
		for _, b := range []float64{0.07, -0.07} {
			m.Face(red, at(-0.04, b).Add(off), at(0.04, b).Add(off), at(0.04, b-0.012).Add(off), at(-0.04, b-0.012).Add(off))
		}
	}
}

// ---- 말 장구 ----

type horseKitT struct {
	lam, lace RGB     // 미늘 마갑(0이면 천 마갑)
	tassel    bool    // 가슴걸이·후걸이의 붉은 술
	draught   bool    // 수레·전차를 끄는 말: 안장 대신 가슴걸이
	plume     RGB     // 머리 깃털 장식(0이면 없음)
	trap      RGB     // 등덮개 색(아시리아 술 달린 덮개 등, 0이면 없음)
	deep      float64 // 미늘 마갑을 더 내리는 길이(고구려 개마: 무릎께까지)
}

// horseKit: 지금 만드는 말의 장구(unitMesh가 말을 만드는 동안만 채운다)
var horseKit horseKitT

func eaHorseKit(u *UnitData, l Look, st *ArtStyle) horseKitT {
	if l.EA == eaNone {
		return horseKitT{}
	}
	k := horseKitT{tassel: true}
	if l.Barding {
		switch l.EA {
		case eaJurchen:
			k.lam, k.lace = hexc(0x6e6e76), hexc(0x8a2a2a)
		case eaKhitan:
			k.lam, k.lace = hexc(0x8a6a3a), hexc(0x3a2a1a)
		case eaMongol:
			k.lam, k.lace = hexc(0x6a4a2a), hexc(0xb89a5a)
		default:
			k.lam, k.lace = hexc(0x44444e), st.Trim.Mix(hexc(0xd8b070), 0.5)
		}
	}
	samgukHorseKit60(st, &k)
	return k
}

// lamellarBarding: 미늘 마갑(몸·목·머리)
func lamellarBarding(m *Mesh, s, h float64, hd, n0, n1 V3, lam, lace RGB) {
	x0, x1 := -0.3*s-horseKit.deep*.4*s, 0.3*s+horseKit.deep*.25*s
	cz, ry, rz, a0, bottom := (h+0.1)*s, 0.126*s, ternF(hdModels, 0.16, 0.122)*s, 1.75, (h-0.07-horseKit.deep)*s
	m.drapeM(MatMetal, x0, x1, cz, ry, rz, a0, bottom, lam, lace)
	old := m.SetMat(MatFlat)
	kx := func(x float64) float64 { t := (x - x0) / (x1 - x0); return 1 - 0.18*math.Pow(2*t-1, 2) }
	const nx = 4
	for _, sd := range []float64{-1, 1} {
		for r := 1; r <= 3; r++ {
			f := float64(r) / 4
			for j := 0; j < nx; j++ {
				xa := x0 + (x1-x0)*float64(j)/nx
				xb := x0 + (x1-x0)*float64(j+1)/nx
				P := func(x float64) V3 {
					y := sd*math.Sin(a0)*ry*kx(x)*(1+0.04*f) + sd*0.003*s
					zt := cz + math.Cos(a0)*rz*kx(x)
					return v3(x, y, zt+(bottom-zt)*f)
				}
				a, b := P(xa), P(xb)
				m.Face(lace, a, b, b.Add(v3(0, 0, -0.006*s)), a.Add(v3(0, 0, -0.006*s)))
			}
		}
	}
	for _, a := range []float64{-1.2, -0.6, 0, 0.6, 1.2} {
		for j := 0; j < nx; j++ {
			xa := x0 + (x1-x0)*float64(j)/nx
			xb := x0 + (x1-x0)*float64(j+1)/nx
			P := func(x, da float64) V3 {
				k := kx(x) * 1.02
				return v3(x, math.Sin(a+da)*ry*k, cz+math.Cos(a+da)*rz*k)
			}
			m.Face(lace, P(xa, 0), P(xb, 0), P(xb, 0.05), P(xa, 0.05))
		}
	}
	m.SetMat(MatMetal)
	if hdModels {
		// 정밀 말(mount.go)의 목·머리 굵기에 맞춘 미늘 목가리개와 머리 덮개
		nax := n1.Sub(n0)
		crest := v3(-nax.Z, 0, nax.X).Norm()
		m.Loft(n0, nax, crest, nax.Len(), []ring{{0, 0.096 * s, 0.07 * s, -0.008 * s, 0, 0}, {0.3, 0.076 * s, 0.056 * s, 0.004 * s, 0, 0}, {0.65, 0.058 * s, 0.044 * s, 0.006 * s, 0, 0}, {1, 0.048 * s, 0.04 * s, 0.002 * s, 0, 0}}, 12, 0, lam, false)
		muz := hd.Add(v3(0.12*s, 0, -0.1*s))
		hax := muz.Sub(hd)
		m.Loft(hd.Add(hax.Norm().Mul(-0.025*s)), hax, v3(-hax.Z, 0, hax.X), hax.Len()*0.9, []ring{{0, 0.036 * s, 0.038 * s, 0.004 * s, 0, 0}, {0.3, 0.044 * s, 0.04 * s, 0.006 * s, 0, 0}, {0.8, 0.034 * s, 0.03 * s, 0.006 * s, 0, 0}, {1, 0.028 * s, 0.026 * s, 0.004 * s, 0, 0}}, 12, 0, lam.Scale(1.1), false)
	} else {
		m.Rod(n0.Add(v3(0.01*s, 0, 0)), n1, 0.066*s, 0.045*s, 8, lam)
		m.Ellipsoid(hd.Add(v3(0.0, 0, 0.016*s)), hd.Add(v3(0.12*s, 0, -0.045*s)), 0.039*s, 8, lam.Scale(1.1))
	}
	m.SetMat(old)
}

// eaTack: 가슴걸이와 후걸이에 단 붉은 술(조선·명·일본·몽골 말)
func eaTack(m *Mesh, s, h float64) {
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	strap := hexc(0x5a1a14)
	red := hexc(0xc82a20)
	arc := func(cx, r, z float64, a0, a1 float64, n int) {
		var prev V3
		for i := 0; i <= n; i++ {
			a := a0 + (a1-a0)*float64(i)/float64(n)
			p := v3((cx+r*math.Cos(a))*s, r*math.Sin(a)*s, z*s)
			if i > 0 {
				m.Rod(prev, p, 0.005*s, 0.005*s, 3, strap)
			}
			if i%2 == 1 || n <= 3 {
				m.SetMat(MatFur)
				m.Cone(p.X, p.Y, p.Z-0.06*s, 0.06*s, 0.014*s, 4, red)
				m.SetMat(MatFlat)
			}
			prev = p
		}
	}
	arc(0.2, 0.128, h+0.15, -1.25, 1.25, 6)
	arc(-0.2, 0.125, h+0.16, math.Pi-1.0, math.Pi+1.0, 4)
}
