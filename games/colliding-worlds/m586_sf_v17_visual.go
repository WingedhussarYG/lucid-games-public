package main

import (
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

func v17FishMesh(variant, frame int) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	for n := 0; n < 3; n++ {
		fm := NewMesh()
		col := []RGB{hexc(0x769b91), hexc(0x90ada5), hexc(0x658b98)}[(variant+n)%3]
		fm.SetMat(MatSkin)
		fm.Loft([]float64{-.32, -.17, .05, .23, .3}, [][][2]float64{
			{{0, -.01}, {.025, 0}, {0, .025}, {-.025, 0}},
			{{0, -.06}, {.07, 0}, {0, .09}, {-.07, 0}},
			{{0, -.07}, {.09, 0}, {0, .11}, {-.09, 0}},
			{{0, -.035}, {.05, 0}, {0, .06}, {-.05, 0}},
			{{0, 0}, {.01, 0}, {0, .01}, {-.01, 0}},
		}, col, true)
		sway := math.Sin(float64(frame)*math.Pi/2+float64(n)) * .06
		fm.Face(col.Scale(.7), v3(-.28, 0, .01), v3(-.48, sway-.08, .12), v3(-.41, sway, .03), v3(-.48, sway+.08, -.06))
		fm.Face(col.Scale(.8), v3(-.16, 0, .07), v3(-.08, 0, .19), v3(.12, 0, .07))
		for _, s := range []float64{-1, 1} {
			fm.Face(col.Scale(.65), v3(.03, s*.07, .01), v3(-.09, s*.15, -.035), v3(-.13, s*.06, .01))
			fm.GlowDot(hexc(0x15252a), v3(.22, s*.042, .035), .012)
		}
		scale, yaw := .6+float64(n)*.06, float64(variant)*.35+.4
		off := v3(float64(n-1)*.27, float64(n%2)*.3-.15, -.02)
		fm.Transform(func(p V3) V3 { return rotZ(p.Mul(scale), yaw).Add(off) })
		m.Parts = append(m.Parts, fm.Parts...)
	}
	return m
}

func (r *Renderer) drawV17Fish(dst *ebiten.Image, e *Ent, zb int, dark bool) {
	frame := int(r.clock*3+float64(e.ID%4)) % 4
	variant := e.ID % 3
	key := sprKey{k: 20, id: int32(variant), fr: int8(frame), zb: int8(zb)}
	s := r.sprite(key, func() *Mesh { return v17FishMesh(variant, frame) }, false)
	r.drawSprite(dst, s, e.X+.055*math.Sin(r.clock*.7+float64(e.ID)), e.Y, -.025, zb, .78, RGB{}, dark)
}

func v17VUFAMode(g *Game, e *Ent) int8 {
	if sofiKey(e) != "sofi_vufa" {
		return 0
	}
	for _, id := range e.Inside {
		p := g.E(id)
		if p == nil || p.Dead {
			continue
		}
		switch sofiKey(p) {
		case "sofi_engineer":
			return 2
		case "sofi_medic":
			return 3
		case "sofi_sniper":
			return 4
		case "sofi_sudaza", "sofi_javelin":
			return 5
		case "sofi_dapina", "sofi_ccommando":
			return 6
		case "sofi_gesupo", "sofi_frogman", "sofi_mezogi":
			return 7
		default:
			return 1
		}
	}
	return 0
}

