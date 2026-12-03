package main

import (
	"encoding/json"
	"reflect"
	"testing"
)

func teamGame58(key string) *Game {
	g := buildGame572("england", 3)
	p := g.P[0]
	p.Civ.Key = "BonusProbe58" // 자기 문명의 기존 팀 효과와 검사 대상이 겹치지 않게 한다.
	g.P[1] = g.newPlayer(1, PlayerSetup{CivKey: key})
	g.P = append(g.P, g.newPlayer(2, PlayerSetup{CivKey: key}))
	for _, p := range g.P {
		p.Diplomacy = []int{0, 0, 0}
		p.AI = nil
	}
	g.refreshTeamUnits()
	return g
}

func teamSnapshot58(g *Game) string {
	p := g.P[0]
	u := map[int]interface{}{}
	for id, d := range GD.Units {
		u[id] = []interface{}{p.Stats(d), p.UnitCost(d), p.TrainTime(d, BBarracks), p.Civ.HasUnit(id)}
	}
	b := map[BKind]interface{}{}
	for k := BKind(0); k < NumBKinds; k++ {
		b[k] = []interface{}{buildingStats(p, k), p.BldCost(k), p.TrainTime(GD.Units[83], k)}
	}
	x, _ := json.Marshal([]interface{}{u, b, p.teamEco58, g.siamFishingTeam52(p), g.yamatoTeam57(0), fieldFood(p, BFarm)})
	return string(x)
}

func TestAllTeamBonuses58(t *testing.T) {
	for _, c := range GD.Civs {
		t.Run(c.Key, func(t *testing.T) {
			if _, ok := civBonuses58[c.Key]; !ok {
				t.Fatal("civilization missing explicit profile")
			}
			if len(c.Bonuses) == 0 || c.Team == "" {
				t.Fatal("missing popup description")
			}
			g := teamGame58(c.Key)
			p := g.P[0]
			base := teamSnapshot58(g)
			res := p.Res
			p.Diplomacy[1] = 1
			g.refreshTeamUnits()
			one := teamSnapshot58(g)
			if one == base {
				t.Fatal("team bonus has no observable effect")
			}
			p.Diplomacy[2] = 1
			g.refreshTeamUnits()
			if teamSnapshot58(g) != one {
				t.Fatal("duplicate civilization stacked")
			}
			for i := 0; i < 3; i++ {
				g.refreshTeamUnits()
			}
			if teamSnapshot58(g) != one || p.Res != res {
				t.Fatal("refresh duplicated bonus or starting resources")
			}
			g.P[1].Defeated, g.P[2].Defeated = true, true
			g.refreshTeamUnits()
			if teamSnapshot58(g) != base {
				t.Fatal("defeated ally still supplies bonus")
			}
			g.P[1].Defeated = false
			g.refreshTeamUnits()
			if teamSnapshot58(g) != one {
				t.Fatal("restored ally missing bonus")
			}
			p.Diplomacy[1], p.Diplomacy[2] = 0, 0
			g.refreshTeamUnits()
			if teamSnapshot58(g) != base {
				t.Fatal("ended alliance retained bonus")
			}
		})
	}
}

func TestTeamConsumers58(t *testing.T) {
	// 실제 연구·건설·자원 생성 경로까지 검사한다.
	g := teamGame58("portugal")
	p := g.P[0]
	p.Diplomacy[1] = 1
	g.refreshTeamUnits()
	b := g.PlaceBuilding(0, BMill, 25, 25, true)
	if !g.CmdResearch(p, b, TechOpt{ID: 14}) {
		t.Fatal("farm research command failed")
	}
	dt := techTime(p, 14) * .4
	g.updateBuilding(b, dt)
	near57(t, b.BQueue[0].Prog, .5)
	g = teamGame58("mexica")
	p = g.P[0]
	p.Diplomacy[1] = 1
	g.refreshTeamUnits()
	b = g.PlaceBuilding(0, BMonastery, 25, 25, true)
	b.Garrison = []int{-1}
	before := p.Res[RGold]
	g.updateBuilding(b, 60)
	near57(t, p.Res[RGold]-before, 39.9)
	g = teamGame58("norse")
	p = g.P[0]
	beforeCost := p.BldCost(BDock).W
	p.Diplomacy[1] = 1
	g.refreshTeamUnits()
	near57(t, p.BldCost(BDock).W, 128)
	if beforeCost != 150 {
		t.Fatal("unexpected dock baseline")
	}
	g = teamGame58("zhongyuan")
	p = g.P[0]
	food := fieldFood(p, BFarm)
	p.Diplomacy[1] = 1
	g.refreshTeamUnits()
	near57(t, fieldFood(p, BFarm)-food, 50)
	g = teamGame58("tawantin")
	p = g.P[0]
	v := g.SpawnUnit(0, 83, 30, 30)
	carry := ancientCarry52(p, v)
	p.Diplomacy[1] = 1
	g.refreshTeamUnits()
	near57(t, ancientCarry52(p, v)-carry, 1)
}

func TestTeamSaveNoStack58(t *testing.T) {
	g := buildGame572("yinshang", 3)
	b := g.PlaceBuilding(0, BHouse, 30, 30, true)
	v := g.SpawnUnit(0, 83, 29, 30)
	v.HP = v.St.HP * .4
	b.HP = b.St.HP * .6
	ids := []int{v.ID, b.ID}
	hp := []float64{v.HP, b.HP}
	maxHP := []float64{v.St.HP, b.St.HP}
	res := g.P[0].Res
	for round := 0; round < 3; round++ {
		file, err := SaveGameTo(g)
		if err != nil {
			t.Fatal(err)
		}
		g, err = LoadGameFrom(file)
		DeleteSave(file)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(res, g.P[0].Res) {
			t.Fatal("save load repeated starting resources")
		}
		for i, id := range ids {
			near57(t, g.E(id).HP, hp[i])
			near57(t, g.E(id).St.HP, maxHP[i])
		}
	}
}

func TestNewCivDefaultBonuses58(t *testing.T) {
	c := *GD.Civs[0]
	c.Key = "NewCivilization58"
	describeCiv58(&c)
	b := bonusProfile58(&c)
	p := newTeamPlayer58()
	b.PersonalAdd(p)
	near57(t, p.Eco.Gather[RWood], 1.05)
	near57(t, p.Stats(GD.Units[74]).HP, GD.Units[74].HP*1.05)
	b.ApplyTeam(p)
	near57(t, p.Eco.TrainSpeed[BBarracks], 1.05)
	if len(c.Bonuses) != 2 || c.Team == "" {
		t.Fatal("new civilization lacks descriptions")
	}
}
