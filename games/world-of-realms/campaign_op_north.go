package main

import (
	"math"
)

// The chapter number is the displayed number. Keep all earlier save IDs and
// story beats that are still valid, replacing only the affected predicates.
func configureNorth(ci, ch int, s *Scn) {
	event := func(idx int, text string) {
		a := s.Objs[idx-1]
		a.Kind, a.Text, a.Args = "event", text, nil
	}
	filter := func(trig, arg0 string) {
		evs := s.Evs[:0]
		for _, a := range s.Evs {
			if a.Trig != trig || arg(a.Args, 0) != arg0 {
				evs = append(evs, a)
			}
		}
		s.Evs = evs
	}
	brief := func(goal string, tips ...string) {
		s.Brief[len(s.Brief)-1] = goal
		s.Guide = tips
	}
	switch ci*100 + ch {
	case 1001:
		s.Tip("케닐워스 깃발로 시몽의 호위를 유인하거나 깃발을 앞세운 보급 수레를 러들로로 보내세요.")
	case 1002:
		filter("time", "600")
		s.Obj("acre", "자객을 물리친 뒤 왕자의 치료와 지휘권 결정", "event")
		s.Guide[2] = "10분 전에 카쿤의 막사를 무너뜨리거나 보급로를 차단하면 첫 공세가 2분 늦어집니다."
		s.Tip("자객이 들면 호위를 왕자에게 모아 치료하거나 부관에게 성벽을 맡기세요. 부관을 택하면 왕자는 잠시 느려집니다.")
	case 1003:
		event(3, "왕실 금고로 세 후보지 중 두 곳에 성채 완공")
		s.ResV[3] = 250
		brief("르웰린과 산성을 꺾고, 세 거점 중 둘을 골라 왕실 성채를 완공하라.",
			"표시된 곳에 주민 한 명과 호위병을 보내세요. 반경 7칸에 둘 이상 있으면 왕실이 40초 동안 공사비를 댑니다. 본진의 성은 세지 않습니다.",
			"공사장에 적이 들어오면 공사가 멎습니다. 적을 걷어 내고 현장에 8초간 두 명을 두어 보급을 복구하세요.",
			"항만은 해상 보급, 고갯길은 기병 차단, 강어귀는 석재와 공기 단축에 유리합니다. 두 거점의 혜택이 다음 원정까지 이어집니다.")
	case 1004:
		event(3, "던바 돌파 후 대관석 수레를 항구로 호송하거나 스콘에서 인도")
		s.Objs[2].After, s.Objs[2].Hidden = "o2", true
		filter("obj", "o3")
		brief("베릭을 함락하고 던바를 돌파한 뒤 대관석의 운명을 결정하라.",
			"던바에서 넘겨받은 대관석 수레만 인정합니다. 수레를 잃으면 패배합니다. 수도원과 일반 유물은 필요 없습니다.",
			"스콘에 남겨 통행권을 받거나 남쪽 항구로 옮겨 위신을 얻으세요. 반발도 각오해야 합니다.",
			"강변길은 매복, 산길은 추격을 경계하세요. 지정한 길목을 거친 뒤 수레와 호위대가 함께 도착해야 합니다.")
	case 1005:
		s.Objs[0].Optional = true
		event(2, "사절의 항복을 받거나 전쟁 늑대로 공성 후 복구비 마련")
		s.Objs[1].After, s.Objs[1].Hidden = "", false
		filter("obj", "o2")
		brief("스털링의 항복 사절을 기다리는 동안 전쟁 늑대를 조립하라.",
			"사절은 3분에 도착합니다. 성이 남아 있으면 투석기가 없어도 항복을 받아 성을 인수할 수 있습니다.",
			"공격을 강행하면 투석기 두 대를 갖춰 성을 무너뜨려야 합니다. 명성을 얻어 기사들이 모이지만 복구에 목재와 석재가 300씩 필요합니다.")
	case 1102:
		event(3, "기수를 북쪽 다뉴브 강가로 물러나게 하기")
		s.Opt("houses", "다뉴브에서 피란하는 가문의 병사를 기수와 함께 구출", "event")
		s.Tip("근위 기사와 석궁병 중 누구를 데려오느냐에 따라 훗날 마리를 돕는 가문이 달라집니다.")
	case 1103:
		s.Facs[1].Leader = ""
		event(2, "제빵소·센강 나루·종탑 중 두 곳에서 약탈 저지")
		event(3, "두 곳 중 한 곳에 경비를 남기고 베르나르를 호송")
		s.Objs[2].After = "o2"
		brief("향토병과 합류하여 시민을 지키고 베르나르를 체포하라.",
			"향토병을 만나면 세 구역이 표시됩니다. 두 곳에서 각각 3명이 12초 동안 약탈을 막아야 합니다.",
			"체포한 베르나르를 동쪽 법정까지 호송하세요. 두 구역 중 한 곳에 2명을 남기고 포로와 호위병 2명이 함께 도착해야 합니다.",
			"경비를 모두 빼면 약탈자가 포로를 뒤쫓습니다. 베르나르를 잃으면 패배합니다.")
	case 1105:
		s.Tip("다뉴브에서 구출한 병사의 후손은 국경에서 마리의 길을 열어 줍니다.")
	case 1208:
		s.Objs[0].Text = "구원 함대의 선착장 파괴 또는 항로 봉쇄·길드 협상"
		s.Objs[1].Text = "바리의 성과 회당 파괴 또는 성문으로 입성"
		brief("비잔티움의 구원을 차단하고 바리를 장악하라.",
			"배 두 척으로 표시한 항로를 25초 봉쇄하거나 금 400으로 길드의 통행권을 사세요. 선착장을 무너뜨려도 됩니다.",
			"기스카르와 네 명으로 성문을 12초 지키면 바리가 항복합니다. 성과 회당을 파괴하는 공성도 가능합니다.")
	case 1210:
		s.Objs[0].Text = "바리 귀족의 성 함락 또는 통행 협약 체결"
		s.Objs[1].Text = "카푸아 공의 성 함락 또는 통행 협약 체결"
		s.Obj("art", "기사·석공·모자이크 장인을 예배당에 데려오기", "event")
		brief("통행 협약으로 바닷길을 열고 세 수송 계약을 맺어 예배당을 봉헌하라.",
			"협약을 맺은 귀족의 성은 보존됩니다. 다른 영주의 성을 함락하고 대기념물을 세우세요.",
			"금 150씩을 모아 기사와 석공, 장인을 차례로 고용합니다. 입항지는 협약에 따라 다릅니다. 예배당 근처로 세 사람을 데려오세요. 잃은 일행은 다시 고용할 수 있습니다.")
	case 1305:
		filter("time", "3")
		s.Guide[0] = "리투아니아군에 유인 신호를 보내세요. 북쪽 날개가 물러나면 중앙군으로 추격대를 끊고 예비대를 투입할 수 있습니다."
	case 1403:
		s.Obj("load", "수레 방벽을 거둔 뒤 문서 또는 부상자를 싣고 탈출", "event")
		s.Tip("수레를 연결하면 진지를 지키기 쉽지만 출발이 60초 늦어집니다. 짐을 실은 수레도 북쪽으로 빼내세요.")
	case 1503:
		s.Tip("회담에서 교역로를 보장하거나 포로를 풀어 주면 한 부대가 귀순합니다. 남은 두 부대의 진입로를 살피세요.")
	case 1605:
		event(2, "부교와 선단 보급소를 차례로 지키기")
		event(3, "시내를 점령한 뒤 원정 지속 또는 철수")
		s.Objs[2].After = "o2"
		s.Objs[3].Optional = false
		filter("obj", "o3")
		brief("강의 두 보급 거점을 지켜 크테시폰에 입성하고 페르시아만까지 진출하라.",
			"기마궁수 진지를 무너뜨리고 네 명 이상으로 부교와 보급소를 20초씩 지키세요. 도시는 여섯 명으로 15초간 점령하세요.",
			"트라야누스가 페르시아만에 닿으면 원정을 계속하거나 군단을 부교까지 철수시킬 수 있습니다. 기념물을 허물 필요는 없습니다.")
	case 1703:
		s.Objs[0].Text = "키클라데스 봉쇄 또는 해적 소굴 파괴"
		s.Objs[1].Text = "크레타 봉쇄 또는 해적 소굴 파괴"
		brief("해적의 보급항을 찾아 봉쇄하거나 상선을 호위해 통행료를 되찾아라.",
			"해적선에 접근한 채 8초간 추적하면 보급항이 드러납니다. 그곳에 아군 선박 3척을 15초 머물게 하세요.",
			"상선과 군선 두 척을 남쪽 세관에 보내도 됩니다. 두 선착장을 직접 불태우는 기존 작전도 가능합니다.")
	case 1708:
		s.Tip("봉화를 켜면 흩어진 배들이 빨리 돌아오지만 적 추격대가 기함으로 다가옵니다.")
	case 1711:
		s.Objs[0].Text = "모르카 격파 또는 둑을 장악해 항복 유도"
		s.Objs[1].Text = "에드윈 격파 또는 둑을 장악해 항복 유도"
		s.Guide[1] = "둑마다 세 명씩을 배치해 12초씩 동시에 지키면 지휘가 끊깁니다. 항복을 받으면 다음 장에서 배를 보존할 수 있습니다."
	case 1712:
		s.Objs[0].Text = "다리에서 피란선의 출항을 도우며 6분 버티기"
		event(2, "올라프를 리콜 선착장에서 마지막 피란선에 태우기")
		s.Guide[2] = "다리에서 4명이 45초를 버틸 때마다 피란선이 한 척 더 출항합니다. 6분 뒤 올라프를 리콜에 보내 마지막 배를 타세요."
	case 1804:
		filter("time", "360")
		s.At(360, Reinforce("knight:6", "0.38,0.5"), Say("오도", "약탈품 창고를 덮치면 적 기병이 쫓아올 겁니다!"))
		s.Tip("보병 여덟 명이 밀집하면 기병 돌격이 느려집니다. 적 창고를 덮쳐 기병을 돌려보내는 동안 대열의 틈을 살피세요.")
	case 1901:
		s.Tip("두 남작의 진영에 각각 병사 둘을 6초간 보내 기 드 브리온의 호위병을 회유할 수 있습니다.")
	case 1903:
		s.Tip("항구 주변의 탑은 증원을 앞당기고 능선의 탑은 다음 전투의 적 진지를 드러냅니다.")
	case 1904:
		filter("reach", "any")
		s.Guide[1] = "기병으로 센락 언덕에 접근한 뒤 서둘러 빠지세요. 실제 추격 거리가 길수록 방패벽의 틈이 커집니다. 예비대의 투입 지점을 고르세요."
	case 2002:
		event(1, "장궁대 앞의 목책으로 기병 3기 저지 또는 선봉 격파 후 돌격로에 목책 3칸 확보")
		s.Guide[0] = "말뚝은 프랑스 선봉과 장궁병 사이에 두세요. 목책 4칸 안의 적 기병이 느려집니다. 적이 전멸했으면 표시 지점 9칸 안에 목책 3개를 확보하세요."
		s.Tip("비에 젖은 밭은 양쪽 군대의 발을 묶습니다. 마른 통로를 남기면 아군의 반격도 적의 돌격도 빨라집니다.")
	}
}

