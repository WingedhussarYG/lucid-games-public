package main

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// 깊이 버퍼 그리기(4.8): 유닛 모형을 CPU에서 픽셀마다 깊이를 비교해 그린다.
// 부품 순서로 겹침을 정하던 방식은 고리·머리칼·갑옷 판처럼 서로 파고드는 부품에서 뒤쪽 면이 앞으로 비쳤다.
// 정렬 순서는 그대로 두고, 거의 같은 깊이(eps 안)에서는 나중에 그린 면이 이긴다(장식 면이 묻히지 않게).

// matTexCPU: 재질 텍스처의 CPU 사본(initTextures에서 채운다)
var matTexCPU [NumMats]*image.RGBA

type swRaster struct {
	w, h int
	col  []byte // 미리 곱한 RGBA(바로 그림으로 올린다)
	z    []float32
	dep  []byte  // 후처리용 깊이 그림(회색 RGBA)
	eps  float64 // 입체 면끼리의 깊이 여유
	// decEps: 직접 붙인 장식 면(문장·띠·앞섶)의 깊이 여유. 몸 곡면 바로 안쪽에 붙은 장식도 보이게 넉넉히
	decEps float64
}

func newSWRaster(w, h int, eps float64) *swRaster {
	r := &swRaster{w: w, h: h, col: make([]byte, w*h*4), z: make([]float32, w*h), dep: make([]byte, w*h*4), eps: eps, decEps: eps}
	for i := range r.z {
		r.z[i] = float32(math.Inf(-1))
	}
	return r
}

