package main

import "math"

type SFVoice struct {
	Lang   string
	FX     int
	Pitch  float64
	Female bool
}

func sfVoiceOf(f *SFFaction) SFVoice {
	v := f.Voice
	v.Lang = curLang
	if _, ok := langLines[v.Lang]; !ok {
		v.Lang = "en"
	}
	return v
}
func sfVoiceLine(f *SFFaction, line, pick, spk int) *Smp {
	v := sfVoiceOf(f)
	ls, ok := langLines[v.Lang]
	if !ok {
		ls = langLines["en"]
	}
	list := [][]string{ls.sel, ls.mov, ls.atk}[line]
	if len(list) == 0 {
		return nil
	}
	k := voiceKey{"sf:" + v.Lang + ":" + f.Key, line, pick % len(list), spk}
	voiceCache.Lock()
	s := voiceCache.m[k]
	voiceCache.Unlock()
	if s != nil {
		return s
	}
	sp := speakers[spk%len(speakers)]
	pt := v.Pitch
	if pt == 0 {
		pt = 1
	}
	if v.Female {
		sp.f0, sp.fs = sp.f0*1.75, sp.fs*1.17
	}
	sp.f0 *= pt
	if v.FX == 2 || v.FX == 6 {
		sp.breath = 0
	}
	if v.FX == 3 || v.FX == 7 {
		sp.breath += 0.25
		sp.f0 *= 0.7
		sp.fs *= 0.88
	}
	text := list[k.idx]
	s = synthVoice(newSrng(len(text)*31+spk*7+line+len(f.Key)), text, sp, ternF(line == 2, 0.8, 0.15))
	s = sfVoiceFX(s, v.FX, newSrng(len(text)+spk))
	voiceCache.Lock()
	voiceCache.m[k] = s
	voiceCache.Unlock()
	return s
}

func sfVoiceFX(s *Smp, fx int, r *srng) *Smp {
	if fx == 0 || len(s.d) == 0 {
		return s
	}
	n := len(s.d)
	extra := 0
	if fx == 5 || fx == 7 || fx == 9 {
		extra = int(0.35 * sndRate)
	}
	b := make([]float64, n+extra)
	for i, x := range s.d {
		b[i] = float64(x)
	}
	switch fx {
	case 1:
		hp, lp := newBQ('h', 380, 0.7), newBQ('l', 3000, 0.7)
		for i := range b {
			y := lp.do(hp.do(b[i]))
			b[i] = math.Tanh(y*2.2) * 0.6
		}
		addNoiseBurst(b, r, 0, 0.012, 3000, 1, 0.25, 0.004)
		addNoiseBurst(b, r, float64(n)/sndRate-0.02, 0.015, 2500, 1, 0.2, 0.004)
	case 2:
		bp := newBQ('b', 1400, 0.8)
		for i := range b {
			t := float64(i) / sndRate
			b[i] = bp.do(b[i]*(0.55+0.45*math.Sin(2*math.Pi*95*t))) * 1.6
		}
	case 3:
		lp := newBQ('l', 2200, 0.7)
		ph := 0.0
		for i := range b {
			ph += (28 + 12*r.f()) / sndRate
			mod := 0.6 + 0.4*math.Abs(math.Sin(2*math.Pi*ph))
			b[i] = lp.do(math.Tanh(b[i]*mod*3.5)) * 0.7
		}
	case 4:
		hp := newBQ('h', 3500, 0.8)
		env := 0.0
		for i := range b {
			t := float64(i) / sndRate
			env += 0.01 * (math.Abs(b[i]) - env)
			b[i] = b[i]*(0.4+0.6*math.Sin(2*math.Pi*230*t)) + hp.do(r.n())*env*3
		}
	case 5, 9:
		d1, d2 := int(0.09*sndRate), int(0.19*sndRate)
		g := 0.45
		if fx == 9 {
			d1, d2, g = int(0.03*sndRate), int(0.06*sndRate), 0.35
		}
		src := append([]float64(nil), b...)
		for i := range b {
			if i >= d1 {
				b[i] += src[i-d1] * g
			}
			if i >= d2 {
				b[i] += src[i-d2] * g * 0.6
			}
		}
		if fx == 5 {
			for i := range b {
				t := float64(i) / sndRate
				b[i] *= 0.85 + 0.15*math.Sin(2*math.Pi*6*t)
			}
		}
	case 6:
		for i := range b {
			t := float64(i) / sndRate
			y := b[i] * math.Sin(2*math.Pi*55*t) * 2
			b[i] = math.Round(y*10) / 10
		}
	case 7:
		lp := newBQ('l', 1800, 0.7)
		d := int(0.12 * sndRate)
		src := append([]float64(nil), b...)
		for i := range b {
			y := math.Tanh(b[i] * 4)
			if i >= d {
				y += math.Tanh(src[i-d]*4) * 0.4
			}
			b[i] = lp.do(y) * 0.6
		}
	case 8:
		for i := range b {
			t := float64(i) / sndRate
			b[i] *= 0.7 + 0.3*math.Sin(2*math.Pi*17*t)
		}
	}
	return finish(b, 0.6)
}

func sfProfOf(u *UnitData) *sndProf {
	su := sfUnitByID[u.ID]
	p := &sndProf{melee: sSword, shoot: sLaser, death: sScream}
	if su == nil {
		return p
	}
	if v22FantasyFaction(su.f) {
		p.shoot = sBow
		switch u.Cat {
		case "ship":
			p.death, p.ship = sShipSink, true
		case "siege", "vehicle":
			p.death, p.melee, p.siege = sSiegeBreak, sBldHit, true
		case "herdable", "other":
			if su.Role == RHerd {
				p.death = sNone
			}
		}
		if su.Role == RBeast {
			p.melee = sBlunt
		}
		if u.Proj == 11 {
			p.shoot = sPlasma
		}
		return p
	}
	switch su.Role {
	case RTank, RWalker, RAssault, RSuper, RArtillery, RMobileAA, RLightVeh, RHarvester, RTrader:
		p.death, p.melee, p.siege = sExplode, sBldHit, false
		p.shoot = sLaserH
	case RFighter, RBomber, RGunship, RAirTrans, RCapital, RDetector:
		p.death = sExplode
	case RNavalLight, RNaval, RNavalHeavy, RNavalAA, RTransport, RFisher:
		p.death, p.ship = sShipSink, false
	case RMelee, RBeast:
		p.melee = sStab
	case RHerd:
		p.death = sNone
	}
	if u.Proj == 11 {
		p.shoot = sPlasma
	}
	return p
}
