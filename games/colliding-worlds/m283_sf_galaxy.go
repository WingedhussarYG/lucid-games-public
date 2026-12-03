package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type GxRegion struct {
	Name    string
	Owner   int
	X, Y    float64
	Adj     []int
	Value   int
	Capital bool
	City    *ColonyCity
}

type GxPlanet struct {
	Name    string
	Env     string
	X, Y    float64
	Lanes   []int
	Regions []GxRegion
	Orbital []ColonyProject
}

type GxFaction struct {
	Civ   string
	Color int
	Alive bool
	Human bool
	Home  int
}

type GxBattle struct {
	ID       uint64
	Seed     int64
	P, R     int
	Att      int
	Def      int
	Defense  bool
	Prepared bool
}

type Galaxy struct {
	ID          string
	Rivals      int
	Created     int64
	Updated     int64
	Seed        int64
	Turn        int
	Diff        int
	Planets     []GxPlanet      `json:",omitempty"`
	Continent   *ContinentWorld `json:",omitempty"`
	saveBlocked bool
	Fac         []GxFaction
	Log         []string
	Pending     []GxBattle
	Cur         *GxBattle
	Over        bool
	Won         bool
	SelP        int
	SelR        int
	Colony      *ColonyWorld
}

var gxRegionNames = []string{"점토 평원", "풍절 고원", "조석 분지", "빛고랑", "깊은 단층", "남쪽 기슭", "서녘 여울", "돌담 분수령", "잔물결 단층", "물총새 여울", "그늘강 상류", "벼랑새 평원", "아른소금 고원", "박달곶", "반달우물 분지", "검푸른 이랑"}

var gxPlanetNames = []string{"나레움", "솔다리", "벨토라", "코레쉬", "키오레", "데시란", "모헤르", "타비스", "세누아", "타르센", "루보르", "밀다움", "에오진", "라쿠렌", "나지르", "보렌", "이오드", "티오라"}

func newGalaxy(civ string, rivals, diff int, seed int64) *Galaxy {
	rivals = clampi(rivals, 1, 7)
	r := rand.New(rand.NewSource(seed))
	if !v22FamilyAllowed(GD.CivByKey[civ], v22Science) {
		civ = v22FamilyCivs(v22Science)[0].Key
	}
	gx := &Galaxy{Seed: seed, Diff: diff, Rivals: rivals, Turn: 1, SelP: -1, SelR: -1}

	var envs []string
	for _, p := range sfPlanets {
		if p.Cat == "행성 환경" {
			envs = append(envs, p.Key)
		}
	}
	var duri []string
	for _, p := range sfPlanets {
		if p.Cat != "행성 환경" {
			duri = append(duri, p.Key)
		}
	}
	r.Shuffle(len(duri), func(i, j int) { duri[i], duri[j] = duri[j], duri[i] })
	envs = append(envs, duri[:3]...)
	r.Shuffle(len(envs), func(i, j int) { envs[i], envs[j] = envs[j], envs[i] })
	names := append([]string(nil), gxPlanetNames...)
	r.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })

	n := len(envs)
	for i := 0; i < n; i++ {
		var x, y float64
		for try := 0; try < 400; try++ {
			x, y = 0.08+r.Float64()*0.84, 0.1+r.Float64()*0.8
			ok := true
			for _, p := range gx.Planets {
				if math.Hypot(p.X-x, (p.Y-y)*1.4) < 0.17 {
					ok = false
					break
				}
			}
			if ok {
				break
			}
		}
		pl := GxPlanet{Name: names[i%len(names)], Env: envs[i], X: x, Y: y}
		gx.Planets = append(gx.Planets, pl)
	}
	gx.makeLanes(r)
	for i := range gx.Planets {
		gx.makeRegions(i, r)
	}

	pool := v22FamilyCivs(v22Science)
	r.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	gx.Fac = append(gx.Fac, GxFaction{Civ: civ, Color: 0, Alive: true, Human: true})
	used := map[string]bool{civ: true}
	fr := map[string]int{}
	if c := GD.CivByKey[civ]; c != nil && c.SF != nil {
		fr[c.SF.Franchise]++
	}
	for pass := 0; pass < 2 && len(gx.Fac) < rivals+1; pass++ {
		for _, c := range pool {
			if len(gx.Fac) >= rivals+1 {
				break
			}
			if used[c.Key] || pass == 0 && fr[c.SF.Franchise] > 0 {
				continue
			}
			used[c.Key] = true
			fr[c.SF.Franchise]++
			gx.Fac = append(gx.Fac, GxFaction{Civ: c.Key, Color: len(gx.Fac) % 8, Alive: true})
		}
	}

	homes := []int{r.Intn(n)}
	for len(homes) < len(gx.Fac) {
		best, bd := -1, -1.0
		for i := range gx.Planets {
			d := math.Inf(1)
			for _, h := range homes {
				if h == i {
					d = -1
					break
				}
				d = math.Min(d, math.Hypot(gx.Planets[i].X-gx.Planets[h].X, gx.Planets[i].Y-gx.Planets[h].Y))
			}
			if d > bd {
				best, bd = i, d
			}
		}
		homes = append(homes, best)
	}
	for fi, h := range homes {
		gx.Fac[fi].Home = h
		pl := &gx.Planets[h]
		cap := r.Intn(len(pl.Regions))
		pl.Regions[cap].Owner, pl.Regions[cap].Capital, pl.Regions[cap].Value = fi, true, 3

		if len(pl.Regions[cap].Adj) > 0 {
			pl.Regions[pl.Regions[cap].Adj[0]].Owner = fi
		}
	}
	gx.SelP = homes[0]
	gx.colonyEnsure()
	gx.log(fmt.Sprintf("은하 정복이 시작되었습니다. %s 진영이 %s에서 일어섭니다.", gxFacName(gx, 0), gx.Planets[homes[0]].Name))
	return gx
}

