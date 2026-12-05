package main

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// 전술 전투 화면: 위 막대의 자원·분대 수, 승리 점수와 거점 상태, 분대 목록(퇴각·보충), 거점 고리, 미니맵 거점.
// 2차: 분대 제압 막대(목록·머리 위·정보 칸), 엄폐·대열 표시, 측후방 피격 글자, 대열 단추, 특수 거점 모양, 열세 보정 표시.

// tacIcons: 비용 줄(costLine)이 전술 자원 그림을 쓰게 한다. HUD가 프레임마다 맞춘다.
var tacIcons bool

var tacResNames = [3]string{"보급 물자", "전략 물자", "지휘력"}

// tacResIcon: 전술 자원 그림(0 보급, 1 전략 물자, 2 지휘력).
func (u *UI) tacResIcon(dst *ebiten.Image, k int, x, y, s float64) {
	cx, cy := float32(x+s/2), float32(y+s/2)
	r := float32(s * 0.42)
	switch k {
	case 0: // 보급: 끈으로 묶은 자루 더미
		vector.FillRect(dst, cx-r, cy-r*0.1, r*0.95, r*0.95, color.NRGBA{176, 142, 92, 255}, false)
		vector.FillRect(dst, cx+r*0.05, cy-r*0.1, r*0.95, r*0.95, color.NRGBA{150, 118, 74, 255}, false)
		vector.FillRect(dst, cx-r*0.5, cy-r*0.95, r*0.95, r*0.85, color.NRGBA{200, 168, 112, 255}, false)
		vector.StrokeLine(dst, cx-r*0.5, cy-r*0.52, cx+r*0.45, cy-r*0.52, float32(math.Max(1, s*0.06)), color.NRGBA{96, 70, 40, 255}, false)
	case 1: // 전략 물자: 쇠 주괴 두 개
		for i, c := range []color.NRGBA{{112, 132, 150, 255}, {160, 182, 198, 255}} {
			oy := r*0.45 - float32(i)*r*0.75
			var p vector.Path
			p.MoveTo(cx-r, cy+oy+r*0.35)
			p.LineTo(cx-r*0.65, cy+oy-r*0.35)
			p.LineTo(cx+r*0.65, cy+oy-r*0.35)
			p.LineTo(cx+r, cy+oy+r*0.35)
			p.Close()
			op := &vector.DrawPathOptions{AntiAlias: false}
			op.ColorScale.ScaleWithColor(c)
			vector.FillPath(dst, &p, nil, op)
		}
	case 2: // 지휘력: 지휘봉과 고리
		vector.StrokeCircle(dst, cx, cy, r*0.78, float32(math.Max(1.2, s*0.09)), color.NRGBA{212, 176, 96, 255}, false)
		vector.StrokeLine(dst, cx-r*0.55, cy+r*0.55, cx+r*0.55, cy-r*0.55, float32(math.Max(1.5, s*0.12)), color.NRGBA{236, 222, 190, 255}, false)
		vector.FillCircle(dst, cx+r*0.55, cy-r*0.55, r*0.22, color.NRGBA{212, 96, 80, 255}, false)
	}
}

func tacPointName(e *Ent) string {
	g := e.game
	if g == nil || g.Tac == nil {
		return ""
	}
	for i := range g.Tac.Points {
		if g.Tac.Points[i].EntID == e.ID {
			return tacPointNames[g.Tac.Points[i].Kind]
		}
	}
	return ""
}

// tacPointColor: 거점 주인의 색(중립은 회색).
func (g *Game) tacPointColor(pid int) color.NRGBA {
	if pid < 0 || pid >= len(g.P) {
		return color.NRGBA{188, 186, 176, 255}
	}
	return rgba(g.P[pid].Color.Mix(RGB{1, 1, 1}, 0.2), 255)
}

// tacPointGlyph: 거점 종류별 모양(보급 네모, 전략 세모, 승리 겹마름모, 관측소 망대, 야전 구호소 십자).
func tacPointGlyph(dst *ebiten.Image, kind int, cx, cy, s float64, c color.NRGBA) {
	fill := func(pts [][2]float64, col color.NRGBA) {
		var p vector.Path
		for i, q := range pts {
			if i == 0 {
				p.MoveTo(float32(cx+q[0]*s), float32(cy+q[1]*s))
			} else {
				p.LineTo(float32(cx+q[0]*s), float32(cy+q[1]*s))
			}
		}
		p.Close()
		op := &vector.DrawPathOptions{AntiAlias: false}
		op.ColorScale.ScaleWithColor(col)
		vector.FillPath(dst, &p, nil, op)
	}
	dark := color.NRGBA{12, 16, 18, 235}
	var shape [][2]float64
	switch kind {
	case tacSupply:
		shape = [][2]float64{{-0.8, -0.8}, {0.8, -0.8}, {0.8, 0.8}, {-0.8, 0.8}}
	case tacStrategic:
		shape = [][2]float64{{0, -1}, {0.95, 0.75}, {-0.95, 0.75}}
	case tacWatch, tacHospital:
		// 오목한 모양은 키워서 테두리를 만들 수 없으니 어두운 바탕 네모를 깔고 조각으로 그린다
		fill([][2]float64{{-1.3, -1.35}, {1.3, -1.35}, {1.3, 1.3}, {-1.3, 1.3}}, dark)
		if kind == tacHospital {
			fill([][2]float64{{-0.34, -1}, {0.34, -1}, {0.34, 1}, {-0.34, 1}}, c)
			fill([][2]float64{{-1, -0.34}, {1, -0.34}, {1, 0.34}, {-1, 0.34}}, c)
		} else {
			fill([][2]float64{{-0.75, -1.05}, {0.75, -1.05}, {0.75, -0.35}, {-0.75, -0.35}}, c)
			fill([][2]float64{{-0.4, -0.35}, {0.4, -0.35}, {0.62, 1}, {-0.62, 1}}, c)
		}
		return
	default:
		shape = [][2]float64{{0, -1.1}, {1.1, 0}, {0, 1.1}, {-1.1, 0}}
	}
	big := make([][2]float64, len(shape))
	for i, q := range shape {
		big[i] = [2]float64{q[0] * 1.3, q[1] * 1.3}
	}
	fill(big, dark)
	fill(shape, c)
	if kind == tacVictory {
		in := make([][2]float64, len(shape))
		for i, q := range shape {
			in[i] = [2]float64{q[0] * 0.45, q[1] * 0.45}
		}
		fill(in, dark)
	}
}

