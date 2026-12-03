package main

import (
	"math/rand"
	"os"
	"strconv"
)

func (a *App) gxmShot() {
	gx := a.gx
	if gx == nil || len(gx.Planets) == 0 {
		return
	}
	if os.Getenv("SHOT_GXOWN") != "" {
		r := rand.New(rand.NewSource(9))
		for pi := range gx.Planets {
			pl := &gx.Planets[pi]
			f := r.Intn(len(gx.Fac))
			for ri := range pl.Regions {
				g := &pl.Regions[ri]
				if g.Owner < 0 && r.Float64() < .6 {
					g.Owner = f
					if r.Float64() < .3 {
						g.Owner = r.Intn(len(gx.Fac))
					}
				}
			}
		}
	}
	if v := os.Getenv("SHOT_GXSEL"); v != "" {
		sel := -1
		if n, err := strconv.Atoi(v); err == nil && n >= 0 && n < len(gx.Planets) {
			sel = n
		}
		for i, p := range gx.Planets {
			if sel < 0 && (p.Name == v || p.Env == v) {
				sel = i
			}
		}
		if sel >= 0 {
			gx.SelP, gx.SelR = sel, 0
		}
	}
	if env := os.Getenv("SHOT_GXENV"); env != "" && sfPlanetByKey[env] != nil && gx.SelP >= 0 {
		gx.Planets[gx.SelP].Env = env
	}
	if n, err := strconv.Atoi(os.Getenv("SHOT_GXREG")); err == nil && gx.SelP >= 0 && n >= -1 && n < len(gx.Planets[gx.SelP].Regions) {
		gx.SelR = n
	}
	if os.Getenv("SHOT_GXLEGACY") != "" {
		gx.Colony = nil
	}
	a.gxu.gxm.shaderOff = os.Getenv("SHOT_GXNOSHADER") != ""
}
