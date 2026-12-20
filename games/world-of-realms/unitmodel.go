package main

import "math"

// 유닛 세부 모형: 관절이 있는 사람, 탈것, 공성 무기, 배.
// 좌표: +x 앞, +y 왼쪽, +z 위. 1 = 지도 한 칸.

type humanPose struct {
	walk   float64 // -1~1 다리 흔들기
	attack float64 // 0~1 무기 휘두르기(0 들어 올림, 1 내려침)
	sit    bool    // 말 위
	fight  bool    // 공격·채집 동작 중(아니면 무기를 내려 든 쉬는 자세)
}

func ternRGB(c bool, a, b RGB) RGB {
	if c {
		return a
	}
	return b
}

// 문명 양식별 머리색
func hairOf(st *ArtStyle) RGB {
	switch st.Key {
	case "nordic":
		return hexc(0xc8a060)
	case "west", "central", "easteu":
		return hexc(0x6a4a2a)
	case "roman", "med", "caucasus":
		return hexc(0x3a2a1a)
	}
	return hexc(0x1e1a16)
}

func beardOf(st *ArtStyle) bool {
	switch st.Key {
	case "nordic", "mideast", "steppe", "caucasus", "easteu", "central":
		return true
	}
	return false
}

// limb은 두 관절 사이 팔다리(끝이 살짝 가늘다)
func (m *Mesh) limb(a, b V3, r0, r1 float64, c RGB) {
	if hdModels {
		// 근육처럼 가운데가 불룩하고 관절 쪽이 가는 팔다리
		ax := b.Sub(a)
		mid := (r0*0.6 + r1*0.4) * 1.14
		m.LatheAxis(a, ax, ax.Len(), [][2]float64{{0, r0 * 0.92}, {0.32, mid}, {0.75, r1 * 1.02}, {1, r1 * 0.86}}, 10, c, true)
		return
	}
	m.Rod(a, b, r0, r1, 6, c)
}

