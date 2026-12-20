package main

import (
	"fmt"
	"hash/fnv"
	"math"
)

// 캠페인: 역사 속 인물을 다룬 임무들. 이야기와 대사는 이 프로젝트를 위해 새로 썼다.

type Objective struct {
	Text     string
	Done     bool
	Optional bool // 선택 목표(이루지 않아도 이긴다)
	Hidden   bool // 아직 드러나지 않음
	Protect  bool // 영웅 지키기(이기면 함께 달성)
}

type Mission struct {
	Key, Campaign, Title string
	Year                 string
	Civ                  string
	Brief                []string
	Guide                []string
	Map                  string
	Size                 int
	Allies, Enemies      []string
	StartAge             int
	NoStdVictory         bool
	Ancient              bool // 고대 문명 캠페인(고대 시대 이름·병종)
	Obj                  []Objective

	CI, MI int

	setup func(g *Game, m *Mission)
	tick  func(g *Game, m *Mission)
	said  map[string]bool
	ended bool

	op             *operation
	classicOps     bool
	legacy56       bool
	legacyYamato57 bool
	legacyLevant62 bool
	legacyGoguryeo19 bool
	scn            *Scn
	facs           []*Fac
	facAt          []fpt
	objT           []float64   // 목표가 드러난 시각
	fired          map[int]int // 사건 번호 → 일어난 횟수
	base           map[int]int // destroy n 목표의 처음 개수
}

// seed: 캠페인·임무 이름으로 정한다(목록 순서가 바뀌어도 같은 임무는 같은 지형)
func (m *Mission) seed() int64 {
	h := fnv.New64a()
	name := originalCampaignName19(m.Campaign)
	if name == "고구려의 마지막 불꽃" {
		name = "고구려의 마지막 불꽃(여수-여당전쟁)"
	}
	// 명칭을 바꿔도 기존 공개판의 지형과 배치는 유지한다.
	title := originalMissionTitle(m.Campaign, m.Title)
	if m.Campaign == "고구려의 마지막 불꽃" {
		switch title {
		case "제국의 마지막 원정":
			title = "비사성의 사신"
		case "안시성":
			title = "토산 위의 성벽"
		}
	}
	if m.CI == 26 && m.MI == 4 && !m.classicOps && m.scn != nil && m.scn.Map == campData[23].Ms[4].Map {
		name, title = campData[23].Name, campData[23].Ms[4].Title
	}
	if name == levantName62 {
		name = "천상의 왕국(Kingdom of Heaven)"
		if title == "하틴 그 이후" {
			title = "하틴 패전과 피란민 호위"
		}
	}
	h.Write([]byte(name + "/" + title))
	return int64(h.Sum64() & 0x7fffffff)
}

func (m *Mission) Settings(diff int) Settings {
	// 임무마다 지도가 정해져 있다(같은 임무는 늘 같은 지형)
	s := Settings{Mode: "campaign", MapType: m.Map, MapSize: m.Size, Difficulty: diff, PopLimit: 200, Speed: 1, StartAge: m.StartAge, Campaign: m,
		Seed: m.seed(), Ancient: m.Ancient}
	s.Players = append(s.Players, PlayerSetup{CivKey: m.Civ, Human: true, Team: 1, Color: 0})
	na, ne := 0, 0
	for _, f := range m.facs {
		switch f.Stance {
		case 1:
			s.Players = append(s.Players, PlayerSetup{CivKey: f.Civ, Team: 1, Color: []int{2, 4, 6, 7}[na%4]})
			na++
		case 2:
			s.Players = append(s.Players, PlayerSetup{CivKey: f.Civ, Team: 3, Color: 5})
		default:
			s.Players = append(s.Players, PlayerSetup{CivKey: f.Civ, Team: 2, Color: []int{1, 3, 5, 7, 6}[ne%5]})
			ne++
		}
	}
	for _, p := range m.startsFor(1000) {
		s.Starts = append(s.Starts, fpt{p.X / 1000, p.Y / 1000})
	}
	return s
}

