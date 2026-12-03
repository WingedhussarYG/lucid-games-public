package main

import (
	_ "embed"
	"strconv"
	"strings"
)

//go:embed assets/public-proportions.tsv
var publicFormData string

type publicFormKey struct {
	family   byte
	id, kind int
}
type publicForm struct{ factor, extent V3 }

var publicForms = func() map[publicFormKey]publicForm {
	out := map[publicFormKey]publicForm{}
	for _, row := range strings.Split(strings.TrimSpace(publicFormData), "\n") {
		f := strings.Fields(row)
		if len(f) != 9 {
			panic("invalid form dimensions")
		}
		id, err := strconv.Atoi(f[1])
		if err != nil {
			panic(err)
		}
		k, err := strconv.Atoi(f[2])
		if err != nil {
			panic(err)
		}
		var d [6]float64
		for i := range d {
			d[i], err = strconv.ParseFloat(f[i+3], 64)
			if err != nil || d[i] <= 0 {
				panic("invalid design proportions")
			}
		}
		out[publicFormKey{f[0][0], id, k}] = publicForm{v3(d[0], d[1], d[2]), v3(d[3], d[4], d[5])}
	}
	return out
}()

func publicScalePoint(p, scale V3) V3 { return v3(p.X*scale.X, p.Y*scale.Y, p.Z*scale.Z) }

func publicFitStructure(m *Mesh, c *CivData, k int, family byte, canonical bool) *Mesh {
	if m == nil || c == nil || c.SF == nil || len(c.SF.Units) == 0 {
		return m
	}
	dim, ok := publicForms[publicFormKey{family, c.SF.Units[0].ID, k}]
	if !ok {
		return m
	}
	scale := dim.factor
	if canonical {
		lo, hi := meshBounds(m)
		if hi.X > lo.X && hi.Y > lo.Y && hi.Z > lo.Z {
			scale = v3(dim.extent.X/(hi.X-lo.X), dim.extent.Y/(hi.Y-lo.Y), dim.extent.Z/(hi.Z-lo.Z))
		}
	}
	m.Transform(func(p V3) V3 { return publicScalePoint(p, scale) })
	return m
}
