package main

import (
	"fmt"
	"math"
	"os"
	"strings"
)

// 고유 승급의 모형 계열은 실제 자료의 ID 연결에서 가져온다.
// EORGAN/UORGAN처럼 내부 이름의 정예 접두어가 서로 달라도 기본형을
// 잃지 않는다. 정예 장식·무기 길이·시대 복식에는 원래 유닛을 계속 쓴다.
// 자료를 바꾸거나 생산 허용 목록을 넓히지 않으며 새 문명의 승급도 따른다.
func uniqueModelCode58(u *UnitData) string {
	if GD != nil && u.ID != 0 {
		for _, c := range GD.Civs {
			for _, uu := range c.UU {
				if uu.Elite == u.ID && uu.ID != u.ID {
					if base := GD.Units[uu.ID]; base != nil {
						return base.Int
					}
				}
			}
		}
	}
	return u.Int
}

// 3×3 축사: 문명별 집채에 넓은 가축 문, 낮은 울타리와 여물통을 붙인다.
// 가축 수와 무관한 정적 모형이므로 기존 건물 스프라이트 캐시를 그대로 쓴다.
func nurseryMesh58(c *CivData, age int, col RGB) *Mesh {
	st := ageStyle(styleOf(c), age)
	m := NewMesh()
	m.Edges = true
	wood := st.Wood
	h := .80
	kt := kitOf(c)
	if kt != nil && kt.tent != (RGB{}) {
		// 유목 문명: 같은 펠트와 목재로 지은 긴 축사 차양.
		m.Begin(1)
		m.SetMat(MatCloth)
		m.Box(.38, .32, .02, 2.62, 1.58, h, kt.tent, kt.tent)
		m.Begin(2)
		m.GableX(.38, .32, 2.62, 1.58, h, .48, .10, kt.tent.Scale(.94), kt.tent)
		m.SetMat(MatPlank)
		for _, x := range []float64{.38, 1.5, 2.62} {
			m.Rod(v3(x, .32, .02), v3(x, .32, h+.04), .028, .028, 5, wood)
			m.Rod(v3(x, 1.58, .02), v3(x, 1.58, h+.04), .028, .028, 5, wood)
		}
	} else if !sampleHall(m, c, st, age, .38, .32, 2.62, 1.58, h) {
		hall(m, st, age, .38, .32, 2.62, 1.58, h, false)
	}
	// 깊이 버퍼에서 벽에 묻히지 않도록 문과 빗장을 바깥에 붙인다.
	m.Begin(3)
	m.SetMat(MatFlat)
	wface{'y', 1.592}.quad(m, darkDoor, 1.04, .02, 1.96, .66, .004)
	m.SetMat(MatPlank)
	for _, x := range []float64{1.01, 1.96} {
		m.Box(x, 1.59, .01, x+.035, 1.64, .70, wood, wood.Scale(1.1))
	}
	m.Box(1.01, 1.59, .66, 1.995, 1.64, .72, wood, wood.Scale(1.1))
	// 양쪽으로 연 판자 문. 가운데 검은 틈은 가축 출입구로 읽힌다.
	for _, side := range []float64{-1, 1} {
		x := 1.50 + side*.51
		q := x + side*.28
		y := 1.78
		m.Face(wood, v3(x, 1.645, .02), v3(q, y, .02), v3(q, y, .64), v3(x, 1.645, .64))
		for _, z := range []float64{.15, .50} {
			m.Rod(v3(x, 1.65, z), v3(q, y+.005, z), .013, .013, 4, wood.Scale(.7))
		}
		m.Rod(v3(x, 1.65, .13), v3(q, y+.005, .52), .012, .012, 4, wood.Scale(.7))
	}
	// 회랑과 마당의 목책. 상자 하나로 둘러치지 않아 안쪽이 가려지지 않는다.
	nurseryFence58(m, wood, .20, .20, 2.80, .20)
	nurseryFence58(m, wood, .20, .20, .20, 2.80)
	nurseryFence58(m, wood, 2.80, .20, 2.80, 2.80)
	nurseryFence58(m, wood, .20, 2.80, 1.10, 2.80)
	nurseryFence58(m, wood, 1.90, 2.80, 2.80, 2.80)
	// 낮은 앞문과 문명 고유 색 띠, 작은 소유자 표식.
	nurseryFence58(m, wood, 1.10, 2.80, 1.90, 2.80)
	m.Rod(v3(1.1, 2.805, .12), v3(1.9, 2.805, .37), .016, .016, 4, wood.Scale(.8))
	m.SetMat(MatCloth)
	m.Face(st.Accent, v3(1.18, 2.83, .26), v3(1.82, 2.83, .26), v3(1.82, 2.83, .34), v3(1.18, 2.83, .34))
	m.Face(col, v3(1.43, 2.835, .25), v3(1.57, 2.835, .25), v3(1.57, 2.835, .35), v3(1.43, 2.835, .35))
	// 여물통: 속을 비운 나무 통과 낮게 담긴 마른 풀.
	m.Begin(3)
	m.SetMat(MatPlank)
	m.Box(.37, 2.05, .08, .92, 2.09, .29, wood, wood)
	m.Box(.37, 2.35, .08, .92, 2.39, .29, wood, wood)
	m.Box(.37, 2.09, .08, .41, 2.35, .29, wood, wood)
	m.Box(.88, 2.09, .08, .92, 2.35, .29, wood, wood)
	m.SetMat(MatThatch)
	m.Box(.42, 2.10, .10, .87, 2.34, .24, hexc(0xb59b55), hexc(0xc7ae69))
	for _, x := range []float64{.48, .65, .82} {
		m.Rod(v3(x, 2.13, .24), v3(x+.06, 2.30, .31), .015, .01, 4, hexc(0xc8b46e))
	}
	// 물통도 네 벽과 수면을 따로 만든다.
	m.SetMat(MatStone)
	stone := st.Stone.Scale(.8)
	m.Box(2.16, 2.03, .02, 2.55, 2.08, .22, stone, stone)
	m.Box(2.16, 2.39, .02, 2.55, 2.44, .22, stone, stone)
	m.Box(2.16, 2.08, .02, 2.21, 2.39, .22, stone, stone)
	m.Box(2.50, 2.08, .02, 2.55, 2.39, .22, stone, stone)
	m.SetMat(MatFlat)
	m.Face(hexc(0x547e86), v3(2.21, 2.08, .13), v3(2.50, 2.08, .13), v3(2.50, 2.39, .13), v3(2.21, 2.39, .13))
	sampleAge(m, BNursery, age, col, 3)
	decorateSample(m, BNursery, st, age, 3)
	return m
}

