package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

//go:embed assets/font-regular.ttf
var fontRegular []byte

//go:embed assets/font-bold.ttf
var fontBold []byte

//go:embed assets/font-ja-regular.ttf
var fontJaRegular []byte

//go:embed assets/font-ja-bold.ttf
var fontJaBold []byte

//go:embed assets/font-zh-regular.ttf
var fontZhRegular []byte

//go:embed assets/font-zh-bold.ttf
var fontZhBold []byte

// 글꼴 원본: [0] 한국어(라틴 포함) [1] 일본어 [2] 간체 중국어. 언어마다 앞 글꼴에 없는 글자는 뒤 글꼴로 그린다.
var fontSrc, fontSrcBold *text.GoTextFaceSource
var fontSrcs, fontSrcsBold [3]*text.GoTextFaceSource

func initFonts() {
	load := func(b []byte) *text.GoTextFaceSource {
		s, err := text.NewGoTextFaceSource(bytes.NewReader(b))
		if err != nil {
			panic(err)
		}
		return s
	}
	fontSrcs = [3]*text.GoTextFaceSource{load(fontRegular), load(fontJaRegular), load(fontZhRegular)}
	fontSrcsBold = [3]*text.GoTextFaceSource{load(fontBold), load(fontJaBold), load(fontZhBold)}
	fontSrc, fontSrcBold = fontSrcs[0], fontSrcsBold[0]
}

type faceKey struct {
	size float64
	bold bool
}

var faceCache = map[faceKey]text.Face{}

// resetFaces: 언어가 바뀌면 글꼴 사슬을 새로 만든다.
func resetFaces() {
	faceCache = map[faceKey]text.Face{}
	runeWCache = map[runeKey]float64{}
}

// fontOrder: 언어별 글꼴 우선순위(일본어·중국어는 한자 꼴이 달라 제 글꼴을 앞에)
func fontOrder() [3]int {
	switch curLang {
	case "ja":
		return [3]int{1, 0, 2}
	case "zh":
		return [3]int{2, 0, 1}
	}
	return [3]int{0, 2, 1}
}

func imageRect(x, y, w, h int) image.Rectangle { return image.Rect(x, y, x+w, y+h) }

type align int

const (
	alignLeft align = iota
	alignCenter
	alignRight
)

// 화면 색(어두운 나무·돌 판과 금색 테두리)
var (
	colPanel   = color.NRGBA{38, 30, 22, 238}
	colPanel2  = color.NRGBA{56, 44, 30, 245}
	colGold    = color.NRGBA{198, 160, 78, 255}
	colGoldDim = color.NRGBA{120, 96, 50, 255}
	colText    = color.NRGBA{238, 228, 204, 255}
	colTextDim = color.NRGBA{170, 160, 140, 255}
	colRed     = color.NRGBA{230, 90, 70, 255}
	colGreen   = color.NRGBA{120, 220, 110, 255}
)

var resColors = [4]color.NRGBA{{220, 80, 70, 255}, {160, 110, 60, 255}, {240, 200, 70, 255}, {170, 170, 170, 255}}

type rect struct{ X, Y, W, H float64 }

func (r rect) In(x, y float64) bool { return x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H }

type click struct {
	x, y   float64
	button ebiten.MouseButton
	ok     bool
}

// UI는 글꼴·위젯 그리기와 입력(즉시 모드)을 맡는다. 인게임 HUD 상태도 여기에 둔다.
type UI struct {
	Sc      float64 // UI 배율
	W, H    int
	mx, my  float64
	clk     click // 이번 프레임 왼쪽 클릭(위젯이 소비)
	keys    []ebiten.Key
	hot     string
	tooltip []string
	tipCost Cost
	tipHas  bool

	hud HUD

	wheelY    float64 // Update에서 모은 휠 움직임(Draw가 takeWheel로 꺼낸다)
	showAllHP bool
	icons     map[iconKey]*ebiten.Image
	r         *Renderer
}

