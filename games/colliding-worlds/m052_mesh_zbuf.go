package main

import (
	"image"
	"math"
	"os"
	"runtime"
	"sort"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

var zbufAll = os.Getenv("CW_ZBUF") != ""

var matPix [NumMats]*image.RGBA

func matPixels(mt Mat) *image.RGBA {
	if matPix[mt] == nil {
		matPix[mt] = buildTexture(mt)
	}
	return matPix[mt]
}

const zLayerBias = 0.004

const zCrease = 0.766

type zFace struct {
	f      *Face
	n      V3
	vn     []V3
	bias   float64
	tAx    V3
	bAx    V3
	sc     float64
	depth  float64
	opaque bool
}

type zVert struct {
	x, y, z    float64
	n          V3
	u, v       float64
	mr, mg, mb float64
	a          float64
}

type zTri struct {
	a, b, c int32
	face    int32
	inv     float64
	x0, x1  int32
	y0, y1  int32
}

type zBufs struct {
	dep  []float32
	id   []int32
	col  []float32
	nrm  []float32
	edge []float32
}

var zbPool = sync.Pool{New: func() any { return &zBufs{} }}

type zRaster struct {
	pix, dpx []byte
}

func (b *zBufs) grow(n int) {
	if cap(b.dep) < n {
		b.dep = make([]float32, n)
		b.id = make([]int32, n)
		b.col = make([]float32, n*4)
		b.nrm = make([]float32, n*3)
		b.edge = make([]float32, n)
	}
	b.dep, b.id, b.col, b.nrm, b.edge = b.dep[:n], b.id[:n], b.col[:n*4], b.nrm[:n*3], b.edge[:n]
	for i := range b.dep {
		b.dep[i] = -1e9
		b.id[i] = 0
		b.edge[i] = 0
	}
	clear(b.col)
}

func (b *zBufs) release() {
	if cap(b.dep) > 1<<20 {
		return
	}
	zbPool.Put(b)
}

func zSmoothNormals(fs []zFace, crease float64) {
	if crease == 0 {
		crease = zCrease
	}
	type key struct{ x, y, z int32 }
	q := func(p V3) key {
		return key{int32(math.Round(p.X * 2e4)), int32(math.Round(p.Y * 2e4)), int32(math.Round(p.Z * 2e4))}
	}
	at := make(map[key][]int32, len(fs)*3)
	for i := range fs {
		for _, p := range fs[i].f.P {
			k := q(p)
			at[k] = append(at[k], int32(i))
		}
	}
	for i := range fs {
		f := &fs[i]
		f.vn = make([]V3, len(f.f.P))
		for j, p := range f.f.P {
			s := V3{}
			for _, o := range at[q(p)] {
				if fs[o].n.Dot(f.n) >= crease {
					s = s.Add(fs[o].n)
				}
			}
			if s.Len() < 1e-9 {
				s = f.n
			}
			f.vn[j] = s.Norm()
		}
	}
}

func zParallel(n int, fn func(lo, hi int)) {
	k := runtime.GOMAXPROCS(0)
	if k > 8 {
		k = 8
	}
	if k <= 1 || n < 64 {
		fn(0, n)
		return
	}
	var wg sync.WaitGroup
	step := (n + k - 1) / k
	for lo := 0; lo < n; lo += step {
		hi := min(n, lo+step)
		wg.Add(1)
		go func(lo, hi int) {
			defer wg.Done()
			fn(lo, hi)
		}(lo, hi)
	}
	wg.Wait()
}

func zbufRaster(rp *renderPlan) *zRaster {
	m, toScr, W, H, light, dmin, drange := rp.m, rp.toScr, rp.W2, rp.H2, rp.light, rp.dmin, rp.drange
	zb := zbPool.Get().(*zBufs)
	defer zb.release()
	yield := zYielder(rp.yield)
	var fs []zFace
	for _, pt := range m.Parts {
		start := len(fs)
		detail := rp.lod && pt.Layer >= 2
		for i := range pt.F {
			f := &pt.F[i]
			if len(f.P) < 3 {
				continue
			}
			if detail && !f.Glow && zTiny(f.P, toScr) {
				continue
			}
			n := faceNormal(f.P)
			if n.Dot(viewDir) < 0 {
				n = n.Mul(-1)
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
			fs = append(fs, zFace{f: f, n: n, bias: float64(pt.Layer) * zLayerBias, tAx: tAx, bAx: bAx,
				sc: float64(texN) / matScale[mat], depth: centroid(f.P).Dot(viewDir), opaque: f.Alpha >= 0.99 && f.VA == nil})
		}
		zSmoothNormals(fs[start:], pt.Crease)
	}
	zb.grow(W * H)
	zr := &zRaster{pix: make([]byte, W*H*4), dpx: make([]byte, W*H*4)}

	var vs []zVert
	var tris, trans []zTri
	for fi := range fs {
		zf := &fs[fi]
		f := zf.f
		mat := f.M
		if f.Glow {
			mat = MatFlat
		}
		bright := 1.0
		if mat != MatFlat {
			bright = 1.2
		}
		base := int32(len(vs))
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
			vs = append(vs, zVert{x: q[0], y: q[1], z: p.Dot(viewDir) + zf.bias, n: zf.vn[vi],
				u: p.Dot(zf.tAx) * zf.sc, v: -p.Dot(zf.bAx) * zf.sc,
				mr: ao * bright * gr, mg: ao * bright * (0.04 + 0.96*gr), mb: ao * bright * (0.12 + 0.88*gr) * gr, a: f.Alpha * va})
		}
		for t := 1; t+1 < len(f.P); t++ {
			a, b, c := vs[base], vs[base+int32(t)], vs[base+int32(t)+1]
			area := (b.x-a.x)*(c.y-a.y) - (b.y-a.y)*(c.x-a.x)
			if math.Abs(area) < 1e-9 {
				continue
			}
			tr := zTri{a: base, b: base + int32(t), c: base + int32(t) + 1, face: int32(fi), inv: 1 / area,
				x0: int32(math.Max(0, math.Floor(math.Min(a.x, math.Min(b.x, c.x))))),
				x1: int32(math.Min(float64(W-1), math.Ceil(math.Max(a.x, math.Max(b.x, c.x))))),
				y0: int32(math.Max(0, math.Floor(math.Min(a.y, math.Min(b.y, c.y))))),
				y1: int32(math.Min(float64(H-1), math.Ceil(math.Max(a.y, math.Max(b.y, c.y)))))}
			if tr.x0 > tr.x1 || tr.y0 > tr.y1 {
				continue
			}
			if zf.opaque {
				tris = append(tris, tr)
			} else {
				trans = append(trans, tr)
			}
		}
	}
	bary := func(t *zTri, px, py float64) (float64, float64, float64) {
		a, b, c := &vs[t.a], &vs[t.b], &vs[t.c]
		w0 := ((b.x-px)*(c.y-py) - (b.y-py)*(c.x-px)) * t.inv
		w1 := ((c.x-px)*(a.y-py) - (c.y-py)*(a.x-px)) * t.inv
		return w0, w1, 1 - w0 - w1
	}

	zParallel(H, func(lo, hi int) {
		for ti := range tris {
			yield()
			t := &tris[ti]
			y0, y1 := max(int(t.y0), lo), min(int(t.y1), hi-1)
			if y0 > y1 {
				continue
			}
			a, b, c := &vs[t.a], &vs[t.b], &vs[t.c]

			for y := y0; y <= y1; y++ {
				py := float64(y) + 0.5
				lo, hi := float64(t.x0), float64(t.x1)+1

				ok := true
				for k := 0; k < 3 && ok; k++ {
					var A, B float64
					switch k {
					case 0:
						A, B = (b.y-c.y)*t.inv, (b.x*(c.y-py)-(b.y-py)*c.x)*t.inv
					case 1:
						A, B = (c.y-a.y)*t.inv, (c.x*(a.y-py)-(c.y-py)*a.x)*t.inv
					default:
						A, B = (a.y-b.y)*t.inv, (a.x*(b.y-py)-(a.y-py)*b.x)*t.inv
					}

					switch {
					case A > 1e-12:
						lo = math.Max(lo, (-1e-7-B)/A)
					case A < -1e-12:
						hi = math.Min(hi, (-1e-7-B)/A)
					default:
						if B < -1e-7 {
							ok = false
						}
					}
				}
				if !ok {
					continue
				}
				x0 := max(int(t.x0), int(math.Ceil(lo-0.5)))
				x1 := min(int(t.x1), int(math.Floor(hi-0.5)))
				row := y * W
				for x := x0; x <= x1; x++ {
					px := float64(x) + 0.5
					w0 := ((b.x-px)*(c.y-py) - (b.y-py)*(c.x-px)) * t.inv
					w1 := ((c.x-px)*(a.y-py) - (c.y-py)*(a.x-px)) * t.inv
					w2 := 1 - w0 - w1
					if w0 < -1e-6 || w1 < -1e-6 || w2 < -1e-6 {
						continue
					}
					z := float32(a.z*w0 + b.z*w1 + c.z*w2)
					i := row + x
					if z > zb.dep[i] {
						zb.dep[i] = z
						zb.id[i] = int32(ti) + 1
					}
				}
			}
		}
	})

	shade := func(t *zTri, w0, w1, w2 float64) (float32, float32, float32, float32, V3) {
		a, b, c := &vs[t.a], &vs[t.b], &vs[t.c]
		zf := &fs[t.face]
		f := zf.f
		n := V3{a.n.X*w0 + b.n.X*w1 + c.n.X*w2, a.n.Y*w0 + b.n.Y*w1 + c.n.Y*w2, a.n.Z*w0 + b.n.Z*w1 + c.n.Z*w2}.Norm()
		col := f.C
		mat := f.M
		if f.Glow {
			mat = MatFlat
		} else {
			col = zLight(col, n, light, f.M)
		}
		tr, tg, tb := texSample(matPixels(mat), a.u*w0+b.u*w1+c.u*w2, a.v*w0+b.v*w1+c.v*w2, mat == MatFlat)
		r := float32(tr * clamp01(col.R*(a.mr*w0+b.mr*w1+c.mr*w2)))
		g := float32(tg * clamp01(col.G*(a.mg*w0+b.mg*w1+c.mg*w2)))
		bb := float32(tb * clamp01(col.B*(a.mb*w0+b.mb*w1+c.mb*w2)))
		return r, g, bb, float32(a.a*w0 + b.a*w1 + c.a*w2), n
	}
	for mt := Mat(0); mt < NumMats; mt++ {
		matPixels(mt)
	}
	zParallel(H, func(lo, hi int) {
		for y := lo; y < hi; y++ {
			yield()
			for x := 0; x < W; x++ {
				i := y*W + x
				id := zb.id[i]
				if id == 0 {
					continue
				}
				t := &tris[id-1]
				w0, w1, w2 := bary(t, float64(x)+0.5, float64(y)+0.5)
				r, g, b, _, n := shade(t, w0, w1, w2)
				zb.col[i*4], zb.col[i*4+1], zb.col[i*4+2], zb.col[i*4+3] = r, g, b, 1
				if fs[t.face].f.Glow {
					n = V3{}
				}
				zb.nrm[i*3], zb.nrm[i*3+1], zb.nrm[i*3+2] = float32(n.X), float32(n.Y), float32(n.Z)
			}
		}
	})

	sort.SliceStable(trans, func(i, j int) bool { return fs[trans[i].face].depth < fs[trans[j].face].depth })
	for ti := range trans {
		t := &trans[ti]
		a, b, c := &vs[t.a], &vs[t.b], &vs[t.c]
		for y := int(t.y0); y <= int(t.y1); y++ {
			for x := int(t.x0); x <= int(t.x1); x++ {
				w0, w1, w2 := bary(t, float64(x)+0.5, float64(y)+0.5)
				if w0 < -1e-7 || w1 < -1e-7 || w2 < -1e-7 {
					continue
				}
				i := y*W + x
				if float32(a.z*w0+b.z*w1+c.z*w2) <= zb.dep[i] {
					continue
				}
				r, g, bb, al, _ := shade(t, w0, w1, w2)
				da := zb.col[i*4+3]
				oa := al + da*(1-al)
				if oa > 0 {
					zb.col[i*4] = (r*al + zb.col[i*4]*da*(1-al)) / oa
					zb.col[i*4+1] = (g*al + zb.col[i*4+1]*da*(1-al)) / oa
					zb.col[i*4+2] = (bb*al + zb.col[i*4+2]*da*(1-al)) / oa
				}
				zb.col[i*4+3] = oa
			}
		}
	}

	zParallel(H-1, func(lo, hi int) {
		for y := lo; y < hi; y++ {
			for x := 0; x < W-1; x++ {
				i := y*W + x
				if zb.id[i] == 0 || zb.nrm[i*3]+zb.nrm[i*3+1]+zb.nrm[i*3+2] == 0 {
					continue
				}
				for _, j := range [2]int{i + 1, i + W} {
					if zb.id[j] == 0 || zb.nrm[j*3]+zb.nrm[j*3+1]+zb.nrm[j*3+2] == 0 {
						continue
					}
					d := zb.nrm[i*3]*zb.nrm[j*3] + zb.nrm[i*3+1]*zb.nrm[j*3+1] + zb.nrm[i*3+2]*zb.nrm[j*3+2]
					if d < 0.86 && math.Abs(float64(zb.dep[i]-zb.dep[j])) < 0.03 {
						s := float32(math.Min(1, (0.86-float64(d))*4))
						zb.edge[i] = max(zb.edge[i], s)
						if j == i+1 {
							zb.edge[j] = max(zb.edge[j], s)
						}
					}
				}
			}
		}
	})
	zParallel(H, func(lo, hi int) {
		for i := lo * W; i < hi*W; i++ {
			a := zb.col[i*4+3]
			if a <= 0 {
				continue
			}
			k := 1 - 0.3*zb.edge[i]
			for c := 0; c < 3; c++ {
				zr.pix[i*4+c] = byte(math.Min(255, float64(zb.col[i*4+c]*k*a*255)))
			}
			zr.pix[i*4+3] = byte(math.Min(255, float64(a*255)))
			if zb.id[i] != 0 {
				dd := byte(math.Min(255, math.Max(0, (float64(zb.dep[i])-dmin)/drange*255)))
				zr.dpx[i*4], zr.dpx[i*4+1], zr.dpx[i*4+2], zr.dpx[i*4+3] = dd, dd, dd, 255
			}
		}
	})
	return zr
}

func zbufUpload(big, dep *ebiten.Image, zr *zRaster, W, H int) {
	ci := ebiten.NewImageWithOptions(image.Rect(0, 0, W, H), &ebiten.NewImageOptions{Unmanaged: true})
	ci.WritePixels(zr.pix)
	big.DrawImage(ci, nil)
	ci.Deallocate()
	dep.WritePixels(zr.dpx)
}

func zLight(c RGB, n, light V3, mt Mat) RGB {
	d := math.Max(0, n.Dot(light))
	sky := 0.5 + 0.5*n.Z
	amb := 0.38 + 0.14*sky
	col := RGB{
		c.R * (amb*0.9 + 0.74*d*1.14),
		c.G * (amb*0.97 + 0.74*d*1.0),
		c.B * (amb*1.12 + 0.74*d*0.82),
	}
	if hdModels && light == unitLight {
		// units: warm bounce from the ground on down-facing surfaces, and a rim light on surfaces
		// that turn away from the camera, so that a model reads against the terrain
		g := 0.5 - 0.5*n.Z
		col = RGB{col.R + c.R*0.08*g, col.G + c.G*0.06*g, col.B + c.B*0.03*g}
		rim := 1 - math.Max(0, n.Dot(viewDir))
		rim = rim * rim * rim * 0.28 * (0.35 + 0.65*clamp01(n.Z+0.6))
		col = RGB{col.R + rim*(0.45+0.55*c.R), col.G + rim*(0.47+0.53*c.G), col.B + rim*(0.52+0.48*c.B)}
	}
	if hdModels && mt == MatPaint {

		hv := light.Add(viewDir).Norm()
		sp := zPow16(math.Max(0, n.Dot(hv))) * 0.32
		col = RGB{col.R + sp*(0.45+0.55*c.R), col.G + sp*(0.45+0.55*c.G), col.B + sp*(0.45+0.55*c.B)}
	}
	if hdModels && (mt == MatMetal || mt == MatPanel || mt == MatCeramic) {
		hv := light.Add(viewDir).Norm()
		sp := zPow16(math.Max(0, n.Dot(hv))) * zPow16(math.Max(0, n.Dot(hv))) * 0.55
		col = RGB{col.R + sp*(0.3+0.7*c.R), col.G + sp*0.97*(0.3+0.7*c.G), col.B + sp*0.9*(0.3+0.7*c.B)}
	}
	return col
}

func texSample(t *image.RGBA, u, v float64, flat bool) (float64, float64, float64) {
	if flat {
		return 1, 1, 1
	}
	u -= 0.5
	v -= 0.5
	x0, y0 := math.Floor(u), math.Floor(v)
	fx, fy := u-x0, v-y0
	at := func(x, y int) (float64, float64, float64) {
		x &= texN - 1
		y &= texN - 1
		o := y*t.Stride + x*4
		return float64(t.Pix[o]) / 255, float64(t.Pix[o+1]) / 255, float64(t.Pix[o+2]) / 255
	}
	ix, iy := int(x0), int(y0)
	r00, g00, b00 := at(ix, iy)
	r10, g10, b10 := at(ix+1, iy)
	r01, g01, b01 := at(ix, iy+1)
	r11, g11, b11 := at(ix+1, iy+1)
	l := func(a, b, c, d float64) float64 { return (a*(1-fx)+b*fx)*(1-fy) + (c*(1-fx)+d*fx)*fy }
	return l(r00, r10, r01, r11), l(g00, g10, g01, g11), l(b00, b10, b01, b11)
}

func zPow16(x float64) float64 {
	x *= x
	x *= x
	x *= x
	return x * x
}

// zbufLowZoom: at or below this zoom sprites skip supersampling and drop
// detail faces smaller than a pixel.
const zbufLowZoom = 0.75

// zTiny reports whether a face projects to less than about one pixel.
func zTiny(ps []V3, toScr func(V3) [2]float64) bool {
	a := toScr(ps[0])
	x0, x1, y0, y1 := a[0], a[0], a[1], a[1]
	for _, p := range ps[1:] {
		q := toScr(p)
		x0, x1 = math.Min(x0, q[0]), math.Max(x1, q[0])
		y0, y1 = math.Min(y0, q[1]), math.Max(y1, q[1])
	}
	return x1-x0 < 1 && y1-y0 < 1
}

// zYielder returns a cheap check that, for an async bake on a single thread
// (the browser), sleeps briefly every few milliseconds so frames keep
// drawing while a large sprite rasterises.
func zYielder(on bool) func() {
	if !on || runtime.GOMAXPROCS(0) != 1 {
		return func() {}
	}
	last := time.Now()
	n := 0
	return func() {
		n++
		if n&63 != 0 {
			return
		}
		if time.Since(last) > 4*time.Millisecond {
			time.Sleep(time.Millisecond)
			last = time.Now()
		}
	}
}
