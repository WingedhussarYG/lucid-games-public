package main

import (
	"strconv"
	"strings"
	"unicode"
)

var sfBonusStats = []string{
	"생산 비용", "비용", "생산 시간", "생산 속도", "건설 속도", "연구 속도", "채집 속도", "채집",
	"치료 속도", "이동 속도", "속도", "체력", "공격력", "공격", "사거리", "시야",
	"근접 방어", "원거리 방어", "방어", "건물에", "건물 피해", "장갑", "수리 속도", "값", "피해", "치료량", "교역 수입",
}

func sfBonusCategory(w string) func(u *UnitData) bool {
	is := func(r Role) func(u *UnitData) bool {
		return func(u *UnitData) bool { su := sfUnitByID[u.ID]; return su != nil && su.Role == r }
	}
	switch {
	case strings.Contains(w, "화염"), strings.Contains(w, "불꽃"):
		return func(u *UnitData) bool { return u.Proj == 10 }
	case strings.Contains(w, "모든"):
		return func(u *UnitData) bool { return true }
	case strings.Contains(w, "일꾼"):
		return is(RWorker)
	case strings.Contains(w, "메딕"), strings.Contains(w, "의료"), strings.Contains(w, "치료"):
		return selSFMedic
	case strings.Contains(w, "영웅"), strings.Contains(w, "능력자"), strings.Contains(w, "염동 사용자"):
		return func(u *UnitData) bool {
			su := sfUnitByID[u.ID]
			return su != nil && (su.Hero || su.Role == RHero || su.Role == RLeader)
		}
	case strings.Contains(w, "공중"), strings.Contains(w, "공군"), strings.Contains(w, "항공"), strings.Contains(w, "비행"), strings.Contains(w, "전투기"):
		return selSFAir
	case strings.Contains(w, "호버"):
		return func(u *UnitData) bool { su := sfUnitByID[u.ID]; return su != nil && su.Hover }
	case strings.Contains(w, "보병"), strings.Contains(w, "병사"):
		return selSFFoot
	case strings.Contains(w, "근접"):
		return func(u *UnitData) bool { return u.Rng <= 1 && u.Atk > 0 }
	case strings.Contains(w, "포병"), strings.Contains(w, "공성"):
		return func(u *UnitData) bool { return u.Cat == "siege" }
	case strings.Contains(w, "함선"), strings.Contains(w, "조선"), strings.Contains(w, "해군"):
		return func(u *UnitData) bool { return u.Cat == "ship" }
	case strings.Contains(w, "차량"), strings.Contains(w, "장갑 전투 수레"), strings.Contains(w, "기갑"), strings.Contains(w, "메크"),
		strings.Contains(w, "보행"), strings.Contains(w, "탱크"), strings.Contains(w, "짐승"):
		return selSFVeh
	}
	return nil
}

func sfBonusTokens(s string) []string {
	parts := strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune("()·,/:：、", r) })
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		for _, suf := range []string{"유닛", "계열", "류", "들", "이", "가", "의"} {
			p = strings.TrimSpace(strings.TrimSuffix(p, suf))
		}
		if len([]rune(p)) >= 2 {
			out = append(out, p)
		}
	}
	return out
}

func sfBonusTarget(f *SFFaction, subj string) (sel func(u *UnitData) bool, bld bool) {
	if strings.Contains(subj, "건물") && !strings.Contains(subj, "생산 건물") {
		return nil, true
	}
	var sels []func(u *UnitData) bool
	toks := sfBonusTokens(subj)
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if c := sfBonusCategory(t); c != nil && len([]rune(t)) <= 3 {
			sels = append(sels, c)
			continue
		}
		ids := map[int]bool{}
		for _, su := range f.Units {
			if su.U != nil && strings.Contains(su.Name, t) {
				ids[su.ID] = true
			}
		}
		if len(ids) > 0 {
			sels = append(sels, func(u *UnitData) bool { return ids[u.ID] })
			continue
		}
		kinds := map[BKind]bool{}
		for k := BKind(0); k < NumBKinds; k++ {
			if f.civ != nil && f.civ.HasBuilding(sfBldData(k)) && strings.Contains(sfBldName(f, k), t) {
				kinds[k] = true
			}
		}
		if len(kinds) > 0 {
			sels = append(sels, func(u *UnitData) bool { su := sfUnitByID[u.ID]; return su != nil && kinds[su.Bld] })
			continue
		}
		if c := sfBonusCategory(t); c != nil {
			sels = append(sels, c)
		} else if ws := strings.Fields(t); len(ws) > 1 {
			toks = append(toks, ws...)
		}
	}
	if len(sels) == 0 {
		return func(u *UnitData) bool { return sfUnitByID[u.ID] != nil }, false
	}
	return func(u *UnitData) bool {
		for _, s := range sels {
			if s(u) {
				return true
			}
		}
		return false
	}, false
}

