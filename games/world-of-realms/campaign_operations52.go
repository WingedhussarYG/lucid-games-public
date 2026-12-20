package main

import "strings"

func CutSupply(fac string) ScnAct { return ScnAct{Kind: "cutsupply", Args: []string{fac}} }
func fieldPlan(s *Scn, hero string) *Scn {
	return s.Sz(160).Age(2).Me("both", "villager:8 pike:6 xbow:6 scout:3", "0.22,0.72").Res(900, 1000, 700, 450).Hero(hero, "knight")
}
func operationTips(s *Scn) *Scn {
	return s.Tip("주민을 늘리고 식량·목재 생산부터 확보하세요. 영웅은 전선 뒤에서 보존하고 부상자는 수도사로 치료합니다.", "보이는 목표를 순서대로 수행하세요. 선택 목표로 적의 보급을 끊으면 이후 증원 공세가 멈춥니다.")
}

// 옛 캠페인의 숫자 인덱스는 저장 호환성을 위해 바꾸지 않는다.
// 대륙 목록만 연대순으로 그리며 새 캠페인은 끝에 추가한다.
func historicalExpansion52() []Camp {
	return []Camp{baybars52(), songWar52(), tran52(), goryeo52(), yuefei52(), naresuan52()}
}

func reviewCampaignOperations52() {
	reviewCampaignRange52(0, campData)
}

func reviewCampaignRange52(first int, camps []Camp) {
	for i := range camps {
		ci, c := first+i, &camps[i]
		for _, s := range c.Ms {
			// 시설 파괴가 실제 증원 차단으로 이어지도록 기존 목표와 사건을 연결한다.
			seen := map[string]bool{}
			for _, o := range s.Objs {
				if o.Kind != "destroy" || len(o.Args) < 2 {
					continue
				}
				if !strings.Contains(o.Args[1], "barracks") && !strings.Contains(o.Args[1], "siege") && !strings.Contains(o.Args[1], "market") && !strings.Contains(o.Args[1], "dock") {
					continue
				}
				for _, ev := range s.Evs {
					for _, a := range ev.Acts {
						if a.Kind == "wave" && arg(a.Args, 0) == o.Args[0] {
							seen[o.ID] = true
						}
					}
				}
				if seen[o.ID] {
					s.On(o.ID, CutSupply(o.Args[0]))
				}
			}
			if ci >= 78 {
				if len(s.Guide) < 2 {
					s.Tip("부상한 영웅을 치료하고 주민의 생산을 유지하세요. 목표 순서와 선택 목표의 보상을 확인하면 전력을 집중할 곳을 정할 수 있습니다.")
				}
				continue
			}
			required, optional := 0, 0
			for _, o := range s.Objs {
				if o.Optional {
					optional++
				} else {
					required++
				}
			}
			// 단일 섬멸전에는 정면 공격 외에 적의 경제/공성 시설을 먼저 노리는 선택지를 만든다.
			if required <= 2 && optional < 2 {
				for _, f := range s.Facs {
					if f.Stance != 0 || (f.Base != "city" && f.Base != "town" && f.Base != "fortress" && f.Base != "camp") {
						continue
					}
					kind := "market"
					if f.Base == "fortress" || f.Base == "camp" {
						kind = "siege"
					}
					s.Opt("supply52", f.Name+"의 보급 시설을 파괴해 증원 차단", "destroy", f.Name, kind).
						On("supply52", CutSupply(f.Name), Gift(250, 250, 150, 0), Reinforce("pike:4 xbow:4", s.AtS)).
						Tip("적 보급 시설을 먼저 파괴하면 해당 진영의 추가 증원이 끊기고 보급 자원과 병력 8기를 얻습니다. 정면 공격과 보급로 우회를 비교하세요.")
					break
				}
			}
			// 생산이 필수인 목표에 경제 수단이 없는 군대 시작을 보정한다.
			needsEco := false
			for _, o := range s.Objs {
				if !o.Optional && (o.Kind == "build" || o.Kind == "gather" || o.Kind == "age" || o.Kind == "wonder") {
					needsEco = true
				}
			}
			if s.Start == "army" && needsEco && !strings.Contains(s.UnitsS, "villager:") {
				s.UnitsS += " villager:6"
				if s.HasRes {
					s.ResV[0] += 400
					s.ResV[1] += 600
					s.ResV[3] += 200
				}
				s.Tip("이 임무에는 경제 목표가 있어 주민 6명이 함께 출발합니다. 안전한 곳에 중심 회당을 세워 자원 수급을 이어 가세요.")
			}
		}
	}
}

func (g *Game) migrateCampaign52() {
	m := g.S.Campaign
	if m == nil {
		return
	}
	for _, e := range g.Ents {
		if e.Dead {
			continue
		}
		if e.T == EUnit {
			for _, d := range campaignHeroes52 {
				if e.Label == d.Name && e.U.ID != d.ID {
					ratio := e.HP / e.St.HP
					e.U = GD.Units[d.ID]
					e.St = entStats(g.P[e.Owner], e)
					e.HP = ratio * e.St.HP
				}
			}
		}
		if e.T == EBuilding && e.BK == BTownCenter && e.Owner > 0 && e.Owner <= len(m.facs) {
			e.Label = m.facs[e.Owner-1].Name + " 중심 회당"
		}
	}
	if m.Campaign != "잔 다르크" || m.MI != 1 || len(m.Obj) == 0 || !m.Obj[0].Done || g.Flags["joined:오를레앙"] {
		return
	}
	m.run(g, []ScnAct{Join("오를레앙"), Gift(600, 700, 400, 200)})
	tc := g.townCenter(g.Human)
	if tc == nil {
		return
	}
	villagers := 0
	for _, e := range g.Ents {
		if !e.Dead && e.Owner == g.Human && e.IsVillager() {
			villagers++
		}
	}
	for ; villagers < 12; villagers++ {
		g.SpawnUnit(g.Human, 83, tc.CX()+3, tc.CY()+3)
	}
}
