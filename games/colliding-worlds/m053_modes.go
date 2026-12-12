package main

import (
	"fmt"
	"math"
	"math/rand"
	"time"
)

type ModeDef struct{ Key, Name, Desc string }

var gameModes = []ModeDef{
	{"random", "랜덤 맵", "기본 규칙. 모든 적을 물리치면 승리합니다. 유물은 사원에 보관하면 보너스만 줍니다."},
	{"regicide", "국왕 수호전", "모두 왕과 성 하나를 가지고 시작합니다. 왕을 잃으면 패배합니다."},
	{"deathmatch", "데스매치", "식량 20000, 나무 20000, 금 10000, 석재 5000으로 시작하는 전면전입니다."},
	{"sudden", "서든 데스", "마을 회관을 하나만 가질 수 있습니다. 마을 회관을 잃으면 패배합니다."},
	{"wonderrace", "문화 승리", "전투가 없습니다. 먼저 기념물을 완성한 플레이어가 승리합니다."},
	{"defendwonder", "기념물 지키기", "1번 팀(또는 1번 플레이어)이 기념물을 지키고, 나머지가 공격합니다. 제한 시간까지 버티면 수비 승리."},
	{"relic", "성물 쟁탈", "맵 가운데 유물 하나를 수도원에 100년 동안 보관하면 승리합니다."},
	{"battleroyale", "배틀 로얄", "군대만 가지고 시작합니다. 안전 지대가 점점 줄어들며, 마지막까지 남은 플레이어가 승리합니다."},
	{tacMode, "전술 전투", "일꾼과 채집 없이 본부와 거점을 두고 분대 단위로 싸웁니다. 거점을 점령해 상대의 승리 점수를 0으로 만들거나 상대 본부를 파괴하면 승리합니다."},
}

// legacyModes were skirmish modes of earlier releases. They are no longer offered, but saves
// that use them still load and play to the end under their rules (and show these names).
var legacyModes = []ModeDef{
	{"culture", "기념물 보유 승리", ""},
	{"relicwin", "유물 승리", ""},
	{"frontierwars", "개척 전쟁", ""},
	{"koth", "고지 점령전", ""},
	{"turbo", "쾌속 랜덤 맵", ""},
}

// modeOffered: the mode is in the skirmish setup list.
func modeOffered(k string) bool {
	for _, m := range gameModes {
		if m.Key == k {
			return true
		}
	}
	return false
}

func modeName(k string) string {
	for _, m := range legacyModes {
		if m.Key == k {
			return m.Name
		}
	}
	for _, m := range gameModes {
		if m.Key == k {
			return m.Name
		}
	}
	if k == "campaign" {
		return "캠페인"
	}
	// unknown keys (old saves) play as the basic random map
	return gameModes[0].Name
}

func modeKnown(k string) bool {
	for _, m := range legacyModes {
		if m.Key == k {
			return true
		}
	}
	for _, m := range gameModes {
		if m.Key == k {
			return true
		}
	}
	return false
}

var mapSizes = []struct {
	N    int
	Name string
}{{96, "아주 작게(2인)"}, {120, "작게(3인)"}, {144, "중간(4인)"}, {168, "보통(6인)"}, {200, "크게(8인)"}}

const yearSec = 3.0

const (
	wonderYears = 200
	relicYears  = 200
	hillYears   = 200
	ctrYears    = 100
	defendSec   = 1200
)

var startRes = [][4]float64{{200, 200, 100, 200}, {500, 500, 300, 300}, {1000, 1000, 1000, 1000}}

func NewGame(s Settings) *Game {
	s = v22PrepareSettings(s)
	tacFixSettings(&s)
	if s.Seed == 0 {
		s.Seed = time.Now().UnixNano()
	}
	if s.MapSize == 0 {
		s.MapSize = 120
	}
	if s.PopLimit == 0 {
		s.PopLimit = 200
	}
	if s.Mode == "turbo" {
		s.Turbo = true
	}
	g := &Game{S: s, byID: map[int]*Ent{}, rng: rand.New(rand.NewSource(s.Seed)), Flags: map[string]bool{}, HillOwner: -1, Human: -1}
	if s.Mode == tacMode {
		g.Tac = newTacState()
	}
	n := s.MapSize
	g.Map = NewMap(n, n)
	g.Map.Friend = g.Allied
	g.Map.Kind = sfResolvePlanet(resolveMapKey(s.MapType, g.rng), g.rng)
	setPlanet(g.Map.Kind)
	for i, ps := range s.Players {
		g.P = append(g.P, g.newPlayer(i, ps))
		if ps.Human && g.Human < 0 {
			g.Human = i
		}
	}
	if g.Human < 0 {
		g.Human = 0
	}
	g.setupDiplomacy()
	g.refreshTeamUnits()
	g.grid = make([][]int32, n*n)
	starts := g.genTerrain()
	g.freezeSea()
	resv := g.reserveBases(starts)
	for i, p := range g.P {
		g.placeStart(p, starts[i])
	}
	g.genResources(starts, resv)
	g.unblockStarts(starts)
	g.dropIcedFish()
	if g.Tac == nil {
		g.genMegas(starts)
	}
	g.applyModeSetup(starts)
	g.mctx = nil

	for _, e := range g.Kuli {
		if e.T == EUnit && !e.IsShip() && !g.Map.Passable(int(e.X), int(e.Y), false) {
			x, y, _ := g.Map.FreeNear(int(e.X), int(e.Y), false)
			e.X, e.Y = float64(x)+0.5, float64(y)+0.5
		}
	}
	if s.Campaign != nil {
		g.Script = s.Campaign
		s.Campaign.Setup(g)
	}
	for _, p := range g.P {
		g.grantFreeTechs(p)
		g.refreshStats(p)
		for _, e := range g.Kuli {
			if e.Owner == p.ID && e.T == EBuilding && e.Built {
				e.HP = e.St.HP
			}
		}
	}
	g.Msgs = nil
	g.rebuildGrid()
	g.updatePop()
	g.updateVisibility()
	if s.Campaign == nil {
		g.msg(modeName(s.Mode)+" — "+mapName(g.Map.Kind), hexc(0xf0d890))
		if s.Treaty > 0 {
			g.msg(fmt.Sprintf("휴전: %d분 동안 공격할 수 없습니다.", int(s.Treaty/60)), hexc(0xd0d0d0))
		}
		if hp := g.P[g.Human]; s.Mode == "regicide" && hp.Human {
			g.msg(fmt.Sprintf("왕을 잃으면 패배합니다. 왕을 골라 %s을(를) 오른쪽 클릭하면 안에 숨습니다.", bldNameFor(hp, BCastle)), hexc(0xf0d890))
		}
	}
	return g
}

