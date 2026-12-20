package main

// User mods: desktop launcher only (docs/MODDING.md, "lucid-mod" schema 1, section 6 "world-of-realms").
//
// The launcher checks every mod (launcher-desktop/app/mods.cjs) and hands the enabled ones to the game as a read-only
// manifest that its local server answers at /api/mods, with the mods' images under /__lucid_mods/<id>/assets/.
// game/index.html reads both only when it runs inside the desktop launcher (the website never has them) and gives
// them to Go as window.realmsMods (the manifest text) and window.realmsModImages (decoded RGBA pixels).
//
// Mods are data only. The game checks the manifest again here: unknown fields or sections reject that mod, numbers are
// clamped to the ranges the launcher allows, and ids that do not resolve are ignored. Nothing in a mod is executed.
//
// Mapping onto World of Realms:
//   factions  → CivData (stock civilisation key, e.g. "england"; a new id copies its basedOn civilisation)
//   units     → UnitData (stock id from mod-template.json; a new id copies its basedOn unit, behaves like it and
//               uses its 3D model unless the mod gives a sprite sheet)
//   buildings → BuildingData per BKind (stock building names below); a new id is the basedOn building as the
//               factions that list it (or its faction) build it
//   abilities → the special rules in combat57.go (stock ability ids below), their numbers become params
//   text      → the i18n tables (lang.go): key = Korean source text or the text shown in that language

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// ---- manifest ---------------------------------------------------------------------------------

type modManifest struct {
	Schema      int               `json:"schema"`
	Game        string            `json:"game"`
	GameVersion string            `json:"gameVersion"`
	Mods        []json.RawMessage `json:"mods"`
}

type modEntry struct {
	ID          string     `json:"id"`
	Version     string     `json:"version"`
	Name        string     `json:"name"`
	Author      string     `json:"author"`
	Permissions []string   `json:"permissions"`
	Content     modContent `json:"content"`
	Assets      []string   `json:"assets"`
}

type modContent struct {
	Factions  []modFaction                 `json:"factions"`
	Units     []modUnit                    `json:"units"`
	Buildings []modBuilding                `json:"buildings"`
	Abilities []modAbility                 `json:"abilities"`
	Text      map[string]map[string]string `json:"text"`
}

type modFaction struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Names       map[string]string `json:"names"`
	BasedOn     string            `json:"basedOn"`
	Color       string            `json:"color"`
	Emblem      string            `json:"emblem"`
	Units       []string          `json:"units"`
	Buildings   []string          `json:"buildings"`
	Description string            `json:"description"`
}

type modUnitStats struct {
	HP          *float64           `json:"hp"`
	Attack      *float64           `json:"attack"`
	Armor       *float64           `json:"armor"`
	PierceArmor *float64           `json:"pierceArmor"`
	Speed       *float64           `json:"speed"`
	Range       *float64           `json:"range"`
	Sight       *float64           `json:"sight"`
	BuildTime   *float64           `json:"buildTime"`
	Population  *float64           `json:"population"`
	AttackSpeed *float64           `json:"attackSpeed"`
	Cost        map[string]float64 `json:"cost"`
}

type modBuildingStats struct {
	HP          *float64           `json:"hp"`
	Armor       *float64           `json:"armor"`
	PierceArmor *float64           `json:"pierceArmor"`
	BuildTime   *float64           `json:"buildTime"`
	Sight       *float64           `json:"sight"`
	Population  *float64           `json:"population"`
	Cost        map[string]float64 `json:"cost"`
}

type modSprite struct {
	Image       string  `json:"image"`
	FrameWidth  float64 `json:"frameWidth"`
	FrameHeight float64 `json:"frameHeight"`
	Frames      float64 `json:"frames"`
	FPS         float64 `json:"fps"`
	AnchorX     float64 `json:"anchorX"`
	AnchorY     float64 `json:"anchorY"`
}

type modUnit struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Names       map[string]string `json:"names"`
	Faction     string            `json:"faction"`
	BasedOn     string            `json:"basedOn"`
	Stats       *modUnitStats     `json:"stats"`
	Abilities   *[]string         `json:"abilities"`
	Sprite      *modSprite        `json:"sprite"`
	Portrait    string            `json:"portrait"`
	Description string            `json:"description"`
}

type modBuilding struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Names       map[string]string `json:"names"`
	Faction     string            `json:"faction"`
	BasedOn     string            `json:"basedOn"`
	Stats       *modBuildingStats `json:"stats"`
	Produces    []string          `json:"produces"`
	Sprite      *modSprite        `json:"sprite"`
	Description string            `json:"description"`
}

type modAbilityParams struct {
	Cooldown *float64 `json:"cooldown"`
	Range    *float64 `json:"range"`
	Damage   *float64 `json:"damage"`
	Radius   *float64 `json:"radius"`
	Duration *float64 `json:"duration"`
	Cost     *float64 `json:"cost"`
}

type modAbility struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Names       map[string]string `json:"names"`
	BasedOn     string            `json:"basedOn"`
	Params      *modAbilityParams `json:"params"`
	Icon        string            `json:"icon"`
	Description string            `json:"description"`
}

