package main

import (
	"fmt"
	"math"
)

// Operations in the Levant and on the Mongol march. Route decisions use
// the units on the field, including on resume. Elapsed time by itself never
// triggers the two opposing charges at Arsuf.
func configureLevant(ci, ch int, s *Scn) {
	drop := func(trigger, arg0 string) {
		keep := s.Evs[:0]
		for _, e := range s.Evs {
			if e.Trig != trigger || arg(e.Args, 0) != arg0 {
				keep = append(keep, e)
			}
		}
		s.Evs = keep
	}
	task := func(i int, desc string) {
		a := s.Objs[i-1]
		a.Text = desc
		a.Kind = "event"
		a.Args = nil
	}
	brief := func(line string, guides ...string) { s.Brief[1] = line; s.Guide = guides }
	switch ci*100 + ch {
	case 2103:
		s.Objs[0].Args[2] = "7"
		task(2, "공병으로 성문을 열거나 군량을 들인 뒤 성 제압")
		brief("피루즈의 탑으로 보에몽을 보내라. 좁은 통로로 먼저 들일 짐이 역포위의 운명을 가른다.",
			"공병을 보내면 곧바로 성을 넘겨받지만 식량 350을 운송비로 씁니다. 역포위 때 식량 300을 내야 구원 기병이 옵니다.",
			"군량을 먼저 들이면 식량 600과 충차를 받습니다. 충차로 성을 부수고 케르보가의 진지를 무너뜨리세요.")
		s.Opt("citadel", "군량을 들인 뒤 성 무력화", "destroy", "안티오크", "castle").Then("o1")
	case 2104:
		drop("obj", "o1")
		s.Objs[0].Text = "제노바 선장과 목재 조달 협의"
		s.Obj("timber", "배를 해체하거나 내륙의 목재 확보", "event").Then("o1")
		s.Objs[1].After = "timber"
		brief("제노바 선장을 만나 재목을 구하고 충차 세 대를 갖춘 뒤 예루살렘의 성을 함락하라.",
			"선체를 해체하면 목재 1500을 즉시 받지만 부상자 후송은 한 명으로 줄어듭니다.",
			"배를 남기면 내륙의 목재 야적장에 3명을 12초간 보내세요. 해안에서 45초마다 최대 6명을 치료할 수 있습니다.")
	case 2202:
		brief("가자 기사단과 합류할 때를 정하라. 포위망을 뚫고 몽기사르의 본진을 공격하라.",
			"포위대를 돌파하기 전 보두앵이 가자에 닿으면 기사단의 충차가 즉시 합류합니다.",
			"먼저 돌파하면 나중에 합류한 기사단이 보급대를 기습합니다. 적 기병이 느려지고 비축 식량을 얻습니다.")
	case 2206:
		s.Tip("다음 공성전에서 피란민들이 성벽을 고칩니다. 늘어난 식구들을 먹일 곡식도 필요합니다.")
	case 2207:
		s.Obj("families", "방어 후 가족들의 안전 통행 교섭", "event").Then("o1")
		s.Tip("앞 장에서 피란민을 구했다면 수리공 6명이 합류합니다. 1분마다 식량 30을 배급하세요. 성벽과 식량 사정에 따라 협상 조건이 달라집니다.")
	case 2303:
		task(1, "베렝가리아의 배 구조 또는 리마솔 상륙")
		task(2, "이사키오스를 무장 해제하고 리마솔에 인계")
		brief("난파선의 선원을 구하거나 리마솔에 먼저 상륙하라. 이사키오스는 반드시 생포해야 한다.",
			"남서쪽 동맹선에 아군 선박이 닿으면 몸값 협상이 열립니다. 동쪽 리마솔 근처에 지상군 3명이 먼저 도착하면 교두보를 차지합니다.",
			"협상하거나 호위병 3명으로 7칸 안에 접근해 이사키오스를 무장 해제하세요. 리마솔로 호송해 인계하면 승리합니다. 이사키오스가 죽으면 실패합니다.")
	case 2304:
		s.Objs[0].Text = "탑 3기 파괴 또는 수비대와 휴전"
		s.Objs[1].Text = "성 함락 또는 외곽 보급로를 열어 항복 받기"
		brief("성벽 앞에서 휴전을 맺고 후방의 보급로를 지켜라. 시간을 끌면 구원군이 들이닥친다.",
			"리처드가 회담 자리에 나가면 탑의 공격이 멎습니다. 구원군 방면의 보급로에 아군 5명을 남겨 25초간 버티면 성을 보전할 수 있습니다.",
			"휴전을 거부하면 탑 3기와 성을 무너뜨려야 합니다. 후방에서 살라딘의 구원군이 공격합니다.")
	case 2305:
		drop("time", "300")
		drop("time", "3")
		s.Heroes[2].Protect = true
		task(1, "나팔을 불어 후위 기사단에 돌격 신호 보내기")
		task(2, "리처드와 수레, 후위 기사단장과 병사 넷이 야파에 함께 도착")
		brief("가르니에가 고립되기 전에 신호를 보내라. 후위가 수레와 다시 합류해야 야파에 도착할 수 있다.",
			"돌격을 직접 명령하세요. 신호를 미루면 간격이 벌어질 때 후위가 포위됩니다. 수레가 야파에서 멀 때 신호를 보내면 적이 종대 중앙을 찌릅니다.",
			"야파 12칸 안에 리처드와 수레, 가르니에, 일반 병사 넷을 동시에 집결시키세요. 살라딘의 진지를 공격할 필요는 없습니다.")
	case 2401:
		s.Tip("소형선 세 척을 나눠 쓰세요. 부상자를 옮기면 반격 때 복귀합니다. 화약을 옮기면 성벽 포대가 5분간 추가로 가동됩니다.")
	case 2403:
		s.UnitsS += " transport:2"
		s.Tip("북쪽 좌익 선착장을 먼저 격파하면 우회 함대를 막습니다. 중앙에 먼저 접근하면 오스만 함선이 수송선 양쪽을 노립니다.")
	case 2504:
		s.Tip("주민 한 명이 수레보다 먼저 니코메디아 성문에 닿으면 수레는 성밖 14칸 지점에서 인계할 수 있습니다.")
	case 2505:
		s.Tip("공방전 동안 세 번, 목재 200을 성벽 보수나 대피선 수선에 쓸 수 있습니다. 주민과 문서의 피란 결과가 후일담에 남습니다.")
	case 2603:
		task(2, "남쪽 샘으로 향하는 기를 생포해 본진으로 호송")
		task(3, "북쪽으로 갈라진 르노의 무장 해제")
		s.Obj("terms", "식수를 누구에게 먼저 줄지 결정", "event").Then("o1")
		drop("obj", "o1")
		brief("우물 초소를 무너뜨려 두 지휘관의 길을 갈라놓아라. 기와 르노를 생포하고 왕을 본진까지 호송하라.",
			"기사들이 갈라지면 각 지휘관에게 병사 3명을 7칸 안으로 접근시켜 무장을 해제합니다. 둘 중 한 명이라도 전사하면 실패합니다.",
			"물부터 건네면 포로 호송이 빨라지고 예루살렘의 신뢰를 얻습니다. 아군에게 먼저 나누면 기병의 체력이 회복됩니다.")
		s.Ending = "살라딘은 기에게 얼음물을 건넸다. 포로가 된 왕은 이듬해 풀려났다."
	case 2604:
		task(1, "북벽 돌파, 탑 파괴 또는 군량로 봉쇄로 회담 열기")
		drop("obj", "o1")
		s.Obj("council", "시민 통행로를 지키며 두 지휘관과 양측 사절을 회담장에 모으기", "event").Then("o1").
			Obj("return", "휴전을 유지하며 양측 사절을 각 진영에 귀환시키기", "event").Then("council").
			Opt("towers", "협상 압박을 위해 방어탑 한 곳 파괴", "destroy", "예루살렘", "tower", "1")
		brief("발리앙과 살라딘이 직접 만날 수 있도록 길을 열어라. 성묘 성당을 지키고 교섭을 마친 사절을 양측에 돌려보내라.",
			"북쪽 성벽 한 곳이나 탑 한 기를 부수거나, 동쪽 군량로에 5명을 40초간 배치하세요. 봉쇄 중에는 구원군이 옵니다. 강습하면 회담이 길어집니다.",
			"휴전 후 살라딘과 발리앙, 두 사절을 회담장에 모으세요. 시민 통행로에도 경비병을 남기세요. 주민 피해가 클수록 더 많은 병력이 필요합니다.",
			"통행로 경비를 유지하면서 사절들을 양측으로 돌려보내세요. 포격을 재개하면 회담이 중단되고 통행로가 바뀝니다. 성당 파괴나 지휘관 및 사절 사망은 패배입니다.")
	case 2605:
		drop("time", "300")
		s.Map = "levant"
		s.Sz(220)
		s.AtS = "0.36,0.5"
		s.Facs[0].At = "0.23,0.42"
		s.Facs[1].At = "0.23,0.36"
		s.Facs[1].Passive = -1
		s.Facs[0].NoAI = true
		s.Facs[1].NoAI = true
		task(1, "구호 기사단을 본대에서 24칸 이상 떼어 놓기")
		s.Objs[1].Kind = "event"
		s.Objs[1].Args = nil
		s.Objs[1].Text = "철수 시 군사 15기 이상 보존"
		s.Obj("withdraw", "살라딘과 기마궁수 8기 이상을 동쪽으로 철수", "event").Then("o1")
		drop("obj", "o1")
		brief("기마궁수로 후위를 유인하라. 기사단이 본대와 멀어지면 반격을 피하여 동쪽으로 철수하라.",
			"구호 기사단에 16칸 안으로 접근해 동쪽으로 유인하세요. 리처드의 본대와 거리가 벌어지면 기사단이 돌격합니다. 수레를 부술 필요는 없습니다.",
			"적 본대에 너무 깊이 들어가면 퇴로에 매복병이 붙습니다. 살라딘과 기마궁수 8기 이상을 철수 지점 12칸 안에 모으세요.")
		s.Ending = "기사단이 대열을 벗어났다. 기마궁수들은 추격을 떨쳐 내고 살라딘의 군기로 모여들었다."
	case 2705:
		s.Tip("수비대가 달아날 때 북서쪽으로 추격하면 성벽의 궁수들이 빠져나옵니다. 문으로 직행하면 추가 충차를 얻습니다.")
	case 2707:
		drop("obj", "o1")
		s.Obj("turn", "추격 선봉을 고립시키거나 수부타이와 협공", "event").Then("o1")
		for _, a := range s.Objs[1:3] {
			a.After = "turn"
		}
		brief("제베를 동쪽 여울로 보내 추격대를 떼어 놓아라. 두 부대가 함께 왔다면 수부타이와 협공하라.",
			"여울 도착 때 루스와 쿠만 선봉의 간격이 18칸 이상이면 앞선 부대를 고립시키고 본대가 즉시 합류합니다.",
			"간격이 좁으면 수부타이는 여울을 지키고 제베는 남쪽 측면에 도착해야 합니다. 이후 두 진지의 막사를 무너뜨리세요.")
	case 2708:
		drop("time", "840")
		drop("time", "960")
		s.Facs[2].Units = "scout:1"
		s.Facs[2].NoAI = true
		s.Guide[1] = "두 전령이 서로 다른 길로 북서쪽까지 달립니다. 길목을 지켜 붙잡을 때마다 보헤미아군의 도착이 2분씩 늦어집니다."
	case 2709:
		s.Tip("다리 앞에 투석기 2대를 모으면 포격 지원을 받습니다. 남쪽 여울을 먼저 정찰하면 기병이 수레 진지를 교란하고 다리의 방비가 약해집니다.")
	}
}