func nurseryFence58(m *Mesh, wood RGB, x0, y0, x1, y1 float64) {
	m.Begin(1)
	m.SetMat(MatPlank)
	a, b := v3(x0, y0, .02), v3(x1, y1, .02)
	n := max(1, int(math.Ceil(b.Sub(a).Len()/.43)))
	for i := 0; i <= n; i++ {
		p := lerp3(a, b, float64(i)/float64(n))
		m.Rod(p, p.Add(v3(0, 0, .44)), .025, .022, 5, wood)
	}
	for _, z := range []float64{.17, .35} {
		m.Rod(a.Add(v3(0, 0, z)), b.Add(v3(0, 0, z)), .018, .018, 4, wood.Scale(1.08))
	}
}

// 무장/공성 충각 전상의 머리 보호판과 옆구리 갑옷. 다른 코끼리에는 붙이지 않는다.
func armoredElephant58(m *Mesh, l Look, st *ArtStyle) {
	s := l.Scale
	P := func(x, y, z float64) V3 { return v3(x*s, y*s, z*s) }
	m.Begin(2)
	m.SetMat(MatMetal)
	metal := st.Metal.Mix(hexc(0x4c4c4a), .6)
	for _, side := range []float64{-1, 1} {
		for i := 0; i < 4; i++ {
			x := -.25 + float64(i)*.12
			m.Face(metal, P(x, side*.26, .61), P(x+.105, side*.26, .61), P(x+.105, side*.30, .32), P(x, side*.30, .32))
		}
		m.Face(metal.Scale(1.12), P(.34, side*.11, .85), P(.47, side*.11, .78), P(.54, side*.075, .68), P(.43, side*.075, .69))
	}
	m.SetMat(MatCloth)
	m.Rod(P(-.26, -.265, .59), P(.24, -.265, .59), .012*s, .012*s, 4, st.Accent)
	m.Rod(P(-.26, .265, .59), P(.24, .265, .59), .012*s, .012*s, 4, st.Accent)
}

