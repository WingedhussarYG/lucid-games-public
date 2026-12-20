package main

import (
	"strconv"
	"strings"
)

// The date belongs to the mission, not the player's technology tier. Replaying
// a mission, loading a save or opening a skirmish never edits the catalogue.
func missionHeritageYear(s string) int {
	i := strings.IndexAny(s, "0123456789")
	if i < 0 {
		return 0
	}
	j := i
	for j < len(s) && s[j] >= '0' && s[j] <= '9' {
		j++
	}
	n, err := strconv.Atoi(s[i:j])
	if err != nil {
		return 0
	}
	if strings.HasPrefix(strings.TrimSpace(s[j:]), "세기") {
		n = n*100 - 50
	}
	if strings.Contains(s[:i], "기원전") || strings.HasSuffix(s[:i], "-") {
		return -n
	}
	return n
}

type heritageSite struct {
	name, recipe string
	draw         func(*Mesh, *CivData, RGB)
}

// Most landmarks use their existing model. Site changes use a single record so
// the icon, map, construction site, victory notice and field guide stay in sync.
var heritageSites = map[string]heritageSite{
	"gaels":    {"세인트앤드루스 대성당", "st_andrews", stAndrews},
	"hunnic":   {"아틸라의 대연회 전당", "attila_hall", timberCourt},
	"slavia":   {"키이우 성 소피아 대성당", "kyiv_sophia", kyivSophia},
	"kipchaks": {"쿠만 봉분과 석인상", "cuman_kurgans", cumanKurgans},
}

func (site heritageSite) apply(c *CivData) {
	c.Wonder.Name, c.Wonder.Recipe, c.Wonder.Verified = site.name, site.recipe, false
}

func configureHeritage() {
	for _, c := range GD.Civs {
		if s, ok := heritageSites[c.Key]; ok {
			s.apply(c)
		}
		if c.Key == "arauco" {
			c.Wonder.Name = "체마물 목상 언덕"
		}
	}
}

var periodSites = map[string]heritageSite{
	"angkor_realm": {"서쪽 바라이 제방과 수문", "west_baray", westBaray},
	"paurava":      {"포로스의 강변 왕궁", "porus_court", timberCourt},
	"norse":        {"북해 목조 집회당", "norse_hall", timberCourt},
	"bulgaria":     {"차레베츠 궁성과 성벽", "tsarevets", tsarevets},
	"haedong":      {"조선 왕궁 정전", "joseon_court", eastCourt},
	"shuhan":       {"촉한의 정전", "shu_court", eastCourt},
	"nusantara":    {"트로울란 벽돌문", "trowulan", trowulanGate},
}

func applyCampaignHeritage(g *Game, m *Mission) {
	year := missionHeritageYear(m.Year)
	if year == 0 {
		return
	}
	for _, p := range g.P {
		if p == nil || p.Civ == nil || p.Civ.ModKey != "" {
			continue
		}
		c := *p.Civ
		c.heritageYear = year
		switch {
		case c.Key == "angkor_realm" && m.Civ == "angkor_realm" && year == 1040,
			c.Key == "paurava" && year == -326,
			c.Key == "norse" && year < 1180,
			c.Key == "bulgaria" && year >= 1200 && year < 1300,
			c.Key == "haedong" && year >= 1392,
			c.Key == "shuhan" && year <= 263,
			c.Key == "nusantara" && m.Civ == "nusantara" && year >= 1300 && year < 1400:
			periodSites[c.Key].apply(&c)
		}
		p.Civ = &c
	}
}

func heritageIconVariant(c *CivData) int {
	// Low ten bits are reserved for building and age. Bit 24 belongs to harbours.
	return c.heritageYear & 0x3fff
}

func heritageWonder(m *Mesh, c *CivData, pc RGB) bool {
	for _, sites := range []map[string]heritageSite{periodSites, heritageSites} {
		if s, ok := sites[c.Key]; ok && s.recipe == c.Wonder.Recipe {
			s.draw(m, c, pc)
			return true
		}
	}
	return false
}

// Short captions are part of the field guide, not the unit/building name.
var heritageNotes = map[string]string{
	"gaels":        "1318년경 봉헌 당시의 추정 복원",
	"zhongyuan":    "청대 개수 뒤의 청색 지붕",
	"nihon":        "1709년 재건형",
	"ulus":         "수레 구조와 금장 배치는 추정",
	"eranshahr":    "실내와 옥좌는 추정 복원",
	"caliphate":    "9세기 아바스 왕조",
	"norse":        "1180년경의 후대 교회",
	"hunnic":       "5세기 목조 전당의 추정 복원",
	"haedong":      "645년 건립, 1238년 소실",
	"silla":        "645년 건립, 1238년 소실",
	"castile":      "둘째 단의 연대는 불확실",
	"hungary":      "15세기 중심부와 19세기 수복부",
	"slavia":       "11세기 초기 형태의 추정 복원, 키지 목조 교회는 1714년",
	"manden":       "14세기 건립, 1578~1582년 개축",
	"angkor_realm": "12세기 수르야바르만 2세 시대",
	"nusantara":    "선대 유산, 778년의 사원 기록",
	"daiviet":      "17세기 모습을 참조",
	"bulgaria":     "10세기, 금빛 돔은 추정",
	"kipchaks":     "초원 의례 공간의 추정 복원, 돈강의 사르켈은 하자르 요새",
	"timurid":      "1429년 울루그 베그 시대의 복원안",
	"bohemia":      "1475년 착공한 후대 유산",
	"bengal":       "8세기 말~9세기 초의 불교 승원",
	"rajput":       "중세 사원 터의 현대 재건형",
	"armenia":      "7세기 성당, 상층은 추정 복원",
	"georgia":      "11세기 성당, 담장은 1787년 복구",
	"shuhan":       "후대 추모 사당, 1672년 중건",
	"caowei":       "210년 건립, 213년 이후 배치와 누각은 추정",
	"arauco":       "목상의 수와 배치는 추정",
	"zipa":         "1537년 소실된 신전의 복원안",
	"heptarchy":    "970년경 후기 색슨 서탑",
	"rusnorse":     "북유럽 자료에 따른 추정 복원",
	"lakedaimon":   "고전기 성소, 관람석은 서기 3세기 증축",
	"paurava":      "포로스 이후 기원전 3세기부터 조성",
	"gojoseon":     "무덤 앞 제단과 솟대는 가설",
	"kemet":        "기원전 26~25세기, 해전 부조는 람세스 3세 시대",
	"phoenicia":    "상부 구조는 문헌에 따른 추정",
	"yinshang":     "겹지붕은 추정 복원",
}

func heritageCaption(c *CivData) string {
	note := heritageNotes[c.Key]
	if s, ok := periodSites[c.Key]; ok && s.recipe == c.Wonder.Recipe {
		note = "추정 복원"
		if c.Key == "nusantara" {
			note = "바장 라투 문을 참조한 추정 복원"
		}
	}
	if c.Key == "zhongyuan" && c.heritageYear >= 1368 && c.heritageYear <= 1644 {
		note = "명대 삼색 기와를 참조"
	}
	if note == "" {
		return ""
	}
	return " · " + T(note)
}

func localiseHeritage(code string, catalog map[string]string) {
	col := map[string]int{"en": 1, "es": 2, "ja": 3, "zh": 4, "fr": 5, "de": 6}[code]
	if col == 0 {
		return
	}
	data, err := langFS.ReadFile("assets/lang/heritage.tsv")
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) == 7 && fields[col] != "" {
			catalog[fields[0]] = fields[col]
		}
	}
}
