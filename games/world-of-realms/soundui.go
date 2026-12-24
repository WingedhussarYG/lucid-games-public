package main

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
)

// 설정 화면(메인 메뉴·게임 메뉴 공용)

var volNames = func() []string {
	var out []string
	for i := 0; i <= 10; i++ {
		out = append(out, fmt.Sprintf("%d%%", i*10))
	}
	return out
}()

// soundOpts: 음량 선택기들. 바뀌면 바로 적용하고 저장한다. 차지한 높이를 돌려준다.
func (a *App) soundOpts(dst *ebiten.Image, x, y, w float64) float64 {
	u := &a.ui
	c := &a.cfg
	sh := 34 * u.Sc
	gap := sh + 12*u.Sc
	old := [4]int{c.MusicVol, c.SfxVol, c.VoiceVol, boolInt(c.Mute)}
	c.MusicVol = u.spinner(dst, rect{x, y, w, sh}, "배경음악", volNames, clampi(c.MusicVol, 0, 10))
	c.SfxVol = u.spinner(dst, rect{x, y + gap, w, sh}, "효과음", volNames, clampi(c.SfxVol, 0, 10))
	c.VoiceVol = u.spinner(dst, rect{x, y + 2*gap, w, sh}, "유닛 대사", volNames, clampi(c.VoiceVol, 0, 10))
	c.Mute = u.spinner(dst, rect{x, y + 3*gap, w, sh}, "소리", []string{"켜짐", "모두 끔"}, boolInt(c.Mute)) == 1
	if old != [4]int{c.MusicVol, c.SfxVol, c.VoiceVol, boolInt(c.Mute)} {
		if snd != nil {
			snd.setVol(c)
		}
		c.save()
	}
	h := 4 * gap
	values := []float64{.8, .9, 1, 1.14, 1.15, 1.3, 1.5}
	names := []string{"80%", "90%", "100%", "114%", "115%", "130%", "150%"}
	previous := c.UIScale
	c.UIScale = values[u.spinner(dst, rect{x, y + h, w, sh}, "화면 글자 크기", names, indexOf(values, c.UIScale))]
	if previous != c.UIScale {
		c.save()
	}
	h += gap
	if snd == nil {
		u.text(dst, "소리 장치를 찾지 못해 소리가 꺼져 있습니다.", x, y+h, 13, colTextDim, alignLeft)
		h += 24 * u.Sc
	}
	return h
}

func (a *App) drawSoundScene(dst *ebiten.Image) {
	u := &a.ui
	w, hh := 560*u.Sc, 490*u.Sc
	r := rect{(float64(u.W) - w) / 2, (float64(u.H) - hh) / 2, w, hh}
	u.panel(dst, r)
	u.textB(dst, "설정", r.X+r.W/2, r.Y+20*u.Sc, 22, colGold, alignCenter)
	y := r.Y + 70*u.Sc
	y += a.soundOpts(dst, r.X+30*u.Sc, y, r.W-60*u.Sc)
	bw, bh := 200*u.Sc, 46*u.Sc
	if u.button(dst, rect{r.X + (r.W-bw)/2, r.Y + r.H - bh - 20*u.Sc, bw, bh}, "뒤로", true) {
		a.scene = sMenu
	}
}

// drawSoundPanel: 게임 안 메뉴에서 여는 설정
func (h *HUD) drawSoundPanel(dst *ebiten.Image, u *UI) {
	r := h.centerPanel(dst, u, 520, 420)
	u.textB(dst, "설정", r.X+r.W/2, r.Y+18*u.Sc, 20, colGold, alignCenter)
	h.app.soundOpts(dst, r.X+24*u.Sc, r.Y+60*u.Sc, r.W-48*u.Sc)
	bw, bh := 180*u.Sc, 42*u.Sc
	if u.button(dst, rect{r.X + (r.W-bw)/2, r.Y + r.H - bh - 16*u.Sc, bw, bh}, "닫기", true) {
		h.sndOn = false
		h.menuOn = true
	}
}

// selSound: 고른 것에 맞는 소리(유닛은 대답, 건물은 그 건물 소리)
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

// cmdSound: 명령을 받은 유닛의 대답(공격이면 함성)
func (h *HUD) cmdSound(units []*Ent) {
	if snd == nil || len(units) == 0 {
		return
	}
	e := units[0]
	line := workLine(h.g, e)
	if e.Ord == OAttack || e.Ord == OConvert {
		line = 2
	}
	sx, _ := h.r.ToScreen(e.CX(), e.CY(), 0)
	pan := (sx/float64(max(1, h.r.W))*2 - 1) * 0.5
	snd.unitVoice(e, h.g.P[e.Owner].Civ.Key, line, 0.85, pan)
}

// drawGuidePanel: 게임 중에 보는 임무 공략
func (h *HUD) drawGuidePanel(dst *ebiten.Image, u *UI) {
	m := h.g.S.Campaign
	r := h.centerPanel(dst, u, 640, 520)
	u.textB(dst, Tf("임무 공략 — %s", m.Title), r.X+r.W/2, r.Y+18*u.Sc, 19, colGold, alignCenter)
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
