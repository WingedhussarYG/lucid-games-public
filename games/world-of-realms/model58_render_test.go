package main

// 표시 서버가 없는 개발 환경의 모형 검수. 게임과 같은 텍스처 생성기·면 조명·
// 깊이 래스터라이저를 사용하되 GPU 후처리와 실제 게임 화면은 재현하지 않는다.

import (
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func renderModelCPU58(m *Mesh, scale float64) *image.RGBA {
	for mat := Mat(0); mat < NumMats; mat++ {
		if matTexCPU[mat] == nil {
			matTexCPU[mat] = buildTexture(mat)
		}
	}
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	minD, maxD := math.Inf(1), math.Inf(-1)
	for _, pt := range m.Parts {
		for _, f := range pt.F {
			for _, p := range f.P {
				x, y := projIso(p)
				minX, minY = math.Min(minX, x), math.Min(minY, y)
				maxX, maxY = math.Max(maxX, x), math.Max(maxY, y)
				d := p.Dot(viewDir)
				minD, maxD = math.Min(minD, d), math.Max(maxD, d)
			}
		}
	}
	if math.IsInf(minX, 0) {
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	const ss = 3
	w := max(1, int(math.Ceil((maxX-minX)*scale+8)))
	h := max(1, int(math.Ceil((maxY-minY)*scale+8)))
	ox, oy := -minX*scale+4, -minY*scale+4
	r := newSWRaster(w*ss, h*ss, .004)
	r.decEps = .016
	light := lightDir
	if m.Unit {
		light = unitLight
	}
	parts := append([]*Part(nil), m.Parts...)
	sort.SliceStable(parts, func(i, j int) bool { return parts[i].Layer < parts[j].Layer })
	type vkey struct{ x, y, z, g int32 }
	qk := func(p V3, g int32) vkey {
		return vkey{int32(math.Round(p.X * 2e4)), int32(math.Round(p.Y * 2e4)), int32(math.Round(p.Z * 2e4)), g}
	}
	vnIdx := map[vkey][]V3{}
	for _, pt := range parts {
		for _, f := range pt.F {
			if f.SG == 0 || len(f.P) < 3 {
				continue
			}
			n := faceNormal(f.P)
			for _, p := range f.P {
				k := qk(p, f.SG)
				vnIdx[k] = append(vnIdx[k], n)
			}
		}
	}
	shade := func(c RGB, n V3, mat Mat) RGB {
		d := math.Max(0, n.Dot(light))
		amb := .38 + .14*(.5+.5*n.Z)
		out := RGB{c.R * (amb*.9 + .74*d*1.14), c.G * (amb*.97 + .74*d), c.B * (amb*1.12 + .74*d*.82)}
		if hdModels && (mat == MatMetal || mat == MatMail) {
			hv := light.Add(viewDir).Norm()
			sp := math.Pow(math.Max(0, n.Dot(hv)), 18) * .65
			if mat == MatMail {
				sp = math.Pow(math.Max(0, n.Dot(hv)), 6) * .3
			}
			out.R, out.G, out.B = out.R+sp, out.G+sp*.97, out.B+sp*.9
		}
		if m.Unit && hdModels {
			rim := math.Pow(1-clamp01(n.Dot(viewDir)), 3) * .3
			out.R += (c.R*.5 + .1) * rim
			out.G += (c.G*.5 + .12) * rim
			out.B += (c.B*.5 + .16) * rim
		}
		return out
	}
	for _, pt := range parts {
		for _, f := range pt.F {
			if len(f.P) < 3 {
				continue
			}
			n0 := faceNormal(f.P)
			flip, n := n0.Dot(viewDir) < 0, n0
			if flip {
				n = n.Mul(-1)
			}
			var tAx, bAx V3
			if math.Abs(n.Z) > .92 {
				tAx, bAx = v3(.7071, -.7071, 0), v3(.7071, .7071, 0)
			} else {
				tAx = v3(0, 0, 1).Cross(n).Norm()
				bAx = n.Cross(tAx).Norm()
			}
			mat := f.M
			if f.Glow {
				mat = MatFlat
			}
			sc := float64(texN) / matScale[mat]
			vs := make([]ebiten.Vertex, len(f.P))
			dz, ddz := make([]float32, len(f.P)), make([]float32, len(f.P))
			for i, p := range f.P {
				col := f.C
				if !f.Glow {
					vn := n
					if f.SG != 0 {
						var sum V3
						for _, nn := range vnIdx[qk(p, f.SG)] {
							if nn.Dot(n0) > .5 {
								sum = sum.Add(nn)
							}
						}
						if sum.Len() > 1e-9 {
							vn = sum.Norm()
							if flip {
								vn = vn.Mul(-1)
							}
						}
					}
					col = shade(col, vn, f.M)
				}
				x, y := projIso(p)
				va, ao, gr := 1.0, 1.0, 1.0
				if f.VA != nil {
					va = f.VA[i]
				}
				if !f.Glow {
					ao = .7 + .3*clamp01(p.Z/.4)
				}
				if wallMats[f.M] {
					gr = 1 - .22*clamp01(1-p.Z/.3)
				}
				bright := ternF(mat == MatFlat, 1, 1.2)
				u, v := p.Dot(tAx)*sc, -p.Dot(bAx)*sc
				if mat == MatFlat {
					u, v = 64, 64
				}
				vs[i] = ebiten.Vertex{DstX: float32((x*scale + ox) * ss), DstY: float32((y*scale + oy) * ss), SrcX: float32(u), SrcY: float32(v),
					ColorR: float32(clamp01(col.R * ao * bright * gr)), ColorG: float32(clamp01(col.G * ao * bright * (.04 + .96*gr))), ColorB: float32(clamp01(col.B * ao * bright * (.12 + .88*gr) * gr)), ColorA: float32(f.Alpha * va)}
				dz[i] = float32(p.Dot(viewDir))
				ddz[i] = float32((p.Dot(viewDir) - minD) / math.Max(.01, maxD-minD))
			}
			for i := 1; i+1 < len(vs); i++ {
				r.tri(&vs[0], &vs[i], &vs[i+1], dz[0], dz[i], dz[i+1], ddz[0], ddz[i], ddz[i+1], matTexCPU[mat], ternF(f.Dec, r.decEps, r.eps))
			}
		}
	}
	// 게임과 같은 3배 샘플을 평균한다. GPU 윤곽·차폐·색 보정은 적용하지 않는다.
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			for c := 0; c < 4; c++ {
				n := 0
				for dy := 0; dy < ss; dy++ {
					for dx := 0; dx < ss; dx++ {
						n += int(r.col[((y*ss+dy)*r.w+x*ss+dx)*4+c])
					}
				}
				out.Pix[y*out.Stride+x*4+c] = byte((n + ss*ss/2) / (ss * ss))
			}
		}
	}
	return out
}

