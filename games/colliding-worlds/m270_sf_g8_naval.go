package main

const (
	g8NavalMul               = 0.6
	g8NavalMulKabilavanguard = 0.4
)

func sfSizeOf(su *SFUnit) float64 {
	return sfSizeBase(su) * g8NavalSizeMul(su) * sfV17SizeMul(su)
}

func g8NavalWarship(su *SFUnit) bool {
	if su == nil || su.f == nil || su.f == sfCheatFac {
		return false
	}
	if su.Role == RFisher || su.Role == RTransport || su.Fly {
		return false
	}
	return int(su.Role) < len(roleTmpls) && roleTmpls[su.Role].cat == "ship"
}

func g8NavalSizeMul(su *SFUnit) float64 {
	if !g8NavalWarship(su) {
		return 1
	}
	if su.f.Key == "kabilavanguard" {
		return g8NavalMulKabilavanguard
	}
	return g8NavalMul
}
