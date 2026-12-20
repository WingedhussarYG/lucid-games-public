package main

import "math"

// 배: 나라마다 실제로 쓰던 배의 꼴을 따른다.
//   북서유럽 코그·카락(층 높은 이물·고물 망루, 사각 돛), 바이킹 롱쉽(용머리·방패 줄·줄무늬 돛),
//   동유럽 로댜, 지중해 갤리(충각·삼각돛·노), 이베리아 카라벨·나우, 아랍·페르시아 다우(앞으로 기운 삼각돛),
//   오스만 카디르가, 중국 정크(평평한 고물·살 박은 돛·뱃머리 눈), 누선(층층 다락), 일본 세키부네·아타케부네(상자 다락),
//   조선 판옥선·거북선, 동남아 왕실 전투선(나가 머리·정자), 말레이 종(기운 사각돛 탄자), 인도 배(공작 뱃머리·사각 돛),
//   서아프리카 강배(지붕 덮개), 메소아메리카 통나무 카누(방패·덮개), 잉카 발사 뗏목(A자 돛대).

type shipArch int

const (
	aCog shipArch = iota
	aLongship
	aLodya
	aMedGalley
	aIberian
	aDhow
	aOttoman
	aJunk
	aJapan
	aKorea
	aSEAsia
	aMalay
	aIndia
	aCanoe
	aBalsa
	aAfrica
)

var civShipArch = map[string]shipArch{
	"england": aCog, "francia": aCog, "reich": aCog, "burgundy": aCog, "gaels": aLongship, "gothia": aMedGalley,
	"bohemia": aCog, "poland": aCog, "hungary": aLodya, "lithuania": aLodya, "slavia": aLodya, "bulgaria": aLodya,
	"kipchaks": aLodya, "timurid": aLodya, "hunnic": aCanoe, "norse": aLongship, "denmark": aLongship, "rusnorse": aLodya,
	"heptarchy": aLongship, "comuni": aMedGalley, "eastrome": aMedGalley, "sicily": aMedGalley, "roma": aMedGalley,
	"armenia": aMedGalley, "georgia": aMedGalley, "castile": aIberian, "portugal": aIberian, "caliphate": aMedGalley,
	"maghreb": aDhow, "eranshahr": aDhow, "abyssinia": aDhow, "osman": aOttoman, "zhongyuan": aJunk, "shuhan": aJunk,
	"caowei": aJunk, "dongwu": aJunk, "jurchen_jin": aJunk, "khitan_liao": aJunk, "ulus": aJunk, "daiviet": aJunk,
	"nihon": aJapan, "haedong": aKorea, "siam_realm": aSEAsia, "angkor_realm": aSEAsia, "irrawaddy": aSEAsia, "nusantara": aMalay, "hindsultan": aIndia, "paurava": aIndia,
	"bengal": aIndia, "tamil": aIndia, "rajput": aDhow, "mexica": aCanoe, "maya_cities": aCanoe, "tupinamba": aCanoe,
	"arauco": aCanoe, "zipa": aCanoe, "tawantin": aBalsa, "manden": aAfrica,
}

func shipArchOf(st *ArtStyle) shipArch {
	if a, ok := civShipArch[st.Civ]; ok {
		return a
	}
	switch st.Key {
	case "nordic":
		return aLongship
	case "med", "roman", "caucasus":
		return aMedGalley
	case "mideast":
		return aDhow
	case "eastasia":
		return aJunk
	case "seasia", "ayutthaya":
		return aSEAsia
	case "southasia":
		return aIndia
	case "meso", "andes":
		return aCanoe
	case "africa":
		return aAfrica
	case "easteu", "steppe":
		return aLodya
	}
	return aCog
}

// ---- 선체 ----

type hullSpec struct {
	L, W, H        float64 // 반 길이, 반 너비, 뱃전 높이
	bowUp, sternUp float64 // 이물·고물이 솟는 정도
	bowW, sternW   float64 // 0 뾰족, >0 평평한 이물·고물(너비 비율)
	full           float64 // 단면이 통통한 정도(클수록 상자꼴)
	bottom         float64 // 바닥이 좁아지는 정도(0 평저, 0.6 뾰족)
	keel           float64
	strakes        int
}

type hull struct {
	hullSpec
	wood, band RGB
}

func (h *hull) half(t float64) float64 {
	p := h.full
	if p == 0 {
		p = 2.4
	}
	w := math.Sqrt(math.Max(0, 1-math.Pow(math.Abs(t), p)))
	if t < 0 {
		w = math.Max(w, h.sternW)
	} else {
		w = math.Max(w, h.bowW)
	}
	return h.W * w
}

func (h *hull) sheer(t float64) float64 {
	return h.H + h.bowUp*math.Pow(math.Max(0, t), 3) + h.sternUp*math.Pow(math.Max(0, -t), 3)
}

// pt: t -1 고물 ~ 1 이물, side ±1, frac 0 뱃전 ~ 1 바닥
func (h *hull) pt(t, side, frac float64) V3 {
	bt := h.bottom
	if bt == 0 {
		bt = 0.5
	}
	x := t * h.L * (1 - frac*0.08)
	z := h.sheer(t)*(1-frac) + h.keel*frac
	y := side * h.half(t) * (1 - frac*bt)
	return v3(x, y, z)
}

// deckZ: 갑판 높이(뱃전보다 조금 낮다)
func (h *hull) deckZ(t float64) float64 { return h.sheer(t) - 0.03 }

func (h *hull) draw(m *Mesh) {
	m.Begin(1)
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	n := 12
	ns := h.strakes
	if ns == 0 {
		ns = 3
	}
	for _, side := range []float64{-1, 1} {
		for i := 0; i < n; i++ {
			t0 := -1 + 2*float64(i)/float64(n)
			t1 := -1 + 2*float64(i+1)/float64(n)
			for k := 0; k < ns; k++ {
				f0, f1 := float64(k)/float64(ns), float64(k+1)/float64(ns)
				c := h.wood.Scale(1 - float64(k)*0.06)
				if k%2 == 1 {
					c = c.Scale(0.92) // 판자 줄(겹붙임)
				}
				if k == 0 {
					c = h.band
				}
				m.Face(c, h.pt(t0, side, f0), h.pt(t1, side, f0), h.pt(t1, side, f1), h.pt(t0, side, f1))
			}
		}
	}
	// 평평한 이물·고물 판
	for _, t := range []float64{-1, 1} {
		if h.half(t) < 0.01 {
			continue
		}
		var pts []V3
		for k := 0; k <= ns; k++ {
			pts = append(pts, h.pt(t, 1, float64(k)/float64(ns)))
		}
		for k := ns; k >= 0; k-- {
			pts = append(pts, h.pt(t, -1, float64(k)/float64(ns)))
		}
		m.Face(h.wood.Scale(0.85), pts...)
	}
	var deck []V3
	for i := 0; i <= n; i++ {
		t := -1 + 2*float64(i)/float64(n)
		deck = append(deck, h.pt(t, 1, 0.03).Add(v3(0, 0, -0.03)))
	}
	for i := n; i >= 0; i-- {
		t := -1 + 2*float64(i)/float64(n)
		deck = append(deck, h.pt(t, -1, 0.03).Add(v3(0, 0, -0.03)))
	}
	m.Face(h.wood.Mix(hexc(0xc8a878), 0.35), deck...)
}

// ---- 돛·돛대 ----

func mast(m *Mesh, x, z0, h, r float64, wood RGB) {
	if hdModels {
		rigTops = append(rigTops, v3(x, 0, z0+h))
	}
	m.Begin(1)
	old := m.SetMat(MatLog)
	m.Rod(v3(x, 0, z0), v3(x, 0, z0+h), r, r*0.7, 6, wood.Scale(0.8))
	m.SetMat(old)
}

// squareSail: 바람을 받아 부푼 사각 돛. em은 문장(0 없음, 1 십자, 2 줄무늬, 3 원)
func squareSail(m *Mesh, x, z0, z1, w float64, cloth, pc RGB, em int, wood RGB) {
	if curSail.em != 0 && em != 4 {
		em = curSail.em // 문명 돛 무늬(civlook.go)
	}
	m.Begin(1)
	old := m.SetMat(MatCloth)
	b := 0.05 * (z1 - z0) / 0.5 // 부푼 정도
	zm := (z0 + z1) / 2
	a, c := v3(x+0.01, -w, z1), v3(x+0.01, w, z1)
	d, e := v3(x+b, w*0.95, zm), v3(x+b, -w*0.95, zm)
	f, g := v3(x+0.02, w*0.9, z0), v3(x+0.02, -w*0.9, z0)
	switch em {
	case 2: // 세로 줄무늬(바이킹)
		k := 6
		for i := 0; i < k; i++ {
			u0, u1 := float64(i)/float64(k), float64(i+1)/float64(k)
			col := ternRGB(i%2 == 0, pc.Mix(hexc(0xb02a20), 0.4), cloth)
			m.Face(col, lerp3(a, c, u0), lerp3(a, c, u1), lerp3(e, d, u1), lerp3(e, d, u0))
			m.Face(col, lerp3(e, d, u0), lerp3(e, d, u1), lerp3(g, f, u1), lerp3(g, f, u0))
		}
	default:
		m.Face(cloth, a, c, d, e)
		m.Face(cloth, e, d, f, g)
	}
	m.SetMat(MatFlat)
	// sp: 돛 면 위의 점(u -1~1 가로, v 0 아래~1 위), side 앞(+1)·뒤(-1)로 살짝 띄운다
	sp := func(u, v, side float64) V3 {
		k := (u + 1) / 2
		var p V3
		if v >= 0.5 {
			p = lerp3(lerp3(e, d, k), lerp3(a, c, k), (v-0.5)*2)
		} else {
			p = lerp3(lerp3(g, f, k), lerp3(e, d, k), v*2)
		}
		return p.Add(v3(0.007*side, 0, 0))
	}
	rectE := func(col RGB, u0, v0, u1, v1 float64) {
		for _, sd := range []float64{1, -1} {
			for _, vv := range [][2]float64{{v0, math.Min(v1, 0.5)}, {math.Max(v0, 0.5), v1}} {
				if vv[1] <= vv[0] {
					continue
				}
				m.Face(col, sp(u0, vv[0], sd), sp(u1, vv[0], sd), sp(u1, vv[1], sd), sp(u0, vv[1], sd))
			}
		}
	}
	switch em {
	case 1: // 십자
		rectE(pc, -0.12, 0.1, 0.12, 0.9)
		rectE(pc, -0.62, 0.52, 0.62, 0.68)
	case 3: // 둥근 문장
		for _, sd := range []float64{1, -1} {
			for _, half := range [][2]float64{{0, math.Pi}, {math.Pi, 2 * math.Pi}} {
				var pts []V3
				for i := 0; i <= 5; i++ {
					an := half[0] + (half[1]-half[0])*float64(i)/5
					pts = append(pts, sp(0.38*math.Cos(an), 0.5+0.3*math.Sin(an), sd))
				}
				m.Face(pc, pts...)
			}
		}
	case 0:
		// 가운데 띠
		rectE(pc.Mix(cloth, 0.2), -0.98, 0.38, 0.98, 0.56)
	case 5: // 가로 줄무늬
		for i := 0; i < 5; i++ {
			if i%2 == 1 {
				v0 := 0.04 + 0.92*float64(i)/5
				rectE(pc.Mix(hexc(0xb02a20), 0.35), -0.98, v0, 0.98, v0+0.92/5)
			}
		}
	case 6: // 바둑판(마름모 칠)
		for i := 0; i < 4; i++ {
			for j := 0; j < 4; j++ {
				if (i+j)%2 == 0 {
					u0, v0 := -0.96+0.48*float64(i), 0.04+0.23*float64(j)
					rectE(pc.Mix(hexc(0xb02a20), 0.35), u0, v0, u0+0.48, v0+0.23)
				}
			}
		}
	case 7: // 문명 문장
		if st := curSail.st; st != nil && st.Emblem != eNone {
			ec := st.EmCol
			if ec == (RGB{}) {
				ec = pc
			}
			for _, sd := range []float64{1, -1} {
				sd := sd
				emblemOn(m, st.Emblem, ec, func(a, b float64) V3 { return sp(a*4.5, 0.55+b*4.5*0.9, sd*1.4) }, 0.13)
			}
		} else {
			rectE(pc.Mix(cloth, 0.2), -0.98, 0.38, 0.98, 0.56)
		}
	case 4: // 일본 돛: 세로로 이어 붙인 천 폭(이음 줄)과 검은 문장
		for i := 1; i < 6; i++ {
			u := -1 + 2*float64(i)/6
			rectE(cloth.Scale(0.72), u-0.015, 0.02, u+0.015, 0.98)
		}
		for _, sd := range []float64{1, -1} {
			var pts []V3
			for i := 0; i < 10; i++ {
				an := float64(i) / 10 * 2 * math.Pi
				pts = append(pts, sp(0.3*math.Cos(an), 0.55+0.24*math.Sin(an), sd*1.3))
			}
			m.Face(hexc(0x1e1a18), pts...)
		}
	}
	m.SetMat(MatLog)
	m.Rod(v3(x, -w-0.03, z1+0.005), v3(x, w+0.03, z1+0.005), 0.01, 0.01, 4, wood.Scale(0.75))
	m.SetMat(old)
}

