package main

import (
	"fmt"
	"math"
)

// Operations listed in display order. Stable chapter indices in saves stay untouched.
func configureFrontier(ci, ch int, s *Scn) {
	obj := func(id string) *ScnObj {
		for _, a := range s.Objs {
			if a.ID == id {
				return a
			}
		}
		panic(id)
	}
	event := func(id, text string) { a := obj(id); a.Kind, a.Text, a.Args = "event", text, nil }
	switch ci*100 + ch {
	case 7604:
		s.Tip("확보한 하역장에 적을 들이지 않으면 다음 장의 군량 수레에 호위대가 붙습니다.")
	case 7605:
		s.Tip("백강의 하역장을 무사히 지켰다면 군량 수레와 함께 창병 넷이 출발합니다.")
	case 7704:
		s.Tip("점령한 오아시스에 병력을 보내 물과 군량을 채우세요. 구자는 식량, 우전은 말의 치료, 소륵은 양쪽을 지원합니다.")
	case 7705:
		s.Opt("archives", "문서고와 귀환로에 각각 3명씩 경비 배치", "event").Then("o2").Tip("경비대를 나누면 두 곳을 모두 지켜 퇴각 지원을 얻고, 집중하면 동문에 증원이 옵니다.")
	case 7801:
		obj("leader").Text = "두 길목에서 로베르를 고립시키거나 격파"
		s.Tip("만수라 합류 후 두 길목에 각각 세 명을 두세요. 7분 안에 안쪽으로 들어온 로베르의 퇴로를 끊으면 항복합니다.")
	case 7802:
		event("back", "몽골 전위 유인 후 양쪽 고지에 각 3명 배치")
		s.Brief[1] = "바이바르스가 전위를 유인하면 두 고지에 복병을 세워라. 적이 골짜기에 들어와야 포위를 완성할 수 있다."
		s.Guide = []string{"양쪽 고지에 각각 3명 이상을 두세요. 전위가 골짜기에 있을 때 신호를 보내야 합니다.", "너무 일찍 신호를 보내면 적이 남쪽으로 우회합니다. 전위가 전멸했다면 고지 두 곳을 지키면 됩니다."}
	case 7903:
		s.Tip("동쪽을 먼저 뚫으면 식량, 남쪽부터 열면 목재를 싣고 다음 피란길에 오릅니다.")
	case 7904:
		s.Tip("목재를 실어 왔다면 서쪽 교량을 복구해 초소를 우회할 수 있습니다. 식량은 추격군의 출발을 늦춥니다.")
	case 8006:
		obj("fleet").Text = "적 선착장 파괴 또는 퇴로 봉쇄"
		s.Tip("썰물 때 말뚝 위로 유인한 배에 접근해 나포하세요. 시간이 지나면 물목에 6척을 45초간 두어 퇴로를 닫을 수 있습니다.")
	case 8105:
		s.Tip("전위가 도하를 시작하면 수문을 여세요. 늦추면 본진에 기병이 몰려오지만 적의 보급 진지가 고립됩니다.")
	case 8205:
		s.Tip("수비를 끝낼 때 남은 식량의 3분의 1을 영창으로 보냅니다. 최대 600입니다.")
	case 8206:
		s.Tip("귀환 명령 뒤 90초 동안 후송대를 부르거나 후위 진지를 보강할 수 있습니다.")
	case 8302:
		s.Tip("수문은 90초마다 바꿀 수 있습니다. 닫힌 운하는 양쪽 함선을 모두 막습니다. 관측소에 병력을 두면 적의 다음 운항로를 알 수 있습니다.")
	case 8401:
		s.Tip("메스번에서 합류한 생존자를 서북쪽 산길로 호위하면 위어데일에서 길잡이로 돌아옵니다.")
	case 8409:
		s.Tip("메스번에서 함께 탈출한 전우가 귀환로를 정찰합니다.")
	case 8504:
		event("talk1", "약탈대 격파 후 사냥터를 4명으로 20초 수비")
		obj("talk1").After = "road"
		obj("talk1").Hidden = true
		obj("talk2").Text = "남쪽 마을에 겨울 식량 600 전달"
		obj("talk2").Args = []string{"남쪽 숙신 마을", "600", "0", "0"}
		s.Guide = []string{"약탈대의 탑을 무너뜨리고 사냥터를 되찾아 동쪽 마을과 약속을 맺으세요.", "남쪽은 식량만 필요합니다. 주민을 보내기 전에 600을 비축하세요."}
	case 8612:
		*s = *S(s.Title, "668", "tarno_confluence", "성 밖의 집마다 밤새 등불이 켜졌다. 문을 닫으라는 명령은 왔지만, 마지막 피란 행렬은 아직 들판에 있다.", "성밖 주민을 성 안으로 들이고 북쪽 길을 연 뒤 항복 사절과 함께 피란하라. 성이 함락되어도 구출은 계속된다.").Civ("goguryeo").Code("GK12D").Sz(176).Age(3).Me("both", "villager:12 hoplite:18 bowman:16 cav:6 priest:3", "0.76,0.42").Res(800, 900, 500, 400).
			Hero("고구려 수비대장", "cav").Enemy("나당 공성군", "silla", "0.23,0.46", "camp", "hoplite:14 bowman:14 catapult:4").Static().Enemy("당 추격대", "zhongyuan", "0.35,0.22", "outpost", "cav:12 bowman:6").Static().
			Obj("refuge", "성밖 주민 12명 중 6명 이상을 성 안으로 호위", "event").Obj("pass", "북쪽 피란로를 병사 5명으로 25초 확보", "event").
			Obj("envoy", "항복 사절과 구출 주민 6명을 북동쪽으로 호위", "event").Then("refuge", "pass").
			Every(105, 95, 8, Wave("나당 공성군", "hoplite:7 bowman:4 catapult:1", "0.38,0.46")).
			Every(170, 135, 6, Wave("당 추격대", "cav:6", "0.49,0.22")).
			Tip("두 마을의 주민은 직접 지휘할 수 있습니다. 성 안으로 들인 뒤 북동쪽 피란처까지 다시 호위하세요.", "항복 사절과 수비대장을 잃으면 패배합니다. 구출한 주민과 귀환한 병사의 수가 마지막 기록에 남습니다.")
	case 8701:
		obj("block1").Text = "북항 파괴 또는 북항 상선 회항"
		obj("block2").Text = "이집트 항구 파괴 또는 곡물선 회항"
		s.Opt("flagship", "달아나는 안토니우스의 기함 추격", "event")
		s.Guide = []string{"항구를 파괴하거나 수송로에 배 세 척을 20초간 유지해 중립 상선을 돌려보내세요.", "해협에 다섯 척을 남겨 두어야 합니다. 기함을 추격하면 금을 얻지만 봉쇄가 풀릴 수 있습니다."}
	case 8702:
		event("east", "동방 군단과 급료 협상 또는 다뉴브 군단에 군량 지급")
		event("supply", "군량 1200을 시민 또는 군단에 배분")
		obj("rome").Text = "열린 성문으로 진입하거나 로마 요새 함락"
		s.Evs = nil
		s.On("cremona", Reinforce("catapult:3 swordfoot:10", "0.58,0.4"))
		waves56(s, "로마 수비군", "swordfoot:6 cav:3", "0.76,0.7", 4)
		s.Guide = []string{"동방 군단은 현지 교섭과 금 300을, 다뉴브 군단은 즉각적인 군량 500을 요구합니다.", "크레모나 승리 후 군량 1200을 나눠 주세요. 시민을 택하면 성문이 열리고 군단을 택하면 공성 장비를 얻습니다."}
	case 8703:
		s.Brief = []string{"발레리아누스를 찾는 사절이 국경에서 포로 명부의 절반을 건네받았다. 황제의 이름이 적힐 줄은 비어 있었다.", "사절을 동쪽 회담장으로 보내고 호송대장은 북쪽 기록소에서 명부를 확인하라. 회담이 끝나기 전에 풀려난 이들과 함께 서쪽으로 돌아가야 한다."}
		s.Guide = []string{"교섭 기한은 12분입니다. 사절과 호송대장은 서로 다른 길로 움직입니다. 주둔지의 탑을 무너뜨릴 필요는 없습니다.", "부상자 4명은 즉시 풀려납니다. 증인을 찾으면 8명을 구할 수 있지만 9분 뒤 북로에 적이 나타납니다. 사절과 석방된 포로 전원을 귀환시키세요."}
		s.Tokens56 = nil
		s.Objs = nil
		s.Evs = nil
		s.Hero("로마 교섭 사절", "priest")
		s.Obj("parley", "사절을 동쪽 회담장으로 보내 황제의 행방 탐문", "escort", "로마 교섭 사절", "0.53,0.48", "9").
			Obj("ledger", "호송대장으로 북쪽 기록소의 포로 명부 대조", "escort", "로마 호송대장", "0.37,0.28", "9").
			Obj("release", "교섭 대상 선택 및 포로 인수", "event").Then("parley", "ledger").
			Obj("return", "12분 이내 사절과 석방 포로 전원 서쪽 귀환", "event").Then("release").
			At(540, Wave("북쪽 사산 기병 주둔지", "cav:6", "0.45,0.29"), Say("정찰병", "북쪽 길에 기병이 나타났다. 남쪽으로 돌아가라!")).
			On("parley", Say("통역관", "황제께서는 이 명부에 없소. 다른 사람들은 오늘 밤에 데려갈 수 있소."))
		s.Ending = "국경을 넘은 말 한 필에 안장만 남았다. 사절은 목숨을 건진 사람들의 이름을 하나씩 읽어 내려갔다."
	case 8704:
		s.Tip("황제가 적 기병을 오래 끌고 돌아올수록 추격대가 지칩니다. 퇴로를 열어 주면 일부가 귀순해 사절을 호위합니다.")
	case 8801:
		s.Objs = s.Objs[:2]
		s.Evs = nil
		s.Obj("signals", "보급 후 4분 내 제갈량과 전투선 4척 합류", "event").Then("supply").
			Obj("return", "제갈량과 전투선 3척 이상 서쪽으로 귀환", "event").Then("signals").
			On("alliance", Gift(400, 300, 150, 0)).On("supply", Reinforce("trireme:5", "0.29,0.78"), Say("주유", "두 번째 횃불이 보이면 물길을 열겠소.")).
			On("signals", Spawn("주유의 함대", "firegalley:5 trireme:5", "0.36,0.77"), alliedAttack56("주유의 함대", "조조의 수군"), CutSupply("조조의 수군"))
		s.Guide = []string{"보급을 인계하기 전에 기동 함대를 대기시키세요. 신호대에 제갈량, 앞바다에 전투선 4척이 동시에 있어야 합니다.", "작전 개시 후 공격은 주유에게 맡깁니다. 제갈량을 본진으로, 전투선 3척을 서쪽 바다로 돌려보내세요."}
	case 8805, 8806, 8809:
		s.Tip("귀환로까지 살아서 돌아온 병사 중 일부가 다음 장의 공병대와 길잡이로 합류합니다.")
	case 8810:
		s.Tip("승상 사후에 불을 오래 피우면 적의 눈을 돌릴 수 있습니다. 즉시 출발하면 추격을 감수해야 합니다.")
	case 8902:
		s.Tip("공물을 더 요구하면 프랑크군이 하류에 봉쇄선을 폅니다. 바로 출항할 경우 하류 항로를 먼저 정찰합니다.")
	case 8904, 8905:
		s.Tip("협정으로 얻은 말은 연락망을 엽니다. 강탈한 말은 바로 쓸 수 있으나 다음 장에서 적의 증원이 빨라집니다.")
	}
}

