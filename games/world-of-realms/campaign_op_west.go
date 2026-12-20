package main

import (
	"fmt"
	"math"
)

// Keep existing scenario IDs. New fields are carried by the mission's operation log,
// never by mutating campaign templates while a battle is running.
func configureWest(ci, ch int, s *Scn) {
	obj := func(id string) *ScnObj {
		for _, q := range s.Objs {
			if q.ID == id {
				return q
			}
		}
		panic("missing western objective " + id)
	}
	event := func(id, text string) { q := obj(id); q.Kind, q.Text, q.Args = "event", text, nil }
	drop := func(trig, key string) {
		kept := s.Evs[:0]
		for _, e := range s.Evs {
			if e.Trig != trig || arg(e.Args, 0) != key {
				kept = append(kept, e)
			}
		}
		s.Evs = kept
	}
	guide := func(a, b string) { s.Guide = []string{a, b} }
	brief := func(text string) { s.Brief = []string{s.Brief[0], text} }
	switch ci*100 + ch {
	case 2:
		s.Tip("남쪽 보급소에서 챙긴 자루는 던디에서도 쓸 수 있습니다. 셀커크를 치기 전에 보급소를 확보하세요.")
	case 3:
		s.Tip("셀커크에서 보급품을 가져왔다면 충차를 받거나 공방용 목재와 금을 마련할 수 있습니다.")
	case 5:
		event("o2", "월리스를 북서 숲 또는 동쪽 오솔길로 철수시키기")
		event("o3", "월리스와 군사 12기를 같은 퇴로에 집결시키기")
		s.Opt("lost", "숲에 고립된 긴창병을 찾아 합류시키기", "event")
		s.Guide[len(s.Guide)-1] = "10분 뒤 두 퇴로 중 하나에 월리스를 보내세요. 생존 병력은 같은 퇴로에 모여야 집계됩니다. 고립된 긴창병에게 2기를 보내면 함께 철수할 수 있습니다."
	case 101:
		obj("o1").Optional = true
		obj("o2").After, obj("o2").Hidden = "", false
		drop("reach", "잔 다르크")
		s.On("o1", Say("장 드 메스", "군마 소리를 들켰군. 순찰대가 강변을 막는다!"), Spawn("부르고뉴 순찰대", "scout:3 footman:3", "0.56,0.43"), Reveal("0.56,0.43"))
		guide("잔을 시농 성으로 보내세요. 수도원을 지나치면 호위는 적지만 한밤중 강변의 검문을 피합니다.", "오세르 수도원에 들르면 지원병 다섯과 보급을 받습니다. 대신 강변에 부르고뉴 순찰대가 배치됩니다.")
	case 102:
		brief("잔을 성안에 들여보낸 뒤 동쪽 수송로나 남쪽 다리 중 한 곳을 열어라. 방앗간에 남은 밀이 다 떨어지기 전에 시민에게 밀가루를 나눠 줘야 한다.")
		obj("o2").Optional, obj("o3").Optional = true, true
		obj("o3").After = "o1"
		drop("obj", "o2")
		drop("obj", "o3")
		s.Obj("route", "생루 또는 투렐의 성 하나를 무너뜨려 보급로 열기", "event").Then("o1").
			Obj("bread", "밀가루 수레를 오를레앙 중심 회당으로 호송하기", "event").Then("route").
			Opt("fire", "성 밖 민병대 봉화대에 2기를 10초간 배치하기", "event").
			On("bread", Say("오를레앙 시민", "아이들 몫부터 빵을 잘라요. 이제 밤을 넘길 수 있겠어요."), Gift(600, 0, 0, 0))
		guide("입성 후 밀가루는 25분 분량입니다. 생루가 무너지면 동쪽 보급로에 호위병이 옵니다. 투렐을 먼저 치면 다리 북단에서 수레를 받아 짧은 길로 돌파합니다.", "수레를 중심 회당 10칸 안으로 들이세요. 잃으면 45초 뒤에 보충됩니다. 북서쪽 봉화대에 2기를 10초간 보내면 탤벗 진영의 다음 습격을 미리 알 수 있습니다.")
	case 103:
		drop("obj", "o2")
		drop("reach", "any")
		obj("o3").After = "o1,o2"
		s.Opt("stag", "달아나는 수사슴의 발자국에서 매복 방향 찾기", "event").Then("o1", "o2")
		guide("보장시와 자르조는 어느 쪽부터 쳐도 좋습니다. 두 성이 모두 함락되면 파테 수색을 시작합니다.", "수사슴이 달아나는 방향과 반대로 가세요. 발자국이 시작된 곳을 찾아가면 매복한 장궁대가 드러납니다.")
	case 106:
		s.Tip("포진지에서 군사 4기 이상이 지킨 시간 2분마다 포탄 한 묶음이 쌓입니다. 방어를 마친 후 대포를 보르도 성에서 24칸 안에 배치하면 추가 포격이 시작됩니다.")
	case 202:
		brief("성을 무너뜨릴 공방을 지어라. 방앗간의 장인들을 살려 두고 장비를 맡길지, 밀라노의 군량을 끊을지는 그대에게 달렸다.")
		obj("o1").Optional = true
		drop("time", "4")
		guide("방앗간의 파괴는 선택입니다. 밀라노의 방앗간이 남아 있으면 공방 근처의 공성 장비가 10초마다 수리됩니다.", "방앗간이 모두 무너지면 수리 지원은 사라집니다. 대신 적의 식량 비축이 사라져 병력을 다시 모으기 어려워집니다.")
	case 206:
		obj("o1").Kind = "extract"
		obj("o1").Text = "킬리키아 한곳에 슈바벤 공작과 군사 18기 집결"
		obj("o1").Args = []string{"슈바벤 공작 프리드리히", "킬리키아 아르메니아", "18", "15"}
		obj("o2").Optional = true
		event("o2", "나루에서 뗏목으로 병력 수송")
		guide("킬리키아 진영에서 15칸 이내에 공작과 군사 18기가 동시에 있어야 합니다.", "나루에 군사를 모으면 뗏목 두 척을 각각 운용할 수 있습니다. 한 척에 보병 6기 또는 치료가 필요한 군사 3기를 싣습니다.")
	case 303:
		event("o2", "상단 공물 3천을 받거나 약탈 후 맞선 수비대 돌파")
		drop("obj", "o1")
		drop("obj", "o2")
		drop("obj", "o3")
		s.On("o3", Gift(0, 0, 800, 0), Say("오네게시우스", "성벽에서 거둔 금은 상단 장부에 오르지 않소."))
		guide("아르네기스클루스를 쓰러뜨리면 상단과 약조합니다. 90초마다 교역소에 호위병 2기를 8초간 두면 공물 1천을 받습니다. 보유한 금은 세지 않습니다.", "약탈을 택하면 남은 수송은 끊기고 상단은 달아납니다. 약탈품을 챙긴 뒤 수도 수비대가 응수하면 진입로의 탑을 모두 무너뜨리세요.")
	case 304:
		event("o2", "언덕의 수레 진지를 지킨 시간 12분 채우기")
		s.Opt("evac", "부상자 수레 한 대 이상을 동쪽으로 후송", "event")
		guide("언덕 12칸 이내를 4기 이상으로 지키세요. 방책 수레 한 대마다 필요한 인원이 한 명 줄어듭니다. 수비대가 모자라면 시간이 멈춥니다.", "수레 세 대를 각각 방책과 부상자 후송 중 하나에 배정하세요. 후송대를 동쪽 퇴로까지 데려가면 수레 한 대당 부상자 6명이 살아남습니다.")
	case 305:
		brief("성이 버티는 동안 교황의 사절이 올 것이다. 성문을 깨기 전에 포로를 교환할지, 성안의 군량을 노리고 진격할지 결정하라.")
		event("o1", "사절단과 포로를 교환하거나 성과 중심 회당 함락")
		event("o2", "아틸라와 동료를 포 강의 퇴로로 데려가기")
		drop("obj", "o1")
		drop("obj", "o2")
		s.On("o2", Say("오네게시우스", "들판에는 말발굽 자국만 남았소. 도나우까지 함께 갑시다."))
		guide("공성전 시작 90초 뒤 사절이 옵니다. 성문과 성이 온전하면 사절을 불러 포로를 교환할 수 있습니다. 교환 장소에 아틸라와 호위병을 15초간 배치하세요.", "강행하면 성과 중심 회당을 모두 무너뜨려 군량을 얻되 밀라노의 추격을 받습니다. 포 강에서 아틸라와 병력 6기를 모으세요. 포로를 구했다면 한 명 이상도 데려와야 합니다.")
	case 401:
		brief("알폰소의 두 탈출로를 막아라. 피를 덜 흘릴수록 항복을 받아 내기 쉬울 것이다.")
		event("o1", "두 탈출로에 병력 2기씩 배치")
		event("o2", "길목을 지키며 알폰소 6세의 항복 받기")
		drop("time", "200")
		guide("두 길목에 2기씩을 동시에 보내세요. 한 곳이라도 비우면 협상이 멈춥니다.", "알폰소를 죽이면 패배합니다. 처음 호위하던 병사가 한 명 쓰러질 때마다 항복까지 6초가 더 걸립니다.")
	case 404:
		brief("방앗간을 점거하거나 파괴하고 발렌시아 성문을 돌파하라. 해안에서 오는 무라비트 군대를 막아야 한다.")
		obj("o1").Text = "발렌시아의 방앗간 점거 또는 파괴"
		drop("time", "5")
		s.Opt("return", "점거한 방앗간의 곡물을 주민들에게 돌려주기", "event")
		guide("방앗간 근처에 3기를 12초 두면 곡물을 보존한 채 점거합니다. 파괴하면 바로 성문을 칠 수 있지만 돌려줄 곡물이 없습니다.", "성문을 부수고 입성하면 확보한 곡물을 주민에게 돌려 민병대의 지원을 받거나 군량으로 쓸 수 있습니다. 무라비트 진지도 무너뜨리세요.")
	case 501:
		obj("o1").Text = "고개 탑을 무너뜨리거나 서쪽 산길로 우회"
		event("o3", "처음 출전한 고트 병사 12기 이상을 끝까지 지키기")
		drop("obj", "o2")
		guide("고개 탑을 무너뜨리면 충차를 즉시 얻습니다. 산길 표지에 6기를 40초 배치하면 탑을 무너뜨리지 않아도 공략로가 열립니다.", "산길을 통과하면 안내자가 병력을 치료하고 공성 장비를 내줍니다. 에우게니우스의 성이 무너지는 순간까지 처음 출전한 고트 병사를 지키세요.")
	case 502:
		drop("obj", "o1")
		drop("obj", "o2")
		obj("o3").After = "o1,o2"
		event("o3", "북쪽 고개로 알라리크와 남은 수레를 철수")
		s.On("o2", Attack("스틸리코의 원정군"))
		guide("아테네에 도착하면 금 800과 수레 하나, 또는 금 1500과 수레 세 대 중 고르세요. 큰 행렬은 먼저 중간 고개를 통과해야 합니다.", "코린토스를 무너뜨린 뒤 적이 없는 북쪽 출구에 알라리크와 수레를 모으세요. 짐을 버리면 몸값은 잃지만 알라리크만 빠져나가도 됩니다.")
	case 604:
		s.Tip("초반 3분 안에 계약금을 쓸 곳을 정하세요. 카라바조 수비대를 교대시키거나 적 용병을 회유해 우리 편으로 바꿀 수 있습니다.")
	case 605:
		brief("빵을 싣고 시민을 만나거나 길목을 틀어막아 수비대를 내보내라. 베네치아가 손을 쓰기 전에 공작의 자리를 얻어야 한다.")
		event("o1", "시민에게 빵을 전달하거나 두 길목 봉쇄")
		obj("o2").Optional = true
		obj("o3").Text = "스포르차를 중심 회당으로 보내고 시내 안정시키기"
		event("o3", obj("o3").Text)
		drop("obj", "o2")
		drop("obj", "o3")
		s.On("o3", Say("밀라노 시민", "오늘은 종을 오래 울립시다. 이제 밀라노에 문을 닫을 집은 없소."))
		guide("곡물 호송은 빵 수레를 성 밖 시민들에게 데려가면 됩니다. 수레를 잃으면 봉쇄로 전환합니다. 봉쇄는 두 길목에 각각 3기를 60초간 두세요.", "입성이 허락되면 스포르차를 밀라노 중심 회당 앞으로 보내세요. 봉쇄를 택했다면 병력 6기로 성안 치안을 45초 더 지킵니다. 베네치아 진지를 무너뜨리면 구원군을 막습니다.")
	case 704:
		brief("어둠 속에서 막사와 기마 훈련장 중 한 곳을 불태우고 북쪽 숲으로 빠져나와라.")
		event("o1", "막사 또는 기마 훈련장 한 곳 불태우기")
		drop("time", "3")
		guide("4분 안에 막사를 부수면 보병 경비가 줄고, 기마 훈련장을 부수면 추격 기병이 75초 늦게 출발합니다.", "경보 뒤에도 공격은 가능하지만 두 부대가 모두 추격합니다. 블라드를 북쪽 숲으로 돌려보내세요.")
	case 801:
		s.Opt("watch", "고갯마을에 3기를 20초 배치해 봉수대 지키기", "event")
		s.Tip("이웃 마을의 주민을 돕고 고갯마을을 지키면 차르와 싸울 때 각각 의용군과 정찰 정보를 받을 수 있습니다.")
	case 802:
		s.Tip("앞선 전투에서 도운 마을이 있다면 의용군 또는 왕군의 기병 이동 정보를 받습니다.")
	case 805:
		s.Heroes[0].Protect = true
		event("o1", "기수는 북쪽, 이바일로는 남쪽 길을 거쳐 노가이 진영으로")
		drop("reach", "이바일로")
		drop("obj", "o1")
		s.On("o1", Say("기록관", "노가이의 연회에서 이바일로는 목숨을 잃었다. 귀족들은 물러났지만 마을 사람들은 오래도록 그를 노래했다."))
		guide("기수는 북쪽 길, 이바일로는 남쪽 길을 통과한 다음 두 사람을 모두 노가이 진영에 데려가세요.", "기수가 먼저 검문소에 닿으면 즉시 입영 허가가 내려집니다. 본대가 먼저 남쪽 길을 확보하면 호위대가 늘어나는 대신 문 앞에서 30초 기다립니다.")
	case 901:
		drop("time", "3")
		s.Opt("rus", "루스 군대의 후위를 구출하기", "event").Then("o1")
		s.Tip("제베의 거짓 후퇴에 유인된 두 부대가 갈라졌습니다. 여울에 남아 루스 공들을 도우면 마지막 나루에 추격대가 옵니다. 일찍 철수하면 동맹을 구할 시간은 짧아집니다.")
	}
}

