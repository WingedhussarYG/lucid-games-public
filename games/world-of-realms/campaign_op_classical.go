package main

import (
	"math"
)

// 고대 원정. 기존 역사 기록은 남기되 승리 조건이 바뀐 전투는
// 종전 사건까지 함께 교체해 다른 결말의 대사가 섞이지 않게 한다.
func configureClassical(ci, ch int, s *Scn) {
	reset := func(order, tip string) {
		s.Brief = []string{s.Brief[0], order}
		s.Guide = []string{order, tip}
		s.Objs = nil
		s.Evs = nil
	}
	switch ci*100 + ch {
	case 6201, 6204:
		s.Tip("나일강 수위가 90초마다 변합니다. 물이 빠지면 밭, 불어나면 채석장의 운송량이 늘어납니다.")
		if ch == 4 {
			s.Opt("festival", "완공 때 식량 300을 남겨 마을 축제 열기", "event")
		}
	case 6302:
		s.Obj("canals", "우루크와 우르의 전후 처리 결정, 군량 300 확보", "event").Then("o2")
		s.Objs[2].After = "canals"
		s.Tip("도시마다 조공이나 운하를 고르세요. 운하를 복구하면 도시당 식량 150이 뱃길로 도착합니다.")
	case 6402:
		s.Obj("cross", "충차 정비 또는 유프라테스 강행 도하", "event").Then("o1")
		s.Objs[1].After = "cross"
		s.Guide = []string{"알레포가 함락되면 충차를 수리하거나 버릴 수 있습니다.", "정비에 40초가 걸리며 적이 증원됩니다. 장비를 버리면 방비가 약한 틈을 타 기습합니다."}
	case 6403:
		s.Objs[1].Text = "투시라타의 투항을 받거나 격파"
		s.Tip("나루를 정찰하고 왕이 강을 건너기 전에 투항을 권하거나, 병력 5기로 나루를 20초간 막아 호위를 해산하세요.")
	case 6404:
		s.Tip("레 사단을 물리치면 전차를 수습하거나 강가의 퇴로를 점거하세요. 약탈한 전차는 한동안 역습을 막을 수 없습니다.")
	case 6502:
		s.Opt("rescue", "처음 150초 안에 레 사단 구출, 진영으로 복귀", "event").Tip("서쪽에 3기를 보내 레 사단을 구하세요. 늦어지면 강둑에 창병을 배치합니다.")
	case 6604:
		s.Tip("인장을 가진 사자를 반란군 쪽으로 보내세요. 먼저 사면을 받는 지역은 항복하고 다른 곳에 병력이 집결합니다.")
		s.Objs[1].Text = "바빌론에 사면장을 전하거나 진지 파괴"
		s.Objs[2].Text = "메디아에 사면장을 전하거나 진지 파괴"
	case 6701:
		s.Obj("run", "중장보병의 귀환 행군 방식 결정", "event").Then("o1")
		s.Objs[1].After = "run"
		s.Tip("적 진지가 무너지면 함대가 아테네로 향합니다. 갑옷을 벗으면 이동 속도가 오르고 방어력이 낮아집니다.")
	case 6702:
		s.Objs[1].Text = "동맹 부대 두 곳에 철수 신호를 보내고 후위와 남쪽 길로 탈출"
		s.Objs[1].Kind = "event"
		s.Objs[1].Args = nil
		s.Opt("rear", "후위대 5기 이상 생환", "event")
		s.Guide = []string{"2분과 5분에 동맹군을 먼저 철수시키거나 마지막까지 남겨 두세요. 10분에 남은 부대도 철수합니다.", "남쪽으로 레오니다스와 잔존 전투 병력 2기 이상을 모으세요. 전우를 5기 이상 구하면 추가 공적을 얻습니다."}
	case 6703:
		s.Facs[1].Passive = 300
		s.Tip("함선 한 척을 해협으로 보내 선두를 꾀어내세요. 70초 안에 선두를 격침하면 후속 함대가 돌아섭니다.")
	case 6706:
		s.Tip("패색이 짙으면 부상병 3명을 서항에 집결시키고 함선 4척을 대피시켜 철수하세요. 공성을 끝내지 않아도 다음 장을 엽니다.")
	case 6801:
		s.Tip("필리포스를 고개로 후퇴시키고 알렉산드로스와 기병 3기를 선택한 틈으로 보내면 적군의 연락이 끊깁니다.")
	case 6802:
		reset("강을 건너 상류에 고립된 기병을 구하고 두 부대를 합류시켜라.", "여울을 먼저 통과한 다음 상류에서 4기로 10초간 길을 지키세요. 기병 합류 후 하류로 돌아오세요.")
		s.Obj("ford", "여울로 병력 6기 도하", "event").Obj("rescue", "상류에서 고립된 기병 구출", "event").Then("ford").Obj("return", "하류에 알렉산드로스와 기병대장 집결", "event").Then("rescue").Opt("o3", "스피트리다테스 격파", "kill", "스피트리다테스")
	case 6803:
		reset("해안 평야를 따라 보급 수레를 호위하고 다리우스의 친위대를 무너뜨려라.", "수레 셋 중 둘이 도착해야 합니다. 둘 이상 잃으면 실패합니다.")
		s.Obj("convoy", "해안 보급소로 수레 2대 동시 호위", "event").Obj("o3", "친위대 진지 파괴", "destroy", "다리우스의 친위대", "barracks").Then("convoy").Opt("o2", "다리우스 3세 격파", "kill", "다리우스 3세")
	case 6804:
		s.Tip("온전한 선착장에 함선 둘을 붙이고 다른 선착장들을 봉쇄하세요. 교섭이 40초간 이어지면 항복을 받습니다.")
	case 6805:
		s.Tip("중앙을 4초간 비웠다가 8기 이상으로 닫으세요. 기병이 옆길을 통해 군기를 빼앗으면 본진이 남아도 승리합니다.")
	case 6806:
		s.Facs[0].Passive = 140
		s.Objs[0].Text = "대군의 진지를 파괴하거나 포로스 생포"
		s.Objs[1].Text = "포로스를 생포해 동맹을 맺거나 격파"
		s.Evs = nil
		s.Guide = []string{"45초마다 불을 피울 곳을 바꾸세요. 서로 다른 곳 두 군데로 코끼리를 유인할 수 있습니다.", "포로스 주변 호위대가 3기 이하면 5기로 에워싸 투항과 동맹을 받아 냅니다. 실패하면 진지를 부수고 왕을 격파하세요."}
	case 6904:
		s.Tip("토살리 민가 중 표지로 지정된 집을 살리면 다음 장의 구호소가 됩니다.")
	case 6905:
		s.Tip("칼링가에서 잃은 마을은 직접 재건해야 합니다. 살아남은 마을에는 이미 신전 한 채가 있습니다.")
	case 7001:
		s.Tip("로마 수송선이 번갈아 양쪽 포구에 들어옵니다. 병력 3기로 하역지를 장악하면 징발하거나 불태울 수 있습니다.")
	case 7003:
		reset("알프스의 길을 열고 한니발과 전투 병력 8기를 겨울 야영지로 모아라.", "군량 400을 내거나 공병을 절벽으로 보내 35초간 길을 고치세요. 겨울 식량 300을 남기세요. 수루스가 살아 있으면 다음 전투에 합류합니다.")
		s.Res(850, 200, 100, 50).Obj("pass", "통행료를 내거나 공병으로 절벽길 복구", "event").Obj("camp", "겨울 식량 300과 한니발, 전투 병력 8기 집결", "event").Then("pass").Opt("surus", "전상병 수루스 생존", "event")
		s.On("camp", Say("한니발", "눈이 깊어지기 전에 천막을 친다. 낙오한 이들의 몫까지 불을 피워라."))
	case 7006:
		s.Tip("첫 번째와 두 번째 후위대를 순서대로 물리세요. 먼저 빠진 병종이 마지막 길목에서 한니발을 돕습니다.")
	case 7103:
		s.Opt("ferry", "나루에 병력 4기를 15초간 배치해 배 확보", "event")
	case 7104:
		s.Objs[0].Text = "항복파와 직접 협상하거나 거처 파괴"
		s.Tip("성기를 회담장에 보내면 주민을 대피시킬 수 있습니다. 패수의 나룻배가 있으면 고립된 구역으로 식량을 보냅니다.")
	case 7203:
		s.Tip("수행원 셋을 남겨 추격대를 홍문으로 유인하거나 전원을 데리고 떠나세요.")
	case 7205:
		s.Objs[1].Text = "조나라 성채를 파괴하거나 빈 적진에 한의 깃발 꽂기"
		s.Evs = nil
		s.Tip("적 주력 6기 이상이 강가에 모이고 성채의 수비가 4기 이하일 때 별동대 3기로 깃발을 바꿀 수 있습니다.")
	case 7303:
		for _, ob := range s.Objs[:4] {
			ob.Text += " 또는 동맹 체결"
		}
		s.Tip("쿠줄라를 먼저 보낸 한 곳과 동맹을 맺습니다. 동맹에 따라 이듬해 철수길이 달라집니다.")
	case 7304:
		s.Res(1000, 0, 0, 0)
		s.Objs[0].Text = "반초의 성을 함락하거나 군량 250 이상 남기고 철수"
		s.Tip("군량은 10초마다 10씩 줄어듭니다. 성 밖까지 장군을 보낸 뒤 동맹이 연 길목을 거쳐 본진에 돌아오면 사절을 교환합니다.")
	case 7401:
		reset("몸값을 들고 가는 배로 항로를 정찰하고 인질선과 해적의 기함을 가려내라.", "몸값을 전한 뒤 인질선을 먼저 확인하고 기함을 갤리선 둘로 포위하세요. 우두머리를 데리고 출발 항구로 돌아오면 됩니다.")
		s.Neutral("해상 교섭선", "phoenicia", "0.65,0.70", "none", "").Static().LocalTruce("해적 소굴")
		s.Obj("ransom", "몸값을 실은 배를 해적과의 접선지로 보내기", "event").Obj("hostage", "인질선 확인", "event").Then("ransom").Obj("capture", "기함을 포위해 우두머리 생포", "event").Then("hostage").Obj("return", "포로를 태운 배의 귀환", "event").Then("capture")
	case 7403:
		s.UnitsS += " villager:5"
		s.Guide = []string{"90초마다 좌초 위험 지점이 바뀝니다. 목재 100을 추가로 모으면 선단을 수리합니다.", "내륙에 정찰병 3기를 보내 인질을 교환한 뒤 선박을 수리하면 요새를 쳐부술 필요가 없습니다."}
		s.Objs[1].Text = "요새 파괴 또는 선단 수리 후 인질 교환"
	case 7404:
		reset("세 보급로를 끊고 구원군이 성에 닿지 못하게 하라. 베르킨게토릭스를 살려 항복을 받아야 한다.", "표지마다 중심을 지나도록 동서로 5칸짜리 목책이나 석벽을 이으세요. 틈이 나거나 원군이 통과하면 식량이 다시 늘어납니다.")
		s.UnitsS += " villager:10"
		s.Facs[0].NoAI = true
		s.Facs[1].Passive = -1
		s.Obj("ring", "세 보급로를 성벽으로 봉쇄", "event").Obj("hunger", "구원군을 차단해 성내 군량 소진", "event").Then("ring").Obj("surrender", "베르킨게토릭스의 항복을 받기", "event").Then("hunger")
	case 7406:
		s.Tip("원하는 순간 예비대를 투입하세요. 너무 이르면 기병이 돌아오고 늦으면 궁수가 무너집니다. 적 기병을 흩은 뒤 항복을 받는 방법도 있습니다.")
	case 7501:
		s.Tip("장인들이 만든 검을 수군이나 육군 씨족에 하사하면 마지막 전투에서 해당 병력을 지원합니다.")
	}
}