func frontierNear(o *operation, e *Ent, at string, r float64) bool {
	if e == nil || e.Dead || e.In != 0 {
		return false
	}
	p := o.at(at)
	return math.Hypot(e.X-p.X, e.Y-p.Y) <= r
}
func frontierGroup(o *operation, at string, r float64, owner int, ships bool) []*Ent {
	var out []*Ent
	for _, e := range o.g.Ents {
		if e.T == EUnit && e.Owner == owner && e.IsShip() == ships && e.IsMilitary() && frontierNear(o, e, at, r) {
			out = append(out, e)
		}
	}
	return out
}
func frontierOrder(o *operation, fac, at string, limit int) {
	p := o.at(at)
	for _, e := range o.g.Ents {
		if !e.Dead && e.Owner == o.m.facPID(fac) && e.IsMilitary() && e.T == EUnit && e.In == 0 {
			o.g.CmdMove(e, p.X, p.Y)
			limit--
			if limit == 0 {
				return
			}
		}
	}
}
func frontierWater(o *operation, key, target string) string {
	return classicalZone(o, key, target, true)
}
func frontierWait(o *operation, key string, seconds float64) bool {
	if _, ok := o.v[key]; !ok {
		o.v[key] = o.t
	}
	return o.t-o.v[key] >= seconds
}
func tickFrontier(o *operation) {
	g, m, t, v := o.g, o.m, o.t, o.v
	p := g.P[g.Human]
	switch o.ci*100 + o.ch {
	case 7604:
		if o.done("landing") {
			if o.foes("0.45,0.55", 11) > 0 {
				v["pillaged"] = 1
			}
			o.remember("landing", 1-v["pillaged"])
			if v["pillaged"] == 0 {
				o.mark("pier", "0.45,0.55", "하역장 방비")
			}
		}
	case 7605:
		if o.past("landing") == 1 && o.once("guard") {
			o.act(Reinforce("hoplite:4", "0.22,0.46"))
			o.say("백강에서 돌아온 창병이 수레를 호위합니다.")
		}
	case 7704:
		for i, n := range []string{"구자", "우전", "소륵"} {
			if !o.done([]string{"o1", "o2", "o3"}[i]) || t < v[n] {
				continue
			}
			o.mark(n, n, n+" 우물")
			if o.count(n, 12) == 0 {
				continue
			}
			v[n] = t + 90
			water := []int{180, 60, 120}[i]
			p.Res[0] += float64(water)
			for _, e := range frontierGroup(o, n, 12, 0, false) {
				if e.St.Spd >= 1.1 {
					e.HP = math.Min(e.St.HP, e.HP+[]float64{15, 65, 40}[i])
				}
			}
			o.say(Tf("%s에서 군량 %d을 얻고 군마를 치료했습니다.", n, water))
		}
	case 7705:
		if !o.done("o2") {
			return
		}
		d := o.choice("guard", "장안의 경비대를 어디에 배치할까?", "문서고와 퇴로에 나눠 배치", "동문에 병력 집중")
		if d == 2 && o.once("east") {
			o.act(Reinforce("hoplite:10 bowman:6", "0.36,0.42"))
		}
		if !o.done("archives") {
			o.mark("a", "0.3,0.3", "문서고")
			o.mark("b", "0.18,0.45", "철수로")
			if o.count("0.3,0.3", 10) >= 3 && o.count("0.18,0.45", 10) >= 3 {
				o.complete("archives")
				o.act(Gift(250, 300, 250, 0))
				if d == 1 {
					o.act(Reinforce("cav:12 priest:2", "0.3,0.34"))
				}
			}
		}
	case 7801:
		if !o.done("city") || o.done("leader") || t >= 420 {
			return
		}
		a, b, center := "0.4,0.39", "0.4,0.6", "0.39,0.5"
		o.mark("left", a, "북문 3명")
		o.mark("right", b, "남문 3명")
		h := g.byLabel("로베르 다르투아")
		if h == nil {
			return
		}
		if o.once("into") {
			frontierOrder(o, "십자군 전위", center, 8)
			pt := o.at(center)
			g.CmdMove(h, pt.X, pt.Y)
		}
		if frontierNear(o, h, center, 11) && o.count(a, 8) >= 3 && o.count(b, 8) >= 3 {
			o.act(MakeAlly("십자군 전위"), Say("로베르", "두 길이 모두 막혔다. 검을 거두겠다."))
			o.complete("leader")
		}
	case 7802:
		if !o.done("bait") || o.done("back") {
			return
		}
		route := "0.49,0.46"
		if v["divert"] > 0 {
			route = "0.51,0.62"
		}
		a, b := "0.43,0.41", "0.52,0.54"
		if v["divert"] > 0 {
			a, b = "0.45,0.57", "0.56,0.69"
		}
		o.mark("a", a, "서쪽 고지")
		o.mark("b", b, "동쪽 고지")
		o.mark("route", route, "진입로")
		left := g.count(m.facPID("몽골 전위"), func(e *Ent) bool { return e.T == EUnit && e.IsMilitary() })
		if t >= v["order"] && o.foes(route, 12) == 0 {
			frontierOrder(o, "몽골 전위", route, 10)
			v["order"] = t + 15
		}
		ready := o.count(a, 9) >= 3 && o.count(b, 9) >= 3
		entered := o.foes(route, 12) > 0 || left == 0
		o.status(Tf("계곡 안 전위 %d명 · 양쪽 고지에 3명씩 배치", o.foes(route, 12)))
		if v["wait"] == 0 && v["divert"] == 0 {
			d := o.choice("signal", "매복대가 보고 있다. 지금 신호를 보낼까?", "지금 봉쇄", "양쪽 고지 점령까지 대기")
			if d == 2 {
				v["wait"] = 1
			}
			if d == 1 && (!entered || !ready) {
				v["divert"] = 1
				v["order"] = 0
				o.say("복병을 발견한 적이 남쪽으로 우회합니다.")
				return
			}
		}
		if entered && ready && (v["wait"]+v["divert"] > 0 || v["choice:signal"] == 1) {
			o.complete("back")
		}
	case 7903:
		if (o.done("east") || o.done("south")) && o.once("cargo") {
			cargo := 2.
			if o.done("east") {
				cargo = 1
			}
			o.remember("caravan", cargo)
			o.say([]string{"", "동쪽 길로 식량을 보냈습니다.", "남쪽 길로 다리 수리용 목재를 보냈습니다."}[int(cargo)])
		}
	case 7904:
		if o.once("supply") {
			if o.past("caravan") == 1 {
				o.act(Gift(500, 0, 0, 0))
				if ai := g.P[m.facPID("원 공성군")].AI; ai != nil {
					ai.Passive += 200
				}
				o.say("식량을 싣고 우회해 추격을 200초 늦췄습니다.")
			}
			if o.past("caravan") == 2 {
				o.act(Gift(0, 400, 0, 0))
			}
		}
		if o.past("caravan") == 2 && o.done("people") && !o.done("road") {
			o.mark("bridge", "0.46,0.72", "가교 수리")
			o.status("병력 4명 · 25초 · 목재 300으로 초소 우회")
			if o.hold("bridge", "0.46,0.72", 11, 4, 25) && p.Res[1] >= 300 {
				p.Res[1] -= 300
				o.complete("road")
				o.act(Reveal("0.5,0.88"), Reinforce("pike:5", "0.48,0.83"))
			}
		}
	case 8006:
		at := frontierWater(o, "stake", "0.53,0.67")
		if !o.done("wait") {
			o.mark("stake", at, "유인 수역")
			return
		}
		if !frontierWait(o, "tide", 180) {
			o.mark("stake", at, "말뚝 · 나포")
			for _, e := range frontierGroup(o, at, 15, m.facPID("원 퇴각 함대"), true) {
				e.ScenarioSlowUntil = t + 4
				e.Ord = OIdle
				e.Path = nil
				if len(frontierGroup(o, at, 12, 0, true)) >= 2 {
					g.convertOwner(e, 0)
					o.say("말뚝에 걸린 적선을 나포했습니다.")
				}
			}
		} else {
			o.mark("pass", at, "물목 6척")
			o.status("전투선 6척으로 45초간 물목 봉쇄")
			if len(frontierGroup(o, at, 15, 0, true)) < 6 {
				delete(v, "close")
			} else if frontierWait(o, "close", 45) {
				o.complete("fleet")
			}
		}
	case 8105:
		if !o.done("ford") {
			return
		}
		d := o.choice("flood", "도하가 시작됐다. 언제 물길을 돌릴까?", "전위를 휩쓴다", "보급대가 건널 때까지 기다린다")
		if d == 1 && o.once("early") {
			for _, e := range frontierGroup(o, "도하 전위", 36, m.facPID("도하 전위"), false) {
				e.ScenarioSlowUntil = t + 120
				e.HP *= .45
			}
			o.act(Reinforce("pike:5", "0.4,0.4"))
		}
		if d == 2 {
			if o.once("raid") {
				o.act(Wave("남하 보급대", "lancer:6", "0.36,0.66"))
			}
			if frontierWait(o, "rear", 35) && o.once("cut") {
				o.act(CutSupply("남하 보급대"))
				for _, e := range frontierGroup(o, "남하 보급대", 28, m.facPID("남하 보급대"), false) {
					e.ScenarioSlowUntil = t + 180
					e.HP *= .45
				}
				o.say("후방 보급대가 고립됐습니다.")
			}
		}
	case 8205:
		if o.done("hold") && o.once("sacks") {
			n := math.Min(600, math.Floor(p.Res[0]/3))
			p.Res[0] -= n
			o.remember("sacks", n)
			o.say(Tf("영창으로 군량 %.0f을 보냈습니다.", n))
		}
	case 8206:
		if !o.done("battle") {
			return
		}
		if o.once("receipt") {
			p.Res[0] += o.past("sacks")
			o.say(Tf("언성에서 군량 %.0f이 도착했습니다.", o.past("sacks")))
		}
		if frontierWait(o, "depart", 90) {
			return
		}
		d := o.choice("rear", "귀환 전에 마지막 명령을 내려라.", "부상병 후송", "후위 진지 보강")
		if d != 0 && o.once("dispatch") {
			if d == 1 {
				for _, e := range g.Ents {
					if !e.Dead && e.Owner == 0 && e.T == EUnit && e.HP < e.St.HP*.65 {
						e.HP = e.St.HP
						g.CmdMove(e, float64(g.Map.W)*.5, float64(g.Map.W)*.88)
					}
				}
				o.act(Reinforce("monk:3", "0.5,0.85"))
			} else {
				o.act(Build("me", "tower", "0.47,0.74"), Reinforce("pike:9 xbow:6", "0.47,0.74"))
			}
		}
	case 8302:
		frontierCanals(o)
	case 8401:
		if o.done("rally") {
			n := g.count(0, func(e *Ent) bool {
				return e.ScenarioOrigin == m.facPID("메스번 생존자") && frontierNear(o, e, "0.15,0.18", 11)
			})
			o.remember("guides", float64(n))
			o.status(Tf("산길로 돌아온 메스번 생존자 %d명", n))
		}
	case 8409:
		if o.once("path") {
			for i, a := range []string{"0.22,0.18", "0.38,0.35", "0.56,0.49"} {
				if int(o.past("guides")) > i*4 {
					o.act(Reveal(a), Reinforce("scout:1", a))
					o.say("메스번에서 구한 길잡이가 귀환로를 밝힙니다.")
				}
			}
		}
	case 8504:
		if o.done("road") && !o.done("talk1") {
			o.mark("hunt", "0.55,0.38", "사냥터")
			if o.hold("hunt", "0.55,0.38", 11, 4, 20) {
				o.complete("talk1")
			}
		}
	case 8612:
		frontierPyongyang(o)
	case 8701, 8702, 8703, 8704:
		frontierRome(o)
	case 8801, 8805, 8806, 8807, 8809, 8810:
		frontierZhuge(o)
	case 8902:
		if g.Flags[rgFlag59("refused")] && o.once("block") {
			o.act(Wave("프랑크 증원군", "galley:3 fire:1", "0.24,0.5"))
			o.say("프랑크군이 하류에 봉쇄선을 폈습니다.")
		}
		if o.done("tribute") && o.once("depart") {
			o.act(Reveal("0.08,0.5"))
			if !g.Flags[rgFlag59("refused")] {
				o.act(Reinforce("longship:2", "0.2,0.5"))
			}
		}
	case 8904:
		if o.done("horses") {
			if g.Flags[rgFlag59("raided")] {
				o.remember("horse", 2)
				if o.once("ride") {
					o.act(Reinforce("lighthorse:4", "0.24,0.49"))
				}
			} else {
				o.remember("horse", 1)
				if o.once("news") {
					o.act(Reveal("0.55,0.23"), Gift(200, 0, 100, 0))
				}
			}
		}
	case 8905:
		if o.past("horse") == 1 && o.once("spy") {
			o.act(Reveal("0.82,0.22"), Reveal("0.82,0.78"))
			o.say("마을에서 두 왕의 진지를 알려 왔습니다. 적의 증원은 점령 뒤 120초 후에 도착합니다.")
		}
		if o.past("horse") > 0 && o.done("city") && frontierWait(o, "york", map[bool]float64{true: 120, false: 35}[o.past("horse") == 1]) && o.once("wave") {
			o.act(Wave("앨라의 군대", "footman:6 lighthorse:2", "0.75,0.25"))
		}
	}
}

