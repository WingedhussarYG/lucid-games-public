package main

import (
	"strconv"
	"strings"
)

// 캠페인 '천상의 왕국(Kingdom of Heaven)'의 이름 변경과 빠진 일곱째 임무를 옛 기록과 잇는다.
//   - 완료 기록(설정의 Done): 옛 캠페인 이름의 0~5번은 그대로, 7번(예루살렘 공성전)은 6번으로 옮기고 빠진 6번 기록은 버린다.
//   - 저장한 게임: 옛 7번째 임무(성 안의 방위 준비)를 하던 저장은 그 임무 그대로 이어서 하고,
//     이기면 여섯째 임무 다음(예루살렘 공성전)으로 넘어간다. 옛 8번째 임무 저장은 지금의 7번째로 읽는다.

const (
	levantOldName62  = "예루살렘 왕국의 방어전"
	levantRetired62  = "성 안의 방위 준비"
	levantRetiredAt  = 6 // 빠진 임무의 옛 순번(0부터)
	vladOldName62    = "블라드 드라큘라"
	vladName62       = "블라드 3세 드러쿨레아(Vlad III Drăculea)"
	levantLegacySlot = levantRetiredAt - 1
)

// 빠진 임무의 시나리오: 옛 저장을 이어 할 때만 쓴다.
func levantRetiredScn62() *Scn {
	return S("성 안의 방위 준비", "1187", "levant", "예루살렘 성안의 방위 인원을 모아 공격에 대비한다.").
		Sz(220).Age(2).Res(1500, 2000, 800, 2500).Me("town", "knight:4 footman:4 xbow:4", "0.48,0.6").Hero("이벨린의 발리앙", "knight").Hero2("총대주교 헤라클리우스", "monk").
		Neutral("성묘 성당", "francia", "0.46,0.57", "monastery", "monk:2").Site(BMonastery).Static().
		Enemy("살라딘의 척후대", "caliphate", "0.36,0.6", "camp", "mountedbow:6 lighthorse:4").Pass(240).
		Obj("o1", "석벽 30칸 쌓기", "build", "wall", "30").
		Obj("o2", "망루 4개 세우기", "build", "tower", "4").
		Obj("o3", "군사 40기 갖추기", "army", "40").
		At(60, Reinforce("footman:6 spear:8 xbow:4", "0.5,0.62")).
		Every(240, 120, 6, Wave("살라딘의 척후대", "mountedbow:2 lighthorse:2", "0.38,0.6")).
		Tip("작전 목표에서 승리 조건과 보호 대상을 확인하세요.",
			"석재를 성벽에 먼저 쓰고, 망루는 성문 가까이에 모아 세우세요.")
}

// migrateDone62: 설정에 남은 옛 캠페인 이름의 완료 기록을 지금 이름·순번으로 옮긴다. 바꾼 것이 있으면 true.
func migrateDone62(done map[string]bool) bool {
	changed := false
	for k, v := range done {
		j := strings.LastIndex(k, "/")
		if j < 0 {
			continue
		}
		name, idx := k[:j], k[j+1:]
		switch name {
		case vladOldName62:
			delete(done, k)
			done[vladName62+"/"+idx] = done[vladName62+"/"+idx] || v
			changed = true
		case "천상의 왕국(Kingdom of Heaven)":
   delete(done, k)
   nk := levantName62 + "/" + idx
   done[nk] = v || done[nk]
   changed = true
  case levantOldName62:
			delete(done, k)
			changed = true
			n, err := strconv.Atoi(idx)
			if err != nil || n == levantRetiredAt {
				continue
			}
			if n > levantRetiredAt {
				n--
			}
			nk := levantName62 + "/" + strconv.Itoa(n)
			done[nk] = done[nk] || v
		}
	}
	return changed
}

// fixLevantSave62: 이름을 옮긴 뒤의 저장 정보에서 임무 제목으로 지금 순번을 찾는다.
func fixLevantSave62(meta *SaveMeta, sg *SaveGame) {
	if !sg.HasCamp || sg.CI < 0 || sg.CI >= len(campData) || campData[sg.CI].Name != levantName62 || sg.CampaignLegacyLevant62 {
		return
	}
	ms := campData[sg.CI].Ms
	title := ""
	if meta != nil {
		if _, t, ok := strings.Cut(meta.Campaign, " — "); ok {
			title = t
		}
	}
	if title == levantRetired62 {
		sg.CampaignLegacyLevant62, sg.MI = true, levantLegacySlot
		return
	}
	for mi, s := range ms {
		if s.Title == title {
			sg.MI = mi
			return
		}
	}
	if sg.MI >= len(ms) { // 제목을 모르는 옛 저장의 마지막 임무
		sg.MI = len(ms) - 1
	}
}

// loadLevantLegacy62: 빠진 임무를 하던 저장을 그 시나리오로 되살린다. 순번은 여섯째 임무 자리를 쓴다.
func loadLevantLegacy62(ci int) *Mission {
	ms := campData[ci].Ms
	if levantLegacySlot >= len(ms) {
		return nil
	}
	current := ms[levantLegacySlot]
	ms[levantLegacySlot] = levantRetiredScn62()
	m := buildMission(ci, levantLegacySlot)
	ms[levantLegacySlot] = current
	m.legacyLevant62 = true
	return m
}
