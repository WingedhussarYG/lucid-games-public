package main

import (
	"sync"
)

var v21KdauxFitOnce sync.Once
var v21KdauxFits map[string]V3
