package main

func songWar52() Camp {
	c := Camp{Cont: "아시아", Name: "몽골–남송 전쟁", Civ: "zhongyuan", Era: "1234–1279", Desc: "단평의 북벌에서 애산의 마지막 함대까지. 성을 지키는 일, 보급을 잇는 일, 패전 속 사람을 구하는 일을 번갈아 지휘한다."}
	c.Ms = []*Scn{
		fieldPlan(S("단평의 입락", "1234", "china", "금이 멸망한 뒤 남송은 옛 수도들을 되찾으려 북진했다. 전선은 넓어졌지만 폐허가 된 지역에서 보급을 마련하기는 어려웠다.", "전 자재의 부대로 낙양의 거점을 확보하고 식량을 모아 철수로를 열어라."), "전 자재").
			Enemy("낙양 외곽 진지", "ulus", "0.7,0.35", "outpost", "lancer:5 mountedbow:5").Pass(480).
			Enemy("남쪽 차단대", "ulus", "0.7,0.78", "camp", "lancer:8 mountedbow:6").Pass(720).
			Obj("city", "낙양 외곽의 탑 파괴", "destroy", "낙양 외곽 진지", "tower").
			Obj("grain", "원정 식량 1500 확보", "gather", "0", "1500").Then("city").
			Obj("return", "전 자재를 남쪽 귀환로로 이동", "escort", "전 자재", "0.65,0.88", "10").Then("grain").
			Opt("road", "차단대의 병영 파괴", "destroy", "남쪽 차단대", "barracks").On("road", CutSupply("남쪽 차단대"), Gift(500, 0, 0, 0)).
			Every(600, 180, 4, Wave("남쪽 차단대", "lancer:3 mountedbow:3", "0.7,0.75")).
			Tip("식량을 병력에 전부 쓰면 철수가 늦어집니다. 경작지와 어업을 확보하고 남쪽 진지를 먼저 약화시켜도 됩니다."),
		fieldPlan(S("조어성, 높은 성벽", "1259", "besor_shelf", "왕견의 조어성은 쓰촨의 산성 방어망에서 중요한 거점이었다. 몽케의 군대가 압박하지만 긴 포위는 공격자에게도 부담이다.", "조어성 지휘권을 인수하고 12분간 중심 회당을 지켜라."), "왕견").
			Ally("조어성", "zhongyuan", "0.36,0.5", "city", "villager:12 pike:10 xbow:10").Walls(2).Static().
			Enemy("몽골 공성 진지", "ulus", "0.75,0.28", "camp", "lancer:8 ram:3 stonecart:2").Pass(600).
			Obj("join", "왕견을 조어성으로 이동", "escort", "왕견", "조어성").
			Obj("hold", "조어성 중심 회당을 12분간 방어", "defend", "조어성 중심 회당", "720").Then("join").
			Opt("engines", "공성 공방 파괴", "destroy", "몽골 공성 진지", "siege").
			On("join", Join("조어성"), Gift(600, 800, 500, 600)).On("engines", CutSupply("몽골 공성 진지")).
			Every(240, 150, 6, Wave("몽골 공성 진지", "lancer:4 ram:1", "0.73,0.3")).
			Tip("주민으로 성문과 중심 회당을 수리하고 충차를 우선 공격하세요. 기병 기습으로 적 공성 시설을 부수면 후속 공세가 끊깁니다."),
		fieldPlan(S("양양의 강줄기", "1268–1272", "tarno_confluence", "양양과 번성의 포위전은 한수의 수운을 둘러싼 싸움이었다. 성 안의 병력만큼 보급선을 유지하는 능력이 중요했다.", "여문환으로 강가 보급 거점을 접촉하고 두 차단 진지를 제거하라. 이 임무의 성공은 장기 포위 속 한 차례 보급 작전의 성공을 뜻한다."), "여문환").
			Ally("한수 보급 거점", "zhongyuan", "0.45,0.48", "town", "villager:8 xbow:6 ram:2").Static().
			Enemy("동쪽 봉쇄선", "ulus", "0.75,0.32", "camp", "lancer:8 mountedbow:6").Pass(600).
			Enemy("남쪽 봉쇄선", "ulus", "0.72,0.76", "camp", "lancer:6 xbow:8").Pass(750).
			Obj("supply", "한수 보급 거점에 도착", "escort", "여문환", "한수 보급 거점").
			Obj("east", "동쪽 봉쇄선의 병영 파괴", "destroy", "동쪽 봉쇄선", "barracks").Then("supply").
			Obj("south", "남쪽 봉쇄선의 병영 파괴", "destroy", "남쪽 봉쇄선", "barracks").Then("supply").
			On("supply", Join("한수 보급 거점"), Gift(700, 700, 500, 250)).
			Tip("두 진지를 동시에 공격할 필요는 없습니다. 한쪽 보급로를 먼저 열어 경제를 안정시키고 다른 쪽으로 병력을 돌리세요."),
		S("번성이 무너진 뒤", "1273", "tarno_confluence", "원군의 공성 장비와 수륙 봉쇄가 번성을 무너뜨렸고 양양도 항복했다.", "여문환으로 피난민을 모은 다음 남쪽 집결지까지 이동하라.").Sz(160).Age(2).Me("army", "pike:12 xbow:10 knight:5 monk:2", "0.25,0.25").Hero("여문환", "knight").
			Ally("피난민 행렬", "zhongyuan", "0.4,0.5", "none", "villager:12 pike:8 ram:2").Static().
			Enemy("남쪽 차단 초소", "ulus", "0.65,0.72", "outpost", "lancer:6 xbow:6").Pass(-1).
			Enemy("원 공성군", "ulus", "0.78,0.25", "camp", "lancer:12 stonecart:3").Pass(600).
			Obj("people", "피난민 행렬과 합류", "escort", "여문환", "피난민 행렬").
			Obj("road", "남쪽 초소의 탑 파괴", "destroy", "남쪽 차단 초소", "tower").Then("people").
			Obj("escape", "여문환을 남쪽 집결지로 이동", "escort", "여문환", "0.5,0.88", "9").Then("road").
			On("people", Join("피난민 행렬"), Gift(400, 600, 300, 200)).
			Tip("추격대가 움직이기 전에 부대를 모으세요. 합류한 주민으로 안전한 곳에 경제 기반을 만들 수도 있습니다."),
		fieldPlan(S("정가주, 끊어진 전열", "1275", "china", "가사도의 군대는 원의 수륙 공세를 막으려 했지만 정가주에서 크게 패했다. 흩어진 부대를 보존할 길을 찾아야 한다.", "두 부대를 수습하고 귀환로의 군사 시설을 제거한 뒤 가사도를 집결지로 이동시켜라."), "가사도").
			Ally("서쪽 패잔병", "zhongyuan", "0.28,0.4", "none", "pike:8 xbow:6 monk:1").Static().
			Ally("중앙 패잔병", "zhongyuan", "0.5,0.55", "none", "knight:6 ram:2").Static().
			Enemy("원 추격대", "ulus", "0.75,0.25", "camp", "lancer:12 mountedbow:10").Pass(480).
			Enemy("귀환로 봉쇄군", "ulus", "0.7,0.75", "camp", "pike:8 xbow:8").Pass(-1).
			Obj("west", "서쪽 패잔병과 합류", "escort", "가사도", "서쪽 패잔병").
			Obj("center", "중앙 패잔병과 합류", "escort", "가사도", "중앙 패잔병").
			Obj("road", "귀환로 병영 파괴", "destroy", "귀환로 봉쇄군", "barracks").Then("west", "center").
			Obj("escape", "가사도를 집결지로 이동", "escort", "가사도", "0.5,0.88", "9").Then("road").
			On("west", Join("서쪽 패잔병")).On("center", Join("중앙 패잔병"), Gift(300, 400, 300, 0)).
			Tip("원군의 본거지까지 공격할 필요는 없습니다. 구조 순서와 퇴로를 정해 병력을 집중하세요."),
		fieldPlan(S("문천상의 남행", "1276–1278", "china", "임안이 항복한 뒤에도 문천상 등은 남쪽에서 저항을 이어 갔다. 흩어진 지방 거점을 잇는 일은 대규모 야전 승리와 달랐다.", "의병 거점 두 곳을 연결하고 식량을 확보하라."), "문천상").
			Ally("동쪽 의병", "zhongyuan", "0.48,0.35", "town", "villager:8 pike:6").Static().
			Ally("남쪽 의병", "zhongyuan", "0.55,0.78", "village", "villager:6 xbow:6").Static().
			Enemy("원 진압군", "ulus", "0.78,0.45", "camp", "lancer:10 mountedbow:8").Pass(600).
			Obj("east", "동쪽 의병과 합류", "escort", "문천상", "동쪽 의병").
			Obj("south", "남쪽 의병과 합류", "escort", "문천상", "남쪽 의병").
			Obj("food", "저항군 식량 1800 확보", "gather", "0", "1800").Then("east", "south").
			On("east", Join("동쪽 의병"), Gift(300, 500, 300, 200)).On("south", Join("남쪽 의병"), Gift(400, 300, 200, 0)).
			Every(540, 180, 5, Wave("원 진압군", "lancer:3 xbow:4", "0.75,0.45")).
			Opt("supply", "원 진압군의 병영 파괴", "destroy", "원 진압군", "barracks").On("supply", CutSupply("원 진압군")).
			Tip("두 거점의 주민을 인수하면 식량 생산을 분담할 수 있습니다. 장기전을 택하면 보급 시설을 먼저 파괴하세요."),
		S("애산의 마지막 항로", "1279", "ormit_isles", "애산에서 원군은 남송 함대의 보급과 식수 접근을 막았다. 밀집한 배들은 서로를 지키는 동시에 기동을 어렵게 했다.", "장세걸의 기함으로 외곽 함대와 합류하고 봉쇄선의 선착장을 파괴하라. 이어 8분을 버티며 탈출선을 확보한다.").Sz(160).Age(2).Me("both", "villager:10 galley:12 fire:5", "SW").Res(1000, 1600, 1300, 350).Hero("장세걸의 기함", "galley").
			Ally("외곽 남송 함대", "zhongyuan", "0.38,0.5", "docks", "galley:8 fire:4").Static().
			Enemy("원 봉쇄 함대", "ulus", "0.75,0.25", "docks", "galley:10 fire:5").Pass(540).
			Enemy("원 해안 거점", "zhongyuan", "0.75,0.75", "town", "villager:8 xbow:8").Pass(900).
			Obj("fleet", "기함으로 외곽 함대와 합류", "escort", "장세걸의 기함", "외곽 남송 함대", "18").
			Obj("blockade", "원 봉쇄 함대의 선착장 파괴", "destroy", "원 봉쇄 함대", "dock").Then("fleet").
			Obj("hold", "탈출 함로를 8분간 유지", "survive", "480").Then("blockade").
			On("fleet", Join("외곽 남송 함대"), Gift(300, 800, 700, 0)).On("blockade", CutSupply("원 봉쇄 함대")).
			Every(300, 180, 5, Wave("원 봉쇄 함대", "galley:3 fire:1", "NE")).
			Tip("기함을 불배 앞에 세우지 마세요. 선착장과 고깃배를 늘리고 손상된 함선은 주민으로 수리할 수 있습니다.", "배를 한 점에 밀집시키지 말고 불배와 경노선을 나눠 운용하세요."),
	}
	return c
}

