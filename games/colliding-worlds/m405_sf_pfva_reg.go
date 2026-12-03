package main

import (
	"sync"
)

type digeFitK struct {
	s   float64
	off V3
}

var (
	digeFitMu    sync.Mutex
	digeFitCache = map[string]digeFitK{}
)

var digeFwbFactions = []string{"fva_warlords", "fva_nightwood", "fva_infernal"}
