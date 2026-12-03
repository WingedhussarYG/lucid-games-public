package main

import (
	"math/rand"
	"sort"
)

const continentWidth, continentHeight = 256, 160

var continentKinds = []string{"무작위(전체)", "긴 대륙", "산맥과 내해", "쌍대륙", "여러 대륙", "고대의 세계", "이계 대륙"}
var continentSizes = []int{36, 60, 84}

type ContinentTerrain struct {
	Env      string
	Coastal  bool
	Landmass int
	Sea      []int
	Projects []ColonyProject
}
type ContinentWorld struct {
	Version       int
	Kind          int
	Width, Height int
	Cells         []int16
	Regions       []GxRegion
	Terrain       []ContinentTerrain
	NextBattle    uint64
	Resolved      map[uint64]bool

	Tmpl  int `json:",omitempty"`
	Tmpl2 int `json:",omitempty"`
	Var   int `json:",omitempty"`
}

func continentNoise(seed uint64, x, y int) int {
	h := seed + uint64(x)*0x9e3779b185ebca87 + uint64(y)*0xc2b2ae3d27d4eb4f
	h = (h ^ (h >> 30)) * 0xbf58476d1ce4e5b9
	h = (h ^ (h >> 27)) * 0x94d049bb133111eb
	return int((h ^ (h >> 31)) % 1001)
}

func continentNeighbours(i int, fn func(int)) {
	x, y := i%continentWidth, i/continentWidth
	if x > 0 {
		fn(i - 1)
	}
	if x+1 < continentWidth {
		fn(i + 1)
	}
	if y > 0 {
		fn(i - continentWidth)
	}
	if y+1 < continentHeight {
		fn(i + continentWidth)
	}
}

func generateContinent(seed int64, kind, count int) *ContinentWorld {
	if kind < 1 || kind >= len(continentKinds) {
		kind = 0
	}
	return generateContinentT(seed, kind, count, 0, 0, -1)
}

func generateContinentT(seed int64, kind, count, tmpl, tmpl2, vr int) *ContinentWorld {
	count = clampi(count, 36, 84)
	rng := rand.New(rand.NewSource(seed ^ 0x176241))
	if r24vForce[0] > 0 && tmpl == 0 {
		tmpl, tmpl2, vr = r24vForce[0], r24vForce[1], r24vForce[2]
	}
	pk, pt, pt2, pv := r24vPick(rng, kind)
	if tmpl == 0 || r24vDefOf(tmpl) == nil {
		tmpl, tmpl2 = pt, pt2
	} else {
		pk = r24vKindOf(kind, tmpl, tmpl2)
	}
	if r24vDefOf(tmpl2) == nil || tmpl2 == tmpl {
		tmpl2 = 0
	}
	if vr < 0 {
		vr = pv
	}
	w := &ContinentWorld{Version: 3, Kind: pk, Tmpl: tmpl, Tmpl2: tmpl2, Var: vr, Width: continentWidth, Height: continentHeight, Cells: make([]int16, continentWidth*continentHeight), Resolved: map[uint64]bool{}}
	r24uGenerate(seed, r24vTemplateOf(w), count, w, rng)
	continentLink(w)
	return w
}

func continentLink(w *ContinentWorld) {
	lands := 0
	for _, t := range w.Terrain {
		lands = max(lands, t.Landmass+1)
	}
	for i, id := range w.Cells {
		if id < 0 {
			continue
		}
		continentNeighbours(i, func(j int) {
			o := w.Cells[j]
			if o < 0 {
				w.Terrain[id].Coastal = true
			} else if o != id && !gxHas(w.Regions[id].Adj, int(o)) {
				w.Regions[id].Adj = append(w.Regions[id].Adj, int(o))
			}
		})
	}

	joined := map[int]bool{0: true}
	for len(joined) < lands {
		ba, bb := -1, -1
		bd := 1e9
		for a, ta := range w.Terrain {
			if !joined[ta.Landmass] || !ta.Coastal {
				continue
			}
			for b, tb := range w.Terrain {
				if joined[tb.Landmass] || !tb.Coastal {
					continue
				}
				dx, dy := w.Regions[a].X-w.Regions[b].X, w.Regions[a].Y-w.Regions[b].Y
				d := dx*dx + dy*dy
				if d < bd {
					ba, bb, bd = a, b, d
				}
			}
		}
		if ba < 0 {
			break
		}
		w.Terrain[ba].Sea = append(w.Terrain[ba].Sea, bb)
		w.Terrain[bb].Sea = append(w.Terrain[bb].Sea, ba)
		joined[w.Terrain[bb].Landmass] = true
	}
	for i := range w.Regions {
		sort.Ints(w.Regions[i].Adj)
		sort.Ints(w.Terrain[i].Sea)
	}
}