// ---- 위 막대 ----

func (h *HUD) drawTacTop(dst *ebiten.Image, u *UI, top rect) float64 {
	g := h.g
	p := g.P[g.Human]
	x := 12 * u.Sc
	ic := 22 * u.Sc
	sup, str, cmd := g.tacIncome(p)
	inc := [3]float64{sup, str, cmd}
	for k, ri := range []int{0, 2, 3} {
		w := 150 * u.Sc
		vector.FillRect(dst, float32(x-4*u.Sc), float32(top.H-3*u.Sc), float32(w-40*u.Sc), float32(2*u.Sc), []color.NRGBA{{176, 142, 92, 255}, {140, 162, 180, 255}, {212, 176, 96, 255}}[k], false)
		u.tacResIcon(dst, k, x, top.Y+6*u.Sc, ic)
		v := itoa(int(p.Res[ri]))
		u.textB(dst, v, x+ic+6*u.Sc, top.Y+7*u.Sc, 15, colText, alignLeft)
		vw, _ := u.measure(v, 15, true)
		u.text(dst, fmt.Sprintf("+%d", int(math.Round(inc[k]*60))), x+ic+10*u.Sc+vw, top.Y+10*u.Sc, 11, colTextDim, alignLeft)
		if u.hover(rect{x, top.Y, w - 10*u.Sc, top.H}) {
			u.tooltip = append(u.tooltip[:0], tacResNames[k],
				[]string{"분대와 건물에 씁니다. 본부가 기본량을 대고, 보급 거점과 승리 거점을 점령하면 늘어납니다.",
					"기동·기갑·항공 분대와 기술 단계에 씁니다. 전략 거점을 점령하면 늘어납니다.",
					"기술 단계, 지휘관 재소환, 전진기지에 씁니다. 점령한 거점이 많을수록 빨리 모입니다."}[k],
				fmt.Sprintf("분당 +%d", int(math.Round(inc[k]*60))))
		}
		x += w
	}
	u.resIcon(dst, 4, x, top.Y+6*u.Sc, ic)
	pc := colText
	if p.Pop >= p.PopCap {
		pc = colRed
	}
	u.textB(dst, fmt.Sprintf("%d/%d", p.Pop, p.PopCap), x+ic+6*u.Sc, top.Y+7*u.Sc, 15, pc, alignLeft)
	if u.hover(rect{x, top.Y, 100 * u.Sc, top.H}) {
		u.tooltip = append(u.tooltip[:0], "분대", "분대 수 / 한도. 기술 단계를 올리거나 거점을 점령하면 한도가 늘어납니다.")
	}
	return x + 96*u.Sc
}

// ---- 승리 점수와 거점 상태 ----

func (h *HUD) tacScoreRect(u *UI) rect {
	w := 470 * u.Sc
	return rect{(float64(u.W) - w) / 2, h.topRect(u).H + 6*u.Sc, w, 74 * u.Sc}
}

func (h *HUD) drawTacScore(dst *ebiten.Image, u *UI) {
	g := h.g
	t := g.Tac
	r := h.tacScoreRect(u)
	tacSurface(dst, r, u.Sc)
	// 팀: 내 팀을 맨 앞에
	type row struct {
		team, rep int
	}
	var rows []row
	seen := map[int]bool{}
	add := func(p *Player) {
		if tm := teamOf(p); !seen[tm] {
			seen[tm] = true
			rows = append(rows, row{tm, p.ID})
		}
	}
	add(g.P[g.Human])
	for _, p := range g.P {
		add(p)
	}
	if len(rows) > 4 {
		rows = rows[:4]
	}
	u.text(dst, "승리 점수", r.X+r.W/2, r.Y+3*u.Sc, 11, colTextDim, alignCenter)
	cw := (r.W - 20*u.Sc) / float64(len(rows))
	for i, rw := range rows {
		x := r.X + 10*u.Sc + float64(i)*cw
		p := g.P[rw.rep]
		sc := t.Score[rw.team]
		col := rgba(p.Color.Mix(RGB{1, 1, 1}, 0.25), 255)
		bw := cw - 12*u.Sc
		bg := color.NRGBA{8, 14, 18, 255}
		iso := !p.Defeated && g.tacIsolated(rw.rep)
		if iso {
			bg = color.NRGBA{120, 28, 22, 255} // 본부 고립: 바탕을 붉게
		}
		vector.FillRect(dst, float32(x), float32(r.Y+38*u.Sc), float32(bw), float32(6*u.Sc), bg, false)
		vector.FillRect(dst, float32(x), float32(r.Y+38*u.Sc), float32(bw*clamp01(sc/tacScoreStart)), float32(6*u.Sc), col, false)
		label := itoa(int(math.Ceil(sc)))
		if d := g.tacDrain(rw.team); d > 0 && !p.Defeated {
			label += fmt.Sprintf("  ▼%.1f", d)
		}
		if p.Defeated && g.tacTeamRep(rw.team) < 0 {
			label = "—"
		}
		u.textB(dst, label, x, r.Y+15*u.Sc, 17, col, alignLeft)
		// 열세 보정을 받는 편: 점수 옆에 작은 표시, 가리키면 설명
		if f := g.tacComeback(rw.team); f > 0 && !p.Defeated {
			lw, _ := u.measure(label, 17, true)
			tacFormMark(dst, tacFormWedge, x+lw+5*u.Sc, r.Y+21*u.Sc, 8*u.Sc, color.NRGBA{150, 222, 150, 255})
			if u.hover(rect{x, r.Y + 12*u.Sc, bw, 34 * u.Sc}) {
				u.tooltip = append(u.tooltip[:0], "열세 보정", fmt.Sprintf("승리 점수가 크게 뒤져 점수 감소 -%d%%, 보충 비용 -%d%%.",
					int(math.Round(tacComebackDrain*f*100)), int(math.Round(tacComebackReinforce*f*100))))
			}
		}
		if iso && u.hover(rect{x, r.Y + 34*u.Sc, bw, 14 * u.Sc}) {
			u.tooltip = append(u.tooltip[:0], "본부 고립", fmt.Sprintf("승리 거점을 하나도 갖지 못해 본부가 받는 피해 ×%.2f(평소 ×%.2f), 본부 방어탑이 받는 피해 +%d%%, 본부와 방어탑의 사격 -%d%%.",
				tacHQIsolatedMul, tacHQDamageMul, int(math.Round((tacTowerIsolatedMul-1)*100)), int(math.Round((1-tacIsolatedFireMul)*100))))
		}
		name := p.Name
		if p.Team > 0 {
			name = fmt.Sprintf("팀 %d", p.Team)
		}
		u.text(dst, u.clip(name, bw*0.55, 11, false), x+bw, r.Y+20*u.Sc, 11, colTextDim, alignRight)
	}
	// 거점: 종류별 모양, 주인 색, 점령 진행도
	n := len(t.Points)
	if n == 0 {
		return
	}
	gap := math.Min(34*u.Sc, (r.W-30*u.Sc)/float64(n))
	x0 := r.X + r.W/2 - gap*float64(n-1)/2
	y := r.Y + 59*u.Sc
	for i := range t.Points {
		pt := &t.Points[i]
		cx := x0 + float64(i)*gap
		tacPointGlyph(dst, pt.Kind, cx, y, 7*u.Sc, g.tacPointColor(pt.Owner))
		if pt.Prog > 0 && pt.CapBy >= 0 && h.tacPointSeen(pt) {
			c := g.tacPointColor(pt.CapBy)
			vector.FillRect(dst, float32(cx-10*u.Sc), float32(y+10*u.Sc), float32(20*u.Sc), float32(3*u.Sc), color.NRGBA{8, 14, 18, 255}, false)
			vector.FillRect(dst, float32(cx-10*u.Sc), float32(y+10*u.Sc), float32(20*u.Sc*clamp01(pt.Prog)), float32(3*u.Sc), c, false)
		}
		hr := rect{cx - gap/2, y - 11*u.Sc, gap, 26 * u.Sc}
		if u.hover(hr) {
			owner := "중립"
			if pt.Owner >= 0 {
				owner = g.P[pt.Owner].Name
			}
			u.tooltip = append(u.tooltip[:0], tacPointNames[pt.Kind], fmt.Sprintf("주인: %s", owner),
				tacPointDesc(pt.Kind), "눌러서 화면을 이 위치로 옮기기")
			if u.clicked(hr) {
				h.r.CenterOn(pt.X, pt.Y)
			}
		}
	}
}

