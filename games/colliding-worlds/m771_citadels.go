package main

import (
	"math"
	"sync"
)

// Chronica Divina's two human mobile-fortress paintings use concentric
// inhabited terraces, separated docks, a deep keel and a slender central city.
// The Hall of Eternity follows the Hetebozan vessel sheet's blue lens and gold ribs.
type orbitalDesign struct {
	spokes, tiers, towers  int
	reach, rise, thickness float64
	cladding, trim, light  uint32
}

var orbital42 = map[string]orbitalDesign{
	"siriuscit":    {6, 2, 6, .553, .328, .066, 0x92a4ae, 0x516a7a, 0x79d9ff},
	"starkingcit":  {8, 3, 9, .518, .434, .095, 0xb2aba2, 0xd9ac62, 0xfce3a7},
	"starvein":     {5, 3, 10, .628, .389, .078, 0x8196ae, 0x9dc8d0, 0x53e6f9},
	"whiteaeon":    {10, 3, 15, .506, .475, .064, 0xd4d9d8, 0x91abcf, 0x6fc5ff},
	"resonancecit": {7, 4, 14, .598, .361, .074, 0x908f9e, 0xc3ac8e, 0xa892ff},
	"boundless":    {12, 4, 22, .611, .519, .1, 0x78818a, 0xc49e72, 0x5cc4ff},
	"eternityhall": {4, 3, 8, .622, .49, .073, 0xd0d6d2, 0xeac16a, 0x3ac6ff},
}
var orbitalSpans sync.Map

