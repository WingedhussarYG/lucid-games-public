package main

const qsCOrigin = ""

const (
	qsFO = iota
	qsRes
	qsNR
	qsIR
)

type qsCLook struct {
	St                                    int
	Hull, Hull2, Trim, Dark, Stripe, Glow RGB
}

var qsCLooks = [4]qsCLook{
	{St: qsFO, Hull: hexc(0x1e1f22), Hull2: hexc(0xe6e8ea), Trim: hexc(0x4a4d52), Dark: hexc(0x0e0e10), Stripe: hexc(0xd0021b), Glow: hexc(0xff3a30)},
	{St: qsRes, Hull: hexc(0xcbc6b8), Hull2: hexc(0x6a6e4a), Trim: hexc(0xd9782a), Dark: hexc(0x3a3a30), Stripe: hexc(0xd9782a), Glow: hexc(0xffa040)},
	{St: qsNR, Hull: hexc(0xe2e5e8), Hull2: hexc(0xb4bcc6), Trim: hexc(0x2f5fa8), Dark: hexc(0x2a3038), Stripe: hexc(0xe07a28), Glow: hexc(0x70c8ff)},
	{St: qsIR, Hull: hexc(0x4c4f52), Hull2: hexc(0x5a5e3c), Trim: hexc(0x223452), Dark: hexc(0x1c1e20), Stripe: hexc(0xe8e8e4), Glow: hexc(0x60ff70)},
}

func qsCNavy(f *SFFaction, p string, L qsCLook, look string) {
	type nv struct {
		k, n string
		r    Role
		age  int
		line string
		h    float64
		pow  float64
		aa   int
		desc string
	}

	list := []nv{
		{"frigate", "항목", RNavalLight, 1, "frig", 2.8, 1, 0, ""},
		{"frigate_med", "항목", RNavalLight, 2, "frig", 2.9, 1.3, 0, ""},
		{"frigate_adv", "항목", RNavalLight, 3, "frig", 3.0, 1.6, 0, ""},
		{"destroyer_ship", "항목", RNaval, 2, "dship", 3.2, 1, 0, ""},
		{"destroyer_ship_heavy", "항목", RNaval, 3, "dship", 3.3, 1.3, 0, ""},
		{"cruiser", "항목", RNavalHeavy, 3, "cruiser", 4.0, 1, 0, ""},
		{"cruiser_heavy", "항목", RNavalHeavy, 3, "cruiser", 4.2, 1.3, 0, ""},
		{"aa_destroyer", "항목", RNavalAA, 2, "ruve", 3.0, 1, 2, ""},
		{"aa_destroyer_heavy", "항목", RNavalAA, 3, "ruve", 3.1, 1.3, 2, ""},
	}
	for _, n := range list {
		f.U(SFUnit{Key: p + "_" + n.k, Name: n.n, Role: n.r, Bld: BDock, Age: n.age, Line: p + "_" + n.line, H: n.h, Pow: n.pow, AA: n.aa, Src: "mod", Desc: n.desc + " (" + look + ")"})
	}
	f.U(SFUnit{Key: p + "_transport_ship", Name: "항목", Role: RTransport, Bld: BDock, Age: 1, H: 3.0, Src: "mod",
		Desc: ""})
}
