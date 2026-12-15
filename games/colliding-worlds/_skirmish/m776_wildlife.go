package main

import "math"

// 동물의 길이 방향은 +X, 위쪽은 +Z. 머리와 목, 뒤꿈치와 발끝의 단면을
// 따로 정하므로 설원종이나 늪지종도 같은 타원체로 축소되지 않는다.
type wildSection struct{ x, y, z, w, h float64 }
type wildArtist struct {
	mesh                      *Mesh
	seed                      int
	hide                      [][]V3
	coat, belly, accent, dark RGB
}

func (a *wildArtist) tube(n int, col RGB, path ...wildSection) {
	m := a.mesh
	torso := len(a.hide) == 0
	side := v3(0, 1, 0)
	var prev []V3
	for i, p := range path {
		mid := v3(p.x, p.y, p.z)
		if p.w == 0 {
			for j, q := range prev {
				m.Face(col, q, prev[(j+1)%n], mid)
			}
			return
		}
		r, t := path[max(0, i-1)], path[min(i+1, len(path)-1)]
		axis := v3(t.x-r.x, t.y-r.y, t.z-r.z).Norm()
		up := axis.Cross(side)
		if up.Len() < .001 {
			up = axis.Cross(v3(0, 0, 1))
		}
		up = up.Norm()
		side = up.Cross(axis).Norm()
		ring := make([]V3, n)
		for j := range ring {
			s, c := math.Sincos(2 * math.Pi * float64(j) / float64(n))
			ring[j] = mid.Add(side.Mul(c * p.w)).Add(up.Mul(s * p.h))
		}
		if torso {
			a.hide = append(a.hide, ring)
		}
		if i == 0 {
			m.Face(col.Scale(.87), ring...)
		} else {
			for j, q := range ring {
				k := (j + 1) % n
				c := col
				if m.M == MatSkin || m.M == MatFur {
					down := clamp01((2*mid.Z - q.Z - ring[k].Z) / math.Max(.0001, 2*p.h))
					c = c.Mix(a.belly, .65*down*down)
				}
				c = c.Scale(.99 + .065*xteS(a.seed, i*31+j))
				m.Face(c, prev[j], prev[k], ring[k], q)
			}
		}
		prev = ring
	}
	m.Face(col.Scale(1.04), prev...)
}

// 한쪽 홍채와 동공에 반사광을 얹는다.
func (a *wildArtist) eye(x, y, z, r float64, iris RGB) {
	defer a.mesh.SetMat(a.mesh.SetMat(MatFlat))
	s := math.Copysign(1, y)
	c := v3(x, y, z)
	at := func(j int, rad, d float64) V3 {
		sn, cs := math.Sincos(float64(j) * math.Pi / 4)
		return c.Add(v3(cs*rad, s*d, sn*.89*rad))
	}
	for j := 0; j < 8; j++ {
		p, q := at(j, r*.54, r*.4), at(j+1, r*.54, r*.4)
		a.mesh.Face(iris, at(j, r, 0), at(j+1, r, 0), q, p)
		a.mesh.Face(hexc(0x141727), p, q, at(0, 0, r*.55))
	}
	a.mesh.Glow(hexc(0xfff7db), at(0, 0, r*.57), at(1, r*.68, r*.56), at(3, r*.44, r*.56))
}

type wildShape struct {
	// 몸통과 얼굴, 다리, 발, 꼬리와 귀, 뿔의 둘레 분할 수
	body, head, leg, paw, tail, ear, horn int
	// 등마루와 옆구리의 털 또는 비늘
	locks, barbs int
}
type wildForm struct {
	coat, trim uint32
	// 반 길이, 폭, 등 중심 높이, 가슴 깊이, 얼굴 높이, 주둥이 길이, 꼬리 길이
	length, width, height, depth, head, snout, tail float64
	shape                                           wildShape
}

