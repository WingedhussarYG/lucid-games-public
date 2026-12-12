package main

import (
	"sort"
	"strings"
	"unicode"
)

// Skirmish faction picker order: the names as shown, in the alphabetical order of
// the interface language (가나다 for Korean, gojūon for Japanese, pinyin for
// Chinese, accent-blind A-Z for the European languages). The SF and fantasy lists
// stay separate (each family is its own tab); only the order inside a list changes.

// pickerSortCivs sorts in place by the shown name.
func pickerSortCivs(cs []*CivData) {
	keys := make(map[*CivData]string, len(cs))
	shown := make(map[*CivData]string, len(cs))
	for _, c := range cs {
		shown[c] = tr(c.Name)
		keys[c] = factionCollateKey(shown[c], curLang)
	}
	sort.SliceStable(cs, func(i, j int) bool {
		a, b := cs[i], cs[j]
		if keys[a] != keys[b] {
			return keys[a] < keys[b]
		}
		if shown[a] != shown[b] {
			return shown[a] < shown[b]
		}
		return a.Key < b.Key
	})
}

// factionCollateKey turns a shown faction name into a string whose byte order is
// the alphabetical order of lang.
func factionCollateKey(name, lang string) string {
	switch lang {
	case "ko":
		return collateDrop(name, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsPunct(r) }, unicode.ToLower)
	case "ja":
		reading, ok := factionReadingJa[name]
		if !ok {
			reading = name
		}
		return collateKana(reading)
	case "zh":
		if p, ok := factionPinyinZh[name]; ok {
			return p
		}
		return name
	}
	return collateLatin(name, lang)
}

func collateDrop(s string, drop func(rune) bool, fold func(rune) rune) string {
	var b strings.Builder
	for _, r := range s {
		if !drop(r) {
			b.WriteRune(fold(r))
		}
	}
	return b.String()
}

var latinFold = map[rune]string{
	'à': "a", 'á': "a", 'â': "a", 'ã': "a", 'ä': "a", 'å': "a", 'æ': "ae", 'ç': "c",
	'è': "e", 'é': "e", 'ê': "e", 'ë': "e", 'ì': "i", 'í': "i", 'î': "i", 'ï': "i",
	'ò': "o", 'ó': "o", 'ô': "o", 'õ': "o", 'ö': "o", 'ø': "o", 'œ': "oe", 'ß': "ss",
	'ù': "u", 'ú': "u", 'û': "u", 'ü': "u", 'ý': "y", 'ÿ': "y", 'º': "o", 'ª': "a",
}

