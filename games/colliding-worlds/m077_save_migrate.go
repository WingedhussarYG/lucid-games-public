package main

// Saves from the previous (private-origin) release.
//
// The platform hook (migrate-private.mjs) only checks the envelope, normalises
// file names and marks RTS saves with migMark; the conversion itself happens
// here so it works on every platform. Old values are never named in source:
// the table holds sha256("lucid-migrate/v1/colliding-worlds/"+kind+"/"+old)[:20]
// keys mapped to public values.
//
// The gob decoder stays neutral: before decoding, the type-definition
// messages of the gob stream are rewritten so that struct fields whose
// name hashes to a "field" entry carry the public field name. Values are
// copied byte for byte, so the standard decoder then fills the public
// structs; fields that no longer exist are skipped by gob as usual.

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/gob"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync"
)

//go:embed assets/migrate/colliding-worlds-v1.json
var migFS embed.FS

const (
	migPrefix = "lucid-migrate/v1/colliding-worlds/"
	migMark   = "pv1_"
)

var (
	migOnce sync.Once
	migKeys map[string]string
)

func migTable() map[string]string {
	migOnce.Do(func() {
		migKeys = map[string]string{}
		b, err := migFS.ReadFile("assets/migrate/colliding-worlds-v1.json")
		if err != nil {
			return
		}
		var t struct {
			V    int
			Keys map[string]string
		}
		if json.Unmarshal(b, &t) == nil && t.V == 1 {
			migKeys = t.Keys
		}
	})
	return migKeys
}

func migKey(kind, old string) string {
	h := sha256.Sum256([]byte(migPrefix + kind + "/" + old))
	return hex.EncodeToString(h[:])[:20]
}

func migLookup(kind, old string) (string, bool) {
	if old == "" {
		return "", false
	}
	v, ok := migTable()[migKey(kind, old)]
	return v, ok
}

// ---- neutral gob type rewriting ----

type gobCopy struct {
	in  []byte
	p   int
	out []byte
	bad bool
}

func (g *gobCopy) readUint() (uint64, []byte) {
	if g.p >= len(g.in) {
		g.bad = true
		return 0, nil
	}
	s := g.p
	c := g.in[g.p]
	g.p++
	if c < 128 {
		return uint64(c), g.in[s:g.p]
	}
	n := 256 - int(c)
	if n > 8 || g.p+n > len(g.in) {
		g.bad = true
		return 0, nil
	}
	var v uint64
	for i := 0; i < n; i++ {
		v = v<<8 | uint64(g.in[g.p])
		g.p++
	}
	return v, g.in[s:g.p]
}

func (g *gobCopy) copyUint() uint64 {
	v, raw := g.readUint()
	g.out = append(g.out, raw...)
	return v
}

func gobPutUint(out []byte, v uint64) []byte {
	if v < 128 {
		return append(out, byte(v))
	}
	var b [8]byte
	n := 0
	for x := v; x > 0; x >>= 8 {
		n++
	}
	for i := 0; i < n; i++ {
		b[i] = byte(v >> (8 * (n - 1 - i)))
	}
	out = append(out, byte(256-n))
	return append(out, b[:n]...)
}

func (g *gobCopy) readString() string {
	n, _ := g.readUint()
	if g.bad || g.p+int(n) > len(g.in) {
		g.bad = true
		return ""
	}
	s := string(g.in[g.p : g.p+int(n)])
	g.p += int(n)
	return s
}

func (g *gobCopy) putString(s string) {
	g.out = gobPutUint(g.out, uint64(len(s)))
	g.out = append(g.out, s...)
}

// fields walks a gob struct value, copying the field deltas.
func (g *gobCopy) fields(h func(f int)) {
	f := -1
	for !g.bad {
		d := g.copyUint()
		if d == 0 {
			return
		}
		f += int(d)
		h(f)
	}
}

// wireType copies one type definition, renaming struct fields by hash.
func (g *gobCopy) wireType() (renamed bool) {
	common := func(name *string) {
		g.fields(func(f int) {
			switch f {
			case 0:
				*name = g.readString()
				g.putString(*name)
			case 1:
				g.copyUint()
			default:
				g.bad = true
			}
		})
	}
	g.fields(func(kind int) {
		var name string
		switch kind {
		case 0, 1, 3:
			g.fields(func(f int) {
				if f == 0 {
					common(&name)
				} else if f <= 2 {
					g.copyUint()
				} else {
					g.bad = true
				}
			})
		case 2:
			g.fields(func(f int) {
				switch f {
				case 0:
					common(&name)
				case 1:
					n := g.copyUint()
					for i := uint64(0); i < n && !g.bad; i++ {
						g.fields(func(ff int) {
							switch ff {
							case 0:
								fn := g.readString()
								if nn, ok := migLookup("field", name+"."+fn); ok {
									fn, renamed = nn, true
								}
								g.putString(fn)
							case 1:
								g.copyUint()
							default:
								g.bad = true
							}
						})
					}
				default:
					g.bad = true
				}
			})
		case 4, 5, 6:
			g.fields(func(f int) {
				if f == 0 {
					common(&name)
				} else {
					g.bad = true
				}
			})
		default:
			g.bad = true
		}
	})
	return renamed
}

