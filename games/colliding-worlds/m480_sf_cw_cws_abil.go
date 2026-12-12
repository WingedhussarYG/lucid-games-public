package main

import "math"

var (
	pozaCLiposo = hexc(0x80d0ff)
	pozaCMind   = hexc(0xc060ff)
	pozaCRad    = hexc(0x90ff40)
	pozaCFire   = hexc(0xff8030)
	pozaCRed    = hexc(0xff4030)
	pozaCChron  = hexc(0x60c8ff)
	pozaCEng    = hexc(0xffd060)
)

func pozaAbilities(key string) []*SFAbility {
	capture := SFAbility{Key: "poza_capture", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 1, Range: 3.5, Col: pozaCEng}
	bomb := SFAbility{Key: "poza_kusenev", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 8, Range: 1.6, Radius: 1.3, Dmg: 320, Dur: 4, Col: pozaCFire,
		Est: true}
	mc := SFAbility{Key: "poza_bezifo", Name: "항목", Kind: AbControl, Tgt: AtEnemy, Energy: 100, Cool: 6, Range: 8, Col: pozaCMind}
	strike := func(key, name, orig string, n int, dmg, delay, cool float64) SFAbility {
		return SFAbility{Key: key, Name: name, Kind: AbCustom, Tgt: AtGround, Cool: cool, Range: 10, Radius: 1.6, Dmg: dmg, Dur: delay, Count: n, Col: pozaCRed, Orig: orig, Est: true}
	}
	var out []SFAbility
	switch key {
	case "poza_engineer":
		out = append(out, capture,
			SFAbility{Key: "poza_repair", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 1, Range: 3.5, Col: pozaCEng})
	case "poza_dasesar":
		out = append(out, capture,
			SFAbility{Key: "poza_bunker", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 60, Range: 4, Col: pozaCEng})
	case "poza_liposo":
		out = append(out, SFAbility{Key: "poza_buzifal", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 20, Radius: 4.5, Dur: 20, Mul: 1.6, Col: pozaCLiposo})
	case "poza_kepa":
		out = append(out, bomb)
	case "poza_gizatob":
		out = append(out, SFAbility{Key: "poza_sadurop", Name: "항목", Kind: AbBlink, Tgt: AtGround, Cool: 12, Range: 16, Col: pozaCChron}, bomb)
	case "poza_mindcommando":
		c4 := bomb
		c4.Key, c4.Name, c4.Dmg, c4.Dur, c4.Cool, c4.Orig = "poza_sepa4", "항목", 900, 1, 12, "세계관"
		out = append(out, mc, c4)
	case "poza_vampcorps":
		out = append(out, mc,
			SFAbility{Key: "poza_sipifa", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 20, Radius: 3, Dmg: 140, Only: OnlyBio, Col: pozaCMind})
	case "poza_zulekan":
		out = append(out, SFAbility{Key: "poza_tudupag", Name: "항목", Kind: AbStorm, Tgt: AtSelf, Cool: 25, Radius: 2.6, Dmg: 180, Dur: 8, Only: OnlyBio, Col: pozaCRad})
	case "poza_dozasa":
		out = append(out, strike("poza_rakemot", "항목", "", 3, 420, 3, 40))
	case "poza_lulana":
		out = append(out, strike("poza_ordnance", "항목", "", 1, 1100, 4, 50),
			SFAbility{Key: "poza_tukalez", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 35, Range: 10, Stun: 18, Only: OnlyMech, Col: pozaCRed,
				Est: true})
	case "poza_ginoze":
		out = append(out, SFAbility{Key: "poza_roar", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 20, Radius: 3, Stun: 3, Only: OnlyBio, Col: hexc(0xffe0a0),
			Est: true})
	case "poza_mortar":
		out = append(out, SFAbility{Key: "poza_terega", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 10, Range: 4.5, Radius: 1.4, Dmg: 80, Bld: true, Col: pozaCFire,
			Est: true})
	case "poza_loru":
		out = append(out, SFAbility{Key: "poza_basedeploy", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 3, Col: pozaCEng})
	case "poza_fasane":
		out = append(out, SFAbility{Key: "poza_outpost", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 3, Col: pozaCEng,
			Est: true})
	case "poza_drone":
		out = append(out, SFAbility{Key: "poza_sinabul", Name: "항목", Kind: AbCustom, Tgt: AtEnemy, Cool: 1, Range: 1.6, Dmg: 0.6, Stun: 4, Only: OnlyMech, Col: pozaCRed})
	case "poza_dovagi":
		out = append(out, SFAbility{Key: "poza_fominoz", Name: "항목", Kind: AbBlink, Tgt: AtGround, Cool: 15, Range: 7, Col: hexc(0xffd0a0)})
	case "poza_ruronid":
		out = append(out, SFAbility{Key: "poza_slingpad", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 6, Range: 10, Radius: 1.5, Col: hexc(0xffd0a0)})
	case "poza_rerobid":
		out = append(out, SFAbility{Key: "poza_evacuate", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 3, Col: hexc(0xffd0a0)})
	case "poza_hammer":
		out = append(out, SFAbility{Key: "poza_leech", Name: "항목", Kind: AbCustom, Tgt: AtEnemy, Cool: 25, Range: 6, Dmg: 90, Dur: 25, Mul: 1.35, Only: OnlyMech, Col: pozaCRad})
	case "poza_v4":
		out = append(out,
			SFAbility{Key: "poza_precision", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 40, Dur: 20, Mul: 1.6, Col: pozaCRed},
			SFAbility{Key: "poza_multiwar", Name: "항목", Kind: AbStorm, Tgt: AtGround, Cool: 30, Range: 14, Radius: 2.6, Dmg: 230, Dur: 3, Col: pozaCFire})
	case "poza_nido":
		out = append(out,
			SFAbility{Key: "poza_selfrepair", Name: "항목", Kind: AbHeal, Tgt: AtSelf, Cool: 30, Dmg: 260, Col: hexc(0x70ff90), Est: true},
			SFAbility{Key: "poza_harpoon", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 20, Range: 7, Push: -5, Stun: 1, Only: OnlyMech, Col: pozaCLiposo,
				Add: true})
	case "poza_folule":
		out = append(out, SFAbility{Key: "poza_ranepig", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 40, Dur: 10, Spd: 2, Col: pozaCFire,
			Add: true})
	case "poza_mig":
		out = append(out, SFAbility{Key: "poza_labo", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 20, Dmg: 0.3, Col: hexc(0xa0d0ff),
			Est: true})
	case "poza_siege":
		out = append(out, SFAbility{Key: "poza_kesoroz", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 6, Unit: "poza_siege_d", Count: 1, Col: hexc(0xffd0a0)})
	case "poza_siege_d":
		out = append(out, SFAbility{Key: "poza_ralate", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 6, Unit: "poza_siege", Count: 1, Col: hexc(0xffd0a0)})
	case "poza_zodatu", "poza_dozusa":
		out = append(out, SFAbility{Key: "poza_submerge", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Passive: true, Col: hexc(0x70a0c0)})
	case "poza_rulisi":
		out = append(out, SFAbility{Key: "poza_submerge", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Passive: true, Col: hexc(0x70a0c0)},
			SFAbility{Key: "poza_vasazaf", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 30, Range: 8, Dmg: 420, Col: hexc(0xb0e0ff)})
	case "poza_stingray":
		out = append(out, SFAbility{Key: "poza_banopir", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 20, Radius: 3, Dmg: 130, Col: pozaCLiposo,
			Est: true})
	case "poza_bulwark":
		out = append(out, SFAbility{Key: "poza_zunibap", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 30, Range: 16, Radius: 3, Dmg: 260, Dur: 3, Count: 6, Col: pozaCFire,
			Add: true})
	case "poza_grinder":
		out = append(out, SFAbility{Key: "poza_milurit", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 25, Dur: 6, Spd: 1.6, Mul: 1.3, Col: pozaCRed,
			Est: true})
	}
	res := make([]*SFAbility, len(out))
	for i := range out {
		a := out[i]
		res[i] = &a
	}
	return res
}

