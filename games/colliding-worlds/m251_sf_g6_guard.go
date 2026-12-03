package main

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	generatorRadius = 7.5

	genShFrac  = 0.4
	genAbsorb  = 0.5
	genDelay   = 5.0
	genBase    = 1.0
	genPct     = 0.03
	genFade    = 0.25
	powerBonus = 1.1
)

var (
	colGenRing = color.NRGBA{120, 225, 255, 255}
	colPowRing = color.NRGBA{255, 205, 90, 255}
)

const fantasyGenHidden = true

func sfGuardFacF(f *SFFaction) bool {
	return f != nil && f.Key != "kabilavanguard" && f.Key != "kabilafleet" && f.Key != "irkein" && !(fantasyGenHidden && v22FantasyFaction(f))
}
func sfPowerFacF(f *SFFaction) bool { return sfGuardFacF(f) }

func sfGuardFac(p *Player) bool    { return p != nil && p.Civ != nil && sfGuardFacF(p.Civ.SF) }
func sfPowerGenFac(p *Player) bool { return p != nil && p.Civ != nil && sfPowerFacF(p.Civ.SF) }
func sfGuardKind(p *Player) BKind  { return BShieldGen }

func sfPowerGenKind(p *Player) BKind {
	if p == nil || p.Civ == nil {
		return -1
	}
	return sfPowerGenKindF(p.Civ.SF)
}

func sfPowerGenKindF(f *SFFaction) BKind {
	if f != nil {
		if k, found := publicPowerSites[f.Key]; found {
			return k
		}
	}
	if !sfPowerFacF(f) {
		return -1
	}
	if f.Franchise == "stp" {
		if _, named := f.BldName[BSpecA]; named && sfBldOK(f, BSpecA) && strings.Contains(sfBldName(f, BSpecA), "전력 코어") {
			return BSpecA
		}
	}
	return BPowerGen
}

func g6BldOK(f *SFFaction, k BKind) bool {
	switch k {
	case BShieldGen:
		return sfGuardFacF(f)
	case BPowerGen:
		return sfPowerGenKindF(f) == BPowerGen
	}
	return false
}

func g6FactionSetup(f *SFFaction) {
	for _, k := range []BKind{BShieldGen, BPowerGen} {
		if !g6BldOK(f, k) {
			continue
		}
		if f.BldName == nil {
			f.BldName = map[BKind]string{}
		}
		if f.BldDesc == nil {
			f.BldDesc = map[BKind]string{}
		}
		if _, ok := f.BldName[k]; !ok {
			f.BldName[k] = g6BldName(f, k)
		}
		if _, ok := f.BldDesc[k]; !ok {
			f.BldDesc[k] = g6BldDesc(f, k)
		}
	}
}

func g6BldName(f *SFFaction, k BKind) string {
	switch k {
	case BShieldGen:
		switch f.Franchise {
		case "exu":
			return "역장 방벽 발생기"
		case "ryp":
			return "역장 실드 발생기"
		}
		return "실드 발생기"
	case BPowerGen:
		if n := g9PowerName(f); n != "" {
			return n
		}
		switch f.Key {
		case "barbarians":
			return "고철 발전기"
		case "hellhost":
			return "균열 발전기"
		case "kabilafleet":
			return "생체 전기 낭"
		}
		return "발전기"
	}
	return ""
}

func g6BldDesc(f *SFFaction, k BKind) string {
	switch k {
	case BShieldGen:
		switch f.Franchise {
		case "exu":
			return "역장 방벽 방사탑이 둘레(반지름 7.5칸) 아군 유닛·건물에 역장 방벽를 펼칩니다. 실드는 맞을 때마다 피해의 절반을 막고, 한동안 맞지 않으면 다시 찹니다. (게임용 추가)"
		case "ryp":
			return "역장 실드 발생기가 둘레(반지름 7.5칸) 아군 유닛·건물을 실드로 감쌉니다. 실드는 맞을 때마다 피해의 절반을 막고, 한동안 맞지 않으면 다시 찹니다. (게임용 추가)"
		}
		return "접시형 방사기가 둘레(반지름 7.5칸) 아군 유닛·건물에 에너지 실드를 씌웁니다. 실드는 맞을 때마다 피해의 절반을 막고, 한동안 맞지 않으면 다시 찹니다."
	case BPowerGen:
		if d := g9PowerDesc(f); d != "" {
			return d
		}
		if f.Key == "barbarians" {
			return "덜컹거리는 고철 발전기. 둘레(반지름 7.5칸) 아군 건물의 효율을 10% 높입니다(생산·연구 속도, 자원 하차량, 사격 속도). 여러 발전기가 겹쳐도 한 번만."
		}
		return "둘레(반지름 7.5칸) 아군 건물의 효율을 10% 높입니다(생산·연구 속도, 자원 하차량, 사격 속도). 여러 발전기가 겹쳐도 한 번만. (게임용 추가)"
	}
	return ""
}