func (m *Mission) Setup(g *Game) {
	applyCampaignHeritage(g, m)
	m.said = map[string]bool{}
	m.ended = false
	for i := range m.Obj {
		m.Obj[i].Done = false
	}
	if m.setup != nil {
		m.setup(g, m)
	}
	for _, line := range m.Brief {
		g.msg(line, hexc(0xf0e0b0))
	}
}

func (m *Mission) Tick(g *Game, dt float64) {
	if g.Over || m.ended || m.tick == nil {
		return
	}
	m.tick(g, m)
}

// once는 대사를 한 번만 띄운다.
func (m *Mission) once(g *Game, key, text string) {
	if !m.said[key] {
		m.said[key] = true
		g.msg(text, hexc(0xf0e0b0))
	}
}

func (m *Mission) complete(g *Game, i int) {
	if !m.Obj[i].Done {
		m.Obj[i].Done = true
		g.msg("목표 달성: "+m.Obj[i].Text, hexc(0xa0f0a0))
	}
}

func (m *Mission) allDone() bool {
	for _, o := range m.Obj {
		if !o.Done {
			return false
		}
	}
	return true
}

func (m *Mission) victory(g *Game, why string) {
	m.ended = true
	g.win(teamOf(g.P[g.Human]), why)
}

func (m *Mission) lose(g *Game, why string) {
	m.ended = true
	g.win(-2, why)
}

// ---- 도우미 ----

func (g *Game) spawnHero(p *Player, uid int, x, y float64, label string, boost float64) *Ent {
	if u := GD.Units[uid]; u != nil && u.Cat == "ship" {
		// 배 영웅(기함)은 가까운 넓은 바다에 띄운다
		wx, wy, ok := g.seaNear(int(x), int(y), 80)
		if !ok {
			return nil
		}
		if fx, fy, ok2 := g.Map.FreeNear(wx, wy, true); ok2 {
			wx, wy = fx, fy
		}
		x, y = float64(wx)+0.5, float64(wy)+0.5
	}
	e := g.SpawnUnit(p.ID, uid, x, y)
	if e == nil {
		return nil
	}
	e.Hero, e.Label, e.Boost = true, label, boost
	e.St = entStats(p, e)
	e.HP = e.St.HP
	return e
}

func (g *Game) byLabel(label string) *Ent {
	for _, e := range g.Ents {
		if !e.Dead && e.Label == label {
			return e
		}
	}
	return nil
}

func (g *Game) townCenter(pid int) *Ent {
	for _, e := range g.Ents {
		if !e.Dead && e.Owner == pid && e.T == EBuilding && e.BK == BTownCenter {
			return e
		}
	}
	return nil
}

func (g *Game) countKind(pid int, k BKind) int {
	return g.count(pid, func(e *Ent) bool { return e.T == EBuilding && e.BK == k && e.Built })
}

func (g *Game) enemyCount(f func(e *Ent) bool) int {
	n := 0
	for _, e := range g.Ents {
		if !e.Dead && g.P[g.Human].Enemy(e.Owner) && f(e) {
			n++
		}
	}
	return n
}

// buildBase는 적·동맹 플레이어의 마을에 건물을 미리 세운다.
func (g *Game) buildBase(pid int, kinds []BKind) {
	tc := g.townCenter(pid)
	if tc == nil {
		return
	}
	cx, cy := int(tc.X)+2, int(tc.Y)+2
	for _, k := range kinds {
		s := bdefs[k].Size
		for try := 0; try < 120; try++ {
			a := g.rng.Float64() * 2 * math.Pi
			d := 6 + g.rng.Float64()*7
			x, y := cx+int(math.Cos(a)*d)-s/2, cy+int(math.Sin(a)*d)-s/2
			if g.canPlaceFree(x-1, y-1, s+2) {
				b := g.PlaceBuilding(pid, k, x, y, true)
				b.Age = g.P[pid].Age
				break
			}
		}
	}
}

