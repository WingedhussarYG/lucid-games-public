package main

func pozaSandbags(m *Mesh, pts []V3, k int) {
	m.SetMat(MatCloth)
	col := hexc(0x8a7c58)
	for i := 0; i+1 < len(pts); i++ {
		a, b := pts[i], pts[i+1]
		l := b.Sub(a).Len()
		n := int(l/0.11) + 1
		f := FrameAlong(a, b, v3(0, 0, 1))
		for r := 0; r < k; r++ {
			off := 0.0
			if r%2 == 1 {
				off = 0.5
			}
			for j := 0; j < n; j++ {
				t := (float64(j) + off) / float64(n)
				if t > 1 {
					continue
				}
				q := lerp3(a, b, t)
				cc := col.Scale(0.92 + 0.08*float64((i+j+r)%3))
				m.BevelBox(Frame{q.Add(v3(0, 0, 0.03+float64(r)*0.05)), f.X, f.Y, f.Z}, 0.055, 0.04, 0.026, 0.018, cc, cc.Scale(1.05))
			}
		}
	}
	m.SetMat(MatPaint)
}
