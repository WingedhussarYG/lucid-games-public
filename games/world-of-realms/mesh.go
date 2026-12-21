package main

import (
	"image"
	"math"
	"os"
	"sort"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// 쿼터뷰(2:1 다이메트릭) 투영 상수. 월드 1칸 = 화면 가로 64px, 세로 32px(확대 1배 기준).
const (
	isoHX = 32.0  // x-y 1칸당 화면 x
	isoHY = 16.0  // x+y 1칸당 화면 y
	isoZ  = 39.19 // 높이 1칸당 화면 y (카메라 고도 30도)
)

type V3 struct{ X, Y, Z float64 }

func v3(x, y, z float64) V3   { return V3{x, y, z} }
func (a V3) Add(b V3) V3      { return V3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a V3) Sub(b V3) V3      { return V3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a V3) Mul(s float64) V3 { return V3{a.X * s, a.Y * s, a.Z * s} }
func (a V3) Dot(b V3) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a V3) Cross(b V3) V3    { return V3{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X} }
func (a V3) Len() float64     { return math.Sqrt(a.Dot(a)) }
func (a V3) Norm() V3 {
	l := a.Len()
	if l == 0 {
		return a
	}
	return a.Mul(1 / l)
}
func lerp3(a, b V3, t float64) V3 { return a.Add(b.Sub(a).Mul(t)) }
func rotZ(p V3, ang float64) V3 {
	s, c := math.Sincos(ang)
	return V3{p.X*c - p.Y*s, p.X*s + p.Y*c, p.Z}
}
func projIso(p V3) (float64, float64) { return (p.X - p.Y) * isoHX, (p.X+p.Y)*isoHY - p.Z*isoZ }

var (
	viewDir = V3{1, 1, 0.8164}.Norm()
	// 왼쪽 위에서 비추는 해: 왼쪽 앞면이 밝고 오른쪽 앞면은 그늘, 그림자는 오른쪽으로 떨어진다
	lightDir  = V3{-0.2, 0.8, 0.9}.Norm()
	shadowDir = V3{-0.45, 0.55, 1.0}.Norm()
	// 유닛 빛: 화면 세로축(X=Y)에 대칭이라 좌우로 뒤집어도 빛 방향이 같다
	unitLight = V3{0.42, 0.42, 0.9}.Norm()
)

type RGB struct{ R, G, B float64 }