// lateenSail: 길게 기운 활대에 단 삼각돛(앞쪽이 낮다)
func lateenSail(m *Mesh, x, z0, mastH, span float64, cloth, pc RGB, wood RGB) {
	m.Begin(1)
	old := m.SetMat(MatLog)
	fore := v3(x+span*0.55, 0.02, z0+mastH*0.25)
	aft := v3(x-span*0.5, 0.02, z0+mastH*1.12)
	m.Rod(fore, aft, 0.009, 0.007, 4, wood.Scale(0.75))
	m.SetMat(MatCloth)
	clew := v3(x-span*0.25, 0.1, z0+0.05)
	belly := lerp3(fore, aft, 0.45).Add(v3(-0.02, 0.08, -mastH*0.25))
	m.Face(cloth, fore, belly, clew)
	m.Face(cloth, belly, aft, clew)
	m.SetMat(MatFlat)
	m.Face(pc, lerp3(fore, aft, 0.75).Add(v3(0, 0.01, 0)), lerp3(aft, clew, 0.3).Add(v3(0, 0.06, 0)), lerp3(fore, aft, 0.95).Add(v3(0, 0.01, 0)))
	m.SetMat(old)
}

// junkSail: 대나무 살을 박은 돛(위가 앞으로 기운 사다리꼴)
func junkSail(m *Mesh, x, z0, z1, w float64, cloth RGB, wood RGB) {
	m.Begin(1)
	old := m.SetMat(MatCloth)
	a, b := v3(x-w*0.55, 0.02, z1), v3(x+w*0.3, 0.02, z1+0.02)
	c, d := v3(x+w*0.45, 0.03, z0), v3(x-w*0.75, 0.03, z0)
	m.Face(cloth, a, b, c, d)
	m.SetMat(MatFlat)
	n := 6
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		p, q := lerp3(a, d, t), lerp3(b, c, t)
		m.Rod(p.Add(v3(0, 0.008, 0)), q.Add(v3(0, 0.008, 0)), 0.005, 0.005, 3, wood.Scale(0.6))
		m.Rod(p.Add(v3(0, -0.006, 0)), q.Add(v3(0, -0.006, 0)), 0.004, 0.004, 3, wood.Scale(0.6))
	}
	m.SetMat(old)
}

// tanjaSail: 말레이 탄자 돛(위아래 활대가 비스듬한 사각 돛)
func tanjaSail(m *Mesh, x, z0, z1, w float64, cloth, wood RGB) {
	m.Begin(1)
	old := m.SetMat(MatCloth)
	a, b := v3(x-w*0.7, 0.03, z1-0.04), v3(x+w*0.5, 0.03, z1+0.06)
	c, d := v3(x+w*0.75, 0.05, z0+0.12), v3(x-w*0.45, 0.05, z0)
	m.Face(cloth, a, b, c, d)
	m.SetMat(MatLog)
	m.Rod(a, b, 0.008, 0.008, 4, wood)
	m.Rod(d, c, 0.008, 0.008, 4, wood)
	m.SetMat(old)
}

// oars: 노(anim에 따라 젓는다). n개를 x0~x1에 고르게
func oars(m *Mesh, h *hull, n int, x0, x1, anim float64, wood RGB) {
	m.Begin(1)
	old := m.SetMat(MatPlank)
	for i := 0; i < n; i++ {
		x := x0 + (x1-x0)*float64(i)/math.Max(1, float64(n-1))
		t := x / h.L
		sw := anim * 0.07
		for _, side := range []float64{-1, 1} {
			p := h.pt(t, side, 0.25)
			m.Rod(p, v3(x-0.04+sw, side*(h.half(t)+0.22), -0.03), 0.006, 0.006, 3, wood)
		}
	}
	m.SetMat(old)
}

// paddlers: 노 젓는 사람 대신 노 자루와 머리만(카누·왕실 배)
func paddles(m *Mesh, h *hull, n int, anim float64, wood, skin RGB) {
	m.Begin(1)
	old := m.SetMat(MatFlat)
	for i := 0; i < n; i++ {
		t := -0.65 + 1.3*float64(i)/math.Max(1, float64(n-1))
		x := t * h.L
		for _, side := range []float64{-1, 1} {
			if (i+int(side+1))%2 == 1 {
				continue
			}
			p := h.pt(t, side, 0)
			m.Sphere(x, side*h.half(t)*0.55, h.deckZ(t)+0.05, 0.022, 5, skin)
			sw := anim * 0.05
			m.Rod(p.Add(v3(0.02, 0, 0.06)), v3(x-0.03+sw, side*(h.half(t)+0.08), -0.02), 0.005, 0.005, 3, wood)
		}
	}
	m.SetMat(old)
}

func shieldRow(m *Mesh, h *hull, n int, pc, alt RGB, r float64) {
	m.Begin(1)
	old := m.SetMat(MatFlat)
	for i := 0; i < n; i++ {
		t := -0.65 + 1.3*float64(i)/math.Max(1, float64(n-1))
		for _, side := range []float64{-1, 1} {
			p := h.pt(t, side, 0.12)
			m.Sphere(p.X, p.Y+side*0.012, p.Z, r, 6, ternRGB(i%2 == 0, pc, alt))
		}
	}
	m.SetMat(old)
}

// eyes: 뱃머리 눈(정크·인도·지중해 배)
func eyes(m *Mesh, h *hull, t float64) {
	old := m.SetMat(MatFlat)
	for _, side := range []float64{-1, 1} {
		p := h.pt(t, side, 0.3)
		o := v3(0, side*0.006, 0)
		m.Face(hexc(0xf0ece0), p.Add(o).Add(v3(-0.025, 0, -0.016)), p.Add(o).Add(v3(0.025, 0, -0.016)), p.Add(o).Add(v3(0.025, 0, 0.016)), p.Add(o).Add(v3(-0.025, 0, 0.016)))
		m.Face(hexc(0x1a1410), p.Add(o.Mul(1.6)).Add(v3(-0.01, 0, -0.012)), p.Add(o.Mul(1.6)).Add(v3(0.01, 0, -0.012)), p.Add(o.Mul(1.6)).Add(v3(0.01, 0, 0.012)), p.Add(o.Mul(1.6)).Add(v3(-0.01, 0, 0.012)))
	}
	m.SetMat(old)
}

// gunPorts: 옆구리 포문
func gunPorts(m *Mesh, h *hull, n int, frac float64, lid RGB) {
	old := m.SetMat(MatFlat)
	for i := 0; i < n; i++ {
		t := -0.55 + 1.1*float64(i)/math.Max(1, float64(n-1))
		for _, side := range []float64{-1, 1} {
			p := h.pt(t, side, frac).Add(v3(0, side*0.005, 0))
			m.Face(hexc(0x161010), p.Add(v3(-0.018, 0, -0.014)), p.Add(v3(0.018, 0, -0.014)), p.Add(v3(0.018, 0, 0.014)), p.Add(v3(-0.018, 0, 0.014)))
			m.Face(lid, p.Add(v3(-0.018, side*0.01, 0.014)), p.Add(v3(0.018, side*0.01, 0.014)), p.Add(v3(0.018, side*0.03, 0.032)), p.Add(v3(-0.018, side*0.03, 0.032)))
			m.SetMat(MatMetal)
			m.Rod(p, p.Add(v3(0, side*0.04, 0)), 0.007, 0.006, 4, hexc(0x2a2a2a))
			m.SetMat(MatFlat)
		}
	}
	m.SetMat(old)
}

// castleBox: 이물·고물 망루(총안 흉벽)
func castleBox(m *Mesh, x0, x1, w, z0, z1 float64, wood, pc RGB, cren bool) {
	m.Begin(1)
	old := m.SetMat(MatPlank)
	m.Box(x0, -w, z0, x1, w, z1, wood, wood.Scale(1.08))
	if cren {
		m.Crenel(x0, -w, x1, w, z1, 0.025, wood.Scale(0.9))
	}
	m.SetMat(MatFlat)
	// 망루 둘레 띠(플레이어 색)
	m.Face(pc, v3(x0, w+0.002, z1-0.03), v3(x1, w+0.002, z1-0.03), v3(x1, w+0.002, z1-0.01), v3(x0, w+0.002, z1-0.01))
	m.Face(pc, v3(x0, -w-0.002, z1-0.03), v3(x1, -w-0.002, z1-0.03), v3(x1, -w-0.002, z1-0.01), v3(x0, -w-0.002, z1-0.01))
	m.SetMat(old)
}

