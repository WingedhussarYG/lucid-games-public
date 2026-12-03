// 문명별 공개판 특성: 강점 소개, 개인 보너스, 팀 보너스.
// 이 표는 public_civtraits 사양에서 만든다. 수치는 문명 성격(공개 설정·지역·고유 유닛)에 맞춘 독자 설계다.
package main

type civTrait struct {
	Type     string
	Personal []traitEffect
	Team     traitEffect
}

type traitEffect struct {
	Text  string
	Apply func(*Player)
}

func noTrait(*Player) {}

var civTraits = map[string]civTrait{
	"england": {Type: "강점: 장궁·양모 교역", Personal: []traitEffect{
		{"궁병 원거리 방어 +1", func(p *Player) { p.mod(selArcher, "pa", 1) }},
		{"교역 수익 +8%", func(p *Player) { p.Eco.TradeIncome += 0.08 }},
	}, Team: traitEffect{"궁병 시야 +1", func(p *Player) { p.mod(selArcher, "los", 1) }}},
	"eastrome": {Type: "강점: 성곽·해상 화공", Personal: []traitEffect{
		{"전투선 체력 +8%", func(p *Player) { p.mul(selWarship60, "hp", 1.08) }},
		{"석벽 건설 비용 -12%", func(p *Player) { p.Eco.BldCost[BWall] = teamMul58(p.Eco.BldCost[BWall]) * 0.88 }},
	}, Team: traitEffect{"연구 비용 -4%", func(p *Player) { p.Eco.TechCost = teamMul58(p.Eco.TechCost) * 0.96 }}},
	"gaels": {Type: "강점: 씨족 보병·목축", Personal: []traitEffect{
		{"보병 근접 방어 +1", func(p *Player) { p.mod(selInf, "ma", 1) }},
		{"식량 채집 속도 +5%", func(p *Player) { p.Eco.Gather[RFood] *= 1.05 }},
	}, Team: traitEffect{"주민 이동 속도 +4%", func(p *Player) { p.mul(selVil, "spd", 1.04) }}},
	"zhongyuan": {Type: "강점: 관료제·쇠뇌", Personal: []traitEffect{
		{"궁병 비용 -6%", func(p *Player) { p.mul(selArcher, "cost", 0.94) }},
		{"연구 속도 +8%", func(p *Player) { p.Eco.ResearchSpd = teamMul58(p.Eco.ResearchSpd) * 1.08 }},
	}, Team: traitEffect{"건설 속도 +4%", func(p *Player) { p.Eco.BuildSpeed += 0.04 }}},
	"francia": {Type: "강점: 중기병·수도원", Personal: []traitEffect{
		{"기병 근접 방어 +1", func(p *Player) { p.mod(selCav, "ma", 1) }},
		{"유물 금 생산 +15%", func(p *Player) { p.Eco.RelicGold += 0.15 }},
	}, Team: traitEffect{"수도사 이동 속도 +5%", func(p *Player) { p.mul(selMonk, "spd", 1.05) }}},
	"gothia": {Type: "강점: 이동 전쟁·귀족 기병", Personal: []traitEffect{
		{"기병 체력 +6%", func(p *Player) { p.mul(selCav, "hp", 1.06) }},
		{"주민의 운반량 +2", func(p *Player) { p.Eco.CarryBonus += 2 }},
	}, Team: traitEffect{"보병 이동 속도 +4%", func(p *Player) { p.mul(selInf, "spd", 1.04) }}},
	"nihon": {Type: "강점: 무가·성곽", Personal: []traitEffect{
		{"보병 체력 +6%", func(p *Player) { p.mul(selInf, "hp", 1.06) }},
		{"요새 건설 비용 -10%", func(p *Player) { p.Eco.BldCost[BCastle] = teamMul58(p.Eco.BldCost[BCastle]) * 0.9 }},
	}, Team: traitEffect{"석재 채집 속도 +4%", func(p *Player) { p.Eco.Gather[RStone] *= 1.04 }}},
	"ulus": {Type: "강점: 기마 궁술·역참", Personal: []traitEffect{
		{"기마 궁병 체력 +6%", func(p *Player) { p.mul(selCavArc, "hp", 1.06) }},
		{"교역 속도 +8%", func(p *Player) { p.Eco.TradeSpd *= 1.08 }},
	}, Team: traitEffect{"기마 궁병 이동 속도 +4%", func(p *Player) { p.mul(selCavArc, "spd", 1.04) }}},
	"eranshahr": {Type: "강점: 왕도·코끼리", Personal: []traitEffect{
		{"코끼리 부대 비용 -6%", func(p *Player) { p.mul(selEle, "cost", 0.94) }},
		{"경작지당 식량 +48", func(p *Player) { p.Eco.FarmFood += 48 }},
	}, Team: traitEffect{"교역 속도 +4%", func(p *Player) { p.Eco.TradeSpd *= 1.04 }}},
	"caliphate": {Type: "강점: 낙타 부대·학문", Personal: []traitEffect{
		{"낙타병 체력 +6%", func(p *Player) { p.mul(selCamel, "hp", 1.06) }},
		{"연구 비용 -6%", func(p *Player) { p.Eco.TechCost = teamMul58(p.Eco.TechCost) * 0.94 }},
	}, Team: traitEffect{"교역 수익 +4%", func(p *Player) { p.Eco.TradeIncome += 0.04 }}},
	"reich": {Type: "강점: 수도회·자유 도시", Personal: []traitEffect{
		{"보병 원거리 방어 +1", func(p *Player) { p.mod(selInf, "pa", 1) }},
		{"건물 체력 +6%", func(p *Player) { p.Eco.BldHP += 0.06 }},
	}, Team: traitEffect{"금 채집 속도 +4%", func(p *Player) { p.Eco.Gather[RGold] *= 1.04 }}},
	"osman": {Type: "강점: 화약·상비군", Personal: []traitEffect{
		{"화약 유닛 비용 -6%", func(p *Player) { p.mul(selGun, "cost", 0.94) }},
		{"공성 무기 체력 +8%", func(p *Player) { p.mul(selSiege, "hp", 1.08) }},
	}, Team: traitEffect{"건설 속도 +4%", func(p *Player) { p.Eco.BuildSpeed += 0.04 }}},
	"norse": {Type: "강점: 장선·약탈", Personal: []traitEffect{
		{"전투선 이동 속도 +6%", func(p *Player) { p.mul(selWarship60, "spd", 1.06) }},
		{"나무 채집 속도 +5%", func(p *Player) { p.Eco.Gather[RWood] *= 1.05 }},
	}, Team: traitEffect{"선착장 생산 속도 +4%", func(p *Player) { p.Eco.TrainSpeed[BDock] = teamMul58(p.Eco.TrainSpeed[BDock]) * 1.04 }}},
	"mexica": {Type: "강점: 치남파 농경·전사 계급", Personal: []traitEffect{
		{"경작지당 식량 +48", func(p *Player) { p.Eco.FarmFood += 48 }},
		{"보병 체력 +5%", func(p *Player) { p.mul(selInf, "hp", 1.05) }},
	}, Team: traitEffect{"식량 채집 속도 +4%", func(p *Player) { p.Eco.Gather[RFood] *= 1.04 }}},
	"hunnic": {Type: "강점: 기마 약탈·공납", Personal: []traitEffect{
		{"기병 이동 속도 +5%", func(p *Player) { p.mul(selCav, "spd", 1.05) }},
		{"금 채집 속도 +5%", func(p *Player) { p.Eco.Gather[RGold] *= 1.05 }},
	}, Team: traitEffect{"척후 기병 체력 +5%", func(p *Player) { p.mul(selScout, "hp", 1.05) }}},
	"haedong": {Type: "강점: 판옥선·산성", Personal: []traitEffect{
		{"전투선 원거리 방어 +1", func(p *Player) { p.mod(selWarship60, "pa", 1) }},
		{"화약 유닛 공격력 +1", func(p *Player) { p.mod(selGun, "atk", 1) }},
	}, Team: traitEffect{"연구 속도 +4%", func(p *Player) { p.Eco.ResearchSpd = teamMul58(p.Eco.ResearchSpd) * 1.04 }}},
	"maya_cities": {Type: "강점: 도시 국가·궁병", Personal: []traitEffect{
		{"궁병 체력 +6%", func(p *Player) { p.mul(selArcher, "hp", 1.06) }},
		{"석재 채집 속도 +6%", func(p *Player) { p.Eco.Gather[RStone] *= 1.06 }},
	}, Team: traitEffect{"건설 속도 +4%", func(p *Player) { p.Eco.BuildSpeed += 0.04 }}},
	"castile": {Type: "강점: 원정·항해", Personal: []traitEffect{
		{"기병 공격력 +1", func(p *Player) { p.mod(selCav, "atk", 1) }},
		{"선박 시야 +2", func(p *Player) { p.mod(selShip, "los", 2) }},
	}, Team: traitEffect{"교역 속도 +4%", func(p *Player) { p.Eco.TradeSpd *= 1.04 }}},
	"tawantin": {Type: "강점: 계단식 농지·왕도", Personal: []traitEffect{
		{"경작지당 식량 +48", func(p *Player) { p.Eco.FarmFood += 48 }},
		{"보병 이동 속도 +6%", func(p *Player) { p.mul(selInf, "spd", 1.06) }},
	}, Team: traitEffect{"석재 채집 속도 +4%", func(p *Player) { p.Eco.Gather[RStone] *= 1.04 }}},
	"hindsultan": {Type: "강점: 코끼리·기병", Personal: []traitEffect{
		{"코끼리 부대 체력 +6%", func(p *Player) { p.mul(selEle, "hp", 1.06) }},
		{"기병 비용 -6%", func(p *Player) { p.mul(selCav, "cost", 0.94) }},
	}, Team: traitEffect{"금 채집 속도 +4%", func(p *Player) { p.Eco.Gather[RGold] *= 1.04 }}},
	"comuni": {Type: "강점: 금융·용병", Personal: []traitEffect{
		{"교역 수익 +10%", func(p *Player) { p.Eco.TradeIncome += 0.1 }},
		{"궁병 비용 -6%", func(p *Player) { p.mul(selArcher, "cost", 0.94) }},
	}, Team: traitEffect{"선착장 건설 비용 -8%", func(p *Player) { p.Eco.BldCost[BDock] = teamMul58(p.Eco.BldCost[BDock]) * 0.92 }}},
	"hungary": {Type: "강점: 경기병·금광", Personal: []traitEffect{
		{"기병 이동 속도 +5%", func(p *Player) { p.mul(selCav, "spd", 1.05) }},
		{"금 채집 속도 +6%", func(p *Player) { p.Eco.Gather[RGold] *= 1.06 }},
	}, Team: traitEffect{"기마 궁병 체력 +4%", func(p *Player) { p.mul(selCavArc, "hp", 1.04) }}},
	"slavia": {Type: "강점: 삼림 개척·친위대", Personal: []traitEffect{
		{"나무 채집 속도 +6%", func(p *Player) { p.Eco.Gather[RWood] *= 1.06 }},
		{"기병 체력 +5%", func(p *Player) { p.mul(selCav, "hp", 1.05) }},
	}, Team: traitEffect{"민가 건설 비용 -10%", func(p *Player) { p.Eco.BldCost[BHouse] = teamMul58(p.Eco.BldCost[BHouse]) * 0.9 }}},
	"maghreb": {Type: "강점: 사하라 교역·낙타 부대", Personal: []traitEffect{
		{"교역 속도 +8%", func(p *Player) { p.Eco.TradeSpd *= 1.08 }},
		{"낙타병 비용 -6%", func(p *Player) { p.mul(selCamel, "cost", 0.94) }},
	}, Team: traitEffect{"낙타병 시야 +1", func(p *Player) { p.mod(selCamel, "los", 1) }}},
	"abyssinia": {Type: "강점: 고원 교회·보병", Personal: []traitEffect{
		{"수도사 체력 +8%", func(p *Player) { p.mul(selMonk, "hp", 1.08) }},
		{"보병 근접 방어 +1", func(p *Player) { p.mod(selInf, "ma", 1) }},
	}, Team: traitEffect{"석재 채집 속도 +4%", func(p *Player) { p.Eco.Gather[RStone] *= 1.04 }}},
	"manden": {Type: "강점: 황금 교역·학문", Personal: []traitEffect{
		{"금 채집 속도 +6%", func(p *Player) { p.Eco.Gather[RGold] *= 1.06 }},
		{"교역 수익 +8%", func(p *Player) { p.Eco.TradeIncome += 0.08 }},
	}, Team: traitEffect{"연구 비용 -4%", func(p *Player) { p.Eco.TechCost = teamMul58(p.Eco.TechCost) * 0.96 }}},
	"portugal": {Type: "강점: 대항해·화포", Personal: []traitEffect{
		{"선박 이동 속도 +5%", func(p *Player) { p.mul(selShip, "spd", 1.05) }},
		{"전투선 공격력 +1", func(p *Player) { p.mod(selWarship60, "atk", 1) }},
	}, Team: traitEffect{"교역 수익 +4%", func(p *Player) { p.Eco.TradeIncome += 0.04 }}},
	"irrawaddy": {Type: "강점: 강변 왕국·기마 유격", Personal: []traitEffect{
		{"기병 원거리 방어 +1", func(p *Player) { p.mod(selCav, "pa", 1) }},
		{"경작지당 식량 +48", func(p *Player) { p.Eco.FarmFood += 48 }},
	}, Team: traitEffect{"수도원 생산 속도 +4%", func(p *Player) { p.Eco.TrainSpeed[BMonastery] = teamMul58(p.Eco.TrainSpeed[BMonastery]) * 1.04 }}},
	"angkor_realm": {Type: "강점: 저수지 농경·코끼리", Personal: []traitEffect{
		{"경작지당 식량 +60", func(p *Player) { p.Eco.FarmFood += 60 }},
		{"건설 속도 +8%", func(p *Player) { p.Eco.BuildSpeed += 0.08 }},
	}, Team: traitEffect{"식량 채집 속도 +4%", func(p *Player) { p.Eco.Gather[RFood] *= 1.04 }}},
	"nusantara": {Type: "강점: 해상 교역·군항", Personal: []traitEffect{
		{"교역 수익 +8%", func(p *Player) { p.Eco.TradeIncome += 0.08 }},
		{"고깃배 작업 속도 +8%", func(p *Player) { p.Eco.FishMul = teamMul58(p.Eco.FishMul) * 1.08 }},
	}, Team: traitEffect{"전투선 체력 +4%", func(p *Player) { p.mul(selWarship60, "hp", 1.04) }}},
	"daiviet": {Type: "강점: 유격전·방패 궁병", Personal: []traitEffect{
		{"궁병 근접 방어 +1", func(p *Player) { p.mod(selArcher, "ma", 1) }},
		{"보병 이동 속도 +5%", func(p *Player) { p.mul(selInf, "spd", 1.05) }},
	}, Team: traitEffect{"나무 채집 속도 +4%", func(p *Player) { p.Eco.Gather[RWood] *= 1.04 }}},
	"bulgaria": {Type: "강점: 기마 귀족·성채", Personal: []traitEffect{
		{"기병 원거리 방어 +1", func(p *Player) { p.mod(selCav, "pa", 1) }},
		{"석벽 건설 비용 -10%", func(p *Player) { p.Eco.BldCost[BWall] = teamMul58(p.Eco.BldCost[BWall]) * 0.9 }},
	}, Team: traitEffect{"보병 체력 +4%", func(p *Player) { p.mul(selInf, "hp", 1.04) }}},
	"kipchaks": {Type: "강점: 유목·기마 궁술", Personal: []traitEffect{
		{"기마 궁병 원거리 방어 +1", func(p *Player) { p.mod(selCavArc, "pa", 1) }},
		{"식량 채집 속도 +5%", func(p *Player) { p.Eco.Gather[RFood] *= 1.05 }},
	}, Team: traitEffect{"기병 체력 +4%", func(p *Player) { p.mul(selCav, "hp", 1.04) }}},
	"lithuania": {Type: "강점: 삼림 요새·기병", Personal: []traitEffect{
		{"창병 체력 +8%", func(p *Player) { p.mul(selSpear, "hp", 1.08) }},
		{"나무 채집 속도 +5%", func(p *Player) { p.Eco.Gather[RWood] *= 1.05 }},
	}, Team: traitEffect{"기병 이동 속도 +4%", func(p *Player) { p.mul(selCav, "spd", 1.04) }}},
	"timurid": {Type: "강점: 정복전·대건축", Personal: []traitEffect{
		{"공성 무기 체력 +8%", func(p *Player) { p.mul(selSiege, "hp", 1.08) }},
		{"건설 속도 +8%", func(p *Player) { p.Eco.BuildSpeed += 0.08 }},
	}, Team: traitEffect{"석재 채집 속도 +4%", func(p *Player) { p.Eco.Gather[RStone] *= 1.04 }}},
	"burgundy": {Type: "강점: 기사단·직물 교역", Personal: []traitEffect{
		{"기병 공격력 +1", func(p *Player) { p.mod(selCav, "atk", 1) }},
		{"교역 수익 +8%", func(p *Player) { p.Eco.TradeIncome += 0.08 }},
	}, Team: traitEffect{"금 채집 속도 +4%", func(p *Player) { p.Eco.Gather[RGold] *= 1.04 }}},
	"sicily": {Type: "강점: 노르만 성곽·혼합 문화", Personal: []traitEffect{
		{"연구 비용 -6%", func(p *Player) { p.Eco.TechCost = teamMul58(p.Eco.TechCost) * 0.94 }},
		{"보병 원거리 방어 +1", func(p *Player) { p.mod(selInf, "pa", 1) }},
	}, Team: traitEffect{"선착장 생산 속도 +4%", func(p *Player) { p.Eco.TrainSpeed[BDock] = teamMul58(p.Eco.TrainSpeed[BDock]) * 1.04 }}},
	"bohemia": {Type: "강점: 수레 진지·광산", Personal: []traitEffect{
		{"화약 유닛 원거리 방어 +1", func(p *Player) { p.mod(selGun, "pa", 1) }},
		{"건물 체력 +6%", func(p *Player) { p.Eco.BldHP += 0.06 }},
	}, Team: traitEffect{"화약 유닛 시야 +1", func(p *Player) { p.mod(selGun, "los", 1) }}},
	"poland": {Type: "강점: 날개 창기병·장원 농업", Personal: []traitEffect{
		{"기병 체력 +5%", func(p *Player) { p.mul(selCav, "hp", 1.05) }},
		{"주민 체력 +10%", func(p *Player) { p.mul(selVil, "hp", 1.1) }},
	}, Team: traitEffect{"기마 훈련장 생산 속도 +4%", func(p *Player) { p.Eco.TrainSpeed[BStable] = teamMul58(p.Eco.TrainSpeed[BStable]) * 1.04 }}},
	"bengal": {Type: "강점: 삼각주·하천 선단", Personal: []traitEffect{
		{"고깃배 작업 속도 +8%", func(p *Player) { p.Eco.FishMul = teamMul58(p.Eco.FishMul) * 1.08 }},
		{"코끼리 부대 원거리 방어 +1", func(p *Player) { p.mod(selEle, "pa", 1) }},
	}, Team: traitEffect{"경작지당 식량 +20", func(p *Player) { p.Eco.FarmFood += 20 }}},
	"tamil": {Type: "강점: 대양 원정·사원", Personal: []traitEffect{
		{"전투선 체력 +8%", func(p *Player) { p.mul(selWarship60, "hp", 1.08) }},
		{"석재 채집 속도 +6%", func(p *Player) { p.Eco.Gather[RStone] *= 1.06 }},
	}, Team: traitEffect{"선박 이동 속도 +4%", func(p *Player) { p.mul(selShip, "spd", 1.04) }}},
	"rajput": {Type: "강점: 무사 귀족·산성", Personal: []traitEffect{
		{"기병 체력 +6%", func(p *Player) { p.mul(selCav, "hp", 1.06) }},
		{"정찰 기병 대신 낙타 척후로 시작하고, 연맹기에 낙타병 첫 개량을 무료로 받습니다", noTrait},
	}, Team: traitEffect{"기병 시야 +1", func(p *Player) { p.mod(selCav, "los", 1) }}},
	"roma": {Type: "강점: 군단·도로", Personal: []traitEffect{
		{"보병 원거리 방어 +1", func(p *Player) { p.mod(selInf, "pa", 1) }},
		{"건설 속도 +8%", func(p *Player) { p.Eco.BuildSpeed += 0.08 }},
	}, Team: traitEffect{"공성 무기 체력 +4%", func(p *Player) { p.mul(selSiege, "hp", 1.04) }}},
	"armenia": {Type: "강점: 산악 요새·교회", Personal: []traitEffect{
		{"수도사 비용 -10%", func(p *Player) { p.mul(selMonk, "cost", 0.9) }},
		{"보병 체력 +5%", func(p *Player) { p.mul(selInf, "hp", 1.05) }},
	}, Team: traitEffect{"석재 채집 속도 +4%", func(p *Player) { p.Eco.Gather[RStone] *= 1.04 }}},
	"georgia": {Type: "강점: 산악 기병·수도원", Personal: []traitEffect{
		{"기병 시야 +2", func(p *Player) { p.mod(selCav, "los", 2) }},
		{"짐수레(이동식 자원 하차 지점) 1대로 시작하고 벌목·채굴 연구는 중심 회당에서 합니다", noTrait},
	}, Team: traitEffect{"주민 체력 +5%", func(p *Player) { p.mul(selVil, "hp", 1.05) }}},
	"jurchen_jin": {Type: "강점: 철기병·화약", Personal: []traitEffect{
		{"기병 근접 방어 +1", func(p *Player) { p.mod(selCav, "ma", 1) }},
		{"화약 유닛 비용 -6%", func(p *Player) { p.mul(selGun, "cost", 0.94) }},
	}, Team: traitEffect{"기마 훈련장 생산 속도 +4%", func(p *Player) { p.Eco.TrainSpeed[BStable] = teamMul58(p.Eco.TrainSpeed[BStable]) * 1.04 }}},
	"khitan_liao": {Type: "강점: 이원 통치·유목", Personal: []traitEffect{
		{"식량 채집 속도 +5%", func(p *Player) { p.Eco.Gather[RFood] *= 1.05 }},
		{"기병 생산 시간 -6%", func(p *Player) { p.mul(selCav, "time", 0.94) }},
	}, Team: traitEffect{"경작지당 식량 +20", func(p *Player) { p.Eco.FarmFood += 20 }}},
	"shuhan": {Type: "강점: 쇠뇌·산악 방어", Personal: []traitEffect{
		{"궁병 공격력 +1", func(p *Player) { p.mod(selArcher, "atk", 1) }},
		{"건물 체력 +6%", func(p *Player) { p.Eco.BldHP += 0.06 }},
	}, Team: traitEffect{"보병 체력 +4%", func(p *Player) { p.mul(selInf, "hp", 1.04) }}},
	"caowei": {Type: "강점: 둔전·기병", Personal: []traitEffect{
		{"경작지당 식량 +48", func(p *Player) { p.Eco.FarmFood += 48 }},
		{"기병 체력 +5%", func(p *Player) { p.mul(selCav, "hp", 1.05) }},
	}, Team: traitEffect{"식량 채집 속도 +4%", func(p *Player) { p.Eco.Gather[RFood] *= 1.04 }}},
	"dongwu": {Type: "강점: 장강 수군·화공", Personal: []traitEffect{
		{"전투선 이동 속도 +6%", func(p *Player) { p.mul(selWarship60, "spd", 1.06) }},
		{"고깃배 작업 속도 +6%", func(p *Player) { p.Eco.FishMul = teamMul58(p.Eco.FishMul) * 1.06 }},
	}, Team: traitEffect{"선착장 생산 속도 +4%", func(p *Player) { p.Eco.TrainSpeed[BDock] = teamMul58(p.Eco.TrainSpeed[BDock]) * 1.04 }}},
	"arauco": {Type: "강점: 기마 저항·산림", Personal: []traitEffect{
		{"기병 이동 속도 +5%", func(p *Player) { p.mul(selCav, "spd", 1.05) }},
		{"나무 채집 속도 +5%", func(p *Player) { p.Eco.Gather[RWood] *= 1.05 }},
	}, Team: traitEffect{"보병 시야 +1", func(p *Player) { p.mod(selInf, "los", 1) }}},
	"zipa": {Type: "강점: 금세공·소금 교역", Personal: []traitEffect{
		{"금 채집 속도 +6%", func(p *Player) { p.Eco.Gather[RGold] *= 1.06 }},
		{"교역 수익 +8%", func(p *Player) { p.Eco.TradeIncome += 0.08 }},
	}, Team: traitEffect{"수도사 체력 +5%", func(p *Player) { p.mul(selMonk, "hp", 1.05) }}},
	"tupinamba": {Type: "강점: 숲 마을·카누", Personal: []traitEffect{
		{"나무 채집 속도 +5%", func(p *Player) { p.Eco.Gather[RWood] *= 1.05 }},
		{"방앗간 대신 산간 마을터: 모든 자원을 받고 주민 10명이 주둔합니다", noTrait},
	}, Team: traitEffect{"고깃배 작업 속도 +4%", func(p *Player) { p.Eco.FishMul = teamMul58(p.Eco.FishMul) * 1.04 }}},
	"denmark": {Type: "강점: 북해 제국·도끼 수행병", Personal: []traitEffect{
		{"보병 공격력 +1", func(p *Player) { p.mod(selInf, "atk", 1) }},
		{"선박 체력 +6%", func(p *Player) { p.mul(selShip, "hp", 1.06) }},
	}, Team: traitEffect{"나무 채집 속도 +4%", func(p *Player) { p.Eco.Gather[RWood] *= 1.04 }}},
	"heptarchy": {Type: "강점: 방패벽·성읍", Personal: []traitEffect{
		{"보병 원거리 방어 +1", func(p *Player) { p.mod(selInf, "pa", 1) }},
		{"민가 건설 비용 -10%", func(p *Player) { p.Eco.BldCost[BHouse] = teamMul58(p.Eco.BldCost[BHouse]) * 0.9 }},
	}, Team: traitEffect{"건물 체력 +4%", func(p *Player) { p.Eco.BldHP += 0.04 }}},
	"rusnorse": {Type: "강점: 강길 교역·방패벽", Personal: []traitEffect{
		{"교역 속도 +8%", func(p *Player) { p.Eco.TradeSpd *= 1.08 }},
		{"보병 체력 +5%", func(p *Player) { p.mul(selInf, "hp", 1.05) }},
	}, Team: traitEffect{"선박 시야 +1", func(p *Player) { p.mod(selShip, "los", 1) }}},
	"achaemenid": {Type: "강점: 왕도·불사 부대", Personal: []traitEffect{
		{"교역 속도 +8%", func(p *Player) { p.Eco.TradeSpd *= 1.08 }},
		{"보병 근접 방어 +1", func(p *Player) { p.mod(selInf, "ma", 1) }},
	}, Team: traitEffect{"기병 시야 +1", func(p *Player) { p.mod(selCav, "los", 1) }}},
	"athens": {Type: "강점: 해상 동맹·학문", Personal: []traitEffect{
		{"전투선 공격력 +1", func(p *Player) { p.mod(selWarship60, "atk", 1) }},
		{"연구 속도 +8%", func(p *Player) { p.Eco.ResearchSpd = teamMul58(p.Eco.ResearchSpd) * 1.08 }},
	}, Team: traitEffect{"교역 수익 +4%", func(p *Player) { p.Eco.TradeIncome += 0.04 }}},
	"lakedaimon": {Type: "강점: 중장 보병·군사 교육", Personal: []traitEffect{
		{"보병 체력 +6%", func(p *Player) { p.mul(selInf, "hp", 1.06) }},
		{"보병 훈련장 생산 속도 +8%", func(p *Player) { p.Eco.TrainSpeed[BBarracks] = teamMul58(p.Eco.TrainSpeed[BBarracks]) * 1.08 }},
	}, Team: traitEffect{"창병 체력 +5%", func(p *Player) { p.mul(selSpear, "hp", 1.05) }}},
	"makedon": {Type: "강점: 기병 돌격·장창", Personal: []traitEffect{
		{"기병 공격력 +1", func(p *Player) { p.mod(selCav, "atk", 1) }},
		{"창병 비용 -6%", func(p *Player) { p.mul(selSpear, "cost", 0.94) }},
	}, Team: traitEffect{"기마 훈련장 생산 속도 +4%", func(p *Player) { p.Eco.TrainSpeed[BStable] = teamMul58(p.Eco.TrainSpeed[BStable]) * 1.04 }}},
	"thracia": {Type: "강점: 산악 전사·금속 세공", Personal: []traitEffect{
		{"보병 공격력 +1", func(p *Player) { p.mod(selInf, "atk", 1) }},
		{"금 채집 속도 +5%", func(p *Player) { p.Eco.Gather[RGold] *= 1.05 }},
	}, Team: traitEffect{"척후 기병 이동 속도 +5%", func(p *Player) { p.mul(selScout, "spd", 1.05) }}},
	"paurava": {Type: "강점: 전투 코끼리·강변 농경", Personal: []traitEffect{
		{"코끼리 부대 체력 +6%", func(p *Player) { p.mul(selEle, "hp", 1.06) }},
		{"경작지당 식량 +48", func(p *Player) { p.Eco.FarmFood += 48 }},
	}, Team: traitEffect{"코끼리 부대 시야 +1", func(p *Player) { p.mod(selEle, "los", 1) }}},
	"ashur": {Type: "강점: 공성전·궁병", Personal: []traitEffect{
		{"공성 무기 체력 +8%", func(p *Player) { p.mul(selSiege, "hp", 1.08) }},
		{"궁병 원거리 방어 +1", func(p *Player) { p.mod(selArcher, "pa", 1) }},
	}, Team: traitEffect{"궁병 시야 +1", func(p *Player) { p.mod(selArcher, "los", 1) }}},
	"babylon": {Type: "강점: 성벽 도시·천문", Personal: []traitEffect{
		{"석벽 건설 비용 -12%", func(p *Player) { p.Eco.BldCost[BWall] = teamMul58(p.Eco.BldCost[BWall]) * 0.88 }},
		{"연구 비용 -6%", func(p *Player) { p.Eco.TechCost = teamMul58(p.Eco.TechCost) * 0.94 }},
	}, Team: traitEffect{"건물 체력 +4%", func(p *Player) { p.Eco.BldHP += 0.04 }}},
	"carthage": {Type: "강점: 상선단·용병", Personal: []traitEffect{
		{"교역 수익 +10%", func(p *Player) { p.Eco.TradeIncome += 0.1 }},
		{"전투선 체력 +6%", func(p *Player) { p.mul(selWarship60, "hp", 1.06) }},
	}, Team: traitEffect{"선착장 건설 비용 -8%", func(p *Player) { p.Eco.BldCost[BDock] = teamMul58(p.Eco.BldCost[BDock]) * 0.92 }}},
	"gojoseon": {Type: "강점: 청동기·고인돌", Personal: []traitEffect{
		{"보병 근접 방어 +1", func(p *Player) { p.mod(selInf, "ma", 1) }},
		{"석재 채집 속도 +6%", func(p *Player) { p.Eco.Gather[RStone] *= 1.06 }},
	}, Team: traitEffect{"주민 체력 +5%", func(p *Player) { p.mul(selVil, "hp", 1.05) }}},
	"kemet": {Type: "강점: 나일 농경·석조 건축", Personal: []traitEffect{
		{"경작지당 식량 +48", func(p *Player) { p.Eco.FarmFood += 48 }},
		{"석재 채집 속도 +6%", func(p *Player) { p.Eco.Gather[RStone] *= 1.06 }},
	}, Team: traitEffect{"수도사 체력 +5%", func(p *Player) { p.mul(selMonk, "hp", 1.05) }}},
	"hellas": {Type: "강점: 폴리스 연합·중장 보병", Personal: []traitEffect{
		{"창병 체력 +8%", func(p *Player) { p.mul(selSpear, "hp", 1.08) }},
		{"선박 시야 +2", func(p *Player) { p.mod(selShip, "los", 2) }},
	}, Team: traitEffect{"보병 시야 +1", func(p *Player) { p.mod(selInf, "los", 1) }}},
	"hatti": {Type: "강점: 전차·철기", Personal: []traitEffect{
		{"기병 체력 +6%", func(p *Player) { p.mul(selCav, "hp", 1.06) }},
		{"석벽 건설 비용 -10%", func(p *Player) { p.Eco.BldCost[BWall] = teamMul58(p.Eco.BldCost[BWall]) * 0.9 }},
	}, Team: traitEffect{"기마 훈련장 생산 속도 +4%", func(p *Player) { p.Eco.TrainSpeed[BStable] = teamMul58(p.Eco.TrainSpeed[BStable]) * 1.04 }}},
	"aulac": {Type: "강점: 쇠뇌·청동 북", Personal: []traitEffect{
		{"궁병 공격력 +1", func(p *Player) { p.mod(selArcher, "atk", 1) }},
		{"경작지당 식량 +40", func(p *Player) { p.Eco.FarmFood += 40 }},
	}, Team: traitEffect{"나무 채집 속도 +4%", func(p *Player) { p.Eco.Gather[RWood] *= 1.04 }}},
	"knossos": {Type: "강점: 해상 궁전·교역", Personal: []traitEffect{
		{"교역 속도 +8%", func(p *Player) { p.Eco.TradeSpd *= 1.08 }},
		{"고깃배 작업 속도 +8%", func(p *Player) { p.Eco.FishMul = teamMul58(p.Eco.FishMul) * 1.08 }},
	}, Team: traitEffect{"전투선 이동 속도 +4%", func(p *Player) { p.mul(selWarship60, "spd", 1.04) }}},
	"palmyra": {Type: "강점: 대상 교역·낙타 부대", Personal: []traitEffect{
		{"교역 수익 +10%", func(p *Player) { p.Eco.TradeIncome += 0.1 }},
		{"낙타병 체력 +6%", func(p *Player) { p.mul(selCamel, "hp", 1.06) }},
	}, Team: traitEffect{"교역 속도 +4%", func(p *Player) { p.Eco.TradeSpd *= 1.04 }}},
	"phoenicia": {Type: "강점: 원양 교역·자주 염료", Personal: []traitEffect{
		{"교역 수익 +8%", func(p *Player) { p.Eco.TradeIncome += 0.08 }},
		{"선박 이동 속도 +5%", func(p *Player) { p.mul(selShip, "spd", 1.05) }},
	}, Team: traitEffect{"전투선 체력 +4%", func(p *Player) { p.mul(selWarship60, "hp", 1.04) }}},
	"yinshang": {Type: "강점: 청동 의례·갑골", Personal: []traitEffect{
		{"연구 속도 +8%", func(p *Player) { p.Eco.ResearchSpd = teamMul58(p.Eco.ResearchSpd) * 1.08 }},
		{"보병 체력 +5%", func(p *Player) { p.mul(selInf, "hp", 1.05) }},
	}, Team: traitEffect{"건설 속도 +4%", func(p *Player) { p.Eco.BuildSpeed += 0.04 }}},
	"sumer": {Type: "강점: 관개 농경·전투 수레", Personal: []traitEffect{
		{"기병 원거리 방어 +1", func(p *Player) { p.mod(selCav, "pa", 1) }},
		{"건설 속도 +8%", func(p *Player) { p.Eco.BuildSpeed += 0.08 }},
	}, Team: traitEffect{"연구 비용 -4%", func(p *Player) { p.Eco.TechCost = teamMul58(p.Eco.TechCost) * 0.96 }}},
	"yamato_court": {Type: "강점: 고분·수군", Personal: []traitEffect{
		{"보병 체력 +6%", func(p *Player) { p.mul(selInf, "hp", 1.06) }},
		{"고깃배 작업 속도 +6%", func(p *Player) { p.Eco.FishMul = teamMul58(p.Eco.FishMul) * 1.06 }},
		{"기병·척후 기병·기마 궁병은 마지막 시대부터 생산", noTrait},
	}, Team: traitEffect{"보병 시야 +1", noTrait}},
	"siam_realm": {Type: "강점: 코끼리·경제", Personal: []traitEffect{
		{"방앗간·경작지·중심 회당의 나무 비용을 같은 양의 식량으로 냅니다", noTrait},
		{"코끼리 부대 원거리 방어 +1", func(p *Player) { p.mod(selEle, "pa", 1) }},
	}, Team: traitEffect{"고깃배 작업 속도 +10%", noTrait}},
	"goguryeo": {Type: "강점: 기병·산성", Personal: []traitEffect{
		{"기병 갑옷 연구 3종 비용 -15%", noTrait},
		{"기병 체력 +5%", func(p *Player) { p.mul(selCav, "hp", 1.05) }},
	}, Team: traitEffect{"석재 채집 속도 +4%", func(p *Player) { p.Eco.Gather[RStone] *= 1.04 }}},
	"baekje": {Type: "강점: 해상 교역·수군", Personal: []traitEffect{
		{"교역 수익 +8%", func(p *Player) { p.Eco.TradeIncome += 0.08 }},
		{"선박 이동 속도 +5%", func(p *Player) { p.mul(selShip, "spd", 1.05) }},
	}, Team: traitEffect{"연구 속도 +4%", func(p *Player) { p.Eco.ResearchSpd = teamMul58(p.Eco.ResearchSpd) * 1.04 }}},
	"silla": {Type: "강점: 쇠뇌·방어", Personal: []traitEffect{
		{"석벽·성문·망루·목책 건설 속도 +15%", noTrait},
		{"궁병 공격력 +1", func(p *Player) { p.mod(selArcher, "atk", 1) }},
	}, Team: traitEffect{"금 채집 속도 +4%", func(p *Player) { p.Eco.Gather[RGold] *= 1.04 }}},
}
