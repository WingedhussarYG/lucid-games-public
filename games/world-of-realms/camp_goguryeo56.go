package main

func goguryeo56() Camp {
	c := Camp{Cont: ancientCont, Name: "고구려의 마지막 불꽃", Civ: "goguryeo", Era: "598–668", Desc: "요동의 성벽과 살수의 퇴로에서 안시성, 사수, 평양성까지 이어지는 수·당과의 전쟁."}
	s := plan56("GK01", "tarno_confluence", "C", "고구려 원정대장")
	join56(s, "one", "북쪽 낙오 부대", "goguryeo", "0.34,0.2", "swordfoot:6")
	join56(s, "two", "중앙 낙오 부대", "goguryeo", "0.48,0.5", "bowman:6")
	join56(s, "three", "동쪽 낙오 부대", "goguryeo", "0.74,0.74", "hoplite:6")
	s.Enemy("수 추격대", "zhongyuan", "0.75,0.2", "camp", "cav:10 bowman:10").Static().Token56("요서 군량 수레 1", "tradecart", "0.2,0.45").Token56("요서 군량 수레 2", "tradecart", "0.23,0.45").
		Obj("escape", "대장과 전투 병력 16기를 동쪽 귀환지로 이동", "extract", "고구려 원정대장", "0.85,0.8", "16", "14").Then("one", "two", "three").
		Obj("cargo", "군량 수레 두 대를 동쪽 귀환지로 이동", "deliver56", "0.85,0.8", "14", "요서 군량 수레 1", "요서 군량 수레 2").Then("one", "two", "three").
		Tip("낙오 부대와 합류할 때마다 병력과 자원을 얻습니다. 창병으로 기병의 추격을 막고 주민을 수레 곁에 두세요.")
	waves56(s, "수 추격대", "cav:3 bowman:3", "0.62,0.24", 4)
	c.Ms = append(c.Ms, s)
	s = plan56("GK02", "belnia_shelf", "B", "요동성주")
	join56(s, "grain1", "서쪽 곡물 창고", "goguryeo", "0.33,0.24", "villager:4 hoplite:4")
	join56(s, "grain2", "남쪽 곡물 창고", "goguryeo", "0.35,0.77", "villager:4 bowman:4")
	camp56(s, "siege1", "북쪽 수군 공성 진지", "zhongyuan", "0.7,0.22", "swordfoot:8 catapult:2")
	s.Objs[len(s.Objs)-1].Optional = true
	camp56(s, "siege2", "중앙 수군 공성 진지", "zhongyuan", "0.8,0.48", "hoplite:8 catapult:2")
	s.Objs[len(s.Objs)-1].Optional = true
	camp56(s, "siege3", "남쪽 수군 공성 진지", "zhongyuan", "0.7,0.79", "bowman:8 catapult:2")
	s.Objs[len(s.Objs)-1].Optional = true
	s.Obj("break", "세 공성 진지 중 두 곳 무력화", "choice56", "2", "siege1", "siege2", "siege3").Then("grain1", "grain2").Obj("hold", "요동성주를 8분간 보호", "defend", "요동성주", "480").
		At(1, WallLine("me", "0.3,0.34", "0.3,0.63", true)).Tip("성벽 뒤에서 버티면서 두 곡물 창고를 인수하세요. 적 공성 진지는 세 곳 중 두 곳만 제거해도 됩니다.")
	for _, f := range []string{"북쪽 수군 공성 진지", "중앙 수군 공성 진지", "남쪽 수군 공성 진지"} {
		s.Every(240, 150, 4, Wave(f, "swordfoot:3 catapult:1", "0.64,0.48"))
	}
	c.Ms = append(c.Ms, s)
	s = plan56("GK03", "levas_bay", "D", "고건무")
	s.Enemy("내호아 상륙군", "zhongyuan", "0.7,0.42", "camp", "swordfoot:20 bowman:14").Static().Enemy("수 해상 보급항", "zhongyuan", "0.8,0.55", "docks", "trireme:8 hoplite:6").Static().
		Token56("평양 피란 수레", "tradecart", "0.42,0.46").Obj("evac", "피란 수레를 서쪽 성안으로 이동", "deliver56", "0.18,0.48", "14", "평양 피란 수레").
		Obj("lure", "고건무를 외곽 유인 지점으로 이동", "escort", "고건무", "0.55,0.48", "9").Then("evac").
		Obj("ambush", "유인 뒤 서쪽 매복 지점에 병력 20기 집결", "extract", "고건무", "0.35,0.42", "20", "14").Then("lure").
		Obj("supply", "수 해상 보급항 파괴", "destroy", "수 해상 보급항", "dock").Then("ambush").Obj("army", "상륙군 군사 시설 파괴", "destroy", "내호아 상륙군", "barracks").Then("ambush").
		On("lure", Attack("내호아 상륙군")).On("ambush", Reinforce("swordfoot:12 hoplite:12 bowman:8", "0.34,0.4")).On("supply", CutSupply("내호아 상륙군"), CutSupply("수 해상 보급항")).
		Tip("주민과 수레부터 성안으로 옮기세요. 유인 지점에 다녀온 뒤 매복 지점으로 돌아오면 추가 병력이 합류합니다.")
	waves56(s, "수 해상 보급항", "trireme:2", "0.85,0.78", 4)
	c.Ms = append(c.Ms, s)
	s = plan56("GK04", "tarno_confluence", "A", "을지문덕")
	post56(s, "grain1", "수군 전방 군량소", "zhongyuan", "0.65,0.2")
	post56(s, "grain2", "수군 후방 군량소", "zhongyuan", "0.75,0.78")
	s.Enemy("살수 원정군", "zhongyuan", "0.8,0.49", "camp", "swordfoot:20 bowman:16 cav:10").Static().
		Obj("lure", "을지문덕으로 강 건너 유인 지점 정찰", "escort", "을지문덕", "0.65,0.52", "8").Then("grain1", "grain2").
		Obj("cross", "을지문덕과 병력 20기를 서쪽 강안으로 복귀", "extract", "을지문덕", "0.38,0.52", "20", "12").Then("lure").
		Obj("strike", "살수 원정군 지휘 진지 파괴", "destroy", "살수 원정군", "barracks,siege").Then("cross").
		On("grain1", CutSupply("살수 원정군")).On("lure", Attack("살수 원정군")).On("cross", Reinforce("cav:10 hoplite:12 catapult:3", "0.35,0.24")).
		Tip("군량소를 차단한 뒤 여울에서 유인과 반격을 수행하세요. 북쪽·중앙·남쪽 여울을 이용해 기병으로 측면을 노릴 수 있습니다.")
	c.Ms = append(c.Ms, s)
	s = plan56("GK05", "belnia_shelf", "B", "요동성주")
	s.Enemy("수 요동 진영", "zhongyuan", "0.8,0.48", "camp", "swordfoot:14 bowman:12 catapult:3").Static().
		Obj("hold", "요동성주를 5분간 보호", "defend", "요동성주", "300").Obj("scout1", "북쪽 철수로 확인", "escort", "any", "0.66,0.24", "10").Then("hold").Obj("scout2", "남쪽 철수로 확인", "escort", "any", "0.7,0.75", "10").Then("hold").
		Token56("수군이 남긴 물자 1", "tradecart", "0.68,0.25").Token56("수군이 남긴 물자 2", "tradecart", "0.7,0.75").
		Obj("supplies", "두 물자 수레를 요동 본진에 회수", "deliver56", "0.18,0.48", "15", "수군이 남긴 물자 1", "수군이 남긴 물자 2").Then("scout1", "scout2").
		At(300, CutSupply("수 요동 진영"), Act56("retreat56", "수 요동 진영", "0.95,0.48"), Say("정찰병", "수의 후방에서 반란이 일어났다는 소식입니다. 적이 포위를 풀고 있습니다.")).
		Every(120, 120, 2, Wave("수 요동 진영", "swordfoot:6 bowman:6 catapult:1", "0.75,0.48")).Tip("두 차례 공격을 버티면 적이 철수합니다. 정찰로 움직임을 확인하고 주민을 동행시켜 버려진 물자 수레를 회수하세요.")
	c.Ms = append(c.Ms, s)
	s = plan56("GK06", "levas_bay", "D", "고구려 수비대장")
	s.Enemy("비사성 상륙군", "zhongyuan", "0.76,0.45", "camp", "swordfoot:14 bowman:12").Static().Enemy("수 외교 사절단", "zhongyuan", "0.78,0.2", "none", "hoplite:8").Static().
		Token56("협상 사절", "villager", "0.2,0.44").Token56("곡사정의 호송 수레", "tradecart", "0.22,0.44").
		Obj("hold", "해안 방어선을 5분간 유지", "defend", "고구려 수비대장", "300").Obj("road", "상륙군 공성 시설 파괴", "destroy", "비사성 상륙군", "siege").
		Obj("envoy", "사절과 곡사정 호송 수레를 교섭지로 이동", "deliver56", "0.75,0.21", "12", "협상 사절", "곡사정의 호송 수레").Then("hold", "road").
		On("road", CutSupply("비사성 상륙군"), MakeAlly("수 외교 사절단"), Reveal("0.75,0.21")).Tip("해안 방어를 유지하고 공성 시설을 제거하면 교섭로가 열립니다. 사절과 호송 수레를 함께 이동시켜 전쟁을 끝내세요.")
	waves56(s, "비사성 상륙군", "swordfoot:4 bowman:4", "0.72,0.5", 3)
	c.Ms = append(c.Ms, s)
	s = plan56("GK07", "belnia_shelf", "E", "고구려 수비대장")
	join56(s, "one", "주필산 북쪽 잔군", "goguryeo", "0.35,0.2", "swordfoot:8")
	join56(s, "two", "주필산 남쪽 잔군", "goguryeo", "0.38,0.77", "hoplite:8")
	join56(s, "three", "안시 길목 잔군", "goguryeo", "0.68,0.49", "bowman:8")
	s.Enemy("당 추격 기병", "zhongyuan", "0.8,0.2", "camp", "cav:12 harcher:8").Static().Token56("부상자 수레 1", "tradecart", "0.2,0.46").Token56("부상자 수레 2", "tradecart", "0.22,0.46").
		Obj("escape", "대장과 전투 병력 20기를 안시 집결지로 이동", "extract", "고구려 수비대장", "0.85,0.8", "20", "14").Then("one", "two", "three").
		Obj("wounded", "부상자 수레 두 대를 안시 집결지로 이동", "deliver56", "0.85,0.8", "14", "부상자 수레 1", "부상자 수레 2").Then("one", "two", "three").
		Tip("이 전투는 주필산 패전 이후의 구출전입니다. 잔군을 모두 모으고 부상자를 보호하며 동남쪽 안시 집결지로 돌아가세요.")
	waves56(s, "당 추격 기병", "cav:4 harcher:3", "0.75,0.25", 4)
	c.Ms = append(c.Ms, s)
	s = plan56("GK08", "belnia_shelf", "B", "안시성주")
	s.Enemy("당 공성 진지", "zhongyuan", "0.75,0.25", "camp", "swordfoot:12 bowman:12 catapult:4").Static().Enemy("토산 수비대", "zhongyuan", "0.65,0.65", "outpost", "swordfoot:12 bowman:8").Static().
		Obj("hold", "안시성주를 6분간 보호", "defend", "안시성주", "360").Obj("mound", "무너진 토산의 적 탑 파괴", "destroy", "토산 수비대", "tower").Then("hold").
		Obj("secure", "토산을 병력 8기 이상으로 120초간 확보", "hold56", "0.65,0.65", "120", "13", "8").Then("mound").
		At(1, WallLine("me", "0.32,0.3", "0.32,0.63", true)).On("hold", Say("안시성주", "토산 한쪽이 무너졌다. 성문을 열어라. 적이 수습하기 전에 올라간다!"), Reinforce("swordfoot:12 bowman:8", "0.32,0.52")).
		On("mound", CutSupply("당 공성 진지"), Wave("당 공성 진지", "swordfoot:10 bowman:8", "0.76,0.55")).Tip("성벽을 수리하며 첫 공세를 버틴 뒤 토산을 점거하세요. 적 병력이 점거 지점 안에 들어오면 확보 시간이 다시 시작됩니다.")
	s.Every(180, 120, 3, Wave("당 공성 진지", "swordfoot:5 catapult:1", "0.7,0.27"))
	c.Ms = append(c.Ms, s)
	s = plan56("GK09", "levas_bay", "D", "고구려 수비대장")
	post56(s, "beacon1", "서쪽 봉수 점령군", "zhongyuan", "0.4,0.28")
	post56(s, "beacon2", "동쪽 봉수 점령군", "zhongyuan", "0.72,0.25")
	s.Enemy("당 해안 습격대", "zhongyuan", "0.82,0.53", "docks", "trireme:8 swordfoot:8").Static().
		Token56("해안 보급 수레 1", "tradecart", "0.42,0.3").Token56("해안 보급 수레 2", "tradecart", "0.72,0.28").
		Obj("supply", "두 해안 보급 수레를 본진으로 운반", "deliver56", "0.18,0.5", "14", "해안 보급 수레 1", "해안 보급 수레 2").Then("beacon1", "beacon2").Obj("hold", "세 차례 습격이 끝날 때까지 지휘관 보호", "defend", "고구려 수비대장", "540").
		On("beacon1", Build("me", "tower", "0.4,0.28"), Gift(300, 300, 200, 0)).On("beacon2", Build("me", "tower", "0.72,0.25"), Reinforce("trireme:4", "0.65,0.76")).
		Every(180, 150, 3, Wave("당 해안 습격대", "swordfoot:7 bowman:5", "0.7,0.55"), Wave("당 해안 습격대", "trireme:2", "0.8,0.78")).
		Tip("봉수 점령군을 격파하면 아군 탑과 지원군을 확보합니다. 세 차례 상륙을 방어하면서 육로로 보급 수레를 본진에 옮기세요.")
	c.Ms = append(c.Ms, s)
	s = plan56("GK10", "tarno_confluence", "B", "연개소문")
	post56(s, "north", "사수 북쪽 연결 진지", "zhongyuan", "0.7,0.24")
	post56(s, "south", "사수 남쪽 연결 진지", "zhongyuan", "0.65,0.77")
	s.Enemy("방효태의 진영", "zhongyuan", "0.81,0.48", "camp", "swordfoot:16 bowman:14 cav:8").Static().Lead("방효태", "cav").
		Obj("encircle", "방효태의 군사 진지 파괴", "destroy", "방효태의 진영", "barracks,siege").Then("north", "south").Obj("commander", "방효태 격파", "kill", "방효태").Then("north", "south").
		On("north", CutSupply("방효태의 진영")).On("south", Reinforce("catapult:3 cav:8", "0.54,0.76")).Tip("강 북쪽과 남쪽의 연결 진지를 끊으면 포위 공격을 시작할 수 있습니다. 보급 차단 후 공성 병력을 집중하세요.")
	waves56(s, "방효태의 진영", "swordfoot:4 cav:3", "0.73,0.5", 4)
	c.Ms = append(c.Ms, s)
	s = plan56("GK11", "belnia_shelf", "E", "고구려 수비대장")
	s.Enemy("당 선봉대", "zhongyuan", "0.7,0.24", "camp", "cav:12 bowman:10").Static().Enemy("남쪽 차단군", "zhongyuan", "0.75,0.76", "outpost", "hoplite:8 bowman:10").Static().
		Token56("신성 피란 수레", "tradecart", "0.22,0.46").Token56("신성 군량 수레", "tradecart", "0.25,0.46").
		Obj("first", "서쪽 고개를 병력 6기로 45초간 확보", "hold56", "0.35,0.24", "45", "12", "6").Obj("second", "중앙 고개를 병력 6기로 45초간 확보", "hold56", "0.5,0.52", "45", "12", "6").Then("first").
		Obj("road", "남쪽 차단군의 탑 파괴", "destroy", "남쪽 차단군", "tower").Then("second").Obj("cargo", "두 수레를 남쪽 귀환지로 이동", "deliver56", "0.85,0.85", "14", "신성 피란 수레", "신성 군량 수레").Then("road").
		Obj("troops", "대장과 전투 병력 20기를 남쪽으로 철수", "extract", "고구려 수비대장", "0.85,0.85", "20", "14").Then("road").
		On("first", Reinforce("hoplite:8 bowman:8", "0.35,0.28")).On("second", Attack("당 선봉대")).Tip("고개마다 후위 부대를 남겨 시간을 벌고 수레를 먼저 움직이세요. 남쪽 차단군을 제거한 뒤 주력도 함께 철수해야 합니다.")
	c.Ms = append(c.Ms, s)
	c.Ms = append(c.Ms, pyongyang56())
	return c
}

