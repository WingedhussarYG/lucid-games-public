package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"math"
)

type reliefRender struct {
	world    *Map
	vertices []ebiten.Vertex
	indices  []uint16
	lighting []float32
}

func (r *Renderer) setRelief(m *Map) {
	q := &r.relief
	q.world = nil
	if len(m.Relief) != (m.W+1)*(m.H+1) {
		return
	}
	q.world = m
	s := m.W + 1
	q.lighting = make([]float32, len(m.Relief))
	for y := 0; y <= m.H; y++ {
		for x := 0; x <= m.W; x++ {
			dx := float64(int(m.Relief[y*s+min(x+1, m.W)])-int(m.Relief[y*s+max(x-1, 0)])) / 24
			dy := float64(int(m.Relief[min(y+1, m.H)*s+x])-int(m.Relief[max(y-1, 0)*s+x])) / 24
			q.lighting[y*s+x] = float32(math.Max(.68, math.Min(1.28, .99+.60*dx+.63*dy)))
		}
	}
}

func (r *Renderer) drawRelief(dst *ebiten.Image, op *ebiten.DrawTrianglesShaderOptions) {
	q := &r.relief
	m := q.world
	bounds := func() (int, int, int, int) {
		minX, maxX, minY, maxY := float64(m.W), 0., float64(m.H), 0.
		for _, p := range [][2]float64{{0, 0}, {float64(r.W), 0}, {0, float64(r.H)}, {float64(r.W), float64(r.H)}} {
			x, y := r.flatWorld(float64(r.OX)+p[0], float64(r.OY)+p[1])
			minX = math.Min(minX, x)
			maxX = math.Max(maxX, x)
			minY = math.Min(minY, y)
			maxY = math.Max(maxY, y)
		}
		return clampi(int(math.Floor(minX))-2, 0, m.W), clampi(int(math.Ceil(maxX))+28, 0, m.W), clampi(int(math.Floor(minY))-2, 0, m.H), clampi(int(math.Ceil(maxY))+28, 0, m.H)
	}
	x0, x1, y0, y1 := bounds()
	nx := x1 - x0 + 1
	if nx <= 1 || y1 <= y0 {
		return
	}
	q.vertices = q.vertices[:0]
	q.indices = q.indices[:0]
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			i := y*(m.W+1) + x
			ix, iy := projIso(v3(float64(x), float64(y), float64(m.Relief[i])/12))
			q.vertices = append(q.vertices, ebiten.Vertex{DstX: float32((ix-r.CamX)*r.S + float64(r.OX) + float64(r.W)/2), DstY: float32((iy-r.CamY)*r.S + float64(r.OY) + float64(r.H)/2), SrcX: float32(x), SrcY: float32(y), ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1, Custom0: float32(x), Custom1: float32(y), Custom2: q.lighting[i]})
			if x < x1 && y < y1 {
				a := uint16((y-y0)*nx + x - x0)
				b := a + uint16(nx)
				q.indices = append(q.indices, a, a+1, b, a+1, b+1, b)
			}
		}
	}
	op.Uniforms["Relief"] = float32(1)
	dst.DrawTrianglesShader(q.vertices, q.indices, r.shader, op)
}
func (r *Renderer) reliefWorld(sx, sy float64) (float64, float64) {
	x, y := r.flatWorld(sx, sy)
	m := r.relief.world
	if m == nil {
		return x, y
	}

	lo, hi := 0., 26.
	for i := 0; i < 16; i++ {
		d := (lo + hi) * .5
		if d < m.groundZ(x+d, y+d)*isoZ/(2*isoHY) {
			lo = d
		} else {
			hi = d
		}
	}
	d := (lo + hi) * .5
	return x + d, y + d
}