func mapName(k string) string {
	for _, m := range mapTypes {
		if m.Key == k {
			return m.Name
		}
	}
	return k
}

var aiNames = []string{"알폰소", "바실리오스", "브리안", "윌리엄", "오다", "테무진", "아르다시르", "알라딘", "프리드리히", "메흐메트", "하랄", "이차코아틀", "아틸라", "을지문덕", "파칼", "엘 시드", "파차쿠티", "아크바르", "마르코", "이슈트반", "드미트리", "타리크", "유디트", "순디아타", "엔히크", "바인나웅", "수리야바르만", "하얌 우룩", "레러이", "크룸", "쾨텐", "비타우타스", "티무르", "필리프", "로제로", "얀 지슈카", "야드비가", "비지아", "라자라자", "미히라", "아우구스투스", "티그라네스", "타마르", "아구다", "아보기", "유비", "조조", "손권", "라우타로", "네메켄", "티비리사", "크누트", "알프레드", "야로슬라프"}

func (g *Game) newPlayer(i int, ps PlayerSetup) *Player {
	civ := GD.CivByKey[ps.CivKey]
	if civ == nil {

		var pool []*CivData
		for _, c := range GD.Civs {
			if civAllowed(c, g.S.Ancient) && (g.S.FactionFamily == "" || v22FamilyAllowed(c, g.S.FactionFamily)) {
				pool = append(pool, c)
			}
		}
		civ = pool[g.rng.Intn(len(pool))]
	}
	p := &Player{ID: i, Civ: playerCiv(civ, g.S.AllTech, g.S.Ancient), ColorIdx: ps.Color, Color: playerColors[ps.Color%len(playerColors)], Team: ps.Team, Human: ps.Human,
		Techs: map[int]bool{}, Busy: map[int]bool{}, Tier: map[string]int{}, HeroMade: map[int]bool{}, cache: map[int]*Stats{}}
	p.PopMax = g.S.PopLimit
	p.tac = g.Tac != nil
	p.Eco = Eco{Gather: [4]float64{1, 1, 1, 1}, TrainSpeed: map[BKind]float64{}, BldCost: map[BKind]float64{}, FreeTechs: map[int]bool{}, FishMul: 1}
	for k := BKind(0); k < NumBKinds; k++ {
		p.Eco.TrainSpeed[k] = 1
	}
	if g.S.Sandbox {

		p.Human = true
		p.Name = fmt.Sprintf("%d. %s", i+1, civ.Name)
	} else if ps.Human && shotPath == "" {
		p.Name = "플레이어"
	} else if ps.Human {
		p.Name = "플레이어"
		p.AI = newAI(g, p, 2)
		p.RevealAll = false
	} else {
		p.Name = leaderName(g, civ)
		p.AI = newAI(g, p, g.S.Difficulty)
	}
	r := startRes[clampi(g.S.StartRes, 0, len(startRes)-1)]
	if g.S.Mode == "deathmatch" {
		r = [4]float64{20000, 20000, 10000, 5000}
	}
	if g.S.Turbo && g.S.StartRes == 0 {
		r = [4]float64{500, 500, 300, 300}
	}
	p.Res = r
	if g.S.Reveal == 1 {
		p.RevealAll = true
	} else if g.S.Reveal == 2 {
		p.RevealAll, p.NoFog = true, true
	}
	applyCivBonuses(g, p)
	return p
}

func clampi(v, a, b int) int {
	if v < a {
		return a
	}
	if v > b {
		return b
	}
	return v
}

func teamOf(p *Player) int {
	if p.Team > 0 {
		return p.Team
	}
	return 100 + p.ID
}