func classicalNear(o *operation, at string, r float64, e *Ent) bool {
	if e == nil || e.Dead || e.In != 0 {
		return false
	}
	p := o.at(at)
	return math.Hypot(p.X-e.CX(), p.Y-e.CY()) <= r
}
func classicalUnits(o *operation, pid int, at string, r float64, keep func(*Ent) bool) []*Ent {
	var out []*Ent
	var p fpt
	if at != "" {
		p = o.at(at)
	}
	for _, e := range o.g.Ents {
		if e.Owner == pid && !e.Dead && e.In == 0 && e.T == EUnit && (at == "" || math.Hypot(p.X-e.X, p.Y-e.Y) <= r) && (keep == nil || keep(e)) {
			out = append(out, e)
		}
	}
	return out
}
func classicalShip(e *Ent) bool  { return e.IsShip() }
func classicalTroop(e *Ent) bool { return !e.Hero && e.IsMilitary() && !e.IsShip() }
func classicalChoose(o *operation, k, p, a, b string) int {
	if o.v[k] != 0 {
		return 0
	}
	d := o.choice(k, p, a, b)
	if d != 0 {
		o.v[k] = float64(d)
	}
	return d
}
func classicalMove(o *operation, es []*Ent, to string, n int) int {
	p := o.at(to)
	cnt := 0
	for _, e := range es {
		if cnt >= n {
			break
		}
		o.g.CmdMove(e, p.X, p.Y)
		cnt++
	}
	return cnt
}
func classicalPin(o *operation, k, at, label string) string {
	z := classicalZone(o, k, at, false)
	o.mark(k, z, label)
	return z
}
func classicalSea(o *operation, k, at, label string) string {
	z := classicalZone(o, k, at, true)
	o.mark(k, z, label)
	return z
}

