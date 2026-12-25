package main

import "math"

// This multiplier applies to the final visual model, never to the simulation,
// weapon origins, production rules or collision/selection radius.
func airDisplay41(u *SFUnit) float64 {
	if u == nil || u.U == nil || u.f == nil || u.f.Key == "amberhivers" {
		return 1
	}
	if !u.U.Fly || u.f == sfCheatFac { // summons are drawn at their listed size (m070)
		return 1
	}
	if productionLimited(nil, u.ID) {
		return .60
	}
	if u.Age >= 3 || u.Role == RCapital || u.Role == RSuper {
		return .70
	}
	return 1
}

// Softly compress extreme outliers while retaining the silhouette of each class.
func fleetScale41(u *SFUnit) float64 {
	ratio := airDisplay41(u)
	if ratio == 1 || u.U.SFH <= 0 {
		return ratio
	}
	ceiling := 8.0
	if ratio == .60 {
		ceiling = 9.5
	}
	return math.Max(ratio-.06, math.Min(ratio, ceiling/u.U.SFH))
}
