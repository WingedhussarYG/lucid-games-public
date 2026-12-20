package main

import "strings"

// A faction which can also play in regular matches must keep its regular
// roster there. Only player copies carry the match-specific flag.
func (c *CivData) ancientArms() bool {
	return c != nil && (c.ancientBattle || c.Ancient == AncientOnly)
}

const (
	techArrowheads        = 97247
	regularRosterTip      = "일반전에서는 문명과 시대에 따라 건물과 병종, 연구할 수 있는 기술이 달라집니다."
	ancientRosterTip      = "고대전에서는 기본 문명 27개 중 하나를 선택합니다. 문명 제한을 해제해도 화약 무기와 현대 예비대는 사용할 수 없습니다."
	ancientCampaignHelp   = "[고대 문명] 캠페인 26개에 임무가 153개 있습니다. 고대전에서는 철기 제국기에 서기관 학당에서 화살촉 개량을 연구해 궁병의 공격력을 1 높일 수 있습니다."
	arrowheadName         = "화살촉 개량"
	arrowheadEffect       = "궁병과 기마 궁병, 코끼리 등 사수의 공격력 +1"
	ancientReserveMessage = "고대전에서는 현대 예비대를 부를 수 없습니다."
	ancientRaiderText     = "철퇴 중기병. 건물에는 거리 3에서 돌을 던집니다. 반경 1칸 내 적의 이동을 5초간 막고 공격력을 20% 낮춥니다. 재사용 12초, 대상별 재적용 간격 12초."
)

// The old study also unlocked guns. Retain its price, research time, age,
// building and archer selector, without setting the firearm unlock bit.
func prepareAncientArms() {
	if t := GD.Techs[47]; t != nil {
		GD.Techs[techArrowheads] = &TechData{ID: techArrowheads, Name: arrowheadName, Int: "improved_arrowheads", Desc: arrowheadEffect, Cost: t.Cost, Time: t.Time}
	}
	for _, c := range GD.Civs {
		if c.Ancient == AncientOnly {
			c.filterAncientArms()
		}
	}
}

// Unlike armour class 23, this list also covers unclassified artillery,
// demolition boats, incendiary rockets, fire lances and the modern reserves.
// Do not infer gunpowder from fire, splash or the source of a cloned unit:
// the ancient stone ships and the oil-jar galleys are independent designs.
func ancientReplacement(id int) int {
	if modRT != nil {
		id = modRT.rootOf(id)
	}
	switch id {
	case 5, 46, singiID:
		return aImpBowman
	case 557, singiEID:
		return aCompBowman
	case 771:
		return aHorseArcher
	case 773:
		return aHeavyHorseArcher
	case elephantGunID:
		return aEleArcher
	case elephantGunEliteID:
		return aEleArcher2
	case 1901:
		return aHoplite
	case 1903:
		return aPhalanx
	case 1911:
		return aSlinger2
	case 440:
		return 1258
	case 36, 1904, hwachaID:
		return aStoneThrower
	case 1709, 1907, heavyHwachaID:
		return aHeavyCatapult
	case 1001, 1704:
		return aBallista
	case 1003, 1706:
		return aHelepolis
	case 420, 831:
		return aCatTrireme
	case 691, 832:
		return aJuggernaut
	case panokseon57:
		return aTrireme
	case 1104, 527:
		return aFireGalley
	case 528:
		return aFireGalley2
	// Sheep also have a 900xx ID. Never treat the entire range as reserves.
	case 90001, 90002, 90003, 90004, 90005, 90020, 90021, 90022, 90023, 90024, 90025, 90026:
		return aBallista
	}
	if u := GD.Units[id]; u != nil && (u.Cat == "gunner" || hasArmor(u, 23)) {
		switch u.Cat {
		case "ship":
			return aCatTrireme
		case "siege":
			return aStoneThrower
		case "horsearcher":
			return aHorseArcher
		default:
			return aImpBowman
		}
	}
	return 0
}

// Called after civilisation copying/era conversion and after diplomacy.
// UU and the sorted lists may still share storage with the stock civilisation.
func (c *CivData) filterAncientArms() {
	if !c.ancientArms() {
		return
	}
	// Scenario-only conversions inherit the regular faction's text. Remove
	// bonuses for equipment no longer present on the player's information page.
	if c.ancientBattle {
		switch c.Key {
		case "osman":
			c.Type = "공성 무기"
		case "jurchen_jin":
			c.Type = "중기병"
		case "haedong":
			c.Type = "산성"
		}
		if strings.Contains(c.Team, "화약") {
			c.Team = "없음"
		}
		for i := len(c.Bonuses) - 1; i >= 0; i-- {
			if strings.Contains(c.Bonuses[i], "화약") {
				c.Bonuses = append(c.Bonuses[:i:i], c.Bonuses[i+1:]...)
			}
		}
	}
	for id := range c.unitSet {
		if ancientReplacement(id) != 0 {
			delete(c.unitSet, id)
		}
	}
	var unique []CivUU
	for _, u := range c.UU {
		if ancientReplacement(u.ID) != 0 {
			continue
		}
		if ancientReplacement(u.Elite) != 0 {
			u.Elite = 0
		}
		unique = append(unique, u)
	}
	c.UU = unique
	delete(c.bldSet, bdefs[BBombard].DataID)
	delete(c.techSet, 47)
	delete(c.techSet, 64)
	if GD.Techs[techArrowheads] != nil {
		c.techSet[techArrowheads] = true
	}
	syncCiv57(c)
}