func humanMesh(m *Mesh, st *ArtStyle, l Look, pc RGB, base V3, pose humanPose) {
	s := l.Scale
	if s == 0 {
		s = 1
	}
	P := func(x, y, z float64) V3 { return base.Add(v3(x*s, y*s, z*s)) }
	skin := st.Skin
	if l.HasPnt {
		skin = skin.Mix(l.Paint, 0.55)
	}
	cloth := pc.Mix(st.Cloth, 0.22)
	cd := clergyFor(st, l) // 종교인 모습(clergy.go)
	if cd.paint != (RGB{}) {
		skin = skin.Mix(cd.paint, 0.55)
	}
	lr, hs, tw := 1.0, 1.0, 1.0 // 팔다리 굵기, 머리 크기, 몸통 너비
	if hdModels {
		// 4.8: 막대 풍선 같던 굵은 팔다리·큰 머리를 사람 비례로(팔다리는 body.go 단면표가 정한다)
		lr, hs, tw = 1.0, 1.05, 1.06
		cloth = pc.Mix(st.Cloth, 0.38) // 플레이어 색은 조금 줄이고 문명 옷감 색을 살린다
	}
	metal := st.Metal
	mail := metal.Scale(0.82)
	pants := st.Pants
	boots := hexc(0x3a2a1c)
	leather := hexc(0x6a4a2c)
	// 고대 문명 복식(ancient_dress.go): 문명 옷 색이 주인, 플레이어 색은 띠·단에만
	ad, anc := ancDressOf(st.Civ)
	if anc && l.Robe {
		anc = false
	}
	ad = ad.bodyFor(l)
	if anc {
		if ad.skin != (RGB{}) {
			skin = ad.skin
			if l.HasPnt {
				skin = skin.Mix(l.Paint, 0.55)
			}
		}
		cloth = ad.cloth.Mix(pc, 0.12)
		pants = ad.legs(skin)
	}
	armored := l.Armor > 0.5
	body := cloth
	if armored {
		body = metal
	} else if l.Armor > 0.2 {
		body = mail
	}
	if l.Bare {
		body = skin
	}
	var bodyMat Mat
	if anc {
		body, bodyMat = ad.chest(l, skin, metal, cloth)
	}
	// 문명권 복식(costume.go)
	cos := cNone
	if !l.Robe && !l.Bare && l.Weapon != WTool && l.Weapon != WNone && !anc {
		cos = costumeOf(st)
	}
	coat := coatColor(cos, st, pc)
	// 동북아 복식은 쇠 팔다리·어깨 구슬 없이 천 겉감·미늘로 그린다(eastasia_look.go)
	metalLimbs := armored && l.EA == eaNone
	feet := boots
	if l.Suit {
		boots, feet, leather = hexc(0xb4b8be), hexc(0x8a8e94), hexc(0x4a4e56) // 우주복: 흰 장화·잿빛 띠
	}
	if l.EA != eaNone && cos != cNone {
		coat = eaCoat(l.EA, st, pc, l.Armor > 0.2)
		boots, feet = eaBoots(l)
	}
	clothArmor := false // 갑옷이 천 겉감 안에 있다(두정갑·칠타 등)
	chestMetal := false // 가슴은 쇠(한 찰갑)
	switch cos {
	case cDujeong, cChilta, cQuilt:
		body, clothArmor = coat, true
	case cHan:
		body, clothArmor = coat, true
		if l.Armor > 0.2 {
			body, chestMetal = lamFor60(l, eaHan, st), true
		}
	case cJapan:
		if l.Armor > 0.2 || l.EA != eaNone {
			body, clothArmor = coat, true
		}
	case cKaftan, cAndes, cAfrica:
		if !armored {
			body, clothArmor = coat, true
		}
	case cSteppe:
		if !armored {
			body, clothArmor = coat, true
		} else {
			body = hexc(0x5a4030).Mix(metal, 0.35)
		}
	}
	sw := pose.walk
	// ---- 다리 ----
	hipZ := 0.33
	if pose.sit {
		hipZ = 0
		for _, d := range []float64{-1, 1} {
			m.Begin(1)
			m.SetMat(MatCloth)
			knee := P(0.1, d*0.1, -0.06)
			foot := P(0.06, d*0.11, -0.22)
			if hdModels {
				// 말 옆구리를 감싸 벌린 다리(무릎은 앞, 발은 등자에)
				knee, foot = P(0.085, d*0.142, -0.07), P(0.03, d*0.148, -0.235)
				thighMesh(m, P(0, d*0.05, 0.01), knee, s, pants)
				m.SetMat(MatFlat)
				shin := ternRGB(metalLimbs, metal.Scale(0.9), boots)
				if metalLimbs {
					m.SetMat(MatMetal)
				}
				shinMesh(m, knee, foot, s*1.06, shin)
				shoeMesh(m, foot, foot.Z-0.02*s, s, ternRGB(metalLimbs, metal.Scale(0.85), feet), v3(1, 0, 0), false)
				continue
			}
			m.limb(P(0, d*0.045, 0.01), knee, 0.034, 0.03, pants)
			m.SetMat(MatFlat)
			m.limb(knee, foot, 0.03, 0.026, boots)
		}
	} else if (!l.Robe || cd.short) && hdModels {
		if cd.short {
			pants, boots, feet = skin, skin, hexc(0x8a6a44) // 맨다리·샌들
		}
		for _, d := range []float64{-1, 1} {
			a := sw * 0.42 * d
			hip := P(0, d*0.046, hipZ)
			bend := math.Max(0, -a) * 0.6
			knee := P(math.Sin(a)*0.165, d*0.05, hipZ-math.Cos(a)*0.165)
			ankle := knee.Add(v3(math.Sin(a-bend)*0.15*s, d*0.002*s, -math.Cos(a-bend)*0.15*s))
			if ankle.Z < base.Z+0.02*s {
				ankle.Z = base.Z + 0.02*s
			}
			m.Begin(1)
			m.SetMat(MatCloth)
			thighMesh(m, hip, knee, s, pants)
			shin := ternRGB(metalLimbs, metal.Scale(0.9), boots)
			if anc {
				shin, feet = ad.shinFeet(l, skin, metal)
			}
			switch {
			case metalLimbs:
				// 정강이 판(그리브)과 무릎 덮개
				m.SetMat(MatMetal)
				shinMesh(m, knee, ankle, s*1.1, shin)
				fw := v3(1, 0, 0)
				m.Ellipsoid(knee.Add(fw.Mul(0.004*s)).Add(v3(0, 0, 0.022*s)), knee.Add(fw.Mul(0.012*s)).Add(v3(0, 0, -0.022*s)), 0.03*s, 9, metal)
			case anc && (shin == skin || shin == pants):
				m.SetMat(ternM(shin == skin, MatSkin, MatCloth))
				shinMesh(m, knee, ankle, s, shin)
			case cd.short:
				m.SetMat(MatSkin)
				shinMesh(m, knee, ankle, s, skin)
			default:
				// 바지 정강이 + 종아리 중간까지 오는 장화(접어 내린 목)
				shinMesh(m, knee, ankle, s, pants)
				m.SetMat(MatFlat)
				bootMesh(m, knee, ankle, 0.34, s, shin)
			}
			if anc && ad.body == abKeiko {
				// 무릎 아래를 묶은 끈
				cuffRing(m, knee, ankle, 0.12, 0.012*s, 0.028*s, ad.trim)
			}
			m.SetMat(ternM(metalLimbs, MatMetal, MatFlat))
			shoeMesh(m, ankle, base.Z, s, ternRGB(metalLimbs, metal.Scale(0.85), feet), v3(1, d*0.08, 0), anc && ad.upturn)
		}
	} else if !l.Robe || cd.short {
		for _, d := range []float64{-1, 1} {
			a := sw * 0.42 * d
			hip := P(0, d*0.045, hipZ)
			bend := math.Max(0, -a) * 0.6
			knee := P(math.Sin(a)*0.165, d*0.048, hipZ-math.Cos(a)*0.165)
			ankle := knee.Add(v3(math.Sin(a-bend)*0.15*s, 0, -math.Cos(a-bend)*0.15*s))
			if ankle.Z < base.Z+0.02*s {
				ankle.Z = base.Z + 0.02*s
			}
			m.Begin(1)
			m.SetMat(MatCloth)
			m.limb(hip, knee, 0.036*s*lr, 0.031*s*lr, pants)
			m.SetMat(MatFlat)
			shin := ternRGB(metalLimbs, metal.Scale(0.9), boots)
			if anc {
				shin, feet = ad.shinFeet(l, skin, metal)
				if ad.body == abKeiko {
					// 무릎 아래를 묶은 끈
					m.Rod(knee.Add(v3(0, -0.033*s, -0.02*s)), knee.Add(v3(0, 0.033*s, -0.02*s)), 0.006*s, 0.006*s, 3, ad.trim)
				}
			}
			m.limb(knee, ankle, 0.031*s*lr, 0.028*s*lr, shin)
			if hdModels && (!anc || shin != skin) {
				hdBootCuff(m, knee, ankle, s*lr, ternRGB(metalLimbs, metal, shin))
			}
			// 발
			if anc && ad.upturn {
				// 히타이트: 코가 위로 말린 신
				m.Ellipsoid(v3(ankle.X-0.02*s, ankle.Y, base.Z+0.018*s), v3(ankle.X+0.05*s, ankle.Y, base.Z+0.014*s), 0.024*s*lr, 8, feet)
				m.Rod(v3(ankle.X+0.045*s, ankle.Y, base.Z+0.014*s), v3(ankle.X+0.075*s, ankle.Y, base.Z+0.05*s), 0.012*s, 0.004*s, 4, feet)
			} else if hdModels {
				m.Ellipsoid(v3(ankle.X-0.02*s, ankle.Y, base.Z+0.018*s), v3(ankle.X+0.06*s, ankle.Y, base.Z+0.014*s), 0.024*s*lr, 8, feet)
			} else {
				m.Box(ankle.X-0.025*s, ankle.Y-0.022*s, base.Z, ankle.X+0.05*s, ankle.Y+0.022*s, ankle.Z+0.012*s, feet.Scale(0.85), feet)
			}
		}
	}
	// ---- 몸통 ----
	torso0 := len(m.Parts)
	m.Begin(1)
	waist := P(0, 0, hipZ+0.05)
	if l.Robe {
		// 수도복: 바닥까지 내려오는 긴 옷
		robe := st.Cloth.Mix(hexc(0x8a6a44), 0.55)
		if l.Weapon == WMace {
			robe = hexc(0x5a2a2a)
		}
		if cd.ok {
			robe = cd.robe
		}
		m.SetMat(MatCloth)
		if hdModels && cd.ok {
			robeRings := []ring{
				{0, 0.108 * s, 0.108 * s, 0, 0, 0.07},
				{0.2, 0.098 * s, 0.098 * s, 0, 0, 0.06},
				{0.45, 0.082 * s, 0.082 * s, 0, 0, 0.035},
				{0.62, 0.071 * s, 0.071 * s, 0, 0, 0.01},
				{0.68, 0.069 * s, 0.069 * s, 0, 0, 0},
				{0.85, 0.08 * s, 0.08 * s, 0.003 * s, 0, 0},
				{0.95, 0.072 * s, 0.072 * s, 0, 0, 0},
				{1, 0.04 * s, 0.04 * s, 0, 0, 0},
			}
			clergyRobe(m, cd, base, s, (hipZ+0.3)*s, robeRings, skin, pc, tw, hipZ+0.04)
		} else if hdModels {
			// 바닥에서 주름지며 퍼지는 수도복과 허리 끈(늘어진 끝)
			robeRings := []ring{
				{0, 0.108 * s, 0.108 * s, 0, 0, 0.07},
				{0.2, 0.098 * s, 0.098 * s, 0, 0, 0.06},
				{0.45, 0.082 * s, 0.082 * s, 0, 0, 0.035},
				{0.62, 0.071 * s, 0.071 * s, 0, 0, 0.01},
				{0.68, 0.069 * s, 0.069 * s, 0, 0, 0},
				{0.85, 0.08 * s, 0.08 * s, 0.003 * s, 0, 0},
				{0.95, 0.072 * s, 0.072 * s, 0, 0, 0},
				{1, 0.04 * s, 0.04 * s, 0, 0, 0},
			}
			m.Loft(v3(base.X, base.Y, base.Z+0.004*s), v3(0, 0, 1), v3(1, 0, 0), (hipZ+0.3)*s, robeRings, 28, 7, robe, true)
			m.SetMat(MatFlat)
			rope := hexc(0xd8c898)
			m.Lathe(base.X, base.Y, waist.Z-0.004*s, 0.012*s, [][2]float64{{0, 0.079 * s}, {1, 0.078 * s}}, 16, rope, false)
			k0 := base.Add(v3(0.06*s, 0.035*s, (hipZ+0.05)*s))
			m.Rod(k0, k0.Add(v3(0.01*s, 0.004*s, -0.16*s)), 0.005*s, 0.005*s, 4, rope)
			m.Sphere(k0.X+0.01*s, k0.Y+0.004*s, k0.Z-0.16*s, 0.008*s, 5, rope)
		} else {
			m.Lathe(base.X, base.Y, base.Z+0.005, (hipZ+0.3)*s, [][2]float64{{0, 0.105 * s}, {0.35, 0.085 * s}, {0.7, 0.07 * s}, {0.92, 0.08 * s}, {1, 0.05 * s}}, 10, robe, true)
			m.SetMat(MatFlat)
			m.Lathe(base.X, base.Y, waist.Z, 0.018*s, [][2]float64{{0, 0.074 * s}, {1, 0.074 * s}}, 10, hexc(0xc8b080), false)
		}
		body = robe
		if cd.upper != (RGB{}) {
			body = cd.upper // 윗몸 옷(흰 중백의 등): 가슴 곡면과 소매 빛깔
		}
		if cd.bare {
			body = skin
		}
	} else if !l.Suit {
		// 튜닉 자락(허리~허벅지). 몸에 붙는 우주복은 자락이 없다
		if l.Armor > 0.2 && !l.Bare {
			m.SetMat(ternM(hdModels, MatMail, MatMetal))
		} else {
			m.SetMat(MatCloth)
		}
		skirt := cloth
		if l.Armor > 0.2 && !l.Bare {
			skirt = mail
		}
		if l.Bare {
			skirt = pants.Mix(hexc(0x8a6a3a), 0.4)
		}
		// 정밀 모형: 허벅지를 감싸도록 넓고, 아래 단이 주름지며 퍼지는 자락
		// 걸을 때는 앞뒤로 벌린 다리를 감싸도록 자락 아래쪽을 앞뒤로 넓힌다
		sway := math.Abs(sw) * 0.036
		skirtRings := func(r0, r1, r2, r3, fold float64) []ring {
			return []ring{{0, (r0 + sway) * s, r0 * s, 0, 0, fold}, {0.3, (r1 + sway*0.6) * s, r1 * s, 0, 0, fold * 0.55}, {0.65, (r2 + sway*0.15) * s, r2 * s, 0, 0, fold * 0.15}, {1, r3 * s, r3 * s, 0, 0, 0}}
		}
		hemTrim := func(z0, r0, r1, fold float64, n int, col RGB) {
			// 자락 아래 단(주름을 그대로 따라간다). r1·fold*0.79는 단 위쪽 높이에서 자락의 반지름·주름
			m.Loft(v3(base.X, base.Y, z0), v3(0, 0, 1), v3(1, 0, 0), 0.024*s, []ring{{0, (r0 + sway + 0.006) * s, (r0 + 0.006) * s, 0, 0, fold}, {1, (r1 + sway*0.89 + 0.005) * s, (r1 + 0.005) * s, 0, 0, fold * 0.79}}, n, 8, col, false)
		}
		switch {
		case anc:
			ancSkirt(m, ad, l, base, s, hipZ, cloth, pc, skin)
		case cos.longCoat() && hdModels:
			m.SetMat(MatCloth)
			m.Loft(v3(base.X, base.Y, base.Z+(hipZ-0.24)*s), v3(0, 0, 1), v3(1, 0, 0), 0.3*s, []ring{{0, (0.1 + sway*1.6) * s, 0.1 * s, 0, 0, 0.05}, {0.4, (0.092 + sway) * s, 0.092 * s, 0, 0, 0.03}, {0.8, (0.08 + sway*0.2) * s, 0.08 * s, 0, 0, 0}, {1, 0.068 * s, 0.068 * s, 0, 0, 0}}, 24, 8, coat, false)
		case cos.longCoat():
			// 무릎까지 오는 외투 자락
			m.SetMat(MatCloth)
			m.Lathe(base.X, base.Y, base.Z+(hipZ-0.24)*s, 0.3*s, [][2]float64{{0, 0.095 * s}, {0.5, 0.08 * s}, {1, 0.062 * s}}, 10, coat, false)
		case (cos == cJapan || cos == cQuilt) && hdModels:
			m.Loft(v3(base.X, base.Y, base.Z+(hipZ-0.11)*s), v3(0, 0, 1), v3(1, 0, 0), 0.17*s, skirtRings(0.088, 0.084, 0.078, 0.066, 0.03), 24, 8, ternRGB(cos == cJapan, pants.Mix(hexc(0x3a3040), 0.5), pc.Mix(hexc(0xe8e0cc), 0.5)), false)
		case cos == cJapan || cos == cQuilt:
			m.Lathe(base.X, base.Y, base.Z+(hipZ-0.11)*s, 0.17*s, [][2]float64{{0, 0.075 * s}, {0.6, 0.064 * s}, {1, 0.06 * s}}, 10, ternRGB(cos == cJapan, pants.Mix(hexc(0x3a3040), 0.5), pc.Mix(hexc(0xe8e0cc), 0.5)), false)
		case hdModels:
			fold := 0.06
			if l.Armor > 0.2 && !l.Bare {
				fold = 0.015 // 사슬 자락은 거의 주름이 없다
			}
			m.Loft(v3(base.X, base.Y, base.Z+(hipZ-0.11)*s), v3(0, 0, 1), v3(1, 0, 0), 0.17*s, skirtRings(0.09, 0.085, 0.078, 0.066, fold), 24, 8, skirt, false)
			if !l.Bare && !armored && l.Armor <= 0.2 && (cos == cNone || cos == cSurcoat) {
				tr := st.Tunic
				if tr == (RGB{}) {
					tr = st.Trim.Mix(hexc(0xd8b040), 0.35)
				}
				m.SetMat(MatCloth)
				hemTrim(base.Z+(hipZ-0.114)*s, 0.09, 0.0876, fold, 24, tr)
			}
			if armored && !l.Bare && !anc && (cos == cNone || cos == cSurcoat) {
				// 허리 아래 판금 띠(폴드) 세 겹
				m.SetMat(MatMetal)
				for k := 0; k < 3; k++ {
					z0 := base.Z + (hipZ+0.03-float64(k)*0.034)*s
					r := (0.079 + 0.004*float64(k)) * s
					m.Loft(v3(base.X, base.Y, z0), v3(0, 0, 1), v3(1, 0, 0), 0.04*s, []ring{{0, r + 0.004*s, r + 0.004*s, 0, 0, 0}, {0.8, r, r, 0, 0, 0}, {1, r - 0.006*s, r - 0.006*s, 0, 0, 0}}, 16, 0, metal.Scale(1-0.05*float64(k)), false)
				}
			}
		default:
			m.Lathe(base.X, base.Y, base.Z+(hipZ-0.11)*s, 0.17*s, [][2]float64{{0, 0.075 * s}, {0.6, 0.064 * s}, {1, 0.06 * s}}, 10, skirt, false)
		}
	}
	// 가슴
	m.Begin(1)
	if anc {
		m.SetMat(bodyMat)
	} else if armored && !clothArmor || chestMetal {
		m.SetMat(MatMetal)
	} else if hdModels && l.Armor > 0.2 && !clothArmor && !l.Bare && body == mail {
		m.SetMat(MatMail)
	} else if l.Bare || cd.bare {
		m.SetMat(MatSkin)
	} else {
		m.SetMat(MatCloth)
	}
	chestZ := hipZ + 0.04
	if hdModels {
		// 허리가 잘록하고 가슴이 앞으로 나온 몸통(어깨에서 목으로 비스듬히)
		var rs []ring
		for _, cr := range chestRings {
			r, dx := chestAt(cr[0], tw)
			rs = append(rs, ring{cr[0], r * s, r * s, dx * s, 0, 0})
		}
		m.Loft(v3(base.X, base.Y, base.Z+chestZ*s), v3(0, 0, 1), v3(1, 0, 0), 0.24*s, rs, 16, 0, body, true)
	} else {
		m.Lathe(base.X, base.Y, base.Z+chestZ*s, 0.24*s, [][2]float64{{0, 0.062 * s * tw}, {0.35, 0.066 * s * tw}, {0.75, 0.08 * s * tw}, {0.92, 0.074 * s * tw}, {1, 0.04 * s}}, 10, body, true)
	}

	if !l.Robe {
		// 허리띠와 버클
		m.SetMat(MatFlat)
		bz := base.Z + (chestZ+0.03)*s
		if hdModels {
			br0, _ := chestAt(0.125, tw)
			br1, _ := chestAt(0.215, tw)
			m.Lathe(base.X, base.Y, bz, 0.022*s, [][2]float64{{0, (br0 + 0.003) * s}, {1, (br1 + 0.003) * s}}, 16, leather, false)
			fx := chestX(0.17, 0, tw)
			m.Box(base.X+(fx-0.002)*s, base.Y-0.011*s, bz+0.002*s, base.X+(fx+0.007)*s, base.Y+0.011*s, bz+0.02*s, hexc(0xd8b040), hexc(0xe8c860))
		} else {
			m.Lathe(base.X, base.Y, bz, 0.022*s, [][2]float64{{0, 0.066 * s}, {1, 0.067 * s}}, 10, leather, false)
			m.Box(base.X+0.062*s, base.Y-0.012*s, bz+0.002*s, base.X+0.072*s, base.Y+0.012*s, bz+0.02*s, hexc(0xd8b040), hexc(0xe8c860))
		}
		if st.Tunic != (RGB{}) && !armored && !l.Bare && (cos == cNone || cos == cSurcoat) {
			// 문명 옷 장식: 앞섶 띠와 옷깃
			m.SetMat(MatCloth)
			c0 := base.Add(v3(0.066*s, 0, (chestZ+0.05)*s))
			if hdModels {
				// 앞섶 띠: 몸통 곡면을 따라 세 마디
				for k := 0; k < 3; k++ {
					t0, t1 := (0.05+0.06*float64(k))/0.24, (0.05+0.06*float64(k+1))/0.24
					at := func(t, y float64) V3 { return base.Add(v3((chestX(t, y, tw)+0.002)*s, y*s, (chestZ+t*0.24)*s)) }
					m.Face(st.Tunic, at(t0, -0.013), at(t0, 0.013), at(t1, 0.013), at(t1, -0.013))
				}
			} else {
				m.Face(st.Tunic, c0.Add(v3(0, -0.014*s, 0)), c0.Add(v3(0, 0.014*s, 0)), c0.Add(v3(0.012*s, 0.014*s, 0.18*s)), c0.Add(v3(0.012*s, -0.014*s, 0.18*s)))
			}
			nk := base.Add(v3(0, 0, (chestZ+0.235)*s))
			if hdModels {
				chestBand(m, base, s, tw, chestZ, 0.955, 1, 0.004, st.Tunic)
			} else {
				m.Lathe(nk.X, nk.Y, nk.Z-0.012*s, 0.018*s, [][2]float64{{0, 0.07 * s}, {1, 0.05 * s}}, 10, st.Tunic, false)
			}
			m.SetMat(MatFlat)
		}
	}
	if cos != cNone {
		costumeExtras(m, st, l, cos, base, s, hipZ, chestZ, coat, pc)
	}
	if anc {
		ancChestExtras(m, ad, l, base, s, chestZ, pc)
	}
	if armored && !l.Robe && !anc && (cos == cNone || cos == cSurcoat) {
		// 판금 위 겉옷(플레이어 색 문장)
		m.Begin(1)
		m.SetMat(MatCloth)
		c0 := base.Add(v3(0.069*s, 0, (chestZ+0.04)*s))
		if hdModels {
			// 겉옷 판: 몸통 앞을 감싸 여러 줄로 붙인다
			at := func(t, y float64) V3 { return base.Add(v3((chestX(t, y, tw)+0.003)*s, y*s, (chestZ+t*0.24)*s)) }
			ts := []float64{0.16, 0.42, 0.7, 0.86}
			ys := []float64{-0.05, -0.025, 0, 0.025, 0.05}
			for a := 0; a+1 < len(ts); a++ {
				for b := 0; b+1 < len(ys); b++ {
					w0, w1 := 1-0.1*ts[a], 1-0.1*ts[a+1]
					m.Face(pc, at(ts[a], ys[b]*w0), at(ts[a], ys[b+1]*w0), at(ts[a+1], ys[b+1]*w1), at(ts[a+1], ys[b]*w1))
				}
			}
			c0 = base.Add(v3((chestX(0.55, 0, tw)+0.004)*s-0.009*s, 0, (chestZ+0.04)*s))
		} else {
			m.Face(pc, c0.Add(v3(0, -0.05*s, 0)), c0.Add(v3(0, 0.05*s, 0)), c0.Add(v3(0.008*s, 0.045*s, 0.17*s)), c0.Add(v3(0.008*s, -0.045*s, 0.17*s)))
		}
		if _, ok := civTune[st.Civ]; ok && cos == cSurcoat {
			surcoatCharge(m, st, c0.Add(v3(0.009*s, 0, 0.09*s)), s, pc) // 문명 문장(십자·X자·문장)
		} else if hdModels {
			at := func(t, y float64) V3 { return base.Add(v3((chestX(t, y, tw)+0.005)*s, y*s, (chestZ+t*0.24)*s)) }
			m.Face(pc.Mix(hexc(0xffffff), 0.6), at(0.25, -0.012), at(0.25, 0.012), at(0.5, 0.012), at(0.5, -0.012))
			m.Face(pc.Mix(hexc(0xffffff), 0.6), at(0.5, -0.012), at(0.5, 0.012), at(0.8, 0.012), at(0.8, -0.012))
		} else {
			m.Face(pc.Mix(hexc(0xffffff), 0.6), c0.Add(v3(0.002*s, -0.012*s, 0.02*s)), c0.Add(v3(0.002*s, 0.012*s, 0.02*s)), c0.Add(v3(0.01*s, 0.012*s, 0.16*s)), c0.Add(v3(0.01*s, -0.012*s, 0.16*s)))
		}
	}
	if l.Bare && l.HasPnt {
		// 몸 칠(무늬)
		m.SetMat(MatFlat)
		c0 := base.Add(v3(0.07*s, 0, (chestZ+0.08)*s))
		m.Face(l.Paint, c0.Add(v3(0, -0.05*s, 0)), c0.Add(v3(0, 0.05*s, 0)), c0.Add(v3(0.005*s, 0.05*s, 0.025*s)), c0.Add(v3(0.005*s, -0.05*s, 0.025*s)))
	}
	if hdModels && !l.Robe {
		hdTorso(m, st, l, pc, base, s, hipZ, chestZ, metalLimbs, l.Bare, cos)
	}
	fieldTunics(m, l, base, s, tw, chestZ)
	if hdModels {
		// 몸통 단면을 옆으로 넓고 앞뒤로 얇게(마네킹 같은 원통 대신 사람 몸통)
		for _, pt := range m.Parts[torso0:] {
			for i := range pt.F {
				for j, q := range pt.F[i].P {
					pt.F[i].P[j] = v3(base.X+(q.X-base.X)*0.84, base.Y+(q.Y-base.Y)*1.16, q.Z)
				}
			}
		}
	}
	neck := P(0, 0, chestZ+0.25)
	if l.Robe && hdModels && !cd.bare {
		// 수도복 두건: 어깨에 둘린 깃과 등 뒤로 늘어진 두건(종교인은 두건이 있는 차림만)
		m.Begin(1)
		m.SetMat(MatCloth)
		hc := body.Scale(0.92)
		if cd.upper != (RGB{}) {
			hc = cd.upper.Scale(0.95)
		}
		m.Loft(neck.Add(v3(-0.004*s, 0, -0.06*s)), v3(0, 0, 1), v3(1, 0, 0), 0.055*s, []ring{{0, 0.072 * s, 0.096 * s, 0, 0, 0.03}, {0.45, 0.064 * s, 0.084 * s, -0.003 * s, 0, 0.02}, {0.8, 0.046 * s, 0.056 * s, -0.006 * s, 0, 0}, {1, 0.03 * s, 0.034 * s, -0.008 * s, 0, 0}}, 20, 5, hc, false)
		// 납작하게 등에 붙은 두건(위는 깃에 물리고 아래는 뾰족)
		if !cd.ok || cd.hood {
			ht := neck.Add(v3(-0.05*s, 0, 0.0))
			hb := neck.Add(v3(-0.075*s, 0, -0.14*s))
			m.Loft(ht, hb.Sub(ht), v3(-1, 0, 0), hb.Sub(ht).Len(), []ring{{0, 0.012 * s, 0.03 * s, 0, 0, 0}, {0.3, 0.02 * s, 0.038 * s, -0.004 * s, 0, 0}, {0.75, 0.015 * s, 0.026 * s, -0.003 * s, 0, 0}, {1, 0, 0, 0, 0, 0}}, 12, 0, hc.Scale(0.95), false)
		}
	}
	// 망토
	if anc && ad.cloak != (RGB{}) && l.Weapon != WTool && !pose.sit {
		ancCloak(m, ad, neck, s, sw, pc)
	} else if l.Cape {
		m.Begin(1)
		m.SetMat(MatCloth)
		fl := 0.04 + math.Abs(sw)*0.05
		if l.Equipment == kitOrder {
			orderMantle(m, neck, s, fl, pc)
		} else {
			m.Face(pc.Scale(0.8), neck.Add(v3(-0.06*s, 0.075*s, -0.02*s)), neck.Add(v3(-0.06*s, -0.075*s, -0.02*s)), neck.Add(v3(-(0.1+fl)*s, -0.1*s, -0.38*s)), neck.Add(v3(-(0.1+fl)*s, 0.1*s, -0.38*s)))
		}
	}
	fieldBackGear(m, l, neck, s, pc)
	// 신기전 로켓 화살 통: 등에 비스듬히 진 대나무 화살 다발(화약 통이 달린 붉은 끝)
	if l.Rockets {
		m.Begin(1)
		m.SetMat(MatBark)
		bot := neck.Add(v3(-0.09*s, 0.03*s, -0.3*s))
		top := neck.Add(v3(-0.12*s, -0.05*s, 0.04*s))
		m.Rod(bot, top, 0.035*s, 0.04*s, 6, hexc(0x7a5a34))
		m.SetMat(MatFlat)
		for i := 0; i < 5; i++ {
			a := float64(i) / 5 * 2 * math.Pi
			o := v3(0, math.Cos(a)*0.022*s, math.Sin(a)*0.012*s)
			q := top.Add(o)
			tip := q.Add(v3(-0.02*s, -0.03*s, 0.12*s))
			m.Rod(q, tip, 0.005*s, 0.005*s, 3, hexc(0xc8b080))
			m.Rod(tip.Add(v3(0.004*s, 0.006*s, -0.04*s)), tip, 0.012*s, 0.01*s, 4, hexc(0xb03020)) // 화약 통
		}
	}
	if l.Sashi {
		sashimono(m, neck, s, pc)
	}
	// 날개 장식(윙드 후사르)
	if l.Wings {
		m.Begin(1)
		m.SetMat(MatFlat)
		for _, d := range []float64{-1, 1} {
			p := neck.Add(v3(-0.07*s, d*0.04*s, -0.08*s))
			top := p.Add(v3(-0.06*s, d*0.03*s, 0.36*s))
			m.Rod(p, top, 0.01*s, 0.008*s, 4, hexc(0x5a3a1a))
			for i := 0; i < 6; i++ {
				t := float64(i) / 6
				q := lerp3(p, top, t)
				m.Face(hexc(0xf4f0e8), q, q.Add(v3(-0.07*s, d*0.02*s, 0.02*s)), q.Add(v3(-0.06*s, d*0.02*s, 0.07*s)))
			}
		}
	}
	// ---- 머리 ----
	{
		s := s * hs
		m.Begin(1)
		m.SetMat(MatSkin)
		head := neck.Add(v3(0.005*s, 0, 0.075*s))
		hair := hairOf(st)
		bareHead := l.Helm == HelmNone || l.Helm == HelmStraw || l.Helm == HelmCap || l.Helm == HelmFeather || l.Helm == HelmJeonrip || l.Helm == HelmJingasa || l.Helm == HelmNuanmao
		bearded := !anc && (beardOf(st) && !l.Robe && l.Weapon != WTool && st.Key != "steppe" || (st.Key == "steppe" && l.Armor > 0.3))
		if hdModels {
			// 목(아래는 몸통 속으로)과 턱·광대·뒤통수가 있는 머리
			m.Loft(neck.Add(v3(0, 0, -0.03*s)), v3(0.1, 0, 1), v3(1, 0, 0), 0.08*s, []ring{{0, 0.025 * s, 0.027 * s, 0, 0, 0}, {0.5, 0.0205 * s, 0.021 * s, 0, 0, 0}, {1, 0.019 * s, 0.02 * s, -0.004 * s, 0, 0}}, 10, 0, skin.Scale(0.92), false)
			headMesh(m, head, s, skin)
			if cd.ok {
				clergyHair(m, cd, head, s, hair)
				bearded = false
			} else if bareHead {
				if !(l.Robe && l.Weapon == WStaff) {
					hairMesh(m, head, s, hair, 0.026, -0.046, 1, st.Key == "nordic" || st.Key == "steppe")
				} else {
					// 성직자 삭발: 정수리를 비운 머리 띠
					hairMesh(m, head, s, hair.Mix(hexc(0x6a5a4a), 0.4), 0.02, -0.044, 0.78, false)
				}
			}
			if bearded {
				beardMesh(m, head, s, hair.Scale(0.9), st.Key == "nordic" || st.Key == "mideast" || st.Key == "caucasus")
			}
		} else {
			m.Rod(neck.Add(v3(0, 0, -0.02*s)), neck.Add(v3(0, 0, 0.03*s)), 0.026*s, 0.026*s, 6, skin.Scale(0.92))
			m.Ellipsoid(head.Add(v3(0, 0, -0.058*s)), head.Add(v3(0, 0, 0.06*s)), 0.05*s, 9, skin)
			m.SetMat(MatFlat)
			// 코와 눈(앞쪽)
			m.Face(skin.Scale(0.85), head.Add(v3(0.05*s, -0.01*s, -0.005*s)), head.Add(v3(0.05*s, 0.01*s, -0.005*s)), head.Add(v3(0.064*s, 0, -0.022*s)))
			for _, d := range []float64{-1, 1} {
				e := head.Add(v3(0.047*s, d*0.02*s, 0.008*s))
				m.Face(hexc(0x1a1410), e.Add(v3(0, -0.007*s, -0.005*s)), e.Add(v3(0, 0.007*s, -0.005*s)), e.Add(v3(0, 0.007*s, 0.004*s)), e.Add(v3(0, -0.007*s, 0.004*s)))
			}
			if bareHead {
				if !(l.Robe && l.Weapon == WStaff) {
					m.Lathe(head.X-0.006*s, head.Y, head.Z+0.0*s, 0.062*s, [][2]float64{{0, 0.054 * s}, {0.5, 0.05 * s}, {1, 0.012 * s}}, 9, hair, false)
				} else {
					// 성직자 삭발(정수리)과 두건 테
					m.Lathe(head.X-0.004*s, head.Y, head.Z-0.005*s, 0.04*s, [][2]float64{{0, 0.054 * s}, {1, 0.046 * s}}, 9, hair.Mix(hexc(0x6a5a4a), 0.4), false)
				}
			}
			if bearded {
				m.Face(hair.Scale(0.9), head.Add(v3(0.04*s, -0.035*s, -0.025*s)), head.Add(v3(0.04*s, 0.035*s, -0.025*s)), head.Add(v3(0.055*s, 0.015*s, -0.075*s)), head.Add(v3(0.052*s, -0.015*s, -0.075*s)))
			}
		}
		if !fieldHeadgear(m, l, head, s, pc) {
			helmet(m, st, l, head, s, pc)
		}
		if cd.ok && hdModels {
			clergyHat(m, cd, head, s, pc)
		}
		if anc {
			p0 := len(m.Parts)
			m.Begin(1)
			ancHead(m, ad, l, head, s, hair, skin, pc)
			if hdModels {
				for _, pt := range m.Parts[p0:] {
					for i := range pt.F {
						for j, q := range pt.F[i].P {
							pt.F[i].P[j] = v3(head.X+(q.X-head.X)*0.9, head.Y+(q.Y-head.Y)*0.84, q.Z)
						}
					}
				}
				if ad.cap == 6 && l.Helm == HelmNone {
					m.Begin(1)
					wigMesh(m, head, s, hexc(0x14100e))
				}
			}
		}
	}
	// ---- 팔과 무기 ----
	sh := neck.Add(v3(0, 0, -0.035*s))
	shR := sh.Add(v3(0, -0.085*s*tw, 0))
	shL := sh.Add(v3(0, 0.085*s*tw, 0))
	if l.EA != eaNone {
		eaShoulders(m, st, l, shR, shL, s, coat, pc)
	} else if armored || l.Tier >= 2 && l.Armor > 0.4 {
		// 어깨 갑옷: 단계가 오를수록 커지고, 정예는 금테를 두른다
		m.Begin(1)
		m.SetMat(MatMetal)
		pr := (0.033 + 0.005*float64(min(l.Tier, 4))) * s
		pm := metal
		if l.Elite {
			pm = metal.Mix(hexc(0xd8b040), 0.3)
		}
		if hdModels {
			// 둥근 어깨 판 + 아래로 겹친 판 두 장(정예는 금테)
			for _, d := range []float64{-1, 1} {
				c := ternV(d < 0, shR, shL)
				ax := v3(0.05, d*0.5, -1).Norm()
				top := c.Add(v3(0, -d*0.012*s, 0.034*s))
				L := pr * 1.45
				m.Loft(top, ax, v3(1, 0, 0), L, []ring{{0, 0, 0, 0, 0, 0}, {0.2, pr * 0.62, pr * 0.66, 0, 0, 0}, {0.5, pr * 0.93, pr * 0.97, 0, 0, 0}, {0.8, pr * 1.02, pr * 1.04, 0, 0, 0}, {1, pr * 1.03, pr * 1.04, 0, 0, 0}}, 12, 0, pm, false)
				for k := 0; k < 2; k++ {
					b := top.Add(ax.Mul(L - 0.006*s + float64(k)*0.017*s))
					r := pr * (0.98 - 0.08*float64(k))
					m.Loft(b, ax, v3(1, 0, 0), 0.02*s, []ring{{0, r * 0.97, r, 0, 0, 0}, {1, r * 1.02, r * 1.05, 0, 0, 0}}, 12, 0, pm.Scale(0.94-0.04*float64(k)), false)
				}
				if l.Elite {
					m.LatheAxis(top.Add(ax.Mul(L-0.004*s)), ax, 0.006*s, [][2]float64{{0, pr * 1.05}, {1, pr * 1.05}}, 12, hexc(0xd8b040), false)
				}
			}
		} else {
			m.Sphere(shR.X, shR.Y, shR.Z, pr, 7, pm)
			m.Sphere(shL.X, shL.Y, shL.Z, pr, 7, pm)
		}
		if l.Tier >= 3 || l.Elite {
			// 가슴판 가운데 등줄
			c0 := base.Add(v3(0.07*s, 0, (chestZ+0.06)*s))
			m.Rod(c0, c0.Add(v3(0.008*s, 0, 0.15*s)), 0.008*s, 0.006*s, 4, pm.Scale(1.1))
		}
	}
	sleeve := ternRGB(l.Bare, skin, ternRGB(armored, metal, ternRGB(l.Armor > 0.2, mail, cloth)))
	if l.Robe || clothArmor {
		sleeve = body
	}
	if hdModels && anc && body == skin && !armored {
		sleeve = skin // 웃통을 벗은 고대 복식(이집트 등)은 맨팔
	}
	forearm := ternRGB(metalLimbs, metal, ternRGB(l.Robe, sleeve, skin))
	switch {
	case cos == cHan:
		sleeve, forearm = coat, coat
	case l.EA == eaJapan:
		sleeve = ternRGB(l.Helm == HelmKabuto, hexc(0x26262a), hexc(0x2a3048)) // 고테·쪽빛 소매
		forearm = sleeve
	case l.EA != eaNone && cos != cNone:
		forearm = sleeve
	}
	att := pose.attack
	rest := !pose.fight
	var elR, hR, elL, hL V3
	// hang은 늘어뜨린 팔: ang 앞뒤 흔들기, bend 팔꿈치를 굽혀 손을 앞으로 내미는 정도
	hang := func(shd V3, side, ang, bend float64) (V3, V3) {
		el := shd.Add(v3(math.Sin(ang)*0.13*s, side*0.016*s, -math.Cos(ang)*0.13*s))
		h := el.Add(v3(math.Sin(ang+bend)*0.12*s, side*0.004*s, -math.Cos(ang+bend)*0.12*s))
		return el, h
	}
	armSw := sw * 0.32
	if pose.sit {
		armSw = 0
	}
	switch {
	case rest && pose.sit:
		// 말 위에서 쉬기: 왼손은 고삐, 오른손은 무기를 세워 든다
		elR, hR = hang(shR, -1, 0.15, 1.1)
		elL, hL = hang(shL, 1, 0.2, 1.25)
		hL = hL.Add(v3(0, -0.035*s, 0))
		if l.Weapon == WBow || l.Weapon == WLongbow {
			elL, hL = hang(shL, 1, 0.25, 0.9)
		}
	case rest:
		switch l.Weapon {
		case WBow, WLongbow:
			// 활은 왼손에 늘어뜨려 쥐고, 오른팔은 편하게 내린다
			elL, hL = hang(shL, 1, 0.12-armSw*0.5, 0.35)
			elR, hR = hang(shR, -1, armSw, 0.15)
		case WCrossbow, WGun:
			// 허리 높이에서 두 손으로 앞을 향해 든다
			elR = shR.Add(v3(0.0, -0.012*s, -0.125*s))
			hR = shR.Add(v3(0.075*s, 0.035*s, -0.19*s))
			elL = shL.Add(v3(0.035*s, 0.012*s, -0.115*s))
			hL = shL.Add(v3(0.145*s, -0.055*s, -0.16*s))
		case WSpear, WPike, WHalberd, WJavelin, WStaff, WLance, WGe:
			// 긴 자루는 몸 옆에 세워 짚는다
			elR, hR = hang(shR, -1, 0.05, 1.35)
			elL, hL = hang(shL, 1, -armSw, 0.2)
		case WNone:
			elR, hR = hang(shR, -1, armSw, 0.15)
			elL, hL = hang(shL, 1, -armSw, 0.15)
		default:
			// 칼·도끼·연장: 팔꿈치를 살짝 굽혀 허리춤에 쥔다
			elR, hR = hang(shR, -1, armSw*0.7, 0.75)
			elL, hL = hang(shL, 1, -armSw, 0.15)
		}
		if l.Shield > 0 {
			// 방패는 왼쪽 옆구리에 붙여 든다
			elL, hL = hang(shL, 1, 0.1-armSw*0.4, 0.55)
			hL = hL.Add(v3(0, 0.03*s, 0))
		}
	default:
		switch l.Weapon {
		case WBow, WLongbow, WCrossbow, WGun:
			// 활·총: 왼손은 앞으로, 오른손은 당긴다
			elL = shL.Add(v3(0.1*s, -0.01*s, -0.02*s))
			hL = shL.Add(v3(0.2*s, -0.05*s, 0.0*s))
			pull := 0.04 + att*0.06
			elR = shR.Add(v3(0.02*s, 0.0, -0.07*s))
			hR = shR.Add(v3((0.12-pull)*s, 0.05*s, 0.0*s))
			if l.Weapon == WCrossbow || l.Weapon == WGun {
				hR = shR.Add(v3(0.12*s, 0.05*s, -0.03*s))
				hL = shL.Add(v3(0.2*s, -0.07*s, -0.02*s))
			}
		default:
			// 휘두르는 팔: 0 → 머리 위로 들어 올림, 1 → 앞으로 내려침
			swingA := -1.9 + att*2.0
			ua := v3(math.Cos(swingA+math.Pi/2)*0.13*s, -0.02*s, -math.Sin(swingA+math.Pi/2)*0.13*s)
			elR = shR.Add(v3(ua.X*0.55, -0.01*s, ua.Z*0.55))
			hR = shR.Add(ua.Add(v3(0.04*s, 0, 0)))
			if hR.Z < base.Z+0.05*s {
				hR.Z = base.Z + 0.05*s
			}
			// 왼팔: 방패를 앞으로 내밀거나 균형을 잡는다
			if l.Shield > 0 {
				elL = shL.Add(v3(0.04*s, 0.02*s, -0.1*s))
				hL = shL.Add(v3(0.12*s, 0.0, -0.13*s))
			} else {
				elL, hL = hang(shL, 1, 0.35, 0.5)
			}
		}
	}
	if l.Offhand != WNone {
		// 양손 도끼: 두 손을 따로 굽혀 무기가 몸통에 묻히지 않게 한다.
		elL, hL = hang(shL, 1, -armSw*0.7, 0.9)
		hL = hL.Add(v3(0, 0.035*s, 0))
		if !rest {
			elL, hL = hang(shL, 1, -0.8+att*1.4, 1.1)
		}
	}
	if !rest && l.WLen >= 1.4 && l.Shield == 0 && (l.Weapon == WSword || l.Weapon == WKatana) {
		// 양손 대검: 왼손도 자루를 잡는다
		hL = hR.Add(v3(-0.03*s, 0.035*s, -0.035*s))
		elL = lerp3(shL, hL, 0.5).Add(v3(0.02*s, 0.02*s, -0.06*s))
	}
	if l.attire.id != 0 {
		roleEquipment(m, st, &l, pc, pose, P(0, 0, hipZ), s, &elR, &hR, &elL, &hL)
	}
	fieldGrip(l, pose, shR, shL, s, &elR, &hR, &elL, &hL)
	for _, arm := range [][3]V3{{shR, elR, hR}, {shL, elL, hL}} {
		m.Begin(1)
		armMat := MatCloth
		switch {
		case l.Bare:
			armMat = MatSkin
		case metalLimbs:
			armMat = MatMetal
		case hdModels && sleeve == mail:
			armMat = MatMail
		}
		m.SetMat(armMat)
		if hdModels {
			humanArm(m, l, s, arm, sleeve, forearm, skin, metal, armMat, metalLimbs)
			continue
		}
		m.limb(arm[0], arm[1], 0.026*s*lr, 0.023*s*lr, sleeve)
		m.limb(arm[1], arm[2], 0.023*s*lr, 0.02*s*lr, forearm)
		if hdModels && !l.Bare && !l.Robe {
			hdBracer(m, arm[1], arm[2], s*lr, ternRGB(metalLimbs, metal.Scale(1.1), hexc(0x6a4a2c)))
		}
		m.SetMat(MatSkin)
		m.Sphere(arm[2].X, arm[2].Y, arm[2].Z, 0.02*s*ternF(hdModels, 1.3, 1), 6, ternRGB(metalLimbs, metal.Scale(0.9), skin))
	}
	ws := s * ternF(hdModels, 1.12, 1) // 무기·방패를 조금 크게(작은 화면에서 잘 읽히게)
	weaponMesh(m, st, l, hR, hL, ws, att, pc, rest, ternF(pose.sit, hR.Z-0.25*s, base.Z+0.01*s))
	if l.Offhand != WNone {
		left := l
		left.Weapon, left.Offhand = l.Offhand, WNone
		weaponMesh(m, st, left, hL, hR, ws, 1-att, pc, rest, base.Z+0.01*s)
	}
	if l.Shield > 0 && !fieldShield(m, st, l, pc, base, elL, hL, s, ws, rest) {
		shieldMesh(m, l.Shield, hL.Add(v3(0.02*s, 0.03*s, 0.02*s)), ws, pc, st)
	}
	m.SetMat(MatFlat)
}

