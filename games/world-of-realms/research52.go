package main

func tributeCost(p *Player) float64 {
	if p.Techs[17] || ancT(p, 30) {
		return 100
	}
	if p.Techs[23] {
		return 120
	}
	return 125
}
func marketFee(p *Player) float64 {
	if p.Techs[15] {
		return 0.15
	}
	return 0.3
}