func tickLevant(o *operation) {
	switch o.ci {
	case 21, 22:
		levRoads(o)
	case 23:
		levRichard(o)
	case 24, 25:
		levMediterranean(o)
	case 26:
		switch o.ch {
		case 3:
			levHattin(o)
		case 4:
			levJerusalem(o)
		case 5:
			levArsuf(o)
		}
	case 27:
		levSteppe(o)
	}
}

// Store an ending on this playthrough only, never on campData.
func levEnding(o *operation, text string) { s := *o.m.scn; s.Ending = text; o.m.scn = &s }
func levNear(e *Ent, p fpt, r float64) bool {
	return e != nil && e.Alive() && e.In == 0 && math.Hypot(e.CX()-p.X, e.CY()-p.Y) <= r
}
func levForces(o *operation, owner int, at string, r float64, filter func(*Ent) bool) int {
	p := o.at(at)
	return o.g.count(owner, func(e *Ent) bool { return e.T == EUnit && levNear(e, p, r) && filter(e) })
}
func levTroop(e *Ent) bool { return e.IsMilitary() && !e.IsShip() && !e.Hero }
func levOrder(o *operation, pid int, p fpt, limit int, filter func(*Ent) bool) {
	for _, e := range o.g.Ents {
		if e.Alive() && e.Owner == pid && e.T == EUnit && e.In == 0 && filter(e) {
			o.g.CmdMove(e, p.X, p.Y)
			limit--
			if limit == 0 {
				return
			}
		}
	}
}
func levHeal(o *operation, at string, n int) int {
	x := 0
	p := o.at(at)
	for _, e := range o.g.Ents {
		if e.Owner == o.g.Human && e.Alive() && e.T == EUnit && !e.IsShip() && e.HP < e.St.HP && levNear(e, p, 14) {
			e.HP = e.St.HP
			x++
			if x == n {
				break
			}
		}
	}
	return x
}
func levRoads(o *operation) {
	v, g := o.v, o.g
	p := g.P[g.Human]
	switch o.ci*100 + o.ch {
	case 2103:
		if !o.done("o1") {
			o.mark("tower", "0.37,0.1", "피루즈의 탑")
			return
		}
		if v["cargo"] == 0 {
			a := o.choice("cargo", "줄사다리로 무엇을 먼저 올릴까?", "공병과 밧줄", "군량과 충차 부품")
			if a == 0 {
				return
			}
			v["cargo"] = float64(a)
			if a == 1 {
				p.Res[0] = math.Max(0, p.Res[0]-350)
				o.act(Join("안티오크"))
				o.complete("o2")
			} else {
				o.act(Gift(600, 0, 0, 0), Reinforce("ram:2", "0.36,0.11"))
			}
		}
		if o.done("citadel") && !o.done("o2") {
			o.complete("o2")
		}
		if o.done("o2") && o.once("surrounded") {
			if p.Res[0] >= 300 {
				p.Res[0] -= 300
				o.act(Reinforce("knight:6", "0.36,0.11"))
				o.say("군량을 받은 기사 여섯이 역포위에 맞섭니다.")
			} else {
				o.say("말을 먹일 곡식이 부족합니다. 구원 기병이 오지 못합니다.")
			}
		}
	case 2104:
		if !o.done("o1") {
			o.mark("harbor", "제노바 선원", "제노바 선장")
			return
		}
		if v["ship"] == 0 {
			a := o.choice("ship", "공성 재목을 어디서 구할까?", "선체 해체", "내륙의 야적장")
			if a == 0 {
				return
			}
			v["ship"] = float64(a)
		}
		if !o.done("timber") {
			if v["ship"] == 2 {
				wood := classicalZone(o, "wood", "0.33,0.38", false)
				o.mark("wood", wood, "야적장 · 3명 12초")
				if !o.hold("wood", wood, 10, 3, 12) {
					return
				}
			}
			o.act(Gift(0, 1500, 0, 0))
			o.complete("timber")
		}
		n := 1
		if v["ship"] == 2 {
			n = 6
		}
		o.mark("harbor", "제노바 선원", Tf("부상자 후송 · %d명", n))
		if o.t >= v["next"] && levHeal(o, "제노바 선원", n) > 0 {
			v["next"] = o.t + 45
			o.say("해안으로 후송한 부상병이 회복했습니다.")
		}
	case 2202:
		if o.done("o2") && o.once("order") {
			if !o.done("o1") {
				o.say("기사단이 공성 장비를 보냅니다.")
				o.act(Reinforce("ram:2", "0.21,0.76"))
			} else {
				o.act(CutSupply("살라딘의 본진"), Gift(400, 0, 0, 0))
				for _, e := range g.Ents {
					if e.Owner == o.m.facPID("살라딘의 본진") && levTroop(e) {
						e.ScenarioSlowUntil = o.t + 100
					}
				}
				o.say("보급대를 기습해 적 본대의 발을 묶었습니다.")
			}
		}
	case 2206:
		if o.once("safe") {
			o.remember("hattinFamilies", 6)
		}
	case 2207:
		if o.m.legacyLevant62 {
			return
		}
		hands := int(o.past("hattinFamilies"))
		if hands > 0 && o.once("builders") {
			o.act(Reinforce("villager:6", "0.48,0.6"))
			o.say("하틴의 피란민 여섯이 수리를 돕습니다. 매분 식량 30이 필요합니다.")
		}
		if hands > 0 && o.t <= 600 && o.t >= 60 && o.once("ration"+itoa(int(o.t/60))) {
			if p.Res[0] >= 30 {
				p.Res[0] -= 30
				v["fed"]++
			} else {
				o.say("배급이 끊겨 가족들이 뿔뿔이 흩어집니다.")
			}
		}
		if !o.done("o1") {
			return
		}
		groups := 4 + int(v["fed"])/2 + min(5, g.countKind(g.Human, BWall)/12)
		a := o.choice("release", Tf("성문이 열렸다. %d가족의 통행을 보장받았다.", groups), "먼저 가족들을 보낸다", "보석금으로 추가 석방")
		if a == 0 {
			return
		}
		if a == 2 {
			extra := min(6, int(p.Res[2]/50))
			groups += extra
			p.Res[2] -= float64(extra * 50)
		}
		levEnding(o, fmt.Sprintf("성묘 성당은 무사했다. %d가족이 헤어지지 않고 성문을 나섰다.", groups))
		o.complete("families")
	}
}

