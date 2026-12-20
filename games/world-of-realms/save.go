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

// 게임 저장·불러오기. 파일은 실행 파일 옆 saves 폴더에 gzip+gob으로 저장한다.
// 문명 보너스·기술 효과는 함수라 저장하지 않고, 불러올 때 연구 기록을 다시 적용해 되살린다.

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
	OperationRevision      int
	OperationState         map[string]float64
	OperationBase          map[int]int
	CampaignLegacy56       bool
	CampaignLegacyYamato57 bool
	CampaignLegacyLevant62 bool
	GoguryeoNine           bool
	RulesRevision          int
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
	MapOcc                 []int32
	MapHgt                 []uint8 `json:",omitempty"` // 땅 높이(옛 저장 파일엔 없음 → 평지)
	MapKind                string
	Ents                   []SaveEnt
	Players                []SavePlayer
	Time                   float64
	NextID, Human          int
	Over                   bool
	Winner                 int
	WinText                string
	HillID, HillOwner      int
	Relics                 int
	Storm                  float64
	Msgs                   []Msg
	Flags                  map[string]bool
	AlertT, AlertX, AlertY float64
	Tac                    *TacState // [전술 전투] 없으면 nil: 기존 모드와 옛 저장 파일
	// 사용자 모드(mods.go): 저장할 때 켜져 있던 모드와, 모드가 더한 유닛·세력의 바탕. 옛 저장 파일엔 없다(모드 없음).
	Mods     []SaveMod     `json:",omitempty"`
	ModUnits []SaveModUnit `json:",omitempty"`
	ModCivs  []SaveModCiv  `json:",omitempty"`
}

