package main

import (
	"image"
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// 재질 텍스처를 코드로 생성한다(이미지 파일 없음).
// 밝기 무늬와 은은한 색 얼룩을 담고, 면 색과 곱해서 쓴다(평균 밝기 약 0.8).

type Mat uint8

const (
	MatFlat    Mat = iota
	MatStone       // 쌓은 돌(불규칙 블록)
	MatCut         // 다듬은 큰 석재
	MatBrick       // 붉은 벽돌
	MatPlaster     // 회벽(얼룩)
	MatPlank       // 세로 판자
	MatLog         // 가로 통나무
	MatTile        // 기와(줄 무늬 + 반원)
	MatSlate       // 슬레이트·너와
	MatThatch      // 초가
	MatMud         // 진흙 미장
	MatMarble      // 대리석
	MatLeaf        // 나뭇잎
	MatRock        // 바위
	MatMetal       // 금속
	MatCloth       // 천
	MatFur         // 털
	MatBark        // 나무껍질
	MatSkin        // 피부
	MatGround      // 흙바닥(경작지·토대)
	MatMail        // 사슬 갑옷(엇갈린 고리)
	NumMats
)

const texN = 256

var matTex [NumMats]*ebiten.Image

func texRand(seed int64) *rand.Rand { return rand.New(rand.NewSource(seed)) }

// 타일링되는 값 노이즈(cells: 한 변의 격자 수)
func tnoise(r *rand.Rand, cells int) func(x, y float64) float64 {
	g := make([]float64, cells*cells)
	for i := range g {
		g[i] = r.Float64()
	}
	return func(x, y float64) float64 {
		x = x / texN * float64(cells)
		y = y / texN * float64(cells)
		x0, y0 := int(math.Floor(x)), int(math.Floor(y))
		fx, fy := x-float64(x0), y-float64(y0)
		at := func(i, j int) float64 { return g[((j%cells+cells)%cells)*cells+(i%cells+cells)%cells] }
		sx, sy := fx*fx*(3-2*fx), fy*fy*(3-2*fy)
		a := at(x0, y0) + (at(x0+1, y0)-at(x0, y0))*sx
		b := at(x0, y0+1) + (at(x0+1, y0+1)-at(x0, y0+1))*sx
		return a + (b-a)*sy
	}
}

func fbm(r *rand.Rand) func(x, y float64) float64 {
	n1, n2, n3, n4 := tnoise(r, 4), tnoise(r, 8), tnoise(r, 16), tnoise(r, 64)
	return func(x, y float64) float64 {
		return n1(x, y)*0.4 + n2(x, y)*0.3 + n3(x, y)*0.2 + n4(x, y)*0.1
	}
}

type texel struct{ v, r, g, b float64 } // 밝기와 색 배율

type texBuf struct {
	img *image.RGBA
}

func (t *texBuf) set(x, y int, v float64, tint [3]float64) {
	v = math.Max(0.18, math.Min(1.08, v))
	c := func(k float64) uint8 { return uint8(math.Max(0, math.Min(255, v*k*236))) }
	t.img.SetRGBA((x%texN+texN)%texN, (y%texN+texN)%texN, color.RGBA{c(tint[0]), c(tint[1]), c(tint[2]), 255})
}

var noTint = [3]float64{1, 1, 1}

// blockWall: 줄눈이 있는 블록 벽(돌·벽돌). 블록마다 밝기·색이 조금씩 다르고 윗변은 밝고 아랫변은 어둡다.
func blockWall(t *texBuf, r *rand.Rand, rowH int, colW func(row int) int, mortar float64, jitter, hue float64, irregular bool) {
	nz := fbm(r)
	fine := tnoise(r, 128)
	rows := texN / rowH
	type blk struct{ v, h float64 }
	blocks := map[[2]int]blk{}
	get := func(row, col int) blk {
		k := [2]int{row, col}
		if b, ok := blocks[k]; ok {
			return b
		}
		b := blk{0.82 + (r.Float64()-0.5)*jitter, (r.Float64() - 0.5) * hue}
		blocks[k] = b
		return b
	}
	for y := 0; y < texN; y++ {
		row := y / rowH
		cw := colW(row % rows)
		off := (row % 2) * cw / 2
		if irregular {
			off = (row * 37) % cw
		}
		for x := 0; x < texN; x++ {
			xx := (x + off) % texN
			col := xx / cw
			ly, lx := y%rowH, xx%cw
			b := get(row%rows, col)
			v := b.v + (nz(float64(x), float64(y))-0.5)*0.22 + (fine(float64(x), float64(y))-0.5)*0.14
			tint := [3]float64{1 + b.h, 1, 1 - b.h*0.8}
			// 블록 모서리 깎임: 위·왼쪽은 빛, 아래·오른쪽은 그늘
			edge := 2
			if irregular {
				edge = 2 + (row*3+col)%2
			}
			switch {
			case ly < edge || lx < 1:
				v = mortar + (fine(float64(x), float64(y))-0.5)*0.12
				tint = [3]float64{1.02, 1, 0.96}
			case ly < edge+2:
				v += 0.12
			case lx < 3:
				v += 0.07
			case ly >= rowH-2:
				v -= 0.13
			case lx >= cw-2:
				v -= 0.08
			}
			// 가끔 금
			if !irregular && (row*7+col*13)%11 == 0 && math.Abs(float64(lx)-float64(cw)/2-float64(ly)*0.6) < 0.7 {
				v -= 0.2
			}
			t.set(x, y, v, tint)
		}
	}
}

func buildTexture(m Mat) *image.RGBA {
	t := &texBuf{img: image.NewRGBA(image.Rect(0, 0, texN, texN))}
	r := texRand(int64(m)*7919 + 17)
	nz := fbm(r)
	fine := tnoise(r, 128)
	mid := tnoise(r, 32)
	switch m {
	case MatStone:
		blockWall(t, r, 22, func(row int) int { return []int{30, 36, 42, 28, 34, 40}[row%6] }, 0.46, 0.34, 0.12, true)
	case MatCut:
		blockWall(t, r, 32, func(row int) int { return 64 }, 0.6, 0.16, 0.06, false)
	case MatBrick:
		blockWall(t, r, 11, func(row int) int { return 26 }, 0.7, 0.32, 0.18, false)
	case MatMarble:
		for y := 0; y < texN; y++ {
			for x := 0; x < texN; x++ {
				fx, fy := float64(x), float64(y)
				v := 0.95 + (nz(fx, fy)-0.5)*0.1
				vein := math.Sin((fx+fy*0.4+nz(fx, fy)*180)*0.05) * 0.5
				if math.Abs(vein) < 0.035 {
					v -= 0.14
				}
				if y%128 < 1 || (x+(y/128)*64)%128 < 1 {
					v -= 0.18
				}
				t.set(x, y, v, [3]float64{1.0, 0.99, 0.97})
			}
		}
	case MatPlaster, MatMud:
		amp := 0.16
		if m == MatMud {
			amp = 0.28
		}
		for y := 0; y < texN; y++ {
			for x := 0; x < texN; x++ {
				fx, fy := float64(x), float64(y)
				v := 0.9 + (nz(fx, fy)-0.5)*amp + (fine(fx, fy)-0.5)*0.08
				// 빗물 자국(세로 얼룩)
				streak := mid(fx*3, fy*0.15)
				v -= math.Max(0, streak-0.62) * 0.35
				tint := [3]float64{1 + (mid(fx, fy)-0.5)*0.06, 1, 1 - (mid(fx, fy)-0.5)*0.06}
				if m == MatMud {
					// 흙벽: 짚 섞임
					if fine(fx*2, fy*0.5) > 0.86 {
						v += 0.12
					}
				} else if nz(fx+500, fy) > 0.74 {
					// 회벽이 떨어져 벽돌이 드러난 곳
					if (y/7+x/16)%2 == 0 && y%7 > 0 && x%16 > 0 {
						v, tint = 0.72, [3]float64{1.12, 0.86, 0.74}
					} else {
						v, tint = 0.6, [3]float64{1.05, 0.95, 0.85}
					}
				}
				t.set(x, y, v, tint)
			}
		}
	case MatPlank:
		for y := 0; y < texN; y++ {
			for x := 0; x < texN; x++ {
				fx, fy := float64(x), float64(y)
				board := x / 21
				lx := x % 21
				shade := float64((board*37)%13) / 13
				grain := math.Sin(fy*0.22+float64(board)*1.7+nz(fx*3, fy*0.5)*9) * 0.07
				v := 0.7 + shade*0.16 + grain + (fine(fx, fy*0.2)-0.5)*0.14
				if lx == 0 {
					v = 0.32
				} else if lx == 1 || lx == 20 {
					v -= 0.12
				}
				if (y+board*53)%96 == 0 {
					v = 0.4 // 판자 이음매
				}
				// 못
				if (lx == 10) && ((y+board*53)%96 == 5 || (y+board*53)%96 == 90) {
					v = 0.3
				}
				// 옹이
				kx, ky := float64(board*21+10), float64((board*71)%texN)
				if d := math.Hypot(fx-kx, (fy-ky)*0.6); d < 3.5 {
					v -= (3.5 - d) * 0.06
				}
				t.set(x, y, v, [3]float64{1.04, 1, 0.94})
			}
		}
	case MatLog:
		for y := 0; y < texN; y++ {
			for x := 0; x < texN; x++ {
				fx, fy := float64(x), float64(y)
				ly := y % 21
				c := math.Sin(float64(ly) / 21 * math.Pi)
				v := 0.42 + c*0.46 + (nz(fx, fy)-0.5)*0.14 + math.Sin(fx*0.12+float64(y/21)*2.3+nz(fx, fy)*4)*0.04
				if ly == 0 {
					v = 0.22
				}
				t.set(x, y, v, [3]float64{1.05, 1, 0.92})
			}
		}
	case MatTile:
		// 기와: 줄마다 반원형 끝, 장마다 색이 조금씩 다르다
		for y := 0; y < texN; y++ {
			for x := 0; x < texN; x++ {
				row := y / 16
				ly := y % 16
				off := (row % 2) * 10
				col := (x + off) / 20
				lx := (x + off) % 20
				cx := float64(lx) - 10
				arc := math.Sqrt(math.Max(0, 100-cx*cx)) / 10
				h := float64((row*31+col*17)%23)/23 - 0.5
				v := 0.6 + arc*0.32 + (nz(float64(x), float64(y))-0.5)*0.16 + h*0.12
				if float64(ly) > 12+arc*3 {
					v -= 0.3
				}
				if lx == 0 {
					v -= 0.18
				}
				t.set(x, y, v, [3]float64{1 + h*0.1, 1, 1 - h*0.08})
			}
		}
	case MatSlate:
		blockWall(t, r, 13, func(row int) int { return 18 + row%3*2 }, 0.32, 0.36, 0.08, false)
	case MatThatch:
		for y := 0; y < texN; y++ {
			for x := 0; x < texN; x++ {
				fx, fy := float64(x), float64(y)
				strand := fine(fx*2.5, fy*0.12)
				layer := y % 28
				v := 0.52 + strand*0.42 + (nz(fx, fy)-0.5)*0.16
				if layer > 23 {
					v -= 0.24 * float64(layer-23) / 4
				}
				if layer < 2 {
					v += 0.08
				}
				t.set(x, y, v, [3]float64{1.06, 1, 0.86})
			}
		}
	case MatLeaf:
		for y := 0; y < texN; y++ {
			for x := 0; x < texN; x++ {
				fx, fy := float64(x), float64(y)
				// 잎 덩어리: 작은 잎 모양 밝은 점과 깊은 그늘
				l := fine(fx*2, fy*2)
				cl := mid(fx, fy)
				v := 0.45 + (l-0.5)*0.75 + (cl-0.5)*0.4
				if l > 0.72 {
					v += 0.12
				}
				if cl < 0.3 {
					v -= 0.15
				}
				tint := [3]float64{1 - (cl-0.5)*0.2, 1, 1 - (l-0.5)*0.3}
				t.set(x, y, v, tint)
			}
		}
	case MatRock:
		for y := 0; y < texN; y++ {
			for x := 0; x < texN; x++ {
				fx, fy := float64(x), float64(y)
				v := 0.72 + (nz(fx, fy)-0.5)*0.5 + (fine(fx, fy)-0.5)*0.2
				if math.Abs(math.Sin(fx*0.06+nz(fx, fy)*10)) < 0.04 || math.Abs(math.Sin(fy*0.09+nz(fy, fx)*8)) < 0.03 {
					v -= 0.3
				}
				lich := mid(fx+90, fy)
				tint := noTint
				if lich > 0.72 {
					tint = [3]float64{0.95, 1.05, 0.9}
				}
				t.set(x, y, v, tint)
			}
		}
	case MatMetal:
		for y := 0; y < texN; y++ {
			for x := 0; x < texN; x++ {
				fx, fy := float64(x), float64(y)
				v := 0.84 + (fine(fx*0.15, fy*3)-0.5)*0.22 + (nz(fx, fy)-0.5)*0.08
				if (x/32+y/32)%2 == 0 && x%32 == 16 && y%32 == 16 {
					v = 1.05 // 리벳
				}
				t.set(x, y, v, [3]float64{0.98, 1, 1.03})
			}
		}
	case MatCloth:
		for y := 0; y < texN; y++ {
			for x := 0; x < texN; x++ {
				fx, fy := float64(x), float64(y)
				v := 0.84 + (nz(fx, fy)-0.5)*0.22
				if (x+y)%3 == 0 {
					v -= 0.05
				}
				// 주름
				v += math.Sin(fx*0.08+nz(fx, fy)*5) * 0.06
				t.set(x, y, v, noTint)
			}
		}
	case MatFur:
		for y := 0; y < texN; y++ {
			for x := 0; x < texN; x++ {
				fx, fy := float64(x), float64(y)
				v := 0.7 + (fine(fx*4, fy*0.7)-0.5)*0.5 + (mid(fx, fy)-0.5)*0.15
				t.set(x, y, v, noTint)
			}
		}
	case MatBark:
		for y := 0; y < texN; y++ {
			for x := 0; x < texN; x++ {
				fx, fy := float64(x), float64(y)
				v := 0.58 + (fine(fx*3.5, fy*0.25)-0.5)*0.7
				if fine(fx*3.5, fy*0.25) < 0.3 {
					v -= 0.15
				}
				t.set(x, y, v, [3]float64{1.04, 1, 0.94})
			}
		}
	case MatSkin:
		for y := 0; y < texN; y++ {
			for x := 0; x < texN; x++ {
				v := 0.9 + (nz(float64(x), float64(y))-0.5)*0.08
				t.set(x, y, v, noTint)
			}
		}
	case MatMail:
		// 엇갈려 엮인 고리: 고리 둘레는 밝고 가운데·틈은 어둡다(위쪽이 더 밝다)
		for y := 0; y < texN; y++ {
			for x := 0; x < texN; x++ {
				row := y / 6
				cx := float64((x+(row%2)*4)%8) - 3.5
				cy := float64(y%6) - 2.5
				d := math.Sqrt(cx*cx + cy*cy*1.4)
				ring := math.Exp(-(d - 2.7) * (d - 2.7) / 1.1)
				v := 0.5 + 0.5*ring
				if cy < 0 {
					v += 0.1 * ring
				}
				v += (nz(float64(x), float64(y)) - 0.5) * 0.08
				t.set(x, y, v, [3]float64{0.98, 1, 1.03})
			}
		}
	case MatGround:
		for y := 0; y < texN; y++ {
			for x := 0; x < texN; x++ {
				fx, fy := float64(x), float64(y)
				v := 0.78 + (nz(fx, fy)-0.5)*0.3 + (fine(fx, fy)-0.5)*0.2
				if fine(fx*2, fy*2) > 0.85 {
					v -= 0.18 // 돌 부스러기 그늘
				}
				t.set(x, y, v, [3]float64{1.03, 1, 0.95})
			}
		}
	default:
		for i := range t.img.Pix {
			t.img.Pix[i] = 255
		}
	}
	return t.img
}

func initTextures() {
	for m := Mat(0); m < NumMats; m++ {
		img := buildTexture(m)
		matTexCPU[m] = img
		matTex[m] = ebiten.NewImageFromImage(img)
	}
}

// 재질별 텍스처 반복 크기(월드 단위). 작을수록 무늬가 촘촘하다.
var matScale = [NumMats]float64{
	MatFlat: 1, MatStone: 1.5, MatCut: 2.2, MatBrick: 1.3, MatPlaster: 2.6, MatPlank: 1.5, MatLog: 1.2,
	MatTile: 1.3, MatSlate: 1.3, MatThatch: 1.6, MatMud: 2.6, MatMarble: 2.6, MatLeaf: 0.9, MatRock: 1.4,
	MatMetal: 0.7, MatCloth: 0.8, MatFur: 0.6, MatBark: 0.8, MatSkin: 1, MatGround: 2.4, MatMail: 0.42,
}
