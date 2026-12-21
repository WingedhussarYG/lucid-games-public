package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// 시나리오 엔진: 캠페인 임무를 세력·기지·목표·사건으로 짜 맞춘다.
// 임무 구성과 글은 역사 자료를 바탕으로 새로 짰다.
//
// 지역 표기(지도 칸 기준, 실제 지형 지도에서는 위가 북쪽): N S E W NE NW SE SW C, 또는 "0.3,0.7" 같은 비율.
// 유닛 표기: "knight:6 uu:8 ram:2" (uu 고유 유닛, euu 정예 고유 유닛, 숫자는 유닛 ID로도 쓸 수 있다)

// ---- 자료 ----

type Fac struct {
	Name, Civ string
	Stance    int // 1 동맹, 0 적, 2 중립
	At        string
	Base      string // town city fortress camp outpost village wonder monastery none
	Units     string
	Age       int // -1이면 임무 시대
	Passive   float64
	Walls     int // 0 없음 1 나무 2 돌
	Leader    string
	LeaderU   string
	NoAI      bool
	Landmark  BKind  // specific building identified by the faction name
	PeaceWith string // neutral with this local garrison too
}

type ScnObj struct {
	ID, Text string
	Kind     string
	Args     []string
	After    string
	Optional bool
	Hidden   bool
}

type ScnAct struct {
	Kind string
	Args []string
}

type ScnEv struct {
	Trig  string // time obj reach every lost defeated
	Args  []string
	Acts  []ScnAct
	Every float64
	Times int
}

type ScnHero struct {
	Name, Unit string
	Protect    bool
}

type Scn struct {
	Code56           string // 저장 번호와 독립된 신규 작전 식별자
	Tokens56         []ScnToken56
	Profile56        string
	Title, Year, Map string
	Ending           string
	Brief            []string
	Size             int
	AgeN             int
	CivK             string
	Start            string // town army both
	UnitsS           string
	ResV             [4]float64
	HasRes           bool
	AtS              string
	Heroes           []ScnHero
	Facs             []*Fac
	Objs             []*ScnObj
	Evs              []*ScnEv
	Guide            []string // 공략(임무 소개 화면·게임 메뉴에서 본다)
}

// ---- 쓰기 도우미(사슬 메서드) ----

func S(title, year, mapKey string, brief ...string) *Scn {
	return &Scn{Title: title, Year: year, Map: mapKey, Brief: brief, Start: "town", AtS: "W"}
}

func (s *Scn) Age(n int) *Scn { s.AgeN = n; return s }

// Tip: 공략 문단을 더한다.
func (s *Scn) Tip(lines ...string) *Scn { s.Guide = append(s.Guide, lines...); return s }
func (s *Scn) Sz(n int) *Scn            { s.Size = n; return s }
func (s *Scn) Civ(k string) *Scn        { s.CivK = k; return s }
func (s *Scn) Res(f, w, gd, st float64) *Scn {
	s.ResV, s.HasRes = [4]float64{f, w, gd, st}, true
	return s
}

// Me: 내 시작(town 마을, army 군대만, both 마을과 군대), 유닛, 지역
func (s *Scn) Me(start, units, at string) *Scn {
	s.Start, s.UnitsS, s.AtS = start, units, at
	return s
}

// Hero: 지켜야 하는 영웅(쓰러지면 패배)
func (s *Scn) Hero(name, unit string) *Scn {
	s.Heroes = append(s.Heroes, ScnHero{name, unit, true})
	return s
}

// Hero2: 잃어도 되는 영웅
func (s *Scn) Hero2(name, unit string) *Scn {
	s.Heroes = append(s.Heroes, ScnHero{name, unit, false})
	return s
}

func (s *Scn) fac(stance int, name, civ, at, base, units string) *Scn {
	s.Facs = append(s.Facs, &Fac{Name: name, Civ: civ, Stance: stance, At: at, Base: base, Units: units, Age: -1, Passive: -2})
	return s
}

func (s *Scn) Ally(name, civ, at, base, units string) *Scn {
	return s.fac(1, name, civ, at, base, units)
}
func (s *Scn) Enemy(name, civ, at, base, units string) *Scn {
	return s.fac(0, name, civ, at, base, units)
}
func (s *Scn) Neutral(name, civ, at, base, units string) *Scn {
	return s.fac(2, name, civ, at, base, units)
}

func (s *Scn) last() *Fac { return s.Facs[len(s.Facs)-1] }

// Walls: 마지막 세력의 성벽(1 나무, 2 돌)
func (s *Scn) Walls(n int) *Scn { s.last().Walls = n; return s }

// Lead: 마지막 세력의 지휘관(쓰러뜨리면 kill 목표 달성)
func (s *Scn) Lead(name, unit string) *Scn {
	s.last().Leader, s.last().LeaderU = name, unit
	return s
}

// Pass: 마지막 세력이 스스로 공격을 시작하는 시각(초, -1이면 공격하지 않음)
func (s *Scn) Pass(t float64) *Scn { s.last().Passive = t; return s }

// FAge: 마지막 세력의 시대
func (s *Scn) FAge(n int) *Scn { s.last().Age = n; return s }

// Static: 마지막 세력은 컴퓨터가 움직이지 않는다(마을만 있음)
func (s *Scn) Static() *Scn { s.last().NoAI = true; return s }

func (s *Scn) Site(k BKind) *Scn            { s.last().Landmark = k; return s }
func (s *Scn) LocalTruce(other string) *Scn { s.last().PeaceWith = other; return s }

// Obj: 주 목표. kind와 인자는 아래 checkObj 참고.
func (s *Scn) Obj(id, text, kind string, args ...string) *Scn {
	s.Objs = append(s.Objs, &ScnObj{ID: id, Text: text, Kind: kind, Args: args})
	return s
}

// Opt: 선택 목표
func (s *Scn) Opt(id, text, kind string, args ...string) *Scn {
	s.Objs = append(s.Objs, &ScnObj{ID: id, Text: text, Kind: kind, Args: args, Optional: true})
	return s
}

// Then: 마지막 목표는 앞 목표(여럿이면 모두)를 이룬 뒤에 나타난다.
func (s *Scn) Then(after ...string) *Scn {
	o := s.Objs[len(s.Objs)-1]
	o.After, o.Hidden = strings.Join(after, ","), true
	return s
}

// Later: 마지막 목표는 사건(show)으로 드러난다.
func (s *Scn) Later() *Scn { s.Objs[len(s.Objs)-1].Hidden = true; return s }

func (s *Scn) ev(trig string, args []string, acts []ScnAct) *Scn {
	s.Evs = append(s.Evs, &ScnEv{Trig: trig, Args: args, Acts: acts})
	return s
}

// At: t초에
func (s *Scn) At(t float64, acts ...ScnAct) *Scn {
	return s.ev("time", []string{ftoa(t)}, acts)
}

// On: 목표를 이뤘을 때
func (s *Scn) On(obj string, acts ...ScnAct) *Scn { return s.ev("obj", []string{obj}, acts) }

// Reach: who(영웅 이름, any)가 지역에 닿으면
func (s *Scn) Reach(who, at string, acts ...ScnAct) *Scn {
	return s.ev("reach", []string{who, at}, acts)
}

// Fell: 세력이 무너지면
func (s *Scn) Fell(fac string, acts ...ScnAct) *Scn { return s.ev("defeated", []string{fac}, acts) }

// Every: t초마다 n번(첫 번째는 start초에)
func (s *Scn) Every(start, t float64, n int, acts ...ScnAct) *Scn {
	s.Evs = append(s.Evs, &ScnEv{Trig: "time", Args: []string{ftoa(start)}, Acts: acts, Every: t, Times: n})
	return s
}

// During schedules a wave relative to the moment an objective becomes active.
func (s *Scn) During(obj string, start, every float64, n int, acts ...ScnAct) *Scn {
	return s.ev("elapsed", []string{obj, ftoa(start)}, acts).repeat(every, n)
}