func pennant(m *Mesh, x, z, l float64, pc RGB) {
	old := m.SetMat(MatFlat)
	m.Face(pc, v3(x, 0, z), v3(x-l, 0.01, z-0.02), v3(x, 0, z-0.05))
	m.SetMat(old)
}

// ---- 배 종류 ----

// shipRole: 배 종류별 크기와 성격
func shipDims(kind string) (L, W, H float64) {
	L, W, H = 0.55, 0.2, 0.18
	switch kind {
	case "fishing":
		L, W, H = 0.36, 0.13, 0.11
	case "galley", "fire", "siphonship", "thirisadai", "dragonboat", "dragon":
		L, W, H = 0.72, 0.19, 0.15
	case "cannon", "caravel", "cog", "transport", "roundhull", "carrack", "catgalleon":
		L, W, H = 0.66, 0.26, 0.22
	case "louchuan":
		L, W, H = 0.7, 0.28, 0.2
	case "turtle":
		L, W, H = 0.7, 0.27, 0.17
	case "demo":
		L, W, H = 0.4, 0.15, 0.1
	}
	return
}

func shipMesh(m *Mesh, kind string, st *ArtStyle, pc RGB, anim float64, tier int) {
	drawShip(m, kind, st, pc, anim, tier, 0, 0)
}

// Decorations on buildings use shipMesh without a unit identity. In battle the
// same hull can carry a different deck, crew and moving siege engine.
func drawShip(m *Mesh, kind string, st *ArtStyle, pc RGB, anim float64, tier, id int, atk float64) {
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	if kind == "turtle" {
		turtleShip(m, st, pc, anim, tier)
		return
	}
	if kind == "baekjeship" {
		baekjeShip60(m, st, pc, anim, tier)
		return
	}
	if ancientShip(m, kind, st, pc, anim, tier, id, atk) {
		return
	}
	arch := shipArchOf(st)
	switch kind {
	case "dragonboat":
		if st.Civ != "nihon" {
			arch = aLongship
		}
	case "caravel":
		arch = aIberian
	case "siphonship":
		arch = aMedGalley
	case "dragon", "louchuan":
		arch = aJunk
	case "thirisadai":
		arch = aIndia
	}
	L, W, H := shipDims(kind)
	wood := st.Wood.Mix(hexc(0x8a6a44), 0.25)
	switch arch {
	case aJunk, aJapan, aKorea, aSEAsia, aMalay:
		wood = hexc(0x7a5a3a) // 배는 칠하지 않은 나무
	}
	big := kind == "cannon" || kind == "carrack" || kind == "roundhull" || kind == "catgalleon" || (kind == "galley" && tier >= 2)
	h := &hull{wood: wood, band: wood.Mix(pc, 0.3)}
	if st.Band != (RGB{}) {
		h.band = st.Band.Mix(pc, 0.3)
	}
	h.L, h.W, h.H = L, W, H
	defer fitBoat(m, h, st, pc)
	curSail.em, curSail.st = st.SailEm, st
	defer func() { curSail.em, curSail.st = 0, nil }()
	if hdModels {
		rigTops = rigTops[:0]
		defer func() { hdShip(m, h, wood) }()
	}
	if kind == "demo" && st.Civ == "hunnic" {
		h.bowUp, h.sternUp, h.strakes = .04, .04, 2
		h.draw(m)
		oilDeck(m, h, tier)
		return
	}
	if kind == "demo" {
		// 폭파선: 화약통을 실은 작은 배·뗏목
		h.bowUp, h.sternUp = 0.04, 0.04
		h.draw(m)
		m.Begin(1)
		m.SetMat(MatPlank)
		for i := 0; i < 3; i++ {
			m.Cylinder(-0.1+float64(i)*0.1, 0, H-0.02, 0.1, 0.045, 8, wood.Scale(0.7))
		}
		m.SetMat(MatFlat)
		m.Rod(v3(0.1, 0, H+0.08), v3(0.12, 0, H+0.14), 0.003, 0.003, 3, hexc(0x3a3020))
		m.Glow(hexc(0xffa020), v3(0.1, 0, H+0.13), v3(0.14, 0, H+0.16), v3(0.12, 0, H+0.2))
		return
	}
	cloth := sailCloth(st, hexc(0xf0e8d8))
	if kind == "fire" {
		cloth = hexc(0x6a2a1a)
	}
	switch arch {
	case aLongship:
		shipLongship(m, h, kind, st, pc, anim, tier, cloth)
	case aLodya:
		shipLodya(m, h, kind, st, pc, anim, tier, cloth)
	case aMedGalley, aOttoman:
		shipGalleyMed(m, h, kind, st, pc, anim, tier, cloth, big, arch == aOttoman)
	case aIberian:
		shipIberian(m, h, kind, st, pc, anim, tier, cloth, big)
	case aDhow:
		shipDhow(m, h, kind, st, pc, anim, tier, cloth, big)
	case aJunk:
		if id == 9237 && st.Civ == "dongwu" {
			// Keep the oarship dimensions and scale, borrow the tower deck only.
			shipJunk(m, h, "louchuan", st, pc, anim, tier, big)
		} else {
			deck := kind
			if id == 9236 && st.Civ == "zhongyuan" || id == 529 && st.Civ == "dongwu" {
				deck = "oarTender"
			}
			shipJunk(m, h, deck, st, pc, anim, tier, big)
		}
		junkMissionDeck(m, h, kind, st, pc, id, tier, atk)
	case aJapan:
		shipJapan(m, h, kind, st, pc, anim, tier, big)
	case aKorea:
		shipKorea(m, h, kind, st, pc, anim, tier, big)
	case aSEAsia:
		shipSEAsia(m, h, kind, st, pc, anim, tier, big)
	case aMalay:
		shipMalay(m, h, kind, st, pc, anim, tier, big)
	case aIndia:
		shipIndia(m, h, kind, st, pc, anim, tier, big)
	case aCanoe:
		shipCanoe(m, h, kind, st, pc, anim, tier, big)
	case aBalsa:
		shipBalsa(m, h, kind, st, pc, anim, tier, big)
	case aAfrica:
		shipAfrica(m, h, kind, st, pc, anim, tier, big)
	default:
		shipCog(m, h, kind, st, pc, anim, tier, cloth, big)
	}
	if kind == "transport" || kind == "cog" {
		civilianDeck(m, h, st, pc, kind, arch)
	}
	if kind == "fishing" {
		// 그물 장대
		m.Begin(1)
		m.SetMat(MatFlat)
		m.Rod(v3(-0.1, 0.05, h.H), v3(-0.4, 0.25, h.H+0.22), 0.006, 0.004, 3, wood)
		m.Rod(v3(-0.4, 0.25, h.H+0.22), v3(-0.45, 0.3, -0.02), 0.002, 0.002, 3, hexc(0xe0e0d0))
	}
	if kind == "fire" {
		m.Begin(1)
		m.SetMat(MatFlat)
		m.Glow(hexc(0xff7a1a), v3(L, 0, H+0.05), v3(L+0.14, 0.03, H+0.08), v3(L+0.07, 0, H+0.2))
		m.Glow(hexc(0xffe080), v3(L+0.02, 0, H+0.06), v3(L+0.1, 0.02, H+0.08), v3(L+0.06, 0, H+0.14))
	}
	if kind == "cannon" || kind == "catgalleon" {
		gunPorts(m, h, 4, 0.35, h.band)
	}
	if tier >= 1 && kind != "fishing" {
		// 강화형: 고물 등불
		m.Begin(1)
		m.SetMat(MatMetal)
		z := h.sheer(-1)
		m.Rod(v3(-L*0.97, 0, z), v3(-L*0.97, 0, z+0.12), 0.006, 0.006, 3, hexc(0x3a3a3a))
		m.SetMat(MatFlat)
		m.Glow(hexc(0xffd070), v3(-L*0.97-0.02, 0, z+0.12), v3(-L*0.97+0.02, 0, z+0.12), v3(-L*0.97, 0, z+0.17))
	}
}

// 북서유럽 코그 → 카락(고층 망루, 사각 돛, 3돛대)
func shipCog(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, cloth RGB, big bool) {
	h.bowUp, h.sternUp = 0.05, 0.03
	h.sternW, h.full, h.strakes = 0.35, 3, 4
	if kind == "galley" && tier == 0 || kind == "fishing" {
		h.sternW = 0.15
	}
	h.draw(m)
	L, H := h.L, h.H
	mh := 0.75
	if kind == "fishing" {
		squareSail(m, 0.02, H+0.08, H+0.42, 0.14, cloth, pc, 0, h.wood)
		mast(m, 0, H-0.03, 0.45, 0.015, h.wood)
		return
	}
	mast(m, 0, H-0.03, mh, 0.022, h.wood)
	squareSail(m, 0.03, H+mh*0.3, H+mh*0.92, 0.27, cloth, pc, 1, h.wood)
	m.Begin(1)
	m.SetMat(MatFlat)
	m.Face(pc, v3(0, 0, H+mh), v3(-0.16, 0.01, H+mh-0.02), v3(-0.14, 0, H+mh-0.07), v3(0, 0, H+mh-0.06))
	// 고물·이물 망루
	if kind != "transport" || tier > 0 {
		castleBox(m, -L*0.98, -L*0.55, h.W*0.85, H-0.02, H+0.12, h.wood, pc, tier >= 1 || big)
		castleBox(m, L*0.62, L*0.98, h.W*0.5, H+0.01, H+0.11, h.wood, pc, tier >= 1 || big)
	}
	if big || kind == "cog" || kind == "roundhull" {
		// 앞·뒤 돛대(카락: 뒤는 삼각돛)
		mast(m, L*0.5, H, mh*0.62, 0.016, h.wood)
		squareSail(m, L*0.5+0.02, H+mh*0.25, H+mh*0.58, 0.17, cloth, pc, 0, h.wood)
		if big {
			mast(m, -L*0.62, H+0.12, mh*0.5, 0.013, h.wood)
			lateenSail(m, -L*0.62, H+0.12, mh*0.5, 0.3, cloth, pc, h.wood)
			// 고물 창문
			m.SetMat(MatFlat)
			for _, s := range []float64{-1, 1} {
				for i := 0; i < 3; i++ {
					x := -L*0.92 + float64(i)*0.08
					m.Face(hexc(0x2a2018), v3(x, s*(h.W*0.85+0.002), H+0.04), v3(x+0.04, s*(h.W*0.85+0.002), H+0.04), v3(x+0.04, s*(h.W*0.85+0.002), H+0.08), v3(x, s*(h.W*0.85+0.002), H+0.08))
				}
			}
		}
	}
}