// Enemy kings can already be sheltering in a castle. Free the garrison
// slot before transferring control, even if an earlier siege left no exit tile.
func levRelease(g *Game, e *Ent) {
	if b := g.byID[e.In]; e.In != 0 && b != nil {
		if g.eject(b, e.ID) == 0 {
			for i, id := range b.Inside {
				if id == e.ID {
					b.Inside = append(b.Inside[:i], b.Inside[i+1:]...)
					break
				}
			}
			if x, y, ok := g.landNear(int(b.CX()), int(b.CY()), g.Map.W); ok {
				e.X, e.Y = float64(x)+.5, float64(y)+.5
			}
		}
	}
	e.In, e.Tgt = 0, 0
	e.King, e.Path, e.Ord = false, nil, OIdle
}

// A captured leader is still the same entity. Its owner and unit type change
// so that orders, selection, saving and death all refer to the actual captive.
func levDisarm(o *operation, e *Ent) {
	levRelease(o.g, e)
	e.ScenarioOrigin = e.Owner
	e.U = GD.Units[unitKeys["king"]]
	e.King = false
	o.g.convertOwner(e, o.g.Human)
	e.HP = e.St.HP
	e.Tgt = 0
	o.g.refreshTeamUnits()
	o.say(e.Label + " 무장 해제. 이제 직접 호송할 수 있습니다.")
}

