package main

// 캠페인 목록 — 대륙별로 나눈다(유럽·아시아·아프리카·아메리카).
// 임무의 순서·목표·사건과 제목·소개·대사는 역사 자료를 바탕으로 이 프로젝트에서 새로 구성했다.

type Camp struct {
	RecoveredHistory           bool
	Cont, Name, Civ, Era, Desc string
	Ms                         []*Scn
}

// 고대 문명 캠페인은 대륙별 캠페인과 따로 묶는다(고대 시대 이름·병종으로 진행).
const ancientCont = "고대 문명"

var continents = []string{"유럽", "아시아", "아프리카", "아메리카", ancientCont}

// 새 캠페인은 끝에만 붙인다. 저장 파일과 해금 기록은 기존 색인을 사용한다.
var campData = joinCamps(europeCamps(), asiaCamps(), africaCamps(), americaCamps(), ancientCamps(), historicalExpansion52(), []Camp{robert54()}, ancientExpansion56(), []Camp{ragnar59()})

func joinCamps(lists ...[]Camp) []Camp {
	var out []Camp
	for _, l := range lists {
		out = append(out, l...)
	}
	return out
}

func init() {
	reviewCampaignOperations52()
	configureAncient56()
	applyPublicMissionTitles()
	configureOperations()
}
