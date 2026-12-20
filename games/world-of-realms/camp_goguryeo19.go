package main

// Each call to goguryeo56 builds a fresh set of scenarios. Keep the original
// codes (and terrain) on the nine retained battlefields. Old saves and the
// Silla campaign still construct their own unchanged scenarios.
func goguryeo19() Camp {
	c := goguryeo56()
	old := c.Ms
	c.Ms = make([]*Scn, len(goguryeoOriginalSlot19))
	for i, slot := range goguryeoOriginalSlot19 {
		c.Ms[i] = old[slot]
	}

	s := c.Ms[0]
	s.Year = "598–612"
	s.Brief = []string{"598년, 요서로 나갔던 군사들이 요하를 건넜다. 뒤쫓던 수의 원정군도 긴 장마와 굶주림을 견디지 못하고 돌아섰다.", "612년, 다시 요동성 앞에 수의 깃발이 섰다. 성 밖의 곡식을 거둬들이고 길이 끊긴 초병들을 구하라."}
	s.Opt("strays", "북쪽 산길에서 낙오한 초병 구출", "escort", "any", "0.43,0.17", "9").
		On("strays", Reinforce("bowman:6", "0.43,0.17")).
		Tip("북쪽 고개로 병사를 보내면 낙오한 궁수들이 합류합니다. 초병 구출은 선택 사항입니다.")

	s = c.Ms[2]
	s.During("grain1", 120, 100, 2, Wave("살수 원정군", "cav:4", "0.74,0.48")).
		Opt("ambush", "남쪽 여울에 복병 6기 집결", "hold56", "0.53,0.78", "1", "10", "6").Then("grain1", "grain2").
		On("ambush", Reinforce("cav:8", "0.71,0.61")).
		Tip("두 군량소를 끊은 뒤 남쪽 여울에 병력 6기를 모으면 적의 퇴로에 기병이 나타납니다.")

	lastExpedition19(c.Ms[3])
	ansi19(c.Ms[4])

	s = c.Ms[5]
	// reviewCampaignRange52 cuts further waves on destruction of a dock or
	// siege workshop. End the landing timer immediately when the port falls.
	s.Opt("fleet", "두 봉수를 잇고 해안 습격대의 부두 파괴", "destroy", "당 해안 습격대", "dock").Then("beacon1", "beacon2").
		On("fleet", Complete("hold")).
		Tip("두 봉수를 되찾으면 해상 반격을 시작할 수 있습니다. 적 부두를 파괴하면 이후의 상륙을 막습니다.")

	s = c.Ms[7]
	s.Brief = append([]string{"연개소문이 죽고 그 아들들은 서로에게 칼을 겨눴다. 신성에서 마지막 전갈이 왔다. 평양으로 통하는 길이 하나 남아 있다."}, s.Brief...)
	s.Opt("rear", "뒤에 남은 수비대를 구출해 퇴로 보강", "escort", "any", "0.37,0.72", "10").Then("first").
		On("rear", Reinforce("hoplite:6 bowman:6", "0.37,0.72"))
	s.Ending = "살아남은 병사들이 평양으로 향했다. 그들에게는 아직 돌아갈 나라가 있었다."

	s = c.Ms[8]
	s.Brief = []string{"그들이 돌아간 성을, 이제는 우리가 함락해야 한다.", "이제 신라의 김인문을 지휘한다. 당군과 함께 평양성을 포위하되, 성밖에 남은 사람들에게는 빠져나갈 길을 열어 주어라."}
	delayedCart19(s, "평양 피란 수레", "0.63,0.25")
	s.Opt("refuge", "피란민을 만나 북쪽 길로 안내", "escort", "any", "0.63,0.25", "10").
		On("refuge", Act56("token56", "평양 피란 수레")).
		Opt("safe", "피란 수레를 북쪽 고개 너머로 호송", "deliver56", "0.82,0.14", "12", "평양 피란 수레").Then("refuge").
		On("safe", Act56("retire56", "평양 피란 수레"), Reveal("0.77,0.63"), Reveal("평양성"), Say("평양 피란민", "대장님, 저기 보이는 불빛이 남문입니다. 우리 식구들이 손을 흔들고 있습니다!")).
		Tip("북쪽 길에서 피란민을 만나면 수레를 지휘할 수 있습니다. 호송을 마치면 피란민이 남문으로 가는 길을 알려 줍니다.")
	return c
}

func delayedCart19(s *Scn, label, at string) {
	s.Token56(label, "tradecart", at)
	s.Tokens56[len(s.Tokens56)-1].Delayed = true
}

