package main

// Mission titles are scoped by campaign. Never replace matching city, faction,
// hero or objective labels. The original name remains the terrain seed key.
type publicTitleChange struct {
	Campaign, Original         string
	KO, EN, ES, JA, ZH, FR, DE string
}

var publicTitleChanges = []publicTitleChange{
	{"잔 다르크", "오를레앙의 처녀", "생루에서 투렐까지", "From Saint-Loup to Les Tourelles", "De Saint-Loup a las Tourelles", "サン・ルーからトゥーレルへ", "从圣卢到图雷勒", "De Saint-Loup aux Tourelles", "Von Saint-Loup nach Les Tourelles"},
	{"살라딘", "하틴의 뿔", "왕에게 남겨 둔 물 한 잔", "A Cup of Water for the King", "Un vaso de agua para el rey", "王のために残した一杯の水", "留给国王的一杯水", "Une coupe d’eau pour le roi", "Ein Becher Wasser für den König"},
	{"로마, 제국으로의 길", "네 황제의 해", "군단이 황제를 세우는 날", "When Legions Choose an Emperor", "Las legiones eligen emperador", "軍団が皇帝を選ぶ日", "军团拥立皇帝之日", "Les légions choisissent l’empereur", "Die Legionen wählen den Kaiser"},
	{"로마, 제국으로의 길", "크테시폰의 몸값", "황제의 빈 안장", "The Emperor’s Empty Saddle", "La montura vacía del emperador", "皇帝を待つ空の鞍", "皇帝的空鞍", "La selle vide de l’empereur", "Der leere Sattel des Kaisers"},
	{"살라딘", "예루살렘", "예루살렘 공방전", "The Siege of Jerusalem", "El asedio de Jerusalén", "エルサレム攻防戦", "耶路撒冷攻防战", "Le siège de Jérusalem", "Die Belagerung Jerusalems"},
	{"임진왜란", "노량", "노량의 북소리", "The Drums of Noryang", "Los tambores de Noryang", "露梁の太鼓", "露梁的战鼓", "Les tambours de Noryang", "Die Trommeln von Noryang"},
}

type publicMissionName struct{ Campaign, Title string }

var publicNames = map[publicMissionName]string{}
var originalNames = map[publicMissionName]string{}

func applyPublicMissionTitles() {
	for _, row := range publicTitleChanges {
		publicNames[publicMissionName{row.Campaign, row.Original}] = row.KO
		originalNames[publicMissionName{row.Campaign, row.KO}] = row.Original
	}
	for _, c := range campData {
		for _, s := range c.Ms {
			if title, ok := publicNames[publicMissionName{c.Name, s.Title}]; ok {
				s.Title = title
			}
		}
	}
}

func originalMissionTitle(campaign, title string) string {
	if old, ok := originalNames[publicMissionName{campaign, title}]; ok {
		return old
	}
	return title
}

func localisePublicMissionTitles(lang string, catalog map[string]string) {
	for _, row := range publicTitleChanges {
		var title string
		switch lang {
		case "en":
			title = row.EN
		case "es":
			title = row.ES
		case "ja":
			title = row.JA
		case "zh":
			title = row.ZH
		case "fr":
			title = row.FR
		case "de":
			title = row.DE
		default:
			continue
		}
		catalog[row.KO] = title
	}
}
