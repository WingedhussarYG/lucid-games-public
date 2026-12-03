package main

import (
	"github.com/hajimehoshi/ebiten/v2"
)

func windowTitle() string {
	if curLang == "ko" {
		return gameTitle
	}
	if t := tr("충돌하는 세계"); t != "The Colliding Worlds" {
		return t + " (The Colliding Worlds)"
	}
	return "The Colliding Worlds"
}

func (a *App) drawLangScene(dst *ebiten.Image) {
	u := &a.ui
	w, hh := 460*u.Sc, (130+float64(len(langs))*56)*u.Sc
	r := rect{(float64(u.W) - w) / 2, (float64(u.H) - hh) / 2, w, hh}
	u.panel(dst, r)
	u.textB(dst, "언어 · Language", r.X+r.W/2, r.Y+20*u.Sc, 22, colGold, alignCenter)
	y := r.Y + 66*u.Sc
	bw, bh := r.W-80*u.Sc, 46*u.Sc
	for _, l := range langs {
		label := l.Name
		if l.Code == curLang {
			label = "▶ " + label + " ◀"
		}
		if u.buttonX(dst, rect{r.X + 40*u.Sc, y, bw, bh}, label, true) && l.Code != curLang {
			setLang(l.Code)
			a.cfg.Lang = curLang
			a.cfg.save()
			ebiten.SetWindowTitle(windowTitle())
		}
		y += bh + 10*u.Sc
	}
	if u.button(dst, rect{r.X + (r.W-200*u.Sc)/2, r.Y + r.H - 58*u.Sc, 200 * u.Sc, 44 * u.Sc}, "뒤로", true) {
		a.scene = sMenu
	}
}
