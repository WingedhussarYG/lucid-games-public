package main

import "math"

const (
	hDefault = iota
	hCrossGable
	hJetty
	hLonghouse
	hTowerHouse
	hManor
	hOverhang
	hCourtyard
	hIzba
	hGassho
	hHanok
	hApsidal
	hHazarashen
	hTallHip
	hMashrabiya
	hKasbah
	hGranary
	hSiheyuan
	hHanTower
	hStiltCurve
	hStoneBase
	hLogKang
	hFeltGate
	hWagon
	hBalbal
	hOrnateYurt
	hHaveli
	hVeranda
	hGableTown
	hBaroque
	hPorchLong
	hHipCottage
	hByzDome
	hCubeDome
	hAdobeShrine
	hViet
)

const (
	cDefault = iota
	cPepper
	cHelm
	cSaddle
	cSpire4
	cTent
	cAttic
	cBartizan
	cSwallow
	cIrish
	cDome
	cSvan
	cBulb
	cBrickPyr
	cMamluk
	cTileDome
	cPagoda2
	cPavilion
	cOctPagoda
	cChhatri
	cShikhara
	cOvoo
	cPyatthat
	cPrangCap
	cHornCap
	cVietCap
)

const (
	kDefault = iota
	kDonjon
	kNorman
	kOrden
	kKremlin
	kRedFort
	kAlcazar
)

const (
	eNone = iota
	eCross
	eSaltire
	eChevron
	eNordic
	eDouble
	eCrescent
	eCrescentStar
	eSun
	eDisc
	eTriDots
	eFiveDots
	eWheel
	eEagle
	eTower
	eQuarter
	eTamga
	eLily
	eYinYang
	ePillars
	eWaves
	eTrident
	eLabrys
)

type civShapeDef struct {
	house, cap, keep, emblem int
	em, tunic                RGB
	vilHat                   int
}

var (
	emRed   = hexc(0xb82a24)
	emWhite = hexc(0xf0ece0)
	emGold  = hexc(0xd8b040)
	emBlack = hexc(0x222222)
	emBlue  = hexc(0x2a4a9a)
	emGreen = hexc(0x2a7a4a)
)