func levRichard(o *operation) {
	g, v := o.g, o.v
	switch o.ch {
	case 3:
		const isaac = "이사키오스 콤네노스"
		e := g.byLabel(isaac)
		if e == nil {
			o.m.lose(g, "이사키오스가 죽어 인질을 교환할 수 없습니다.")
			return
		}
		port := "리마솔"
		if !o.done("o1") {
			ship := classicalZone(o, "beren", "베렝가리아의 배", true)
			o.mark("rescue", ship, "난파선 구조")
			o.mark("shore", port, "상륙군 3명")
			if levForces(o, g.Human, ship, 9, (*Ent).IsShip) > 0 {
				v["rescue"] = 1
				o.say("베렝가리아가 살아남은 선원들의 몸값을 제안합니다.")
				o.complete("o1")
			} else if levForces(o, g.Human, port, 20, levTroop) >= 3 {
				o.act(MakeAlly(port), Reinforce("knight:4 xbow:4", o.m.facs[1].At))
				o.complete("o1")
			} else {
				return
			}
		}
		if e.Owner != g.Human {
			o.mark("isaac", isaac, "생포 대상")
			if v["rescue"] == 1 {
				p := g.P[g.Human]
				a := o.choice("ransom", "섬의 영주에게 몸값을 제안할까?", "금 200에 교섭", "호위병을 보낸다")
				if a == 1 && p.Res[2] >= 200 {
					p.Res[2] -= 200
					o.act(MakeAlly(port), MakeAlly("이사키오스의 군대"))
					levDisarm(o, e)
				} else if a == 1 {
					o.status("금 200을 모으거나 호위병 3명으로 직접 생포")
				}
			}
			if e.Owner != g.Human && levForces(o, g.Human, isaac, 7, levTroop) >= 3 {
				levDisarm(o, e)
			}
		}
		if e.Owner == g.Human {
			o.mark("deliver", port, "포로 인계")
			if levNear(e, o.at(port), 10) {
				o.complete("o2")
			}
		}
	case 4:
		parley := classicalZone(o, "parley", "0.36,0.31", false)
		road := classicalZone(o, "road", "0.49,0.19", false)
		if v["truce"] == 0 && !o.done("o2") {
			o.mark("talk", parley, "리처드의 회담")
			if levNear(g.byLabel("리처드"), o.at(parley), 7) {
				a := o.choice("truce", "수비대장 카라쿠시가 성벽 위에 섰다.", "휴전을 맺는다", "공성을 계속한다")
				if a == 0 {
					return
				}
				v["truce"] = float64(a)
				if a == 1 {
					g.setStance(g.Human, o.m.facPID("아크레"), 2)
					g.refreshTeamUnits()
					o.complete("o1")
					o.say("성벽의 활시위가 풀렸다. 동쪽 길을 확보하라.")
				}
			}
		}
		if v["truce"] == 1 {
			o.mark("outer", road, "보급로 · 5명 25초")
			if o.hold("outer", road, 9, 5, 25) {
				o.complete("o2")
			}
		}
	case 5:
		king, cart, guard := g.byLabel("리처드"), g.byLabel("보급 수레"), g.byLabel("구호 기사단장 가르니에")
		if king == nil || cart == nil || guard == nil {
			return
		}
		jaffa := o.at("야파")
		gap := math.Hypot(cart.X-guard.X, cart.Y-guard.Y)
		o.mark("jaffa", "야파", "동시 집결")
		o.mark("rear", guard.Label, "가르니에")
		o.mark("cart", cart.Label, "보급 수레")
		soldiers := levForces(o, g.Human, "야파", 12, levTroop)
		o.status(Tf("후위 간격 %.0f칸 · 야파 병력 %d/4", gap, soldiers))
		if g.count(g.Human, levTroop) < 4 && v["signal"] != 0 {
			o.m.lose(g, "집결할 호위병이 남지 않았습니다.")
			return
		}
		if !o.done("o1") {
			if gap > 13 && o.once("isolated") {
				o.act(Wave("살라딘의 군대", "camel:3 mountedbow:4", classicalPos(g, guard.X+6, guard.Y)))
				o.say("가르니에가 고립됐다! 후위로 창병을 보내라!")
			}
			// Deferring a signal is reversible. Waiting never counts as sounding it.
			if o.t >= v["retry"] {
				a := o.choice("horn"+itoa(int(v["round"])), "수레가 전진한다. 나팔을 울릴까?", "돌격 나팔", "10초 더 기다린다")
				if a == 2 {
					v["retry"] = o.t + 10
					v["round"]++
				}
				if a == 1 {
					v["signal"] = 1
					o.act(Reinforce("knight:6", classicalPos(g, guard.X, guard.Y)))
					if !levNear(cart, jaffa, 19) {
						o.say("후위의 돌격으로 중앙이 비었다! 수레를 엄호하라!")
						o.act(Wave("살라딘의 군대", "mountedbow:5 camel:2", classicalPos(g, cart.X+6, cart.Y)))
					}
					o.complete("o1")
				}
			}
		}
		if o.done("o1") && levNear(king, jaffa, 12) && levNear(cart, jaffa, 12) && levNear(guard, jaffa, 12) && soldiers >= 4 {
			o.complete("o2")
		}
	}
}

