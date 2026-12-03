package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func qfCityStoneRoad(dst *ebiten.Image, p colonyProjection, x, y int, f *SFFaction) {
	stone := hexc(0x958d7a).Mix(f.Pal.Main, .18)
	colonyDiamond(dst, p, float64(x), float64(y), rgba(stone.Scale(.58), 255))
	for row := 0; row < 4; row++ {
		for col := 0; col < 4; col++ {
			x0, y0 := float64(x)+float64(col)*.25+.018, float64(y)+float64(row)*.25+.018
			x1, y1 := x0+.213, y0+.213
			a, b := p.project(x0, y0, .006)
			c, d := p.project(x1, y0, .006)
			e, h := p.project(x1, y1, .006)
			i, j := p.project(x0, y1, .006)
			shade := stone.Scale(.82 + .23*fxHash(x*4+col, y*4+row, 17))
			colonyPolygon(dst, rgba(shade, 255), [2]float64{a, b}, [2]float64{c, d}, [2]float64{e, h}, [2]float64{i, j})
		}
	}
}

func qfCityScaffold(dst *ebiten.Image, x, y, hx, clock float64, glow RGB, lit bool) {
	wood := color.NRGBA{117, 86, 52, 230}
	for _, sgn := range []float64{-1, 1} {
		px := x + sgn*hx*.3
		vector.StrokeLine(dst, float32(px), float32(y), float32(px), float32(y-hx*.83), float32(math.Max(1, hx*.035)), wood, true)
	}
	for i := 1; i < 4; i++ {
		py := y - hx*float64(i)*.2
		vector.StrokeLine(dst, float32(x-hx*.33), float32(py), float32(x+hx*.33), float32(py), float32(math.Max(.8, hx*.028)), wood, true)
	}
	if !lit {
		return
	}
	a := clock * .7
	px, py := x+math.Cos(a)*hx*.3, y-hx*.5+math.Sin(a)*hx*.1
	vector.FillCircle(dst, float32(px), float32(py), float32(math.Max(1, hx*.04)), rgba(glow, 210), true)
}