var civShapes = map[string]civShapeDef{
	"Britons":     {hCrossGable, cDefault, kNorman, eCross, emRed, hexc(0x6a2a2a), hk(HelmCap)},
	"Celts":       {hHipCottage, cIrish, kDefault, eTriDots, emWhite, hexc(0x2a6a3a), 0},
	"Franks":      {hTallHip, cPepper, kDonjon, eLily, emGold, hexc(0x2a3a8a), hk(HelmCap)},
	"Burgundians": {hJetty, cPepper, kDefault, eSaltire, emRed, hexc(0x8a2a3a), hk(HelmCap)},
	"Saxons":      {hLonghouse, cSaddle, kNorman, eChevron, emGold, hexc(0x6a5a2a), 0},
	"Goths":       {hLonghouse, cDefault, kDefault, eTamga, emGold, hexc(0x5a3a2a), hk(HelmFur)},
	"Teutons":     {hGableTown, cHelm, kOrden, eCross, emBlack, hexc(0x3a3a3a), hk(HelmCap)},
	"Bohemians":   {hBaroque, cBulb, kDefault, eQuarter, emRed, hexc(0x8a2a2a), hk(HelmCap)},
	"Vikings":     {hLonghouse, cDefault, kDefault, eWheel, emWhite, hexc(0x8a6a2a), 0},
	"Danes":       {hJetty, cSaddle, kDefault, eNordic, emWhite, hexc(0xa82a2a), 0},
	"Varangians":  {hIzba, cTent, kKremlin, eTrident, emGold, hexc(0x2a4a7a), hk(HelmFur)},
	"Magyars":     {hPorchLong, cSpire4, kDefault, eDouble, emWhite, hexc(0x2a6a3a), hk(HelmKolpak)},
	"Slavs":       {hIzba, cTent, kKremlin, eSun, emGold, hexc(0xa82a2a), hk(HelmFur)},
	"Bulgarians":  {hOverhang, cDefault, kDefault, eChevron, emGold, hexc(0x2a6a3a), hk(HelmFur)},
	"Lithuanians": {hIzba, cBrickPyr, kOrden, ePillars, emGold, hexc(0x2a4a2a), 0},
	"Poles":       {hManor, cAttic, kOrden, eEagle, emWhite, hexc(0xb82a2a), hk(HelmKolpak)},
	"Byzantines":  {hByzDome, cDome, kDefault, eEagle, emGold, hexc(0x5a2a6a), 0},
	"Spanish":     {hCourtyard, cBartizan, kAlcazar, eTower, emGold, hexc(0xa8402a), hk(HelmCap)},
	"Italians":    {hTowerHouse, cSwallow, kDefault, eQuarter, emWhite, hexc(0x2a5a4a), hk(HelmCap)},
	"Portuguese":  {hDefault, cBartizan, kAlcazar, eFiveDots, emBlue, hexc(0x2a3a8a), hk(HelmCap)},
	"Sicilians":   {hCubeDome, cDome, kNorman, eTriDots, emGold, hexc(0xa8582a), 0},
	"Romans":      {hCourtyard, cDefault, kDefault, eEagle, emGold, hexc(0x9a2a24), 0},
	"Armenians":   {hHazarashen, cDefault, kDefault, eWheel, emGold, hexc(0xa83a2a), hk(HelmCap)},
	"Georgians":   {hTowerHouse, cSvan, kDefault, eCross, emRed, hexc(0x8a2a2a), hk(HelmFur)},
	"Persians":    {hCourtyard, cTileDome, kDefault, eSun, emGold, hexc(0x2a6a8a), hk(HelmTurban)},
	"Saracens":    {hMashrabiya, cMamluk, kDefault, eCrescent, emWhite, hexc(0x6a5a3a), hk(HelmTurban)},
	"Turks":       {hOverhang, cDefault, kDefault, eCrescentStar, emWhite, hexc(0xa82a2a), hk(HelmTurban)},
	"Berbers":     {hKasbah, cDefault, kDefault, eWaves, emGold, hexc(0x2a6a6a), hk(HelmTurban)},
	"Malians":     {hGranary, cDefault, kDefault, eChevron, emGold, hexc(0xc8902a), hk(HelmCap)},
	"Ethiopians":  {hDefault, cDefault, kDefault, eCross, emGold, hexc(0x2a7a3a), 0},
	"Mongols":     {hDefault, cOvoo, kDefault, eSun, emGold, hexc(0x2a5a9a), hk(HelmFur)},
	"Huns":        {hWagon, cOvoo, kDefault, eTamga, emRed, hexc(0x6a3a2a), hk(HelmFur)},
	"Cumans":      {hBalbal, cOvoo, kDefault, eTamga, emGold, hexc(0x9a3a2a), hk(HelmFur)},
	"Tatars":      {hOrnateYurt, cTileDome, kDefault, eCrescent, emGold, hexc(0x2a7a7a), hk(HelmFur)},
	"Chinese":     {hSiheyuan, cPagoda2, kDefault, eDisc, emGold, hexc(0xa82a24), hk(HelmStraw)},
	"Japanese":    {hGassho, cDefault, kDefault, eDisc, emRed, hexc(0x2a2a3a), hk(HelmStraw)},
	"Koreans":     {hHanok, cPavilion, kDefault, eYinYang, emRed, hexc(0x2a6a6a), hk(HelmGat)},
	"Jurchens":    {hLogKang, cDefault, kDefault, eSun, emGold, hexc(0x4a6a3a), hk(HelmFur)},
	"Khitans":     {hFeltGate, cOctPagoda, kDefault, eTamga, emGold, hexc(0x6a4a2a), hk(HelmFur)},
	"Shu":         {hStoneBase, cDefault, kDefault, eDisc, emGreen, hexc(0x2a6a3a), hk(HelmStraw)},
	"Wei":         {hHanTower, cPagoda2, kDefault, eDisc, emBlue, hexc(0x2a3a6a), hk(HelmStraw)},
	"Wu":          {hStiltCurve, cDefault, kDefault, eWaves, emRed, hexc(0xa83a2a), hk(HelmStraw)},
	"Burmese":     {hDefault, cPyatthat, kDefault, eSun, emGold, hexc(0x8a5a2a), 0},
	"Khmer":       {hDefault, cPrangCap, kDefault, eWheel, emGold, hexc(0x6a4a2a), 0},
	"Malay":       {hDefault, cHornCap, kDefault, eWaves, emGold, hexc(0x2a5a3a), 0},
	"Vietnamese":  {hViet, cVietCap, kDefault, eSun, emGold, hexc(0x2a4a2a), hk(HelmStraw)},
	"Hindustan":   {hHaveli, cChhatri, kRedFort, eSun, emGold, hexc(0x2a5a3a), hk(HelmTurban)},
	"Bengalis":    {hDefault, cDefault, kDefault, eWheel, emGold, hexc(0xa83a2a), hk(HelmTurban)},
	"Dravidians":  {hDefault, cDefault, kDefault, eWheel, emGold, hexc(0xc8902a), 0},
	"Gurjaras":    {hVeranda, cShikhara, kDefault, eSun, emRed, hexc(0xc85a2a), hk(HelmTurban)},
	"Aztecs":      {hAdobeShrine, cDefault, kDefault, eSun, emBlue, hexc(0x2a6aa8), 0},
	"Mayans":      {hApsidal, cDefault, kDefault, eChevron, emGreen, hexc(0x2a8a6a), 0},
	"Incas":       {hDefault, cDefault, kDefault, eSun, emGold, hexc(0xa82a2a), hk(HelmCap)},
	"Mapuche":     {hDefault, cDefault, kDefault, eTriDots, emWhite, hexc(0x2a3a8a), 0},
	"Muisca":      {hDefault, cDefault, kDefault, eSun, emGold, hexc(0xc89a2a), 0},
	"Tupi":        {hDefault, cDefault, kDefault, eWaves, emRed, hexc(0x2a8a3a), 0},
}