// 바이킹 롱쉽: 낮고 긴 선체, 용머리·꼬리, 방패 줄, 줄무늬 돛, 노
func shipLongship(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, cloth RGB) {
	h.bowUp, h.sternUp = 0.16, 0.13
	h.full, h.strakes, h.bottom = 2.0, 4, 0.6
	if kind == "transport" || kind == "cog" {
		// 크나르(상선): 더 넓고 높다
		h.W *= 1.2
		h.H *= 1.15
		h.bowUp, h.sternUp = 0.1, 0.09
	}
	h.draw(m)
	L, H := h.L, h.H
	m.Begin(1)
	m.SetMat(MatPlank)
	// 이물 기둥과 용머리, 고물 꼬리
	bz, sz := h.sheer(1), h.sheer(-1)
	if kind == "galley" && (st.Civ == "denmark" || st.Civ == "norse") {
		// 낮은 선수, 열린 좌판과 전투형의 긴 엄폐판
		m.Rod(v3(L, 0, bz-.02), v3(L+.025, 0, bz+.04), .018, .013, 5, h.wood)
		fightingBenches(m, h, pc, tier)
	} else if kind != "transport" && kind != "cog" && kind != "fishing" && st.Civ != "norse" && st.Civ != "" {
		// 용머리 없는 높은 이물대(데인 스쿨델레우·색슨·게일 버를린)
		m.Rod(v3(L, 0, bz-0.02), v3(L+0.06, 0, bz+0.17), 0.024, 0.016, 6, h.wood)
		m.Rod(v3(-L, 0, sz-0.02), v3(-L-0.05, 0, sz+0.13), 0.022, 0.014, 6, h.wood)
	} else if kind != "transport" && kind != "cog" && kind != "fishing" {
		m.Rod(v3(L, 0, bz-0.02), v3(L+0.05, 0, bz+0.12), 0.024, 0.018, 6, h.wood)
		head := v3(L+0.06, 0, bz+0.16)
		m.Ellipsoid(head.Add(v3(-0.03, 0, -0.01)), head.Add(v3(0.08, 0, -0.03)), 0.028, 6, hexc(0x3a2a1a))
		m.SetMat(MatFlat)
		m.Face(hexc(0xb83a2a), head.Add(v3(0.04, 0, -0.03)), head.Add(v3(0.09, 0.012, -0.04)), head.Add(v3(0.09, -0.012, -0.04)))
		m.Sphere(head.X+0.02, 0.018, head.Z, 0.008, 4, hexc(0xe8c040))
		m.Sphere(head.X+0.02, -0.018, head.Z, 0.008, 4, hexc(0xe8c040))
		m.SetMat(MatPlank)
		m.Rod(v3(-L, 0, sz-0.02), v3(-L-0.06, 0, sz+0.1), 0.02, 0.008, 5, h.wood)
	} else {
		m.Rod(v3(L, 0, bz-0.02), v3(L+0.04, 0, bz+0.06), 0.02, 0.015, 5, h.wood)
		m.Rod(v3(-L, 0, sz-0.02), v3(-L-0.04, 0, sz+0.06), 0.02, 0.015, 5, h.wood)
	}
	mh := 0.7
	if kind == "fishing" {
		mh = 0.4
	}
	mast(m, 0, H-0.03, mh, 0.02, h.wood)
	squareSail(m, 0.03, H+mh*0.32, H+mh*0.93, ternF(kind == "fishing", 0.14, 0.28), cloth, pc, 2, h.wood)
	if kind == "galley" || kind == "dragonboat" || kind == "fire" || kind == "siphonship" {
		if kind == "dragonboat" {
			longshipDetails(m, h, pc, tier)
		} else if kind != "galley" || (st.Civ != "denmark" && st.Civ != "norse") {
			shieldRow(m, h, 6+tier*2, pc, hexc(0xe8dcc0), 0.035)
		}
		oars(m, h, 5+tier, -L*0.6, L*0.55, anim, h.wood)
	}
}

// 동유럽 로댜: 롱쉽 꼴이나 용머리 없이 소박하고, 고물에 작은 집
func shipLodya(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, cloth RGB) {
	h.bowUp, h.sternUp = 0.1, 0.08
	h.full, h.strakes, h.bottom = 2.2, 4, 0.55
	h.draw(m)
	L, H := h.L, h.H
	m.Begin(1)
	m.SetMat(MatPlank)
	m.Rod(v3(L, 0, h.sheer(1)-0.02), v3(L+0.05, 0, h.sheer(1)+0.08), 0.02, 0.016, 5, h.wood)
	m.Rod(v3(-L, 0, h.sheer(-1)-0.02), v3(-L-0.04, 0, h.sheer(-1)+0.06), 0.02, 0.016, 5, h.wood)
	mh := ternF(kind == "fishing", 0.4, 0.66)
	mast(m, 0, H-0.03, mh, 0.019, h.wood)
	squareSail(m, 0.03, H+mh*0.3, H+mh*0.9, ternF(kind == "fishing", 0.13, 0.25), cloth, pc, 0, h.wood)
	if kind != "fishing" {
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Box(-L*0.85, -h.W*0.55, H-0.03, -L*0.5, h.W*0.55, H+0.08, h.wood.Scale(0.9), h.wood)
		m.GableX(-L*0.88, -h.W*0.6, -L*0.47, h.W*0.6, H+0.08, 0.06, 0.01, h.wood.Scale(0.7), h.wood.Scale(0.9))
	}
	if kind == "galley" || kind == "fire" {
		shieldRow(m, h, 5+tier*2, pc, hexc(0xc8b890), 0.03)
		oars(m, h, 5+tier, -L*0.45, L*0.55, anim, h.wood)
	}
}

// 지중해 갤리(베네치아·비잔티움·로마) / 오스만 카디르가
func shipGalleyMed(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, cloth RGB, big, ottoman bool) {
	galley := kind == "galley" || kind == "fire" || kind == "siphonship"
	if galley && !big {
		h.W *= 0.9
		h.H *= 0.85
	}
	h.bowUp, h.sternUp = 0.03, 0.08
	h.full, h.strakes = 2.6, 3
	if ottoman {
		h.band = hexc(0x8a2a1a).Mix(pc, 0.3)
	}
	h.draw(m)
	L, H := h.L, h.H
	gold := hexc(0xc8a040)
	// 충각(물 위로 뻗은 부리)
	m.Begin(1)
	m.SetMat(MatPlank)
	if galley || big {
		m.Rod(v3(L*0.9, 0, H*0.7), v3(L*1.25, 0, H*0.85), 0.03, 0.008, 6, h.wood.Scale(0.85))
	}
	if kind == "fishing" {
		mast(m, 0.05, H-0.03, 0.42, 0.014, h.wood)
		lateenSail(m, 0.05, H, 0.42, 0.34, cloth, pc, h.wood)
		return
	}
	// 고물 차양(천막)과 선미 장식
	m.SetMat(MatCloth)
	aw := ternRGB(ottoman, hexc(0xa02020), pc.Mix(cloth, 0.3))
	sz := h.sheer(-0.75)
	capEnd := ternF(kind == "transport", .715, .55)
	m.Face(aw, v3(-L*0.95, -h.W*0.8, sz+0.11), v3(-L*capEnd, -h.W*0.8, sz+0.11), v3(-L*capEnd, 0, sz+0.16), v3(-L*0.95, 0, sz+0.16))
	m.Face(aw, v3(-L*0.95, h.W*0.8, sz+0.11), v3(-L*capEnd, h.W*0.8, sz+0.11), v3(-L*capEnd, 0, sz+0.16), v3(-L*0.95, 0, sz+0.16))
	m.SetMat(MatFlat)
	for _, x := range []float64{-L * 0.93, -L * (capEnd + .02)} {
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(x, s*h.W*0.78, sz), v3(x, s*h.W*0.78, sz+0.11), 0.005, 0.005, 3, gold)
		}
	}
	// 등불(오스만은 셋)
	nl := ternI(ottoman, 3, 1)
	for i := 0; i < nl; i++ {
		y := (float64(i) - float64(nl-1)/2) * 0.06
		m.Rod(v3(-L*0.98, y, h.sheer(-1)), v3(-L*0.98, y, h.sheer(-1)+0.1), 0.005, 0.005, 3, gold)
		m.Glow(hexc(0xffd070), v3(-L*0.98-0.015, y, h.sheer(-1)+0.1), v3(-L*0.98+0.015, y, h.sheer(-1)+0.1), v3(-L*0.98, y, h.sheer(-1)+0.14))
	}
	// 삼각돛(앞으로 기운 돛대)
	mh := 0.72
	nm := 1
	if big || kind == "siphonship" || kind == "transport" || kind == "cog" {
		nm = 2
	}
	if big && tier >= 2 {
		nm = 3
	}
	xs := []float64{L * 0.18, -L * 0.25, -L * 0.6}
	for i := 0; i < nm; i++ {
		x := xs[i]
		hh := mh * (1 - 0.18*float64(i))
		m.Begin(1)
		m.SetMat(MatLog)
		m.Rod(v3(x, 0, H-0.03), v3(x+0.05, 0, H+hh), 0.02, 0.014, 6, h.wood.Scale(0.8))
		sc := cloth
		if ottoman && i == 0 {
			sc = cloth.Mix(hexc(0xc04030), 0.15)
		}
		lateenSail(m, x+0.02, H, hh, 0.5-0.08*float64(i), sc, pc, h.wood)
	}
	if galley || big {
		oars(m, h, ternI(big, 9, 7)+tier, -L*0.5, L*0.6, anim, h.wood)
	}
	if kind == "siphonship" || (kind == "fire" && st.Civ == "eastrome") {
		for _, sd := range []float64{-1, 1} {
			y := sd * h.W * .5
			m.Box(L*.62, y-.012, H-.02, L*.86, y+.012, H+.093, h.wood, gold)
		}
		if nm == 1 {
			mast(m, -L*.36, H-.03, .43, .012, h.wood)
			lateenSail(m, -L*.36, H, .43, .27, cloth, pc, h.wood)
		}
		// 그리스 불 사이펀(뱃머리 청동관)과 가운데 망루
		m.Begin(1)
		m.SetMat(MatMetal)
		m.Rod(v3(L*0.8, 0, H+0.04), v3(L*1.0, 0, H+0.07), 0.02, 0.015, 6, hexc(0xb08040))
		m.Sphere(L*1.0, 0, H+0.07, 0.022, 6, gold)
		castleBox(m, -L*0.1, L*0.12, h.W*0.55, H-0.02, H+0.16, h.wood, pc, true)
	}
	if big {
		castleBox(m, L*0.55, L*0.85, h.W*0.6, H-0.02, H+0.1, h.wood, pc, true)
	}
	// 깃발: 오스만은 붉은 바탕, 베네치아 등은 플레이어 색
	m.Begin(1)
	m.SetMat(MatFlat)
	fz := H + mh + 0.03
	m.Rod(v3(L*0.18+0.05, 0, H+mh), v3(L*0.18+0.05, 0, fz+0.04), 0.004, 0.004, 3, gold)
	m.Face(ternRGB(ottoman, hexc(0xb02020), pc), v3(L*0.23, 0, fz+0.04), v3(L*0.23-0.18, 0.01, fz+0.02), v3(L*0.23, 0, fz-0.03))
	if ottoman {
		m.Face(hexc(0xf0f0e8), v3(L*0.23-0.06, 0.012, fz+0.015), v3(L*0.23-0.09, 0.012, fz+0.02), v3(L*0.23-0.08, 0.012, fz-0.005))
	}
}

