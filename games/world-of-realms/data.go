package main

import (
	_ "embed"
	"encoding/json"
	"log"
	"sort"
	"strconv"
)

//go:embed assets/gamedata.json
var gamedataJSON []byte

// Cost는 식량·나무·금·석재 비용이다.
type Cost struct{ F, W, G, S float64 }

func (c *Cost) UnmarshalJSON(b []byte) error {
	var m map[string]float64
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	c.F, c.W, c.G, c.S = m["f"], m["w"], m["g"], m["s"]
	return nil
}

func (c Cost) Arr() [4]float64 { return [4]float64{c.F, c.W, c.G, c.S} }

func (c Cost) Scale(f float64) Cost { return Cost{c.F * f, c.W * f, c.G * f, c.S * f} }

func (c Cost) IsZero() bool { return c.F == 0 && c.W == 0 && c.G == 0 && c.S == 0 }

type UnitData struct {
	ID       int
	Name     string   `json:"name"`
	Int      string   `json:"int"`
	Cost     Cost     `json:"cost"`
	Time     float64  `json:"time"`
	HP       float64  `json:"hp"`
	Atk      float64  `json:"atk"`
	MA       float64  `json:"ma"`
	PA       float64  `json:"pa"`
	Rng      float64  `json:"rng"`
	MinR     float64  `json:"minr"`
	Reload   float64  `json:"reload"`
	Spd      float64  `json:"spd"`
	LOS      float64  `json:"los"`
	Acc      float64  `json:"acc"`
	Blast    float64  `json:"blast"`
	Garrison int      `json:"garrison"`
	Attacks  [][2]int `json:"attacks"`
	Armors   [][2]int `json:"armors"`
	Cat      string   `json:"cat"`
	Desc     string   `json:"desc"`
	Amphib   bool     `json:"-"` // 땅과 깊은 물을 모두 다닌다(치트 유닛 상륙 지원정)
}

type BuildingData struct {
	ID       int
	Name     string   `json:"name"`
	Int      string   `json:"int"`
	Cost     Cost     `json:"cost"`
	Time     float64  `json:"time"`
	HP       float64  `json:"hp"`
	Atk      float64  `json:"atk"`
	MA       float64  `json:"ma"`
	PA       float64  `json:"pa"`
	Rng      float64  `json:"rng"`
	MinR     float64  `json:"minr"`
	Reload   float64  `json:"reload"`
	LOS      float64  `json:"los"`
	Garrison int      `json:"garrison"`
	Attacks  [][2]int `json:"attacks"`
	Armors   [][2]int `json:"armors"`
	Desc     string   `json:"desc"`
}

type TechData struct {
	ID   int
	Name string  `json:"name"`
	Int  string  `json:"int"`
	Cost Cost    `json:"cost"`
	Time float64 `json:"time"`
	Desc string  `json:"desc"`
}

type UpgradeData struct {
	Cost Cost    `json:"cost"`
	Time float64 `json:"time"`
}

type CivUU struct {
	ID    int    `json:"id"`
	Elite int    `json:"elite"`
	Name  string `json:"name"`
	Kind  string `json:"kind"`
}

type CivUT struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Effect string `json:"effect"`
}

type CivData struct {
	heritageYear int // per-match period for the art and captions
	Index        int
	Key          string   `json:"key"`
	Name         string   `json:"name"`
	DLC          string   `json:"dlc"`
	Type         string   `json:"type"`
	Bonuses      []string `json:"bonuses"`
	Team         string   `json:"team"`
	UU           []CivUU  `json:"uu"`
	UT           []CivUT  `json:"ut"`
	Art          string   `json:"art"`
	Wonder       struct {
		Name     string `json:"name"`
		Recipe   string `json:"recipe"`
		Verified bool   `json:"verified"`
	} `json:"wonder"`
	Units     []int `json:"units"`
	Ancient   int   `json:"-"` // AncientNone/Both/Only
	Buildings []int `json:"buildings"`
	Techs     []int `json:"techs"`

	// ModKey: a faction a user mod added (mods.go). It keeps the Key of the civilisation it is based on, so that
	// civilisation's rules apply; ModKey is its own id in setups and saves.
	ModKey string `json:"-"`

	ancientBattle bool // player copy, distinct from AncientBoth in the catalogue
	unitSet       map[int]bool
	techSet       map[int]bool
	bldSet        map[int]bool
}