func (u *UI) face(size float64, bold bool) text.Face {
	k := faceKey{math.Round(size*u.Sc*2) / 2, bold}
	if f, ok := faceCache[k]; ok {
		return f
	}
	srcs := fontSrcs
	if bold {
		srcs = fontSrcsBold
	}
	var fs []text.Face
	for _, i := range fontOrder() {
		if srcs[i] != nil {
			fs = append(fs, &text.GoTextFace{Source: srcs[i], Size: k.size})
		}
	}
	var f text.Face = fs[0]
	if mf, err := text.NewMultiFace(fs...); err == nil {
		f = mf
	}
	faceCache[k] = f
	return f
}

func (u *UI) text(dst *ebiten.Image, s string, x, y, size float64, c color.Color, al align) {
	u.textF(dst, s, x, y, size, c, al, false)
}

func (u *UI) textB(dst *ebiten.Image, s string, x, y, size float64, c color.Color, al align) {
	u.textF(dst, s, x, y, size, c, al, true)
}

func (u *UI) textF(dst *ebiten.Image, s string, x, y, size float64, c color.Color, al align, bold bool) {
	s = T(s)
	f := u.face(size, bold)
	fsz := math.Round(size*u.Sc*2) / 2
	op := &text.DrawOptions{}
	switch al {
	case alignCenter:
		op.PrimaryAlign = text.AlignCenter
	case alignRight:
		op.PrimaryAlign = text.AlignEnd
	}
	op.LineSpacing = fsz * 1.35
	// 그림자
	op.GeoM.Translate(x+1*u.Sc, y+1*u.Sc)
	op.ColorScale.ScaleWithColor(color.NRGBA{0, 0, 0, 160})
	if _, _, _, a := c.RGBA(); a < 0xffff {
		op.ColorScale.ScaleAlpha(float32(a) / 0xffff)
	}
	text.Draw(dst, s, f, op)
	op.GeoM.Reset()
	op.GeoM.Translate(x, y)
	op.ColorScale.Reset()
	op.ColorScale.ScaleWithColor(c)
	text.Draw(dst, s, f, op)
}

func (u *UI) measure(s string, size float64, bold bool) (float64, float64) {
	f := u.face(size, bold)
	return text.Measure(T(s), f, math.Round(size*u.Sc*2)/2*1.35)
}

// wrap은 글을 폭 w에 맞춰 줄을 나눈다(한국어는 글자 단위로도 끊는다).
// clip은 너비 w를 넘으면 뒤를 줄여 "…"을 붙인다.
func (u *UI) clip(s string, w, size float64, bold bool) string {
	s = T(s)
	if tw, _ := u.measure(s, size, bold); tw <= w {
		return s
	}
	r := []rune(s)
	for len(r) > 1 {
		r = r[:len(r)-1]
		if tw, _ := u.measure(string(r)+"…", size, bold); tw <= w {
			break
		}
	}
	return string(r) + "…"
}

func (u *UI) wrap(s string, w, size float64) []string {
	s = T(s)
	sp := u.runeW(' ', size)
	var out []string
	for _, para := range strings.Split(s, "\n") {
		line, lw := "", 0.0
		for _, word := range strings.Fields(para) {
			ww := 0.0
			for _, r := range word {
				ww += u.runeW(r, size)
			}
			if line == "" && ww <= w {
				line, lw = word, ww
				continue
			}
			if line != "" && lw+sp+ww <= w {
				line, lw = line+" "+word, lw+sp+ww
				continue
			}
			if ww <= w {
				out = append(out, line)
				line, lw = word, ww
				continue
			}
			// 한 줄에 다 안 들어가는 낱말(띄어쓰기 없는 일본어·중국어 문장 등)은 글자 단위로 이어 붙이며 끊는다
			if line != "" {
				line, lw = line+" ", lw+sp
			}
			for _, r := range word {
				rw := u.runeW(r, size)
				if lw+rw > w && strings.TrimSpace(line) != "" && !noLineStart(r) {
					out = append(out, strings.TrimRight(line, " "))
					line, lw = "", 0
				}
				line += string(r)
				lw += rw
			}
		}
		out = append(out, line)
	}
	return out
}

// noLineStart: 줄 첫머리에 오면 안 되는 문장부호(일본어·중국어 행두 금칙)
func noLineStart(r rune) bool {
	return strings.ContainsRune("、。，．・：；？！）」』》〉ーぁぃぅぇぉっゃゅょァィゥェォッャュョ,.;:!?)…", r)
}

