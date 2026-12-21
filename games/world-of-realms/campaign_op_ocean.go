package main

import (
	"fmt"
	"math"
)

// Keep the original objective IDs for the historical journal. Alternative
// routes explicitly resolve the same objective and retain its dependencies.
func oceanGoal(s *Scn, id, text string, scripted bool) {
	for _, x := range s.Objs {
		if x.ID == id {
			x.Text = text
			if scripted {
				x.Kind = "event"
				x.Args = nil
			}
			return
		}
	}
}
func oceanRemoveOn(s *Scn, id string) {
	ev := s.Evs[:0]
	for _, x := range s.Evs {
		if x.Trig != "obj" || arg(x.Args, 0) != id {
			ev = append(ev, x)
		}
	}
	s.Evs = ev
}
func oceanPlan(s *Scn, goal, tip string) {
	if len(s.Brief) > 1 {
		s.Brief[len(s.Brief)-1] = goal
	}
	s.Guide = []string{goal, tip}
}
func configureOcean(ci, ch int, s *Scn) {
	switch ci*100 + ch {
	case 4901:
		s.Opt("ford", "여울을 12초 동안 정찰해 교대 시각 알아내기", "event").Tip("율리안을 만난 뒤 서쪽 여울을 살피세요. 정찰 기록은 이듬해 상륙에 쓰입니다.")
	case 4902:
		oceanGoal(s, "o1", "타리크를 정찰 보고에 표시된 해안에 상륙시키기", true)
		s.Guide[0] = "교대 시각을 파악했다면 서쪽 여울로, 아니면 바위산 쪽으로 건너세요. 상륙 표식은 작전 지도에 있습니다."
	case 4904:
		oceanGoal(s, "o3", "성벽 틈으로 잠입해 문을 열거나 코르도바의 성 파괴", false)
		oceanRemoveOn(s, "o2")
		s.On("o2", Say("늙은 양치기", "무화과나무 뒤로 두세 명만 보내시오. 여럿이 엉키면 망을 보는 병사들이 알아챌 거요."), Reveal("코르도바"))
		oceanPlan(s, "에시하를 치고 무기스를 양치기에게 보내라. 성을 보존하면 톨레도에서 수비대가 합류한다.", "성벽 틈에 2~4기를 10초간 두세요. 그 뒤 안쪽의 빗장을 2기로 6초 지키면 문이 열립니다. 들키면 충차를 쓰세요.")
	case 4905:
		oceanGoal(s, "o2", "톨레도 성 공략 또는 공동체를 통한 항복 교섭", false)
		s.Tip("코르도바 수비대가 남았다면 협상단을 호위하거나 공성대를 증강할 수 있습니다.")
	case 5002:
		oceanGoal(s, "o2", "약탈자 진지 파괴 또는 대장장이를 메마로 피신시키기", false)
		oceanPlan(s, "군사 20기를 모아 약탈자를 추격하거나 피란민을 보호하라.", "피란민을 택하면 대장장이를 메마 왕국에 데려가세요. 그를 잃으면 약탈자 진지를 쳐야 합니다.")
	case 5003:
		s.Tip("메마의 대장장이를 구했다면 첫 동맹에 무기를 보낼 수 있습니다.")
	case 5004:
		oceanGoal(s, "o1", "발톱 화살을 만들거나 두 씨족이 퇴로를 차단하기", true)
		oceanRemoveOn(s, "o1")
		oceanRemoveOn(s, "o2")
		s.On("o2", Say("그리오", "키리나에 모인 씨족들이 수망구루를 쫓아냈다."))
		oceanPlan(s, "화살로 적을 흔들거나 씨족 전사로 양쪽 퇴로를 끊고 수망구루와 진지를 무너뜨려라.", "나나 트리반을 대장장이 마을에 보내거나 두 퇴로에 각 3기를 동시에 두세요. 타본과 시비의 전사를 아낄수록 대상로가 안전해집니다.")
	case 5006:
		s.Tip("키리나에서 피해가 적었던 씨족이 금과 소금의 대상로를 지킵니다.")
	case 5101:
		oceanGoal(s, "o2", "킬와에 성을 짓거나 해안에 경비선 2척 남기기", false)
		oceanPlan(s, "킬와 왕궁을 함락하고 항구를 지킬 방법을 정하라.", "대형 성을 지으면 후방이 안전합니다. 함선 2척으로 해안을 15초간 경비하면 큰 함대를 이끌고 몸바사를 봉쇄할 수 있습니다.")
	case 5102:
		oceanGoal(s, "o2", "몸바사 선착장 파괴 또는 함선으로 수로 봉쇄", false)
		oceanGoal(s, "o3", "몸바사 항복 또는 성과 중심 회당 파괴", false)
		oceanRemoveOn(s, "o3")
		oceanPlan(s, "말린디와 손잡고 몸바사를 굴복시켜라.", "킬와에 경비선만 남겼다면 함선 4척을 25초간 수로에 두세요. 후방의 적습을 경계하세요. 직접 공성한다면 항구·성·중심 회당을 모두 쳐야 합니다.")
	case 5104:
		s.Opt("captains", "차울의 조난 선장 세 명 구출", "event").Tip("배를 조난 지점에 보내세요. 구한 선장이 디우의 화공선과 도선사를 보냅니다.")
	case 5105:
		oceanGoal(s, "o2", "캘리컷 선착장 파괴 또는 도선사와 함대 봉쇄", false)
		s.Tip("차울에서 선장을 두 명 이상 구했다면 함선 두 척으로 20초간 퇴로를 지키세요.")
	case 5202:
		for i, n := range []string{"동쪽", "서쪽"} {
			oceanGoal(s, "o"+itoa(i+1), n+" 요새 항복 또는 성 파괴", false)
		}
		oceanPlan(s, "동서의 두 요새를 굴복시켜라. 먼저 항복한 수비대가 길을 알려 준다.", "성 곁에 5기를 모아 12초간 버티거나 충차로 파괴하세요. 항복을 받아 내면 다음 장에서 지름길이 열립니다.")
	case 5203:
		oceanGoal(s, "o1", "근위대 진지를 치거나 고개로 잠입", false)
		oceanGoal(s, "o2", "왕궁 파괴 또는 잠입대의 왕궁 점거", false)
		s.Tip("고개를 안다면 요디트와 병사 셋을 보내세요. 왕궁 뒤뜰에서 버티면 성을 무너뜨리지 않고 악숨을 장악합니다.")
	case 5302:
		s.Tip("산성의 세 봉화대에 병사를 보내세요. 불이 늘수록 지원군과 적 추격대가 함께 몰려옵니다.")
	case 5303:
		s.Tip("산성에서 올린 횃불은 마사와에서 고원으로 향하는 길잡이가 됩니다.")
	case 5304:
		s.Opt("wounded", "포르투갈 부상병을 황후의 진영으로 후송", "event").Opt("powder", "화약 수레를 황후의 진영으로 호송", "event").Tip("먼저 내보낼 대상을 정하세요. 75초 뒤 두 번째가 출발합니다. 둘을 모두 구하면 매복과 일제 사격을 함께 쓸 수 있습니다.")
	case 5305:
		s.Tip("워플라의 생존자는 매복 지점에서, 화약은 전투 중 사격 신호로 활용할 수 있습니다.")
	case 5402:
		s.Obj("promise", "칼라크물 사절에게 조공이나 파병 약속하기", "event").Then("o2").Tip("식량 400 또는 전사 6기를 약속하세요. 다음 장의 출발 전력에서 차감합니다.")
	case 5403:
		s.Tip("칼라크물에 한 약속에 따라 식량이나 병력이 줄어듭니다.")
	case 5404:
		s.Opt("mason", "왕조의 계보를 새긴 석공도 히스위츠까지 호송", "event").Tip("왕이 먼저 도착하면 망명은 곧바로 끝납니다. 석공부터 나라 밖으로 보내세요.")
	case 5408:
		s.Tip("망명지에 보존한 왕실 계보가 있다면 아과테카에서 마지막 기록을 읽을 수 있습니다.")
	case 5503:
		s.Heroes[1].Protect = true
		s.Tip("사절이 도착하면 금을 보내세요. 선물이 클수록 방위군은 늦게 합류하지만 정찰 보고는 오래 이어집니다.")
	case 5504:
		oceanRemoveOn(s, "o1")
		s.On("o1", Say("척후", "금 수송대가 둑길로 향합니다. 아직 건너지 못한 가족들도 있습니다."))
		s.Tip("궁전이 무너지면 다리 철거를 지시하세요. 금 수송대를 가두거나 주민들이 건널 때까지 기다릴 수 있습니다.")
	case 5505:
		s.Opt("canal", "일꾼 2명과 목재 200으로 피난 수로 복구", "event").Tip("수로 입구에서 일꾼 둘이 15초간 작업하면 마지막 포위전의 피난로가 열립니다.")
	case 5506:
		s.Opt("flight", "주민 8명 이상 피신시키기", "event").Tip("주민을 피난 표식으로 데려가세요. 수로를 복구했다면 가까운 나루도 열립니다. 패배해도 탈출한 주민의 이야기가 남습니다.")
	case 5601:
		s.Opt("craft", "장인 2명을 쿠스코로 피신시키기", "event").Tip("서쪽 장인들을 본진으로 데리고 오면 재건 때 더 많은 일손을 쓸 수 있습니다.")
	case 5602:
		s.Tip("수로를 먼저 손보면 식량을 얻습니다. 석축을 먼저 쌓으면 산사태로 잃는 밭이 줄어듭니다.")
	case 5605:
		oceanGoal(s, "o1", "첫째 수로 장악 또는 파괴", false)
		oceanGoal(s, "o2", "둘째 수로 장악 또는 파괴", false)
		oceanGoal(s, "o3", "치무 왕과 협상 또는 성 파괴", false)
		oceanRemoveOn(s, "o1")
		oceanRemoveOn(s, "o2")
		oceanPlan(s, "수로를 양쪽에서 장악해 치무 왕의 항복을 받거나 성을 공격하라.", "각 초소 옆에 4기를 12초간 주둔시키세요. 파괴하면 협상이 결렬됩니다. 남은 식량 350으로 물길을 복구할 수 있습니다.")
	case 5702:
		s.Tip("화물칸 세 곳에 식량, 지도와 목재를 싣습니다. 안내인은 한 칸을 차지하는 대신 여울을 알려 줍니다.")
	case 5703:
		s.Tip("식량은 호위를, 목재는 배의 수리를 돕습니다. 지도를 남기면 항해 기록이 풍부해집니다.")
	case 5704:
		s.Tip("돛대를 내려 지류를 통과하거나 짐을 나눠 강변으로 운반하세요. 무사히 통과하면 하류까지의 전투를 줄일 수 있습니다.")
	case 5705:
		s.Tip("오레야나를 보내기 전에 대원과 가스파르를 강어귀에 모으세요. 귀환한 인원과 기록으로 성과를 평가합니다.")
	case 5801:
		s.Obj("escape", "포로를 마푸체 마을까지 호송하기", "event").Then("o1")
		oceanPlan(s, "말을 빼내고 포로와 레프투를 동쪽 마을로 탈출시켜라.", "기마 훈련장에 닿으면 포로가 합류합니다. 남쪽에 두 기를 보내 4초간 거짓 발자국을 남기면 추격대가 그쪽으로 달립니다.")
	case 5802:
		oceanGoal(s, "o4", "요새 보급로를 끊고 원정대를 유인하기", true)
		oceanRemoveOn(s, "o4")
		oceanPlan(s, "남북의 족장을 모으고 기병 6기를 길러 보급로를 끊어라.", "여섯 기병을 기른 뒤 병력 4기로 보급로를 12초 지키세요. 급파된 구원대가 매복지에 들어오면 아군 둘 이상으로 맞서세요.")
		s.On("o4", Say("라우타로", "길이 끊긴 요새에서 불길이 솟았다. 이제 발디비아가 직접 올 것이다."))
	case 5803:
		ev := s.Evs[:0]
		for _, e := range s.Evs {
			if e.Every != 90 {
				ev = append(ev, e)
			}
		}
		s.Evs = ev
		s.Guide[0] = "나팔을 울려 다섯 예비대를 교대로 부르세요. 부상병이 동쪽 구호소로 돌아오면 다음 나팔 대기 시간이 90초에서 35초로 줄어듭니다."
	case 5804:
		s.Opt("road", "포병로를 무너뜨려 비야그라의 출격 지연", "event").Tip("120초 전에 병사 3기로 포병로를 8초 장악하세요. 다음 장에서 전령도 우회해야 합니다.")
	case 5805:
		oceanGoal(s, "o2", "전령을 남쪽으로 철수시키기 (포병로 붕괴 시 서쪽 경유)", true)
		s.Guide[1] = "전령의 퇴로를 미리 정찰하면 호위대가 붙습니다. 포병로를 무너뜨렸다면 전령이 서쪽 샛길을 거쳐야 합니다."
	case 5901:
		s.Tip("금 400을 바치면 호숫가의 명성이 뒤에 교역 조건을 바꿉니다.")
	case 5902:
		// The historical death is a departure, not a second defeat check
		// while the player is still besieging the camp.
		for _, ev := range s.Evs {
			for i, action := range ev.Acts {
				if action.Kind == "fall" && arg(action.Args, 0) == "사과만치카" {
					ev.Acts[i] = Act56("retire56", "사과만치카")
				}
			}
		}
	case 5903:
		s.Tip("시파키라의 소금은 고원에서, 황금 의식의 명성은 호숫가에서 더 높은 값을 받습니다.")
	case 5905:
		oceanGoal(s, "o1", "짐을 실은 수레 두 대 이상을 산속 은신처로 대피", true)
		s.Guide[0] = "세 수레에 금·기록·피란민을 싣거나 한 대를 비워 추격을 유인하세요. 적재 수레 두 대가 도착해야 합니다."
	case 6003:
		s.Tip("완성한 망루마다 조수나 함대 신호를 정하세요. 둘을 함께 알리면 주민선이 지나가며 함대 신호 두 곳은 적 보급을 끊습니다.")
	case 6005:
		s.Tip("구조한 가족의 생업에 맞춰 어장, 농지, 카누 작업장 중 먼저 열 시설을 정하세요.")
	case 6101:
		s.Opt("dry", "식량 250을 말려 다음 항해에 비축", "event").Tip("풀밭 피오르 도착 뒤 여분의 식량을 저장할지 정합니다.")
	case 6102:
		s.Tip("여분의 식량을 가져왔다면 항해 중 호위를 늘릴 수 있습니다. 두 피항지 중 한 곳을 정찰해 겨울을 준비하세요.")
	case 6103:
		s.Tip("피항지를 아는 함대는 겨울 정박지를 고릅니다. 좁은 만은 적의 상륙을 늦추고 넓은 만은 함대를 늘립니다.")
	case 6104:
		oceanGoal(s, "o2", "붉은 천과 젖을 각각 한 번 이상 포함해 총 3회 교역", true)
		oceanGoal(s, "o3", "울타리로 충돌을 피하거나 주민 3명을 승선시키고 5분 방어", false)
		s.Obj("boats", "평화 교역을 마치거나 주민 3명을 배에 태우기", "event").Then("o2")
		oceanPlan(s, "시장을 열고 붉은 천과 젖을 교환하라. 채광한 금은 교역 실적에 포함되지 않는다.", "마지막 교환 전에 본진 근처에 이어진 목책 6칸을 세우세요. 충돌하면 5분간 버티고 주민 셋을 수송선에 태워야 합니다.")
	}
}