// 방패: 1 둥근, 2 연(카이트), 3 큰 사각. 플레이어 색과 밝은 색으로 문장을 넣는다.
func shieldMesh(m *Mesh, kind int, c V3, s float64, pc RGB, st *ArtStyle) {
	m.Begin(1)
	m.SetMat(MatPlank)
	light := pc.Mix(hexc(0xf0e8d0), 0.65)
	rim := hexc(0x8a7a5a)
	n := v3(0.25, 1, 0).Norm() // 바깥쪽
	u := v3(1, -0.25, 0).Norm()
	w := v3(0, 0, 1)
	at := func(a, b float64) V3 { return c.Add(u.Mul(a * s)).Add(w.Mul(b * s)).Add(n.Mul(0.012 * s)) }
	aer := 0.0
	switch kind {
	case 4, 5, 6, 7:
		aer = ancientShield(m, kind, at, n, s, pc, light, rim, st)
	case 8, 9:
		eaShield(m, st, kind, at, n, s, pc)
		return
	case 1:
		r := 0.085
		var pts, half []V3
		for i := 0; i < 14; i++ {
			a := float64(i) / 14 * 2 * math.Pi
			pts = append(pts, at(math.Cos(a)*r, math.Sin(a)*r))
		}
		m.Face(rim, pts...)
		for i := 0; i <= 7; i++ {
			a := float64(i)/14*2*math.Pi + math.Pi/2
			half = append(half, at(math.Cos(a)*r*0.86, math.Sin(a)*r*0.86).Add(n.Mul(0.003*s)))
		}
		m.Face(pc, half...)
		var half2 []V3
		for i := 7; i <= 14; i++ {
			a := float64(i)/14*2*math.Pi + math.Pi/2
			half2 = append(half2, at(math.Cos(a)*r*0.86, math.Sin(a)*r*0.86).Add(n.Mul(0.003*s)))
		}
		m.Face(light, half2...)
		m.SetMat(MatMetal)
		b := at(0, 0).Add(n.Mul(0.01 * s))
		m.Sphere(b.X, b.Y, b.Z, 0.022*s, 6, st.Metal)
	case 2:
		pts := []V3{at(-0.055, 0.1), at(0.055, 0.1), at(0.06, 0.03), at(0, -0.15), at(-0.06, 0.03)}
		m.Face(rim, pts...)
		in := []V3{at(-0.045, 0.09), at(0.045, 0.09), at(0.05, 0.03), at(0, -0.13), at(-0.05, 0.03)}
		for i := range in {
			in[i] = in[i].Add(n.Mul(0.003 * s))
		}
		m.Face(pc, in...)
		// 십자 문장(문명 문장이 없을 때)
		if st.Emblem != eNone {
			break
		}
		m.Face(light, at(-0.008, 0.08).Add(n.Mul(0.005*s)), at(0.008, 0.08).Add(n.Mul(0.005*s)), at(0.008, -0.1).Add(n.Mul(0.005*s)), at(-0.008, -0.1).Add(n.Mul(0.005*s)))
		m.Face(light, at(-0.045, 0.035).Add(n.Mul(0.005*s)), at(0.045, 0.035).Add(n.Mul(0.005*s)), at(0.045, 0.02).Add(n.Mul(0.005*s)), at(-0.045, 0.02).Add(n.Mul(0.005*s)))
	case 3:
		m.Face(rim, at(-0.07, 0.13), at(0.07, 0.13), at(0.07, -0.13), at(-0.07, -0.13))
		m.Face(pc, at(-0.06, 0.12).Add(n.Mul(0.003*s)), at(0.06, 0.12).Add(n.Mul(0.003*s)), at(0.06, -0.12).Add(n.Mul(0.003*s)), at(-0.06, -0.12).Add(n.Mul(0.003*s)))
		m.Face(light, at(-0.06, 0.02).Add(n.Mul(0.005*s)), at(0.06, 0.02).Add(n.Mul(0.005*s)), at(0.06, -0.02).Add(n.Mul(0.005*s)), at(-0.06, -0.02).Add(n.Mul(0.005*s)))
		m.SetMat(MatMetal)
		b := at(0, 0).Add(n.Mul(0.01 * s))
		m.Sphere(b.X, b.Y, b.Z, 0.02*s, 6, st.Metal)
	}
	if st.Emblem != eNone && (kind < 4 || aer > 0) {
		er := map[int]float64{1: 0.065, 2: 0.055, 3: 0.075}[kind]
		if kind >= 4 {
			er = aer
		}
		ec := st.EmCol
		if ec == (RGB{}) {
			ec = light
		}
		emblemOn(m, st.Emblem, ec, func(a, b float64) V3 { return at(a, b).Add(n.Mul(0.007 * s)) }, er)
	}
}