func tran52() Camp {
	c := Camp{Cont: "아시아", Name: "쩐흥다오", Civ: "daiviet", Era: "1258–1288", Desc: "텅 빈 수도, 강변의 반격, 끊긴 군량선과 박당강의 조수. 대월의 대몽 항쟁을 지휘한다."}
	c.Ms = []*Scn{
		fieldPlan(S("동부두의 반격", "1258", "indochina", "첫 몽골 침공 때 대월은 수도를 비운 뒤 반격했다. 쩐흥다오는 이후의 항쟁을 이끌 인물로서 전쟁을 경험한다.", "피난 거점과 합류하고 몽골 전진 기지의 병영을 파괴하라."), "쩐흥다오").
			Ally("대월 피난 거점", "daiviet", "0.4,0.5", "town", "villager:10 pike:8").Static().
			Enemy("몽골 전진 기지", "ulus", "0.74,0.3", "camp", "lancer:10 mountedbow:8").Pass(600).
			Obj("people", "피난 거점과 합류", "escort", "쩐흥다오", "대월 피난 거점").
			Obj("strike", "전진 기지의 병영 파괴", "destroy", "몽골 전진 기지", "barracks").Then("people").
			On("people", Join("대월 피난 거점"), Gift(600, 600, 400, 250), Reinforce("ram:2", "0.35,0.52")).
			Tip("회복할 경제를 먼저 얻으세요. 창병과 투창병을 섞으면 기병 중심의 적을 적은 금으로 상대할 수 있습니다."),
		fieldPlan(S("탕롱을 비우는 결단", "1285", "indochina", "원군이 다시 대월로 들어왔다. 지킬 수 없는 곳에 전 병력을 소모하지 않고 사람과 군량을 옮기는 것이 저항의 조건이었다.", "북쪽 주민 거점에 접촉한 뒤 남쪽 재집결지로 이동하라."), "쩐흥다오").
			Ally("북쪽 주민 거점", "daiviet", "0.35,0.35", "village", "villager:12 pike:6").Static().
			Ally("남쪽 재집결지", "daiviet", "0.5,0.82", "town", "pike:6 xbow:6").Static().
			Enemy("원 기병 선봉", "ulus", "0.75,0.25", "camp", "lancer:12 mountedbow:8").Pass(540).
			Obj("evacuate", "북쪽 주민 거점과 합류", "escort", "쩐흥다오", "북쪽 주민 거점").
			Obj("safe", "쩐흥다오를 남쪽 재집결지로 이동", "escort", "쩐흥다오", "남쪽 재집결지").Then("evacuate").
			Obj("food", "반격 식량 1500 확보", "gather", "0", "1500").Then("safe").
			On("evacuate", Join("북쪽 주민 거점"), Gift(300, 600, 200, 200)).On("safe", Join("남쪽 재집결지"), Gift(500, 400, 300, 0)).
			Tip("기병으로 시야를 확보하고 느린 주민 행렬은 창병으로 보호하세요. 안전한 남쪽에서 식량을 모으면 됩니다."),
		fieldPlan(S("함뜨의 강변", "1285", "tarno_confluence", "함뜨에서의 반격은 쩐녓주앗 등 여러 지휘관과 병력의 협동이었다. 남쪽에서 온 원군과 북쪽의 주력을 갈라놓을 기회가 생겼다.", "강변 진지와 병영을 차례로 파괴해 반격의 통로를 열어라."), "쩐흥다오").
			Ally("강변 지원군", "daiviet", "0.38,0.5", "none", "xbow:10 pike:8 ram:2").Static().
			Enemy("강변 초소", "ulus", "0.65,0.4", "outpost", "lancer:6 xbow:6").Pass(-1).
			Enemy("원 남부군", "zhongyuan", "0.78,0.75", "camp", "pike:10 xbow:10").Pass(600).
			Obj("join", "강변 지원군과 합류", "escort", "쩐흥다오", "강변 지원군").
			Obj("river", "강변 탑 파괴", "destroy", "강변 초소", "tower").Then("join").
			Obj("camp", "원 남부군 병영 파괴", "destroy", "원 남부군", "barracks").Then("river").
			On("join", Join("강변 지원군"), Gift(400, 400, 400, 0)).On("river", CutSupply("원 남부군")).
			Every(480, 150, 4, Wave("원 남부군", "pike:4 xbow:4", "0.78,0.7")).
			Tip("한 전선을 먼저 정리하세요. 강변 초소를 제거하면 남부군 증원이 끊겨 두 번째 공격이 쉬워집니다."),
		fieldPlan(S("쯔엉즈엉의 합류", "1285", "tarno_confluence", "쩐꽝카이 등의 반격이 쯔엉즈엉을 거쳐 탕롱으로 이어졌다. 수로 거점과 육상 길목을 함께 확보해야 했다.", "쩐꽝카이의 부대와 합류하고 적 선착장과 중심 회당을 파괴하라."), "쩐흥다오").
			Ally("쩐꽝카이 부대", "daiviet", "0.42,0.48", "town", "villager:8 pike:8 ram:2").Lead("쩐꽝카이", "knight").Static().
			Enemy("쯔엉즈엉 주둔군", "ulus", "0.75,0.28", "docks", "galley:4 pike:8 xbow:8").Pass(600).
			Enemy("탕롱 주둔군", "ulus", "0.75,0.75", "town", "lancer:10 mountedbow:8").Pass(780).
			Obj("join", "쩐꽝카이 부대와 합류", "escort", "쩐흥다오", "쩐꽝카이 부대").
			Obj("dock", "적 선착장 파괴", "destroy", "쯔엉즈엉 주둔군", "dock").Then("join").
			Obj("city", "탕롱 중심 회당 파괴", "destroy", "탕롱 주둔군", "tc").Then("dock").
			On("join", Join("쩐꽝카이 부대"), Gift(500, 600, 500, 250)).On("dock", CutSupply("탕롱 주둔군"), Reinforce("ram:2", "0.4,0.5")).
			Tip("보급 선착장을 먼저 제거하면 도시 공격에 필요한 공성 지원을 얻습니다."),
		S("번돈의 군량선", "1288", "levas_bay", "쩐카인주의 번돈 공격은 원군의 군량 수송에 큰 타격을 주었다. 큰 야전군을 이기는 길이 반드시 그 주력과 싸우는 것만은 아니었다.", "쩐흥다오로 연안 지원군과 합류하고 수송 거점의 선착장을 파괴하라. 주력 기병 기지는 우회할 수 있다.").Sz(160).Age(2).Me("both", "villager:10 galley:10 fire:4 pike:8", "SW").Hero("쩐흥다오", "knight").Res(900, 1400, 1000, 350).
			Ally("연안 지원군", "daiviet", "0.4,0.55", "docks", "galley:7 fire:3 villager:6").Static().
			Enemy("원 군량 수송대", "zhongyuan", "0.75,0.25", "docks", "galley:9 fire:3").Pass(600).
			Enemy("원 기병 본대", "ulus", "0.78,0.75", "fortress", "lancer:14 mountedbow:12").Pass(900).
			Obj("join", "연안 지원군과 합류", "escort", "쩐흥다오", "연안 지원군", "15").
			Obj("supply", "군량 수송대의 선착장 파괴", "destroy", "원 군량 수송대", "dock").Then("join").
			Obj("hold", "수송로를 5분간 차단", "survive", "300").Then("supply").
			On("join", Join("연안 지원군"), Gift(400, 800, 700, 0)).On("supply", CutSupply("원 기병 본대"), CutSupply("원 군량 수송대")).
			Every(420, 180, 4, Wave("원 군량 수송대", "galley:3", "NE")).
			Tip("강한 육상 본대보다 군량 수송대에 전력을 집중하세요. 선착장을 지키며 함선을 수리하고 어업을 유지합니다."),
		S("박당강의 썰물", "1288", "levas_bay", "쩐흥다오는 강의 조수와 말뚝 장애물을 이용해 퇴각하는 원 함대를 공격했다. 박물관에 남은 말뚝은 이 전투의 물적 흔적이다.", "선착장 두 곳을 확보하고 6분 동안 준비하라. 썰물이 시작되면 3분간 적 함대가 느려진다. 그 시간에 봉쇄 선착장을 파괴하라.").Sz(160).Age(2).Me("both", "villager:12 galley:12 fire:6 pike:6", "SW").Hero("쩐흥다오", "knight").Res(1100, 1800, 1300, 400).
			Enemy("원 퇴각 함대", "ulus", "0.75,0.25", "docks", "galley:14 fire:6").Pass(480).
			Obj("docks", "선착장 2채 확보", "build", "dock", "2").
			Obj("wait", "매복 준비 6분 유지", "survive", "360").Then("docks").
			Obj("fleet", "원 함대의 선착장 파괴", "destroy", "원 퇴각 함대", "dock").Then("wait").
			On("wait", ScnAct{Kind: "slowfleet", Args: []string{"원 퇴각 함대", "180"}}, Say("쩐흥다오", "물이 빠지고 있다. 느려진 적 함대를 나눠 공격하라!"), Gift(0, 600, 500, 0)).
			Every(300, 180, 4, Wave("원 퇴각 함대", "galley:3 fire:1", "NE")).
			Tip("선착장 두 곳에서 병력을 보충해 매복 시간을 준비하세요. 썰물은 적 함선의 이동을 늦추며 자동으로 승리시켜 주지는 않습니다.", "시간을 놓쳐도 임무가 막히지 않습니다. 경제를 유지해 다시 함대를 편성할 수 있습니다."),
	}
	return c
}

