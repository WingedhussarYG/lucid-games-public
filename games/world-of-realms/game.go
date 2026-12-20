package main

import (
	"math"
	"math/rand"
	"sort"
)

type EType uint8

const (
	EUnit EType = iota
	EBuilding
	ENature
)

type Order uint8

const (
	OIdle Order = iota
	OMove
	OAttack
	OAttackMove
	OGather
	OReturn
	OBuild
	OHeal
	OConvert
	OPickRelic
	ODeliverRelic
	OGarrison
	OUnload
	OTrade        // 교역: 내 시장(선착장) ↔ 다른 플레이어 시장(선착장)
	ORepair       // 공성 유닛 수리(기존 저장 명령 번호 유지)
	OAttackGround // 지면 공격
)

type QItem struct {
	Unit int    // 생산할 유닛 ID
	Tech int    // 연구할 기술 ID (유닛 업그레이드는 -유닛ID)
	Line string // 업그레이드 대상 계열
	Prog float64
	Cost Cost
	Hero bool
}

type Stats struct {
	HP, Atk, MA, PA, Rng, MinR, Reload, Spd, LOS, Acc, Blast float64
	Attacks                                                  map[int]float64
	Armors                                                   map[int]float64
	Regen                                                    float64 // 분당 회복
	Trample                                                  float64 // 근접 범위 피해 비율
	ExtraProj                                                int
	Carry                                                    float64
	Work                                                     float64 // 작업 속도 배율(주민)
	ConvRes                                                  float64
	IgnorePierce, RocketCart, DebuffSnapshot                 bool
	Projectile57                                             bool
	SourceUnit57                                             int
	SourceX57, SourceY57                                     float64
}

type Ent struct {
	ID      int
	T       EType
	Owner   int
	U       *UnitData
	BK      BKind
	NK      NatKind
	X, Y    float64
	Size    int
	FW      int     // 차지 칸 가로(0이면 Size). 성문은 길쭉하다
	FH      int     // 차지 칸 세로
	Locked  bool    // 성문 잠금
	noPath  bool    // 마지막 길찾기가 목표에 닿지 못함(성벽에 막힘)
	sndT    float64 // 다음 일하는 소리 시각
	Stand   bool    // 제자리 지키기: 사거리 밖 적을 쫓지 않는다
	AutoTgt bool    // 지금 대상은 스스로 고른 것(명령받은 대상이 아님)
	stuckT  float64
	HP      float64
	St      *Stats
	Dead    bool
	DeadT   float64

	// 이동
	Path    []Pt
	PathI   int
	GoalX   float64
	GoalY   float64
	Dir     float64
	Moving  bool
	Anim    int
	AnimT   float64
	RepathT float64
	chaseID int
	Stuck   float64

	// 명령
	Ord               Order
	Tgt               int
	TgtX, TgtY        float64
	Cool              float64
	Queue             []Order // (사용 안 함, 확장용)
	Task              ResKind
	Carry             float64
	CarryK            ResKind
	LastRes           int
	WorkT             float64
	ConvT             float64
	FaithT            float64
	HasRelic          bool
	Packed            bool    // 트레뷰셋 투석기: 이동 형태(공격 불가)
	PackT             float64 // 설치·해체 진행 시간
	PackDir           int8    // 설치·해체 중: 1 설치(공격 형태로), -1 해체(이동 형태로)
	FormSpd           float64 // 대형 이동 속도(가장 느린 유닛에 맞춤, 0이면 제 속도)
	Hero              bool
	King              bool
	CheatUnit         string
	Garrison          []int
	In                int     // 들어가 있는 건물·배 ID(0이면 밖)
	Inside            []int   // 안에 주둔한 유닛 ID
	Label             string  // 캠페인 영웅 이름
	Boost             float64 // 캠페인 영웅 능력치 배율
	NavalChargeT      float64
	ScenarioSlowUntil float64
	ScenarioOrigin    int     // 편입 전 세력(캠페인 보호 목표용)
	BurnT             float64 // 신기전 화염: 남은 시간
	BurnDPS           float64 // 화염 초당 피해
	BurnBy            int     // 불을 붙인 플레이어
	ChargeUsed57      bool
	ShieldMode57      bool
	JaguarKills57     int
	ArmorLoss57       float64
	ArmorUntil57      float64
	RallyUntil57      float64
	GuardHits57       int
	GuardUntil57      float64
	FearUntil57       float64
	FearImmuneUntil57 float64
	FearNext57        float64

	// 건물
	Built    bool
	Progress float64
	Builders int
	builders int
	BQueue   []QItem
	Rally    bool
	RX, RY   float64
	FoodLeft float64
	FarmerID int
	Farmer2  int  // 목장의 두 번째 목동
	AutoRe   bool // 어살: 고갈되면 목재로 저절로 수리

	// 교역 유닛
	THome int // 내 시장·선착장
	TAway int // 상대 시장·선착장
	Age   int // 그림 갱신용(지을 때의 시대)

	// 자연
	Amount float64
	ResK   ResKind
	Var    int
	Prey   NatKind // 고기가 된 짐승 종류

	Sel bool

	// 전술 전투(0이면 기존 동작)
	Squad   int       // 분대 번호
	Vet     uint8     // 숙련도 단계(0~3)
	TacRole uint8     // 건물의 전술 역할: 1 본부, 2 본부 방어탑, 3 전진기지
	tacRet  bool      // 퇴각 중(분대 표에서 옮겨 적는다)
	tacSq   *TacSquad // 속한 분대(분대 표에서 옮겨 적는다. 기존 모드에서는 늘 nil)
}

func (e *Ent) Alive() bool { return !e.Dead && e.HP > 0 }

