package main

import (
	"fmt"
	"strings"
)

// Building descriptions. The public tables had lost them (every building read just "시설",
// and two kinds also had that as their name). Each description is now what the building does in
// this game: a sentence for its kind, then facts read from the faction's own data, so they stay
// true when a roster changes: the resources it takes in, the population it houses, the units it
// trains, the doctrines researched there and the special attacks it launches.

var publicBldRole = map[BKind]string{
	BTownCenter: "진영의 중심 건물입니다. 일꾼을 훈련하고 모든 자원을 받아 두며 다음 기술 레벨로 올라갑니다.",
	BHouse:      "주거 건물입니다. 지을수록 인구 한도가 늘어납니다.",
	BLumber:     "일꾼이 모은 섬유를 받아 두는 집하 건물입니다.",
	BMining:     "일꾼이 캔 에테르와 광석을 받아 두는 채굴 거점입니다.",
	BMill:       "일꾼이 모은 식량을 받아 두는 분배 건물입니다.",
	BFarm:       "일꾼이 식량을 꾸준히 거둘 수 있는 경작지입니다.",
	BDock:       "물가에 짓는 항구입니다. 어선·수송선·전투함을 만들고 잡은 물고기를 받아 둡니다.",
	BBarracks:   "기본 보병을 훈련하는 건물입니다.",
	BArchery:    "원거리 보병을 훈련하는 건물입니다.",
	BStable:     "기동 차량과 기병을 생산하는 건물입니다.",
	BBlacksmith: "무기와 장갑을 개량하는 공방입니다.",
	BMarket:     "자원을 사고팔 수 있고 교역 유닛을 만드는 건물입니다.",
	BMonastery:  "치유·지원 유닛을 훈련하는 성소입니다.",
	BUniversity: "기술을 연구하는 연구 건물입니다.",
	BSiege:      "중장비와 공성·포병 병기를 조립하는 건물입니다.",
	BCastle:     "정예 부대를 훈련하는 지휘 요새입니다.",
	BTower:      "다가오는 적을 자동으로 공격하는 방어 탑입니다.",
	BWonder:     "진영의 기념물입니다. 완성한 뒤 정해진 기간 동안 지켜 내면 기념물 승리를 거둡니다.",
	BPalisade:   "값싸게 빨리 세우는 차단벽입니다. 적이 지나가지 못하게 막습니다.",
	BPalGate:    "차단벽에 내는 출입구입니다. 아군만 지나갈 수 있습니다.",
	BWall:       "튼튼한 방벽입니다. 적이 지나가지 못하게 막습니다.",
	BGate:       "방벽에 내는 관문입니다. 아군만 지나갈 수 있습니다.",
	BBombard:    "멀리 있는 적을 포격하는 방어 거점입니다.",
	BFishTrap:   "물 위에 짓는 양식장입니다. 식량을 꾸준히 거둘 수 있습니다.",
	BPasture:    "가축을 길러 식량을 얻는 방목지입니다.",
	BAirbase:    "공중 유닛을 생산하고 정비하는 비행장입니다.",
	BNursery:    "가축을 기르는 우리입니다. 넣어 둔 가축 수만큼 식량이 조금씩 늘어납니다.",
	BDefInf:     "가까이 온 적 보병을 막아 내는 근접 방어 시설입니다.",
	BDefVeh:     "적 차량과 기갑 병기를 저지하는 대전차 방어 시설입니다.",
	BDefAir:     "적 공중 유닛을 요격하는 대공 방어 시설입니다.",
	BSpecA:      "진영 고유의 특수 부대를 훈련하는 건물입니다.",
	BSpecB:      "진영 고유의 중장 특수 병기를 만드는 건물입니다.",
	BTech:       "고급 기술을 연구하는 설계 건물입니다.",
	BShieldGen:  "둘레 아군 유닛과 건물에 보호막을 씌우는 방호 건물입니다.",
	BPowerGen:   "둘레 아군 건물에 동력을 보내 효율을 높이는 발전 건물입니다.",
	BRANuclear:  "원자로로 동력을 대량 공급해 둘레 아군 건물의 효율을 높이는 발전 건물입니다.",
	BRAVacuum:   "진공 붕괴 초무기를 발사하는 전략 병기 시설입니다.",
}

