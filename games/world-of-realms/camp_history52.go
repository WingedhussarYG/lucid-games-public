package main

func baybars52() Camp {
	c := Camp{Cont: "아프리카", Name: "바이바르스", Civ: "caliphate", Era: "1250–1277", Desc: "노예 출신 기병 지휘관에서 맘루크 술탄으로. 기동전·보급 차단·공성을 통해 이집트와 시리아를 지킨다."}
	c.Ms = []*Scn{
		S("만수라의 좁은 길", "1250", "tarno_confluence", "십자군의 전위가 만수라로 들어왔다. 바이바르스는 흩어진 수비대를 모아 길목을 봉쇄한다.", "서쪽 도시와 접촉해 주민·시설을 인수한 뒤 적의 후속 부대가 도착하기 전에 전위대를 격파하라.").Sz(144).Age(2).Me("army", "footman:8 xbow:8 camel:5", "SW").Hero("바이바르스", "knight").Res(600, 700, 400, 250).
			Ally("만수라 수비대", "caliphate", "0.3,0.5", "town", "villager:10 pike:6").Static().
			Enemy("십자군 전위", "francia", "0.65,0.45", "camp", "knight:7 footman:8").Pass(420).Lead("로베르 다르투아", "knight").
			Enemy("후속 보급대", "francia", "0.8,0.2", "outpost", "xbow:5 spear:5").Pass(-1).
			Obj("city", "만수라 수비대와 합류", "escort", "바이바르스", "만수라 수비대").
			Obj("leader", "십자군 전위 지휘관 격파", "kill", "로베르 다르투아").Then("city").
			Opt("supply", "후속 보급대의 탑 파괴", "destroy", "후속 보급대", "tower").
			On("city", Join("만수라 수비대"), Gift(700, 700, 500, 200)).On("supply", CutSupply("십자군 전위")).
			Every(420, 180, 4, Wave("십자군 전위", "knight:3 footman:4", "0.76,0.35")).
			Tip("도시에 들어가면 생산 기반을 통째로 얻습니다. 낙타로 기사를 상대하고 궁수는 창병 뒤에 둡니다.", "후속 보급대의 탑을 먼저 무너뜨리면 전위대에 더 이상 증원이 오지 않습니다."),
		fieldPlan(S("아인잘루트의 유인", "1260", "aruen_plain", "쿠투즈의 군대가 팔레스타인으로 진군했다. 바이바르스의 전위는 몽골군과 먼저 접촉한다.", "동쪽 전위를 유인한 뒤 중앙의 매복 지점으로 귀환하라. 본대는 그때 합류한다."), "바이바르스").Hero2("쿠투즈", "knight").
			Enemy("몽골 전위", "ulus", "0.75,0.32", "camp", "mountedbow:10 lancer:6").Pass(-1).Lead("키트부카", "knight").
			Ally("맘루크 매복대", "caliphate", "0.3,0.35", "none", "camel:10 uu:6").Static().
			Obj("bait", "바이바르스로 몽골 전위 정찰", "escort", "바이바르스", "몽골 전위", "13").
			Obj("back", "매복대로 돌아오기", "escort", "바이바르스", "맘루크 매복대").Then("bait").
			Obj("win", "키트부카 격파", "kill", "키트부카").Then("back").
			On("bait", Attack("몽골 전위")).On("back", Join("맘루크 매복대"), Gift(400, 200, 300, 0)).
			Tip("전위를 만나기 전에 매복대의 위치를 확인하세요. 영웅만 깊이 들어가 오래 싸우지 않습니다.", "몽골군을 끌고 돌아오면 낙타와 맘루크 부대를 직접 지휘할 수 있습니다."),
		fieldPlan(S("해안 요새의 보급", "1265", "levas_bay", "술탄이 된 바이바르스는 십자군의 해안 거점을 공격한다. 성을 두드리기 전에 바닷길과 육상 보급을 분리해야 한다.", "아르수프 항구를 차단하고 공성 부대를 확보한 뒤 요새를 함락하라."), "바이바르스").
			Enemy("아르수프 항구", "comuni", "0.75,0.25", "docks", "galley:5 spear:8").Pass(540).
			Enemy("아르수프 성", "francia", "0.75,0.65", "fortress", "knight:8 xbow:8").Walls(2).Pass(900).
			Obj("siege", "공성 공방 건설", "build", "siege", "1").
			Obj("fort", "아르수프 성 함락", "destroy", "아르수프 성", "castle").Then("siege").
			Opt("harbor", "적 선착장을 파괴해 해상 보급 차단", "destroy", "아르수프 항구", "dock").
			On("siege", Reinforce("ram:3", "0.25,0.68")).On("harbor", CutSupply("아르수프 성"), Gift(300, 400, 400, 0)).
			Every(600, 240, 5, Wave("아르수프 성", "knight:3 xbow:4", "0.75,0.6")).
			Tip("항구에는 지상 병력으로도 접근할 수 있습니다. 선착장을 먼저 부수면 성 수비대의 추가 병력이 끊깁니다.", "충차를 보병으로 호위하고 기병은 적 궁수를 우회 공격하세요."),
		fieldPlan(S("안티오키아의 출구", "1268", "levant", "안티오키아 공국은 맘루크와 몽골 사이에서 생존을 모색했다. 바이바르스의 포위망이 도시를 압박한다.", "외곽 군사 시설을 무력화하고 성을 점령하라. 임무의 전투 대상은 수비군이며 주민 구역은 보호한다."), "바이바르스").
			Enemy("안티오키아 성채", "francia", "0.72,0.35", "fortress", "knight:10 xbow:10").Walls(2).Pass(600).
			Neutral("주민 피난 구역", "eastrome", "0.6,0.72", "village", "villager:8").LocalTruce("안티오키아 성채").Static().
			Obj("outer", "외곽 군사 시설 파괴", "destroy", "안티오키아 성채", "barracks").
			Obj("keep", "성채 점령", "destroy", "안티오키아 성채", "castle").Then("outer").
			Obj("civilians", "피난 구역 보호", "defend", "주민 피난 구역", "99999", "villagers").
			On("outer", CutSupply("안티오키아 성채"), Reinforce("ram:3 stonecart:2", "0.25,0.65")).
			Tip("주민 구역 쪽에는 범위 공격을 사용하지 마세요.", "외곽 막사를 먼저 부수면 공성 지원이 도착합니다. 성만 처음부터 공격하면 병력 손실이 커집니다."),
		fieldPlan(S("크라크의 겹성벽", "1271", "besor_shelf", "구호 기사단의 크라크 데 슈발리에는 겹겹의 방어 시설을 갖췄다. 성벽 한 줄을 넘는 것과 요새 전체를 무너뜨리는 일은 다르다.", "보급 진지를 무력화하고 공성 망루차로 보병을 성벽 너머에 투입하거나 충차로 돌파하라."), "바이바르스").
			Enemy("구호 기사단", "francia", "0.75,0.3", "fortress", "knight:10 xbow:12 pike:8").Walls(2).Pass(-1).
			Enemy("산길 보급소", "francia", "0.72,0.75", "camp", "footman:6 xbow:5").Pass(420).
			Obj("keep", "크라크 성 함락", "destroy", "구호 기사단", "castle").
			Opt("supply", "산길 군사 시설 파괴", "destroy", "산길 보급소", "barracks").
			At(2, Reinforce("assaulttower:2 ram:3", "0.25,0.67")).On("supply", CutSupply("구호 기사단"), Gift(300, 400, 500, 0)).
			Every(480, 240, 5, Wave("구호 기사단", "knight:3 xbow:4", "0.75,0.35")).
			Tip("공성 망루차에는 보병만 10기까지 탑승합니다. 성벽을 오른쪽 클릭해 넘되 성문·성·다른 건물은 넘을 수 없습니다.", "성을 부술 충차는 따로 호위하세요. 성벽 안에 보병을 넣는 것만으로 성이 함락되지는 않습니다."),
		fieldPlan(S("엘비스탄, 돌아갈 길", "1277", "anatolia", "바이바르스는 아나톨리아 원정에서 일한국군과 맞섰다. 전투에서 이겨도 먼 보급선과 돌아갈 길이 남는다.", "적 지휘부를 격파한 뒤 보급을 모아 남쪽 귀환로로 이동하라."), "바이바르스").
			Enemy("일한국 원정군", "ulus", "0.75,0.3", "camp", "mountedbow:14 lancer:10").Pass(480).Lead("일한국 전장 지휘관", "knight").
			Enemy("귀환로 차단군", "osman", "0.7,0.78", "outpost", "xbow:6 knight:4").Pass(-1).
			Obj("battle", "일한국 지휘관 격파", "kill", "일한국 전장 지휘관").
			Obj("food", "귀환 식량 1200 확보", "gather", "0", "1200").Then("battle").
			Obj("return", "바이바르스를 남쪽 귀환로로 이동", "escort", "바이바르스", "0.65,0.88", "9").Then("food").
			Tip("기마궁수를 쫓아 흩어지지 말고 낙타와 투창병을 함께 운용하세요.", "전투가 끝나도 식량과 귀환로가 필요합니다. 식량을 모두 병력 생산에 써 버리지 마세요."),
	}
	return c
}

