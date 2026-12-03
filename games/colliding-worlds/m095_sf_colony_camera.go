package main

import "math"

const colonyZoomMax = 4.0 * colonySide / colonyLegacySide
const colonyZoomStart = 1.0

func colonyZoom(z float64) float64 {
	if math.IsNaN(z) || math.IsInf(z, 0) {
		return 1
	}
	return math.Max(1, math.Min(colonyZoomMax, z))
}

func colonyPan(w, h int, zoom, x, y float64) (float64, float64) {
	z := colonyZoom(zoom) - 1
	if math.IsNaN(x) || math.IsInf(x, 0) {
		x = 0
	}
	if math.IsNaN(y) || math.IsInf(y, 0) {
		y = 0
	}
	return math.Max(-z*float64(w)/2, math.Min(z*float64(w)/2, x)),
		math.Max(-z*float64(h)/2, math.Min(z*float64(h)/2, y))
}

func colonyProjectionFor(n, w, h int, zoom float64) colonyProjection {
	return colonyCameraProjection(n, w, h, zoom, 0, 0)
}

func colonyCameraProjection(n, w, h int, zoom, panX, panY float64) colonyProjection {
	if n < 1 {
		n = colonySide
	}
	const pad = 12.0
	headroom := 3.0 * isoZ / isoHX
	hx := math.Max(.01, math.Min((float64(w)-2*pad)/(2*float64(n)), (float64(h)-2*pad)/(float64(n)+headroom)))
	oy := (float64(h)-(float64(n)+headroom)*hx)/2 + headroom*hx
	z := colonyZoom(zoom)
	panX, panY = colonyPan(w, h, z, panX, panY)
	return colonyProjection{hx: hx * z, hy: hx * .5 * z, ox: float64(w)/2 + panX,
		oy: float64(h)/2 + (oy-float64(h)/2)*z + panY, n: n}
}

func colonyViewport(u *UI) rect {
	panelW := math.Max(310*u.Sc, float64(u.W)*.29)
	return rect{10 * u.Sc, 106 * u.Sc, float64(u.W) - panelW - 30*u.Sc, float64(u.H) - 206*u.Sc}
}

func (c *colonyUI) zoomAt(w, h int, zoom, x, y float64) {
	old, next := colonyZoom(c.Zoom), colonyZoom(zoom)
	x, y = x-float64(w)/2, y-float64(h)/2
	c.PanX, c.PanY = (c.PanX-x)*next/old+x, (c.PanY-y)*next/old+y
	c.Zoom = next
	c.PanX, c.PanY = colonyPan(w, h, next, c.PanX, c.PanY)
}
