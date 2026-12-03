package main

import "math"

func genLaser(r *srng, i int) *Smp {
	b := mkbuf(0.32)
	f0 := r.rng(1900, 2600)
	f1 := r.rng(260, 420)
	ph := 0.0
	n := int(0.22 * sndRate)
	for j := 0; j < n; j++ {
		t := float64(j) / sndRate
		f := f1 + (f0-f1)*math.Exp(-t*22)
		ph += 2 * math.Pi * f / sndRate
		env := math.Exp(-t*14) * math.Min(1, t*900)
		b[j] += (math.Sin(ph) + 0.35*math.Sin(ph*2.01) + 0.15*math.Sin(ph*3.97)) * env * 0.5
	}
	addNoiseBurst(b, r, 0, 0.015, 6000, 1.5, 0.25, 0.004)
	return finish(b, 0.5)
}

func genLaserHeavy(r *srng, i int) *Smp {
	b := mkbuf(0.7)
	ph := 0.0
	n := int(0.6 * sndRate)
	for j := 0; j < n; j++ {
		t := float64(j) / sndRate
		f := 120 + 600*math.Exp(-t*9)
		ph += 2 * math.Pi * f / sndRate
		env := math.Exp(-t*4.5) * math.Min(1, t*300)
		saw := 2 * (ph/(2*math.Pi) - math.Floor(ph/(2*math.Pi)+0.5))
		b[j] += (0.6*math.Sin(ph) + 0.4*saw) * env * 0.6
	}
	addNoiseBurst(b, r, 0, 0.25, 900, 0.8, 0.5, 0.08)
	return finish(b, 0.75)
}

func genPlasma(r *srng, i int) *Smp {
	b := mkbuf(0.5)
	ph := 0.0
	n := int(0.45 * sndRate)
	for j := 0; j < n; j++ {
		t := float64(j) / sndRate
		f := 300 + 500*t + 60*math.Sin(t*90)
		ph += 2 * math.Pi * f / sndRate
		env := math.Sin(math.Pi*t/0.45) * math.Exp(-t*3)
		b[j] += (math.Sin(ph) + 0.5*math.Sin(ph*1.5)) * env * 0.45
	}
	return finish(b, 0.55)
}

func genMech(r *srng, i int) *Smp {
	b := mkbuf(0.5)
	addTone(b, 0, 0.3, r.rng(55, 75), 40, 1, 0.09)
	addNoiseBurst(b, r, 0, 0.12, 400, 0.8, 0.6, 0.04)
	addNoiseBurst(b, r, 0.1, 0.25, 3800, 1.2, 0.18, 0.1)
	return finish(b, 0.8)
}