func northDist(e *Ent, p fpt) float64 { return math.Hypot(e.CX()-p.X, e.CY()-p.Y) }
func northLive(e *Ent, pid int) bool  { return e.Owner == pid && e.T == EUnit && !e.Dead && e.In == 0 }
func northCav(e *Ent) bool {
	return e.U != nil && (e.U.Cat == "cavalry" || e.U.Cat == "camel" || e.U.Cat == "horsearcher")
}
func northCoord(g *Game, x, y float64) string {
	return ftoa(x/float64(g.Map.W)) + "," + ftoa(y/float64(g.Map.W))
}

// Fix each rendezvous on the player's connected land mass. The requested point
// can fall in the sea, a forest or an enemy wall on the geographical maps.
func northSite(o *operation, k, at string) string {
	g, v := o.g, o.v
	key := "site/" + k
	if v[key] == 0 {
		m := g.Map
		target := o.at(at)
		var q []int
		seen := make([]bool, m.W*m.H)
		push := func(x, y int) {
			if m.Passable(x, y, false) && !seen[m.I(x, y)] {
				q = append(q, m.I(x, y))
				seen[m.I(x, y)] = true
			}
		}
		for _, e := range g.Ents {
			if northLive(e, 0) && !e.IsShip() && !e.IsHerd() {
				push(int(e.X), int(e.Y))
				if len(q) > 0 {
					break
				}
			}
		}
		tx, ty, score := int(target.X), int(target.Y), math.Inf(1)
		for i := 0; i < len(q); i++ {
			x, y := q[i]%m.W, q[i]/m.W
			d := math.Hypot(float64(x)-target.X, float64(y)-target.Y)
			if d < score {
				tx, ty, score = x, y, d
			}
			if score < 1 {
				break
			}
			push(x+1, y)
			push(x-1, y)
			push(x, y+1)
			push(x, y-1)
		}
		v[key], v[key+"y"] = float64(tx)+.5, float64(ty)+.5
	}
	return northCoord(g, v[key], v[key+"y"])
}
func northDelay(o *operation, k string, on bool, d float64) bool {
	k = "since/" + k
	if !on {
		delete(o.v, k)
		return false
	}
	if _, ok := o.v[k]; !ok {
		o.v[k] = o.t
	}
	return o.t-o.v[k] >= d
}
func northGroup(o *operation, pid int, n int, at string, attack bool) {
	p := o.at(at)
	for _, e := range o.g.Ents {
		if n <= 0 {
			return
		}
		if northLive(e, pid) && e.IsMilitary() && !e.Hero {
			if attack {
				o.g.CmdAttackMove(e, p.X, p.Y)
			} else {
				o.g.CmdMove(e, p.X, p.Y)
			}
			n--
		}
	}
}
func northDefect(o *operation, pid, n int, cavOnly bool) {
	for _, e := range o.g.Ents {
		if n <= 0 {
			break
		}
		if northLive(e, pid) && e.IsMilitary() && !e.Hero && (!cavOnly || northCav(e)) {
			o.g.convertOwner(e, 0)
			n--
		}
	}
	o.g.refreshTeamUnits()
}

