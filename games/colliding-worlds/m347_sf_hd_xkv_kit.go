package main

const (
	xzgKSwarm = iota
	xzgKPrimal
	xzgKMecha
	xzgKInfest
	xzgKNox
	xzgKTorr
	xzgKHunt
	xzgKAsc
	xzgKAbat
)

type xzgPal struct {
	Flesh, Chitin, Shell, Bone, Belly, Eye, Mem, Acid RGB
	FM, CM                                            Mat
	Mecha                                             bool
}

func xzgPalK(c *SFCtx, k int) xzgPal {
	p := xzgPal{Flesh: hscZFlesh, Chitin: hscZChitin, Shell: hscZShell, Bone: hscZBone, Belly: hscZBelly, Eye: hscZEye, Mem: hscZMem, Acid: hscZAcid, FM: MatSkin, CM: MatPaint}
	tm := 0.32
	switch k {
	case xzgKPrimal:
		p.Flesh, p.Chitin, p.Shell, p.Belly = hexc(0x7a4636), hexc(0x2c3634), hexc(0x3c625a), hexc(0xa87a5e)
		p.Bone, p.Eye, p.Mem, p.Acid = hexc(0xe6d6ac), hexc(0xff6a1c), hexc(0x9a3a28), hexc(0xffa030)
		tm = 0.28
	case xzgKMecha:
		p.Flesh, p.Chitin, p.Shell, p.Belly = hexc(0x4e5a66), hexc(0x2a323c), hexc(0xc4ccd4), hexc(0x7a8794)
		p.Bone, p.Eye, p.Mem, p.Acid = hexc(0xdce4ec), hexc(0x50e0ff), hexc(0x3a7aa0), hexc(0x50d0ff)
		p.FM, p.CM, p.Mecha = MatMetal, MatPaint, true
		tm = 0.3
	case xzgKInfest:
		p.Flesh, p.Chitin, p.Shell, p.Belly = hexc(0x6a6438), hexc(0x34322a), hexc(0x6a5a44), hexc(0x9a8c5a)
		p.Bone, p.Eye, p.Mem, p.Acid = hexc(0xd4c8a0), hexc(0xb8ff48), hexc(0x7a6a30), hexc(0x9cff40)
	case xzgKNox:
		p.Flesh, p.Shell, p.Belly = hexc(0x4e5a2c), hexc(0x4a5c30), hexc(0x7a8a48)
		p.Eye, p.Mem, p.Acid = hexc(0xd0ff40), hexc(0x6a8a28), hexc(0xb8ff30)
	case xzgKTorr:
		p.Flesh, p.Chitin, p.Shell, p.Belly = hexc(0x6a2a2c), hexc(0x2e1618), hexc(0x7a3424), hexc(0x9a5a50)
		p.Bone, p.Eye, p.Mem = hexc(0xeadab0), hexc(0xffb030), hexc(0xa02a28)
		tm = 0.25
	case xzgKHunt:
		p.Flesh, p.Chitin, p.Shell, p.Belly = hexc(0x6e2c3c), hexc(0x341824), hexc(0x6e3828), hexc(0x9a5a62)
		p.Eye, p.Mem = hexc(0xffd040), hexc(0xb02a3a)
	case xzgKAsc:
		p.Flesh, p.Chitin, p.Shell, p.Belly = hexc(0xf0e0c0), hexc(0xd8b868), hexc(0xe8c878), hexc(0xfff2d8)
		p.Bone, p.Eye, p.Mem, p.Acid = hexc(0xfff4d8), hexc(0xffffff), hexc(0xffd878), hexc(0xffe8a0)
		tm = 0.15
	case xzgKAbat:
		p.Flesh, p.Chitin, p.Shell, p.Belly = hexc(0x5a3a5a), hexc(0x24303a), hexc(0x3a5a6a), hexc(0x8a6a80)
		p.Eye, p.Acid = hexc(0xffa020), hexc(0xffb040)
	}

	if p.Mecha {
		p.Shell = p.Shell.Mix(c.PC, tm)
	} else {
		p.Shell = p.Shell.Mix(c.PC, tm*0.15)
		p.Flesh = p.Flesh.Mix(c.PC, tm*0.75)
		p.Mem = p.Mem.Mix(c.PC, tm*0.85)
		p.Belly = p.Belly.Mix(c.PC, tm*0.4)
	}
	return p
}