func (g *Game) setupDiplomacy() {
	for _, p := range g.P {
		p.Diplomacy = make([]int, len(g.P))
		for _, q := range g.P {
			if teamOf(p) == teamOf(q) {
				p.Diplomacy[q.ID] = 1
			}
		}
	}
	switch g.S.Mode {
	case "wonderrace":
		for _, p := range g.P {
			for i := range p.Diplomacy {
				p.Diplomacy[i] = 1
			}
		}
	case "defendwonder":
		def := teamOf(g.P[0])
		for _, p := range g.P {
			for _, q := range g.P {
				if (teamOf(p) == def) == (teamOf(q) == def) {
					p.Diplomacy[q.ID] = 1
				} else {
					p.Diplomacy[q.ID] = 0
				}
			}
		}
	}
}

func (g *Game) Allied(a, b int) bool {
	if a < 0 || b < 0 {
		return false
	}
	return a == b || g.P[a].Diplomacy[b] == 1
}

func (g *Game) shoreline() {
	m := g.Map
	cp := make([]Terrain, len(m.T))
	copy(cp, m.T)
	at := func(x, y int) Terrain {
		if !m.In(x, y) {
			return TWater
		}
		return cp[m.I(x, y)]
	}
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			i := m.I(x, y)
			t := cp[i]
			nearLand, nearWater := false, false
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					o := at(x+dx, y+dy)
					if o == TWater {
						nearWater = true
					} else if o != TShallow {
						nearLand = true
					}
				}
			}
			if t == TWater && nearLand {
				m.T[i] = TShallow
			} else if t != TWater && t != TShallow && nearWater {
				m.T[i] = TSand
			}
		}
	}
}

func (g *Game) carve(x0, y0, x1, y1, w int) {
	m := g.Map
	steps := int(math.Hypot(float64(x1-x0), float64(y1-y0)))
	wob := g.rng.Float64() * 6
	for s := 0; s <= steps; s++ {
		f := float64(s) / math.Max(1, float64(steps))
		px := float64(x0) + float64(x1-x0)*f
		py := float64(y0) + float64(y1-y0)*f
		off := math.Sin(f*6+wob) * 3
		nx, ny := -float64(y1-y0), float64(x1-x0)
		l := math.Hypot(nx, ny)
		if l > 0 {
			px += nx / l * off
			py += ny / l * off
		}
		for dy := -w; dy <= w; dy++ {
			for dx := -w; dx <= w; dx++ {
				x, y := int(px)+dx, int(py)+dy
				if m.In(x, y) && m.T[m.I(x, y)] == TForest {
					m.T[m.I(x, y)] = TGrass2
				}
			}
		}
	}
}

func (g *Game) reserveBases(starts []Pt) []bool {
	m := g.Map
	resv := make([]bool, m.W*m.H)
	if g.mctx != nil {
		copy(resv, g.mctx.lanes)
	}
	for _, s := range starts {
		lo, hi := -3, 6
		if g.Tac != nil {
			lo, hi = -10, 14 // 본부와 본부 방어 시설 자리
		}
		for dy := lo; dy <= hi; dy++ {
			for dx := lo; dx <= hi; dx++ {
				if m.In(s.X+dx, s.Y+dy) {
					resv[m.I(s.X+dx, s.Y+dy)] = true
				}
			}
		}
	}
	return resv
}

func (g *Game) placeStart(p *Player, s Pt) {
	if g.Tac != nil {
		g.tacPlaceStart(p, s)
		return
	}
	mode := g.S.Mode
	if mode == "battleroyale" {
		g.placeArmy(p, s)
		return
	}
	nomad := mapDefOf(g.Map.Kind).Nomad
	var tc *Ent
	if !nomad {
		tc = g.PlaceBuilding(p.ID, BTownCenter, s.X, s.Y, true)
	}
	cx, cy := s.X+2, s.Y+2
	nv := 3
	switch p.Civ.Key {
	case "Chinese":
		nv += 3
		p.Res[0] -= 200
		p.Res[1] -= 50
	case "Mayans":
		nv++
		p.Res[0] -= 50
	}
	if nomad {
		p.Res[1] += 275
	}
	for i := 0; i < nv; i++ {
		x, y, _ := g.Map.FreeNear(cx+5+i%3, cy+5+i/3, false)
		if nomad {
			a := float64(i) / float64(nv) * 2 * math.Pi
			x, y, _ = g.Map.FreeNear(cx+int(math.Cos(a)*4), cy+int(math.Sin(a)*4), false)
		}
		v := g.SpawnUnit(p.ID, 83, float64(x)+0.5, float64(y)+0.5)
		v.Dir = math.Pi * 0.25
	}
	scout := 448
	switch p.Civ.Key {
	case "Aztecs", "Mayans", "Incas", "Mapuche", "Muisca", "Tupi":
		if p.Civ.HasUnit(751) {
			scout = 751
		}
	}
	if p.Civ.Ancient != AncientNone && !p.Civ.HasUnit(scout) {
		if a := ancAltFor(p.Civ, scout); a != 0 {
			scout = a
		}
	}
	x, y, _ := g.Map.FreeNear(cx+7, cy+1, false)
	g.SpawnUnit(p.ID, scout, float64(x)+0.5, float64(y)+0.5)
	if p.Civ.Key == "Georgians" && p.Civ.HasUnit(goliCartID) {
		x, y, _ = g.Map.FreeNear(cx-6, cy+1, false)
		g.SpawnUnit(p.ID, goliCartID, float64(x)+0.5, float64(y)+0.5)
	}
	if tc != nil {
		tc.Rally, tc.RX, tc.RY = false, 0, 0
	}
	if mode == "regicide" {
		g.placeKing(p, cx, cy)
	}
}