// Return passable, stable coordinates even when the starting terrain shifts
// a landmark. Cache once, so building beside a beacon never moves its target.
func oceanPoint(o *operation, key, at string, water bool) string {
	xk, yk := "x:"+key, "y:"+key
	if o.v[xk] == 0 {
		p := o.at(at)
		x, y := int(p.X), int(p.Y)
		var ok bool
		if water {
			x, y, ok = o.g.seaNear(x, y, o.g.Map.W)
		} else {
			x, y, ok = o.g.landNear(x, y, 32)
		}
		if !ok {
			return at
		}
		w := float64(o.g.Map.W)
		o.v[xk], o.v[yk] = (float64(x)+.5)/w, (float64(y)+.5)/w
	}
	return ftoa(o.v[xk]) + "," + ftoa(o.v[yk])
}
func oceanNear(e *Ent, p fpt, r float64) bool {
	return e != nil && !e.Dead && e.In == 0 && math.Hypot(e.CX()-p.X, e.CY()-p.Y) <= r
}
func oceanHere(o *operation, label, at string, r float64) bool {
	e := o.g.byLabel(label)
	return e != nil && e.Owner == o.g.Human && oceanNear(e, o.at(at), r)
}
func oceanWatch(o *operation, key string, ready bool, d float64) bool {
	k := "since:" + key
	if !ready {
		delete(o.v, k)
		return false
	}
	if _, ok := o.v[k]; !ok {
		o.v[k] = o.t
	}
	return o.t-o.v[k] >= d
}
func oceanBoats(o *operation, key, at, label string, n int, d float64) bool {
	point := oceanPoint(o, key, at, true)
	o.mark(key, point, label)
	p := o.at(point)
	ships := o.g.count(o.g.Human, func(e *Ent) bool { return e.IsShip() && oceanNear(e, p, 9) })
	o.status(Tf("%s  %d/%d척 · %d초 유지", label, ships, n, int(d)))
	return oceanWatch(o, key, ships >= n, d)
}
func oceanRoute(o *operation, id, at, label string, r float64, n int, d float64) bool {
	p := oceanPoint(o, id, at, false)
	o.mark(id, p, label)
	return o.hold(id, p, r, n, d)
}
func oceanGate(o *operation, fac string, at fpt, r float64) {
	pid := o.m.facPID(fac)
	var closest *Ent
	for _, b := range o.g.Ents {
		if b.Owner == pid && b.T == EBuilding && (isWallK(b.BK) || isGateK(b.BK)) && oceanNear(b, at, r) {
			closest = b
			r = math.Hypot(b.CX()-at.X, b.CY()-at.Y)
		}
	}
	if closest == nil {
		return
	}
	cut := fpt{closest.CX(), closest.CY()}
	for _, b := range o.g.Ents {
		if b.Owner == pid && b.T == EBuilding && (isWallK(b.BK) || isGateK(b.BK)) && oceanNear(b, cut, 2.1) {
			o.g.removeQuiet(b)
		}
	}
}
func oceanEpilogue(g *Game) string {
	m := g.S.Campaign
	if m == nil || m.op == nil {
		return ""
	}
	o := m.op
	switch o.ci*100 + o.ch {
	case 5408:
		if o.v["dynasty"] == 1 && o.done("o3") {
			return " 석공의 제자들이 아과테카에 왕실의 계보를 다시 새겼다."
		}
	case 5506:
		n := int(o.v["evacuated"])
		if n >= 8 {
			return fmt.Sprintf(" 주민 %d명이 건너편에 새 마을을 세웠다.", n)
		}
		if n > 0 {
			return fmt.Sprintf(" 피난한 %d명이 호숫가에 도성의 이야기를 전했다.", n)
		}
		return " 나루에 닿은 주민은 없었다."
	case 5605:
		if o.v["restored"] > 0 {
			return " 물이 돌아와 계곡의 마을들이 수확을 지켰다."
		}
	case 5705:
		if o.done("o2") {
			p := o.at("0.9,0.2")
			count := g.count(g.Human, func(e *Ent) bool { return e.T == EUnit && !e.IsShip() && oceanNear(e, p, 13) })
			records := int(o.v["logbook"])
			if oceanHere(o, "가스파르 데 카르바할", "0.9,0.2", 13) {
				records++
			}
			return fmt.Sprintf(" 귀환 대원 %d명, 항해 기록 %d권. ", count, records) + ternS(count >= 8 && records >= 2, "항로를 다시 그릴 수 있었다.", "일부 구간은 빈 곳으로 남았다.")
		}
	case 5905:
		if o.done("o1") {
			return fmt.Sprintf(" 피란민 %d명과 신전 기록 %d권을 산에 숨겼다.", int(o.v["people"]), int(o.v["texts"]))
		}
	case 6104:
		if o.v["peace"] > 0 {
			return " 가축은 울타리에 남았고, 교역선은 이듬해 다시 찾아왔다."
		}
	}
	return ""
}
func tickOcean(o *operation) {
	switch o.ci {
	case 49:
		oceanTariq(o)
	case 50:
		oceanMali(o)
	case 51:
		oceanFleet(o)
	case 52, 53:
		oceanHighlands(o)
	case 54, 55:
		oceanLake(o)
	case 56, 57:
		oceanAndes(o)
	case 58:
		oceanLautaro(o)
	case 59:
		oceanCarts(o)
	case 60:
		oceanBay(o)
	case 61:
		oceanSaga(o)
	}
}
func oceanTariq(o *operation) {
	g, v := o.g, o.v
	switch o.ch {
	case 1:
		if o.done("o1") && !o.done("ford") {
			if oceanRoute(o, "ford", "0.35,0.71", "여울 정찰 · 12초", 8, 1, 12) {
				o.complete("ford")
				// The time left until a shift changes is carried into next year's crossing.
				delay := 60 + math.Mod(o.t, 90)
				o.remember("shift", delay)
				o.say(Tf("서쪽 여울 확인. 교대 간격은 %d초다.", int(delay)))
			}
		}
	case 2:
		if o.done("o1") {
			return
		}
		delay := o.past("shift")
		at, label := "0.44,0.72", "바위산 상륙"
		if delay > 0 {
			at, label = "0.35,0.71", "서쪽 여울"
			if o.once("cross") {
				if ai := g.P[o.m.facPID("테오도미르의 서고트군")].AI; ai != nil {
					ai.Passive += delay
				}
				o.act(Reveal(at))
				o.say(Tf("경비 교대까지 %d초. 정찰대가 서쪽 여울을 찾았습니다.", int(delay)))
			}
		}
		landing := oceanPoint(o, "landing", at, false)
		o.mark("landing", landing, label)
		if oceanHere(o, "타리크 이븐 지야드", landing, 8) {
			o.complete("o1")
		}
	case 4:
		if !o.done("o2") {
			if g.byLabel("무기스 알루미") == nil && o.t > 3 {
				o.m.lose(g, "양치기를 만나기 전에 무기스가 쓰러졌습니다.")
			}
			return
		}
		if o.done("o3") {
			return
		}
		pid := o.m.facPID("코르도바")
		if g.countKind(pid, BCastle) == 0 {
			return
		}
		center := o.at("코르도바")
		if v["inside"] == 0 {
			// The first lookout lies on the shepherd's side of the eastern wall.
			wall := oceanPoint(o, "fig", "0.535,0.495", false)
			o.mark("fig", wall, "무화과나무 · 2~4기")
			p := o.at(wall)
			n := o.count(wall, 6)
			o.status(Tf("잠입대 %d기 · 2~4기로 10초 대기", n))
			if n > 4 && o.once("alert") {
				o.act(Wave("코르도바", "spear:3 archer:3", wall))
				o.say("횃불이 켜졌다. 소수만 남기고 물러나라.")
			}
			if oceanWatch(o, "fig", n >= 2 && n <= 4, 10) {
				v["inside"] = 1
				oceanGate(o, "코르도바", p, 16)
				o.say("성벽에 틈이 열렸다. 두 명이 빗장을 지켜라.")
			}
		} else {
			gate := ftoa((center.X+6)/float64(g.Map.W)) + "," + ftoa(center.Y/float64(g.Map.W))
			if oceanRoute(o, "latch", gate, "성문 빗장 · 2기 6초", 6, 2, 6) && o.once("taken") {
				o.act(Act56("open56", "코르도바"))
				o.act(MakeAlly("코르도바"))
				o.remember("cordoba", 1)
				o.complete("o3")
				o.say("성문을 열었다. 수비대는 무기를 놓고 톨레도까지 길을 안내하기로 했다.")
			}
		}
	case 5:
		if o.past("cordoba") < 1 || o.done("o2") {
			return
		}
		mode := o.choice("garrison", "코르도바 수비대를 어디에 쓸까?", "협상단 호위", "공성대에 편입")
		if mode > 0 && o.once("assign") {
			if mode == 2 {
				o.act(Reinforce("ram:3 knight:5", o.m.scn.AtS))
			} else {
				o.unit("monk", "home", "코르도바 협상관")
				o.act(Reinforce("pike:6", o.m.scn.AtS))
			}
		}
		if mode == 1 && o.done("o1") {
			at := oceanPoint(o, "parley", "0.52,0.385", false)
			if g.byLabel("코르도바 협상관") == nil {
				o.status("협상관을 잃었습니다. 성을 공격하세요.")
				return
			}
			o.mark("parley", at, "협상관과 호위 3기")
			if oceanWatch(o, "meet", oceanHere(o, "코르도바 협상관", at, 8) && o.count(at, 8) >= 4, 12) {
				o.act(MakeAlly("톨레도"))
				o.complete("o2")
			}
		}
	}
}
func oceanMali(o *operation) {
	g, v := o.g, o.v
	switch o.ch {
	case 2:
		c := o.choice("mema", "메마의 마을을 어떻게 지킬까?", "약탈대 추격", "피란민 호위")
		if c > 0 && o.once("mema") {
			if c == 1 {
				o.act(Reinforce("knight:5", o.m.scn.AtS), Reveal("사막의 약탈자"))
			} else {
				o.unit("villager", "0.57,0.18", "메마 대장장이")
				o.act(Reinforce("villager:3", "0.57,0.18"), Wave("사막의 약탈자", "camel:2", "0.61,0.14"))
			}
		}
		if c == 2 && !o.done("o2") {
			if g.byLabel("메마 대장장이") == nil {
				o.status("대장장이를 잃었습니다. 약탈자 진지를 치세요.")
				return
			}
			o.mark("smith", "메마 대장장이", "대장장이")
			o.mark("haven", "메마 왕국", "피란처")
			if oceanHere(o, "메마 대장장이", "메마 왕국", 9) {
				o.remember("smith", 1)
				if o.done("o1") {
					o.complete("o2")
				}
			}
		}
	case 3:
		if o.past("smith") > 0 && (o.done("o1") || o.done("o2") || o.done("o3")) && o.once("gift") {
			o.act(Reinforce("pike:6 xbow:3", oceanCoord(o, o.at("순디아타"))))
			o.say("메마에서 살아남은 대장장이가 첫 동맹의 전사들에게 창을 나눠 주었다.")
		}
	case 4:
		if o.once("clans") {
			for i := 1; i <= 4; i++ {
				o.unit("spear", "home", "타본 "+itoa(i))
				o.unit("archer", "home", "시비 "+itoa(i))
			}
		}
		a, b := 0, 0
		for i := 1; i <= 4; i++ {
			if g.byLabel("타본 "+itoa(i)) != nil {
				a++
			}
			if g.byLabel("시비 "+itoa(i)) != nil {
				b++
			}
		}
		v["clan"] = float64(a)
		if b > a {
			v["clan"] = -float64(b)
		}
		if v["sent"] != v["clan"] {
			o.remember("clan", v["clan"])
			v["sent"] = v["clan"]
		}
		if !o.done("o1") {
			o.mark("arrow", "대장장이 마을", "나나 트리반의 화살")
			left := oceanRoute(o, "west", "0.32,0.40", "서쪽 퇴로 · 3기", 8, 3, 4)
			right := oceanRoute(o, "east", "0.48,0.48", "동쪽 퇴로 · 3기", 8, 3, 4)
			if oceanHere(o, "나나 트리반", "대장장이 마을", 8) {
				for _, e := range g.Ents {
					if !e.Dead && e.Owner == o.m.facPID("수망구루의 군대") && e.IsMilitary() {
						e.ScenarioSlowUntil = o.t + 60
						e.Cool += 6
					}
				}
				o.act(Reinforce("archer:6", "0.24,0.6"))
				o.say("화살이 날아들자 소소군이 동요했다.")
				o.complete("o1")
			} else if left && right {
				o.act(CutSupply("수망구루의 군대"))
				o.complete("o1")
			}
		}
	case 6:
		if c := o.past("clan"); c != 0 && o.once("guard") {
			n := itoa(int(math.Abs(c)))
			o.act(Reinforce(ternS(c > 0, "pike:", "archer:")+n, "0.42,0.48"))
			o.say(ternS(c > 0, "타본의 창병 ", "시비의 궁수 ") + n + "명이 대상로를 지킵니다.")
		}
	}
}
func oceanCoord(o *operation, p fpt) string {
	return ftoa(p.X/float64(o.g.Map.W)) + "," + ftoa(p.Y/float64(o.g.Map.W))
}
func oceanFleet(o *operation) {
	switch o.ch {
	case 1:
		if !o.done("o1") || o.done("o2") {
			return
		}
		if o.choice("fort", "킬와에 누가 남을까?", "요새 건설", "경비선만 남김") == 2 && oceanBoats(o, "patrol", "0.49,0.73", "경비 수역", 2, 15) {
			o.remember("patrol", 1)
			o.complete("o2")
		}
	case 2:
		if o.past("patrol") > 0 {
			if o.once("vanguard") {
				o.act(Reinforce("sailoar:4", "0.25,0.5"))
				o.say("선발 함대가 일찍 도착했습니다. 후방은 경비선뿐입니다.")
			}
			if o.t >= 100 && o.once("raid") {
				o.act(Wave("몸바사", "galley:3", "0.30,0.65"))
			}
			if !o.done("o3") && oceanBoats(o, "block", "0.68,0.5", "몸바사 봉쇄", 4, 25) {
				o.act(MakeAlly("몸바사"))
				o.complete("o2")
				o.complete("o3")
			}
		}
	case 4:
		for i, at := range []string{"0.095,0.37", "0.13,0.51", "0.26,0.50"} {
			k := "capt" + itoa(i)
			if o.v[k] != 0 {
				continue
			}
			p := oceanPoint(o, k, at, true)
			o.mark(k, p, "조난 선장 "+itoa(i+1))
			if o.count(p, 6) > 0 {
				o.v[k] = 1
				o.v["crew"]++
				o.remember("captains", o.v["crew"])
				o.say("선장을 배에 태웠다.")
			}
		}
		if o.v["crew"] == 3 && !o.done("captains") {
			o.complete("captains")
		}
	case 5:
		n := clampi(int(o.past("captains")), 0, 3)
		if n > 0 && o.once("fire") {
			o.act(Reinforce("flameship:"+itoa(n), o.m.scn.AtS))
		}
		if n >= 2 && !o.done("o2") && oceanBoats(o, "pilot", "0.085,0.25", "도선사의 퇴로", 2, 20) {
			o.act(MakeAlly("캘리컷의 배"))
			o.complete("o2")
		}
	}
}