// 중심 좌표(칸 단위)
func (e *Ent) CX() float64 {
	if e.T == EUnit {
		return e.X
	}
	return e.X + float64(e.fw())/2
}
func (e *Ent) CY() float64 {
	if e.T == EUnit {
		return e.Y
	}
	return e.Y + float64(e.fh())/2
}

func (e *Ent) IsVillager() bool { return e.T == EUnit && e.U.Cat == "villager" }
func (e *Ent) IsShip() bool     { return e.T == EUnit && e.U.Cat == "ship" }
func (e *Ent) IsMonk() bool {
	return e.T == EUnit && (e.U.Cat == "monk" || e.U.Int == "itinerant_cleric")
}
func (e *Ent) IsMilitary() bool {
	return e.T == EUnit && !e.IsVillager() && !e.IsMonk() && e.U.Cat != "herdable" && e.U.Int != "fishing_skiff" && e.U.Int != "trade_wagon" && e.U.Int != "merchant_sailer" && e.U.Int != "troop_ferry" && e.U.Int != "MULECART"
}
func (e *Ent) Fisher() bool { return e.T == EUnit && e.U.Int == "fishing_skiff" }

func (e *Ent) Name() string {
	switch e.T {
	case EUnit:
		if e.Label != "" {
			return e.Label
		}
		if e.CheatUnit != "" {
			return e.CheatUnit
		}
		if e.King {
			return "왕"
		}
		if g := nameGame; g != nil && e.Owner >= 0 && e.Owner < len(g.P) && g.P[e.Owner] != nil {
			return serviceName(g.P[e.Owner].Civ, e.U)
		}
		return e.U.Name
	case EBuilding:
		if e.TacRole != 0 {
			if n := tacBldName(e); n != "" {
				return n
			}
		}
		if g := nameGame; modRT != nil && g != nil && e.Owner >= 0 && e.Owner < len(g.P) && g.P[e.Owner] != nil {
			if n := modBldName(g.P[e.Owner].Civ, e.BK); n != "" {
				return n
			}
		}
		if n := ancBldName(e); n != "" {
			return n
		}
		if g := nameGame; g != nil && e.Owner >= 0 && e.Owner < len(g.P) && g.P[e.Owner] != nil {
			if n := variantName(g.P[e.Owner].Civ, e.BK); n != "" {
				return n
			}
		}
		return e.BK.Name()
	}
	if e.NK == NMonument {
		if n := tacPointName(e); n != "" {
			return n
		}
	}
	return natNames[e.NK]
}

var natNames = map[NatKind]string{NTree: "나무", NGold: "금광", NStone: "석재 광산", NBerry: "열매 덤불", NSheep: "양", NDeer: "사슴", NBoar: "멧돼지", NFish: "물고기", NRelic: "유물", NCarcass: "고기", NMonument: "기념비", NPeak: "산봉우리", NStump: "그루터기"}

// 두 개체 가장자리 사이 거리(칸)
func edgeDist(a, b *Ent) float64 {
	ax0, ay0, ax1, ay1 := bounds(a)
	bx0, by0, bx1, by1 := bounds(b)
	dx := math.Max(0, math.Max(bx0-ax1, ax0-bx1))
	dy := math.Max(0, math.Max(by0-ay1, ay0-by1))
	return math.Hypot(dx, dy)
}

func bounds(e *Ent) (float64, float64, float64, float64) {
	switch e.T {
	case EUnit:
		r := 0.2
		return e.X - r, e.Y - r, e.X + r, e.Y + r
	case ENature:
		return e.X - 0.45, e.Y - 0.45, e.X + 0.45, e.Y + 0.45
	}
	return e.X, e.Y, e.X + float64(e.fw()), e.Y + float64(e.fh())
}

// ---- 플레이어 ----

type Mod struct {
	Team58 bool // 매번 재구성하는 팀 효과. 개인 기술 수정자와 분리한다.
	Sel    func(u *UnitData) bool
	Stat   string // hp, atk, ma, pa, rng, reload, spd, los, acc, regen, trample, proj, carry, work, cost, time, vs<class>, arm<class>
	Mul    bool
	Val    float64
}

type Eco struct {
	Gather         [4]float64 // 채집 속도 배율
	FarmFood       float64    // 경작지 식량 추가
	PastureAnimals int        // 목장 가축 추가(마리)
	BuildSpeed     float64
	TrainSpeed     map[BKind]float64
	ResearchSpd    float64
	TechCost       float64 // 기술 비용 배율
	BldCost        map[BKind]float64
	AgeCost        float64
	NoHouses       bool
	PopBonus       int
	RelicGold      float64
	FreeTechs      map[int]bool
	TradeFee       float64
	TradeSpd       float64 // 교역 유닛 이동 속도 배율(대상 연구)
	TradeIncome    float64 // 교역 수익 추가 비율(백제)
	HouseLimitUp   int
	FoodPerTick    float64 // 둔전 등
	GoldPerKill    float64
	LootPct        float64
	WoodGold       float64 // 지폐: 벌목 시 금 추가 비율
	FarmGold       float64 // 부르고뉴 포도밭
	StoneGold      float64 // 폴란드
	BerryWood      float64 // 포르투갈? (식량 채집 시 나무)
	HuntBonus      float64
	CarryBonus     float64
	DropBonus      float64 // 하차 시 추가 비율
	ShepherdMul    float64
	LumberMul      float64
	FishMul        float64
	BldHP          float64
	TowerArrows    int
	CastleArrows   int
	TCArrows       int
	Instant        bool // aegis
	Invincible     bool
}

