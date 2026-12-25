package main

import (
	"image/color"
	"math"
	"runtime/debug"
	"time"
)

// The browser runs the game on one thread, so sprites are drawn in slices of a
// frame. What the player would notice first goes first: a unit without a
// picture facing its way, or an object with no picture at all.
const (
	askMissing = iota // nothing fitting to show
	askExact          // a neighbouring picture stands in
	askAhead          // not needed yet
)

const (
	// Only this much may be spent on pictures drawn ahead of need.
	aheadBytes = 8 << 20
	aheadScan  = 48
)

// A wasm heap never gives memory back, so its peak is what counts. Drawing
// allocates much less than it did; spend part of that on collecting earlier.
func init() {
	if webSpriteBake {
		debug.SetGCPercent(60)
	}
}

type spriteAsk struct {
	build  func() *Mesh
	shadow bool
	rank   int8
	order  uint64
	tick   uint64
}

// One lane for units and one for the world: a large landmark in progress
// waits while units turn. Each lane holds at most one unfinished picture.
type spriteLane struct {
	asks map[sprKey]*spriteAsk
	key  sprKey
	rank int8
	job  *bakeJob
}

// A raster that waits for the next frame to reach the GPU.
type spriteDone struct {
	key    sprKey
	rank   int8
	job    *bakeJob
	zr     *zRaster
	m      *Mesh // set instead of zr for a model drawn on the GPU
	shadow bool
}

type spriteQueue struct {
	flush   [3 * 3 * 4]byte
	lanes   [2]spriteLane
	done    []spriteDone
	busy    bool // a slice is running
	between bool // the pump between frames is alive
	turn    int
	tick    uint64
	order   uint64
	frameAt time.Time
	fresh   bool // new map: draw what is on screen before showing it
	ahead   bool // requests are being made ahead of need
	aheadZB int
	aheadB  int
	kinds   map[sprKey]bool
	unitAt  int
	natAt   int
}

func (q *spriteQueue) reset() {
	for i := range q.lanes {
		q.lanes[i].asks = nil
	}
	q.fresh, q.kinds, q.unitAt, q.natAt, q.aheadB = true, nil, 0, 0, 0
}

func (r *Renderer) queued() bool { return webSpriteBake && asyncBake && shotPath == "" }

func (q *spriteQueue) lane(k sprKey) *spriteLane {
	if k.k == 0 {
		return &q.lanes[0]
	}
	return &q.lanes[1]
}

func (q *spriteQueue) ask(k sprKey, build func() *Mesh, shadow bool) {
	l := q.lane(k)
	a := l.asks[k]
	if a != nil && q.ahead {
		return
	}
	if a == nil {
		if l.asks == nil {
			l.asks = map[sprKey]*spriteAsk{}
		}
		q.order++
		a = &spriteAsk{order: q.order}
		l.asks[k] = a
	}
	a.build, a.shadow, a.rank, a.tick = build, shadow, askMissing, q.tick
	if q.ahead {
		a.rank = askAhead
	}
}

// standIn notes that a request already has a fitting substitute on screen.
func (q *spriteQueue) standIn(k sprKey) {
	if a := q.lane(k).asks[k]; a != nil && a.rank == askMissing {
		a.rank = askExact
	}
}

// drop forgets requests that the last frame did not repeat.
func (l *spriteLane) drop(tick uint64) {
	for k, a := range l.asks {
		if a.tick != tick && a.rank != askAhead {
			delete(l.asks, k)
		}
	}
}

func (l *spriteLane) next() (sprKey, *spriteAsk) {
	var bk sprKey
	var b *spriteAsk
	for k, a := range l.asks {
		if b == nil || a.rank < b.rank || a.rank == b.rank && a.order < b.order {
			bk, b = k, a
		}
	}
	return bk, b
}

// urgency is the rank of the most pressing work, or askAhead+1 without any.
func (l *spriteLane) urgency() int8 {
	u := int8(askAhead + 1)
	if l.job != nil {
		u = l.rank
	}
	for _, a := range l.asks {
		u = min(u, a.rank)
	}
	return u
}

