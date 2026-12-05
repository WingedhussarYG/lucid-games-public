package main

// User mods: desktop launcher only (docs/MODDING.md, "lucid-mod" schema 1, section 6 "colliding-worlds").
//
// The launcher checks every mod (launcher-desktop/app/mods.cjs) and hands the enabled ones to the game as a read-only
// manifest that its local server answers at /api/mods, with the mods' images under /__lucid_mods/<id>/assets/.
// game/index.html reads both only when it runs inside the desktop launcher (the website never has them) and gives
// them to Go as window.collidingMods (the manifest text) and window.collidingModImages (decoded RGBA pixels).
//
// Mods are data only. The game checks the manifest again here: unknown fields or sections reject that mod, numbers are
// clamped to the ranges the launcher allows, and ids that do not resolve are ignored. Nothing in a mod is executed.
//
// Mapping onto Colliding Worlds:
//   factions  → the faction's CivData (stock key, e.g. "sf_empire"; a new id copies its basedOn faction with its rules)
//   units     → UnitData of a faction unit (stock key from mod-template.json; a new id copies its basedOn unit, behaves
//               like it and uses its 3D model unless the mod gives a sprite sheet)
//   buildings → BuildingData per BKind (stock building names below); a new id is the basedOn building as the
//               factions that list it (or its faction) build it
//   abilities → the unit abilities of the faction rosters (SFAbility, stock ability keys in mod-template.json); a mod
//               only retunes their numbers or gives them to other units, it never adds a new rule
//   text      → the language tables (m035_i18n.go): key = Korean source text or the text shown in that language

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

// locale tags of the format → CW UI languages (en-GB wins over en-US for "en")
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

// buildings: one name per BKind (mod-template.json lists them with their public names; each faction calls them
// by its own names in the game)
var modBuildingIDs = [NumBKinds]string{
	BTownCenter: "town-center", BHouse: "house", BLumber: "lumber-camp", BMining: "mining-camp", BMill: "mill", BFarm: "farm", BDock: "dock",
	BBarracks: "barracks", BArchery: "archery-range", BStable: "stable", BBlacksmith: "blacksmith", BMarket: "market", BMonastery: "monastery",
	BUniversity: "university", BSiege: "siege-workshop", BCastle: "castle", BTower: "tower", BWonder: "wonder", BPalisade: "palisade",
	BPalGate: "palisade-gate", BWall: "wall", BGate: "gate", BBombard: "bombard-tower", BFishTrap: "fish-trap", BPasture: "pasture",
	BFeitoria: "trading-post", BCaravanserai: "caravanserai", BKrepost: "frontier-fort", BAirbase: "airbase", BNursery: "animal-farm",
	BDefInf: "anti-infantry-turret", BDefVeh: "anti-vehicle-turret", BDefAir: "anti-air-turret", BSpecA: "special-factory",
	BSpecB: "ancient-works", BTech: "tech-lab", BShieldGen: "shield-generator", BPowerGen: "power-plant", BRANuclear: "reactor",
	BRAVacuum: "vacuum-device",
}

func modBuildingKind(id string) (BKind, bool) {
	for k, n := range modBuildingIDs {
		if n == id {
			return BKind(k), true
		}
	}
	return -1, false
}

// abilities: the stock abilities of the faction rosters (SFAbility, m254 and the files that fill it). Their mod id is
// the ability key, lower case; a key that is not a valid record id gets "ability-<hash>". A mod changes only the
// numbers below, never the rule (Kind and the key-specific code).
type abilityParams struct{ Cooldown, Range, Damage, Radius, Duration, Cost float64 }

func abParamsOf(a *SFAbility) abilityParams {
	return abilityParams{Cooldown: a.Cool, Range: a.Range, Damage: a.Dmg, Radius: a.Radius, Duration: a.Dur, Cost: a.Energy}
}

func (p abilityParams) set(a *SFAbility) {
	a.Cool, a.Range, a.Dmg, a.Radius, a.Dur, a.Energy = p.Cooldown, p.Range, p.Damage, p.Radius, p.Duration, p.Cost
}

type stockAbility struct {
	ID       string
	A        *SFAbility // first ability with this key (its numbers are the stock numbers)
	Carriers []int      // stock units that have it
}