type Player struct {
	RagnarChapter59 int // transient campaign production rules, restored from mission
	RagnarHorses59  bool
	teamEco58       Eco
	teamKeys58      string
	teamReady58     bool
	ChurchRelic     bool // 사용하지 않음(예전 세이브 호환용 필드)
	ID              int
	Name            string
	Civ             *CivData
	Color           RGB
	ColorIdx        int
	Team            int
	Res             [4]float64
	Pop             int
	PopCap          int
	PopMax          int
	Age             int
	Techs           map[int]bool
	Busy            map[int]bool // 연구 중
	Tier            map[string]int
	Human           bool
	AI              *AI
	Defeated        bool
	Explored        []bool
	Visible         []bool
	Mods            []Mod
	Eco             Eco
	cache           map[int]*Stats
	Kills           int
	Lost            int
	Gathered        [4]float64
	TradeGold       float64 // 교역으로 번 금
	NoFarmRe        bool    // 방앗간 토글: 경작지가 고갈되면 다시 심지 않는다(기본은 자동으로 다시 심음)
	NoTrapRe        bool    // 선착장 토글: 어살이 고갈되면 자동으로 수리하지 않는다
	Score           float64
	// 통계
	Trained   int
	Built     int
	BldLost   int
	Razed     int
	KillValue float64
	TechCount int
	TechValue float64
	AgeT      [4]float64
	Hist      []Snap
	RevealAll bool
	NoFog     bool
	WonderT   float64
	RelicT    float64
	HillT     float64
	HeroMade  map[int]bool
	Price     [4]float64 // 시장 시세(100개당 금)
	Diplomacy []int      // 0 적, 1 동맹
	tac       bool       // 전술 전투: 비용을 분대·전술 자원 기준으로 계산한다
	vetCache  map[[2]int]*Stats
}

func (p *Player) Enemy(o int) bool {
	if o < 0 || o == p.ID {
		return false
	}
	// 1 동맹, 2 중립(자동으로 공격하지 않음), 0 적
	if p.Diplomacy != nil && p.Diplomacy[o] != 0 {
		return false
	}
	return true
}

func (p *Player) invalidate() { p.cache, p.vetCache = map[int]*Stats{}, nil }

func (p *Player) Stats(u *UnitData) *Stats {
	if s, ok := p.cache[u.ID]; ok {
		return s
	}
	s := &Stats{IgnorePierce: isCompositeBow(u), RocketCart: u.Int == "HWACHA" || u.Int == "HHWACHA" || u.Int == "fire_arrow_cart" || u.Int == "heavy_fire_arrow_cart", HP: u.HP, Atk: u.Atk, MA: u.MA, PA: u.PA, Rng: u.Rng, MinR: u.MinR, Reload: u.Reload, Spd: u.Spd, LOS: u.LOS, Acc: u.Acc, Blast: u.Blast,
		Attacks: classMap(u.Attacks), Armors: classMap(u.Armors), Carry: 10, Work: 1}
	if fireShip52(u) {
		s.Acc = 100
	}
	if u.ID == aChariot || u.ID == aScythe || u.ID == aChariotArcher {
		s.ConvRes = 2
	}
	if s.Reload <= 0 {
		s.Reload = 2
	}
	if n := hwachaVolley(u); n > 0 {
		s.ExtraProj = n - 1
	}
	if u.ID == panokseon57 {
		s.ExtraProj++
	}
	if isRepeater60(u) {
		s.ExtraProj += 2
	}
	if u.Int == "counterweight_engine" || u.Int == "counterweight_engine_2" {
		tb := GD.Units[42]
		s.Atk, s.Rng, s.MinR, s.Reload, s.Attacks = tb.Atk, tb.Rng, tb.MinR, tb.Reload, classMap(tb.Attacks)
		s.Spd = GD.Units[331].Spd
	}
	for _, m := range p.Mods {
		if m.Sel != nil && !m.Sel(u) {
			continue
		}
		applyMod(s, m)
	}
	if selArcher(u) {
		s.Acc = 80
		if p.Techs[437] {
			s.Acc = 92
		}
	}
	p.cache[u.ID] = s
	return s
}

func applyMod(s *Stats, m Mod) {
	add := func(v *float64) {
		if m.Mul {
			*v *= m.Val
		} else {
			*v += m.Val
		}
	}
	switch m.Stat {
	case "hp":
		add(&s.HP)
	case "atk":
		add(&s.Atk)
		if _, ok := s.Attacks[4]; ok && s.Rng <= 1 {
			add2(s.Attacks, 4, m)
		} else if _, ok := s.Attacks[3]; ok {
			add2(s.Attacks, 3, m)
		} else if _, ok := s.Attacks[4]; ok {
			add2(s.Attacks, 4, m)
		}
	case "ma":
		add(&s.MA)
		add2(s.Armors, 4, m)
	case "pa":
		add(&s.PA)
		add2(s.Armors, 3, m)
	case "rng":
		add(&s.Rng)
		add(&s.LOS)
	case "reload":
		add(&s.Reload)
	case "spd":
		add(&s.Spd)
	case "los":
		add(&s.LOS)
	case "acc":
		add(&s.Acc)
	case "regen":
		add(&s.Regen)
	case "trample":
		add(&s.Trample)
	case "proj":
		s.ExtraProj += int(m.Val)
	case "carry":
		add(&s.Carry)
	case "work":
		add(&s.Work)
	case "convres":
		add(&s.ConvRes)
	case "blast":
		add(&s.Blast)
	default:
		if len(m.Stat) > 2 && m.Stat[:2] == "vs" {
			c := atoiSafe(m.Stat[2:])
			add2(s.Attacks, c, m)
		} else if len(m.Stat) > 3 && m.Stat[:3] == "arm" {
			c := atoiSafe(m.Stat[3:])
			if _, ok := s.Armors[c]; ok {
				add2(s.Armors, c, m)
			}
		}
	}
}