// A raster that can be left and resumed at its yield points.
func (j *bakeJob) start() {
	j.resume, j.paused = make(chan time.Time), make(chan struct{})
	go func() {
		until, n := <-j.resume, 0
		j.p.pause = func() {
			if n++; n&31 == 0 && time.Now().After(until) {
				j.paused <- struct{}{}
				until = <-j.resume
			}
		}
		j.done <- zbufRaster(j.p)
	}()
}

func (j *bakeJob) run(until time.Time) *zRaster {
	j.resume <- until
	select {
	case zr := <-j.done:
		return zr
	case <-j.paused:
		return nil
	}
}

// runLane works on one lane until the time is up. Between frames the GPU is
// out of reach, so finished rasters are set aside there.
func (r *Renderer) runLane(l *spriteLane, until time.Time, frame bool) {
	q := &r.queue
	q.busy = true
	defer func() { q.busy = false }()
	for time.Now().Before(until) && (frame || len(q.done) < 6) {
		if l.job == nil {
			k, a := l.next()
			if a == nil {
				return
			}
			delete(l.asks, k)
			if r.sprites[k] != nil || r.bakes[k] != nil {
				continue
			}
			m := r.bakeMesh(k, a.build)
			if m == nil {
				continue
			}
			mapDetail(k, m)
			j := &bakeJob{done: make(chan *zRaster, 1)}
			if r.bakes == nil {
				r.bakes = map[sprKey]*bakeJob{}
			}
			r.bakes[k] = j
			if !m.ZBuf && !zbufAll {
				r.handOver(l, spriteDone{key: k, rank: a.rank, job: j, m: m, shadow: a.shadow}, frame)
				continue
			}
			j.p = planRender(m, zoomBuckets[k.zb], a.shadow, 0.32)
			j.start()
			l.key, l.rank, l.job = k, a.rank, j
		}
		zr := l.job.run(until)
		if zr == nil {
			return
		}
		d := spriteDone{key: l.key, rank: l.rank, job: l.job, zr: zr}
		l.job = nil
		r.handOver(l, d, frame)
	}
}

func (r *Renderer) handOver(l *spriteLane, d spriteDone, frame bool) {
	r.settled(l, d.key)
	if !frame {
		r.queue.done = append(r.queue.done, d)
		return
	}
	r.finish(d)
}

func (r *Renderer) finish(d spriteDone) {
	delete(r.bakes, d.key)
	if d.job.stale {
		if d.zr != nil {
			d.zr.release()
		}
		return
	}
	var s *Sprite
	if d.m != nil {
		s = RenderMesh(d.m, zoomBuckets[d.key.zb], d.shadow, 0.32)
	} else {
		s = finishRender(d.job.p, d.zr)
	}
	if d.rank == askAhead {
		r.queue.aheadB += s.W * s.H * 4
	}
	r.keep(d.key, s)
}

// betweenFrames goes on drawing while the browser waits for the next frame,
// a few milliseconds at a time.
func (r *Renderer) betweenFrames() {
	q := &r.queue
	if q.between || q.lanes[0].urgency() > askAhead && q.lanes[1].urgency() > askAhead {
		return
	}
	q.between = true
	go func() {
		defer func() { q.between = false }()
		for {
			time.Sleep(time.Millisecond)
			if q.busy {
				continue
			}
			a, b := q.lanes[0].urgency(), q.lanes[1].urgency()
			if min(a, b) > askAhead || len(q.done) >= 6 {
				return
			}
			l := &q.lanes[0]
			q.turn++
			if b < a || a == b && q.turn&1 == 0 {
				l = &q.lanes[1]
			}
			r.runLane(l, time.Now().Add(3*time.Millisecond), false)
		}
	}()
}