func helmet(m *Mesh, st *ArtStyle, l Look, head V3, s float64, pc RGB) {
	metal := st.Metal.Mix(hexc(0xffffff), 0.08)
	m.SetMat(MatMetal)
	coif := l.Armor > 0.4 && l.Helm != HelmTurban && l.Helm != HelmNone && l.Helm != HelmFeather && l.Helm != HelmStraw && !ancientHelm(l.Helm) && !eaHelm(l.Helm) && !softHelm(l.Helm) && l.EA == eaNone
	if coif && !hdModels {
		// 사슬 두건
		m.Lathe(head.X-0.005*s, head.Y, head.Z-0.07*s, 0.08*s, [][2]float64{{0, 0.062 * s}, {0.5, 0.057 * s}, {1, 0.054 * s}}, 9, metal.Scale(0.78), false)
	}
	// 정밀 모형: 투구는 예전 둥근 머리에 맞춘 크기라 새 머리(좁고 앞뒤로 긴)에 맞게 옆으로 줄인다
	p0 := len(m.Parts)
	if hdModels {
		defer func() {
			for _, pt := range m.Parts[p0:] {
				for i := range pt.F {
					for j, q := range pt.F[i].P {
						pt.F[i].P[j] = v3(head.X+(q.X-head.X)*0.9, head.Y+(q.Y-head.Y)*0.84, q.Z)
					}
				}
			}
			m.Begin(1)
			if coif {
				coifMesh(m, head, s, metal.Scale(0.78))
			}
			if l.Helm == HelmCap {
				softCapMesh(m, head, s, pc.Mix(hexc(0x7a5a3a), 0.45))
			}
			m.SetMat(MatFlat)
		}()
		m.Begin(1)
	}
	switch l.Helm {
	case HelmKettle:
		m.Lathe(head.X, head.Y, head.Z+0.005*s, 0.075*s, [][2]float64{{0, 0.105 * s}, {0.12, 0.095 * s}, {0.18, 0.058 * s}, {0.8, 0.05 * s}, {1, 0.012 * s}}, 12, metal, false)
	case HelmNasal, HelmConical:
		m.Lathe(head.X, head.Y, head.Z-0.005*s, 0.13*s, [][2]float64{{0, 0.058 * s}, {0.35, 0.056 * s}, {1, 0.004 * s}}, 10, metal, false)
		m.Lathe(head.X, head.Y, head.Z-0.008*s, 0.012*s, [][2]float64{{0, 0.06 * s}, {1, 0.06 * s}}, 10, metal.Scale(0.8), false)
		if l.Helm == HelmNasal {
			m.Box(head.X+0.055*s, head.Y-0.006*s, head.Z-0.04*s, head.X+0.062*s, head.Y+0.006*s, head.Z+0.0*s, metal, metal)
		}
	case HelmGreat:
		m.Lathe(head.X, head.Y, head.Z-0.07*s, 0.145*s, [][2]float64{{0, 0.066 * s}, {0.8, 0.064 * s}, {1, 0.05 * s}}, 12, metal, true)
		m.SetMat(MatFlat)
		m.Face(hexc(0x141414), head.Add(v3(0.067*s, -0.045*s, 0.005*s)), head.Add(v3(0.067*s, 0.045*s, 0.005*s)), head.Add(v3(0.067*s, 0.045*s, 0.018*s)), head.Add(v3(0.067*s, -0.045*s, 0.018*s)))
		m.Face(hexc(0xd8b040), head.Add(v3(0.068*s, -0.005*s, -0.06*s)), head.Add(v3(0.068*s, 0.005*s, -0.06*s)), head.Add(v3(0.068*s, 0.005*s, 0.0)), head.Add(v3(0.068*s, -0.005*s, 0.0)))
	case HelmTurban:
		m.SetMat(MatCloth)
		tc := hexc(0xf2eee2).Mix(pc, 0.18)
		if st.Civ == "rajput" {
			tc = hexc(0xd8902a).Mix(pc, 0.15) // 라지푸트 사프란 터번
		}
		m.Lathe(head.X-0.005*s, head.Y, head.Z+0.0*s, 0.09*s, [][2]float64{{0, 0.064 * s}, {0.25, 0.078 * s}, {0.55, 0.08 * s}, {0.85, 0.06 * s}, {1, 0.02 * s}}, 12, tc, false)
		m.Lathe(head.X-0.005*s, head.Y, head.Z+0.03*s, 0.015*s, [][2]float64{{0, 0.079 * s}, {1, 0.081 * s}}, 12, tc.Scale(0.85), false)
		m.SetMat(MatFlat)
		m.Sphere(head.X+0.074*s, head.Y, head.Z+0.045*s, 0.012*s, 5, hexc(0xc83a3a))
	case HelmKabuto:
		k := hexc(0x2a2a30)
		m.Lathe(head.X, head.Y, head.Z-0.04*s, 0.12*s, [][2]float64{{0, 0.11 * s}, {0.15, 0.095 * s}, {0.3, 0.064 * s}, {0.85, 0.05 * s}, {1, 0.01 * s}}, 12, k, false)
		m.SetMat(MatFlat)
		m.Face(hexc(0xe0b840), head.Add(v3(0.05*s, 0, 0.04*s)), head.Add(v3(0.075*s, -0.07*s, 0.14*s)), head.Add(v3(0.064*s, 0, 0.07*s)), head.Add(v3(0.075*s, 0.07*s, 0.14*s)))
	case HelmFeather:
		m.SetMat(MatFlat)
		m.Lathe(head.X, head.Y, head.Z+0.015*s, 0.035*s, [][2]float64{{0, 0.062 * s}, {1, 0.06 * s}}, 10, hexc(0xc8a040), false)
		for i := -3; i <= 3; i++ {
			a := float64(i) * 0.3
			p := head.Add(v3(-0.03*s, 0, 0.045*s))
			col := []RGB{hexc(0x2a9a5a), hexc(0xd83a2a), hexc(0xe8c040), hexc(0x2a6ab0)}[(i+3)%4]
			m.Face(col, p, p.Add(v3(-0.05*s, math.Sin(a)*0.12*s, 0.2*s)), p.Add(v3(-0.075*s, math.Sin(a)*0.12*s+0.025*s, 0.16*s)))
		}
	case HelmFur:
		m.SetMat(MatFur)
		m.Lathe(head.X, head.Y, head.Z-0.01*s, 0.11*s, [][2]float64{{0, 0.072 * s}, {0.3, 0.074 * s}, {0.7, 0.06 * s}, {1, 0.02 * s}}, 10, hexc(0x6a4a2a), false)
		m.SetMat(MatCloth)
		m.Cone(head.X, head.Y, head.Z+0.07*s, 0.06*s, 0.035*s, 8, pc.Mix(hexc(0x8a2a2a), 0.4))
	case HelmCap:
		if !hdModels {
			m.SetMat(MatCloth)
			m.Lathe(head.X-0.005*s, head.Y, head.Z+0.008*s, 0.065*s, [][2]float64{{0, 0.06 * s}, {0.6, 0.05 * s}, {1, 0.02 * s}}, 10, pc.Mix(hexc(0x7a5a3a), 0.45), false)
		}
	case HelmRoman:
		m.Lathe(head.X, head.Y, head.Z-0.01*s, 0.09*s, [][2]float64{{0, 0.07 * s}, {0.4, 0.062 * s}, {1, 0.02 * s}}, 10, metal.Mix(hexc(0xd8a840), 0.4), false)
		m.SetMat(MatFur)
		for i := 0; i < 5; i++ {
			x := -0.06 + float64(i)*0.03
			m.Face(hexc(0xb82a2a), head.Add(v3(x*s, -0.008*s, 0.07*s)), head.Add(v3(x*s, 0.008*s, 0.07*s)), head.Add(v3((x+0.015)*s, 0.008*s, 0.14*s)), head.Add(v3((x+0.015)*s, -0.008*s, 0.14*s)))
		}
	case HelmStraw:
		m.SetMat(MatThatch)
		m.Lathe(head.X, head.Y, head.Z+0.02*s, 0.07*s, [][2]float64{{0, 0.14 * s}, {0.2, 0.11 * s}, {1, 0.004 * s}}, 14, hexc(0xd8c070), false)
	}
	helmetExtra(m, l, head, s, metal, pc)
	if eaHelm(l.Helm) {
		eaHelmet(m, st, l, head, s, pc)
	}
	if l.Elite && l.Helm != HelmNone && l.Helm != HelmFeather && l.Helm != HelmStraw && !eaHelm(l.Helm) && !softHelm(l.Helm) {
		m.SetMat(MatMetal)
		m.Lathe(head.X, head.Y, head.Z+0.015*s, 0.014*s, [][2]float64{{0, 0.064 * s}, {1, 0.064 * s}}, 10, hexc(0xd8b040), false)
	}
	if l.Plume {
		m.SetMat(MatFur)
		p := head.Add(v3(-0.01*s, 0, 0.11*s))
		pl := pc.Mix(hexc(0xffffff), 0.25)
		m.Face(pl, p, p.Add(v3(-0.14*s, 0.01*s, 0.07*s)), p.Add(v3(-0.1*s, 0, -0.02*s)))
		m.Face(pl.Scale(0.85), p, p.Add(v3(-0.13*s, -0.02*s, 0.05*s)), p.Add(v3(-0.09*s, -0.01*s, -0.03*s)))
	}
	m.SetMat(MatFlat)
}

