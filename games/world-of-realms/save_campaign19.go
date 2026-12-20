package main

import (
	"fmt"
	"strings"
)

const goguryeoCampaign19 = "고구려의 마지막 불꽃"

// 완료 표시는 통합된 각 장의 마지막 임무에 해당하는 기존 키(0부터)를 유지한다.
// 앞부분만 끝낸 저장은 다음 장으로 건너뛰지 않고 해당 통합장으로 이어진다.
var goguryeoOriginalSlot19 = [...]int{1, 2, 3, 5, 7, 8, 9, 10, 11}

// 구판에만 있던 진영·지도·목표와 사건 인덱스는 저장된 상태 그대로 복원한다.
// .16 이전 평양성은 신라 공략전, .17~.18 평양성은 고구려 피란전이다.
func legacyGoguryeoMission19(ci, mi int, classic bool) *Mission {
	c := goguryeo56()
	if mi < 0 || mi >= len(c.Ms) {
		return nil
	}
	reviewCampaignRange52(ci, []Camp{c})
	if !classic {
		configureFrontier(ci, mi+1, c.Ms[mi])
	}
	m := buildScnFrom(&c, ci, mi)
	m.classicOps, m.legacyGoguryeo19 = classic, true
	return m
}

func (m *Mission) completionKey19() string {
	if m.legacyGoguryeo19 {
		return fmt.Sprintf("%s/%d", m.Campaign, m.MI)
	}
	return missionKey(m.CI, m.MI)
}

func (m *Mission) nextIndex19() int {
	if !m.legacyGoguryeo19 {
		return nextMissionIndex56(campData[m.CI], m.MI)
	}
	for i, old := range goguryeoOriginalSlot19 {
		if old > m.MI {
			return i
		}
	}
	return -1
}

var campaignAliases19 = map[string]string{
	vladName18:  vladName62,
	greekName18: greekName19,
	mesoName18:  mesoName19,
	"고구려의 마지막 불꽃(여수-여당전쟁)": goguryeoCampaign19,
}

func migrateCampaignNames19(done map[string]bool) {
	for key, value := range done {
		if j := strings.LastIndex(key, "/"); j >= 0 {
			if name, ok := campaignAliases19[key[:j]]; ok {
				current := name + key[j:]
				done[current] = done[current] || value
				delete(done, key)
			}
		}
	}
}