func tickNorth(o *operation) {
	g, v, t := o.g, o.v, o.t
	switch o.ci*100 + o.ch {
	case 1001:
		if !o.done("o2") || o.done("o3") {
			return
		}
		if o.once("banner") {
			o.unit("tradecart", northSite(o, "banner", "0.60,0.55"), "케닐워스 수레")
		}
		switch o.choice("banner", "소 시몽의 깃발을 어디에 내걸겠습니까?", "거짓 구원군", "러들로 보급 수송") {
		case 1:
			if o.once("decoy") {
				northGroup(o, 4, 10, "0.67,0.50", false)
				o.act(Reveal("시몽 드 몽포르의 군대"))
				o.say("호위대가 거짓 깃발을 따라갑니다. 지금 시몽을 치세요.")
			}
		case 2:
			if u := g.byLabel("케닐워스 수레"); u != nil && !o.done("o3") {
				if northDist(u, o.at("러들로 성")) < 8 {
					if o.once("cargo") {
						o.act(Reinforce("knight:4 uu:6", "0.46,0.58"))
					}
				} else {
					o.mark("convoy", "러들로 성", "보급 수레 도착지")
				}
			}
		}
	case 1002:
		if t < 600 && !o.done("o2") && !g.Flags["supplycut:카쿤 진지"] {
			at := northSite(o, "supply", "0.22,0.65")
			o.mark("supply", at, "카쿤 보급로 · 3명 20초")
			if o.hold("supply", at, 7, 3, 20) {
				o.act(CutSupply("카쿤 진지"))
			}
		}
		if t < 600 && (o.done("o2") || g.Flags["supplycut:카쿤 진지"]) && o.once("delay") {
			v["delayBy"] = 120
			if a := g.P[3].AI; a != nil {
				a.Passive = 720
			}
			o.say("카쿤 보급로 차단. 첫 공세가 12분으로 늦춰집니다.")
		}
		if t >= 500 && !o.done("acre") {
			if o.once("poison") {
				if e := g.byLabel("왕자 에드워드"); e != nil {
					e.HP = math.Min(e.HP, e.St.HP*.55)
				}
			}
			switch o.choice("acre", "독이 퍼집니다. 아크레를 누가 지킵니까?", "호위대를 불러 치료", "부관에게 성벽 위임") {
			case 1:
				o.mark("treat", "왕자 에드워드", "호위대 3명 소집")
				if o.hold("heal", "왕자 에드워드", 8, 4, 8) {
					if e := g.byLabel("왕자 에드워드"); e != nil {
						e.HP = e.St.HP
					}
					o.act(Reinforce("monk:2", "0.16,0.47"))
					o.complete("acre")
				}
			case 2:
				if e := g.byLabel("왕자 에드워드"); e != nil {
					e.ScenarioSlowUntil = t + 100
				}
				o.act(Reinforce("pike:5 uu:3", "0.12,0.46"))
				o.complete("acre")
			}
		}
		for i := 0; i < 4; i++ {
			if t >= 600+float64(i*200)+v["delayBy"] && o.once("wave"+itoa(i)) {
				o.act(Wave("바이바르스의 군대", "uu:3 camel:2 mountedbow:2", "0.3,0.5"))
			}
		}
	case 1003:
		northWales(o)
	case 1004:
		northStone(o)
	case 1005:
		if o.done("o2") {
			return
		}
		if o.once("legacyStone") {
			switch o.past("stone") {
			case 1:
				o.act(Reinforce("knight:5", o.m.scn.AtS))
				o.say("대관석을 가져온 왕의 위신에 기사들이 모였으나 스코틀랜드의 반발도 커졌습니다.")
			case 2:
				o.act(Gift(350, 350, 0, 150), Reveal("스코틀랜드 기습대"))
				o.say("스콘의 통행권으로 수송대가 도착했습니다.")
			}
		}
		if t >= 100 && o.past("stone") == 1 && o.once("stoneRevolt") {
			o.act(Wave("스코틀랜드 기습대", "knight:3 uu:4", "0.52,0.26"))
		}
		if t < 180 {
			o.status("항복 사절 도착까지 " + itoa(int(180-t)) + "초")
			return
		}
		intact := g.countKind(1, BCastle) > 0
		if intact && v["fire"] == 0 {
			switch o.choice("terms", "스털링 성이 성문 열쇠를 보내왔습니다.", "항복 수락", "시험 발사 강행") {
			case 0:
				return
			case 1:
				o.act(Join("스털링 성"))
				o.complete("o2")
				return
			case 2:
				v["fire"] = 1
			}
		}
		if !o.done("o1") {
			o.status("전쟁 늑대 조립 · 투석기 2대 확보")
			return
		}
		if intact {
			o.mark("castle", "스털링 성", "시험 발사 목표")
			return
		}
		if o.once("prestige") {
			o.act(Reinforce("knight:6", "0.60,0.34"))
			o.say("왕의 위신을 보고 기사들이 합류합니다. 복구비를 마련하세요.")
		}
		r := &g.P[0].Res
		if r[1] >= 300 && r[3] >= 300 {
			r[1] -= 300
			r[3] -= 300
			o.complete("o2")
		} else {
			o.status("복구비 · 목재 300과 석재 300 필요")
		}
	case 1102, 1103, 1105:
		northBurgundy(o)
	case 1208, 1210:
		northSicily(o)
	case 1305, 1403, 1503, 1605:
		northCoalition(o)
	case 1703, 1708, 1711, 1712:
		northHarald(o)
	case 1804, 1901, 1903, 1904, 2002:
		northBattles(o)
	}
}

var northWelshSites = [...]struct{ key, name, at string }{
	{"port", "카나번 항만", "0.34,0.44"},
	{"pass", "할렉 고개", "0.45,0.67"},
	{"mouth", "콘위 강어귀", "0.57,0.33"},
}

