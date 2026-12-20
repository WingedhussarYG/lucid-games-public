package main

import "math"

func fightingBenches(m *Mesh, h *hull, pc RGB, tier int) {
	m.Begin(1)
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	for _, t := range []float64{-.57, -.4, -.23, -.06, .19, .36, .53} {
		z, x, w := h.deckZ(t), h.L*t, h.half(t)*.87
		m.Box(x-.016, -w, z-.005, x+.016, w, z+.031, h.wood, h.wood.Scale(1.37))
	}
	if tier == 0 {
		return
	}
	L, W, H := h.L, h.W, h.H
	m.Box(L*.52, -W*.49, H-.028, L*.77, W*.49, h.sheer(.79)+.012, h.wood, h.wood.Scale(1.32))
	for _, sd := range []float64{-1, 1} {
		// Hoardings follow the sheer. Slots separate the firing stations.
		for i := 0; i < 6; i++ {
			t := -.66 + .215*float64(i)
			p := h.pt(t, sd, .04)
			q := h.pt(t+.209, sd, .04)
			rise := v3(0, 0, .087+.023*float64(tier-1))
			m.Face(h.wood.Scale(.86), p, q, q.Add(rise), p.Add(rise))
			m.Rod(p.Add(rise), q.Add(rise), .009, .009, 4, pc)
			m.Rod(p, p.Add(rise), .009, .009, 4, h.wood.Scale(1.35))
			if tier > 1 {
				center := lerp3(p, q, .5).Add(v3(0, sd*.009, .065))
				m.Face(hexc(0xf2e3c9), center.Add(v3(-.036, 0, -.025)), center.Add(v3(.036, 0, -.025)), center.Add(v3(.036, 0, .025)), center.Add(v3(-.036, 0, .025)))
			}
		}
	}
}

func longshipDetails(m *Mesh, h *hull, pc RGB, tier int) {
	m.Begin(1)
	m.SetMat(MatPlank)
	ivory, gold := hexc(0xe9d8b0), hexc(0xd1a24d)
	for _, sd := range []float64{-1, 1} {
		end := v3(sd*(h.L+.05), 0, h.sheer(sd)+ternF(sd > 0, .154, .106))
		// The stern curves inward above the last strake.
		bend := end.Add(v3(-sd*.025, 0, .065+.031*float64(tier)))
		m.Rod(end, bend, .017, .013, 5, h.wood)
		m.Rod(bend, bend.Add(v3(-sd*.062, 0, .013)), .014, .006, 5, gold)
		n := 9 + tier*3
		for i := 0; i < n; i++ {
			t := -.67 + 1.34*float64(i)/float64(n-1)
			p := h.pt(t, sd, .048).Add(v3(0, sd*(.007+.008*float64(i%2)), 0))
			axis := v3(0, sd, 0)
			m.LatheAxis(p, axis, .011, [][2]float64{{0, .049}, {1, .049}}, 9, ternRGB(tier > 0, gold, h.wood.Scale(.65)), true)
			m.LatheAxis(p.Add(axis.Mul(.011)), axis, .009, [][2]float64{{0, .041}, {1, .039}}, 9, ternRGB(i%2 == 0, pc, ivory), true)
			m.Rod(p.Add(axis.Mul(.02)), p.Add(axis.Mul(.028)), .014, .009, 5, h.wood.Scale(.6))
		}
	}
}

