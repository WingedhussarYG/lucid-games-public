package main

import (
	"crypto/sha256"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestPublicArt42(t *testing.T) {
	tacLoad()
	dest := os.Getenv("ART_REVIEW")
	factions := map[string]*SFFaction{}
	signatures := map[[32]byte]string{}
	inspect := func(tag string, m *Mesh, unique bool) {
		if m == nil || meshFaces(m) < 20 {
			t.Fatal("missing", tag)
		}
		lo, hi := meshBounds(m)
		e := hi.Sub(lo)
		if e.X <= 0 || e.Y <= 0 || e.Z <= 0 || math.IsNaN(e.Len()) || math.IsInf(e.Len(), 0) {
			t.Fatal(tag, e)
		}
		r := planRender(m, 1, false, 0)
		f := math.Min(228/float64(r.w), 177/float64(r.h))
		rp := planRender(m, f, false, 0)
		raw := zbufRaster(rp)
		pixels := 0
		for j := 3; j < len(raw.pix); j += 4 {
			if raw.pix[j] > 0 {
				pixels++
			}
		}
		if pixels < 125 {
			t.Fatal("empty render", tag, pixels)
		}
		if unique {
			h := sha256.Sum256(raw.pix)
			if hit := signatures[h]; hit != "" {
				t.Errorf("duplicate render %s %s", hit, tag)
			}
			signatures[h] = tag
		}
		t.Logf("ART42 %s %d %.4f %.4f %.4f", tag, meshFaces(m), e.X, e.Y, e.Z)
		if dest == "" {
			return
		}
		out, err := os.Create(filepath.Join(dest, tag+".png"))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(out, &image.RGBA{Pix: raw.pix, Stride: rp.W2 * 4, Rect: image.Rect(0, 0, rp.W2, rp.H2)})
		if err != nil {
			t.Fatal(err)
		}
		out.Close()
	}
	fort, army, air, buildings := 0, 0, 0, 0
	for _, s := range sfUnitByID {
		if s.f == nil || s.U == nil {
			continue
		}
		pc := hexc(0x4277b1)
		if s.f.Key == "cw_soviets" {
			pc = hexc(0xb94335)
		}
		_, cit := orbital42[s.Key]
		if s.f == sfCheatFac && cit {
			m := unitMesh(s.U, s.f.civ, pc, 0, 1, 1)
			inspect("cit-"+s.Key, m, true)
			fort++
			a, b := meshBounds(sfUnitMesh(s.U, s.f.civ, pc, 0, 0, 0))
			l, h := meshBounds(m)
			if span := publicSummonSpan(s); span > 0 {
				if math.Abs(math.Max(h.X-l.X, h.Y-l.Y)-span) > .0001 {
					t.Error("span", s.Key)
				}
			} else if math.Abs(math.Max(h.X-l.X, h.Y-l.Y)-math.Max(b.X-a.X, b.Y-a.Y)*fleetScale41(s)) > .0001 {
				t.Error("footprint", s.Key)
			}
		} else if s.f.Key == "cw_allies" || s.f.Key == "cw_soviets" {
			factions[s.f.Key] = s.f
			army++
			prefix := "unit"
			if s.U.Fly {
				air++
				prefix = "air"
			} else if s.Bld == BStable || s.Bld == BSiege || s.Role == RArtillery || s.Key == "poza_mortar" {
				prefix = "land"
			} else if s.Bld == BDock {
				prefix = "sea"
			}
			inspect(prefix+"-"+s.Key, unitMesh(s.U, s.f.civ, pc, .12, 1, 1), prefix == "air" || prefix == "land")
			if m := unitMesh(s.U, s.f.civ, pc, 1.4, 2, 2); m == nil || meshFaces(m) == 0 {
				t.Error(s.Key)
			}
		} else if s.Key == "irk_ruvobe" || s.Key == "irk_flamebird" || s.Key == "enf_zasekus" {
			inspect("ref-"+s.Key, unitMesh(s.U, s.f.civ, pc, .12, 1, 1), false)
		}
	}
	for key, f := range factions {
		pc := hexc(0x447bc0)
		if key == "cw_soviets" {
			pc = hexc(0xb9493d)
		}
		for _, k := range append(append([]BKind{}, sfEcoMenu...), sfMilMenu...) {
			if isWallK(k) || isGateK(k) || !sfBldOK(f, k) {
				continue
			}
			inspect(fmt.Sprintf("%s-%02d", key, k), sfBuildingMesh(k, f.civ, pc, 3, 0), true)
			buildings++
		}
	}
	t.Log("COUNTS42", army, air, fort, buildings)
	if army < 90 || air < 10 || fort != len(orbital42) || buildings < 45 {
		t.Error("incomplete coverage")
	}
}