func tickClassical(o *operation) {
	g, v, t := o.g, o.v, o.t
	h := g.Human
	p := g.P[h]
	switch o.ci*100 + o.ch {
	case 6201, 6204:
		flood := int(t/90)%2 == 1
		effect := "갈수기 · 밭마다 식량 20"
		k, res := BFarm, 0
		if flood {
			effect = "범람기 · 채석장마다 석재 20"
			k, res = BMining, 3
		}
		o.status(Tf("%s / 15초 · 수위 변화까지 %d초", effect, 90-int(t)%90))
		if t >= v["harvest"]+15 {
			p.Res[res] += 20 * float64(min(8, g.countKind(h, k)))
			v["harvest"] = t
		}
		if o.ch == 4 && g.countKind(h, BWonder) > 0 && o.once("festival") && p.Res[0] >= 300 {
			o.complete("festival")
			o.say("일꾼들이 마을로 돌아왔습니다. 빵과 맥주를 나누는 축제가 열립니다.")
			o.act(Reinforce("villager:5 bowman:6", o.m.scn.AtS))
		}
	case 6302:
		for i, town := range []string{"우루크", "우르"} {
			if !o.done("o" + itoa(i+1)) {
				return
			}
			switch classicalChoose(o, town, T(town)+T("에서 무엇을 얻을까요?"), "조공 금 250", "운하 복구") {
			case 1:
				o.act(Gift(0, 0, 250, 0))
			case 2:
				v["canal"]++
				o.say("운하의 뱃길이 다시 열렸습니다.")
			}
			if v[town] == 0 {
				return
			}
		}
		if o.once("boats") && v["canal"] > 0 {
			o.act(Gift(150*v["canal"], 0, 0, 0))
			o.say("곡물선이 해안 행군에 쓸 식량을 내렸습니다.")
		}
		if !o.done("canals") && p.Res[0] >= 300 {
			p.Res[0] -= 300
			o.complete("canals")
		}
	case 6402:
		if !o.done("o1") || o.done("cross") {
			return
		}
		switch classicalChoose(o, "crossing", "무너진 성벽 앞에서 충차를 정비할까요?", "정비 40초", "장비 포기, 기습") {
		case 1:
			v["repair"] = t + 40
			o.act(Spawn("바빌론", "bowman:6 chariot:4", "0.62,0.36"))
		case 2:
			for _, e := range classicalUnits(o, h, "", 0, nil) {
				if isRam(e) {
					g.removeQuiet(e)
				}
			}
			o.act(Reinforce("chariot:5 axe:6", "0.54,0.3"))
			o.complete("cross")
		}
		if v["repair"] > 0 {
			if t < v["repair"] {
				o.status(Tf("충차 수리 중 · %d초", int(math.Ceil(v["repair"]-t))))
				return
			}
			for _, e := range classicalUnits(o, h, "", 0, nil) {
				if isRam(e) {
					e.HP = e.St.HP
				}
			}
			o.act(Reinforce("ram:2 stonethrower:2", "0.42,0.15"))
			o.complete("cross")
		}
	case 6403:
		if o.done("o2") || v["dismiss"] > 0 {
			return
		}
		ford := classicalPin(o, "ford", "0.60,0.17", "왕의 나루")
		if t >= 210 && o.once("march") {
			if king := g.byLabel("투시라타"); king != nil {
				classicalMove(o, []*Ent{king}, ford, 1)
			}
		}
		if t < 210 && o.count(ford, 7) > 0 {
			if classicalChoose(o, "peace", "왕이 강을 건너기 전에 사절을 보낼까요?", "투항 권유", "나루 봉쇄") == 1 {
				o.act(MakeAlly("와슈칸니"))
				o.complete("o2")
				return
			}
		}
		if o.hold("block", ford, 7, 5, 20) {
			for _, e := range classicalUnits(o, 2, "", 0, classicalTroop) {
				g.removeQuiet(e)
			}
			v["dismiss"] = 1
			o.say("나루를 막았습니다. 왕실 호위대가 무기를 내려놓고 흩어집니다.")
		}
	case 6404:
		if !o.done("o1") {
			return
		}
		switch classicalChoose(o, "order", "레 사단을 돌파했습니다. 전차대의 다음 명령은?", "낙오 전차 수습", "강가 퇴로 점령") {
		case 1:
			o.act(Reinforce("chariot:6", "0.5,0.3"))
		case 2:
			river := classicalZone(o, "river", "0.35,0.25", false)
			classicalMove(o, classicalUnits(o, h, "", 0, classicalTroop), river, 8)
		}
		if v["order"] == 2 && v["closed"] == 0 {
			river := classicalPin(o, "river", "0.35,0.25", "퇴로 · 5기 12초")
			if o.hold("close", river, 8, 5, 12) {
				v["closed"] = 1
				o.act(CutSupply("나아린 원군"))
			}
		}
		if v["order"] > 0 && t >= 400 && t < 540 {
			if classicalChoose(o, "loot", "진영을 약탈하면 전차가 반격에 늦습니다.", "약탈 후 병력 합류", "전투 대형 유지") == 1 {
				es := classicalUnits(o, h, "", 0, func(e *Ent) bool { return !e.Hero && e.U.ID == unitID(p.Civ, "chariot") })
				n := min(len(es), 6)
				for _, e := range es[:n] {
					g.removeQuiet(e)
				}
				v["offDuty"] = float64(n)
				o.act(Reinforce("bowman:4", o.m.scn.AtS), Gift(200, 0, 250, 0))
			}
		}
		if t >= 650 && v["offDuty"] > 0 {
			o.act(Reinforce("chariot:"+itoa(int(v["offDuty"])), o.m.scn.AtS))
			v["offDuty"] = 0
		}
	case 6502:
		if o.done("rescue") {
			return
		}
		if t < 150 && v["found"] == 0 {
			at := classicalPin(o, "ra", "0.31,0.24", "레 사단 생존자")
			if o.count(at, 7) >= 3 {
				o.unit("bowman", at, "레 사단 전차병")
				v["found"] = 1
			}
			return
		}
		if v["found"] == 1 && g.byLabel("레 사단 전차병") != nil {
			o.mark("camp", "home", "전차병 귀환")
			if classicalNear(o, "home", 9, g.byLabel("레 사단 전차병")) {
				o.complete("rescue")
				o.act(Reinforce("chariot:5 chariotarcher:4", o.m.scn.AtS))
			}
		} else if o.once("spears") {
			o.act(Reinforce("hoplite:7", "0.43,0.24"))
			o.say("생존자 구출에 실패했습니다. 창병이 강둑을 지킵니다.")
		}
	case 6604:
		if !o.done("o1") || v["seal"] > 0 {
			return
		}
		if o.once("royal") {
			o.unit("cav", o.m.scn.AtS, "왕실 인장 사자")
		}
		for i, fac := range []string{"바빌론 반란군", "메디아 반란군"} {
			if o.done("o"+itoa(i+2)) || g.byLabel("왕실 인장 사자") == nil {
				continue
			}
			o.mark(fac, fac, "왕명과 사면장")
			if classicalNear(o, fac, 12, g.byLabel("왕실 인장 사자")) {
				o.act(MakeAlly(fac))
				if i == 0 {
					o.act(Spawn("메디아 반란군", "cav:7 harcher:4", "0.70,0.12"))
				} else {
					o.act(Spawn("바빌론 반란군", "hoplite:5 bowman:3", "0.62,0.38"))
				}
				v["seal"] = 1
				o.complete("o" + itoa(i+2))
				return
			}
		}
	case 6701:
		if !o.done("o1") {
			return
		}
		if o.once("sail") {
			v["arrive"] = t + 40
			o.act(Spawn("마라톤의 페르시아 진지", "warship:3", "0.36,0.59"))
			classicalMove(o, classicalUnits(o, 2, "", 0, classicalShip), "0.2,0.6", 3)
		}
		for _, e := range classicalUnits(o, 2, "", 0, classicalShip) {
			o.mark("fleet", classicalPos(g, e.X, e.Y), "아테네로 향하는 적 함대")
			break
		}
		if classicalChoose(o, "armor", "아테네를 향해 진군합니다. 갑옷은?", "버리고 달린다", "갑옷 유지") > 0 {
			o.complete("run")
		}
		if v["armor"] == 1 {
			for _, e := range classicalUnits(o, h, "", 0, nil) {
				if e.U.ID != unitID(p.Civ, "hoplite") && !e.Hero {
					continue
				}
				e.ArmorUntil57 = t + 3
				e.ArmorLoss57 = 3
				base := entStats(p, e).Spd
				if e.St.Spd < base*1.34 {
					boost := *e.St
					boost.Spd = base * 1.35
					e.St = &boost
				}
			}
		}
		if t >= v["arrive"] && o.once("landing") {
			o.act(Wave("마라톤의 페르시아 진지", "bowman:6 cav:3", "0.20,0.60"))
		}
	case 6702, 7006:
		classicalRear(o)
	case 6703:
		if v["bait"] == 0 {
			point := classicalSea(o, "strait", "0.405,0.6", "미끼 함선")
			if len(classicalUnits(o, h, point, 5, classicalShip)) > 0 {
				v["bait"] = t + .01
				fleet := classicalUnits(o, 2, "", 0, classicalShip)
				if len(fleet) < 2 {
					return
				}
				v["lead"] = float64(fleet[0].ID)
				target := o.at(point)
				for _, e := range fleet[:min(5, len(fleet))] {
					g.CmdAttackMove(e, target.X, target.Y)
				}
			}
		} else if v["lead"] > 0 {
			lead := g.E(int(v["lead"]))
			if t-v["bait"] >= 70 {
				if o.once("trap") {
					o.act(Attack("페르시아 함대"))
					o.say("적의 후속 함대가 퇴로를 막습니다.")
				}
			} else if lead != nil && !lead.Dead {
				o.mark("lead", classicalPos(g, lead.X, lead.Y), "선두함")
				o.status(Tf("봉쇄까지 %d초", int(70+v["bait"]-t)))
			} else if o.once("withdraw") {
				classicalMove(o, classicalUnits(o, 2, "", 0, classicalShip), "0.7,0.55", 100)
				o.act(MakeAlly("페르시아 함대"))
				o.complete("o1")
			}
		}
	case 6706:
		if o.once("wounded") {
			for i := 1; i <= 4; i++ {
				if e := o.unit("hoplite", o.m.scn.AtS, "부상병 "+itoa(i)); e != nil {
					e.HP *= .55
				}
			}
		}
		haven := classicalPin(o, "port", "0.54,0.86", "서항 · 부상병 3명")
		bay := classicalSea(o, "bay", "0.54,0.89", "서항 · 선박 4척")
		n := 0
		for i := 1; i <= 4; i++ {
			if classicalNear(o, haven, 9, g.byLabel("부상병 "+itoa(i))) {
				n++
			}
		}
		if n >= 3 && len(classicalUnits(o, h, bay, 10, classicalShip)) >= 4 && classicalChoose(o, "limited", "부상병과 선단이 모였습니다.", "철수 · 제한적 성공", "공성 계속") == 1 {
			o.m.victory(g, "부상병과 선단을 지켜 시칠리아에서 철수했습니다.")
		}
	case 6801, 6802, 6803, 6804, 6805, 6806:
		classicalAlexander(o)
	case 6904:
		if o.once("house") {
			for _, e := range g.Ents {
				if e.Owner == 2 && e.T == EBuilding && e.BK == BHouse && !e.Dead {
					v["house"] = float64(e.ID)
					break
				}
			}
			if v["house"] == 0 {
				if e := g.placeNear(2, BHouse, int(.66*float64(g.Map.W)), int(.34*float64(g.Map.W)), 5, 20, true); e != nil {
					v["house"] = float64(e.ID)
				}
			}
		}
		if e := g.E(int(v["house"])); e != nil && !e.Dead {
			o.mark("house", classicalPos(g, e.X, e.Y), "토살리 · 구호 마을")
			o.remember("village", 1)
		} else {
			o.remember("village", 0)
		}
	case 6905:
		if o.once("relief") && o.past("village") > 0 {
			at := o.at("home")
			if g.placeNear(h, BMonastery, int(at.X), int(at.Y), 5, 26, true) != nil {
				o.say("토살리 주민들이 첫 구호소를 마련했습니다.")
			} else {
				o.act(Gift(0, 300, 200, 0))
			}
		}
	case 7001:
		if v["ship"] == 0 {
			v["ship"] = 60
		}
		if t < v["ship"] || o.done("o3") {
			return
		}
		index := int(v["voyage"])
		port := []string{"0.60,0.72", "0.75,0.8"}[index%2]
		at := classicalSea(o, "port"+itoa(index%2), port, "로마 수송선")
		if int(v["unloaded"]) == index {
			pos := o.at(at)
			if g.Map.Passable(int(pos.X), int(pos.Y), true) {
				if e := g.SpawnUnit(3, 545, pos.X, pos.Y); e != nil {
					e.Label = "로마 곡물 수송선"
					v["grainShip"] = float64(e.ID)
				}
			}
			v["unloaded"]++
		}
		d := 0
		if v["grainShip"] > 0 && g.E(int(v["grainShip"])) == nil {
			d = 3
		} else if o.count(at, 10) >= 3 {
			d = classicalChoose(o, "load"+itoa(index), "하역지를 장악했습니다.", "보급선 징발", "포구에 방화")
		}
		if d != 0 || t > v["ship"]+80 {
			v["voyage"]++
			v["ship"] = t + 100
			if e := g.E(int(v["grainShip"])); e != nil {
				if d == 1 {
					g.convertOwner(e, h)
					e.Label = "징발한 곡물선"
				} else {
					g.removeQuiet(e)
				}
			}
			delete(v, "grainShip")
			if d == 3 {
				o.say("수송선이 침몰했습니다. 이번 증원은 없습니다.")
				return
			}
			if d == 1 {
				o.act(Gift(350, 0, 0, 0))
			} else if d == 2 {
				v["ship"] += 150
				o.say("포구가 불타 다음 수송이 150초 늦어집니다.")
			} else {
				o.act(Wave("로마 보급 진지", "legion:4 bowman:3", port))
			}
		}
	case 7003:
		classicalAlps(o)
	case 7004:
		if o.once("surus") && o.past("surus") > 0 {
			o.unit("warele", o.m.scn.AtS, "전상병 수루스")
			o.act(Reinforce("warele:2", o.m.scn.AtS))
			o.say("알프스를 넘은 수루스가 동료들을 이끌고 왔습니다.")
		}
	case 7103, 7104, 7203, 7205, 7303, 7304, 7501, 7504:
		classicalEast(o)
	case 7401, 7403, 7404, 7406:
		classicalCaesar(o)
	}
}

