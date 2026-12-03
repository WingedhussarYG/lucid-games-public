package main

import (
	"sync"
)

var (
	dmLite   int
	dmLiteMu sync.RWMutex
)