func hexc(h uint32) RGB {
	return RGB{float64(h>>16&255) / 255, float64(h>>8&255) / 255, float64(h&255) / 255}
}
func (c RGB) Scale(f float64) RGB { return RGB{c.R * f, c.G * f, c.B * f} }
func (c RGB) Mix(o RGB, t float64) RGB {
	return RGB{c.R + (o.R-c.R)*t, c.G + (o.G-c.G)*t, c.B + (o.B-c.B)*t}
}
func clamp01(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

type Face struct {
	P     []V3
	C     RGB
	Glow  bool // 음영 없이 그린다(창문 빛, 불꽃 등)
	Alpha float64
	M     Mat
	VA    []float64 // 꼭짓점별 투명도(가장자리를 흐리게)
	SG    int32     // 매끄러운 음영 묶음(0이면 면마다 평평하게). 같은 묶음끼리 꼭짓점 법선을 평균한다
	Dec   bool      // 기본 도형 밖에서 직접 붙인 면(문장·띠·장식): 깊이 버퍼에서 조금 더 앞에 있는 것처럼 본다
}

type Part struct {
	F      []Face
	Layer  int
	NoShad bool
}

// Mesh는 여러 부품(Part)으로 된 3D 모형이다. 부품 단위로 깊이 정렬 후 면 단위로 다시 정렬해 그린다.
type Mesh struct {
	Parts []*Part
	cur   *Part
	Seg   int // 회전체 분할 수 기본값
	M     Mat // 지금부터 추가하는 면의 재질
	Edges bool
	Unit  bool  // 유닛 모형: 좌우로 뒤집어 쓰므로 정면 쪽에서 고르게 비춘다
	sg    int32 // 지금 추가하는 면의 매끄러운 음영 묶음
	sgN   int32
	prim  int // 기본 도형을 만드는 중(0이면 직접 붙이는 장식 면)
	// noSmooth: 모난 다각기둥을 만드는 중
	noSmooth bool
}

// primBegin·primEnd: 기본 도형(입체) 안에서 만든 면은 장식 면으로 치지 않는다
func (m *Mesh) primBegin() *Mesh { m.prim++; return m }
func (m *Mesh) primEnd()         { m.prim-- }

// smoothOn: 회전체를 매끄럽게 칠한다(정밀 유닛 모형)
func smoothOn() bool { return hdModels && inUnitMesh }

// SmoothBegin은 새 매끄러운 음영 묶음을 연다(끝나면 돌려준 값으로 SmoothEnd).
func (m *Mesh) SmoothBegin() int32 {
	o := m.sg
	if smoothOn() {
		m.sgN++
		m.sg = m.sgN
	}
	return o
}

// smoothBeginN: 회전체용. 유닛은 늘, 건물은 둘레가 10칸 이상인 둥근 부품(원탑·돔·원뿔 지붕)만 매끄럽게.
// 팔각 탑처럼 일부러 모난 부품(n<10)과 다각기둥(Prism), 잎 덩이·바위(모난 면이 더 자연스럽다)는 그대로 둔다.
func (m *Mesh) smoothBeginN(n int) int32 {
	o := m.sg
	if hdModels && (inUnitMesh || n >= 10 && !m.noSmooth && m.M != MatLeaf && m.M != MatRock) {
		m.sgN++
		m.sg = m.sgN
	}
	return o
}

func (m *Mesh) SmoothEnd(o int32) { m.sg = o }

// Mat은 이후 면의 재질을 정한다(이전 재질을 돌려준다).
func (m *Mesh) SetMat(t Mat) Mat { o := m.M; m.M = t; return o }

func NewMesh() *Mesh { m := &Mesh{Seg: 12}; m.Begin(1); return m }

func (m *Mesh) Begin(layer int) *Part {
	p := &Part{Layer: layer}
	m.Parts = append(m.Parts, p)
	m.cur = p
	return p
}

func (m *Mesh) Face(c RGB, pts ...V3) {
	cp := make([]V3, len(pts))
	copy(cp, pts)
	m.cur.F = append(m.cur.F, Face{P: cp, C: c, Alpha: 1, M: m.M, SG: m.sg, Dec: m.prim == 0})
}

func (m *Mesh) Glow(c RGB, pts ...V3) {
	m.Face(c, pts...)
	m.cur.F[len(m.cur.F)-1].Glow = true
}

func (m *Mesh) Transform(f func(V3) V3) {
	for _, p := range m.Parts {
		for i := range p.F {
			for j := range p.F[i].P {
				p.F[i].P[j] = f(p.F[i].P[j])
			}
		}
	}
}

func (m *Mesh) Append(o *Mesh) {
	if o.sgN > 0 {
		// 매끄러운 음영 묶음 번호가 겹치지 않게 민다
		for _, p := range o.Parts {
			for i := range p.F {
				if p.F[i].SG > 0 {
					p.F[i].SG += m.sgN
				}
			}
		}
		m.sgN += o.sgN
	}
	m.Parts = append(m.Parts, o.Parts...)
	m.cur = m.Parts[len(m.Parts)-1]
}

// ---- 기본 도형 ----

func (m *Mesh) Quad(c RGB, a, b, cc, d V3) { m.Face(c, a, b, cc, d) }

// Box는 축 정렬 상자다(바닥면 생략).
func (m *Mesh) Box(x0, y0, z0, x1, y1, z1 float64, side, top RGB) {
	defer m.primBegin().primEnd()
	m.Face(top, v3(x0, y0, z1), v3(x1, y0, z1), v3(x1, y1, z1), v3(x0, y1, z1))
	m.Face(side, v3(x0, y1, z0), v3(x1, y1, z0), v3(x1, y1, z1), v3(x0, y1, z1)) // +y 면
	m.Face(side, v3(x1, y0, z0), v3(x1, y1, z0), v3(x1, y1, z1), v3(x1, y0, z1)) // +x 면
	m.Face(side, v3(x0, y0, z0), v3(x1, y0, z0), v3(x1, y0, z1), v3(x0, y0, z1)) // -y 면
	m.Face(side, v3(x0, y0, z0), v3(x0, y1, z0), v3(x0, y1, z1), v3(x0, y0, z1)) // -x 면
}

// GableX는 용마루가 x축 방향인 맞배지붕이다. o는 처마 돌출.
func (m *Mesh) GableX(x0, y0, x1, y1, z0, h, o float64, roof, gable RGB) {
	defer m.primBegin().primEnd()
	ym := (y0 + y1) / 2
	a, b := v3(x0-o, y0-o, z0-o*0.4), v3(x1+o, y0-o, z0-o*0.4)
	c, d := v3(x1+o, y1+o, z0-o*0.4), v3(x0-o, y1+o, z0-o*0.4)
	r0, r1 := v3(x0-o, ym, z0+h), v3(x1+o, ym, z0+h)
	m.Face(roof, a, b, r1, r0)
	m.Face(roof, d, c, r1, r0)
	m.Face(gable, v3(x0, y0, z0), v3(x0, y1, z0), v3(x0, ym, z0+h*0.97))
	m.Face(gable, v3(x1, y0, z0), v3(x1, y1, z0), v3(x1, ym, z0+h*0.97))
	roofEdges(m, roof, o, [2]V3{a, b}, [2]V3{d, c}, [2]V3{a, r0}, [2]V3{d, r0}, [2]V3{b, r1}, [2]V3{c, r1})
}

// roofEdges: 지붕 판의 두께(처마·박공 끝의 띠). 종잇장 같던 지붕이 두툼한 판으로 보인다.
func roofEdges(m *Mesh, roof RGB, o float64, edges ...[2]V3) {
	if !hdModels || o < 0.015 {
		return
	}
	t := math.Min(0.045, 0.25*o+0.012)
	c := roof.Scale(0.62)
	for _, e := range edges {
		m.Face(c, e[0], e[1], e[1].Add(v3(0, 0, -t)), e[0].Add(v3(0, 0, -t)))
	}
}

// GableY는 용마루가 y축 방향인 맞배지붕이다.
func (m *Mesh) GableY(x0, y0, x1, y1, z0, h, o float64, roof, gable RGB) {
	defer m.primBegin().primEnd()
	xm := (x0 + x1) / 2
	a, b := v3(x0-o, y0-o, z0-o*0.4), v3(x0-o, y1+o, z0-o*0.4)
	c, d := v3(x1+o, y1+o, z0-o*0.4), v3(x1+o, y0-o, z0-o*0.4)
	r0, r1 := v3(xm, y0-o, z0+h), v3(xm, y1+o, z0+h)
	m.Face(roof, a, b, r1, r0)
	m.Face(roof, d, c, r1, r0)
	m.Face(gable, v3(x0, y0, z0), v3(x1, y0, z0), v3(xm, y0, z0+h*0.97))
	m.Face(gable, v3(x0, y1, z0), v3(x1, y1, z0), v3(xm, y1, z0+h*0.97))
	roofEdges(m, roof, o, [2]V3{a, b}, [2]V3{d, c}, [2]V3{a, r0}, [2]V3{d, r0}, [2]V3{b, r1}, [2]V3{c, r1})
}

// Hip은 우진각 지붕이다. ridge는 용마루 길이 비율(0이면 피라미드).
func (m *Mesh) Hip(x0, y0, x1, y1, z0, h, o, ridge float64, roof RGB) {
	defer m.primBegin().primEnd()
	x0, y0, x1, y1 = x0-o, y0-o, x1+o, y1+o
	z0 -= o * 0.3
	cx, cy := (x0+x1)/2, (y0+y1)/2
	w, d := x1-x0, y1-y0
	var r0, r1 V3
	if w >= d {
		r0, r1 = v3(cx-w*ridge/2, cy, z0+h), v3(cx+w*ridge/2, cy, z0+h)
	} else {
		r0, r1 = v3(cx, cy-d*ridge/2, z0+h), v3(cx, cy+d*ridge/2, z0+h)
	}
	a, b, c, dd := v3(x0, y0, z0), v3(x1, y0, z0), v3(x1, y1, z0), v3(x0, y1, z0)
	roofEdges(m, roof, o, [2]V3{a, b}, [2]V3{b, c}, [2]V3{c, dd}, [2]V3{dd, a})
	if w >= d {
		m.Face(roof, a, b, r1, r0)
		m.Face(roof.Scale(0.98), dd, c, r1, r0)
		m.Face(roof, a, dd, r0)
		m.Face(roof, b, c, r1)
	} else {
		m.Face(roof, a, dd, r1, r0)
		m.Face(roof.Scale(0.98), b, c, r1, r0)
		m.Face(roof, a, b, r0)
		m.Face(roof, dd, c, r1)
	}
}

// CurvedHip은 처마 끝이 들린 동아시아식 지붕이다(두 단 근사).
func (m *Mesh) CurvedHip(x0, y0, x1, y1, z0, h, o float64, roof RGB) {
	// 아랫단: 얕고 넓게, 모서리를 살짝 들어 올린다.
	lo := o * 1.6
	e := []V3{v3(x0-lo, y0-lo, z0+h*0.22), v3(x1+lo, y0-lo, z0+h*0.22), v3(x1+lo, y1+lo, z0+h*0.22), v3(x0-lo, y1+lo, z0+h*0.22)}
	mid := []V3{v3(x0+0.05, y0+0.05, z0+h*0.3), v3(x1-0.05, y0+0.05, z0+h*0.3), v3(x1-0.05, y1-0.05, z0+h*0.3), v3(x0+0.05, y1-0.05, z0+h*0.3)}
	ec := []V3{v3(x0-lo*0.7, y0-lo*0.2, z0+h*0.05), v3(x1+lo*0.2, y0-lo*0.7, z0+h*0.05), v3(x1+lo*0.7, y1+lo*0.2, z0+h*0.05), v3(x0-lo*0.2, y1+lo*0.7, z0+h*0.05)}
	_ = ec
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		mi := lerp3(e[i], e[j], 0.5)
		mi.Z = z0
		m.Face(roof, e[i], mi, mid[i])
		m.Face(roof, mi, e[j], mid[j], mid[i])
		roofEdges(m, roof, o, [2]V3{e[i], mi}, [2]V3{mi, e[j]})
	}
	m.Hip(x0+0.05, y0+0.05, x1-0.05, y1-0.05, z0+h*0.3, h*0.7, 0, 0.45, roof.Scale(1.04))
}