// SaveGameTo는 게임을 파일로 저장하고 파일 이름을 돌려준다.
func SaveGameTo(g *Game) (string, error) {
	sg := SaveGame{RulesRevision: 61, S: g.S, W: g.Map.W, H: g.Map.H, MapT: g.Map.T, MapOcc: g.Map.Occ, MapHgt: g.Map.Hgt, MapKind: g.Map.Kind,
		Time: g.Time, NextID: g.nextID, Human: g.Human, Over: g.Over, Winner: g.Winner, WinText: g.WinText,
		HillOwner: g.HillOwner, Relics: g.relics, Storm: g.storm, Msgs: g.Msgs, Flags: g.Flags,
		AlertT: g.alertT, AlertX: g.AlertX, AlertY: g.AlertY, Tac: g.Tac}
	sg.S.Campaign = nil
	sg.Mods, sg.ModUnits, sg.ModCivs = saveModRecords()
	if m := g.S.Campaign; m != nil {
		sg.HasCamp, sg.CI, sg.MI, sg.Said = true, m.CI, m.MI, m.said
		if !m.classicOps {
			sg.OperationRevision = 1
			if m.op != nil {
				sg.OperationState = m.op.v
			}
			sg.OperationBase = m.base
		}
		sg.CampaignLegacy56 = m.legacy56
		sg.CampaignLegacyYamato57 = m.legacyYamato57
		sg.CampaignLegacyLevant62 = m.legacyLevant62
		sg.GoguryeoNine = m.Campaign == goguryeoCampaign19 && !m.legacyGoguryeo19
		for _, o := range m.Obj {
			sg.ObjDone = append(sg.ObjDone, o.Done)
			sg.ObjHidden = append(sg.ObjHidden, o.Hidden)
		}
		sg.ObjT, sg.Fired, sg.FacAt = m.objT, m.fired, m.facAt
	}
	if g.Hill != nil {
		sg.HillID = g.Hill.ID
	}
	for _, e := range g.Ents {
		if e.Dead {
			continue
		}
		se := SaveEnt{E: *e}
		if e.U != nil {
			se.UID = e.U.ID
		}
		se.E.U, se.E.St = nil, nil
		sg.Ents = append(sg.Ents, se)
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
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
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
	if err := storageWrite(filepath.Join(saveDir(), name), buf.Bytes()); err != nil {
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
	names, _ := storageList(saveDir())
	for _, name := range names {
		if !strings.HasSuffix(name, ".rsav") {
			continue
		}
		data, err := storageRead(filepath.Join(saveDir(), name))
		if err != nil {
			continue
		}
		zr, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			continue
		}
		var m SaveMeta
		if gob.NewDecoder(zr).Decode(&m) == nil {
			migrateSaveMeta(&m)
			out = append(out, SaveInfo{File: name, Meta: m})
		}
		zr.Close()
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

// LoadGameFrom은 저장 파일에서 게임을 되살린다.
func LoadGameFrom(file string) (*Game, error) {
	if strings.ContainsAny(file, `/\`) {
		return nil, errors.New("잘못된 파일 이름")
	}
	data, err := storageRead(filepath.Join(saveDir(), file))
	if err != nil {
		return nil, err
	}
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	dec := gob.NewDecoder(zr)
	var meta SaveMeta
	if err := dec.Decode(&meta); err != nil {
		return nil, err
	}
	if meta.Ver != saveVersion {
		return nil, fmt.Errorf("%s", Tf("다른 버전의 저장 파일입니다(%d)", meta.Ver))
	}
	var sg SaveGame
	if err := dec.Decode(&sg); err != nil {
		return nil, err
	}
	// 모드가 더한 유닛·세력: 그 모드가 지금 켜져 있으면 그대로, 아니면 바탕이 된 기본 유닛·문명으로(옛 저장 파일은 그대로)
	missingMods := modLoadFix(&sg)
	migrated, fromPrivate := migratePrivateSave(&meta, &sg)
	if !fromPrivate {
		migrateRetiredPublic(&meta, &sg)
	}
	fixLevantSave62(&meta, &sg)
	migrateSave57(&sg)
	restrictSettings55(&sg.S)
	if sg.HasCamp {
		if sg.CI >= 0 && sg.CI < len(campData) && campData[sg.CI].Cont == ancientCont {
			sg.S.Ancient = true
		}
		sg.S.Sandbox = false
		sg.S.AllTech = false
	}
	g := &Game{S: sg.S, byID: map[int]*Ent{}, rng: rand.New(rand.NewSource(time.Now().UnixNano())), Flags: sg.Flags,
		HillOwner: sg.HillOwner, Human: sg.Human, loading: true}
	if g.Flags == nil {
		g.Flags = map[string]bool{}
	}
	g.tacLoadState(sg.Tac, sg.HasCamp) // [전술 전투 1/3] 플레이어를 만들기 전에 상태를 되돌린다
	g.Map = &Map{W: sg.W, H: sg.H, T: sg.MapT, Occ: sg.MapOcc, Kind: sg.MapKind, Biome: max(0, mapDefOf(sg.MapKind).Biome),
		Gate: make([]int8, sg.W*sg.H), Hgt: sg.MapHgt, Who: -1}
	if len(g.Map.Hgt) != sg.W*sg.H {
		g.Map.Hgt = make([]uint8, sg.W*sg.H)
	}
	g.Map.Friend = g.Allied
	g.grid = make([][]int32, sg.W*sg.H)
	// 플레이어: 문명 보너스 → 시대 → 연구한 기술 순서로 효과를 다시 적용
	for i, sp := range sg.Players {
		p := g.newPlayer(i, PlayerSetup{CivKey: sp.CivKey, Human: sp.Human, Team: sp.Team, Color: sp.ColorIdx})
		p.Name = sp.Name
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
		if sg.RulesRevision < 52 {
			sp.Techs = migrateResearch52(p, sp.Techs)
		}
		sp.Techs = restoreResearch55(p, sp.Techs)
		p.Techs = sp.Techs
		for id := range sp.Techs {
			if id < 101 || id > 103 {
				ids = append(ids, id)
			}
		}
		sort.Ints(ids)
		for _, id := range ids {
			if id == 9411 {
				delete(sp.Techs, id)
				id = techDomestic
				sp.Techs[id] = true
			}
			if id == 9412 {
				delete(sp.Techs, id)
				id = techPastoralism
				sp.Techs[id] = true
			}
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
	// 새 규칙 저장은 이미 팀 보너스 체력을 저장했다. 엔티티 복원 전에 효과를 구성한다.
	if sg.RulesRevision >= 58 {
		g.refreshTeamBonuses58()
	}
	for _, se := range sg.Ents {
		// A save from the first four seconds of the former mission can still contain the king.
		if sg.HasCamp && !sg.CampaignLegacyLevant62 && sg.MI == 5 && sg.CI >= 0 && sg.CI < len(campData) && campData[sg.CI].Name == levantName62 && se.E.Hero && se.E.Label == "보두앵 4세" {
			continue
		}
		e := new(Ent)
		*e = se.E
		if sg.RulesRevision < 52 && e.Owner >= 0 && e.Owner < len(g.P) {
			for i := range e.BQueue {
				e.BQueue[i].Tech = migrateResearchID52(g.P[e.Owner], e.BQueue[i].Tech)
			}
		}
		for i := range e.BQueue {
			if e.BQueue[i].Tech == 9413 {
				e.BQueue[i].Tech = techTranshum
			}
		}
		if se.UID != 0 {
			e.U = GD.Units[se.UID]
			if e.U == nil {
				continue
			}
		}
		g.Ents = append(g.Ents, e)
		g.byID[e.ID] = e
	}
	for _, e := range g.Ents {
		switch e.T {
		case EUnit:
			e.St = entStats(g.P[e.Owner], e)
		case EBuilding:
			e.St = buildingStats(g.P[e.Owner], e.BK)
			e.St = g.tacLoadBldStats(e) // [전술 전투 2/3] 본부·방어탑 능력치(기존 모드는 그대로)
		}
		g.restoreAncientArms(e)
	}
	g.nextID = sg.NextID
	g.Time, g.ModeT = sg.Time, sg.Time
	g.Over, g.Winner, g.WinText = sg.Over, sg.Winner, sg.WinText
	g.relics, g.storm, g.Msgs = sg.Relics, sg.Storm, sg.Msgs
	g.alertT, g.AlertX, g.AlertY = sg.AlertT, sg.AlertX, sg.AlertY
	if sg.HillID != 0 {
		g.Hill = g.byID[sg.HillID]
	}
	var savedCampaign *Mission
	if sg.HasCamp {
		savedCampaign = operationLoad(sg)
	}
	if m := savedCampaign; m != nil {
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
		applyCampaignHeritage(g, m)
		if sg.RulesRevision < 61 {
			m.repairCampaignSave(g)
		}
	}
	if savedCampaign != nil && !savedCampaign.classicOps {
		savedCampaign.base = sg.OperationBase
		savedCampaign.startOperation(g, sg.OperationState)
	}
	g.restoreRagnar59()
	g.refreshTeamUnits()
	for _, p := range g.P {
		if sg.RulesRevision < 55 && p.Tier["starmace"] > 0 {
			p.Tier["starmace"] += 2
		}
		clampTiers55(p)
		g.grantFreeTechs(p)
	}
	g.cleanQueues55()
	g.loading = false
	for _, e := range g.Ents {
		if e.T == EBuilding && isGateK(e.BK) && !e.Dead {
			g.occupy(e, true)
		}
	}
	g.rebuildGrid()
	if sg.RulesRevision < 52 {
		g.migrateCampaign52()
	}
	g.tacLoadDone() // [전술 전투 3/3] 분대 구성원 다시 잇기(기존 모드는 아무 일도 하지 않음)
	g.updatePop()
	g.updateVisibility()
	g.msg("저장한 게임을 불러왔습니다.", hexc(0xc0e0a0))
	// 이전 규칙(이전 버전 세이브 포함)의 체력이 지금 최대 체력보다 크면 최대 체력으로 맞춘다
	for _, e := range g.Ents {
		if e.St != nil && e.St.HP > 0 && e.HP > e.St.HP {
			e.HP = e.St.HP
		}
	}
	if fromPrivate {
		g.msg(Tf("이전 버전 세이브를 공개판으로 변환해 불러왔습니다(%d개 항목).", migrated.Converted), hexc(0xf0d070))
	}
	if len(missingMods) > 0 {
		g.ModNotice = modMissingText(missingMods)
		g.msg(g.ModNotice, hexc(0xf0d070))
	}
	return g, nil
}
