package main

import (
	"sort"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// Unit names show the faction they belong to (2026-12 instruction: the old names were
// a flora/fauna/object codename + role, e.g. "멧돼지 전열 사수"). A name is
//   <faction short form> [<trait>] <role> [<type number>] [<tier mark>]
// The faction short form is used because full faction names are too long for unit
// slots. The trait comes from the unit's own numbers (range, armour, speed, anti-air,
// flight, transport bay, splash, hero, tech level) compared with the other units of
// the same role in its faction; when the traits run out a type number keeps names
// apart. Names are composed here for every language (no per-name dictionary rows).

// publicFactionShort: short affiliation per faction: ko, en, ja, zh, then the
// French, German and Spanish affiliation phrases that follow the role.
var publicFactionShort = map[string][7]string{
	"obsidianguild":    {"외우주 조합", "Outer Space Guild", "外宇宙組合", "外太空行会", "de la Guilde extérieure", "der Außenraumgilde", "del Gremio Exterior"},
	"marchleague":      {"접경 동맹", "Frontier League", "辺境同盟", "边境联盟", "de la Ligue frontalière", "der Grenzliga", "de la Liga Fronteriza"},
	"empire":           {"에트루리아", "Etrurian", "エトルリア", "埃特鲁里亚", "d’Étrurie", "von Etrurien", "de Etruria"},
	"crownsquad":       {"구 벨로키아", "Old Velokia", "旧ベロキア", "旧贝洛基亚", "d’Ancienne Velokia", "von Alt-Velokia", "de Antigua Velokia"},
	"amberhivers":      {"미르", "Mir", "ミル", "米尔", "de Mir", "von Mir", "de Mir"},
	"kakaruku":         {"카카루쿠", "Kakaruku", "カカルク", "卡卡鲁库", "de Kakaruku", "von Kakaruku", "de Kakaruku"},
	"gavin":            {"가빈", "Gabin", "ガビン", "加宾", "de Gabin", "von Gabin", "de Gabin"},
	"reconcorps":       {"재건단", "Reconstruction Corps", "再建団", "重建团", "du Corps de reconstruction", "des Wiederaufbaukorps", "del Cuerpo de Reconstrucción"},
	"rebels":           {"하람", "Haram", "ハラム", "哈拉姆", "de Haram", "von Haram", "de Haram"},
	"remnant":          {"망크피", "Mankpi", "マンクピ", "曼克皮", "de Mankpi", "von Mankpi", "de Mankpi"},
	"republic":         {"차원 의회", "Dimensional Council", "次元評議会", "维度议会", "du Conseil dimensionnel", "des Dimensionsrats", "del Consejo Dimensional"},
	"resistance":       {"자유의 아들들", "Sons of Liberty", "自由の息子たち", "自由之子", "des Fils de la Liberté", "der Söhne der Freiheit", "de los Hijos de la Libertad"},
	"spacecorp":        {"무역 연합", "Commerce Union", "通商同盟", "商业联盟", "de l’Union commerciale", "der Handelsunion", "de la Unión Comercial"},
	"yamin":            {"야민", "Yamin", "ヤミン", "亚敏", "de Yamin", "der Yamin", "de Yamin"},
	"bronzex":          {"브랜디아", "Brandia", "ブランディア", "布兰迪亚", "de Brandia", "von Brandia", "de Brandia"},
	"iloin":            {"일로인 공화국군", "Iloin Republican", "イロイン共和国軍", "伊洛因共和国军", "de l’Armée républicaine", "der Republikanischen Armee", "del Ejército Republicano"},
	"ibrebel":          {"북부 왕국군", "Northern Royal", "北部王国軍", "北方王国军", "de l’Armée royale du Nord", "der Königlichen Nordarmee", "del Ejército Real del Norte"},
	"kabilareap":       {"카빌라 수확자", "Kabila Harvester", "カビラ収穫隊", "卡比拉收割者", "des Moissonneurs kabilas", "der Kabila-Ernter", "de los Recolectores kabilas"},
	"capasia":          {"카파시아", "Capasian", "カパシア", "卡帕西亚", "de Capasia", "von Capasia", "de Capasia"},
	"eva":              {"에바", "Eva", "エバ", "伊娃", "d’Eva", "von Eva", "de Eva"},
	"velokia":          {"신 벨로키아", "New Velokia", "新ベロキア", "新贝洛基亚", "de Nouvelle Velokia", "von Neu-Velokia", "de Nueva Velokia"},
	"irkein":           {"이르케인", "Irkein", "イールケイン", "伊尔凯因", "d’Irkein", "von Irkein", "de Irkein"},
	"leonard":          {"레오나드", "Leonard", "レオナード", "莱奥纳德", "de Leonard", "von Leonard", "de Leonard"},
	"kabilavanguard":   {"카빌라 선봉군", "Kabila Vanguard", "カビラ先鋒軍", "卡比拉先锋军", "de l’Avant-garde kabila", "der Kabila-Vorhut", "de la Vanguardia kabila"},
	"kdaux":            {"킹덤 협력군", "Kingdom Auxiliary", "キングダム協力軍", "金德姆协从军", "des Auxiliaires de Kingdom", "der Kingdom-Hilfstruppen", "de los Auxiliares de Kingdom"},
	"hellhost":         {"킹덤 본 함대", "Kingdom Main Fleet", "キングダム主力艦隊", "金德姆主力舰队", "de la Flotte de Kingdom", "der Kingdom-Hauptflotte", "de la Flota de Kingdom"},
	"fallenhet":        {"타락 반란군", "Fallen Rebel", "堕落反乱軍", "堕落叛军", "des Rebelles déchus", "der Gefallenen Rebellen", "de los Rebeldes Caídos"},
	"hetebozan":        {"헤테보잔", "Hetebozan", "ヘテボザン", "赫特博赞", "d’Hetebozan", "von Hetebozan", "de Hetebozan"},
	"guard":            {"집행 전단", "Enforcement Legion", "ジペン戦隊", "吉蓬舰队", "de la Légion de l’Ordre", "der Vollzugslegion", "de la Legión del Orden"},
	"krasia":           {"의회 사병", "Parliamentary", "議会私兵", "议会私兵", "du Parlement", "des Parlaments", "del Parlamento"},
	"ironcohort":       {"헥터", "Hector", "ヘクター", "赫克托", "Hector", "Hector", "Hector"},
	"automata":         {"무인 기갑단", "Automaton Corps", "無人機甲団", "无人装甲团", "du Corps automate", "des Automatenkorps", "del Cuerpo Autómata"},
	"kabilafleet":      {"카빌라 본 함대", "Kabila Fleet", "カビラ主力艦隊", "卡比拉主力舰队", "de la Flotte kabila", "der Kabila-Hauptflotte", "de la Flota kabila"},
	"barbarians":       {"우주야만족", "Space Barbarian", "宇宙蛮族", "太空蛮族", "des Barbares de l’espace", "der Weltraumbarbaren", "de los Bárbaros Espaciales"},
	"eltha":            {"엘다", "ELTHA", "エルサ", "埃尔萨", "d’ELTHA", "der ELTHA", "de ELTHA"},
	"pactguard":        {"맹약단", "Pact Guard", "盟約団", "盟约卫队", "de la Garde du pacte", "der Paktwache", "de la Guardia del Pacto"},
	"exilefleet":       {"추방 함대", "Exile Fleet", "追放艦隊", "流亡舰队", "de la Flotte d’exil", "der Exilflotte", "de la Flota Exiliada"},
	"synod":            {"세르니아", "Sernian", "セルニア", "塞尔尼亚", "de Sernia", "von Sernia", "de Sernia"},
	"blightform":       {"돌연변이 군단", "Mutant Legion", "変異体軍団", "变异军团", "de la Légion mutante", "der Mutantenlegion", "de la Legión Mutante"},
	"columbia":         {"콜럼비아", "Columbian", "コロンビア", "哥伦比亚", "de Columbia", "von Columbia", "de Columbia"},
	"cw_allies":        {"연합군", "Allied", "連合軍", "盟军", "des Forces alliées", "der Alliierten", "de las Fuerzas Aliadas"},
	"cw_panasia":       {"팬아시아", "Pan-Asian", "汎アジア", "泛亚", "panasiatique", "der Panasiatischen Liga", "de la Liga Panasiática"},
	"cw_soviets":       {"소련군", "Soviet", "ソ連軍", "苏军", "soviétique", "der Sowjetarmee", "del Ejército Soviético"},
	"cw_vampires":      {"뱀파이어 4군단", "4th Vampire Corps", "第4吸血鬼軍団", "第四吸血鬼军团", "du 4e corps vampirique", "des 4. Vampirkorps", "del 4.º Cuerpo Vampírico"},
	"sn_league":        {"초신성 연맹", "Supernova League", "超新星連盟", "超新星同盟", "de la Ligue Supernova", "der Supernova-Liga", "de la Liga Supernova"},
	"sn_rebels":        {"초신성 반란군", "Supernova Rebel", "超新星反乱軍", "超新星叛军", "des Rebelles de Supernova", "der Supernova-Rebellen", "de los Rebeldes de Supernova"},
	"sn_council":       {"우마르", "Umar", "ウマル", "乌马尔", "d’Umar", "von Umar", "de Umar"},
	"fva_valentine":    {"발렌타인", "Valentine", "ヴァレンタイン", "瓦伦丁", "de Valentine", "der Valentine-Ritter", "de Valentine"},
	"fva_tribes":       {"야만 부족", "Barbarian Tribe", "蛮族部族", "蛮族部落", "des Tribus barbares", "der Barbarenstämme", "de las Tribus Bárbaras"},
	"fva_warlords":     {"언데드 군벌", "Undead Warlord", "不死軍閥", "亡灵军阀", "des Seigneurs morts-vivants", "der Untoten Kriegsherren", "de los Caudillos No Muertos"},
	"fva_nightwood":    {"밤숲 수비대", "Nightwood", "夜森守備隊", "夜林卫队", "du Bois nocturne", "der Nachtwaldwache", "del Bosque Nocturno"},
	"fva_infernal":     {"지옥 군단", "Infernal Legion", "地獄軍団", "地狱军团", "de la Légion infernale", "der Höllenlegion", "de la Legión Infernal"},
	"fhb_sect":         {"언데드 분파", "Undead Sect", "不死者派", "亡灵教派", "de la Secte morte-vivante", "der Untotensekte", "de la Secta No Muerta"},
	"fhb_cults":        {"현지 신도", "Local Cult", "現地信徒", "本地教徒", "des Cultes locaux", "der Lokalkulte", "de los Cultos Locales"},
	"fhb_horned":       {"뿔짐승 부족", "Horned Clan", "角獣部族", "角兽部落", "des Clans cornus", "der Gehörnten Stämme", "de los Clanes Cornudos"},
	"fhb_romulia":      {"로물리아", "Romulian", "ロムリア", "罗穆利亚", "de Romulia", "von Romulia", "de Romulia"},
	"fhb_seonhwan":     {"선환", "Seonhwan", "ソンファン", "宣桓", "de Seonhwan", "von Seonhwan", "de Seonhwan"},
	"fhb_silien":       {"마법사회", "Mage Society", "魔法師会", "魔法师会", "de la Société des mages", "der Magiergesellschaft", "de la Sociedad de Magos"},
	"fhb_halfmen":      {"하프맨 용병단", "Halfmen Mercenary", "ハーフメン傭兵団", "半人佣兵团", "des Mercenaires halfmens", "der Halfmen-Söldner", "de los Mercenarios Halfmen"},
	"fhb_wasteland":    {"황무지 부족", "Wasteland Clan", "荒野部族", "荒原部落", "des Clans des friches", "der Ödlandstämme", "de los Clanes del Yermo"},
	"fhb_deep":         {"지하 신도", "Deep Cult", "地下信徒", "地下教徒", "des Cultes des profondeurs", "der Tiefenkulte", "de los Cultos Subterráneos"},
	"fhb_orius":        {"오리어스", "Orius", "オリウス", "奥里乌斯", "d’Orius", "von Orius", "de Orius"},
	"fhb_giants":       {"하르그림", "Hargrim", "ハルグリム", "哈尔格林", "de Hargrim", "von Hargrim", "de Hargrim"},
	"fwc_iron":         {"철공 신도", "Iron Cult", "鉄工信徒", "铁工教徒", "des Cultes du fer", "der Eisenkulte", "de los Cultos del Hierro"},
	"fwc_atlantica":    {"아틀란티카", "Atlantican", "アトランティカ", "亚特兰蒂卡", "d’Atlantica", "von Atlantica", "de Atlantica"},
	"fwc_cavern":       {"동굴 부족", "Cavern Clan", "洞窟部族", "洞窟部落", "des Clans des cavernes", "der Höhlenstämme", "de los Clanes de las Cuevas"},
	"fwc_north":        {"북부 군벌", "Northern Warlord", "北部軍閥", "北方军阀", "des Seigneurs du Nord", "der Nördlichen Kriegsherren", "de los Caudillos del Norte"},
	"fwc_talons":       {"피의 발톱단", "Bloody Talon", "血の鉤爪団", "血爪团", "des Serres sanglantes", "der Blutkrallen", "de las Garras Sangrientas"},
	"fwc_aurelian":     {"아우렐리안", "Aurelian", "アウレリアン", "奥勒利安", "de l’Alliance aurélienne", "des Aurelianischen Bundes", "del Pacto Aureliano"},
	"fwc_veinguard":    {"광맥 용병대", "Veinguard", "鉱脈守備隊", "矿脉卫队", "de la Garde des filons", "der Erzaderwache", "de la Guardia de las Vetas"},
	"fwc_transylvania": {"트란실바니아", "Transylvanian", "トランシルヴァニア", "特兰西瓦尼亚", "de Transylvanie", "von Transsilvanien", "de Transilvania"},
}

type publicTrait int

const (
	ptNone publicTrait = iota
	ptCommand
	ptAir
	ptAA
	ptTransport
	ptSiege
	ptLong
	ptHeavy
	ptLight
	ptFast
	ptAssault
	ptElite
	numPublicTraits
)

// ko, en, ja, zh, fr, de, es (fr/es follow the role and do not change with its gender; de goes in brackets)
var publicTraitWords = [numPublicTraits][7]string{
	ptCommand:   {"지휘", "Command", "指揮", "指挥", "de commandement", "Kommando", "de mando"},
	ptAir:       {"공중", "Airborne", "空中", "空中", "aéromobile", "Luft", "aeromóvil"},
	ptAA:        {"대공", "Anti-Air", "対空", "防空", "de DCA", "Flak", "de defensa antiaérea"},
	ptTransport: {"수송", "Transport", "輸送", "运输", "de transport", "Transport", "de transporte"},
	ptSiege:     {"포격", "Bombard", "砲撃", "炮击", "de bombardement", "Artillerie", "de bombardeo"},
	ptLong:      {"장거리", "Long-Range", "長距離", "远程", "longue portée", "Langstrecke", "de largo alcance"},
	ptHeavy:     {"중장갑", "Heavy", "重装甲", "重甲", "(lourd)", "schwer", "(pesado)"},
	ptLight:     {"경장", "Light", "軽装", "轻装", "(léger)", "leicht", "(ligero)"},
	ptFast:      {"고속", "Fast", "高速", "高速", "rapide", "schnell", "de despliegue rápido"},
	ptAssault:   {"강습", "Assault", "強襲", "强袭", "d’assaut", "Sturm", "de asalto"},
	ptElite:     {"정예", "Elite", "精鋭", "精锐", "d’élite", "Elite", "de élite"},
}

// a trait the role title already says is not repeated ("강습 강습 선봉")
func publicTraitRedundant(t publicTrait, r Role) bool {
	switch t {
	case ptAA:
		return r == RAntiAir || r == RMobileAA || r == RNavalAA
	case ptAssault:
		return r == RAssault || r == RMelee
	case ptLong:
		return r == RSniper || r == RArtillery
	case ptHeavy:
		return r == RHeavyInf || r == RTank || r == RNavalHeavy
	case ptLight:
		return r == RLightVeh || r == RNavalLight
	case ptTransport:
		return r == RAirTrans || r == RTransport || r == RTrader
	case ptAir:
		return r >= RFighter && r <= RAirTrans
	case ptCommand:
		return r == RHero || r == RLeader
	case ptSiege:
		return r == RArtillery || r == RSuper
	}
	return false
}

type publicTitleParts struct {
	fac   string
	trait publicTrait
	role  Role
	num   int
	mark  string
}

var publicTitleIndex = map[string]publicTitleParts{}
var publicStemIndex = map[string]publicTitleParts{}

func publicFactionShortOf(f *SFFaction, lang int) string {
	if s, ok := publicFactionShort[f.Key]; ok {
		return s[lang]
	}
	return ""
}

func publicMedian(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	ys := append([]float64(nil), xs...)
	sort.Float64s(ys)
	return ys[len(ys)/2]
}

// publicAffiliationStems names the lines of one role in one faction (us: the first unit
// of each line, in roster order) and returns the Korean stems in the same order.
func publicAffiliationStems(f *SFFaction, role Role, us []*SFUnit) []string {
	n := len(us)
	traits := make([]publicTrait, n)
	if n > 1 {
		var hp, rng, spd, atk []float64
		minAge, allFly, allAA, allGar, allBlast, allHero := 99, true, true, true, true, true
		for _, u := range us {
			hp, rng, spd, atk = append(hp, u.U.HP), append(rng, u.U.Rng), append(spd, u.U.Spd), append(atk, u.U.Atk)
			if u.Age < minAge {
				minAge = u.Age
			}
			allFly = allFly && u.U.Fly
			allAA = allAA && u.U.AA > 0
			allGar = allGar && u.U.Garrison > 0
			allBlast = allBlast && u.U.Blast > 0
			allHero = allHero && u.Hero
		}
		mh, mr, ms, ma := publicMedian(hp), publicMedian(rng), publicMedian(spd), publicMedian(atk)
		ratio := func(v, m float64) float64 {
			if m <= 0 {
				return 1
			}
			return v / m
		}
		type cand struct {
			line  int
			trait publicTrait
			score float64
		}
		var cs []cand
		for i, u := range us {
			add := func(t publicTrait, s float64) {
				if !publicTraitRedundant(t, role) {
					cs = append(cs, cand{i, t, s})
				}
			}
			if u.Hero && !allHero {
				add(ptCommand, 3)
			}
			if u.U.Fly && !allFly {
				add(ptAir, 2.8)
			}
			if u.U.AA > 0 && !allAA {
				add(ptAA, 2.4)
			}
			if u.U.Garrison > 0 && !allGar {
				add(ptTransport, 1.6)
			}
			if u.U.Blast > 0 && !allBlast {
				add(ptSiege, 1.7)
			}
			if r := ratio(u.U.Rng, mr); r >= 1.3 && u.U.Rng >= 3 {
				add(ptLong, r)
			}
			if r := ratio(u.U.HP, mh); r >= 1.3 {
				add(ptHeavy, r)
			} else if r <= .75 {
				add(ptLight, 1/r)
			}
			if r := ratio(u.U.Spd, ms); r >= 1.2 {
				add(ptFast, r)
			}
			if r := ratio(u.U.Atk, ma); r >= 1.3 {
				add(ptAssault, r)
			}
			if u.Age > minAge {
				add(ptElite, 1.1+.1*float64(u.Age-minAge))
			}
		}
		sort.SliceStable(cs, func(a, b int) bool { return cs[a].score > cs[b].score })
		used := map[publicTrait]bool{}
		for _, c := range cs {
			if traits[c.line] == ptNone && !used[c.trait] {
				traits[c.line], used[c.trait] = c.trait, true
			}
		}
	}
	// lines left with the same words get a type number (the first keeps none)
	seen := map[publicTrait]int{}
	out := make([]string, n)
	for i := range us {
		seen[traits[i]]++
		num := 0
		if seen[traits[i]] > 1 {
			num = seen[traits[i]]
		}
		p := publicTitleParts{fac: f.Key, trait: traits[i], role: role, num: num}
		st := publicComposeTitle(f, p, 0, publicRoleTitles[role])
		publicStemIndex[st] = p
		out[i] = st
	}
	return out
}

func publicAffiliationTitle(stem, mark string) string {
	title := stem + mark
	if p, ok := publicStemIndex[stem]; ok {
		p.mark = mark
		publicTitleIndex[title] = p
	}
	return title
}

var publicLangIndex = map[string]int{"ko": 0, "en": 1, "ja": 2, "zh": 3, "fr": 4, "de": 5, "es": 6}

// publicComposeTitle builds the name in language index lang; role is the role title in that language.
func publicComposeTitle(f *SFFaction, p publicTitleParts, lang int, role string) string {
	fac := publicFactionShortOf(f, lang)
	if fac == "" && lang == 0 {
		fac = f.Name
	}
	trait := ""
	if p.trait != ptNone {
		trait = publicTraitWords[p.trait][lang]
	}
	num := ""
	if p.num > 0 {
		num = strconv.Itoa(p.num)
	}
	var parts []string
	join := func(sep string, xs ...string) string {
		parts = parts[:0]
		for _, x := range xs {
			if x != "" {
				parts = append(parts, x)
			}
		}
		return strings.Join(parts, sep)
	}
	var s string
	switch lang {
	case 0:
		if num != "" {
			num += "형"
		}
		s = join(" ", fac, trait, role, num)
	case 1:
		if num != "" {
			num = "Type " + num
		}
		s = join(" ", fac, trait, role, num)
	case 2, 3:
		if num != "" {
			num += "型"
		}
		head := fac
		if head != "" {
			head += "・"
			if lang == 3 {
				head = fac + "·"
			}
		}
		s = head + trait + role + num
	case 4:
		if num != "" {
			num = "type " + num
		}
		s = join(" ", role, trait, num, fac)
	case 5:
		if trait != "" {
			trait = "(" + trait + ")"
		}
		if num != "" {
			num = "Typ " + num
		}
		s = join(" ", role, trait, num, fac)
	case 6:
		if num != "" {
			num = "tipo " + num
		}
		s = join(" ", role, trait, num, fac)
	}
	return s + p.mark
}

// publicAffiliationTr translates a composed unit name into the current language.
func publicAffiliationTr(s string, depth int) (string, bool) {
	p, ok := publicTitleIndex[s]
	if !ok {
		return "", false
	}
	lang, ok := publicLangIndex[curLang]
	if !ok || lang == 0 {
		return s, true
	}
	f := sfByKey[p.fac]
	if f == nil || publicFactionShortOf(f, lang) == "" {
		return "", false
	}
	role, ok := trFind(publicRoleTitles[p.role], depth+1)
	if !ok {
		return "", false
	}
	return publicComposeTitle(f, p, lang, role), true
}

// publicFitName draws the selection-panel title at 17pt, stepping the font
// down (to 12pt) and finally clipping it so long translated affiliation
// names never run into the garrison slots or off the panel.
func publicFitName(dst *ebiten.Image, u *UI, name string, x, y, w float64) {
	size := 17.0
	for size > 12 {
		if tw, _ := u.measure(name, size, true); tw <= w {
			break
		}
		size--
	}
	dy := (17 - size) * 0.6 * u.Sc
	u.textRaw(dst, u.clip(name, w, size, true), x, y+dy, size, colGold, alignLeft, true)
}
