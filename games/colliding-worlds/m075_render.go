package main

import (
	"image/color"
	"math"
	"os"
	"sort"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const terrainShaderSrc = `//kage:unit pixels
package main

var Cam vec2
var Scale float
var Center vec2
var Time float
var Fog float
var Theme float
var Lava float
var TP [54]float
var Detail float
var Clouds float
var Void float
var Biomat float
var Ground float
var GRift float
var Relief float

func hash(p vec2) float {
	q := fract(p * vec2(0.1031, 0.1030))
	q += dot(q, q.yx+33.33)
	return fract((q.x + q.y) * q.x)
}

func vnoise(p vec2) float {
	i := floor(p)
	f := fract(p)
	u := f * f * (3.0 - 2.0*f)
	a := hash(i)
	b := hash(i + vec2(1, 0))
	c := hash(i + vec2(0, 1))
	d := hash(i + vec2(1, 1))
	return mix(mix(a, b, u.x), mix(c, d, u.x), u.y)
}

func tileID(t vec2) float {
	c := imageSrc0At(t + vec2(0.5) + imageSrc0Origin())
	if c.a < 0.5 {
		return -1.0
	}
	return floor(c.r*255.0 + 0.5)
}

// 건물 둘레 닳은 흙(상위 4비트)·돌 포장(하위 4비트)
func wearAt(t vec2) vec2 {
	c := imageSrc0At(t + vec2(0.5) + imageSrc0Origin())
	v := floor(c.b*255.0 + 0.5)
	return vec2(floor(v/16.0)/15.0, mod(v, 16.0)/15.0)
}

// 원작 같은 마을 바닥: 돌 포장(줄눈·빠진 돌)과 닳은 흙
func paving(p vec2, base vec3, n2 float) vec4 {
	pp := p*3.0 + vec2(vnoise(p*2.3), vnoise(p*2.3+vec2(4.2, 1.7)))*0.35
	row := floor(pp.y)
	pp.x += row * 0.5
	cell := floor(pp)
	l := fract(pp)
	e := min(min(l.x, 1.0-l.x), min(l.y, 1.0-l.y)*1.3)
	tone := 0.78 + 0.32*hash(cell*1.7+vec2(3.1, 7.7))
	stone := vec3(0.67, 0.63, 0.56) * tone
	stone *= 0.9 + 0.2*smoothstep(0.0, 0.5, l.y) // 돌마다 위가 밝게
	mortar := 1.0 - smoothstep(0.03, 0.1, e)
	sc := mix(stone, vec3(0.42, 0.37, 0.30), mortar)
	if hash(cell+vec2(11.3, 5.9)) > 0.86 {
		return vec4(base, 0.0) // 빠진 돌
	}
	return vec4(sc, 1.0)
}

// 카빌라 선봉군 살막 정도(둘째 그림 r, sf_g3_biomat.go). imageSrc1At은 0번 그림 텍스처 좌표를 받는다(크기가 같다).
func biomatAt(t vec2) float {
	return imageSrc1At(t + vec2(0.5) + imageSrc0Origin()).r
}

// g 채널: 안개(상위 2비트: 0 미탐색, 1 탐색, 2 보임) + 물가에서의 거리(하위 6비트)
func fogAt(t vec2) float {
	c := imageSrc0At(t + vec2(0.5) + imageSrc0Origin())
	return floor(floor(c.g*255.0+0.5)/64.0) / 2.0
}

func depthAt(t vec2) float {
	c := imageSrc0At(t + vec2(0.5) + imageSrc0Origin())
	return mod(floor(c.g*255.0+0.5), 64.0)
}

// 스프라이트와 같은 색 보정(mesh.go grade) + 원작처럼 밝고 따뜻한 바닥
func grade(c vec3) vec3 {
	c *= 1.07
	l := dot(c, vec3(0.299, 0.587, 0.114))
	c = mix(vec3(l), c, 1.16)
	c = (c-0.5)*1.06 + 0.52
	return clamp(c*vec3(1.04, 1.0, 0.93), 0.0, 1.0)
}

func isWater(id float) float {
	if Void > 0.5 {
		// 도시 행성: 깊은 물만 심연, 얕은 물은 금속 다리(땅처럼 그린다)
		if id > 5.5 && id < 6.5 {
			return 1.0
		}
		return 0.0
	}
	if id > 4.5 && id < 6.5 {
		return 1.0
	}
	return 0.0
}

// catwalk: 도시 행성 얕은 물 = 금속 격자 다리(살 사이로 심연이 비치고 칸마다 가로보)
func catwalk(c vec3, p vec2) vec3 {
	g := fract(p * 5.0)
	slat := smoothstep(0.0, 0.1, g.x) * (1.0 - smoothstep(0.6, 0.7, g.x))
	cc := mix(c*0.3, c*1.05, slat)
	e := fract(p)
	beam := 1.0 - smoothstep(0.03, 0.08, min(e.y, 1.0-e.y))
	return mix(cc, c*1.3, beam*0.7)
}

// chasm: 도시 행성 심연. 가장자리 쪽은 옅은 매연 빛, 깊을수록 어둡고, 아주 아래에 작은 도시 불빛이 깜박인다.
// 불빛 두 층은 화면을 움직이면 땅보다 느리게 흘러(시차) 깊어 보인다.
func chasm(p vec2, dn float) vec3 {
	hz := vec3(TP[36], TP[37], TP[38])
	dk := vec3(TP[48], TP[49], TP[50])
	lc := vec3(TP[39], TP[40], TP[41])
	// 가장자리 바로 아래가 가장 어둡고, 한가운데 깊은 곳은 아래 도시 불빛에 옅은 매연이 비친다
	c := dk + hz*0.32*smoothstep(0.15, 1.0, dn)
	cw := vec2((Cam.x/32.0+Cam.y/16.0)*0.5, (Cam.y/16.0-Cam.x/32.0)*0.5)
	q1 := (p-cw*0.3)*2.4
	c1 := floor(q1)
	h1 := hash(c1)
	o1 := vec2(hash(c1+vec2(3.1, 1.7)), hash(c1+vec2(7.3, 2.9)))*0.6 + 0.2
	l1 := step(0.74, h1) * (1.0 - smoothstep(0.0, 0.09, length(fract(q1)-o1)))
	q2 := (p-cw*0.55)*4.6
	c2 := floor(q2)
	h2 := hash(c2+vec2(11.0, 5.0))
	l2 := step(0.7, h2) * (1.0 - smoothstep(0.0, 0.12, length(fract(q2)-0.5)))
	tw := 0.7 + 0.3*sin(Time*1.7+h1*40.0)
	lt := mix(lc, vec3(1.0, 0.95, 0.85), step(0.93, h1)*0.6)
	c += lt*l1*tw*smoothstep(0.0, 0.35, dn+0.1) + lc*l2*0.45*smoothstep(0.1, 0.6, dn)
	fg := vnoise(p*0.42+vec2(Time*0.035, Time*0.02))
	c = mix(c, hz*0.7, smoothstep(0.5, 0.95, fg)*0.25*smoothstep(0.1, 0.6, dn))
	return c
}

// themed: 행성 팔레트 땅색(밝은 a·어두운 b 사이를 노이즈로 섞고 잔무늬). 땅 무늬(Ground)가 있으면 잔 잡음은 줄인다.
func themed(a, b vec3, p vec2, n1, n2, n3 float) vec3 {
	c := mix(b, a, n1)
	c = mix(c, (a+b)*0.5, smoothstep(0.55, 0.8, n2)*0.4)
	c *= mix(0.84+0.3*n3, 0.95+0.1*n3, Ground)
	return c
}

// 땅 무늬(셋째 그림, CPU에서 만든 행성별 아틀라스 sf_hd_xte_ground.go): 땅 종류 6가지 × 256 텍셀, 6칸마다 반복,
// 멀리 볼 때는 반 해상도 판. 값 0.5 = 그대로(배율 ×2로 푼다).
func gtap(q vec2) vec3 {
	return imageSrc2UnsafeAt(q + imageSrc0Origin()).rgb
}

func gtex(id float, uv vec2) vec3 {
	if Ground < 0.5 || id < -0.5 || (id > 4.5 && id < 6.5) || id > 7.5 {
		return vec3(1.0)
	}
	s := id
	if id > 6.5 {
		s = 5.0
	}
	ts := 256.0
	org := vec2(mod(s, 3.0)*256.0, floor(s/3.0)*256.0)
	if Scale < 0.9 {
		ts = 128.0
		org = vec2(768.0+mod(s, 3.0)*128.0, floor(s/3.0)*128.0)
	}
	t := uv*ts - 0.5
	i := floor(t)
	f := t - i
	i0 := mod(i, ts)
	i1 := mod(i+1.0, ts)
	a := gtap(org + i0 + 0.5)
	b := gtap(org + vec2(i1.x, i0.y) + 0.5)
	c := gtap(org + vec2(i0.x, i1.y) + 0.5)
	d := gtap(org + i1 + 0.5)
	return mix(mix(a, b, f.x), mix(c, d, f.x), f.y) * 2.0
}

// iceCol: 얼어붙은 바다(m719_sea_ice.go). 8 = 부서진 유빙과 압력 능선(배·땅 유닛 모두 못 지나감),
// 9 = 평평한 연안 얼음(땅 유닛은 얕은 물처럼 지나감). 물결·반짝임 없음.
func iceCol(id float, p vec2, n1, n2, n3 float) vec3 {
	if id < 8.5 {
		q := p*0.85 + vec2(vnoise(p*0.7), vnoise(p*0.7+vec2(3.1, 1.7)))*1.3
		cell := floor(q)
		fr := fract(q)
		e := min(min(fr.x, 1.0-fr.x), min(fr.y, 1.0-fr.y))
		c := mix(vec3(0.78, 0.85, 0.90), vec3(0.92, 0.95, 0.97), n1) * (0.88 + 0.14*hash(cell))
		c *= 0.95 + 0.07*n3
		gap := 1.0 - smoothstep(0.035, 0.1, e)
		c = mix(c, vec3(0.46, 0.59, 0.67), gap*0.75)
		rd := abs(vnoise(p*0.42+vec2(5.0, 2.0)) - 0.5)
		ridge := 1.0 - smoothstep(0.0, 0.045, rd)
		shade := (1.0 - smoothstep(0.045, 0.09, rd)) * (1.0 - ridge)
		c = mix(c, vec3(0.99, 1.0, 1.0), ridge*0.55)
		c *= 1.0 - 0.16*shade
		return c
	}
	cr := 1.0 - smoothstep(0.0, 0.03, abs(vnoise(p*1.3)-0.5))
	cr2 := 1.0 - smoothstep(0.0, 0.022, abs(vnoise(p*3.7+vec2(2.0, 8.0))-0.5))
	c := mix(vec3(0.60, 0.73, 0.83), vec3(0.75, 0.85, 0.92), n1)
	c *= 1.0 - 0.2*cr - 0.1*cr2
	c = mix(c, vec3(0.95, 0.97, 0.99), smoothstep(0.62, 0.85, n2)*0.45)
	return c
}

func tcol(id float, p vec2, n1, n2, n3 float) vec3 {
	if id < -0.5 {
		return vec3(0.0)
	}
	if id > 7.5 {
		return iceCol(id, p, n1, n2, n3)
	}
	if Theme > 0.5 {
		if id < 0.5 {
			return themed(vec3(TP[0], TP[1], TP[2]), vec3(TP[3], TP[4], TP[5]), p, n1, n2, n3)
		}
		if id < 1.5 {
			return themed(vec3(TP[6], TP[7], TP[8]), vec3(TP[9], TP[10], TP[11]), p, n1, n2, n3)
		}
		if id < 2.5 {
			return themed(vec3(TP[12], TP[13], TP[14]), vec3(TP[15], TP[16], TP[17]), p, n1, n2, n3)
		}
		if id < 3.5 {
			return themed(vec3(TP[18], TP[19], TP[20]), vec3(TP[21], TP[22], TP[23]), p, n1, n2, n3)
		}
		if id < 4.5 {
			return themed(vec3(TP[24], TP[25], TP[26]), vec3(TP[27], TP[28], TP[29]), p, n1, n2, n3)
		}
		if id < 5.5 {
			c := themed(vec3(TP[30], TP[31], TP[32]), vec3(TP[33], TP[34], TP[35]), p, n1, n2, n3)
			if Void > 0.5 {
				c = catwalk(c, p)
			}
			return c
		}
		if id > 6.5 {
			return themed(vec3(TP[42], TP[43], TP[44]), vec3(TP[45], TP[46], TP[47]), p, n1, n2, n3)
		}
	}
	if id < 0.5 {
		c := mix(vec3(0.32, 0.46, 0.15), vec3(0.47, 0.57, 0.21), n1)
		c = mix(c, vec3(0.38, 0.50, 0.17), smoothstep(0.55, 0.75, n2)*0.5)
		// 마른 풀 얼룩(원작의 누런 풀밭)
		c = mix(c, vec3(0.56, 0.53, 0.28), smoothstep(0.58, 0.85, vnoise(p*0.33+vec2(3.7, 1.1)))*0.5)
		c *= 0.82 + 0.34*n3
		if n3 > 0.78 {
			c += vec3(0.05, 0.06, 0.02)
		}
		return c
	}
	if id < 1.5 {
		c := mix(vec3(0.36, 0.45, 0.17), vec3(0.47, 0.50, 0.24), n1)
		c = mix(c, vec3(0.52, 0.44, 0.28), smoothstep(0.6, 0.8, n2)*0.7)
		c *= 0.84 + 0.3*n3
		return c
	}
	if id < 2.5 {
		c := mix(vec3(0.52, 0.41, 0.26), vec3(0.64, 0.52, 0.34), n1)
		c *= 0.85 + 0.28*n3
		if n3 > 0.82 {
			c *= 0.75
		}
		return c
	}
	if id < 3.5 {
		c := mix(vec3(0.78, 0.68, 0.46), vec3(0.88, 0.79, 0.57), n1)
		c *= 0.92 + 0.14*n3
		return c
	}
	if id < 4.5 {
		c := mix(vec3(0.24, 0.30, 0.12), vec3(0.34, 0.32, 0.15), n1)
		c = mix(c, vec3(0.40, 0.30, 0.15), smoothstep(0.55, 0.85, n3)*0.6)
		c *= 0.85 + 0.25*n2
		return c
	}
	if id < 5.5 {
		w := sin(p.x*4.0+p.y*3.0+Time*1.4)*0.5 + 0.5
		c := mix(vec3(0.40, 0.58, 0.56), vec3(0.52, 0.66, 0.60), n1)
		c += vec3(0.05) * w * n2
		return c
	}
	if id < 6.5 {
		w1 := sin(p.x*2.7+p.y*1.9+Time*1.1+n1*4.0)
		w2 := sin(p.x*-1.6+p.y*3.1-Time*0.8+n2*3.0)
		w := (w1*w2)*0.5 + 0.5
		c := mix(vec3(0.13, 0.29, 0.47), vec3(0.20, 0.39, 0.58), n1)
		c += vec3(0.10, 0.12, 0.12) * smoothstep(0.75, 1.0, w)
		c *= 0.93 + 0.1*n3
		return c
	}
	c := mix(vec3(0.84, 0.88, 0.92), vec3(0.96, 0.97, 0.99), n1)
	c *= 0.94 + 0.08*n3
	return c
}

// detailCol: 행성 잔무늬(1 모래 물결, 2 눈, 3 금속 갑판, 4 화산암, 5 생체 살막, 6 얼음 균열, 7 자갈)
func detailCol(c vec3, p vec2, n1, n2, n3 float) vec3 {
	if Ground > 0.5 && (Detail > 6.5 || (Detail > 1.5 && Detail < 2.5)) {
		return c // 자갈·눈 반짝임은 땅 무늬가 맡는다(네모 얼룩 대신)
	}
	if Detail < 1.5 {
		r := sin((p.x*0.85+p.y*0.5)*7.0+vnoise(p*0.6)*7.0)*0.5 + 0.5
		return c * (0.93 + 0.1*r) * (0.97 + 0.06*smoothstep(0.6, 0.9, n2))
	}
	if Detail < 2.5 {
		sp := step(0.985, hash(floor(p*24.0)))
		return c*(0.97+0.05*vnoise(vec2(p.x*0.4, p.y*2.2))) + vec3(0.35)*sp
	}
	if Detail < 3.5 {
		cell := floor(p * 0.5)
		l := fract(p * 0.5)
		e := min(min(l.x, 1.0-l.x), min(l.y, 1.0-l.y))
		tone := 0.88 + 0.18*hash(cell*3.1+vec2(1.7, 9.3))
		cc := c * tone * (0.92 + 0.08*n3)
		cc *= 1.0 - 0.45*(1.0-smoothstep(0.012, 0.03, e))
		lt := step(0.93, hash(cell+vec2(4.1, 2.2))) * (1.0 - smoothstep(0.0, 0.06, length(l-0.12)))
		cc += vec3(1.0, 0.75, 0.35) * lt * (0.6 + 0.4*sin(Time*2.0+cell.x))
		return cc
	}
	if Detail < 4.5 {
		cr := abs(vnoise(p*1.7)-0.5) + abs(vnoise(p*4.3)-0.5)*0.5
		k := 1.0 - smoothstep(0.02, 0.06, cr)
		cc := c * (1.0 - 0.35*k)
		if Lava > 0.5 {
			cc += vec3(0.6, 0.18, 0.02) * k * (0.6 + 0.4*sin(Time*1.5+n1*5.0))
		}
		return cc
	}
	if Detail < 5.5 {
		v := 1.0 - smoothstep(0.0, 0.05, abs(vnoise(p*1.2+vec2(3.0, 1.0))-0.5))
		return mix(c, c*vec3(1.25, 0.85, 1.15), v*0.6)
	}
	if Detail < 6.5 {
		cr := 1.0 - smoothstep(0.0, 0.025, abs(vnoise(p*2.2)-0.5))
		return c*(1.0-0.18*cr) + vec3(0.12)*smoothstep(0.7, 0.95, n2)
	}
	sp := step(0.9, hash(floor(p*10.0)))
	return c * (1.0 - 0.22*sp) * (0.95 + 0.08*n3)
}

func Fragment(dstPos vec4, srcPos vec2, color vec4, custom vec4) vec4 {
	iso := (dstPos.xy-Center)/Scale + Cam
	a := iso.x / 32.0
	b := iso.y / 16.0
	p := vec2((a+b)*0.5, (b-a)*0.5)
 if Relief>0.5 {p=custom.xy}
	n1 := vnoise(p*0.8)*0.6 + vnoise(p*2.1)*0.4
	n2 := vnoise(p * 5.0)
	n3 := vnoise(p*21.0)*0.6 + vnoise(p*43.0)*0.4
	dsp := vec2(vnoise(p*1.6+vec2(7.1, 3.3)), vnoise(p*1.6+vec2(1.3, 9.7))) - 0.5
	// 도시 행성은 칸 경계를 거의 흐트러뜨리지 않아 건물 블록·다리 가장자리가 반듯하다
	q := p + dsp*(0.8-Void*0.8) - 0.5
	i0 := floor(q)
	f := smoothstep(0.08+Void*0.38, 0.92-Void*0.38, fract(q))
	id00 := tileID(i0)
	id10 := tileID(i0 + vec2(1, 0))
	id01 := tileID(i0 + vec2(0, 1))
	id11 := tileID(i0 + vec2(1, 1))
	w00 := (1.0 - f.x) * (1.0 - f.y)
	w10 := f.x * (1.0 - f.y)
	w01 := (1.0 - f.x) * f.y
	w11 := f.x * f.y
	// 네 귀퉁이 땅색(같은 땅이면 한 번만 계산) × 땅 무늬
	guv := (p + dsp*GRift) / 6.0
	t00 := tcol(id00, p, n1, n2, n3) * gtex(id00, guv)
	t10 := t00
	if abs(id10-id00) > 0.5 {
		t10 = tcol(id10, p, n1, n2, n3) * gtex(id10, guv)
	}
	t01 := t00
	if abs(id01-id00) > 0.5 {
		t01 = tcol(id01, p, n1, n2, n3) * gtex(id01, guv)
	}
	t11 := t00
	if abs(id11-id00) > 0.5 {
		t11 = tcol(id11, p, n1, n2, n3) * gtex(id11, guv)
	}
	c := t00*w00 + t10*w10 + t01*w01 + t11*w11
	ww := isWater(id00)*w00 + isWater(id10)*w10 + isWater(id01)*w01 + isWater(id11)*w11
	if ww > 0.01 {
		// 물: 물가에서 멀수록 깊은 파랑, 가까울수록 맑은 청록(원작의 열대 바다처럼). 일렁이는 물결 무늬와 반짝임.
		dq := p - 0.5
		d0 := floor(dq)
		df := smoothstep(0.0, 1.0, fract(dq))
		dep := mix(mix(depthAt(d0), depthAt(d0+vec2(1, 0)), df.x), mix(depthAt(d0+vec2(0, 1)), depthAt(d0+vec2(1, 1)), df.x), df.y)
		dn := clamp((dep-1.0+(n1-0.5)*1.6)/6.0, 0.0, 1.0)
		wc := mix(vec3(0.30, 0.64, 0.66), vec3(0.17, 0.47, 0.70), smoothstep(0.0, 0.45, dn))
		wc = mix(wc, vec3(0.11, 0.31, 0.56), smoothstep(0.45, 1.0, dn))
		if Theme > 0.5 {
			wc = mix(vec3(TP[36], TP[37], TP[38]), vec3(TP[48], TP[49], TP[50]), smoothstep(0.0, 1.0, dn))
		}
		if Void > 0.5 {
			wc = chasm(p, dn)
			// 건너편 벽: 화면 위쪽(뒤쪽) 땅 블록의 앞면이 심연 아래로 이어진다.
			// 뒤쪽 대각선으로 몇 칸 짚어 처음 만나는 땅 칸의 모서리까지 거리 = 벽 깊이.
			wt := -1.0
			wx := 0.0
			bt := 0.0 // 뒤가 다리면 얇은 들보만
			for k := 1; k <= 6; k++ {
				if wt < 0.0 {
					tq := floor(p - vec2(float(k)*0.3))
					tid := tileID(tq)
					if tid > -0.5 && isWater(tid) < 0.5 {
						ex := p.x - tq.x - 1.0
						ey := p.y - tq.y - 1.0
						wt = max(max(ex, ey), 0.0)
						wx = step(ey, ex)
						if tid > 4.5 && tid < 5.5 {
							bt = 1.0
						}
					}
				}
			}
			if bt > 0.5 && wt < 0.3 {
				wc = mix(vec3(TP[33], TP[34], TP[35])*mix(0.55, 0.38, wx), wc, smoothstep(0.16, 0.26, wt))
			} else if wt >= 0.0 && bt < 0.5 {
				z := wt / 1.2247
				u := mix(p.x-wt, p.y-wt, wx)
				wall := vec3(TP[30], TP[31], TP[32]) * mix(0.62, 0.42, wx)
				wv := fract(vec2(u*4.0, z*7.0))
				wc0 := floor(vec2(u*4.0, z*7.0))
				win := step(0.25, wv.x) * step(wv.x, 0.75) * step(0.3, wv.y) * step(wv.y, 0.75)
				lit := step(0.62, hash(wc0+vec2(5.3, 1.1)))
				wall = mix(wall, wall*0.45, win)
				wall += vec3(TP[39], TP[40], TP[41]) * win * lit * 0.8
				rib := 1.0 - smoothstep(0.0, 0.05, abs(fract(u*0.5)-0.5)-0.44)
				wall *= 1.0 - 0.3*rib
				wall *= 1.0 - smoothstep(0.0, 1.4, z)*0.75
				wc = mix(wall, wc, smoothstep(0.75, 1.45, z))
			}
		}
		if Lava > 0.5 {
			// 용암: 어두운 껍질 사이로 빛나는 갈라짐이 천천히 흐른다
			cr := vnoise(p*1.3 + vec2(Time*0.05, Time*0.03))
			cr2 := vnoise(p*3.1 - vec2(Time*0.08, 0))
			hot := smoothstep(0.45, 0.75, cr*0.7+cr2*0.3)
			wc = mix(vec3(TP[48], TP[49], TP[50]), vec3(TP[36], TP[37], TP[38]), hot)
			wc += vec3(0.25, 0.1, 0.0) * smoothstep(0.7, 0.95, cr2) * (0.6 + 0.4*sin(Time*2.0+n1*6.0))
		}
		if Void < 0.5 {
			// 물결: 두 방향 노이즈가 겹친 밝은 줄(카우스틱 흉내)
			r1 := vnoise(p*1.9 + vec2(Time*0.16, Time*0.06))
			r2 := vnoise(p*2.5 - vec2(Time*0.1, -Time*0.13))
			rip := 1.0 - abs(r1-r2)*2.0
			rip = pow(clamp(rip, 0.0, 1.0), 8.0)
			wc += vec3(0.06, 0.08, 0.075) * rip * (1.0 - dn*0.6)
			// 반짝임
			gl := smoothstep(0.93, 0.99, vnoise(p*9.0+vec2(Time*0.6, Time*0.4))) * n3
			wc += vec3(0.25) * gl
		}
		c = mix(c, wc, ww)
	}
	foam := smoothstep(0.15, 0.4, ww) * (1.0 - smoothstep(0.55, 0.85, ww))
	foam *= 0.55 + 0.45*sin(Time*1.8+n2*8.0)
	if Void > 0.5 {
		// 심연 가장자리: 밝은 금속 턱과 경고 줄무늬(행성 '모래' 색)
		lip := vec3(TP[18], TP[19], TP[20])
		st := step(0.5, fract((p.x+p.y)*1.5))
		c = mix(c, mix(lip, lip*0.25, st*0.7), smoothstep(0.08, 0.3, ww)*(1.0-smoothstep(0.3, 0.5, ww))*0.9)
	} else if Lava > 0.5 {
		c = mix(c, vec3(1.0, 0.55, 0.15), foam*0.5)
	} else {
		c = mix(c, vec3(0.82, 0.88, 0.84), foam*0.45)
	}
	// 건물 둘레: 닳은 흙과 돌 포장(물 위는 빼고)
	wq := p - 0.5
	k0 := floor(wq)
	kf := smoothstep(0.0, 1.0, fract(wq))
	wr := mix(mix(wearAt(k0), wearAt(k0+vec2(1, 0)), kf.x), mix(wearAt(k0+vec2(0, 1)), wearAt(k0+vec2(1, 1)), kf.x), kf.y)
	land := 1.0 - smoothstep(0.1, 0.5, ww)
	if wr.x > 0.01 {
		dm := smoothstep(0.2, 0.7, wr.x+(n2-0.5)*0.45) * land
		dirt := mix(vec3(0.52, 0.42, 0.28), vec3(0.64, 0.54, 0.37), n1) * (0.86 + 0.26*n3)
		c = mix(c, dirt, dm)
	}
	if wr.y > 0.01 {
		pm := smoothstep(0.3, 0.65, wr.y+(n2-0.5)*0.5) * land
		pv := paving(p, c, n2)
		c = mix(c, pv.rgb, pm*pv.a)
	}
	// 행성 잔무늬(땅만)
	if Detail > 0.5 && land > 0.01 {
		c = mix(c, detailCol(c, p, n1, n2, n3), land)
	}
	// 카빌라 선봉군 살막: 칸 값을 부드럽게 잇고 잡음으로 가장자리를 흐트러뜨린 보라·적갈색 살결과 핏줄
	if Biomat > 0.5 && land > 0.01 {
		cq := p - 0.5
		c0 := floor(cq)
		cf := smoothstep(0.0, 1.0, fract(cq))
		cv := mix(mix(biomatAt(c0), biomatAt(c0+vec2(1, 0)), cf.x), mix(biomatAt(c0+vec2(0, 1)), biomatAt(c0+vec2(1, 1)), cf.x), cf.y)
		if cv > 0.01 {
			ce := smoothstep(0.36, 0.6, cv+(n1-0.5)*0.3+(n2-0.5)*0.22)
			bump := vnoise(p*3.3) * 0.6 + n3*0.4
			cc := mix(vec3(0.22, 0.11, 0.17), vec3(0.42, 0.22, 0.31), bump)
			vein := 1.0 - smoothstep(0.0, 0.06, abs(vnoise(p*1.4+vec2(5.0, 2.0))-0.5))
			vein2 := 1.0 - smoothstep(0.0, 0.05, abs(vnoise(p*3.1+vec2(1.0, 7.0))-0.5))
			cc = mix(cc, vec3(0.55, 0.30, 0.38), vein*0.6+vein2*0.25)
			cc *= 0.92 + 0.08*sin(Time*1.3+n1*6.0)*vein
			rim := smoothstep(0.0, 0.35, ce) * (1.0 - smoothstep(0.35, 0.8, ce))
			cc = mix(cc, cc*0.55+vec3(0.05, 0.02, 0.0), rim*0.7)
			c = mix(c, cc, ce*land)
		}
	}
	// 구름 그림자: 아주 낮은 주파수 잡음이 천천히 흘러간다
	if Clouds > 0.01 {
		cl := smoothstep(0.48, 0.72, vnoise(p*0.06+vec2(Time*0.018, Time*0.011))*0.7+vnoise(p*0.15+vec2(Time*0.03, 0))*0.3)
		c *= 1.0 - Clouds*0.16*cl
	}
	// 완만한 언덕 음영 눈속임(땅만): 낮은 주파수 높이 노이즈의 기울기로 왼쪽 위 빛을 받는 비탈은 밝게, 반대는 어둡게
	if land > 0.01 {
		hp := p * 0.2
		h0 := vnoise(hp)
		gx := vnoise(hp+vec2(0.12, 0)) - h0
		gy := vnoise(hp+vec2(0, 0.12)) - h0
		sh := clamp(1.0-(gx*0.75-gy*0.3)*5.5, 0.84, 1.14)
		c *= mix(1.0, sh, land)
	}
	c = grade(c)
	if Fog > 0.5 {
		fq := p - 0.5
		j0 := floor(fq)
		ff := smoothstep(0.0, 1.0, fract(fq))
		v := mix(mix(fogAt(j0), fogAt(j0+vec2(1, 0)), ff.x), mix(fogAt(j0+vec2(0, 1)), fogAt(j0+vec2(1, 1)), ff.x), ff.y)
		br := smoothstep(0.05, 0.5, v)*0.55 + smoothstep(0.5, 0.95, v)*0.45
		c *= br
	}
	if Relief>0.5 {c*=custom.z}
	return vec4(c, 1.0)
}
`

type sprKey struct {
	k    uint8
	id   int32
	civ  int16
	col  int8
	dir  int8
	anim int8
	fr   int8
	age  int8
	zb   int8
}

var zoomBuckets = []float64{0.4, 0.5, 0.625, 0.75, 0.875, 1, 1.125, 1.25, 1.4, 1.6, 1.8, 2, 2.25, 2.5, 2.8, 3.2, 3.6, 4, 4.5, 5}

func bucketOf(s float64) int {
	best, bd := 0, math.Inf(1)
	for i, b := range zoomBuckets {
		if d := math.Abs(math.Log(s / b)); d < bd {
			best, bd = i, d
		}
	}
	return best
}

type Renderer struct {
	relief   reliefRender
	shader   *ebiten.Shader
	mapTex   *ebiten.Image
	fogTex   *ebiten.Image
	mapPix   []byte
	fogPix   []byte
	mapW     int
	sprites  map[sprKey]*Sprite
	bakes    map[sprKey]*bakeJob
	sprBytes int
	wx       weather
	last     map[int]lastSpr
	used     map[int]float64
	budget   time.Time
	spent    time.Duration
	CamX     float64
	CamY     float64
	S        float64
	W, H     int
	OX, OY   int
	clock    float64
	terrGen  int
	wearSig  int
	silL     *ebiten.Image
	silM     *ebiten.Image
	depth    []byte
	wearBuf  []float64
	miniImg  *ebiten.Image
	miniPix  []byte
	miniT    float64
	miniMark []miniMark
	whiteImg *ebiten.Image
	sfx      sfRenderExt
}

func NewRenderer() *Renderer {
	sh, err := ebiten.NewShader([]byte(terrainShaderSrc))
	if err != nil {
		panic(err)
	}
	r := &Renderer{shader: sh, sprites: map[sprKey]*Sprite{}, used: map[int]float64{}, S: 1}
	r.whiteImg = ebiten.NewImage(3, 3)
	r.whiteImg.Fill(color.White)
	return r
}

func (r *Renderer) Reset(g *Game) {
	for _, p := range g.P { // start fetching the players' unit model packs now (m750_baked_mesh.go)
		if p != nil && p.Civ != nil && p.Civ.SF != nil && len(p.Civ.SF.Units) > 0 {
			bakedLookup(p.Civ.SF.Units[0].ID)
		}
	}
	r.setRelief(g.Map)
	n := g.Map.W
	if r.mapTex == nil || r.mapW != n {
		if r.mapTex != nil {
			r.mapTex.Deallocate()
			r.fogTex.Deallocate()
			r.miniImg.Deallocate()
		}
		r.mapTex = ebiten.NewImage(n, n)
		r.fogTex = ebiten.NewImage(n, n)
		r.miniImg = ebiten.NewImage(n, n)
		r.mapW = n
		r.mapPix = make([]byte, n*n*4)
		r.fogPix = make([]byte, n*n*4)
		r.miniPix = make([]byte, n*n*4)
	}
	r.updateTerrain(g)
	r.miniT = -10
}

func (r *Renderer) updateTerrain(g *Game) {
	for i := range g.Map.T {
		r.mapPix[i*4] = renderTileID(g.Map, i)
		r.mapPix[i*4+2] = 0
		r.mapPix[i*4+3] = 255
	}
	r.waterDepth(g)
	r.mapTex.WritePixels(r.mapPix)
}

func (r *Renderer) waterDepth(g *Game) {
	n := g.Map.W
	if len(r.depth) != n*n {
		r.depth = make([]byte, n*n)
	}
	q := make([]int, 0, n*n)
	vd := voidMap()
	for i, t := range g.Map.T {
		if t == TWater || t == TShallow && !vd {
			r.depth[i] = 63
		} else {
			r.depth[i] = 0
			q = append(q, i)
		}
	}
	for h := 0; h < len(q); h++ {
		i := q[h]
		x, y := i%n, i/n
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := x+d[0], y+d[1]
			if nx < 0 || ny < 0 || nx >= n || ny >= n {
				continue
			}
			j := ny*n + nx
			if r.depth[j] > r.depth[i]+1 {
				r.depth[j] = r.depth[i] + 1
				q = append(q, j)
			}
		}
	}
}