// rest면 쉬는 자세(칼끝을 내리고 자루는 세운다), gz는 긴 자루를 짚을 땅 높이다.
func weaponMesh(m *Mesh, st *ArtStyle, l Look, hand, handL V3, s, swing float64, pc RGB, rest bool, gz float64) {
	metal := st.Metal.Mix(hexc(0xffffff), 0.25)
	wood := hexc(0x6a4a2a)
	gold := hexc(0xd8b040)
	wl := l.WLen
	if wl == 0 {
		wl = 1
	}
	m.Begin(1)
	m.SetMat(MatMetal)
	// 휘두르는 방향: 들어 올림(위·뒤) → 내려침(앞)
	a := -1.6 + swing*2.1
	dirSw := v3(math.Cos(a+math.Pi/2), -0.08, -math.Sin(a+math.Pi/2)).Norm()
	if rest {
		switch l.Weapon {
		case WSword, WScimitar, WKatana, WBronzeDagger:
			dirSw = v3(0.45, -0.06, -0.89).Norm() // 칼끝을 앞아래로
			if wl >= 1.4 {
				dirSw = v3(-0.3, 0.12, 0.95).Norm() // 대검은 어깨에 기대 세운다
			}
			if gz < hand.Z-0.2*s { // 말 위(땅이 멀다): 칼을 세워 든다
				dirSw = v3(0.3, -0.04, 0.95).Norm()
			}
		case WSling:
			dirSw = v3(0.08, 0, -1).Norm()
		default:
			dirSw = v3(0.22, -0.05, 0.97).Norm() // 도끼·연장·횃불은 머리를 위로
		}
	}
	if l.Equipment == kitShock && !rest {
		dirSw = v3(.44+.56*swing, -.22, .64-.71*swing).Norm()
	}
	if l.Equipment != 0 && fieldWeapon(m, l, hand, handL, dirSw, s, swing, pc, metal, rest) {
		m.SetMat(MatFlat)
		return
	}
	side := v3(0, 1, 0)
	blade := func(base, tip V3, w float64, col RGB, curve float64) {
		// 납작한 칼날(양면) + 가운데 밝은 줄
		d := tip.Sub(base)
		nrm := d.Cross(side).Norm()
		if nrm.Len() == 0 {
			nrm = v3(0, 0, 1)
		}
		mid := lerp3(base, tip, 0.55).Add(nrm.Mul(curve * s))
		p1, p2 := base.Add(nrm.Mul(w*s)), base.Sub(nrm.Mul(w*s*0.6))
		q1, q2 := mid.Add(nrm.Mul(w*s*0.9)), mid.Sub(nrm.Mul(w*s*0.6))
		m.Face(col, p1, q1, tip, q2, p2)
		m.Face(col.Mix(hexc(0xffffff), 0.35), base, mid, tip)
	}
	switch l.Weapon {
	case WBronzeDagger:
		bronze := hexc(0xb89b5d)
		root := hand.Add(dirSw.Mul(0.025 * s))
		tip := root.Add(dirSw.Mul(0.18 * s * wl))
		blade(root, tip, 0.0085, bronze, 0)
		m.Rod(hand.Sub(dirSw.Mul(0.04*s)), root, 0.009*s, 0.009*s, 5, hexc(0x60523c))
		m.Sphere(hand.X-dirSw.X*0.045*s, hand.Y-dirSw.Y*0.045*s, hand.Z-dirSw.Z*0.045*s, 0.014*s, 5, bronze)
	case WSword, WScimitar, WKatana:
		ln := 0.26 * s * wl
		curve := 0.0
		w := 0.011
		if l.Weapon == WScimitar {
			curve, w = 0.035, 0.014
		}
		if l.Weapon == WKatana {
			ln, curve, w = 0.3*s*wl, 0.015, 0.009
		}
		// 동북아 칼: 환도·요도(조금 휜 외날), 한 환두도(곧은 외날), 일본 우치가타나
		eaSw := l.EA != eaNone && (l.Weapon == WSword || l.Weapon == WKatana)
		if eaSw && l.Weapon == WSword {
			switch l.EA {
			case eaHan:
				curve, w = 0, 0.009
			case eaJapan:
				ln, curve, w = 0.28*s*wl, 0.015, 0.009
			default:
				curve, w = 0.022, 0.0105
			}
		}
		if wl >= 1.4 {
			w *= 1.25
		}
		tip := hand.Add(dirSw.Mul(ln))
		blade(hand.Add(dirSw.Mul(0.03*s)), tip, w, metal, curve)
		m.SetMat(MatFlat)
		gd := hand.Add(dirSw.Mul(0.025 * s))
		if eaSw {
			// 둥근 코등이와 감은 손잡이(한 환두도는 작은 막이와 고리 자루끝)
			dark := hexc(0x2a2220)
			m.Rod(hand.Sub(dirSw.Mul(0.04*s)), gd, 0.008*s, 0.008*s, 4, dark)
			if l.EA == eaHan {
				m.Rod(gd.Add(v3(0, -0.014*s, 0)), gd.Add(v3(0, 0.014*s, 0)), 0.006*s, 0.006*s, 4, gold)
				c := hand.Sub(dirSw.Mul(0.058 * s))
				v := dirSw.Cross(side).Norm()
				var prev V3
				for i := 0; i <= 6; i++ {
					a := float64(i) / 6 * 2 * math.Pi
					p := c.Add(dirSw.Mul(math.Cos(a) * 0.014 * s)).Add(v.Mul(math.Sin(a) * 0.014 * s))
					if i > 0 {
						m.Rod(prev, p, 0.0035*s, 0.0035*s, 3, gold)
					}
					prev = p
				}
			} else {
				m.SetMat(MatMetal)
				m.LatheAxis(gd.Sub(dirSw.Mul(0.003*s)), dirSw, 0.006*s, [][2]float64{{0, 0.02 * s}, {1, 0.02 * s}}, 8, ternRGB(l.EA == eaJapan, hexc(0x2a2a2a), gold.Scale(0.85)), true)
			}
		} else {
			m.Rod(gd.Add(v3(0, -0.035*s, 0)), gd.Add(v3(0, 0.035*s, 0)), 0.008*s, 0.008*s, 4, ternRGB(l.Weapon == WKatana, hexc(0x2a2a2a), gold))
			m.Sphere(hand.X-dirSw.X*0.03*s, hand.Y-dirSw.Y*0.03*s, hand.Z-dirSw.Z*0.03*s, 0.011*s, 5, gold)
		}
	case WAxe, WMace, WClub:
		tip := hand.Add(dirSw.Mul(0.27 * s * wl))
		m.SetMat(MatPlank)
		m.Rod(hand.Add(dirSw.Mul(-0.05*s)), tip, 0.011*s, 0.012*s, 5, wood)
		m.SetMat(MatMetal)
		switch l.Weapon {
		case WAxe:
			back := tip.Add(dirSw.Mul(-0.03 * s))
			fw := v3(dirSw.Z, 0, -dirSw.X) // 날 방향(앞)
			if fw.X < 0 {
				fw = fw.Mul(-1)
			}
			m.Face(metal, tip, tip.Add(fw.Mul(0.05*s)).Add(dirSw.Mul(0.035*s)), tip.Add(fw.Mul(0.09*s)).Add(dirSw.Mul(0.01*s)), tip.Add(fw.Mul(0.085*s)).Add(dirSw.Mul(-0.075*s)), back.Add(fw.Mul(0.03*s)), back)
			m.Face(metal.Mix(hexc(0xffffff), 0.4), tip.Add(fw.Mul(0.085*s)).Add(dirSw.Mul(0.01*s)), tip.Add(fw.Mul(0.09*s)).Add(dirSw.Mul(0.01*s)), tip.Add(fw.Mul(0.09*s)).Add(dirSw.Mul(-0.07*s)), tip.Add(fw.Mul(0.085*s)).Add(dirSw.Mul(-0.07*s)))
		case WMace:
			m.Sphere(tip.X, tip.Y, tip.Z, 0.032*s, 8, metal)
			for i := 0; i < 6; i++ {
				ang := float64(i) / 6 * 2 * math.Pi
				o := v3(math.Cos(ang)*0.045*s, math.Sin(ang)*0.045*s, 0)
				m.Cone(tip.X+o.X, tip.Y+o.Y, tip.Z-0.01*s, 0.03*s, 0.008*s, 4, metal.Scale(0.85))
			}
		default:
			m.SetMat(MatPlank)
			m.Rod(tip.Add(dirSw.Mul(-0.1*s)), tip, 0.022*s, 0.032*s, 7, hexc(0x4a3424))
			// 흑요석 날
			for i := 0; i < 3; i++ {
				q := tip.Add(dirSw.Mul(-0.03 * s * float64(i)))
				m.SetMat(MatFlat)
				m.Face(hexc(0x1a1a22), q.Add(v3(0, 0.03*s, 0)), q.Add(v3(0, 0.055*s, 0.01*s)), q.Add(v3(0, 0.03*s, 0.025*s)))
			}
		}
	case WSpear, WPike, WLance, WHalberd, WJavelin, WGe:
		ln := map[Weapon]float64{WSpear: 0.6, WPike: 0.9, WLance: 0.75, WHalberd: 0.7, WJavelin: 0.42, WGe: 0.66}[l.Weapon] * s * wl
		d := lerp3(v3(0.25, -0.05, 1).Norm(), v3(1, 0, 0.12).Norm(), swing).Norm()
		if l.Weapon == WLance {
			d = v3(1, -0.08, 0.3).Norm()
		}
		base := hand.Add(d.Mul(-ln * 0.35))
		if rest {
			// 자루를 세워 밑동을 땅(말 위면 등자 높이)에 댄다
			d = v3(0.05, -0.02, 1).Norm()
			down := math.Min(hand.Z-gz, ln*0.7)
			base = hand.Add(d.Mul(-down / d.Z))
		}
		tip := base.Add(d.Mul(ln))
		m.SetMat(MatPlank)
		m.Rod(base, tip, 0.009*s, 0.008*s, 5, ternRGB(l.EA == eaJapan, hexc(0x2a2018), wood))
		m.SetMat(MatMetal)
		fw := v3(d.Z, 0, -d.X) // 날 방향(앞)
		if fw.X < 0 {
			fw = fw.Mul(-1)
		}
		eaW := l.EA != eaNone && (l.Weapon == WHalberd || l.Weapon == WLance)
		switch {
		case l.Weapon == WGe:
			// 과는 장창 끝의 도끼가 아니라 자루에 직각으로 매단 청동 단검이다.
			bronze := hexc(0xb89b5d)
			m.Face(bronze, tip.Sub(d.Mul(0.045*s)), tip.Add(fw.Mul(0.105*s)).Sub(d.Mul(0.014*s)), tip.Add(fw.Mul(0.02*s)).Add(d.Mul(0.008*s)), tip.Sub(fw.Mul(0.028*s)))
			m.Rod(tip.Sub(d.Mul(0.05*s)), tip.Add(d.Mul(0.01*s)), 0.012*s, 0.012*s, 5, bronze.Scale(0.8))
		case l.EA != eaNone && l.Weapon == WHalberd:
			switch l.EA {
			case eaHan: // 극(戟): 창날과 옆으로 뻗은 과(戈)
				blade(tip, tip.Add(d.Mul(0.075*s)), 0.014, metal, 0)
				m.Face(metal, tip.Add(d.Mul(-0.004*s)), tip.Add(fw.Mul(0.068*s)).Add(d.Mul(0.012*s)), tip.Add(fw.Mul(0.072*s)).Add(d.Mul(-0.006*s)), tip.Add(d.Mul(-0.026*s)))
			case eaJapan: // 나기나타: 길게 휜 외날
				blade(tip, tip.Add(d.Mul(0.13*s)), 0.015, metal, 0.022)
			default: // 월도·언월도: 넓게 휜 큰 날
				blade(tip, tip.Add(d.Mul(0.13*s)), 0.026, metal, 0.03)
			}
		case l.FireTube && l.Weapon == WLance:
			// 화창: 창날 아래 묶은 화약 통
			blade(tip, tip.Add(d.Mul(0.075*s)), 0.016, metal, 0)
			m.SetMat(MatPlank)
			t0 := tip.Add(d.Mul(-0.02 * s)).Add(fw.Mul(0.014 * s))
			m.Rod(t0, t0.Add(d.Mul(-0.1*s)), 0.013*s, 0.013*s, 6, hexc(0x7a5a3a))
			m.SetMat(MatFlat)
			m.Rod(t0.Add(d.Mul(-0.04*s)), t0.Add(d.Mul(-0.055*s)), 0.0145*s, 0.0145*s, 6, hexc(0xa82a24))
		case l.EA == eaJapan:
			blade(tip, tip.Add(d.Mul(0.1*s)), 0.013, metal, 0) // 야리: 길고 곧은 날
		default:
			blade(tip, tip.Add(d.Mul(0.075*s)), 0.016, metal, 0)
		}
		if l.EA != eaNone && l.EA != eaJapan && l.EA != eaHan {
			// 붉은 술(창날 밑)
			m.SetMat(MatFur)
			m.LatheAxis(tip.Add(d.Mul(-0.042*s)), d, 0.042*s, [][2]float64{{0, 0.024 * s}, {0.6, 0.016 * s}, {1, 0.006 * s}}, 7, hexc(0xc8241c), true)
			m.SetMat(MatMetal)
		}
		switch {
		case eaW:
		case l.Weapon == WHalberd:
			m.Face(metal, tip, tip.Add(fw.Mul(0.07*s)).Add(d.Mul(0.02*s)), tip.Add(fw.Mul(0.075*s)).Add(d.Mul(-0.08*s)), tip.Add(d.Mul(-0.06*s)))
		case l.Weapon == WLance:
			m.SetMat(MatCloth)
			p := tip.Add(d.Mul(-0.03 * s))
			m.Face(pc, p, p.Add(d.Mul(-0.14*s)), p.Add(d.Mul(-0.1*s)).Add(v3(0, 0.02*s, -0.06*s)))
			m.SetMat(MatMetal)
			g := hand.Add(d.Mul(0.02 * s))
			m.Lathe(g.X, g.Y, g.Z-0.03*s, 0.05*s, [][2]float64{{0, 0.01 * s}, {1, 0.035 * s}}, 8, metal, false)
		}
	case WBow, WLongbow:
		if l.Equipment == kitEbony {
			wood = hexc(0x291811)
		}
		h := 0.2 * s * wl
		if l.Weapon == WLongbow {
			h = 0.32 * s
			if l.Equipment == kitEbony {
				h = .36 * s
			}
		}
		fitted := l.Equipment == kitJade || l.Equipment == kitRattan || l.Equipment == kitEbony
		c := handL.Add(v3(0.01*s, 0, 0.01*s))
		if fitted {
			c = handL.Sub(v3(.03*s, 0, 0))
		}
		hT, hB := h, h
		if l.EA == eaJapan {
			hT, hB = 0.36*s, 0.18*s // 유미: 줌통이 아래 1/3에 있는 긴 활
		}
		top := c.Add(v3(-0.035*s, 0, hT))
		bot := c.Add(v3(-0.035*s, 0, -hB))
		m.SetMat(MatPlank)
		k := 6
		var prev V3
		for i := 0; i <= k; i++ {
			t := float64(i)/float64(k)*2 - 1
			p := c.Add(v3(0.03*s*(1-t*t)-0.035*s*t*t, 0, ternF(t > 0, hT, hB)*t))
			if l.Weapon == WBow {
				p = p.Add(v3(-0.015*s*math.Abs(t*t*t), 0, 0))
			}
			if fitted {
				if i == 0 {
					bot = p
				}
				if i == k {
					top = p
				}
			}
			if i > 0 {
				m.Rod(prev, p, 0.008*s, 0.008*s, 4, wood.Scale(0.85))
			}
			prev = p
		}
		m.SetMat(MatFlat)
		nock := hand.Add(v3(-0.01*s, -0.02*s, 0))
		qb := hand.Add(v3(-0.12*s, 0.0, -0.05*s))
		if rest {
			// 시위를 당기지 않은 활(시위가 곧다), 화살통은 등에 멘다
			nock = lerp3(top, bot, 0.5)
			qb = hand.Add(v3(-0.12*s, 0.02*s, 0.13*s))
		}
		m.Rod(top, nock, 0.002*s, 0.002*s, 3, hexc(0xe8e4d8))
		m.Rod(nock, bot, 0.002*s, 0.002*s, 3, hexc(0xe8e4d8))
		if !rest {
			// 화살
			m.Rod(nock, c.Add(v3(0.06*s, 0, 0)), 0.003*s, 0.003*s, 3, hexc(0xb89a6a))
		}
		if fitted {
			break
		} // 등에 멘 화살통은 팔을 움직여도 몸통에 고정
		// 화살통
		m.SetMat(MatCloth)
		m.Rod(qb, qb.Add(v3(-0.03*s, 0.02*s, 0.17*s)), 0.022*s, 0.024*s, 6, hexc(0x6a4a2a))
	case WCrossbow:
		c := lerp3(hand, handL, 0.5).Add(v3(0.02*s, 0, 0.02*s))
		k := s * wl
		m.SetMat(MatPlank)
		m.Box(c.X-0.13*k, c.Y-0.013*k, c.Z-0.014*k, c.X+0.1*k, c.Y+0.013*k, c.Z+0.012*k, wood, wood.Scale(1.1))
		m.SetMat(MatMetal)
		pr := c.Add(v3(0.08*k, 0, 0.005*k))
		m.Rod(pr.Add(v3(-0.02*k, -0.11*k, 0)), pr, 0.007*k, 0.008*k, 4, metal.Scale(0.8))
		m.Rod(pr, pr.Add(v3(-0.02*k, 0.11*k, 0)), 0.008*k, 0.007*k, 4, metal.Scale(0.8))
		fieldBolt(m, l, c, k)
		if l.Repeater {
			// 연노: 활대 위의 화살 통과 지렛대
			m.SetMat(MatPlank)
			m.Box(c.X-0.07*k, c.Y-0.012*k, c.Z+0.012*k, c.X+0.07*k, c.Y+0.012*k, c.Z+0.06*k, wood.Scale(0.9), wood.Scale(1.15))
			m.Rod(c.Add(v3(-0.06*k, 0, 0.04*k)), c.Add(v3(-0.14*k, 0, -0.03*k)), 0.007*k, 0.007*k, 4, wood)
			m.SetMat(MatMetal)
		}
		if wl > 1.2 {
			// 아바레스트: 강철 활과 감개(윈치)
			m.LatheAxis(c.Add(v3(-0.13*k, -0.03*k, 0)), v3(0, 1, 0), 0.06*k, [][2]float64{{0, 0.018 * k}, {1, 0.018 * k}}, 6, metal.Scale(0.7), true)
		}
		m.SetMat(MatFlat)
		m.Rod(pr.Add(v3(-0.02*k, -0.11*k, 0)), c.Add(v3(-0.03*k, 0, 0.01*k)), 0.002*s, 0.002*s, 3, hexc(0xe8e4d8))
		m.Rod(pr.Add(v3(-0.02*k, 0.11*k, 0)), c.Add(v3(-0.03*k, 0, 0.01*k)), 0.002*s, 0.002*s, 3, hexc(0xe8e4d8))
	case WGun:
		c := lerp3(hand, handL, 0.5).Add(v3(0, 0, 0.03*s))
		d := v3(1, 0, 0.12).Norm()
		if rest {
			d = v3(0.55, -0.1, 0.83).Norm() // 총구를 위로 비스듬히 받쳐 든다
		}
		if l.Gun > 0 {
			laserGunMesh(m, l.Gun, c, d, s, swing)
			return
		}
		m.SetMat(MatMetal)
		m.Rod(c.Add(d.Mul(-0.06*s)), c.Add(d.Mul(0.3*s)), 0.011*s, 0.01*s, 6, hexc(0x3a3a3c))
		m.SetMat(MatPlank)
		m.Rod(c.Add(d.Mul(-0.17*s)).Add(v3(0, 0, -0.02*s)), c.Add(d.Mul(0.02*s)), 0.02*s, 0.014*s, 5, wood)
		if swing > 0.6 {
			m.SetMat(MatFlat)
			mz := c.Add(d.Mul(0.32 * s))
			m.Glow(hexc(0xffd060), mz, mz.Add(v3(0.06*s, -0.02*s, 0.01*s)), mz.Add(v3(0.06*s, 0.02*s, 0.01*s)))
		}
	case WSling:
		m.SetMat(MatFlat)
		m.Rod(hand, hand.Add(dirSw.Mul(0.16*s)), 0.004*s, 0.004*s, 3, hexc(0xc8b080))
		p := hand.Add(dirSw.Mul(0.16 * s))
		m.Sphere(p.X, p.Y, p.Z, 0.02*s, 5, hexc(0x8a8a8a))
	case WTool:
		// 주민: 도끼 겸 곡괭이
		tip := hand.Add(dirSw.Mul(0.23 * s))
		m.SetMat(MatPlank)
		m.Rod(hand.Add(dirSw.Mul(-0.05*s)), tip, 0.01*s, 0.01*s, 5, wood)
		m.SetMat(MatMetal)
		fw := v3(dirSw.Z, 0, -dirSw.X)
		if fw.X < 0 {
			fw = fw.Mul(-1)
		}
		m.Face(metal.Scale(0.85), tip, tip.Add(fw.Mul(0.06*s)).Add(dirSw.Mul(0.01*s)), tip.Add(fw.Mul(0.065*s)).Add(dirSw.Mul(-0.05*s)), tip.Add(dirSw.Mul(-0.035*s)))
	case WStaff:
		if cd := clergyOf(st.Civ); cd.ok && l.Robe && hdModels {
			clergyItem(m, cd, hand, handL, s, rest, gz, pc)
			break
		}
		m.SetMat(MatPlank)
		bot := hand.Add(v3(0, 0, -0.3*s))
		if rest && hand.Z-gz > 0.3*s {
			bot.Z = gz
		}
		m.Rod(bot, hand.Add(v3(0.01*s, 0, 0.22*s)), 0.011*s, 0.01*s, 5, wood)
		m.SetMat(MatMetal)
		t := hand.Add(v3(0.01*s, 0, 0.22*s))
		m.Rod(t.Add(v3(0, -0.03*s, 0)), t.Add(v3(0, 0.03*s, 0)), 0.006*s, 0.006*s, 4, gold)
		m.Rod(t, t.Add(v3(0, 0, 0.05*s)), 0.006*s, 0.006*s, 4, gold)
	case WTorch:
		tip := hand.Add(dirSw.Mul(0.2 * s))
		m.SetMat(MatPlank)
		m.Rod(hand, tip, 0.012*s, 0.015*s, 5, wood)
		m.SetMat(MatFlat)
		m.Glow(hexc(0xff9020), tip.Add(v3(-0.035*s, 0, 0)), tip.Add(v3(0.035*s, 0, 0)), tip.Add(v3(0, 0, 0.11*s)))
		m.Glow(hexc(0xffe080), tip.Add(v3(-0.015*s, 0, 0.01*s)), tip.Add(v3(0.015*s, 0, 0.01*s)), tip.Add(v3(0, 0, 0.06*s)))
	case WChakram:
		// 안쪽 구멍을 막는 뚜껑 없이, 안팎 두 원 사이의 날만 그린다.
		axis := v3(0, 1, .18+swing*.62).Norm()
		up := v3(1, 0, 0).Cross(axis)
		center := hand.Add(up.Mul(.047 * s))
		m.LatheAxis(center.Sub(axis.Mul(.003*s)), axis, .006*s, [][2]float64{
			{0, .042 * s}, {0, .054 * s}, {.5, .063 * s}, {1, .054 * s}, {1, .042 * s}, {0, .042 * s},
		}, 20, metal, false)
	case WWhip:
		// 일정한 길이의 연검을 손목부터 끝으로 지연시켜 굽힌다.
		p := hand
		for i := 0; i < 18; i++ {
			u := float64(i) / 17
			a := -.15 - .88*u
			if !rest {
				a = 1.15 - 1.55*swing + .78*math.Sin(5*u-3.8*swing)
			}
			q := p.Add(v3(math.Cos(a), .23*math.Sin(3*u-2*swing), math.Sin(a)).Norm().Mul(.021 * s))
			m.Rod(p, q, .005*s, .005*s, 4, metal)
			p = q
		}
	}
	m.SetMat(MatFlat)
}

