package main

// 5.7 야마토: 기존 캠페인의 네 임무 번호를 유지하고 고분시대로 재구성한다.
// 사료·유물의 사실: 철·제작 기술 교류, 이나리야마 철검, 478년 사절,
// 527–528년 쓰쿠시와 야마토의 전쟁. 아래 수송대·약탈대·집결전은 전술적 창작이다.
// https://www.kyohaku.go.jp/jp/learn/home/dictio/kouko/238/
// https://www.city.kobe.lg.jp/culture/culture/institution/center/relics/ex/kofun.html
// https://sakitama-muse.spec.ed.jp/announcements/announcements/view/614/
// https://contents.nahf.or.kr/item/level.do?levelId=jo.k_0006_0097_0130_0010
// https://www.city.yame.fukuoka.jp/iwatoyama/iwaiwoshiru/11761.html
// https://rekihaku.repo.nii.ac.jp/records/2829
func ancYamato() Camp {
	c := Camp{Cont: ancientCont, Name: "야마토 왕권", Civ: "yamato_court", Era: "5세기–528", Desc: "철과 장인의 교류, 씨족들의 협력, 남조에 보낸 사절, 쓰쿠시의 전쟁. 고분이 세워지던 시대의 야마토 왕권을 따라간다."}
	s := S("철과 장인의 항로", "5세기 전반", "levas_bay",
		"바다를 건너온 철과 새로운 제작 기술이 열도의 마을을 바꾸고 있다. 한반도에서 건너온 장인들은 철판 갑옷과 단단한 토기를 만들고, 지역의 수장들은 교역로를 지킬 병력을 모은다.",
		"교역항과 연락하고 철 소재와 장인을 본진으로 호위하라. 물자를 확보해 마을을 지킬 요새를 세워야 한다.").Code("YM01").Sz(160).Age(2).
		Me("both", "villager:16 uu:6 bowman:6 priest:1", "0.18,0.48").Hero("호송대장", "swordfoot").Res(650, 700, 450, 400).
		Ally("장인들의 교역항", "yamato_court", "0.35,0.54", "docks", "villager:4 bowman:4").Static().
		Enemy("해안 약탈대", "yamato_court", "0.72,0.25", "camp", "axe:8 bowman:6").Static().
		Token56("철 소재 수레", "tradecart", "0.35,0.47").Token56("장인 대표", "villager", "0.37,0.47").
		Obj("port", "장인들의 교역항에 도착", "escort", "any", "장인들의 교역항", "12").
		Obj("cargo", "철 소재 수레와 장인 대표를 본진으로 호위", "deliver56", "0.18,0.48", "13", "철 소재 수레", "장인 대표").Then("port").
		Obj("fort", "요새 한 채를 완공", "build", "castle", "1").Then("cargo").
		Opt("raiders", "해안 약탈대의 병영 파괴", "destroy", "해안 약탈대", "barracks").
		On("port", Join("장인들의 교역항"), Gift(250, 300, 150, 0), Reveal("0.35,0.47")).
		On("cargo", Gift(200, 300, 200, 300), Reinforce("uu:4 bowman:4", "0.22,0.48"), Say("호송대장", "장인과 철이 무사히 도착했다. 마을을 지킬 터를 다져라.")).
		On("raiders", CutSupply("해안 약탈대")).
		Every(240, 150, 4, Wave("해안 약탈대", "axe:3 bowman:2", "0.64,0.49")).
		Tip("먼저 교역항에 병력을 보내면 항구와 주민이 합류합니다. 철 소재 수레와 장인 대표는 각각 선택해 본진으로 이동시키세요.",
			"호위 대상이 공격받아 멈추면 주민을 가까이 보내 회복시킬 수 있습니다. 호위 완료 보상에 요새 건설용 석재가 포함됩니다.")
	s.Profile56 = "D"
	s.Ending = "철과 장인들의 기술은 바다 양쪽의 교류 속에서 전해졌다. 무기뿐 아니라 농기구와 토기 생산도 발전했다. 이러한 교류를 한쪽의 다른 쪽에 대한 지배로 바꾸어 읽을 수는 없다."
	c.Ms = append(c.Ms, s)

	s = S("검에 새긴 맹약", "471", "tarno_confluence",
		"이나리야마 고분의 철검에는 오와케의 계보와 와카타케루 대왕을 섬긴 기록이 남아 있다. 여러 지역 수장들과 대왕을 잇는 관계는 왕권을 떠받치는 기반이었다.",
		"왕권의 연락관을 보내 강 양쪽의 씨족 부대와 합류하라. 지원 병력을 본진으로 모아 공동 방어선을 유지하라.").Code("YM02").Sz(176).Age(3).
		Me("both", "villager:16 uu:8 bowman:8 priest:1", "0.18,0.48").Hero("왕권 연락관", "swordfoot").Res(900, 900, 550, 450).
		Ally("곡창의 씨족", "yamato_court", "0.34,0.23", "village", "uu:6 bowman:4 villager:4").Static().
		Ally("강변의 씨족", "yamato_court", "0.7,0.75", "village", "uu:6 hoplite:6 villager:4").Static().
		Enemy("길목의 약탈대", "yamato_court", "0.77,0.23", "camp", "axe:10 bowman:8 cav:4").Static().
		Obj("grain", "왕권 연락관을 곡창의 씨족에 보내기", "escort", "왕권 연락관", "곡창의 씨족", "12").
		Obj("river", "왕권 연락관을 강변의 씨족에 보내기", "escort", "왕권 연락관", "강변의 씨족", "12").
		Obj("return", "연락관과 전투 병력 16기를 본진으로 집결", "extract", "왕권 연락관", "0.18,0.48", "16", "16").Then("grain", "river").
		Obj("hold", "본진을 병력 8기로 90초간 확보", "hold56", "0.18,0.48", "90", "17", "8").Then("return").
		On("grain", Join("곡창의 씨족"), Gift(300, 250, 150, 0)).
		On("river", Join("강변의 씨족"), Gift(300, 250, 150, 0)).
		On("return", Wave("길목의 약탈대", "axe:8 bowman:8", "0.35,0.48"), Say("왕권 연락관", "강 건너에서 온 병사들도 도착했다. 함께 마을의 길목을 지킨다.")).
		Every(300, 150, 3, Wave("길목의 약탈대", "axe:4 bowman:3", "0.68,0.49")).
		Tip("연락관이 두 씨족 마을에 직접 도착하면 주민과 병력이 합류합니다. 강의 여울을 확인하고 궁병과 갑주병을 함께 이동시키세요.",
			"집결 목표를 마치면 본진 가까이 적이 나타납니다. 본진 원 안에 전투 병력 8기 이상을 유지하고 들어온 적을 몰아내세요.")
	s.Ending = "471년으로 해석되는 철검의 명문은 오와케가 와카타케루 대왕을 섬겼음을 전한다. 글자와 유물은 왕권과 지역 세력의 관계를 보여 주지만, 당시의 모든 전투와 협약을 알려 주지는 않는다."
	c.Ms = append(c.Ms, s)

	s = S("남조로 가는 사신", "478", "levas_bay",
		"왜왕 무는 남조의 송에 사신과 상표문을 보냈다. 왕은 자신의 위상을 높이려 했고, 바다를 건너는 외교에는 물자와 안전한 출항지가 필요했다.",
		"예물을 준비하고 사신과 수레를 동쪽 출항지까지 호위하라. 일행이 출항할 때까지 항구의 길목을 확보하라.").Code("YM03").Sz(176).Age(2).
		Me("both", "villager:17 uu:8 bowman:8 priest:1", "0.18,0.48").Hero("왜왕의 사신", "villager").Res(800, 900, 350, 400).
		Ally("사절단의 출항지", "yamato_court", "0.78,0.55", "docks", "bowman:8 hoplite:6").Static().
		Enemy("사절길 습격대", "yamato_court", "0.75,0.23", "camp", "axe:12 bowman:10").Static().
		Token56("외교 예물 수레", "tradecart", "0.21,0.44").
		Obj("gifts", "외교 예물을 위해 금 700을 확보", "gather", "2", "700").
		Obj("cargo", "외교 예물 수레를 동쪽 출항지로 운반", "deliver56", "0.76,0.54", "13", "외교 예물 수레").Then("gifts").
		Obj("envoy", "왜왕의 사신을 동쪽 출항지로 호위", "escort", "왜왕의 사신", "0.76,0.54", "13").Then("gifts").
		Obj("sail", "출항지를 병력 6기로 90초간 확보", "hold56", "0.76,0.54", "90", "15", "6").Then("cargo", "envoy").
		Opt("road", "사절길 습격대의 병영 파괴", "destroy", "사절길 습격대", "barracks").
		On("road", CutSupply("사절길 습격대"), Gift(200, 200, 150, 0)).
		On("gifts", Reveal("0.76,0.54"), Say("왜왕의 사신", "예물이 준비되었다. 여울을 건너 동쪽 항구로 간다.")).
		Every(300, 150, 4, Wave("사절길 습격대", "axe:4 bowman:4", "0.67,0.49")).
		Tip("금 700을 모은 뒤 수레와 사신을 함께 동쪽으로 보내세요. 사신이 쓰러지면 실패하지만, 멈춘 수레는 주민이 회복시킬 수 있습니다.",
			"출항지 방어에는 직접 지휘하는 전투 병력 6기가 필요합니다. 북쪽 습격대의 병영을 제거하면 후속 증원이 끊깁니다.")
	s.Profile56 = "D"
	s.Ending = "478년의 사절과 상표문은 『송서』에 기록되었다. 외교 문서의 주장과 수여된 관작을 실제 영토 지배의 증거로 그대로 받아들일 수는 없다. 바다를 통한 교섭은 왕권의 또 다른 힘이었다."
	c.Ms = append(c.Ms, s)

	s = S("쓰쿠시의 전쟁", "527–528", "belnia_shelf",
		"쓰쿠시의 유력자 이와이와 야마토 왕권의 갈등이 전쟁으로 번졌다. 각지의 수장들은 저마다 바닷길과 교섭망을 지니고 있었다. 야마토는 모노노베노 아라카비가 이끄는 군대를 보냈다.",
		"고개에 전진 거점을 마련하고 군량 수레를 이동시켜라. 주민이 사는 마을 대신 이와이군의 군사 거점을 무력화하라.").Code("YM04").Sz(176).Age(3).
		Me("both", "villager:18 uu:12 bowman:10 hoplite:6 catapult:2 priest:1", "0.18,0.48").Hero("모노노베노 아라카비", "swordfoot").Res(1100, 1100, 700, 500).
		Enemy("쓰쿠시 북쪽 군영", "yamato_court", "0.73,0.23", "camp", "uu:10 bowman:8").Static().
		Enemy("쓰쿠시 남쪽 군영", "yamato_court", "0.72,0.76", "camp", "uu:8 bowman:10").Static().
		Enemy("이와이군 지휘 요새", "yamato_court", "0.84,0.49", "fortress", "uu:14 bowman:12").Walls(1).Static().
		Token56("쓰쿠시 원정 군량 수레", "tradecart", "0.22,0.44").
		Obj("pass", "중앙 고개를 병력 8기로 45초간 확보", "hold56", "0.48,0.53", "45", "12", "8").
		Obj("supply", "군량 수레를 고개 너머 전진 거점으로 운반", "deliver56", "0.62,0.52", "12", "쓰쿠시 원정 군량 수레").Then("pass").
		Obj("north", "쓰쿠시 북쪽 군영의 병영 파괴", "destroy", "쓰쿠시 북쪽 군영", "barracks").Then("supply").
		Obj("south", "쓰쿠시 남쪽 군영의 병영 파괴", "destroy", "쓰쿠시 남쪽 군영", "barracks").Then("supply").
		Obj("fort", "이와이군 지휘 요새 파괴", "destroy", "이와이군 지휘 요새", "castle").Then("north", "south").
		On("pass", Reinforce("uu:8 bowman:6", "0.35,0.51"), Gift(300, 300, 200, 0)).
		On("supply", Reinforce("catapult:3 hoplite:8", "0.6,0.53"), Gift(300, 400, 300, 0)).
		On("north", CutSupply("쓰쿠시 북쪽 군영")).On("south", CutSupply("쓰쿠시 남쪽 군영")).
		Every(300, 180, 4, Wave("쓰쿠시 북쪽 군영", "uu:4 bowman:4", "0.66,0.24"), Wave("쓰쿠시 남쪽 군영", "uu:4 bowman:4", "0.65,0.76")).
		Tip("갑주병을 앞세워 고개를 확보하고 주민을 수레에 동행시키세요. 군량이 도착하면 요새를 공략할 공성 병력이 합류합니다.",
			"북쪽과 남쪽 군영을 먼저 제거하면 증원이 멎습니다. 마지막 목표는 지휘 요새이며 이와이 개인의 처치나 민가 파괴는 요구하지 않습니다.")
	s.Ending = "전쟁은 야마토 쪽의 승리로 끝났다. 이와이의 최후는 후대 기록마다 다르게 전해진다. 이 충돌은 지역 세력의 대외 교섭과 왕권의 통합을 둘러싼 문제를 남겼다."
	c.Ms = append(c.Ms, s)
	return c
}
