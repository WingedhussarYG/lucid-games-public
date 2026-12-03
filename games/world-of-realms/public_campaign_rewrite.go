package main

// Each historical scenario keeps its scenario identity and original force composition.
// Supply depots provide a new optional approach to the original victory conditions.
func historicDispatch(s *Scn, chapter int) *Scn {
	for _, f := range s.Facs {
		if f.Stance != 0 || (f.Base != "town" && f.Base != "city" && f.Base != "camp" && f.Base != "fortress") {
			continue
		}
		target := "barracks"
		s.Opt("supply_post", "보급을 맡은 "+f.Name+" 거점 무력화", "destroy", f.Name, target, "1").
			On("supply_post", CutSupply(f.Name), Gift(100+float64(chapter)*10, 100, 75, 0))
		break
	}
	return s
}