// publicBldPlaceholder: the stripped texts the old tables left behind.
func publicBldPlaceholder(s string) bool {
	s = strings.TrimSpace(s)
	return s == "" || s == "시설" || s == "항목"
}

// publicBldDesc finishes a description: the kind's sentence instead of a placeholder, the
// per-faction notes other modules add (power, relics, pens, ...) without placeholder lines,
// then the facts read from the faction data.
func publicBldDesc(f *SFFaction, k BKind, base string, more func(string) string) string {
	role, ok := publicBldRole[k]
	if !ok {
		role = k.Name()
	}
	if publicBldPlaceholder(base) {
		base = role
	}
	d := more(base)
	var lines []string
	for _, l := range strings.Split(d, "\n") {
		l = strings.TrimSpace(l)
		if rest, cut := strings.CutPrefix(l, "시설 "); cut { // a note appended to a stripped text
			l = role + " " + rest
		}
		if !publicBldPlaceholder(l) {
			lines = append(lines, l)
		}
	}
	if len(lines) == 0 {
		lines = []string{role}
	}
	return strings.Join(append(lines, publicBldFacts(f, k)...), "\n")
}

const publicBldListMax = 8

func publicBldList(label string, names []string) string {
	var keep []string
	seen := map[string]bool{}
	for _, n := range names {
		if publicBldPlaceholder(n) || seen[n] {
			continue
		}
		seen[n] = true
		keep = append(keep, n)
	}
	if len(keep) == 0 {
		return ""
	}
	if len(keep) > publicBldListMax {
		keep = append(keep[:publicBldListMax], fmt.Sprintf("외 %d종", len(keep)-publicBldListMax))
	}
	return label + ": " + strings.Join(keep, ", ")
}

func publicBldFacts(f *SFFaction, k BKind) []string {
	if f == nil || f.civ == nil {
		return nil
	}
	c := f.civ
	var out []string
	add := func(s string) {
		if s != "" {
			out = append(out, s)
		}
	}
	var res []string
	for r := ResKind(0); r < 4; r++ {
		if dropOKFor(c, k, r) {
			res = append(res, resNames[r])
		}
	}
	add(publicBldList("보관 자원", res))
	if n := bldPop(c, k); n > 0 {
		add(fmt.Sprintf("수용 인구 +%d", n))
	}
	var units []string
	for _, l := range f.lines {
		if len(l.Tiers) == 0 || len(l.Tiers[0]) == 0 || !lineAtB(c, l, k) {
			continue
		}
		if u := GD.Units[l.Tiers[0][0]]; u != nil {
			units = append(units, u.Name)
		}
	}
	add(publicBldList("훈련", units))
	var techs []string
	for _, t := range f.Techs {
		if t.Bld == k {
			techs = append(techs, t.Name)
		}
	}
	add(publicBldList("연구", techs))
	var sups []string
	for _, s := range f.Supers {
		if s.Bld == k {
			sups = append(sups, s.Name)
		}
	}
	add(publicBldList("특수 능력", sups))
	return out
}

// publicStructureTitle: the name a building kind has in the faction's naming group, for kinds
// the faction gained after its names were set (they fell back to the bare "시설").
func publicStructureTitle(f *SFFaction, k BKind) (string, bool) {
	if f == nil {
		return "", false
	}
	if g, ok := publicDoctrineGroup[f.Key]; ok && g >= 0 && g < len(publicGroupStructures) {
		if n, ok := publicGroupStructures[g][k]; ok {
			return n, true
		}
	}
	n, ok := publicStructureTitles[k]
	return n, ok
}