func levMediterranean(o *operation) {
	g, v := o.g, o.v
	switch o.ci*100 + o.ch {
	case 2401:
		// Each crossing has six berths. Unused berths bring reserves on the
		// return voyage when relief arrives.
		round := int(v["crossings"])
		if round < 3 && o.t >= float64(60+round*300) && o.t < 1080 {
			a := o.choice("boat"+itoa(round), Tf("소형선 %d호의 적재 공간을 어디에 쓸까?", round+1), "부상자 후송", "포대에 화약 전달")
			if a != 0 {
				v["crossings"]++
				if a == 1 {
					n := 0
					for _, e := range g.Ents {
						if e.Alive() && e.Owner == g.Human && e.In == 0 && levTroop(e) && e.HP < e.St.HP {
							e.HP = e.St.HP
							n++
							if n >= 6 {
								break
							}
						}
					}
					v["relief"] += float64(6 - n)
					o.say(Tf("부상자 %d명 치료. 빈 자리에는 예비병이 탑니다.", n))
				} else {
					v["powderUntil"] = math.Max(o.t, v["powderUntil"]) + 300
					if o.once("battery") {
						o.unit("siegegun", "home", "성 엘모 포대")
					}
				}
			}
		}
		if e := g.byLabel("성 엘모 포대"); e != nil {
			o.status(Tf("남은 화약 %.0f초", math.Max(0, v["powderUntil"]-o.t)))
			if o.t >= v["powderUntil"] {
				e.Cool = 3
			}
		}
		if o.t >= 1080 && v["relief"] > 0 && o.once("relief") {
			o.act(Reinforce("guardsword:"+itoa(int(v["relief"])), "0.4,0.5"))
		}
	case 2403:
		if o.once("warn") {
			o.say("중앙으로 직행하면 좌익 함대가 수송선을 포위합니다.")
		}
		if o.done("o2") {
			if o.once("closed") {
				o.say("좌익의 우회 항로가 막혔습니다.")
			}
			return
		}
		if v["trap"] == 0 && levForces(o, g.Human, "알리 파샤의 중앙 함대", 40, (*Ent).IsShip) > 0 {
			v["trap"] = 1
			for _, e := range g.Ents {
				if e.Owner == g.Human && e.Alive() && e.IsShip() && e.U.ID == unitKeys["transport"] {
					for _, dx := range []float64{-9, 9} {
						for _, ship := range g.spawnGroup(o.m.facPID("울루치 알리의 좌익 함대"), unitKeys["sailoar"], 2, int(e.X+dx), int(e.Y)) {
							g.CmdAttack(ship, e)
						}
					}
					o.say("오스만 함대가 수송선의 퇴로를 막았습니다!")
					break
				}
			}
		}
	case 2504:
		gate := o.at("니코메디아")
		cart := g.byLabel("피란민 수레")
		if v["open"] == 0 && levForces(o, g.Human, "니코메디아", 8, (*Ent).IsVillager) > 0 && !levNear(cart, gate, 8) {
			v["open"] = 1
			o.say("주민이 성문을 열었습니다. 성밖에서 수레를 인계하십시오.")
		}
		if v["open"] == 1 && levNear(cart, gate, 14) {
			o.complete("o1")
		}
	case 2505:
		round := int(v["wood"])
		if round < 3 && o.t >= float64(100+round*360) && o.t < 1200 {
			a := o.choice("wood"+itoa(round), "목재 200을 어디에 쓸까?", "성벽 보수", "대피선 수선")
			if a > 0 {
				p := g.P[g.Human]
				if p.Res[1] < 200 {
					o.status("다음 수선에 목재 200 필요")
				} else {
					p.Res[1] -= 200
					v["wood"]++
					if a == 1 {
						for _, e := range g.Ents {
							if e.Owner == g.Human && e.Alive() && e.T == EBuilding && (wallFam(e.BK) != 0 || e.BK == BTower) {
								e.HP = math.Min(e.St.HP, e.HP+600)
							}
						}
						o.act(Gift(0, 0, 0, 120))
					} else {
						v["people"] += math.Min(10, 2+float64(g.count(g.Human, (*Ent).IsVillager)))
						v["records"] += 1 + float64(g.countKind(g.Human, BMonastery))
					}
				}
			}
		}
		o.status(Tf("대피한 주민 %.0f명 · 반출 문서 %.0f권", v["people"], v["records"]))
		end := "성벽이 무너졌다. 도시의 마지막 기록도 불길 속에 사라졌다."
		if v["people"] > 0 {
			end = fmt.Sprintf("도시는 함락되었다. 주민 %.0f명과 문서 %.0f권을 실은 배가 해협을 빠져나갔다.", v["people"], v["records"])
		}
		if o.t >= 1198 {
			levEnding(o, end)
		}
	}
}

