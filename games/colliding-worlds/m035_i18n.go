package main

import (
	"embed"
	"encoding/json"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"
)

//go:embed assets/lang
var langFS embed.FS

type langInfo struct {
	Code string
	Name string
}

var langs = []langInfo{
	{"ko", "한국어"},
	{"en", "English (UK)"},
	{"es", "Español (España)"},
	{"ja", "日本語"},
	{"zh", "简体中文"},
	{"fr", "Français"},
	{"de", "Deutsch"},
}

type trTmpl struct {
	re   *regexp.Regexp
	out  string
	strs []bool
	lit  string
}

var (
	curLang  = "ko"
	trDict   map[string]string
	trTmpls  []trTmpl
	trFrag   map[rune][]string
	trCache  = map[string]string{}
	trMu     sync.Mutex
	trMiss   map[string]bool
	verbRe   = regexp.MustCompile(`%[-+# 0]*\d*(?:\.\d+)?[sdvfqxXgtc]|%%`)
	trPhRe   = regexp.MustCompile(`\{(\d+)\}`)
	trSeps   = []string{"\n", "   ", " · ", " — ", " – ", " | ", " / ", " ↔ ", " → ", ": ", ", "}
	trParenR = regexp.MustCompile(`^(.+?)\s*\(([^()]+)\)$`)
)

func setLang(code string) {
	trMu.Lock()
	defer trMu.Unlock()
	trDict, trTmpls, trFrag, trCache = nil, nil, nil, map[string]string{}
	curLang = "ko"
	if code != "" && code != "ko" {
		if b, err := langFS.ReadFile("assets/lang/" + code + ".json"); err == nil {
			d := map[string]string{}
			if json.Unmarshal(b, &d) == nil && len(d) > 0 {

				for k, v := range novel41[code] {
					d[k] = v
				}
				for ko, t := range d {
					k, t2 := strings.TrimSpace(ko), strings.TrimSpace(t)
					if k != ko && k != "" {
						if _, ok := d[k]; !ok {
							d[k] = t2
						}
					}

					if b := strings.TrimSuffix(k, ":"); b != k && b != "" && !verbRe.MatchString(b) {
						if _, ok := d[b]; !ok {
							d[b] = strings.TrimSpace(strings.TrimRight(t2, ":："))
						}
					}
				}
				modLangAdd(code, d) // the game's strings for user mods (m734_mods.go)
				trDict, curLang = d, code
				trTmpls = buildTmpls(d)
				trFrag = buildFrag(d)
			}
		}
	}
	if os.Getenv("CW_TRDUMP") != "" && trMiss == nil {
		trMiss = map[string]bool{}
	}
	setLangFonts(curLang)
}

func buildTmpls(d map[string]string) []trTmpl {
	var out []trTmpl
	for ko, tr := range d {
		if !verbRe.MatchString(ko) {
			continue
		}
		var re strings.Builder
		var strs []bool
		re.WriteString("^")
		last, lit := 0, ""
		for _, m := range verbRe.FindAllStringIndex(ko, -1) {
			part := ko[last:m[0]]
			re.WriteString(regexp.QuoteMeta(part))
			if len(part) > len(lit) {
				lit = part
			}
			v := ko[m[0]:m[1]]
			switch v[len(v)-1] {
			case '%':
				re.WriteString("%")
			case 'd':
				re.WriteString(`([-+]?[0-9][0-9,]*)`)
				strs = append(strs, false)
			case 'f', 'g':
				re.WriteString(`([-+]?[0-9]+(?:\.[0-9]+)?)`)
				strs = append(strs, false)
			default:
				re.WriteString(`(.+?)`)
				strs = append(strs, true)
			}
			last = m[1]
		}
		if part := ko[last:]; true {
			re.WriteString(regexp.QuoteMeta(part))
			if len(part) > len(lit) {
				lit = part
			}
		}
		re.WriteString("$")
		if strings.TrimSpace(lit) == "" {
			continue
		}
		r, err := regexp.Compile(re.String())
		if err != nil {
			continue
		}
		out = append(out, trTmpl{re: r, out: tr, strs: strs, lit: lit})
	}

	sort.Slice(out, func(i, j int) bool {
		if len(out[i].lit) != len(out[j].lit) {
			return len(out[i].lit) > len(out[j].lit)
		}
		return out[i].re.String() < out[j].re.String()
	})
	return out
}

