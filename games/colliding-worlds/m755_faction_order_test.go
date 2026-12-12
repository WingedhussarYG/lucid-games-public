package main

import (
	"strings"
	"testing"
)

// Every built-in faction has a Japanese reading and Chinese pinyin, so the picker
// order in those languages does not fall back to code points after a rename.
func factionOrderData() {
	if len(sfCivs()) == 0 || sfCivs()[0] == nil {
		loadGameData()
	}
}

func TestFactionOrderTablesCoverNames(t *testing.T) {
	factionOrderData()
	defer setLang("ko")
	for _, lang := range []string{"ja", "zh"} {
		setLang(lang)
		for _, c := range sfCivs() {
			if c.SF == nil || publicFactionRecords[c.SF.Key].name == "" {
				continue
			}
			n := tr(c.Name)
			switch lang {
			case "ja":
				if _, ok := factionReadingJa[n]; !ok && strings.ContainsFunc(n, func(r rune) bool { return r >= 0x4e00 && r <= 0x9fff }) {
					t.Errorf("ja: no reading for %q (%s)", n, c.SF.Key)
				}
			case "zh":
				if _, ok := factionPinyinZh[n]; !ok {
					t.Errorf("zh: no pinyin for %q (%s)", n, c.SF.Key)
				}
			}
		}
	}
}

func TestPickerAlphabetical(t *testing.T) {
	factionOrderData()
	defer setLang("ko")
	for _, lang := range []string{"ko", "en", "fr", "de", "es", "ja", "zh"} {
		setLang(lang)
		for _, fam := range []string{v22Science, v22Fantasy} {
			cs := v22FamilyCivs(fam)
			want := len(cs)
			pickerSortCivs(cs)
			if len(cs) != want {
				t.Fatalf("%s/%s: lost factions", lang, fam)
			}
			for i := 1; i < len(cs); i++ {
				a, b := factionCollateKey(tr(cs[i-1].Name), lang), factionCollateKey(tr(cs[i].Name), lang)
				if a > b {
					t.Errorf("%s/%s: %q before %q", lang, fam, tr(cs[i-1].Name), tr(cs[i].Name))
				}
			}
			for _, c := range cs {
				if !v22FamilyAllowed(c, fam) {
					t.Errorf("%s/%s: %s is from the other family", lang, fam, c.Key)
				}
			}
		}
	}
	setLang("ko")
	sf := v22FamilyCivs(v22Science)
	pickerSortCivs(sf)
	var names []string
	for _, c := range sf {
		names = append(names, c.Name)
	}
	got := strings.Join(names, ",")
	if !strings.Contains(got, "북부 일로인 왕국군") {
		t.Errorf("ko SF list lacks the renamed faction: %s", got)
	}
	for _, pair := range [][2]string{{"북부 일로인 왕국군", "에바 제국"}, {"에바 제국", "일로인 공화국군"}} {
		if strings.Index(got, pair[0]) > strings.Index(got, pair[1]) {
			t.Errorf("ko: %s should come before %s", pair[0], pair[1])
		}
	}
	if strings.Contains(got, "국경 반군") {
		t.Errorf("old name still shown")
	}
}

func TestCollateKeys(t *testing.T) {
	for _, c := range []struct{ lang, a, b string }{
		{"en", "Kabila Vanguard", "Kabilas"},
		{"fr", "Éclat", "Fer"},
		{"es", "Nube", "Ñandú"},
		{"es", "Ñandú", "Oro"},
		{"de", "Ödland", "Pakt"},
		{"ja", "かき", "がき"},
		{"ja", "がき", "きき"},
		{"ko", "가빈 신정 왕국", "나"},
	} {
		if !(factionCollateKey(c.a, c.lang) < factionCollateKey(c.b, c.lang)) {
			t.Errorf("%s: %q should sort before %q", c.lang, c.a, c.b)
		}
	}
	if pubCurrentFactionName("2. 일로인 국경 반군") != "2. 북부 일로인 왕국군" {
		t.Errorf("retired name not replaced")
	}
	for _, c := range [][2]string{
		{"1. 크라시아 공화국", "1. 크라시아 공화국 의회 사병"},
		{"3. 집행 전단 철혈대", "3. 크라시아 공화국 헥터"},
		{"크라시아 공화국 의회 사병", "크라시아 공화국 의회 사병"},
		{"크라시아 공화국 헥터", "크라시아 공화국 헥터"},
		{"헤테보잔 성좌회", "세르니아 연방"},
		{"벨로키아 왕국", "신 벨로키아"},
		{"에트루리아 황실 전대 vs 에트루리아 해방 전선", "구 벨로키아 vs 하람 제국"},
		{"에트루리아 변방 수비대", "망크피 연합 왕국"},
		{"차원 의회 자유전대", "자유의 아들들"},
		{"우주 기업 흑유리 조합, 우주 기업 청동상회, 우주 기업", "외우주 조합, 브랜디아, 우주 무역 연합"},
		{"신 벨로키아", "신 벨로키아"},
		{"집행 전단", "집행 전단"},
		{"크라시아 공화국 vs 집행 전단 철혈대", "크라시아 공화국 의회 사병 vs 크라시아 공화국 헥터"},
	} {
		if got := pubCurrentFactionName(c[0]); got != c[1] {
			t.Errorf("pubCurrentFactionName(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}