func siamRiverDeck(m *Mesh, h *hull, pc RGB, anim float64, tier int, kind string) {
	m.Begin(1)
	m.SetMat(MatPlank)
	L, W, H := h.L, h.W, h.H
	oars(m, h, 8+tier*2, -L*.62, L*.58, anim, h.wood)
	fightingBenches(m, h, pc, 0)
	shipFlag(m, -L*.72, 0, h.deckZ(-.72), .31, pc)
	m.SetMat(MatCloth)
	m.Hip(-.45, -W*.84, -.17, W*.84, H+.124, .063, .012, .35, hexc(0xb54424))
	for _, s := range []float64{-1, 1} {
		for _, x := range []float64{-.43, -.19} {
			m.Rod(v3(x, W*s*.71, H-.022), v3(x, W*s*.71, H+.125), .008, .007, 4, hexc(0xe4b658))
		}
	}
	if kind == "fire" {
		oilDeck(m, h, tier)
		return
	}
	if tier > 0 || kind == "cannon" {
		m.SetMat(MatPlank)
		m.Box(L*.41, -.063, H-.02, L*.66, .063, H+.086, h.wood, h.wood.Scale(.73))
		m.SetMat(MatMetal)
		m.Rod(v3(L*.37, 0, H+.112), v3(L*.91, 0, H+.174), .034, .024, 7, hexc(0x493821))
		m.Rod(v3(L*.86, 0, H+.169), v3(L*.92, 0, H+.176), .029, .029, 7, hexc(0xa68642))
	}
}

// No fuses or powder casks. Oil is in earthen jars behind bound brushwood.
func oilDeck(m *Mesh, h *hull, tier int) {
	m.Begin(1)
	x0, x1, z := h.L*.24, h.L*.73, h.H-.005
	for _, sd := range []float64{-1, 1} {
		y := sd * h.W * .4
		deckJar(m, -h.L*.08, y, z-.025, hexc(0x9e4f2d))
		if tier > 0 {
			deckJar(m, .16*h.L, y, z-.018, hexc(0xc78753))
		}
	}
	m.SetMat(MatLog)
	for i := -2; i <= 2; i++ {
		y := float64(i) * .03
		for j := 0; j <= min(tier, 2); j++ {
			b := z + .035*float64(j)
			m.Rod(v3(x0, y, b), v3(x1+.014*float64(i%2), y, b+.024), .018, .013, 4, ternRGB(i%2 == 0, hexc(0xba8643), hexc(0x75502b)))
		}
	}
	for _, t := range []float64{.36, .62} {
		x := h.L * t
		m.Rod(v3(x, -.086, z+.028+.035*float64(tier)), v3(x, .086, z+.028+.035*float64(tier)), .009, .009, 4, hexc(0x462c19))
	}
}

func junkMissionDeck(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, id, tier int, atk float64) {
	L, W, H := h.L, h.W, h.H
	switch id {
	case 95108:
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Box(-L*.54, -W*.72, H-.025, -L*.24, W*.72, H+.086, h.wood, hexc(0xb7794a))
		for _, s := range []float64{-1, 1} {
			shipFlag(m, -L*.42, W*s*.68, H+.08, ternF(s > 0, .51, .387), ternRGB(s > 0, pc, hexc(0xd79939)))
		}
		bronzeDrum(m, -L*.36, 0, H+.087, .066, .098, hexc(0xbe6531))
	case 9238, 9239:
		deckStoneEngine(m, h, id == 9239, atk)
	case 9240, 9241, 529:
		if id == 529 && st.Civ != "dongwu" {
			return
		}
		oilDeck(m, h, ternI(id == 9241, 1, 0))
		if id == 9241 {
			fightingBenches(m, h, pc, 1)
			m.SetMat(MatFur)
			m.GableX(L*.27, -.102, L*.68, .102, H+.122, .053, .007, hexc(0x714535), h.wood)
			for _, sd := range []float64{-1, 1} {
				for _, x := range []float64{L * .28, L * .67} {
					m.Rod(v3(x, sd*.09, H-.025), v3(x, sd*.09, H+.124), .009, .008, 4, h.wood)
				}
			}
		}
	}
	if st.Civ == "ulus" && (kind == "galley" || kind == "fire") {
		// Seagoing outfitting for the Yuan fleet.
		shieldRow(m, h, 5+tier, pc, hexc(0xebe1be), .042)
		for _, sd := range []float64{-1, 1} {
			obangFlag(m, -L*.46, sd*W*.76, H, .375, .079, pc, h.wood)
		}
	}
}