func levHattin(o *operation) {
	g, v := o.g, o.v
	king, lord := g.byLabel("기 드 뤼지냥"), g.byLabel("르노 드 샤티용")
	if king == nil || lord == nil {
		o.m.lose(g, "포로로 데려와야 할 지휘관을 잃었습니다.")
		return
	}
	if !o.done("o1") {
		o.mark("well", "우물 초소", "우물 초소")
		return
	}
	south := classicalZone(o, "south", "0.28,0.64", false)
	north := classicalZone(o, "north", "0.25,0.32", false)
	if o.once("split") {
		levRelease(g, king)
		levRelease(g, lord)
		s, n := o.at(south), o.at(north)
		g.CmdMove(king, s.X, s.Y)
		g.CmdMove(lord, n.X, n.Y)
		o.say("기와 르노가 서로 다른 샘을 찾아 흩어집니다.")
	}
	if !o.done("terms") {
		a := o.choice("water", "우물에서 채운 물을 누구에게 먼저 줄까?", "포로를 먼저 돌본다", "아군 기병에게 준다")
		if a != 0 {
			v["water"] = float64(a)
			if a == 1 {
				o.remember("mercy", 1)
			} else {
				o.remember("mercy", 0)
				levHeal(o, "우물 초소", 12)
				o.act(Reinforce("mountedbow:3", o.m.scn.AtS))
			}
			o.complete("terms")
		}
	}
	for i, e := range []*Ent{king, lord} {
		if e.Owner != g.Human {
			o.mark("cap"+itoa(i), e.Label, e.Label)
			if levForces(o, g.Human, e.Label, 7, levTroop) < 3 {
				continue
			}
			levDisarm(o, e)
		}
		if e.U.ID != kingUnitID {
			e.U = GD.Units[kingUnitID]
			e.St = entStats(g.P[g.Human], e)
		}
		if i == 1 {
			o.complete("o3")
			continue
		}
		if v["water"] != 1 {
			king.ScenarioSlowUntil = o.t + 1
		} else {
			king.ScenarioSlowUntil = 0
		}
		o.mark("camp", "home", "왕의 호송지")
		if levNear(king, o.at("home"), 9) {
			o.complete("o2")
		}
	}
}

// Count northern wall sections separately from other walls and track civilian
// casualties. A different target somewhere else must not count as a breach.
func levCity(o *operation) (north, civ, hp float64) {
	city := o.m.facPID("예루살렘")
	origin := o.m.facAt[city-1]
	for _, e := range o.g.Ents {
		if e.Owner != city || !e.Alive() {
			continue
		}
		if e.T == EBuilding {
			hp += e.HP
			if wallFam(e.BK) != 0 && e.CY() <= origin.Y-12 {
				north++
			}
			if e.BK == BHouse {
				civ++
			}
		} else if e.IsVillager() {
			civ++
		}
	}
	return
}
func levJerusalem(o *operation) {
	g, v := o.g, o.v
	city := o.m.facPID("예루살렘")
	king, balian := g.byLabel("살라딘"), g.byLabel("이벨린의 발리앙")
	if king == nil || balian == nil {
		o.m.lose(g, "협상할 지휘관이 쓰러졌습니다.")
		return
	}
	north, civ, hp := levCity(o)
	if o.once("census") {
		v["wall"], v["residents"] = north, civ
	}
	gate := classicalZone(o, "gate", "0.155,0.45", false)
	meeting := classicalZone(o, "tent", "0.305,0.39", false)
	road := classicalZone(o, "grain", "0.37,0.59", false)
	if !o.done("o1") {
		o.mark("gate", gate, "북벽 돌파")
		o.mark("stop", road, "봉쇄 · 5명 40초")
		assault := north < v["wall"] || o.done("towers")
		stop := o.hold("road", road, 9, 5, 40)
		if _, ok := v["hold:road"]; ok && o.once("relief") {
			o.say("군량로를 지켜라! 구원군이 남쪽에서 접근한다.")
			o.act(Wave("예루살렘", "knight:4 xbow:3", "0.4,0.65"))
		}
		if !stop && !assault {
			return
		}
		if !stop {
			v["assault"] = 1
		}
		o.complete("o1")
	}
	if v["resume"] > o.t {
		o.status(Tf("포격 재개 · 통행 중단 %.0f초", v["resume"]-o.t))
		return
	}
	if v["truce"] == 0 {
		g.setStance(g.Human, city, 2)
		g.refreshTeamUnits()
		v["truce"] = 1
		v["quiet"] = o.t + 6
		v["hp"] = hp
		if o.once("envoys") {
			// Balian emerges under safe conduct at the outer gate. Both delegations
			// are now under the player's control rather than AI pathfinding.
			levRelease(g, balian)
			balian.ScenarioOrigin = city
			g.convertOwner(balian, g.Human)
			balian.X, balian.Y = o.at(gate).X, o.at(gate).Y
			o.unit("tradecart", gate, "성안의 사절")
			o.unit("tradecart", "home", "술탄의 사절")
		}
		o.say("휴전. 발리앙과 살라딘, 두 사절을 회담장으로 인도하세요.")
	}
	cityCart, sultanCart := g.byLabel("성안의 사절"), g.byLabel("술탄의 사절")
	if cityCart == nil || sultanCart == nil {
		o.m.lose(g, "사절이 피살되어 교섭이 결렬되었습니다.")
		return
	}
	if !o.done("council") {
		attack := o.choice("shell"+itoa(int(v["breaches"])), "성벽을 향한 투석기를 어떻게 할까?", "휴전 유지", "포격 재개")
		if attack == 2 || (o.t >= v["quiet"] && hp+1 < v["hp"]) {
			g.setStance(g.Human, city, 0)
			g.refreshTeamUnits()
			v["truce"] = 0
			v["breaches"]++
			v["resume"] = o.t + 25
			delete(v, "start")
			if attack == 2 {
				o.act(Reinforce("stonecart:1", o.m.scn.AtS))
				for _, e := range g.Ents {
					if e.Owner == city && e.Alive() && e.T == EBuilding && wallFam(e.BK) != 0 {
						for _, gun := range g.Ents {
							if gun.Owner == g.Human && gun.Alive() && gun.T == EUnit && gun.U.ID == unitKeys["stonecart"] {
								g.CmdAttack(gun, e)
								break
							}
						}
						break
					}
				}
			}
			o.say("성벽에 포격! 회담이 멈추고 시민들의 통행로가 바뀌었습니다.")
			return
		}
	}
	v["hp"] = hp
	lane := classicalZone(o, "lane", "0.30,0.65", false)
	if int(v["breaches"])%2 != 0 {
		lane = classicalZone(o, "detour", "0.42,0.47", false)
	}
	need := 3 + min(4, max(0, int(v["residents"]-civ))) + min(2, int(v["breaches"]))
	guards := levForces(o, g.Human, lane, 10, levTroop)
	o.mark("lane", lane, Tf("통행로 경비 %d/%d", guards, need))
	if !o.done("council") {
		o.mark("meet", meeting, "회담장 · 지휘관과 사절")
		arrived := 0
		for _, e := range []*Ent{king, balian, cityCart, sultanCart} {
			if levNear(e, o.at(meeting), 10) {
				arrived++
			} else {
				o.mark(e.Label, e.Label, e.Label)
			}
		}
		if arrived < 4 || guards < need {
			delete(v, "start")
			o.status(Tf("회담장 %d/4 · 시민 통행로 경비 %d/%d", arrived, guards, need))
			return
		}
		if _, ok := v["start"]; !ok {
			v["start"] = o.t
		}
		duration := 20 + 20*v["assault"] - 8*o.past("mercy")
		if o.t-v["start"] < duration {
			o.status(Tf("협상 중 · %.0f초 더 통행 보장", duration-o.t+v["start"]))
			return
		}
		o.complete("council")
		o.say("발리앙이 항복 조건에 서명했습니다. 경비를 유지하며 양측 사절을 돌려보내세요.")
	}
	o.mark("gate", gate, "성안의 사절 귀환")
	o.mark("home", "home", "술탄의 사절 귀환")
	if guards >= need && levNear(cityCart, o.at(gate), 8) && levNear(sultanCart, o.at("home"), 8) {
		o.act(MakeAlly("예루살렘"))
		o.complete("return")
		levEnding(o, "두 사절이 무사히 귀환했다. 발리앙은 성문을 열었고 주민들은 보장받은 길로 떠났다.")
	}
}

