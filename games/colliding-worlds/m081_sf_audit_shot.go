package main

import (
	"os"
	"strconv"
	"strings"
)

var shotTipOn = os.Getenv("SHOT_TIP")

func (a *App) shotTipAt() (float64, float64, bool) {
	if shotTipOn == "" || a.game == nil {
		return 0, 0, false
	}
	u, h := &a.ui, &a.ui.hud
	if len(h.sel) == 0 {
		return 0, 0, false
	}
	if pg, err := strconv.Atoi(os.Getenv("SHOT_PAGE")); err == nil && pg > 0 {
		h.cmdPageOf, h.cmdPage = [2]int{h.sel[0].ID, h.page}, pg-1
	}
	pos := -1
	if n, err := strconv.Atoi(shotTipOn); err == nil {
		pos = n
	} else {
		for _, c := range h.commands(u) {
			switch {
			case shotTipOn == "age" && strings.HasSuffix(c.Name, "로 발전"),
				shotTipOn == "next" && strings.HasPrefix(c.Name, "다음 쪽"),
				shotTipOn != "age" && shotTipOn != "next" && strings.Contains(c.Name, shotTipOn):
				pos = c.Pos
			}
			if pos >= 0 {
				break
			}
		}
	}
	if pos < 0 {
		return 0, 0, false
	}
	gr := h.gridRect(u)
	cell := 56 * u.Sc
	return gr.X + float64(pos%5)*(cell+1*u.Sc) + cell/2, gr.Y + float64(pos/5)*(cell+1*u.Sc) + cell/2, true
}