var wildForms = map[int]wildForm{
	anVobogo:     {0x895a3b, 0xd5ac77, .43, .235, .43, .246, .54, .226, .26, wildShape{16, 12, 8, 7, 7, 6, 9, 228, 10}},
	anGedasu:     {0xbc8051, 0xfae1b9, .325, .137, .43, .155, .604, .185, .27, wildShape{12, 8, 6, 5, 6, 5, 6, 36, 10}},
	anTabobus:    {0x879eb3, 0xe6ddc1, .377, .161, .424, .206, .57, .203, .31, wildShape{12, 9, 7, 7, 7, 6, 6, 70, 9}},
	anShagbeast:  {0x98644e, 0xf5ce97, .38, .18, .383, .214, .427, .207, .212, wildShape{12, 9, 7, 5, 5, 6, 7, 80, 9}},
	anGupigi:     {0x808851, 0xe0b050, .41, .171, .285, .161, .36, .24, .54, wildShape{12, 9, 8, 5, 7, 5, 5, 158, 9}},
	anSadasi:     {0x40918b, 0xe3b36a, .331, .129, .363, .169, .585, .187, .37, wildShape{12, 9, 7, 6, 7, 5, 8, 74, 13}},
	anResobo:     {0xbcc9d6, 0x636787, .412, .25, .468, .29, .62, .241, .18, wildShape{17, 14, 11, 8, 9, 7, 8, 384, 12}},
	anGisipo:     {0x815347, 0xe7b688, .463, .227, .426, .259, .511, .309, .43, wildShape{19, 16, 11, 9, 10, 9, 10, 310, 16}},
	anLizard:     {0x507e60, 0xa5cb59, .337, .128, .191, .113, .224, .222, .483, wildShape{10, 8, 6, 5, 7, 4, 5, 91, 10}},
	anDezive:     {0xb1503a, 0xf5ba66, .295, .181, .278, .176, .357, .206, .133, wildShape{9, 8, 5, 5, 4, 4, 4, 146, 12}},
	anKone:       {0x746051, 0xc99873, .41, .213, .38, .20, .434, .199, .193, wildShape{11, 9, 5, 4, 5, 4, 6, 288, 10}},
	anWolf:       {0x535969, 0xcd9961, .379, .13, .362, .157, .49, .234, .407, wildShape{11, 9, 7, 5, 5, 6, 5, 188, 11}},
	anSasapo:     {0xe5d6be, 0x63667a, .405, .224, .44, .245, .508, .209, .141, wildShape{11, 9, 7, 6, 5, 5, 6, 198, 10}},
	anRaptor:     {0x524974, 0xd4a14a, .365, .14, .327, .157, .487, .239, .466, wildShape{16, 10, 9, 8, 9, 5, 8, 43, 17}},
	qhmAnMoa:     {0x786454, 0xd0b375, .306, .162, .377, .157, .64, .173, .196, wildShape{11, 9, 7, 6, 7, 4, 6, 82, 13}},
	qhmAnCombat:  {0x634451, 0xee935e, .353, .149, .358, .176, .503, .203, .433, wildShape{10, 8, 5, 5, 6, 4, 5, 72, 10}},
	qhmAnCarrier: {0x667b66, 0xeabe6f, .296, .159, .323, .198, .344, .161, .176, wildShape{7, 6, 4, 3, 3, 3, 3, 96, 5}},
}

func detailedWildlife(kind, v int, beast bool) *Mesh {
	f, ok := wildForms[kind]
	if !ok {
		switch kind {
		case anWorm, anCentipede, anBogale, qhmAnSentinel:
			return wildInvertebrate(kind, v)
		default:
			return nil
		}
	}
	coat, accent := hexc(f.coat), hexc(f.trim)
	if curPlanet != nil && curPlanet.Fauna != (RGB{}) {
		coat = coat.Mix(curPlanet.Fauna, .38)
	}
	if beast {
		coat = coat.Scale(.84)
		accent = accent.Mix(hexc(0xff863d), .17)
	}
	coat = coat.Scale(1 + float64(v%3-1)*.093)
	a := wildArtist{NewMesh(), kind*73 + v*13, nil, coat, coat.Mix(hexc(0xffead6), .59), accent, coat.Scale(.39)}
	a.mesh.ZBuf = true
	a.walker(f, kind, v)
	return a.mesh
}

