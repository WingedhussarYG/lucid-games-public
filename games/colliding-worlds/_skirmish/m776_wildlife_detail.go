package main

import "math"

func (a *wildArtist) muzzle(x, n, h, r float64, bird bool) {
	m := a.mesh
	m.SetMat(MatFlat)
	// 콧잔등을 따라 암색 주둥이를 감싸고 턱 양쪽에 입선을 낸다.
	mid := v3(x+n, 0, h-.041)
	point := func(i int, scale, dx float64) V3 {
		sn, cs := math.Sincos(float64(i) * math.Pi / 5)
		return mid.Add(v3(dx, .48*r*cs*scale, .371*r*sn*scale))
	}
	for i := 0; i < 10; i++ {
		p, q := point(i, .8, .13*r), point(i+1, .8, .13*r)
		m.Face(a.dark, point(i, 1, -.08*r), point(i+1, 1, -.08*r), q, p)
		m.Face(a.dark.Scale(1.14), p, q, mid.Add(v3(.17*r, 0, 0)))
	}
	for _, s := range []float64{-1, 1} {
		b := mid.Add(v3(.168*r, s*.206*r, r*.065))
		m.Face(hexc(0x201e24), b.Add(v3(0, -.114*r, 0)), b.Add(v3(0, 0, .146*r)), b.Add(v3(0, .092*r, .026*r)), b.Add(v3(0, 0, -.056*r)))
		if !bird {
			m.Face(a.dark, v3(x+.55*n, .765*s*r, h-.023), v3(x+.85*n, .614*s*r, h-.049), v3(x+.941*n, .56*s*r, h-.053), v3(x+.707*n, .723*s*r, h-.029))
		}
	}
}

// 등과 옆구리의 실제 단면 사이를 보간한다. 무늬와 갈기가 몸통 크기와 자세를 따라간다.
func (a *wildArtist) pelt(u, theta float64) (V3, V3) {
	i := min(len(a.hide)-2, int(u))
	at := func(row []V3) V3 {
		t := float64(len(row)) * (theta/(2*math.Pi) + 1)
		j := int(t) % len(row)
		return lerp3(row[j], row[(j+1)%len(row)], t-math.Floor(t))
	}
	p := lerp3(at(a.hide[i]), at(a.hide[i+1]), u-float64(i))
	return p, v3(0, math.Cos(theta), math.Sin(theta))
}
func (a *wildArtist) mantle(f wildForm, k int) {
	m := a.mesh
	metal := k == anKone || k == anGisipo || k == anLizard || k == anGupigi || k == anRaptor || k == qhmAnCombat
	plume := k == qhmAnMoa || k == anSadasi
	m.SetMat(MatFur)
	if metal {
		m.SetMat(MatChitin)
	}
	// 접힌 두 면과 양 끝이 만나는 등판. 등에 뿔이 없는 종은 옆구리의 덧털이 된다.
	for j := 0; j < f.shape.barbs; j++ {
		u := (float64(j) + .5) / float64(f.shape.barbs)
		b := 1.02 + 6.37*u
		th := math.Pi / 2
		if !metal || k == anKone {
			th += .76 * float64(2*(j%2)-1)
		}
		p, up := a.pelt(b, th)
		q, _ := a.pelt(b+.49, th)
		side := v3(0, -up.Z, up.Y).Mul(f.width * .18)
		p = p.Sub(up.Mul(.006))
		q = q.Sub(up.Mul(.006))
		h := .046 + .039*math.Sin(u*math.Pi)
		if !metal {
			h *= .57
		}
		tip := p.Add(up.Mul(h)).Add(v3(-.041, 0, 0))
		end := q.Add(up.Mul(h * .53)).Add(v3(-.028, 0, 0))
		col := a.coat.Mix(a.accent, .46+.32*u)
		for _, s := range []float64{1, -1} {
			m.Face(col.Scale(.98+.08*s), p.Add(side.Mul(s)), q.Add(side.Mul(s)), end, tip)
		}
		m.Face(col.Scale(.71), p.Sub(side), p.Add(side), tip)
		m.Face(col.Scale(.91), q.Sub(side), q.Add(side), end)
	}
	// 갈기, 등 비늘, 비행 깃. 뿌리에서 끝으로 갈수록 가늘어지고 뒤쪽으로 눕는다.
	for i := 0; i < f.shape.locks; i++ {
		b := .82 + 6.56*math.Mod(float64(i)*.61803398875+.055, 1)
		angle := math.Pi/2 + 1.94*xteS(a.seed, i*5)
		if plume {
			angle = .2 + .58*xteS(a.seed, i*5)
			if i%2 == 1 {
				angle = math.Pi - angle
			}
		}
		p, out := a.pelt(b, angle)
		side := v3(0, -out.Z, out.Y)
		w := .017 + .018*xteH(a.seed, i*5+1)
		length := .04 + .057*xteH(a.seed, i*5+2)
		lift := length * .32
		if metal {
			w *= .82
			length *= .6
			lift = .018
		}
		if plume {
			w *= 1.2
			length *= 1.87
			lift = .043
		}
		tip := p.Add(v3(-length, 0, 0)).Add(out.Mul(lift))
		if !metal && !plume {
			tip.Z -= length * .49
		}
		col := a.coat.Mix(a.accent, .12+.64*xteH(a.seed, i*5+3))
		p = p.Add(out.Mul(.0015))
		m.Face(col, p.Add(side.Mul(w)), p.Sub(side.Mul(w)), tip)
	}
}
