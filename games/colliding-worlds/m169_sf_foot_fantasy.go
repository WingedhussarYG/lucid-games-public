package main

func fantasyFootUnit(su *SFUnit) bool {

	if look, ok := qfAHLooks[su.Key]; ok {
		switch look.Kind {
		case "wolf":
			return look.Race == "elemental"
		case "rifle", "totem", "mortar", "bear", "boar", "sheep":
			return true
		case "horse", "vafanaz", "nagobiz", "raptor", "alchemist", "gitugev",
			"water", "fire", "lava", "adderward", "healward":
			return false
		}

		return usualFootRole(su.Role)
	}

	if shape, ok := reseLooks[su.Key]; ok {
		return flgIsFigure(shape) || shape == "ent" || shape == "zufuran" || shape == "sheep"
	}
	if shape, ok := mavaShapes[su.Key]; ok {
		switch shape {
		case "kobepu", "donovo", "wraithrider", "mouth", "mikarap", "direwyrm", "zusutar_fly", "dragon":
			return false
		case "giant", "stone_troll":
			return true
		}
	}

	if look, ok := gaviLooks[su.Key]; ok {
		switch look.shape {
		case "horse":
			return su.Key == "fhb_halfmen_scout"
		case "zasalez", "throne", "balltatide":
			return false
		case "bear", "lion", "nigusup", "mafedo", "vunome", "terracotta":
			return true
		}
		return usualFootRole(su.Role) || su.Role == RHerd
	}
	if shape, ok := fwdShapeOfKey[su.Key]; ok {
		switch shape {
		case "ghost", "sarofab", "fidilod", "rekedo", "kamosi",
			"budozi", "casket", "rerones", "fegodu":
			return false
		case "befagil", "zadivil", "rivumi", "kekuko", "gipides", "scorpion", "favegav",
			"harvester", "bofovo", "didakev", "minotaur", "bibufep", "rutevi", "gotidop", "giant":
			return true
		}
	}

	if fwwSkip[su.Key] {
		return su.Key == "fhb_deep_wolf_rat" || su.Key == "fhb_giants_zabusun"
	}
	switch su.Key {
	case "fva_warlords_doom_rider", "fva_warlords_dufope", "fva_warlords_shade", "fva_warlords_basalt_idol",
		"fva_warlords_frostwight", "fva_warlords_nivipuk", "fva_warlords_stonewing_stone",
		"fva_nightwood_pitomun", "fva_nightwood_vudobo", "fva_nightwood_meko", "fva_nightwood_effigy", "fva_nightwood_vengeance",
		"fhb_wasteland_mangler", "fhb_orius_donini", "fhb_orius_vifepe",
		"fhb_giants_rafepon", "fhb_giants_kediriz":
		return false
	case "fhb_deep_grinder", "fhb_deep_mortar":
		return true
	}
	return usualFootRole(su.Role) || su.Role == RBeast || su.Role == RScout || su.Role == RHerd
}