func oceanHighlands(o *operation) {
	g, v := o.g, o.v
	switch o.ci*100 + o.ch {
	case 5202:
		for i, k := range []string{"동쪽 변경 요새", "서쪽 변경 요새"} {
			id := "o" + itoa(i+1)
			if o.done(id) || g.countKind(o.m.facPID(k), BCastle) == 0 {
				continue
			}
			if oceanRoute(o, id, k, k+" · 5기 12초", 12, 5, 12) {
				if o.once("pass") {
					o.remember("pass", float64(i+1))
					o.say(k + "에서 왕궁 뒤로 가는 고개를 알려 주었다.")
				}
				o.act(MakeAlly(k))
				o.complete(id)
			}
		}
	case 5203:
		pass := o.past("pass")
		if pass == 0 || o.done("o2") {
			return
		}
		if v["postern"] == 0 {
			at := oceanPoint(o, "pass", ternS(pass == 1, "0.38,0.24", "0.1,0.36"), false)
			o.mark("pass", at, "요디트와 호위 3기")
			if oceanHere(o, "요디트", at, 9) && o.count(at, 9) >= 4 {
				o.complete("o1")
				v["postern"] = 1
				o.act(Act56("open56", "악숨"))
				oceanGate(o, "악숨", o.at(at), 64)
				o.act(Reveal("악숨"))
				o.say("뒤뜰 문이 열렸다. 왕궁에서 군사 넷으로 15초를 버텨라.")
			}
		} else if oceanRoute(o, "palace", "악숨", "뒤뜰 장악 · 4기 15초", 8, 4, 15) {
			o.act(MakeAlly("악숨"))
			o.complete("o2")
		}
	case 5302:
		for i, at := range []string{"0.17,0.31", "0.29,0.24", "0.34,0.315"} {
			k := "torch" + itoa(i)
			if v[k] > 0 {
				continue
			}
			if oceanRoute(o, k, at, "봉화 · 1기 6초", 4, 1, 6) {
				v[k] = 1
				v["torches"]++
				o.remember("torches", v["torches"])
				o.act(Reinforce("archer:4 spear:2", at), Wave("아달 점령군", "matchlock:2 camel:2", "0.4,0.26"))
				o.say("횃불을 보고 궁수들이 길을 찾았다. 적도 눈치챘다!")
			}
		}
		o.status(Tf("밝힌 횃불 %d/3 · 적 추격대도 따라옵니다", int(v["torches"])))
	case 5303:
		if n := o.past("torches"); n > 0 && o.once("highway") {
			o.act(Reveal("데브레 다모"), Reinforce("pike:"+itoa(int(n*2)), o.m.scn.AtS))
		}
	case 5304:
		c := o.choice("convoy", "황후의 진영으로 먼저 보낼 것은?", "부상병", "화약 수레")
		if c == 0 {
			return
		}
		if o.once("order") {
			v["orderAt"] = o.t
		}
		for i, name := range []string{"워플라 부상병", "워플라 화약 수레"} {
			id := []string{"wounded", "powder"}[i]
			if o.done(id) || (c != i+1 && o.t < v["orderAt"]+75) {
				continue
			}
			if o.once(id) {
				e := o.unit([]string{"matchlock", "tradecart"}[i], "home", name)
				if e != nil {
					if i == 0 {
						e.HP *= 0.6
					}
					p := o.at("황후의 진영")
					g.CmdMove(e, p.X, p.Y)
				}
			}
			if oceanHere(o, name, "황후의 진영", 10) {
				o.complete(id)
				o.remember(id, 1)
			} else if g.byLabel(name) != nil {
				o.mark(id, name, name)
			}
		}
		o.mark("haven", "황후의 진영", "후송지")
	case 5305:
		if o.past("wounded") > 0 && v["ambush"] == 0 && oceanRoute(o, "ambush", "0.22,0.45", "매복 신호 · 2기", 7, 2, 3) {
			v["ambush"] = 1
			o.act(Reinforce("5:6 polearm:3", "0.24,0.46"))
		}
		if o.past("powder") > 0 {
			// Only a close target triggers the prompt; the single reserve volley
			// affects nearby ranged troops rather than every unit on the field.
			if v["burst"] == 0 && o.foes("갈라우데우오스", 24) > 0 {
				k := "volley" + itoa(int(v["wait"]))
				if o.t >= v["wait"] {
					switch o.choice(k, "화약 한 궤가 남았습니다.", "12초간 집중 사격", "10초 더 기다림") {
					case 1:
						v["burst"] = o.t + 12
					case 2:
						v["wait"] = o.t + 10
					}
				}
			}
			if v["burst"] > o.t {
				p := o.at("갈라우데우오스")
				for _, e := range g.Ents {
					if e.T == EUnit && e.Owner >= 0 && g.Allied(g.Human, e.Owner) && oceanNear(e, p, 20) && (e.U.Cat == "gunner" || e.U.Cat == "archer" || e.U.ID == 5) {
						e.Cool = 0
					}
				}
				o.status(Tf("집중 사격 %d초", int(v["burst"]-o.t)))
			}
		}
	}
}