func pyongyang56() *Scn {
	s := plan56("GK12", "tarno_confluence", "A", "김인문").Civ("silla")
	s.Ally("이세적의 당군", "zhongyuan", "0.35,0.2", "camp", "swordfoot:12 hoplite:10 bowman:10 catapult:3").Static().
		Enemy("평양 외곽 보급 진지", "goguryeo", "0.6,0.78", "outpost", "hoplite:8 bowman:8").Static().
		Enemy("평양성", "goguryeo", "0.79,0.42", "city", "swordfoot:16 bowman:18 cav:8").Walls(2).Static().Lead("연남건", "cav").
		Token56("연합군 군량 수레", "tradecart", "0.22,0.46").Obj("ford", "중앙 나루를 병력 6기로 45초간 확보", "hold56", "0.5,0.52", "45", "12", "6").
		Obj("supply", "군량 수레를 동쪽 교두보로 운반", "deliver56", "0.64,0.53", "12", "연합군 군량 수레").Then("ford").
		Obj("contact", "김인문을 남문 연락 지점으로 이동", "escort", "김인문", "0.77,0.63", "10").Then("supply").
		Obj("citadel", "평양성의 지휘 요새 파괴", "destroy", "평양성", "castle").Then("contact").Obj("capture", "연남건을 생포", "capture56", "연남건").Then("citadel").
		Opt("camp", "평양 외곽 보급 진지 파괴", "destroy", "평양 외곽 보급 진지", "tower").On("camp", CutSupply("평양성"), Gift(500, 500, 300, 0)).
		On("supply", alliedAttack56("이세적의 당군", "평양성"), Reinforce("catapult:3 hoplite:10", "0.61,0.53"), Gift(400, 400, 300, 0)).
		On("contact", Act56("open56", "평양성"), Say("연락병", "성문을 열었다. 안쪽 지휘소로 진격하라.")).
		Tip("이 종장은 신라 김인문군을 지휘합니다. 보급 수레가 교두보에 도착하면 당군이 실제로 평양성으로 진격합니다.", "남문 연락 지점에 도착하면 성문 지휘권을 얻습니다. 연남건은 전투에서 제압하면 생포되며 처형하지 않습니다.")
	waves56(s, "평양성", "swordfoot:5 bowman:5", "0.73,0.45", 4)
	return s
}