func (r *Renderer) updateFog(g *Game) {
	p := g.P[g.Human]
	for i := range g.Map.T {
		v := byte(0)
		if p.Visible != nil {
			if p.Visible[i] {
				v = 128
			} else if p.Explored[i] {
				v = 64
			}
		}
		if i < len(r.depth) {
			v += r.depth[i]
		}
		r.mapPix[i*4+1] = v
	}
	r.mapTex.WritePixels(r.mapPix)
}

func (r *Renderer) ToScreen(wx, wy, wz float64) (float64, float64) {
	ix, iy := projIso(V3{wx, wy, wz + r.relief.world.groundZ(wx, wy)})
	return (ix-r.CamX)*r.S + float64(r.OX) + float64(r.W)/2, (iy-r.CamY)*r.S + float64(r.OY) + float64(r.H)/2
}

func (r *Renderer) ToWorld(sx, sy float64) (float64, float64) { return r.reliefWorld(sx, sy) }
func (r *Renderer) flatWorld(sx, sy float64) (float64, float64) {
	ix := (sx-float64(r.OX)-float64(r.W)/2)/r.S + r.CamX
	iy := (sy-float64(r.OY)-float64(r.H)/2)/r.S + r.CamY
	a, b := ix/isoHX, iy/isoHY
	return (a + b) / 2, (b - a) / 2
}

