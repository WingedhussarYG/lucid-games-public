package main

// 캠페인 이름(완료 기록·저장 목록의 열쇠). 옛 이름과 빠진 임무는 camp_levant62.go 가 잇는다.
const levantName62 = "천상의 왕국"

func levantRoads() Camp {
	return Camp{Cont: "유럽", Name: levantName62, Civ: "francia", Era: "1176–1187", Desc: "보두앵 4세의 첫 국경 원정부터 예루살렘 공성전까지, 왕국의 운명을 가른 일곱 임무를 따라간다.", Ms: []*Scn{
		S("왕의 첫 국경 원정", "1176", "levant",
			"1176년, 섭정이 끝나자 보두앵 4세는 살라딘이 북시리아로 떠난 틈을 타 다마스쿠스 근교로 진격했다.",
			"먼저 적의 정찰 거점을 걷어낸 뒤 티베리아스로 복귀한다.").
			Sz(220).Age(2).Me("army", "knight:8 footman:6 xbow:6 spear:4", "0.52,0.25").Hero("보두앵 4세", "knight").Hero2("트리폴리의 레몽", "guardknight").
			Ally("티베리아스", "francia", "0.56,0.25", "town", "xbow:4 spear:4").Static().
			Enemy("바니야스 초소", "caliphate", "0.69,0.06", "outpost", "mountedbow:4 spear:3").Pass(-1).
			Enemy("마르즈 아윤 초소", "caliphate", "0.52,0.06", "outpost", "archer:4 spear:3").Pass(-1).
			Enemy("다마스쿠스 기병대", "caliphate", "0.85,0.1", "camp", "mountedbow:6 uu:4 lighthorse:4").Pass(300).
			Obj("o1", "바니야스 초소 무너뜨리기", "destroy", "바니야스 초소", "tower").
			Obj("o2", "마르즈 아윤 초소 무너뜨리기", "destroy", "마르즈 아윤 초소", "tower").
			Obj("o3", "왕을 티베리아스로 무사히 돌려보내기", "escort", "보두앵 4세", "티베리아스").Then("o1", "o2").
			Every(300, 150, 5, Wave("다마스쿠스 기병대", "mountedbow:2 lighthorse:2", "0.8,0.1")).
			Tip("작전 목표에서 승리 조건과 보호 대상을 확인하세요.",
				"두 초소는 서로 멀리 떨어져 있습니다. 기사로 하나씩 빠르게 무너뜨리고, 왕은 쇠뇌병 뒤에 두세요."),

		S("몽기사르", "1177", "levant",
			"1177년, 살라딘의 군대가 예루살렘으로 향했다. 아스칼론을 빠져나온 보두앵 4세는 성전 기사단과 함께 몽기사르에서 적의 본대를 기습했다.",
			"아스칼론 포위대를 걷어내고 가자의 성전 기사단과 합류한 뒤 몽기사르의 본진을 친다.").
			Sz(220).Age(2).Me("army", "knight:8 footman:8 xbow:6 spear:6", "0.21,0.72").Hero("보두앵 4세", "knight").Hero2("베들레헴 주교(참십자가)", "monk").
			Ally("아스칼론", "francia", "0.19,0.74", "town", "xbow:4").Static().
			Enemy("아스칼론 포위대", "caliphate", "0.27,0.76", "camp", "uu:4 mountedbow:6 spear:4").Pass(30).
			Neutral("가자의 성전 기사단", "francia", "0.19,0.84", "none", "knight:8 spear:4").Static().
			Enemy("살라딘의 본진", "caliphate", "0.31,0.6", "camp", "uu:8 mountedbow:8 camel:6 archer:6").Pass(-1).Lead("타키 앗딘", "uu").
			Enemy("약탈하는 기병", "caliphate", "0.4,0.66", "none", "mountedbow:4 lighthorse:4").Pass(200).
			Obj("o1", "아스칼론 포위대 진지 무너뜨리기", "destroy", "아스칼론 포위대", "barracks").
			Obj("o2", "가자의 성전 기사단과 합류하기", "escort", "보두앵 4세", "가자의 성전 기사단").
			Obj("o3", "몽기사르의 살라딘 본진 무너뜨리기", "destroy", "살라딘의 본진", "barracks").Then("o1", "o2").
			On("o2", Join("가자의 성전 기사단")).
			Reach("보두앵 4세", "0.3,0.63", Attack("살라딘의 본진")).
			Tip("작전 목표에서 승리 조건과 보호 대상을 확인하세요.",
				"먼저 아스칼론 포위대를 걷어내면 가자로 가는 길이 열립니다. 본진은 기병이 많으니 창병을 앞에 세우세요."),

		S("야곱의 여울", "1179", "levant",
			"1179년, 살라딘은 다마스쿠스로 가는 길목인 야곱의 여울을 포위했다. 성벽은 아직 완성되지 않았다.",
			"여울가에 성과 망루를 세우고 살라딘의 공격을 버틴 뒤, 왕을 티베리아스로 물린다.").
			Sz(220).Age(2).Res(1200, 1600, 400, 1500).Me("town", "footman:6 xbow:8 spear:6", "0.56,0.12").Hero("보두앵 4세", "knight").
			Ally("티베리아스", "francia", "0.56,0.26", "town", "xbow:4").Static().
			Enemy("살라딘의 포위군", "caliphate", "0.83,0.1", "camp", "uu:10 mountedbow:8 stonecart:3 archer:8").Pass(540).Lead("살라딘", "uu").
			Obj("o1", "여울가에 성 세우기", "build", "castle", "1").
			Obj("o2", "망루 3개 세우기", "build", "tower", "3").
			Obj("o3", "살라딘의 공격을 6분 동안 버티기", "survive", "360").Then("o1", "o2").
			Obj("o4", "왕을 티베리아스로 물리기", "escort", "보두앵 4세", "티베리아스").Then("o3").
			Every(540, 75, 10, Wave("살라딘의 포위군", "uu:2 mountedbow:2 archer:2", "0.66,0.1")).
			Tip("작전 목표에서 승리 조건과 보호 대상을 확인하세요.",
				"요새와 망루를 동시에 짓되, 주민을 지킬 병력을 여울 쪽에 남겨 두세요."),

		S("발리앙 디블랭", "1183", "levant",
			"이벨린의 영주 발리앙은 몽기사르에서 보두앵 4세와 함께 싸웠다. 이제는 황폐해진 영지를 되살려야 했다.",
			"이웃 마을의 협력을 얻어 경작지를 복구하고 식량을 확보한다.").
			Sz(220).Age(1).Res(200, 400, 100, 300).Me("town", "footman:4 knight:2", "0.23,0.65").Hero("이벨린의 발리앙", "knight").
			Neutral("그리스도교 마을", "francia", "0.31,0.68", "village", "villager:3").Static().
			Neutral("무슬림 마을", "caliphate", "0.27,0.56", "village", "villager:3").Static().
			Enemy("사막의 도적", "caliphate", "0.38,0.8", "camp", "mountedbow:4 lighthorse:4 spear:2").Pass(300).
			Obj("o1", "그리스도교 마을 사람들 맞이하기", "escort", "이벨린의 발리앙", "그리스도교 마을").
			Obj("o2", "무슬림 마을 사람들 맞이하기", "escort", "이벨린의 발리앙", "무슬림 마을").
			Obj("o3", "우물과 밭: 방앗간을 짓고 경작지 8개 일구기", "build", "farm", "8").
			Obj("o4", "식량 1000 모으기", "gather", "0", "1000").Then("o3").
			Opt("o5", "사막의 도적 진지 무너뜨리기", "destroy", "사막의 도적", "barracks").
			On("o1", Join("그리스도교 마을")).
			On("o2", Join("무슬림 마을")).
			Every(300, 160, 5, Wave("사막의 도적", "mountedbow:1 lighthorse:2", "0.36,0.78")).
			Tip("작전 목표에서 승리 조건과 보호 대상을 확인하세요.",
				"두 마을을 먼저 맞이하면 일손이 늘어납니다. 도적 진지는 선택이지만 밭을 지키기 쉬워집니다."),

		S("케락", "1183", "levant",
			"1183년, 왕실의 혼례가 한창이던 케락을 살라딘이 포위했다. 병세가 깊어진 보두앵 4세는 가마를 타고 구원에 나섰다.",
			"마을 사람들이 성으로 피할 시간을 벌고, 발리앙을 사해 남쪽의 왕의 군대로 보낸다.").
			Sz(220).Age(2).Me("army", "knight:10 footman:4", "0.8,0.78").Hero("이벨린의 발리앙", "knight").
			Ally("케락 성", "francia", "0.77,0.72", "fortress", "xbow:6 spear:4").Static().Lead("르노 드 샤티용", "knight").
			Ally("왕의 군대", "francia", "0.62,0.84", "none", "knight:10 footman:10 xbow:8").Static().Lead("보두앵 4세", "guardknight").
			Enemy("살라딘의 기병대", "caliphate", "0.9,0.62", "camp", "uu:8 mountedbow:10 camel:6").Pass(20).Lead("기병 선봉대장", "uu").
			Enemy("살라딘의 대군", "caliphate", "0.9,0.48", "camp", "uu:10 mountedbow:8 stonecart:2").Pass(-1).Lead("살라딘", "uu").
			Obj("o1", "마을 사람들이 성에 들어갈 때까지 4분 버티기", "survive", "240").
			Obj("o2", "발리앙을 사해 남쪽의 왕의 군대로 보내기", "escort", "이벨린의 발리앙", "왕의 군대").Then("o1").
			Every(20, 50, 5, Wave("살라딘의 기병대", "mountedbow:2 camel:2", "0.86,0.66")).
			On("o2", MakeAlly("살라딘의 기병대"), MakeAlly("살라딘의 대군")).
			Tip("작전 목표에서 승리 조건과 보호 대상을 확인하세요.",
				"처음 4분은 성문 앞에서 버티는 데만 집중하고, 그다음 발리앙을 남쪽으로 보내세요."),

		S("하틴 그 이후", "1187", "levant",
			"보두앵 4세가 세상을 떠난 지 2년 뒤인 1187년 7월 4일, 예루살렘 왕국군은 하틴에서 살라딘에게 패했다. 예루살렘으로 향하는 길은 피란민으로 붐볐다.",
			"발리앙을 지휘해 피란민 행렬을 예루살렘 성문까지 호위하라.").
			Sz(220).Age(2).Res(300, 300, 200, 200).Me("both", "knight:6 footman:6 xbow:6", "0.23,0.65").Hero("이벨린의 발리앙", "knight").Hero("피란민 행렬", "tradecart").
			Ally("예루살렘", "francia", "0.48,0.6", "city", "xbow:6 spear:6").Static().
			Enemy("살라딘의 선봉", "caliphate", "0.21,0.5", "camp", "uu:6 mountedbow:10 camel:4").Pass(90).
			Enemy("램라의 약탈대", "caliphate", "0.33,0.57", "outpost", "mountedbow:4 spear:4").Pass(-1).
			Obj("o1", "피란민 행렬을 예루살렘까지 데려가기", "escort", "피란민 행렬", "예루살렘").
			Opt("o2", "램라의 약탈대 초소 무너뜨리기", "destroy", "램라의 약탈대", "tower").
			At(4, Say("이벨린의 발리앙", "후미의 수레가 뒤처졌다. 행렬을 지키며 예루살렘으로 간다!")).
			Every(90, 80, 7, Wave("살라딘의 선봉", "mountedbow:2 camel:1", "0.24,0.52")).
			Tip("작전 목표에서 승리 조건과 보호 대상을 확인하세요.",
				"행렬은 느립니다. 기병을 앞뒤로 나눠 붙이고, 램라 초소를 먼저 치면 습격이 줄어듭니다."),

		S("예루살렘 공성전", "1187", "levant",
			"1187년 9월, 살라딘의 군대가 예루살렘을 포위했다. 가족을 데리러 돌아온 발리앙은 주민들의 간청으로 성의 방어를 맡았다.",
			"협상이 끝날 때까지 성벽과 성묘 성당을 지킨다.").
			Sz(220).Age(3).Res(800, 1200, 600, 1200).Me("town", "knight:8 footman:12 spear:10 xbow:12", "0.48,0.6").Hero("이벨린의 발리앙", "knight").
			Neutral("성묘 성당", "francia", "0.46,0.57", "monastery", "monk:2").Site(BMonastery).Static().
			Enemy("살라딘의 서쪽 진영", "caliphate", "0.34,0.6", "camp", "uu:10 mountedbow:8 stonecart:4").Pass(20).
			Enemy("살라딘의 북쪽 진영", "caliphate", "0.48,0.44", "camp", "uu:12 archer:10 cwengine:2 ram:3").Pass(240).Lead("살라딘", "uu").
			Obj("o1", "사흘(10분) 동안 예루살렘 지키기", "survive", "600").
			Obj("o2", "성묘 성당 지키기", "defend", "성묘 성당", "99999").
			Opt("o3", "북쪽 진영의 공성 작업장 불태우기", "destroy", "살라딘의 북쪽 진영", "siege").
			At(1, WallLine("me", "0.41,0.53", "0.55,0.53", true), WallLine("me", "0.55,0.53", "0.55,0.67", true), WallLine("me", "0.55,0.67", "0.41,0.67", true), WallLine("me", "0.41,0.67", "0.41,0.53", true)).
			Every(20, 70, 8, Wave("살라딘의 서쪽 진영", "uu:3 mountedbow:2", "0.37,0.6")).
			Every(240, 80, 5, Wave("살라딘의 북쪽 진영", "uu:3 archer:2 ram:1", "0.48,0.47")).
			At(330, Wave("살라딘의 북쪽 진영", "uu:6 archer:4", "0.48,0.5")).
			On("o1", MakeAlly("살라딘의 서쪽 진영"), MakeAlly("살라딘의 북쪽 진영")).
			Tip("작전 목표에서 승리 조건과 보호 대상을 확인하세요.",
				"북쪽 공성 작업장을 불태우면 성벽이 오래 버팁니다. 성묘 성당 주변에 예비 병력을 두세요."),
	}}
}