// tri는 삼각형 하나를 그린다. d는 카메라 쪽 깊이(클수록 앞), dd는 후처리용 0~1 깊이.
// 속성(깊이·텍스처 좌표·색)은 화면에서 선형이므로 평면 식으로 미리 바꿔 두고, 줄마다 덮는 x 구간만 돈다.
func (r *swRaster) tri(a, b, c *ebiten.Vertex, da, db, dc, dda, ddb, ddc float32, tex *image.RGBA, epsF float64) {
	eps := float32(epsF)
	ax, ay := float64(a.DstX), float64(a.DstY)
	bx, by := float64(b.DstX), float64(b.DstY)
	cx, cy := float64(c.DstX), float64(c.DstY)
	area := (bx-ax)*(cy-ay) - (by-ay)*(cx-ax)
	if math.Abs(area) < 1e-9 {
		return
	}
	y0 := int(math.Max(0, math.Floor(math.Min(ay, math.Min(by, cy)))))
	y1 := int(math.Min(float64(r.h-1), math.Ceil(math.Max(ay, math.Max(by, cy)))))
	xl := math.Max(0, math.Floor(math.Min(ax, math.Min(bx, cx))))
	xr := math.Min(float64(r.w-1), math.Ceil(math.Max(ax, math.Max(bx, cx))))
	if xl > xr || y0 > y1 {
		return
	}
	inv := 1 / area
	// 무게 w1(b 쪽), w2(c 쪽)의 x·y 기울기: w1 = ((x-ax)*(cy-ay) - (y-ay)*(cx-ax))/area
	w1x, w1y := (cy-ay)*inv, -(cx-ax)*inv
	w2x, w2y := -(by-ay)*inv, (bx-ax)*inv
	// 속성 평면: v(x,y) = va + (vb-va)*w1 + (vc-va)*w2
	type plane struct{ gx, gy, c float64 }
	mk := func(va, vb, vc float32) plane {
		db1, dc1 := float64(vb-va), float64(vc-va)
		gx := db1*w1x + dc1*w2x
		gy := db1*w1y + dc1*w2y
		return plane{gx, gy, float64(va) - gx*ax - gy*ay}
	}
	pD := mk(da, db, dc)
	pDD := mk(dda, ddb, ddc)
	pU := mk(a.SrcX, b.SrcX, c.SrcX)
	pV := mk(a.SrcY, b.SrcY, c.SrcY)
	pR := mk(a.ColorR, b.ColorR, c.ColorR)
	pG := mk(a.ColorG, b.ColorG, c.ColorG)
	pB := mk(a.ColorB, b.ColorB, c.ColorB)
	pA := mk(a.ColorA, b.ColorA, c.ColorA)
	opaque := a.ColorA >= 0.995 && b.ColorA >= 0.995 && c.ColorA >= 0.995
	pix := tex.Pix
	// 세 변의 안쪽 판정식 e(x,y) = ex*x + ey*y + e0 >= 0 (면적 부호로 맞춘다)
	type edge struct{ ex, ey, e0 float64 }
	sg := 1.0
	if area < 0 {
		sg = -1
	}
	mkE := func(px, py, qx, qy float64) edge {
		// (q-p) × (x-p)
		return edge{-(qy - py) * sg, (qx - px) * sg, ((qy-py)*px - (qx-px)*py) * sg}
	}
	es := [3]edge{mkE(ax, ay, bx, by), mkE(bx, by, cx, cy), mkE(cx, cy, ax, ay)}
	const tol = 1e-7
	for y := y0; y <= y1; y++ {
		py := float64(y) + 0.5
		lo, hi := xl+0.5, xr+0.5
		ok := true
		for _, e := range es {
			k := e.ey*py + e.e0
			switch {
			case e.ex > 1e-12:
				lo = math.Max(lo, (-k-tol)/e.ex)
			case e.ex < -1e-12:
				hi = math.Min(hi, (-k-tol)/e.ex)
			default:
				if k < -tol {
					ok = false
				}
			}
		}
		if !ok {
			continue
		}
		xa := int(math.Ceil(lo - 0.5))
		xb := int(math.Floor(hi - 0.5))
		if xa < int(xl) {
			xa = int(xl)
		}
		if xb > int(xr) {
			xb = int(xr)
		}
		if xa > xb {
			continue
		}
		px := float64(xa) + 0.5
		d := float32(pD.gx*px + pD.gy*py + pD.c)
		// 텍스처 좌표는 음수가 되지 않게 크게 밀어 둔다(내림 대신 정수 변환)
		u := float32(pU.gx*px+pU.gy*py+pU.c) + 64*texN
		v := float32(pV.gx*px+pV.gy*py+pV.c) + 64*texN
		cr := float32(pR.gx*px + pR.gy*py + pR.c)
		cg := float32(pG.gx*px + pG.gy*py + pG.c)
		cb := float32(pB.gx*px + pB.gy*py + pB.c)
		ca := float32(pA.gx*px + pA.gy*py + pA.c)
		dd := float32(pDD.gx*px + pDD.gy*py + pDD.c)
		dgx, ugx, vgx := float32(pD.gx), float32(pU.gx), float32(pV.gx)
		rgx, ggx, bgx, agx, ddgx := float32(pR.gx), float32(pG.gx), float32(pB.gx), float32(pA.gx), float32(pDD.gx)
		row := y * r.w
		for x := xa; x <= xb; x++ {
			i := row + x
			if d >= r.z[i]-eps {
				k := ((int(v)&(texN-1))*texN + int(u)&(texN-1)) * 4
				o := i * 4
				if opaque {
					r.col[o] = to8(float32(pix[k]) * cr)
					r.col[o+1] = to8(float32(pix[k+1]) * cg)
					r.col[o+2] = to8(float32(pix[k+2]) * cb)
					r.col[o+3] = 255
					if d > r.z[i] {
						r.z[i] = d
					}
					g := to8(dd * 255)
					r.dep[o], r.dep[o+1], r.dep[o+2], r.dep[o+3] = g, g, g, 255
				} else if al := ca * float32(pix[k+3]) / 255; al > 0 {
					k1 := 1 - al
					r.col[o] = to8(float32(pix[k])*cr*al + float32(r.col[o])*k1)
					r.col[o+1] = to8(float32(pix[k+1])*cg*al + float32(r.col[o+1])*k1)
					r.col[o+2] = to8(float32(pix[k+2])*cb*al + float32(r.col[o+2])*k1)
					r.col[o+3] = to8(al*255 + float32(r.col[o+3])*k1)
				}
			}
			d += dgx
			u += ugx
			v += vgx
			cr += rgx
			cg += ggx
			cb += bgx
			ca += agx
			dd += ddgx
		}
	}
}