func classicalRear(o *operation) {
	g, t, v := o.g, o.t, o.v
	sparta := o.ci == 67
	out := "0.08,0.5"
	deadline := 480.
	if sparta {
		out = "0.15,0.62"
		deadline = 600
	}
	end := classicalZone(o, "refuge", out, false)
	if o.once("allies") {
		for i, key := range []string{"cav", "javelin"} {
			if sparta {
				key = []string{"hoplite", "bowman"}[i]
			}
			for n := 0; n < 4; n++ {
				if e := o.unit(key, o.m.scn.AtS, "후위 "+itoa(i+1)+"대 "+itoa(n+1)); e != nil {
					v["rear"+itoa(i*4+n)] = float64(e.ID)
				}
			}
		}
	}
	if t >= 120 && t < deadline && v["first"] == 0 {
		a, b := "기병 먼저", "투창병 먼저"
		if sparta {
			a, b = "중장보병 먼저", "궁병 먼저"
		}
		classicalChoose(o, "first", "어느 부대부터 철수시킬까요?", a, b)
	}
	if t >= 300 && t < deadline && v["first"] != 0 {
		classicalChoose(o, "second", "나머지 부대도 물릴까요?", "지금 철수", "끝까지 엄호")
	}
	if t >= deadline || v["first"] != 0 {
		o.mark("exit", end, "후위 집결지")
	}
	for i := 0; i < 2; i++ {
		if t < deadline && int(v["first"]) != i+1 && v["second"] != 1 {
			continue
		}
		for n := 0; n < 4; n++ {
			if e := g.E(int(v["rear"+itoa(i*4+n)])); e != nil && e.In == 0 {
				if classicalNear(o, end, 8, e) {
					// Record arrival only after the unit actually reaches the evacuation point.
					if v["safe"] == 0 {
						v["lead"] = float64(i + 1)
					}
					v["safe"]++
					g.removeQuiet(e)
				} else if e.Ord != OMove {
					classicalMove(o, []*Ent{e}, end, 1)
				}
			}
		}
	}
	o.status(Tf("후위 선발대 %d/8명 철수", int(v["safe"])))
	if sparta && o.done("o1") {
		n := len(classicalUnits(o, g.Human, end, 9, classicalTroop)) + int(v["safe"])
		if n >= 5 {
			o.complete("rear")
		}
		if n >= 2 && classicalNear(o, end, 9, g.byLabel("레오니다스")) {
			o.complete("o2")
		}
		if len(classicalUnits(o, g.Human, "", 0, classicalTroop))+int(v["safe"]) < 2 {
			o.m.lose(g, "후위를 지킬 병사가 남지 않았습니다.")
		}
	} else if !sparta && t >= 400 && v["safe"] > 0 && o.once("rally") {
		units := "cav:5"
		if v["lead"] == 2 {
			units = "javelin:9"
		}
		o.act(Reinforce(units, "0.19,0.5"))
		o.say("먼저 빠져나간 후위가 길목을 확보했습니다.")
	}
}

