package main

import "math"

func deremevLimb27(m *Mesh, path []V3, radii []float64, sides int, color RGB, phase float64) {
	var previous []V3
	side := v3(.16, .91, .31)
	for i, p := range path {
		tan := path[min(i+1, len(path)-1)].Sub(path[max(0, i-1)]).Norm()
		side = side.Sub(tan.Mul(side.Dot(tan)))
		if side.Len() < .01 {
			side = tan.Cross(v3(0, 0, 1))
			if side.Len() < .01 {
				side = v3(1, 0, 0)
			}
		}
		side = side.Norm()
		up := tan.Cross(side).Norm()
		row := make([]V3, sides)
		for j := range row {
			ang := 2 * math.Pi * float64(j) / float64(sides)
			s, c := math.Sincos(ang)
			r := radii[i] * (1 + .067*math.Sin(3*ang+phase) + .046*math.Sin(5*ang+phase*.64))
			row[j] = p.Add(side.Mul(c * r)).Add(up.Mul(s * r))
		}
		if i > 0 {
			for j := range row {
				k := (j + 1) % len(row)
				tone := .96 + .055*math.Sin(float64(j)*2.65+phase)
				m.Face(color.Scale(tone), previous[j], previous[k], row[k], row[j])
			}
		}
		previous = row
	}
	m.Face(color, previous...)
}
