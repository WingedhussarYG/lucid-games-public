package main

import (
	"math"
	"testing"
)

func TestSpriteBakePerf(t *testing.T) {
	// Compare normals bit for bit against the original adjacency algorithm.
	fs := make([]zFace, 257)
	for i := range fs {
		x := float64(i)
		ps := []V3{{0, 0, 0}, {float64(i % 8), x, 0}, {1, 0, 0}, {0, 0, 0.000001}}
		fs[i] = zFace{f: &Face{P: ps}, n: V3{math.Cos(x), math.Sin(x), 1}.Norm()}
	}
	ref := append([]zFace(nil), fs...)
	originalBakeNormals(ref, 0)
	zSmoothNormals(fs, 0)
	for i := range fs {
		for j, n := range fs[i].vn {
			if n != ref[i].vn[j] {
				t.Fatalf("normal changed at %d/%d", i, j)
			}
		}
	}
	for i, v := range zByteUnit {
		if v != float64(i)/255 {
			t.Fatalf("texel %d", i)
		}
	}

	// No fifth synchronous job. A denied animated request gets the next slot.
	r := &Renderer{bakes: map[sprKey]*bakeJob{}}
	for i := 0; i < 4; i++ {
		r.bakes[sprKey{id: int32(i)}] = &bakeJob{}
	}
	a, b := sprKey{id: 8, anim: 1, fr: 1}, sprKey{id: 9}
	if r.bakeAdmission(a) || r.bakeAdmission(b) {
		t.Fatal("queue overflow")
	}
	r.pumpBakes()
	delete(r.bakes, sprKey{})
	a.fr = 3
	if r.bakeAdmission(b) || !r.bakeAdmission(a) {
		t.Fatal("lost reservation")
	}
	r.clock++
	r.pumpBakes()
	if r.webTurnSet {
		t.Fatal("kept an invisible request")
	}
}

func originalBakeNormals(fs []zFace, crease float64) {
	if crease == 0 {
		crease = zCrease
	}
	type key struct{ x, y, z int32 }
	q := func(p V3) key {
		return key{int32(math.Round(p.X * 2e4)), int32(math.Round(p.Y * 2e4)), int32(math.Round(p.Z * 2e4))}
	}
	at := map[key][]int{}
	for i, f := range fs {
		for _, p := range f.f.P {
			at[q(p)] = append(at[q(p)], i)
		}
	}
	for i := range fs {
		f := &fs[i]
		for _, p := range f.f.P {
			s := V3{}
			for _, o := range at[q(p)] {
				if fs[o].n.Dot(f.n) >= crease {
					s = s.Add(fs[o].n)
				}
			}
			if s.Len() < 1e-9 {
				s = f.n
			}
			f.vn = append(f.vn, s.Norm())
		}
	}
}

func TestSpriteBakePerfPacks(t *testing.T) {
	a, b := sprKey{id: -10000001}, sprKey{id: -10000002}
	bakedMu.Lock()
	rev := bakedGen.Load()
	bakedRevision[int(a.id)] = rev
	bakedRevision[int(b.id)] = rev - 1
	bakedMu.Unlock()
	defer func() {
		bakedMu.Lock()
		delete(bakedRevision, int(a.id))
		delete(bakedRevision, int(b.id))
		bakedMu.Unlock()
	}()
	r := &Renderer{bakedSeen: rev - 1, sprBytes: 8, sprites: map[sprKey]*Sprite{a: {W: 1, H: 1}, b: {W: 1, H: 1}}, bakes: map[sprKey]*bakeJob{a: {}, b: {}}}
	r.syncBakePacks()
	if r.sprites[a] != nil || r.sprites[b] == nil || r.sprBytes != 4 || !r.bakes[a].stale || r.bakes[b].stale {
		t.Fatal("pack affected unrelated sprites or failed to invalidate stale jobs")
	}
}