// Mission scripts and old saves can name a unit directly, including units
// outside the production tree. Preserve the individual and its role, without
// adding a second production line or granting any research to its owner.
func (g *Game) ancientSpawnID(owner, id int, x, y float64) int {
	if owner < 0 || owner >= len(g.P) || !g.P[owner].Civ.ancientArms() {
		return id
	}
	if id == 529 && g.S.Campaign != nil && g.P[owner].Civ.Key == "dongwu" { // Huang Gai's surrender ship
		return aFireGalley
	}
	if next := ancientReplacement(id); next != 0 {
		if u := GD.Units[id]; u != nil && u.Amphib && g.Map != nil && g.Map.In(int(x), int(y)) && g.Map.At(int(x), int(y)) == TWater {
			return aWarGalley
		}
		return next
	}
	return id
}

// Run after restoring stats so that health is scaled from the old maximum.
// Keep the same entity ID, footprint, build progress, garrison and targets.
// The existing queue validator refunds unavailable units and upgrades once.
func (g *Game) restoreAncientArms(e *Ent) {
	if e.Owner < 0 || e.Owner >= len(g.P) || !g.P[e.Owner].Civ.ancientArms() {
		return
	}
	p := g.P[e.Owner]
	old := e.St
	switch e.T {
	case EUnit:
		id := g.ancientSpawnID(e.Owner, e.U.ID, e.X, e.Y)
		// The campaign object is attached later in the load sequence.
		if id == 529 && e.Label == "황개의 항복선" {
			id = aFireGalley
		}
		if id != e.U.ID {
			e.U = GD.Units[id]
			e.CheatUnit = ""
			e.St = entStats(p, e)
		}
	case EBuilding:
		for i := range e.BQueue {
			if e.BQueue[i].Tech == 47 {
				e.BQueue[i].Tech = techArrowheads
			}
		}
		if e.BK == BBombard {
			e.BK = BTower
			e.St = buildingStats(p, e.BK)
			e.St = g.tacLoadBldStats(e)
		}
	}
	if old != nil && old.HP > 0 && old != e.St {
		e.HP = e.HP / old.HP * e.St.HP
	}
}

// On transfer, return the original payer's barred orders before ownership
// changes. Loaded queues go through cleanQueues55 instead.
func (g *Game) cancelAncientTransferOrders(e *Ent, to int) {
	if e.T != EBuilding || e.Owner < 0 || e.Owner >= len(g.P) || !g.P[to].Civ.ancientArms() {
		return
	}
	for i := len(e.BQueue) - 1; i >= 0; i-- {
		q := e.BQueue[i]
		if q.Tech == 47 || q.Tech == 64 || q.Tech < 0 && ancientReplacement(-q.Tech) != 0 || q.Unit != 0 && ancientReplacement(q.Unit) != 0 {
			g.CancelQueue(g.P[e.Owner], e, i)
		}
	}
}

// A saved squad has a second copy of the unit ID. Do not reuse its
// prepaid reinforcements for a different unit or refund them twice.
func (g *Game) restoreAncientSquads() {
	for _, sq := range g.Tac.Squads {
		if sq == nil || sq.Owner < 0 || sq.Owner >= len(g.P) || !g.P[sq.Owner].Civ.ancientArms() {
			continue
		}
		if id := ancientReplacement(sq.UID); id != 0 {
			sq.UID = id
			if sq.Pending > 0 {
				g.P[sq.Owner].Refund(sq.ReCost.Scale(float64(sq.Pending)))
				sq.Pending, sq.ReB, sq.ReT, sq.ReCost = 0, 0, 0, Cost{}
			}
		}
	}
}

// The Hunnic rider already throws a stone (projectile 1, no blast).
// Its ancient description should not advertise an explosive.
func unitDescForArms(c *CivData, u *UnitData) string {
	if u == nil {
		return ""
	}
	if desc := serviceDescription(c, u); desc != "" {
		return desc
	}
	if c.ancientArms() {
		switch u.ID {
		case 755, 757, 886, 887:
			return ancientRaiderText
		}
	}
	return u.Desc
}

