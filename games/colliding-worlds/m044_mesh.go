package main

import (
	"image"
	"math"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	isoHX = 32.0
	isoHY = 16.0
	isoZ  = 39.19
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

	lightDir  = V3{-0.2, 0.8, 0.9}.Norm()
	shadowDir = V3{-0.45, 0.55, 1.0}.Norm()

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
	Glow  bool
	Alpha float64
	M     Mat
	VA    []float64
}

type Part struct {
	F      []Face
	Layer  int
	NoShad bool
	Crease float64
	room   meshRoom
}

// meshRoom hands out the corners of a model of many thousand faces from large pieces of memory.
type meshRoom struct {
	on    bool
	spare []V3
}

func (r *meshRoom) take(n int) []V3 {
	if !r.on {
		return make([]V3, n)
	}
	if len(r.spare) < n {
		r.spare = make([]V3, max(n, 4096))
	}
	p := r.spare[:n:n]
	r.spare = r.spare[n:]
	return p
}

type Mesh struct {
	Parts []*Part
	cur   *Part
	Seg   int
	M     Mat
	Edges bool
	Unit  bool
	ZBuf  bool
	Own   bool
}

func (m *Mesh) SetMat(t Mat) Mat { o := m.M; m.M = t; return o }

func NewMesh() *Mesh { m := &Mesh{Seg: 12}; m.Begin(1); return m }

//go:noinline
func (m *Mesh) Begin(layer int) *Part {
	p := &Part{Layer: layer}
	m.Parts = append(m.Parts, p)
	m.cur = p
	return p
}

//go:noinline
func (m *Mesh) Face(c RGB, pts ...V3) {
	cp := m.cur.room.take(len(pts))
	copy(cp, pts)
	m.cur.F = append(m.cur.F, Face{P: cp, C: c, Alpha: 1, M: m.M})
}

//go:noinline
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
	m.Parts = append(m.Parts, o.Parts...)
	m.cur = m.Parts[len(m.Parts)-1]
}

func (m *Mesh) Quad(c RGB, a, b, cc, d V3) { m.Face(c, a, b, cc, d) }

func (m *Mesh) Box(x0, y0, z0, x1, y1, z1 float64, side, top RGB) {
	m.Face(top, v3(x0, y0, z1), v3(x1, y0, z1), v3(x1, y1, z1), v3(x0, y1, z1))
	m.Face(side, v3(x0, y1, z0), v3(x1, y1, z0), v3(x1, y1, z1), v3(x0, y1, z1))
	m.Face(side, v3(x1, y0, z0), v3(x1, y1, z0), v3(x1, y1, z1), v3(x1, y0, z1))
	m.Face(side, v3(x0, y0, z0), v3(x1, y0, z0), v3(x1, y0, z1), v3(x0, y0, z1))
	m.Face(side, v3(x0, y0, z0), v3(x0, y1, z0), v3(x0, y1, z1), v3(x0, y0, z1))
}

func (m *Mesh) GableX(x0, y0, x1, y1, z0, h, o float64, roof, gable RGB) {
	ym := (y0 + y1) / 2
	a, b := v3(x0-o, y0-o, z0-o*0.4), v3(x1+o, y0-o, z0-o*0.4)
	c, d := v3(x1+o, y1+o, z0-o*0.4), v3(x0-o, y1+o, z0-o*0.4)
	r0, r1 := v3(x0-o, ym, z0+h), v3(x1+o, ym, z0+h)
	m.Face(roof, a, b, r1, r0)
	m.Face(roof, d, c, r1, r0)
	m.Face(gable, v3(x0, y0, z0), v3(x0, y1, z0), v3(x0, ym, z0+h*0.97))
	m.Face(gable, v3(x1, y0, z0), v3(x1, y1, z0), v3(x1, ym, z0+h*0.97))
}

