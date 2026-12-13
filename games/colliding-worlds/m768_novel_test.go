package main

import "testing"

func TestNovel41(t *testing.T) {
	defer setLang("ko")
	for _, lang := range langs {
		setLang(lang.Code)
		for src, want := range map[string]string{"엘다 연합": "Eltha Union", "카빌라 본 함대": "Kavila Main Fleet", "신 벨로키아": "New Bellokia", "카파시아 왕국": "Kingdom of Capasia", "집행 전단": "Legion of Enforcement", "자유의 아들들": "Sons of Freedom"} {
			if lang.Code == "ko" {
				want = src
			}
			if got := tr(src); got != want {
				t.Errorf("%s %s: %s != %s", lang.Code, src, got, want)
			}
		}
	}
}