// Canal traffic is represented by physical ships when the map has a navigable
// channel. The gate also controls the arrival of the respective land convoys.
func frontierCanals(o *operation) {
	if !o.done("city") || o.done("hold") {
		return
	}
	t, v := o.t, o.v
	if o.once("clock") {
		v["cityAt"] = t
	}
	period := int((t - v["cityAt"]) / 90)
	gate := fmt.Sprintf("sluice%d", period)
	at := []string{"0.38,0.36", "0.47,0.64"}
	lane := (int(o.g.S.Seed%7) + period*3 + period/2) % 2
	scout := "0.57,0.44"
	o.mark("watch", scout, "관측소")
	if o.count(scout, 9) > 0 {
		o.status("정찰 보고 · 다음 적선은 " + []string{"북쪽", "남쪽"}[lane] + " 운하로 진입")
	}
	d := o.choice(gate, "어느 수문을 닫을까? 같은 길의 보급선도 막힌다.", "북쪽을 닫는다", "남쪽을 닫는다")
	if d != 0 {
		v["gate"] = float64(d)
	}
	supply := (period / 2) % 2
	o.status(Tf("아군 보급선은 %s · 다음 통과까지 %.0f초", []string{"북쪽", "남쪽"}[supply], 90-math.Mod(t-v["cityAt"], 90)))
	for i, a := range at {
		tag := []string{"북", "남"}[i]
		if v["gate"] == float64(i+1) {
			tag += " · 폐쇄"
		}
		o.mark(a, a, tag)
		if v["gate"] == float64(i+1) {
			for _, e := range o.g.Ents {
				if e.IsShip() && frontierNear(o, e, a, 14) {
					e.Ord = OIdle
					e.Path = nil
				}
			}
		}
	}
	if period > 0 && o.once(fmt.Sprintf("cross%d", period)) {
		old := period - 1
		if int(v["gate"]) != 1+(int(o.g.S.Seed%7)+old*3+old/2)%2 {
			o.act(Wave("페구 공성 진지", "pike:4 xbow:3", at[(int(o.g.S.Seed%7)+old*3+old/2)%2]))
		} else {
			o.say("수문에 막힌 적 증원선이 돌아갔습니다.")
		}
		if int(v["gate"]) != 1+(old/2)%2 {
			o.act(Gift(240, 200, 0, 0))
		} else {
			o.say("보급선이 수문 앞에서 대기합니다.")
		}
	}
}
func frontierPyongyang(o *operation) {
	g := o.g
	safe, exit, pass := "0.76,0.42", "0.85,0.16", "0.73,0.24"
	if o.once("arrival") {
		o.unit("priest", safe, "항복 사절")
		for i := 0; i < 12; i++ {
			o.unit("villager", []string{"0.6,0.3", "0.65,0.63"}[i/6], fmt.Sprintf("성밖 주민 %d", i+1))
		}
		o.act(Build("me", "castle", "0.70,0.42"), Build("me", "tower", "0.72,0.47"))
	}
	envoy := g.byLabel("항복 사절")
	if envoy == nil || envoy.Owner != 0 {
		o.m.lose(g, "항복 사절이 피란로에 도달하지 못했습니다.")
		return
	}
	alive, entered, escaped := 0, 0, 0
	for i := 1; i <= 12; i++ {
		name := fmt.Sprintf("성밖 주민 %d", i)
		e := g.byLabel(name)
		if e == nil || e.Owner != 0 {
			continue
		}
		alive++
		if frontierNear(o, e, safe, 14) {
			o.v[name] = 1
		}
		if o.v[name] > 0 {
			entered++
			if frontierNear(o, e, exit, 13) {
				escaped++
			}
		}
	}
	if alive < 6 {
		o.m.lose(g, "남은 주민이 여섯 명보다 적습니다.")
		return
	}
	if entered >= 6 {
		o.complete("refuge")
	} else {
		o.mark("home", safe, "성 안")
		o.mark("north", "0.6,0.3", "북쪽 마을")
		o.mark("south", "0.65,0.63", "남쪽 마을")
	}
	if !o.done("pass") {
		o.mark("pass", pass, "피란로")
		if len(frontierGroup(o, pass, 10, 0, false)) < 5 || o.foes(pass, 10) > 0 {
			delete(o.v, "secure")
		} else if frontierWait(o, "secure", 25) {
			o.complete("pass")
		}
	}
	o.mark("exit", exit, "피란처")
	o.status(Tf("성 안 진입 %d명 · 피란처 도착 %d명 · 생존 %d명", entered, escaped, alive))
	if o.done("refuge") && o.done("pass") && escaped >= 6 && frontierNear(o, envoy, exit, 13) {
		n := len(frontierGroup(o, exit, 13, 0, false))
		o.complete("envoy")
		o.m.victory(g, fmt.Sprintf("평양성의 마지막 기록 · 주민 %d명과 병사 %d명이 북쪽 길을 넘었다.", escaped, n))
	}
}
func frontierRome(o *operation) {
	g, m, t, v := o.g, o.m, o.t, o.v
	p := g.P[g.Human]
	switch o.ch {
	case 1:
		for i, a := range []string{"0.42,0.74", "0.68,0.85"} {
			id := []string{"block1", "block2"}[i]
			if o.done(id) {
				continue
			}
			o.mark(id, a, []string{"북항 항로", "곡물 항로"}[i])
			if len(frontierGroup(o, a, 12, 0, true)) < 3 {
				delete(v, id)
			} else if frontierWait(o, id, 20) {
				o.complete(id)
				o.say("중립 상선의 선장이 닻을 올려 항구를 떠났습니다.")
			}
		}
		if o.done("block1") && o.done("block2") && !o.done("flagship") {
			if o.once("ship") {
				fleet := g.spawnGroup(1, unitID(g.P[1].Civ, "trireme"), 1, int(.7*float64(g.Map.W)), int(.84*float64(g.Map.W)))
				if len(fleet) > 0 {
					e := fleet[0]
					e.Label = "안토니우스의 기함"
					dest := o.at("0.93,0.82")
					g.CmdMove(e, dest.X, dest.Y)
				}
			}
			if e := g.byLabel("안토니우스의 기함"); e != nil {
				if frontierNear(o, e, "0.93,0.82", 6) {
					v["sailed"] = 1
				}
				if v["sailed"] == 0 {
					o.mark("flag", e.Label, "적 기함")
				}
			} else if v["sailed"] == 0 {
				o.complete("flagship")
				o.act(Gift(0, 0, 350, 0))
			}
		}
	case 2:
		if !o.done("east") {
			d := o.choice("pay", "누구의 충성을 먼저 살 것인가?", "동방에 금 300을 전달", "다뉴브에 식량 500을 지급")
			if d == 1 {
				o.mark("east", "동방의 군단", "동방 군단")
				o.status("동방 군단 주둔지에 금 300을 들고 접근")
				if p.Res[2] >= 300 && o.count("동방의 군단", 12) > 0 {
					p.Res[2] -= 300
					o.act(Join("동방의 군단"))
					o.complete("east")
				}
			} else if d == 2 {
				if p.Res[0] >= 500 {
					p.Res[0] -= 500
					o.act(Reinforce("cav:8 swordfoot:8", "0.25,0.4"))
					o.complete("east")
				} else {
					o.status("급료로 지급할 군량 500 필요")
				}
			}
		}
		if o.done("cremona") && !o.done("supply") && p.Res[0] >= 1200 {
			d := o.choice("ration", "로마로 갈 군량 1200을 누구에게 먼저 줄까?", "시민에게 배급", "군단에 지급")
			if d != 0 {
				p.Res[0] -= 1200
				o.complete("supply")
				if d == 1 {
					o.act(Act56("open56", "로마 수비군"), Reveal("로마 수비군"))
				} else {
					o.act(Reinforce("catapult:5 ram:3 hoplite:10", "0.63,0.58"))
				}
			}
		}
		if o.done("supply") && v["choice:ration"] == 1 {
			o.mark("rome", "로마 수비군", "시민이 연 성문")
			if o.count("로마 수비군", 15) >= 4 {
				o.complete("rome")
			}
		}
	case 3:
		if t > 720 {
			m.lose(g, "교섭 기한을 넘겨 국경이 닫혔습니다.")
			return
		}
		o.status(Tf("국경 폐쇄까지 %d초", int(math.Ceil(720-t))))
		if !o.done("parley") {
			o.mark("p", "0.53,0.48", "사절 회담")
		}
		if !o.done("ledger") {
			o.mark("l", "0.37,0.28", "포로 명부")
		}
		if !o.done("parley") || !o.done("ledger") {
			return
		}
		if !o.done("release") {
			d := o.choice("group", "누구부터 국경을 넘게 할까?", "몸값으로 부상자 4명 즉시 석방", "증인을 찾아 포로 8명 석방")
			if d == 0 {
				return
			}
			if d == 2 {
				o.mark("w", "0.47,0.69", "남쪽 증인")
				o.status("호송대장을 남쪽 증인에게 보내세요.")
				if !frontierNear(o, g.byLabel("로마 호송대장"), "0.47,0.69", 10) {
					return
				}
			} else {
				p.Res[2] = math.Max(0, p.Res[2]-math.Min(p.Res[2], 300))
			}
			for i := 1; i <= 4*d; i++ {
				e := o.unit("villager", "0.49,0.47", fmt.Sprintf("석방 포로 %d", i))
				if e != nil && d == 1 {
					e.HP = e.St.HP * .65
				}
			}
			v["prisoners"] = float64(4 * d)
			o.complete("release")
		}
		o.mark("r", "home", "국경 귀환")
		n := 0
		for i := 1; i <= int(v["prisoners"]); i++ {
			e := g.byLabel(fmt.Sprintf("석방 포로 %d", i))
			if e == nil || e.Owner != 0 {
				m.lose(g, "석방된 포로를 모두 지키지 못했습니다.")
				return
			}
			if frontierNear(o, e, "home", 15) {
				n++
			}
		}
		o.status(Tf("포로 귀환 %d / %d · 사절도 함께 귀환", n, int(v["prisoners"])))
		if n > 0 && n == int(v["prisoners"]) && frontierNear(o, g.byLabel("로마 교섭 사절"), "home", 15) {
			o.complete("return")
		}
	case 4:
		if !o.done("bait") {
			return
		}
		e := g.byLabel("아우렐리아누스")
		if e == nil {
			return
		}
		riders := frontierGroup(o, "아우렐리아누스", 22, m.facPID("팔미라 기병대"), false)
		if !o.done("return") && len(riders) > 0 {
			if v["lastX"] != 0 {
				v["distance"] += math.Min(3, math.Hypot(v["lastX"]-e.X, v["lastY"]-e.Y))
			}
			v["lastX"], v["lastY"] = e.X, e.Y
			if v["distance"] > 18 {
				for _, r := range riders {
					r.ScenarioSlowUntil = t + 25
				}
			}
			o.status(Tf("기병 유인 거리 %.0f / 18", v["distance"]))
		}
		if v["distance"] >= 18 {
			d := o.choice("way", "지친 기병에게 퇴로를 열어 줄까?", "귀순을 받고 사절을 호위", "추격을 멈추고 진지 보강")
			if d != 0 && o.once("amnesty") {
				if d == 1 {
					for i, r := range riders {
						if i >= 4 {
							break
						}
						g.convertOwner(r, 0)
					}
					o.unit("priest", "0.35,0.48", "귀순 사절")
					o.act(Reinforce("cav:3", "0.35,0.48"))
				} else {
					o.act(Build("me", "tower", "0.35,0.45"))
				}
			}
		}
		if o.done("return") && frontierNear(o, g.byLabel("귀순 사절"), "팔미라 왕성", 21) && o.once("opened") {
			o.act(Act56("open56", "팔미라 왕성"))
		}
	}
}
func frontierZhuge(o *operation) {
	t, g, m := o.t, o.g, o.m
	if o.ch == 1 {
		if !o.done("supply") {
			o.mark("fleet", "0.41,0.8", "함대 대기")
			return
		}
		if !o.done("signals") {
			o.mark("watch", "0.38,0.44", "신호대")
			o.mark("fleet", "0.41,0.8", "함대 합류")
			if frontierWait(o, "clock", 240) {
				m.lose(g, "약속한 출항 시각을 넘겼습니다.")
				return
			}
			o.status(Tf("출항까지 %.0f초 · 신호대에 제갈량과 함대 합류", 240+o.v["clock"]-t))
			if frontierNear(o, g.byLabel("제갈량"), "0.38,0.44", 11) && len(frontierGroup(o, "0.41,0.8", 15, 0, true)) >= 4 {
				o.complete("signals")
			}
		} else {
			o.mark("home", "home", "제갈량 귀환")
			o.mark("ships", "0.17,0.8", "함대 귀환")
			if frontierNear(o, g.byLabel("제갈량"), "home", 14) && len(frontierGroup(o, "0.17,0.8", 16, 0, true)) >= 3 {
				o.complete("return")
			}
		}
		return
	}
	if o.ch == 5 || o.ch == 6 || o.ch == 9 {
		for _, a := range m.scn.Objs {
			if a.Kind == "extract" {
				n := len(frontierGroup(o, a.Args[1], 15, 0, false))
				o.remember(fmt.Sprintf("veterans%d", o.ch), float64(n))
			}
		}
	}
	n := int(o.past(fmt.Sprintf("veterans%d", o.ch-1))) / 6
	if n > 0 && o.once("engineers") {
		o.act(Reinforce(fmt.Sprintf("villager:%d cav:2", min(n, 6)), m.scn.AtS), Reveal("0.43,0.65"))
		o.say("이전 원정의 생존자들이 공병과 길잡이로 합류했습니다.")
	}
	if o.ch == 10 && o.done("hold") {
		d := o.choice("fires", "마지막 불을 어떻게 할까?", "불을 지켜 추격을 늦춘다", "즉시 운구하고 엄호대를 붙인다")
		if d == 2 && o.once("rear") {
			o.act(Reinforce("hoplite:8", "0.2,0.6"), Spawn("사마의의 방어군", "cav:6", "0.36,0.64"))
			frontierOrder(o, "사마의의 방어군", "0.2,0.75", 30)
		}
		if d == 1 && !frontierWait(o, "torch", 45) {
			if e := g.byLabel("승상의 운구 수레"); e != nil {
				e.Ord = OIdle
				e.Path = nil
			}
			o.status(Tf("봉화 엄호 · 운구 출발까지 %.0f초", 45+o.v["torch"]-t))
		}
	}
}
