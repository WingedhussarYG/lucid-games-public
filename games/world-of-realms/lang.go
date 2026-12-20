package main

import (
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"sync"
	"unicode"

	"github.com/hajimehoshi/ebiten/v2"
)

// 화면 문구 번역.
// 자료·게임 논리는 한국어 그대로 두고, 글을 그릴 때(ui.go의 textF·measure·clip·wrap)와
// 문장을 조립할 때(Tf) 한국어 원문을 열쇠로 언어별 목록(assets/lang/<언어>.json.gz)에서 찾아 바꾼다.
// 목록에 없는 글은 원문(한국어)을 그대로 그린다. 목록은 tools/i18n/build_catalogs.py가 만든다.

//go:embed assets/lang
var langFS embed.FS

type langInfo struct{ Code, Name string }

// 언어 고르기 목록: 각 언어는 제 이름으로 적는다(한국어가 기본)
var langs = []langInfo{
	{"ko", "한국어"},
	{"en", "English (UK)"},
	{"es", "Español (España)"},
	{"ja", "日本語"},
	{"zh", "简体中文"},
	{"fr", "Français"},
	{"de", "Deutsch"},
}

var (
	curLang = "ko"
	trMap   map[string]string
	// 개발용: REALMS_I18N_MISS=경로 를 주면 번역이 없어 한국어로 그린 글을 모아 끝날 때 적는다
	missMu  sync.Mutex
	missLog map[string]bool
)

func langName(code string) string {
	for _, l := range langs {
		if l.Code == code {
			return l.Name
		}
	}
	return code
}

// setLang은 언어를 바꾼다(목록 읽기 + 글꼴 사슬 교체). 알 수 없는 언어면 한국어.
func setLang(code string) {
	m := map[string]string(nil)
	if code != "ko" {
		f, err := langFS.Open("assets/lang/" + code + ".json.gz")
		if err == nil {
			defer f.Close()
			if zr, err := gzip.NewReader(f); err == nil {
				b, _ := io.ReadAll(zr)
				json.Unmarshal(b, &m)
			}
		}
		if m == nil {
			code = "ko"
		}
	}
	if m != nil {
		localisePublicMissionTitles(code, m)
		localiseOperations(code, m)
		localiseHeritage(code, m)
		localiseServiceNames(code, m)
		localiseFieldEquipment(code, m)
		localiseAncientArms(code, m)
		localiseCampaign19(code, m)
		for i, key := range hattinText["ko"] {
			if rows := hattinText[code]; i < len(rows) {
				m[key] = rows[i]
			}
		}
	}
	curLang, trMap = code, m
	trPatMemo = map[string]trRes{}
	if os.Getenv("REALMS_I18N_MISS") != "" && missLog == nil {
		missLog = map[string]bool{}
	}
	resetFaces()
	ebiten.SetWindowTitle(T(gameTitle))
}

// hangulN: 못 찾은 조각들에 남은 한글 글자 수(적을수록 많이 옮긴 것)
func hangulN(xs []string) int {
	n := 0
	for _, x := range xs {
		for _, r := range x {
			if unicode.Is(unicode.Hangul, r) {
				n++
			}
		}
	}
	return n
}

func hasHangul(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Hangul, r) {
			return true
		}
	}
	return false
}

// hasCJK: 한글·한자·가나가 섞였는지(띄어쓰기 없이 글자 단위로 줄을 바꿔도 되는 글)
func hasCJK(s string) bool {
	for _, r := range s {
		if unicode.In(r, unicode.Hangul, unicode.Han, unicode.Hiragana, unicode.Katakana) {
			return true
		}
	}
	return false
}

