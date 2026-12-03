package main

import "math"

// 문명권별 갑옷·복식(군사 유닛의 몸통 위에 덧입힌다)
//   두정갑(조선·명·여진·거란·베트남): 무릎까지 오는 천 외투 안에 쇠미늘을 대고 겉에 놋쇠 징을 줄줄이 박았다. 높은 깃.
//   일본 갑주: 옻칠한 미늘을 가로로 엮은 동(胴), 갈래 진 허리 미늘(구사즈리), 네모난 어깨 미늘(소데).
//   서유럽 서코트: 사슬 갑옷 위에 문장을 그린 민소매 겉옷.
//   카프탄(이슬람권·캅카스·동유럽): 앞을 여미는 무릎 길이 외투와 넓은 허리띠.
//   델(초원): 오른쪽으로 여미는 긴 옷, 털 깃, 무장하면 가죽·쇠 미늘 갑옷.
//   클리바니온(비잔티움·로마): 미늘 흉갑과 가죽 띠 치마(프테루게스).
//   칠타 하자르 마샤(인도): '천 개의 못' 솜 외투(징 박음)와 허리 천(파트카).
//   익카우이필리(메소아메리카): 두꺼운 흰 솜 누비 조끼.
//   운쿠(안데스): 무릎까지 오는 통옷, 허리의 토카푸(네모 무늬) 띠.
//   부부(서아프리카): 넓은 겉옷과 가슴 수.
//   삼폿(동남아): 감아 입는 짧은 치마와 금 목장식.

type costume int

const (
	cNone costume = iota
	cDujeong
	cJapan
	cSurcoat
	cKaftan
	cSteppe
	cKlibanion
	cChilta
	cQuilt
	cAndes
	cAfrica
	cSEA
	cHan // 한·삼국: 긴 포 위 찰갑 조끼
)

func costumeOf(st *ArtStyle) costume {
	if c, ok := civCostume[st.Civ]; ok {
		return c
	}
	switch st.Civ {
	case "goguryeo", "baekje", "silla":
		return cHan // 찰갑(미늘) 위주의 삼국 갑옷
	case "siam_realm":
		return cSEA
	case "nihon":
		return cJapan
	case "caowei", "shuhan", "dongwu":
		if st.Key == "eastasia" {
			return cHan
		}
	case "ulus":
		if st.Key == "steppe" {
			return cDujeong // 징 박은 델(하탕구 데겔)
		}
	case "daiviet":
		return cDujeong
	case "hunnic", "kipchaks", "timurid":
		return cSteppe
	case "eastrome", "roma":
		return cKlibanion
	case "norse", "denmark", "rusnorse", "heptarchy", "gaels", "gothia":
		return cNone // 사슬 갑옷과 튜닉 그대로
	}
	switch st.Key {
	case "hellenic", "thrace", "levant_anc", "anatolia_anc":
		return cKlibanion // 아마 흉갑과 가죽 띠 치마(프테루게스)
	case "persia_anc", "mesopotamia":
		return cKaftan
	case "yamato":
		return cJapan
	case "egypt", "dongson", "india_anc", "minoan", "eastasia_anc":
		return cNone
	case "eastasia":
		return cDujeong
	case "west", "central", "med":
		return cSurcoat
	case "mideast", "caucasus", "easteu":
		return cKaftan
	case "steppe":
		return cSteppe
	case "southasia":
		return cChilta
	case "meso":
		return cQuilt
	case "andes":
		return cAndes
	case "africa":
		return cAfrica
	case "seasia":
		return cSEA
	}
	return cNone
}

// longCoat: 무릎까지 오는 외투를 입는 복식
func (c costume) longCoat() bool {
	switch c {
	case cDujeong, cKaftan, cSteppe, cChilta, cAndes, cAfrica, cHan:
		return true
	}
	return false
}

