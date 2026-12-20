package main

// Mission titles are scoped by campaign. Never replace matching city, faction,
// hero or objective labels. The original name remains the terrain seed key.
type publicTitleChange struct {
	Campaign, Original         string
	KO, EN, ES, JA, ZH, FR, DE string
}

var publicTitleChanges = []publicTitleChange{
	{"잔 다르크", "오를레앙의 처녀", "생루에서 투렐까지", "From Saint-Loup to Les Tourelles", "De Saint-Loup a las Tourelles", "サン・ルーからトゥーレルへ", "从圣卢到图雷勒", "De Saint-Loup aux Tourelles", "Von Saint-Loup nach Les Tourelles"},
	{"살라딘", "하틴의 뿔", "하틴의 물 한 잔", "A Cup of Water at Hattin", "Un vaso de agua en Hattin", "ヒッティーンの一杯の水", "哈丁的一杯水", "Une coupe d’eau à Hattin", "Ein Becher Wasser bei Hattin"},
	{"임진왜란", "옥포", "옥포의 첫 승리", "First Victory at Okpo", "La primera victoria en Okpo", "玉浦の初勝利", "玉浦初捷", "Première victoire à Okpo", "Der erste Sieg bei Okpo"},
	{"임진왜란", "한산도", "날개를 펼친 학", "The Crane Spreads Its Wings", "La grulla despliega las alas", "翼を広げた鶴", "白鹤展翅", "La grue déploie ses ailes", "Der Kranich breitet die Flügel aus"},
	{"임진왜란", "진주성", "진주성의 등불", "The Lanterns of Jinju Fortress", "Los faroles de la fortaleza de Jinju", "晋州城の灯火", "晋州城的灯火", "Les lanternes de la forteresse de Jinju", "Die Lichter der Festung Jinju"},
	{"임진왜란", "행주산성", "언덕 위 행주산성", "Haengju Fortress on the Hill", "La fortaleza de Haengju en la colina", "丘の上の幸州山城", "山丘上的幸州山城", "Haengju, la forteresse sur la colline", "Haengju, die Festung auf dem Hügel"},
	{"임진왜란", "명량", "명량, 울부짖는 바다", "Myeongnyang, the Roaring Sea", "Myeongnyang, el mar embravecido", "鳴梁、咆哮する海", "鸣梁，怒吼之海", "Myeongnyang, la mer rugissante", "Myeongnyang, das brüllende Meer"},
	{"로마, 제국으로의 길", "네 황제의 해", "군단이 황제를 세우는 날", "When Legions Choose an Emperor", "Las legiones eligen emperador", "軍団が皇帝を選ぶ日", "军团拥立皇帝之日", "Les légions choisissent l’empereur", "Die Legionen wählen den Kaiser"},
	{"로마, 제국으로의 길", "크테시폰의 몸값", "황제의 빈 안장", "The Emperor’s Empty Saddle", "La montura vacía del emperador", "皇帝を待つ空の鞍", "皇帝的空鞍", "La selle vide de l’empereur", "Der leere Sattel des Kaisers"},
	{"살라딘", "예루살렘", "예루살렘 공방전", "The Siege of Jerusalem", "El asedio de Jerusalén", "エルサレム攻防戦", "耶路撒冷攻防战", "Le siège de Jérusalem", "Die Belagerung Jerusalems"},
	{"임진왜란", "노량", "노량의 북소리", "The Drums of Noryang", "Los tambores de Noryang", "露梁の太鼓", "露梁的战鼓", "Les tambours de Noryang", "Die Trommeln von Noryang"},
}

type publicMissionName struct{ Campaign, Title string }

var publicNames = map[publicMissionName]string{}
var originalNames = map[publicMissionName]string{}

func applyPublicMissionTitles() {
	// An intermediate public label can also occur in save headers.
	const previous = "왕에게 남겨 둔 물 한 잔"
	publicNames[publicMissionName{"살라딘", previous}] = "하틴의 물 한 잔"
	originalNames[publicMissionName{"살라딘", previous}] = "하틴의 뿔"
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