// Reserves pay for two royal contracts. Ordinary castles have no commission
// and cannot pay for or complete this operation, including at headquarters.
func northWales(o *operation) {
	if o.done("o3") {
		return
	}
	v, g := o.v, o.g
	last := v["clock"]
	v["clock"] = o.t
	dt := math.Max(0, math.Min(o.t-last, 1))
	for _, site := range northWelshSites {
		k := site.key
		if v["built/"+k] != 0 {
			continue
		}
		at := northSite(o, k, site.at)
		p := o.at(at)
		worker := g.count(0, func(e *Ent) bool { return e.IsVillager() && e.In == 0 && northDist(e, p) <= 7 }) > 0
		road := northSite(o, "road/"+k, northCoord(g, (p.X+o.at("home").X)*.5, (p.Y+o.at("home").Y)*.5))
		if (v["work/"+k] > 0 || worker) && (o.foes(road, 4) > 0 || o.foes(at, 6) > 0) {
			v["cut/"+k] = 1
			delete(v, "since/repair/"+k)
		}
		if v["cut/"+k] != 0 {
			pos := at
			if o.foes(road, 4) > 0 {
				pos = road
			}
			o.mark("cut/"+k, pos, site.name+" 보급 복구")
			if northDelay(o, "repair/"+k, worker && o.count(at, 7) >= 2, 8) {
				v["cut/"+k] = 0
				o.say(site.name + " 보급로가 다시 열렸습니다.")
			}
			continue
		}
		if worker && o.count(at, 7) >= 2 && o.foes(at, 6) == 0 && o.foes(road, 4) == 0 {
			v["work/"+k] += dt * (1 + v["built/mouth"]*.6)
		}
		o.mark(k, at, site.name+" "+itoa(min(100, int(v["work/"+k]*2.5)))+"%")
		if v["work/"+k] < 40 {
			continue
		}
		// No overlay-only fort. Even in dense woodland the engineer searches
		// outward for the nearest empty four-tile footprint.
		var fort *Ent
		size := bldSize(g.P[0].Civ, BCastle)
		for r := 0; r <= 18 && fort == nil; r++ {
			for dx := -r; dx <= r && fort == nil; dx++ {
				for dy := -r; dy <= r; dy++ {
					if abs(dx) != r && abs(dy) != r {
						continue
					}
					x, y := int(p.X)+dx-size/2, int(p.Y)+dy-size/2
					if g.canPlaceFree(x, y, size) {
						fort = g.PlaceBuilding(0, BCastle, x, y, true)
						break
					}
				}
			}
		}
		if fort == nil {
			o.status(site.name + " 주변 4×4 건설 부지를 비우세요.")
			continue
		}
		fort.Label = site.name + " 왕실 성채"
		v["built/"+k] = 1
		v["forts"]++
		o.remember("welsh/"+k, 1)
		o.say(site.name + "에 왕실 성채가 섰습니다.")
		switch k {
		case "port":
			o.act(Gift(650, 450, 150, 0), Reinforce("uu:6", at))
		case "pass":
			o.act(Reinforce("pike:10", at), CutSupply("르웰린의 군대"))
		case "mouth":
			o.act(Gift(0, 250, 0, 500))
		}
		if v["forts"] >= 2 {
			o.complete("o3")
			return
		}
	}
	o.status("성채 " + itoa(int(v["forts"])) + "/2 · 주민 포함 2명, 현장 40초")
}

const northStoneCart = "스콘의 대관석 수레"

func northStone(o *operation) {
	g, v, t := o.g, o.v, o.t
	if o.once("welshSupplies") {
		if o.past("welsh/port") > 0 {
			o.act(Gift(400, 400, 0, 0), Reinforce("uu:5", o.m.scn.AtS))
			o.say("카나번에서 해상 보급대가 왔습니다.")
		}
		if o.past("welsh/pass") > 0 {
			o.act(Reinforce("pike:6", o.m.scn.AtS))
			o.say("할렉 창병이 후위를 맡습니다.")
		}
		if o.past("welsh/mouth") > 0 {
			o.act(Gift(0, 100, 0, 500), Reinforce("villager:5", o.m.scn.AtS))
			o.say("콘위의 석공이 공사에 합류합니다.")
		}
	}
	if !o.done("o2") || o.done("o3") {
		return
	}
	if o.once("cart") {
		u := o.unit("tradecart", northSite(o, "dunbar", "0.62,0.30"), northStoneCart)
		if u != nil {
			v["stoneID"] = float64(u.ID)
		}
	}
	u := g.E(int(v["stoneID"]))
	if u == nil || u.Owner != 0 {
		o.m.lose(g, "대관석 수레를 잃었습니다.")
		return
	}
	o.mark("cart", northStoneCart, "대관석")
	decision := o.choice("keep", "대관석을 옮길까요?", "항구로 호송", "스콘에 남겨 통행권 확보")
	if decision == 0 {
		return
	}
	if decision == 2 {
		at := northSite(o, "scone", "0.50,0.20")
		o.mark("scone", at, "스콘 수도원 · 호위 2")
		if northDist(u, o.at(at)) <= 7 && u.In == 0 && o.count(at, 7) >= 3 {
			o.act(MakeAlly("던바의 스코틀랜드군"))
			o.remember("stone", 2)
			o.say("스콘의 사제들이 돌을 맡았습니다. 북쪽 길이 열립니다.")
			o.complete("o3")
		}
		return
	}
	route := o.choice("route", "수레가 어느 길로 내려갑니까?", "강변길 · 매복", "산길 · 추격")
	if route == 0 {
		return
	}
	gate := northSite(o, "river", "0.71,0.40")
	if route == 2 {
		gate = northSite(o, "mountains", "0.48,0.46")
	}
	if v["passed"] == 0 {
		o.mark("path", gate, []string{"", "강변길", "산길"}[route])
		if u.In != 0 || northDist(u, o.at(gate)) > 7 {
			return
		}
		v["passed"] = t + 0.01
		if route == 1 {
			o.act(Wave("던바의 스코틀랜드군", "knight:6 xbow:4", gate))
			o.say("갈대밭의 매복입니다! 수레를 감싸세요.")
		} else {
			u.ScenarioSlowUntil = t + 40
			o.act(Wave("던바의 스코틀랜드군", "lighthorse:6", "0.57,0.38"))
			o.say("고개에서 속도가 떨어집니다. 추격대를 막으세요.")
		}
	}
	port := northSite(o, "port", "0.73,0.56")
	o.mark("port", port, "남쪽 항구 · 호위 2")
	if u.In == 0 && northDist(u, o.at(port)) <= 7 && o.count(port, 7) >= 3 {
		o.remember("stone", 1)
		o.say("대관석을 배에 실었습니다. 왕실의 위신과 현지의 반발이 함께 커졌습니다.")
		o.complete("o3")
	}
}

var northWards = [...]struct{ name, at string }{
	{"제빵소", "0.58,0.20"}, {"센강 나루", "0.57,0.36"}, {"종탑", "0.72,0.37"},
}