// coatColor: 외투 색(플레이어 색을 바탕으로 지역 색을 섞는다)
func coatColor(c costume, st *ArtStyle, pc RGB) RGB {
	switch c {
	case cDujeong:
		return pc.Mix(hexc(0x7a1a14), 0.3).Scale(0.85)
	case cJapan:
		return hexc(0x2a2420) // 검은 옻칠
	case cKaftan:
		return pc.Mix(st.Cloth, 0.35)
	case cSteppe:
		return pc.Mix(st.Cloth.Mix(hexc(0x6a4a2a), 0.3), 0.45)
	case cChilta:
		return pc.Mix(hexc(0xc88a2a), 0.4)
	case cQuilt:
		return hexc(0xe8e0cc)
	case cAndes:
		return pc.Mix(st.Cloth, 0.45) // 잉카 흰 운쿠, 마푸체 검은 판초, 무이스카 흰 망토
	case cAfrica:
		return pc.Mix(st.Cloth, 0.55) // 말리 쪽빛, 에티오피아 흰 샴마
	case cSEA:
		return pc.Mix(hexc(0xa8402a), 0.4)
	}
	return pc
}

// studRing: 몸통 둘레에 징(작은 네모)을 박는다. 앞쪽 반 바퀴 이상.
func studRing(m *Mesh, cx, cy, z, r float64, n int, sz float64, col RGB) {
	for i := 0; i < n; i++ {
		a := -2.4 + 4.8*float64(i)/float64(n-1)
		ca, sa := math.Cos(a), math.Sin(a)
		p := v3(cx+ca*r, cy+sa*r, z)
		t := v3(-sa*sz, ca*sz, 0)
		u := v3(0, 0, sz)
		m.Face(col, p.Sub(t).Sub(u), p.Add(t).Sub(u), p.Add(t).Add(u), p.Sub(t).Add(u))
	}
}

// surcoatCharge: 서코트 가슴 무늬(문명마다 십자·X자·문장, 색은 civlook.go). e는 가슴 가운데.
func surcoatCharge(m *Mesh, st *ArtStyle, e V3, s float64, pc RGB) {
	wc := pc.Mix(hexc(0xffffff), 0.65)
	t := civTune[st.Civ]
	if t.chargeC != (RGB{}) {
		wc = t.chargeC
	}
	switch {
	case t.charge == 1:
		m.Face(wc, e.Add(v3(0, -0.03*s, 0.045*s)), e.Add(v3(0, -0.018*s, 0.05*s)), e.Add(v3(0, 0.03*s, -0.045*s)), e.Add(v3(0, 0.018*s, -0.05*s)))
		m.Face(wc, e.Add(v3(0.001*s, 0.03*s, 0.045*s)), e.Add(v3(0.001*s, 0.018*s, 0.05*s)), e.Add(v3(0.001*s, -0.03*s, -0.045*s)), e.Add(v3(0.001*s, -0.018*s, -0.05*s)))
	case t.charge == 2 && st.Emblem != eNone:
		emblemOn(m, st.Emblem, wc, func(a, b float64) V3 { return e.Add(v3(0.001*s, a*0.5*s, b*0.5*s)) }, 0.08)
	default:
		m.Face(wc, e.Add(v3(0, -0.008*s, -0.05*s)), e.Add(v3(0, 0.008*s, -0.05*s)), e.Add(v3(0, 0.008*s, 0.05*s)), e.Add(v3(0, -0.008*s, 0.05*s)))
		m.Face(wc, e.Add(v3(0.001*s, -0.03*s, 0.008*s)), e.Add(v3(0.001*s, 0.03*s, 0.008*s)), e.Add(v3(0.001*s, 0.03*s, 0.022*s)), e.Add(v3(0.001*s, -0.03*s, 0.022*s)))
	}
}

// band: 몸통 둘레 띠
func bodyBand(m *Mesh, cx, cy, z, h, r0, r1 float64, col RGB) {
	m.Lathe(cx, cy, z, h, [][2]float64{{0, r0}, {1, r1}}, 10, col, false)
}

