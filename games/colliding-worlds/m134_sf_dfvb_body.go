package main

import (
	"sync"
)

var dwcbBone = hexc(0xd8d0b4)

var dwcbSlot struct {
	sync.Mutex
	m *Mesh
	b *DtBody
}
