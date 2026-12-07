package main

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

//go:embed assets/font-*.ttf
var fontFS embed.FS

var fontSrc, fontSrcBold *text.GoTextFaceSource

var fontLang, fontLangBold *text.GoTextFaceSource

var fontFall, fontFallBold *text.GoTextFaceSource

type faceKey struct {
	size float64
	bold bool
}

var faceCache = map[faceKey]text.Face{}

func loadFontSrc(name string) *text.GoTextFaceSource {
	b, err := fontFS.ReadFile("assets/" + name)
	if err != nil {
		return nil
	}
	src, err := text.NewGoTextFaceSource(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	return src
}

func initFonts() {
	fontSrc, fontSrcBold = loadFontSrc("font-regular.ttf"), loadFontSrc("font-bold.ttf")
	if fontSrc == nil || fontSrcBold == nil {
		panic("글꼴을 읽지 못함")
	}
	fontFall, fontFallBold = loadFontSrc("font-zh-regular.ttf"), loadFontSrc("font-zh-bold.ttf")
}

func setLangFonts(code string) {
	fontLang, fontLangBold = nil, nil
	if code == "ja" || code == "zh" {
		fontLang, fontLangBold = loadFontSrc("font-"+code+"-regular.ttf"), loadFontSrc("font-"+code+"-bold.ttf")
	}
	faceCache = map[faceKey]text.Face{}
}

func imageRect(x, y, w, h int) image.Rectangle { return image.Rect(x, y, x+w, y+h) }

type align int

const (
	alignLeft align = iota
	alignCenter
	alignRight
)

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

type rect struct{ X, Y, W, H float64 }

func (r rect) In(x, y float64) bool { return x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H }

type click struct {
	x, y   float64
	button ebiten.MouseButton
	ok     bool
}

type UI struct {
	wheelY          float64 // Update에서 모은 휠 움직임(Draw가 takeWheel로 꺼낸다)
	fantasyCampaign bool
	Sc              float64
	W, H            int
	mx, my          float64
	clk             click
	keys            []ebiten.Key
	hot             string
	tooltip         []string
	tipCost         Cost
	tipHas          bool

	hud HUD

	showAllHP bool
	icons     map[iconKey]*ebiten.Image
	r         *Renderer
}

func (u *UI) face(size float64, bold bool) text.Face {
	k := faceKey{math.Round(size*u.Sc*2) / 2, bold}
	if f, ok := faceCache[k]; ok {
		return f
	}
	src, lsrc, fsrc := fontSrc, fontLang, fontFall
	if bold {
		src, lsrc, fsrc = fontSrcBold, fontLangBold, fontFallBold
	}
	base := &text.GoTextFace{Source: src, Size: k.size}
	var f text.Face = base
	var fs []text.Face
	if lsrc != nil {
		fs = append(fs, &text.GoTextFace{Source: lsrc, Size: k.size})
	}
	fs = append(fs, base)
	if fsrc != nil && fsrc != lsrc {
		fs = append(fs, &text.GoTextFace{Source: fsrc, Size: k.size})
	}
	if len(fs) > 1 {
		if mf, err := text.NewMultiFace(fs...); err == nil {
			f = mf
		}
	}
	faceCache[k] = f
	return f
}

func (u *UI) faceSize(size float64) float64 { return math.Round(size*u.Sc*2) / 2 }

func (u *UI) text(dst *ebiten.Image, s string, x, y, size float64, c color.Color, al align) {
	u.textF(dst, s, x, y, size, c, al, false)
}

func (u *UI) textB(dst *ebiten.Image, s string, x, y, size float64, c color.Color, al align) {
	u.textF(dst, s, x, y, size, c, al, true)
}

func (u *UI) textF(dst *ebiten.Image, s string, x, y, size float64, c color.Color, al align, bold bool) {
	u.textRaw(dst, u.translate(s), x, y, size, c, al, bold)
}

func (u *UI) textRaw(dst *ebiten.Image, s string, x, y, size float64, c color.Color, al align, bold bool) {
	f := u.face(size, bold)
	op := &text.DrawOptions{}
	switch al {
	case alignCenter:
		op.PrimaryAlign = text.AlignCenter
	case alignRight:
		op.PrimaryAlign = text.AlignEnd
	}
	op.LineSpacing = u.faceSize(size) * 1.35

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
	return u.measureRaw(u.translate(s), size, bold)
}

func (u *UI) measureRaw(s string, size float64, bold bool) (float64, float64) {
	f := u.face(size, bold)
	return text.Measure(s, f, u.faceSize(size)*1.35)
}

func (u *UI) clip(s string, w, size float64, bold bool) string {
	s = u.translate(s)
	if tw, _ := u.measureRaw(s, size, bold); tw <= w {
		return s
	}
	r := []rune(s)
	for len(r) > 1 {
		r = r[:len(r)-1]
		if tw, _ := u.measureRaw(string(r)+"…", size, bold); tw <= w {
			break
		}
	}
	return string(r) + "…"
}

func (u *UI) wrap(s string, w, size float64) []string {
	s = u.translate(s)
	var out []string
	for _, para := range strings.Split(s, "\n") {
		line := ""
		for _, word := range strings.Fields(para) {
			try := word
			if line != "" {
				try = line + " " + word
			}
			if tw, _ := u.measureRaw(try, size, false); tw <= w || line == "" {
				if tw, _ := u.measureRaw(try, size, false); tw > w && line == "" {

					cur := ""
					for _, r := range word {
						if cw, _ := u.measureRaw(cur+string(r), size, false); cw > w && cur != "" {
							out = append(out, cur)
							cur = ""
						}
						cur += string(r)
					}
					line = cur
					continue
				}
				line = try
			} else {
				out = append(out, line)
				line = word
			}
		}
		out = append(out, line)
	}
	return out
}

func (u *UI) panel(dst *ebiten.Image, r rect) {
	vector.FillRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), colPanel, false)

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

