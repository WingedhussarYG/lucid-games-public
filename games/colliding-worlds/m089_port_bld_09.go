package main

import (
	"math"
)

func hwuParkedUnit(m *Mesh, fn func(m *Mesh, c *SFCtx), c *SFBCtx, p V3, dir float64) {
	sub := NewMesh()
	uc := &SFCtx{F: c.F, PC: c.PC, Main: c.Main, Sec: c.Sec, Acc: c.Acc, Metal: c.Metal, Glow: c.Glow, Dark: c.Dark}
	fn(sub, uc)
	sub.Transform(func(q V3) V3 {
		return rotZ(q.Mul(sfH), dir).Add(p)
	})
	m.Append(sub)
}

func hwuAirPad(m *Mesh, c *SFBCtx) {
	s := c.S
	ag := 1 + 0.08*float64(c.Age)
	m.Begin(0)
	hwuBPad(m, 0.06, 0.06, s-0.06, s-0.06, 0.06)
	m.Begin(1)
	hwuLandingPad(m, 2.2, 2.2, 1.55, 0.32)
	hwuBStripes(m, v3(0.7, 3.62, 0.07), v3(2.4, 0, 0), v3(0, 0.12, 0), 17)
	m.Begin(2)
	tz := 1.5 * ag
	m.Box(0.2, 0.2, 0.06, 0.7, 0.7, tz, hwuBSteel, hwuBSteel)
	hwuBFrust(m, 0.05, 0.05, 0.85, 0.85, tz, tz+0.3, -0.07, hwuBDark, hwuBRoof)
	m.SetMat(MatGlass)
	m.Glow(hwuBWin.Scale(0.7), v3(0.93, 0.0, tz+0.07), v3(0.93, 0.93, tz+0.07), v3(0.93, 0.93, tz+0.24), v3(0.93, 0.0, tz+0.24))
	m.Glow(hwuBWin.Scale(0.7), v3(0.0, 0.93, tz+0.07), v3(0.93, 0.93, tz+0.07), v3(0.93, 0.93, tz+0.24), v3(0.0, 0.93, tz+0.24))
	m.SetMat(MatMetal)
	m.Box(0.05, 0.05, tz+0.3, 0.85, 0.85, tz+0.35, hwuBRoof, hwuBRoof)
	hwuBMast(m, 0.3, 0.3, tz+0.35, 0.6)
	hwuBDish(m, v3(0.65, 0.6, tz+0.6), v3(1, 0.5, 0.8), 0.22)
	m.Face(c.PC, v3(0.722, 0.25, 0.4), v3(0.722, 0.65, 0.4), v3(0.722, 0.65, tz-0.2), v3(0.722, 0.25, tz-0.2))
	for _, y := range []float64{2.9, 3.4} {
		m.LatheAxis(v3(0.15, y, 0.3), v3(1, 0, 0), 0.75, [][2]float64{{0, 0.15}, {0.08, 0.2}, {0.92, 0.2}, {1, 0.15}}, 10, hexc(0xc8c4b4), true)
	}
	m.Box(0.2, 2.75, 0.06, 0.85, 3.55, 0.12, hwuBDark, hwuBDark)
	hwuParkedUnit(m, hwuRotorwingMesh(0), c, v3(2.2, 2.2, 0.65), 0.5)
	hwuBLight(m, s-0.15, 0.15, 1.0)
	hwuBLight(m, 0.15, s-0.15, 1.0)
}

func hwuFieldArmory(m *Mesh, c *SFBCtx) {
	ag := 1 + 0.08*float64(c.Age)
	m.Begin(0)
	hwuBPad(m, 0.08, 0.08, 2.92, 2.92, 0.08)
	m.Begin(1)
	z1 := 0.95 * ag
	hwuBBlock(m, 0.25, 0.3, 1.95, 2.7, 0.08, z1, 0.16, hwuBWall, hwuBRoof)
	hwuBDoorX(m, 1.95, 1.0, 1.6, 0.55)
	hwuBWinX(m, 1.95, 0.4, 0.85, z1-0.38, 0.08)
	hwuBWinX(m, 1.95, 1.75, 2.55, z1-0.38, 0.08)
	hwuBWinY(m, 2.7, 0.35, 1.0, z1-0.38, 0.08)
	hwuEmblem(m, v3(1.45, 2.7, 0.45*ag), 1, 0.22, hexc(0xd8d4c4), hwuBDark)
	m.Face(c.PC, v3(1.972, 0.4, 0.15), v3(1.972, 0.85, 0.15), v3(1.972, 0.85, 0.4), v3(1.972, 0.4, 0.4))
	m.Begin(2)
	m.Rod(v3(0.8, 1.0, z1), v3(0.8, 1.0, z1+0.45), 0.04, 0.035, 6, hwuBDark)
	ry := 0.5
	m.Plate(hexc(0xb8bcb8), v3(0.8+0.05, 1.0-ry, z1+0.4), v3(0.8+0.05, 1.0+ry, z1+0.4), v3(0.8-0.15, 1.0+ry, z1+0.85), v3(0.8-0.15, 1.0-ry, z1+0.85))
	m.Plate(hwuBDark, v3(0.8+0.04, 1.0-ry*0.9, z1+0.42), v3(0.8+0.04, 1.0+ry*0.9, z1+0.42), v3(0.8+0.03, 1.0+ry*0.9, z1+0.45), v3(0.8+0.03, 1.0-ry*0.9, z1+0.45))
	hwuBDish(m, v3(1.45, 2.2, z1+0.35), v3(0.5, 0.6, 1), 0.3)
	hwuBMast(m, 0.45, 2.45, z1, 0.7)
	m.Begin(1)
	m.Box(2.2, 0.35, 0.08, 2.8, 1.25, 0.2, hwuBDark, hwuBSteel)
	for i := 0; i < 3; i++ {
		y := 0.5 + float64(i)*0.3
		m.Rod(v3(2.25, y, 0.32), v3(2.78, y, 0.36), 0.06, 0.05, 6, hexc(0xd8d8d0))
		m.Cone(2.78, y, 0.31, 0.1, 0.06, 6, hexc(0xc83a2a))
	}
	hwuCrate(m, 2.2, 1.9, 0.08, 0.55, 0.6, 0.4, hexc(0x5e6840))
	hwuBLight(m, 2.85, 2.85, 0.9)
}

func hwuLab(m *Mesh, c *SFBCtx) {
	ag := 1 + 0.08*float64(c.Age)
	m.Begin(0)
	hwuBPad(m, 0.08, 0.08, 2.92, 2.92, 0.08)
	m.Begin(1)
	z1 := 0.8 * ag
	hwuBBlock(m, 0.3, 0.3, 2.0, 2.0, 0.08, z1, 0.14, hwuBWallL, hwuBRoof)
	hwuBDoorX(m, 2.0, 0.85, 1.45, 0.5)
	hwuBWinY(m, 2.0, 0.4, 1.9, z1-0.3, 0.08)
	m.Face(c.PC, v3(2.022, 0.4, 0.15), v3(2.022, 0.7, 0.15), v3(2.022, 0.7, z1-0.2), v3(2.022, 0.4, z1-0.2))
	m.Begin(2)
	m.Cylinder(1.15, 1.15, z1, 0.08, 0.62, 12, hwuBDark)
	m.SetMat(MatGlass)
	m.Dome(1.15, 1.15, z1+0.08, 0.58, 0.48, 12, hexc(0x5a8aa0))
	m.SetMat(MatMetal)
	m.GlowDot(hexc(0x80e0ff), v3(1.15, 1.15, z1+0.3), 0.1)
	m.Begin(1)
	for i, q := range [][2]float64{{2.4, 0.5}, {2.45, 1.25}, {2.4, 2.0}, {1.25, 2.45}} {
		h := 0.85 + 0.1*float64(i%2)
		m.Cylinder(q[0], q[1], 0.08, h, 0.22, 10, hexc(0xd8dee2))
		m.Dome(q[0], q[1], 0.08+h, 0.22, 0.1, 10, hexc(0xc8ced2))
		m.Begin(1)
		m.LatheAxis(v3(q[0], q[1], 0.08+h*0.55), v3(0, 0, 1), 0.07, [][2]float64{{0, 0.225}, {1, 0.225}}, 10, hexc(0x60c8ff), true)
		for j := len(m.cur.F) - 12; j < len(m.cur.F); j++ {
			if j >= 0 {
				m.cur.F[j].Glow = true
			}
		}
		m.Rod(v3(q[0], q[1], 0.3), v3(1.95, q[1]*0.5+0.6, 0.3), 0.03, 0.03, 4, hwuBSteel)
	}
}

func hwuArmory(m *Mesh, c *SFBCtx) {
	s := c.S
	ag := 1 + 0.08*float64(c.Age)
	pc := c.PC
	m.Begin(0)
	hwuBPad(m, 0.04, 0.04, s-0.04, s-0.04, 0.08)
	m.Begin(1)
	exu := 0.5 * ag
	for _, w := range [][4]float64{{0.1, 0.1, s - 0.1, 0.45}, {0.1, 0.1, 0.45, s - 0.1}} {
		hwuBFrust(m, w[0], w[1], w[2], w[3], 0.08, exu, 0.08, hwuBWall, hwuBRoof)
	}
	hwuBFrust(m, s-0.45, 0.1, s-0.1, 1.5, 0.08, exu, 0.08, hwuBWall, hwuBRoof)
	hwuBFrust(m, s-0.45, 2.5, s-0.1, s-0.1, 0.08, exu, 0.08, hwuBWall, hwuBRoof)
	hwuBFrust(m, 0.1, s-0.45, 1.5, s-0.1, 0.08, exu, 0.08, hwuBWall, hwuBRoof)
	hwuBFrust(m, 2.5, s-0.45, s-0.1, s-0.1, 0.08, exu, 0.08, hwuBWall, hwuBRoof)
	hwuBStripes(m, v3(s-0.12, 1.5, 0.09), v3(0, 1.0, 0), v3(-0.25, 0, 0), 9)
	m.Begin(2)
	z1 := 1.3 * ag
	hwuBBlock(m, 0.8, 0.8, 2.9, 2.9, 0.08, z1, 0.2, hwuBWall, hwuBRoof)
	hwuBDoorX(m, 2.9, 1.5, 2.2, 0.62)
	hwuBWinX(m, 2.9, 0.95, 1.35, z1-0.4, 0.08)
	hwuBWinX(m, 2.9, 2.35, 2.75, z1-0.4, 0.08)
	hwuEmblem(m, v3(1.85, 2.9, z1*0.5), 1, 0.42, hexc(0xe0dccc), hwuBDark)
	for _, y := range []float64{1.0, 2.7} {
		m.Face(pc, v3(2.922, y-0.08, 0.2), v3(2.922, y+0.08, 0.2), v3(2.922, y+0.08, z1-0.25), v3(2.922, y-0.08, z1-0.25))
	}
	m.Begin(3)
	z2 := z1 + 0.4*ag
	hwuBBlock(m, 1.0, 1.0, 2.0, 2.6, z1, z2, 0.1, hwuBWallL, hwuBRoof)
	hwuBWinY(m, 2.6, 1.1, 1.9, z1+0.15, 0.08)
	m.Box(2.15, 1.0, z1, 2.75, 2.6, z1+0.1, hwuBDark, hwuBSteel)
	for i := 0; i < 2; i++ {
		for j := 0; j < 4; j++ {
			x, y := 2.22+float64(i)*0.27, 1.07+float64(j)*0.38
			m.Box(x, y, z1+0.1, x+0.22, y+0.3, z1+0.13, hwuBDark.Scale(0.7), hwuBDark.Scale(0.8))
		}
	}
	hwuBMast(m, 1.2, 1.2, z2, 0.9)
	m.Rod(v3(1.8, 1.4, z2), v3(1.8, 1.4, z2+0.9), 0.015, 0.012, 4, hwuBDark)
	sfFlag(m, 1.8, 1.4, z2+0.9, pc)
	for _, q := range [][2]float64{{0.3, 0.3}, {s - 0.3, 0.3}, {0.3, s - 0.3}, {s - 0.3, s - 0.3}} {
		sub := NewMesh()
		hwuBTurret(sub, q[0], q[1], 0.7, 0, c)
		sub.Transform(func(p V3) V3 {
			return p.Add(v3(0, 0, exu-0.05))
		})
		m.Append(sub)
	}
}

func hwuAncientLab(m *Mesh, c *SFBCtx) {
	ag := 1 + 0.08*float64(c.Age)
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(0.05, 0.05, 0, 2.95, 2.95, 0.04, hexc(0x7a7468), hexc(0x8a8478))
	m.SetMat(MatMetal)
	m.Begin(1)
	cx, cy := 1.4, 1.4
	h := 1.9 * ag
	m.Loft([]float64{cx - 0.35, cx + 0.35}, [][][2]float64{{{cy - 0.32, 0.04}, {cy + 0.32, 0.04}, {cy + 0.12, h}, {cy - 0.05, h + 0.25}}, {{cy - 0.32, 0.04}, {cy + 0.32, 0.04}, {cy + 0.12, h}, {cy - 0.05, h + 0.25}}}, hwuForer, true)
	m.Loft([]float64{cx - 0.5, cx + 0.5}, [][][2]float64{{{cy - 0.55, 0.04}, {cy + 0.55, 0.04}, {cy + 0.3, 0.55}, {cy - 0.3, 0.55}}, {{cy - 0.55, 0.04}, {cy + 0.55, 0.04}, {cy + 0.3, 0.55}, {cy - 0.3, 0.55}}}, hexc(0x8a8e94), true)
	m.Begin(2)
	for _, z := range []float64{0.75, 1.15, 1.55} {
		m.Glow(hwuForerG, v3(cx+0.355, cy-0.22, z*ag), v3(cx+0.355, cy+0.2, z*ag), v3(cx+0.355, cy+0.2, z*ag+0.04), v3(cx+0.355, cy-0.22, z*ag+0.04))
	}
	m.Glow(hwuForerG, v3(cx-0.2, cy+0.4, 0.3), v3(cx+0.2, cy+0.4, 0.3), v3(cx+0.2, cy+0.4, 0.34), v3(cx-0.2, cy+0.4, 0.34))
	m.GlowDot(hwuForerG, v3(cx, cy+0.03, h+0.15), 0.08)
	m.Begin(3)
	for _, q := range [][2]float64{{0.75, 0.75}, {2.05, 0.75}, {0.75, 2.05}, {2.05, 2.05}} {
		m.Rod(v3(q[0], q[1], 0.04), v3(q[0], q[1], 1.2*ag), 0.02, 0.02, 4, hwuHazard)
	}
	for _, z := range []float64{0.6, 1.2} {
		z *= ag
		m.Rod(v3(0.75, 0.75, z), v3(2.05, 0.75, z), 0.018, 0.018, 4, hwuHazard)
		m.Rod(v3(0.75, 2.05, z), v3(2.05, 2.05, z), 0.018, 0.018, 4, hwuHazard)
		m.Rod(v3(2.05, 0.75, z), v3(2.05, 2.05, z), 0.018, 0.018, 4, hwuHazard)
		m.Rod(v3(0.75, 0.75, z), v3(0.75, 2.05, z), 0.018, 0.018, 4, hwuHazard)
	}
	m.Box(2.0, 0.7, 0.6*ag, 2.1, 2.1, 0.63*ag, hwuBDark, hwuBSteel)
	m.Begin(1)
	hwuBBlock(m, 2.3, 0.3, 2.85, 1.6, 0.04, 0.6, 0.08, hwuBWallL, hwuBRoof)
	hwuBWinX(m, 2.85, 0.45, 1.45, 0.38, 0.07)
	m.Face(c.PC, v3(2.4, 1.622, 0.15), v3(2.75, 1.622, 0.15), v3(2.75, 1.622, 0.45), v3(2.4, 1.622, 0.45))
	hwuBLight(m, 2.7, 2.7, 1.0)
	hwuBLight(m, 0.25, 2.7, 1.0)
	hwuCrate(m, 0.2, 0.2, 0.04, 0.4, 0.4, 0.3, hexc(0x5e6840))
}

func hwuSpaceport(m *Mesh, c *SFBCtx) {
	s := c.S
	ag := 1 + 0.08*float64(c.Age)
	m.Begin(0)
	hwuBPad(m, 0.06, 0.06, s-0.06, s-0.06, 0.06)
	m.Begin(1)
	hwuLandingPad(m, 1.6, 1.6, 1.35, 0.12)
	m.Begin(2)
	m.Loft([]float64{0.6, 0.9, 2.4, 2.8}, [][][2]float64{secOct(0.5, 0.35, 0.55, 0.1), secOct(0.9, 0.6, 0.42, 0.16), secOct(0.9, 0.6, 0.42, 0.16), secOct(0.4, 0.3, 0.55, 0.08)}, hexc(0xc8c4b8), true)
	for _, q := range [][2]float64{{1.0, -1}, {1.0, 1}, {2.2, -1}, {2.2, 1}} {
		m.Rod(v3(q[0], 1.6+q[1]*0.3, 0.45), v3(q[0], 1.6+q[1]*0.55, 0.12), 0.03, 0.025, 5, hwuBDark)
	}
	m.SetMat(MatGlass)
	m.Face(hwuBGlass, v3(2.79, 1.45, 0.68), v3(2.79, 1.75, 0.68), v3(2.7, 1.75, 0.8), v3(2.7, 1.45, 0.8))
	m.SetMat(MatMetal)
	m.Face(c.PC, v3(1.0, 2.051, 0.6), v3(2.2, 2.051, 0.6), v3(2.2, 2.051, 0.75), v3(1.0, 2.051, 0.75))
	m.Engine(v3(0.75, 1.6, 0.72), v3(0.5, 1.6, 0.72), 0.16, hwuBDark, hexc(0xb0d8ff))
	m.Begin(2)
	cols := []RGB{hexc(0xa83a2a), hexc(0x3a6aa0), hexc(0xc89a3a), hexc(0x5e6840), hexc(0x8a8e94)}
	for i := 0; i < 5; i++ {
		x := 0.25 + float64(i)*0.62
		hwuCrate(m, x, s-0.75, 0.06, 0.55, 0.45, 0.32+0.18*float64(i%2), cols[i])
	}
	m.Begin(3)
	m.Box(s-0.7, 0.3, 0.06, s-0.35, 0.65, 1.4*ag, hwuBSteel, hwuBSteel)
	hwuBFrust(m, s-0.85, 0.15, s-0.2, 0.8, 1.4*ag, 1.65*ag, -0.05, hwuBDark, hwuBRoof)
	hwuBWinX(m, s-0.15, 0.15, 0.8, 1.47*ag, 0.1)
	hwuBMast(m, s-0.5, 0.45, 1.65*ag, 0.5)
}

func hwuWatchTower(m *Mesh, c *SFBCtx) {
	ag := 1 + 0.08*float64(c.Age)
	h := 1.5 * ag
	m.Begin(0)
	hwuBPad(m, 0.05, 0.05, 0.95, 0.95, 0.05)
	m.Begin(1)
	for _, q := range [][2]float64{{0.15, 0.15}, {0.85, 0.15}, {0.15, 0.85}, {0.85, 0.85}} {
		m.Rod(v3(q[0], q[1], 0.05), v3(0.5+(q[0]-0.5)*0.6, 0.5+(q[1]-0.5)*0.6, h), 0.025, 0.02, 4, hwuBDark)
	}
	for _, z := range []float64{0.45, 0.9} {
		k := 1 - 0.4*z/h
		a, b := 0.5-0.35*k, 0.5+0.35*k
		m.Rod(v3(a, a, z), v3(b, a, z), 0.012, 0.012, 3, hwuBDark)
		m.Rod(v3(a, b, z), v3(b, b, z), 0.012, 0.012, 3, hwuBDark)
		m.Rod(v3(a, a, z), v3(a, b, z), 0.012, 0.012, 3, hwuBDark)
		m.Rod(v3(b, a, z), v3(b, b, z), 0.012, 0.012, 3, hwuBDark)
	}
	m.Begin(2)
	hwuBBlock(m, 0.18, 0.18, 0.82, 0.82, h, h+0.32, 0.06, hwuBWall, hwuBRoof)
	m.SetMat(MatGlass)
	m.Glow(hwuBWin.Scale(0.7), v3(0.83, 0.25, h+0.12), v3(0.83, 0.75, h+0.12), v3(0.83, 0.75, h+0.22), v3(0.83, 0.25, h+0.22))
	m.Glow(hwuBWin.Scale(0.7), v3(0.25, 0.83, h+0.12), v3(0.75, 0.83, h+0.12), v3(0.75, 0.83, h+0.22), v3(0.25, 0.83, h+0.22))
	m.SetMat(MatMetal)
	m.Face(c.PC, v3(0.842, 0.3, h+0.02), v3(0.842, 0.7, h+0.02), v3(0.842, 0.7, h+0.1), v3(0.842, 0.3, h+0.1))
	m.Begin(3)
	m.Cylinder(0.75, 0.75, h+0.32, 0.06, 0.06, 6, hwuBDark)
	m.LatheAxis(v3(0.75, 0.75, h+0.42), v3(1, 1, -0.3), 0.12, [][2]float64{{0, 0.06}, {1, 0.09}}, 8, hwuBDark, false)
	m.GlowDot(hexc(0xfff4d0), v3(0.84, 0.84, h+0.39), 0.06)
	hwuBMast(m, 0.3, 0.3, h+0.32, 0.4)
}

func hwuDropBase(m *Mesh, c *SFBCtx) {
	s := c.S
	ag := 1 + 0.08*float64(c.Age)
	m.Begin(0)
	hwuBPad(m, 0.06, 0.06, s-0.06, s-0.06, 0.06)
	m.Begin(1)
	z1 := 1.0 * ag
	hwuBBlock(m, 0.2, 0.2, 1.6, s-0.2, 0.06, z1, 0.16, hwuBWall, hwuBRoof)
	hwuBDoorX(m, 1.6, 0.6, 1.8, 0.75*ag)
	hwuBWinX(m, 1.6, 2.3, 3.6, z1-0.35, 0.08)
	hwuEmblem(m, v3(0.9, s-0.2, z1*0.5), 1, 0.3, hexc(0xd8d4c4), hwuBDark)
	m.Face(c.PC, v3(1.622, 2.0, 0.15), v3(1.622, 2.2, 0.15), v3(1.622, 2.2, z1-0.2), v3(1.622, 2.0, z1-0.2))
	m.Begin(1)
	hwuLandingPad(m, 2.85, 1.5, 0.8, 0.1)
	for i, q := range [][2]float64{{2.6, 1.3}, {3.2, 2.7}, {2.3, 3.2}} {
		m.Begin(2)
		x, y := q[0], q[1]
		h := 0.95
		m.Lathe(x, y, 0.06, h, [][2]float64{{0, 0.24}, {0.2, 0.3}, {0.75, 0.26}, {1, 0.1}}, 8, hexc(0x4a4e50), true)
		m.Lathe(x, y, 0.06+h*0.3, 0.06, [][2]float64{{0, 0.305}, {1, 0.3}}, 8, hexc(0xe07020), true)
		m.Cone(x, y, 0.06+h, 0.12, 0.09, 6, hexc(0x2a2c2e))
		a := float64(i) * 2.1
		dx, dy := math.Cos(a), math.Sin(a)
		p0 := v3(x+dx*0.27, y+dy*0.27, 0.2)
		m.Plate(hexc(0x5a5e60), p0.Add(v3(-dy*0.12, dx*0.12, 0)), p0.Add(v3(dy*0.12, -dx*0.12, 0)), p0.Add(v3(dy*0.12+dx*0.45, -dx*0.12+dy*0.45, -0.12)), p0.Add(v3(-dy*0.12+dx*0.45, dx*0.12+dy*0.45, -0.12)))
		m.GlowDot(hexc(0xffa040), v3(x, y, 0.06+h*0.75), 0.04)
	}
	m.Begin(3)
	m.Box(3.6, 0.2, 0.06, 3.8, 0.4, 1.4*ag, hwuHazard.Scale(0.85), hwuHazard)
	hwuBDish(m, v3(3.7, 0.3, 1.6*ag), v3(0.4, 0.4, 1), 0.25)
	sfFlag(m, 3.7, 0.3, 1.9*ag, c.PC)
	m.Rod(v3(3.7, 0.3, 1.4*ag), v3(3.7, 0.3, 1.9*ag), 0.012, 0.01, 4, hwuBDark)
}

func hwuUplink(m *Mesh, c *SFBCtx) {
	s := c.S
	ag := 1 + 0.08*float64(c.Age)
	m.Begin(0)
	hwuBOct(m, 2, 2, 1.95, 0.1)
	m.Begin(1)
	hwuBFrust(m, 2.4, 0.4, 3.6, 2.0, 0.1, 0.65, 0.12, hwuBWall, hwuBRoof)
	hwuBWinX(m, 3.54, 0.6, 1.8, 0.4, 0.07)
	m.Face(c.PC, v3(2.5, 2.0, 0.15), v3(3.5, 2.0, 0.15), v3(3.45, 1.95, 0.5), v3(2.55, 1.95, 0.5))
	m.Begin(2)
	base := v3(1.4, 1.5, 1.05*ag)
	m.Frustum(1.4, 1.5, 0.1, 0.55*ag, 0.45, 0.3, 8, hwuBSteel)
	m.Rod(v3(1.4, 1.5, 0.6*ag), base, 0.12, 0.1, 8, hwuBDark)
	ax := v3(0.45, 0.4, 1).Norm()
	m.LatheAxis(base, ax, 0.45, [][2]float64{{0, 0.15}, {0.4, 0.75}, {1, 1.2}}, 12, hexc(0xd0d4d0), false)
	for i := 0; i < 3; i++ {
		a := float64(i) * 2 * math.Pi / 3
		rim := base.Add(ax.Mul(0.45)).Add(v3(math.Cos(a)*0.9, math.Sin(a)*0.9, 0))
		m.Rod(rim, base.Add(ax.Mul(1.3)), 0.015, 0.015, 4, hwuBDark)
	}
	m.GlowDot(hexc(0x9fe0ff), base.Add(ax.Mul(1.32)), 0.07)
	m.Begin(3)
	tx, ty := s-0.6, s-0.6
	th := 1.8 * ag
	m.Frustum(tx, ty, 0.1, th, 0.22, 0.1, 6, hwuBSteel)
	m.Cylinder(tx, ty, 0.1+th, 0.15, 0.16, 8, hwuBDark)
	m.Glow(hexc(0x9fd8ff).Scale(0.8), v3(tx-0.04, ty, 0.25+th), v3(tx+0.04, ty, 0.25+th), v3(tx+0.02, ty, 0.25+th+1.2), v3(tx-0.02, ty, 0.25+th+1.2))
	m.Glow(hexc(0x9fd8ff).Scale(0.8), v3(tx, ty-0.04, 0.25+th), v3(tx, ty+0.04, 0.25+th), v3(tx, ty+0.02, 0.25+th+1.2), v3(tx, ty-0.02, 0.25+th+1.2))
	hwuBStripes(m, v3(0.3, s-0.25, 0.11), v3(2.6, 0, 0), v3(0, 0, 0.08), 19)
	hwuBLight(m, 0.25, 0.25, 0.9)
}

func hwuGroundMAC(m *Mesh, c *SFBCtx) {
	s := c.S
	cx, cy := s/2, s/2
	m.Begin(0)
	m.SetMat(MatFerro)
	hwuBFrust(m, 0.2, 0.2, s-0.2, s-0.2, 0, 0.45, 0.25, hwuBConcD, hwuBConc)
	hwuBFrust(m, 1.0, 1.0, s-1.0, s-1.0, 0.45, 0.9, 0.25, hwuBConcD, hwuBConc)
	m.SetMat(MatMetal)
	for i := 0; i < 5; i++ {
		z := float64(i+1) * 0.09
		e := s - 0.2 - float64(i)*0.05
		m.Box(e-0.12, cy-0.7, 0, e, cy+0.7, z, hwuBConcD, hwuBConc)
	}
	m.Begin(1)
	for _, q := range [][2]float64{{1.4, 1.4}, {s - 1.4, 1.4}, {1.4, s - 1.4}, {s - 1.4, s - 1.4}} {
		m.Cylinder(q[0], q[1], 0.9, 0.9, 0.35, 10, hwuBSteel)
		m.Dome(q[0], q[1], 1.8, 0.35, 0.15, 10, hwuBDark)
		m.Begin(1)
		m.LatheAxis(v3(q[0], q[1], 1.35), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.355}, {1, 0.355}}, 10, hexc(0x80d8ff), true)
		for j := len(m.cur.F) - 12; j < len(m.cur.F); j++ {
			if j >= 0 {
				m.cur.F[j].Glow = true
			}
		}
		m.Rod(v3(q[0], q[1], 1.0), v3(cx, cy, 1.0), 0.05, 0.05, 5, hwuBDark)
	}
	m.Begin(2)
	m.Cylinder(cx, cy, 0.9, 0.4, 1.5, 12, hwuBWall)
	hwuBBlock(m, cx-1.2, cy-1.0, cx+1.0, cy+1.0, 1.3, 2.4, 0.2, hwuBWall, hwuBRoof)
	hwuEmblem(m, v3(cx-0.1, cy+1.0, 1.85), 1, 0.38, hexc(0xe0dccc), hwuBDark)
	m.Face(c.PC, v3(cx+1.022, cy-0.8, 1.45), v3(cx+1.022, cy+0.8, 1.45), v3(cx+1.022, cy+0.8, 1.6), v3(cx+1.022, cy-0.8, 1.6))
	el := 45.0 * math.Pi / 180
	d := v3(math.Cos(el), 0.12, math.Sin(el)).Norm()
	b0 := v3(cx-0.5, cy, 2.1)
	for i := 0; i < 6; i++ {
		m.Begin(3)
		a := b0.Add(d.Mul(-0.4 + float64(i)*0.95))
		hwuBeam(m, a, a.Add(d.Mul(0.72)), 0.85, 0.85, hwuBWall, hwuBWallL)
		hwuBeam(m, a.Add(d.Mul(0.72)), a.Add(d.Mul(0.95)), 1.05, 1.05, hwuBDark, hwuBSteel)
	}
	m.Begin(4)
	tip := b0.Add(d.Mul(5.3))
	m.Face(hexc(0x101010), tip.Add(v3(0, -0.3, 0)).Add(v3(-0.2, 0, 0.2)), tip.Add(v3(0, 0.3, 0)).Add(v3(-0.2, 0, 0.2)), tip.Add(v3(0, 0.3, 0)).Add(v3(0.2, 0, -0.2)), tip.Add(v3(0, -0.3, 0)).Add(v3(0.2, 0, -0.2)))
	m.GlowDot(hexc(0xfff0b0), tip.Add(d.Mul(0.05)), 0.2)
	for _, y := range []float64{-0.5, 0.5} {
		m.Rod(v3(cx+0.6, cy+y, 1.4), b0.Add(d.Mul(1.6)).Add(v3(0, y, -0.3)), 0.12, 0.1, 6, hwuBSteel)
	}
	hwuBMast(m, cx-1.0, cy-0.8, 2.4, 1.0)
	sfFlag(m, cx-1.0, cy-0.8, 3.2, c.PC)
}

func hwuSandbags(m *Mesh, a, b V3, rows int) {
	o := m.SetMat(MatCloth)
	L := b.Sub(a).Len()
	n := int(L/0.2) + 1
	d := b.Sub(a).Mul(1 / float64(n))
	for r := 0; r < rows; r++ {
		sh := 0.0
		if r%2 == 1 {
			sh = 0.5
		}
		for i := 0; i < n; i++ {
			if r%2 == 1 && i == n-1 {
				continue
			}
			p := a.Add(d.Mul(float64(i) + sh)).Add(v3(0, 0, 0.06+float64(r)*0.1))
			col := hexc(0xa89a70)
			if (i+r)%2 == 1 {
				col = hexc(0x968a62)
			}
			m.Ellipsoid(p, p.Add(d.Mul(0.95)), 0.065, 4, col)
		}
	}
	m.SetMat(o)
}

func hwuRoofVent(m *Mesh, x, y, z, w float64) {
	m.Box(x-w, y-w, z, x+w, y+w, z+w*0.7, hwuBDark, hwuBSteel)
	o := m.SetMat(MatGrate)
	m.Face(hexc(0x2a2c2e), v3(x-w*0.8, y-w*0.8, z+w*0.71), v3(x+w*0.8, y-w*0.8, z+w*0.71), v3(x+w*0.8, y+w*0.8, z+w*0.71), v3(x-w*0.8, y+w*0.8, z+w*0.71))
	m.SetMat(o)
}

func hwuPipe(m *Mesh, r float64, col RGB, pts ...V3) {
	for i := 1; i < len(pts); i++ {
		m.Rod(pts[i-1], pts[i], r, r, 6, col)
		if i+1 < len(pts) {
			m.Sphere(pts[i].X, pts[i].Y, pts[i].Z, r*1.25, 6, col.Scale(0.85))
		}
	}
}

func hwuFence(m *Mesh, x0, y0, x1, y1, h, gap0, gap1 float64) {
	edge := func(a, b V3) {
		L := b.Sub(a).Len()
		n := int(L/0.45) + 1
		for i := 0; i <= n; i++ {
			p := lerp3(a, b, float64(i)/float64(n))
			if p.X > x1-0.01 && p.Y > gap0 && p.Y < gap1 {
				continue
			}
			m.Box(p.X-0.025, p.Y-0.025, 0, p.X+0.025, p.Y+0.025, h, hwuBDark, hwuBSteel)
		}
		m.Rod(a.Add(v3(0, 0, h*0.85)), b.Add(v3(0, 0, h*0.85)), 0.01, 0.01, 3, hwuBSteel)
		m.Rod(a.Add(v3(0, 0, h*0.45)), b.Add(v3(0, 0, h*0.45)), 0.01, 0.01, 3, hwuBSteel)
	}
	edge(v3(x0, y0, 0), v3(x1, y0, 0))
	edge(v3(x0, y1, 0), v3(x1, y1, 0))
	edge(v3(x0, y0, 0), v3(x0, y1, 0))
	if gap1 <= gap0 {
		edge(v3(x1, y0, 0), v3(x1, y1, 0))
	} else {
		edge(v3(x1, y0, 0), v3(x1, gap0, 0))
		edge(v3(x1, gap1, 0), v3(x1, y1, 0))
	}
}

func hwuDrums(m *Mesh, x, y, z float64, n int) {
	cols := []RGB{hexc(0x5e6840), hexc(0x8a3a24), hexc(0x4a5a6a)}
	for i := 0; i < n; i++ {
		a := float64(i) * 2.2
		px, py := x+math.Cos(a)*0.12*math.Sqrt(float64(i)), y+math.Sin(a)*0.12*math.Sqrt(float64(i))
		m.Cylinder(px, py, z, 0.16, 0.06, 8, cols[i%3])
		m.Cylinder(px, py, z+0.16, 0.01, 0.065, 8, hwuBDark)
	}
}

func hwuLoader(m *Mesh, x, y, z float64) {
	m.Box(x-0.18, y-0.11, z+0.05, x+0.1, y+0.11, z+0.2, hwuHazard.Scale(0.9), hwuHazard)
	m.Box(x-0.15, y-0.09, z+0.2, x-0.02, y+0.09, z+0.34, hwuBDark, hwuBSteel)
	m.Box(x+0.1, y-0.1, z+0.03, x+0.13, y+0.1, z+0.42, hwuBDark, hwuBDark)
	for _, d := range []float64{-0.06, 0.06} {
		m.Box(x+0.13, y+d-0.015, z+0.03, x+0.33, y+d+0.015, z+0.05, hwuBDark, hwuBSteel)
	}
	for _, q := range [][2]float64{{-0.12, -0.12}, {-0.12, 0.12}, {0.05, -0.12}, {0.05, 0.12}} {
		m.LatheAxis(v3(x+q[0], y+q[1]-0.02, z+0.05), v3(0, 1, 0), 0.04, [][2]float64{{0, 0.05}, {1, 0.05}}, 6, hwuTire, true)
	}
}

func hwuShard(m *Mesh, x, y, h, w, lean float64) {
	m.Face(hwuForer, v3(x-w, y-w*0.4, 0), v3(x+w, y-w*0.4, 0), v3(x+lean, y, h))
	m.Face(hwuForer.Scale(0.85), v3(x+w, y-w*0.4, 0), v3(x+w*0.6, y+w*0.6, 0), v3(x+lean, y, h))
	m.Face(hwuForer.Scale(1.1), v3(x+w*0.6, y+w*0.6, 0), v3(x-w, y-w*0.4, 0), v3(x+lean, y, h))
	m.GlowDot(hwuForerG, v3(x+lean*0.5, y+0.01, h*0.45), 0.025)
}

