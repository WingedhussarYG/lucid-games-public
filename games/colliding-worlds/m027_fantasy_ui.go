package main

import (
	"strings"
)

var continentWords = strings.NewReplacer(
	"궤도·우주 개발", "광역 대역사", "초공간 항로", "육로·해상 항로", "성간 물류", "지역 물류",
	"은하 정복", "대륙 정복", "새 은하", "새 대륙", "은하 지도", "대륙 지도", "은하", "대륙",
	"행성", "영지", "우주 거대구조물", "광역 대역사", "우주항", "교역소", "우주 항구", "교역소",
	"궤도", "광역", "전력", "마력", "함대", "수송대", "합금", "자재", "메가타워", "대첨탑", "아콜로지", "대성채",
)

func continentText(s string) string { return continentWords.Replace(s) }

var continentLocalWords = map[string]*strings.Replacer{
	"en": strings.NewReplacer("Orbital and Space Development", "Regional Great Works", "Space megastructures", "Regional Great Works", "Hyperspace", "Land and sea", "hyperspace", "land and sea", "Galaxy", "Continent", "galaxy", "continent", "Galactic", "Continental", "galactic", "continental", "Planets", "Territories", "planets", "territories", "Planet", "Territory", "planet", "territory", "Orbital", "Regional", "orbital", "regional", "Fezoras", "Caravanserai", "fezoras", "caravanserai", "Spaceport", "Caravanserai", "spaceport", "caravanserai", "Fleet", "Transports", "fleet", "transports", "Alloys", "Materials", "alloys", "materials", "Power", "Mana", "power", "mana", "Arcology", "Citadel", "arcology", "citadel"),
	"es": strings.NewReplacer("galaxia", "continente", "Galaxia", "Continente", "galáctica", "continental", "galáctico", "continental", "planetas", "territorios", "planeta", "territorio", "Planeta", "Territorio", "orbital", "regional", "espaciopuerto", "caravasar", "flota", "transporte", "aleaciones", "materiales", "energía", "maná", "arcología", "ciudadela"),
	"ja": strings.NewReplacer("銀河開拓", "大陸征服", "銀河", "大陸", "惑星", "領地", "宇宙港", "交易駅", "軌道", "広域", "艦隊", "輸送隊", "合金", "資材", "電力", "魔力", "アーコロジー", "大城塞"),
	"zh": strings.NewReplacer("银河开拓", "大陆征服", "银河", "大陆", "行星", "领地", "星球", "领地", "太空港", "商队驿站", "轨道", "区域", "舰队", "运输队", "合金", "建材", "电力", "魔力", "生态城", "大城堡"),
	"fr": strings.NewReplacer("galaxie", "continent", "Galaxie", "Continent", "galactique", "continental", "planètes", "territoires", "planète", "territoire", "Planète", "Territoire", "orbitale", "régionale", "orbital", "régional", "spatioport", "caravansérail", "flotte", "convoi", "alliages", "matériaux", "électricité", "mana", "arcologie", "citadelle"),
	"de": strings.NewReplacer("Galaxie", "Kontinent", "galaktisch", "kontinental", "Planeten", "Gebiete", "Planet", "Gebiet", "Orbital", "Regional", "orbital", "regional", "Raumhafen", "Karawanserei", "Raumhäfen", "Karawansereien", "Flotte", "Transportverband", "Legierungen", "Baustoffe", "Strom", "Mana", "Arkologie", "Zitadelle"),
}

func (u *UI) translate(s string) string {
	if !u.fantasyCampaign {
		return tr(s)
	}
	if curLang == "ko" {
		return continentText(s)
	}
	translated := tr(s)
	if words := continentLocalWords[curLang]; words != nil {
		return words.Replace(translated)
	}
	return translated
}
func (a *App) openContinent() {
	a.openGalaxy()
	a.gxu.continent = true
	a.gxu.civ = 0
	a.gxu.size = 1
	a.gxu.seed = continentDefaultSeed()
	a.gxu.page = 0
}
func continentProjectDef(d ColonyOrbitDef) ColonyOrbitDef {
	names := []string{"대성채 도시", "왕립 병기창", "대륙 교역망", "대마력 성소"}
	desc := []string{"영지의 주거 정원과 학술 생산을 늘리는 광역 성채입니다.", "영지의 원정 수송대를 보강하는 광역 병기창입니다.", "영지의 도로 수용량과 교역 수익을 높이는 교역망입니다.", "영지의 도시 전체에 마력을 공급하는 대성소입니다."}
	if d.Kind >= 0 && d.Kind < len(names) {
		d.Name, d.Desc = names[d.Kind], desc[d.Kind]
	}
	return d
}
func (a *App) continentMapRect() rect {

	r := a.gxMapRect()
	r.Y += 30 * a.ui.Sc
	r.H -= 60 * a.ui.Sc
	return r
}