// LatheAxis는 base에서 axis 방향(길이 L)으로 단면 반지름 프로필 prof(t∈[0,1], r)을 돌려 만든 회전체다.
func (m *Mesh) LatheAxis(base, axis V3, L float64, prof [][2]float64, n int, c RGB, cap bool) {
	defer m.primBegin().primEnd()
	if hdModels && inUnitMesh && n >= 5 && n < 10 {
		n = 10 // 둥근 부품을 더 매끄럽게(유닛만)
	}
	defer m.SmoothEnd(m.smoothBeginN(n))
	ax := axis.Norm()
	var u V3
	if math.Abs(ax.Z) < 0.9 {
		u = ax.Cross(V3{0, 0, 1}).Norm()
	} else {
		u = ax.Cross(V3{1, 0, 0}).Norm()
	}
	w := ax.Cross(u).Norm()
	ring := func(k int) []V3 {
		t, r := prof[k][0], prof[k][1]
		ctr := base.Add(ax.Mul(t * L))
		pts := make([]V3, n)
		for i := 0; i < n; i++ {
			a := 2 * math.Pi * float64(i) / float64(n)
			s, co := math.Sincos(a)
			pts[i] = ctr.Add(u.Mul(co * r)).Add(w.Mul(s * r))
		}
		return pts
	}
	prev := ring(0)
	for k := 1; k < len(prof); k++ {
		cur := ring(k)
		for i := 0; i < n; i++ {
			j := (i + 1) % n
			if prof[k][1] < 1e-6 {
				m.Face(c, prev[i], prev[j], cur[i])
			} else if prof[k-1][1] < 1e-6 {
				m.Face(c, prev[i], cur[j], cur[i])
			} else {
				m.Face(c, prev[i], prev[j], cur[j], cur[i])
			}
		}
		prev = cur
	}
	if cap && prof[len(prof)-1][1] > 1e-6 {
		m.Face(c.Scale(1.05), prev...)
	}
}

// Lathe는 수직축 회전체다.
func (m *Mesh) Lathe(cx, cy, z0, h float64, prof [][2]float64, n int, c RGB, cap bool) {
	m.LatheAxis(v3(cx, cy, z0), v3(0, 0, 1), h, prof, n, c, cap)
}

func (m *Mesh) Cylinder(cx, cy, z0, h, r float64, n int, c RGB) {
	m.Lathe(cx, cy, z0, h, [][2]float64{{0, r}, {1, r}}, n, c, true)
}

func (m *Mesh) Frustum(cx, cy, z0, h, r0, r1 float64, n int, c RGB) {
	m.Lathe(cx, cy, z0, h, [][2]float64{{0, r0}, {1, r1}}, n, c, true)
}

func (m *Mesh) Cone(cx, cy, z0, h, r float64, n int, c RGB) {
	m.Lathe(cx, cy, z0, h, [][2]float64{{0, r}, {1, 0}}, n, c, false)
}

// Dome은 반구(높이 h)다.
func (m *Mesh) Dome(cx, cy, z0, r, h float64, n int, c RGB) {
	prof := [][2]float64{}
	for i := 0; i <= 5; i++ {
		a := float64(i) / 5 * math.Pi / 2
		prof = append(prof, [2]float64{math.Sin(a), r * math.Cos(a)})
	}
	m.Lathe(cx, cy, z0, h, prof, n, c, false)
}