func yuefei52() Camp {
	c := Camp{Cont: "아시아", Name: "악비", Civ: "zhongyuan", Era: "1126–1140", Desc: "흩어진 군대의 재편, 양양 회복, 장강과 동정호의 보급, 북벌과 철수의 명령."}
	c.Ms = []*Scn{
		fieldPlan(S("무너진 북방의 길", "1126–1127", "china", "금의 공세 속에 송의 북방 질서가 무너졌다. 악비는 다시 군에 들어갔고 남쪽으로 옮겨 가는 전쟁에서 부대를 이끌었다.", "흩어진 병력을 수습하고 남쪽 집결지로 이동하라."), "악비").
			Ally("송의 잔여 부대", "zhongyuan", "0.45,0.48", "none", "pike:10 xbow:8 monk:2").Static().
			Enemy("여진 추격대", "jurchen_jin", "0.75,0.25", "camp", "lancer:10 mountedbow:8").Pass(600).
			Enemy("남쪽 차단 초소", "jurchen_jin", "0.7,0.75", "outpost", "lancer:5 xbow:5").Pass(-1).
			Obj("rally", "잔여 부대와 합류", "escort", "악비", "송의 잔여 부대").
			Obj("road", "남쪽 초소의 탑 파괴", "destroy", "남쪽 차단 초소", "tower").Then("rally").
			Obj("return", "악비를 남쪽 집결지로 이동", "escort", "악비", "0.5,0.88", "9").Then("road").
			On("rally", Join("송의 잔여 부대"), Reinforce("ram:2", "0.4,0.5"), Gift(400, 400, 300, 0)).
			Tip("기병 선봉을 창병으로 막고 충차를 보호하세요. 북쪽의 적 본대를 쫓을 필요는 없습니다."),
		fieldPlan(S("건강으로 돌아가는 길", "1130", "tarno_confluence", "악비의 군대는 장강 일대에서 금군과 싸우며 건강 회복에 참여했다. 강을 낀 도시에서 전선과 보급을 함께 다뤄야 했다.", "강변 초소를 제거하고 건강의 중심 회당을 파괴하라."), "악비").
			Enemy("장강 초소", "jurchen_jin", "0.65,0.4", "outpost", "lancer:6 xbow:6").Pass(-1).
			Enemy("건강 주둔군", "jurchen_jin", "0.78,0.75", "town", "lancer:10 mountedbow:10").Pass(660).
			Obj("river", "장강 초소의 탑 파괴", "destroy", "장강 초소", "tower").
			Obj("city", "건강 주둔군 중심 회당 파괴", "destroy", "건강 주둔군", "tc").Then("river").
			On("river", CutSupply("건강 주둔군"), Reinforce("ram:3", "0.3,0.6"), Gift(400, 500, 400, 0)).
			Every(480, 180, 4, Wave("건강 주둔군", "lancer:3 mountedbow:3", "0.76,0.7")).
			Tip("외곽 초소를 파괴하면 공성 지원이 도착합니다. 금을 모두 기사에 쓰지 말고 창병과 투창병을 함께 생산하세요."),
		fieldPlan(S("양양 여섯 고을", "1134", "china", "악비의 군대는 양양을 포함한 여섯 주를 회복해 남송의 방어선을 북쪽으로 밀어 올렸다.", "양양의 외곽 거점을 확보하고 동쪽·서쪽 주둔군의 중심 회당을 제거하라."), "악비").Hero2("악운", "knight").
			Ally("양양 주민", "zhongyuan", "0.4,0.48", "town", "villager:10 pike:6").Static().
			Enemy("동쪽 주둔군", "zhongyuan", "0.75,0.25", "town", "pike:10 xbow:10").Pass(600).
			Enemy("서쪽 주둔군", "jurchen_jin", "0.75,0.75", "town", "lancer:10 mountedbow:8").Pass(840).
			Obj("city", "양양 주민과 합류", "escort", "악비", "양양 주민").
			Obj("east", "동쪽 중심 회당 파괴", "destroy", "동쪽 주둔군", "tc").Then("city").
			Obj("west", "서쪽 중심 회당 파괴", "destroy", "서쪽 주둔군", "tc").Then("city").
			On("city", Join("양양 주민"), Gift(700, 700, 500, 400), Reinforce("ram:3", "0.38,0.52")).
			Tip("양쪽 적은 병종이 다릅니다. 동쪽에는 기병·공성 지원을, 서쪽에는 창병·투창병을 준비하세요."),
		fieldPlan(S("동정호의 양식", "1135", "levas_bay", "동정호의 양요 세력 토벌은 금과의 전쟁과 별개로 남송 내부의 통제와 보급 문제를 드러낸다.", "호수의 보급 선착장을 제거하고 남은 병력을 받아들일 군량을 마련하라."), "악비").
			Enemy("양요 수군 거점", "zhongyuan", "0.75,0.3", "docks", "galley:8 pike:8").Pass(600).
			Neutral("호반 주민", "zhongyuan", "0.6,0.75", "village", "villager:10").LocalTruce("양요 수군 거점").Static().
			Obj("dock", "수군 거점 선착장 파괴", "destroy", "양요 수군 거점", "dock").
			Obj("grain", "주민과 병력을 위한 식량 1700 확보", "gather", "0", "1700").Then("dock").
			Obj("people", "호반 주민 보호", "defend", "호반 주민", "99999", "villagers").
			On("dock", CutSupply("양요 수군 거점"), Reinforce("villager:6 pike:8", "0.25,0.7"), Gift(400, 600, 300, 0)).
			Tip("해안의 선착장은 지상 병력이나 함선으로 공격할 수 있습니다. 호반 주민에게 범위 공격을 하지 마세요."),
		fieldPlan(S("언성의 기병", "1140", "china", "완안종필의 군대와 맞선 언성 전투는 악비의 북벌에서 중요한 전투였다.", "전방 거점을 인수해 10분을 버틴 뒤 금군의 공성 시설을 파괴하라."), "악비").Hero2("악운", "knight").
			Ally("언성 수비대", "zhongyuan", "0.4,0.5", "town", "villager:10 pike:12 xbow:8").Walls(1).Static().
			Enemy("여진 기병군", "jurchen_jin", "0.76,0.3", "camp", "lancer:16 mountedbow:8").Pass(540).
			Obj("city", "언성 수비대와 합류", "escort", "악비", "언성 수비대").
			Obj("hold", "언성 중심 회당을 10분간 방어", "defend", "언성 수비대 중심 회당", "600").Then("city").
			Obj("supply", "금군 공성 시설 파괴", "destroy", "여진 기병군", "siege").Then("hold").
			On("city", Join("언성 수비대"), Gift(600, 700, 500, 400)).
			Every(240, 150, 5, Wave("여진 기병군", "lancer:5 mountedbow:3", "0.74,0.3")).
			Tip("창병을 여러 줄로 세우고 궁수와 수도사를 뒤에 두세요. 영웅의 체력만 믿고 기병을 추격하지 마세요."),
		fieldPlan(S("영창, 그리고 귀환 명령", "1140", "china", "영창에서도 송군은 금군과 싸웠다. 그러나 군사적 성과와 조정의 정치적 판단은 같지 않았다. 악비는 철수했고 1142년에 처형되었다.", "전방 차단군을 격파한 뒤 식량을 모으고 악비를 남쪽으로 귀환시켜라."), "악비").Hero2("악운", "knight").
			Enemy("영창 공격군", "jurchen_jin", "0.75,0.3", "camp", "lancer:14 mountedbow:10").Pass(540).Lead("금군 야전 지휘관", "knight").
			Enemy("남쪽 차단군", "jurchen_jin", "0.7,0.76", "outpost", "lancer:6 xbow:6").Pass(-1).
			Obj("battle", "야전 지휘관 격파", "kill", "금군 야전 지휘관").
			Obj("supply", "귀환 식량 1500 확보", "gather", "0", "1500").Then("battle").
			Obj("leave", "악비를 남쪽 귀환로로 이동", "escort", "악비", "0.5,0.88", "10").Then("supply").
			On("battle", Say("전령", "귀환 명령입니다. 남은 병력을 보존하십시오."), Gift(0, 500, 300, 0)).
			Tip("전투에서 이겨도 임무가 끝나지 않습니다. 보급과 퇴로를 남겨 두고 영웅을 안전하게 이동시키세요."),
	}
	return c
}