func baekgang56() *Scn {
	s := S("백강 전투", "663", "levas_bay", "사비성이 함락된 뒤에도 백제의 부흥군은 싸움을 이어 갔다. 주류성의 부여풍은 왜의 지원을 기다린다. 문무왕은 육로로, 유인궤의 함대는 군량선을 이끌고 강어귀로 다가간다.", "강둑의 적진을 무너뜨리고 하역장을 확보하라. 당 함대와 함께 왜의 구원 함대를 차단하고 주류성의 군사 지휘소를 압박해야 한다.").Code("BG01").Sz(192).Age(3).Me("both", "villager:19 swordfoot:10 hoplite:10 bowman:10 cav:6 trireme:6 transport:2 fishing:4 catapult:3", "0.17,0.5").Hero("문무왕", "cav").Res(1200, 1400, 800, 500)
	s.Profile56 = "D"
	camp56(s, "bank1", "백제 서쪽 강안 군영", "baekje", "0.4,0.3", "swordfoot:8 bowman:8")
	camp56(s, "bank2", "백제 동쪽 강안 군영", "baekje", "0.67,0.29", "hoplite:8 bowman:8")
	s.Ally("유인궤의 함대", "zhongyuan", "0.32,0.56", "docks", "trireme:8 cattrireme:2").Static().
		Enemy("왜 서쪽 해상 집결지", "nihon", "0.62,0.56", "docks", "trireme:6 bowman:4").Static().Enemy("왜 동쪽 해상 집결지", "nihon", "0.87,0.55", "docks", "trireme:6 bowman:4").Static().
		Enemy("주류성", "baekje", "0.83,0.2", "fortress", "swordfoot:12 bowman:14 cav:6").Walls(2).Static().
		Obj("landing", "연합 하역장을 병력 6기로 45초간 확보", "hold56", "0.45,0.55", "45", "12", "6").Then("bank1", "bank2").
		Obj("sea1", "왜 서쪽 집결지의 선착장 파괴", "destroy", "왜 서쪽 해상 집결지", "dock").Then("landing").Obj("sea2", "왜 동쪽 집결지의 선착장 파괴", "destroy", "왜 동쪽 해상 집결지", "dock").Then("landing").
		Obj("surrender", "주류성의 군사 지휘소 파괴", "destroy", "주류성", "castle").Then("sea1", "sea2").
		On("landing", Spawn("유인궤의 함대", "trireme:6 cattrireme:2", "0.32,0.79"), alliedAttack56("유인궤의 함대", "왜 서쪽 해상 집결지"), Reinforce("trireme:6 transport:2", "0.4,0.79"), Gift(600, 800, 500, 200), Say("유인궤", "강안의 길이 열렸다. 우리 함대가 강어귀를 맡겠다. 이 호위선들은 신라군의 상륙을 지원하겠다.")).
		On("sea1", CutSupply("왜 서쪽 해상 집결지"), alliedAttack56("유인궤의 함대", "왜 동쪽 해상 집결지")).
		On("sea2", CutSupply("왜 동쪽 해상 집결지"), Reinforce("catapult:4 hoplite:12", "0.66,0.3"), Say("정찰병", "구원 함대가 물러간다. 부여풍은 배를 타고 전장을 빠져나갔다. 주류성의 지휘소를 압박하라.")).
		Every(360, 180, 4, Wave("왜 서쪽 해상 집결지", "trireme:2", "0.65,0.83"), Wave("왜 동쪽 해상 집결지", "trireme:2", "0.88,0.83")).
		Tip("신라군으로 두 강안 군영을 제거하고 하역장을 확보하세요. 육로의 나루와 수송선 상륙을 모두 이용할 수 있습니다.", "하역장 확보 시 자원·호위선과 실제 공격하는 당 함대가 지원됩니다. 선착장에서 선박을 재생산할 수 있으며, 동맹 함대가 전멸해도 즉시 패배하지 않습니다.", "적 해상 집결지 둘을 파괴해야 주류성 항복 목표를 마칠 수 있습니다. 부여풍을 쫓거나 민가를 모두 파괴할 필요는 없습니다.")
	s.Ending = "백강에서 구원 함대가 패한 뒤 주류성도 항복했다. 그러나 임존성에는 저항하는 군대가 남아 있었다. 신라와 당은 공동 작전에서 승리했지만, 옛 백제 땅을 누가 지배할 것인지는 남은 문제였다."
	return s
}