func tickWest(o *operation) {
	switch o.ci {
	case 0:
		wallaceWest(o)
	case 1:
		joanWest(o)
	case 2:
		barbarossaWest(o)
	case 3:
		attilaWest(o)
	case 4:
		cidWest(o)
	case 5:
		alaricWest(o)
	case 6:
		sforzaWest(o)
	case 7:
		vladWest(o)
	case 8:
		ivayloWest(o)
	case 9:
		kotyanWest(o)
	}
}

// Named map coordinates can include water or an occupied tile. Use the nearest
// walkable square and keep it fixed through construction, loading and demolition.
func westSite(o *operation, key, at string) string {
	x, y := "westX:"+key, "westY:"+key
	n := float64(o.g.Map.W)
	if o.v[x] == 0 {
		p := o.at(at)
		a, b, ok := o.g.landNear(int(p.X), int(p.Y), o.g.Map.W)
		if !ok {
			return at
		}
		o.v[x], o.v[y] = (float64(a)+.5)/n, (float64(b)+.5)/n
	}
	return ftoa(o.v[x]) + "," + ftoa(o.v[y])
}

func westNear(o *operation, name, at string, r float64) bool {
	e := o.g.byLabel(name)
	if e == nil || e.In != 0 || e.Owner != o.g.Human {
		return false
	}
	p := o.at(at)
	return math.Hypot(e.CX()-p.X, e.CY()-p.Y) <= r
}