func hwuBExtra(m *Mesh, k BKind, c *SFBCtx) {
	s := c.S
	A := c.Age
	ag := 1 + 0.08*float64(A)
	m.Begin(1)
	m.SetMat(MatMetal)
	switch k {
	case BTownCenter:
		hwuSandbags(m, v3(3.45, 1.0, 0.1), v3(3.45, 1.4, 0.1), 2)
		hwuSandbags(m, v3(3.45, 2.5, 0.1), v3(3.45, 2.9, 0.1), 2)
		z1 := 0.95 * ag
		m.Begin(2)
		hwuRoofVent(m, 3.0, 1.0, z1, 0.1)
		hwuRoofVent(m, 3.0, 3.0, z1, 0.1)
		hwuRoofVent(m, 1.0, 3.05, z1, 0.09)
		for i := 0; i < 3; i++ {
			hwuBMast(m, 2.4+float64(i)*0.15, 1.3, z1+0.45*ag, 0.35+0.1*float64(i))
		}
		m.Begin(1)
		hwuPipe(m, 0.04, hwuBSteel, v3(0.68, 1.0, 0.12), v3(0.68, 1.0, 0.7), v3(0.68, 2.6, 0.7), v3(0.68, 2.6, 0.12))
		hwuDrums(m, 0.55, 3.3, 0.1, 4)
		hwuDrums(m, 3.3, 0.55, 0.1, 3)
	case BHouse:
		hwuFence(m, 0.12, 0.12, 1.88, 1.88, 0.35, 0.75, 1.25)
		for _, y := range []float64{0.45, 1.55} {
			m.Box(1.45, y-0.12, 0.08, 1.7, y+0.12, 0.45, hwuBSteel, hwuBDark)
			for i := 0; i < 3; i++ {
				m.Box(1.7, y-0.1+float64(i)*0.08, 0.12, 1.76, y-0.08+float64(i)*0.08, 0.4, hwuBDark, hwuBDark)
			}
		}
		m.Begin(2)
		hwuRoofVent(m, 0.75, 1.0, 0.7*ag, 0.08)
	case BMining, BLumber:
		hwuLoader(m, 0.95, 1.55, 0.06)
		hwuDrums(m, 1.8, 1.05, 0.06, 3)
		hwuFence(m, 0.06, 0.06, 1.94, 1.94, 0.3, 0.3, 1.2)
	case BMill:
		for i := 0; i < 4; i++ {
			x := 0.3 + float64(i)*0.32
			m.LatheAxis(v3(x, 1.0, 0.4), v3(1, 0, 0), 0.04, [][2]float64{{0, 0.77}, {1, 0.77}}, 8, hwuBDark, true)
		}
		m.Box(0.2, 0.25, 0, 1.35, 1.75, 0.06, hwuBConcD, hwuBConcD)
		hwuBWinY(m, 1.75, 0.35, 1.2, 0.25, 0.06)
		hwuLoader(m, 1.6, 0.95, 0.06)
		hwuDrums(m, 0.2, 1.85, 0.06, 3)
		hwuBLight(m, 1.85, 0.15, 0.75)
		hwuPipe(m, 0.03, hwuBSteel, v3(0.25, 0.22, 0.06), v3(0.25, 0.22, 0.5), v3(0.8, 0.22, 0.5))
	case BFarm:
		for _, x := range []float64{0.8, 1.6} {
			m.Rod(v3(x, 1.35, 0.04), v3(x, 1.35, 0.6), 0.02, 0.02, 5, hwuBSteel)
			m.Rod(v3(x-0.5, 1.35, 0.6), v3(x+0.5, 1.35, 0.6), 0.015, 0.015, 4, hwuBSteel)
		}
		m.Cylinder(2.6, 2.55, 0.04, 0.9, 0.28, 10, hexc(0xb8b4a8))
		m.Dome(2.6, 2.55, 0.94, 0.28, 0.16, 10, hwuBRoof)
		m.Face(c.PC, v3(2.6, 2.84, 0.5), v3(2.85, 2.7, 0.5), v3(2.85, 2.7, 0.7), v3(2.6, 2.84, 0.7))
		hwuFence(m, 0.08, 0.08, s-0.08, s-0.08, 0.25, 1.0, 2.0)
	case BDock:
		for i := 0; i < 5; i++ {
			y := 0.35 + float64(i)*0.55
			m.Cylinder(s-0.25, y, 0.12, 0.14, 0.05, 8, hwuBDark)
		}
		hwuCrate(m, 1.4, 0.25, 0.12, 0.45, 0.4, 0.35, hexc(0x5e6840))
		hwuCrate(m, 1.9, 0.25, 0.12, 0.4, 0.4, 0.3, hexc(0x7a6a48))
		hwuDrums(m, 0.45, 2.6, 0.12, 4)
		hwuSandbags(m, v3(0.3, 1.7, 0.12), v3(0.3, 2.3, 0.12), 2)
	case BBarracks:
		m.Box(2.35, 1.0, 0.08, 2.45, 1.9, 0.42, hexc(0x8a7a5a), hexc(0x9a8a6a))
		for _, y := range []float64{1.1, 1.8} {
			m.Rod(v3(2.0, y, 0.08), v3(2.0, y, 0.55), 0.015, 0.015, 4, hwuBDark)
		}
		m.Rod(v3(2.0, 1.1, 0.55), v3(2.0, 1.8, 0.55), 0.015, 0.015, 4, hwuBDark)
		m.Begin(2)
		hwuRoofVent(m, 1.6, 0.7, 0.85*ag, 0.09)
		hwuRoofVent(m, 1.9, 0.7, 0.85*ag, 0.09)
		m.Begin(1)
		hwuDrums(m, 0.2, 0.2, 0.08, 4)
		hwuCrate(m, 2.4, 0.2, 0.08, 0.4, 0.35, 0.3, hexc(0x5e6840))
	case BStable, BSiege:
		x1 := s - 0.75
		if k == BSiege {
			hwuParkedUnit(m, hwuTrkMesh(0), c, v3(s-0.05, s*0.5, 0.06), 0.25)
		} else {
			hwuParkedUnit(m, hwuBuggyMesh(0), c, v3(s-0.1, s*0.5, 0.05), 0.3)
		}
		m.Begin(1)
		hwuBBlock(m, 0.05, 0.05, 0.85, 0.3, 0.08, 0.6, 0.06, hwuBWallL, hwuBRoof)
		m.Begin(2)
		for i := 0; i < 3; i++ {
			hwuRoofVent(m, 0.5+float64(i)*0.5, 0.7, ternF(k == BSiege, 1.2, 1.0)*ag, 0.09)
		}
		m.Begin(1)
		hwuDrums(m, x1+0.25, 0.2, 0.08, 3)
		hwuCrate(m, x1+0.2, s-0.55, 0.08, 0.4, 0.4, 0.32, hexc(0x5e6840))
	case BBlacksmith:
		m.Begin(2)
		hwuRoofVent(m, 1.6, 0.6, 0.95*ag, 0.09)
		for i := 0; i < 3; i++ {
			hwuBMast(m, 1.2+float64(i)*0.15, 0.55, 0.95*ag, 0.3+0.12*float64(i))
		}
		m.Begin(1)
		hwuCrate(m, 2.2, 2.55, 0.08, 0.5, 0.3, 0.28, hexc(0x7a6a48))
		hwuDrums(m, 0.2, 0.15, 0.08, 3)
		hwuSandbags(m, v3(2.15, 1.4, 0.08), v3(2.85, 1.4, 0.08), 2)
	case BMarket:
		hwuLoader(m, 3.2, 2.2, 0.06)
		hwuDrums(m, 3.5, 1.3, 0.06, 4)
		for _, y := range []float64{0.25, 0.65} {
			m.LatheAxis(v3(2.3, y, 0.25), v3(1, 0, 0), 0.7, [][2]float64{{0, 0.12}, {0.1, 0.17}, {0.9, 0.17}, {1, 0.12}}, 8, hexc(0xc8c4b4), true)
		}
	case BMonastery:
		hwuShard(m, 0.45, 2.55, 0.5, 0.15, 0.08)
		hwuShard(m, 2.6, 2.4, 0.35, 0.12, -0.05)
		hwuShard(m, 0.5, 0.6, 0.3, 0.1, 0.06)
		hwuPipe(m, 0.025, hexc(0x1a1a1a), v3(2.3, 1.0, 0.06), v3(1.85, 1.2, 0.06), v3(1.78, 1.35, 0.2))
		m.Box(1.0, 2.35, 0.04, 1.5, 2.75, 0.4, hwuBSteel, hwuBDark)
		m.Glow(hexc(0x80d0ff), v3(1.501, 2.45, 0.15), v3(1.501, 2.65, 0.15), v3(1.501, 2.65, 0.3), v3(1.501, 2.45, 0.3))
		hwuSandbags(m, v3(2.85, 1.8, 0.04), v3(2.85, 2.6, 0.04), 2)
	case BTower:
		hwuSandbags(m, v3(0.08, 0.92, 0.05), v3(0.92, 0.92, 0.05), 2)
		hwuSandbags(m, v3(0.92, 0.08, 0.05), v3(0.92, 0.85, 0.05), 2)
		for i := 0; i < 7; i++ {
			z := 0.15 + float64(i)*0.2*ag
			m.Box(0.72, 0.3, z, 0.76, 0.42, z+0.02, hwuBDark, hwuBDark)
		}
	case BNursery:
		for i := 0; i < 3; i++ {
			m.LatheAxis(v3(2.2+float64(i)*0.3, 0.45, 0.17), v3(0, 1, 0), 0.25, [][2]float64{{0, 0.14}, {1, 0.14}}, 8, hexc(0xc8b060), true)
		}
		m.Box(1.8, 2.3, 0.03, 2.6, 2.5, 0.18, hwuBSteel, hexc(0x4a7a9a))
		hwuDrums(m, 0.5, 2.6, 0.03, 3)
		hwuBLight(m, 2.75, 2.75, 0.8)
		hwuRoofVent(m, 0.9, 0.9, 0.75, 0.08)
	case BDefInf, BDefVeh, BDefAir:
		cx, cy := s/2, s/2
		r := s*0.5 - 0.08
		for i := 0; i < 6; i++ {
			a0 := float64(i)*math.Pi/3 + math.Pi/6
			a1 := a0 + math.Pi/3
			if i == 0 {
				continue
			}
			hwuSandbags(m, v3(cx+math.Cos(a0)*r, cy+math.Sin(a0)*r, 0), v3(cx+math.Cos(a1)*r, cy+math.Sin(a1)*r, 0), 1)
		}
		hwuCrate(m, cx-r*0.9, cy+r*0.45, 0, 0.18, 0.14, 0.12, hexc(0x5e6840))
	case BSpecA:
		hwuParkedUnit(m, hwuStomper, c, v3(2.4, 0.75, 0.06), 0.4)
		m.Begin(1)
		hwuSandbags(m, v3(1.9, 0.15, 0.06), v3(3.4, 0.15, 0.06), 2)
		hwuCrate(m, 1.75, 2.0, 0.06, 0.4, 0.4, 0.35, hexc(0x5e6840))
		hwuDrums(m, 3.7, 3.7, 0.06, 4)
		m.Begin(2)
		hwuRoofVent(m, 0.6, 0.6, 1.0*ag, 0.1)
		hwuRoofVent(m, 0.6, 3.4, 1.0*ag, 0.1)
	case BSpecB:
		hwuFence(m, 0.08, 0.08, s-0.08, s-0.08, 0.35, 1.2, 2.8)
		for _, q := range [][2]float64{{3.2, 2.6}, {3.6, 2.6}} {
			m.Box(q[0]-0.15, q[1]-0.2, 0.1, q[0]+0.15, q[1]+0.2, 0.55, hwuBSteel, hwuBDark)
			m.Glow(hexc(0x80d0ff), v3(q[0]+0.151, q[1]-0.1, 0.3), v3(q[0]+0.151, q[1]+0.1, 0.3), v3(q[0]+0.151, q[1]+0.1, 0.4), v3(q[0]+0.151, q[1]-0.1, 0.4))
		}
		hwuPipe(m, 0.04, hexc(0x1a1a1a), v3(3.2, 2.4, 0.12), v3(2.0, 1.9, 0.12), v3(1.5, 1.6, 0.12))
		hwuBDish(m, v3(0.6, 3.3, 0.5), v3(0.3, 0.5, 1), 0.3)
		hwuSandbags(m, v3(2.35, 2.15, 0.1), v3(3.6, 2.15, 0.1), 2)
	case BTech:
		h := 1.5 * ag
		for i := 0; i < 4; i++ {
			a := float64(i) * math.Pi / 2
			dx, dy := math.Cos(a), math.Sin(a)
			p0 := v3(1.5+dx*0.6, 1.5+dy*0.6, 0.55)
			p1 := v3(1.5+dx*0.92, 1.5+dy*0.92, 0.55)
			m.Face(hwuBWall, p0, p1, p1.Add(v3(0, 0, 0.35*ag)), p0.Add(v3(0, 0, h*0.6)))
		}
		m.LatheAxis(v3(1.5, 1.5, 0.55+h*0.62), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.85}, {1, 0.85}}, 12, hwuBDark, true)
		for i := 0; i < 5; i++ {
			z := 0.12 + float64(i)*0.09
			m.Box(2.62, 2.0+float64(i)*0.0, z, 2.75-float64(i)*0.03, 2.4, z+0.05, hwuBConcD, hwuBConc)
		}
		hwuPipe(m, 0.05, hwuBSteel, v3(0.3, 2.3, 0.12), v3(0.3, 2.3, 0.45), v3(0.9, 2.1, 0.7))
		hwuPipe(m, 0.05, hwuBSteel, v3(2.3, 0.3, 0.12), v3(2.3, 0.3, 0.45), v3(2.1, 0.9, 0.7))
		hwuDrums(m, 0.3, 0.3, 0.1, 3)
		hwuBLight(m, 2.85, 0.15, 0.9)
	}
}

func hwuWheel(m *Mesh, c V3, r, w float64, hub RGB) {
	m.LatheAxis(c.Add(v3(0, -w/2, 0)), v3(0, 1, 0), w, [][2]float64{{0, r * 0.82}, {0.12, r}, {0.88, r}, {1, r * 0.82}}, 10, hwuTire, true)
	for _, d := range []float64{-1, 1} {
		m.LatheAxis(c.Add(v3(0, d*w*0.5, 0)), v3(0, d, 0), 0.004, [][2]float64{{0, r * 0.5}, {1, r * 0.45}}, 8, hub, true)
	}
}

func hwuTrackPod(m *Mesh, x, y, l, w, h float64, cover RGB) {
	m.Loft([]float64{x - l/2, x - l*0.38, x + l*0.38, x + l/2}, [][][2]float64{secShift(secOct(w, h*0.55, h*0.2, h*0.12), y), secShift(secOct(w, h, 0, h*0.25), y), secShift(secOct(w, h, 0, h*0.25), y), secShift(secOct(w, h*0.55, h*0.22, h*0.12), y)}, hwuTire, true)
	for _, xx := range []float64{-0.3, 0, 0.3} {
		m.LatheAxis(v3(x+xx*l, y-w*0.52, h*0.38), v3(0, 1, 0), w*1.04, [][2]float64{{0, h * 0.24}, {1, h * 0.24}}, 8, hwuGunD, true)
	}
	m.Loft([]float64{x - l*0.5, x - l*0.35, x + l*0.38, x + l*0.52}, [][][2]float64{secShift(secRect(w*1.1, 0.02, h*0.9), y), secShift(secRect(w*1.12, h*0.18, h*0.92), y), secShift(secRect(w*1.12, h*0.18, h*0.92), y), secShift(secRect(w*1.06, 0.02, h*0.85), y)}, cover, true)
}

func hwuRider(m *Mesh, base V3, s float64, helm RGB) {
	m.OBox(base.Add(v3(0, 0, 0.12*s)), v3(1, 0, 0), 0.07*s, 0.1*s, 0.12*s, hwuVest, hwuVest.Scale(1.1))
	m.Sphere(base.X+0.01*s, base.Y, base.Z+0.31*s, 0.065*s, 8, hwuSkin)
	m.Dome(base.X, base.Y, base.Z+0.32*s, 0.075*s, 0.06*s, 8, helm)
	m.Face(hexc(0x16181a), v3(base.X+0.066*s, base.Y-0.04*s, base.Z+0.3*s), v3(base.X+0.066*s, base.Y+0.04*s, base.Z+0.3*s), v3(base.X+0.066*s, base.Y+0.04*s, base.Z+0.33*s), v3(base.X+0.066*s, base.Y-0.04*s, base.Z+0.33*s))
}

func hwuBuggyMesh(kind int) func(m *Mesh, c *SFCtx) {
	return func(m *Mesh, c *SFCtx) {
		body, dk := hwuOlive, hwuOliveD
		if kind == 2 {
			body, dk = hexc(0x5e5a46), hexc(0x3a382c)
		}
		if kind == 4 {
			body, dk = hexc(0x6c6a4a), hexc(0x46442e)
		}
		k := 1.0
		if kind == 4 {
			k = 1.04
		}
		P := func(x, y, z float64) V3 {
			return v3(x*k, y*k, z*k)
		}
		m.Begin(1)
		for _, q := range [][2]float64{{0.72, -0.47}, {0.72, 0.47}, {-0.7, -0.47}, {-0.7, 0.47}} {
			bounce := 0.01 * math.Sin(float64(c.Frame)*1.7+q[0]*3)
			hwuWheel(m, P(q[0], q[1], 0.21+bounce), 0.21*k, 0.17*k, hwuGun)
			m.Rod(P(q[0]*0.8, q[1]*0.35, 0.3), P(q[0], q[1]*0.8, 0.23), 0.025*k, 0.025*k, 5, hwuGunD)
			m.Rod(P(q[0]*0.85, q[1]*0.35, 0.38), P(q[0], q[1]*0.8, 0.28), 0.02*k, 0.02*k, 5, hwuGun)
		}
		m.Box(-0.95*k, -0.2*k, 0.2*k, 0.95*k, 0.2*k, 0.32*k, hwuGunD, hwuGun)
		m.Begin(2)
		m.Loft([]float64{0.28 * k, 0.6 * k, 0.95 * k, 1.12 * k}, [][][2]float64{secOct(0.66*k, 0.34*k, 0.3*k, 0.06*k), secOct(0.64*k, 0.3*k, 0.3*k, 0.07*k), secOct(0.58*k, 0.22*k, 0.28*k, 0.06*k), secOct(0.46*k, 0.14*k, 0.27*k, 0.05*k)}, body, true)
		m.Box(1.08*k, -0.2*k, 0.22*k, 1.2*k, 0.2*k, 0.36*k, hwuGunD, hwuGun)
		for i := 0; i < 4; i++ {
			y := (-0.15 + float64(i)*0.1) * k
			m.Face(hexc(0x1a1c1c), P(1.201, y/k-0.03, 0.25), P(1.201, y/k+0.03, 0.25), P(1.201, y/k+0.03, 0.33), P(1.201, y/k-0.03, 0.33))
		}
		for _, d := range []float64{-1, 1} {
			m.Glow(hexc(0xfff2c8), P(1.1, d*0.24, 0.42), P(1.1, d*0.17, 0.42), P(1.07, d*0.17, 0.47), P(1.07, d*0.24, 0.47))
		}
		for _, d := range []float64{-1, 1} {
			y := d * 0.47
			m.Loft([]float64{0.42 * k, 0.6 * k, 0.86 * k, 1.04 * k}, [][][2]float64{secShift(secRect(0.22*k, 0.04*k, 0.36*k), y*k), secShift(secRect(0.22*k, 0.05*k, 0.46*k), y*k), secShift(secRect(0.22*k, 0.05*k, 0.46*k), y*k), secShift(secRect(0.2*k, 0.04*k, 0.34*k), y*k)}, body, true)
			m.Loft([]float64{-0.98 * k, -0.84 * k, -0.56 * k, -0.42 * k}, [][][2]float64{secShift(secRect(0.22*k, 0.04*k, 0.38*k), y*k), secShift(secRect(0.22*k, 0.05*k, 0.47*k), y*k), secShift(secRect(0.22*k, 0.05*k, 0.47*k), y*k), secShift(secRect(0.22*k, 0.04*k, 0.4*k), y*k)}, body, true)
			m.Box(-0.4*k, y*k-0.06*k, 0.3*k, 0.4*k, y*k+0.06*k, 0.34*k, hwuGunD, hwuGun)
		}
		m.Box(-0.4*k, -0.38*k, 0.3*k, 0.3*k, 0.38*k, 0.38*k, dk, dk.Scale(1.1))
		for _, d := range []float64{-1, 1} {
			m.Box(-0.4*k, d*0.34*k-0.04*k, 0.38*k, 0.28*k, d*0.34*k+0.04*k, 0.52*k, body, body.Scale(1.08))
			m.Box(-0.3*k, d*0.17*k-0.09*k, 0.38*k, -0.12*k, d*0.17*k+0.09*k, 0.46*k, hexc(0x2a2a26), hexc(0x3a3a34))
			m.Box(-0.32*k, d*0.17*k-0.09*k, 0.46*k, -0.26*k, d*0.17*k+0.09*k, 0.66*k, hexc(0x2a2a26), hexc(0x3a3a34))
		}
		m.Loft([]float64{-1.1 * k, -1.02 * k, -0.42 * k}, [][][2]float64{secOct(0.66*k, 0.2*k, 0.3*k, 0.05*k), secOct(0.76*k, 0.24*k, 0.28*k, 0.06*k), secOct(0.76*k, 0.24*k, 0.28*k, 0.06*k)}, body, true)
		for _, d := range []float64{-1, 1} {
			m.Rod(P(0.3, d*0.33, 0.6), P(0.14, d*0.3, 0.86), 0.022*k, 0.02*k, 5, hwuGunD)
		}
		m.Rod(P(0.14, -0.3, 0.86), P(0.14, 0.3, 0.86), 0.022*k, 0.022*k, 5, hwuGunD)
		m.Rod(P(0.3, -0.33, 0.6), P(0.3, 0.33, 0.6), 0.02*k, 0.02*k, 5, hwuGunD)
		m.Begin(3)
		m.Face(c.PC, P(0.36, -0.08, 0.645), P(0.92, -0.06, 0.505), P(0.92, 0.06, 0.505), P(0.36, 0.08, 0.645))
		for _, d := range []float64{-1, 1} {
			m.Face(c.PC, P(-0.98, d*0.381, 0.38), P(-0.5, d*0.381, 0.38), P(-0.5, d*0.381, 0.5), P(-0.98, d*0.381, 0.5))
		}
		hwuRider(m, P(-0.17, 0.17, 0.4), 0.95*k, hexc(0x5a6440))
		if kind == 4 {
			m.OBox(P(-0.17, -0.17, 0.52), v3(1, 0, 0), 0.08*k, 0.12*k, 0.13*k, hexc(0x5a6040), hexc(0x6a7050))
			m.Sphere(-0.16*k, -0.17*k, 0.72*k, 0.075*k, 8, hexc(0xc89a78))
			m.Ellipsoid(P(-0.11, -0.17, 0.66), P(-0.09, -0.17, 0.69), 0.05*k, 6, hexc(0x5a4030))
		} else if kind != 2 {
			hwuRider(m, P(-0.17, -0.17, 0.4), 0.95*k, hexc(0x5a6440))
		}
		m.Begin(4)
		mz := 0.48 * k
		m.Cylinder(-0.7*k, 0, mz, 0.22*k, 0.08*k, 8, hwuGunD)
		gz := mz + 0.3*k
		gx := -0.68 * k
		rec := c.Atk * 0.04
		switch kind {
		case 0:
			m.OBox(v3(gx+0.05*k, 0, gz), v3(1, 0, 0), 0.16*k, 0.08*k, 0.07*k, hwuGun, hwuGun.Scale(1.15))
			spin := float64(c.Frame) * 0.9
			for i := 0; i < 3; i++ {
				a := spin + float64(i)*2*math.Pi/3
				oy, oz := math.Cos(a)*0.03*k, math.Sin(a)*0.03*k
				m.Rod(v3(gx+0.18*k-rec, oy, gz+oz), v3(gx+0.62*k-rec, oy, gz+oz), 0.016*k, 0.016*k, 5, hwuGunD)
			}
			m.Plate(hwuGun.Scale(0.9), v3(gx+0.2*k, -0.16*k, gz-0.06*k), v3(gx+0.2*k, 0.16*k, gz-0.06*k), v3(gx+0.17*k, 0.16*k, gz+0.12*k), v3(gx+0.17*k, -0.16*k, gz+0.12*k))
			hwuRider(m, v3(gx-0.2*k, 0, mz+0.06*k), 1.1*k, hexc(0x5a6440))
			if c.Fight && c.Atk > 0.5 {
				m.GlowDot(hexc(0xffe8a0), v3(gx+0.66*k, 0, gz), 0.06*k)
			}
		case 1, 4:
			m.OBox(v3(gx, 0, gz), v3(1, 0, 0), 0.2*k, 0.09*k, 0.08*k, hwuGun, hwuGun.Scale(1.15))
			m.Rod(v3(gx+0.15*k-rec, 0, gz), v3(gx+0.85*k-rec, 0, gz), 0.035*k, 0.03*k, 8, hwuGunD)
			for i := 0; i < 4; i++ {
				x := gx + (0.3+float64(i)*0.13)*k - rec
				m.LatheAxis(v3(x, 0, gz), v3(1, 0, 0), 0.05*k, [][2]float64{{0, 0.055 * k}, {1, 0.055 * k}}, 8, hwuSteel, true)
			}
			m.GlowDot(hexc(0x9fe0ff), v3(gx+0.87*k-rec, 0, gz), ternF(c.Fight && c.Atk > 0.5, 0.07, 0.025)*k)
			if kind == 1 {
				hwuRider(m, v3(gx-0.25*k, 0, mz+0.06*k), 1.1*k, hexc(0x5a6440))
			} else {
				m.Rod(v3(-1.0*k, 0.3*k, 0.5*k), v3(-1.0*k, 0.3*k, 1.25*k), 0.008, 0.006, 4, hwuGunD)
				sfFlag(m, -1.0*k, 0.3*k, 1.25*k, c.PC)
			}
		case 2:
			for _, d := range []float64{-1, 1} {
				m.Cylinder(-0.95*k, d*0.17*k, 0.5*k, 0.32*k, 0.1*k, 8, hexc(0xb04a1e))
				m.Dome(-0.95*k, d*0.17*k, 0.82*k, 0.1*k, 0.05*k, 8, hexc(0xc85a2a))
			}
			m.OBox(v3(gx+0.02*k, 0, gz), v3(1, 0, 0), 0.14*k, 0.08*k, 0.08*k, hwuGunD, hwuGun)
			m.Rod(v3(gx+0.15*k, 0, gz), v3(gx+0.55*k, 0, gz+0.02*k), 0.04*k, 0.03*k, 8, hexc(0x3a3a3a))
			m.Rod(v3(gx+0.45*k, 0, gz+0.02*k), v3(gx+0.58*k, 0, gz+0.02*k), 0.045*k, 0.045*k, 8, hexc(0x5a5c5e))
			hwuRider(m, P(-0.17, -0.17, 0.4), 0.95*k, hexc(0x3a3a3a))
			if c.Fight && c.Atk > 0.3 {
				t := v3(gx+0.6*k, 0, gz+0.02*k)
				m.Glow(hwuFire, t, t.Add(v3(0.7, -0.15, 0.03)), t.Add(v3(0.78, 0.15, 0.1)))
			}
		}
	}
}

func hwuTrkMesh(kind int) func(m *Mesh, c *SFCtx) {
	return func(m *Mesh, c *SFCtx) {
		k := 1.0
		body := hwuOlive
		if kind == 1 {
			k, body = 1.15, hexc(0x5e6844)
		}
		P := func(x, y, z float64) V3 {
			return v3(x*k, y*k, z*k)
		}
		m.Begin(1)
		for _, q := range [][2]float64{{0.7, -0.52}, {0.7, 0.52}, {-0.7, -0.52}, {-0.7, 0.52}} {
			hwuTrackPod(m, q[0]*k, q[1]*k, 0.82*k, 0.34*k, 0.42*k, body.Scale(0.95))
			m.Box(q[0]*k-0.15*k, q[1]*0.5*k-0.08*k, 0.15*k, q[0]*k+0.15*k, q[1]*0.75*k+0.08*k, 0.3*k, hwuGunD, hwuGun)
		}
		m.Begin(2)
		m.Loft([]float64{-1.1 * k, -0.95 * k, 0.75 * k, 1.12 * k}, [][][2]float64{secOct(0.7*k, 0.28*k, 0.26*k, 0.06*k), secOct(0.82*k, 0.36*k, 0.24*k, 0.07*k), secOct(0.82*k, 0.36*k, 0.24*k, 0.07*k), secOct(0.6*k, 0.12*k, 0.3*k, 0.03*k)}, body, true)
		m.Begin(3)
		tz := 0.6 * k
		tx := -0.18 * k
		m.Loft([]float64{tx - 0.5*k, tx - 0.42*k, tx + 0.3*k, tx + 0.5*k}, [][][2]float64{secOct(0.62*k, 0.24*k, tz, 0.05*k), secOct(0.8*k, 0.3*k, tz, 0.06*k), secOct(0.8*k, 0.3*k, tz, 0.06*k), secOct(0.58*k, 0.18*k, tz+0.04*k, 0.04*k)}, body.Scale(1.05), true)
		for _, d := range []float64{-1, 1} {
			m.Face(c.PC, v3(tx-0.38*k, d*0.405*k, tz+0.08*k), v3(tx+0.22*k, d*0.405*k, tz+0.08*k), v3(tx+0.22*k, d*0.405*k, tz+0.2*k), v3(tx-0.38*k, d*0.405*k, tz+0.2*k))
		}
		rec := c.Atk * 0.08 * k
		ys := []float64{0}
		if kind == 1 {
			ys = []float64{-0.11, 0.11}
		}
		for _, y := range ys {
			b0 := v3(tx+0.45*k-rec, y*k, tz+0.16*k)
			m.Rod(b0, b0.Add(v3(0.3*k, 0, 0)), 0.075*k, 0.07*k, 8, hwuGun)
			m.Rod(b0.Add(v3(0.3*k, 0, 0)), b0.Add(v3(1.55*k, 0, 0)), 0.05*k, 0.045*k, 8, hwuGunD)
			m.Rod(b0.Add(v3(1.5*k, 0, 0)), b0.Add(v3(1.68*k, 0, 0)), 0.065*k, 0.065*k, 8, hwuGun)
			if c.Fight && c.Atk > 0.6 {
				m.GlowDot(hexc(0xffd890), b0.Add(v3(1.76*k, 0, 0)), 0.12*k)
			}
		}
		m.Cylinder(tx-0.15*k, 0.18*k, tz+0.3*k, 0.04*k, 0.11*k, 8, hwuGun)
		m.Box(tx+0.15*k, -0.25*k, tz+0.3*k, tx+0.25*k, -0.15*k, tz+0.36*k, hwuGunD, hwuGun)
		mgs := []float64{-0.24}
		if kind == 1 {
			mgs = []float64{-0.24, 0.24}
		}
		for _, y := range mgs {
			m.Cylinder(0.72*k, y*k, 0.6*k, 0.06*k, 0.07*k, 8, hwuGunD)
			m.Rod(P(0.72, y, 0.7), P(1.1, y, 0.72), 0.02*k, 0.018*k, 5, hwuGunD)
		}
		if kind == 1 {
			m.Box(tx-0.4*k, -0.3*k, tz+0.3*k, tx+0.1*k, 0.3*k, tz+0.36*k, body.Scale(0.9), body)
			for _, d := range []float64{-1, 1} {
				m.Box(-0.95*k, d*0.42*k-0.03*k, 0.3*k, 0.7*k, d*0.42*k+0.03*k, 0.55*k, body.Scale(0.88), body.Scale(0.95))
			}
		}
	}
}

func hwuStomper(m *Mesh, c *SFCtx) {
	body, dk := hwuOlive, hwuGunD
	bz := 1.05
	for i, d := range []float64{-1, 1} {
		ph := c.Walk * 0.35
		if i == 1 {
			ph = -ph
		}
		hip := v3(-0.05, d*0.4, bz)
		knee := v3(-0.42+math.Sin(ph)*0.15, d*0.46, 0.62)
		ank := v3(0.0+math.Sin(ph)*0.3, d*0.46, 0.14)
		m.Begin(1)
		hwuBeam(m, hip, knee, 0.26, 0.28, dk, dk.Scale(1.2))
		hwuBeam(m, lerp3(hip, knee, 0.1).Add(v3(0.06, d*0.04, 0.05)), lerp3(hip, knee, 0.85).Add(v3(0.08, d*0.04, 0.05)), 0.32, 0.2, body, body.Scale(1.12))
		hwuBeam(m, knee, ank, 0.2, 0.2, dk.Scale(1.1), dk.Scale(1.3))
		hwuBeam(m, lerp3(knee, ank, 0.1).Add(v3(0.06, 0, 0)), lerp3(knee, ank, 0.6).Add(v3(0.06, 0, 0)), 0.18, 0.08, body.Scale(0.95), body.Scale(1.05))
		m.Sphere(knee.X, knee.Y, knee.Z, 0.13, 8, body.Scale(0.9))
		for _, t := range []float64{-1, 1} {
			m.OBox(ank.Add(v3(0.16, t*0.08, -0.08)), v3(1, t*0.25, 0), 0.18, 0.05, 0.05, dk, dk.Scale(1.2))
		}
		m.OBox(ank.Add(v3(-0.14, 0, -0.08)), v3(1, 0, 0), 0.1, 0.06, 0.05, dk, dk.Scale(1.2))
	}
	m.Begin(2)
	m.OBox(v3(-0.05, 0, bz), v3(1, 0, 0), 0.22, 0.34, 0.12, dk, dk.Scale(1.15))
	m.Loft([]float64{-0.6, -0.45, 0.35, 0.62}, [][][2]float64{secOct(0.72, 0.5, bz+0.1, 0.08), secOct(0.9, 0.68, bz+0.05, 0.12), secOct(0.9, 0.68, bz+0.05, 0.12), secOct(0.6, 0.42, bz+0.15, 0.08)}, body, true)
	m.SetMat(MatGlass)
	m.Ellipsoid(v3(0.12, 0, bz+0.55), v3(0.48, 0, bz+0.45), 0.2, 10, hexc(0x34505e))
	m.SetMat(MatMetal)
	m.Begin(3)
	for _, d := range []float64{-1, 1} {
		m.Face(c.PC, v3(-0.38, d*0.381, bz+0.25), v3(0.2, d*0.381, bz+0.25), v3(0.2, d*0.381, bz+0.45), v3(-0.38, d*0.381, bz+0.45))
	}
	m.Box(-0.65, -0.25, bz+0.2, -0.5, 0.25, bz+0.55, dk, dk.Scale(1.1))
	m.Begin(4)
	sh := v3(0, 0.48, bz+0.45)
	m.Sphere(sh.X, sh.Y, sh.Z, 0.13, 8, body.Scale(0.95))
	g0 := sh.Add(v3(0.1, 0.05, -0.18))
	m.OBox(g0.Add(v3(0.15, 0, 0)), v3(1, 0, 0), 0.22, 0.1, 0.1, dk, dk.Scale(1.15))
	spin := float64(c.Frame) * 0.8
	for i := 0; i < 4; i++ {
		a := spin + float64(i)*math.Pi/2
		m.Rod(g0.Add(v3(0.35, math.Cos(a)*0.04, math.Sin(a)*0.04)), g0.Add(v3(0.75, math.Cos(a)*0.04, math.Sin(a)*0.04)), 0.02, 0.02, 5, hexc(0x222426))
	}
	if c.Fight && c.Atk > 0.5 {
		m.GlowDot(hexc(0xffe8a0), g0.Add(v3(0.8, 0, 0)), 0.08)
	}
	pod := v3(-0.1, -0.5, bz+0.62)
	m.Rod(v3(-0.1, -0.35, bz+0.45), pod, 0.05, 0.05, 6, dk)
	m.OBox(pod, v3(1, 0, 0), 0.24, 0.14, 0.13, body.Scale(1.05), body.Scale(1.15))
	for i := 0; i < 3; i++ {
		for j := 0; j < 2; j++ {
			p := pod.Add(v3(0.245, (float64(i)-1)*0.085, (float64(j)-0.5)*0.11))
			m.Face(hexc(0x1a1a1a), p.Add(v3(0, -0.03, -0.03)), p.Add(v3(0, 0.03, -0.03)), p.Add(v3(0, 0.03, 0.03)), p.Add(v3(0, -0.03, 0.03)))
		}
	}
}

var (
	sfHDUnit = map[string]func(m *Mesh, c *SFCtx){}
)

func sfHDAdd(faction string, units []string, blds ...BKind) {
	s := sfHDSamples[faction]
	if s == nil {
		s = &HDSample{}
		sfHDSamples[faction] = s
	}
	s.Units = append(s.Units, units...)
	s.Blds = append(s.Blds, blds...)
}

