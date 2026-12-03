package main

import "math"

func sfIconShade(x, y float64, small bool) (r, g, b, a float64) {
	rr := 0.2
	dx := math.Max(math.Abs(x-0.5)-(0.5-rr), 0)
	dy := math.Max(math.Abs(y-0.5)-(0.5-rr), 0)
	dBox := math.Hypot(dx, dy) - rr
	if dBox > 0 {
		return 0, 0, 0, 0
	}

	r, g, b, a = 0.03+0.05*y, 0.04+0.03*y, 0.12+0.06*(1-y), 1
	neb := math.Exp(-((x-0.25)*(x-0.25)+(y-0.3)*(y-0.3))*18) * 0.35
	r, g, b = r+neb*0.6, g+neb*0.2, b+neb*0.8
	if !small {

		for _, s := range [][3]float64{{0.18, 0.2, 0.012}, {0.82, 0.18, 0.009}, {0.72, 0.82, 0.01}, {0.15, 0.75, 0.008}, {0.4, 0.12, 0.007}} {
			if math.Hypot(x-s[0], y-s[1]) < s[2] {
				r, g, b = 0.95, 0.95, 1
			}
		}
		if dBox > -0.035 && dBox < -0.018 {
			return 0.78, 0.62, 0.3, 1
		}
	}

	cx, cy, R := 0.54, 0.54, 0.25
	ring := func() (bool, float64) {

		ux, uy := x-cx, y-cy
		ca, sa := math.Cos(-0.45), math.Sin(-0.45)
		px, py := ux*ca-uy*sa, ux*sa+uy*ca
		e := math.Hypot(px/0.42, py/0.12)
		return e > 0.78 && e < 1.0, e
	}
	d := math.Hypot(x-cx, y-cy)
	inRing, _ := ring()
	behind := (y-cy)*math.Cos(0.45)+(x-cx)*math.Sin(0.45) < 0
	if inRing && behind {
		r, g, b = 0.85, 0.7, 0.45
	}
	if d < R {

		l := math.Max(0, 1-math.Hypot(x-(cx-0.1), y-(cy-0.1))/(R*1.6))
		band := 0.5 + 0.5*math.Sin((y-cy)*28+math.Sin(x*9))
		r = 0.15 + 0.55*l + 0.1*band
		g = 0.3 + 0.45*l
		b = 0.55 + 0.4*l
	}
	if inRing && !behind {
		r, g, b = 0.92, 0.78, 0.5
	}

	sd := math.Hypot(x-0.78, y-0.26)
	if sd < 0.08 && !small {
		k := 1 - sd/0.08
		r, g, b = r+k*k*0.9, g+k*k*0.8, b+k*k*0.5
	}
	return math.Min(1, r), math.Min(1, g), math.Min(1, b), a
}