func oceanLake(o *operation) {
	g, v := o.g, o.v
	p := g.P[g.Human]
	switch o.ci*100 + o.ch {
	case 5402:
		if o.done("o2") && !o.done("promise") {
			c := o.choice("promise", "칼라크물과의 맹약에 무엇을 내줄까?", "식량 400", "전사 6기")
			if c != 0 {
				o.remember("promise", float64(c))
				o.complete("promise")
			}
		}
	case 5403:
		if o.once("payment") {
			switch o.past("promise") {
			case 1:
				p.Res[0] -= 400
				o.say("맹약에 따라 식량 400을 조공으로 보냈습니다.")
			case 2:
				n := 0
				for _, e := range g.Ents {
					if e.Owner == g.Human && !e.Dead && !e.Hero && e.IsMilitary() && e.In == 0 {
						g.removeQuiet(e)
						n++
						if n == 6 {
							break
						}
					}
				}
				o.say("칼라크물에 전사 " + itoa(n) + "기를 파병했습니다.")
			}
		}
	case 5404:
		if o.once("stone") {
			o.unit("villager", "home", "왕실 석공")
		}
		if !o.done("mason") && g.byLabel("왕실 석공") != nil {
			o.mark("stone", "왕실 석공", "계보를 새긴 석공")
			if oceanHere(o, "왕실 석공", "히스위츠", 10) {
				o.complete("mason")
				o.remember("dynasty", 1)
			}
		}
	case 5408:
		if o.past("dynasty") > 0 && o.once("heir") {
			v["dynasty"] = 1
			o.say("석공의 제자들이 계보를 들고 아과테카에서 기다립니다.")
		}
	case 5503:
		if !o.done("o1") {
			return
		}
		g.Flags["retired56:테우딜레"] = true
		if v["paid"] == 0 {
			c := o.choice("gifts", "코르테스에게 얼마나 보낼까?", "금 100 · 정찰 40초", "금 400 · 정찰 150초")
			if c == 0 {
				return
			}
			fee := []float64{0, 100, 400}[c]
			if p.Res[2] < fee {
				o.status("사절의 선물로 금 " + itoa(int(fee)) + "이 필요합니다.")
				return
			}
			p.Res[2] -= fee
			v["paid"] = fee
			v["end"] = o.t + []float64{0, 40, 150}[c]
			v["army"] = o.t + []float64{0, 10, 90}[c]
			o.act(Reveal("코르테스의 원정대"), Reveal("셈포알라"))
		}
		if o.t < v["end"] {
			o.status(Tf("해안 정찰 보고 %d초 남음", int(v["end"]-o.t)))
			// Track, rather than permanently reveal, the enemy column.
			g.fast.sight++
			for _, e := range g.Ents {
				if e.Alive() && e.IsMilitary() && (e.Owner == o.m.facPID("셈포알라") || e.Owner == o.m.facPID("코르테스의 원정대")) {
					o.mark("expedition", oceanCoord(o, fpt{e.X, e.Y}), "사절의 정찰 보고")
					for y := int(e.Y) - 6; y <= int(e.Y)+6; y++ {
						for x := int(e.X) - 6; x <= int(e.X)+6; x++ {
							if g.Map.In(x, y) && p.Visible != nil {
								p.Visible[g.Map.I(x, y)] = true
								p.Explored[g.Map.I(x, y)] = true
							}
						}
					}
				}
			}
		}
		if o.t >= v["army"] && o.once("recruit") {
			o.act(Reinforce("runner:6 archer:4", o.m.scn.AtS))
		}
	case 5504:
		if !o.done("o1") || v["cut"] > 0 {
			return
		}
		if o.once("bridge") {
			v["started"] = o.t
			origin := o.at(oceanPoint(o, "gold", "0.4,0.44", false))
			pid := o.m.facPID("틀락스칼라 동맹군")
			if !g.P[pid].Defeated {
				for i, e := range g.spawnGroup(pid, 128, 2, int(origin.X), int(origin.Y)) {
					e.Label = "금 수송대 " + itoa(i+1)
					dst := o.at("0.15,0.44")
					g.CmdMove(e, dst.X, dst.Y)
				}
			}
		}
		elapsed := o.t - v["started"]
		o.mark("bridge", "0.26,0.45", "틀라코판 다리")
		o.status(Tf("수송대 통과까지 %d초 · 주민 %d명 통과", int(math.Max(0, 30-elapsed)), int(math.Min(12, elapsed/5))))
		c := o.choice("cut", "다리를 언제 걷어 낼까?", "지금 철거", "주민 12명 통과 후 철거")
		if c == 1 || c == 2 && elapsed >= 60 {
			v["cut"] = 1
			saved := math.Min(12, math.Floor(elapsed/5))
			o.remember("lake", saved)
			if elapsed < 30 {
				for i := 1; i <= 2; i++ {
					if e := g.byLabel("금 수송대 " + itoa(i)); e != nil {
						g.convertOwner(e, g.Human)
						p.Res[2] += 150
					}
				}
				o.act(CutSupply("틀락스칼라 동맹군"), Reinforce("runner:6", "0.29,0.45"))
				o.say("금 수송대를 가두었다. 호위대가 무기를 내려놓았다.")
			}
			o.say("다리를 걷었다. 주민 " + itoa(int(saved)) + "명이 무사히 건넜다.")
		}
		if elapsed >= 30 && o.once("column") {
			for i := 1; i <= 2; i++ {
				if e := g.byLabel("금 수송대 " + itoa(i)); e != nil {
					g.removeQuiet(e)
				}
			}
			o.act(Wave("틀락스칼라 동맹군", "uu:4 matchlock:2 knight:2", "0.2,0.44"))
		}
	case 5505:
		if n := o.past("lake"); n > 0 && o.once("survivors") {
			o.act(Reinforce("villager:"+itoa(int(n)), o.m.scn.AtS))
		}
		if o.done("canal") {
			return
		}
		at := oceanPoint(o, "canal", "0.44,0.36", false)
		o.mark("canal", at, "수로 · 일꾼 2명")
		q := o.at(at)
		n := g.count(g.Human, func(e *Ent) bool { return e.IsVillager() && oceanNear(e, q, 6) })
		if oceanWatch(o, "dig", n >= 2 && p.Res[1] >= 200, 15) {
			p.Res[1] -= 200
			o.complete("canal")
			o.remember("canal", 1)
		}
	case 5506:
		site := ternS(o.past("canal") > 0, "0.44,0.34", "0.44,0.18")
		at := oceanPoint(o, "safe", site, false)
		o.mark("safe", at, ternS(o.past("canal") > 0, "복구한 수로", "북쪽 피난처"))
		q := o.at(at)
		for _, e := range g.Ents {
			if e.Owner == g.Human && e.IsVillager() && !e.Hero && oceanNear(e, q, 5) {
				g.removeQuiet(e)
				v["evacuated"]++
			}
		}
		if v["evacuated"] >= 8 && !o.done("flight") {
			o.complete("flight")
		}
		o.status(Tf("피난한 주민 %d명", int(v["evacuated"])))
	}
}

