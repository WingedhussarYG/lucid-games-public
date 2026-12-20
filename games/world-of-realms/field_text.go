package main

// 한 유닛의 설명을 바꾸더라도 원래 수치와 조작 안내를 남긴다.
// 공격 분류와 생산 계열에는 영향을 주지 않는다.
const (
	fieldAxeText       = "긴 도끼를 양손으로 휘두르는 빠른 보병. 첫 공격 한 번은 짧게 돌진해 기본 공격력의 50% 추가 피해를 줍니다."
	fieldArambaiText   = "마니푸르의 기마 전술에서 착안한 병종입니다. 말 위에서 깃을 단 짧은 투창을 던집니다."
	fieldCamelText     = "낙타에 탄 병사가 물매로 돌을 날립니다."
	fieldPalaText      = "전차의 승무원 수는 추정입니다."
	fieldRepeaterText  = "연노의 작동 방식은 추정해 그렸습니다."
	fieldCoLoaText     = "세 날 청동촉은 발굴품을 참고했습니다. 신성한 쇠뇌 이야기는 전설입니다."
	fieldNodangText    = "색띠는 천보노 연구 완료를 나타냅니다. 추가 발사는 게임 효과입니다."
	fieldBerserkerText = "가죽옷과 무장은 전승을 바탕으로 재구성했습니다."
	fieldHattiName     = "측판 보강 전차"
	fieldSumerName     = "투창 수레"
	fieldHattiText     = "두 필이 끄는 전차입니다. 높인 측판 양옆에 방패를 덧댔습니다."
	fieldSumerText     = "네 바퀴 수레에 높은 앞가림판과 투창통을 달았습니다."
)

func describeFieldEquipment() {
	for _, entry := range []struct {
		ids  []int
		note string
	}{
		{[]int{1126, 1128}, fieldArambaiText},
		{[]int{1923}, fieldCamelText},
		{[]int{1738, 1740, 1759, 1761}, fieldPalaText},
		{[]int{repeaterID60, repeaterEID60}, fieldRepeaterText},
		{[]int{9292, 9293}, fieldCoLoaText},
		{[]int{nodangID60, nodangEID60}, fieldNodangText},
		{[]int{692, 694}, fieldBerserkerText},
	} {
		for _, id := range entry.ids {
			if u := GD.Units[id]; u != nil {
				if u.Desc != "" {
					u.Desc += " · "
				}
				u.Desc += entry.note
			}
		}
	}
}

