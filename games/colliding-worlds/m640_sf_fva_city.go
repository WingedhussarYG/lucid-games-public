package main

import "math"

func qfCityFaction(civ *CivData) *SFFaction {
	f := sfOf(civ)
	if f != nil && (v22FantasyFaction(f) || f.Key == "hellhost") {
		return f
	}
	return nil
}

func colonyOwnerCiv(gx *Galaxy, pi, ri int) *CivData {
	if gx == nil || pi < 0 || pi >= len(gx.Planets) || ri < 0 || ri >= len(gx.Planets[pi].Regions) || len(gx.Fac) == 0 {
		return nil
	}
	o := gx.Planets[pi].Regions[ri].Owner
	if o < 0 || o >= len(gx.Fac) {
		o = 0
	}
	return GD.CivByKey[gx.Fac[o].Civ]
}

func (a *App) colonyDisplayDef(kind int) ColonyBuildDef {
	if a.gx.isContinent() {
		return fantasyCityBuildDef(colonyOwnerCiv(a.gx, a.colu.P, a.colu.R), kind)
	}
	return qfCityBuildDef(colonyOwnerCiv(a.gx, a.colu.P, a.colu.R), kind)
}

func qfCityBuildDef(civ *CivData, kind int) ColonyBuildDef {
	d := colonyBuildDef(kind)
	if qfCityFaction(civ) == nil {
		return d
	}
	switch kind {
	case cbRoad:
		d.Name = "석재 포장길"
		d.Desc = "창고에서 돌로 포장한 길을 이어 도시를 연결합니다. 수면에는 석교를 놓습니다."
	case cbHome:
		d.Name = "주민 거주구"
		d.Desc = "식량·물·마력과 일자리를 공급하면 주민과 세수가 늘어납니다. 확장하면 진영 특유의 주택이 밀집합니다."
	case cbFactory:
		d.Name = "장인 작업지구"
		d.Desc = "광석과 식량을 소비해 합금·소비재를 만들고 사업 수익을 얻습니다."
	case cbPower:
		d.Name = "마력탑"
		d.Desc = "도시 전체에 마력을 공급합니다. 마력 운용에는 유지비와 환경 비용이 발생합니다."
	case cbWater:
		d.Name = "정화의 샘"
		d.Desc = "주민과 작업지구에 깨끗한 물을 공급합니다."
	case cbClinic:
		d.Name = "치유의 성소"
		d.Desc = "치유사들이 주민의 건강과 행복을 돌봅니다."
	case cbSchool:
		d.Name = "학자의 전당"
		d.Desc = "교육과 기초 연구를 제공하여 도시 성장을 돕습니다."
	case cbPolice:
		d.Name = "도시 경비초소"
		d.Desc = "경비대가 질서를 지키고 주민 이탈을 줄입니다."
	case cbPark:
		d.Name = "성스러운 정원"
		d.Desc = "수목과 성소가 오염을 줄이고 주민의 행복도를 높입니다."
	case cbSpaceport:
		d.Name = "차원 항구"
		d.Desc = "마법 항로로 행성 사이의 잉여 자원을 교역하고 원정대를 준비합니다."
	case cbResearch:
		d.Name = "비전 연구지구"
		d.Desc = "생산·교역·도시계획 연구에 필요한 지식을 축적합니다."
	case cbDefense:
		d.Name = "마법 보호막 요새"
		d.Desc = "마법 보호막과 성채로 적의 정복에 맞서 도시를 방어합니다."
	case cbTransit:
		d.Name = "역참·차원 관문"
		d.Desc = "역참과 관문으로 도로 수용량을 늘리고 통행 혼잡을 줄입니다."
	case cbRecycle:
		d.Name = "연금술 정화소"
		d.Desc = "연금술로 오염을 낮추고 버려진 자원에서 합금을 회수합니다."
	case cbMegaTower:
		d.Name = "대마법사의 첨탑"
		d.Desc = "주거·상업·학문을 통합한 거대 첨탑입니다. 수익을 내는 인구 400 이상 도시와 도시계획 2가 필요합니다."
	case cbArcology:
		d.Name = "자급형 마법 성채"
		d.Desc = "주거·농업·물 순환을 통합한 대성채입니다. 인구 650 이상과 산업·도시계획 3이 필요합니다."
	case cbFusion:
		d.Name = "행성 마력 결절"
		d.Desc = "같은 행성의 아군 도시 전체에 마력을 공급합니다. 산업 2와 수익을 내는 도시가 필요합니다."
	case cbWorldFair:
		d.Name = "대축제의 전당"
		d.Desc = "행성 전체의 관광·사업 수익과 행복도를 높입니다. 도시계획 2·물류 1이 필요합니다."
	case cbOrbitalLift:
		d.Name = "천상 차원 관문"
		d.Desc = "마법 항로의 수송 능력을 늘리고 우주 거대구조물 건설을 가속합니다. 물류 2가 필요합니다."
	}
	return d
}

