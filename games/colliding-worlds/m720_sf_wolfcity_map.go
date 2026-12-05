package main

import "math"

// 겨울 늑대들의 도시(p_vorlisk): 도시·입체 지형 탭의 눈 덮인 지도.
//   - 낮은 언덕이 흩어진 눈 평원. 북쪽으로 갈수록 땅이 높아지고 북쪽 끝은 높은 산이 막는다.
//   - 가운데 언덕 위 석조 요새(mkWolfKeep, 지나갈 수 없는 지형 장식)를 강 해자가 두르고,
//     여덟 갈래 강이 모두 해자에서 뻗어 나가 땅을 구역으로 나눈다(곁가지 지류 포함).
//   - 강: 가운데는 열린 물(깊음, 땅 유닛 못 건넘), 양쪽 둑은 얼어붙은 얕은 물(연안 얼음, 걸어서 지나감).
//     건널목은 강을 가로지르는 얼음 띠(얕은 물 + 얼음)라 땅 유닛은 건너고 배는 막힌다.
//   - 동쪽 끝은 열린 바다(항구·배 가능). 바다 북동 구석만 유빙.

const (
	wolfKey    = "p_vorlisk"
	mkWolfKeep = int8(90)
)

var wolfCenter = icePoint251{.46, .53}

const wolfMoatR = .105

// wolfGateAngle: 요새 정문과 해자 다리(건널목)의 방향(동쪽 0, 남쪽 π/2).
const wolfGateAngle = 3 * math.Pi / 8

// 해자에서 바깥으로 뻗는 강(첫 점은 해자 위). 마지막 둘은 바다로 흘러든다.
var wolfRivers = [][]icePoint251{
	{{.455, .425}, {.44, .33}, {.47, .24}, {.43, .15}, {.45, .075}},           // 북
	{{.385, .455}, {.30, .40}, {.22, .33}, {.15, .26}, {.07, .21}},            // 북서
	{{.355, .535}, {.27, .56}, {.18, .53}, {.09, .57}, {.0, .55}},             // 서
	{{.39, .61}, {.33, .70}, {.27, .78}, {.20, .87}, {.14, 1.0}},              // 남서
	{{.465, .635}, {.49, .72}, {.46, .81}, {.50, .90}, {.48, 1.0}},            // 남
	{{.54, .60}, {.62, .68}, {.70, .74}, {.78, .80}, {.86, .84}, {.96, .86}},  // 남동 → 바다
	{{.565, .525}, {.65, .51}, {.73, .55}, {.81, .52}, {.96, .50}},            // 동 → 바다
	{{.53, .45}, {.60, .37}, {.67, .29}, {.74, .22}, {.81, .15}, {.84, .085}}, // 북동
}

// 곁가지 지류(강에서 갈라져 구역 안에서 끝남) — 그물처럼 보이게.
var wolfBranches = [][]icePoint251{
	{{.30, .40}, {.27, .48}, {.21, .47}},
	{{.27, .78}, {.36, .82}, {.39, .90}},
	{{.70, .74}, {.68, .84}, {.62, .90}},
	{{.67, .29}, {.60, .22}, {.57, .14}},
	{{.22, .33}, {.27, .24}, {.25, .16}},
	{{.73, .55}, {.75, .64}},
}

// 건널목: 강 번호와 강을 따라간 비율.
var wolfFords = [][2]float64{
	{0, .30}, {0, .72}, {1, .32}, {1, .74}, {2, .30}, {2, .70}, {3, .30}, {3, .72},
	{4, .30}, {4, .70}, {5, .26}, {5, .62}, {6, .30}, {6, .66}, {7, .28}, {7, .66},
}

func wolfSeaEdge(v float64) float64 {
	return .885 + .022*math.Sin(v*9.1+.4) + .012*math.Sin(v*23+1.1)
}