func g6DescMore(f *SFFaction, k BKind, d string) string {
	if k != sfPowerGenKindF(f) {
		return d
	}
	if b := g6BlightDesc(f, k); b != "" && !strings.Contains(d, b) {
		d = d + "\n" + b
	}
	if k == BPowerGen {

		if !strings.Contains(d, "10%") {
			return d + "\n" + g6BldDesc(f, k)
		}
		return d
	}
	return fmt.Sprintf("%s 발전기: 둘레(반지름 7.5칸) 아군 건물 효율 +10%%(생산·연구·자원 하차·사격, 겹치지 않음).", d)
}

func (g *Game) powerMul(b *Ent) float64 {
	if b != nil && b.g6&g6Boost != 0 {
		return powerBonus
	}
	return 1
}

func powerBoostK(k BKind) bool { return !isFieldK(k) && wallFam(k) == 0 }

func (r *Renderer) drawGenDome(dst *ebiten.Image, g *Game, e *Ent) {
	c := colGenRing
	if p := g.P[e.Owner]; p.Civ.SF != nil && p.Civ.SF.Franchise == "exu" {
		c = color.NRGBA{170, 200, 255, 255}
	} else if p.Civ.SF != nil && p.Civ.SF.Franchise == "ryp" {
		c = color.NRGBA{150, 170, 255, 255}
	}
	pulse := 0.5 + 0.5*math.Sin(r.clock*1.7+float64(e.ID))
	r.drawDome(dst, e.CX(), e.CY(), generatorRadius, 0.32, color.NRGBA{c.R, c.G, c.B, uint8(9 + 5*pulse)}, color.NRGBA{c.R, c.G, c.B, uint8(38 + 30*pulse)}, 1.2)
	r.drawDome(dst, e.CX(), e.CY(), 1.05, 1.0, color.NRGBA{c.R, c.G, c.B, uint8(22 + 14*pulse)}, color.NRGBA{c.R, c.G, c.B, uint8(80 + 40*pulse)}, 1.2)
}

func (g *Game) g6DrawPlaceFields(dst *ebiten.Image, r *Renderer, p *Player, k BKind, px, py int) {
	if p.Civ.SF == nil || isWallK(k) {
		return
	}
	s := float64(bldSize(p.Civ, k))
	cx, cy := float64(px)+s/2, float64(py)+s/2
	ring := func(kind BKind, c color.NRGBA, preview bool) {
		for _, e := range g.Kuli {
			if e.T == EBuilding && e.BK == kind && e.Owner == p.ID && !e.Dead {
				a := uint8(150)
				if !e.Built {
					a = 70
				}
				if !preview {
					a /= 2
				}
				r.drawWorldCircle(dst, e.CX(), e.CY(), generatorRadius, color.NRGBA{c.R, c.G, c.B, a}, 1.4)
			}
		}
		if preview {
			r.drawDome(dst, cx, cy, generatorRadius, 0, color.NRGBA{c.R, c.G, c.B, 26}, color.NRGBA{}, 0)
			r.drawWorldCircle(dst, cx, cy, generatorRadius, color.NRGBA{c.R, c.G, c.B, 220}, 1.8)
		}
	}
	if sfGuardFac(p) && k == BShieldGen {
		ring(BShieldGen, colGenRing, true)
	}
	if pk := sfPowerGenKind(p); pk >= 0 && powerBoostK(k) {
		ring(pk, colPowRing, k == pk)
	}
}

func (a *App) shotG6Gen(sc string, cx, cy float64, spawn func(n int, gx, gy float64) []*Ent, selOnly func(es ...*Ent)) {
	g := a.game
	p := g.P[g.Human]
	h := &a.ui.hud
	tick := func() {
		g.g6.acc = g6Step
		g.updateG6(0)
	}
	switch sc {
	case "gen":
		x, y, _ := g.Map.FreeNear(int(cx+2), int(cy+2), false)
		gen := g.PlaceBuilding(p.ID, BShieldGen, x, y, true)
		us := spawn(8, 1.5, 1.6)
		tick()
		var foe *Ent
		for _, e := range g.Kuli {
			if e.Owner >= 0 && e.Owner != p.ID && e.T == EUnit && !e.Dead && e.St != nil && e.St.Atk > 0 {
				foe = e
				break
			}
		}
		for _, e := range g.Kuli {
			if e.Owner == p.ID && !e.Dead && e.g6&g6Guard != 0 {
				e.Shield = e.St.HP * genShFrac
			}
		}
		g6ShotGlow = true
		hit := []*Ent{us[1], us[2], us[5], g.townCenter(p.ID)}
		for i, e := range hit {
			if e == nil || foe == nil {
				continue
			}
			for k := 0; k < 3+i; k++ {
				g.dealDamage(foe.Owner, foe.ID, foe.St, e, 1)
			}
			if e.T == EBuilding {
				e.HP -= e.St.HP * 0.08
				e.Shield *= 0.6
			}
		}
		selOnly(us[1])
		a.r.CenterOn(gen.CX()-0.5, gen.CY()-1)
	case "power":
		pk := sfPowerGenKind(p)
		if pk < 0 {
			return
		}
		x, y, _ := g.Map.FreeNear(int(cx+2), int(cy+1), false)
		pw := g.PlaceBuilding(p.ID, pk, x, y, true)
		bx, by, _ := g.Map.FreeNear(int(pw.X)+bldSize(p.Civ, pk)+1, int(pw.Y), false)
		b := g.PlaceBuilding(p.ID, BBarracks, bx, by, true)
		tick()
		selOnly(b)

		h.placing = pk
		sx, sy := pw.CX()-6, pw.CY()+4
		shotMouse = &[2]float64{sx, sy}
		a.r.CenterOn(pw.CX()-2, pw.CY()+1)
	}
}

