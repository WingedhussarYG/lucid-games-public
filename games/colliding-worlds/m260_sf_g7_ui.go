package main

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (h *HUD) abCaster() *Ent {
	for _, s := range h.ownSel() {
		if s.T == EUnit && len(abList(s)) > 0 {
			return s
		}
	}
	return nil
}

func (h *HUD) abCasters(key string) []*Ent {
	var out []*Ent
	for _, s := range h.ownSel() {
		if s.T == EUnit && abFind(s, key) != nil {
			out = append(out, s)
		}
	}
	return out
}

func (h *HUD) abCmds(add func(Cmd)) {
	g := h.g
	c := h.abCaster()
	if c == nil {
		return
	}
	for i, a := range abList(c) {
		a := a
		ok, why, left := g.AbilityState(c, a)
		if !ok && !a.Passive {
			for _, s := range h.abCasters(a.Key) {
				if ok2, _, _ := g.AbilityState(s, a); ok2 {
					ok, why = true, ""
					break
				}
			}
		}
		badge := ""
		if why == "재사용 대기" {
			why = fmt.Sprintf("재사용 대기 (%d초)", int(left+0.99))
			badge = itoa(int(left + 0.99))
		}
		if a.Passive {
			why = ""
		}
		label := a.Name
		if a.Kind == AbCloak && a.Dur == 0 && c.Ab != nil && c.Ab.Cloak {
			label = "▶" + a.Name
		}
		label = g9Label(c, a, label)
		slot := -1
		if i < 5 {
			slot = g9Slot(abList(c), i)
		}

		add(Cmd{Icon: modAbilityPicture(a, 96), Name: a.Name, Label: label, OK: ok, Why: why, Badge: badge, Desc: abDesc(a), Pos: slot, Do: func() { h.abPress(a) }})
	}
}

func (h *HUD) abPress(a *SFAbility) {
	g := h.g
	cs := h.abCasters(a.Key)
	if len(cs) == 0 {
		return
	}
	if a.Tgt != AtSelf {
		h.cmdMode, h.abKey = 5, a.Key
		return
	}
	switch {
	case a.Kind == AbCustom && g9AllCast[a.Key]:
		g.g9PressAll(a, cs)
	case a.Kind == AbCloak && a.Dur == 0:
		on := !(cs[0].Ab != nil && cs[0].Ab.Cloak)
		for _, c := range cs {
			if (c.Ab != nil && c.Ab.Cloak) != on {
				g.CmdAbility(c, a.Key, c.X, c.Y, nil)
			}
		}
	case a.Kind == AbMorph || a.Kind == AbCloak:
		for _, c := range cs {
			if !c.Dead {
				g.CmdAbility(c, a.Key, c.X, c.Y, nil)
			}
		}
	default:
		var best *Ent
		for _, c := range cs {
			if ok, _, _ := g.AbilityState(c, a); ok && (best == nil || c.Ab.Energy > best.Ab.Energy) {
				best = c
			}
		}
		if best == nil || !g.CmdAbility(best, a.Key, best.X, best.Y, nil) {
			g.msg("지금은 쓸 수 없습니다.", hexc(0xff9070))
		}
	}
}

func (h *HUD) abAimAbility() (*SFAbility, []*Ent) {
	cs := h.abCasters(h.abKey)
	if len(cs) == 0 {
		return nil, nil
	}
	return abFind(cs[0], h.abKey), cs
}