func deckStoneEngine(m *Mesh, h *hull, heavy bool, attack float64) {
	m.Begin(1)
	m.SetMat(MatPlank)
	x, z, w := h.L*.46, h.deckZ(.5), h.W*.44
	dark := h.wood.Scale(.65)
	m.Box(x-.138, -w, z-.014, x+.134, w, z+.051, dark, h.wood)
	pivot := v3(x, 0, z+ternF(heavy, .207, .173))
	for _, sd := range []float64{-1, 1} {
		for _, e := range []float64{-1, 1} {
			m.Rod(v3(x+.109*e, sd*w*.82, z+.042), pivot.Add(v3(0, sd*w*.82, 0)), .016, .013, 4, h.wood)
		}
	}
	m.Rod(pivot.Add(v3(0, -w, 0)), pivot.Add(v3(0, w, 0)), .022, .022, 6, dark)
	angle := .44 + 1.47*attack
	lever := v3(-math.Cos(angle), 0, math.Sin(angle))
	tip := pivot.Add(lever.Mul(ternF(heavy, .22, .17)))
	m.Rod(pivot.Sub(lever.Mul(.097)), tip, .017, .012, 5, h.wood)
	m.SetMat(MatCloth)
	m.Lathe(tip.X, 0, tip.Z-.012, .032, [][2]float64{{0, .013}, {1, .044}}, 7, dark, true)
	m.SetMat(MatRock)
	stone := hexc(0x8b8884)
	if attack < .8 {
		m.Sphere(tip.X, 0, tip.Z+.033, .034, 6, stone)
	}
	for _, s := range []float64{-1, 1} {
		y := s * (w + .042)
		for i := 0; i < 2+boolInt(heavy); i++ {
			m.Sphere(x-.081+.069*float64(i), y, z+.029, .033, 6, stone)
		}
	}
}

func agrippaDeck(m *Mesh, h *hull, pc RGB) {
	L, W, H := h.L, h.W, h.H
	m.Begin(1)
	m.SetMat(MatCloth)
	m.Hip(-L*.82, -W*.82, -L*.29, W*.82, H+.186, .065, .013, .57, hexc(0x962e24).Mix(pc, .26))
	m.SetMat(MatPlank)
	for _, s := range []float64{-1, 1} {
		y := W * .686 * s
		for _, t := range []float64{-.765, -.348} {
			m.Rod(v3(t*L, y, h.deckZ(t)), v3(t*L, y, H+.19), .009, .008, 4, h.wood)
		}
		m.Rod(v3(-L*.76, y, H+.096), v3(-L*.345, y, H+.096), .013, .013, 5, hexc(0xd49e4a))
	}
	shipFlag(m, -L*.33, 0, H+.18, .275, pc)
	shieldRow(m, h, 6, pc, hexc(0xd8aa4a), .044)
}

func deckBowmen(m *Mesh, h *hull, skin, pc RGB, n int, atk float64) {
	m.Begin(1)
	for i := 0; i < n; i++ {
		x := h.L * (.264 + .206*float64(i/2))
		y := h.W * ternF(i%2 == 0, .48, -.48)
		z := h.deckZ(x / h.L)
		m.SetMat(MatCloth)
		m.Rod(v3(x, y, z), v3(x, y, z+.126), .022, .017, 5, pc.Mix(hexc(0xf1e3d0), .43))
		m.SetMat(MatSkin)
		m.Sphere(x, y, z+.153, .02, 5, skin)
		m.SetMat(MatFlat)
		m.Sphere(x-.003, y, z+.168, .018, 5, hexc(0x35231c))
		bow := v3(x+.071, y, z+.106)
		nock := v3(x+.017+atk*.047, y, z+.106)
		m.Rod(v3(x, y, z+.113), bow, .009, .007, 4, skin)
		for _, s := range []float64{-1, 1} {
			tip := bow.Add(v3(-.026, 0, s*.078))
			m.Rod(bow, tip, .006, .004, 4, h.wood.Scale(.62))
			m.Rod(tip, nock, .002, .002, 3, hexc(0xd5c38b))
		}
	}
}
