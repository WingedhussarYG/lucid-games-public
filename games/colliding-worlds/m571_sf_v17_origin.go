package main

func sfV17AbilityOrigin(a *SFAbility) string {
	if a == nil {
		return ""
	}
	return a.Orig
}