func init() {
	for k, d := range map[string]string{
		"poza_capture":    "",
		"poza_repair":     "",
		"poza_bunker":     "",
		"poza_buzifal":    "",
		"poza_kusenev":    "",
		"poza_sepa4":      "",
		"poza_rakemot":    "",
		"poza_ordnance":   "",
		"poza_basedeploy": "",
		"poza_outpost":    "",
		"poza_sinabul":    "",
		"poza_slingpad":   "",
		"poza_evacuate":   "태운 병력을 모두 내려놓습니다.",
		"poza_leech":      "",
		"poza_labo":       "",
		"poza_kesoroz":    "",
		"poza_zunibap":    "",
	} {
		sfAbCustomDesc[k] = d
	}

	prevG := sfGarrisonRule
	sfGarrisonRule = func(g *Game, u, b *Ent) (int, bool) {
		if u != nil && b != nil && b.T == EUnit && b.U != nil && (b.U.Int == "SF_POZA_TIZUSIK" || b.U.Int == "SF_POZA_RURONID") {
			if u.U != nil && u.U.Cat != "infantry" && u.U.Cat != "archer" && u.U.Cat != "villager" && u.U.Cat != "monk" && u.U.Cat != "medic" {
				return 0, true
			}
		}
		return prevG(g, u, b)
	}
	sfAbCustom["poza_capture"] = pozaDoCapture
	sfAbCustom["poza_repair"] = pozaDoRepair
	sfAbCustom["poza_bunker"] = pozaDoBunker
	sfAbCustom["poza_buzifal"] = pozaDoCoilCharge
	sfAbCustom["poza_kusenev"] = pozaDoBomb
	sfAbCustom["poza_sepa4"] = pozaDoBomb
	sfAbCustom["poza_rakemot"] = pozaDoStrike
	sfAbCustom["poza_ordnance"] = pozaDoStrike
	sfAbCustom["poza_basedeploy"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		return pozaDeploy(g, e, BTownCenter, a.Col)
	}
	sfAbCustom["poza_outpost"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		return pozaDeploy(g, e, BMining, a.Col)
	}
	sfAbCustom["poza_sinabul"] = pozaDoLatch
	sfAbCustom["poza_slingpad"] = pozaDoManCannon
	sfAbCustom["poza_evacuate"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		if len(e.Inside) == 0 {
			return false
		}
		return g.eject(e, 0) > 0
	}
	sfAbCustom["poza_leech"] = pozaDoLeech
	sfAbCustom["poza_labo"] = pozaDoLABO
	sfAbCustom["poza_kesoroz"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		if !g.Map.Passable(int(e.X), int(e.Y), false) {
			if e.Owner == g.Human {
				g.msg("여기에는 내려앉을 수 없습니다.", hexc(0xff9070))
			}
			return false
		}
		return zraV17Morph(g, e, a.Unit, a.Col)
	}
	sfAbCustom["poza_ralate"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		return zraV17Morph(g, e, a.Unit, a.Col)
	}
	sfAbCustom["poza_zunibap"] = pozaDoSacMissile

	sfAbCustomAI["poza_capture"] = func(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		if b := pozaEnemyBld(g, p, e.X, e.Y, 6, false); b != nil {
			return g.CmdAbility(e, ab.Key, b.CX(), b.CY(), nil)
		}
		return false
	}
	sfAbCustomAI["poza_kusenev"] = pozaAIBomb
	sfAbCustomAI["poza_sepa4"] = pozaAIBomb
	sfAbCustomAI["poza_rakemot"] = pozaAIStrike
	sfAbCustomAI["poza_ordnance"] = pozaAIStrike
	sfAbCustomAI["poza_zunibap"] = pozaAIStrike
	sfAbCustomAI["poza_buzifal"] = func(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		if len(pozaOwnBlds(g, e, BDefVeh, ab.Radius)) > 0 && g.aiEnemiesNear(p, e.X, e.Y, 9) > 0 {
			return g.CmdAbility(e, ab.Key, e.X, e.Y, nil)
		}
		return false
	}
	sfAbCustomAI["poza_bunker"] = func(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		if g.aiEnemiesNear(p, e.X, e.Y, 8) >= 2 && len(pozaOwnBlds(g, e, BTower, 5)) == 0 {
			return g.CmdAbility(e, ab.Key, e.X+1, e.Y+1, nil)
		}
		return false
	}
	sfAbCustomAI["poza_sinabul"] = func(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		if t := g.aiAbTarget(p, e, ab, 7, func(o *Ent) float64 {
			if o.Flies() || o.IsShip() {
				return 0
			}
			return o.St.HP
		}); t != nil {
			return g.CmdAbility(e, ab.Key, t.X, t.Y, t)
		}
		return false
	}
	sfAbCustomAI["poza_leech"] = func(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		if t := g.aiAbTarget(p, e, ab, ab.Range+2, func(o *Ent) float64 {
			if o.Flies() {
				return 0
			}
			return o.St.HP
		}); t != nil {
			return g.CmdAbility(e, ab.Key, t.X, t.Y, t)
		}
		return false
	}
	sfAbCustomAI["poza_labo"] = func(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		if e.HP < e.St.HP*0.35 {
			return g.CmdAbility(e, ab.Key, e.X, e.Y, nil)
		}
		return false
	}
	sfAbCustomAI["poza_kesoroz"] = func(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		if pozaEnemyBld(g, p, e.X, e.Y, 11, true) != nil && g.aiEnemiesNear(p, e.X, e.Y, 5) == 0 {
			return g.CmdAbility(e, ab.Key, e.X, e.Y, nil)
		}
		return false
	}
}

