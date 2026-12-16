package main

import (
	"math"
	"testing"
)

// Check the live pack, not just the procedural preview. The same group count
// is also used by flying units and by the smaller upright Kakaruku troops.
func TestSkirmishKakarukuDinosaurs(t *testing.T) {
	tacLoad()
	old := bakedOff
	defer func() { bakedOff = old }()
	mounted := map[string]publicDinoKind{
		"kkr_sadasi": publicTheropod, "kkr_sadasi2": publicTheropod, "kkr_sadasi3": publicTheropod, "kkr_scout": publicTheropod,
		"kkr_cav": publicStego, "kkr_cav2": publicStego, "kkr_gatara": publicStego, "kkr_gatara2": publicStego,
		"kkr_tekina": publicStego, "kkr_tekina2": publicStego, "kkr_dinomuv": publicStego, "kkr_dinomuv2": publicStego,
		"kkr_badola": publicCeratops, "kkr_badola2": publicCeratops, "kkr_decimator": publicCeratops,
		"kkr_catapult": publicSauropod, "kkr_catapult2": publicSauropod, "kkr_cannon": publicSauropod,
	}
	n, poses := 0, 0
	for id, s := range sfUnitByID {
		if s.f == nil || s.f.Key != "kakaruku" || s.U == nil {
			continue
		}
		bakedOff = false
		u := bakedLookup(id)
		kind, want := mounted[s.Key]
		if u == nil || (u.dinosaur != nil) != want {
			t.Fatalf("%s: unexpected pack binding (want dinosaur %v)", s.Key, want)
		}
		if !want {
			continue
		}
		if u.dinosaur.kind != kind || u.dinosaur.tail >= -2 || math.Abs(u.dinosaur.tail-u.lo.X) > .45 {
			t.Fatalf("%s: incomplete trunk or wrong skeleton", s.Key)
		}
		n++
		// The code-built footprint is used by gameplay; limb posing must not
		// change its size or the reference bounds used by the pack.
		base := sfV17MeasureFootprint(s)
		for _, cold := range []bool{false, true} {
			bakedOff = cold
			for anim, frames := range []int{1, walkFrames, 4} {
				for frame := 0; frame < frames; frame++ {
					m := unitMesh(s.U, s.f.civ, hexc(0x3c84c0), 0, anim, frame)
					lo, hi := meshBounds(m)
					if !m.ZBuf || math.Abs(lo.Z) > 1e-6 || !(hi.Z > 0 && hi.X > lo.X && hi.Y > lo.Y) || math.IsInf(hi.Sub(lo).Len(), 0) {
						t.Fatalf("%s cold=%v anim=%d frame=%d bounds %v..%v", s.Key, cold, anim, frame, lo, hi)
					}
					if meshFaces(m) > DtFacesHardUnit {
						t.Fatalf("%s over mesh budget", s.Key)
					}
					poses++
				}
			}
		}
		if base != sfV17MeasureFootprint(s) {
			t.Fatalf("%s: footprint changed", s.Key)
		}
	}
	if n != len(mounted) {
		t.Fatalf("bound %d of %d dinosaurs", n, len(mounted))
	}
	t.Logf("checked %d dinosaurs and %d poses across both rendering paths", n, poses)
}