type runeKey struct {
	r    rune
	size float64
}

var runeWCache = map[runeKey]float64{}

// runeW: 글자 하나의 폭(글자 크기별로 기억). 줄바꿈 계산을 빠르게 한다.
func (u *UI) runeW(r rune, size float64) float64 {
	k := runeKey{r, math.Round(size*u.Sc*2) / 2}
	if v, ok := runeWCache[k]; ok {
		return v
	}
	v := text.Advance(string(r), u.face(size, false))
	runeWCache[k] = v
	return v
}

// fitSize: 글이 폭 w를 넘으면 글자 크기를 줄인다(번역문이 길 때, 원래 크기의 64%까지).
func (u *UI) fitSize(s string, w, size float64, bold bool) float64 {
	min := size * 0.64
	for sz := size; sz > min; sz -= 0.5 {
		if tw, _ := u.measure(s, sz, bold); tw <= w {
			return sz
		}
	}
	return min
}

// takeWheel: 지난 그리기 뒤로 모인 휠 값을 한 번만 꺼낸다(한 칸 이상 돌려도 칸 수만큼 넘긴다).
func (u *UI) takeWheel() float64 {
	w := u.wheelY
	u.wheelY = 0
	return w
}

// ---- 판·버튼 ----

func (u *UI) panel(dst *ebiten.Image, r rect) {
	vector.FillRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), colPanel, false)
	// 나뭇결 느낌의 가로 줄
	step := 6 * u.Sc
	for y := r.Y + step; y < r.Y+r.H; y += step {
		a := uint8(10 + int(y)%7)
		vector.StrokeLine(dst, float32(r.X), float32(y), float32(r.X+r.W), float32(y), 1, color.NRGBA{0, 0, 0, a}, false)
	}
	vector.StrokeRect(dst, float32(r.X+1), float32(r.Y+1), float32(r.W-2), float32(r.H-2), float32(2*u.Sc), colGoldDim, false)
	vector.StrokeRect(dst, float32(r.X+3*u.Sc), float32(r.Y+3*u.Sc), float32(r.W-6*u.Sc), float32(r.H-6*u.Sc), 1, color.NRGBA{0, 0, 0, 120}, false)
}

func (u *UI) inset(dst *ebiten.Image, r rect) {
	vector.FillRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), color.NRGBA{18, 14, 10, 230}, false)
	vector.StrokeRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), 1, colGoldDim, false)
}

func (u *UI) hover(r rect) bool { return r.In(u.mx, u.my) }

// clicked는 이번 프레임의 클릭이 r 안이면 소비하고 true.
func (u *UI) clicked(r rect) bool {
	if u.clk.ok && u.clk.button == ebiten.MouseButtonLeft && r.In(u.clk.x, u.clk.y) {
		u.clk.ok = false
		return true
	}
	return false
}

func (u *UI) rclicked(r rect) bool {
	if u.clk.ok && u.clk.button == ebiten.MouseButtonRight && r.In(u.clk.x, u.clk.y) {
		u.clk.ok = false
		return true
	}
	return false
}

func (u *UI) keyPressed(k ebiten.Key) bool {
	for i, kk := range u.keys {
		if kk == k {
			u.keys = append(u.keys[:i], u.keys[i+1:]...)
			return true
		}
	}
	return false
}

// button은 글자 버튼이다. 눌리면 true.
func (u *UI) button(dst *ebiten.Image, r rect, label string, enabled bool) bool {
	h := u.hover(r) && enabled
	bg := colPanel2
	if h {
		bg = color.NRGBA{82, 64, 40, 250}
	}
	if !enabled {
		bg = color.NRGBA{40, 36, 32, 230}
	}
	vector.FillRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), bg, false)
	vector.FillRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H*0.45), color.NRGBA{255, 240, 200, 14}, false)
	bc := colGoldDim
	if h {
		bc = colGold
	}
	vector.StrokeRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), float32(1.5*u.Sc), bc, false)
	tc := colText
	if !enabled {
		tc = colTextDim
	}
	size := math.Min(16, r.H/u.Sc*0.45)
	label = T(label)
	size = u.fitSize(label, r.W-10*u.Sc, size, true)
	label = u.clip(label, r.W-6*u.Sc, size, true)
	_, th := u.measure(label, size, true)
	u.textB(dst, label, r.X+r.W/2, r.Y+(r.H-th)/2, size, tc, alignCenter)
	if enabled && u.clicked(r) {
		uiClick()
		return true
	}
	return false
}

