package main

func vupoWasteclan(f *SFFaction) {
	f.ScoutKey = f.Key + "_wolf"
	vupoAdd(f, []vupoRow{
		{"worker", "항목", "goblin_tool", RWorker, BTownCenter, 0, .75, 1, "game"},
		{"leader", "항목", "orc_boss", RLeader, BCastle, 0, 1.3, 1, "game"},
		{"goblin", "항목", "goblin_spear", RMelee, BBarracks, 0, .75, .7, "base"},
		{"archer", "항목", "goblin_bow", RAntiAir, BArchery, 0, .75, .75, "base"},
		{"orc", "항목", "orc_axe", RMelee, BBarracks, 0, 1.15, 1.1, "base"},
		{"dolira", "항목", "orc_bow", RTrooper, BArchery, 1, 1.15, 1.1, "base"},
		{"bruiser", "항목", "orc_deraru", RElite, BBarracks, 1, 1.3, 1.25, "base"},
		{"bamanuz", "항목", "orc_fafomol", RElite, BBarracks, 2, 1.4, 1.65, "base"},
		{"savage", "항목", "orc_bones", RMelee, BBarracks, 1, 1.2, 1.25, "base"},
		{"cavegoblin", "항목", "goblin_bevugin", RMelee, BBarracks, 1, .75, .9, "base"},
		{"fanatic", "항목", "goblin_ball", RElite, BArchery, 2, .8, 1.35, "base"},
		{"wolf", "항목", "mount_wolf", RScout, BStable, 0, 1.15, 1, "base"},
		{"spider_rider", "항목", "spider_rider", RMounted, BStable, 1, 1.25, 1, "base"},
		{"boar", "항목", "mount_boar", RMounted, BStable, 1, 1.65, 1.25, "base"},
		{"dezive", "항목", "monster_dezive", RBeast, BStable, 0, 1, 1, "base"},
		{"hopper", "항목", "monster_hopper", RMounted, BStable, 1, 1.3, 1.1, "base"},
		{"troll", "항목", "monster_troll", RBeast, BStable, 2, 2, 1.75, "base"},
		{"giant", "항목", "giant_club", RBeast, BSpecB, 3, 3.5, 4, "base"},
		{"molobil", "항목", "spider_howdah", RBeast, BSpecB, 3, 2.5, 3, "base"},
		{"wyvern", "항목", "fly_wyvern", RGunship, BAirbase, 2, 2.4, 1.8, "game"},
		{"gulemar", "항목", "cart_catapult", RArtillery, BSiege, 1, 1.4, 1, "base"},
		{"bepifog", "항목", "cart_bepifog", RArtillery, BSiege, 2, 1.6, 1.35, "base"},
		{"shaman", "항목", "orc_shaman", RCaster, BMonastery, 1, 1.1, 1, "base"},
		{"bupu", "항목", "goblin_healer", RMedic, BMonastery, 1, .85, 1, "game"},
		{"vereli", "항목", "orc_vafitob", RElite, BSpecA, 1, 1.3, 1.4, "bafo"},
		{"vivani", "항목", "orc_tofive", RElite, BSpecA, 2, 1.5, 1.7, "bafo"},
		{"boarcharger", "항목", "mount_zasafop", RMounted, BStable, 2, 1.9, 1.8, "bafo"},
		{"guvukez", "항목", "goblin_runodup", RMelee, BSpecA, 1, 1.15, 1.2, "bafo"},
		{"taforo", "항목", "goblin_crossbow", RAntiAir, BArchery, 2, 1.1, 1.4, "bafo"},
		{"nevage", "항목", "cart_ballista", RArtillery, BSiege, 2, 1.6, 1.5, "bafo"},
		{"batubam", "항목", "monster_bukofad", RBeast, BSpecA, 2, 2.2, 1.9, "bafo"},
		{"mangler", "항목", "monster_mangler", RBeast, BSpecB, 3, 2.3, 2.7, "bafo"},
		{"zegila", "항목", "orc_zegila", RHero, BCastle, 2, 1.6, 1.35, "base"},
		{"bavovod", "항목", "goblin_bavovod", RHero, BCastle, 2, 1.1, 1.15, "base"},
		{"mufefa", "항목", "orc_mufefa", RHero, BCastle, 2, 1.2, 1.1, "base"},
		{"belukan", "항목", "fly_pesutid", RHero, BCastle, 3, 3, 1.8, "bafo"},
		{"sariral", "항목", "goblin_mudubag", RHero, BCastle, 2, .95, 1.1, "bafo"},
	})
	if u := f.byKey[f.Key+"_belukan"]; u != nil {
		u.Fly = true
		u.Alt = 2
		u.AA = 1
		u.Rng = 2.5
	}
	vupoEconomy(f)
}