func add2(mp map[int]float64, k int, m Mod) {
	if m.Mul {
		mp[k] *= m.Val
	} else {
		mp[k] += m.Val
	}
}

func atoiSafe(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	return n
}

// UnitCost는 문명 보너스를 반영한 유닛 비용이다.
func (p *Player) UnitCost(u *UnitData) Cost {
	c := u.Cost
	for _, m := range p.Mods {
		if m.Stat != "cost" && m.Stat != "costg" && m.Stat != "costf" && m.Stat != "costw" {
			continue
		}
		if m.Sel != nil && !m.Sel(u) {
			continue
		}
		switch m.Stat {
		case "cost":
			c = c.Scale(m.Val)
		case "costg":
			c.G *= m.Val
		case "costf":
			c.F *= m.Val
		case "costw":
			c.W *= m.Val
		}
	}
	if p.tac {
		return tacSquadCost(p, u, c)
	}
	return Cost{math.Round(c.F), math.Round(c.W), math.Round(c.G), math.Round(c.S)}
}

func (p *Player) TrainTime(u *UnitData, bk BKind) float64 {
	t := u.Time
	for _, m := range p.Mods {
		if m.Stat == "time" && (m.Sel == nil || m.Sel(u)) {
			t *= m.Val
		}
	}
	if f, ok := p.Eco.TrainSpeed[bk]; ok && f > 0 {
		t /= f
	}
	return t / teamMul58(p.teamEco58.TrainSpeed[bk])
}

func (p *Player) BldCost(k BKind) Cost {
	if p.tac {
		return tacBuildingCost(k)
	}
	c := p.bdata(k).Cost
	if p.Civ.Key == "siam_realm" && (k == BMill || k == BFarm || k == BTownCenter) {
		c.F += c.W
		c.W = 0
	}
	if f, ok := p.Eco.BldCost[k]; ok {
		c = c.Scale(f)
	}
	c = c.Scale(teamMul58(p.teamEco58.BldCost[k]))
	return Cost{math.Round(c.F), math.Round(c.W), math.Round(c.G), math.Round(c.S)}
}

func (p *Player) CanAfford(c Cost) bool {
	return p.Res[0] >= c.F-1e-6 && p.Res[1] >= c.W-1e-6 && p.Res[2] >= c.G-1e-6 && p.Res[3] >= c.S-1e-6
}

func (p *Player) Pay(c Cost) bool {
	if !p.CanAfford(c) {
		return false
	}
	p.Res[0] -= c.F
	p.Res[1] -= c.W
	p.Res[2] -= c.G
	p.Res[3] -= c.S
	return true
}

func (p *Player) Refund(c Cost) {
	p.Res[0] += c.F
	p.Res[1] += c.W
	p.Res[2] += c.G
	p.Res[3] += c.S
}

// ---- 게임 ----

type Projectile struct {
	Ground58 bool // 지정 지면 착탄
	X, Y, Z  float64
	SX, SY   float64
	TX, TY   float64
	T, Dur   float64
	Tgt      int
	Owner    int
	St       *Stats
	Src      int
	Kind     int // 0 화살, 1 돌, 2 탄환, 3 볼트, 4 불
	Miss     bool
	Splash   float64
	Arc      float64
	Delay    float64 // 쏘기 전 기다림(신기전 일제 사격을 차례로)
	Home     bool    // 목표를 따라가 반드시 맞는다(신기전 궁병)
	BurnDPS  float64 // 맞으면 불붙임: 초당 피해
	BurnDur  float64 // 불붙는 시간
}

type FX struct {
	X, Y, Z float64
	T, Dur  float64
	Kind    int // 0 연기, 1 폭발, 2 글자, 3 먼지, 4 포구 연기, 5 핵 폭발, 6 광선 불꽃
	Text    string
	Col     RGB
}

type Msg struct {
	Text string
	T    float64
	Col  RGB
}

type Settings struct {
	CampaignRewards59 map[string]bool
	Operations        map[string]float64
	Mode              string
	Sandbox           bool // 모든 진영 직접 지휘, AI와 자동 승패 없음
	MapType           string
	MapSize           int
	Players           []PlayerSetup
	Difficulty        int // 0 쉬움 1 보통 2 어려움 3 매우 어려움
	StartRes          int // 0 표준 1 중간 2 높음
	StartAge          int
	PopLimit          int
	Speed             float64
	Reveal            int // 0 보통 1 탐색됨 2 모두 공개
	Treaty            float64
	Seed              int64
	Campaign          *Mission
	Turbo             bool
	Starts            []fpt // 캠페인: 플레이어별 시작 지점(지도 비율)
	AllTech           bool  // 모든 기술(모든 나라가 일반 유닛·기술을 모두 씀)
	RandStart         bool  // 실제 지형 지도: 정해진 자리 대신 무작위 시작 위치
	Ancient           bool  // 고대 문명 게임(고대 문명만, 1편 시대 이름)
}

type PlayerSetup struct {
	CivKey string
	Human  bool
	Team   int
	Color  int
}