// Onion은 양파 모양 돔이다.
func (m *Mesh) Onion(cx, cy, z0, r, h float64, n int, c RGB) {
	prof := [][2]float64{{0, r * 0.75}, {0.18, r * 1.0}, {0.38, r * 0.98}, {0.58, r * 0.7}, {0.78, r * 0.32}, {0.92, r * 0.1}, {1, 0}}
	m.Lathe(cx, cy, z0, h, prof, n, c, false)
}

func (m *Mesh) Sphere(cx, cy, cz, r float64, n int, c RGB) {
	prof := [][2]float64{}
	for i := 0; i <= 6; i++ {
		a := float64(i) / 6 * math.Pi
		prof = append(prof, [2]float64{(1 - math.Cos(a)) / 2, r * math.Sin(a)})
	}
	prof[0][1], prof[6][1] = 0, 0
	m.Lathe(cx, cy, cz-r, 2*r, prof, n, c, false)
}

// Ellipsoid는 a에서 b 방향으로 늘어난 타원체다.
func (m *Mesh) Ellipsoid(a, b V3, r float64, n int, c RGB) {
	ax := b.Sub(a)
	prof := [][2]float64{}
	for i := 0; i <= 6; i++ {
		t := float64(i) / 6 * math.Pi
		prof = append(prof, [2]float64{(1 - math.Cos(t)) / 2, r * math.Sin(t)})
	}
	prof[0][1], prof[6][1] = 0, 0
	m.LatheAxis(a, ax, ax.Len(), prof, n, c, false)
}

// Rod는 두 점 사이의 원기둥(팔다리, 무기 자루 등)이다.
func (m *Mesh) Rod(a, b V3, r0, r1 float64, n int, c RGB) {
	ax := b.Sub(a)
	m.LatheAxis(a, ax, ax.Len(), [][2]float64{{0, r0}, {1, r1}}, n, c, true)
}

// Pyramid는 사각뿔이다.
func (m *Mesh) Pyramid(x0, y0, x1, y1, z0, h float64, c RGB) {
	defer m.primBegin().primEnd()
	ap := v3((x0+x1)/2, (y0+y1)/2, z0+h)
	a, b, cc, d := v3(x0, y0, z0), v3(x1, y0, z0), v3(x1, y1, z0), v3(x0, y1, z0)
	m.Face(c, a, b, ap)
	m.Face(c, b, cc, ap)
	m.Face(c, cc, d, ap)
	m.Face(c, d, a, ap)
}

// Prism은 정다각기둥이다(팔각 탑 등).
func (m *Mesh) Prism(cx, cy, z0, h, r float64, n int, c RGB) {
	defer m.primBegin().primEnd()
	ns := m.noSmooth
	m.noSmooth = true
	m.Lathe(cx, cy, z0, h, [][2]float64{{0, r}, {1, r}}, n, c, true)
	m.noSmooth = ns
}

// Crenel은 상자 윗변을 따라 흉벽(총안) 돌기를 놓는다.
func (m *Mesh) Crenel(x0, y0, x1, y1, z0, sz float64, c RGB) {
	step := sz * 2
	for x := x0; x < x1-sz*0.5; x += step {
		m.Box(x, y0, z0, math.Min(x+sz, x1), y0+sz*0.7, z0+sz, c, c.Scale(1.05))
		m.Box(x, y1-sz*0.7, z0, math.Min(x+sz, x1), y1, z0+sz, c, c.Scale(1.05))
	}
	for y := y0; y < y1-sz*0.5; y += step {
		m.Box(x0, y, z0, x0+sz*0.7, math.Min(y+sz, y1), z0+sz, c, c.Scale(1.05))
		m.Box(x1-sz*0.7, y, z0, x1, math.Min(y+sz, y1), z0+sz, c, c.Scale(1.05))
	}
}

// WinY는 +y 면(왼쪽 앞면)에 창/문을 붙인다. x는 가운데, z0~z1 높이, w 폭.
func (m *Mesh) WinY(y, x, z0, z1, w float64, c RGB, arch bool) {
	y += 0.012
	if arch {
		m.Face(c, v3(x-w/2, y, z0), v3(x+w/2, y, z0), v3(x+w/2, y, z1-w*0.4), v3(x+w*0.3, y, z1-w*0.1), v3(x, y, z1), v3(x-w*0.3, y, z1-w*0.1), v3(x-w/2, y, z1-w*0.4))
		return
	}
	m.Face(c, v3(x-w/2, y, z0), v3(x+w/2, y, z0), v3(x+w/2, y, z1), v3(x-w/2, y, z1))
}

// WinX는 +x 면(오른쪽 앞면)에 창/문을 붙인다.
func (m *Mesh) WinX(x, y, z0, z1, w float64, c RGB, arch bool) {
	x += 0.012
	if arch {
		m.Face(c, v3(x, y-w/2, z0), v3(x, y+w/2, z0), v3(x, y+w/2, z1-w*0.4), v3(x, y+w*0.3, z1-w*0.1), v3(x, y, z1), v3(x, y-w*0.3, z1-w*0.1), v3(x, y-w/2, z1-w*0.4))
		return
	}
	m.Face(c, v3(x, y-w/2, z0), v3(x, y+w/2, z0), v3(x, y+w/2, z1), v3(x, y-w/2, z1))
}

// Flag는 깃대와 깃발(플레이어 색)이다.
func (m *Mesh) Flag(x, y, z0, h float64, pc RGB) {
	m.Rod(v3(x, y, z0), v3(x, y, z0+h), 0.015, 0.012, 4, hexc(0x4a3520))
	m.Face(pc, v3(x, y, z0+h*0.98), v3(x+0.02, y-0.32, z0+h*0.92), v3(x+0.02, y-0.32, z0+h*0.72), v3(x, y, z0+h*0.74))
}

// ---- 렌더링 ----

// Sprite는 미리 그린 그림과 월드 원점(0,0,0)의 그림 내 위치다.
type Sprite struct {
	Img    *ebiten.Image
	AX, AY float64
	W, H   int
}

type faceRef struct {
	f     *Face
	depth float64
}

