package main

import (
	"sync"
)

type pw3Shell struct {
	F          Frame
	HX, HY, H  float64
	Roof       int
	EO, EZ, RZ float64
	RL         float64
	Slope      float64
	NoWin      bool
	RC         V3
	R          float64
	Sty        int
	Col        RGB
	Pyr        float64
}

type pw3Plan struct {
	n, n0 int
	dens  float64
}

var pw3Skip = map[string]bool{"fhb_seonhwan/" + "17": true}

var (
	pw3Mu    sync.Mutex
	pw3Plans = map[string]pw3Plan{}
	pw3Off   bool
)