type Game struct {
	cmdLand, cmdSea []commandAura // 주인별 지휘관 위치(commander_aura.go, 틱마다 다시 찾는다)
	cmdLossUntil    []float64     // 주인별 지휘관 전사 벌칙이 끝나는 시각(저장하지 않는다)
	specB           []*Ent        // 둘레에 효과를 주는 고유 건물(대상 숙소·성벽 교회), 프레임마다 갱신
	S               Settings
	Map             *Map
	Ents            []*Ent
	byID            map[int]*Ent
	nextID          int
	P               []*Player
	Human           int
	Time            float64
	Proj            []*Projectile
	Snd             []SndEv // 아직 들려주지 않은 소리
	FX              []*FX
	Msgs            []Msg
	rng             *rand.Rand
	mctx            *mapCtx   // 지도 생성 중에만 쓴다
	Remains         []*Remain // 시체·잔해(저장하지 않음)
	loading         bool      // 저장 파일을 불러오는 중(시대 보너스로 유닛을 만들지 않는다)
	grid            [][]int32
	visT            float64
	aiT             float64
	Over            bool
	Winner          int // 승리 팀
	WinText         string
	Paused          bool
	Hill            *Ent
	HillOwner       int
	relics          int     // 맵의 유물 수(유물 승리)
	storm           float64 // 배틀 로얄 안전 지대 반지름
	ModeT           float64
	Script          *Mission
	Flags           map[string]bool
	dirty           bool // 미니맵 갱신
	alertT          float64
	AlertX          float64
	AlertY          float64
	Tac             *TacState // 전술 전투 상태(다른 모드에서는 nil)
	ModNotice       string    // 불러온 저장 파일의 모드가 꺼져 있다는 안내(mods.go, 저장하지 않음)
}

// ---- 시장 ----

func (p *Player) MarketBuy(r int) bool {
	if p.Price[r] == 0 {
		p.Price[r] = 100
	}
	cost := math.Round(p.Price[r] * (1 + marketFee(p)))
	if p.Res[RGold] < cost {
		return false
	}
	p.Res[RGold] -= cost
	p.Res[r] += 100
	p.Price[r] = math.Min(9999, p.Price[r]+3)
	return true
}

func (p *Player) MarketSell(r int) bool {
	if p.Price[r] == 0 {
		p.Price[r] = 100
	}
	if p.Res[r] < 100 {
		return false
	}
	p.Res[r] -= 100
	p.Res[RGold] += math.Round(p.Price[r] * (1 - marketFee(p)))
	p.Price[r] = math.Max(20, p.Price[r]-3)
	return true
}

func (g *Game) E(id int) *Ent {
	e := g.byID[id]
	if e == nil || e.Dead {
		return nil
	}
	return e
}

func (g *Game) msg(text string, col RGB) {
	g.Msgs = append(g.Msgs, Msg{Text: text, T: g.Time, Col: col})
	if len(g.Msgs) > 40 {
		g.Msgs = g.Msgs[len(g.Msgs)-40:]
	}
}

func (g *Game) newEnt(t EType, owner int) *Ent {
	g.nextID++
	e := &Ent{ID: g.nextID, T: t, Owner: owner, Tgt: 0, LastRes: 0, FarmerID: 0}
	g.Ents = append(g.Ents, e)
	g.byID[e.ID] = e
	g.dirty = true
	return e
}

func (g *Game) SpawnUnit(owner int, uid int, x, y float64) *Ent {
	uid = g.ancientSpawnID(owner, uid, x, y)
	u := GD.Units[uid]
	if u == nil {
		return nil
	}
	e := g.newEnt(EUnit, owner)
	e.U = u
	e.X, e.Y = x, y
	p := g.P[owner]
	e.St = entStats(p, e)
	e.HP = e.St.HP
	e.Dir = math.Pi * 0.25
	if u.Int == "counterweight_engine_2" {
		e.Packed = true
	}
	return e
}

func (g *Game) PlaceBuilding(owner int, k BKind, x, y int, built bool) *Ent {
	return g.PlaceBuildingA(owner, k, x, y, built, 0)
}

// PlaceBuildingA: axis는 성문 방향(0 x, 1 y)
func (g *Game) PlaceBuildingA(owner int, k BKind, x, y int, built bool, axis int) *Ent {
	if k == BBombard && g.P[owner].Civ.ancientArms() {
		k = BTower
	}
	e := g.newEnt(EBuilding, owner)
	e.BK = k
	e.X, e.Y = float64(x), float64(y)
	e.Size = bdefs[k].Size
	g.clearStumps58(x, y, e.Size, e.Size)
	e.FW, e.FH = footprint(k, axis)
	if sz := bldSize(g.P[owner].Civ, k); sz != e.Size {
		e.Size, e.FW, e.FH = sz, sz, sz
	}
	d := k.Data()
	e.St = buildingStats(g.P[owner], k)
	e.Built = built
	if built {
		e.HP = e.St.HP
		e.Progress = 1
	} else {
		e.HP = 1
	}
	e.Age = g.P[owner].Age
	if !isFieldK(k) {
		g.occupy(e, true)
	}
	if isFarmK(k) {
		e.FoodLeft = fieldFood(g.P[owner], k)
	}
	if k == BFishTrap && built {
		e.FoodLeft = trapFood
	}
	if built {
	}
	_ = d
	return e
}

