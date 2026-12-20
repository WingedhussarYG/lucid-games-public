package main

import "math"

func fieldBolt(m *Mesh, l Look, c V3, k float64) {
	switch l.Equipment {
	case kitCoLoa:
		// 세 날이 서로 120도를 이루는 청동 촉과 장전한 한 발.
		bronze := hexc(0xae8947)
		a := c.Add(v3(-.028, 0, .018).Mul(k))
		b := c.Add(v3(.123, 0, .018).Mul(k))
		m.SetMat(MatPlank)
		m.Rod(a, b, .003*k, .003*k, 5, hexc(0xb89c6e))
		m.SetMat(MatMetal)
		tip := b.Add(v3(.042*k, 0, 0))
		m.Rod(b, tip, .005*k, .001*k, 6, bronze.Scale(.72))
		for i := 0; i < 3; i++ {
			t := float64(i) * math.Pi * 2 / 3
			w := v3(0, math.Cos(t), math.Sin(t)).Mul(.014 * k)
			m.Face(bronze, b, b.Add(w), lerp3(b, tip, .42).Add(w.Mul(.83)), tip)
		}
	case kitCheonbo:
		m.SetMat(MatCloth)
		for _, x := range []float64{-.092, .044} {
			m.Box(c.X+x*k, c.Y-.016*k, c.Z-.016*k, c.X+(x+.019)*k, c.Y+.016*k, c.Z+.014*k, hexc(0x347a76), hexc(0xf5cd53))
		}
	}
}

func fieldHorseGear(m *Mesh, l Look, pc RGB, seat V3) {
	switch l.Equipment {
	case kitArambai:
		m.Begin(1)
		m.SetMat(MatCloth)
		a := seat.Add(v3(-.081, -.145, -.172))
		b := seat.Add(v3(-.167, -.139, .017))
		m.Rod(a, b, .029, .037, 8, hexc(0x71472a))
		m.Rod(lerp3(a, b, .83), lerp3(a, b, .92), .038, .038, 8, pc)
		for i := -1; i <= 1; i++ {
			q := b.Add(v3(.022*float64(i), 0, 0))
			end := q.Add(v3(-.061+.016*float64(i), 0, .082))
			m.SetMat(MatPlank)
			m.Rod(q, end, .004, .004, 4, hexc(0x9b733c))
			m.SetMat(MatFur)
			for _, d := range []float64{-1, 1} {
				m.Face(hexc(0xe9dab3), end, end.Add(v3(.013*d, -.01, -.001)), lerp3(q, end, .45))
			}
		}
	case kitEarlyTiger:
		// 1.14는 horseMesh가 안장과 가슴의 기준점에 쓰는 말 몸통 배율.
		m.Begin(1)
		m.SetMat(MatMetal)
		at := func(a, z float64) V3 {
			return v3(.15+(.175+.04*z)*math.Cos(a), .116*math.Sin(a), .366+.126*z).Mul(1.14)
		}
		for i := -5; i < 5; i++ {
			a, b := .298*float64(i), .298*float64(i+1)
			for row := 0; row < 3; row++ {
				r := float64(row) / 3
				m.Face(hexc(0x4d4b52).Scale(1+.12*float64(row)), at(a, r), at(b, r), at(b, r+.31), at(a, r+.31))
			}
			m.Rod(at(a, .9), at(b, .9), .006, .006, 4, pc)
		}
	}
}

// 개방형 가마 뒤쪽에 사수를 앉히고 두 손에 활줄 감개를 연결한다.
// 좌석은 코끼리의 높이 보정이 끝난 elephantHowdah의 기준점을 따라간다.
func boltElephantCrew(m *Mesh, st *ArtStyle, l Look, pc RGB, seat V3, t float64) {
	s := l.Scale
	p := func(x, y, z float64) V3 { return seat.Add(v3(x, y, z).Mul(s)) }
	crew := Look{Scale: .66 * s, Helm: HelmCap, Weapon: WNone, Equipment: kitBoltCrew}
	base := p(-.146, 0, .145)
	humanMesh(m, st, crew, pc, base, humanPose{sit: true})
	m.Begin(1)
	m.SetMat(MatPlank)
	m.Box(base.X-.046*s, -.12*s, base.Z-.038*s, base.X+.06*s, .12*s, base.Z, st.Wood.Scale(.8), st.Wood)
	for _, side := range []float64{-1, 1} {
		m.Rod(p(-.14, .14*side, .22), p(.14, .14*side, .22), .01*s, .01*s, 5, st.Wood)
		m.Rod(p(-.03, .2*side, .24), p(-.123+.35*t, 0, .236), .003*s, .003*s, 3, hexc(0xd6c9a4))
	}
	m.Rod(p(-.06, -.075, .208), p(-.06, .075, .208), .009*s, .009*s, 6, hexc(0x603617))
	m.Rod(p(-.096+.07*t, 0, .235), p(.31+.07*t, 0, .235), .006*s, .006*s, 6, hexc(0xba8943))
	m.SetMat(MatMetal)
	m.Rod(p(.301+.07*t, 0, .235), p(.362+.07*t, 0, .235), .014*s, .001*s, 6, st.Metal)
}

// 건물을 공격하는 동안만 공구와 등짐 사다리 대신 두 사람이
// 가로대를 함께 들어 올린다. 보조 인물도 같은 어깨·팔꿈치 동작을 쓴다.
func raiseSiegeLadder(m *Mesh, st *ArtStyle, l Look, pc RGB, t float64) {
	s := l.Scale
	humanMesh(m, st, l, pc, v3(0, .26*s, 0), humanPose{fight: true, attack: t})
	m.Begin(1)
	m.SetMat(MatPlank)
	wood := hexc(0x7c5631)
	tilt := .93 + .55*t
	axis := v3(math.Cos(tilt), 0, math.Sin(tilt))
	hand := v3(.13+.065*t, 0, .47+.19*t)
	at := func(y, z float64) V3 {
		return hand.Add(axis.Mul(z)).Add(v3(0, y, 0)).Mul(s)
	}
	for _, y := range []float64{.067, .193} {
		m.Rod(at(y, -hand.Z/axis.Z), at(y, .68), .013*s, .013*s, 6, wood)
	}
	for j := -4; j <= 5; j++ {
		a, b := .067, .193
		if j == 0 {
			a, b = -.09, .35
		}
		z := float64(j) * .123
		m.Rod(at(a, z), at(b, z), .009*s, .009*s, 5, wood.Scale(1.33))
	}
}
