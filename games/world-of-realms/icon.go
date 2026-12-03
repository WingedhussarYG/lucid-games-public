package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
)

// 게임 아이콘: 남색 바탕 위 붉은 밀랍 인장, 그 위에 돋을새김한 금빛 성탑과 깃발.
// 중세 문서의 봉인을 본뜬 독자 문양으로, 모두 코드로 그린다.

// iconShade: (x,y)∈[0,1]² 한 점의 색(투명 포함). small이면 작은 크기용으로 단순화한다.
func iconShade(x, y float64, small bool) (r, g, b, a float64) {
	// 둥근 사각 바탕
	rr := 0.2
	dx := math.Max(math.Abs(x-0.5)-(0.5-rr), 0)
	dy := math.Max(math.Abs(y-0.5)-(0.5-rr), 0)
	dBox := math.Hypot(dx, dy) - rr // 0 안쪽이 음수
	if dBox > 0 {
		return 0, 0, 0, 0
	}
	// 남색 바탕: 위가 조금 밝다
	t := y
	r, g, b, a = 0.12-0.05*t, 0.15-0.06*t, 0.27-0.1*t, 1
	// 금테
	if !small && dBox > -0.035 && dBox < -0.018 {
		r, g, b = 0.78, 0.62, 0.3
	}
	// 밀랍 인장: 가장자리가 울퉁불퉁한 원
	cx, cy := 0.5, 0.52
	ang := math.Atan2(y-cy, x-cx)
	d := math.Hypot(x-cx, y-cy)
	wob := 0.012*math.Sin(ang*7+0.6) + 0.008*math.Sin(ang*11+2.1) + 0.006*math.Sin(ang*17)
	R := 0.375 + wob
	if small {
		R = 0.4
	}
	if d > R {
		// 인장 그림자(오른쪽 아래로 비낀 부드러운 원)
		ds := math.Hypot(x-cx-0.012, y-cy-0.022) - R
		if ds < 0.03 {
			k := 0.55 + 0.45*math.Max(0, ds)/0.03
			r, g, b = r*k, g*k, b*k
		}
		return r, g, b, 1
	}
	// 밀랍 색: 위왼쪽에서 빛
	light := 0.5 + 0.5*((cx-x)*0.8+(cy-y)*1.0)/R
	wr, wg, wb := 0.55+0.22*light, 0.07+0.05*light, 0.08+0.04*light
	// 눌린 가장자리(두툼한 테두리)와 안쪽 오목한 원판
	inner := R * 0.78
	switch {
	case d > inner+0.03:
		k := (d - inner - 0.03) / (R - inner - 0.03)
		wr, wg, wb = wr*(1.05-0.25*k), wg*(1.05-0.25*k), wb*(1.05-0.25*k)
	case d > inner:
		// 오목한 원판의 테(빛 반대편이 밝다)
		s := 0.75 + 0.45*((x-cx)*0.8+(y-cy))/R
		wr, wg, wb = wr*s, wg*s, wb*s
	default:
		wr, wg, wb = wr*0.86, wg*0.86, wb*0.86
	}
	r, g, b = wr, wg, wb
	if !small {
		// 안쪽 구슬 테두리
		step := 2 * math.Pi / 30
		a0 := math.Floor((ang+math.Pi)/step)*step + step/2 - math.Pi
		br := inner - 0.022
		if math.Hypot(x-(cx+br*math.Cos(a0)), y-(cy+br*math.Sin(a0))) < 0.0095 {
			r, g, b = r*1.3, g*1.25, b*1.25
		}
	}
	// 금빛 성탑
	if gold, edge := iconTower(x, y, small); gold {
		gr, gg, gb := 0.95, 0.76, 0.32
		// 위에서 아래로, 왼쪽에서 오른쪽으로 어두워지는 금속 느낌
		k := 1.08 - 0.3*(y-0.3)/0.5 - 0.25*(x-0.42)/0.16
		k = math.Max(0.6, math.Min(1.15, k))
		gr, gg, gb = gr*k, gg*k, gb*k
		if edge {
			gr, gg, gb = gr*0.62, gg*0.55, gb*0.45
		} else if !small {
			// 돋을새김: 왼쪽 위 가장자리는 밝게, 오른쪽 아래 가장자리는 어둡게
			e := 0.007
			if in, _ := iconTower(x-e, y-e, false); !in {
				gr, gg, gb = math.Min(1, gr*1.25+0.05), math.Min(1, gg*1.25+0.05), math.Min(1, gb*1.3+0.05)
			} else if in, _ := iconTower(x+e, y+e, false); !in {
				gr, gg, gb = gr*0.6, gg*0.52, gb*0.42
			}
		}
		r, g, b = gr, gg, gb
	} else if !small {
		// 성탑이 밀랍에 드리운 그림자
		if in, _ := iconTower(x-0.012, y-0.016, false); in && d < R {
			r, g, b = r*0.7, g*0.7, b*0.7
		}
	}
	return r, g, b, 1
}