func (r *Renderer) CenterOn(wx, wy float64) {
	r.CamX, r.CamY = projIso(V3{wx, wy, r.relief.world.groundZ(wx, wy)})
}

func (r *Renderer) ClampCam(g *Game) {
	n := float64(g.Map.W)
	r.CamX = math.Max(-n*isoHX, math.Min(n*isoHX, r.CamX))
	r.CamY = math.Max(0, math.Min(2*n*isoHY, r.CamY))
}

// bakedSeen: the baked-model generation the cached unit sprites were built with (m750_baked_mesh.go).
var bakedSeen int

// bakedStale: unit sprites that were mid-bake when a model pack arrived.
var bakedStale map[sprKey]bool

func (r *Renderer) sprite(k sprKey, build func() *Mesh, shadow bool) *Sprite {
	if bakedSeen != bakedGen {
		// a faction's model pack arrived: drop the unit sprites drawn with the stand-in models
		bakedSeen = bakedGen
		for sk, s := range r.sprites {
			if sk.k == 0 {
				// units keep showing the old image (r.last) until the new one is baked
				r.sprBytes -= s.W * s.H * 4
				delete(r.sprites, sk)
			}
		}
		for bk := range r.bakes { // sprites still being baked from a stand-in model are redone when they land
			if bk.k == 0 {
				if bakedStale == nil {
					bakedStale = map[sprKey]bool{}
				}
				bakedStale[bk] = true
			}
		}
	}
	if s, ok := r.sprites[k]; ok {
		s.last = r.clock
		return s
	}
	if _, busy := r.bakes[k]; busy {
		return nil
	}
	if shotPath == "" && r.spent > 14*time.Millisecond {
		return nil
	}
	t0 := time.Now()
	m := build()
	if m == nil {
		return nil
	}
	if asyncBake && (m.ZBuf || zbufAll) && len(r.bakes) < 4 {

		ensureRenderInit()
		j := &bakeJob{p: planRender(m, zoomBuckets[k.zb], shadow, 0.32), done: make(chan *zRaster, 1)}
		j.p.yield = true
		if r.bakes == nil {
			r.bakes = map[sprKey]*bakeJob{}
		}
		r.bakes[k] = j
		go func() { j.done <- zbufRaster(j.p) }()
		var prev *Sprite
		if j.p.SS > 1 && j.p.w*j.p.h > 14000 {
			// big sprite: quick low-resolution preview until the full bake lands
			pp := *j.p
			pp.SS, pp.lod, pp.yield = 1, true, false
			pp.W2, pp.H2 = pp.w, pp.h
			prev = finishRender(&pp, zbufRaster(&pp))
			r.keep(k, prev)
		}
		r.spent += time.Since(t0)
		return prev
	}
	s := RenderMesh(m, zoomBuckets[k.zb], shadow, 0.32)
	r.keep(k, s)
	r.spent += time.Since(t0)
	return s
}

