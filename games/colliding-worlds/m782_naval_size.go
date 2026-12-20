package main

import (
	"math"
	"sync"
)

// Work only on the final display meshes. Keep simulation sizes, land traders,
// air units built at a dock, and the existing public models untouched.
func publicShipDimensions(s *SFUnit) (V3, bool) {
	if s == nil || s.U == nil || s.U.Fly || s.Fly || s.f == nil {
		return V3{}, false
	}
	// A few amphibious vessels are classed as vehicles, including a transport
	// built away from the dock. The gameplay role identifies them.
	if !(s.Role >= RNavalLight && s.Role <= RFisher || s.Role == RTrader && s.Bld == BDock) {
		return V3{}, false
	}
	if dim, ok := restoredHullExtents[s.Key]; ok {
		return dim, true
	}
	dim, ok := publicForms[publicFormKey{'u', s.ID, 0}]
	return dim.extent, ok
}

type shipFitKey struct {
	id   int
	pack *bakedUnit
}

type shipFit struct {
	scale, lo, hi V3
}

var shipFits sync.Map // shipFitKey -> shipFit; fallback and loaded models have different geometry

func maritimeFactors(m *Mesh, target V3) V3 {
	lo, hi := meshBounds(m)
	return hullFactors(hi.Sub(lo), target)
}

func hullFactors(d, target V3) V3 {
	if d.X <= 0 || d.Y <= 0 || d.Z <= 0 {
		return v3(1, 1, 1)
	}
	factor := func(want, have float64) float64 {
		if math.Abs(want-have) <= .0000051 {
			return 1
		} // dimensions stored to five decimals
		return want / have
	}
	return v3(factor(target.X, d.X), factor(target.Y, d.Y), factor(target.Z, d.Z))
}

// Fit once in the neutral pose, after concept/period/other model selection
// and before facing rotation. A moving animation must not resize the hull.
func publicShipMesh(u *UnitData, civ *CivData, pc RGB, dir float64, anim, frame int, dim V3) *Mesh {
	key := shipFitKey{u.ID, bakedLookup(u.ID)}
	m := factionUnitMesh(u, civ, pc, 0, anim, frame)
	cached, ok := shipFits.Load(key)
	if !ok {
		neutral := m
		if anim != 0 || frame != 0 {
			neutral = factionUnitMesh(u, civ, pc, 0, 0, 0)
		}
		lo, hi := meshBounds(neutral)
		fit := shipFit{hullFactors(hi.Sub(lo), dim), lo, hi}
		cached, _ = shipFits.LoadOrStore(key, fit)
	}
	fit := cached.(shipFit)
	publicDeckVolume(m, sfUnitByID[u.ID], pc, fit.lo, fit.hi)
	m.Transform(func(p V3) V3 { return rotZ(publicScalePoint(p, fit.scale), dir) })
	return m
}

func publicDockDimensions(fid, age int) (V3, bool) {
	if age >= 0 && age < 3 {
		ages, ok := publicDockAges[fid]
		return ages[age], ok
	}
	dim, ok := publicForms[publicFormKey{'b', fid, int(BDock)}]
	return dim.extent, ok && age == 3
}

// Fit the complete pier, including its facade and roof details, about the
// same waterline. Building footprint and placement remain in tile units.
func publicFitDock(m *Mesh, dim V3) {
	scale := maritimeFactors(m, dim)
	if scale != v3(1, 1, 1) {
		m.Transform(func(p V3) V3 { return publicScalePoint(p, scale) })
	}
}