func localiseAncientArms(code string, m map[string]string) {
	tips := map[string][3]string{
		"en": {"In a regular match, your civilisation and age determine the buildings, units and technologies available.", "Choose from 27 base civilisations in ancient battles. Gunpowder weapons and modern reserves remain unavailable even with an unrestricted tech tree.", "[Ancient Civilisations] There are 153 missions in 26 campaigns. In ancient battles, research Improved arrowheads at the Scribes' School in the Iron Empire Phase to give archers +1 attack."},
		"ja": {"通常戦では、文明と時代によって使用できる建物・兵種・技術が変わります。", "古代戦の基本文明は27種類です。文明制限を解除しても、火薬兵器と現代の予備部隊は使用できません。", "【古代文明】26のキャンペーンに153の任務があります。古代戦では鉄器帝国期に書記学堂で「矢じりの改良」を研究すると、弓兵の攻撃力が1上がります。"},
		"zh": {"常规战中，可用的建筑、兵种和科技取决于文明和时代。", "古代战役提供27个基础文明。即使解除文明限制，也不能使用火药武器和现代预备队。", "【古代文明】26个战役共含153个任务。在古代战役中，进入铁器帝国期后可在书吏学堂研究“改良箭镞”，使弓手攻击力提高1点。"},
		"es": {"En las partidas normales, las construcciones, las unidades y las tecnologías dependen de la civilización y la época.", "En las batallas antiguas puedes elegir entre 27 civilizaciones básicas. Las armas de pólvora y las reservas modernas siguen sin estar disponibles incluso con el árbol sin restricciones.", "[Civilizaciones antiguas] Hay 153 misiones en 26 campañas. En la fase de los imperios del hierro, investiga Puntas de flecha mejoradas en la Escuela de escribas para dar +1 de ataque a los arqueros."},
		"fr": {"En partie normale, les bâtiments, unités et technologies disponibles dépendent de la civilisation et de l’époque.", "Les batailles antiques proposent 27 civilisations de base. Les armes à poudre et les réserves modernes restent indisponibles même avec l’arbre sans restrictions.", "[Civilisations antiques] Les 26 campagnes comptent 153 missions. À la phase des empires du fer, étudiez les Pointes de flèche améliorées à l’École des scribes pour donner +1 en attaque aux archers."},
		"de": {"In regulären Partien hängen die verfügbaren Gebäude, Einheiten und Technologien von der Zivilisation und der Epoche ab.", "In antiken Schlachten stehen 27 Grundzivilisationen zur Wahl. Auch mit uneingeschränktem Technologiebaum sind Schießpulverwaffen und moderne Reserven nicht verfügbar.", "[Antike Zivilisationen] Die 26 Kampagnen umfassen 153 Missionen. Erforscht in der Eisenreichsphase an der Schreiberschule „Verbesserte Pfeilspitzen“, um den Angriff der Bogenschützen um 1 zu erhöhen."},
	}
	if row, ok := tips[code]; ok {
		m[regularRosterTip], m[ancientRosterTip], m[ancientCampaignHelp] = row[0], row[1], row[2]
	}
	rows := map[string][4]string{
		"ko": {arrowheadName, arrowheadEffect, ancientReserveMessage, ancientRaiderText},
		"en": {"Improved arrowheads", "Archers, mounted archers and elephant archers gain +1 attack.", "Modern reserves are unavailable in ancient battles.", "Heavy cavalry with maces. Throws stones at buildings from range 3. Stops enemies within 1 tile for 5 s and reduces their attack by 20%. Cooldown and immunity per target last 12 s."},
		"es": {"Puntas de flecha mejoradas", "Los arqueros a pie, a caballo y sobre elefantes ganan +1 de ataque.", "Las reservas modernas no están disponibles en las batallas antiguas.", "Caballería pesada con mazas. Lanza piedras a edificios a distancia 3. Inmoviliza durante 5 s a los enemigos en un radio de 1 casilla y reduce su ataque un 20 %. Recarga e inmunidad por objetivo de 12 s."},
		"ja": {"矢じりの改良", "弓兵・騎射兵・象上の射手の攻撃力 +1", "古代戦では現代の予備部隊を呼べません。", "棍棒を持つ重騎兵。射程3で建物に投石。半径1マス以内の敵の移動を5秒間止め、攻撃力を20%低下させる。再使用と同じ敵への再適用は12秒後。"},
		"zh": {"改良箭镞", "步弓手、骑射手和象背弓手的攻击力 +1", "古代战役中无法召唤现代预备队。", "手持钉锤的重骑兵。可向建筑投石，射程3格。使半径1格内的敌人定身5秒，攻击力降低20%。冷却时间和同一目标的免疫时间均为12秒。"},
		"fr": {"Pointes de flèche améliorées", "Les archers à pied, à cheval et sur éléphant gagnent +1 en attaque.", "Les réserves modernes sont indisponibles dans les batailles de l’Antiquité.", "Cavalerie lourde armée de masses. Lance des pierres sur les bâtiments à portée 3. Immobilise les ennemis dans un rayon de 1 case pendant 5 s et réduit leur attaque de 20 %. Recharge et immunité par cible de 12 s."},
		"de": {"Verbesserte Pfeilspitzen", "Bogenschützen zu Fuß, zu Pferd und auf Elefanten erhalten +1 Angriff.", "In antiken Schlachten stehen keine modernen Reserven bereit.", "Schwere Reiter mit Streitkolben. Werfen Steine auf Gebäude in Reichweite 3. Halten Gegner im Umkreis von 1 Feld für 5 s an und senken ihren Angriff um 20 %. Abklingzeit und Immunität je Ziel betragen 12 s."},
	}
	if row, ok := rows[code]; ok {
		for i, key := range rows["ko"] {
			m[key] = row[i]
		}
	}
}