func (r *Renderer) keep(k sprKey, s *Sprite) {
	if old, ok := r.sprites[k]; ok {
		r.sprBytes -= old.W * old.H * 4 // replacing a preview
		old.Img.Deallocate()
	}
	s.last = r.clock
	r.sprites[k] = s
	r.sprBytes += s.W * s.H * 4
}

var asyncBake = os.Getenv("CW_SYNCBAKE") == ""

type bakeJob struct {
	p    *renderPlan
	done chan *zRaster
}

func (r *Renderer) pumpBakes() {
	for k, j := range r.bakes {
		if r.spent > 10*time.Millisecond {
			return
		}
		select {
		case zr := <-j.done:
			t0 := time.Now()
			r.keep(k, finishRender(j.p, zr))
			delete(r.bakes, k)
			if bakedStale[k] {
				delete(bakedStale, k)
				if s := r.sprites[k]; s != nil {
					r.sprBytes -= s.W * s.H * 4
					delete(r.sprites, k)
				}
			}
			r.spent += time.Since(t0)
		default:
		}
	}
}

const sprBudget = 320 << 20

func (r *Renderer) trimSprites() {
	if r.sprBytes <= sprBudget {
		return
	}
	type ent struct {
		k sprKey
		t float64
	}
	var es []ent
	for k, s := range r.sprites {
		if k.k != 3 {
			es = append(es, ent{k, s.last})
		}
	}
	sort.Slice(es, func(i, j int) bool { return es[i].t < es[j].t })
	for _, e := range es {
		if r.sprBytes <= sprBudget*3/4 {
			break
		}
		s := r.sprites[e.k]
		if r.clock-s.last < 2 {
			break
		}
		r.sprBytes -= s.W * s.H * 4
		delete(r.sprites, e.k)
	}
}

func (r *Renderer) drawSprite(dst *ebiten.Image, s *Sprite, wx, wy, wz float64, zb int, alpha float64, tint RGB, dark bool) {
	r.drawSpriteM(dst, s, wx, wy, wz, zb, alpha, tint, dark, false)
}

func (r *Renderer) drawSpriteM(dst *ebiten.Image, s *Sprite, wx, wy, wz float64, zb int, alpha float64, tint RGB, dark, mir bool) {
	if s == nil {
		return
	}
	sx, sy := r.ToScreen(wx, wy, wz)
	f := r.S / zoomBuckets[zb]
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-s.AX, -s.AY)
	op.GeoM.Scale(ternF(mir, -f, f), f)
	op.GeoM.Translate(sx, sy)
	if dark {
		op.ColorScale.Scale(0.55, 0.55, 0.55, 1)
	}
	if tint != (RGB{}) {
		op.ColorScale.Scale(float32(tint.R), float32(tint.G), float32(tint.B), 1)
	}
	if alpha < 1 {
		op.ColorScale.ScaleAlpha(float32(alpha))
	}
	dst.DrawImage(s.Img, op)
}

func dir8(a float64) int8 {
	d := int(math.Round(a/(math.Pi/4))) % 8
	if d < 0 {
		d += 8
	}
	return int8(d)
}

func dir16(a float64) (int8, bool) {
	k := int(math.Round(a/(math.Pi/8))) % 16
	if k < 0 {
		k += 16
	}
	if k >= 2 && k <= 10 {
		return int8(k), false
	}
	return int8(((4-k)%16 + 16) % 16), true
}

func (r *Renderer) unitSprite(g *Game, e *Ent, zb int) (*Sprite, bool) {
	if modRT != nil { // a user mod's unit (m734_mods.go): its sprite sheet, or the model of the unit it is based on
		if s, mir, ok := r.modUnitSpriteFor(e, zb); ok {
			return s, mir
		}
		if b := modAddedUnit(e.U); b != nil {
			cp := *e
			cp.U = b
			e = &cp
		}
	}
	originalUnit := e.U

	if u, owner, tree := zraV17DisguiseAppearance(g, g.P[g.Human], e); tree {
		n := &Ent{NK: NTree, X: e.X, Y: e.Y}
		return r.natSprite(n, zb), false
	} else if u != nil {
		copy := *e
		copy.U = u
		if owner >= 0 && owner < len(g.P) {
			copy.Owner = owner
		}
		e = &copy
	}
	if e.U == originalUnit && r24zCocooned(g, e) {
		return r.r24zCocoonSprite(g, e, zb), false
	}
	p := g.P[e.Owner]
	anim := int8(e.Anim)
	fr := int8(0)
	if anim == 1 {

		fr = int8(int(e.AnimT*1.5*float64(walkFrames)*math.Max(0.5, math.Min(2.0, g.unitSpeed(e)/0.95))) % walkFrames)
	} else if anim == 2 {
		fr = int8(int(e.AnimT*5) % 4)
	}
	if e.U.Cat == "siege" && e.U.Int == "h_counterweight_engine_2" && e.Packed {
		anim = 3
	}
	d, mir := dir16(e.Dir)
	if mir {
		if unit := sfUnitByID[e.U.ID]; unit != nil && (unit.Key == "subu_sitoti" || unit.Key == "ibrebel_redeemer") {

			d, mir = (20-d)%16, false
		}
	}
	mode := int8(0)
	if e.U == originalUnit {
		mode = v17VUFAMode(g, e)
		if v19Gliding(e) {
			mode = 10
		}
	}
	k := sprKey{k: 0, id: int32(e.U.ID), civ: int16(p.Civ.Index), col: int8(p.ColorIdx), dir: d, anim: anim, fr: fr, age: mode, zb: int8(zb)}
	if e.U.ID == sheepUnitID { // a captured map animal looks like the planet's herd animal, not like its owner
		k.civ, k.col = int16(-1-sfPlanetIdx()), 0
	}
	s := r.sprite(k, func() *Mesh {
		if mode == 10 {
			return v19GliderMesh(e.U, p.Civ, p.Color, float64(d)*math.Pi/8)
		}
		return v17VUFAMesh(e.U, p.Civ, p.Color, float64(d)*math.Pi/8, int(anim), int(fr), mode)
	}, false)
	if s == nil {

		k.anim, k.fr = 0, 0
		if s2, ok := r.sprites[k]; ok {
			return s2, mir
		}
	}
	return s, mir
}

func (r *Renderer) stickU(id int, s *Sprite, mir bool, zb int) (*Sprite, bool, int) {
	if r.last == nil {
		r.last = map[int]lastSpr{}
	}
	if s != nil {
		r.last[id] = lastSpr{s, zb, mir}
		return s, mir, zb
	}
	if l, ok := r.last[id]; ok {
		return l.s, l.mir, l.zb
	}
	return nil, mir, zb
}

var unitShear = func() ebiten.GeoM {
	var m ebiten.GeoM
	t := 1 / shadowDir.Z
	dx := (-shadowDir.X + shadowDir.Y) * t * isoHX / isoZ
	dy := (-shadowDir.X - shadowDir.Y) * t * isoHY / isoZ
	m.SetElement(0, 0, 1)
	m.SetElement(0, 1, -dx)
	m.SetElement(1, 0, 0)
	m.SetElement(1, 1, math.Max(-dy, 0.22))
	return m
}()

