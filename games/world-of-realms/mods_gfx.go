package main

// User mod graphics (mods.go): unit sprite sheets, portraits, faction emblems and ability icons.
// The pixels come from the launcher's /__lucid_mods/ images, decoded by game/index.html. A new unit without a
// sprite sheet uses the 3D model of the unit it is based on (unitMesh → modAddedUnit).

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"
)

// modSpriteScale: screen size (logical px at zoom 1) of one sprite-sheet pixel. A 64 px tall frame is about as
// tall as a soldier model.
const modSpriteScale = 0.625

type modFrameKey struct {
	unit, frame, zb int
}

var (
	modImgCache   = map[string]*ebiten.Image{}
	modFrameCache = map[modFrameKey]*Sprite{}
)

func modGfxReset() {
	modImgCache = map[string]*ebiten.Image{}
	modFrameCache = map[modFrameKey]*Sprite{}
	modPicCache = map[[2]any]*ebiten.Image{}
}

// modFrameRect: where frame f is on a sheet of w×h pixels. Frames run left to right, then on to the next row.
func modFrameRect(sp *modSprite, w, h, f int) (image.Rectangle, bool) {
	fw, fh := int(sp.FrameWidth), int(sp.FrameHeight)
	if fw <= 0 || fh <= 0 || fw > w || fh > h {
		return image.Rectangle{}, false
	}
	cols, rows := w/fw, h/fh
	n := min(int(sp.Frames), cols*rows)
	if n <= 0 {
		return image.Rectangle{}, false
	}
	f = ((f % n) + n) % n
	x, y := (f%cols)*fw, (f/cols)*fh
	return image.Rect(x, y, x+fw, y+fh), true
}

// modSpriteFrame: the frame to show for a unit: still frame 0 when idle, the sheet played at fps while it moves or works.
func modSpriteFrame(sp *modSprite, e *Ent) int {
	if e.Anim == 0 || sp.Frames <= 1 {
		return 0
	}
	return int(e.AnimT*sp.FPS) % int(sp.Frames)
}

func modEbitenImage(url string) *ebiten.Image {
	if modRT == nil || url == "" {
		return nil
	}
	if im, ok := modImgCache[url]; ok {
		return im
	}
	src := modRT.images[url]
	if src == nil {
		modImgCache[url] = nil
		return nil
	}
	im := ebiten.NewImageFromImage(&image.NRGBA{Pix: src.Pix, Stride: src.W * 4, Rect: image.Rect(0, 0, src.W, src.H)})
	modImgCache[url] = im
	return im
}

func modUnitSprite(u *UnitData) *modSprite {
	if modRT == nil || u == nil {
		return nil
	}
	if info := modRT.units[u.ID]; info != nil && info.sprite != nil && modRT.images[info.sprite.Image] != nil {
		return info.sprite
	}
	return nil
}

// modUnitSpriteFor: the sprite of a mod unit with a sprite sheet at zoom step zb, and whether to mirror it
// (sheets face right; a unit walking to the left of the screen is mirrored). ok=false: draw the 3D model.
func (r *Renderer) modUnitSpriteFor(e *Ent, zb int) (*Sprite, bool, bool) {
	sp := modUnitSprite(e.U)
	if sp == nil {
		return nil, false, false
	}
	f := modSpriteFrame(sp, e)
	mir := math.Cos(e.Dir)-math.Sin(e.Dir) < 0
	k := modFrameKey{e.U.ID, f, zb}
	if s, ok := modFrameCache[k]; ok {
		return s, mir, s != nil
	}
	sheet := modEbitenImage(sp.Image)
	src := modRT.images[sp.Image]
	rc, ok := modFrameRect(sp, src.W, src.H, f)
	if sheet == nil || !ok {
		modFrameCache[k] = nil
		return nil, false, false
	}
	sc := modSpriteScale * zoomBuckets[zb]
	w, h := max(1, int(math.Ceil(float64(rc.Dx())*sc))), max(1, int(math.Ceil(float64(rc.Dy())*sc)))
	im := ebiten.NewImage(w, h)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(float64(w)/float64(rc.Dx()), float64(h)/float64(rc.Dy()))
	im.DrawImage(sheet.SubImage(rc).(*ebiten.Image), op)
	s := &Sprite{Img: im, AX: sp.AnchorX * float64(w), AY: sp.AnchorY * float64(h), W: w, H: h}
	modFrameCache[k] = s
	return s, mir, true
}

// modUnitIcon: the command-card / portrait picture of a mod unit: its portrait, else the first sprite frame.
// nil: use the 3D model as for any unit.
func modUnitIcon(u *UnitData, size float64) *ebiten.Image {
	if modRT == nil || u == nil {
		return nil
	}
	info := modRT.units[u.ID]
	if info == nil {
		return nil
	}
	var src *ebiten.Image
	var rc image.Rectangle
	if im := modEbitenImage(info.portrait); im != nil {
		src, rc = im, im.Bounds()
	} else if sp := modUnitSprite(u); sp != nil {
		img := modRT.images[sp.Image]
		r, ok := modFrameRect(sp, img.W, img.H, 0)
		if im := modEbitenImage(sp.Image); ok && im != nil {
			src, rc = im.SubImage(r).(*ebiten.Image), r
		}
	}
	if src == nil {
		return nil
	}
	return modFramedIcon(src, rc, size)
}

// modFramedIcon draws a mod picture into a square icon like the game's own (dark gradient, thin frame).
func modFramedIcon(src *ebiten.Image, rc image.Rectangle, size float64) *ebiten.Image {
	sz := max(8, int(size))
	im := ebiten.NewImage(sz, sz)
	bg := RGB{0.35, 0.3, 0.22}
	for y := 0; y < sz; y++ {
		f := 1.1 - float64(y)/float64(sz)*0.5
		vector.FillRect(im, 0, float32(y), float32(sz), 1, rgba(bg.Scale(f*0.8), 255), false)
	}
	sc := math.Min(float64(sz)*0.9/float64(rc.Dx()), float64(sz)*0.9/float64(rc.Dy()))
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(sc, sc)
	op.GeoM.Translate((float64(sz)-float64(rc.Dx())*sc)/2, (float64(sz)-float64(rc.Dy())*sc)/2)
	im.DrawImage(src, op)
	vector.StrokeRect(im, 0.5, 0.5, float32(sz)-1, float32(sz)-1, 1, color.NRGBA{0, 0, 0, 200}, false)
	return im
}

// modPicture: an emblem or icon of a mod, scaled into a square of the given size (cached by the caller's key).
var modPicCache = map[[2]any]*ebiten.Image{}

func modPicture(url string, size float64) *ebiten.Image {
	k := [2]any{url, int(size)}
	if im, ok := modPicCache[k]; ok {
		return im
	}
	src := modEbitenImage(url)
	if src == nil {
		return nil
	}
	im := modFramedIcon(src, src.Bounds(), size)
	modPicCache[k] = im
	return im
}