func applyCivShape(s *ArtStyle, key string) {
	d, ok := civShapes[key]
	if !ok {
		return
	}
	s.House, s.Cap, s.Keep, s.Emblem, s.EmCol, s.Tunic, s.VilHat = d.house, d.cap, d.keep, d.emblem, d.em, d.tunic, d.vilHat
}

func emblemOn(m *Mesh, kind int, c RGB, at func(a, b float64) V3, r float64) {
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	q := func(a0, b0, a1, b1 float64) { m.Face(c, at(a0, b0), at(a1, b0), at(a1, b1), at(a0, b1)) }
	bar := func(a0, b0, a1, b1, w float64) {
		da, db := a1-a0, b1-b0
		l := math.Hypot(da, db)
		na, nb := -db/l*w/2, da/l*w/2
		m.Face(c, at(a0-na, b0-nb), at(a1-na, b1-nb), at(a1+na, b1+nb), at(a0+na, b0+nb))
	}
	disc := func(a, b, rr float64, n int) {
		var pts []V3
		for i := 0; i < n; i++ {
			t := float64(i) / float64(n) * 2 * math.Pi
			pts = append(pts, at(a+math.Cos(t)*rr, b+math.Sin(t)*rr))
		}
		m.Face(c, pts...)
	}
	w := r * 0.22
	switch kind {
	case eCross:
		q(-w/2, -r*0.8, w/2, r*0.8)
		q(-r*0.6, -w/2+r*0.15, r*0.6, w/2+r*0.15)
	case eSaltire:
		bar(-r*0.6, -r*0.6, r*0.6, r*0.6, w)
		bar(-r*0.6, r*0.6, r*0.6, -r*0.6, w)
	case eChevron:
		bar(-r*0.6, -r*0.2, 0, r*0.4, w)
		bar(0, r*0.4, r*0.6, -r*0.2, w)
	case eNordic:
		q(-r*0.3-w/2, -r*0.8, -r*0.3+w/2, r*0.8)
		q(-r*0.7, -w/2, r*0.7, w/2)
	case eDouble:
		q(-w/2, -r*0.8, w/2, r*0.8)
		q(-r*0.45, r*0.25, r*0.45, r*0.25+w*0.8)
		q(-r*0.3, r*0.55, r*0.3, r*0.55+w*0.8)
	case eCrescent, eCrescentStar:
		var pts []V3
		for i := 0; i <= 10; i++ {
			t := -2.2 + 4.4*float64(i)/10
			pts = append(pts, at(math.Cos(t)*r*0.55-r*0.1, math.Sin(t)*r*0.55))
		}
		for i := 10; i >= 0; i-- {
			t := -1.9 + 3.8*float64(i)/10
			pts = append(pts, at(math.Cos(t)*r*0.42+r*0.05, math.Sin(t)*r*0.42))
		}
		m.Face(c, pts...)
		if kind == eCrescentStar {
			disc(r*0.4, 0, r*0.12, 5)
		}
	case eSun:
		disc(0, 0, r*0.28, 10)
		for i := 0; i < 8; i++ {
			t := float64(i) / 8 * 2 * math.Pi
			bar(math.Cos(t)*r*0.35, math.Sin(t)*r*0.35, math.Cos(t)*r*0.65, math.Sin(t)*r*0.65, w*0.5)
		}
	case eDisc:
		disc(0, 0, r*0.42, 14)
	case eTriDots:
		for i := 0; i < 3; i++ {
			t := float64(i)/3*2*math.Pi + 0.5
			disc(math.Cos(t)*r*0.35, math.Sin(t)*r*0.35, r*0.16, 8)
		}
	case eFiveDots:
		for _, p := range [][2]float64{{0, 0}, {-0.35, 0.35}, {0.35, 0.35}, {-0.35, -0.35}, {0.35, -0.35}} {
			disc(p[0]*r, p[1]*r, r*0.13, 7)
		}
	case eWheel:
		disc(0, 0, r*0.12, 8)
		for i := 0; i < 8; i++ {
			t := float64(i) / 8 * 2 * math.Pi
			bar(0, 0, math.Cos(t)*r*0.6, math.Sin(t)*r*0.6, w*0.4)
		}
	case eEagle:

		m.Face(c, at(0, r*0.45), at(-r*0.7, r*0.2), at(-r*0.5, -r*0.05), at(0, r*0.05))
		m.Face(c, at(0, r*0.45), at(0, r*0.05), at(r*0.5, -r*0.05), at(r*0.7, r*0.2))
		q(-w*0.6, -r*0.55, w*0.6, r*0.5)
		disc(0, r*0.55, r*0.1, 6)
	case eTower:
		q(-r*0.35, -r*0.55, r*0.35, r*0.25)
		for _, a := range []float64{-0.35, -0.05, 0.25} {
			q(a*r, r*0.25, (a+0.1)*r, r*0.4)
		}
	case eQuarter:
		q(-r*0.6, 0, 0, r*0.6)
		q(0, -r*0.6, r*0.6, 0)
	case eTamga:
		bar(0, -r*0.6, 0, r*0.1, w*0.6)
		bar(0, r*0.1, -r*0.4, r*0.55, w*0.6)
		bar(0, r*0.1, r*0.4, r*0.55, w*0.6)
	case eLily:
		m.Face(c, at(0, r*0.65), at(-r*0.14, r*0.1), at(0, -r*0.3), at(r*0.14, r*0.1))
		m.Face(c, at(-r*0.1, 0), at(-r*0.55, r*0.35), at(-r*0.45, -r*0.1), at(-r*0.15, -r*0.2))
		m.Face(c, at(r*0.1, 0), at(r*0.15, -r*0.2), at(r*0.45, -r*0.1), at(r*0.55, r*0.35))
		q(-r*0.3, -r*0.28, r*0.3, -r*0.18)
	case eYinYang:
		var pts []V3
		for i := 0; i <= 12; i++ {
			t := math.Pi/2 + math.Pi*float64(i)/12
			pts = append(pts, at(math.Cos(t)*r*0.5, math.Sin(t)*r*0.5))
		}
		m.Face(c, pts...)
		disc(0, r*0.25, r*0.12, 6)
	case ePillars:
		q(-r*0.4, -r*0.5, -r*0.15, r*0.3)
		q(r*0.15, -r*0.5, r*0.4, r*0.3)
		q(-r*0.5, r*0.3, r*0.5, r*0.45)
	case eWaves:
		for _, b := range []float64{-0.3, 0, 0.3} {
			for i := 0; i < 4; i++ {
				a0 := -0.6 + float64(i)*0.3
				bar(a0*r, b*r, (a0+0.15)*r, (b+0.12)*r, w*0.5)
				bar((a0+0.15)*r, (b+0.12)*r, (a0+0.3)*r, b*r, w*0.5)
			}
		}
	case eTrident:
		bar(0, -r*0.6, 0, r*0.5, w*0.6)
		bar(-r*0.4, r*0.5, -r*0.4, -r*0.05, w*0.5)
		bar(r*0.4, r*0.5, r*0.4, -r*0.05, w*0.5)
		bar(-r*0.4, -r*0.05, r*0.4, -r*0.05, w*0.5)
	case eLabrys:
		bar(0, -r*0.7, 0, r*0.7, w*0.4)
		m.Face(c, at(0, r*0.35), at(-r*0.6, r*0.65), at(-r*0.6, r*0.05))
		m.Face(c, at(0, r*0.35), at(r*0.6, r*0.05), at(r*0.6, r*0.65))
	}
}