func (g *Game) placeKing(p *Player, cx, cy int) {

	var castle *Ent
	for try := 0; try < 60; try++ {
		a := g.rng.Float64() * 2 * math.Pi
		d := 9 + g.rng.Float64()*3
		x, y := cx+int(math.Cos(a)*d)-2, cy+int(math.Sin(a)*d)-2
		if g.canPlaceFree(x, y, 4) {
			castle = g.PlaceBuilding(p.ID, BCastle, x, y, true)
			break
		}
	}
	x, y, _ := g.Map.FreeNear(cx-2, cy+5, false)
	if castle != nil && p.Human {

		x, y, _ = g.Map.FreeNear(int(castle.X)+castle.fw(), int(castle.Y)+castle.fh(), false)
	}
	k := g.SpawnUnit(p.ID, kingUnitID, float64(x)+0.5, float64(y)+0.5)
	k.King = true
	if castle != nil && !p.Human && g.canGarrison(k, castle) {
		g.enter(k, castle)
	}
	for i := 0; i < 4; i++ {
		x, y, _ := g.Map.FreeNear(cx+5+i, cy+6, false)
		g.SpawnUnit(p.ID, 83, float64(x)+0.5, float64(y)+0.5)
	}
}

func (g *Game) canPlaceFree(x, y, s int) bool {
	m := g.Map
	for ty := y; ty < y+s; ty++ {
		for tx := x; tx < x+s; tx++ {
			if !m.In(tx, ty) || m.Occ[m.I(tx, ty)] != 0 || m.T[m.I(tx, ty)] == TWater || m.T[m.I(tx, ty)] == TShallow || m.T[m.I(tx, ty)] == TForest {
				return false
			}
		}
	}
	return true
}

func (g *Game) placeArmy(p *Player, s Pt) {
	var pool []int
	for _, l := range LinesFor(p.Civ) {
		if l.Bld == BDock || l.Key == "villager" || l.Key == "monk" || l.Key == "missionary" || l.Key == "petard" || l.Key == "trebuchet" || l.Hero {
			continue
		}
		t := 0
		for i, a := range l.Ages {
			if a <= 2 {
				t = i
			}
		}
		if l.Ages[0] > 2 {
			continue
		}
		pool = append(pool, l.Tiers[t][0])
	}
	for i := 0; i < 14 && len(pool) > 0; i++ {
		uid := pool[g.rng.Intn(len(pool))]
		if i == 0 {
			for _, uu := range p.Civ.UU {
				if !integratedUU[uu.ID] && GD.Units[uu.ID].Cat != "ship" {
					uid = uu.ID
				}
			}
		}
		x, y, _ := g.Map.FreeNear(s.X+2+i%4, s.Y+2+i/4, false)
		g.SpawnUnit(p.ID, uid, float64(x)+0.5, float64(y)+0.5)
	}
	x, y, _ := g.Map.FreeNear(s.X, s.Y, false)
	m := g.SpawnUnit(p.ID, 125, float64(x)+0.5, float64(y)+0.5)
	_ = m
	p.Age = 2
	p.Techs[101], p.Techs[102] = true, true
	p.Res = [4]float64{0, 0, 0, 0}
}

func (g *Game) freeLand(x, y int, resv []bool) bool {
	m := g.Map
	if !m.In(x, y) {
		return false
	}
	i := m.I(x, y)
	t := m.T[i]
	return m.Occ[i] == 0 && !resv[i] && t != TWater && t != TShallow && t != TForest
}

func (g *Game) cluster(k NatKind, cx, cy, n int, amount float64, resv []bool) int {
	placed := 0
	front := []Pt{{cx, cy}}
	seen := map[Pt]bool{}
	for len(front) > 0 && placed < n {
		i := g.rng.Intn(len(front))
		p := front[i]
		front = append(front[:i], front[i+1:]...)
		if seen[p] {
			continue
		}
		seen[p] = true
		if !g.freeLand(p.X, p.Y, resv) {
			if placed == 0 && len(front) == 0 && len(seen) < 40 {
				for _, d := range dirs8 {
					front = append(front, Pt{p.X + d[0], p.Y + d[1]})
				}
			}
			continue
		}
		e := g.AddNature(k, p.X, p.Y, amount)
		if e == nil {
			continue
		}
		if k == NTree {
			e.Var = g.treeKindAt(p.X, p.Y)*3 + g.rng.Intn(3)
		}
		placed++
		for _, d := range dirs8[:4] {
			front = append(front, Pt{p.X + d[0], p.Y + d[1]})
		}
	}
	return placed
}

