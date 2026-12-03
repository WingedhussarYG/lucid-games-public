package main

var pvReady bool

func pvEnsure() {
	if !pvReady {
		pvReady = true
		pvRegister()
	}
}

// portedBuilding draws the inherited detailed building set of a faction.
func portedBuilding(m *Mesh, k BKind, c *SFBCtx) bool {
	f := c.F
	if f == nil || !pvPorted[f.Key] {
		return false
	}
	pvEnsure()
	if hd := pvHDBld[f.Key]; hd != nil && hd(m, k, c) {
	} else if g6BldMesh(m, k, c) {
	} else if bm := pvBldMesh[f.Key]; bm != nil && bm(m, k, c) {
	} else if fn := pvStyleMesh[f.Style]; fn != nil && fn(m, k, c) {
	} else {
		sfGenericBld(m, k, c)
	}
	if !m.ZBuf {
		sfSurface(m, f, false, 0.02)
		sfGreeble(m, f, int(k)*31+c.Age*7+c.Variant)
	}
	portedAugment(m, k, c)
	return true
}

func portedWall(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
	if f == nil || !pvPorted[f.Key] {
		return nil
	}
	pvEnsure()
	if hd := pvHDWall[f.Key]; hd != nil {
		return portedWallAugment(hd(f, pc, mask, fort), f, pc)
	}
	return nil
}

func portedGate(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
	if f == nil || !pvPorted[f.Key] {
		return nil
	}
	pvEnsure()
	if hd := pvHDGate[f.Key]; hd != nil {
		return portedWallAugment(hd(f, pc, axis, open, fort), f, pc)
	}
	return nil
}