func (u *UI) button(dst *ebiten.Image, r rect, label string, enabled bool) bool {
	return u.buttonX(dst, r, u.translate(label), enabled)
}

func (u *UI) buttonX(dst *ebiten.Image, r rect, label string, enabled bool) bool {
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
	for size > 9 {
		if tw, _ := u.measureRaw(label, size, true); tw <= r.W-8*u.Sc {
			break
		}
		size -= 1
	}
	_, th := u.measureRaw(label, size, true)
	u.textRaw(dst, label, r.X+r.W/2, r.Y+(r.H-th)/2, size, tc, alignCenter, true)
	if enabled && u.clicked(r) {
		uiClick()
		return true
	}
	return false
}

func (u *UI) spinner(dst *ebiten.Image, r rect, label string, vals []string, cur int) int {
	u.text(dst, label, r.X, r.Y+r.H*0.2, 14, colTextDim, alignLeft)
	lw := r.W * 0.38
	b := rect{r.X + lw, r.Y, r.H, r.H}
	if u.button(dst, b, "◀", true) {
		cur = (cur - 1 + len(vals)) % len(vals)
	}
	mid := rect{b.X + b.W + 2, r.Y, r.W - lw - 2*r.H - 4, r.H}
	u.inset(dst, mid)
	// 긴 값(번역된 진영 이름 등)은 글자를 12까지 줄이고, 그래도 넘치면 말줄임표로 자르고 마우스를 올리면 전체를 보여 준다
	val, size := u.translate(vals[cur]), 14.0
	room := mid.W - 10*u.Sc
	for size > 12 {
		if tw, _ := u.measureRaw(val, size, true); tw <= room {
			break
		}
		size--
	}
	shown := val
	if tw, _ := u.measureRaw(val, size, true); tw > room {
		shown = u.clip(vals[cur], room, size, true)
		if u.hover(mid) {
			u.tooltip = append(u.tooltip[:0], vals[cur])
		}
	}
	u.textRaw(dst, shown, mid.X+mid.W/2, mid.Y+r.H*0.18+(14-size)*0.5*u.Sc, size, colText, alignCenter, true)
	if u.clicked(mid) {
		cur = (cur + 1) % len(vals)
	}
	b2 := rect{mid.X + mid.W + 2, r.Y, r.H, r.H}
	if u.button(dst, b2, "▶", true) {
		cur = (cur + 1) % len(vals)
	}
	return cur
}

func (u *UI) resIcon(dst *ebiten.Image, k int, x, y, s float64) {
	cx, cy := float32(x+s/2), float32(y+s/2)
	r := float32(s * 0.42)
	switch k {
	case 0:
		vector.FillCircle(dst, cx, cy, r, color.NRGBA{190, 60, 50, 255}, true)
		vector.FillCircle(dst, cx-r*0.3, cy-r*0.3, r*0.35, color.NRGBA{240, 140, 120, 255}, true)
		vector.StrokeLine(dst, cx+r*0.4, cy+r*0.4, cx+r*1.1, cy+r*1.1, float32(s*0.12), color.NRGBA{240, 230, 210, 255}, true)
	case 1:
		vector.FillCircle(dst, cx-r*0.25, cy+r*0.2, r*0.62, color.NRGBA{58, 52, 48, 255}, true)
		vector.FillCircle(dst, cx+r*0.35, cy+r*0.3, r*0.48, color.NRGBA{84, 76, 70, 255}, true)
		vector.FillCircle(dst, cx+r*0.25, cy-r*0.45, r*0.42, color.NRGBA{90, 160, 70, 255}, true)
	case 2:
		vector.FillCircle(dst, cx, cy, r*0.95, color.NRGBA{80, 160, 255, 60}, true)
		var p vector.Path
		p.MoveTo(cx, cy-r)
		p.LineTo(cx+r*0.55, cy)
		p.LineTo(cx, cy+r)
		p.LineTo(cx-r*0.55, cy)
		p.Close()
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(color.NRGBA{120, 200, 255, 255})
		vector.FillPath(dst, &p, nil, op)
		vector.StrokeLine(dst, cx, cy-r*0.8, cx, cy+r*0.8, 1, color.NRGBA{230, 250, 255, 255}, true)
	case 3:
		vector.FillRect(dst, cx-r, cy-r*0.3, r*1.3, r*1.1, color.NRGBA{120, 112, 104, 255}, true)
		vector.FillRect(dst, cx-r*0.2, cy-r*0.8, r*1.2, r*0.9, color.NRGBA{150, 140, 128, 255}, true)
		vector.StrokeLine(dst, cx-r*0.8, cy+r*0.2, cx+r*0.6, cy-r*0.3, float32(s*0.08), color.NRGBA{220, 190, 120, 255}, true)
	case 4:
		vector.FillCircle(dst, cx, cy-r*0.45, r*0.38, color.NRGBA{230, 210, 180, 255}, true)
		vector.FillRect(dst, cx-r*0.55, cy, r*1.1, r*0.9, color.NRGBA{90, 120, 200, 255}, true)
	}
}