func buildingStats(p *Player, k BKind) *Stats {
	d := p.bdata(k)
	s := &Stats{HP: d.HP, Atk: d.Atk, MA: d.MA, PA: d.PA, Rng: d.Rng, MinR: d.MinR, Reload: d.Reload, LOS: d.LOS, Acc: 80,
		Attacks: classMap(d.Attacks), Armors: classMap(d.Armors)}
	if s.Reload <= 0 {
		s.Reload = 2
	}
	vr := civVariant(p.Civ, k)
	if k == BDock && vr == 0 {
		s.Atk = 0
		s.Attacks = map[int]float64{}
	}
	buildingTweaks(p, k, s)
	ancientBuildingStats52(p, k, s)
	if k == BTower && vr == 0 {
		lv := 0
		if p.Techs[140] {
			lv = 1
			bd := GD.Blds[234]
			s.HP, s.Atk, s.MA, s.PA, s.Attacks = bd.HP, bd.Atk, bd.MA, bd.PA, classMap(bd.Attacks)
		}
		if p.Techs[63] {
			lv = 2
			bd := GD.Blds[235]
			s.HP, s.Atk, s.MA, s.PA, s.Attacks = bd.HP, bd.Atk, bd.MA, bd.PA, classMap(bd.Attacks)
		}
		_ = lv
	}
	switch k {
	case BTower:
		if p.Techs[608] { // 활 발사구: 감시 +1, 경호 +2, 성채 +3
			n := 1.0
			if p.Techs[63] {
				n = 3
			} else if p.Techs[140] {
				n = 2
			}
			s.Atk += n
			s.Attacks[3] += n
		}
		if p.Techs[380] { // 가열 사격: 함선에 +125%
			s.Attacks[16] += s.Atk * 1.25
		}
	case BCastle, BKrepost:
		if p.Techs[380] {
			s.Attacks[16] += 4
		}
	case BWall:
		if p.Techs[194] { // 강화 석벽
			bd := GD.Blds[155]
			s.HP, s.MA, s.PA, s.Armors = bd.HP, bd.MA, bd.PA, classMap(bd.Armors)
		}
	case BGate:
		if p.Techs[194] {
			s.HP *= 5.0 / 3
			s.Armors[11] += 4
			s.MA += 4
			s.PA += 4
		}
	}
	if p.Techs[322] && (k == BTownCenter || k == BTower || k == BCastle || k == BBombard || k == BKrepost) {
		s.MinR = 0 // 살인 구멍
	}
	s.HP *= 1 + p.Eco.BldHP + p.teamEco58.BldHP
	if sanseong60(p, k) {
		s.HP *= 1.2
		if s.Atk > 0 {
			s.Rng++
		}
	}
	for _, t := range []int{50, 51} {
		if p.Techs[t] {
			s.HP *= 1.1
			s.MA++
			s.PA++
			s.Armors[4]++
			s.Armors[3]++
		}
	}
	if (k == BTownCenter || k == BTower || k == BCastle || k == BKrepost || vr != 0) && s.Atk > 0 {
		for _, t := range []int{199, 200, 201} {
			if p.Techs[t] {
				s.Atk++
				s.Attacks[3]++
				s.Rng++
			}
		}
	}
	return s
}

func (g *Game) occupy(e *Ent, on bool) {
	var v int32
	if on {
		v = int32(e.ID)
	}
	for y := int(e.Y); y < int(e.Y)+e.fh(); y++ {
		for x := int(e.X); x < int(e.X)+e.fw(); x++ {
			if g.Map.In(x, y) {
				if on || g.Map.Occ[g.Map.I(x, y)] == int32(e.ID) {
					g.Map.Occ[g.Map.I(x, y)] = v
				}
			}
		}
	}
	if e.T == EBuilding && isGateK(e.BK) {
		g.gateMark(e, on)
	}
}

func (g *Game) AddNature(k NatKind, x, y int, amount float64) *Ent {
	if !g.Map.In(x, y) || g.Map.Occ[g.Map.I(x, y)] != 0 {
		return nil
	}
	e := g.newEnt(ENature, -1)
	e.NK = k
	e.X, e.Y = float64(x)+0.5, float64(y)+0.5
	e.Size = 1
	e.Amount = amount
	e.Var = g.rng.Intn(3)
	e.HP = 1
	switch k {
	case NTree:
		e.ResK = RWood
	case NGold:
		e.ResK = RGold
	case NStone:
		e.ResK = RStone
	default:
		e.ResK = RFood
	}
	switch k {
	case NSheep:
		e.HP = 7
	case NDeer:
		e.HP = 5
	case NBoar:
		e.HP = 75
	case NRelic, NFish, NCarcass:
	}
	if k == NStump {
		e.Size = 0
	}
	if k != NStump && k != NFish && k != NSheep && k != NDeer && k != NBoar && k != NRelic && k != NCarcass {
		g.Map.Occ[g.Map.I(x, y)] = int32(e.ID)
	}
	return e
}

// ---- 시대 ----

func (g *Game) AgeReady(p *Player) (bool, string) {
	if p.RagnarChapter59 > 0 && p.Age >= ragnarAgeCap59(p.RagnarChapter59) {
		return false, "이 임무의 최고 시대입니다."
	}
	if p.Age >= 3 {
		return false, "최고 시대"
	}
	need := map[int][]BKind{
		0: {BMill, BLumber, BMining, BBarracks, BDock},
		1: {BArchery, BStable, BBlacksmith, BMarket},
		2: {BUniversity, BSiege, BMonastery},
	}[p.Age]
	have := map[BKind]bool{}
	castle := false
	for _, e := range g.Ents {
		if e.T == EBuilding && e.Owner == p.ID && e.Built && !e.Dead {
			have[e.BK] = true
			if e.BK == BCastle {
				castle = true
			}
		}
	}
	n := 0
	for _, k := range need {
		if have[k] {
			n++
		}
	}
	if n >= 2 || (p.Age == 2 && castle) {
		return true, ""
	}
	names := make([]string, len(need))
	for i, k := range need {
		names[i] = k.Name()
	}
	return false, Tf("다음 중 2개 필요: %s", Tjoin(names, ", "))
}

var ageTechs = [3]int{101, 102, 103}

// Snap: 시간대 그래프용 표본
type Snap struct {
	T             float64
	Pop, Vil, Mil int
	Score         float64
	Res           [4]float64
}

// ScoreParts: 점수 4분야(군사·경제·기술·사회)
func (g *Game) ScoreParts(p *Player) (mil, ec, tech, soc float64) {
	mil = p.KillValue/10 + float64(p.Razed)*10
	ec = (p.Gathered[0] + p.Gathered[1] + p.Gathered[2] + p.Gathered[3]) / 10
	tech = p.TechValue / 10
	soc = float64(p.Age) * 100
	for _, e := range g.Ents {
		if e.Dead || e.Owner != p.ID || e.T != EBuilding {
			continue
		}
		if e.BK == BWonder && e.Built {
			soc += 1000
		}
		if e.BK == BCastle && e.Built {
			soc += 50
		}
		if e.BK == BMonastery {
			soc += float64(len(e.Garrison)) * 50
		}
	}
	return
}