func centroid(pts []V3) V3 {
	var c V3
	for _, p := range pts {
		c = c.Add(p)
	}
	return c.Mul(1 / float64(len(pts)))
}

func faceNormal(pts []V3) V3 {
	var n V3
	for i := range pts {
		a, b := pts[i], pts[(i+1)%len(pts)]
		n.X += (a.Y - b.Y) * (a.Z + b.Z)
		n.Y += (a.Z - b.Z) * (a.X + b.X)
		n.Z += (a.X - b.X) * (a.Y + b.Y)
	}
	return n.Norm()
}

var renderPath vector.Path

func fillPoly(dst *ebiten.Image, pts [][2]float64, c RGB, a float64, aa bool) {
	if len(pts) < 3 {
		return
	}
	renderPath.Reset()
	renderPath.MoveTo(float32(pts[0][0]), float32(pts[0][1]))
	for _, p := range pts[1:] {
		renderPath.LineTo(float32(p[0]), float32(p[1]))
	}
	renderPath.Close()
	op := &vector.DrawPathOptions{AntiAlias: aa}
	op.ColorScale.Scale(float32(clamp01(c.R)*a), float32(clamp01(c.G)*a), float32(clamp01(c.B)*a), float32(a))
	vector.FillPath(dst, &renderPath, nil, op)
}

// RenderMesh는 모형을 배율 S(화면 픽셀/논리 픽셀)로 그려 스프라이트를 만든다.
// 2배 해상도로 텍스처를 입혀 그린 뒤 축소해 계단 현상을 없앤다.
// 축소 1단계: 초표본 블록 평균(Step×Step을 3×3 표본으로)
const downShaderSrc = `//kage:unit pixels
package main

var Step float

func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
	s := vec4(0)
	for j := -1; j <= 1; j++ {
		for i := -1; i <= 1; i++ {
			s += imageSrc0At(srcPos + vec2(float(i), float(j))*(Step/3.0))
		}
	}
	return s / 9.0
}
`

// 축소 2단계: 실루엣 외곽선과 약한 선명화. 윤곽이 또렷해진다.
const postShaderSrc = `//kage:unit pixels
package main

var Outline float
var Sharp float
var AORad float
var DRange float
var Edge float

// 깊이(premultiplied: r/a)
func depthAt(p vec2) vec2 {
	d := imageSrc1At(p)
	if d.a < 0.5 {
		return vec2(0.0, 0.0)
	}
	return vec2(d.r/d.a, 1.0)
}

// 색감: 채도·대비를 조금 올리고 따뜻하게
func grade(c vec3) vec3 {
	l := dot(c, vec3(0.299, 0.587, 0.114))
	c = mix(vec3(l), c, 1.16)
	c = (c-0.5)*1.06 + 0.52
	return clamp(c*vec3(1.04, 1.0, 0.93), 0.0, 1.0)
}

func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
	c := imageSrc0At(srcPos)
	// 주변광 차폐: 둘레에서 카메라 쪽으로 튀어나온 면이 많을수록 어둡다(틈·처마 밑·벽과 땅이 만나는 곳)
	occ := 0.0
	d0 := depthAt(srcPos)
	if d0.y > 0.5 && AORad > 0.0 {
		for i := 0; i < 12; i++ {
			a := float(i) * 0.5236
			r := AORad * (0.5 + 0.5*mod(float(i), 2.0))
			ds := depthAt(srcPos + vec2(cos(a), sin(a))*r)
			if ds.y > 0.5 {
				dd := (ds.x - d0.x) * DRange
				occ += smoothstep(0.03, 0.18, dd) * (1.0 - smoothstep(0.7, 1.4, dd))
			}
		}
		occ /= 12.0
	}
	n := vec4(0)
	maxA := 0.0
	for j := -1; j <= 1; j++ {
		for i := -1; i <= 1; i++ {
			s := imageSrc0At(srcPos + vec2(float(i), float(j)))
			n += s
			maxA = max(maxA, s.a)
		}
	}
	n /= 9.0
	if c.a > 0.01 && n.a > 0.01 {
		cc := c.rgb / c.a
		nn := n.rgb / n.a
		sh := clamp(cc+(cc-nn)*Sharp, 0.0, 1.0)
		cc = mix(cc, sh, min(c.a, n.a))
		c = vec4(cc*c.a, c.a)
	}
	// 윤곽선: 이웃과 깊이가 크게 다르면(앞 면이 뒤 면을 가리는 경계) 살짝 어둡게
	ed := 0.0
	if d0.y > 0.5 && Edge > 0.0 {
		for k := 0; k < 4; k++ {
			o := vec2(1.0, 0.0)
			if k == 1 {
				o = vec2(-1.0, 0.0)
			} else if k == 2 {
				o = vec2(0.0, 1.0)
			} else if k == 3 {
				o = vec2(0.0, -1.0)
			}
			dn := depthAt(srcPos + o)
			if dn.y > 0.5 {
				ed = max(ed, smoothstep(0.06, 0.2, (dn.x-d0.x)*DRange))
			}
		}
	}
	if c.a > 0.01 {
		cc := c.rgb / c.a
		cc *= 1.0 - 0.6*occ
		cc *= 1.0 - Edge*ed
		c = vec4(grade(cc)*c.a, c.a)
	}
	o := clamp(maxA-c.a, 0.0, 1.0) * Outline
	return c + vec4(vec3(0.09, 0.07, 0.05)*o, o)*(1.0-c.a)
}
`

// 그림자 흐림: 그림자 모양(알파)을 5×5로 흐려 반투명 검정으로 그린다.
const shadowShaderSrc = `//kage:unit pixels
package main

var Rad float
var Alpha float

func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
	s := 0.0
	for j := -2; j <= 2; j++ {
		for i := -2; i <= 2; i++ {
			s += imageSrc0At(srcPos + vec2(float(i), float(j))*Rad).a
		}
	}
	return vec4(0, 0, 0, s/25.0*Alpha)
}
`

var postShader, shadowShader, downShader *ebiten.Shader