// spinner: [◀ 값 ▶] 선택기. 바뀐 색인을 돌려준다.
func (u *UI) spinner(dst *ebiten.Image, r rect, label string, vals []string, cur int) int {
	u.text(dst, label, r.X, r.Y+r.H*0.2, 14, colTextDim, alignLeft)
	lw := r.W * 0.38
	b := rect{r.X + lw, r.Y, r.H, r.H}
	if u.button(dst, b, "◀", true) {
		cur = (cur - 1 + len(vals)) % len(vals)
	}
	mid := rect{b.X + b.W + 2, r.Y, r.W - lw - 2*r.H - 4, r.H}
	u.inset(dst, mid)
	vs := T(vals[cur])
	vz := u.fitSize(vs, mid.W-8*u.Sc, 14, true)
	u.textB(dst, u.clip(vs, mid.W-4*u.Sc, vz, true), mid.X+mid.W/2, mid.Y+r.H*0.18+(14-vz)*0.5*u.Sc, vz, colText, alignCenter)
	if u.clicked(mid) {
		cur = (cur + 1) % len(vals)
	}
	b2 := rect{mid.X + mid.W + 2, r.Y, r.H, r.H}
	if u.button(dst, b2, "▶", true) {
		cur = (cur + 1) % len(vals)
	}
	return cur
}

// ---- 자원 아이콘 ----

func (u *UI) resIcon(dst *ebiten.Image, k int, x, y, s float64) {
	cx, cy := float32(x+s/2), float32(y+s/2)
	r := float32(s * 0.42)
	switch k {
	case 0: // 식량: 고기와 열매
		vector.FillCircle(dst, cx, cy, r, color.NRGBA{190, 60, 50, 255}, true)
		vector.FillCircle(dst, cx-r*0.3, cy-r*0.3, r*0.35, color.NRGBA{240, 140, 120, 255}, true)
		vector.StrokeLine(dst, cx+r*0.4, cy+r*0.4, cx+r*1.1, cy+r*1.1, float32(s*0.12), color.NRGBA{240, 230, 210, 255}, true)
	case 1: // 나무: 통나무
		vector.FillRect(dst, cx-r, cy-r*0.45, r*2, r*0.9, color.NRGBA{130, 85, 45, 255}, true)
		vector.FillCircle(dst, cx+r, cy, r*0.45, color.NRGBA{200, 160, 100, 255}, true)
		vector.StrokeCircle(dst, cx+r, cy, r*0.25, 1, color.NRGBA{120, 80, 40, 255}, true)
	case 2: // 금: 덩어리
		vector.FillCircle(dst, cx-r*0.3, cy+r*0.2, r*0.6, color.NRGBA{220, 170, 40, 255}, true)
		vector.FillCircle(dst, cx+r*0.35, cy+r*0.25, r*0.5, color.NRGBA{240, 200, 60, 255}, true)
		vector.FillCircle(dst, cx, cy-r*0.35, r*0.5, color.NRGBA{255, 225, 110, 255}, true)
	case 3: // 석재
		vector.FillRect(dst, cx-r, cy-r*0.2, r*1.2, r*1.0, color.NRGBA{140, 140, 136, 255}, true)
		vector.FillRect(dst, cx-r*0.1, cy-r*0.7, r*1.1, r*0.9, color.NRGBA{180, 180, 174, 255}, true)
	case 4: // 인구
		vector.FillCircle(dst, cx, cy-r*0.45, r*0.38, color.NRGBA{230, 210, 180, 255}, true)
		vector.FillRect(dst, cx-r*0.55, cy, r*1.1, r*0.9, color.NRGBA{90, 120, 200, 255}, true)
	}
}

