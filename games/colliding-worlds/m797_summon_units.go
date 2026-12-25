package main

import (
	"math"
	"sync"
	"sync/atomic"
	"time"
)

// The units called by chat codes: size, model, movement and voice. Their rows are in m070.

// summonFrame: how high a summoned unit stands (tiles), and where its shots leave (tiles from the
// middle of its foot: forward, left, up).
type summonFrame struct {
	tall float64
	guns sfXYZs
}

var publicSummonFrames = map[string]summonFrame{
	"starking":    {4.47, sfXYZs{{4.14, 0, 2.07}, {1.66, 0.91, 2.24}, {1.66, -0.91, 2.24}, {0, 1.08, 2.24}, {0, -1.08, 2.24}, {-1.66, 0.91, 2.24}, {-1.66, -0.91, 2.24}}},
	"boundless":   {9.9, sfXYZs{{0, 0, 3.3}}},
	"abyssdev":    {5.7, sfXYZs{{3.3, 0, 3.4}}},
	"azuredragon": {4.06, sfXYZs{{3.08, 0, 3.43}}},
	"void":        {10, sfXYZs{{2.2, 0, 5.2}, {1.6, 1.2, 4.6}, {1.6, -1.2, 4.6}}},
	"bellator":    {16.2, sfXYZs{{8.4, 0, 8.1}}},
	"blackeagle":  {1.6, nil},
	"naglfar":     {4.9, sfXYZs{{1.2, .6, 2.1}, {1.2, -.6, 2.1}, {.2, .7, 2.1}, {.2, -.7, 2.1}, {-.8, .7, 2.1}, {-.8, -.7, 2.1}}},
}

// publicSummonAuras: the glow round a living summon and the glow at its mouth.
var publicSummonAuras = map[string][2]RGB{
	"azuredragon": {hexc(0xffd070), hexc(0xffe9a8)},
	"abyssdev":    {hexc(0xff6a30), hexc(0xffb050)},
	"void":        {hexc(0x6a30b0), hexc(0xb070ff)},
}

// publicSummonSpan: tiles along the longest side of a unit that can be summoned, else 0.
func publicSummonSpan(su *SFUnit) float64 {
	if su == nil || su.f != sfCheatFac {
		return 0
	}
	return summonSpans()[su.Key]
}

var summonSpans = sync.OnceValue(func() map[string]float64 {
	m := map[string]float64{}
	for i := range publicSummons {
		if d := &publicSummons[i]; d.code != "" {
			m[d.unit.Key] = d.span
		}
	}
	return m
})

// publicSummonSizes makes the display height, selection ring, collision radius and guns follow the
// drawn size. It runs after sfInitDisplaySizes, sfFitAltitudes and g9InitRadii.
func publicSummonSizes() {
	for _, su := range sfCheatUnits {
		span := publicSummonSpan(su)
		if span == 0 || su.U == nil {
			continue
		}
		fr := publicSummonFrames[su.Key]
		su.U.SFH = fr.tall / sfH
		su.displaySize = su.U.SFH / su.H
		su.VolleyPts = nil
		for _, p := range fr.guns {
			su.VolleyPts = append(su.VolleyPts, [3]float64{p[0] / fr.tall * su.H, p[1] / fr.tall * su.H, p[2] / fr.tall * su.H})
		}
		if !su.U.Fly {
			continue
		}
		if su.Alt > 0 {
			su.U.Alt = su.Alt
		}
		su.U.Radius = math.Min(3.6, .26*span)
		if g9RadByUID[su.ID] > 0 {
			g9RadByUID[su.ID] = g9RadMaxG
		}
	}
}

// publicSummonHover: the unit glides over land and water.
func publicSummonHover(u *UnitData) bool {
	su := sfUnitByID[u.ID]
	return su != nil && su.f == sfCheatFac && su.Hover
}

// publicSummonIdle: a living summon whose tentacles keep moving while it stands still.
func publicSummonIdle(u *UnitData) bool {
	su := sfUnitByID[u.ID]
	return su != nil && su.f == sfCheatFac && (su.Key == "void" || su.Key == "abyssdev")
}

// publicSummonGun: where the i-th shot of a summoned unit leaves.
func publicSummonGun(e *Ent, su *SFUnit, i int, z float64) (float64, float64, float64) {
	if publicSummonSpan(su) == 0 || len(su.VolleyPts) == 0 {
		return e.X, e.Y, z
	}
	p, k := su.VolleyPts[i%len(su.VolleyPts)], sfH*sfDisplaySize(su)
	s, c := math.Sincos(e.Dir)
	return e.X + (p[0]*c-p[1]*s)*k, e.Y + (p[0]*s+p[1]*c)*k, z + p[2]*k
}