func (r *Renderer) drawUnitShadows(dst *ebiten.Image, g *Game, items []drawItem, zb int) {
	for _, it := range items {
		e := it.e
		if e.T != EUnit || e.Dead {
			continue
		}
		s0, mir := r.unitSprite(g, e, zb)
		s, mir, zb2 := r.stickU(e.ID, s0, mir, zb)
		if s == nil {
			continue
		}
		sx, sy := r.ToScreen(e.X, e.Y, 0)
		f := r.S / zoomBuckets[zb2]

		w := float64(s.W) * f
		if e.IsShip() {
			w *= 0.8
		}
		if e.Flies() {

			off := e.U.Alt * isoZ * r.S * 0.35
			drawShadowBlob(dst, sx+off, sy+off*0.15, w*0.45, w*0.2, 0.35)
			continue
		}
		sk := burShadowK(g, e)
		if sk <= 0.01 {
			continue
		}
		drawShadowBlob(dst, sx+w*0.16, sy+1*r.S, w*0.55, w*0.24, 0.5*sk)

		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Translate(-s.AX, -s.AY)
		op.GeoM.Scale(ternF(mir, -f, f), f)
		op.GeoM.Concat(unitShear)
		op.GeoM.Translate(sx, sy)
		op.ColorScale.Scale(0, 0, 0, float32(0.4*sk))
		dst.DrawImage(s.Img, op)
	}
}

func (r *Renderer) bldSprite(g *Game, e *Ent, zb int) *Sprite {
	p := g.P[e.Owner]

	age := p.Age
	v := bldVariant(g, e)
	k := sprKey{k: 1, id: int32(e.BK) | int32(v)<<8, civ: int16(p.Civ.Index), col: int8(p.ColorIdx), age: int8(age), zb: int8(zb)}
	bk := e.BK
	if !e.Built && !isFieldK(bk) {

		stage := constructStage(e.Progress)
		k.anim = int8(stage + 1)
		fw, fh := e.fw(), e.fh()
		return r.sprite(k, func() *Mesh {
			return constructionMesh(buildingMeshV(bk, p.Civ, p.Color, age, v), bk, styleOf(p.Civ), fw, fh, stage)
		}, true)
	}
	return r.sprite(k, func() *Mesh { return buildingMeshV(bk, p.Civ, p.Color, age, v) }, true)
}

func bldVariant(g *Game, e *Ent) int {
	p := g.P[e.Owner]
	switch {
	case e.BK == BPasture:
		return pastureAnimals(e)
	case isWallK(e.BK):
		v := g.wallMask(e)
		if e.BK == BWall && p.Techs[194] {
			v |= vFort
		}
		return v
	case isGateK(e.BK):
		v := 0
		if e.fh() > e.fw() {
			v |= vGateY
		}
		if g.gateOpen(e) {
			v |= vGateOpen
		}
		if e.BK == BGate && p.Techs[194] {
			v |= vGateFort
		}
		return v
	case e.BK == BFishTrap:
		if !e.Built || e.FoodLeft <= 0 {
			return 1
		}
		return 0
	}
	return defaultVariant(e.BK)
}

func (r *Renderer) natSprite(e *Ent, zb int) *Sprite {
	v := e.Var
	tv := v % 3
	if e.NK == NTree && v/3 == 0 && (int(e.X)*7+int(e.Y)*13)%9 == 0 {
		tv += 3
	}
	k := sprKey{k: 2, id: int32(e.NK), fr: int8(v), anim: int8(tv), zb: int8(zb), civ: int16(sfPlanetIdx())}
	return r.sprite(k, func() *Mesh {
		if e.NK == NTree {
			return treeMesh(v/3, tv)
		}
		return natMesh(e.NK, v%3)
	}, true)
}

type drawItem struct {
	e     *Ent
	depth float64
	dark  bool
}

func (r *Renderer) Draw(dst *ebiten.Image, g *Game, ui *UI) {
	r.budget = time.Now()
	r.spent = 0
	r.pumpBakes()
	r.clock += 1.0 / 60
	zb := bucketOf(r.S)
	r.used[zb] = r.clock
	r.purge()
	if g.dirty {
		for i := range g.Map.T {
			r.mapPix[i*4] = renderTileID(g.Map, i)
		}
		r.updateWear(g)
	}
	r.updateFog(g)
	view := dst.SubImage(imageRect(r.OX, r.OY, r.W, r.H)).(*ebiten.Image)

	var vs [4]ebiten.Vertex
	n := float32(g.Map.W)
	corners := [4][2]float32{{float32(r.OX), float32(r.OY)}, {float32(r.OX + r.W), float32(r.OY)}, {float32(r.OX), float32(r.OY + r.H)}, {float32(r.OX + r.W), float32(r.OY + r.H)}}
	srcs := [4][2]float32{{0, 0}, {n, 0}, {0, n}, {n, n}}
	for i := range vs {
		vs[i] = ebiten.Vertex{DstX: corners[i][0], DstY: corners[i][1], SrcX: srcs[i][0], SrcY: srcs[i][1], ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1}
	}
	op := &ebiten.DrawTrianglesShaderOptions{}
	op.Images[0] = r.mapTex
	biomat := float32(0)
	if ci := r.biomatImage(g); ci != nil {
		op.Images[1], biomat = ci, 1
	}
	fog := float32(1)
	if g.P[g.Human].NoFog {
		fog = 0
	}
	op.Uniforms = map[string]any{
		"Cam":    []float32{float32(r.CamX), float32(r.CamY)},
		"Scale":  float32(r.S),
		"Center": []float32{float32(r.OX) + float32(r.W)/2, float32(r.OY) + float32(r.H)/2},
		"Time":   float32(r.clock),
		"Fog":    fog,
		"Biomat": biomat,
	}
	sfThemeUniforms(op.Uniforms, g)
	if gi, gw := xteGround(); gi != nil {
		op.Images[2] = gi
		op.Uniforms["Ground"], op.Uniforms["GRift"] = float32(1), gw
	}
	if r.relief.world != nil {
		r.drawRelief(view, op)
	} else {
		view.DrawTrianglesShader(vs[:], []uint16{0, 1, 2, 1, 3, 2}, r.shader, op)
	}
	r.drawPlanetSky(view, g)

	hp := g.P[g.Human]

	wx0, wy0 := r.ToWorld(float64(r.OX), float64(r.OY))
	wx1, wy1 := r.ToWorld(float64(r.OX+r.W), float64(r.OY))
	wx2, wy2 := r.ToWorld(float64(r.OX), float64(r.OY+r.H))
	wx3, wy3 := r.ToWorld(float64(r.OX+r.W), float64(r.OY+r.H))
	_ = wx0
	_ = wy3
	minA := math.Min(wx0-wy0, wx2-wy2) - 6
	maxA := math.Max(wx1-wy1, wx3-wy3) + 6
	minB := math.Min(wx0+wy0, wx1+wy1) - 6
	maxB := math.Max(wx2+wy2, wx3+wy3) + 12
	items := make([]drawItem, 0, 1024)
	explored := func(x, y float64) (bool, bool) {
		if hp.NoFog {
			return true, true
		}
		xi, yi := int(x), int(y)
		if !g.Map.In(xi, yi) || hp.Explored == nil {
			return false, false
		}
		i := g.Map.I(xi, yi)
		return hp.Explored[i], hp.Visible[i]
	}
	for _, e := range g.Kuli {
		if e.Dead && e.T != EUnit || e.In != 0 {
			continue
		}
		cx, cy := e.CX(), e.CY()
		a, b := cx-cy, cx+cy
		if a < minA || a > maxA || b < minB || b > maxB {
			continue
		}
		ex, vis := explored(cx, cy)
		dark := false
		switch e.T {
		case EUnit:
			if (!vis || e.Ab != nil && g.abHidden(hp, e)) && !g.Allied(e.Owner, g.Human) {
				continue
			}
		default:
			if !ex {
				continue
			}
			dark = !vis
		}
		items = append(items, drawItem{e, depthOf(e), dark})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].depth != items[j].depth {
			return items[i].depth < items[j].depth
		}
		return items[i].e.ID < items[j].e.ID
	})

	r.drawDoodads(view, g, zb, hp)
	r.drawRemains(view, g, zb)
	r.drawScorch(view, g, hp)
	r.drawV21Stumps(view, g, zb)

	for _, it := range items {
		e := it.e
		if e.T == EBuilding && isFieldK(e.BK) {
			r.drawEnt(view, g, it, zb)
		}
	}
	for _, it := range items {
		if it.e.Sel {
			r.drawSelection(view, g, it.e)
		}
	}
	if ui != nil {
		ui.drawGroundOverlay(view, g, r)
	}
	r.drawUnitShadows(view, g, items, zb)
	r.drawTeamRings(view, g, items)

	sp := r.visibleSpiresMega(g, hp)
	si := 0
	for _, it := range items {
		if it.e.T == EBuilding && isFieldK(it.e.BK) {
			continue
		}
		for si < len(sp) && sp[si].s.depth < it.depth {
			r.drawSpire(view, sp[si], zb)
			si++
		}
		r.drawEnt(view, g, it, zb)
	}
	for ; si < len(sp); si++ {
		r.drawSpire(view, sp[si], zb)
	}
	r.drawOccluded(view, g, items, sp, zb)

	for _, p := range g.Proj {
		r.drawProjectile(view, p)
	}

	for _, f := range g.FX {
		r.drawFX(view, f, ui)
	}
	r.drawSupers(view, g)
	r.drawG6Shields(view, g, items)
	r.drawAbilities(view, g)
	r.drawWeather(view, g)

	for _, it := range items {
		e := it.e
		if e.Dead || e.T == ENature || e.St == nil {
			continue
		}
		if e.BurnT > 0 && !it.dark {
			r.drawBurn(view, e)
		}
		if e.Sel || ((e.HP < e.St.HP || e.Shield < e.St.Shield) && e.T == EUnit && ui != nil && ui.showAllHP) || (e.T == EBuilding && !e.Built && e.Owner == g.Human) || (e.T == EUnit && e.PackDir != 0 && !it.dark) {
			r.drawHPBar(view, g, e)
		}
		r.r24zGauge(view, g, e, it.dark)

		if len(e.Inside) > 0 && ui != nil && !it.dark && (g.Allied(e.Owner, g.Human)) {
			h := 0.6
			if e.T == EBuilding {
				h = 0.6 + float64(e.Size)*0.7
			}
			sx, sy := r.ToScreen(e.CX(), e.CY(), h)
			bw := 22 * r.S
			vector.FillRect(view, float32(sx-bw/2), float32(sy-16*r.S), float32(bw), float32(13*r.S), color.NRGBA{20, 16, 10, 210}, false)
			ui.textB(view, itoa(len(e.Inside)), sx, sy-17*r.S, 10*r.S/ui.Sc, colGold, alignCenter)
		}

		if !it.dark && e.T == EUnit && e.HasRelic {
			r.drawRelicCarry(view, e)
		}
		if !it.dark && ui != nil && e.T == EBuilding && len(e.Garrison) > 0 {
			r.drawRelicBadge(view, g, e, ui)
		}
	}
	if g.S.Mode == "battleroyale" {
		c := float64(g.Map.W) / 2
		r.drawWorldCircle(view, c, c, g.storm, color.NRGBA{200, 60, 255, 200}, 2)
	}
}

type lastSpr struct {
	s   *Sprite
	zb  int
	mir bool
}

