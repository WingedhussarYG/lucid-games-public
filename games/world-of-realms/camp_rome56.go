package main

func rome56() Camp {
	c := Camp{Cont: ancientCont, Name: "로마, 제국으로의 길", Civ: "roma", Era: "기원전 31–서기 272", Desc: "악티움의 봉쇄와 네 황제의 내전, 크테시폰의 수송대와 팔미라의 재통합."}
	s := plan56("RM01", "bashul_bay", "D", "아그리파")
	s.Enemy("안토니우스 북쪽 항구", "roma", "0.66,0.52", "docks", "trireme:10 cattrireme:2 swordfoot:6").Static().Enemy("이집트 보급항", "kemet", "0.85,0.53", "docks", "trireme:8 bowman:6").Static().
		Obj("block1", "안토니우스 북쪽 항구의 선착장 파괴", "destroy", "안토니우스 북쪽 항구", "dock").Obj("block2", "이집트 보급항의 선착장 파괴", "destroy", "이집트 보급항", "dock").
		Obj("strait", "해협 중앙을 전투선 5척으로 60초간 확보", "hold56", "0.5,0.82", "60", "15", "5").Then("block1", "block2").
		On("block1", CutSupply("안토니우스 북쪽 항구"), Gift(300, 600, 400, 0)).On("block2", CutSupply("이집트 보급항"), Reinforce("trireme:6", "0.3,0.8")).
		Tip("함대를 나누기 전에 서쪽 선착장에서 전투선을 충분히 생산하세요. 적 항구 두 곳을 차단하고 해협을 장악하면 승리하며, 안토니우스와 클레오파트라 추격은 목표가 아닙니다.")
	// 지상 영웅 대신 고대 기함으로 지휘한다.
	s.Heroes[0].Name = "아그리파의 기함"
	s.Heroes[0].Unit = "trireme"
	waves56(s, "안토니우스 북쪽 항구", "trireme:3", "0.7,0.82", 4)
	c.Ms = append(c.Ms, s)
	s = plan56("RM02", "tarno_confluence", "A", "안토니우스 프리무스")
	join56(s, "east", "동방의 군단", "roma", "0.36,0.23", "swordfoot:12 hoplite:8")
	camp56(s, "cremona", "크레모나의 비텔리우스군", "roma", "0.7,0.25", "swordfoot:16 bowman:10 cav:6").Then("east")
	s.Enemy("로마 수비군", "roma", "0.8,0.73", "city", "swordfoot:16 bowman:14").Walls(2).Static().
		Obj("supply", "군량 1200을 확보", "gather", "0", "1200").Then("cremona").Obj("rome", "로마의 군사 지휘 요새 파괴", "destroy", "로마 수비군", "castle").Then("supply").
		On("east", Gift(500, 500, 350, 0)).On("cremona", Reinforce("catapult:4 swordfoot:12", "0.58,0.4")).
		Tip("동방 군단과 합류한 뒤 크레모나를 공략하세요. 주민과 경작지를 유지해 남쪽 로마 진격에 필요한 군량을 확보해야 합니다.")
	s.Brief = append(s.Brief, "갈바와 오토가 차례로 몰락한 뒤 비텔리우스가 로마를 장악했다. 동방 군단은 베스파시아누스를 추대했다. 안토니우스 프리무스의 진격으로 새 정권의 길을 열어라.")
	waves56(s, "로마 수비군", "swordfoot:6 cav:3", "0.76,0.7", 4)
	c.Ms = append(c.Ms, s)
	s = plan56("RM03", "aruen_plain", "E", "로마 호송대장")
	post56(s, "stable1", "북쪽 사산 기병 주둔지", "eranshahr", "0.65,0.2")
	post56(s, "stable2", "중앙 사산 기병 주둔지", "eranshahr", "0.75,0.47")
	post56(s, "stable3", "남쪽 사산 기병 주둔지", "eranshahr", "0.63,0.79")
	s.Token56("몸값 수송대 1", "tradecart", "0.35,0.24").Token56("몸값 수송대 2", "tradecart", "0.42,0.5").Token56("몸값 수송대 3", "tradecart", "0.36,0.76").
		Obj("ransom", "세 수송대를 크테시폰 교섭지로 운반", "deliver56", "0.87,0.49", "14", "몸값 수송대 1", "몸값 수송대 2", "몸값 수송대 3").Then("stable1", "stable2", "stable3").
		Tip("수송대마다 주민을 동행시키고 사산 기병 주둔지를 차례로 제거하세요. 길을 확보한 뒤 세 수송대를 동쪽 교섭지로 보냅니다.")
	for _, f := range []string{"북쪽 사산 기병 주둔지", "중앙 사산 기병 주둔지", "남쪽 사산 기병 주둔지"} {
		waves56(s, f, "cav:3", "0.72,0.5", 3)
	}
	c.Ms = append(c.Ms, s)
	s = plan56("RM04", "aruen_plain", "A", "아우렐리아누스")
	post56(s, "supply1", "임마이 보급 진지", "palmyra", "0.55,0.22")
	post56(s, "supply2", "에메사 보급 진지", "palmyra", "0.56,0.76")
	s.Enemy("팔미라 기병대", "palmyra", "0.7,0.46", "camp", "cataphract:16 bowman:8").Static().Enemy("팔미라 왕성", "palmyra", "0.84,0.3", "city", "swordfoot:12 bowman:14").Walls(2).Static().Lead("제노비아", "cav").
		Obj("bait", "황제를 기병 유인 지점으로 이동", "escort", "아우렐리아누스", "0.61,0.48", "8").Then("supply1", "supply2").
		Obj("return", "황제와 병력 20기를 서쪽 방어선으로 복귀", "extract", "아우렐리아누스", "0.35,0.48", "20", "13").Then("bait").Obj("palace", "팔미라 지휘 요새 파괴", "destroy", "팔미라 왕성", "castle").Then("return").Obj("queen", "제노비아를 생포", "capture56", "제노비아").Then("palace").
		On("bait", Attack("팔미라 기병대")).On("return", Reinforce("hoplite:16 catapult:4", "0.3,0.45"), CutSupply("팔미라 기병대")).
		Tip("중기병을 정면으로 따라가지 말고 서쪽 방어선으로 유인하세요. 창병과 공성 지원을 받은 뒤 왕성을 공격해 여왕을 생포합니다.")
	c.Ms = append(c.Ms, s)
	return c
}