func araHouse(m *Mesh, st *araSt) {
	m.ZBuf = true
	z0 := araGround(m, st, 0.9)
	cx, cy, hx, hy, h1 := 0.88, 0.98, 0.42, 0.6, 0.42
	zt := araBoxF(m, st, cx, cy, hx, hy, z0, h1, true)
	fx := araFace(st, cx, cy, hx, hy, z0, h1, 0)
	fy := araFace(st, cx, cy, hx, hy, z0, h1, 1)
	araDoor(m, st, fx, -0.2, 0.22, 0.3)
	araWin(m, st, fx, 0.32, h1*0.55, 0.2, 0.1)
	araWinRow(m, st, fy, -0.3, 0.3, h1*0.58, 2, 0.16, 0.1)
	ux, uy, uhx, uhy, h2 := 1.1, 0.78, 0.56, 0.28, 0.36
	zu := araBoxF(m, st, ux, uy, uhx, uhy, zt, h2, false)
	ux2 := araFace(st, ux, uy, uhx, uhy, zt, h2, 0)
	uy2 := araFace(st, ux, uy, uhx, uhy, zt, h2, 1)
	araWin(m, st, ux2, 0, h2*0.55, 0.26, 0.1)
	araDoor(m, st, uy2, 0.3, 0.18, 0.28)
	araWinRow(m, st, uy2, -0.5, 0.1, h2*0.58, 2, 0.16, 0.09)
	m.SetMat(MatMetal)
	for _, y := range []float64{uy - uhy + 0.06, uy + uhy - 0.06} {
		m.BevelBox(araW().At(ux+uhx-0.07, y, (z0+zt)/2), 0.03, 0.03, (zt-z0)/2, 0.008, st.Trim, st.Trim)
	}
	m.SetMat(MatPaint)
	ry0 := uy + uhy + 0.03
	ry1 := cy + hy - 0.05
	rx0, rx1 := cx-hx+0.08, cx+hx-0.06
	araFence(m, st, v3(rx1, ry0, zt), v3(rx1, ry1, zt), 0.14)
	araFence(m, st, v3(rx1, ry1, zt), v3(rx0+0.25, ry1, zt), 0.14)
	sy := cy + hy + 0.11
	n := 6
	for i := 0; i < n; i++ {
		t := (float64(i) + 0.5) / float64(n)
		x := 1.5 - t*0.72
		z := z0 + (zt-z0)*t
		m.BevelBox(araW().At(x, sy, z-0.03), 0.07, 0.1, 0.03, 0.008, st.Trim.Scale(1.1), st.Trim.Scale(1.2))
	}
	m.Extrude(Frame{v3(0, sy, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{1.56, z0}, {1.5, z0}, {0.78, zt - 0.06}, {0.78, zt}}, -0.02, 0.02, 0.005, st.Metal, st.Metal)
	m.SetMat(MatMetal)
	m.Tube(v3(1.56, sy+0.1, z0+0.18), v3(0.78, sy+0.1, zt+0.18), 0.008, 4, st.Trim)
	m.Tube(v3(1.56, sy+0.1, z0), v3(1.56, sy+0.1, z0+0.18), 0.008, 4, st.Trim)
	m.SetMat(MatPaint)
	araTank(m, st, v3(ux-0.25, uy, zu), 0.1, 0.22)
	araMast(m, st, v3(ux+0.25, uy-0.12, zu), 0.36+0.04*st.Age)
	if st.A >= 1 {
		araLamp(m, st, v3(ux+uhx-0.06, uy+uhy-0.04, zu+0.02))
	}
	if st.A >= 2 {
		araDish(m, st, v3(ux+0.05, uy+0.1, zu), 0.08, 0.1, v3(0.7, 0.6, 0.5))
	}
	araCrates(m, st, v3(1.72, 0.32, z0))
}

func araOre(m *Mesh, st *araSt) {
	m.ZBuf = true
	z0 := araGround(m, st, 0.92)
	W := araW()
	tx, ty, thx, thy, th := 0.58, 0.6, 0.28, 0.28, 0.95+0.05*st.Age
	zt := araBoxF(m, st, tx, ty, thx, thy, z0, th, true)
	ftx := araFace(st, tx, ty, thx, thy, z0, th, 0)
	fty := araFace(st, tx, ty, thx, thy, z0, th, 1)
	araWin(m, st, ftx, 0, th*0.75, 0.22, 0.07)
	araEmblem(m, st, fty, 0, th*0.6, 0.11)
	araGlowLine(m, st, fty, -0.2, 0.2, th*0.35, 0.025)
	hc := ternRGB(st.F == 0 || st.F == 3 || st.F == 5, xsaYellow.Scale(0.9), st.Metal.Scale(1.15))
	m.SetMat(MatMetal)
	m.LoftF(Frame{v3(tx, ty, zt), v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}, []float64{0, 0.08, 0.28}, [][][2]float64{secOctC(0.3, 0.3, 0.05), secOctC(0.34, 0.34, 0.06), secOctC(0.56, 0.56, 0.1)}, hc, true)
	m.SetMat(MatPaint)
	cx, cy, chx, chy, ch := 1.02, 0.52, 0.2, 0.3, 0.36
	araBoxF(m, st, cx, cy, chx, chy, z0, ch, true)
	fcx := araFace(st, cx, cy, chx, chy, z0, ch, 0)
	araDoor(m, st, fcx, 0.08, 0.2, 0.28)
	araWin(m, st, araFace(st, cx, cy, chx, chy, z0, ch, 1), 0, ch*0.6, 0.16, 0.08)
	hp := v3(1.5, 1.45, z0)
	m.SetMat(MatMetal)
	for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.Tube(hp.Add(v3(q[0]*0.13, q[1]*0.13, 0)), hp.Add(v3(q[0]*0.13, q[1]*0.13, 0.34)), 0.014, 4, st.Metal.Scale(0.7))
	}
	m.LoftF(Frame{hp.Add(v3(0, 0, 0.22)), v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}, []float64{0, 0.3}, [][][2]float64{secOctC(0.1, 0.1, 0.02), secOctC(0.42, 0.42, 0.06)}, hc, true)
	m.SetMat(MatPaint)
	a := hp.Add(v3(-0.08, -0.1, 0.18))
	b := v3(tx+0.12, ty+0.12, zt+0.12)
	cf := FrameAlong(a, b, v3(0, 0, 1))
	cl := b.Sub(a).Len()
	m.SetMat(MatMetal)
	m.BevelBox(cf.At(cl/2, 0, 0), cl/2, 0.075, 0.03, 0.01, st.Metal, hexc(0x2a2a2c))
	for _, d := range []float64{-1, 1} {
		m.Tube(cf.P(0, d*0.08, 0.06), cf.P(cl, d*0.08, 0.06), 0.008, 4, st.Trim)
	}
	m.SetMat(MatPaint)
	for _, t := range []float64{0.35, 0.7} {
		q := cf.P(cl*t, 0, -0.03)
		m.SetMat(MatMetal)
		for _, d := range []float64{-1, 1} {
			m.Tube(q.Add(cf.Y.Mul(d*0.07)), v3(q.X, q.Y, z0).Add(cf.Y.Mul(d*0.12)), 0.012, 4, st.Metal.Scale(0.75))
		}
		m.SetMat(MatPaint)
	}
	for i := 0; i < 5; i++ {
		q := cf.P(cl*(0.12+0.18*float64(i)), 0, 0.045)
		m.SetMat(MatRock)
		m.rock(q.X, q.Y, q.Z, 0.035, 0.03, float64(i), 5, hexc(0x8a8680), i+21)
	}
	for i := 0; i < 6; i++ {
		an := float64(i) * 2.1
		r := 0.12 - 0.012*float64(i)
		m.rock(1.62+0.18*math.Cos(an)*float64(i%3)/2, 0.85+0.18*math.Sin(an)*float64(i%3)/2, z0, r, r*1.1, an, 6, hexc(0x8a8680).Scale(0.9+0.06*float64(i%3)), i+31)
	}
	m.SetMat(MatPaint)
	araRails(m, v3(1.2, 1.85, z0), v3(1.85, 1.85, z0), 0.12)
	m.BevelBox(W.At(1.5, 1.85, z0+0.1), 0.12, 0.09, 0.06, 0.015, st.Metal.Scale(0.8), st.Metal)
	m.SetMat(MatRock)
	m.rock(1.5, 1.85, z0+0.15, 0.08, 0.06, 0.3, 5, hexc(0x7a7670), 41)
	m.SetMat(MatPaint)
	cp := v3(0.52, 1.42, z0)
	m.LatheAxis(cp, v3(0, 0, 1), 0.12, [][2]float64{{0, 0.24}, {0.6, 0.22}, {1, 0.19}}, 8, st.Trim, true)
	gh := 0.42 + 0.04*st.Age
	cr := ternRGB(st.F == 2, hexc(0xff5040), hexc(0x60b8ff))
	xscCrystal(m, cp.Add(v3(0, 0, 0.12)), gh*0.85, cr)
	m.SetMat(MatGlass)
	k0 := len(m.cur.F)
	m.LatheAxis(cp.Add(v3(0, 0, 0.12)), v3(0, 0, 1), gh, [][2]float64{{0, 0.17}, {0.85, 0.17}, {1, 0.1}}, 10, hexc(0x9ab8d0), true)
	for i := k0; i < len(m.cur.F); i++ {
		m.cur.F[i].Alpha = 0.4
	}
	m.SetMat(MatPaint)
	m.LatheAxis(cp.Add(v3(0, 0, 0.12+gh)), v3(0, 0, 1), 0.05, [][2]float64{{0, 0.12}, {1, 0.08}}, 8, st.Trim, true)
	for _, d := range []float64{-1, 1} {
		m.SetMat(MatMetal)
		m.Tube(cp.Add(v3(0.2, d*0.08, 0.12)), cp.Add(v3(0.12, d*0.05, 0.12+gh)), 0.012, 4, st.Metal)
		m.SetMat(MatPaint)
	}
	araLamp(m, st, v3(tx+thx-0.06, ty+thy-0.06, zt+0.32))
}

func araSilo(m *Mesh, st *araSt, p V3, r, h float64) {
	up := v3(0, 0, 1)
	col := ternRGB(st.G == 0, st.Wall, ternRGB(st.F == 5, st.Wall2, st.Wall))
	m.SetMat(araMat(st))
	m.LatheAxis(p, up, h, [][2]float64{{0, r * 1.05}, {0.04, r}, {1, r}}, 12, col, false)
	m.SetMat(MatPaint)
	for i, t := range []float64{0.15, 0.5, 0.85} {
		bc := ternRGB(i == 1, st.Band, st.Trim)
		if st.F == 2 && i == 1 {
			bc = xsaRed
		}
		k0 := len(m.cur.F)
		m.LatheAxis(p.Add(v3(0, 0, h*t)), up, 0.035, [][2]float64{{0, r + 0.008}, {1, r + 0.008}}, 12, bc, false)
		if st.F == 2 && i == 1 {
			for j := k0; j < len(m.cur.F); j++ {
				m.cur.F[j].Glow = true
			}
		}
	}
	rc := ternRGB(st.F == 5, hexc(0x6a6a48), st.Roof)
	m.LatheAxis(p.Add(v3(0, 0, h)), up, r*0.75, [][2]float64{{0, r * 1.08}, {0.12, r * 1.04}, {1, r * 0.16}}, 12, rc, true)
	m.LatheAxis(p.Add(v3(0, 0, h+r*0.72)), up, r*0.18, [][2]float64{{0, r * 0.22}, {0.5, r * 0.26}, {1, r * 0.1}}, 8, st.Trim, true)
	m.SetMat(MatMetal)
	d := v3(0.72, 0.7, 0).Norm()
	for _, s := range []float64{-1, 1} {
		q := p.Add(d.Mul(r + 0.02)).Add(v3(-d.Y, d.X, 0).Mul(s * 0.03))
		m.Tube(q, q.Add(v3(0, 0, h*0.98)), 0.006, 4, st.Trim)
	}
	m.SetMat(MatPaint)
}

func araFood(m *Mesh, st *araSt) {
	m.ZBuf = true
	z0 := araGround(m, st, 0.92)
	W := araW()
	type silo struct{ x, y, r, h float64 }
	ss := []silo{{0.48, 0.55, 0.27, 1.05 + 0.06*st.Age}, {1.05, 0.42, 0.22, 0.86 + 0.05*st.Age}, {0.42, 1.12, 0.22, 0.8 + 0.05*st.Age}}
	for _, s := range ss {
		araSilo(m, st, v3(s.x, s.y, z0), s.r, s.h)
	}
	ep := v3(0.86, 0.86, z0)
	eh := 1.42 + 0.08*st.Age
	m.SetMat(araMat(st))
	m.BevelBox(W.At(ep.X, ep.Y, z0+eh/2), 0.07, 0.07, eh/2, 0.015, st.Wall2, st.Wall2)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(ep.X, ep.Y, z0+eh+0.06), 0.13, 0.1, 0.07, 0.02, st.Trim.Scale(1.05), st.Roof)
	araGlowLine(m, st, xsbWallF(v3(ep.X+0.071, ep.Y, z0), v3(1, 0, 0)), -0.05, 0.05, eh*0.7, 0.03)
	m.SetMat(MatMetal)
	for _, s := range ss {
		top := v3(s.x, s.y, z0+s.h+s.r*0.55)
		m.Tube(v3(ep.X, ep.Y, z0+eh+0.02), top, 0.022, 6, st.Metal)
	}
	m.SetMat(MatPaint)
	araLamp(m, st, v3(ep.X, ep.Y, z0+eh+0.15))
	cx, cy, hx, hy, h := 1.38, 1.3, 0.42, 0.42, 0.42
	zt := araBoxF(m, st, cx, cy, hx, hy, z0, h, false)
	fx := araFace(st, cx, cy, hx, hy, z0, h, 0)
	fy := araFace(st, cx, cy, hx, hy, z0, h, 1)
	araBigDoor(m, st, fx, 0, 0.46, 0.3, 0.4)
	m.BevelBox(fx.At(0, 0.12, 0.38), 0.32, 0.12, 0.012, 0.006, st.Trim, st.Roof)
	araWinRow(m, st, fy, -0.25, 0.25, h*0.58, 2, 0.16, 0.1)
	araEmblem(m, st, fx, 0.36, h*0.62, 0.09)
	if st.A >= 1 {
		araVent(m, st, v3(cx-0.1, cy+0.1, zt), 0.12, 0.1)
	}
	for i, q := range [][2]float64{{1.85, 0.45}, {1.85, 0.68}, {1.68, 0.56}} {
		p := v3(q[0], q[1], z0)
		m.SetMat(MatPlank)
		m.BevelBox(W.At(p.X, p.Y, p.Z+0.05), 0.08, 0.07, 0.05, 0.01, hexc(0x8a6a44), hexc(0x9a7a50))
		m.SetMat(MatLeaf)
		m.rock(p.X, p.Y, p.Z+0.09, 0.065, 0.05, float64(i), 6, ternRGB(i == 1, hexc(0xc89a30), hexc(0x4a7a2a)), 61+i)
	}
	m.SetMat(MatPaint)
}