func (r *Renderer) stick(id int, s *Sprite, zb int) (*Sprite, int) {
	if r.last == nil {
		r.last = map[int]lastSpr{}
	}
	if s != nil {
		r.last[id] = lastSpr{s, zb, false}
		return s, zb
	}
	if l, ok := r.last[id]; ok {
		return l.s, l.zb
	}
	return nil, zb
}

func (r *Renderer) purge() {
	r.trimSprites()
	if len(r.last) > 20000 {
		r.last = map[int]lastSpr{}
	}
	for zb, t := range r.used {
		if r.clock-t > 20 {
			for id, l := range r.last {
				if l.zb == zb {
					delete(r.last, id)
				}
			}
			for k, s := range r.sprites {
				if int(k.zb) == zb && k.k != 3 {
					s.Img.Deallocate()
					r.sprBytes -= s.W * s.H * 4
					delete(r.sprites, k)
				}
			}
			delete(r.used, zb)
		}
	}
}

func (r *Renderer) drawEnt(dst *ebiten.Image, g *Game, it drawItem, zb int) {
	e := it.e
	switch e.T {
	case EUnit:
		s0, mir := r.unitSprite(g, e, zb)
		s, mir, zb := r.stickU(e.ID, s0, mir, zb)
		alpha := 1.0
		if e.Dead {
			alpha = math.Max(0, 1-e.DeadT/2)

			if s != nil {
				sx, sy := r.ToScreen(e.X, e.Y, 0)
				f := r.S / zoomBuckets[zb]
				t := math.Min(1, e.DeadT/0.45)
				t = t * t
				side := 1.0
				if e.ID%2 == 0 {
					side = -1
				}
				if e.IsShip() {
					side = 0
				}
				if e.Flies() {

					fall := math.Min(1, e.DeadT/0.9)
					fz := e.U.Alt * (1 - fall*fall)
					fx, fy := r.ToScreen(e.X+e.DeadT*0.6*math.Cos(e.Dir), e.Y+e.DeadT*0.6*math.Sin(e.Dir), fz)
					op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
					op.GeoM.Translate(-s.AX, -s.AY)
					op.GeoM.Scale(ternF(mir, -f, f), f)
					op.GeoM.Rotate(side * fall * 0.6)
					op.GeoM.Translate(fx, fy)
					op.ColorScale.Scale(float32(1-0.4*fall), float32(1-0.45*fall), float32(1-0.5*fall), 1)
					op.ColorScale.ScaleAlpha(float32(alpha))
					if fall < 1 {
						dst.DrawImage(s.Img, op)
						drawPuff(dst, fx, fy-4*r.S, 6*r.S, 0.3, 0.5)
					} else if e.DeadT < 1.4 {
						a := (e.DeadT - 0.9) / 0.5
						vector.FillCircle(dst, float32(fx), float32(fy), float32((8+20*a)*r.S), color.NRGBA{255, 160, 50, uint8(220 * (1 - a))}, true)
					}
					return
				}
				op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
				op.GeoM.Translate(-s.AX, -s.AY)
				op.GeoM.Scale(ternF(mir, -f, f), f*(1-0.35*t))
				op.GeoM.Rotate(side * t * 1.25)
				op.GeoM.Translate(sx, sy+t*3*r.S)
				fade := 1 - 0.3*t
				op.ColorScale.Scale(float32(fade), float32(fade*0.92), float32(fade*0.88), 1)
				op.ColorScale.ScaleAlpha(float32(alpha))
				dst.DrawImage(s.Img, op)
				if d := e.DeadT - 0.4; d > 0 && d < 0.7 && !e.IsShip() && r.S >= 0.5 {
					a := d / 0.7
					drawPuff(dst, sx+side*10*r.S, sy-2*r.S, (5+9*a)*r.S, 0.75, 0.35*(1-a))
				}
			}
			return
		}
		z := 0.0
		if e.Flies() {
			z = airAltitude(e, r.clock)
		} else if e.IsShip() {
			z = math.Sin(r.clock*2+float64(e.ID))*0.02 - 0.03
		} else if sfHovers(e) {
			z = 0.06 + math.Sin(r.clock*1.8+float64(e.ID))*0.025
		} else if e.Anim == 1 && e.Moving {
			switch e.U.Cat {
			case "infantry", "archer", "villager", "monk", "gunner":
				z = 0.018 * math.Abs(math.Sin(e.AnimT*10))
			case "cavalry", "camel", "horsearcher", "elephant":

				if r.S >= 0.6 && !it.dark {
					for k := 0; k < 2; k++ {
						a := math.Mod(e.AnimT*1.6+float64(k)*0.5, 1)
						bx := e.X - math.Cos(e.Dir)*(0.25+a*0.4)
						by := e.Y - math.Sin(e.Dir)*(0.25+a*0.4)
						px, py := r.ToScreen(bx, by, 0.04+a*0.08)
						drawPuff(dst, px, py, (3+6*a)*r.S, 0.78, 0.22*(1-a))
					}
				}
			}
		}
		if g.ab.hidden {
			alpha *= g.abAlpha(e)
		}
		if e.Ab != nil && len(burScars) > 0 {
			r.burScarDraw(dst, g, e)
		}
		if e.Ab != nil && (e.Ab.Bur != burUp || e.Ab.Illu) && r.g9DrawUnit(dst, g, e, s, z, zb, alpha, mir, it.dark) {
			return
		}
		r.drawSpriteM(dst, s, e.X, e.Y, z, zb, alpha, RGB{}, false, mir)
		if !it.dark && (e.Flies() || sfHovers(e)) {
			r.drawEngineGlow(dst, e, z)
		}
	case EBuilding:
		s, zb := r.stick(e.ID, r.bldSprite(g, e, zb), zb)
		if s == nil {
			return
		}
		tint := RGB{}
		if e.Built && e.St != nil && e.St.HP > 0 && !isFieldK(e.BK) {

			if dmg := 1 - e.HP/e.St.HP; dmg > 0.2 {
				k := 1 - 0.38*clamp01((dmg-0.2)/0.8)
				tint = RGB{k, k * 0.96, k * 0.92}
			}
		}
		r.drawSprite(dst, s, e.X, e.Y, 0, zb, 1, tint, it.dark)

		if !isFieldK(e.BK) && e.Built {
			r.drawFire(dst, e)
			if !it.dark {
				r.drawSparks(dst, g, e)
			}
		}
	case ENature:
		if e.NK == NCarcass && e.Amount <= 0 {
			return
		}
		if e.NK == NFish {
			r.drawV17Fish(dst, e, zb, it.dark)
			return
		}
		s, zb := r.stick(e.ID, r.natSprite(e, zb), zb)
		z := 0.0
		r.drawSprite(dst, s, e.X, e.Y, z, zb, 1, RGB{}, it.dark)
		if e == g.Hill && g.HillOwner >= 0 {
			sx, sy := r.ToScreen(e.X, e.Y, 2.6)
			c := g.P[g.HillOwner].Color
			vector.FillRect(dst, float32(sx), float32(sy), float32(10*r.S), float32(6*r.S), rgba(c, 255), false)
		}
	}
}

func rgba(c RGB, a uint8) color.NRGBA {
	return color.NRGBA{uint8(clamp01(c.R) * 255), uint8(clamp01(c.G) * 255), uint8(clamp01(c.B) * 255), a}
}

func (r *Renderer) drawFootprint(dst *ebiten.Image, x, y float64, size int, c color.Color, fill bool) {
	r.drawFootprintR(dst, x, y, size, size, c, fill)
}

func (r *Renderer) drawFootprintR(dst *ebiten.Image, x, y float64, fw, fh int, c color.Color, fill bool) {
	qs, sh := float64(fw), float64(fh)
	pts := [4][2]float64{}
	for i, p := range [][2]float64{{x, y}, {x + qs, y}, {x + qs, y + sh}, {x, y + sh}} {
		pts[i][0], pts[i][1] = r.ToScreen(p[0], p[1], 0)
	}
	var path vector.Path
	path.MoveTo(float32(pts[0][0]), float32(pts[0][1]))
	for _, p := range pts[1:] {
		path.LineTo(float32(p[0]), float32(p[1]))
	}
	path.Close()
	if fill {
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(c)
		vector.FillPath(dst, &path, nil, op)
	} else {
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(c)
		vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: float32(1.5 * r.S)}, op)
	}
}

func (r *Renderer) drawWorldCircle(dst *ebiten.Image, cx, cy, rad float64, c color.Color, width float64) {
	var path vector.Path
	n := 48
	if rad > 10 {
		n = 128
	}
	for i := 0; i <= n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		sx, sy := r.ToScreen(cx+math.Cos(a)*rad, cy+math.Sin(a)*rad, 0)
		if i == 0 {
			path.MoveTo(float32(sx), float32(sy))
		} else {
			path.LineTo(float32(sx), float32(sy))
		}
	}
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: float32(width * r.S)}, op)
}

func (r *Renderer) drawSelection(dst *ebiten.Image, g *Game, e *Ent) {
	c := color.NRGBA{255, 255, 255, 230}
	if e.Owner >= 0 && e.Owner != g.Human {
		if g.Allied(e.Owner, g.Human) {
			c = color.NRGBA{120, 220, 255, 230}
		} else {
			c = color.NRGBA{255, 90, 80, 230}
		}
	}
	switch e.T {
	case EUnit:
		rad := 0.32
		if e.U.Cat == "cavalry" || e.U.Cat == "camel" || e.U.Cat == "horsearcher" {
			rad = 0.5
		}
		if e.U.Cat == "elephant" || e.U.Cat == "siege" {
			rad = 0.85
			switch e.U.Int {
			case "h_stone_engine", "h_heavy_stone_engine", "h_siege_stone_engine":
				rad = 0.65
			case "HWACHA", "HHWACHA":
				rad = 0.5
			}
		}
		if e.IsShip() {
			rad = 1.12
		}
		r.drawWorldCircle(dst, e.X, e.Y, rad, c, 1.2)
	case EBuilding:
		r.drawFootprintR(dst, e.X, e.Y, e.fw(), e.fh(), c, false)
	case ENature:
		r.drawWorldCircle(dst, e.X, e.Y, 0.5, color.NRGBA{230, 230, 160, 200}, 1.2)
	}
}

func (r *Renderer) drawHPBar(dst *ebiten.Image, g *Game, e *Ent) {
	h := 0.9
	w := 26.0
	switch e.T {
	case EBuilding:
		h = 0.4 + float64(e.Size)*0.75
		w = 18 + float64(e.Size)*12
		if isGateK(e.BK) {
			h, w = 1.6, 40
		} else if isWallK(e.BK) {
			h = 1.0
		}
	default:
		if e.U.Cat == "elephant" || e.U.Cat == "siege" {
			h, w = 2.2, 44
		}
		if e.IsShip() {
			h, w = 2.4, 50
		}
		if e.U.SFH > 1.2 {
			h, w = math.Max(h, 0.3+e.U.SFH*sfH*0.95), math.Max(w, 20+math.Min(e.U.SFH, 12)*10)
			if top := sfUnitTop(e.U, g.P[e.Owner].Civ); top > 0 {
				h = math.Max(0.9, top+0.35)
			}
		}
		if e.Flies() {
			h += airAltitude(e, r.clock)
		}
	}
	x, y := e.CX(), e.CY()
	sx, sy := r.ToScreen(x, y, h)
	w *= r.S
	bh := 4 * r.S
	frac := clamp01(e.HP / e.St.HP)
	vector.FillRect(dst, float32(sx-w/2-1), float32(sy-1), float32(w+2), float32(bh+2), color.NRGBA{0, 0, 0, 180}, false)
	c := g.P[e.Owner].Color
	if e.Owner == g.Human {
		c = hexc(0x30d040)
	}
	vector.FillRect(dst, float32(sx-w/2), float32(sy), float32(w*frac), float32(bh), rgba(c, 255), false)
	r.drawShieldBar(dst, g, e, sx, sy, w, bh)
	if e.T == EBuilding && !e.Built {
		vector.FillRect(dst, float32(sx-w/2), float32(sy+bh+1), float32(w*e.Progress), float32(2*r.S), color.NRGBA{240, 220, 120, 255}, false)
	}

	if e.T == EUnit && e.PackDir != 0 {
		gy := sy + bh + 2*r.S
		vector.FillRect(dst, float32(sx-w/2-1), float32(gy-1), float32(w+2), float32(3*r.S+2), color.NRGBA{0, 0, 0, 180}, false)
		vector.FillRect(dst, float32(sx-w/2), float32(gy), float32(w*clamp01(e.PackT/trebPackTime)), float32(3*r.S), color.NRGBA{240, 200, 80, 255}, false)
	}
}