// trPatterns: 미리 만들어 저장해 두는 조립 문장(목표 문구·메시지 등)의 틀.
// 목록에 통째로 없는 글은 이 틀에 맞춰 %s 자리를 떼어 번역한 뒤 번역된 틀에 다시 넣는다.
var trPatterns = []string{
	"%s이(가) 살아남기",
	"%s을(를) 지키지 못했습니다.",
	"%s이(가) 무너졌습니다.",
	"%s이(가) 쓰러졌습니다.",
	"%s — 임무 완수!",
	"%s의 대기념물",
	"%s 2세",
	"목표 달성: %s",
	"보급을 맡은 %s 거점 무력화",
	"(선택) %s",
	"%s 필요",
	"%s 등장!",
	"%s 켜짐",
	"%s 꺼짐",
	"%s로 발전",
	"%s(으)로 업그레이드",
	"%s 업그레이드 완료",
	"%s 연구 완료",
	"승리! %s",
	"패배. %s",
	"치트: %s",
	"대형: %s",
	"%s 채집 중",
	"%s 자동 재건설: 켜짐",
	"%s 자동 재건설: 꺼짐",
	"%s 100 사기",
	"%s 100 팔기",
	"%s 사기",
	"%s 팔기",
	"%s — 눌러서 내보내기",
	"%s 자동 재건설 켜짐",
	"%s 자동 재건설 꺼짐",
	"%s이(가) 당신의 지휘 아래 들어왔습니다.",
	"%s이(가) 등을 돌렸습니다!",
	"%s이(가) 동맹이 되었습니다.",
	"%s의 왕이 쓰러졌습니다!",
	"%s이 고갈되었습니다(방앗간의 자동 재건설이 꺼져 있음).",
	"%s이 고갈되었습니다(다시 채울 나무 부족).",
}

type trPat struct{ pre, suf, key string }

// trRes: 조립된 글의 번역 결과. miss는 끝내 못 찾은 가장 작은 조각들.
type trRes struct {
	s    string
	miss []string
}

var (
	trPats    []trPat
	trPatMemo = map[string]trRes{}
)

// 조각 나누기: 앞머리 표시와 나누개. 대사("화자: 대사"), 목록("가 · 나"), 툴팁("이름 (Q)", "※ 이유") 등
// 코드가 이어 붙인 글을 조각마다 번역한다. 여러 방법 가운데 못 찾은 조각이 가장 적은 쪽을 고른다.
var (
	segPre  = []string{"· ", "※ ", "□ ", "◇ ", "■ ", "▶", "→ ", "★ ", "• ", "- ", "… "}
	segSeps = []string{"\n", ": ", " — ", " · ", " → ", " / ", ", ", " | "}
)

// trComp: 목록에 통째로 없는 글을 틀(trPatterns)이나 조각으로 번역한다(결과는 기억해 둔다).
func trComp(s string, depth int) trRes {
	if v, ok := modT(s); ok { // user mods' names and text (mods.go)
		return trRes{s: v}
	}
	if !hasHangul(s) {
		return trRes{s: s}
	}
	if v, ok := trMap[s]; ok {
		return trRes{s: v}
	}
	if v, ok := modUIT(s); ok {
		return trRes{s: v}
	}
	if r, ok := trPatMemo[s]; ok {
		return r
	}
	best := trRes{s, []string{s}}
	try := func(r trRes) bool {
		if hangulN(r.miss) < hangulN(best.miss) {
			best = r
		}
		return len(best.miss) == 0
	}
	if depth < 8 {
		if trPats == nil {
			for _, p := range trPatterns {
				i := strings.Index(p, "%s")
				trPats = append(trPats, trPat{p[:i], p[i+2:], p})
			}
		}
		done := false
		for _, p := range trPats {
			if len(s) > len(p.pre)+len(p.suf) && strings.HasPrefix(s, p.pre) && strings.HasSuffix(s, p.suf) {
				if f, ok := trMap[p.key]; ok {
					m := trComp(s[len(p.pre):len(s)-len(p.suf)], depth+1)
					if done = try(trRes{fmt.Sprintf(f, m.s), m.miss}); done {
						break
					}
				}
			}
		}
		for _, p := range segPre {
			if !done && len(s) > len(p) && strings.HasPrefix(s, p) {
				m := trComp(s[len(p):], depth+1)
				done = try(trRes{p + m.s, m.miss})
			}
		}
		// "[꼬리표] 글"
		if i := strings.Index(s, "] "); !done && strings.HasPrefix(s, "[") && i > 1 {
			a, b := trComp(s[1:i], depth+1), trComp(s[i+2:], depth+1)
			done = try(trRes{"[" + a.s + "] " + b.s, append(append([]string{}, a.miss...), b.miss...)})
		}
		// "글 (꼬리)": 단축키·분류·문명 이름 등(문명 이름이면 문명 번역을 먼저)
		if i := strings.LastIndex(s, " ("); !done && i > 0 && strings.HasSuffix(s, ")") {
			a, b := trComp(s[:i], depth+1), trComp(s[i+2:len(s)-1], depth+1)
			if v, ok := trMap["문명:"+s[i+2:len(s)-1]]; ok {
				b = trRes{s: v}
			}
			done = try(trRes{a.s + " (" + b.s + ")", append(append([]string{}, a.miss...), b.miss...)})
		}
		for _, sep := range segSeps {
			if done || !strings.Contains(s, sep) {
				continue
			}
			var parts []string
			if sep == ": " {
				parts = strings.SplitN(s, sep, 2) // 대사 안의 쌍점은 그대로 둔다
			} else {
				parts = strings.Split(s, sep)
			}
			var r trRes
			for i, x := range parts {
				m := trComp(x, depth+1)
				parts[i] = m.s
				r.miss = append(r.miss, m.miss...)
			}
			r.s = strings.Join(parts, sep)
			done = try(r)
		}
	}
	if len(trPatMemo) > 20000 {
		trPatMemo = map[string]trRes{}
	}
	trPatMemo[s] = best
	return best
}