func pozaFootDist(b *Ent, x, y float64) float64 {
	x0, y0 := b.X, b.Y
	x1, y1 := b.X+float64(b.fw()), b.Y+float64(b.fh())
	dx := math.Max(0, math.Max(x0-x, x-x1))
	dy := math.Max(0, math.Max(y0-y, y-y1))
	return math.Hypot(dx, dy)
}

func pozaBldAt(g *Game, x, y, r float64, ok func(b *Ent) bool) *Ent {
	var best *Ent
	bd := r
	g.near(x, y, r+4, func(o *Ent) bool {
		if o.T == EBuilding && !o.Dead && ok(o) {
			if d := pozaFootDist(o, x, y); d <= bd {
				best, bd = o, d
			}
		}
		return false
	})
	return best
}

func pozaEnemyBld(g *Game, p *Player, x, y, r float64, any bool) *Ent {
	return pozaBldAt(g, x, y, r, func(b *Ent) bool {
		if b.Owner < 0 || !p.Enemy(b.Owner) || !b.Built || !g.VisibleTo(p, b) {
			return false
		}
		return any || (b.BK != BWall && b.BK != BGate && b.BK != BWonder)
	})
}

func pozaOwnBlds(g *Game, e *Ent, k BKind, r float64) []*Ent {
	var out []*Ent
	g.near(e.X, e.Y, r+3, func(o *Ent) bool {
		if o.T == EBuilding && !o.Dead && o.Built && o.Owner == e.Owner && o.BK == k && pozaFootDist(o, e.X, e.Y) <= r {
			out = append(out, o)
		}
		return false
	})
	return out
}