func (gx *Galaxy) makeLanes(r *rand.Rand) {
	n := len(gx.Planets)
	in := make([]bool, n)
	in[0] = true
	link := func(a, b int) {
		for _, x := range gx.Planets[a].Lanes {
			if x == b {
				return
			}
		}
		gx.Planets[a].Lanes = append(gx.Planets[a].Lanes, b)
		gx.Planets[b].Lanes = append(gx.Planets[b].Lanes, a)
	}
	d := func(a, b int) float64 {
		return math.Hypot(gx.Planets[a].X-gx.Planets[b].X, (gx.Planets[a].Y-gx.Planets[b].Y)*1.2)
	}
	for k := 1; k < n; k++ {
		ba, bb, bd := -1, -1, math.Inf(1)
		for a := 0; a < n; a++ {
			if !in[a] {
				continue
			}
			for b := 0; b < n; b++ {
				if !in[b] && d(a, b) < bd {
					ba, bb, bd = a, b, d(a, b)
				}
			}
		}
		in[bb] = true
		link(ba, bb)
	}
	for a := 0; a < n; a++ {

		best, bd := -1, math.Inf(1)
		for b := 0; b < n; b++ {
			if b != a && d(a, b) < bd && !gxHas(gx.Planets[a].Lanes, b) {
				best, bd = b, d(a, b)
			}
		}
		if best >= 0 && bd < 0.3 && r.Float64() < 0.7 {
			link(a, best)
		}
	}
}

func gxHas(xs []int, v int) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

func (gx *Galaxy) makeRegions(pi int, r *rand.Rand) {
	pl := &gx.Planets[pi]
	nr := 4 + r.Intn(4)
	names := append([]string(nil), gxRegionNames...)
	r.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
	for len(pl.Regions) < nr {
		x, y := r.Float64()*2-1, r.Float64()*2-1
		if x*x+y*y > 0.7 {
			continue
		}
		ok := true
		for _, g := range pl.Regions {
			if math.Hypot(g.X-x, g.Y-y) < 0.5 {
				ok = false
			}
		}
		if !ok {
			continue
		}
		pl.Regions = append(pl.Regions, GxRegion{Name: names[len(pl.Regions)], Owner: -1, X: x, Y: y, Value: 1 + r.Intn(3)})
	}

	const N = 64
	own := make([]int, N*N)
	for j := 0; j < N; j++ {
		for i := 0; i < N; i++ {
			x, y := (float64(i)+0.5)/N*2-1, (float64(j)+0.5)/N*2-1
			own[j*N+i] = gxNearest(pl, x, y)
		}
	}
	for j := 0; j < N; j++ {
		for i := 0; i < N; i++ {
			x, y := (float64(i)+0.5)/N*2-1, (float64(j)+0.5)/N*2-1
			if x*x+y*y > 1 {
				continue
			}
			a := own[j*N+i]
			for _, d := range [][2]int{{1, 0}, {0, 1}} {
				ii, jj := i+d[0], j+d[1]
				if ii >= N || jj >= N {
					continue
				}
				b := own[jj*N+ii]
				if a != b && !gxHas(pl.Regions[a].Adj, b) {
					pl.Regions[a].Adj = append(pl.Regions[a].Adj, b)
					pl.Regions[b].Adj = append(pl.Regions[b].Adj, a)
				}
			}
		}
	}
}