func classicalAlps(o *operation) {
	g, t, v := o.g, o.t, o.v
	p := g.P[g.Human]
	if !o.done("pass") {
		if p.Res[0] < 400 && v["route"] == 0 {
			v["route"] = 2
		}
		if classicalChoose(o, "route", "산악 부족이 곡물을 요구합니다.", "통행료 식량 400", "공병으로 우회") == 1 {
			if p.Res[0] >= 400 {
				p.Res[0] -= 400
				o.act(MakeAlly("알로브로게스 산채"))
				o.complete("pass")
			} else {
				v["route"] = 2
			}
		}
		if v["route"] == 2 {
			if o.once("engineers") {
				for i := 1; i <= 3; i++ {
					o.unit("villager", o.m.scn.AtS, "원정 공병 "+itoa(i))
				}
				o.say("공병을 절벽으로 보내십시오. 공병을 모두 잃으면 전투병 6기가 대신합니다.")
			}
			point := classicalPin(o, "cliff", "0.24,0.19", "절벽길 복구")
			workers := len(classicalUnits(o, g.Human, point, 7, func(e *Ent) bool { return e.IsVillager() }))
			if workers >= 1 || len(classicalUnits(o, g.Human, point, 7, classicalTroop)) >= 6 {
				if _, ok := v["started"]; !ok {
					v["started"] = t
				}
				left := math.Max(0, 35-(t-v["started"]))
				o.status(Tf("절벽길 복구 · %.0f초", math.Ceil(left)))
				if left <= 0 {
					o.complete("pass")
					o.act(CutSupply("알로브로게스 산채"), Reinforce("hoplite:4", point))
					o.say("길을 열고 후방의 보병을 통과시켰습니다.")
				}
			} else {
				delete(v, "started")
			}
			if t >= 80 && o.once("raiders") {
				o.act(Wave("알로브로게스 산채", "axe:4 slinger:3", "0.26,0.11"))
			}
		}
		return
	}
	camp := classicalPin(o, "winter", "0.60,0.22", "겨울 야영지")
	soldiers := len(classicalUnits(o, g.Human, camp, 10, classicalTroop))
	o.status(Tf("병력 %d/8 · 겨울 식량 %d/300", soldiers, int(p.Res[0])))
	if len(classicalUnits(o, g.Human, "", 0, classicalTroop)) < 8 && g.townCenter(g.Human) == nil && len(classicalUnits(o, g.Human, "", 0, func(e *Ent) bool { return e.IsVillager() })) == 0 {
		o.m.lose(g, "겨울을 버틸 병력이 부족합니다.")
		return
	}
	if soldiers >= 8 && p.Res[0] >= 300 && classicalNear(o, camp, 10, g.byLabel("한니발")) {
		if g.byLabel("전상병 수루스") != nil {
			o.complete("surus")
			o.remember("surus", 1)
		}
		o.complete("camp")
	}
}

func classicalAlexander(o *operation) {
	g, t, v := o.g, o.t, o.v
	h := g.Human
	switch o.ch {
	case 1:
		if o.once("horse") {
			o.act(Reinforce("cav:5", o.m.scn.AtS))
		}
		if classicalChoose(o, "flank", "필리포스가 후퇴합니다. 어디를 찌를까요?", "테바이 측면", "아테네 측면") > 0 {
			if e := g.byLabel("필리포스 2세"); e != nil {
				classicalMove(o, []*Ent{e}, classicalZone(o, "hill", "0.22,0.34", false), 1)
			}
		}
		if v["flank"] > 0 {
			hill := classicalPin(o, "hill", "0.22,0.34", "필리포스 후퇴")
			side := classicalPin(o, "gap", []string{"0.16,0.59", "0.30,0.57"}[int(v["flank"])-1], "기병 돌파")
			horse := classicalUnits(o, h, side, 9, func(e *Ent) bool { return !e.Hero && (e.U.ID == aCavalry || e.U.ID == unitID(g.P[h].Civ, "uu")) })
			if len(horse) >= 3 && classicalNear(o, side, 9, g.byLabel("알렉산드로스")) && classicalNear(o, hill, 8, g.byLabel("필리포스 2세")) {
				o.m.victory(g, "전령이 끊기고 고립된 양익이 무너졌습니다.")
			}
		}
	case 2:
		if !o.done("ford") {
			if o.count(classicalPin(o, "ford", "0.78,0.22", "여울 · 6기"), 8) >= 6 {
				o.complete("ford")
			}
		} else if !o.done("rescue") {
			up := classicalPin(o, "up", "0.89,0.13", "상류 기병 · 4기 10초")
			if o.hold("rescue", up, 9, 4, 10) {
				if o.unit("cav", up, "기병대장") != nil {
					o.act(Reinforce("cav:6", up))
					o.complete("rescue")
				}
			}
		} else {
			down := classicalPin(o, "down", "0.75,0.33", "하류 집결지")
			if g.byLabel("기병대장") == nil {
				o.m.lose(g, "상류 기병대장이 전사했습니다.")
				return
			}
			if classicalNear(o, down, 10, g.byLabel("알렉산드로스")) && classicalNear(o, down, 10, g.byLabel("기병대장")) {
				o.complete("return")
			}
		}
	case 3:
		if o.done("convoy") {
			return
		}
		if o.once("carts") {
			for n := 1; n <= 3; n++ {
				o.unit("tradecart", o.m.scn.AtS, "군수 수레 "+itoa(n))
			}
		}
		end := classicalPin(o, "depot", "0.90,0.72", "해안 보급소")
		n, alive := 0, 0
		for i := 1; i <= 3; i++ {
			if e := g.byLabel("군수 수레 " + itoa(i)); e != nil {
				alive++
				if classicalNear(o, end, 9, e) {
					n++
				}
			}
		}
		o.status(Tf("수레 %d/3대 생존 · %d/2대 도착", alive, n))
		if alive < 2 {
			o.m.lose(g, "보급 수레 두 대를 잃었습니다.")
			return
		}
		if n >= 2 {
			o.complete("convoy")
		}
	case 4:
		// Provide a second active harbor when the map only generated one.
		if o.once("ports") && g.countKind(1, BDock) < 2 {
			if x, y, ok := g.harborFor(1, int(float64(g.Map.W)*.21), int(float64(g.Map.W)*.38)); ok {
				g.PlaceBuilding(1, BDock, x, y, true)
			}
		}
		intact, free := false, 0
		for _, b := range g.Ents {
			if b.Dead || b.Owner != 1 || b.T != EBuilding || b.BK != BDock || !b.Built {
				continue
			}
			pos := classicalPos(g, b.CX(), b.CY())
			ships := len(classicalUnits(o, h, pos, 10, classicalShip))
			label := "미봉쇄"
			if ships < 2 {
				free++
				if t >= v["fleet"+itoa(b.ID)]+90 {
					o.act(Wave("티레", "warship:2", pos))
					v["fleet"+itoa(b.ID)] = t
				}
			} else {
				label = "봉쇄"
				if b.HP >= b.St.HP-.1 {
					intact = true
					label = "상단 교섭"
				}
			}
			o.mark("dock"+itoa(b.ID), pos, label)
		}
		if !intact || free != 0 {
			delete(v, "talks")
			return
		}
		if _, ok := v["talks"]; !ok {
			v["talks"] = t
		}
		o.status(Tf("항복 협상 · %.0f초", math.Max(0, 40-t+v["talks"])))
		if t-v["talks"] >= 40 {
			o.act(MakeAlly("티레"))
			o.m.victory(g, "상인들이 배와 도시를 보존하는 조건으로 성문을 열었습니다.")
		}
	case 5:
		if v["line"] == 0 {
			pt := classicalPin(o, "line", "0.57,0.215", "병거 통로")
			n := o.count(pt, 4)
			if n <= 1 && o.foes(pt, 10) > 0 {
				if _, ok := v["open"]; !ok {
					v["open"] = t
				}
				if t-v["open"] >= 4 {
					v["line"] = 1
					o.say("병거가 들어왔습니다. 병력 8기로 통로를 닫으세요.")
				}
			} else {
				delete(v, "open")
			}
		} else if v["line"] == 1 {
			pt := classicalPin(o, "line", "0.57,0.215", "통로 닫기 · 8기")
			if o.hold("line", pt, 8, 8, 6) {
				v["line"] = 2
				o.act(Reinforce("cav:6", "0.57,0.18"))
				for _, e := range classicalUnits(o, 1, pt, 16, nil) {
					e.ScenarioSlowUntil = t + 60
				}
			}
		} else {
			flag := classicalPin(o, "flag", "0.73,0.18", "군기 · 기병 3기")
			if len(classicalUnits(o, h, flag, 7, func(e *Ent) bool { return e.U.ID == unitID(g.P[h].Civ, "cav") })) >= 3 {
				o.m.victory(g, "기병이 왕의 군기를 들고 돌아왔습니다. 다리우스가 퇴각합니다.")
			}
		}
	case 6:
		night := int(t / 45)
		k := "night" + itoa(night)
		if v["diversions"] < 2 {
			d := classicalChoose(o, k, "밤입니다. 어느 쪽 여울에 불을 피울까요?", "상류", "하류")
			if d > 0 && v["fire"] != float64(d) {
				v["fire"] = float64(d)
				v["diversions"]++
				pt := classicalZone(o, k, []string{"0.05,0.38", "0.38,0.26"}[d-1], false)
				classicalMove(o, classicalUnits(o, 1, "포로스", 22, classicalTroop), pt, 15)
				o.act(Reveal(pt))
			}
		}
		if king := g.byLabel("포로스"); king != nil && v["diversions"] >= 2 {
			o.mark("king", "포로스", "포로스 생포")
			guard := len(classicalUnits(o, 1, "포로스", 9, classicalTroop))
			o.status(Tf("호위 %d기 · 3기 이하일 때 5기로 포위", guard))
			if guard <= 3 && o.count("포로스", 9) >= 5 {
				o.act(MakeAlly("포로스의 군대"), Say("포로스", "왕이 왕을 대하듯 나를 대하시오."), Say("알렉산드로스", "그대의 나라를 돌려주겠소. 나와 함께 갑시다."))
				o.complete("o1")
				o.complete("o2")
			}
		}
	}
}