func northBurgundy(o *operation) {
	g, v := o.g, o.v
	switch o.ch {
	case 2:
		if !o.done("o2") || o.done("o3") {
			return
		}
		o.mark("danube", "0.1,0.08", "다뉴브 퇴로")
		if !g.whoAt("부르고뉴 기수", o.at("0.1,0.08"), 9) {
			return
		}
		for _, e := range g.Ents {
			if !northLive(e, 0) || e.Hero || !e.IsMilitary() || northDist(e, o.at("0.1,0.08")) > 9 {
				continue
			}
			if northCav(e) {
				o.remember("horseHouse", 1)
			} else {
				o.remember("bowHouse", 1)
			}
			if !o.done("houses") {
				o.complete("houses")
			}
		}
		o.complete("o3")
	case 3:
		if !o.done("o1") || o.done("o3") {
			return
		}
		guarded := false
		for i, w := range northWards {
			key := "ward" + itoa(i)
			at := northSite(o, key, w.at)
			if v[key] == 0 && v["wards"] < 2 {
				o.mark(key, at, w.name+" · 3명 12초")
				if o.hold(key, at, 6, 3, 12) {
					v[key] = 1
					v["wards"]++
					o.say(w.name + "의 약탈을 막았습니다.")
					if v["wards"] == 2 {
						o.complete("o2")
						o.act(MakeAlly("아르마냐크파 수비대"))
						if b := o.unit("monk", at, "포로 베르나르"); b != nil {
							v["prisoner"] = float64(b.ID)
						}
					}
				}
			}
			if v[key] == 1 {
				o.mark(key, at, w.name+" · 경비 2")
				if o.count(at, 6) >= 2 {
					guarded = true
					if o.done("o2") && o.once("guard/"+key) {
						switch i {
						case 0:
							o.act(Gift(350, 0, 0, 0))
						case 1:
							o.act(Reinforce("pike:4", at))
						case 2:
							o.act(Reveal("왕세자의 기병대"))
						}
					}
				}
			}
		}
		if !o.done("o2") {
			return
		}
		b := g.E(int(v["prisoner"]))
		if b == nil || b.Owner != 0 {
			o.m.lose(g, "베르나르가 호송 중 사라졌습니다.")
			return
		}
		court := northSite(o, "court", "0.84,0.26")
		o.mark("court", court, "법정 · 호위 2")
		o.mark("prisoner", "포로 베르나르", "베르나르")
		if !guarded {
			o.status("경비 부족 · 확보한 구역 한 곳에 2명 배치")
			if northDelay(o, "looters", true, 15) {
				o.act(Wave("왕세자의 기병대", "knight:2", "0.55,0.35"))
				v["since/looters"] = o.t + 35
			}
		} else {
			delete(v, "since/looters")
			if b.In == 0 && northDist(b, o.at(court)) <= 6 && o.count(court, 6) >= 3 {
				o.complete("o3")
			}
		}
	case 5:
		if o.once("families") {
			if o.past("horseHouse") > 0 {
				o.act(Reinforce("guardknight:5", "0.77,0.23"), Reveal("프랑스 국경군"))
				o.say("다뉴브에서 구한 기사 가문의 후손이 국경길을 확보합니다.")
			}
			if o.past("bowHouse") > 0 {
				o.act(Reinforce("xbow:8", "0.68,0.13"), CutSupply("프랑스 국경군"))
				o.say("석궁병 가문의 후손이 국경군의 보급을 끊었습니다.")
			}
		}
	}
}

// A shipping route is a navigable water tile, not a nominal land coordinate.
func northSea(o *operation, key, from, want string) string {
	v, g := o.v, o.g
	k := "sea/" + key
	if v[k] == 0 {
		m := g.Map
		p := o.at(from)
		for _, e := range g.Ents {
			if northLive(e, 0) && e.IsShip() {
				p = fpt{e.X, e.Y}
				break
			}
		}
		sx, sy, ok := g.seaNear(int(p.X), int(p.Y), m.W)
		if !ok {
			return want
		}
		end := o.at(want)
		tx, ty := sx, sy
		best := math.Inf(1)
		q := []int{m.I(sx, sy)}
		seen := make([]bool, m.W*m.H)
		seen[q[0]] = true
		for i := 0; i < len(q); i++ {
			x, y := q[i]%m.W, q[i]/m.W
			d := math.Hypot(float64(x)-end.X, float64(y)-end.Y)
			if d < best {
				tx, ty, best = x, y, d
			}
			for _, a := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
				xx, yy := x+a[0], y+a[1]
				if m.Passable(xx, yy, true) && !seen[m.I(xx, yy)] {
					q = append(q, m.I(xx, yy))
					seen[m.I(xx, yy)] = true
				}
			}
		}
		v[k], v[k+"y"] = float64(tx)+.5, float64(ty)+.5
	}
	return northCoord(g, v[k], v[k+"y"])
}
func northShips(o *operation, at string, r float64) int {
	p := o.at(at)
	return o.g.count(0, func(e *Ent) bool { return e.IsShip() && e.In == 0 && northDist(e, p) <= r })
}
func northSicily(o *operation) {
	g, v := o.g, o.v
	gold := &g.P[0].Res[2]
	if o.ch == 8 {
		if !o.done("o1") {
			sea := northSea(o, "bari", "home", "0.8,0.33")
			o.mark("sea", sea, "구원 항로 · 2척")
			if northDelay(o, "naval", northShips(o, sea, 10) >= 2, 25) {
				o.complete("o1")
			} else if o.choice("guild", "항만 길드의 제안", "금 400에 통행권", "해상 봉쇄") == 1 {
				if *gold >= 400 {
					*gold -= 400
					o.complete("o1")
				} else {
					o.status("통행권 · 금 400을 모으거나 봉쇄를 계속하세요.")
				}
			}
		}
		if o.done("o1") && !o.done("o2") {
			if o.once("cut") {
				o.act(CutSupply("비잔티움 구원 함대"))
			}
			at := northSite(o, "gate", "바리")
			o.mark("gate", at, "성문 · 기스카르와 4명")
			if northDelay(o, "enter", o.count(at, 8) >= 5 && g.whoAt("로베르 기스카르", o.at(at), 8), 12) {
				o.act(Join("바리"))
				o.complete("o2")
			}
		}
		return
	}
	pass := o.choice("pass", "어느 귀족과 수송 협약을 맺겠습니까?", "바리의 동쪽 항로", "카푸아의 서쪽 항로")
	if pass == 0 {
		return
	}
	if o.once("pact") {
		o.act(MakeAlly([]string{"", "바리 귀족", "카푸아 공"}[pass]))
		o.complete("o" + itoa(pass))
	}
	at := northSite(o, "arrival", []string{"", "0.76,0.77", "0.55,0.77"}[pass])
	var chapel *Ent
	for _, e := range g.Ents {
		if !e.Dead && e.Owner == 0 && e.T == EBuilding && e.BK == BWonder {
			chapel = e
			break
		}
	}
	if chapel != nil {
		o.mark("chapel", northCoord(g, chapel.CX(), chapel.CY()), "예배당")
	}
	if o.done("art") {
		return
	}
	o.mark("dock", at, []string{"", "동쪽 항구", "서쪽 항구"}[pass])
	for i, job := range []string{"근위 기사", "시칠리아 석공", "모자이크 장인"} {
		key := "contract" + itoa(i)
		if v[key] < 0 {
			continue
		}
		u := g.E(int(v[key]))
		if u == nil || u.Owner != 0 {
			if *gold < 150 {
				o.status(Tf("%s 수송비 · 금 150 필요", job))
				return
			}
			if v[key] == 0 && o.choice(key, Tf("%s 수송 계약", job), "금 150 지불", "30초 뒤 고용") == 0 {
				return
			}
			if v[key] == 0 && v["choice:"+key] == 2 && !northDelay(o, key, true, 30) {
				o.status(job + " · 다음 배를 기다립니다.")
				return
			}
			if u = o.unit([]string{"knight", "villager", "villager"}[i], at, job); u == nil {
				return
			}
			*gold -= 150
			v[key] = float64(u.ID)
			o.say(job + " 도착. 예배당으로 이동하세요.")
		}
		if chapel == nil {
			o.status("대기념물 터를 마련하세요.")
			return
		}
		o.mark("escort", job, job+" 호송")
		if u.In != 0 || northDist(u, fpt{chapel.CX(), chapel.CY()}) > 8 {
			return
		}
		v[key] = -1
		if !chapel.Built {
			chapel.Progress = math.Max(chapel.Progress, math.Min(.98, chapel.Progress+.14))
		}
		o.say(job + "의 계약을 이행했습니다.")
	}
	o.complete("art")
}