func vupoDeepcult(f *SFFaction) {
	f.ScoutKey = f.Key + "_luragis"
	vupoAdd(f, []vupoRow{
		{"worker", "항목", "rat_tool", RWorker, BTownCenter, 0, .8, .9, "game"},
		{"leader", "항목", "rat_warlord", RLeader, BCastle, 0, 1.1, 1, "base"},
		{"slave", "항목", "rat_club", RMelee, BBarracks, 0, .8, .55, "base"},
		{"givodi", "항목", "rat_spear", RMelee, BBarracks, 0, .9, .8, "base"},
		{"vetudor", "항목", "rat_halberd", RElite, BBarracks, 1, 1.1, 1.3, "base"},
		{"luragis", "항목", "rat_runner", RScout, BArchery, 0, .85, .9, "base"},
		{"godulel", "항목", "rat_thrower", RTrooper, BArchery, 1, .9, 1.1, "base"},
		{"torarab", "항목", "rat_assassin", RElite, BArchery, 2, .95, 1.45, "base"},
		{"rot_friar", "항목", "rat_monk", RMelee, BBarracks, 1, 1, 1.2, "base"},
		{"censer", "항목", "rat_censer", RElite, BMonastery, 2, 1.05, 1.45, "base"},
		{"luguton", "항목", "rat_globe", RHeavyInf, BArchery, 1, 1, 1.1, "base"},
		{"flamer", "항목", "rat_riftflamer", RHeavyInf, BSiege, 1, 1.1, 1.25, "base"},
		{"soveki", "항목", "rat_soveki", RHeavyInf, BSiege, 2, 1.1, 1.4, "base"},
		{"rosadu", "항목", "rat_rifle", RSniper, BSiege, 2, 1.1, 1.4, "base"},
		{"grinder", "항목", "cart_riftgrinder", RLightVeh, BSiege, 1, 1.5, 1.2, "base"},
		{"mortar", "항목", "cart_riftmortar", RArtillery, BSiege, 2, 1.5, 1.2, "base"},
		{"catapult", "항목", "cart_plaguecatapult", RArtillery, BSiege, 1, 1.6, 1.1, "base"},
		{"arc_cannon", "항목", "cart_riftcannon", RArtillery, BSiege, 2, 1.8, 1.5, "base"},
		{"nufavip", "항목", "cart_nufavip", RTank, BSiege, 2, 2, 1.5, "base"},
		{"rukotil", "항목", "cart_rukotil", RLightVeh, BSiege, 2, 1.3, 1.2, "base"},
		{"gnawbrute", "항목", "monster_gnawbrute", RBeast, BStable, 1, 1.9, 1.5, "base"},
		{"zakosoz", "항목", "beast_zakosoz", RBeast, BStable, 2, 2.2, 1.9, "base"},
		{"stitchbrute", "항목", "monster_stitchbrute", RBeast, BSpecB, 3, 3, 3.8, "base"},
		{"wolf_rat", "항목", "beast_bomako", RBeast, BStable, 0, 1, 1, "base"},
		{"ratavan", "항목", "rat_ratavan", RCaster, BMonastery, 1, 1.1, 1.1, "base"},
		{"priest", "항목", "rat_priest", RCaster, BMonastery, 1, 1.05, 1.1, "base"},
		{"engineer", "항목", "rat_riftengineer", RCaster, BUniversity, 1, 1.05, 1.1, "base"},
		{"dumuzez", "항목", "rat_healer", RMedic, BStable, 1, 1, 1, "base"},
		{"balloon", "항목", "fly_riftballoon", RGunship, BAirbase, 2, 1.9, 1.1, "game"},
		{"runutok", "항목", "monster_runutok", RHeavyInf, BSpecA, 2, 2, 1.8, "bafo"},
		{"kikuluv", "항목", "monster_kikuluv", RBeast, BSpecB, 3, 3.2, 3.2, "bafo"},
		{"mevogo", "항목", "rat_mevogo", RHero, BCastle, 2, 1.25, 1.25, "base"},
		{"tulu", "항목", "rat_tulu", RHero, BCastle, 2, 1.2, 1.3, "base"},
		{"logisu", "항목", "rat_logisu", RHero, BCastle, 2, 1.15, 1.2, "base"},
		{"vesupa", "항목", "rat_vesupa", RHero, BCastle, 2, 1.15, 1.25, "base"},
		{"zizabe", "항목", "rat_zizabe", RHero, BCastle, 2, 1.3, 1.3, "base"},
		{"kevuliz", "항목", "monster_kevuliz", RHero, BCastle, 3, 2.7, 1.65, "bafo"},
	})
	vupoEconomy(f)
}

