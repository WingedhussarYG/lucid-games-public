package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

type colonyPointer struct {
	Active, Dragging             bool
	Button                       ebiten.MouseButton
	StartX, StartY, LastX, LastY float64
	Area                         rect
}

type colonyPointerInput struct {
	LeftPressed, LeftDown, MiddlePressed, MiddleDown bool
	Cancel                                           bool
}

func (c *colonyUI) updatePointer(u *UI, area rect, in colonyPointerInput) {
	p := &c.Pointer
	leftClick := func() bool { return u.clk.ok && u.clk.button == ebiten.MouseButtonLeft }
	if in.Cancel || p.Active && p.Area != area {
		if leftClick() && (p.Active || area.In(u.clk.x, u.clk.y)) {
			u.clk.ok = false
		}
		*p = colonyPointer{}
		return
	}
	if !p.Active && area.In(u.mx, u.my) && (in.LeftPressed || in.MiddlePressed) {
		button := ebiten.MouseButtonLeft
		if in.MiddlePressed {
			button = ebiten.MouseButtonMiddle
		}
		*p = colonyPointer{Active: true, Dragging: button == ebiten.MouseButtonMiddle,
			Button: button, StartX: u.mx, StartY: u.my, LastX: u.mx, LastY: u.my, Area: area}
	}
	if !p.Active {
		return
	}
	if leftClick() {
		u.clk.ok = false
	}
	if !p.Dragging && math.Hypot(u.mx-p.StartX, u.my-p.StartY) >= 6*math.Max(1, u.Sc) {
		p.Dragging = true
	}

	if p.Dragging {
		c.PanX += u.mx - p.LastX
		c.PanY += u.my - p.LastY
		c.PanX, c.PanY = colonyPan(int(area.W), int(area.H), c.Zoom, c.PanX, c.PanY)
		p.LastX, p.LastY = u.mx, u.my
	}
	down := in.LeftDown
	if p.Button == ebiten.MouseButtonMiddle {
		down = in.MiddleDown
	}
	if !down {
		if p.Button == ebiten.MouseButtonLeft && !p.Dragging && area.In(u.mx, u.my) {
			u.clk = click{p.StartX, p.StartY, ebiten.MouseButtonLeft, true}
		}
		*p = colonyPointer{}
	}
}