// costLine은 비용을 아이콘과 숫자로 그린다. 부족한 자원은 빨간색.
func (u *UI) costLine(dst *ebiten.Image, c Cost, x, y float64, p *Player) float64 {
	a := c.Arr()
	s := 16 * u.Sc
	for k := 0; k < 4; k++ {
		if a[k] <= 0 {
			continue
		}
		if tacIcons {
			u.tacResIcon(dst, []int{0, 0, 1, 2}[k], x, y, s)
		} else {
			u.resIcon(dst, k, x, y, s)
		}
		col := color.Color(colText)
		if p != nil && p.Res[k] < a[k] {
			col = colRed
		}
		v := itoa(int(a[k]))
		u.text(dst, v, x+s+2*u.Sc, y-1*u.Sc, 13, col, alignLeft)
		w, _ := u.measure(v, 13, false)
		x += s + w + 10*u.Sc
	}
	return x
}

func itoa(n int) string {
	neg := n < 0
	if neg {
		n = -n
	}
	b := []byte{}
	for {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
		if n == 0 {
			break
		}
	}
	if neg {
		return "-" + string(b)
	}
	return string(b)
}

// ---- 아이콘(모형을 작게 그린 것) ----

type iconKey struct {
	k    uint8 // 0 유닛, 1 건물, 2 기술
	id   int
	civ  int
	col  int
	size int
}

func (u *UI) unitIcon(id int, civ *CivData, col int, size float64) *ebiten.Image {
	k := iconKey{0, id, civ.Index, col, int(size)}
	k.civ |= heritageIconVariant(civ) << 14
	if im, ok := u.icons[k]; ok {
		return im
	}
	un := GD.Units[id]
	if im := modUnitIcon(un, size); im != nil { // a user mod's portrait or sprite (mods_gfx.go)
		u.icons[k] = im
		return im
	}
	m := unitMesh(un, civ, playerColors[col%len(playerColors)], 0.55, 0, 0)
	return u.meshIcon(k, m, size, playerColors[col%len(playerColors)])
}

func (u *UI) bldIcon(bk BKind, civ *CivData, col, age int, size float64) *ebiten.Image {
	k := iconKey{1, int(bk)*10 + age, civ.Index, col, int(size)}
	k.id |= heritageIconVariant(civ) << 10
	if bk == BDock && civVariant(civ, BDock) == bHarbor {
		k.id |= 1 << 24
	}
	if im, ok := u.icons[k]; ok {
		return im
	}
	m := buildingMesh(bk, civ, playerColors[col%len(playerColors)], age)
	return u.meshIcon(k, m, size, RGB{0.35, 0.3, 0.22})
}

func (u *UI) natIcon(key sprKey, size float64) *ebiten.Image {
	// Keep selected portraits aligned with the same site, seasonal variant
	// and tree species as the field model. The school holds a still pose.
	habitat := key.nature.palette()
	slot := int(habitat.slot)*32 + int(key.nature.zone)
	variant := int(uint8(key.fr))*256 + int(uint8(key.anim))
	k := iconKey{3, int(key.id), slot, variant, int(size)}
	if im, ok := u.icons[k]; ok {
		return im
	}
	return u.meshIcon(k, realmNatureMesh(key), size, RGB{0.3, 0.36, 0.2})
}

func (u *UI) meshIcon(k iconKey, m *Mesh, size float64, bg RGB) *ebiten.Image {
	sz := int(size)
	im := ebiten.NewImage(sz, sz)
	// 배경: 위가 밝은 그라데이션
	for y := 0; y < sz; y++ {
		f := 1.1 - float64(y)/float64(sz)*0.5
		vector.FillRect(im, 0, float32(y), float32(sz), 1, rgba(bg.Scale(f*0.8), 255), false)
	}
	// 크기 맞춤: 먼저 1배로 그려 보고 비율을 정한다
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, pt := range m.Parts {
		for _, f := range pt.F {
			for _, p := range f.P {
				x, y := projIso(p)
				minX, minY, maxX, maxY = math.Min(minX, x), math.Min(minY, y), math.Max(maxX, x), math.Max(maxY, y)
			}
		}
	}
	sc := math.Min(float64(sz)*0.86/(maxX-minX+1), float64(sz)*0.86/(maxY-minY+1))
	sp := RenderMesh(m, sc, false, 0)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(float64(sz-sp.W)/2, float64(sz-sp.H)/2)
	im.DrawImage(sp.Img, op)
	// (원본 스프라이트는 GC가 정리)
	vector.StrokeRect(im, 0.5, 0.5, float32(sz)-1, float32(sz)-1, 1, color.NRGBA{0, 0, 0, 200}, false)
	u.icons[k] = im
	return im
}

