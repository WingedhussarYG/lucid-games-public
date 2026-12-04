package main

import "math"

// 일반 게임 지도 묶음: 지형 유형별 자체 생성기(표준, 물, 숲·닫힌 지형, 특수).
// 지도 이름·분류·생성기는 이 프로젝트의 개발판에서 그대로 가져왔다.

func classicMaps() []MapDef {
	return []MapDef{
		// ---- 표준 ----
		{Key: "arabia", Name: "아라비아", Cat: "표준", Biome: bArid, Forest: 0.74,
			Desc: "트인 마른 땅에 작은 숲이 흩어져 있습니다. 가장 기본이 되는 대전 지도."},
		{Key: "arena", Name: "아레나", Cat: "숲·닫힌 지형", Biome: bTemperate, Forest: 0.72,
			Desc: "마을마다 두꺼운 숲 울타리가 둘러 있고 입구가 하나뿐입니다. 느긋한 성장전.",
			Shape: func(c *mapCtx) {
				for i := range c.starts {
					p := c.center(i)
					c.ring(p.X, p.Y, 15, 17.5, TForest, []float64{c.towardCenter(i)}, 3.5)
				}
			}},
		{Key: "blackforest", Name: "블랙 포레스트", Cat: "숲·닫힌 지형", Biome: bTemperate, Forest: 0.5,
			Desc: "빽빽한 숲 사이로 좁은 길만 나 있습니다. 공격로가 적어 수비하기 좋습니다.",
			Shape: func(c *mapCtx) {
				for _, s := range c.starts {
					c.g.carve(s.X+2, s.Y+2, int(c.c), int(c.c), 2)
				}
				np := len(c.starts)
				for i := range c.starts {
					j := (i + 1) % np
					if np > 2 {
						c.g.carve(c.starts[i].X+2, c.starts[i].Y+2, c.starts[j].X+2, c.starts[j].Y+2, 1)
					}
				}
				for y := 0; y < c.n; y++ {
					for x := 0; x < c.n; x++ {
						if x < 3 || y < 3 || x >= c.n-3 || y >= c.n-3 {
							c.set(x, y, TForest)
						}
					}
				}
			}},
		{Key: "goldrush", Name: "골드 러시", Cat: "표준", Biome: bArid, Forest: 0.73,
			Desc: "지도 한가운데 큰 금광이 있습니다. 가운데를 차지하려는 다툼이 벌어집니다.",
			Shape: func(c *mapCtx) {
				c.ring(c.c, c.c, c.sc(0.09), c.sc(0.12), TForest, c.towardAll(), 3)
			},
			Res: func(c *mapCtx) { c.g.cluster(NGold, int(c.c), int(c.c), 30, 800, c.resv) }},
		{Key: "nomad", Name: "유목민", Cat: "특수", Biome: bTemperate, Forest: 0.72, Nomad: true,
			Desc:  "중심 회당 없이 주민만으로 시작합니다. 자리를 골라 마을을 세우세요. 가장자리는 바다입니다.",
			Shape: func(c *mapCtx) { c.edgeSea(c.sc(0.06)) }},
		{Key: "landnomad", Name: "육지 유목민", Cat: "특수", Biome: bArid, Forest: 0.74, Nomad: true,
			Desc: "물 없는 땅에서 중심 회당 없이 시작합니다."},
		{Key: "steppe", Name: "초원", Cat: "표준", Biome: bSteppe, Forest: 0.82,
			Desc: "나무가 드문 넓은 풀밭. 사냥감이 많고 기병이 활약합니다."},
		{Key: "highland", Name: "고원", Cat: "표준", Biome: bTemperate, Forest: 0.7,
			Desc: "굽이진 강이 땅을 가르지만 곳곳의 얕은 여울로 건널 수 있습니다. 높은 바위산이 군데군데 솟아 있습니다.",
			Shape: func(c *mapCtx) {
				defer c.scatterMassifs(2+len(c.starts)/2, 2.2, 3.6, true)
				for k := 0; k < 2; k++ {
					a := c.r.Float64() * math.Pi
					p0, p1 := c.polar(a, c.c*1.5), c.polar(a+math.Pi, c.c*1.5)
					mid := c.polar(a+math.Pi/2, (c.r.Float64()-0.5)*c.sc(0.3))
					c.river([]fpt{p0, mid, p1}, 2.4, 16, TWater)
				}
				for k := 0; k < 3; k++ {
					p := c.polar(c.r.Float64()*2*math.Pi, c.r.Float64()*c.sc(0.3))
					c.blob(p.X, p.Y, c.sc(0.035)+2, TWater, 0.3)
				}
			}},
		{Key: "rivers", Name: "강", Cat: "표준", Biome: bTemperate, Forest: 0.72,
			Desc: "가운데 호수에서 강이 뻗어 나가 플레이어 사이를 가릅니다. 여울로 건너세요.",
			Shape: func(c *mapCtx) {
				for _, a := range c.betweenAngles() {
					c.river([]fpt{c.polar(a, c.sc(0.08)), c.polar(a+0.15, c.sc(0.3)), c.polar(a, c.c*1.5)}, 2.6, 20, TWater)
				}
				c.blob(c.c, c.c, c.sc(0.08), TWater, 0.3)
			}},
		{Key: "riverdivide", Name: "갈라진 강", Cat: "물", Biome: bTemperate, Forest: 0.74,
			Desc: "큰 강 하나가 두 편을 가릅니다. 여울 몇 곳과 강 위의 배가 승부를 가릅니다.",
			Shape: func(c *mapCtx) {
				a := c.divideAngle()
				c.river([]fpt{c.polar(a, c.c*1.5), c.polar(a, c.sc(0.15)), c.polar(a+math.Pi, c.sc(0.15)), c.polar(a+math.Pi, c.c*1.5)}, 4.5, 34, TWater)
			}},
		{Key: "valley", Name: "계곡", Cat: "표준", Biome: bTemperate, Forest: 0.78,
			Desc: "강이 흐르는 골짜기 양옆으로 숲이 긴 등성이를 이룹니다.",
			Shape: func(c *mapCtx) {
				a := c.divideAngle()
				c.river([]fpt{c.polar(a, c.c*1.5), c.polar(a+math.Pi, c.c*1.5)}, 2.2, 18, TWater)
				for _, side := range []float64{-1, 1} {
					off := fpt{math.Cos(a+math.Pi/2) * c.sc(0.12) * side, math.Sin(a+math.Pi/2) * c.sc(0.12) * side}
					p0, p1 := c.polar(a, c.c*1.4), c.polar(a+math.Pi, c.c*1.4)
					c.forestLine(fpt{p0.X + off.X, p0.Y + off.Y}, fpt{p1.X + off.X, p1.Y + off.Y}, 2.5, 3)
					for f := 0.0; f <= 1; f += 0.05 {
						c.raise(p0.X+(p1.X-p0.X)*f+off.X*1.5, p0.Y+(p1.Y-p0.Y)*f+off.Y*1.5, 9, 0.12)
					}
				}
			}},
		{Key: "mountainpass", Name: "산길", Cat: "숲·닫힌 지형", Biome: bTemperate, Forest: 0.76,
			Desc: "플레이어 사이를 높은 산줄기가 막고 좁은 고갯길만 열려 있습니다. 산은 어떤 유닛도 넘지 못합니다.",
			Shape: func(c *mapCtx) {
				for _, a := range c.betweenAngles() {
					c.peakRidge(c.polar(a, c.sc(0.06)), c.polar(a, c.c*1.45), 3, 2, true)
				}
			}},
		{Key: "fortress", Name: "요새", Cat: "숲·닫힌 지형", Biome: bTemperate, Forest: 0.74,
			Desc: "마을마다 숲 성벽이 두르고 문이 셋 있습니다. 근처에 석재가 넉넉합니다.",
			Shape: func(c *mapCtx) {
				for i := range c.starts {
					p := c.center(i)
					t := c.towardCenter(i)
					c.ring(p.X, p.Y, 14, 16.5, TForest, []float64{t, t + 2.1, t - 2.1}, 2.5)
				}
			},
			Res: func(c *mapCtx) { c.perPlayer(NStone, 2, 5, 350, 10, 14) }},
		{Key: "hideout", Name: "은신처", Cat: "숲·닫힌 지형", Biome: bTemperate, Forest: 0.6,
			Desc: "깊은 숲속 빈터에서 시작합니다. 바깥으로 나가는 길은 하나뿐입니다.",
			Shape: func(c *mapCtx) {
				for i := range c.starts {
					p := c.center(i)
					c.ring(p.X, p.Y, 13, 19, TForest, []float64{c.towardCenter(i)}, 2.5)
				}
			}},
		{Key: "lombardia", Name: "롬바르디아", Cat: "숲·닫힌 지형", Biome: bTemperate, Forest: 0.75,
			Desc: "숲으로 감싼 마을들이 가운데 호수를 둘러싸고 있습니다.",
			Shape: func(c *mapCtx) {
				for i := range c.starts {
					p := c.center(i)
					c.ring(p.X, p.Y, 14, 17, TForest, []float64{c.towardCenter(i)}, 3)
				}
				c.blob(c.c, c.c, c.sc(0.09), TWater, 0.3)
			}},
		{Key: "hillfort", Name: "언덕 요새", Cat: "특수", Biome: bTemperate, Forest: 0.74,
			Desc: "가운데 숲으로 둘러싼 언덕에 금과 석재가 모여 있습니다. 언덕 위에서 싸우면 유리합니다.",
			Shape: func(c *mapCtx) {
				c.ring(c.c, c.c, c.sc(0.1), c.sc(0.14), TForest, c.towardAll(), 3)
				c.raise(c.c, c.c, c.sc(0.15), 0.4)
			},
			Res: func(c *mapCtx) {
				c.g.cluster(NGold, int(c.c)-3, int(c.c), 12, 800, c.resv)
				c.g.cluster(NStone, int(c.c)+3, int(c.c), 8, 350, c.resv)
			}},
		{Key: "acropolis", Name: "아크로폴리스", Cat: "특수", Biome: bArid, Forest: 0.78,
			Desc: "가운데 성채 언덕에 유물이 모셔져 있습니다. 네 갈래 길로만 오를 수 있습니다.",
			Shape: func(c *mapCtx) {
				c.blob(c.c, c.c, c.sc(0.12), TDirt, 0.15)
				c.raise(c.c, c.c, c.sc(0.16), 0.45)
				c.ring(c.c, c.c, c.sc(0.12), c.sc(0.15), TForest, []float64{c.a0 + math.Pi/4, c.a0 + 3*math.Pi/4, c.a0 - math.Pi/4, c.a0 - 3*math.Pi/4}, 2.5)
			},
			Res: func(c *mapCtx) {
				for k := 0; k < 2; k++ {
					if x, y, ok := c.g.Map.FreeNear(int(c.c)+k*4-2, int(c.c), false); ok {
						c.g.AddNature(NRelic, x, y, 0)
						c.g.relics++
					}
				}
				c.g.cluster(NStone, int(c.c), int(c.c)+4, 6, 350, c.resv)
			}},
		{Key: "goldenpit", Name: "황금 구덩이", Cat: "특수", Biome: bArid, Forest: 0.76,
			Desc:  "가운데 구덩이에 금이 가득합니다. 넓게 트여 있어 지키기 어렵습니다.",
			Shape: func(c *mapCtx) { c.blob(c.c, c.c, c.sc(0.11), TDirt, 0.2); c.raise(c.c, c.c, c.sc(0.14), -0.2) },
			Res: func(c *mapCtx) {
				for k := 0; k < 4; k++ {
					p := c.polar(c.a0+float64(k)*math.Pi/2+math.Pi/4, c.sc(0.05))
					c.g.cluster(NGold, int(p.X), int(p.Y), 8, 800, c.resv)
				}
			}},
		{Key: "budapest", Name: "부다페스트", Cat: "표준", Biome: bTemperate, Forest: 0.73,
			Desc: "마을마다 뒤쪽에 작은 호수가 있어 물고기를 잡을 수 있습니다.",
			Shape: func(c *mapCtx) {
				for i := range c.starts {
					p := c.center(i)
					a := c.towardCenter(i) + math.Pi
					c.blob(p.X+math.Cos(a)*17, p.Y+math.Sin(a)*17, 5.5, TWater, 0.25)
				}
			},
			Res: func(c *mapCtx) { c.pondFish(4) }},
		{Key: "oasis", Name: "오아시스", Cat: "표준", Biome: bDesert, Forest: 0.86,
			Desc: "사막 한가운데, 마을마다 야자수에 둘러싸인 오아시스가 있습니다.",
			Shape: func(c *mapCtx) {
				for i := range c.starts {
					p := c.center(i)
					a := c.towardCenter(i) + math.Pi*0.75
					q := fpt{p.X + math.Cos(a)*16, p.Y + math.Sin(a)*16}
					c.ring(q.X, q.Y, 5, 8, TForest, []float64{a + math.Pi}, 2.5)
					c.blob(q.X, q.Y, 4.5, TWater, 0.2)
				}
			},
			Res: func(c *mapCtx) { c.pondFish(2) }},
		{Key: "cenotes", Name: "세노테", Cat: "특수", Biome: bTropical, Forest: 0.7,
			Desc: "밀림 곳곳에 깊은 샘(세노테)이 뚫려 있고 마을은 숲으로 둘러싸여 있습니다.",
			Shape: func(c *mapCtx) {
				for i := range c.starts {
					p := c.center(i)
					t := c.towardCenter(i)
					c.ring(p.X, p.Y, 14, 16.5, TForest, []float64{t + 0.8, t - 0.8}, 2.5)
				}
				for k := 0; k < 6+len(c.starts)*2; k++ {
					p := c.polar(c.r.Float64()*2*math.Pi, c.r.Float64()*c.sc(0.42))
					c.blob(p.X, p.Y, 2.5+c.r.Float64()*1.5, TWater, 0.2)
				}
			}},
		{Key: "africanclearing", Name: "아프리카 빈터", Cat: "표준", Biome: bTropical, Forest: 0.78,
			Desc: "둘레를 두꺼운 밀림이 감싼 넓은 빈터. 사냥감이 아주 많습니다.",
			Shape: func(c *mapCtx) {
				nz := newNoise(c.r, 16, 6)
				for y := 0; y < c.n; y++ {
					for x := 0; x < c.n; x++ {
						if math.Hypot(float64(x)-c.c, float64(y)-c.c)/c.c+(nz.at(float64(x), float64(y))-0.5)*0.2 > 0.9 {
							c.set(x, y, TForest)
						}
					}
				}
			},
			Res: func(c *mapCtx) { c.perPlayerSingle(NDeer, 5, 140, 12, 24); c.perPlayerSingle(NBoar, 1, 340, 14, 22) }},
		{Key: "kilimanjaro", Name: "킬리만자로", Cat: "특수", Biome: bTropical, Forest: 0.76,
			Desc: "한가운데 눈 덮인 큰 산이 솟아 있고 밀림이 산기슭을 둘러쌉니다. 산꼭대기는 오를 수 없습니다.",
			Shape: func(c *mapCtx) {
				c.blob(c.c, c.c, c.sc(0.12), TSnow, 0.2)
				c.ring(c.c, c.c, c.sc(0.12), c.sc(0.17), TForest, c.towardAll(), 3)
				c.peakMassif(c.c, c.c, c.sc(0.06), false)
				c.raise(c.c, c.c, c.sc(0.16), 0.25)
			},
			Res: func(c *mapCtx) {
				p := c.polar(c.a0+math.Pi/4, c.sc(0.095))
				c.g.cluster(NGold, int(p.X), int(p.Y), 8, 800, c.resv)
				p = c.polar(c.a0+math.Pi*5/4, c.sc(0.095))
				c.g.cluster(NStone, int(p.X), int(p.Y), 6, 350, c.resv)
			}},
		{Key: "mongolia", Name: "몽골", Cat: "표준", Biome: bSteppe, Forest: 0.86,
			Desc: "바위투성이 초원. 나무가 매우 귀하고 석재가 넉넉합니다.",
			Shape: func(c *mapCtx) {
				nz := newNoise(c.r, 16, 5)
				for y := 0; y < c.n; y++ {
					for x := 0; x < c.n; x++ {
						if nz.at(float64(x), float64(y)) > 0.66 && c.at(x, y) != TForest {
							c.set(x, y, TDirt)
						}
					}
				}
			},
			Res: func(c *mapCtx) { c.perPlayer(NStone, 1, 6, 350, 14, 22) }},
		{Key: "yucatan", Name: "유카탄", Cat: "표준", Biome: bTropical, Forest: 0.64,
			Desc: "밀림 덩어리가 많은 해안 지도. 한쪽은 바다이며 사냥감이 많습니다.",
			Shape: func(c *mapCtx) {
				nz := newNoise(c.r, 16, 6)
				for y := 0; y < c.n; y++ {
					for x := 0; x < c.n; x++ {
						if float64(x+y)/float64(2*c.n)+(nz.at(float64(x), float64(y))-0.5)*0.08 > 0.93 {
							c.set(x, y, TWater)
						}
					}
				}
			},
			Res: func(c *mapCtx) { c.perPlayerSingle(NDeer, 3, 140, 12, 24) }},
		{Key: "atacama", Name: "아타카마", Cat: "표준", Biome: bDesert, Forest: 0.9,
			Desc: "비가 거의 오지 않는 사막. 나무는 귀하지만 금과 석재가 많습니다.",
			Res:  func(c *mapCtx) { c.perPlayer(NGold, 1, 5, 800, 14, 22); c.perPlayer(NStone, 1, 4, 350, 14, 22) }},
		{Key: "ghostlake", Name: "유령 호수", Cat: "특수", Biome: bTemperate, Forest: 0.75,
			Desc: "꽁꽁 언 호수가 지도 가운데를 차지합니다. 얼음 위로 걸어서 건널 수 있습니다.",
			Shape: func(c *mapCtx) {
				c.blob(c.c, c.c, c.sc(0.17), TSnow, 0.15)
				for _, a := range c.betweenAngles() {
					c.forestLine(c.polar(a, c.sc(0.22)), c.polar(a, c.c*1.45), 2.5, 0)
				}
			}},
		{Key: "frigidlake", Name: "얼어붙은 호수", Cat: "물", Biome: bSnow, Forest: 0.72,
			Desc:  "눈 덮인 땅 한가운데 넓은 얕은 호수. 얼음처럼 걸어서 건널 수 있습니다.",
			Shape: func(c *mapCtx) { c.blob(c.c, c.c, c.sc(0.16), TShallow, 0.25) }},
		{Key: "fourlakes", Name: "네 호수", Cat: "물", Biome: bTemperate, Forest: 0.73,
			Desc: "플레이어 사이에 호수 네 개가 있어 물과 땅을 함께 다뤄야 합니다.",
			Shape: func(c *mapCtx) {
				for k := 0; k < 4; k++ {
					p := c.polar(c.a0+math.Pi/4+float64(k)*math.Pi/2, c.sc(0.24))
					c.blob(p.X, p.Y, c.sc(0.075), TWater, 0.3)
				}
			}},
		{Key: "craterlake", Name: "분화구 호수", Cat: "물", Biome: bTemperate, Forest: 0.75,
			Desc: "가운데 분화구 호수를 숲 둘레가 감싸고 있습니다.",
			Shape: func(c *mapCtx) {
				c.blob(c.c, c.c, c.sc(0.13), TWater, 0.2)
				c.ring(c.c, c.c, c.sc(0.16), c.sc(0.21), TForest, c.towardAll(), 3)
			}},
		{Key: "alpinelakes", Name: "알프스 호수", Cat: "물", Biome: bSnow, Forest: 0.7,
			Desc: "눈 덮인 산골에 작은 호수가 여럿 흩어져 있고 호수 사이로 높은 봉우리가 솟아 있습니다.",
			Shape: func(c *mapCtx) {
				defer c.scatterMassifs(3+len(c.starts)/2, 2.5, 4.2, true)
				for k := 0; k < 5+len(c.starts); k++ {
					p := c.polar(c.r.Float64()*2*math.Pi, c.r.Float64()*c.sc(0.4))
					c.blob(p.X, p.Y, 4+c.r.Float64()*3, TWater, 0.3)
				}
			}},
		{Key: "randommap", Name: "무작위 지도", Cat: "특수", Desc: "물이 적은 지도 가운데 하나를 무작위로 고릅니다."},
		{Key: "randomwater", Name: "무작위 물 지도", Cat: "특수", Desc: "물 지도 가운데 하나를 무작위로 고릅니다."},
		{Key: "randomreal", Name: "무작위 실제 지형", Cat: "특수", Desc: "실제 지형 지도 가운데 하나를 무작위로 고릅니다."},

		// ---- 물 ----
		{Key: "islands", Name: "섬", Cat: "물", Biome: bTemperate, Forest: 0.66, Naval: true, Island: true,
			Desc: "플레이어마다 섬 하나. 배를 만들어 바다를 건너야 합니다.",
			Shape: func(c *mapCtx) {
				c.fill(TWater)
				for i := range c.starts {
					p := c.center(i)
					c.blob(p.X, p.Y, c.sc(0.17), TGrass, 0.3)
				}
				for k := 0; k < len(c.starts); k++ {
					p := c.polar(c.r.Float64()*2*math.Pi, c.r.Float64()*c.sc(0.18))
					c.blob(p.X, p.Y, c.sc(0.06), TGrass2, 0.3)
				}
				c.reForest(0.7)
			}},
		{Key: "teamislands", Name: "팀 섬", Cat: "물", Biome: bTemperate, Forest: 0.68, Naval: true, Island: true,
			Desc: "같은 편끼리 큰 섬 하나를 나눠 씁니다.",
			Shape: func(c *mapCtx) {
				c.fill(TWater)
				teams := map[int][]int{}
				for _, i := range c.order {
					t := teamOf(c.g.P[i])
					teams[t] = append(teams[t], i)
				}
				for _, mem := range teams {
					for k, i := range mem {
						p := c.center(i)
						c.blob(p.X, p.Y, c.sc(0.16), TGrass, 0.25)
						if k > 0 {
							q := c.center(mem[k-1])
							for f := 0.0; f <= 1; f += 0.02 {
								c.stamp(p.X+(q.X-p.X)*f, p.Y+(q.Y-p.Y)*f, c.sc(0.1), TGrass, nil)
							}
						}
					}
				}
				for k := 0; k < 3; k++ {
					p := c.polar(c.r.Float64()*2*math.Pi, c.r.Float64()*c.sc(0.15))
					c.blob(p.X, p.Y, c.sc(0.05), TGrass2, 0.3)
				}
				c.reForest(0.7)
			}},
		{Key: "archipelago", Name: "군도", Cat: "물", Biome: bTemperate, Forest: 0.68, Naval: true, Island: true,
			Desc: "작은 섬이 수없이 흩어진 바다. 섬을 건너다니며 자원을 모아야 합니다.",
			Shape: func(c *mapCtx) {
				c.fill(TWater)
				for i := range c.starts {
					p := c.center(i)
					c.blob(p.X, p.Y, math.Max(14, c.sc(0.12)), TGrass, 0.25)
				}
				for k := 0; k < 10+c.n/12; k++ {
					p := fpt{c.r.Float64() * float64(c.n), c.r.Float64() * float64(c.n)}
					c.blob(p.X, p.Y, 3+c.r.Float64()*c.sc(0.04), TGrass2, 0.35)
				}
				c.reForest(0.7)
			}},
		{Key: "migration", Name: "이주", Cat: "물", Biome: bTropical, Forest: 0.7, Naval: true, Island: true, Rad: 0.42,
			Desc: "가장자리의 작은 섬에서 시작해 자원이 많은 가운데 대륙으로 건너가야 합니다.",
			Shape: func(c *mapCtx) {
				c.fill(TWater)
				c.blob(c.c, c.c, c.sc(0.27), TGrass, 0.25)
				for i := range c.starts {
					p := c.center(i)
					c.blob(p.X, p.Y, math.Max(14, c.sc(0.1)), TGrass2, 0.2)
				}
				c.reForest(0.68)
			},
			Res: func(c *mapCtx) {
				for k := 0; k < 3+len(c.starts); k++ {
					p := c.polar(c.r.Float64()*2*math.Pi, c.r.Float64()*c.sc(0.2))
					c.g.cluster(NGold, int(p.X), int(p.Y), 5, 800, c.resv)
				}
			}},
		{Key: "mediterranean", Name: "지중해", Cat: "물", Biome: bTemperate, Forest: 0.7,
			Desc: "가운데 내해를 땅이 둘러싸고 있습니다. 땅과 바다 모두에서 싸웁니다.",
			Shape: func(c *mapCtx) {
				lake := newNoise(c.r, 16, 12)
				for y := 0; y < c.n; y++ {
					for x := 0; x < c.n; x++ {
						dc := math.Hypot(float64(x)-c.c, float64(y)-c.c) / c.c
						if lake.at(float64(x), float64(y))*0.25+dc < 0.44 {
							c.set(x, y, TWater)
						}
					}
				}
			}},
		{Key: "baltic", Name: "발트해", Cat: "물", Biome: bTemperate, Forest: 0.68,
			Desc: "넓은 내해와 깊은 만이 땅을 파고듭니다. 바다를 쥔 쪽이 유리합니다.",
			Shape: func(c *mapCtx) {
				c.blob(c.c, c.c, c.sc(0.26), TWater, 0.35)
				for _, a := range c.betweenAngles() {
					c.river([]fpt{c.polar(a, c.sc(0.2)), c.polar(a, c.sc(0.38))}, 3.5, 0, TWater)
				}
			}},
		{Key: "coastal", Name: "해안", Cat: "물", Biome: bTemperate, Forest: 0.72,
			Desc:  "지도 둘레가 바다입니다. 땅 싸움과 바닷가 고기잡이를 함께 합니다.",
			Shape: func(c *mapCtx) { c.edgeSea(c.sc(0.09)) }},
		{Key: "continental", Name: "대륙", Cat: "물", Biome: bTemperate, Forest: 0.72, Rad: 0.32,
			Desc:  "큰 대륙 하나를 바다가 둘러쌉니다. 바다를 차지하면 해안을 위협할 수 있습니다.",
			Shape: func(c *mapCtx) { c.outerSea(0.82) }},
		{Key: "lakes", Name: "호수", Cat: "물", Biome: bTemperate, Forest: 0.7,
			Desc: "크고 작은 호수가 흩어져 있습니다.",
			Shape: func(c *mapCtx) {
				lake := newNoise(c.r, 16, 12)
				for y := 0; y < c.n; y++ {
					for x := 0; x < c.n; x++ {
						if lake.at(float64(x), float64(y)) > 0.72 {
							c.set(x, y, TWater)
						}
					}
				}
			}},
		{Key: "scandinavia", Name: "스칸디나비아", Cat: "물", Biome: bSnow, Forest: 0.66,
			Desc: "눈 덮인 침엽수림 사이로 가운데 바다와 피오르가 파고듭니다.",
			Shape: func(c *mapCtx) {
				c.blob(c.c, c.c, c.sc(0.2), TWater, 0.3)
				for _, a := range c.betweenAngles() {
					c.river([]fpt{c.polar(a, c.sc(0.15)), c.polar(a+0.2, c.sc(0.3)), c.polar(a, c.sc(0.42))}, 2.6, 0, TWater)
				}
			}},
		{Key: "saltmarsh", Name: "소금 늪", Cat: "물", Biome: bTemperate, Forest: 0.74,
			Desc: "얕은 물웅덩이와 갈대밭이 가득한 늪지. 얕은 물은 걸어서 건널 수 있습니다.",
			Shape: func(c *mapCtx) {
				nz := newNoise(c.r, 16, 9)
				nz2 := newNoise(c.r, 16, 3.3)
				for y := 0; y < c.n; y++ {
					for x := 0; x < c.n; x++ {
						v := nz.at(float64(x), float64(y))*0.65 + nz2.at(float64(x), float64(y))*0.35
						if v > 0.72 {
							c.set(x, y, TWater)
						} else if v > 0.6 {
							c.set(x, y, TShallow)
						}
					}
				}
			}},
		{Key: "bogislands", Name: "늪 섬", Cat: "물", Biome: bTemperate, Forest: 0.68, Island: true,
			Desc: "섬들 사이가 모두 얕은 물이라 걸어서 건널 수 있습니다. 깊은 물웅덩이엔 물고기가 많습니다.",
			Shape: func(c *mapCtx) {
				c.fill(TShallow)
				for i := range c.starts {
					p := c.center(i)
					c.blob(p.X, p.Y, c.sc(0.15), TGrass, 0.3)
				}
				for k := 0; k < 4+len(c.starts); k++ {
					p := c.polar(c.r.Float64()*2*math.Pi, c.r.Float64()*c.sc(0.42))
					c.blob(p.X, p.Y, c.sc(0.05), TGrass2, 0.3)
				}
				for k := 0; k < 4+len(c.starts); k++ {
					p := c.polar(c.r.Float64()*2*math.Pi, c.r.Float64()*c.sc(0.42))
					c.blob(p.X, p.Y, 3, TWater, 0.2)
				}
				c.reForest(0.7)
			}},
		{Key: "pacificislands", Name: "태평양 섬", Cat: "물", Biome: bTropical, Forest: 0.68, Island: true,
			Desc: "야자수 섬들이 얕은 모래톱(여울)으로 이어져 있습니다.",
			Shape: func(c *mapCtx) {
				c.fill(TWater)
				np := len(c.order)
				for k, i := range c.order {
					p := c.center(i)
					c.blob(p.X, p.Y, c.sc(0.15), TGrass, 0.25)
					q := c.center(c.order[(k+1)%np])
					if np > 1 {
						c.river([]fpt{p, q}, 2.2, 0, TShallow)
					}
				}
				c.blob(c.c, c.c, c.sc(0.07), TGrass2, 0.3)
				c.reForest(0.7)
			}},
		{Key: "sandbank", Name: "모래톱", Cat: "물", Biome: bTemperate, Forest: 0.72,
			Desc: "두 땅 사이를 바다가 가르고, 가운데 넓은 모래톱으로만 걸어서 건널 수 있습니다.",
			Shape: func(c *mapCtx) {
				a := c.divideAngle()
				c.river([]fpt{c.polar(a, c.c*1.5), c.polar(a+math.Pi, c.c*1.5)}, c.sc(0.06), 0, TWater)
				c.stamp(c.c, c.c, c.sc(0.12), TShallow, func(t Terrain) bool { return t == TWater })
			}},
	}
}