func classicalEast(o *operation) {
	g, t, v := o.g, o.t, o.v
	h := g.Human
	p := g.P[h]
	switch o.ci*100 + o.ch {
	case 7103:
		if !o.done("ferry") {
			ferry := classicalPin(o, "ferry", "0.25,0.46", "나루 · 4기 15초")
			if o.hold("ferry", ferry, 9, 4, 15) {
				o.complete("ferry")
				o.remember("ferry", 1)
				o.say("나룻배를 왕검성으로 보냈습니다.")
			}
		}
	case 7104:
		if o.past("ferry") > 0 && o.once("ferry") {
			o.act(Gift(450, 0, 0, 0), Reinforce("villager:4", "0.30,0.43"))
			o.say("패수에서 구한 나룻배가 고립된 마을에 식량을 내렸습니다.")
		}
		if !o.done("o1") {
			meeting := classicalPin(o, "peace", "0.44,0.51", "대신 회담장")
			if classicalNear(o, meeting, 7, g.byLabel("대신 성기")) && classicalChoose(o, "peace", "항복파가 주민만이라도 내보내자고 합니다.", "주민 대피 허용", "항전") == 1 {
				o.act(MakeAlly("항복파 대신들"), Reinforce("villager:6", meeting))
				o.complete("o1")
				classicalMove(o, classicalUnits(o, h, meeting, 5, func(e *Ent) bool { return e.IsVillager() }), "0.24,0.55", 6)
			}
		}
	case 7203:
		if t < 45 && classicalChoose(o, "decoy", "범증의 추격대를 따돌릴 방법은?", "수행원 셋을 남긴다", "모두 데려간다") == 1 {
			retinue := classicalUnits(o, h, "", 0, classicalTroop)
			n := min(3, len(retinue))
			if n != 0 {
				classicalMove(o, retinue[:n], "0.32,0.38", n)
				for i, e := range classicalUnits(o, 2, "", 0, classicalTroop) {
					g.CmdAttack(e, retinue[i%n])
				}
			}
		}
	case 7205:
		if o.done("o2") {
			return
		}
		bank := classicalPin(o, "bank", "0.58,0.32", "강가로 적 6기 유인")
		camp := classicalPin(o, "empty", "0.50,0.22", "별동대 3기")
		a, b := o.foes(bank, 11), o.foes(camp, 9)
		o.status(Tf("강가의 적 %d/6 · 성채 수비 %d/4", a, b))
		if a >= 6 && b <= 4 && o.count(camp, 8) >= 3 {
			o.say("성채에 한의 붉은 깃발이 올랐습니다!")
			o.complete("o2")
			o.act(MakeAlly("조나라 성채"))
		}
	case 7303:
		if v["friend"] > 0 {
			return
		}
		for i, fac := range []string{"휴밀", "쌍미", "힐돈", "고부"} {
			id := "o" + itoa(i+1)
			if o.done(id) {
				continue
			}
			o.mark(fac, fac, "야브구 회담")
			if classicalNear(o, fac, 10, g.byLabel("쿠줄라 카드피세스")) {
				switch classicalChoose(o, "ally"+id, T(fac)+T("의 제후가 길잡이를 제안했습니다."), "동맹 수락", "거절") {
				case 1:
					v["friend"] = float64(i + 1)
					o.remember("ally", v["friend"])
					o.act(MakeAlly(fac))
					o.complete(id)
					return
				}
			}
		}
	case 7304:
		if t >= v["rations"]+10 {
			p.Res[0] = math.Max(0, p.Res[0]-10)
			v["rations"] = t
		}
		o.status(Tf("철수 필요 군량 %d/250", int(p.Res[0])))
		if p.Res[0] < 250 {
			return
		}
		idx := clampi(int(o.past("ally")), 0, 4)
		road := []string{"0.45,0.45", "0.33,0.57", "0.67,0.40", "0.47,0.68", "0.55,0.54"}[idx]
		at := []string{"0.66,0.69", road, "home"}[int(v["way"])]
		key := "gate" + itoa(int(v["way"]))
		waypoint := classicalPin(o, key, at, []string{"성 밖 교섭", "귀환 길목", "사절 교환"}[int(v["way"])])
		if classicalNear(o, waypoint, 8, g.byLabel("쿠샨 장군 사")) {
			if v["way"] == 2 {
				o.act(MakeAlly("반초의 성"))
				o.m.victory(g, "군량을 남겨 철수했습니다. 뒤따라온 반초의 사절을 맞아 답례 사절을 보냈습니다.")
			} else {
				v["way"]++
				if v["way"] == 2 && idx != 0 {
					o.act(Gift(150, 0, 0, 0))
				}
			}
		}
	case 7501:
		if o.done("cargo") && classicalChoose(o, "sword", "장인이 벼린 첫 검을 누구에게 내립니까?", "항로를 지킬 수군", "고개를 지킬 육군") != 0 {
			o.remember("sword", v["sword"])
		}
	case 7504:
		if o.once("clan") {
			switch o.past("sword") {
			case 1:
				o.act(Reinforce("warship:5", o.m.scn.AtS))
				o.say("검을 받은 수군 씨족이 함선을 보냈습니다.")
			case 2:
				o.act(Reinforce("uu:6 bowman:5", o.m.scn.AtS))
				o.say("검을 받은 육군 씨족이 고개를 넘을 병력을 보냈습니다.")
			}
		}
	}
}