func lastExpedition19(s *Scn) {
	s.Title, s.Year = "제국의 마지막 원정", "613–614"
	s.Brief = []string{"613년 요동성. 며칠째 같은 자리에 깃발이 나부낀다. 성문을 열기 전에 정찰병을 보내 적이 남아 있는지 살펴라.", "614년 비사성. 바다에 다시 돛이 보인다. 상륙군의 공성 진지를 깨고 사신이 지나갈 길을 열어라."}
	s.Ending = "곡사정을 넘겨받은 수나라 군대는 물러갔다. 네 해 뒤 수나라가 무너졌고, 당이 그 자리를 차지했다."
	s.Guide = []string{"정찰이 끝나면 이듬해 비사성으로 넘어갑니다. 사절과 호송 수레는 아군 본진에 도착합니다.", s.Guide[1]}
	s.Objs, s.Evs = nil, nil
	// Before the year changes, neither the envoy nor the prisoner can be
	// sent ahead. The second phase runs on its own clock after scouting.
	for i := range s.Tokens56 {
		s.Tokens56[i].Delayed = true
	}
	s.Obj("scout", "북쪽 고개에서 수의 철수 확인", "escort", "any", "0.37,0.21", "8").
		Opt("stores", "남겨진 군량을 찾아 식량과 목재 확보", "escort", "any", "0.35,0.52", "8").Then("scout").
		On("stores", Gift(400, 400, 0, 0)).
		On("scout", Say("정찰병", "양현감이 군사를 일으켰습니다. 깃발만 남겨 두고 모두 떠났습니다!"), Reveal("비사성 상륙군"), Act56("token56", "협상 사절"), Act56("token56", "곡사정의 호송 수레")).
		Obj("road", "상륙군 공성 시설 파괴", "destroy", "비사성 상륙군", "siege").Then("scout").
		During("road", 6, 0, 1, Say("고구려 수비대장", "614년 비사성. 바다에 다시 돛이 보인다. 상륙군의 공성 진지를 깨고 사신이 지나갈 길을 열어라."), Wave("비사성 상륙군", "swordfoot:4 bowman:4", "0.72,0.5")).
		During("road", 110, 110, 2, Wave("비사성 상륙군", "swordfoot:4 bowman:4", "0.72,0.5")).
		On("road", MakeAlly("수 외교 사절단"), Reveal("0.75,0.21")).
		Obj("envoy", "사절과 곡사정 호송 수레를 교섭지로 이동", "deliver56", "0.75,0.21", "12", "협상 사절", "곡사정의 호송 수레").Then("road")
}

func ansi19(s *Scn) {
	s.Title = "안시성"
	s.Brief = []string{"주필산에서 구원군이 무너졌다. 안시성 앞까지 흩어진 병사들을 거두고 부상자를 성안으로 들여보내라.", "당군이 쌓는 흙산이 날마다 성벽에 가까워진다. 그들이 성을 내려다보기 전에 먼저 저 언덕에 올라야 한다."}
	s.Guide = []string{"북쪽에서는 보병, 남쪽에서는 궁수가 합류합니다. 부상자 수레를 들일 때마다 성안에 치료병과 수비병이 합류합니다.", "한 부대와 수레 한 대만 구해도 농성이 시작됩니다. 남은 병사와 부상자는 공성전 중에도 구할 수 있습니다.", s.Guide[len(s.Guide)-1]}
	s.Objs, s.Evs = nil, nil
	const north, south = "0.44,0.20", "0.42,0.79"
	delayedCart19(s, "부상자 수레 1", north)
	delayedCart19(s, "부상자 수레 2", south)
	s.At(1, WallLine("me", "0.32,0.3", "0.32,0.63", true)).
		Opt("north", "북쪽 잔군과 합류", "escort", "any", north, "9").
		On("north", Reinforce("swordfoot:8", north), Act56("token56", "부상자 수레 1")).
		Opt("south", "남쪽 잔군과 합류", "escort", "any", south, "9").
		On("south", Reinforce("bowman:8", south), Act56("token56", "부상자 수레 2")).
		Obj("rally", "두 부대 중 한 곳 이상 구출", "choice56", "1", "north", "south").
		Opt("cart1", "북쪽 부상자 수레를 안시성 안으로 호송", "deliver56", "0.18,0.48", "13", "부상자 수레 1").Then("north").
		On("cart1", Reinforce("priest:1 hoplite:4", "0.20,0.45")).
		Opt("cart2", "남쪽 부상자 수레를 안시성 안으로 호송", "deliver56", "0.18,0.48", "13", "부상자 수레 2").Then("south").
		On("cart2", Reinforce("priest:1 hoplite:4", "0.20,0.51")).
		Obj("wounded", "부상자 수레 한 대 이상을 안시성 안으로 호송", "choice56", "1", "cart1", "cart2").Then("rally").
		On("wounded", Say("안시성주", "성문을 닫아라! 아직 돌아오지 못한 이들을 위해 샛문은 열어 두어라.")).
		Obj("hold", "안시성주를 6분간 보호", "defend", "안시성주", "360").Then("wounded").
		During("hold", 40, 95, 4, Wave("당 공성 진지", "swordfoot:5 catapult:1", "0.7,0.27")).
		On("hold", Say("안시성주", "토산 한쪽이 무너졌다. 성문을 열어라. 적이 수습하기 전에 올라간다!"), Reinforce("swordfoot:12 bowman:8", "0.32,0.52")).
		Obj("mound", "무너진 토산의 적 탑 파괴", "destroy", "토산 수비대", "tower").Then("hold").
		On("mound", Wave("당 공성 진지", "swordfoot:10 bowman:8", "0.76,0.55"), alliedAttack56("당 공성 진지", "0.65,0.65"), CutSupply("당 공성 진지"), Say("정찰병", "토산으로 적이 몰려옵니다. 능선 아래에서 막아내십시오!")).
		Obj("secure", "토산을 병력 8기 이상으로 120초간 확보", "hold56", "0.65,0.65", "120", "13", "8").Then("mound")
}
