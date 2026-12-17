package main

// Mission titles are scoped by campaign. Never replace matching city, faction,
// hero or objective labels. The original name remains the terrain seed key.
type publicTitleChange struct {
	Campaign, Original         string
	KO, EN, ES, JA, ZH, FR, DE string
}

var publicTitleChanges = []publicTitleChange{
	{"윌리엄 월리스", "스털링 다리", "포스강을 반쯤 건넜을 때", "Halfway Across the Forth", "A mitad del Forth", "フォース川を半ば渡った時", "福斯河半渡之时", "Au milieu du Forth", "Mitten auf dem Forth"},
	{"윌리엄 월리스", "폴커크", "토르우드로 돌아갈 사람들", "Those Who Return to Torwood", "Los que vuelven a Torwood", "トーウッドへ帰る者たち", "托尔伍德的归人", "Ceux qui rentrent à Torwood", "Wer nach Torwood zurückkehrt"},
	{"잔 다르크", "오를레앙의 처녀", "생루에서 투렐까지", "From Saint-Loup to Les Tourelles", "De Saint-Loup a las Tourelles", "サン・ルーからトゥーレルへ", "从圣卢到图雷勒", "De Saint-Loup aux Tourelles", "Von Saint-Loup nach Les Tourelles"},
	{"아틸라", "카탈라우눔 평원", "수레로 두른 언덕", "A Hill Ringed with Wagons", "Un cerco de carros en la colina", "荷車に囲まれた丘", "车阵环绕的山丘", "Un cercle de chariots sur la colline", "Die Wagenburg auf dem Hügel"},
	{"알라리크", "프리기두스", "고트족이 맨 앞에 섰다", "The Goths Go First", "Los godos en primera línea", "先陣に立つゴート族", "哥特人为先锋", "Les Goths en première ligne", "Die Goten in vorderster Reihe"},
	{"알라리크", "그리스 약탈", "아테네는 금을 냈다", "Athens Paid in Gold", "Atenas pagó en oro", "アテネは黄金を差し出した", "雅典的赎金", "Athènes a payé en or", "Athen zahlte in Gold"},
	{"스포르차", "밀라노 공작", "빵을 기다리는 밀라노", "Milan Waits for Bread", "Milán espera el pan", "パンを待つミラノ", "米兰在等面包", "Milan attend son pain", "Mailand wartet auf Brot"},
	{"쾨텐 칸", "칼카 강", "서쪽 강에 닿을 때까지", "Until We Reach the Western River", "Hasta el río de poniente", "西の川にたどり着くまで", "直至西方的河畔", "Jusqu’au fleuve de l’ouest", "Bis zum Fluss im Westen"},
	{"트라야누스", "크테시폰", "티그리스 동쪽의 황제", "The Emperor East of the Tigris", "El emperador al este del Tigris", "ティグリス川の東に立つ皇帝", "底格里斯河东的皇帝", "L’empereur à l’est du Tigre", "Der Kaiser östlich des Tigris"},
	{"하랄 하르드라다", "니사 해전", "일흔 개의 노", "Seventy Oars", "Setenta remos", "七十本の櫂", "七十支桨", "Soixante-dix rames", "Siebzig Ruder"},
	{"하랄 하르드라다", "풀포드", "강과 늪 사이의 두 백작", "Two Earls Between River and Marsh", "Dos condes entre río y ciénaga", "川と沼に挟まれた二人の伯爵", "河与沼泽间的两位伯爵", "Deux comtes entre fleuve et marais", "Zwei Grafen zwischen Fluss und Moor"},
	{"하랄 하르드라다", "스탬퍼드 다리", "배에 두고 온 갑옷", "Armour Left Aboard", "La armadura quedó a bordo", "船に置いてきた鎧", "留在船上的铠甲", "L’armure restée à bord", "Die Rüstung blieb an Bord"},
	{"카롤루스 마르텔", "투르", "성 마르탱으로 가는 길목", "The Road to Saint Martin", "Camino de San Martín", "聖マルタン聖堂への道", "通往圣马丁教堂的要道", "Sur la route de Saint-Martin", "Der Weg nach Sankt Martin"},
	{"정복왕 윌리엄", "발에스뒤느", "공작에게 칼을 겨눈 사촌", "The Duke’s Rebel Cousin", "El primo rebelde del duque", "公爵に刃を向けた従兄弟", "表亲的剑指向公爵", "Le cousin rebelle du duc", "Der aufsässige Vetter des Herzogs"},
	{"정복왕 윌리엄", "헤이스팅스", "센락 언덕의 방패벽", "The Shield Wall on Senlac Hill", "El muro de escudos de Senlac", "センラックの丘の盾の壁", "森拉克山上的盾墙", "Le mur de boucliers de Senlac", "Der Schildwall von Senlac"},
	{"헨리 5세", "아쟁쿠르", "진창에 박은 말뚝", "Stakes in the Mud", "Estacas en el barro", "ぬかるみに打ち込んだ杭", "深陷泥中的木桩", "Des pieux dans la boue", "Pfähle im Schlamm"},
	{"천상의 왕국", "몽기사르", "아스칼론을 빠져나온 왕", "The King Who Escaped Ascalon", "El rey que escapó de Ascalón", "アスカロンを脱した王", "逃出阿什克隆的国王", "Le roi qui s’échappa d’Ascalon", "Der König, der aus Askalon entkam"},
	{"천상의 왕국", "예루살렘 공성전", "발리앙의 사흘", "Balian’s Three Days", "Los tres días de Balián", "バリアンの三日間", "巴利安的三天", "Les trois jours de Balian", "Balians drei Tage"},
	{"사자왕 리처드", "키프로스", "난파선과 은사슬", "Wrecks and Silver Chains", "Naufragios y cadenas de plata", "難破船と銀の鎖", "沉船与银链", "Épaves et chaînes d’argent", "Wracks und Silberketten"},
	{"사자왕 리처드", "아크레", "포위된 포위군", "The Besiegers Besieged", "Los sitiadores sitiados", "包囲された包囲軍", "围城者被围", "Les assiégeants assiégés", "Die belagerten Belagerer"},
	{"사자왕 리처드", "아르수프", "야파로 가는 나팔 소리", "Trumpets on the Road to Jaffa", "Trompetas camino de Jafa", "ヤッファへの道に響く角笛", "雅法路上的号角", "Trompettes sur la route de Jaffa", "Trompeten auf dem Weg nach Jaffa"},
	{"지중해의 패권", "레판토", "여섯 갈레아스가 앞장서다", "Six Galleasses Lead the Way", "Seis galeazas en vanguardia", "先陣を切る六隻のガレアス", "六艘加莱赛战舰开路", "Six galéasses en tête", "Sechs Galeassen voraus"},
	{"비잔티움의 황혼", "만지케르트", "해 질 녘에 사라진 후위", "The Rearguard Vanished at Dusk", "El ocaso se llevó la retaguardia", "夕暮れに消えた後衛", "暮色中消失的后卫", "L’arrière-garde disparue au couchant", "Die Nachhut schwand im Abendrot"},
	{"비잔티움의 황혼", "바페우스", "니코메디아로 가는 수레", "Wagons to Nicomedia", "Carros rumbo a Nicomedia", "ニコメディアへ向かう荷車", "驶往尼科米底亚的车队", "Chariots en route pour Nicomédie", "Wagen nach Nikomedia"},
	{"살라딘", "하틴의 뿔", "왕에게 남겨 둔 물 한 잔", "A Cup of Water for the King", "Un vaso de agua para el rey", "王のために残した一杯の水", "留给国王的一杯水", "Une coupe d’eau pour le roi", "Ein Becher Wasser für den König"},
	{"살라딘", "예루살렘", "성당을 비켜 간 돌", "Stones That Spared the Church", "Las piedras respetaron la iglesia", "聖堂をかすめた石弾", "避开教堂的飞石", "Les pierres ont épargné l’église", "Die Steine verschonten die Kirche"},
	{"살라딘", "아르수프", "후미를 노리는 기마궁수", "Horse Archers on Their Heels", "Arqueros a caballo a la zaga", "後尾を狙う騎馬弓兵", "紧追后军的弓骑兵", "Les archers montés à leurs trousses", "Berittene Schützen im Nacken"},
	{"칭기즈 칸", "부하라", "사막에서 온 기병", "Horsemen out of the Desert", "Jinetes del desierto", "砂漠から来た騎兵", "大漠来骑", "Cavaliers du désert", "Reiter aus der Wüste"},
	{"칭기즈 칸", "칼카 강", "아흐레의 거짓 후퇴", "Nine Days of Feigned Retreat", "Nueve días de retirada fingida", "九日間の偽りの退却", "九日佯退", "Neuf jours de retraite feinte", "Neun Tage zum Schein auf der Flucht"},
	{"칭기즈 칸", "레그니차", "보헤미아군이 오기 전에", "Before the Bohemians Arrive", "Antes de que lleguen los bohemios", "ボヘミア軍が来る前に", "趁波希米亚援军未至", "Avant l’arrivée des troupes de Bohême", "Bevor die Böhmen kommen"},
	{"칭기즈 칸", "모히", "사요강 남쪽의 여울", "The Southern Ford of the Sajó", "El vado meridional del Sajó", "シャイオ川南の浅瀬", "绍约河南的浅滩", "Le gué du sud sur la Sajó", "Die südliche Furt des Sajó"},
	{"프리트비라즈", "제1차 타라인", "바틴다의 성문을 다시 열다", "Bathinda’s Gates Reopen", "Bhatinda reabre sus puertas", "再び開くバティンダーの城門", "巴廷达城门重开", "Bathinda rouvre ses portes", "Bathinda öffnet wieder seine Tore"},
	{"프리트비라즈", "제2차 타라인", "시인만은 돌아가야 한다", "The Poet Must Return", "El poeta debe volver", "詩人だけは帰さねば", "唯有诗人必须归来", "Le poète doit rentrer", "Der Dichter muss heimkehren"},
	{"바부르", "파니파트", "가죽끈으로 이은 성벽", "A Wall Bound with Leather", "Una muralla atada con cuero", "革紐でつないだ城壁", "皮索连成的城墙", "Un rempart lié de cuir", "Ein Wall mit Leder verschnürt"},
	{"유비", "도원결의", "탁현의 세 의형제", "Three Sworn Brothers of Zhuo", "Tres hermanos de sangre de Zhuo", "涿県の義兄弟三人", "涿县三结义", "Les trois frères jurés de Zhuo", "Die drei Blutsbrüder von Zhuo"},
	{"유비", "적벽", "불길 너머 화용도", "Huarong Beyond the Flames", "Huarong, más allá de las llamas", "炎の向こうの華容道", "烽火尽处华容道", "Huarong par-delà les flammes", "Huarong jenseits der Flammen"},
	{"조조", "관도", "오소의 곡식이 타는 밤", "When Wuchao’s Grain Burns", "Arde el grano de Wuchao", "烏巣の兵糧が燃える夜", "夜焚乌巢粮草", "Quand brûle le grain de Wuchao", "Das Korn von Wuchao brennt"},
	{"손씨 가문", "낙양의 옥새", "잿더미 속 천자의 인장", "The Emperor’s Seal in the Ashes", "El sello imperial entre cenizas", "灰の中の玉璽", "灰烬中的传国玉玺", "Le sceau impérial sous les cendres", "Das Kaisersiegel in der Asche"},
	{"손씨 가문", "적벽의 불", "황개의 거짓 항복", "Huang Gai’s False Surrender", "La falsa rendición de Huang Gai", "黄蓋の偽りの降伏", "黄盖诈降", "La fausse reddition de Huang Gai", "Huang Gais vorgetäuschte Kapitulation"},
	{"임진왜란", "노량", "북소리를 멈추지 마라", "Let the Drums Sound On", "Que no callen los tambores", "太鼓の音を絶やすな", "战鼓莫停", "Que les tambours ne se taisent pas", "Die Trommeln dürfen nicht schweigen"},
	{"주원장", "파양호", "누선에 닿는 불씨", "Embers on the Tower Ships", "Ascuas en los barcos torre", "楼船に舞い落ちる火の粉", "火星落在楼船上", "Braises sur les navires à tours", "Glut auf den Turmschiffen"},
	{"타리크 이븐 지야드", "과달레테", "위티자의 아들들이 돌아설 때", "When Witiza’s Sons Turn", "Cuando los hijos de Witiza cambian de bando", "ウィティザの息子たちの裏切り", "威提扎之子倒戈之时", "Quand les fils de Witiza changent de camp", "Als Witizas Söhne überlaufen"},
	{"몬테수마", "슬픈 밤", "서쪽 둑길에 내리는 비", "Rain on the Western Causeway", "Lluvia en la calzada del oeste", "西の堤道に降る雨", "雨落西堤", "Pluie sur la chaussée de l’ouest", "Regen auf dem westlichen Damm"},
	{"라우타로", "투카펠", "불탄 요새의 교대 나팔", "Relief Calls at the Ruined Fort", "Relevo en el fuerte calcinado", "焼け落ちた砦に響く交代の角笛", "废堡上换防的号角", "La relève sonne au fort en ruine", "Wachwechsel am verbrannten Fort"},
	{"빈란드 사가", "카를세프니", "붉은 천 한 뼘", "A Handspan of Red Cloth", "Un palmo de tela roja", "手のひらほどの赤い布", "一掌宽的红布", "Un empan d’étoffe rouge", "Eine Handbreit roter Stoff"},
	{"하투샤의 군주들", "바빌론 약탈", "알레포 너머의 왕궁", "The Palace Beyond Aleppo", "El palacio más allá de Alepo", "アレッポの彼方の王宮", "阿勒颇之外的王宫", "Le palais au-delà d’Alep", "Der Palast jenseits von Aleppo"},
	{"람세스와 히타이트", "카데시", "아문 진영에 몰아친 전차", "Chariots at Amun’s Camp", "Carros ante el campamento de Amón", "アメンの陣に押し寄せる戦車", "战车突袭阿蒙大营", "Les chars au camp d’Amon", "Streitwagen vor Amuns Lager"},
	{"페르시아 전쟁에서 펠로폰네소스 전쟁까지", "마라톤", "함대보다 먼저 아테네로", "Beat the Fleet to Athens", "A Atenas antes que la flota", "艦隊より先にアテネへ", "抢在舰队前赶回雅典", "À Athènes avant la flotte", "Vor der Flotte nach Athen"},
	{"페르시아 전쟁에서 펠로폰네소스 전쟁까지", "시라쿠사", "포위군을 가두는 성벽", "Walls to Trap the Besiegers", "Muros para cercar al sitiador", "包囲軍を閉じ込める城壁", "困住围城军的高墙", "Des murs pour piéger les assiégeants", "Mauern um die Belagerer"},
	{"알렉산드로스와 후계자들", "카이로네이아", "열여덟 살 왕자의 돌격", "The Young Prince’s Charge", "La carga del joven príncipe", "十八歳の王子の突撃", "十八岁王子的冲锋", "La charge du jeune prince", "Der Sturmangriff des jungen Prinzen"},
	{"알렉산드로스와 후계자들", "그라니코스", "강둑 위의 총독들", "Satraps on the Riverbank", "Sátrapas en la ribera", "川岸に立つ総督たち", "河岸上的总督们", "Les satrapes sur la rive", "Satrapen am Flussufer"},
	{"알렉산드로스와 후계자들", "가우가멜라", "낫 달린 병거의 길", "The Path of the Scythed Chariots", "La senda de los carros falcados", "鎌付き戦車の通り道", "刃轮战车所过之处", "Le sillage des chars à faux", "Die Bahn der Sichelwagen"},
	{"알렉산드로스와 후계자들", "히다스페스", "폭우 속의 도하", "Crossing in the Monsoon", "Cruzar el río bajo el monzón", "豪雨の中の渡河", "暴雨中渡河", "La traversée sous la mousson", "Flussüberquerung im Monsun"},
	{"포에니 전쟁", "알프스를 넘어", "수루스가 넘은 눈길", "Surus in the Snow", "Surus entre la nieve", "スルスが越えた雪の峠", "苏鲁斯走过的雪路", "Surus dans la neige", "Surus im Schnee"},
	{"포에니 전쟁", "자마", "한니발의 귀향", "Hannibal Comes Home", "Aníbal vuelve a casa", "ハンニバルの帰郷", "汉尼拔归乡", "Le retour d’Hannibal", "Hannibals Heimkehr"},
	{"카이사르", "브리타니아", "흰 절벽 아래의 독수리", "The Eagle Below the White Cliffs", "El águila bajo los riscos blancos", "白い崖の下の鷲", "白崖下的鹰", "L’aigle sous les falaises blanches", "Der Adler unter den weißen Klippen"},
	{"카이사르", "알레시아", "두 겹의 성벽 사이", "Between Two Rings of Walls", "Entre dos anillos de murallas", "二重の城壁の間で", "两重城墙之间", "Entre deux enceintes", "Zwischen zwei Mauerringen"},
	{"카이사르", "파르살루스", "숨겨 둔 넷째 줄", "The Hidden Fourth Rank", "La cuarta fila oculta", "隠された第四列", "隐蔽的第四列", "Le quatrième rang caché", "Die verborgene vierte Reihe"},
	{"로마, 제국으로의 길", "악티움의 해협", "아그리파가 닫은 바다", "The Sea Agrippa Sealed", "Agripa cierra el mar", "アグリッパが封じた海", "阿格里帕封锁的海域", "Agrippa verrouille la mer", "Agrippa sperrt das Meer"},
	{"로마, 제국으로의 길", "네 황제의 해", "군단이 황제를 세우는 날", "When Legions Choose an Emperor", "Las legiones eligen emperador", "軍団が皇帝を選ぶ日", "军团拥立皇帝之日", "Les légions choisissent l’empereur", "Die Legionen wählen den Kaiser"},
	{"로마, 제국으로의 길", "크테시폰의 몸값", "황제의 빈 안장", "The Emperor’s Empty Saddle", "La montura vacía del emperador", "皇帝を待つ空の鞍", "皇帝的空鞍", "La selle vide de l’empereur", "Der leere Sattel des Kaisers"},
	{"로마, 제국으로의 길", "팔미라의 여왕", "제노비아의 마지막 기병", "Zenobia’s Last Horsemen", "Los últimos jinetes de Zenobia", "ゼノビア最後の騎兵", "芝诺比娅最后的骑兵", "Les derniers cavaliers de Zénobie", "Zenobias letzte Reiter"},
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
