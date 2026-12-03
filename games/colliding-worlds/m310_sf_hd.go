package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type HDSample struct {
	Units []string
	Blds  []BKind
}

var (
	sfHDSamples = map[string]*HDSample{}

	sfHDWall = map[string]func(f *SFFaction, pc RGB, mask int, fort bool) *Mesh{}
	sfHDGate = map[string]func(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh{}
)

func meshBounds(m *Mesh) (V3, V3) {
	lo, hi := V3{math.Inf(1), math.Inf(1), math.Inf(1)}, V3{math.Inf(-1), math.Inf(-1), math.Inf(-1)}
	for _, p := range m.Parts {
		for _, f := range p.F {
			for _, q := range f.P {
				lo = V3{math.Min(lo.X, q.X), math.Min(lo.Y, q.Y), math.Min(lo.Z, q.Z)}
				hi = V3{math.Max(hi.X, q.X), math.Max(hi.Y, q.Y), math.Max(hi.Z, q.Z)}
			}
		}
	}
	return lo, hi
}

func meshFaces(m *Mesh) int {
	n := 0
	for _, p := range m.Parts {
		n += len(p.F)
	}
	return n
}

var sfSheetLabels []string

func sfHDFit(mk func() *Mesh, fw, fh float64, shadow bool) *Sprite {
	s1 := RenderMesh(mk(), 1, shadow, 0.3)
	S := math.Min(fw/float64(max(1, s1.W)), fh/float64(max(1, s1.H)))
	s1.Img.Deallocate()
	S = math.Max(0.4, math.Min(9, S))
	return RenderMesh(mk(), S, shadow, 0.3)
}

func sfHDSheet(f *SFFaction) []*Sprite {
	var units []string
	var blds []BKind
	if s := sfHDSamples[f.Key]; s != nil {
		units, blds = s.Units, s.Blds
	}
	if os.Getenv("SHEET_ALL") != "" || os.Getenv("SHEET_TODO") != "" {
		units, blds = nil, nil
		for _, su := range f.Units {
			units = append(units, su.Key)
		}
		for k := BKind(0); k < NumBKinds; k++ {
			if f.civ.HasBuilding(sfBldData(k)) {
				blds = append(blds, k)
			}
		}
	}
	if os.Getenv("SHEET_TODO") != "" {
		var tu []string
		var tb []BKind
		var tbs []string
		for _, key := range units {
			for _, su := range f.Units {
				if su.Key == key && !unitMesh(su.U, f.civ, sheetPC(), 0, 0, 0).ZBuf {
					tu = append(tu, key)
				}
			}
		}
		for _, k := range blds {
			if !buildingMesh(k, f.civ, sheetPC(), 3).ZBuf {
				tb = append(tb, k)
				tbs = append(tbs, fmt.Sprintf("%d:%s", int(k), sfBldName(f, k)))
			}
		}
		fmt.Printf("HDTODO %s units %d/%d blds %d/%d\n  units=%s\n  blds=%s\n", f.Key, len(units)-len(tu), len(units), len(blds)-len(tb), len(blds),
			strings.Join(tu, ","), strings.Join(tbs, ","))
		units, blds = tu, tb
	}
	if v := os.Getenv("SHEET_KEYS"); v != "" {
		units = strings.Split(v, ",")
	}
	if v := os.Getenv("SHEET_BLDS"); v != "" {
		blds = nil
		for _, w := range strings.Split(v, ",") {
			if n, err := strconv.Atoi(strings.TrimSpace(w)); err == nil && n >= 0 && n < int(NumBKinds) {
				blds = append(blds, BKind(n))
			}
		}
	}
	if os.Getenv("SHEET_LIST") != "" {
		var bs []string
		for _, k := range blds {
			bs = append(bs, strconv.Itoa(int(k)))
		}
		fmt.Printf("HDLIST %s units=%s blds=%s name=%s\n", f.Key, strings.Join(units, ","), strings.Join(bs, ","), f.Name)
	}
	var out []*Sprite
	sfSheetLabels = sfSheetLabels[:0]
	byKey := map[string]*SFUnit{}
	for _, su := range f.Units {
		byKey[su.Key] = su
	}
	for _, key := range units {
		su := byKey[strings.TrimSpace(key)]
		if su == nil {
			continue
		}
		if os.Getenv("SHEET_BOUNDS") != "" {
			mm := unitMesh(su.U, f.civ, sheetPC(), 0, 0, 0)
			lo, hi := meshBounds(mm)
			fmt.Printf("BOUNDS %s L=%.3f W=%.3f H=%.3f faces=%d\n", su.Key, hi.X-lo.X, hi.Y-lo.Y, hi.Z-lo.Z, meshFaces(mm))
		}
		dirs := []float64{0.6, 2.2}
		if os.Getenv("SHEET_NOFERI") != "" {
			dirs = dirs[:1]
		}
		for _, dir := range dirs {
			d := dir
			out = append(out, sfHDFit(func() *Mesh { return unitMesh(su.U, f.civ, sheetPC(), d, 0, 0) }, 420, 340, true))
			sfSheetLabels = append(sfSheetLabels, su.Name)
		}
	}
	for _, k := range blds {
		if !f.civ.HasBuilding(sfBldData(k)) {
			continue
		}
		if os.Getenv("SHEET_BOUNDS") != "" {
			mm := buildingMesh(k, f.civ, sheetPC(), 3)
			lo, hi := meshBounds(mm)
			fmt.Printf("BOUNDS bld%d L=%.3f W=%.3f H=%.3f faces=%d\n", int(k), hi.X-lo.X, hi.Y-lo.Y, hi.Z-lo.Z, meshFaces(mm))
		}
		ages := []int{0, 3}
		if os.Getenv("SHEET_NOFERI") != "" {
			ages = ages[1:]
		}
		for _, age := range ages {
			kk, a := k, age
			out = append(out, sfHDFit(func() *Mesh { return buildingMesh(kk, f.civ, sheetPC(), a) }, 420, 340, true))
			sfSheetLabels = append(sfSheetLabels, fmt.Sprintf("%s (기술 레벨 %d)", sfBldName(f, k), age+1))
		}
	}
	return out
}