// to8: 0~255 실수를 바이트로(넘치면 자른다)
func to8(v float32) byte {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return byte(v + 0.5)
}

// images는 색 그림을 에비텐 그림으로 올리고 깊이 그림 바이트를 돌려준다.
func (r *swRaster) images() (*ebiten.Image, []byte) {
	img := ebiten.NewImageWithOptions(image.Rect(0, 0, r.w, r.h), &ebiten.NewImageOptions{Unmanaged: true})
	img.WritePixels(r.col)
	return img, r.dep
}

// shadowMask는 그림자 다각형들을 한 번에 채운 덮개 그림(검정, 알파=덮임)을 만든다.
// 면마다 벡터 경로로 채우던 것보다 훨씬 빠르다(뒤에서 흐리게 하므로 계단은 보이지 않는다).
type shadowMask struct {
	w, h int
	a    []byte
}

func newShadowMask(w, h int) *shadowMask { return &shadowMask{w: w, h: h, a: make([]byte, w*h)} }

func (s *shadowMask) poly(pts [][2]float64) {
	for i := 1; i+1 < len(pts); i++ {
		s.tri(pts[0], pts[i], pts[i+1])
	}
}

func (s *shadowMask) tri(p0, p1, p2 [2]float64) {
	ax, ay, bx, by, cx, cy := p0[0], p0[1], p1[0], p1[1], p2[0], p2[1]
	area := (bx-ax)*(cy-ay) - (by-ay)*(cx-ax)
	if math.Abs(area) < 1e-12 {
		return
	}
	sg := 1.0
	if area < 0 {
		sg = -1
	}
	type edge struct{ ex, ey, e0 float64 }
	mkE := func(px, py, qx, qy float64) edge {
		return edge{-(qy - py) * sg, (qx - px) * sg, ((qy-py)*px - (qx-px)*py) * sg}
	}
	es := [3]edge{mkE(ax, ay, bx, by), mkE(bx, by, cx, cy), mkE(cx, cy, ax, ay)}
	y0 := max(0, int(math.Floor(math.Min(ay, math.Min(by, cy)))))
	y1 := min(s.h-1, int(math.Ceil(math.Max(ay, math.Max(by, cy)))))
	xl := max(0, int(math.Floor(math.Min(ax, math.Min(bx, cx)))))
	xr := min(s.w-1, int(math.Ceil(math.Max(ax, math.Max(bx, cx)))))
	for y := y0; y <= y1; y++ {
		py := float64(y) + 0.5
		lo, hi := float64(xl)+0.5, float64(xr)+0.5
		ok := true
		for _, e := range es {
			k := e.ey*py + e.e0
			switch {
			case e.ex > 1e-12:
				lo = math.Max(lo, -k/e.ex)
			case e.ex < -1e-12:
				hi = math.Min(hi, -k/e.ex)
			default:
				if k < 0 {
					ok = false
				}
			}
		}
		if !ok {
			continue
		}
		xa := max(xl, int(math.Ceil(lo-0.5)))
		xb := min(xr, int(math.Floor(hi-0.5)))
		row := s.a[y*s.w:]
		for x := xa; x <= xb; x++ {
			row[x] = 255
		}
	}
}

// image는 덮개를 에비텐 그림(미리 곱한 검정)으로 올린다.
func (s *shadowMask) image() *ebiten.Image {
	b := make([]byte, s.w*s.h*4)
	for i, v := range s.a {
		b[i*4+3] = v
	}
	img := ebiten.NewImageWithOptions(image.Rect(0, 0, s.w, s.h), &ebiten.NewImageOptions{Unmanaged: true})
	img.WritePixels(b)
	return img
}
