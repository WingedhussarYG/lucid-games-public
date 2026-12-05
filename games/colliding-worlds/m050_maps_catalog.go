package main

import "math/rand"

// Skirmish map catalogue: which layouts are listed, under which terrain-type tab, and under what name.
// Every map id that ever existed stays registered so that saved games keep loading; ids that are no
// longer listed resolve to the listed map with the same layout (see canonMapKey).

const (
	mcOpen   = "평원·황야"
	mcForest = "숲·협로"
	mcRiver  = "강·호수"
	mcCoast  = "해안·내해"
	mcIsles  = "섬·군도"
	mcPrize  = "거점 쟁탈"
	mcCity   = "도시·입체 지형"
	mcRealL  = "실제 지형 · 육지"
	mcRealS  = "실제 지형 · 바다"
	mcMisc   = "특수·무작위"
)

var mapCatOrder = []string{mcOpen, mcForest, mcRiver, mcCoast, mcIsles, mcPrize, mcCity, mcRealL, mcRealS, mcMisc}

type mapEntry struct {
	key, cat, name string
	gen            string // layout generator to switch this map to ("" keeps its own)
	desc           string // "" uses the generator's description
}

var mapCatalog = []mapEntry{
	{key: "p_zefogi", cat: mcOpen, name: "성긴 숲 황야"},
	{key: "p_pakobar", cat: mcOpen, name: "메마른 모래 평원"},
	{key: "e_agri", cat: mcOpen, name: "너른 풀밭"},
	{key: "p_desebeb", cat: mcOpen, name: "바위 초원"},
	{key: "p_ripimu", cat: mcOpen, name: "밀림 속 빈터"},
	{key: "p_nakisu", cat: mcOpen, name: "구덩이 평원", gen: "craters"},

	{key: "e_city", cat: mcForest, name: "숲 울타리 거점"},
	{key: "p_mupuvo", cat: mcForest, name: "빽빽한 숲길"},
	{key: "e_zikikar", cat: mcForest, name: "막힌 숲 장벽"},
	{key: "e_hulk", cat: mcForest, name: "세 문 숲 성채"},
	{key: "p_lebobus", cat: mcForest, name: "숲속 외길 빈터"},
	{key: "p_makura", cat: mcForest, name: "능선 고갯길"},
	{key: "p_vipavaf", cat: mcForest, name: "호숫가 숲 마을", gen: "lombardia"},
	{key: "p_lemutol", cat: mcForest, name: "세 갈래 길", gen: "lanes"},
	{key: "p_fuzumuz", cat: mcForest, name: "능선 미로", gen: "ridgemaze"},
	{key: "p_lesobiz", cat: mcForest, name: "바둑판 숲", gen: "groves"},

	{key: "p_zurimad", cat: mcRiver, name: "굽이 강 고지"},
	{key: "e_temperate", cat: mcRiver, name: "바퀴살 강"},
	{key: "e_forge", cat: mcRiver, name: "갈림 용암강",
		desc: "큰 용암강 하나가 두 편을 가릅니다. 굳은 여울 몇 곳으로만 건널 수 있습니다."},
	{key: "p_foburor", cat: mcRiver, name: "강 골짜기"},
	{key: "p_razosa", cat: mcRiver, name: "흩어진 호수"},
	{key: "p_nuramo", cat: mcRiver, name: "사방 호수"},
	{key: "p_rekemod", cat: mcRiver, name: "칼데라 호수"},
	{key: "e_ice", cat: mcRiver, name: "눈 덮인 못골"},
	{key: "p_tosime", cat: mcRiver, name: "살얼음 호수"},
	{key: "p_divovuf", cat: mcRiver, name: "갈대 늪지"},
	{key: "p_pivovos", cat: mcRiver, name: "뒤뜰 연못"},
	{key: "p_bitates", cat: mcRiver, name: "야자 샘터"},
	{key: "p_nubusu", cat: mcRiver, name: "밀림 샘구멍"},
	{key: "p_ludipar", cat: mcRiver, name: "격자 용암 수로", gen: "canals",
		desc: "곧게 뻗은 용암 수로가 땅을 바둑판처럼 나눕니다. 굳은 건널목 여울을 지켜야 합니다."},
	{key: "p_zofadug", cat: mcRiver, name: "용암 해자 성채", gen: "moats",
		desc: "거점마다 용암 해자가 둘러 있고 건널목은 셋뿐입니다. 가운데에는 작은 용암 못이 있습니다."},

	{key: "e_jungle", cat: mcCoast, name: "밀림 해안"},
	{key: "p_mumivig", cat: mcCoast, name: "바다 두른 땅", gen: "coastal"},
	{key: "p_veronad", cat: mcCoast, name: "외딴 대륙", gen: "continental"},
	{key: "p_bonume", cat: mcCoast, name: "깊은 만 내해", gen: "baltic"},
	{key: "p_nusolov", cat: mcCoast, name: "눈 덮인 협만"},
	{key: "p_naruvit", cat: mcCoast, name: "가운데 내해", gen: "mediterranean"},
	{key: "p_simupa", cat: mcCoast, name: "용암 해협 건널목", gen: "sandbank",
		desc: "두 땅 사이를 용암 바다가 가르고, 가운데 넓게 굳은 여울로만 걸어서 건널 수 있습니다."},
	{key: "e_desert", cat: mcCoast, name: "두 바다 사이 사막", gen: "twinseas"},
	{key: "p_genitef", cat: mcCoast, name: "좁은 지협", gen: "isthmus"},
	{key: "p_zikafe", cat: mcCoast, name: "갈래 반도", gen: "peninsulas"},
	{key: "p_latusep", cat: mcCoast, name: "긴 물굽이 해안", gen: "fjords"},
	{key: "p_tapezuk", cat: mcCoast, name: "말굽 만", gen: "greatbay"},
	{key: "p_pagumaz", cat: mcCoast, name: "용암 삼각주", gen: "delta",
		desc: "큰 용암강이 여러 갈래로 갈라져 용암 바다로 흘러듭니다. 물줄기마다 굳은 여울이 있습니다."},
	{key: "p_dunoriv", cat: mcCoast, name: "암초 연안", gen: "skerries"},

	{key: "p_vigila", cat: mcIsles, name: "외딴 섬들", gen: "islands"},
	{key: "p_vireluk", cat: mcIsles, name: "동맹 섬", gen: "teamislands"},
	{key: "e_ocean", cat: mcIsles, name: "잔섬 바다"},
	{key: "e_migration", cat: mcIsles, name: "바다 건너 본토"},
	{key: "p_dadotev", cat: mcIsles, name: "깊은 해협", gen: "strait"},
	{key: "p_tobadar", cat: mcIsles, name: "고리 환초", gen: "atoll"},
	{key: "p_ravogal", cat: mcIsles, name: "얕은 늪 섬", gen: "bogislands"},
	{key: "p_vabena", cat: mcIsles, name: "모래톱 섬 사슬", gen: "pacificislands",
		desc: "섬들이 얕은 모래톱(여울)으로 사슬처럼 이어져 있습니다. 걸어서도, 배로도 건널 수 있습니다."},

	{key: "e_mining", cat: mcPrize, name: "가운데 금맥"},
	{key: "p_rulezim", cat: mcPrize, name: "신전 금광",
		desc: "지도 한가운데 큰 신전과 금광이 있습니다. 가운데를 차지하려는 다툼이 벌어집니다."},
	{key: "e_senike", cat: mcPrize, name: "숲 두른 보물 언덕"},
	{key: "e_ruins", cat: mcPrize, name: "유물 성채 언덕"},
	{key: "p_zezofal", cat: mcPrize, name: "트인 금 분지"},
	{key: "p_pebivo", cat: mcPrize, name: "가운데 큰 산",
		desc: "한가운데 큰 산이 솟아 있고 숲이 산기슭을 두릅니다. 산자락에 금과 석재가 모여 있습니다."},

	{key: "c_canyon", cat: mcCity},
	{key: "c_rooftops", cat: mcCity},
	{key: "c_hive", cat: mcCity},
	{key: "p_fogarof", cat: mcCity},
	{key: "p_supidar", cat: mcCity},
	{key: "p_tegokeb", cat: mcCity},
	{key: "p_gabosil", cat: mcCity},
	{key: "p_buturov", cat: mcCity},
	{key: "p_fepesep", cat: mcCity},
	{key: "p_kolari", cat: mcCity},
	{key: "p_podugap", cat: mcCity},
	{key: wolfKey, cat: mcCity},

	{key: "megarandom", cat: mcMisc, name: "뒤섞인 지형"},
	{key: "nomad", cat: mcMisc, name: "떠돌이 정착 · 해안"},
	{key: "basidek", cat: mcMisc, name: "떠돌이 정착 · 내륙"},
	{key: "randommap", cat: mcMisc, name: "무작위 육지 지도", desc: "평원·숲·강·거점 지도 가운데 하나를 무작위로 고릅니다."},
	{key: "randomwater", cat: mcMisc, name: "무작위 바다 지도", desc: "해안·내해와 섬·군도 지도 가운데 하나를 무작위로 고릅니다."},
	{key: "randomreal", cat: mcMisc},
	{key: "p_random", cat: mcMisc, desc: "행성 지도 가운데 하나를 무작위로 고릅니다."},
}