// tacPointDesc: 거점 종류 설명.
func tacPointDesc(kind int) string {
	switch kind {
	case tacSupply:
		return "보급 수입을 늘립니다."
	case tacStrategic:
		return "전략 물자 수입을 늘립니다."
	case tacWatch:
		return fmt.Sprintf("둘레 %d칸을 늘 볼 수 있습니다.", int(tacWatchVision))
	case tacHospital:
		return fmt.Sprintf("둘레 %d칸 안에서 싸우지 않는 분대를 치료하고 기계·비행 유닛도 수리합니다. 제압도 빨리 풀립니다.", int(tacHospitalRadius))
	}
	return "상대보다 많이 가지면 상대의 승리 점수가 줄어듭니다."
}

// tacSupColor: 제압 막대 색(가벼움, 위축, 와해 직전).
func tacSupColor(v float64) color.NRGBA {
	switch {
	case v >= tacSupBroken-5:
		return color.NRGBA{228, 72, 56, 255}
	case v >= tacSupPinned:
		return color.NRGBA{240, 170, 60, 255}
	}
	return color.NRGBA{150, 208, 232, 255}
}

// tacFormMark: 대열 표시(방벽 대열 가로 막대, 돌파 쐐기 ㅅ자).
func tacFormMark(dst *ebiten.Image, form int, x, y, s float64, c color.NRGBA) {
	switch form {
	case tacFormWall:
		vector.FillRect(dst, float32(x), float32(y+s*0.3), float32(s), float32(s*0.4), c, false)
	case tacFormWedge:
		w := float32(math.Max(1.2, s*0.22))
		vector.StrokeLine(dst, float32(x), float32(y+s), float32(x+s/2), float32(y), w, c, false)
		vector.StrokeLine(dst, float32(x+s/2), float32(y), float32(x+s), float32(y+s), w, c, false)
	}
}

// tacCoverMark: 엄폐 표시(방패 모양. 든든한 엄폐는 속을 채운다).
func tacCoverMark(dst *ebiten.Image, cover int, x, y, s float64) {
	if cover == tacCoverNone {
		return
	}
	var p vector.Path
	p.MoveTo(float32(x), float32(y))
	p.LineTo(float32(x+s), float32(y))
	p.LineTo(float32(x+s), float32(y+s*0.55))
	p.LineTo(float32(x+s/2), float32(y+s*1.15))
	p.LineTo(float32(x), float32(y+s*0.55))
	p.Close()
	c := color.NRGBA{150, 222, 150, 255}
	op := &vector.DrawPathOptions{AntiAlias: false}
	if cover == tacCoverHeavy {
		op.ColorScale.ScaleWithColor(c)
		vector.FillPath(dst, &p, nil, op)
		return
	}
	op.ColorScale.ScaleWithColor(color.NRGBA{12, 20, 24, 220})
	vector.FillPath(dst, &p, nil, op)
	sop := &vector.DrawPathOptions{AntiAlias: false}
	sop.ColorScale.ScaleWithColor(c)
	vector.StrokePath(dst, &p, &vector.StrokeOptions{Width: float32(math.Max(1.2, s*0.16))}, sop)
}

// tacSquadNote: 분대의 제압·엄폐·대열을 한 줄로 적는다.
func tacSquadNote(sq *TacSquad) string {
	s := tr(fmt.Sprintf("제압 %d", int(math.Round(sq.sup())))) + " · " + tr(tacCoverNames[sq.cover])
	if sq.Form != tacFormNone {
		s += " · " + tr(tacFormNames[sq.Form])
	}
	return s
}

// ---- 분대 목록 ----

const tacPanelRows = 12

// 분대 목록 줄 바탕색: 보통, 선택, 가리킴(화면 양식이 다른 판은 이 값을 바꾼다)
var tacRowCol = [3]color.NRGBA{{30, 24, 18, 255}, {84, 66, 38, 255}, {52, 42, 30, 255}}

func (h *HUD) tacPanelRect(u *UI) rect {
	n := 0
	if h.g.Tac != nil {
		n = min(tacPanelRows, len(h.g.tacSquadsOf(h.g.Human)))
	}
	y := h.topRect(u).H + 8*u.Sc
	if h.g.S.Sandbox {
		y += 70 * u.Sc
	}
	return rect{8 * u.Sc, y, 212 * u.Sc, (30 + float64(n)*31 + 40) * u.Sc}
}

