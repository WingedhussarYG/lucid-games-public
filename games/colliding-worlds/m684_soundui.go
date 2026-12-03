package main

import (
	"fmt"
	"math"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
)

var volNames = func() []string {
	var out []string
	for i := 0; i <= 10; i++ {
		out = append(out, fmt.Sprintf("%d%%", i*10))
	}
	return out
}()

func (a *App) settingsOpts(dst *ebiten.Image, x, y, w float64) float64 {
	u := &a.ui
	c := &a.cfg
	sh := 34 * u.Sc
	gap := sh + 12*u.Sc
	oldScale := c.UIScale
	old := [4]int{c.MusicVol, c.SfxVol, c.VoiceVol, boolInt(c.Mute)}
	c.MusicVol = u.spinner(dst, rect{x, y, w, sh}, "배경음악", volNames, clampi(c.MusicVol, 0, 10))
	c.SfxVol = u.spinner(dst, rect{x, y + gap, w, sh}, "효과음", volNames, clampi(c.SfxVol, 0, 10))
	c.VoiceVol = u.spinner(dst, rect{x, y + 2*gap, w, sh}, "유닛 대사", volNames, clampi(c.VoiceVol, 0, 10))
	c.Mute = u.spinner(dst, rect{x, y + 3*gap, w, sh}, "소리", []string{"켜짐", "모두 끔"}, boolInt(c.Mute)) == 1
	uis, uiNames := uiScaleOptions(c.UIScale)
	c.UIScale = uis[u.spinner(dst, rect{x, y + 4*gap, w, sh}, "화면 글자 크기", uiNames, indexOf(uis, c.UIScale))]
	if oldScale != c.UIScale || old != [4]int{c.MusicVol, c.SfxVol, c.VoiceVol, boolInt(c.Mute)} {
		if snd != nil {
			snd.setVol(c)
		}
		c.save()
	}
	h := 5 * gap
	if snd == nil {
		u.text(dst, "소리 장치를 찾지 못해 소리가 꺼져 있습니다.", x, y+h, 13, colTextDim, alignLeft)
		h += 24 * u.Sc
	}
	return h
}

func uiScaleOptions(current float64) ([]float64, []string) {
	values := []float64{0.8, 0.9, 1, defaultUIScale, 1.15, 1.3, 1.5}
	found := false
	for _, value := range values {
		if value == current {
			found = true
		}
	}
	if !found && current > 0 && !math.IsNaN(current) && !math.IsInf(current, 0) {
		values = append(values, current)
		sort.Float64s(values)
	}
	names := make([]string, len(values))
	for i, value := range values {
		names[i] = fmt.Sprintf("%d%%", int(math.Round(value*100)))
	}
	return values, names
}

func (a *App) drawSoundScene(dst *ebiten.Image) {
	u := &a.ui
	w, hh := 520*u.Sc, 500*u.Sc
	r := rect{(float64(u.W) - w) / 2, (float64(u.H) - hh) / 2, w, hh}
	u.panel(dst, r)
	u.textB(dst, "설정", r.X+r.W/2, r.Y+20*u.Sc, 22, colGold, alignCenter)
	y := r.Y + 70*u.Sc
	y += a.settingsOpts(dst, r.X+30*u.Sc, y, r.W-60*u.Sc)
	u.text(dst, "효과음·대사·음악은 모두 실행 중에 합성합니다(소리 파일 없음).", r.X+30*u.Sc, y+4*u.Sc, 12, colTextDim, alignLeft)
	bw, bh := 200*u.Sc, 46*u.Sc
	if u.button(dst, rect{r.X + (r.W-bw)/2, r.Y + r.H - bh - 20*u.Sc, bw, bh}, "뒤로", true) {
		a.scene = sMenu
	}
}

func (h *HUD) drawSoundPanel(dst *ebiten.Image, u *UI) {
	r := h.centerPanel(dst, u, 520, 400)
	u.textB(dst, "설정", r.X+r.W/2, r.Y+18*u.Sc, 20, colGold, alignCenter)
	h.app.settingsOpts(dst, r.X+24*u.Sc, r.Y+60*u.Sc, r.W-48*u.Sc)
	bw, bh := 180*u.Sc, 42*u.Sc
	if u.button(dst, rect{r.X + (r.W-bw)/2, r.Y + r.H - bh - 16*u.Sc, bw, bh}, "닫기", true) {
		h.sndOn = false
		h.menuOn = true
	}
}

func (h *HUD) selSound() {
	if snd == nil {
		return
	}
	g := h.g
	for _, e := range h.sel {
		if e.Owner != g.Human || e.Dead {
			continue
		}
		sx, _ := h.r.ToScreen(e.CX(), e.CY(), 0)
		pan := (sx/float64(max(1, h.r.W))*2 - 1) * 0.5
		if e.T == EUnit {
			snd.unitVoice(e, g.P[e.Owner].Civ.Key, 0, 0.85, pan)
		} else if e.T == EBuilding && e.Built {
			snd.fx(bldSelSnd(e.BK), 0.6, pan)
		}
		return
	}
}

func (h *HUD) cmdSound(units []*Ent) {
	if snd == nil || len(units) == 0 {
		return
	}
	e := units[0]
	line := 1
	if e.Ord == OAttack || e.Ord == OConvert {
		line = 2
	}
	sx, _ := h.r.ToScreen(e.CX(), e.CY(), 0)
	pan := (sx/float64(max(1, h.r.W))*2 - 1) * 0.5
	snd.unitVoice(e, h.g.P[e.Owner].Civ.Key, line, 0.85, pan)
}

func (h *HUD) drawGuidePanel(dst *ebiten.Image, u *UI) {
	m := h.g.S.Campaign
	r := h.centerPanel(dst, u, 640, 520)
	u.textB(dst, "임무 공략 — "+m.Title, r.X+r.W/2, r.Y+18*u.Sc, 19, colGold, alignCenter)
	y := r.Y + 58*u.Sc
	tw := r.W - 48*u.Sc
	for _, b := range m.Guide {
		for i, l := range u.wrap("· "+b, tw, 14) {
			if i > 0 {
				l = "  " + l
			}
			u.text(dst, l, r.X+24*u.Sc, y, 14, colText, alignLeft)
			y += 22 * u.Sc
		}
		y += 6 * u.Sc
	}
	bw, bh := 180*u.Sc, 42*u.Sc
	if u.button(dst, rect{r.X + (r.W-bw)/2, r.Y + r.H - bh - 16*u.Sc, bw, bh}, "닫기", true) {
		h.guideOn = false
	}
}
