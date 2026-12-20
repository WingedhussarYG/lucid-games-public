package main

// Faction-specific labels stay on the player copy. Never rename a shared
// UnitData entry, since two different owners can have the same numeric ID.
func serviceName(c *CivData, u *UnitData) string {
	if u == nil {
		return ""
	}
	if c == nil || c.ModKey != "" {
		return u.Name
	}
	tier := func(a, b string) string {
		if u.ID == 9102 || u.ID == 533 {
			return b
		}
		return a
	}
	switch u.ID {
	case aScythe:
		switch c.Key {
		case "hatti":
			return fieldHattiName
		case "sumer":
			return fieldSumerName
		}
	case 9101, 9102:
		switch c.Key {
		case "khitan_liao":
			return tier("견인 투석차", "중형 견인 투석차")
		case "jurchen_jin":
			return tier("다중 쇠뇌차", "중형 다중 쇠뇌차")
		case "haedong":
			if c.heritageYear > 0 && c.heritageYear < 1451 {
				return tier("다중 쇠뇌차", "중형 다중 쇠뇌차")
			}
		case "zhongyuan":
			return tier("연발 노포", "중형 연발 노포")
		case "nihon":
			return tier("대형 쇠뇌", "중장 쇠뇌")
		}
	case 250, 533:
		if c.Key == "nihon" {
			return tier("세키부네", "숙련 세키부네")
		}
	case 1104, 527, 528:
		if c.Key == "hunnic" {
			if u.ID == 1104 {
				return "화공 뗏목"
			}
			if u.ID == 527 {
				return "기름 화공선"
			}
			return "대형 기름 화공선"
		}
	case 1942:
		if c.Key == "yinshang" {
			return "집단 투석병"
		}
	case 9237:
		switch c.Key {
		case "nihon":
			return "왜 수군 지원선"
		case "kemet":
			return "나일 대형 궁수선"
		case "knossos":
			return "장노선"
		case "dongwu":
			return "누선"
		case "zhongyuan":
			return "대형 수군 전선"
		case "yamato_court", "goguryeo", "silla", "baekje", "shuhan", "caowei":
			return "대형 전선"
		}
	case 9238, 9239:
		if c.Key == "knossos" {
			if u.ID == 9238 {
				return "궁수선"
			}
			return "대형 궁수선"
		}
		if u.ID == 9238 && (c.Key == "dongwu" || c.Key == "baekje") {
			return "투석 전선"
		}
	}
	return u.Name
}
func serviceShot(c *CivData, u *UnitData, k int) int {
	if u == nil || c == nil || c.ModKey != "" {
		return k
	}
	switch u.ID {
	case 9238, 9239:
		if c.Key == "knossos" {
			return 0
		}
		return 1
	case 9101, 9102:
		if c.Key == "khitan_liao" {
			return 1
		}
		if serviceName(c, u) != u.Name {
			return 3
		}
	case 1104, 527, 528:
		if c.Key == "hunnic" {
			return 4
		}
	case 9240, 9241:
		return 4
	}
	return k
}
func serviceDescription(c *CivData, u *UnitData) string {
	if c == nil || u == nil || serviceName(c, u) == u.Name {
		return ""
	}
	switch u.ID {
	case aScythe:
		switch c.Key {
		case "hatti":
			return fieldHattiText
		case "sumer":
			return fieldSumerText
		}
	case 9101, 9102:
		if c.Key == "khitan_liao" {
			return "여러 사람이 줄을 당겨 돌을 날리는 공성 장비입니다."
		}
		return "여러 발의 굵은 쇠뇌살로 밀집한 적을 공격합니다."
	case 1104, 527, 528:
		return "장작과 기름 항아리를 싣고 적선을 공격합니다."
	case 1942:
		return "여러 명이 돌을 한꺼번에 던져 방어선을 압박합니다."
	case 9238, 9239:
		if c.Key != "knossos" {
			return "갑판에서 돌을 날려 해안과 선박을 공격합니다."
		}
	}
	return "노를 젓는 선원과 갑판의 사수가 함께 싸웁니다."
}