func oceanAndes(o *operation) {
	g, v := o.g, o.v
	p := g.P[g.Human]
	switch o.ci*100 + o.ch {
	case 5601:
		if o.once("work") {
			for i := 1; i <= 3; i++ {
				o.unit("villager", "0.36,0.59", "쿠스코 장인 "+itoa(i))
			}
		}
		n := 0
		for i := 1; i <= 3; i++ {
			label := "쿠스코 장인 " + itoa(i)
			if oceanHere(o, label, "home", 10) {
				v[label] = 1
			}
			if v[label] > 0 {
				n++
			} else if g.byLabel(label) != nil {
				o.mark(label, label, label)
			}
		}
		o.remember("craft", float64(n))
		if n >= 2 && !o.done("craft") {
			o.complete("craft")
		}
	case 5602:
		n := int(o.past("craft"))
		c := o.choice("mason", Tf("장인 %d명과 주민의 첫 공사는?", n), "수로 · 식량 확보", "석축 · 산사태 방지")
		if c == 0 {
			return
		}
		if o.once("team") {
			if n > 0 {
				o.act(Reinforce("villager:"+itoa(n), o.m.scn.AtS))
			}
			if c == 1 {
				o.act(Gift(300+100*float64(n), 0, 0, 0))
			} else {
				o.act(Gift(0, 0, 0, 150+50*float64(n)))
			}
		}
		if g.countKind(g.Human, BFarm) >= 5 && o.once("slide") {
			loss := 3
			if c == 2 {
				loss = max(0, 1-n)
			}
			for _, e := range g.Ents {
				if loss > 0 && e.Owner == g.Human && e.T == EBuilding && e.BK == BFarm && e.Built && e.Alive() {
					g.kill(e, -1)
					loss--
				}
			}
			o.say(ternS(c == 1, "산사태에 밭 세 곳을 잃었습니다.", "석축이 흘러내린 돌을 막았습니다."))
		}
	case 5605:
		for i, k := range []string{"첫째 수로 초소", "둘째 수로 초소"} {
			id := "o" + itoa(i+1)
			if o.done(id) || g.countKind(o.m.facPID(k), BTower) == 0 {
				continue
			}
			if oceanRoute(o, id, k, k+" · 4기 12초", 10, 4, 12) {
				o.act(MakeAlly(k))
				o.complete(id)
				v["intact"]++
			}
		}
		if o.done("o1") && o.done("o2") && !o.done("o3") {
			if v["intact"] >= 2 {
				if oceanRoute(o, "peace", "0.30,0.5", "협상 사절 · 2기 8초", 7, 2, 8) {
					o.act(MakeAlly("찬찬"))
					o.complete("o3")
				}
			} else if v["restored"] == 0 && o.choice("fields", "마을의 끊어진 물길을 복구할까?", "식량 350 지출", "공성 계속") == 1 {
				if p.Res[0] < 350 {
					o.status("복구 인부에게 식량 350이 필요합니다.")
					return
				}
				p.Res[0] -= 350
				v["restored"] = 1
				o.act(Reinforce("villager:4", o.m.scn.AtS))
			}
		}
	case 5702:
		if !o.done("o1") {
			return
		}
		// Three slots: guide, provisions, chart or planks. A chart and provisions
		// can both be chosen with the guide; the second hull then gets no repairs.
		c := o.choice("guide", "강가 마을의 안내인을 태울까?", "태워서 여울 표시", "화물칸 확보")
		if c == 0 {
			return
		}
		if c == 1 && o.once("guide") {
			v["slots"]++
			o.act(Reveal("0.47,0.26"))
			o.remember("guide", 1)
		}
		if c == 1 {
			o.mark("shallows", "0.47,0.26", "얕은 물길")
		}
		if v["slots"] >= 3 {
			return
		}
		k := "cargo" + itoa(int(v["slots"]))
		c = o.choice(k, Tf("적재할 물자 · 남은 칸 %d", 3-int(v["slots"])), "식량", "지도 또는 수리 목재")
		if c == 0 {
			return
		}
		item := "food"
		if c == 2 {
			q := o.choice(k+"more", "어느 물자를 싣겠습니까?", "항해 지도", "수리 목재")
			if q == 0 {
				return
			}
			item = ternS(q == 1, "chart", "wood")
		}
		v["slots"]++
		v[item]++
		o.remember(item, v[item])
	case 5703:
		if o.once("stores") {
			if n := o.past("food"); n > 0 {
				o.act(Reinforce("footman:"+itoa(int(3*n)), o.m.scn.AtS), Gift(150*n, 0, 0, 0))
			}
			if n := o.past("wood"); n > 0 {
				o.act(Gift(0, 200*n, 0, 0))
				v["repairs"] = n
			}
			if o.past("guide") > 0 {
				o.act(Reveal("아파리아의 마을"), Reveal("0.60,0.32"))
			}
		}
		if v["repairs"] > 0 {
			for _, e := range g.Ents {
				if e.Owner == g.Human && e.Alive() && e.IsShip() && e.HP < e.St.HP*0.65 {
					e.HP = e.St.HP
					v["repairs"]--
					o.say("실어 온 목재로 배를 수리했습니다.")
					break
				}
			}
		}
	case 5704:
		if v["route"] > 0 || o.done("o1") {
			return
		}
		c := o.choice("river", "마치파로의 검문을 피할 길은?", "돛대를 내리고 지류로", "짐을 나눠 강변으로")
		ok := false
		if c == 1 {
			ok = oceanBoats(o, "low", "0.58,0.27", "지류 진입", 1, 10)
		} else if c == 2 {
			ok = oceanRoute(o, "portage", "0.57,0.42", "강변 운반 · 4기 12초", 9, 4, 12)
		}
		if ok {
			v["route"] = float64(c)
			o.remember("route", 1)
			o.act(CutSupply("마치파로의 마을"))
			o.complete("o1")
		}
	case 5705:
		v["logbook"] = o.past("chart") + o.past("route")
		o.status(Tf("항해 기록 %d권 · 강어귀에서 대원을 집계합니다", int(v["logbook"])))
	}
}