func gxNearest(pl *GxPlanet, x, y float64) int {
	best, bd := 0, math.Inf(1)
	for i, g := range pl.Regions {
		if d := (g.X-x)*(g.X-x) + (g.Y-y)*(g.Y-y); d < bd {
			best, bd = i, d
		}
	}
	return best
}

func (gx *Galaxy) log(s string) {
	gx.Log = append(gx.Log, fmt.Sprintf("[%d차례] %s", gx.Turn, s))
	if len(gx.Log) > 60 {
		gx.Log = gx.Log[len(gx.Log)-60:]
	}
}

func gxFacName(gx *Galaxy, f int) string {
	if f < 0 {
		return "토착 세력"
	}
	if c := GD.CivByKey[gx.Fac[f].Civ]; c != nil {
		return c.Name
	}
	return gx.Fac[f].Civ
}

func (gx *Galaxy) owns(f, p int) bool {
	for _, g := range gx.Planets[p].Regions {
		if g.Owner == f {
			return true
		}
	}
	return false
}

func (gx *Galaxy) canAttack(f, p, r int) bool {
	if gx.isContinent() {
		return r == 0 && gx.continentCanAttack(f, p)
	}
	pl := &gx.Planets[p]
	if r < 0 || r >= len(pl.Regions) || pl.Regions[r].Owner == f {
		return false
	}
	for _, a := range pl.Regions[r].Adj {
		if pl.Regions[a].Owner == f {
			return true
		}
	}

	if !gx.owns(f, p) {
		for _, l := range pl.Lanes {
			if gx.owns(f, l) {
				return true
			}
		}
	}
	return false
}

func (gx *Galaxy) count(f int) (regions, capitals int) {
	for _, pl := range gx.Planets {
		for _, g := range pl.Regions {
			if g.Owner == f {
				regions++
				if g.Capital {
					capitals++
				}
			}
		}
	}
	return
}

func (gx *Galaxy) totalRegions() int {
	n := 0
	for _, pl := range gx.Planets {
		n += len(pl.Regions)
	}
	return n
}

func (gx *Galaxy) capture(p, r, f int) {
	g := &gx.Planets[p].Regions[r]
	old := g.Owner
	g.Owner = f
	if gx.Colony != nil {
		gx.colonyOnCapture(p, r, old)
	}
	gx.log(fmt.Sprintf("%s의 %s을(를) %s이(가) 차지했습니다.", gx.Planets[p].Name, g.Name, gxFacName(gx, f)))
	if old >= 0 {
		if n, _ := gx.count(old); n == 0 && gx.Fac[old].Alive {
			gx.Fac[old].Alive = false
			gx.log(gxFacName(gx, old) + " 진영이 은하에서 사라졌습니다.")
		}
	}
	gx.checkEnd()
}

func (gx *Galaxy) checkEnd() {
	if gx.Over {
		return
	}
	n, caps := gx.count(0)
	if n == 0 {
		gx.Over, gx.Won = true, false
		gx.log("모든 구역을 잃었습니다. 패배.")
		return
	}
	allCaps := 0
	for _, pl := range gx.Planets {
		for _, g := range pl.Regions {
			if g.Capital {
				allCaps++
			}
		}
	}
	alive := 0
	for i, f := range gx.Fac {
		if i > 0 && f.Alive {
			alive++
		}
	}
	if caps == allCaps || alive == 0 || float64(n) >= 0.7*float64(gx.totalRegions()) {
		gx.Over, gx.Won = true, true
		gx.log("은하를 통일했습니다! 승리.")
	}
}