// 이베리아: 카라벨(삼각돛 둘~셋) → 나우·카락(사각 돛과 높은 고물)
func shipIberian(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, cloth RGB, big bool) {
	h.bowUp, h.sternUp = 0.05, 0.06
	h.sternW, h.full, h.strakes = 0.3, 2.8, 4
	h.draw(m)
	L, H := h.L, h.H
	cross := hexc(0xb02020) // 그리스도 기사단 십자
	if kind == "fishing" {
		mast(m, 0, H-0.03, 0.42, 0.014, h.wood)
		lateenSail(m, 0, H, 0.42, 0.34, cloth, pc, h.wood)
		return
	}
	castleBox(m, -L*0.98, -L*0.6, h.W*0.82, H-0.02, H+0.11, h.wood, pc, false)
	if big {
		// 나우: 앞·가운데 사각 돛, 뒤 삼각돛, 이물 망루
		castleBox(m, L*0.6, L*0.95, h.W*0.55, H, H+0.1, h.wood, pc, false)
		mast(m, 0, H-0.03, 0.78, 0.022, h.wood)
		squareSail(m, 0.03, H+0.25, H+0.72, 0.27, cloth, cross, 1, h.wood)
		mast(m, L*0.5, H, 0.5, 0.016, h.wood)
		squareSail(m, L*0.5+0.02, H+0.2, H+0.46, 0.18, cloth, cross, 0, h.wood)
		mast(m, -L*0.6, H+0.11, 0.45, 0.013, h.wood)
		lateenSail(m, -L*0.6, H+0.11, 0.45, 0.3, cloth, cross, h.wood)
		return
	}
	// 카라벨 라티나
	xs := []float64{L * 0.3, -L * 0.15, -L * 0.55}
	n := 2 + boolInt(tier >= 1)
	for i := 0; i < n; i++ {
		hh := 0.7 - 0.15*float64(i)
		mast(m, xs[i], H-0.03, hh, 0.017, h.wood)
		lateenSail(m, xs[i], H, hh, 0.42-0.06*float64(i), cloth, cross, h.wood)
	}
}

// 다우(아랍·페르시아·베르베르·에티오피아): 앞으로 길게 뻗은 이물, 높은 고물, 앞으로 기운 삼각돛
func shipDhow(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, cloth RGB, big bool) {
	h.bowUp, h.sternUp = 0.07, 0.1
	h.sternW, h.full, h.strakes = 0.3, 2.4, 3
	h.band = h.wood.Scale(0.75)
	h.draw(m)
	L, H := h.L, h.H
	m.Begin(1)
	m.SetMat(MatPlank)
	m.Rod(v3(L*0.9, 0, h.sheer(1)-0.03), v3(L*1.18, 0, h.sheer(1)+0.08), 0.022, 0.012, 5, h.wood)
	// 꿰맨 판자(줄)
	m.SetMat(MatFlat)
	for i := 0; i < 7; i++ {
		t := -0.8 + float64(i)*0.27
		for _, s := range []float64{-1, 1} {
			p := h.pt(t, s, 0.5).Add(v3(0, s*0.004, 0))
			m.Face(hexc(0xd8c8a0), p.Add(v3(-0.004, 0, -0.03)), p.Add(v3(0.004, 0, -0.03)), p.Add(v3(0.004, 0, 0.03)), p.Add(v3(-0.004, 0, 0.03)))
		}
	}
	if kind != "fishing" {
		// 고물 갑판실(바글라: 조각한 고물판)
		m.SetMat(MatPlank)
		m.Box(-L*0.98, -h.W*0.7, H-0.02, -L*0.6, h.W*0.7, H+0.1, h.wood.Scale(0.9), h.wood)
		m.SetMat(MatFlat)
		m.Face(pc, v3(-L*0.99, -h.W*0.6, H+0.02), v3(-L*0.99, h.W*0.6, H+0.02), v3(-L*0.99, h.W*0.6, H+0.07), v3(-L*0.99, -h.W*0.6, H+0.07))
	}
	mh := ternF(kind == "fishing", 0.44, 0.78)
	nm := 1
	if big || kind == "transport" || kind == "cog" || tier >= 1 {
		nm = 2
	}
	for i := 0; i < nm; i++ {
		x := []float64{L * 0.12, -L * 0.45}[i]
		hh := mh * (1 - 0.25*float64(i))
		m.Begin(1)
		m.SetMat(MatLog)
		m.Rod(v3(x, 0, H-0.03), v3(x+0.07, 0, H+hh), 0.02, 0.014, 6, h.wood.Scale(0.8))
		lateenSail(m, x+0.03, H, hh, ternF(kind == "fishing", 0.36, 0.56-0.1*float64(i)), cloth, pc, h.wood)
	}
	if kind == "galley" || kind == "fire" {
		oars(m, h, 4+tier, -L*0.3, L*0.5, anim, h.wood)
	}
}

// 정크(중국·베트남·여진·거란·몽골): 평평한 고물, 뭉툭한 이물, 살 박은 돛, 뱃머리 눈, 고물 다락
func shipJunk(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, big bool) {
	h.bowUp, h.sternUp = 0.05, 0.12
	h.bowW, h.sternW, h.full, h.bottom, h.strakes = 0.45, 0.6, 3.2, 0.35, 3
	lac := hexc(0x2a2018)
	h.band = lac.Mix(pc, 0.25)
	if kind == "dragon" {
		// 용선: 길고 좁은 배, 용머리와 꼬리, 노 젓는 사람들
		h.W *= 0.75
		h.bowW, h.sternW, h.full = 0, 0, 2.2
		h.bowUp, h.sternUp = 0.08, 0.1
		h.band = hexc(0xb83a2a)
	}
	h.draw(m)
	L, H := h.L, h.H
	sailC := sailCloth(st, hexc(0xa8643a))
	if st.Civ == "daiviet" || st.Civ == "dongwu" {
		sailC = sailCloth(st, hexc(0xb88a50))
	}
	if kind == "dragon" {
		dragonHead(m, v3(L+0.02, 0, h.sheer(1)+0.03), 1, 1, hexc(0x2a7a4a), hexc(0xe8c040))
		m.Begin(1)
		m.SetMat(MatFlat)
		m.Rod(v3(-L, 0, h.sheer(-1)), v3(-L-0.08, 0, h.sheer(-1)+0.14), 0.02, 0.006, 5, hexc(0x2a7a4a))
		paddles(m, h, 8+tier*2, anim, h.wood, st.Skin)
		mast(m, 0, H-0.03, 0.5, 0.015, h.wood)
		junkSail(m, 0.03, H+0.12, H+0.5, 0.36, sailC, h.wood)
		m.Begin(1)
		m.SetMat(MatFlat)
		m.Face(pc, v3(0, 0, H+0.52), v3(-0.14, 0.01, H+0.5), v3(0, 0, H+0.46))
		return
	}
	eyes(m, h, 0.86)
	if kind != "fishing" && kind != "oarTender" {
		junkStern(m, h, pc, hexc(0x9a2a1a))
	}
	if kind == "fishing" {
		mast(m, 0.04, H-0.03, 0.42, 0.014, h.wood)
		junkSail(m, 0.06, H+0.06, H+0.4, 0.3, sailC, h.wood)
		return
	}
	if kind == "oarTender" {
		mast(m, 0, H-.03, .52, .016, h.wood)
		junkSail(m, .02, H+.13, H+.48, .34, sailC, h.wood)
		oars(m, h, 7, -L*.57, L*.56, anim, h.wood)
		fightingBenches(m, h, pc, 0)
		return
	}
	// 고물 다락(처마 들린 지붕)
	m.Begin(1)
	m.SetMat(MatPlank)
	hz := h.sheer(-0.75)
	end := -.55
	if st.Civ == "irrawaddy" || st.Civ == "angkor_realm" || st.Civ == "siam_realm" {
		end = ternF(kind == "cog", -.42, -.68)
	}
	m.Box(-L*.95, -h.W*.7, hz-.03, L*end, h.W*.7, hz+.08, hexc(0x8a3a24), h.wood)
	m.SetMat(MatTile)
	m.CurvedHip(-L*.98, -h.W*.8, L*(end+.03), h.W*.8, hz+.08, .06, .02, ternRGB(end != -.55, hexc(0x993825), hexc(0x3a3a3a)))
	// 키
	m.SetMat(MatPlank)
	m.Box(-L*1.04, -0.012, -0.02, -L*0.98, 0.012, hz, h.wood.Scale(0.8), h.wood)
	if kind == "louchuan" {
		// 누선: 층층 다락(성처럼 쌓은 갑판집)
		m.SetMat(MatPlank)
		for lv := 0; lv < 3; lv++ {
			w := h.W * (0.85 - 0.18*float64(lv))
			x0, x1 := -L*0.55+float64(lv)*0.06, L*0.55-float64(lv)*0.1
			z0 := H - 0.02 + float64(lv)*0.11
			m.Box(x0, -w, z0, x1, w, z0+0.1, hexc(0x8a3a24).Scale(1-0.06*float64(lv)), h.wood)
			m.SetMat(MatFlat)
			for i := 0; i < 5; i++ {
				x := x0 + (x1-x0)*(float64(i)+0.5)/5
				for _, s := range []float64{-1, 1} {
					m.Face(hexc(0x1a1410), v3(x-0.015, s*(w+0.002), z0+0.035), v3(x+0.015, s*(w+0.002), z0+0.035), v3(x+0.015, s*(w+0.002), z0+0.065), v3(x-0.015, s*(w+0.002), z0+0.065))
				}
			}
			m.SetMat(MatTile)
			m.CurvedHip(x0-0.02, -w-0.03, x1+0.02, w+0.03, z0+0.1, 0.03, 0.015, hexc(0x3a3a3a))
			m.SetMat(MatPlank)
		}
		for _, x := range []float64{L * 0.4, -L * 0.3} {
			m.Begin(1)
			m.SetMat(MatFlat)
			shipFlag(m, x, 0, H+0.42, 0.28, pc)
		}
		oars(m, h, 6+tier, -L*0.5, L*0.5, anim, h.wood)
		return
	}
	// 돛대: 작은 배 하나, 큰 배 셋(서로 다른 높이)
	nm := 1
	if big || kind == "transport" || kind == "cog" || tier >= 1 {
		nm = 2
	}
	if big && tier >= 2 || kind == "cannon" {
		nm = 3
	}
	// Clear the foredeck for the moving arm and the shielded fire station.
	if kind == "cattrireme" || kind == "juggernaut" || kind == "fire" && st.Civ == "dongwu" {
		nm = 1
	}
	xs := []float64{L * 0.02, L * 0.55, -L * 0.45}
	hs := []float64{0.78, 0.52, 0.48}
	for i := 0; i < nm; i++ {
		mast(m, xs[i], H-0.03, hs[i], 0.02-0.003*float64(i), h.wood)
		junkSail(m, xs[i]+0.03, H+0.1, H+hs[i]*0.95, 0.42-0.08*float64(i), sailC, h.wood)
	}
	m.Begin(1)
	m.SetMat(MatFlat)
	m.Face(pc, v3(xs[0], 0, H+hs[0]+0.04), v3(xs[0]-0.18, 0.01, H+hs[0]+0.02), v3(xs[0], 0, H+hs[0]-0.03))
	if kind == "galley" || kind == "fire" || kind == "cattrireme" || kind == "juggernaut" {
		oars(m, h, 4+tier, -L*0.35, L*0.5, anim, h.wood)
	}
}