func (g *Game) spotNear(s Pt, r0, r1 float64, starts []Pt, resv []bool, clear int) (int, int, bool) {
	cx, cy := float64(s.X)+2, float64(s.Y)+2
	for try := 0; try < 200; try++ {
		a := g.rng.Float64() * 2 * math.Pi
		d := r0 + g.rng.Float64()*(r1-r0)
		x, y := int(cx+math.Cos(a)*d), int(cy+math.Sin(a)*d)
		ok := true
		for dy := -clear; dy <= clear && ok; dy++ {
			for dx := -clear; dx <= clear && ok; dx++ {
				if !g.freeLand(x+dx, y+dy, resv) {
					ok = false
				}
			}
		}
		if !ok {
			continue
		}
		for _, o := range starts {
			if o == s {
				continue
			}
			if math.Hypot(float64(o.X+2-x), float64(o.Y+2-y)) < d+2 {
				ok = false
			}
		}
		if ok {
			return x, y, true
		}
	}
	return 0, 0, false
}

func (g *Game) genResources(starts []Pt, resv []bool) {
	m := g.Map
	n := m.W

	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			i := m.I(x, y)
			if m.T[i] == TForest && m.Occ[i] == 0 && !resv[i] {
				if e := g.AddNature(NTree, x, y, 100); e != nil {
					e.Var = g.treeKindAt(x, y)*3 + g.rng.Intn(3)
				}
			}
		}
	}
	if g.Tac != nil {
		return // 전술 전투: 채집할 자원을 놓지 않는다
	}
	br := g.S.Mode == "battleroyale"
	for _, s := range starts {
		cx, cy := s.X+2, s.Y+2
		if br {
			continue
		}

		for i := 0; i < 4; i++ {
			x, y, _ := m.FreeNear(cx+4+i%2, cy-1+i/2*2, false)
			g.AddNature(NSheep, x, y, 100)
		}
		for k := 0; k < 2; k++ {
			if x, y, ok := g.spotNear(s, 13, 20, starts, resv, 0); ok {
				g.AddNature(NSheep, x, y, 100)
				x2, y2, _ := m.FreeNear(x+1, y, false)
				g.AddNature(NSheep, x2, y2, 100)
			}
		}

		if x, y, ok := g.spotNear(s, 8, 11, starts, resv, 1); ok {
			g.cluster(NBerry, x, y, 6, 125, resv)
		}

		ndeer := 3
		if g.Map.Kind == "steppe" {
			ndeer = 6
		}
		for k := 0; k < ndeer; k++ {
			if x, y, ok := g.spotNear(s, 14, 22, starts, resv, 0); ok {
				g.AddNature(NDeer, x, y, 140)
			}
		}
		for k := 0; k < 2; k++ {
			if x, y, ok := g.spotNear(s, 14, 20, starts, resv, 0); ok {
				g.AddNature(NBoar, x, y, 340)
			}
		}

		if x, y, ok := g.spotNear(s, 9, 12, starts, resv, 1); ok {
			g.cluster(NGold, x, y, 7, 800, resv)
		}
		for k := 0; k < 2; k++ {
			if x, y, ok := g.spotNear(s, 17, 25, starts, resv, 1); ok {
				g.cluster(NGold, x, y, 4, 800, resv)
			}
		}
		if x, y, ok := g.spotNear(s, 10, 13, starts, resv, 1); ok {
			g.cluster(NStone, x, y, 5, 350, resv)
		}
		if x, y, ok := g.spotNear(s, 18, 25, starts, resv, 1); ok {
			g.cluster(NStone, x, y, 4, 350, resv)
		}

		for k := 0; k < 2; k++ {
			if x, y, ok := g.spotNear(s, 10, 15, starts, resv, 1); ok {
				g.cluster(NTree, x, y, 28, 100, resv)
			}
		}
		for k := 0; k < 4; k++ {
			if x, y, ok := g.spotNear(s, 6, 9, starts, resv, 0); ok {
				g.cluster(NTree, x, y, 1, 100, resv)
			}
		}
	}

	for k := 0; k < n*n/260; k++ {
		x, y := g.rng.Intn(n), g.rng.Intn(n)
		if m.T[m.I(x, y)] == TWater || (m.T[m.I(x, y)] == TShallow && g.rng.Intn(3) == 0) {
			g.AddNature(NFish, x, y, 225)
		}
	}

	mc := g.mctx
	if mc == nil {
		mc = g.newMapCtx()
		mc.starts = starts
	}
	mc.resv = resv
	if d := mapDefOf(g.Map.Kind); d.Res != nil && !br {
		d.Res(mc)
	} else if !br {
		for k := 0; k < len(starts); k++ {
			x, y := n/4+g.rng.Intn(n/2), n/4+g.rng.Intn(n/2)
			g.cluster(NGold, x, y, 4, 800, resv)
		}
	}

	if d := mapDefOf(g.Map.Kind); !br && g.S.Campaign == nil && !d.Nomad {
		if !d.NoLink && (d.Shape != nil || d.Mask != nil) && !voidMap() {
			// trees dropped next to a base must not seal it in
			cityUnblock(mc)
		}
		mc.topUpStarts()
	}

	if g.S.Mode == "relic" {
		x, y, _ := m.FreeNear(n/2, n/2, false)
		g.AddNature(NRelic, x, y, 0)
		g.relics = 1
	} else if !br {
		g.placeRelics(starts, resv)
	}
}