func buildFrag(d map[string]string) map[rune][]string {
	out := map[rune][]string{}
	for ko := range d {
		if utf8.RuneCountInString(ko) < 2 || verbRe.MatchString(ko) || !hasHangul(ko) {
			continue
		}
		r, _ := utf8.DecodeRuneInString(ko)
		out[r] = append(out[r], ko)
	}
	for r, ks := range out {
		sort.Slice(ks, func(i, j int) bool {
			if len(ks[i]) != len(ks[j]) {
				return len(ks[i]) > len(ks[j])
			}
			return ks[i] < ks[j]
		})
		out[r] = ks
	}
	return out
}

func trStitch(s string) (string, bool) {
	var b strings.Builder
	changed := false
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		hit := false
		for _, k := range trFrag[r] {
			if strings.HasPrefix(s[i:], k) {
				b.WriteString(trDict[k])
				i += len(k)
				hit, changed = true, true
				break
			}
		}
		if !hit {
			b.WriteString(s[i : i+n])
			i += n
		}
	}
	if !changed {
		return s, false
	}
	out := b.String()

	if hangulCount(out)*10 > hangulCount(s)*3 {
		return s, false
	}
	return out, !hasHangul(out)
}

func hangulCount(s string) int {
	n := 0
	for _, r := range s {
		if r >= 0xAC00 && r <= 0xD7A3 {
			n++
		}
	}
	return n
}

func hasHangul(s string) bool {
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		if r >= 0xAC00 && r <= 0xD7A3 || r >= 0x3131 && r <= 0x318E {
			return true
		}
		i += n
	}
	return false
}

func tr(s string) string {
	if modRT != nil { // user mods' names and text tables (m734_mods.go)
		if v, ok := modT(s); ok {
			return v
		}
	}
	if curLang == "ko" || trDict == nil || !hasHangul(s) {
		return modTOut(s)
	}
	trMu.Lock()
	defer trMu.Unlock()
	if t, ok := trCache[s]; ok {
		return t
	}
	t, ok := trFind(s, 0)
	if !ok && trMiss != nil {
		trMiss[s] = true
	}
	t = modTOut(t)
	if len(trCache) > 30000 {
		trCache = map[string]string{}
	}
	trCache[s] = t
	return t
}

func trFind(s string, depth int) (string, bool) {
	if v, ok := modT(s); ok {
		return v, true
	}
	if !hasHangul(s) {
		return s, true
	}
	if t, ok := trDict[s]; ok {
		return t, true
	}
	if t, ok := publicAffiliationTr(s, depth); ok { // unit names (m758_public_unit_affiliation.go)
		return t, true
	}

	if ts := strings.TrimSpace(s); ts != s && ts != "" {
		if t, ok := trFind(ts, depth); ok {
			i := strings.Index(s, ts)
			return s[:i] + t + s[i+len(ts):], true
		}
	}
	if depth > 4 {
		return s, false
	}
	for _, tm := range trTmpls {
		if !strings.Contains(s, tm.lit) {
			continue
		}
		m := tm.re.FindStringSubmatch(s)
		if m == nil {
			continue
		}
		args := m[1:]
		ok := true
		out := trPhRe.ReplaceAllStringFunc(tm.out, func(ph string) string {
			i := 0
			for _, c := range ph[1 : len(ph)-1] {
				i = i*10 + int(c-'0')
			}
			if i >= len(args) {
				return ph
			}
			a := args[i]
			if i < len(tm.strs) && tm.strs[i] {
				t, k := trFind(a, depth+1)
				ok = ok && k
				return t
			}
			return a
		})
		return out, ok
	}
	if m := trParenR.FindStringSubmatch(s); m != nil {
		a, ka := trFind(m[1], depth+1)
		b, kb := trFind(m[2], depth+1)
		if ka && kb {
			return a + " (" + b + ")", true
		}
	}
	for _, sep := range trSeps {
		if !strings.Contains(s, sep) {
			continue
		}
		parts := strings.Split(s, sep)
		all := true
		for i, p := range parts {
			t, k := trFind(p, depth+1)
			parts[i] = t
			all = all && k
		}
		return strings.Join(parts, sep), all
	}
	return trStitch(s)
}

func trMissing() []string {
	trMu.Lock()
	defer trMu.Unlock()
	var out []string
	for s := range trMiss {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}