const (
	relicGoldRate   = 0.5
	powerBlightStep = 0.5
)

var colPowBlight = hexc(0xa030c0)

func init() { sfTickHooks = append(sfTickHooks, g6PowerBlightTick) }

func sfPowerBlightFacF(f *SFFaction) bool {
	return f != nil && (f.Key == "kdaux" || f.Key == "hellhost") && sfPowerGenKindF(f) >= 0
}

func powerBlightRate(p *Player) float64 {
	if p == nil || p.Civ == nil || !sfPowerBlightFacF(p.Civ.SF) {
		return 0
	}
	return math.Max(0, relicGoldRate*(1+p.Eco.RelicGold))
}

func g6PowerBlightTick(g *Game, dt float64) {
	n := math.Floor(g.Time / powerBlightStep)
	if dt <= 0 || n == math.Floor((g.Time-dt)/powerBlightStep) {
		return
	}
	g.powerBlight(powerBlightStep, int(n)%2 == 0)
}

func (g *Game) powerBlight(secs float64, fx bool) {
	type hit struct {
		rate  float64
		owner int
	}
	var hits map[*Ent]hit
	var order []*Ent
	for _, b := range g.Kuli {
		if b.T != EBuilding || b.Dead || !b.Built || b.Owner < 0 || b.Owner >= len(g.P) {
			continue
		}
		p := g.P[b.Owner]
		rate := powerBlightRate(p)
		if rate <= 0 || b.BK != sfPowerGenKind(p) {
			continue
		}
		cx, cy := b.CX(), b.CY()
		g.near(cx, cy, generatorRadius, func(o *Ent) bool {
			if o.T != EUnit || o.Dead || o.In != 0 || o.HP <= 0 || o.St == nil || o.Owner < 0 || o.Owner >= len(g.P) || !p.Enemy(o.Owner) {
				return false
			}
			if math.Hypot(o.X-cx, o.Y-cy) > generatorRadius || g.P[o.Owner].Eco.Invincible {
				return false
			}
			if hits == nil {
				hits = map[*Ent]hit{}
			}
			h, ok := hits[o]
			if !ok {
				order = append(order, o)
			}
			if !ok || rate > h.rate {
				hits[o] = hit{rate, b.Owner}
			}
			return false
		})
	}
	for _, o := range order {
		h := hits[o]
		o.HP -= g.shieldAbsorb(o, h.rate*secs)
		if fx {
			g.abFXAdd(afxPulse, o.X, o.Y, o.X, o.Y, 0.3, colPowBlight, 0.45)
		}
		if o.HP <= 0 {
			g.kill(o, h.owner)
		}
	}
}

func g6BlightDesc(f *SFFaction, k BKind) string {
	if !sfPowerBlightFacF(f) || k != sfPowerGenKindF(f) {
		return ""
	}
	return "균열 침식: 범위 안 적 유닛 초당 0.5 피해(동맹·중립 제외, 유물 하나의 에테르 수입과 같은 속도, 겹치지 않음)."
}

func (g *Game) g6BlightInfo(dst *ebiten.Image, u *UI, e *Ent, tx, y float64) float64 {
	if e.T != EBuilding || !e.Built || e.Owner < 0 || e.Owner >= len(g.P) {
		return y
	}
	p := g.P[e.Owner]
	rate := powerBlightRate(p)
	if rate <= 0 || e.BK != sfPowerGenKind(p) {
		return y
	}
	u.text(dst, fmt.Sprintf("범위 안 적 유닛 초당 %s 피해", strconv.FormatFloat(rate, 'f', -1, 64)), tx, y-4*u.Sc, 13, color.NRGBA{210, 112, 240, 255}, alignLeft)
	return y + 18*u.Sc
}