func localiseFieldEquipment(lang string, m map[string]string) {
	col := map[string]int{"en": 1, "ja": 2, "zh": 3, "fr": 4, "de": 5, "es": 6}[lang]
	for _, r := range [][7]string{
		{fieldAxeText, "Fast infantry with a two-handed axe. Charges on the first attack, dealing 50% extra base damage.", "長柄の斧を両手で振るう俊足の歩兵。初撃で突進し、基本攻撃力の50%を追加で与えます。", "双手持长柄斧的快速步兵。首次攻击时短距离冲锋，额外造成基础攻击力50%的伤害。", "Infanterie rapide à la hache à deux mains. La charge initiale inflige 50 % de dégâts de base supplémentaires.", "Schnelle Infanterie mit Zweihandaxt. Beim ersten Angriff verursacht ein kurzer Ansturm 50 % zusätzlichen Grundschaden.", "Infantería rápida con hacha a dos manos. La carga inicial inflige un 50 % más de daño básico."},
		{fieldArambaiText, "Inspired by the mounted tactics of Manipur. Riders throw short, feathered darts.", "マニプルの騎馬戦術がモチーフ。馬上から羽の付いた短い投げ槍を投げます。", "灵感来自曼尼普尔的骑战战术。骑手在马背上投掷带尾羽的短镖。", "Ces cavaliers inspirés des tactiques du Manipur lancent de courts dards empennés.", "Nach dem Vorbild der Reiter von Manipur werfen die Krieger kurze, gefiederte Wurfpfeile.", "Inspirados en las tácticas de Manipur, estos jinetes lanzan dardos cortos con plumas."},
		{fieldCamelText, "A camel rider hurls stones with a sling.", "ラクダに乗った兵士が投石紐で石を飛ばします。", "骑手在骆驼背上用投石索掷石。", "Le cavalier lance des pierres à la fronde depuis son chameau.", "Ein Kamelreiter schleudert Steine mit einer Handschleuder.", "El jinete lanza piedras con una honda desde su camello."},
		{fieldPalaText, "The size of the chariot crew is an estimate.", "戦車の乗員数は推定です。", "战车乘员人数为推测。", "Le nombre de combattants à bord du char est estimé.", "Die Größe der Wagenbesatzung ist geschätzt.", "El número de tripulantes del carro es una estimación."},
		{fieldRepeaterText, "The repeating crossbow mechanism is a conjectural reconstruction.", "連弩の機構は推定復元です。", "连弩的运作机构为推测复原。", "Le mécanisme de l’arbalète à répétition est une reconstitution hypothétique.", "Der Mechanismus der Repetierarmbrust ist hypothetisch rekonstruiert.", "El mecanismo de la ballesta de repetición es una reconstrucción hipotética."},
		{fieldCoLoaText, "Excavated bronze points inspired the three fins. The sacred crossbow belongs to legend.", "三枚刃の青銅鏃は出土品を参考にしました。神の弩は伝説です。", "三翼青铜箭镞参考了出土文物。神弩的故事属于传说。", "Les pointes en bronze à trois ailettes s’inspirent de fouilles. L’arbalète sacrée relève de la légende.", "Dreiflügelige Bronzespitzen folgen Bodenfunden. Die heilige Armbrust stammt aus einer Legende.", "Las puntas de bronce de tres aletas se inspiran en hallazgos arqueológicos. La ballesta sagrada pertenece a la leyenda."},
		{fieldNodangText, "Bands mark completed Cheonbono research. The extra shot is a gameplay effect.", "色帯は千歩弩の研究完了を示します。追加射撃はゲーム上の効果です。", "色带表示千步弩研究完成。额外射击是游戏效果。", "Les bandes signalent la recherche du Cheonbono. Le tir supplémentaire est un effet de jeu.", "Farbbänder zeigen die abgeschlossene Cheonbono-Forschung. Der Zusatzschuss ist ein Spieleffekt.", "Las bandas indican que se ha investigado el Cheonbono. El disparo adicional es un efecto del juego."},
		{fieldBerserkerText, "The hide clothing and weapons are an interpretation of traditional accounts.", "毛皮の衣装と武装は伝承をもとに再構成しました。", "皮毛服饰与武装根据传说重构。", "Les peaux et les armes s’inspirent de récits traditionnels.", "Fellkleidung und Bewaffnung sind nach Überlieferungen gestaltet.", "El atuendo de piel y las armas se inspiran en relatos tradicionales."},
		{fieldHattiName, "Reinforced chariot", "側板強化戦車", "加固战车", "Char renforcé", "Verstärkter Streitwagen", "Carro reforzado"},
		{fieldSumerName, "Javelin wagon", "投槍戦車", "投矛战车", "Char à javelots", "Wurfspeerwagen", "Carro de jabalinas"},
		{fieldHattiText, "Two horses pull a chariot with shields on its raised side panels.", "二頭立ての戦車。高くした両側の板に盾を取り付けます。", "双马牵引，升高的侧板两侧附有盾牌。", "Deux chevaux tirent le char. Des boucliers renforcent ses flancs surélevés.", "Zwei Pferde ziehen den Wagen mit Schilden an den erhöhten Seitenwänden.", "Dos caballos tiran del carro. Los escudos refuerzan los laterales elevados."},
		{fieldSumerText, "A four-wheeled wagon with a high front guard and javelin cases.", "前面の防板と投槍筒を備えた四輪戦車。", "配有高前挡板与投矛筒的四轮战车。", "Char à quatre roues doté d’un haut panneau frontal et d’étuis à javelots.", "Vierrädriger Wagen mit hoher Frontwand und Speerköchern.", "Carro de cuatro ruedas con un frontal elevado y fundas para jabalinas."},
	} {
		m[r[0]] = r[col]
	}
}