func (h *HUD) tacSelectSquad(sq *TacSquad) {
	h.clearSel()
	for _, e := range sq.members {
		if e.Alive() && e.In == 0 {
			e.Sel = true
		}
	}
	h.refreshSel()
	h.selSound()
}

func (h *HUD) drawTacPanel(dst *ebiten.Image, u *UI) {
	g := h.g
	p := g.P[g.Human]
	squads := g.tacSquadsOf(g.Human)
	r := h.tacPanelRect(u)
	tacSurface(dst, r, u.Sc)
	// 지휘관은 분대 한도에 들지 않는다: 머리글에 따로 적어 줄 수와 맞춘다
	head := tr(fmt.Sprintf("분대 %d/%d", p.Pop, p.PopCap))
	for _, sq := range g.tacSquadsOf(p.ID) {
		if sq.Hero {
			head += " + " + tr("지휘관")
			break
		}
	}
	hs := 13.0
	for hs > 9 {
		if w, _ := u.measure(head, hs, true); w <= r.W-14*u.Sc {
			break
		}
		hs--
	}
	u.textB(dst, head, r.X+8*u.Sc, r.Y+6*u.Sc, hs, colGold, alignLeft)
	selected := g.tacSelectedSquads(h.ownSel())
	isSel := map[int]bool{}
	for _, sq := range selected {
		isSel[sq.ID] = true
	}
	y := r.Y + 28*u.Sc
	for i, sq := range squads {
		if i >= tacPanelRows {
			break
		}
		rr := rect{r.X + 4*u.Sc, y, r.W - 8*u.Sc, 29 * u.Sc}
		bg := tacRowCol[0]
		if isSel[sq.ID] {
			bg = tacRowCol[1]
		} else if u.hover(rr) {
			bg = tacRowCol[2]
		}
		vector.FillRect(dst, float32(rr.X), float32(rr.Y), float32(rr.W), float32(rr.H), bg, false)
		ic := u.unitIcon(sq.UID, p.Civ, p.ColorIdx, 64)
		if ic != nil {
			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			b := ic.Bounds()
			s := 26 * u.Sc
			op.GeoM.Scale(s/float64(b.Dx()), s/float64(b.Dy()))
			op.GeoM.Translate(rr.X+2*u.Sc, rr.Y+1.5*u.Sc)
			dst.DrawImage(ic, op)
		}
		alive := len(sq.alive())
		tx := rr.X + 34*u.Sc
		cnt := fmt.Sprintf("%d/%d", alive, sq.Size)
		if sq.Pending > 0 {
			cnt += fmt.Sprintf(" +%d", sq.Pending)
		}
		cc := colText
		if alive*2 <= sq.Size && sq.Size > 1 {
			cc = colRed
		}
		u.textB(dst, cnt, tx, rr.Y+2*u.Sc, 13, cc, alignLeft)
		// 숙련도: 작은 네모 세 칸
		for k := 0; k < 3; k++ {
			c := color.NRGBA{12, 20, 24, 255}
			if k < sq.Rank {
				c = color.NRGBA{222, 186, 96, 255}
			}
			vector.FillRect(dst, float32(tx+float64(k)*8*u.Sc), float32(rr.Y+21*u.Sc), float32(6*u.Sc), float32(4*u.Sc), c, false)
		}
		state := ""
		switch {
		case sq.Retreat && sq.Broken:
			state = "와해"
		case sq.Retreat:
			state = "퇴각"
		case sq.Pending > 0:
			state = "보충"
		case sq.Hero:
			state = "지휘관"
		case sq.sup() >= tacSupPinned:
			state = "위축"
		}
		// 전력 막대(상태 글자가 길면 그만큼 줄인다)
		gapR := 48 * u.Sc
		if state != "" {
			if sw, _ := u.measure(tr(state), 11, false); sw+10*u.Sc > gapR {
				gapR = sw + 10*u.Sc
			}
		}
		bx, bw := tx+58*u.Sc, rr.W-34*u.Sc-58*u.Sc-gapR
		if bw > 4*u.Sc {
			// 위: 전력, 아래: 제압(지휘관은 제압 막대가 없다)
			hy := 11.0
			if !sq.Hero {
				hy = 8
				vector.FillRect(dst, float32(bx), float32(rr.Y+17*u.Sc), float32(bw), float32(4*u.Sc), color.NRGBA{10, 18, 24, 255}, false)
				vector.FillRect(dst, float32(bx), float32(rr.Y+17*u.Sc), float32(bw*clamp01(sq.sup()/100)), float32(4*u.Sc), tacSupColor(sq.sup()), false)
			}
			vector.FillRect(dst, float32(bx), float32(rr.Y+hy*u.Sc), float32(bw), float32(6*u.Sc), color.NRGBA{60, 14, 12, 255}, false)
			vector.FillRect(dst, float32(bx), float32(rr.Y+hy*u.Sc), float32(bw*clamp01(sq.hpFrac())), float32(6*u.Sc), colGreen, false)
		}
		// 대열과 엄폐: 숙련도 칸 오른쪽
		tacFormMark(dst, sq.Form, tx+27*u.Sc, rr.Y+19*u.Sc, 8*u.Sc, color.NRGBA{232, 222, 190, 255})
		tacCoverMark(dst, sq.cover, tx+40*u.Sc, rr.Y+19*u.Sc, 7*u.Sc)
		if state != "" {
			sc := colGold
			if state == "와해" || state == "위축" {
				sc = tacSupColor(sq.sup())
			}
			u.text(dst, state, rr.X+rr.W-4*u.Sc, rr.Y+7*u.Sc, 11, sc, alignRight)
		}
		if u.hover(rr) {
			u.tooltip = append(u.tooltip[:0], fmt.Sprintf("%s 분대", GD.Units[sq.UID].Name),
				fmt.Sprintf("인원 %d/%d · 숙련도: %s", alive, sq.Size, tacVetNames[sq.Rank]))
			if !sq.Hero {
				u.tooltip = append(u.tooltip, tacSquadNote(sq))
			}
			u.tooltip = append(u.tooltip, "눌러서 선택, 두 번 눌러 화면 이동")
			if u.clicked(rr) {
				if h.clock-h.lastClk < 0.35 && h.lastClkID == -sq.ID {
					x, yy := sq.center()
					h.r.CenterOn(x, yy)
				}
				h.lastClk, h.lastClkID = h.clock, -sq.ID
				h.tacSelectSquad(sq)
			}
		}
		y += 31 * u.Sc
	}
	// 퇴각·보충 단추
	bw := (r.W - 14*u.Sc) / 2
	by := r.Y + r.H - 36*u.Sc
	canRet, canRe := false, false
	var reCost Cost
	for _, sq := range selected {
		if !sq.Retreat {
			x, yy := sq.center()
			if _, d := g.tacNearestBase(sq.Owner, x, yy); d > 2 {
				canRet = true
			}
		}
		if ok, _ := h.tacCanReinforce(sq); ok {
			canRe = true
			c, _ := g.tacReinforceCost(sq)
			reCost.F += c.F
			reCost.G += c.G
		}
	}
	rb := rect{r.X + 5*u.Sc, by, bw, 30 * u.Sc}
	if u.button(dst, rb, "퇴각", canRet) {
		h.tacRetreatSel()
	}
	if u.hover(rb) {
		u.tooltip = append(u.tooltip[:0], "퇴각 (T)", "선택한 분대를 가장 가까운 본부·전진기지로 물립니다. 더 빨리 움직이고 피해를 덜 받지만, 도착할 때까지 다른 명령을 받지 않습니다.")
	}
	fb := rect{r.X + 9*u.Sc + bw, by, bw, 30 * u.Sc}
	if u.button(dst, fb, "보충", canRe) {
		h.tacReinforceSel()
	}
	if u.hover(fb) {
		u.tooltip = append(u.tooltip[:0], "보충 (G)", "본부·전진기지 근처에서 잃은 인원을 채웁니다. 새 분대를 만드는 것보다 쌉니다.")
		u.tipCost, u.tipHas = reCost, true
	}
}

