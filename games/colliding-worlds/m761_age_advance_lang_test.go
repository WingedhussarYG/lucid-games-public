package main

import "testing"

// The "advance to the next tech level" button is built as AgeName + "로 발전"; translated piece
// by piece it read "Tech Level 2Advance to". The "%s로 발전" template keeps the words apart.
func TestAgeAdvanceButtonText(t *testing.T) {
	old := curLang
	defer setLang(old)
	want := map[string]string{
		"en": "Advance to Tech Level 2",
		"de": "Techstufe 2 – Aufstieg",
		"es": "Nivel tecnológico 2 (avanzar de edad)",
		"fr": "Niveau technologique 2 (évolution)",
		"ja": "技術レベル2へ進化",
		"zh": "升级到科技等级 2",
	}
	for _, lang := range langs[1:] {
		setLang(lang.Code)
		if got := tr("기술 레벨 2로 발전"); got != want[lang.Code] {
			t.Errorf("%s: %q, want %q", lang.Code, got, want[lang.Code])
		}
	}
}

// The tier-up requirement names the building first and then the research done there
// ("건물에서 연구명 연구"); every language keeps both names and their order.
func TestAgeUpRequirementText(t *testing.T) {
	old := curLang
	defer setLang(old)
	want := map[string][2]string{
		"en": {"Required: research Gunpowder at Memory Archive — Done", "Requires researching Gunpowder at Memory Archive"},
		"ja": {"必要: 記憶書庫で火薬を研究 — 完了", "記憶書庫で火薬の研究が必要"},
	}
	for _, lang := range langs[1:] {
		setLang(lang.Code)
		got := tr("필요 연구: 기억 서고에서 화약 연구 — 완료")
		why := tr("기억 서고에서 화약 연구가 필요")
		for _, s := range []string{got, why} {
			if hasHangul(s) {
				t.Errorf("%s: untranslated %q", lang.Code, s)
			}
		}
		if w, ok := want[lang.Code]; ok && (got != w[0] || why != w[1]) {
			t.Errorf("%s: %q / %q, want %q / %q", lang.Code, got, why, w[0], w[1])
		}
	}
}

// The age-up tooltip's red "※ 다음 중 2개 필요: …" line is split at ": " and its head translated.
func TestAgeUpNeedTwoLine(t *testing.T) {
	defer setLang(curLang)
	for _, l := range []string{"en", "ja", "zh", "fr", "de", "es"} {
		setLang(l)
		if s := tr("※ 다음 중 2개 필요"); hasHangul(s) {
			t.Errorf("%s: untranslated %q", l, s)
		}
	}
}