func (g *Game) quietAge(p *Player, age int) {
	for p.Age < age {
		p.Techs[ageTechs[p.Age]] = true
		p.Age++
		applyAgeBonuses(g, p)
	}
	p.invalidate()
	g.ageBuildings(p)
}

func (g *Game) applyModeSetup(starts []Pt) {
	for _, p := range g.P {
		if g.S.StartAge > 0 && g.S.Mode != "battleroyale" {
			g.quietAge(p, g.S.StartAge)
		}
	}
	switch g.S.Mode {
	case tacMode:
		if g.Tac != nil {
			g.tacSetup(starts)
		}
	case "frontierwars":
		for i, p := range g.P {
			g.quietAge(p, 1)
			g.empireWarsBase(p, starts[i])
		}
	case "defendwonder":
		def := teamOf(g.P[0])
		for i, p := range g.P {
			g.quietAge(p, 3)
			if teamOf(p) == def {
				s := starts[i]
				for try := 0; try < 80; try++ {
					a := g.rng.Float64() * 2 * math.Pi
					d := 8 + g.rng.Float64()*4
					x, y := s.X+2+int(math.Cos(a)*d)-2, s.Y+2+int(math.Sin(a)*d)-2
					if g.canPlaceFree(x, y, 5) {
						w := g.PlaceBuilding(p.ID, BWonder, x, y, true)
						w.Age = 3
						break
					}
				}
				p.Res = [4]float64{3000, 3000, 2000, 5000}
			} else {
				p.Res = [4]float64{5000, 5000, 4000, 1000}
			}
		}
	case "koth":
		cx, cy := soridasHillPos(g)
		for dy := -3; dy <= 3; dy++ {
			for dx := -3; dx <= 3; dx++ {
				x, y := cx+dx, cy+dy
				i := g.Map.I(x, y)
				if id := g.Map.Occ[i]; id != 0 {
					if e := g.byID[int(id)]; e != nil && e.T == ENature {
						e.Dead = true
					}
					g.Map.Occ[i] = 0
				}
				if g.Map.T[i] == TWater || g.Map.T[i] == TShallow || g.Map.T[i] == TForest {
					g.Map.T[i] = TGrass
				}
			}
		}
		mon := g.AddNature(NMonument, cx, cy, 0)
		mon.X, mon.Y = float64(cx)+0.5, float64(cy)+0.5
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				g.Map.Occ[g.Map.I(cx+dx, cy+dy)] = int32(mon.ID)
			}
		}
		g.Hill = mon
	case "battleroyale":
		g.storm = float64(g.Map.W) * 0.72
	}
}

func (g *Game) empireWarsBase(p *Player, s Pt) {
	cx, cy := s.X+2, s.Y+2
	near := func(k NatKind) *Ent { return g.nearestRes(float64(cx), float64(cy), []NatKind{k}, 30, 0) }
	campBy := func(k BKind, r *Ent) *Ent {
		if r == nil {
			return nil
		}
		for rad := 2; rad < 7; rad++ {
			for _, d := range dirs8 {
				x, y := int(r.X)+d[0]*rad, int(r.Y)+d[1]*rad
				if g.canPlaceFree(x, y, 2) {
					return g.PlaceBuilding(p.ID, k, x, y, true)
				}
			}
		}
		return nil
	}
	vil := func(t *Ent, n int) {
		for i := 0; i < n && t != nil; i++ {
			x, y, _ := g.Map.FreeNear(int(t.X)+1, int(t.Y)+1, false)
			v := g.SpawnUnit(p.ID, 83, float64(x)+0.5, float64(y)+0.5)
			g.CmdGather(v, t)
		}
	}
	wood := near(NTree)
	campBy(BLumber, wood)
	vil(wood, 6)
	gold := near(NGold)
	campBy(BMining, gold)
	vil(gold, 3)
	berry := near(NBerry)
	campBy(BMill, berry)
	vil(berry, 3)

	farms := 0
	for _, o := range [][2]int{{-3, -3}, {4, -3}, {-3, 4}, {4, 4}, {-6, 0}, {7, 0}, {0, -6}, {0, 7}} {
		if farms >= 5 {
			break
		}
		x, y := s.X+o[0], s.Y+o[1]
		fk := farmKindOf(p)
		if g.canPlaceFree(x, y, bdefs[fk].Size) {
			f := g.PlaceBuilding(p.ID, fk, x, y, true)
			vil(f, fieldSlots(fk))
			farms++
		}
	}

	houses := 0
	for try := 0; try < 200 && houses < 4; try++ {
		a := g.rng.Float64() * 2 * math.Pi
		d := 7 + g.rng.Float64()*4
		x, y := cx+int(math.Cos(a)*d), cy+int(math.Sin(a)*d)
		if g.canPlaceFree(x, y, 2) {
			if !p.Eco.NoHouses && p.Civ.HasBuilding(bdefs[BHouse].DataID) {
				g.PlaceBuilding(p.ID, BHouse, x, y, true)
			}
			houses++
		}
	}
	for try := 0; try < 100; try++ {
		a := g.rng.Float64() * 2 * math.Pi
		x, y := cx+int(math.Cos(a)*9), cy+int(math.Sin(a)*9)
		if g.canPlaceFree(x, y, 3) {
			g.PlaceBuilding(p.ID, BBarracks, x, y, true)
			break
		}
	}
	p.Techs[202] = true
	p.Res = [4]float64{200, 200, 100, 200}
}

