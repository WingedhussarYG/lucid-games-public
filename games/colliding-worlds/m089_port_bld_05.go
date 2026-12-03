package main

import (
	"math"
)

type flgB struct {
	H, Bulk, Legs, HeadK                  float64
	Pose                                  int
	Female, Bare                          bool
	Skin, Top, Pants, Boot, Glove, Sleeve RGB
	NoFace                                bool
	Shield                                bool
	Close                                 bool
	Head                                  DtHead
	Lo                                    bool
	Vest                                  bool
}

type flgRig struct {
	HDRig
	TF      Frame
	TL, B   float64
	HeadK   float64
	HC      V3
	Skin    RGB
	WalkStp float64
	AtkT    float64
	WeaponD V3
	D       *DtBody
	FX      float64
}

func flgMakeRig(c *SFCtx, o flgB) *flgRig {
	b := o.Bulk
	if b == 0 {
		b = 1
	}
	hk := o.HeadK
	if hk == 0 {
		hk = 1
	}
	base := hdHumanRig(c, RigOpt{Pose: 3, Bulk: b, H: o.H, Legs: o.Legs})
	r := &flgRig{HDRig: base, B: b, HeadK: hk, Skin: o.Skin, AtkT: c.Atk}
	t := r.H
	P := func(x, y, z float64) V3 {
		return V3{x * t, y * t, z * t}
	}
	atk := c.Atk
	up := math.Sin(atk * math.Pi)
	stp := c.Walk * 0.03
	r.WalkStp = c.Walk
	switch o.Pose {
	case flgPSword:
		rest, hit := P(0.19, -0.2*b, 0.6), P(0.34, -0.12*b, 0.66)
		r.HandR = lerp3(rest, hit, atk).Add(P(-0.14*up, -0.03*up, 0.34*up))
		r.ElR = P(0.03+0.06*atk, -0.22*b, 0.63+0.14*up)
		r.ElL, r.HandL = P(0.06, 0.22*b, 0.62), P(0.2, 0.15*b, 0.68)
		r.WeaponD = v3(0.42+0.5*atk-0.5*up, -0.05, 0.9-0.75*atk+0.3*up).Norm()
	case flgPDual:
		rest, hit := P(0.19, -0.2*b, 0.6), P(0.34, -0.12*b, 0.66)
		r.HandR = lerp3(rest, hit, atk).Add(P(-0.14*up, -0.03*up, 0.34*up))
		r.ElR = P(0.03+0.06*atk, -0.22*b, 0.63+0.14*up)
		r.HandL = lerp3(P(0.2, 0.2*b, 0.6), P(0.3, 0.16*b, 0.72), 1-atk)
		r.ElL = P(0.04, 0.22*b, 0.63)
		r.WeaponD = v3(0.42+0.5*atk-0.5*up, -0.05, 0.9-0.75*atk+0.3*up).Norm()
	case flgPPike:
		D := lerp3(v3(0.42, 0.1, 0.9), v3(1, 0.06, 0.08), atk).Norm()
		r.HandR, r.ElR = P(0.02+0.14*atk, -0.13*b, 0.56), P(-0.08+0.06*atk, -0.2*b, 0.66)
		r.HandL = r.HandR.Add(D.Mul(0.3 * t))
		r.ElL = P(0.1+0.06*atk, 0.17*b, 0.64+0.06*(1-atk))
		r.WeaponD = D
	case flgPBow:
		r.HandL, r.ElL = P(0.38, 0.05, 0.79), P(0.21, 0.15*b, 0.75)
		d := 0.5 + 0.5*atk
		r.HandR = lerp3(P(0.3, -0.02, 0.77), P(0.03, -0.07, 0.81), d)
		r.ElR = lerp3(P(0.1, -0.2*b, 0.7), P(-0.13, -0.2*b, 0.8), d)
		r.WeaponD = v3(1, 0, 0)
	case flgPStaff:
		r.HandR, r.ElR = P(0.2+0.08*atk, -0.2*b, 0.68+0.14*atk), P(0.04, -0.22*b, 0.62+0.05*atk)
		r.HandL, r.ElL = P(0.08+0.22*atk, 0.2*b, 0.46+0.32*atk), P(0.0+0.08*atk, 0.22*b, 0.6+0.04*atk)
		r.WeaponD = v3(0.05+0.3*atk, 0, 1).Norm()
	case flgPTwo:
		r.HandR = P(0.12+0.14*atk-0.1*up, -0.1, 0.58+0.3*up)
		r.HandL = P(0.2+0.12*atk-0.08*up, 0.0, 0.72+0.3*up)
		r.ElR, r.ElL = P(-0.02, -0.21*b, 0.62+0.1*up), P(0.1, 0.19*b, 0.66+0.12*up)
		r.WeaponD = v3(0.42+0.55*atk-0.6*up, 0.42-0.3*atk, 0.82-0.75*atk+0.3*up).Norm()
	case flgPThrow:
		r.HandR = lerp3(P(-0.1, -0.22*b, 0.96), P(0.34, -0.14*b, 0.8), atk)
		r.ElR = lerp3(P(-0.04, -0.24*b, 0.78), P(0.14, -0.2*b, 0.76), atk)
		r.HandL, r.ElL = P(0.2, 0.17*b, 0.6), P(0.05, 0.21*b, 0.62)
		r.WeaponD = v3(-0.3+1.2*atk, 0, 0.95-0.6*atk).Norm()
	default:
		r.HandR, r.ElR = P(0.03-stp, -0.22*b, 0.43), P(-0.01, -0.21*b, 0.61)
		r.HandL, r.ElL = P(0.03+stp, 0.22*b, 0.43), P(-0.01, 0.21*b, 0.61)
		r.WeaponD = v3(0, 0, 1)
	}
	if o.Shield {
		r.ElL, r.HandL = P(0.06, 0.22*b, 0.62), P(0.2, 0.15*b, 0.68)
	}
	if o.Close && o.Pose == flgPTwo {
		r.WeaponD = v3(0.5+0.5*atk-0.55*up, 0.12, 0.86-0.8*atk+0.3*up).Norm()
		r.HandR = P(0.2+0.1*atk-0.08*up, -0.04, 0.6+0.26*up)
		r.HandL = r.HandR.Add(r.WeaponD.Mul(-0.09 * t)).Add(P(0, 0.03, 0))
		r.ElR, r.ElL = P(0.04, -0.21*b, 0.6+0.1*up), P(0.04, 0.2*b, 0.6+0.1*up)
	}
	r.TF = FrameAlong(r.Pelvis.Add(v3(0, 0, -0.06*t)), r.Neck, v3(1, 0, 0))
	r.TL = r.Neck.Sub(r.Pelvis).Len() + 0.06*t
	r.HC = r.Head.Add(v3(0.01*t, 0, (hk-1)*0.06*t))
	return r
}

func flgArch(w, h float64) [][2]float64 {
	return [][2]float64{{-w / 2, 0}, {-w / 2, h * 0.5}, {-w * 0.3, h}, {w * 0.3, h}, {w / 2, h * 0.5}, {w / 2, 0}}
}

func flgCheek(m *Mesh, r *flgRig, prof [][2]float64, col RGB) {
	t, k := r.H, r.HeadK
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		f := Frame{r.HC.Add(v3(0, d*0.064*t*k, 0)), v3(1, 0, 0), v3(0, d, 0), v3(0, 0, 1)}
		p := make([][2]float64, len(prof))
		for i, q := range prof {
			p[i] = [2]float64{q[0] * t * k, q[1] * t * k}
		}
		m.Extrude(f, p, 0, 0.008*t*k, 0.002*t, col, col.Scale(1.06))
	}
}