func (h *HUD) tacCanReinforce(sq *TacSquad) (bool, string) {
	g := h.g
	if sq.Retreat {
		return false, "퇴각 중"
	}
	if sq.Size-len(sq.alive())-sq.Pending <= 0 {
		return false, "정원이 찼습니다"
	}
	x, y := sq.center()
	if b, d := g.tacNearestBase(sq.Owner, x, y); b == nil || d > tacBaseRadius {
		return false, "본부나 전진기지 근처에서만 보충할 수 있습니다"
	}
	return true, ""
}

func (h *HUD) tacRetreatSel() {
	g := h.g
	n := 0
	for _, sq := range g.tacSelectedSquads(h.ownSel()) {
		if g.TacRetreat(sq) {
			n++
		}
	}
	if n > 0 {
		g.msg(fmt.Sprintf("분대 %d개 퇴각", n), hexc(0xd0d0d0))
	}
}

func (h *HUD) tacReinforceSel() {
	g := h.g
	n, why := 0, ""
	for _, sq := range g.tacSelectedSquads(h.ownSel()) {
		if ok, w := g.TacReinforce(sq); ok {
			n++
		} else if w != "" {
			why = w
		}
	}
	if n > 0 {
		g.msg(fmt.Sprintf("분대 %d개 보충 시작", n), hexc(0xc0e0a0))
	} else if why != "" {
		g.msg(why, hexc(0xff9070))
	}
}

// tacUnitCmds: 분대 명령(퇴각 T, 보충 G).
func (h *HUD) tacUnitCmds(add func(Cmd)) {
	g := h.g
	squads := g.tacSelectedSquads(h.ownSel())
	if len(squads) == 0 {
		return
	}
	canRet := false
	canRe, why := false, ""
	var reCost Cost
	for _, sq := range squads {
		if !sq.Retreat {
			canRet = true
		}
		if ok, w := h.tacCanReinforce(sq); ok {
			canRe = true
			c, _ := g.tacReinforceCost(sq)
			reCost.F += c.F
			reCost.G += c.G
		} else {
			why = w
		}
	}
	if canRe {
		why = ""
		if !g.P[g.Human].CanAfford(reCost) {
			why = "자원 부족"
		}
	}
	add(Cmd{Name: "퇴각", Label: "퇴각", OK: canRet, Pos: 4, Why: ternS(canRet, "", "퇴각 중"),
		Desc: "가장 가까운 본부·전진기지로 물립니다. 더 빨리 움직이고 피해를 덜 받지만, 도착할 때까지 다른 명령을 받지 않습니다.", Do: h.tacRetreatSel})
	add(Cmd{Name: "보충", Label: "보충", OK: canRe, Pos: 9, Cost: reCost, Why: why,
		Desc: "본부·전진기지 근처에서 잃은 인원을 채웁니다. 새 분대를 만드는 것보다 쌉니다.", Do: h.tacReinforceSel})
	// 대열: 쓸 수 있는 분대를 골랐을 때만 단추가 나온다. 켜져 있으면 다시 눌러 푼다.
	for _, f := range []int{tacFormWall, tacFormWedge} {
		f := f
		can, on := false, true
		for _, sq := range squads {
			if sq.canForm(f) {
				can = true
				if sq.Form != f {
					on = false
				}
			}
		}
		if !can {
			continue
		}
		desc := fmt.Sprintf("어깨를 맞대고 한 줄로 섭니다. 정면에서 날아오는 원거리 피해 -%d%%, 이동 속도 -%d%%. 다시 누르면 대열을 풉니다.",
			int(math.Round((1-tacWallFrontRanged)*100)), int(math.Round((1-tacWallSpeed)*100)))
		if f == tacFormWedge {
			desc = fmt.Sprintf("앞이 뾰족한 대형으로 들이칩니다. 쉬었다가 처음 친 뒤 %d초 동안 근접 피해 +%d%%, 원거리 피해 +%d%%. 대신 옆과 뒤에서 받는 추가 피해가 %d%% 더 커집니다. 다시 누르면 대열을 풉니다.",
				int(tacWedgeChargeSec), int(math.Round((tacWedgeCharge-1)*100)), int(math.Round((tacWedgeChargeShot-1)*100)), int(math.Round((tacWedgeFlankMul-1)*100)))
		}
		add(Cmd{Name: "대열: " + tacFormNames[f], Label: ternS(on, "▶", "") + tacFormNames[f], OK: true, Pos: f + 1, Desc: desc, Do: func() {
			to := f
			if on {
				to = tacFormNone
			}
			n := 0
			for _, sq := range g.tacSelectedSquads(h.ownSel()) {
				if sq.canForm(f) && g.TacSetForm(sq, to) {
					n++
				}
			}
			if n > 0 {
				g.msg("대열: "+tacFormNames[to], hexc(0xd0d0d0))
			}
		}})
	}
}