// costumeExtras: 몸통·치마를 그린 뒤 덧입히는 장식
func costumeExtras(m *Mesh, st *ArtStyle, l Look, c costume, base V3, s, hipZ, chestZ float64, coat, pc RGB) {
	m.Begin(1)
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	cx, cy := base.X, base.Y
	Z := func(z float64) float64 { return base.Z + z*s }
	gold := hexc(0xd8b860)
	armed := l.Armor > 0.2
	if l.EA != eaNone {
		eaCostume(m, st, l, base, s, hipZ, chestZ, coat, pc)
		return
	}
	switch c {
	case cDujeong, cChilta:
		studC := gold
		if c == cChilta {
			studC = hexc(0xc8c0b0)
		}
		// 징: 무장이 무거울수록 촘촘하다
		rows := 2 + int(l.Armor*4)
		if !armed {
			rows = 1
		}
		for k := 0; k < rows; k++ {
			f := (float64(k) + 0.5) / float64(rows)
			z := chestZ + 0.03 + f*0.17
			r := 0.064 + 0.016*math.Sin(math.Pi*math.Min(1, f*1.15))
			studRing(m, cx, cy, Z(z), (r+0.003)*s, 9, 0.006*s, studC)
		}
		for k := 0; k < rows; k++ {
			z := hipZ - 0.13 + float64(k)*0.07
			if z < hipZ-0.24 {
				continue
			}
			f := (hipZ - z) / 0.27
			studRing(m, cx, cy, Z(z), (0.07+0.022*f+0.003)*s, 11, 0.006*s, studC)
		}
		// 앞섶 금테와 높은 깃
		front := base.Add(v3(0.068*s, 0, 0))
		m.Face(gold.Scale(0.9), front.Add(v3(0, -0.006*s, (hipZ-0.24)*s)), front.Add(v3(0, 0.006*s, (hipZ-0.24)*s)), front.Add(v3(0.012*s, 0.006*s, (chestZ+0.2)*s)), front.Add(v3(0.012*s, -0.006*s, (chestZ+0.2)*s)))
		bodyBand(m, cx, cy, Z(chestZ+0.215), 0.04*s, 0.062*s, 0.05*s, coat.Scale(0.75))
		if c == cChilta {
			// 허리 천(파트카)
			bodyBand(m, cx, cy, Z(chestZ+0.01), 0.035*s, 0.07*s, 0.069*s, hexc(0xe8d090))
			m.Face(hexc(0xe8d090), base.Add(v3(0.07*s, -0.01*s, (chestZ+0.01)*s)), base.Add(v3(0.07*s, 0.01*s, (chestZ+0.01)*s)), base.Add(v3(0.08*s, 0.016*s, (chestZ-0.14)*s)), base.Add(v3(0.08*s, -0.004*s, (chestZ-0.14)*s)))
		}
	case cJapan:
		// 동: 미늘을 엮은 가로 끈(플레이어 색)
		for k := 0; k < 4; k++ {
			z := chestZ + 0.04 + float64(k)*0.045
			bodyBand(m, cx, cy, Z(z), 0.008*s, (0.068+0.012*float64(k)/3)*s, (0.069+0.012*float64(k)/3)*s, pc.Mix(hexc(0xc04030), 0.3))
		}
		// 구사즈리: 허리 아래로 늘어진 미늘 판 다섯
		for i := 0; i < 5; i++ {
			a := -2.0 + 4.0*float64(i)/4
			ca, sa := math.Cos(a), math.Sin(a)
			top := v3(cx+ca*0.072*s, cy+sa*0.072*s, Z(hipZ-0.02))
			bot := v3(cx+ca*0.095*s, cy+sa*0.095*s, Z(hipZ-0.16))
			t := v3(-sa*0.03*s, ca*0.03*s, 0)
			m.Face(coat, top.Sub(t), top.Add(t), bot.Add(t.Mul(1.2)), bot.Sub(t.Mul(1.2)))
			for k := 1; k < 3; k++ {
				p := lerp3(top, bot, float64(k)/3)
				m.Face(pc.Mix(hexc(0xc04030), 0.3), p.Sub(t).Add(v3(ca*0.002*s, sa*0.002*s, 0)), p.Add(t).Add(v3(ca*0.002*s, sa*0.002*s, 0)), p.Add(t).Add(v3(ca*0.002*s, sa*0.002*s, 0.008*s)), p.Sub(t).Add(v3(ca*0.002*s, sa*0.002*s, 0.008*s)))
			}
		}
		if armed {
			// 소데: 어깨에 늘어진 네모 미늘
			for _, d := range []float64{-1, 1} {
				sh := base.Add(v3(0, d*0.092*s, (chestZ+0.21)*s))
				m.Face(coat, sh.Add(v3(-0.03*s, d*0.01*s, 0)), sh.Add(v3(0.03*s, d*0.01*s, 0)), sh.Add(v3(0.03*s, d*0.03*s, -0.1*s)), sh.Add(v3(-0.03*s, d*0.03*s, -0.1*s)))
				m.Face(pc.Mix(hexc(0xc04030), 0.3), sh.Add(v3(-0.03*s, d*0.022*s, -0.05*s)), sh.Add(v3(0.03*s, d*0.022*s, -0.05*s)), sh.Add(v3(0.03*s, d*0.024*s, -0.06*s)), sh.Add(v3(-0.03*s, d*0.024*s, -0.06*s)))
			}
		}
	case cSurcoat:
		if armed && l.Armor <= 0.5 {
			// 사슬 위 민소매 겉옷(앞·뒤 판, 무릎까지)
			m.SetMat(MatCloth)
			for _, d := range []float64{1, -1} {
				c0 := base.Add(v3(d*0.07*s, 0, (hipZ-0.2)*s))
				c1 := base.Add(v3(d*0.074*s, 0, (chestZ+0.2)*s))
				m.Face(pc, c0.Add(v3(0, -0.055*s, 0)), c0.Add(v3(0, 0.055*s, 0)), c1.Add(v3(0, 0.045*s, 0)), c1.Add(v3(0, -0.045*s, 0)))
			}
			// 가슴 무늬: 문명마다 십자·X자·문장(civlook.go)
			surcoatCharge(m, st, base.Add(v3(0.078*s, 0, (chestZ+0.11)*s)), s, pc)
		}
	case cKaftan:
		// 비스듬히 여민 앞섶과 넓은 허리띠(늘어진 끝)
		trim := coat.Mix(gold, 0.45)
		a := base.Add(v3(0.075*s, 0.045*s, (chestZ+0.2)*s))
		b := base.Add(v3(0.08*s, -0.03*s, (chestZ+0.02)*s))
		m.Face(trim, a, a.Add(v3(0, -0.012*s, 0)), b.Add(v3(0, -0.012*s, 0)), b)
		bodyBand(m, cx, cy, Z(chestZ+0.005), 0.04*s, 0.071*s, 0.07*s, pc.Mix(hexc(0xe8d8a0), 0.5))
		m.Face(pc.Mix(hexc(0xe8d8a0), 0.5), base.Add(v3(0.065*s, 0.03*s, (chestZ+0.01)*s)), base.Add(v3(0.065*s, 0.05*s, (chestZ+0.01)*s)), base.Add(v3(0.075*s, 0.055*s, (chestZ-0.12)*s)), base.Add(v3(0.075*s, 0.038*s, (chestZ-0.12)*s)))
		// 외투 밑단 테
		bodyBand(m, cx, cy, Z(hipZ-0.24), 0.02*s, 0.094*s, 0.093*s, trim)
	case cSteppe:
		fur := hexc(0x8a7050)
		// 털 깃과 오른쪽 여밈
		bodyBand(m, cx, cy, Z(chestZ+0.2), 0.04*s, 0.07*s, 0.058*s, fur)
		a := base.Add(v3(0.075*s, 0.05*s, (chestZ+0.2)*s))
		b := base.Add(v3(0.06*s, -0.06*s, (chestZ+0.05)*s))
		m.Face(fur.Scale(0.9), a, a.Add(v3(0, -0.014*s, 0)), b.Add(v3(0, -0.014*s, 0)), b)
		bodyBand(m, cx, cy, Z(hipZ-0.24), 0.025*s, 0.096*s, 0.095*s, fur)
		if armed {
			// 미늘 갑옷: 가로 띠
			for k := 0; k < 4; k++ {
				z := chestZ + 0.05 + float64(k)*0.04
				bodyBand(m, cx, cy, Z(z), 0.006*s, 0.074*s, 0.076*s, st.Metal.Scale(0.7))
			}
		}
	case cKlibanion:
		if armed {
			for k := 0; k < 5; k++ {
				z := chestZ + 0.04 + float64(k)*0.035
				bodyBand(m, cx, cy, Z(z), 0.005*s, (0.068+0.01*float64(k)/4)*s, (0.07+0.01*float64(k)/4)*s, st.Metal.Scale(0.65))
			}
		}
		// 프테루게스: 허리에 늘어진 가죽 띠
		for i := 0; i < 11; i++ {
			a := -2.5 + 5.0*float64(i)/10
			ca, sa := math.Cos(a), math.Sin(a)
			top := v3(cx+ca*0.073*s, cy+sa*0.073*s, Z(hipZ-0.01))
			bot := v3(cx+ca*0.08*s, cy+sa*0.08*s, Z(hipZ-0.13))
			t := v3(-sa*0.012*s, ca*0.012*s, 0)
			col := ternRGB(i%2 == 0, hexc(0x8a5a2a), pc.Mix(hexc(0x8a5a2a), 0.5))
			m.Face(col, top.Sub(t), top.Add(t), bot.Add(t), bot.Sub(t))
		}
	case cQuilt:
		// 누비 줄
		for k := 0; k < 4; k++ {
			z := chestZ + 0.04 + float64(k)*0.045
			bodyBand(m, cx, cy, Z(z), 0.004*s, 0.075*s, 0.077*s, hexc(0xb8ac90))
		}
		bodyBand(m, cx, cy, Z(hipZ-0.03), 0.06*s, 0.07*s, 0.072*s, pc)
	case cAndes:
		// 토카푸 띠(허리)와 V자 목선. 잉카 군대 운쿠는 흑백 바둑판에 붉은 V자, 마푸체는 검은 판초에 흰 띠
		ca1, ca2, vc, rows := hexc(0xe8c840), hexc(0x1a1a1a), hexc(0xe8c840), 1
		switch st.Civ {
		case "tawantin":
			ca1, ca2, vc, rows = hexc(0x1e1e22), hexc(0xf0ece0), hexc(0xb82a24), 3
		case "arauco":
			ca1, ca2, vc, rows = hexc(0xf0ece0), hexc(0xa8302a), hexc(0xf0ece0), 2
		case "zipa":
			ca1, ca2, vc = hexc(0x7a4a2a), hexc(0x2a4a8a), hexc(0x7a4a2a)
		}
		for r := 0; r < rows; r++ {
			zr := hipZ - 0.04 - 0.026*float64(r)
			rr := 0.082 + 0.004*float64(r)
			for i := 0; i < 12; i++ {
				a := -2.6 + 5.2*float64(i)/11
				col := ternRGB((i+r)%2 == 0, ca1, ca2)
				ca, sa := math.Cos(a), math.Sin(a)
				p := v3(cx+ca*rr*s, cy+sa*rr*s, Z(zr))
				t := v3(-sa*0.012*s, ca*0.012*s, 0)
				u := v3(0, 0, 0.012*s)
				m.Face(col, p.Sub(t).Sub(u), p.Add(t).Sub(u), p.Add(t).Add(u), p.Sub(t).Add(u))
			}
		}
		n0 := base.Add(v3(0.075*s, 0, (chestZ+0.21)*s))
		m.Face(vc, n0.Add(v3(0, -0.035*s, 0)), n0.Add(v3(0, 0.035*s, 0)), n0.Add(v3(0.004*s, 0, -0.06*s)))
	case cAfrica:
		// 가슴 수(기하 무늬)
		e := base.Add(v3(0.078*s, 0, (chestZ+0.12)*s))
		m.Face(hexc(0xd8a840), e.Add(v3(0, -0.035*s, 0.04*s)), e.Add(v3(0, 0.035*s, 0.04*s)), e.Add(v3(0.004*s, 0, -0.04*s)))
		m.Face(hexc(0x2a3a7a), e.Add(v3(0.002*s, -0.018*s, 0.03*s)), e.Add(v3(0.002*s, 0.018*s, 0.03*s)), e.Add(v3(0.006*s, 0, -0.01*s)))
		hem := hexc(0xd8a840)
		if st.Civ == "abyssinia" {
			hem = st.Tunic // 샴마의 붉은 테
		}
		bodyBand(m, cx, cy, Z(hipZ-0.24), 0.02*s, 0.1*s, 0.099*s, hem)
	case cSEA:
		// 삼폿(감아 입는 치마)과 금 목장식
		bodyBand(m, cx, cy, Z(hipZ-0.12), 0.14*s, 0.078*s, 0.07*s, coat)
		m.Face(coat.Scale(0.85), base.Add(v3(0.076*s, -0.01*s, (hipZ-0.12)*s)), base.Add(v3(0.076*s, 0.01*s, (hipZ-0.12)*s)), base.Add(v3(0.072*s, 0.01*s, (hipZ+0.02)*s)), base.Add(v3(0.072*s, -0.01*s, (hipZ+0.02)*s)))
		bodyBand(m, cx, cy, Z(chestZ+0.2), 0.025*s, 0.074*s, 0.06*s, gold)
	}
}
