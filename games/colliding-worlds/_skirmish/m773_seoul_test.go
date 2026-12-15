package main

import (
	"crypto/sha256"
	"fmt"
	"math"
	"os"
	"reflect"
	"testing"
)

func TestSkirmishMeshDetail(t *testing.T) {
	tacLoad()
	prev := curPlanet
	defer func() { curPlanet = prev }()
	detail := os.Getenv("SKIRMISH_MESH_REPORT") != ""
	measure := func(tag string, m *Mesh, minFaces int) {
		if m == nil || meshFaces(m) < minFaces {
			n := 0
			if m != nil {
				n = meshFaces(m)
			}
			t.Errorf("%s %d faces (minimum %d)", tag, n, minFaces)
			return
		}
		if !detail {
			return
		}
		h := sha256.New()
		verts := 0
		for _, pt := range m.Parts {
			for _, f := range pt.F {
				h.Write([]byte{byte(f.M), byte(len(f.P))})
				verts += len(f.P)
			}
		}
		r := planRender(m, 1, false, 0)
		rp := planRender(m, 202/float64(max(1, max(r.w, r.h))), false, 0)
		raw := zbufRaster(rp)
		t.Logf("DETAIL %s %d %d %x %x", tag, meshFaces(m), verts, h.Sum(nil)[:8], sha256.Sum256(raw.pix))
	}
	setPlanet(skirmishWorlds[0].key)
	landmark := func(k, v int) {
		floor := 20
		switch k {
		case 7, 13:
			floor = 6000
		case 14:
			if v == 0 {
				floor = 7504
			} else if v >= 16 && v <= 29 {
				// 수도, 문, 마을과 작은 바위·야자수 등은 크기별로 기준이 다르다.
				floor = [...]int{2121, 1651, 539, 864, 420, 722, 817, 564, 280, 148, 222, 897, 317, 312}[v-16]
			}
		case 15:
			floor = 16000
		case 17:
			floor = 1100
		case 41:
			floor = 2128
		case 91:
			floor = 4300
		case 16, 92:
			floor = 200
		}
		m := megaMesh(curPlanet, megaObj{K: int8(k), V: int8(v), FP: 18, Big: true, H: 2})
		if planRender(m, .5, false, 0).SS != 2 {
			t.Errorf("low zoom sampling %d/%d", k, v)
		}
		measure(fmt.Sprintf("object-%02d-%02d", k, v), m, floor)
	}
	for k := 1; k <= 20; k++ {
		landmark(k, 0)
	}
	landmark(13, 1)
	for j := 16; j <= 29; j++ {
		landmark(14, j)
	}
	for j := 1; j < 12; j++ {
		landmark(16, j)
	}
	landmark(17, 24)
	landmark(41, 1)
	for k := 42; k <= 45; k++ {
		landmark(k, 0)
	}
	for k := 49; k <= 58; k++ {
		landmark(k, 0)
	}
	for k := 60; k <= 67; k++ {
		landmark(k, 0)
	}
	landmark(90, 0)
	landmark(91, 0)
	landmark(92, 0)
	landmark(92, 1)
	for i, w := range skirmishWorlds {
		setPlanet(w.key)
		if curPlanet == nil {
			t.Fatal(w.key)
		}
		for v := 0; v < 4; v++ {
			measure(fmt.Sprintf("tree-%d-%d", i, v), sfTreeMesh(v), 30)
			for _, k := range []NatKind{NGold, NStone, NBerry, NRelic, NMonument, NCarcass} {
				measure(fmt.Sprintf("resource-%d-%02d-%d", i, k, v), sfNatMesh(k, v), 15)
			}
		}
		if detail {
			for k := 0; k <= sdPod; k++ {
				if mesh := sfDoodadMesh(k, 1); mesh != nil {
					measure(fmt.Sprintf("ground-%d-%02d", i, k), mesh, 1)
				}
			}
		}
	}
}