// migRewriteGob returns the gob stream with renamed fields and whether any
// field was renamed (which marks a save of the previous release).
func migRewriteGob(data []byte) ([]byte, bool, error) {
	r := &gobCopy{in: data}
	var out []byte
	renamed := false
	for r.p < len(data) {
		n, _ := r.readUint()
		if r.bad || r.p+int(n) > len(data) {
			return nil, false, errors.New("save stream is damaged")
		}
		msg := data[r.p : r.p+int(n)]
		r.p += int(n)
		b := &gobCopy{in: msg}
		idu, raw := b.readUint()
		if b.bad {
			return nil, false, errors.New("save stream is damaged")
		}
		if idu&1 == 0 { // non-negative type id: a value, copied as is
			out = gobPutUint(out, uint64(len(msg)))
			out = append(out, msg...)
			continue
		}
		b.out = append(b.out, raw...)
		if b.wireType() {
			renamed = true
		}
		if b.bad || b.p != len(msg) {
			return nil, false, errors.New("save stream is damaged")
		}
		out = gobPutUint(out, uint64(len(b.out)))
		out = append(out, b.out...)
	}
	return out, renamed, nil
}

// ---- RTS saves ----

// migDecodeSave reads a save; for one of the previous release it converts
// keys to public values and reports how many items could not be kept.
func migDecodeSave(file string, data []byte) (meta SaveMeta, sg SaveGame, private bool, dropped int, err error) {
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return
	}
	defer zr.Close()
	var raw bytes.Buffer
	if _, err = raw.ReadFrom(zr); err != nil {
		return
	}
	stream, renamed, err := migRewriteGob(raw.Bytes())
	if err != nil {
		return
	}
	dec := gob.NewDecoder(bytes.NewReader(stream))
	if err = dec.Decode(&meta); err != nil {
		return
	}
	if meta.Ver != saveVersion {
		return
	}
	if err = dec.Decode(&sg); err != nil {
		return
	}
	private = renamed || strings.HasPrefix(file, migMark) || migUnknownCiv(&sg)
	// modes renamed in this edition must be known before the mode check below
	pubRename(&meta.Mode)
	pubRename(&sg.S.Mode)
	if private {
		dropped = migConvertSave(&meta, &sg)
	}
	pubRenameSave(&meta, &sg)
	return
}

func migUnknownCiv(sg *SaveGame) bool {
	mods := modSaveKeys(sg)
	for _, p := range sg.Players {
		if GD.CivByKey[p.CivKey] == nil && !mods[p.CivKey] {
			if _, ok := migLookup("civ", p.CivKey); ok {
				return true
			}
		}
	}
	return false
}

func migUnit(id int) (int, bool) {
	if id == 0 || GD.Units[id] != nil {
		return id, true
	}
	if v, ok := migLookup("unit", strconv.Itoa(id)); ok {
		if n, err := strconv.Atoi(v); err == nil {
			if GD.Units[n] != nil {
				return n, true
			}
			id = n
		}
	}
	if n, ok := publicRetiredSummon(id); ok && GD.Units[n] != nil {
		return n, true
	}
	return 0, false
}