// ---- 탈것 ----

// drape는 x축으로 누운 몸통 위를 덮는 천이다(각도 ±a0까지 감싸고 가장자리는 bottom 높이까지 늘어뜨림).
func (m *Mesh) drape(x0, x1, cz, ry, rz, a0, bottom float64, c, trim RGB) {
	m.drapeM(MatCloth, x0, x1, cz, ry, rz, a0, bottom, c, trim)
}

// drapeM: 재질을 정한 drape(미늘 마갑은 쇠)
func (m *Mesh) drapeM(mat Mat, x0, x1, cz, ry, rz, a0, bottom float64, c, trim RGB) {
	old := m.SetMat(mat)
	nA, nX := 10, 4
	pt := func(x, a float64) V3 {
		// 몸통 끝으로 갈수록 살짝 좁아진다
		t := (x - x0) / (x1 - x0)
		k := 1 - 0.18*math.Pow(2*t-1, 2)
		return v3(x, math.Sin(a)*ry*k, cz+math.Cos(a)*rz*k)
	}
	sg0 := m.SmoothBegin()
	for i := 0; i < nA; i++ {
		a := -a0 + 2*a0*float64(i)/float64(nA)
		b := -a0 + 2*a0*float64(i+1)/float64(nA)
		for j := 0; j < nX; j++ {
			xa := x0 + (x1-x0)*float64(j)/float64(nX)
			xb := x0 + (x1-x0)*float64(j+1)/float64(nX)
			m.Face(c, pt(xa, a), pt(xb, a), pt(xb, b), pt(xa, b))
		}
	}
	if hdModels && inUnitMesh {
		// 정밀 모형: 옆자락이 아래로 갈수록 주름지며 퍼진다(매끄러운 음영)
		const nP = 16
		for _, sd := range []float64{-1, 1} {
			side := func(j int, v float64) V3 {
				x := x0 + (x1-x0)*float64(j)/nP
				t := pt(x, sd*a0)
				fold := 0.045 * v * v * (0.5 + 0.5*math.Cos(float64(j)*math.Pi*0.5))
				return v3(t.X, t.Y*(1.02+0.04*v+fold), t.Z+(bottom-t.Z)*v)
			}
			for j := 0; j < nP; j++ {
				for k := 0; k < 3; k++ {
					v0, v1 := float64(k)/3, float64(k+1)/3
					m.Face(c.Scale(0.95), side(j, v0), side(j+1, v0), side(j+1, v1), side(j, v1))
				}
				// 금색 단
				m.SetMat(MatFlat)
				o := v3(0, sd*0.003, 0)
				a, b := side(j, 1).Add(o), side(j+1, 1).Add(o)
				m.Face(trim, a.Add(v3(0, 0, 0.025)), b.Add(v3(0, 0, 0.025)), b, a)
				m.SetMat(mat)
			}
		}
		m.SmoothEnd(sg0)
		m.SetMat(old)
		return
	}
	m.SmoothEnd(sg0)
	for _, sd := range []float64{-1, 1} {
		for j := 0; j < nX; j++ {
			xa := x0 + (x1-x0)*float64(j)/float64(nX)
			xb := x0 + (x1-x0)*float64(j+1)/float64(nX)
			ta, tb := pt(xa, sd*a0), pt(xb, sd*a0)
			ba, bb := v3(ta.X, ta.Y*1.04, bottom), v3(tb.X, tb.Y*1.04, bottom)
			m.Face(c.Scale(0.92), ta, tb, bb, ba)
			// 금색 단
			m.SetMat(MatFlat)
			o := v3(0, sd*0.004, 0)
			m.Face(trim, ba.Add(o).Add(v3(0, 0, 0.025)), bb.Add(o).Add(v3(0, 0, 0.025)), bb.Add(o), ba.Add(o))
			m.SetMat(mat)
		}
	}
	m.SetMat(old)
}