// settled lowers the other poses of a direction once one of them exists, so
// that the next direction is served before the rest of a gait.
func (r *Renderer) settled(l *spriteLane, k sprKey) {
	if k.k != 0 {
		return
	}
	k.anim, k.fr = 0, 0
	for o, a := range l.asks {
		if a.rank == askMissing {
			o.anim, o.fr = 0, 0
			if o == k {
				a.rank = askExact
			}
		}
	}
}

func (r *Renderer) runQueue(g *Game) {
	q := &r.queue
	now := time.Now()
	gap := now.Sub(q.frameAt)
	q.frameAt = now
	u, w := &q.lanes[0], &q.lanes[1]
	u.drop(q.tick)
	w.drop(q.tick)
	q.tick++
	r.lookAhead(g)
	ensureRenderInit()
	for i := range q.done {
		// Uploading is quick, but not free: leave some for the next frame.
		if i > 0 && time.Since(now) > 6*time.Millisecond {
			q.done = append(q.done[:0], q.done[i:]...)
			break
		}
		r.finish(q.done[i])
		q.done[i] = spriteDone{}
		if i == len(q.done)-1 {
			q.done = q.done[:0]
		}
	}
	defer r.betweenFrames()
	a, b := u.urgency(), w.urgency()
	first, second, top := u, w, min(a, b)
	if b < a {
		first, second = w, u
	}
	if top >= askAhead {
		return
	}
	budget := 2 * time.Millisecond
	if top == askMissing {
		budget = 13 * time.Millisecond
		if gap > 40*time.Millisecond && gap < time.Second {
			// The display itself is slow; the processor is waiting for it.
			budget = max(budget, min(gap/3, 28*time.Millisecond))
		}
	}
	end := now.Add(budget)
	if a == b {
		r.runLane(first, now.Add(budget*2/3), true)
		r.runLane(second, end, true)
	}
	r.runLane(first, end, true)
}

// firstLook draws what a new map shows at once, within a short limit. It
// reports whether the frame has to be composed again.
func (r *Renderer) firstLook() bool {
	q := &r.queue
	if !q.fresh || !r.queued() {
		return false
	}
	q.fresh = false
	end := time.Now().Add(700 * time.Millisecond)
	for time.Now().Before(end) {
		a, b := q.lanes[0].urgency(), q.lanes[1].urgency()
		if min(a, b) != askMissing {
			break
		}
		l := &q.lanes[1]
		if a < b {
			l = &q.lanes[0]
		}
		r.runLane(l, time.Now().Add(20*time.Millisecond), true)
		// Hand the finished pictures to the GPU now. Otherwise the copies of
		// all of them pile up in memory until the end of the frame.
		r.whiteImg.Fill(color.White)
		r.whiteImg.ReadPixels(q.flush[:])
	}
	q.frameAt = time.Now()
	return true
}

// lookAhead fills idle time: every direction of the units in play, so that a
// turn always has a picture, and the plants and resources of the whole map.
func (r *Renderer) lookAhead(g *Game) {
	q := &r.queue
	zb := bucketOf(r.S)
	if zb != q.aheadZB {
		q.aheadZB, q.kinds, q.unitAt, q.natAt, q.aheadB = zb, nil, 0, 0, 0
		for i := range q.lanes {
			for k, a := range q.lanes[i].asks {
				if a.rank == askAhead {
					delete(q.lanes[i].asks, k)
				}
			}
		}
	}
	if q.aheadB > aheadBytes || r.sprBytes > sprBudget/2 || g == nil {
		return
	}
	list := g.Kuli
	if len(list) == 0 {
		return
	}
	q.ahead = true
	defer func() { q.ahead = false }()
	if len(q.lanes[0].asks) == 0 {
		if q.kinds == nil {
			q.kinds = map[sprKey]bool{}
		}
		for n := 0; n < min(aheadScan, len(list)) && len(q.lanes[0].asks) == 0; n++ {
			q.unitAt = (q.unitAt + 1) % len(list)
			e := list[q.unitAt]
			if e.T != EUnit || e.Dead || e.U == nil || r.last[e.ID].s == nil {
				continue
			}
			kind := sprKey{id: int32(e.U.ID), civ: int16(e.Owner)}
			if q.kinds[kind] {
				continue
			}
			q.kinds[kind] = true
			c := *e
			c.Anim, c.AnimT = 0, 0
			if e.St != nil && e.St.Spd > 0 {
				c.Anim = 1
			}
			for d := 0; d < 16; d++ {
				c.Dir = float64(d) * math.Pi / 8
				r.resolveUnitSprite(g, &c, zb)
			}
		}
	}
	if len(q.lanes[1].asks) == 0 && q.natAt < len(list) {
		for n := 0; n < aheadScan && q.natAt < len(list); n++ {
			e := list[q.natAt]
			q.natAt++
			if e.T == ENature && !e.Dead && e.NK != NFish && (e.NK != NCarcass || e.Amount > 0) {
				r.natSprite(g.Map, e, zb)
			}
		}
	}
}