func orbitFort42(s *SFUnit, civ *CivData, pc RGB, dir float64, anim, frame int) *Mesh {
	d, ok := orbital42[s.Key]
	if !ok || s.f != sfCheatFac {
		return nil
	}
	m := NewMesh()
	m.Unit = true
	m.ZBuf = true
	m.SetMat(MatMetal)
	plate, gold, glow := hexc(d.cladding), hexc(d.trim), hexc(d.light)
	dark, under := hexc(0x182334), hexc(0x354356)
	rgb := pc.Mix(gold, .22)
	pulse := .83 + .16*math.Cos(float64(frame)*.89)
	if anim == 2 {
		pulse = 1.36
	}
	glow = glow.Scale(pulse)
	base := .158
	z := base
	m.Lathe(0, 0, .013, .156, [][2]float64{{0, .048}, {.14, .109}, {.23, .109}, {.31, .178}, {.42, .209}, {.57, .211}, {.89, .366}, {1, .37}}, 24, under, true)
	m.Cylinder(0, 0, .042, .018, .131, 24, glow)
	m.Cylinder(0, 0, .086, .014, .234, 24, gold)
	// Cast recessed bays into each deck, with a restrained two-colour window pattern.
	for j := 0; j < d.tiers; j++ {
		t := float64(j) / float64(d.tiers)
		r := .398 - .262*t
		h := d.thickness * (1 - .36*t)
		n := 2 * d.spokes
		if n < 14 {
			n *= 2
		}
		m.Cylinder(0, 0, z, h*.83, r, n*2, dark)
		m.Frustum(0, 0, z+.74*h, .26*h, r*1.01, r*.94, n*2, plate)
		m.Cylinder(0, 0, z+.085*h, .098*h, r*1.008, n*2, gold)
		for i := 0; i < n; i++ {
			a := 2 * math.Pi * (float64(i) + .16*float64(j)) / float64(n)
			w := math.Pi / float64(n)
			at := func(rad, angle, height float64) V3 { return rotZ(v3(r*rad, 0, z+height*h), a+w*angle) }
			c := plate.Mix(under, .17+.13*float64(i%3))
			if i%5 == 2 {
				c = c.Mix(rgb, .53)
			}
			m.Face(c, at(1.018, -.95, .21), at(1.018, -.57, .21), at(1.018, -.57, .87), at(1.018, -.95, .87))
			m.Face(c, at(1.018, -.95, .87), at(1.018, -.58, .87), at(.906, -.58, 1.07), at(.906, -.95, 1.07))
			m.Face(c, at(.949, -.93, 1.01), at(.949, .89, 1.01), at(.764, .89, 1.05), at(.764, -.93, 1.05))
			lamp := glow
			if (i+j)%3 == 1 {
				lamp = hexc(0xffcd7f)
			}
			for q := 0; q < 3; q++ {
				f := -.36 + float64(q)*.42
				m.Glow(lamp, at(1.009, f, .42), at(1.009, f+.22, .42), at(1.009, f+.22, .551), at(1.009, f, .551))
			}
			if i%2 == 0 {
				m.Face(dark, at(.919, -.51, 1.036), at(.919, .55, 1.036), at(.864, .55, 1.047), at(.864, -.51, 1.047))
			}
		}
		z += h + .006
	}
	for i := 0; i < d.spokes; i++ {
		a := float64(i) * 2 * math.Pi / float64(d.spokes)
		arm := NewMesh()
		arm.SetMat(MatMetal)
		p := fieldPainter{m: arm}
		reach := d.reach
		if i%2 == 1 && d.spokes%2 == 0 && s.Key != "eternityhall" {
			reach -= .061
		}
		h := base + d.thickness*.59
		w := .055 + float64(i%2)*.011
		p.bevel((reach+.31)*.5, 0, h-.063, reach-.31, w*1.99, .078, .024, under)
		for _, k := range flank42 {
			p.plate(plate, .031, v3(.336, k*.044, h+.05), v3(reach-.02, k*w*.81, h+.022), v3(reach, k*.012, h+.025), v3(.365, k*.009, h+.078))
			p.rod(v3(.361, k*.043, h+.04), v3(reach-.012, k*w*.76, h+.02), .007, gold)
			p.panel(reach, k*.018, h-.033, .01, .017, .032, glow)
			p.panel(.43, k*.052, h-.032, .057, .014, .026, rgb)
		}
		if s.Key == "eternityhall" || s.Key == "starvein" {
			arm.Rod(v3(.347, 0, h+.014), v3(.361, 0, h+.202), .043, .003, 7, gold)
			arm.Ellipsoid(v3(.362, 0, h+.043), v3(.369, 0, h+.162), .019, 7, glow)
		} else {
			p.panel(.393, 0, h+.067, .061, .024, .02, plate)
			p.panel(reach-.068, 0, h+.039, .059, .018, .014, dark)
		}
		arm.Transform(func(x V3) V3 { return rotZ(x, a) })
		m.Append(arm)
	}
	// Broken skyline with buttresses at two depths and a clear central silhouette.
	terrace := z - .014
	m.Cylinder(0, 0, z-.017, .026, .138, 20, dark)
	m.Cylinder(0, 0, z+.007, .008, .129, 20, gold)
	spire := func(x, y, h, r float64, c RGB) {
		m.Frustum(x, y, terrace, h*.54, r, r*.63, 7, c)
		m.Cylinder(x, y, terrace+h*.51, h*.044, r*.67, 7, glow)
		m.Frustum(x, y, terrace+h*.554, h*.447, r*.629, .0018, 7, c.Mix(gold, .4))
	}
	for i := 0; i < d.towers; i++ {
		a := float64(i) * 2.399963
		r := .066 + .079*math.Sqrt(float64(i+1)/float64(d.towers))
		h := d.rise * (.19 + .57*(1-float64(i)/float64(d.towers))) * (.77 + .22*math.Cos(a*4))
		spire(r*math.Cos(a), r*math.Sin(a), h, .017+.01*math.Abs(math.Cos(a)), plate.Mix(under, .48))
	}
	spire(0, 0, d.rise, .054, plate)
	for i := 0; i < 5; i++ {
		a := float64(i) * math.Pi * .4
		spire(.042*math.Cos(a), .042*math.Sin(a), d.rise*.645, .019, gold)
	}
	if s.Key == "eternityhall" {
		m.Ellipsoid(v3(.05, 0, z), v3(.012, 0, z+.343), .031, 9, glow)
	}
	// Reuse the former horizontal extent before fleetScale41. No effect on the underlying unit or save.
	scale, found := orbitalSpans.Load(s.ID)
	if span := publicSummonSpan(s); span > 0 {
		lo, hi := meshBounds(m)
		scale = span / math.Max(hi.X-lo.X, hi.Y-lo.Y)
	} else if !found {
		a, b := meshBounds(sfUnitMesh(s.U, civ, pc, 0, 0, 0))
		lo, hi := meshBounds(m)
		scale, _ = orbitalSpans.LoadOrStore(s.ID, math.Max(b.X-a.X, b.Y-a.Y)/math.Max(.01, math.Max(hi.X-lo.X, hi.Y-lo.Y)))
	}
	m.Transform(func(v V3) V3 { return rotZ(v.Mul(scale.(float64)), dir) })
	return m
}
