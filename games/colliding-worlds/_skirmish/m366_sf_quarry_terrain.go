package main

import "math"

func quarry27Rock(m *Mesh, f Frame, rx, ry, h, seed float64, base, ledge RGB) {
	const sides = 9
	radii := [6]float64{.85, 1, .88, .96, .68, .35}
	levels := [6]float64{0, .12, .36, .43, .77, .94}
	var last [sides]V3
	for band := range levels {
		var row [sides]V3
		for j := range row {
			t := float64(j)
			a := 2*math.Pi*t/sides + .17*math.Sin(seed+t*1.4)
			s, c := math.Sincos(a)
			w := radii[band] * (.86 + .14*math.Sin(1.8*t+seed) + .05*math.Cos(2.6*t-seed+float64(band)*.8))
			z := levels[band]
			if band > 0 {
				z += .070 * math.Sin(t*1.6+seed) * levels[band]
			}
			row[j] = f.P(rx*(w*c-.16*z), ry*(w*s+.10*z), h*z)
		}
		if band == 0 {
			m.Face(base, row[:]...)
		} else {
			for j := range row {
				k := (j + 1) % sides
				stone := base
				if band == 3 {
					stone = ledge
				} else if band > 3 {
					stone = base.Mix(ledge, .27)
				}
				tone := .89 + .08*math.Sin(float64(j)*1.76+seed)
				m.Face(stone.Scale(tone), last[j], last[k], row[k])
				m.Face(stone.Scale(tone+.045), last[j], row[k], row[j])
			}
		}
		last = row
	}
	crown := f.P(-.15*rx, .09*ry, h)
	for j := range last {
		k := (j + 1) % sides
		m.Face(ledge.Scale(.96+.06*math.Sin(float64(j))), last[j], last[k], crown)
	}
}

func quarry27Crystal(m *Mesh, f Frame, r, h, shear, yaw float64, body, shine RGB) {
	const n = 5
	var foot, waist, cap [n]V3
	for i := 0; i < n; i++ {
		a := yaw + 2*math.Pi*float64(i)/n
		sn, cs := math.Sincos(a)
		foot[i] = f.P(r*.60*cs, r*.58*sn, 0)
		waist[i] = f.P(r*cs+h*shear*.20, r*sn, h*(.17+.03*math.Sin(a)))
		cap[i] = f.P(r*.78*cs+h*shear*.75, r*.76*sn, h*(.63+.13*math.Sin(a+yaw)))
	}
	tip := f.P(h*shear+r*.13, r*.05, h)
	m.Face(body.Scale(.52), foot[:]...)
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		t := .13 + .13*(1+math.Cos(yaw+float64(i)*1.8))
		m.Face(body.Scale(.72), foot[i], foot[j], waist[j], waist[i])
		m.Face(body.Mix(shine, t), waist[i], waist[j], cap[j], cap[i])
		m.Face(shine.Mix(body, .15+.12*float64(i%3)), cap[i], cap[j], tip)
		if i == 1 {

			lineA, lineB := lerp3(waist[i], cap[i], .38), lerp3(cap[i], tip, .48)
			inset := lerp3(cap[i], cap[j], .108)
			m.Glow(shine, lineA, cap[i], lineB, inset)
		}
	}
}
func quarry27Outcrop(m *Mesh, v int) {
	type mass struct{ x, y, rx, ry, h, angle float64 }
	shapes := [4][]mass{
		{{-.05, 0, .33, .31, .89, -.13}, {.17, -.12, .18, .23, .34, .14}, {-.27, .16, .21, .13, .26, .63}},
		{{-.15, -.014, .34, .22, .47, -.18}, {.17, .035, .26, .22, .67, .08}, {.35, .07, .14, .16, .28, .29}},
		{{-.19, -.11, .22, .19, .70, -.31}, {.10, .088, .24, .23, .97, .26}, {.29, -.19, .19, .12, .28, -.37}},
		{{-.23, .04, .26, .29, .37, .2}, {.13, .13, .28, .26, .49, .34}, {.16, -.19, .25, .19, .26, -.14}},
	}
	f := WorldFrame()
	rock, layer := hexc(0x5e6254), hexc(0x959178)
	m.Begin(1)
	m.SetMat(MatRock)
	for j, q := range shapes[v] {
		quarry27Rock(m, f.At(q.x, q.y, 0).Yaw(q.angle), q.rx, q.ry, q.h, float64(v*5+j)+.64, rock, layer)
	}
	m.Begin(2)
	m.SetMat(MatCrystal)
	for j := 0; j < 4; j++ {
		t := float64(j)
		phi := 1.24*t + .42*float64(v)
		sn, cs := math.Sincos(phi)
		quarry27Crystal(m, f.At(cs*.29, sn*.23, .022).Yaw(phi), .029+.011*float64(j%2), .10+.044*float64(j%3), .21+.05*t, phi, hexc(0x296340), hexc(0x87b66e))
	}
}
func quarry27Field(m *Mesh, v int) {
	f := WorldFrame()
	blue := v >= 3
	typeID := v % 3
	stratum, base, shine := hexc(0x334b3a), hexc(0x15713b), hexc(0xa1f782)
	if blue {
		stratum, base, shine = hexc(0x364557), hexc(0x235ba7), hexc(0x9aeafa)
	}
	m.Begin(1)
	m.SetMat(MatRock)
	quarry27Rock(m, f, .375, .309, .055, .71+float64(typeID), stratum, stratum.Mix(shine, .22))
	m.Begin(2)
	m.SetMat(MatCrystal)
	type shoot struct{ x, y, r, h, bend, angle float64 }
	gardens := [3][]shoot{
		{{-.055, 0, .073, .432, -.12, -.38}, {.104, .068, .078, .306, .35, .50}, {-.187, .132, .062, .252, .42, 2.40}, {.181, -.104, .065, .213, .48, -.62}, {-.098, -.165, .051, .177, .44, -1.96}, {.282, .085, .045, .141, .43, .61}, {-.214, -.068, .037, .147, .45, -2.76}},
		{{-.180, -.02, .080, .349, .29, 2.93}, {-.04, .08, .089, .478, -.11, -.96}, {.103, .113, .067, .345, .36, 1.18}, {.205, -.025, .069, .246, .47, -.13}, {-.079, -.139, .068, .236, .41, -1.83}, {.088, -.165, .047, .185, .43, -.82}, {-.259, .129, .045, .177, .51, 2.7}, {.257, .133, .038, .137, .47, .72}},
		{{-.194, -.063, .067, .259, .54, -2.80}, {-.104, .044, .076, .355, .30, 2.35}, {.040, .002, .081, .440, .24, -.33}, {.181, -.098, .069, .268, .52, -.50}, {.119, .166, .057, .226, .32, .65}, {-.105, -.173, .047, .173, .49, -1.88}},
	}
	for i, s := range gardens[typeID] {
		fc := f.At(s.x, s.y, .024).Yaw(s.angle)
		quarry27Crystal(m, fc, s.r, s.h, s.bend, .61+float64(i)*.81, base.Mix(shine, .05*float64(i%3)), shine)
	}
}
