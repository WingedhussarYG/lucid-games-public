package main

import "math"

func deremevShrine251(m *Mesh, kind int) {
	stone, white, moss := hexc(0x758075), hexc(0xb5b6a0), hexc(0x6b8163)
	m.SetMat(MatRock)
	deremevDisk251(m, v3(0, 0, 0), .075, [][2]float64{{0, .45}, {.2, .46}, {.39, .401}, {.60, .396}, {.67, .34}, {1, .331}}, 10, stone)
	deremevDisk251(m, v3(0, 0, .073), .021, [][2]float64{{0, .320}, {1, .298}}, 10, moss)
	if kind == 1 {

		wood, roof := hexc(0x5e483d), hexc(0x537b71)
		for _, x := range []float64{-.16, .12} {
			for _, y := range []float64{-.18, .18} {
				m.SetMat(MatBark)
				deremevLimb27(m, []V3{v3(x, y, .08), v3(x*.97, y*1.13, .285), v3(x*.91, y*1.01, .441)}, []float64{.031, .023, .021}, 7, wood, x+y)
			}
		}
		m.SetMat(MatPlank)
		m.BevelBox(WorldFrame().At(-.016, 0, .307), .188, .205, .025, .014, wood, hexc(0x9c8163))
		m.SetMat(MatSlate)
		for _, sg := range []float64{-1, 1} {
			for i := 0; i < 7; i++ {
				x := -.17 + .055*float64(i)
				rel := float64(i) / 6
				a, b := v3(x-.035, sg*.021, .537-.04*rel), v3(x+.045, sg*.012, .508-.048*rel)
				c, d := v3(x+.016, sg*(.298-.058*rel), .383-.071*rel), v3(x-.151, sg*(.410-.075*rel), .434-.148*rel)
				vein := lerp3(a, d, .61).Add(v3(0, 0, .027))
				m.Face(roof.Scale(1.02+.06*float64(i%2)), a, b, c, vein)
				m.Face(roof.Scale(.79), vein, c, d)
				m.Face(roof.Scale(.93), a, vein, d)
			}
		}
		m.SetMat(MatBark)
		deremevLimb27(m, []V3{v3(.1, 0, .49), v3(.142, 0, .56), v3(.21, 0, .582), v3(.265, 0, .544)}, []float64{.046, .040, .029, .002}, 7, white, 0)
		return
	}

	m.SetMat(MatRock)
	d := kind == 2
	coat := white
	if !d {
		coat = hexc(0x99a5a2)
	}
	for _, s := range []float64{-1, 1} {
		for _, x := range []float64{-.18, .118} {
			y := s * .076
			knee := x + .023
			if x < 0 {
				knee = x + .075
			}
			deremevLimb27(m, []V3{v3(x, y, .270), v3(knee, s*.087, .185), v3(x-.017, s*.091, .098)}, []float64{.032, .021, .011}, 6, coat.Scale(.88), s+x)
		}
	}
	deremevLimb27(m, []V3{v3(-.244, 0, .265), v3(-.146, 0, .303), v3(.021, 0, .315), v3(.141, 0, .334)}, []float64{.042, .085, .078, .068}, 9, coat, .5)
	if d {
		deremevLimb27(m, []V3{v3(.105, 0, .319), v3(.147, 0, .408), v3(.174, 0, .507), v3(.249, 0, .498), v3(.283, 0, .468)}, []float64{.069, .047, .044, .035, .010}, 8, coat, 1)
		for _, sg := range []float64{-1, 1} {
			p := func(x, y, z float64) V3 { return v3(x, sg*y, z) }
			antler := hexc(0xcbb38e)
			deremevLimb27(m, []V3{p(.165, .020, .508), p(.108, .091, .572), p(.002, .155, .635), p(-.066, .185, .735)}, []float64{.016, .014, .009, .001}, 6, antler, sg)
			for i := 0; i < 3; i++ {
				t := float64(i) / 3
				v := lerp3(p(.120, .082, .566), p(-.032, .177, .694), t)
				deremevLimb27(m, []V3{v, v.Add(p(.026, .024, .044)), v.Add(p(.047, .018, .103-.023*t))}, []float64{.009, .006, .0008}, 5, antler, t)
			}
			deremevLimb27(m, []V3{p(.164, .023, .505), p(.132, .068, .519), p(.113, .082, .543)}, []float64{.014, .017, .001}, 5, coat, sg)
		}
	} else {
		deremevLimb27(m, []V3{v3(.094, 0, .319), v3(.145, 0, .379), v3(.192, 0, .433), v3(.246, 0, .452), v3(.300, 0, .502)}, []float64{.084, .086, .062, .049, .023}, 8, coat, 1)
		for _, s := range []float64{-1, 1} {
			deremevLimb27(m, []V3{v3(.163, s*.049, .435), v3(.126, s*.058, .489), v3(.122, s*.077, .536)}, []float64{.025, .020, .001}, 5, coat, s)
		}
		deremevLimb27(m, []V3{v3(-.209, 0, .297), v3(-.303, .005, .266), v3(-.356, -.018, .192), v3(-.328, -.043, .143)}, []float64{.030, .047, .035, .001}, 7, coat.Scale(.9), 2)
	}
}

func deremevCinderRing251(m *Mesh) {
	stone, ember := hexc(0x58534b), hexc(0xf58d40)
	m.SetMat(MatRock)
	deremevDisk251(m, v3(0, 0, .002), .030, [][2]float64{{0, .442}, {1, .414}}, 14, stone)
	for j := 0; j < 9; j++ {
		a := float64(j)*2*math.Pi/9 + .16
		f := WorldFrame().Yaw(a).At(.325, 0, .04)
		m.SetMat(MatRock)
		height := .092 + .065*(.5+.5*math.Sin(float64(j)*2))
		m.BevelBox(f.Pitch(.15), .029, .065, height, .018, stone.Scale(.85), hexc(0x91846d))
		m.SetMat(MatGlass)
		m.Glow(ember, f.P(-.033, -.013, .022), f.P(-.037, 0, .077), f.P(-.029, .014, .051), f.P(-.033, .005, .082))
	}
	m.SetMat(MatGround)
	deremevDisk251(m, v3(0, 0, .029), .017, [][2]float64{{0, .174}, {1, .148}}, 11, hexc(0x3b342e))
	for i := 0; i < 5; i++ {
		a := float64(i) * 2.18
		deremevLimb27(m, []V3{deremevRadial251(a, .108, .046), deremevRadial251(a+.32, .031, .084), deremevRadial251(a+.48, .055, .139)}, []float64{.017, .015, .002}, 5, hexc(0x996040), a)
	}
}
