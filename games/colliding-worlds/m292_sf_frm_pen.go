package main

import (
	"math"
	"os"
)

const (
	zuziLenFisher    = 1.44
	zuziLenTransport = 2.07
	zuziLenNaval     = 4.89
)

func zuziNavalLen(f *SFFaction, u *SFUnit) float64 {
	m := NewMesh()
	m.Unit = true
	p := f.Pal
	c := &SFCtx{U: u, F: f, PC: playerColors[0], Main: p.Main, Sec: p.Sec, Acc: p.Acc, Metal: p.Metal, Glow: p.Glow, Dark: p.Dark}
	publicUnitModel(m, c)
	lo, hi := meshBounds(m)
	return math.Max(hi.X-lo.X, hi.Y-lo.Y) * sfH
}

func zuziNavalSize(f *SFFaction, u *SFUnit) {
	if os.Getenv("ZUZI_PUTIVU") != "" {
		return
	}
	target, mul := 0.0, 1.0
	switch u.Role {
	case RFisher:
		target, mul = zuziLenFisher, 1.0/3
	case RTransport:
		target, mul = zuziLenTransport, 1.0/3
	case RNaval:
		target, mul = zuziLenNaval, g8NavalMul
	default:
		return
	}
	if l := zuziNavalLen(f, u); l > 0 {
		u.Size = math.Round(target/l/mul*1000) / 1000
	}
}