// fold16 maps one of 16 headings to a drawn direction and its mirror image.
func fold16(k int) (int8, bool) {
	k = (k%16 + 16) % 16
	if k >= 2 && k <= 10 {
		return int8(k), false
	}
	return int8(((4-k)%16 + 16) % 16), true
}

// nearUnit finds the picture closest to the wanted pose: the nearest step in
// the same direction, then the neighbouring directions. A unit is never left
// facing where it came from while something better exists.
func (r *Renderer) nearUnit(k sprKey, mir bool, both bool) lastSpr {
	k = summonPose(k) // the request was made under this name
	h := int(k.dir)
	if mir {
		h = 4 - h
	}
	at := func(zb, off int) *Sprite {
		p := k
		p.zb = int8(zb)
		if both {
			p.dir = int8(((h+off)%16 + 16) % 16)
		} else {
			p.dir, _ = fold16(h + off)
		}
		return r.nearStep(p)
	}
	found := func(s *Sprite, zb, off int) lastSpr {
		s.last = r.clock
		if r.used != nil {
			r.used[zb] = r.clock
		}
		m := false
		if !both {
			_, m = fold16(h + off)
		}
		if off == 0 {
			r.queue.standIn(k)
		}
		return lastSpr{s, zb, m}
	}
	near := [3]int{0, 1, -1}
	for _, off := range near {
		if s := at(int(k.zb), off); s != nil {
			return found(s, int(k.zb), off)
		}
	}
	for n := 1; n < len(zoomBuckets); n++ {
		for _, zb := range [2]int{int(k.zb) + n, int(k.zb) - n} {
			if zb < 0 || zb >= len(zoomBuckets) {
				continue
			}
			if _, ok := r.used[zb]; !ok {
				continue
			}
			for _, off := range near {
				if s := at(zb, off); s != nil {
					return found(s, zb, off)
				}
			}
		}
	}
	for off := 2; off <= 8; off++ {
		for _, o := range [2]int{off, -off} {
			if s := at(int(k.zb), o); s != nil {
				return found(s, int(k.zb), o)
			}
		}
	}
	return lastSpr{}
}

// nearStep looks through one direction: the same action first, then standing,
// then any step of the walk.
func (r *Renderer) nearStep(p sprKey) *Sprite {
	want, steps := p, 0
	switch p.anim {
	case 1:
		steps = walkFrames
	case 2:
		steps = 4
	}
	if steps == 0 {
		if s := r.sprites[p]; s != nil {
			return s
		}
	}
	for n := 0; n <= steps/2 && steps > 0; n++ {
		for _, f := range [2]int{int(want.fr) - n, int(want.fr) + n} {
			p.fr = int8((f + steps) % steps)
			if s := r.sprites[p]; s != nil {
				return s
			}
		}
	}
	p.anim, p.fr = 0, 0
	if s := r.sprites[p]; s != nil {
		return s
	}
	if want.anim != 1 {
		p.anim = 1
		for f := 0; f < walkFrames; f++ {
			p.fr = int8(f)
			if s := r.sprites[p]; s != nil {
				return s
			}
		}
	}
	return nil
}