func vupoOrius(f *SFFaction) {
	f.ScoutKey = f.Key + "_scaleling_scout"
	vupoAdd(f, []vupoRow{
		{"worker", "항목", "lizard_tool", RWorker, BTownCenter, 0, .8, 1, "game"},
		{"leader", "항목", "lizard_geropuf", RLeader, BCastle, 0, 1.35, 1, "base"},
		{"scaleling", "항목", "lizard_javelin", RTrooper, BArchery, 0, .85, .9, "base"},
		{"scaleling_scout", "항목", "lizard_chameleon", RScout, BArchery, 0, .8, 1, "base"},
		{"matebu", "항목", "lizard_club", RMelee, BBarracks, 0, 1.25, 1.25, "base"},
		{"spear", "항목", "lizard_spear", RMelee, BBarracks, 1, 1.25, 1.3, "base"},
		{"guard", "항목", "lizard_guard", RElite, BBarracks, 2, 1.4, 1.65, "base"},
		{"pegesim", "항목", "lizard_pegesim", RElite, BBarracks, 1, .95, 1.1, "base"},
		{"nazoduk", "항목", "monster_nazoduk", RBeast, BStable, 1, 1.9, 1.6, "base"},
		{"sacred_nazoduk", "항목", "monster_gemenap", RBeast, BStable, 2, 2, 1.9, "base"},
		{"tarafa", "항목", "dinosaur_tarafa", RMounted, BStable, 1, 1.75, 1.3, "base"},
		{"ditorum", "항목", "dinosaur_ditorum", RMounted, BStable, 2, 1.9, 1.65, "base"},
		{"fire_newt", "항목", "dinosaur_fire_newt", RHeavyInf, BStable, 1, 1.6, 1.3, "base"},
		{"mebopoz", "항목", "dinosaur_mebopoz", RAntiAir, BStable, 1, 1.6, 1.2, "base"},
		{"kopudov", "항목", "dinosaur_kopudov", RBeast, BStable, 2, 2.7, 2.7, "base"},
		{"ancient_kopudov", "항목", "dinosaur_ancient", RHeavyInf, BSpecB, 3, 3, 2.6, "base"},
		{"senerid", "항목", "dinosaur_senerid", RHeavyInf, BSiege, 2, 2.5, 2.2, "base"},
		{"engine", "항목", "dinosaur_engine", RArtillery, BSpecB, 3, 3, 2.2, "base"},
		{"tyrantsaur", "항목", "dinosaur_tyrantsaur", RBeast, BStable, 2, 2.7, 2.4, "base"},
		{"dread", "항목", "dinosaur_dread", RBeast, BSpecB, 3, 4.2, 5, "base"},
		{"vukudiv", "항목", "fly_vukudiv", RGunship, BAirbase, 1, 1.75, 1.05, "base"},
		{"ripper", "항목", "fly_ripper", RFighter, BAirbase, 2, 1.9, 1.35, "base"},
		{"vaseve", "항목", "fly_vaseve", RGunship, BAirbase, 2, 2.4, 1.8, "base"},
		{"priest", "항목", "lizard_priest", RCaster, BMonastery, 1, .95, 1, "base"},
		{"healer", "항목", "lizard_healer", RMedic, BMonastery, 1, .95, 1, "game"},
		{"donini", "항목", "donini_throne", RCaster, BMonastery, 2, 1.8, 2, "base"},
		{"kuraven", "항목", "dinosaur_kuraven", RMounted, BSpecA, 2, 2, 1.7, "bafo"},
		{"salumed", "항목", "dinosaur_salumed", RTrooper, BSpecA, 1, 1.6, 1.3, "bafo"},
		{"dobama", "항목", "dinosaur_dobama", RHeavyInf, BSpecA, 2, 1.9, 1.7, "bafo"},
		{"vifepe", "항목", "donini_vifepe", RHero, BCastle, 3, 2, 1.6, "base"},
		{"tapolif", "항목", "dinosaur_tapolif", RHero, BCastle, 3, 3.2, 1.7, "base"},
		{"fukuli", "항목", "dinosaur_fukuli", RHero, BCastle, 2, 2.8, 1.55, "base"},
		{"likupu", "항목", "lizard_likupu", RHero, BCastle, 2, 1.45, 1.35, "base"},
		{"lunano", "항목", "lizard_lunano", RHero, BCastle, 2, 1, 1.2, "base"},
	})
	vupoEconomy(f)
}

