package main

import (
	"math"
	"math/rand"
)

func sfTexture(t *texBuf, m Mat, r *rand.Rand, nz, fine func(x, y float64) float64) bool {
	switch m {
	case MatPanel:
		sfTexPanel(t, r, nz, fine)
	case MatCeramic:
		sfTexCeramic(t, r, nz, fine)
	case MatFerro:
		sfTexFerro(t, r, nz, fine)
	case MatGrate:
		for y := 0; y < texN; y++ {
			for x := 0; x < texN; x++ {
				fx, fy := float64(x), float64(y)
				v := 0.9 + (nz(fx, fy)-0.5)*0.1
				lx, ly := x%64, y%64
				switch {
				case lx < 3 || ly < 3 || lx > 60 || ly > 60:
					v = 0.95
				case (ly-3)%8 < 3:
					v = 0.32 + (fine(fx, fy)-0.5)*0.08
				case (ly-3)%8 == 3:
					v = 1.02
				}
				t.set(x, y, v, [3]float64{0.97, 1, 1.03})
			}
		}
	case MatGlass:
		for y := 0; y < texN; y++ {
			for x := 0; x < texN; x++ {
				fx, fy := float64(x), float64(y)
				lx, ly := x%32, y%48
				v := 0.62 + 0.18*(1-float64(ly)/48) + (nz(fx, fy)-0.5)*0.06
				if math.Mod(fx+fy*0.6, 96) < 14 {
					v += 0.2
				}
				if lx < 2 || ly < 2 {
					v = 0.4
				}
				t.set(x, y, v, [3]float64{0.92, 1, 1.1})
			}
		}
	case MatChitin:
		for y := 0; y < texN; y++ {
			for x := 0; x < texN; x++ {
				fx, fy := float64(x), float64(y)

				b := math.Mod(fy+12*math.Sin(fx*2*math.Pi/128)+nz(fx, fy)*10, 32)
				v := 0.7 + 0.32*(b/32)
				if b > 29 {
					v = 0.42
				}
				v += (fine(fx*1.5, fy*1.5) - 0.5) * 0.08
				if fine(fx*3, fy*3) > 0.93 {
					v += 0.15
				}
				t.set(x, y, v, [3]float64{1.03, 0.98, 1.0})
			}
		}
	case MatCrystal:
		pts := sfTexPoints(r, 26)
		for y := 0; y < texN; y++ {
			for x := 0; x < texN; x++ {
				i, d1, d2 := sfTexVoronoi(pts, float64(x), float64(y))
				v := 0.72 + 0.3*pts[i][2]
				if d2-d1 < 2.5 {
					v = 1.06
				}
				if fine(float64(x)*4, float64(y)*4) > 0.97 {
					v = 1.08
				}
				t.set(x, y, v, [3]float64{0.96, 1, 1.06})
			}
		}
	case MatScrap:
		sfTexScrap(t, r, nz)
	default:
		return false
	}
	return true
}

func sfTexPanel(t *texBuf, r *rand.Rand, nz, fine func(x, y float64) float64) {

	rowH := []int{48, 64, 32, 64, 48}
	type pl struct{ x0, x1, y0, y1 int }
	var pls []pl
	y0 := 0
	for i := 0; y0 < texN; i++ {
		h := rowH[i%len(rowH)]
		if y0+h > texN {
			h = texN - y0
		}
		x0 := (i * 37) % 64
		for x0 < texN+64 {
			w := []int{64, 96, 128, 48}[r.Intn(4)]
			pls = append(pls, pl{x0, x0 + w, y0, y0 + h})
			x0 += w
		}
		y0 += h
	}
	pv := make([]float64, len(pls))
	vent := make([]bool, len(pls))
	for i := range pv {
		pv[i] = (r.Float64() - 0.5) * 0.12
		vent[i] = r.Float64() < 0.12
	}
	for y := 0; y < texN; y++ {
		for x := 0; x < texN; x++ {
			fx, fy := float64(x), float64(y)
			v := 0.86 + (nz(fx, fy)-0.5)*0.08 + (fine(fx*2, fy*2)-0.5)*0.04
			for i, q := range pls {
				xx := x
				if xx < q.x0 {
					xx += texN
				}
				if xx < q.x0 || xx >= q.x1 || y < q.y0 || y >= q.y1 {
					continue
				}
				lx, ly := xx-q.x0, y-q.y0
				w, h := q.x1-q.x0, q.y1-q.y0
				v += pv[i]
				switch {
				case lx < 2 || ly < 2:
					v = 0.5
				case ly < 4 || lx < 4:
					v += 0.1
				case ly > h-3 || lx > w-3:
					v -= 0.08
				}
				if (lx == 6 || lx == w-7) && (ly == 6 || ly == h-7) {
					v = 1.05
				}

				v -= 0.1 * math.Max(0, 1-float64(ly)/20) * nz(fx*3, 0)
				if vent[i] && lx > 10 && lx < w-10 && ly > 10 && ly < h-10 && (ly/4)%2 == 0 {
					v -= 0.22
				}
				break
			}
			t.set(x, y, v, [3]float64{0.98, 1, 1.03})
		}
	}
}