func sfBonusNumber(s string) (at int, v float64, pct bool, ok bool) {
	rs := []rune(s)
	for i, r := range rs {
		if r != '+' && r != '-' && r != '−' {
			continue
		}
		if i > 0 && !unicode.IsSpace(rs[i-1]) && rs[i-1] != '(' {
			continue
		}
		j := i + 1
		for j < len(rs) && (unicode.IsDigit(rs[j]) || rs[j] == '.') {
			j++
		}
		if j == i+1 {
			continue
		}
		n, err := strconv.ParseFloat(string(rs[i+1:j]), 64)
		if err != nil {
			continue
		}
		if r != '+' {
			n = -n
		}
		return len(string(rs[:i])), n, j < len(rs) && rs[j] == '%', true
	}
	return 0, 0, false, false
}

func sfParseBonus(f *SFFaction, p *Player, line string) bool {
	if v21ParseFactionBonus(f, p, line) {
		return true
	}
	if strings.Contains(line, "설명용") {
		return false
	}
	l := strings.ReplaceAll(line, "방어 시설", "방어시설")
	at, v, pct, ok := sfBonusNumber(l)
	if !ok {
		return false
	}
	head := l[:at]
	stat, sp := "", -1
	for _, k := range sfBonusStats {
		if i := strings.LastIndex(head, k); i >= 0 && (i+len(k) > sp+len(stat) || i+len(k) == sp+len(stat) && len(k) > len(stat)) {
			stat, sp = k, i
		}
	}
	if stat == "" {
		return false
	}
	subj := head[:sp]
	if i := strings.LastIndex(subj, ":"); i >= 0 && strings.TrimSpace(subj[i+1:]) != "" {
		subj = subj[i+1:]
	}
	sel, bld := sfBonusTarget(f, subj)
	def := strings.Contains(subj, "방어시설") || strings.Contains(subj, "포탑")
	age := strings.Contains(subj, "기술 레벨") || strings.Contains(subj, "시대")
	if sel == nil {
		sel = func(u *UnitData) bool { return sfUnitByID[u.ID] != nil }
	}
	frac := v / 100
	if !pct {
		frac = 0
	}
	e := &p.Eco
	switch stat {
	case "생산 비용", "비용", "값":
		if age {
			if e.AgeCost <= 0 {
				e.AgeCost = 1
			}
			e.AgeCost *= 1 + frac
		} else if bld {
			for k := BKind(0); k < NumBKinds; k++ {
				if strings.Contains(subj, "인구") && k != BHouse {
					continue
				}
				if c, ok := e.BldCost[k]; ok && c > 0 {
					e.BldCost[k] = c * (1 + frac)
				} else {
					e.BldCost[k] = 1 + frac
				}
			}
		} else {
			p.mul(sel, "cost", 1+frac)
		}
	case "생산 시간":
		p.mul(sel, "time", 1+frac)
	case "생산 속도":
		p.mul(sel, "time", 1/(1+frac))
	case "건설 속도":
		e.BuildSpeed += frac
	case "수리 속도":
		e.RepairSpeed += frac
	case "연구 속도":
		if e.ResearchSpd <= 0 {
			e.ResearchSpd = 1
		}
		e.ResearchSpd *= 1 + frac
	case "채집 속도", "채집":
		any := false
		for _, rk := range []struct {
			w string
			k ResKind
		}{{"식량", RFood}, {"섬유", RWood}, {"에테르", RGold}, {"광석", RStone}} {
			if strings.Contains(line, rk.w) {
				e.Gather[rk.k] *= 1 + frac
				any = true
			}
		}
		if !any {
			for i := range e.Gather {
				e.Gather[i] *= 1 + frac
			}
		}
	case "교역 수입":
		if e.TradeSpd <= 0 {
			e.TradeSpd = 1
		}
		e.TradeSpd *= 1 + frac
	case "치료 속도", "치료량":
		p.mul(selSFMedic, "work", 1+frac)
	case "이동 속도", "속도":
		p.mul(sel, "spd", 1+frac)
	case "체력":
		if def {
			e.DefHP += frac
		} else if bld {
			e.BldHP += frac
		} else if pct {
			p.mul(sel, "hp", 1+frac)
		} else {
			p.mod(sel, "hp", v)
		}
	case "공격력", "공격", "피해":
		if pct {
			p.mul(sel, "atk", 1+frac)
		} else {
			p.mod(sel, "atk", v)
		}
	case "사거리":
		p.mod(sel, "rng", v)
	case "시야":
		p.mod(sel, "los", v)
	case "근접 방어":
		p.mod(sel, "ma", v)
	case "원거리 방어":
		p.mod(sel, "pa", v)
	case "방어", "장갑":
		p.mod(sel, "ma", v)
		p.mod(sel, "pa", v)
	case "건물에", "건물 피해":
		p.mul(sel, "vs11", 1+frac)
		p.mul(sel, "vs21", 1+frac)
	default:
		return false
	}
	return true
}

func applySFBonuses(p *Player) int {
	f := p.Civ.SF
	n := 0
	for _, b := range f.Bonuses {
		if sfParseBonus(f, p, b) {
			n++
		}
	}
	return n
}