// 일본: 고바야 → 세키부네(긴 상자 다락) → 아타케부네(떠 있는 성)
func shipJapan(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, big bool) {
	h.bowUp, h.sternUp = 0.07, 0.04
	h.bowW, h.sternW, h.full, h.bottom, h.strakes = 0, 0.5, 3.4, 0.3, 3
	h.wood = hexc(0x6a4a30) // 짙은 삼나무·녹나무
	h.band = hexc(0x2a2420)
	h.draw(m)
	L, H := h.L, h.H
	wood := h.wood
	// 미요시(水押): 이물 앞으로 비스듬히 솟은 굵은 이물대
	m.Begin(1)
	m.SetMat(MatPlank)
	m.Rod(h.pt(1, 0, 1).Add(v3(-0.02, 0, 0.02)), h.pt(1, 0, 0).Add(v3(0.07, 0, 0.07)), 0.014, 0.01, 4, hexc(0x3a2a1e))
	white := hexc(0xe8e2d4)
	matSail := sailCloth(st, hexc(0xd8c8a0))
	if kind == "fishing" {
		mast(m, 0, H-0.03, 0.4, 0.014, wood)
		squareSail(m, 0.02, H+0.1, H+0.38, 0.13, matSail, pc, 4, wood)
		return
	}
	if kind == "dragonboat" {
		// 세키부네의 얕은 방패판, 노와 열린 중앙 갑판.
		fightingBenches(m, h, pc, 1+tier)
		oars(m, h, 7+tier, -L*.66, L*.59, anim, wood)
		mast(m, L*.1, H-.03, .62, .018, wood)
		squareSail(m, L*.1+.03, H+.15, H+.57, .3, matSail, pc, 4, wood)
		for _, sd := range []float64{-1, 1} {
			obangFlag(m, -L*.64, sd*h.W*.58, H, .29, .084, pc, wood)
		}
		return
	}
	// 다락(야구라): 판자벽에 총안, 아타케는 위에 망루
	ab := big || kind == "cannon"
	m.Begin(1)
	m.SetMat(MatPlank)
	x0, x1 := -L*0.8, L*0.62
	w := h.W * 0.95
	top := H + 0.12
	if kind == "cog" || kind == "transport" {
		top = H
	}
	if ab {
		top = H + 0.17
	}
	if kind != "transport" && kind != "cog" || tier >= 1 {
		m.Box(x0, -w, H-0.02, x1, w, top, wood.Scale(0.9), wood)
		m.SetMat(MatFlat)
		for i := 0; i < 7; i++ {
			x := x0 + (x1-x0)*(float64(i)+0.5)/7
			for _, s := range []float64{-1, 1} {
				m.Face(hexc(0x161010), v3(x-0.01, s*(w+0.002), top-0.06), v3(x+0.01, s*(w+0.002), top-0.06), v3(x+0.01, s*(w+0.002), top-0.035), v3(x-0.01, s*(w+0.002), top-0.035))
			}
		}
		// 진막(陣幕): 흰 휘장에 문장(플레이어 색 원)을 띄엄띄엄
		for _, sd := range []float64{-1, 1} {
			y := sd * (w + 0.003)
			m.Face(hexc(0xece6d6), v3(x0+0.03, y, top-0.04), v3(x1-0.03, y, top-0.04), v3(x1-0.03, y, top-0.005), v3(x0+0.03, y, top-0.005))
			for i := 0; i < 4; i++ {
				cx := x0 + 0.03 + (x1-x0-0.06)*(float64(i)+0.5)/4
				var pts []V3
				for k := 0; k < 8; k++ {
					an := float64(k) / 8 * 2 * math.Pi
					pts = append(pts, v3(cx+math.Cos(an)*0.014, y+sd*0.002, top-0.0225+math.Sin(an)*0.014))
				}
				m.Face(pc, pts...)
			}
		}
	}
	if ab {
		// 망루(천수각): 흰 회벽에 검은 기둥, 두 층의 들린 지붕과 금빛 용마루 끝
		m.Begin(1)
		tx0, tx1, tw := -L*0.66, -L*0.12, w*0.62
		z := top
		for f := 0; f < 2; f++ {
			k := 1 - 0.3*float64(f)
			cx := (tx0 + tx1) / 2
			hx := (tx1 - tx0) / 2 * k
			ww := tw * k
			hgt := 0.1 - 0.025*float64(f)
			m.SetMat(MatPlaster)
			m.Box(cx-hx, -ww, z, cx+hx, ww, z+hgt, white, white)
			m.SetMat(MatFlat)
			for i := 0; i <= 4; i++ {
				x := cx - hx + 2*hx*float64(i)/4
				for _, sd := range []float64{-1, 1} {
					m.Face(hexc(0x2a2420), v3(x-0.004, sd*(ww+0.002), z), v3(x+0.004, sd*(ww+0.002), z), v3(x+0.004, sd*(ww+0.002), z+hgt), v3(x-0.004, sd*(ww+0.002), z+hgt))
				}
			}
			z += hgt
			m.SetMat(MatTile)
			m.CurvedHip(cx-hx-0.035, -ww-0.035, cx+hx+0.035, ww+0.035, z, 0.06-0.01*float64(f), 0.025, hexc(0x2e3238))
			z += 0.035
		}
		m.SetMat(MatMetal)
		for _, x := range []float64{(tx0+tx1)/2 - (tx1-tx0)*0.22, (tx0+tx1)/2 + (tx1-tx0)*0.22} {
			m.Cone(x, 0, z-0.005, 0.03, 0.012, 4, hexc(0xd8b040))
		}
	}
	mh := 0.62
	mast(m, L*0.1, top-0.02, mh, 0.018, wood)
	squareSail(m, L*0.1+0.03, top+0.16, top+mh*0.9, 0.3, matSail, pc, 4, wood)
	// 깃발(노보리)
	m.Begin(1)
	m.SetMat(MatFlat)
	for _, x := range []float64{-L * 0.75, L * 0.5} {
		m.Rod(v3(x, w*0.8, top), v3(x, w*0.8, top+0.24), 0.004, 0.004, 3, wood)
		m.Face(pc, v3(x-0.005, w*0.8, top+0.23), v3(x-0.05, w*0.8, top+0.23), v3(x-0.05, w*0.8, top+0.08), v3(x-0.005, w*0.8, top+0.08))
	}
	if kind == "galley" || kind == "fire" || ab {
		oars(m, h, ternI(ab, 9, 6)+tier, -L*0.6, L*0.5, anim, wood)
	}
}

