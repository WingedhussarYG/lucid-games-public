package main

import (
	"math"
	"strings"
)

func fantasyCityFaction(civ *CivData) *SFFaction {
	f := sfOf(civ)
	if f != nil && (v22FantasyFaction(f) || f.Key == "hellhost") {
		return f
	}
	return nil
}
func fantasyCityBuildDef(civ *CivData, kind int) ColonyBuildDef {
	d := qfCityBuildDef(civ, kind)
	if fantasyCityFaction(civ) == nil {
		return d
	}
	if r24cMonument(kind) {

		if kind == cbMonFaction {
			d.Name = r24cFactionMonumentName(civ)
		}
		d.Desc = strings.Replace(d.Desc, "역참 교역", "교역소·항구 교역", 1)
		// the faction bonus goes on its own line so the description and the bonus translate separately
		if b := strings.TrimSpace(r24cMonumentBonusText(civ, kind)); b != "" {
			d.Desc += "\n" + b
		}
		return d
	}
	switch kind {
	case cbSpaceport:

		d.Name = "교역소"
		d.Desc = "교역 수레가 도로 진출입로를 지나 땅으로 이어진 영지(기본 2칸)의 교역소와 남는 물자를 사고팝니다. 광역 대역사 공사의 거점이기도 합니다."
	case cbHarbor:
		d.Name = "군항"
		d.Desc = "해안 영지의 바다로 이어진 물가에만 짓습니다. 교역선이 바닷길로 이어진 해안 영지(기본 2칸)의 항구와 교역하고, 바다 건너 원정에 쓰는 수송선을 만듭니다."
	case cbFusion:
		d.Name = "대마력 결절"
		d.Desc = "이 영지에 마력을 공급하는 대역사입니다. 산업 2 연구와 흑자 도시가 필요합니다."
	case cbWorldFair:
		d.Name = "대축제의 전당"
		d.Desc = "이 영지의 관광·사업 수익과 행복도를 높입니다."
	case cbOrbitalLift:
		d.Name = "대상단 교역소"
		d.Desc = "화물 처리량을 늘리고 광역 대역사 건설을 돕습니다. 물류 2 연구가 필요합니다."
	case cbTransit:
		d.Name = "역참·마차 정류장"
		d.Desc = "도로 수용량을 늘려 통행 혼잡을 줄입니다."
	case cbFactory:
		d.Name = "장인 작업지구"
		d.Desc = "광석과 식량을 소비해 자재와 소비재를 생산합니다."
	case cbWater:
		d.Name = "우물·정화의 샘"
		d.Desc = "주민과 공방에 용수를 공급합니다. 진영별 석재·목재·마력 시설을 사용합니다."
	}
	return d
}
func fantasyCityBuildingMesh(civ *CivData, pc RGB, env string, kind, level int) *Mesh {
	if kind >= cbPart && kind != cbHarbor {
		return r24cWideMesh(civ, pc, env, kind)
	}
	f := fantasyCityFaction(civ)
	stone := f.Pal.Main.Mix(hexc(0x8c8473), .50)
	wood := f.Pal.Sec.Mix(hexc(0x755135), .62)
	metal := f.Pal.Metal
	living := strings.Contains(f.Key, "nightwood") || strings.Contains(f.Key, "sylvan") || strings.Contains(f.Key, "wood")
	dark := strings.Contains(f.Key, "undead") || strings.Contains(f.Key, "cinderfield") || strings.Contains(f.Key, "northwar") || f.Key == "hellhost"
	crude := strings.Contains(f.Key, "horde") || strings.Contains(f.Key, "wastekin") || strings.Contains(f.Key, "goblin") || strings.Contains(f.Key, "hornedclan") || strings.Contains(f.Key, "frostkin")
	mechanical := strings.Contains(f.Key, "dwarf") || strings.Contains(f.Key, "deepcult") || strings.Contains(f.Key, "ironmarch")
	if living {
		stone = wood.Mix(f.Pal.Main, .45)
	}
	if dark {
		stone = f.Pal.Dark.Mix(stone, .28)
	}
	if kind == cbHarbor {
		return r24tHarbourMesh(civ, pc, level)
	}
	m := qfCityBuildingMesh(civ, pc, env, kind, level)
	m.SetMat(MatCut)
	if kind == cbWater {
		m = NewMesh()
		m.ZBuf = true
		m.SetMat(MatCut)
		m.Cylinder(0, 0, 0, .07, .44, 10, stone.Scale(.7))
		m.Torus(v3(0, 0, .17), v3(0, 0, 1), .26, .065, 12, 5, stone)
		water := hexc(0x65acc9)
		if dark {
			water = f.Pal.Glow.Mix(water, .25)
		}
		m.Cylinder(0, 0, .075, .02, .23, 12, water)
		for _, x := range []float64{-.32, .32} {
			m.Box(x-.025, -.035, .08, x+.025, .035, .62, wood.Scale(.7), wood)
		}
		m.Rod(v3(-.35, 0, .59), v3(.35, 0, .59), .035, .035, 6, wood)
		m.Rod(v3(0, 0, .58), v3(0, 0, .19), .009, .009, 4, metal)
		if level > 1 {
			b := colonyFitMesh(qfCityBuildingBase(civ, pc, BHouse, level), .34, .40)
			b.Transform(func(p V3) V3 { return p.Add(v3(.23, .23, 0)) })
			m.Append(b)
		}
		if living {
			for i := 0; i < 4; i++ {
				a := float64(i) * math.Pi / 2
				m.Rod(v3(math.Cos(a)*.38, math.Sin(a)*.38, 0), v3(math.Cos(a)*.22, math.Sin(a)*.22, .38), .035, .012, 5, wood)
			}
		}
		if mechanical {
			m.Torus(v3(.35, 0, .3), v3(1, 0, 0), .17, .025, 10, 4, metal)
			for i := 0; i < 6; i++ {
				a := float64(i) * math.Pi / 3
				m.Rod(v3(.35, 0, .3), v3(.35, math.Cos(a)*.17, .3+math.Sin(a)*.17), .012, .012, 4, wood)
			}
		}
		if dark {
			for _, x := range []float64{-.38, .38} {
				m.Cone(x, .28, .04, .45, .055, 5, f.Pal.Acc)
			}
		}
		return m
	}
	if kind == cbSpaceport || kind == cbTransit || kind == cbWarehouse || kind == cbMarket {

		m.SetMat(MatPlank)
		for i := 0; i < 3; i++ {
			x := -.32 + float64(i)*.13
			m.Box(x, -.39, .05, x+.10, -.27, .17, wood.Scale(.65), wood)
		}
		if kind == cbMarket || kind == cbSpaceport {
			for _, x := range []float64{-.30, .30} {
				m.Rod(v3(x, -.34, .03), v3(x, -.34, .43), .012, .012, 4, wood)
			}
			m.SetMat(MatCloth)
			m.Face(f.Pal.Sec, v3(-.32, -.42, .40), v3(.32, -.42, .40), v3(.32, -.12, .52), v3(-.32, -.12, .52))
			m.Flag(.35, .32, .02, .66, pc)
		}
	}
	if kind == cbFactory || kind == cbRecycle {
		m.SetMat(MatMetal)
		m.Cylinder(.33, -.30, .05, .14, .10, 7, metal.Scale(.65))
		m.Cone(.33, -.30, .19, .06, .11, 6, metal)
		m.SetMat(MatPlank)
		m.Box(-.38, -.40, .05, -.13, -.26, .15, wood.Scale(.65), wood)
	}
	if crude && (kind == cbWarehouse || kind == cbSpaceport || kind == cbWater) {
		for i := 0; i < 4; i++ {
			x := -.35 + float64(i)*.23
			m.Cone(x, .39, .04, .23, .03, 4, f.Pal.Acc)
		}
	}
	return m
}
