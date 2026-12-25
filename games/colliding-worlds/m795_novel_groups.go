package main

import "strings"

// 진영 분류: 원작 소설별로 먼저 나누고 그 안에서 종족이나 시대로 다시 나눈다.
// 화면과 위키에 보이는 이름일 뿐이고, 진영 데이터의 Franchise(규칙·그림·세이브가 쓰는 값)는 그대로 둔다.
var sfNovelGroups = []struct{ Name, Keys string }{
	{"신성 연대기 · 인간 국가", "eva capasia leonard velokia crownsquad krasia ironcohort guard resistance rebels remnant"},
	{"신성 연대기 · 차원 의회와 엘다 계승국", "eltha republic marchleague reconcorps empire gavin"},
	{"신성 연대기 · 헤테보잔", "hetebozan exilefleet pactguard fallenhet"},
	{"신성 연대기 · 초신성", "sn_league sn_rebels automata"},
	{"신성 연대기 · 몰락한 고대 제국", "amberhivers sn_council"},
	{"신성 연대기 · 변경 종족", "irkein kakaruku yamin synod barbarians"},
	{"신성 연대기 · 상인 세력", "spacecorp obsidianguild bronzex"},
	{"신성 연대기 · 카빌라", "kabilareap kabilavanguard kabilafleet blightform"},
	{"신성 연대기 · 킹덤 선봉대", "hellhost kdaux"},
	{"마지막 기사단 · 고대 · 선환제국", "fhb_seonhwan"},
	{"마지막 기사단 · 중세 · 인간 국가와 기사단", "fva_valentine fwc_talons fwc_aurelian fhb_romulia fwc_transylvania fhb_orius fwc_atlantica"},
	{"마지막 기사단 · 중세 · 실리엔", "fhb_silien fva_nightwood"},
	{"마지막 기사단 · 중세 · 변경 부족과 용병", "fva_tribes fwc_cavern fhb_horned fhb_wasteland fhb_halfmen fwc_veinguard fhb_giants"},
	{"마지막 기사단 · 중세 · 지옥과 킹덤 신도", "fva_infernal fhb_sect fhb_cults fhb_deep fva_warlords fwc_north fwc_iron"},
	{"마지막 기사단 · 근현대 · 본편 시대", "iloin ibrebel columbia cw_vampires"},
	{"독자 설정 · 냉전 전장", "cw_allies cw_panasia cw_soviets"},
}

var sfNovelOf = map[string]string{}

func init() {
	for _, g := range sfNovelGroups {
		for _, k := range strings.Fields(g.Keys) {
			sfNovelOf[k] = g.Name
		}
	}
}

// sfGroupName: 진영이 속한 분류. 사용자 모드가 더한 진영은 원래 묶음 이름을 쓴다.
func sfGroupName(f *SFFaction) string {
	if n := sfNovelOf[f.Key]; n != "" {
		return n
	}
	return sfFranchiseName(f.Franchise)
}