func (g *Game) alive(p *Player) bool {
	switch g.S.Mode {
	case "regicide":
		if g.count(p.ID, func(e *Ent) bool { return e.T == EUnit && e.King }) == 0 {
			return false
		}
	case "sudden":
		if g.Time > 1 && g.count(p.ID, func(e *Ent) bool { return e.T == EBuilding && e.BK == BTownCenter }) == 0 {
			return false
		}
	case "battleroyale":
		return g.count(p.ID, func(e *Ent) bool { return e.T == EUnit }) > 0
	}
	return g.count(p.ID, func(e *Ent) bool {
		return (e.T == EUnit && !e.IsHerd()) || (e.T == EBuilding && !isFieldK(e.BK))
	}) > 0
}

func (g *Game) defeat(p *Player, why string) {
	if p.Defeated {
		return
	}
	p.Defeated = true
	for _, e := range g.Kuli {
		if e.Owner == p.ID && !e.Dead {
			if e.T == EBuilding {
				g.occupy(e, false)
			}
			e.Dead = true
		}
	}
	g.msg(p.Name+"("+p.Civ.Name+")이(가) 패배했습니다. "+why, hexc(0xff9080))
}

func (g *Game) win(team int, why string) {
	if g.Over {
		return
	}
	g.Over = true
	g.Winner = team
	if teamOf(g.P[g.Human]) == team {
		g.WinText = "승리! " + why
	} else {
		g.WinText = "패배. " + why
	}
}

func (g *Game) checkModes() {
	if g.Over || g.Tac != nil {
		return // 전술 전투의 승패는 tacScoreTick 이 정한다
	}
	dt := g.Time - g.ModeT
	g.ModeT = g.Time
	if dt <= 0 || dt > 2 {
		dt = 0.25
	}
	for _, p := range g.P {
		if !p.Defeated && !g.alive(p) {
			why := ""
			switch g.S.Mode {
			case "regicide":
				why = "왕이 죽었습니다."
			case "sudden":
				why = "마을 회관을 잃었습니다."
			}
			g.defeat(p, why)
		}
	}

	teams := map[int]bool{}
	for _, p := range g.P {
		if !p.Defeated {
			teams[teamOf(p)] = true
		}
	}

	if len(teams) > 1 && g.S.Mode != "defendwonder" && g.S.Mode != "wonderrace" && g.S.Campaign == nil {
		all := true
		var alive []*Player
		for _, p := range g.P {
			if !p.Defeated {
				alive = append(alive, p)
			}
		}
		for _, a := range alive {
			for _, b := range alive {
				if a != b && a.Diplomacy[b.ID] != 1 {
					all = false
				}
			}
		}
		if all && len(alive) > 0 {
			t := teamOf(alive[0])
			if !g.P[g.Human].Defeated {
				t = teamOf(g.P[g.Human])
			}
			g.win(t, "남은 플레이어가 모두 동맹입니다.")
			return
		}
	}
	if g.S.Mode == "defendwonder" {

		def := teamOf(g.P[0])
		defAlive, attAlive := false, false
		for _, p := range g.P {
			if !p.Defeated {
				if teamOf(p) == def {
					defAlive = true
				} else {
					attAlive = true
				}
			}
		}
		wonders := 0
		for _, e := range g.Kuli {
			if !e.Dead && e.T == EBuilding && e.BK == BWonder && e.Built && teamOf(g.P[e.Owner]) == def {
				wonders++
			}
		}
		att := -1
		for _, p := range g.P {
			if teamOf(p) != def {
				att = teamOf(p)
				break
			}
		}
		if wonders == 0 || !defAlive {
			g.win(att, "기념물이 무너졌습니다.")
		} else if g.Time >= defendSec || !attAlive {
			g.win(def, "기념물을 끝까지 지켰습니다.")
		}
		return
	}
	if len(teams) <= 1 && len(g.P) > 1 && g.S.Campaign == nil {
		for t := range teams {
			g.win(t, "모든 적을 물리쳤습니다.")
		}
		if len(teams) == 0 {
			g.win(-1, "")
		}
		return
	}
	if len(g.P) == 1 && g.P[0].Defeated {
		g.win(-1, "")
		return
	}
	switch g.S.Mode {
	case "wonderrace":
		for _, e := range g.Kuli {
			if !e.Dead && e.T == EBuilding && e.BK == BWonder && e.Built {
				g.win(teamOf(g.P[e.Owner]), fmt.Sprintf("%s이(가) 가장 먼저 기념물을 완성했습니다.", g.P[e.Owner].Name))
				return
			}
		}
		return
	case "koth":
		g.updateHill(dt)
		return
	case "relic":
		g.updateRelicTimer(dt, ctrYears, "유물을 지켜냈습니다.")
		return
	case "battleroyale":
		g.updateStorm(dt)
		return
	}
	if g.S.Campaign != nil && g.S.Campaign.NoStdVictory {
		return
	}
	if g.S.Mode == "relicwin" {
		g.updateRelicTimer(dt, relicYears, "모든 유물을 차지했습니다.")
	}
	if g.S.Mode != "culture" {
		return
	}

	for _, p := range g.P {
		has := false
		for _, e := range g.Kuli {
			if !e.Dead && e.T == EBuilding && e.BK == BWonder && e.Built && e.Owner == p.ID {
				has = true
				break
			}
		}
		if has {
			before := p.WonderT
			p.WonderT += dt
			if before == 0 {
				g.msg(fmt.Sprintf("%s의 기념물: %d년 뒤 승리합니다!", p.Name, wonderYears), hexc(0xf0d070))
			}
			if p.WonderT >= wonderYears*yearSec {
				g.win(teamOf(p), fmt.Sprintf("%s의 기념물이 %d년을 버텼습니다.", p.Name, wonderYears))
				return
			}
		} else {
			p.WonderT = 0
		}
	}
}