func (r *Renderer) drawProjectile(dst *ebiten.Image, p *Projectile) {
	if p.Delay > 0 {
		return
	}
	sx, sy := r.ToScreen(p.X, p.Y, p.Z)
	if p.Kind >= 6 {
		r.drawSFProjectile(dst, p, sx, sy)
		return
	}
	switch p.Kind {
	case 5:

		f := math.Max(0, p.T/p.Dur-0.08)
		bx := p.SX + (p.TX-p.SX)*f
		by := p.SY + (p.TY-p.SY)*f
		bz := p.Z0*(1-f) + p.TZ*f + 4*p.Arc*f*(1-f)
		ex, ey := r.ToScreen(bx, by, bz)
		vector.StrokeLine(dst, float32(ex), float32(ey), float32(sx), float32(sy), float32(2*r.S), color.NRGBA{170, 165, 155, 140}, true)
		vector.StrokeLine(dst, float32(sx+(ex-sx)*0.3), float32(sy+(ey-sy)*0.3), float32(sx), float32(sy), float32(1.6*r.S), color.NRGBA{255, 150, 40, 230}, true)
		vector.FillCircle(dst, float32(sx), float32(sy), float32(1.8*r.S), color.NRGBA{255, 230, 140, 255}, true)
	case 1:
		vector.FillCircle(dst, float32(sx), float32(sy), float32(3*r.S), color.NRGBA{90, 80, 70, 255}, true)
	case 2:
		vector.FillCircle(dst, float32(sx), float32(sy), float32(1.6*r.S), color.NRGBA{255, 230, 150, 255}, true)
	default:
		f := math.Min(1, p.T/p.Dur+0.02)
		nx := p.SX + (p.TX-p.SX)*f
		ny := p.SY + (p.TY-p.SY)*f
		nz := p.Z0*(1-f) + p.TZ*f + 4*p.Arc*f*(1-f)
		ex, ey := r.ToScreen(nx, ny, nz)
		dx, dy := ex-sx, ey-sy
		l := math.Hypot(dx, dy)
		if l < 0.01 {
			return
		}
		L := 9 * r.S
		if p.Kind == 3 {
			L = 12 * r.S
		}
		vector.StrokeLine(dst, float32(sx-dx/l*L), float32(sy-dy/l*L), float32(sx), float32(sy), float32(1.2*r.S), color.NRGBA{60, 40, 25, 255}, true)
	}
}

func (r *Renderer) drawBurn(dst *ebiten.Image, e *Ent) {
	h, spread, n := 0.15, 0.12, 2
	if e.T == EBuilding {
		h, spread, n = 0.3+float64(e.Size)*0.3, float64(e.Size)*0.3, 3
	}
	for i := 0; i < n; i++ {
		ph := r.clock + float64(e.ID%13) + float64(i)*1.7
		ox := math.Sin(float64(i)*2.3+float64(e.ID)) * spread
		oy := math.Cos(float64(i)*1.7+float64(e.ID)) * spread
		sx, sy := r.ToScreen(e.CX()+ox, e.CY()+oy, h)
		drawFlame(dst, sx, sy, 16*r.S, ph, 0.9)
	}
}

func (r *Renderer) drawFX(dst *ebiten.Image, f *FX, ui *UI) {
	t := f.T / f.Dur
	switch f.Kind {
	case 0:
		for i := 0; i < 6; i++ {
			a := float64(i) * 1.1
			sx, sy := r.ToScreen(f.X+math.Cos(a)*0.6*t, f.Y+math.Sin(a)*0.6*t, t*1.5)
			vector.FillCircle(dst, float32(sx), float32(sy), float32((8+12*t)*r.S), color.NRGBA{70, 65, 60, uint8(160 * (1 - t))}, true)
		}
	case 1, 4, 5:
		r.drawExplosion(dst, f)
	case 2:
		if ui != nil {
			sx, sy := r.ToScreen(f.X, f.Y, f.Z+t)
			ui.text(dst, f.Text, sx, sy, 13, rgba(f.Col, uint8(255*(1-t))), alignCenter)
		}
	case 3:
		sx, sy := r.ToScreen(f.X, f.Y, 0.05)
		vector.FillCircle(dst, float32(sx), float32(sy), float32((4+8*t)*r.S), color.NRGBA{180, 160, 120, uint8(120 * (1 - t))}, true)
	case g8LashFX:
		r.g8DrawLash(dst, f)
	case hwacFighterFX:
		r.hwacDrawFighters(dst, f)
	}
}

var terrainMini = [NumTerrain]RGB{
	TGrass: hexc(0x5a7a2e), TGrass2: hexc(0x667a34), TDirt: hexc(0x9a8058), TSand: hexc(0xd2bc84),
	TForest: hexc(0x2e4a1e), TShallow: hexc(0x5a9a96), TWater: hexc(0x2a5288), TSnow: hexc(0xe0e8ee),
}

type miniMark struct {
	u, v, sz float64
	c        RGB
}

func miniColor(c RGB) RGB {
	if c.R*0.3+c.G*0.59+c.B*0.11 < 0.45 {
		return c.Mix(RGB{1, 1, 1}, 0.35)
	}
	return c
}

func (r *Renderer) updateMinimap(g *Game) {
	if r.clock-r.miniT < 0.25 {
		return
	}
	r.miniT = r.clock
	hp := g.P[g.Human]
	n := g.Map.W
	for i, t := range g.Map.T {
		c := g.g8MiniBiomat(i, seaIceMini(g, i, t))
		if !hp.NoFog && hp.Explored != nil {
			if !hp.Explored[i] {
				c = RGB{}
			} else if !hp.Visible[i] {
				c = c.Scale(0.6)
			}
		}
		r.miniPix[i*4] = uint8(clamp01(c.R) * 255)
		r.miniPix[i*4+1] = uint8(clamp01(c.G) * 255)
		r.miniPix[i*4+2] = uint8(clamp01(c.B) * 255)
		r.miniPix[i*4+3] = 255
	}
	set := func(x, y int, c RGB) {
		if x >= 0 && y >= 0 && x < n && y < n {
			i := (y*n + x) * 4
			r.miniPix[i] = uint8(clamp01(c.R) * 255)
			r.miniPix[i+1] = uint8(clamp01(c.G) * 255)
			r.miniPix[i+2] = uint8(clamp01(c.B) * 255)
		}
	}
	r.miniMark = r.miniMark[:0]
	r.miniExtra(g, hp, set)
	for _, e := range g.Kuli {
		if e.Dead {
			continue
		}
		x, y := int(e.CX()), int(e.CY())
		if !g.Map.In(x, y) {
			continue
		}
		i := g.Map.I(x, y)
		switch e.T {
		case ENature:
			if !hp.NoFog && (hp.Explored == nil || !hp.Explored[i]) {
				continue
			}
			switch e.NK {
			case NGold:
				set(x, y, hexc(0xf0d040))
			case NStone:
				set(x, y, hexc(0xb0b0b0))
			case NBerry, NSheep, NDeer, NBoar:
				set(x, y, hexc(0xc06060))
			case NRelic:
				set(x, y, hexc(0xffffff))
				miniRelics = append(miniRelics, fpt{e.X, e.Y})
			case NMonument:
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						set(x+dx, y+dy, hexc(0xffffff))
					}
				}
			}
		case EUnit:
			if e.In != 0 || e.Owner < 0 || !g.Allied(e.Owner, g.Human) && !g.VisibleTo(hp, e) {
				continue
			}
			r.miniMark = append(r.miniMark, miniMark{e.X, e.Y, 0, miniColor(g.P[e.Owner].Color)})
		case EBuilding:
			if e.Owner < 0 || !hp.NoFog && (hp.Explored == nil || !hp.Explored[i]) {
				continue
			}
			sz := float64(e.fw()+e.fh()) / 2
			r.miniMark = append(r.miniMark, miniMark{e.CX(), e.CY(), sz, miniColor(g.P[e.Owner].Color)})
		}
	}
	r.miniMark = append(r.miniMark, g.v20BDACRadarMarks(hp)...)
	r.miniImg.WritePixels(r.miniPix)
}

func (r *Renderer) DrawMinimap(dst *ebiten.Image, g *Game, x, y, w, h float64) {
	r.updateMinimap(g)
	n := float64(g.Map.W)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}

	op.GeoM.SetElement(0, 0, w/2/n)
	op.GeoM.SetElement(0, 1, -w/2/n)
	op.GeoM.SetElement(1, 0, h/2/n)
	op.GeoM.SetElement(1, 1, h/2/n)
	op.GeoM.SetElement(0, 2, x+w/2)
	op.GeoM.SetElement(1, 2, y)
	dst.DrawImage(r.miniImg, op)

	us := math.Max(2.6, w/n*1.1)
	for pass := 0; pass < 2; pass++ {
		for _, mk := range r.miniMark {
			if (mk.sz == 0) != (pass == 1) {
				continue
			}
			px, py := x+w/2+(mk.u-mk.v)/n*w/2, y+(mk.u+mk.v)/n*h/2
			s := us
			if mk.sz > 0 {
				s = math.Max(3.6, mk.sz*w/n*0.75)
			}
			vector.FillRect(dst, float32(px-s/2-0.8), float32(py-s/2-0.8), float32(s+1.6), float32(s+1.6), color.NRGBA{10, 8, 6, 220}, false)
			vector.FillRect(dst, float32(px-s/2), float32(py-s/2), float32(s), float32(s), rgba(mk.c, 255), false)
		}
	}
	r.drawMiniRelics(dst, x, y, w, h, n)

	var path vector.Path
	for i, c := range [][2]float64{{float64(r.OX), float64(r.OY)}, {float64(r.OX + r.W), float64(r.OY)}, {float64(r.OX + r.W), float64(r.OY + r.H)}, {float64(r.OX), float64(r.OY + r.H)}} {
		u, v := r.ToWorld(c[0], c[1])
		px, py := x+w/2+(u-v)/n*w/2, y+(u+v)/n*h/2
		if i == 0 {
			path.MoveTo(float32(px), float32(py))
		} else {
			path.LineTo(float32(px), float32(py))
		}
	}
	path.Close()
	sop := &vector.DrawPathOptions{AntiAlias: true}
	vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: 1.2}, sop)
}

func MinimapToWorld(px, py, x, y, w, h, n float64) (float64, float64, bool) {
	a := (px - x - w/2) / (w / 2) * n
	b := (py - y) / (h / 2) * n
	u, v := (a+b)/2, (b-a)/2
	return u, v, u >= 0 && v >= 0 && u <= n && v <= n
}