// iconTower: 성탑·깃발 실루엣 안인지와 그 안의 어두운 선(문·창·돌줄)인지
func iconTower(x, y float64, small bool) (in, dark bool) {
	// 몸통(아래가 조금 넓은 탑)
	top, bot := 0.37, 0.75
	if y >= top && y <= bot {
		hw := 0.105 + 0.03*(y-top)/(bot-top)
		if math.Abs(x-0.5) <= hw {
			in = true
		}
	}
	// 받침(땅)
	if y > 0.73 && y <= 0.78 && math.Abs(x-0.5) <= 0.19 {
		in = true
	}
	// 성가퀴: 세 개의 돌출
	if y >= 0.3 && y < 0.37 {
		for _, mx := range []float64{0.41, 0.5, 0.59} {
			if math.Abs(x-mx) <= 0.032 {
				in = true
			}
		}
	}
	if y >= 0.35 && y < 0.39 && math.Abs(x-0.5) <= 0.125 {
		in = true // 성가퀴 띠
	}
	// 깃대와 깃발
	if math.Abs(x-0.5) <= 0.009 && y >= 0.13 && y < 0.31 {
		in = true
	}
	if x >= 0.5 && x <= 0.68 {
		u := (x - 0.5) / 0.18
		wave := 0.012 * math.Sin(u*math.Pi*2)
		fy0, fy1 := 0.14+wave, 0.22+wave-0.03*u // 끝으로 가며 좁아지는 깃발
		if y >= fy0 && y <= fy1 {
			in = true
		}
	}
	if !in {
		return false, false
	}
	// 아치 문
	if math.Abs(x-0.5) < 0.045 && y > 0.61 && y <= 0.75 {
		if y > 0.655 || math.Hypot(x-0.5, y-0.655) < 0.045 {
			return true, true
		}
	}
	if small {
		return true, false
	}
	// 화살 창
	if math.Abs(x-0.5) < 0.012 && y > 0.45 && y < 0.53 {
		return true, true
	}
	// 돌줄(가로 줄눈)
	for _, ly := range []float64{0.44, 0.56} {
		if math.Abs(y-ly) < 0.005 {
			return true, true
		}
	}
	return true, false
}

// appIcon: size×size 아이콘(4×4 표본으로 매끈하게)
func appIcon(size int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	small := size <= 24
	const ss = 4
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			var sr, sg, sb, sa float64
			for j := 0; j < ss; j++ {
				for i := 0; i < ss; i++ {
					x := (float64(px) + (float64(i)+0.5)/ss) / float64(size)
					y := (float64(py) + (float64(j)+0.5)/ss) / float64(size)
					r, g, b, a := iconShade(x, y, small)
					sr += r * a
					sg += g * a
					sb += b * a
					sa += a
				}
			}
			n := float64(ss * ss)
			if sa == 0 {
				continue
			}
			c := func(v float64) uint8 { return uint8(math.Max(0, math.Min(255, v*255+0.5))) }
			img.SetNRGBA(px, py, color.NRGBA{c(sr / sa), c(sg / sa), c(sb / sa), c(sa / n)})
		}
	}
	return img
}

// windowIcons: 창 아이콘(여러 크기)
func windowIcons() []image.Image {
	var out []image.Image
	for _, s := range []int{16, 32, 48, 64, 128, 256} {
		out = append(out, appIcon(s))
	}
	return out
}

// writeIcons: 패키징용 PNG를 dir에 저장한다(icon-16.png … icon-1024.png).
func writeIcons(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, s := range []int{16, 24, 32, 48, 64, 128, 256, 512, 1024} {
		f, err := os.Create(filepath.Join(dir, "icon-"+strconv.Itoa(s)+".png"))
		if err != nil {
			return err
		}
		err = png.Encode(f, appIcon(s))
		f.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