func flgNasal(m *Mesh, r *flgRig, z0, z1, w float64, col RGB) {
	t, k := r.H, r.HeadK
	x := r.HC.X + 0.068*t*k*r.FX
	m.SetMat(MatMetal)
	m.BevelBox(Frame{v3(x, r.HC.Y, r.HC.Z+(z0+z1)/2*t*k), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.006*t*k, w*t*k, (z1-z0)/2*t*k, 0.003*t, col, col)
}

func flgHelmTln(m *Mesh, r *flgRig, col, trim RGB, tall bool) {
	t, k := r.H, r.HeadK
	top := 0.14
	if tall {
		top = 0.17
	}
	flgHelmDome(m, r, 0.012, [][2]float64{{0, 1.06}, {0.035, 1.07}, {0.07, 0.86}, {0.1, 0.5}, {top, 0.1}}, 1, col)
	m.SetMat(MatMetal)
	f := FrameAlong(r.HC.Add(v3(-0.006*t*k, 0, 0.008*t*k)), r.HC.Add(v3(-0.006*t*k, 0, 1)), v3(1, 0, 0))
	m.LoftF(f, []float64{0, 0.014 * t * k}, [][][2]float64{rayHeadSec(0.072*t*k, 0.078*t*k, 0.082*t*k), rayHeadSec(0.072*t*k, 0.078*t*k, 0.082*t*k)}, trim, false)
	flgCheek(m, r, [][2]float64{{-0.03, 0.02}, {0.05, 0.02}, {0.056, -0.03}, {0.03, -0.085}, {0.005, -0.09}, {-0.02, -0.05}}, col.Scale(0.96))
	flgNasal(m, r, -0.03, 0.02, 0.008, col.Scale(1.05))
	m.LoftF(FrameAlong(r.HC.Add(v3(-0.012*t*k, 0, -0.07*t*k)), r.HC.Add(v3(-0.012*t*k, 0, 1)), v3(-1, 0, 0)), []float64{0, 0.08 * t * k}, [][][2]float64{flgArch(0.13*t*k, 0.082*t*k), flgArch(0.125*t*k, 0.074*t*k)}, col.Scale(0.92), false)
	for _, d := range []float64{-1, 1} {
		y := d * 0.07 * t * k
		a := r.HC.Add(v3(0.0, y, 0.035*t*k))
		if tall {
			tip := a.Add(v3(-0.07*t*k, d*0.05*t*k, 0.12*t*k))
			for j := 0; j < 3; j++ {
				q := float64(j) * 0.022 * t * k
				m.Face(trim.Scale(1-0.07*float64(j)), a.Add(v3(-q, 0, -q*0.2)), a.Add(v3(0.03*t*k-q, d*0.004*t, 0.02*t*k)), tip.Add(v3(-q*1.2, 0, -q*0.9)))
			}
		} else {
			tip := a.Add(v3(-0.065*t*k, d*0.012*t*k, 0.07*t*k))
			m.Face(trim, a.Add(v3(0.03*t*k, d*0.003*t, 0)), a.Add(v3(0.02*t*k, d*0.003*t, 0.03*t*k)), tip, a.Add(v3(-0.03*t*k, d*0.003*t, 0.004*t*k)))
		}
	}
}

func flgHelmHrs(m *Mesh, r *flgRig, col, trim, plume RGB) {
	t, k := r.H, r.HeadK
	flgHelmDome(m, r, 0.012, [][2]float64{{0, 1.06}, {0.04, 1.05}, {0.075, 0.8}, {0.098, 0.38}, {0.105, 0.1}}, 1, col)
	m.SetMat(MatMetal)
	f := FrameAlong(r.HC.Add(v3(-0.006*t*k, 0, 0.008*t*k)), r.HC.Add(v3(-0.006*t*k, 0, 1)), v3(1, 0, 0))
	m.LoftF(f, []float64{0, 0.016 * t * k}, [][][2]float64{rayHeadSec(0.072*t*k, 0.078*t*k, 0.082*t*k), rayHeadSec(0.072*t*k, 0.078*t*k, 0.082*t*k)}, trim, false)
	cf := Frame{r.HC.Add(v3(-0.006*t*k, 0, 0.02*t*k)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	m.Extrude(cf, [][2]float64{{0.07 * t * k, 0.02 * t * k}, {0.05 * t * k, 0.08 * t * k}, {0, 0.108 * t * k}, {-0.05 * t * k, 0.085 * t * k}, {-0.075 * t * k, 0.03 * t * k}, {-0.06 * t * k, 0.03 * t * k}, {-0.04 * t * k, 0.07 * t * k}, {0, 0.092 * t * k}, {0.04 * t * k, 0.066 * t * k}, {0.058 * t * k, 0.02 * t * k}}, -0.007*t*k, 0.007*t*k, 0.002*t, trim, trim.Scale(1.08))
	flgCheek(m, r, [][2]float64{{-0.025, 0.02}, {0.045, 0.02}, {0.05, -0.03}, {0.022, -0.075}, {-0.01, -0.06}}, col.Scale(0.96))
	flgNasal(m, r, -0.035, 0.022, 0.009, trim)
	if plume != (RGB{}) {
		p0 := r.HC.Add(v3(-0.02*t*k, 0, 0.125*t*k))
		path := Spline([]V3{p0, p0.Add(v3(-0.05*t, 0, 0.02*t)), p0.Add(v3(-0.1*t, 0, -0.05*t)), p0.Add(v3(-0.12*t, 0, -0.17*t))}, 3)
		m.SetMat(MatFur)
		m.SweepF(path, v3(0, 0, 1), func(i int, u float64) [][2]float64 {
			return secOctC(0.03*t*(1-0.5*u), 0.04*t*(1-0.3*u), 0.008*t)
		}, plume, true)
	}
}

func flgHelmElf(m *Mesh, r *flgRig, col, trim RGB, high bool) {
	t, k := r.H, r.HeadK
	flgHelmDome(m, r, 0.014, [][2]float64{{0, 1.05}, {0.04, 1.04}, {0.075, 0.8}, {0.1, 0.4}, {0.112, 0.12}}, 1, col)
	cf := Frame{r.HC.Add(v3(-0.006*t*k, 0, 0.02*t*k)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	m.SetMat(MatMetal)
	if high {
		m.Extrude(cf, [][2]float64{{0.066 * t * k, 0.01 * t * k}, {0.04 * t * k, 0.09 * t * k}, {-0.02 * t * k, 0.16 * t * k}, {-0.1 * t * k, 0.2 * t * k}, {-0.07 * t * k, 0.13 * t * k}, {-0.075 * t * k, 0.05 * t * k}, {-0.05 * t * k, 0.085 * t * k}, {0, 0.1 * t * k}, {0.04 * t * k, 0.07 * t * k}}, -0.006*t*k, 0.006*t*k, 0.002*t, trim, trim.Scale(1.1))
	} else {
		m.Extrude(cf, [][2]float64{{0.07 * t * k, 0.0}, {0.058 * t * k, 0.07 * t * k}, {0.01 * t * k, 0.115 * t * k}, {-0.08 * t * k, 0.135 * t * k}, {-0.15 * t * k, 0.1 * t * k}, {-0.085 * t * k, 0.085 * t * k}, {-0.02 * t * k, 0.092 * t * k}, {0.035 * t * k, 0.066 * t * k}}, -0.006*t*k, 0.006*t*k, 0.002*t, trim, trim.Scale(1.1))
	}
	flgCheek(m, r, [][2]float64{{-0.02, 0.02}, {0.04, 0.02}, {0.052, -0.02}, {0.04, -0.08}, {0.024, -0.095}, {0.01, -0.04}}, col.Scale(0.97))
	flgNasal(m, r, -0.02, 0.022, 0.006, trim)
	for _, d := range []float64{-1, 1} {
		a := r.HC.Add(v3(0.03*t*k, d*0.071*t*k, 0.03*t*k))
		m.Face(trim, a, a.Add(v3(-0.05*t*k, d*0.004*t, 0.03*t*k)), a.Add(v3(-0.09*t*k, -d*0.004*t, 0.012*t*k)), a.Add(v3(-0.05*t*k, d*0.004*t, -0.004*t*k)))
	}
}

func flgHelmDwarf(m *Mesh, r *flgRig, col, trim RGB, mask bool, crest int) {
	t, k := r.H, r.HeadK
	hc := r.HC
	f := FrameAlong(hc.Add(v3(-0.006*t*k, 0, 0.006*t*k)), hc.Add(v3(-0.006*t*k, 0, 1)), v3(1, 0, 0))
	m.SetMat(MatMetal)
	m.LoftF(f, []float64{0, 0.05 * t * k, 0.09 * t * k, 0.112 * t * k}, [][][2]float64{secOctC(0.15*t*k, 0.165*t*k, 0.04*t*k), secOctC(0.15*t*k, 0.165*t*k, 0.045*t*k), secOctC(0.11*t*k, 0.12*t*k, 0.035*t*k), secOctC(0.05*t*k, 0.055*t*k, 0.016*t*k)}, col, true)
	m.LoftF(f, []float64{-0.004 * t * k, 0.016 * t * k}, [][][2]float64{secOctC(0.16*t*k, 0.175*t*k, 0.042*t*k), secOctC(0.16*t*k, 0.175*t*k, 0.042*t*k)}, trim, false)
	flgCheek(m, r, [][2]float64{{-0.05, 0.02}, {0.05, 0.02}, {0.06, -0.035}, {0.045, -0.085}, {0.0, -0.09}, {-0.05, -0.05}}, col.Scale(0.95))
	if mask {
		mf := Frame{hc.Add(v3(0.066*t*k*r.FX, 0, 0)), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
		m.Extrude(mf, [][2]float64{{-0.06 * t * k, 0.02 * t * k}, {0.06 * t * k, 0.02 * t * k}, {0.062 * t * k, -0.05 * t * k}, {0.03 * t * k, -0.1 * t * k}, {-0.03 * t * k, -0.1 * t * k}, {-0.062 * t * k, -0.05 * t * k}}, 0, 0.012*t*k, 0.003*t, col.Scale(1.04), col.Scale(1.1))
		m.SetMat(MatFlat)
		for _, d := range []float64{-1, 1} {
			m.Face(hexc(0x141414), hc.Add(v3((0.066*r.FX+0.0135)*t*k, d*0.012*t*k, 0.008*t*k)), hc.Add(v3((0.066*r.FX+0.0135)*t*k, d*0.045*t*k, 0.012*t*k)), hc.Add(v3((0.066*r.FX+0.0135)*t*k, d*0.045*t*k, -0.006*t*k)), hc.Add(v3((0.066*r.FX+0.0135)*t*k, d*0.012*t*k, -0.008*t*k)))
		}
		m.SetMat(MatMetal)
		m.BevelBox(Frame{hc.Add(v3((0.066*r.FX+0.016)*t*k, 0, -0.03*t*k)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.006*t*k, 0.01*t*k, 0.05*t*k, 0.003*t, trim, trim)
	} else {
		flgNasal(m, r, -0.04, 0.024, 0.014, trim)
		m.BevelBox(Frame{hc.Add(v3(0.07*t*k*r.FX, 0, 0.024*t*k)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.008*t*k, 0.06*t*k, 0.008*t*k, 0.003*t, trim, trim)
	}
	switch crest {
	case 1:
		cf := Frame{hc.Add(v3(-0.006*t*k, 0, 0.02*t*k)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
		m.Extrude(cf, [][2]float64{{0.07 * t * k, 0.02 * t * k}, {0.05 * t * k, 0.09 * t * k}, {0.0, 0.12 * t * k}, {-0.06 * t * k, 0.09 * t * k}, {-0.08 * t * k, 0.02 * t * k}, {-0.06 * t * k, 0.02 * t * k}, {-0.04 * t * k, 0.075 * t * k}, {0, 0.095 * t * k}, {0.04 * t * k, 0.07 * t * k}}, -0.009*t*k, 0.009*t*k, 0.003*t, trim, trim.Scale(1.08))
	case 2:
		for _, d := range []float64{-1, 1} {
			a := hc.Add(v3(-0.01*t*k, d*0.07*t*k, 0.06*t*k))
			xpcSpike(m, a, a.Add(v3(-0.03*t*k, d*0.06*t*k, 0.1*t*k)), 0.02*t*k, trim)
		}
	}
}

func flgHelmTrn(m *Mesh, r *flgRig, col, trim RGB, crown bool) {
	t, k := r.H, r.HeadK
	flgHelmDome(m, r, 0.012, [][2]float64{{0, 1.06}, {0.045, 1.06}, {0.085, 0.84}, {0.115, 0.48}, {0.13, 0.14}}, 1, col)
	f := FrameAlong(r.HC.Add(v3(-0.006*t*k, 0, 0.008*t*k)), r.HC.Add(v3(-0.006*t*k, 0, 1)), v3(1, 0, 0))
	m.SetMat(MatMetal)
	m.LoftF(f, []float64{0, 0.016 * t * k}, [][][2]float64{rayHeadSec(0.072*t*k, 0.078*t*k, 0.082*t*k), rayHeadSec(0.072*t*k, 0.078*t*k, 0.082*t*k)}, trim, false)
	cf := Frame{r.HC.Add(v3(-0.006*t*k, 0, 0.02*t*k)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	m.Extrude(cf, [][2]float64{{0.068 * t * k, 0.01 * t * k}, {0.05 * t * k, 0.09 * t * k}, {0, 0.135 * t * k}, {-0.05 * t * k, 0.1 * t * k}, {-0.078 * t * k, 0.02 * t * k}, {-0.064 * t * k, 0.02 * t * k}, {-0.04 * t * k, 0.085 * t * k}, {0, 0.118 * t * k}, {0.04 * t * k, 0.078 * t * k}}, -0.005*t*k, 0.005*t*k, 0.002*t, trim, trim.Scale(1.08))
	flgCheek(m, r, [][2]float64{{-0.03, 0.02}, {0.045, 0.02}, {0.052, -0.03}, {0.03, -0.08}, {0.0, -0.085}, {-0.025, -0.05}}, col.Scale(0.96))
	flgNasal(m, r, -0.028, 0.02, 0.007, col.Scale(1.05))
	x := r.HC.X + 0.072*t*k*r.FX
	flgStarAt(m, Frame{v3(x, r.HC.Y, r.HC.Z+0.045*t*k), v3(0, -1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.016*t*k, trim.Scale(1.2))
	if crown {
		flgCrown(m, r, 0.03, 0.05, 7, trim)
	}
}

func flgCrown(m *Mesh, r *flgRig, z0, h float64, n int, col RGB) {
	t, k := r.H, r.HeadK
	c := r.HC.Add(v3(-0.006*t*k, 0, z0*t*k))
	m.SetMat(MatMetal)
	m.LatheAxis(c, v3(0, 0, 1), 0.02*t*k, [][2]float64{{0, 0.076 * t * k}, {1, 0.078 * t * k}}, 8, col, false)
	for i := 0; i < n; i++ {
		a := (float64(i) + 0.5) / float64(n) * 2 * math.Pi
		ca, sa := math.Cos(a), math.Sin(a)
		p := c.Add(v3(ca*0.077*t*k, sa*0.077*t*k, 0.018*t*k))
		hh := h
		if i%2 == 1 {
			hh *= 0.6
		}
		q := v3(-sa, ca, 0).Mul(0.014 * t * k)
		m.Face(col.Scale(1.1), p.Sub(q), p.Add(q), p.Add(v3(ca*0.006*t, sa*0.006*t, hh*t*k)))
	}
}

func flgTreeAt(m *Mesh, f Frame, s float64, col RGB) {
	q := func(x0, z0, x1, z1, w float64) {
		d := v3(x1-x0, 0, z1-z0).Norm()
		n := v3(-d.Z, 0, d.X).Mul(w * s / 2)
		m.Face(col, f.P(x0*s-n.X, 0, z0*s-n.Z), f.P(x1*s-n.X*0.5, 0, z1*s-n.Z*0.5), f.P(x1*s+n.X*0.5, 0, z1*s+n.Z*0.5), f.P(x0*s+n.X, 0, z0*s+n.Z))
	}
	defer m.SetMat(m.SetMat(MatFlat))
	q(0, -0.5, 0, 0.2, 0.09)
	m.Face(col, f.P(-0.12*s, 0, -0.5*s), f.P(0.12*s, 0, -0.5*s), f.P(0.03*s, 0, -0.42*s), f.P(-0.03*s, 0, -0.42*s))
	for _, d := range []float64{-1, 1} {
		q(0, -0.2, d*0.2, 0.0, 0.05)
		q(0, -0.05, d*0.26, 0.2, 0.05)
		q(0, 0.1, d*0.14, 0.34, 0.045)
		q(d*0.2, 0.0, d*0.3, 0.12, 0.035)
	}
	q(0, 0.2, 0, 0.4, 0.05)
	for _, p := range [][2]float64{{0, 0.5}, {-0.22, 0.42}, {0.22, 0.42}} {
		flgStarAt(m, f.At(p[0]*s, 0.0005, p[1]*s), 0.035*s, col)
	}
}

func flgStarAt(m *Mesh, f Frame, s float64, col RGB) {
	defer m.SetMat(m.SetMat(MatFlat))
	m.Face(col, f.P(0, 0, s), f.P(s*0.22, 0, 0), f.P(0, 0, -s), f.P(-s*0.22, 0, 0))
	m.Face(col, f.P(s, 0, 0), f.P(0, 0, s*0.22), f.P(-s, 0, 0), f.P(0, 0, -s*0.22))
	d := s * 0.5
	m.Face(col.Scale(0.92), f.P(d, 0, d), f.P(s*0.14, 0, -s*0.14), f.P(-d, 0, -d), f.P(-s*0.14, 0, s*0.14))
	m.Face(col.Scale(0.92), f.P(-d, 0, d), f.P(s*0.14, 0, s*0.14), f.P(d, 0, -d), f.P(-s*0.14, 0, -s*0.14))
}

func flgSunAt(m *Mesh, f Frame, s float64, col RGB) {
	defer m.SetMat(m.SetMat(MatFlat))
	var ring []V3
	for i := 0; i < 8; i++ {
		a := float64(i) / 8 * 2 * math.Pi
		ca, sa := math.Cos(a), math.Sin(a)
		ring = append(ring, f.P(ca*s*0.42, 0, sa*s*0.42))
		a2 := a + math.Pi/8
		m.Face(col, f.P(math.Cos(a2-0.2)*s*0.5, 0, math.Sin(a2-0.2)*s*0.5), f.P(math.Cos(a2)*s, 0, math.Sin(a2)*s), f.P(math.Cos(a2+0.2)*s*0.5, 0, math.Sin(a2+0.2)*s*0.5))
	}
	m.Face(col, ring...)
}

func flgHorseAt(m *Mesh, f Frame, s float64, col RGB) {
	defer m.SetMat(m.SetMat(MatFlat))
	P := func(x, z float64) V3 {
		return f.P(x*s, 0, z*s)
	}
	m.Face(col, P(-0.45, 0.05), P(-0.1, 0.16), P(0.25, 0.12), P(0.3, -0.08), P(-0.05, -0.14), P(-0.42, -0.08))
	m.Face(col, P(0.2, 0.1), P(0.38, 0.42), P(0.62, 0.36), P(0.6, 0.26), P(0.46, 0.28), P(0.36, 0.02))
	m.Face(col, P(0.26, -0.06), P(0.5, -0.2), P(0.56, -0.42), P(0.48, -0.42), P(0.42, -0.24), P(0.2, -0.14))
	m.Face(col, P(-0.38, -0.06), P(-0.56, -0.24), P(-0.7, -0.4), P(-0.62, -0.42), P(-0.46, -0.28), P(-0.26, -0.12))
	m.Face(col, P(-0.44, 0.06), P(-0.72, 0.16), P(-0.8, 0.0), P(-0.66, 0.08))
}

func flgLeafAt(m *Mesh, f Frame, s float64, col, vein RGB) {
	defer m.SetMat(m.SetMat(MatFlat))
	m.Face(col, f.P(0, 0, -s), f.P(s*0.42, 0, -s*0.25), f.P(s*0.34, 0, s*0.4), f.P(0, 0, s), f.P(-s*0.34, 0, s*0.4), f.P(-s*0.42, 0, -s*0.25))
	m.Face(vein, f.P(-s*0.035, 0.0005, -s*0.9), f.P(s*0.035, 0.0005, -s*0.9), f.P(0, 0.0005, s*0.9))
}

func flgRuneAt(m *Mesh, f Frame, s float64, col RGB) {
	defer m.SetMat(m.SetMat(MatFlat))
	P := func(x, z float64) V3 {
		return f.P(x*s, 0, z*s)
	}
	m.Face(col, P(-0.5, -0.6), P(0.5, -0.6), P(0.36, -0.42), P(-0.36, -0.42))
	m.Face(col, P(-0.2, -0.42), P(0.2, -0.42), P(0.34, -0.14), P(-0.34, -0.14))
	m.Face(col, P(-0.06, -0.14), P(0.06, -0.14), P(0.06, 0.3), P(-0.06, 0.3))
	m.Face(col, P(-0.3, 0.3), P(0.3, 0.3), P(0.3, 0.52), P(-0.3, 0.52))
	for i := -1; i <= 1; i++ {
		x := float64(i) * 0.3
		m.Face(col, P(x-0.1, 0.66), P(x+0.1, 0.66), P(x, 0.92))
	}
	m.Face(col, P(-0.42, 0.6), P(0.42, 0.6), P(0.42, 0.68), P(-0.42, 0.68))
}

func flgSwanAt(m *Mesh, f Frame, s float64, col RGB) {
	defer m.SetMat(m.SetMat(MatFlat))
	P := func(x, z float64) V3 {
		return f.P(x*s, 0, z*s)
	}
	m.Face(col, P(-0.6, -0.1), P(-0.3, -0.4), P(0.4, -0.4), P(0.6, -0.1), P(0.2, 0.0), P(-0.3, 0.1))
	m.Face(col, P(0.36, -0.1), P(0.56, -0.1), P(0.5, 0.5), P(0.66, 0.62), P(0.5, 0.74), P(0.36, 0.6))
	m.Face(col, P(-0.56, -0.04), P(-0.2, 0.08), P(-0.34, 0.5), P(-0.7, 0.34))
}

func flgBladeSec(w, th float64) [][2]float64 {
	return [][2]float64{{0, -th / 2}, {w / 2, 0}, {0, th / 2}, {-w / 2, 0}}
}

func flgSword(m *Mesh, h, dir V3, L, w float64, kind int, blade, guard, grip RGB) {
	dir = dir.Norm()
	side := dir.Cross(v3(0, 1, 0))
	if side.Len() < 0.2 {
		side = dir.Cross(v3(1, 0, 0))
	}
	up := side.Norm()
	f := FrameAlong(h, h.Add(dir), up)
	gl := 0.1
	if kind == 1 {
		gl = 0.16
	}
	if kind == 3 {
		gl = 0.2
	}
	m.SetMat(MatCloth)
	m.LatheAxis(f.P(-gl*0.55, 0, 0), dir, gl, [][2]float64{{0, 0.014}, {0.5, 0.016}, {1, 0.014}}, 6, grip, true)
	m.SetMat(MatMetal)
	m.LatheAxis(f.P(-gl*0.55-0.024, 0, 0), dir, 0.026, [][2]float64{{0, 0.008}, {0.5, 0.02}, {1, 0.012}}, 6, guard, true)
	b0 := gl * 0.45
	switch kind {
	case 1:
		var path []V3
		for i := 0; i <= 6; i++ {
			u := float64(i) / 6
			path = append(path, f.P(b0+u*L, 0, 0).Add(f.Y.Mul(-0.09*L*u*u)))
		}
		m.SweepF(path, f.Z, func(i int, u float64) [][2]float64 {
			return flgBladeSec(w*(1-0.1*u)*ternF(i == 6, 0.08, 1), 0.012)
		}, blade, true)
		m.BevelBox(f.At(b0-0.004, 0, 0), 0.01, w*0.62, 0.012, 0.004, guard, guard)
	default:
		gw := w * 2.4
		if kind == 2 {
			gw = w * 1.5
		}
		m.BevelBox(f.At(b0-0.004, 0, 0), 0.01, gw, 0.014, 0.004, guard, guard.Scale(1.1))
		m.LoftF(f, []float64{b0, b0 + L*0.1, b0 + L*0.82, b0 + L}, [][][2]float64{flgBladeSec(w*0.9, 0.014), flgBladeSec(w, 0.014), flgBladeSec(w*0.82, 0.012), flgBladeSec(w*0.04, 0.003)}, blade, true)
		m.Groove(f.P(b0+L*0.06, 0, 0.0072), f.P(b0+L*0.6, 0, 0.0066), f.Z, w*0.2, blade.Scale(0.72))
		m.Groove(f.P(b0+L*0.06, 0, -0.0072), f.P(b0+L*0.6, 0, -0.0066), f.Z.Mul(-1), w*0.2, blade.Scale(0.72))
	}
}

func flgAxe(m *Mesh, h, dir V3, L, back, sz float64, head int, metal, haft, trim RGB) {
	dir = dir.Norm()
	ed := v3(1, 0, 0)
	if math.Abs(dir.X) > 0.85 {
		ed = v3(0, 0, -1)
	}
	f := FrameAlong(h.Sub(dir.Mul(back)), h.Add(dir), ed)
	m.SetMat(MatPlank)
	m.LoftF(f, []float64{0, L + back}, [][][2]float64{secOctC(0.026, 0.03, 0.008), secOctC(0.024, 0.028, 0.008)}, haft, true)
	m.SetMat(MatMetal)
	m.LatheAxis(f.P(-0.012, 0, 0), dir, 0.03, [][2]float64{{0, 0.012}, {0.6, 0.02}, {1, 0.018}}, 6, trim, true)
	x := L + back - 0.02
	ef := Frame{f.P(x, 0, 0), f.X, f.Y, f.Z}
	s := sz
	switch head {
	case 0, 4:
		m.Extrude(ef, [][2]float64{{-0.05 * s, 0.014}, {0.02 * s, 0.014}, {0.035 * s, 0.06 * s}, {0.07 * s, 0.14 * s}, {0.0, 0.16 * s}, {-0.1 * s, 0.15 * s}, {-0.07 * s, 0.07 * s}}, -0.012, 0.012, 0.005, metal, metal.Scale(1.12))
		m.Extrude(ef, [][2]float64{{-0.035 * s, -0.014}, {0.02 * s, -0.014}, {0.012 * s, -0.045 * s}, {-0.02 * s, -0.045 * s}}, -0.012, 0.012, 0.004, metal.Scale(0.9), metal)
	case 1:
		for _, d := range []float64{-1, 1} {
			g := Frame{ef.O, ef.X, ef.Y.Mul(d), ef.Z.Mul(d)}
			m.Extrude(g, [][2]float64{{-0.045 * s, 0.014}, {0.03 * s, 0.014}, {0.05 * s, 0.07 * s}, {0.085 * s, 0.15 * s}, {0.0, 0.17 * s}, {-0.1 * s, 0.15 * s}, {-0.065 * s, 0.07 * s}}, -0.012, 0.012, 0.005, metal, metal.Scale(1.12))
		}
		xpcSpike(m, f.P(x+0.02*s, 0, 0), f.P(x+0.1*s, 0, 0), 0.016, trim)
	case 2:
		m.BevelBox(ef, 0.05*s, 0.042*s, 0.1*s, 0.012, metal, metal.Scale(1.1))
		m.BevelBox(ef.At(0, 0, 0.1*s), 0.058*s, 0.05*s, 0.016*s, 0.006, trim, trim)
		m.BevelBox(ef.At(0, 0, -0.1*s), 0.058*s, 0.05*s, 0.016*s, 0.006, trim, trim)
	case 3:
		for _, d := range []float64{-1, 1} {
			xpcSpike(m, ef.P(0, 0, d*0.01), ef.P(-0.03*s, 0, d*0.17*s), 0.022, metal)
		}
		m.BevelBox(ef, 0.03*s, 0.024, 0.03*s, 0.008, metal.Scale(0.9), metal)
	}
	if head != 4 && head != 3 {
		m.LatheAxis(f.P(x-0.07*s, 0, 0), dir, 0.02, [][2]float64{{0, 0.02}, {1, 0.02}}, 6, trim, false)
	}
}

func flgSpear(m *Mesh, a, b V3, head int, hl float64, shaft, metal, trim RGB) {
	d := b.Sub(a).Norm()
	L := b.Sub(a).Len()
	f := FrameAlong(a, b, v3(0, 1, 0))
	m.SetMat(MatPlank)
	m.LoftF(f, []float64{0, L - hl}, [][][2]float64{secOctC(0.022, 0.022, 0.007), secOctC(0.02, 0.02, 0.006)}, shaft, true)
	m.SetMat(MatMetal)
	xpcSpike(m, a, a.Sub(d.Mul(0.06)), 0.014, metal)
	m.LatheAxis(f.P(L-hl-0.03, 0, 0), d, 0.04, [][2]float64{{0, 0.014}, {0.5, 0.018}, {1, 0.012}}, 6, trim, true)
	w := 0.085
	if head == 2 {
		w = 0.06
	}
	m.LoftF(f, []float64{L - hl, L - hl*0.72, L - hl*0.3, L}, [][][2]float64{flgBladeSec(0.02, 0.014), flgBladeSec(w, 0.016), flgBladeSec(w*0.7, 0.012), flgBladeSec(0.004, 0.003)}, metal, true)
	if head == 1 {
		for _, s := range []float64{-1, 1} {
			m.Face(metal.Scale(1.1), f.P(L-hl-0.01, s*0.012, 0), f.P(L-hl+0.012, s*0.07, 0), f.P(L-hl+0.05, s*0.016, 0))
		}
	}
}

func flgBow(m *Mesh, g, up, fw V3, L float64, recurve bool, col, trim RGB, pull V3, arrow bool) {
	up, fw = up.Norm(), fw.Norm()
	tips := [2]V3{}
	m.SetMat(MatPlank)
	for i, s := range []float64{-1, 1} {
		var pts []V3
		for j := 0; j <= 4; j++ {
			u := float64(j) / 4
			x := -0.1 * L * u * u
			if recurve {
				x = -0.16*L*u*u + 0.07*L*u*u*u*u*1.6
			}
			pts = append(pts, g.Add(up.Mul(s*L/2*u)).Add(fw.Mul(x+0.03*L)))
		}
		path := Spline(pts, 2)
		m.SweepF(path, fw, func(k int, u float64) [][2]float64 {
			return secOctC(0.02*(1-0.55*u), 0.028*(1-0.6*u), 0.006)
		}, col, true)
		tips[i] = pts[4]
	}
	m.SetMat(MatCloth)
	m.LatheAxis(g.Add(up.Mul(-0.04)).Add(fw.Mul(0.03*L)), up, 0.08, [][2]float64{{0, 0.018}, {1, 0.018}}, 6, trim, true)
	m.SetMat(MatFlat)
	ith := hexc(0xe8dcc0)
	m.Tube(tips[0], pull, 0.003, 3, ith)
	m.Tube(pull, tips[1], 0.003, 3, ith)
	if arrow {
		flgArrow(m, pull, pull.Add(fw.Mul(g.Sub(pull).Dot(fw)+0.16)), hexc(0xcab890))
	}
}

func flgArrow(m *Mesh, a, b V3, fletch RGB) {
	d := b.Sub(a).Norm()
	m.SetMat(MatPlank)
	m.Tube(a, b, 0.005, 4, hexc(0x8a6a44))
	m.SetMat(MatMetal)
	xpcSpike(m, b, b.Add(d.Mul(0.04)), 0.01, flgIron)
	m.SetMat(MatCloth)
	for _, n := range []V3{{0, 0, 1}, {0, 1, 0}} {
		q := n.Sub(d.Mul(n.Dot(d))).Norm().Mul(0.016)
		m.Face(fletch, a.Add(d.Mul(0.01)).Sub(q), a.Add(d.Mul(0.07)), a.Add(d.Mul(0.01)).Add(q))
	}
}

func flgQuiver(m *Mesh, r *flgRig, col, trim, fletch RGB) {
	t := r.H
	a := r.Back(0.42, 0.07, 0.03, 1.1, 0.01)
	b := r.Back(0.98, -0.1, 0.06, 1.1, 0.01).Add(v3(-0.02*t, 0, 0.05*t))
	d := b.Sub(a).Norm()
	m.SetMat(MatPaint)
	m.LatheAxis(a, d, b.Sub(a).Len(), [][2]float64{{0, 0.03 * t}, {0.1, 0.038 * t}, {0.9, 0.042 * t}, {1, 0.044 * t}}, 6, col, true)
	m.SetMat(MatMetal)
	m.LatheAxis(a.Add(d.Mul(b.Sub(a).Len()*0.86)), d, 0.03*t, [][2]float64{{0, 0.046 * t}, {1, 0.047 * t}}, 6, trim, false)
	for i := 0; i < 4; i++ {
		ang := float64(i) * 1.7
		o := v3(math.Cos(ang)*0.016*t, math.Sin(ang)*0.016*t, 0)
		p := b.Add(o)
		q := p.Add(d.Mul(0.075 * t))
		m.SetMat(MatPlank)
		m.Tube(p, q, 0.004*t, 3, hexc(0x8a6a44))
		m.SetMat(MatCloth)
		m.Face(fletch, p.Add(d.Mul(0.025*t)).Add(v3(0, 0.014*t, 0)), q, p.Add(d.Mul(0.025*t)).Add(v3(0, -0.014*t, 0)))
	}
	m.SetMat(MatPaint)
	m.Face(col.Scale(0.8), r.Front(0.92, -0.1, 0.004, 1.1, 0.012), r.Front(0.92, -0.065, 0.004, 1.1, 0.012), r.Front(0.4, 0.1, 0.004, 1.1, 0.012), r.Front(0.4, 0.065, 0.004, 1.1, 0.012))
}

func flgStaff(m *Mesh, h, dir V3, back, L, w float64, col RGB) V3 {
	dir = dir.Norm()
	a := h.Sub(dir.Mul(back))
	f := FrameAlong(a, h.Add(dir), v3(0, 1, 0))
	m.SetMat(MatBark)
	m.LoftF(f, []float64{0, (back + L) * 0.5, back + L}, [][][2]float64{secOctC(w*0.8, w*0.8, w*0.25), secOctC(w, w*0.95, w*0.25), secOctC(w*1.1, w, w*0.25)}, col, true)
	return h.Add(dir.Mul(L))
}

func flgShieldFrame(r *flgRig) Frame {
	t := r.H
	n := v3(0.62, 0.78, 0).Norm()
	up := v3(0, 0, 1)
	o := lerp3(r.ElL, r.HandL, 0.6).Add(n.Mul(0.045 * t))
	return Frame{o, n.Cross(up), n, up}
}

func flgShield(m *Mesh, f Frame, outline [][2]float64, th float64, face, rim RGB, mat Mat) Frame {
	m.SetMat(MatMetal)
	m.Extrude(f, outline, 0, th*0.7, th*0.2, rim, rim)
	m.SetMat(mat)
	m.Extrude(f, polyInset(outline, th*1.1), th*0.5, th*1.25, th*0.25, face, face)
	m.SetMat(MatPaint)
	m.BevelBox(f.At(0, -0.012, 0), 0.05, 0.01, 0.012, 0.003, flgLeathD, flgLeathD)
	return f.At(0, th*1.26, 0)
}

func flgOutline(kind int, w, h float64) [][2]float64 {
	switch kind {
	case 1, 5:
		var o [][2]float64
		for i := 0; i < 12; i++ {
			a := float64(i) / 12 * 2 * math.Pi
			o = append(o, [2]float64{math.Cos(a) * w / 2, math.Sin(a) * w / 2})
		}
		return o
	case 2:
		return [][2]float64{{0, -h / 2}, {w * 0.36, -h * 0.28}, {w / 2, 0.02 * h}, {w * 0.36, h * 0.34}, {0, h / 2}, {-w * 0.36, h * 0.34}, {-w / 2, 0.02 * h}, {-w * 0.36, -h * 0.28}}
	case 3:
		c := w * 0.24
		return [][2]float64{{-w/2 + c, -h / 2}, {w/2 - c, -h / 2}, {w / 2, -h/2 + c}, {w / 2, h/2 - c}, {w/2 - c, h / 2}, {-w/2 + c, h / 2}, {-w / 2, h/2 - c}, {-w / 2, -h/2 + c}}
	case 4:
		return [][2]float64{{0, -h / 2}, {w * 0.4, -h * 0.12}, {w / 2, h * 0.3}, {w * 0.44, h / 2}, {-w * 0.44, h / 2}, {-w / 2, h * 0.3}, {-w * 0.4, -h * 0.12}}
	}
	return [][2]float64{{0, -h / 2}, {w * 0.34, -h * 0.2}, {w / 2, h * 0.16}, {w * 0.42, h * 0.4}, {w * 0.2, h / 2}, {-w * 0.2, h / 2}, {-w * 0.42, h * 0.4}, {-w / 2, h * 0.16}, {-w * 0.34, -h * 0.2}}
}

func flgBoss(m *Mesh, f Frame, r float64, col RGB) {
	m.SetMat(MatMetal)
	m.LatheAxis(f.O, f.Y, r*0.6, [][2]float64{{0, r}, {0.5, r * 0.8}, {1, r * 0.2}}, 8, col, true)
}

func flgBanner(m *Mesh, a V3, h, w, l, sway float64, pole, cloth, trim RGB) Frame {
	top := a.Add(v3(0, 0, h))
	m.SetMat(MatPlank)
	m.LoftF(FrameAlong(a, top, v3(1, 0, 0)), []float64{0, h}, [][][2]float64{secOctC(0.022, 0.022, 0.007), secOctC(0.018, 0.018, 0.006)}, pole, true)
	m.SetMat(MatMetal)
	xpcSpike(m, top, top.Add(v3(0, 0, 0.08)), 0.018, trim)
	m.Tube(top.Add(v3(0, 0, -0.03)), top.Add(v3(-w, 0, -0.03)), 0.008, 5, pole)
	m.SetMat(MatCloth)
	P := func(x, z float64) V3 {
		return top.Add(v3(-x, sway*z*z*0.5, -0.03-z))
	}
	m.Face(cloth, P(0.01, 0), P(w, 0), P(w, l*0.5), P(0.01, l*0.5))
	m.Face(cloth.Scale(0.94), P(0.01, l*0.5), P(w, l*0.5), P(w, l), P(w/2, l*0.84), P(0.01, l))
	m.Face(trim, P(0.01, 0.0), P(w, 0.0), P(w, 0.025), P(0.01, 0.025))
	return Frame{top.Add(v3(-w/2, 0.002, -0.03-l*0.42)), v3(-1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
}

func flgBeam(m *Mesh, a, b V3, w float64, col RGB) {
	m.SetMat(MatPlank)
	l := b.Sub(a).Len()
	f := FrameAlong(a, b, v3(0, 0, 1).Add(v3(0.01, 0.02, 0)))
	m.LoftF(f, []float64{0, l}, [][][2]float64{secOctC(w, w, w*0.2), secOctC(w, w, w*0.2)}, col, true)
	if l < w*3 {
		return
	}
	m.SetMat(MatFlat)
	for _, d := range []V3{f.Y, f.Y.Mul(-1), f.Z} {
		m.Groove(f.P(l*0.06, 0, 0).Add(d.Mul(w*0.5)), f.P(l*0.94, 0, 0).Add(d.Mul(w*0.5)), d, w*0.07, col.Scale(0.68))
	}
	if w >= 0.06 {
		m.SetMat(MatMetal)
		for _, x := range []float64{l * 0.04, l * 0.96} {
			m.LoftF(f.At(x-w*0.12, 0, 0), []float64{0, w * 0.24}, [][][2]float64{secOctC(w*1.08, w*1.08, w*0.22), secOctC(w*1.08, w*1.08, w*0.22)}, hexc(0x4a4e52), false)
		}
	}
	m.SetMat(MatPlank)
}

func fwaFan(m *Mesh, col RGB, c V3, pts []V3) {
	for i := range pts {
		m.Face(col, c, pts[i], pts[(i+1)%len(pts)])
	}
}

func fwaEmblem(m *Mesh, col RGB, c, X, Z V3, s float64, shape [][2]float64) {
	pts := make([]V3, len(shape))
	for i, q := range shape {
		pts[i] = c.Add(X.Mul(q[0] * s)).Add(Z.Mul(q[1] * s))
	}
	fwaFan(m, col, c, pts)
}

var (
	fwaLionMane = [][2]float64{{-.55, .55}, {-.3, .8}, {-.05, .62}, {.15, .82}, {.32, .55}, {.42, .3}, {.5, -.05}, {.36, -.3}, {.46, -.6}, {.1, -.5}, {-.15, -.8}, {-.3, -.45}, {-.62, -.55}, {-.5, -.2}, {-.8, 0}, {-.52, .25}, {-.8, .42}}
	fwaLionFace = [][2]float64{{.0, .35}, {.42, .32}, {.72, .1}, {.74, -.06}, {.56, -.12}, {.62, -.32}, {.38, -.38}, {.1, -.22}}
	fwaHordeSym = [][2]float64{{0, -.95}, {.22, -.45}, {.55, -.35}, {.38, -.05}, {.62, .3}, {.52, .78}, {.28, .36}, {.12, .45}, {0, .98}, {-.12, .45}, {-.28, .36}, {-.52, .78}, {-.62, .3}, {-.38, -.05}, {-.55, -.35}, {-.22, -.45}}
)

func fwaLion(m *Mesh, P fwaBP, c, X, Z, n V3, s float64) {
	fwaEmblem(m, P.trim, c, X, Z, s, fwaLionMane)
	q := c.Add(n.Mul(.0012))
	fwaEmblem(m, P.trim.Scale(1.15), q.Add(X.Mul(s*.05)), X, Z, s, fwaLionFace)
	q = q.Add(n.Mul(.0008))
	m.Face(P.dark, q.Add(X.Mul(s*.42)).Add(Z.Mul(s*.14)), q.Add(X.Mul(s*.52)).Add(Z.Mul(s*.14)), q.Add(X.Mul(s*.47)).Add(Z.Mul(s*.06)))
	m.Face(P.red, q.Add(X.Mul(s*.6)).Add(Z.Mul(-s*.12)), q.Add(X.Mul(s*.78)).Add(Z.Mul(-s*.16)), q.Add(X.Mul(s*.6)).Add(Z.Mul(-s*.24)))
}

func fwaCourses(m *Mesh, P fwaBP, cx, cy, w, d, z0, z1 float64, skip int) {
	old := m.SetMat(MatFlat)
	col := P.stoneD.Scale(.82)
	const ch, stp, y = .044, .09, .0022
	skip |= 0b1100
	for dir := 0; dir < 4; dir++ {
		if skip&(1<<dir) != 0 {
			continue
		}
		f, l := fwaFaceF(cx, cy, w, d, 0, dir)
		row := 0
		for z := z0 + ch; z < z1-.008; z += ch {
			m.Face(col, f.P(-l/2, y, z-.0018), f.P(l/2, y, z-.0018), f.P(l/2, y, z+.0018), f.P(-l/2, y, z+.0018))
			off := ternF(row%2 == 0, stp*.5, 0)
			for u := -l/2 + off + stp*.5; u < l/2-.02; u += stp {
				m.Face(col, f.P(u-.0016, y, z-ch+.002), f.P(u+.0016, y, z-ch+.002), f.P(u+.0016, y, z-.002), f.P(u-.0016, y, z-.002))
			}
			row++
		}
	}
	m.SetMat(old)
}

func fwaRingCourses(m *Mesh, P fwaBP, x, y, z0, z1, r float64, n int) {
	old := m.SetMat(MatFlat)
	for z := z0 + .05; z < z1-.01; z += .05 {
		m.Lathe(x, y, z, .004, [][2]float64{{0, r * 1.012}, {1, r * 1.012}}, n, P.stoneD.Scale(.82), false)
	}
	m.SetMat(old)
}

func fwaButtress(m *Mesh, P fwaBP, f Frame, u, h, d, t float64) {
	old := m.SetMat(MatCut)
	g := Frame{f.P(u, 0, 0), f.Y, f.X, f.Z}
	m.Extrude(g, [][2]float64{{-.006, 0}, {d, 0}, {d, h * .42}, {d * .6, h * .6}, {d * .6, h * .84}, {-.006, h}}, -t, t, .003, P.stoneL, P.stoneL.Scale(1.05))
	if P.age >= 3 {
		m.SetMat(MatMetal)
		m.Face(P.trim, g.P(d+.001, -t, h*.42), g.P(d+.001, t, h*.42), g.P(d*.6+.001, t, h*.6), g.P(d*.6+.001, -t, h*.6))
	}
	m.SetMat(old)
}

func fwaAngleButtresses(m *Mesh, P fwaBP, cx, cy, w, d, z0, h float64) {
	for dir := 0; dir < 2; dir++ {
		f, l := fwaFaceF(cx, cy, w, d, z0, dir)
		for _, s := range []float64{-1, 1} {
			fwaButtress(m, P, f, s*(l/2-.016), h, .045, .014)
		}
	}
}

func fwaFinial(m *Mesh, P fwaBP, p V3, h float64) {
	old := m.SetMat(MatMetal)
	m.Lathe(p.X, p.Y, p.Z, h, [][2]float64{{0, h * .14}, {.18, h * .1}, {.3, h * .2}, {.45, h * .12}, {.55, h * .06}, {1, 0}}, 6, P.trim, false)
	m.SetMat(old)
}

func fwaDormer(m *Mesh, P fwaBP, W func(u, v, z float64) V3, uc, s, vf, zf, dw, dh, slope float64) {
	old := m.SetMat(MatPlaster)
	depth := dh/slope + .02
	vb := s * (vf - depth)
	vF := s * vf
	pts := func(u, v, z float64) V3 {
		return W(u, v, z)
	}
	z0, z1 := zf-.012, zf+dh
	for _, e := range []float64{-1, 1} {
		m.Face(P.plaster, pts(uc+e*dw/2, vF, z0), pts(uc+e*dw/2, vb, z0), pts(uc+e*dw/2, vb, z1), pts(uc+e*dw/2, vF, z1))
	}
	m.Face(P.plaster, pts(uc-dw/2, vF, z0), pts(uc+dw/2, vF, z0), pts(uc+dw/2, vF, z1), pts(uc-dw/2, vF, z1))
	m.SetMat(MatFlat)
	o := s * .002
	m.Face(P.dark, pts(uc-dw*.32, vF+o, zf+dh*.12), pts(uc+dw*.32, vF+o, zf+dh*.12), pts(uc+dw*.32, vF+o, zf+dh*.8), pts(uc-dw*.32, vF+o, zf+dh*.8))
	m.Glow(P.glow, pts(uc-dw*.24, vF+o*2, zf+dh*.2), pts(uc+dw*.24, vF+o*2, zf+dh*.2), pts(uc+dw*.24, vF+o*2, zf+dh*.72), pts(uc-dw*.24, vF+o*2, zf+dh*.72))
	m.SetMat(MatPlank)
	m.Face(P.timber, pts(uc-.003, vF+o*3, zf+dh*.12), pts(uc+.003, vF+o*3, zf+dh*.12), pts(uc+.003, vF+o*3, zf+dh*.8), pts(uc-.003, vF+o*3, zf+dh*.8))
	m.Face(P.timber, pts(uc-dw*.32, vF+o*3, zf+dh*.46), pts(uc+dw*.32, vF+o*3, zf+dh*.46), pts(uc+dw*.32, vF+o*3, zf+dh*.5), pts(uc-dw*.32, vF+o*3, zf+dh*.5))
	m.SetMat(MatSlate)
	rh := dw * .45
	ov := .012
	for _, e := range []float64{-1, 1} {
		a := pts(uc+e*(dw/2+ov), vF+s*ov, z1-.006)
		b := pts(uc+e*(dw/2+ov), vb, z1-.006)
		c := pts(uc, vb, z1+rh)
		dd := pts(uc, vF+s*ov, z1+rh)
		m.Face(P.roof.Scale(.95), a, b, c, dd)
	}
	m.SetMat(MatPlaster)
	m.Face(P.plaster, pts(uc-dw/2, vF, z1), pts(uc+dw/2, vF, z1), pts(uc, vF, z1+rh-.004))
	m.SetMat(MatPlank)
	for _, e := range []float64{-1, 1} {
		fwaBeam(m, pts(uc+e*(dw/2+ov), vF+s*(ov+.002), z1-.006), pts(uc, vF+s*(ov+.002), z1+rh+.004), .005, P.timber)
	}
	if P.age >= 3 {
		fwaFinial(m, P, pts(uc, vF+s*ov, z1+rh), .04)
	}
	m.SetMat(old)
}

func fwaLamp(m *Mesh, P fwaBP, x, y, z, h float64) {
	old := m.SetMat(MatMetal)
	fwaBeam(m, v3(x, y, z), v3(x, y, z+h), .005, P.dark)
	fwaBeam(m, v3(x, y, z+h), v3(x+.03, y, z+h), .003, P.dark)
	m.Lathe(x+.03, y, z+h-.04, .04, [][2]float64{{0, .008}, {.2, .014}, {.8, .014}, {1, .004}}, 4, P.dark, true)
	m.SetMat(MatFlat)
	m.GlowDot(P.glow, v3(x+.03, y, z+h-.02), .012)
	m.SetMat(old)
}

func fwaHedge(m *Mesh, a, b V3, h float64) {
	old := m.SetMat(MatLeaf)
	d := b.Sub(a)
	f := FrameAlong(a, b, v3(0, 0, 1))
	m.BevelBox(f.At(d.Len()/2, 0, h/2), d.Len()/2, .022, h/2, .01, hexc(0x3f6a32), hexc(0x52803e))
	m.SetMat(old)
}

func fwaStitch(m *Mesh, a, b, nrm V3, n int, col RGB) {
	old := m.SetMat(MatFlat)
	m.Groove(a, b, nrm, .0035, col)
	d := b.Sub(a)
	s := nrm.Norm().Cross(d.Norm()).Mul(.007)
	for i := 0; i < n; i++ {
		p := a.Add(d.Mul((float64(i) + .5) / float64(n)))
		m.Groove(p.Sub(s).Sub(d.Mul(.15/float64(n))), p.Add(s).Add(d.Mul(.15/float64(n))), nrm, .0025, col)
	}
	m.SetMat(old)
}

func fwaLogCorners(m *Mesh, P fwaBP, cx, cy, w, d, z0, exu float64) {
	old := m.SetMat(MatFlat)
	const lh = .038
	nrow := int(exu / lh)
	for dir := 0; dir < 4; dir++ {
		f, l := fwaFaceF(cx, cy, w, d, 0, dir)
		for i := 1; i < nrow; i++ {
			z := z0 + float64(i)*lh
			m.Face(P.timber.Scale(.7), f.P(-l/2, .0022, z-.0025), f.P(l/2, .0022, z-.0025), f.P(l/2, .0022, z+.0025), f.P(-l/2, .0022, z+.0025))
		}
	}
	m.SetMat(MatLog)
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			for i := 0; i < nrow; i++ {
				z := z0 + (float64(i)+.5)*lh
				if i%2 == 0 {
					m.LatheAxis(v3(cx+sx*(w/2-.02), cy+sy*(d/2-.012), z), v3(sx, 0, 0), .05, [][2]float64{{0, lh * .48}, {1, lh * .46}}, 5, P.wood.Scale(1.05), true)
				} else {
					m.LatheAxis(v3(cx+sx*(w/2-.012), cy+sy*(d/2-.02), z), v3(0, sy, 0), .05, [][2]float64{{0, lh * .48}, {1, lh * .46}}, 5, P.wood.Scale(.95), true)
				}
			}
		}
	}
	m.SetMat(old)
}

func fwaOSkull(m *Mesh, P fwaBP, c V3, f Frame, s float64) {
	old := m.SetMat(MatFlat)
	m.BevelBox(Frame{c, f.X, f.Y, f.Z}, s, s*.75, s*.9, s*.35, P.bone, P.bone.Scale(1.05))
	m.BevelBox(Frame{c.Add(f.Z.Mul(-s * 1.05)).Add(f.Y.Mul(s * .1)), f.X, f.Y, f.Z}, s*.62, s*.6, s*.3, s*.15, P.bone.Scale(.92), P.bone)
	q := c.Add(f.Y.Mul(s*.75 + .001))
	for _, e := range []float64{-1, 1} {
		e0 := q.Add(f.X.Mul(e * s * .42)).Add(f.Z.Mul(s * .05))
		m.Face(P.dark, e0.Add(f.X.Mul(-s*.26)), e0.Add(f.X.Mul(s*.26)), e0.Add(f.Z.Mul(-s*.3)))
		m.Face(P.dark, e0.Add(f.X.Mul(-s*.26)), e0.Add(f.Z.Mul(s*.22)), e0.Add(f.X.Mul(s*.26)))
	}
	n0 := q.Add(f.Z.Mul(-s * .4))
	m.Face(P.dark, n0.Add(f.X.Mul(-s*.1)), n0.Add(f.X.Mul(s*.1)), n0.Add(f.Z.Mul(-s*.25)))
	m.SetMat(old)
}

func fwaOBarricade(m *Mesh, P fwaBP, cx, cy, w, d, z0, sp float64, skip int) {
	old := m.SetMat(MatLog)
	for dir := 0; dir < 4; dir++ {
		if skip&(1<<dir) != 0 {
			continue
		}
		f, l := fwaFaceF(cx, cy, w, d, z0, dir)
		n := max(1, int(l/sp))
		for i := 0; i < n; i++ {
			u := -l/2 + l*(float64(i)+.5)/float64(n)
			for _, e := range []float64{-1, 1} {
				a := f.P(u+e*.016, .004, .0)
				b := f.P(u-e*.04, .13, .15)
				m.SetMat(MatLog)
				fwaBeam(m, a, lerp3(a, b, .72), .01, P.wood.Scale(.9))
				m.SetMat(MatFlat)
				xpcSpike(m, lerp3(a, b, .7), b, .012, P.bone.Mix(P.wood, .3))
			}
			m.SetMat(MatMetal)
			m.Lathe(f.P(u, .03, .03).X, f.P(u, .03, .03).Y, f.P(u, .03, .03).Z, .012, [][2]float64{{0, .02}, {1, .02}}, 5, P.iron, false)
		}
	}
	m.SetMat(old)
}

func fwaOBanner(m *Mesh, P fwaBP, f Frame, u, z, w, h float64) {
	old := m.SetMat(MatLog)
	fwaBeam(m, f.P(u-w/2-.016, .024, z), f.P(u+w/2+.016, .024, z), .006, P.timber)
	m.SetMat(MatFlat)
	for _, e := range []float64{-1, 1} {
		xpcSpike(m, f.P(u+e*(w/2+.012), .024, z), f.P(u+e*(w/2+.04), .03, z+.03), .006, P.bone)
	}
	m.SetMat(MatCloth)
	y := .02
	col := P.red.Mix(hexc(0xa02a1e), .5)
	top := []V3{f.P(u-w/2, y, z), f.P(u+w/2, y, z)}
	bot := []V3{f.P(u+w/2, y+.005, z-h*.86), f.P(u+w/4, y+.006, z-h*.72), f.P(u, y+.007, z-h), f.P(u-w/4, y+.006, z-h*.72), f.P(u-w/2, y+.005, z-h*.86)}
	m.Face(col, top[0], top[1], bot[0], bot[1], bot[2])
	m.Face(col, top[0], bot[2], bot[3], bot[4])
	m.Face(P.team, f.P(u-w/2, y+.001, z-.008), f.P(u+w/2, y+.001, z-.008), f.P(u+w/2, y+.002, z-.026), f.P(u-w/2, y+.002, z-.026))
	m.SetMat(MatFlat)
	fwaEmblem(m, hexc(0x1a1412), f.P(u, y+.009, z-h*.45), f.X, f.Z, w*.36, fwaHordeSym)
	fwaStitch(m, f.P(u-w/2+.004, y+.006, z-.03), f.P(u-w/2+.004, y+.007, z-h*.8), f.Y, 4, hexc(0x3a1a12))
	fwaStitch(m, f.P(u+w/2-.004, y+.006, z-.03), f.P(u+w/2-.004, y+.007, z-h*.8), f.Y, 4, hexc(0x3a1a12))
	m.SetMat(old)
}

func fwaOPole(m *Mesh, P fwaBP, x, y, z, h float64) {
	old := m.SetMat(MatLog)
	fwaBeam(m, v3(x, y, z), v3(x, y, z+h), .008, P.timber)
	f := Frame{v3(x, y, z), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	fwaOBanner(m, P, f, 0, h-.03, .07, .16)
	fwaOSkull(m, P, v3(x, y, z+h+.012), f, .012)
	m.SetMat(MatFlat)
	for _, e := range []float64{-1, 1} {
		fwaSpike(m, v3(x, y+e*.01, z+h), v3(x, y+e*.05, z+h+.07), v3(0, e*.02, -.01), .008, P.bone)
	}
	m.SetMat(old)
}

func fwaOHutSeams(m *Mesh, P fwaBP, x, y, z, r, rh float64, n int, roof RGB) {
	prof := [][2]float64{{0, r * 1.14}, {.3, r * .7}, {.7, r * .3}, {1, r * .06}}
	var atk func(a, t, kf float64) V3
	at := func(a, t float64) V3 {
		return atk(a, t, .97)
	}
	atk = func(a, t, kf float64) V3 {
		k := 0
		for k < len(prof)-2 && t > prof[k+1][0] {
			k++
		}
		u := (t - prof[k][0]) / (prof[k+1][0] - prof[k][0])
		rr := prof[k][1] + (prof[k+1][1]-prof[k][1])*u
		return v3(x+math.Cos(a)*rr*kf, y+math.Sin(a)*rr*kf, z+rh*t)
	}
	ith := roof.Scale(.55)
	for i := 0; i < n; i++ {
		a := (float64(i) + .15) / float64(n) * 2 * math.Pi
		nr := v3(math.Cos(a), math.Sin(a), .6)
		fwaStitch(m, at(a, .04), at(a, .3), nr, 3, ith)
		fwaStitch(m, at(a, .3), at(a, .7), nr, 3, ith)
		if i%3 == 1 {
			old := m.SetMat(MatCloth)
			am := (float64(i) + .5) / float64(n) * 2 * math.Pi
			a0, a1 := am-.2, am+.2
			at := func(a, t float64) V3 {
				return atk(a, t, .965)
			}
			pc := P.hide.Scale(.9)
			m.Face(pc, at(a0, .2), atk(am, .2, .91), atk(am, .42, .91), at(a0, .42))
			m.Face(pc, atk(am, .2, .91), at(a1, .2), at(a1, .42), atk(am, .42, .91))
			m.SetMat(old)
			fwaStitch(m, at(a0, .2), at(a1, .2), nr, 3, ith)
			fwaStitch(m, at(a0, .42), at(a1, .42), nr, 3, ith)
		}
	}
	old := m.SetMat(MatCloth)
	m.Lathe(x, y, z+rh*.78, rh*.1, [][2]float64{{0, r * .26}, {1, r * .2}}, n, P.hide.Scale(.75), false)
	m.SetMat(old)
}

type fwaBP struct {
	stone, stoneD, stoneL, plaster, timber, roof, roofD, trim, wood, dark, glow, team, iron, hide, bone, red RGB
	orc                                                                                                      bool
	age                                                                                                      int
	gen                                                                                                      bool
}

func fwaBPal(p v22FvaPalette, key string, age int) fwaBP {
	b := fwaBP{stone: hexc(0xa8a394), stoneD: hexc(0x77736a), stoneL: hexc(0xc9c4b4), plaster: hexc(0xe2d8bd), timber: hexc(0x4a3424), roof: hexc(0x3a5f9e).Mix(p.team, .3), trim: hexc(0xd8b25a), wood: hexc(0x7a5636), dark: hexc(0x1c2230), glow: hexc(0xffcf7a), team: p.team, iron: hexc(0x5a5d66), hide: hexc(0xa98a62), bone: hexc(0xdcd2b6), red: hexc(0x9a3a2c).Mix(p.team, .12), age: age}
	if key == "fva_tribes" {
		b.orc = true
		b.stone, b.stoneD, b.stoneL = hexc(0x8a7f70), hexc(0x5e564c), hexc(0xa89c8a)
		b.plaster, b.timber, b.wood = hexc(0x9a7a56), hexc(0x4e3320), hexc(0x71492c)
		b.roof = hexc(0x86321f).Mix(p.team, .1)
		b.trim, b.dark, b.glow = hexc(0xd6c8a0), hexc(0x1e1814), hexc(0xff9a40)
	}
	b.roofD = b.roof.Scale(.72)
	return b
}

func fwaFaceF(cx, cy, w, d, z0 float64, dir int) (Frame, float64) {
	nx, ny := []float64{1, 0, -1, 0}[dir&3], []float64{0, 1, 0, -1}[dir&3]
	l := d
	if dir&1 == 1 {
		l = w
	}
	return Frame{v3(cx+nx*w/2, cy+ny*d/2, z0), v3(-ny, nx, 0), v3(nx, ny, 0), v3(0, 0, 1)}, l
}

func fwaBx(m *Mesh, f Frame, x0, x1, y0, y1, z0, z1, bv float64, col RGB) {
	if bv <= .0025 {
		P := func(x, y, z float64) V3 {
			return f.P(x, y, z)
		}
		top := col.Scale(1.12)
		m.Face(col, P(x0, y1, z0), P(x1, y1, z0), P(x1, y1, z1), P(x0, y1, z1))
		m.Face(col, P(x1, y0, z0), P(x0, y0, z0), P(x0, y0, z1), P(x1, y0, z1))
		m.Face(col, P(x0, y0, z0), P(x0, y1, z0), P(x0, y1, z1), P(x0, y0, z1))
		m.Face(col, P(x1, y1, z0), P(x1, y0, z0), P(x1, y0, z1), P(x1, y1, z1))
		m.Face(top, P(x0, y0, z1), P(x0, y1, z1), P(x1, y1, z1), P(x1, y0, z1))
		m.Face(col, P(x0, y1, z0), P(x0, y0, z0), P(x1, y0, z0), P(x1, y1, z0))
		return
	}
	m.BevelBox(f.At((x0+x1)/2, (y0+y1)/2, (z0+z1)/2), math.Abs(x1-x0)/2, math.Abs(y1-y0)/2, math.Abs(z1-z0)/2, bv, col, col.Scale(1.12))
}

func fwaBeam(m *Mesh, a, b V3, r float64, col RGB) {
	up := v3(0, 0, 1)
	if math.Abs(b.Sub(a).Norm().Z) > .9 {
		up = v3(1, 0, 0)
	}
	f := FrameAlong(a, b, up)
	l := b.Sub(a).Len()
	m.BevelBox(f.At(l/2, 0, 0), l/2, r, r, r*.25, col, col.Scale(1.15))
}

func fwaWin(m *Mesh, P fwaBP, f Frame, u, z, w, h float64, arch bool) {
	old := m.SetMat(MatFlat)
	fwaBx(m, f, u-w/2, u+w/2, -.004, .004, z, z+h, 0, P.dark)
	m.Glow(P.glow, f.P(u-w*.36, .0055, z+h*.1), f.P(u+w*.36, .0055, z+h*.1), f.P(u+w*.36, .0055, z+h*.9), f.P(u-w*.36, .0055, z+h*.9))
	m.SetMat(MatPlank)
	fwaBx(m, f, u-.004, u+.004, .004, .009, z, z+h, 0, P.timber)
	fwaBx(m, f, u-w/2, u+w/2, .004, .009, z+h*.55, z+h*.55+.007, 0, P.timber)
	m.SetMat(MatCut)
	fwaBx(m, f, u-w/2-.012, u+w/2+.012, -.002, .016, z-.014, z, 0, P.stoneL)
	if arch {
		var ring [][2]float64
		var in []V3
		var gl []V3
		for i := 0; i <= 4; i++ {
			a := float64(i) / 4 * math.Pi
			ring = append(ring, [2]float64{math.Cos(a) * (w/2 + .011), math.Sin(a) * (w/2 + .011)})
			in = append(in, f.P(u+math.Cos(a)*w/2, .004, z+h+math.Sin(a)*w/2))
			gl = append(gl, f.P(u+math.Cos(a)*w*.36, .0055, z+h+math.Sin(a)*w*.36))
		}
		for i := 4; i >= 0; i-- {
			a := float64(i) / 4 * math.Pi
			ring = append(ring, [2]float64{math.Cos(a) * w / 2, math.Sin(a) * w / 2})
		}
		m.SetMat(MatFlat)
		m.Face(P.dark, in...)
		m.Glow(P.glow, gl...)
		m.SetMat(MatPlank)
		fwaBx(m, f, u-.004, u+.004, .004, .009, z+h, z+h+w*.5, 0, P.timber)
		m.SetMat(MatCut)
		m.Extrude(Frame{f.P(u, 0, z+h), f.X, f.Y, f.Z}, ring, -.002, .012, 0, P.stoneL, P.stoneL.Scale(1.04))
		fwaBx(m, f, u-.009, u+.009, -.002, .015, z+h+w/2-.004, z+h+w/2+.016, .002, P.stoneL.Scale(1.08))
	} else {
		fwaBx(m, f, u-w/2-.01, u+w/2+.01, -.002, .012, z+h, z+h+.014, 0, ternRGB(P.orc, P.timber, P.stoneL))
	}
	m.SetMat(old)
}

func fwaDoor(m *Mesh, P fwaBP, f Frame, u, z, w, h float64) {
	arch := func(k float64) [][2]float64 {
		a, b := w/2*k, h*(1+(k-1)*.5)
		return [][2]float64{{-a, 0}, {a, 0}, {a, b * .68}, {a * .62, b * .92}, {0, b}, {-a * .62, b * .92}, {-a, b * .68}}
	}
	g := Frame{f.P(u, 0, z), f.X, f.Y, f.Z}
	old := m.SetMat(MatCut)
	m.Extrude(g, arch(1.28), -.004, .014, .004, ternRGB(P.orc, P.timber, P.stoneL), ternRGB(P.orc, P.timber.Scale(1.1), P.stoneL.Scale(.96)))
	m.SetMat(MatPlank)
	m.Extrude(g, arch(1), .0, .019, .002, P.wood.Scale(.8), P.wood)
	m.SetMat(MatMetal)
	for _, zz := range []float64{.25, .62} {
		fwaBx(m, f, u-w/2+.004, u+w/2-.004, .019, .023, z+h*zz, z+h*zz+.012, 0, P.iron)
	}
	fwaBx(m, f, u-.003, u+.003, .019, .022, z, z+h*.95, 0, P.dark)
	m.Torus(f.P(u+w*.18, .026, z+h*.42), f.Y, .011, .003, 6, 4, P.trim)
	m.SetMat(old)
}

func fwaRoofGable(m *Mesh, P fwaBP, cx, cy, w, d, z0, rh float64, ax int, gable RGB) {
	const ov = .022
	W := func(u, v, z float64) V3 {
		if ax == 0 {
			return v3(cx+u, cy+v, z)
		}
		return v3(cx+v, cy+u, z)
	}
	lu, lv := w/2, d/2
	if ax == 1 {
		lu, lv = d/2, w/2
	}
	n := 5
	if lv > .25 {
		n = 7
	}
	old := m.SetMat(MatSlate)
	if P.orc {
		fwaOrcSlopes(m, P, W, lu, lv, z0, rh, ov)
		n = 0
	}
	for _, s := range []float64{-1, 1} {
		for i := 0; i < n; i++ {
			t0, t1 := float64(i)/float64(n), float64(i+1)/float64(n)
			v0, v1 := s*(lv+ov)*t0, s*(lv+ov)*t1
			h0, h1 := z0+rh*(1-t0*(lv/(lv+ov))), z0+rh*(1-t1*(lv/(lv+ov)))
			lift := .012
			col := P.roof.Scale(.9 + .05*float64(i%2))
			m.Face(col, W(-lu-ov, v0, h0+.004), W(lu+ov, v0, h0+.004), W(lu+ov, v1, h1+lift), W(-lu-ov, v1, h1+lift))
			m.Face(P.roofD, W(-lu-ov, v1, h1+lift), W(lu+ov, v1, h1+lift), W(lu+ov, v1, h1), W(-lu-ov, v1, h1))
		}
	}
	pwc4RoofTiles(m, P, W, lu, lv, z0, rh, ov, n)
	m.SetMat(MatPlaster)
	for _, e := range []float64{-1, 1} {
		m.Face(gable, W(e*lu, -lv, z0), W(e*lu, lv, z0), W(e*lu, 0, z0+rh))
		m.SetMat(MatPlank)
		for _, s := range []float64{-1, 1} {
			fwaBeam(m, W(e*(lu+ov), s*(lv+ov), z0+rh*(1-lv/(lv+ov))*0+.0), W(e*(lu+ov), 0, z0+rh+.012), .011, P.timber)
		}
		fwaBeam(m, W(e*(lu+.004), 0, z0), W(e*(lu+.004), 0, z0+rh*.92), .008, P.timber)
		fwaBeam(m, W(e*(lu+.004), -lv*.5, z0+rh*.45), W(e*(lu+.004), lv*.5, z0+rh*.45), .007, P.timber)
		m.SetMat(MatPlaster)
	}
	if P.orc {
		m.SetMat(MatLog)
		fwaBeam(m, W(-lu-ov-.008, 0, z0+rh+.014), W(lu+ov+.008, 0, z0+rh+.014), .011, P.timber)
		m.SetMat(old)
		return
	}
	fwaAllianceRoofDeco(m, P, W, lu, lv, z0, rh, ov)
	m.SetMat(old)
}

func fwaAllianceRoofDeco(m *Mesh, P fwaBP, W func(u, v, z float64) V3, lu, lv, z0, rh, ov float64) {
	zr := z0 + rh + .012
	o := W(0, 0, 0)
	ud, vd := W(1, 0, 0).Sub(o), W(0, 1, 0).Sub(o)
	m.SetMat(MatSlate)
	m.Extrude(Frame{W(0, 0, zr-.006), vd, ud, v3(0, 0, 1)}, [][2]float64{{-.022, 0}, {.022, 0}, {.009, .016}, {-.009, .016}}, -lu-ov-.01, lu+ov+.01, .002, P.roofD.Scale(.9), P.roofD)
	for _, e := range []float64{-1, 1} {
		fwaFinial(m, P, W(e*(lu+ov+.006), 0, zr+.008), .05+.01*float64(P.age))
	}
	slope := rh * lv / ((lv + ov) * (lv + ov))
	roofZ := func(v float64) float64 {
		return z0 + rh - slope*math.Abs(v) + .012
	}
	if P.age >= 1 && lu >= .14 && lv >= .13 {
		dw := math.Min(.085, lu*.42)
		vf := lv * .58
		us := []float64{lu * .5}
		if P.age >= 2 && lu >= .2 {
			us = []float64{-lu * .5, lu * .5}
		}
		for _, uc := range us {
			fwaDormer(m, P, W, uc, 1, vf, roofZ(vf), dw, .05+.006*float64(P.age), slope)
		}
	}
	if P.age >= 2 {
		m.SetMat(MatMetal)
		for _, s := range []float64{-1, 1} {
			he := roofZ(lv + ov)
			m.Face(P.trim, W(-lu-ov, s*(lv+ov+.002), he+.002), W(lu+ov, s*(lv+ov+.002), he+.002), W(lu+ov, s*(lv+ov+.002), he-.012), W(-lu-ov, s*(lv+ov+.002), he-.012))
		}
	}
	if P.age >= 3 {
		m.SetMat(MatMetal)
		n := int((2*lu+2*ov)/.07) + 1
		for i := 0; i <= n; i++ {
			u := -lu - ov + (2*lu+2*ov)*float64(i)/float64(n)
			xpcSpike(m, W(u, 0, zr+.008), W(u, 0, zr+.04+.012*float64(i%2)), .006, P.dark.Scale(1.4))
		}
		fwaBeam(m, W(-lu-ov, 0, zr+.026), W(lu+ov, 0, zr+.026), .0025, P.dark.Scale(1.4))
	}
}

func fwaCone(m *Mesh, P fwaBP, x, y, z, r, h float64, n int) {
	old := m.SetMat(MatSlate)
	m.Lathe(x, y, z, h, [][2]float64{{0, r * 1.16}, {.16, r * .9}, {.55, r * .42}, {1, 0}}, n, P.roof, false)
	m.Lathe(x, y, z-.008, .012, [][2]float64{{0, r * 1.1}, {1, r * 1.17}}, n, P.roofD, true)
	m.SetMat(MatMetal)
	m.Lathe(x, y, z+h-.012, .05, [][2]float64{{0, .008}, {.3, .014}, {.5, .006}, {1, 0}}, 4, P.trim, false)
	m.SetMat(old)
}

func fwaTower(m *Mesh, P fwaBP, x, y, z, r, h float64, n, top int) {
	old := m.SetMat(MatStone)
	m.Lathe(x, y, z, h, [][2]float64{{0, r * 1.1}, {.07, r * 1.1}, {.09, r}, {1, r * .95}}, n, P.stone, true)
	fwaRingCourses(m, P, x, y, z+h*.09, z+h-.03, r*.97, n)
	m.SetMat(MatCut)
	m.Lathe(x, y, z+h*.58, .016, [][2]float64{{0, r * 1.02}, {1, r * 1.02}}, n, P.stoneL, true)
	if !P.orc && P.age >= 2 {
		m.SetMat(MatMetal)
		m.Lathe(x, y, z+h*.58+.016, .006, [][2]float64{{0, r * 1.025}, {1, r * 1.025}}, n, P.trim, false)
	}
	m.Lathe(x, y, z+h-.03, .05, [][2]float64{{0, r * .95}, {.5, r * 1.14}, {1, r * 1.14}}, n, P.stoneL, true)
	m.SetMat(MatFlat)
	for i := 0; i < 4; i++ {
		a := float64(i) * math.Pi / 2
		ca, sa := math.Cos(a), math.Sin(a)
		f := Frame{v3(x+ca*r*.99, y+sa*r*.99, z), v3(-sa, ca, 0), v3(ca, sa, 0), v3(0, 0, 1)}
		fwaBx(m, f, -.008, .008, -.002, .004, h*.3, h*.3+.07, 0, P.dark)
		fwaBx(m, f, -.012, .012, -.002, .004, h*.72, h*.72+.05, 0, P.dark)
		m.Glow(P.glow, f.P(-.006, .0045, h*.73), f.P(.006, .0045, h*.73), f.P(.006, .0045, h*.72+.04), f.P(-.006, .0045, h*.72+.04))
	}
	zt := z + h + .02
	if top == 0 || top == 2 {
		m.SetMat(MatCut)
		for i := 0; i < n; i++ {
			a := (float64(i) + .5) / float64(n) * 2 * math.Pi
			ca, sa := math.Cos(a), math.Sin(a)
			f := Frame{v3(x+ca*r*1.04, y+sa*r*1.04, zt), v3(-sa, ca, 0), v3(ca, sa, 0), v3(0, 0, 1)}
			wd := r * math.Tan(math.Pi/float64(n)) * .55
			fwaBx(m, f, -wd, wd, -.016, .016, 0, .05, 0, P.stoneL)
		}
	}
	if top == 1 {
		fwaCone(m, P, x, y, zt, r*1.14, r*2.3, n)
	} else if top == 2 {
		m.SetMat(MatStone)
		m.Lathe(x, y, zt, .07, [][2]float64{{0, r * .72}, {1, r * .7}}, n, P.stone.Scale(.95), true)
		fwaCone(m, P, x, y, zt+.07, r*.82, r*1.9, n)
	}
	pwc4TowerMore(m, P, x, y, z, r, h, n, top)
	m.SetMat(old)
}

func fwaBanner(m *Mesh, P fwaBP, f Frame, u, z, w, h float64) {
	if P.orc {
		fwaOBanner(m, P, f, u, z, w, h)
		return
	}
	old := m.SetMat(MatMetal)
	fwaBeam(m, f.P(u-w/2-.012, .022, z), f.P(u+w/2+.012, .022, z), .005, P.trim)
	for _, e := range []float64{-1, 1} {
		q := f.P(u+e*(w/2+.014), .022, z)
		m.Lathe(q.X, q.Y, q.Z-.006, .012, [][2]float64{{0, .007}, {.5, .009}, {1, 0}}, 5, P.trim, true)
	}
	m.SetMat(MatCloth)
	y := .02
	pt := []V3{f.P(u-w/2, y, z), f.P(u+w/2, y, z), f.P(u+w/2, y+.006, z-h*.8), f.P(u, y+.008, z-h), f.P(u-w/2, y+.006, z-h*.8)}
	m.Face(P.team, pt...)
	m.SetMat(MatMetal)
	b := .007
	m.Face(P.trim, f.P(u-w/2, y+.001, z-.006), f.P(u+w/2, y+.001, z-.006), f.P(u+w/2, y+.001, z-.006-b), f.P(u-w/2, y+.001, z-.006-b))
	for _, e := range []float64{-1, 1} {
		m.Face(P.trim, f.P(u+e*w/2, y+.001, z), f.P(u+e*(w/2-b), y+.001, z), f.P(u+e*(w/2-b), y+.0065, z-h*.8+b*.4), f.P(u+e*w/2, y+.0065, z-h*.8))
		m.Face(P.trim, f.P(u+e*w/2, y+.0065, z-h*.8), f.P(u+e*(w/2-b), y+.0065, z-h*.8+b*.4), f.P(u, y+.0085, z-h+b*1.2), f.P(u, y+.0085, z-h))
	}
	m.SetMat(MatFlat)
	fwaLion(m, P, f.P(u-w*.04, y+.009, z-h*.46), f.X, f.Z, f.Y, w*.34)
	m.SetMat(old)
}

func fwaFlag(m *Mesh, P fwaBP, x, y, z, h float64) {
	old := m.SetMat(MatPlank)
	fwaBeam(m, v3(x, y, z), v3(x, y, z+h), .005, P.timber)
	m.SetMat(MatCloth)
	m.Face(P.team, v3(x, y, z+h), v3(x, y+h*.5, z+h*.86), v3(x, y, z+h*.7))
	m.Face(P.trim, v3(x+.001, y, z+h*.9), v3(x+.001, y+h*.26, z+h*.83), v3(x+.001, y, z+h*.78))
	m.SetMat(old)
}

func fwaTimber(m *Mesh, P fwaBP, cx, cy, w, d, z0, z1 float64) {
	old := m.SetMat(MatPlank)
	for dir := 0; dir < 4; dir++ {
		f, l := fwaFaceF(cx, cy, w, d, 0, dir)
		t := .011
		fwaBx(m, f, -l/2-.004, l/2+.004, -.002, .009, z0, z0+t*2, .002, P.timber)
		fwaBx(m, f, -l/2-.004, l/2+.004, -.002, .009, z1-t*2, z1, .002, P.timber)
		n := int(l/.11) + 1
		for i := 0; i <= n; i++ {
			u := -l/2 + l*float64(i)/float64(n)
			fwaBx(m, f, u-t, u+t, -.002, .008, z0, z1, .002, P.timber)
		}
		for _, s := range []float64{-1, 1} {
			a, b := f.P(s*l/2, .005, z0+t), f.P(s*(l/2-l/float64(n)), .005, z1-t)
			fwaBeam(m, a, b, .007, P.timber)
		}
	}
	m.SetMat(old)
}

func fwaHall(m *Mesh, P fwaBP, cx, cy, w, d, z0, exu, rh float64, ax, st, win int) {
	old := m.SetMat(MatStone)
	sh := exu
	if st == 1 {
		sh = exu * .42
	}
	wallMat, wallCol := MatStone, P.stone
	if st == 2 {
		wallMat, wallCol = MatPlank, P.wood
	} else if st == 3 {
		wallMat, wallCol = MatLog, P.wood
	}
	m.SetMat(MatCut)
	fwaBx(m, WorldFrame(), cx-w/2-.012, cx+w/2+.012, cy-d/2-.012, cy+d/2+.012, z0, z0+.035, .006, P.stoneD)
	m.SetMat(wallMat)
	fwaBx(m, WorldFrame(), cx-w/2, cx+w/2, cy-d/2, cy+d/2, z0, z0+sh, .004, wallCol)
	if st == 0 {
		m.SetMat(MatCut)
		for _, sx := range []float64{-1, 1} {
			for _, sy := range []float64{-1, 1} {
				for i := 0; i*2 < int(exu/.035); i++ {
					z := z0 + .04 + float64(i)*.07
					if z+.03 > z0+exu {
						break
					}
					fwaBx(m, WorldFrame(), cx+sx*w/2-.014, cx+sx*w/2+.014, cy+sy*d/2-.014, cy+sy*d/2+.014, z, z+.032, 0, P.stoneL)
				}
			}
		}
	}
	if !P.orc && st <= 1 {
		fwaCourses(m, P, cx, cy, w, d, z0+.035, z0+sh, 0)
		if P.age >= 2 {
			fwaAngleButtresses(m, P, cx, cy, w, d, z0, sh*ternF(st == 0, .78, 1))
		}
	} else if st == 3 {
		fwaLogCorners(m, P, cx, cy, w, d, z0+.035, exu)
	}
	if st == 1 {
		m.SetMat(MatPlaster)
		j := .012
		fwaBx(m, WorldFrame(), cx-w/2-j, cx+w/2+j, cy-d/2-j, cy+d/2+j, z0+sh, z0+exu, .003, P.plaster)
		fwaTimber(m, P, cx, cy, w+2*j, d+2*j, z0+sh, z0+exu)
	}
	if st >= 2 {
		if st == 2 {
			m.SetMat(MatLog)
			for _, sx := range []float64{-1, 1} {
				for _, sy := range []float64{-1, 1} {
					m.Lathe(cx+sx*w/2, cy+sy*d/2, z0, exu+.05, [][2]float64{{0, .024}, {.9, .02}, {1, .004}}, 6, P.timber, true)
				}
			}
		}
		m.SetMat(MatMetal)
		for dir := 0; dir < 4; dir++ {
			f, l := fwaFaceF(cx, cy, w, d, z0, dir)
			fwaBx(m, f, -l/2, l/2, 0, .006, exu*.7, exu*.7+.016, 0, P.iron)
			for u := -l/2 + .05; u < l/2-.02; u += .1 {
				m.Face(P.iron.Scale(1.5), f.P(u-.004, .0065, exu*.7+.004), f.P(u+.004, .0065, exu*.7+.004), f.P(u+.004, .0065, exu*.7+.012), f.P(u-.004, .0065, exu*.7+.012))
			}
		}
	}
	if !P.orc && P.age >= 1 {
		m.SetMat(MatMetal)
		for dir := 0; dir < 4; dir++ {
			f, l := fwaFaceF(cx, cy, w, d, z0, dir)
			j := ternF(st == 1, .013, .001)
			fwaBx(m, f, -l/2-j, l/2+j, j-.001, j+.004, exu-.016, exu-.006, 0, P.trim)
		}
	}
	for dir := 0; dir < 4; dir++ {
		if win&(1<<dir) == 0 {
			continue
		}
		f, l := fwaFaceF(cx, cy, w, d, z0, dir)
		if st == 1 {
			f = f.At(0, .012, 0)
		}
		n := int(l / .13)
		for i := 0; i < n; i++ {
			u := -l/2 + l*(float64(i)+.5)/float64(n)
			if st == 1 {
				fwaWin(m, P, f, u+l/float64(n)*.0, sh+(exu-sh)*.28, .04, (exu-sh)*.45, false)
			} else {
				fwaWin(m, P, f, u, exu*.45, .036, exu*.3, !P.orc)
			}
		}
	}
	gable := P.plaster
	if st == 0 {
		gable = P.stone
	} else if st >= 2 {
		gable = P.wood.Scale(.9)
	}
	if rh > 0 {
		fwaRoofGable(m, P, cx, cy, w+.03, d+.03, z0+exu, rh, ax, gable)
	}
	pwc4HallMore(m, P, cx, cy, w, d, z0, exu, rh, ax, st, win)
	m.SetMat(old)
}

func fwaChimney(m *Mesh, P fwaBP, x, y, z0, z1 float64) {
	old := m.SetMat(MatStone)
	fwaBx(m, WorldFrame(), x-.028, x+.028, y-.028, y+.028, z0, z1, .004, P.stoneD)
	m.SetMat(MatCut)
	fwaBx(m, WorldFrame(), x-.036, x+.036, y-.036, y+.036, z1, z1+.018, .004, P.stoneL)
	m.SetMat(MatFlat)
	m.Face(P.dark, v3(x-.018, y-.018, z1+.0185), v3(x+.018, y-.018, z1+.0185), v3(x+.018, y+.018, z1+.0185), v3(x-.018, y+.018, z1+.0185))
	m.SetMat(old)
}

func fwaSteps(m *Mesh, P fwaBP, x, y, w, z float64, n int) {
	old := m.SetMat(MatCut)
	for i := 0; i < n; i++ {
		h := z * float64(n-i) / float64(n)
		fwaBx(m, WorldFrame(), x+float64(i)*.03, x+float64(i+1)*.03, y-w/2, y+w/2, 0, h, .003, P.stoneL.Scale(.92+.03*float64(i%2)))
	}
	m.SetMat(old)
}

func fwaBarrel(m *Mesh, P fwaBP, x, y, z, r, h float64) {
	old := m.SetMat(MatPlank)
	m.Lathe(x, y, z, h, [][2]float64{{0, r * .82}, {.5, r}, {1, r * .82}}, 8, P.wood, true)
	m.SetMat(MatMetal)
	for _, t := range []float64{.22, .78} {
		m.Lathe(x, y, z+h*t, .008, [][2]float64{{0, r * .95}, {1, r * .95}}, 8, P.iron, false)
	}
	m.SetMat(old)
}

func fwaCrate(m *Mesh, P fwaBP, x, y, z, s float64) {
	old := m.SetMat(MatPlank)
	fwaBx(m, WorldFrame(), x-s, x+s, y-s, y+s, z, z+s*1.6, .003, P.wood.Scale(1.1))
	fwaBx(m, WorldFrame(), x-s-.002, x+s+.002, y-s-.002, y+s+.002, z+s*.7, z+s*.9, 0, P.timber)
	m.SetMat(old)
}

func fwaFence(m *Mesh, P fwaBP, a, b V3, h float64) {
	old := m.SetMat(MatPlank)
	l := b.Sub(a).Len()
	n := int(l/.08) + 1
	for i := 0; i <= n; i++ {
		p := lerp3(a, b, float64(i)/float64(n))
		fwaBeam(m, p, p.Add(v3(0, 0, h)), .007, P.timber)
	}
	for _, t := range []float64{.45, .85} {
		fwaBeam(m, a.Add(v3(0, 0, h*t)), b.Add(v3(0, 0, h*t)), .005, P.wood)
	}
	m.SetMat(old)
}

func fwaTorch(m *Mesh, P fwaBP, x, y, z, h float64) {
	old := m.SetMat(MatMetal)
	fwaBeam(m, v3(x, y, z), v3(x, y, z+h), .006, P.iron)
	m.Lathe(x, y, z+h, .03, [][2]float64{{0, .008}, {1, .022}}, 6, P.iron, false)
	m.SetMat(MatFlat)
	m.Lathe(x, y, z+h+.02, .06, [][2]float64{{0, .018}, {.4, .014}, {1, 0}}, 5, hexc(0xffa030), false)
	m.GlowDot(hexc(0xffd070), v3(x, y, z+h+.04), .016)
	m.SetMat(old)
}

func fwaSpike(m *Mesh, a, b, out V3, r float64, col RGB) {
	mid := lerp3(a, b, .5).Add(out)
	path := Spline([]V3{a, mid, b}, 3)
	m.SweepF(path, v3(0, 0, 1), func(_ int, t float64) [][2]float64 {
		q := r * (1 - t*.92)
		return [][2]float64{{0, -q}, {q * .8, 0}, {0, q}, {-q * .8, 0}}
	}, col, true)
}

func fwaOrcSlopes(m *Mesh, P fwaBP, W func(u, v, z float64) V3, lu, lv, z0, rh, ov float64) {
	np := max(3, int(2*lu/.11+.5))
	H := func(t float64) float64 {
		return z0 + rh*(1-t*(lv/(lv+ov)))
	}
	for _, s := range []float64{-1, 1} {
		for i := 0; i < np; i++ {
			u0 := -lu - ov + (2*lu+2*ov)*float64(i)/float64(np)
			u1 := -lu - ov + (2*lu+2*ov)*float64(i+1)/float64(np)
			um := (u0 + u1) / 2
			col := P.roof.Scale(.88 + .1*float64((i*5+int(s+1))%3)/2)
			if (i+int(s+1))%4 == 1 {
				col = col.Mix(P.hide, .35)
			}
			ts := []float64{0, .5, 1}
			sag := []float64{0, .016, .004}
			m.SetMat(MatCloth)
			for j := 0; j < 2; j++ {
				va, vb := s*(lv+ov)*ts[j], s*(lv+ov)*ts[j+1]
				za, zb := H(ts[j])+.012, H(ts[j+1])+.012
				pa := []V3{W(u0, va, za), W(um, va, za-sag[j]-.006*float64(min(j, 1))), W(u1, va, za)}
				pb := []V3{W(u0, vb, zb), W(um, vb, zb-sag[j+1]-.008), W(u1, vb, zb)}
				if j == 0 {
					pa[1] = W(um, va, za)
				}
				for k := 0; k < 2; k++ {
					if s > 0 {
						m.Face(col, pa[k], pa[k+1], pb[k+1], pb[k])
					} else {
						m.Face(col, pa[k+1], pa[k], pb[k], pb[k+1])
					}
				}
			}
			if (i+int(s+1))%3 == 0 {
				c0, c1 := u0+(u1-u0)*.25, u0+(u1-u0)*.7
				va, vb := s*(lv+ov)*.55, s*(lv+ov)*.85
				pc := P.hide.Scale(.92)
				q := []V3{W(c0, va, H(.55)+.002), W(c1, va, H(.55)+.002), W(c1, vb, H(.85)+.004), W(c0, vb, H(.85)+.004)}
				if s > 0 {
					m.Face(pc, q[0], q[1], q[2], q[3])
				} else {
					m.Face(pc, q[1], q[0], q[3], q[2])
				}
			}
		}
		o := W(0, 0, 0)
		nr := W(0, s*.35, 1).Sub(o)
		ith := P.roof.Scale(.5)
		for i := 1; i < np; i += 2 {
			u := -lu - ov + (2*lu+2*ov)*float64(i)/float64(np)
			fwaStitch(m, W(u, s*.02, H(.03)+.0125), W(u, s*(lv+ov)*.97, H(.97)+.0125), nr, 6, ith)
		}
		for i := 0; i < np; i++ {
			u0 := -lu - ov + (2*lu+2*ov)*float64(i)/float64(np)
			u1 := -lu - ov + (2*lu+2*ov)*float64(i+1)/float64(np)
			fwaStitch(m, W(u0+.01, s*(lv+ov)*.5, H(.5)+.012-.004), W(u1-.01, s*(lv+ov)*.5, H(.5)+.012-.004), nr, 3, ith)
		}
		if P.age >= 2 {
			m.SetMat(MatMetal)
			t := .82
			for i := 0; i < np; i++ {
				u0 := -lu - ov + (2*lu+2*ov)*float64(i)/float64(np)
				u1 := -lu - ov + (2*lu+2*ov)*float64(i+1)/float64(np)
				um := (u0 + u1) / 2
				z := H(t) + .012
				a, b, c := W(u0, s*(lv+ov)*t, z+.002), W(um, s*(lv+ov)*t, z-.012), W(u1, s*(lv+ov)*t, z+.002)
				m.Groove(a, b, nr, .012, P.iron)
				m.Groove(b, c, nr, .012, P.iron)
			}
			m.SetMat(MatCloth)
		}
		m.Face(P.roofD, W(-lu-ov, s*(lv+ov), H(1)+.012), W(lu+ov, s*(lv+ov), H(1)+.012), W(lu+ov, s*(lv+ov+.004), H(1)-.016), W(-lu-ov, s*(lv+ov+.004), H(1)-.016))
	}
	m.SetMat(MatLog)
	for i := 0; i <= np; i++ {
		u := -lu - ov + (2*lu+2*ov)*float64(i)/float64(np)
		for _, s := range []float64{-1, 1} {
			e := W(u, s*(lv+ov+.012), H(1)+.004)
			mid := W(u, s*(lv+ov)*.5, H(.5)+.03)
			top := W(u, 0, z0+rh+.02)
			tip := W(u, -s*.07, z0+rh+.1)
			if i == 0 || i == np || i%2 == 0 {
				fwaBeam(m, e, mid, .01, P.timber)
				fwaBeam(m, mid, top, .01, P.timber)
				fwaBeam(m, top, tip, .008, P.timber.Scale(1.1))
			}
		}
	}
	m.SetMat(MatFlat)
	for i := 1; i < np; i += ternI(P.age >= 3, 1, 2) {
		u := -lu - ov + (2*lu+2*ov)*float64(i)/float64(np)
		if P.age >= 3 {
			m.SetMat(MatMetal)
			xpcSpike(m, W(u, 0, z0+rh+.02), W(u, 0, z0+rh+.1), .012, P.iron.Scale(1.2))
		} else {
			xpcSpike(m, W(u, 0, z0+rh+.02), W(u, 0, z0+rh+.08), .01, P.bone)
		}
	}
}

func fwaBld(m *Mesh, k BKind, age int, p v22FvaPalette, key string) bool {
	if key != "fva_valentine" && key != "fva_tribes" {
		return false
	}
	P := fwaBPal(p, key, age)
	P.gen = k == BPowerGen || k == BShieldGen
	ok := fwaBld2(m, k, age, P, key)
	if ok {
		pwc4AHAfter(m, k, P)
	}
	if ok {
		m.Transform(func(v V3) V3 {
			if v.Z < 0 {
				v.Z = 0
			}
			return v
		})
	}
	return ok
}

func fwaBld2(m *Mesh, k BKind, age int, P fwaBP, key string) bool {
	if key == "fva_tribes" {
		return fwaBldHorde(m, k, P)
	}
	fa := float64(age)
	switch k {
	case BTownCenter:
		st := 1
		if age >= 2 {
			st = 0
		}
		exu := .26 + .03*fa
		fwaHall(m, P, -.08, 0, .5, .8, .036, exu, .3, 1, st, 0b1010)
		fwaHall(m, P, .16, 0, .3, .36, .036, exu*.92, .24, 0, st, 0)
		f, _ := fwaFaceF(.16, 0, .3, .36, .036, 0)
		fwaDoor(m, P, f, 0, 0, .11, .17)
		fwaBanner(m, P, f, -.12, exu*.86, .05, .14)
		fwaBanner(m, P, f, .12, exu*.86, .05, .14)
		fwaSteps(m, P, .32, 0, .2, .036, 3)
		tz := .036 + exu + .1
		m.SetMat(MatStone)
		fwaBx(m, WorldFrame(), -.02, .12, -.07, .07, .036+exu, tz+.2, .005, P.stone)
		fwaCourses(m, P, .05, 0, .14, .14, .036+exu, tz+.2, 0)
		m.SetMat(MatCut)
		fwaBx(m, WorldFrame(), -.03, .13, -.08, .08, tz+.2, tz+.22, .004, P.stoneL)
		for dir := 0; dir < 4; dir++ {
			cf, _ := fwaFaceF(.05, 0, .14, .14, tz+.11, dir)
			m.SetMat(MatMetal)
			m.LatheAxis(cf.P(0, 0, 0), cf.Y, .008, [][2]float64{{0, .046}, {1, .042}}, 12, P.trim, true)
			m.SetMat(MatFlat)
			m.LatheAxis(cf.P(0, .008, 0), cf.Y, .002, [][2]float64{{0, .034}, {1, .034}}, 12, hexc(0xf2ead2), true)
			fwaBeam(m, cf.P(0, .012, 0), cf.P(0, .012, .028), .003, P.dark)
			fwaBeam(m, cf.P(0, .012, 0), cf.P(.02, .012, -.006), .003, P.dark)
		}
		fwaPyr(m, P, .05, 0, tz+.22, .095, .26)
		fwaFlag(m, P, .05, 0, tz+.46, .1)
		fwaChimney(m, P, -.2, .27, .036+exu, .036+exu+.3)
		if age >= 1 {
			for _, s := range []float64{-1, 1} {
				fwaTower(m, P, -.36, s*.36, .0, .085, .34+.05*fa, 8, 1)
			}
		}
		if age >= 2 {
			for _, s := range []float64{-1, 1} {
				fwaTower(m, P, .33, s*.36, 0, .09, .3+.05*fa, 8, ternI(age == 3, 2, 0))
				m.SetMat(MatStone)
				fwaBx(m, WorldFrame(), -.3, .28, s*.4-.03, s*.4+.03, 0, .16, .004, P.stone)
				m.Crenel(-.3, s*.4-.03, .28, s*.4+.03, .16, .03, P.stoneL)
			}
		}
	case BHouse:
		hw := .2 + .025*fa
		fwaHall(m, P, -.06, -.04, .56, .5, .036, hw, .26, 0, 1, 0b0010)
		f, _ := fwaFaceF(-.06, -.04, .56, .5, .036, 0)
		fwaDoor(m, P, f, -.05, 0, .09, .14)
		fwaWin(m, P, f.At(0, .012, 0), .14, .1, .05, .06, false)
		fwaChimney(m, P, -.24, -.2, hw, hw+.32)
		m.SetMat(MatPlank)
		m.Face(P.roof, f.P(-.11, .0, .17), f.P(.01, .0, .17), f.P(.01, .06, .145), f.P(-.11, .06, .145))
		for _, e := range []float64{-.105, .005} {
			fwaBeam(m, f.P(e, .0, .12), f.P(e, .055, .145), .004, P.timber)
		}
		if age >= 1 {
			fwaWell(m, P, .3, -.06)
		}
		if age >= 3 {
			fwaTower(m, P, -.37, .33, 0, .065, .26, 8, 1)
		}
		m.SetMat(MatThatch)
		m.Lathe(.33, .32, .036, .13, [][2]float64{{0, .08}, {.5, .075}, {1, .01}}, 7, hexc(0xc9a94e), true)
		m.Lathe(.14, .37, .036, .1, [][2]float64{{0, .06}, {.5, .055}, {1, .01}}, 7, hexc(0xbd9c46), true)
		fwaBarrel(m, P, .34, -.3, .036, .04, .09)
		fwaFence(m, P, v3(-.42, .42, .036), v3(.42, .42, .036), .07)
		if age >= 2 {
			fwaFlag(m, P, .2, -.04, .5, .09)
		}
	case BBarracks, BSpecB:
		exu := .24 + .02*fa
		fwaHall(m, P, -.03, 0, .52, .5, .036, exu, .24, 0, 0, 0b1010)
		for _, sx := range []float64{-1, 1} {
			for _, sy := range []float64{-1, 1} {
				x, y := -.03+sx*.3, sy*.3
				fwaTower(m, P, x, y, 0, .085, exu+.08+.03*fa, 8, ternI(age >= 2, 2, 1))
			}
		}
		f, _ := fwaFaceF(-.03, 0, .52, .5, .036, 0)
		fwaDoor(m, P, f, 0, 0, .13, .18)
		fwaBanner(m, P, f, -.13, exu*.95, .05, .13)
		fwaBanner(m, P, f, .13, exu*.95, .05, .13)
		fwaSteps(m, P, .24, 0, .2, .036, 2)
		m.SetMat(MatPlank)
		fwaBeam(m, v3(.4, -.12, .036), v3(.4, .12, .036), .008, P.timber)
		fwaBeam(m, v3(.4, -.12, .12), v3(.4, .12, .12), .006, P.timber)
		for i := -1; i <= 1; i++ {
			fwaBeam(m, v3(.42, float64(i)*.07, .036), v3(.39, float64(i)*.07, .2), .004, P.wood)
			m.SetMat(MatMetal)
			xpcSpike(m, v3(.39, float64(i)*.07, .2), v3(.384, float64(i)*.07, .245), .008, hexc(0xb8bec8))
			m.SetMat(MatPlank)
		}
		if k == BBarracks && age >= 3 {
			fwaTower(m, P, -.12, 0, exu, .07, .16, 8, 1)
		}
		if k == BSpecB {
			fwaTower(m, P, -.08, 0, exu, .1, .22, 8, 1)
			for i, col := range []RGB{hexc(0x8a5ad0), hexc(0xd0a040), hexc(0x40a070)} {
				y := float64(i-1) * .3
				fwaFlag(m, RGBTeam(P, col), .44, y*.9, .036, .22)
			}
		} else if age >= 2 {
			fwaFlag(m, P, -.03, 0, .036+exu+.24, .1)
		}
	case BTower, BDefInf, BDefVeh, BDefAir:
		dwcaATowerYard(m, P, .45)
		fwaATower(m, P, k)
	case BLumber:
		fwaHall(m, P, -.12, -.06, .5, .46, .036, .2+.025*fa, .22, 0, 1, 0b0010)
		f, _ := fwaFaceF(-.12, -.06, .5, .46, .036, 0)
		fwaDoor(m, P, f, 0, 0, .15, .15)
		if age >= 2 {
			m.SetMat(MatPlank)
			for _, q := range [][2]float64{{.17, .15}, {.37, .15}, {.17, .45}, {.37, .45}} {
				fwaBeam(m, v3(q[0], q[1], .036), v3(q[0], q[1], .27), .008, P.timber)
			}
			fwaRoofGable(m, P, .27, .3, .24, .34, .27, .08, 1, P.wood)
		}
		if age >= 1 {
			fwaLamp(m, P, .42, -.08, .036, .18)
		}
		m.SetMat(MatMetal)
		for i := 0; i < 12; i++ {
			a := float64(i) / 12 * 2 * math.Pi
			c0 := v3(.26, .3+math.Cos(a)*.085, .15+math.Sin(a)*.085)
			c1 := v3(.26, .3+math.Cos(a+.3)*.105, .15+math.Sin(a+.3)*.105)
			c2 := v3(.26, .3+math.Cos(a+.52)*.085, .15+math.Sin(a+.52)*.085)
			m.Face(hexc(0xb9bfc8), v3(.26, .3, .15), c0, c1, c2)
		}
		m.SetMat(MatPlank)
		fwaBx(m, WorldFrame(), .18, .34, .14, .46, .036, .1, .004, P.wood)
		fwaBeam(m, v3(.22, .3, .1), v3(.22, .3, .17), .012, P.timber)
		m.SetMat(MatLog)
		for i := 0; i < 5; i++ {
			y := -.36 + float64(i%3)*.055 + float64(i/3)*.028
			z := .062 + float64(i/3)*.048
			m.LatheAxis(v3(.16, y, z), v3(1, 0, 0), .28, [][2]float64{{0, .026}, {1, .026}}, 7, hexc(0x8a6238), true)
		}
		m.SetMat(MatMetal)
		fwaBeam(m, v3(.4, -.2, .036), v3(.42, -.16, .15), .005, P.timber)
		fwaBx(m, WorldFrame(), .4, .44, -.17, -.155, .12, .16, .002, hexc(0xb0b6c0))
	case BMining:
		fwaHall(m, P, -.1, 0, .5, .56, .036, .22+.02*fa, .2, 1, 0, 0b0010)
		f, _ := fwaFaceF(-.1, 0, .5, .56, .036, 0)
		fwaDoor(m, P, f, 0, 0, .16, .17)
		if age >= 2 {
			m.SetMat(MatPlank)
			for _, s := range []float64{-1, 1} {
				fwaBeam(m, v3(.2, s*.1, .036), v3(.3, s*.02, .42), .009, P.timber)
				fwaBeam(m, v3(.42, s*.1, .036), v3(.3, s*.02, .42), .009, P.timber)
			}
			m.SetMat(MatMetal)
			m.Wheel(Frame{v3(.3, 0, .42), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, v3(0, 0, 0), .07, .012, 10, P.iron, P.trim)
			fwaBeam(m, v3(.37, 0, .42), v3(.37, 0, .16), .0025, P.iron)
		}
		if age >= 1 {
			fwaLamp(m, P, .2, -.2, .036, .18)
		}
		m.SetMat(MatMetal)
		for _, s := range []float64{-1, 1} {
			fwaBeam(m, v3(.16, s*.035, .04), v3(.47, s*.035, .04), .004, P.iron)
		}
		m.SetMat(MatPlank)
		for i := 0; i < 5; i++ {
			fwaBeam(m, v3(.19+float64(i)*.06, -.055, .037), v3(.19+float64(i)*.06, .055, .037), .004, P.timber)
		}
		m.Extrude(Frame{v3(.36, 0, .06), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-.05, 0}, {.05, 0}, {.065, .06}, {-.065, .06}}, -.045, .045, .004, P.wood, P.wood.Scale(1.1))
		m.SetMat(MatRock)
		m.Lathe(.36, 0, .11, .04, [][2]float64{{0, .05}, {.6, .035}, {1, 0}}, 6, hexc(0xc8a844), false)
		for _, s := range []float64{-1, 1} {
			m.SetMat(MatMetal)
			m.LatheAxis(v3(.33, s*.05, .055), v3(0, s, 0), .008, [][2]float64{{0, .018}, {1, .018}}, 8, P.iron, true)
			m.LatheAxis(v3(.39, s*.05, .055), v3(0, s, 0), .008, [][2]float64{{0, .018}, {1, .018}}, 8, P.iron, true)
		}
		m.SetMat(MatRock)
		for i, q := range [][3]float64{{.3, .32, .06}, {.38, .36, .045}, {.27, -.34, .05}, {.36, -.3, .07}} {
			m.Lathe(q[0], q[1], .036, q[2]*1.3, [][2]float64{{0, q[2]}, {.5, q[2] * .8}, {1, q[2] * .2}}, 5+i%2, ternRGB(i%2 == 0, hexc(0x8a8478), hexc(0xb89a48)), true)
		}
	case BMill:
		mh := .5 + .03*fa
		m.SetMat(MatStone)
		m.Lathe(-.05, 0, .036, mh, [][2]float64{{0, .23}, {.1, .21}, {1, .14}}, 8, P.stone, true)
		fwaRingCourses(m, P, -.05, 0, .07, .036+mh, .2, 8)
		m.SetMat(MatCut)
		m.Lathe(-.05, 0, .32, .016, [][2]float64{{0, .178}, {1, .178}}, 8, P.stoneL, true)
		fwaCone(m, P, -.05, 0, .036+mh, .16, .2, 8)
		if age >= 1 {
			m.SetMat(MatPlank)
			m.Lathe(-.05, 0, .3, .014, [][2]float64{{0, .17}, {1, .25}}, 8, P.wood, true)
			for i := 0; i < 8; i++ {
				a := float64(i) / 8 * 2 * math.Pi
				fwaBeam(m, v3(-.05+math.Cos(a)*.24, math.Sin(a)*.24, .314), v3(-.05+math.Cos(a)*.24, math.Sin(a)*.24, .36), .004, P.timber)
			}
			m.Lathe(-.05, 0, .356, .008, [][2]float64{{0, .245}, {1, .245}}, 8, P.timber, false)
		}
		if age >= 2 {
			fwaHall(m, P, -.1, -.33, .3, .2, .036, .14, .1, 0, 1, 0)
		}
		f := Frame{v3(.155, 0, .036), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
		fwaDoor(m, P, f, 0, 0, .09, .14)
		fwaWin(m, P, f.At(0, -.03, 0), 0, .26, .04, .06, true)
		hub := v3(.11, 0, .5+.03*fa)
		m.SetMat(MatPlank)
		fwaBeam(m, v3(.0, 0, hub.Z), hub.Add(v3(.05, 0, 0)), .014, P.timber)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + .5
			d := v3(0, math.Cos(a), math.Sin(a))
			s := v3(0, -math.Sin(a), math.Cos(a))
			o := hub.Add(v3(.05, 0, 0))
			fwaBeam(m, o, o.Add(d.Mul(.36)), .007, P.timber)
			m.SetMat(MatCloth)
			m.Face(hexc(0xe8dfc6), o.Add(d.Mul(.08)), o.Add(d.Mul(.35)), o.Add(d.Mul(.35)).Add(s.Mul(.075)), o.Add(d.Mul(.08)).Add(s.Mul(.075)))
			m.SetMat(MatPlank)
			for j := 1; j < 4; j++ {
				q := o.Add(d.Mul(.08 + .09*float64(j))).Add(v3(.002, 0, 0))
				fwaBeam(m, q, q.Add(s.Mul(.075)), .003, P.timber)
			}
		}
		for i := 0; i < 3; i++ {
			m.SetMat(MatCloth)
			m.Lathe(.3, -.3+float64(i)*.07, .036, .07, [][2]float64{{0, .03}, {.6, .034}, {1, .012}}, 6, hexc(0xd8c9a0), true)
		}
		fwaBarrel(m, P, .28, .3, .036, .045, .1)
	case BFarm:
		m.SetMat(MatGround)
		fwaBx(m, WorldFrame(), -.46, .46, -.46, .46, .03, .05, .004, hexc(0x6a4a30))
		for i := 0; i < 9; i++ {
			y := -.4 + float64(i)*.1
			m.SetMat(MatGround)
			fwaBx(m, WorldFrame(), -.42, .42, y-.03, y+.03, .05, .066, .01, hexc(0x7a5636))
			m.SetMat(MatLeaf)
			for j := 0; j < 8; j++ {
				x := -.37 + float64(j)*.105
				g := hexc(0xc9ae48)
				if (i+j)%3 == 0 {
					g = hexc(0x8aa040)
				}
				m.Lathe(x, y, .066, .05+.008*float64(age), [][2]float64{{0, .012}, {.6, .016}, {1, 0}}, 4, g, false)
			}
		}
		for _, q := range [][4]float64{{-.47, -.47, .47, -.47}, {.47, -.47, .47, .47}, {.47, .47, -.47, .47}, {-.47, .47, -.47, -.47}} {
			fwaFence(m, P, v3(q[0], q[1], .03), v3(q[2], q[3], .03), .07)
		}
		if age >= 2 {
			fwaHall(m, P, -.33, -.33, .18, .16, .03, .1, .08, 0, 2, 0)
		}
		if age >= 3 {
			fwaWell(m, P, .32, .32)
		}
		m.SetMat(MatPlank)
		fwaBeam(m, v3(0, 0, .05), v3(0, 0, .24), .006, P.timber)
		fwaBeam(m, v3(0, -.07, .19), v3(0, .07, .19), .005, P.timber)
		m.SetMat(MatCloth)
		fwaBx(m, WorldFrame(), -.012, .012, -.035, .035, .13, .2, .004, P.team)
		m.SetMat(MatThatch)
		m.Lathe(0, 0, .2, .05, [][2]float64{{0, .02}, {.5, .024}, {1, .008}}, 6, hexc(0xd6b85a), true)
		m.Lathe(0, 0, .235, .03, [][2]float64{{0, .045}, {1, .004}}, 6, hexc(0x8a6a3a), true)
	case BDock:
		fwaHall(m, P, -.2, -.14, .44, .5, .036, .2, .2, 1, 1, 0b0001)
		f, _ := fwaFaceF(-.2, -.14, .44, .5, .036, 0)
		fwaDoor(m, P, f, 0, 0, .14, .15)
		m.SetMat(MatPlank)
		fwaBx(m, WorldFrame(), .04, .47, -.42, .2, .06, .08, .003, P.wood)
		fwaBx(m, WorldFrame(), -.44, .47, .2, .44, .06, .08, .003, P.wood.Scale(.95))
		for i := 0; i < 6; i++ {
			x := .08 + float64(i%3)*.18
			y := -.4 + float64(i/3)*.58
			m.SetMat(MatLog)
			m.Lathe(x, y, 0, .12, [][2]float64{{0, .02}, {1, .018}}, 6, P.timber, true)
		}
		for i := 0; i < 4; i++ {
			m.Lathe(-.4+float64(i)*.28, .44, 0, .13, [][2]float64{{0, .02}, {1, .018}}, 6, P.timber, true)
		}
		m.SetMat(MatPlank)
		fwaBeam(m, v3(.34, .3, .08), v3(.34, .3, .42), .012, P.timber)
		fwaBeam(m, v3(.34, .3, .4), v3(.34, -.02, .5), .009, P.timber)
		fwaBeam(m, v3(.34, .3, .2), v3(.34, .1, .44), .006, P.timber)
		m.SetMat(MatMetal)
		fwaBeam(m, v3(.34, -.02, .5), v3(.34, -.02, .26), .0025, P.iron)
		fwaCrate(m, P, .34, -.02, .2, .03)
		fwaBarrel(m, P, .14, .3, .08, .035, .08)
		fwaCrate(m, P, .2, -.3, .08, .04)
		fwaFlag(m, P, -.2, -.14, .44+.03*fa, .1)
		if age >= 1 {
			fwaLamp(m, P, .44, -.4, .08, .16)
		}
		if age >= 2 {
			fwaTower(m, P, -.36, .33, .06, .065, .26+.04*fa, 8, 1)
			m.SetMat(MatFlat)
			m.GlowDot(P.glow, v3(-.36, .33, .42+.04*fa), .025)
		}
	case BStable:
		fwaHall(m, P, -.14, 0, .4, .8, .036, .2, .22, 1, 1, 0b0100)
		f, _ := fwaFaceF(-.14, 0, .4, .8, .036, 0)
		if age >= 2 {
			m.SetMat(MatPlank)
			fwaBx(m, WorldFrame(), -.19, -.09, -.05, .05, .42, .5, .004, P.wood)
			m.SetMat(MatFlat)
			for _, d := range []int{0, 1} {
				g, _ := fwaFaceF(-.14, 0, .1, .1, .44, d)
				fwaBx(m, g, -.03, .03, -.002, .003, 0, .045, 0, P.dark)
			}
			fwaPyr(m, P, -.14, 0, .5, .065, .07)
			if age >= 3 {
				fwaFinial(m, P, v3(-.14, 0, .57), .05)
			}
		}
		for i := -1; i <= 1; i++ {
			u := float64(i) * .24
			m.SetMat(MatFlat)
			fwaBx(m, f, u-.07, u+.07, -.004, .006, .0, .15, 0, P.dark)
			m.SetMat(MatPlank)
			fwaBx(m, f, u-.07, u+.07, .006, .016, 0, .075, .002, P.wood)
			fwaBx(m, f, u-.085, u-.07, -.002, .02, 0, .17, .003, P.timber)
			fwaBx(m, f, u+.07, u+.085, -.002, .02, 0, .17, .003, P.timber)
			fwaBx(m, f, u-.09, u+.09, -.002, .02, .15, .17, .003, P.timber)
			m.SetMat(MatFur)
			m.Extrude(Frame{f.P(u, .01, .1), f.Y, f.X, f.Z}, [][2]float64{{0, -.02}, {.05, -.035}, {.075, -.02}, {.06, .005}, {.02, .035}, {0, .03}}, -.012, .012, .004, hexc(0x7a5234), hexc(0x8a6240))
		}
		for _, q := range [][4]float64{{.1, -.44, .44, -.44}, {.44, -.44, .44, .44}, {.44, .44, .1, .44}} {
			fwaFence(m, P, v3(q[0], q[1], .036), v3(q[2], q[3], .036), .09)
		}
		m.SetMat(MatThatch)
		m.Lathe(.3, .3, .036, .1, [][2]float64{{0, .07}, {.6, .06}, {1, .01}}, 7, hexc(0xc9a94e), true)
		m.SetMat(MatPlank)
		fwaBx(m, WorldFrame(), .22, .36, -.36, -.28, .036, .08, .004, P.wood)
		m.SetMat(MatFlat)
		m.Face(hexc(0x4a7ab0), v3(.23, -.35, .078), v3(.35, -.35, .078), v3(.35, -.29, .078), v3(.23, -.29, .078))
	case BBlacksmith:
		fwaHall(m, P, -.1, -.04, .54, .56, .036, .22, .22, 0, 0, 0b1010)
		f, _ := fwaFaceF(-.1, -.04, .54, .56, .036, 0)
		fwaDoor(m, P, f, -.12, 0, .1, .15)
		m.SetMat(MatFlat)
		fwaBx(m, f, .04, .2, -.004, .006, .03, .13, 0, P.dark)
		m.Glow(hexc(0xff8a30), f.P(.06, .007, .04), f.P(.18, .007, .04), f.P(.18, .007, .1), f.P(.12, .007, .12), f.P(.06, .007, .1))
		m.SetMat(MatStone)
		fwaBx(m, WorldFrame(), -.3, -.16, .1, .26, .2, .62, .006, P.stoneD)
		m.SetMat(MatCut)
		fwaBx(m, WorldFrame(), -.31, -.15, .09, .27, .62, .645, .004, P.stoneL)
		m.GlowDot(hexc(0xff9a40), v3(-.23, .18, .65), .03)
		if age >= 2 {
			m.SetMat(MatPlank)
			for _, q := range [][2]float64{{.42, .06}, {.42, .28}} {
				fwaBeam(m, v3(q[0], q[1], .036), v3(q[0], q[1], .2), .007, P.timber)
			}
			m.SetMat(MatSlate)
			m.Face(P.roof, v3(.17, .04, .26), v3(.17, .3, .26), v3(.45, .3, .2), v3(.45, .04, .2))
			m.Face(P.roofD, v3(.45, .04, .2), v3(.45, .3, .2), v3(.45, .3, .19), v3(.45, .04, .19))
		}
		if age >= 3 {
			fwaChimney(m, P, .05, -.24, .26, .5)
		}
		m.SetMat(MatMetal)
		m.Extrude(Frame{v3(.34, .16, .036), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-.03, 0}, {.03, 0}, {.018, .025}, {.018, .045}, {.06, .055}, {.06, .075}, {-.05, .075}, {-.05, .055}, {-.018, .045}, {-.018, .025}}, -.02, .02, .004, hexc(0x4a4d55), hexc(0x6a6d75))
		m.SetMat(MatLog)
		m.Lathe(.34, .16, .0, .04, [][2]float64{{0, .045}, {1, .045}}, 7, P.timber, true)
		fwaBarrel(m, P, .36, -.02, .036, .04, .08)
		m.SetMat(MatMetal)
		for i := 0; i < 3; i++ {
			y := -.36 + float64(i)*.05
			xpcSpike(m, v3(.2, y, .04), v3(.185, y, .2), .01, hexc(0xc0c6d0))
			fwaBeam(m, v3(.2, y-.018, .05), v3(.2, y+.018, .05), .004, P.trim)
		}
		fwaBx(m, WorldFrame(), .19, .21, -.42, -.2, .02, .036, .003, P.timber)
	case BMarket:
		fwaHall(m, P, -.18, 0, .36, .7, .036, .22, .22, 1, 1, 0b0100)
		f, _ := fwaFaceF(-.18, 0, .36, .7, .036, 0)
		fwaDoor(m, P, f, 0, 0, .1, .15)
		for i, s := range []float64{-1, 1} {
			y := s * .26
			col := P.team
			if i == 1 {
				col = hexc(0xd8c090)
			}
			m.SetMat(MatPlank)
			for _, dx := range []float64{.04, .34} {
				for _, dy := range []float64{-.11, .11} {
					fwaBeam(m, v3(dx, y+dy, .036), v3(dx, y+dy, .2+ternF(dx < .1, .05, 0)), .006, P.timber)
				}
			}
			fwaBx(m, WorldFrame(), .08, .34, y-.1, y+.1, .036, .09, .004, P.wood)
			m.SetMat(MatCloth)
			for j := 0; j < 4; j++ {
				y0, y1 := y-.12+float64(j)*.06, y-.12+float64(j+1)*.06
				m.Face(ternRGB(j%2 == 0, col, hexc(0xf0e8d0)), v3(.03, y0, .255), v3(.03, y1, .255), v3(.36, y1, .2), v3(.36, y0, .2))
				m.Face(ternRGB(j%2 == 0, col, hexc(0xf0e8d0)).Scale(.85), v3(.36, y0, .2), v3(.36, y1, .2), v3(.36, (y0+y1)/2, .17))
			}
			for j := 0; j < 3; j++ {
				m.SetMat(MatFlat)
				m.Lathe(.14+float64(j)*.08, y, .09, .03, [][2]float64{{0, .026}, {1, .008}}, 6, []RGB{hexc(0xc04030), hexc(0xd0a030), hexc(0x60a040)}[(j+i)%3], true)
			}
		}
		fwaBarrel(m, P, .2, 0, .036, .04, .09)
		fwaCrate(m, P, .3, .02, .036, .035)
		if age >= 2 {
			fwaLamp(m, P, .42, 0, .036, .2)
		}
		if age >= 3 {
			m.SetMat(MatPlaster)
			fwaBx(m, WorldFrame(), -.24, -.12, -.06, .06, .4, .5, .004, P.plaster)
			fwaTimber(m, P, -.18, 0, .12, .12, .4, .5)
			m.SetMat(MatMetal)
			m.LatheAxis(v3(-.115, 0, .45), v3(1, 0, 0), .006, [][2]float64{{0, .032}, {1, .03}}, 10, P.trim, true)
			fwaPyr(m, P, -.18, 0, .5, .075, .1)
		}
	case BMonastery:
		m.SetMat(MatStone)
		m.Lathe(0, 0, .036, .26, [][2]float64{{0, .36}, {.12, .33}, {1, .29}}, 10, P.stone, true)
		fwaRingCourses(m, P, 0, 0, .07, .296, .31, 10)
		if age >= 1 {
			na := ternI(age >= 3, 6, 4)
			for i := 0; i < na; i++ {
				a := (float64(i) + .5) / float64(na) * 2 * math.Pi
				if math.Cos(a) > .9 {
					continue
				}
				fwaTower(m, P, math.Cos(a)*.36, math.Sin(a)*.36, 0, .045, .3+.03*fa, 6, 1)
			}
		}
		m.SetMat(MatCut)
		m.Lathe(0, 0, .296, .03, [][2]float64{{0, .31}, {1, .31}}, 10, P.stoneL, true)
		m.SetMat(MatStone)
		m.Lathe(0, 0, .326, .16, [][2]float64{{0, .22}, {1, .2}}, 10, P.stone.Scale(1.04), true)
		m.SetMat(MatSlate)
		m.Lathe(0, 0, .486, .16, [][2]float64{{0, .23}, {.3, .2}, {.7, .12}, {1, .03}}, 10, P.roof, true)
		for i := 0; i < 10; i++ {
			a := (float64(i) + .5) / 10 * 2 * math.Pi
			m.SetMat(MatCut)
			fwaBeam(m, v3(math.Cos(a)*.35, math.Sin(a)*.35, .036), v3(math.Cos(a)*.3, math.Sin(a)*.3, .3), .016, P.stoneL)
		}
		f := Frame{v3(.345, 0, .036), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
		fwaDoor(m, P, f, 0, 0, .1, .17)
		for i := 1; i < 5; i++ {
			a := float64(i) / 5 * 2 * math.Pi
			g := Frame{v3(math.Cos(a)*.21, math.Sin(a)*.21, .326), v3(-math.Sin(a), math.Cos(a), 0), v3(math.Cos(a), math.Sin(a), 0), v3(0, 0, 1)}
			fwaWin(m, P, g, 0, .04, .04, .08, true)
		}
		m.SetMat(MatMetal)
		fwaBeam(m, v3(0, 0, .64), v3(0, 0, .86), .008, P.trim)
		m.Torus(v3(0, 0, .8), v3(.3, .2, 1), .13, .006, 14, 4, P.trim)
		m.Torus(v3(0, 0, .8), v3(1, .3, .3), .1, .005, 12, 4, P.trim)
		m.SetMat(MatCrystal)
		m.Sphere(0, 0, .8, .05, 8, P.glow.Mix(hexc(0x80c0ff), .7))
		for i, q := range [][3]float64{{.13, 0, .8}, {-.07, .1, .84}, {-.05, -.1, .75}, {.02, .12, .74}, {.08, -.09, .86}}[:3+min(age, 2)] {
			m.Sphere(q[0], q[1], q[2], .022+.006*float64(i%2), 6, []RGB{hexc(0xb080ff), hexc(0x70d0ff), hexc(0xffd070), hexc(0xff90b0), hexc(0x90ffb0)}[i])
			m.GlowDot(hexc(0xc0e0ff), v3(q[0], q[1], q[2]+.03), .008)
		}
	case BUniversity:
		fwaHall(m, P, -.06, 0, .6, .7, .036, .26, .2, 1, 0, 0b1010)
		f, _ := fwaFaceF(-.06, 0, .6, .7, .036, 0)
		fwaDoor(m, P, f, 0, 0, .12, .18)
		m.SetMat(MatCut)
		for i := -2; i <= 2; i++ {
			if i == 0 {
				continue
			}
			m.Lathe(.3, float64(i)*.1, .036, .22, [][2]float64{{0, .022}, {.06, .017}, {.94, .015}, {1, .022}}, 8, P.stoneL, true)
		}
		fwaBx(m, WorldFrame(), .24, .34, -.26, .26, .256, .285, .004, P.stoneL)
		m.Extrude(Frame{v3(.3, 0, .285), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-.26, 0}, {.26, 0}, {0, .08}}, -.04, .04, .004, P.stoneL, P.stone)
		fwaSteps(m, P, .34, 0, .5, .036, 2)
		m.SetMat(MatStone)
		m.Lathe(-.12, 0, .3, .2, [][2]float64{{0, .15}, {1, .14}}, 8, P.stone, true)
		m.SetMat(MatMetal)
		m.Lathe(-.12, 0, .5, .11, [][2]float64{{0, .15}, {.4, .13}, {.8, .07}, {1, 0}}, 8, hexc(0x6a9a8a), false)
		m.LatheAxis(v3(-.1, 0, .56), v3(.6, .3, .7), .16, [][2]float64{{0, .022}, {.8, .018}, {.82, .026}, {1, .026}}, 8, P.trim, true)
		fwaBanner(m, P, f, -.2, .24, .05, .12)
		fwaBanner(m, P, f, .2, .24, .05, .12)
		if age >= 2 {
			m.SetMat(MatMetal)
			m.Lathe(-.12, 0, .5, .008, [][2]float64{{0, .155}, {1, .155}}, 8, P.trim, false)
			for i := 0; i < 8; i++ {
				a := (float64(i) + .5) / 8 * 2 * math.Pi
				g := Frame{v3(-.12+math.Cos(a)*.142, math.Sin(a)*.142, .3), v3(-math.Sin(a), math.Cos(a), 0), v3(math.Cos(a), math.Sin(a), 0), v3(0, 0, 1)}
				fwaWin(m, P, g, 0, .07, .03, .06, true)
			}
		}
		if age >= 3 {
			fwaHall(m, P, -.32, .3, .24, .24, .036, .2, .14, 0, 1, 0b0010)
		}
	case BSiege:
		fwaHall(m, P, -.12, 0, .5, .74, .036, .24, .22, 1, 1, 0b0100)
		f, _ := fwaFaceF(-.12, 0, .5, .74, .036, 0)
		m.SetMat(MatFlat)
		fwaBx(m, f, -.13, .13, -.004, .006, 0, .19, 0, P.dark)
		m.SetMat(MatPlank)
		fwaBx(m, f, -.15, -.13, -.002, .02, 0, .21, .003, P.timber)
		fwaBx(m, f, .13, .15, -.002, .02, 0, .21, .003, P.timber)
		fwaBx(m, f, -.16, .16, -.002, .02, .19, .215, .003, P.timber)
		m.SetMat(MatMetal)
		for i, q := range [][3]float64{{-.27, .1, .075}, {.27, .12, .06}, {.22, .2, .04}} {
			c := f.P(q[0], .012, q[1])
			for j := 0; j < 8; j++ {
				a := float64(j)/8*2*math.Pi + float64(i)
				d := f.X.Mul(math.Cos(a)).Add(f.Z.Mul(math.Sin(a)))
				fwaBeam(m, c.Add(d.Mul(q[2]*.7)), c.Add(d.Mul(q[2]*1.12)), q[2]*.14, P.iron)
			}
			m.LatheAxis(c, f.Y, .014, [][2]float64{{0, q[2]}, {1, q[2]}}, 10, hexc(0x8a8d95), true)
			m.LatheAxis(c, f.Y, .02, [][2]float64{{0, q[2] * .3}, {1, q[2] * .25}}, 6, P.trim, true)
		}
		m.SetMat(MatMetal)
		m.Lathe(-.3, -.26, .3, .36, [][2]float64{{0, .05}, {.85, .04}, {.88, .052}, {1, .052}}, 8, P.iron, true)
		m.Lathe(-.3, -.26, .5, .012, [][2]float64{{0, .046}, {1, .046}}, 8, P.trim, false)
		m.SetMat(MatPlank)
		m.Extrude(Frame{v3(.32, -.22, .08), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-.1, 0}, {.08, -.01}, {.12, .02}, {.08, .05}, {-.1, .04}}, -.035, .035, .008, P.wood, P.wood.Scale(1.1))
		fwaBeam(m, v3(.32, -.22, .12), v3(.32, -.22, .19), .005, P.iron)
		fwaBeam(m, v3(.2, -.22, .19), v3(.44, -.22, .19), .004, P.timber)
		fwaBeam(m, v3(.32, -.34, .19), v3(.32, -.1, .19), .004, P.timber)
		fwaBx(m, WorldFrame(), .22, .42, -.3, -.14, .036, .05, .003, P.timber)
		fwaCrate(m, P, .34, .3, .036, .04)
		fwaBarrel(m, P, .26, .36, .036, .035, .08)
		if age >= 2 {
			m.SetMat(MatPlank)
			fwaBeam(m, v3(.4, .12, .036), v3(.4, .12, .44), .01, P.timber)
			fwaBeam(m, v3(.4, .12, .42), v3(.3, -.18, .46), .008, P.timber)
			fwaBeam(m, v3(.4, .12, .22), v3(.36, -.0, .43), .005, P.timber)
			m.SetMat(MatMetal)
			fwaBeam(m, v3(.3, -.18, .46), v3(.3, -.18, .26), .0025, P.iron)
		}
		if age >= 3 {
			fwaLamp(m, P, .44, -.42, .036, .2)
		}
	case BCastle:
		m.SetMat(MatCut)
		for i := 0; i < 3; i++ {
			r := .44 - float64(i)*.07
			m.Lathe(0, 0, .036+float64(i)*.035, .035, [][2]float64{{0, r}, {.8, r}, {1, r - .012}}, 24, P.stoneL.Scale(.9+.05*float64(i)), true)
		}
		fwaSteps(m, P, .3, 0, .22, .14, 4)
		pwcAllyAltar(m, P)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			x, y := math.Cos(a)*.33, math.Sin(a)*.33
			m.SetMat(MatCut)
			m.Lathe(x, y, .071, .12, [][2]float64{{0, .035}, {.2, .022}, {.8, .022}, {1, .04}}, 6, P.stone, true)
			m.SetMat(MatFlat)
			m.Lathe(x, y, .19, .07, [][2]float64{{0, .03}, {.4, .022}, {1, 0}}, 5, hexc(0x80c8ff), false)
			m.GlowDot(P.glow.Mix(hexc(0xa0d8ff), .7), v3(x, y, .22), .018)
		}
		if age >= 1 {
			for i := 0; i < 5; i++ {
				a := math.Pi*.6 + float64(i)/4*math.Pi*.8
				x, y := math.Cos(a)*.4, math.Sin(a)*.4
				m.SetMat(MatCut)
				m.Lathe(x, y, .036, .3, [][2]float64{{0, .034}, {.04, .03}, {.07, .022}, {.9, .019}, {.94, .028}, {1, .032}}, 12, P.stoneL, true)
				pwcFlutes(m, x, y, .06, .3, .021, 8, P.stoneL.Scale(.8))
			}
			if age >= 2 {
				for i := 0; i < 4; i++ {
					a0, a1 := math.Pi*.6+float64(i)/4*math.Pi*.8, math.Pi*.6+float64(i+1)/4*math.Pi*.8
					m.SetMat(MatCut)
					pwcArch(m, v3(math.Cos(a0)*.4, math.Sin(a0)*.4, .336), v3(math.Cos(a1)*.4, math.Sin(a1)*.4, .336), .06, .016, P.stoneL)
				}
			}
		}
		if age >= 3 {
			m.SetMat(MatMetal)
			m.Torus(v3(0, 0, .141+.1+.47), v3(.2, 0, 1), .07, .006, 12, 4, P.trim)
		}
		if age >= 2 {
			fwaFlag(m, P, -.3, 0, .1, .26)
		}
		pwcAllyAltarAge(m, P)
	case BWonder:
		fwaAPalace(m, P)
	case BAirbase:
		fwaTower(m, P, -.05, 0, 0, .2, .46, 8, 0)
		f := Frame{v3(.155, 0, .0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
		fwaDoor(m, P, f, 0, .036, .09, .14)
		m.SetMat(MatPlank)
		m.Lathe(-.05, 0, .5, .03, [][2]float64{{0, .2}, {.5, .33}, {1, .33}}, 8, P.wood, true)
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			fwaBeam(m, v3(-.05+math.Cos(a)*.19, math.Sin(a)*.19, .38), v3(-.05+math.Cos(a)*.31, math.Sin(a)*.31, .5), .008, P.timber)
		}
		m.SetMat(MatThatch)
		m.Torus(v3(-.05, 0, .56), v3(0, 0, 1), .19, .045, 10, 5, hexc(0x8a6a3a))
		for i := 0; i < 14; i++ {
			a := float64(i) / 14 * 2 * math.Pi
			fwaBeam(m, v3(-.05+math.Cos(a)*.17, math.Sin(a)*.17, .57), v3(-.05+math.Cos(a+.5)*.27, math.Sin(a+.5)*.27, .61+.02*float64(i%3)), .005, hexc(0x6a4a2a))
		}
		m.SetMat(MatFlat)
		for i := 0; i < 3; i++ {
			m.Lathe(-.09+float64(i)*.05, -.03+float64(i%2)*.06, .54, .06, [][2]float64{{0, .012}, {.4, .028}, {1, 0}}, 6, hexc(0xe8e0c8), false)
		}
		m.SetMat(MatPlank)
		fwaBeam(m, v3(-.3, 0, .5), v3(-.3, 0, .86), .012, P.timber)
		fwaBeam(m, v3(-.3, -.12, .8), v3(-.3, .12, .8), .009, P.timber)
		fwaFlag(m, P, -.3, 0, .86, .1)
		if age >= 2 {
			fwaTower(m, P, .28, .3, 0, .07, .3+.04*fa, 8, 0)
			m.SetMat(MatPlank)
			fwaBeam(m, v3(.28, .3, .36+.04*fa), v3(.28, .3, .5+.04*fa), .009, P.timber)
			fwaBeam(m, v3(.28, .22, .48+.04*fa), v3(.28, .38, .48+.04*fa), .007, P.timber)
		}
		if age >= 1 {
			fwaLamp(m, P, .3, -.3, 0, .2)
		}
		m.SetMat(MatMetal)
		m.Extrude(Frame{v3(.16, 0, .36), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{0, -.03}, {.05, -.02}, {.085, -.045}, {.075, 0}, {.05, .03}, {0, .04}}, -.03, .03, .01, P.trim, P.trim.Scale(1.1))
		for _, s := range []float64{-1, 1} {
			m.Face(P.trim.Scale(.9), v3(.15, s*.03, .38), v3(.13, s*.14, .46), v3(.14, s*.1, .36))
		}
	case BNursery:
		fwaHall(m, P, -.24, -.2, .36, .4, .036, .18, .2, 0, 2, 0)
		f, _ := fwaFaceF(-.24, -.2, .36, .4, .036, 0)
		fwaDoor(m, P, f, 0, 0, .12, .14)
		for _, q := range [][4]float64{{-.02, -.44, .44, -.44}, {.44, -.44, .44, .44}, {.44, .44, -.44, .44}, {-.44, .44, -.44, .04}} {
			fwaFence(m, P, v3(q[0], q[1], .036), v3(q[2], q[3], .036), .09)
		}
		m.SetMat(MatPlank)
		fwaBx(m, WorldFrame(), .1, .34, .26, .34, .036, .085, .004, P.wood)
		m.SetMat(MatThatch)
		fwaBx(m, WorldFrame(), .11, .33, .27, .33, .08, .092, .003, hexc(0xc9a94e))
		m.Lathe(-.26, .26, .036, .13, [][2]float64{{0, .09}, {.5, .08}, {1, .01}}, 7, hexc(0xc9a94e), true)
		m.Lathe(.3, -.26, .036, .09, [][2]float64{{0, .06}, {.5, .055}, {1, .01}}, 7, hexc(0xbd9c46), true)
		if age >= 2 {
			fwaWell(m, P, .3, .02)
		}
		if age >= 1 {
			fwaLamp(m, P, -.02, -.0, .036, .18)
		}
	case BSpecA:
		fwaHall(m, P, -.08, 0, .5, .64, .036, .3, .24, 1, 1, 0b1011)
		f, _ := fwaFaceF(-.08, 0, .5, .64, .036, 0)
		fwaDoor(m, P, f, -.06, 0, .1, .15)
		fwaTower(m, P, .12, -.3, 0, .1, .4, 8, 1)
		fwaChimney(m, P, -.22, .2, .3, .66)
		m.SetMat(MatPlank)
		fwaBeam(m, f.P(.16, 0, .26), f.P(.16, .12, .26), .006, P.timber)
		fwaBx(m, f, .15, .17, .04, .12, .17, .245, .003, P.wood)
		m.SetMat(MatFlat)
		m.Face(P.trim, f.P(.172, .06, .19), f.P(.172, .1, .19), f.P(.172, .105, .225), f.P(.172, .055, .225))
		for i := 0; i < 3; i++ {
			fwaBarrel(m, P, .28, .12+float64(i)*.09, .036, .04, .09)
		}
		m.SetMat(MatPlank)
		fwaBx(m, WorldFrame(), .28, .42, -.12, .02, .09, .1, .003, P.wood)
		for _, q := range [][2]float64{{.3, -.1}, {.4, -.1}, {.3, 0}, {.4, 0}} {
			fwaBeam(m, v3(q[0], q[1], .036), v3(q[0], q[1], .09), .005, P.timber)
		}
		m.SetMat(MatFlat)
		m.Lathe(.35, -.05, .1, .025, [][2]float64{{0, .01}, {1, .012}}, 6, P.trim, true)
		if age >= 1 {
			fwaLamp(m, P, .2, -.3, .036, .2)
		}
		if age >= 2 {
			m.SetMat(MatPlank)
			fwaBx(m, f, -.2, .08, 0, .07, .2, .214, .003, P.wood)
			for u := -.19; u < .09; u += .045 {
				fwaBeam(m, f.P(u, .065, .214), f.P(u, .065, .25), .0035, P.timber)
			}
			fwaBeam(m, f.P(-.2, .065, .25), f.P(.08, .065, .25), .004, P.timber)
			for _, u := range []float64{-.19, .07} {
				fwaBeam(m, f.P(u, .06, 0), f.P(u, .06, .2), .006, P.timber)
			}
		}
	case BTech:
		fwaHall(m, P, -.1, 0, .5, .6, .036, .28, .22, 1, 0, 0b1010)
		f, _ := fwaFaceF(-.1, 0, .5, .6, .036, 0)
		fwaDoor(m, P, f, 0, 0, .12, .18)
		for _, s := range []float64{-1, 1} {
			fwaTower(m, P, .12, s*.3, 0, .085, .44, 8, 2)
			fwaBanner(m, P, f, s*.15, .27, .05, .13)
		}
		fwaSteps(m, P, .15, 0, .22, .036, 2)
		if age >= 3 {
			fwaTower(m, P, -.2, 0, .3, .07, .2, 8, 1)
		}
		m.SetMat(MatThatch)
		for _, s := range []float64{-1, 1} {
			m.LatheAxis(v3(.4, s*.14, .14), v3(-1, 0, .2), .02, [][2]float64{{0, .05}, {1, .05}}, 8, hexc(0xd8c890), true)
			m.SetMat(MatFlat)
			m.LatheAxis(v3(.398, s*.14, .14), v3(-1, 0, .2), .004, [][2]float64{{0, .03}, {1, .03}}, 8, P.red, true)
			m.SetMat(MatPlank)
			fwaBeam(m, v3(.41, s*.14, .036), v3(.4, s*.14, .12), .006, P.timber)
			m.SetMat(MatThatch)
		}
	case BShieldGen:
		dwcaATowerYard(m, P, .45)
		m.SetMat(MatCut)
		m.Lathe(0, 0, .036, .1, [][2]float64{{0, .36}, {.7, .3}, {1, .28}}, 8, P.stone, true)
		m.Lathe(0, 0, .136, .05, [][2]float64{{0, .2}, {1, .17}}, 8, P.stoneL, true)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			x, y := math.Cos(a)*.26, math.Sin(a)*.26
			m.SetMat(MatCut)
			m.Lathe(x, y, .1, .36, [][2]float64{{0, .045}, {.1, .032}, {.9, .028}, {1, .04}}, 6, P.stoneL, true)
			m.SetMat(MatMetal)
			fwaSpike(m, v3(x, y, .46), v3(x*.45, y*.45, .66), v3(x*.2, y*.2, .08), .016, P.trim)
			m.SetMat(MatCrystal)
			m.Lathe(x, y, .47, .07, [][2]float64{{0, 0}, {.4, .018}, {1, 0}}, 4, P.glow.Mix(hexc(0x80c0ff), .7), false)
		}
		m.SetMat(MatCrystal)
		m.Lathe(0, 0, .26, .36, [][2]float64{{0, 0}, {.3, .09}, {.6, .075}, {1, 0}}, 6, hexc(0x78b8ff), false)
		m.GlowDot(hexc(0xc0e4ff), v3(0, 0, .5), .05)
		m.SetMat(MatMetal)
		m.Torus(v3(0, 0, .4), v3(0, 0, 1), .13, .008, 12, 4, P.trim)
		for i := 0; i < age; i++ {
			m.Torus(v3(0, 0, .3+.08*float64(i)), v3(.2*float64(i-1), .15, 1), .2+.02*float64(i), .005, 14, 4, P.trim.Mix(hexc(0x80c0ff), .3))
		}
		fwaRingCourses(m, P, 0, 0, .036, .136, .31, 8)
	case BPowerGen:
		dwcaATowerYard(m, P, .4)
		fwaTower(m, P, 0, 0, 0, .15, .5, 8, 0)
		f := Frame{v3(.15, 0, .036), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
		fwaDoor(m, P, f, 0, 0, .08, .13)
		m.SetMat(MatMetal)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			fwaSpike(m, v3(math.Cos(a)*.12, math.Sin(a)*.12, .52), v3(math.Cos(a)*.06, math.Sin(a)*.06, .74), v3(math.Cos(a)*.07, math.Sin(a)*.07, 0), .014, P.trim)
		}
		m.SetMat(MatCrystal)
		m.Lathe(0, 0, .58, .22, [][2]float64{{0, 0}, {.35, .06 + .008*fa}, {1, 0}}, 6, hexc(0x9a80ff), false)
		m.GlowDot(hexc(0xd0c0ff), v3(0, 0, .68), .04)
		for i := 0; i < age*2; i++ {
			a := float64(i) / float64(age*2) * 2 * math.Pi
			m.Lathe(math.Cos(a)*.13, math.Sin(a)*.13, .6+.03*float64(i%2), .07, [][2]float64{{0, 0}, {.4, .016}, {1, 0}}, 4, hexc(0xb8a0ff), false)
		}
		if age >= 2 {
			fwaBanner(m, P, f, 0, .4, .06, .12)
		}
	default:
		return false
	}
	return true
}

func RGBTeam(P fwaBP, col RGB) fwaBP {
	P.team = col
	return P
}

func fwaATower(m *Mesh, P fwaBP, k BKind) {
	r, h := .2, .46
	if k == BDefVeh {
		r, h = .27, .36
	}
	if k == BDefAir {
		r, h = .17, .56
	}
	h += .025 * float64(P.age)
	m.SetMat(MatStone)
	m.Lathe(0, 0, .0, h, [][2]float64{{0, r * 1.45}, {.1, r * 1.42}, {.16, r * 1.25}, {1, r * 1.12}}, 4, P.stone, true)
	m.SetMat(MatCut)
	m.Lathe(0, 0, h*.55, .016, [][2]float64{{0, r * 1.21}, {1, r * 1.21}}, 4, P.stoneL, true)
	m.SetMat(MatFlat)
	for z := h * .2; z < h-.02; z += .05 {
		t := (z/h - .16) / .84
		m.Lathe(0, 0, z, .004, [][2]float64{{0, r * (1.25 - .13*t) * 1.01}, {1, r * (1.25 - .13*t) * 1.01}}, 4, P.stoneD.Scale(.82), false)
	}
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		ca, sa := math.Cos(a), math.Sin(a)
		rr := r * 1.17 * .707
		if i == 0 && P.age >= 1 {
			for _, e := range []float64{-1, 1} {
				fwaBanner(m, P, Frame{v3(ca*rr, sa*rr, 0), v3(-sa, ca, 0), v3(ca, sa, 0), v3(0, 0, 1)}, e*r*.62, h*.86, .045, .11)
			}
		}
		g := Frame{v3(ca*rr, sa*rr, 0), v3(-sa, ca, 0), v3(ca, sa, 0), v3(0, 0, 1)}
		if i == 0 {
			fwaDoor(m, P, g.At(0, .012, .036), 0, 0, .08, .12)
		}
		fwaWin(m, P, g.At(0, -.004, 0), 0, h*.66, .03, .07, true)
	}
	z := h
	if P.age >= 3 && k != BTower && k != BDefInf {
		for i := 0; i < 4; i++ {
			a := float64(i) * math.Pi / 2
			x, y := math.Cos(a)*r*1.28, math.Sin(a)*r*1.28
			m.SetMat(MatCut)
			m.Lathe(x, y, z-.08, .1, [][2]float64{{0, .005}, {.5, .03}, {1, .032}}, 6, P.stoneL, true)
			fwaCone(m, P, x, y, z+.02, .03, .07, 6)
		}
	}
	switch k {
	case BTower, BDefInf:
		m.SetMat(MatPlank)
		m.Lathe(0, 0, z, .03, [][2]float64{{0, r * 1.1}, {1, r * 1.55}}, 4, P.timber, true)
		m.Lathe(0, 0, z+.03, .11, [][2]float64{{0, r * 1.55}, {1, r * 1.55}}, 4, P.wood, true)
		m.SetMat(MatFlat)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			ca, sa := math.Cos(a), math.Sin(a)
			rr := r * 1.55 * .707
			g := Frame{v3(ca*rr, sa*rr, z+.03), v3(-sa, ca, 0), v3(ca, sa, 0), v3(0, 0, 1)}
			fwaBx(m, g, -r*.7, r*.7, -.002, .003, .05, .09, 0, P.dark)
			m.SetMat(MatPlank)
			fwaBx(m, g, -r*1.08, r*1.08, 0, .008, 0, .014, .002, P.timber)
			fwaBx(m, g, -.008, .008, 0, .008, 0, .11, .002, P.timber)
			m.SetMat(MatFlat)
		}
		fwaCone(m, P, 0, 0, z+.14, r*1.6, r*2.2, 4)
		fwaFlag(m, P, 0, 0, z+.14+r*2.2, .1)
		if k == BDefInf {
			m.SetMat(MatPlank)
			fwaBeam(m, v3(r*1.0, 0, z+.09), v3(r*1.9, 0, z+.1), .012, P.timber)
			fwaSpike(m, v3(r*1.5, -.02, z+.1), v3(r*1.25, -.16, z+.1), v3(.05, 0, 0), .01, P.wood)
			fwaSpike(m, v3(r*1.5, .02, z+.1), v3(r*1.25, .16, z+.1), v3(.05, 0, 0), .01, P.wood)
			m.SetMat(MatMetal)
			xpcSpike(m, v3(r*1.8, 0, z+.105), v3(r*2.25, 0, z+.11), .012, hexc(0xc0c6d0))
		}
	case BDefVeh:
		m.SetMat(MatCut)
		m.Lathe(0, 0, z, .03, [][2]float64{{0, r * 1.12}, {1, r * 1.3}}, 4, P.stoneL, true)
		rr := r * 1.3 * .707
		m.Crenel(-rr, -rr, rr, rr, z+.03, .045, P.stoneL)
		m.SetMat(MatPlank)
		fwaBx(m, WorldFrame(), -.07, .09, -.06, .06, z+.03, z+.07, .006, P.wood)
		m.SetMat(MatMetal)
		m.LatheAxis(v3(-.06, 0, z+.1), v3(1, 0, .12), .36, [][2]float64{{0, .04}, {.08, .052}, {.3, .046}, {.9, .036}, {.92, .046}, {1, .046}}, 8, hexc(0x3a3d44), true)
		for _, t := range []float64{.2, .5} {
			m.LatheAxis(v3(-.06+.36*t, 0, z+.1+.043*t), v3(1, 0, .12), .014, [][2]float64{{0, .05}, {1, .05}}, 8, P.trim, false)
		}
		for i := 0; i < 3; i++ {
			m.Sphere(-.12, -.05+float64(i)*.05, z+.055, .022, 6, hexc(0x2a2d34))
		}
	case BDefAir:
		m.SetMat(MatCut)
		m.Lathe(0, 0, z, .03, [][2]float64{{0, r * 1.12}, {1, r * 1.32}}, 4, P.stoneL, true)
		m.SetMat(MatMetal)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			fwaSpike(m, v3(math.Cos(a)*r*.9, math.Sin(a)*r*.9, z+.03), v3(math.Cos(a)*r*.5, math.Sin(a)*r*.5, z+.26), v3(math.Cos(a)*.08, math.Sin(a)*.08, 0), .016, P.trim)
		}
		m.Torus(v3(0, 0, z+.2), v3(.4, 0, 1), r*.9, .006, 12, 4, P.trim)
		m.SetMat(MatCrystal)
		m.Lathe(0, 0, z+.09, .24, [][2]float64{{0, 0}, {.35, .06}, {1, 0}}, 6, hexc(0x9a80ff), false)
		m.GlowDot(hexc(0xd8c8ff), v3(0, 0, z+.2), .04)
	}
	pwc4ATowerMore(m, P, k, r, h)
}

func fwaAPalace(m *Mesh, P fwaBP) {
	m.SetMat(MatStone)
	for _, s := range []float64{-1, 1} {
		fwaBx(m, WorldFrame(), -.44, .4, s*.43-.03, s*.43+.03, 0, .2, .004, P.stone)
		m.Crenel(-.44, s*.43-.03, .4, s*.43+.03, .2, .03, P.stoneL)
	}
	fwaBx(m, WorldFrame(), -.47, -.41, -.43, .43, 0, .2, .004, P.stone)
	fwaHall(m, P, -.1, 0, .5, .56, .036, .34, .26, 0, 0, 0b1010)
	fwaHall(m, P, -.12, 0, .3, .3, .37, .24, .22, 1, 0, 0b0011)
	fwaTower(m, P, -.3, 0, .3, .1, .5, 8, 1)
	fwaFlag(m, P, -.3, 0, 1.05, .12)
	for _, s := range []float64{-1, 1} {
		fwaTower(m, P, .3, s*.2, 0, .11, .52, 8, 2)
		fwaTower(m, P, .36, s*.4, 0, .07, .3, 8, 1)
		fwaTower(m, P, -.4, s*.4, 0, .07, .34, 8, 1)
	}
	m.SetMat(MatStone)
	fwaBx(m, WorldFrame(), .25, .35, -.12, .12, .2, .4, .005, P.stone)
	m.Crenel(.25, -.12, .35, .12, .4, .03, P.stoneL)
	f := Frame{v3(.35, 0, .036), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	fwaDoor(m, P, f.At(0, -.1, 0), 0, 0, .16, .2)
	fwaBanner(m, P, f, 0, .39, .09, .15)
	fwaSteps(m, P, .36, 0, .22, .036, 3)
	g := Frame{v3(.151, 0, .5), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	m.SetMat(MatCut)
	m.LatheAxis(g.O, g.Y, .012, [][2]float64{{0, .075}, {1, .07}}, 10, P.stoneL, true)
	m.SetMat(MatFlat)
	var pts []V3
	for i := 0; i < 10; i++ {
		a := float64(i) / 10 * 2 * math.Pi
		pts = append(pts, g.P(math.Cos(a)*.055, .0125, math.Sin(a)*.055))
	}
	m.Glow(hexc(0x8fc8ff), pts...)
	for _, s := range []float64{-1, 1} {
		m.SetMat(MatMarble)
		fwaBx(m, WorldFrame(), .4, .47, s*.16-.03, s*.16+.03, 0, .07, .005, P.stoneL)
		m.SetMat(MatMetal)
		m.Extrude(Frame{v3(.435, s*.16, .07), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-.03, 0}, {.03, 0}, {.03, .03}, {.04, .065}, {.02, .085}, {-.005, .07}, {-.02, .04}, {-.035, .03}}, -.02, .02, .006, P.trim, P.trim.Scale(1.1))
	}
}

func fwaPyr(m *Mesh, P fwaBP, x, y, z, r, h float64) {
	old := m.SetMat(MatSlate)
	m.Pyramid(x-r, y-r, x+r, y+r, z, h, P.roof)
	fwaBx(m, WorldFrame(), x-r-.006, x+r+.006, y-r-.006, y+r+.006, z-.008, z+.004, .002, P.roofD)
	m.SetMat(MatMetal)
	m.Lathe(x, y, z+h-.012, .05, [][2]float64{{0, .008}, {.3, .014}, {.5, .006}, {1, 0}}, 4, P.trim, false)
	m.SetMat(old)
}

func fwaWell(m *Mesh, P fwaBP, x, y float64) {
	old := m.SetMat(MatCut)
	m.Lathe(x, y, .036, .05, [][2]float64{{0, .055}, {1, .052}}, 8, P.stone, true)
	m.SetMat(MatFlat)
	m.Lathe(x, y, .087, .001, [][2]float64{{0, .04}, {1, 0}}, 8, hexc(0x2a4a6a), false)
	m.SetMat(MatPlank)
	for _, s := range []float64{-1, 1} {
		fwaBeam(m, v3(x, y+s*.05, .036), v3(x, y+s*.05, .17), .005, P.timber)
	}
	fwaBeam(m, v3(x, y-.055, .15), v3(x, y+.055, .15), .004, P.timber)
	m.SetMat(MatSlate)
	for _, s := range []float64{-1, 1} {
		m.Face(P.roof, v3(x+s*.0, y-.07, .21), v3(x+s*.0, y+.07, .21), v3(x+s*.06, y+.07, .16), v3(x+s*.06, y-.07, .16))
	}
	m.SetMat(MatPlank)
	m.Lathe(x, y, .1, .03, [][2]float64{{0, .012}, {1, .015}}, 6, P.wood, true)
	m.SetMat(old)
}

func fwaOHut(m *Mesh, P fwaBP, x, y, z, r, exu, rh float64, n int, roof RGB) {
	old := m.SetMat(MatLog)
	m.Lathe(x, y, z, exu, [][2]float64{{0, r * 1.04}, {.15, r}, {1, r * .97}}, n, P.wood, true)
	m.SetMat(MatMetal)
	m.Lathe(x, y, z+exu*.62, .014, [][2]float64{{0, r * 1.0}, {1, r * 1.0}}, n, P.iron, false)
	m.SetMat(MatCloth)
	{
		prof := [][2]float64{{0, r * 1.14}, {.3, r * .7}, {.7, r * .3}, {1, r * .06}}
		for i := 0; i < n; i++ {
			a0, a1 := float64(i)/float64(n)*2*math.Pi, float64(i+1)/float64(n)*2*math.Pi
			am := (a0 + a1) / 2
			col := roof.Scale(.88 + .12*float64((i*7)%3)/2)
			if i%4 == 1 {
				col = col.Mix(P.hide, .3)
			}
			for k := 0; k < 3; k++ {
				ta, tb := prof[k], prof[k+1]
				sa, sb := .012*float64(min(k, 1))*(1-float64(k)*.3), .012*(1-float64(k+1)*.3)
				P0 := v3(x+math.Cos(a0)*ta[1], y+math.Sin(a0)*ta[1], z+exu+rh*ta[0])
				P1 := v3(x+math.Cos(a1)*ta[1], y+math.Sin(a1)*ta[1], z+exu+rh*ta[0])
				Q0 := v3(x+math.Cos(a0)*tb[1], y+math.Sin(a0)*tb[1], z+exu+rh*tb[0])
				Q1 := v3(x+math.Cos(a1)*tb[1], y+math.Sin(a1)*tb[1], z+exu+rh*tb[0])
				ca := math.Cos(math.Pi / float64(n))
				PM := v3(x+math.Cos(am)*ta[1]*ca*(1-sa*3), y+math.Sin(am)*ta[1]*ca*(1-sa*3), z+exu+rh*ta[0]-sa)
				QM := v3(x+math.Cos(am)*tb[1]*ca*(1-sb*3), y+math.Sin(am)*tb[1]*ca*(1-sb*3), z+exu+rh*tb[0]-sb)
				m.Face(col, P0, PM, QM, Q0)
				m.Face(col.Scale(.95), PM, P1, Q1, QM)
			}
		}
	}
	m.Lathe(x, y, z+exu-.012, .014, [][2]float64{{0, r * 1.1}, {1, r * 1.15}}, n, roof.Scale(.7), true)
	m.SetMat(MatLog)
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		ca, sa := math.Cos(a), math.Sin(a)
		fwaBeam(m, v3(x+ca*r*1.16, y+sa*r*1.16, z+exu-.01), v3(x-ca*r*.1, y-sa*r*.1, z+exu+rh*1.12), .008, P.timber)
		m.Lathe(x+ca*r*1.02, y+sa*r*1.02, z, exu+.02, [][2]float64{{0, .018}, {1, .014}}, 5, P.timber, true)
		if i%2 == 0 {
			m.SetMat(MatFlat)
			xpcSpike(m, v3(x+ca*r*1.12, y+sa*r*1.12, z+exu), v3(x+ca*r*1.3, y+sa*r*1.3, z+exu+.07), .012, P.bone)
			m.SetMat(MatLog)
		}
	}
	m.SetMat(MatFlat)
	for t := .2; t < .95; t += .2 {
		if math.Abs(t-.6) < .05 {
			continue
		}
		m.Lathe(x, y, z+exu*t, .004, [][2]float64{{0, r * 1.005}, {1, r * .995}}, n, P.timber.Scale(.7), false)
	}
	fwaOHutSeams(m, P, x, y, z+exu, r, rh, n, roof)
	if P.age >= 2 {
		fwaOBarricade(m, P, x, y, r*2.05, r*2.05, z, .16, 1)
	}
	if P.age >= 3 {
		m.SetMat(MatMetal)
		m.Lathe(x, y, z+exu+rh*.3-.006, .014, [][2]float64{{0, r * .72}, {1, r * .7}}, n, P.iron, false)
		f := Frame{v3(x, y, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
		fwaOSkull(m, P, v3(x+r*.12, y, z+exu+rh*.86), f, .022)
	}
	pwc4HutMore(m, P, x, y, z, r, exu, rh, n)
	m.SetMat(old)
}

func fwaOTusks(m *Mesh, P fwaBP, x, y, z, w, h, r float64) {
	old := m.SetMat(MatFlat)
	for _, s := range []float64{-1, 1} {
		fwaSpike(m, v3(x, y+s*w, z), v3(x+.02, y+s*w*.35, z+h), v3(.03, s*w*.5, 0), r, P.bone)
		m.SetMat(MatMetal)
		m.Lathe(x, y+s*w, z, .03, [][2]float64{{0, r * 1.25}, {1, r * 1.15}}, 6, P.iron, true)
		m.SetMat(MatFlat)
	}
	m.SetMat(old)
}

func fwaODoor(m *Mesh, P fwaBP, f Frame, u, z, w, h float64) {
	old := m.SetMat(MatFlat)
	fwaBx(m, f, u-w/2, u+w/2, -.006, .006, z, z+h, 0, P.dark)
	m.SetMat(MatCloth)
	m.Face(P.hide.Scale(.8), f.P(u-w/2, .008, z+h), f.P(u+w*.1, .008, z+h), f.P(u-w*.1, .012, z+h*.35), f.P(u-w/2, .01, z+h*.1))
	m.SetMat(MatLog)
	for _, s := range []float64{-1, 1} {
		fwaBeam(m, f.P(u+s*(w/2+.012), .012, z), f.P(u+s*(w/2+.006), .012, z+h+.02), .014, P.timber)
	}
	fwaBeam(m, f.P(u-w/2-.03, .012, z+h+.012), f.P(u+w/2+.03, .012, z+h+.012), .014, P.timber)
	m.SetMat(MatFlat)
	c := f.P(u, .03, z+h+.02)
	m.BevelBox(Frame{c, f.X, f.Y, f.Z}, .018, .012, .016, .006, P.bone, P.bone)
	for _, s := range []float64{-1, 1} {
		xpcSpike(m, c.Add(f.X.Mul(s*.016)), c.Add(f.X.Mul(s*.06)).Add(f.Z.Mul(.03)), .007, P.bone)
	}
	m.SetMat(old)
}

func fwaOHall(m *Mesh, P fwaBP, cx, cy, w, d, z0, exu, rh float64, ax int) {
	fwaHall(m, P, cx, cy, w, d, z0, exu, rh, ax, 3, 0)
	old := m.SetMat(MatFlat)
	if P.age >= 1 {
		for _, e := range []float64{-1, 1} {
			if ax == 0 {
				f := Frame{v3(0, 0, 0), v3(0, e, 0), v3(e, 0, 0), v3(0, 0, 1)}
				fwaOSkull(m, P, v3(cx+e*(w/2+.035), cy, z0+exu+rh*.62), f, .018)
			} else {
				f := Frame{v3(0, 0, 0), v3(-e, 0, 0), v3(0, e, 0), v3(0, 0, 1)}
				fwaOSkull(m, P, v3(cx, cy+e*(d/2+.035), z0+exu+rh*.62), f, .018)
			}
		}
	}
	if P.age >= 2 {
		fwaOBarricade(m, P, cx, cy, w+.03, d+.03, z0-.03, .17, 1)
	}
	if P.age >= 3 {
		fwaOPole(m, P, cx-w/2-.035, cy+d/2+.035, 0, exu+rh*.8)
	}
	m.SetMat(MatFlat)
	for _, e := range []float64{-1, 1} {
		var p V3
		var side V3
		if ax == 0 {
			p, side = v3(cx+e*(w/2+.03), cy, z0+exu+rh), v3(0, 1, 0)
		} else {
			p, side = v3(cx, cy+e*(d/2+.03), z0+exu+rh), v3(1, 0, 0)
		}
		k := 1 + .3*float64(min(P.age, 2))
		for _, s := range []float64{-1, 1} {
			a := p.Add(side.Mul(-s * .02)).Add(v3(0, 0, -.03))
			fwaSpike(m, a, p.Add(side.Mul(s*.09*k)).Add(v3(0, 0, .11*k)), v3(0, 0, -.02), .014*k, P.bone)
			if P.age >= 2 {
				m.SetMat(MatMetal)
				m.LatheAxis(a.Add(side.Mul(s*.012)).Add(v3(0, 0, .012)), side.Mul(s).Add(v3(0, 0, 1)).Norm(), .014, [][2]float64{{0, .02 * k}, {1, .019 * k}}, 6, P.iron, false)
				m.SetMat(MatFlat)
			}
		}
	}
	m.SetMat(old)
}

func fwaOPalis(m *Mesh, P fwaBP, a, b V3, h float64) {
	old := m.SetMat(MatLog)
	l := b.Sub(a).Len()
	n := int(l/.045) + 1
	for i := 0; i <= n; i++ {
		p := lerp3(a, b, float64(i)/float64(n))
		hh := h * (.85 + .15*float64((i*7)%3)/2)
		m.Lathe(p.X, p.Y, p.Z, hh, [][2]float64{{0, .022}, {.8, .02}, {1, .002}}, 5, P.wood.Scale(.9+.1*float64(i%2)), false)
	}
	m.SetMat(MatMetal)
	fwaBeam(m, a.Add(v3(0, 0, h*.5)), b.Add(v3(0, 0, h*.5)), .006, P.iron)
	m.SetMat(old)
}

func fwaOTotem(m *Mesh, P fwaBP, x, y, z, h, r float64) {
	old := m.SetMat(MatBark)
	cols := []RGB{P.wood, P.red, P.wood.Scale(1.2), hexc(0x3a6a8a)}
	n := 4
	for i := 0; i < n; i++ {
		z0 := z + h*float64(i)/float64(n)
		m.Lathe(x, y, z0, h/float64(n), [][2]float64{{0, r * .85}, {.15, r}, {.85, r}, {1, r * .85}}, 6, cols[i%4], true)
		m.SetMat(MatFlat)
		for _, s := range []float64{-1, 1} {
			m.GlowDot(P.glow, v3(x+r*.9, y+s*r*.4, z0+h/float64(n)*.6), r*.16)
		}
		m.SetMat(MatBark)
	}
	m.SetMat(MatPlank)
	for _, s := range []float64{-1, 1} {
		m.Face(P.red, v3(x, y+s*r, z+h*.8), v3(x, y+s*r*3.4, z+h*.95), v3(x, y+s*r*2.6, z+h*.72), v3(x, y+s*r, z+h*.66))
	}
	m.SetMat(MatFlat)
	xpcSpike(m, v3(x, y, z+h), v3(x, y, z+h+r*2), r*.5, P.bone)
	m.SetMat(old)
}

func fwaBldHorde(m *Mesh, k BKind, P fwaBP) bool {
	age := P.age
	fa := float64(age)
	fx := func(x, y, z float64) Frame {
		return Frame{v3(x, y, z), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	}
	switch k {
	case BTownCenter:
		if age >= 2 {
			m.SetMat(MatStone)
			m.Lathe(-.02, 0, 0, .12, [][2]float64{{0, .47}, {1, .43}}, 8, P.stone, true)
		}
		z := ternF(age >= 2, .12, .036)
		fwaOHut(m, P, -.02, 0, z, .34, .2+.02*fa, .34, 8, P.roof)
		fwaODoor(m, P, fx(.32, 0, z), 0, 0, .13, .17)
		fwaOTusks(m, P, .4, 0, 0, .15, .34+.04*fa, .03)
		fwaFlag(m, P, -.02, 0, z+.5+.02*fa, .14)
		m.SetMat(MatCloth)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + .4
			c := v3(-.02+math.Cos(a)*.2, math.Sin(a)*.2, z+.2+.02*fa+.12)
			t := v3(-math.Sin(a), math.Cos(a), 0)
			m.Face(P.hide, c.Add(t.Mul(-.05)), c.Add(t.Mul(.05)), c.Add(t.Mul(.04)).Add(v3(-math.Cos(a)*.06, -math.Sin(a)*.06, .09)), c.Add(t.Mul(-.04)).Add(v3(-math.Cos(a)*.06, -math.Sin(a)*.06, .09)))
		}
		for _, s := range []float64{-1, 1} {
			fwaTorch(m, P, .44, s*.3, 0, .14)
			if age >= 1 {
				fwaOPalis(m, P, v3(.3, s*.44, 0), v3(-.44, s*.44, 0), .15)
			}
			if age >= 2 {
				fwaOWatch(m, P, -.36, s*.36, .1, .34, false)
			}
			if age >= 3 {
				m.SetMat(MatMetal)
				for i := 0; i < 3; i++ {
					xpcSpike(m, v3(.2-float64(i)*.2, s*.44, .12), v3(.2-float64(i)*.2, s*.52, .26), .02, P.iron)
				}
			}
		}
	case BHouse:
		m.SetMat(MatMud)
		m.Lathe(-.03, 0, .03, .26, [][2]float64{{0, .42}, {.3, .39}, {.7, .27}, {1, .08}}, 8, hexc(0x7a6048), true)
		m.SetMat(MatCloth)
		m.Lathe(-.03, 0, .2, .11, [][2]float64{{0, .3}, {.6, .16}, {1, .07}}, 8, P.roof, true)
		for i := 0; i < 8; i++ {
			a := (float64(i) + .5) / 8 * 2 * math.Pi
			ca, sa := math.Cos(a), math.Sin(a)
			m.SetMat(MatLog)
			fwaBeam(m, v3(-.03+ca*.41, sa*.41, .03), v3(-.03+ca*.05, sa*.05, .36), .009, P.timber)
			if ca < .8 {
				m.SetMat(MatFlat)
				xpcSpike(m, v3(-.03+ca*.4, sa*.4, .06), v3(-.03+ca*.5, sa*.5, .19), .016, P.bone)
			}
		}
		fwaODoor(m, P, fx(.37, 0, .03), 0, 0, .13, .13)
		m.SetMat(MatLog)
		fwaBx(m, WorldFrame(), .22, .4, -.09, .09, .03, .17, .01, P.wood)
		fwaODoor(m, P, fx(.4, 0, .03), 0, 0, .1, .11)
		if age >= 1 {
			m.SetMat(MatFlat)
			for i := 0; i < 6; i++ {
				a := float64(i) / 6 * 2 * math.Pi
				fwaSpike(m, v3(-.03+math.Cos(a)*.06, math.Sin(a)*.06, .3), v3(-.03+math.Cos(a)*.13, math.Sin(a)*.13, .4), v3(0, 0, .02), .012, P.bone)
			}
			fwaOSkull(m, P, v3(.25, 0, .2), fx(0, 0, 0), .018)
		}
		if age >= 2 {
			fwaOPole(m, P, -.3, .3, 0, .36)
			fwaOBarricade(m, P, -.03, 0, .74, .74, .02, .2, 1)
		}
		if age >= 3 {
			fwaOPole(m, P, -.3, -.3, 0, .36)
		}
		pwcBurrowDeco(m, P)
	case BBarracks:
		hx, hy, hw, hd := -.12, -.06, .5, .52
		fwaOHall(m, P, hx, hy, hw, hd, .036, .22+.01*fa, .22, 0)
		f, _ := fwaFaceF(hx, hy, hw, hd, .036, 0)
		fwaODoor(m, P, f, 0, 0, .14, .17)
		fx0 := hx + hw/2
		m.SetMat(MatLog)
		for _, s := range []float64{-1, 1} {
			fwaBeam(m, v3(fx0+.12, hy+s*.11, 0), v3(fx0+.12, hy+s*.11, .21), .012, P.timber)
			fwaBeam(m, v3(fx0+.12, hy+s*.11, .2), v3(fx0, hy+s*.11, .25), .008, P.timber)
		}
		fwaBeam(m, v3(fx0+.12, hy-.14, .205), v3(fx0+.12, hy+.14, .205), .009, P.timber)
		m.SetMat(MatCloth)
		m.Face(P.roof.Mix(P.hide, .25), v3(fx0, hy-.15, .26), v3(fx0, hy+.15, .26), v3(fx0+.07, hy+.15, .22), v3(fx0+.07, hy-.15, .22))
		m.Face(P.roof.Mix(P.hide, .3).Scale(.95), v3(fx0+.07, hy-.15, .22), v3(fx0+.07, hy+.15, .22), v3(fx0+.14, hy+.15, .205), v3(fx0+.14, hy-.15, .205))
		m.SetMat(MatFlat)
		fwaStitch(m, v3(fx0+.07, hy-.14, .222), v3(fx0+.07, hy+.14, .222), v3(.4, 0, 1).Norm(), 6, hexc(0x3a1a12))
		fwaOTusks(m, P, fx0+.2, hy, 0, .15, .3+.03*fa, .024)
		fy, _ := fwaFaceF(hx, hy, hw, hd, .036, 1)
		fwaOAxes(m, P, fy.P(-.08, .02, .15), fy, .07)
		fwaBanner(m, P, fy, .12, .22, .05, .13)
		dwcaORack(m, P, .42, -.34, .07, 4)
		dwcaODummy(m, P, .3, .3, .2)
		dwcaODummy(m, P, .42, .14, .18)
		dwcaOStones(m, P, v3(fx0+.22, hy, 0), v3(.47, hy, 0), 2)
		for _, s := range []float64{-1, 1} {
			fwaTorch(m, P, fx0+.2, hy+s*.24, 0, .13)
		}
		fwaOPalis(m, P, v3(.2, -.45, 0), v3(-.44, -.45, 0), .12)
		if age >= 1 {
			dwcaOBrazier(m, P, .2, .36, 0, .05, hexc(0xff9a40))
			dwcaORack(m, P, .14, .42, .04, 2)
			fwaBarrel(m, P, .3, -.44, 0, .03, .07)
		}
		if age >= 2 {
			fwaOWatch(m, P, -.38, -.38, 0, .4, false)
		}
		if age >= 3 {
			fwaOWatch(m, P, -.37, .37, 0, .44, false)
			dwcaODrum(m, P, .24, -.38, .04)
			fwaOPole(m, P, .46, .46, 0, .34)
		}
	case BSpecB:
		fwaOHut(m, P, -.06, 0, .036, .3, .2, .3, 8, P.roof)
		fwaODoor(m, P, fx(.24, 0, .036), 0, 0, .12, .16)
		fwaOTusks(m, P, .32, 0, 0, .12, .28, .022)
		for i, col := range []RGB{hexc(0x4a8a9a), hexc(0x9a7a4a), hexc(0x7a4a9a), hexc(0x3a8a4a)} {
			a := (float64(i) - 1.5) * .7
			fwaFlag(m, RGBTeam(P, col), .4*math.Cos(a)-.02, .44*math.Sin(a), 0, .26)
		}
		fwaOTotem(m, P, -.38, .36, 0, .3+.03*fa, .035)
		fwaOTotem(m, P, -.38, -.36, 0, .3+.03*fa, .035)
		if age >= 2 {
			fwaOBanner(m, P, fx(.24, 0, .036), 0, .26, .07, .14)
		}
		pwcEmbassyDeco(m, P)
	case BTower, BDefInf, BDefVeh, BDefAir:
		fwaOWatch(m, P, 0, 0, 0, .5, true)
		dwcaOWatchDeco(m, P, 0, 0, .5, .2, .11)
		z := .5
		if age >= 1 {
			m.SetMat(MatCloth)
			for dir := 0; dir < 4; dir++ {
				g, l := fwaFaceF(0, 0, .33, .33, z+.02, dir)
				m.Face(P.red.Mix(hexc(0xa02a1e), .6), g.P(-l/2, .002, .0), g.P(l/2, .002, .0), g.P(l/2*.9, .006, -.07), g.P(0, .008, -.09), g.P(-l/2*.9, .006, -.07))
				if age >= 3 {
					fwaOSkull(m, P, g.P(0, .02, -.03), g, .016)
				}
			}
		}
		if age >= 2 {
			m.SetMat(MatMetal)
			for i := 0; i < 4; i++ {
				sx, sy := []float64{1, -1, -1, 1}[i], []float64{1, 1, -1, -1}[i]
				xpcSpike(m, v3(sx*.19, sy*.19, .06), v3(sx*.3, sy*.3, .12), .012, P.iron)
			}
		}
		switch k {
		case BDefInf:
			m.SetMat(MatMetal)
			for i := 0; i < 8; i++ {
				a := float64(i) / 8 * 2 * math.Pi
				xpcSpike(m, v3(math.Cos(a)*.17, math.Sin(a)*.17, z+.02), v3(math.Cos(a)*.3, math.Sin(a)*.3, z+.1), .018, P.iron)
			}
		case BDefVeh:
			m.SetMat(MatLog)
			fwaBeam(m, v3(-.04, 0, z+.03), v3(-.04, 0, z+.15), .014, P.timber)
			fwaBeam(m, v3(-.14, 0, z+.1), v3(.16, 0, z+.26), .012, P.wood)
			m.SetMat(MatRock)
			m.Sphere(.17, 0, z+.28, .04, 6, hexc(0x6a665e))
			m.SetMat(MatMetal)
			fwaBx(m, WorldFrame(), -.18, -.12, -.03, .03, z+.06, z+.12, .006, P.iron)
		case BDefAir:
			m.SetMat(MatFlat)
			m.Lathe(0, 0, z+.03, .16, [][2]float64{{0, .05}, {.4, .04}, {1, 0}}, 5, hexc(0x60c8ff), false)
			m.GlowDot(hexc(0xb0e8ff), v3(0, 0, z+.1), .04)
			for _, s := range []float64{-1, 1} {
				fwaOTotem(m, P, 0, s*.14, z, .12, .018)
			}
		}
	case BLumber:
		fwaOHall(m, P, -.18, -.12, .44, .44, .036, .2, .2, 0)
		f, _ := fwaFaceF(-.18, -.12, .44, .44, .036, 0)
		fwaODoor(m, P, f, 0, 0, .14, .15)
		fwaOAxes(m, P, f.P(.13, .02, .22), f, .06)
		m.SetMat(MatLog)
		fwaBx(m, WorldFrame(), .08, .4, .14, .26, .07, .09, .004, P.wood)
		for _, q := range [][2]float64{{.1, .16}, {.38, .16}, {.1, .24}, {.38, .24}} {
			fwaBeam(m, v3(q[0], q[1], 0), v3(q[0], q[1], .072), .01, P.timber)
		}
		m.LatheAxis(v3(.06, .2, .115), v3(1, 0, 0), .28, [][2]float64{{0, .026}, {1, .025}}, 8, hexc(0x7a5230), true)
		dwcaOSaw(m, P, v3(.24, .2, .2), v3(1, 0, 0), .13)
		m.SetMat(MatFlat)
		m.Lathe(.32, .36, 0, .03, [][2]float64{{0, .06}, {1, .01}}, 7, hexc(0xc8a46a), true)
		dwcaOLogs(m, P, .28, -.34, .26, .026, 3, 0)
		fwaOPalis(m, P, v3(-.44, .44, 0), v3(.06, .44, 0), .11)
		fwaTorch(m, P, .44, 0, 0, .13)
		if age >= 1 {
			dwcaOCrane(m, P, .02, -.38, .36, 0, .2, true)
		}
		if age >= 2 {
			m.SetMat(MatLog)
			for _, q := range [][2]float64{{.1, .06}, {.4, .06}, {.1, .36}, {.4, .36}} {
				fwaBeam(m, v3(q[0], q[1], 0), v3(q[0], q[1], .36), .01, P.timber)
			}
			fwaOCanopy(m, P, .25, .21, .36, .17, .09)
			dwcaOLogs(m, P, -.32, .28, .2, .022, 2, 0)
		}
		if age >= 3 {
			dwcaOCart(m, P, .44, -.16, 0, hexc(0x7a5230))
			fwaOPole(m, P, .46, .46, 0, .34)
		}
	case BMining:
		dwcaOMine(m, P, -.14, -.04, .34, .34)
		dwcaOCart(m, P, .3, -.04, .014, hexc(0xb89a48))
		m.SetMat(MatRock)
		for i, q := range [][3]float64{{.28, -.32, .06}, {.38, -.28, .08}, {.4, -.38, .045}, {.18, -.4, .05}} {
			m.Lathe(q[0], q[1], 0, q[2]*1.3, [][2]float64{{0, q[2]}, {.5, q[2] * .8}, {1, q[2] * .2}}, 5+i%2, ternRGB(i%2 == 0, hexc(0x6a645a), hexc(0xb89a48)), true)
		}
		m.SetMat(MatMetal)
		for i := 0; i < 2; i++ {
			y := -.2 - float64(i)*.05
			m.SetMat(MatLog)
			fwaBeam(m, v3(.2, y, 0), v3(.16, y, .14), .005, P.timber)
			m.SetMat(MatMetal)
			fwaSpike(m, v3(.16, y, .14), v3(.2, y-.05, .12), v3(0, 0, .01), .007, P.iron)
			fwaSpike(m, v3(.16, y, .14), v3(.12, y+.05, .12), v3(0, 0, .01), .007, P.iron)
		}
		fwaTorch(m, P, .2, .12, 0, .13)
		if age >= 1 {
			fwaOHut(m, P, .3, .3, .036, .1, .1, .12, 6, P.hide)
			fwaODoor(m, P, Frame{v3(.4, .3, .036), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0, 0, .07, .09)
			fwaCrate(m, P, .14, .4, 0, .03)
		}
		if age >= 2 {
			dwcaOCrane(m, P, -.06, -.38, .4, .3, .16, false)
			fwaBarrel(m, P, .44, .1, 0, .03, .07)
		}
		if age >= 3 {
			fwaOWatch(m, P, -.38, .36, 0, .32, false)
			fwaOPole(m, P, .46, -.46, 0, .34)
		}
	case BMill:
		fwaOHut(m, P, -.1, 0, .036, .26, .2, .26, 8, P.hide)
		fwaODoor(m, P, fx(.16, 0, .036), 0, 0, .1, .14)
		m.SetMat(MatRock)
		m.Lathe(.32, .2, 0, .06, [][2]float64{{0, .1}, {1, .1}}, 10, hexc(0x8a8478), true)
		m.LatheAxis(v3(.32, .2, .1), v3(0, 1, 0), .04, [][2]float64{{0, .05}, {1, .05}}, 10, hexc(0x9a9488), true)
		m.SetMat(MatLog)
		fwaBeam(m, v3(.32, .08, .1), v3(.32, .34, .1), .007, P.timber)
		for i := 0; i < 3; i++ {
			m.SetMat(MatCloth)
			m.Lathe(.32, -.3+float64(i)*.08, 0, .08, [][2]float64{{0, .035}, {.6, .04}, {1, .014}}, 6, hexc(0xb8a078), true)
		}
	case BFarm:
		m.SetMat(MatGround)
		fwaBx(m, WorldFrame(), -.46, .46, -.46, .46, .03, .05, .004, hexc(0x5e4630))
		for i := 0; i < 8; i++ {
			y := -.39 + float64(i)*.11
			m.SetMat(MatGround)
			fwaBx(m, WorldFrame(), -.42, .42, y-.035, y+.035, .05, .066, .01, hexc(0x6e5238))
			m.SetMat(MatLeaf)
			for j := 0; j < 7; j++ {
				m.Lathe(-.36+float64(j)*.12, y, .066, .06, [][2]float64{{0, .014}, {.6, .02}, {1, 0}}, 4, ternRGB((i+j)%3 == 0, hexc(0xa87a3a), hexc(0x6a8a3a)), false)
			}
		}
		fwaOPalis(m, P, v3(-.47, -.47, 0), v3(.47, -.47, 0), .08)
		fwaOPalis(m, P, v3(-.47, .47, 0), v3(.47, .47, 0), .08)
		m.SetMat(MatLog)
		fwaBeam(m, v3(0, 0, .05), v3(0, 0, .26), .008, P.timber)
		fwaBeam(m, v3(0, -.08, .2), v3(0, .08, .2), .006, P.timber)
		m.SetMat(MatFlat)
		m.BevelBox(WorldFrame().At(0, 0, .28), .022, .02, .024, .008, P.bone, P.bone)
		for _, s := range []float64{-1, 1} {
			xpcSpike(m, v3(0, s*.02, .29), v3(0, s*.07, .34), .008, P.bone)
		}
	case BDock:
		fwaOHall(m, P, -.2, -.14, .42, .48, .036, .2, .2, 1)
		f, _ := fwaFaceF(-.2, -.14, .42, .48, .036, 0)
		fwaODoor(m, P, f, 0, 0, .14, .15)
		m.SetMat(MatLog)
		fwaBx(m, WorldFrame(), .04, .47, -.42, .2, .06, .085, .004, P.wood)
		fwaBx(m, WorldFrame(), -.44, .47, .2, .44, .06, .085, .004, P.wood.Scale(.92))
		for i := 0; i < 7; i++ {
			x, y := .08+float64(i%4)*.125, -.42+float64(i/4)*.86
			if i >= 4 {
				x = -.4 + float64(i-4)*.4
			}
			m.Lathe(x, y, 0, .2, [][2]float64{{0, .024}, {.8, .02}, {1, .002}}, 5, P.timber, false)
		}
		fwaOTusks(m, P, .45, -.11, .085, .12, .24, .02)
		fwaTorch(m, P, .42, .32, .085, .12)
		fwaCrate(m, P, .2, .32, .085, .04)
		fwaBarrel(m, P, .12, -.3, .085, .04, .09)
	case BStable:
		hx, hy := -.16, -.12
		fwaOHut(m, P, hx, hy, .036, .23, .17, .26, 8, P.roof)
		dwcaORibs(m, P, hx, hy, .03, .29, .5, 3)
		fd := Frame{v3(hx+.235, hy, .036), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
		fwaODoor(m, P, fd, 0, 0, .11, .14)
		m.SetMat(MatFlat)
		c := fd.P(0, .04, .2)
		m.BevelBox(Frame{c, fd.X, fd.Y, fd.Z}, .04, .022, .03, .01, P.bone, P.bone)
		fwaOSkull(m, P, c.Add(fd.Y.Mul(.02)).Add(fd.Z.Mul(-.01)), fd, .022)
		for _, s := range []float64{-1, 1} {
			fwaSpike(m, c.Add(fd.X.Mul(s*.035)), c.Add(fd.X.Mul(s*.15)).Add(fd.Z.Mul(.08)), v3(0, 0, -.03), .014, P.bone)
		}
		x0, x1, y0, y1 := .14, .46, .12, .46
		m.SetMat(MatLog)
		for _, q := range [][2]float64{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}} {
			m.Lathe(q[0], q[1], 0, .21, [][2]float64{{0, .024}, {1, .02}}, 6, P.timber, true)
		}
		fwaBx(m, WorldFrame(), x0-.01, x1+.01, y0-.01, y1+.01, .19, .21, .004, P.wood)
		m.SetMat(MatFlat)
		fwaBx(m, WorldFrame(), x0, x1, y0, y1, 0, .006, 0, hexc(0x5a4a34))
		m.SetMat(MatMetal)
		for i := 1; i < 6; i++ {
			t := float64(i) / 6
			fwaBeam(m, v3(x1, y0+(y1-y0)*t, 0), v3(x1, y0+(y1-y0)*t, .19), .004, P.iron)
			fwaBeam(m, v3(x0+(x1-x0)*t, y0, 0), v3(x0+(x1-x0)*t, y0, .19), .004, P.iron)
		}
		fwaBeam(m, v3(x1, y0, .1), v3(x1, y1, .1), .004, P.iron)
		fwaBeam(m, v3(x0, y0, .1), v3(x1, y0, .1), .004, P.iron)
		m.SetMat(MatThatch)
		m.Lathe((x0+x1)/2, (y0+y1)/2, 0, .03, [][2]float64{{0, .1}, {1, .05}}, 7, hexc(0xa98a40), true)
		fwaOPalis(m, P, v3(.1, -.44, 0), v3(.44, -.44, 0), .1)
		fwaTorch(m, P, .3, -.2, 0, .13)
		if age >= 1 {
			dwcaOTrough(m, P, .3, -.32, .08, .03, hexc(0x3a5a6a))
			dwcaOBones(m, P, .4, .04)
		}
		if age >= 2 {
			m.SetMat(MatLog)
			fwaBeam(m, v3(.06, -.3, 0), v3(.06, -.3, .16), .01, P.timber)
			m.SetMat(MatMetal)
			for i := 0; i < 5; i++ {
				m.Torus(v3(.08+float64(i)*.025, -.3, .12-float64(i)*.025), v3(0, 1, 0), .009, .0025, 6, 3, P.iron)
			}
			m.SetMat(MatLog)
			fwaBx(m, WorldFrame(), -.44, -.24, .26, .44, .14, .155, .003, P.wood)
			for _, q := range [][2]float64{{-.44, .26}, {-.24, .26}, {-.44, .44}, {-.24, .44}} {
				fwaBeam(m, v3(q[0], q[1], 0), v3(q[0], q[1], .15), .01, P.timber)
			}
			m.SetMat(MatMetal)
			for i := 1; i < 5; i++ {
				fwaBeam(m, v3(-.44+float64(i)*.04, .26, 0), v3(-.44+float64(i)*.04, .26, .14), .0035, P.iron)
			}
		}
		if age >= 3 {
			m.SetMat(MatFlat)
			top := v3(hx, hy, .036+.17+.26*1.05)
			m.BevelBox(WorldFrame().At(top.X, top.Y, top.Z), .045, .035, .03, .012, P.bone, P.bone)
			for _, s := range []float64{-1, 1} {
				fwaSpike(m, top.Add(v3(0, s*.03, .01)), top.Add(v3(-.02, s*.16, .12)), v3(.03, 0, .02), .016, P.bone)
			}
			fwaOPole(m, P, .46, -.3, 0, .34)
		}
	case BBlacksmith:
		hx, hy, hw, hd := -.16, -.1, .44, .48
		fwaHall(m, P, hx, hy, hw, hd, .036, .2, .2, 0, 0, 0)
		f, _ := fwaFaceF(hx, hy, hw, hd, .036, 0)
		fwaODoor(m, P, f, -.08, 0, .1, .15)
		fwaOAxes(m, P, f.P(.1, .02, .14), f, .06)
		fy, _ := fwaFaceF(hx, hy, hw, hd, .036, 1)
		fwaOBanner(m, P, fy, 0, .2, .07, .13)
		for _, e := range []float64{-1, 1} {
			p := v3(hx+e*(hw/2+.03), hy, .036+.2+.2)
			fwaSpike(m, p.Add(v3(0, -.02, -.03)), p.Add(v3(0, -.1, .1)), v3(0, 0, -.02), .014, P.bone)
			fwaSpike(m, p.Add(v3(0, .02, -.03)), p.Add(v3(0, .1, .1)), v3(0, 0, -.02), .014, P.bone)
		}
		dwcaOFurnace(m, P, .22, .24, .085, .4+.03*fa)
		dwcaOBellows(m, P, .22, .42, -math.Pi/2)
		dwcaOAnvil(m, P, .36, -.08, .3)
		dwcaOTrough(m, P, .36, -.3, .07, .03, hexc(0x2a3a44))
		m.SetMat(MatRock)
		m.Lathe(.42, .1, 0, .04, [][2]float64{{0, .05}, {1, .012}}, 6, hexc(0x2a2624), true)
		fwaTorch(m, P, .46, .22, 0, .13)
		if age >= 1 {
			fwaChimney(m, P, hx-.1, hy-.12, .236, .236+.24)
			fwaCrate(m, P, .1, .42, 0, .03)
			m.SetMat(MatMetal)
			for i := 0; i < 3; i++ {
				fwaBx(m, WorldFrame(), .07+float64(i)*.025, .09+float64(i)*.025, .4, .44, .048, .058, 0, hexc(0x8a8478))
			}
		}
		if age >= 2 {
			m.SetMat(MatLog)
			for _, q := range [][2]float64{{.28, -.2}, {.46, -.2}, {.28, .02}, {.46, .02}} {
				fwaBeam(m, v3(q[0], q[1], 0), v3(q[0], q[1], .26), .009, P.timber)
			}
			fwaOCanopy(m, P, .37, -.09, .26, .12, .07)
			dwcaORack(m, P, .16, -.42, .05, 3)
		}
		if age >= 3 {
			dwcaOFurnace(m, P, -.36, .32, .06, .3)
			fwaOPole(m, P, .46, .46, 0, .34)
			fwaOBarricade(m, P, hx, hy, hw+.03, hd+.03, .006, .17, 1)
		}
	case BMarket:
		fwaOHut(m, P, -.2, 0, .036, .2, .16, .22, 8, P.hide)
		fwaODoor(m, P, fx(.0, 0, .036), 0, 0, .1, .13)
		for i, s := range []float64{-1, 1} {
			y := s * .28
			m.SetMat(MatLog)
			for _, dx := range []float64{.12, .4} {
				for _, dy := range []float64{-.1, .1} {
					fwaBeam(m, v3(dx, y+dy, 0), v3(dx, y+dy, .2+ternF(dx < .2, .06, 0)), .008, P.timber)
				}
			}
			fwaBx(m, WorldFrame(), .15, .4, y-.09, y+.09, 0, .08, .006, P.wood)
			m.SetMat(MatCloth)
			m.Face(ternRGB(i == 0, P.roof, P.hide), v3(.1, y-.12, .27), v3(.1, y+.12, .27), v3(.43, y+.12, .2), v3(.43, y-.12, .2))
			m.SetMat(MatFlat)
			for j := 0; j < 3; j++ {
				m.Lathe(.2+float64(j)*.08, y, .08, .035, [][2]float64{{0, .028}, {1, .008}}, 6, []RGB{hexc(0x9a4a30), hexc(0xb89a40), hexc(0x6a7a40)}[(j+i)%3], true)
			}
		}
		fwaBarrel(m, P, .26, 0, 0, .045, .1)
		fwaTorch(m, P, .44, 0, 0, .13)
	case BMonastery:
		fwaOHut(m, P, -.06, 0, .036, .28, .18, .34, 8, P.hide)
		fwaODoor(m, P, fx(.22, 0, .036), 0, 0, .11, .15)
		m.SetMat(MatFlat)
		m.Lathe(-.06, 0, .56, .12, [][2]float64{{0, .04}, {.4, .03}, {1, 0}}, 5, hexc(0x60c8ff), false)
		m.GlowDot(hexc(0xb0e8ff), v3(-.06, 0, .6), .04)
		for _, s := range []float64{-1, 1} {
			fwaOTotem(m, P, .34, s*.28, 0, .3, .035)
			m.SetMat(MatFlat)
			m.Lathe(.4, s*.1, 0, .03, [][2]float64{{0, .04}, {1, .03}}, 6, P.stoneD, true)
			m.Lathe(.4, s*.1, .03, .07, [][2]float64{{0, .025}, {.4, .02}, {1, 0}}, 5, hexc(0x60c8ff), false)
		}
	case BUniversity:
		hx, hy := -.12, 0.0
		dwcaOPlinth(m, P, hx, hy, .62, .68, .07, true)
		fwaOHall(m, P, hx, hy, .5, .56, .07, .24, .22, 1)
		f, _ := fwaFaceF(hx, hy, .5, .56, .07, 0)
		fwaODoor(m, P, f, 0, 0, .13, .17)
		for _, s := range []float64{-1, 1} {
			m.SetMat(MatCloth)
			m.Face(P.hide, f.P(s*.17-.05, .01, .22), f.P(s*.17+.05, .01, .22), f.P(s*.17+.045, .012, .08), f.P(s*.17-.045, .012, .08))
			m.SetMat(MatFlat)
			m.Face(P.red, f.P(s*.17-.03, .014, .19), f.P(s*.17+.03, .014, .19), f.P(s*.17, .014, .12))
			m.GlowDot(hexc(0x60c8ff), f.P(s*.17, .015, .165), .008)
			fwaOTotem(m, P, .38, s*.3, 0, .34, .04)
		}
		fy, _ := fwaFaceF(hx, hy, .5, .56, .07, 1)
		for i := 0; i < 3; i++ {
			u := -.16 + float64(i)*.16
			m.SetMat(MatCloth)
			m.Face(P.hide.Scale(.9+.05*float64(i)), fy.P(u-.04, .01, .2), fy.P(u+.04, .01, .2), fy.P(u+.035, .012, .1), fy.P(u-.035, .012, .1))
			m.SetMat(MatFlat)
			fwaEmblem(m, P.red.Scale(.8), fy.P(u, .013, .15), fy.X, fy.Z, .025, fwaHordeSym)
		}
		fwaTorch(m, P, .44, 0, 0, .12)
		if age >= 1 {
			for _, s := range []float64{-1, 1} {
				dwcaOBrazier(m, P, .2, s*.32, .07, .05, hexc(0x60c8ff))
			}
		}
		if age >= 2 {
			fwaOTotem(m, P, -.4, .36, 0, .5+.04*fa, .045)
		}
		if age >= 3 {
			for i := 0; i < 4; i++ {
				y := -.42 + float64(i)*.08
				m.SetMat(MatRock)
				m.Lathe(-.44+float64(i%2)*.03, y, 0, .12+.02*float64(i%2), [][2]float64{{0, .024}, {.8, .02}, {1, .006}}, 5, P.stoneD, true)
				m.SetMat(MatFlat)
				m.GlowDot(hexc(0x80d0ff), v3(-.42+float64(i%2)*.03, y, .07), .007)
			}
			fwaOPole(m, P, .46, .46, 0, .34)
		}
	case BSiege:
		fwaOHall(m, P, -.14, 0, .46, .7, .036, .24, .2, 1)
		f, _ := fwaFaceF(-.14, 0, .46, .7, .036, 0)
		m.SetMat(MatFlat)
		fwaBx(m, f, -.14, .14, -.006, .006, 0, .2, 0, P.dark)
		m.SetMat(MatLog)
		for _, s := range []float64{-1, 1} {
			fwaBeam(m, f.P(s*.15, .012, 0), f.P(s*.15, .012, .22), .016, P.timber)
		}
		fwaBeam(m, f.P(-.18, .012, .21), f.P(.18, .012, .21), .016, P.timber)
		fwaOAxes(m, P, f.P(.25, .02, .14), f, .05)
		m.SetMat(MatLog)
		fwaBx(m, WorldFrame(), .2, .44, -.3, -.12, .05, .08, .006, P.wood)
		for _, s := range []float64{-1, 1} {
			fwaBeam(m, v3(.3, -.21+s*.07, .08), v3(.32, -.21+s*.03, .22), .01, P.timber)
		}
		fwaBeam(m, v3(.32, -.25, .22), v3(.32, -.17, .22), .009, P.timber)
		fwaBeam(m, v3(.22, -.21, .12), v3(.42, -.21, .3), .01, P.wood)
		m.SetMat(MatPlank)
		m.Lathe(.43, -.21, .29, .025, [][2]float64{{0, .02}, {1, .04}}, 8, P.wood, false)
		m.SetMat(MatCloth)
		m.LatheAxis(v3(.25, -.25, .12), v3(0, 1, 0), .08, [][2]float64{{0, .026}, {.5, .03}, {1, .026}}, 8, hexc(0xa08a60), true)
		m.SetMat(MatRock)
		m.Sphere(.43, -.21, .33, .032, 7, hexc(0x6a665e))
		for _, q := range [][2]float64{{.24, -.31}, {.4, -.31}, {.24, -.11}, {.4, -.11}} {
			fwaWheelS(m, v3(q[0], q[1]-.008, .045), .045, .016, 0, P.wood, P.iron, true)
		}
		fwaWheelS(m, v3(.3, .22, .06), .06, .02, 0, P.wood, P.iron, true)
		dwcaOLogs(m, P, .36, .34, .16, .018, 3, 0)
		m.SetMat(MatRock)
		for i := 0; i < 3; i++ {
			m.Sphere(.12+float64(i)*.04, -.42, .025, .025, 6, hexc(0x6a665e).Scale(.9+.05*float64(i)))
		}
		fwaOPalis(m, P, v3(.1, .45, 0), v3(.44, .45, 0), .1)
		if age >= 1 {
			dwcaOCrane(m, P, .14, .06, .38, 0, .18, false)
		}
		if age >= 2 {
			m.SetMat(MatLog)
			fwaBx(m, WorldFrame(), -.44, -.3, .38, .46, .03, .06, .004, P.wood)
			fwaWheelS(m, v3(-.3, .36, .05), .05, .018, 0, P.wood, P.iron, true)
		}
		if age >= 3 {
			dwcaODrum(m, P, .44, .06, .035)
			fwaOPole(m, P, .46, -.46, 0, .34)
		}
	case BCastle:
		m.SetMat(MatStone)
		m.Lathe(0, 0, .03, .07, [][2]float64{{0, .44}, {1, .4}}, 8, P.stoneD, true)
		m.Lathe(0, 0, .1, .06, [][2]float64{{0, .3}, {1, .27}}, 8, P.stone, true)
		fwaSteps(m, P, .28, 0, .2, .16, 4)
		m.SetMat(MatRock)
		fwaBx(m, WorldFrame(), -.09, .09, -.13, .13, .16, .23, .012, P.stoneL)
		m.SetMat(MatFlat)
		m.Lathe(0, 0, .23, .2, [][2]float64{{0, .07}, {.3, .06}, {1, 0}}, 5, hexc(0xff8a30), false)
		m.GlowDot(hexc(0xffd070), v3(0, 0, .3), .05)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			ca, sa := math.Cos(a), math.Sin(a)
			fwaSpike(m, v3(ca*.36, sa*.36, .1), v3(ca*.1, sa*.1, .62), v3(ca*.14, sa*.14, .1), .04, P.bone)
			m.SetMat(MatMetal)
			m.Lathe(ca*.36, sa*.36, .1, .04, [][2]float64{{0, .05}, {1, .046}}, 6, P.iron, true)
			m.SetMat(MatFlat)
		}
		if age >= 1 {
			for i := 0; i < 6; i++ {
				a := (float64(i) + .5) / 6 * 2 * math.Pi
				if math.Cos(a) > .8 {
					continue
				}
				m.SetMat(MatRock)
				m.Lathe(math.Cos(a)*.43, math.Sin(a)*.43, .0, .14+.03*fa, [][2]float64{{0, .03}, {.8, .026}, {1, .008}}, 5, P.stoneD, true)
				m.SetMat(MatFlat)
				m.GlowDot(hexc(0x80d0ff), v3(math.Cos(a)*.455, math.Sin(a)*.455, .08), .008)
			}
		}
		if age >= 3 {
			for i := 0; i < 4; i++ {
				a := float64(i)*math.Pi/2 + math.Pi/4
				fwaOSkull(m, P, v3(math.Cos(a)*.33, math.Sin(a)*.33, .3), Frame{v3(0, 0, 0), v3(-math.Sin(a), math.Cos(a), 0), v3(math.Cos(a), math.Sin(a), 0), v3(0, 0, 1)}, .02)
			}
		}
		if age >= 2 {
			fwaOPole(m, P, -.36, 0, .1, .26)
		}
	case BWonder:
		fwaOHold(m, P)
	case BAirbase:
		m.SetMat(MatLog)
		for i := 0; i < 6; i++ {
			a := float64(i) / 6 * 2 * math.Pi
			fwaBeam(m, v3(math.Cos(a)*.3, math.Sin(a)*.3, 0), v3(math.Cos(a)*.14, math.Sin(a)*.14, .5), .02, P.timber)
			b := a + math.Pi/3
			fwaBeam(m, v3(math.Cos(a)*.25, math.Sin(a)*.25, .16), v3(math.Cos(b)*.2, math.Sin(b)*.2, .34), .009, P.wood)
		}
		m.Lathe(0, 0, .5, .03, [][2]float64{{0, .18}, {.4, .32}, {1, .32}}, 8, P.wood, true)
		m.SetMat(MatThatch)
		m.Torus(v3(0, 0, .55), v3(0, 0, 1), .2, .045, 10, 5, hexc(0x7a5a34))
		for i := 0; i < 12; i++ {
			a := float64(i) / 12 * 2 * math.Pi
			m.SetMat(MatFlat)
			xpcSpike(m, v3(math.Cos(a)*.22, math.Sin(a)*.22, .57), v3(math.Cos(a+.3)*.34, math.Sin(a+.3)*.34, .66), .012, ternRGB(i%2 == 0, P.bone, hexc(0x6a4a2a)))
		}
		for i := 0; i < 3; i++ {
			m.Lathe(-.05+float64(i)*.05, -.03+float64(i%2)*.06, .53, .07, [][2]float64{{0, .012}, {.4, .03}, {1, 0}}, 6, hexc(0xc8b890), false)
		}
		m.SetMat(MatLog)
		fwaBeam(m, v3(-.26, 0, .5), v3(-.3, 0, .9), .014, P.timber)
		m.SetMat(MatCloth)
		m.Face(P.roof, v3(-.3, -.2, .84), v3(-.3, .2, .84), v3(-.02, .16, .76), v3(-.02, -.16, .76))
		fwaFlag(m, P, -.3, 0, .9, .1)
		if age >= 2 {
			m.SetMat(MatLog)
			fwaBeam(m, v3(.3, .3, 0), v3(.3, .3, .36+.04*fa), .014, P.timber)
			m.SetMat(MatFlat)
			fwaSpike(m, v3(.3, .2, .34+.04*fa), v3(.3, .42, .36+.04*fa), v3(0, 0, .03), .012, P.bone)
		}
		if age >= 1 {
			fwaOPole(m, P, -.36, -.3, 0, .32)
		}
		if age >= 3 {
			fwaOBarricade(m, P, 0, 0, .64, .64, 0, .2, 1)
		}
		m.SetMat(MatLog)
		fwaBeam(m, v3(.34, -.03, 0), v3(.2, -.03, .5), .006, P.timber)
		fwaBeam(m, v3(.34, .03, 0), v3(.2, .03, .5), .006, P.timber)
		for i := 1; i < 8; i++ {
			t := float64(i) / 8
			fwaBeam(m, v3(.34-.14*t, -.03, .5*t), v3(.34-.14*t, .03, .5*t), .004, P.wood)
		}
		pwcRoostDeco(m, P)
	case BNursery:
		fwaOHut(m, P, -.24, -.2, .036, .17, .14, .2, 6, P.hide)
		fwaODoor(m, P, fx(-.07, -.2, .036), 0, 0, .09, .12)
		fwaOPalis(m, P, v3(0, -.44, 0), v3(.44, -.44, 0), .1)
		fwaOPalis(m, P, v3(.44, -.44, 0), v3(.44, .44, 0), .1)
		fwaOPalis(m, P, v3(.44, .44, 0), v3(-.44, .44, 0), .1)
		fwaOPalis(m, P, v3(-.44, .44, 0), v3(-.44, .06, 0), .1)
		m.SetMat(MatLog)
		fwaBx(m, WorldFrame(), .1, .34, .24, .33, 0, .07, .006, P.wood)
		m.SetMat(MatThatch)
		m.Lathe(-.24, .26, 0, .13, [][2]float64{{0, .09}, {.5, .08}, {1, .01}}, 7, hexc(0xa98a40), true)
	case BSpecA:
		hx := -.1
		fwaOHall(m, P, hx, 0, .48, .6, .036, .24, .22, 1)
		f, _ := fwaFaceF(hx, 0, .48, .6, .036, 0)
		fwaODoor(m, P, f, -.08, 0, .11, .16)
		fwaWin(m, P, f, .17, .1, .05, .06, false)
		m.SetMat(MatLog)
		fwaBeam(m, f.P(.06, 0, .25), f.P(.06, .13, .25), .008, P.timber)
		m.SetMat(MatFlat)
		fwaSpike(m, f.P(.06, .1, .24), f.P(.06, .14, .14), v3(0, 0, -.03), .016, P.bone)
		m.SetMat(MatLog)
		for _, q := range [][2]float64{{.3, -.3}, {.3, .02}} {
			fwaBeam(m, v3(q[0], q[1], 0), v3(q[0], q[1], .2), .01, P.timber)
		}
		m.SetMat(MatCloth)
		m.Face(P.roof.Mix(P.hide, .4), v3(.14, -.32, .26), v3(.14, .04, .26), v3(.32, .04, .2), v3(.32, -.32, .2))
		m.SetMat(MatPlank)
		for _, ty := range []float64{-.22, -.06} {
			fwaBx(m, WorldFrame(), .2, .28, ty-.05, ty+.05, .05, .058, .002, P.wood.Scale(1.1))
			for _, q := range [][2]float64{{.21, -.04}, {.27, -.04}, {.21, .04}, {.27, .04}} {
				fwaBeam(m, v3(q[0], ty+q[1], 0), v3(q[0], ty+q[1], .05), .004, P.timber)
			}
			for _, s := range []float64{-1, 1} {
				m.SetMat(MatLog)
				m.Lathe(.24+s*.07, ty, 0, .035, [][2]float64{{0, .018}, {1, .017}}, 6, P.timber, true)
				m.SetMat(MatPlank)
			}
			m.SetMat(MatFlat)
			m.Lathe(.23, ty+.02, .058, .018, [][2]float64{{0, .008}, {1, .01}}, 6, P.bone, true)
			m.Lathe(.25, ty-.02, .058, .004, [][2]float64{{0, .016}, {1, .016}}, 6, P.wood.Scale(.8), true)
			m.SetMat(MatPlank)
		}
		for i := 0; i < 6; i++ {
			fwaBarrel(m, P, .3+float64(i%3)*.075, .22+float64(i/3)*.09, 0, .036, .09)
		}
		fwaBarrel(m, P, .335, .265, .09, .034, .08)
		fwaTorch(m, P, .44, -.4, 0, .13)
		fwaOPalis(m, P, v3(.2, -.45, 0), v3(.44, -.45, 0), .1)
		if age >= 1 {
			dwcaOBrazier(m, P, .42, -.12, 0, .03, hexc(0xff9a40))
			m.SetMat(MatLog)
			for _, s := range []float64{-1, 1} {
				fwaBeam(m, v3(.42, -.12+s*.05, 0), v3(.42, -.12+s*.05, .1), .004, P.timber)
			}
			fwaBeam(m, v3(.42, -.18, .1), v3(.42, -.06, .1), .004, P.timber)
			m.SetMat(MatFlat)
			m.LatheAxis(v3(.42, -.15, .1), v3(0, 1, 0), .06, [][2]float64{{0, .012}, {.5, .02}, {1, .012}}, 6, hexc(0x8a4a2a), true)
		}
		if age >= 2 {
			m.SetMat(MatLog)
			for _, q := range [][2]float64{{.27, .17}, {.48, .17}, {.27, .36}, {.48, .36}} {
				fwaBeam(m, v3(math.Min(q[0], .46), q[1], 0), v3(math.Min(q[0], .46), q[1], .24), .008, P.timber)
			}
			fwaOCanopy(m, P, .365, .265, .24, .11, .06)
		}
		if age >= 3 {
			dwcaODrum(m, P, .44, .44, .03)
			fwaOPole(m, P, -.46, -.46, 0, .34)
		}
	case BTech:
		pwcBigTotem(m, P, -.08, 0, .036, .7, .09)
		pwcTotemDeco(m, P)
		fwaOTotem(m, P, .12, .26, .036, .44, .06)
		fwaOTotem(m, P, .12, -.26, .036, .44, .06)
		fwaOHut(m, P, -.285, .28, .036, .13, .1, .2, 6, P.hide)
		fwaOHut(m, P, -.285, -.28, .036, .13, .1, .2, 6, P.roof)
		fwaTorch(m, P, .36, 0, 0, .13)
		m.SetMat(MatRock)
		m.Lathe(-.08, 0, .03, .04, [][2]float64{{0, .2}, {1, .17}}, 8, P.stoneD, true)
		if age >= 2 {
			fwaOPole(m, P, .36, .36, 0, .3)
			fwaOPole(m, P, .36, -.36, 0, .3)
		}
		if age >= 3 {
			m.SetMat(MatMetal)
			for _, e := range []float64{-1, 1} {
				fwaSpike(m, v3(-.08, e*.06, .74), v3(-.08, e*.2, .86), v3(0, e*.02, -.03), .014, P.iron)
			}
		}
	case BShieldGen:
		dwcaPave(m, P, .46, .01, P.stoneD)
		dwcaOShrineYard(m, P)
		m.SetMat(MatStone)
		m.Lathe(0, 0, .03, .1, [][2]float64{{0, .36}, {1, .3}}, 8, P.stoneD, true)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			ca, sa := math.Cos(a), math.Sin(a)
			m.SetMat(MatFlat)
			fwaSpike(m, v3(ca*.3, sa*.3, .1), v3(ca*.1, sa*.1, .6), v3(ca*.14, sa*.14, .05), .035, P.bone)
			fwaOTotem(m, P, ca*.4*.9, sa*.4*.9, 0, .2, .025)
		}
		m.SetMat(MatCrystal)
		m.Lathe(0, 0, .2, .34, [][2]float64{{0, 0}, {.3, .09 + .01*fa}, {.6, .07}, {1, 0}}, 5, hexc(0x60d8c8), false)
		m.GlowDot(hexc(0xb0fff0), v3(0, 0, .4), .05)
		for i := 0; i < age; i++ {
			m.SetMat(MatMetal)
			m.Lathe(0, 0, .14+.03*float64(i), .016, [][2]float64{{0, .31 - .03*float64(i)}, {1, .3 - .03*float64(i)}}, 8, P.iron, false)
		}
		if age >= 3 {
			fwaOSkull(m, P, v3(.32, 0, .14), fx(0, 0, 0), .02)
		}
	case BPowerGen:
		dwcaPave(m, P, .38, .01, P.stoneD)
		fwaRingCourses(m, P, 0, 0, .03, .17, .2, 6)
		dwcaOShrineYard(m, P)
		m.SetMat(MatRock)
		m.Lathe(0, 0, .03, .14, [][2]float64{{0, .24}, {.6, .17}, {1, .1}}, 6, P.stoneD, true)
		fwaOTotem(m, P, 0, 0, .16, .34, .06)
		m.SetMat(MatFlat)
		m.Lathe(0, 0, .56, .14, [][2]float64{{0, .04}, {.4, .034}, {1, 0}}, 5, hexc(0x60c8ff), false)
		m.GlowDot(hexc(0xb0e8ff), v3(0, 0, .62), .04)
		nb := 3 + age
		for i := 0; i < nb; i++ {
			a := float64(i) / float64(nb) * 2 * math.Pi
			m.SetMat(MatFlat)
			xpcSpike(m, v3(math.Cos(a)*.2, math.Sin(a)*.2, .03), v3(math.Cos(a)*.26, math.Sin(a)*.26, .2), .02, P.bone)
		}
		if age >= 1 {
			fwaOSkull(m, P, v3(.19, 0, .14), fx(0, 0, 0), .02)
		}
		if age >= 2 {
			fwaOPole(m, P, -.3, .3, 0, .3)
		}
	default:
		return false
	}
	dwcaHordeGrow(m, P, k)
	return true
}

func fwaOAxes(m *Mesh, P fwaBP, c V3, f Frame, s float64) {
	old := m.SetMat(MatPlank)
	for _, d := range []float64{-1, 1} {
		a := c.Add(f.X.Mul(-d * s)).Add(f.Z.Mul(-s))
		b := c.Add(f.X.Mul(d * s)).Add(f.Z.Mul(s))
		fwaBeam(m, a, b, s*.07, P.timber)
		m.SetMat(MatMetal)
		g := FrameAlong(a, b, f.Y)
		m.Extrude(Frame{g.P(s*2.3, 0, 0), g.X, f.Y, g.X.Cross(f.Y)}, [][2]float64{{-s * .3, s * .05}, {s * .3, s * .05}, {s * .5, s * .7}, {0, s * .85}, {-s * .5, s * .7}}, -.004, .004, .002, hexc(0x8a8d95), hexc(0xb0b3bb))
		m.SetMat(MatPlank)
	}
	m.SetMat(old)
}

func fwaOWatch(m *Mesh, P fwaBP, x, y, z, h float64, roof bool) {
	old := m.SetMat(MatLog)
	b, t := .2, .11
	if !roof {
		b, t = .1, .06
	}
	for i := 0; i < 4; i++ {
		sx, sy := []float64{1, -1, -1, 1}[i], []float64{1, 1, -1, -1}[i]
		nx, ny := []float64{-1, -1, 1, 1}[i], []float64{1, -1, -1, 1}[i]
		fwaBeam(m, v3(x+sx*b, y+sy*b, z), v3(x+sx*t, y+sy*t, z+h), b*.11, P.timber)
		fwaBeam(m, v3(x+sx*b*.85, y+sy*b*.85, z+h*.2), v3(x+nx*t*1.15, y+ny*t*1.15, z+h*.72), b*.05, P.wood)
		fwaBeam(m, v3(x+sx*(b+t)/2, y+sy*(b+t)/2, z+h*.5), v3(x+nx*(b+t)/2, y+ny*(b+t)/2, z+h*.5), b*.05, P.wood)
	}
	m.SetMat(MatPlank)
	fwaBx(m, WorldFrame(), x-t*1.5, x+t*1.5, y-t*1.5, y+t*1.5, z+h, z+h+.02, .004, P.wood)
	for dir := 0; dir < 4; dir++ {
		f, l := fwaFaceF(x, y, t*3, t*3, z+h+.02, dir)
		fwaBx(m, f, -l/2, l/2, -.008, 0, 0, t*.5, .002, P.wood.Scale(.9))
		m.SetMat(MatFlat)
		xpcSpike(m, f.P(0, 0, t*.3), f.P(0, t*.7, t*.7), t*.09, P.bone)
		m.SetMat(MatPlank)
	}
	if roof {
		m.SetMat(MatLog)
		for i := 0; i < 4; i++ {
			sx, sy := []float64{1, -1, -1, 1}[i], []float64{1, 1, -1, -1}[i]
			fwaBeam(m, v3(x+sx*t*1.35, y+sy*t*1.35, z+h+.02), v3(x+sx*t*1.2, y+sy*t*1.2, z+h+t*1.5), .008, P.timber)
		}
		fwaOCanopy(m, P, x, y, z+h+t*1.4, t*1.8, t*1.3)
		m.SetMat(MatLog)
		for i := 0; i < 4; i++ {
			sx, sy := []float64{1, -1, -1, 1}[i], []float64{1, 1, -1, -1}[i]
			fwaBeam(m, v3(x+sx*t*1.85, y+sy*t*1.85, z+h+t*1.38), v3(x-sx*t*.2, y-sy*t*.2, z+h+t*2.95), .006, P.timber)
		}
		fwaFlag(m, P, x, y, z+h+t*2.7, .1)
		fwaBeam(m, v3(x+b*1.25, y-.025, z), v3(x+t*1.5, y-.025, z+h), .005, P.timber)
		fwaBeam(m, v3(x+b*1.25, y+.025, z), v3(x+t*1.5, y+.025, z+h), .005, P.timber)
		for i := 1; i < 7; i++ {
			u := float64(i) / 7
			xx := x + b*1.25 + (t*1.5-b*1.25)*u
			fwaBeam(m, v3(xx, y-.025, z+h*u), v3(xx, y+.025, z+h*u), .0035, P.wood)
		}
	}
	pwc4WatchMore(m, P, x, y, z, h, roof)
	m.SetMat(old)
}

func fwaOHold(m *Mesh, P fwaBP) {
	m.SetMat(MatStone)
	m.Lathe(0, 0, 0, .14, [][2]float64{{0, .47}, {1, .43}}, 10, P.stoneD, true)
	m.SetMat(MatLog)
	m.Lathe(0, 0, .14, .26, [][2]float64{{0, .36}, {1, .33}}, 10, P.wood, true)
	m.SetMat(MatMetal)
	m.Lathe(0, 0, .2, .03, [][2]float64{{0, .365}, {1, .36}}, 10, P.iron, false)
	m.Lathe(0, 0, .37, .035, [][2]float64{{0, .34}, {.5, .38}, {1, .34}}, 10, P.iron, true)
	for i := 0; i < 10; i++ {
		a := (float64(i) + .5) / 10 * 2 * math.Pi
		ca, sa := math.Cos(a), math.Sin(a)
		if ca > .85 {
			continue
		}
		xpcSpike(m, v3(ca*.36, sa*.36, .385), v3(ca*.5, sa*.5, .5), .03, P.iron)
	}
	m.SetMat(MatCloth)
	m.Lathe(0, 0, .4, .36, [][2]float64{{0, .34}, {.3, .22}, {.7, .1}, {1, .03}}, 10, P.roof, true)
	m.SetMat(MatLog)
	for i := 0; i < 10; i++ {
		a := float64(i) / 10 * 2 * math.Pi
		fwaBeam(m, v3(math.Cos(a)*.35, math.Sin(a)*.35, .4), v3(-math.Cos(a)*.04, -math.Sin(a)*.04, .82), .011, P.timber)
	}
	m.SetMat(MatMetal)
	m.Lathe(0, 0, .74, .05, [][2]float64{{0, .06}, {1, .09}}, 8, P.iron, true)
	for i := 0; i < 8; i++ {
		a := float64(i) / 8 * 2 * math.Pi
		xpcSpike(m, v3(math.Cos(a)*.08, math.Sin(a)*.08, .79), v3(math.Cos(a)*.15, math.Sin(a)*.15, .9), .016, P.iron)
	}
	fwaFlag(m, P, 0, 0, .79, .2)
	f := Frame{v3(.35, 0, .14), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	fwaODoor(m, P, f, 0, 0, .16, .2)
	fwaSteps(m, P, .36, 0, .24, .14, 4)
	fwaOTusks(m, P, .44, 0, 0, .17, .5, .04)
	fwaBanner(m, P, f, -.17, .26, .06, .16)
	fwaBanner(m, P, f, .17, .26, .06, .16)
	for _, s := range []float64{-1, 1} {
		fwaOWatch(m, P, .3, s*.38, .1, .34, false)
		fwaOWatch(m, P, -.34, s*.34, .1, .4, false)
		fwaTorch(m, P, .46, s*.26, 0, .16)
	}
}

func fwaOCanopy(m *Mesh, P fwaBP, x, y, z0, r, h float64) {
	old := m.SetMat(MatCloth)
	ap := v3(x, y, z0+h)
	cs := []V3{v3(x+r, y+r, z0), v3(x-r, y+r, z0), v3(x-r, y-r, z0), v3(x+r, y-r, z0)}
	for i := 0; i < 4; i++ {
		a, b := cs[i], cs[(i+1)%4]
		em := lerp3(a, b, .5).Add(v3(0, 0, -r*.12))
		fm := a.Add(b).Add(ap).Mul(1.0 / 3).Add(v3(0, 0, -r*.07))
		col := P.roof.Scale(.92 + .08*float64(i%2))
		m.Face(col, a, em, fm)
		m.Face(col.Scale(.96), em, b, fm)
		m.Face(col, a, fm, ap)
		m.Face(col.Scale(1.04), fm, b, ap)
		m.SetMat(MatFlat)
		xpcSpike(m, em, em.Add(v3(0, 0, -r*.2)), r*.04, P.hide.Scale(.8))
		m.SetMat(MatCloth)
	}
	m.SetMat(old)
}

func fwaWheelS(m *Mesh, p V3, r, w, spin float64, wood, iron RGB, spikes bool) {
	old := m.SetMat(MatPlank)
	ax := v3(0, 1, 0)
	base := p.Sub(ax.Mul(w / 2))
	m.LatheAxis(base, ax, w, [][2]float64{{0, r * .9}, {.15, r}, {.85, r}, {1, r * .9}}, 16, iron, false)
	m.LatheAxis(base.Add(ax.Mul(w*.2)), ax, w*.6, [][2]float64{{0, r * .8}, {1, r * .8}}, 16, wood, true)
	m.LatheAxis(base.Sub(ax.Mul(w*.15)), ax, w*1.3, [][2]float64{{0, r * .22}, {1, r * .22}}, 6, iron, true)
	for i := 0; i < 6; i++ {
		a := spin + float64(i)/6*math.Pi
		d := v3(math.Cos(a), 0, math.Sin(a))
		for _, s := range []float64{-1, 1} {
			q := p.Add(ax.Mul(s * w * .32))
			m.Face(wood.Scale(.75), q.Add(d.Mul(r*.86)).Add(v3(0, 0, .0)), q.Sub(d.Mul(r*.86)), q.Sub(d.Mul(r*.86)).Add(d.Cross(ax).Mul(r*.1)), q.Add(d.Mul(r*.86)).Add(d.Cross(ax).Mul(r*.1)))
		}
		if spikes {
			m.SetMat(MatMetal)
			xpcSpike(m, p.Add(d.Mul(r*.96)), p.Add(d.Mul(r*1.28)), w*.3, iron.Scale(1.3))
			xpcSpike(m, p.Sub(d.Mul(r*.96)), p.Sub(d.Mul(r*1.28)), w*.3, iron.Scale(1.3))
			m.SetMat(MatPlank)
		}
	}
	m.SetMat(old)
}

func fwaWall(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	age := max(0, min(3, sfWallAge))
	P := fwaBPal(v22FvaPal(f, pc), f.Key, age)
	h := ternF(fort, 1.02, .8)
	c := v3(.5, .5, 0)
	if P.orc {
		m.SetMat(MatLog)
		m.Lathe(.5, .5, 0, h+.22, [][2]float64{{0, .15}, {.85, .13}, {1, .01}}, 6, P.timber, false)
		if age >= 1 {
			m.SetMat(MatMetal)
			m.Lathe(.5, .5, h*.55, .06, [][2]float64{{0, .15}, {1, .148}}, 6, P.iron, false)
		}
		if fort {
			m.SetMat(MatStone)
			m.Lathe(.5, .5, 0, .26, [][2]float64{{0, .2}, {1, .17}}, 6, P.stoneD, true)
		}
		m.SetMat(MatCloth)
		m.Lathe(.5, .5, h*.25, .035, [][2]float64{{0, .152}, {1, .15}}, 6, hexc(0x5a4632), false)
		if age >= 2 {
			fwaOSkull(m, P, v3(.64, .5, h*.78), Frame{v3(0, 0, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, .035)
		}
		pwcOrcWallPost(m, P, h, age)
	} else {
		m.SetMat(MatStone)
		m.Lathe(.5, .5, 0, h+.1, [][2]float64{{0, .19}, {.08, .19}, {.1, .165}, {1, .16}}, 8, P.stone, true)
		m.SetMat(MatCut)
		m.Lathe(.5, .5, h+.02, .08, [][2]float64{{0, .16}, {.4, .19}, {1, .19}}, 8, P.stoneL, true)
		for i := 0; i < 8 && age >= 1; i += 2 {
			a := (float64(i) + .5) / 8 * 2 * math.Pi
			g := Frame{v3(.5+math.Cos(a)*.17, .5+math.Sin(a)*.17, h+.1), v3(-math.Sin(a), math.Cos(a), 0), v3(math.Cos(a), math.Sin(a), 0), v3(0, 0, 1)}
			fwaBx(m, g, -.04, .04, -.025, .025, 0, .08, .008, P.stoneL)
		}
		pwcAllyWallTower(m, P, h, age)
		fwaRingCourses(m, P, .5, .5, .06, h, .162, 8)
		if fort {
			m.SetMat(MatMetal)
			m.Lathe(.5, .5, h*.62, .03, [][2]float64{{0, .165}, {1, .165}}, 8, P.trim, false)
		}
	}
	for d := 0; d < 8; d++ {
		if mask&(1<<d) == 0 {
			continue
		}
		ax, ay := float64(dirs8[d][0])*.5, float64(dirs8[d][1])*.5
		l := math.Hypot(ax, ay)
		g := Frame{c, v3(ax/l, ay/l, 0), v3(-ay/l, ax/l, 0), v3(0, 0, 1)}
		if P.orc {
			n := int(l/.1) + 1
			for i := 0; i < n; i++ {
				u := .1 + (l-.1)*(float64(i)+.5)/float64(n)
				hh := h * (.92 + .1*float64((i+d)%3)/2)
				p := g.P(u, 0, 0)
				m.SetMat(MatLog)
				lc := P.wood.Scale(.9 + .1*float64(i%2))
				m.Lathe(p.X, p.Y, 0, hh+.12, [][2]float64{{0, .078}, {.12, .074}, {.8, .068}, {.86, .06}, {1, .008}}, 8, lc, false)
				m.SetMat(MatFlat)
				m.Lathe(p.X, p.Y, hh*(.36+.12*float64((i+d)%3)), .006, [][2]float64{{0, .0725}, {1, .0725}}, 8, lc.Scale(.62), false)
				m.Lathe(p.X, p.Y, (hh+.12)*.87, (hh+.12)*.1, [][2]float64{{0, .061}, {1, .016}}, 8, hexc(0xc89a60).Scale(.85), false)
			}
			m.SetMat(MatFlat)
			for i := 0; i < n-1; i++ {
				u := .1 + (l-.1)*(float64(i)+1)/float64(n)
				for _, s := range []float64{-1, 1} {
					fwaBeam(m, g.P(u-.03, s*.077, h*.2), g.P(u+.03, s*.077, h*.2+.03), .005, hexc(0x8a6a42))
					fwaBeam(m, g.P(u-.03, s*.077, h*.2+.03), g.P(u+.03, s*.077, h*.2), .005, hexc(0x8a6a42))
				}
			}
			m.SetMat(MatMetal)
			fwaBx(m, g, .1, l, -.082, .082, h*.5, h*.5+.05, .004, P.iron)
			m.SetMat(MatCloth)
			fwaBx(m, g, .1, l, -.08, .08, h*.2, h*.2+.03, .004, hexc(0x5a4632))
			if fort {
				m.SetMat(MatMetal)
				fwaBx(m, g, .1, l, -.084, .084, h*.78, h*.78+.04, .004, P.iron)
			}
			m.SetMat(MatFlat)
			for _, s := range []float64{-1, 1} {
				if age >= 1 || fort {
					xpcSpike(m, g.P(l*.6, s*.07, h*.55), g.P(l*.6, s*.2, h*.75), .03, ternRGB(fort, P.iron, P.bone))
				}
			}
			pwcOrcWallSeg(m, P, g, l, h, age)
			if fort {
				m.SetMat(MatStone)
				fwaBx(m, g, .1, l, -.11, .11, 0, .24, .01, P.stoneD)
			}
		} else {
			m.SetMat(MatStone)
			fwaBx(m, g, .1, l, -.11, .11, 0, h, .004, P.stone)
			m.SetMat(MatFlat)
			jc := P.stoneD.Scale(.82)
			for _, s := range []float64{-1, 1} {
				row := 0
				for z := .16; z < h-.05; z += .085 {
					m.Face(jc, g.P(.1, s*.1125, z-.003), g.P(l, s*.1125, z-.003), g.P(l, s*.1125, z+.003), g.P(.1, s*.1125, z+.003))
					for u := .1 + ternF(row%2 == 0, .14, .07); u < l-.02; u += .14 {
						m.Face(jc, g.P(u-.003, s*.1125, z-.082), g.P(u+.003, s*.1125, z-.082), g.P(u+.003, s*.1125, z-.003), g.P(u-.003, s*.1125, z-.003))
					}
					row++
				}
				if age >= 1 {
					fwaButtress(m, P, Frame{g.P(0, s*.11, 0), g.X, g.Y.Mul(s), g.Z}, l*.55, h*.62, .05, .03)
				}
			}
			m.SetMat(MatCut)
			fwaBx(m, g, .1, l, -.125, .125, 0, .07, .006, P.stoneD)
			fwaBx(m, g, .1, l, -.13, .13, h-.04, h, .006, P.stoneL)
			for _, s := range []float64{-1, 1} {
				for i := 0; i < 2 && age >= 1; i++ {
					u := .16 + (l-.16)*(float64(i)+.5)/2
					fwaBx(m, g, u-.06, u+.06, s*.13-s*.045, s*.13, h, h+.085, .008, P.stoneL)
				}
				if fort {
					m.SetMat(MatFlat)
					fwaBx(m, g, l*.3-.012, l*.3+.012, s*.11, s*.114, h*.45, h*.45+.12, 0, P.dark)
					m.SetMat(MatCut)
				}
			}
			pwcAllyWallSeg(m, P, g, l, h, age)
		}
	}
	return m
}

func fwaGate(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	age := max(0, min(3, sfWallAge))
	P := fwaBPal(v22FvaPal(f, pc), f.Key, age)
	L := float64(gateLen(BGate))
	h := ternF(fort, 1.3, 1.05)
	x0, x1 := .42, L-.42
	fr := Frame{v3(0, .5, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	for _, x := range []float64{x0, x1} {
		if P.orc {
			m.SetMat(MatLog)
			for i := 0; i < 4; i++ {
				sx, sy := []float64{1, -1, -1, 1}[i], []float64{1, 1, -1, -1}[i]
				m.Lathe(x+sx*.24, .5+sy*.24, 0, h+.3, [][2]float64{{0, .1}, {.85, .085}, {1, .01}}, 6, P.timber, false)
			}
			fwaBx(m, fr, x-.24, x+.24, -.24, .24, 0, h, .01, P.wood)
			m.SetMat(MatMetal)
			fwaBx(m, fr, x-.26, x+.26, -.26, .26, h*.6, h*.6+.07, .006, P.iron)
			m.SetMat(MatPlank)
			fwaBx(m, fr, x-.33, x+.33, -.33, .33, h, h+.05, .01, P.wood.Scale(1.1))
			m.SetMat(MatCloth)
			if age >= 2 {
				fwaOCanopy(m, P, x, .5, h+.28, .36, .3)
			}
			m.SetMat(MatFlat)
			for _, s := range []float64{-1, 1} {
				xpcSpike(m, v3(x, .5+s*.26, h*.66), v3(x, .5+s*.47, h*.9), .05, ternRGB(fort, P.iron, P.bone))
			}
			if age >= 1 {
				fwaTorch(m, P, x, .5-.3, h+.05, .14)
			}
			if age >= 2 {
				fwaOSkull(m, P, v3(x, .5-.25, h*.4), Frame{v3(0, 0, 0), v3(1, 0, 0), v3(0, -1, 0), v3(0, 0, 1)}, .04)
			}
			pwcOrcGateTower(m, P, x, h, age)
		} else {
			m.SetMat(MatStone)
			m.Lathe(x, .5, 0, h, [][2]float64{{0, .4}, {.06, .4}, {.09, .36}, {1, .34}}, 4, P.stone, true)
			m.SetMat(MatFlat)
			for z := .14; z < h-.03; z += .08 {
				t := (z/h - .09) / .91
				m.Lathe(x, .5, z, .006, [][2]float64{{0, (.36 - .02*t) * 1.01}, {1, (.36 - .02*t) * 1.01}}, 4, P.stoneD.Scale(.82), false)
			}
			m.SetMat(MatCut)
			m.Lathe(x, .5, h, .07, [][2]float64{{0, .34}, {.5, .4}, {1, .4}}, 4, P.stoneL, true)
			for i := 0; i < 4; i++ {
				a := float64(i)*math.Pi/2 + math.Pi/4
				g := Frame{v3(x+math.Cos(a)*.28, .5+math.Sin(a)*.28, h+.07), v3(-math.Sin(a), math.Cos(a), 0), v3(math.Cos(a), math.Sin(a), 0), v3(0, 0, 1)}
				for _, u := range []float64{-.17, 0, .17} {
					if age == 0 && u != 0 {
						continue
					}
					fwaBx(m, g, u-.06, u+.06, -.05, 0, 0, .09, .008, P.stoneL)
				}
				g2 := Frame{v3(x+math.Cos(a)*.25, .5+math.Sin(a)*.25, 0), g.X, g.Y, g.Z}
				fwaWin(m, P, g2, 0, h*.55, .07, .16, true)
			}
			m.SetMat(MatStone)
			m.Lathe(x, .5, h+.07, .14, [][2]float64{{0, .25}, {1, .24}}, 4, P.stone, true)
			if age >= 1 {
				m.SetMat(MatSlate)
				m.Lathe(x, .5, h+.2, .46, [][2]float64{{0, .34}, {.16, .26}, {1, 0}}, 4, P.roof, false)
			}
			if age >= 3 {
				fwaFlag(m, P, x, .5, h+.62, .22)
			}
			pwcAllyGateTower(m, P, x, h, age)
			if fort {
				m.SetMat(MatMetal)
				m.Lathe(x, .5, h*.75, .04, [][2]float64{{0, .35}, {1, .35}}, 4, P.trim, false)
			}
		}
	}
	a0, a1 := x0+.22, x1-.22
	if P.orc {
		m.SetMat(MatLog)
		fwaBx(m, fr, a0, a1, -.12, .12, h-.24, h-.02, .02, P.wood)
		m.SetMat(MatFlat)
		mid := (a0 + a1) / 2
		m.BevelBox(fr.At(mid, -.13, h-.13), .09, .04, .1, .03, P.bone, P.bone)
		gF := Frame{v3(mid, .5-.12, 0), v3(1, 0, 0), v3(0, -1, 0), v3(0, 0, 1)}
		gB := Frame{v3(mid, .5+.12, 0), v3(-1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
		for _, s := range []float64{-1, 1} {
			if age >= 1 {
				fwaOBanner(m, P, gF, s*.5, h-.04, .16, .3)
				fwaOBanner(m, P, gB, s*.5, h-.04, .16, .3)
			}
			fwaSpike(m, v3(mid+s*.08, .37, h-.1), v3(mid+s*.4, .34, h+.14), v3(0, 0, -.06), .04, P.bone)
			fwaSpike(m, v3(a0+.02, .5+s*.1, h-.02), v3(a0+.3, .5+s*.1, h+.2), v3(-.08, 0, .04), .04, P.bone)
			fwaSpike(m, v3(a1-.02, .5+s*.1, h-.02), v3(a1-.3, .5+s*.1, h+.2), v3(.08, 0, .04), .04, P.bone)
		}
	} else {
		m.SetMat(MatStone)
		fwaBx(m, fr, a0, a1, -.14, .14, h-.3, h, .006, P.stone)
		m.SetMat(MatCut)
		fwaBx(m, fr, a0, a1, -.16, .16, h-.04, h, .006, P.stoneL)
		n := int((a1 - a0) / .22)
		for i := 0; i < n; i++ {
			u := a0 + (a1-a0)*(float64(i)+.5)/float64(n)
			for _, s := range []float64{-1, 1} {
				fwaBx(m, fr, u-.06, u+.06, s*.16-s*.05, s*.16, h, h+.09, .008, P.stoneL)
			}
		}
		for _, s := range []float64{-1, 1} {
			m.Extrude(Frame{v3(ternF(s < 0, a0, a1), .5, h-.3), v3(-s, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{0, 0}, {0, -.22}, {-.07, -.1}, {-.2, 0}}, -.13, .13, .006, P.stoneL, P.stoneL)
		}
		m.SetMat(MatCut)
		for u := a0 + .06; u < a1-.03; u += .11 {
			for _, s := range []float64{-1, 1} {
				fwaBx(m, fr, u-.022, u+.022, s*.14, s*.175, h-.1, h-.04, .004, P.stoneL.Scale(.95))
			}
		}
		g := Frame{v3((a0+a1)/2, .5-.14, 0), v3(1, 0, 0), v3(0, -1, 0), v3(0, 0, 1)}
		g2 := Frame{v3((a0+a1)/2, .5+.14, 0), v3(-1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
		if age >= 1 {
			fwaBanner(m, P, g, 0, h-.02, .2, .28)
			fwaBanner(m, P, g2, 0, h-.02, .2, .28)
		}
		pwcAllyGateBridge(m, P, a0, a1, h, age)
	}
	if !open {
		dh := h - .3
		if P.orc {
			dh = h - .24
		}
		m.SetMat(MatPlank)
		mid := (a0 + a1) / 2
		for _, s := range []float64{-1, 1} {
			xa, xb := mid, mid+s*(a1-a0)/2
			fwaBx(m, fr, math.Min(xa, xb)+.01, math.Max(xa, xb), -.035, .035, .02, dh, .006, P.wood)
			m.SetMat(MatMetal)
			for _, t := range []float64{.2, .5, .8} {
				fwaBx(m, fr, math.Min(xa, xb)+.01, math.Max(xa, xb), -.042, .042, dh*t, dh*t+.045, .004, P.iron)
			}
			if P.orc {
				for i := 0; i < 3; i++ {
					u := mid + s*(a1-a0)/2*(float64(i)+.5)/3
					xpcSpike(m, v3(u, .46, dh*.66), v3(u, .34, dh*.7), .03, P.iron)
					xpcSpike(m, v3(u, .54, dh*.66), v3(u, .66, dh*.7), .03, P.iron)
				}
			}
			m.SetMat(MatPlank)
		}
	} else if !P.orc {
		m.SetMat(MatMetal)
		n := int((a1 - a0) / .14)
		for i := 0; i <= n; i++ {
			u := a0 + (a1-a0)*float64(i)/float64(n)
			xpcSpike(m, v3(u, .5, h-.3), v3(u, .5, h-.44), .02, P.iron)
		}
	}
	if axis == 1 {
		m.Transform(func(v V3) V3 {
			return v3(v.Y, v.X, v.Z)
		})
	}
	return m
}

func (b *fwbB) cornice(x, y, w, d, z float64, col RGB, n int) {
	m := b.m
	m.SetMat(MatCut)
	b.tier(x, y, 0, [][4]float64{{z - 0.025, w * 1.02, d * 1.02, 0.01}, {z, w * 1.08, d * 1.08, 0.012}, {z + 0.02, w * 1.08, d * 1.08, 0.012}}, col)
	for _, f := range []struct {
		fr Frame
		l  float64
	}{{fwbWF(x+w/2, y, 0, 0), d}, {fwbWF(x, y+d/2, 0, math.Pi/2), w}, {fwbWF(x-w/2, y, 0, math.Pi), d}, {fwbWF(x, y-d/2, 0, -math.Pi/2), w}} {
		l := f.l
		for i := 0; i < n; i++ {
			u := -l/2 + l*(float64(i)+0.5)/float64(n)
			m.BevelBox(Frame{f.fr.P(u, 0.012, z-0.035), f.fr.X, f.fr.Y, f.fr.Z}, 0.012, 0.014, 0.014, 0.003, col.Scale(0.9), col)
		}
	}
}

func fwbAgeDeco(b *fwbB) {
	if b.age == 0 || b.c.S < 2 {
		return
	}
	m := b.m
	n := 2 * b.age
	lgGen := b.fac == 2 && (b.k == BShieldGen || b.k == BPowerGen)
	if b.fac == 2 && !lgGen {
		n = b.age
	}
	for i := 0; i < n; i++ {
		an := float64(i)/float64(n)*2*math.Pi + 0.4 + 0.3*b.rnd()
		if math.Cos(an) > 0.3 && math.Sin(an) > -0.3 {
			an += math.Pi
		}
		r := 0.44
		x, y := math.Cos(an)*r, math.Sin(an)*r
		switch b.fac {
		case 0:
			switch i % 3 {
			case 0:
				udGrave(b, x, y, 0.06, an, i%3)
			case 1:
				m.SetMat(MatPlank)
				fwbRod(m, v3(x, y, 0.02), v3(x, y, 0.13), 0.008, 0.006, 4, b.woodD)
				fwbSkull(m, v3(x, y, 0.15), v3(math.Cos(an), math.Sin(an), 0), 0.04, b.bone, b.glow)
			default:
				m.SetMat(MatRock)
				fwbClaw(m, []V3{v3(x, y, 0.02), v3(x*1.04, y*1.04, 0.08), v3(x*0.98, y*0.98, 0.15)}, 0.018, b.bone)
			}
		case 1:
			switch i % 3 {
			case 0:
				m.SetMat(MatMarble)
				b.poly(x, y, 5, an, [][2]float64{{0.02, 0.025}, {0.1, 0.018}, {0.12, 0.004}}, b.trim)
				m.SetMat(MatFlat)
				m.GlowDot(b.glow, v3(x, y, 0.08), 0.01)
			case 1:
				m.SetMat(MatPlank)
				fwbRod(m, v3(x, y, 0.02), v3(x, y, 0.16), 0.007, 0.006, 5, b.woodD)
				fwbClaw(m, []V3{v3(x, y, 0.16), v3(x+0.03, y, 0.18), v3(x+0.04, y, 0.15)}, 0.006, b.woodD)
				neLantern(b, v3(x+0.04, y, 0.15), 0.02)
			default:
				neCanopy(b, v3(x, y, 0.05), 0.04, 0.05, b.leaf)
			}
		default:
			if lgGen && i%2 == 0 {
				fwbCrystal(m, v3(x, y, 0.02), 0.022, 0.09, b.glow)
				break
			}
			m.SetMat(MatMetal)
			fwbClaw(m, []V3{v3(x, y, 0.02), v3(x, y, 0.08), v3(x*1.05, y*1.05, 0.14)}, 0.02, b.stoneD.Scale(1.4))
		}
	}
}

func (b *fwbB) rockHill(x, y, r, h float64, col RGB) {
	m := b.m
	m.SetMat(MatRock)
	b.poly(x, y, 7, 0.4, [][2]float64{{0.02, r * 0.78}, {h * 0.4, r * 0.66}, {h * 0.72, r * 0.4}, {h * 0.86, r * 0.12}}, col)
	for i := 0; i < 13; i++ {
		an := float64(i)*0.5 + 0.3*b.rnd()
		k := 0.6 + 0.4*b.rnd()
		p := v3(x+math.Cos(an)*r*k, y+math.Sin(an)*r*k, 0.02+h*0.5*(1-k))
		s := r * (0.26 + 0.16*b.rnd())
		fwbRock(m, p, p.Add(v3(0, 0, s*1.1)), s*0.7, s, s*0.5, 6, col.Scale(0.85+0.3*b.rnd()))
	}
	for i := 0; i < 4; i++ {
		an := float64(i)*1.6 + 0.7
		p := v3(x+math.Cos(an)*r*0.35, y+math.Sin(an)*r*0.35, h*0.7)
		fwbRock(m, p, p.Add(v3(0, 0, r*0.25)), r*0.14, r*0.2, r*0.1, 6, col.Scale(1.05))
	}
	m.SetMat(MatFlat)
	for _, z := range []float64{0.3, 0.55} {
		for i := 0; i < 3; i++ {
			an := float64(i)*0.6 - 0.2
			rr := r * (1 - 0.5*z)
			m.Groove(v3(x+math.Cos(an)*rr, y+math.Sin(an)*rr, h*z), v3(x+math.Cos(an+0.5)*rr, y+math.Sin(an+0.5)*rr, h*z+0.01), v3(math.Cos(an+0.25), math.Sin(an+0.25), 0.3), 0.01, col.Scale(0.55))
		}
	}
}

func lgTower(b *fwbB, x, y, z, h, w float64) float64 {
	m := b.m
	a := b.age
	m.SetMat(MatRock)
	b.tier(x, y, 0, [][4]float64{{z, w * 2.1, w * 2.1, w * 0.35}, {z + 0.06, w * 1.9, w * 1.9, w * 0.3}, {z + 0.065, w * 1.6, w * 1.6, w * 0.25}, {z + 0.1, w * 1.5, w * 1.5, w * 0.22}}, b.stoneD)
	for i := 0; i < 5; i++ {
		an := float64(i)*1.25 + 0.3
		p := v3(x+math.Cos(an)*w*1.05, y+math.Sin(an)*w*1.05, z)
		fwbRock(m, p, p.Add(v3(0, 0, w*0.4)), w*0.25, w*0.3, w*0.12, 5, b.stoneD.Scale(0.9))
	}
	z0 := z + 0.1
	m.SetMat(MatMetal)
	b.poly(x, y, 8, math.Pi/8, [][2]float64{{z0, w * 0.75}, {z0 + h*0.35, w * 0.62}, {z0 + h*0.37, w * 0.7}, {z0 + h*0.4, w * 0.58}, {z0 + h*0.72, w * 0.5}, {z0 + h*0.74, w * 0.58}, {z0 + h*0.77, w * 0.46}, {z0 + h, w * 0.4}}, b.stone)
	for i := 0; i < 4; i++ {
		an := float64(i)*math.Pi/2 + math.Pi/4
		ca, sa := math.Cos(an), math.Sin(an)
		m.SetMat(MatMetal)
		m.Extrude(Frame{v3(x+ca*w*0.6, y+sa*w*0.6, z0), v3(ca, sa, 0), v3(-sa, ca, 0), v3(0, 0, 1)}, [][2]float64{{0, 0}, {w * 0.45, 0}, {w * 0.1, h * 0.55}, {w * 0.22, h * 0.7}, {0, h * 0.6}}, -0.015, 0.015, 0.004, b.stoneD.Scale(1.2), b.metal)
		m.SetMat(MatRock)
		fwbClaw(m, []V3{v3(x+ca*w*0.75, y+sa*w*0.75, z0+h*0.68), v3(x+ca*w*0.95, y+sa*w*0.95, z0+h*0.8), v3(x+ca*w*0.9, y+sa*w*0.9, z0+h*0.92)}, w*0.08, b.stoneD.Scale(1.4))
	}
	for i := 0; i < 2; i++ {
		an := float64(i) * math.Pi / 2
		f := fwbWF(x+math.Cos(an)*w*0.6, y+math.Sin(an)*w*0.6, 0, an)
		for _, zz := range []float64{0.2, 0.55} {
			for _, u := range []float64{-0.4, 0.4} {
				m.Stud(f.P(u*w, 0.02, z0+h*zz), f.Y, 0.008, 0.006, b.metal.Scale(1.3))
			}
		}
		b.slit(Frame{f.O.Add(f.Y.Mul(0.01)), f.X, f.Y, f.Z}, 0, z0+h*0.55, w*0.22, h*0.16, b.glow)
		m.SetMat(MatFlat)
		m.Glow(b.glow.Scale(0.75), f.P(-w*0.5, 0.012, z0+h*0.25), f.P(w*0.5, 0.012, z0+h*0.25), f.P(w*0.5, 0.012, z0+h*0.27), f.P(-w*0.5, 0.012, z0+h*0.27))
	}
	m.SetMat(MatMetal)
	for _, zz := range []float64{0.37, 0.74} {
		n := 8 + 4*min(a, 2)
		for i := 0; i < n; i++ {
			an := float64(i) * 2 * math.Pi / float64(n)
			r := w * ternF(zz < 0.5, 0.7, 0.58)
			fwbClaw(m, []V3{v3(x+math.Cos(an)*r, y+math.Sin(an)*r, z0+h*zz), v3(x+math.Cos(an)*r*1.25, y+math.Sin(an)*r*1.25, z0+h*zz+0.04)}, 0.01, b.metal)
		}
	}
	top := z0 + h
	lgHorns(b, x, y, top-0.02, math.Pi/4, w*0.9, b.stoneD)
	if a >= 2 {
		for i := 0; i < 2; i++ {
			an := float64(i)*math.Pi + math.Pi/4
			p := v3(x+math.Cos(an)*w*1.25, y+math.Sin(an)*w*1.25, z+0.04)
			fwbCrystal(m, p, w*0.12, w*0.5, b.glow)
			m.SetMat(MatMetal)
			for k := 0; k < 4; k++ {
				t := float64(k+1) / 5
				q := p.Add(v3(x, y, top*0.6).Sub(p).Mul(t))
				m.Torus(q, ternV3(k%2 == 0, v3(1, 0, 0), v3(0, 1, 0)), 0.012, 0.004, 6, 3, b.metal)
			}
		}
	}
	return top
}

func fwbCrystalTip(m *Mesh, p, dir V3, l float64, col RGB) {
	old := m.SetMat(MatMetal)
	xpcSpike(m, p, p.Add(dir.Norm().Mul(l)), l*0.3, col)
	m.SetMat(old)
}

func fwbNgon(rx, ry float64, n int, rot float64) [][2]float64 {
	out := make([][2]float64, n)
	for i := range out {
		a := rot + 2*math.Pi*float64(i)/float64(n)
		out[i] = [2]float64{math.Cos(a) * rx, math.Sin(a) * ry}
	}
	return out
}

func fwbRod(m *Mesh, a, b V3, r0, r1 float64, n int, col RGB) {
	n = dwcbRound(n)
	if r1 < 1e-4 {
		r1 = 1e-4
	}
	m.SweepF([]V3{a, b}, v3(0, 0, 1), func(i int, t float64) [][2]float64 {
		r := r0 + (r1-r0)*t
		return fwbNgon(r, r, n, math.Pi/float64(n))
	}, col, true)
}

func fwbPath(m *Mesh, pts []V3, r0, r1, mid float64, n int, col RGB) {
	n = dwcbRound(n)
	path := Spline(pts, 3)
	m.SweepF(path, v3(0, 0, 1), func(i int, t float64) [][2]float64 {
		r := (r0 + (r1-r0)*t) * (1 + (mid-1)*math.Sin(t*math.Pi))
		if r < 1e-4 {
			r = 1e-4
		}
		return fwbNgon(r, r, n, math.Pi/float64(n))
	}, col, true)
}

func fwbClaw(m *Mesh, pts []V3, w float64, col RGB) {
	path := Spline(pts, 3)
	m.SweepF(path, v3(0, 0, 1), func(i int, t float64) [][2]float64 {
		r := w * (1 - t*0.95)
		if w >= 0.02 {
			return fwbNgon(r, r*0.78, 10, 0)
		}
		return [][2]float64{{0, -r * 0.7}, {r, 0}, {0, r * 0.7}, {-r, 0}}
	}, col, true)
}

func fwbBeam(m *Mesh, a, b V3, w, h float64, col RGB) {
	f := FrameAlong(a, b, v3(0, 0, 1))
	l := b.Sub(a).Len()
	m.BevelBox(Frame{a.Add(b).Mul(0.5), f.X, f.Y, f.Z}, l/2, w/2, h/2, math.Min(w, h)*0.18, col, col.Scale(1.12))
}

func fwbCrystal(m *Mesh, p V3, r, h float64, col RGB) {
	old := m.SetMat(MatCrystal)
	f := Frame{p, v3(0, 0, 1), v3(1, 0, 0), v3(0, 1, 0)}
	m.LoftF(f, []float64{0, h * 0.3, h * 0.7, h}, [][][2]float64{fwbNgon(r*0.05, r*0.05, 6, 0), fwbNgon(r, r, 6, 0), fwbNgon(r*0.8, r*0.8, 6, 0.3), fwbNgon(r*0.04, r*0.04, 6, 0.3)}, col, true)
	m.SetMat(old)
}

func fwbFlame(m *Mesh, p V3, r, h float64, col RGB) {
	dwcbFlame(m, p, r, h, col)
}

func fwbSkull(m *Mesh, p, fw V3, s float64, bone, glow RGB) {
	fw = v3(fw.X, fw.Y, 0).Norm()
	if fw.Len() < 0.5 {
		fw = v3(1, 0, 0)
	}
	lf := v3(-fw.Y, fw.X, 0)
	f := Frame{p.Add(v3(0, 0, -s*0.5)), v3(0, 0, 1), lf, fw}
	sec := func(w, fr, bk float64) [][2]float64 {
		return [][2]float64{{0, fr}, {w * 0.7, fr * 0.75}, {w, 0}, {w * 0.75, -bk * 0.7}, {0, -bk}, {-w * 0.75, -bk * 0.7}, {-w, 0}, {-w * 0.7, fr * 0.75}}
	}
	old := m.SetMat(MatRock)
	m.LoftF(f, []float64{0, s * 0.16, s * 0.36, s * 0.62, s * 0.86, s}, [][][2]float64{sec(s*0.16, s*0.3, s*0.02), sec(s*0.22, s*0.36, s*0.1), sec(s*0.33, s*0.38, s*0.34), sec(s*0.38, s*0.4, s*0.42), sec(s*0.3, s*0.3, s*0.36), sec(s*0.1, s*0.1, s*0.14)}, bone, true)
	P := func(x, y, z float64) V3 {
		return p.Add(fw.Mul(x * s)).Add(lf.Mul(y * s)).Add(v3(0, 0, z*s))
	}
	m.SetMat(MatFlat)
	dk := hexc(0x15121a)
	for _, d := range []float64{-1, 1} {
		m.Face(dk, P(0.39, d*0.06, 0.16), P(0.36, d*0.25, 0.18), P(0.35, d*0.24, 0.02), P(0.385, d*0.08, -0.02))
		if glow != (RGB{}) {
			m.GlowDot(glow, P(0.395, d*0.15, 0.08), s*0.055)
		}
	}
	m.Face(dk, P(0.4, 0, -0.02), P(0.385, 0.05, -0.14), P(0.385, -0.05, -0.14))
	for i := -2; i <= 2; i++ {
		y := float64(i) * 0.055
		m.Face(bone.Scale(1.15), P(0.34, y-0.02, -0.24), P(0.34, y+0.02, -0.24), P(0.33, y+0.018, -0.36), P(0.33, y-0.018, -0.36))
	}
	m.Face(dk, P(0.325, -0.14, -0.25), P(0.325, 0.14, -0.25), P(0.31, 0.12, -0.37), P(0.31, -0.12, -0.37))
	m.SetMat(old)
}

type fwbB struct {
	m                                                                                               *Mesh
	c                                                                                               *SFBCtx
	k                                                                                               BKind
	age                                                                                             int
	seed                                                                                            uint32
	fac                                                                                             int
	stone, stoneD, roof, roofD, wood, woodD, bone, trim, dark, glow, team, metal, leaf, leafD, soil RGB
}

func fwbNewB(k BKind, c *SFBCtx) *fwbB {
	b := &fwbB{m: NewMesh(), c: c, k: k, age: c.Age, seed: uint32(k)*2654435761 + 977}
	b.m.ZBuf = true
	b.glow, b.team = c.Glow, c.PC
	switch c.F.Key {
	default:
		b.stone, b.stoneD = hexc(0x63667a), hexc(0x40435a)
		b.roof, b.roofD = hexc(0x4d4179).Mix(c.PC, 0.2), hexc(0x2c2b48)
		b.wood, b.woodD = hexc(0x51443f), hexc(0x33292a)
		b.bone, b.trim, b.dark = hexc(0xcfc7ab), hexc(0x8f947f), hexc(0x12151d)
		b.metal, b.leaf, b.leafD, b.soil = hexc(0x747a84), hexc(0x56704a), hexc(0x33402f), hexc(0x35333b)
	}
	return b
}

func (b *fwbB) rnd() float64 {
	b.seed = b.seed*1664525 + 1013904223
	return float64(b.seed>>8&0xffff) / 65535
}

func (b *fwbB) finish(m *Mesh) bool {
	s := b.c.S
	b.m.Transform(func(v V3) V3 {
		return v3(s/2+v.X*s, s/2+v.Y*s, v.Z*s)
	})
	m.ZBuf = true
	m.Append(b.m)
	return true
}

func (b *fwbB) ground(col RGB, mat Mat) {
	b.m.SetMat(mat)
	h, c := 0.485, 0.07
	b.m.ExtrudeZ(WorldFrame(), [][2]float64{{-h + c, -h}, {h - c, -h}, {h, -h + c}, {h, h - c}, {h - c, h}, {-h + c, h}, {-h, h - c}, {-h, -h + c}}, 0, 0.022, 0.006, col.Scale(0.7), col)
	b.groundDeco(col)
}

func (b *fwbB) box(x, y, z0, w, d, h, bv float64, side, top RGB) {
	b.m.BevelBox(WorldFrame().At(x, y, z0+h/2), w/2, d/2, h/2, bv, side, top)
}

func (b *fwbB) boxA(x, y, z0, w, d, h, bv, yaw float64, side, top RGB) {
	b.m.BevelBox(WorldFrame().At(x, y, z0+h/2).Yaw(yaw), w/2, d/2, h/2, bv, side, top)
}

func (b *fwbB) tier(x, y, yaw float64, lv [][4]float64, col RGB) {
	s, c := math.Sincos(yaw)
	f := Frame{v3(x, y, 0), v3(0, 0, 1), v3(c, s, 0), v3(-s, c, 0)}
	xs := make([]float64, len(lv))
	secs := make([][][2]float64, len(lv))
	for i, l := range lv {
		xs[i] = l[0]
		secs[i] = secOctC(math.Max(l[1], 0.004), math.Max(l[2], 0.004), l[3])
	}
	b.m.LoftF(f, xs, secs, col, true)
}

func (b *fwbB) poly(x, y float64, n int, rot float64, lv [][2]float64, col RGB) {
	f := Frame{v3(x, y, 0), v3(0, 0, 1), v3(1, 0, 0), v3(0, 1, 0)}
	xs := make([]float64, len(lv))
	secs := make([][][2]float64, len(lv))
	for i, l := range lv {
		xs[i] = l[0]
		r := math.Max(l[1], 0.002)
		secs[i] = fwbNgon(r, r, n, rot)
	}
	b.m.LoftF(f, xs, secs, col, true)
}

func fwbWF(x, y, z, ang float64) Frame {
	s, c := math.Sincos(ang)
	return Frame{v3(x, y, z), v3(-s, c, 0), v3(c, s, 0), v3(0, 0, 1)}
}

func (b *fwbB) lancet(f Frame, u, v, w, h float64, frame, light RGB) {
	m := b.m
	pt := func(ww, hh, o, dv float64) []V3 {
		return []V3{f.P(u-ww, o, v-dv), f.P(u+ww, o, v-dv), f.P(u+ww, o, v+hh*0.62), f.P(u, o, v+hh), f.P(u-ww, o, v+hh*0.62)}
	}
	old := m.SetMat(MatFlat)
	m.Face(frame, pt(w*0.72, h*1.16, 0.004, h*0.06)...)
	m.Glow(light, pt(w*0.5, h, 0.008, 0)...)
	m.Face(frame, f.P(u-w*0.05, 0.011, v), f.P(u+w*0.05, 0.011, v), f.P(u+w*0.05, 0.011, v+h*0.92), f.P(u-w*0.05, 0.011, v+h*0.92))
	m.SetMat(MatCut)
	m.BevelBox(Frame{f.P(u, 0.012, v-h*0.09), f.X, f.Y, f.Z}, w*0.78, 0.014, h*0.035, 0.004, frame.Scale(1.3), frame.Scale(1.5))
	m.SetMat(old)
}

func (b *fwbB) slit(f Frame, u, v, w, h float64, light RGB) {
	old := b.m.SetMat(MatFlat)
	b.m.Face(b.dark, f.P(u-w*0.7, 0.004, v-h*0.6), f.P(u+w*0.7, 0.004, v-h*0.6), f.P(u+w*0.7, 0.004, v+h*0.6), f.P(u-w*0.7, 0.004, v+h*0.6))
	b.m.Glow(light, f.P(u-w/2, 0.008, v-h/2), f.P(u+w/2, 0.008, v-h/2), f.P(u+w/2, 0.008, v+h/2), f.P(u-w/2, 0.008, v+h/2))
	b.m.SetMat(old)
}

func (b *fwbB) door(f Frame, u, v, w, h float64, frame, leafCol RGB) {
	m := b.m
	old := m.SetMat(MatFlat)
	m.Face(b.dark, f.P(u-w/2, 0.005, v), f.P(u+w/2, 0.005, v), f.P(u+w/2, 0.005, v+h*0.7), f.P(u+w*0.25, 0.005, v+h*0.95), f.P(u, 0.005, v+h), f.P(u-w*0.25, 0.005, v+h*0.95), f.P(u-w/2, 0.005, v+h*0.7))
	m.SetMat(MatPlank)
	for _, d := range []float64{-1, 1} {
		m.Face(leafCol, f.P(u+d*0.008, 0.009, v), f.P(u+d*w*0.46, 0.009, v), f.P(u+d*w*0.46, 0.009, v+h*0.68), f.P(u+d*w*0.24, 0.009, v+h*0.9), f.P(u+d*0.008, 0.009, v+h*0.94))
		m.SetMat(MatMetal)
		for _, t := range []float64{0.2, 0.55} {
			m.Face(b.metal, f.P(u+d*0.012, 0.012, v+h*t), f.P(u+d*w*0.44, 0.012, v+h*t), f.P(u+d*w*0.44, 0.012, v+h*(t+0.05)), f.P(u+d*0.012, 0.012, v+h*(t+0.05)))
		}
		m.SetMat(MatPlank)
	}
	m.SetMat(MatCut)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(Frame{f.P(u+d*(w/2+w*0.09), 0.018, v+h*0.38), f.X, f.Y, f.Z}, w*0.09, 0.022, h*0.38, 0.006, frame, frame.Scale(1.2))
		fwbBeam(m, f.P(u+d*(w/2+w*0.06), 0.02, v+h*0.76), f.P(u+d*w*0.02, 0.02, v+h*1.08), w*0.13, 0.04, frame.Scale(1.08))
	}
	m.SetMat(old)
}

func (b *fwbB) banner(f Frame, u, v, w, h float64) {
	m := b.m
	old := m.SetMat(MatCloth)
	o := 0.016
	m.Face(b.team, f.P(u-w/2, o, v), f.P(u+w/2, o, v), f.P(u+w/2, o, v-h), f.P(u, o, v-h*0.82), f.P(u-w/2, o, v-h))
	m.Face(b.team.Mix(b.bone, 0.7), f.P(u, o+0.003, v-h*0.2), f.P(u+w*0.24, o+0.003, v-h*0.42), f.P(u, o+0.003, v-h*0.64), f.P(u-w*0.24, o+0.003, v-h*0.42))
	m.SetMat(MatMetal)
	fwbBeam(m, f.P(u-w*0.62, o+0.004, v+0.006), f.P(u+w*0.62, o+0.004, v+0.006), 0.012, 0.012, b.metal)
	m.SetMat(old)
}

func (b *fwbB) flag(x, y, z, h float64) {
	m := b.m
	old := m.SetMat(MatMetal)
	fwbRod(m, v3(x, y, z), v3(x, y, z+h), 0.006, 0.004, 5, b.metal)
	m.SetMat(MatCloth)
	m.Face(b.team, v3(x, y, z+h), v3(x, y+h*0.5, z+h*0.9), v3(x, y+h*0.32, z+h*0.78), v3(x, y+h*0.5, z+h*0.66), v3(x, y, z+h*0.6))
	m.SetMat(old)
}

func (b *fwbB) brazier(x, y, z, s float64, fire RGB) {
	m := b.m
	old := m.SetMat(MatMetal)
	for i := 0; i < 3; i++ {
		a := float64(i)*2*math.Pi/3 + 0.5
		fwbRod(m, v3(x+math.Cos(a)*s*0.5, y+math.Sin(a)*s*0.5, z), v3(x+math.Cos(a)*s*0.2, y+math.Sin(a)*s*0.2, z+s), s*0.07, s*0.05, 4, b.metal.Scale(0.7))
	}
	b.poly(x, y, 6, 0, [][2]float64{{z + s*0.9, s * 0.2}, {z + s*1.15, s * 0.5}, {z + s*1.3, s * 0.55}}, b.metal)
	fwbFlame(m, v3(x, y, z+s*1.25), s*0.4, s*1.3, fire)
	m.SetMat(old)
}

func (b *fwbB) steps(f Frame, u, w, d, h float64, n int, col RGB) {
	old := b.m.SetMat(MatCut)
	for i := 0; i < n; i++ {
		t := float64(n-i) / float64(n)
		b.m.BevelBox(Frame{f.P(u, d*t/2, h*float64(i+1)/float64(n)/2), f.X, f.Y, f.Z}, w/2, d*t/2, h*float64(i+1)/float64(n)/2, 0.004, col.Scale(0.85), col)
	}
	b.m.SetMat(old)
}

func (b *fwbB) roofHip(x, y, w, d, z, h float64, n int, ridge float64, col RGB) {
	old := b.m.SetMat(MatSlate)
	n *= 2
	defer b.hipTiles(x, y, w, d, z, h, n, ridge, col)
	for i := 0; i < n; i++ {
		t0, t1 := float64(i)/float64(n), float64(i+1)/float64(n)
		k0, k1 := 1-t0*0.96+0.02, 1-t1*0.96
		w0, w1 := w*k0, w*k1
		d0, d1 := d*k0, d*k1
		if ridge > 0 {
			if w >= d {
				w0, w1 = w*(ridge+(1-ridge)*k0), w*(ridge+(1-ridge)*k1)
			} else {
				d0, d1 = d*(ridge+(1-ridge)*k0), d*(ridge+(1-ridge)*k1)
			}
		}
		b.tier(x, y, 0, [][4]float64{{z + h*t0, w0, d0, 0.004}, {z + h*t1, w1, d1, 0.004}}, col.Scale(0.9+0.2*t0))
	}
	b.m.SetMat(old)
}

func (b *fwbB) roofGable(x, y, w, d, z, h float64, axis int, col, gable RGB) {
	old := b.m.SetMat(MatSlate)
	f := Frame{v3(x, y, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	span, l := w, d
	if axis == 0 {
		f = Frame{v3(x, y, z), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
		span, l = d, w
	}
	prof := [][2]float64{{-span / 2, 0}, {span / 2, 0}, {span / 2, 0.02}, {0, h}, {-span / 2, 0.02}}
	b.m.Extrude(f, prof, -l/2, l/2, 0.006, col, gable)
	b.m.SetMat(old)
	b.gableTiles(x, y, w, d, z, h, axis, col, gable)
}

func (b *fwbB) skull(f Frame, u, v, s float64) {
	fwbSkull(b.m, f.P(u, s*0.12, v), f.Y, s, b.bone, b.glow)
}

func (b *fwbB) crystalOrb(x, y, z, r, h float64) {
	fwbCrystal(b.m, v3(x, y, z), r, h, b.glow)
	b.m.SetMat(MatFlat)
	b.m.GlowDot(b.glow.Mix(hexc(0xffffff), 0.5), v3(x, y, z+h*0.5), r*0.6)
}