// Listed ids that were merged into another listed map with the same layout.
var mapMerged = map[string]string{
	"p_zadulug": "c_canyon", "p_rakizev": "c_canyon",
	"p_lagavir": "c_rooftops", "p_fadode": "c_rooftops",
	"p_pirefaf": "c_hive",
	"ghostlake": "p_tosime",
}

var (
	mapAlias  = map[string]string{}
	mapListed = map[string]bool{}
	mapGen    = map[string]string{}
)

// realSeaShare is the open-water share above which a real-geography map is filed under the sea tab.
var realSeaMaps = map[string]bool{
	"britain": true, "france": true, "italy": true, "norway": true, "eastsea": true, "centralamerica": true,
	"india": true, "indochina": true, "caribbean": true, "korea": true, "aegean": true, "japan": true,
}

func mapDefIndex(k string) int {
	for i := range mapDefs {
		if mapDefs[i].Key == k {
			return i
		}
	}
	return -1
}

func applyMapCatalog() {
	if !sfOnly {
		return
	}
	for i := range mapDefs {
		d := &mapDefs[i]
		gen := d.Key
		if p := sfPlanetByKey[d.Key]; p != nil {
			gen = p.Base
		}
		mapGen[d.Key] = gen
		if d.Mask != nil {
			d.Cat = mcRealL
			if realSeaMaps[d.Key] {
				d.Cat = mcRealS
			}
			mapListed[d.Key] = true
		} else {
			d.Cat = ""
		}
	}
	var order []string
	for _, e := range mapCatalog {
		i := mapDefIndex(e.key)
		if i < 0 {
			continue
		}
		d := &mapDefs[i]
		if e.gen != "" {
			if bi := mapDefIndex(e.gen); bi >= 0 {
				nd := mapDefs[bi]
				nd.Key, nd.Name, nd.Biome, nd.Mask = d.Key, d.Name, d.Biome, nil
				if p := sfPlanetByKey[d.Key]; p != nil && p.Forest != 0 {
					nd.Forest = p.Forest
				}
				*d = nd
				mapGen[e.key] = e.gen
			}
		} else if gi := mapDefIndex(mapGen[e.key]); gi >= 0 && gi != i && !namedSkirmish(e.key) {
			d.Desc = mapDefs[gi].Desc
		}
		d.Cat = e.cat
		if e.name != "" {
			d.Name = e.name
		}
		if e.desc != "" {
			d.Desc = e.desc
		}
		mapListed[e.key] = true
		order = append(order, e.key)
	}
	for _, d := range mapDefs {
		if d.Mask != nil {
			order = append(order, d.Key)
		}
	}
	for i := range mapDefs {
		d := &mapDefs[i]
		if mapListed[d.Key] {
			continue
		}
		to := mapMerged[d.Key]
		if to == "" {
			for _, k := range order {
				if mapGen[k] == d.Key {
					to = k
					break
				}
			}
		}
		if to == "" {
			to = mapCatalog[0].key
		}
		mapAlias[d.Key] = to
		d.Name = mapDefs[mapDefIndex(to)].Name
	}
	mapCats = mapCatOrder
	mapTypes = mapTypes[:0]
	for _, cat := range mapCats {
		for _, k := range order {
			if d := mapDefs[mapDefIndex(k)]; d.Cat == cat {
				mapTypes = append(mapTypes, MapType{d.Key, d.Name})
			}
		}
	}
	sfDefaultMap = mapCatalog[0].key
}