func goryeo52() Camp {
	c := Camp{Cont: "아시아", Name: "여요전쟁", Civ: "haedong", Era: "1010–1019", Desc: "흥화진의 방어, 피난로의 결단, 보급선 습격과 귀주 결전. 고려의 생존을 지휘한다."}
	c.Ms = []*Scn{
		fieldPlan(S("흥화진의 버팀목", "1010", "korea", "993년 1차 침공 때 서희는 담판으로 고려의 입장을 관철하고 강동 6주 확보의 길을 열었다. 1009년 강조가 목종을 폐위한 뒤 현종이 즉위하자 거란은 이를 구실로 다시 침공했다.", "양규가 지키는 흥화진에 도착해 지휘권을 인수하고 우회하는 거란군의 보급로를 위협하라."), "양규").
			Ally("흥화진", "haedong", "0.4,0.5", "city", "villager:10 pike:8 xbow:8").Walls(2).Static().
			Enemy("거란 선봉", "khitan_liao", "0.72,0.22", "camp", "lancer:8 mountedbow:8").Pass(540).
			Obj("city", "흥화진에 합류", "escort", "양규", "흥화진").
			Obj("hold", "흥화진을 10분간 방어", "defend", "흥화진 중심 회당", "600").Then("city").
			Opt("supply", "거란 군사 시설 파괴", "destroy", "거란 선봉", "barracks").
			On("city", Join("흥화진"), Gift(500, 500, 300, 300)).On("supply", CutSupply("거란 선봉")).
			Every(300, 150, 5, Wave("거란 선봉", "mountedbow:4 lancer:3", "0.72,0.25")).
			Tip("흥화진을 인수한 뒤 성문 안에서 경제를 키우세요. 창병·투창병을 섞어 기병을 막습니다.", "성과 중심 회당을 수리하면서 외곽 보급 진지를 기습하면 뒤의 공세가 줄어듭니다."),
		S("통주에서 남은 사람들", "1010", "tarno_confluence", "강조의 주력은 통주에서 패배했다. 살아남은 병력과 피난민의 길을 열어라.", "흩어진 수비대를 모으고 남쪽 피난로의 거란 초소를 제거하라.").Sz(160).Age(2).Me("army", "pike:10 xbow:8 scout:4", "NW").Hero("양규", "knight").Res(300, 300, 300, 0).
			Ally("통주 생존 부대", "haedong", "0.48,0.4", "none", "pike:10 xbow:8 monk:2").Static().
			Enemy("남쪽 차단 초소", "khitan_liao", "0.68,0.72", "outpost", "lancer:6 mountedbow:6").Pass(-1).
			Enemy("거란 추격대", "khitan_liao", "0.75,0.2", "none", "lancer:10 mountedbow:8").Pass(600).
			Obj("rally", "통주 생존 부대와 합류", "escort", "양규", "통주 생존 부대").
			Obj("road", "남쪽 차단 초소의 탑 파괴", "destroy", "남쪽 차단 초소", "tower").Then("rally").
			Obj("leave", "양규를 남쪽 피난로로 이동", "escort", "양규", "0.65,0.88", "10").Then("road").
			On("rally", Join("통주 생존 부대"), Reinforce("ram:2", "0.48,0.42")).
			Tip("부대를 모은 뒤 피난로를 여는 데 집중하세요.", "10분 뒤 추격대가 움직입니다. 충차를 지키고 궁수는 창병 뒤에서 싸웁니다."),
		S("현종의 남행", "1011", "korea", "거란군이 개경에 접근했다. 현종은 남쪽으로 피난했고, 남은 성과 지방군은 퇴로와 보급을 이어야 했다.", "국왕을 중간 거점과 남쪽 피난처로 호위하라. 모든 적을 섬멸할 필요는 없다.").Sz(168).Age(2).Me("army", "pike:10 xbow:10 knight:4 monk:2", "0.3,0.25").Hero("현종", "knight").Hero2("강감찬", "knight").
			Ally("중간 보급 거점", "haedong", "0.4,0.5", "village", "villager:8 pike:6").Static().
			Ally("남쪽 피난처", "haedong", "0.5,0.83", "town", "pike:8").Static().
			Enemy("거란 추격 부대", "khitan_liao", "0.7,0.28", "camp", "mountedbow:8 lancer:6").Pass(600).
			Obj("rest", "현종을 보급 거점으로 호위", "escort", "현종", "중간 보급 거점").
			Obj("safe", "현종을 남쪽 피난처로 호위", "escort", "현종", "남쪽 피난처").Then("rest").
			On("rest", Join("중간 보급 거점"), Gift(500, 600, 300, 200), Reinforce("pike:6 xbow:4", "0.4,0.5")).
			Tip("현종을 선두에 세우지 말고 기병으로 전방을 먼저 확인하세요. 중간 거점에서 병력을 보충할 수 있습니다.", "거점의 주민으로 생산을 재개하거나 즉시 호위를 이어갈 수 있습니다. 시간과 병력 상태를 비교하세요."),
		fieldPlan(S("귀로를 끊는 양규", "1011", "tarno_confluence", "양규와 김숙흥 등은 물러나는 거란군을 공격하고 포로를 구출했다. 승리는 살아 돌아오는 주민의 수로도 측정된다.", "두 포로 수용 진지의 군사 시설을 파괴해 사람들을 구하고 양규를 집결지로 돌려보내라."), "양규").
			Enemy("동쪽 포로 진지", "khitan_liao", "0.72,0.3", "camp", "lancer:7 xbow:5").Pass(600).
			Enemy("서쪽 포로 진지", "khitan_liao", "0.75,0.75", "camp", "mountedbow:6 pike:5").Pass(900).
			Obj("east", "동쪽 진지의 군사 시설 파괴", "destroy", "동쪽 포로 진지", "barracks").
			Obj("west", "서쪽 진지의 군사 시설 파괴", "destroy", "서쪽 포로 진지", "barracks").
			Obj("home", "양규를 집결지로 귀환", "escort", "양규", "0.2,0.75", "8").Then("east", "west").
			On("east", Reinforce("villager:8 pike:4", "0.3,0.65"), Gift(300, 200, 200, 0)).On("west", Reinforce("villager:8 xbow:4", "0.3,0.65"), Gift(300, 200, 200, 0)).
			Tip("두 진지 중 약한 쪽을 먼저 치면 구출 인원과 자원이 다음 공격을 돕습니다.", "군사 시설만 파괴하면 됩니다. 불필요한 추격을 멈추고 영웅을 집결지로 돌려보내세요."),
		fieldPlan(S("흥화진의 물길", "1018", "tarno_confluence", "소배압의 3차 침공에 강감찬은 흥화진 부근의 물길과 복병을 활용했다. 이후 개경으로 향하는 적의 보급을 계속 압박했다.", "전방 초소를 파괴한 뒤 매복대와 합류하고, 남하하는 적의 보급 진지를 무력화하라."), "강감찬").Hero2("강민첨", "knight").
			Enemy("도하 전위", "khitan_liao", "0.65,0.25", "outpost", "lancer:8 mountedbow:6").Pass(-1).
			Ally("골짜기 복병", "haedong", "0.4,0.4", "none", "pike:14 knight:8").Static().
			Enemy("남하 보급대", "khitan_liao", "0.78,0.72", "camp", "lancer:10 mountedbow:8").Pass(720).
			Obj("ford", "도하 초소 파괴", "destroy", "도하 전위", "tower").
			Obj("ambush", "강감찬으로 복병과 합류", "escort", "강감찬", "골짜기 복병").Then("ford").
			Obj("supply", "남하 보급 시설 파괴", "destroy", "남하 보급대", "barracks").Then("ambush").
			On("ford", Attack("도하 전위")).On("ambush", Join("골짜기 복병")).On("supply", CutSupply("남하 보급대")).
			Tip("적 기병을 좁은 길로 유인하세요. 보급 시설을 파괴하면 목표를 달성하며 모든 적을 쫓을 필요가 없습니다."),
		fieldPlan(S("귀주, 마지막 포위", "1019", "korea", "개경을 함락하지 못한 거란군은 북쪽으로 돌아갔다. 귀주에서 고려군의 본대와 증원군이 퇴로를 막았다.", "적 보급 거점을 파괴하고 강민첨의 증원군과 합류한 뒤 거란 지휘부를 격파하라."), "강감찬").
			Ally("강민첨 증원군", "haedong", "0.35,0.3", "none", "knight:10 pike:12 xbow:8").Static().Lead("강민첨", "knight").
			Enemy("거란 퇴각군", "khitan_liao", "0.75,0.4", "camp", "mountedbow:16 lancer:14").Pass(720).Lead("귀주 거란 지휘관", "knight").
			Obj("cut", "거란 보급 시설 파괴", "destroy", "거란 퇴각군", "siege").
			Obj("join", "증원군과 합류", "escort", "강감찬", "강민첨 증원군").
			Obj("battle", "거란 지휘부 격파", "kill", "귀주 거란 지휘관").Then("cut", "join").
			On("cut", CutSupply("거란 퇴각군")).On("join", Join("강민첨 증원군"), Gift(500, 300, 500, 0)).
			Every(480, 240, 4, Wave("거란 퇴각군", "lancer:4 mountedbow:4", "0.75,0.35")).
			Tip("증원군을 먼저 받으면 병력 우위를 만들 수 있습니다. 보급 진지는 충차로 짧게 공격하세요.", "기병은 후방 궁수를 노리고 창병은 전선을 유지합니다."),
	}
	return c
}