// dragonHead: 용머리(목·벌린 입·뿔·눈)
// neck은 목 길이 배율(거북선은 벽에 붙은 짧은 목)
func dragonHead(m *Mesh, base V3, s, neck float64, col, gold RGB) {
	// 조선 거북선 용두·중국 용선 공용: 각진 주둥이에 들린 코, 크게 벌린 위아래 턱과 송곳니,
	// 부릅뜬 눈과 굵은 눈썹, 뒤로 뻗은 사슴뿔, 목덜미 갈기, 긴 수염. 입 안에는 포구(거북선은 용 입으로 포를 쏜다).
	m.Begin(1)
	old := m.SetMat(MatPlank)
	dark := col.Scale(0.6)
	red, white, iron := hexc(0xb8261a), hexc(0xf2ead8), hexc(0x262422)
	// 목: 뱃머리에서 곧게 솟았다가 앞으로 꺾이는 두 마디
	mid := base.Add(v3(0.02*s*neck, 0, 0.075*s*neck))
	neckTop := base.Add(v3(0.1*s*neck, 0, 0.1*s*neck))
	m.Rod(base.Add(v3(-0.02*s*neck, 0, -0.02*s*neck)), mid, 0.05*s, 0.042*s, 6, col)
	m.Rod(mid, neckTop, 0.042*s, 0.034*s, 6, col)
	h := neckTop.Add(v3(0.01*s, 0, 0.004*s))
	p := func(x, y, z float64) V3 { return h.Add(v3(x*s, y*s, z*s)) }
	// 정수리: 둥근 머리통 + 이마 판
	m.Ellipsoid(p(-0.035, 0, 0.01), p(0.06, 0, 0.018), 0.036*s, 6, col)
	taperBlock(m, p(0.0, 0, 0.034), p(0.06, 0, 0.03), 0.05*s, 0.016*s, 0.042*s, 0.012*s, col)
	// 위턱(주둥이): 앞으로 갈수록 좁고 끝이 살짝 들린다
	taperBlock(m, p(0.025, 0, 0.012), p(0.135, 0, 0.026), 0.054*s, 0.032*s, 0.04*s, 0.024*s, col)
	// 코: 두 콧방울과 콧구멍
	for _, sd := range []float64{-1, 1} {
		m.Sphere(h.X+0.13*s, h.Y+sd*0.012*s, h.Z+0.04*s, 0.012*s, 5, col.Scale(1.08))
		m.Sphere(h.X+0.141*s, h.Y+sd*0.012*s, h.Z+0.038*s, 0.0055*s, 4, iron)
	}
	// 아래턱: 아래로 크게 벌림
	taperBlock(m, p(0.02, 0, -0.016), p(0.118, 0, -0.05), 0.046*s, 0.018*s, 0.034*s, 0.012*s, col)
	m.SetMat(MatFlat)
	// 입 안(붉은 입천장·혀)과 목구멍의 포구
	m.Ellipsoid(p(0.02, 0, -0.004), p(0.11, 0, -0.016), 0.018*s, 6, red)
	m.Rod(p(0.05, 0, -0.026), p(0.12, 0, -0.03), 0.007*s, 0.003*s, 4, hexc(0xd84a3a))
	m.Rod(p(0.015, 0, -0.006), p(0.075, 0, -0.008), 0.012*s, 0.012*s, 6, iron)
	m.Sphere(h.X+0.076*s, h.Y, h.Z-0.008*s, 0.007*s, 4, hexc(0x0c0c0c))
	for _, sd := range []float64{-1, 1} {
		// 송곳니(위는 아래로, 아래는 위로)
		for _, x := range []float64{0.118, 0.085} {
			m.Rod(p(x, sd*0.018, 0.0), p(x+0.004, sd*0.017, -0.02), 0.0055*s, 0.0008*s, 4, white)
		}
		m.Rod(p(0.106, sd*0.014, -0.044), p(0.104, sd*0.014, -0.022), 0.005*s, 0.0008*s, 4, white)
		// 눈: 부릅뜬 금빛 눈알 + 검은 눈동자 + 굵은 눈썹
		m.Sphere(h.X+0.04*s, h.Y+sd*0.027*s, h.Z+0.036*s, 0.013*s, 6, hexc(0xf4d24a))
		m.Sphere(h.X+0.049*s, h.Y+sd*0.033*s, h.Z+0.038*s, 0.006*s, 4, iron)
		m.Rod(p(0.018, sd*0.02, 0.05), p(0.064, sd*0.034, 0.05), 0.009*s, 0.005*s, 5, dark)
		// 사슴뿔: 뒤로 휘어 뻗고 가지 하나
		b0, b1, b2 := p(0.0, sd*0.018, 0.05), p(-0.06, sd*0.034, 0.088), p(-0.12, sd*0.04, 0.096)
		m.Rod(b0, b1, 0.008*s, 0.006*s, 4, gold)
		m.Rod(b1, b2, 0.006*s, 0.002*s, 4, gold)
		m.Rod(p(-0.035, sd*0.027, 0.073), p(-0.045, sd*0.034, 0.12), 0.005*s, 0.0015*s, 4, gold)
		// 볼 갈기: 뺨 뒤로 뻗은 지느러미
		for k := 0; k < 3; k++ {
			z := 0.03 - float64(k)*0.022
			m.Face(dark, p(0.01, sd*0.03, z+0.012), p(0.01, sd*0.03, z-0.01), p(-0.05, sd*(0.05+0.006*float64(k)), z-0.008))
		}
		// 긴 수염: 콧방울 옆에서 바깥·뒤로
		w0, w1, w2 := p(0.12, sd*0.022, 0.024), p(0.08, sd*0.075, 0.004), p(0.0, sd*0.1, -0.035)
		m.Rod(w0, w1, 0.0035*s, 0.0025*s, 3, gold)
		m.Rod(w1, w2, 0.0025*s, 0.001*s, 3, gold)
	}
	// 목덜미 갈기: 정수리에서 목을 따라 불꽃처럼
	for k := 0; k < 4; k++ {
		t := float64(k)
		a := p(-0.02-0.03*t, 0, 0.045-0.02*t)
		m.Face(dark, a.Add(v3(0.016*s, 0, 0)), a.Add(v3(-0.016*s, 0, -0.008*s)), a.Add(v3(-0.05*s, 0, 0.03*s)))
	}
	// 턱수염
	m.Face(gold.Scale(0.8), p(0.08, -0.012, -0.05), p(0.08, 0.012, -0.05), p(0.05, 0, -0.085))
	m.SetMat(old)
}

// taperBlock: a(뒤 가운데)에서 b(앞 가운데)로 가며 폭·높이가 바뀌는 각진 덩어리(조각한 나무 느낌).
func taperBlock(m *Mesh, a, b V3, w0, h0, w1, h1 float64, c RGB) {
	c0 := [4]V3{a.Add(v3(0, -w0/2, -h0/2)), a.Add(v3(0, w0/2, -h0/2)), a.Add(v3(0, w0/2, h0/2)), a.Add(v3(0, -w0/2, h0/2))}
	c1 := [4]V3{b.Add(v3(0, -w1/2, -h1/2)), b.Add(v3(0, w1/2, -h1/2)), b.Add(v3(0, w1/2, h1/2)), b.Add(v3(0, -w1/2, h1/2))}
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		sh := 1.0
		if i == 0 {
			sh = 0.75 // 밑면은 어둡게
		}
		m.Face(c.Scale(sh), c0[i], c0[j], c1[j], c1[i])
	}
	m.Face(c, c1[0], c1[1], c1[2], c1[3])
	m.Face(c.Scale(0.85), c0[0], c0[1], c0[2], c0[3])
}

// 동남아(크메르·버마): 길고 좁은 왕실 전투선, 솟은 나가 뱃머리, 가운데 정자(겹지붕)
func shipSEAsia(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, big bool) {
	gold := hexc(0xd0a840)
	if kind == "transport" || kind == "cog" {
		// 짐배는 정크 꼴
		shipJunk(m, h, kind, st, pc, anim, tier, big)
		return
	}
	if st.Civ == "siam_realm" {
		// Keep the original beam. A lower sheer leaves the river oars exposed.
		h.bowUp, h.sternUp = .095, .102
	} else {
		h.W *= 0.8
		h.bowUp, h.sternUp = 0.22, 0.18
	}
	h.full, h.bottom, h.strakes = 2, 0.55, 3
	h.band = hexc(0x8a2a1a).Mix(gold, 0.3)
	h.draw(m)
	L, H := h.L, h.H
	// 나가 머리(이물)와 꼬리(고물)
	bz := h.sheer(1)
	m.Begin(1)
	m.SetMat(MatFlat)
	nk := v3(L+0.01, 0, bz)
	m.Rod(nk, nk.Add(v3(0.06, 0, 0.12)), 0.022, 0.016, 5, gold)
	for k := -2; k <= 2; k++ {
		// 펼친 나가 머리 다섯
		a := float64(k) * 0.35
		p := nk.Add(v3(0.06, 0, 0.12))
		m.Rod(p, p.Add(v3(0.04*math.Cos(a), 0.05*math.Sin(a), 0.05)), 0.012, 0.008, 4, gold)
		m.Sphere(p.X+0.04*math.Cos(a)+0.01, p.Y+0.05*math.Sin(a), p.Z+0.055, 0.012, 4, gold)
	}
	m.Rod(v3(-L, 0, h.sheer(-1)), v3(-L-0.05, 0, h.sheer(-1)+0.16), 0.02, 0.006, 5, gold)
	if kind == "fishing" {
		paddles(m, h, 3, anim, h.wood, st.Skin)
		return
	}
	if st.Civ == "siam_realm" {
		siamRiverDeck(m, h, pc, anim, tier, kind)
		return
	}
	// 정자: 기둥 넷 위 겹지붕(뾰족)
	m.Begin(1)
	m.SetMat(MatFlat)
	px0, px1 := -L*0.25, L*0.1
	pw := h.W * 0.6
	for _, x := range []float64{px0, px1} {
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(x, s*pw, H-0.02), v3(x, s*pw, H+0.12), 0.006, 0.006, 4, gold)
		}
	}
	m.SetMat(MatTile)
	nt := 2 + boolInt(big || tier >= 2)
	for i := 0; i < nt; i++ {
		k := 1 - 0.25*float64(i)
		cx := (px0 + px1) / 2
		hw, hd := (px1-px0)/2*1.25*k, pw*1.35*k
		m.Hip(cx-hw, -hd, cx+hw, hd, H+0.12+float64(i)*0.05, 0.05, 0.015, 0.4, hexc(0x8a2a1a).Mix(gold, float64(i)*0.2))
	}
	m.SetMat(MatFlat)
	m.Rod(v3((px0+px1)/2, 0, H+0.12+float64(nt)*0.05), v3((px0+px1)/2, 0, H+0.3+float64(nt)*0.05), 0.006, 0.001, 4, gold)
	paddles(m, h, 8+tier*2, anim, h.wood, st.Skin)
	m.Begin(1)
	m.SetMat(MatFlat)
	shipFlag(m, -L*0.7, 0, H, 0.28, pc)
}

// 말레이: 쌍 아우트리거 코라코라 → 큰 종(탄자 돛 여럿)
func shipMalay(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, big bool) {
	h.bowUp, h.sternUp = 0.12, 0.12
	h.full, h.bottom, h.strakes = 2.2, 0.5, 3
	h.band = hexc(0x2a2a2a).Mix(pc, 0.3)
	jong := big || kind == "transport" || kind == "cog" || kind == "cannon"
	if jong {
		h.W *= 1.1
		h.sternW = 0.3
	}
	h.draw(m)
	L, H := h.L, h.H
	sail := hexc(0xc8a878)
	if !jong {
		// 아우트리거(양쪽 뜬 대나무)
		m.Begin(1)
		m.SetMat(MatLog)
		for _, s := range []float64{-1, 1} {
			y := s * (h.W + 0.18)
			m.Rod(v3(-L*0.6, y, 0.01), v3(L*0.6, y, 0.01), 0.018, 0.018, 5, hexc(0xb8a070))
			for _, x := range []float64{-L * 0.35, L * 0.3} {
				m.Rod(v3(x, s*h.W*0.7, H), v3(x, y, 0.03), 0.01, 0.01, 4, hexc(0x9a8458))
			}
		}
		mh := ternF(kind == "fishing", 0.4, 0.58)
		mast(m, 0, H-0.03, mh, 0.015, h.wood)
		tanjaSail(m, 0.02, H+0.05, H+mh*0.95, ternF(kind == "fishing", 0.18, 0.28), sail, h.wood)
		if kind != "fishing" {
			paddles(m, h, 6+tier*2, anim, h.wood, st.Skin)
		}
		return
	}
	// 종: 돛대 셋에 탄자 돛, 고물 갑판실
	m.Begin(1)
	cabin := ternF(kind == "transport", .715, .55)
	m.SetMat(MatPlank)
	m.Box(-L*0.95, -h.W*0.7, H-0.02, -L*cabin, h.W*0.7, H+0.1, h.wood.Scale(0.9), h.wood)
	m.SetMat(MatThatch)
	m.GableX(-L*0.98, -h.W*0.78, -L*(cabin-.03), h.W*0.78, H+0.1, 0.07, 0.02, hexc(0x8a7040), h.wood)
	for i, x := range []float64{L * 0.45, L * 0.05, -L * 0.4} {
		hh := []float64{0.55, 0.75, 0.55}[i]
		mast(m, x, H-0.03, hh, 0.017, h.wood)
		tanjaSail(m, x+0.02, H+0.08, H+hh*0.95, 0.24, sail, h.wood)
	}
	m.Begin(1)
	m.SetMat(MatFlat)
	m.Face(pc, v3(L*0.05, 0, H+0.78), v3(L*0.05-0.16, 0.01, H+0.76), v3(L*0.05, 0, H+0.71))
}

