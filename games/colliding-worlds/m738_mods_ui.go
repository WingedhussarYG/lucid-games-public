package main

// User mod marks in the interface (m734_mods.go): the "Modded" badge, the notice for a save whose mods are off, and
// the abilities a mod gave a unit. Text goes through tr like every other string (modUIText adds the translations).

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func modBadgeText() string {
	if n := len(activeMods()); n > 0 {
		return fmt.Sprintf("모드 적용 (%d)", n)
	}
	return ""
}

// drawModBadge draws the badge with its right or left edge at x (al) and returns its rectangle.
func drawModBadge(dst *ebiten.Image, u *UI, x, y float64, al align) rect {
	s := modBadgeText()
	if s == "" {
		return rect{}
	}
	w, _ := u.measure(s, 13, true)
	r := rect{x, y, w + 16*u.Sc, 22 * u.Sc}
	if al == alignRight {
		r.X = x - r.W
	}
	vector.FillRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), color.NRGBA{70, 40, 110, 230}, false)
	vector.StrokeRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), 1, color.NRGBA{200, 170, 255, 255}, false)
	u.textB(dst, s, r.X+8*u.Sc, r.Y+3*u.Sc, 13, color.NRGBA{240, 230, 255, 255}, alignLeft)
	return r
}

func modTooltip() []string {
	var out []string
	for _, m := range activeMods() {
		out = append(out, m.Name+" "+m.Version)
	}
	if modRT != nil && len(modRT.rejected) > 0 {
		out = append(out, fmt.Sprintf("모드를 불러오지 못했습니다: %s", strings.Join(modRT.rejected, ", ")))
	}
	return out
}

// menus: bottom-left corner
func (a *App) drawModMenuBadge(dst *ebiten.Image) {
	u := &a.ui
	r := drawModBadge(dst, u, 12*u.Sc, float64(u.H)-34*u.Sc, alignLeft)
	if r.W > 0 && u.hover(r) {
		u.tooltip = append(u.tooltip[:0], modTooltip()...)
	}
}

// game: badge under the top bar on the left; the notice of a save loaded without its mods across the top
// (until it is clicked, or for 40 seconds).
func (h *HUD) drawModInfo(dst *ebiten.Image, u *UI) {
	if r := drawModBadge(dst, u, 12*u.Sc, 40*u.Sc, alignLeft); r.W > 0 {
		if u.hover(r) {
			u.tooltip = append(u.tooltip[:0], modTooltip()...)
		}
	}
	g := h.g
	if g.ModNotice == "" || h.modNoticeOff {
		return
	}
	if h.modNoticeT == 0 {
		h.modNoticeT = h.clock + 40
	}
	if h.clock > h.modNoticeT {
		h.modNoticeOff = true
		return
	}
	w := min(float64(u.W)*0.7, 900*u.Sc)
	lines := u.wrap(g.ModNotice, w-24*u.Sc, 15)
	r := rect{(float64(u.W) - w) / 2, 74 * u.Sc, w, float64(len(lines))*22*u.Sc + 18*u.Sc}
	vector.FillRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), color.NRGBA{40, 28, 10, 235}, false)
	vector.StrokeRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), 1.5, color.NRGBA{240, 208, 112, 255}, false)
	for i, l := range lines {
		u.textRaw(dst, l, r.X+12*u.Sc, r.Y+9*u.Sc+float64(i)*22*u.Sc, 15, color.NRGBA{240, 208, 112, 255}, alignLeft, false)
	}
	if u.clicked(r) {
		h.modNoticeOff = true
	}
}

// drawModAbilities: the abilities a mod gave this unit, after x on the unit panel (icons, then the names).
func drawModAbilities(dst *ebiten.Image, u *UI, un *UnitData, x, y float64) {
	names, icons := modUnitAbilities(un)
	if len(names) == 0 {
		return
	}
	sz := 18 * u.Sc
	for _, ic := range icons {
		if im := modPicture(ic, 36); im != nil {
			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			op.GeoM.Scale(sz/36, sz/36)
			op.GeoM.Translate(x, y-1*u.Sc)
			dst.DrawImage(im, op)
			x += sz + 4*u.Sc
		}
	}
	tn := make([]string, len(names))
	for i, n := range names {
		tn[i] = u.translate(n)
	}
	u.text(dst, fmt.Sprintf("능력: %s", strings.Join(tn, ", ")), x, y, 13, colGold, alignLeft)
}

// modAbilityPicture: the command card picture of an ability a mod gave an icon (nil: the game draws its label only)
func modAbilityPicture(a *SFAbility, size float64) *ebiten.Image {
	if ic := modAbilityIcon(a); ic != "" {
		return modPicture(ic, size)
	}
	return nil
}
