package main

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// 미리 구워 둔 효과 그림: 불꽃 애니메이션 8장, 부드러운 연기 덩어리, 둥근 빛.
// 처음 쓸 때 한 번만 만들고(합쳐서 100KB 남짓), 그 뒤에는 그림을 붙이기만 한다.

const (
	flameW, flameH = 40, 72
	flameFrames    = 8
	puffN          = 64
)

var (
	flameImgs [flameFrames]*ebiten.Image
	puffImg   *ebiten.Image
	glowImg   *ebiten.Image
)

func fxHash(x, y, s int) float64 {
	h := uint32(x*374761393 + y*668265263 + s*2147483647)
	h = (h ^ (h >> 13)) * 1274126177
	return float64(h^(h>>16)) / 4294967295.0
}

// 주기적 값 노이즈(세로로 흘러 올라가는 불꽃 결)
func fxNoise(x, y float64, period, seed int) float64 {
	x0, y0 := math.Floor(x), math.Floor(y)
	fx, fy := x-x0, y-y0
	sx, sy := fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	at := func(i, j int) float64 { return fxHash(((i%period)+period)%period, j, seed) }
	ix, iy := int(x0), int(y0)
	a := at(ix, iy) + (at(ix+1, iy)-at(ix, iy))*sx
	b := at(ix, iy+1) + (at(ix+1, iy+1)-at(ix, iy+1))*sx
	return a + (b-a)*sy
}

func initFX() {
	if puffImg != nil {
		return
	}
	for f := 0; f < flameFrames; f++ {
		img := image.NewRGBA(image.Rect(0, 0, flameW, flameH))
		ph := float64(f) / flameFrames
		for y := 0; y < flameH; y++ {
			v := 1 - float64(y)/float64(flameH-1) // 0 아래 ~ 1 위
			for x := 0; x < flameW; x++ {
				u := (float64(x) - float64(flameW-1)/2) / (float64(flameW) / 2)
				// 위로 흐르는 결: 프레임마다 아래로 밀어 위로 오르는 것처럼
				n := fxNoise(u*2.2+3, v*4.5-ph*4.5, 64, f%2)*0.6 + fxNoise(u*5+7, v*9-ph*9, 64, 3)*0.4
				sway := math.Sin(v*3.2+ph*2*math.Pi) * 0.12 * v
				// 둥근 몸통 위로 갈라진 혀: 아래는 넓고 위는 노이즈로 들쭉날쭉
				width := (0.95 - 0.55*v) * (0.8 + 0.35*n)
				d := math.Abs(u-sway) / math.Max(0.02, width)
				body := clamp01((1-d)*2.2) * clamp01((1-v)*1.9+n*0.9-0.75)
				in := math.Pow(clamp01(body), 0.9)
				if in <= 0 {
					continue
				}
				// 색: 진홍 → 주황 → 노랑 → 흰빛 속
				var c RGB
				switch {
				case in < 0.4:
					c = hexc(0x9a1e08).Mix(hexc(0xe0501a), in/0.4)
				case in < 0.8:
					c = hexc(0xe0501a).Mix(hexc(0xff9a28), (in-0.4)/0.4)
				default:
					c = hexc(0xff9a28).Mix(hexc(0xffd870), (in-0.8)/0.2)
				}
				a := clamp01(in * 1.6)
				img.SetRGBA(x, y, color.RGBA{uint8(c.R * a * 255), uint8(c.G * a * 255), uint8(c.B * a * 255), uint8(a * 255)})
			}
		}
		flameImgs[f] = ebiten.NewImageFromImage(img)
	}
	// 연기 덩어리: 가장자리가 울퉁불퉁한 부드러운 원
	p := image.NewRGBA(image.Rect(0, 0, puffN, puffN))
	g := image.NewRGBA(image.Rect(0, 0, puffN, puffN))
	for y := 0; y < puffN; y++ {
		for x := 0; x < puffN; x++ {
			dx, dy := (float64(x)-31.5)/31.5, (float64(y)-31.5)/31.5
			r := math.Hypot(dx, dy)
			ang := math.Atan2(dy, dx)
			edge := 0.78 + 0.18*fxNoise((ang+math.Pi)/(2*math.Pi)*8, 0.5, 8, 9)
			a := clamp01((edge - r) / 0.35)
			a *= 0.75 + 0.25*fxNoise(float64(x)/9, float64(y)/9, 64, 5)
			v := 0.92 - 0.25*clamp01(r) // 가운데가 밝다
			p.SetRGBA(x, y, color.RGBA{uint8(v * a * 255), uint8(v * a * 255), uint8(v * a * 255), uint8(a * 255)})
			ga := math.Pow(clamp01(1-r), 2)
			g.SetRGBA(x, y, color.RGBA{uint8(ga * 255), uint8(ga * 255), uint8(ga * 255), uint8(ga * 255)})
		}
	}
	puffImg = ebiten.NewImageFromImage(p)
	glowImg = ebiten.NewImageFromImage(g)
}

