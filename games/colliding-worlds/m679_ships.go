package main

import (
	"math"
	"os"
)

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
	"Britons": aCog, "Franks": aCog, "Teutons": aCog, "Burgundians": aCog, "Celts": aLongship, "Goths": aMedGalley,
	"Bohemians": aCog, "Poles": aCog, "Magyars": aLodya, "Lithuanians": aLodya, "Slavs": aLodya, "Bulgarians": aLodya,
	"Cumans": aLodya, "Tatars": aLodya, "Huns": aCanoe, "Vikings": aLongship, "Danes": aLongship, "Varangians": aLodya,
	"Saxons": aLongship, "Italians": aMedGalley, "Byzantines": aMedGalley, "Sicilians": aMedGalley, "Romans": aMedGalley,
	"Armenians": aMedGalley, "Georgians": aMedGalley, "Spanish": aIberian, "Portuguese": aIberian, "Saracens": aMedGalley,
	"Berbers": aDhow, "Persians": aDhow, "Ethiopians": aDhow, "Turks": aOttoman, "Chinese": aJunk, "Shu": aJunk,
	"Wei": aJunk, "Wu": aJunk, "Jurchens": aJunk, "Khitans": aJunk, "Mongols": aJunk, "Vietnamese": aJunk,
	"Japanese": aJapan, "Koreans": aKorea, "Khmer": aSEAsia, "Burmese": aSEAsia, "Malay": aMalay, "Hindustan": aIndia,
	"Bengalis": aIndia, "Dravidians": aIndia, "Gurjaras": aDhow, "Aztecs": aCanoe, "Mayans": aCanoe, "Tupi": aCanoe,
	"Mapuche": aCanoe, "Muisca": aCanoe, "Incas": aBalsa, "Malians": aAfrica,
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
	case "seasia":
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

type hullSpec struct {
	L, W, H        float64
	bowUp, sternUp float64
	bowW, sternW   float64
	full           float64
	bottom         float64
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
					c = c.Scale(0.92)
				}
				if k == 0 {
					c = h.band
				}
				m.Face(c, h.pt(t0, side, f0), h.pt(t1, side, f0), h.pt(t1, side, f1), h.pt(t0, side, f1))
			}
		}
	}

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

func mast(m *Mesh, x, z0, h, r float64, wood RGB) {
	if hdModels {
		rigTops = append(rigTops, v3(x, 0, z0+h))
	}
	m.Begin(1)
	old := m.SetMat(MatLog)
	m.Rod(v3(x, 0, z0), v3(x, 0, z0+h), r, r*0.7, 6, wood.Scale(0.8))
	m.SetMat(old)
}