func (gx *Galaxy) battleSettings(b GxBattle) Settings {
	pl := gx.Planets[b.P]
	g := pl.Regions[b.R]
	s := Settings{FactionFamily: gx.campaignFamily(), Mode: "random", MapType: pl.Env, MapSize: 96, Difficulty: gx.Diff, PopLimit: 150, Seed: gx.Seed + int64(gx.Turn*131+b.P*17+b.R)}
	me := b.Att
	if b.Defense {
		me = b.Def
	}
	enemy := b.Def
	if b.Defense {
		enemy = b.Att
	}
	s.Players = append(s.Players, PlayerSetup{CivKey: gx.Fac[me].Civ, Human: true, Color: gx.Fac[me].Color})
	ec := ""
	if enemy >= 0 {
		ec = gx.Fac[enemy].Civ
	} else {

		cs := v22FamilyCivs(gx.campaignFamily())
		ec = cs[uint64(gx.Seed+int64(b.P*7+b.R))%uint64(len(cs))].Key
		s.Difficulty = max(0, gx.Diff-1)
	}
	col := 1
	if enemy >= 0 {
		col = gx.Fac[enemy].Color
	}
	if col == gx.Fac[me].Color {
		col = (col + 1) % 8
	}
	s.Players = append(s.Players, PlayerSetup{CivKey: ec, Color: col})
	nr, _ := gx.count(me)
	s.StartRes = clampi(nr/4, 0, 2)
	if g.Capital {
		s.StartAge = 1
	}
	if gx.isContinent() {
		if b.Seed != 0 {
			s.Seed = b.Seed
		}
		if gx.Colony != nil {
			s.StartAge = max(s.StartAge, min(2, gx.Colony.Factions[me].Tech[0]))
		}
	}
	return s
}

func (gx *Galaxy) aiTurn(r *rand.Rand) {
	for fi := 1; fi < len(gx.Fac); fi++ {
		if !gx.Fac[fi].Alive || r.Float64() < 0.25 {
			continue
		}
		type tgt struct{ p, r int }
		var ts []tgt
		for p := range gx.Planets {
			for ri := range gx.Planets[p].Regions {
				if gx.canAttack(fi, p, ri) {
					ts = append(ts, tgt{p, ri})
				}
			}
		}
		if len(ts) == 0 {
			continue
		}
		t := ts[r.Intn(len(ts))]
		def := gx.Planets[t.p].Regions[t.r].Owner
		if def == 0 {
			gx.Pending = append(gx.Pending, GxBattle{P: t.p, R: t.r, Att: fi, Def: 0, Defense: true})
			gx.log(fmt.Sprintf("%s이(가) %s의 %s을(를) 공격해 옵니다! 방어 전투가 필요합니다.", gxFacName(gx, fi), gx.Planets[t.p].Name, gx.Planets[t.p].Regions[t.r].Name))
			continue
		}

		na, _ := gx.count(fi)
		nd := 3
		if def >= 0 {
			nd, _ = gx.count(def)
		}
		if gx.Planets[t.p].Regions[t.r].Capital {
			nd += 4
		}
		if r.Float64()*float64(na+3) > r.Float64()*float64(nd+2) {
			gx.capture(t.p, t.r, fi)
		}
	}
}

func (gx *Galaxy) endTurn() {
	if gx.campaignWritable() != nil {
		return
	}
	if gx.Colony != nil {
		gx.colonyStep()
		return
	}
	r := rand.New(rand.NewSource(gx.Seed + int64(gx.Turn)*7919))
	gx.aiTurn(r)
	gx.Turn++
	gx.checkEnd()
}

func (gx *Galaxy) autoResolve(b GxBattle) bool {
	if gx.Colony != nil {
		return gx.colonyAutoResolve(b)
	}
	r := rand.New(rand.NewSource(gx.Seed + int64(gx.Turn*31+b.P*7+b.R)))
	na, _ := gx.count(b.Att)
	nd, _ := gx.count(b.Def)
	win := r.Float64()*float64(nd+3) > r.Float64()*float64(na+3)
	return win
}