// collateLatin: case and accents ignored, punctuation dropped, word breaks kept
// (so "Kabila Vanguard" comes before "Kabilas"). Spanish keeps ñ as its own letter
// after n.
func collateLatin(s, lang string) string {
	var b strings.Builder
	space := false
	for _, r := range strings.ToLower(s) {
		switch {
		case unicode.IsSpace(r) || r == '-':
			space = b.Len() > 0
			continue
		case unicode.IsPunct(r):
			continue
		}
		if space {
			b.WriteByte(' ')
			space = false
		}
		if r == 'ñ' && lang == "es" {
			b.WriteString("n\x7f")
		} else if f, ok := latinFold[r]; ok {
			b.WriteString(f)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// collateKana: katakana read as hiragana, small kana as full size, voiced marks
// after the plain sound (か < が < き), long-vowel marks and dots ignored.
// Anything that is not kana (a kanji the reading table does not cover) sorts after.
func collateKana(s string) string {
	var base, marks strings.Builder
	for _, r := range s {
		if r >= 'ァ' && r <= 'ヶ' {
			r -= 'ァ' - 'ぁ'
		}
		if r == 'ー' || r == '・' || unicode.IsSpace(r) || unicode.IsPunct(r) {
			continue
		}
		m := byte('0')
		if p, ok := kanaPlain[r]; ok {
			r, m = p.r, p.mark
		}
		base.WriteRune(r)
		marks.WriteByte(m)
	}
	return base.String() + "\x00" + marks.String()
}

var kanaPlain = func() map[rune]struct {
	r    rune
	mark byte
} {
	m := map[rune]struct {
		r    rune
		mark byte
	}{}
	for _, r := range "かきくけこさしすせそたちつてとはひふへほ" {
		m[r+1] = struct {
			r    rune
			mark byte
		}{r, '1'}
	}
	for _, r := range "はひふへほ" {
		m[r+2] = struct {
			r    rune
			mark byte
		}{r, '2'}
	}
	m['ゔ'] = struct {
		r    rune
		mark byte
	}{'う', '1'}
	for _, r := range "ぁぃぅぇぉっゃゅょゎ" {
		m[r] = struct {
			r    rune
			mark byte
		}{r + 1, '0'}
	}
	return m
}()

// Readings of the Japanese faction names (kanji cannot be ordered without them).
// Names made only of kana need no entry.
var factionReadingJa = map[string]string{
	"エルサ連合":          "えるされんごう",
	"エバ帝国":           "えばていこく",
	"カパシア王国":         "かぱしあおうこく",
	"新ベロキア":          "しんべろきあ",
	"ジペン戦隊":          "じぺんせんたい",
	"超新星連盟":          "ちょうしんせいれんめい",
	"超新星反乱軍":         "ちょうしんせいはんらんぐん",
	"ウマル古王国":         "うまるこおうこく",
	"カビラ先鋒軍":         "かびらせんぽうぐん",
	"カビラ主力艦隊":        "かびらしゅりょくかんたい",
	"カビラ収穫隊":         "かびらしゅうかくたい",
	"連合軍":            "れんごうぐん",
	"ソ連軍":            "それんぐん",
	"イロイン共和国第4吸血鬼軍団": "いろいんきょうわこくだいよんきゅうけつきぐんだん",
	"イロイン共和国軍":       "いろいんきょうわこくぐん",
	"コロンビア連邦軍":       "ころんびあれんぽうぐん",
	"クラシア共和国議会私兵":    "くらしあきょうわこくぎかいしへい",
	"クラシア共和国ヘクター":    "くらしあきょうわこくへくたー",
	"レオナード王国":        "れおなーどおうこく",
	"ガビン神政王国":        "がびんしんせいおうこく",
	"堕落したヘテボザン反乱軍":   "だらくしたへてぼざんはんらんぐん",
	"ヘテボザン帝国":        "へてぼざんていこく",
	"エトルリア帝国":        "えとるりあていこく",
	"次元評議会":          "じげんひょうぎかい",
	"宇宙蛮族":           "うちゅうばんぞく",
	"キングダム主力艦隊":      "きんぐだむしゅりょくかんたい",
	"キングダム協力勢力":      "きんぐだむきょうりょくせいりょく",
	"ヘテボザン盟約団":       "へてぼざんめいやくだん",
	"セルニア連邦":         "せるにあれんぽう",
	"ヤミン部族連盟":        "やみんぶぞくれんめい",
	"変異体軍団":          "へんいたいぐんだん",
	"星間通商同盟":         "せいかんつうしょうどうめい",
	"汎アジア連盟":         "はんあじあれんめい",
	"ヴァレンタイン騎士団":     "ゔぁれんたいんきしだん",
	"変異蛮族":           "へんいばんぞく",
	"ロムリア共和国軍":       "ろむりあきょうわこくぐん",
	"トランシルヴァニア連邦軍":   "とらんしるゔぁにあれんぽうぐん",
	"キングダム現地信徒":      "きんぐだむげんちしんと",
	"シリエン魔法師会":       "しりえんまほうしかい",
	"血の鉤爪団":          "ちのかぎづめだん",
	"アウレリアン聖約会":      "あうれりあんせいやくかい",
	"キングダム不死者派":      "きんぐだむふししゃは",
	"キングダム不死軍閥":      "きんぐだむふしぐんばつ",
	"地獄軍団":           "じごくぐんだん",
	"ハーフメン傭兵団":       "はーふめんようへいだん",
	"ソンファン帝国":        "そんふぁんていこく",
	"オリウス帝国":         "おりうすていこく",
	"ヘテボザン追放艦隊":      "へてぼざんついほうかんたい",
	"外宇宙組合":          "がいうちゅうくみあい",
	"次元評議会辺境同盟":      "じげんひょうぎかいへんきょうどうめい",
	"旧ベロキア":          "きゅうべろきあ",
	"ミル竜帝国":          "みるりゅうていこく",
	"超新星無人機甲団":       "ちょうしんせいむじんきこうだん",
	"次元評議会再建団":       "じげんひょうぎかいさいけんだん",
	"北部イロイン王国軍":      "ほくぶいろいんおうこくぐん",
	"ハラム帝国":          "はらむていこく",
	"マンクピ連合王国":       "まんくぴれんごうおうこく",
	"自由の息子たち":        "じゆうのむすこたち",
	"ブランディア":         "ぶらんでぃあ",
	"シリエン夜森守備隊":      "しりえんよもりしゅびたい",
	"変異角獣部族":         "へんいかくじゅうぶぞく",
	"変異荒野部族":         "へんいこうやぶぞく",
	"キングダム地下信徒":      "きんぐだむちかしんと",
	"ハルグリム雪原戦士団":     "はるぐりむせつげんせんしだん",
	"キングダム北部軍閥":      "きんぐだむほくぶぐんばつ",
	"変異洞窟部族":         "へんいどうくつぶぞく",
	"キングダム鉄工信徒":      "きんぐだむてっこうしんと",
	"アトランティカ帝国":      "あとらんてぃかていこく",
	"ハーフメン鉱脈守備隊":     "はーふめんこうみゃくしゅびたい",
}

// Pinyin (tone numbers) of the Chinese faction names, syllable by syllable as in a
// dictionary.
var factionPinyinZh = map[string]string{
	"伊尔凯因":    "yi1 er3 kai3 yin1",
	"埃尔萨联盟":   "ai1 er3 sa4 lian2 meng2",
	"伊娃帝国":    "yi1 wa2 di4 guo2",
	"卡帕西亚王国":  "ka3 pa4 xi1 ya4 wang2 guo2",
	"新贝洛基亚":   "xin1 bei4 luo4 ji1 ya4",
	"吉蓬舰队":    "ji2 peng2 jian4 dui4",
	"超新星同盟":   "chao1 xin1 xing1 tong2 meng2",
	"超新星叛军":   "chao1 xin1 xing1 pan4 jun1",
	"乌马尔古王国":  "wu1 ma3 er3 gu3 wang2 guo2",
	"卡比拉先锋军":  "ka3 bi3 la1 xian1 feng1 jun1",
	"卡比拉主力舰队": "ka3 bi3 la1 zhu3 li4 jian4 dui4",
	"卡比拉收割者":  "ka3 bi3 la1 shou1 ge1 zhe3",
	"盟军":      "meng2 jun1",
	"苏军":      "su1 jun1",
	"伊洛因共和国第四吸血鬼军团": "yi1 luo4 yin1 gong4 he2 guo2 di4 si4 xi1 xue4 gui3 jun1 tuan2",
	"伊洛因共和国军":       "yi1 luo4 yin1 gong4 he2 guo2 jun1",
	"哥伦比亚联邦军":       "ge1 lun2 bi3 ya4 lian2 bang1 jun1",
	"克拉西亚共和国议会私兵":   "ke4 la1 xi1 ya4 gong4 he2 guo2 yi4 hui4 si1 bing1",
	"克拉西亚共和国赫克托":    "ke4 la1 xi1 ya4 gong4 he2 guo2 he4 ke4 tuo1",
	"莱奥纳德王国":        "lai2 ao4 na4 de2 wang2 guo2",
	"加宾神权王国":        "jia1 bin1 shen2 quan2 wang2 guo2",
	"堕落的赫特博赞叛军":     "duo4 luo4 de5 he4 te4 bo2 zan4 pan4 jun1",
	"赫特博赞帝国":        "he4 te4 bo2 zan4 di4 guo2",
	"埃特鲁里亚帝国":       "ai1 te4 lu3 li3 ya4 di4 guo2",
	"维度议会":          "wei2 du4 yi4 hui4",
	"太空蛮族":          "tai4 kong1 man2 zu2",
	"金德姆主力舰队":       "jin1 de2 mu3 zhu3 li4 jian4 dui4",
	"金德姆协从军":        "jin1 de2 mu3 xie2 cong2 jun1",
	"赫特博赞盟约卫队":      "he4 te4 bo2 zan4 meng2 yue1 wei4 dui4",
	"塞尔尼亚联邦":        "sai4 er3 ni2 ya4 lian2 bang1",
	"亚敏部落联盟":        "ya4 min3 bu4 luo4 lian2 meng2",
	"变异军团":          "bian4 yi4 jun1 tuan2",
	"星际商业联盟":        "xing1 ji4 shang1 ye4 lian2 meng2",
	"卡卡鲁库":          "ka3 ka3 lu3 ku4",
	"泛亚联盟":          "fan4 ya4 lian2 meng2",
	"瓦伦丁骑士团":        "wa3 lun2 ding1 qi2 shi4 tuan2",
	"变种蛮族部落":        "bian4 zhong3 man2 zu2 bu4 luo4",
	"罗穆利亚共和国军":      "luo2 mu4 li4 ya4 gong4 he2 guo2 jun1",
	"特兰西瓦尼亚联邦军":     "te4 lan2 xi1 wa3 ni2 ya4 lian2 bang1 jun1",
	"金德姆本地教徒":       "jin1 de2 mu3 ben3 di4 jiao4 tu2",
	"希里恩魔法师会":       "xi1 li3 en1 mo2 fa3 shi1 hui4",
	"血爪团":           "xue4 zhao3 tuan2",
	"奥勒利安圣约会":       "ao4 le4 li4 an1 sheng4 yue1 hui4",
	"金德姆亡灵教派":       "jin1 de2 mu3 wang2 ling2 jiao4 pai4",
	"金德姆亡灵军阀":       "jin1 de2 mu3 wang2 ling2 jun1 fa2",
	"地狱军团":          "di4 yu4 jun1 tuan2",
	"半人佣兵团":         "ban4 ren2 yong1 bing1 tuan2",
	"宣桓帝国":          "xuan1 huan2 di4 guo2",
	"奥里乌斯帝国":        "ao4 li3 wu1 si1 di4 guo2",
	"赫特博赞流亡舰队":      "he4 te4 bo2 zan4 liu2 wang2 jian4 dui4",
	"外太空行会":         "wai4 tai4 kong1 hang2 hui4",
	"维度议会边境联盟":      "wei2 du4 yi4 hui4 bian1 jing4 lian2 meng2",
	"旧贝洛基亚":         "jiu4 bei4 luo4 ji1 ya4",
	"米尔巨龙帝国":        "mi3 er3 ju4 long2 di4 guo2",
	"超新星无人装甲团":      "chao1 xin1 xing1 wu2 ren2 zhuang1 jia3 tuan2",
	"维度议会重建团":       "wei2 du4 yi4 hui4 chong2 jian4 tuan2",
	"北伊洛因王国军":       "bei3 yi1 luo4 yin1 wang2 guo2 jun1",
	"哈拉姆帝国":         "ha1 la1 mu3 di4 guo2",
	"曼克皮联合王国":       "man4 ke4 pi2 lian2 he2 wang2 guo2",
	"自由之子":          "zi4 you2 zhi1 zi3",
	"布兰迪亚":          "bu4 lan2 di2 ya4",
	"希里恩夜林卫队":       "xi1 li3 en1 ye4 lin2 wei4 dui4",
	"变种角兽部落":        "bian4 zhong3 jiao3 shou4 bu4 luo4",
	"变种荒原部落":        "bian4 zhong3 huang1 yuan2 bu4 luo4",
	"金德姆地下教徒":       "jin1 de2 mu3 di4 xia4 jiao4 tu2",
	"哈尔格林雪原战士团":     "ha1 er3 ge2 lin2 xue3 yuan2 zhan4 shi4 tuan2",
	"金德姆北方军阀":       "jin1 de2 mu3 bei3 fang1 jun1 fa2",
	"变种洞窟部落":        "bian4 zhong3 dong4 ku1 bu4 luo4",
	"金德姆铁工教徒":       "jin1 de2 mu3 tie3 gong1 jiao4 tu2",
	"亚特兰蒂卡帝国":       "ya4 te4 lan2 di4 ka3 di4 guo2",
	"半人矿脉卫队":        "ban4 ren2 kuang4 mai4 wei4 dui4",
}

// Faction display names that were changed after release. Saves keep the name the
// player saw at the time (player names, the save list), so loading shows the
// current one. Keys and save data are unchanged.
var publicRetiredFactionNames = [][2]string{
	{"일로인 국경 반군", "북부 일로인 왕국군"},  // ibrebel, 2026-12
	{"집행 전단 철혈대", "크라시아 공화국 헥터"}, // ironcohort, 2026-12
	{"헤테보잔 성좌회", "세르니아 연방"},
	{"차원 의회 자유전대", "자유의 아들들"},      // resistance, 2026-12
	{"우주 기업 흑유리 조합", "외우주 조합"},     // obsidianguild, 2026-12 (before the bare 우주 기업)
	{"우주 기업 청동상회", "브랜디아"},         // bronzex, 2026-12
	{"우주 기업", "우주 무역 연합"},          // spacecorp, 2026-12
	{"벨로키아 왕국", "신 벨로키아"},          // velokia, 2026-12
	{"에트루리아 황실 전대", "구 벨로키아"},      // crownsquad, 2026-12
	{"에트루리아 해방 전선", "하람 제국"},       // rebels, 2026-12
	{"에트루리아 변방 수비대", "망크피 연합 왕국"},  // remnant, 2026-12        // synod, 2026-12
	{"크라시아 공화국", "크라시아 공화국 의회 사병"}, // krasia, 2026-12 (the old name is a prefix of both new ones)
}

func pubCurrentFactionName(s string) string {
	for _, r := range publicRetiredFactionNames {
		if !strings.Contains(s, r[0]) {
			continue
		}
		var b strings.Builder
		for rest := s; ; {
			i := strings.Index(rest, r[0])
			if i < 0 {
				b.WriteString(rest)
				break
			}
			b.WriteString(rest[:i])
			tail := rest[i:]
			if cur := publicCurrentFactionAt(tail); cur != "" { // already a current name that starts with the old one
				b.WriteString(cur)
				rest = tail[len(cur):]
				continue
			}
			b.WriteString(r[1])
			rest = tail[len(r[0]):]
		}
		s = b.String()
	}
	return s
}

func publicCurrentFactionAt(s string) string {
	for _, r := range publicRetiredFactionNames {
		if strings.HasPrefix(s, r[1]) {
			return r[1]
		}
	}
	return ""
}