func sfTexCeramic(t *texBuf, r *rand.Rand, nz, fine func(x, y float64) float64) {
	hatch := [][4]int{}
	for i := 0; i < 3; i++ {
		x0, y0 := r.Intn(200), r.Intn(200)
		hatch = append(hatch, [4]int{x0, y0, x0 + 24 + r.Intn(24), y0 + 16 + r.Intn(16)})
	}
	for y := 0; y < texN; y++ {
		for x := 0; x < texN; x++ {
			fx, fy := float64(x), float64(y)
			lx, ly := (x+((y/128)%2)*64)%128, y%128
			v := 0.92 - 0.08*float64(ly)/128 + (nz(fx, fy)-0.5)*0.04 + (fine(fx, fy)-0.5)*0.02
			if lx < 1 || ly < 1 {
				v = 0.66
			} else if ly < 3 {
				v += 0.06
			}
			for _, h := range hatch {
				if (x == h[0] || x == h[2]) && y >= h[1] && y <= h[3] || (y == h[1] || y == h[3]) && x >= h[0] && x <= h[2] {
					v = 0.7
				}
			}
			t.set(x, y, v, [3]float64{1.0, 1.0, 1.02})
		}
	}
}

func sfTexFerro(t *texBuf, r *rand.Rand, nz, fine func(x, y float64) float64) {

	crack := map[[2]int]bool{}
	for i := 0; i < 7; i++ {
		x, y := float64(r.Intn(texN)), float64(r.Intn(texN))
		a := r.Float64() * 6.28
		for k := 0; k < 60; k++ {
			a += (r.Float64() - 0.5) * 0.8
			x, y = x+math.Cos(a), y+math.Sin(a)
			crack[[2]int{(int(x) + texN) % texN, (int(y) + texN) % texN}] = true
		}
	}
	for y := 0; y < texN; y++ {
		for x := 0; x < texN; x++ {
			fx, fy := float64(x), float64(y)
			v := 0.82 + (nz(fx, fy)-0.5)*0.22 + (fine(fx*2, fy*2)-0.5)*0.1
			if x%64 < 1 || y%64 < 1 {
				v -= 0.18
			}
			v -= 0.12 * math.Max(0, nz(fx*4, 3)-0.55) * (1 - float64(y%64)/64)
			if crack[[2]int{x, y}] {
				v -= 0.25
			}
			if fine(fx*3, fy*3) > 0.94 {
				v -= 0.12
			}
			t.set(x, y, v, [3]float64{1.0, 0.99, 0.96})
		}
	}
}

func sfTexScrap(t *texBuf, r *rand.Rand, nz func(x, y float64) float64) {
	type pl struct {
		x0, y0, x1, y1 int
		v, rust        float64
	}
	var pls []pl
	for i := 0; i < 40; i++ {
		x0, y0 := r.Intn(texN), r.Intn(texN)
		pls = append(pls, pl{x0, y0, x0 + 30 + r.Intn(70), y0 + 24 + r.Intn(60), (r.Float64() - 0.5) * 0.2, r.Float64()})
	}
	for y := 0; y < texN; y++ {
		for x := 0; x < texN; x++ {
			fx, fy := float64(x), float64(y)
			v := 0.8 + (nz(fx, fy)-0.5)*0.2
			rust := nz(fx*2, fy*2)
			tint := [3]float64{1, 1, 1}
			for i := len(pls) - 1; i >= 0; i-- {
				q := pls[i]
				xx, yy := x, y
				if xx < q.x0 {
					xx += texN
				}
				if yy < q.y0 {
					yy += texN
				}
				if xx >= q.x0 && xx < q.x1 && yy >= q.y0 && yy < q.y1 {
					v += q.v
					lx, ly := xx-q.x0, yy-q.y0
					if lx < 2 || ly < 2 || lx > q.x1-q.x0-3 || ly > q.y1-q.y0-3 {
						v -= 0.25
					}
					if (lx == 5 || lx == q.x1-q.x0-6) && ly%10 == 5 {
						v = 1.02
					}
					rust = rust*0.6 + q.rust*0.4
					break
				}
			}
			if rust > 0.55 {
				k := math.Min(1, (rust-0.55)*3)
				tint = [3]float64{1 + 0.25*k, 1 - 0.05*k, 1 - 0.35*k}
				v -= 0.08 * k
			}
			t.set(x, y, v, tint)
		}
	}
}

func sfTexPoints(r *rand.Rand, n int) [][3]float64 {
	var p [][3]float64
	for i := 0; i < n; i++ {
		p = append(p, [3]float64{r.Float64() * texN, r.Float64() * texN, r.Float64()})
	}
	return p
}

func sfTexVoronoi(pts [][3]float64, x, y float64) (int, float64, float64) {
	best, d1, d2 := 0, 1e9, 1e9
	for i, p := range pts {
		for oy := -1.0; oy <= 1; oy++ {
			for ox := -1.0; ox <= 1; ox++ {
				dx, dy := x-(p[0]+ox*texN), y-(p[1]+oy*texN)
				d := math.Sqrt(dx*dx + dy*dy)
				if d < d1 {
					d2, d1, best = d1, d, i
				} else if d < d2 {
					d2 = d
				}
			}
		}
	}
	return best, d1, d2
}
