package main

const ragnarCampaign59 = "라그나르 로드브로크"

// 8장 설계의 군사 규모와 연대를 압축한 독립 시나리오. 사실/전승 구분은 각 장 소개와 연구 노트에 명시한다.
func ragnar59() Camp {
	c := Camp{Cont: "유럽", Name: ragnarCampaign59, Civ: "norse", Era: "9세기 전반–878", Desc: "북해의 전승에서 파리 원정과 대군세, 요르비크와 렙턴을 거쳐 에딩턴의 패배와 강화까지. 라그나르에서 다음 세대의 지휘관으로 이어지는 여덟 장의 이야기."}
	c.Ms = []*Scn{
		S("북해의 전사들", "9세기 전반", "levas_bay",
			"라그나르의 초기 생애는 동시대 기록보다 후대의 사가에 기대고 있다. 이 장의 덴마크 군웅과 마을은 전승을 바탕으로 구성한 가상의 전장이다.",
			"정착지를 지키며 식량 500·목재 400을 채집하고 보병 20명과 용머리 장선 3척을 확보하라. 두 해안 마을은 공물 협정이나 무력으로 얻을 수 있다. 마지막에는 해협 항구를 장악하라.").Code("RG01").Sz(192).Age(1).
			Me("army", "footman:12 archer:4 villager:6 longship:2", "0.16,0.52").Hero("라그나르 로드브로크", "footman").Res(250, 300, 300, 200).
			Enemy("해협의 군웅", "norse", "0.83,0.52", "none", "footman:10 archer:6").Static().
			Enemy("북부의 군웅", "norse", "0.82,0.20", "camp", "footman:12 archer:4").Static().
			Neutral("서쪽 해안 마을", "norse", "0.38,0.50", "none", "spear:4").Static().
			Neutral("북쪽 해안 마을", "norse", "0.62,0.27", "none", "spear:4").Static().
			Enemy("경쟁자의 함대", "norse", "0.63,0.56", "none", "longship:3").Static().
			Obj("supplies", "식량 500·목재 400을 새로 채집", "ragnar59", "harvest").
			Obj("fleet", "보병 20명과 용머리 장선 3척 확보", "ragnar59", "muster").
			Obj("village1", "서쪽 해안 마을과 협정 또는 점령", "ragnar59", "flag", "village1").
			Obj("village2", "북쪽 해안 마을과 협정 또는 점령", "ragnar59", "flag", "village2").
			Obj("harbor", "해협 항구 점령", "ragnar59", "owned", "해협 항구").Then("supplies", "fleet", "village1", "village2").
			Opt("rival", "경쟁자의 함대 격파: 다음 장 용머리 장선 1척", "clear56", "경쟁자의 함대", "0").
			Opt("warlord", "북부 군웅의 군사 시설 파괴", "destroy", "북부의 군웅", "barracks").
			At(240, Wave("북부의 군웅", "footman:5 archer:3", "0.68,0.28")).Every(480, 180, 4, Wave("북부의 군웅", "footman:4 archer:3", "0.68,0.28")).
			Tip("마을 가까이에 병력을 보내고 목표(F4)의 협정 버튼을 누르세요. 마을당 식량 150·금 100을 내면 주민 3명을 얻습니다. 무력 점령은 전쟁 선포 후 중심 회당을 제압합니다.", "도시 성장기까지 발전할 수 있습니다. 이 장에서는 선착장에서 용머리 장선을 생산할 수 있습니다. 라그나르가 죽거나 중심 회당과 주민을 모두 잃으면 패배합니다."),
		S("센강의 불꽃", "845", "tarno_confluence",
			"845년 바이킹 군대는 센강을 따라 파리를 공격했고 서프랑크 왕국은 공물을 지급했다. 기록 속 지휘관 레긴헤리와 전설의 라그나르가 같은 인물인지는 확실하지 않다. 이 장은 그 불확실성을 남긴 채 원정을 재구성한다.",
			"세 강변 요새 중 두 곳을 제압하고 파리의 군사 진지와 보급을 무력화하라. 공물을 받은 다음 라그나르를 수송선에 태워 하류로 철수하라. 협상을 거절해도 재협상할 수 있다.").Code("RG02").Sz(192).Age(2).
			Me("army", "footman:30 archer:12 longship:8 transport:3", "0.13,0.31").Hero("라그나르 로드브로크", "footman").Res(0, 0, 0, 0).
			Enemy("센강 수비대", "francia", "0.35,0.32", "none", "spear:10 archer:6").Static().
			Enemy("파리 수비대", "francia", "0.84,0.28", "none", "footman:12 archer:8").Static().
			Enemy("프랑크 증원군", "francia", "0.82,0.78", "none", "knight:5 archer:6").Static().
			Obj("river", "함선을 센강 중류로 이동", "ragnar59", "ships", "0.42,0.50", "1").
			Obj("forts", "강변 요새 세 곳 중 두 곳 무력화", "ragnar59", "forts").Then("river").
			Obj("paris", "파리의 두 군사 진지와 보급소 파괴", "ragnar59", "paris").Then("forts").
			Obj("tribute", "목표(F4)에서 프랑크의 공물 제안 수락", "ragnar59", "flag", "tribute").Then("paris").
			Obj("escape", "라그나르 승선 및 함선 3척 이상 하류 철수", "ragnar59", "seineEscape").Then("tribute").
			Opt("stores", "보급 창고 두 곳 확보: 철수 함선 조건 2척", "ragnar59", "stores").
			On("paris", Say("프랑크 사절", "공물을 지급하겠소. 함대를 물리고 강을 떠나시오."), Reveal("0.08,0.50")).
			At(300, Attack("센강 수비대")).
			Tip("전투선에는 승선할 수 없습니다. 동행한 수송선 3척으로 보병을 건너편에 내려 요새를 공략하세요. 건설과 추가 생산은 없습니다.", "공물을 받은 뒤 라그나르가 실제 수송선 안에 있어야 합니다. 서쪽 끝 표식에 배들을 모으세요. 보급 창고 두 곳을 점령했다면 총 2척으로도 철수합니다."),
		S("왕의 마지막 항해", "9세기 중엽의 전승", "levas_bay",
			"라그나르의 마지막 항해와 뱀굴의 죽음은 후대 전승에 속한다. 노섬브리아에서 패한 원정대라는 설정으로 생존자들의 탈출을 다룬다.",
			"흩어진 생존자와 합류하고 선체를 고칠 목재를 확보하라. 건물을 세울 시간은 없다. 수송선에 생존자 5명 이상을 실제로 태워 동남쪽 외해로 탈출시켜라. 라그나르의 생존은 필수 조건이 아니다.").Code("RG03").Sz(160).Age(1).
			Me("army", "footman:10 archer:4 transport:2", "0.20,0.51").Hero2("라그나르 로드브로크", "footman").Res(0, 0, 0, 0).
			Ally("해안의 생존자", "norse", "0.43,0.45", "none", "footman:4 villager:2").Static().
			Enemy("노섬브리아 추격대", "england", "0.18,0.22", "none", "footman:8 archer:5").Static().
			Enemy("해안 차단대", "england", "0.77,0.44", "none", "spear:6 archer:4").Static().
			Obj("rally", "해안의 생존자와 합류", "reach", "any", "해안의 생존자", "10").
			Obj("timber", "해안의 목재 더미 확보", "reach", "any", "0.57,0.56", "7").Then("rally").
			Obj("escape", "생존자 5명 이상을 수송선에 태워 동남쪽 외해로 탈출", "ragnar59", "lastEscape").Then("timber").
			Opt("king", "라그나르도 승선하여 함께 탈출", "ragnar59", "kingEscape").
			On("rally", Join("해안의 생존자"), Reveal("0.57,0.56")).On("timber", Act56("ragnar59", "repair"), Reveal("0.92,0.86")).
			At(100, Attack("노섬브리아 추격대")).Every(180, 100, 6, Wave("노섬브리아 추격대", "footman:4 archer:2", "0.28,0.28")).
			Tip("남동쪽 해안에 손상된 수송선 두 척이 있습니다. 목재 더미에 도착하면 선체를 보수합니다. 승선할 유닛을 선택하고 수송선을 우클릭하세요.", "적을 전멸시킬 필요는 없습니다. 수송선을 모두 잃거나 승선 가능한 생존자가 5명 미만이 되면 패배합니다. 왕의 생존 여부는 다음 장의 도입 대사에 반영됩니다."),
		S("대군세의 깃발", "865–866", "levas_bay",
			"865년 대군세가 이스트앵글리아에 도착했다. 연대기는 현지인과의 협정 및 말 확보를 전한다. 이바르와 할프단을 비롯한 지휘관들의 군대는 일시적 약탈을 넘어 겨울 주둔과 북방 진출을 준비했다.",
			"교두보에 병영 1개, 망루 2개, 벌목장 1개를 갖추고 말을 확보하라. 협정 또는 강탈을 선택할 수 있다. 겨울 동안 식량을 비축한 뒤 북쪽 진군로에 병력을 집결시켜라.").Code("RG04").Sz(176).Age(1).
			Me("army", "footman:28 archer:12 villager:8 longship:6", "0.20,0.54").Hero2("이바르", "footman").Hero2("할프단", "footman").Res(700, 900, 500, 500).
			Neutral("이스트앵글리아 마을", "england", "0.51,0.47", "none", "spear:8 archer:4").Static().
			Enemy("겨울의 습격자", "england", "0.80,0.26", "none", "footman:8 archer:5").Static().
			Obj("camp", "병영 1개·망루 2개·벌목장 1개 완공", "ragnar59", "campBuild").
			Obj("horses", "협정 또는 강탈로 말 확보", "ragnar59", "flag", "horses").
			Obj("winter", "4분간 겨울 캠프 유지", "survive", "240").Then("camp", "horses").
			Obj("food", "겨울 주둔 식량 600 확보", "gather", "0", "600").Then("camp", "horses").
			Obj("march", "지휘관 1명과 지상 군사 12명 이상을 북쪽 진군로로 이동", "ragnar59", "march").Then("winter", "food").
			Opt("agreement", "이스트앵글리아 협정 유지: 다음 장 보병 5명·기병 3명", "ragnar59", "agreement").
			On("horses", Reinforce("scout:4", "0.24,0.49"), Say("할프단", "말을 얻었다. 이제 기병을 편성하고 북쪽 길을 정찰하자.")).
			Every(180, 110, 6, Wave("겨울의 습격자", "footman:5 archer:3", "0.74,0.31")).
			Tip("마을에 접근해 목표(F4)에서 식량 300으로 말 협정을 맺거나 강탈을 선택합니다. 말은 별도 자원이 아니라 기병 생산을 여는 사건입니다.", "중심 회당이 겨울 캠프의 중심입니다. 회관을 잃거나 이바르와 할프단이 모두 죽으면 패배합니다. 협정을 지키면 다음 장 시작 병력이 늘어납니다."),
		S("요르비크의 왕들", "866–867", "belnia_shelf",
			"대군세는 866년 요크를 점령했다. 왕위를 다투던 앨라와 오스베르흐트는 도시를 되찾으려 했으나 867년 전투에서 모두 죽었다. 후대의 잔혹한 처형 전승을 이 장의 사건으로 사용하지 않는다.",
			"요크 중심부를 제압하고 로마 시대 성벽을 방어선으로 삼아라. 두 왕의 군대가 손을 잡으면 반격을 격파하고 도시를 지켜야 한다.").Code("RG05").Sz(192).Age(2).
			Me("army", "footman:35 archer:15 lighthorse:6 villager:6", "0.17,0.52").Hero2("이바르", "footman").Hero2("할프단", "footman").Res(850, 1000, 650, 400).
			Enemy("요크 수비대", "england", "0.51,0.49", "none", "footman:14 archer:10").Static().
			Enemy("앨라의 군대", "england", "0.82,0.22", "none", "footman:16 archer:10 lighthorse:5").Static().Lead("앨라", "footman").
			Enemy("오스베르흐트의 군대", "england", "0.82,0.78", "none", "footman:16 archer:10 lighthorse:5").Static().Lead("오스베르흐트", "footman").
			Obj("city", "요크 중심부 점령", "ragnar59", "owned", "요크 중심부").
			Obj("aella", "앨라의 반격군 격파", "clear56", "앨라의 군대", "0").Then("city").
			Obj("osberht", "오스베르흐트의 반격군 격파", "clear56", "오스베르흐트의 군대", "0").Then("city").
			Obj("hold", "요크 중심부를 3분간 유지", "ragnar59", "yorkHold").Then("city").
			Opt("preserve", "요크 시장과 보급 창고 보존: 다음 장 자원 지원", "ragnar59", "yorkPreserve").
			On("city", Act56("ragnar59", "york"), Reveal("0.82,0.22"), Reveal("0.82,0.78"), Say("이바르", "두 왕이 손을 잡았다. 무너진 성벽을 보수하고 도시 안에서 맞아라.")).
			Tip("중심 회관을 공격해 체력을 소진시키면 파괴 대신 점령합니다. 점령 후에는 회관을 잃으면 패배하므로 주민을 동행시키세요.", "시장과 두 보급 창고는 공격하지 않고 보존할 수 있습니다. 이바르 또는 할프단 중 한 명은 살아남아야 합니다."),
		S("무너지는 왕국들", "868–870", "belnia_shelf",
			"868년 대군세가 노팅엄을 점거하자 머시아와 웨식스의 군대가 출동했지만 큰 결전 없이 화의가 이루어졌다. 이어 이스트앵글리아의 에드먼드는 869년에 전사했다. 연대기 표제에서는 이 사건이 870년에 놓이기도 한다.",
			"노팅엄의 방어를 갖추고 연합군의 압박을 버텨 머시아와 화의하라. 이후 동쪽 이스트앵글리아 전선으로 이동한다. 에드먼드의 죽음을 둘러싼 성인 전승의 구체적 처형 장면은 재현하지 않는다.").Code("RG06").Sz(192).Age(2).
			Me("army", "footman:30 archer:14 lighthorse:8 villager:8", "0.22,0.49").Hero2("이바르", "footman").Hero2("할프단", "footman").Res(850, 900, 600, 400).
			Enemy("머시아 연합군", "england", "0.50,0.22", "none", "footman:12 archer:8").Static().
			Enemy("웨식스 지원군", "england", "0.48,0.79", "none", "footman:10 archer:8").Static().
			Neutral("이스트앵글리아 왕군", "england", "0.83,0.49", "camp", "footman:20 archer:14 lighthorse:5").Static().Lead("에드먼드", "footman").
			Obj("hold", "노팅엄 중앙 진지를 5분간 방어", "ragnar59", "nottingham").
			Obj("peace", "목표(F4)에서 머시아 화의 체결", "ragnar59", "flag", "merciaPeace").Then("hold").
			Obj("east", "이스트앵글리아 왕군의 전투 병력 격파", "clear56", "이스트앵글리아 왕군", "0").Then("peace").
			Opt("stores", "머시아 보급 창고 2곳 확보: 동부 전선 자원 지원", "ragnar59", "stores").
			On("peace", Act56("ragnar59", "east"), MakeAlly("머시아 연합군"), MakeAlly("웨식스 지원군"), Betray("이스트앵글리아 왕군"), Reveal("0.83,0.49")).
			Every(80, 95, 4, Wave("머시아 연합군", "footman:5 archer:3", "0.46,0.28")).Every(120, 110, 3, Wave("웨식스 지원군", "footman:4 archer:3", "0.44,0.73")).
			Tip("노팅엄의 중앙 진지를 보수하며 병력을 아끼세요. 방어를 마치면 목표(F4)에서 화의할 수 있습니다. 머시아·웨식스 전멸은 목표가 아닙니다.", "북쪽과 남쪽 창고를 모두 제압하면 화의 이후 식량 500·목재 400·금 300을 한 번 받습니다. 두 지휘관을 모두 잃거나 중앙 진지가 파괴되면 패배합니다."),
		S("렙턴의 겨울", "871–876", "belnia_shelf",
			"871년 애슈다운에서 덴마크군은 패배했다. 이때 알프레드는 아직 왕의 동생이었다. 이후 토크시의 872–873년 겨울과 렙턴의 873–874년 겨울을 거쳐 머시아 왕 부르그레드는 망명했다.",
			"패전지에서 할프단과 병력을 빼낸 뒤 렙턴에 겨울 캠프를 세워라. 머시아의 군사 기반을 무너뜨리고 북부 정착지 두 곳을 확보하라. 이 장은 여러 해의 이동을 하나의 지도에 압축한다.").Code("RG07").Sz(208).Age(2).
			Me("army", "footman:28 archer:12 lighthorse:8 villager:10", "0.17,0.75").Hero("할프단", "footman").Res(750, 1000, 650, 500).
			Enemy("애슈다운 추격군", "england", "0.42,0.83", "none", "footman:12 archer:8").Static().
			Enemy("부르그레드의 군대", "england", "0.80,0.51", "camp", "footman:16 archer:10 lighthorse:4").Static().
			Enemy("북부의 저항군", "england", "0.76,0.16", "none", "footman:12 archer:8").Static().
			Obj("withdraw", "할프단과 지상 군사 12명 이상을 서쪽 집결지로 철수", "extract", "할프단", "0.23,0.48", "12", "12").
			Obj("repton", "렙턴에 중심 회당·병영·벌목장 건설", "ragnar59", "repton").Then("withdraw").
			Obj("winter", "렙턴에서 5분간 겨울을 견디며 식량 800·목재 600 비축", "ragnar59", "reptonWinter").Then("repton").
			Obj("mercia", "부르그레드의 군사 시설 파괴", "destroy", "부르그레드의 군대", "barracks,siege").Then("winter").
			Obj("settle", "북부 두 정착지에 회관·경작지 3개·주민 3명씩 확보", "ragnar59", "settlements").Then("mercia").
			Opt("craft", "렙턴의 시장과 대장간을 보존", "ragnar59", "craft").
			On("withdraw", Say("할프단", "살아남은 병력을 다시 모은다. 토크시에서 겨울을 보낸 뒤 렙턴으로 옮겨갈 것이다."), Reveal("0.40,0.40")).
			On("repton", Act56("ragnar59", "winterRaid"), Say("할프단", "렙턴의 겨울이다. 식량과 목재를 모으고 강변 캠프를 지켜라.")).
			On("mercia", Say("할프단", "부르그레드가 왕국을 떠났다. 876년, 북쪽 땅에 사람들을 정착시킬 때가 왔다."), Reveal("0.30,0.16"), Reveal("0.62,0.16"), Attack("북부의 저항군")).
			At(80, Attack("애슈다운 추격군")).
			Tip("초기 캠프를 고집하지 말고 할프단과 12명 이상을 철수시키세요. 렙턴 표식 주변 16칸 안에 회관·병영·벌목장이 있어야 겨울 단계가 시작됩니다.", "북부 두 표식마다 회관 1개·경작지 3개·주민 3명이 필요합니다. 할프단을 잃거나 최종 단계에서 모든 회관과 주민을 잃으면 패배합니다."),
		S("왕국의 운명", "878", "belnia_shelf",
			"구스룸의 군대는 웨식스를 압박했지만 알프레드는 병력을 재집결시켰고 에딩턴에서 승리했다. 이 마지막 장의 성공 조건은 잉글랜드 정복이 아니라 패배한 군대의 철수와 강화이다.",
			"초기 웨식스 거점과 보급선을 제압하라. 에딩턴의 반격이 시작되면 구스룸과 생존 병력을 남쪽 집결지로 철수시켜야 한다. 그곳에서 항복과 철수 약속을 체결한다.").Code("RG08").Sz(192).Age(2).
			Me("army", "footman:38 archer:14 lighthorse:8 villager:6", "0.22,0.57").Hero("구스룸", "footman").Res(800, 900, 650, 350).
			Enemy("웨식스 전초군", "england", "0.53,0.48", "none", "footman:12 archer:8").Static().
			Neutral("알프레드의 집결군", "england", "0.82,0.22", "none", "footman:18 archer:14 lighthorse:8").Static().
			Obj("raid", "웨식스 전초 진지와 보급소 파괴", "ragnar59", "wessexPosts").
			Obj("battle", "에딩턴 반격을 90초간 견디며 철수 준비", "ragnar59", "edington").Then("raid").
			Obj("withdraw", "구스룸과 지상 군사 10명 이상을 남쪽 집결지로 철수", "extract", "구스룸", "0.17,0.84", "10", "13").Then("battle").
			Obj("peace", "목표(F4)에서 항복과 철수 약속 체결", "ragnar59", "flag", "wessexPeace").Then("withdraw").
			Opt("supplies", "전진 보급 창고를 하나 이상 보존", "ragnar59", "finalSupplies").
			On("raid", Act56("ragnar59", "edington"), Betray("알프레드의 집결군"), Say("구스룸", "알프레드가 군대를 모았다. 전선이 무너진다. 후퇴로를 열어라!"), Reveal("0.17,0.84")).
			Tip("알프레드군과의 결전은 역사대로 패배로 전환됩니다. 반격 뒤 전진 진지를 포기하고 남쪽으로 물러나세요. 구스룸과 지상 군사 10명 이상이 필요합니다.", "철수 목표를 마치면 목표(F4)에 강화 버튼이 열립니다. 구스룸이 죽거나 남은 전투 병력이 철수 조건에 못 미치면 패배합니다."),
	}
	endings := []string{
		"해협의 길이 열렸다. 전승 속 북해의 전사는 이제 서쪽의 부유한 강을 바라본다.",
		"센강의 함대가 공물을 싣고 물러났다. 파리 원정의 기록과 라그나르의 전승은 서로 겹치지만 완전히 일치하지 않는다.",
		"생존자들이 바다로 빠져나갔다. 후대 이야기는 라그나르가 다시 붙잡혀 뱀굴에서 죽었다고 전한다. 이제 이야기는 대군세를 이끄는 다음 세대로 넘어간다.",
		"겨울을 넘긴 대군세가 북쪽으로 향했다. 말과 식량을 갖춘 군대 앞에 요크의 성벽이 기다리고 있었다.",
		"두 왕은 전투에서 쓰러졌다. 요크는 요르비크로 이어지는 새로운 권력의 중심이 되었다.",
		"머시아의 화의 뒤 이스트앵글리아 왕군도 무너졌다. 에드먼드의 죽음은 훗날 성인 전승으로 기억되었다.",
		"원정대의 겨울 캠프가 정착지로 바뀌었다. 할프단의 북부 분배와 경작은 약탈 이후의 삶을 열었다.",
		"에딩턴의 패배 뒤 구스룸은 인질과 철수를 약속하고 세례를 받았다. 웨식스는 살아남았고 구스룸은 뒤에 이스트앵글리아를 다스렸다. 현존하는 알프레드–구스룸 경계 조약은 이 순간의 합의와 구분해야 한다.",
	}
	for i, s := range c.Ms {
		s.Ending = endings[i]
	}
	return c
}