// wolfDist: 점과 꺾은선 사이 거리와, 가장 가까운 곳의 선을 따라간 비율(0~1).
func wolfDist(x, y float64, line []icePoint251) (float64, float64) {
	best, at := math.Inf(1), 0.
	total := 0.
	for i := 1; i < len(line); i++ {
		total += math.Hypot(line[i].x-line[i-1].x, line[i].y-line[i-1].y)
	}
	run := 0.
	for i := 1; i < len(line); i++ {
		a, b := line[i-1], line[i]
		dx, dy := b.x-a.x, b.y-a.y
		l2 := dx*dx + dy*dy
		t := 0.
		if l2 > 0 {
			t = math.Max(0, math.Min(1, ((x-a.x)*dx+(y-a.y)*dy)/l2))
		}
		px, py := a.x+t*dx, a.y+t*dy
		if d := math.Hypot(x-px, y-py); d < best {
			best, at = d, (run+t*math.Sqrt(l2))/total
		}
		run += math.Sqrt(l2)
	}
	return best, at
}

type wolfCell struct {
	z      float64
	t      Terrain
	ford   bool
	riverD float64 // 가장 가까운 강·해자 중심선까지 거리(칸)
}

// wolfCellAt: s = 지도 한 변의 칸 수(거리를 칸 단위로 재기 위해).
func wolfCellAt(x, y, s float64) wolfCell {
	c := wolfCell{t: TGrass2}
	// 강·해자까지 거리(칸)
	wob := .006*math.Sin(x*41+y*17) + .004*math.Sin(y*53-x*29)
	rd := math.Abs(math.Hypot(x-wolfCenter.x, y-wolfCenter.y)-wolfMoatR-wob*.5) * s
	ford := false
	moatA := math.Atan2(y-wolfCenter.y, x-wolfCenter.x)
	for k := 0; k < 4; k++ {
		a := float64(k)*math.Pi/2 + math.Pi/4
		if k == 0 {
			a = wolfGateAngle // 정문 다리 밑 건널목(요새 정문이 이쪽을 본다)
		}
		da := math.Abs(math.Remainder(moatA-a, 2*math.Pi)) * wolfMoatR * s
		if da < 1.6 && rd < 3 {
			ford = true
		}
	}
	for i, r := range wolfRivers {
		d, at := wolfDist(x, y, r)
		d = math.Abs(d+wob) * s
		if d < rd {
			rd = d
		}
		if d < 3 {
			for _, f := range wolfFords {
				if int(f[0]) == i && math.Abs(at-f[1])*wolfLen(r)*s < 1.6 {
					ford = true
				}
			}
		}
	}
	for _, r := range wolfBranches {
		d, _ := wolfDist(x, y, r)
		d = math.Abs(d+wob) * s
		if d < rd {
			rd = d
		}
	}
	c.riverD = rd
	// 높이: 북쪽으로 오르는 땅 + 낮은 언덕 + 가운데 요새 언덕
	north := math.Pow(reliefClamp((.55-y)/.55), 1.5)
	hills := .0045*(1+math.Sin(x*17+y*6)*math.Cos(y*13-x*4)) + .004*hill27(x, y, .22, .70, .09, .07) + .004*hill27(x, y, .70, .66, .08, .09) +
		.004*hill27(x, y, .25, .30, .08, .07) + .0035*hill27(x, y, .66, .34, .07, .08)
	base := .004 + .045*north + hills + .03*hill27(x, y, wolfCenter.x, wolfCenter.y, .075, .075)
	valley := .5 + .5*reliefClamp((rd-1.5)/7)
	c.z = base * valley
	// 지형
	sea := x > wolfSeaEdge(y)
	switch {
	case sea:
		c.t, c.z = TWater, .0009
	case rd < 1.1 && !ford:
		c.t = TWater
	case rd < 2.2 || ford && rd < 3:
		c.t, c.ford = TShallow, ford
	default:
		c.t = wolfLand(x, y, north, rd)
	}
	return c
}