func (c *CivData) HasUnit(id int) bool {
	return c.unitSet[id] && (!c.ancientArms() || ancientReplacement(id) == 0)
}
func (c *CivData) HasTech(id int) bool {
	return c.techSet[id] && (!c.ancientArms() || id != 47 && id != 64)
}
func (c *CivData) HasBuilding(id int) bool {
	return c.bldSet[id] && (id != 236 || !c.ancientArms())
}

func (c *CivData) IsUU(id int) bool {
	for _, u := range c.UU {
		if u.ID == id || u.Elite == id {
			return true
		}
	}
	return false
}

type GameData struct {
	Civs     []*CivData               `json:"civs"`
	UnitsRaw map[string]*UnitData     `json:"units"`
	BldRaw   map[string]*BuildingData `json:"buildings"`
	TechsRaw map[string]*TechData     `json:"techs"`
	UpgRaw   map[string]*UpgradeData  `json:"upgrades"`
	Ages     []string                 `json:"ages"`
	Source   string                   `json:"source"`

	Units    map[int]*UnitData
	Blds     map[int]*BuildingData
	Techs    map[int]*TechData
	Upgrades map[int]*UpgradeData
	CivByKey map[string]*CivData
}

var GD *GameData

func loadGameData() {
	GD = &GameData{}
	if err := json.Unmarshal(gamedataJSON, GD); err != nil {
		log.Fatalf("게임 데이터 읽기 실패: %v", err)
	}
	GD.Units = map[int]*UnitData{}
	for k, v := range GD.UnitsRaw {
		id, _ := strconv.Atoi(k)
		v.ID = id
		GD.Units[id] = v
	}
	GD.Blds = map[int]*BuildingData{}
	for k, v := range GD.BldRaw {
		id, _ := strconv.Atoi(k)
		v.ID = id
		GD.Blds[id] = v
	}
	GD.Techs = map[int]*TechData{}
	for k, v := range GD.TechsRaw {
		id, _ := strconv.Atoi(k)
		v.ID = id
		GD.Techs[id] = v
	}
	GD.Upgrades = map[int]*UpgradeData{}
	for k, v := range GD.UpgRaw {
		id, _ := strconv.Atoi(k)
		GD.Upgrades[id] = v
	}
	GD.CivByKey = map[string]*CivData{}
	for i, c := range GD.Civs {
		c.Index = i
		c.unitSet, c.techSet, c.bldSet = map[int]bool{}, map[int]bool{}, map[int]bool{}
		for _, u := range c.Units {
			c.unitSet[u] = true
		}
		// 고유 유닛 이름의 추정 매칭으로 원본 허용 목록을 넓히지 않는다.
		// 예: 촉 전차의 이름은 한국 전쟁 마차와 겹치지만 정예 829를 쓰지 않는다.
		for _, t := range c.Techs {
			c.techSet[t] = true
		}
		for _, b := range c.Buildings {
			c.bldSet[b] = true
		}
		GD.CivByKey[c.Key] = c
	}
	addSpecialUnits()
	addHerdUnits()
	addHwacha()
	addAncientUnits()
	addAncientCivs()
	addPasture()
	addUniques()
	addSiam()
	addRevisionUnits()
	addCampaignHeroes52()
	addAncientResearch52()
	fixUnitUpgrades55()
	addRevision57()
	addRevision58()
	addRevision60()
	configureHeritage()
	describeFieldEquipment()
	configurePublicResearch()
	addPublicCommanders()
	prepareAncientArms()
}

func civKeysSorted() []string {
	keys := make([]string, 0, len(GD.Civs))
	for _, c := range GD.Civs {
		keys = append(keys, c.Key)
	}
	sort.Strings(keys)
	return keys
}

// classMap은 [클래스, 값] 목록을 맵으로 바꾼다.
func classMap(list [][2]int) map[int]float64 {
	m := make(map[int]float64, len(list))
	for _, a := range list {
		m[a[0]] = float64(a[1])
	}
	return m
}