// The rearguard pursues a real mounted archer. Only the distance from the
// marching column can start their charge. A deeply committed raid incurs a
// separate interdiction on the return route.
func levArsuf(o *operation) {
	g, v := o.g, o.v
	rear := o.m.facPID("구호 기사단 후위")
	retreat := classicalZone(o, "retreat", "0.54,0.5", false)
	mounted := func(e *Ent) bool { return e.T == EUnit && e.U.ID == unitKeys["mountedbow"] }
	if g.count(g.Human, mounted) < 8 {
		o.m.lose(g, "철수할 기마궁수가 여덟 명보다 적습니다.")
		return
	}
	center := o.at("십자군 행군 대열")
	if richard := g.byLabel("사자왕 리처드"); richard != nil {
		center = fpt{richard.X, richard.Y}
	}
	var back fpt
	var n int
	for _, e := range g.Ents {
		if e.Owner == rear && levTroop(e) && e.Alive() {
			back.X += e.X
			back.Y += e.Y
			n++
		}
	}
	if !o.done("o1") {
		if n == 0 {
			o.m.lose(g, "후위가 전멸해 유인 작전을 펼칠 수 없습니다.")
			return
		}
		back.X /= float64(n)
		back.Y /= float64(n)
		o.mark("rear", classicalPos(g, back.X, back.Y), "구호 기사단")
		o.mark("front", classicalPos(g, center.X, center.Y), "행군 본대")
		var bait *Ent
		best := math.MaxFloat64
		for _, e := range g.Ents {
			if e.Owner != g.Human || !e.Alive() || !mounted(e) || e.In != 0 {
				continue
			}
			if d := math.Hypot(e.X-back.X, e.Y-back.Y); d < best {
				bait = e
				best = d
			}
		}
		if best <= 16 {
			v["lure"] = 1
		}
		gap := math.Hypot(back.X-center.X, back.Y-center.Y)
		o.status(Tf("본대와 후위 간격 %.0f/24칸 · 유인 거리 %.0f칸", gap, best))
		if v["lure"] > 0 && bait != nil {
			if o.t >= v["chase"] {
				levOrder(o, rear, fpt{bait.X, bait.Y}, 12, levTroop)
				v["chase"] = o.t + 2
			}
			if gap >= 24 {
				o.complete("o1")
				o.act(Attack("구호 기사단 후위"))
				o.say("후위가 본대에서 떨어져 돌격합니다. 기마궁수를 빼내세요!")
			}
		}
	}
	if levForces(o, g.Human, classicalPos(g, center.X, center.Y), 10, mounted) >= 3 && o.once("pursuit") {
		o.act(Wave("십자군 행군 대열", "knight:5", "0.45,0.5"))
		o.say("본대 깊이 들어갔다! 퇴로에 기사들이 나타났다.")
	}
	if o.done("o1") {
		o.mark("out", retreat, "동쪽 철수지")
		k := levForces(o, g.Human, retreat, 12, mounted)
		o.status(Tf("철수한 기마궁수 %d/8", k))
		if k >= 8 && levNear(g.byLabel("살라딘"), o.at(retreat), 12) {
			if g.count(g.Human, func(e *Ent) bool { return e.IsMilitary() }) >= 15 {
				o.complete("o2")
			}
			o.complete("withdraw")
		}
	}

}