// The ranges of launcher-desktop/app/mods.cjs rtsRecord (and launcher-mobile/lib/mods.dart). Values outside are clamped.
var (
	modUnitRange = map[string][2]float64{"hp": {1, 1e6}, "attack": {0, 1e5}, "armor": {0, 1e4}, "pierceArmor": {0, 1e4}, "speed": {0, 100}, "range": {0, 100},
		"sight": {0, 100}, "buildTime": {0, 3600}, "population": {0, 100}, "attackSpeed": {0.05, 60}}
	modBuildingRange = map[string][2]float64{"hp": {1, 1e7}, "armor": {0, 1e4}, "pierceArmor": {0, 1e4}, "buildTime": {0, 7200}, "sight": {0, 100}, "population": {0, 500}}
	modParamRange    = map[string][2]float64{"cooldown": {0, 3600}, "range": {0, 100}, "damage": {-1e5, 1e5}, "radius": {0, 100}, "duration": {0, 3600}, "cost": {0, 1e5}}
	modCostRange     = [2]float64{0, 1e6}
	modSpriteRange   = map[string][2]float64{"frameWidth": {1, 1024}, "frameHeight": {1, 1024}, "frames": {1, 256}, "fps": {1, 60}, "anchorX": {0, 1}, "anchorY": {0, 1}}

	modIDRe      = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,46}[a-z0-9]$`)
	modRecordRe  = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,47}$`)
	modRefRe     = regexp.MustCompile(`^[a-z0-9][a-z0-9_:-]{0,63}$`)
	modColorRe   = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	modVersionRe = regexp.MustCompile(`^\d{1,6}\.\d{1,6}\.\d{1,6}(?:[-+][0-9A-Za-z.-]{1,20})?$`)
	modResRe     = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,23}$`)
	modAssetRe   = regexp.MustCompile(`^/__lucid_mods/([a-z0-9][a-z0-9-]{1,46}[a-z0-9])/assets/[A-Za-z0-9._/-]+\.(?:png|webp|jpe?g)$`)
)

// locale tags of the format → WoR UI languages (en-GB wins over en-US for "en")
var modLocales = map[string]struct {
	lang string
	rank int
}{"ko-KR": {"ko", 2}, "ko": {"ko", 1}, "en-GB": {"en", 3}, "en": {"en", 2}, "en-US": {"en", 1}, "es-ES": {"es", 2}, "es": {"es", 1},
	"ja-JP": {"ja", 2}, "ja": {"ja", 1}, "zh-CN": {"zh", 2}, "zh": {"zh", 1}, "de-DE": {"de", 2}, "de": {"de", 1}, "fr-FR": {"fr", 2}, "fr": {"fr", 1}}

func clampMod(v, lo, hi float64) float64 {
	if math.IsNaN(v) {
		return lo
	}
	return math.Max(lo, math.Min(hi, v))
}

func modText(s string, max int) bool {
	if s == "" || len([]rune(s)) > max || strings.TrimSpace(s) != s {
		return false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f || r == '<' || r == '>' {
			return false
		}
	}
	return true
}

// ---- stock ids that mods refer to -------------------------------------------------------------

// buildings: one name per BKind (mod-template.json lists them with their public names)
var modBuildingIDs = [NumBKinds]string{
	BTownCenter: "town-center", BHouse: "house", BLumber: "lumber-camp", BMining: "mining-camp", BMill: "mill", BFarm: "farm", BDock: "dock",
	BBarracks: "barracks", BArchery: "archery-range", BStable: "stable", BBlacksmith: "blacksmith", BMarket: "market", BMonastery: "monastery",
	BUniversity: "university", BSiege: "siege-workshop", BCastle: "castle", BTower: "tower", BWonder: "wonder", BPalisade: "palisade",
	BPalGate: "palisade-gate", BWall: "wall", BGate: "gate", BBombard: "bombard-tower", BFishTrap: "fish-trap", BPasture: "pasture",
	BFeitoria: "trading-post", BCaravanserai: "caravanserai", BKrepost: "frontier-fort", BNursery: "barn",
}

func modBuildingKind(id string) (BKind, bool) {
	for k, n := range modBuildingIDs {
		if n == id {
			return BKind(k), true
		}
	}
	return -1, false
}

// abilities: the special rules of combat57.go a mod can give to units and retune.
// Carriers are the stock units that have the rule; params are the stock numbers (see each use in combat57.go).
type abilityParams struct{ Cooldown, Range, Damage, Radius, Duration, Cost float64 }

type stockAbility struct {
	ID, Name, Desc string
	Carriers       []int
	P              abilityParams
	Params         []string // params the rule reads
}

var stockAbilities = []stockAbility{
	{"charge", "돌격", "첫 공격 피해 +damage%. 대상 range칸 안에서 빠르게 달려듭니다.", []int{232, 534, 9278, 9279, 9280, 9281}, abilityParams{Damage: 50, Range: 2.5}, []string{"damage", "range"}},
	{"shield-mode", "방패 태세", "방패 태세로 바꾸면 근접·원거리 방어 +damage. 바꾸는 데 cooldown초.", []int{1751, 1753}, abilityParams{Damage: 10, Cooldown: 1.5}, []string{"damage", "cooldown"}},
	{"rally-cry", "독려", "공격을 받으면 radius칸 안 아군의 공격력·공격 속도가 duration초 동안 오릅니다.", []int{2562, 2564}, abilityParams{Radius: 3, Duration: 8}, []string{"radius", "duration"}},
	{"terror", "공포", "radius칸 안 적이 duration초 동안 멈춥니다. 재사용 cooldown초.", []int{755, 757, 886, 887}, abilityParams{Radius: 1, Duration: 5, Cooldown: 12}, []string{"radius", "duration", "cooldown"}},
	{"armor-break", "갑옷 깨기", "명중할 때마다 대상 방어 -damage, duration초 동안.", []int{1701, 1703}, abilityParams{Damage: 1, Duration: 30}, []string{"damage", "duration"}},
	{"battle-rhythm", "전투 박자", "연속 공격마다 공격 속도 +damage%(duration초 안에 다시 칠 때, 최대 6번).", []int{2586, 2587}, abilityParams{Damage: 5, Duration: 8}, []string{"damage", "duration"}},
}

func stockAbilityByID(id string) *stockAbility {
	for i := range stockAbilities {
		if stockAbilities[i].ID == id {
			return &stockAbilities[i]
		}
	}
	return nil
}

// modUnitID: the id a mod uses for a stock unit: its internal name in lower case, or "<name>-<number>" when the
// name is shared. The number alone ("4") is accepted too.
func modUnitKeys() map[string]int {
	count := map[string]int{}
	for id, u := range GD.Units {
		if modRT != nil && modRT.units[id] != nil && modRT.units[id].added {
			continue
		}
		count[lowerInt(u)]++
	}
	out := map[string]int{}
	for id, u := range GD.Units {
		if modRT != nil && modRT.units[id] != nil && modRT.units[id].added {
			continue
		}
		out[stockUnitKey(u, count)] = id
	}
	return out
}

func stockUnitKey(u *UnitData, count map[string]int) string {
	k := strings.ToLower(u.Int)
	if !modRecordRe.MatchString(k) || len(k) > 40 {
		return "unit-" + strconv.Itoa(u.ID)
	}
	if count[k] > 1 {
		return k + "-" + strconv.Itoa(u.ID)
	}
	return k
}

// ---- runtime state ----------------------------------------------------------------------------

type modRecord struct {
	ID, Version, Name string
}

type modUnitInfo struct {
	key      string            // mod id of the unit
	added    bool              // a new unit (false: a stock unit changed by a mod)
	root     int               // stock unit it falls back to (its own id for a stock unit)
	abil     map[string]string // ability rule → ability id (granted or inherited)
	sprite   *modSprite
	portrait string
	pop      int
	hasPop   bool
	mod      string
}

type modBldKey struct {
	civ int // civilisation index, -1: none given
	k   BKind
}

type modBldInfo struct {
	key      string
	k        BKind
	name     string
	desc     string
	stats    *modBuildingStats
	produces []int
	civs     map[int]bool // nil: every civilisation
	mod      string
}

type modAbilityDef struct {
	id, rule, name, icon string
	p                    abilityParams
}

type modCivInfo struct {
	key, base, emblem, desc, mod string
	added                        bool
}

type modRuntime struct {
	active    []modRecord
	rejected  []string
	units     map[int]*modUnitInfo
	unitKeys  map[string]int // stock + mod unit ids → unit number
	civs      map[*CivData]*modCivInfo
	abilities map[string]*modAbilityDef // ability id → definition (stock rules included when retuned)
	blds      []*modBldInfo
	bldCache  map[modBldKey]*BuildingData
	lines     map[int][]Line // civilisation index → production lines added by mods
	tr        map[string]map[string]string
	images    map[string]*modImage
	nextUnit  int
	// undo: restores the stock data (tests, and a second apply)
	undo    []func()
	civsLen int
}

// modImage: decoded pixels of a mod image (the page decodes PNG/WebP/JPEG; see game/index.html)
type modImage struct {
	W, H int
	Pix  []byte // RGBA, W*H*4
}

var modRT *modRuntime

const modUnitFirstID = 40000

func activeMods() []modRecord {
	if modRT == nil {
		return nil
	}
	return modRT.active
}

// resetMods restores the stock definitions.
func resetMods() {
	if modRT == nil {
		return
	}
	for i := len(modRT.undo) - 1; i >= 0; i-- {
		modRT.undo[i]()
	}
	modRT = nil
	modGfxReset()
}

func (rt *modRuntime) saveUnit(u *UnitData) {
	cp := *u
	cp.Attacks = append([][2]int(nil), u.Attacks...)
	cp.Armors = append([][2]int(nil), u.Armors...)
	rt.undo = append(rt.undo, func() { *u = cp })
}

// applyMods checks the launcher's manifest and merges the mods into GD. images: decoded mod images by URL.
// Returns the runtime (also kept in modRT); nil when no mod could be used.
func applyMods(raw []byte, images map[string]*modImage) *modRuntime {
	resetMods()
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	var m modManifest
	if err := json.Unmarshal(raw, &m); err != nil || m.Schema != 1 || m.Game != "world-of-realms" || len(m.Mods) > 64 {
		log.Printf("mods: manifest refused")
		return nil
	}
	rt := &modRuntime{units: map[int]*modUnitInfo{}, civs: map[*CivData]*modCivInfo{}, abilities: map[string]*modAbilityDef{},
		bldCache: map[modBldKey]*BuildingData{}, lines: map[int][]Line{}, tr: map[string]map[string]string{},
		images: map[string]*modImage{}, nextUnit: modUnitFirstID, civsLen: len(GD.Civs)}
	modRT = rt
	rt.unitKeys = modUnitKeys()
	seen := map[string]bool{}
	for _, one := range m.Mods {
		e, err := decodeModEntry(one)
		if err == nil && seen[e.ID] {
			err = fmt.Errorf("duplicate mod")
		}
		if err != nil {
			id := e.ID
			if id == "" {
				id = "?"
			}
			rt.rejected = append(rt.rejected, id+": "+err.Error())
			log.Printf("mods: %s refused: %v", id, err)
			continue
		}
		seen[e.ID] = true
		assets := map[string]bool{}
		for _, a := range e.Assets {
			if mm := modAssetRe.FindStringSubmatch(a); mm != nil && mm[1] == e.ID && !strings.Contains(a, "/../") && !strings.Contains(a, "/./") {
				assets[a] = true
				if img := images[a]; img != nil && img.W > 0 && img.H > 0 && img.W <= 4096 && img.H <= 4096 && len(img.Pix) == img.W*img.H*4 {
					rt.images[a] = img
				}
			}
		}
		rt.apply(e, assets)
		rt.active = append(rt.active, modRecord{e.ID, e.Version, e.Name})
	}
	if len(rt.active) == 0 {
		resetMods()
		modRT = &modRuntime{rejected: rt.rejected}
		if len(rt.rejected) == 0 {
			modRT = nil
		}
		return modRT
	}
	rt.buildLines()
	return rt
}

func decodeModEntry(raw json.RawMessage) (modEntry, error) {
	var e modEntry
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields() // the game reads only what the format defines for this game
	if err := dec.Decode(&e); err != nil {
		var id struct {
			ID string `json:"id"`
		}
		json.Unmarshal(raw, &id)
		if !modIDRe.MatchString(id.ID) {
			id.ID = ""
		}
		return modEntry{ID: id.ID}, fmt.Errorf("outside the format: %v", err)
	}
	if !modIDRe.MatchString(e.ID) || !modText(e.Name, 80) || !modVersionRe.MatchString(e.Version) {
		return modEntry{}, fmt.Errorf("bad id, name or version")
	}
	perm := map[string]bool{}
	for _, p := range e.Permissions {
		perm[p] = true
	}
	need := map[string]bool{"rts-factions": len(e.Content.Factions) > 0, "rts-units": len(e.Content.Units) > 0,
		"rts-buildings": len(e.Content.Buildings) > 0, "rts-abilities": len(e.Content.Abilities) > 0, "text": len(e.Content.Text) > 0}
	for p, used := range need {
		if used && !perm[p] {
			return e, fmt.Errorf("permission %s missing", p)
		}
	}
	check := func(id, name string, names map[string]string, desc string) error {
		if !modRecordRe.MatchString(id) || !modText(name, 80) || desc != "" && !modText(desc, 500) {
			return fmt.Errorf("bad record %q", id)
		}
		for l, n := range names {
			if _, ok := modLocales[l]; !ok || !modText(n, 100) {
				return fmt.Errorf("bad name in %q", id)
			}
		}
		return nil
	}
	refs := func(list []string) error {
		for _, r := range list {
			if !modRefRe.MatchString(r) {
				return fmt.Errorf("bad reference %q", r)
			}
		}
		return nil
	}
	ids := map[string]bool{}
	dup := func(kind, id string) error {
		if ids[kind+id] {
			return fmt.Errorf("duplicate %s %q", kind, id)
		}
		ids[kind+id] = true
		return nil
	}
	for _, f := range e.Content.Factions {
		if err := firstErr(check(f.ID, f.Name, f.Names, f.Description), refs(f.Units), refs(f.Buildings), refs(nonEmpty(f.BasedOn)), dup("f", f.ID)); err != nil {
			return e, err
		}
		if f.Color != "" && !modColorRe.MatchString(f.Color) {
			return e, fmt.Errorf("bad colour")
		}
	}
	for _, u := range e.Content.Units {
		var ab []string
		if u.Abilities != nil {
			ab = *u.Abilities
		}
		if err := firstErr(check(u.ID, u.Name, u.Names, u.Description), refs(ab), refs(nonEmpty(u.BasedOn, u.Faction)), dup("u", u.ID)); err != nil {
			return e, err
		}
		if u.Stats != nil {
			for r := range u.Stats.Cost {
				if !modResRe.MatchString(r) {
					return e, fmt.Errorf("bad cost")
				}
			}
		}
	}
	for _, b := range e.Content.Buildings {
		if err := firstErr(check(b.ID, b.Name, b.Names, b.Description), refs(b.Produces), refs(nonEmpty(b.BasedOn, b.Faction)), dup("b", b.ID)); err != nil {
			return e, err
		}
	}
	for _, a := range e.Content.Abilities {
		if err := firstErr(check(a.ID, a.Name, a.Names, a.Description), refs(nonEmpty(a.BasedOn)), dup("a", a.ID)); err != nil {
			return e, err
		}
	}
	for l, tab := range e.Content.Text {
		if _, ok := modLocales[l]; !ok || len(tab) > 10000 {
			return e, fmt.Errorf("bad text table %q", l)
		}
		for from, to := range tab {
			if from == "" || len([]rune(from)) > 500 || !modText(to, 500) {
				return e, fmt.Errorf("bad text entry")
			}
		}
	}
	return e, nil
}

func firstErr(errs ...error) error {
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}

func nonEmpty(xs ...string) []string {
	var out []string
	for _, x := range xs {
		if x != "" {
			out = append(out, x)
		}
	}
	return out
}

// ---- merging ----------------------------------------------------------------------------------

func (rt *modRuntime) asset(assets map[string]bool, url string) string {
	if url != "" && assets[url] {
		return url
	}
	return ""
}

func (rt *modRuntime) names(name string, names map[string]string) {
	rank := map[string]int{}
	for tag, n := range names {
		l := modLocales[tag]
		if rank[l.lang] >= l.rank {
			continue
		}
		rank[l.lang] = l.rank
		if rt.tr[l.lang] == nil {
			rt.tr[l.lang] = map[string]string{}
		}
		rt.tr[l.lang][name] = n
	}
}

func (rt *modRuntime) civByRef(id string) *CivData {
	if c := GD.CivByKey[id]; c != nil {
		return c
	}
	return nil
}

func (rt *modRuntime) unitByRef(id string) int {
	if n, ok := rt.unitKeys[id]; ok {
		return n
	}
	if n, err := strconv.Atoi(id); err == nil && GD.Units[n] != nil && (rt.units[n] == nil || !rt.units[n].added) {
		return n
	}
	return 0
}

func (rt *modRuntime) apply(e modEntry, assets map[string]bool) {
	// abilities first: units refer to them
	for _, a := range e.Content.Abilities {
		rule, base := "", abilityParams{}
		if s := stockAbilityByID(a.ID); s != nil {
			rule, base = s.ID, s.P
			if d := rt.abilities[a.ID]; d != nil {
				base = d.p
			}
		} else if a.BasedOn != "" {
			if d := rt.abilities[a.BasedOn]; d != nil {
				rule, base = d.rule, d.p
			} else if s := stockAbilityByID(a.BasedOn); s != nil {
				rule, base = s.ID, s.P
			}
		}
		if rule == "" {
			log.Printf("mods: %s: ability %s has no basedOn rule", e.ID, a.ID)
			continue
		}
		p := base
		if q := a.Params; q != nil {
			set := func(dst *float64, v *float64, key string) {
				if v != nil {
					r := modParamRange[key]
					*dst = clampMod(*v, r[0], r[1])
				}
			}
			set(&p.Cooldown, q.Cooldown, "cooldown")
			set(&p.Range, q.Range, "range")
			set(&p.Damage, q.Damage, "damage")
			set(&p.Radius, q.Radius, "radius")
			set(&p.Duration, q.Duration, "duration")
			set(&p.Cost, q.Cost, "cost")
		}
		rt.abilities[a.ID] = &modAbilityDef{id: a.ID, rule: rule, name: a.Name, icon: rt.asset(assets, a.Icon), p: p}
		rt.names(a.Name, a.Names)
	}
	// factions: rename stock civilisations, or add one as a copy of its basedOn
	newFactions := map[*CivData]modFaction{}
	for _, f := range e.Content.Factions {
		c := rt.civByRef(f.ID)
		if c == nil {
			base := rt.civByRef(f.BasedOn)
			if base == nil {
				log.Printf("mods: %s: faction %s has no basedOn civilisation", e.ID, f.ID)
				continue
			}
			c = rt.cloneCiv(base, f.ID)
			rt.civs[c] = &modCivInfo{key: f.ID, base: civID(base), added: true, mod: e.ID}
		} else {
			name := c.Name
			rt.undo = append(rt.undo, func() { c.Name = name })
			if rt.civs[c] == nil {
				rt.civs[c] = &modCivInfo{key: civID(c), base: civID(c), mod: e.ID}
			}
		}
		info := rt.civs[c]
		c.Name = f.Name
		rt.names(f.Name, f.Names)
		if f.Description != "" {
			info.desc = f.Description
		}
		if a := rt.asset(assets, f.Emblem); a != "" {
			info.emblem = a
		}
		newFactions[c] = f
	}
	// units (a new unit that a faction of this mod lists goes to the listing factions only)
	listed := map[string]bool{}
	for _, f := range e.Content.Factions {
		for _, u := range f.Units {
			listed[u] = true
		}
	}
	for _, mu := range e.Content.Units {
		rt.applyUnit(e, mu, assets, listed[mu.ID])
	}
	// buildings
	for _, mb := range e.Content.Buildings {
		rt.applyBuilding(e, mb)
	}
	// faction lists: the units they can train and the mod buildings they build
	for c, f := range newFactions {
		for _, ref := range f.Units {
			if id := rt.unitByRef(ref); id != 0 {
				rt.giveUnit(c, id)
			}
		}
		for _, ref := range f.Buildings {
			for _, b := range rt.blds {
				if b.key == ref && b.civs != nil {
					b.civs[c.Index] = true
				}
			}
		}
	}
	// text tables
	for tag, tab := range e.Content.Text {
		l := modLocales[tag].lang
		if rt.tr[l] == nil {
			rt.tr[l] = map[string]string{}
		}
		for from, to := range tab {
			rt.tr[l][from] = to
		}
	}
	rt.bldCache = map[modBldKey]*BuildingData{}
}

func civID(c *CivData) string {
	if c.ModKey != "" {
		return c.ModKey
	}
	return c.Key
}

// cloneCiv: a new faction. It keeps the basedOn civilisation's Key, so every rule written for that civilisation
// (bonuses, look, technology tree) applies; ModKey is its own id in setups and saves.
func (rt *modRuntime) cloneCiv(base *CivData, key string) *CivData {
	c := *base
	c.ModKey = key
	c.Index = len(GD.Civs)
	c.unitSet, c.techSet, c.bldSet = map[int]bool{}, map[int]bool{}, map[int]bool{}
	for k, v := range base.unitSet {
		c.unitSet[k] = v
	}
	for k, v := range base.techSet {
		c.techSet[k] = v
	}
	for k, v := range base.bldSet {
		c.bldSet[k] = v
	}
	c.Units = append([]int(nil), base.Units...)
	GD.Civs = append(GD.Civs, &c)
	GD.CivByKey[key] = &c
	n := len(GD.Civs) - 1
	rt.undo = append(rt.undo, func() {
		if len(GD.Civs) > n {
			GD.Civs = GD.Civs[:n]
		}
		delete(GD.CivByKey, key)
	})
	return &c
}

func (rt *modRuntime) giveUnit(c *CivData, id int) {
	if c.unitSet[id] || c.ancientArms() && ancientReplacement(id) != 0 {
		return
	}
	c.unitSet[id] = true
	c.Units = append(c.Units, id)
	units := c.Units[:len(c.Units)-1]
	rt.undo = append(rt.undo, func() { delete(c.unitSet, id); c.Units = units })
}

func (rt *modRuntime) applyUnit(e modEntry, mu modUnit, assets map[string]bool, listed bool) {
	id := rt.unitByRef(mu.ID)
	var u *UnitData
	info := rt.units[id]
	if id != 0 {
		u = GD.Units[id]
		if info == nil {
			rt.saveUnit(u)
			info = &modUnitInfo{key: mu.ID, root: id, abil: map[string]string{}}
			rt.units[id] = info
		}
	} else {
		baseID := rt.unitByRef(mu.BasedOn)
		if baseID == 0 {
			log.Printf("mods: %s: unit %s has no basedOn unit", e.ID, mu.ID)
			return
		}
		base := GD.Units[baseID]
		id = rt.nextUnit
		rt.nextUnit++
		cp := *base
		cp.ID = id
		cp.Attacks = append([][2]int(nil), base.Attacks...)
		cp.Armors = append([][2]int(nil), base.Armors...)
		u = &cp
		GD.Units[id] = u
		root := baseID
		inherit := map[string]string{}
		if bi := rt.units[baseID]; bi != nil {
			root = bi.root
			for k, v := range bi.abil {
				inherit[k] = v
			}
		}
		for _, s := range stockAbilities {
			if inInts(s.Carriers, baseID) {
				inherit[s.ID] = s.ID
			}
		}
		info = &modUnitInfo{key: mu.ID, added: true, root: root, abil: inherit, sprite: nil}
		if bi := rt.units[baseID]; bi != nil {
			info.sprite, info.portrait, info.pop, info.hasPop = bi.sprite, bi.portrait, bi.pop, bi.hasPop
		}
		rt.units[id] = info
		rt.unitKeys[mu.ID] = id
		rt.undo = append(rt.undo, func() { delete(GD.Units, id) })
		// who can train it: its faction, factions that list it (applied later), or else every civilisation with its base
		if mu.Faction == "" && !listed {
			for _, c := range GD.Civs {
				if c.unitSet[baseID] {
					rt.giveUnit(c, id)
				}
			}
		}
	}
	info.mod = e.ID
	u.Name = mu.Name
	rt.names(mu.Name, mu.Names)
	if mu.Description != "" {
		u.Desc = mu.Description
	}
	if c := rt.civByRef(mu.Faction); c != nil {
		rt.giveUnit(c, id)
	}
	if mu.Abilities != nil {
		if info.added {
			info.abil = map[string]string{}
		}
		for _, a := range *mu.Abilities {
			if d := rt.abilities[a]; d != nil {
				info.abil[d.rule] = a
			} else if s := stockAbilityByID(a); s != nil {
				info.abil[s.ID] = s.ID
			}
		}
	}
	if s := mu.Sprite; s != nil {
		if img := rt.asset(assets, s.Image); img != "" {
			sp := *s
			sp.Image = img
			cl := func(v *float64, key string, def float64) {
				r := modSpriteRange[key]
				if *v == 0 && def != 0 {
					*v = def
				}
				*v = clampMod(*v, r[0], r[1])
			}
			cl(&sp.FrameWidth, "frameWidth", 0)
			cl(&sp.FrameHeight, "frameHeight", 0)
			cl(&sp.Frames, "frames", 1)
			cl(&sp.FPS, "fps", 8)
			cl(&sp.AnchorX, "anchorX", 0)
			cl(&sp.AnchorY, "anchorY", 0)
			info.sprite = &sp
		}
	}
	if p := rt.asset(assets, mu.Portrait); p != "" {
		info.portrait = p
	}
	if st := mu.Stats; st != nil {
		rt.unitStats(u, info, st)
	}
}

func modStat(v *float64, rng map[string][2]float64, key string) (float64, bool) {
	if v == nil {
		return 0, false
	}
	r := rng[key]
	return clampMod(*v, r[0], r[1]), true
}

// modCost: a mod's cost is the whole cost (food, wood, gold, stone; other resources are not used by this game)
func modCost(m map[string]float64) (Cost, bool) {
	if m == nil {
		return Cost{}, false
	}
	var c Cost
	for k, v := range m {
		v = math.Round(clampMod(v, modCostRange[0], modCostRange[1]))
		switch k {
		case "food", "f":
			c.F = v
		case "wood", "w":
			c.W = v
		case "gold", "g":
			c.G = v
		case "stone", "s":
			c.S = v
		}
	}
	return c, true
}

// classDelta adds d to the [class, value] entry (stats keep the main attack/armour classes in step, as applyMod does)
func classDelta(list [][2]int, class int, d float64) {
	for i := range list {
		if list[i][0] == class {
			list[i][1] = int(math.Round(float64(list[i][1]) + d))
			if list[i][1] < 0 {
				list[i][1] = 0
			}
			return
		}
	}
}

func hasClass(list [][2]int, class int) bool {
	for _, a := range list {
		if a[0] == class {
			return true
		}
	}
	return false
}

func (rt *modRuntime) unitStats(u *UnitData, info *modUnitInfo, st *modUnitStats) {
	if v, ok := modStat(st.HP, modUnitRange, "hp"); ok {
		u.HP = v
	}
	if v, ok := modStat(st.Attack, modUnitRange, "attack"); ok {
		d := v - u.Atk
		u.Atk = v
		switch {
		case hasClass(u.Attacks, 4) && u.Rng <= 1:
			classDelta(u.Attacks, 4, d)
		case hasClass(u.Attacks, 3):
			classDelta(u.Attacks, 3, d)
		case hasClass(u.Attacks, 4):
			classDelta(u.Attacks, 4, d)
		}
	}
	if v, ok := modStat(st.Armor, modUnitRange, "armor"); ok {
		classDelta(u.Armors, 4, v-u.MA)
		u.MA = v
	}
	if v, ok := modStat(st.PierceArmor, modUnitRange, "pierceArmor"); ok {
		classDelta(u.Armors, 3, v-u.PA)
		u.PA = v
	}
	if v, ok := modStat(st.Speed, modUnitRange, "speed"); ok {
		u.Spd = v
	}
	if v, ok := modStat(st.Range, modUnitRange, "range"); ok {
		u.Rng = v
		if u.MinR > v {
			u.MinR = 0
		}
	}
	if v, ok := modStat(st.Sight, modUnitRange, "sight"); ok {
		u.LOS = v
	}
	if v, ok := modStat(st.BuildTime, modUnitRange, "buildTime"); ok {
		u.Time = math.Max(1, v) // 0 would divide by zero: one second is the shortest
	}
	if v, ok := modStat(st.AttackSpeed, modUnitRange, "attackSpeed"); ok {
		u.Reload = v // seconds between attacks
	}
	if v, ok := modStat(st.Population, modUnitRange, "population"); ok {
		info.pop, info.hasPop = int(math.Round(v)), true
	}
	if c, ok := modCost(st.Cost); ok {
		u.Cost = c
	}
}

func (rt *modRuntime) applyBuilding(e modEntry, mb modBuilding) {
	k, stock := modBuildingKind(mb.ID)
	b := &modBldInfo{key: mb.ID, name: mb.Name, desc: mb.Description, stats: mb.Stats, mod: e.ID}
	if !stock {
		var ok bool
		if k, ok = modBuildingKind(mb.BasedOn); !ok {
			for _, o := range rt.blds {
				if o.key == mb.BasedOn {
					k, ok = o.k, true
				}
			}
			if !ok {
				log.Printf("mods: %s: building %s has no basedOn building", e.ID, mb.ID)
				return
			}
		}
		// a new building id is the basedOn building as its faction and the factions that list it build it
		b.civs = map[int]bool{}
		if c := rt.civByRef(mb.Faction); c != nil {
			b.civs[c.Index] = true
		}
	}
	b.k = k
	rt.names(mb.Name, mb.Names)
	for _, ref := range mb.Produces {
		if id := rt.unitByRef(ref); id != 0 {
			b.produces = append(b.produces, id)
		}
	}
	rt.blds = append(rt.blds, b)
}

// bldFor: the mod building (if any) that civilisation c builds as kind k. Per-faction ones win over the ones for
// every civilisation; among them the last mod wins.
func (rt *modRuntime) bldFor(c *CivData, k BKind) *modBldInfo {
	var global, own *modBldInfo
	for _, b := range rt.blds {
		if b.k != k {
			continue
		}
		if b.civs == nil {
			global = b
		} else if c != nil && b.civs[c.Index] {
			own = b
		}
	}
	if own != nil {
		return own
	}
	return global
}

// ---- production -------------------------------------------------------------------------------

// buildLines: the production lines mods add, per civilisation (new units and building "produces" lists).
func (rt *modRuntime) buildLines() {
	rt.lines = map[int][]Line{}
	for _, c := range GD.Civs {
		stock := LinesFor(c) // before mod lines exist for c
		ageOf := func(uid int) (int, BKind, bool) {
			for _, l := range stock {
				for i, t := range l.Tiers {
					if t[0] == uid {
						return l.Ages[i], l.Bld, true
					}
				}
			}
			return 0, 0, false
		}
		var out []Line
		added := map[string]bool{}
		add := func(uid int, k BKind, age int) {
			key := "mod:" + rt.units[uid].keyOr(uid) + "@" + modBuildingIDs[k]
			if added[key] {
				return
			}
			added[key] = true
			out = append(out, Line{Key: key, Bld: k, Tiers: [][]int{{uid}}, Ages: []int{age}})
		}
		produced := map[int]bool{}
		for _, b := range rt.blds {
			if b.civs != nil && !b.civs[c.Index] {
				continue
			}
			k := b.k
			for _, uid := range b.produces {
				produced[uid] = true
				if !c.unitSet[uid] {
					continue
				}
				age := 1
				if a, _, ok := ageOf(rt.rootOf(uid)); ok {
					age = a
				}
				if a, _, ok := ageOf(uid); ok {
					age = a
				}
				add(uid, k, age)
			}
		}
		ids := make([]int, 0, len(rt.units))
		for id := range rt.units {
			ids = append(ids, id)
		}
		sort.Ints(ids)
		for _, id := range ids {
			info := rt.units[id]
			if !info.added || produced[id] || !c.unitSet[id] {
				continue
			}
			if age, k, ok := ageOf(info.root); ok {
				add(id, k, age)
			} else if base := GD.Units[info.root]; base != nil {
				add(id, publicProductionBuilding(base), 2)
			}
		}
		if len(out) > 0 {
			rt.lines[c.Index] = out
		}
	}
}

func (info *modUnitInfo) keyOr(id int) string {
	if info != nil {
		return info.key
	}
	return strconv.Itoa(id)
}

func (rt *modRuntime) rootOf(id int) int {
	if info := rt.units[id]; info != nil {
		return info.root
	}
	return id
}

// modLines: production lines mods add for civilisation c (LinesFor appends them).
func modLines(c *CivData, lines []Line) []Line {
	if modRT == nil || len(modRT.lines) == 0 {
		return lines
	}
	for _, l := range modRT.lines[c.Index] {
		if l.Bld == BBombard && c.ancientArms() {
			continue
		}
		if c.HasUnit(l.Tiers[0][0]) {
			lines = append(lines, l)
		}
	}
	return lines
}

func isModLine(l Line) bool { return strings.HasPrefix(l.Key, "mod:") }

// ---- hooks used by the game rules ---------------------------------------------------------------

// modAddedUnit: the stock unit a new mod unit is based on (its 3D model and save fallback), or nil.
func modAddedUnit(u *UnitData) *UnitData {
	if modRT == nil || u == nil {
		return nil
	}
	if info := modRT.units[u.ID]; info != nil && info.added {
		return GD.Units[info.root]
	}
	return nil
}

// unitPop: population a unit takes (1 unless a mod says otherwise)
func unitPop(u *UnitData) int {
	if modRT != nil && u != nil {
		if info := modRT.units[u.ID]; info != nil && info.hasPop {
			return info.pop
		}
	}
	return 1
}

// modCarrier: the unit has (by a mod) an ability whose stock carriers include one of ids (combat57.go unitID57).
func modCarrier(u *UnitData, ids []int) bool {
	if modRT == nil || u == nil {
		return false
	}
	info := modRT.units[u.ID]
	if info == nil {
		return false
	}
	for rule := range info.abil {
		if s := stockAbilityByID(rule); s != nil {
			for _, id := range ids {
				if inInts(s.Carriers, id) {
					return true
				}
			}
		}
	}
	return false
}

// abilP: the numbers of an ability rule for this unit (stock numbers unless a mod retuned them).
func abilP(e *Ent, rule string) abilityParams {
	s := stockAbilityByID(rule)
	if modRT == nil || s == nil {
		if s == nil {
			return abilityParams{}
		}
		return s.P
	}
	if e != nil && e.U != nil {
		if info := modRT.units[e.U.ID]; info != nil {
			if id, ok := info.abil[rule]; ok {
				if d := modRT.abilities[id]; d != nil {
					return d.p
				}
			}
		}
	}
	if d := modRT.abilities[rule]; d != nil {
		return d.p
	}
	return s.P
}

// modUnitAbilities: names (and icons) of the abilities a mod gave or retuned for this unit, for the unit panel.
func modUnitAbilities(u *UnitData) (names []string, icons []string) {
	if modRT == nil || u == nil {
		return nil, nil
	}
	info := modRT.units[u.ID]
	if info == nil {
		return nil, nil
	}
	rules := make([]string, 0, len(info.abil))
	for r := range info.abil {
		rules = append(rules, r)
	}
	sort.Strings(rules)
	for _, r := range rules {
		id := info.abil[r]
		if d := modRT.abilities[id]; d != nil {
			names, icons = append(names, d.name), append(icons, d.icon)
		} else if s := stockAbilityByID(id); s != nil {
			names, icons = append(names, s.Name), append(icons, "")
		}
	}
	return names, icons
}

// modBData: the building data a mod gives civilisation c for kind k (nil: unchanged).
func modBData(c *CivData, k BKind, base *BuildingData) *BuildingData {
	if modRT == nil || len(modRT.blds) == 0 {
		return nil
	}
	b := modRT.bldFor(c, k)
	if b == nil {
		return nil
	}
	ci := -1
	if c != nil {
		ci = c.Index
	}
	key := modBldKey{ci, k}
	if d, ok := modRT.bldCache[key]; ok && d.ID == base.ID {
		return d
	}
	d := *base
	d.Attacks = append([][2]int(nil), base.Attacks...)
	d.Armors = append([][2]int(nil), base.Armors...)
	d.Name = b.name
	if b.desc != "" {
		d.Desc = b.desc
	}
	if st := b.stats; st != nil {
		if v, ok := modStat(st.HP, modBuildingRange, "hp"); ok {
			d.HP = v
		}
		if v, ok := modStat(st.Armor, modBuildingRange, "armor"); ok {
			classDelta(d.Armors, 4, v-d.MA)
			d.MA = v
		}
		if v, ok := modStat(st.PierceArmor, modBuildingRange, "pierceArmor"); ok {
			classDelta(d.Armors, 3, v-d.PA)
			d.PA = v
		}
		if v, ok := modStat(st.BuildTime, modBuildingRange, "buildTime"); ok {
			d.Time = math.Max(1, v)
		}
		if v, ok := modStat(st.Sight, modBuildingRange, "sight"); ok {
			d.LOS = v
		}
		if cst, ok := modCost(st.Cost); ok {
			d.Cost = cst
		}
	}
	modRT.bldCache[key] = &d
	return &d
}

func modBldPop(c *CivData, k BKind) (int, bool) {
	if modRT == nil || len(modRT.blds) == 0 {
		return 0, false
	}
	if b := modRT.bldFor(c, k); b != nil && b.stats != nil {
		if v, ok := modStat(b.stats.Population, modBuildingRange, "population"); ok {
			return int(math.Round(v)), true
		}
	}
	return 0, false
}

func modBldName(c *CivData, k BKind) string {
	if modRT == nil || len(modRT.blds) == 0 {
		return ""
	}
	if b := modRT.bldFor(c, k); b != nil {
		return b.name
	}
	return ""
}

func modCivDesc(c *CivData) (desc, emblem string) {
	if modRT == nil || c == nil {
		return "", ""
	}
	for cv, info := range modRT.civs {
		if cv == c || cv.Index == c.Index && civID(cv) == civID(c) {
			return info.desc, info.emblem
		}
	}
	return "", ""
}

// ---- text -------------------------------------------------------------------------------------

// modT: a mod's text for s in the current language (mod names and text tables).
func modT(s string) (string, bool) {
	if modRT != nil {
		if m := modRT.tr[curLang]; m != nil {
			if v, ok := m[s]; ok {
				return v, true
			}
			// "Name (W)": a mod name with a hotkey or note after it (command card tooltips)
			if i := strings.LastIndex(s, " ("); i > 0 && strings.HasSuffix(s, ")") {
				if v, ok := m[s[:i]]; ok {
					return v + s[i:], true
				}
			}
		}
	}
	return "", false
}

// modUIT: the game's own strings for the mod features (modUIText), used when the language tables lack them.
func modUIT(s string) (string, bool) {
	if curLang != "ko" {
		if m := modUIText[s]; m != nil {
			if v, ok := m[curLang]; ok {
				return v, true
			}
		}
	}
	return "", false
}

// modTOut: a text table entry keyed by the text as shown in the current language
func modTOut(s string) string {
	if modRT != nil {
		if m := modRT.tr[curLang]; m != nil {
			if v, ok := m[s]; ok {
				return v
			}
		}
	}
	return s
}

// The game's own strings for mods, in its seven languages (ko is the key).
var modUIText = map[string]map[string]string{
	"모드 적용 (%d)": {"en": "Modded (%d)", "es": "Con mods (%d)", "ja": "MOD適用 (%d)", "zh": "已启用模组 (%d)", "de": "Mit Mods (%d)", "fr": "Moddé (%d)"},
	"이 저장 파일을 만들 때 쓰던 모드가 꺼져 있어 기본 데이터로 불러왔습니다: %s": {
		"en": "This save was made with mods that are now switched off; it was loaded with the stock data: %s",
		"es": "Esta partida se guardó con mods que ahora están desactivados; se ha cargado con los datos originales: %s",
		"ja": "このセーブを作ったときのMODが現在無効なため、標準データで読み込みました: %s",
		"zh": "此存档创建时使用的模组现已停用，已按原始数据载入：%s",
		"de": "Dieser Spielstand wurde mit Mods erstellt, die jetzt ausgeschaltet sind; er wurde mit den Standarddaten geladen: %s",
		"fr": "Cette sauvegarde a été créée avec des mods désormais désactivés ; elle a été chargée avec les données d’origine : %s"},
	"모드를 불러오지 못했습니다: %s": {"en": "Mods that could not be loaded: %s", "es": "Mods que no se pudieron cargar: %s", "ja": "読み込めなかったMOD: %s",
		"zh": "无法载入的模组：%s", "de": "Mods, die nicht geladen werden konnten: %s", "fr": "Mods impossibles à charger : %s"},
	"능력: %s": {"en": "Abilities: %s", "es": "Habilidades: %s", "ja": "能力: %s", "zh": "技能：%s", "de": "Fähigkeiten: %s", "fr": "Capacités : %s"},
	"돌격":     {"en": "Charge", "es": "Carga", "ja": "突撃", "zh": "冲锋", "de": "Sturmangriff", "fr": "Charge"},
	"방패 태세":  {"en": "Shield stance", "es": "Postura de escudo", "ja": "盾の構え", "zh": "持盾姿态", "de": "Schildhaltung", "fr": "Posture du bouclier"},
	"독려":     {"en": "Rallying cry", "es": "Grito de ánimo", "ja": "鼓舞", "zh": "激励", "de": "Anfeuern", "fr": "Cri de ralliement"},
	"공포":     {"en": "Terror", "es": "Terror", "ja": "恐怖", "zh": "恐惧", "de": "Schrecken", "fr": "Terreur"},
	"갑옷 깨기":  {"en": "Armour break", "es": "Rompearmaduras", "ja": "鎧砕き", "zh": "破甲", "de": "Rüstungsbrecher", "fr": "Brise-armure"},
	"전투 박자":  {"en": "Battle rhythm", "es": "Ritmo de combate", "ja": "戦いの拍子", "zh": "战斗节奏", "de": "Kampfrhythmus", "fr": "Rythme de combat"},
}

// ---- saves ------------------------------------------------------------------------------------

// SaveMod: a mod that was active when the game was saved (id, version, name).
type SaveMod struct{ ID, Version, Name string }

// SaveModUnit: a unit a mod added; Base is the stock unit used when the mod is missing.
type SaveModUnit struct {
	ID   int
	Key  string
	Base int
}

// SaveModCiv: a faction a mod added; Base is the stock civilisation used when the mod is missing.
type SaveModCiv struct{ Key, Base string }

func saveModRecords() (mods []SaveMod, units []SaveModUnit, civs []SaveModCiv) {
	if modRT == nil {
		return nil, nil, nil
	}
	for _, m := range modRT.active {
		mods = append(mods, SaveMod{m.ID, m.Version, m.Name})
	}
	ids := make([]int, 0, len(modRT.units))
	for id := range modRT.units {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	for _, id := range ids {
		if info := modRT.units[id]; info.added {
			units = append(units, SaveModUnit{id, info.key, info.root})
		}
	}
	for c, info := range modRT.civs {
		if info.added {
			civs = append(civs, SaveModCiv{civID(c), modRootCiv(info.base)})
		}
	}
	sort.Slice(civs, func(i, j int) bool { return civs[i].Key < civs[j].Key })
	return
}

func modRootCiv(key string) string {
	if c := GD.CivByKey[key]; c != nil && modRT != nil {
		if info := modRT.civs[c]; info != nil && info.added {
			return modRootCiv(info.base)
		}
	}
	return key
}

// modLoadFix maps a save's mod units and factions onto what exists now: the same mod id if the mod is active,
// otherwise the stock unit or civilisation it was based on. Returns the mods that are missing.
func modLoadFix(sg *SaveGame) []SaveMod {
	var missing []SaveMod
	for _, m := range sg.Mods {
		found := false
		for _, a := range activeMods() {
			if a.ID == m.ID {
				found = true
			}
		}
		if !found {
			missing = append(missing, m)
		}
	}
	remap := map[int]int{}
	for _, mu := range sg.ModUnits {
		to := mu.Base
		if modRT != nil {
			if id, ok := modRT.unitKeys[mu.Key]; ok && modRT.units[id] != nil && modRT.units[id].added {
				to = id
			}
		}
		if GD.Units[to] == nil {
			to = mu.Base
		}
		if to != mu.ID {
			remap[mu.ID] = to
		}
	}
	// any other unit number the game does not know (a save from another mod set) falls back to nothing
	fix := func(id int) int {
		if to, ok := remap[id]; ok {
			return to
		}
		return id
	}
	if len(remap) > 0 {
		for i := range sg.Ents {
			se := &sg.Ents[i]
			se.UID = fix(se.UID)
			for j := range se.E.BQueue {
				se.E.BQueue[j].Unit = fix(se.E.BQueue[j].Unit)
			}
		}
		for i := range sg.Players {
			if hm := sg.Players[i].HeroMade; hm != nil {
				out := map[int]bool{}
				for id, v := range hm {
					out[fix(id)] = v
				}
				sg.Players[i].HeroMade = out
			}
		}
		if sg.Tac != nil {
			for _, sq := range sg.Tac.Squads {
				if sq != nil {
					sq.UID = fix(sq.UID)
				}
			}
		}
	}
	civ := func(k *string) {
		if GD.CivByKey[*k] != nil {
			return
		}
		for _, mc := range sg.ModCivs {
			if mc.Key == *k {
				*k = mc.Base
				return
			}
		}
	}
	for i := range sg.Players {
		civ(&sg.Players[i].CivKey)
	}
	for i := range sg.S.Players {
		civ(&sg.S.Players[i].CivKey)
	}
	return missing
}

func modMissingText(missing []SaveMod) string {
	parts := make([]string, len(missing))
	for i, m := range missing {
		parts[i] = m.Name + " " + m.Version
	}
	return Tf("이 저장 파일을 만들 때 쓰던 모드가 꺼져 있어 기본 데이터로 불러왔습니다: %s", strings.Join(parts, ", "))
}
