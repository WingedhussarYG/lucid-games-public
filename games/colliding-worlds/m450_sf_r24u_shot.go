package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
)

func r24uShotWorld() (kind, count int, seed int64) {
	kind, count, seed = 3, 60, 42
	if v, e := strconv.Atoi(os.Getenv("SHOT_NUPAFI")); e == nil && v >= 0 && v < len(continentKinds) {
		kind = v
	}
	if v, e := strconv.Atoi(os.Getenv("SHOT_NUNEBO")); e == nil && v >= 36 && v <= 84 {
		count = v
	}
	if v, e := strconv.ParseInt(os.Getenv("SHOT_CSEED"), 10, 64); e == nil {
		seed = v
	}

	r24vForce = [3]int{0, 0, -1}
	fmt.Sscanf(os.Getenv("SHOT_NIKENA"), "%d,%d", &r24vForce[0], &r24vForce[1])
	if v, e := strconv.Atoi(os.Getenv("SHOT_ZUGE")); e == nil && v >= 0 {
		r24vForce[2] = v
	}
	if r24vForce[0] > 0 {
		kind = 0
	}
	return
}

func (a *App) r24uShotView() {
	r24uShotHome = os.Getenv("SHOT_KAGOKE") == "home"
	if os.Getenv("SHOT_KIZA") != "" && a.gx != nil && a.gx.Colony != nil && len(a.gx.Fac) > 2 {
		fs := a.gx.Colony.Factions
		fs[0].Relations[1], fs[1].Relations[0] = -1, -1
		fs[0].Relations[2], fs[2].Relations[0] = 2, 2
	}
}

func (a *App) r24uShotStep(v *r24uView) {
	if shotPath == "" {
		return
	}
	mr := v.mr
	switch os.Getenv("SHOT_KAGOKE") {
	case "wheel":
		if shotFrames >= 6 && shotFrames < 10 {
			v.wheelAt(mr.X+mr.W*.35, mr.Y+mr.H*.4, 1)
		}
	case "drag":
		if shotFrames >= 6 && shotFrames < 9 {
			v.wheelAt(mr.X+mr.W/2, mr.Y+mr.H/2, 1)
		} else if shotFrames >= 12 && shotFrames < 24 {
			v.panBy(-14, -8)
		}
	case "mini":
		if shotFrames == 8 {
			pendingClick = click{v.mini.X + v.mini.W*.8, v.mini.Y + v.mini.H*.3, ebiten.MouseButtonLeft, true}
		}
	case "foe":
		if shotFrames == 6 {
			v.focus(a.gx, 1)
		}
	case "ally":
		if shotFrames == 6 {
			v.focus(a.gx, 2)
		}
	case "all":
		if shotFrames == 6 {
			v.tz, v.tx, v.ty = 1, .5, .5
		}
	}
}