func westTroops(o *operation, at string, r float64) int {
	p := o.at(at)
	return o.g.count(o.g.Human, func(e *Ent) bool {
		return e.T == EUnit && e.In == 0 && e.IsMilitary() && !e.Hero && math.Hypot(e.X-p.X, e.Y-p.Y) <= r
	})
}
func westTimer(o *operation, key string, enabled bool, goal float64) bool {
	if !enabled {
		delete(o.v, key)
		return false
	}
	if _, ok := o.v[key]; !ok {
		o.v[key] = o.t
	}
	return o.t-o.v[key] >= goal
}

func westBuilding(o *operation, fac string, k BKind) *Ent {
	pid := o.m.facPID(fac)
	for _, e := range o.g.Ents {
		if !e.Dead && e.T == EBuilding && e.BK == k && e.Owner == pid {
			return e
		}
	}
	return nil
}
func westStation(o *operation, fac string, k BKind, label string) *Ent {
	e := westBuilding(o, fac, k)
	if e == nil {
		p := o.at(fac)
		e = o.g.placeNear(o.m.facPID(fac), k, int(p.X), int(p.Y), 4, 22, true)
	}
	if e != nil {
		e.Label = label
	}
	return e
}
func westAlloc(o *operation, fac, key string) {
	pid := o.m.facPID(fac)
	for _, e := range o.g.Ents {
		if !e.Dead && e.T == EUnit && e.Owner == pid && !e.Hero && e.IsMilitary() {
			o.v[key+itoa(e.ID)] = 1
			o.v[key]++
		}
	}
}
func westRemaining(o *operation, fac, key string) int {
	return o.g.count(o.m.facPID(fac), func(e *Ent) bool { return e.T == EUnit && o.v[key+itoa(e.ID)] == 1 })
}
func wallaceWest(o *operation) {
	switch o.ch {
	case 2:
		if (o.done("o6") || o.m.checkObj(o.g, o.m.objIndex("o6"))) && o.once("bags") {
			o.remember("selkirk", 1)
			o.say("던디로 갈 수레에 밀가루와 금을 따로 실었습니다.")
		}
	case 3:
		if o.past("selkirk") > 0 {
			if n := o.choice("loot", "셀커크에서 가져온 보급품을 어떻게 쓸까요?", "충차 한 대", "목재 300 · 금 150"); n != 0 && o.once("lootUsed") {
				if n == 1 {
					o.act(Reinforce("ram:1", o.m.scn.AtS))
				} else {
					o.act(Gift(0, 300, 150, 0))
				}
			}
		}
	case 5:
		const hero = "윌리엄 월리스"
		lost := westSite(o, "lost", "0.59,0.22")
		if !o.done("lost") {
			o.mark("lost", lost, "고립된 창병")
			if o.count(lost, 7) >= 2 {
				o.complete("lost")
				o.act(Reinforce("pike:5", lost))
			}
		}
		if !o.done("o1") {
			return
		}
		for i, s := range []string{"0.10,0.10", "0.85,0.23"} {
			key := "exit" + itoa(i)
			p := westSite(o, key, s)
			n := westTroops(o, p, 11)
			o.mark(key, p, []string{"토르우드 숲", "동쪽 길"}[i]+" · "+itoa(n)+"기")
			if westNear(o, hero, p, 11) {
				if n >= 12 {
					o.complete("o3")
				}
				o.complete("o2")
				return
			}
		}
	}
}

