package main

import "testing"

func TestThaiVoice52(t *testing.T) {
	for line := 0; line < 3; line++ {
		for pick := 0; pick < 2; pick++ {
			s := thaiVoice52(line, pick)
			if s == nil || s.rate != 22050 || len(s.d) < 10000 {
				t.Fatal("Thai PCM missing", line, pick)
			}
			checkSmp(t, "Thai", s)
		}
	}
}