// tacBldCmds: 전술 전투의 건물 명령. 본부는 지휘관·기술 단계·건설, 생산 건물은 분대 생산.
func (h *HUD) tacBldCmds(u *UI, b *Ent, add func(Cmd)) {
	g := h.g
	p := g.P[g.Human]
	t := g.Tac
	if b.Owner != g.Human {
		return
	}
	train := func(uid, pos int, hero bool, tier int) {
		un := GD.Units[uid]
		if un == nil {
			return
		}
		ok, _, why := g.tacTrainOK(p, b, uid)
		c := p.UnitCost(un)
		if ok && !p.CanAfford(c) {
			why = "자원 부족"
		}
		n := 0
		for _, q := range b.BQueue {
			if q.Unit == uid {
				n++
			}
		}
		badge := ""
		if n > 0 {
			badge = itoa(n)
		}
		name, desc := fmt.Sprintf("%s 분대", un.Name), un.Desc
		if hero {
			name = fmt.Sprintf("지휘관: %s", un.Name)
			desc = "전장에 하나만 둘 수 있습니다. 쓰러지면 본부에서 다시 부릅니다."
		} else if sz := tacSquadSize(un); sz > 1 {
			desc = fmt.Sprintf("%d기 분대", sz) + "\n" + desc // 줄을 나눠 두 문장을 따로 번역한다
		}
		add(Cmd{Name: name, Icon: u.unitIcon(uid, p.Civ, p.ColorIdx, 96), Cost: c, OK: ok, Why: why, Badge: badge, Desc: desc, Pos: pos, Do: func() {
			if !g.tacCmdTrain(p, b, uid) {
				g.msg("자원이 부족합니다.", hexc(0xff9070))
			}
		}})
	}
	if b.TacRole != tacRoleHQ {
		if b.TacRole == 0 && tacIsProd(b.BK) {
			pos := 0
			for _, o := range g.tacLineOpts(p) {
				if o.Bld == b.BK {
					train(o.UID, pos, false, o.Tier)
					pos++
				}
			}
		}
		return
	}
	if uid := g.tacCommanderUnit(p); uid != 0 {
		train(uid, 0, true, 1)
	}
	if p.Age < 3 {
		c := tacTierCost[clampi(p.Age-1, 0, 1)]
		busy := t.TierT[p.ID] > 0
		why, badge := "", ""
		if busy {
			why = "이미 올리는 중"
			badge = fmt.Sprintf("%d%%", int(100*t.TierT[p.ID]/tacTierSec(p.Age)))
		} else if !p.CanAfford(c) {
			why = "자원 부족"
		}
		add(Cmd{Name: fmt.Sprintf("기술 %d단계로 올리기", p.Age+1), Label: fmt.Sprintf("기술 %d단계", p.Age+1), Cost: c, OK: !busy, Why: why, Badge: badge, Pos: 4,
			Desc: "더 강한 병종과 건물을 쓸 수 있게 됩니다. 이미 있는 분대도 새 단계의 병종으로 바뀌고, 분대 한도가 늘어납니다.", Do: func() {
				if ok, w := g.TacTierUp(p); !ok && w != "" {
					g.msg(w, hexc(0xff9070))
				}
			}})
	}
	pos := 5
	for _, k := range tacBuildMenu {
		k := k
		ok, why := g.CanBuildKind(p, k)
		if !ok && why == "이 진영은 지을 수 없음" {
			continue
		}
		c := p.BldCost(k)
		if ok && !p.CanAfford(c) {
			why = "자원 부족"
		}
		name, desc := bldNameFor(p, k), "본부 둘레에 짓습니다. 일꾼 없이 스스로 올라갑니다."
		switch k {
		case BTownCenter:
			name, desc = "전진기지", "점령한 거점 둘레에만 짓습니다. 분대가 이곳으로 퇴각하고, 근처에서 보충하며 회복합니다."
		case BTower:
			desc = "본부나 점령한 거점 둘레에 짓습니다. 다가오는 지상의 적을 쏩니다."
		case BDefAir:
			desc = "본부나 점령한 거점 둘레에 짓습니다. 공중의 적을 쏩니다."
		case BBarracks:
			desc = "보병 분대를 생산합니다." + "\n" + desc
		case BStable:
			desc = "기동 분대를 생산합니다." + "\n" + desc
		case BSiege:
			desc = "기갑·포병 분대를 생산합니다." + "\n" + desc
		case BAirbase:
			desc = "항공 분대를 생산합니다. 비행 유닛은 거점을 점령하지 못합니다." + "\n" + desc
		}
		add(Cmd{Name: name, Icon: u.bldIcon(k, p.Civ, p.ColorIdx, p.Age, 96), Cost: c, OK: ok, Why: why, Desc: desc, Pos: pos, Do: func() { h.placing = k }})
		pos++
	}
}

// tacSurface: 반투명 판(화면 양식이 다른 판은 이 함수만 바꾼다).
func tacSurface(dst *ebiten.Image, r rect, sc float64) {
	vector.FillRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), color.NRGBA{30, 24, 18, 226}, false)
	vector.StrokeRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), float32(math.Max(1, 1.5*sc)), colGoldDim, false)
}

// tacPickOK: 지도 고르기 창에 보일 지도인가(전술 전투가 아니면 모두).
func tacPickOK(mode, key string) bool { return mode != tacMode || tacMapOK(key) }

// ---- 땅 위 표시 ----

// drawTacGround: 거점 둘레의 점령 반경 고리(주인 색)와 진행도.
func (h *HUD) drawTacGround(dst *ebiten.Image, r *Renderer) {
	g := h.g
	const seg = 40
	for i := range g.Tac.Points {
		pt := &g.Tac.Points[i]
		sx, sy := r.ToScreen(pt.X, pt.Y, 0)
		if sx < -300 || sy < -300 || sx > float64(r.W)+300 || sy > float64(r.H)+300 {
			continue
		}
		arc := func(f0, f1 float64, c color.NRGBA, w float64) {
			var p vector.Path
			n := int(math.Ceil((f1 - f0) * seg))
			for k := 0; k <= n; k++ {
				a := (f0 + (f1-f0)*float64(k)/float64(max(1, n))) * 2 * math.Pi
				x, y := r.ToScreen(pt.X+math.Cos(a)*tacCaptureRadius, pt.Y+math.Sin(a)*tacCaptureRadius, 0)
				if k == 0 {
					p.MoveTo(float32(x), float32(y))
				} else {
					p.LineTo(float32(x), float32(y))
				}
			}
			op := &vector.DrawPathOptions{AntiAlias: false}
			op.ColorScale.ScaleWithColor(c)
			vector.StrokePath(dst, &p, &vector.StrokeOptions{Width: float32(w * r.S)}, op)
		}
		c := g.tacPointColor(pt.Owner)
		c.A = 190
		if pt.Fight && int(h.clock*3)%2 == 0 {
			c = color.NRGBA{255, 244, 220, 230}
		}
		arc(0, 1, color.NRGBA{10, 14, 16, 150}, 4.2)
		arc(0, 1, c, 2.2)
		if pt.Prog > 0 && pt.CapBy >= 0 {
			pc := g.tacPointColor(pt.CapBy)
			arc(0, clamp01(pt.Prog), pc, 5)
		}
	}
}

