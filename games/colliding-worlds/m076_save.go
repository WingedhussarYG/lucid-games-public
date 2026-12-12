package main

import (
	"bytes"
	"compress/gzip"
	"encoding/gob"
	"errors"
	"fmt"
	"math/rand"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const saveVersion = 1

type SaveMeta struct {
	Ver      int
	Saved    time.Time
	Mode     string
	MapType  string
	Civ      string
	Players  []string
	GameTime float64
	Campaign string
}

type SavePlayer struct {
	Name                              string
	CivKey                            string
	ColorIdx, Team                    int
	Human, IsAI                       bool
	AIDiff                            int
	AIPassive                         float64
	Res                               [4]float64
	Age, PopMax                       int
	Techs                             map[int]bool
	Tier                              map[string]int
	HeroMade                          map[int]bool
	Defeated                          bool
	Explored                          []bool
	Kills, Lost                       int
	Gathered                          [4]float64
	TradeGold                         float64
	NoFarmRe, NoTrapRe                bool
	ChurchRelic                       bool
	WonderT, RelicT, HillT            float64
	Diplomacy                         []int
	Price                             [4]float64
	RevealAll, NoFog, Instant, Invinc bool
	Trained, Built, BldLost, Razed    int
	TechCount                         int
	KillValue, TechValue              float64
	AgeT                              [4]float64
	Hist                              []Snap
}

type SaveEnt struct {
	E   Ent
	UID int
}

type SaveGame struct {
	TreeStumps             []V21TreeStump
	V17Other               V17OtherWorld
	AbilityFields          []*abField
	AbilityReveals         []abReveal
	S                      Settings
	HasCamp                bool
	CI, MI                 int
	ObjDone                []bool
	ObjHidden              []bool
	ObjT                   []float64
	Fired                  map[int]int
	FacAt                  []fpt
	Said                   map[string]bool
	W, H                   int
	MapT                   []Terrain
	MapRelief              []uint8
	MapOcc                 []int32
	MapIce                 []bool // 얼어붙은 바다(없으면 nil; 예전 저장도 nil = 모두 열린 바다)
	MapKind                string
	Kuli                   []SaveEnt
	Players                []SavePlayer
	Time                   float64
	NextID, Human          int
	Over                   bool
	Winner                 int
	WinText                string
	HillID, HillOwner      int
	Relics                 int
	Megas                  []megaObj
	Storm                  float64
	Msgs                   []Msg
	Flags                  map[string]bool
	AlertT, AlertX, AlertY float64
	Tac                    *TacState // 전술 전투 상태(기존 모드에서는 nil 이라 저장되지 않는다)
	// 사용자 모드(m734_mods.go): 켜져 있던 모드와 모드가 더한 유닛·진영의 바탕. 모드 없이 만든 저장에는 없다
	Mods     []SaveMod
	ModUnits []SaveModUnit
	ModCivs  []SaveModCiv
}

func SaveGameTo(g *Game) (string, error) {
	sg := SaveGame{TreeStumps: g.TreeStumps, V17Other: g.V17Other, S: g.S, W: g.Map.W, H: g.Map.H, MapT: g.Map.T, MapRelief: g.Map.Relief, MapOcc: g.Map.Occ, MapIce: g.Map.Ice, MapKind: g.Map.Kind,
		Time: g.Time, NextID: g.nextID, Human: g.Human, Over: g.Over, Winner: g.Winner, WinText: g.WinText,
		HillOwner: g.HillOwner, Relics: g.relics, Megas: g.megas, Storm: g.storm, Msgs: g.Msgs, Flags: g.Flags,
		AlertT: g.alertT, AlertX: g.AlertX, AlertY: g.AlertY}
	sg.AbilityFields, sg.AbilityReveals = g.ab.fields, g.ab.reveals
	sg.Tac = g.Tac
	sg.Mods, sg.ModUnits, sg.ModCivs = saveModRecords()
	sg.S.Campaign = nil
	if m := g.S.Campaign; m != nil {
		sg.HasCamp, sg.CI, sg.MI, sg.Said = true, m.CI, m.MI, m.said
		for _, o := range m.Obj {
			sg.ObjDone = append(sg.ObjDone, o.Done)
			sg.ObjHidden = append(sg.ObjHidden, o.Hidden)
		}
		sg.ObjT, sg.Fired, sg.FacAt = m.objT, m.fired, m.facAt
	}
	if g.Hill != nil {
		sg.HillID = g.Hill.ID
	}
	for _, e := range g.Kuli {
		if e.Dead {
			continue
		}
		se := SaveEnt{E: *e}
		if e.U != nil {
			se.UID = e.U.ID
		}
		se.E.U, se.E.St = nil, nil
		sg.Kuli = append(sg.Kuli, se)
	}
	for _, p := range g.P {
		sp := SavePlayer{Name: p.Name, CivKey: civID(p.Civ), ColorIdx: p.ColorIdx, Team: p.Team, Human: p.Human, IsAI: p.AI != nil,
			Res: p.Res, Age: p.Age, PopMax: p.PopMax, Techs: p.Techs, Tier: p.Tier, HeroMade: p.HeroMade, Defeated: p.Defeated,
			Explored: p.Explored, Kills: p.Kills, Lost: p.Lost, Gathered: p.Gathered, TradeGold: p.TradeGold, NoFarmRe: p.NoFarmRe, NoTrapRe: p.NoTrapRe, ChurchRelic: p.ChurchRelic, WonderT: p.WonderT, RelicT: p.RelicT, HillT: p.HillT,
			Diplomacy: p.Diplomacy, Price: p.Price, RevealAll: p.RevealAll, NoFog: p.NoFog, Instant: p.Eco.Instant, Invinc: p.Eco.Invincible,
			Trained: p.Trained, Built: p.Built, BldLost: p.BldLost, Razed: p.Razed, TechCount: p.TechCount,
			KillValue: p.KillValue, TechValue: p.TechValue, AgeT: p.AgeT, Hist: p.Hist}
		if p.AI != nil {
			sp.AIDiff, sp.AIPassive = p.AI.Diff, p.AI.Passive
		}
		sg.Players = append(sg.Players, sp)
	}
	hp := g.P[g.Human]
	meta := SaveMeta{Ver: saveVersion, Saved: time.Now(), Mode: g.S.Mode, MapType: g.Map.Kind, Civ: hp.Civ.Name, GameTime: g.Time}
	for _, p := range g.P {
		meta.Players = append(meta.Players, p.Name+" ("+p.Civ.Name+")")
	}
	if g.S.Campaign != nil {
		meta.Campaign = g.S.Campaign.Campaign + " — " + g.S.Campaign.Title
	}
	name := time.Now().Format("2006-01-02_150405.000000000") + ".rsav"
	path := filepath.Join(saveDir(), name)
	var data bytes.Buffer
	zw := gzip.NewWriter(&data)
	enc := gob.NewEncoder(zw)
	if err := enc.Encode(meta); err != nil {
		return "", err
	}
	if err := enc.Encode(sg); err != nil {
		return "", err
	}
	if err := zw.Close(); err != nil {
		return "", err
	}
	if err := storageWrite(path, data.Bytes()); err != nil {
		return "", err
	}
	return name, nil
}

type SaveInfo struct {
	File string
	Meta SaveMeta
}

func ListSaves() []SaveInfo {
	var out []SaveInfo
	kuli, _ := storageList(saveDir())
	for _, name := range kuli {
		if !strings.HasSuffix(name, ".rsav") {
			continue
		}
		data, err := storageRead(filepath.Join(saveDir(), name))
		if err != nil {
			continue
		}
		zr, err := gzip.NewReader(bytes.NewReader(data))
		if err == nil {
			var m SaveMeta
			if gob.NewDecoder(zr).Decode(&m) == nil {
				migMeta(name, &m)
				out = append(out, SaveInfo{File: name, Meta: m})
			}
			zr.Close()
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Meta.Saved.After(out[j].Meta.Saved) })
	return out
}

func DeleteSave(file string) error {
	if strings.ContainsAny(file, `/\`) {
		return errors.New("잘못된 파일 이름")
	}
	return storageRemove(filepath.Join(saveDir(), file))
}

func LoadGameFrom(file string) (*Game, error) {
	if strings.ContainsAny(file, `/\`) {
		return nil, errors.New("잘못된 파일 이름")
	}
	data, err := storageRead(filepath.Join(saveDir(), file))
	if err != nil {
		return nil, err
	}
	meta, sg, private, dropped, err := migDecodeSave(file, data)
	if err != nil {
		return nil, err
	}
	if meta.Ver != saveVersion {
		return nil, fmt.Errorf("다른 버전의 저장 파일입니다(%d)", meta.Ver)
	}
	migLastDropped = -1
	if private {
		migLastDropped = dropped
	}
	// 모드가 더한 유닛·진영: 그 모드가 지금 켜져 있으면 그대로, 아니면 바탕이 된 기본 유닛·진영으로(이름 정리 뒤, 옛 저장 파일은 그대로)
	missingMods := modLoadFix(&sg)
	var savedPlayers []PlayerSetup
	for _, sp := range sg.Players {
		savedPlayers = append(savedPlayers, PlayerSetup{CivKey: sp.CivKey, Human: sp.Human})
	}
	if sg.S.Campaign == nil {
		if err := v22ValidatePlayers(sg.S.FactionFamily, savedPlayers); err != nil {
			return nil, err
		}
	}
	if sg.S.FactionFamily == "" && len(savedPlayers) > 0 && sfOf(GD.CivByKey[savedPlayers[0].CivKey]) != nil {
		sg.S.FactionFamily = v22InferFamily(savedPlayers)
	}
	g := &Game{TreeStumps: sg.TreeStumps, V17Other: sg.V17Other, Time: sg.Time, S: sg.S, byID: map[int]*Ent{}, rng: rand.New(rand.NewSource(time.Now().UnixNano())), Flags: sg.Flags,
		HillOwner: sg.HillOwner, Human: sg.Human, loading: true}
	g.ab.fields, g.ab.reveals = sg.AbilityFields, sg.AbilityReveals
	if g.Flags == nil {
		g.Flags = map[string]bool{}
	}
	g.Map = &Map{W: sg.W, H: sg.H, T: sg.MapT, Relief: sg.MapRelief, Occ: sg.MapOcc, Ice: sg.MapIce, Kind: sg.MapKind, Biome: max(0, mapDefOf(sg.MapKind).Biome),
		Gate: make([]int8, sg.W*sg.H), Who: -1}
	setPlanet(sg.MapKind)
	g.Map.Friend = g.Allied
	g.grid = make([][]int32, sg.W*sg.H)
	g.tacLoadState(sg.Tac, sg.HasCamp)

	for i, sp := range sg.Players {
		p := g.newPlayer(i, PlayerSetup{CivKey: sp.CivKey, Human: sp.Human, Team: sp.Team, Color: sp.ColorIdx})
		p.Name = pubCurrentFactionName(sp.Name)
		if sp.IsAI && p.AI == nil {
			p.AI = newAI(g, p, sp.AIDiff)
		}
		if !sp.IsAI {
			p.AI = nil
		}
		if p.AI != nil {
			p.AI.Diff, p.AI.Passive = sp.AIDiff, sp.AIPassive
		}
		for p.Age < sp.Age {
			p.Techs[ageTechs[p.Age]] = true
			p.Age++
			applyAgeBonuses(g, p)
		}
		var ids []int
		for id := range sp.Techs {
			if id < 101 || id > 103 {
				ids = append(ids, id)
			}
		}
		sort.Ints(ids)
		for _, id := range ids {
			if t := techByID[id]; t != nil && t.Apply != nil {
				t.Apply(g, p)
			}
			if fx, ok := utEffects[id]; ok {
				fx(g, p)
			}
		}
		p.Techs, p.Tier, p.HeroMade = sp.Techs, sp.Tier, sp.HeroMade
		p.ChurchRelic = sp.ChurchRelic
		if p.Techs == nil {
			p.Techs = map[int]bool{}
		}
		if p.Tier == nil {
			p.Tier = map[string]int{}
		}
		if p.HeroMade == nil {
			p.HeroMade = map[int]bool{}
		}
		p.Res, p.PopMax, p.Defeated, p.Explored = sp.Res, sp.PopMax, sp.Defeated, sp.Explored
		p.Kills, p.Lost, p.Gathered, p.TradeGold = sp.Kills, sp.Lost, sp.Gathered, sp.TradeGold
		p.NoFarmRe, p.NoTrapRe = sp.NoFarmRe, sp.NoTrapRe
		p.WonderT, p.RelicT, p.HillT = sp.WonderT, sp.RelicT, sp.HillT
		p.Diplomacy, p.Price = sp.Diplomacy, sp.Price
		p.RevealAll, p.NoFog, p.Eco.Instant, p.Eco.Invincible = sp.RevealAll, sp.NoFog, sp.Instant, sp.Invinc
		p.Trained, p.Built, p.BldLost, p.Razed, p.TechCount = sp.Trained, sp.Built, sp.BldLost, sp.Razed, sp.TechCount
		p.KillValue, p.TechValue, p.AgeT, p.Hist = sp.KillValue, sp.TechValue, sp.AgeT, sp.Hist
		p.invalidate()
		g.P = append(g.P, p)
	}
	g.refreshTeamUnits()
	for _, se := range sg.Kuli {
		e := new(Ent)
		*e = se.E
		e.game = g
		if se.UID != 0 {
			e.U = GD.Units[se.UID]
			if e.U == nil {
				continue
			}
		}
		g.Kuli = append(g.Kuli, e)
		g.byID[e.ID] = e

		if e.Owner >= 0 && e.Owner < len(g.P) {
			for _, q := range e.BQueue {
				if q.Tech != 0 {
					g.P[e.Owner].Busy[q.Tech] = true
				}
			}
		}
	}
	for _, e := range g.Kuli {
		switch e.T {
		case EUnit:
			g.v19RepairStartingWard(e)
			e.St = entStats(g.P[e.Owner], e)
			g.v17OtherStats(e)
			e.St = v20CombatPermanentStats(g.P[e.Owner], e, e.St)
		case EBuilding:
			e.St = buildingStats(g.P[e.Owner], e.BK)
			e.St = g.tacLoadBldStats(e)
		}
	}
	g.nextID = sg.NextID
	g.Time, g.ModeT = sg.Time, sg.Time
	g.Over, g.Winner, g.WinText = sg.Over, sg.Winner, sg.WinText
	g.relics, g.storm, g.Msgs = sg.Relics, sg.Storm, sg.Msgs
	g.megas = sg.Megas
	if g.Map.Kind == "p_kolari" && !g.Flags[seoulRidgesFlag] {
		g.placeSeoulRidges(nil)
	}
	g.alertT, g.AlertX, g.AlertY = sg.AlertT, sg.AlertX, sg.AlertY
	if sg.HillID != 0 {
		g.Hill = g.byID[sg.HillID]
	}
	if sg.HasCamp && sg.CI < len(campData) && sg.MI < len(campData[sg.CI].Ms) {
		m := buildMission(sg.CI, sg.MI)
		m.said = sg.Said
		if m.said == nil {
			m.said = map[string]bool{}
		}
		for i := range m.Obj {
			if i < len(sg.ObjDone) {
				m.Obj[i].Done = sg.ObjDone[i]
			}
			if i < len(sg.ObjHidden) {
				m.Obj[i].Hidden = sg.ObjHidden[i]
			}
		}
		m.objT, m.fired, m.facAt = sg.ObjT, sg.Fired, sg.FacAt
		if m.fired == nil {
			m.fired = map[int]int{}
		}
		if m.scn != nil && len(m.objT) < len(m.scn.Objs) {
			m.objT = append(m.objT, make([]float64, len(m.scn.Objs)-len(m.objT))...)
		}
		for len(m.facAt) < len(m.facs) {
			m.facAt = append(m.facAt, fpt{float64(g.Map.W) / 2, float64(g.Map.H) / 2})
		}
		g.S.Campaign, g.Script = m, m
	}
	g.loading = false
	for _, e := range g.Kuli {
		if e.T == EBuilding && isGateK(e.BK) && !e.Dead {
			g.occupy(e, true)
		}
	}
	g.tacLoadDone()
	g.rebuildGrid()
	g.updatePop()
	g.updateVisibility()
	g.msg("저장한 게임을 불러왔습니다.", hexc(0xc0e0a0))
	if len(missingMods) > 0 {
		g.ModNotice = modMissingText(missingMods)
		g.msg(g.ModNotice, hexc(0xf0d070))
	}
	return g, nil
}
