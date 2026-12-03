package main

var civBonuses58 = map[string]civBonus58{}

func publicBonus(c *CivData) civBonus58 {
	if t, ok := civTraits[c.Key]; ok {
		return traitBonus(t)
	}
	primary, exchange := publicFields(c)
	var b civBonus58
	switch primary {
	case fieldFieldwork:
		b.Personal = []string{"경작지당 식량 +48", "건설 속도 +6%"}
		b.PersonalAdd = func(p *Player) { p.Eco.FarmFood += 48; p.Eco.BuildSpeed += .06 }
	case fieldFortress:
		b.Personal = []string{"건물 체력 +6%", "주민의 운반량 +2"}
		b.PersonalAdd = func(p *Player) { p.Eco.BldHP += .06; p.Eco.CarryBonus += 2 }
	case fieldTransport:
		b.Personal = []string{"교역 속도 +8%", "선박 시야 +1"}
		b.PersonalAdd = func(p *Player) { p.Eco.TradeSpd *= 1.08; p.mod(selShip, "los", 1) }
	case fieldSupply:
		b.Personal = []string{"보병 이동 속도 +6%", "주민의 운반량 +2"}
		b.PersonalAdd = func(p *Player) { p.mul(selInf, "spd", 1.06); p.Eco.CarryBonus += 2 }
	}
	switch exchange {
	case fieldFieldwork:
		b.Team = "석재 채집 속도 +4%"
		b.ApplyTeam = func(p *Player) { p.Eco.Gather[RStone] *= 1.04 }
	case fieldFortress:
		b.Team = "보병 체력 +4%"
		b.ApplyTeam = func(p *Player) { p.mul(selInf, "hp", 1.04) }
	case fieldTransport:
		b.Team = "선박 이동 속도 +4%"
		b.ApplyTeam = func(p *Player) { p.mul(selShip, "spd", 1.04) }
	case fieldSupply:
		b.Team = "병영 생산 속도 +4%"
		b.ApplyTeam = func(p *Player) { p.Eco.TrainSpeed[BBarracks] *= 1.04 }
	}
	return b
}

// traitBonus: 문명별 특성 표(public_civtraits.go)를 보너스 묶음으로 바꾼다.
func traitBonus(t civTrait) civBonus58 {
	var b civBonus58
	for _, e := range t.Personal {
		b.Personal = append(b.Personal, e.Text)
	}
	b.Team = t.Team.Text
	personal, team := t.Personal, t.Team
	b.PersonalAdd = func(p *Player) {
		for _, e := range personal {
			e.Apply(p)
		}
	}
	b.ApplyTeam = func(p *Player) { team.Apply(p) }
	return b
}
