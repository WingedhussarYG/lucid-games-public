package main

import (
	"bytes"
	"math"
	"testing"
	"time"
)

// A unit that turned must never keep the picture of its old direction while
// something closer to the new one exists.
func TestNearUnitFacing(t *testing.T) {
	key := func(h, anim, fr, zb int) sprKey {
		d, _ := fold16(h)
		return sprKey{id: 7, civ: 2, dir: d, anim: int8(anim), fr: int8(fr), zb: int8(zb)}
	}
	for h := 0; h < 16; h++ {
		if d, m := dir16(float64(h) * math.Pi / 8); d != key(h, 0, 0, 5).dir {
			t.Fatal(h, d, m)
		}
		_, mir := fold16(h)
		want := key(h, 1, 3, 5)
		have := map[string]sprKey{
			"step":     key(h, 1, 5, 5),
			"standing": key(h, 0, 0, 5),
			"side":     key(h+1, 1, 3, 5),
			"zoom":     key(h, 1, 3, 7),
			"back":     key(h+8, 1, 3, 5),
		}
		r := &Renderer{sprites: map[sprKey]*Sprite{}, used: map[int]float64{7: 0}}
		if have["back"].dir == want.dir { // left and right share one picture, mirrored
			delete(have, "back")
		}
		pic := map[string]*Sprite{}
		for n, k := range have {
			pic[n] = &Sprite{}
			if r.sprites[k] == nil {
				r.sprites[k] = pic[n]
			}
		}
		for _, n := range []string{"step", "standing"} {
			got := r.nearUnit(want, mir, false)
			if got.s != pic[n] || got.mir != mir || got.zb != 5 {
				t.Fatalf("heading %d: %s expected", h, n)
			}
			delete(r.sprites, have[n])
		}
		if got := r.nearUnit(want, mir, false); got.s != pic["side"] {
			t.Fatalf("heading %d faces the wrong way", h)
		}
		other := want
		other.civ++
		if got := r.nearUnit(other, mir, false); got.s != nil {
			t.Fatal("picture of another faction")
		}
	}
	// Hulls that differ left and right use all sixteen directions unmirrored.
	r := &Renderer{sprites: map[sprKey]*Sprite{}}
	k := sprKey{id: 9, dir: 13, anim: 1}
	side := k
	side.dir = 14
	r.sprites[side] = &Sprite{}
	if got := r.nearUnit(k, false, true); got.s != r.sprites[side] || got.mir {
		t.Fatal("asymmetrical hull")
	}
}

func TestSpriteQueueOrder(t *testing.T) {
	q := &spriteQueue{tick: 4}
	near, far, missing := sprKey{id: 1, anim: 1}, sprKey{id: 2, anim: 1}, sprKey{id: 3, anim: 1, fr: 2}
	q.ask(near, nil, false)
	q.standIn(near)
	q.ahead = true
	q.ask(far, nil, false)
	q.ask(near, nil, false) // looking ahead must not demote a request on screen
	q.ahead = false
	q.ask(missing, nil, false)
	step := missing
	step.fr = 5
	q.ask(step, nil, false)
	tree := sprKey{k: 2, id: 1}
	q.ask(tree, nil, true)
	u, w := &q.lanes[0], &q.lanes[1]
	if u.urgency() != askMissing || w.urgency() != askMissing || len(w.asks) != 1 {
		t.Fatal("urgency")
	}
	for i, want := range []struct {
		k    sprKey
		rank int8
	}{{missing, askMissing}, {near, askExact}, {step, askExact}, {far, askAhead}} {
		k, a := u.next()
		if a == nil || k != want.k || a.rank != want.rank {
			t.Fatalf("%d: %v", i, k)
		}
		delete(u.asks, k)
		(&Renderer{}).settled(u, k)
	}
	q.ask(near, nil, false)
	q.ahead = true
	q.ask(far, nil, false)
	u.drop(5)
	if u.asks[near] != nil || u.asks[far] == nil {
		t.Fatal("kept a request that is no longer on screen")
	}
	q.reset()
	if len(u.asks)+len(w.asks) != 0 || !q.fresh {
		t.Fatal("requests of the previous map survived")
	}
}

// Drawing in slices gives the same bytes as drawing in one go.
func TestSpriteQueueSlices(t *testing.T) {
	plan := func() *renderPlan {
		p := planRender(treeMesh(1, 1), 2, true, .32)
		p.zbuf = true
		return p
	}
	want := zbufRaster(plan())
	a, b := &bakeJob{p: plan(), done: make(chan *zRaster, 1)}, &bakeJob{p: plan(), done: make(chan *zRaster, 1)}
	a.start()
	b.start()
	var za, zb *zRaster
	n := 0
	for ; za == nil || zb == nil; n++ {
		if za == nil {
			za = a.run(time.Time{})
		}
		if zb == nil {
			zb = b.run(time.Time{})
		}
	}
	if n < 3 {
		t.Fatal("never paused")
	}
	for _, z := range []*zRaster{za, zb} {
		if !bytes.Equal(z.pix, want.pix) || !bytes.Equal(z.dpx, want.dpx) {
			t.Fatal("slices changed the picture")
		}
	}
}