func northCoalition(o *operation) {
	g, v, t := o.g, o.v, o.t
	switch o.ci {
	case 13:
		if v["retreat"] == 0 {
			switch o.choice("wing", "좌익과 중앙이 서로 다른 신호를 기다립니다.", "좌익 유인", "중앙 먼저 압박") {
			case 0:
				return
			case 1:
				northGroup(o, 1, 18, "0.22,0.30", false)
				northGroup(o, 2, 10, "0.28,0.30", true)
			case 2:
				northGroup(o, 0, 12, "0.56,0.50", true)
				northGroup(o, 2, 10, "0.42,0.5", true)
			}
			v["retreat"] = t + .001
			o.say("왼쪽 날개와 중앙 사이로 추격대를 끌어내세요.")
		}
		if t < v["retreat"]+15 || v["signal"] != 0 {
			return
		}
		crossing := "0.42,0.37"
		o.mark("signal", crossing, "예비대 집결지")
		switch o.choice("reserve", "추격대의 퇴로를 언제 끊습니까?", "지금 예비대 투입", "추격대가 깊이 오면") {
		case 0:
			return
		case 2:
			if o.foes(crossing, 20) < 3 && t < v["retreat"]+110 {
				return
			}
		}
		v["signal"] = 1
		o.act(Join("비타우타스의 리투아니아군"), Reinforce("polearm:6 guardknight:4", crossing))
		for _, e := range g.Ents {
			if northLive(e, 0) && e.ScenarioOrigin == 1 {
				g.CmdAttackMove(e, .48*float64(g.Map.W), .4*float64(g.Map.W))
			}
			if northLive(e, 2) && northDist(e, o.at(crossing)) < 18 {
				e.ScenarioSlowUntil = t + 30
			}
		}
	case 14:
		if o.done("load") {
			return
		}
		wall := o.choice("wall", "짐수레를 연결해 진을 칠까요?", "방벽 연결 · 60초", "즉시 출발")
		if wall == 0 {
			return
		}
		if o.once("barricade") {
			v["depart"] = t
			if wall == 1 {
				v["depart"] = t + 60
				o.act(WallLine("me", "0.445,0.465", "0.485,0.44", false), WallLine("me", "0.515,0.44", "0.555,0.465", false))
			}
		}
		if t < v["depart"] {
			o.status("짐수레 해체까지 " + itoa(int(v["depart"]-t)) + "초")
			for _, e := range g.Ents {
				if e.T == EUnit && !e.Dead && e.Owner > 0 && northDist(e, o.at("C")) < 12 {
					e.ScenarioSlowUntil = t + 2
				}
			}
			return
		}
		load := o.choice("load", "남은 수레에 무엇을 싣겠습니까?", "문서와 적 진지 지도", "부상자와 약품")
		if load == 0 {
			return
		}
		if o.once("loadCart") {
			o.unit("tradecart", northSite(o, "launch", "C"), "쿠트나호라 짐수레")
			if load == 1 {
				o.act(Reveal("헝가리 포위군"), Reveal("독일 포위군"), Reinforce("siegegun:1", "C"))
			} else {
				o.act(Reinforce("monk:2", "C"))
				for _, e := range g.Ents {
					if northLive(e, 0) {
						e.HP = e.St.HP
					}
				}
			}
		}
		u := g.byLabel("쿠트나호라 짐수레")
		if u == nil || u.Owner != 0 {
			o.m.lose(g, "귀중한 짐을 실은 수레를 빼앗겼습니다.")
			return
		}
		o.mark("load", "쿠트나호라 짐수레", "짐수레")
		o.mark("road", "N", "북쪽 퇴로")
		if u.In == 0 && northDist(u, o.at("N")) <= 10 {
			o.complete("load")
		}
	case 15:
		side := o.choice("khan", "세 칸의 동맹에서 한 부대를 떼어내세요.", "교역로 보장", "포로 돌려보내기")
		if side == 0 || !o.once("pact") {
			return
		}
		path := "0.42,0.29"
		if side == 2 {
			path = "0.42,0.71"
		}
		northDefect(o, 1, 6, side == 1)
		northGroup(o, 1, 14, path, true)
		o.act(Reveal(path))
		o.mark("flank", path, "우회 기병대")
		o.say([]string{"", "상단과 함께 기병이 합류합니다. 북쪽 우회를 조심하세요.", "포로의 일족이 합류합니다. 남쪽 우회를 막으세요."}[side])
	case 16:
		if !o.done("o1") || o.done("o3") {
			return
		}
		for i, area := range []struct{ at, name string }{{"0.68,0.33", "부교"}, {"0.77,0.52", "선단 보급소"}, {"크테시폰", "시내"}} {
			if int(v["post"]) != i {
				continue
			}
			key := "post" + itoa(i)
			pos := northSite(o, key, area.at)
			n, d := 4, 20.0
			if i == 2 {
				n, d = 6, 15
			}
			o.mark(key, pos, area.name+" · "+itoa(n)+"명 "+itoa(int(d))+"초")
			if o.once(key) {
				o.act(Wave("크테시폰", "mountedbow:4", pos))
			}
			if !o.hold(key, pos, 8, n, d) {
				return
			}
			v["post"]++
			if i == 1 {
				o.complete("o2")
			}
			if i == 2 {
				o.act(Join("크테시폰"))
			}
		}
		if !o.done("o4") {
			return
		}
		switch o.choice("expedition", "페르시아만에 도착했습니다. 군단의 진로는?", "원정 지속", "부교로 철수") {
		case 1:
			if o.once("coast") {
				o.act(Reinforce("uu:6", "0.82,0.56"))
			}
			o.mark("coast", "0.9,0.62", "해안 교두보 · 5명")
			if o.hold("coast", "0.9,0.62", 12, 5, 12) {
				o.complete("o3")
			}
		case 2:
			at := northSite(o, "post0", "0.68,0.33")
			o.mark("back", at, "트라야누스 · 군단 철수")
			if g.whoAt("트라야누스", o.at(at), 9) && o.count(at, 9) >= 3 {
				o.complete("o3")
			}
		}
	}
}