func helmetExtra(m *Mesh, l Look, head V3, s float64, metal, pc RGB) {
	switch l.Helm {
	case HelmMorion:

		m.Lathe(head.X, head.Y, head.Z+0.0*s, 0.08*s, [][2]float64{{0, 0.1 * s}, {0.15, 0.06 * s}, {0.5, 0.058 * s}, {1, 0.02 * s}}, 12, metal, false)
		m.Face(metal.Scale(0.9), head.Add(v3(-0.06*s, 0, 0.06*s)), head.Add(v3(0.06*s, 0, 0.06*s)), head.Add(v3(0.03*s, 0, 0.13*s)), head.Add(v3(-0.03*s, 0, 0.13*s)))
	case HelmSallet:

		m.LatheAxis(head.Add(v3(0.03*s, 0, -0.01*s)), v3(-1, 0, 0.12), 0.15*s, [][2]float64{{0, 0.064 * s}, {0.5, 0.066 * s}, {1, 0.03 * s}}, 10, metal, true)
		m.Lathe(head.X, head.Y, head.Z+0.01*s, 0.06*s, [][2]float64{{0, 0.064 * s}, {1, 0.02 * s}}, 10, metal, false)
		m.SetMat(MatFlat)
		m.Face(hexc(0x141414), head.Add(v3(0.063*s, -0.04*s, 0.0)), head.Add(v3(0.063*s, 0.04*s, 0.0)), head.Add(v3(0.063*s, 0.04*s, 0.012*s)), head.Add(v3(0.063*s, -0.04*s, 0.012*s)))
	case HelmKolpak:
		m.SetMat(MatFur)
		m.Lathe(head.X, head.Y, head.Z+0.0*s, 0.1*s, [][2]float64{{0, 0.066 * s}, {0.6, 0.064 * s}, {1, 0.055 * s}}, 10, hexc(0x2a2018), true)
		m.SetMat(MatCloth)
		m.Face(pc, head.Add(v3(-0.04*s, 0, 0.1*s)), head.Add(v3(0.0, 0, 0.1*s)), head.Add(v3(-0.06*s, 0.01*s, 0.06*s)))
		m.SetMat(MatFlat)
		m.Face(hexc(0xf0f0e8), head.Add(v3(0.0, 0.05*s, 0.06*s)), head.Add(v3(-0.02*s, 0.06*s, 0.2*s)), head.Add(v3(-0.035*s, 0.055*s, 0.19*s)))
	case HelmShishak:
		m.Lathe(head.X, head.Y, head.Z-0.005*s, 0.15*s, [][2]float64{{0, 0.06 * s}, {0.4, 0.056 * s}, {0.75, 0.025 * s}, {1, 0.004 * s}}, 10, metal, false)
		m.Lathe(head.X, head.Y, head.Z-0.07*s, 0.07*s, [][2]float64{{0, 0.07 * s}, {1, 0.062 * s}}, 10, metal.Scale(0.75), false)
		m.SetMat(MatCloth)
		m.Lathe(head.X, head.Y, head.Z+0.0, 0.025*s, [][2]float64{{0, 0.063 * s}, {1, 0.063 * s}}, 10, pc.Mix(hexc(0xf0ece0), 0.4), false)
	case HelmGat:
		m.SetMat(MatFlat)
		blk := hexc(0x18181c)
		m.Lathe(head.X, head.Y, head.Z+0.035*s, 0.012*s, [][2]float64{{0, 0.13 * s}, {1, 0.13 * s}}, 14, blk, true)
		m.Lathe(head.X, head.Y, head.Z+0.045*s, 0.07*s, [][2]float64{{0, 0.045 * s}, {1, 0.04 * s}}, 10, blk, true)
	case HelmSpangen:
		m.Lathe(head.X, head.Y, head.Z-0.005*s, 0.12*s, [][2]float64{{0, 0.06 * s}, {0.5, 0.05 * s}, {1, 0.008 * s}}, 8, metal.Mix(hexc(0xc89a50), 0.35), false)
		for i := 0; i < 4; i++ {
			a := float64(i) * math.Pi / 2
			p := head.Add(v3(math.Cos(a)*0.058*s, math.Sin(a)*0.058*s, 0))
			m.Rod(p, head.Add(v3(0, 0, 0.11*s)), 0.006*s, 0.004*s, 3, hexc(0xc89a40))
		}
	case HelmBarbute:
		m.Lathe(head.X, head.Y, head.Z-0.07*s, 0.14*s, [][2]float64{{0, 0.064 * s}, {0.7, 0.064 * s}, {1, 0.03 * s}}, 12, metal, true)
		m.SetMat(MatFlat)

		m.Face(hexc(0x141414), head.Add(v3(0.065*s, -0.008*s, -0.06*s)), head.Add(v3(0.065*s, 0.008*s, -0.06*s)), head.Add(v3(0.065*s, 0.008*s, 0.0)), head.Add(v3(0.065*s, -0.008*s, 0.0)))
		m.Face(hexc(0x141414), head.Add(v3(0.065*s, -0.04*s, 0.0)), head.Add(v3(0.065*s, 0.04*s, 0.0)), head.Add(v3(0.065*s, 0.04*s, 0.012*s)), head.Add(v3(0.065*s, -0.04*s, 0.012*s)))
	case HelmSpectacle:
		m.Lathe(head.X, head.Y, head.Z-0.005*s, 0.11*s, [][2]float64{{0, 0.06 * s}, {0.5, 0.055 * s}, {1, 0.01 * s}}, 10, metal, false)
		for _, d := range []float64{-1, 1} {
			e := head.Add(v3(0.06*s, d*0.022*s, -0.01*s))
			m.LatheAxis(e, v3(1, 0, 0), 0.008*s, [][2]float64{{0, 0.016 * s}, {1, 0.016 * s}}, 8, metal.Scale(0.85), false)
		}
	case HelmBascinet, HelmHounskull:

		m.Lathe(head.X, head.Y, head.Z-0.1*s, 0.09*s, [][2]float64{{0, 0.086 * s}, {0.6, 0.068 * s}, {1, 0.063 * s}}, 10, metal.Scale(0.78), false)
		m.LatheAxis(head.Add(v3(0.002*s, 0, -0.012*s)), v3(-0.12, 0, 1), 0.14*s, [][2]float64{{0, 0.065 * s}, {0.35, 0.062 * s}, {0.7, 0.042 * s}, {0.9, 0.018 * s}, {1, 0.004 * s}}, 10, metal, false)
		if l.Helm == HelmHounskull {

			m.LatheAxis(head.Add(v3(0.035*s, 0, -0.012*s)), v3(1, 0, -0.05), 0.075*s, [][2]float64{{0, 0.052 * s}, {0.55, 0.032 * s}, {1, 0.004 * s}}, 8, metal.Scale(0.95), false)
			m.SetMat(MatFlat)
			for _, d := range []float64{-1, 1} {
				e := head.Add(v3(0.068*s, d*0.02*s, 0.008*s))
				m.Face(hexc(0x141414), e.Add(v3(0, -0.012*s, -0.003*s)), e.Add(v3(0, 0.012*s, -0.003*s)), e.Add(v3(-0.006*s, 0.012*s, 0.004*s)), e.Add(v3(-0.006*s, -0.012*s, 0.004*s)))
			}
		}
	case HelmAlopekis:

		m.SetMat(MatFur)
		fox := hexc(0xb0602a)
		m.Lathe(head.X-0.004*s, head.Y, head.Z-0.008*s, 0.095*s, [][2]float64{{0, 0.064 * s}, {0.5, 0.06 * s}, {1, 0.02 * s}}, 10, fox, true)
		for _, d := range []float64{-1, 1} {
			p := head.Add(v3(0.01*s, d*0.03*s, 0.07*s))
			m.Face(fox.Scale(0.85), p.Add(v3(0, -0.012*s, 0)), p.Add(v3(0, 0.012*s, 0)), p.Add(v3(-0.004*s, d*0.004*s, 0.04*s)))
		}
		m.Face(fox.Scale(0.9), head.Add(v3(-0.06*s, -0.03*s, 0.03*s)), head.Add(v3(-0.06*s, 0.03*s, 0.03*s)), head.Add(v3(-0.085*s, 0.02*s, -0.12*s)), head.Add(v3(-0.085*s, -0.02*s, -0.12*s)))
		m.Face(hexc(0xf0ece0), head.Add(v3(-0.085*s, 0.02*s, -0.12*s)), head.Add(v3(-0.085*s, -0.02*s, -0.12*s)), head.Add(v3(-0.088*s, 0, -0.15*s)))
	case HelmBork:

		m.SetMat(MatCloth)
		felt := hexc(0xece6d8)
		m.Lathe(head.X-0.006*s, head.Y, head.Z-0.005*s, 0.17*s, [][2]float64{{0, 0.062 * s}, {0.15, 0.06 * s}, {1, 0.07 * s}}, 10, felt, true)
		m.Face(felt.Scale(0.92), head.Add(v3(-0.07*s, -0.045*s, 0.16*s)), head.Add(v3(-0.07*s, 0.045*s, 0.16*s)), head.Add(v3(-0.095*s, 0.04*s, -0.07*s)), head.Add(v3(-0.095*s, -0.04*s, -0.07*s)))
		m.SetMat(MatMetal)
		m.Rod(head.Add(v3(0.058*s, 0, 0.0)), head.Add(v3(0.066*s, 0, 0.075*s)), 0.009*s, 0.006*s, 4, hexc(0xd8b040))
	case HelmLitham:

		m.SetMat(MatCloth)
		ind := hexc(0x2a2a40).Mix(pc, 0.15)
		m.Lathe(head.X-0.005*s, head.Y, head.Z+0.0*s, 0.085*s, [][2]float64{{0, 0.064 * s}, {0.3, 0.076 * s}, {0.6, 0.076 * s}, {0.9, 0.055 * s}, {1, 0.02 * s}}, 12, ind, false)
		m.Lathe(head.X-0.002*s, head.Y, head.Z-0.055*s, 0.05*s, [][2]float64{{0, 0.056 * s}, {1, 0.054 * s}}, 10, ind.Scale(0.9), false)
		m.Face(ind.Scale(0.85), head.Add(v3(-0.06*s, -0.02*s, -0.01*s)), head.Add(v3(-0.06*s, 0.02*s, -0.01*s)), head.Add(v3(-0.085*s, 0.015*s, -0.13*s)), head.Add(v3(-0.085*s, -0.015*s, -0.13*s)))
	case HelmTassel:
		m.Lathe(head.X, head.Y, head.Z-0.01*s, 0.11*s, [][2]float64{{0, 0.066 * s}, {0.3, 0.06 * s}, {1, 0.012 * s}}, 10, metal, false)
		m.Lathe(head.X, head.Y, head.Z-0.07*s, 0.07*s, [][2]float64{{0, 0.07 * s}, {1, 0.064 * s}}, 10, metal.Scale(0.8), false)
		m.SetMat(MatFur)
		m.Cone(head.X, head.Y, head.Z+0.1*s, 0.07*s, 0.03*s, 6, hexc(0xc82a24))
	default:
		if ancientHelm(l.Helm) {
			ancientHelmet(m, l, head, s, metal, pc)
		}
	}
}