func pozaDoCapture(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	p := g.P[e.Owner]
	b := pozaBldAt(g, x, y, 2.5, func(b *Ent) bool {
		return b.Owner >= 0 && p.Enemy(b.Owner) && b.BK != BWall && b.BK != BGate && pozaFootDist(b, e.X, e.Y) <= 1.8
	})
	if b == nil {
		if e.Owner == g.Human {
			g.msg("곁에 빼앗을 적 건물이 없습니다.", hexc(0xff9070))
		}
		return false
	}
	old := b.Owner
	g.eject(b, 0)
	g.convertOwner(b, e.Owner)
	for _, o := range g.Kuli {
		if !o.Dead && o.Tgt == b.ID && o.Owner == e.Owner {
			o.Ord, o.Tgt = OIdle, 0
		}
	}
	g.dirty = true
	g.FX = append(g.FX, &FX{X: b.CX(), Y: b.CY(), Z: 1, Dur: 1.6, Kind: 2, Text: "점령", Col: p.Color})
	if old == g.Human {
		g.msg("건물을 빼앗겼습니다!", hexc(0xff8080))
	}
	g.removeQuiet(e)
	return true
}

func pozaDoRepair(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	b := pozaBldAt(g, x, y, 2.5, func(b *Ent) bool {
		return g.Allied(e.Owner, b.Owner) && b.Built && b.HP < b.St.HP && pozaFootDist(b, e.X, e.Y) <= 1.8
	})
	if b == nil {
		if e.Owner == g.Human {
			g.msg("곁에 고칠 아군 건물이 없습니다.", hexc(0xff9070))
		}
		return false
	}
	b.HP = b.St.HP
	g.abFXAdd(afxPulse, b.CX(), b.CY(), b.CX(), b.CY(), 1.2, a.Col, 1.0)
	g.removeQuiet(e)
	return true
}