// horseMesh는 말 모형을 만들고 기수가 앉을 자리를 돌려준다.
func horseMesh(m *Mesh, coat RGB, barding bool, pc RGB, walk float64, s float64) V3 {
	old := m.SetMat(MatFur)
	defer m.SetMat(old)
	s *= 1.14
	P := func(x, y, z float64) V3 { return v3(x*s, y*s, z*s) }
	leg := coat.Scale(0.82)
	mane := coat.Scale(0.45)
	hoof := hexc(0x2a221a)
	h := 0.31
	if hdModels {
		return horseMeshHD(m, coat, barding, pc, walk, s, h, leg, mane, hoof)
	}
	// 다리(대각선 걸음)
	for _, lg := range [][3]float64{{0.17, 0.06, 1}, {0.17, -0.06, -1}, {-0.16, 0.06, -1}, {-0.16, -0.06, 1}} {
		m.Begin(1)
		a := walk * lg[2] * 0.38
		top := P(lg[0], lg[1], h+0.02)
		knee := top.Add(v3(math.Sin(a)*0.15*s, 0, -math.Cos(a)*0.15*s))
		bend := math.Max(0, -a) * 0.9
		if lg[0] < 0 {
			bend = math.Max(0, a) * -0.5
		}
		foot := knee.Add(v3(math.Sin(a+bend)*0.14*s, 0, -math.Cos(a+bend)*0.14*s))
		if foot.Z < 0.02*s {
			foot.Z = 0.02 * s
		}
		m.SetMat(MatFur)
		lk := ternF(hdModels, 1.3, 1)
		m.Rod(top, knee, 0.03*s*lk, 0.02*s*lk, 6, leg)
		m.Rod(knee, foot, 0.017*s*lk, 0.015*s*lk, 6, leg.Scale(0.9))
		m.SetMat(MatFlat)
		m.Frustum(foot.X, foot.Y, foot.Z-0.022*s, 0.025*s, 0.021*s, 0.016*s, 6, hoof)
	}
	bc := coat
	m.Begin(1)
	m.SetMat(MatFur)
	// 몸통: 가슴·배·엉덩이
	m.Ellipsoid(P(-0.24, 0, h+0.1), P(0.25, 0, h+0.1), 0.105*s, 12, bc)
	m.Sphere(0.18*s, 0, (h+0.105)*s, 0.1*s, 10, bc)
	m.Sphere(-0.17*s, 0, (h+0.12)*s, 0.108*s, 10, bc)
	// 목과 갈기
	m.Begin(1)
	n0, n1 := P(0.22, 0, h+0.15), P(0.34, 0, h+0.34)
	m.Rod(n0, n1, 0.058*s, 0.038*s, 8, bc)
	m.SetMat(MatFur)
	for i := 0; i < 5; i++ {
		t := float64(i) / 5
		p := lerp3(n0, n1, t).Add(v3(-0.04*s, 0, 0.04*s))
		q := lerp3(n0, n1, t+0.22).Add(v3(-0.04*s, 0, 0.045*s))
		m.Face(mane, p.Add(v3(0, -0.012*s, 0)), q.Add(v3(0, -0.012*s, 0)), q.Add(v3(-0.04*s, 0, -0.03*s)), p.Add(v3(-0.04*s, 0, -0.03*s)))
		m.Face(mane, p.Add(v3(0, 0.012*s, 0)), q.Add(v3(0, 0.012*s, 0)), q.Add(v3(-0.04*s, 0, -0.03*s)), p.Add(v3(-0.04*s, 0, -0.03*s)))
	}
	// 머리
	m.Begin(1)
	hd := P(0.35, 0, h+0.36)
	m.Ellipsoid(hd.Add(v3(-0.03*s, 0, 0.01*s)), hd.Add(v3(0.13*s, 0, -0.06*s)), 0.036*s, 8, bc)
	m.Sphere(hd.X+0.12*s, hd.Y, hd.Z-0.055*s, 0.028*s, 7, bc.Scale(0.75))
	for _, d := range []float64{-1, 1} {
		m.Cone(hd.X-0.01*s, hd.Y+d*0.018*s, hd.Z+0.02*s, 0.05*s, 0.012*s, 4, bc.Scale(0.9))
		m.SetMat(MatFlat)
		m.Sphere(hd.X+0.03*s, hd.Y+d*0.031*s, hd.Z-0.0*s, 0.007*s, 4, hexc(0x0a0a0a))
		m.SetMat(MatFur)
	}
	// 고삐
	m.SetMat(MatFlat)
	m.Rod(hd.Add(v3(0.1*s, -0.03*s, -0.05*s)), P(0.08, -0.07, h+0.22), 0.003*s, 0.003*s, 3, hexc(0x3a2414))
	m.Rod(hd.Add(v3(0.1*s, 0.03*s, -0.05*s)), P(0.08, 0.07, h+0.22), 0.003*s, 0.003*s, 3, hexc(0x3a2414))
	// 꼬리
	m.Begin(1)
	m.SetMat(MatFur)
	tw := walk * 0.03
	m.Rod(P(-0.27, 0, h+0.16), P(-0.36, tw, h+0.02), 0.026*s, 0.016*s, 6, mane)
	m.Rod(P(-0.36, tw, h+0.02), P(-0.38, tw*1.5, h-0.12), 0.016*s, 0.006*s, 6, mane)
	// 안장과 안장 깔개
	m.Begin(1)
	m.SetMat(MatCloth)
	cloth := pc
	if barding && horseKit.lam != (RGB{}) {
		lamellarBarding(m, s, h, hd, n0, n1, horseKit.lam, horseKit.lace)
	} else if barding {
		// 마갑: 몸을 덮어 무릎까지 내려오는 천 + 금색 단
		m.drape(-0.3*s, 0.3*s, (h+0.1)*s, 0.122*s, 0.12*s, 1.75, (h-0.1)*s, cloth, hexc(0xd8b040))
		m.SetMat(MatMetal)
		// 말 머리 투구
		m.Ellipsoid(hd.Add(v3(0.0, 0, 0.015*s)), hd.Add(v3(0.12*s, 0, -0.045*s)), 0.038*s, 8, hexc(0xb8b8c0))
	} else if horseKit.draught {
		// 수레 끄는 말: 가슴걸이·뱃대끈, (있으면) 등덮개와 머리 깃털
		m.SetMat(MatFlat)
		strap := hexc(0x5a3a1e)
		if horseKit.trap != (RGB{}) {
			m.SetMat(MatCloth)
			m.drape(-0.12*s, 0.14*s, (h+0.1)*s, 0.113*s, 0.113*s, 1.25, (h+0.0)*s, horseKit.trap, hexc(0xe0c050))
			m.SetMat(MatFlat)
		}
		m.Rod(P(0.3, -0.07, h+0.13), P(0.3, 0.07, h+0.13), 0.012*s, 0.012*s, 4, strap)
		for _, sd := range []float64{-1, 1} {
			m.Rod(P(0.3, sd*0.07, h+0.13), P(0.1, sd*0.1, h+0.16), 0.009*s, 0.009*s, 4, strap)
		}
		m.LatheAxis(P(0.06, 0, h+0.1), v3(1, 0, 0), 0.014*s, [][2]float64{{0, 0.107 * s}, {1, 0.107 * s}}, 10, strap, false)
		if horseKit.plume != (RGB{}) {
			m.Rod(hd.Add(v3(-0.01*s, 0, 0.03*s)), hd.Add(v3(-0.03*s, 0, 0.13*s)), 0.012*s, 0.022*s, 5, horseKit.plume)
		}
	} else {
		// 안장 깔개
		m.drape(-0.1*s, 0.08*s, (h+0.1)*s, 0.112*s, 0.112*s, 1.2, (h+0.05)*s, cloth, hexc(0xe0c050))
		if horseKit.tassel {
			eaTack(m, s, h)
		}
	}
	m.SetMat(MatFlat)
	if !horseKit.draught {
		m.Box(-0.08*s, -0.07*s, (h+0.2)*s, 0.07*s, 0.07*s, (h+0.23)*s, hexc(0x5a3a1e), hexc(0x6a4424))
	}
	if hdModels {
		hdHorse(m, s, h, hd, bc, mane, pc, barding)
	}
	return P(-0.01, 0, h+0.23)
}

func camelMesh(m *Mesh, walk float64, s float64) V3 {
	old := m.SetMat(MatFur)
	defer m.SetMat(old)
	if hdModels {
		return camelBodyHD(m, walk, s)
	}
	P := func(x, y, z float64) V3 { return v3(x*s, y*s, z*s) }
	coat := hexc(0xc8a46a)
	h := 0.4
	for _, lg := range [][3]float64{{0.16, 0.06, 1}, {0.16, -0.06, -1}, {-0.15, 0.06, -1}, {-0.15, -0.06, 1}} {
		m.Begin(1)
		a := walk * lg[2] * 0.35
		top := P(lg[0], lg[1], h)
		knee := top.Add(v3(math.Sin(a)*0.2*s, 0, -math.Cos(a)*0.2*s))
		foot := knee.Add(v3(math.Sin(a*0.5)*0.19*s, 0, -math.Cos(a*0.5)*0.19*s))
		m.Rod(top, knee, 0.026*s, 0.018*s, 6, coat.Scale(0.88))
		m.Rod(knee, foot, 0.016*s, 0.016*s, 6, coat.Scale(0.85))
		m.Sphere(foot.X+0.01*s, foot.Y, foot.Z+0.008*s, 0.022*s, 6, coat.Scale(0.7))
	}
	m.Begin(1)
	m.Ellipsoid(P(-0.22, 0, h+0.06), P(0.22, 0, h+0.06), 0.1*s, 12, coat)
	m.Sphere(-0.03*s, 0, (h+0.16)*s, 0.09*s, 10, coat.Scale(1.04))
	// 안장 천
	m.SetMat(MatCloth)
	for _, d := range []float64{-1, 1} {
		m.Face(hexc(0xa83a2a), P(-0.14, d*0.09, h+0.18), P(0.08, d*0.09, h+0.18), P(0.07, d*0.11, h+0.02), P(-0.13, d*0.11, h+0.02))
	}
	m.SetMat(MatFur)
	// 휜 목과 머리
	m.Begin(1)
	n0, n1, n2 := P(0.2, 0, h+0.08), P(0.32, 0, h+0.15), P(0.33, 0, h+0.38)
	m.Rod(n0, n1, 0.045*s, 0.035*s, 7, coat)
	m.Rod(n1, n2, 0.035*s, 0.03*s, 7, coat)
	m.Ellipsoid(n2.Add(v3(-0.02*s, 0, 0.02*s)), n2.Add(v3(0.12*s, 0, -0.02*s)), 0.032*s, 8, coat)
	m.Rod(P(-0.22, 0, h+0.1), P(-0.27, 0, h-0.08), 0.012*s, 0.006*s, 4, coat.Scale(0.6))
	return P(-0.05, 0, h+0.24)
}

func elephantMesh(m *Mesh, walk float64, s float64, howdah int, st *ArtStyle, pc RGB) V3 {
	old := m.SetMat(MatRock)
	defer m.SetMat(old)
	skin := hexc(0x8a8680)
	h := 0.44
	if hdModels {
		elephantBodyHD(m, walk, s, h, skin)
	} else {
		elephantOld(m, walk, s, h, skin)
	}
	// 장식 깔개(플레이어 색 + 금테)
	m.Begin(1)
	m.SetMat(MatCloth)
	m.drape(-0.26*s, 0.22*s, (h+ternF(hdModels, 0.16, 0.14))*s, ternF(hdModels, 0.262, 0.24)*s, ternF(hdModels, 0.3, 0.24)*s, 1.35, (h+0.02)*s, pc, hexc(0xd8b040))
	if hdModels {
		// 정밀 코끼리는 등이 더 높다: 가마·기수를 그만큼 올린다
		h += 0.05
	}
	return elephantHowdah(m, s, h, howdah, st, pc)
}

// elephantOld: 예전 단순 코끼리 몸(REALMS_LOWDETAIL)
func elephantOld(m *Mesh, walk, s, h float64, skin RGB) {
	P := func(x, y, z float64) V3 { return v3(x*s, y*s, z*s) }
	for _, lg := range [][3]float64{{0.2, 0.12, 1}, {0.2, -0.12, -1}, {-0.22, 0.12, -1}, {-0.22, -0.12, 1}} {
		m.Begin(1)
		a := walk * lg[2] * 0.22
		top := P(lg[0], lg[1], h)
		foot := top.Add(v3(math.Sin(a)*h*s, 0, -math.Cos(a)*h*s))
		m.Rod(top, foot, 0.068*s, 0.06*s, 9, skin.Scale(0.92))
		m.SetMat(MatFlat)
		for _, t := range []float64{-0.5, 0, 0.5} {
			m.Sphere(foot.X+0.055*s, foot.Y+t*0.06*s, foot.Z+0.015*s, 0.012*s, 4, hexc(0xe8e0d0))
		}
		m.SetMat(MatRock)
	}
	m.Begin(1)
	m.Ellipsoid(P(-0.36, 0, h+0.14), P(0.32, 0, h+0.16), 0.23*s, 14, skin)
	// 머리·귀·코·엄니
	m.Begin(1)
	m.Sphere(0.38*s, 0, (h+0.27)*s, 0.15*s, 12, skin)
	for _, d := range []float64{-1, 1} {
		var ear []V3
		for i := 0; i < 8; i++ {
			a := float64(i) / 7 * math.Pi
			ear = append(ear, P(0.3-0.06*math.Sin(a), d*(0.12+0.16*math.Sin(a)), h+0.38-0.3*float64(i)/7))
		}
		m.Face(skin.Scale(0.88), ear...)
		m.SetMat(MatFlat)
		m.Rod(P(0.44, d*0.06, h+0.16), P(0.6, d*0.09, h+0.1), 0.022*s, 0.006*s, 6, hexc(0xf0ead8))
		m.SetMat(MatRock)
	}
	trunk := []V3{P(0.5, 0, h+0.25), P(0.57, 0, h+0.05), P(0.6, 0, h-0.15), P(0.62+walk*0.02, 0, h-0.33)}
	for i := 0; i+1 < len(trunk); i++ {
		r0 := 0.055 - float64(i)*0.012
		m.Rod(trunk[i], trunk[i+1], r0*s, (r0-0.012)*s, 8, skin.Scale(0.95))
	}
	m.Rod(P(-0.38, 0, h+0.2), P(-0.44, 0, h-0.05), 0.014*s, 0.008*s, 4, skin.Scale(0.8))
}