// iconButton: 명령 칸 버튼(아이콘 + 단축키 + 대기 수)
func (u *UI) iconButton(dst *ebiten.Image, r rect, icon *ebiten.Image, label string, hotkey string, enabled bool, badge string) bool {
	h := u.hover(r)
	vector.FillRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), color.NRGBA{20, 16, 12, 255}, false)
	if icon != nil {
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		b := icon.Bounds()
		op.GeoM.Scale((r.W-4)/float64(b.Dx()), (r.H-4)/float64(b.Dy()))
		op.GeoM.Translate(r.X+2, r.Y+2)
		if !enabled {
			op.ColorScale.Scale(0.45, 0.45, 0.45, 1)
		}
		dst.DrawImage(icon, op)
	}
	if label != "" {
		// 글자 명령(마을 종 등). 긴 라틴 낱말은 가운데서 끊지 않고 글자를 줄인다.
		aw, sz := r.W-6*u.Sc, 11.0
		for _, wd := range strings.Fields(T(label)) {
			if !hasCJK(wd) {
				sz = math.Min(sz, u.fitSize(wd, aw, 11, true))
			}
		}
		lines := u.wrap(label, aw, sz)
		if len(lines) > 3 {
			lines = lines[:3]
		}
		lh := 14 * sz / 11 * u.Sc
		y := r.Y + r.H/2 - float64(len(lines))*lh/2
		for _, l := range lines {
			c := colText
			if !enabled {
				c = colTextDim
			}
			u.textB(dst, l, r.X+r.W/2, y, sz, c, alignCenter)
			y += lh
		}
	}
	bc := colGoldDim
	if h {
		bc = color.NRGBA{255, 230, 140, 255}
	}
	vector.StrokeRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), float32(1.5*u.Sc), bc, false)
	if hotkey != "" {
		u.textB(dst, hotkey, r.X+3*u.Sc, r.Y+1*u.Sc, 10, color.NRGBA{255, 240, 180, 230}, alignLeft)
	}
	if badge != "" {
		u.textB(dst, badge, r.X+r.W-3*u.Sc, r.Y+r.H-16*u.Sc, 12, colText, alignRight)
	}
	if enabled && u.clicked(r) {
		uiClick()
		return true
	}
	return false
}

// techIconBG: 기술 아이콘 배경(연구하는 건물에 따라 색)
func techColor(b BKind) RGB {
	switch b {
	case BTownCenter, BMill, BLumber, BMining, BMarket:
		return hexc(0x4a6a3a)
	case BBlacksmith:
		return hexc(0x6a4a3a)
	case BUniversity:
		return hexc(0x3a4a7a)
	case BMonastery:
		return hexc(0x7a6a3a)
	case BCastle:
		return hexc(0x7a3a3a)
	case BDock:
		return hexc(0x2a5a7a)
	}
	return hexc(0x5a4a3a)
}

func (u *UI) techIcon(id int, b BKind, size float64) *ebiten.Image {
	k := iconKey{2, id, int(b), 0, int(size)}
	if im, ok := u.icons[k]; ok {
		return im
	}
	sz := int(size)
	im := ebiten.NewImage(sz, sz)
	bg := techColor(b)
	for y := 0; y < sz; y++ {
		f := 1.15 - float64(y)/float64(sz)*0.5
		vector.FillRect(im, 0, float32(y), float32(sz), 1, rgba(bg.Scale(f), 255), false)
	}
	// 가운데 문장(동그란 메달)과 상징
	c := float32(sz) / 2
	vector.FillCircle(im, c, c, c*0.78, color.NRGBA{0, 0, 0, 60}, true)
	vector.StrokeCircle(im, c, c, c*0.78, float32(size*0.035), color.NRGBA{220, 190, 110, 160}, true)
	gl, tier := glyphFor(id, b)
	drawGlyph(im, gl, tier, size, u)
	u.icons[k] = im
	return im
}