func (h *HUD) abClick(u *UI, mx, my float64, over, shift bool) bool {
	g := h.g
	a, cs := h.abAimAbility()
	if a == nil {
		h.cmdMode = 0
		return false
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		h.cmdMode = 0
		return true
	}
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || over {
		return false
	}
	u.clk.ok = false
	wx, wy := h.r.ToWorld(mx, my)
	var t *Ent
	if a.Tgt == AtEnemy || a.Tgt == AtAlly {
		t = h.pick(mx, my)
		if t == nil || (t.T != EUnit && !v201CombatBuildingTarget(a, t)) {
			g.msg("그 대상에는 쓸 수 없습니다.", hexc(0xff9070))
			return true
		}
	}
	var best *Ent
	bd := math.Inf(1)
	for _, c := range cs {
		if ok, _, _ := g.AbilityState(c, a); !ok {
			continue
		}
		if t != nil && !g.abValidTarget(c, a, t) {
			continue
		}
		tx, ty := wx, wy
		if t != nil {
			tx, ty = t.X, t.Y
		}
		d := math.Hypot(tx-c.X, ty-c.Y)
		if c.Ab != nil && c.Ab.PKey != "" {
			d += 30
		}
		if d < bd {
			best, bd = c, d
		}
	}
	switch {
	case best == nil && t != nil && !g.abValidTarget(cs[0], a, t):
		g.msg("그 대상에는 쓸 수 없습니다.", hexc(0xff9070))
	case best == nil || !g.CmdAbility(best, a.Key, wx, wy, t):
		g.msg("지금은 쓸 수 없습니다.", hexc(0xff9070))
	default:
		g.FX = append(g.FX, &FX{X: wx, Y: wy, Dur: 0.5, Kind: 3})
	}
	if !shift {
		h.cmdMode = 0
	}
	return true
}

func (h *HUD) abDrawAim(dst *ebiten.Image, u *UI) {
	a, cs := h.abAimAbility()
	if a == nil {
		return
	}
	col := abOrC(a.Col)
	wx, wy := h.r.ToWorld(u.mx, u.my)
	if a.Radius > 0 && a.Tgt == AtGround {
		h.r.drawRingAt(dst, wx, wy, a.Radius, col, 0.85)
	} else {
		h.r.drawRingAt(dst, wx, wy, 0.5, col, 0.85)
	}

	var best *Ent
	bd := math.Inf(1)
	for _, c := range cs {
		if d := math.Hypot(wx-c.X, wy-c.Y); d < bd {
			best, bd = c, d
		}
	}
	if best != nil && a.Range > 0 {
		h.r.drawRingAt(dst, best.X, best.Y, a.Range, col, 0.25)
	}
	u.text(dst, fmt.Sprintf("%s: 목표를 클릭하세요 (오른쪽 클릭: 취소)", a.Name), u.mx+16*u.Sc, u.my+12*u.Sc, 13, colText, alignLeft)
}

func (h *HUD) abInfo(dst *ebiten.Image, u *UI, e *Ent, tx, y float64) float64 {
	if e.T != EUnit || !abUsesEnergy(e) {
		return 0
	}
	en := abEStart
	if e.Ab != nil {
		en = e.Ab.Energy
	}
	w := 160 * u.Sc

	by := y
	vector.FillRect(dst, float32(tx), float32(by), float32(w), float32(5*u.Sc), color.NRGBA{20, 16, 50, 255}, false)
	vector.FillRect(dst, float32(tx), float32(by), float32(w*clamp01(en/abEMax)), float32(5*u.Sc), color.NRGBA{170, 110, 255, 255}, false)
	u.text(dst, fmt.Sprintf("에너지 %d/%d", int(en), int(abEMax)), tx+w+8*u.Sc, by-5*u.Sc, 12, colTextDim, alignLeft)
	return 15 * u.Sc
}