// drawTacLabels: 거점 위 이름표와 점령 막대.
func (h *HUD) drawTacLabels(dst *ebiten.Image, u *UI) {
	g, r := h.g, h.r
	for i := range g.Tac.Points {
		pt := &g.Tac.Points[i]
		sx, sy := r.ToScreen(pt.X, pt.Y, 2.4)
		if sx < -100 || sy < -100 || sx > float64(u.W)+100 || sy > float64(u.H)+100 {
			continue
		}
		c := g.tacPointColor(pt.Owner)
		tacPointGlyph(dst, pt.Kind, sx, sy-12*u.Sc, 8*u.Sc, c)
		name := tr(tacPointNames[pt.Kind])
		w, _ := u.measure(name, 12, true)
		vector.FillRect(dst, float32(sx-w/2-5*u.Sc), float32(sy+1*u.Sc), float32(w+10*u.Sc), float32(18*u.Sc), color.NRGBA{12, 20, 24, 200}, false)
		u.textB(dst, name, sx, sy+2*u.Sc, 12, c, alignCenter)
		if pt.Prog > 0 && pt.CapBy >= 0 {
			bw := 70 * u.Sc
			vector.FillRect(dst, float32(sx-bw/2-1), float32(sy+21*u.Sc), float32(bw+2), float32(7*u.Sc), color.NRGBA{8, 12, 14, 230}, false)
			vector.FillRect(dst, float32(sx-bw/2), float32(sy+22*u.Sc), float32(bw*clamp01(pt.Prog)), float32(5*u.Sc), g.tacPointColor(pt.CapBy), false)
		}
	}
	h.drawTacSquadMarks(dst, u)
}

// drawTacSquadMarks: 분대 머리 위의 제압 막대, 엄폐·대열 표시, 측후방 피격·와해 글자, 그리고 마우스 아래 땅의 엄폐.
// 내 분대는 제압을 받았거나 골랐을 때, 다른 편 분대는 보이는 곳에서 제압을 받았을 때만 그린다.
func (h *HUD) drawTacSquadMarks(dst *ebiten.Image, u *UI) {
	g, r := h.g, h.r
	if g.Human < 0 || g.Human >= len(g.P) {
		return
	}
	hp := g.P[g.Human]
	isSel := map[int]bool{}
	for _, sq := range g.tacSelectedSquads(h.ownSel()) {
		isSel[sq.ID] = true
	}
	for _, sq := range g.Tac.order {
		if sq.Hero || len(sq.members) == 0 {
			continue
		}
		x, y := sq.center()
		mine := sq.Owner == g.Human
		flash := sq.flankK > 0 && g.Time-sq.flankT < tacFlankShowSec && sq.flankT > 0
		if !mine {
			if i := g.Map.I(int(x), int(y)); hp.Visible != nil && (i < 0 || i >= len(hp.Visible) || !hp.Visible[i]) {
				continue
			}
			if sq.Sup < 5 && !flash {
				continue
			}
		} else if sq.Sup < 5 && !isSel[sq.ID] && !flash && !sq.Retreat {
			continue
		}
		sx, sy := r.ToScreen(x, y, 1.5)
		if sx < -60 || sy < -60 || sx > float64(u.W)+60 || sy > float64(u.H)+60 {
			continue
		}
		bw, bh := 36*u.Sc, 4*u.Sc
		vector.FillRect(dst, float32(sx-bw/2-1), float32(sy-1), float32(bw+2), float32(bh+2), color.NRGBA{6, 10, 12, 210}, false)
		vector.FillRect(dst, float32(sx-bw/2), float32(sy), float32(bw*clamp01(sq.sup()/100)), float32(bh), tacSupColor(sq.sup()), false)
		if mine {
			tacCoverMark(dst, sq.cover, sx-bw/2-11*u.Sc, sy-3*u.Sc, 8*u.Sc)
			tacFormMark(dst, sq.Form, sx+bw/2+4*u.Sc, sy-2*u.Sc, 8*u.Sc, color.NRGBA{236, 226, 196, 255})
		}
		label, lc := "", color.NRGBA{255, 214, 120, 255}
		switch {
		case flash && sq.flankK == 2:
			label = "후방 피격!"
		case flash:
			label = "측면 피격!"
		case sq.Retreat && sq.Broken:
			label = "와해"
		}
		if label != "" {
			if mine || label == "와해" {
				lc = color.NRGBA{255, 128, 104, 255}
			}
			name := tr(label)
			w, _ := u.measure(name, 11, true)
			vector.FillRect(dst, float32(sx-w/2-3*u.Sc), float32(sy-17*u.Sc), float32(w+6*u.Sc), float32(15*u.Sc), color.NRGBA{10, 14, 16, 190}, false)
			u.textB(dst, name, sx, sy-16*u.Sc, 11, lc, alignCenter)
		}
	}
	// 마우스 아래 땅의 엄폐(내 분대를 골랐을 때만)
	if len(isSel) == 0 || h.overHUD(u, u.mx, u.my) {
		return
	}
	wx, wy := r.ToWorld(u.mx, u.my)
	if !g.Map.In(int(wx), int(wy)) || hp.Explored != nil && !hp.Explored[g.Map.I(int(wx), int(wy))] {
		return
	}
	if c := g.tacCoverAt(wx, wy); c != tacCoverNone {
		txt := tr(tacCoverNames[c]) + " · " + tr(fmt.Sprintf("원거리 피해 -%d%%", int(math.Round((1-tacCoverMul(c))*100))))
		w, _ := u.measure(txt, 11, false)
		bx, by := u.mx+18*u.Sc, u.my+16*u.Sc
		vector.FillRect(dst, float32(bx-3*u.Sc), float32(by-1*u.Sc), float32(w+19*u.Sc), float32(16*u.Sc), color.NRGBA{10, 14, 16, 200}, false)
		tacCoverMark(dst, c, bx, by+2*u.Sc, 8*u.Sc)
		u.text(dst, txt, bx+12*u.Sc, by, 11, colText, alignLeft)
	}
}

