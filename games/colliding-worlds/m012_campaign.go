package main

import (
	"fmt"
	"hash/fnv"
	"math"
)

type Objective struct {
	Text     string
	Done     bool
	Optional bool
	Hidden   bool
	Protect  bool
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
	Ancient              bool
	Obj                  []Objective

	CI, MI int

	setup func(g *Game, m *Mission)
	tick  func(g *Game, m *Mission)
	said  map[string]bool
	ended bool

	scn   *Scn
	facs  []*Fac
	facAt []fpt
	objT  []float64
	fired map[int]int
	base  map[int]int
}

func (m *Mission) seed() int64 {
	h := fnv.New64a()
	h.Write([]byte(m.Campaign + "/" + m.Title))
	return int64(h.Sum64() & 0x7fffffff)
}

func (m *Mission) Settings(diff int) Settings {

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

func (m *Mission) victory(g *Game, why string) {
	m.ended = true
	g.win(teamOf(g.P[g.Human]), why)
}

func (m *Mission) lose(g *Game, why string) {
	m.ended = true
	g.win(-2, why)
}

func (g *Game) spawnHero(p *Player, uid int, x, y float64, label string, boost float64) *Ent {
	if u := GD.Units[uid]; u != nil && u.Cat == "ship" {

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
	for _, e := range g.Kuli {
		if !e.Dead && e.Label == label {
			return e
		}
	}
	return nil
}

func (g *Game) townCenter(pid int) *Ent {
	for _, e := range g.Kuli {
		if !e.Dead && e.Owner == pid && e.T == EBuilding && e.BK == BTownCenter {
			return e
		}
	}
	return nil
}

func (g *Game) spawnGroup(pid, uid, n int, x, y int) []*Ent {
	var out []*Ent
	ship := GD.Units[uid] != nil && GD.Units[uid].Cat == "ship"
	if ship {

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

func (g *Game) seaNear(x, y, maxR int) (int, int, bool) {
	m := g.Map
	open := func(tx, ty int) bool {
		if !m.Passable(tx, ty, true) {
			return false
		}
		n := 0
		for dy := -4; dy <= 4; dy += 2 {
			for dx := -4; dx <= 4; dx += 2 {
				if m.In(tx+dx, ty+dy) && m.T[m.I(tx+dx, ty+dy)] == TWater {
					n++
				}
			}
		}
		return n >= 18
	}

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

func (g *Game) waterComps() ([]int32, []int) {
	m := g.Map
	comp := make([]int32, len(m.T))
	size := []int{0}
	var st []int
	for i := range m.T {
		if m.T[i] != TWater || comp[i] != 0 {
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
					if m.T[k] == TWater && comp[k] == 0 {
						comp[k] = id
						st = append(st, k)
					}
				}
			}
		}
	}
	return comp, size
}

func (g *Game) coastNear(x, y, maxR int) (int, int, bool) {
	sx, sy, ok := g.seaNear(x, y, maxR)
	if !ok {
		return 0, 0, false
	}
	m := g.Map

	d := math.Hypot(float64(x-sx), float64(y-sy))
	if d < 1 {
		return x, y, true
	}
	for k := 0.0; k <= d; k++ {
		tx := sx + int(math.Round(float64(x-sx)*k/d))
		ty := sy + int(math.Round(float64(y-sy)*k/d))
		if m.In(tx, ty) && m.T[m.I(tx, ty)] != TWater && m.T[m.I(tx, ty)] != TShallow {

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
	for _, e := range g.Kuli {
		if e.Owner == pid && !e.Dead {
			g.removeQuiet(e)
		}
	}
	return x, y
}

func buildMission(ci, mi int) *Mission { return buildScn(ci, mi) }

func missionKey(ci, mi int) string { return fmt.Sprintf("%s/%d", campData[ci].Name, mi) }
