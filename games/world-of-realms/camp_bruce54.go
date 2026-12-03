package main

const bruceCampaignName = "로버트 1세(로버트 브루스)"

// 전투의 병력 규모·시간·보급량은 RTS 임무에 맞춘 값이다. 출전은 docs/5.4.0-HISTORY.md.
func robert54() Camp {
	c := Camp{Cont: "유럽", Name: bruceCampaignName, Civ: "gaels", Era: "1306–1328",
		Desc: "메스번의 패주에서 배넉번의 승리와 독립 승인까지. 흩어진 군대를 모으고, 지형과 보급로를 장악해 스코틀랜드 왕국을 세운다."}
	c.Ms = []*Scn{
		S("왕관을 쓴 도망자", "1306", "belnia_shelf",
			"윌리엄 월레스가 처형된 이듬해, 로버트 브루스는 존 코민을 살해하고 스코틀랜드 왕위에 올랐다. 잉글랜드군과 코민 가문의 적대 속에서 새 왕의 군대는 메스번에서 기습을 받아 무너졌다.",
			"흩어진 동료를 찾아 서쪽 산길로 빠져나가라. 왕만 살아남아서는 다시 싸울 수 없다. 전투 병력 8기 이상을 함께 탈출시켜야 한다.").Sz(144).Age(2).
			Me("army", "swordfoot:6 pike:6 archer:4", "0.25,0.72").Hero("로버트 브루스", "knight").Hero2("제임스 더글러스", "swordfoot").Res(200, 100, 100, 0).
			Ally("메스번 생존자", "gaels", "0.46,0.5", "none", "pike:6 xbow:4 monk:1").Static().
			Enemy("잉글랜드 추격대", "england", "0.78,0.72", "none", "knight:5 xbow:4").Static().
			Enemy("산길 차단대", "england", "0.52,0.22", "none", "spear:6 archer:4").Static().
			Obj("rally", "메스번 생존자와 합류", "escort", "로버트 브루스", "메스번 생존자").
			Obj("escape", "브루스와 전투 병력 8기 이상을 서북쪽 산길로 탈출", "extract", "로버트 브루스", "0.15,0.18", "8", "11").Then("rally").
			On("rally", Join("메스번 생존자"), Reveal("0.15,0.18"), Say("제임스 더글러스", "숲길로 돌아가면 기병을 따돌릴 수 있습니다. 부상병부터 이동시키십시오.")).
			At(120, Attack("잉글랜드 추격대")).Every(240, 150, 3, Wave("잉글랜드 추격대", "knight:2 xbow:2", "0.8,0.7")).
			Tip("생존자에게 접근하면 수도사와 병력이 모두 합류합니다. 창병으로 후위를 지키고 수도사로 영웅을 치료하세요.", "탈출 지점에는 왕과 전투 병력 8기가 동시에 있어야 합니다. 추격대를 전멸시킬 필요는 없습니다."),

		S("글렌트룰의 숲", "1307", "belnia_shelf",
			"겨울을 넘긴 브루스가 서남부로 돌아왔다. 글렌트룰의 호수와 숲은 큰 군대의 이점을 지워 줄 수 있었다.",
			"주민들의 지원을 얻고 정찰병을 협곡으로 끌어들여라. 매복대와 함께 추격을 꺾은 뒤 다음 전투에 필요한 군대를 마련하라.").Sz(144).Age(2).
			Me("army", "pike:8 xbow:6 scout:2", "0.18,0.68").Hero("로버트 브루스", "knight").Res(500, 650, 350, 200).
			Ally("글렌트룰 주민", "gaels", "0.27,0.45", "village", "villager:8 pike:4").Static().
			Ally("숲의 매복대", "gaels", "0.48,0.3", "none", "swordfoot:10 pike:8").Static().
			Enemy("협곡 정찰대", "england", "0.74,0.5", "none", "knight:7 archer:6").Static().Lead("정찰대장", "knight").
			Obj("village", "글렌트룰 주민과 접촉", "escort", "로버트 브루스", "글렌트룰 주민").
			Obj("bait", "브루스로 협곡 정찰대에 접근", "escort", "로버트 브루스", "협곡 정찰대", "16").Then("village").
			Obj("ambush", "브루스를 숲의 매복대로 귀환", "escort", "로버트 브루스", "숲의 매복대", "10").Then("bait").
			Obj("captain", "정찰대장 격파", "kill", "정찰대장").Then("ambush").
			Obj("muster", "전투 병력 28기 확보", "army", "28").Then("captain").
			On("village", Join("글렌트룰 주민"), Gift(500, 500, 300, 100)).On("bait", Attack("협곡 정찰대")).
			On("ambush", Join("숲의 매복대"), Say("로버트 브루스", "좁은 길에서 맞서라. 추격에 나서기 전에 대열부터 갖춰라.")).
			Tip("주민과 중심 회당을 인수한 즉시 일꾼을 자원에 배치하고 병영을 지으세요.", "왕이 정찰대를 유인하는 동안 본대는 매복 지점에 대기합니다. 전투 후 손실은 마을에서 보충할 수 있습니다."),

		S("라우든힐의 길목", "1307", "belnia_shelf",
			"1307년 5월, 브루스는 라우든힐 부근에서 잉글랜드 기병을 기다렸다. 길 양옆의 습지와 파 놓은 도랑이 기병의 전개 공간을 좁혔다.",
			"창병과 방어 시설을 준비하라. 길목을 버티고 적의 전진 진지를 무너뜨리면 서남부에서 반격할 기반을 얻는다.").Sz(160).Age(2).
			Me("both", "villager:8 pike:12 xbow:6", "0.23,0.5").Hero("로버트 브루스", "knight").Res(900, 1000, 550, 500).
			Enemy("라우든힐 원정군", "england", "0.77,0.5", "camp", "knight:10 xbow:6").Static().
			Obj("pikes", "긴창병 18기 확보", "units", "pike", "18").
			Obj("tower", "망루 2개 건설", "build", "tower", "2").
			Obj("hold", "준비를 마친 뒤 브루스를 6분간 보호", "defend", "로버트 브루스", "360").Then("pikes", "tower").
			Obj("camp", "적 전진 진지의 병영 파괴", "destroy", "라우든힐 원정군", "barracks").Then("hold").
			At(240, Attack("라우든힐 원정군")).Every(300, 120, 5, Wave("라우든힐 원정군", "knight:5 xbow:3", "0.75,0.5")).
			On("hold", Reinforce("ram:2 swordfoot:6", "0.25,0.53"), CutSupply("라우든힐 원정군")).
			Tip("습지 사이의 중앙 통로가 좁습니다. 창병을 앞에, 쇠뇌병과 탑을 뒤에 배치하세요.", "공세는 4분 뒤 시작됩니다. 방어를 마치면 충차가 도착하므로 살아남은 병력을 모아 반격하세요."),

		S("왕국 안의 적", "1308", "belnia_shelf",
			"왕위는 잉글랜드군을 몰아내는 것만으로 굳어지지 않았다. 브루스는 북부에서 코민 가문의 세력과 싸웠고, 바라에서 승리를 거두었다.",
			"서쪽 마을의 지지를 얻어 경제를 재건하라. 동쪽 보급소를 끊으면 적 본대의 증원을 막을 수 있다. 두 군사 거점을 무력화하라.").Sz(176).Age(2).
			Me("both", "villager:8 pike:10 xbow:8 lighthorse:4", "0.18,0.65").Hero("로버트 브루스", "knight").Hero2("에드워드 브루스", "knight").Res(800, 1000, 650, 300).
			Neutral("북부 농촌", "gaels", "0.27,0.25", "village", "villager:8 pike:4").Static().
			Enemy("코민 군사 거점", "gaels", "0.73,0.27", "camp", "swordfoot:12 pike:8 xbow:8").Pass(720).
			Enemy("동쪽 보급소", "england", "0.77,0.72", "outpost", "knight:5 xbow:5").Static().
			Obj("support", "북부 농촌과 접촉", "escort", "로버트 브루스", "북부 농촌").
			Obj("supplies", "동쪽 보급소의 탑 파괴", "destroy", "동쪽 보급소", "tower").
			Obj("army", "코민 군사 거점의 병영과 기마 훈련장 파괴", "destroy", "코민 군사 거점", "barracks,stable").Then("support").
			On("support", Join("북부 농촌"), Gift(600, 500, 300, 200)).On("supplies", CutSupply("코민 군사 거점"), Reinforce("ram:3", "0.3,0.6")).
			Every(480, 180, 5, Wave("코민 군사 거점", "swordfoot:5 xbow:4", "0.7,0.35")).
			Tip("두 전선을 동시에 공격하기보다 마을을 인수해 일꾼과 생산 시설부터 늘리세요.", "동쪽 탑들을 파괴하면 증원이 끊기고 충차를 받습니다. 주민과 경작지를 파괴할 필요는 없습니다."),

		S("성벽을 넘는 밤", "1314", "belnia_shelf",
			"토머스 랜돌프는 소수의 병사와 함께 에든버러 성의 가파른 북쪽 비탈을 올랐다. 견고한 성문보다 경계가 느슨한 접근로가 승부를 갈랐다.",
			"랜돌프를 북쪽 바위 길로 이동시켜 내부 협력자와 접촉하라. 합류한 공성 부대로 성을 무너뜨린 뒤 병력을 철수시켜라.").Sz(160).Age(2).
			Me("army", "swordfoot:12 pike:4 monk:1", "0.18,0.7").Hero("토머스 랜돌프", "swordfoot").Res(150, 150, 100, 0).
			Ally("성 안의 협력자", "gaels", "0.72,0.25", "none", "swordfoot:8 pike:6").Static().
			Enemy("에든버러 수비대", "england", "0.72,0.57", "fortress", "swordfoot:8 xbow:8").Static().
			Obj("climb", "랜돌프로 북쪽 바위 길의 정찰 지점 도달", "escort", "토머스 랜돌프", "0.48,0.15", "6").
			Obj("inside", "성 안의 협력자와 접촉", "escort", "토머스 랜돌프", "성 안의 협력자", "9").Then("climb").
			Obj("slight", "에든버러 성 파괴", "destroy", "에든버러 수비대", "castle").Then("inside").
			Obj("withdraw", "랜돌프와 전투 병력 8기 이상을 서쪽 집결지로 철수", "extract", "토머스 랜돌프", "0.18,0.7", "8", "12").Then("slight").
			At(1, Reveal("0.48,0.15")).On("inside", Join("성 안의 협력자"), Reinforce("ram:4 swordfoot:6", "0.7,0.27"), CutSupply("에든버러 수비대")).
			On("slight", Say("토머스 랜돌프", "성을 적의 발판으로 남겨 두지 마라. 철거를 마쳤으면 서쪽으로 철수한다.")).
			Tip("정면의 성과 탑을 피하고 북쪽 정찰 지점을 먼저 통과하세요. 랜돌프가 살아 있어야 합니다.", "합류 뒤에는 충차를 보병으로 보호하세요. 성을 무너뜨린 다음에도 병력 8기와 영웅을 집결지로 데려와야 합니다."),

		S("배넉번의 이틀", "1314", "tarno_confluence",
			"6월 23일, 에드워드 2세의 군대가 스털링을 구원하러 왔다. 브루스의 보병은 숲과 하천에 의지해 접근로를 막았다. 다음 날에는 방어에서 전진으로 전환해야 했다.",
			"랜돌프의 부대와 합류하고 첫날의 공세를 버텨라. 보병 대열을 확보한 뒤 잉글랜드 지휘 진지를 공격하라.").Sz(176).Age(2).
			Me("both", "villager:8 pike:22 xbow:10 lighthorse:4", "0.23,0.4").Hero("로버트 브루스", "knight").Hero2("에드워드 브루스", "knight").Res(1300, 1100, 800, 400).
			Ally("랜돌프의 실트론", "gaels", "0.42,0.23", "none", "pike:14 swordfoot:6").Static().
			Enemy("잉글랜드 본진", "england", "0.77,0.55", "camp", "knight:16 xbow:14 pike:6").Static().
			Enemy("잉글랜드 궁수대", "england", "0.7,0.8", "outpost", "xbow:12 spear:6").Static().
			Obj("join", "랜돌프의 실트론과 합류", "escort", "로버트 브루스", "랜돌프의 실트론").
			Obj("dayone", "브루스를 7분간 보호", "defend", "로버트 브루스", "420").Then("join").
			Obj("formation", "긴창병 24기 확보", "units", "pike", "24").Then("dayone").
			Obj("advance", "잉글랜드 본진의 병영과 기마 훈련장 파괴", "destroy", "잉글랜드 본진", "barracks,stable").Then("formation").
			Opt("archers", "궁수대의 탑 파괴", "destroy", "잉글랜드 궁수대", "tower").
			On("join", Join("랜돌프의 실트론"), Reinforce("hero_randolph:1", "0.4,0.25")).
			At(240, Attack("잉글랜드 본진")).Every(300, 120, 4, Wave("잉글랜드 본진", "knight:5 xbow:4", "0.75,0.57")).
			On("archers", CutSupply("잉글랜드 궁수대"), Gift(400, 300, 300, 0)).Every(360, 180, 4, Wave("잉글랜드 궁수대", "xbow:5", "0.68,0.76")).
			On("dayone", CutSupply("잉글랜드 본진"), Reinforce("ram:3 pike:8 lighthorse:5", "0.24,0.36"), Say("로버트 브루스", "대열을 유지하며 전진하라. 기병은 옆으로 돌아 궁수들을 몰아내라.")).
			Tip("창병을 좁은 접근로에 세우고 궁수를 후방에 두세요. 본진의 일꾼으로 식량과 목재를 계속 확보합니다.", "첫날을 버티면 충차와 지원군이 도착합니다. 궁수 진지를 우회 공격하면 마지막 반격이 쉬워집니다."),

		S("베릭을 지켜라", "1319", "levas_bay",
			"1318년 스코틀랜드군이 되찾은 베릭은 이듬해 잉글랜드군의 포위를 받았다. 월터 스튜어트와 수비대는 성벽을 지키면서 적의 공성 장비에 맞섰다.",
			"도시 지휘권을 인수하고 중심 회당을 방어하라. 적 공성 진지를 파괴하면 후속 공세가 약해진다. 남쪽 선착장을 지키면 해상 보급을 받을 수 있다.").Sz(176).Age(2).
			Me("army", "pike:10 xbow:10 lighthorse:4", "0.18,0.28").Hero("월터 스튜어트", "knight").Res(900, 1100, 700, 600).
			Ally("베릭 향토병", "gaels", "0.35,0.45", "city", "villager:12 pike:10 xbow:8").Walls(2).Static().
			Ally("베릭 보급항", "gaels", "0.32,0.77", "docks", "villager:4 galley:3 fishing:2").Static().
			Enemy("잉글랜드 공성 진지", "england", "0.76,0.38", "camp", "ram:4 knight:8 xbow:10").Static().
			Enemy("잉글랜드 봉쇄대", "england", "0.75,0.78", "docks", "galley:5 spear:6").Static().
			Obj("city", "베릭 향토병과 합류", "escort", "월터 스튜어트", "베릭 향토병").
			Obj("hold", "베릭 중심 회당을 12분간 방어", "defend", "베릭 향토병 중심 회당", "720").Then("city").
			Obj("engines", "잉글랜드 공성 공방 파괴", "destroy", "잉글랜드 공성 진지", "siege").Then("city").
			Opt("harbor", "베릭 보급항과 접촉", "escort", "월터 스튜어트", "베릭 보급항").
			On("city", Join("베릭 향토병"), Gift(800, 800, 500, 400)).
			On("harbor", Join("베릭 보급항"), Gift(600, 500, 400, 0), Reinforce("ram:2", "0.35,0.68")).
			On("engines", CutSupply("잉글랜드 공성 진지")).Every(300, 150, 6, Wave("잉글랜드 공성 진지", "ram:2 xbow:5 knight:3", "0.72,0.4")).
			At(480, Attack("잉글랜드 봉쇄대")).
			Tip("도시에 도착하면 건물과 일꾼 전체를 지휘합니다. 성문 뒤에서 충차를 먼저 격파하고 일꾼으로 회관과 방어 시설을 수리하세요.", "남쪽 항구를 확보하면 자원과 충차를 받습니다. 방어 시간만 버텨서는 끝나지 않으며 적 공성 공방도 파괴해야 합니다."),

		S("바이랜드의 고지", "1322", "belnia_shelf",
			"배넉번 이후에도 전쟁은 계속되었다. 1322년 잉글랜드의 재침공이 물러가자 브루스는 국경을 넘어 추격했고, 바이랜드 부근에서 고지를 점거한 적과 맞섰다.",
			"정면의 고지와 북쪽 우회로를 정찰하라. 우회 병력을 확보해 수비대를 흔들고 보급 진지를 차단한 뒤 주둔지를 격파하라.").Sz(176).Age(2).
			Me("both", "villager:6 swordfoot:12 pike:12 xbow:8 lighthorse:4", "0.18,0.62").Hero("로버트 브루스", "knight").Hero2("제임스 더글러스", "swordfoot").Res(1000, 1000, 800, 300).
			Ally("북쪽 우회 부대", "gaels", "0.5,0.18", "none", "swordfoot:14 pike:8 ram:2").Static().
			Enemy("바이랜드 고지 수비대", "england", "0.72,0.45", "camp", "swordfoot:12 xbow:14 knight:8").Static().
			Enemy("고지 보급 진지", "england", "0.78,0.78", "outpost", "xbow:6 pike:6").Static().
			Obj("flank", "북쪽 우회 부대와 합류", "escort", "로버트 브루스", "북쪽 우회 부대").
			Obj("supply", "고지 보급 진지의 탑 파괴", "destroy", "고지 보급 진지", "tower").
			Obj("ridge", "고지 수비대의 병영과 기마 훈련장 파괴", "destroy", "바이랜드 고지 수비대", "barracks,stable").Then("flank").
			On("flank", Join("북쪽 우회 부대"), Attack("바이랜드 고지 수비대"), Say("제임스 더글러스", "적이 돌아섰다. 정면 부대도 지금 올라가라!")).
			On("supply", CutSupply("바이랜드 고지 수비대"), Gift(400, 300, 300, 0)).Every(480, 180, 5, Wave("바이랜드 고지 수비대", "knight:4 xbow:5", "0.7,0.48")).
			Tip("고지의 궁수를 정면으로 공격하면 피해가 큽니다. 북쪽 길로 왕을 보내 지원군과 먼저 합류하세요.", "지원군을 얻으면 적이 진지 밖으로 나옵니다. 양쪽 부대를 함께 움직이고 충차는 보병 뒤에서 접근시킵니다."),

		S("끝나지 않는 추격", "1327–1328", "tarno_confluence",
			"1327년 제임스 더글러스와 토머스 랜돌프의 군대는 위어데일에서 잉글랜드군을 지치게 했다. 스코틀랜드군은 유리한 위치를 고수하고 야습 뒤 추격을 피해 물러났다.",
			"강 건너 보급 거점을 차단하고 야습 지점으로 접근하라. 적 지휘 진지를 기습한 뒤 두 지휘관과 전투 병력 12기 이상을 북쪽 귀환로로 철수시켜라.").Sz(176).Age(2).
			Me("army", "swordfoot:16 pike:14 xbow:8 lighthorse:10 monk:2 ram:3", "0.2,0.25").Hero("제임스 더글러스", "swordfoot").Hero("토머스 랜돌프", "swordfoot").Res(300, 300, 200, 0).
			Enemy("위어데일 보급소", "england", "0.73,0.2", "outpost", "xbow:6 pike:4").Static().
			Enemy("잉글랜드 왕실 진영", "england", "0.73,0.73", "camp", "knight:10 swordfoot:10 xbow:10").Static().
			Obj("supply", "위어데일 보급소의 탑 파괴", "destroy", "위어데일 보급소", "tower").
			Obj("night", "더글러스를 동쪽 야습 지점으로 이동", "escort", "제임스 더글러스", "0.87,0.48", "8").Then("supply").
			Obj("raid", "왕실 진영의 병영 파괴", "destroy", "잉글랜드 왕실 진영", "barracks").Then("night").
			Obj("douglas", "더글러스와 전투 병력 12기 이상을 북쪽 귀환로로 철수", "extract", "제임스 더글러스", "0.2,0.15", "12", "12").Then("raid").
			Obj("randolph", "랜돌프를 북쪽 귀환로로 철수", "escort", "토머스 랜돌프", "0.2,0.15", "12").Then("raid").
			On("supply", Reinforce("swordfoot:8 pike:6", "0.57,0.25"), CutSupply("잉글랜드 왕실 진영")).
			On("night", Attack("잉글랜드 왕실 진영")).On("raid", Wave("위어데일 보급소", "knight:6", "0.75,0.6"), Reveal("0.2,0.15")).
			On("randolph", Say("토머스 랜돌프", "국경으로 돌아간다. 적에게 다음 싸움의 시간과 장소를 내주지 마라.")).
			Tip("충차를 보존하며 보급소부터 공격하세요. 야습 지점에 접근하기 전에 창병과 보병을 함께 배치합니다.", "병영을 파괴하면 추격 기병이 출현합니다. 적 왕을 찾을 필요는 없습니다. 두 영웅과 병력을 귀환로로 모으세요."),
	}
	c.Ms[8].Ending = "1328년 에든버러·노샘프턴 조약으로 잉글랜드는 스코틀랜드의 독립과 로버트 1세의 왕위를 승인했다. 이듬해 브루스는 세상을 떠났지만, 패주 속에서 다시 일으킨 왕국은 남았다."
	return c
}