func (g *Game) updateRelicTimer(dt float64, years int, why string) {
	if g.relics == 0 {
		return
	}
	held := map[int]int{}
	for _, e := range g.Kuli {
		if !e.Dead && e.T == EBuilding && g.g8IsRelicStore(e) {
			held[teamOf(g.P[e.Owner])] += len(e.Garrison)
		}
	}
	for _, p := range g.P {
		t := teamOf(p)
		if held[t] >= g.relics {
			if p.RelicT == 0 {
				g.msg(fmt.Sprintf("%s의 팀이 유물을 모두 모았습니다: %d년 뒤 승리!", p.Name, years), hexc(0xf0d070))
			}
			p.RelicT += dt
			if p.RelicT >= float64(years)*yearSec {
				g.win(t, why)
				return
			}
		} else {
			p.RelicT = 0
		}
	}
}

func (g *Game) updateHill(dt float64) {
	h := g.Hill
	if h == nil {
		return
	}
	owners := map[int]bool{}
	g.near(h.X, h.Y, 4.5, func(o *Ent) bool {
		if o.T == EUnit && o.Owner >= 0 && o.IsMilitary() || (o.T == EUnit && o.IsVillager()) {
			owners[teamOf(g.P[o.Owner])] = true
		}
		return false
	})
	if len(owners) == 1 {
		for t := range owners {
			if g.HillOwner < 0 || teamOf(g.P[g.HillOwner]) != t {
				for _, p := range g.P {
					if teamOf(p) == t {
						g.HillOwner = p.ID
						g.msg(p.Name+"이(가) 기념비를 차지했습니다!", p.Color)
						break
					}
				}
			}
		}
	}
	if g.HillOwner >= 0 {
		p := g.P[g.HillOwner]
		if p.Defeated {
			g.HillOwner = -1
			return
		}
		for _, q := range g.P {
			if teamOf(q) == teamOf(p) {
				q.HillT += dt
			} else {
				q.HillT = 0
			}
		}
		if p.HillT >= hillYears*yearSec {
			g.win(teamOf(p), "기념비를 끝까지 지켰습니다.")
		}
	}
}

func (g *Game) updateStorm(dt float64) {
	n := float64(g.Map.W)
	minR := n * 0.08
	g.storm = math.Max(minR, n*0.72-g.Time*n*0.0009)
	c := n / 2
	for _, e := range g.Kuli {
		if e.T == EUnit && !e.Dead && math.Hypot(e.X-c, e.Y-c) > g.storm {
			e.HP -= 6 * dt
			if e.HP <= 0 {
				g.kill(e, -1)
			}
		}
	}
}

func (g *Game) ModeTimers() []string {
	var out []string
	for _, p := range g.P {
		if p.WonderT > 0 && g.S.Mode == "culture" {
			out = append(out, fmt.Sprintf("%s 기념물 %d년", p.Name, int(wonderYears-p.WonderT/yearSec)))
		}
		if p.RelicT > 0 && (g.S.Mode == "relic" || g.S.Mode == "relicwin") {
			ys := relicYears
			if g.S.Mode == "relic" {
				ys = ctrYears
			}
			out = append(out, fmt.Sprintf("%s 유물 %d년", p.Name, int(float64(ys)-p.RelicT/yearSec)))
		}
	}
	if g.S.Mode == "koth" && g.HillOwner >= 0 {
		p := g.P[g.HillOwner]
		out = append(out, fmt.Sprintf("기념비: %s %d년", p.Name, int(hillYears-p.HillT/yearSec)))
	}
	if g.S.Mode == "defendwonder" {
		left := defendSec - g.Time
		out = append(out, fmt.Sprintf("수비 남은 시간 %d:%02d", int(left)/60, int(left)%60))
	}
	if g.S.Treaty > g.Time {
		left := g.S.Treaty - g.Time
		out = append(out, fmt.Sprintf("휴전 %d:%02d", int(left)/60, int(left)%60))
	}
	if g.S.Mode == "battleroyale" {
		out = append(out, fmt.Sprintf("안전 지대 반경 %d", int(g.storm)))
	}
	return out
}