// summonPose folds the poses that look alike into one picture, so that the largest units need few.
func summonPose(k sprKey) sprKey {
	if k.k != 0 {
		return k
	}
	su := sfUnitByID[int(k.id)]
	if su == nil || su.f != sfCheatFac {
		return k
	}
	switch su.Key {
	case "starking", "bellator", "boundless": // machines: at rest or firing
		if k.anim == 2 {
			k.fr = 2
		} else {
			k.anim, k.fr = 0, 0
		}
	case "naglfar": // four swings of the sails and the chains
		if k.anim == 2 {
			k.fr = 2
		} else {
			k.fr &^= 1
		}
	}
	return k
}

// summonBeat: how far a full writhe has come (0..1).
func summonBeat(c *SFCtx) float64 {
	if c.Anim == 2 {
		return float64(c.Frame) / 4
	}
	return float64(c.Frame) / float64(walkFrames)
}

var (
	summonModels = map[string]func(*Mesh, *SFCtx){
		"starking": summonWarship, "void": summonVoid, "bellator": summonPlanet, "blackeagle": summonEagle, "naglfar": summonShip,
		"abyssdev": summonAbyss,
	}
	summonFitMu sync.Mutex
	summonFits  = map[string][2]float64{} // scale and lowest point of the resting pose
	summonFaces = map[string]int{}        // how many faces the model came to so far
	summonBuilt atomic.Int64              // when the last model was built, Unix seconds
)

// summonRoom: how much more working memory the rasterizer may keep for the next picture (bytes).
// A summoned giant needs 30 to 60 MB for each picture of its movement. Kept, it is asked for once;
// thrown away, the pictures leave gigabytes behind for the collector.
func summonRoom() int {
	if time.Now().Unix()-summonBuilt.Load() > 20 {
		return 0
	}
	return 40 << 20
}

// publicSummonMesh draws a summoned unit at its size, or nil when the unit has no model of its own here.
func publicSummonMesh(su *SFUnit, pc RGB, dir float64, anim, frame int) *Mesh {
	if publicSummonSpan(su) == 0 || summonModels[su.Key] == nil {
		return nil
	}
	if p := summonPose(sprKey{id: int32(su.ID), anim: int8(anim), fr: int8(frame)}); true {
		anim, frame = int(p.anim), int(p.fr)
	}
	summonBuilt.Store(time.Now().Unix())
	build := func(anim, frame int) *Mesh {
		m := NewMesh()
		m.Unit, m.ZBuf, m.cur.room.on = true, true, true
		summonFitMu.Lock()
		m.cur.F = make([]Face, 0, summonFaces[su.Key])
		summonFitMu.Unlock()
		c := &SFCtx{U: su, F: su.f, PC: pc, Anim: anim, Frame: frame, Fight: anim == 2}
		if anim == 2 {
			c.Atk = []float64{0, .5, 1, .5}[frame%4]
		}
		summonModels[su.Key](m, c)
		m.cur.room = meshRoom{}
		summonFitMu.Lock()
		summonFaces[su.Key] = max(summonFaces[su.Key], len(m.cur.F)+8)
		summonFitMu.Unlock()
		return m
	}
	summonFitMu.Lock()
	fit, ok := summonFits[su.Key]
	summonFitMu.Unlock()
	if !ok {
		lo, hi := meshBounds(build(0, 0))
		side := math.Max(hi.X-lo.X, hi.Y-lo.Y)
		switch su.Key {
		case "blackeagle": // the body is measured; the bone wings rise above it
			side, lo.Z = summonEagleTall, 0
		case "bellator": // the globe is measured; the ring stands off it
			side = summonPlanetSpan
		case "naglfar": // the bowsprit counts, the masts do not
		default:
			side = math.Max(side, hi.Z-lo.Z)
		}
		fit = [2]float64{publicSummonSpan(su) / side, lo.Z}
		summonFitMu.Lock()
		summonFits[su.Key] = fit
		summonFitMu.Unlock()
	}
	m := build(anim, frame)
	s, c := math.Sincos(dir)
	m.Transform(func(p V3) V3 {
		x, y := p.X*fit[0], p.Y*fit[0]
		return v3(x*c-y*s, x*s+y*c, (p.Z-fit[1])*fit[0])
	})
	return m
}

// summonEagleTall: the height of 검독수리 without the wings, in model units.
const summonEagleTall = 1.6 / .87

// summonVoice: the summoned units speak British English in every language of the game; 심연포식자 only
// roars. The recordings are one small file shared by all languages.
func summonVoice(su *SFUnit, line int, vol, pan float64) bool {
	k := "m"
	if line == lineSelect || line == lineAttack {
		k = lineKeys[line]
	}
	who := su.Key
	switch {
	case who == "abyssdev":
		orchSay(orchLang(""), "beast-2-"+k+"1", vol, pan, 1)
		return true
	case publicSummonSpan(su) == 0: // from an older save: no name of its own to say
		who = "starking"
		if k == "s" {
			k = "m"
		}
	}
	orchSay("sf-summon", who+"-"+k, vol, pan, 1)
	return true
}