func (g *Game) spawnGroup(pid, uid, n int, x, y int) []*Ent {
	var out []*Ent
	ship := GD.Units[uid] != nil && GD.Units[uid].Cat == "ship"
	if ship {
		// 배는 가까운 넓은 바다에(물이 없으면 항구를 파고, 그래도 없으면 배를 내지 않는다)
		wx, wy, ok := g.seaNear(x, y, 80)
		if !ok {
			if hx, hy, ok2 := g.harborFor(pid, x, y); ok2 {
				wx, wy, ok = hx+1, hy+1, true
			}
		}
		if !ok {
			return nil
		}
		x, y = wx, wy
	}
	for i := 0; i < n; i++ {
		if ship {
			// 배는 커서 두 칸씩 띄우고, 반드시 물 위에 놓는다
			fx, fy, ok := g.Map.FreeNear(x+(i%3)*2, y+(i/3)*2, true)
			if !ok {
				if fx, fy, ok = g.seaNear(x, y, 30); !ok {
					continue
				}
			}
			if e := g.SpawnUnit(pid, uid, float64(fx)+0.5, float64(fy)+0.5); e != nil {
				out = append(out, e)
			}
			continue
		}
		fx, fy, ok := g.Map.FreeNear(x+i%4, y+i/4, false)
		if !ok {
			// 바다 한가운데를 가리켰으면 가장 가까운 땅으로
			if fx, fy, ok = g.landNear(x, y, 60); !ok {
				continue
			}
		}
		if e := g.SpawnUnit(pid, uid, float64(fx)+0.5, float64(fy)+0.5); e != nil {
			out = append(out, e)
		}
	}
	return out
}

// landNear: (x,y)에서 가장 가까운 빈 땅 칸
func (g *Game) landNear(x, y, maxR int) (int, int, bool) {
	for r := 0; r <= maxR; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if (abs(dx) == r || abs(dy) == r) && g.Map.Passable(x+dx, y+dy, false) {
					return x + dx, y + dy, true
				}
			}
		}
	}
	return 0, 0, false
}

// seaNear: (x,y)에서 가장 가까운, 둘레가 넉넉히 물인(배가 다닐 수 있는) 빈 물 칸
func (g *Game) seaNear(x, y, maxR int) (int, int, bool) {
	m := g.Map
	open := func(tx, ty int) bool {
		if !m.Passable(tx, ty, true) {
			return false
		}
		n := 0
		for dy := -4; dy <= 4; dy += 2 {
			for dx := -4; dx <= 4; dx += 2 {
				if m.In(tx+dx, ty+dy) && m.T[m.I(tx+dx, ty+dy)].Water() {
					n++
				}
			}
		}
		return n >= 18 // 9×9 안에서 25점 중 18점 이상이 물
	}
	// 넓은 물(이어진 물 칸이 많은 곳)을 먼저 찾고, 없으면 아무 물이나
	comp, size := g.waterComps()
	for pass := 0; pass < 2; pass++ {
		for r := 0; r <= maxR; r++ {
			for dy := -r; dy <= r; dy++ {
				for dx := -r; dx <= r; dx++ {
					if abs(dx) != r && abs(dy) != r {
						continue
					}
					tx, ty := x+dx, y+dy
					if !open(tx, ty) {
						continue
					}
					if pass == 0 && size[comp[m.I(tx, ty)]] < 600 {
						continue
					}
					return tx, ty, true
				}
			}
		}
	}
	return 0, 0, false
}