func araMech(m *Mesh, st *araSt) {
	m.ZBuf = true
	z0 := araGround(m, st, 0.95)
	W := araW()
	cx, cy, hx, hy := 1.25, 1.05, 0.98, 0.9
	h := 0.78 + 0.06*st.Age
	zt := araBoxF(m, st, cx, cy, hx, hy, z0, h, true)
	in := araIn(st, hx, hy, h)
	fx := araFace(st, cx, cy, hx, hy, z0, h, 0)
	fy := araFace(st, cx, cy, hx, hy, z0, h, 1)
	araSaw(m, st, cx-hx+in+0.05, cx+hx-in-0.08, cy-hy+in+0.06, cy+hy-in-0.06, zt-0.01, 3, 0.3+0.03*st.Age)
	araBigDoor(m, st, fx, -0.05, 1.0, 0.62, 0.55)
	m.SetMat(MatMetal)
	for _, y := range []float64{-0.2, 0.15} {
		p := fx.P(y-0.05, -0.18, 0.02)
		m.BevelBox(Frame{p.Add(v3(0, 0, 0.18)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.03, 0.03, 0.18, 0.01, hexc(0x6a6e74), hexc(0x6a6e74))
		m.BevelBox(Frame{p.Add(v3(0.04, 0, 0.02)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.08, 0.05, 0.02, 0.008, hexc(0x5a5e64), hexc(0x5a5e64))
	}
	m.SetMat(MatPaint)
	for _, d := range []float64{-1, 1} {
		araBanner(m, st, fx, -0.05+d*0.72, h-0.05, 0.16, 0.36)
	}
	araEmblem(m, st, fy, -0.4, h*0.6, 0.17)
	araWinRow(m, st, fy, 0.0, 0.8, h*0.62, 2, 0.26, 0.08)
	araDoor(m, st, fy, 0.55, 0.22, 0.32)
	araMast(m, st, v3(cx-hx+0.2, cy-hy+0.2, zt), 0.5+0.06*st.Age)
	sp := v3(1.15, 2.42, z0)
	sh := 1.3 + 0.08*st.Age
	ith := ternRGB(st.F == 0 || st.F == 3, xsaYellow.Scale(0.85), st.Metal.Scale(1.1))
	if st.F == 5 {
		ith = st.Band
	}
	m.SetMat(MatMetal)
	for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.BevelBox(W.At(sp.X+q[0]*0.42, sp.Y+q[1]*0.3, z0+sh/2), 0.025, 0.025, sh/2, 0.008, ith, ith)
	}
	for _, z := range []float64{0.55, 1.0} {
		for _, d := range []float64{-1, 1} {
			m.BevelBox(W.At(sp.X, sp.Y+d*0.3, z0+z), 0.44, 0.02, 0.02, 0.006, ith, ith)
		}
		m.SetMat(MatGrate)
		m.BevelBox(W.At(sp.X-0.3, sp.Y, z0+z), 0.12, 0.3, 0.012, 0.004, st.Metal, st.Metal.Scale(0.8))
		m.SetMat(MatMetal)
	}
	m.BevelBox(W.At(sp.X, sp.Y, z0+sh+0.03), 0.46, 0.34, 0.03, 0.01, ith, ith)
	m.BevelBox(W.At(sp.X+0.05, sp.Y, z0+sh-0.02), 0.06, 0.06, 0.04, 0.01, st.Dark, st.Dark)
	m.Tube(v3(sp.X+0.05, sp.Y, z0+sh-0.06), v3(sp.X+0.05, sp.Y, z0+1.02), 0.005, 4, hs1Gun)
	m.SetMat(MatPaint)
	araWalker(m, st, sp.Add(v3(0.05, 0, 0)), 1.0+0.05*st.Age, 0.3)
	araLamp(m, st, v3(sp.X+0.42, sp.Y+0.3, z0+sh+0.08))
	araSpeeder(m, st, v3(2.6, 0.75, z0), 0.55, 0.4)
	if st.A >= 2 {
		araSpeeder(m, st, v3(2.65, 1.45, z0), 0.55, -0.2)
	}
}

func araWar(m *Mesh, st *araSt) {
	m.ZBuf = true
	z0 := araGround(m, st, 0.95)
	W := araW()
	dp := v3(0.95, 1.0, z0)
	dr := 0.8
	dh := 0.58 + 0.04*st.Age
	zt := araPrism(m, st, dp, dr, dh, 6, 0.86)
	f0 := araPrismFace(dp, dr, dh, 6, 0.86, 0)
	f1 := araPrismFace(dp, dr, dh, 6, 0.86, 1)
	f5 := araPrismFace(dp, dr, dh, 6, 0.86, 5)
	araDoor(m, st, f0, 0, 0.28, 0.36)
	araWin(m, st, f5, 0, dh*0.6, 0.3, 0.07)
	araWin(m, st, f1, 0.12, dh*0.6, 0.22, 0.07)
	araEmblem(m, st, f1, -0.2, dh*0.5, 0.13)
	up := v3(0, 0, 1)
	ch := 1.05 + 0.1*st.Age
	m.SetMat(MatMetal)
	cc := ternRGB(st.F == 2, hexc(0x2a2c32), st.Metal.Scale(0.85))
	m.LatheAxis(v3(dp.X-0.1, dp.Y-0.1, zt), up, ch, [][2]float64{{0, 0.38}, {0.25, 0.3}, {0.9, 0.12}, {1, 0.14}}, 8, cc, true)
	m.LatheAxis(v3(dp.X-0.1, dp.Y-0.1, zt+ch*0.55), up, 0.05, [][2]float64{{0, 0.205}, {1, 0.2}}, 8, st.Band, false)
	m.SetMat(MatFlat)
	m.LatheAxis(v3(dp.X-0.1, dp.Y-0.1, zt+ch-0.004), up, 0.008, [][2]float64{{0, 0.11}, {1, 0.11}}, 8, xsaBlk, true)
	m.SetMat(MatPaint)
	fp := v3(dp.X-0.1, dp.Y-0.1, zt+0.08)
	for _, a := range []float64{0.2, 0.75, 1.3} {
		n := v3(math.Cos(a), math.Sin(a), 0)
		q := fp.Add(n.Mul(0.375))
		t := v3(-n.Y, n.X, 0)
		m.Glow(hexc(0xff8a30), q.Add(t.Mul(-0.07)), q.Add(t.Mul(0.07)), q.Add(t.Mul(0.06)).Add(v3(0, 0, 0.1)), q.Add(t.Mul(-0.06)).Add(v3(0, 0, 0.1)))
	}
	bf := Frame{v3(2.55, 0.62, z0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
	m.SetMat(ternMat(st.G == 0, MatFerro, MatGround))
	bc := ternRGB(st.G == 0, st.Wall2.Scale(0.9), hexc(0x8a7458))
	m.Extrude(bf, [][2]float64{{-0.5, 0}, {0.5, 0}, {0.45, 0.42}, {-0.45, 0.42}}, -0.2, 0.14, 0.03, bc, bc.Scale(1.06))
	m.SetMat(MatPaint)
	for i, a := range []float64{-0.3, 0.0, 0.3} {
		q := v3(2.55-0.205, 0.62+a, z0+0.24+0.03*float64(i%2))
		m.LatheAxis(q, v3(-1, 0, 0), 0.02, [][2]float64{{0, 0.1}, {1, 0.1}}, 10, hexc(0xe8e4d8), true)
		m.LatheAxis(q.Add(v3(-0.02, 0, 0)), v3(-1, 0, 0), 0.006, [][2]float64{{0, 0.06}, {1, 0.06}}, 10, hexc(0xc83020), true)
		m.LatheAxis(q.Add(v3(-0.026, 0, 0)), v3(-1, 0, 0), 0.004, [][2]float64{{0, 0.025}, {1, 0.025}}, 8, hexc(0xe8e4d8), true)
	}
	gp := v3(1.95, 1.55, z0)
	m.BevelBox(W.At(gp.X, gp.Y, z0+0.07), 0.2, 0.2, 0.07, 0.02, st.Trim, st.Wall2)
	m.SetMat(MatMetal)
	m.LatheAxis(gp.Add(v3(0, 0, 0.14)), up, 0.08, [][2]float64{{0, 0.13}, {1, 0.11}}, 8, st.Metal, true)
	m.SetMat(MatPaint)
	gf := W.At(gp.X, gp.Y, z0+0.28).Yaw(-1.05)
	m.Extrude(gf, [][2]float64{{-0.14, -0.06}, {0.1, -0.06}, {0.16, 0.0}, {0.1, 0.07}, {-0.14, 0.07}}, -0.1, 0.1, 0.015, st.Wall2, st.Wall2)
	m.SetMat(MatMetal)
	m.Tube(gf.P(0.12, 0, 0.01), gf.P(0.62, 0, 0.03), 0.03, 8, hs1Gun)
	m.Tube(gf.P(0.52, 0, 0.026), gf.P(0.64, 0, 0.03), 0.042, 8, hs1Gun.Scale(1.2))
	m.SetMat(MatPaint)
	araCrates(m, st, v3(2.45, 1.45, z0))
	rp := v3(1.15, 2.35, z0)
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.Tube(rp.Add(v3(d*0.38, -0.12, 0)), rp.Add(v3(d*0.38, 0, 0.45)), 0.014, 4, st.Metal.Scale(0.7))
		m.Tube(rp.Add(v3(d*0.38, 0.12, 0)), rp.Add(v3(d*0.38, 0, 0.45)), 0.014, 4, st.Metal.Scale(0.7))
	}
	m.Tube(rp.Add(v3(-0.4, 0, 0.45)), rp.Add(v3(0.4, 0, 0.45)), 0.014, 4, st.Metal.Scale(0.7))
	m.SetMat(MatPaint)
	pl := ternRGB(st.G == 0, st.Wall.Scale(0.9), st.Metal.Scale(1.15))
	for i := 0; i < 4; i++ {
		x := -0.28 + 0.19*float64(i)
		m.BevelBox(W.At(rp.X+x, rp.Y+0.1, z0+0.2).Roll(-0.28), 0.08, 0.018, 0.2, 0.008, pl.Scale(0.95+0.03*float64(i%2)), pl)
	}
	for i := 0; i < 3; i++ {
		m.BevelBox(W.At(2.1, 2.45, z0+0.025+0.05*float64(i)).Yaw(0.15*float64(i)), 0.22, 0.16, 0.022, 0.008, pl.Scale(0.9), pl)
	}
	if st.A >= 1 {
		araMast(m, st, v3(dp.X+0.3, dp.Y-0.35, zt), 0.45)
	}
}

func araResearch(m *Mesh, st *araSt) {
	m.ZBuf = true
	z0 := araGround(m, st, 0.95)
	W := araW()
	cx, cy, hx, hy := 0.72, 1.2, 0.46, 0.95
	h := 0.52 + 0.04*st.Age
	zt := araBox(m, st, cx, cy, hx, hy, z0, h)
	fx := araFace(st, cx, cy, hx, hy, z0, h, 0)
	fy := araFace(st, cx, cy, hx, hy, z0, h, 1)
	araWinRow(m, st, fx, -0.8, 0.1, h*0.72, 3, 0.2, 0.08)
	araWinRow(m, st, fx, -0.8, 0.1, h*0.38, 3, 0.2, 0.08)
	araDoor(m, st, fx, 0.5, 0.24, 0.34)
	araWin(m, st, fy, 0, h*0.6, 0.3, 0.09)
	araEmblem(m, st, fy, -0.28, h*0.55, 0.12)
	for i, y := range []float64{cy - 0.65, cy - 0.15, cy + 0.35} {
		mp := v3(cx-0.22, y, zt)
		mh := 0.6 + 0.12*float64(i%2) + 0.05*st.Age
		araMast(m, st, mp, mh)
		m.SetMat(MatMetal)
		for _, z := range []float64{0.3, 0.48} {
			m.Tube(mp.Add(v3(0, -0.1, mh*z/0.6)), mp.Add(v3(0, 0.1, mh*z/0.6)), 0.007, 4, st.Metal)
		}
		m.SetMat(MatPaint)
	}
	op := v3(1.45, 2.3, z0)
	or := 0.42
	oh := 0.5 + 0.04*st.Age
	ot := araDrum(m, st, op, or, oh)
	araWin(m, st, araDrumFace(st, op, or, 0.3), 0, oh*0.6, 0.18, 0.08)
	araDoor(m, st, araDrumFace(st, op, or, 1.1), 0, 0.2, 0.3)
	dc := v3(op.X, op.Y, ot)
	dr := or * ternF(st.G == 0, 0.86, 0.97)
	araDome(m, st, dc, dr, dr*0.9)
	sa := 0.55
	sd := v3(math.Cos(sa), math.Sin(sa), 0)
	m.SetMat(MatFlat)
	for i := 0; i < 4; i++ {
		t0, t1 := float64(i)/4, float64(i+1)/4
		r0, r1 := dr*math.Cos(t0*1.2)+0.012, dr*math.Cos(t1*1.2)+0.012
		z0s, z1s := dr*0.9*math.Sin(t0*1.2), dr*0.9*math.Sin(t1*1.2)
		side := v3(-sd.Y, sd.X, 0).Mul(0.07)
		a, b := dc.Add(sd.Mul(r0)).Add(v3(0, 0, z0s)), dc.Add(sd.Mul(r1)).Add(v3(0, 0, z1s))
		m.Face(xsaBlk, a.Sub(side), a.Add(side), b.Add(side), b.Sub(side))
	}
	m.SetMat(MatMetal)
	ta := dc.Add(v3(0, 0, dr*0.45))
	tb := ta.Add(sd.Mul(dr * 0.95)).Add(v3(0, 0, dr*0.7))
	m.Tube(ta, tb, 0.06, 8, st.Metal.Scale(1.1))
	m.Tube(tb.Sub(tb.Sub(ta).Norm().Mul(0.08)), tb, 0.075, 8, st.Dark)
	m.SetMat(MatPaint)
	dp := v3(2.2, 0.85, z0)
	m.BevelBox(W.At(dp.X, dp.Y, z0+0.06), 0.28, 0.28, 0.06, 0.02, st.Trim, ternRGB(st.G == 0, st.Wall2, st.Wall))
	ds := 0.62 + 0.05*st.Age
	araDish(m, st, dp.Add(v3(0, 0, 0.12)), 0.42, ds, v3(0.45, 0.3, 0.84))
	m.SetMat(MatMetal)
	for _, a := range []float64{0.6, 2.7, 4.8} {
		q := dp.Add(v3(math.Cos(a)*0.24, math.Sin(a)*0.24, 0.12))
		m.Tube(q, dp.Add(v3(0, 0, 0.5)), 0.016, 4, st.Metal.Scale(0.8))
	}
	m.SetMat(MatPaint)
	if st.A >= 2 {
		a := v3(cx+hx-0.05, cy+hy-0.25, z0+0.2)
		b := v3(op.X-or*0.8, op.Y-0.1, z0+0.2)
		f := FrameAlong(a, b, v3(0, 0, 1))
		l := b.Sub(a).Len()
		m.SetMat(MatGlass)
		k0 := len(m.cur.F)
		m.BevelBox(f.At(l/2, 0, 0), l/2, 0.1, 0.11, 0.05, hexc(0x9ab8d0), hexc(0xb0c8e0))
		for i := k0; i < len(m.cur.F); i++ {
			m.cur.F[i].Alpha = 0.55
		}
		m.SetMat(MatPaint)
		m.BevelBox(f.At(l/2, 0, -0.115), l/2, 0.11, 0.015, 0.006, st.Trim, st.Trim)
	}
	araLamp(m, st, v3(cx+hx-0.08, cy-hy+0.08, zt+0.02))
}

func araHeavy(m *Mesh, st *araSt) {
	m.ZBuf = true
	z0 := araGround(m, st, 0.97)
	W := araW()
	cx, cy, hx, hy := 1.95, 0.95, 1.72, 0.72
	h := 1.1 + 0.08*st.Age
	zt := araBoxF(m, st, cx, cy, hx, hy, z0, h, true)
	in := araIn(st, hx, hy, h)
	fx := araFace(st, cx, cy, hx, hy, z0, h, 0)
	fy := araFace(st, cx, cy, hx, hy, z0, h, 1)
	rh := 0.3
	m.SetMat(araMat(st))
	m.BevelBox(W.At(cx+0.2, cy, zt+rh/2), hx-in-0.55, 0.26, rh/2, 0.02, st.Wall2, st.Roof)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(cx+0.2, cy, zt+rh+0.015), hx-in-0.5, 0.3, 0.018, 0.008, st.Trim, st.Trim)
	gl := ternRGB(st.F == 2, xsaRed.Scale(0.75), st.Win.Scale(0.8))
	for _, d := range []float64{-1, 1} {
		y := cy + d*0.262
		m.Glow(gl, v3(cx+0.2-(hx-in-0.6), y, zt+rh*0.35), v3(cx+0.2+(hx-in-0.6), y, zt+rh*0.35), v3(cx+0.2+(hx-in-0.6), y, zt+rh*0.75), v3(cx+0.2-(hx-in-0.6), y, zt+rh*0.75))
	}
	da := cx - 2.45
	araBigDoor(m, st, fy, da, 1.15, 0.85, 0.7)
	araWinRow(m, st, fy, 0.35, 1.5, h*0.62, 3, 0.26, 0.08)
	araWinRow(m, st, fy, -1.5, -1.1, h*0.62, 1, 0.26, 0.08)
	araEmblem(m, st, fy, 0.9, h*0.3, 0.17)
	araWin(m, st, fx, 0, h*0.68, 0.7, 0.08)
	araDoor(m, st, fx, 0.25, 0.24, 0.36)
	araBanner(m, st, fx, -0.3, h-0.06, 0.16, 0.4)
	for _, d := range []float64{-1, 1} {
		araBanner(m, st, fy, da+d*0.82, h-0.08, 0.18, 0.42)
	}
	for i, x := range []float64{0.6, 1.05} {
		araStack(m, st, v3(x, cy-0.25, zt), 0.14, 1.3+0.25*float64(i)+0.1*st.Age)
		araLamp(m, st, v3(x, cy-0.25, zt+1.32+0.25*float64(i)+0.1*st.Age))
	}
	araVent(m, st, v3(cx+1.2, cy-0.35, zt), 0.18, 0.12)
	araRails(m, v3(2.45, cy+hy+0.02, z0), v3(2.45, 3.85, z0), 0.34)
	m.BevelBox(W.At(2.45, 2.7, z0+0.06), 0.3, 0.42, 0.04, 0.012, st.Metal.Scale(0.7), st.Metal.Scale(0.8))
	araArtillery(m, st, v3(2.45, 2.7, z0+0.09), 1.05, math.Pi/2, 0.45)
	cc := ternRGB(st.F == 0 || st.F == 3, xsaYellow.Scale(0.85), st.Metal.Scale(1.15))
	if st.F == 5 {
		cc = st.Band
	}
	gz := z0 + 1.45 + 0.06*st.Age
	m.SetMat(MatMetal)
	for _, x := range []float64{1.05, 3.35} {
		for _, y := range []float64{1.95, 3.7} {
			m.BevelBox(W.At(x, y, (z0+gz)/2), 0.045, 0.045, (gz-z0)/2, 0.01, cc, cc)
			m.BevelBox(W.At(x, y, z0+0.04), 0.1, 0.1, 0.04, 0.01, st.Dark, st.Dark)
		}
		m.BevelBox(W.At(x, 2.83, gz+0.04), 0.05, 0.98, 0.045, 0.012, cc, cc)
	}
	by := 3.05
	m.BevelBox(W.At(2.2, by, gz+0.13), 1.25, 0.06, 0.05, 0.012, cc, cc)
	for _, x := range []float64{1.05, 3.35} {
		m.BevelBox(W.At(x, by, gz+0.1), 0.08, 0.1, 0.06, 0.012, st.Dark, st.Dark)
	}
	hx2 := 1.75
	m.BevelBox(W.At(hx2, by, gz+0.05), 0.1, 0.1, 0.05, 0.01, st.Dark, st.Dark)
	m.Tube(v3(hx2, by, gz), v3(hx2, by, z0+0.78), 0.005, 4, hs1Gun)
	m.Tube(v3(hx2-0.45, by, z0+0.72), v3(hx2+0.45, by, z0+0.76), 0.06, 8, hs1Gun)
	m.Tube(v3(hx2+0.3, by, z0+0.75), v3(hx2+0.5, by, z0+0.76), 0.08, 8, hs1Gun.Scale(1.2))
	m.SetMat(MatPaint)
	araLamp(m, st, v3(3.35, 1.95, gz+0.1))
	for i, p := range []V3{v3(3.65, 2.05, z0), v3(3.65, 2.6, z0)} {
		araTank(m, st, p, 0.2, 0.7-0.1*float64(i)+0.04*st.Age)
	}
	araCrates(m, st, v3(0.55, 3.45, z0))
}

func araAirbase(m *Mesh, st *araSt) {
	m.ZBuf = true
	z0 := araGround(m, st, 0.97)
	W := araW()
	cx, cy, hx, hy := 1.0, 1.35, 0.78, 1.05
	h := 0.82 + 0.05*st.Age
	zt := araBoxF(m, st, cx, cy, hx, hy, z0, h, true)
	fx := araFace(st, cx, cy, hx, hy, z0, h, 0)
	fy := araFace(st, cx, cy, hx, hy, z0, h, 1)
	dw, dh := 1.7, 0.68
	araBigDoor(m, st, fx, 0, dw, dh, 1)
	araFighter(m, st, fx.P(0.2, -0.32, 0), 0.7, 0)
	cl := 0.75
	rc := ternRGB(st.F == 5, hexc(0x6a6a48), ternRGB(st.G == 0, st.Wall2, st.Roof))
	m.SetMat(ternMat(st.F == 5, MatScrap, MatPaint))
	m.BevelBox(W.At(cx+hx+cl/2-0.15, cy, zt-0.02), cl/2+0.15, hy+0.08, 0.04, 0.015, st.Trim, rc)
	m.SetMat(MatPaint)
	if st.F == 2 {
		m.Glow(xsaRed, v3(cx+hx+cl+0.002, cy-hy, zt-0.03), v3(cx+hx+cl+0.002, cy+hy, zt-0.03), v3(cx+hx+cl+0.002, cy+hy, zt-0.01), v3(cx+hx+cl+0.002, cy-hy, zt-0.01))
	} else {
		m.SetMat(MatFlat)
		m.Face(st.Band, v3(cx+hx+cl+0.002, cy-hy, zt-0.045), v3(cx+hx+cl+0.002, cy+hy, zt-0.045), v3(cx+hx+cl+0.002, cy+hy, zt-0.005), v3(cx+hx+cl+0.002, cy-hy, zt-0.005))
		m.SetMat(MatPaint)
	}
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		y := cy + d*(hy-0.05)
		m.Tube(v3(cx+hx+cl-0.05, y, zt-0.06), v3(cx+hx+0.02, y, z0+h*0.35), 0.025, 6, st.Metal)
	}
	m.SetMat(MatPaint)
	for _, k := range []float64{-0.55, 0.0, 0.55} {
		m.GlowDot(ternRGB(st.F == 2, xsaRed, hexc(0xf0f4ff)), v3(cx+hx+cl-0.02, cy+k*hy, zt-0.07), 0.025)
	}
	araEmblem(m, st, fy, 0, h*0.55, 0.17)
	araWin(m, st, fy, -0.5, h*0.6, 0.26, 0.08)
	araWin(m, st, fy, 0.5, h*0.6, 0.26, 0.08)
	araMast(m, st, v3(cx-0.4, cy-0.7, zt), 0.45)
	araVent(m, st, v3(cx-0.3, cy+0.4, zt), 0.16, 0.12)
	araPad(m, st, 2.95, 1.05, 0.8, z0)
	araPad(m, st, 2.85, 2.95, 0.7, z0)
	araFighter(m, st, v3(2.95, 1.05, z0+0.05), 0.95, 2.4)
	if st.A >= 2 {
		araFighter(m, st, v3(2.85, 2.95, z0+0.05), 0.85, -2.5)
	}
	araCtrlTower(m, st, v3(0.62, 3.25, z0), 1.55+0.15*st.Age)
	if st.G == 0 {
		rp := v3(1.55, 3.0, z0)
		rh := 1.15
		m.SetMat(MatMetal)
		for _, x := range []float64{-0.35, 0.35} {
			m.BevelBox(W.At(rp.X+x, rp.Y, z0+rh/2), 0.035, 0.035, rh/2, 0.01, st.Metal, st.Metal)
		}
		m.BevelBox(W.At(rp.X, rp.Y, z0+rh+0.03), 0.45, 0.06, 0.035, 0.01, st.Metal, st.Metal)
		m.BevelBox(W.At(rp.X, rp.Y, z0+rh-0.04), 0.06, 0.05, 0.04, 0.01, st.Dark, st.Dark)
		m.SetMat(MatPaint)
		araTIE(m, st, v3(rp.X, rp.Y, z0+rh-0.42), 0.8, 0.0)
	} else {
		xsbTankH(m, xsbStyle(st.c.F.Key), v3(1.65, 3.15, z0+0.16), 0.6, 0.13, v3(1, 0, 0))
		araCrates(m, st, v3(1.9, 3.6, z0))
	}
}

func araNursery(m *Mesh, st *araSt) {
	m.ZBuf = true
	z0 := araGround(m, st, 0.95)
	W := araW()
	m.SetMat(MatGround)
	m.ExtrudeZ(W, [][2]float64{{1.3, 0.2}, {2.85, 0.2}, {2.85, 2.82}, {1.3, 2.82}}, z0, z0+0.012, 0.004, hexc(0x7a5e40), hexc(0x8a6a48))
	m.SetMat(MatPaint)
	cx, cy, hx, hy := 0.72, 1.0, 0.5, 0.72
	h := 0.42 + 0.03*st.Age
	rh := 0.36
	araGable(m, st, cx, cy, hx, hy, z0, h, rh)
	gf := Frame{v3(cx+hx+0.02, cy, z0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	dw, dh := 0.46, 0.36
	m.SetMat(MatFlat)
	m.BevelBox(gf.At(0, 0.005, dh/2), dw/2+0.03, 0.012, dh/2+0.02, 0.006, st.Trim, st.Trim)
	m.SetMat(MatPlank)
	dc := ternRGB(st.G == 0, st.Wall2.Scale(0.8), hexc(0x8a6a44))
	if st.F == 2 {
		dc = hexc(0x2a2c30)
	}
	m.BevelBox(gf.At(-dw/4-0.005, 0.018, dh/2), dw/4-0.01, 0.01, dh/2, 0.004, dc, dc)
	m.BevelBox(gf.At(dw/4+0.005, 0.03, dh/2).Yaw(-0.5), dw/4-0.01, 0.01, dh/2, 0.004, dc, dc)
	m.SetMat(MatFlat)
	m.BevelBox(gf.At(dw/4, 0.0, dh/2), dw/4-0.02, 0.006, dh/2-0.02, 0.003, xsaBlk, xsaBlk)
	m.SetMat(MatMetal)
	q := func(x, z float64) V3 {
		return gf.P(x, 0.03, z)
	}
	m.Tube(q(-dw/2+0.02, 0.03), q(-0.02, dh-0.03), 0.01, 4, st.Trim)
	m.Tube(q(-0.02, 0.03), q(-dw/2+0.02, dh-0.03), 0.01, 4, st.Trim)
	m.SetMat(MatFlat)
	m.BevelBox(gf.At(0, 0.006, h+rh*0.35), 0.1, 0.01, 0.08, 0.004, xsaBlk, xsaBlk)
	m.SetMat(MatPaint)
	araEmblem(m, st, Frame{v3(cx, cy+hy+0.004, z0), v3(-1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, -0.2, h*0.55, 0.1)
	araWin(m, st, Frame{v3(cx, cy+hy+0.004, z0), v3(-1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.2, h*0.6, 0.18, 0.09)
	pts := []V3{v3(1.3, 0.22, z0), v3(2.85, 0.22, z0), v3(2.85, 2.8, z0), v3(1.3, 2.8, z0)}
	for i := 0; i < 3; i++ {
		araFence(m, st, pts[i], pts[i+1], 0.2)
	}
	araFence(m, st, v3(1.3, 2.8, z0), v3(1.3, 1.85, z0), 0.2)
	furs := []RGB{hexc(0x7a5a3c), hexc(0xa08a68), hexc(0x5a4a3c)}
	for i, p := range [][3]float64{{2.2, 0.75, 0.6}, {2.4, 1.75, -2.4}, {1.85, 2.3, 1.9}} {
		araAnimal(m, v3(p[0], p[1], z0+0.01), 0.62, p[2], furs[i], i)
	}
	if st.A >= 2 {
		araAnimal(m, v3(1.75, 1.3, z0+0.01), 0.42, -0.8, furs[1].Scale(1.1), 3)
	}
	m.SetMat(MatPlank)
	m.BevelBox(W.At(2.62, 1.25, z0+0.07), 0.08, 0.38, 0.07, 0.015, hexc(0x7a5a3c), hexc(0x6a4a30))
	m.SetMat(MatThatch)
	m.BevelBox(W.At(2.62, 1.25, z0+0.13), 0.06, 0.35, 0.02, 0.01, hexc(0xc8b060), hexc(0xd8c070))
	for i, p := range [][2]float64{{1.42, 0.38}, {1.58, 0.38}, {1.5, 0.4}} {
		z := z0 + 0.07 + ternF(i == 2, 0.13, 0)
		m.BevelBox(W.At(p[0], p[1], z), 0.07, 0.11, 0.065, 0.02, hexc(0xc8b060), hexc(0xd8c070))
	}
	m.SetMat(MatPaint)
	araTank(m, st, v3(0.45, 2.35, z0), 0.17, 0.5)
	m.SetMat(MatMetal)
	m.Tube(v3(0.6, 2.35, z0+0.1), v3(1.3, 2.2, z0+0.1), 0.014, 5, st.Metal)
	m.SetMat(MatPaint)
}

func araHex(r float64) [][2]float64 {
	p := make([][2]float64, 6)
	for i := 0; i < 6; i++ {
		a := float64(i)*math.Pi/3 + math.Pi/6
		p[i] = [2]float64{math.Cos(a) * r, math.Sin(a) * r}
	}
	return p
}

func araHeavyGun(m *Mesh, st *araSt, p V3, k, yaw float64) {
	f := araW().At(p.X, p.Y, p.Z).Yaw(yaw)
	col := ternRGB(st.G == 0, st.Wall, st.Wall.Scale(0.96))
	if st.F == 5 {
		col = st.Wall2
	}
	m.SetMat(MatMetal)
	m.LatheAxis(p, v3(0, 0, 1), 0.06*k, [][2]float64{{0, 0.36 * k}, {1, 0.34 * k}}, 12, st.Metal.Scale(0.75), true)
	m.SetMat(araMat(st))
	m.Extrude(Frame{f.O.Add(f.Z.Mul(0.05 * k)), f.X, f.Y, f.Z}, [][2]float64{{-0.34 * k, 0}, {0.26 * k, 0}, {0.36 * k, 0.08 * k}, {0.2 * k, 0.2 * k}, {-0.28 * k, 0.2 * k}, {-0.36 * k, 0.1 * k}}, -0.28*k, 0.28*k, 0.03*k, col, col.Scale(1.04))
	m.SetMat(MatPaint)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(f.At(-0.04*k, d*0.3*k, 0.14*k), 0.26*k, 0.025*k, 0.07*k, 0.01*k, col.Scale(0.92), col)
	}
	if st.F == 2 {
		m.Glow(xsaRed, f.P(0.2*k, 0.282*k, 0.17*k), f.P(-0.25*k, 0.282*k, 0.17*k), f.P(-0.25*k, 0.282*k, 0.19*k), f.P(0.2*k, 0.282*k, 0.19*k))
	} else {
		m.BevelBox(f.At(-0.04*k, 0.33*k, 0.14*k), 0.2*k, 0.004, 0.022*k, 0.003, ternRGB(st.G == 0, st.PC, st.Band), ternRGB(st.G == 0, st.PC, st.Band))
	}
	m.SetMat(MatFlat)
	m.BevelBox(f.At(0.3*k, 0, 0.17*k).Pitch(-0.4), 0.012*k, 0.12*k, 0.02*k, 0.005*k, xsaBlk, xsaBlk)
	m.SetMat(MatMetal)
	b0 := f.P(0.3*k, 0, 0.13*k)
	m.LatheAxis(b0.Sub(f.X.Mul(0.06*k)), f.X, 0.2*k, [][2]float64{{0, 0.075 * k}, {1, 0.07 * k}}, 10, st.Dark, true)
	m.Tube(b0, b0.Add(f.X.Mul(0.95*k)), 0.045*k, 10, hs1Gun)
	m.LatheAxis(b0.Add(f.X.Mul(0.86*k)), f.X, 0.16*k, [][2]float64{{0, 0.065 * k}, {0.5, 0.07 * k}, {1, 0.06 * k}}, 10, hs1Gun.Scale(1.25), true)
	m.SetMat(MatPaint)
	araLamp(m, st, f.P(-0.24*k, 0, 0.23*k))
}

func araMediumTurret(m *Mesh, st *araSt) {
	m.ZBuf = true
	z0 := araGround(m, st, 0.92)
	s := st.S
	c := v3(s/2, s/2, z0)
	hh := 0.36 + 0.03*st.Age
	r0, r1 := 0.74, 0.58
	m.SetMat(araMat(st))
	m.LoftF(Frame{c, v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}, []float64{0, hh}, [][][2]float64{araHex(r0), araHex(r1)}, st.Wall, true)
	m.SetMat(MatPaint)
	m.LoftF(Frame{c.Add(v3(0, 0, hh)), v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}, []float64{0, 0.04}, [][][2]float64{araHex(r1 + 0.03), araHex(r1 + 0.03)}, st.Trim, true)
	for _, a := range []float64{-math.Pi / 6, math.Pi / 6, math.Pi / 2} {
		n := v3(math.Cos(a), math.Sin(a), 0)
		rm := (r0 + r1) / 2 * math.Cos(math.Pi/6)
		lean := (r0 - r1) * math.Cos(math.Pi/6) / hh
		f := hs1Wall(c.Add(n.Mul(r0*math.Cos(math.Pi/6)+0.004)), n, lean)
		_ = rm
		m.SetMat(MatFlat)
		m.BevelBox(f.At(0, 0.01, hh*0.62), 0.16, 0.012, 0.025, 0.006, xsaBlk, xsaBlk)
		m.SetMat(MatPaint)
		araGlowLine(m, st, f, -0.3, 0.3, hh*0.25, 0.03)
	}
	pc := ternRGB(st.G == 0, st.Wall2, st.Metal.Scale(1.1))
	for i := 0; i < 6; i++ {
		a := float64(i)*math.Pi/3 + math.Pi/6
		n := v3(math.Cos(a), math.Sin(a), 0)
		p := c.Add(n.Mul(r0 + 0.08))
		m.BevelBox(Frame{p.Add(v3(0, 0, 0.1)), n, v3(-n.Y, n.X, 0), v3(0, 0, 1)}.Pitch(-0.45), 0.025, 0.2, 0.1, 0.01, pc.Scale(0.95), pc)
	}
	araHeavyGun(m, st, c.Add(v3(0, 0, hh+0.04)), 1.05+0.05*st.Age, 0.55)
}

func araMissilePods(m *Mesh, st *araSt, p V3, k, yaw float64) {
	f := araW().At(p.X, p.Y, p.Z).Yaw(yaw)
	col := ternRGB(st.F == 5, st.Wall2, st.Wall)
	m.SetMat(MatMetal)
	m.LatheAxis(p, v3(0, 0, 1), 0.08*k, [][2]float64{{0, 0.26 * k}, {1, 0.24 * k}}, 10, st.Metal.Scale(0.8), true)
	m.SetMat(MatPaint)
	m.BevelBox(f.At(0, 0, 0.18*k), 0.12*k, 0.12*k, 0.1*k, 0.03*k, col, col)
	m.SetMat(MatMetal)
	m.Tube(f.P(0, -0.3*k, 0.28*k), f.P(0, 0.3*k, 0.28*k), 0.03*k, 6, st.Dark)
	for _, d := range []float64{-1, 1} {
		pf := f.At(0.02*k, d*0.26*k, 0.3*k).Pitch(-0.85)
		m.SetMat(araMat(st))
		m.BevelBox(pf, 0.24*k, 0.1*k, 0.13*k, 0.025*k, col.Scale(0.95), col)
		m.SetMat(MatPaint)
		bc := ternRGB(st.G == 0, st.PC, st.Band)
		m.BevelBox(pf.At(0, d*0.102*k, 0), 0.16*k, 0.004, 0.03*k, 0.003, bc, bc)
		if st.F == 2 {
			m.Glow(xsaRed, pf.P(-0.2*k, d*0.103*k, -0.06*k), pf.P(0.1*k, d*0.103*k, -0.06*k), pf.P(0.1*k, d*0.103*k, -0.05*k), pf.P(-0.2*k, d*0.103*k, -0.05*k))
		}
		m.SetMat(MatFlat)
		for i := 0; i < 2; i++ {
			for j := 0; j < 3; j++ {
				q := pf.P(0.245*k, (float64(i)-0.5)*0.09*k, (float64(j)-1)*0.075*k)
				m.LatheAxis(q, pf.X, 0.006, [][2]float64{{0, 0.026 * k}, {1, 0.026 * k}}, 6, hexc(0x141414), true)
				m.GlowDot(hexc(0xff6030), q.Add(pf.X.Mul(0.004)), 0.012*k)
			}
		}
		m.SetMat(MatPaint)
	}
}

func araAATurret(m *Mesh, st *araSt) {
	m.ZBuf = true
	z0 := araGround(m, st, 0.9)
	s := st.S
	c := v3(s/2, s/2, z0)
	W := araW()
	pz := z0 + 0.62 + 0.04*st.Age
	lc := ternRGB(st.G == 0, st.Wall2, st.Metal)
	if st.F == 5 {
		lc = st.Wall2
	}
	for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		a := c.Add(v3(q[0]*0.62, q[1]*0.62, 0))
		b := c.Add(v3(q[0]*0.36, q[1]*0.36, pz-z0))
		f := FrameAlong(a, b, v3(-q[1], q[0], 0))
		l := b.Sub(a).Len()
		m.SetMat(araMat(st))
		m.BevelBox(f.At(l/2, 0, 0), l/2, 0.06, 0.06, 0.015, lc, lc)
		m.SetMat(MatPaint)
		m.BevelBox(W.At(a.X, a.Y, z0+0.04), 0.11, 0.11, 0.04, 0.012, st.Dark, st.Trim)
	}
	m.SetMat(MatMetal)
	m.Tube(c, c.Add(v3(0, 0, pz-z0)), 0.09, 8, st.Metal.Scale(0.8))
	for _, d := range []float64{-1, 1} {
		m.Tube(c.Add(v3(0.1, d*0.04, 0)), c.Add(v3(0.1, d*0.04, pz-z0)), 0.006, 3, st.Trim)
	}
	for z := 0.08; z < pz-z0; z += 0.08 {
		m.Tube(c.Add(v3(0.1, -0.04, z)), c.Add(v3(0.1, 0.04, z)), 0.005, 3, st.Trim)
	}
	m.SetMat(MatPaint)
	m.SetMat(araMat(st))
	m.ExtrudeZ(W.At(c.X, c.Y, 0), secOctC(1.12, 1.12, 0.3), pz, pz+0.08, 0.02, st.Wall, ternRGB(st.G == 0, st.Wall2, st.Roof))
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(c.X, c.Y, 0), secOctC(1.16, 1.16, 0.31), pz-0.035, pz-0.005, 0.008, ternRGB(st.F == 2, xsaRed, st.Band), ternRGB(st.F == 2, xsaRed, st.Band))
	oct := secOctC(1.06, 1.06, 0.28)
	for i := range oct {
		j := (i + 1) % len(oct)
		a := v3(c.X+oct[i][0], c.Y+oct[i][1], pz+0.08)
		b := v3(c.X+oct[j][0], c.Y+oct[j][1], pz+0.08)
		m.SetMat(MatMetal)
		m.Tube(a, a.Add(v3(0, 0, 0.12)), 0.008, 4, st.Trim)
		m.Tube(a.Add(v3(0, 0, 0.12)), b.Add(v3(0, 0, 0.12)), 0.007, 4, st.Trim)
		m.SetMat(MatPaint)
		if i%2 == 0 {
			araLamp(m, st, a.Add(v3(0, 0, 0.14)))
		}
	}
	araMissilePods(m, st, c.Add(v3(0.04, 0.04, pz+0.08)), 1.0+0.05*st.Age, 0.6)
	rp := c.Add(v3(-0.38, -0.3, pz+0.08))
	m.SetMat(MatMetal)
	m.Tube(rp, rp.Add(v3(0, 0, 0.28)), 0.018, 6, st.Metal)
	m.SetMat(MatPaint)
	rf := W.At(rp.X, rp.Y, rp.Z+0.32).Yaw(0.4)
	m.BevelBox(rf, 0.03, 0.22, 0.06, 0.012, st.Trim.Scale(1.1), st.Trim)
	m.SetMat(MatGrate)
	m.BevelBox(rf.At(0.032, 0, 0), 0.004, 0.2, 0.05, 0.002, st.Dark, st.Dark)
	m.SetMat(MatPaint)
}

func araGonk(m *Mesh, st *araSt, p V3, k, yaw float64) {
	f := araW().At(p.X, p.Y, p.Z).Yaw(yaw)
	col := ternRGB(st.F == 2, hexc(0x2a2c30), hexc(0x6a6c66))
	m.SetMat(MatPaint)
	m.BevelBox(f.At(0, 0, 0.26*k), 0.12*k, 0.12*k, 0.16*k, 0.03*k, col, col.Scale(1.1))
	m.BevelBox(f.At(0.01*k, 0, 0.44*k), 0.1*k, 0.1*k, 0.025*k, 0.01*k, col.Scale(1.15), col.Scale(1.2))
	m.SetMat(MatFlat)
	m.BevelBox(f.At(0.122*k, 0, 0.32*k), 0.004, 0.06*k, 0.03*k, 0.003, xsaBlk, xsaBlk)
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(f.At(0, d*0.07*k, 0.06*k), 0.035*k, 0.025*k, 0.06*k, 0.008*k, hs1Gun, hs1Gun)
		m.BevelBox(f.At(0.02*k, d*0.07*k, 0.01*k), 0.06*k, 0.035*k, 0.01*k, 0.004*k, hs1Gun, hs1Gun)
	}
	m.SetMat(MatPaint)
	m.GlowDot(hexc(0x60ff80), f.P(0.124*k, 0.04*k, 0.38*k), 0.012*k)
}

func araPowerCore(m *Mesh, st *araSt) {
	m.ZBuf = true
	z0 := araGround(m, st, 0.9)
	s := st.S
	c := v3(s/2, s/2, z0)
	up := v3(0, 0, 1)
	H := 2.3 + 0.15*st.Age
	n := ternI(st.G == 0, 8, 12)
	glow := ternRGB(st.F == 2, hexc(0xff4a3a), ternRGB(st.F == 5, hexc(0xffb060), hexc(0x8ad0ff)))
	m.SetMat(araMat(st))
	m.LatheAxis(c, up, 0.18, [][2]float64{{0, 0.92}, {1, 0.8}}, n, st.Wall2, true)
	m.SetMat(MatPaint)
	m.LatheAxis(c.Add(v3(0, 0, 0.18)), up, 0.03, [][2]float64{{0, 0.82}, {1, 0.82}}, n, ternRGB(st.F == 2, st.Trim, st.Band), true)
	b := c.Add(v3(0, 0, 0.21))
	m.SetMat(araMat(st))
	m.LatheAxis(b, up, H, [][2]float64{{0, 0.56}, {0.12, 0.46}, {0.2, 0.34}, {0.78, 0.3}, {0.86, 0.4}, {0.94, 0.4}, {1, 0.26}}, n, st.Wall, true)
	m.SetMat(MatPaint)
	for _, t := range []float64{0.32, 0.5, 0.68} {
		xscGlowRing(m, b.Add(v3(0, 0, H*t)), up, 0.315, 0.035, glow)
		m.SetMat(MatMetal)
		m.LatheAxis(b.Add(v3(0, 0, H*t-0.07)), up, 0.04, [][2]float64{{0, 0.33}, {1, 0.33}}, n, st.Dark, false)
		m.SetMat(MatPaint)
	}
	m.LatheAxis(b.Add(v3(0, 0, H*0.88)), up, 0.05, [][2]float64{{0, 0.415}, {1, 0.415}}, n, ternRGB(st.F == 2, xsaRed, st.Band), false)
	top := b.Add(v3(0, 0, H))
	m.SetMat(MatMetal)
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		d := v3(math.Cos(a), math.Sin(a), 0)
		m.TubePath([]V3{top.Add(d.Mul(0.22)), top.Add(d.Mul(0.3)).Add(v3(0, 0, 0.18)), top.Add(d.Mul(0.16)).Add(v3(0, 0, 0.42))}, 0.035, 0.018, 4, st.Metal)
	}
	m.SetMat(MatCrystal)
	k0 := len(m.cur.F)
	m.LatheAxis(top.Add(v3(0, 0, 0.06)), up, 0.42, [][2]float64{{0, 0.02}, {0.45, 0.11}, {1, 0}}, 6, glow, true)
	hs2GlowFrom(m, k0)
	m.SetMat(MatPaint)
	fc := ternRGB(st.G == 0, st.Wall2, st.Trim.Scale(1.1))
	if st.F == 2 {
		fc = hexc(0x30333a)
	}
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		d := v3(math.Cos(a), math.Sin(a), 0)
		f := Frame{b.Add(d.Mul(0.32)), d, v3(-d.Y, d.X, 0), up}
		m.SetMat(araMat(st))
		m.Extrude(f, [][2]float64{{0, 0}, {0.55, 0}, {0.55, 0.14}, {0.1, H * 0.48}, {0, H * 0.52}}, -0.04, 0.04, 0.012, fc, fc.Scale(1.05))
		m.SetMat(MatPaint)
		if st.F == 2 {
			m.Glow(xsaRed, f.P(0.12, 0.042, 0.1), f.P(0.45, 0.042, 0.1), f.P(0.12, 0.042, H*0.38), f.P(0.1, 0.042, H*0.38))
		} else {
			m.SetMat(MatFlat)
			m.Face(st.Band, f.P(0.1, 0.042, 0.1), f.P(0.4, 0.042, 0.1), f.P(0.4, 0.042, 0.16), f.P(0.1, 0.042, 0.16))
			m.SetMat(MatPaint)
		}
	}
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4 + math.Pi/4
		d := v3(math.Cos(a), math.Sin(a), 0)
		p := c.Add(d.Mul(1.45))
		ph := 0.5
		m.SetMat(araMat(st))
		m.LatheAxis(p, up, ph, [][2]float64{{0, 0.15}, {0.15, 0.11}, {0.85, 0.09}, {1, 0.12}}, 8, st.Wall2, true)
		m.SetMat(MatPaint)
		m.LatheAxis(p.Add(v3(0, 0, ph*0.4)), up, 0.03, [][2]float64{{0, 0.105}, {1, 0.1}}, 8, ternRGB(st.F == 2, xsaRed, st.Band), false)
		m.SetMat(MatCrystal)
		k1 := len(m.cur.F)
		m.LatheAxis(p.Add(v3(0, 0, ph)), up, 0.14, [][2]float64{{0, 0.06}, {0.5, 0.08}, {1, 0}}, 6, glow, true)
		hs2GlowFrom(m, k1)
		m.SetMat(MatMetal)
		q0 := p.Add(v3(0, 0, ph-0.04))
		q1 := b.Add(d.Mul(0.42)).Add(v3(0, 0, H*0.1))
		mid := lerp3(q0, q1, 0.5).Add(v3(0, 0, -0.14))
		m.TubePath([]V3{q0, lerp3(q0, mid, 0.6).Add(v3(0, 0, -0.03)), mid, lerp3(mid, q1, 0.4).Add(v3(0, 0, -0.03)), q1}, 0.012, 0.012, 4, hexc(0x2a2a2c))
		m.SetMat(MatPaint)
	}
	araGonk(m, st, v3(c.X+1.2, c.Y-0.35, z0), 0.85, 2.0)
	if st.A >= 2 {
		araGonk(m, st, v3(c.X+0.5, c.Y+1.25, z0), 0.85, -1.2)
	}
}

func araFortress(m *Mesh, st *araSt) {
	m.ZBuf = true
	z0 := araGround(m, st, 0.97)
	s := st.S
	cx, cy := s/2, s/2
	e := 1.5
	exu := 0.5 + 0.04*st.Age
	t := 0.17
	araBox(m, st, cx-e, cy, t, e-0.3, z0, exu)
	araBox(m, st, cx, cy-e, e-0.3, t, z0, exu)
	araBox(m, st, cx, cy+e, e-0.3, t, z0, exu)
	gw := 0.42
	seg := (e - 0.3 - gw) / 2
	for _, d := range []float64{-1, 1} {
		araBox(m, st, cx+e, cy+d*(gw+seg), t, seg, z0, exu)
	}
	gz := araBox(m, st, cx+e, cy, t+0.06, gw, z0, exu+0.22)
	gf := araFace(st, cx+e, cy, t+0.06, gw, z0, exu+0.22, 0)
	araBigDoor(m, st, gf, 0, 0.5, 0.42, 0)
	araEmblem(m, st, gf, 0, 0.56+0.04*st.Age, 0.12)
	araLamp(m, st, v3(cx+e, cy+gw-0.05, gz+0.02))
	araLamp(m, st, v3(cx+e, cy-gw+0.05, gz+0.02))
	for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		p := v3(cx+q[0]*e, cy+q[1]*e, z0)
		bt := araDrum(m, st, p, 0.34, exu+0.42)
		yaw := math.Atan2(q[1], q[0])
		switch st.G {
		case 0:
			xsaGun(m, st.a, v3(p.X, p.Y, bt), 0.85, 2, 0.3, yaw)
		default:
			araHeavyGun(m, st, v3(p.X, p.Y, bt), 0.55, yaw)
		}
	}
	z1 := araBox(m, st, cx-0.1, cy-0.1, 0.78, 0.78, z0, 0.62+0.04*st.Age)
	f1 := araFace(st, cx-0.1, cy-0.1, 0.78, 0.78, z0, 0.62+0.04*st.Age, 0)
	araDoor(m, st, f1, 0, 0.3, 0.4)
	araBanner(m, st, araFace(st, cx-0.1, cy-0.1, 0.78, 0.78, z0, 0.62+0.04*st.Age, 1), 0.3, 0.6, 0.16, 0.36)
	araBanner(m, st, araFace(st, cx-0.1, cy-0.1, 0.78, 0.78, z0, 0.62+0.04*st.Age, 1), -0.3, 0.6, 0.16, 0.36)
	h2 := 0.6 + 0.06*st.Age
	z2 := araBox(m, st, cx-0.2, cy-0.2, 0.46, 0.46, z1, h2)
	f2 := araFace(st, cx-0.2, cy-0.2, 0.46, 0.46, z1, h2, 0)
	f2y := araFace(st, cx-0.2, cy-0.2, 0.46, 0.46, z1, h2, 1)
	araWin(m, st, f2, 0, h2*0.5, 0.5, 0.06)
	araEmblem(m, st, f2y, 0, h2*0.5, 0.14)
	bz := z2 + 0.04
	bp := v3(cx-0.2, cy-0.2, bz)
	bc := ternRGB(st.G == 0, st.Roof, st.Wall)
	m.SetMat(araMat(st))
	m.Extrude(Frame{bp, v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-0.42, 0}, {0.38, 0}, {0.5, 0.12}, {0.38, 0.24}, {-0.42, 0.24}}, -0.62, 0.62, 0.02, bc, bc.Scale(1.05))
	m.SetMat(MatPaint)
	fva := ternRGB(st.F == 2, xsaRed, st.Win)
	m.Glow(fva, bp.Add(v3(0.4, -0.58, 0.07)), bp.Add(v3(0.4, 0.58, 0.07)), bp.Add(v3(0.47, 0.58, 0.14)), bp.Add(v3(0.47, -0.58, 0.14)))
	m.Glow(fva, bp.Add(v3(-0.38, 0.623, 0.09)), bp.Add(v3(0.34, 0.623, 0.09)), bp.Add(v3(0.34, 0.623, 0.15)), bp.Add(v3(-0.38, 0.623, 0.15)))
	araMast(m, st, bp.Add(v3(-0.25, -0.4, 0.24)), 0.55+0.05*st.Age)
	araMast(m, st, bp.Add(v3(-0.25, 0.4, 0.24)), 0.45)
	if st.A >= 1 {
		araDish(m, st, bp.Add(v3(-0.1, 0.0, 0.24)), 0.12, 0.2, v3(0.6, 0.6, 0.6))
	}
}

func araGunNest(m *Mesh, st *araSt) {
	m.ZBuf = true
	z0 := araGround(m, st, 0.92)
	s := st.S
	c := v3(s/2, s/2, z0)
	W := araW()
	n := 10
	r := 0.38
	for i := 0; i < n; i++ {
		a := (float64(i) + 0.5) * 2 * math.Pi / float64(n)
		if math.Abs(math.Remainder(a-0.6, 2*math.Pi)) < 0.35 {
			continue
		}
		d := v3(math.Cos(a), math.Sin(a), 0)
		f := Frame{c.Add(d.Mul(r)), d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}
		m.SetMat(araMat(st))
		m.BevelBox(f.At(0, 0, 0.11), 0.06, r*math.Pi/float64(n)+0.01, 0.11, 0.02, st.Wall, st.Wall)
		m.SetMat(MatPaint)
		m.BevelBox(f.At(0.002, 0, 0.16), 0.062, r*math.Pi/float64(n)+0.012, 0.018, 0.006, st.Band, st.Band)
	}
	m.SetMat(MatMetal)
	m.LatheAxis(c, v3(0, 0, 1), 0.2, [][2]float64{{0, 0.14}, {0.5, 0.1}, {1, 0.12}}, 10, st.Metal, true)
	m.SetMat(MatPaint)
	xsbGunHead(m, st.b, c.Add(v3(0, 0, 0.2)), 0.85+0.04*st.Age, 0, st.PC)
	araLamp(m, st, W.P(c.X-0.3, c.Y-0.3, z0+0.24))
}

type araSt struct {
	G                                               int
	F                                               int
	a                                               *xsaSt
	b                                               *xsbSt
	r                                               *xscSty
	c                                               *SFBCtx
	S                                               float64
	Age                                             float64
	A                                               int
	PC                                              RGB
	Wall, Wall2, Roof, Trim, Band, Dark, Metal, Win RGB
}

var araFac = map[string]int{"remnant": 1, "reconcorps": 4, "resistance": 5}

func araStyle(c *SFBCtx) *araSt {
	f, ok := araFac[c.F.Key]
	if !ok {
		return nil
	}
	st := &araSt{F: f, c: c, S: c.S, Age: float64(c.Age), A: c.Age, PC: c.PC}
	switch {
	case f <= 2:
		st.G = 0
		a := xsaStyle(c, f)
		st.a = a
		st.Wall, st.Wall2, st.Trim, st.Band, st.Dark, st.Win = a.Wall, a.Wall2, a.Edge, a.Band, a.Dark, a.Win
		st.Roof = ternRGB(f == 0, hexc(0x5a5e64), a.Wall2)
		st.Metal = ternRGB(f == 2, hexc(0x3a3d44), hexc(0x6a6e74))
		if f == 2 {
			st.Trim = a.Trim
		}
	case f <= 5:
		st.G = 1
		b := xsbStyle(c.F.Key)
		st.b = b
		st.Wall, st.Wall2, st.Roof, st.Trim, st.Band, st.Dark, st.Metal, st.Win = b.Wall, b.Wall2, b.Roof, b.Rib, b.Band, b.Dark, b.Metal, b.Win
	default:
		st.G = 2
		r := xscRep
		st.r = r
		st.Wall, st.Wall2, st.Roof, st.Trim, st.Band, st.Dark, st.Metal, st.Win = r.Wall, r.Trim, r.Roof, r.Trim, r.Acc, r.Dark, r.Metal, r.Glow
	}
	return st
}

func araW() Frame {
	return WorldFrame()
}

func araGround(m *Mesh, st *araSt, k float64) float64 {
	s := st.S
	switch st.G {
	case 0:
		return xsaPlinth(m, st.a, s/2, s/2, s*k, s*k)
	case 1:
		return xsbGround(m, st.c, st.b, k)
	}
	return xscBase(m, st.r, s/2, s/2, s*k/2, s*k/2)
}

func araIn(st *araSt, hx, hy, h float64) float64 {
	if st.G != 0 {
		return 0
	}
	return math.Min(math.Min(hx, hy)*0.12, h*0.18)
}

func araBox(m *Mesh, st *araSt, cx, cy, hx, hy, z0, h float64) float64 {
	return araBoxF(m, st, cx, cy, hx, hy, z0, h, false)
}