// drawFlame: 불꽃 한 무더기(아래 가운데가 sx,sy). h는 화면 픽셀 높이.
func drawFlame(dst *ebiten.Image, sx, sy, h, phase float64, alpha float32) {
	initFX()
	f := int(phase*12) % flameFrames
	if f < 0 {
		f += flameFrames
	}
	sc := h / flameH
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-flameW/2, -flameH)
	op.GeoM.Scale(sc*(1.35+0.12*math.Sin(phase*7)), sc)
	op.GeoM.Translate(sx, sy)
	op.ColorScale.ScaleAlpha(alpha)
	dst.DrawImage(flameImgs[f], op)
	// 속불: 작게 겹쳐 더하기 혼합으로 밝힌다
	op2 := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op2.GeoM.Translate(-flameW/2, -flameH)
	op2.GeoM.Scale(sc*0.85, sc*0.6)
	op2.GeoM.Translate(sx, sy)
	op2.ColorScale.ScaleAlpha(alpha * 0.45)
	op2.Blend = ebiten.BlendLighter
	dst.DrawImage(flameImgs[(f+3)%flameFrames], op2)
}

// drawPuff: 연기 덩어리(반지름 rad 화면 px, 밝기 v, 불투명도 a)
func drawPuff(dst *ebiten.Image, sx, sy, rad, v, a float64) {
	initFX()
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-puffN/2, -puffN/2)
	op.GeoM.Scale(rad*2/puffN, rad*2/puffN)
	op.GeoM.Translate(sx, sy)
	op.ColorScale.Scale(float32(v), float32(v*0.97), float32(v*0.94), 1)
	op.ColorScale.ScaleAlpha(float32(a))
	dst.DrawImage(puffImg, op)
}

// drawGlow: 둥근 빛(더하기 혼합)
func drawGlow(dst *ebiten.Image, sx, sy, rad float64, c RGB, a float64) {
	initFX()
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-puffN/2, -puffN/2)
	op.GeoM.Scale(rad*2/puffN, rad*2/puffN*0.6)
	op.GeoM.Translate(sx, sy)
	op.ColorScale.Scale(float32(c.R*a), float32(c.G*a), float32(c.B*a), float32(a))
	op.Blend = ebiten.BlendLighter
	dst.DrawImage(glowImg, op)
}

// drawShadowBlob: 검은 타원 그늘(가장자리가 부드럽다). rx, ry는 화면 픽셀 반지름.
func drawShadowBlob(dst *ebiten.Image, sx, sy, rx, ry, a float64) {
	initFX()
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-puffN/2, -puffN/2)
	op.GeoM.Scale(rx*2/puffN, ry*2/puffN)
	op.GeoM.Translate(sx, sy)
	op.ColorScale.Scale(0, 0, 0, float32(a))
	dst.DrawImage(glowImg, op)
}
