package main

import (
	"math"
	"testing"
)

// 16방향: 그리는 방향은 9개(2~10)뿐이고, 나머지는 좌우로 뒤집으면 같은 방향을 본다.
// 화면 좌우 뒤집기는 월드에서 X와 Y를 바꾸는 것(바라보는 각도 a → π/2 − a).
func TestDir16Mirror(t *testing.T) {
	seen := map[int8]bool{}
	for k := 0; k < 16; k++ {
		a := float64(k) * math.Pi / 8
		d, mir := dir16(a + 0.01)
		if d < 2 || d > 10 {
			t.Fatalf("dir %d drawn as %d (outside 2..10)", k, d)
		}
		seen[d] = true
		got := float64(d) * math.Pi / 8
		if mir {
			got = math.Pi/2 - got
		}
		diff := math.Mod(math.Abs(got-a)+4*math.Pi, 2*math.Pi)
		if diff > 1e-9 && math.Abs(diff-2*math.Pi) > 1e-9 {
			t.Errorf("dir %d: drawn %d mir %v faces %.3f, want %.3f", k, d, mir, got, a)
		}
	}
	if len(seen) != 9 {
		t.Errorf("drawn directions %d, want 9", len(seen))
	}
	// 그림자 변형: 높이 1px이 오른쪽으로(건물 그림자와 같은 쪽)
	if unitShear.Element(0, 1) >= 0 {
		t.Error("unit shadow does not fall to the right")
	}
}
