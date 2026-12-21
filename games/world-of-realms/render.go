package main

import (
	"image/color"
	"math"
	"sort"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// 지형은 GPU 셰이더로 화면 해상도에 맞춰 그린다(큰 모니터에서도 선명).
// 타일 사이 경계는 노이즈로 흐트러뜨려 부드럽게 섞고, 물은 시간에 따라 일렁인다.
const terrainShaderSrc = `//kage:unit pixels
package main

var Cam vec2
var Scale float
var Center vec2
var Time float
var Fog float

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

// 마을 바닥: 돌 포장(줄눈·빠진 돌)과 닳은 흙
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

// g 채널: 안개(상위 2비트: 0 미탐색, 1 탐색, 2 보임) + 물가에서의 거리(하위 6비트)
func fogAt(t vec2) float {
	c := imageSrc0At(t + vec2(0.5) + imageSrc0Origin())
	return floor(floor(c.g*255.0+0.5)/64.0) / 2.0
}

// 두 번째 그림판: R 빛(0.5 = 평지), G 바위 비탈, B 눈
func hgtAt(t vec2) vec3 {
	return imageSrc1At(t + vec2(0.5) + imageSrc0Origin()).rgb // 좌표는 0번 그림판 기준(에비텐이 1번 위치로 옮긴다)
}

func depthAt(t vec2) float {
	c := imageSrc0At(t + vec2(0.5) + imageSrc0Origin())
	return mod(floor(c.g*255.0+0.5), 64.0)
}

// 스프라이트와 같은 색 보정(mesh.go grade) + 밝고 따뜻한 바닥
func grade(c vec3) vec3 {
	c *= 1.07
	l := dot(c, vec3(0.299, 0.587, 0.114))
	c = mix(vec3(l), c, 1.16)
	c = (c-0.5)*1.06 + 0.52
	return clamp(c*vec3(1.04, 1.0, 0.93), 0.0, 1.0)
}

func isWater(id float) float {
	if id > 4.5 && id < 6.5 {
		return 1.0
	}
	return 0.0
}

func tcol(id float, p vec2, n1, n2, n3 float) vec3 {
	if id < -0.5 {
		return vec3(0.0)
	}
	if id < 0.5 {
		c := mix(vec3(0.32, 0.46, 0.15), vec3(0.47, 0.57, 0.21), n1)
		c = mix(c, vec3(0.38, 0.50, 0.17), smoothstep(0.55, 0.75, n2)*0.5)
		// 마른 풀 얼룩(누런 풀밭)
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

func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
	iso := (dstPos.xy-Center)/Scale + Cam
	a := iso.x / 32.0
	b := iso.y / 16.0
	p := vec2((a+b)*0.5, (b-a)*0.5)
	n1 := vnoise(p*0.8)*0.6 + vnoise(p*2.1)*0.4
	n2 := vnoise(p * 5.0)
	n3 := vnoise(p*21.0)*0.6 + vnoise(p*43.0)*0.4
	dsp := vec2(vnoise(p*1.6+vec2(7.1, 3.3)), vnoise(p*1.6+vec2(1.3, 9.7))) - 0.5
	q := p + dsp*0.8 - 0.5
	i0 := floor(q)
	f := smoothstep(0.08, 0.92, fract(q))
	id00 := tileID(i0)
	id10 := tileID(i0 + vec2(1, 0))
	id01 := tileID(i0 + vec2(0, 1))
	id11 := tileID(i0 + vec2(1, 1))
	w00 := (1.0 - f.x) * (1.0 - f.y)
	w10 := f.x * (1.0 - f.y)
	w01 := (1.0 - f.x) * f.y
	w11 := f.x * f.y
	c := tcol(id00, p, n1, n2, n3)*w00 + tcol(id10, p, n1, n2, n3)*w10 + tcol(id01, p, n1, n2, n3)*w01 + tcol(id11, p, n1, n2, n3)*w11
	ww := isWater(id00)*w00 + isWater(id10)*w10 + isWater(id01)*w01 + isWater(id11)*w11
	if ww > 0.01 {
		// 물: 물가에서 멀수록 깊은 파랑, 가까울수록 맑은 청록. 일렁이는 물결 무늬와 반짝임.
		dq := p - 0.5
		d0 := floor(dq)
		df := smoothstep(0.0, 1.0, fract(dq))
		dep := mix(mix(depthAt(d0), depthAt(d0+vec2(1, 0)), df.x), mix(depthAt(d0+vec2(0, 1)), depthAt(d0+vec2(1, 1)), df.x), df.y)
		dn := clamp((dep-1.0+(n1-0.5)*1.6)/6.0, 0.0, 1.0)
		wc := mix(vec3(0.30, 0.64, 0.66), vec3(0.17, 0.47, 0.70), smoothstep(0.0, 0.45, dn))
		wc = mix(wc, vec3(0.11, 0.31, 0.56), smoothstep(0.45, 1.0, dn))
		// 물결: 두 방향 노이즈가 겹친 밝은 줄(카우스틱 흉내)
		r1 := vnoise(p*1.9 + vec2(Time*0.16, Time*0.06))
		r2 := vnoise(p*2.5 - vec2(Time*0.1, -Time*0.13))
		rip := 1.0 - abs(r1-r2)*2.0
		rip = pow(clamp(rip, 0.0, 1.0), 8.0)
		wc += vec3(0.06, 0.08, 0.075) * rip * (1.0 - dn*0.6)
		// 반짝임
		gl := smoothstep(0.93, 0.99, vnoise(p*9.0+vec2(Time*0.6, Time*0.4))) * n3
		wc += vec3(0.25) * gl
		c = mix(c, wc, ww)
	}
	foam := smoothstep(0.15, 0.4, ww) * (1.0 - smoothstep(0.55, 0.85, ww))
	foam *= 0.55 + 0.45*sin(Time*1.8+n2*8.0)
	c = mix(c, vec3(0.82, 0.88, 0.84), foam*0.45)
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
	// 땅 높이(elevation.go): 비탈 빛·그늘, 가파른 비탈의 바위, 높은 곳의 눈. 칸마다 미리 구한 값을 부드럽게 섞는다.
	if land > 0.01 {
		hq := p - 0.5
		h0 := floor(hq)
		hf := fract(hq)
		hv := mix(mix(hgtAt(h0), hgtAt(h0+vec2(1, 0)), hf.x), mix(hgtAt(h0+vec2(0, 1)), hgtAt(h0+vec2(1, 1)), hf.x), hf.y)
		rk := smoothstep(0.25, 0.75, hv.g+(n2-0.5)*0.5)
		rock := mix(vec3(0.50, 0.47, 0.42), vec3(0.62, 0.58, 0.52), n1) * (0.8 + 0.35*n3)
		rock *= 0.85 + 0.3*smoothstep(0.45, 0.6, vnoise(vec2(p.x*0.9+p.y*0.3, p.y*3.5)))
		c = mix(c, rock, rk*land)
		sn := smoothstep(0.3, 0.7, hv.b+(n2-0.5)*0.35)
		c = mix(c, vec3(0.90, 0.93, 0.97)*(0.92+0.1*n3), sn*land)
		c *= mix(1.0, hv.r*2.0, land)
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
	return vec4(c, 1.0)
}
`

type sprKey struct {
	nature realmSite // map, biome and local exposure for nature and ground props only
	period int16     // keep cached models from a different campaign year separate
	k      uint8     // 0 유닛, 1 건물, 2 자연, 3 아이콘
	id     int32
	civ    int16
	col    int8
	dir    int8
	anim   int8
	fr     int8
	age    int8
	zb     int8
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
	natureView *Map
	shader     *ebiten.Shader
	mapTex     *ebiten.Image
	hgtTex     *ebiten.Image // 땅 높이 그림자·바위·눈(elevation.go heightTex)
	mapPix     []byte
	hgtPix     []byte
	mapW       int
	sprites    map[sprKey]*Sprite
	last       map[int]lastSpr // 개체별 마지막으로 그린 그림(새 그림이 아직 없을 때 대신 써서 깜박임을 막는다)
	used       map[int]float64 // 줌 단계별 마지막 사용 시각
	budget     time.Time
	spent      time.Duration
	CamX       float64 // 화면 가운데의 등각 좌표(논리 px)
	CamY       float64
	S          float64 // 화면 px / 논리 px
	W, H       int     // 월드가 보이는 화면 영역
	OX, OY     int
	clock      float64
	terrGen    int
	wearSig    int           // 건물 배치가 바뀌었는지(닳은 흙·포장 다시 계산)
	silL       *ebiten.Image // 가린 유닛 실루엣 층
	silM       *ebiten.Image // 가리는 건물 층
	depth      []byte
	wearBuf    []float64
	miniImg    *ebiten.Image
	miniPix    []byte
	miniT      float64
	miniMark   []miniMark // 미니맵 위 유닛·건물 표시(지형 그림 위에 따로 그린다)
	whiteImg   *ebiten.Image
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
	// A sprite retained to bridge zoom levels must not cross into a new map.
	r.natureView = realmMapView(g)
	r.last = nil
	for key, sprite := range r.sprites {
		if key.nature.zone != 0 {
			if sprite != nil && sprite.Img != nil {
				sprite.Img.Deallocate()
			}
			delete(r.sprites, key)
		}
	}
	n := g.Map.W
	if r.mapTex == nil || r.mapW != n {
		if r.mapTex != nil {
			r.mapTex.Deallocate()
			r.hgtTex.Deallocate()
			r.miniImg.Deallocate()
		}
		r.mapTex = ebiten.NewImage(n, n)
		r.hgtTex = ebiten.NewImage(n, n)
		r.miniImg = ebiten.NewImage(n, n)
		r.mapW = n
		r.mapPix = make([]byte, n*n*4)
		r.hgtPix = make([]byte, n*n*4)
		r.miniPix = make([]byte, n*n*4)
	}
	r.updateTerrain(g)
	r.miniT = -10
}

func (r *Renderer) updateTerrain(g *Game) {
	for i, t := range g.Map.T {
		r.mapPix[i*4] = byte(t)
		r.mapPix[i*4+2] = 0
		r.mapPix[i*4+3] = 255
	}
	r.waterDepth(g)
	r.mapTex.WritePixels(r.mapPix)
	heightTex(g.Map, r.hgtPix)
	r.hgtTex.WritePixels(r.hgtPix)
}

// waterDepth: 물 칸마다 가장 가까운 땅까지의 거리(칸, 최대 63) — 맵마다 한 번
func (r *Renderer) waterDepth(g *Game) {
	n := g.Map.W
	if len(r.depth) != n*n {
		r.depth = make([]byte, n*n)
	}
	q := make([]int, 0, n*n)
	for i, t := range g.Map.T {
		if t == TWater || t == TShallow {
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

// ---- 좌표 ----

func (r *Renderer) ToScreen(wx, wy, wz float64) (float64, float64) {
	ix, iy := projIso(V3{wx, wy, wz})
	return (ix-r.CamX)*r.S + float64(r.OX) + float64(r.W)/2, (iy-r.CamY)*r.S + float64(r.OY) + float64(r.H)/2
}

func (r *Renderer) ToWorld(sx, sy float64) (float64, float64) {
	ix := (sx-float64(r.OX)-float64(r.W)/2)/r.S + r.CamX
	iy := (sy-float64(r.OY)-float64(r.H)/2)/r.S + r.CamY
	a, b := ix/isoHX, iy/isoHY
	return (a + b) / 2, (b - a) / 2
}

func (r *Renderer) CenterOn(wx, wy float64) {
	r.CamX, r.CamY = projIso(V3{wx, wy, 0})
}

// ClampCam: 화면 가운데가 지도 마름모를 감싸는 사각형 안에 있게 한다.
// (마름모 자체로 제한하면 위·옆 가장자리에서 스크롤이 대각선으로 미끄러진다)
func (r *Renderer) ClampCam(g *Game) {
	n := float64(g.Map.W)
	r.CamX = math.Max(-n*isoHX, math.Min(n*isoHX, r.CamX))
	r.CamY = math.Max(0, math.Min(2*n*isoHY, r.CamY))
}

// ---- 스프라이트 ----

func (r *Renderer) sprite(k sprKey, build func() *Mesh, shadow bool) *Sprite {
	if s, ok := r.sprites[k]; ok {
		return s
	}
	if time.Since(r.budget) > 0 && r.spent > 14*time.Millisecond {
		return nil
	}
	t0 := time.Now()
	m := build()
	if m == nil {
		return nil
	}
	s := RenderMesh(m, zoomBuckets[k.zb], shadow, 0.32)
	r.sprites[k] = s
	r.spent += time.Since(t0)
	return s
}

func (r *Renderer) drawSprite(dst *ebiten.Image, s *Sprite, wx, wy, wz float64, zb int, alpha float64, tint RGB, dark bool) {
	r.drawSpriteM(dst, s, wx, wy, wz, zb, alpha, tint, dark, false)
}

// drawSpriteM: mir이면 좌우로 뒤집어 그린다(유닛 16방향 중 7방향은 뒤집은 그림)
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

// 8방향(45도) 양자화
func dir8(a float64) int8 {
	d := int(math.Round(a/(math.Pi/4))) % 8
	if d < 0 {
		d += 8
	}
	return int8(d)
}

// dir16: 16방향(22.5도) 중 실제로 그리는 9방향(2~10)과 뒤집기 여부.
// 화면 세로축(월드 X=Y)에 대해 대칭인 방향은 그림을 좌우로 뒤집어 다시 쓴다.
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

// unitSprite: 유닛 그림(그림자는 그림에 굽지 않고 drawUnitShadows가 따로 그린다)과 뒤집기 여부
func (r *Renderer) unitSprite(g *Game, e *Ent, zb int) (*Sprite, bool) {
	if s, mir, ok := r.modUnitSpriteFor(e, zb); ok { // a user mod's sprite sheet (mods_gfx.go)
		return s, mir
	}
	p := g.P[e.Owner]
	anim := int8(e.Anim)
	fr := int8(0)
	if anim == 1 {
		// 걸음 박자는 실제 이동 속도에 비례(빠른 기병·특공대는 다리를 빨리 놀린다). 한 걸음 주기 약 0.67초
		fr = int8(int(e.AnimT*1.5*float64(walkFrames)*math.Max(0.5, math.Min(2.0, g.unitSpeed(e)/0.95))) % walkFrames)
	} else if anim == 2 {
		fr = int8(int(e.AnimT*5) % 4)
	}
	if e.U.Cat == "siege" && e.U.Int == "counterweight_engine_2" && e.Packed {
		anim = 3
	}
	d, mir := dir16(e.Dir)
	k := sprKey{k: 0, period: int16(p.Civ.heritageYear), id: int32(e.U.ID), civ: int16(p.Civ.Index), col: int8(p.ColorIdx), dir: d, anim: anim, fr: fr, zb: int8(zb)}
	variant := fieldVariantFor(g, e, p)
	variant = missionFreightVariant(g, e, variant)
	k.age = int8(variant) // 유닛 캐시에서만 사용. 연구·시대·진영에 따라 장비가 달라진다.
	s := r.sprite(k, func() *Mesh {
		return fieldUnitMesh(e.U, p.Civ, p.Color, float64(d)*math.Pi/8, int(anim), int(fr), variant)
	}, false)
	if s == nil {
		// 아직 못 그린 동작은 서 있는 모습으로 대신한다
		k.anim, k.fr = 0, 0
		if s2, ok := r.sprites[k]; ok {
			return s2, mir
		}
	}
	return s, mir
}

// stickU: 유닛용 stick(뒤집기 여부도 함께 기억한다)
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

// unitShear: 서 있는 유닛 그림을 땅에 눕혀 그림자로 만드는 변환(높이 1px → 오른쪽 0.82px, 위 0.04px).
// 해 방향(shadowDir)과 투영(isoHX/isoZ)에서 나온 값이라 건물 그림자와 같은 쪽으로 떨어진다.
var unitShear = func() ebiten.GeoM {
	var m ebiten.GeoM
	t := 1 / shadowDir.Z
	dx := (-shadowDir.X + shadowDir.Y) * t * isoHX / isoZ
	dy := (-shadowDir.X - shadowDir.Y) * t * isoHY / isoZ
	m.SetElement(0, 0, 1)
	m.SetElement(0, 1, -dx)
	m.SetElement(1, 0, 0)
	m.SetElement(1, 1, math.Max(-dy, 0.22)) // 실제로는 아주 얇은 띠라, 눈에 보이게 조금 두껍게
	return m
}()

// drawUnitShadows: 모든 유닛의 그림자를 유닛보다 먼저 땅에 깐다(그림자가 다른 유닛 위에 겹치지 않게)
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
		// 발밑의 부드러운 그늘(몸 아래 오른쪽으로 번진 타원)
		w := float64(s.W) * f
		if e.IsShip() {
			w *= 0.8
		}
		drawShadowBlob(dst, sx+w*0.16, sy+1*r.S, w*0.55, w*0.24, 0.5)
		// 몸 모양 그림자(오른쪽으로 비스듬히)
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Translate(-s.AX, -s.AY)
		op.GeoM.Scale(ternF(mir, -f, f), f)
		op.GeoM.Concat(unitShear)
		op.GeoM.Translate(sx, sy)
		op.ColorScale.Scale(0, 0, 0, 0.4)
		dst.DrawImage(s.Img, op)
	}
}

func (r *Renderer) bldSprite(g *Game, e *Ent, zb int) *Sprite {
	p := g.P[e.Owner]
	// 시대가 오르면 이미 지은 건물도 모두 새 시대 모습으로 바뀐다(주인의 지금 시대로 그린다)
	age := p.Age
	v := bldVariant(g, e)
	role := buildingArtRole(e)
	k := sprKey{k: 1, period: int16(p.Civ.heritageYear), dir: role, id: int32(e.BK) | int32(v)<<8, civ: int16(p.Civ.Index), col: int8(p.ColorIdx), age: int8(age), zb: int8(zb)}
	if e.BK == BDock && civVariant(p.Civ, BDock) == bHarbor {
		k.id |= 1 << 24 // 같은 시대에 제해권을 연구해도 선착장 스프라이트를 다시 만든다.
	}
	bk := e.BK
	if !e.Built && !isFieldK(bk) {
		// 건설 현장: 진행 단계마다 다른 모형(아래부터 쌓이고 비계를 두른다)
		stage := constructStage(e.Progress)
		k.anim = int8(stage + 1)
		fw, fh := e.fw(), e.fh()
		return r.sprite(k, func() *Mesh {
			return constructionMesh(roleBuildingMesh(bk, p.Civ, p.Color, age, v, role), bk, styleOf(p.Civ), fw, fh, stage)
		}, true)
	}
	return r.sprite(k, func() *Mesh { return roleBuildingMesh(bk, p.Civ, p.Color, age, v, role) }, true)
}

// bldVariant: 성벽 이음새·성문 방향과 열림 등 모양 변형
func bldVariant(g *Game, e *Ent) int {
	p := g.P[e.Owner]
	switch {
	case e.BK == BHouse:
		return heritageHouseVariant(g, e, p.Civ)
	case e.BK == BPasture:
		return pastureAnimals(e)
	case isWallK(e.BK):
		v := g.wallMask(e)
		if e.BK == BWall && (p.Techs[194] || ancT(p, 14)) {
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
		if e.BK == BGate && (p.Techs[194] || ancT(p, 14)) {
			v |= vGateFort
		}
		return v
	case e.BK == BFishTrap:
		if !e.Built || e.FoodLeft <= 0 {
			return 1 // 고갈·수리 중
		}
		return 0
	}
	return defaultVariant(e.BK)
}

func (r *Renderer) natSprite(g *Game, e *Ent, zb int) *Sprite {
	key := realmNatureKey(r.realmTerrain(g), e, zb, r.clock)
	return r.sprite(key, func() *Mesh {
		return realmNatureMesh(key)
	}, e.NK != NFish)
}

// ---- 그리기 ----

type drawItem struct {
	e     *Ent
	depth float64
	dark  bool
}

func (r *Renderer) Draw(dst *ebiten.Image, g *Game, ui *UI) {
	r.budget = time.Now()
	r.spent = 0
	r.clock += 1.0 / 60
	zb := bucketOf(r.S)
	r.used[zb] = r.clock
	r.purge()
	if g.dirty {
		for i, t := range g.Map.T {
			r.mapPix[i*4] = byte(t)
		}
		r.updateWear(g)
	}
	r.updateFog(g)
	view := dst.SubImage(imageRect(r.OX, r.OY, r.W, r.H)).(*ebiten.Image)
	// 지형
	var vs [4]ebiten.Vertex
	n := float32(g.Map.W)
	corners := [4][2]float32{{float32(r.OX), float32(r.OY)}, {float32(r.OX + r.W), float32(r.OY)}, {float32(r.OX), float32(r.OY + r.H)}, {float32(r.OX + r.W), float32(r.OY + r.H)}}
	srcs := [4][2]float32{{0, 0}, {n, 0}, {0, n}, {n, n}}
	for i := range vs {
		vs[i] = ebiten.Vertex{DstX: corners[i][0], DstY: corners[i][1], SrcX: srcs[i][0], SrcY: srcs[i][1], ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1}
	}
	op := &ebiten.DrawTrianglesShaderOptions{}
	op.Images[0] = r.mapTex
	op.Images[1] = r.hgtTex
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
	}
	view.DrawTrianglesShader(vs[:], []uint16{0, 1, 2, 1, 3, 2}, r.shader, op)

	hp := g.P[g.Human]
	// 화면에 보이는 개체
	wx0, wy0 := r.ToWorld(float64(r.OX), float64(r.OY))
	wx1, wy1 := r.ToWorld(float64(r.OX+r.W), float64(r.OY))
	wx2, wy2 := r.ToWorld(float64(r.OX), float64(r.OY+r.H))
	wx3, wy3 := r.ToWorld(float64(r.OX+r.W), float64(r.OY+r.H))
	_ = wx0
	_ = wy3
	minA := math.Min(wx0-wy0, wx2-wy2) - 6 // x-y 범위
	maxA := math.Max(wx1-wy1, wx3-wy3) + 6
	minB := math.Min(wx0+wy0, wx1+wy1) - 6 // x+y 범위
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
	for _, e := range g.Ents {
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
			if !vis && !g.Allied(e.Owner, g.Human) {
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
	// 깊이가 같으면 ID로 정해 프레임마다 그리는 순서가 뒤바뀌지 않게(겹친 유닛 깜박임 방지)
	sort.Slice(items, func(i, j int) bool {
		if items[i].depth != items[j].depth {
			return items[i].depth < items[j].depth
		}
		return items[i].e.ID < items[j].e.ID
	})

	// 지형 장식, 시체·잔해
	r.drawDoodads(view, g, zb, hp)
	r.drawRemains(view, g, zb)
	// 바닥 표시: 선택 원, 경작지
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
	r.drawAncientMarkers56(view, g)
	r.drawUnitShadows(view, g, items, zb)
	for _, it := range items {
		if it.e.T == EBuilding && isFieldK(it.e.BK) {
			continue
		}
		r.drawEnt(view, g, it, zb)
	}
	r.drawOccluded(view, g, items)
	// 투사체
	for _, p := range g.Proj {
		r.drawProjectile(view, p)
	}
	// 효과
	for _, f := range g.FX {
		r.drawFX(view, f, ui)
	}
	// 체력 막대
	for _, it := range items {
		e := it.e
		if e.Dead || e.T == ENature || e.St == nil {
			continue
		}
		if e.BurnT > 0 && !it.dark {
			r.drawBurn(view, e)
		}
		if e.Sel || (e.HP < e.St.HP && e.T == EUnit && ui != nil && ui.showAllHP) || (e.T == EBuilding && !e.Built && e.Owner == g.Human) || (e.T == EUnit && e.PackDir != 0 && !it.dark) {
			r.drawHPBar(view, g, e)
		}
		// 주둔 수 표시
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

// stick: 이번 그림이 아직 준비되지 않았으면 그 개체의 지난 그림과 그 줌 단계를 돌려준다.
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
			// 쓰러지는 모습: 발을 축으로 옆으로 넘어지고(0.45초), 땅에 닿을 때 흙먼지
			if s != nil {
				sx, sy := r.ToScreen(e.X, e.Y, 0)
				f := r.S / zoomBuckets[zb]
				t := math.Min(1, e.DeadT/0.45)
				t = t * t // 점점 빨리 넘어진다
				side := 1.0
				if e.ID%2 == 0 {
					side = -1
				}
				if e.IsShip() {
					side = 0 // 배는 가라앉기만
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
		if e.IsShip() {
			z = math.Sin(r.clock*2+float64(e.ID))*0.02 - 0.03
		} else if e.Anim == 1 && e.Moving {
			switch e.U.Cat {
			case "infantry", "archer", "villager", "monk", "gunner":
				z = 0.018 * math.Abs(math.Sin(e.AnimT*10)) // 걸음마다 살짝 들썩인다
			case "cavalry", "camel", "horsearcher", "elephant":
				// 말발굽 흙먼지(뒤쪽, 옅게)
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
		r.drawSpriteM(dst, s, e.X, e.Y, z, zb, alpha, RGB{}, false, mir)
		if e.HasRelic {
			// 유물 운반 중: 머리 위에 빛나는 금빛 유물 상자(검은 테)
			sx, sy := r.ToScreen(e.X, e.Y, 0.82)
			pulse := float32(0.6 + 0.4*math.Sin(r.clock*4))
			gl := float32(7 * r.S)
			vector.FillCircle(dst, float32(sx), float32(sy), gl*1.2, color.NRGBA{255, 240, 170, uint8(60 * pulse)}, true)
			bw, bh := float32(9*r.S), float32(7*r.S)
			vector.FillRect(dst, float32(sx)-bw/2-1, float32(sy)-bh/2-1, bw+2, bh+2, color.NRGBA{20, 14, 8, 230}, false)
			vector.FillRect(dst, float32(sx)-bw/2, float32(sy)-bh/2, bw, bh, color.NRGBA{235, 195, 70, 255}, false)
			vector.FillRect(dst, float32(sx)-bw/2, float32(sy)-bh*0.1, bw, bh*0.2, color.NRGBA{140, 90, 30, 255}, false)
			vector.FillRect(dst, float32(sx)-bw*0.1, float32(sy)-bh/2, bw*0.2, bh, color.NRGBA{255, 245, 200, 255}, false)
		}
	case EBuilding:
		s, zb := r.stick(e.ID, r.bldSprite(g, e, zb), zb)
		if s == nil {
			return
		}
		r.drawSprite(dst, s, e.X, e.Y, 0, zb, 1, RGB{}, it.dark)
		// 불타는 건물
		if !isFieldK(e.BK) && e.Built {
			r.drawFire(dst, e)
		}
	case ENature:
		if e.NK == NCarcass && e.Amount <= 0 {
			return
		}
		s, zb := r.stick(e.ID, r.natSprite(g, e, zb), zb)
		z := 0.0
		if e.NK == NFish {
			r.drawSprite(dst, s, e.X+0.1*math.Sin(r.clock+float64(e.ID)), e.Y, 0, zb, .87, RGB{}, it.dark)
			return
		}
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
	sw, sh := float64(fw), float64(fh)
	pts := [4][2]float64{}
	for i, p := range [][2]float64{{x, y}, {x + sw, y}, {x + sw, y + sh}, {x, y + sh}} {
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
		if g.Allied(g.Human, e.Owner) {
			c = color.NRGBA{120, 220, 255, 230}
		} else if !g.P[g.Human].Enemy(e.Owner) {
			c = stanceColor(2)
			c.A = 230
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
			case "stone_engine", "heavy_stone_engine", "siege_stone_engine":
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
	if e.T == EBuilding && !e.Built {
		vector.FillRect(dst, float32(sx-w/2), float32(sy+bh+1), float32(w*e.Progress), float32(2*r.S), color.NRGBA{240, 220, 120, 255}, false)
	}
	// 트레뷰셋 투석기 설치·해체 게이지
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
	switch p.Kind {
	case 4: // burning oil jar, without the rocket trail
		vector.FillCircle(dst, float32(sx), float32(sy), float32(2.4*r.S), color.NRGBA{123, 63, 25, 255}, true)
		vector.FillCircle(dst, float32(sx), float32(sy-1.7*r.S), float32(1.9*r.S), color.NRGBA{255, 161, 35, 255}, true)
	case 5:
		// 신기전: 불꼬리와 연기 줄
		f := math.Max(0, p.T/p.Dur-0.08)
		bx := p.SX + (p.TX-p.SX)*f
		by := p.SY + (p.TY-p.SY)*f
		bz := 0.5*(1-f) + 4*p.Arc*f*(1-f)
		ex, ey := r.ToScreen(bx, by, bz)
		vector.StrokeLine(dst, float32(ex), float32(ey), float32(sx), float32(sy), float32(2*r.S), color.NRGBA{170, 165, 155, 140}, true)
		vector.StrokeLine(dst, float32(sx+(ex-sx)*0.3), float32(sy+(ey-sy)*0.3), float32(sx), float32(sy), float32(1.6*r.S), color.NRGBA{255, 150, 40, 230}, true)
		vector.FillCircle(dst, float32(sx), float32(sy), float32(1.8*r.S), color.NRGBA{255, 230, 140, 255}, true)
	case 1:
		vector.FillCircle(dst, float32(sx), float32(sy), float32(3*r.S), color.NRGBA{90, 80, 70, 255}, true)
	case 6:
		// 거북선 포탄: 검은 쇠알 + 옅은 연기 꼬리 + 윗면 반짝임
		f := math.Max(0, p.T/p.Dur-0.16)
		bx := p.SX + (p.TX-p.SX)*f
		by := p.SY + (p.TY-p.SY)*f
		ex, ey := r.ToScreen(bx, by, 0.5*(1-f)+4*p.Arc*f*(1-f))
		vector.StrokeLine(dst, float32(ex), float32(ey), float32(sx), float32(sy), float32(3*r.S), color.NRGBA{225, 222, 215, 110}, true)
		vector.FillCircle(dst, float32(sx), float32(sy), float32(3.1*r.S), color.NRGBA{235, 230, 220, 120}, true)
		vector.FillCircle(dst, float32(sx), float32(sy), float32(2.4*r.S), color.NRGBA{22, 20, 20, 255}, true)
		vector.FillCircle(dst, float32(sx-0.7*r.S), float32(sy-0.8*r.S), float32(0.8*r.S), color.NRGBA{160, 160, 160, 230}, true)
	case 2:
		vector.FillCircle(dst, float32(sx), float32(sy), float32(1.6*r.S), color.NRGBA{255, 230, 150, 255}, true)
	case projRocket:
		// 로켓탄: 회색 연기 줄 + 주황 불꽃 + 흰 탄두
		f := math.Max(0, p.T/p.Dur-0.12)
		ex, ey := r.ToScreen(p.SX+(p.TX-p.SX)*f, p.SY+(p.TY-p.SY)*f, 0.5*(1-f)+4*p.Arc*f*(1-f))
		vector.StrokeLine(dst, float32(ex), float32(ey), float32(sx), float32(sy), float32(2.6*r.S), color.NRGBA{190, 186, 180, 130}, true)
		vector.StrokeLine(dst, float32(sx+(ex-sx)*0.25), float32(sy+(ey-sy)*0.25), float32(sx), float32(sy), float32(1.8*r.S), color.NRGBA{255, 140, 40, 235}, true)
		vector.FillCircle(dst, float32(sx), float32(sy), float32(1.7*r.S), color.NRGBA{240, 240, 235, 255}, true)
	case projLaser, projBlaster:
		// 광선: 짧은 빛줄기(바깥 번짐 + 흰 심)
		f := math.Max(0, p.T/p.Dur-0.35)
		ex, ey := r.ToScreen(p.SX+(p.TX-p.SX)*f, p.SY+(p.TY-p.SY)*f, 0.5*(1-f))
		c := color.NRGBA{255, 50, 40, 150}
		if p.Kind == projBlaster {
			c = color.NRGBA{60, 220, 255, 150}
		}
		vector.StrokeLine(dst, float32(ex), float32(ey), float32(sx), float32(sy), float32(3.2*r.S), c, true)
		vector.StrokeLine(dst, float32(ex), float32(ey), float32(sx), float32(sy), float32(1.1*r.S), color.NRGBA{255, 250, 240, 255}, true)
	case projNuke:
		// 핵탄: 초록으로 빛나는 공 + 번짐
		ph := float32(1 + 0.15*math.Sin(p.T*30))
		vector.FillCircle(dst, float32(sx), float32(sy), float32(5*r.S)*ph, color.NRGBA{120, 255, 120, 90}, true)
		vector.FillCircle(dst, float32(sx), float32(sy), float32(2.8*r.S), color.NRGBA{170, 255, 160, 230}, true)
		vector.FillCircle(dst, float32(sx), float32(sy), float32(1.3*r.S), color.NRGBA{250, 255, 240, 255}, true)
	default:
		f := math.Min(1, p.T/p.Dur+0.02)
		nx := p.SX + (p.TX-p.SX)*f
		ny := p.SY + (p.TY-p.SY)*f
		nz := 0.5*(1-f) + 4*p.Arc*f*(1-f)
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

// drawBurn: 신기전 화염에 타는 개체 위의 너울거리는 불꽃(미리 구운 불꽃 그림)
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
	case 0: // 연기(건물 무너짐)
		for i := 0; i < 6; i++ {
			a := float64(i) * 1.1
			sx, sy := r.ToScreen(f.X+math.Cos(a)*0.6*t, f.Y+math.Sin(a)*0.6*t, t*1.5)
			vector.FillCircle(dst, float32(sx), float32(sy), float32((8+12*t)*r.S), color.NRGBA{70, 65, 60, uint8(160 * (1 - t))}, true)
		}
	case 1: // 폭발
		sx, sy := r.ToScreen(f.X, f.Y, 0.2)
		rad := float32((6 + 18*t) * r.S)
		vector.FillCircle(dst, float32(sx), float32(sy), rad, color.NRGBA{255, 160, 40, uint8(220 * (1 - t))}, true)
		vector.FillCircle(dst, float32(sx), float32(sy), rad*0.5, color.NRGBA{255, 240, 160, uint8(240 * (1 - t))}, true)
	case 2: // 글자
		if ui != nil {
			sx, sy := r.ToScreen(f.X, f.Y, f.Z+t)
			ui.text(dst, f.Text, sx, sy, 13, rgba(f.Col, uint8(255*(1-t))), alignCenter)
		}
	case 3: // 먼지
		sx, sy := r.ToScreen(f.X, f.Y, 0.05)
		vector.FillCircle(dst, float32(sx), float32(sy), float32((4+8*t)*r.S), color.NRGBA{180, 160, 120, uint8(120 * (1 - t))}, true)
	case 4: // 포구 연기: 번쩍 + 흰 연기 두 덩이
		sx, sy := r.ToScreen(f.X, f.Y, f.Z+0.3*t)
		if t < 0.2 {
			vector.FillCircle(dst, float32(sx), float32(sy), float32(4*r.S), color.NRGBA{255, 210, 120, uint8(230 * (1 - t*5))}, true)
		}
		for i := 0; i < 2; i++ {
			o := float32((float64(i)*5 - 2.5) * t * r.S)
			vector.FillCircle(dst, float32(sx)+o, float32(sy)-o*0.4, float32((4+7*t)*r.S), color.NRGBA{215, 212, 205, uint8(150 * (1 - t))}, true)
		}
	case 5: // 핵 폭발: 흰 섬광 → 땅에 퍼지는 충격파 고리·먼지 → 불기둥과 버섯머리(불빛에서 잿빛으로)
		gx, gy := r.ToScreen(f.X, f.Y, 0)
		if t < 0.12 {
			vector.FillCircle(dst, float32(gx), float32(gy), float32((20+160*t)*r.S), color.NRGBA{255, 255, 235, uint8(250 * (1 - t*8))}, true)
		}
		fade := math.Min(1, 2.2*(1-t))
		mix := func(a, b [3]float64, k float64, al float64) color.NRGBA {
			k = math.Max(0, math.Min(1, k))
			return color.NRGBA{uint8(a[0] + (b[0]-a[0])*k), uint8(a[1] + (b[1]-a[1])*k), uint8(a[2] + (b[2]-a[2])*k), uint8(255 * al * fade)}
		}
		hot, ash := [3]float64{255, 170, 70}, [3]float64{120, 110, 100}
		// 충격파 고리(땅 위 타원)
		rr := (0.6 + 4.5*t)
		for i := 0; i < 28; i++ {
			a0, a1 := float64(i)/28*2*math.Pi, float64(i+1)/28*2*math.Pi
			x0, y0 := r.ToScreen(f.X+math.Cos(a0)*rr, f.Y+math.Sin(a0)*rr, 0.02)
			x1, y1 := r.ToScreen(f.X+math.Cos(a1)*rr, f.Y+math.Sin(a1)*rr, 0.02)
			vector.StrokeLine(dst, float32(x0), float32(y0), float32(x1), float32(y1), float32(2.5*r.S), color.NRGBA{255, 235, 190, uint8(190 * (1 - t))}, true)
		}
		rise := math.Min(1, t*2.2)
		// 밑동 먼지 치마
		for i := 0; i < 9; i++ {
			a := float64(i) / 9 * 2 * math.Pi
			sx, sy := r.ToScreen(f.X+math.Cos(a)*(0.3+0.55*rise), f.Y+math.Sin(a)*(0.3+0.55*rise), 0.15)
			vector.FillCircle(dst, float32(sx), float32(sy), float32((7+9*rise)*r.S), mix([3]float64{210, 180, 130}, ash, t*1.2, 0.8), true)
		}
		// 기둥: 촘촘히 겹친 덩이(아래는 불빛, 위로 갈수록 잿빛)
		top := rise * 2.4
		for i := 0; i <= 12; i++ {
			k := float64(i) / 12
			sx, sy := r.ToScreen(f.X, f.Y, top*k)
			w := (6 + 4*rise) * (1 - 0.3*k) * r.S
			vector.FillCircle(dst, float32(sx+math.Sin(k*9+t*6)*1.2*r.S), float32(sy), float32(w), mix(hot, ash, t*0.9+k*0.25, 0.95), true)
		}
		// 버섯머리: 바깥 고리 덩이(어둡게) → 안쪽 덩이 → 밝은 속
		hx, hy := r.ToScreen(f.X, f.Y, top+0.15)
		cr := (6 + 16*rise) * r.S
		for i := 0; i < 12; i++ {
			a := float64(i)/12*2*math.Pi + t*0.8
			vector.FillCircle(dst, float32(hx+math.Cos(a)*cr), float32(hy+math.Sin(a)*cr*0.45+2*r.S), float32((6+10*rise)*r.S), mix(hot, ash, t*0.8+0.3, 0.97), true)
		}
		for i := 0; i < 7; i++ {
			a := float64(i)/7*2*math.Pi - t
			vector.FillCircle(dst, float32(hx+math.Cos(a)*cr*0.5), float32(hy+math.Sin(a)*cr*0.25-3*r.S), float32((6+9*rise)*r.S), mix(hot, ash, t*0.8, 1), true)
		}
		vector.FillCircle(dst, float32(hx), float32(hy-4*r.S), float32((4+6*rise)*r.S), mix([3]float64{255, 240, 170}, [3]float64{200, 150, 100}, t, 1), true)
	case 6: // 광선 불꽃: 맞은 자리에서 튀는 작은 빛
		sx, sy := r.ToScreen(f.X, f.Y, f.Z)
		a := uint8(255 * (1 - t))
		vector.FillCircle(dst, float32(sx), float32(sy), float32((2+6*t)*r.S), rgba(f.Col, a/2), true)
		vector.FillCircle(dst, float32(sx), float32(sy), float32((1.5+2*t)*r.S), color.NRGBA{255, 255, 240, a}, true)
	}
}

// ---- 미니맵 ----

var terrainMini = [NumTerrain]RGB{
	TGrass: hexc(0x5a7a2e), TGrass2: hexc(0x667a34), TDirt: hexc(0x9a8058), TSand: hexc(0xd2bc84),
	TForest: hexc(0x2e4a1e), TShallow: hexc(0x5a9a96), TWater: hexc(0x2a5288), TSnow: hexc(0xe0e8ee),
}

type miniMark struct {
	u, v, sz float64 // sz: 칸 단위 크기(0이면 유닛)
	c        RGB
	relic    bool // 유물(땅에 놓인 것·운반 중인 것): 맨 위에 크고 흰 점으로
}

// miniColor: 어두운 플레이어 색(파랑 등)은 물·숲과 구별되게 밝힌다.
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
	hl := len(r.hgtPix) == len(g.Map.T)*4
	for i, t := range g.Map.T {
		c := terrainMini[t]
		if hl && t != TWater {
			// 땅 높이 음영(지형 그림자와 같은 빛)
			c = c.Scale(0.2 + 0.8*float64(r.hgtPix[i*4])/128)
		}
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
	for _, e := range g.Ents {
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
				r.miniMark = append(r.miniMark, miniMark{u: e.X, v: e.Y, c: hexc(0xffffff), relic: true})
			case NPeak:
				pc := hexc(0x7c7266)
				if e.Var&8 != 0 {
					pc = hexc(0xc8ced6)
				}
				set(x, y, pc.Scale(0.85+0.3*float64((x*7+y*3)%5)/4))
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
			r.miniMark = append(r.miniMark, miniMark{u: e.X, v: e.Y, c: miniColor(g.P[e.Owner].Color)})
			if e.HasRelic {
				r.miniMark = append(r.miniMark, miniMark{u: e.X, v: e.Y, c: hexc(0xffffff), relic: true})
			}
		case EBuilding:
			if e.Owner < 0 || !hp.NoFog && (hp.Explored == nil || !hp.Explored[i]) {
				continue
			}
			sz := float64(e.fw()+e.fh()) / 2
			r.miniMark = append(r.miniMark, miniMark{u: e.CX(), v: e.CY(), sz: sz, c: miniColor(g.P[e.Owner].Color)})
		}
	}
	r.miniImg.WritePixels(r.miniPix)
}

// DrawMinimap은 지도를 마름모로 돌려 (x,y,w,h) 칸에 그린다.
func (r *Renderer) DrawMinimap(dst *ebiten.Image, g *Game, x, y, w, h float64) {
	r.updateMinimap(g)
	n := float64(g.Map.W)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	// 맵 (u,v) → 화면: ((u-v)/n * w/2 + cx, (u+v)/n * h/2 + y)
	op.GeoM.SetElement(0, 0, w/2/n)
	op.GeoM.SetElement(0, 1, -w/2/n)
	op.GeoM.SetElement(1, 0, h/2/n)
	op.GeoM.SetElement(1, 1, h/2/n)
	op.GeoM.SetElement(0, 2, x+w/2)
	op.GeoM.SetElement(1, 2, y)
	dst.DrawImage(r.miniImg, op)
	// 유닛·건물: 테두리 있는 네모(건물을 먼저, 유닛을 위에)
	us := math.Max(2.6, w/n*1.1)
	for pass := 0; pass < 2; pass++ {
		for _, mk := range r.miniMark {
			if mk.relic || (mk.sz == 0) != (pass == 1) {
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
	// 유물: 맨 위에 아주 흰 마름모(검은 테 + 은은한 빛)로 도드라지게
	rs := math.Max(4.2, w/n*2.2)
	for _, mk := range r.miniMark {
		if !mk.relic {
			continue
		}
		px, py := x+w/2+(mk.u-mk.v)/n*w/2, y+(mk.u+mk.v)/n*h/2
		diamond := func(s float32, c color.NRGBA) {
			var p vector.Path
			p.MoveTo(float32(px), float32(py)-s)
			p.LineTo(float32(px)+s, float32(py))
			p.LineTo(float32(px), float32(py)+s)
			p.LineTo(float32(px)-s, float32(py))
			p.Close()
			op := &vector.DrawPathOptions{AntiAlias: true}
			op.ColorScale.ScaleWithColor(c)
			vector.FillPath(dst, &p, nil, op)
		}
		diamond(float32(rs*1.25), color.NRGBA{255, 250, 220, 70})
		diamond(float32(rs*0.85), color.NRGBA{10, 8, 6, 230})
		diamond(float32(rs*0.62), color.NRGBA{255, 255, 255, 255})
	}
	for _, mark := range ancientMarkers56(g) {
		px, py := x+w/2+(mark.X-mark.Y)/n*w/2, y+(mark.X+mark.Y)/n*h/2
		vector.StrokeCircle(dst, float32(px), float32(py), 5, 1.5, color.NRGBA{255, 210, 75, 255}, true)
	}
	// 화면 범위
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

// MinimapToWorld: 미니맵 위 점을 월드 좌표로
func MinimapToWorld(px, py, x, y, w, h, n float64) (float64, float64, bool) {
	a := (px - x - w/2) / (w / 2) * n // u - v
	b := (py - y) / (h / 2) * n       // u + v
	u, v := (a+b)/2, (b-a)/2
	return u, v, u >= 0 && v >= 0 && u <= n && v <= n
}

func (r *Renderer) drawDoodads(dst *ebiten.Image, g *Game, zb int, hp *Player) {
	if r.S < 0.5 {
		return
	}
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
			kind, v := doodadAt(m.T[i], x, y)
			if kind < 0 {
				continue
			}
			sx, sy := r.ToScreen(float64(x)+0.5, float64(y)+0.5, 0)
			if sx < float64(r.OX)-40*r.S || sx > float64(r.OX+r.W)+40*r.S || sy < float64(r.OY)-40*r.S || sy > float64(r.OY+r.H)+40*r.S {
				continue
			}
			site := realmSiteAt(r.realmTerrain(g), x, y)
			k := sprKey{k: 4, nature: site, id: int32(kind), fr: int8(v), zb: int8(zb)}
			kk, vv := kind, v
			s := r.sprite(k, func() *Mesh { return realmGroundMesh(site, kk, vv) }, kind == dRock || kind == dPebbles)
			h := uint32(x*2654435761) ^ uint32(y*40503)
			ox := float64(h%100)/100*0.6 - 0.3
			oy := float64((h/100)%100)/100*0.6 - 0.3
			r.drawSprite(dst, s, float64(x)+0.5+ox, float64(y)+0.5+oy, 0, zb, 1, RGB{}, !vis)
		}
	}
}

// paveK: 연맹기부터 둘레에 돌 포장을 까는 건물
var paveK = map[BKind]bool{BTownCenter: true, BMarket: true, BCastle: true, BMonastery: true, BUniversity: true, BWonder: true, BKrepost: true}

// updateWear: 건물 둘레의 닳은 흙(발자국)과 마을 중심 돌 포장을 지형 텍스처 b 채널에 적는다.
// 건물이 생기거나 없어질 때만 다시 계산한다.
func (r *Renderer) updateWear(g *Game) {
	sig := 0
	for _, e := range g.Ents {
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
	for _, e := range g.Ents {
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

// drawOccluded: 건물 뒤에 가린 유닛을 플레이어 색 실루엣으로 다시 그린다.
// 건물의 화면 윤곽(바닥 마름모를 위로 늘린 모양)으로 가림을 어림한다 — 그림 픽셀을 읽지 않아 가볍다.
func (r *Renderer) drawOccluded(dst *ebiten.Image, g *Game, items []drawItem) {
	type box struct {
		x0, x1, top, yl, yr, yb, cx float64
		idx                         int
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
		lx, ly := r.ToScreen(e.X, e.Y+fh, 0)   // 왼쪽 모서리
		rx, ry := r.ToScreen(e.X+fw, e.Y, 0)   // 오른쪽 모서리
		_, by := r.ToScreen(e.X+fw, e.Y+fh, 0) // 앞 모서리
		sx, sy := r.ToScreen(e.X, e.Y, 0)
		f := r.S / zoomBuckets[l.zb]
		top := sy - l.s.AY*f + 4*r.S
		bs = append(bs, box{lx, rx, top, ly, ry, by, (lx + rx) / 2, i})
		_ = sx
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
			if b.idx <= i || px < b.x0 || px > b.x1 || py < b.top || py > b.yb {
				continue
			}
			// 바닥 마름모 아래쪽 두 변보다 위인가(앞 모서리 쪽으로 좁아진다)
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
			// 실루엣 층(L)과 가리는 건물 층(M): 화면 크기, 처음 한 번 만들고 다시 쓴다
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
		// 이 유닛 앞의 건물들을 가림 층에(건물 그림이 덮는 곳만 실루엣이 보인다)
		for _, b := range bs {
			if b.idx <= i || maskDone[b.idx] || px < b.x0-40*r.S || px > b.x1+40*r.S {
				continue
			}
			maskDone[b.idx] = true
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

// maskShaderSrc: 실루엣(L) × 가리는 건물의 불투명도(M) — 건물에 실제로 가린 부분만 남긴다
const maskShaderSrc = `//kage:unit pixels
package main

func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
	return imageSrc0At(srcPos) * imageSrc1At(srcPos).a
}
`

var maskShader *ebiten.Shader