func (s *Scn) repeat(every float64, n int) *Scn {
	ev := s.Evs[len(s.Evs)-1]
	ev.Every, ev.Times = every, n
	return s
}

func ftoa(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

// ---- 사건 동작 ----

func Say(who, text string) ScnAct        { return ScnAct{"say", []string{who, text}} }
func Spawn(fac, units, at string) ScnAct { return ScnAct{"spawn", []string{fac, units, at}} }
func Wave(fac, units, at string) ScnAct  { return ScnAct{"wave", []string{fac, units, at}} }
func Attack(fac string) ScnAct           { return ScnAct{"attack", []string{fac}} }
func Gift(f, w, gd, st float64) ScnAct {
	return ScnAct{"gift", []string{ftoa(f), ftoa(w), ftoa(gd), ftoa(st)}}
}
func Join(fac string) ScnAct            { return ScnAct{"join", []string{fac}} }
func Betray(fac string) ScnAct          { return ScnAct{"betray", []string{fac}} }
func BetrayTo(fac, ally string) ScnAct  { return ScnAct{"betray", []string{fac, ally}} }
func MakeAlly(fac string) ScnAct        { return ScnAct{"ally", []string{fac}} }
func Reveal(at string) ScnAct           { return ScnAct{"reveal", []string{at}} }
func Show(obj string) ScnAct            { return ScnAct{"show", []string{obj}} }
func Reinforce(units, at string) ScnAct { return ScnAct{"mine", []string{units, at}} }
func AgeUp(fac string, age int) ScnAct  { return ScnAct{"ageup", []string{fac, strconv.Itoa(age)}} }
func Win(text string) ScnAct            { return ScnAct{"win", []string{text}} }
func Fall(label string) ScnAct          { return ScnAct{"fall", []string{label}} }
func Lose(text string) ScnAct           { return ScnAct{"lose", []string{text}} }
func Complete(obj string) ScnAct        { return ScnAct{"complete", []string{obj}} }
func Build(fac, kind, at string) ScnAct { return ScnAct{"build", []string{fac, kind, at}} }

// WallLine: 세력이 두 지점을 잇는 성벽을 쌓아 둔다(성문과 탑 포함). stone이 아니면 목책.
func WallLine(fac, from, to string, stone bool) ScnAct {
	k := "1"
	if stone {
		k = "2"
	}
	return ScnAct{"wallline", []string{fac, from, to, k}}
}

// ---- 지역 ----

// regionAt: 지역 이름을 지도 칸 좌표로
func regionAt(n int, at string) fpt {
	f := float64(n)
	m := 0.16
	if strings.Contains(at, ",") {
		p := strings.SplitN(at, ",", 2)
		x, _ := strconv.ParseFloat(strings.TrimSpace(p[0]), 64)
		y, _ := strconv.ParseFloat(strings.TrimSpace(p[1]), 64)
		return fpt{x * f, y * f}
	}
	x, y := 0.5, 0.5
	switch at {
	case "N":
		y = m
	case "S":
		y = 1 - m
	case "E":
		x = 1 - m
	case "W":
		x = m
	case "NE":
		x, y = 1-m*1.2, m*1.2
	case "NW":
		x, y = m*1.2, m*1.2
	case "SE":
		x, y = 1-m*1.2, 1-m*1.2
	case "SW":
		x, y = m*1.2, 1-m*1.2
	}
	return fpt{x * f, y * f}
}

// ---- 유닛 이름 ----

var unitKeys = map[string]int{
	"longship": 250,
	"villager": 83, "levy": 74, "footman": 75, "swordfoot": 77, "greatsword": 473, "guardsword": 567,
	"spear": 93, "pike": 358, "polearm": 359, "runner": 751, "runnerw": 753, "erunner": 752,
	"archer": 4, "xbow": 24, "heavyxbow": 492, "javelin": 7, "ejavelin": 6, "mountedbow": 39, "hmountedbow": 474, "matchlock": 5,
	"lancer": 1370, "fire": 529, "scout": 448, "lighthorse": 546, "raider": 441, "knight": 38, "seniorknight": 283, "guardknight": 569,
	"camel": 329, "hcamel": 330, "elephant": 1132, "ram": 1258, "cram": 422, "sram": 548,
	"stonecart": 280, "hstonecart": 550, "sstonecart": 588, "boltcart": 279, "hboltcart": 542, "siegegun": 36, "cwengine": 331,
	"monk": 125, "itinerant": 775, "sapper": 440, "king": kingUnitID,
	"galley": 539, "waroar": 21, "sailoar": 442, "flameship": 529, "demo": 527, "cannonsail": 420, "transport": 545, "fishing": 13,
	"tradecart": 128, "hwacha": hwachaID, "hhwacha": heavyHwachaID,
}

// unitID: 이름을 그 문명의 유닛 ID로. 문명에 없으면 비슷한 일반 유닛으로.
func unitID(civ *CivData, key string) int {
	if n, err := strconv.Atoi(key); err == nil {
		if civ.ancientArms() {
			if id := ancientReplacement(n); id != 0 {
				return id
			}
		}
		return n
	}
	switch key {
	case "uu", "euu":
		for _, uu := range civ.UU {
			u := GD.Units[uu.ID]
			if u == nil || integratedUU[uu.ID] {
				continue
			}
			if key == "euu" && uu.Elite != 0 && GD.Units[uu.Elite] != nil {
				return uu.Elite
			}
			return uu.ID
		}
		return unitID(civ, "swordfoot")
	case "uu2":
		k := 0
		for _, uu := range civ.UU {
			if GD.Units[uu.ID] == nil || integratedUU[uu.ID] {
				continue
			}
			k++
			if k == 2 {
				return uu.ID
			}
		}
		return unitID(civ, "uu")
	}
	id, ok := unitKeys[key]
	if !ok {
		return 74
	}
	if civ.ancientArms() {
		if next := ancientReplacement(id); next != 0 {
			return next
		}
	}
	if civ != nil && civ.Ancient != AncientNone && !civ.HasUnit(id) {
		if a := ancAltFor(civ, id); a != 0 {
			return a
		}
	}
	if civ != nil && id < 90000 && !civ.HasUnit(id) {
		// 문명에 없는 유닛: 같은 역할의 다른 유닛으로
		switch key {
		case "knight", "seniorknight", "guardknight":
			for _, alt := range []int{751, 753, 1370, 329, 546, 448} {
				if civ.HasUnit(alt) {
					return alt
				}
			}
		case "scout", "lighthorse", "raider":
			if civ.HasUnit(751) {
				return 751
			}
		case "camel", "hcamel", "elephant":
			if civ.HasUnit(38) {
				return 38
			}
			return 93
		case "xbow", "heavyxbow":
			return 4
		case "pike", "polearm":
			return 93
		case "greatsword", "guardsword":
			return 77
		case "cram", "sram":
			return 1258
		case "hstonecart", "sstonecart":
			return 280
		case "siegegun", "matchlock":
			return 280
		}
	}
	return id
}

// parseUnits: "knight:6 uu:8" → (ID, 수)
func parseUnits(civ *CivData, s string) [][2]int {
	var out [][2]int
	for _, f := range strings.Fields(s) {
		kv := strings.SplitN(f, ":", 2)
		n := 1
		if len(kv) == 2 {
			n, _ = strconv.Atoi(kv[1])
		}
		out = append(out, [2]int{unitID(civ, kv[0]), n})
	}
	return out
}

// ---- 기지 꼴 ----

// placeNear: 중심 근처 빈 땅에 건물을 놓는다.
func (g *Game) placeNear(pid int, k BKind, cx, cy int, r0, r1 float64, built bool) *Ent {
	s := bldSize(g.P[pid].Civ, k)
	for try := 0; try < 160; try++ {
		a := g.rng.Float64() * 2 * math.Pi
		d := r0 + g.rng.Float64()*(r1-r0)
		x, y := cx+int(math.Cos(a)*d)-s/2, cy+int(math.Sin(a)*d)-s/2
		if g.canPlaceFree(x-1, y-1, s+2) && !g.waterIn(x, y, s) {
			b := g.PlaceBuilding(pid, k, x, y, built)
			b.Age = g.P[pid].Age
			return b
		}
	}
	return nil
}

func (g *Game) waterIn(x, y, s int) bool {
	for ty := y; ty < y+s; ty++ {
		for tx := x; tx < x+s; tx++ {
			if !g.Map.In(tx, ty) || g.Map.T[g.Map.I(tx, ty)] == TWater || g.Map.T[g.Map.I(tx, ty)] == TShallow {
				return true
			}
		}
	}
	return false
}

// wallRing: 중심 둘레 네모난 성벽(입구 둘에 성문)
func (g *Game) wallRing(pid, cx, cy, r, kind int) {
	wk, gk := BPalisade, BPalGate
	if kind == 2 {
		wk, gk = BWall, BGate
	}
	for i := -r; i <= r; i++ {
		for _, pt := range []Pt{{cx + i, cy - r}, {cx + i, cy + r}, {cx - r, cy + i}, {cx + r, cy + i}} {
			if g.Map.In(pt.X, pt.Y) && g.Map.Occ[g.Map.I(pt.X, pt.Y)] == 0 && g.Map.T[g.Map.I(pt.X, pt.Y)] != TWater && g.Map.T[g.Map.I(pt.X, pt.Y)] != TShallow {
				g.PlaceBuilding(pid, wk, pt.X, pt.Y, true)
			}
		}
	}
	p := g.P[pid]
	for _, gp := range []struct{ x, y, ax int }{{cx - gateLen(gk)/2, cy + r, 0}, {cx + r, cy - gateLen(gk)/2, 1}, {cx - gateLen(gk)/2, cy - r, 0}} {
		if g.CanPlaceGate(p, gk, gp.x, gp.y, gp.ax) {
			w, h := footprint(gk, gp.ax)
			for ty := gp.y; ty < gp.y+h; ty++ {
				for tx := gp.x; tx < gp.x+w; tx++ {
					if id := g.Map.Occ[g.Map.I(tx, ty)]; id != 0 {
						if o := g.byID[int(id)]; o != nil {
							g.removeQuiet(o)
						}
					}
				}
			}
			b := g.PlaceBuildingA(pid, gk, gp.x, gp.y, true, gp.ax)
			b.HP = b.St.HP
		}
	}
}

// buildTemplate: 세력 기지를 꼴에 맞게 세운다. 중심 좌표를 돌려준다.
func (g *Game) buildTemplate(f *Fac, pid int, at fpt) (int, int) {
	p := g.P[pid]
	age := p.Age
	cx, cy := int(at.X), int(at.Y)
	if tc := g.townCenter(pid); tc != nil {
		cx, cy = int(tc.X)+2, int(tc.Y)+2
	}
	if f.Base == "docks" || strings.Contains(f.Units, "galley") || strings.Contains(f.Units, "sailoar") || strings.Contains(f.Units, "flameship") {
		// 배를 가진 세력은 넓은 바다에 닿은 바닷가에 자리 잡는다
		if f.Base == "docks" || g.townCenter(pid) == nil {
			if x, y, ok := g.coastNear(cx, cy, 40); ok {
				cx, cy = x, y
				if tc := g.townCenter(pid); tc != nil && f.Base == "docks" {
					g.removeQuiet(tc)
				}
			}
		}
	}
	keepTC := f.Base == "town" || f.Base == "city" || f.Base == "village" || f.Base == "wonder" || f.Base == "monastery"
	if !keepTC {
		g.removeStart(pid)
	}
	put := func(k BKind, r0, r1 float64) {
		if k == BFarm {
			k = farmKindOf(p)
		}
		if ok, _ := g.CanBuildKind(p, k); ok || k == BCastle || k == BTower || k == BWonder {
			g.placeNear(pid, k, cx, cy, r0, r1, true)
		}
	}
	wallR := 0
	switch f.Base {
	case "village":
		put(BHouse, 5, 8)
		put(BHouse, 5, 8)
		put(BMill, 6, 9)
		put(BFarm, 5, 9)
		put(BFarm, 5, 9)
	case "town", "city", "wonder", "monastery":
		for i := 0; i < 3+age; i++ {
			put(BHouse, 6, 11)
		}
		put(BMill, 6, 10)
		put(BLumber, 8, 12)
		put(BMining, 8, 12)
		put(BBarracks, 6, 11)
		if age >= 1 {
			put(BArchery, 7, 11)
			put(BBlacksmith, 6, 10)
			put(BMarket, 7, 11)
			put(BTower, 8, 12)
		}
		if age >= 2 {
			put(BStable, 7, 12)
			put(BMonastery, 7, 12)
			put(BTower, 9, 13)
		}
		if f.Base == "monastery" {
			put(BMonastery, 4, 7)
		}
		if f.Base == "city" || f.Base == "wonder" {
			if age >= 2 {
				put(BCastle, 8, 12)
				put(BUniversity, 7, 12)
			}
			put(BTower, 10, 13)
			put(BTower, 10, 13)
			wallR = 15
		}
		if f.Base == "wonder" {
			if b := g.placeNear(pid, BWonder, cx, cy, 6, 11, true); b != nil {
				b.Label = f.Name + "의 대기념물"
			}
		}
	case "fortress":
		if b := g.placeNear(pid, BCastle, cx, cy, 0, 3, true); b != nil {
			cx, cy = int(b.X)+2, int(b.Y)+2
		}
		put(BBarracks, 6, 10)
		put(BTower, 6, 9)
		put(BTower, 6, 9)
		put(BTower, 6, 9)
		if age >= 2 {
			put(BSiege, 6, 10)
		}
		wallR = 10
	case "camp":
		put(BBarracks, 2, 6)
		put(BArchery, 3, 7)
		if age >= 1 {
			put(BStable, 3, 7)
		}
		if age >= 2 {
			put(BSiege, 4, 8)
		}
		put(BHouse, 4, 8)
		put(BHouse, 4, 8)
		if f.Walls == 0 {
			f.Walls = 1
		}
		wallR = 9
	case "outpost":
		put(BTower, 1, 4)
		put(BTower, 3, 6)
		put(BHouse, 3, 6)
		wallR = 7
	case "docks":
		// 항구 마을: 선착장 둘, 집, 시장, 목재소, 탑
		for i := 0; i < 2; i++ {
			if x, y, ok := g.harborFor(pid, cx, cy); ok {
				g.PlaceBuilding(pid, BDock, x, y, true).Age = age
			}
		}
		for i := 0; i < 3; i++ {
			put(BHouse, 4, 9)
		}
		put(BLumber, 5, 10)
		if age >= 1 {
			put(BMarket, 6, 11)
			put(BTower, 4, 8)
		}
		if age >= 2 {
			put(BTower, 5, 10)
		}
	}
	// 바다를 쓰는 다른 세력도 선착장 하나는 갖춘다
	if f.Base != "docks" && f.Base != "none" && (strings.Contains(f.Units, "galley") || strings.Contains(f.Units, "sailoar") || strings.Contains(f.Units, "flameship")) {
		if x, y, ok := g.dockSpotFor(pid, cx, cy); ok && math.Hypot(float64(x-cx), float64(y-cy)) < 26 {
			g.PlaceBuilding(pid, BDock, x, y, true).Age = age
		}
	}
	if f.Walls > 0 && wallR > 0 {
		g.wallRing(pid, cx, cy, wallR, f.Walls)
	}
	return cx, cy
}

// dockSpot: 가까운 바닷가의 선착장 자리
func (g *Game) dockSpot(cx, cy int) (int, int, bool) {
	for r := 4; r < 30; r++ {
		for k := 0; k < 24; k++ {
			a := float64(k) / 24 * 2 * math.Pi
			x, y := cx+int(math.Cos(a)*float64(r)), cy+int(math.Sin(a)*float64(r))
			if g.CanPlace(g.P[0], BDock, x, y) {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

// ---- 임무 만들기 ----

// heroKey: 영웅 유닛 키(이름 같은 고유 유닛 우선)
func heroUnitFor(civ *CivData, name, key string) int {
	if id := campaignHeroID(name); id != 0 {
		return id
	}
	for _, uu := range civ.UU {
		if u := GD.Units[uu.ID]; u != nil && u.Name == name {
			return uu.ID
		}
	}
	id := unitID(civ, key)
	if GD.Units[id] == nil {
		return 38
	}
	// 배 영웅(기함)은 spawnHero가 바다에 띄운다
	return id
}

func diffScale(diff int) float64 { return []float64{0.6, 1, 1.35, 1.7}[clampi(diff, 0, 3)] }

// buildScn: 시나리오 자료를 실행할 수 있는 임무로 바꾼다.
func buildScn(ci, mi int) *Mission {
	return buildScnFrom(&campData[ci], ci, mi)
}

func buildScnFrom(c *Camp, ci, mi int) *Mission {
	sc := c.Ms[mi]
	civ := c.Civ
	if sc.CivK != "" {
		civ = sc.CivK
	}
	size := sc.Size
	if size == 0 {
		size = 144
		if len(sc.Facs) >= 3 {
			size = 168
		}
		if len(sc.Facs) >= 5 {
			size = 200
		}
	}
	m := &Mission{Key: fmt.Sprintf("%d-%d", ci, mi), Campaign: c.Name, Title: sc.Title, Year: sc.Year, Civ: civ, Ancient: c.Cont == ancientCont,
		Brief: sc.Brief, Guide: sc.Guide, Map: sc.Map, Size: size, StartAge: sc.AgeN, NoStdVictory: true, CI: ci, MI: mi, scn: sc}
	for _, f := range sc.Facs {
		m.facs = append(m.facs, f)
	}
	for _, o := range sc.Objs {
		ob := Objective{Text: o.Text, Optional: o.Optional, Hidden: o.Hidden}
		// 끝까지 지키기(시간 없이): 이기는 데 필요하지 않고, 잃으면 진다
		if o.Kind == "defend" && atof(o.Args, 1, 600) >= 99999 {
			ob.Protect = true
		}
		m.Obj = append(m.Obj, ob)
	}
	for _, h := range sc.Heroes {
		if h.Protect {
			m.Obj = append(m.Obj, Objective{Text: h.Name + "이(가) 살아남기", Protect: true})
		}
	}
	m.setup = scnSetup
	m.tick = scnTick
	return m
}

// facPID: 세력 이름 → 플레이어 번호(사람은 0)
func (m *Mission) facPID(name string) int {
	for i, f := range m.facs {
		if f.Name == name {
			return i + 1
		}
	}
	if name == "me" || name == "" {
		return 0
	}
	return -1
}

func scnSetup(g *Game, m *Mission) {
	sc := m.scn
	n := g.Map.W
	p := g.P[0]
	diff := g.S.Difficulty
	m.facAt = nil
	m.objT = make([]float64, len(sc.Objs))
	m.fired = map[int]int{}
	// 시작 자원
	if sc.HasRes {
		p.Res = sc.ResV
	} else {
		res := []float64{400, 700, 1100, 1600}[clampi(sc.AgeN, 0, 3)]
		p.Res = [4]float64{res, res, res * 0.7, res * 0.5}
	}
	at := regionAt(n, sc.AtS)
	x, y := int(at.X), int(at.Y)
	if tc := g.townCenter(0); tc != nil {
		x, y = int(tc.X)+2, int(tc.Y)+2
	}
	if sc.Start == "army" {
		x, y = g.removeStart(0)
		if sc.UnitsS == "" {
			g.spawnGroup(0, 83, 4, x-3, y+3)
		}
	}
	for _, u := range parseUnits(p.Civ, sc.UnitsS) {
		g.spawnGroup(0, u[0], u[1], x+2, y+4)
	}
	for i, h := range sc.Heroes {
		fx, fy, _ := g.Map.FreeNear(x+3+i, y+3, false)
		g.spawnHero(p, heroUnitFor(p.Civ, h.Name, h.Unit), float64(fx)+0.5, float64(fy)+0.5, h.Name, 3)
	}
	// 세력
	for i, f := range m.facs {
		pid := i + 1
		q := g.P[pid]
		q.Name = f.Name
		age := sc.AgeN
		if f.Age >= 0 {
			age = f.Age
		}
		g.quietAge(q, clampi(age, 0, 3))
		g.refreshStats(q)
		fp := regionAt(n, f.At)
		cx, cy := g.buildTemplate(f, pid, fp)
		if tc := g.townCenter(pid); tc != nil {
			tc.Label = f.Name + " 중심 회당"
		}
		center := fpt{float64(cx), float64(cy)}
		m.facAt = append(m.facAt, center)
		m.labelLandmark(g, pid, center, true)
		// 처음 군대(난이도에 따라 적은 늘고 동맹은 그대로)
		k := 1.0
		if f.Stance == 0 {
			k = diffScale(diff)
		}
		for _, u := range parseUnits(q.Civ, f.Units) {
			cnt := int(math.Round(float64(u[1]) * k))
			g.spawnGroup(pid, u[0], cnt, cx+3, cy+5)
		}
		if f.Leader != "" {
			fx, fy, _ := g.Map.FreeNear(cx-2, cy-2, false)
			l := g.spawnHero(q, heroUnitFor(q.Civ, f.Leader, f.LeaderU), float64(fx)+0.5, float64(fy)+0.5, f.Leader, 2)
			if l != nil {
				l.King = true
			}
		}
		if q.AI != nil {
			switch {
			case f.NoAI:
				q.AI = nil
			case f.Stance != 0:
				q.AI.Passive = 1e9
			default:
				pass := f.Passive
				if pass == -2 {
					pass = []float64{1200, 900, 700, 500}[clampi(diff, 0, 3)]
				}
				if pass < 0 {
					pass = 1e9
				}
				q.AI.Passive = pass
			}
		}
	}
	m.setupAncient56(g)
	m.ensureTargets(g)
	m.setupRagnar59(g)
	g.connectStartingFleets()
	// 유물 목표: 지도에 유물을 더 놓는다
	for _, o := range sc.Objs {
		if o.Kind == "relics" {
			want := atoi(o.Args, 0, 3) + 2
			for try := 0; g.relics < want && try < 2000; try++ {
				rx, ry := g.rng.Intn(n-10)+5, g.rng.Intn(n-10)+5
				if g.Map.Passable(rx, ry, false) {
					if g.AddNature(NRelic, rx, ry, 0) != nil {
						g.relics++
					}
				}
			}
		}
	}
	g.rebuildGrid()
	g.refreshStats(p)
	// 처음부터 보이는 목표의 시작 시각
	for i, o := range sc.Objs {
		if !o.Hidden {
			m.objT[i] = 0.001
		}
	}
}

func atoi(a []string, i, def int) int {
	if i >= len(a) {
		return def
	}
	n, err := strconv.Atoi(a[i])
	if err != nil {
		return def
	}
	return n
}

func atof(a []string, i int, def float64) float64 {
	if i >= len(a) {
		return def
	}
	f, err := strconv.ParseFloat(a[i], 64)
	if err != nil {
		return def
	}
	return f
}

func arg(a []string, i int) string {
	if i >= len(a) {
		return ""
	}
	return a[i]
}

// bldKinds: "castle,tower,tc" → 건물 종류
func bldKinds(s string) map[BKind]bool {
	out := map[BKind]bool{}
	for _, k := range strings.Split(s, ",") {
		switch strings.TrimSpace(k) {
		case "castle":
			out[BCastle] = true
		case "tower":
			out[BTower] = true
			out[BBombard] = true
		case "tc":
			out[BTownCenter] = true
		case "wonder":
			out[BWonder] = true
		case "monastery":
			out[BMonastery] = true
		case "dock":
			out[BDock] = true
		case "barracks":
			out[BBarracks] = true
			out[BArchery] = true
			out[BStable] = true
		case "siege":
			out[BSiege] = true
		case "market":
			out[BMarket] = true
		case "gate":
			out[BGate] = true
			out[BPalGate] = true
		case "wall":
			out[BWall] = true
			out[BPalisade] = true
		case "house":
			out[BHouse] = true
		case "mill":
			out[BMill] = true
		case "farm":
			out[BFarm] = true
			out[BPasture] = true
		case "lumber":
			out[BLumber] = true
		case "mining":
			out[BMining] = true
		case "blacksmith":
			out[BBlacksmith] = true
		case "university":
			out[BUniversity] = true
		case "stable":
			out[BStable] = true
		case "archery":
			out[BArchery] = true
		case "any":
			for k := BKind(0); k < NumBKinds; k++ {
				if !isFieldK(k) && wallFam(k) == 0 {
					out[k] = true
				}
			}
		}
	}
	return out
}

// ensureTargets: 부수라는 건물이 그 세력에 없으면 세워 둔다(목표가 처음부터 이뤄지지 않게).
func (m *Mission) ensureTargets(g *Game) {
	for _, o := range m.scn.Objs {
		if o.Kind != "destroy" {
			continue
		}
		kinds := bldKinds(arg(o.Args, 1))
		var pids []int
		if pid := m.facPID(arg(o.Args, 0)); pid > 0 {
			pids = []int{pid}
		} else {
			for i, f := range m.facs {
				if f.Stance == 0 {
					pids = append(pids, i+1)
				}
			}
		}
		for _, pid := range pids {
			m.ensureKind(g, pid, kinds)
		}
	}
}

func (m *Mission) ensureKind(g *Game, pid int, kinds map[BKind]bool) {
	{
		if g.count(pid, func(e *Ent) bool { return e.T == EBuilding && kinds[e.BK] }) > 0 {
			return
		}
		at := m.facAt[pid-1]
		cx, cy := int(at.X), int(at.Y)
		for _, k := range []BKind{BCastle, BTownCenter, BTower, BWonder, BMonastery, BDock, BMarket, BSiege, BBarracks, BMill, BHouse, BGate, BWall} {
			if !kinds[k] {
				continue
			}
			switch k {
			case BDock:
				if x, y, ok := g.harborFor(pid, cx, cy); ok {
					g.PlaceBuilding(pid, BDock, x, y, true)
				}
			case BGate, BWall:
				g.wallRing(pid, cx, cy, 11, 2)
			default:
				// 사람 시작 지점 가까이에는 놓지 않는다
				home := regionAt(g.Map.W, m.scn.AtS)
				if tc := g.townCenter(0); tc != nil {
					home = fpt{tc.CX(), tc.CY()}
				}
			place:
				for _, r1 := range []float64{14, 24, 34, 44} {
					for try := 0; try < 8; try++ {
						if b := g.placeNear(pid, k, cx, cy, 2, r1, true); b != nil {
							if math.Hypot(b.CX()-home.X, b.CY()-home.Y) >= 22 {
								break place
							}
							g.removeQuiet(b)
						}
					}
				}
			}
			break
		}
	}
}

// harborFor: 선착장 자리. 가까이에 넓은 물이 없으면 기지 옆에 작은 항구(깊은 물)를 판다.
func (g *Game) harborFor(pid, cx, cy int) (int, int, bool) {
	if x, y, ok := g.dockSpotFor(pid, cx, cy); ok && math.Hypot(float64(x-cx), float64(y-cy)) < 30 {
		return x, y, true
	}
	m := g.Map
	for r := 9; r < 30; r++ {
		for k := 0; k < 16; k++ {
			a := float64(k) / 16 * 2 * math.Pi
			hx, hy := cx+int(math.Cos(a)*float64(r)), cy+int(math.Sin(a)*float64(r))
			free := true
			for y := hy - 4; y <= hy+4 && free; y++ {
				for x := hx - 4; x <= hx+4 && free; x++ {
					if !m.In(x, y) || m.Occ[m.I(x, y)] != 0 || x < 3 || y < 3 || x > m.W-4 || y > m.H-4 {
						free = false
					}
				}
			}
			if !free {
				continue
			}
			for y := hy - 4; y <= hy+4; y++ {
				for x := hx - 4; x <= hx+4; x++ {
					d := math.Hypot(float64(x-hx), float64(y-hy))
					if d <= 3.6 {
						m.T[m.I(x, y)] = TWater
					} else if d <= 4.6 && m.T[m.I(x, y)] != TWater {
						m.T[m.I(x, y)] = TSand
					}
				}
			}
			g.dirty = true
			if x, y, ok := g.dockSpotFor(pid, hx, hy); ok {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

// dockSpotFor: 세력 기지 가까운 바닷가 선착장 자리(시야와 상관없이)
func (g *Game) dockSpotFor(pid, cx, cy int) (int, int, bool) {
	ok := func(x, y int) bool {
		land := false
		for ty := y - 1; ty <= y+3; ty++ {
			for tx := x - 1; tx <= x+3; tx++ {
				in := tx >= x && tx < x+3 && ty >= y && ty < y+3
				if !g.Map.In(tx, ty) {
					if in {
						return false
					}
					continue
				}
				i := g.Map.I(tx, ty)
				if in && (g.Map.T[i] != TWater || g.Map.Occ[i] != 0) {
					return false
				}
				if !in && g.Map.T[i] != TWater {
					land = true
				}
			}
		}
		return land
	}
	for r := 3; r < 60; r++ {
		for k := 0; k < 8*r; k++ {
			a := float64(k) / float64(8*r) * 2 * math.Pi
			x, y := cx+int(math.Cos(a)*float64(r)), cy+int(math.Sin(a)*float64(r))
			if ok(x, y) {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

// facAlive: 세력이 아직 버티는가(건물이나 군대가 남음)
func (g *Game) facAlive(pid int) bool {
	if pid < 0 || pid >= len(g.P) || g.P[pid].Defeated {
		return false
	}
	for _, e := range g.Ents {
		if e.Dead || e.Owner != pid {
			continue
		}
		if e.T == EBuilding && e.BK != BFarm && wallFam(e.BK) == 0 || e.T == EUnit && (e.IsMilitary() || e.IsVillager()) {
			return true
		}
	}
	return false
}

// whoAt: 영웅 이름(또는 any)이 지점 근처에 있는가
func (g *Game) whoAt(who string, p fpt, r float64) bool {
	if who == "any" {
		found := false
		g.near(p.X, p.Y, r, func(e *Ent) bool {
			if e.T == EUnit && e.Owner == g.Human && !e.Dead && e.In == 0 && math.Hypot(e.X-p.X, e.Y-p.Y) <= r {
				found = true
				return true
			}
			return false
		})
		return found
	}
	h := g.byLabel(who)
	return h != nil && math.Hypot(h.X-p.X, h.Y-p.Y) <= r
}

// target: 세력 이름이면 그 기지 중심, 아니면 지역
func (m *Mission) target(g *Game, s string) fpt {
	if pid := m.facPID(s); pid > 0 {
		if tc := g.townCenter(pid); tc != nil {
			return fpt{tc.CX(), tc.CY()}
		}
		return m.facAt[pid-1]
	}
	return regionAt(g.Map.W, s)
}

// checkObj: 목표를 이뤘는가
func (m *Mission) checkObj(g *Game, i int) bool {
	o := m.scn.Objs[i]
	p := g.P[g.Human]
	a := o.Args
	if ok, handled := m.checkRagnar59(g, i); handled {
		return ok
	}
	if ok, handled := m.checkAncient56(g, i); handled {
		return ok
	}
	switch o.Kind {
	case "conquer":
		// 적 세력(이름을 주면 그 세력들)이 모두 무너짐
		names := a
		if len(names) == 0 {
			for _, f := range m.facs {
				if g.P[m.facPID(f.Name)].Diplomacy[g.Human] == 0 && !g.Allied(g.Human, m.facPID(f.Name)) {
					names = append(names, f.Name)
				}
			}
		}
		for _, nm := range names {
			if g.facAlive(m.facPID(nm)) {
				return false
			}
		}
		return true
	case "destroy":
		// destroy 세력 종류 [n]: 그 세력의 그 종류 건물이 모두(또는 n개) 무너짐
		pid := m.facPID(arg(a, 0))
		kinds := bldKinds(arg(a, 1))
		left := 0
		for _, e := range g.Ents {
			if !e.Dead && e.T == EBuilding && kinds[e.BK] && (pid > 0 && e.Owner == pid || pid <= 0 && p.Enemy(e.Owner)) {
				left++
			}
		}
		if need := atoi(a, 2, 0); need > 0 {
			if m.base == nil {
				m.base = map[int]int{}
			}
			if _, ok := m.base[i]; !ok {
				m.base[i] = left
			}
			return m.base[i]-left >= need
		}
		return left == 0
	case "kill":
		e := g.byLabel(arg(a, 0))
		return e == nil && g.Time > 3
	case "escort", "reach":
		who := arg(a, 0)
		r := atof(a, 2, 8)
		return g.whoAt(who, m.target(g, arg(a, 1)), r)
	case "extract":
		// 영웅과 최소 전투 병력이 같은 탈출 지점에 동시에 도착해야 한다.
		p := m.target(g, arg(a, 1))
		r := atof(a, 3, 10)
		if !g.whoAt(arg(a, 0), p, r) {
			return false
		}
		return g.count(g.Human, func(e *Ent) bool {
			return e.T == EUnit && e.In == 0 && e.IsMilitary() && (!m.isRagnar59() || !e.Hero && !e.IsShip()) &&
				math.Hypot(e.CX()-p.X, e.CY()-p.Y) <= r
		}) >= atoi(a, 2, 8)
	case "survive":
		return m.objT[i] != 0 && g.Time-m.objT[i] >= atof(a, 0, 600)
	case "gather":
		return p.Res[clampi(atoi(a, 0, 2), 0, 3)] >= atof(a, 1, 1000)
	case "army":
		return g.count(g.Human, func(e *Ent) bool { return e.T == EUnit && e.IsMilitary() }) >= atoi(a, 0, 20)
	case "age":
		return p.Age >= atoi(a, 0, 2)
	case "relics":
		held := 0
		for _, e := range g.Ents {
			if !e.Dead && e.T == EBuilding && e.BK == BMonastery && e.Owner == g.Human {
				held += len(e.Garrison)
			}
		}
		return held >= atoi(a, 0, 3)
	case "wonder":
		return g.count(g.Human, func(e *Ent) bool { return e.T == EBuilding && e.BK == BWonder && e.Built }) > 0
	case "build":
		kinds := bldKinds(arg(a, 0))
		return g.count(g.Human, func(e *Ent) bool { return e.T == EBuilding && kinds[e.BK] && e.Built }) >= atoi(a, 1, 1)
	case "defend":
		// defend 세력/이름 초: 그동안 지켜 내기(무너지면 패배는 tick에서)
		return !m.Obj[i].Protect && m.objT[i] != 0 && g.Time-m.objT[i] >= atof(a, 1, 600)
	case "units":
		// units 키 n: 그 유닛을 n기 이상 거느림
		civ := p.Civ
		id := unitID(civ, arg(a, 0))
		return g.count(g.Human, func(e *Ent) bool { return e.T == EUnit && e.U.ID == id }) >= atoi(a, 1, 1)
	case "event":
		return false // 사건(complete)으로만 이룬다
	}
	return false
}

// objFailed: 지켜야 할 것을 잃었는가
func (m *Mission) objFailed(g *Game, i int) string {
	o := m.scn.Objs[i]
	switch o.Kind {
	case "defend":
		t := arg(o.Args, 0)
		if t == "me" {
			// 내 대기념물을 지키기
			if g.count(g.Human, func(e *Ent) bool { return e.T == EBuilding && e.BK == BWonder && e.Built }) == 0 {
				return "대기념물을 지키지 못했습니다."
			}
		} else if pid := m.facPID(t); pid > 0 {
			alive := g.facAlive(pid)
			f := m.facs[pid-1]
			if f.Landmark != BTownCenter {
				b := g.byLabel(t)
				alive = b != nil && b.Alive() && b.T == EBuilding && b.BK == f.Landmark && (b.Owner == pid || b.Owner == g.Human && b.ScenarioOrigin == pid)
			} else if arg(o.Args, 2) == "villagers" {
				alive = g.count(pid, func(e *Ent) bool { return e.IsVillager() }) > 0
			} else if g.Flags["joined:"+t] {
				alive = g.count(g.Human, func(e *Ent) bool {
					return e.ScenarioOrigin == pid && (e.T == EUnit || e.T == EBuilding && wallFam(e.BK) == 0)
				}) > 0
			}
			if !alive {
				return t + "을(를) 지키지 못했습니다."
			}
		} else if g.byLabel(t) == nil {
			return t + "을(를) 지키지 못했습니다."
		}
	case "escort":
		if pid := m.facPID(arg(o.Args, 1)); pid > 0 && !g.facAlive(pid) && !g.Flags["joined:"+arg(o.Args, 1)] {
			return arg(o.Args, 1) + "이(가) 무너졌습니다."
		}
	}
	return ""
}

func scnTick(g *Game, m *Mission) {
	sc := m.scn
	if m.op != nil && g.Time >= m.op.next {
		m.op.update()
		if g.Over || m.ended {
			return
		}
	}
	m.tickAncient56(g)
	m.tickRagnar59(g)
	if g.Over || m.ended {
		return
	}
	p := g.P[g.Human]
	if p.Defeated || !g.facAlive(g.Human) && g.Time > 5 {
		m.lose(g, "세력이 무너졌습니다.")
		return
	}
	for _, h := range sc.Heroes {
		if h.Protect && !g.Flags["retired56:"+h.Name] && g.byLabel(h.Name) == nil && g.Time > 1 {
			m.lose(g, h.Name+"이(가) 쓰러졌습니다.")
			return
		}
	}
	// 목표
	for i, o := range sc.Objs {
		if m.Obj[i].Done {
			continue
		}
		// 앞 목표를 이루면 드러난다
		if o.After != "" && m.Obj[i].Hidden {
			done := true
			for _, id := range strings.Split(o.After, ",") {
				if j := m.objIndex(id); j < 0 || !m.Obj[j].Done {
					done = false
				}
			}
			if done {
				m.show(g, i)
			}
		}
		if m.Obj[i].Hidden {
			continue
		}
		if m.objT[i] == 0 {
			m.objT[i] = g.Time
		}
		if why := m.objFailed(g, i); why != "" {
			if o.Optional {
				continue
			}
			m.lose(g, why)
			return
		}
		if m.checkObj(g, i) {
			m.complete(g, i)
			m.fireObj(g, o.ID)
		}
		// 남은 시간 알림
		if (o.Kind == "survive" || o.Kind == "defend") && !m.Obj[i].Protect {
			dur := atof(o.Args, 0, 600)
			if o.Kind == "defend" {
				dur = atof(o.Args, 1, 600)
			}
			left := dur - (g.Time - m.objT[i])
			if left > 0 && int(left)%60 == 0 && int(left) >= 60 {
				m.once(g, fmt.Sprintf("left%d-%d", i, int(left)/60), Tf("남은 시간 %d분", int(left)/60))
			}
		}
	}
	// 사건
	for k, ev := range sc.Evs {
		if ev.Trig == "obj" {
			continue
		}
		cnt := m.fired[k]
		if cnt > 0 && (ev.Every == 0 || ev.Times > 0 && cnt >= ev.Times) {
			continue
		}
		hit := false
		switch ev.Trig {
		case "elapsed":
			j := m.objIndex(arg(ev.Args, 0))
			hit = j >= 0 && !m.Obj[j].Hidden && !m.Obj[j].Done && m.objT[j] != 0 && g.Time-m.objT[j] >= atof(ev.Args, 1, 0)+float64(cnt)*ev.Every
		case "time":
			t := atof(ev.Args, 0, 0) + float64(cnt)*ev.Every
			hit = g.Time >= t
		case "reach":
			hit = g.whoAt(arg(ev.Args, 0), m.target(g, arg(ev.Args, 1)), 9)
		case "defeated":
			hit = !g.facAlive(m.facPID(arg(ev.Args, 0))) && g.Time > 5
		}
		if hit {
			m.fired[k] = cnt + 1
			m.said[fmt.Sprintf("ev%d", k)] = true
			m.run(g, ev.Acts)
		}
	}
	if g.Over || m.ended {
		return
	}
	// 모든 주 목표를 이루면 승리
	done := true
	for i, o := range m.Obj {
		if !o.Done && !o.Optional && !o.Protect && i < len(sc.Objs) {
			done = false
		}
	}
	if done && len(sc.Objs) > 0 {
		for i := range m.Obj {
			if m.Obj[i].Protect {
				m.Obj[i].Done = true
			}
		}
		if sc.Ending != "" {
			m.victory(g, sc.Ending)
		} else {
			m.victory(g, sc.Title+" — 임무 완수!")
		}
	}
}

func (m *Mission) objIndex(id string) int {
	for i, o := range m.scn.Objs {
		if o.ID == id {
			return i
		}
	}
	return -1
}

func (m *Mission) show(g *Game, i int) {
	if !m.Obj[i].Hidden {
		return
	}
	m.Obj[i].Hidden = false
	m.objT[i] = g.Time
	kind := "새 목표: "
	if m.Obj[i].Optional {
		kind = "선택 목표: "
	}
	g.msg(kind+m.Obj[i].Text, hexc(0xf0d070))
}

func (m *Mission) fireObj(g *Game, id string) {
	for k, ev := range m.scn.Evs {
		if ev.Trig == "obj" && arg(ev.Args, 0) == id && m.fired[k] == 0 {
			m.fired[k] = 1
			m.said[fmt.Sprintf("ev%d", k)] = true
			m.run(g, ev.Acts)
		}
	}
}

// run: 사건 동작을 차례로 한다.
func (m *Mission) run(g *Game, acts []ScnAct) {
	n := g.Map.W
	for _, a := range acts {
		if m.runRagnar59(g, a) {
			continue
		}
		if m.runAncient56(g, a) {
			continue
		}
		switch a.Kind {
		case "say":
			who := arg(a.Args, 0)
			col := hexc(0xf0e0b0)
			if who != "" {
				g.msg(who+": "+arg(a.Args, 1), col)
			} else {
				g.msg(arg(a.Args, 1), col)
			}
		case "cutsupply":
			g.Flags["supplycut:"+arg(a.Args, 0)] = true
			g.Flags["supplycutpid:"+itoa(m.facPID(arg(a.Args, 0)))] = true
			g.msg(arg(a.Args, 0)+"의 증원 보급을 차단했습니다.", hexc(0xa0e0a0))
		case "slowfleet":
			pid := m.facPID(arg(a.Args, 0))
			for _, e := range g.Ents {
				if !e.Dead && e.Owner == pid && e.U != nil && e.U.Cat == "ship" {
					e.ScenarioSlowUntil = g.Time + atof(a.Args, 1, 180)
				}
			}
		case "spawn", "wave", "mine":
			fac, units, at := arg(a.Args, 0), arg(a.Args, 1), arg(a.Args, 2)
			if a.Kind == "wave" && (g.Flags["supplycut:"+fac] || !g.P[g.Human].Enemy(m.facPID(fac))) {
				continue
			}
			pid := m.facPID(fac)
			if a.Kind == "mine" {
				pid, units, at = 0, arg(a.Args, 0), arg(a.Args, 1)
			}
			if pid < 0 || pid >= len(g.P) || g.P[pid].Defeated && pid != 0 {
				continue
			}
			k := 1.0
			if pid > 0 && g.P[pid].Diplomacy[g.Human] == 0 {
				k = diffScale(g.S.Difficulty)
			}
			pos := regionAt(n, at)
			if at == "" && pid > 0 {
				pos = m.target(g, fac)
			}
			var made []*Ent
			for _, u := range parseUnits(g.P[pid].Civ, units) {
				cnt := int(math.Max(1, math.Round(float64(u[1])*k)))
				x, y, _ := g.Map.FreeNear(int(pos.X), int(pos.Y), false)
				made = append(made, g.spawnGroup(pid, u[0], cnt, x, y)...)
			}
			if a.Kind == "wave" {
				tgt := m.humanCenter(g)
				for _, e := range made {
					g.CmdAttackMove(e, tgt.X, tgt.Y)
				}
			}
		case "attack":
			pid := m.facPID(arg(a.Args, 0))
			if pid <= 0 || !g.P[g.Human].Enemy(pid) {
				continue
			}
			tgt := m.humanCenter(g)
			for _, e := range g.Ents {
				if !e.Dead && e.Owner == pid && e.T == EUnit && e.IsMilitary() && e.In == 0 {
					g.CmdAttackMove(e, tgt.X, tgt.Y)
				}
			}
		case "gift":
			for r := 0; r < 4; r++ {
				g.P[g.Human].Res[r] += atof(a.Args, r, 0)
			}
			g.msg("자원을 받았습니다.", hexc(0xa0e0a0))
		case "join":
			pid := m.facPID(arg(a.Args, 0))
			if pid <= 0 || g.Flags["joined:"+arg(a.Args, 0)] {
				continue
			}
			m.changeSide(g, pid, 1)
			for _, e := range g.Ents {
				if !e.Dead && e.Owner == pid && (e.T == EUnit || e.T == EBuilding) {
					e.ScenarioOrigin = pid
					g.convertOwner(e, g.Human)
				}
			}
			g.Flags["joined:"+arg(a.Args, 0)] = true
			g.P[pid].Defeated = true
			g.refreshTeamUnits()
			g.msg(arg(a.Args, 0)+"이(가) 당신의 지휘 아래 들어왔습니다.", hexc(0xa0e0a0))
		case "betray", "ally":
			pid := m.facPID(arg(a.Args, 0))
			if pid <= 0 {
				continue
			}
			st := 0
			if a.Kind == "ally" {
				st = 1
			}
			m.changeSide(g, pid, st)
			if other := m.facPID(arg(a.Args, 1)); st == 0 && other > 0 {
				g.setStance(pid, other, 1)
			}
			g.refreshTeamUnits()
			if ai := g.P[pid].AI; ai != nil {
				if st == 0 {
					ai.Passive = g.Time + 30
				} else {
					ai.Passive = 1e9
				}
			}
			if st == 0 {
				g.msg(arg(a.Args, 0)+"이(가) 등을 돌렸습니다!", hexc(0xff8070))
			} else {
				g.msg(arg(a.Args, 0)+"이(가) 동맹이 되었습니다.", hexc(0xa0e0a0))
			}
		case "reveal":
			g.fast.sight++
			pos := m.target(g, arg(a.Args, 0))
			hp := g.P[g.Human]
			for y := int(pos.Y) - 12; y <= int(pos.Y)+12; y++ {
				for x := int(pos.X) - 12; x <= int(pos.X)+12; x++ {
					if g.Map.In(x, y) && hp.Explored != nil {
						hp.Explored[g.Map.I(x, y)] = true
					}
				}
			}
		case "show":
			if i := m.objIndex(arg(a.Args, 0)); i >= 0 {
				m.show(g, i)
			}
		case "complete":
			if i := m.objIndex(arg(a.Args, 0)); i >= 0 && !m.Obj[i].Done {
				m.show(g, i)
				m.complete(g, i)
				m.fireObj(g, arg(a.Args, 0))
			}
		case "ageup":
			pid := m.facPID(arg(a.Args, 0))
			if pid >= 0 {
				g.quietAge(g.P[pid], atoi(a.Args, 1, 2))
				g.refreshStats(g.P[pid])
			}
		case "build":
			pid := m.facPID(arg(a.Args, 0))
			if pid < 0 {
				continue
			}
			pos := regionAt(n, arg(a.Args, 2))
			// Objectives count both tower types. Ancient placements create one watchtower.
			kinds := bldKinds(arg(a.Args, 1))
			if g.P[pid].Civ.ancientArms() {
				delete(kinds, BBombard)
			}
			for k := range kinds {
				g.placeNear(pid, k, int(pos.X), int(pos.Y), 0, 6, true)
			}
		case "wallline":
			pid := m.facPID(arg(a.Args, 0))
			if pid < 0 {
				continue
			}
			g.buildWallLine(pid, regionAt(n, arg(a.Args, 1)), regionAt(n, arg(a.Args, 2)), atoi(a.Args, 3, 2))
		case "fall":
			// 이름 붙은 인물이 쓰러진다(역사 속 죽음·사로잡힘 연출)
			if e := g.byLabel(arg(a.Args, 0)); e != nil {
				g.kill(e, -1)
			}
		case "win":
			m.victory(g, arg(a.Args, 0))
		case "lose":
			m.lose(g, arg(a.Args, 0))
		}
	}
}

// humanCenter: 적이 노릴 사람 쪽 중심(중심 회당, 없으면 영웅이나 군대)
func (m *Mission) humanCenter(g *Game) fpt {
	if tc := g.townCenter(g.Human); tc != nil {
		return fpt{tc.CX(), tc.CY()}
	}
	for _, h := range m.scn.Heroes {
		if e := g.byLabel(h.Name); e != nil {
			return fpt{e.X, e.Y}
		}
	}
	var sx, sy float64
	n := 0
	for _, e := range g.Ents {
		if !e.Dead && e.Owner == g.Human && e.T == EUnit && e.In == 0 {
			sx += e.X
			sy += e.Y
			n++
		}
	}
	if n > 0 {
		return fpt{sx / float64(n), sy / float64(n)}
	}
	return fpt{float64(g.Map.W) / 2, float64(g.Map.H) / 2}
}

// convertOwner: 주인을 바꾼다(합류한 세력의 유닛·건물)
func (g *Game) convertOwner(e *Ent, to int) {
	g.cancelAncientTransferOrders(e, to)
	if e.T == EBuilding {
		g.occupy(e, false)
	}
	e.Owner = to
	g.restoreAncientArms(e)
	p := g.P[to]
	if e.T == EUnit {
		e.St = entStats(p, e)
		e.Ord, e.Path = OIdle, nil
	} else {
		e.St = buildingStats(p, e.BK)
		g.occupy(e, true)
	}
	e.HP = math.Min(e.HP, e.St.HP)
}

// startsFor: 임무 세력의 시작 지점(사람 먼저)
func (m *Mission) startsFor(n int) []fpt {
	sc := m.scn
	out := []fpt{regionAt(n, sc.AtS)}
	for _, f := range m.facs {
		out = append(out, regionAt(n, f.At))
	}
	return out
}

// buildWallLine: 성벽 줄(25칸마다 성문, 그 사이에 탑)
func (g *Game) buildWallLine(pid int, a, b fpt, kind int) {
	wk, gk := BPalisade, BPalGate
	if kind == 2 {
		wk, gk = BWall, BGate
	}
	pts := wallLine(int(a.X), int(a.Y), int(b.X), int(b.Y))
	for i, t := range pts {
		if !g.Map.In(t.X, t.Y) {
			continue
		}
		j := g.Map.I(t.X, t.Y)
		if g.Map.Occ[j] != 0 || g.Map.T[j] == TWater || g.Map.T[j] == TShallow {
			continue
		}
		g.PlaceBuilding(pid, wk, t.X, t.Y, true)
		if i%25 == 12 && kind == 2 {
			// 안쪽에 탑
			if x, y, ok := g.Map.FreeNear(t.X+1, t.Y+1, false); ok {
				g.PlaceBuilding(pid, BTower, x, y, true)
			}
		}
	}
	p := g.P[pid]
	for i := 6; i < len(pts); i += 25 {
		t := pts[i]
		ax := 0
		if i+1 < len(pts) && pts[i+1].X == t.X {
			ax = 1
		}
		x, y := gateOrigin(gk, t.X, t.Y, ax)
		if g.CanPlaceGate(p, gk, x, y, ax) {
			w, h := footprint(gk, ax)
			for ty := y; ty < y+h; ty++ {
				for tx := x; tx < x+w; tx++ {
					if id := g.Map.Occ[g.Map.I(tx, ty)]; id != 0 {
						if o := g.byID[int(id)]; o != nil {
							g.removeQuiet(o)
						}
					}
				}
			}
			gt := g.PlaceBuildingA(pid, gk, x, y, true, ax)
			gt.Locked = true // 적에게 길을 내주지 않는다
			g.occupy(gt, true)
		}
	}
}

// Bases created late in setup can split an inlet. Check the finished coastline
// before the first tick, leaving fleets alone when they already share a sea.
func (g *Game) connectStartingFleets() {
	var ships []*Ent
	for _, e := range g.Ents {
		if !e.Dead && e.IsShip() && g.Map.In(int(e.X), int(e.Y)) {
			ships = append(ships, e)
		}
	}
	if len(ships) == 0 {
		return
	}
	m := g.Map
	comp, sizes := g.waterComps()
	at := func(e *Ent) int { return m.I(int(e.X), int(e.Y)) }
	used := map[int]bool{}
	var largest, home int32
	for i, n := range sizes {
		if n > sizes[largest] {
			largest = int32(i)
		}
	}
	if sizes[largest] < 300 {
		return
	}
	shared := false
	for _, e := range ships {
		used[at(e)] = true
		c := comp[at(e)]
		if e.Owner == g.Human && sizes[c] >= 300 && sizes[c] > sizes[home] {
			home = c
		}
	}
	for _, e := range ships {
		if home != 0 && e.Owner != g.Human && g.P[e.Owner].Diplomacy[g.Human] == 0 && comp[at(e)] == home {
			shared = true
		}
	}
	for _, e := range ships {
		c := comp[at(e)]
		stranded := home != 0 && !shared && e.Owner != g.Human && g.P[e.Owner].Diplomacy[g.Human] == 0
		if sizes[c] >= 300 && !stranded {
			continue
		}
		target := home
		if target == 0 {
			target = largest
		}
		best, dist := -1, m.W*m.W+m.H*m.H+1
		for i, id := range comp {
			if id != target || used[i] || !m.Passable(i%m.W, i/m.W, true) {
				continue
			}
			dx, dy := i%m.W-int(e.X), i/m.W-int(e.Y)
			if d := dx*dx + dy*dy; d < dist {
				best, dist = i, d
			}
		}
		if best >= 0 {
			used[best] = true
			e.X, e.Y = float64(best%m.W)+.5, float64(best/m.W)+.5
		}
	}
}