// canonMapKey maps an id that is no longer listed (or unknown) to the listed map that replaces it.
func canonMapKey(k string) string {
	if !sfOnly || mapListed[k] {
		return k
	}
	if to, ok := mapAlias[k]; ok {
		return to
	}
	return sfDefaultMap
}

// mapVoidOrNamed reports layouts that the random pickers leave out.
func mapPool(k string) []string {
	var pool []string
	for _, t := range mapTypes {
		d := mapDefOf(t.Key)
		switch k {
		case "randommap":
			if d.Cat == mcOpen || d.Cat == mcForest || d.Cat == mcRiver || d.Cat == mcPrize {
				pool = append(pool, d.Key)
			}
		case "randomwater":
			if d.Cat == mcCoast || d.Cat == mcIsles {
				pool = append(pool, d.Key)
			}
		case "randomreal":
			if d.Mask != nil {
				pool = append(pool, d.Key)
			}
		case "p_random":
			if sfPlanetByKey[d.Key] != nil {
				pool = append(pool, d.Key)
			}
		}
	}
	return pool
}

func pickListedMap(k string, r *rand.Rand) (string, bool) {
	if !sfOnly {
		return "", false
	}
	if pool := mapPool(k); len(pool) > 0 {
		return pool[r.Intn(len(pool))], true
	}
	return "", false
}