// elephantHowdah: 등 위 가마(하우다)·탑. 기수 자리를 돌려준다
func elephantHowdah(m *Mesh, s, h float64, howdah int, st *ArtStyle, pc RGB) V3 {
	P := func(x, y, z float64) V3 { return v3(x*s, y*s, z*s) }
	if howdah > 0 {
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Box(-0.17*s, -0.15*s, (h+0.37)*s, 0.13*s, 0.15*s, (h+0.52)*s, st.Wood, st.Wood.Scale(1.1))
		for _, c := range [][2]float64{{-0.16, -0.14}, {0.12, -0.14}, {-0.16, 0.14}, {0.12, 0.14}} {
			m.Rod(P(c[0], c[1], h+0.52), P(c[0], c[1], h+0.72), 0.01*s, 0.01*s, 4, st.Wood)
		}
		if howdah != 2 {
			m.SetMat(MatCloth)
			m.Pyramid(-0.19*s, -0.17*s, 0.15*s, 0.17*s, (h+0.72)*s, 0.12*s, pc.Mix(hexc(0xd8b040), 0.3))
		}
		if howdah == 2 {
			m.SetMat(MatPlank)
			m.Rod(P(-0.05, -0.2, h+0.62), P(-0.05, 0.2, h+0.62), 0.015*s, 0.015*s, 4, st.Wood)
			m.Box(-0.2*s, -0.02*s, (h+0.56)*s, 0.3*s, 0.02*s, (h+0.6)*s, st.Wood, st.Wood)
		}
		return P(-0.02, 0, h+0.38)
	}
	return P(0.12, 0, h+0.37)
}

// ---- 공성·배 ----

// wheel은 바퀴살이 있는 나무 바퀴(축은 y 방향)
func wheel(m *Mesh, c V3, r float64, col RGB) {
	old := m.SetMat(MatPlank)
	m.Begin(1)
	n := 12
	for i := 0; i < n; i++ {
		a0 := float64(i) / float64(n) * 2 * math.Pi
		a1 := float64(i+1) / float64(n) * 2 * math.Pi
		p0 := c.Add(v3(math.Cos(a0)*r, 0, math.Sin(a0)*r))
		p1 := c.Add(v3(math.Cos(a1)*r, 0, math.Sin(a1)*r))
		q0 := c.Add(v3(math.Cos(a0)*r*0.8, 0, math.Sin(a0)*r*0.8))
		q1 := c.Add(v3(math.Cos(a1)*r*0.8, 0, math.Sin(a1)*r*0.8))
		for _, dy := range []float64{-0.012, 0.012} {
			o := v3(0, dy, 0)
			m.Face(col, p0.Add(o), p1.Add(o), q1.Add(o), q0.Add(o))
		}
		m.Face(col.Scale(0.85), p0.Add(v3(0, -0.012, 0)), p1.Add(v3(0, -0.012, 0)), p1.Add(v3(0, 0.012, 0)), p0.Add(v3(0, 0.012, 0)))
	}
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * math.Pi
		m.Rod(c.Add(v3(math.Cos(a)*r*0.82, 0, math.Sin(a)*r*0.82)), c.Add(v3(-math.Cos(a)*r*0.82, 0, -math.Sin(a)*r*0.82)), r*0.06, r*0.06, 4, col.Scale(0.9))
	}
	m.SetMat(MatMetal)
	m.LatheAxis(c.Add(v3(0, -0.02, 0)), v3(0, 1, 0), 0.04, [][2]float64{{0, r * 0.18}, {1, r * 0.18}}, 8, hexc(0x4a4a4a), true)
	m.SetMat(old)
}

func siegeMesh(m *Mesh, kind string, st *ArtStyle, pc RGB, anim float64, tier int) {
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	wood := st.Wood.Mix(hexc(0x8a6a44), 0.3)
	iron := hexc(0x4a4a4e)
	f := frameFor(st)
	switch kind {
	case "hwacha":
		hwachaMesh(m, st, pc, anim, tier)
	case "ram":
		for _, x := range []float64{-0.22, 0.22} {
			for _, y := range []float64{-0.17, 0.17} {
				f.wheel(m, x, y, .09)
			}
		}
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Box(-0.32, -0.15, 0.09, 0.32, 0.15, 0.32, wood, wood)
		ramCover(m, st, pc, tier)
		m.SetMat(MatFlat)
		m.Flag(-0.28, 0, 0.5, 0.3, pc)
		m.Begin(1)
		m.SetMat(MatLog)
		m.Rod(v3(0.1+anim*0.1, 0, 0.22), v3(0.5+anim*0.1, 0, 0.22), 0.055, 0.055, 8, wood.Scale(0.85))
		m.SetMat(MatMetal)
		m.Lathe(0.5+anim*0.1, 0, 0.16, 0.12, [][2]float64{{0, 0.06}, {0.5, 0.07}, {1, 0.06}}, 8, iron, true)
		m.Sphere(0.56+anim*0.1, 0, 0.22, 0.06, 8, iron)
	case "stonecart":
		for _, x := range []float64{-0.18, 0.18} {
			for _, y := range []float64{-0.17, 0.17} {
				f.wheel(m, x, y, .07)
			}
		}
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Box(-0.28, -0.15, 0.07, 0.28, 0.15, 0.15, wood, wood)
		for _, y := range []float64{-0.12, 0.12} {
			m.Rod(v3(0.06, y, 0.15), v3(0.06, y, 0.42), 0.022, 0.02, 5, wood)
			m.Rod(v3(-0.12, y, 0.15), v3(0.06, y, 0.42), 0.018, 0.018, 4, wood.Scale(0.9))
		}
		m.Rod(v3(0.06, -0.14, 0.42), v3(0.06, 0.14, 0.42), 0.025, 0.025, 6, wood.Scale(0.85))
		// 감개(윈치)
		m.SetMat(MatLog)
		m.LatheAxis(v3(-0.18, -0.13, 0.2), v3(0, 1, 0), 0.26, [][2]float64{{0, 0.04}, {1, 0.04}}, 8, wood.Scale(0.75), true)
		m.Begin(1)
		m.SetMat(MatPlank)
		a := 0.3 + anim*1.2
		tip := v3(0.08-math.Cos(a)*0.46, 0, 0.18+math.Sin(a)*0.46)
		m.Rod(v3(0.12, 0, 0.18), tip, 0.026, 0.02, 5, wood)
		m.SetMat(MatCloth)
		m.Lathe(tip.X, tip.Y, tip.Z-0.03, 0.06, [][2]float64{{0, 0.01}, {0.5, 0.06}, {1, 0.05}}, 8, hexc(0x6a4a2a), false)
		m.SetMat(MatRock)
		if anim < .78 {
			m.Sphere(tip.X, tip.Y, tip.Z+0.03, 0.04+0.008*float64(tier), 6, hexc(0x8a8a86))
		}
		if tier >= 1 {
			// 강화형: 팔과 틀을 감은 쇠띠
			m.SetMat(MatMetal)
			for _, t := range []float64{0.3, 0.6} {
				p := lerp3(v3(0.12, 0, 0.18), tip, t)
				m.LatheAxis(p.Add(tip.Sub(v3(0.12, 0, 0.18)).Norm().Mul(-0.01)), tip.Sub(v3(0.12, 0, 0.18)), 0.025, [][2]float64{{0, 0.03}, {1, 0.03}}, 6, iron, true)
			}
			for _, y := range []float64{-0.151, 0.151} {
				m.Face(iron, v3(-0.2, y, 0.07), v3(-0.16, y, 0.07), v3(-0.16, y, 0.15), v3(-0.2, y, 0.15))
				m.Face(iron, v3(0.16, y, 0.07), v3(0.2, y, 0.07), v3(0.2, y, 0.15), v3(0.16, y, 0.15))
			}
		}
		stoneFrame(m, st, pc, tier)
	case "boltcart":
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Rod(v3(0, 0, 0), v3(0, 0, 0.22), 0.03, 0.03, 6, wood)
		boltCarriage(m, st, pc, tier)
		m.SetMat(MatPlank)
		m.Begin(1)
		m.Box(-0.24, -0.035, 0.22, 0.26, 0.035, 0.28, wood, wood.Scale(1.1))
		m.SetMat(MatMetal)
		m.Box(0.1, -0.06, 0.2, 0.18, 0.06, 0.3, iron, iron)
		m.SetMat(MatPlank)
		m.Rod(v3(0.14, -0.06, 0.26), v3(0.08, -0.26, 0.27), 0.016, 0.012, 4, wood)
		m.Rod(v3(0.14, 0.06, 0.26), v3(0.08, 0.26, 0.27), 0.016, 0.012, 4, wood)
		m.SetMat(MatFlat)
		m.Rod(v3(0.08, -0.26, 0.27), v3(-0.18+anim*0.1, 0, 0.29), 0.003, 0.003, 3, hexc(0xe8e0d0))
		m.Rod(v3(0.08, 0.26, 0.27), v3(-0.18+anim*0.1, 0, 0.29), 0.003, 0.003, 3, hexc(0xe8e0d0))
		m.SetMat(MatMetal)
		if anim < .78 {
			m.Rod(v3(-0.15, 0, 0.3), v3(0.38, 0, 0.3), 0.008, 0.006, 4, st.Metal)
		}
		if tier >= 1 {
			// 중형 쇠뇌: 사수 보호 철판
			m.Face(iron, v3(0.2, -0.12, 0.2), v3(0.2, 0.12, 0.2), v3(0.2, 0.1, 0.42), v3(0.2, -0.1, 0.42))
			m.Face(iron.Scale(1.2), v3(0.201, -0.02, 0.27), v3(0.201, 0.02, 0.27), v3(0.201, 0.02, 0.33), v3(0.201, -0.02, 0.33))
		}
	case "cannon", "organ":
		f.wheel(m, -.02, .17, .13)
		f.wheel(m, -.02, -.17, .13)
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Box(-0.42, -0.06, 0.06, 0.12, 0.06, 0.17, wood, wood)
		m.Box(-0.08, -0.15, 0.1, 0.06, 0.15, 0.16, wood.Scale(0.9), wood)
		m.Begin(1)
		m.SetMat(MatMetal)
		if kind == "organ" {
			for i := -2; i <= 2; i++ {
				m.Rod(v3(-0.08, float64(i)*0.04, 0.21), v3(0.32, float64(i)*0.04, 0.23), 0.017, 0.015, 6, iron)
			}
			m.Box(-0.1, -0.11, 0.17, 0.0, 0.11, 0.25, wood, wood)
		} else {
			bronze := hexc(0x5a5040)
			m.LatheAxis(v3(-0.14, 0, 0.19), v3(1, 0, 0.12), 0.58, [][2]float64{{0, 0.04}, {0.05, 0.075}, {0.25, 0.068}, {0.3, 0.075}, {0.85, 0.055}, {0.92, 0.062}, {1, 0.058}}, 10, bronze, true)
			m.SetMat(MatFlat)
			m.Sphere(-0.15, 0, 0.19, 0.03, 5, bronze)
		}
		gunChocks(m, st, pc, tier)
	case "counterweight":
		m.Begin(1)
		m.SetMat(MatLog)
		m.Box(-0.45, -0.28, 0.04, 0.45, 0.28, 0.12, wood, wood)
		m.SetMat(MatPlank)
		for _, y := range []float64{-0.2, 0.2} {
			f.plate(m, st, pc, 0, y*1.07, .51, .104)
			m.Rod(v3(-0.28, y, 0.12), v3(0, y, 0.95), 0.03, 0.026, 5, wood)
			m.Rod(v3(0.28, y, 0.12), v3(0, y, 0.95), 0.03, 0.026, 5, wood)
			m.Rod(v3(-0.15, y, 0.5), v3(0.15, y, 0.5), 0.018, 0.018, 4, wood.Scale(0.9))
		}
		m.SetMat(MatMetal)
		m.LatheAxis(v3(0, -0.24, 0.95), v3(0, 1, 0), 0.48, [][2]float64{{0, 0.025}, {1, 0.025}}, 6, iron, true)
		m.Begin(1)
		m.SetMat(MatPlank)
		a := 0.6 + anim*1.6
		tip := v3(-math.Cos(a)*0.9, 0, 0.95+math.Sin(a)*0.9)
		cw := v3(math.Cos(a)*0.26, 0, 0.95-math.Sin(a)*0.26)
		m.Rod(cw, tip, 0.035, 0.02, 6, wood)
		m.Box(cw.X-0.12, -0.12, cw.Z-0.24, cw.X+0.12, 0.12, cw.Z-0.02, wood.Scale(0.7), wood.Scale(0.8))
		m.SetMat(MatMetal)
		m.Box(cw.X-0.125, -0.125, cw.Z-0.16, cw.X+0.125, 0.125, cw.Z-0.13, iron, iron)
		m.SetMat(MatFlat)
		m.Rod(tip, tip.Add(v3(0.05, 0, -0.25)), 0.004, 0.004, 3, hexc(0xc8b080))
		m.Flag(0.4, 0.25, 0.12, 0.35, pc)
	case "trebpacked":
		// 바퀴 달린 받침 위에 접은 틀과 팔을 눕혀 실었다
		m.Begin(1)
		m.SetMat(MatLog)
		m.Box(-0.55, -0.24, 0.16, 0.55, 0.24, 0.26, wood, wood)
		for _, x := range []float64{-0.38, 0.38} {
			for _, y := range []float64{-0.27, 0.27} {
				f.wheel(m, x, y, .15)
			}
		}
		m.SetMat(MatPlank)
		for _, y := range []float64{-0.16, 0.16} {
			m.Rod(v3(-0.45, y, 0.28), v3(0.2, y, 0.52), 0.028, 0.024, 5, wood)
			m.Rod(v3(0.45, y, 0.28), v3(0.2, y, 0.52), 0.028, 0.024, 5, wood)
		}
		m.Rod(v3(-0.7, 0, 0.36), v3(0.75, 0, 0.6), 0.035, 0.022, 6, wood.Scale(0.95))
		m.Box(-0.42, -0.13, 0.26, -0.18, 0.13, 0.46, wood.Scale(0.7), wood.Scale(0.8))
		m.SetMat(MatMetal)
		m.Box(-0.425, -0.135, 0.36, -0.175, 0.135, 0.39, iron, iron)
		m.SetMat(MatFlat)
		m.Flag(0.5, 0.2, 0.26, 0.35, pc)
		for _, s := range []float64{-1, 1} {
			f.plate(m, st, pc, -.30, s*.15, .362, .071)
		}
	case "tower":
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Box(-0.32, -0.32, 0.06, 0.32, 0.32, 1.25, wood, wood)
		m.SetMat(MatFur)
		for z := 0.3; z < 1.2; z += 0.3 {
			m.Box(-0.33, -0.33, z, 0.33, 0.33, z+0.04, hexc(0x6a4a2a), hexc(0x6a4a2a))
		}
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Crenel(-0.32, -0.32, 0.32, 0.32, 1.25, 0.07, wood)
		m.SetMat(MatFlat)
		m.Flag(0, 0, 1.25, 0.4, pc)
		towerPanels(m, st, pc)
		for _, x := range []float64{-0.26, 0.26} {
			for _, y := range []float64{-0.33, 0.33} {
				f.wheel(m, x, y, .08)
			}
		}
	}
}

func ternF(c bool, a, b float64) float64 {
	if c {
		return a
	}
	return b
}
