package main

import "testing"

// 선율의 네 악구는 저마다의 마디에 놓인다. 앞 두 마디에 모두 겹치면 가운데가 비고 음이 부딪힌다.
func TestPublicThemeFillsEightBars(t *testing.T) {
	for name, st := range musicStyles {
		for seed := 1; seed < 6; seed++ {
			th := genTheme(newSrng(seed), st, st.progs[seed%len(st.progs)])
			bars := map[int]bool{}
			for _, n := range th {
				bars[n.tick/16] = true
			}
			for _, b := range []int{0, 2, 4, 6} {
				if !bars[b] && !bars[b+1] {
					t.Fatalf("%s seed %d: bars %d-%d are empty", name, seed, b+1, b+2)
				}
			}
		}
	}
}