func abDesc(a *SFAbility) string {
	var p []string
	pct := func(m float64) int { return int(math.Round(m * 100)) }
	area := a.Radius > 0
	switch a.Kind {
	case AbStorm:
		p = append(p, fmt.Sprintf("반경 %.1f칸에 %.1f초 동안 적에게 피해 %.0f", a.Radius, a.Dur, a.Dmg))
		if a.Spd != 0 && a.Spd < 1 {
			p = append(p, fmt.Sprintf("안에서 이동 속도 %d%%", pct(a.Spd)))
		}
	case AbBlast:
		if a.Dmg > 0 {
			p = append(p, fmt.Sprintf("반경 %.1f칸 적에게 피해 %.0f", a.Radius, a.Dmg))
		} else {
			p = append(p, fmt.Sprintf("반경 %.1f칸 적에게", a.Radius))
		}
	case AbBolt:
		if a.Dmg > 0 {
			p = append(p, fmt.Sprintf("적 하나에게 피해 %.0f", a.Dmg))
		} else {
			p = append(p, "적 하나에게")
		}
	case AbControl:
		switch {
		case area && a.Dur > 0:
			p = append(p, fmt.Sprintf("반경 %.1f칸 적을 %.0f초 동안 정신 지배", a.Radius, a.Dur))
		case area:
			p = append(p, fmt.Sprintf("반경 %.1f칸 적을 영구히 정신 지배", a.Radius))
		case a.Dur > 0:
			p = append(p, fmt.Sprintf("적 하나를 %.0f초 동안 정신 지배", a.Dur))
		default:
			p = append(p, "적 하나를 영구히 정신 지배")
		}
		p = append(p, "영웅·지도자·초대형 제외")
	case AbHeal:
		if area {
			p = append(p, fmt.Sprintf("반경 %.1f칸 아군 체력 %.0f 회복", a.Radius, a.Dmg))
		} else if a.Dmg > 0 {
			p = append(p, fmt.Sprintf("아군 하나 체력 %.0f 회복", a.Dmg))
		}
		if a.Drain > 0 {
			p = append(p, fmt.Sprintf("에너지 %.0f 채움", a.Drain))
		}
	case AbBuff:
		switch {
		case a.Radius == 0 && a.Tgt == AtAlly:
			p = append(p, fmt.Sprintf("아군 하나 %.0f초", a.Dur))
		case a.Radius == 0:
			p = append(p, fmt.Sprintf("자기 %.0f초", a.Dur))
		default:
			p = append(p, fmt.Sprintf("반경 %.1f칸 아군 %.0f초", a.Radius, a.Dur))
		}
	case AbDebuff:
		p = append(p, fmt.Sprintf("반경 %.1f칸 적 %.0f초", a.Radius, a.Dur))
	case AbCloak:
		switch {
		case a.Passive:
			p = append(p, "늘 은폐(탐지기에 들킴)")
		case a.Dur == 0:
			p = append(p, fmt.Sprintf("켜 두면 은폐(초당 에너지 %.1f, 탐지기에 들킴)", a.Drain))
		case area:
			p = append(p, fmt.Sprintf("반경 %.1f칸 아군을 %.0f초 동안 은폐", a.Radius, a.Dur))
		default:
			p = append(p, fmt.Sprintf("%.0f초 동안 은폐(탐지기에 들킴)", a.Dur))
		}
	case AbSummon:
		name := a.Unit
		if f := abUnitDef(a.Unit); f != nil {
			name = f.Name
		}
		if a.Dur > 0 {
			p = append(p, fmt.Sprintf("%s %d기를 %.0f초 동안 부름", name, max(1, a.Count), a.Dur))
		} else {
			p = append(p, fmt.Sprintf("%s %d기를 부름", name, max(1, a.Count)))
		}
	case AbBlink:
		p = append(p, fmt.Sprintf("%.0f칸 안으로 순간 이동", a.Range))
	case AbRecall:
		p = append(p, fmt.Sprintf("반경 %.1f칸 아군을 곁으로 불러들임", a.Radius))
	case AbReveal:
		p = append(p, fmt.Sprintf("반경 %.1f칸을 %.0f초 동안 밝히고 숨은 적을 드러냄", a.Radius, a.Dur))
	case AbCustom:
		if d := sfAbCustomDesc[a.Key]; d != "" {
			p = append(p, d)
		}
		p = append(p, g9Desc(a)...)
	case AbMorph:
		name := a.Unit
		if f := abUnitDef(a.Unit); f != nil {
			name = f.Name
		}
		if a.Count >= 2 {
			p = append(p, fmt.Sprintf("곁의 같은 유닛과 합쳐 %s 하나가 됨", name))
		} else {
			p = append(p, fmt.Sprintf("%s(으)로 변함", name))
		}
	}
	if a.Desc != "" {
		p = append(p, a.Desc)
	}
	if a.Kind != AbStorm && a.Kind != AbHeal {
		if a.Kind == AbBlast || a.Kind == AbBolt {
			if a.Stun > 0 {
				p = append(p, fmt.Sprintf("%.1f초 기절", a.Stun))
			}
			if a.Drain > 0 && a.PerE > 0 {
				p = append(p, fmt.Sprintf("에너지 %.0f 태움(1당 피해 %.1f)", a.Drain, a.PerE))
			} else if a.Drain > 0 {
				p = append(p, fmt.Sprintf("에너지 %.0f 태움", a.Drain))
			}
			if a.Push > 0 {
				p = append(p, fmt.Sprintf("%.1f칸 밀쳐냄", a.Push))
			} else if a.Push < 0 {
				p = append(p, "시전자 곁으로 끌어옴")
			}
		}
		if a.Mul != 0 {
			p = append(p, fmt.Sprintf("공격력 %d%%", pct(a.Mul)))
		}
		if a.Spd != 0 {
			p = append(p, fmt.Sprintf("이동 속도 %d%%", pct(a.Spd)))
		}
		if a.Taken != 0 {
			p = append(p, fmt.Sprintf("받는 피해 %d%%", pct(a.Taken)))
		}
		if (a.Kind == AbBlast || a.Kind == AbBolt) && a.Dur > 0 && (a.Spd != 0 || a.Mul != 0 || a.Taken != 0) {
			p = append(p, fmt.Sprintf("%.0f초 동안", a.Dur))
		}
	}
	switch a.Only {
	case OnlyBio:
		p = append(p, "생체에만")
	case OnlyMech:
		p = append(p, "기계에만")
	case OnlyEnergy:
		p = append(p, "에너지가 있는 유닛에만")
	case OnlyAir:
		p = append(p, "공중에만")
	}
	if a.Bld && a.Kind == AbBlast {
		p = append(p, "건물에도")
	}
	var cost []string
	if a.Energy > 0 {
		cost = append(cost, fmt.Sprintf("에너지 %.0f", a.Energy))
	}
	if a.Cool > 0 {
		cost = append(cost, fmt.Sprintf("재사용 %.0f초", a.Cool))
	}
	if a.Range > 0 && a.Kind != AbBlink {
		cost = append(cost, fmt.Sprintf("사거리 %.0f", a.Range))
	}
	if a.Age > 0 {
		cost = append(cost, fmt.Sprintf("기술 레벨 %d 필요", a.Age+1))
	}
	if a.ReqTech != 0 {
		cost = append(cost, techName(a.ReqTech)+" 필요")
	}
	out := strings.Join(p, " · ")
	if len(cost) > 0 {
		out += "\n" + strings.Join(cost, " · ")
	}
	switch {
	case a.Orig != "" && a.Add:
		out += "\n" + fmt.Sprintf("참고: %s (게임용 추가)", sfV17AbilityOrigin(a))
	case a.Orig != "" && a.Est:
		out += "\n" + fmt.Sprintf("설정: %s (추정)", sfV17AbilityOrigin(a))
	case a.Orig != "":
		out += "\n" + fmt.Sprintf("설정: %s", sfV17AbilityOrigin(a))
	}
	return out
}