func levSteppe(o *operation) {
	g, v := o.g, o.v
	switch o.ch {
	case 5:
		if !o.done("o1") && o.t < 120 {
			return
		}
		retreat := classicalZone(o, "retreat", "0.38,0.53", false)
		if o.once("fled") {
			levOrder(o, o.m.facPID("투르크 수비대"), o.at(retreat), 10, levTroop)
			o.say("투르크 수비대가 북서쪽으로 물러납니다. 추격하거나 곧바로 성문을 치세요.")
		}
		if v["pursued"] != 0 {
			return
		}
		o.mark("retreat", retreat, "패잔병 추격")
		o.mark("gate", "부하라", "성문 직행")
		if o.count(retreat, 11) >= 3 {
			v["pursued"] = 1
			n := 0
			for _, e := range g.Ents {
				if e.Owner == o.m.facPID("부하라") && e.Alive() && e.T == EUnit && e.U.ID == unitKeys["archer"] {
					g.CmdMove(e, o.at(retreat).X, o.at(retreat).Y)
					n++
					if n == 5 {
						break
					}
				}
			}
			o.say("부하라의 궁수들이 패잔병을 엄호하러 나옵니다.")
		} else if o.count("부하라", 21) >= 3 {
			v["pursued"] = 2
			o.act(Reinforce("ram:2", "0.57,0.6"))
			o.say("성문으로 직행한 부대에 충차 두 대가 합류합니다.")
		}
	case 7:
		ford := "0.85,0.5"
		if !o.done("o1") {
			o.mark("ford", ford, "제베 · 여울")
			return
		}
		if o.done("turn") {
			return
		}
		if o.once("line") {
			var d [2]float64
			for i, name := range []string{"갈리치의 므스티슬라프", "쾨텐의 쿠만"} {
				pid := o.m.facPID(name)
				d[i] = 1e5
				point := o.at(ford)
				for _, e := range g.Ents {
					if e.Alive() && e.Owner == pid && e.IsMilitary() && e.In == 0 {
						d[i] = math.Min(d[i], math.Hypot(e.X-point.X, e.Y-point.Y))
					}
				}
			}
			lead, slow := "갈리치의 므스티슬라프", "쾨텐의 쿠만"
			if d[0] > d[1] {
				lead, slow = slow, lead
			}
			if math.Abs(d[0]-d[1]) >= 18 || d[0] >= 1e5 {
				v["split"] = 1
				o.act(CutSupply(slow), Attack(lead))
				for _, e := range g.Ents {
					if e.Owner == o.m.facPID(slow) && levTroop(e) {
						e.ScenarioSlowUntil = o.t + 100
					}
				}
				o.say("추격대가 벌어졌다. 후발대의 길을 끊고 선봉을 포위하라!")
			} else {
				o.say("추격대가 함께 온다. 수부타이는 여울을 지키고, 제베는 남쪽을 돌아라!")
				o.act(Reinforce("spear:6", "0.85,0.5"))
			}
		}
		if v["split"] == 0 {
			flank := classicalZone(o, "flank", "0.7,0.69", false)
			o.mark("ford", ford, "수부타이 · 여울")
			o.mark("flank", flank, "제베 · 측면")
			if !levNear(g.byLabel("수부타이"), o.at(ford), 12) || !levNear(g.byLabel("제베"), o.at(flank), 10) {
				return
			}
			o.act(Reinforce("uu:5 mountedbow:5", flank), Reinforce("uu:5 knight:5", ford))
		} else {
			o.act(Reinforce("uu:10 mountedbow:8 knight:6", ford))
		}
		o.complete("turn")
	case 8:
		// Dispatch riders use separate approach roads. Reaching the crossroads
		// ends that interception window, even if the rider falls later.
		for i, route := range []string{"0.45,0.14", "0.26,0.47"} {
			key := itoa(i)
			name := []string{"북로 전령", "서로 전령"}[i]
			if o.t < float64(120+180*i) || v["delivered"+key] > 0 {
				continue
			}
			origin := []string{"0.61,0.22", "0.50,0.56"}[i]
			if o.once("rider" + key) {
				p := o.at(origin)
				us := g.spawnGroup(o.m.facPID("보헤미아 원군"), unitKeys["scout"], 1, int(p.X), int(p.Y))
				if len(us) > 0 {
					us[0].Label = name
					o.say(name + "이 보헤미아를 향합니다.")
				}
			}
			rider := g.byLabel(name)
			if rider == nil || rider.Owner == g.Human || levForces(o, g.Human, name, 4, levTroop) >= 2 {
				if rider != nil && rider.Owner != g.Human {
					levDisarm(o, rider)
				}
				v["delivered"+key] = 1
				v["delay"] += 120
				o.say("전령을 붙잡아 보헤미아군이 2분 늦어집니다.")
				continue
			}
			dest := classicalZone(o, "road"+key, route, false)
			if levNear(rider, o.at(dest), 8) {
				v["passed"+key] = 1
			}
			if v["passed"+key] > 0 {
				dest = classicalZone(o, "bohemia", "0.08,0.1", false)
			}
			if levNear(rider, o.at(dest), 9) && v["passed"+key] > 0 {
				v["delivered"+key] = 1
				continue
			}
			if o.t >= v["order"+key] {
				g.CmdMove(rider, o.at(dest).X, o.at(dest).Y)
				v["order"+key] = o.t + 8
			}
			o.mark("rider"+key, name, name)
		}
		due := 960 + v["delay"] + v["waves"]*120
		if v["waves"] < 6 {
			o.status(Tf("보헤미아 원군 %.0f/6 · %.0f초 뒤 도착", v["waves"]+1, math.Max(0, due-o.t)))
			if o.t >= due {
				o.act(Wave("보헤미아 원군", "knight:4 xbow:3", "0.08,0.12"))
				v["waves"]++
			}
		}
	case 9:
		if v["breach"] != 0 || o.done("o1") {
			return
		}
		ford := classicalZone(o, "ford", "0.5,0.85", false)
		line := classicalZone(o, "battery", "0.61,0.5", false)
		o.mark("ford", ford, "여울 정찰")
		o.mark("front", line, "투석기 2대")
		if o.count(ford, 10) > 0 {
			v["breach"] = 1
			o.act(Reinforce("lighthorse:5", ford))
			levOrder(o, o.m.facPID("벨러 4세의 수레 진지"), o.at(ford), 8, levTroop)
			levOrder(o, o.m.facPID("다리 수비대"), o.at(ford), 6, levTroop)
			for _, e := range g.Ents {
				if e.Alive() && e.T == EBuilding && e.BK == BBarracks && e.Owner == o.m.facPID("다리 수비대") {
					e.HP *= 0.6
				}
			}
			o.say("수레 진지의 남쪽이 벌어졌다! 다리 수비대도 빠져나갑니다.")
		} else if levForces(o, g.Human, line, 9, func(e *Ent) bool { return e.U.ID == unitKeys["stonecart"] }) >= 2 {
			v["breach"] = 2
			o.act(Reinforce("stonecart:2", line))
			o.say("투석기 부대가 사격선을 맞췄습니다.")
		}
	}
}