func (gx *Galaxy) applyBattle(b GxBattle, won bool) {
	pl := &gx.Planets[b.P]
	g := &pl.Regions[b.R]
	switch {
	case !b.Defense && won:
		gx.capture(b.P, b.R, 0)
	case !b.Defense:
		gx.log(fmt.Sprintf("%s의 %s 공격에 실패했습니다.", pl.Name, g.Name))
	case won:
		gx.log(fmt.Sprintf("%s의 %s을(를) 지켜 냈습니다.", pl.Name, g.Name))
	default:
		gx.capture(b.P, b.R, b.Att)
	}
}

func (gx *Galaxy) prepareBattle(b *GxBattle) error {
	if gx.isContinent() {
		if err := gx.continentPrepare(b); err != nil {
			return err
		}
	}
	if gx.Colony != nil && !b.Defense && !b.Prepared {
		if err := gx.colonyPrepareAttack(b.Att, b.P, b.R); err != nil {
			return err
		}
	}
	b.Prepared = true
	return nil
}

func (gx *Galaxy) completeBattle(b GxBattle, won bool) {
	if gx.isContinent() {
		if !gx.validContinentBattle(b) || b.ID == 0 || gx.Continent.Resolved[b.ID] {
			return
		}
		if gx.Continent.Resolved == nil {
			gx.Continent.Resolved = map[uint64]bool{}
		}
		gx.Continent.Resolved[b.ID] = true
	}
	gx.Cur = nil
	gx.applyBattle(b, won)
	if gx.isContinent() && won {
		gx.SelP, gx.SelR = b.P, b.R
	}
	if !b.Defense {
		gx.endTurn()
	}
}

func galaxyDir() string { return filepath.Join(filepath.Dir(configPath()), "galactic-campaigns") }

func galaxyOldPath() string {
	return filepath.Join(filepath.Dir(configPath()), "galactic-campaign.json")
}

func (gx *Galaxy) path() string { return filepath.Join(gx.campaignDir(), gx.ID+".json") }

func (gx *Galaxy) locked() bool { return gx.Over && !gx.Won }

func (gx *Galaxy) begin() (err error) {
	defer func() {
		if gx.isContinent() {
			gx.saveBlocked = err != nil
		}
	}()
	if !campaignAllowed(gx) {
		return fmt.Errorf("은하 정복에서는 SF 진영만 선택할 수 있습니다.")
	}
	oldID, oldCreated := gx.ID, gx.Created
	now := time.Now()
	prefix := "gx"
	if gx.isContinent() {
		prefix = "fc"
	}
	gx.ID = fmt.Sprintf("%s-%s-%04d", prefix, now.Format("20060102-150405"), now.Nanosecond()/100000%10000)
	for i := 2; ; i++ {
		if _, err := storageRead(gx.path()); err != nil {
			break
		}
		gx.ID = fmt.Sprintf("%s-%s-%04d-%d", prefix, now.Format("20060102-150405"), now.Nanosecond()/100000%10000, i)
	}
	gx.Created = now.Unix()
	b, err := json.Marshal(gx)
	if err != nil {
		gx.ID, gx.Created = oldID, oldCreated
		return err
	}
	if err = storageWrite(filepath.Join(gx.campaignDir(), gx.ID+".start.json"), b); err != nil {
		gx.ID, gx.Created = oldID, oldCreated
		return err
	}
	return gx.save()
}

func (gx *Galaxy) save() error {
	if gx.isContinent() && !campaignAllowed(gx) {
		return fmt.Errorf("대륙 캠페인에서는 판타지 진영만 선택할 수 있습니다.")
	}
	if gx.ID == "" {
		return gx.begin()
	}
	return gx.saveTo(gx.path())
}

func (gx *Galaxy) saveTo(path string) error {
	previous := gx.Updated
	gx.Updated = time.Now().Unix()
	b, err := json.Marshal(gx)
	if err == nil {
		err = storageWrite(path, b)
	}
	if err != nil {
		gx.Updated = previous
	}
	if gx.isContinent() {
		gx.saveBlocked = err != nil
	}
	return err
}