func squareSail(m *Mesh, x, z0, z1, w float64, cloth, pc RGB, em int, wood RGB) {
	if curSail.em != 0 && em != 4 {
		em = curSail.em
	}
	m.Begin(1)
	old := m.SetMat(MatCloth)
	b := 0.05 * (z1 - z0) / 0.5
	zm := (z0 + z1) / 2
	a, c := v3(x+0.01, -w, z1), v3(x+0.01, w, z1)
	d, e := v3(x+b, w*0.95, zm), v3(x+b, -w*0.95, zm)
	f, g := v3(x+0.02, w*0.9, z0), v3(x+0.02, -w*0.9, z0)
	switch em {
	case 2:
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
	case 1:
		rectE(pc, -0.12, 0.1, 0.12, 0.9)
		rectE(pc, -0.62, 0.52, 0.62, 0.68)
	case 3:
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

		rectE(pc.Mix(cloth, 0.2), -0.98, 0.38, 0.98, 0.56)
	case 5:
		for i := 0; i < 5; i++ {
			if i%2 == 1 {
				v0 := 0.04 + 0.92*float64(i)/5
				rectE(pc.Mix(hexc(0xb02a20), 0.35), -0.98, v0, 0.98, v0+0.92/5)
			}
		}
	case 6:
		for i := 0; i < 4; i++ {
			for j := 0; j < 4; j++ {
				if (i+j)%2 == 0 {
					u0, v0 := -0.96+0.48*float64(i), 0.04+0.23*float64(j)
					rectE(pc.Mix(hexc(0xb02a20), 0.35), u0, v0, u0+0.48, v0+0.23)
				}
			}
		}
	case 7:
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
	case 4:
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

func oars(m *Mesh, h *hull, n int, x0, x1, anim float64, wood RGB) {
	m.Begin(1)
	old := m.SetMat(MatPlank)
	for i := 0; i < n; i++ {
		x := x0 + (x1-x0)*float64(i)/math.Max(1, float64(n-1))
		t := x / h.L
		qs := anim * 0.07
		for _, side := range []float64{-1, 1} {
			p := h.pt(t, side, 0.25)
			m.Rod(p, v3(x-0.04+qs, side*(h.half(t)+0.22), -0.03), 0.006, 0.006, 3, wood)
		}
	}
	m.SetMat(old)
}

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
			qs := anim * 0.05
			m.Rod(p.Add(v3(0.02, 0, 0.06)), v3(x-0.03+qs, side*(h.half(t)+0.08), -0.02), 0.005, 0.005, 3, wood)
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

func castleBox(m *Mesh, x0, x1, w, z0, z1 float64, wood, pc RGB, cren bool) {
	m.Begin(1)
	old := m.SetMat(MatPlank)
	m.Box(x0, -w, z0, x1, w, z1, wood, wood.Scale(1.08))
	if cren {
		m.Crenel(x0, -w, x1, w, z1, 0.025, wood.Scale(0.9))
	}
	m.SetMat(MatFlat)

	m.Face(pc, v3(x0, w+0.002, z1-0.03), v3(x1, w+0.002, z1-0.03), v3(x1, w+0.002, z1-0.01), v3(x0, w+0.002, z1-0.01))
	m.Face(pc, v3(x0, -w-0.002, z1-0.03), v3(x1, -w-0.002, z1-0.03), v3(x1, -w-0.002, z1-0.01), v3(x0, -w-0.002, z1-0.01))
	m.SetMat(old)
}

func shipDims(kind string) (L, W, H float64) {
	L, W, H = 0.55, 0.2, 0.18
	switch kind {
	case "fishing":
		L, W, H = 0.36, 0.13, 0.11
	case "galley", "fire", "dromon", "thirisadai", "longboat", "dragon":
		L, W, H = 0.72, 0.19, 0.15
	case "cannon", "caravel", "cog", "transport", "hulk", "carrack", "catgalleon":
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
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	if kind == "turtle" {
		turtleShip(m, st, pc, anim, tier)
		return
	}
	if ancientShip(m, kind, st, pc, anim, tier) {
		return
	}
	arch := shipArchOf(st)
	switch kind {
	case "longboat":
		arch = aLongship
	case "caravel":
		arch = aIberian
	case "dromon":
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
		wood = hexc(0x7a5a3a)
	}
	big := kind == "cannon" || kind == "carrack" || kind == "hulk" || kind == "catgalleon" || (kind == "galley" && tier >= 2)
	h := &hull{wood: wood, band: wood.Mix(pc, 0.3)}
	if st.Band != (RGB{}) {
		h.band = st.Band.Mix(pc, 0.3)
	}
	h.L, h.W, h.H = L, W, H
	curSail.em, curSail.st = st.SailEm, st
	defer func() { curSail.em, curSail.st = 0, nil }()
	if hdModels {
		rigTops = rigTops[:0]
		defer func() { hdShip(m, h, wood) }()
	}
	if kind == "demo" {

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
		shipJunk(m, h, kind, st, pc, anim, tier, big)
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
	if kind == "fishing" {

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

		m.Begin(1)
		m.SetMat(MatMetal)
		z := h.sheer(-1)
		m.Rod(v3(-L*0.97, 0, z), v3(-L*0.97, 0, z+0.12), 0.006, 0.006, 3, hexc(0x3a3a3a))
		m.SetMat(MatFlat)
		m.Glow(hexc(0xffd070), v3(-L*0.97-0.02, 0, z+0.12), v3(-L*0.97+0.02, 0, z+0.12), v3(-L*0.97, 0, z+0.17))
	}
}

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

	if kind != "transport" || tier > 0 {
		castleBox(m, -L*0.98, -L*0.55, h.W*0.85, H-0.02, H+0.12, h.wood, pc, tier >= 1 || big)
		castleBox(m, L*0.62, L*0.98, h.W*0.5, H+0.01, H+0.11, h.wood, pc, tier >= 1 || big)
	}
	if big || kind == "cog" || kind == "hulk" {

		mast(m, L*0.5, H, mh*0.62, 0.016, h.wood)
		squareSail(m, L*0.5+0.02, H+mh*0.25, H+mh*0.58, 0.17, cloth, pc, 0, h.wood)
		if big {
			mast(m, -L*0.62, H+0.12, mh*0.5, 0.013, h.wood)
			lateenSail(m, -L*0.62, H+0.12, mh*0.5, 0.3, cloth, pc, h.wood)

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

func shipLongship(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, cloth RGB) {
	h.bowUp, h.sternUp = 0.16, 0.13
	h.full, h.strakes, h.bottom = 2.0, 4, 0.6
	if kind == "transport" || kind == "cog" {

		h.W *= 1.2
		h.H *= 1.15
		h.bowUp, h.sternUp = 0.1, 0.09
	}
	h.draw(m)
	L, H := h.L, h.H
	m.Begin(1)
	m.SetMat(MatPlank)

	bz, sz := h.sheer(1), h.sheer(-1)
	if kind != "transport" && kind != "cog" && kind != "fishing" && st.Civ != "Vikings" && st.Civ != "" {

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
	if kind == "galley" || kind == "longboat" || kind == "fire" || kind == "dromon" {
		shieldRow(m, h, 6+tier*2, pc, hexc(0xe8dcc0), 0.035)
		oars(m, h, 5+tier, -L*0.6, L*0.55, anim, h.wood)
	}
}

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

func shipGalleyMed(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, cloth RGB, big, ottoman bool) {
	galley := kind == "galley" || kind == "fire" || kind == "dromon"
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

	m.SetMat(MatCloth)
	aw := ternRGB(ottoman, hexc(0xa02020), pc.Mix(cloth, 0.3))
	sz := h.sheer(-0.75)
	m.Face(aw, v3(-L*0.95, -h.W*0.8, sz+0.11), v3(-L*0.55, -h.W*0.8, sz+0.11), v3(-L*0.55, 0, sz+0.16), v3(-L*0.95, 0, sz+0.16))
	m.Face(aw, v3(-L*0.95, h.W*0.8, sz+0.11), v3(-L*0.55, h.W*0.8, sz+0.11), v3(-L*0.55, 0, sz+0.16), v3(-L*0.95, 0, sz+0.16))
	m.SetMat(MatFlat)
	for _, x := range []float64{-L * 0.93, -L * 0.57} {
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(x, s*h.W*0.78, sz), v3(x, s*h.W*0.78, sz+0.11), 0.005, 0.005, 3, gold)
		}
	}

	nl := ternI(ottoman, 3, 1)
	for i := 0; i < nl; i++ {
		y := (float64(i) - float64(nl-1)/2) * 0.06
		m.Rod(v3(-L*0.98, y, h.sheer(-1)), v3(-L*0.98, y, h.sheer(-1)+0.1), 0.005, 0.005, 3, gold)
		m.Glow(hexc(0xffd070), v3(-L*0.98-0.015, y, h.sheer(-1)+0.1), v3(-L*0.98+0.015, y, h.sheer(-1)+0.1), v3(-L*0.98, y, h.sheer(-1)+0.14))
	}

	mh := 0.72
	nm := 1
	if big || kind == "dromon" || kind == "transport" || kind == "cog" {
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
	if kind == "dromon" || (kind == "fire" && st.Civ == "Byzantines") {

		m.Begin(1)
		m.SetMat(MatMetal)
		m.Rod(v3(L*0.8, 0, H+0.04), v3(L*1.0, 0, H+0.07), 0.02, 0.015, 6, hexc(0xb08040))
		m.Sphere(L*1.0, 0, H+0.07, 0.022, 6, gold)
		castleBox(m, -L*0.1, L*0.12, h.W*0.55, H-0.02, H+0.16, h.wood, pc, true)
	}
	if big {
		castleBox(m, L*0.55, L*0.85, h.W*0.6, H-0.02, H+0.1, h.wood, pc, true)
	}

	m.Begin(1)
	m.SetMat(MatFlat)
	fz := H + mh + 0.03
	m.Rod(v3(L*0.18+0.05, 0, H+mh), v3(L*0.18+0.05, 0, fz+0.04), 0.004, 0.004, 3, gold)
	m.Face(ternRGB(ottoman, hexc(0xb02020), pc), v3(L*0.23, 0, fz+0.04), v3(L*0.23-0.18, 0.01, fz+0.02), v3(L*0.23, 0, fz-0.03))
	if ottoman {
		m.Face(hexc(0xf0f0e8), v3(L*0.23-0.06, 0.012, fz+0.015), v3(L*0.23-0.09, 0.012, fz+0.02), v3(L*0.23-0.08, 0.012, fz-0.005))
	}
}

func shipIberian(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, cloth RGB, big bool) {
	h.bowUp, h.sternUp = 0.05, 0.06
	h.sternW, h.full, h.strakes = 0.3, 2.8, 4
	h.draw(m)
	L, H := h.L, h.H
	cross := hexc(0xb02020)
	if kind == "fishing" {
		mast(m, 0, H-0.03, 0.42, 0.014, h.wood)
		lateenSail(m, 0, H, 0.42, 0.34, cloth, pc, h.wood)
		return
	}
	castleBox(m, -L*0.98, -L*0.6, h.W*0.82, H-0.02, H+0.11, h.wood, pc, false)
	if big {

		castleBox(m, L*0.6, L*0.95, h.W*0.55, H, H+0.1, h.wood, pc, false)
		mast(m, 0, H-0.03, 0.78, 0.022, h.wood)
		squareSail(m, 0.03, H+0.25, H+0.72, 0.27, cloth, cross, 1, h.wood)
		mast(m, L*0.5, H, 0.5, 0.016, h.wood)
		squareSail(m, L*0.5+0.02, H+0.2, H+0.46, 0.18, cloth, cross, 0, h.wood)
		mast(m, -L*0.6, H+0.11, 0.45, 0.013, h.wood)
		lateenSail(m, -L*0.6, H+0.11, 0.45, 0.3, cloth, cross, h.wood)
		return
	}

	xs := []float64{L * 0.3, -L * 0.15, -L * 0.55}
	n := 2 + boolInt(tier >= 1 || kind == "caravel")
	for i := 0; i < n; i++ {
		hh := 0.7 - 0.15*float64(i)
		mast(m, xs[i], H-0.03, hh, 0.017, h.wood)
		lateenSail(m, xs[i], H, hh, 0.42-0.06*float64(i), cloth, cross, h.wood)
	}
}

func shipDhow(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, cloth RGB, big bool) {
	h.bowUp, h.sternUp = 0.07, 0.1
	h.sternW, h.full, h.strakes = 0.3, 2.4, 3
	h.band = h.wood.Scale(0.75)
	h.draw(m)
	L, H := h.L, h.H
	m.Begin(1)
	m.SetMat(MatPlank)
	m.Rod(v3(L*0.9, 0, h.sheer(1)-0.03), v3(L*1.18, 0, h.sheer(1)+0.08), 0.022, 0.012, 5, h.wood)

	m.SetMat(MatFlat)
	for i := 0; i < 7; i++ {
		t := -0.8 + float64(i)*0.27
		for _, s := range []float64{-1, 1} {
			p := h.pt(t, s, 0.5).Add(v3(0, s*0.004, 0))
			m.Face(hexc(0xd8c8a0), p.Add(v3(-0.004, 0, -0.03)), p.Add(v3(0.004, 0, -0.03)), p.Add(v3(0.004, 0, 0.03)), p.Add(v3(-0.004, 0, 0.03)))
		}
	}
	if kind != "fishing" {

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

func shipJunk(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, big bool) {
	h.bowUp, h.sternUp = 0.05, 0.12
	h.bowW, h.sternW, h.full, h.bottom, h.strakes = 0.45, 0.6, 3.2, 0.35, 3
	lac := hexc(0x2a2018)
	h.band = lac.Mix(pc, 0.25)
	if kind == "dragon" {

		h.W *= 0.75
		h.bowW, h.sternW, h.full = 0, 0, 2.2
		h.bowUp, h.sternUp = 0.08, 0.1
		h.band = hexc(0xb83a2a)
	}
	h.draw(m)
	L, H := h.L, h.H
	sailC := sailCloth(st, hexc(0xa8643a))
	if st.Civ == "Vietnamese" || st.Civ == "Wu" {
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
	if kind != "fishing" {
		junkStern(m, h, pc, hexc(0x9a2a1a))
	}
	if kind == "fishing" {
		mast(m, 0.04, H-0.03, 0.42, 0.014, h.wood)
		junkSail(m, 0.06, H+0.06, H+0.4, 0.3, sailC, h.wood)
		return
	}

	m.Begin(1)
	m.SetMat(MatPlank)
	hz := h.sheer(-0.75)
	m.Box(-L*0.95, -h.W*0.7, hz-0.03, -L*0.55, h.W*0.7, hz+0.08, hexc(0x8a3a24), h.wood)
	m.SetMat(MatTile)
	m.CurvedHip(-L*0.98, -h.W*0.8, -L*0.52, h.W*0.8, hz+0.08, 0.06, 0.02, hexc(0x3a3a3a))

	m.SetMat(MatPlank)
	m.Box(-L*1.04, -0.012, -0.02, -L*0.98, 0.012, hz, h.wood.Scale(0.8), h.wood)
	if kind == "louchuan" {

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

	nm := 1
	if big || kind == "transport" || kind == "cog" || tier >= 1 {
		nm = 2
	}
	if big && tier >= 2 || kind == "cannon" {
		nm = 3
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
	if kind == "galley" || kind == "fire" {
		oars(m, h, 4+tier, -L*0.35, L*0.5, anim, h.wood)
	}
}

func shipJapan(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, big bool) {
	h.bowUp, h.sternUp = 0.07, 0.04
	h.bowW, h.sternW, h.full, h.bottom, h.strakes = 0, 0.5, 3.4, 0.3, 3
	h.wood = hexc(0x6a4a30)
	h.band = hexc(0x2a2420)
	h.draw(m)
	L, H := h.L, h.H
	wood := h.wood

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

	ab := big || kind == "cannon"
	m.Begin(1)
	m.SetMat(MatPlank)
	x0, x1 := -L*0.8, L*0.62
	w := h.W * 0.95
	top := H + 0.12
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

var dragonHeadOld = os.Getenv("CW_DRAGONHEAD_OLD") != ""

func dragonHead(m *Mesh, base V3, s, neck float64, col, gold RGB) {
	if !dragonHeadOld {
		dragonHeadV2(m, base, s, neck, col, gold) // lofted head with jaw, teeth, antlers and whiskers: m754_dragon_head_v2.go
		return
	}
	m.Begin(1)
	old := m.SetMat(MatPlank)
	neckTop := base.Add(v3(0.1*s*neck, 0, 0.1*s*neck))
	m.Rod(base, neckTop, 0.035*s, 0.028*s, 6, col)
	head := neckTop.Add(v3(0.03*s, 0, 0.01*s))
	m.Ellipsoid(head.Add(v3(-0.03*s, 0, 0)), head.Add(v3(0.08*s, 0, -0.005*s)), 0.03*s, 6, col)
	m.SetMat(MatFlat)

	jaw := head.Add(v3(0.07*s, 0, -0.012*s))
	m.Face(hexc(0xb02a1a), jaw.Add(v3(0, -0.018*s, 0)), jaw.Add(v3(0, 0.018*s, 0)), jaw.Add(v3(0.05*s, 0, -0.02*s)))
	m.Face(col.Scale(0.85), jaw.Add(v3(0, -0.02*s, -0.012*s)), jaw.Add(v3(0, 0.02*s, -0.012*s)), jaw.Add(v3(0.045*s, 0, -0.03*s)))

	for _, sd := range []float64{-1, 1} {
		m.Rod(head.Add(v3(-0.01*s, sd*0.015*s, 0.02*s)), head.Add(v3(-0.06*s, sd*0.03*s, 0.06*s)), 0.006*s, 0.002*s, 3, gold)
		m.Sphere(head.X+0.035*s, sd*0.024*s, head.Z+0.012*s, 0.008*s, 4, gold)
		m.Rod(jaw.Add(v3(0, sd*0.015*s, -0.01*s)), jaw.Add(v3(-0.02*s, sd*0.05*s, -0.04*s)), 0.003*s, 0.001*s, 3, gold)
	}
	m.SetMat(old)
}

func shipSEAsia(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, big bool) {
	gold := hexc(0xd0a840)
	if kind == "transport" || kind == "cog" {

		shipJunk(m, h, kind, st, pc, anim, tier, big)
		return
	}
	h.W *= 0.8
	h.bowUp, h.sternUp = 0.22, 0.18
	h.full, h.bottom, h.strakes = 2, 0.55, 3
	h.band = hexc(0x8a2a1a).Mix(gold, 0.3)
	h.draw(m)
	L, H := h.L, h.H

	bz := h.sheer(1)
	m.Begin(1)
	m.SetMat(MatFlat)
	nk := v3(L+0.01, 0, bz)
	m.Rod(nk, nk.Add(v3(0.06, 0, 0.12)), 0.022, 0.016, 5, gold)
	for k := -2; k <= 2; k++ {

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

	m.Begin(1)
	m.SetMat(MatPlank)
	m.Box(-L*0.95, -h.W*0.7, H-0.02, -L*0.55, h.W*0.7, H+0.1, h.wood.Scale(0.9), h.wood)
	m.SetMat(MatThatch)
	m.GableX(-L*0.98, -h.W*0.78, -L*0.52, h.W*0.78, H+0.1, 0.07, 0.02, hexc(0x8a7040), h.wood)
	for i, x := range []float64{L * 0.45, L * 0.05, -L * 0.4} {
		hh := []float64{0.55, 0.75, 0.55}[i]
		mast(m, x, H-0.03, hh, 0.017, h.wood)
		tanjaSail(m, x+0.02, H+0.08, H+hh*0.95, 0.24, sail, h.wood)
	}
	m.Begin(1)
	m.SetMat(MatFlat)
	m.Face(pc, v3(L*0.05, 0, H+0.78), v3(L*0.05-0.16, 0.01, H+0.76), v3(L*0.05, 0, H+0.71))
}

func shipIndia(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, big bool) {
	h.bowUp, h.sternUp = 0.14, 0.1
	h.full, h.bottom, h.strakes = 2.4, 0.5, 3
	h.band = hexc(0x2a6a6a).Mix(pc, 0.3)
	h.draw(m)
	L, H := h.L, h.H
	gold := hexc(0xd0a840)
	cloth := hexc(0xf0e0c0)
	bz := h.sheer(1)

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

	m.Rod(v3(L, 0, h.sheer(1)-0.02), v3(L+0.05, 0, h.sheer(1)+0.03), 0.02, 0.01, 4, h.wood)
	m.Rod(v3(-L, 0, h.sheer(-1)-0.02), v3(-L-0.05, 0, h.sheer(-1)+0.03), 0.02, 0.01, 4, h.wood)
	if kind == "fishing" {
		paddles(m, h, 2, anim, h.wood, st.Skin)
		return
	}
	if big || kind == "transport" || kind == "cog" || tier >= 1 {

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

		m.Begin(1)
		m.SetMat(MatFlat)
		m.Rod(v3(-L*0.8, 0, H), v3(-L*0.8, 0, H+0.26), 0.004, 0.004, 3, h.wood)
		for k := 0; k < 4; k++ {
			m.Face(ternRGB(k%2 == 0, hexc(0x2a9a6a), pc), v3(-L*0.8, 0, H+0.26-float64(k)*0.035), v3(-L*0.8-0.08, 0.01, H+0.28-float64(k)*0.035), v3(-L*0.8, 0, H+0.23-float64(k)*0.035))
		}
	}
	paddles(m, h, 8+tier*2, anim, h.wood, st.Skin)
}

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
	if kind != "fishing" {
		m.SetMat(MatThatch)
		m.Box(-L*0.55, -W*0.45, H+0.015, -L*0.1, W*0.45, H+0.1, hexc(0xb8a060), hexc(0xb8a060))
		m.GableX(-L*0.6, -W*0.55, -L*0.05, W*0.55, H+0.1, 0.07, 0.02, hexc(0xc8b070), hexc(0xb8a060))
	}

	mh := ternF(kind == "fishing", 0.4, 0.62)
	m.Begin(1)
	m.SetMat(MatLog)
	for _, s := range []float64{-1, 1} {
		m.Rod(v3(L*0.15, s*W*0.6, H), v3(L*0.15, 0, H+mh), 0.012, 0.01, 4, hexc(0x8a6a3a))
	}
	squareSail(m, L*0.15+0.02, H+mh*0.3, H+mh*0.92, ternF(kind == "fishing", 0.13, 0.24), hexc(0xf0e8d0), pc, 0, hexc(0x8a6a3a))
	if kind != "fishing" {

		m.Begin(1)
		m.SetMat(MatFlat)
		shipFlag(m, -L*0.7, 0, H, 0.22, pc)
	}
	_ = big
}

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

		m.Begin(1)
		m.SetMat(MatThatch)
		x0, x1 := -L*0.45, L*0.25
		n := 6
		for i := 0; i < n; i++ {
			a0, a1 := math.Pi*float64(i)/float64(n), math.Pi*float64(i+1)/float64(n)
			w := h.W * 0.85
			r := 0.12
			p := func(x, a float64) V3 { return v3(x, -math.Cos(a)*w, H-0.02+math.Sin(a)*r) }
			m.Face(hexc(0xb89a5a), p(x0, a0), p(x1, a0), p(x1, a1), p(x0, a1))
		}
		if big || tier >= 1 || kind == "transport" || kind == "cog" {
			mast(m, L*0.45, H-0.03, 0.5, 0.014, h.wood)
			squareSail(m, L*0.45+0.02, H+0.15, H+0.48, 0.17, hexc(0xe8dcc0), pc, 0, h.wood)
		}
	}

	m.Begin(1)
	m.SetMat(MatFlat)
	m.Sphere(-L*0.75, 0, h.deckZ(-0.75)+0.06, 0.022, 5, st.Skin)
	qs := anim * 0.05
	m.Rod(v3(-L*0.75, 0.02, h.deckZ(-0.75)+0.1), v3(-L*0.9+qs, 0.1, -0.05), 0.004, 0.004, 3, h.wood)
	if kind == "galley" || kind == "fire" || kind == "cannon" {
		paddles(m, h, 6+tier*2, anim, h.wood, st.Skin)
		m.Begin(1)
		m.SetMat(MatFlat)
		shipFlag(m, L*0.7, 0, H, 0.22, pc)
	}
}

func shipFlag(m *Mesh, x, y, z0, h float64, pc RGB) {
	old := m.SetMat(MatFlat)
	m.Rod(v3(x, y, z0), v3(x, y, z0+h), 0.005, 0.004, 3, hexc(0x4a3520))
	m.Face(pc, v3(x, y, z0+h), v3(x-0.12, y+0.005, z0+h-0.015), v3(x-0.12, y+0.005, z0+h-0.07), v3(x, y, z0+h-0.06))
	m.SetMat(old)
}