func (r *Renderer) drawDoodads(dst *ebiten.Image, g *Game, zb int, hp *Player) {
	if r.S < 0.5 {
		return
	}
	pidx := int16(sfPlanetIdx())
	var xs, ys []float64
	for _, c := range [][2]float64{{float64(r.OX), float64(r.OY)}, {float64(r.OX + r.W), float64(r.OY)}, {float64(r.OX), float64(r.OY + r.H)}, {float64(r.OX + r.W), float64(r.OY + r.H)}} {
		x, y := r.ToWorld(c[0], c[1])
		xs = append(xs, x)
		ys = append(ys, y)
	}
	x0, x1 := int(math.Min(math.Min(xs[0], xs[1]), math.Min(xs[2], xs[3])))-1, int(math.Max(math.Max(xs[0], xs[1]), math.Max(xs[2], xs[3])))+1
	y0, y1 := int(math.Min(math.Min(ys[0], ys[1]), math.Min(ys[2], ys[3])))-1, int(math.Max(math.Max(ys[0], ys[1]), math.Max(ys[2], ys[3])))+1
	m := g.Map
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if !m.In(x, y) {
				continue
			}
			i := m.I(x, y)
			if m.Occ[i] != 0 {
				continue
			}
			vis := true
			if !hp.NoFog && hp.Explored != nil {
				if !hp.Explored[i] {
					continue
				}
				vis = hp.Visible[i]
			}
			var kind, v int
			if curPlanet != nil {
				kind, v = sfDoodadAt(m.T[i], x, y)
			} else {
				kind, v = doodadAt(m.T[i], x, y)
			}
			if kind < 0 {
				continue
			}
			sx, sy := r.ToScreen(float64(x)+0.5, float64(y)+0.5, 0)
			if sx < float64(r.OX)-40*r.S || sx > float64(r.OX+r.W)+40*r.S || sy < float64(r.OY)-40*r.S || sy > float64(r.OY+r.H)+40*r.S {
				continue
			}
			k := sprKey{k: 4, id: int32(kind), fr: int8(v), zb: int8(zb), civ: pidx}
			kk, vv := kind, v
			s := r.sprite(k, func() *Mesh {
				if curPlanet != nil {
					return sfDoodadMesh(kk, vv)
				}
				return doodadMesh(kk, vv)
			}, kind == dRock || kind == dPebbles || kind >= numDoodads)
			h := uint32(x*2654435761) ^ uint32(y*40503)
			ox := float64(h%100)/100*0.6 - 0.3
			oy := float64((h/100)%100)/100*0.6 - 0.3
			r.drawSprite(dst, s, float64(x)+0.5+ox, float64(y)+0.5+oy, 0, zb, 1, RGB{}, !vis)
		}
	}
}

var paveK = map[BKind]bool{BTownCenter: true, BMarket: true, BCastle: true, BMonastery: true, BUniversity: true, BWonder: true, BKrepost: true}

func (r *Renderer) updateWear(g *Game) {
	sig := 0
	for _, e := range g.Kuli {
		if e.T == EBuilding && !e.Dead && !isFieldK(e.BK) && wallFam(e.BK) == 0 {
			sig = sig*31 + e.ID*7 + e.Size
			if e.Owner >= 0 && g.P[e.Owner].Age >= 2 {
				sig += 3
			}
		}
	}
	if sig == r.wearSig && r.wearBuf != nil {
		return
	}
	r.wearSig = sig
	n := g.Map.W
	if len(r.wearBuf) != n*n*2 {
		r.wearBuf = make([]float64, n*n*2)
	}
	for i := range r.wearBuf {
		r.wearBuf[i] = 0
	}
	stamp := func(cx, cy, rad float64, ch int, v float64) {
		for y := int(cy - rad - 1); y <= int(cy+rad+1); y++ {
			for x := int(cx - rad - 1); x <= int(cx+rad+1); x++ {
				if x < 0 || y < 0 || x >= n || y >= n {
					continue
				}
				d := math.Max(math.Abs(float64(x)+0.5-cx), math.Abs(float64(y)+0.5-cy))
				if d > rad+1 {
					continue
				}
				w := v * (1 - math.Max(0, d-rad))
				if i := (y*n+x)*2 + ch; w > r.wearBuf[i] {
					r.wearBuf[i] = w
				}
			}
		}
	}
	for _, e := range g.Kuli {
		if e.T != EBuilding || e.Dead || isFieldK(e.BK) || wallFam(e.BK) != 0 {
			continue
		}
		half := float64(e.Size) / 2
		stamp(e.CX(), e.CY(), half+0.7, 0, 1)
		if paveK[e.BK] && e.Owner >= 0 && g.P[e.Owner].Age >= 2 {
			stamp(e.CX(), e.CY(), half+1.3, 1, 1)
		}
	}
	for i := 0; i < n*n; i++ {
		d := int(math.Round(clamp01(r.wearBuf[i*2]) * 15))
		p := int(math.Round(clamp01(r.wearBuf[i*2+1]) * 15))
		r.mapPix[i*4+2] = byte(d*16 + p)
	}
}

func (r *Renderer) drawOccluded(dst *ebiten.Image, g *Game, items []drawItem, sp []spireDraw, zb int) {
	type box struct {
		x0, x1, top, yl, yr, yb, cx float64
		idx                         int
		depth                       float64
	}
	var bs []box
	for i, it := range items {
		e := it.e
		if e.T != EBuilding || isFieldK(e.BK) || wallFam(e.BK) != 0 || e.Dead {
			continue
		}
		l, ok := r.last[e.ID]
		if !ok || l.s == nil {
			continue
		}
		fw, fh := float64(e.fw()), float64(e.fh())
		lx, ly := r.ToScreen(e.X, e.Y+fh, 0)
		rx, ry := r.ToScreen(e.X+fw, e.Y, 0)
		_, by := r.ToScreen(e.X+fw, e.Y+fh, 0)
		sx, sy := r.ToScreen(e.X, e.Y, 0)
		f := r.S / zoomBuckets[l.zb]
		top := sy - l.s.AY*f + 4*r.S
		bs = append(bs, box{lx, rx, top, ly, ry, by, (lx + rx) / 2, i, it.depth})
		_ = sx
	}

	for j, d := range sp {
		s := r.spireSprite(d, zb)
		if s == nil {
			continue
		}
		x, y, fp := float64(d.s.x), float64(d.s.y), float64(d.s.fp)
		lx, ly := r.ToScreen(x, y+fp, 0)
		rx, ry := r.ToScreen(x+fp, y, 0)
		_, by := r.ToScreen(x+fp, y+fp, 0)
		_, cy := r.ToScreen(x+fp/2, y+fp/2, 0)
		top := cy - s.AY*r.S/zoomBuckets[spireZB(d, zb)] + 4*r.S
		bs = append(bs, box{lx, rx, top, ly, ry, by, (lx + rx) / 2, -1 - j, d.s.depth})
	}
	if len(bs) == 0 {
		return
	}
	started := false
	maskDone := map[int]bool{}
	for i, it := range items {
		e := it.e
		if e.T != EUnit || e.Dead || e.In != 0 || it.dark || e.IsShip() {
			continue
		}
		px, py := r.ToScreen(e.X, e.Y, 0.25)
		hidden := false
		for _, b := range bs {
			if b.idx >= 0 && b.idx <= i || b.idx < 0 && b.depth <= it.depth || px < b.x0 || px > b.x1 || py < b.top || py > b.yb {
				continue
			}

			var edgeY float64
			if px < b.cx {
				edgeY = b.yl + (b.yb-b.yl)*(px-b.x0)/math.Max(1, b.cx-b.x0)
			} else {
				edgeY = b.yr + (b.yb-b.yr)*(b.x1-px)/math.Max(1, b.x1-b.cx)
			}
			if py < edgeY-2*r.S {
				hidden = true
				break
			}
		}
		if !hidden {
			continue
		}
		l, ok := r.last[e.ID]
		if !ok || l.s == nil {
			continue
		}
		if !started {

			b := dst.Bounds()
			if r.silL == nil || r.silL.Bounds().Dx() < b.Max.X || r.silL.Bounds().Dy() < b.Max.Y {
				if r.silL != nil {
					r.silL.Deallocate()
					r.silM.Deallocate()
				}
				r.silL = ebiten.NewImage(b.Max.X, b.Max.Y)
				r.silM = ebiten.NewImage(b.Max.X, b.Max.Y)
			}
			r.silL.Clear()
			r.silM.Clear()
			started = true
		}
		c := g.P[e.Owner].Color
		sx, sy := r.ToScreen(e.X, e.Y, 0)
		f := r.S / zoomBuckets[l.zb]
		var cm colorm.ColorM
		cm.Scale(0, 0, 0, 0.55)
		cm.Translate(c.R, c.G, c.B, 0)
		op := &colorm.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Translate(-l.s.AX, -l.s.AY)
		op.GeoM.Scale(ternF(l.mir, -f, f), f)
		op.GeoM.Translate(sx, sy)
		colorm.DrawImage(r.silL, l.s.Img, cm, op)

		for _, b := range bs {
			if b.idx >= 0 && b.idx <= i || b.idx < 0 && b.depth <= it.depth || maskDone[b.idx] || px < b.x0-40*r.S || px > b.x1+40*r.S {
				continue
			}
			maskDone[b.idx] = true
			if b.idx < 0 {
				d := sp[-1-b.idx]
				if s := r.spireSprite(d, zb); s != nil {
					c := float64(d.s.fp) / 2
					bx, by := r.ToScreen(float64(d.s.x)+c, float64(d.s.y)+c, 0)
					bf := r.S / zoomBuckets[spireZB(d, zb)]
					bop := &ebiten.DrawImageOptions{}
					bop.GeoM.Translate(-s.AX, -s.AY)
					bop.GeoM.Scale(bf, bf)
					bop.GeoM.Translate(bx, by)
					r.silM.DrawImage(s.Img, bop)
				}
				continue
			}
			be := items[b.idx].e
			if bl, ok := r.last[be.ID]; ok && bl.s != nil {
				bx, by := r.ToScreen(be.X, be.Y, 0)
				bf := r.S / zoomBuckets[bl.zb]
				bop := &ebiten.DrawImageOptions{}
				bop.GeoM.Translate(-bl.s.AX, -bl.s.AY)
				bop.GeoM.Scale(bf, bf)
				bop.GeoM.Translate(bx, by)
				r.silM.DrawImage(bl.s.Img, bop)
			}
		}
	}
	if !started {
		return
	}
	if maskShader == nil {
		sh, err := ebiten.NewShader([]byte(maskShaderSrc))
		if err != nil {
			return
		}
		maskShader = sh
	}
	b := dst.Bounds()
	x0, y0, x1, y1 := float32(b.Min.X), float32(b.Min.Y), float32(b.Max.X), float32(b.Max.Y)
	vs := []ebiten.Vertex{
		{DstX: x0, DstY: y0, SrcX: x0, SrcY: y0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: x1, DstY: y0, SrcX: x1, SrcY: y0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: x0, DstY: y1, SrcX: x0, SrcY: y1, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: x1, DstY: y1, SrcX: x1, SrcY: y1, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
	}
	op := &ebiten.DrawTrianglesShaderOptions{}
	op.Images[0] = r.silL
	op.Images[1] = r.silM
	dst.DrawTrianglesShader(vs, []uint16{0, 1, 2, 1, 3, 2}, maskShader, op)
}

const maskShaderSrc = `//kage:unit pixels
package main

func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
	return imageSrc0At(srcPos) * imageSrc1At(srcPos).a
}
`

var maskShader *ebiten.Shader