func oceanLautaro(o *operation) {
	g, v := o.g, o.v
	switch o.ch {
	case 1:
		if !o.done("o1") || o.done("escape") {
			return
		}
		const captive = "포로 만키"
		if o.once("escape") {
			o.unit("villager", "요새 기마 훈련장", captive)
		}
		if g.byLabel(captive) == nil {
			o.m.lose(g, "함께 빠져나온 포로를 잃었습니다.")
			return
		}
		if oceanHere(o, captive, "마푸체 마을", 9) {
			o.complete("escape")
			return
		}
		o.mark("escape", captive, "포로 호송")
		o.mark("home", "마푸체 마을", "마푸체 마을")
		if v["tracks"] == 0 && oceanRoute(o, "trail", "0.39,0.73", "거짓 흔적 · 2기 4초", 7, 2, 4) {
			v["tracks"] = 1
			p := o.at("0.20,0.85")
			for _, e := range g.Ents {
				if e.Owner == o.m.facPID("발디비아의 요새") && !e.Dead && e.IsMilitary() && e.In == 0 {
					g.CmdMove(e, p.X, p.Y)
				}
			}
			o.say("말발굽 자국을 따라 추격대가 남서쪽으로 꺾였다.")
		}
	case 2:
		if !o.done("o1") || !o.done("o2") || !o.done("o3") || o.done("o4") {
			return
		}
		at := oceanPoint(o, "trap", "0.48,0.5", false)
		if v["deployed"] == 0 {
			if !oceanRoute(o, "supply", "0.36,0.52", "보급로 · 4기 12초", 7, 4, 12) {
				return
			}
			v["deployed"] = 1
			o.act(CutSupply("투카펠 요새"))
			p := o.at(at)
			// Track this relief column, not the original fortress defenders.
			pid := o.m.facPID("투카펠 요새")
			start := o.at(oceanPoint(o, "sortie", "0.25,0.49", false))
			if !g.P[pid].Defeated {
				for _, e := range g.spawnGroup(pid, 38, 6, int(start.X), int(start.Y)) {
					v["sortie"+itoa(int(v["riders"]))] = float64(e.ID)
					v["riders"]++
					g.CmdMove(e, p.X, p.Y)
				}
			}
			o.say("기병이 출발했다. 매복지에서 맞이하거나 길 위에서 격파하라.")
		}
		o.mark("trap", at, "매복지 · 2기")
		alive := 0
		for i := 0; i < int(v["riders"]); i++ {
			e := g.E(int(v["sortie"+itoa(i)]))
			if e == nil || e.Owner == g.Human {
				continue
			}
			alive++
			if oceanNear(e, o.at(at), 10) {
				v["lured"] = 1
			}
			if alive == 1 {
				o.mark("riders", oceanCoord(o, fpt{e.X, e.Y}), "구원대 선두")
			}
		}
		if (alive == 0 || v["lured"] > 0) && o.count(at, 9) >= 2 {
			o.complete("o4")
		}
	case 3:
		if v["waves"] >= 5 {
			return
		}
		at := oceanPoint(o, "aid", "0.82,0.53", false)
		o.mark("aid", at, "구호소 · 부상병")
		p := o.at(at)
		wounded := 0
		for _, e := range g.Ents {
			if e.Owner != g.Human || !e.IsMilitary() || !oceanNear(e, p, 8) || e.HP >= e.St.HP*0.8 {
				continue
			}
			e.HP = e.St.HP
			wounded++
		}
		if wounded > 0 {
			if v["ready"] > o.t {
				v["ready"] = math.Min(v["ready"], v["last"]+35)
			} else {
				v["medical"] = 1
			}
			o.say("후송한 전사가 치료를 받았다. 나팔 대기가 단축된다.")
		}
		o.status(Tf("남은 예비대 %d · 나팔 대기 %d초", 5-int(v["waves"]), int(math.Ceil(math.Max(0, v["ready"]-o.t)))))
		if o.t >= v["ready"] {
			q := o.choice("horn"+itoa(int(v["horn"])), "나팔을 울려 교대할까?", "새 무리 투입", "15초 뒤 판단")
			if q > 0 {
				v["horn"]++
				if q == 2 {
					v["ready"] = o.t + 15
					return
				}
				v["waves"]++
				v["last"] = o.t
				v["ready"] = o.t + 90
				if v["medical"] > 0 {
					v["ready"] = o.t + 35
					v["medical"] = 0
				}
				o.act(Reinforce("uu:4 uu2:2", at))
			}
		}
	case 4:
		if o.t < 120 && !o.done("road") && oceanRoute(o, "road", "0.65,0.48", "포병로 · 3기 8초", 7, 3, 8) {
			o.complete("road")
			o.remember("detour", 1)
			pid := o.m.facPID("비야그라의 군대")
			if ai := g.P[pid].AI; ai != nil {
				ai.Passive += 120
			}
			for _, e := range g.Ents {
				if e.Owner == pid && e.IsMilitary() {
					e.ScenarioSlowUntil = 240
				}
			}
			// Delay the first scripted wave, too. The following attack still
			// arrives on schedule, so the delay does not erase every wave.
			for i, ev := range o.m.scn.Evs {
				if ev.Trig == "time" && ev.Every == 120 {
					o.m.fired[i] = 1
				}
			}
			o.say("대포가 길을 잃었다. 다음 싸움에서 우리 전령도 서쪽으로 돌아야 한다.")
		}
	case 5:
		const who = "카우폴리칸의 전령"
		if !o.done("o1") && v["scout"] == 0 && oceanRoute(o, "scout", "0.47,0.76", "퇴로 정찰 · 2기", 8, 2, 5) {
			v["scout"] = 1
			o.act(Reinforce("uu2:4", "0.47,0.76"))
			o.say("정찰병이 산기슭의 호위대를 불렀다.")
		}
		if o.past("detour") > 0 && v["pass"] == 0 {
			at := oceanPoint(o, "pass", "0.3,0.61", false)
			o.mark("pass", at, "전령의 우회로")
			if oceanHere(o, who, at, 9) {
				v["pass"] = 1
			}
			return
		}
		o.mark("exit", "S", "남쪽 퇴로")
		if o.done("o1") && oceanHere(o, who, "S", 10) {
			o.complete("o2")
		}
	}
}