func TestRenderModelSheets58(t *testing.T) {
	dir := os.Getenv("REALMS_ART58_DIR")
	if dir == "" {
		t.Skip("set REALMS_ART58_DIR to export CPU model inspection images")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	type item struct {
		File, Label, Civ, Kind string
		ID, Age, View          int
		Scale                  float64
	}
	var items []item
	write := func(m *Mesh, it item) {
		im := renderModelCPU58(m, it.Scale)
		f, err := os.Create(filepath.Join(dir, it.File))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(f, im)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		items = append(items, it)
	}
	set := os.Getenv("REALMS_ART58_SET")
	if set != "barns" {
		for _, row := range []struct {
			civ string
			ids []int
		}{{"portugal", []int{1001, 1003, 1004, 1006}}, {"angkor_realm", []int{1120, 1122}}, {"england", []int{8, 530}},
			{"osman", []int{46, 557}}, {"norse", []int{692, 694}}, {"mexica", []int{725, 726}},
			{"tawantin", []int{879, 881, 185}}, {"comuni", []int{866, 868}}, {"slavia", []int{876, 878}},
			{"maghreb", []int{1007, 1009, 1010, 1012}}, {"abyssinia", []int{1016, 1018}}, {"manden", []int{1013, 1015}},
			{"irrawaddy", []int{1126, 1128}}, {"nusantara", []int{1123, 1125}}, {"daiviet", []int{1129, 1131}},
			{"zipa", []int{2586, 2587}}, {"denmark", []int{2711, 2712}}, {"heptarchy", []int{2705, 2706}}, {"gothia", []int{2708, 2709}},
			{"hindsultan", []int{1744, 1746}}, {"zhongyuan", []int{1904, 1907}}, {"caowei", []int{1942}},
			{"bohemia", []int{1704, 1706}}, {"shuhan", []int{1962, 1980}}} {
			c := GD.CivByKey[row.civ]
			for _, id := range row.ids {
				u := GD.Units[id]
				scale := 4.5
				if u.Cat == "ship" {
					scale = 2.6
				}
				for view, angle := range []float64{.4, 2.2} {
					write(unitMesh(u, c, playerColors[0], angle, 0, 0), item{File: fmt.Sprintf("unit-%d-%d.png", id, view), Label: u.Name, Civ: c.Key, Kind: "unit", ID: id, View: view, Scale: scale})
				}
			}
		}
	}
	if set != "units" {
		for _, c := range GD.Civs {
			for age := 0; age < 4; age++ {
				write(buildingMesh(BNursery, c, playerColors[0], age), item{File: fmt.Sprintf("barn-%s-%d.png", c.Key, age), Label: BNursery.Name(), Civ: c.Key, Kind: "barn", Age: age, Scale: 1.8})
			}
			write(buildingMesh(BHouse, c, playerColors[0], 2), item{File: fmt.Sprintf("house-%s.png", c.Key), Label: BHouse.Name(), Civ: c.Key, Kind: "house", Age: 2, Scale: 1.8})
		}
	}
	b, err := json.MarshalIndent(items, "", "  ")
	if err == nil {
		err = os.WriteFile(filepath.Join(dir, "manifest.json"), b, 0644)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("saved %d CPU model inspection renders to %s; no game screenshot or GPU post-processing", len(items), dir)
}