func v17VUFAMesh(u *UnitData, civ *CivData, pc RGB, dir float64, anim, frame int, mode int8) *Mesh {
	su := sfUnitByID[u.ID]
	if mode == 0 || su == nil || su.Key != "sofi_vufa" {
		return unitMesh(u, civ, pc, dir, anim, frame)
	}
	c := &SFCtx{U: su, F: su.f, PC: pc, Anim: anim, Frame: frame, Fight: anim == 2}
	if anim == 2 {
		c.Atk = []float64{0, .5, 1, .5}[frame%4]
	}
	m := NewMesh()
	m.Unit = true
	sofiIFVM(m, c)

	for _, part := range m.Parts {
		keep := part.F[:0]
		for _, face := range part.F {
			above := true
			for _, p := range face.P {
				above = above && p.Z >= .659
			}
			if !above {
				keep = append(keep, face)
			}
		}
		part.F = keep
	}
	m.Begin(1)
	m.SetMat(MatPaint)
	m.Face(sofiSteelL, v3(-.8, -.38, .66), v3(.3, -.38, .66), v3(.3, .38, .66), v3(-.8, .38, .66))
	sofiExhaust(m, -.6, -.24, .665, .8)
	sofiHatch(m, v3(-.45, .15, .66), .07, sofiSteelL)
	f := WorldFrame().At(-.12, 0, .72)
	m.BevelBox(f, .19, .16, .07, .025, sofiSteel, sofiSteelL)
	m.BevelBox(f.At(-.1, 0, .08), .045, .13, .012, .004, pc, pc)
	gun := func(y, z, length, radius float64) {
		m.SetMat(MatMetal)
		m.Tube(f.P(.15, y, z), f.P(.15+length, y, z), radius, 8, sofiGun)
		m.LatheAxis(f.P(.15+length, y, z), f.X, .035, [][2]float64{{0, radius * 1.3}, {1, radius * 1.3}}, 8, sofiBlack, true)
	}
	switch mode {
	case 1:
		gun(0, .08, .38, .025)
	case 2:
		m.HDLimb(f.P(0, 0, .08), f.P(.22, 0, .25), f.Z, .04, .04, .035, .035, .03, .03, .008, sofiSteelL)
		for _, s := range []float64{-1, 1} {
			m.Tube(f.P(.22, 0, .25), f.P(.32, s*.06, .23), .018, 6, sofiGun)
			m.Tube(f.P(.32, s*.06, .23), f.P(.38, s*.025, .23), .014, 6, sofiGun)
		}
	case 3:
		gun(0, .08, .24, .045)
		m.BevelBox(f.At(-.04, 0, .14), .11, .13, .07, .02, hexc(0xe3ecee), hexc(0xf5f5f5))
		red := hexc(0xc52d35)
		m.BevelBox(f.At(-.04, 0, .215), .07, .025, .004, 0, red, red)
		m.BevelBox(f.At(-.04, 0, .215), .025, .085, .004, 0, red, red)
	case 4:
		gun(0, .08, .72, .018)
		m.Tube(f.P(.07, 0, .15), f.P(.24, 0, .15), .025, 8, sofiGun)
	case 5:
		for _, s := range []float64{-1, 1} {
			m.BevelBox(f.At(.04, s*.19, .14), .24, .07, .07, .015, sofiSteel, sofiSteelL)
			m.BevelBox(f.At(.285, s*.19, .14), .008, .055, .055, .006, sofiBlack, sofiBlack)
		}
	case 6:
		gun(0, .08, .32, .045)
		for i := 0; i < 3; i++ {
			m.Torus(f.P(.2+float64(i)*.09, 0, .08), f.X, .06, .012, 8, 4, hexc(0x80dfff))
		}
		m.GlowDot(hexc(0x8aefff), f.P(.51, 0, .08), .035)
	case 7:
		gun(-.055, .08, .42, .026)
		gun(.055, .08, .42, .026)
	}
	m.Transform(func(p V3) V3 { return rotZ(p.Mul(sfH*sfDisplaySize(su)), dir) })
	return m
}

func (r *Renderer) drawV17NanoDome(dst *ebiten.Image, g *Game, f *SupFX) {
	a := math.Min(1, math.Min(g.Time-f.T0, f.T1-g.Time))
	if a <= 0 {
		return
	}
	var t qhmTris
	const segments, rows = 24, 7
	var prev [segments + 1]uint16
	for row := 0; row <= rows; row++ {
		el := float64(row) / rows * math.Pi / 2
		var cur [segments + 1]uint16
		for j := 0; j <= segments; j++ {
			an := float64(j) / segments * 2 * math.Pi
			x, y := r.ToScreen(f.X+kabuDomeR*math.Cos(el)*math.Cos(an), f.Y+kabuDomeR*math.Cos(el)*math.Sin(an), kabuDomeR*math.Sin(el)*.65)
			cur[j] = t.v(x, y, f.Col, a*(.07+.06*math.Sin(el)))
			if row > 0 && j > 0 {
				t.quad(prev[j-1], prev[j], cur[j], cur[j-1])
			}
		}
		prev = cur
	}
	t.draw(dst, ebiten.BlendSourceOver)
	r.drawRingAt(dst, f.X, f.Y, kabuDomeR, f.Col, .7*a)
	for k := 0; k < 4; k++ {
		an := float64(k) * math.Pi / 4
		var px, py float64
		for j := 0; j <= 20; j++ {
			q := float64(j) / 20 * math.Pi
			x, y := r.ToScreen(f.X+kabuDomeR*math.Cos(q)*math.Cos(an), f.Y+kabuDomeR*math.Cos(q)*math.Sin(an), kabuDomeR*math.Sin(q)*.65)
			if j > 0 {
				v17Line(&t, px, py, x, y, .65*r.S, f.Col, .26*a)
			}
			px, py = x, y
		}
	}
	t.draw(dst, ebiten.BlendSourceOver)
}