func oceanCarts(o *operation) {
	g, v := o.g, o.v
	switch o.ch {
	case 1:
		if o.done("o1") && o.once("vow") {
			paid := math.Min(400, g.P[g.Human].Res[2])
			g.P[g.Human].Res[2] -= paid
			o.remember("vow", paid)
		}
	case 3:
		if !o.done("o1") {
			return
		}
		c := o.choice("merchant", "어느 마을과 교역할까?", "호숫가 · 황금 의식", "고원 · 소금 교환")
		if c != 0 && o.once("merchant") {
			if c == 1 {
				o.act(Gift(200+o.past("vow"), 0, 0, 0), Reinforce("archer:5", "N"))
			} else {
				o.act(Gift(0, 300, 150, 250), Reinforce("ram:2", "N"))
			}
		}
	case 5:
		if o.once("cartIDs") {
			n := 0
			for _, e := range g.Ents {
				if e.Owner == g.Human && !e.Dead && e.T == EUnit && e.U.ID == 128 && n < 3 {
					n++
					e.Label = "산길 수레 " + itoa(n)
					v["cart"+itoa(n)] = float64(e.ID)
				}
			}
		}
		if v["mode"] == 0 {
			c := o.choice("decoy", "산길 수레 세 대를 어떻게 쓸까?", "세 대 모두 적재", "한 대로 적을 유인")
			if c == 0 {
				return
			}
			v["mode"] = float64(c)
			if c == 2 {
				if e := g.E(int(v["cart3"])); e != nil {
					e.Label = "빈 수레"
					at := o.at("0.35,0.66")
					g.CmdMove(e, at.X, at.Y)
				}
			}
		}
		n := 4 - int(v["mode"])
		o.mark("cache", "산속 은신처", "산속 은신처")
		if n == 2 {
			if e := g.E(int(v["cart3"])); e != nil && o.t <= 120 {
				o.mark("decoy", "빈 수레", "추격 유인")
				if o.t >= v["nextLure"] {
					v["nextLure"] = o.t + 8
					for _, u := range g.Ents {
						if !u.Dead && u.IsMilitary() && u.Owner == o.m.facPID("케사다의 원정대") && !u.Hero && u.In == 0 {
							g.CmdAttackMove(u, e.X, e.Y)
						}
					}
				}
			}
		}
		pending := 0
		for i := 1; i <= n; i++ {
			key := "cart" + itoa(i)
			if v["delivered:"+key] > 0 {
				continue
			}
			e := g.E(int(v[key]))
			if e == nil || e.Owner != g.Human {
				continue
			}
			pending++
			if v["cargo:"+key] == 0 {
				c := o.choice("load"+key, Tf("%d번 수레의 짐은?", i), "피란민", "신전 기록 또는 금")
				if c == 0 {
					continue
				}
				if c == 2 {
					q := o.choice("goods"+key, "무엇을 지킬까?", "신전 기록", "금")
					if q == 0 {
						continue
					}
					c += q - 1
				}
				v["cargo:"+key] = float64(c)
				e.Label = itoa(i) + "번 수레 · " + []string{"", "피란민", "신전 기록", "금"}[c]
			}
			o.mark(key, e.Label, e.Label)
			if oceanNear(e, o.at("산속 은신처"), 10) {
				v["delivered:"+key] = 1
				v["arrived"]++
				pending--
				switch v["cargo:"+key] {
				case 1:
					v["people"] += 6
					o.act(Reinforce("villager:6", "NE"))
				case 2:
					v["texts"] += 3
					o.act(Reveal("케사다의 원정대"), Reinforce("archer:4", "NE"))
				case 3:
					o.act(Gift(0, 0, 400, 0))
				}
			}
		}
		o.status(Tf("적재 수레 %d/%d대 도착 · 최소 2대", int(v["arrived"]), n))
		if v["arrived"] >= 2 {
			o.complete("o1")
		} else if int(v["arrived"])+pending < 2 {
			o.m.lose(g, "온전한 적재 수레가 두 대 미만입니다.")
		}
	}
}