// drawTacMinimap: 미니맵 위 거점.
func (h *HUD) drawTacMinimap(dst *ebiten.Image, u *UI, mm rect) {
	g := h.g
	n := float64(g.Map.W)
	for i := range g.Tac.Points {
		pt := &g.Tac.Points[i]
		px, py := mm.X+mm.W/2+(pt.X-pt.Y)/n*mm.W/2, mm.Y+(pt.X+pt.Y)/n*mm.H/2
		tacPointGlyph(dst, pt.Kind, px, py, math.Max(3.4, 4*u.Sc), g.tacPointColor(pt.Owner))
		if pt.Prog > 0 && pt.CapBy >= 0 && int(h.clock*2)%2 == 0 && h.tacPointSeen(pt) {
			vector.StrokeCircle(dst, float32(px), float32(py), float32(math.Max(6, 7*u.Sc)), 1.5, g.tacPointColor(pt.CapBy), false)
		}
	}
}

// drawTacInfo: 한 분대만 골랐을 때 정보 칸 머리에 분대 요약을 그린다. 그린 높이를 돌려준다.
func (h *HUD) drawTacInfo(dst *ebiten.Image, u *UI, ir rect) float64 {
	g := h.g
	squads := g.tacSelectedSquads(h.sel)
	if len(squads) != 1 || len(h.sel) < 2 {
		return 0
	}
	for _, e := range h.sel {
		if e.Squad != squads[0].ID {
			return 0
		}
	}
	sq := squads[0]
	name := fmt.Sprintf("%s 분대", GD.Units[sq.UID].Name)
	u.textB(dst, name, ir.X+10*u.Sc, ir.Y+6*u.Sc, 15, colGold, alignLeft)
	nw, _ := u.measure(name, 15, true)
	info := tr(fmt.Sprintf("인원 %d/%d · 숙련도: %s", len(sq.alive()), sq.Size, tacVetNames[sq.Rank]))
	if sq.Rank < 3 {
		info += fmt.Sprintf("  (%d/%d)", int(sq.XP), int(tacVetXP[sq.Rank]))
	}
	if sq.Retreat {
		info += " · " + tr("퇴각 중")
	}
	u.text(dst, info, ir.X+20*u.Sc+nw, ir.Y+8*u.Sc, 12, colText, alignLeft)
	if sq.Hero {
		return 24 * u.Sc
	}
	// 둘째 줄: 제압 막대와 엄폐·대열
	y := ir.Y + 26*u.Sc
	bw := 70 * u.Sc
	vector.FillRect(dst, float32(ir.X+10*u.Sc), float32(y+4*u.Sc), float32(bw), float32(6*u.Sc), color.NRGBA{10, 18, 24, 255}, false)
	vector.FillRect(dst, float32(ir.X+10*u.Sc), float32(y+4*u.Sc), float32(bw*clamp01(sq.sup()/100)), float32(6*u.Sc), tacSupColor(sq.sup()), false)
	note := tacSquadNote(sq)
	if sq.sup() >= tacSupPinned {
		note += " · " + tr("위축") + fmt.Sprintf(" (-%d%%)", int(math.Round(tacPinnedRate*sq.pinned()*100)))
	}
	u.text(dst, note, ir.X+18*u.Sc+bw, y, 12, colText, alignLeft)
	return 42 * u.Sc
}

// drawTacSetupNote: 설정 화면에서 전술 전투를 골랐을 때 쓰지 않는 항목 자리에 규칙을 적는다.
func (a *App) drawTacSetupNote(dst *ebiten.Image, r rect) {
	u := &a.ui
	u.inset(dst, r)
	notes := []string{
		"본부는 진영의 기념물입니다. 방어 시설과 함께 시작하며 매우 튼튼합니다.",
		"상대의 승리 점수를 0으로 만들거나 상대 본부를 파괴하면 승리합니다.",
		"일꾼과 채집이 없습니다. 지상 유닛으로 거점을 점령하면 보급 물자·전략 물자·지휘력이 들어옵니다.",
		"유닛은 분대로 생산합니다. 다친 분대는 퇴각시키고 본부 근처에서 보충하세요.",
		"집중 사격을 받은 분대는 제압되어 스스로 물러납니다. 엄폐물 곁에서는 원거리 피해를 덜 받고, 옆이나 뒤에서 맞으면 더 큰 피해를 받습니다.",
		"승리 거점을 모두 잃으면 본부가 고립되어 더 쉽게 부서지고 반격도 약해집니다.",
		"포대·공성 무기는 본부와 본부 방어탑에 두 배 피해를 줍니다.",
	}
	// 번역문 길이에 맞춰 글자 크기를 고른다(제목은 자리가 남을 때만)
	var lines []string
	size, lh, top := 12.0, 17.0, 32.0
	for _, try := range [][3]float64{{12, 17, 32}, {11, 15, 30}, {11, 15, 8}, {10, 13.5, 7}, {9, 12, 6}} {
		size, lh, top = try[0], try[1], try[2]
		lines = lines[:0]
		for _, s := range notes {
			lines = append(lines, u.wrap("· "+tr(s), r.W-24*u.Sc, size)...)
		}
		if (top+lh*float64(len(lines))+4)*u.Sc <= r.H {
			break
		}
	}
	if top > 20 {
		u.textB(dst, "전술 전투", r.X+12*u.Sc, r.Y+8*u.Sc, 15, colGold, alignLeft)
	}
	y := r.Y + top*u.Sc
	for _, l := range lines {
		if y > r.Y+r.H-lh*u.Sc+2 {
			break
		}
		u.text(dst, l, r.X+12*u.Sc, y, size, colText, alignLeft)
		y += lh * u.Sc
	}
}

// tacPointSeen: 점령 진행 상황은 내 편이 점령 중이거나 그 자리가 보일 때만 알려 준다(주인은 늘 보인다).
func (h *HUD) tacPointSeen(pt *TacPoint) bool {
	g := h.g
	if g.Human < 0 || g.Human >= len(g.P) {
		return true
	}
	if pt.CapBy >= 0 && pt.CapBy < len(g.P) && g.Allied(pt.CapBy, g.Human) {
		return true
	}
	hp := g.P[g.Human]
	i := g.Map.I(int(pt.X), int(pt.Y))
	return hp.Visible == nil || i < 0 || i >= len(hp.Visible) || hp.Visible[i]
}
