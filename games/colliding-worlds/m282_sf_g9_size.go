package main

import (
	"math"
	"os"
)

const (
	g9RadMin    = 0.2
	g9RadRef    = 0.3
	g9RadExp    = 0.75
	g9RadMaxG   = 1.6
	g9RadMaxAir = 1.2
)

var g9RadByUID = map[int]float64{}

func g9InitRadii() {
	m := make(map[int]float64, len(sfUnitByID))
	if os.Getenv("CW_SASEDO") != "" {
		g9RadByUID = m
		return
	}
	for id, su := range sfUnitByID {
		if su != nil && su.U != nil {
			m[id] = g9RadiusOf(su)
		}
	}
	g9RadByUID = m
}

func g9FootOf(su *SFUnit) float64 {
	if ref := hwacSpecRef(su); ref != nil {
		su = ref
	}
	if v := g9FootTab[su.Key]; v > 0 {
		return float64(v)
	}
	k := 0.55
	switch {
	case su.U != nil && su.U.Fly:
		k = 0.9
	case su.Key == "sn_bt_naval" || su.Key == "sn_fed_naval" || su.Key == "sn_nz_naval":
		// Changing these three boats to water pathing must preserve their .33 contact radius.
		k = 0.75
	case su.U != nil && su.U.Cat == "ship":
		k = 0.6
	case su.U != nil && (su.U.Cat == "vehicle" || su.U.Cat == "siege" || su.U.Cat == "cavalry" || su.U.Cat == "horsearcher"):
		k = 0.75
	}
	h := su.H
	if h <= 0 {
		h = 1
	}
	return h * sfH * k
}

func g9RadiusOf(su *SFUnit) float64 {
	rv := g9FootOf(su) * sfV21CollisionSize(su) / 2
	r := g9RadMin * math.Pow(math.Max(rv, 0.01)/g9RadRef, g9RadExp)
	mx := g9RadMaxG
	if su.U != nil && su.U.Fly {
		mx = g9RadMaxAir
	}
	r = math.Max(g9RadMin, math.Min(mx, r))
	limit := mx * publicMirAirScale(su)
	if publicUmarBig(su) {
		r *= publicUmarHit
		limit *= publicUmarHit
	}
	// Mir air and the realism table (m759) grow the ring with the drawing, under the same caps
	return math.Min(limit, r*publicMirAirScale(su)*publicRealismScale(su))
}

func g9UnitRadius(e *Ent) (float64, bool) {
	r, ok := g9RadByUID[e.U.ID]
	return r, ok
}

func g9BoundR(e *Ent) float64 {
	if e.U != nil {
		if r, ok := g9RadByUID[e.U.ID]; ok {
			return r
		}
	}
	return 0.2
}