func vupoFrostkin(f *SFFaction) {
	f.ScoutKey = f.Key + "_zabusun"
	vupoAdd(f, []vupoRow{
		{"worker", "항목", "goblin_tool", RWorker, BTownCenter, 0, .65, 1, "game"},
		{"leader", "항목", "frostkin_jarl", RLeader, BCastle, 0, 1.85, 1, "base"},
		{"mumezu", "항목", "goblin_spear", RMelee, BBarracks, 0, .65, .6, "base"},
		{"trapper", "항목", "goblin_bow", RTrooper, BArchery, 0, .7, .75, "base"},
		{"thane", "항목", "frostkin_club", RMelee, BBarracks, 0, 1.7, 1.5, "base"},
		{"nanali", "항목", "frostkin_bobakun", RElite, BBarracks, 1, 1.85, 1.9, "base"},
		{"komefov", "항목", "frostkin_harrier", RElite, BSpecA, 1, 1.85, 1.85, "base"},
		{"pistol", "항목", "frostkin_javelin", RAntiAir, BArchery, 1, 1.85, 1.65, "base"},
		{"matozen", "항목", "frostkin_boulder", RHeavyInf, BArchery, 1, 1.9, 1.65, "base"},
		{"zabusun", "항목", "beast_sabre", RScout, BStable, 0, 1.15, 1, "base"},
		{"crusher", "항목", "mount_fasasu", RMounted, BStable, 2, 2.5, 2.2, "base"},
		{"panipit", "항목", "mount_panipit", RMounted, BStable, 1, 2.2, 1.7, "base"},
		{"snowstalker", "항목", "monster_snowstalker", RBeast, BStable, 1, 2, 1.6, "base"},
		{"vapoze", "항목", "monster_vapoze", RBeast, BSpecA, 2, 2.2, 1.8, "bafo"},
		{"rafepon", "항목", "beast_rafepon", RBeast, BStable, 2, 3.1, 3, "base"},
		{"kediriz", "항목", "beast_kediriz", RHeavyInf, BSpecB, 3, 3.2, 2.7, "bafo"},
		{"rigikid", "항목", "cart_rigikid", RArtillery, BSiege, 2, 2.5, 1.6, "base"},
		{"mokikiz", "항목", "cart_mokikiz", RArtillery, BSiege, 1, 2.1, 1.1, "base"},
		{"bonecaller", "항목", "frostkin_bonecaller", RMedic, BMonastery, 1, 1.8, 1.2, "base"},
		{"kekivil", "항목", "frostkin_runestone", RCaster, BMonastery, 2, 1.95, 1.5, "base"},
		{"fuzapav", "항목", "frostkin_fuzapav", RCaster, BMonastery, 2, 1.9, 1.3, "base"},
		{"hunter", "항목", "frostkin_harpoon", RAntiAir, BArchery, 2, 1.85, 1.65, "base"},
		{"tipilo", "항목", "fly_tipilo", RGunship, BAirbase, 1, 1.4, 1, "game"},
		{"vogivud", "항목", "mount_vogivud", RHero, BCastle, 3, 3.3, 1.6, "bafo"},
		{"repega", "항목", "mount_repega", RCaster, BSpecA, 2, 3, 1.8, "bafo"},
		{"naleme", "항목", "giant_navelod", RBeast, BSpecB, 2, 3.6, 3, "bafo"},
		{"lurufos", "항목", "giant_lurufos", RBeast, BSpecB, 3, 4.5, 5, "bafo"},
		{"deniter", "항목", "giant_deniter", RBeast, BSpecB, 3, 4.5, 4.8, "bafo"},
		{"relutin", "항목", "giant_relutin", RBeast, BSpecB, 3, 4.5, 4.8, "bafo"},
		{"kufofu", "항목", "frostkin_kufofu", RHero, BCastle, 2, 2.1, 1.5, "base"},
		{"nebele", "항목", "frostkin_nebele", RHero, BCastle, 2, 2, 1.4, "base"},
		{"ziziri", "항목", "frostkin_ziziri", RHero, BCastle, 2, 2, 1.45, "base"},
		{"zomase", "항목", "giant_zomase", RHero, BCastle, 3, 4.8, 2.1, "bafo"},
	})
	vupoEconomy(f)
}
