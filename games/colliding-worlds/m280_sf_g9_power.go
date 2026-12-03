package main

func g9PowerName(f *SFFaction) string {
	switch f.Key {
	case "ironcohort", "guard", "eltha", "krasia", "kdaux":
		return "열플라즈마 발전기"
	case "hetebozan":
		return "공명 첨탑"
	case "fallenhet":
		return "영혼 용광로"
	case "pactguard":
		return "융합 반응로"
	case "automata":
		return "동력 오벨리스크"
	case "capasia":
		return "태양열 집광탑"
	case "velokia":
		return "연소 발전소"
	case "eva":
		return "제국 동력로"
	}
	return ""
}

func g9PowerDesc(f *SFFaction) string {
	const eff = ""
	switch f.Key {
	case "ironcohort", "guard", "eltha", "krasia":
		return "" + eff + ""
	case "kdaux":
		return "" + eff + ""
	case "hetebozan":
		return "" + eff + "항목"
	case "fallenhet":
		return "" + eff + "항목"
	case "pactguard":
		return "" + eff + "항목"
	case "automata":
		return "" + eff + "항목"
	case "capasia":
		return "" + eff + "항목"
	case "velokia":
		return "" + eff + "항목"
	case "eva":
		return "" + eff + "항목"
	}
	return ""
}