func pozaDoBunker(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	p := g.P[e.Owner]
	for _, d := range [][2]int{{0, 0}, {1, 0}, {0, 1}, {-1, 0}, {0, -1}, {1, 1}, {-1, -1}, {1, -1}, {-1, 1}} {
		tx, ty := int(x)+d[0], int(y)+d[1]
		if g.CanPlace(p, BTower, tx, ty) {
			b := g.PlaceBuilding(e.Owner, BTower, tx, ty, true)
			if b != nil {
				g.FX = append(g.FX, &FX{X: b.CX(), Y: b.CY(), Dur: 0.8, Kind: 5, Col: a.Col})
				g.dirty = true
				return true
			}
		}
	}
	if e.Owner == g.Human {
		g.msg("벙커를 세울 자리가 없습니다.", hexc(0xff9070))
	}
	return false
}

func pozaDoCoilCharge(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	cs := pozaOwnBlds(g, e, BDefVeh, a.Radius)
	if len(cs) == 0 {
		if e.Owner == g.Human {
			g.msg("곁에 방전탑이 없습니다.", hexc(0xff9070))
		}
		return false
	}
	for _, b := range cs {
		s := g.abSt(b)
		s.AtkT, s.AtkMul = g.Time+a.Dur, a.Mul
		g.abFXAdd(afxBolt, e.X, e.Y, b.CX(), b.CY(), 0, a.Col, 0.9)
		g.abFXAdd(afxPulse, b.CX(), b.CY(), b.CX(), b.CY(), 0.8, a.Col, 1.2)
	}
	g.snd(sLaserH, e.X, e.Y, e.Owner)
	return true
}

func pozaDoBomb(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if t == nil {
		best := math.Inf(1)
		g.near(x, y, 3, func(o *Ent) bool {
			if !o.Dead && o.Owner >= 0 && o != e && o.T != ENature {
				d := math.Hypot(o.CX()-x, o.CY()-y)
				if d < 1.5+float64(o.fw())*.4 && d < best {
					best, t = d, o
				}
			}
			return false
		})
	}
	if t == nil {
		return false
	}
	state := zraV17St(g, t)
	state.Bombs = append(state.Bombs, zraV17Bomb{Owner: e.Owner, Caster: e.ID, At: g.Time + math.Max(.3, a.Dur), Damage: a.Dmg, Radius: a.Radius, Col: a.Col})
	g.FX = append(g.FX, &FX{X: t.CX(), Y: t.CY(), Z: .5, Dur: 1.2, Kind: 2, Text: "폭탄 설치", Col: a.Col})
	return true
}

func pozaDoStrike(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	n := max(1, a.Count)
	for i := 0; i < n; i++ {
		hx, hy := x, y
		if n > 1 {
			an := float64(i)*2.4 + e.Dir
			hx, hy = x+math.Cos(an)*0.6*float64(i), y+math.Sin(an)*0.6*float64(i)
		}
		g.Sup = append(g.Sup, &SupFX{Kind: SupStrike, Owner: e.Owner, X: hx, Y: hy, T0: g.Time, T1: g.Time + a.Dur + 0.35*float64(i), Dmg: a.Dmg, Rad: a.Radius, Col: a.Col})
	}
	g.abFXAdd(afxBeam, e.X, e.Y, x, y, 0, a.Col, 1.2)
	return true
}

func pozaDoSacMissile(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if e.HP < e.St.HP*0.25 {
		return false
	}
	e.HP -= e.St.HP * 0.15
	n := max(1, a.Count)
	for i := 0; i < n; i++ {
		an := float64(i) * 2.4
		d := a.Radius * 0.6 * math.Sqrt(float64(i)/float64(n))
		g.Sup = append(g.Sup, &SupFX{Kind: SupStrike, Owner: e.Owner, X: x + math.Cos(an)*d, Y: y + math.Sin(an)*d, T0: g.Time, T1: g.Time + a.Dur + 0.2*float64(i), Dmg: a.Dmg, Rad: 1.4, Col: a.Col})
	}
	return true
}

func pozaDeploy(g *Game, e *Ent, k BKind, col RGB) bool {
	p := g.P[e.Owner]
	s := bdefs[k].Size
	bx, by := int(e.X)-s/2, int(e.Y)-s/2
	for _, d := range [][2]int{{0, 0}, {1, 0}, {0, 1}, {-1, 0}, {0, -1}, {1, 1}, {-1, -1}, {1, -1}, {-1, 1}} {
		tx, ty := bx+d[0], by+d[1]
		if g.CanPlace(p, k, tx, ty) {
			g.removeQuiet(e)
			b := g.PlaceBuilding(e.Owner, k, tx, ty, true)
			if b != nil {
				g.FX = append(g.FX, &FX{X: b.CX(), Y: b.CY(), Dur: 1.0, Kind: 5, Col: col})
			}
			g.dirty = true
			return true
		}
	}
	if e.Owner == g.Human {
		g.msg("여기에는 전개할 수 없습니다.", hexc(0xff9070))
	}
	return false
}

