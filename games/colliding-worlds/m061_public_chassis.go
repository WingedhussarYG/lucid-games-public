package main

const (
	publicBastionWalker = "pa_jangseung_citadel_walker"
	publicWingWalker    = "pa_biik_foldwing_ground"
	publicWingAircraft  = "pa_biik_foldwing_air"
	publicDeployWing    = "pa_deploy_biik_air"
	publicLandWing      = "pa_land_biik_walker"
)

var publicChassisTitles = map[string]string{
	publicBastionWalker: "장승호 · 중성벽기",
	publicWingWalker:    "비익호 · 보행형",
	publicWingAircraft:  "비익호 · 비행형",
}
var publicModeTitles = map[string]string{publicDeployWing: "운용 방식 · 비행 전개", publicLandWing: "운용 방식 · 보행 전개"}

func init() {
	for _, key := range []string{publicDeployWing, publicLandWing} {
		sfAbCustom[key] = kabuMorph
	}
	sfAddUnits("cw_panasia", func(f *SFFaction) {
		bastion := Cost{W: 420, G: 390, S: 115}
		foldwing := Cost{F: 48, W: 126, G: 145}
		f.U(SFUnit{Key: publicBastionWalker, Name: publicChassisTitles[publicBastionWalker], Role: RSuper, Bld: BStable, Age: 3, H: 7.8, R: 1.0, HP: 1850, Atk: 72, Rng: 7, Spd: .73, Cost: &bastion, Time: 75, AA: 0, Volley: 3})
		ground := f.U(SFUnit{Key: publicWingWalker, Name: publicChassisTitles[publicWingWalker], Role: RWalker, Bld: BStable, Age: 2, H: 2.9, R: .44, HP: 390, Atk: 26, Rng: 5, Spd: 1.4, Cost: &foldwing, Time: 37, AA: 1})
		air := f.U(SFUnit{Key: publicWingAircraft, Name: publicChassisTitles[publicWingAircraft], Role: RFighter, Bld: BStable, Age: 2, H: 2.9, R: .44, HP: 390, Atk: 24, Rng: 5.5, Spd: 2.25, Fly: true, Alt: 2.1, Cost: &foldwing, Time: 37, AA: 1})
		kabuAb(ground, kabuMorphAb(publicDeployWing, publicModeTitles[publicDeployWing], publicWingAircraft))
		kabuAb(air, kabuMorphAb(publicLandWing, publicModeTitles[publicLandWing], publicWingWalker))
	})
}

func publicChassisModel(m *Mesh, c *SFCtx, p publicArtProfile, u publicUniform) bool {
	if c.U == nil {
		return false
	}
	key := c.U.Key
	if key != publicBastionWalker && key != publicWingWalker && key != publicWingAircraft {
		return false
	}
	m.ZBuf = true
	lacquer := hexc(0x425752).Mix(u.shell, .36)
	brass := hexc(0xcaa359).Mix(c.PC, .16)
	dark := hexc(0x283a40)
	light := hexc(0x7bc6c4)
	if key == publicBastionWalker {
		publicWalker(m, c, p, u, RSuper)

		for _, side := range []float64{-1, 1} {
			y := side * .34
			m.Box(-.21, y-.11, 1.09, .20, y+.11, 1.23, lacquer, brass)
			m.Pyramid(-.29, y-.16, .26, y+.16, 1.23, .16, lacquer)
			m.Rod(v3(-.19, y, 1.27), v3(-.29, y, 1.51), .024, .008, 7, brass)
			m.Rod(v3(.10, y, 1.12), v3(.55-c.Atk*.13, y, 1.10), .056, .038, 8, dark)
		}
		m.Cylinder(0, 0, 1.20, .11, .17, 9, brass)
		m.Cone(0, 0, 1.31, .13, .20, 9, lacquer)
		return true
	}
	air := key == publicWingAircraft
	z := .83
	if air {
		z = .20
	}
	m.Ellipsoid(v3(-.34, 0, z), v3(.35, 0, z+.04), .16, 10, lacquer)
	m.Ellipsoid(v3(.04, 0, z+.07), v3(.29, 0, z+.09), .086, 8, light)
	m.Rod(v3(-.37, 0, z), v3(-.65, 0, z+.10), .058, .018, 7, brass)
	for _, side := range []float64{-1, 1} {
		root := v3(.03, side*.14, z)
		outer := v3(-.37, side*.24, z+.17)
		if air {
			outer = v3(-.21, side*.80, z+.02)
		}
		m.Face(lacquer, root, v3(.14, side*.28, z+.02), outer, v3(-.31, side*.25, z-.03))
		m.Rod(root, outer, .039, .021, 7, brass)
		m.Ellipsoid(v3(-.30, side*.19, z-.04), v3(.06, side*.19, z-.04), .082, 8, dark)
		if air {
			m.Box(-.23, side*.14-.035, z-.16, .16, side*.14+.035, z-.10, lacquer, brass)
		} else {
			hip := v3(-.05, side*.10, .72)
			knee := v3(.16+side*c.Walk*.12, side*.17, .44)
			foot := v3(-.03-side*c.Walk*.16, side*.18, .07)
			m.Rod(hip, knee, .067, .065, 7, lacquer)
			m.Rod(knee, foot, .062, .039, 7, brass)
			m.Box(foot.X-.095, foot.Y-.055, .03, foot.X+.13, foot.Y+.055, .10, dark, lacquer)
		}
	}
	return true
}