// waterComps: 여울을 포함한 연결 수역마다 번호와 크기
func (g *Game) waterComps() ([]int32, []int) {
	m := g.Map
	comp := make([]int32, len(m.T))
	size := []int{0}
	var st []int
	for i := range m.T {
		if !m.T[i].Water() || comp[i] != 0 {
			continue
		}
		id := int32(len(size))
		size = append(size, 0)
		st = append(st[:0], i)
		comp[i] = id
		for len(st) > 0 {
			j := st[len(st)-1]
			st = st[:len(st)-1]
			size[id]++
			x, y := j%m.W, j/m.W
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				nx, ny := x+d[0], y+d[1]
				if m.In(nx, ny) {
					k := m.I(nx, ny)
					if m.T[k].Water() && comp[k] == 0 {
						comp[k] = id
						st = append(st, k)
					}
				}
			}
		}
	}
	return comp, size
}

// coastNear: 넓은 바다와 맞닿은 가장 가까운 땅(항구 마을 자리)
func (g *Game) coastNear(x, y, maxR int) (int, int, bool) {
	sx, sy, ok := g.seaNear(x, y, maxR)
	if !ok {
		return 0, 0, false
	}
	m := g.Map
	// 바다에서 처음 땅으로 바뀌는 곳을 (x,y) 쪽으로 거슬러 찾는다
	d := math.Hypot(float64(x-sx), float64(y-sy))
	if d < 1 {
		return x, y, true
	}
	for k := 0.0; k <= d; k++ {
		tx := sx + int(math.Round(float64(x-sx)*k/d))
		ty := sy + int(math.Round(float64(y-sy)*k/d))
		if m.In(tx, ty) && m.T[m.I(tx, ty)] != TWater && m.T[m.I(tx, ty)] != TShallow {
			// 바닷가에서 조금 안쪽
			ix := sx + int(math.Round(float64(x-sx)*math.Min(d, k+5)/d))
			iy := sy + int(math.Round(float64(y-sy)*math.Min(d, k+5)/d))
			return ix, iy, true
		}
	}
	return x, y, true
}

func (g *Game) removeStart(pid int) (int, int) {
	tc := g.townCenter(pid)
	x, y := g.Map.W/2, g.Map.H/2
	if tc != nil {
		x, y = int(tc.X)+2, int(tc.Y)+2
	}
	for _, e := range g.Ents {
		if e.Owner == pid && !e.Dead {
			g.removeQuiet(e) // 잔해·시체를 남기지 않는다
		}
	}
	return x, y
}

// buildMission: 캠페인 ci의 임무 mi(시나리오 엔진으로 만든다)
func buildMission(ci, mi int) *Mission { return buildScn(ci, mi) }

// spawnArmy: 시대에 맞는 군대를 문명 계열에서 골라 만든다.
func (g *Game) spawnArmy(p *Player, x, y, age int) {
	if age < 0 {
		return
	}
	var pool []int
	for _, l := range LinesFor(p.Civ) {
		if l.Bld == BDock || l.Bld == BTownCenter || l.Bld == BMonastery || l.Key == "sapper" || l.Key == "counterweight" || l.Hero {
			continue
		}
		t := -1
		for i, a := range l.Ages {
			if a <= age {
				t = i
			}
		}
		if t < 0 {
			continue
		}
		pool = append(pool, l.Tiers[t][0])
	}
	if len(pool) == 0 {
		pool = []int{74}
	}
	n := 8 + age*3
	for i := 0; i < n; i++ {
		uid := pool[(i*7+age)%len(pool)]
		fx, fy, _ := g.Map.FreeNear(x+i%5, y+i/5, false)
		g.SpawnUnit(p.ID, uid, float64(fx)+0.5, float64(fy)+0.5)
	}
}

// 임무 키 목록(완료 기록용)
func missionKey(ci, mi int) string {
	name := campData[ci].Name
	if name == goguryeoCampaign19 && mi >= 0 && mi < len(goguryeoOriginalSlot19) {
		mi = goguryeoOriginalSlot19[mi]
	}
	return fmt.Sprintf("%s/%d", name, mi)
}