func (m *Mesh) GableY(x0, y0, x1, y1, z0, h, o float64, roof, gable RGB) {
	xm := (x0 + x1) / 2
	a, b := v3(x0-o, y0-o, z0-o*0.4), v3(x0-o, y1+o, z0-o*0.4)
	c, d := v3(x1+o, y1+o, z0-o*0.4), v3(x1+o, y0-o, z0-o*0.4)
	r0, r1 := v3(xm, y0-o, z0+h), v3(xm, y1+o, z0+h)
	m.Face(roof, a, b, r1, r0)
	m.Face(roof, d, c, r1, r0)
	m.Face(gable, v3(x0, y0, z0), v3(x1, y0, z0), v3(xm, y0, z0+h*0.97))
	m.Face(gable, v3(x0, y1, z0), v3(x1, y1, z0), v3(xm, y1, z0+h*0.97))
}

func (m *Mesh) Hip(x0, y0, x1, y1, z0, h, o, ridge float64, roof RGB) {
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

func (m *Mesh) CurvedHip(x0, y0, x1, y1, z0, h, o float64, roof RGB) {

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
	}
	m.Hip(x0+0.05, y0+0.05, x1-0.05, y1-0.05, z0+h*0.3, h*0.7, 0, 0.45, roof.Scale(1.04))
}