func oceanBay(o *operation) {
	g, v := o.g, o.v
	switch o.ch {
	case 3:
		n := g.countKind(g.Human, BTower)
		for i := 1; i <= min(n, 3); i++ {
			k := "tower" + itoa(i)
			c := o.choice(k, Tf("%d번 망루의 신호를 정하세요.", i), "조수 · 주민선 안내", "적 함대 · 보급 차단")
			if c == 0 {
				return
			}
			if o.once(k) {
				if c == 1 {
					v["tide"]++
				} else {
					v["enemy"]++
				}
			}
		}
		if v["enemy"] >= 2 && o.once("supply") {
			o.act(CutSupply("프랑스 선단"))
			o.remember("raids", 1)
		}
		if v["enemy"] > 0 && v["tide"] > 0 && o.once("civil") {
			o.act(Reinforce("transport:1 villager:5", o.m.scn.AtS))
			o.say("조류가 바뀌는 틈에 프랑스 선단을 지나 주민선이 입항했다.")
			o.remember("families", ternOcean(v["tide"] >= 2, 1, 2))
		}
		if v["tide"] >= 2 && v["enemy"] > 0 {
			o.remember("families", 1)
		}
	case 4:
		if o.past("raids") > 0 && o.once("raids") {
			o.act(CutSupply("우루수미림"), Reveal("파라나푸앙"))
		}
	case 5:
		trade := clampi(int(o.past("families")), 0, 2)
		if v["work"] > 0 {
			return
		}
		c := o.choice("jobs", []string{"농가가 먼저 도착했습니다.", "어민이 피란해 왔습니다.", "뱃목수가 피란해 왔습니다."}[trade], "농지", "어장 또는 카누 작업장")
		if c == 0 {
			return
		}
		if c == 2 {
			q := o.choice("water", "해안의 작업장을 선택하세요.", "어장", "카누 작업장")
			if q == 0 {
				return
			}
			c += q - 1
		}
		v["work"] = float64(c)
		bonus := trade == c-1
		if bonus {
			o.act(Reinforce("villager:4", o.m.scn.AtS))
			o.say("가족들이 익숙한 일터로 돌아왔습니다.")
		}
		switch c {
		case 1:
			o.act(Build("me", "farm", "E"), Build("me", "farm", "E"), Gift(0, 250, 0, 0))
		case 2:
			o.act(Reinforce("fishing:3", "E"), Gift(400, 0, 0, 0))
			oceanDock(o)
		case 3:
			o.act(Reinforce("galley:3", "E"), Gift(0, 250, 0, 0))
			oceanDock(o)
		}
	}
}
func ternOcean(yes bool, a, b float64) float64 {
	if yes {
		return a
	}
	return b
}
func oceanDock(o *operation) {
	g := o.g
	if g.countKind(g.Human, BDock) > 0 {
		return
	}
	p := o.at("home")
	if x, y, ok := g.dockSpotFor(g.Human, int(p.X), int(p.Y)); ok {
		g.PlaceBuilding(g.Human, BDock, x, y, true)
	}
}

// Test adjacency rather than merely counting six unrelated fence sections.
func oceanFence(o *operation) bool {
	p := o.at("home")
	walls := map[Pt]bool{}
	for _, e := range o.g.Ents {
		if e.Owner == o.g.Human && e.T == EBuilding && e.BK == BPalisade && e.Built && oceanNear(e, p, 30) {
			walls[Pt{int(e.X), int(e.Y)}] = true
		}
	}
	for root := range walls {
		queue := []Pt{root}
		delete(walls, root)
		for i := 0; i < len(queue); i++ {
			if len(queue) >= 6 {
				return true
			}
			a := queue[i]
			for x := -1; x <= 1; x++ {
				for y := -1; y <= 1; y++ {
					b := Pt{a.X + x, a.Y + y}
					if walls[b] {
						queue = append(queue, b)
						delete(walls, b)
					}
				}
			}
		}
	}
	return false
}
func oceanSaga(o *operation) {
	g, v := o.g, o.v
	p := g.P[g.Human]
	switch o.ch {
	case 1:
		if o.done("o1") && !o.done("dry") && o.choice("dry", "식량을 말려 다음 항해에 쓸까?", "식량 250 비축", "이번 겨울에 사용") == 1 {
			if p.Res[0] < 250 {
				o.status("비축할 식량 250을 확보하세요.")
				return
			}
			p.Res[0] -= 250
			o.remember("dry", 250)
			o.complete("dry")
		}
	case 2:
		if n := o.past("dry"); n > 0 && o.once("rations") {
			o.act(Gift(n, 0, 0, 0), Reinforce("galley:2", o.m.scn.AtS))
		}
		if o.done("o1") && v["inlet"] == 0 {
			for i, at := range []string{"0.56,0.3", "0.75,0.55"} {
				if oceanBoats(o, "bay"+itoa(i), at, []string{"좁은 만", "넓은 만"}[i], 1, 3) {
					v["inlet"] = float64(i + 1)
					o.remember("inlet", v["inlet"])
					o.say("정박지를 항해록에 남겼다.")
					break
				}
			}
		}
	case 3:
		if o.past("inlet") == 0 {
			return
		}
		q := o.choice("anchor", "겨울 전에 어느 만에 정박할까?", "좁은 만 · 상륙 지연", "넓은 만 · 전투선 증강")
		if q > 0 && o.once("berth") {
			if q == 1 {
				if o.t < 60 {
					for i, e := range o.m.scn.Evs {
						if e.Trig == "time" && e.Every == 60 {
							o.m.fired[i] = 1
						}
					}
				}
				if ai := g.P[o.m.facPID("스크렐링")].AI; ai != nil {
					ai.Passive += 60
				}
			} else {
				o.act(Reinforce("galley:3", "W"))
			}
			if o.past("inlet") == float64(q) {
				o.act(Gift(250, 250, 0, 0))
				o.say("먼저 정찰한 만에서 월동 물자를 찾았습니다.")
			}
		}
	case 4:
		if !o.done("o1") {
			return
		}
		if !o.done("o2") {
			fence := oceanFence(o)
			o.status(Tf("붉은 천 %d · 젖 %d · 목책 %s", int(v["cloth"]), int(v["milk"]), ternS(fence, "완성", "6칸 필요")))
			if o.t < v["tradeAt"] {
				o.status(Tf("교역선 귀항까지 %d초", int(math.Ceil(v["tradeAt"]-o.t))))
				return
			}
			n := int(v["cloth"] + v["milk"])
			k := "trade" + itoa(n)
			c := o.choice(k, "세 번 왕복하며 두 상품을 모두 실어 보내세요.", "붉은 천 · 목재 80", "젖 · 식량 80")
			if c == 0 {
				return
			}
			if n >= 2 && ((c == 1 && v["milk"] == 0) || (c == 2 && v["cloth"] == 0)) {
				delete(v, "choice:"+k)
				o.status("아직 보내지 않은 상품을 고르세요.")
				return
			}
			resource := 2 - c
			if p.Res[resource] < 80 {
				o.status(ternS(c == 1, "목재", "식량") + " 80이 필요합니다.")
				return
			}
			p.Res[resource] -= 80
			if c == 1 {
				v["cloth"]++
			} else {
				v["milk"]++
			}
			p.Res[2] += 200
			v["tradeAt"] = o.t + 30
			if n < 2 {
				return
			}
			if fence {
				// o2 normally fires a betrayal. Peaceful merchants never trigger it,
				// including when the save is subsequently restored.
				v["peace"] = 1
				o.m.complete(g, o.m.objIndex("o2"))
				o.act(MakeAlly("스크렐링 교역지"))
				o.m.show(g, o.m.objIndex("o3"))
				o.m.complete(g, o.m.objIndex("o3"))
				o.complete("boats")
				return
			}
			o.complete("o2")
		}
		if v["peace"] > 0 || o.done("boats") {
			return
		}
		if o.once("fleet") {
			o.act(Reinforce("transport:2 villager:4", "W"))
		}
		aboard := 0
		ships := 0
		for _, e := range g.Ents {
			if e.Dead || e.Owner != g.Human || !e.IsShip() || e.U.Int != "troop_ferry" {
				continue
			}
			ships++
			if ships == 1 {
				o.mark("ferry", oceanCoord(o, fpt{e.X, e.Y}), "피난 수송선")
			}
			for _, id := range e.Inside {
				if u := g.E(id); u != nil && u.IsVillager() && u.Owner == g.Human {
					aboard++
				}
			}
		}
		o.status(Tf("피난 주민 승선 %d/3명", aboard))
		if aboard >= 3 {
			o.complete("boats")
		}
		if ships == 0 && o.t >= v["ferryAt"] {
			o.act(Reinforce("transport:1", "W"))
			v["ferryAt"] = o.t + 60
		}
	}
}