// wolfLand: 강·바다가 아닌 땅의 겉흙. 고원 침엽수림 사이로 갈색·회색 황야(TGrass2)와 이끼 낀 툰드라(TGrass),
// 드러난 바위(TDirt), 군데군데 눈밭(TSnow). 북쪽 산으로 갈수록 눈과 바위가 많아진다.
// (겉흙 종류는 보기만 바꾼다: 길찾기·건설·자원은 같다.)
func wolfLand(x, y, north, rd float64) Terrain {
	// 부드러운 얼룩 무늬(-1..1)
	n1 := .5*math.Sin(x*21+y*9+.7)*math.Cos(y*17-x*6) + .3*math.Sin(x*47-y*31+2.1) + .2*math.Sin(x*83+y*71+.4)
	n2 := .55*math.Sin(x*29-y*23+1.3) + .45*math.Cos(x*13+y*41-.8)
	snow := -.55 + 1.25*north // 남쪽은 눈이 드물고 북쪽은 대부분 눈
	if rd < 3.2 {
		snow += .25 // 강가 얼음 둑 옆은 눈이 남는다
	}
	switch {
	case n1 < snow:
		return TSnow
	case north > .45 && n2 > .2 || n2 > .62:
		return TDirt // 드러난 바위
	case n2 < -.25:
		return TGrass // 이끼·툰드라
	}
	return TGrass2 // 갈색·회색 황야
}

func wolfLen(r []icePoint251) float64 {
	l := 0.
	for i := 1; i < len(r); i++ {
		l += math.Hypot(r[i].x-r[i-1].x, r[i].y-r[i-1].y)
	}
	return l
}

func wolfGround(x, y float64) (float64, Terrain) {
	c := wolfCellAt(x, y, 120)
	return c.z, c.t
}

func wolfPalette(p *Planet) {
	frostwardPalette251(p)
	// 고원과 침엽수림: 눈은 군데군데, 사이는 갈색·회색 황야와 바위, 물은 짙다
	p.Pal[TGrass] = [2]RGB{hexc(0x6f6f55), hexc(0x56583f)}  // 이끼·툰드라
	p.Pal[TGrass2] = [2]RGB{hexc(0x857a66), hexc(0x675e4e)} // 갈색·회색 황야
	p.Pal[TDirt] = [2]RGB{hexc(0x75797b), hexc(0x56595c)}   // 드러난 바위
	p.Pal[TSnow] = [2]RGB{hexc(0xe4ebef), hexc(0xc6d2da)}
	p.Pal[TForest] = [2]RGB{hexc(0x3d4a3a), hexc(0x29342a)} // 침엽수림 바닥
	p.Water = [2]RGB{hexc(0x2f5361), hexc(0x14283a)}
	p.Plant = plConifer
	p.PlantA, p.PlantB = hexc(0x26422f), hexc(0x1c3326)
}

func (c *mapCtx) buildWolfCity() {
	m, n := c.m, c.n
	s := float64(n)
	m.Relief = make([]uint8, (n+1)*(n+1))
	c.lanes = make([]bool, n*n)
	for y := 0; y <= n; y++ {
		for x := 0; x <= n; x++ {
			cc := wolfCellAt(float64(x)/s, float64(y)/s, s)
			m.Relief[y*(n+1)+x] = uint8(math.Min(245, math.Round(cc.z*s*12)))
		}
	}
	noise := newNoise(c.r, 41, 4.8)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			u, v := (float64(x)+.5)/s, (float64(y)+.5)/s
			cc := wolfCellAt(u, v, s)
			i := m.I(x, y)
			m.T[i] = cc.t
			if isLandT(cc.t) && cc.riverD > 3.5 && noise.at(float64(x), float64(y)) > .77 {
				m.T[i] = TForest
			}
		}
	}
	c.g.shoreline()
	// 북쪽 끝 산맥(바다 앞까지)
	for k := 0; ; k++ {
		u := .035 + float64(k)*.062
		if u > wolfSeaEdge(.04)-.05 {
			break
		}
		v := .038 + .012*math.Sin(float64(k)*1.9)
		fp := max(5, int(math.Round(s*(.082+.012*math.Sin(float64(k)*2.7)))))
		c.marker(u*s, v*s, fp, mkMount, k%7, .9)
		c.g.megas[len(c.g.megas)-1].H = int8(4 + (k*5)%4)
	}
	// 가운데 요새(지나갈 수 없는 장식). 해자 안쪽 언덕 둘레는 걸어 다닌다.
	fp := max(9, int(math.Round(s*.118)))
	c.marker(wolfCenter.x*s, wolfCenter.y*s, fp, mkWolfKeep, 0, .80)
	for i := range m.T {
		if m.Occ[i] == megaOcc && m.T[i] == TForest {
			m.T[i] = TSnow
		}
	}
	c.namedStarts()
	c.namedLanes()
	c.smoothRelief()
}

