package main

func qfAddTavern(f *SFFaction) {
	qfAHAdd(f, []qfAHRow{
		{"tavern_furo", "항목", "furo", "bow", RHero, BSpecA, 1, 1.45, 480, 30, 6, 1.1, 1},
		{"tavern_tedufef", "항목", "undeadelf", "bow", RHero, BSpecA, 1, 1.2, 460, 32, 7, 1.2, 1},
		{"tavern_vozovam", "항목", "lolefis", "barrel", RHero, BSpecA, 1, 1.5, 650, 33, .8, 1.1, 0},
		{"tavern_gerigiv", "항목", "putotis", "axe", RHero, BSpecA, 1, 1.5, 610, 32, .8, 1.1, 0},
		{"tavern_genero", "항목", "genero", "cleaver", RHero, BSpecA, 1, 2.7, 820, 44, 1, .85, 0},
		{"tavern_bodeza", "항목", "goblin", "robot", RHero, BSpecA, 1, 1.7, 600, 29, 3, 1, 0},
		{"tavern_rosenut", "항목", "elemental", "fire", RHero, BSpecA, 1, 1.8, 560, 32, 6, 1.1, 1},
		{"tavern_alchemist", "항목", "frostkin", "alchemist", RHero, BSpecA, 1, 1.8, 700, 32, .8, 1, 0},
		{"tavern_lozikez", "항목", "undead", "hammer", RHero, BSpecA, 1, 1.3, 580, 32, .7, 1.1, 0},
		{"tavern_skeleton", "항목", "skeleton", "sword", RMelee, NumBKinds, 1, 1, 100, 15, .6, 1.1, 0},
		{"tavern_bear", "항목", "animal", "bear", RBeast, NumBKinds, 1, 1.4, 340, 28, .7, 1.1, 0},
		{"tavern_spinehog", "항목", "animal", "boar", RAntiAir, NumBKinds, 1, 1.1, 180, 22, 5, 1.1, 1},
		{"tavern_hawk", "항목", "animal", "hawk", RFighter, NumBKinds, 1, 1.3, 130, 22, 5, 1.7, 1},
		{"tavern_bidinet", "항목", "demon", "bifomuk", RElite, NumBKinds, 2, 2, 420, 35, 3, 1.1, 1},
		{"tavern_factory", "항목", "goblin", "factory", RTank, NumBKinds, 1, 1.6, 240, 0, 0, 0, 0},
		{"tavern_sokevas", "항목", "goblin", "sokevas", RMelee, NumBKinds, 1, .75, 80, 22, .5, 1.6, 0},
		{"tavern_lava", "항목", "elemental", "lava", RTrooper, NumBKinds, 1, 1.2, 170, 24, 5, 1.1, 1},
		{"tavern_tornado", "항목", "elemental", "tornado", RScout, NumBKinds, 2, 2.4, 500, 0, 0, 1.1, 0},
		{"tavern_storm", "항목", "lolefis", "storm", RCaster, NumBKinds, 2, 1.3, 360, 30, 6, 1.4, 1},
		{"tavern_earth", "항목", "lolefis", "earth", RHeavyInf, NumBKinds, 2, 1.4, 600, 36, .7, 1, 0},
		{"tavern_fire", "항목", "lolefis", "refulig", RElite, NumBKinds, 2, 1.3, 360, 34, .7, 1.5, 0},
	})
	base := f.byKey[f.Key+"_tavern_bodeza"]
	alt := *base
	alt.Key = f.Key + "_tavern_nobubut"
	alt.Name = ""
	alt.Bld = NumBKinds
	alt.HP = 760
	alt.Atk = 44
	alt.Abilities = nil
	f.U(alt)
	ith17MorphOnly[alt.Key] = true
	qfAHLooks[alt.Key] = qfAHLook{"goblin", "gitugev"}
	qfAHConfigureTavern(f)
}
