package main

import (
	"embed"
	"encoding/binary"
)

// 녹음 음원 없이 태국어 문장으로 합성한 22,050 Hz 모노 PCM.
// 합성기 설치는 개발 시 재생성에만 필요하며 게임은 인터넷 없이 재생한다.
//
//go:embed assets/voices/th/*.pcm
var thaiSamples52 embed.FS

func thaiVoice52(line, pick int) *Smp {
	keys := [3][2]string{{"select1", "select2"}, {"move1", "move2"}, {"attack1", "attack2"}}
	b, err := thaiSamples52.ReadFile("assets/voices/th/" + keys[line][pick%2] + ".pcm")
	if err != nil || len(b)%2 != 0 {
		return nil
	}
	s := &Smp{d: make([]float32, len(b)/2), rate: 22050}
	for i := range s.d {
		s.d[i] = float32(int16(binary.LittleEndian.Uint16(b[i*2:]))) / 32768 * .85
	}
	return s
}