func abUnitDef(key string) *SFUnit {
	for _, f := range sfDefs {
		if u := f.byKey[key]; u != nil {
			return u
		}
	}
	return nil
}

func (r *Renderer) drawAbilities(dst *ebiten.Image, g *Game) {
	r.g9Draw(dst, g)
	w := &g.ab
	if len(w.fields) == 0 && len(w.fx) == 0 && len(w.reveals) == 0 && !abAnyMods(g) {
		return
	}
	hp := g.P[g.Human]
	seen := func(x, y float64) bool {
		if hp.NoFog || hp.Visible == nil {
			return true
		}
		xi, yi := int(x), int(y)
		return g.Map.In(xi, yi) && hp.Visible[g.Map.I(xi, yi)]
	}
	for _, f := range w.fields {
		if !seen(f.X, f.Y) && f.Owner != g.Human {
			continue
		}
		fade := math.Min(1, math.Min((g.Time-f.T0)*4, (f.T1-g.Time)*3))

		rx, _ := r.isoEllipse(f.X, f.Y, f.Rad)
		for i := 0; i < 5; i++ {
			ang := float64(i)*1.2566 + g.Time*1.7
			cx, cy := r.ToScreen(f.X+math.Cos(ang)*f.Rad*0.45, f.Y+math.Sin(ang)*f.Rad*0.45, 0.25)
			drawGlow(dst, cx, cy, rx*0.7, f.Col, 0.2*fade)
		}
		r.drawRingAt(dst, f.X, f.Y, f.Rad, f.Col, 0.55*fade)
		r.drawRingAt(dst, f.X, f.Y, f.Rad*(0.55+0.15*math.Sin(g.Time*9)), f.Col, 0.35*fade)

		n := 10 + int(f.Rad*6)
		tk := int(g.Time * 14)
		for i := 0; i < n; i++ {
			h1 := fxHash(i, tk, int(f.X*7+f.Y*13))
			h2 := fxHash(i+31, tk, int(f.Y*5+f.X*3))
			ang, d := h1*2*math.Pi, math.Sqrt(h2)*f.Rad
			px, py := f.X+math.Cos(ang)*d, f.Y+math.Sin(ang)*d
			sx, sy := r.ToScreen(px, py, 0.15+0.5*h2)
			drawSpark(dst, sx, sy, (3+4*h1)*r.S, f.Col.Mix(hexc(0xffffff), 0.4), 0.8*fade)
			if i%3 == 0 {
				qx, qy := r.ToScreen(px+(h2-0.5)*0.8, py+(h1-0.5)*0.8, 0.05+0.4*h1)
				vector.StrokeLine(dst, float32(sx), float32(sy), float32(qx), float32(qy), float32(1.4*r.S), rgba(f.Col.Mix(hexc(0xffffff), 0.6), uint8(220*fade)), true)
			}
		}
	}
	for _, f := range w.fx {
		if !seen(f.X1, f.Y1) && !seen(f.X0, f.Y0) {
			continue
		}
		t := (g.Time - f.T0) / math.Max(0.05, f.T1-f.T0)
		a := clamp01(1 - t)
		switch f.Kind {
		case afxBeam, afxBolt:
			sx, sy := r.ToScreen(f.X0, f.Y0, f.Z0)
			ex, ey := r.ToScreen(f.X1, f.Y1, f.Z1)
			if f.Kind == afxBeam {
				vector.StrokeLine(dst, float32(sx), float32(sy), float32(ex), float32(ey), float32(4*r.S), rgba(f.Col, uint8(120*a)), true)
				vector.StrokeLine(dst, float32(sx), float32(sy), float32(ex), float32(ey), float32(1.6*r.S), rgba(f.Col.Mix(hexc(0xffffff), 0.6), uint8(240*a)), true)
			} else {

				dx, dy := ex-sx, ey-sy
				ln := math.Max(1, math.Hypot(dx, dy))
				nx, ny := -dy/ln, dx/ln
				seg := max(6, min(28, int(ln/(11*r.S))))
				tk := int(g.Time * 20)
				for strand := 0; strand < 2; strand++ {
					px, py := sx, sy
					amp := (8 - 3*float64(strand)) * r.S
					for i := 1; i <= seg; i++ {
						k := float64(i) / float64(seg)
						qx, qy := sx+dx*k, sy+dy*k
						if i < seg {
							j := (fxHash(i+strand*97, tk, int(f.T0*10)) - 0.5) * 2 * amp * math.Sin(k*math.Pi+0.3)
							qx += nx * j
							qy += ny * j
						}
						vector.StrokeLine(dst, float32(px), float32(py), float32(qx), float32(qy), float32((3.6-float64(strand))*r.S), rgba(f.Col, uint8(120*a)), true)
						vector.StrokeLine(dst, float32(px), float32(py), float32(qx), float32(qy), float32((1.5-0.5*float64(strand))*r.S), rgba(f.Col.Mix(hexc(0xffffff), 0.75), uint8(250*a)), true)
						if strand == 0 && i%4 == 0 {
							drawSpark(dst, qx, qy, 4*r.S, f.Col, 0.7*a)
						}
						px, py = qx, qy
					}
				}
				drawSpark(dst, sx, sy, 6*r.S, f.Col, a)
			}
			drawSpark(dst, ex, ey, 7*r.S, f.Col, a)
		case afxBeve:
			r.drawRingAt(dst, f.X0, f.Y0, math.Max(0.4, f.Rad*(0.3+0.7*t)), f.Col, 0.8*a)
		case afxPulse:
			sx, sy := r.ToScreen(f.X0, f.Y0, 0.4+0.3*t)
			drawGlow(dst, sx, sy, (6+8*t)*r.S, f.Col, 0.7*a)
		}
	}
	for _, rv := range w.reveals {
		if rv.Owner == g.Human || g.Allied(rv.Owner, g.Human) {
			r.drawRingAt(dst, rv.X, rv.Y, rv.Rad, hexc(0x90e0ff), 0.25)
		}
	}

	for _, e := range g.Kuli {
		s := e.Ab
		if s == nil || e.Dead || e.T != EUnit || e.In != 0 {
			continue
		}
		if !g.Allied(e.Owner, g.Human) && (!seen(e.X, e.Y) || g.abHidden(hp, e)) {
			continue
		}
		buff := s.AtkT > g.Time && s.AtkMul > 1 || s.TakenT > g.Time && s.TakenMul < 1 || s.SpdT > g.Time && s.SpdMul > 1
		deb := s.AtkT > g.Time && s.AtkMul < 1 || s.TakenT > g.Time && s.TakenMul > 1
		slow := s.SpdT > g.Time && s.SpdMul < 1
		switch {
		case s.CtrlT > g.Time:
			r.drawRingAt(dst, e.X, e.Y, 0.5, hexc(0xff70d0), 0.6+0.2*math.Sin(g.Time*6))
		case deb:
			r.drawRingAt(dst, e.X, e.Y, 0.45, hexc(0xb060ff), 0.6)
		case slow:
			r.drawRingAt(dst, e.X, e.Y, 0.45, hexc(0x70e060), 0.55)
		case buff:
			r.drawRingAt(dst, e.X, e.Y, 0.45, hexc(0xffd060), 0.6)
		}
		if g.ab.hidden && g.abIsHidden(e) && g.Allied(e.Owner, g.Human) {
			r.drawRingAt(dst, e.X, e.Y, 0.4+0.06*math.Sin(g.Time*5+float64(e.ID)), hexc(0x9ad8ff), 0.3)
		}
	}
}

func abAnyMods(g *Game) bool {
	if g.ab.hidden {
		return true
	}
	for _, e := range g.Kuli {
		if s := e.Ab; s != nil && (s.AtkT > g.Time || s.SpdT > g.Time || s.TakenT > g.Time || s.CtrlT > g.Time) {
			return true
		}
	}
	return false
}
