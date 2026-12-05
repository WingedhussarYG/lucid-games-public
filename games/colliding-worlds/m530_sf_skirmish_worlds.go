package main

type skirmishWorld struct{ key, name, desc, palette string }

var skirmishWorlds = []skirmishWorld{
	{"p_fogarof", "안개둑 산성", "외곽에서 자원을 확보하고 중앙 지역의 통로를 연결할 수 있습니다.", "e_temperate"},
	{"p_supidar", "구릿빛 참호", "외곽에서 자원을 확보하고 중앙 지역의 통로를 연결할 수 있습니다.", "p_zurimad"},
	{"p_tegokeb", "연무 공업지구", "넓은 공터와 좁은 접근로가 번갈아 나타납니다.", "p_naruvit"},
	{"p_gabosil", "풍혈 계곡", "넓은 공터와 좁은 접근로가 번갈아 나타납니다.", "p_naruvit"},
	{"p_buturov", "물결문 항구", "넓은 공터와 좁은 접근로가 번갈아 나타납니다.", "e_temperate"},
	{"p_fepesep", "적갈빛 연안", "외곽에서 자원을 확보하고 중앙 지역의 통로를 연결할 수 있습니다.", "p_veronad"},
	{"p_kolari", "서울 시가지", "외곽에서 자원을 확보하고 중앙 지역의 통로를 연결할 수 있습니다.", "e_temperate"},
	{"p_podugap", "눈매듭 고개", "외곽에서 자원을 확보하고 중앙 지역의 통로를 연결할 수 있습니다.", "e_ice"},
	{wolfKey, "겨울 늑대들의 도시", "반쯤 언 강줄기가 그물처럼 땅을 나누고, 가운데 언덕의 석조 요새를 해자가 두릅니다. 동쪽은 열린 바다입니다.", "e_ice"},
}

func skirmishPlanets(base []*Planet) []*Planet {
	var out []*Planet
	for _, w := range skirmishWorlds {
		for _, theme := range base {
			if theme.Key != w.palette {
				continue
			}
			p := *theme
			p.Key, p.Name, p.Desc, p.Cat, p.Base = w.key, w.name, w.desc, "다른 행성", "arabia"
			switch w.key {
			case "p_tegokeb", "p_gabosil":
				p.PlantName = "석영 결정"
				p.PlantA, p.PlantB = hexc(0x79eb41), hexc(0x22583d)
				p.Pal[TDirt] = [2]RGB{hexc(0x595a57), hexc(0x393838)}
				p.Pal[TGrass] = [2]RGB{hexc(0x8b6e54), hexc(0x685044)}
				p.Pal[TForest] = [2]RGB{hexc(0x74813a), hexc(0x404f26)}
				p.Pal[TSand] = [2]RGB{hexc(0x2a2330), hexc(0x151620)}
			case "p_kolari":
				p.Pal[TDirt] = [2]RGB{hexc(0x555b62), hexc(0x363c42)}
				p.Pal[TGrass2] = [2]RGB{hexc(0xb4b1a4), hexc(0x96958a)}
				p.Plant = plBroad
			case "p_fepesep":
				p.Pal[TGrass] = [2]RGB{hexc(0xaa8644), hexc(0x83713a)}
				p.Pal[TDirt] = [2]RGB{hexc(0xa05332), hexc(0x823d23)}
				p.Plant = plThorn
				redcoastPalette251(&p)
			case "p_fogarof":
				p.Pal[TSand] = [2]RGB{hexc(0xaba887), hexc(0x89866e)}
				p.Plant = plConifer
				p.Pal[TGrass2] = [2]RGB{hexc(0x838477), hexc(0x62695e)}
			case "p_podugap":
				p.Pal[TGrass2] = [2]RGB{hexc(0x959fae), hexc(0x697887)}
				p.Pal[TDirt] = [2]RGB{hexc(0x778694), hexc(0x586573)}
				frostwardPalette251(&p)
			case wolfKey:
				wolfPalette(&p)
			}
			out = append(out, &p)
			break
		}
	}
	return out
}
func namedSkirmish(key string) bool {
	for _, w := range skirmishWorlds {
		if w.key == key {
			return true
		}
	}
	return false
}
func pesoselSkirmish(key string) bool { return key == "p_tegokeb" || key == "p_gabosil" }