func araBoxF(m *Mesh, st *araSt, cx, cy, hx, hy, z0, h float64, flat bool) float64 {
	W := araW().At(cx, cy, 0)
	z1 := z0 + h
	switch st.F {
	case 0, 1, 2:
		return xsaBlock(m, st.a, cx, cy, hx, hy, z0, z1, araIn(st, hx, hy, h))
	case 3:
		plan := xsbRRect(hx, hy, math.Min(hx, hy)*0.25, 3)
		m.SetMat(MatPaint)
		m.ExtrudeZ(W, plan, z0, z1, 0.02, st.Wall, st.Wall.Scale(0.95))
		m.ExtrudeZ(W, polyInset(plan, -0.012), z0+0.06, z0+0.11, 0.005, st.Band, st.Band)
		m.ExtrudeZ(W, polyInset(plan, -0.03), z1, z1+0.05, 0.012, st.Trim, st.Roof)
		if flat {
			m.ExtrudeZ(W, polyInset(plan, 0.06), z1+0.05, z1+0.06, 0.004, st.Roof.Scale(0.92), st.Roof.Scale(0.92))
			return z1 + 0.06
		}
		along := hx >= hy
		half := ternF(along, hy, hx) + 0.02
		lo := ternF(along, hx, hy) + 0.02
		rise := math.Min(0.22, half*0.4)
		f := Frame{v3(cx, cy, z1+0.05), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
		if !along {
			f = Frame{v3(cx, cy, z1+0.05), v3(1, 0, 0), v3(0, -1, 0), v3(0, 0, 1)}
		}
		var prof, rib [][2]float64
		for i := 0; i <= 8; i++ {
			t := -1 + 2*float64(i)/8
			prof = append(prof, [2]float64{t * half, rise * (1 - t*t)})
		}
		for i := 8; i >= 0; i-- {
			t := -1 + 2*float64(i)/8
			rib = append(rib, [2]float64{t * (half + 0.015), rise*(1-t*t) + 0.025})
		}
		m.Extrude(f, prof, -lo, lo, 0.01, st.Roof.Scale(0.95), st.Roof)
		rib = append(rib, prof...)
		for _, x := range []float64{-lo * 0.66, 0, lo * 0.66} {
			m.Extrude(f, rib, x-0.02, x+0.02, 0.004, st.Trim, st.Trim)
		}
		return z1 + 0.05 + rise
	case 4, 5:
		return xsbBlock(m, st.b, cx, cy, z0, hx, hy, h)
	}
	rr := math.Min(0.25, math.Min(hx, hy)*0.4)
	plan := hs1RoundRect(hx, hy, rr, 3)
	m.SetMat(MatPaint)
	m.ExtrudeZ(W, plan, z0, z1, 0.02, st.Wall, st.Wall)
	m.ExtrudeZ(W, polyInset(plan, -0.01), z0+0.06, z0+0.09, 0.004, st.Band, st.Band)
	m.ExtrudeZ(W, polyInset(plan, -0.012), z1-0.1, z1-0.06, 0.004, st.Band, st.Band)
	m.ExtrudeZ(W, polyInset(plan, -0.018), z1, z1+0.04, 0.015, st.Trim, st.Roof)
	m.ExtrudeZ(W, polyInset(plan, 0.08), z1+0.04, z1+0.07, 0.012, st.Roof, st.Roof.Scale(1.02))
	return z1 + 0.07
}

func araFace(st *araSt, cx, cy, hx, hy, z0, h float64, side int) Frame {
	if st.G == 0 {
		return xsaFace(cx, cy, hx, hy, z0, z0+h, araIn(st, hx, hy, h), side)
	}
	o := 0.004
	switch side {
	case 0:
		return xsbWallF(v3(cx+hx+o, cy, z0), v3(1, 0, 0))
	case 1:
		return xsbWallF(v3(cx, cy+hy+o, z0), v3(0, 1, 0))
	case 2:
		return xsbWallF(v3(cx, cy-hy-o, z0), v3(0, -1, 0))
	}
	return xsbWallF(v3(cx-hx-o, cy, z0), v3(-1, 0, 0))
}

func araDoor(m *Mesh, st *araSt, f Frame, a, w, h float64) {
	switch st.G {
	case 0:
		xsaDoor(m, st.a, f, a, w, h)
	case 1:
		xsbDoor(m, st.b, f, a, w/2, h)
	default:
		xscDoor(m, st.r, st.PC, f, a, w, h)
	}
	m.SetMat(MatPaint)
}

func araWin(m *Mesh, st *araSt, f Frame, a, z, w, h float64) {
	switch st.G {
	case 0:
		xsaSlit(m, st.a, f, a, z, w, h)
	case 1:
		xsbWin(m, st.b, f, a, z, w/2, h/2)
	default:
		xscWin(m, st.r, f, a, z-h/2, w, h, st.A >= 2)
	}
	m.SetMat(MatPaint)
}

func araWinRow(m *Mesh, st *araSt, f Frame, a0, a1, z float64, n int, w, h float64) {
	for i := 0; i < n; i++ {
		a := a0 + (a1-a0)*(float64(i)+0.5)/float64(n)
		araWin(m, st, f, a, z, w, h)
	}
}

func araEmblem(m *Mesh, st *araSt, f Frame, a, z, r float64) {
	switch st.G {
	case 0:
		xsaEmblem(m, st.a, f, a, z, r)
	case 1:
		xsbEmblem(m, st.b, Frame{f.P(a, 0.012, z), f.X, f.Y, f.Z}, r, st.PC)
	default:
		xscEmblem(m, st.r, f, a, z, r)
	}
	m.SetMat(MatPaint)
}

func araBanner(m *Mesh, st *araSt, f Frame, a, z1, w, h float64) {
	if st.G == 0 {
		xsaBanner(m, st.a, f, a, z1, w, h)
		return
	}
	m.SetMat(MatCloth)
	o := 0.014
	m.Face(st.Band, f.P(a-w/2, o, z1), f.P(a+w/2, o, z1), f.P(a+w/2, o, z1-h), f.P(a, o, z1-h-w*0.35), f.P(a-w/2, o, z1-h))
	m.Face(st.PC, f.P(a-w*0.36, o+0.002, z1-0.02), f.P(a+w*0.36, o+0.002, z1-0.02), f.P(a+w*0.36, o+0.002, z1-h+0.01), f.P(a, o+0.002, z1-h-w*0.22), f.P(a-w*0.36, o+0.002, z1-h+0.01))
	m.SetMat(MatPaint)
}

func araTank(m *Mesh, st *araSt, p V3, r, h float64) {
	switch st.G {
	case 0:
		xsaTank(m, st.a, p, r, h)
	case 1:
		xsbTankV(m, st.b, p, r, h)
	default:
		xscTank(m, st.r, p, r, h)
	}
	m.SetMat(MatPaint)
}

func araDish(m *Mesh, st *araSt, p V3, h, r float64, aim V3) {
	switch st.G {
	case 0:
		xsaDish(m, st.a, p, h, r, aim)
	case 1:
		xsbDish(m, st.b, p, h, r, aim)
	default:
		xscDish(m, st.r, p, h, r, aim)
	}
	m.SetMat(MatPaint)
}

func araStack(m *Mesh, st *araSt, p V3, r, h float64) {
	switch st.G {
	case 0:
		xsaStack(m, st.a, p, r, h)
	case 1:
		xsbStack(m, st.b, p, r, h)
	default:
		xscStack(m, st.r, p, r, h)
	}
	m.SetMat(MatPaint)
}

func araPad(m *Mesh, st *araSt, cx, cy, rad, z float64) {
	switch st.G {
	case 0:
		xsaPad(m, st.a, cx, cy, rad, z, st.F == 0)
	case 1:
		xsbPad(m, st.b, v3(cx, cy, z), rad, st.PC)
	default:
		xscPad(m, st.r, v3(cx, cy, z), rad)
	}
	m.SetMat(MatPaint)
}

func araFence(m *Mesh, st *araSt, a, b V3, h float64) {
	switch st.G {
	case 0:
		xsaFence(m, st.a, a, b, h)
	case 1:
		xsbFence(m, st.b, a, b, h)
	default:
		xscFence(m, st.r, []V3{a, b}, h)
	}
	m.SetMat(MatPaint)
}

func araMast(m *Mesh, st *araSt, p V3, h float64) {
	if st.G == 0 {
		xsaMast(m, st.a, p, h)
		return
	}
	hs1Mast(m, p, h, st.Metal.Scale(0.8))
}

func araLamp(m *Mesh, st *araSt, p V3) {
	m.GlowDot(ternRGB(st.F == 2, xsaRed, hs1Warn), p, 0.024)
}

func araCrates(m *Mesh, st *araSt, p V3) {
	col := st.Metal.Scale(1.2)
	switch st.F {
	case 2:
		col = hexc(0x3a3d44)
	case 3:
		col = hexc(0x8a7458)
	case 5:
		col = hexc(0x5a5a3a)
	case 6:
		col = hexc(0xb8bcc0)
	}
	hs1Crates(m, p, col)
}

func araGlowLine(m *Mesh, st *araSt, f Frame, a0, a1, z, t float64) {
	o := 0.012
	if st.F == 2 {
		m.Glow(xsaRed, f.P(a0, o, z-t/2), f.P(a1, o, z-t/2), f.P(a1, o, z+t/2), f.P(a0, o, z+t/2))
		return
	}
	m.SetMat(MatFlat)
	m.Face(st.Band, f.P(a0, o, z-t/2), f.P(a1, o, z-t/2), f.P(a1, o, z+t/2), f.P(a0, o, z+t/2))
	m.SetMat(MatPaint)
}

func araMat(st *araSt) Mat {
	switch st.F {
	case 1, 5:
		return MatFerro
	case 2:
		return MatCeramic
	}
	return MatPaint
}

func araDrum(m *Mesh, st *araSt, p V3, r, h float64) float64 {
	n := 16
	top := 0.97
	switch st.F {
	case 0, 1, 2:
		n, top = 8, 0.86
	case 3:
		n = 12
	case 5:
		n = 8
	}
	up := v3(0, 0, 1)
	m.SetMat(araMat(st))
	m.LatheAxis(p, up, h, [][2]float64{{0, r * 1.04}, {0.06, r}, {1, r * top}}, n, st.Wall, true)
	m.SetMat(MatPaint)
	ring := func(t, w float64, col RGB) {
		rr := r * (1 - (1-top)*t)
		m.LatheAxis(p.Add(v3(0, 0, h*t)), up, w, [][2]float64{{0, rr + 0.008}, {1, rr*(1-(1-top)*w/h) + 0.008}}, n, col, false)
	}
	if st.F == 2 {
		k0 := len(m.cur.F)
		ring(0.62, 0.025, xsaRed)
		for i := k0; i < len(m.cur.F); i++ {
			m.cur.F[i].Glow = true
		}
		ring(0.0, 0.06, st.Trim)
	} else {
		ring(0.12, 0.05, st.Band)
		ring(math.Max(0.2, 1-0.1/h), 0.04, ternRGB(st.G == 0, st.Band, st.Trim))
	}
	m.LatheAxis(p.Add(v3(0, 0, h)), up, 0.04, [][2]float64{{0, r*top + 0.02}, {1, r*top + 0.02}}, n, ternRGB(st.F == 2, st.Trim, st.Trim.Scale(1.1)), true)
	return p.Z + h + 0.04
}

func araDrumFace(st *araSt, p V3, r, a float64) Frame {
	n := v3(math.Cos(a), math.Sin(a), 0)
	k := ternF(st.G == 0, 0.93, 0.99)
	if st.G == 0 || st.F == 5 {
		k *= math.Cos(math.Pi / 8)
	}
	return xsbWallF(p.Add(n.Mul(r*k+0.006)), n)
}

func araDome(m *Mesh, st *araSt, p V3, r, h float64) {
	if st.G == 2 {
		xscDome(m, st.r, p, r, h)
		m.SetMat(MatPaint)
		return
	}
	n := ternI(st.G == 0, 8, 12)
	col := ternRGB(st.F == 5, st.Roof, ternRGB(st.G == 0, st.Wall2, st.Wall))
	m.SetMat(araMat(st))
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r}, {0.3, r * 0.93}, {0.62, r * 0.7}, {0.88, r * 0.34}, {1, r * 0.08}}, n, col, true)
	m.SetMat(MatPaint)
	m.LatheAxis(p, v3(0, 0, 1), 0.05, [][2]float64{{0, r + 0.02}, {1, r + 0.02}}, n, ternRGB(st.F == 2, st.Trim, st.Band), true)
	if st.F == 2 {
		k0 := len(m.cur.F)
		m.LatheAxis(p.Add(v3(0, 0, h*0.3)), v3(0, 0, 1), 0.02, [][2]float64{{0, r*0.935 + 0.006}, {1, r*0.93 + 0.006}}, n, xsaRed, false)
		for i := k0; i < len(m.cur.F); i++ {
			m.cur.F[i].Glow = true
		}
	}
	m.SetMat(MatMetal)
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		var path []V3
		for _, q := range [][2]float64{{0.02, 1.0}, {0.3, 0.93}, {0.62, 0.7}, {0.88, 0.34}} {
			path = append(path, p.Add(v3(math.Cos(a)*(r*q[1]+0.012), math.Sin(a)*(r*q[1]+0.012), h*q[0])))
		}
		m.TubePath(path, 0.014, 0.01, 4, st.Trim)
	}
	m.SetMat(MatPaint)
}

func araGable(m *Mesh, st *araSt, cx, cy, hx, hy, z0, h, rh float64) float64 {
	W := araW()
	m.SetMat(araMat(st))
	m.BevelBox(W.At(cx, cy, z0+h/2), hx, hy, h/2, 0.02, st.Wall, st.Wall)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(cx, cy, z0+0.07), hx+0.008, hy+0.008, 0.03, 0.008, st.Band, st.Band)
	z1 := z0 + h
	for _, d := range []float64{-1, 1} {
		m.Extrude(Frame{v3(cx, cy, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-hx, z1}, {hx, z1}, {0, z1 + rh*0.96}}, d*hy-0.02, d*hy+0.02, 0.005, st.Wall2, st.Wall2)
	}
	rc := ternRGB(st.F == 5, hexc(0x6a6a48), st.Roof)
	if st.F == 2 {
		rc = st.Wall2
	}
	m.SetMat(ternMat(st.F == 5, MatScrap, MatPaint))
	ov := 0.08
	for _, d := range []float64{-1, 1} {
		a := v3(cx+d*(hx+ov), cy, z1-ov*rh/hx)
		b := v3(cx, cy, z1+rh)
		f := FrameAlong(b, a, v3(0, 0, 1))
		l := a.Sub(b).Len()
		m.BevelBox(f.At(l/2, 0, 0.02), l/2+0.01, hy+ov, 0.022, 0.008, rc.Scale(0.95), rc)
	}
	m.SetMat(MatPaint)
	m.BevelBox(W.At(cx, cy, z1+rh+0.03), 0.035, hy+ov+0.01, 0.025, 0.01, st.Trim, st.Trim)
	return z1 + rh + 0.05
}

func araSaw(m *Mesh, st *araSt, x0, x1, y0, y1, z float64, n int, th float64) {
	dx := (x1 - x0) / float64(n)
	f := Frame{v3(0, 0, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	rc := ternRGB(st.F == 5, hexc(0x6a6a48), st.Roof)
	gl := ternRGB(st.F == 2, xsaRed.Scale(0.7), st.Win.Scale(0.8))
	for i := 0; i < n; i++ {
		xa := x0 + dx*float64(i)
		xb := xa + dx
		m.SetMat(ternMat(st.F == 5, MatScrap, MatPaint))
		m.Extrude(f, [][2]float64{{xa, z}, {xb, z}, {xb, z + th}, {xb - 0.04, z + th}}, y0, y1, 0.01, rc, ternRGB(st.G == 0, st.Wall2, st.Wall))
		m.SetMat(MatFlat)
		m.BevelBox(araW().At(xb+0.004, (y0+y1)/2, z+th*0.5), 0.006, (y1-y0)/2-0.05, th*0.36, 0.003, xsaBlk, xsaBlk)
		m.Glow(gl, v3(xb+0.012, y0+0.07, z+th*0.2), v3(xb+0.012, y1-0.07, z+th*0.2), v3(xb+0.012, y1-0.07, z+th*0.78), v3(xb+0.012, y0+0.07, z+th*0.78))
		m.SetMat(MatMetal)
		for k := 1; k < 5; k++ {
			y := y0 + (y1-y0)*float64(k)/5
			m.Tube(v3(xb+0.016, y, z+th*0.15), v3(xb+0.016, y, z+th*0.82), 0.006, 4, st.Trim)
		}
		m.SetMat(MatPaint)
	}
}

func araBigDoor(m *Mesh, st *araSt, f Frame, a, w, h, open float64) {
	fr := ternRGB(st.F == 2, st.Trim, ternRGB(st.G == 2, st.Band, st.Trim))
	if st.G == 0 && st.F != 2 {
		fr = st.a.Edge
	}
	m.SetMat(MatPaint)
	m.BevelBox(f.At(a, 0.022, h/2+0.025), w/2+0.06, 0.032, h/2+0.045, 0.018, fr, fr)
	m.SetMat(MatFlat)
	m.BevelBox(f.At(a, 0.04, h/2), w/2, 0.03, h/2, 0.01, xsaBlk, xsaBlk)
	m.SetMat(MatPaint)
	sh := h * (1 - open)
	if sh > 0.02 {
		ith := ternRGB(st.G == 0, st.Wall2, st.Metal.Scale(1.1))
		m.BevelBox(f.At(a, 0.07, h-sh/2), w/2-0.01, 0.012, sh/2, 0.005, ith, ith)
		n := int(sh / 0.07)
		for i := 1; i <= n; i++ {
			z := h - float64(i)*sh/float64(n+1)
			m.Groove(f.P(a-w/2+0.02, 0.083, z), f.P(a+w/2-0.02, 0.083, z), f.Y, 0.01, st.Dark)
		}
	}
	if st.F == 2 {
		m.Glow(xsaRed, f.P(a-w/2, 0.06, h+0.06), f.P(a+w/2, 0.06, h+0.06), f.P(a+w/2, 0.06, h+0.082), f.P(a-w/2, 0.06, h+0.082))
		return
	}
	yc := ternRGB(st.F == 5, st.Band, xsaYellow)
	m.SetMat(MatFlat)
	k := 7
	for i := 0; i < k; i++ {
		x := a - w/2 + float64(i)*w/float64(k)
		col := ternRGB(i%2 == 0, yc, xsaBlk)
		m.Face(col, f.P(x, 0.09, 0.006), f.P(x+w/float64(k), 0.09, 0.006), f.P(x+w/float64(k)+0.03, 0.2, 0.003), f.P(x+0.03, 0.2, 0.003))
	}
	m.SetMat(MatPaint)
	for _, d := range []float64{-1, 1} {
		m.GlowDot(hexc(0xffc040), f.P(a+d*(w/2+0.1), 0.03, h*0.9), 0.025)
	}
}

func araLattice(m *Mesh, p V3, w0, w1, h float64, col RGB) {
	m.SetMat(MatMetal)
	cs := [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}
	for _, q := range cs {
		m.Tube(p.Add(v3(q[0]*w0, q[1]*w0, 0)), p.Add(v3(q[0]*w1, q[1]*w1, h)), 0.013, 4, col)
	}
	n := int(h/0.24) + 1
	for i := 0; i < n; i++ {
		t0, t1 := float64(i)/float64(n), float64(i+1)/float64(n)
		wa, wb := w0+(w1-w0)*t0, w0+(w1-w0)*t1
		for k := 0; k < 4; k++ {
			a, b := cs[k], cs[(k+1)%4]
			m.Tube(p.Add(v3(a[0]*wa, a[1]*wa, h*t0)), p.Add(v3(b[0]*wb, b[1]*wb, h*t1)), 0.006, 3, col.Scale(0.85))
		}
	}
	m.SetMat(MatPaint)
}

func araRails(m *Mesh, a, b V3, g float64) {
	f := FrameAlong(a, b, v3(0, 0, 1))
	l := b.Sub(a).Len()
	m.SetMat(MatMetal)
	n := int(l/0.12) + 1
	for i := 0; i <= n; i++ {
		x := l * float64(i) / float64(n)
		m.BevelBox(f.At(x, 0, 0.008), 0.018, g/2+0.05, 0.008, 0.003, hexc(0x4a4038), hexc(0x5a5044))
	}
	for _, d := range []float64{-1, 1} {
		m.BevelBox(f.At(l/2, d*g/2, 0.022), l/2, 0.012, 0.01, 0.004, hexc(0x8a8e94), hexc(0xa8acb2))
	}
	m.SetMat(MatPaint)
}

func araVent(m *Mesh, st *araSt, p V3, hx, hy float64) {
	m.SetMat(MatGrate)
	m.BevelBox(araW().At(p.X, p.Y, p.Z+0.03), hx, hy, 0.03, 0.01, st.Trim, ternRGB(st.F == 2, hexc(0x26282e), hexc(0x3a3e42)))
	m.SetMat(MatPaint)
}

func araSecPoly(n int, r float64) [][2]float64 {
	p := make([][2]float64, n)
	for k := 0; k < n; k++ {
		phi := math.Pi/float64(n) + 2*math.Pi*float64(k)/float64(n)
		p[k] = [2]float64{r * math.Sin(phi), -r * math.Cos(phi)}
	}
	return p
}

func araPrism(m *Mesh, st *araSt, p V3, r, h float64, n int, top float64) float64 {
	vf := Frame{p, v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}
	m.SetMat(araMat(st))
	m.LoftF(vf, []float64{0, h}, [][][2]float64{araSecPoly(n, r), araSecPoly(n, r*top)}, st.Wall, true)
	m.SetMat(MatPaint)
	band := func(t, w float64, col RGB, glow bool) {
		cw := r*(1-(1-top)*t) + 0.01
		rb := r*(1-(1-top)*(t+w/h)) + 0.01
		k0 := len(m.cur.F)
		m.LoftF(vf.At(h*t, 0, 0), []float64{0, w}, [][][2]float64{araSecPoly(n, cw), araSecPoly(n, rb)}, col, false)
		if glow {
			for i := k0; i < len(m.cur.F); i++ {
				m.cur.F[i].Glow = true
			}
		}
	}
	if st.F == 2 {
		band(0.6, 0.025, xsaRed, true)
		band(0.0, 0.06, st.Trim, false)
	} else {
		band(0.12, 0.05, st.Band, false)
		band(math.Max(0.2, 1-0.1/h), 0.04, ternRGB(st.G == 0, st.Band, st.Trim), false)
	}
	m.LoftF(vf.At(h, 0, 0), []float64{0, 0.04}, [][][2]float64{araSecPoly(n, r*top+0.03), araSecPoly(n, r*top+0.03)}, st.Trim, true)
	return p.Z + h + 0.04
}

func araPrismFace(p V3, r, h float64, n int, top float64, k int) Frame {
	a := 2 * math.Pi * float64(k) / float64(n)
	nn := v3(math.Cos(a), math.Sin(a), 0)
	ap := math.Cos(math.Pi / float64(n))
	return hs1Wall(p.Add(nn.Mul(r*ap+0.004)), nn, r*(1-top)*ap/h)
}

func araMonFO(m *Mesh, st *araSt) {
	m.ZBuf = true
	s := st.S
	c := v3(s/2, s/2, 0)
	up := v3(0, 0, 1)
	blk := hexc(0x1c1d21)
	blk2 := hexc(0x2a2c32)
	wht := hs3FOWhite.Scale(0.92)
	vf := Frame{c, up, v3(0, 1, 0), v3(-1, 0, 0)}
	z := 0.0
	for i, q := range [][2]float64{{3.75, 0.28}, {3.1, 0.26}, {2.4, 0.24}} {
		m.SetMat(MatCeramic)
		m.LoftF(vf.At(z, 0, 0), []float64{0, q[1]}, [][][2]float64{araHex(q[0]), araHex(q[0] - 0.08)}, ternRGB(i%2 == 0, blk2, blk), true)
		m.SetMat(MatPaint)
		m.LoftF(vf.At(z+q[1], 0, 0), []float64{0, 0.035}, [][][2]float64{araHex(q[0] - 0.06), araHex(q[0] - 0.06)}, wht, true)
		m.SetMat(MatCeramic)
		m.LoftF(vf.At(z+q[1]+0.035, 0, 0), []float64{0, 0.012}, [][][2]float64{araHex(q[0] - 0.2), araHex(q[0] - 0.2)}, blk, true)
		m.SetMat(MatPaint)
		z += q[1] + 0.035
		k0 := len(m.cur.F)
		m.LoftF(vf.At(z-0.12, 0, 0), []float64{0, 0.025}, [][][2]float64{araHex(q[0] - 0.075), araHex(q[0] - 0.077)}, xsaRed, false)
		for j := k0; j < len(m.cur.F); j++ {
			m.cur.F[j].Glow = true
		}
	}
	H := 5.0 + 0.3*st.Age
	m.SetMat(MatCeramic)
	m.LoftF(vf.At(z, 0, 0), []float64{0, H * 0.06, H * 0.36, H * 0.38, H * 0.7, H * 0.72, H * 0.9, H}, [][][2]float64{araHex(0.68), araHex(0.6), araHex(0.55), araHex(0.5), araHex(0.46), araHex(0.42), araHex(0.3), araHex(0.02)}, blk2, true)
	m.SetMat(MatPaint)
	for _, a := range []float64{math.Pi / 6, math.Pi/6 + math.Pi/3, math.Pi/6 - math.Pi/3} {
		d := v3(math.Cos(a), math.Sin(a), 0)
		t := v3(-d.Y, d.X, 0)
		for _, seg := range [][4]float64{{0.07, 0.35, 0.6, 0.55}, {0.39, 0.69, 0.5, 0.46}, {0.73, 0.89, 0.42, 0.3}} {
			z0, z1 := z+H*seg[0], z+H*seg[1]
			r0, r1 := seg[2], seg[3]
			p0, p1 := c.Add(d.Mul(r0*math.Cos(math.Pi/6)+0.01)), c.Add(d.Mul(r1*math.Cos(math.Pi/6)+0.01))
			w := 0.035
			m.Glow(xsaRed, p0.Add(t.Mul(-w)).Add(v3(0, 0, z0)), p0.Add(t.Mul(w)).Add(v3(0, 0, z0)), p1.Add(t.Mul(w)).Add(v3(0, 0, z1)), p1.Add(t.Mul(-w)).Add(v3(0, 0, z1)))
		}
	}
	for _, q := range [][2]float64{{0.37, 0.55}, {0.71, 0.46}} {
		m.LoftF(vf.At(z+H*q[0]-0.02, 0, 0), []float64{0, 0.05}, [][][2]float64{araHex(q[1] + 0.03), araHex(q[1] + 0.02)}, wht, true)
	}
	top := c.Add(v3(0, 0, z+H*0.93))
	m.SetMat(MatCrystal)
	k0 := len(m.cur.F)
	m.LatheAxis(top, up, 0.6, [][2]float64{{0, 0.02}, {0.4, 0.16}, {1, 0}}, 6, xsaRed, true)
	hs2GlowFrom(m, k0)
	m.SetMat(MatCeramic)
	for i := 0; i < 3; i++ {
		a := float64(i)*2*math.Pi/3 + 0.3
		d := v3(math.Cos(a), math.Sin(a), 0)
		m.Extrude(Frame{top.Sub(v3(0, 0, 0.4)), d, v3(-d.Y, d.X, 0), up}, [][2]float64{{0.08, 0}, {0.22, 0.1}, {0.18, 0.75}, {0.12, 0.55}}, -0.02, 0.02, 0.006, blk2, blk2)
	}
	m.SetMat(MatPaint)
	for i := 0; i < 3; i++ {
		a := float64(i)*2*math.Pi/3 + math.Pi/4
		d := v3(math.Cos(a), math.Sin(a), 0)
		f := Frame{c.Add(d.Mul(1.75)).Add(v3(0, 0, z)), d, v3(-d.Y, d.X, 0), up}
		bh := 2.3 + 0.15*st.Age
		m.SetMat(MatCeramic)
		m.Extrude(f, [][2]float64{{-0.22, 0}, {0.22, 0}, {0.1, bh * 0.8}, {-0.02, bh}, {-0.12, bh * 0.75}}, -0.07, 0.07, 0.02, blk, blk2)
		m.SetMat(MatPaint)
		m.Glow(xsaRed, f.P(-0.04, 0.072, 0.1), f.P(0.04, 0.072, 0.1), f.P(0.02, 0.072, bh*0.8), f.P(-0.04, 0.072, bh*0.8))
		m.LatheAxis(f.P(0, 0, -0.01), up, 0.08, [][2]float64{{0, 0.34}, {1, 0.3}}, 6, wht, true)
	}
	n := v3(1, 0, 0)
	hs3FOEmblem(m, c.Add(v3(3.1*math.Cos(math.Pi/6)+0.02, 0, 0.42)), n, 0.32)
	m.SetMat(MatPaint)
	for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
		hs1Flag(m, v3(c.X+q[0]*2.6, c.Y+q[1]*2.6, 0.33), 1.1+0.1*st.Age, st.PC)
	}
}

func araMonNR(m *Mesh, st *araSt) {
	m.ZBuf = true
	s := st.S
	c := v3(s/2, s/2, 0)
	W := araW()
	b := st.b
	z0 := xsbGround(m, st.c, b, 0.97)
	ph := 0.75 + 0.05*st.Age
	e := 2.5
	m.SetMat(MatCut)
	m.BevelBox(W.At(c.X, c.Y, z0+0.1), e+0.35, e+0.35, 0.1, 0.03, b.Base, b.Base.Scale(1.06))
	m.SetMat(MatPaint)
	zb := z0 + 0.2
	m.BevelBox(W.At(c.X-0.2, c.Y-0.2, zb+ph/2), e-0.5, e-0.5, ph/2, 0.03, b.Wall, b.Wall)
	m.SetMat(MatGlass)
	m.BevelBox(W.At(c.X-0.2, c.Y-0.2, zb+ph*0.55), e-0.49, e-0.49, ph*0.18, 0.01, b.Glas, b.Glas)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(c.X, c.Y, zb+ph+0.04), e+0.12, e+0.12, 0.05, 0.02, b.Wall, b.Roof)
	m.BevelBox(W.At(c.X, c.Y, zb+ph-0.02), e+0.125, e+0.125, 0.015, 0.006, b.Band, b.Band)
	for i := 0; i < 9; i++ {
		t := -e + 2*e*float64(i)/8
		for _, q := range [][2]float64{{e, t}, {t, e}} {
			m.LatheAxis(v3(c.X+q[0], c.Y+q[1], zb), v3(0, 0, 1), ph, [][2]float64{{0, 0.09}, {0.08, 0.07}, {0.92, 0.065}, {1, 0.09}}, 8, b.Wall, true)
		}
	}
	zr := zb + ph + 0.09
	pf := xsbWallF(v3(c.X+e+0.12, c.Y, zb), v3(1, 0, 0))
	for i := 0; i < 4; i++ {
		top := -0.05 * float64(i)
		m.BevelBox(pf.At(0, 0.29+0.12*float64(i), (top-0.2)/2), 0.7, 0.06, (top+0.2)/2, 0.01, b.Base, b.Base.Scale(1.05))
	}
	m.Extrude(Frame{pf.P(0, 0.06, ph+0.08), pf.X, pf.Y, pf.Z}, [][2]float64{{-0.75, 0}, {0.75, 0}, {0, 0.32}}, -0.12, 0.12, 0.02, b.Wall, b.Wall)
	xsbEmblem(m, b, Frame{pf.P(0, 0.19, ph+0.15), pf.X, pf.Y, pf.Z}, 0.11, st.PC)
	xsbDoor(m, b, xsbWallF(v3(c.X+e-0.5+0.004-0.2, c.Y, zb), v3(1, 0, 0)), 0, 0.22, 0.5)
	tc := v3(c.X-0.25, c.Y-0.25, 0)
	z := zr
	for i, q := range [][3]float64{{1.05, 1.5, 0.92}, {0.78, 1.35, 0.68}, {0.52, 1.1, 0.42}} {
		hb, h, ht := q[0], q[1]+0.08*st.Age, q[2]
		sec := func(w float64) [][2]float64 {
			return secOctC(2*w, 2*w, w*0.3)
		}
		m.SetMat(MatPaint)
		m.LoftF(Frame{tc.Add(v3(0, 0, z)), v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}, []float64{0, h}, [][][2]float64{sec(hb), sec(ht)}, b.Wall, true)
		for _, a := range []float64{math.Pi / 4, -math.Pi / 4, 3 * math.Pi / 4} {
			d := v3(math.Cos(a), math.Sin(a), 0)
			tt := v3(-d.Y, d.X, 0)
			r0, r1 := hb*1.414*0.86, ht*1.414*0.86
			p0, p1 := tc.Add(d.Mul(r0)), tc.Add(d.Mul(r1))
			m.SetMat(MatGlass)
			m.Face(b.Glas.Scale(1.2), p0.Add(tt.Mul(-0.07)).Add(v3(0, 0, z+0.08)), p0.Add(tt.Mul(0.07)).Add(v3(0, 0, z+0.08)), p1.Add(tt.Mul(0.06)).Add(v3(0, 0, z+h-0.08)), p1.Add(tt.Mul(-0.06)).Add(v3(0, 0, z+h-0.08)))
		}
		m.SetMat(MatPaint)
		z += h
		m.LoftF(Frame{tc.Add(v3(0, 0, z)), v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}, []float64{0, 0.06}, [][][2]float64{sec(ht + 0.06), sec(ht + 0.06)}, ternRGB(i == 1, b.Band, b.Roof), true)
		z += 0.06
	}
	n := v3(1, 1, 0).Norm()
	df := Frame{tc.Add(n.Mul(0.62)).Add(v3(0, 0, z-0.75)), v3(-n.Y, n.X, 0), n, v3(0, 0, 1)}
	hs1Disc(m, df, -0.04, 0.5, 0.05, 24, b.Band)
	hs1Starbird(m, df, 0.42, st.PC, b.Fg)
	m.SetMat(MatPaint)
	m.LatheAxis(tc.Add(v3(0, 0, z)), v3(0, 0, 1), 1.3, [][2]float64{{0, 0.16}, {0.2, 0.1}, {1, 0}}, 8, b.Wall, true)
	m.GlowDot(b.Win, tc.Add(v3(0, 0, z+1.32)), 0.06)
	for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}} {
		hs1Flag(m, v3(c.X+q[0]*(e+0.25), c.Y+q[1]*(e+0.25), z0+0.2), 1.0, st.PC)
	}
}

func araMonRes(m *Mesh, st *araSt) {
	m.ZBuf = true
	s := st.S
	c := v3(s/2, s/2, 0)
	W := araW()
	b := st.b
	z0 := xsbGround(m, st.c, b, 0.97)
	up := v3(0, 0, 1)
	hs3Hill(m, c.X-2.5, c.Y-0.6, 1.3, 2.6, 0.9, b.Base2, b.Base.Scale(1.1), 7)
	hs3Hill(m, c.X-0.6, c.Y-2.75, 2.4, 1.0, 0.7, b.Base2, b.Base.Scale(1.1), 11)
	bx, by := c.X+0.9, c.Y+0.6
	zt := xsbBlock(m, b, bx, by, z0, 1.1, 0.85, 0.7)
	bf := xsbWallF(v3(bx+1.1+0.004, by, z0), v3(1, 0, 0))
	xsbDoor(m, b, bf, 0, 0.32, 0.52)
	xsbWin(m, b, xsbWallF(v3(bx, by+0.85+0.004, z0), v3(0, 1, 0)), 0.5, 0.45, 0.12, 0.05)
	xsbWin(m, b, xsbWallF(v3(bx, by+0.85+0.004, z0), v3(0, 1, 0)), -0.4, 0.45, 0.12, 0.05)
	_ = zt
	tp := v3(c.X-0.5, c.Y-0.4, z0)
	ch := 2.3 + 0.12*st.Age
	m.SetMat(MatFerro)
	m.LatheAxis(tp, up, ch, [][2]float64{{0, 0.85}, {0.12, 0.72}, {1, 0.42}}, 8, b.Wall, true)
	m.SetMat(MatPaint)
	for _, t := range []float64{0.2, 0.55, 0.97} {
		r := 0.72 - (0.72-0.42)*(t-0.12)/0.88
		m.LatheAxis(tp.Add(v3(0, 0, ch*t)), up, 0.06, [][2]float64{{0, r + 0.02}, {1, r + 0.015}}, 8, b.Band, true)
	}
	n := v3(1, 1, 0).Norm()
	df := Frame{tp.Add(n.Mul(0.7)).Add(v3(0, 0, ch*0.62)), v3(-n.Y, n.X, 0), n, up}
	hs1Disc(m, df, -0.05, 0.78, 0.07, 24, hexc(0x2a2a26))
	hs1Disc(m, df, 0.02, 0.7, 0.01, 24, b.Band)
	hs1Starbird(m, Frame{df.O.Add(n.Mul(0.035)), df.X, df.Y, df.Z}, 0.6, b.Band.Scale(0.6), b.Fg)
	lz := z0 + ch
	lh := 2.5 + 0.2*st.Age
	lc := hexc(0x4a4a40)
	araLattice(m, v3(tp.X, tp.Y, lz), 0.32, 0.1, lh, lc)
	for _, t := range []float64{0.35, 0.7} {
		w := 0.32 - 0.22*t
		m.SetMat(MatGrate)
		m.BevelBox(W.At(tp.X, tp.Y, lz+lh*t), w+0.12, w+0.12, 0.015, 0.005, lc, lc.Scale(0.8))
		m.SetMat(MatPaint)
	}
	m.SetMat(MatMetal)
	m.Tube(v3(tp.X, tp.Y, lz+lh), v3(tp.X, tp.Y, lz+lh+0.7), 0.02, 5, lc)
	m.SetMat(MatPaint)
	m.GlowDot(hs1Warn, v3(tp.X, tp.Y, lz+lh+0.72), 0.06)
	m.GlowDot(hs1Warn, v3(tp.X, tp.Y, lz+lh*0.7+0.05), 0.04)
	xsbDish(m, b, v3(tp.X+0.2, tp.Y+0.15, lz+lh*0.35), 0.05, 0.42, v3(0.7, 0.6, 0.4))
	xsbDish(m, b, v3(tp.X-0.15, tp.Y-0.12, lz+lh*0.7), 0.05, 0.3, v3(-0.4, 0.8, 0.45))
	xsbDish(m, b, v3(tp.X+0.4, tp.Y-0.3, z0+ch), 0.08, 0.35, v3(0.8, -0.3, 0.5))
	m.SetMat(MatMetal)
	for i := 0; i < 3; i++ {
		a := float64(i)*2*math.Pi/3 + 0.5
		g := v3(tp.X+math.Cos(a)*3.0, tp.Y+math.Sin(a)*3.0, z0)
		g.X = math.Max(0.3, math.Min(s-0.3, g.X))
		g.Y = math.Max(0.3, math.Min(s-0.3, g.Y))
		m.Tube(v3(tp.X, tp.Y, lz+lh*0.8), g.Add(v3(0, 0, 0.12)), 0.008, 3, hexc(0x2a2a26))
		m.SetMat(MatFerro)
		m.BevelBox(W.At(g.X, g.Y, z0+0.07), 0.14, 0.14, 0.07, 0.02, b.Wall.Scale(0.9), b.Wall)
		m.SetMat(MatMetal)
	}
	m.SetMat(MatPaint)
	xsbTankH(m, b, v3(c.X+2.2, c.Y-1.6, z0+0.2), 0.9, 0.18, v3(0, 1, 0))
	m.SetMat(MatMetal)
	m.BevelBox(W.At(c.X+2.4, c.Y-0.6, z0+0.16), 0.3, 0.22, 0.16, 0.03, hexc(0x5a5a3a), hexc(0x6a6a46))
	m.SetMat(MatPaint)
	xsbFan(m, b, v3(c.X+2.4, c.Y-0.6, z0+0.32), 0.12)
	xsbNet(m, c.X+2.35, c.Y-1.1, z0+0.55, 0.55, 0.9, 5)
	for i, q := range [][2]float64{{-3.2, 2.9}, {2.9, 3.1}, {-3.0, -2.8}} {
		xsbTree(m, b, c.X+q[0], c.Y+q[1], z0, 0.9+0.15*float64(i), i)
	}
	hs1Flag(m, v3(bx+1.3, by+0.9, z0), 1.0, st.PC)
}

