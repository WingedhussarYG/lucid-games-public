package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
)

// 식생 이름 또는 UI 번역이 달라도 공통 환경에서 정밀 모델 생성을 검사한다.
func TestSkirmishPlanetModels(t *testing.T) {
	tacLoad()
	prev := curPlanet
	defer func() { curPlanet = prev }()
	keys := []string{"p_pakobar", "p_razosa", "p_tosime", "p_mupuvo", "p_vigila", "p_latusep", "p_tapezuk", "p_vireluk", "p_divovuf", "p_ravogal", "p_ludipar", "p_dadotev", "p_bitates", "p_naruvit", "p_simupa", "p_zikafe", "p_veronad", "p_zurimad", "e_forge", "e_city", "e_ice", "e_desert", "e_agri", "e_temperate", "e_ocean", "e_hulk", "e_mining", "e_ruins", "e_senike", "e_zikikar", "e_jungle", "p_makura", "p_genitef", "p_lesobiz", "p_nusolov", "p_dunoriv", "p_pirefaf", "p_vabena", "p_pivovos", "p_zofadug", "p_lemutol", "p_lebobus", "p_ripimu", "p_zezofal", "p_lagavir", "p_zadulug", "p_rakizev", "p_rulezim", "p_foburor", "p_nubusu", "p_pebivo", "p_tobadar", "p_nakisu", "p_pagumaz", "p_fuzumuz", "p_nuramo", "p_vipavaf", "c_canyon", "c_rooftops", "c_hive", "p_desebeb", "p_mumivig", "p_fadode", "p_zefogi", "p_bonume", "p_rekemod"}
	detail := os.Getenv("SKIRMISH_MESH_REPORT") != ""
	check := func(tag string, m *Mesh) {
		if m == nil || meshFaces(m) < 12 {
			t.Errorf("empty %s", tag)
			return
		}
		if !detail {
			return
		}
		h := sha256.New()
		verts := 0
		for _, pt := range m.Parts {
			for _, f := range pt.F {
				h.Write([]byte{byte(f.M), byte(len(f.P))})
				verts += len(f.P)
			}
		}
		raw := zbufRaster(planRender(m, 1.1, false, 0))
		t.Logf("DETAIL %s %d %d %x %x", tag, meshFaces(m), verts, h.Sum(nil)[:8], sha256.Sum256(raw.pix))
	}
	for i, key := range keys {
		setPlanet(key)
		if curPlanet == nil {
			t.Fatalf("planet %d not found", i)
		}
		for v := 0; v < 4; v++ {
			check(fmt.Sprintf("plant-%02d-%d", i, v), sfTreeMesh(v))
			for _, k := range []NatKind{NGold, NStone, NBerry, NRelic, NMonument, NCarcass} {
				check(fmt.Sprintf("node-%02d-%02d-%d", i, k, v), sfNatMesh(k, v))
			}
		}
	}
}