func joanWest(o *operation) {
	switch o.ch {
	case 1:
		if !o.done("o1") {
			o.mark("abbey", "오세르 수도원", "수도원 · 지원병")
		}
		o.mark("chinon", "시농 성", "시농 성")
	case 2:
		orleansWest(o)
	case 3:
		if !o.done("o1") || !o.done("o2") || o.done("stag") {
			return
		}
		// The stag flees away from the position held by the archers, leaving
		// a short visible trail. Scouting the origin reveals the hidden camp.
		start := westSite(o, "stag", "0.56,0.32")
		p := o.at(start)
		if o.once("flight") {
			o.act(Reveal(start))
			o.v["t0"] = o.t
			if e := o.g.AddNature(NDeer, int(p.X), int(p.Y), 140); e != nil {
				e.Label = "파테의 수사슴"
			}
			o.say("수사슴이 남동쪽으로 달아납니다. 풀숲을 거슬러 올라가세요.")
		}
		if e := o.g.byLabel("파테의 수사슴"); e != nil && e.NK == NDeer {
			d := math.Min(16, 1.4*(o.t-o.v["t0"]))
			x, y, ok := o.g.landNear(int(p.X+.8*d), int(p.Y+.6*d), 2)
			if ok {
				e.Dir = math.Atan2(.6, .8)
				e.X, e.Y = float64(x)+.5, float64(y)+.5
			}
			o.mark("deer", e.Label, "달아나는 수사슴")
		}
		o.mark("track", start, "풀숲의 발자국")
		if o.count(start, 8) > 0 {
			o.complete("stag")
			o.act(Reveal("파테의 장궁대"), Attack("파테의 장궁대"))
			o.say("풀숲 너머로 장궁을 든 병사들이 보인다!")
		}
	case 6:
		if !o.done("o1") {
			o.mark("battery", "home", "카스티용 포진지")
			if westTroops(o, "home", 14) >= 4 {
				o.v["shellTime"] += math.Min(1, math.Max(0, o.t-o.v["shellLast"]))
			}
			o.v["shellLast"] = o.t
			o.v["rounds"] = math.Min(4, math.Floor((o.v["shellTime"]+1)/120))
			o.status(Tf("포진지 사수 %d초 · 보르도 포탄 %d묶음", int(o.v["shellTime"]), int(o.v["rounds"])))
		} else if b := westBuilding(o, "보르도", BCastle); b != nil && o.v["rounds"] > 0 {
			o.status(Tf("보르도 성 24칸 안에 대포 배치 · 포탄 %d", int(o.v["rounds"])))
			if o.t >= o.v["nextRound"] && o.g.count(0, func(e *Ent) bool {
				return e.T == EUnit && e.In == 0 && (e.U.ID == unitID(o.g.P[0].Civ, "siegegun") || e.Label == "장 뷔로") && math.Hypot(e.X-b.CX(), e.Y-b.CY()) < 24
			}) > 0 {
				o.v["rounds"]--
				o.v["nextRound"] = o.t + 8
				b.HP = math.Max(1, b.HP-.12*b.St.HP)
				o.g.FX = append(o.g.FX, &FX{X: b.CX(), Y: b.CY(), Dur: 1.5, Kind: 0})
				o.say("카스티용의 포탄이 보르도 성벽을 때립니다.")
			}
		}
	}
}

func orleansWest(o *operation) {
	const city = "오를레앙 중심 회당"
	const cart = "오를레앙 밀가루 수레"
	beacon := westSite(o, "beacon", "0.42,0.38")
	if !o.done("fire") {
		o.mark("beacon", beacon, "민병대 봉화대")
		if o.hold("beacon", beacon, 7, 2, 10) {
			o.complete("fire")
			o.say("북서쪽 봉화가 올랐습니다. 이제 포위군의 출발을 알 수 있습니다.")
		}
	}
	if o.done("fire") && !o.done("o5") && !o.g.Flags["supplycut:탤벗의 포위군"] {
		for i := 0; i < 5; i++ {
			t := float64(600 + 300*i)
			if t >= o.t && t-o.t <= 75 {
				o.mark("attack", "탤벗의 포위군", "북서쪽 습격")
				o.status(Tf("북서쪽 포위군 출발까지 %d초", int(math.Ceil(t-o.t))))
				if o.once("warning" + itoa(i)) {
					o.act(Reveal("탤벗의 포위군"))
					o.say("봉화 신호! 북서쪽에서 탤벗의 군대가 출발합니다.")
				}
			}
		}
	}
	if !o.done("o1") || o.done("bread") {
		return
	}
	if o.once("flour") {
		o.v["deadline"] = o.t + 1500
	}
	left := o.v["deadline"] - o.t
	o.status(Tf("제빵소 밀가루 · %d분 %02d초 분량", int(math.Max(0, left))/60, int(math.Max(0, left))%60))
	if left <= 0 {
		o.m.lose(o.g, "오를레앙 시민에게 보낼 밀가루가 떨어졌습니다.")
		return
	}
	if !o.done("route") {
		if !o.done("o2") && !o.done("o3") {
			return
		}
		if o.done("o2") {
			o.v["east"] = 1
			o.act(Reinforce("knight:4 footman:4", "0.78,0.40"), Say("라 이르", "생루를 지났소! 동쪽 길에서 수레를 엄호하겠소."))
		} else {
			o.act(Reveal("0.56,0.61"), Say("라 이르", "투렐을 넘었다! 다리 북단에서 바로 밀가루를 받아 가시오."))
		}
		o.complete("route")
	}
	at := "0.56,0.61"
	if o.v["east"] > 0 {
		at = "0.78,0.40"
	}
	src := westSite(o, "wagon", at)
	if c := o.g.byLabel(cart); c == nil || c.Owner != 0 {
		if o.v["dispatched"] > 0 {
			if o.v["retry"] == 0 {
				o.v["retry"] = o.t + 45
				o.say("수레가 사라졌습니다. 다음 행렬이 45초 뒤 도착합니다.")
			}
			if o.t < o.v["retry"] {
				o.mark("retry", src, "대체 수레")
				return
			}
		}
		if c != nil {
			c.Label = ""
		}
		if o.unit("tradecart", src, cart) == nil {
			return
		}
		o.v["dispatched"], o.v["retry"] = 1, 0
	}
	o.mark("wagon", cart, "밀가루 수레")
	o.mark("city", city, "제빵소 · 회당")
	if o.g.byLabel(city) != nil && westNear(o, cart, city, 10) {
		o.complete("bread")
	}
}