func (a *wildArtist) walker(f wildForm, k, v int) {
	m := a.mesh
	l, w, z, d, h, n, t := f.length, f.width, f.height, f.depth, f.head, f.snout, f.tail
	res := f.shape
	sway := float64(v%3 - 1)
	h += sway * .022
	bird := k == anSadasi || k == anRaptor || k == qhmAnMoa
	reptile := k == anGupigi || k == anLizard || k == anRaptor || k == qhmAnCombat
	m.SetMat(MatFur)
	if reptile || k == anDezive {
		m.SetMat(MatSkin)
	}
	x := l * .901
	brow := w * .71
	if bird {
		brow = .064
	}
	// 엉덩이에서 견갑골과 목으로 이어지는 등선
	a.tube(res.body, a.coat,
		wildSection{-l, 0, z, .36 * w, .45 * d}, wildSection{-.89 * l, 0, z, w * .82, d * .82}, wildSection{-.67 * l, 0, z + .012, w * .985, d},
		wildSection{-.37 * l, 0, z + .01, w, d * .99}, wildSection{-.07 * l, 0, z, w * .93, d * .945}, wildSection{.23 * l, 0, z + .008, w, d},
		wildSection{.49 * l, 0, z + .023, w * 1.04, d * 1.075}, wildSection{.67 * l, 0, z + .038, w * .91, d * .971},
		wildSection{.76 * l, 0, lerpWild(z, h, .48), w * .678, d * .69}, wildSection{.81 * l, 0, lerpWild(z, h, .77), brow * .88, brow * .96},
		wildSection{x, 0, h, brow * .68, brow * .75})
	a.tube(res.head, a.coat,
		wildSection{x - .063, 0, h, brow * .76, brow * .73}, wildSection{x, 0, h + .004, brow, brow * .985},
		wildSection{x + n*.23, 0, h, brow * 1.03, brow * .99}, wildSection{x + n*.47, 0, h - .012, brow * .79, brow * .741},
		wildSection{x + n*.74, 0, h - .031, brow * .678, brow * .604}, wildSection{x + n*.93, 0, h - .038, brow * .562, brow * .509},
		wildSection{x + n, 0, h - .041, brow * .45, brow * .364})
	a.tube(res.tail, a.coat,
		wildSection{-.88 * l, 0, z + .02, .49 * w, .45 * d}, wildSection{-l - .2*t, .023, z, .39 * w, .37 * d},
		wildSection{-l - .44*t, .03 + sway*.018, z - .054, .292 * w, .27 * d}, wildSection{-l - .63*t, .04 + sway*.05, z - .076, .218 * w, .21 * d},
		wildSection{-l - .85*t, .052 + sway*.093, z - .066, .17 * w, .169 * d}, wildSection{-l - t, .057 + sway*.14, z - .045, 0, 0})
	for _, s := range []float64{-1, 1} {
		a.eye(x+.275*n, s*brow*.99, h+.012, brow*.212, a.accent)
		m.SetMat(MatFlat)
		if bird {
			a.tube(res.ear, a.accent, wildSection{x + .56*n, .26 * s * brow, h - .017, .028, .023}, wildSection{x + .96*n, .22 * s * brow, h - .021, .024, .021}, wildSection{x + 1.25*n, .096 * s * brow, h - .036, 0, 0})
		} else {
			m.SetMat(MatSkin)
			a.tube(res.ear, a.coat, wildSection{x - .018, brow * .63 * s, h + .28*brow, .026, .03}, wildSection{x - .03, brow * 1.09 * s, h + .80*brow, .045, .023}, wildSection{x - .043, brow * 1.37 * s, h + 1.06*brow, .028, .012}, wildSection{x - .084, brow * 1.68 * s, h + 1.44*brow, 0, 0})
		}
		a.crown(k, s, x, h, n, brow, res.horn)
		for _, front := range []bool{false, true} {
			if bird && front {
				continue
			}
			a.leg(f, s, front, sway, bird, reptile || k == anWolf || k == anResobo || k == anGisipo || k == anSasapo || k == anDezive)
		}
	}
	a.muzzle(x, n, h, brow, bird)
	a.mantle(f, k)
}
func lerpWild(a, b, t float64) float64 { return a + (b-a)*t }
func (a *wildArtist) leg(f wildForm, s float64, front bool, sway float64, bird, claws bool) {
	l, w, z := f.length, f.width, f.height
	x, y, flex := l*-.61, s*w*.634, 1.
	if front {
		x, flex = l*.56, -1
	}
	if bird {
		x = -.042
	}
	r := math.Min(.079, w*.36)
	step := (.036 + sway*.012) * flex * s
	toe := x + step - .025*flex
	a.mesh.SetMat(MatSkin)
	a.tube(f.shape.leg, a.coat,
		wildSection{x, y, z, .99 * r, 1.16 * r}, wildSection{x + .03*flex, y * 1.16, z * .811, r * 1.08, r * 1.21},
		wildSection{x + .058*flex, y * 1.22, z * .62, r * .812, r * .92}, wildSection{x + .019*flex + step*.51, y * 1.23, z * .44, r * .613, r * .663},
		wildSection{toe - .032*flex, y * 1.22, z * .31, r * .56, r * .616}, wildSection{toe - .014*flex, y * 1.19, z * .185, r * .447, r * .48},
		wildSection{toe, y * 1.18, .03, r * .545, r * .563})
	a.mesh.SetMat(MatFlat)
	a.tube(f.shape.paw, a.dark,
		wildSection{toe - .61*r, y * 1.18, .033, r * .39, .02}, wildSection{toe, y * 1.18, .038, r * .716, .037},
		wildSection{toe + r*.736, y * 1.18, .032, r * .711, .029}, wildSection{toe + 1.12*r, y * 1.18, .027, r * .53, .023})
	if claws {
		for _, offset := range []float64{-.42, .02, .46} {
			b := v3(toe+r*.85, y*1.18+r*offset, .036)
			tip := b.Add(v3(.045, r*offset*.37, -.025))
			a.mesh.Face(a.accent, b.Add(v3(0, -.012, 0)), b.Add(v3(0, .012, 0)), tip)
			a.mesh.Face(a.belly, b.Add(v3(0, 0, -.017)), b.Add(v3(0, -.012, 0)), tip)
		}
	}
}
func (a *wildArtist) crown(kind int, s, x, h, n, r float64, ns int) {
	a.mesh.SetMat(MatChitin)
	switch kind {
	case anVobogo, anTabobus, anShagbeast, anKone:
		a.tube(ns, a.accent, wildSection{x, r * s * .69, h + r*.62, .048, .051}, wildSection{x - .031, r * s * 1.04, h + r*.99, .046, .044}, wildSection{x - .069, r * s * 1.44, h + r*1.29, .04, .036}, wildSection{x - .078, r * s * 1.91, h + r*1.15, .032, .029}, wildSection{x - .04, r * s * 2.13, h + r*.89, .023, .02}, wildSection{x + .02, r * s * 2.21, h + r*.93, .014, .013}, wildSection{x + .071, r * s * 2.16, h + r*1.32, 0, 0})
	case anGedasu, anSadasi, qhmAnMoa, anRaptor, qhmAnCombat:
		a.tube(ns, a.accent, wildSection{x, r * s * .43, h + r*.76, .021, .031}, wildSection{x - .043, r * s * .52, h + r*1.27, .032, .039}, wildSection{x - .095, r * s * .67, h + r*1.64, .031, .023}, wildSection{x - .134, r * s * .82, h + r*1.86, .015, .01}, wildSection{x - .174, r * s * .99, h + r*2.02, 0, 0})
	case anGisipo, anResobo, anSasapo, anDezive:
		a.tube(ns, a.accent, wildSection{x + .6*n, r * s * .49, h - r*.49, .026, .026}, wildSection{x + .83*n, r * s * .66, h - r*.49, .025, .023}, wildSection{x + 1.08*n, r * s * .81, h - r*.22, .018, .019}, wildSection{x + 1.14*n, r * s * .84, h + r*.12, .013, .013}, wildSection{x + 1.07*n, r * s * .8, h + r*.43, 0, 0})
	default:
		a.tube(ns, a.accent, wildSection{x + .44*n, r * s * .512, h - .029, .019, .03}, wildSection{x + .33*n, r * s * .923, h - .031, .02, .025}, wildSection{x + .04*n, r * s * 1.29, h - .038, .017, .016}, wildSection{x - .05, r * s * 1.36, h - .041, 0, 0})
	}
}