func TestSkirmishSeoulExpansion(t *testing.T) {
	tacLoad()
	prev := curPlanet
	defer func() { curPlanet = prev }()
	for _, k := range []string{"HOME", "XDG_CONFIG_HOME", "APPDATA"} {
		t.Setenv(k, t.TempDir())
	}
	key := skirmishWorlds[6].key
	civ := v22FamilyCivs(v22Science)[0].Key
	for _, cfg := range [][2]int{{96, 2}, {120, 3}, {144, 4}, {168, 6}, {200, 8}} {
		for _, seed := range []int64{11, 2027, 90001} {
			size, np := cfg[0], cfg[1]
			s := Settings{Mode: "random", FactionFamily: v22Science, MapType: key, MapSize: size, Difficulty: 1, Seed: seed}
			for i := 0; i < np; i++ {
				s.Players = append(s.Players, PlayerSetup{CivKey: civ, Color: i})
			}
			g := NewGame(s)
			m := g.Map
			id := fmt.Sprintf("%d/%d/%d", size, np, seed)
			if len(g.P) != np || m.Kind != key {
				t.Fatalf("wrong map %s %s %d", id, m.Kind, len(g.P))
			}
			var palace, square megaObj
			statues, blocks := 0, 0
			for _, o := range g.megas {
				switch o.K {
				case mkGyeongbok:
					palace = o
				case mkSeoulSquare:
					square = o
				case mkSeoulStatue:
					statues++
				case mkSeoulBlock:
					blocks++
				}
			}
			if square.X != palace.X || square.Y != palace.Y+int16(palace.FP) || statues != 2 || blocks == 0 {
				t.Errorf("layout %s %+v %+v %d %d", id, square, palace, statues, blocks)
			}
			f := int(square.FP)
			var homes []Pt
			for _, p := range g.P {
				p.NoFog = true
				tc := g.townCenter(p.ID)
				if tc == nil {
					t.Fatalf("no base %s %d", id, p.ID)
				}
				homes = append(homes, Pt{int(tc.CX()), int(tc.CY())})
			}
			// 직교 방향으로 실제 빈 땅만 따라가며 양쪽 보행로와 각 본진을 확인한다.
			start := m.I(int(square.X)+f/2-f/4, int(square.Y)+f/2)
			seen := make([]bool, len(m.T))
			q := []int{start}
			seen[start] = true
			for j := 0; j < len(q); j++ {
				x, y := q[j]%m.W, q[j]/m.W
				for _, d := range dirs8[:4] {
					u, v := x+d[0], y+d[1]
					if !m.In(u, v) {
						continue
					}
					i := m.I(u, v)
					if !seen[i] && m.Occ[i] == 0 && isLandT(m.T[i]) {
						seen[i] = true
						q = append(q, i)
					}
				}
			}
			for _, dx := range []int{-f / 4, f / 4} {
				for y := 0; y < f; y++ {
					i := m.I(int(square.X)+f/2+dx, int(square.Y)+y)
					if !seen[i] || m.Occ[i] != 0 {
						t.Errorf("%s blocked square %d,%d occ=%d", id, dx, y, m.Occ[i])
						break
					}
				}
			}
			lots := []Pt{}
			near := make([]bool, np)
			for y := 3; y < m.H-6; y++ {
				for x := 3; x < m.W-6; x++ {
					if !seen[m.I(x, y)] || !g.CanPlace(g.P[0], BTownCenter, x, y) {
						continue
					}
					tooClose := false
					for i, h := range homes {
						dist := math.Hypot(float64(x+2-h.X), float64(y+2-h.Y))
						if dist < 11 {
							near[i] = true
						}
						if dist < 14 {
							tooClose = true
						}
					}
					if tooClose || len(lots) >= 6 {
						continue
					}
					for _, l := range lots {
						if max(abs(l.X-x), abs(l.Y-y)) < size/7 {
							tooClose = true
							break
						}
					}
					if !tooClose {
						lots = append(lots, Pt{x, y})
					}
				}
			}
			for i, ok := range near {
				if !ok {
					t.Errorf("no accessible building site at base %d on %s", i, id)
				}
			}
			if len(lots) < 6 {
				t.Errorf("only %d expansion sites %s", len(lots), id)
			}
			t.Logf("SEOUL %s bases=%d blocks=%d distinct expansions=%d walkable=%d", id, len(homes), blocks, len(lots), len(q))
			if seed == 11 {
				file, err := SaveGameTo(g)
				if err != nil {
					t.Fatal(err)
				}
				loaded, err := LoadGameFrom(file)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(g.megas, loaded.megas) || !reflect.DeepEqual(g.Map.Occ, loaded.Map.Occ) {
					t.Errorf("save changed map %s", id)
				}
			}
		}
	}
}

func TestSkirmishZoomContinuity(t *testing.T) {
	for _, kind := range []uint8{4, 9, 13} {
		k := sprKey{k: kind, id: 91, civ: 3, fr: 1, zb: 4}
		r := &Renderer{clock: 50, sprites: map[sprKey]*Sprite{}, used: map[int]float64{}, bakes: map[sprKey]*bakeJob{k: {}}}
		miss := func() *Mesh { t.Fatal("duplicate render of a pending model"); return nil }
		other := k
		other.zb = 3
		other.civ++
		r.sprites[other] = &Sprite{}
		if s, _ := r.mapSprite(k, miss, false); s != nil {
			t.Fatal("cross-planet substitution")
		}
		near, far := k, k
		near.zb, far.zb = 6, 1
		cached := &Sprite{}
		r.sprites[near], r.sprites[far] = cached, &Sprite{}
		if s, z := r.mapSprite(k, miss, false); s != cached || z != 6 || s.last != 50 || r.used[z] != 50 || r.sprites[k] != nil {
			t.Fatal("old zoom not held consistently")
		}
		delete(r.bakes, k)
		full := &Sprite{}
		r.sprites[k] = full
		if s, z := r.mapSprite(k, miss, false); s != full || z != 4 {
			t.Fatal("fresh rendering not adopted")
		}
	}
}