func barbarossaWest(o *operation) {
	switch o.ch {
	case 2:
		if o.done("o1") {
			if o.once("grain") {
				o.g.P[o.m.facPID("밀라노")].Res[0] = 0
			}
			return
		}
		if o.t < o.v["nextRepair"] || westBuilding(o, "밀라노", BMill) == nil {
			return
		}
		o.v["nextRepair"] = o.t + 10
		for _, u := range o.g.Ents {
			if u.Dead || u.Owner != 0 || u.T != EUnit || u.U.Cat != "siege" || u.HP >= u.St.HP {
				continue
			}
			if o.g.count(0, func(b *Ent) bool {
				return b.T == EBuilding && b.BK == BSiege && b.Built && math.Hypot(b.CX()-u.X, b.CY()-u.Y) <= 12
			}) > 0 {
				u.HP = math.Min(u.St.HP, u.HP+25)
			}
		}
	case 6:
		const dest = "킬리키아 아르메니아"
		o.mark("landing", dest, "킬리키아 집결지")
		if o.v["used"] >= 2 {
			return
		}
		at := westSite(o, "ferry", "0.72,0.62")
		o.mark("ferry", at, "나루 · 뗏목")
		if o.count(at, 10) < 1 {
			return
		}
		n := o.choice("raft"+itoa(int(o.v["used"])), "살레프 나루에서 누구를 건너보낼까요?", "보병 6기", "부상병 3기 치료")
		if n == 0 {
			return
		}
		p, d := o.at(at), o.at(dest)
		k := 0
		for _, e := range o.g.Ents {
			if e.Dead || e.T != EUnit || e.Owner != 0 || !e.IsMilitary() || e.Hero || e.In != 0 || math.Hypot(e.X-p.X, e.Y-p.Y) > 10 {
				continue
			}
			if n == 1 && e.U.Cat == "cavalry" || n == 2 && e.HP >= e.St.HP {
				continue
			}
			x, y, ok := o.g.landNear(int(d.X)+k-2, int(d.Y)+4, 8)
			if !ok {
				continue
			}
			if n == 2 {
				e.HP = e.St.HP
			}
			e.X, e.Y, e.Ord, e.Path = float64(x)+.5, float64(y)+.5, OIdle, nil
			k++
			if k == 6 || n == 2 && k == 3 {
				break
			}
		}
		if k > 0 {
			o.complete("o2")
			o.say(itoa(k) + "기가 킬리키아에 도착했습니다.")
		} else {
			o.say("나루에 해당 병력이 없어 뗏목이 빈 채로 건넜습니다.")
		}
		o.v["used"]++
	}
}

func attilaWest(o *operation) {
	switch o.ch {
	case 3:
		if !o.done("o1") || o.done("o2") {
			return
		}
		at := westSite(o, "tribute", "0.34,0.29")
		if o.once("caravan") {
			o.v["due"] = o.t
			o.act(Say("동로마 사절", "상단을 무사히 보내 주시오. 황제의 금을 세 번에 걸쳐 가져오리다."))
		}
		if o.v["raided"] == 1 {
			o.status("통행 중단 · 수도의 방어탑을 무너뜨리세요.")
			if o.done("o3") {
				o.complete("o2")
			}
			return
		}
		o.mark("table", at, "상단 교역소")
		o.status(Tf("약정 공물 %d / 3000 · 다음 상단 %d초", int(o.v["paid"]), int(math.Max(0, o.v["due"]-o.t))))
		key := "tribute" + itoa(int(o.v["paid"]))
		if o.t < o.v["due"] || o.count(at, 9) < 2 {
			delete(o.v, "hold:"+key)
			return
		}
		n := o.choice(key, "상단이 교역소에 도착했습니다.", "통행 보장", "한꺼번에 약탈")
		if n == 2 {
			o.v["raided"] = 1
			o.act(Gift(0, 0, 3300-o.v["paid"], 0), Wave("콘스탄티노폴리스", "knight:6 xbow:6", at))
			o.say("상단이 흩어졌습니다. 남은 탑을 무너뜨리고 길을 여세요.")
		} else if n == 1 && o.hold(key, at, 9, 2, 8) {
			o.v["paid"] += 1000
			o.v["due"] = o.t + 90
			o.act(Gift(0, 0, 1000, 0))
			if o.v["paid"] >= 3000 {
				o.complete("o2")
				o.say("세 상단이 모두 무사히 돌아갔습니다. 황제의 약속이 이행됐습니다.")
			}
		}
	case 4:
		if !o.done("o1") || o.done("o2") {
			return
		}
		hill := westSite(o, "hill", "0.74,0.30")
		exit := westSite(o, "exit", "0.94,0.23")
		if o.once("wagons") {
			for i := 1; i <= 3; i++ {
				o.unit("tradecart", hill, "진지 수레 "+itoa(i))
			}
			o.v["lastDef"] = o.t
		}
		o.mark("lager", hill, "수레 진지")
		fort := 0
		pending := false
		for i := 1; i <= 3; i++ {
			key := "cart" + itoa(i)
			e := o.g.byLabel("진지 수레 " + itoa(i))
			if e == nil || e.Owner != 0 || o.v[key] == 3 {
				continue
			}
			if o.v[key] == 0 && !pending {
				n := o.choice(key, Tf("수레 %d호를 어디에 배치할까요?", i), "방책", "부상병 후송")
				pending = n == 0
				o.v[key] = float64(n)
				if n == 2 {
					p := o.at(exit)
					o.g.CmdMove(e, p.X, p.Y)
				}
			}
			if o.v[key] == 1 {
				if westNear(o, e.Label, hill, 10) {
					fort++
				} else {
					o.mark(key, e.Label, "방책 복귀")
				}
			}
			if o.v[key] == 2 {
				o.mark("rear", exit, "부상자 후송로")
				if westNear(o, e.Label, exit, 10) {
					o.v[key] = 3
					o.v["saved"] += 6
					o.complete("evac")
					o.say(itoa(int(o.v["saved"])) + "명이 후송됐습니다.")
				}
			}
		}
		need := 4 - fort
		if westTroops(o, hill, 12) >= need {
			o.v["defended"] += math.Max(0, math.Min(1, o.t-o.v["lastDef"]))
		}
		o.v["lastDef"] = o.t
		o.status(Tf("언덕에 %d기 필요 · 사수 %d/720초 · 후송 %d명", need, int(o.v["defended"]), int(o.v["saved"])))
		if o.v["defended"] >= 720 {
			o.say(Tf("후송 완료 %d명 · 남은 방책 수레 %d대", int(o.v["saved"]), fort))
			o.complete("o2")
		}
	case 5:
		aquileiaWest(o)
	}
}

