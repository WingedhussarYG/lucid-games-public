package main

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

func g8BldDetectR(e *Ent) float64 {
	if e.BK == BTower || e.St == nil {
		return 7
	}
	r := e.St.Rng
	if r < 1 {
		r = e.St.LOS
	}
	return math.Max(7, math.Min(12, r))
}

func g8DetectInfo(dst *ebiten.Image, u *UI, e *Ent, x, y float64) float64 {
	r := abDetectR(e)
	if r <= 0 {
		return y
	}
	u.text(dst, fmt.Sprintf("탐지: 은폐·땅속 은신 유닛 (반경 %.0f칸)", r), x, y, 13, colGold, alignLeft)
	return y + 20*u.Sc
}
