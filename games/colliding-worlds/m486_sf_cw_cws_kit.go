package main

import "math"

var (
	pozaSteel   = hexc(0x7c785a)
	pozaSteelDk = hexc(0x4a4834)
	pozaSteelLt = hexc(0xa09c80)
	pozaGun     = hexc(0x2e2e2c)
	pozaTrack   = hexc(0x2a2826)
	pozaGold    = hexc(0xd8b040)
	pozaRedP    = hexc(0x8e2a20)
	pozaConc    = hexc(0x8c867a)
	pozaConcDk  = hexc(0x6a655a)
	pozaBrick   = hexc(0x7a3a2c)
	pozaRoof    = hexc(0x7c2a22)
	pozaWin     = hexc(0xffd890)
	pozaGlass   = hexc(0x2a3c48)
	pozaKhaki   = hexc(0x6a6648)
	pozaKhakiDk = hexc(0x4c4a34)
	pozaBoot    = hexc(0x1e1c1a)
	pozaSkin    = hexc(0xc89a7a)
	pozaLiposoB = hexc(0x9ad8ff)
)

func pozaStar(m *Mesh, o, n, up V3, r float64, col RGB) {
	n, up = n.Norm(), up.Norm()
	rt := up.Cross(n).Norm()
	o = o.Add(n.Mul(0.0025))
	pt := func(k int, rr float64) V3 {
		a := math.Pi/2 + float64(k)*math.Pi/5
		return o.Add(rt.Mul(math.Cos(a) * rr)).Add(up.Mul(math.Sin(a) * rr))
	}
	in := r * 0.4
	for k := 0; k < 10; k += 2 {
		m.Face(col, pt(k+9, in), pt(k+1, in), pt(k, r))
		m.Face(col, o, pt(k+1, in), pt(k+9, in))
	}
}
