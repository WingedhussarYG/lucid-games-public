package main

import "strings"

const (
	vladName18  = "블라드 3세 드러쿨레아(Vlad III Drăculea)"
	greekName18 = "페르시아 전쟁에서 펠로폰네소스 전쟁까지"
	greekName19 = "갈라진 헬라스"
	mesoName18  = "메소포타미아 도시들의 패권"
	mesoName19  = "메소포타미아 도시들"
)

// Stable source names ensure renaming a campaign doesn't regenerate its maps.
func originalCampaignName19(name string) string {
	switch name {
	case vladName62:
		return vladName18
	case greekName19:
		return greekName18
	case mesoName19:
		return mesoName18
	default:
		return name
	}
}

func localiseCampaign19(code string, catalog map[string]string) {
	col := map[string]int{"en": 1, "es": 2, "ja": 3, "zh": 4, "fr": 5, "de": 6}[code]
	if col == 0 {
		return
	}
	for _, file := range []string{"assets/lang/campaign19.tsv", "assets/lang/goguryeo19.tsv"} {
		data, err := langFS.ReadFile(file)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Split(strings.TrimSuffix(line, "\r"), "\t")
			if len(fields) == 7 && fields[0] != "" && fields[col] != "" {
				catalog[fields[0]] = fields[col]
			}
		}
	}
}