var stockAbilityCache struct {
	list []*stockAbility
	byID map[string]*stockAbility
}

func stockAbilityID(key string) string {
	if k := strings.ToLower(key); modRecordRe.MatchString(k) && k == key {
		return k
	}
	return fmt.Sprintf("ability-%08x", uint32(sfKeyHash("cw/mod-ability/", key)))
}

// stockAbilities: every ability key of the stock rosters (built once, before any mod changes the lists).
func stockAbilities() []*stockAbility {
	if stockAbilityCache.byID != nil {
		return stockAbilityCache.list
	}
	byKey := map[string]*stockAbility{}
	ids := make([]int, 0, len(abByUID))
	for id := range abByUID {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	for _, id := range ids {
		if id >= modUnitFirstID && id < modUnitFirstID+10000 {
			continue
		}
		for _, a := range abByUID[id] {
			if a == nil || a.Key == "" {
				continue
			}
			s := byKey[a.Key]
			if s == nil {
				s = &stockAbility{ID: stockAbilityID(a.Key), A: a}
				byKey[a.Key] = s
				stockAbilityCache.list = append(stockAbilityCache.list, s)
			}
			if !inInts(s.Carriers, id) {
				s.Carriers = append(s.Carriers, id)
			}
		}
	}
	sort.Slice(stockAbilityCache.list, func(i, j int) bool { return stockAbilityCache.list[i].ID < stockAbilityCache.list[j].ID })
	stockAbilityCache.byID = map[string]*stockAbility{}
	for _, s := range stockAbilityCache.list {
		stockAbilityCache.byID[s.ID] = s
	}
	return stockAbilityCache.list
}

func stockAbilityByID(id string) *stockAbility {
	stockAbilities()
	return stockAbilityCache.byID[id]
}

// stockFactionCivs: the factions a mod refers to (the playable ones of sfCivs, without the factions mods added)
func stockFactionCivs() []*CivData {
	var out []*CivData
	for _, fr := range sfFranchise {
		for _, f := range sfDefs {
			if f.Franchise == fr.Key && f.civ != nil {
				out = append(out, f.civ)
			}
		}
	}
	return out
}

// stockUnitKeys: the id a mod uses for a stock faction unit: its roster key ("obg_trooper"). The number alone is
// accepted too. Units outside the faction rosters are not moddable.
func stockUnitKeys() map[string]int {
	out := map[string]int{}
	for id, su := range sfUnitByID {
		if su == nil || id >= modUnitFirstID && id < modUnitFirstID+10000 || su.ID != id || !modRecordRe.MatchString(su.Key) || GD == nil || GD.Units[id] == nil {
			continue
		}
		if old, ok := out[su.Key]; !ok || id < old {
			out[su.Key] = id
		}
	}
	return out
}

// ---- runtime state ----------------------------------------------------------------------------

type modRecord struct {
	ID, Version, Name string
}

type modUnitInfo struct {
	key      string                // mod id of the unit
	added    bool                  // a new unit (false: a stock unit changed by a mod)
	root     int                   // stock unit it falls back to (its own id for a stock unit)
	abil     map[string]*SFAbility // ability key (the rule) → the ability the unit has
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
	civs     map[int]bool // nil: every faction
	mod      string
}

// modAbilityDef: an ability of a mod: a stock ability retuned (id = stock id) or a copy of one with other numbers.
// a is the ability units get (same key as the stock one, so the same rule applies).
type modAbilityDef struct {
	id, key, name, icon string
	a                   *SFAbility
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
	abilities map[string]*modAbilityDef // mod ability id → definition (stock ids included when retuned)
	abIcons   map[*SFAbility]string     // ability → mod icon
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
	modTextChanged()
}

// modTextChanged forgets translated text (mod names and tables change what tr returns)
func modTextChanged() {
	trMu.Lock()
	trCache = map[string]string{}
	trMu.Unlock()
}

func (rt *modRuntime) saveUnit(u *UnitData) {
	cp := *u
	cp.Attacks = append([][2]int(nil), u.Attacks...)
	cp.Armors = append([][2]int(nil), u.Armors...)
	rt.undo = append(rt.undo, func() { *u = cp })
}

// setAbilities replaces the ability list of a unit number (abByUID; the list itself is shared with the roster)
func (rt *modRuntime) setAbilities(id int, list []*SFAbility) {
	old, had := abByUID[id]
	if len(list) == 0 {
		delete(abByUID, id)
	} else {
		abByUID[id] = list
	}
	rt.undo = append(rt.undo, func() {
		if had {
			abByUID[id] = old
		} else {
			delete(abByUID, id)
		}
	})
}

// applyMods checks the launcher's manifest and merges the mods into GD. images: decoded mod images by URL.
// Returns the runtime (also kept in modRT); nil when no mod could be used.
func applyMods(raw []byte, images map[string]*modImage) *modRuntime {
	resetMods()
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	var m modManifest
	if err := json.Unmarshal(raw, &m); err != nil || m.Schema != 1 || m.Game != "colliding-worlds" || len(m.Mods) > 64 {
		log.Printf("mods: manifest refused")
		return nil
	}
	stockAbilities() // before any mod changes the ability lists
	rt := &modRuntime{units: map[int]*modUnitInfo{}, civs: map[*CivData]*modCivInfo{}, abilities: map[string]*modAbilityDef{}, abIcons: map[*SFAbility]string{},
		bldCache: map[modBldKey]*BuildingData{}, lines: map[int][]Line{}, tr: map[string]map[string]string{},
		images: map[string]*modImage{}, nextUnit: modUnitFirstID, civsLen: len(GD.Civs)}
	modRT = rt
	rt.unitKeys = stockUnitKeys()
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
	modTextChanged()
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
		if len(list) > 200 {
			return fmt.Errorf("list too long")
		}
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
	if len(e.Content.Factions) > 200 || len(e.Content.Units) > 2000 || len(e.Content.Buildings) > 2000 || len(e.Content.Abilities) > 2000 {
		return e, fmt.Errorf("too many records")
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
			if len(u.Stats.Cost) > 8 {
				return e, fmt.Errorf("bad cost")
			}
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
		if b.Stats != nil {
			if len(b.Stats.Cost) > 8 {
				return e, fmt.Errorf("bad cost")
			}
			for r := range b.Stats.Cost {
				if !modResRe.MatchString(r) {
					return e, fmt.Errorf("bad cost")
				}
			}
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

// civByRef: a faction by its key ("sf_empire"), its short key ("empire") or the id of a faction a mod added
func (rt *modRuntime) civByRef(id string) *CivData {
	if id == "" {
		return nil
	}
	if c := GD.CivByKey[id]; c != nil && c.SF != nil {
		return c
	}
	if f := sfByKey[id]; f != nil && f.civ != nil {
		return f.civ
	}
	return nil
}

func (rt *modRuntime) unitByRef(id string) int {
	if n, ok := rt.unitKeys[id]; ok {
		return n
	}
	if n, err := strconv.Atoi(id); err == nil && sfUnitByID[n] != nil && GD.Units[n] != nil && (rt.units[n] == nil || !rt.units[n].added) {
		return n
	}
	return 0
}

// abilityByRef: a mod ability of this or an earlier mod, or a stock ability
func (rt *modRuntime) abilityByRef(id string) *SFAbility {
	if d := rt.abilities[id]; d != nil {
		return d.a
	}
	if s := stockAbilityByID(id); s != nil {
		return s.A
	}
	return nil
}

// retune changes the numbers of every copy of the stock ability with this key (they are shared by the rosters)
func (rt *modRuntime) retune(key string, p abilityParams) {
	seen := map[*SFAbility]bool{}
	for _, list := range abByUID {
		for _, a := range list {
			if a == nil || a.Key != key || seen[a] {
				continue
			}
			seen[a] = true
			old := abParamsOf(a)
			a := a
			rt.undo = append(rt.undo, func() { old.set(a) })
			p.set(a)
		}
	}
}

func modParams(base abilityParams, q *modAbilityParams) abilityParams {
	p := base
	if q == nil {
		return p
	}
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
	return p
}

func (rt *modRuntime) apply(e modEntry, assets map[string]bool) {
	// abilities first: units refer to them
	for _, ma := range e.Content.Abilities {
		if s := stockAbilityByID(ma.ID); s != nil {
			// a stock ability: new numbers (and name) for every unit that has it
			cur := s.A
			if d := rt.abilities[ma.ID]; d != nil {
				cur = d.a
			}
			rt.retune(s.A.Key, modParams(abParamsOf(cur), ma.Params))
			rt.renameAbility(s.A.Key, ma.Name)
			d := &modAbilityDef{id: ma.ID, key: s.A.Key, name: ma.Name, icon: rt.asset(assets, ma.Icon), a: s.A}
			rt.abilities[ma.ID] = d
			if d.icon != "" {
				rt.iconAll(s.A.Key, d.icon)
			}
			rt.names(ma.Name, ma.Names)
			continue
		}
		base := rt.abilityByRef(ma.BasedOn)
		if base == nil || ma.BasedOn == "" {
			log.Printf("mods: %s: ability %s has no basedOn ability", e.ID, ma.ID)
			continue
		}
		cp := *base
		modParams(abParamsOf(base), ma.Params).set(&cp)
		cp.Name = ma.Name
		if ma.Description != "" {
			cp.Desc = ma.Description
		}
		d := &modAbilityDef{id: ma.ID, key: base.Key, name: ma.Name, icon: rt.asset(assets, ma.Icon), a: &cp}
		rt.abilities[ma.ID] = d
		if d.icon != "" {
			rt.abIcons[&cp] = d.icon
		}
		rt.names(ma.Name, ma.Names)
	}
	// factions: rename stock factions, or add one as a copy of its basedOn
	newFactions := map[*CivData]modFaction{}
	for _, f := range e.Content.Factions {
		c := rt.civByRef(f.ID)
		if c == nil {
			base := rt.civByRef(f.BasedOn)
			if base == nil || GD.CivByKey[f.ID] != nil {
				log.Printf("mods: %s: faction %s has no basedOn faction", e.ID, f.ID)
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

// renameAbility gives every copy of a stock ability the mod's name
func (rt *modRuntime) renameAbility(key, name string) {
	seen := map[*SFAbility]bool{}
	for _, list := range abByUID {
		for _, a := range list {
			if a == nil || a.Key != key || seen[a] {
				continue
			}
			seen[a] = true
			a, old := a, a.Name
			rt.undo = append(rt.undo, func() { a.Name = old })
			a.Name = name
		}
	}
}

func (rt *modRuntime) iconAll(key, icon string) {
	for _, list := range abByUID {
		for _, a := range list {
			if a != nil && a.Key == key {
				rt.abIcons[a] = icon
			}
		}
	}
}

func civID(c *CivData) string {
	if c.ModKey != "" {
		return c.ModKey
	}
	return c.Key
}

// cloneCiv: a new faction. It keeps the basedOn faction's Key and SF definition, so every rule written for that
// faction (bonuses, look, roster, technology) applies; ModKey is its own id in setups and saves.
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

// modAddedCivs: the factions mods added, in the order of the mods (sfCivs lists them after the stock ones)
func modAddedCivs() []*CivData {
	if modRT == nil || modRT.civsLen == 0 || len(GD.Civs) <= modRT.civsLen {
		return nil
	}
	var out []*CivData
	for _, c := range GD.Civs[modRT.civsLen:] {
		if c.ModKey != "" && c.SF != nil && c.SF.civ != nil {
			out = append(out, c)
		}
	}
	return out
}

func (rt *modRuntime) giveUnit(c *CivData, id int) {
	if c.unitSet[id] {
		return
	}
	c.unitSet[id] = true
	c.Units = append(c.Units, id)
	units := c.Units[:len(c.Units)-1]
	rt.undo = append(rt.undo, func() { delete(c.unitSet, id); c.Units = units })
}

// cloneUnit: a new unit number with a copy of the basedOn unit (its data, roster entry and the per-unit tables of
// the rules), so it behaves like that unit
func (rt *modRuntime) cloneUnit(baseID, id int) *UnitData {
	base := GD.Units[baseID]
	cp := *base
	cp.ID = id
	cp.Attacks = append([][2]int(nil), base.Attacks...)
	cp.Armors = append([][2]int(nil), base.Armors...)
	u := &cp
	GD.Units[id] = u
	if bs := sfUnitByID[baseID]; bs != nil {
		su := *bs
		su.ID, su.U = id, u
		sfUnitByID[id] = &su
	}
	if l, ok := abByUID[baseID]; ok {
		abByUID[id] = append([]*SFAbility(nil), l...)
	}
	mass, hasMass := g9MassiveUID[baseID]
	bur, hasBur := g9BurUID[baseID]
	rad, hasRad := g9RadByUID[baseID]
	if hasMass {
		g9MassiveUID[id] = mass
	}
	if hasBur {
		g9BurUID[id] = bur
	}
	if hasRad {
		g9RadByUID[id] = rad
	}
	rt.undo = append(rt.undo, func() {
		delete(GD.Units, id)
		delete(sfUnitByID, id)
		delete(abByUID, id)
		delete(g9MassiveUID, id)
		delete(g9BurUID, id)
		delete(g9RadByUID, id)
	})
	return u
}

func (rt *modRuntime) applyUnit(e modEntry, mu modUnit, assets map[string]bool, listed bool) {
	id := rt.unitByRef(mu.ID)
	var u *UnitData
	info := rt.units[id]
	if id != 0 {
		u = GD.Units[id]
		if info == nil {
			rt.saveUnit(u)
			info = &modUnitInfo{key: mu.ID, root: id, abil: map[string]*SFAbility{}}
			rt.units[id] = info
		}
	} else {
		baseID := rt.unitByRef(mu.BasedOn)
		if baseID == 0 || rt.nextUnit >= modUnitFirstID+10000 {
			log.Printf("mods: %s: unit %s has no basedOn unit", e.ID, mu.ID)
			return
		}
		id = rt.nextUnit
		rt.nextUnit++
		u = rt.cloneUnit(baseID, id)
		root := baseID
		if bi := rt.units[baseID]; bi != nil {
			root = bi.root
		}
		info = &modUnitInfo{key: mu.ID, added: true, root: root, abil: map[string]*SFAbility{}}
		if bi := rt.units[baseID]; bi != nil {
			info.sprite, info.portrait, info.pop, info.hasPop = bi.sprite, bi.portrait, bi.pop, bi.hasPop
		}
		rt.units[id] = info
		rt.unitKeys[mu.ID] = id
		// who can train it: its faction, factions that list it (applied later), or else every faction with its base
		if mu.Faction == "" && !listed {
			for _, c := range GD.Civs {
				if c.SF != nil && c.unitSet[baseID] {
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
		// a new unit: these replace what it inherited; a stock unit: these are added (one ability per rule)
		var list []*SFAbility
		if !info.added {
			list = append(list, abByUID[id]...)
		}
		for _, ref := range *mu.Abilities {
			a := rt.abilityByRef(ref)
			if a == nil {
				continue
			}
			replaced := false
			for i, x := range list {
				if x.Key == a.Key {
					list[i], replaced = a, true
				}
			}
			if !replaced {
				list = append(list, a)
			}
			info.abil[a.Key] = a
		}
		rt.setAbilities(id, list)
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

// modCost: a mod's cost is the whole cost. The four resources of this game are food, wood, gold and stone in the
// format (each faction shows them under its own names); other resources are not used.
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

// classDelta adds d to the [class, value] entry (stats keep the main attack/armour classes in step)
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
		case hasClass(u.Attacks, clsMelee) && u.Rng < 1:
			classDelta(u.Attacks, clsMelee, d)
		case hasClass(u.Attacks, clsPierce):
			classDelta(u.Attacks, clsPierce, d)
		case hasClass(u.Attacks, clsMelee):
			classDelta(u.Attacks, clsMelee, d)
		case v > 0:
			// a unit without an attack class (support units): give it the class of its range
			cl := clsPierce
			if u.Rng < 1 {
				cl = clsMelee
			}
			u.Attacks = append(u.Attacks, [2]int{cl, int(math.Round(v))})
		}
	}
	if v, ok := modStat(st.Armor, modUnitRange, "armor"); ok {
		classDelta(u.Armors, clsMelee, v-u.MA)
		u.MA = v
	}
	if v, ok := modStat(st.PierceArmor, modUnitRange, "pierceArmor"); ok {
		classDelta(u.Armors, clsPierce, v-u.PA)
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

// bldFor: the mod building (if any) that faction c builds as kind k. Per-faction ones win over the ones for every
// faction; among them the last mod wins.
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

// buildLines: the production lines mods add, per faction (new units and building "produces" lists).
func (rt *modRuntime) buildLines() {
	rt.lines = map[int][]Line{}
	for _, c := range GD.Civs {
		if c.SF == nil {
			continue
		}
		stock := LinesFor(c) // before mod lines exist for c
		lineOf := func(uid int) (Line, int, bool) {
			for _, l := range stock {
				for i, t := range l.Tiers {
					if t[0] == uid {
						return l, i, true
					}
				}
			}
			return Line{}, 0, false
		}
		var out []Line
		added := map[string]bool{}
		add := func(uid int, k BKind, age int, hero bool) {
			key := "mod:" + rt.units[uid].keyOr(uid) + "@" + modBuildingIDs[k]
			if added[key] {
				return
			}
			added[key] = true
			out = append(out, Line{Key: key, Bld: k, Tiers: [][]int{{uid}}, Ages: []int{age}, Hero: hero})
		}
		produced := map[int]bool{}
		for _, b := range rt.blds {
			if b.civs != nil && !b.civs[c.Index] {
				continue
			}
			for _, uid := range b.produces {
				produced[uid] = true
				if !c.unitSet[uid] {
					continue
				}
				age, hero := 0, false
				if l, i, ok := lineOf(rt.rootOf(uid)); ok {
					age, hero = l.Ages[i], l.Hero
				}
				if l, i, ok := lineOf(uid); ok {
					age, hero = l.Ages[i], l.Hero
				}
				add(uid, b.k, age, hero)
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
			if l, i, ok := lineOf(info.root); ok {
				add(id, l.Bld, l.Ages[i], l.Hero)
			} else if su := sfUnitByID[info.root]; su != nil && su.Bld >= 0 && su.Bld < NumBKinds {
				add(id, su.Bld, su.Age, su.Hero || su.Role == RHero)
			} else {
				add(id, BBarracks, 1, false)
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

// modLines: production lines mods add for faction c (LinesFor appends them to a copy of the roster's lines).
func modLines(c *CivData, lines []Line) []Line {
	if modRT == nil || len(modRT.lines) == 0 || c == nil {
		return lines
	}
	extra := modRT.lines[c.Index]
	if len(extra) == 0 {
		return lines
	}
	out := append(make([]Line, 0, len(lines)+len(extra)), lines...)
	for _, l := range extra {
		if c.HasUnit(l.Tiers[0][0]) {
			out = append(out, l)
		}
	}
	return out
}

func isModLine(l Line) bool { return strings.HasPrefix(l.Key, "mod:") }

// modLineAt: a mod gave faction c a production line for unit uid at building kind k (CmdTrain: a mod unit based on
// a fortress unit is trained where the mod puts it)
func modLineAt(c *CivData, k BKind, uid int) bool {
	if modRT == nil || c == nil {
		return false
	}
	for _, l := range modRT.lines[c.Index] {
		if l.Bld == k && l.Tiers[0][0] == uid {
			return true
		}
	}
	return false
}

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

// modUnitAbilities: names (and icons) of the abilities a mod gave or retuned for this unit, for the unit panel.
func modUnitAbilities(u *UnitData) (names []string, icons []string) {
	if modRT == nil || u == nil {
		return nil, nil
	}
	info := modRT.units[u.ID]
	if info == nil || len(info.abil) == 0 {
		return nil, nil
	}
	keys := make([]string, 0, len(info.abil))
	for k := range info.abil {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		a := info.abil[k]
		names, icons = append(names, a.Name), append(icons, modRT.abIcons[a])
	}
	return names, icons
}

// modAbilityIcon: the icon a mod gives this ability ("" none)
func modAbilityIcon(a *SFAbility) string {
	if modRT == nil || a == nil {
		return ""
	}
	return modRT.abIcons[a]
}

// modBData: the building data a mod gives faction c for kind k (nil: unchanged).
func modBData(c *CivData, k BKind, base *BuildingData) *BuildingData {
	if modRT == nil || len(modRT.blds) == 0 || base == nil {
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
			classDelta(d.Armors, clsMelee, v-d.MA)
			d.MA = v
		}
		if v, ok := modStat(st.PierceArmor, modBuildingRange, "pierceArmor"); ok {
			classDelta(d.Armors, clsPierce, v-d.PA)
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
	if info := modRT.civs[c]; info != nil {
		return info.desc, info.emblem
	}
	return "", ""
}

// ---- text -------------------------------------------------------------------------------------

// modT: a mod's text for s in the current language (mod names and text tables).
func modT(s string) (string, bool) {
	if modRT == nil || len(modRT.tr) == 0 {
		return "", false
	}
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

// modUIText: the game's own strings for mods in its six other languages (ko is the key; {0} is the first value).
// setLang adds them to the language table where it lacks them.
var modUIText = map[string]map[string]string{
	"모드 적용 (%d)": {"en": "Modded ({0})", "es": "Con mods ({0})", "ja": "MOD適用 ({0})", "zh": "已启用模组 ({0})", "de": "Mit Mods ({0})", "fr": "Moddé ({0})"},
	"이 저장 파일을 만들 때 쓰던 모드가 꺼져 있어 기본 데이터로 불러왔습니다: %s": {
		"en": "This save was made with mods that are now switched off; it was loaded with the stock data: {0}",
		"es": "Esta partida se guardó con mods que ahora están desactivados; se ha cargado con los datos originales: {0}",
		"ja": "このセーブを作ったときのMODが現在無効なため、標準データで読み込みました: {0}",
		"zh": "此存档创建时使用的模组现已停用，已按原始数据载入：{0}",
		"de": "Dieser Spielstand wurde mit Mods erstellt, die jetzt ausgeschaltet sind; er wurde mit den Standarddaten geladen: {0}",
		"fr": "Cette sauvegarde a été créée avec des mods désormais désactivés ; elle a été chargée avec les données d’origine : {0}"},
	"모드를 불러오지 못했습니다: %s": {"en": "Mods that could not be loaded: {0}", "es": "Mods que no se pudieron cargar: {0}", "ja": "読み込めなかったMOD: {0}",
		"zh": "无法载入的模组：{0}", "de": "Mods, die nicht geladen werden konnten: {0}", "fr": "Mods impossibles à charger : {0}"},
	"능력: %s": {"en": "Abilities: {0}", "es": "Habilidades: {0}", "ja": "能力: {0}", "zh": "技能：{0}", "de": "Fähigkeiten: {0}", "fr": "Capacités : {0}"},
}

// modLangAdd puts the mod strings into a language table (setLang) where the table lacks them
func modLangAdd(code string, d map[string]string) {
	for ko, tr := range modUIText {
		if v, ok := tr[code]; ok {
			if _, has := d[ko]; !has {
				d[ko] = v
			}
		}
	}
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

// SaveModCiv: a faction a mod added; Base is the stock faction used when the mod is missing.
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

// modSaveKeys: keys in a save that belong to mods (the factions they added). The public rename pass (m728) leaves
// them, and the "mod:" production lines, alone: a mod id is never an old key.
func modSaveKeys(sg *SaveGame) map[string]bool {
	if len(sg.ModCivs) == 0 {
		return nil
	}
	out := map[string]bool{}
	for _, mc := range sg.ModCivs {
		out[mc.Key] = true
	}
	return out
}

func modKeyProtected(keys map[string]bool, k string) bool {
	return strings.HasPrefix(k, "mod:") || keys[k]
}

// modLoadFix maps a save's mod units and factions onto what exists now: the same mod id if the mod is active,
// otherwise the stock unit or faction it was based on. Returns the mods that are missing. Saves without mods are
// not changed.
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
	fix := func(id int) int {
		if to, ok := remap[id]; ok {
			return to
		}
		return id
	}
	if len(remap) > 0 {
		for i := range sg.Kuli {
			se := &sg.Kuli[i]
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
	return fmt.Sprintf("이 저장 파일을 만들 때 쓰던 모드가 꺼져 있어 기본 데이터로 불러왔습니다: %s", strings.Join(parts, ", "))
}