func araMonReb(m *Mesh, st *araSt) {
	m.ZBuf = true
	s := st.S
	c := v3(s/2, s/2, 0)
	W := araW()
	stone := hexc(0x8a8a74)
	moss := hexc(0x5a6a3a)
	z := 0.0
	tiers := [][3]float64{{3.85, 0.42, 3.55}, {3.45, 0.38, 3.15}, {3.05, 0.34, 2.8}}
	for i, q := range tiers {
		m.SetMat(MatStone)
		hs1Slab(m, c.X, c.Y, z, z+q[1], q[0]*2, q[0]*2, q[2]*2, q[2]*2, 0.05, stone.Scale(1-0.04*float64(i)))
		m.SetMat(MatLeaf)
		for k := 0; k < 4; k++ {
			a := float64(k)*1.7 + float64(i)
			x := c.X + math.Cos(a)*q[0]*0.75
			y := c.Y + math.Sin(a)*q[0]*0.75
			m.rock(x, y, z+q[1]*0.7, 0.35, 0.12, a, 6, moss.Scale(0.9+0.1*float64(k%2)), 71+i*4+k)
		}
		z += q[1]
	}
	m.SetMat(MatPaint)
	n := 9
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		x := c.X + 3.95 - t*1.15
		m.SetMat(MatCut)
		m.BevelBox(W.At(x, c.Y, z*t+z/float64(n)/2), 0.08, 0.75, z/float64(n)/2+0.01, 0.01, stone.Scale(1.08), stone.Scale(1.15))
	}
	m.SetMat(MatPaint)
	for _, d := range []float64{-1, 1} {
		hs1Flag(m, v3(c.X+3.6, c.Y+d*1.0, 0.42), 1.2+0.1*st.Age, st.PC)
	}
	k := 0.7
	zt := z
	hs1Sub(m, func(sm *Mesh) {
		xsbMonument(sm, st.c, st.b)
	}, func(p V3) V3 {
		return v3(c.X+(p.X-c.X)*k, c.Y+(p.Y-c.Y)*k, zt+p.Z*0.85)
	})
}

func araWalker(m *Mesh, st *araSt, p V3, h, yaw float64) {
	f := araW().At(p.X, p.Y, p.Z).Yaw(yaw)
	col := ternRGB(st.F == 2, hexc(0x3a3d44), ternRGB(st.G == 0, hexc(0x8e9298), st.Wall.Scale(0.92)))
	dk := col.Scale(0.6)
	k := h
	m.SetMat(MatPaint)
	for _, d := range []float64{-1, 1} {
		y := d * 0.13 * k
		hip := f.P(0, y, 0.62*k)
		knee := f.P(-0.12*k, y, 0.36*k)
		ank := f.P(0.02*k, y, 0.06*k)
		m.BevelBox(FrameAlong(hip, knee, f.Y).At(hip.Sub(knee).Len()/2, 0, 0), hip.Sub(knee).Len()/2+0.02*k, 0.035*k, 0.04*k, 0.012*k, col, col)
		m.BevelBox(FrameAlong(knee, ank, f.Y).At(knee.Sub(ank).Len()/2, 0, 0), knee.Sub(ank).Len()/2, 0.028*k, 0.032*k, 0.01*k, dk, dk)
		m.BevelBox(f.At(0.03*k, y, 0.025*k), 0.11*k, 0.06*k, 0.025*k, 0.01*k, dk, col)
	}
	hp := f.P(0.0, 0, 0.78*k)
	g := Frame{hp, f.X, f.Y, f.Z}
	m.Extrude(g, [][2]float64{{-0.17 * k, -0.1 * k}, {0.12 * k, -0.1 * k}, {0.22 * k, -0.02 * k}, {0.16 * k, 0.1 * k}, {-0.14 * k, 0.12 * k}, {-0.2 * k, 0.02 * k}}, -0.14*k, 0.14*k, 0.02*k, col, col.Scale(1.05))
	m.SetMat(MatFlat)
	m.BevelBox(g.At(0.19*k, 0, 0.02*k).Pitch(-0.5), 0.01*k, 0.1*k, 0.025*k, 0.005*k, xsaBlk, xsaBlk)
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		a := g.P(0.08*k, d*0.16*k, -0.04*k)
		m.Tube(a, a.Add(f.X.Mul(0.2*k)), 0.016*k, 6, hs1Gun)
	}
	m.SetMat(MatPaint)
	if st.G != 0 {
		m.BevelBox(g.At(-0.02*k, 0, 0.12*k), 0.1*k, 0.1*k, 0.006, 0.003, st.Band, st.Band)
	}
}

func araSpeeder(m *Mesh, st *araSt, p V3, l, yaw float64) {
	f := araW().At(p.X, p.Y, p.Z+0.12*l).Yaw(yaw)
	col := ternRGB(st.F == 2, hexc(0x2a2c32), ternRGB(st.G == 0, hexc(0x5a5e64), st.Wall.Scale(0.85)))
	m.SetMat(MatPaint)
	m.Extrude(f, [][2]float64{{-0.5 * l, -0.03 * l}, {0.1 * l, -0.04 * l}, {0.3 * l, -0.01 * l}, {0.25 * l, 0.03 * l}, {-0.05 * l, 0.06 * l}, {-0.5 * l, 0.05 * l}}, -0.06*l, 0.06*l, 0.01*l, col, col.Scale(1.1))
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		a := f.P(0.2*l, d*0.04*l, 0)
		b := f.P(0.55*l, d*0.05*l, -0.01*l)
		m.Tube(a, b, 0.008*l, 4, hs1Gun)
		m.BevelBox(f.At(0.55*l, d*0.05*l, 0), 0.06*l, 0.006*l, 0.035*l, 0.003*l, col, col)
	}
	m.SetMat(MatFlat)
	m.BevelBox(f.At(-0.12*l, 0, 0.07*l), 0.09*l, 0.04*l, 0.015*l, 0.006*l, xsaBlk, xsaBlk)
	m.SetMat(MatPaint)
	m.GlowDot(hexc(0xff7040), f.P(-0.5*l, 0, 0.01*l), 0.025)
	m.SetMat(MatMetal)
	m.Tube(f.P(0, 0, -0.03*l), v3(f.P(0, 0, 0).X, f.P(0, 0, 0).Y, p.Z), 0.006*l, 4, hs1Gun)
	m.SetMat(MatPaint)
}

func araArtillery(m *Mesh, st *araSt, p V3, k, yaw, el float64) {
	f := araW().At(p.X, p.Y, p.Z).Yaw(yaw)
	col := ternRGB(st.F == 2, hexc(0x3a3d44), ternRGB(st.G == 0, hexc(0x8e9298), st.Wall.Scale(0.9)))
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(f.At(0, d*0.2*k, 0.07*k), 0.34*k, 0.08*k, 0.07*k, 0.03*k, hexc(0x3a3a38), hexc(0x4a4a46))
	}
	m.SetMat(MatPaint)
	m.BevelBox(f.At(0, 0, 0.17*k), 0.32*k, 0.2*k, 0.06*k, 0.02*k, col, col.Scale(1.05))
	m.Extrude(Frame{f.P(-0.05*k, 0, 0.23*k), f.X, f.Y, f.Z}, [][2]float64{{-0.18 * k, 0}, {0.16 * k, 0}, {0.1 * k, 0.12 * k}, {-0.14 * k, 0.12 * k}}, -0.15*k, 0.15*k, 0.015*k, col.Scale(0.95), col)
	m.SetMat(MatMetal)
	b0 := f.P(0.08*k, 0, 0.3*k)
	dir := f.X.Mul(math.Cos(el)).Add(f.Z.Mul(math.Sin(el)))
	m.Tube(b0, b0.Add(dir.Mul(0.6*k)), 0.035*k, 8, hs1Gun)
	m.Tube(b0.Add(dir.Mul(0.5*k)), b0.Add(dir.Mul(0.62*k)), 0.05*k, 8, hs1Gun.Scale(1.2))
	m.SetMat(MatPaint)
	if st.G != 0 {
		m.BevelBox(f.At(-0.05*k, 0.151*k, 0.29*k), 0.1*k, 0.004, 0.02*k, 0.003, st.Band, st.Band)
	}
}

func araAnimal(m *Mesh, p V3, l, yaw float64, fur RGB, seed int) {
	f := araW().At(p.X, p.Y, p.Z).Yaw(yaw)
	m.SetMat(MatFur)
	m.BevelBox(f.At(0, 0, 0.42*l), 0.42*l, 0.2*l, 0.17*l, 0.08*l, fur, fur.Scale(1.08))
	m.BevelBox(f.At(0.1*l, 0, 0.55*l), 0.22*l, 0.17*l, 0.08*l, 0.06*l, fur.Scale(1.05), fur.Scale(1.12))
	h := f.At(0.5*l, 0, 0.38*l).Pitch(0.35)
	m.BevelBox(h, 0.13*l, 0.11*l, 0.09*l, 0.04*l, fur.Scale(0.9), fur)
	m.SetMat(MatSkin)
	m.BevelBox(h.At(0.12*l, 0, -0.02*l), 0.05*l, 0.07*l, 0.05*l, 0.02*l, hexc(0x4a3a30), hexc(0x5a4a3e))
	m.SetMat(MatChitin)
	for _, d := range []float64{-1, 1} {
		a := h.P(0, d*0.1*l, 0.06*l)
		m.TubePath([]V3{a, a.Add(f.Y.Mul(d * 0.09 * l)).Add(v3(0, 0, 0.05*l)), a.Add(f.Y.Mul(d * 0.1 * l)).Add(f.X.Mul(0.08 * l)).Add(v3(0, 0, 0.1*l))}, 0.025*l, 0.008*l, 4, hexc(0xd8ccb0))
	}
	m.SetMat(MatFur)
	for _, q := range [][2]float64{{0.28, 0.12}, {0.28, -0.12}, {-0.28, 0.12}, {-0.28, -0.12}} {
		ph := float64(seed%3) * 0.02 * l
		m.BevelBox(f.At(q[0]*l+ph*ternF(q[1] > 0, 1, -1), q[1]*l, 0.14*l), 0.055*l, 0.05*l, 0.14*l, 0.02*l, fur.Scale(0.8), fur.Scale(0.85))
	}
	m.SetMat(MatPaint)
}

func araTIE(m *Mesh, st *araSt, p V3, s, yaw float64) {
	hc := ternRGB(st.F == 2, hexc(0x3c3f45), hexc(0x8e9298))
	hs1Sub(m, func(sm *Mesh) {
		sm.SetMat(MatPaint)
		sm.LatheAxis(v3(-0.13, 0, 0), v3(1, 0, 0), 0.26, [][2]float64{{0, 0.06}, {0.2, 0.11}, {0.5, 0.13}, {0.8, 0.11}, {1, 0.07}}, 8, hc, true)
		sm.SetMat(MatFlat)
		sm.LatheAxis(v3(0.12, 0, 0), v3(1, 0, 0), 0.02, [][2]float64{{0, 0.075}, {1, 0.065}}, 8, hexc(0x161c24), true)
		sm.SetMat(MatMetal)
		sm.Tube(v3(0, -0.3, 0), v3(0, 0.3, 0), 0.03, 6, hc)
		sm.SetMat(MatPaint)
		for _, d := range []float64{-1, 1} {
			hs3HexWing(sm, v3(0, d*0.3, 0.02), d, 0.3, 0.01, hc.Scale(0.85), hexc(0x1c1e22), st.PC)
		}
	}, func(q V3) V3 {
		q = q.Mul(s)
		ca, sa := math.Cos(yaw), math.Sin(yaw)
		return v3(p.X+q.X*ca-q.Y*sa, p.Y+q.X*sa+q.Y*ca, p.Z+q.Z)
	})
}

func araFighter(m *Mesh, st *araSt, p V3, s, yaw float64) {
	switch st.G {
	case 0:
		araTIE(m, st, p.Add(v3(0, 0, 0.33*s)), s, yaw)
		m.SetMat(MatMetal)
		m.Tube(p, p.Add(v3(0, 0, 0.22*s)), 0.03*s, 6, hexc(0x4a4e54))
		m.SetMat(MatPaint)
	case 1:
		hull := hexc(0xe4e2dc)
		acc := ternRGB(st.F == 5, hexc(0xd9782a), hexc(0xc83a30))
		hs1Sub(m, func(sm *Mesh) {
			hs3XWing(sm, &SFCtx{PC: st.PC}, 1, st.F == 5, hull, st.PC, acc)
		}, func(q V3) V3 {
			q = q.Mul(s)
			ca, sa := math.Cos(yaw), math.Sin(yaw)
			return v3(p.X+q.X*ca-q.Y*sa, p.Y+q.X*sa+q.Y*ca, p.Z+0.1+q.Z)
		})
	default:
		f := araW().At(p.X, p.Y, p.Z+0.12*s).Yaw(yaw)
		hc := hexc(0xd8dadc)
		m.SetMat(MatPaint)
		m.Extrude(f, [][2]float64{{-0.42 * s, -0.04 * s}, {0.2 * s, -0.04 * s}, {0.45 * s, 0}, {0.2 * s, 0.05 * s}, {-0.42 * s, 0.05 * s}}, -0.05*s, 0.05*s, 0.01*s, hc, hc)
		m.SetMat(MatGlass)
		m.BevelBox(f.At(0.12*s, 0, 0.055*s), 0.08*s, 0.03*s, 0.015*s, 0.008*s, hexc(0x2a3a4a), hexc(0x3a5a7a))
		m.SetMat(MatPaint)
		for _, d := range []float64{-1, 1} {
			w := Frame{f.P(-0.2*s, 0, 0), f.X, f.Z.Mul(d), f.Y.Mul(-d)}
			m.Extrude(w, [][2]float64{{-0.18 * s, 0.04 * s}, {0.12 * s, 0.04 * s}, {-0.05 * s, 0.38 * s}, {-0.2 * s, 0.38 * s}}, -0.008*s, 0.008*s, 0.003*s, hc, hc)
			m.BevelBox(f.At(-0.24*s, 0, d*0.3*s).Yaw(0), 0.1*s, 0.006*s, 0.025*s, 0.003*s, st.Band, st.Band)
			m.LatheAxis(f.P(-0.46*s, d*0.08*s, 0), f.X, 0.2*s, [][2]float64{{0, 0.035 * s}, {1, 0.03 * s}}, 8, hc.Scale(0.85), true)
			m.GlowDot(hexc(0x80c0ff), f.P(-0.47*s, d*0.08*s, 0), 0.03*s)
		}
		m.SetMat(MatMetal)
		m.Tube(p, p.Add(v3(0, 0, 0.1*s)), 0.02*s, 5, hexc(0x5a5e64))
		m.SetMat(MatPaint)
	}
}

func araCtrlTower(m *Mesh, st *araSt, p V3, h float64) {
	up := v3(0, 0, 1)
	n := ternI(st.G == 0, 8, 14)
	switch {
	case st.F == 5:
		araLattice(m, p, 0.2, 0.1, h, hexc(0x4a4a40))
	default:
		m.SetMat(araMat(st))
		m.LatheAxis(p, up, h, [][2]float64{{0, 0.3}, {0.08, 0.22}, {0.2, 0.15}, {1, 0.13}}, n, st.Wall, true)
		m.SetMat(MatPaint)
		m.LatheAxis(p.Add(v3(0, 0, h*0.5)), up, 0.05, [][2]float64{{0, 0.143}, {1, 0.141}}, n, ternRGB(st.F == 2, xsaRed, st.Band), false)
	}
	cz := p.Z + h
	cp := v3(p.X, p.Y, cz)
	m.SetMat(MatPaint)
	col := ternRGB(st.F == 5, st.Wall2, st.Wall)
	m.LatheAxis(cp, up, 0.32, [][2]float64{{0, 0.14}, {0.22, 0.34}, {0.78, 0.38}, {1, 0.28}}, n, col, true)
	fva := ternRGB(st.F == 2, xsaRed, st.Win)
	for k := 0; k < n; k++ {
		a := float64(k) / float64(n) * 2 * math.Pi
		a2 := a + 2*math.Pi/float64(n)*0.7
		q := func(an, r, z float64) V3 {
			return v3(cp.X+math.Cos(an)*r, cp.Y+math.Sin(an)*r, z)
		}
		m.Glow(fva.Scale(0.85), q(a, 0.352, cz+0.1), q(a2, 0.352, cz+0.1), q(a2, 0.382, cz+0.22), q(a, 0.382, cz+0.22))
	}
	m.LatheAxis(cp.Add(v3(0, 0, 0.32)), up, 0.06, [][2]float64{{0, 0.28}, {1, 0.12}}, n, st.Trim, true)
	araMast(m, st, cp.Add(v3(0, 0, 0.38)), 0.32)
	if st.A >= 2 {
		araDish(m, st, cp.Add(v3(0.18, -0.08, 0.36)), 0.06, 0.12, v3(1, -0.5, 0.6))
	}
}

func araBld(m *Mesh, k BKind, c *SFBCtx) bool {
	st := araStyle(c)
	if st == nil {
		return false
	}
	var fn func(m *Mesh, st *araSt)
	switch k {
	case BHouse:
		fn = araHouse
	case BMining:
		fn = araOre
	case BMill:
		fn = araFood
	case BStable:
		fn = araMech
	case BBlacksmith:
		fn = araWar
	case BUniversity:
		fn = araResearch
	case BSiege:
		fn = araHeavy
	case BAirbase:
		fn = araAirbase
	case BNursery:
		fn = araNursery
	case BDefInf:
		if st.F == 4 {
			fn = araGunNest
		}
	case BDefVeh:
		fn = araMediumTurret
	case BDefAir:
		fn = araAATurret
	case BSpecA:
		fn = araPowerCore
	case BCastle:
		if st.G == 0 {
			fn = araFortress
		}
	case BWonder:
		fn = map[int]func(m *Mesh, st *araSt){2: araMonFO, 3: araMonReb, 4: araMonNR, 5: araMonRes}[st.F]
	}
	if fn == nil {
		return false
	}
	m.ZBuf = true
	fn(m, st)
	m.SetMat(MatPaint)
	return true
}

func arbBSHQ(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	W := WorldFrame()
	a := float64(c.Age)
	xseBGround(m, S)
	xseBBase(m, S/2, S/2, S*0.86, S*0.86, 0.14)
	z := 0.14
	for _, q := range [][4]float64{{0.25, 0.52, 0.42, 0.95}, {0.55, 0.22, 0.75, 0.38}} {
		cx, cy, hx, hy := S*q[0], S*q[1], q[2], q[3]
		hs3Batter(m, cx, cy, hx, hy, z, z+0.75, 0.04, 0.06, xseBWall, true)
		m.SetMat(MatPaint)
		m.BevelBox(W.At(cx, cy, z+0.76), hx-0.02, hy-0.02, 0.02, 0.008, hs3BSGold.Scale(0.85), hs3BSGold)
		xseBWins(m, cx, cy, hx-0.04, hy-0.04, z, 0.75, 3, false)
	}
	tc := v3(S*0.56, S*0.58, z)
	H := 2.9 + 0.25*a
	hx, hy := 0.62, 0.55
	hs3Batter(m, tc.X, tc.Y, hx, hy, z, z+H, 0.16, 0.12, xseBWall2, true)
	m.SetMat(MatPaint)
	for _, t := range []float64{0.33, 0.66} {
		in := 0.16 * t
		m.BevelBox(W.At(tc.X, tc.Y, z+H*t), hx-in+0.01, hy-in+0.01, 0.025, 0.008, hs3BSRed, hs3BSRed.Scale(1.1))
	}
	m.SetMat(MatFlat)
	for _, n := range []V3{v3(1, 0, 0), v3(0, 1, 0)} {
		sd := v3(-n.Y, n.X, 0)
		half := ternF(n.X > 0, hy, hx)
		ext := ternF(n.X > 0, hx, hy)
		for _, u := range []float64{-0.5, 0, 0.5} {
			p0 := tc.Add(n.Mul(ext + 0.004)).Add(sd.Mul(u * half)).Add(v3(0, 0, 0.35))
			p1 := tc.Add(n.Mul(ext - 0.16 + 0.004)).Add(sd.Mul(u * (half - 0.16))).Add(v3(0, 0, H-0.25))
			w := sd.Mul(0.04)
			m.Glow(xseBWinC.Scale(0.7), p0.Sub(w), p0.Add(w), p1.Add(w), p1.Sub(w))
		}
	}
	top := tc.Add(v3(0, 0, H))
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(top.X, top.Y, 0), secOctC(2*(hx-0.16)+0.12, 2*(hy-0.16)+0.12, 0.08), top.Z, top.Z+0.12, 0.02, hs3BSGold.Scale(0.85), hs3BSGold)
	for i := 0; i < 8; i++ {
		ang := float64(i) / 8 * 2 * math.Pi
		p := top.Add(v3(math.Cos(ang)*(hx-0.12), math.Sin(ang)*(hy-0.12), 0.12))
		m.LatheAxis(p, arbUp, 0.25, [][2]float64{{0, 0.05}, {1, 0}}, 4, hs3BSGold, true)
	}
	xseBSpire(m, top.Add(v3(0, 0, 0.12)), 0.12, 0.55+0.1*a)
	hs3BSEmblem(m, tc.Add(v3(hx-0.16+0.02, 0, H-0.45)), v3(1, 0, 0.16).Norm(), 0.2)
	dp := v3(tc.X+hx, tc.Y, z)
	xseBDoor(m, dp, 0.18, 0.42)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(dp.X+0.22, dp.Y, z+0.55), 0.24, 0.3, 0.02, 0.008, hs3BSGold.Scale(0.85), hs3BSGold)
	for _, d := range []float64{-1, 1} {
		m.Tube(v3(dp.X+0.42, dp.Y+d*0.27, z), v3(dp.X+0.42, dp.Y+d*0.27, z+0.54), 0.02, 6, xseBWall2)
		xseBBrazier(m, v3(dp.X+0.62, dp.Y+d*0.45, z), 0.22)
	}
	xseBBanner(m, tc.Add(v3(0, hy+0.004, H*0.6)), v3(0, 1, 0), 0.22, 0.5, c.PC)
	xseBObelisk(m, v3(S*0.1, S*0.1, z), 1.0+0.1*a, 0.08)
}

func arbBSRoof(m *Mesh, cx, cy, hx, hy, z float64) {
	W := WorldFrame()
	m.SetMat(MatPaint)
	m.BevelBox(W.At(cx, cy, z+0.02), hx+0.02, hy+0.02, 0.02, 0.008, hs3BSGold.Scale(0.85), hs3BSGold)
	m.SetMat(MatMarble)
	m.BevelBox(W.At(cx, cy, z+0.045), hx-0.05, hy-0.05, 0.012, 0.005, xseBWall2, xseBWall2.Scale(1.15))
	m.SetMat(MatPaint)
}

func arbBSMech(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	W := WorldFrame()
	a := float64(c.Age)
	xseBGround(m, S)
	z := 0.05
	cx, cy, hx, hy := S*0.32, S*0.5, 0.62, 1.28
	H := 0.8 + 0.05*a
	hs3Batter(m, cx, cy, hx, hy, z, z+H, 0.03, 0.05, xseBWall, true)
	arbBSRoof(m, cx, cy, hx, hy, z+H)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(cx, cy, z+H*0.85), hx-0.02, hy-0.02, 0.025, 0.008, hs3BSRed, hs3BSRed)
	fx := Frame{v3(cx+hx-0.01, cy, z), v3(0, -1, 0), v3(1, 0, 0), arbUp}
	for _, u := range []float64{-0.8, 0, 0.8} {
		arbShutter(m, fx, u, 0.58, 0.56, hs3BSGold.Scale(0.8), xseBWall2.Scale(1.3))
	}
	m.SetMat(MatMetal)
	for _, x := range []float64{cx - 0.3, cx + 0.3} {
		m.BevelBox(W.At(x, cy, z+H+0.12), 0.03, hy-0.1, 0.03, 0.008, xseBWall2, xseBWall2.Scale(1.2))
	}
	m.BevelBox(W.At(cx, cy+0.35, z+H+0.18), 0.4, 0.06, 0.04, 0.01, hs3BSGold.Scale(0.8), hs3BSGold)
	xseBWins(m, cx, cy, hx-0.03, hy-0.03, z, H, 4, true)
	arbVehicle(m, W.At(S*0.78, S*0.4, z).Yaw(0.5), 0.85, xseBWall2.Scale(1.4), hs3BSRed, c.PC, 1)
	xseBCrates(m, v3(S*0.84, S*0.86, z), 0.3)
	xseBLamp(m, v3(S*0.92, S*0.12, z), 0.8)
	xseBBanner(m, v3(cx, cy+hy+0.004, z+H-0.05), v3(0, 1, 0), 0.2, 0.42, c.PC)
}

func arbBSWar(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	W := WorldFrame()
	a := float64(c.Age)
	xseBGround(m, S)
	z := 0.05
	cx, cy, hx, hy := S*0.36, S*0.4, 0.7, 0.75
	H := 0.8 + 0.05*a
	hs3Batter(m, cx, cy, hx, hy, z, z+H, 0.06, 0.08, xseBWall, true)
	arbBSRoof(m, cx, cy, hx-0.06, hy-0.06, z+H)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(cx, cy, z+H*0.7), hx-0.03, hy-0.03, 0.025, 0.008, hs3BSRed, hs3BSRed)
	fx := v3(cx+hx-0.02, cy, z)
	m.SetMat(MatPaint)
	m.Extrude(Frame{fx, v3(0, -1, 0), v3(1, 0, 0), arbUp}, [][2]float64{{-0.32, 0}, {0.32, 0}, {0.32, 0.35}, {0, 0.55}, {-0.32, 0.35}}, -0.01, 0.04, 0.008, hs3BSGold.Scale(0.85), hs3BSGold)
	m.SetMat(MatFlat)
	m.Glow(xseBFire, fx.Add(v3(0.045, 0.24, 0.02)), fx.Add(v3(0.045, -0.24, 0.02)), fx.Add(v3(0.045, -0.24, 0.3)), fx.Add(v3(0.045, 0, 0.46)), fx.Add(v3(0.045, 0.24, 0.3)))
	xseBWins(m, cx, cy, hx-0.04, hy-0.04, z, H, 3, true)
	cp := v3(cx-0.1, cy-0.05, z+H+0.06)
	ch := 1.1 + 0.15*a
	m.SetMat(MatMarble)
	m.LatheAxis(cp, arbUp, ch, [][2]float64{{0, 0.26}, {0.15, 0.2}, {0.9, 0.17}, {1, 0.21}}, 8, xseBWall2, false)
	m.SetMat(MatPaint)
	for _, t := range []float64{0.35, 0.7} {
		hs2Ring(m, cp.Add(v3(0, 0, ch*t)), arbUp, 0.185, 0.05, 8, hs3BSGold)
	}
	m.SetMat(MatFlat)
	m.LatheAxis(cp.Add(v3(0, 0, ch-0.01)), arbUp, 0.012, [][2]float64{{0, 0.17}, {1, 0.17}}, 8, xseBFire, true)
	m.GlowDot(xseBFire, cp.Add(v3(0, 0, ch+0.12)), 0.1)
	arbAnvil(m, v3(S*0.8, S*0.42, z), 0.75, hexc(0x6a6a70))
	arbRack(m, Frame{v3(S*0.42, S*0.86, z), v3(1, 0, 0), v3(0, 1, 0), arbUp}, 0.6, 0.6, 4, hs3BSGold.Scale(0.8), hexc(0x8a8e94), 0)
	arbRack(m, Frame{v3(S*0.86, S*0.72, z), v3(0, 1, 0), v3(1, 0, 0), arbUp}, 0.45, 0.6, 3, hs3BSGold.Scale(0.8), hexc(0x8a8e94), 0)
	for _, y := range []float64{cy - 0.45, cy + 0.45} {
		xseBBrazier(m, v3(cx+hx+0.2, y, z), 0.25)
	}
	xseBBanner(m, v3(cx, cy+hy-0.06+0.004, z+H-0.05), v3(0, 1, 0), 0.2, 0.42, c.PC)
	arbTarget(m, v3(S*0.92, S*0.12, z), 0.3, v3(-1, 0.3, 0), xseBWall2, hs3BSGold.Scale(0.8))
}

func arbBSHeavy(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	W := WorldFrame()
	a := float64(c.Age)
	xseBGround(m, S)
	z := 0.05
	cx, cy, hx, hy := S*0.16, S*0.5, 0.45, 1.3
	H := 0.9 + 0.05*a
	hs3Batter(m, cx, cy, hx, hy, z, z+H, 0.05, 0.05, xseBWall, true)
	arbBSRoof(m, cx, cy, hx-0.05, hy-0.05, z+H)
	xseBDoor(m, v3(cx+hx-0.02, cy, z), 0.26, 0.55)
	xseBWins(m, cx, cy, hx-0.03, hy-0.03, z, H, 4, true)
	for i, y := range []float64{cy - 0.8, cy + 0.7} {
		xseBTank(m, v3(cx-0.1, y, z+H), 0.1, 0.4+0.1*a+0.1*float64(i))
	}
	gx := S * 0.66
	arbGantry(m, v3(gx, S*0.1, z), v3(gx, S*0.9, z), 1.7+0.08*a, 0.32, 0.5, hs3BSGold.Scale(0.9), xseBWall)
	arbArtillery(m, W.At(gx-0.05, S*0.5, z).Yaw(0.2), 1.3, xseBWall2.Scale(1.3), hs3BSRed)
	m.SetMat(MatMarble)
	m.BevelBox(W.At(gx-0.05, S*0.5, z+0.015), 0.55, 0.38, 0.015, 0.006, xseBWall2, xseBWall2.Scale(1.1))
	xseBTank(m, v3(S*0.92, S*0.14, z), 0.16, 0.55)
	xseBCrates(m, v3(S*0.9, S*0.82, z), 0.2)
	xseBBanner(m, v3(cx, cy+hy-0.03+0.004, z+H-0.05), v3(0, 1, 0), 0.2, 0.4, c.PC)
}

func arbBSAir(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	W := WorldFrame()
	a := float64(c.Age)
	xseBGround(m, S)
	z := 0.05
	cx, cy, hx, hy := S*0.3, S*0.5, 0.85, 1.3
	H := 1.05 + 0.05*a
	for _, q := range [][2]float64{{1, 1}, {1, 0}, {1, -1}, {-1, 1}, {-1, 0}, {-1, -1}} {
		p := v3(cx+q[0]*(hx-0.06), cy+q[1]*(hy-0.06), z)
		m.SetMat(MatMarble)
		m.LatheAxis(p, arbUp, H, [][2]float64{{0, 0.08}, {0.08, 0.06}, {0.92, 0.055}, {1, 0.08}}, 8, xseBWall2, true)
		m.SetMat(MatPaint)
		hs2Ring(m, p.Add(v3(0, 0, H*0.6)), arbUp, 0.062, 0.03, 8, hs3BSGold)
	}
	m.SetMat(MatMarble)
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(2*hx+0.1, 2*hy+0.1, 0.2), z+H, z+H+0.1, 0.02, xseBWall2, xseBWall2.Scale(1.1))
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(2*hx+0.12, 2*hy+0.12, 0.2), z+H+0.03, z+H+0.06, 0.006, hs3BSGold.Scale(0.85), hs3BSGold)
	hs3Batter(m, cx, cy, hx-0.1, hy-0.1, z+H+0.1, z+H+0.3, 0.25, 0.08, xseBWall, true)
	hs3BSEmblem(m, v3(cx, cy, z+H+0.305), arbUp, 0.3)
	body, acc := xseBWall2.Scale(1.5), hs3BSGold
	arbFighter(m, W.At(cx+0.05, cy, z).Yaw(0.1), 1.25, body, acc, xseBWinC, 4)
	xseBPad(m, v3(S*0.76, S*0.66, z), 0.7)
	if c.Age >= 1 {
		arbFighter(m, W.At(S*0.76, S*0.66, z+0.06).Yaw(0.8), 1.0, body, acc, xseBWinC, 4)
	}
	tp := v3(S*0.86, S*0.16, z)
	th := 1.6 + 0.12*a
	xseBSpire(m, tp, 0.14, th)
	arbCab(m, tp.Add(v3(0, 0, th*0.7)), 0.2, 0.3, xseBWall2, xseBWinC.Scale(0.6), hs3BSGold.Scale(0.85))
	xseBBanner(m, v3(cx+hx+0.06, cy-0.65, z+H), v3(1, 0, 0), 0.2, 0.4, c.PC)
	xseBLamp(m, v3(S*0.56, S*0.92, z), 0.7)
}

func arbBSHeavyTurret(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	W := WorldFrame()
	p := v3(S/2, S/2, 0)
	xseBGround(m, S)
	hs3Batter(m, p.X, p.Y, 0.85, 0.85, 0.05, 0.5, 0.15, 0.12, xseBWall, true)
	m.SetMat(MatPaint)
	hs3Batter(m, p.X, p.Y, 0.79, 0.79, 0.3, 0.36, 0.02, 0.11, hs3BSRed, false)
	arbBSRoof(m, p.X, p.Y, 0.7, 0.7, 0.49)
	m.SetMat(MatMetal)
	m.LatheAxis(v3(p.X, p.Y, 0.52), arbUp, 0.06, [][2]float64{{0, 0.45}, {1, 0.42}}, 8, xseBDk, true)
	tf := W.At(p.X, p.Y, 0.58).Yaw(0.5)
	m.SetMat(MatPaint)
	m.Extrude(Frame{tf.O, tf.X, tf.Y, tf.Z}, [][2]float64{{-0.48, 0}, {0.42, 0}, {0.5, 0.1}, {0.25, 0.34}, {-0.4, 0.34}, {-0.48, 0.24}}, -0.34, 0.34, 0.03, xseBWall2, xseBWall2.Scale(1.15))
	m.BevelBox(tf.At(-0.08, 0, 0.345), 0.3, 0.26, 0.008, 0.003, hs3BSRed, hs3BSRed)
	hs3BSEmblem(m, tf.P(-0.08, 0.345, 0.17), tf.Y, 0.1)
	bo := tf.P(0.42, 0, 0.17)
	m.SetMat(MatMetal)
	m.LatheAxis(bo.Sub(tf.X.Mul(0.05)), tf.X, 0.2, [][2]float64{{0, 0.1}, {1, 0.085}}, 8, xseBDk, true)
	m.Tube(bo, bo.Add(tf.X.Mul(0.85)), 0.055, 10, hs1Gun)
	m.SetMat(MatPaint)
	m.LatheAxis(bo.Add(tf.X.Mul(0.75)), tf.X, 0.14, [][2]float64{{0, 0.075}, {1, 0.07}}, 8, hs3BSGold, true)
	m.SetMat(MatFlat)
	m.GlowDot(xseBWinC, tf.P(0.2, 0, 0.36), 0.03)
}

