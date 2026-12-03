package main

import "math"

func rayGlowOrb(m *Mesh, c V3, r float64, col RGB) {
	old := m.SetMat(MatFlat)
	n := 8
	top, bot := c.Add(v3(0, 0, r)), c.Add(v3(0, 0, -r))
	ring := make([]V3, n)
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		ring[i] = c.Add(v3(math.Cos(a)*r, math.Sin(a)*r, 0))
	}
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		m.Glow(col, ring[i], ring[j], top)
		m.Glow(col.Scale(0.8), ring[j], ring[i], bot)
	}
	m.SetMat(old)
}
