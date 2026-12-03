package main

import (
	"encoding/binary"
	"math"
	"os"
	"testing"
	"time"
)

func checkSmp(t *testing.T, name string, s *Smp) {
	if s == nil || len(s.d) == 0 {
		t.Fatalf("%s: 비어 있음", name)
	}
	mx := 0.0
	for _, v := range s.d {
		f := float64(v)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			t.Fatalf("%s: NaN", name)
		}
		mx = math.Max(mx, math.Abs(f))
	}
	if mx < 0.05 || mx > 1.01 {
		t.Fatalf("%s: 음량 이상 %.3f", name, mx)
	}
}

func TestSfxBank(t *testing.T) {
	t0 := time.Now()
	bk := buildSfx()
	total := 0
	for k := SndK(1); k < numSndK; k++ {
		if k == sVoice {
			continue
		}
		if len(bk.v[k]) == 0 {
			t.Fatalf("효과음 %d 없음", k)
		}
		for i, s := range bk.v[k] {
			checkSmp(t, itoa(int(k))+"/"+itoa(i), s)
			total += len(s.d)
		}
	}
	t.Logf("효과음 %d개 표본, %.1f MB, %v", total, float64(total*4)/1e6, time.Since(t0))
}

func TestVoices(t *testing.T) {
	t0 := time.Now()
	n := 0
	for _, c := range GD.Civs {
		if civLang[c.Key] == "" {
			t.Errorf("%s: 말 없음", c.Key)
		}
		for line := 0; line < 3; line++ {
			for spk := 0; spk < len(speakers); spk += 2 {
				s := voiceLine(c.Key, line, 0, spk)
				checkSmp(t, c.Key, s)
				if d := float64(len(s.d)) / s.rate; d < 0.15 || d > 2.5 {
					t.Errorf("%s 대사 길이 %.2f초", c.Key, d)
				}
				n++
			}
		}
	}
	t.Logf("대사 %d개, %v", n, time.Since(t0))
}

func TestMusicStyles(t *testing.T) {
	for key := range musicStyles {
		m := newMusic()
		m.want = key
		L, R := make([]float32, 4410), make([]float32, 4410)
		t0 := time.Now()
		mx, sum := 0.0, 0.0
		secs := 40
		for i := 0; i < secs*10; i++ {
			for j := range L {
				L[j], R[j] = 0, 0
			}
			m.render(L, R, 1)
			for j := range L {
				v := float64(L[j])
				if math.IsNaN(v) || math.IsInf(v, 0) {
					t.Fatalf("%s: NaN", key)
				}
				mx = math.Max(mx, math.Abs(v))
				sum += v * v
			}
		}
		el := time.Since(t0)
		rms := math.Sqrt(sum / float64(secs*44100))
		t.Logf("%-9s 최고 %.2f RMS %.3f 연주 %d초에 %v (실시간의 %.1f%%)", key, mx, rms, secs, el, el.Seconds()/float64(secs)*100)
		if rms < 0.01 || mx > 2 {
			t.Errorf("%s: 음량 이상 (최고 %.2f, RMS %.3f)", key, mx, rms)
		}
	}
}

// 개발용: REALMS_WAV=폴더 로 효과음·음악을 WAV로 써 본다.
func TestWriteWav(t *testing.T) {
	dir := os.Getenv("REALMS_WAV")
	if dir == "" {
		t.Skip()
	}
	os.MkdirAll(dir, 0o755)
	bk := buildSfx()
	for k := SndK(1); k < numSndK; k++ {
		if len(bk.v[k]) > 0 {
			writeWav(dir+"/sfx"+itoa(int(k))+".wav", bk.v[k][0].d)
		}
	}
	for _, c := range []string{"haedong", "francia", "nihon", "england"} {
		for l := 0; l < 3; l++ {
			writeWav(dir+"/v_"+c+itoa(l)+".wav", voiceLine(c, l, 0, 0).d)
		}
	}
	for _, key := range []string{"west", "eastasia", "mideast", "southasia"} {
		m := newMusic()
		m.want = key
		L, R := make([]float32, 44100*60), make([]float32, 44100*60)
		m.render(L, R, 1)
		writeWav(dir+"/m_"+key+".wav", L)
	}
}

func writeWav(path string, d []float32) {
	f, _ := os.Create(path)
	defer f.Close()
	n := len(d)
	hdr := make([]byte, 44)
	copy(hdr, "RIFF")
	binary.LittleEndian.PutUint32(hdr[4:], uint32(36+n*2))
	copy(hdr[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(hdr[16:], 16)
	binary.LittleEndian.PutUint16(hdr[20:], 1)
	binary.LittleEndian.PutUint16(hdr[22:], 1)
	binary.LittleEndian.PutUint32(hdr[24:], 44100)
	binary.LittleEndian.PutUint32(hdr[28:], 88200)
	binary.LittleEndian.PutUint16(hdr[32:], 2)
	binary.LittleEndian.PutUint16(hdr[34:], 16)
	copy(hdr[36:], "data")
	binary.LittleEndian.PutUint32(hdr[40:], uint32(n*2))
	f.Write(hdr)
	b := make([]byte, n*2)
	for i, v := range d {
		x := int16(math.Max(-1, math.Min(1, float64(v))) * 32000)
		binary.LittleEndian.PutUint16(b[i*2:], uint16(x))
	}
	f.Write(b)
}

func TestMixerRead(t *testing.T) {
	s := &SoundSys{music: newMusic(), r: newSrng(1), ready: true}
	sfx = buildSfx()
	s.vol = [3]float64{0.6, 0.8, 0.8}
	s.want = "west"
	for k := SndK(1); k < numSndK; k++ {
		s.fx(k, 0.7, 0.3)
	}
	s.play(voiceLine("haedong", 2, 0, 1), 0.8, -0.4, 1, 2, sVoice)
	buf := make([]byte, 8*2048)
	mx := float32(0)
	for i := 0; i < 200; i++ {
		n, err := s.Read(buf)
		if n != len(buf) || err != nil {
			t.Fatal(n, err)
		}
		for j := 0; j < len(buf); j += 4 {
			v := math.Float32frombits(binary.LittleEndian.Uint32(buf[j:]))
			if v != v || v > 1.01 || v < -1.01 {
				t.Fatalf("표본 이상 %v", v)
			}
			if v > mx {
				mx = v
			}
		}
	}
	if mx < 0.05 {
		t.Fatal("소리가 나지 않음")
	}
	t.Logf("최고 %.2f, 남은 소리 %d", mx, len(s.act))
}