// 견인 투석기: 균형추 대신 짧은 팔의 여러 밧줄을 사람이 당기는 가벼운 틀.
// 긴 투석 팔·늘어진 돌주머니·두 명의 견인 인원으로 충차와 명확히 구분한다.
func tractionTrebuchetMesh58(m *Mesh, st *ArtStyle, pc RGB, walk, atk float64) {
	wood := st.Wood.Mix(hexc(0x8a6a44), .25)
	m.Begin(1)
	m.SetMat(MatPlank)
	for _, y := range []float64{-.20, .20} {
		m.Box(-.43, y-.03, .08, .43, y+.03, .15, wood, wood)
		m.Rod(v3(-.28, y, .15), v3(0, y, .68), .027, .024, 5, wood)
		m.Rod(v3(.28, y, .15), v3(0, y, .68), .027, .024, 5, wood)
		m.Rod(v3(-.18, y, .34), v3(.18, y, .34), .018, .018, 4, wood.Scale(.85))
		for _, x := range []float64{-.31, .31} {
			wheel(m, v3(x, y*1.22, .095), .095, wood.Scale(.8))
		}
	}
	m.Rod(v3(-.35, -.20, .12), v3(-.35, .20, .12), .025, .025, 5, wood)
	m.Rod(v3(.35, -.20, .12), v3(.35, .20, .12), .025, .025, 5, wood)
	m.Rod(v3(0, -.24, .68), v3(0, .24, .68), .026, .026, 6, st.Metal)
	a := .28 + atk*1.35
	long := v3(-math.Cos(a)*.68, 0, .68+math.Sin(a)*.68)
	short := v3(math.Cos(a)*.24, 0, .68-math.Sin(a)*.24)
	m.Rod(short, long, .026, .017, 6, wood)
	m.SetMat(MatCloth)
	rope := hexc(0xc2ac7a)
	sling := long.Add(v3(-.07, 0, -.23))
	for _, y := range []float64{-.035, .035} {
		m.Rod(long.Add(v3(0, y, 0)), sling.Add(v3(0, y, 0)), .004, .004, 3, rope)
	}
	m.Face(hexc(0x72553a), sling.Add(v3(-.06, -.045, .025)), sling.Add(v3(.06, -.045, .025)), sling.Add(v3(.06, .045, .025)), sling.Add(v3(-.06, .045, .025)), sling.Add(v3(0, 0, -.035)))
	if atk < .65 {
		m.SetMat(MatRock)
		m.Sphere(sling.X, sling.Y, sling.Z+.025, .042, 8, hexc(0x88877c))
	}
	crew := Look{Scale: .48, Helm: HelmNone, Weapon: WNone}
	for _, y := range []float64{-.34, .34} {
		base := v3(.53, y, 0)
		humanMesh(m, st, crew, pc, base, humanPose{walk: walk * .4})
		m.Begin(3)
		m.SetMat(MatCloth)
		m.Rod(short.Add(v3(0, y*.14, 0)), base.Add(v3(.04, -math.Copysign(.05, y), .20-atk*.05)), .005, .005, 3, rope)
	}
}

func revision58Sheet(kind string) ([]*Sprite, []string) {
	var cells []*Sprite
	var labels []string
	add := func(m *Mesh, scale float64, label string) {
		cells = append(cells, RenderMesh(m, scale, true, .3))
		labels = append(labels, label)
	}
	if kind == "revision58models" {
		for _, it := range []struct {
			key string
			ids [2]int
		}{{"portugal", [2]int{1001, 1003}}, {"angkor_realm", [2]int{1120, 1122}}, {"england", [2]int{8, 530}},
			{"comuni", [2]int{866, 868}}, {"maghreb", [2]int{1007, 1009}}, {"maghreb", [2]int{1010, 1012}},
			{"norse", [2]int{692, 694}}, {"mexica", [2]int{725, 726}}, {"slavia", [2]int{876, 878}},
			{"manden", [2]int{1013, 1015}}, {"gothia", [2]int{2708, 2709}}, {"portugal", [2]int{1004, 1006}},
			{"hindsultan", [2]int{1744, 1746}}, {"zhongyuan", [2]int{1904, 1907}}, {"caowei", [2]int{1942, 1942}}} {
			c := GD.CivByKey[it.key]
			for _, id := range it.ids {
				u := GD.Units[id]
				scale := 4.0
				if u.Cat == "siege" || u.Cat == "ship" {
					scale = 2.5
				}
				add(unitMesh(u, c, playerColors[0], .4, 0, 0), scale, fmt.Sprintf("%s · %d", u.Name, id))
			}
		}
		return cells, labels
	}
	keys := []string{"england", "portugal", "haedong", "nihon", "siam_realm", "angkor_realm", "ulus", "caliphate", "manden", "mexica", "kemet", "athens", "yinshang", "yamato_court", "roma", "caowei"}
	if v := os.Getenv("SHEET_CIVS"); v != "" {
		keys = strings.Split(v, ",")
	}
	for _, key := range keys {
		c := GD.CivByKey[key]
		if c == nil {
			continue
		}
		if kind == "revision58barnages" {
			for age := 0; age < 4; age++ {
				add(nurseryMesh58(c, age, playerColors[0]), 1.4, fmt.Sprintf("%s · %d", key, age+1))
			}
		} else {
			add(buildingMesh(BHouse, c, playerColors[0], 2), 1.4, key+" · "+BHouse.Name())
			add(nurseryMesh58(c, 2, playerColors[0]), 1.4, key+" · "+BNursery.Name())
		}
	}
	return cells, labels
}
