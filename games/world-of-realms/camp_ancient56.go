package main

func ancientExpansion56() []Camp {
	return []Camp{gwanggaeto56(), goguryeo56(), rome56(), zhuge56()}
}
func plan56(code, terrain, profile, hero string) *Scn {
	t := ancientTexts56[code]
	s := S(t.Title, t.Year, terrain, t.Brief).Code(code).Sz(176).Age(3)
	s.Ending = t.End
	s.Profile56 = profile
	switch profile {
	case "B":
		s.Me("both", "villager:21 swordfoot:10 hoplite:10 bowman:10 catapult:2 priest:1", "0.18,0.48").Res(1100, 1100, 650, 650)
	case "C":
		s.Me("army", "villager:6 swordfoot:10 hoplite:8 bowman:10 cav:6 priest:2 ram:2", "0.18,0.48").Res(650, 700, 400, 300)
	case "D":
		s.Me("both", "villager:17 swordfoot:8 hoplite:8 bowman:8 trireme:8 transport:2 fishing:4 catapult:2", "0.18,0.51").Res(1100, 1400, 750, 400)
	case "E":
		s.Me("army", "villager:6 swordfoot:12 hoplite:12 bowman:10 cav:8 priest:2 catapult:2", "0.18,0.48").Res(700, 800, 400, 300)
	case "F":
		s.Me("both", "villager:13 swordfoot:10 bowman:10 cav:4 priest:1", "0.18,0.48").Res(900, 900, 500, 400)
	default:
		s.Me("both", "villager:17 swordfoot:10 hoplite:10 bowman:10 cav:6 catapult:2 priest:1", "0.18,0.48").Res(1000, 1100, 650, 450)
	}
	if hero != "" {
		s.Hero(hero, "cav")
	}
	return s.Tip("영웅은 전열 뒤에서 보호하고 주민으로 식량과 목재를 확보하세요. 목표를 달성하면 표시된 지원 병력과 자원이 실제로 지급됩니다.", "보급 수레가 멈추면 주민을 가까이 보내 재정비하세요. 적 보급 시설을 제거하면 해당 진영의 후속 증원이 중단됩니다.")
}
func join56(s *Scn, id, name, civ, at, units string) *Scn {
	return s.Ally(name, civ, at, "village", units).Static().Obj(id, name+"에 도착", "escort", "any", name, "11").On(id, Join(name), Gift(250, 250, 150, 0))
}
func post56(s *Scn, id, name, civ, at string) *Scn {
	return s.Enemy(name, civ, at, "outpost", "hoplite:4 bowman:5").Static().Obj(id, name+"의 탑 파괴", "destroy", name, "tower").On(id, CutSupply(name), Gift(200, 200, 100, 0))
}
func camp56(s *Scn, id, name, civ, at, units string) *Scn {
	return s.Enemy(name, civ, at, "camp", units).Static().Obj(id, name+"의 군사 시설 파괴", "destroy", name, "barracks,siege").On(id, CutSupply(name))
}
func waves56(s *Scn, fac, units, at string, n int) *Scn {
	return s.Every(300, 150, n, Wave(fac, units, at))
}