// Korean, English, Japanese, simplified Chinese, French, German and Spanish.
var serviceTerms = [][7]string{
	{"견인 투석차", "Traction stone thrower", "牽引式投石車", "人力抛石车", "Pierrière à traction", "Zugwurfmaschine", "Fundíbulo de tracción"},
	{"중형 견인 투석차", "Heavy traction stone thrower", "重牽引式投石車", "重型人力抛石车", "Pierrière lourde", "Schwere Zugwurfmaschine", "Fundíbulo de tracción pesado"},
	{"다중 쇠뇌차", "Volley crossbow cart", "多連弩車", "多弩车", "Chariot à arbalètes", "Mehrfacharmbrustwagen", "Carro de ballestas"},
	{"중형 다중 쇠뇌차", "Heavy volley crossbow cart", "重多連弩車", "重型多弩车", "Chariot lourd à arbalètes", "Schwerer Mehrfacharmbrustwagen", "Carro pesado de ballestas"},
	{"연발 노포", "Repeating ballista", "連発弩砲", "连发弩炮", "Baliste à répétition", "Repetierballiste", "Balista de repetición"},
	{"중형 연발 노포", "Heavy repeating ballista", "重連発弩砲", "重型连发弩炮", "Baliste lourde à répétition", "Schwere Repetierballiste", "Balista pesada de repetición"},
	{"대형 쇠뇌", "Great crossbow", "大型弩", "大型弩", "Grande arbalète", "Großarmbrust", "Gran ballesta"},
	{"중장 쇠뇌", "Heavy crossbow", "重装弩", "重装弩", "Arbalète lourde", "Schwere Armbrust", "Ballesta pesada"},
	{"세키부네", "Sekibune", "関船", "关船", "Sekibune", "Sekibune", "Sekibune"},
	{"숙련 세키부네", "Veteran sekibune", "熟練関船", "精锐关船", "Sekibune vétéran", "Erfahrene Sekibune", "Sekibune veterano"},
	{"화공 뗏목", "Fire raft", "火攻めの筏", "火筏", "Radeau incendiaire", "Brandfloß", "Balsa incendiaria"},
	{"기름 화공선", "Oil fireship", "油火船", "油火船", "Brûlot à huile", "Ölbrander", "Brulote de aceite"},
	{"대형 기름 화공선", "Heavy oil fireship", "大型油火船", "大型油火船", "Grand brûlot à huile", "Schwerer Ölbrander", "Gran brulote de aceite"},
	{"집단 투석병", "Stone-throwing team", "投石隊", "投石队", "Groupe de lanceurs de pierres", "Steinwerfertrupp", "Grupo de lanzapiedras"},
	{"왜 수군 지원선", "Wa support vessel", "倭の支援船", "倭国支援船", "Navire de soutien wa", "Wa-Hilfsschiff", "Nave auxiliar de Wa"},
	{"나일 대형 궁수선", "Nile archer barge", "ナイルの大型弓兵船", "尼罗河大型弓手船", "Barge d’archers du Nil", "Nil-Bogenschützenbarke", "Barcaza de arqueros del Nilo"},
	{"장노선", "Long galley", "長櫂船", "长桨船", "Galère longue", "Langruderschiff", "Galera larga"},
	{"누선", "Tower ship", "楼船", "楼船", "Navire à tours", "Turmschiff", "Nave con torre"},
	{"대형 수군 전선", "Great war junk", "大型軍船", "大型水军战船", "Grande jonque de guerre", "Große Kriegsdschunke", "Gran junco de guerra"},
	{"대형 전선", "Heavy warship", "大型戦船", "大型战船", "Grand navire de guerre", "Schweres Kriegsschiff", "Gran buque de guerra"},
	{"궁수선", "Archer galley", "弓兵船", "弓手船", "Galère d’archers", "Bogenschützengaleere", "Galera de arqueros"},
	{"대형 궁수선", "Heavy archer galley", "大型弓兵船", "大型弓手船", "Grande galère d’archers", "Schwere Bogenschützengaleere", "Galera pesada de arqueros"},
	{"투석 전선", "Stone-throwing warship", "投石戦船", "投石战船", "Navire à catapulte", "Katapultschiff", "Nave con catapulta"},
	{"여러 사람이 줄을 당겨 돌을 날리는 공성 장비입니다.", "A team pulls ropes to hurl stones.", "兵士が綱を引いて石を飛ばす兵器です。", "多人拉绳发射石块。", "Plusieurs hommes tirent sur des cordes pour lancer des pierres.", "Eine Mannschaft schleudert Steine durch Zug an Seilen.", "Varios hombres tiran de cuerdas para lanzar piedras."},
	{"여러 발의 굵은 쇠뇌살로 밀집한 적을 공격합니다.", "Fires volleys of heavy bolts at massed enemies.", "密集した敵に太い矢を一斉に放ちます。", "齐射重弩矢，打击密集敌群。", "Tire des volées de gros carreaux sur les groupes ennemis.", "Feuert schwere Bolzen auf dichte Gruppen.", "Dispara andanadas de virotes contra grupos de enemigos."},
	{"장작과 기름 항아리를 싣고 적선을 공격합니다.", "Carries firewood and jars of oil against enemy vessels.", "薪と油壺を積んで敵船を攻めます。", "装载柴薪和油罐攻击敌船。", "Transporte du bois et des jarres d’huile pour attaquer les navires.", "Bekämpft Schiffe mit Brennholz und Ölkrügen.", "Lleva leña y jarras de aceite para atacar barcos enemigos."},
	{"여러 명이 돌을 한꺼번에 던져 방어선을 압박합니다.", "Crews throw stones together to harry defenders.", "集団で石を投げ、防衛線を圧迫します。", "集体投石压制防线。", "Des groupes lancent des pierres sur les défenseurs.", "Gemeinsame Steinwürfe bedrängen die Verteidiger.", "El grupo lanza piedras contra los defensores."},
	{"갑판에서 돌을 날려 해안과 선박을 공격합니다.", "Hurls stones at ships and coastal positions from the deck.", "甲板から石を放ち沿岸や船を攻撃します。", "从甲板向沿岸和船只投石。", "Lance des pierres sur les côtes et les navires.", "Schleudert Steine auf Schiffe und Küstenziele.", "Lanza piedras contra barcos y posiciones costeras."},
	{"노를 젓는 선원과 갑판의 사수가 함께 싸웁니다.", "Rowers and archers fight together.", "漕ぎ手と射手が連携して戦います。", "桨手和射手协同作战。", "Rameurs et archers combattent ensemble.", "Ruderer und Schützen kämpfen gemeinsam.", "Los remeros y arqueros luchan juntos."},
}

func localiseServiceNames(lang string, m map[string]string) {
	col := map[string]int{"en": 1, "ja": 2, "zh": 3, "fr": 4, "de": 5, "es": 6}[lang]
	for _, r := range serviceTerms {
		m[r[0]] = r[col]
	}
}