func initRenderShaders() {
	var err error
	if postShader, err = ebiten.NewShader([]byte(postShaderSrc)); err != nil {
		panic(err)
	}
	if shadowShader, err = ebiten.NewShader([]byte(shadowShaderSrc)); err != nil {
		panic(err)
	}
	if downShader, err = ebiten.NewShader([]byte(downShaderSrc)); err != nil {
		panic(err)
	}
}

// shaderCopy2: 같은 크기의 두 그림을 셰이더에 넘긴다.
func shaderCopy2(dst, src, src1 *ebiten.Image, w, h int, sh *ebiten.Shader, uni map[string]any) {
	vs := []ebiten.Vertex{
		{DstX: 0, DstY: 0, SrcX: 0, SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: float32(w), DstY: 0, SrcX: float32(w), SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: 0, DstY: float32(h), SrcX: 0, SrcY: float32(h), ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: float32(w), DstY: float32(h), SrcX: float32(w), SrcY: float32(h), ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
	}
	op := &ebiten.DrawTrianglesShaderOptions{Uniforms: uni}
	op.Images[0] = src
	op.Images[1] = src1
	dst.DrawTrianglesShader(vs, []uint16{0, 1, 2, 1, 3, 2}, sh, op)
}

// shaderCopy는 src 전체를 dst(w×h)에 셰이더로 그린다.
func shaderCopy(dst, src *ebiten.Image, w, h int, sh *ebiten.Shader, uni map[string]any) {
	sw, shh := src.Bounds().Dx(), src.Bounds().Dy()
	vs := []ebiten.Vertex{
		{DstX: 0, DstY: 0, SrcX: 0, SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: float32(w), DstY: 0, SrcX: float32(sw), SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: 0, DstY: float32(h), SrcX: 0, SrcY: float32(shh), ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: float32(w), DstY: float32(h), SrcX: float32(sw), SrcY: float32(shh), ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
	}
	op := &ebiten.DrawTrianglesShaderOptions{Uniforms: uni}
	op.Images[0] = src
	dst.DrawTrianglesShader(vs, []uint16{0, 1, 2, 1, 3, 2}, sh, op)
}

// swSpent: 깊이 버퍼 그리기에 쓴 시간(개발용 측정)
var swSpent time.Duration

// 깊이 버퍼 그리기용 꼭짓점 깊이 버퍼(다시 쓴다)
var swDz, swDdz []float32

// swBuildings: 건물·자연물도 깊이 버퍼로 그린다
var swBuildings = os.Getenv("REALMS_SWBLD") != "0"

// RenderMesh는 모형을 배율 S(화면 px / 논리 px)로 그려 스프라이트를 만든다.
// 3배 크기로 텍스처·조명·모서리 선을 입혀 그린 뒤 후처리 셰이더로 줄인다.
func RenderMesh(m *Mesh, S float64, shadow bool, shadowAlpha float64) *Sprite {
	if matTex[0] == nil {
		initTextures()
	}
	if postShader == nil {
		initRenderShaders()
	}
	dmin, dmax := math.Inf(1), math.Inf(-1)
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	add := func(p V3) {
		x, y := projIso(p)
		minX, minY, maxX, maxY = math.Min(minX, x), math.Min(minY, y), math.Max(maxX, x), math.Max(maxY, y)
	}
	shadowPt := func(p V3) V3 {
		t := p.Z / shadowDir.Z
		return V3{p.X - shadowDir.X*t, p.Y - shadowDir.Y*t, 0}
	}
	for _, pt := range m.Parts {
		for _, f := range pt.F {
			for _, p := range f.P {
				add(p)
				d := p.Dot(viewDir)
				dmin, dmax = math.Min(dmin, d), math.Max(dmax, d)
				if shadow && !pt.NoShad {
					add(shadowPt(p))
				}
			}
		}
	}
	if math.IsInf(minX, 0) {
		minX, minY, maxX, maxY = 0, 0, 1, 1
	}
	pad := 4.0
	w := int(math.Ceil((maxX-minX)*S + pad*2))
	h := int(math.Ceil((maxY-minY)*S + pad*2))
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	SS := 3.0
	for SS > 1 && (float64(w)*SS > 4000 || float64(h)*SS > 4000) {
		SS--
	}
	ox, oy := -minX*S+pad, -minY*S+pad
	W2, H2 := int(float64(w)*SS), int(float64(h)*SS)
	big := ebiten.NewImageWithOptions(image.Rect(0, 0, W2, H2), &ebiten.NewImageOptions{Unmanaged: true})
	defer big.Deallocate()
	drange := math.Max(0.01, dmax-dmin)
	dep := ebiten.NewImageWithOptions(image.Rect(0, 0, W2, H2), &ebiten.NewImageOptions{Unmanaged: true})
	defer dep.Deallocate()
	// 그리기 묶음: 같은 재질 면이 이어지면 한 번에, 깊이 그림은 통째로 한 번에 보낸다(4배쯤 빠르다)
	var bV, dAll []ebiten.Vertex
	var bI, dIdx []uint16
	var bTex *ebiten.Image
	flushC := func() {
		if len(bI) > 0 {
			big.DrawTriangles(bV, bI, bTex, &ebiten.DrawTrianglesOptions{Address: ebiten.AddressRepeat, Filter: ebiten.FilterLinear, DisableMipmaps: true})
		}
		bV, bI = bV[:0], bI[:0]
	}
	flushD := func() {
		if len(dIdx) > 0 {
			dep.DrawTriangles(dAll, dIdx, matTex[MatFlat], &ebiten.DrawTrianglesOptions{})
		}
		dAll, dIdx = dAll[:0], dIdx[:0]
	}
	light := lightDir
	if m.Unit {
		light = unitLight
	}
	toScr := func(p V3) [2]float64 {
		x, y := projIso(p)
		return [2]float64{(x*S + ox) * SS, (y*S + oy) * SS}
	}
	if shadow {
		// 그림자는 스프라이트 해상도에서 흐린 뒤 키워서 깐다(빠르다)
		mask := newShadowMask(w, h)
		var pts [][2]float64
		for _, pt := range m.Parts {
			if pt.NoShad {
				continue
			}
			for _, f := range pt.F {
				pts = pts[:0]
				for _, p := range f.P {
					q := toScr(shadowPt(p))
					pts = append(pts, [2]float64{q[0] / SS, q[1] / SS})
				}
				mask.poly(pts)
			}
		}
		sh := mask.image()
		sb := ebiten.NewImageWithOptions(image.Rect(0, 0, w, h), &ebiten.NewImageOptions{Unmanaged: true})
		shaderCopy(sb, sh, w, h, shadowShader, map[string]any{"Rad": float32(math.Max(0.5, S*0.3)), "Alpha": float32(shadowAlpha * 1.4)})
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(SS, SS)
		big.DrawImage(sb, op)
		sh.Deallocate()
		sb.Deallocate()
	}
	type partRef struct {
		p     *Part
		depth float64
	}
	useSW := hdModels && (m.Unit || swBuildings)
	parts := make([]partRef, 0, len(m.Parts))
	for _, pt := range m.Parts {
		if len(pt.F) == 0 {
			continue
		}
		if useSW {
			parts = append(parts, partRef{p: pt})
			continue
		}
		var c V3
		n := 0
		for _, f := range pt.F {
			for _, p := range f.P {
				c = c.Add(p)
				n++
			}
		}
		parts = append(parts, partRef{pt, c.Mul(1 / float64(n)).Dot(viewDir)})
	}
	// 깊이 버퍼로 그릴 때는 만든 순서를 지킨다(가림은 깊이로 정하고, 같은 면에 붙인 장식은 나중에 붙인 것이 위)

	sort.SliceStable(parts, func(i, j int) bool {
		if parts[i].p.Layer != parts[j].p.Layer {
			return parts[i].p.Layer < parts[j].p.Layer
		}
		if useSW {
			return false
		}
		return parts[i].depth < parts[j].depth
	})
	// 매끄러운 음영: 같은 묶음에서 한 꼭짓점을 함께 쓰는 면들의 법선을 평균한다(각이 60도 넘게 꺾인 모서리는 그대로)
	type vkey struct{ x, y, z, g int32 }
	qk := func(p V3, g int32) vkey {
		return vkey{int32(math.Round(p.X * 2e4)), int32(math.Round(p.Y * 2e4)), int32(math.Round(p.Z * 2e4)), g}
	}
	var vnIdx map[vkey][]V3
	for _, pt := range m.Parts {
		for i := range pt.F {
			f := &pt.F[i]
			if f.SG == 0 || len(f.P) < 3 {
				continue
			}
			if vnIdx == nil {
				vnIdx = map[vkey][]V3{}
			}
			n := faceNormal(f.P)
			for _, p := range f.P {
				k := qk(p, f.SG)
				vnIdx[k] = append(vnIdx[k], n)
			}
		}
	}
	vnorm := func(f *Face, n0 V3, vi int) V3 {
		var sum V3
		for _, n := range vnIdx[qk(f.P[vi], f.SG)] {
			if n.Dot(n0) > 0.5 {
				sum = sum.Add(n)
			}
		}
		if sum.Len() < 1e-9 {
			return n0
		}
		return sum.Norm()
	}
	unitRim := m.Unit && hdModels
	shade := func(col RGB, n V3, mat Mat) RGB {
		// 따뜻한 햇빛 + 차가운 하늘빛(위를 향할수록 밝다)
		// 그늘진 면도 질감이 보이게 하늘빛을 넉넉히
		d := math.Max(0, n.Dot(light))
		sky := 0.5 + 0.5*n.Z
		amb := 0.38 + 0.14*sky
		out := RGB{
			col.R * (amb*0.9 + 0.74*d*1.14),
			col.G * (amb*0.97 + 0.74*d*1.0),
			col.B * (amb*1.12 + 0.74*d*0.82),
		}
		if hdModels && (mat == MatMetal || mat == MatMail) {
			// 금속 반짝임(면마다 빛 반사). 사슬은 고리가 빛을 흩어 넓고 약하게
			hv := light.Add(viewDir).Norm()
			sp := math.Pow(math.Max(0, n.Dot(hv)), 18) * 0.65
			if mat == MatMail {
				sp = math.Pow(math.Max(0, n.Dot(hv)), 6) * 0.3
			}
			out = RGB{out.R + sp, out.G + sp*0.97, out.B + sp*0.9}
		}
		if unitRim {
			// 윤곽 빛: 둥근 몸의 가장자리를 하늘빛으로 살짝 밝혀 입체감을 준다
			r := 1 - clamp01(n.Dot(viewDir))
			r = r * r * r * 0.3
			out = RGB{out.R + (col.R*0.5+0.1)*r, out.G + (col.G*0.5+0.12)*r, out.B + (col.B*0.5+0.16)*r}
		}
		return out
	}
	var sw *swRaster
	var swT0 time.Time
	if hdModels && (m.Unit || swBuildings) {
		swT0 = time.Now()
		// 깊이 버퍼(겹치는 부품의 앞뒤를 픽셀마다 가린다). eps: 장식 면이 묻히지 않을 만큼의 여유(월드 단위)
		sw = takeRealmRaster(W2, H2, 0.004)
		sw.decEps = 0.016
	}
	var faces []faceRef
	vs := make([]ebiten.Vertex, 0, 16)
	is := make([]uint16, 0, 48)
	for _, pr := range parts {
		faces = faces[:0]
		for i := range pr.p.F {
			f := &pr.p.F[i]
			var depth float64
			if !useSW {
				depth = centroid(f.P).Dot(viewDir)
			}
			faces = append(faces, faceRef{f, depth})
		}
		if !useSW {
			sort.SliceStable(faces, func(i, j int) bool { return faces[i].depth < faces[j].depth })
		}
		for _, fr := range faces {
			f := fr.f
			if len(f.P) < 3 {
				continue
			}
			n0 := faceNormal(f.P)
			n := n0
			flip := n.Dot(viewDir) < 0
			if flip {
				n = n.Mul(-1)
			}
			col := f.C
			if !f.Glow {
				col = shade(col, n, f.M)
			}
			smooth := f.SG != 0 && !f.Glow && vnIdx != nil
			var tAx, bAx V3
			if math.Abs(n.Z) > 0.92 {
				tAx, bAx = V3{0.7071, -0.7071, 0}, V3{0.7071, 0.7071, 0}
			} else {
				tAx = V3{0, 0, 1}.Cross(n).Norm()
				bAx = n.Cross(tAx).Norm()
			}
			mat := f.M
			if f.Glow {
				mat = MatFlat
			}
			tex := matTex[mat]
			sc := float64(texN) / matScale[mat]
			vs = vs[:0]
			is = is[:0]
			bright := 1.0
			if mat != MatFlat {
				bright = 1.2
			}
			for vi, p := range f.P {
				q := toScr(p)
				col := col
				if smooth {
					vn := vnorm(f, n0, vi)
					if flip {
						vn = vn.Mul(-1)
					}
					col = shade(f.C, vn, f.M)
				}
				va := 1.0
				if f.VA != nil {
					va = f.VA[vi]
				}
				ao := 1.0
				if !f.Glow {
					ao = 0.7 + 0.3*clamp01(p.Z/0.4)
				}
				gr := 1.0 // 벽 아래쪽 때(흙탕·이끼): 아래로 갈수록 어둡고 누렇게
				if wallMats[f.M] {
					gr = 1 - 0.22*clamp01(1-p.Z/0.3)
				}
				u := p.Dot(tAx) * sc
				v := -p.Dot(bAx) * sc
				if mat == MatFlat {
					u, v = 64, 64
				}
				vs = append(vs, ebiten.Vertex{DstX: float32(q[0]), DstY: float32(q[1]), SrcX: float32(u), SrcY: float32(v),
					ColorR: float32(clamp01(col.R * ao * bright * gr)), ColorG: float32(clamp01(col.G * ao * bright * (0.04 + 0.96*gr))), ColorB: float32(clamp01(col.B * ao * bright * (0.12 + 0.88*gr) * gr)), ColorA: float32(f.Alpha * va)})
			}
			// 텍스처 좌표를 원점 근처로 옮긴다
			mu, mv := vs[0].SrcX, vs[0].SrcY
			for _, v := range vs {
				mu, mv = float32(math.Min(float64(mu), float64(v.SrcX))), float32(math.Min(float64(mv), float64(v.SrcY)))
			}
			ou := float32(math.Floor(float64(mu)/texN) * texN)
			ov := float32(math.Floor(float64(mv)/texN) * texN)
			for i := range vs {
				vs[i].SrcX -= ou
				vs[i].SrcY -= ov
			}
			if sw != nil {
				// 깊이 버퍼 그리기
				nv := len(f.P)
				if cap(swDz) < nv {
					swDz, swDdz = make([]float32, nv), make([]float32, nv)
				}
				dz, ddz := swDz[:nv], swDdz[:nv]
				for vi := 0; vi < nv; vi++ {
					d := f.P[vi].Dot(viewDir)
					dz[vi] = float32(d)
					ddz[vi] = float32((d - dmin) / drange)
				}
				for i := 1; i+1 < nv; i++ {
					sw.tri(&vs[0], &vs[i], &vs[i+1], dz[0], dz[i], dz[i+1], ddz[0], ddz[i], ddz[i+1], matTexCPU[mat], ternF(f.Dec, sw.decEps, sw.eps))
				}
				continue
			}
			for i := 1; i+1 < len(f.P); i++ {
				is = append(is, 0, uint16(i), uint16(i+1))
			}
			if bTex != tex || len(bV)+len(vs) > 60000 {
				flushC()
				bTex = tex
			}
			base := uint16(len(bV))
			bV = append(bV, vs...)
			for _, x := range is {
				bI = append(bI, base+x)
			}
			if f.Alpha >= 0.99 {
				if len(dAll)+len(vs) > 60000 {
					flushD()
				}
				db := uint16(len(dAll))
				for vi, p := range f.P {
					dd := float32((p.Dot(viewDir) - dmin) / drange)
					dAll = append(dAll, ebiten.Vertex{DstX: vs[vi].DstX, DstY: vs[vi].DstY, SrcX: 64, SrcY: 64, ColorR: dd, ColorG: dd, ColorB: dd, ColorA: 1})
				}
				for _, x := range is {
					dIdx = append(dIdx, db+x)
				}
			}
		}
	}
	flushC()
	flushD()
	if sw != nil {
		fg, db := sw.images()
		big.DrawImage(fg, nil)
		fg.Deallocate()
		dep.WritePixels(db)
		releaseRealmRaster(sw)
		swSpent += time.Since(swT0)
	}
	img := ebiten.NewImageWithOptions(image.Rect(0, 0, w, h), nil)
	outline := 0.55
	if S < 0.6 {
		outline = 0.35
	}
	tmp := ebiten.NewImageWithOptions(image.Rect(0, 0, w, h), &ebiten.NewImageOptions{Unmanaged: true})
	defer tmp.Deallocate()
	shaderCopy(tmp, big, w, h, downShader, map[string]any{"Step": float32(SS)})
	dsm := ebiten.NewImageWithOptions(image.Rect(0, 0, w, h), &ebiten.NewImageOptions{Unmanaged: true})
	defer dsm.Deallocate()
	shaderCopy(dsm, dep, w, h, downShader, map[string]any{"Step": float32(SS)})
	// 주변광 차폐 반경: 약 0.1칸(작은 그림에서는 끔)
	aoRad := 0.1 * isoHX * S
	if aoRad < 1.2 {
		aoRad = 0
	}
	edge := 0.0
	if m.Edges {
		edge = 0.3 // 건물: 겹친 면 경계(깊이가 끊기는 곳)에 옅은 윤곽선
	}
	shaderCopy2(img, tmp, dsm, w, h, postShader, map[string]any{"Outline": float32(outline), "Sharp": float32(0.35), "AORad": float32(math.Min(aoRad, 10)), "DRange": float32(drange), "Edge": float32(edge)})
	return &Sprite{Img: img, AX: ox, AY: oy, W: w, H: h}
}