func pozaDoLatch(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if t == nil || t.Flies() || t.IsShip() || !abMech(t) {
		return false
	}
	s := zraV17St(g, t)
	if s.DroneDPS > 0 {
		return false
	}
	s.DroneOwner, s.DroneUID, s.DroneDPS = e.Owner, e.U.ID, math.Max(10, t.St.HP*.06)
	g.FX = append(g.FX, &FX{X: t.X, Y: t.Y, Z: 1, Dur: 1.4, Kind: 2, Text: "드론 부착", Col: a.Col})
	g.removeQuiet(e)
	return true
}

func pozaDoManCannon(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	ids := append([]int(nil), e.Inside...)
	if len(ids) == 0 || !g.Map.Passable(int(x), int(y), false) {
		return false
	}
	g.eject(e, 0)
	for i, id := range ids {
		o := g.byID[id]
		if o == nil || o.Dead || o.In != 0 {
			continue
		}
		an := float64(i)*2.4 + 0.3
		d := 0.5 * math.Sqrt(float64(i))
		nx, ny := x+math.Cos(an)*d, y+math.Sin(an)*d
		if !g.Map.Passable(int(nx), int(ny), false) {
			nx, ny = x, y
		}
		g.abFXAdd(afxBeam, e.X, e.Y, nx, ny, 0, a.Col, 0.6)
		o.X, o.Y = nx, ny
		o.Path, o.Ord = nil, OIdle
		g.FX = append(g.FX, &FX{X: nx, Y: ny, Dur: 0.5, Kind: 5, Col: a.Col})
	}
	g.snd(sExplode, e.X, e.Y, e.Owner)
	return true
}

func pozaDoLeech(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if t == nil {
		return false
	}
	g.abFXAdd(afxBeam, e.X, e.Y, t.X, t.Y, 0, a.Col, 1.0)
	g.abHurt(e.Owner, e.ID, t, a.Dmg)
	e.HP = math.Min(e.St.HP, e.HP+a.Dmg)
	s := g.abSt(e)
	s.AtkT, s.AtkMul = g.Time+a.Dur, a.Mul
	g.abFXAdd(afxPulse, e.X, e.Y, e.X, e.Y, 0.6, a.Col, 1.0)
	return true
}

func pozaDoLABO(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	var best *Ent
	bd := math.Inf(1)
	for _, o := range g.Kuli {
		if o.T == EBuilding && !o.Dead && o.Built && o.Owner == e.Owner && o.BK == BAirbase {
			if d := math.Hypot(o.CX()-e.X, o.CY()-e.Y); d < bd {
				best, bd = o, d
			}
		}
	}
	if best == nil {
		return false
	}
	e.HP = math.Min(e.St.HP, e.HP+e.St.HP*a.Dmg)
	s := g.abSt(e)
	s.SpdT, s.SpdMul = g.Time+8, 1.6
	g.CmdMove(e, best.CX(), best.CY())
	return true
}

func pozaAIBomb(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
	if b := pozaEnemyBld(g, p, e.X, e.Y, 5, false); b != nil {
		px, py := b.CX(), b.CY()
		dx, dy := e.X-px, e.Y-py
		if d := math.Hypot(dx, dy); d > 0.1 {
			r := float64(b.fw()) * 0.5
			px, py = px+dx/d*r, py+dy/d*r
		}
		return g.CmdAbility(e, ab.Key, px, py, nil)
	}
	if t := g.aiNearestEnemy(p, e, 4); t != nil && !t.Flies() {
		return g.CmdAbility(e, ab.Key, t.X, t.Y, nil)
	}
	return false
}

func pozaAIStrike(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
	if b := pozaEnemyBld(g, p, e.X, e.Y, ab.Range+1, false); b != nil {
		return g.CmdAbility(e, ab.Key, b.CX(), b.CY(), nil)
	}
	x, y, sc := g.aiAbCluster(p, e, &SFAbility{Radius: 2.5}, ab.Range+1)
	if sc >= 3 {
		return g.CmdAbility(e, ab.Key, x, y, nil)
	}
	return false
}
