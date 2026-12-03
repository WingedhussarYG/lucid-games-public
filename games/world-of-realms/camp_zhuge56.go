package main

func zhuge56() Camp {
	c := Camp{Cont: ancientCont, Name: "제갈공명", Civ: "shuhan", Era: "208–234", Desc: "강동의 동맹에서 오장원의 철수까지. 외교와 군량, 진격과 후퇴로 촉한의 군대를 이끈다."}
	s := plan56("ZG01", "levas_bay", "D", "제갈량")
	s.Ally("손권의 사절단", "dongwu", "0.4,0.22", "village", "hoplite:6 bowman:6").Static().Ally("주유의 함대", "dongwu", "0.34,0.55", "docks", "trireme:8 firegalley:3").Static().
		Enemy("조조의 수군", "caowei", "0.77,0.55", "docks", "trireme:14 bowman:8").Static().Enemy("조조의 강안 진영", "caowei", "0.8,0.25", "camp", "swordfoot:12 bowman:10").Static().
		Obj("alliance", "제갈량을 손권의 사절단에 인도", "escort", "제갈량", "손권의 사절단", "12").Obj("supply", "동맹에 목재 600·금 300 제공", "tribute56", "주유의 함대", "0", "600", "300").Then("alliance").
		Obj("fleet", "조조 수군의 보급 선착장 파괴", "destroy", "조조의 수군", "dock").Then("supply").Obj("bank", "강안 군사 진지 파괴", "destroy", "조조의 강안 진영", "barracks,siege").Then("fleet").
		On("alliance", Gift(400, 300, 150, 0)).On("supply", Spawn("주유의 함대", "firegalley:5 trireme:5", "0.36,0.77"), alliedAttack56("주유의 함대", "조조의 수군"), Reinforce("trireme:5", "0.28,0.78"), Say("주유", "황개의 불배가 먼저 간다. 뒤따르는 함대는 적의 퇴로를 막아라.")).On("fleet", CutSupply("조조의 수군"), Reinforce("catapult:3 hoplite:8", "0.65,0.3")).
		Tip("제갈량은 동맹과 보급을 담당합니다. 목재와 금을 제공하면 주유의 함대가 실제로 공격하고 플레이어에게도 전투선이 지급됩니다.")
	waves56(s, "조조의 수군", "trireme:3", "0.82,0.8", 4)
	c.Ms = append(c.Ms, s)
	s = plan56("ZG02", "tarno_confluence", "A", "제갈량")
	join56(s, "zhao", "조운의 별동대", "shuhan", "0.35,0.77", "cav:10 bowman:8")
	post56(s, "river", "강변 수송로 초소", "shuhan", "0.61,0.77")
	post56(s, "land", "북쪽 산길 초소", "shuhan", "0.64,0.22")
	s.Enemy("성도 수비대", "shuhan", "0.82,0.48", "city", "swordfoot:14 bowman:16 cav:6").Walls(2).Static().Lead("유장", "cav").Obj("city", "성도 지휘 요새 파괴", "destroy", "성도 수비대", "castle").Then("zhao", "river", "land").Obj("surrender", "유장의 항복을 받기", "capture56", "유장").Then("city").
		On("zhao", Reinforce("catapult:3 priest:1", "0.37,0.73")).On("surrender", Join("성도 수비대")).Tip("조운의 별동대를 합류시킨 뒤 남북 두 진격로를 여세요. 성도 민가 전체를 파괴할 필요 없이 지휘 요새와 유장만 제압하면 됩니다.")
	c.Ms = append(c.Ms, s)
	s = plan56("ZG03", "irmos_grove", "F", "제갈량")
	s.Neutral("남중 동쪽 마을", "shuhan", "0.65,0.2", "village", "villager:8 bowman:6").Static().Neutral("남중 남쪽 마을", "shuhan", "0.64,0.8", "village", "villager:8 hoplite:6").Static().Enemy("남중 저항군", "shuhan", "0.82,0.48", "camp", "swordfoot:14 bowman:12 warele:3").Static().Lead("맹획", "cav").
		Obj("east", "동쪽 마을에 식량 400·목재 200 전달", "tribute56", "남중 동쪽 마을", "400", "200", "0").Obj("south", "남쪽 마을에 식량 400·목재 200 전달", "tribute56", "남중 남쪽 마을", "400", "200", "0").Obj("chief", "맹획을 제압해 귀순을 받기", "capture56", "맹획").Then("east", "south").
		On("east", Join("남중 동쪽 마을"), Gift(200, 200, 150, 0)).On("south", Join("남중 남쪽 마을"), Reinforce("hoplite:10 bowman:8", "0.6,0.75")).On("chief", Join("남중 저항군")).Tip("숲길을 열고 두 마을과 교섭해 식량과 병력을 확보하세요. 맹획과 싸울 때는 코끼리에 창병을 집중시키고 주민을 보호합니다.")
	c.Ms = append(c.Ms, s)
	s = plan56("ZG04", "belnia_shelf", "A", "제갈량")
	for _, f := range []struct{ id, name, at string }{{"nanan", "남안 연락망", "0.38,0.2"}, {"tianshui", "천수 연락망", "0.66,0.24"}, {"anding", "안정 연락망", "0.65,0.78"}} {
		s.Neutral(f.name, "caowei", f.at, "village", "villager:6 bowman:6").Static().Opt(f.id, f.name+"에 식량 300 전달", "tribute56", f.name, "300", "0", "0").On(f.id, Join(f.name), Gift(100, 300, 200, 0))
	}
	s.Enemy("위 기산 방어군", "caowei", "0.82,0.48", "camp", "swordfoot:12 bowman:12 cav:8").Static().
		Obj("three", "세 군의 연락망 중 두 곳 확보", "choice56", "2", "nanan", "tianshui", "anding").Obj("jiang", "강유의 합류 지점에 도착", "escort", "제갈량", "0.72,0.3", "10").Then("three").Obj("camp", "기산 군사 진지 파괴", "destroy", "위 기산 방어군", "barracks,siege").Then("jiang").
		On("jiang", Reinforce("hero_jiangwei56:1 cav:8 bowman:8", "0.7,0.3"), Gift(400, 400, 300, 0)).Tip("연락망 세 곳 중 두 곳을 선택해 지원을 보내세요. 강유는 결투가 아니라 연락과 합류를 통해 촉군에 들어옵니다.")
	waves56(s, "위 기산 방어군", "cav:4 bowman:4", "0.75,0.48", 4)
	c.Ms = append(c.Ms, s)
	s = plan56("ZG05", "belnia_shelf", "E", "왕평")
	join56(s, "rally", "가정의 잔군", "shuhan", "0.38,0.25", "swordfoot:10 bowman:10")
	s.Enemy("장합의 추격대", "caowei", "0.8,0.3", "camp", "cav:16 bowman:12").Static().
		Token56("가정 부상자 수레", "tradecart", "0.22,0.46").Obj("rear", "중앙 고개를 병력 8기로 60초간 확보", "hold56", "0.5,0.5", "60", "13", "8").Then("rally").
		Obj("withdraw", "왕평과 전투 병력 24기를 남서쪽으로 철수", "extract", "왕평", "0.18,0.83", "24", "15").Then("rear").Obj("wounded", "부상자 수레를 남서쪽 귀환지로 이동", "deliver56", "0.18,0.83", "15", "가정 부상자 수레").Then("rear").
		On("rear", Reinforce("hoplite:8 bowman:8", "0.35,0.65")).Tip("마속의 패전 뒤 흩어진 병력을 수습합니다. 고개에서 시간을 벌고 부상자 수레와 충분한 병력을 함께 데려오세요.")
	waves56(s, "장합의 추격대", "cav:5 bowman:3", "0.72,0.35", 4)
	c.Ms = append(c.Ms, s)
	s = plan56("ZG06", "belnia_shelf", "E", "제갈량")
	s.Enemy("진창 수비대", "caowei", "0.78,0.46", "fortress", "swordfoot:16 bowman:18").Walls(2).Static().Enemy("왕쌍의 추격대", "caowei", "0.75,0.78", "camp", "cav:10 bowman:8").Static().Lead("왕쌍", "cav").
		Obj("north", "진창 북쪽 방어선 정찰", "escort", "any", "0.65,0.2", "10").Obj("south", "진창 남쪽 방어선 정찰", "escort", "any", "0.63,0.66", "10").Obj("siege", "성 밖 공성 거점을 60초간 유지", "hold56", "0.57,0.47", "60", "12", "8").Then("north", "south").
		Obj("withdraw", "제갈량과 병력 16기를 서쪽으로 철수", "extract", "제갈량", "0.17,0.48", "16", "14").Then("siege").Opt("wang", "왕쌍 격파", "kill", "왕쌍").Then("siege").
		On("siege", Attack("왕쌍의 추격대"), Say("제갈량", "성벽을 무리하게 치지 않는다. 공병과 부상자를 먼저 돌려보내라.")).Tip("진창 함락은 승리 조건이 아닙니다. 방어선을 확인하고 공성 거점을 지킨 뒤 병력을 보존해 철수하세요.")
	c.Ms = append(c.Ms, s)
	s = plan56("ZG07", "belnia_shelf", "A", "제갈량")
	join56(s, "chen", "진식의 별동대", "shuhan", "0.38,0.75", "swordfoot:10 bowman:10 catapult:2")
	camp56(s, "wudu", "무도 수비대", "caowei", "0.7,0.2", "swordfoot:10 bowman:10")
	camp56(s, "yinping", "음평 수비대", "caowei", "0.7,0.8", "hoplite:10 bowman:10")
	s.Enemy("곽회의 구원군", "caowei", "0.82,0.48", "camp", "cav:14 bowman:10").Static().Obj("jianwei", "건위 방면을 병력 12기로 90초간 확보", "hold56", "0.53,0.5", "90", "13", "12").Then("chen").
		On("jianwei", CutSupply("곽회의 구원군"), Act56("retreat56", "곽회의 구원군", "0.95,0.48"), Gift(500, 500, 300, 0)).Tip("진식의 부대와 합류해 두 군을 공략하면서 중앙에서 구원군을 견제하세요. 곽회가 물러나면 추격할 필요가 없습니다.")
	waves56(s, "곽회의 구원군", "cav:4 bowman:4", "0.76,0.48", 3)
	c.Ms = append(c.Ms, s)
	s = plan56("ZG08", "tarno_confluence", "B", "제갈량")
	post56(s, "road1", "동쪽 잔도 차단군", "caowei", "0.62,0.22")
	post56(s, "road2", "남쪽 잔도 차단군", "caowei", "0.65,0.78")
	s.Enemy("조진의 원정군", "caowei", "0.83,0.49", "camp", "swordfoot:16 cav:10 bowman:12").Static().
		Obj("grain", "경작지 4개 확보", "build", "farm", "4").Obj("hold", "한중 지휘부를 8분간 보호", "defend", "제갈량", "480").Obj("route", "잔도 복구 자재로 목재 800 확보", "gather", "1", "800").Then("road1", "road2").
		On("road1", Gift(300, 400, 150, 0), CutSupply("동쪽 잔도 차단군")).On("road2", Gift(300, 400, 150, 0)).On("hold", CutSupply("조진의 원정군"), Act56("retreat56", "조진의 원정군", "0.95,0.49")).
		Every(180, 120, 3, Wave("조진의 원정군", "cav:4 swordfoot:6", "0.75,0.5")).Tip("이번 임무는 북벌이 아니라 위의 침공을 막는 방어전입니다. 경작지를 일구고 두 잔도 접근로를 회복해 장마 속 보급을 유지하세요.")
	c.Ms = append(c.Ms, s)
	s = plan56("ZG09", "tarno_confluence", "A", "제갈량")
	s.Ally("왕평의 방어대", "shuhan", "0.35,0.75", "camp", "hoplite:12 bowman:10").Static().Enemy("상규 수비대", "caowei", "0.7,0.22", "camp", "cav:10 bowman:12").Static().Enemy("장합의 기병대", "caowei", "0.8,0.75", "camp", "cav:14 bowman:8").Static().Lead("장합", "cav").
		Token56("상규 군량 수레 1", "tradecart", "0.62,0.25").Token56("상규 군량 수레 2", "tradecart", "0.68,0.24").Token56("상규 군량 수레 3", "tradecart", "0.73,0.25").
		Obj("grain", "세 군량 수레를 서쪽 본진에 운반", "deliver56", "0.18,0.48", "15", "상규 군량 수레 1", "상규 군량 수레 2", "상규 군량 수레 3").Obj("wang", "왕평의 방어대와 합류", "escort", "제갈량", "왕평의 방어대", "12").
		Obj("mumen", "목문 매복 지점을 병력 10기로 60초간 확보", "hold56", "0.47,0.77", "60", "13", "10").Then("grain", "wang").Obj("zhang", "추격하는 장합 격파", "kill", "장합").Then("mumen").
		Obj("return", "제갈량과 병력 20기를 한중 귀환로로 이동", "extract", "제갈량", "0.18,0.85", "20", "15").Then("zhang").On("wang", Join("왕평의 방어대")).
		On("grain", Gift(800, 300, 200, 0), Say("전령", "비 때문에 후방 군량 수송이 끊겼다는 이엄의 보고입니다. 철수 명령이 내려왔습니다.")).On("mumen", Attack("장합의 기병대"), Reinforce("bowman:12 hoplite:8", "0.44,0.75")).Tip("상규의 군량을 확보하더라도 장기 보급은 유지되지 않습니다. 왕평의 부대와 합류해 목문에서 추격군을 막은 뒤 돌아오세요.")
	c.Ms = append(c.Ms, s)
	s = plan56("ZG10", "tarno_confluence", "B", "제갈량")
	s.Hero("강유", "cav").Hero2("양의", "priest").Enemy("사마의의 방어군", "caowei", "0.8,0.48", "camp", "swordfoot:16 bowman:16 cav:8").Static().
		Token56("승상의 운구 수레", "tradecart", "0.2,0.43").Obj("fields", "둔전 경작지 3개 확보", "build", "farm", "3").Obj("harvest", "주민으로 식량 900을 채집", "harvest56", "900").Then("fields").
		Obj("hold", "둔전과 지휘부를 6분간 보호", "defend", "제갈량", "360").Then("fields").
		Obj("last", "강유와 전투 병력 24기를 남쪽 귀환로로 이동", "extract", "강유", "0.2,0.85", "24", "15").Then("harvest", "hold").
		Obj("coffin", "승상의 운구 수레를 남쪽 귀환로로 이동", "deliver56", "0.2,0.85", "15", "승상의 운구 수레").Then("harvest", "hold").
		On("hold", Act56("retire56", "제갈량"), Act56("token56", "승상의 운구 수레"), Say("양의", "승상께서 돌아가셨다. 명령대로 군진을 정돈하고 군대를 보존해 돌아간다."), Reinforce("swordfoot:12 hoplite:12 bowman:8", "0.24,0.54"), Gift(500, 500, 300, 0), CutSupply("사마의의 방어군")).
		Every(240, 150, 3, Wave("사마의의 방어군", "cav:4 bowman:4", "0.74,0.5")).Tip("식량 목표는 시작 자원이나 선물이 아니라 주민이 실제로 채집한 양입니다. 경작지와 주민을 보호하세요.", "제갈량의 병사 이벤트는 패배가 아닙니다. 이후 강유와 운구 수레를 보호하고 전투 병력 24기를 함께 철수시켜야 합니다.")
	s.Tokens56[0].Delayed = true
	c.Ms = append(c.Ms, s)
	return c
}
