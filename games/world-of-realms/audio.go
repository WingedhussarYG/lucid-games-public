package main

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

// 소리 장치·믹서: 재생기 하나에 배경음악과 모든 효과음·대사를 직접 섞어 보낸다
// (소리마다 재생기를 만들지 않아 가볍고, 좌우 위치·높낮이를 자유롭게 줄 수 있다).

type mixVoice struct {
	s       *Smp
	pos     float64
	step    float64
	gl, gr  float32
	cat     int // 1 효과음 2 대사
	k       SndK
	started bool
}

type SoundSys struct {
	ctx *audio.Context
	pl  *audio.Player

	mu      sync.Mutex
	queue   []mixVoice
	act     []mixVoice
	want    string
	vol     [3]float64 // 음악·효과음·대사
	music   *Music
	bufL    []float32
	bufR    []float32
	ready   bool
	clock   float64
	last    [numSndK]float64
	frameN  [numSndK]int
	voiceT  float64
	fireT   float64
	r       *srng
	overWas bool
	won     bool
	alarmT  float64
}

var snd *SoundSys

func nowSeed() int64 { return time.Now().UnixNano() }

// audioAvailable: 소리 장치가 없으면(소리 서버·장치 파일 없음) 켜지 않는다.
// 장치 없이 켜면 게임 루프가 소리 오류로 멈추기 때문이다.
func audioAvailable() bool {
	if os.Getenv("REALMS_NOSOUND") != "" {
		return false
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "freebsd" {
		return true
	}
	if os.Getenv("PULSE_SERVER") != "" {
		return true
	}
	if d := os.Getenv("XDG_RUNTIME_DIR"); d != "" {
		for _, s := range []string{"pulse/native", "pipewire-0"} {
			if _, err := os.Stat(filepath.Join(d, s)); err == nil {
				return true
			}
		}
	}
	if m, _ := filepath.Glob("/dev/snd/pcm*"); len(m) > 0 {
		return true
	}
	return false
}

func initSound(cfg *Config) {
	if !audioAvailable() {
		return
	}
	s := &SoundSys{music: newMusic(), r: newSrng(int(nowSeed()))}
	s.setVol(cfg)
	s.ctx = audio.NewContext(int(sndRate))
	pl, err := s.ctx.NewPlayerF32(s)
	if err != nil {
		return
	}
	pl.SetBufferSize(70 * time.Millisecond)
	s.pl = pl
	snd = s
	// 효과음은 뒤에서 만든다(시작이 늦어지지 않게)
	go func() {
		bk := buildSfx()
		s.mu.Lock()
		sfx = bk
		s.ready = true
		s.mu.Unlock()
	}()
	pl.Play()
}

func (s *SoundSys) setVol(cfg *Config) {
	s.mu.Lock()
	k := 1.0
	if cfg.Mute {
		k = 0
	}
	s.vol = [3]float64{float64(cfg.MusicVol) / 10 * k, float64(cfg.SfxVol) / 10 * k, float64(cfg.VoiceVol) / 10 * k}
	orchVolume(s.vol[0], s.vol[2])
	s.mu.Unlock()
}

// Read: 재생기가 부르는 곳(소리 스레드). 32비트 실수 스테레오.
func (s *SoundSys) Read(p []byte) (int, error) {
	n := len(p) / 8
	if n == 0 {
		return 0, nil
	}
	if cap(s.bufL) < n {
		s.bufL, s.bufR = make([]float32, n), make([]float32, n)
	}
	L, R := s.bufL[:n], s.bufR[:n]
	for i := range L {
		L[i], R[i] = 0, 0
	}
	s.mu.Lock()
	s.act = append(s.act, s.queue...)
	s.queue = s.queue[:0]
	vol := s.vol
	s.music.want = s.want
	s.mu.Unlock()
	if vol[0] > 0 || s.music.song != nil {
		s.music.render(L, R, vol[0])
	}
	k := 0
	for _, v := range s.act {
		g := float32(vol[v.cat])
		d := v.s.d
		ln := float64(len(d) - 1)
		pos := v.pos
		for i := 0; i < n; i++ {
			if pos >= ln {
				break
			}
			j := int(pos)
			fr := float32(pos - float64(j))
			x := (d[j] + (d[j+1]-d[j])*fr) * g
			L[i] += x * v.gl
			R[i] += x * v.gr
			pos += v.step
		}
		v.pos = pos
		if pos < ln {
			s.act[k] = v
			k++
		}
	}
	s.act = s.act[:k]
	for i := 0; i < n; i++ {
		binary.LittleEndian.PutUint32(p[i*8:], math.Float32bits(softClip(L[i])))
		binary.LittleEndian.PutUint32(p[i*8+4:], math.Float32bits(softClip(R[i])))
	}
	return n * 8, nil
}

func softClip(x float32) float32 {
	if x > 0.75 {
		return 0.75 + (x-0.75)/(1+(x-0.75)*4)
	}
	if x < -0.75 {
		return -0.75 + (x+0.75)/(1-(x+0.75)*4)
	}
	return x
}

// play: 소리 하나를 넣는다(vol 0~1, pan -1~1, pitch 배율).
func (s *SoundSys) play(smp *Smp, vol, pan, pitch float64, cat int, k SndK) {
	if smp == nil || vol < 0.02 {
		return
	}
	pan = math.Max(-1, math.Min(1, pan))
	a := (pan + 1) * math.Pi / 4
	v := mixVoice{s: smp, step: smp.rate / sndRate * pitch, gl: float32(math.Cos(a) * vol * 1.2), gr: float32(math.Sin(a) * vol * 1.2), cat: cat, k: k}
	s.mu.Lock()
	if len(s.act)+len(s.queue) < 48 {
		s.queue = append(s.queue, v)
	}
	s.mu.Unlock()
}

// fx: 종류의 변형 하나를 골라 튼다.
func (s *SoundSys) fx(k SndK, vol, pan float64) {
	if !s.ready || sfx == nil || k == sNone || k >= numSndK {
		return
	}
	vs := sfx.v[k]
	if len(vs) == 0 {
		return
	}
	pitch := 1 + s.r.n()*0.05
	switch k {
	case sFanfare, sVictory, sDefeat, sBell, sHorn, sChime, sRelic, sClick, sTrain, sBuilt:
		pitch = 1
	}
	s.play(vs[s.r.u()%uint32(len(vs))], vol, pan, pitch, 1, k)
}

// 같은 소리가 너무 겹치지 않게: 최소 간격(초)과 한 프레임 최대 개수
var sndGap = [numSndK]float64{
	sSword: 0.045, sBlunt: 0.05, sStab: 0.05, sBow: 0.06, sXbow: 0.07, sArrowHit: 0.05, sArrowWood: 0.06,
	sGun: 0.08, sCannon: 0.15, sCatapult: 0.15, sRocket: 0.12, sLaser: 0.07, sScorpion: 0.1, sImpact: 0.1, sExplode: 0.2,
	sBldHit: 0.12, sCollapse: 0.4, sScream: 0.09, sHorseDie: 0.25, sCamelDie: 0.3, sElephant: 0.4, sShipSink: 0.4,
	sSiegeBreak: 0.3, sHammer: 0.08, sChop: 0.08, sMine: 0.09, sFarm: 0.3, sForage: 0.3, sSplash: 0.3, sSheep: 1,
	sCoins: 0.3, sBell: 4, sHorn: 4, sFanfare: 2, sChime: 0.6, sBuilt: 0.5, sChant: 1, sConvert: 0.5, sFire: 0.5,
}

const sndMaxPerFrame = 3

// update: 매 프레임(게임 스레드). 장면에 맞는 음악을 고르고, 게임 소리 사건을 들려준다.
func (s *SoundSys) update(a *App) {
	s.clock += 1.0 / 60
	for i := range s.frameN {
		s.frameN[i] = 0
	}
	want := "menu"
	if a.scene == sGame && a.game != nil {
		g := a.game
		p := g.P[g.Human]
		want = styleForArt(p.Civ.Art, p.Civ.Key)
		if g.Over {
			want = ""
			if !s.overWas {
				s.overWas = true
				s.won = strings.HasPrefix(g.WinText, "승리")
				name := "lost"
				if s.won {
					name = "won"
				}
				if !orchScene(name) {
					s.fx(ternSnd(s.won, sVictory, sDefeat), 0.9, 0)
				}
				if s.won {
					s.herald(p, "win", 1)
				}
			}
		} else {
			s.overWas = false
		}
		s.gameSounds(a, g)
		if !g.Over && orchScene("play") {
			want = ""
		}
	} else {
		if a.demo != nil {
			a.demo.Snd = a.demo.Snd[:0]
		}
		if orchScene(want) {
			want = ""
		}
	}
	s.mu.Lock()
	s.want = want
	s.mu.Unlock()
}

func (s *SoundSys) gameSounds(a *App, g *Game) {
	r := a.r
	hp := g.P[g.Human]
	W, H := float64(r.W), float64(r.H)
	if W <= 0 {
		W, H = 1600, 900
	}
	for _, ev := range g.Snd {
		if ev.K == sVoice {
			if e := g.E(ev.ID); e != nil && e.Owner >= 0 {
				s.unitVoice(e, g.P[e.Owner].Civ.Key, ev.Line, 0.8, 0)
			}
			continue
		}
		if ev.Global {
			if s.allow(ev.K) {
				s.fx(ev.K, 0.75, 0)
				switch ev.K {
				case sFanfare:
					s.herald(hp, "age", .95)
				case sHorn, sBell:
					if s.clock > s.alarmT {
						s.alarmT = s.clock + 25
						s.herald(hp, "alarm", .95)
					}
				}
			}
			continue
		}
		// 시야 밖(안개 속) 소리는 들리지 않는다
		tx, ty := int(ev.X), int(ev.Y)
		if ev.Owner != g.Human && !hp.NoFog && g.Map.In(tx, ty) && !hp.Visible[g.Map.I(tx, ty)] {
			continue
		}
		sx, sy := r.ToScreen(ev.X, ev.Y, 0)
		sx -= float64(r.OX)
		sy -= float64(r.OY)
		dx := math.Max(0, math.Max(-sx, sx-W))
		dy := math.Max(0, math.Max(-sy, sy-H))
		d := math.Hypot(dx, dy)
		vol := 1 / (1 + d/(W*0.18))
		if d > W*1.2 {
			continue
		}
		// 멀리 당겨 보면 조금 작게
		vol *= math.Max(0.55, math.Min(1, r.S*1.2))
		vol *= sndBaseVol(ev.K)
		if vol < 0.04 || !s.allow(ev.K) {
			continue
		}
		s.fx(ev.K, vol, (sx/W*2-1)*0.75)
	}
	g.Snd = g.Snd[:0]
	// 불타는 건물
	if s.clock > s.fireT {
		s.fireT = s.clock + 0.9
		var burning []*Ent
		for _, e := range g.Ents {
			if e.T == EBuilding && !e.Dead && e.Built && e.St != nil && e.HP < e.St.HP*0.5 && wallFam(e.BK) == 0 && !isFieldK(e.BK) {
				sx, sy := r.ToScreen(e.CX(), e.CY(), 0)
				sx -= float64(r.OX)
				sy -= float64(r.OY)
				if sx > -50 && sy > -50 && sx < W+50 && sy < H+50 && (e.Owner == g.Human || g.VisibleTo(hp, e)) {
					burning = append(burning, e)
				}
			}
		}
		if len(burning) > 0 {
			e := burning[s.r.u()%uint32(len(burning))]
			sx, _ := r.ToScreen(e.CX(), e.CY(), 0)
			s.fx(sFire, 0.5, ((sx-float64(r.OX))/W*2-1)*0.7)
		}
	}
}

func (s *SoundSys) allow(k SndK) bool {
	if s.frameN[k] >= sndMaxPerFrame || s.clock-s.last[k] < sndGap[k] {
		return false
	}
	s.frameN[k]++
	s.last[k] = s.clock
	return true
}

func sndBaseVol(k SndK) float64 {
	switch k {
	case sHammer, sChop, sMine, sFarm, sForage, sSplash, sSheep:
		return 0.45
	case sBow, sArrowHit, sArrowWood:
		return 0.6
	case sCollapse, sCannon, sExplode:
		return 1
	case sScream:
		return 0.7
	}
	return 0.8
}

// ---- 고르기·명령 소리 ----

func speakerFor(e *Ent) int {
	switch {
	case e.IsVillager():
		return 3
	case e.King || e.Hero:
		return 4
	case e.IsMonk():
		return 5
	}
	return e.ID % 3
}

// unitVoice: 유닛이 대답한다. 배·공성 무기는 삐걱이고, 말·코끼리는 콧김·울음을 섞는다.
func (s *SoundSys) unitVoice(e *Ent, civ string, line int, vol, pan float64) {
	if !s.ready || e.U == nil || s.clock-s.voiceT < 0.35 {
		return
	}
	s.voiceT = s.clock
	pr := profOf(e.U)
	switch {
	case pr.ship:
		s.fx(sCreak, vol*0.8, pan)
		if line == 2 {
			s.fx(sHorn, vol*0.3, pan)
		}
		return
	case pr.siege:
		s.fx(sCreak, vol*0.8, pan)
		return
	case e.U.Cat == "herdable":
		s.fx(sSheep, vol*0.6, pan)
		return
	}
	switch pr.mount {
	case MHorse:
		if s.r.f() < 0.5 {
			s.fx(sSnort, vol*0.5, pan)
		}
	case MElephant:
		s.fx(sElephant, vol*0.35, pan)
	case MCamel:
		s.fx(sCamelDie, vol*0.25, pan)
	}
	pick, spk, pitch := int(s.r.u()%7), speakerFor(e), 1+float64(e.ID%5-2)*0.025
	if recordedVoice(civ, line, pick, spk, vol, pan, pitch) {
		return
	}
	if line > lineAttack {
		line = lineMove
	}
	v := voiceLine(civ, line, pick, spk)
	s.play(v, vol, pan, pitch, 2, sVoice)
}

// herald: 시대 발전·피습·승리를 알리는 한마디(녹음이 있을 때만)
func (s *SoundSys) herald(p *Player, key string, vol float64) {
	orchSay(orchLang(p.Civ.Key), key, vol, 0, 1)
}

// bldSelSnd: 건물을 고르면 그 건물다운 소리
func bldSelSnd(k BKind) SndK {
	switch k {
	case BBlacksmith:
		return sAnvil
	case BStable:
		return sSnort
	case BMarket:
		return sCoins
	case BMonastery:
		return sChant
	case BDock:
		return sGull
	case BLumber:
		return sChop
	case BMining:
		return sMine
	case BMill:
		return sMillCreak
	case BBarracks:
		return sSword
	case BArchery:
		return sBow
	case BSiege:
		return sCreak
	case BTownCenter:
		return sBell
	case BCastle, BTower:
		return sHorn
	case BUniversity:
		return sChime
	case BFarm, BPasture:
		return sFarm
	case BFishTrap:
		return sSplash
	}
	return sDoor
}

// uiClick: 단추 소리
func uiClick() {
	if snd != nil {
		snd.fx(sClick, 0.5, 0)
	}
}