func naresuan52() Camp {
	c := Camp{Cont: "아시아", Name: "나레수안", Civ: "siam_realm", Era: "1584–1605", Desc: "아유타야의 독립, 강의 방어, 코끼리 부대의 협동과 먼 원정의 한계. 시암을 이끄는 여섯 작전."}
	c.Ms = []*Scn{
		S("사루윈을 건너는 사람들", "1584", "indochina", "페구에서 성장기를 보낸 나레수안은 아유타야의 왕자로 돌아왔다. 1584년의 결별 뒤에는 선언뿐 아니라 병력과 주민의 귀환이 필요했다.", "귀환 행렬을 모아 남쪽 거점까지 호위하라.").Civ("siam_realm").Sz(160).Age(2).Me("army", "pike:10 xbow:10 krabi:6 monk:2", "0.25,0.25").Hero("나레수안", "elephant").Hero2("에카톳사롯", "elephant").Res(600, 800, 500, 300).
			Ally("귀환 행렬", "siam_realm", "0.4,0.5", "none", "villager:12 pike:8").Static().
			Ally("남쪽 귀환 거점", "siam_realm", "0.5,0.83", "town", "pike:8 xbow:6").Static().
			Enemy("페구 추격군", "irrawaddy", "0.75,0.25", "camp", "elephant:5 pike:10 xbow:8").Pass(660).
			Obj("people", "귀환 행렬과 합류", "escort", "나레수안", "귀환 행렬").
			Obj("home", "나레수안을 귀환 거점으로 이동", "escort", "나레수안", "남쪽 귀환 거점").Then("people").
			On("people", Join("귀환 행렬"), Gift(500, 700, 300, 200)).On("home", Join("남쪽 귀환 거점")).
			Tip("코끼리 영웅은 빠른 정찰병이 아닙니다. 창병으로 뒤를 막고 크라비-크라봉 전사의 약화 효과 범위 안에서 싸우세요."),
		fieldPlan(S("아유타야의 물길", "1586–1587", "indochina", "아유타야는 강으로 둘러싸인 도시였다. 버마군의 압박을 견디려면 성벽뿐 아니라 수리와 식량 공급이 필요했다.", "수비대를 인수하고 중심 회당을 12분간 지켜라. 외곽 보급소를 공격하면 추가 공세를 끊을 수 있다."), "나레수안").Hero2("에카톳사롯", "elephant").
			Ally("아유타야 수비대", "siam_realm", "0.4,0.5", "city", "villager:12 krabi:8 xbow:10").Walls(2).Static().
			Enemy("페구 공성 진지", "irrawaddy", "0.75,0.28", "camp", "elephant:6 ram:3 pike:10").Pass(600).
			Obj("city", "아유타야 수비대와 합류", "escort", "나레수안", "아유타야 수비대").
			Obj("hold", "아유타야 중심 회당을 12분간 방어", "defend", "아유타야 수비대 중심 회당", "720").Then("city").
			Opt("supply", "공성 시설 파괴", "destroy", "페구 공성 진지", "siege").
			On("city", Join("아유타야 수비대"), Gift(700, 800, 600, 600)).On("supply", CutSupply("페구 공성 진지")).
			Every(240, 150, 6, Wave("페구 공성 진지", "elephant:2 pike:4 ram:1", "0.72,0.3")).
			Tip("코끼리는 창병과 수도사로 상대하세요. 수리할 주민을 남기고 자원 창고가 전선에 노출되지 않게 합니다."),
		fieldPlan(S("왕위와 국경", "1590–1591", "indochina", "나레수안의 즉위 뒤에도 국경의 군사적 압박은 이어졌다. 새 군대는 왕실의 코끼리와 보병, 화기 부대를 함께 운용해야 했다.", "국경 거점을 인수하고 기병양성소 두 곳과 코끼리 총병 4기를 확보하라. 이어 전방 병영을 파괴한다."), "나레수안").
			Ally("국경 수비대", "siam_realm", "0.4,0.5", "town", "villager:10 krabi:6").Static().
			Enemy("전방 침공군", "irrawaddy", "0.75,0.3", "camp", "elephant:7 pike:10 xbow:8").Pass(780).
			Obj("join", "국경 수비대와 합류", "escort", "나레수안", "국경 수비대").
			Obj("stable", "기병양성소 2채 확보", "build", "stable", "2").Then("join").
			Obj("guns", "코끼리 총병 4기 확보", "units", "elephantgun", "4").Then("stable").
			Obj("camp", "침공군 병영 파괴", "destroy", "전방 침공군", "barracks").Then("guns").
			On("join", Join("국경 수비대"), Gift(900, 700, 900, 300)).On("guns", Reinforce("ram:2", "0.3,0.65")).
			Tip("코끼리 총병은 기병양성소에서 생산합니다. 창병에 직접 붙이지 말고 보병의 뒤에서 사격하세요."),
		fieldPlan(S("농사라이의 코끼리", "1593", "indochina", "농사라이 전투는 나레수안과 에카톳사롯의 코끼리 싸움으로 널리 알려졌다.", "두 영웅을 보존하며 전위 부대를 약화시킨 뒤 적 야전 지휘관을 격파하라."), "나레수안").Hero2("에카톳사롯", "elephant").
			Enemy("버마 전위", "irrawaddy", "0.63,0.42", "camp", "pike:14 elephant:5").Pass(480).
			Enemy("버마 본대", "irrawaddy", "0.8,0.3", "camp", "elephant:8 xbow:10").Pass(900).Lead("버마 왕세자 부대 지휘관", "elephant").
			Obj("front", "전위 병영 파괴", "destroy", "버마 전위", "barracks").
			Obj("leader", "본대 지휘관 격파", "kill", "버마 왕세자 부대 지휘관").Then("front").
			On("front", CutSupply("버마 본대"), Reinforce("krabi:8 elephantgun:4 sangha:1", "0.35,0.6"), Gift(500, 300, 500, 0)).
			Every(540, 180, 4, Wave("버마 본대", "elephant:2 pike:5", "0.78,0.35")).
			Tip("크라비-크라봉 전사가 적을 약화시키고 총병이 창병을 공격하게 하세요. 승가 코끼리의 치료로 영웅을 보존합니다."),
		fieldPlan(S("서쪽 원정의 보급", "1595–1600", "indochina", "아유타야는 서쪽으로 영향력을 넓혔지만 먼 원정은 더 긴 군량선과 복잡한 동맹을 요구했다.", "중간 보급 거점을 확보하고 적의 공성 시설을 제거한 뒤 귀환 식량을 마련하라."), "나레수안").
			Ally("중간 보급 거점", "siam_realm", "0.45,0.5", "town", "villager:10 pike:8").Static().
			Enemy("서쪽 요새", "irrawaddy", "0.75,0.3", "fortress", "elephant:8 pike:12 xbow:10").Pass(780).
			Enemy("산길 차단군", "irrawaddy", "0.75,0.75", "camp", "pike:10 xbow:8").Pass(600).
			Obj("join", "중간 보급 거점과 합류", "escort", "나레수안", "중간 보급 거점").
			Obj("engines", "서쪽 공성 시설 파괴", "destroy", "서쪽 요새", "siege").Then("join").
			Obj("food", "귀환 식량 2000 확보", "gather", "0", "2000").Then("engines").
			Opt("road", "산길 병영 파괴", "destroy", "산길 차단군", "barracks").
			On("join", Join("중간 보급 거점"), Gift(700, 700, 600, 300)).On("road", CutSupply("산길 차단군"), Gift(500, 0, 0, 0)).
			Tip("목표는 모든 성의 파괴가 아닙니다. 공성 시설을 노리면서 귀환에 쓸 식량을 축적하세요."),
		fieldPlan(S("마지막 북행", "1605", "indochina", "나레수안은 북쪽 원정 중 병으로 세상을 떠났다.", "출발 전 보급을 모으고 에카톳사롯을 북쪽 집결지로 호위하라."), "에카톳사롯").
			Ally("북쪽 집결지", "siam_realm", "0.5,0.2", "town", "villager:8 krabi:8").Static().
			Enemy("산길 습격대", "irrawaddy", "0.75,0.4", "camp", "pike:10 xbow:8 elephant:3").Pass(600).
			Obj("food", "원정 식량 1800 확보", "gather", "0", "1800").
			Obj("road", "산길 병영 파괴", "destroy", "산길 습격대", "barracks").Then("food").
			Obj("arrive", "에카톳사롯을 북쪽 집결지로 호위", "escort", "에카톳사롯", "북쪽 집결지").Then("road").
			On("arrive", Say("기록관", "1605년, 나레수안은 원정 중 세상을 떠났다. 에카톳사롯이 왕위를 이었다. 전쟁을 지속할 것인지도 남겨진 사람들의 결정이었다.")).
			Tip("영웅은 에카톳사롯입니다. 군량과 퇴로를 확보하며 북쪽으로 이동하세요."),
	}
	return c
}