func aquileiaWest(o *operation) {
	const city = "아퀼레이아"
	const hero = "아틸라"
	meet := westSite(o, "envoy", "0.69,0.17")
	exit := westSite(o, "po", "0.48,0.17")
	pid := o.m.facPID(city)
	gates := o.g.count(pid, func(e *Ent) bool { return e.T == EBuilding && isGateK(e.BK) })
	if o.once("forts") {
		o.v["gates"] = float64(gates)
		o.m.ensureKind(o.g, pid, map[BKind]bool{BCastle: true})
	}
	if !o.done("o1") {
		if o.v["course"] == 0 {
			if float64(gates) < o.v["gates"] || westBuilding(o, city, BCastle) == nil || o.g.townCenter(pid) == nil {
				o.v["course"] = 2
				o.say("도시의 방어선이 무너졌습니다. 사절단은 발길을 돌립니다.")
			} else if o.t >= 90 {
				if o.once("pope") {
					o.act(Reveal(meet), Spawn("교황 레오의 사절단", "monk:2", meet), Say("교황 레오의 사절", "성을 남겨 두시오. 우리도 붙잡아 둔 이들을 보내겠소."))
				}
				o.v["course"] = float64(o.choice("terms", "아퀼레이아의 성문이 아직 닫혀 있습니다.", "포로 교환", "공성 강행"))
			} else {
				o.status(Tf("교황 사절단 도착까지 %d초 · 성문 보존", int(math.Ceil(90-o.t))))
			}
		}
		switch o.v["course"] {
		case 1:
			if o.once("cease") {
				o.act(MakeAlly(city))
				o.say("아틸라와 호위병 3기를 교환소에 15초간 배치하세요.")
			}
			o.mark("envoy", meet, "포로 교환소")
			if westTimer(o, "parley", westNear(o, hero, meet, 10) && westTroops(o, meet, 10) >= 3, 15) {
				o.unit("villager", meet, "풀려난 포로 1")
				o.unit("villager", meet, "풀려난 포로 2")
				o.complete("o1")
				o.say("민치오 강이 보입니다. 포로와 함께 포 강까지 물러나십시오.")
			}
		case 2:
			o.status("아퀼레이아의 성과 중심 회당을 무너뜨리세요.")
			if westBuilding(o, city, BCastle) == nil && o.g.townCenter(pid) == nil {
				o.complete("o1")
				o.act(Gift(1000, 0, 0, 0), Wave("밀라노", "knight:6 footman:6", "0.60,0.14"), Attack("밀라노"))
				o.v["pursuit"] = o.t + 55
				o.say("군량은 확보했지만 밀라노의 추격대가 따라붙었습니다!")
			}
		}
	}
	if !o.done("o1") {
		return
	}
	o.mark("po", exit, "포 강 퇴로")
	if o.v["course"] == 2 && o.t >= o.v["pursuit"] && o.once("pursuit") {
		o.act(Wave("밀라노", "knight:6", "0.65,0.15"))
	}
	if o.v["course"] == 1 {
		n := 0
		safe := false
		for i := 1; i <= 2; i++ {
			name := "풀려난 포로 " + itoa(i)
			if e := o.g.byLabel(name); e != nil && e.Owner == 0 {
				n++
				safe = safe || westNear(o, name, exit, 14)
			}
		}
		if n == 0 {
			o.m.lose(o.g, "풀려난 포로를 모두 잃었습니다.")
			return
		}
		if !safe {
			o.status("아틸라와 병력 6기, 포로 1명 이상을 포 강으로")
			return
		}
	}
	o.status(Tf("포 강 집결 %d / 6기 · 아틸라 동행", westTroops(o, exit, 14)))
	if westNear(o, hero, exit, 14) && westTroops(o, exit, 14) >= 6 {
		o.complete("o2")
	}
}

func cidWest(o *operation) {
	switch o.ch {
	case 1:
		const royal = "알폰소의 레온군"
		if o.once("guards") {
			westAlloc(o, royal, "guards")
		}
		king := o.g.byLabel("알폰소 6세")
		if king == nil && !o.done("o2") {
			o.m.lose(o.g, "항복을 받기 전에 알폰소가 쓰러졌습니다.")
			return
		}
		left, right := westSite(o, "leon", "0.18,0.21"), westSite(o, "river", "0.36,0.12")
		o.mark("leon", left, "레온 샛길")
		o.mark("river", right, "강변 길목")
		blocked := westTroops(o, left, 7) >= 2 && westTroops(o, right, 7) >= 2
		if !blocked {
			o.status("양쪽 길목에 병력을 2기씩 모으세요.")
			return
		}
		o.complete("o1")
		duration := 20 + 6*(o.v["guards"]-float64(westRemaining(o, royal, "guards")))
		o.v["parleyTime"] += math.Min(.5, math.Max(0, o.t-o.v["prevParley"]))
		o.v["prevParley"] = o.t
		o.status(Tf("왕의 항복까지 %d초", int(math.Ceil(duration-o.v["parleyTime"]))))
		if o.v["parleyTime"] >= duration && !o.done("o2") {
			o.act(MakeAlly(royal))
			o.complete("o2")
		}
	case 4:
		const name = "발렌시아 제분소"
		if o.once("mill") {
			westStation(o, "발렌시아", BMill, name)
		}
		if !o.done("o1") && o.g.byLabel(name) != nil {
			o.mark("mill", name, "방앗간 점거")
			if o.hold("mill", name, 8, 3, 12) {
				o.v["flour"] = 1
				o.g.convertOwner(o.g.byLabel(name), 0)
				o.complete("o1")
				o.say("곡식을 확보했습니다. 이제 성문을 여십시오.")
			}
		}
		if o.v["flour"] == 1 && o.done("o2") {
			if n := o.choice("grain", "발렌시아의 곳간을 열었습니다.", "주민에게 돌려줌", "군량으로 비축"); n != 0 && o.once("rations") {
				if n == 1 {
					o.complete("return")
					o.act(Reinforce("pike:6 xbow:4", "0.69,0.4"))
				} else {
					o.act(Gift(600, 0, 0, 0))
				}
			}
		}
	}
}

