package main

import (
	"math"
	"testing"
)

// 전체 행성의 세 자원 슬롯에서 실제로 그려지는 종과 세 자세를 검증한다.
func TestSkirmishWildlife(t *testing.T) {
	tacLoad()
	prev := curPlanet
	defer func() { curPlanet = prev }()
	want := map[int][2]int{
		anVobogo:      {1038, 3952},
		anGedasu:      {639, 2500},
		anTabobus:     {758, 2970},
		anShagbeast:   {746, 2896},
		anGupigi:      {822, 3106},
		anSadasi:      {612, 2346},
		anResobo:      {1304, 4870},
		anGisipo:      {1323, 5028},
		anLizard:      {679, 2577},
		anDezive:      {695, 2572},
		anKone:        {864, 3132},
		anWorm:        {422, 1593},
		anCentipede:   {1038, 3760},
		anWolf:        {822, 3062},
		anBogale:      {436, 1653},
		anSasapo:      {852, 3182},
		anRaptor:      {701, 2739},
		qhmAnSentinel: {422, 1593},
		qhmAnCombat:   {641, 2436},
		qhmAnCarrier:  {488, 1800},
		qhmAnMoa:      {590, 2248},
	}
	seen := map[int]bool{}
	for _, p := range sfPlanets {
		curPlanet = p
		for i, kind := range []int{p.Herd, p.Game, p.Beast} {
			key := []NatKind{NSheep, NDeer, NBoar}[i]
			seen[kind] = true
			for v := 0; v < 3; v++ {
				m := natMesh(key, v)
				if m == nil || !m.ZBuf {
					t.Fatalf("missing wildlife %s/%d/%d", p.Key, kind, v)
				}
				var count [2]int
				for _, part := range m.Parts {
					for _, face := range part.F {
						count[0]++
						count[1] += len(face.P)
						if len(face.P) < 3 || face.P[1].Sub(face.P[0]).Cross(face.P[2].Sub(face.P[0])).Len() < 1e-10 {
							t.Fatalf("degenerate face %s/%d/%d", p.Key, kind, v)
						}
						for _, q := range face.P {
							if d := q.X + q.Y + q.Z; math.IsInf(d, 0) || math.IsNaN(d) {
								t.Fatal("invalid coordinate", kind, v)
							}
						}
					}
				}
				if count != want[kind] {
					t.Fatalf("%s/%d/%d got %v want %v", p.Key, kind, v, count, want[kind])
				}
			}
		}
	}
	for k := range want {
		if !seen[k] {
			t.Error("unregistered animal", k)
		}
	}
}