// T는 한국어 원문 s를 고른 언어로 바꾼다. 없으면 s 그대로.
func T(s string) string {
	if s == "" {
		return s
	}
	if v, ok := modT(s); ok { // user mods' names and text tables (mods.go)
		return v
	}
	if trMap == nil {
		return modTOut(s)
	}
	if v, ok := trMap[s]; ok {
		return modTOut(v)
	}
	if v, ok := modUIT(s); ok {
		return v
	}
	r := trComp(s, 0)
	if missLog != nil && len(r.miss) > 0 {
		missMu.Lock()
		for _, m := range r.miss {
			if hasHangul(m) {
				missLog[m] = true
			}
		}
		missMu.Unlock()
	}
	return modTOut(r.s)
}

// Tf는 서식 문자열과 문자열 인자를 모두 번역해 Sprintf 한다.
// 번역문은 %[2]s 처럼 순서를 바꿔 쓸 수 있다.
func Tf(format string, a ...any) string {
	if trMap == nil && modRT == nil {
		return fmt.Sprintf(format, a...)
	}
	b := make([]any, len(a))
	for i, x := range a {
		if s, ok := x.(string); ok {
			x = T(s)
		}
		b[i] = x
	}
	return fmt.Sprintf(T(format), b...)
}

// TCiv는 문명 이름을 바꾼다. '금(여진)·위·오·요·촉'처럼 한 글자 이름이 일반 낱말(자원 '금' 등)과 겹치므로
// 문명 이름은 "문명:" 열쇠를 먼저 찾는다.
func TCiv(name string) string {
	if trMap != nil {
		if v, ok := trMap["문명:"+name]; ok {
			return v
		}
	}
	return T(name)
}

// Tjoin은 조각마다 번역해 sep으로 잇는다.
func Tjoin(parts []string, sep string) string {
	out := make([]string, len(parts))
	for i, p := range parts {
		out[i] = T(p)
	}
	return strings.Join(out, sep)
}

// dumpMisses: 개발용 미번역 목록을 파일로 적는다.
func dumpMisses() {
	p := os.Getenv("REALMS_I18N_MISS")
	if p == "" || missLog == nil {
		return
	}
	missMu.Lock()
	defer missMu.Unlock()
	keys := make([]string, 0, len(missLog))
	for k := range missLog {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	old, _ := os.ReadFile(p)
	var buf bytes.Buffer
	buf.Write(old)
	for _, k := range keys {
		buf.WriteString(strings.ReplaceAll(k, "\n", "\\n") + "\n")
	}
	os.WriteFile(p, buf.Bytes(), 0o644)
}