func northHarald(o *operation) {
	g, v, t := o.g, o.v, o.t
	switch o.ch {
	case 3:
		switch o.choice("sea", "해적의 보급망을 어떻게 끊습니까?", "약탈선 추적", "상선 호위") {
		case 1:
			if v["track"] == 0 {
				close := false
				for _, e := range g.Ents {
					if e.Owner < 1 || e.Dead || !e.IsShip() {
						continue
					}
					if northShips(o, northCoord(g, e.X, e.Y), 12) > 0 {
						close = true
						break
					}
				}
				o.status("적 선박 12칸 안에서 8초간 돛을 추적하세요.")
				if !northDelay(o, "track", close, 8) {
					return
				}
				v["track"] = 1
				o.act(Reveal("크레타 해적"))
			}
			sea := northSea(o, "hidden", "home", "0.5,0.8")
			o.mark("hidden", sea, "숨은 보급항 · 3척")
			if northDelay(o, "block", northShips(o, sea, 10) >= 3, 15) {
				o.complete("o1")
				o.complete("o2")
			}
		case 2:
			if o.once("merchant") {
				o.unit("transport", "home", "에게해 상선")
			}
			e := g.byLabel("에게해 상선")
			if e == nil || e.Owner != 0 {
				o.status("상선을 잃었습니다. 두 선착장을 파괴하세요.")
				return
			}
			sea := northSea(o, "customs", "home", "0.61,0.72")
			o.mark("customs", sea, "세관 · 상선과 군선 2척")
			o.mark("merchant", "에게해 상선", "상선")
			if northDist(e, o.at(sea)) < 10 && g.count(0, func(b *Ent) bool { return b.IsShip() && b.IsMilitary() && northDist(b, o.at(sea)) <= 10 }) >= 2 {
				o.act(Gift(0, 0, 300, 0))
				o.complete("o1")
				o.complete("o2")
			}
		}
	case 8:
		beacon := o.choice("beacon", "야간에 흩어진 선단을 어떻게 모을까요?", "봉화로 호출 · 20초", "새벽까지 대기 · 120초")
		if beacon == 0 {
			return
		}
		if o.once("night") {
			v["arrive"] = t + 120
			if beacon == 1 {
				v["arrive"] = t + 20
				o.act(Wave("스벤의 대함대", "flameship:3", "0.53,0.30"))
				for _, e := range g.Ents {
					if northLive(e, 0) && e.IsShip() {
						northGroup(o, 1, 6, northCoord(g, e.X, e.Y), true)
						break
					}
				}
			}
		}
		if t >= v["arrive"] && o.once("fleet") {
			o.act(Reinforce("sailoar:6", "N"))
		}
	case 11:
		a, b := northSite(o, "west", "0.56,0.47"), northSite(o, "east", "0.71,0.46")
		o.mark("west", a, "서쪽 둑 · 3명")
		o.mark("east", b, "동쪽 둑 · 3명")
		if northDelay(o, "divide", o.count(a, 6) >= 3 && o.count(b, 6) >= 3, 12) && o.once("cut") {
			o.remember("ships", 2)
			o.act(MakeAlly("모르카의 군대"), MakeAlly("에드윈의 군대"))
			o.say("지휘가 끊긴 두 군대가 항복합니다. 리콜로 돌아갈 배 두 척을 지켰습니다.")
			o.complete("o1")
			o.complete("o2")
		}
	case 12:
		bridge := northSite(o, "bridge", "0.70,0.47")
		if o.once("ships") {
			v["boats"] = o.past("ships")
			for i := 1; i <= int(v["boats"]); i++ {
				if ship := o.unit("transport", "리콜의 배", "풀포드 피란선 "+itoa(i)); ship != nil {
					goal := o.at(northSea(o, "return", "리콜의 배", "0.83,0.56"))
					g.CmdMove(ship, goal.X, goal.Y)
				}
			}
		}
		if !o.done("o1") {
			o.mark("bridge", bridge, "다리 · 4명 사수")
			if o.count(bridge, 8) >= 4 {
				v["timeHeld"] += math.Max(0, math.Min(1, t-v["clock"]))
			}
			v["clock"] = t
			if int(v["timeHeld"]/45) > int(v["sailed"]) {
				v["sailed"]++
				v["boats"]++
				if ship := o.unit("transport", "리콜의 배", "출항한 피란선 "+itoa(int(v["sailed"]))); ship != nil {
					goal := o.at(northSea(o, "return", "리콜의 배", "0.83,0.56"))
					g.CmdMove(ship, goal.X, goal.Y)
				}
			}
			o.status("다리 사수 " + itoa(int(v["timeHeld"])) + "초 · 피란선 " + itoa(int(v["boats"])) + "척")
			return
		}
		if o.done("o2") {
			return
		}
		dock := northSite(o, "dock", "리콜의 배")
		o.mark("dock", dock, "올라프 승선")
		olaf := g.byLabel("올라프 하랄손")
		if olaf == nil {
			return
		}
		if olaf.In != 0 {
			if b := g.E(olaf.In); b != nil && b.Label == "리콜의 마지막 배" {
				o.complete("o2")
			} else {
				o.status("올라프를 리콜 부두에 내려 마지막 배로 옮기세요.")
			}
			return
		}
		if northDist(olaf, o.at(dock)) > 8 {
			return
		}
		last := o.unit("transport", dock, "리콜의 마지막 배")
		if last == nil || !g.canGarrison(olaf, last) {
			o.status("선착장에서 마지막 수송선을 기다립니다.")
			return
		}
		g.enter(olaf, last)
		o.say("피란선 " + itoa(int(v["boats"])) + "척 뒤로 올라프가 마지막 배에 올랐습니다.")
		o.complete("o2")
	}
}