func v17Line(t *qhmTris, x0, y0, x1, y1, width float64, col RGB, alpha float64) {
	dx, dy := x1-x0, y1-y0
	n := math.Hypot(dx, dy)
	if n < .001 {
		return
	}
	x, y := -dy/n*width, dx/n*width
	t.quad(t.v(x0+x, y0+y, col, alpha), t.v(x1+x, y1+y, col, alpha), t.v(x1-x, y1-y, col, alpha), t.v(x0-x, y0-y, col, alpha))
}

func v17FujiSky(t *qhmTris, cx, by, s float64, skyCol func(float64) RGB) {
	poly := [][2]float64{{-.6, 0}, {-.42, -.045}, {-.28, -.13}, {-.14, -.29}, {-.055, -.43}, {.045, -.43}, {.13, -.29}, {.28, -.13}, {.46, -.035}, {.6, 0}}
	center := t.v(cx, by, hexc(0x747f9b).Mix(skyCol(by), .18), 1)
	var prev uint16
	for i, p := range poly {
		y := by + p[1]*s
		v := t.v(cx+p[0]*s, y, hexc(0x6b7492).Mix(skyCol(y), .18), 1)
		if i > 0 {
			t.tri(center, prev, v)
		}
		prev = v
	}
	snow := [][2]float64{{-.14, -.29}, {-.105, -.31}, {-.075, -.30}, {-.04, -.345}, {0, -.32}, {.03, -.35}, {.075, -.31}, {.13, -.29}, {.045, -.43}, {-.055, -.43}}
	center = t.v(cx, by-.38*s, hexc(0xf2eced), 1)
	for i, p := range snow {
		q := snow[(i+1)%len(snow)]
		t.tri(center, t.v(cx+p[0]*s, by+p[1]*s, hexc(0xe6e2eb), 1), t.v(cx+q[0]*s, by+q[1]*s, hexc(0xf2eced), 1))
	}
	for _, x := range []float64{-.18, -.06, .08, .22} {
		v17Line(t, cx+x*.25*s, by-.4*s, cx+x*s, by-.13*s, .001*s, hexc(0x848cab), .55)
	}
}

func sfV17VoiceLine(e *Ent, civ string, line, pick, spk int) *Smp {
	if e == nil || e.U == nil {
		return voiceLine(civ, line, pick, spk)
	}
	u := sfUnitByID[e.U.ID]
	if u == nil || u.f == nil {
		return voiceLine(civ, line, pick, spk)
	}
	f := *u.f
	f.Key += ":" + u.Key
	f.Voice = sfVoiceOf(u.f)
	if f.Voice.Pitch == 0 {
		f.Voice.Pitch = 1
	}
	pitch := 1.0
	switch u.Role {
	case RWorker, RScout:
		pitch = 1.12
	case RHeavyInf, RAntiArmor, RWalker, RAssault, RSuper:
		pitch = .84
	case RSniper, RCaster, RDuelist:
		pitch = .95
	case RHero, RLeader:
		pitch = .89
	case RMedic:
		pitch = 1.06
	}
	h := 0
	for _, r := range u.Key {
		h = (h*31 + int(r)) % 997
	}
	pitch *= .97 + float64(h%7)*.01
	if u.f.Franchise == "ffr" {
		if strings.Contains(u.Key, "grunt") {
			f.Voice.Lang, pitch = "rabope", 1.3
		} else if strings.Contains(u.Key, "vivani") {
			f.Voice.Lang, pitch = "puvagit", .8
		}
	}
	switch u.Key {
	case "sofi_gesupo", "poza_lulana", "kabu_mapugu", "kabu_archer", "kabu_duvinok":
		f.Voice.Female = true
	}
	f.Voice.Pitch *= pitch
	return sfVoiceLine(&f, line, pick, spk)
}