func migConvertSave(meta *SaveMeta, sg *SaveGame) int {
	dropped := 0
	// a mode this edition does not know plays and shows as the basic random map
	if meta.Mode != "campaign" && !modeKnown(meta.Mode) {
		meta.Mode = "random"
	}
	if sg.S.Mode != "" && !modeKnown(sg.S.Mode) {
		sg.S.Mode = "random"
	}
	conv := func(kind string, s *string) {
		if n, ok := migLookup(kind, *s); ok {
			*s = n
		}
	}
	fallback := ""
	if civs := v22FamilyCivs(sg.S.FactionFamily); len(civs) > 0 {
		fallback = civs[0].Key
	} else if len(GD.Civs) > 0 {
		fallback = GD.Civs[0].Key
	}
	civ := func(s *string) {
		conv("civ", s)
		if GD.CivByKey[*s] == nil && fallback != "" {
			*s, dropped = fallback, dropped+1
		}
	}
	for i := range sg.S.Players {
		civ(&sg.S.Players[i].CivKey)
	}
	conv("map", &sg.S.MapType)
	conv("map", &sg.MapKind)
	conv("map", &meta.MapType)
	conv("civname", &meta.Civ)
	for i, s := range meta.Players {
		if j := strings.LastIndex(s, " ("); j >= 0 && strings.HasSuffix(s, ")") {
			head, c := s[:j], s[j+2:len(s)-1]
			conv("civname", &head)
			conv("civname", &c)
			meta.Players[i] = head + " (" + c + ")"
		}
	}
	if sg.HasCamp && (sg.CI >= len(campData) || sg.MI >= len(campData[sg.CI].Ms)) {
		// the historical missions are not part of this release: keep the battle as a free game
		sg.HasCamp, sg.ObjDone, sg.ObjHidden, sg.ObjT, sg.Fired, sg.FacAt, sg.Said = false, nil, nil, nil, nil, nil, nil
		meta.Campaign = ""
		dropped++
	}
	for i := range sg.Players {
		p := &sg.Players[i]
		civ(&p.CivKey)
		conv("civname", &p.Name)
		if p.Tier != nil {
			t := map[string]int{}
			for k, v := range p.Tier {
				conv("line", &k)
				if v > t[k] {
					t[k] = v
				}
			}
			p.Tier = t
		}
		for id := range p.Techs {
			if techByID[id] == nil && id != ageTechs[0] && id != ageTechs[1] && id != ageTechs[2] {
				delete(p.Techs, id)
				dropped++
			}
		}
		if p.HeroMade != nil {
			h := map[int]bool{}
			for id, v := range p.HeroMade {
				if n, ok := migUnit(id); ok {
					h[n] = v
				}
			}
			p.HeroMade = h
		}
	}
	kept := sg.Kuli[:0]
	for _, se := range sg.Kuli {
		if se.UID != 0 {
			n, ok := migUnit(se.UID)
			if !ok {
				dropped++
				continue
			}
			se.UID = n
		}
		q := se.E.BQueue[:0]
		for _, it := range se.E.BQueue {
			if it.Unit != 0 {
				n, ok := migUnit(it.Unit)
				if !ok {
					dropped++
					continue
				}
				it.Unit = n
			}
			// An upgrade in progress stores the negative target unit ID.
			if it.Tech < 0 {
				if id, ok := migUnit(-it.Tech); ok && GD.Upgrades[id] != nil {
					it.Tech = -id
				}
			}
			conv("line", &it.Line)
			q = append(q, it)
		}
		se.E.BQueue = q
		kept = append(kept, se)
	}
	sg.Kuli = kept
	sg.Msgs = nil // old notices carry the previous names
	return dropped
}

// migMeta converts the list-screen strings of a previous-release save.
func migMeta(file string, m *SaveMeta) {
	pubRename(&m.Mode)
	m.Civ = pubCurrentFactionName(m.Civ)
	for i := range m.Players {
		m.Players[i] = pubCurrentFactionName(m.Players[i])
	}
	if !strings.HasPrefix(file, migMark) {
		if _, ok := migLookup("civname", m.Civ); !ok {
			return
		}
	}
	var sg SaveGame
	migConvertSave(m, &sg)
}

// migNotice is the one-time message after a converted save is loaded.
// The text is stored in Korean and translated where it is drawn.
func migNotice(dropped int) string {
	return strings.Replace("이전 버전 세이브를 공개판으로 변환했습니다. 옮기지 못한 항목: %d개", "%d", strconv.Itoa(dropped), 1)
}

// migLastDropped is the dropped count of the last converted save loaded, or -1.
var migLastDropped = -1

// ---- campaign saves (JSON) ----

// migGalaxy converts a campaign save of the previous release. ok is false
// when the save needs no conversion.
func migGalaxy(b []byte) (out []byte, dropped int, ok bool) {
	var probe struct{ Fac []struct{ Civ string } }
	if json.Unmarshal(b, &probe) != nil {
		return nil, 0, false
	}
	need := false
	for _, f := range probe.Fac {
		if GD.CivByKey[f.Civ] == nil {
			need = true
		}
	}
	if !need {
		return nil, 0, false
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var v map[string]any
	if d.Decode(&v) != nil {
		return nil, 0, false
	}
	var walk func(x any) any
	walk = func(x any) any {
		switch t := x.(type) {
		case map[string]any:
			for k, e := range t {
				t[k] = walk(e)
			}
		case []any:
			for i, e := range t {
				t[i] = walk(e)
			}
		case string:
			for _, kind := range []string{"civ", "planet", "map", "civname", "planetname", "mapname"} {
				if n, ok := migLookup(kind, t); ok {
					return n
				}
			}
		}
		return x
	}
	walk(v)
	fallback := ""
	if civs := v22FamilyCivs(v22Science); len(civs) > 0 {
		fallback = civs[0].Key
	}
	if fs, okf := v["Fac"].([]any); okf {
		for _, f := range fs {
			if m, okm := f.(map[string]any); okm {
				if s, _ := m["Civ"].(string); GD.CivByKey[s] == nil {
					m["Civ"] = fallback
					dropped++
				}
			}
		}
	}
	v["Log"] = []any{migNotice(dropped)}
	out, err := json.Marshal(v)
	if err != nil {
		return nil, 0, false
	}
	return out, dropped, true
}