func alaricWest(o *operation) {
	const hero = "알라리크"
	switch o.ch {
	case 1:
		if o.once("soldiers") {
			westAlloc(o, "me", "vets")
		}
		at := westSite(o, "detour", "0.23,0.33")
		n := westRemaining(o, "me", "vets")
		o.status(Tf("첫 고트 부대 생존 %d / %d", n, int(o.v["vets"])))
		if !o.done("o1") {
			o.mark("pass", at, "서쪽 산길")
			if o.hold("pass", at, 10, 6, 40) {
				o.v["pass"] = 1
				o.complete("o1")
				for _, e := range o.g.Ents {
					if !e.Dead && e.Owner == 0 && e.T == EUnit && e.St != nil {
						e.HP = e.St.HP
					}
				}
				o.act(Reinforce("ram:2 monk:1", at), Reveal("에우게니우스의 군대"))
			}
		}
		if o.done("o1") && o.v["pass"] == 0 && o.once("ram") {
			o.act(Reinforce("ram:2", "0.42,0.59"))
		}
		if n >= 12 && o.done("o1") && westBuilding(o, "에우게니우스의 군대", BCastle) == nil {
			o.complete("o3")
		}
	case 2:
		if !o.done("o1") {
			return
		}
		if o.v["carts"] == 0 {
			n := o.choice("ransom", "몸값을 얼마나 받으시겠습니까?", "금 800 · 수레 1대", "금 1500 · 수레 3대")
			if n == 0 {
				return
			}
			o.v["carts"], o.v["gold"] = 1, 800
			if n == 2 {
				o.v["carts"], o.v["gold"] = 3, 1500
			}
			o.act(Gift(0, 0, o.v["gold"], 0))
			for i := 1; i <= int(o.v["carts"]); i++ {
				o.unit("tradecart", "아테네", "아테네 몸값 "+itoa(i))
			}
		}
		if !o.done("o2") {
			return
		}
		if o.v["shed"] == 0 && o.t < o.v["reconsider"] {
			for i := 1; i <= int(o.v["carts"]); i++ {
				if e := o.g.byLabel("아테네 몸값 " + itoa(i)); e == nil || e.Owner != 0 {
					o.v["reconsider"] = 0
				}
			}
		}
		if o.v["shed"] == 0 && o.t >= o.v["reconsider"] {
			n := o.choice("leave"+itoa(int(o.v["attempt"])), "스틸리코의 기병이 따라붙습니다.", "수레를 지킨다", "짐을 버린다")
			if n == 2 {
				o.v["shed"] = 1
				p := o.g.P[0]
				p.Res[2] = math.Max(0, p.Res[2]-o.v["gold"])
				for i := 1; i <= int(o.v["carts"]); i++ {
					if e := o.g.byLabel("아테네 몸값 " + itoa(i)); e != nil {
						o.g.removeQuiet(e)
					}
				}
				o.say("추격대가 금을 줍느라 뒤처집니다. 북쪽으로 달리세요.")
				for _, e := range o.g.Ents {
					if e.Owner == o.m.facPID("스틸리코의 원정군") && !e.Dead && e.T == EUnit {
						e.ScenarioSlowUntil = o.t + 90
					}
				}
			} else if n == 1 {
				o.v["reconsider"] = o.t + 90
				o.v["attempt"]++
			}
		}
		mid := westSite(o, "middle", "0.18,0.25")
		if o.v["shed"] == 0 && o.v["carts"] > 1 && o.v["cross"] == 0 {
			o.mark("middle", mid, "수레 중간 고개")
			if !westNear(o, hero, mid, 10) {
				return
			}
			for i := 1; i <= int(o.v["carts"]); i++ {
				if !westNear(o, "아테네 몸값 "+itoa(i), mid, 12) {
					o.status("수레 세 대를 고개에 함께 모으세요.")
					return
				}
			}
			o.v["cross"] = 1
		}
		for i, at := range []string{"0.12,0.06", "0.32,0.13"} {
			key := "pass" + itoa(i)
			a := westSite(o, key, at)
			safe := o.foes(a, 9) == 0 || o.v["shed"] == 1
			if safe {
				o.mark(key, a, "북쪽 고개")
			} else {
				o.mark(key, a, "추격대 주둔")
			}
			if !safe || !westNear(o, hero, a, 10) {
				continue
			}
			ready := true
			if o.v["shed"] == 0 {
				for j := 1; j <= int(o.v["carts"]); j++ {
					label := "아테네 몸값 " + itoa(j)
					if !westNear(o, label, a, 10) {
						ready = false
						o.status("남은 수레를 모으거나 짐을 버리세요.")
						break
					}
				}
			}
			if ready {
				o.complete("o3")
				return
			}
		}
	}
}

func sforzaWest(o *operation) {
	switch o.ch {
	case 4:
		if o.t >= 180 || o.v["spent"] == 1 {
			return
		}
		o.status(Tf("용병 계약 만료까지 %d초", int(180-o.t)))
		n := o.choice("contract", "남은 계약금은 한 부대 몫입니다.", "카라바조 수비대 교대", "베네치아 용병 회유")
		if n == 0 {
			return
		}
		o.v["spent"] = 1
		if n == 1 {
			o.act(Reinforce("guardsword:6 xbow:4", "0.30,0.12"))
			if tc := o.g.townCenter(o.m.facPID("카라바조")); tc != nil {
				tc.HP = tc.St.HP
			}
		} else {
			k := 0
			for _, e := range o.g.Ents {
				if !e.Dead && e.Owner == o.m.facPID("베네치아 본진") && e.T == EUnit && e.In == 0 && !e.Hero && e.IsMilitary() {
					o.g.convertOwner(e, 0)
					k++
					if k >= 5 {
						break
					}
				}
			}
			o.say(itoa(k) + "명이 베네치아 진영에서 넘어왔습니다.")
		}
	case 5:
		milanWest(o)
	}
}
func milanWest(o *operation) {
	const republic = "암브로시아 공화국"
	const hero = "프란체스코 스포르차"
	const cart = "밀라노 빵 수레"
	if o.v["plan"] == 0 {
		o.v["plan"] = float64(o.choice("milan", "밀라노로 들어가는 두 길이 있습니다.", "시민에게 빵을 보낸다", "곡물 길을 봉쇄한다"))
		if o.v["plan"] == 1 {
			o.unit("tradecart", "home", cart)
			o.say("밀라노 사람들이 빵을 받으러 성 밖으로 나왔습니다. 수레를 호송하세요.")
		}
	}
	if !o.done("o1") {
		switch o.v["plan"] {
		case 1:
			at := westSite(o, "people", "0.26,0.23")
			if e := o.g.byLabel(cart); e == nil || e.Owner != 0 {
				o.v["plan"] = 2
				o.say("빵 수레를 잃었습니다. 두 길목을 봉쇄하세요.")
				return
			}
			o.mark("cart", cart, "빵 수레")
			o.mark("people", at, "시민 배급소")
			if !westNear(o, cart, at, 9) {
				return
			}
			o.say("성문에 빵이 도착했다! 공작을 맞아라!")
		case 2:
			a, b := westSite(o, "road1", "0.16,0.17"), westSite(o, "road2", "0.32,0.20")
			o.mark("gate1", a, "서쪽 곡물 길")
			o.mark("gate2", b, "동쪽 곡물 길")
			l, r := westTroops(o, a, 8), westTroops(o, b, 8)
			held := l >= 3 && r >= 3
			ready := westTimer(o, "block", held, 60)
			clock := 0
			if held {
				clock = int(o.t - o.v["block"])
			}
			o.status(Tf("서쪽 %d/3기 · 동쪽 %d/3기 · 봉쇄 %d/60초", l, r, clock))
			if !ready {
				return
			}
			// The hungry garrison disperses, the remaining soldiers open the gates.
			k := 0
			for _, e := range o.g.Ents {
				if !e.Dead && e.Owner == o.m.facPID(republic) && e.T == EUnit && e.In == 0 && !e.Hero && e.IsMilitary() {
					k++
					if k%2 != 0 {
						o.g.removeQuiet(e)
					}
				}
			}
			o.say("굶주린 수비대 절반이 흩어졌습니다. 시장의 혼란을 가라앉히십시오.")
		default:
			return
		}
		o.act(MakeAlly(republic))
		for _, e := range o.g.Ents {
			if e.Owner == o.m.facPID(republic) && e.T == EBuilding && isGateK(e.BK) && !e.Dead {
				o.g.removeQuiet(e)
			}
		}
		o.complete("o1")
	}
	o.mark("square", republic, "밀라노 광장")
	if o.v["plan"] == 2 {
		ok := westNear(o, hero, republic, 10) && westTroops(o, republic, 14) >= 6
		ready := westTimer(o, "publicOrder", ok, 45)
		left := 45
		if ok {
			left = int(math.Ceil(45 - (o.t - o.v["publicOrder"])))
		}
		o.status(Tf("스포르차와 군사 6기로 치안 유지 · %d초", left))
		if ready {
			o.complete("o3")
		}
	} else if westNear(o, hero, republic, 10) {
		o.complete("o3")
	}
}