func northBattles(o *operation) {
	g, v, t := o.g, o.v, o.t
	switch o.ci {
	case 18:
		at := northSite(o, "line", "0.46,0.45")
		p := o.at(at)
		foot := g.count(0, func(e *Ent) bool { return northLive(e, 0) && e.U.Cat == "infantry" && northDist(e, p) <= 7 })
		o.mark("line", at, "방진 "+itoa(foot)+"/8")
		if foot >= 8 {
			for _, e := range g.Ents {
				if northLive(e, 2) && northCav(e) && northDist(e, p) <= 9 {
					e.ScenarioSlowUntil = t + 2
				}
			}
		}
		if o.done("o4") || o.count("우마이야군", 9) >= 3 {
			if o.once("turn") {
				v["turn"] = t + 45
				o.say("기병이 약탈품을 지키러 돌아섭니다.")
				northGroup(o, 2, 12, "우마이야군", false)
			}
		}
		if v["turn"] > t {
			o.status("창고 방면으로 기병 이탈 · " + itoa(int(v["turn"]-t)) + "초")
			if o.once("turn/" + itoa(int(t)/6)) {
				northGroup(o, 2, 12, "우마이야군", false)
			}
		}
		if foot < 8 {
			o.status("대열에 틈이 벌어졌습니다. 돌격에 주의하세요.")
		}
	case 19:
		switch o.ch {
		case 1:
			for i, at := range []string{"0.38,0.22", "0.55,0.38"} {
				k := "baron" + itoa(i)
				if v[k] > 0 {
					continue
				}
				point := northSite(o, k, at)
				o.mark(k, point, "남작의 휘장 · 2명")
				if o.hold(k, point, 5, 2, 6) {
					northDefect(o, 2, 3, true)
					v[k] = 1
					o.say("남작이 공작에게 충성을 맹세하고 반란군 호위대를 떠났습니다.")
				}
			}
		case 3:
			for i, at := range []string{"0.81,0.75", "0.71,0.60"} {
				k := []string{"port", "ridge"}[i]
				if v[k] > 0 {
					continue
				}
				x, y, ok := g.landNear(int(o.at(at).X), int(o.at(at).Y), 25)
				if ok {
					at = northCoord(g, float64(x)+.5, float64(y)+.5)
				}
				o.mark(k, at, []string{"항만 망루", "능선 망루"}[i])
				if g.count(0, func(e *Ent) bool {
					return e.T == EBuilding && e.BK == BTower && e.Built && northDist(e, o.at(at)) <= 10
				}) > 0 {
					v[k] = 1
					o.remember(k, 1)
					if i == 0 {
						o.act(Reinforce("knight:4 xbow:6", at))
					} else {
						o.act(Reveal("서식스 민병"))
					}
				}
			}
		case 4:
			northHastings(o)
		}
	case 20:
		northAgincourt(o)
	}
}

// Both the horse and a pursuing militiaman must actually travel away from
// the shield wall. Merely entering its radius cannot trigger a breach.
func northHastings(o *operation) {
	g, v := o.g, o.v
	if o.once("lookout") {
		if o.past("ridge") > 0 {
			o.act(Reveal("해럴드의 방패벽"), Reveal("퓌르드 민병"))
		}
		if o.past("port") > 0 {
			o.act(Reinforce("knight:4 xbow:4", o.m.scn.AtS))
		}
	}
	if v["breached"] != 0 {
		return
	}
	point := o.at("퓌르드 민병")
	lure := g.E(int(v["lure"]))
	if lure == nil {
		o.mark("lure", "퓌르드 민병", "기병으로 유인")
		for _, e := range g.Ents {
			if northLive(e, 0) && northCav(e) && northDist(e, point) <= 9 {
				lure = e
				v["lure"] = float64(e.ID)
				v["distance"] = 0
				for _, h := range g.Ents {
					if northLive(h, 2) {
						v["start/"+itoa(h.ID)] = northDist(h, point)
						g.CmdAttack(h, lure)
					}
				}
				o.say("민병이 쫓아옵니다. 말을 돌려 언덕에서 멀어지세요.")
				break
			}
		}
	}
	if lure == nil {
		return
	}
	travelled := 0.
	for _, e := range g.Ents {
		if !northLive(e, 2) {
			continue
		}
		if start, ok := v["start/"+itoa(e.ID)]; ok && math.Hypot(e.X-lure.X, e.Y-lure.Y) <= 14 {
			dist := northDist(e, point) - start
			travelled = math.Max(travelled, math.Min(dist, northDist(lure, point)-7))
		}
	}
	v["distance"] = math.Max(v["distance"], travelled)
	d := int(v["distance"])
	o.status("민병 추격 거리 " + itoa(d) + "칸 · 5칸부터 방패벽 이탈")
	if d < 5 {
		return
	}
	// More pursuers abandon the shield wall as the feint draws them further.
	want := min(14, d)
	decoys := 0
	for _, e := range g.Ents {
		if !northLive(e, 1) || e.Hero || !e.IsMilitary() {
			continue
		}
		decoys++
		if decoys > want {
			break
		}
		if o.once("draw" + itoa(e.ID)) {
			g.CmdMove(e, lure.X, lure.Y)
		}
	}
	switch o.choice("breach", "예비대를 어느 쪽으로 보냅니까?", "유인 기병 구출", "방패벽 돌파") {
	case 0:
		return
	case 1:
		o.act(Reinforce("pike:6 xbow:4", northCoord(g, lure.X, lure.Y)))
		lure.HP = lure.St.HP
	case 2:
		pos := northSite(o, "gap", "0.77,0.70")
		o.act(Reinforce("knight:"+itoa(3+want/2)+" ram:1", pos))
	}
	v["breached"] = 1
}

func northAgincourt(o *operation) {
	g, v, t := o.g, o.v, o.t
	gate := northSite(o, "mud", "0.60,0.135")
	p := o.at(gate)
	dry := o.choice("mud", "밤새 비가 내렸습니다. 마른 둑을 남깁니까?", "둑을 남긴다", "둑도 터뜨린다")
	o.mark("mud", gate, "진창 · 목책 배치")
	var stakes, bows, horse []*Ent
	for _, e := range g.Ents {
		if e.Dead || e.In != 0 {
			continue
		}
		if e.Owner == 0 && e.T == EBuilding && e.Built && e.BK == BPalisade && northDist(e, p) <= 9 {
			stakes = append(stakes, e)
		}
		if e.T != EUnit || e.IsShip() {
			continue
		}
		if e.Owner == 0 && e.U.Cat == "archer" {
			bows = append(bows, e)
		}
		if e.Owner == 1 && northCav(e) {
			horse = append(horse, e)
		}
		if northDist(e, p) <= 10 && (dry != 1 || math.Abs(e.X-p.X) > 2) {
			e.ScenarioSlowUntil = t + 1
		}
	}
	if o.done("o1") {
		return
	}
	for _, c := range horse {
		for _, b := range stakes {
			if northDist(c, fpt{b.CX(), b.CY()}) > 4 {
				continue
			}
			for _, a := range bows {
				if northDist(a, fpt{b.CX(), b.CY()}) > 12 {
					continue
				}
				// Opposite sides of this particular fence section.
				if (a.X-b.CX())*(c.X-b.CX())+(a.Y-b.CY())*(c.Y-b.CY()) >= 0 {
					continue
				}
				c.ScenarioSlowUntil = t + 6
				c.Cool = math.Max(c.Cool, 1)
				if o.once("stopped" + itoa(c.ID)) {
					v["stops"]++
				}
				break
			}
		}
	}
	o.status("기병 저지 " + itoa(int(v["stops"])) + "/3 · 돌격로 목책 " + itoa(len(stakes)) + "칸")
	if v["stops"] >= 3 || len(horse) == 0 && len(stakes) >= 3 {
		o.complete("o1")
	}
}