// wolfIceMask: 강 둑·건널목(얕은 물)은 얼어붙은 연안 얼음, 강 가운데 깊은 물은 열려 있다.
// 강에 항구 자리(3×3 깊은 물)가 생기지 않도록 그런 곳의 가운데 칸은 유빙으로 막는다(합류점).
// 바다는 열려 있고 북동 구석만 유빙이다.
func wolfIceMask(m *Map) []bool {
	n := m.W
	s := float64(n)
	ice := make([]bool, len(m.T))
	sea := func(x, y int) bool {
		return (float64(x)+.5)/s > wolfSeaEdge((float64(y)+.5)/s)-.035
	}
	for y := 0; y < m.H; y++ {
		for x := 0; x < n; x++ {
			i := m.I(x, y)
			t := m.T[i]
			if !shipWaterT(t) {
				continue
			}
			v := (float64(y) + .5) / s
			if sea(x, y) {
				if v < .075+.02*math.Sin(float64(x)*.7) {
					ice[i] = true
				}
				continue
			}
			if t == TShallow {
				ice[i] = true
			}
		}
	}
	for y := 0; y+2 < m.H; y++ {
		for x := 0; x+2 < n; x++ {
			if sea(x+1, y+1) {
				continue
			}
			all := true
			for dy := 0; dy < 3 && all; dy++ {
				for dx := 0; dx < 3; dx++ {
					j := m.I(x+dx, y+dy)
					if m.T[j] != TWater || ice[j] {
						all = false
						break
					}
				}
			}
			if all {
				ice[m.I(x+1, y+1)] = true
			}
		}
	}
	return ice
}

func init() {
	planetFXs[wolfKey] = planetFX{wxSnow, dtSnow, .25, RGB{}}
}

// wolfTreeMesh: 겨울 늑대들의 도시의 짙은 초록 전나무. 층층이 처진 가지에 눈이 살짝 얹힌다(변형마다 높이·눈 양이 다르다).
func wolfTreeMesh(v int) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	h := 1.05 + .12*float64(v%4)
	m.SetMat(MatBark)
	m.Rod(v3(0, 0, 0), v3(0, 0, h*.35), .06, .045, 6, hexc(0x4a3828))
	m.SetMat(MatLeaf)
	tiers := 5
	greens := []RGB{hexc(0x1f3a2a), hexc(0x24432f), hexc(0x2a4a33), hexc(0x1b3326)}
	snowy := .5 + .1*float64(v%3)
	for i := 0; i < tiers; i++ {
		t := float64(i) / float64(tiers)
		z0 := h * (.16 + .62*t)
		r := .34 * (1 - .72*t)
		th := h * .3
		col := greens[(i+v)%len(greens)]
		rot := float64(v)*.7 + float64(i)*.9
		// 처진 가지 끝(아래 테두리를 톱니로)
		n := 9
		var rim []V3
		for k := 0; k < n; k++ {
			a := float64(k)/float64(n)*2*math.Pi + rot
			rr := r * (.86 + .22*math.Abs(math.Sin(float64(k*5+i+v))))
			rim = append(rim, v3(math.Cos(a)*rr, math.Sin(a)*rr, z0-.03*float64(k%2)))
		}
		apex := v3(0, 0, z0+th)
		for k := 0; k < n; k++ {
			j := (k + 1) % n
			m.Face(col.Scale(.9+.15*math.Sin(float64(k+i))), rim[k], rim[j], apex)
			// 눈: 가지 위쪽(꼭짓점 가까이)만, 바람 반대쪽은 비운다
			if math.Sin(float64(k)*1.7+float64(v+i)) > -.5 {
				a, b := lerp3(rim[k], apex, 1-snowy), lerp3(rim[j], apex, 1-snowy)
				a.Z += .004
				b.Z += .004
				m.SetMat(MatFlat)
				m.Face(hexc(0xe8eef2), a, b, lerp3(apex, v3(0, 0, apex.Z), 0).Add(v3(0, 0, .004)))
				m.SetMat(MatLeaf)
			}
		}
	}
	m.SetMat(MatFlat)
	m.Cone(0, 0, h*.94, h*.1, .03, 5, hexc(0xe8eef2))
	return m
}