func gwanggaeto56() Camp {
	c := Camp{Cont: ancientCont, Name: "광개토대왕", Civ: "goguryeo", Era: "392–410", Desc: "관미성에서 동부여까지. 수륙 협공과 기동전, 동맹 도시의 재건으로 원정을 이끈다."}
	s := plan56("GW01", "levas_bay", "D", "광개토대왕")
	post56(s, "north", "북쪽 산길 초소", "baekje", "0.65,0.18")
	post56(s, "shore", "해안 보급소", "baekje", "0.75,0.56")
	s.Enemy("관미성", "baekje", "0.8,0.35", "fortress", "swordfoot:10 bowman:12 cav:4").Walls(2).Static().
		Obj("fort", "관미성의 지휘 요새 파괴", "destroy", "관미성", "castle").Then("north", "shore").
		On("north", Reinforce("catapult:3 hoplite:8", "0.62,0.18")).On("shore", Reinforce("trireme:4", "0.7,0.73"), CutSupply("관미성")).
		Tip("북쪽 산길과 남쪽 바닷길을 나누어 공략하세요. 두 초소를 제거하면 지원군을 받아 성을 양쪽에서 압박할 수 있습니다.")
	waves56(s, "관미성", "cav:3 bowman:4", "0.75,0.4", 4)
	c.Ms = append(c.Ms, s)
	s = plan56("GW02", "karmin_plain", "C", "광개토대왕")
	post56(s, "water1", "서쪽 수원", "ulus", "0.42,0.24")
	post56(s, "water2", "동쪽 수원", "ulus", "0.75,0.62")
	s.Token56("원정 군량 수레", "tradecart", "0.22,0.44").Enemy("패려 기병대", "ulus", "0.8,0.3", "camp", "cav:14 harcher:8").Static().
		Obj("raid", "패려의 군량 창고 파괴", "destroy", "패려 기병대", "market").Then("water1", "water2").
		Obj("return", "왕과 전투 병력 16기를 서쪽으로 철수", "extract", "광개토대왕", "0.15,0.48", "16", "14").Then("raid").
		Obj("wagon", "원정 군량 수레를 서쪽 귀환지에 인도", "deliver56", "0.15,0.48", "14", "원정 군량 수레").Then("raid").On("raid", Gift(500, 300, 200, 0), Attack("패려 기병대")).Tip("수원 확보 후 창고를 노리세요. 약탈을 마치면 적 기병 전체와 싸우지 말고 보급 수레와 함께 귀환합니다.")
	c.Ms = append(c.Ms, s)
	s = plan56("GW03", "tarno_confluence", "A", "광개토대왕")
	post56(s, "ford1", "북쪽 나루 진지", "baekje", "0.48,0.24")
	post56(s, "ford2", "남쪽 나루 진지", "baekje", "0.54,0.78")
	s.Enemy("백제 왕성", "baekje", "0.8,0.48", "city", "swordfoot:12 bowman:12 cav:6").Walls(2).Static().Lead("아신왕", "cav").
		Obj("walls", "왕성의 외곽 요새 파괴", "destroy", "백제 왕성", "castle").Then("ford1", "ford2").Obj("pledge", "아신왕의 항복을 받기", "capture56", "아신왕").Then("walls").
		On("pledge", Join("백제 왕성"), Gift(600, 600, 400, 200)).Tip("나루의 방어 시설을 먼저 제거한 뒤 공성 부대를 건너게 하세요. 왕을 제압하면 항복하고 왕성의 건물과 주민을 인수합니다.")
	waves56(s, "백제 왕성", "cav:3 bowman:5", "0.75,0.5", 4)
	c.Ms = append(c.Ms, s)
	s = plan56("GW04", "irmos_grove", "F", "광개토대왕")
	s.Neutral("동쪽 숙신 마을", "ulus", "0.72,0.3", "village", "villager:8 bowman:6").Static().Neutral("남쪽 숙신 마을", "ulus", "0.65,0.76", "village", "villager:8 hoplite:6").Static().
		Obj("talk1", "동쪽 마을에 식량 350·목재 250 전달", "tribute56", "동쪽 숙신 마을", "350", "250", "0").
		Obj("talk2", "남쪽 마을에 식량 350·목재 250 전달", "tribute56", "남쪽 숙신 마을", "350", "250", "0").
		On("talk1", Join("동쪽 숙신 마을"), Reinforce("bowman:8", "0.7,0.3")).On("talk2", Join("남쪽 숙신 마을"), Gift(200, 300, 200, 0))
	post56(s, "road", "숲길 약탈대", "ulus", "0.46,0.5")
	s.Tip("주민으로 식량과 목재를 생산하고 병력을 마을 가까이 이동시키세요. 자원이 충분하면 교섭이 성립하며 마을 전체가 합류합니다.")
	c.Ms = append(c.Ms, s)
	s = plan56("GW05", "belnia_shelf", "C", "고구려 원정대장")
	s.Ally("신라 구원 도시", "silla", "0.4,0.48", "city", "villager:16 swordfoot:10 bowman:8").Walls(2).Static().
		Obj("city", "신라 구원 도시에 도착해 지휘권 인수", "escort", "고구려 원정대장", "신라 구원 도시", "12").
		On("city", Join("신라 구원 도시"), Gift(600, 600, 300, 300), Reinforce("catapult:3 priest:2", "0.35,0.45"))
	camp56(s, "north", "북쪽 포위군", "nihon", "0.72,0.2", "swordfoot:10 bowman:8").Then("city")
	camp56(s, "east", "동쪽 포위군", "nihon", "0.82,0.48", "hoplite:10 bowman:8").Then("city")
	camp56(s, "south", "남쪽 포위군", "yamato_court", "0.7,0.8", "cav:8 bowman:8").Then("city")
	for _, f := range []string{"북쪽 포위군", "동쪽 포위군", "남쪽 포위군"} {
		waves56(s, f, "swordfoot:4 bowman:3", "0.72,0.48", 3)
	}
	s.Tip("도시에 들어가면 회관·성벽·주민 16명과 수비군 전체를 직접 지휘합니다. 경제를 재건하고 세 포위 진지를 하나씩 제거하세요.")
	c.Ms = append(c.Ms, s)
	s = plan56("GW06", "tarno_confluence", "A", "광개토대왕")
	post56(s, "road1", "숙군 남쪽 보급소", "zhongyuan", "0.6,0.74")
	post56(s, "road2", "숙군 북쪽 보급소", "zhongyuan", "0.68,0.2")
	camp56(s, "city", "숙군 수비대", "zhongyuan", "0.82,0.47", "cav:10 bowman:12").Then("road1", "road2")
	s.Token56("숙군 회수 물자", "tradecart", "0.69,0.47").Obj("return", "회수 물자를 서쪽 본진으로 운반", "deliver56", "0.18,0.48", "15", "숙군 회수 물자").Then("city").On("city", Reinforce("hoplite:8 cav:6", "0.7,0.48")).Tip("보급소를 끊은 뒤 숙군을 공격하세요. 수레를 주민과 함께 귀환시키면 원정을 마칩니다.")
	c.Ms = append(c.Ms, s)
	s = plan56("GW07", "levas_bay", "D", "고구려 원정대장")
	post56(s, "beach1", "서쪽 상륙 진지", "nihon", "0.44,0.55")
	post56(s, "beach2", "동쪽 상륙 진지", "nihon", "0.79,0.56")
	s.Enemy("대방 앞바다 함대", "nihon", "0.8,0.48", "docks", "trireme:10 bowman:6").Static().Token56("대방 피란선", "transport", "0.72,0.76").
		Obj("evac", "피란선을 서쪽 항구로 호위", "deliver56", "0.16,0.78", "13", "대방 피란선").
		Obj("sea", "적 해상 보급항 파괴", "destroy", "대방 앞바다 함대", "dock").Then("beach1", "beach2").On("sea", Act56("retreat56", "대방 앞바다 함대", "0.96,0.9")).
		Tip("상륙 진지를 제거해 해안 공격을 줄이세요. 피란선은 서쪽 항구로 이동시키고 손상되면 주민이 접근할 수 있는 해안에서 재정비합니다.")
	waves56(s, "대방 앞바다 함대", "trireme:3", "0.88,0.8", 4)
	c.Ms = append(c.Ms, s)
	s = plan56("GW08", "belnia_shelf", "B", "광개토대왕")
	s.Enemy("후연 요동 공격군", "zhongyuan", "0.7,0.25", "camp", "cav:12 bowman:10 catapult:3").Static().Enemy("목저성 공격군", "zhongyuan", "0.78,0.75", "camp", "cav:10 swordfoot:10").Static().
		Obj("first", "요동 지휘부를 6분간 방어", "defend", "광개토대왕", "360").
		Obj("move", "목저성 방면 고지에 전투 병력 16기 집결", "extract", "광개토대왕", "0.45,0.78", "16", "13").Then("first").
		Obj("second", "목저성 접근로를 90초간 확보", "hold56", "0.45,0.78", "90", "13", "8").Then("move").
		On("first", CutSupply("후연 요동 공격군"), Gift(700, 700, 400, 300), Reinforce("hoplite:12 bowman:10", "0.35,0.6"), Reveal("0.45,0.78")).
		On("move", Wave("목저성 공격군", "cav:10 swordfoot:12", "0.68,0.75")).Tip("첫 공세를 버틴 뒤 남쪽 고지로 이동합니다. 보급을 받지만 기존 주민과 병력도 계속 유지되므로 첫 전투의 손실을 줄이세요.")
	waves56(s, "후연 요동 공격군", "cav:4 bowman:5 catapult:1", "0.7,0.25", 3)
	c.Ms = append(c.Ms, s)
	s = plan56("GW09", "tarno_confluence", "A", "광개토대왕")
	post56(s, "road1", "동부여 서쪽 길목", "ulus", "0.42,0.24")
	post56(s, "road2", "동부여 남쪽 길목", "ulus", "0.54,0.78")
	s.Enemy("동부여 저항 요새", "ulus", "0.73,0.27", "fortress", "cav:10 bowman:8").Static().Neutral("동부여 왕성", "gojoseon", "0.83,0.58", "city", "villager:10 hoplite:8").Static().
		Obj("fort", "저항 요새의 성 파괴", "destroy", "동부여 저항 요새", "castle").Then("road1", "road2").
		Obj("envoy", "왕을 동부여 왕성으로 이동시켜 항복 협약 체결", "escort", "광개토대왕", "동부여 왕성", "13").Then("fort").On("envoy", Join("동부여 왕성"), Gift(500, 500, 400, 0)).Tip("길목을 확보하고 저항 요새를 먼저 제압하세요. 중립 왕성은 파괴하지 않고 왕을 보내 협약을 맺습니다.")
	c.Ms = append(c.Ms, s)
	return c
}