func classicalCaesar(o *operation) {
	g, t, v := o.g, o.t, o.v
	h := g.Human
	switch o.ch {
	case 1:
		ships := classicalUnits(o, h, "", 0, classicalShip)
		if !o.done("capture") && len(ships) < 2 && t >= v["lastShip"]+60 {
			o.act(Reinforce("warship:2", o.m.scn.AtS))
			v["lastShip"] = t
			return
		}
		if !o.done("capture") && len(ships) < 2 {
			o.status("남은 갤리선 부족 · 항구에서 함선 준비 중")
			return
		}
		if o.once("dock") && len(ships) > 0 {
			v["harborX"] = ships[0].X
			v["harborY"] = ships[0].Y
		}
		base := classicalPos(g, v["harborX"], v["harborY"])
		if !o.done("ransom") {
			at := classicalSea(o, "ransom", "0.70,0.535", "몸값 전달")
			e := g.E(int(v["pay"]))
			if e == nil {
				e = ships[0]
				v["pay"] = float64(e.ID)
				e.Label = "몸값을 실은 배"
			}
			o.mark("pay", classicalPos(g, e.X, e.Y), "몸값을 실은 배")
			if classicalNear(o, at, 6, e) {
				o.complete("ransom")
				for _, ship := range []struct{ key, zone, name string }{{"hostage", "0.66,0.69", "양털 운반선"}, {"flag", "0.55,0.57", "해적 기함"}} {
					a := o.at(classicalZone(o, ship.key, ship.zone, true))
					if g.Map.Passable(int(a.X), int(a.Y), true) {
						if boat := g.SpawnUnit(2, aWarGalley, a.X, a.Y); boat != nil {
							boat.Label = ship.name
							boat.Stand = true
						}
					}
				}
				o.act(Reveal(at), Say("카이사르", "배 밑창의 구멍으로 인질들이 내다보고 있었다. 저들이 양털을 실었다고 한 쪽이었지."))
			}
			return
		}
		if !o.done("hostage") {
			d := classicalChoose(o, "cargo", "정찰 보고를 대조해 인질이 탄 배를 찾으세요.", "곡물선", "양털 운반선")
			if d == 1 {
				o.act(Wave("해적 소굴", "warship:2", "0.65,0.65"))
				o.say("곡물선은 미끼였습니다. 남은 양털 운반선을 구하세요.")
			}
			if v["cargo"] == 0 {
				return
			}
			at := classicalSea(o, "hostage", "0.66,0.69", "양털 운반선")
			if len(classicalUnits(o, h, at, 6, classicalShip)) > 0 {
				if e := g.byLabel("양털 운반선"); e != nil {
					g.convertOwner(e, h)
					e.Label = "구출된 인질선"
					classicalMove(o, []*Ent{e}, base, 1)
				}
				o.complete("hostage")
				o.say("인질을 확보했습니다. 기함으로 접근하세요.")
			}
			return
		}
		if !o.done("capture") {
			flagship := classicalSea(o, "flag", "0.55,0.57", "기함 포위 · 2척")
			guard := classicalUnits(o, h, flagship, 7, classicalShip)
			if len(guard) >= 2 {
				if b := g.byLabel("해적 기함"); b != nil {
					g.removeQuiet(b)
				}
				v["prisoner"] = float64(guard[0].ID)
				guard[0].Label = "해적 두목 호송선"
				o.complete("capture")
			}
			return
		}
		e := g.E(int(v["prisoner"]))
		if e == nil {
			o.m.lose(g, "포로를 태운 호송선이 침몰했습니다.")
			return
		}
		o.mark("base", base, "출발 항구")
		o.mark("escort", classicalPos(g, e.X, e.Y), "두목 호송선")
		if classicalNear(o, base, 6, e) {
			o.complete("return")
		}
	case 3:
		if o.once("timber") {
			p := o.at("home")
			g.placeNear(h, BLumber, int(p.X), int(p.Y), 3, 24, true)
		}
		n := int(t / 90)
		at := classicalSea(o, "beach"+itoa(n%2), []string{"0.82,0.78", "0.71,0.68"}[n%2], "좌초 위험")
		if n > 0 && o.once("tide"+itoa(n)) {
			for _, e := range classicalUnits(o, h, at, 10, classicalShip) {
				e.ScenarioSlowUntil = t + 60
				e.HP = math.Max(1, e.HP-e.St.HP*.25)
			}
		}
		if v["fixed"] == 0 && g.P[h].Res[1] >= 900 {
			g.P[h].Res[1] -= 100
			for _, e := range classicalUnits(o, h, "", 0, classicalShip) {
				e.HP = e.St.HP
				e.ScenarioSlowUntil = t
			}
			v["fixed"] = 1
			o.say("추가로 모은 목재로 선박을 수리했습니다.")
		}
		if v["talk"] == 0 {
			at := classicalPin(o, "ridge", "0.68,0.57", "부족장 · 정찰대 3기")
			if len(classicalUnits(o, h, at, 8, classicalTroop)) >= 3 {
				v["talk"] = 1
				o.say("부족장과 인질을 교환했습니다.")
			}
		}
		o.status(Tf("다음 간조 %d초 · 선단 수리 목재 %d/900", 90-int(t)%90, int(g.P[h].Res[1])))
		if o.done("o1") && v["fixed"] > 0 && v["talk"] > 0 && !o.done("o2") {
			o.act(MakeAlly("카시벨라우누스"))
			o.complete("o2")
		}
	case 4:
		classicalAlesia(o)
	case 6:
		if classicalChoose(o, "reserve", "네 번째 줄의 예비대를 지금 드러낼까요?", "예비대 투입", "신호까지 대기") == 2 {
			v["delayed"] = 1
		}
		if v["delayed"] > 0 && v["ready"] == 0 {
			if o.choice("horn", "기병의 측면을 칠 시점을 정하세요.", "지금 투입", "기병을 안으로 유인") == 1 || t >= 120 {
				v["ready"] = 1
			}
		}
		if (v["reserve"] == 1 || v["ready"] > 0) && o.once("release") {
			o.act(Reinforce("legion:10", "0.13,0.39"))
			if t < 35 {
				o.act(Wave("폼페이우스의 기병", "cav:5", "0.09,0.48"))
				o.say("적 기병이 예비대를 보고 우회했습니다.")
			}
			if t <= 90 {
				v["timely"] = 1
			}
		}
		if t > 90 && v["timely"] == 0 && o.once("archers") {
			for _, e := range classicalUnits(o, h, "", 0, nil) {
				if e.U.ID == unitID(g.P[h].Civ, "bowman") {
					g.removeQuiet(e)
				}
			}
			o.say("측면의 궁수대가 무너져 전장을 이탈했습니다.")
		}
		if (o.done("o1") || len(classicalUnits(o, 1, "", 0, classicalTroop)) <= 4) && len(classicalUnits(o, 2, "", 0, classicalTroop)) <= 10 {
			if classicalChoose(o, "terms", "폼페이우스 군단이 무기를 내려놓습니다.", "항복 수락", "계속 진격") == 1 {
				o.act(MakeAlly("폼페이우스의 진영"), MakeAlly("폼페이우스의 기병"))
				o.m.victory(g, "군단기를 넘겨받고 병사들의 귀향을 허락했습니다.")
			}
		}
	}
}