func vladWest(o *operation) {
	if o.ch != 4 {
		return
	}
	const fac = "오스만 진영"
	if o.once("buildings") {
		westStation(o, fac, BBarracks, "술탄 막사")
		westStation(o, fac, BStable, "추격대 마구간")
	}
	if !o.done("o1") {
		barracks, stable := o.g.byLabel("술탄 막사"), o.g.byLabel("추격대 마구간")
		if barracks != nil && stable != nil {
			o.mark("camp", barracks.Label, "막사 · 보병 감소")
			o.mark("stable", stable.Label, "마구간 · 기병 지연")
			if o.t < 240 {
				o.status(Tf("경보까지 %d초", int(240-o.t)))
			}
			return
		}
		early := o.t < 240
		if barracks != nil || !early {
			o.act(Wave("예니체리 친위대", "footman:6", "0.19,0.10"))
		} else {
			o.say("막사가 불타 보병이 집결하지 못합니다.")
		}
		o.v["riders"] = o.t
		if stable == nil && early {
			o.v["riders"] += 75
			o.say("마구간이 불탔습니다. 추격대가 75초 늦어집니다.")
		}
		o.complete("o1")
	}
	if o.t >= o.v["riders"] && o.once("cavalry") {
		// This is a pursuit by the existing royal guard, separate from the supply-post raid.
		o.act(Spawn("예니체리 친위대", "knight:5", "0.17,0.13"), Attack("예니체리 친위대"))
	}
}

func ivayloWest(o *operation) {
	switch o.ch {
	case 1:
		if !o.done("watch") {
			at := westSite(o, "watch", "0.20,0.28")
			o.mark("watch", at, "고갯마을 봉수대")
			if o.hold("watch", at, 8, 3, 20) {
				o.complete("watch")
				o.remember("lookout", 1)
			}
		}
		if (o.done("o4") || o.m.checkObj(o.g, o.m.objIndex("o4"))) && o.once("village") {
			o.remember("volunteers", 1)
		}
	case 2:
		if o.past("volunteers") == 1 && o.once("levy") {
			o.act(Reinforce("pike:5 archer:3", o.m.scn.AtS))
			o.say("이웃 마을 사람들이 의용군을 보냈습니다.")
		}
		if o.past("lookout") == 1 && o.t <= 420 {
			o.mark("riders", "귀족 기병대", "귀족 기병대")
			if o.once("look") {
				o.act(Reveal("차르의 친위군"), Reveal("귀족 기병대"))
			}
			if o.t < 300 {
				o.status(Tf("왕군 출발 %d초 전 · 귀족 기병은 2분 뒤", int(math.Ceil(300-o.t))))
			} else {
				o.status(Tf("귀족 기병 출발 %d초 전", int(math.Ceil(420-o.t))))
			}
		}
	case 5:
		const rider = "이바일로의 기수"
		const leader = "이바일로"
		const camp = "노가이의 진영"
		north, south := westSite(o, "north", "0.37,0.22"), westSite(o, "south", "0.48,0.39")
		if o.v["pass"] == 0 {
			o.mark("north", north, "기수 검문소")
			if westNear(o, rider, north, 10) {
				o.v["pass"] = 1
				if o.v["main"] == 0 {
					o.v["admit"] = 1
					o.say("기수가 먼저 도착해 노가이의 허락을 받았습니다.")
				}
			}
		}
		if o.v["main"] == 0 {
			o.mark("south", south, "이바일로 본대")
			if westNear(o, leader, south, 10) {
				o.v["main"] = 1
				if o.v["pass"] == 0 {
					o.act(Reinforce("pike:5 knight:4", south))
					o.say("본대가 호위병을 모았습니다. 문 앞에서 허가를 받으세요.")
				}
			}
		}
		o.mark("camp", camp, "노가이 진영")
		if o.v["pass"] == 0 || o.v["main"] == 0 {
			return
		}
		together := westNear(o, rider, camp, 12) && westNear(o, leader, camp, 12)
		if o.v["admit"] == 0 {
			o.status("기수와 이바일로가 함께 30초간 입영 대기")
		}
		if together && o.v["admit"] == 1 || westTimer(o, "admission", together, 30) {
			o.complete("o1")
		}
	}
}

func kotyanWest(o *operation) {
	if o.ch != 1 || !o.done("o1") {
		return
	}
	if o.once("trap") {
		o.v["opening"] = o.t
		o.say("제베가 여울을 건너 멀어집니다. 루스 군대는 아직 강 건너입니다.")
	}
	if o.v["decision"] == 0 {
		o.v["decision"] = float64(o.choice("ambush", "루스 공들의 후위를 어떻게 합니까?", "쿠만군 조기 철수", "여울 끝까지 사수"))
		if o.v["decision"] == 1 {
			o.act(Reinforce("pike:4 archer:4", "W"))
		}
		if o.v["decision"] == 2 {
			o.say("후위를 구하되 마지막 나루를 지킬 병력이 필요합니다.")
		}
	}
	t := o.t - o.v["opening"]
	if o.v["decision"] == 2 && t >= 280 && o.once("ford") {
		o.act(Wave("수부타이의 본대", "mountedbow:8 knight:6", "0.26,0.47"))
	}
	if !o.done("rus") {
		window := float64(75)
		if o.v["decision"] == 2 {
			window = 300
		}
		if t < window {
			a := westSite(o, "ford", "0.40,0.44")
			o.mark("ford", a, "루스 후위")
			o.status(Tf("나루에 5기 20초 배치 · 남은 시간 %d초", int(math.Ceil(window-t))))
			if o.v["decision"] != 0 && o.hold("rear", a, 9, 5, 20) {
				o.complete("rus")
				o.act(Join("루스 공들의 군대"))
			}
		}
	}
}

// Tally only what arrived at a safe destination, not orders that were issued.
func westEpilogue(g *Game) string {
	m := g.S.Campaign
	if m == nil || m.op == nil || !g.Over || g.Winner != teamOf(g.P[g.Human]) {
		return ""
	}
	o := m.op
	switch o.ci*100 + o.ch {
	case 304:
		return fmt.Sprintf(" 수레로 부상자 %d명을 후송했다.", int(o.v["saved"]))
	case 305:
		if o.v["course"] == 1 {
			return " 포로들은 포 강을 건너 고향으로 돌아갔다."
		}
		return " 밀라노의 추격을 뚫고 군량을 지켜 냈다."
	case 605:
		if o.v["plan"] == 1 {
			return " 시민들이 빵을 나누며 밀라노 성문을 열었다."
		}
		return " 마지막 길목에 질서가 돌아오고 밀라노의 종이 울렸다."
	}
	return ""
}