func (u *UI) costLine(dst *ebiten.Image, c Cost, x, y float64, p *Player) float64 {
	a := c.Arr()
	s := 16 * u.Sc
	for k := 0; k < 4; k++ {
		if a[k] <= 0 {
			continue
		}
		if tacIcons {
			u.tacResIcon(dst, [4]int{0, 0, 1, 2}[k], x, y, s)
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

type iconKey struct {
	k    uint8
	id   int
	civ  int
	col  int
	size int
}

var uiNoIcons bool

func (u *UI) unitIcon(id int, civ *CivData, col int, size float64) *ebiten.Image {
	if uiNoIcons {
		return nil
	}
	k := iconKey{0, id, civ.Index, col, int(size)}
	if im, ok := u.icons[k]; ok {
		return im
	}
	un := GD.Units[id]
	if im := modUnitIcon(un, size); im != nil { // a user mod's portrait or sprite (m735_mods_gfx.go)
		u.icons[k] = im
		return im
	}
	m := unitMesh(un, civ, playerColors[col%len(playerColors)], 0.55, 0, 0)
	return u.meshIcon(k, m, size, playerColors[col%len(playerColors)])
}

func (u *UI) bldIcon(bk BKind, civ *CivData, col, age int, size float64) *ebiten.Image {
	if uiNoIcons {
		return nil
	}
	k := iconKey{1, int(bk)*10 + age, civ.Index, col, int(size)}
	if im, ok := u.icons[k]; ok {
		return im
	}
	m := buildingMesh(bk, civ, playerColors[col%len(playerColors)], age)
	return u.meshIcon(k, m, size, RGB{0.35, 0.3, 0.22})
}

func (u *UI) natIcon(nk NatKind, size float64) *ebiten.Image {
	k := iconKey{3, int(nk), 0, 0, int(size)}
	if im, ok := u.icons[k]; ok {
		return im
	}
	var m *Mesh
	if nk == NTree {
		m = treeMesh(0, 0)
	} else {
		m = natMesh(nk, 0)
	}
	return u.meshIcon(k, m, size, RGB{0.3, 0.36, 0.2})
}

func (u *UI) meshIcon(k iconKey, m *Mesh, size float64, bg RGB) *ebiten.Image {
	sz := int(size)
	im := ebiten.NewImage(sz, sz)

	for y := 0; y < sz; y++ {
		f := 1.1 - float64(y)/float64(sz)*0.5
		vector.FillRect(im, 0, float32(y), float32(sz), 1, rgba(bg.Scale(f*0.8), 255), false)
	}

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

	vector.StrokeRect(im, 0.5, 0.5, float32(sz)-1, float32(sz)-1, 1, color.NRGBA{0, 0, 0, 200}, false)
	u.icons[k] = im
	return im
}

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

		sz := 11.0
		for _, w := range strings.Fields(u.translate(label)) {
			for sz > 8 {
				if tw, _ := u.measureRaw(w, sz, true); tw <= r.W-6*u.Sc {
					break
				}
				sz -= 0.5
			}
		}
		lines := u.wrap(label, r.W-6*u.Sc, sz)
		if len(lines) > 3 {
			lines = lines[:3]
		}
		lh := sz * 1.27 * u.Sc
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
	if uiNoIcons {
		return nil
	}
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

	c := float32(sz) / 2
	vector.FillCircle(im, c, c, c*0.78, color.NRGBA{0, 0, 0, 60}, true)
	vector.StrokeCircle(im, c, c, c*0.78, float32(size*0.035), color.NRGBA{220, 190, 110, 160}, true)
	gl, tier := glyphFor(id, b)
	drawGlyph(im, gl, tier, size, u)
	u.icons[k] = im
	return im
}

// takeWheel: 지난 그리기 뒤로 모인 휠 값을 한 번만 꺼낸다. Draw 안에서 ebiten.Wheel()을 직접 읽으면
// 브라우저에서 그리기와 틱이 어긋날 때 휠 입력이 사라져 도움말·목록이 넘어가지 않았다.
func (u *UI) takeWheel() float64 {
	w := u.wheelY
	u.wheelY = 0
	return w
}