func arbBSOre(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	W := WorldFrame()
	xseBGround(m, S)
	z := 0.05
	hp := v3(S*0.42, S*0.42, z)
	H := 1.25 + 0.08*float64(c.Age)
	m.SetMat(MatMarble)
	for _, q := range [][2]float64{{1, 1}, {-1, 1}, {-1, -1}, {1, -1}} {
		m.BevelBox(W.At(hp.X+q[0]*0.3, hp.Y+q[1]*0.3, z+H*0.4), 0.04, 0.04, H*0.4, 0.01, xseBWall2, xseBWall2.Scale(1.1))
	}
	m.SetMat(MatPaint)
	m.LoftF(hs1VF(hp.X, hp.Y, z+H*0.55), []float64{0, H * 0.3, H * 0.45}, [][][2]float64{secOctC(0.2, 0.2, 0.06), secOctC(0.85, 0.85, 0.25), secOctC(0.85, 0.85, 0.25)}, xseBWall, true)
	m.LoftF(hs1VF(hp.X, hp.Y, z+H-0.01), []float64{0, 0.05}, [][][2]float64{secOctC(0.9, 0.9, 0.26), secOctC(0.9, 0.9, 0.26)}, hs3BSGold, false)
	m.SetMat(MatFlat)
	m.ExtrudeZ(W.At(hp.X, hp.Y, 0), secOctC(0.8, 0.8, 0.23), z+H-0.03, z+H-0.02, 0, hexc(0x141012), hexc(0x141012))
	m.SetMat(MatPaint)
	m.BevelBox(W.At(hp.X, hp.Y, z+H*0.82), 0.43, 0.43, 0.02, 0.006, hs3BSRed, hs3BSRed)
	m.SetMat(MatMarble)
	m.BevelBox(W.At(hp.X, hp.Y, z+0.2), 0.24, 0.24, 0.2, 0.02, xseBWall2, xseBWall2.Scale(1.1))
	m.SetMat(MatFlat)
	m.Glow(xseBFire, v3(hp.X+0.245, hp.Y-0.15, z+0.1), v3(hp.X+0.245, hp.Y+0.15, z+0.1), v3(hp.X+0.245, hp.Y+0.15, z+0.16), v3(hp.X+0.245, hp.Y-0.15, z+0.16))
	arbConveyor(m, v3(S*0.1, S*0.92, z+0.04), v3(hp.X-0.25, hp.Y+0.3, z+H*0.9), 0.13, hexc(0x1a1a1a), xseBWall2.Scale(1.3))
	bp := v3(S*0.82, S*0.2, z)
	m.SetMat(MatMarble)
	m.BevelBox(W.At(bp.X, bp.Y, z+0.2), 0.16, 0.16, 0.2, 0.02, xseBWall, xseBWall.Scale(1.1))
	m.SetMat(MatPaint)
	m.LatheAxis(v3(bp.X, bp.Y, z+0.4), arbUp, 0.18, [][2]float64{{0, 0.2}, {1, 0}}, 4, hs3BSGold, true)
	xseBWin(m, v3(bp.X+0.16, bp.Y, z+0.12), v3(1, 0, 0), 0.08, 0.18)
	m.SetMat(MatRock)
	for i := 0; i < 6; i++ {
		a := float64(i) * 2.1
		q := v3(S*0.2+math.Cos(a)*0.1, S*0.84+math.Sin(a)*0.12, z+0.03+float64(i%2)*0.04)
		m.BevelBox(W.At(q.X, q.Y, q.Z).Yaw(a), 0.05, 0.045, 0.04, 0.012, hexc(0x6a6670), hexc(0x7a7680))
	}
	xscCrystal(m, v3(S*0.5, S*0.88, z), 0.28, hexc(0x60c8ff))
	xseBBanner(m, v3(hp.X+0.44, hp.Y, z+H-0.02), v3(1, 0, 0), 0.14, 0.3, c.PC)
}

func arbBSFood(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	a := float64(c.Age)
	xseBGround(m, S)
	z := 0.05
	ps := []V3{v3(S*0.26, S*0.28, z), v3(S*0.56, S*0.26, z), v3(S*0.3, S*0.62, z)}
	hs := []float64{1.1 + 0.1*a, 0.9 + 0.08*a, 0.75 + 0.06*a}
	for i, p := range ps {
		xseBTank(m, p, 0.22-0.02*float64(i), hs[i])
	}
	m.SetMat(MatPaint)
	m.Tube(ps[0].Add(v3(0, 0, hs[0]*0.9)), ps[1].Add(v3(0, 0, hs[1]*0.9)), 0.025, 6, hs3BSGold.Scale(0.9))
	m.Tube(ps[0].Add(v3(0, 0, hs[0]*0.8)), ps[2].Add(v3(0, 0, hs[2]*0.8)), 0.025, 6, hs3BSGold.Scale(0.9))
	cp := v3(S*0.7, S*0.68, z)
	for _, q := range [][2]float64{{1, 1}, {-1, 1}, {-1, -1}, {1, -1}} {
		m.SetMat(MatMarble)
		m.Tube(cp.Add(v3(q[0]*0.25, q[1]*0.22, 0)), cp.Add(v3(q[0]*0.25, q[1]*0.22, 0.5)), 0.025, 6, xseBWall2)
	}
	arbBSRoof(m, cp.X, cp.Y, 0.3, 0.27, z+0.5)
	xseBCrates(m, cp.Add(v3(-0.05, -0.05, 0)), 0.4)
	m.SetMat(MatPaint)
	m.Tube(ps[2].Add(v3(0.18, 0.05, hs[2]*0.5)), cp.Add(v3(-0.25, -0.1, 0.45)), 0.022, 6, hs3BSGold.Scale(0.85))
	xseBBanner(m, v3(cp.X+0.3, cp.Y, z+0.48), v3(1, 0, 0), 0.14, 0.28, c.PC)
	xseBLamp(m, v3(S*0.9, S*0.14, z), 0.6)
}

var arbBld = map[string]map[BKind]func(m *Mesh, c *SFBCtx){}

func arbAdd(key string, fn func(m *Mesh, c *SFBCtx), ks ...BKind) {
	if arbBld[key] == nil {
		arbBld[key] = map[BKind]func(m *Mesh, c *SFBCtx){}
	}
	for _, k := range ks {
		arbBld[key][k] = fn
	}
}

func arbWrapAll() {
	for key, tab := range arbBld {
		tab := tab
		prev := pvHDBld[key]
		pvHDBld[key] = func(m *Mesh, k BKind, c *SFBCtx) bool {
			if fn := tab[k]; fn != nil {
				fn(m, c)
				return true
			}
			return prev != nil && prev(m, k, c)
		}
	}
}

var arbUp = v3(0, 0, 1)

func arbGantry(m *Mesh, a, b V3, h, leg, t float64, col, dark RGB) {
	f := FrameAlong(a, b, arbUp)
	L := b.Sub(a).Len()
	m.SetMat(MatMetal)
	for _, x := range []float64{0, L} {
		for _, s := range []float64{-1, 1} {
			m.Tube(f.P(x, s*leg, 0.04), f.P(x, s*0.05, h-0.04), 0.028, 6, col)
		}
		m.Tube(f.P(x, -leg*0.62, h*0.32), f.P(x, leg*0.62, h*0.32), 0.016, 5, col)
		m.BevelBox(f.At(x, 0, 0.03), 0.055, leg+0.06, 0.03, 0.01, dark, dark)
	}
	m.BevelBox(f.At(L/2, 0, h+0.02), L/2+0.09, 0.07, 0.05, 0.012, col, col.Scale(1.08))
	m.BevelBox(f.At(L/2, 0, h-0.16), L/2+0.02, 0.035, 0.018, 0.006, col.Scale(0.9), col)
	n := max(2, int(L/0.24))
	for i := 0; i < n; i++ {
		x0 := float64(i) * L / float64(n)
		x1 := x0 + L/float64(n)
		if i%2 == 1 {
			x0, x1 = x1, x0
		}
		m.Tube(f.P(x0, 0, h-0.15), f.P(x1, 0, h-0.03), 0.009, 4, col.Scale(0.9))
	}
	tx := L * t
	m.BevelBox(f.At(tx, 0, h+0.1), 0.09, 0.1, 0.04, 0.012, dark, dark.Scale(1.2))
	hook := f.P(tx, 0, h*0.42)
	m.Tube(f.P(tx, -0.03, h+0.06), hook.Add(f.Y.Mul(-0.03)), 0.005, 4, dark)
	m.Tube(f.P(tx, 0.03, h+0.06), hook.Add(f.Y.Mul(0.03)), 0.005, 4, dark)
	m.BevelBox(Frame{hook, f.X, f.Y, f.Z}, 0.05, 0.05, 0.035, 0.01, hexc(0xe0b020), hexc(0xf0c030))
	m.GlowDot(hexc(0xff4030), f.P(L/2, 0, h+0.09), 0.02)
	m.SetMat(MatPaint)
}

func arbShutter(m *Mesh, f Frame, x, w, h float64, frame, slat RGB) {
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(f.At(x+d*(w/2+0.05), 0.03, h/2+0.03), 0.05, 0.04, h/2+0.03, 0.012, frame, frame)
	}
	m.BevelBox(f.At(x, 0.03, h+0.07), w/2+0.1, 0.045, 0.06, 0.014, frame, frame)
	m.SetMat(MatFlat)
	m.BevelBox(f.At(x, 0.012, h/2), w/2, 0.012, h/2, 0.004, hexc(0x1a1c1e), hexc(0x1a1c1e))
	m.SetMat(MatMetal)
	sh := h * 0.72
	m.BevelBox(f.At(x, 0.03, h-sh/2), w/2-0.01, 0.01, sh/2, 0.004, slat, slat.Scale(1.05))
	for z := h - 0.06; z > h-sh+0.03; z -= 0.065 {
		m.Groove(f.P(x-w/2+0.02, 0.041, z), f.P(x+w/2-0.02, 0.041, z), f.Y, 0.007, slat.Scale(0.6))
	}
	m.SetMat(MatFlat)
	nk := max(3, int(w/0.12))
	for i := 0; i < nk; i++ {
		u0 := x - w/2 - 0.08 + (w+0.16)*float64(i)/float64(nk)
		u1 := u0 + (w+0.16)/float64(nk)*0.5
		m.Face(hexc(0xe0b020), f.P(u0, 0.077, h+0.03), f.P(u1, 0.077, h+0.03), f.P(u1+0.04, 0.077, h+0.11), f.P(u0+0.04, 0.077, h+0.11))
	}
	for _, d := range []float64{-1, 1} {
		m.GlowDot(hexc(0xffb030), f.P(x+d*(w/2+0.05), 0.08, h+0.16), 0.02)
	}
	m.SetMat(MatPaint)
}

func arbVehicle(m *Mesh, f Frame, L float64, hull, acc, pc RGB, kind int) {
	m.SetMat(MatPaint)
	switch kind {
	case 0:
		hz := L * 0.1
		m.LoftF(f, []float64{-L * 0.5, -L * 0.3, L * 0.15, L * 0.5}, [][][2]float64{hs1SecZ(L*0.5, L*0.16, L*0.04, hz+L*0.08), hs1SecZ(L*0.6, L*0.2, L*0.05, hz+L*0.09), hs1SecZ(L*0.6, L*0.18, L*0.05, hz+L*0.08), hs1SecZ(L*0.3, L*0.05, L*0.02, hz+L*0.03)}, hull, true)
		for _, d := range []float64{-1, 1} {
			m.BevelBox(f.At(-L*0.05, d*L*0.33, hz+L*0.06), L*0.32, L*0.06, L*0.07, L*0.02, hull.Scale(0.9), hull)
		}
		m.BevelBox(f.At(-L*0.12, 0, hz+L*0.22), L*0.16, L*0.13, L*0.06, L*0.02, hull.Scale(0.95), hull.Scale(1.05))
		m.SetMat(MatMetal)
		m.Tube(f.P(L*0.02, 0, hz+L*0.23), f.P(L*0.55, 0, hz+L*0.25), L*0.022, 8, hs1Gun)
		m.SetMat(MatPaint)
		m.BevelBox(f.At(-L*0.12, 0, hz+L*0.285), L*0.08, L*0.07, L*0.006, L*0.003, pc, pc)
		m.SetMat(MatFlat)
		m.Glow(hexc(0x60c0ff), f.P(-L*0.3, -L*0.25, 0.02), f.P(L*0.3, -L*0.25, 0.02), f.P(L*0.3, L*0.25, 0.02), f.P(-L*0.3, L*0.25, 0.02))
	case 1:
		hz := L * 0.12
		m.LoftF(f, []float64{-L * 0.5, -L * 0.2, L * 0.25, L * 0.5}, [][][2]float64{hs1SecZ(L*0.42, L*0.1, L*0.03, hz), hs1SecZ(L*0.5, L*0.12, L*0.04, hz), hs1SecZ(L*0.36, L*0.09, L*0.03, hz), hs1SecZ(L*0.12, L*0.03, L*0.01, hz-L*0.02)}, hull, true)
		m.SetMat(MatGlass)
		m.LoftF(f, []float64{-L * 0.18, L * 0.0, L * 0.12}, [][][2]float64{hs1SecZ(L*0.16, L*0.02, L*0.006, hz+L*0.06), hs1SecZ(L*0.18, L*0.08, L*0.02, hz+L*0.08), hs1SecZ(L*0.08, L*0.02, L*0.006, hz+L*0.06)}, hexc(0x2a3c50), true)
		m.SetMat(MatMetal)
		for _, d := range []float64{-1, 0, 1} {
			y := d * L * 0.15
			m.Tube(f.P(L*0.2, y, hz+L*0.02), f.P(L*0.55, y, hz+L*0.01), L*0.014, 6, hs1Gun)
		}
		m.SetMat(MatPaint)
		m.BevelBox(f.At(-L*0.3, 0, hz+L*0.065), L*0.12, L*0.2, L*0.006, L*0.003, acc, acc)
		m.BevelBox(f.At(L*0.05, 0, hz+L*0.065), L*0.06, L*0.22, L*0.005, L*0.003, pc, pc)
		m.SetMat(MatFlat)
		m.Glow(hexc(0x60c0ff), f.P(-L*0.3, -L*0.18, 0.015), f.P(L*0.25, -L*0.18, 0.015), f.P(L*0.25, L*0.18, 0.015), f.P(-L*0.3, L*0.18, 0.015))
	default:
		hz := L * 0.55
		m.BevelBox(f.At(0, 0, hz), L*0.28, L*0.22, L*0.12, L*0.04, hull, hull.Scale(1.06))
		m.BevelBox(f.At(L*0.25, 0, hz+L*0.02), L*0.1, L*0.12, L*0.08, L*0.03, hull.Scale(0.92), hull)
		m.SetMat(MatMetal)
		for _, s := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			hip := f.P(s[0]*L*0.2, s[1]*L*0.18, hz-L*0.05)
			knee := f.P(s[0]*L*0.38, s[1]*L*0.34, hz*0.6)
			foot := f.P(s[0]*L*0.4, s[1]*L*0.36, 0.02)
			m.Tube(hip, knee, L*0.03, 6, hs1Gun)
			m.Tube(knee, foot, L*0.025, 6, hs1Gun)
			m.LatheAxis(foot.Add(v3(0, 0, -0.01)), arbUp, L*0.03, [][2]float64{{0, L * 0.06}, {1, L * 0.04}}, 6, acc, true)
		}
		m.Tube(f.P(L*0.3, -L*0.05, hz+L*0.02), f.P(L*0.62, -L*0.05, hz+L*0.04), L*0.025, 8, hs1Gun)
		m.Tube(f.P(L*0.3, L*0.05, hz+L*0.02), f.P(L*0.62, L*0.05, hz+L*0.04), L*0.025, 8, hs1Gun)
		m.SetMat(MatPaint)
		m.BevelBox(f.At(0, 0, hz+L*0.125), L*0.15, L*0.1, L*0.006, L*0.003, pc, pc)
	}
	m.SetMat(MatPaint)
}

func arbFighter(m *Mesh, f Frame, L float64, body, acc, glow RGB, kind int) {
	hz := L * 0.14
	g := f.At(0, 0, hz)
	m.SetMat(MatMetal)
	for _, q := range [][2]float64{{0.2, 0}, {-0.2, 0.14}, {-0.2, -0.14}} {
		m.Tube(f.P(q[0]*L, q[1]*L, 0.0), f.P(q[0]*L, q[1]*L, hz), L*0.012, 4, hs1Gun)
	}
	m.SetMat(MatPaint)
	switch kind {
	case 0:
		m.LoftF(g, []float64{-L * 0.5, -L * 0.3, 0, L * 0.25, L * 0.5}, [][][2]float64{hs1SecZ(L*0.02, L*0.02, L*0.005, 0), hs1SecZ(L*0.09, L*0.07, L*0.02, 0), hs1SecZ(L*0.11, L*0.08, L*0.025, 0), hs1SecZ(L*0.07, L*0.05, L*0.015, 0), hs1SecZ(L*0.01, L*0.01, L*0.003, 0)}, body, true)
		for _, d := range []float64{-1, 1} {
			e := g.At(-L*0.05, d*L*0.2, 0)
			m.LoftF(e, []float64{-L * 0.2, -L * 0.14, L * 0.1, L * 0.18}, [][][2]float64{hs1SecZ(L*0.05, L*0.05, L*0.012, 0), hs1SecZ(L*0.08, L*0.08, L*0.02, 0), hs1SecZ(L*0.07, L*0.07, L*0.018, 0), hs1SecZ(L*0.03, L*0.03, L*0.008, 0)}, acc, true)
			m.SetMat(MatMetal)
			m.Tube(e.P(-L*0.2, 0, 0), e.P(-L*0.48, 0, 0), L*0.012, 5, body)
			m.SetMat(MatPaint)
			m.BevelBox(g.At(-L*0.05, d*L*0.1, 0), L*0.08, L*0.1, L*0.012, L*0.005, body, body)
			m.GlowDot(glow, e.P(-L*0.2, 0, 0), L*0.03)
		}
		m.SetMat(MatGlass)
		m.LoftF(g, []float64{-L * 0.04, L * 0.05, L * 0.12}, [][][2]float64{hs1SecZ(L*0.04, L*0.02, L*0.005, L*0.04), hs1SecZ(L*0.06, L*0.05, L*0.015, L*0.05), hs1SecZ(L*0.03, L*0.02, L*0.005, L*0.04)}, hexc(0x2a3c50), true)
	case 1, 4:
		m.LoftF(g, []float64{-L * 0.5, -L * 0.3, L * 0.1, L * 0.5}, [][][2]float64{hs1SecZ(L*0.08, L*0.06, L*0.02, 0), hs1SecZ(L*0.11, L*0.09, L*0.025, 0), hs1SecZ(L*0.1, L*0.08, L*0.025, 0), hs1SecZ(L*0.02, L*0.02, L*0.005, -L*0.01)}, body, true)
		if kind == 1 {
			for _, d := range []float64{-1, 1} {
				m.Extrude(Frame{g.O, g.X, g.Z, g.Y.Mul(d)}, [][2]float64{{-L * 0.35, L * 0.04}, {L * 0.05, L * 0.04}, {-L * 0.22, L * 0.42}, {-L * 0.36, L * 0.42}}, -L*0.008, L*0.008, L*0.003, body, body.Scale(1.05))
				m.BevelBox(g.At(-L*0.29, d*L*0.4, 0), L*0.08, L*0.015, L*0.03, L*0.006, acc, acc)
			}
			m.Extrude(Frame{g.O, g.X, g.Y, g.Z}, [][2]float64{{-L * 0.48, 0}, {-L * 0.32, 0}, {-L * 0.42, L * 0.2}, {-L * 0.48, L * 0.2}}, -L*0.008, L*0.008, L*0.003, body, acc)
		} else {
			for _, s := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
				wf := Frame{g.P(-L*0.15, 0, 0), g.X, g.Y.Mul(s[0]).Mul(math.Cos(0.45)).Add(g.Z.Mul(s[1] * math.Sin(0.45))), V3{}}
				wf.Z = wf.X.Cross(wf.Y)
				m.Extrude(Frame{wf.O, wf.X, wf.Z, wf.Y}, [][2]float64{{-L * 0.3, L * 0.04}, {L * 0.15, L * 0.04}, {-L * 0.1, L * 0.38}, {-L * 0.28, L * 0.38}}, -L*0.007, L*0.007, L*0.003, body, body.Scale(1.06))
				m.Tube(wf.P(-L*0.3, L*0.38, 0), wf.P(L*0.05, L*0.38, 0), L*0.01, 4, acc)
			}
		}
		m.SetMat(MatGlass)
		m.LoftF(g, []float64{L * 0.02, L * 0.14, L * 0.26}, [][][2]float64{hs1SecZ(L*0.05, L*0.03, L*0.008, L*0.05), hs1SecZ(L*0.07, L*0.06, L*0.018, L*0.06), hs1SecZ(L*0.03, L*0.02, L*0.005, L*0.045)}, hexc(0x2a3c50), true)
		m.GlowDot(glow, g.P(-L*0.5, 0, 0), L*0.04)
	case 2:
		m.LoftF(g, []float64{-L * 0.4, -L * 0.1, L * 0.2, L * 0.5}, [][][2]float64{hs1SecZ(L*0.06, L*0.06, L*0.015, 0), hs1SecZ(L*0.09, L*0.08, L*0.02, 0), hs1SecZ(L*0.06, L*0.06, L*0.015, 0), hs1SecZ(L*0.03, L*0.025, L*0.008, 0)}, body, true)
		for _, s := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			a := s[1] * 0.22
			d := g.Y.Mul(s[0] * math.Cos(a)).Add(g.Z.Mul(math.Sin(a)))
			p0 := g.P(-L*0.05, 0, s[1]*L*0.025)
			m.BevelBox(Frame{p0.Add(d.Mul(L * 0.25)), g.X, d, g.X.Cross(d)}, L*0.12, L*0.24, L*0.012, L*0.005, body.Scale(0.95), body)
			m.SetMat(MatMetal)
			m.Tube(p0.Add(d.Mul(L*0.48)).Add(g.X.Mul(-L*0.1)), p0.Add(d.Mul(L*0.48)).Add(g.X.Mul(L*0.18)), L*0.012, 4, hs1Gun)
			m.SetMat(MatPaint)
		}
		for _, d := range []float64{-1, 1} {
			m.GlowDot(glow, g.P(L*0.45, d*L*0.03, L*0.01), L*0.022)
		}
	default:
		m.LoftF(g, []float64{-L * 0.5, -L * 0.2, L * 0.15, L * 0.45}, [][][2]float64{hs1SecZ(L*0.04, L*0.04, L*0.01, 0), hs1SecZ(L*0.08, L*0.08, L*0.02, 0), hs1SecZ(L*0.1, L*0.1, L*0.025, 0), hs1SecZ(L*0.06, L*0.06, L*0.015, -L*0.01)}, body, true)
		for _, d := range []float64{-1, 1} {
			for _, k := range []float64{0, 1} {
				x := L * (0.1 - 0.22*k)
				a := 0.15 - 0.3*k
				tip := g.P(x-L*0.08, d*L*0.62, L*0.05+a*L*0.1)
				m.Extrude(Frame{g.P(x, 0, L*0.02), g.X, g.Z, g.Y.Mul(d)}, [][2]float64{{-L * 0.06, L * 0.04}, {L * 0.04, L * 0.04}, {tip.Sub(g.P(x, 0, L*0.02)).Dot(g.X) + L*0.02, L * 0.62}, {tip.Sub(g.P(x, 0, L*0.02)).Dot(g.X) - L*0.03, L * 0.62}}, -L*0.006, L*0.006, L*0.002, acc, acc.Scale(1.1))
			}
		}
		m.SetMat(MatGlass)
		m.LoftF(g, []float64{L * 0.12, L * 0.3, L * 0.42}, [][][2]float64{hs1SecZ(L*0.06, L*0.04, L*0.01, L*0.04), hs1SecZ(L*0.08, L*0.07, L*0.02, L*0.05), hs1SecZ(L*0.04, L*0.03, L*0.008, L*0.03)}, hexc(0x2a3c50), true)
	}
	m.SetMat(MatPaint)
}

func arbLattice(m *Mesh, p V3, h, w0, w1 float64, col RGB) {
	m.SetMat(MatMetal)
	cs := [][2]float64{{1, 1}, {-1, 1}, {-1, -1}, {1, -1}}
	at := func(i int, t float64) V3 {
		w := w0 + (w1-w0)*t
		return p.Add(v3(cs[i%4][0]*w, cs[i%4][1]*w, h*t))
	}
	for i := 0; i < 4; i++ {
		m.Tube(at(i, 0), at(i, 1), 0.018, 5, col)
	}
	n := max(3, int(h/0.3))
	for k := 0; k < n; k++ {
		t0, t1 := float64(k)/float64(n), float64(k+1)/float64(n)
		for i := 0; i < 4; i++ {
			if k%2 == 0 {
				m.Tube(at(i, t0), at(i+1, t1), 0.008, 4, col.Scale(0.9))
			} else {
				m.Tube(at(i+1, t0), at(i, t1), 0.008, 4, col.Scale(0.9))
			}
			m.Tube(at(i, t1), at(i+1, t1), 0.009, 4, col)
		}
	}
	m.SetMat(MatPaint)
}

func arbCab(m *Mesh, p V3, r, h float64, wall, glass, roof RGB) {
	m.SetMat(MatPaint)
	m.LatheAxis(p, arbUp, h*0.35, [][2]float64{{0, r * 0.7}, {1, r}}, 8, wall, true)
	m.SetMat(MatGlass)
	m.LatheAxis(p.Add(v3(0, 0, h*0.35)), arbUp, h*0.4, [][2]float64{{0, r}, {1, r * 1.12}}, 8, glass, false)
	m.SetMat(MatPaint)
	m.LatheAxis(p.Add(v3(0, 0, h*0.75)), arbUp, h*0.25, [][2]float64{{0, r * 1.18}, {0.4, r * 1.1}, {1, r * 0.4}}, 8, roof, true)
	m.SetMat(MatMetal)
	m.Tube(p.Add(v3(0, 0, h)), p.Add(v3(0, 0, h+0.3)), 0.01, 4, hs1Gun)
	m.GlowDot(hexc(0xff4030), p.Add(v3(0, 0, h+0.31)), 0.02)
	m.SetMat(MatPaint)
}

func arbRack(m *Mesh, f Frame, w, h float64, n int, frame, item RGB, kind int) {
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(f.At(d*w/2, 0, h/2), 0.02, 0.03, h/2, 0.006, frame, frame)
	}
	m.BevelBox(f.At(0, 0, h*0.9), w/2+0.02, 0.025, 0.018, 0.006, frame, frame)
	m.BevelBox(f.At(0, 0.02, h*0.12), w/2+0.02, 0.04, 0.015, 0.006, frame, frame)
	for i := 0; i < n; i++ {
		x := -w/2 + w*(float64(i)+0.5)/float64(n)
		if kind == 0 {
			m.BevelBox(f.At(x, 0.03, h*0.5).Roll(0.05), 0.012, 0.02, h*0.38, 0.005, item, item)
			m.BevelBox(f.At(x, 0.04, h*0.25), 0.016, 0.03, 0.05, 0.006, item.Scale(0.8), item.Scale(0.8))
		} else {
			m.Tube(f.P(x, 0.03, h*0.1), f.P(x, 0.04, h*1.15), 0.01, 4, item)
			m.GlowDot(hexc(0x60c0ff), f.P(x, 0.04, h*1.17), 0.02)
		}
	}
	m.SetMat(MatPaint)
}

func arbConveyor(m *Mesh, a, b V3, w float64, belt, frame RGB) {
	f := FrameAlong(a, b, arbUp)
	L := b.Sub(a).Len()
	m.SetMat(MatMetal)
	m.BevelBox(f.At(L/2, 0, 0), L/2, w/2, 0.025, 0.008, frame, frame)
	m.SetMat(MatFlat)
	m.BevelBox(f.At(L/2, 0, 0.028), L/2-0.02, w/2-0.02, 0.006, 0.002, belt, belt)
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(f.At(L/2, d*(w/2+0.01), 0.03), L/2, 0.012, 0.035, 0.004, frame.Scale(0.9), frame)
	}
	n := max(2, int(L/0.35))
	for i := 1; i <= n; i++ {
		q := lerp3(a, b, float64(i)/float64(n+1))
		if q.Z-a.Z < 0.05 {
			continue
		}
		for _, d := range []float64{-1, 1} {
			o := f.Y.Mul(d * w * 0.4)
			m.Tube(v3(q.X, q.Y, a.Z).Add(o), q.Add(o).Add(v3(0, 0, -0.02)), 0.012, 4, frame.Scale(0.85))
		}
	}
	m.SetMat(MatPaint)
}

func arbSilo(m *Mesh, p V3, r, h float64, wall, cap, band RGB, mt Mat) {
	m.SetMat(mt)
	m.LatheAxis(p, arbUp, h, [][2]float64{{0, r * 1.04}, {0.04, r}, {1, r}}, 10, wall, false)
	m.SetMat(MatPaint)
	m.LatheAxis(p.Add(v3(0, 0, h)), arbUp, r*0.7, [][2]float64{{0, r * 1.06}, {0.15, r * 1.02}, {1, r * 0.12}}, 10, cap, true)
	for _, t := range []float64{0.3, 0.72} {
		hs2Ring(m, p.Add(v3(0, 0, h*t)), arbUp, r*1.02, 0.035, 10, band)
	}
	m.SetMat(MatMetal)
	d := v3(1, 1, 0).Norm()
	for _, s := range []float64{-1, 1} {
		o := p.Add(d.Mul(r + 0.02)).Add(v3(-d.Y, d.X, 0).Mul(s * 0.04))
		m.Tube(o, o.Add(v3(0, 0, h)), 0.007, 3, hs1Gun)
	}
	m.SetMat(MatPaint)
}

func arbArtillery(m *Mesh, f Frame, L float64, hull, metal RGB) {
	m.SetMat(MatMetal)
	for _, x := range []float64{-L * 0.3, L * 0.15} {
		m.BevelBox(f.At(x, 0, L*0.09), L*0.05, L*0.16, L*0.09, L*0.015, metal.Scale(0.8), metal)
	}
	m.SetMat(MatPaint)
	m.BevelBox(f.At(-L*0.12, 0, L*0.25), L*0.22, L*0.14, L*0.08, L*0.03, hull, hull.Scale(1.06))
	bf := f.At(-L*0.05, 0, L*0.27).Pitch(0.25)
	m.SetMat(MatMetal)
	m.LatheAxis(bf.O, bf.X, L*0.85, [][2]float64{{0, L * 0.07}, {0.2, L * 0.06}, {0.25, L * 0.045}, {0.9, L * 0.04}, {0.92, L * 0.055}, {1, L * 0.05}}, 10, hs1Gun, true)
	m.Tube(bf.P(L*0.1, 0, L*0.06), bf.P(L*0.5, 0, L*0.06), L*0.012, 4, metal)
	m.SetMat(MatPaint)
}

func arbAnvil(m *Mesh, p V3, k float64, col RGB) {
	W := WorldFrame()
	m.SetMat(MatMetal)
	m.BevelBox(W.At(p.X, p.Y, p.Z+k*0.15), k*0.12, k*0.1, k*0.15, k*0.02, col.Scale(0.8), col)
	m.BevelBox(W.At(p.X, p.Y, p.Z+k*0.36), k*0.28, k*0.12, k*0.06, k*0.02, col, col.Scale(1.15))
	m.LatheAxis(p.Add(v3(k*0.28, 0, k*0.36)), v3(1, 0, 0), k*0.18, [][2]float64{{0, k * 0.08}, {1, 0}}, 6, col, false)
	m.SetMat(MatPaint)
}

func arbTarget(m *Mesh, p V3, h float64, d V3, post, face RGB) {
	d = d.Norm()
	m.SetMat(MatMetal)
	m.Tube(p, p.Add(v3(0, 0, h)), 0.014, 5, post)
	m.SetMat(MatPaint)
	c := p.Add(v3(0, 0, h+0.1))
	m.LatheAxis(c, d, 0.02, [][2]float64{{0, 0.12}, {1, 0.12}}, 12, face, true)
	m.LatheAxis(c.Add(d.Mul(0.021)), d, 0.004, [][2]float64{{0, 0.08}, {1, 0.08}}, 12, hexc(0xc02020), true)
	m.LatheAxis(c.Add(d.Mul(0.026)), d, 0.004, [][2]float64{{0, 0.035}, {1, 0.035}}, 8, face, true)
}

func arbBarrier(m *Mesh, a, b V3, h, t float64, col RGB) {
	f := FrameAlong(a, b, arbUp)
	l := b.Sub(a).Len()
	m.BevelBox(f.At(l/2, 0, h/2), l/2, t, h/2, t*0.4, col, col.Scale(1.06))
}

func arbZCont(m *Mesh, p V3, yaw, hl, hw, h float64, col RGB) Frame {
	f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(yaw)
	m.SetMat(MatPaint)
	m.BevelBox(f.At(0, 0, h/2), hl, hw, h/2, 0.015, col, col.Scale(1.06))
	n := int(hl / 0.09)
	for k := -n + 1; k < n; k++ {
		for _, d := range []float64{-1, 1} {
			m.Groove(f.P(float64(k)*0.09, d*(hw+0.001), 0.03), f.P(float64(k)*0.09, d*(hw+0.001), h-0.03), f.Y.Mul(d), 0.008, col.Scale(0.65))
		}
	}
	m.SetMat(MatMetal)
	m.BevelBox(f.At(hl, 0, h/2), 0.012, hw-0.01, h/2-0.01, 0.004, col.Scale(0.8), col.Scale(0.9))
	for _, d := range []float64{-0.3, 0.3} {
		m.Tube(f.P(hl+0.015, d*hw, 0.04), f.P(hl+0.015, d*hw, h-0.04), 0.008, 4, hs2ZnSteel)
	}
	return f
}

func arbZHouse(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	zb := 0.06
	xseZBase(m, 0.06, 0.06, S-0.06, S-0.06, zb)
	lit := c.Age >= 1
	ch := 0.36
	arbZCont(m, v3(S*0.42, S*0.3, zb), 0, 0.6, 0.2, ch, xseZCont[0])
	arbZCont(m, v3(S*0.42, S*0.62, zb), 0, 0.6, 0.2, ch, hs2ZnGreen)
	top := arbZCont(m, v3(S*0.36, S*0.5, zb+ch), math.Pi/2+0.15, 0.55, 0.2, ch, xseZCont[1])
	_ = top
	xseZWinX(m, S*0.42+0.6, S*0.3, zb+0.2, 0.18, 0.12, lit)
	xseZDoor(m, xseZFY(S*0.62+0.2), S*0.55, zb)
	xseZWinY(m, S*0.62+0.2, S*0.25, zb+0.2, 0.18, 0.12, lit)
	xseZWinY(m, S*0.5+0.55*math.Cos(0.15)+0.03, S*0.36-0.05, zb+ch+0.2, 0.16, 0.11, true)
	lx := S*0.42 + 0.63
	m.SetMat(MatMetal)
	for _, d := range []float64{-0.08, 0.08} {
		m.Tube(v3(lx, S*0.62+d, zb), v3(lx, S*0.62+d, zb+ch*2+0.1), 0.012, 4, hs2ZnSteel)
	}
	for k := 1; k < 7; k++ {
		zz := zb + float64(k)*ch*2/7
		m.Tube(v3(lx, S*0.62-0.08, zz), v3(lx, S*0.62+0.08, zz), 0.008, 3, hs2ZnSteel)
	}
	m.SetMat(MatCloth)
	y0 := S*0.62 + 0.2
	m.Face(c.PC.Scale(0.85), v3(S*0.2, y0, zb+ch-0.02), v3(S*0.5, y0, zb+ch-0.02), v3(S*0.5, y0+0.28, zb+ch-0.12), v3(S*0.2, y0+0.28, zb+ch-0.12))
	m.SetMat(MatMetal)
	for _, x := range []float64{S * 0.2, S * 0.5} {
		m.Tube(v3(x, y0+0.28, zb), v3(x, y0+0.28, zb+ch-0.12), 0.01, 4, hs2ZnSteel)
	}
	xseZAntennas(m, v3(S*0.3, S*0.42, zb+ch*2), 2+c.Age, 0.35+0.05*float64(c.Age))
	xseZBarrels(m, v3(S*0.86, S*0.14, zb), 3)
}

