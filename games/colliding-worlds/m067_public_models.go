package main

func publicCouncilBuilding(m *Mesh, k BKind, c *SFBCtx) bool {
	if c.F == nil || (k != BTownCenter && k != BWonder) {
		return false
	}
	name := c.F.Key // never the display name
	if name != "kakaruku" && !(name == "empire" && k == BWonder) {
		return false
	}
	m.ZBuf = true
	stone := hexc(0xa29985)
	ivory := hexc(0xced0ba)
	dark := hexc(0x464b48)
	accent := c.PC
	m.Box(-.42, -.36, 0, .42, .36, .06, stone, ivory)
	switch name {
	case "kakaruku":
		publicKakarukuPalace(m, c)
	default:
		m.Box(-.35, -.26, .06, .35, .26, .20, dark, ivory)
		m.Box(-.28, -.20, .20, .28, .20, .31, stone, ivory)
		for _, d := range []float64{-1, 1} {
			m.Box(-.30, d*.23-.045, .10, .20, d*.23+.045, .36, dark, stone)
			m.Box(.19, d*.23-.045, .36, .22, d*.23+.045, .56, accent, ivory)
		}
		m.Cylinder(0, 0, .31, .12, .135, 10, ivory)
		m.Cone(0, 0, .43, .10, .14, 10, dark)
	}
	m.Transform(func(v V3) V3 { return v.Mul(c.S).Add(v3(c.S/2, c.S/2, 0)) })
	return true
}