func (g *Game) ScoreOf(p *Player) float64 {
	a, b, c, d := g.ScoreParts(p)
	return math.Round(a + b + c + d)
}

func (g *Game) recordHistory() {
	for _, p := range g.P {
		s := Snap{T: g.Time, Score: g.ScoreOf(p), Res: p.Res}
		for _, e := range g.Ents {
			if e.Dead || e.Owner != p.ID || e.T != EUnit || e.IsHerd() {
				continue
			}
			s.Pop++
			if e.IsVillager() {
				s.Vil++
			} else if e.IsMilitary() {
				s.Mil++
			}
		}
		p.Score = s.Score
		p.Hist = append(p.Hist, s)
	}
}

func (g *Game) setAge(p *Player, age int) {
	p.AgeT[clampi(age, 0, 3)] = g.Time
	p.Age = age
	p.invalidate()
	g.refreshStats(p)
	if p.ID == g.Human {
		g.sndAlert(sFanfare, p.ID)
		g.msg(Tf("%s에 진입했습니다.", p.AgeName(age)), hexc(0xf0d070))
	} else {
		g.msg(Tf("%s(%s)이(가) %s에 진입했습니다.", p.Name, TCiv(p.Civ.Name), p.AgeName(age)), hexc(0xd0c0a0))
	}
	applyAgeBonuses(g, p)
	g.grantFreeTechs(p)
	g.ageBuildings(p)
}

// ageBuildings: 시대가 오르면 그 플레이어의 모든 건물이 새 시대 모습이 된다.
func (g *Game) ageBuildings(p *Player) {
	for _, e := range g.Ents {
		if e.T == EBuilding && e.Owner == p.ID && !e.Dead {
			e.Age = p.Age
		}
	}
	g.dirty = true
}

// entStats는 유닛 능력치(캠페인 영웅은 배율 적용)를 돌려준다.
func entStats(p *Player, e *Ent) *Stats {
	s := p.Stats(e.U)
	if e.Vet > 0 {
		s = p.vetStats(e.U, int(e.Vet), s)
	}
	if e.Boost <= 1 {
		return s
	}
	c := *s
	c.Attacks, c.Armors = map[int]float64{}, map[int]float64{}
	for k, v := range s.Attacks {
		c.Attacks[k] = v * (1 + (e.Boost-1)*0.4)
	}
	for k, v := range s.Armors {
		c.Armors[k] = v + 2
	}
	c.HP *= e.Boost
	c.Atk *= 1 + (e.Boost-1)*0.4
	c.Regen += 20
	return &c
}

// grantFreeTechs는 문명 보너스로 공짜인 기술·업그레이드를 시대가 되면 자동으로 완료한다.
func (g *Game) grantFreeTechs(p *Player) {
	if p.Civ.Key == "rajput" && p.Civ.HasUnit(1755) && p.Age >= 2 && p.Tier["camel"] == 0 {
		g.researchDone(p, QItem{Tech: -329, Line: "camel"})
	}
	for pass := 0; pass < 5; pass++ {
		for _, id := range sortedFreeTechs55(p) {
			if id > 0 {
				if !p.Civ.HasTech(id) || p.Techs[id] || p.Busy[id] {
					continue
				}
				t := techByID[id]
				if t == nil || p.Age < researchAge55(p, *t) || (t.Req != 0 && !p.Techs[t.Req]) {
					continue
				}
				g.researchDone(p, QItem{Tech: id})
				continue
			}
			uid := -id
			for _, l := range LinesFor(p.Civ) {
				for ti, tier := range l.Tiers {
					if tier[0] == uid && ti > 0 && p.Tier[l.Key] == ti-1 && p.Age >= l.Ages[ti] {
						g.researchDone(p, QItem{Tech: id, Line: l.Key})
					}
				}
			}
		}
	}
}

// refreshStats는 기술 연구 후 유닛·건물 능력치를 다시 계산한다(체력 비율 유지).
func (g *Game) refreshStats(p *Player) {
	p.invalidate()
	for _, e := range g.Ents {
		if e.Owner != p.ID || e.Dead {
			continue
		}
		var ns *Stats
		if e.T == EUnit {
			ns = entStats(p, e)
		} else if e.T == EBuilding {
			ns = buildingStats(p, e.BK)
			if e.TacRole != 0 {
				ns = tacBldStats(e, ns)
			}
		} else {
			continue
		}
		if e.St != nil && e.St.HP > 0 {
			e.HP = e.HP / e.St.HP * ns.HP
		}
		e.St = ns
	}
}

// ---- 공간 격자 ----

func (g *Game) rebuildGrid() {
	n := g.Map.W * g.Map.H
	if len(g.grid) != n {
		g.grid = make([][]int32, n)
	}
	for i := range g.grid {
		g.grid[i] = g.grid[i][:0]
	}
	for _, e := range g.Ents {
		if e.Dead || e.T == ENature || e.In != 0 {
			continue
		}
		if e.T == EUnit {
			x, y := int(e.X), int(e.Y)
			if g.Map.In(x, y) {
				i := g.Map.I(x, y)
				g.grid[i] = append(g.grid[i], int32(e.ID))
			}
		} else {
			for y := int(e.Y); y < int(e.Y)+e.fh(); y++ {
				for x := int(e.X); x < int(e.X)+e.fw(); x++ {
					if g.Map.In(x, y) {
						i := g.Map.I(x, y)
						g.grid[i] = append(g.grid[i], int32(e.ID))
					}
				}
			}
		}
	}
}