// 인도: 공작·마카라 뱃머리, 사각 돛, 고물 차양. 티리사다이는 돛대 셋.
func shipIndia(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, big bool) {
	h.bowUp, h.sternUp = 0.14, 0.1
	h.full, h.bottom, h.strakes = 2.4, 0.5, 3
	h.band = hexc(0x2a6a6a).Mix(pc, 0.3)
	h.draw(m)
	L, H := h.L, h.H
	gold := hexc(0xd0a840)
	cloth := hexc(0xf0e0c0)
	bz := h.sheer(1)
	// 공작 뱃머리(머리와 볏)
	m.Begin(1)
	m.SetMat(MatFlat)
	nk := v3(L+0.01, 0, bz)
	m.Rod(nk, nk.Add(v3(0.04, 0, 0.12)), 0.02, 0.012, 5, hexc(0x2a5a8a))
	hd := nk.Add(v3(0.05, 0, 0.13))
	m.Sphere(hd.X, 0, hd.Z, 0.022, 5, hexc(0x2a5a8a))
	m.Face(gold, hd.Add(v3(0.015, 0, -0.004)), hd.Add(v3(0.05, 0, -0.012)), hd.Add(v3(0.015, 0, -0.014)))
	for k := -1; k <= 1; k++ {
		m.Rod(hd, hd.Add(v3(-0.01, float64(k)*0.01, 0.045)), 0.002, 0.002, 3, gold)
	}
	eyes(m, h, 0.8)
	if kind == "fishing" {
		mast(m, 0, H-0.03, 0.42, 0.014, h.wood)
		squareSail(m, 0.02, H+0.1, H+0.4, 0.14, cloth, pc, 0, h.wood)
		return
	}
	// 고물 차양(산개)
	m.Begin(1)
	m.SetMat(MatCloth)
	m.Hip(-L*0.95, -h.W*0.75, -L*0.55, h.W*0.75, H+0.12, 0.05, 0.01, 0.3, pc.Mix(hexc(0xc04030), 0.4))
	m.SetMat(MatFlat)
	for _, x := range []float64{-L * 0.92, -L * 0.58} {
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(x, s*h.W*0.7, H-0.02), v3(x, s*h.W*0.7, H+0.12), 0.005, 0.005, 3, gold)
		}
	}
	nm := 1
	if big || kind == "transport" || kind == "cog" || tier >= 1 {
		nm = 2
	}
	if kind == "thirisadai" {
		nm = 3
	}
	xs := []float64{L * 0.05, L * 0.5, -L * 0.42}
	for i := 0; i < nm; i++ {
		hh := []float64{0.76, 0.5, 0.5}[i]
		mast(m, xs[i], H-0.03, hh, 0.019, h.wood)
		squareSail(m, xs[i]+0.03, H+hh*0.32, H+hh*0.92, []float64{0.27, 0.17, 0.17}[i], cloth, pc, 0, h.wood)
	}
	if kind == "galley" || kind == "fire" || kind == "thirisadai" {
		oars(m, h, 5+tier, -L*0.4, L*0.5, anim, h.wood)
	}
}

// 메소아메리카·남미 숲 지역: 통나무 카누(전투 카누는 방패를 둘렀고, 큰 배는 덮개를 얹었다)
func shipCanoe(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, big bool) {
	h.W *= 0.78
	h.H *= 0.75
	h.bowUp, h.sternUp = 0.05, 0.05
	h.full, h.bottom, h.strakes = 1.8, 0.6, 2
	h.wood = hexc(0x6a4428)
	h.band = h.wood.Mix(pc, 0.4)
	h.draw(m)
	L, H := h.L, h.H
	m.Begin(1)
	m.SetMat(MatFlat)
	// 이물·고물 끝 조각
	m.Rod(v3(L, 0, h.sheer(1)-0.02), v3(L+0.05, 0, h.sheer(1)+0.03), 0.02, 0.01, 4, h.wood)
	m.Rod(v3(-L, 0, h.sheer(-1)-0.02), v3(-L-0.05, 0, h.sheer(-1)+0.03), 0.02, 0.01, 4, h.wood)
	if kind == "fishing" {
		paddles(m, h, 2, anim, h.wood, st.Skin)
		return
	}
	if big || tier >= 1 {
		// 가운데 덮개(야자 이엉)
		m.SetMat(MatFlat)
		for _, x := range []float64{-L * 0.2, L * 0.12} {
			for _, s := range []float64{-1, 1} {
				m.Rod(v3(x, s*h.W*0.6, H-0.02), v3(x, s*h.W*0.6, H+0.1), 0.005, 0.005, 3, hexc(0x8a6a3a))
			}
		}
		m.SetMat(MatThatch)
		m.GableX(-L*0.25, -h.W*0.8, L*0.17, h.W*0.8, H+0.1, 0.06, 0.02, hexc(0xa8884a), hexc(0x8a6a3a))
	}
	if kind == "galley" || kind == "fire" || kind == "cannon" {
		shieldRow(m, h, 5+tier*2, pc, hexc(0xe0c890), 0.03)
		// 깃털 깃발
		m.Begin(1)
		m.SetMat(MatFlat)
		m.Rod(v3(-L*0.8, 0, H), v3(-L*0.8, 0, H+0.26), 0.004, 0.004, 3, h.wood)
		for k := 0; k < 4; k++ {
			m.Face(ternRGB(k%2 == 0, hexc(0x2a9a6a), pc), v3(-L*0.8, 0, H+0.26-float64(k)*0.035), v3(-L*0.8-0.08, 0.01, H+0.28-float64(k)*0.035), v3(-L*0.8, 0, H+0.23-float64(k)*0.035))
		}
	}
	paddles(m, h, 8+tier*2, anim, h.wood, st.Skin)
}

// 잉카: 발사 통나무 뗏목, A자 돛대에 무명 사각 돛, 갈대 오두막
func shipBalsa(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, big bool) {
	m.Begin(1)
	m.SetMat(MatLog)
	L, W := h.L*0.9, h.W*1.1
	n := 7
	for i := 0; i < n; i++ {
		y := -W + 2*W*(float64(i)+0.5)/float64(n)
		l := L * (1 - 0.25*math.Abs(y/W))
		m.Rod(v3(-l, y, 0.03), v3(l, y, 0.03), W/float64(n)*0.95, W/float64(n)*0.95, 6, hexc(0xc8b088))
	}
	H := 0.08
	m.SetMat(MatPlank)
	m.Box(-L*0.6, -W*0.9, H, L*0.6, W*0.9, H+0.015, hexc(0xa89060), hexc(0xb8a070))
	if kind != "fishing" && kind != "transport" && kind != "cog" {
		m.SetMat(MatThatch)
		m.Box(-L*0.55, -W*0.45, H+0.015, -L*0.1, W*0.45, H+0.1, hexc(0xb8a060), hexc(0xb8a060))
		m.GableX(-L*0.6, -W*0.55, -L*0.05, W*0.55, H+0.1, 0.07, 0.02, hexc(0xc8b070), hexc(0xb8a060))
	}
	// A자 돛대와 사각 돛
	mh := ternF(kind == "fishing", 0.4, 0.62)
	m.Begin(1)
	m.SetMat(MatLog)
	for _, s := range []float64{-1, 1} {
		m.Rod(v3(L*0.15, s*W*0.6, H), v3(L*0.15, 0, H+mh), 0.012, 0.01, 4, hexc(0x8a6a3a))
	}
	squareSail(m, L*0.15+0.02, H+mh*0.3, H+mh*0.92, ternF(kind == "fishing", 0.13, 0.24), hexc(0xf0e8d0), pc, 0, hexc(0x8a6a3a))
	if kind != "fishing" {
		// 잉카 무지개 깃발 대신 플레이어 색 깃발
		m.Begin(1)
		m.SetMat(MatFlat)
		shipFlag(m, -L*0.7, 0, H, 0.22, pc)
	}
	_ = big
}

// 서아프리카(말리): 니제르 강배 — 뾰족한 양 끝, 둥근 거적 지붕, 장대
func shipAfrica(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, big bool) {
	h.W *= 0.85
	h.H *= 0.8
	h.bowUp, h.sternUp = 0.08, 0.08
	h.full, h.bottom, h.strakes = 1.9, 0.55, 3
	h.wood = hexc(0x6a4a2a)
	h.band = h.wood.Mix(pc, 0.35)
	h.draw(m)
	L, H := h.L, h.H
	if kind != "fishing" {
		// 둥근 거적 지붕(반원 덮개)
		m.Begin(1)
		m.SetMat(MatThatch)
		x0, x1 := -L*0.45, L*0.25
		if kind == "transport" {
			x0, x1 = -L*.7, -L*.45
		}
		n := 6
		for i := 0; i < n; i++ {
			a0, a1 := math.Pi*float64(i)/float64(n), math.Pi*float64(i+1)/float64(n)
			w := h.W * 0.85
			r := ternF(kind == "cog", .205, .12)
			p := func(x, a float64) V3 { return v3(x, -math.Cos(a)*w, H-0.02+math.Sin(a)*r) }
			m.Face(hexc(0xb89a5a), p(x0, a0), p(x1, a0), p(x1, a1), p(x0, a1))
		}
		if big || tier >= 1 || kind == "transport" || kind == "cog" {
			mast(m, L*0.45, H-0.03, 0.5, 0.014, h.wood)
			squareSail(m, L*0.45+0.02, H+0.15, H+0.48, 0.17, hexc(0xe8dcc0), pc, 0, h.wood)
		}
	}
	// 장대로 미는 사공
	m.Begin(1)
	m.SetMat(MatFlat)
	m.Sphere(-L*0.75, 0, h.deckZ(-0.75)+0.06, 0.022, 5, st.Skin)
	sw := anim * 0.05
	m.Rod(v3(-L*0.75, 0.02, h.deckZ(-0.75)+0.1), v3(-L*0.9+sw, 0.1, -0.05), 0.004, 0.004, 3, h.wood)
	if kind == "galley" || kind == "fire" || kind == "cannon" {
		paddles(m, h, 6+tier*2, anim, h.wood, st.Skin)
		m.Begin(1)
		m.SetMat(MatFlat)
		shipFlag(m, L*0.7, 0, H, 0.22, pc)
	}
}

// shipFlag: 배에 다는 작은 깃발
func shipFlag(m *Mesh, x, y, z0, h float64, pc RGB) {
	old := m.SetMat(MatFlat)
	m.Rod(v3(x, y, z0), v3(x, y, z0+h), 0.005, 0.004, 3, hexc(0x4a3520))
	m.Face(pc, v3(x, y, z0+h), v3(x-0.12, y+0.005, z0+h-0.015), v3(x-0.12, y+0.005, z0+h-0.07), v3(x, y, z0+h-0.06))
	m.SetMat(old)
}
