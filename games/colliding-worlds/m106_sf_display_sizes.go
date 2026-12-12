package main

const sfFootDisplayMul = 1.2

func fantasyShipDisplayMul(u *UnitData) float64 {
	if u == nil || u.Cat != "ship" || u.Fly {
		return 1
	}
	su := sfUnitByID[u.ID]
	size := sfMap27ShipDisplayMul(su)
	if su != nil && v22FantasyFaction(su.f) {
		return 2 * size
	}
	return size
}

func usualFootRole(role Role) bool {
	return role >= RWorker && role <= RMedic || role == RHero || role == RLeader
}

func sfFootUnit(su *SFUnit) bool {
	if su == nil || su.U == nil || su.f == nil || su.f == sfCheatFac || su.f.Franchise == "skyframe" {
		return false
	}
	if su.U.Fly || su.U.Cat == "ship" || su.U.Spd <= 0 || su.Hover {
		return false
	}
	if v22FantasyFaction(su.f) {
		return fantasyFootUnit(su)
	}
	return scifiFootUnit(su)
}

func sfInitDisplaySizes() {
	for _, su := range sfUnitByID {
		base := sfSizeOf(su)
		size := base
		switch su.Key {
		case "kabu_pesinu", "kabu_chopper":
			size = sfSizeBase(su) * g8NavalSizeMul(su) * sfV17SizeMulBase(su)
		default:
			if su.U.Fly {
				if factor := fantasyFlightDisplayMul[su.Key]; factor > 0 {
					size *= factor
				}
			} else if sfFootUnit(su) {
				size *= sfFootDisplayMul
			}
		}
		if k := publicMirAirScale(su) * publicRealismScale(su); k != 1 {
			size *= k
			if su.U.Radius > 0 {
				su.U.Radius *= k
			}
		}
		su.displaySize = size
		su.U.SFH = su.H * size
	}
}

// publicMirAirScale: every air unit of the Mir Dragon Empire (amberhivers) is drawn about 30%
// larger, with its selection ring and collision radius (g9RadiusOf) following. Stats are unchanged.
func publicMirAirScale(su *SFUnit) float64 {
	if su != nil && su.f != nil && su.f.Key == "amberhivers" && su.U != nil && su.U.Fly {
		return 1.3
	}
	return 1
}

func sfDisplaySize(su *SFUnit) float64 {
	if su != nil && su.displaySize > 0 {
		return su.displaySize
	}
	return sfSizeOf(su)
}
