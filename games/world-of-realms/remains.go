package main

import (
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// 건설 현장 모형, 쓰러진 유닛(시체)·무너진 건물(잔해), 건물 화염.

// ---- 건설 현장 ----

// constructStages: 건설 단계 수(단계마다 그림을 한 번 만든다)
const constructStages = 5

func constructStage(progress float64) int {
	s := int(progress * constructStages)
	if s >= constructStages {
		s = constructStages - 1
	}
	return s
}

// clipBelow: 다각형을 높이 hc 아래 부분만 남긴다(수평면으로 자르기).
func clipBelow(pts []V3, hc float64) []V3 {
	var out []V3
	n := len(pts)
	for i := 0; i < n; i++ {
		a, b := pts[i], pts[(i+1)%n]
		ain, bin := a.Z <= hc, b.Z <= hc
		if ain {
			out = append(out, a)
		}
		if ain != bin {
			t := (hc - a.Z) / (b.Z - a.Z)
			out = append(out, lerp3(a, b, t))
		}
	}
	return out
}

// constructionMesh: 다 지은 모형을 진행도만큼 아래부터 쌓아 올리고 비계·자재를 두른다.
func constructionMesh(full *Mesh, k BKind, st *ArtStyle, fw, fh int, stage int) *Mesh {
	maxZ := 0.0
	for _, p := range full.Parts {
		if p.Layer < 0 {
			continue
		}
		for _, f := range p.F {
			for _, v := range f.P {
				maxZ = math.Max(maxZ, v.Z)
			}
		}
	}
	frac := (float64(stage) + 0.6) / constructStages
	hc := maxZ * frac
	if stage == 0 {
		hc = math.Min(0.12, maxZ*0.1) // 터 닦기: 기초만
	}
	m := NewMesh()
	m.Edges = full.Edges
	m.Parts = m.Parts[:0]
	for _, p := range full.Parts {
		np := &Part{Layer: p.Layer, NoShad: p.NoShad}
		for _, f := range p.F {
			if p.Layer < 0 {
				np.F = append(np.F, f)
				continue
			}
			lo, hi := math.Inf(1), math.Inf(-1)
			for _, v := range f.P {
				lo, hi = math.Min(lo, v.Z), math.Max(hi, v.Z)
			}
			if lo > hc {
				continue
			}
			if hi <= hc {
				np.F = append(np.F, f)
				continue
			}
			c := clipBelow(f.P, hc)
			if len(c) < 3 {
				continue
			}
			nf := f
			nf.P = c
			nf.VA = nil
			np.F = append(np.F, nf)
		}
		if len(np.F) > 0 {
			m.Parts = append(m.Parts, np)
		}
	}
	W, H := float64(fw), float64(fh)
	wood := st.Wood.Mix(hexc(0xa08060), 0.35)
	// 터: 다진 흙과 말뚝·줄
	m.Begin(0)
	m.parts0NoShadow()
	m.SetMat(MatMud)
	dirt := hexc(0x8a7050)
	m.Face(dirt, v3(0.05, 0.05, 0.005), v3(W-0.05, 0.05, 0.005), v3(W-0.05, H-0.05, 0.005), v3(0.05, H-0.05, 0.005))
	m.Begin(1)
	m.SetMat(MatPlank)
	for _, c := range [][2]float64{{0.08, 0.08}, {W - 0.08, 0.08}, {W - 0.08, H - 0.08}, {0.08, H - 0.08}} {
		m.Rod(v3(c[0], c[1], 0), v3(c[0], c[1], 0.18), 0.02, 0.015, 4, wood)
	}
	if fw == 1 && fh == 1 && wallFam(k) != 0 {
		return m // 성벽 한 칸은 비계 없이
	}
	// 비계: 둘레 기둥과 층마다 발판
	if stage > 0 && stage < constructStages {
		top := hc + 0.25
		var posts [][2]float64
		step := 0.9
		for x := 0.0; x <= W+1e-6; x += math.Max(step, W/math.Ceil(W/step)) {
			posts = append(posts, [2]float64{x, -0.06}, [2]float64{x, H + 0.06})
		}
		for y := 0.0; y <= H+1e-6; y += math.Max(step, H/math.Ceil(H/step)) {
			posts = append(posts, [2]float64{-0.06, y}, [2]float64{W + 0.06, y})
		}
		for _, p := range posts {
			m.Rod(v3(p[0], p[1], 0), v3(p[0], p[1], top), 0.022, 0.02, 4, wood)
		}
		for z := 0.42; z < top-0.1; z += 0.42 {
			// 앞쪽 두 면(+x, +y)과 뒤쪽 두 면에 가로대·발판
			m.Box(-0.08, H+0.02, z, W+0.08, H+0.14, z+0.03, wood.Scale(0.9), wood)
			m.Box(W+0.02, -0.08, z, W+0.14, H+0.08, z+0.03, wood.Scale(0.9), wood)
			m.Rod(v3(-0.06, -0.06, z), v3(W+0.06, -0.06, z), 0.012, 0.012, 3, wood)
			m.Rod(v3(-0.06, -0.06, z), v3(-0.06, H+0.06, z), 0.012, 0.012, 3, wood)
		}
		// 엇대
		m.Rod(v3(0, H+0.06, 0), v3(math.Min(W, 1.2), H+0.06, top*0.8), 0.012, 0.012, 3, wood.Scale(0.85))
		m.Rod(v3(W+0.06, 0, 0), v3(W+0.06, math.Min(H, 1.2), top*0.8), 0.012, 0.012, 3, wood.Scale(0.85))
	}
	// 자재: 통나무 더미와 돌 블록
	if stage < constructStages-1 && W >= 2 {
		m.SetMat(MatLog)
		for i := 0; i < 3; i++ {
			z := 0.05 + float64(i)*0.07
			m.Rod(v3(W-0.25, 0.25+float64(i%2)*0.05, z), v3(W-0.25, 0.85, z), 0.035, 0.035, 5, wood.Scale(0.85))
			m.Rod(v3(W-0.33, 0.25+float64(i%2)*0.05, z), v3(W-0.33, 0.85, z), 0.035, 0.035, 5, wood.Scale(0.8))
		}
		m.SetMat(MatCut)
		for i := 0; i < 3; i++ {
			x := 0.25 + float64(i)*0.2
			m.Box(x, H-0.38, 0, x+0.17, H-0.22, 0.12, st.Stone, st.Stone.Scale(1.08))
		}
	}
	return m
}

// ---- 시체·잔해 ----

type Remain struct {
	X, Y    float64
	UID     int // 유닛 시체(0이면 건물 잔해)
	Civ     int
	Col     int
	Dir     int8
	FW, FH  int
	T, Life float64
}

const corpseLife = 45.0
const rubbleLife = 90.0

// addRemains: 시체 정리 때 남길 흔적을 만든다.
func (g *Game) addRemains(e *Ent) {
	if e.Owner < 0 || e.Owner >= len(g.P) {
		return
	}
	p := g.P[e.Owner]
	switch e.T {
	case EUnit:
		if e.IsShip() || e.IsHerd() || e.U == nil {
			return
		}
		g.Remains = append(g.Remains, &Remain{X: e.X, Y: e.Y, UID: e.U.ID, Civ: p.Civ.Index, Col: p.ColorIdx, Dir: dir8(e.Dir), Life: corpseLife})
	case EBuilding:
		if e.DeadT >= 1e8 || isFieldK(e.BK) || e.BK == BDock || !e.Built && e.Progress < 0.2 {
			return
		}
		g.Remains = append(g.Remains, &Remain{X: e.X, Y: e.Y, Civ: p.Civ.Index, Col: p.ColorIdx, FW: e.fw(), FH: e.fh(), Life: rubbleLife})
	}
	if len(g.Remains) > 600 {
		g.Remains = g.Remains[len(g.Remains)-600:]
	}
}

func (g *Game) updateRemains(dt float64) {
	k := 0
	for _, r := range g.Remains {
		r.T += dt
		if r.T < r.Life {
			g.Remains[k] = r
			k++
		}
	}
	for i := k; i < len(g.Remains); i++ {
		g.Remains[i] = nil
	}
	g.Remains = g.Remains[:k]
}

// deadMesh: 쓰러진 유닛(사람은 뒤로, 말·코끼리는 옆으로 눕고 공성 무기는 부서져 기운다)
func deadMesh(u *UnitData, civ *CivData, pc RGB, dir float64) *Mesh {
	m := unitMesh(u, civ, pc, dir, 0, 0)
	l := baseLook(u, styleOf(civ))
	side := l.Mount != MFoot || l.Siege != "" || l.Cart != ""
	fall := dir
	if !side {
		fall += 0.75 // 화면 세로축과 겹치지 않게 비스듬히 쓰러진다
	}
	fx, fy := math.Cos(fall), math.Sin(fall)
	sx, sy := -fy, fx
	th := 82 * math.Pi / 180
	if l.Siege != "" || l.Cart != "" {
		th = 18 * math.Pi / 180
	}
	c, s := math.Cos(th), math.Sin(th)
	minZ := math.Inf(1)
	m.Transform(func(p V3) V3 {
		a := p.X*fx + p.Y*fy // 앞
		b := p.X*sx + p.Y*sy // 옆
		z := p.Z
		if side {
			b, z = b*c-z*s, b*s+z*c
		} else {
			a, z = a*c-z*s, a*s+z*c
		}
		q := V3{fx*a + sx*b, fy*a + sy*b, z}
		minZ = math.Min(minZ, q.Z)
		return q
	})
	m.Transform(func(p V3) V3 { return V3{p.X, p.Y, p.Z - minZ + 0.01} })
	// 핏자국 대신 어두운 땅 얼룩
	m.Begin(0)
	m.parts0NoShadow()
	stain := hexc(0x3a2a20)
	var pts []V3
	for i := 0; i < 8; i++ {
		a := float64(i) / 8 * 2 * math.Pi
		pts = append(pts, v3(math.Cos(a)*0.3-fx*0.25, math.Sin(a)*0.22-fy*0.25, 0.004))
	}
	m.Face(stain, pts...)
	m.cur.F[len(m.cur.F)-1].Alpha = 0.35
	return m
}

// rubbleMesh: 무너진 건물 터의 돌무더기·그을린 들보
func rubbleMesh(fw, fh int, st *ArtStyle, seed int64) *Mesh {
	r := rand.New(rand.NewSource(seed))
	m := NewMesh()
	m.Edges = true
	W, H := float64(fw), float64(fh)
	m.Begin(0)
	m.parts0NoShadow()
	m.SetMat(MatMud)
	ash := hexc(0x4a4038)
	m.Face(ash, v3(0.1, 0.1, 0.004), v3(W-0.1, 0.1, 0.004), v3(W-0.1, H-0.1, 0.004), v3(0.1, H-0.1, 0.004))
	m.Begin(1)
	m.SetMat(MatStone)
	stone := st.Stone.Scale(0.85)
	n := int(W*H*6) + 4
	for i := 0; i < n; i++ {
		x, y := 0.15+r.Float64()*(W-0.3), 0.15+r.Float64()*(H-0.3)
		s := 0.06 + r.Float64()*0.12
		h := 0.04 + r.Float64()*0.12
		c := stone.Scale(0.75 + r.Float64()*0.35)
		m.Box(x-s, y-s*0.8, 0, x+s, y+s*0.8, h, c, c.Scale(1.08))
	}
	// 무너진 벽 조각
	for i := 0; i < int(W+H)/2+1; i++ {
		x, y := 0.3+r.Float64()*(W-0.6), 0.3+r.Float64()*(H-0.6)
		w, d := 0.2+r.Float64()*0.4, 0.1+r.Float64()*0.08
		m.Box(x, y, 0, x+w, y+d, 0.15+r.Float64()*0.35, stone, stone.Scale(1.05))
	}
	m.SetMat(MatLog)
	char := hexc(0x2a2420)
	for i := 0; i < int(W*H)+2; i++ {
		x0, y0 := 0.2+r.Float64()*(W-0.4), 0.2+r.Float64()*(H-0.4)
		a := r.Float64() * math.Pi
		l := 0.4 + r.Float64()*0.8
		m.Rod(v3(x0, y0, 0.05), v3(x0+math.Cos(a)*l, y0+math.Sin(a)*l, 0.05+r.Float64()*0.25), 0.03, 0.025, 5, char)
	}
	return m
}

func (r *Renderer) drawRemains(dst *ebiten.Image, g *Game, zb int) {
	hp := g.P[g.Human]
	for _, rm := range g.Remains {
		xi, yi := int(rm.X), int(rm.Y)
		if !g.Map.In(xi, yi) {
			continue
		}
		vis := hp.NoFog || hp.Visible == nil || hp.Visible[g.Map.I(xi, yi)]
		if !hp.NoFog && hp.Explored != nil && !hp.Explored[g.Map.I(xi, yi)] {
			continue
		}
		civ := GD.Civs[rm.Civ]
		pc := playerColors[rm.Col%len(playerColors)]
		var s *Sprite
		if rm.UID != 0 {
			u := GD.Units[rm.UID]
			if u == nil {
				continue
			}
			d := rm.Dir
			k := sprKey{k: 4, id: int32(rm.UID), civ: int16(rm.Civ), col: int8(rm.Col), dir: d, zb: int8(zb)}
			s = r.sprite(k, func() *Mesh { return deadMesh(u, civ, pc, float64(d)*math.Pi/4) }, false)
		} else {
			seed := int64(rm.FW*31 + rm.FH*7 + rm.Civ%3)
			k := sprKey{k: 5, id: int32(rm.FW*16 + rm.FH), civ: int16(rm.Civ % 3), col: 0, zb: int8(zb)}
			st := styleOf(civ)
			fw, fh := rm.FW, rm.FH
			s = r.sprite(k, func() *Mesh { return rubbleMesh(fw, fh, st, seed) }, false)
		}
		if s == nil {
			continue
		}
		// 시간이 지나면 빛이 바래고 마지막 1/4 동안 사라진다
		t := rm.T / rm.Life
		a := 1.0
		if t > 0.75 {
			a = (1 - t) / 0.25
		}
		fade := 1 - 0.35*t
		tint := RGB{fade, fade * 0.97, fade * 0.95}
		r.drawSprite(dst, s, rm.X, rm.Y, 0, zb, a, tint, !vis)
	}
}

// ---- 화염 ----

// drawFire: 부서진 건물 위의 불길. 미리 구운 불꽃 애니메이션(fx.go)과 높이 오르는 연기 기둥.
func (r *Renderer) drawFire(dst *ebiten.Image, e *Ent) {
	dmg := 1 - e.HP/e.St.HP
	if dmg < 0.25 {
		return
	}
	fw, fh := float64(e.fw()), float64(e.fh())
	n := 1 + int((dmg-0.25)*6*math.Sqrt(fw*fh)/2)
	if n > 9 {
		n = 9
	}
	topZ := 0.45 + math.Min(fw, fh)*0.35
	if wallFam(e.BK) != 0 {
		topZ = 0.6
	}
	for i := 0; i < n; i++ {
		h1 := math.Abs(math.Sin(float64(i*73+e.ID) * 1.37))
		h2 := math.Abs(math.Cos(float64(i*41+e.ID) * 2.11))
		fx := e.X + fw*(0.2+0.6*h1)
		fy := e.Y + fh*(0.2+0.6*h2)
		ph := r.clock + float64(i*37+e.ID)*0.71
		z := topZ * (0.6 + 0.4*h2)
		sx, sy := r.ToScreen(fx, fy, z)
		size := (9 + 9*dmg) * r.S
		// 연기 기둥: 불 두세 곳마다 하나, 위로 오르며 커지고 옅어진다(짙은 회색)
		if i%2 == 0 {
			for k := 0; k < 5; k++ {
				a := math.Mod(ph*0.22+float64(k)/5, 1)
				rx := sx + (a*22+math.Sin(ph*0.7+float64(k))*4)*r.S
				ry := sy - size*1.6 - a*95*r.S
				rad := (8 + a*24) * r.S * (0.8 + dmg*0.4)
				drawPuff(dst, rx, ry, rad, 0.24+a*0.3, math.Min(1, a*5)*(1-a)*(0.75+dmg*0.25))
			}
		}
		// 바닥 불빛과 불꽃(2~3 혀)
		drawGlow(dst, sx, sy, size*2.2, RGB{1, 0.5, 0.15}, 0.35)
		for t := 0; t < 2; t++ {
			off := (float64(t) - 0.5) * size * 0.8
			drawFlame(dst, sx+off, sy+float64(t)*size*0.1, size*(2.2-0.4*float64(t)), ph+float64(t)*0.37, 1)
		}
		// 불티
		for k := 0; k < 3; k++ {
			a := math.Mod(ph*0.9+float64(k)/3, 1)
			ex := sx + math.Sin(ph*2+float64(k)*2)*size*0.8
			ey := sy - size*2 - a*34*r.S
			drawGlow(dst, ex, ey, 2.4*r.S, RGB{1, 0.75, 0.3}, 1-a)
		}
	}
}