func arbZBarracks(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	W := WorldFrame()
	a := float64(c.Age)
	zb := 0.06
	xseZBase(m, 0.06, 0.06, S-0.06, S-0.06, zb)
	lit := c.Age >= 1
	ctr := v3(S*0.25, S*0.5, zb)
	hx, hy, h := 0.42, 1.2, 0.95+0.05*a
	top := xseZShed(m, ctr, hx, hy, h, 1, 21, hs2ZnGreen)
	m.SetMat(MatMetal)
	m.BevelBox(W.At(ctr.X+hx+0.02, ctr.Y, zb+h*0.5), 0.03, hy+0.02, 0.025, 0.008, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.5))
	for _, z := range []float64{0.22, 0.68} {
		for i := 0; i < 4; i++ {
			y := ctr.Y - hy + 0.3 + float64(i)*0.6
			if z < 0.5 && i == 2 {
				continue
			}
			xseZWinX(m, ctr.X+hx, y, zb+h*z, 0.2, 0.12, lit)
		}
	}
	xseZShutter(m, xseZFX(ctr.X+hx), -(ctr.Y + 0.3), zb, 0.2, 0.38)
	xseZBanner(m, xseZFX(ctr.X+hx), -(ctr.Y - 0.6), zb+h-0.05, 0.12, 0.32, c.PC)
	m.SetMat(MatMetal)
	y0 := ctr.Y + hy + 0.12
	for k := 0; k < 9; k++ {
		t := float64(k) / 9
		m.BevelBox(W.At(ctr.X+hx-0.1-t*0.7, y0, zb+0.05+t*h), 0.06, 0.1, 0.012, 0.004, hs2ZnSteel, hs2ZnSteel.Scale(1.1))
	}
	m.Tube(v3(ctr.X+hx-0.1, y0+0.1, zb+0.3), v3(ctr.X+hx-0.8, y0+0.1, zb+h+0.25), 0.01, 4, hs2ZnBrass)
	pp := v3(ctr.X, ctr.Y-hy+0.35, top)
	xseZShed(m, pp, 0.22, 0.22, 0.3, 1, 23, hs2ZnGreen.Scale(0.9))
	xseZWinX(m, pp.X+0.22, pp.Y, pp.Z+0.17, 0.2, 0.09, true)
	m.SetMat(MatMetal)
	lp := v3(ctr.X+0.2, ctr.Y+0.4, top)
	m.Tube(lp, lp.Add(v3(0, 0, 0.25)), 0.02, 5, hs2ZnSteel)
	m.LatheAxis(lp.Add(v3(0, 0, 0.27)), v3(1, 0.5, -0.3).Norm(), 0.12, [][2]float64{{0, 0.05}, {1, 0.08}}, 8, hs2ZnBlack.Scale(1.4), true)
	m.GlowDot(hexc(0xfff0b0), lp.Add(v3(0.12, 0.06, 0.24)), 0.05)
	xseZAntennas(m, v3(ctr.X-0.2, ctr.Y+0.6, top), 2+c.Age, 0.4)
	m.SetMat(MatScrap)
	for i, q := range [][4]float64{{0.55, 0.25, 0.75, 0.45}, {0.62, 0.62, 0.82, 0.55}, {0.5, 0.82, 0.7, 0.92}} {
		arbBarrier(m, v3(S*q[0], S*q[1], zb), v3(S*q[2], S*q[3], zb), 0.22+0.04*float64(i%2), 0.04, hs2ZnRust.Scale(0.9))
	}
	for _, q := range [][2]float64{{0.92, 0.2}, {0.92, 0.5}, {0.92, 0.8}} {
		arbTarget(m, v3(S*q[0], S*q[1], zb), 0.3, v3(-1, 0, 0), hs2ZnBlack.Scale(1.3), hexc(0xc8c0a8))
	}
}

func arbZWar(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	W := WorldFrame()
	a := float64(c.Age)
	zb := 0.06
	xseZBase(m, 0.06, 0.06, S-0.06, S-0.06, zb)
	cx, cy := S*0.4, S*0.46
	hx, hy, H := 0.75, 0.95, 1.0+0.05*a
	hs2ZnBox(m, v3(cx-hx+0.06, cy, zb), 0.06, hy, H, hs2ZnGreen, 31)
	hs2ZnBox(m, v3(cx-0.2, cy-hy+0.06, zb), hx*0.6, 0.06, H, hs2ZnGreen.Scale(0.92), 33)
	m.SetMat(MatMetal)
	for _, y := range []float64{cy - hy + 0.05, cy, cy + hy - 0.05} {
		m.BevelBox(W.At(cx+hx-0.05, y, zb+H/2), 0.04, 0.04, H/2, 0.008, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.5))
	}
	m.BevelBox(W.At(cx, cy, zb+H), hx, hy, 0.05, 0.015, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.4))
	xseZRoof(m, v3(cx, cy, zb+H+0.05), hx, hy, 1, hs2ZnGreen)
	m.SetMat(MatFlat)
	m.Glow(hs2ZnGlow.Scale(0.8), v3(cx+hx+0.012, cy-hy, zb+H-0.04), v3(cx+hx+0.012, cy+hy, zb+H-0.04), v3(cx+hx+0.012, cy+hy, zb+H), v3(cx+hx+0.012, cy-hy, zb+H))
	arbRack(m, Frame{v3(cx-hx+0.14, cy+0.4, zb), v3(0, 1, 0), v3(1, 0, 0), arbUp}, 0.7, 0.6, 5, hs2ZnBlack.Scale(1.3), hs2ZnSteel, 0)
	arbRack(m, Frame{v3(cx-hx+0.14, cy-0.5, zb), v3(0, 1, 0), v3(1, 0, 0), arbUp}, 0.5, 0.6, 3, hs2ZnBlack.Scale(1.3), hs2ZnBrass, 0)
	m.SetMat(MatMetal)
	m.BevelBox(W.At(cx+0.15, cy, zb+0.22), 0.25, 0.4, 0.03, 0.01, hs2ZnSteel, hs2ZnSteel.Scale(1.1))
	for _, q := range [][2]float64{{1, 1}, {-1, 1}, {-1, -1}, {1, -1}} {
		m.Tube(v3(cx+0.15+q[0]*0.22, cy+q[1]*0.36, zb), v3(cx+0.15+q[0]*0.22, cy+q[1]*0.36, zb+0.2), 0.015, 4, hs2ZnBlack)
	}
	bp := v3(cx+0.15, cy-0.6, zb)
	m.BevelBox(W.At(bp.X, bp.Y, bp.Z+0.06), 0.1, 0.1, 0.06, 0.02, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.5))
	j1 := bp.Add(v3(0, 0, 0.5))
	j2 := bp.Add(v3(0.1, 0.35, 0.55))
	m.Tube(bp.Add(v3(0, 0, 0.12)), j1, 0.035, 6, hexc(0xd09a30))
	m.Tube(j1, j2, 0.028, 6, hexc(0xd09a30))
	m.Tube(j2, j2.Add(v3(0.02, 0.05, -0.28)), 0.015, 5, hs2ZnSteel)
	m.GlowDot(hexc(0x9ad0ff), j2.Add(v3(0.02, 0.05, -0.3)), 0.035)
	xseZStack(m, v3(cx-hx+0.15, cy-hy+0.2, zb+H), 0.55+0.1*a, 0.09)
	arbTarget(m, v3(S*0.92, S*0.2, zb), 0.32, v3(-1, 0.3, 0), hs2ZnBlack.Scale(1.3), hexc(0xc8c0a8))
	xseZBanner(m, xseZFY(cy+hy), cx-0.4, zb+H-0.02, 0.12, 0.3, c.PC)
	xseZBarrels(m, v3(S*0.88, S*0.85, zb), 2)
}

func arbZHeavy(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	W := WorldFrame()
	a := float64(c.Age)
	zb := 0.05
	xseZBase(m, 0.05, 0.05, S-0.05, S-0.05, zb)
	lit := c.Age >= 1
	for i, q := range [][4]float64{{0.18, 0.25, 0.45, 0.5}, {0.18, 0.72, 0.45, 0.42}} {
		ctr := v3(S*q[0], S*q[1], zb)
		top := xseZShed(m, ctr, q[2], q[3], 0.85+0.05*a, 0, 41+i, hs2ZnGreen.Scale(1-0.06*float64(i)))
		xseZShutter(m, xseZFX(ctr.X+q[2]), -ctr.Y, zb, 0.25, 0.5)
		xseZStack(m, v3(ctr.X-0.15, ctr.Y, top-0.15), 0.5+0.1*a, 0.07)
		_ = lit
	}
	xseZBanner(m, xseZFY(S*0.72+0.42), S*0.18, zb+0.8, 0.12, 0.3, c.PC)
	gx := S * 0.68
	arbGantry(m, v3(gx, S*0.1, zb), v3(gx, S*0.9, zb), 1.7+0.08*a, 0.32, 0.55, hexc(0xd09a30), hs2ZnBlack)
	arbArtillery(m, W.At(gx-0.05, S*0.5, zb).Yaw(0.2), 1.3, hs2ZnGreen.Scale(1.1), hs2ZnSteel)
	m.SetMat(MatScrap)
	m.BevelBox(W.At(gx-0.05, S*0.5, zb+0.015), 0.55, 0.38, 0.015, 0.006, hs2ZnRust.Scale(0.8), hs2ZnRust.Scale(0.9))
	hs2ZnContainers(m, v3(S*0.9, S*0.18, zb), v3(0, 1, 0), xseZCont)
	xseZTank(m, v3(S*0.9, S*0.82, zb), 0.16, 0.55, hs2ZnSteel.Scale(0.85))
}

func arbZAir(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	W := WorldFrame()
	a := float64(c.Age)
	zb := 0.05
	xseZBase(m, 0.05, 0.05, S-0.05, S-0.05, zb)
	cx, cy, hx, hy := S*0.3, S*0.5, 0.85, 1.25
	H := 1.05 + 0.05*a
	m.SetMat(MatMetal)
	for _, q := range [][2]float64{{1, 1}, {1, 0}, {1, -1}, {-1, 1}, {-1, 0}, {-1, -1}} {
		m.BevelBox(W.At(cx+q[0]*(hx-0.05), cy+q[1]*(hy-0.05), zb+H/2), 0.045, 0.045, H/2, 0.008, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.5))
	}
	for _, d := range []float64{-1, 1} {
		m.Tube(v3(cx+d*(hx-0.05), cy-hy+0.05, zb+H*0.7), v3(cx+d*(hx-0.05), cy, zb+H-0.03), 0.014, 4, hs2ZnSteel)
	}
	m.BevelBox(W.At(cx, cy, zb+H), hx+0.04, hy+0.04, 0.05, 0.015, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.4))
	xseZRoof(m, v3(cx, cy, zb+H+0.05), hx+0.04, hy+0.04, 0, hs2ZnGreen)
	body, acc := hs2ZnGreen.Scale(1.15), hs2ZnBrass
	arbFighter(m, W.At(cx+0.05, cy, zb).Yaw(0.1), 1.25, body, acc, hs2ZnGlow, 4)
	xseZBanner(m, xseZFX(cx+hx+0.04), -(cy + 0.8), zb+H-0.05, 0.12, 0.32, c.PC)
	pp := v3(S*0.76, S*0.66, zb)
	xseZPad(m, pp, 0.72)
	if c.Age >= 1 {
		arbFighter(m, W.At(pp.X, pp.Y, pp.Z+0.05).Yaw(0.8), 1.0, body, acc, hs2ZnGlow, 4)
	}
	tp := v3(S*0.84, S*0.16, zb)
	th := 1.6 + 0.12*a
	arbLattice(m, tp, th, 0.22, 0.12, hexc(0xd09a30))
	m.SetMat(MatMetal)
	m.BevelBox(W.At(tp.X, tp.Y, zb+th), 0.2, 0.2, 0.03, 0.01, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.5))
	arbCab(m, tp.Add(v3(0, 0, th+0.03)), 0.2, 0.32, hs2ZnGreen, hexc(0x9aff70).Scale(0.5), hs2ZnGreen.Scale(0.85))
	xseZTank(m, v3(S*0.1, S*0.1, zb), 0.13, 0.45, hs2ZnSteel.Scale(0.85))
	xseZPipeRun(m, v3(S*0.1+0.13, S*0.1, 0.12), v3(cx-hx, S*0.1, 0.12), 0.03, hs2ZnBrass.Scale(0.75))
}

func arbZFood(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	a := float64(c.Age)
	zb := 0.06
	xseZBase(m, 0.06, 0.06, S-0.06, S-0.06, zb)
	ps := []V3{v3(S*0.25, S*0.27, zb), v3(S*0.55, S*0.24, zb), v3(S*0.28, S*0.6, zb)}
	hs := []float64{1.15 + 0.1*a, 0.95 + 0.08*a, 0.8 + 0.06*a}
	cols := []RGB{hs2ZnGreen, hs2ZnSteel, hs2ZnGreen.Scale(0.9)}
	for i, p := range ps {
		arbSilo(m, p, 0.21, hs[i], cols[i], hs2ZnRust, hs2ZnBrass.Scale(0.85), MatPaint)
	}
	xseZPipeRun(m, ps[0].Add(v3(0, 0, hs[0]+0.05)), ps[1].Add(v3(0, 0, hs[1]+0.05)), 0.025, hs2ZnBrass.Scale(0.8))
	xseZPipeRun(m, ps[0].Add(v3(0, 0, hs[0]*0.8)), ps[2].Add(v3(0, 0, hs[2]*0.8)), 0.025, hs2ZnSteel)
	ctr := v3(S*0.7, S*0.68, zb)
	xseZShed(m, ctr, 0.28, 0.26, 0.42, 1, 51, hs2ZnGreen)
	xseZDoor(m, xseZFY(ctr.Y+0.26), ctr.X, zb)
	xseZWinX(m, ctr.X+0.28, ctr.Y, zb+0.26, 0.16, 0.1, c.Age >= 1)
	xseZBanner(m, xseZFX(ctr.X+0.28), -(ctr.Y - 0.15), zb+0.4, 0.1, 0.25, c.PC)
	xseZPipeRun(m, ps[2].Add(v3(0.2, 0.05, 0.3)), ctr.Add(v3(-0.28, -0.1, 0.3)), 0.03, hs2ZnBrass.Scale(0.75))
	xseZBarrels(m, v3(S*0.86, S*0.18, zb), 3)
}

func arcRypAnnex(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	s := b.S
	z := b.Pad(0.05, 0.05, s-0.05, s-0.05)
	tx0, ty0, tx1, ty1 := 0.25, 0.25, 1.6, 1.85
	TH := 1.75 * b.G
	r := b.Block(tx0, ty0, tx1, ty1, z, z+TH)
	f, _ := b.Face(tx0, ty0, tx1, ty1, z, z+TH, 0)
	b.Door(f, 0, 0.72, 1.1*b.G)
	f1, L1 := b.Face(tx0, ty0, tx1, ty1, z, z+TH, 1)
	b.Windows(f1, -L1*0.38, L1*0.38, TH*0.55, 0.12, 3)
	b.Windows(f1, -L1*0.38, L1*0.38, TH*0.82, 0.12, 3)
	wy0, wy1 := 1.95, 3.75
	Exu := 0.6 * b.G
	rw := b.Block(tx0, wy0, tx1+0.15, wy1, z, z+Exu)
	fw, Lw := b.Face(tx0, wy0, tx1+0.15, wy1, z, z+Exu, 0)
	b.Door(fw, -Lw*0.15, 0.5, 0.36)
	b.Vent(fw, Lw*0.3, Exu*0.6, 0.35, 0.16)
	fw1, Lw1 := b.Face(tx0, wy0, tx1+0.15, wy1, z, z+Exu, 1)
	b.Windows(fw1, -Lw1*0.35, Lw1*0.35, Exu*0.62, 0.11, 3)
	pc := v3(2.8, 1.35, z)
	b.PadCircle(pc.X, pc.Y, z, 1.0, ternRGB(st.K == xduHk, hexc(0xd8a818), st.Pan))
	vf := b.W.At(pc.X, pc.Y, z+0.05).Yaw(0.6)
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(vf.At(0, d*0.32, 0.11), 0.55, 0.11, 0.1, 0.04, hdnGun, hdnGun)
	}
	b.paint()
	hull := [][2]float64{{-0.55, 0.12}, {0.45, 0.12}, {0.6, 0.24}, {0.5, 0.36}, {-0.5, 0.38}}
	m.Extrude(vf, hull, -0.26, 0.26, 0.03, st.Wall, st.Wall2)
	tz := 0.38
	switch st.K {
	case xduHk:
		m.ExtrudeZ(vf.At(-0.05, 0, tz), [][2]float64{{-0.3, -0.22}, {0.15, -0.25}, {0.3, -0.1}, {0.3, 0.1}, {0.15, 0.25}, {-0.3, 0.22}}, 0, 0.17, 0.02, st.Wall2, st.Wall)
	case xduCor:
		m.ExtrudeZ(vf.At(-0.05, 0, tz), secOctC(0.5, 0.42, 0.12), 0, 0.17, 0.02, st.Wall, st.Trim)
	default:
		m.LatheAxis(vf.P(-0.05, 0, tz), v3(0, 0, 1), 0.17, [][2]float64{{0, 0.26}, {0.6, 0.24}, {1, 0.14}}, 14, st.Wall2, true)
	}
	m.SetMat(MatMetal)
	gp := vf.P(0.2, 0, tz+0.09)
	m.Tube(gp, gp.Add(vf.X.Mul(0.85)), 0.04, 8, hdnGun)
	m.LatheAxis(gp.Add(vf.X.Mul(0.8)), vf.X, 0.1, [][2]float64{{0, 0.055}, {1, 0.06}}, 8, st.Metal, true)
	b.paint()
	b.Crane(v3(1.25, 0.6, r.Z), v3(1.85, 0.75, r.Z+0.55*b.G), v3(2.65, 1.1, r.Z+0.2))
	switch st.K {
	case xduHk:
		hdnTaper(m, 3.15, 3.15, z, z+1.0*b.G, 1.1, 1.0, 0.7, 0.62, 0.15, 0.1, st.Wall2, st.Wall)
		m.Glow(hexc(0xff7020), v3(3.71, 2.9, z+0.12), v3(3.71, 3.4, z+0.12), v3(3.62, 3.35, z+0.48), v3(3.62, 2.95, z+0.48))
		m.GlowDot(hexc(0xffa040), v3(3.76, 3.15, z+0.22), 0.11)
		b.Chimney(3.15, 3.15, z+1.0*b.G, 0.75*b.G, 0.13)
		b.Chimney(0.55, 0.55, r.Z, 0.7*b.G, 0.11)
		b.Pipe(v3(2.65, 3.15, z+0.55), v3(rw.X1+0.02, 3.15, z+0.5), 0.06)
		b.Spike(v3(tx1+0.05, ty0, z+0.3), v3(1, -1, 0.4), 0.5)
	case xduCor:
		top := b.Dome(r.CX()-0.2, r.CY(), r.Z, 0.38)
		b.Flag(top, 0.45)
		b.Tower(rw.X1-0.12, rw.Y1-0.12, rw.Z, 0.8*b.G, 0.13)
		b.Banner(f, -0.55, TH-0.05, 0.2, 0.55)
		b.Banner(f, 0.55, TH-0.05, 0.2, 0.55)
	default:
		top := b.Dome(r.CX()-0.25, r.CY()+0.1, r.Z, 0.4)
		b.Antenna(top, 0.35+0.05*b.A)
		b.Dome(rw.CX(), rw.CY()+0.3, rw.Z, 0.24)
		b.Crates(2.4, 2.75, z, 3+c.Age)
	}
	if c.Age >= 2 {
		b.Dish(v3(rw.X0+0.35, rw.Y1-0.35, rw.Z), v3(1, 0.4, 0.9), 0.24)
	}
	if c.Age >= 1 {
		b.Lamp(s-0.15, 0.2, z, 0.5)
		b.Lamp(s-0.15, 2.55, z, 0.5)
	}
}

func arcCapHangar(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	if b.st.K != xduAtr {
		xduHangar(m, c)
		return
	}
	st := b.st
	s := b.S
	up := v3(0, 0, 1)
	z := b.Pad(0.05, 0.05, s-0.05, s-0.05)
	cx, cy := 2.2, 2.05
	hb := b.Block(1.35, 1.15, 3.05, 2.95, z, z+0.72*b.G)
	f, _ := b.Face(1.35, 1.15, 3.05, 2.95, z, z+0.72*b.G, 0)
	b.Door(f, 0, 1.0, 0.5*b.G)
	f1, L1 := b.Face(1.35, 1.15, 3.05, 2.95, z, z+0.72*b.G, 1)
	b.Windows(f1, -L1*0.35, L1*0.35, 0.45*b.G, 0.11, 3)
	zd := hb.Z + 0.03
	for i := 0; i < 8; i++ {
		an := float64(i)*math.Pi/4 + math.Pi/8
		p := v3(cx+math.Cos(an)*1.42, cy+math.Sin(an)*1.42, z)
		m.LatheAxis(p, up, zd-z, [][2]float64{{0, 0.08}, {0.1, 0.06}, {0.9, 0.06}, {1, 0.09}}, 8, st.Wall2, true)
	}
	m.LatheAxis(v3(cx, cy, zd), up, 0.1, [][2]float64{{0, 1.5}, {0.4, 1.56}, {1, 1.54}}, 24, st.Wall, true)
	m.LatheAxis(v3(cx, cy, zd+0.02), up, 0.05, [][2]float64{{0, 1.575}, {1, 1.575}}, 24, st.Trim, false)
	b.PadCircle(cx, cy, zd+0.1, 1.38, st.Pan)
	of := b.W.At(cx-0.05, cy+0.05, zd+0.3).Yaw(0.7)
	m.LoftF(of, []float64{-0.75, -0.45, 0.1, 0.45, 0.62}, [][][2]float64{secOctC(0.1, 0.1, 0.03), secOctC(0.24, 0.22, 0.07), secOctC(0.3, 0.28, 0.09), secOctC(0.26, 0.24, 0.08), secOctC(0.12, 0.12, 0.04)}, st.Wall2, true)
	m.SetMat(MatGlass)
	m.LoftF(of.At(0, 0, 0.08), []float64{0.22, 0.42, 0.58}, [][][2]float64{secOctC(0.2, 0.12, 0.05), secOctC(0.18, 0.1, 0.04), secOctC(0.08, 0.04, 0.02)}, hdnGlass, true)
	b.paint()
	m.BevelBox(of.At(-0.1, 0, 0.14), 0.25, 0.06, 0.03, 0.01, st.Pan, st.Pan)
	for _, x := range []float64{0.15, -0.25} {
		for _, d := range []float64{-1, 1} {
			wf := of.At(x, d*0.15, 0.08).Yaw(d * 0.12).Roll(d * 0.1)
			m.BevelBox(wf.At(0, d*0.4, 0), 0.1, 0.42, 0.012, 0.006, st.Wall, st.Wall2)
			m.BevelBox(wf.At(0.08, d*0.4, 0.013), 0.012, 0.38, 0.005, 0.002, st.Pan, st.Pan)
		}
	}
	m.BevelBox(of.At(-0.72, 0, 0.1), 0.06, 0.012, 0.12, 0.006, st.Pan, st.Pan)
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.Tube(of.P(-0.3, d*0.14, -0.2), of.P(0.35, d*0.14, -0.2), 0.015, 5, hdnGun)
		m.Tube(of.P(0.1, d*0.12, -0.12), of.P(0.1, d*0.14, -0.2), 0.012, 4, hdnGun)
	}
	b.paint()
	t := b.Tower(0.55, 0.55, z, 1.65*b.G, 0.28)
	b.Dish(t, v3(1, 1, 0.8), 0.24)
	b.Antenna(v3(0.42, 0.7, t.Z-0.3), 0.4)
	if c.Age >= 1 {
		b.Lamp(s-0.15, s-0.15, z, 0.45)
	}
	if c.Age >= 3 {
		b.Flag(v3(0.25, s-0.25, z), 0.9)
	}
}

func arcCapMGPost(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	if b.st.K != xduAtr {
		xduDefInf(m, c)
		return
	}
	st := b.st
	up := v3(0, 0, 1)
	z := b.Pad(0.04, 0.04, 0.96, 0.96)
	o := v3(0.5, 0.5, z)
	h := 0.24 * b.G
	m.LatheAxis(o, up, h, [][2]float64{{0, 0.44}, {0.85, 0.42}, {1, 0.4}, {1, 0.33}, {0, 0.33}}, 16, st.Wall, false)
	m.LatheAxis(o.Add(v3(0, 0, h*0.25)), up, 0.05, [][2]float64{{0, 0.445}, {1, 0.44}}, 16, st.Pan, false)
	m.LatheAxis(o.Add(v3(0, 0, h-0.005)), up, 0.03, [][2]float64{{0, 0.41}, {1, 0.41}}, 16, st.Trim, false)
	m.SetMat(MatFlat)
	for _, an := range []float64{0.2, 0.75, 1.3} {
		d := v3(math.Cos(an), math.Sin(an), 0)
		t := v3(-d.Y, d.X, 0).Mul(0.05)
		p := o.Add(d.Mul(0.432)).Add(v3(0, 0, h*0.62))
		m.Face(hexc(0x20282c), p.Sub(t), p.Add(t), p.Add(t).Add(v3(0, 0, 0.04)), p.Sub(t).Add(v3(0, 0, 0.04)))
	}
	b.paint()
	yaw := 0.6
	tf := b.W.At(o.X, o.Y, z).Yaw(yaw)
	m.SetMat(MatMetal)
	m.LatheAxis(tf.O, up, 0.22, [][2]float64{{0, 0.08}, {0.8, 0.05}, {1, 0.07}}, 8, st.Metal, true)
	b.paint()
	gb := tf.At(0, 0, 0.27)
	m.BevelBox(gb, 0.09, 0.08, 0.05, 0.015, st.Wall2, st.Pan)
	m.BevelBox(gb.At(0.1, 0, 0.04).Pitch(-0.15), 0.012, 0.16, 0.09, 0.006, st.Pan, st.Trim)
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.Tube(gb.P(0.05, d*0.045, 0.02), gb.P(0.42, d*0.045, 0.03), 0.014, 6, hdnGun)
		m.LatheAxis(gb.P(0.36, d*0.045, 0.03), gb.X, 0.07, [][2]float64{{0, 0.02}, {1, 0.02}}, 6, st.Metal, true)
	}
	b.paint()
	m.BevelBox(gb.At(-0.06, 0.12, -0.02), 0.05, 0.035, 0.04, 0.01, hexc(0x5a6a4a), hexc(0x6a7a58))
	lp := v3(0.2, 0.78, z)
	m.SetMat(MatMetal)
	m.Tube(lp, lp.Add(v3(0, 0, 0.48)), 0.014, 6, hdnGun)
	m.LatheAxis(lp.Add(v3(0, 0, 0.48)), v3(1, -0.3, -0.2).Norm(), 0.08, [][2]float64{{0, 0.035}, {1, 0.05}}, 8, st.Metal, true)
	b.paint()
	m.GlowDot(hdnLamp, lp.Add(v3(0.08, -0.025, 0.465)), 0.035)
	if c.Age >= 2 {
		hdnBand(m, v3(0.94, 0.3, z+0.03), v3(0.94, 0.7, z+0.03), up, v3(1, 0, 0), 0.04, 0.002, b.c.PC)
	}
}

func arcCapPalace(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	if b.st.K != xduAtr {
		xduPalace(m, c)
		return
	}
	st := b.st
	s := b.S
	up := v3(0, 0, 1)
	z := b.Pad(0.05, 0.05, s-0.05, s-0.05)
	Exu := 0.7 * b.G
	w1 := b.Block(1.6, 0.35, 3.65, 1.15, z, z+Exu)
	w2 := b.Block(0.35, 1.6, 1.15, 3.65, z, z+Exu)
	fa, La := b.Face(1.6, 0.35, 3.65, 1.15, z, z+Exu, 1)
	b.Windows(fa, -La*0.42, La*0.42, Exu*0.6, 0.12, 4)
	b.Banner(fa, -La*0.1, Exu-0.04, 0.18, 0.38)
	fb, Lb := b.Face(0.35, 1.6, 1.15, 3.65, z, z+Exu, 0)
	b.Windows(fb, -Lb*0.42, Lb*0.42, Exu*0.6, 0.12, 4)
	b.Banner(fb, Lb*0.1, Exu-0.04, 0.18, 0.38)
	for _, q := range [][2]float64{{3.45, 0.75}, {0.75, 3.45}} {
		t := b.Tower(q[0], q[1], z, (1.15+0.08*b.A)*b.G, 0.22)
		if c.Age >= 2 {
			b.Antenna(t, 0.22)
		}
	}
	_, _ = w1, w2
	o := v3(1.15, 1.15, z)
	R := 0.95
	H1 := 1.25 * b.G
	m.LatheAxis(o, up, H1, [][2]float64{{0, R * 1.04}, {0.08, R}, {1, R * 0.96}}, 24, st.Wall, true)
	m.LatheAxis(o, up, 0.12, [][2]float64{{0, R * 1.08}, {1, R * 1.06}}, 24, st.Pan, false)
	m.LatheAxis(o.Add(v3(0, 0, H1-0.02)), up, 0.06, [][2]float64{{0, R * 1.0}, {1, R * 1.0}}, 24, st.Trim, false)
	for _, zz := range []float64{0.42, 0.75} {
		m.SetMat(MatFlat)
		hdnArcBand(m, o, R*0.985, R*0.98, H1*zz, H1*zz+0.08, -0.6, 2.2, 10, st.Win, true)
		b.paint()
	}
	H2 := H1 + 0.45*b.G
	m.LatheAxis(o.Add(v3(0, 0, H1)), up, H2-H1, [][2]float64{{0, R * 0.78}, {1, R * 0.74}}, 20, st.Wall2, true)
	m.LatheAxis(o.Add(v3(0, 0, H2-0.02)), up, 0.05, [][2]float64{{0, R * 0.8}, {1, R * 0.8}}, 20, st.Trim, false)
	m.LatheAxis(o.Add(v3(0, 0, H2+0.03)), up, 0.75*b.G, [][2]float64{{0, R * 0.82}, {0.5, R * 0.45}, {1, 0.05}}, 20, st.Roof, true)
	dd := v3(1, 1, 0).Norm()
	df := hdnWall(o.Add(dd.Mul(R*0.99)), v3(-dd.Y, dd.X, 0), dd)
	hdnArchDoor(m, df, 0.42, 0.35*b.G, 0.08, hexc(0x3a3e40), st.Pan)
	b.paint()
	hdnMark(m, st.Mark, df.P(0, 0.02, 0.75*b.G), dd, v3(-dd.Y, dd.X, 0), 0.3)
	b.paint()
	fz := H2 + 1.25*b.G
	fp := o.Add(v3(0, 0, fz))
	for i := 0; i < 3; i++ {
		an := float64(i)*2*math.Pi/3 + 0.785
		d := v3(math.Cos(an), math.Sin(an), 0)
		bp := o.Add(d.Mul(R * 0.7)).Add(v3(0, 0, H2+0.02))
		path := Spline([]V3{bp, bp.Add(d.Mul(0.3)).Add(v3(0, 0, 0.55*b.G)), fp.Add(d.Mul(0.22)).Add(v3(0, 0, 0.05))}, 4)
		m.SweepF(path, v3(-d.Y, d.X, 0), func(j int, t float64) [][2]float64 {
			w := 0.09*(1-t) + 0.03
			return [][2]float64{{-w, 0}, {0, 0.035}, {w, 0}, {0, -0.035}}
		}, st.Trim, true)
	}
	m.SetMat(MatFlat)
	m.Sphere(fp.X, fp.Y, fp.Z, 0.12, 10, st.Glow.Mix(hexc(0xffffff), 0.4))
	b.paint()
	m.GlowDot(st.Glow, fp, 0.2)
	fo := v3(2.55, 2.55, z)
	m.LatheAxis(fo, up, 0.12, [][2]float64{{0, 0.55}, {1, 0.52}, {1, 0.46}, {0.5, 0.46}}, 18, st.Wall2, false)
	m.SetMat(MatFlat)
	m.LatheAxis(fo.Add(v3(0, 0, 0.09)), up, 0.002, [][2]float64{{0, 0.47}, {1, 0}}, 18, hexc(0x2a7aa8), false)
	b.paint()
	m.LatheAxis(fo, up, 0.32, [][2]float64{{0, 0.08}, {0.7, 0.05}, {1, 0.1}}, 8, st.Trim, true)
	m.GlowDot(hexc(0x9ad8ff), fo.Add(v3(0, 0, 0.4)), 0.06)
	if c.Age >= 1 {
		for _, q := range [][2]float64{{3.75, 1.9}, {1.9, 3.75}} {
			b.Lamp(q[0], q[1], z, 0.45)
		}
	}
	if c.Age >= 2 {
		b.Flag(v3(w1.X1-0.25, w1.CY(), w1.Z), 0.6)
	}
}

func arcCapCouncil(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	if b.st.K != xduAtr {
		xduSpecA(m, c)
		return
	}
	st := b.st
	s := b.S
	up := v3(0, 0, 1)
	z := b.Pad(0.05, 0.05, s-0.05, s-0.05)
	o := v3(2.95, 2.95, z)
	ro, ri := 2.65, 1.55
	a0, a1 := math.Pi*0.94, math.Pi*1.56
	n := 14
	arc := func(r float64) [][2]float64 {
		var p [][2]float64
		for i := 0; i <= n; i++ {
			a := a0 + (a1-a0)*float64(i)/float64(n)
			p = append(p, [2]float64{o.X + math.Cos(a)*r, o.Y + math.Sin(a)*r})
		}
		return p
	}
	plan := arc(ro)
	in := arc(ri)
	for i := len(in) - 1; i >= 0; i-- {
		plan = append(plan, in[i])
	}
	H := 0.72 * b.G
	m.ExtrudeZ(b.W, plan, z, z+0.1, 0.01, st.Pan, st.Pan)
	m.ExtrudeZ(b.W, plan, z+0.1, z+H, 0.015, st.Wall, st.Wall2)
	m.ExtrudeZ(b.W, polyInset(plan, -0.03), z+H, z+H+0.05, 0.01, st.Trim, st.Trim)
	mid := arc(ro - 0.3)
	in2 := arc(ri + 0.35)
	for i := len(in2) - 1; i >= 0; i-- {
		mid = append(mid, in2[i])
	}
	m.ExtrudeZ(b.W, mid, z+H+0.05, z+H+0.28*b.G, 0.012, st.Wall2, st.Roof)
	for i := 0; i <= n; i++ {
		a := a0 + (a1-a0)*float64(i)/float64(n)
		d := v3(math.Cos(a), math.Sin(a), 0)
		p := o.Add(d.Mul(ri - 0.12))
		m.LatheAxis(p, up, H, [][2]float64{{0, 0.055}, {0.06, 0.042}, {0.92, 0.038}, {1, 0.055}}, 8, st.Wall2, true)
		if i%2 == 1 {
			q := o.Add(d.Mul(ri - 0.004))
			t := v3(-d.Y, d.X, 0).Mul(0.06)
			m.Glow(st.Win, q.Sub(t).Add(v3(0, 0, H*0.3)), q.Add(t).Add(v3(0, 0, H*0.3)), q.Add(t).Add(v3(0, 0, H*0.75)), q.Sub(t).Add(v3(0, 0, H*0.75)))
		}
	}
	ring := arc(ri - 0.2)
	eave := append([][2]float64{}, arc(ri+0.02)...)
	for i := len(ring) - 1; i >= 0; i-- {
		eave = append(eave, ring[i])
	}
	m.ExtrudeZ(b.W, eave, z+H-0.04, z+H+0.02, 0.006, st.Trim, st.Trim)
	cols := []RGB{b.c.PC, hexc(0x2f6a3a), hexc(0xb02820), hexc(0xd8b030), hexc(0x3050a0), hexc(0x7a3a8a), hexc(0xe8e0d0), hexc(0xd07020)}
	nf := 6 + c.Age/2
	for i := 0; i < nf; i++ {
		a := a0 + (a1-a0)*(float64(i)+0.5)/float64(nf)
		d := v3(math.Cos(a), math.Sin(a), 0)
		p := o.Add(d.Mul(ro - 0.12)).Add(v3(0, 0, H+0.05))
		hdnFlagPole(m, p, 0.62, 0.26, v3(-d.Y, d.X, 0), st.Trim, cols[i%len(cols)])
	}
	b.paint()
	fo := o.Add(v3(-0.55, -0.55, 0))
	m.LatheAxis(fo, up, 0.03, [][2]float64{{0, 0.95}, {1, 0.93}}, 20, st.Base.Scale(1.08), true)
	m.LatheAxis(fo, up, 0.14, [][2]float64{{0, 0.42}, {0.5, 0.42}, {0.5, 0.32}, {1, 0.32}}, 16, st.Wall2, true)
	m.ExtrudeZ(b.W.At(fo.X, fo.Y, 0), secOctC(0.16, 0.16, 0.05), z+0.14, z+1.05*b.G, 0.01, st.Wall, st.Trim)
	m.LatheAxis(fo.Add(v3(0, 0, 1.05*b.G)), up, 0.18, [][2]float64{{0, 0.09}, {1, 0}}, 4, st.Trim, true)
	hdnMark(m, st.Mark, fo.Add(v3(0.085, 0.085, 0.7*b.G)), v3(1, 1, 0).Norm(), v3(-1, 1, 0).Norm(), 0.2)
	b.paint()
	if c.Age >= 2 {
		for _, q := range [][2]float64{{3.7, 0.35}, {0.35, 3.7}} {
			b.Lamp(q[0], q[1], z, 0.5)
		}
	}
	_ = s
}