// near는 (x,y) 반경 r 안의 유닛·건물 ID를 넘긴다.
func (g *Game) near(x, y, r float64, f func(e *Ent) bool) {
	x0, y0 := int(x-r)-1, int(y-r)-1
	x1, y1 := int(x+r)+1, int(y+r)+1
	seen := map[int32]bool{}
	for ty := y0; ty <= y1; ty++ {
		for tx := x0; tx <= x1; tx++ {
			if !g.Map.In(tx, ty) {
				continue
			}
			for _, id := range g.grid[g.Map.I(tx, ty)] {
				if seen[id] {
					continue
				}
				seen[id] = true
				e := g.byID[int(id)]
				if e == nil || e.Dead {
					continue
				}
				if f(e) {
					return
				}
			}
		}
	}
}

// ---- 시야 ----

func (g *Game) updateVisibility() {
	for _, p := range g.P {
		if p.Visible == nil {
			p.Visible = make([]bool, g.Map.W*g.Map.H)
			p.Explored = make([]bool, g.Map.W*g.Map.H)
		}
		for i := range p.Visible {
			p.Visible[i] = p.NoFog
		}
		if p.RevealAll {
			for i := range p.Explored {
				p.Explored[i] = true
			}
		}
	}
	for _, e := range g.Ents {
		if e.Dead || e.Owner < 0 || e.T == ENature {
			continue
		}
		p := g.P[e.Owner]
		los := 4.0
		if e.St != nil && e.St.LOS > 0 {
			los = e.St.LOS
		}
		if infantry57(e) && g.yamatoTeam57(e.Owner) {
			los++
		}
		if e.T == EBuilding && !e.Built {
			los = 2
		}
		cx, cy := e.CX(), e.CY()
		r := int(math.Ceil(los))
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if float64(dx*dx+dy*dy) > los*los+0.5 {
					continue
				}
				x, y := int(cx)+dx, int(cy)+dy
				if !g.Map.In(x, y) {
					continue
				}
				i := g.Map.I(x, y)
				p.Visible[i] = true
				p.Explored[i] = true
				// 동맹 시야 공유
				for _, q := range g.P {
					if q.ID != p.ID && (g.S.Campaign != nil && g.Allied(q.ID, p.ID) || g.S.Campaign == nil && q.Team == p.Team && p.Team != 0) {
						if q.Visible != nil {
							q.Visible[i] = true
							q.Explored[i] = true
						}
					}
				}
			}
		}
	}
	for _, p := range g.P {
		if p.Techs[408] {
			for _, q := range g.P {
				if p.Enemy(q.ID) {
					for i, on := range q.Visible {
						if on {
							p.Visible[i] = true
							p.Explored[i] = true
						}
					}
				}
			}
		}
	}

}

func (g *Game) VisibleTo(p *Player, e *Ent) bool {
	if p.NoFog {
		return true
	}
	x, y := int(e.CX()), int(e.CY())
	if !g.Map.In(x, y) {
		return false
	}
	return p.Visible[g.Map.I(x, y)]
}

// ---- 개수 세기 ----

func (g *Game) count(owner int, f func(e *Ent) bool) int {
	n := 0
	for _, e := range g.Ents {
		if !e.Dead && e.Owner == owner && f(e) {
			n++
		}
	}
	return n
}

func (g *Game) updatePop() {
	for _, p := range g.P {
		p.Pop, p.PopCap = 0, 0
	}
	halfPop := map[int]int{}
	for _, e := range g.Ents {
		if e.Dead || e.Owner < 0 {
			continue
		}
		p := g.P[e.Owner]
		if e.T == EUnit {
			if e.U.Cat == "herdable" {
				continue
			}
			if ancT(p, 121) && isAncBarracks52(e.U) {
				halfPop[p.ID]++
			} else {
				p.Pop += unitPop(e.U)
			}
		} else if e.T == EBuilding && e.Built {
			p.PopCap += bldPop(p.Civ, e.BK)
			if e.BK == BHouse && ancT(p, 150) {
				p.PopCap += bldPop(p.Civ, e.BK)
			}
			if e.BK == BFeitoria {
				p.Pop += feitoriaPop
			}
		}
		for _, q := range e.BQueue {
			if q.Unit != 0 && q.Prog > 0 && GD.Units[q.Unit].Cat != "herdable" {
				if ancT(p, 121) && isAncBarracks52(GD.Units[q.Unit]) {
					halfPop[p.ID]++
				} else {
					p.Pop += unitPop(GD.Units[q.Unit])
				}
				break
			}
		}
	}
	for _, p := range g.P {
		p.Pop += (halfPop[p.ID] + 1) / 2
		if p.Eco.NoHouses {
			p.PopCap = p.PopMax
		}
		p.PopCap += p.Eco.PopBonus + p.teamEco58.PopBonus
		if p.PopCap > p.PopMax {
			p.PopCap = p.PopMax
		}
	}
	if g.Tac != nil {
		g.tacPop()
	}
}

func sortEntsByDepth(list []*Ent) {
	sort.Slice(list, func(i, j int) bool {
		a, b := list[i], list[j]
		da, db := depthOf(a), depthOf(b)
		return da < db
	})
}

func depthOf(e *Ent) float64 {
	if e.T == EBuilding {
		s := float64(e.fw()+e.fh()) / 2
		if isFieldK(e.BK) {
			return e.X + e.Y - 100
		}
		if isGateK(e.BK) {
			// 길쭉한 성문은 가운데 줄 기준으로
			return e.X + e.Y + float64(e.fw()+e.fh()-1)*0.5 + 0.9
		}
		return e.X + e.Y + s*0.9
	}
	return e.X + e.Y
}