func readGalaxy(path string) *Galaxy {
	b, err := storageRead(path)
	if err != nil {
		return nil
	}
	if nb, _, ok := migGalaxy(b); ok {
		b = nb
		_ = storageWrite(path, b)
	}
	gx := &Galaxy{}
	if len(b) > 20*1024*1024 || json.Unmarshal(b, gx) != nil || len(gx.Planets) == 0 || len(gx.Fac) == 0 || len(gx.Fac) > 8 {
		return nil
	}
	for i := range gx.Fac {

		if GD.CivByKey[gx.Fac[i].Civ] == nil {
			return nil
		}
	}
	if gx.isContinent() && !campaignAllowed(gx) {
		return nil
	}
	gx.colonyEnsure()
	gx.recoverInterruptedBattle()
	return gx
}

func (gx *Galaxy) recoverInterruptedBattle() {
	if gx.Cur == nil {
		return
	}
	b := *gx.Cur
	gx.Cur = nil
	if b.P < 0 || b.P >= len(gx.Planets) || b.R < 0 || b.R >= len(gx.Planets[b.P].Regions) ||
		b.Att < 0 || b.Att >= len(gx.Fac) || b.Def < -1 || b.Def >= len(gx.Fac) ||
		gx.Planets[b.P].Regions[b.R].Owner != b.Def {
		return
	}

	b.Prepared = true
	if gx.isContinent() {
		gx.nextContinentBattle(&b)
		if gx.Continent.Resolved[b.ID] {
			return
		}
	}
	for i := range gx.Pending {
		p := &gx.Pending[i]
		if p.P == b.P && p.R == b.R && p.Att == b.Att && p.Def == b.Def {
			p.Prepared = true
			return
		}
	}
	gx.Pending = append([]GxBattle{b}, gx.Pending...)
}

func migrateGalaxy() {
	old := galaxyOldPath()
	gx := readGalaxy(old)
	if gx == nil {
		return
	}
	if gx.ID == "" {
		now := time.Now()
		gx.ID = "gx-" + now.Format("20060102-150405") + "-old"
		gx.Created = now.Unix()
	}
	if gx.save() != nil {
		return
	}
	if b, err := storageRead(old); err == nil {
		if err := storageWrite(old+".voda", b); err == nil {
			storageRemove(old)
		}
	}
}

type GxSave struct {
	ID       string
	Gx       *Galaxy
	HasStart bool
}

func listGalaxies() []GxSave {
	migrateGalaxy()
	kuli, _ := storageList(galaxyDir())
	var out []GxSave
	for _, n := range kuli {
		if !strings.HasSuffix(n, ".json") || strings.HasSuffix(n, ".start.json") {
			continue
		}
		gx := readGalaxy(filepath.Join(galaxyDir(), n))
		if gx == nil || gx.isContinent() {
			continue
		}
		gx.ID = strings.TrimSuffix(n, ".json")
		_, err := storageRead(filepath.Join(galaxyDir(), gx.ID+".start.json"))
		out = append(out, GxSave{ID: gx.ID, Gx: gx, HasStart: err == nil})
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].Gx.Updated > out[b].Gx.Updated })
	return out
}

func restartGalaxy(id string) *Galaxy {
	gx := readGalaxy(filepath.Join(galaxyDir(), id+".start.json"))
	if gx == nil {
		return nil
	}
	gx.ID = ""
	if gx.begin() != nil {
		return nil
	}
	return gx
}

func deleteGalaxy(id string) {
	storageRemove(filepath.Join(galaxyDir(), id+".json"))
	storageRemove(filepath.Join(galaxyDir(), id+".start.json"))
}

func (gx *Galaxy) title() string {
	return fmt.Sprintf("%s · 경쟁 %d · %s", gxFacName(gx, 0), len(gx.Fac)-1, diffNames[clampi(gx.Diff, 0, len(diffNames)-1)])
}

func (gx *Galaxy) ranking() []int {
	var out []int
	for i := range gx.Fac {
		out = append(out, i)
	}
	sort.SliceStable(out, func(a, b int) bool {
		na, _ := gx.count(out[a])
		nb, _ := gx.count(out[b])
		return na > nb
	})
	return out
}