// Alesia has three five-tile-wide supply corridors. Select the nearest clear
// crossings on the player's landmass once. These do not follow combat units.
func classicalCorridors(o *operation) [3]Pt {
	var posts [3]Pt
	g := o.g
	mp := g.Map
	if o.v["road0"] == 0 {
		src := o.at("home")
		for _, e := range g.Ents {
			if e.Owner == g.Human && !e.Dead && e.IsVillager() {
				src = fpt{e.X, e.Y}
				break
			}
		}
		x, y, _ := mp.FreeNear(int(src.X), int(src.Y), false)
		queue := []Pt{{x, y}}
		seen := make([]bool, len(mp.T))
		seen[mp.I(x, y)] = true
		for i := 0; i < len(queue); i++ {
			p := queue[i]
			for _, a := range []Pt{{p.X - 1, p.Y}, {p.X + 1, p.Y}, {p.X, p.Y - 1}, {p.X, p.Y + 1}} {
				if mp.Passable(a.X, a.Y, false) && !seen[mp.I(a.X, a.Y)] {
					seen[mp.I(a.X, a.Y)] = true
					queue = append(queue, a)
				}
			}
		}
		for i, at := range []string{"0.54,0.34", "0.70,0.29", "0.80,0.45"} {
			aim := o.at(at)
			best := math.MaxFloat64
			for _, p := range queue {
				score := math.Hypot(float64(p.X)-aim.X, float64(p.Y)-aim.Y)
				for _, old := range posts[:i] {
					if abs(old.X-p.X) < 10 && abs(old.Y-p.Y) < 10 {
						score += 1000
					}
				}
				if score >= best {
					continue
				}
				clear := true
				for dy := -1; dy <= 1; dy++ {
					for dx := -2; dx <= 2; dx++ {
						if !mp.Passable(p.X+dx, p.Y+dy, false) {
							clear = false
						}
					}
				}
				if clear {
					posts[i] = p
					best = score
				}
			}
			o.v["road"+itoa(i)] = float64(mp.I(posts[i].X, posts[i].Y) + 1)

		}
	}
	for i := range posts {
		idx := int(o.v["road"+itoa(i)]) - 1
		posts[i] = Pt{idx % mp.W, idx / mp.W}
	}
	return posts
}

// Only live, finished Roman fortifications block provisions. Search each road
// north to south, including diagonal gaps. A random pile of walls cannot win.
func classicalBlocked(g *Game, center Pt) bool {
	var occupied [25]bool
	var q [25]int
	end := 0
	for i := range occupied {
		x, y := center.X+i%5-2, center.Y+i/5-2
		if !g.Map.In(x, y) {
			return false
		}
		e := g.E(int(g.Map.Occ[g.Map.I(x, y)]))
		occupied[i] = e != nil && e.Owner == g.Human && e.T == EBuilding && e.Built && wallFam(e.BK) != 0
		if i < 5 && !occupied[i] {
			q[end] = i
			end++
			occupied[i] = true
		}
	}
	for head := 0; head < end; head++ {
		i := q[head]
		if i >= 20 {
			return false
		}
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				x, y := i%5+dx, i/5+dy
				if x < 0 || y < 0 || x >= 5 || y >= 5 {
					continue
				}
				j := y*5 + x
				if !occupied[j] {
					q[end] = j
					end++
					occupied[j] = true
				}
			}
		}
	}
	return true
}
func classicalAlesia(o *operation) {
	g, t, v := o.g, o.t, o.v
	king := g.byLabel("베르킨게토릭스")
	if king == nil {
		if t > 1 {
			o.m.lose(g, "갈리아 왕이 쓰러져 항복을 받을 수 없습니다.")
		}
		return
	}
	king.Stand = true
	roads := classicalCorridors(o)
	closed := 0
	reveal := g.P[g.Human].Explored != nil && o.once("laneReveal")
	for i, p := range roads {
		if reveal {
			o.act(Reveal(classicalPos(g, float64(p.X)+.5, float64(p.Y)+.5)))
		}

		state := "돌파 가능"
		if classicalBlocked(g, p) {
			closed++
			state = "차단"
		}
		o.mark("lane"+itoa(i), classicalPos(g, float64(p.X)+.5, float64(p.Y)+.5), Tf("%d번 길 · %s", i+1, state))
	}
	if closed == 3 && !o.done("ring") {
		o.complete("ring")
		v["grain"] = 240
		v["last"] = t
		v["relief"] = t + 45
		o.say("갈리아 구원군이 45초 뒤 출격합니다. 봉쇄선을 지키십시오.")
	}
	if !o.done("ring") {
		o.status(Tf("보급길 %d/3 차단 · 각 표지에 동서 5칸 연결", closed))
		return
	}
	index := int(v["wave"]) % 3
	if t >= v["relief"] {
		if !g.P[2].Defeated {
			start := o.at("갈리아 구원군")
			for _, key := range []string{"axe", "cav"} {
				for _, e := range g.spawnGroup(2, unitID(g.P[2].Civ, key), max(2, int(4*diffScale(g.S.Difficulty))), int(start.X), int(start.Y)) {
					e.Label = "갈리아 수송대"
					g.CmdAttackMove(e, float64(roads[index].X)+.5, float64(roads[index].Y)+.5)
				}
			}
		}
		v["wave"]++
		v["relief"] = t + 70
	}
	dt := math.Max(0, t-v["last"])
	v["last"] = t
	resupplied := false
	for _, e := range classicalUnits(o, 2, "", 0, nil) {
		if e.Label != "갈리아 수송대" {
			continue
		}
		if math.Hypot(e.X-king.X, e.Y-king.Y) < 11 {
			e.Label = "성내 구원병"
			resupplied = true
		} else if !e.Moving && e.Ord == OIdle {
			g.CmdAttackMove(e, king.X, king.Y)
		}
	}
	if resupplied {
		v["grain"] = math.Min(240, v["grain"]+30)
		o.say("구원군이 성에 도착해 식량을 보충했습니다.")
	}
	if closed < 3 {
		v["grain"] = math.Min(240, v["grain"]+dt*.5)
	} else {
		v["grain"] = math.Max(0, v["grain"]-dt)
	}
	o.status(Tf("성내 식량 %.0f초 · 보급로 %d/3 봉쇄", math.Ceil(v["grain"]), closed))
	if !g.P[2].Defeated {
		o.status(Tf("%d번 길 원군 출격까지 %.0f초", int(v["wave"])%3+1, math.Ceil(v["relief"]-t)))
	}
	if closed == 3 && v["grain"] <= 0 {
		o.complete("hunger")
		o.act(MakeAlly("알레시아"), Say("베르킨게토릭스", "백성에게 곡식을 보내 주시오. 내 무기는 여기 두겠소."))
		o.complete("surrender")
	}
}