func qfCityOrbitDef(civ *CivData, d ColonyOrbitDef) ColonyOrbitDef {
	if qfCityFaction(civ) == nil {
		return d
	}
	names := []string{"천상 부유도시", "별빛 원정대 조선소", "행성 차원 관문망", "항성 마력 수확망"}
	desc := []string{"하늘의 부유도시가 행성의 거주 한도와 연구 능력을 늘립니다.", "행성의 차원 항구가 원정대를 더 빠르게 준비합니다.", "행성 전체를 연결하는 관문망이 혼잡을 줄이고 교역 수익을 높입니다.", "별빛을 모으는 마법 결절이 행성 전체에 청정 마력을 공급합니다."}
	if d.Kind >= 0 && d.Kind < len(names) {
		d.Name, d.Desc = names[d.Kind], desc[d.Kind]
	}
	return d
}

func qfCityBuildingBase(civ *CivData, pc RGB, k BKind, level int) *Mesh {
	return buildingMesh(k, civ, pc, level-1)
}

func qfCityBuildingMesh(civ *CivData, pc RGB, env string, kind, level int) *Mesh {
	f := qfCityFaction(civ)
	m := NewMesh()
	m.ZBuf = true
	m.SetMat(MatCut)
	stone := hexc(0x80796c).Mix(f.Pal.Main, .22)
	m.BevelBox(WorldFrame().At(0, 0, .025), .445, .445, .025, .012, stone.Scale(.75), stone)
	add := func(k BKind, width, height, x, y float64) {
		b := colonyFitMesh(qfCityBuildingBase(civ, pc, k, level), width, height)
		b.Transform(func(p V3) V3 { return p.Add(v3(x, y, .05)) })
		m.Append(b)
	}
	if kind == cbHome {
		if level == 1 {
			add(BHouse, .78, 0, 0, 0)
			return m
		}

		add(BHouse, .43, .48+.12*float64(level), -.19, -.17)
		for i, p := range []V3{v3(.2, -.2, 0), v3(-.2, .22, 0), v3(.2, .22, 0)} {
			add(BHouse, .34, .32+.055*float64((i+level)%3), p.X, p.Y)
		}
		if level == 3 {
			add(BTower, .19, .9, .02, .03)
		}
		return m
	}
	if kind == cbPark {
		p := colonyModelPlanet(civ, env)
		for i, at := range []V3{v3(-.22, -.18, .05), v3(.23, -.05, .05), v3(-.08, .24, .05)} {
			b := colonyFitMesh(sfPlantMesh(p.Plant, p.PlantA, p.PlantB, i), .34, .45+.08*float64(level))
			b.Transform(func(v V3) V3 { return v.Add(at) })
			m.Append(b)
		}
		m.Torus(v3(.12, .12, .065), v3(0, 0, 1), .14, .02, 10, 4, stone)
		return m
	}
	k := colonyModelKinds[kind]
	switch kind {
	case cbFactory, cbRecycle:
		k = BBlacksmith
	case cbPower, cbFusion:
		k = BMonastery
	case cbSpaceport, cbTransit:
		k = BMarket
	case cbResearch:
		k = BUniversity
	case cbDefense:
		k = BCastle
	case cbMegaTower:
		k = BUniversity
	case cbArcology, cbWorldFair:
		k = BWonder
	case cbOrbitalLift:
		k = BMarket
	}
	switch kind {
	case cbMegaTower:
		add(k, .65, 2.0, -.07, -.07)
		add(BHouse, .28, .46, .24, .24)
		add(BHouse, .24, .38, -.25, .26)
	case cbArcology:
		add(k, .82, 1.65, 0, 0)
		for _, p := range []V3{v3(-.29, .3, 0), v3(.29, .3, 0)} {
			add(BHouse, .26, .42, p.X, p.Y)
		}
	case cbFusion:
		add(BMonastery, .61, 1.25, 0, 0)
		for i := 0; i < 4; i++ {
			a := math.Pi/4 + float64(i)*math.Pi/2
			add(BMonastery, .2, .54, math.Cos(a)*.4, math.Sin(a)*.4)
		}
	case cbOrbitalLift:
		add(k, .71, 1.72, 0, 0)
		m.SetMat(MatMetal)
		m.Torus(v3(0, 0, 2.05), v3(1, 1, .15), .34, .045, 18, 5, f.Pal.Acc)
		m.Torus(v3(0, 0, 2.05), v3(1, 1, .15), .27, .018, 18, 4, f.Pal.Glow)
		m.GlowDot(f.Pal.Glow, v3(0, 0, 2.05), .16)
	case cbWorldFair:
		add(k, .8, 1.25, 0, 0)
		for i := 0; i < 4; i++ {
			a := math.Pi/4 + float64(i)*math.Pi/2
			m.Flag(math.Cos(a)*.39, math.Sin(a)*.39, .05, .75, pc)
		}
	default:
		add(k, .82, 0, 0, 0)
	}
	return m
}