func (m *Mesh) LatheAxis(base, axis V3, L float64, prof [][2]float64, n int, c RGB, cap bool) {
	if hdModels && inUnitMesh && n >= 5 && n < 10 {
		n = 10
	}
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

func (m *Mesh) Lathe(cx, cy, z0, h float64, prof [][2]float64, n int, c RGB, cap bool) {
	m.LatheAxis(v3(cx, cy, z0), v3(0, 0, 1), h, prof, n, c, cap)
}

//go:noinline
func (m *Mesh) Cylinder(cx, cy, z0, h, r float64, n int, c RGB) {
	m.Lathe(cx, cy, z0, h, [][2]float64{{0, r}, {1, r}}, n, c, true)
}

func (m *Mesh) Frustum(cx, cy, z0, h, r0, r1 float64, n int, c RGB) {
	m.Lathe(cx, cy, z0, h, [][2]float64{{0, r0}, {1, r1}}, n, c, true)
}

func (m *Mesh) Cone(cx, cy, z0, h, r float64, n int, c RGB) {
	m.Lathe(cx, cy, z0, h, [][2]float64{{0, r}, {1, 0}}, n, c, false)
}

func (m *Mesh) Dome(cx, cy, z0, r, h float64, n int, c RGB) {
	prof := [][2]float64{}
	for i := 0; i <= 5; i++ {
		a := float64(i) / 5 * math.Pi / 2
		prof = append(prof, [2]float64{math.Sin(a), r * math.Cos(a)})
	}
	m.Lathe(cx, cy, z0, h, prof, n, c, false)
}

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

func (m *Mesh) Rod(a, b V3, r0, r1 float64, n int, c RGB) {
	ax := b.Sub(a)
	m.LatheAxis(a, ax, ax.Len(), [][2]float64{{0, r0}, {1, r1}}, n, c, true)
}

func (m *Mesh) Pyramid(x0, y0, x1, y1, z0, h float64, c RGB) {
	ap := v3((x0+x1)/2, (y0+y1)/2, z0+h)
	a, b, cc, d := v3(x0, y0, z0), v3(x1, y0, z0), v3(x1, y1, z0), v3(x0, y1, z0)
	m.Face(c, a, b, ap)
	m.Face(c, b, cc, ap)
	m.Face(c, cc, d, ap)
	m.Face(c, d, a, ap)
}

func (m *Mesh) Prism(cx, cy, z0, h, r float64, n int, c RGB) {
	m.Lathe(cx, cy, z0, h, [][2]float64{{0, r}, {1, r}}, n, c, true)
}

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

func (m *Mesh) WinY(y, x, z0, z1, w float64, c RGB, arch bool) {
	y += 0.012
	if arch {
		m.Face(c, v3(x-w/2, y, z0), v3(x+w/2, y, z0), v3(x+w/2, y, z1-w*0.4), v3(x+w*0.3, y, z1-w*0.1), v3(x, y, z1), v3(x-w*0.3, y, z1-w*0.1), v3(x-w/2, y, z1-w*0.4))
		return
	}
	m.Face(c, v3(x-w/2, y, z0), v3(x+w/2, y, z0), v3(x+w/2, y, z1), v3(x-w/2, y, z1))
}

func (m *Mesh) WinX(x, y, z0, z1, w float64, c RGB, arch bool) {
	x += 0.012
	if arch {
		m.Face(c, v3(x, y-w/2, z0), v3(x, y+w/2, z0), v3(x, y+w/2, z1-w*0.4), v3(x, y+w*0.3, z1-w*0.1), v3(x, y, z1), v3(x, y-w*0.3, z1-w*0.1), v3(x, y-w/2, z1-w*0.4))
		return
	}
	m.Face(c, v3(x, y-w/2, z0), v3(x, y+w/2, z0), v3(x, y+w/2, z1), v3(x, y-w/2, z1))
}

func (m *Mesh) Flag(x, y, z0, h float64, pc RGB) {
	m.Rod(v3(x, y, z0), v3(x, y, z0+h), 0.015, 0.012, 4, hexc(0x4a3520))
	m.Face(pc, v3(x, y, z0+h*0.98), v3(x+0.02, y-0.32, z0+h*0.92), v3(x+0.02, y-0.32, z0+h*0.72), v3(x, y, z0+h*0.74))
}

type Sprite struct {
	Img    *ebiten.Image
	AX, AY float64
	W, H   int
	last   float64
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

const postShaderSrc = `//kage:unit pixels
package main

var Outline float
var Rim float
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

// 원작 색감: 채도·대비를 조금 올리고 따뜻하게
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
		// 가장자리 빛: 실루엣의 위·왼쪽 가장자리에 하늘빛을 얹어 어두운 유닛도 땅에서 떠 보이게
		if Rim > 0.0 {
			a1 := imageSrc0At(srcPos + vec2(-1.0, -2.0)).a
			a2 := imageSrc0At(srcPos + vec2(0.0, -3.0)).a
			a3 := imageSrc0At(srcPos + vec2(-2.0, -1.0)).a
			rim := clamp(1.0-min(a1, min(a2, a3)), 0.0, 1.0)
			l := dot(cc, vec3(0.299, 0.587, 0.114))
			cc += rim * Rim * vec3(0.3, 0.33, 0.4) * (1.0 - l*0.8)
		}
		c = vec4(grade(cc)*c.a, c.a)
	}
	o := clamp(maxA-c.a, 0.0, 1.0) * Outline
	return c + vec4(vec3(0.09, 0.07, 0.05)*o, o)*(1.0-c.a)
}
`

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

func shaderCopy(dst, src *ebiten.Image, w, h int, sh *ebiten.Shader, uni map[string]any) {
	qs, shh := src.Bounds().Dx(), src.Bounds().Dy()
	vs := []ebiten.Vertex{
		{DstX: 0, DstY: 0, SrcX: 0, SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: float32(w), DstY: 0, SrcX: float32(qs), SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: 0, DstY: float32(h), SrcX: 0, SrcY: float32(shh), ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: float32(w), DstY: float32(h), SrcX: float32(qs), SrcY: float32(shh), ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
	}
	op := &ebiten.DrawTrianglesShaderOptions{Uniforms: uni}
	op.Images[0] = src
	dst.DrawTrianglesShader(vs, []uint16{0, 1, 2, 1, 3, 2}, sh, op)
}

type renderPlan struct {
	m                    *Mesh
	S, SS                float64
	shadow               bool
	shadowAlpha          float64
	w, h, W2, H2         int
	ox, oy, dmin, drange float64
	light                V3
	zbuf                 bool
	yield                bool // async bake: hand the thread back to the browser between chunks
	lod                  bool // low zoom: drop sub-pixel detail faces
}

func (p *renderPlan) toScr(q V3) [2]float64 {
	x, y := projIso(q)
	return [2]float64{(x*p.S + p.ox) * p.SS, (y*p.S + p.oy) * p.SS}
}

func shadowPt(p V3) V3 {
	t := p.Z / shadowDir.Z
	return V3{p.X - shadowDir.X*t, p.Y - shadowDir.Y*t, 0}
}

func ensureRenderInit() {
	if matTex[0] == nil {
		initTextures()
	}
	if postShader == nil {
		initRenderShaders()
	}
}

func planRender(m *Mesh, S float64, shadow bool, shadowAlpha float64) *renderPlan {
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	add := func(p V3) {
		x, y := projIso(p)
		minX, minY, maxX, maxY = math.Min(minX, x), math.Min(minY, y), math.Max(maxX, x), math.Max(maxY, y)
	}
	dmin, dmax := math.Inf(1), math.Inf(-1)
	for _, pt := range m.Parts {
		for _, f := range pt.F {
			for _, p := range f.P {
				add(p)
				if shadow && !pt.NoShad {
					add(shadowPt(p))
				}
				d := p.Dot(viewDir)
				dmin, dmax = math.Min(dmin, d), math.Max(dmax, d)
			}
		}
	}
	if math.IsInf(minX, 0) {
		minX, minY, maxX, maxY = 0, 0, 1, 1
		dmin, dmax = 0, 1
	}
	pad := 4.0
	w := max(1, int(math.Ceil((maxX-minX)*S+pad*2)))
	h := max(1, int(math.Ceil((maxY-minY)*S+pad*2)))
	zb := m.ZBuf || zbufAll
	SS := 3.0
	if zb {
		SS = 2
	}
	if zb && S <= zbufLowZoom {
		SS = 1 // low zoom: no supersampling
	}
	for SS > 1 && (float64(w)*SS > 4000 || float64(h)*SS > 4000) {
		SS--
	}
	light := lightDir
	if m.Unit {
		light = unitLight
	}
	return &renderPlan{m: m, S: S, SS: SS, shadow: shadow, shadowAlpha: shadowAlpha, w: w, h: h,
		W2: int(float64(w) * SS), H2: int(float64(h) * SS), ox: -minX*S + pad, oy: -minY*S + pad,
		dmin: dmin, drange: math.Max(0.01, dmax-dmin), light: light, zbuf: zb, lod: zb && S <= zbufLowZoom}
}

func RenderMesh(m *Mesh, S float64, shadow bool, shadowAlpha float64) *Sprite {
	ensureRenderInit()
	p := planRender(m, S, shadow, shadowAlpha)
	var zr *zRaster
	if p.zbuf {
		zr = zbufRaster(p)
	}
	return finishRender(p, zr)
}

func finishRender(p *renderPlan, zr *zRaster) *Sprite {
	m, S, SS, w, h, W2, H2 := p.m, p.S, p.SS, p.w, p.h, p.W2, p.H2
	big := ebiten.NewImageWithOptions(image.Rect(0, 0, W2, H2), &ebiten.NewImageOptions{Unmanaged: true})
	defer big.Deallocate()

	dep := ebiten.NewImageWithOptions(image.Rect(0, 0, W2, H2), &ebiten.NewImageOptions{Unmanaged: true})
	defer dep.Deallocate()
	toScr := p.toScr
	if p.shadow {

		sh := ebiten.NewImageWithOptions(image.Rect(0, 0, w, h), &ebiten.NewImageOptions{Unmanaged: true})
		var sv []ebiten.Vertex
		var si []uint16
		flushS := func() {
			if len(si) > 0 {
				sh.DrawTriangles(sv, si, matTex[MatFlat], &ebiten.DrawTrianglesOptions{AntiAlias: true})
			}
			sv, si = sv[:0], si[:0]
		}
		for _, pt := range m.Parts {
			if pt.NoShad {
				continue
			}
			for _, f := range pt.F {
				if len(f.P) < 3 {
					continue
				}
				if len(sv)+len(f.P) > 60000 {
					flushS()
				}
				base := uint16(len(sv))
				for _, q := range f.P {
					s := toScr(shadowPt(q))
					sv = append(sv, ebiten.Vertex{DstX: float32(s[0] / SS), DstY: float32(s[1] / SS), SrcX: 64, SrcY: 64, ColorA: 1})
				}
				for i := 1; i+1 < len(f.P); i++ {
					si = append(si, base, base+uint16(i), base+uint16(i+1))
				}
			}
		}
		flushS()
		sb := ebiten.NewImageWithOptions(image.Rect(0, 0, w, h), &ebiten.NewImageOptions{Unmanaged: true})
		shaderCopy(sb, sh, w, h, shadowShader, map[string]any{"Rad": float32(math.Max(0.5, S*0.3)), "Alpha": float32(p.shadowAlpha * 1.4)})
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(SS, SS)
		big.DrawImage(sb, op)
		sh.Deallocate()
		sb.Deallocate()
	}
	if zr != nil {
		zbufUpload(big, dep, zr, W2, H2)
	} else {
		renderPainter(m, big, dep, toScr, p.light, p.dmin, p.drange)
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

	aoRad := 0.1 * isoHX * S
	if aoRad < 1.2 {
		aoRad = 0
	}
	edge := 0.0
	if m.Edges {
		edge = 0.3
	}
	rim := 0.35
	if m.Unit {
		rim = 1
	}
	shaderCopy2(img, tmp, dsm, w, h, postShader, map[string]any{"Outline": float32(outline), "Rim": float32(rim), "Sharp": float32(0.35), "AORad": float32(math.Min(aoRad, 10)), "DRange": float32(p.drange), "Edge": float32(edge)})
	return &Sprite{Img: img, AX: p.ox, AY: p.oy, W: w, H: h}
}

func renderPainter(m *Mesh, big, dep *ebiten.Image, toScr func(V3) [2]float64, light V3, dmin, drange float64) {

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
	type partRef struct {
		p     *Part
		depth float64
	}
	parts := make([]partRef, 0, len(m.Parts))
	for _, pt := range m.Parts {
		if len(pt.F) == 0 {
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
	sort.SliceStable(parts, func(i, j int) bool {
		if parts[i].p.Layer != parts[j].p.Layer {
			return parts[i].p.Layer < parts[j].p.Layer
		}
		return parts[i].depth < parts[j].depth
	})
	var faces []faceRef
	vs := make([]ebiten.Vertex, 0, 16)
	is := make([]uint16, 0, 48)
	for _, pr := range parts {
		faces = faces[:0]
		for i := range pr.p.F {
			f := &pr.p.F[i]
			faces = append(faces, faceRef{f, centroid(f.P).Dot(viewDir)})
		}
		sort.SliceStable(faces, func(i, j int) bool { return faces[i].depth < faces[j].depth })
		for _, fr := range faces {
			f := fr.f
			if len(f.P) < 3 {
				continue
			}
			n := faceNormal(f.P)
			if n.Dot(viewDir) < 0 {
				n = n.Mul(-1)
			}
			col := f.C
			if !f.Glow {

				d := math.Max(0, n.Dot(light))
				sky := 0.5 + 0.5*n.Z
				amb := 0.38 + 0.14*sky
				col = RGB{
					col.R * (amb*0.9 + 0.74*d*1.14),
					col.G * (amb*0.97 + 0.74*d*1.0),
					col.B * (amb*1.12 + 0.74*d*0.82),
				}
				if hdModels && f.M == MatMetal {

					hv := light.Add(viewDir).Norm()
					sp := math.Pow(math.Max(0, n.Dot(hv)), 18) * 0.65

					c0 := f.C
					col = RGB{col.R + sp*(0.3+0.7*c0.R), col.G + sp*0.97*(0.3+0.7*c0.G), col.B + sp*0.9*(0.3+0.7*c0.B)}
				}
			}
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
				va := 1.0
				if f.VA != nil {
					va = f.VA[vi]
				}
				ao := 1.0
				if !f.Glow {
					ao = 0.7 + 0.3*clamp01(p.Z/0.4)
				}
				gr := 1.0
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
}
