package main

import (
	"fmt"
	"image/color"
	"math"
	"sort"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const gridKeys = "QWERTASDFGZXCVB"

var gridKeyCodes = []ebiten.Key{ebiten.KeyQ, ebiten.KeyW, ebiten.KeyE, ebiten.KeyR, ebiten.KeyT, ebiten.KeyA, ebiten.KeyS, ebiten.KeyD, ebiten.KeyF, ebiten.KeyG, ebiten.KeyZ, ebiten.KeyX, ebiten.KeyC, ebiten.KeyV, ebiten.KeyB}

type Cmd struct {
	Icon  *ebiten.Image
	Label string
	Name  string
	Desc  string
	Cost  Cost
	OK    bool
	Why   string
	Badge string
	Do    func()
	Pos   int
	Top   bool
}

type HUD struct {
	edge      edgeScroll // 화면 가장자리 스크롤 판정
	g         *Game
	r         *Renderer
	sel       []*Ent
	dragging  bool
	dx0, dy0  float64
	placing   BKind
	page      int
	cmdPage   int
	cmdPageOf [2]int
	cmdMode   int
	supKey    string
	abKey     string
	groups    [10][]int
	sbMemo    []sbMemo
	groupT    [10]float64
	lastClk   float64
	lastClkID int
	chatOn    bool
	chat      []rune
	menuOn    bool
	sndOn     bool
	guideOn   bool
	civInfo   bool
	cheatOn   bool
	objOn     bool
	statsOn   bool
	diploOn   bool
	overSeen  bool
	idleI     int
	zoom      float64
	baseS     float64
	mmDrag    bool
	mdrag     bool
	mdx, mdy  float64
	popWarnT  float64
	app       *App
	clock     float64
	statTab   int
	statLine  int

	formation int
	markID    int
	markT     float64
	wallDrag  bool
	wx0, wy0  int
	gateAxis  int

	modNoticeT   float64 // 모드가 꺼진 저장 파일 안내를 닫을 시각(m738_mods_ui.go)
	modNoticeOff bool
}

func (h *HUD) init(app *App, g *Game, r *Renderer) {
	*h = HUD{g: g, r: r, placing: -1, zoom: 1, app: app}
	h.objOn = g.S.Campaign != nil
	if snd != nil {
		go prewarmVoices(g.P[g.Human].Civ.Key)
	}
	r.Reset(g)
	if tc := g.homeBuilding(g.Human); tc != nil {
		r.CenterOn(tc.CX()+2, tc.CY()+2)
	} else {
		for _, e := range g.Kuli {
			if e.Owner == g.Human {
				r.CenterOn(e.X, e.Y)
				break
			}
		}
	}
}

func (h *HUD) topRect(u *UI) rect { return rect{0, 0, float64(u.W), 34 * u.Sc} }
func (h *HUD) bottomRect(u *UI) rect {
	return rect{0, float64(u.H) - 212*u.Sc, float64(u.W), 212 * u.Sc}
}
func (h *HUD) gridRect(u *UI) rect {
	b := h.bottomRect(u)
	return rect{b.X + 12*u.Sc, b.Y + 16*u.Sc, 5*58*u.Sc + 4*u.Sc, 3*58*u.Sc + 2*u.Sc}
}
func (h *HUD) miniRect(u *UI) rect {
	b := h.bottomRect(u)
	w := 340 * u.Sc
	return rect{b.X + b.W - w - 14*u.Sc, b.Y + 18*u.Sc, w, w / 2}
}
func (h *HUD) infoRect(u *UI) rect {
	gr, mm := h.gridRect(u), h.miniRect(u)
	b := h.bottomRect(u)
	x := gr.X + gr.W + 16*u.Sc
	return rect{x, b.Y + 14*u.Sc, mm.X - 50*u.Sc - x, b.H - 28*u.Sc}
}

func (h *HUD) overHUD(u *UI, x, y float64) bool {
	if h.topRect(u).In(x, y) || h.bottomRect(u).In(x, y) {
		return true
	}
	if h.menuOn || h.civInfo || h.cheatOn || (h.g.Over && !h.overSeen) || h.statsOn || h.diploOn {
		return true
	}
	if h.objOn && h.objRect(u).In(x, y) {
		return true
	}
	if h.g.Tac != nil && (h.tacScoreRect(u).In(x, y) || h.tacPanelRect(u).In(x, y)) {
		return true
	}
	return false
}

func (h *HUD) objRect(u *UI) rect {
	return rect{float64(u.W) - 380*u.Sc, 44 * u.Sc, 370 * u.Sc, 60*u.Sc + float64(len(h.objectives()))*24*u.Sc}
}

func (h *HUD) objectives() []Objective {
	if h.g.S.Campaign != nil {
		var out []Objective
		for _, o := range h.g.S.Campaign.Obj {
			if !o.Hidden {
				out = append(out, o)
			}
		}
		return out
	}
	return nil
}

func (h *HUD) refreshSel() {
	h.sel = h.sel[:0]
	for _, e := range h.g.Kuli {
		if e.Sel {
			if e.Dead || e.In != 0 || (e.T == ENature && e.Amount <= 0 && e.NK != NRelic && e.NK != NSheep && e.NK != NDeer && e.NK != NBoar) {
				e.Sel = false
				continue
			}
			h.sel = append(h.sel, e)
		}
	}
	if h.g.Tac != nil {
		h.sel = h.g.tacSelectSquads(h.sel, h.g.Human)
	}
	sort.SliceStable(h.sel, func(i, j int) bool { return h.sel[i].ID < h.sel[j].ID })
}

func (h *HUD) clearSel() {
	for _, e := range h.sel {
		e.Sel = false
	}
	h.sel = h.sel[:0]
	h.page = 0
	h.cmdMode = 0
}

func (h *HUD) selectOnly(e *Ent) {
	h.clearSel()
	if e != nil {
		e.Sel = true
		h.sel = append(h.sel, e)
	}
}

func (h *HUD) ownSel() []*Ent {
	var out []*Ent
	for _, e := range h.sel {
		if e.Owner == h.g.Human && !e.Dead {
			out = append(out, e)
		}
	}
	return out
}

func (h *HUD) pick(sx, sy float64) *Ent {
	g, r := h.g, h.r
	hp := g.P[g.Human]
	var best *Ent
	bestP, bestD := -1, math.Inf(1)
	for _, e := range g.Kuli {
		if e.Dead || e.In != 0 {
			continue
		}
		cx, cy := e.CX(), e.CY()
		xi, yi := int(cx), int(cy)
		if !g.Map.In(xi, yi) {
			continue
		}
		i := g.Map.I(xi, yi)
		if !hp.NoFog && hp.Explored != nil {
			if e.T == EUnit && (!hp.Visible[i] || e.Ab != nil && g.abHidden(hp, e)) && !g.Allied(e.Owner, g.Human) {
				continue
			}
			if e.T != EUnit && !hp.Explored[i] {
				continue
			}
		}
		switch e.T {
		case EUnit:
			px, py := r.ToScreen(e.X, e.Y, unitZ(e, r.clock))
			hw, top := 13*r.S, 36*r.S
			if k := e.U.SFH; k > 1.15 {
				hw, top = 13*r.S*math.Min(4, k*0.9), 36*r.S*math.Min(6, k*0.9)
			}
			if e.U.Cat == "cavalry" || e.U.Cat == "camel" {
				hw, top = 22*r.S, 46*r.S
			}
			if e.U.Cat == "elephant" || e.U.Cat == "siege" || e.U.Int == "h_armoured_war_wagon" || e.U.Int == "h_armoured_war_wagon_v" {
				hw, top = 38*r.S, 72*r.S
			}
			if e.IsShip() {
				scale := r.S * fantasyShipDisplayMul(e.U)
				hw, top = 48*scale, 84*scale
			}
			if publicUmarBig(sfUnitByID[e.U.ID]) {
				hw, top = hw*publicUmarDraw, top*publicUmarDraw
			}
			if sx > px-hw && sx < px+hw && sy > py-top && sy < py+6*r.S {
				d := math.Hypot(sx-px, (sy-py+top/2)*0.6)
				if bestP < 2 || d < bestD {
					best, bestP, bestD = e, 2, d
				}
			}
		case EBuilding:
			if bestP >= 2 {
				continue
			}
			for _, z := range []float64{0, 0.8, 1.6} {
				wx, wy := r.ToWorld(sx, sy+z*isoZ*r.S)
				if wx >= e.X && wy >= e.Y && wx < e.X+float64(e.fw()) && wy < e.Y+float64(e.fh()) && (!isFieldK(e.BK) || z == 0) {
					best, bestP = e, 1
					break
				}
			}
		case ENature:
			if bestP >= 1 {
				continue
			}
			for _, z := range []float64{0, 0.5, 1.0} {
				wx, wy := r.ToWorld(sx, sy+z*isoZ*r.S)
				if math.Abs(wx-e.X) < 0.55 && math.Abs(wy-e.Y) < 0.55 || (e.NK == NMonument && math.Abs(wx-e.X) < 1.5 && math.Abs(wy-e.Y) < 1.5) {
					best, bestP = e, 0
					break
				}
			}
		}
	}
	return best
}

func (h *HUD) Update(u *UI) {
	h.edge.tick(1.0 / 60)
	g, r := h.g, h.r
	h.clock += 1.0 / 60
	mx, my := u.mx, u.my
	shift := ebiten.IsKeyPressed(ebiten.KeyShift)
	ctrl := ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)
	h.refreshSel()
	if h.chatOn {
		h.chat = ebiten.AppendInputChars(h.chat)
		if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && len(h.chat) > 0 {
			h.chat = h.chat[:len(h.chat)-1]
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) {
			h.chatOn = false
			s := strings.TrimSpace(string(h.chat))
			if s != "" {

				a, b := h.r.CamX/isoHX, h.r.CamY/isoHY
				g.cheatView = &V3{X: (a + b) / 2, Y: (b - a) / 2}
				res, ok := g.Cheat(g.Human, s)
				g.cheatView = nil
				if ok {
					if res != "" {
						g.msg("치트: "+res, hexc(0xa0e0ff))
					}
				} else {
					g.msg(g.P[g.Human].Name+": "+s, hexc(0xffffff))
				}
			}
			h.chat = h.chat[:0]
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			h.chatOn = false
			h.chat = h.chat[:0]
		}
		u.keys = u.keys[:0]
		return
	}

	if g.S.Sandbox && inpututil.IsKeyJustPressed(ebiten.KeyTab) {
		d := 1
		if ebiten.IsKeyPressed(ebiten.KeyShift) {
			d = -1
		}
		h.switchFaction(d)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF10) {
		h.menuOn = !h.menuOn
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		switch {
		case h.civInfo:
			h.civInfo = false
		case h.cheatOn:
			h.cheatOn = false
		case h.statsOn:
			h.statsOn = false
		case h.diploOn:
			h.diploOn = false
		case h.menuOn && h.sndOn:
			h.sndOn = false
		case h.menuOn && h.guideOn:
			h.guideOn = false
		case h.menuOn:
			h.menuOn = false
		case h.placing >= 0:
			h.placing = -1
		case h.cmdMode != 0:
			h.cmdMode = 0
		case h.page != 0:
			h.page = 0
		case len(h.sel) > 0:
			h.clearSel()
		default:
			h.menuOn = true
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF5) && !g.Over {
		h.quickSave()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF6) && !(g.Over && !h.overSeen) {
		h.diploOn = !h.diploOn
		h.statsOn, h.menuOn = false, false
		return
	}
	if h.statsOn && inpututil.IsKeyJustPressed(ebiten.KeyF2) {
		h.statsOn = false
		return
	}
	if h.menuOn || (g.Over && !h.overSeen) || h.statsOn || h.diploOn {
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF1) {
		h.civInfo, h.cheatOn = !h.civInfo, false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF7) {
		h.cheatOn, h.civInfo = !h.cheatOn, false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF2) {
		h.statsOn = true
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF3) || inpututil.IsKeyJustPressed(ebiten.KeyPause) {
		g.Paused = !g.Paused
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF4) {
		h.objOn = !h.objOn
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) {
		h.chatOn = true
		h.chat = h.chat[:0]
		ebiten.AppendInputChars(nil)
		return
	}
	if h.civInfo || h.cheatOn {
		return
	}

	spd := 900.0 / 60 / r.S * math.Max(1, r.S)
	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		r.CamX -= spd
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		r.CamX += spd
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
		r.CamY -= spd
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
		r.CamY += spd
	}
	// 화면 가장자리 스크롤: HUD 위·게임 화면 밖·HUD에서 누른 단추를 떼기 전에는 하지 않는다(edgeScroll)
	btn := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight)
	btnJust := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight)
	ex, ey := h.edge.step(edgeInput{mx: mx, my: my, w: u.W, h: u.H, sc: u.Sc,
		inside: cursorInside(mx, my, u.W, u.H), overHUD: h.overHUD(u, mx, my),
		focused: ebiten.IsFocused() && !ebiten.IsKeyPressed(ebiten.KeyAlt), pressed: btn, justPressed: btnJust})
	r.CamX += float64(ex) * spd
	r.CamY += float64(ey) * spd

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonMiddle) {
		h.mdrag, h.mdx, h.mdy = true, mx, my
	}
	if h.mdrag {
		if ebiten.IsMouseButtonPressed(ebiten.MouseButtonMiddle) {
			r.CamX -= (mx - h.mdx) / r.S
			r.CamY -= (my - h.mdy) / r.S
			h.mdx, h.mdy = mx, my
		} else {
			h.mdrag = false
		}
	}

	if _, wy := ebiten.Wheel(); wy != 0 && !h.overHUD(u, mx, my) {
		bx, by := r.ToWorld(mx, my)
		h.zoom = math.Max(0.45, math.Min(2.4, h.zoom*math.Pow(1.12, wy)))
		r.S = h.baseS * h.zoom
		ax, ay := r.ToWorld(mx, my)
		ix0, iy0 := projIso(V3{bx, by, 0})
		ix1, iy1 := projIso(V3{ax, ay, 0})
		r.CamX += ix0 - ix1
		r.CamY += iy0 - iy1
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEqual) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadAdd) {
		h.zoom = math.Min(2.4, h.zoom*1.15)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyMinus) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadSubtract) {
		h.zoom = math.Max(0.45, h.zoom/1.15)
	}
	r.ClampCam(g)

	if !ctrl {
		if inpututil.IsKeyJustPressed(ebiten.KeyH) {
			if tc := g.homeBuilding(g.Human); tc != nil {
				h.selectOnly(tc)
				r.CenterOn(tc.CX(), tc.CY())
			}
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyPeriod) {
			h.cycleIdle(true)
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyComma) {
			h.cycleIdle(false)
		}
		if inpututil.IsKeyJustPressed(ebiten.KeySpace) && g.alertT > 0 {
			r.CenterOn(g.AlertX, g.AlertY)
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyDelete) {
			for _, e := range h.ownSel() {
				if e.TacRole == tacRoleHQ || e.TacRole == tacRoleHQTower {
					continue // 본부와 본부 방어 시설은 없앨 수 없다
				}
				g.kill(e, -1)
			}
		}
	}
	for d := 0; d <= 9; d++ {
		k := ebiten.Key0 + ebiten.Key(d)
		if !inpututil.IsKeyJustPressed(k) {
			continue
		}
		if ctrl {
			h.groups[d] = h.groups[d][:0]
			for _, e := range h.ownSel() {
				h.groups[d] = append(h.groups[d], e.ID)
			}
			g.msg(fmt.Sprintf("부대 %d 지정 (%d)", d, len(h.groups[d])), hexc(0xd0d0d0))
		} else if len(h.groups[d]) > 0 {
			if !shift {
				h.clearSel()
			}
			var last *Ent
			for _, id := range h.groups[d] {
				if e := g.E(id); e != nil {
					e.Sel = true
					last = e
				}
			}
			if last != nil && h.clock-h.groupT[d] < 0.4 {
				r.CenterOn(last.CX(), last.CY())
			}
			h.groupT[d] = h.clock
			h.refreshSel()
			h.selSound()
		}
	}

	mm := h.miniRect(u)
	n := float64(g.Map.W)
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && mm.In(mx, my) {
		if _, _, ok := MinimapToWorld(mx, my, mm.X, mm.Y, mm.W, mm.H, n); ok {
			h.mmDrag = true
		}
	}
	if h.mmDrag {
		if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			if wx, wy, _ := MinimapToWorld(mx, my, mm.X, mm.Y, mm.W, mm.H, n); true {
				r.CenterOn(math.Max(0, math.Min(n, wx)), math.Max(0, math.Min(n, wy)))
			}
		} else {
			h.mmDrag = false
		}
		u.clk.ok = false
		return
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) && mm.In(mx, my) {
		if wx, wy, ok := MinimapToWorld(mx, my, mm.X, mm.Y, mm.W, mm.H, n); ok {
			h.commandAt(wx, wy, nil, shift)
		}
		u.clk.ok = false
		return
	}
	over := h.overHUD(u, mx, my)

	if h.placing >= 0 {
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
			h.placing = -1
			h.wallDrag = false
			return
		}
		if isWallK(h.placing) || isGateK(h.placing) {
			h.placeWallOrGate(u, over, shift)
			return
		}
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && !over {
			x, y := h.placeTile()
			var vils []*Ent
			for _, e := range h.ownSel() {
				if e.IsVillager() && h.placing != BFishTrap || e.Fisher() && h.placing == BFishTrap {
					vils = append(vils, e)
				}
			}
			p := g.P[g.Human]
			if b := g.PlaceOrder(p, h.placing, x, y, vils); b != nil {
				if !shift {
					h.placing = -1
					h.page = 0
				}
			} else if !p.CanAfford(p.BldCost(h.placing)) {
				g.msg("자원이 부족합니다.", hexc(0xff9070))
			} else if why := g.sfPlaceWhy(p, h.placing, x, y); why != "" {
				g.msg(why, hexc(0xff9070))
			}
			u.clk.ok = false
		}
		return
	}

	if (h.cmdMode == 1 || h.cmdMode == 6) && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && !over {
		wx, wy := r.ToWorld(mx, my)
		for _, e := range h.ownSel() {
			if e.T == EUnit {
				if h.cmdMode == 6 {
					g.CmdAttackGround(e, wx, wy)
				} else {
					g.CmdAttackMove(e, wx, wy)
				}
			}
		}
		h.cmdMode = 0
		g.FX = append(g.FX, &FX{X: wx, Y: wy, Dur: 0.5, Kind: 3})
		u.clk.ok = false
		return
	}

	if h.cmdMode == 5 && h.abClick(u, mx, my, over, shift) {
		return
	}

	if h.cmdMode == 4 && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && !over {
		wx, wy := r.ToWorld(mx, my)
		if handled, done := zraV17SuperClick(h, wx, wy); handled {
			if done {
				h.cmdMode = 0
			}
			u.clk.ok = false
			return
		}
		if !g.FireSuper(g.P[g.Human], h.supKey, wx, wy) {
			g.msg("지금은 쓸 수 없습니다.", hexc(0xff9070))
		}
		h.cmdMode = 0
		u.clk.ok = false
		return
	}

	if (h.cmdMode == 2 || h.cmdMode == 3) && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && !over {
		wx, wy := r.ToWorld(mx, my)
		if h.cmdMode == 2 {
			if t := h.pick(mx, my); t != nil && t.Owner == g.Human {
				n := 0
				for _, e := range h.ownSel() {
					if g.CmdGarrison(e, t) {
						n++
					}
				}
				if n == 0 {
					g.msg("여기에는 들어갈 수 없습니다.", hexc(0xff9070))
				}
			}
		} else {
			for _, e := range h.ownSel() {
				if len(e.Inside) > 0 && e.T == EUnit {
					g.CmdUnload(e, wx, wy)
				}
			}
		}
		h.cmdMode = 0
		u.clk.ok = false
		return
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && !over {
		h.dragging, h.dx0, h.dy0 = true, mx, my
		u.clk.ok = false
	}
	if h.dragging && !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		h.dragging = false
		if math.Abs(mx-h.dx0) < 6 && math.Abs(my-h.dy0) < 6 {
			e := h.pick(mx, my)
			if e != nil && h.clock-h.lastClk < 0.35 && h.lastClkID == e.ID && e.T == EUnit && e.Owner == g.Human {

				h.clearSel()
				for _, o := range g.Kuli {
					if !o.Dead && o.T == EUnit && o.Owner == g.Human && o.U.ID == e.U.ID {
						sx, sy := r.ToScreen(o.X, o.Y, 0)
						if sx >= 0 && sy >= 0 && sx < float64(u.W) && sy < float64(u.H) {
							o.Sel = true
						}
					}
				}
			} else if shift && e != nil && e.Owner == g.Human {
				e.Sel = !e.Sel
			} else {
				h.selectOnly(e)
			}
			if e != nil {
				h.lastClk, h.lastClkID = h.clock, e.ID
			}
		} else {
			x0, x1 := math.Min(h.dx0, mx), math.Max(h.dx0, mx)
			y0, y1 := math.Min(h.dy0, my), math.Max(h.dy0, my)
			if !shift {
				h.clearSel()
			}
			cnt := 0
			var herds []*Ent
			for _, e := range g.Kuli {
				if e.Dead || e.T != EUnit || e.Owner != g.Human || cnt >= 60 || e.In != 0 {
					continue
				}
				sx, sy := r.ToScreen(e.X, e.Y, 0.3+unitZ(e, r.clock))
				if sx >= x0 && sx <= x1 && sy >= y0 && sy <= y1 {
					if e.IsHerd() {
						herds = append(herds, e)
						continue
					}
					e.Sel = true
					cnt++
				}
			}

			if cnt == 0 {
				for _, e := range herds {
					if cnt < 60 {
						e.Sel = true
						cnt++
					}
				}
			}
		}
		h.page = 0
		h.refreshSel()
		h.selSound()
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) && !over {
		wx, wy := r.ToWorld(mx, my)
		t := h.pick(mx, my)
		h.commandAt(wx, wy, t, shift)
	}

}

func (h *HUD) placeWallOrGate(u *UI, over, shift bool) {
	g := h.g
	p := g.P[g.Human]
	var vils []*Ent
	for _, e := range h.ownSel() {
		if e.IsVillager() {
			vils = append(vils, e)
		}
	}
	done := func(ok bool) {
		if ok && !shift {
			h.placing = -1
			h.page = 0
		} else if !ok && !p.CanAfford(p.BldCost(h.placing)) {
			g.msg("자원이 부족합니다.", hexc(0xff9070))
		}
	}
	if isWallK(h.placing) {
		x, y := h.placeTile()
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && !over {
			h.wallDrag, h.wx0, h.wy0 = true, x, y
			u.clk.ok = false
		}
		if h.wallDrag && !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			h.wallDrag = false
			done(g.PlaceWallLine(p, h.placing, h.wx0, h.wy0, x, y, vils) > 0)
		}
		return
	}

	keep := u.keys[:0]
	for _, k := range u.keys {
		if k == ebiten.KeyR {
			h.gateAxis ^= 1
			continue
		}
		keep = append(keep, k)
	}
	u.keys = keep
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && !over {
		ax, x, y := h.gatePlace()
		done(g.PlaceGateOrder(p, h.placing, x, y, ax, vils) != nil)
		u.clk.ok = false
	}
}

func (h *HUD) gatePlace() (int, int, int) {
	wx, wy := h.r.ToWorld(h.app.ui.mx, h.app.ui.my)
	cx, cy := int(math.Floor(wx)), int(math.Floor(wy))
	ax := h.g.gateAxisAt(h.g.P[h.g.Human], h.placing, cx, cy, h.gateAxis)
	x, y := gateOrigin(h.placing, cx, cy, ax)
	return ax, x, y
}

func (h *HUD) placeTile() (int, int) {
	wx, wy := h.r.ToWorld(h.app.ui.mx, h.app.ui.my)
	s := float64(bldSize(h.g.P[h.g.Human].Civ, h.placing))
	return int(math.Floor(wx - s/2 + 0.5)), int(math.Floor(wy - s/2 + 0.5))
}

func (h *HUD) cycleIdle(vil bool) {
	g := h.g
	var list []*Ent
	for _, e := range g.Kuli {
		if e.Dead || e.T != EUnit || e.Owner != g.Human || e.Ord != OIdle {
			continue
		}
		if vil && (e.IsVillager() || e.Fisher()) || !vil && e.IsMilitary() && !e.Fisher() {
			list = append(list, e)
		}
	}
	if len(list) == 0 {
		return
	}
	h.idleI = (h.idleI + 1) % len(list)
	e := list[h.idleI]
	h.selectOnly(e)
	h.r.CenterOn(e.X, e.Y)
}

func (h *HUD) commandAt(wx, wy float64, t *Ent, shift bool) {
	g := h.g
	sel := h.ownSel()
	if len(sel) == 0 {
		return
	}
	units := []*Ent{}
	for _, e := range sel {
		if e.tacRet {
			continue // 퇴각 중인 분대는 명령을 받지 않는다
		}
		if e.T == EUnit {
			units = append(units, e)
		} else if e.T == EBuilding && e.Built {
			e.Rally, e.RX, e.RY = true, wx, wy
			if t != nil && t.T == ENature {
				e.RX, e.RY = t.X, t.Y
			}
		}
	}
	if len(units) == 0 {
		return
	}
	moved := []*Ent{}
	alt := ebiten.IsKeyPressed(ebiten.KeyAlt)
	for _, e := range units {
		done := false

		if len(e.Inside) > 0 && e.IsShip() && t == nil && !g.Map.Passable(int(wx), int(wy), true) {
			g.CmdUnload(e, wx, wy)
			continue
		}

		if alt && t != nil && t.Owner == g.Human && g.CmdGarrison(e, t) {
			continue
		}
		if t != nil && t.IsHerd() && t.Owner == g.Human && e.IsVillager() {

			if c := g.slaughter(t); c != nil {
				g.CmdGather(e, c)
				t = c
				continue
			}
		}
		if t != nil && t.T == EUnit && t.Owner == g.Human && g.garrisonCap(t) > 0 && !e.IsShip() {
			if g.CmdGarrison(e, t) {
				continue
			}
		}
		if t != nil {
			switch {
			case e.IsTrader() && t.T == EBuilding && t.BK == tradeBld(e) && t.Owner >= 0:

				if t.Owner == g.Human {
					e.THome = t.ID
					if a := g.E(e.TAway); a != nil {
						g.CmdTrade(e, a)
					} else {
						g.CmdMove(e, t.CX(), t.CY())
					}
				} else if ok, why := g.CanTradeWith(e, t); ok {
					g.CmdTrade(e, t)
					h.markID, h.markT = t.ID, h.clock
				} else if why != "" {
					g.msg(why, hexc(0xff9070))
				}
				done = true
			case t.T == ENature:
				switch {
				case e.IsVillager() && t.NK != NRelic && t.NK != NFish && t.NK != NMonument:
					if t.NK == NBoar || t.NK == NDeer || t.NK == NSheep || t.Amount > 0 {
						g.CmdGather(e, t)
						done = true
					}
				case e.Fisher() && t.NK == NFish:
					g.CmdGather(e, t)
					done = true
				case e.CanCarryRelic() && t.NK == NRelic:
					e.Ord, e.Tgt, e.Path = OPickRelic, t.ID, nil
					done = true
				case e.IsMilitary() && (t.NK == NDeer || t.NK == NBoar):
					g.CmdAttack(e, t)
					done = true
				}
			case t.Owner >= 0 && t.Owner != g.Human && !g.Allied(g.Human, t.Owner):

				if e.IsMonk() && t.T == EUnit {
					e.Ord, e.Tgt, e.Path, e.ConvT = OConvert, t.ID, nil, 0
					done = true
				} else if e.St.Atk > 0 || len(e.St.Attacks) > 0 {
					g.CmdAttack(e, t)
					done = true
				}
				if done {
					h.markID, h.markT = t.ID, h.clock
				}
			case t.T == EBuilding && t.Owner == g.Human && t.BK == BFishTrap && e.Fisher():

				switch {
				case !t.Built:
					g.CmdBuild(e, t)
				case t.FoodLeft <= 0:
					if g.RepairTrap(g.P[g.Human], t) {
						g.CmdBuild(e, t)
					} else {
						g.msg("수리할 목재가 부족합니다(목재 100).", hexc(0xff9070))
					}
				default:
					g.CmdGather(e, t)
				}
				done = true
			case t.T == EBuilding && t.Owner == g.Human:
				if e.IsVillager() {
					if !t.Built || t.HP < t.St.HP {
						g.CmdBuild(e, t)
						done = true
					} else if isFarmK(t.BK) {
						g.CmdGather(e, t)
						done = true
					} else if e.Carry > 0 && dropOKFor(g.P[e.Owner].Civ, t.BK, e.CarryK) {
						e.Ord, e.Tgt, e.Path = OReturn, t.ID, nil
						done = true
					}
				} else if e.HasRelic && g.g8IsRelicStore(t) && t.Built {

					e.Ord, e.Tgt, e.Path = ODeliverRelic, t.ID, nil
					done = true
				}

				if !done && (!e.IsVillager() || t.BK == BTower || t.BK == BCastle) && g.CmdGarrison(e, t) {
					done = true
				}
			case t.T == EUnit && g.Allied(t.Owner, g.Human):
				if (e.IsMonk() || e.IsMedic()) && t.HP < t.St.HP && t.ID != e.ID {
					e.Ord, e.Tgt = OHeal, t.ID
					done = true
				} else if g.CmdRepair(e, t) {
					done = true
				}
			}
		}
		if !done {
			moved = append(moved, e)
		}
	}
	h.cmdSound(units)

	if len(moved) > 0 {
		var land, sea []*Ent
		for _, e := range moved {
			if e.IsShip() {
				sea = append(sea, e)
			} else {
				land = append(land, e)
			}
		}
		if g.Tac != nil {
			g.tacMove(land, wx, wy, h.formation)
		} else {
			g.CmdFormationMove(land, wx, wy, h.formation)
		}
		g.CmdFormationMove(sea, wx, wy, h.formation)
		g.FX = append(g.FX, &FX{X: wx, Y: wy, Dur: 0.5, Kind: 3})
	}
}

func (h *HUD) drawWorld(dst *ebiten.Image, u *UI) {
	r := h.r
	r.OX, r.OY, r.W, r.H = 0, 0, u.W, u.H
	h.baseS = math.Max(0.7, float64(u.H)/1080*1.3)
	r.S = h.baseS * h.zoom
	r.Draw(dst, h.g, u)
	if h.g.Tac != nil {
		h.drawTacLabels(dst, u)
	} else {
		h.g.sfDrawUnpowered(dst, r)
	}
	h.drawTargetMarks(dst, u, false)
}

func (h *HUD) attackTargets() map[int]bool {
	g := h.g
	out := map[int]bool{}
	for _, e := range h.sel {
		if e.T == EUnit && e.Owner == g.Human && !e.Dead && (e.Ord == OAttack || e.Ord == OConvert) && e.Tgt != 0 {
			if t := g.E(e.Tgt); t != nil && t.T != ENature {
				out[t.ID] = true
			}
		}
	}
	if h.markID != 0 && h.clock-h.markT < 2.5 {
		if t := g.E(h.markID); t != nil && !t.Dead {
			out[t.ID] = true
		}
	}
	return out
}

func (h *HUD) drawTargetMarks(dst *ebiten.Image, u *UI, ground bool) {
	g := h.g
	r := h.r
	hp := g.P[g.Human]
	pulse := 0.6 + 0.4*math.Sin(h.clock*8)
	for id := range h.attackTargets() {
		t := g.E(id)
		if t == nil || t.Dead || t.T == EUnit && !g.VisibleTo(hp, t) {
			continue
		}
		flash := id == h.markID && h.clock-h.markT < 2.5
		a := uint8(200 * pulse)
		if flash && int(h.clock*6)%2 == 0 {
			a = 255
		}
		c := color.NRGBA{235, 40, 30, a}
		if ground {
			if t.T == EBuilding {
				r.drawFootprintR(dst, t.X, t.Y, t.fw(), t.fh(), c, false)
				r.drawFootprintR(dst, t.X-0.08, t.Y-0.08, t.fw(), t.fh(), color.NRGBA{235, 40, 30, a / 2}, false)
			} else {
				rad := 0.42
				if t.U.Cat == "cavalry" || t.U.Cat == "camel" {
					rad = 0.6
				}
				if t.U.Cat == "elephant" || t.U.Cat == "siege" {
					rad = 0.95
				}
				if t.IsShip() {
					rad = 1.2
				}
				r.drawWorldCircle(dst, t.X, t.Y, rad, c, 2)
			}
			continue
		}
		z := 1.4
		if t.T == EBuilding {
			z = 0.9 + float64(t.Size)*0.8
			if isWallK(t.BK) {
				z = 1.3
			}
		}
		sx, sy := r.ToScreen(t.CX(), t.CY(), z)
		bob := math.Sin(h.clock*5) * 3 * r.S
		s := 7 * r.S
		var path vector.Path
		path.MoveTo(float32(sx), float32(sy+bob))
		path.LineTo(float32(sx-s), float32(sy-s*1.4+bob))
		path.LineTo(float32(sx+s), float32(sy-s*1.4+bob))
		path.Close()
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(color.NRGBA{235, 40, 30, 235})
		vector.FillPath(dst, &path, nil, op)
		sop := &vector.DrawPathOptions{AntiAlias: true}
		sop.ColorScale.ScaleWithColor(color.NRGBA{40, 0, 0, 230})
		vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: float32(1.2 * r.S)}, sop)
	}
}

func (u *UI) drawGroundOverlay(dst *ebiten.Image, g *Game, r *Renderer) {
	h := &u.hud
	p := g.P[g.Human]
	h.drawTargetMarks(dst, u, true)
	if g.Tac != nil {
		h.drawTacGround(dst, r)
	}
	if h.placing >= 0 && g.Tac == nil {
		px, py := h.placeTile()
		g.sfDrawPlaceFields(dst, r, p, h.placing, px, py)
		g.g6DrawPlaceFields(dst, r, p, h.placing, px, py)
	}
	for _, e := range h.sel {
		if e.T == EBuilding && e.Rally && e.Owner == g.Human {
			sx, sy := r.ToScreen(e.RX, e.RY, 0)
			vector.StrokeLine(dst, float32(sx), float32(sy), float32(sx), float32(sy-20*r.S), float32(1.5*r.S), color.NRGBA{60, 40, 20, 255}, true)
			vector.FillRect(dst, float32(sx), float32(sy-20*r.S), float32(10*r.S), float32(7*r.S), rgba(p.Color, 255), false)
		}
		if e.T == EUnit && e.Owner == g.Human && (e.Ord == OMove || e.Ord == OAttackMove) {
			sx, sy := r.ToScreen(e.GoalX, e.GoalY, 0)
			vector.StrokeCircle(dst, float32(sx), float32(sy), float32(3*r.S), 1, color.NRGBA{200, 255, 200, 150}, true)
		}
	}
	if h.placing >= 0 && isWallK(h.placing) {
		x, y := h.placeTile()
		tiles := []Pt{{x, y}}
		if h.wallDrag {
			tiles = wallLine(h.wx0, h.wy0, x, y)
		}
		n := 0
		for _, t := range tiles {
			ok := g.CanPlace(p, h.placing, t.X, t.Y)
			c := color.NRGBA{60, 200, 60, 110}
			if !ok {
				c = color.NRGBA{220, 50, 40, 110}
			} else {
				n++
			}
			r.drawFootprint(dst, float64(t.X), float64(t.Y), 1, c, true)
		}
		c := p.BldCost(h.placing)
		sx, sy := r.ToScreen(float64(x)+0.5, float64(y)+0.5, 1.2)
		txt := fmt.Sprintf("%s × %d", bldNameFor(g.P[g.Human], h.placing), n)
		if c.W > 0 {
			txt += fmt.Sprintf("  나무 %.0f", c.W*float64(n))
		}
		if c.S > 0 {
			txt += fmt.Sprintf("  광석 %.0f", c.S*float64(n))
		}
		h.app.ui.textB(dst, txt, sx, sy, 13, colGold, alignCenter)
	} else if h.placing >= 0 && isGateK(h.placing) {
		ax, x, y := h.gatePlace()
		ok := g.CanPlaceGate(p, h.placing, x, y, ax)
		fw, fh := footprint(h.placing, ax)
		c := color.NRGBA{60, 200, 60, 90}
		if !ok {
			c = color.NRGBA{220, 50, 40, 110}
		}
		r.drawFootprintR(dst, float64(x), float64(y), fw, fh, c, true)
		zb := bucketOf(r.S)
		v := 0
		if ax == 1 {
			v = vGateY
		}
		bk := h.placing
		k := sprKey{k: 1, id: int32(bk) | int32(v)<<8, civ: int16(p.Civ.Index), col: int8(p.ColorIdx), age: int8(p.Age), zb: int8(zb)}
		s := r.sprite(k, func() *Mesh { return buildingMeshV(bk, p.Civ, p.Color, p.Age, v) }, true)
		tint := RGB{1, 1, 1}
		if !ok {
			tint = RGB{1, 0.5, 0.45}
		}
		r.drawSprite(dst, s, float64(x), float64(y), 0, zb, 0.62, tint, false)
		sx, sy := r.ToScreen(float64(x)+float64(fw)/2, float64(y)+float64(fh)/2, 2)
		h.app.ui.text(dst, "R: 방향 바꾸기 · 내 성벽 위에 놓으면 그 자리를 성문으로 바꿉니다", sx, sy, 12, colText, alignCenter)
	} else if h.placing >= 0 {
		x, y := h.placeTile()
		ok := g.CanPlace(p, h.placing, x, y)
		c := color.NRGBA{60, 200, 60, 90}
		if !ok {
			c = color.NRGBA{220, 50, 40, 110}
		}
		r.drawFootprint(dst, float64(x), float64(y), bldSize(p.Civ, h.placing), c, true)
		zb := bucketOf(r.S)
		k := sprKey{k: 1, id: int32(h.placing), civ: int16(p.Civ.Index), col: int8(p.ColorIdx), age: int8(p.Age), zb: int8(zb)}
		bk := h.placing
		s := r.sprite(k, func() *Mesh { return buildingMesh(bk, p.Civ, p.Color, p.Age) }, true)
		tint := RGB{1, 1, 1}
		if !ok {
			tint = RGB{1, 0.5, 0.45}
		}
		r.drawSprite(dst, s, float64(x), float64(y), 0, zb, 0.62, tint, false)
		if !ok {
			if why := g.sfPlaceWhy(p, h.placing, x, y); why != "" {
				sz := float64(bldSize(p.Civ, h.placing))
				sx, sy := r.ToScreen(float64(x)+sz/2, float64(y)+sz/2, 0)
				h.app.ui.textB(dst, why, sx, sy+8*r.S, 13, color.NRGBA{255, 150, 120, 255}, alignCenter)
			}
		}
	}
}

func (h *HUD) Draw(dst *ebiten.Image, u *UI) {
	g := h.g
	h.drawWorld(dst, u)

	if h.dragging {
		x0, x1 := math.Min(h.dx0, u.mx), math.Max(h.dx0, u.mx)
		y0, y1 := math.Min(h.dy0, u.my), math.Max(h.dy0, u.my)
		vector.StrokeRect(dst, float32(x0), float32(y0), float32(x1-x0), float32(y1-y0), 1.5, color.NRGBA{255, 255, 255, 220}, false)
		vector.FillRect(dst, float32(x0), float32(y0), float32(x1-x0), float32(y1-y0), color.NRGBA{255, 255, 255, 20}, false)
	}
	u.tipHas = false
	u.tooltip = u.tooltip[:0]

	modal := h.civInfo || h.cheatOn || (g.Over && !h.overSeen) || h.statsOn || h.menuOn || h.diploOn
	var held click
	var heldKeys []ebiten.Key
	if modal {
		held, heldKeys = u.clk, append([]ebiten.Key(nil), u.keys...)
		u.clk.ok = false
		u.keys = u.keys[:0]
	}
	tacIcons = g.Tac != nil
	h.drawTop(dst, u)
	h.drawBottom(dst, u)
	h.drawModInfo(dst, u)
	if g.Tac != nil {
		h.drawTacScore(dst, u)
		h.drawTacPanel(dst, u)
	}
	if modal {
		u.clk, u.keys = held, heldKeys
		u.tooltip = u.tooltip[:0]
	}
	h.drawMessages(dst, u)
	h.drawTimers(dst, u)
	if h.objOn && len(h.objectives()) > 0 {
		h.drawObjectives(dst, u)
	}
	if h.chatOn {
		r := rect{20 * u.Sc, h.bottomRect(u).Y - 44*u.Sc, 520 * u.Sc, 32 * u.Sc}
		u.inset(dst, r)
		cur := ""
		if int(h.clock*2)%2 == 0 {
			cur = "|"
		}
		u.text(dst, "채팅/치트: "+string(h.chat)+cur, r.X+8*u.Sc, r.Y+6*u.Sc, 14, colText, alignLeft)
	}
	if g.Paused && !shotFreeze {
		u.textB(dst, "일시 정지 (F3)", float64(u.W)/2, float64(u.H)*0.35, 30, colGold, alignCenter)
	}
	if h.cmdMode == 6 {
		u.text(dst, "지면 사격: 포격할 지점을 클릭하세요", u.mx+16*u.Sc, u.my+12*u.Sc, 13, colText, alignLeft)
	}
	if h.cmdMode == 1 {
		u.text(dst, "공격 이동: 목표 지점을 클릭하세요", u.mx+16*u.Sc, u.my+12*u.Sc, 13, colText, alignLeft)
	}
	if h.cmdMode == 5 {
		h.abDrawAim(dst, u)
	}
	if h.cmdMode == 4 {
		for _, s := range sfSupers(g.P[g.Human]) {
			if s.Key == h.supKey {
				wx, wy := h.r.ToWorld(u.mx, u.my)
				col := s.Col
				if col == (RGB{}) {
					col = hexc(0xffc060)
				}
				h.r.drawRingAt(dst, wx, wy, math.Max(0.6, s.Radius), col, 0.8)
				u.text(dst, zraV17SuperPrompt(h, s), u.mx+16*u.Sc, u.my+12*u.Sc, 13, colText, alignLeft)
			}
		}
	}
	if h.civInfo {
		h.drawCivInfo(dst, u)
	}
	if h.cheatOn {
		h.drawCheats(dst, u)
	}
	if g.Over && !h.overSeen {
		h.drawGameOver(dst, u)
	} else if h.statsOn {
		h.drawStats(dst, u)
	} else if h.diploOn {
		h.drawDiplo(dst, u)
	} else if h.menuOn && h.sndOn {
		h.drawSoundPanel(dst, u)
	} else if h.menuOn && h.guideOn {
		h.drawGuidePanel(dst, u)
	} else if h.menuOn {
		h.drawMenu(dst, u)
	}
	h.drawTooltip(dst, u)
}

func (h *HUD) drawTop(dst *ebiten.Image, u *UI) {
	g := h.g
	p := g.P[g.Human]
	tr := h.topRect(u)
	u.panel(dst, tr)
	x := 12 * u.Sc
	ic := 22 * u.Sc
	var leftEnd float64
	if g.Tac != nil {
		leftEnd = h.drawTacTop(dst, u, tr)
	} else {
		order := []int{1, 0, 2, 3}
		for _, k := range order {
			u.resIcon(dst, k, x, tr.Y+6*u.Sc, ic)
			u.textB(dst, itoa(int(p.Res[k])), x+ic+6*u.Sc, tr.Y+7*u.Sc, 15, colText, alignLeft)
			x += 108 * u.Sc
		}
		u.resIcon(dst, 4, x, tr.Y+6*u.Sc, ic)
		pc := colText
		if p.Pop >= p.PopCap && p.PopCap < p.PopMax {
			pc = colRed
		}
		u.textB(dst, fmt.Sprintf("%d/%d", p.Pop, p.PopCap), x+ic+6*u.Sc, tr.Y+7*u.Sc, 15, pc, alignLeft)
		x += 120 * u.Sc
		nv := g.count(g.Human, func(e *Ent) bool { return e.IsVillager() })
		vt := fmt.Sprintf("일꾼 %d", nv)
		u.text(dst, vt, x, tr.Y+8*u.Sc, 14, colTextDim, alignLeft)
		vw, _ := u.measure(vt, 14, false)
		leftEnd = x + vw
	}

	bw := 92 * u.Sc
	bx := float64(u.W) - bw - 8*u.Sc
	if u.button(dst, rect{bx, tr.Y + 4*u.Sc, bw, tr.H - 8*u.Sc}, "메뉴 (F10)", true) {
		h.menuOn = true
	}
	bx -= bw + 6*u.Sc
	if u.button(dst, rect{bx, tr.Y + 4*u.Sc, bw, tr.H - 8*u.Sc}, "진영 (F1)", true) {
		h.civInfo = !h.civInfo
	}
	bx -= bw + 6*u.Sc
	if u.button(dst, rect{bx, tr.Y + 4*u.Sc, bw, tr.H - 8*u.Sc}, "통계 (F2)", true) {
		h.statsOn = !h.statsOn
	}
	bx -= bw + 6*u.Sc
	if u.button(dst, rect{bx, tr.Y + 4*u.Sc, bw, tr.H - 8*u.Sc}, "외교 (F6)", true) {
		h.diploOn = !h.diploOn
	}
	if g.S.Sandbox {

		bx -= bw*1.5 + 6*u.Sc
		if u.button(dst, rect{bx, tr.Y + 4*u.Sc, bw * 1.5, tr.H - 8*u.Sc}, "진영 전환 (Tab)", true) {
			h.switchFaction(1)
		}
	}
	if len(h.objectives()) > 0 {
		bx -= bw + 6*u.Sc
		if u.button(dst, rect{bx, tr.Y + 4*u.Sc, bw, tr.H - 8*u.Sc}, "목표 (F4)", true) {
			h.objOn = !h.objOn
		}
	}
	bx -= bw + 6*u.Sc
	label := "속도 ×" + fmt.Sprintf("%.1f", h.app.speed)
	if u.button(dst, rect{bx, tr.Y + 4*u.Sc, bw, tr.H - 8*u.Sc}, label, true) {
		sp := []float64{1, 1.5, 1.7, 2, 3}
		for i, s := range sp {
			if math.Abs(s-h.app.speed) < 0.01 {
				h.app.speed = sp[(i+1)%len(sp)]
				break
			}
		}
	}

	t := int(g.Time)
	age := p.AgeName(p.Age)
	if p.Busy[ageTechs[clampi(p.Age, 0, 2)]] && p.Age < 3 {
		age += " → " + p.AgeName(p.Age+1)
	}
	if g.Tac != nil {
		age = fmt.Sprintf("기술 %d단계", p.Age)
	}
	clock := fmt.Sprintf("%02d:%02d:%02d", t/3600, t/60%60, t%60)
	aw, _ := u.measure(age, 16, true)
	cw, _ := u.measure(clock, 14, false)
	gap := 18 * u.Sc
	left, right := leftEnd+gap, bx-gap
	total := aw + gap + cw
	cx := math.Max(left, math.Min(float64(u.W)/2-aw/2, right-total))
	if right-left < total {

		cx = left
	}
	u.textB(dst, age, cx, tr.Y+6*u.Sc, 16, colGold, alignLeft)
	u.text(dst, clock, cx+aw+gap, tr.Y+8*u.Sc, 14, colTextDim, alignLeft)
}

func (h *HUD) drawMessages(dst *ebiten.Image, u *UI) {
	g := h.g
	y := h.bottomRect(u).Y - 54*u.Sc
	n := 0
	for i := len(g.Msgs) - 1; i >= 0 && n < 7; i-- {
		m := g.Msgs[i]
		age := g.Time - m.T
		if age > 14 && !h.chatOn {
			continue
		}
		a := 1.0
		if age > 11 && !h.chatOn {
			a = (14 - age) / 3
		}
		u.text(dst, m.Text, 20*u.Sc, y, 15, rgba(m.Col, uint8(255*clamp01(a))), alignLeft)
		y -= 22 * u.Sc
		n++
	}
}

func (h *HUD) drawTimers(dst *ebiten.Image, u *UI) {
	y := 44 * u.Sc
	if h.objOn && len(h.objectives()) > 0 {
		y = h.objRect(u).Y + h.objRect(u).H + 10*u.Sc
	}
	for _, s := range h.g.ModeTimers() {
		u.textB(dst, s, float64(u.W)-16*u.Sc, y, 14, colGold, alignRight)
		y += 22 * u.Sc
	}

	for _, p := range h.g.P {
		st := ""
		if p.Defeated {
			st = " (패배)"
		}
		u.text(dst, fmt.Sprintf("%s · %s%s", p.Name, tr(p.Civ.Name), tr(st)), float64(u.W)-16*u.Sc, y, 13, rgba(p.Color.Mix(RGB{1, 1, 1}, 0.25), 255), alignRight)
		y += 19 * u.Sc
	}
}

func (h *HUD) drawObjectives(dst *ebiten.Image, u *UI) {
	r := h.objRect(u)
	u.panel(dst, r)
	m := h.g.S.Campaign
	u.textB(dst, m.Campaign+" — "+m.Title, r.X+14*u.Sc, r.Y+10*u.Sc, 15, colGold, alignLeft)
	y := r.Y + 38*u.Sc
	for _, o := range h.objectives() {
		mark, c := "□", colText
		if o.Optional {
			mark, c = "◇", colTextDim
		}
		if o.Done {
			mark, c = "■", colGreen
		}
		t := o.Text
		if o.Optional {
			t = "(선택) " + t
		}
		u.text(dst, mark+" "+u.clip(t, r.W-40*u.Sc, 13, false), r.X+14*u.Sc, y, 13, c, alignLeft)
		y += 24 * u.Sc
	}
}

func (h *HUD) drawBottom(dst *ebiten.Image, u *UI) {
	g := h.g
	br := h.bottomRect(u)
	u.panel(dst, br)

	gr := h.gridRect(u)
	u.inset(dst, rect{gr.X - 4*u.Sc, gr.Y - 4*u.Sc, gr.W + 8*u.Sc, gr.H + 8*u.Sc})
	cmds := h.commands(u)
	cell := 56 * u.Sc

	maxPos := 14
	for _, c := range cmds {
		maxPos = max(maxPos, c.Pos)
	}
	rows := (maxPos + 5) / 5
	if rows > 3 {
		cell = (3*(56+1)*u.Sc - float64(rows)*1*u.Sc) / float64(rows)
	}
	for i := 0; i < rows*5; i++ {
		x := gr.X + float64(i%5)*(cell+1*u.Sc)
		y := gr.Y + float64(i/5)*(cell+1*u.Sc)
		vector.FillRect(dst, float32(x), float32(y), float32(cell), float32(cell), color.NRGBA{14, 11, 8, 255}, false)
	}
	for _, c := range cmds {
		if c.Pos < 0 {
			continue
		}
		x := gr.X + float64(c.Pos%5)*(cell+1*u.Sc)
		y := gr.Y + float64(c.Pos/5)*(cell+1*u.Sc)
		r := rect{x, y, cell, cell}
		hk := ""
		if c.Pos < len(gridKeys) {
			hk = string(gridKeys[c.Pos])
		}
		pressed := u.iconButton(dst, r, c.Icon, c.Label, hk, c.OK, c.Badge)
		if strings.HasPrefix(c.Name, "다음 쪽") {

			vector.StrokeRect(dst, float32(r.X+3*u.Sc), float32(r.Y+3*u.Sc), float32(r.W-6*u.Sc), float32(r.H-6*u.Sc), float32(2*u.Sc), colGold, false)
		}
		if !pressed && c.OK && c.Pos < len(gridKeyCodes) && u.keyPressed(gridKeyCodes[c.Pos]) {
			pressed = true
		}
		if pressed && c.Do != nil {
			c.Do()
		}
		if u.hover(r) {
			if hk != "" {
				u.tooltip = append(u.tooltip[:0], c.Name+" ("+hk+")")
			} else {
				u.tooltip = append(u.tooltip[:0], c.Name)
			}
			if c.Desc != "" {
				u.tooltip = append(u.tooltip, c.Desc)
			}
			if c.Why != "" {
				u.tooltip = append(u.tooltip, "※ "+c.Why)
			}
			u.tipCost, u.tipHas = c.Cost, true
		}
	}

	ir := h.infoRect(u)
	u.inset(dst, ir)
	h.drawInfo(dst, u, ir)

	mm := h.miniRect(u)
	u.inset(dst, rect{mm.X - 6*u.Sc, mm.Y - 6*u.Sc, mm.W + 12*u.Sc, mm.H + 12*u.Sc})
	h.r.DrawMinimap(dst, g, mm.X, mm.Y, mm.W, mm.H)
	if g.Tac != nil {
		h.drawTacMinimap(dst, u, mm)
	}

	if g.Tac == nil {
		idle := g.count(g.Human, func(e *Ent) bool { return e.T == EUnit && (e.IsVillager() || e.Fisher()) && e.Ord == OIdle })
		ib := rect{mm.X - 44*u.Sc, br.Y + br.H - 58*u.Sc, 38 * u.Sc, 38 * u.Sc}
		icon := u.unitIcon(workerID(g.P[g.Human].Civ), g.P[g.Human].Civ, g.P[g.Human].ColorIdx, 64)
		if u.iconButton(dst, ib, icon, "", "", true, itoa(idle)) {
			h.cycleIdle(true)
		}
		if u.hover(ib) {
			u.tooltip = append(u.tooltip[:0], "노는 일꾼 선택 (.)")
		}
	}

	u.keys = u.keys[:0]
}

func (h *HUD) drawTooltip(dst *ebiten.Image, u *UI) {
	if len(u.tooltip) == 0 {
		return
	}
	w := 380 * u.Sc
	var lines []string
	for i, t := range u.tooltip {
		if i == 0 {
			lines = append(lines, t)
			continue
		}
		lines = append(lines, u.wrap(t, w-24*u.Sc, 13)...)
	}
	hgt := float64(len(lines))*20*u.Sc + 22*u.Sc
	if u.tipHas && !u.tipCost.IsZero() {
		hgt += 24 * u.Sc
	}
	x := math.Min(u.mx+16*u.Sc, float64(u.W)-w-8)
	y := u.my - hgt - 12*u.Sc
	if y < 40*u.Sc {
		y = u.my + 24*u.Sc
	}
	r := rect{x, y, w, hgt}
	u.panel(dst, r)
	ty := y + 10*u.Sc
	for i, l := range lines {
		if i == 0 {
			u.textB(dst, l, x+12*u.Sc, ty, 14, colGold, alignLeft)
		} else {
			c := colText
			if strings.HasPrefix(l, "※") {
				c = colRed
			}
			u.text(dst, l, x+12*u.Sc, ty, 13, c, alignLeft)
		}
		ty += 20 * u.Sc
		if i == 0 && u.tipHas && !u.tipCost.IsZero() {
			u.costLine(dst, u.tipCost, x+12*u.Sc, ty+2*u.Sc, h.g.P[h.g.Human])
			ty += 24 * u.Sc
		}
	}
}

func (h *HUD) commands(u *UI) []Cmd {
	g := h.g
	p := g.P[g.Human]
	sel := h.ownSel()
	if len(sel) == 0 {
		return nil
	}
	e := sel[0]
	if k := [2]int{e.ID, h.page}; k != h.cmdPageOf {
		h.cmdPageOf, h.cmdPage = k, 0
	}
	icon := 96.0
	var out []Cmd
	add := func(c Cmd) {
		if c.Pos < 0 {
			used := map[int]bool{}
			for _, o := range out {
				used[o.Pos] = true
			}
			for i := 0; i < 15; i++ {
				if !used[i] && i != 14 {
					c.Pos = i
					break
				}
			}
		}
		out = append(out, c)
	}
	del := Cmd{Name: "삭제", Label: "삭제", OK: true, Pos: 14, Desc: "선택한 것을 없앱니다. (Del)", Do: func() {
		for _, s := range h.ownSel() {
			g.kill(s, -1)
		}
	}}
	switch e.T {
	case EUnit:
		hasVil := false
		for _, s := range sel {
			if s.IsVillager() {
				hasVil = true
			}
		}
		if hasVil {
			switch h.page {
			case 0:
				add(Cmd{Name: "경제 건물 짓기", Icon: u.bldIcon(BHouse, p.Civ, p.ColorIdx, p.Age, icon), OK: true, Pos: 0, Do: func() { h.page = 1 }})
				add(Cmd{Name: "군사 건물 짓기", Icon: u.bldIcon(BBarracks, p.Civ, p.ColorIdx, p.Age, icon), OK: true, Pos: 1, Do: func() { h.page = 2 }})
			case 1, 2:
				menu := ecoBuildMenu
				if h.page == 2 {
					menu = milBuildMenu
				}
				if p.Civ.SF != nil {
					menu = ternBK(h.page == 2, sfMilMenu, sfEcoMenu)
				}
				for i, k := range menu {
					if k == BFarm {
						k = farmKindOf(p)
					}
					k := k
					ok, why := g.CanBuildKind(p, k)
					if !ok && why == "이 문명은 지을 수 없음" {
						continue
					}
					c := p.BldCost(k)
					if ok && !p.CanAfford(c) {
						why = "자원 부족"
					}
					desc := p.bdata(k).Desc
					if k == BWonder {
						desc = fmt.Sprintf("기념물: %s. %s", p.Civ.Wonder.Name, desc)
					}
					add(Cmd{Name: bldNameFor(p, k), Icon: u.bldIcon(k, p.Civ, p.ColorIdx, p.Age, icon), Cost: c, OK: ok, Why: why, Desc: desc, Pos: i, Do: func() { h.placing = k }})
				}
				return h.pageCmds(r24bBuildMenuFit(out), Cmd{Name: "뒤로", Label: "뒤로", OK: true, Pos: 14, Do: func() { h.page = 0 }})
			}
		}
		if e.Fisher() {
			k := BFishTrap
			ok, why := g.CanBuildKind(p, k)
			c := p.BldCost(k)
			if ok && !p.CanAfford(c) {
				why = "자원 부족"
			}
			add(Cmd{Name: bldNameFor(p, k), Icon: u.bldIcon(k, p.Civ, p.ColorIdx, p.Age, icon), Cost: c, OK: ok, Why: why, Pos: 0,
				Desc: fmt.Sprintf("물 위에 어획 장치를 짓습니다. 식량 %.0f을 낸 뒤 고갈되며, %s 100으로 수리하면 다시 씁니다. (%s 필요)", trapFood, resNames[1], bldNameFor(p, BDock)),
				Do:   func() { h.placing = k }})
		}
		if e.St.Atk > 0 || len(e.St.Attacks) > 0 {
			add(Cmd{Name: "공격 이동", Label: "공격 이동", OK: true, Pos: 5, Desc: "가는 길에 만나는 적을 공격합니다.", Do: func() { h.cmdMode = 1 }})
		}
		if v21GroundArtillery(e) {
			add(Cmd{Name: "지면 사격", Label: "지면 사격", OK: true, Pos: -1, Top: true, Desc: "선택한 지점에 계속 포격합니다. 착탄 범위 안의 나무계 섬유 자원은 한 번 맞으면 파괴됩니다. 그루터기는 통행과 건설을 막지 않습니다.", Do: func() { h.cmdMode = 6 }})
		}
		add(Cmd{Name: "정지", Label: "정지", OK: true, Pos: 6, Do: func() {
			for _, s := range h.ownSel() {
				if s.T == EUnit {
					s.Ord, s.Path, s.Tgt = OIdle, nil, 0
				}
			}
		}})

		if e.IsMilitary() && (e.St.Atk > 0 || len(e.St.Attacks) > 0) && !isTreb(e) {
			stand := e.Stand
			name, desc := "제자리 지키기", "적을 쫓아가지 않고 지금 자리를 지킵니다. 사거리 안에 들어온 적만 공격합니다(직접 공격 명령을 내린 대상은 따라갑니다)."
			if stand {
				name, desc = "추격 허용", "제자리 지키기를 풀고, 보이는 적을 쫓아가 공격합니다."
			}
			add(Cmd{Name: name, Label: ternS(stand, "▶제자리", "제자리 지키기"), OK: true, Pos: 7, Desc: desc, Do: func() {
				for _, s := range h.ownSel() {
					if s.T == EUnit && s.IsMilitary() {
						s.Stand = !stand
						if s.Stand && s.AutoTgt && s.Ord == OAttack {
							s.Ord, s.Tgt, s.Path, s.AutoTgt = OIdle, 0, nil, false
						}
					}
				}
				g.msg(ternS(!stand, "제자리 지키기", "추격 허용"), hexc(0xd0d0d0))
			}})
		}

		if nm := len(h.ownSel()); nm > 1 && e.IsMilitary() {
			for i, fname := range formationNames {
				i := i
				label := fname
				if i == h.formation {
					label = "▶" + fname
				}
				add(Cmd{Name: "대형: " + fname, Label: label, OK: true, Pos: 10 + i, Desc: formationDesc[i], Do: func() {
					h.formation = i
					g.msg("대형: "+formationNames[i], hexc(0xd0d0d0))
				}})
			}
		}
		if isTreb(e) {
			name, desc := "설치", "그 자리에 고정 설치합니다. 설치해야 공격할 수 있고, 설치하면 움직이지 못합니다. (약 4초)"
			if !e.Packed {
				name, desc = "해체", "이동할 수 있게 해체합니다. 해체한 동안에는 공격하지 못합니다. (약 4초)"
			}
			if e.PackDir != 0 {
				name = map[int8]string{1: "설치 중", -1: "해체 중"}[e.PackDir]
			}
			add(Cmd{Name: name, Label: name, OK: e.PackDir == 0, Pos: 7, Desc: desc, Do: func() {
				for _, s := range h.ownSel() {
					if isTreb(s) && s.PackDir == 0 {
						s.Ord, s.Path, s.Tgt = OIdle, nil, 0
						if s.Packed {
							s.PackDir = 1
						} else {
							s.PackDir = -1
						}
						s.PackT = 0
					}
				}
			}})
		}
		if _, ok := rathaPair[e.U.ID]; ok {
			name, desc := "원거리 모드", "활을 쏘는 원거리 모드로 바꿉니다(바꾸는 동안 1.5초 쉼)."
			if e.U.Int == "h_pala_royal_guard_chariot_2" || e.U.Int == "Eh_pala_royal_guard_chariot_2" {
				name, desc = "근접 모드", "창으로 싸우는 근접 모드로 바꿉니다(바꾸는 동안 1.5초 쉼)."
			}
			add(Cmd{Name: name, Label: name, OK: true, Pos: 8, Desc: desc, Do: func() {
				to := e.U.Int == "h_pala_royal_guard_chariot" || e.U.Int == "Eh_pala_royal_guard_chariot"
				for _, s := range h.ownSel() {
					if _, ok := rathaPair[s.U.ID]; ok && (s.U.Int == "h_pala_royal_guard_chariot" || s.U.Int == "Eh_pala_royal_guard_chariot") == to {
						g.switchRatha(s)
					}
				}
			}})
		}
		if g.Tac != nil {
			h.tacUnitCmds(add)
		} else if !e.IsShip() && !e.IsHerd() {
			add(Cmd{Name: "주둔", Label: "주둔", OK: true, Pos: 9, Desc: "건물·수송선·공성추(보병만)를 눌러 안으로 들여보냅니다. (Alt+오른쪽 클릭도 가능)", Do: func() { h.cmdMode = 2 }})
		}
		if len(e.Inside) > 0 && isRam(e) {
			add(Cmd{Name: "내리기", Label: "내리기", OK: true, Pos: 8, Desc: fmt.Sprintf("태운 보병 %d기를 그 자리에 내립니다.", len(e.Inside)), Do: func() {
				for _, s := range h.ownSel() {
					if isRam(s) {
						g.eject(s, 0)
					}
				}
			}})
		} else if len(e.Inside) > 0 && !v19BDACEpic(e) {
			add(Cmd{Name: "내리기", Label: "내리기", OK: true, Pos: 8, Desc: fmt.Sprintf("태운 유닛 %d기를 내릴 곳을 누르세요.", len(e.Inside)), Do: func() { h.cmdMode = 3 }})
		}
		if e.HasRelic {
			add(Cmd{Name: "유물 내려놓기", Label: "유물 놓기", OK: true, Pos: 8, Do: func() {
				for _, s := range h.ownSel() {
					if s.HasRelic {
						s.HasRelic = false
						g.AddNature(NRelic, int(s.X), int(s.Y), 0)
					}
				}
			}})
		}
		h.abCmds(add)
		out = h.pageCmds(out, del)
	case EBuilding:
		b := e
		if !b.Built {
			add(del)
			return out
		}
		if b.BK == BFishTrap && b.Owner == g.Human {
			add(Cmd{Name: "수리", Label: "수리", Cost: p.BldCost(BFishTrap), OK: b.FoodLeft <= 0 && p.CanAfford(p.BldCost(BFishTrap)), Pos: 0,
				Why:  ternS(b.FoodLeft > 0, "아직 고갈되지 않음", "자원 부족"),
				Desc: "고갈된 어획 장치를 목재로 다시 짓기 시작합니다. 가까운 어선이 마저 짓고 고기를 잡습니다.", Do: func() {
					if g.RepairTrap(p, b) {
						if f := g.idleFisherNear(b); f != nil {
							g.CmdBuild(f, b)
						}
					}
				}})
			label := "자동 수리 꺼짐"
			if b.AutoRe {
				label = "자동 수리 켜짐"
			}
			add(Cmd{Name: label, Label: label, OK: true, Pos: 1, Desc: "켜 두면 고갈될 때 목재가 있으면 바로 수리합니다. (부두의 '자동 재건설'이 켜져 있으면 모든 장치가 저절로 수리됩니다)", Do: func() {
				for _, s := range h.ownSel() {
					if s.BK == BFishTrap {
						s.AutoRe = !b.AutoRe
					}
				}
			}})
			add(del)
			return out
		}
		if g.Tac != nil {
			h.tacBldCmds(u, b, add)
			if b.TacRole == tacRoleHQ || b.TacRole == tacRoleHQTower {
				return h.placeCmds(out) // 본부와 본부 방어 시설은 없앨 수 없다
			}
			return h.pageCmds(out, del)
		}
		h.v21BuildingCommands(b, add)

		pos := 0
		for _, l := range LinesFor(p.Civ) {
			if !lineAtB(p.Civ, l, b.BK) {
				continue
			}
			t := p.Tier[l.Key]
			if t >= len(l.Ages) {
				continue
			}
			uid := p.LineUnit(l)
			un := GD.Units[uid]
			if p.Age < l.Ages[t] {

				if p.Civ.SF != nil {
					add(Cmd{Name: un.Name, Icon: u.unitIcon(uid, p.Civ, p.ColorIdx, icon), Cost: p.UnitCost(un), Why: p.AgeName(l.Ages[t]) + " 필요", Desc: un.Desc, Pos: pos})
					pos++
				}
				continue
			}
			hero := l.Hero
			ok, why := true, ""
			c := p.UnitCost(un)
			if !p.CanAfford(c) {
				why = "자원 부족"
			}
			if p.Pop >= p.PopCap && !hero && sfPopGive(un) == 0 {
				why = sfPopWhy(p)
			}
			if ok2, w := g.unitNeed(p, uid); !ok2 {
				ok, why = false, w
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
			uidc := uid
			add(Cmd{Name: un.Name, Icon: u.unitIcon(uid, p.Civ, p.ColorIdx, icon), Cost: c, OK: ok, Why: why, Badge: badge, Desc: un.Desc, Pos: pos, Do: func() {
				cnt := 1
				if ebiten.IsKeyPressed(ebiten.KeyShift) {
					cnt = 5
				}
				for i := 0; i < cnt; i++ {
					if !g.CmdTrain(p, b, uidc, hero) {
						if i == 0 {
							g.msg("자원이 부족합니다.", hexc(0xff9070))
						}
						break
					}
				}
			}})
			pos++
		}

		if sup := sfSupers(p); len(sup) > 0 && b.Owner == g.Human {
			for i := range sup {
				s := &sup[i]
				mon := b.BK == BWonder && supOnMonument(p, s)
				if s.Bld != b.BK && !mon {
					continue
				}
				ok, why, left := g.SuperState(p, s)
				if why == "충전 중" {
					why = fmt.Sprintf("충전 중 (%d초)", int(left+0.99))
				}
				desc := s.Desc
				if supOnMonument(p, s) {
					desc = fmt.Sprintf("%s (마지막 기술 레벨 초병기: 완성한 기념물에서도 씁니다. 원래 건물: %s)", desc, bldNameFor(p, s.Bld))
				}
				key := s.Key
				add(Cmd{Name: s.Name, Label: s.Name, Cost: s.Cost, OK: ok, Why: why, Desc: desc, Pos: pos, Do: func() { zraV17BeginSuper(h); h.cmdMode, h.supKey = 4, key }})
				pos++
			}
		}

		if isGateK(b.BK) {
			if b.Locked {
				add(Cmd{Name: "성문 열기", Label: "열기", OK: true, Pos: 0, Desc: "아군이 다시 지나갈 수 있게 합니다.", Do: func() {
					for _, s := range h.ownSel() {
						g.ToggleGateLock(s, false)
					}
				}})
			} else {
				add(Cmd{Name: "성문 잠그기", Label: "잠그기", OK: true, Pos: 0, Desc: "아무도 지나가지 못하게 잠급니다.", Do: func() {
					for _, s := range h.ownSel() {
						g.ToggleGateLock(s, true)
					}
				}})
			}
		}

		if len(b.Inside) > 0 {
			add(Cmd{Name: "모두 내보내기", Label: "내보내기", OK: true, Pos: 13, Desc: fmt.Sprintf("주둔한 유닛 %d기를 밖으로 내보냅니다.", len(b.Inside)), Do: func() { g.eject(b, 0) }})
		}
		if b.BK == BTownCenter {
			inside := 0
			for _, x := range g.Kuli {
				if !x.Dead && x.Owner == g.Human && x.IsVillager() && x.In != 0 {
					inside++
				}
			}
			if inside > 0 {
				add(Cmd{Name: "다시 일하러", Label: "다시 일하러", OK: true, Pos: 12, Desc: "대피한 일꾼을 모두 내보내 하던 일로 돌려보냅니다.", Do: func() { g.allClear(g.Human) }})
			} else {
				add(Cmd{Name: "경보", Label: "경보", OK: true, Pos: 12, Desc: "주변 일꾼을 가까운 사령부·요새·초소로 대피시킵니다. 주둔한 일꾼 수만큼 사격이 늘어납니다.", Do: func() {
					n := g.townBell(b)
					g.msg(fmt.Sprintf("경보: 일꾼 %d명 대피", n), hexc(0xf0d070))
				}})
			}
		}

		for _, o := range g.TechOptions(p, b) {
			o := o
			name := o.Name
			var ic *ebiten.Image
			label := ""
			if o.ID < 0 {
				ic = u.unitIcon(-o.ID, p.Civ, p.ColorIdx, icon)
			} else {
				ic = u.techIcon(o.ID, b.BK, icon)
			}
			why := o.Why
			if o.OK && !p.CanAfford(o.Cost) {
				why = "자원 부족"
			}
			top := (o.ID >= 101 && o.ID <= 103) || sfAgeReqOf(p, o.ID) > p.Age
			add(Cmd{Name: name, Icon: ic, Label: label, Cost: o.Cost, OK: o.OK, Why: why, Desc: o.Desc, Pos: -1, Top: top, Do: func() {
				if !g.CmdResearch(p, b, o) {
					g.msg("자원이 부족합니다.", hexc(0xff9070))
				}
			}})
		}
		if b.BK == BMill || b.BK == BDock {

			mill := b.BK == BMill
			on := ternB(mill, !p.NoFarmRe, !p.NoTrapRe)
			what := ternS(mill, "경작지", "어살")
			cost := ternS(mill, "목재 60", "목재 100")
			label := ternS(on, "▶자동 재건설", "자동 재건설 꺼짐")
			add(Cmd{Name: what + " 자동 재건설: " + ternS(on, "켜짐", "꺼짐"), Label: label, OK: true, Pos: 13,
				Desc: fmt.Sprintf("켜 두면 %s이(가) 고갈될 때 %s를 들여 저절로 다시 짓습니다. 누를 때마다 켜고 끕니다.", what, cost), Do: func() {
					if mill {
						p.NoFarmRe = !p.NoFarmRe
					} else {
						p.NoTrapRe = !p.NoTrapRe
					}
					g.msg(what+" 자동 재건설 "+ternS(on, "꺼짐", "켜짐"), hexc(0xd0d0d0))
				}})
		}
		if b.BK == BMarket {
			for i, r := range []int{0, 1, 3} {
				r := r
				if p.Price[r] == 0 {
					p.Price[r] = 100
				}
				add(Cmd{Name: resNames[r] + " 100 사기", Label: resNames[r] + " 사기", Cost: Cost{G: math.Round(p.Price[r] * 1.3)}, OK: true, Pos: 10 + i,
					Do: func() { p.MarketBuy(r) }})
				add(Cmd{Name: resNames[r] + " 100 팔기", Label: resNames[r] + " 팔기", Desc: fmt.Sprintf("에테르 %d을 받습니다.", int(p.Price[r]*0.7)), OK: p.Res[r] >= 100, Pos: 5 + i + 0,
					Do: func() { p.MarketSell(r) }})
			}
		}
		out = h.pageCmds(out, del)
	}
	return out
}

func (h *HUD) pageCmds(out []Cmd, del Cmd) []Cmd {
	all := h.placeCmds(out)
	maxPos := -1
	for _, c := range all {
		maxPos = max(maxPos, c.Pos)
	}
	if maxPos <= 13 {
		return append(all, del)
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].Top != all[j].Top {
			return all[i].Top
		}
		return all[i].Pos < all[j].Pos
	})
	const per = 13
	pages := (len(all) + per - 1) / per
	if h.cmdPage >= pages || h.cmdPage < 0 {
		h.cmdPage = 0
	}
	page := append([]Cmd(nil), all[h.cmdPage*per:min(len(all), (h.cmdPage+1)*per)]...)
	for i := range page {
		page[i].Pos = i
	}

	var rest []string
	for i, c := range all {
		if i/per != h.cmdPage {
			rest = append(rest, c.Name)
		}
	}
	next := Cmd{Name: fmt.Sprintf("다음 쪽 (%d/%d)", h.cmdPage+1, pages), Label: "다음 쪽 ▶", OK: true, Pos: 13, Badge: fmt.Sprintf("%d/%d", h.cmdPage+1, pages),
		Desc: "버튼이 많아 여러 쪽으로 나눴습니다. 누르면 다음 쪽으로 넘어갑니다." + "\n" + fmt.Sprintf("다른 쪽 버튼 %d개: %s", len(rest), strings.Join(rest, ", ")),
		Do:   func() { h.cmdPage = (h.cmdPage + 1) % pages }}
	return append(append(page, next), del)
}

func (h *HUD) placeCmds(out []Cmd) []Cmd {
	used := map[int]bool{14: true}
	var fixed, loose []Cmd
	for _, c := range out {
		if c.Pos >= 0 && c.Pos != 14 && !used[c.Pos] {
			used[c.Pos] = true
			fixed = append(fixed, c)
		} else {
			loose = append(loose, c)
		}
	}
	next := 0
	for _, c := range loose {
		for used[next] {
			next++
		}
		c.Pos, used[next] = next, true
		fixed = append(fixed, c)
	}
	return fixed
}

func (h *HUD) drawInfo(dst *ebiten.Image, u *UI, ir rect) {
	g := h.g
	if len(h.sel) == 0 {
		u.text(dst, g.P[g.Human].Civ.Name+" — "+modeName(g.S.Mode), ir.X+14*u.Sc, ir.Y+12*u.Sc, 14, colTextDim, alignLeft)
		if g.Tac != nil {
			u.text(dst, "왼쪽 클릭: 선택 · 오른쪽 클릭: 명령 · H: 본부 · T: 퇴각 · G: 보충", ir.X+14*u.Sc, ir.Y+40*u.Sc, 12, colTextDim, alignLeft)
		} else {
			u.text(dst, "왼쪽 클릭: 선택 · 오른쪽 클릭: 명령 · H: 사령부 · .: 노는 일꾼", ir.X+14*u.Sc, ir.Y+40*u.Sc, 12, colTextDim, alignLeft)
		}
		u.text(dst, "Enter: 채팅/치트 · F1: 진영 정보 · F3: 일시 정지 · F5: 저장 · F7: 치트키 · F10: 메뉴", ir.X+14*u.Sc, ir.Y+62*u.Sc, 12, colTextDim, alignLeft)
		return
	}
	if len(h.sel) > 1 {
		cell := 40 * u.Sc
		cols := int((ir.W - 16*u.Sc) / (cell + 2*u.Sc))
		tacOff := 0.0
		if g.Tac != nil {
			tacOff = h.drawTacInfo(dst, u, ir)
		}
		for i, e := range h.sel {
			if i >= cols*4 {
				break
			}
			x := ir.X + 8*u.Sc + float64(i%cols)*(cell+2*u.Sc)
			y := ir.Y + 8*u.Sc + tacOff + float64(i/cols)*(cell+6*u.Sc)
			var ic *ebiten.Image
			if e.T == EUnit {
				ic = u.unitIcon(e.U.ID, g.P[e.Owner].Civ, g.P[e.Owner].ColorIdx, 64)
			} else if e.T == EBuilding {
				ic = u.bldIcon(e.BK, g.P[e.Owner].Civ, g.P[e.Owner].ColorIdx, g.P[e.Owner].Age, 64)
			}
			r := rect{x, y, cell, cell}
			if u.iconButton(dst, r, ic, "", "", true, "") {
				h.selectOnly(e)
				return
			}
			if e.St != nil {
				vector.FillRect(dst, float32(x), float32(y+cell+1), float32(cell), float32(3*u.Sc), color.NRGBA{0, 0, 0, 200}, false)
				vector.FillRect(dst, float32(x), float32(y+cell+1), float32(cell*clamp01(e.HP/e.St.HP)), float32(3*u.Sc), colGreen, false)
			}
		}
		return
	}
	e := h.sel[0]
	pic := 84 * u.Sc
	var ic *ebiten.Image
	owner := ""
	switch e.T {
	case EUnit:
		ic = u.unitIcon(e.U.ID, g.P[e.Owner].Civ, g.P[e.Owner].ColorIdx, 128)
	case EBuilding:
		ic = u.bldIcon(e.BK, g.P[e.Owner].Civ, g.P[e.Owner].ColorIdx, g.P[e.Owner].Age, 128)
	case ENature:
		ic = u.natIcon(e.NK, 128)
	}
	if e.Owner >= 0 {
		owner = g.P[e.Owner].Name + " (" + g.P[e.Owner].Civ.Name + ")"
	}

	picR := rect{ir.X + 10*u.Sc, ir.Y + 10*u.Sc, pic, pic}
	lastPortrait = picR
	if u.iconButton(dst, picR, ic, "", "", true, "") {
		h.r.CenterOn(e.CX(), e.CY())
	} else if u.hover(picR) {
		u.tooltip = append(u.tooltip[:0], "클릭하면 화면을 옮깁니다.")
	}
	tx := ir.X + pic + 24*u.Sc
	u.textB(dst, e.Name(), tx, ir.Y+10*u.Sc, 17, colGold, alignLeft)
	r24zNameBadge(dst, u, e, tx, ir.Y+10*u.Sc)
	u.text(dst, owner, tx, ir.Y+36*u.Sc, 13, colTextDim, alignLeft)
	if e.T == EUnit && modRT != nil {
		ow, _ := u.measure(owner, 13, false)
		drawModAbilities(dst, u, e.U, tx+ow+14*u.Sc, ir.Y+36*u.Sc)
	}
	y := ir.Y + 60*u.Sc
	if e.St != nil && e.T != ENature {
		w := 160 * u.Sc
		vector.FillRect(dst, float32(tx), float32(y), float32(w), float32(10*u.Sc), color.NRGBA{60, 10, 10, 255}, false)
		vector.FillRect(dst, float32(tx), float32(y), float32(w*clamp01(e.HP/e.St.HP)), float32(10*u.Sc), colGreen, false)
		u.text(dst, fmt.Sprintf("%d/%d", int(math.Ceil(e.HP)), int(e.St.HP)), tx+w+8*u.Sc, y-4*u.Sc, 13, colText, alignLeft)
		y += 22 * u.Sc
		y = g.g6Info(dst, u, e, tx, y)
		y += h.abInfo(dst, u, e, tx, y)
		st := e.St
		stats := ""
		gb := g.garrisonBonus(e)
		if st.Atk > 0 && gb > 0 {
			stats += fmt.Sprintf("공격 %.0f (+%d)", st.Atk, gb) + "   "
		} else if st.Atk > 0 {
			stats += fmt.Sprintf("공격 %.0f   ", st.Atk)
		}
		stats += fmt.Sprintf("방어 %.0f/%.0f", st.MA, st.PA)
		if st.Rng >= 1.5 {
			stats += fmt.Sprintf("   사거리 %.0f", st.Rng)
		}
		u.text(dst, stats, tx, y, 13, colText, alignLeft)
		if st.Atk > 0 && e.T == EBuilding && e.Owner >= 0 && e.BK != BBombard && g.garrisonCap(e) > 0 && shootsArrows(g.P[e.Owner], e) && u.hover(rect{tx, y, 200 * u.Sc, 18 * u.Sc}) {
			u.tooltip = append(u.tooltip[:0], fmt.Sprintf("주둔한 보병·일꾼 1기마다 한 번에 1발 더 쏩니다(지금 +%d).", gb))
		}
		y += 22 * u.Sc
		y = g8DetectInfo(dst, u, e, tx, y)
		y = r24t2EthInfo(dst, u, g, e, tx, y)
		y = r24zInfo(dst, u, g, e, tx, y)
	}

	if qg := g.garrisonCap(e); qg > 0 && e.Owner == g.Human {
		gx := ir.X + ir.W*0.56
		u.text(dst, fmt.Sprintf(ternS(e.T == EBuilding && e.BK == BNursery, "가축 %d/%d", "주둔 %d/%d"), len(e.Inside), qg), gx, ir.Y+10*u.Sc, 13, colTextDim, alignLeft)
		cell := 34 * u.Sc
		cols := int((ir.X + ir.W - gx - 8*u.Sc) / (cell + 2*u.Sc))
		if cols < 1 {
			cols = 1
		}
		for i, id := range e.Inside {
			in := g.byID[id]
			if in == nil || in.Dead || i >= cols*3 {
				continue
			}
			r := rect{gx + float64(i%cols)*(cell+2*u.Sc), ir.Y + 32*u.Sc + float64(i/cols)*(cell+2*u.Sc), cell, cell}
			if u.iconButton(dst, r, u.unitIcon(in.U.ID, g.P[in.Owner].Civ, g.P[in.Owner].ColorIdx, 64), "", "", !v19BDACEpic(e), "") {
				g.eject(e, id)
				return
			}
			if u.hover(r) {
				u.tooltip = append(u.tooltip[:0], in.Name()+ternS(v19BDACEpic(e), " — 영구 탑승 무장", " — 눌러서 내보내기"))
			}
		}
	}
	switch e.T {
	case EUnit:
		if e.HasRelic {

			drawRelicIcon(dst, tx+7*u.Sc, y+8*u.Sc, 7*u.Sc)
			u.text(dst, "유물 운반 중 — 사원을 오른쪽 클릭하면 보관합니다.", tx+18*u.Sc, y, 13, colGold, alignLeft)
			y += 18 * u.Sc
		}
		if e.IsVillager() || e.Fisher() {
			job := map[Order]string{OIdle: "노는 중", OMove: "이동 중", OGather: "채집 중", OReturn: "운반 중", OBuild: "건설 중"}[e.Ord]
			if e.Ord == OGather {
				job = resNames[e.Task] + " 채집 중"
			}
			u.text(dst, fmt.Sprintf("%s · 운반 %s %.0f", job, resNames[e.CarryK], e.Carry), tx, y, 13, colTextDim, alignLeft)
		} else if e.IsTrader() {
			home, away := g.E(e.THome), g.E(e.TAway)
			if e.Ord == OTrade && home != nil && away != nil {
				who := g.P[away.Owner].Name
				u.text(dst, fmt.Sprintf("교역 중: %s의 %s ↔ 내 %s", who, bldNameFor(g.P[away.Owner], away.BK), bldNameFor(g.P[home.Owner], home.BK)), tx, y, 13, colText, alignLeft)
				y += 18 * u.Sc
				u.text(dst, fmt.Sprintf("한 번에 에테르 %.0f · 지금 싣고 있는 에테르 %.0f", g.tradeGold(home, away), e.Carry), tx, y, 13, colGold, alignLeft)
			} else {
				u.text(dst, fmt.Sprintf("다른 플레이어(적 포함)의 %s을(를) 오른쪽 클릭하면 교역합니다.", bldNameFor(g.P[e.Owner], tradeBld(e))), tx, y, 12, colTextDim, alignLeft)
			}
			y += 18 * u.Sc
			u.text(dst, fmt.Sprintf("교역으로 번 에테르(누적) %.0f", g.P[e.Owner].TradeGold), tx, y, 12, colTextDim, alignLeft)
		} else if e.U.Desc != "" {
			for i, l := range u.wrap(e.U.Desc, ir.X+ir.W-tx-10*u.Sc, 12) {
				if i >= 3 {
					break
				}
				u.text(dst, l, tx, y, 12, colTextDim, alignLeft)
				y += 18 * u.Sc
			}
		}
	case EBuilding:
		if !e.Built {
			u.text(dst, fmt.Sprintf("건설 %d%%", int(e.Progress*100)), tx, y, 13, colText, alignLeft)
		}
		if e.BK == BFarm {
			u.text(dst, fmt.Sprintf("남은 식량 %.0f", e.FoodLeft), tx, y, 13, colText, alignLeft)
		}
		if e.BK == BPasture {
			u.text(dst, fmt.Sprintf("가축 %d마리 · 남은 식량 %.0f · 목동 %d/2", pastureAnimals(e), e.FoodLeft, g.fieldWorking(e, nil)), tx, y, 13, colText, alignLeft)
		}
		if e.BK == BFishTrap && e.Built {
			if e.FoodLeft <= 0 {
				u.text(dst, "고갈됨 — 어선으로 수리(목재 100)", tx, y, 13, color.NRGBA{224, 176, 96, 255}, alignLeft)
			} else {
				u.text(dst, fmt.Sprintf("남은 식량 %.0f / %.0f", e.FoodLeft, trapFood), tx, y, 13, colText, alignLeft)
			}
		}
		if len(e.Garrison) > 0 && g.g8IsRelicStore(e) {
			drawRelicIcon(dst, tx+7*u.Sc, y+8*u.Sc, 7*u.Sc)
			u.text(dst, fmt.Sprintf("보관한 유물 %d", len(e.Garrison)), tx+18*u.Sc, y, 13, colText, alignLeft)
		}
		if e.BK == BWonder && e.Owner >= 0 && e.Built {
			p := g.P[e.Owner]
			u.text(dst, p.Civ.Wonder.Name, tx, y, 13, colGold, alignLeft)
		}

		if len(e.BQueue) > 0 && e.Owner == g.Human {
			qy := ir.Y + ir.H - 50*u.Sc
			cell := 40 * u.Sc
			for i, q := range e.BQueue {
				x := ir.X + 10*u.Sc + float64(i)*(cell+3*u.Sc)
				if x+cell > ir.X+ir.W {
					break
				}
				var qi *ebiten.Image
				label := ""
				p := g.P[e.Owner]
				switch {
				case q.Unit != 0:
					qi = u.unitIcon(q.Unit, p.Civ, p.ColorIdx, 64)
				case q.Tech < 0:
					qi = u.unitIcon(-q.Tech, p.Civ, p.ColorIdx, 64)
				default:
					qi = u.techIcon(q.Tech, e.BK, 64)
				}
				r := rect{x, qy, cell, cell}
				if u.iconButton(dst, r, qi, label, "", true, "") {
					g.CancelQueue(p, e, i)
					return
				}
				if i == 0 {
					vector.FillRect(dst, float32(x), float32(qy+cell+2), float32(cell*clamp01(q.Prog)), float32(4*u.Sc), colGold, false)
				}
				if u.hover(r) {
					u.tooltip = append(u.tooltip[:0], "클릭하면 취소합니다.")
				}
			}
		}
	case ENature:
		if e.NK != NRelic && e.NK != NMonument {
			u.text(dst, fmt.Sprintf("남은 %s %.0f", resNames[e.ResK], e.Amount), tx, y, 13, colText, alignLeft)
		}
		if e.NK == NRelic {
			u.text(dst, "능력자·보병·영웅이 주워 사원으로 옮기면 에테르가 들어옵니다.", tx, y, 13, colTextDim, alignLeft)
		}
	}
}

func (h *HUD) centerPanel(dst *ebiten.Image, u *UI, w, hh float64) rect {
	vector.FillRect(dst, 0, 0, float32(u.W), float32(u.H), color.NRGBA{0, 0, 0, 120}, false)
	r := rect{(float64(u.W) - w*u.Sc) / 2, (float64(u.H) - hh*u.Sc) / 2, w * u.Sc, hh * u.Sc}
	u.panel(dst, r)
	return r
}

func (h *HUD) drawMenu(dst *ebiten.Image, u *UI) {
	hasGuide := h.g.S.Campaign != nil && len(h.g.S.Campaign.Guide) > 0
	r := h.centerPanel(dst, u, 360, ternF(hasGuide, 590, 538))
	u.textB(dst, "게임 메뉴", r.X+r.W/2, r.Y+18*u.Sc, 20, colGold, alignCenter)
	bw, bh := 280*u.Sc, 42*u.Sc
	y := r.Y + 64*u.Sc
	bx := r.X + (r.W-bw)/2
	if u.button(dst, rect{bx, y, bw, bh}, "계속하기", true) {
		h.menuOn = false
	}
	y += bh + 10*u.Sc
	if u.button(dst, rect{bx, y, bw, bh}, "통계 보기", true) {
		h.statsOn = true
		h.menuOn = false
	}
	y += bh + 10*u.Sc
	if u.button(dst, rect{bx, y, bw, bh}, "게임 저장 (F5)", !h.g.Over) {
		h.quickSave()
		h.menuOn = false
	}
	y += bh + 10*u.Sc
	if u.button(dst, rect{bx, y, bw, bh}, "설정", true) {
		h.sndOn = true
	}
	y += bh + 10*u.Sc
	if u.button(dst, rect{bx, y, bw, bh}, "치트키 목록 (F7)", true) {
		h.cheatOn = true
		h.menuOn = false
	}
	if hasGuide {
		y += bh + 10*u.Sc
		if u.button(dst, rect{bx, y, bw, bh}, "임무 공략", true) {
			h.guideOn = true
		}
	}
	y += bh + 10*u.Sc
	if u.button(dst, rect{bx, y, bw, bh}, "저장한 게임 불러오기", true) {
		h.app.openLoad()
	}
	y += bh + 10*u.Sc
	if u.button(dst, rect{bx, y, bw, bh}, "다시 시작", true) {
		h.app.restart()
	}
	y += bh + 10*u.Sc
	if u.button(dst, rect{bx, y, bw, bh}, "메인 메뉴로", true) {
		h.app.toMenu()
	}
	y += bh + 10*u.Sc
	if u.button(dst, rect{bx, y, bw, bh}, "게임 끝내기", true) {
		h.app.quit = true
	}
}

func (h *HUD) quickSave() {
	name, err := SaveGameTo(h.g)
	if err != nil {
		h.g.msg("저장 실패: "+err.Error(), hexc(0xff9070))
		return
	}
	h.g.msg("게임을 저장했습니다: "+name, hexc(0xa0e0ff))
}

func (h *HUD) drawGameOver(dst *ebiten.Image, u *UI) {
	g := h.g
	r := h.centerPanel(dst, u, 560, 300)
	c := colGold
	if strings.HasPrefix(g.WinText, "패배") {
		c = colRed
	}
	title := "승리"
	if c == colRed {
		title = "패배"
	}
	u.textB(dst, title, r.X+r.W/2, r.Y+24*u.Sc, 34, c, alignCenter)
	for i, l := range u.wrap(g.WinText, r.W-40*u.Sc, 15) {
		u.text(dst, l, r.X+r.W/2, r.Y+86*u.Sc+float64(i)*24*u.Sc, 15, colText, alignCenter)
	}
	bw, bh := 160*u.Sc, 42*u.Sc
	y := r.Y + r.H - bh - 22*u.Sc
	if h.app.gx != nil && h.app.recorded && h.app.gxFromBattle(g) {
		if u.button(dst, rect{r.X + 24*u.Sc, y, bw, bh}, "은하로 돌아가기", true) {
			h.app.game = nil
			h.app.scene = sGalaxy
			return
		}
	} else if g.S.Campaign != nil && c != colRed && g.S.Campaign.MI+1 < len(campData[g.S.Campaign.CI].Ms) {
		if u.button(dst, rect{r.X + 24*u.Sc, y, bw, bh}, "다음 임무", true) {
			h.app.nextMission()
			return
		}
	} else if u.button(dst, rect{r.X + 24*u.Sc, y, bw, bh}, "계속 보기", true) {
		h.overSeen = true
	}
	if u.button(dst, rect{r.X + (r.W-bw)/2, y, bw, bh}, "통계", true) {
		h.overSeen = true
		h.statsOn = true
	}
	if u.button(dst, rect{r.X + r.W - bw - 24*u.Sc, y, bw, bh}, "메인 메뉴", true) {
		h.app.toMenu()
	}
}

var stanceNames = map[int]string{0: "적", 1: "동맹", 2: "중립"}

func stanceColor(st int) color.NRGBA {
	switch st {
	case 1:
		return color.NRGBA{110, 220, 110, 255}
	case 2:
		return color.NRGBA{230, 210, 110, 255}
	}
	return color.NRGBA{240, 100, 90, 255}
}

func (h *HUD) drawDiplo(dst *ebiten.Image, u *UI) {
	g := h.g
	me := g.P[g.Human]
	rows := len(g.P)
	r := h.centerPanel(dst, u, 1120, 150+float64(rows)*58+60)
	u.textB(dst, "외교", r.X+24*u.Sc, r.Y+16*u.Sc, 22, colGold, alignLeft)
	locked := g.S.Campaign != nil || g.S.Mode == "wonderrace" || g.S.Mode == "defendwonder"
	note := "같은 팀은 바꿀 수 없습니다. 중립인 상대는 자동으로 공격하지 않습니다. 공물은 25% 수수료가 붙습니다."
	if locked {
		note = "이 게임에서는 외교 관계가 고정되어 있습니다."
	}
	tw, _ := u.measure("외교", 22, true)
	nx := r.X + 24*u.Sc + math.Max(86*u.Sc, tw+16*u.Sc)
	u.text(dst, u.clip(note, r.X+r.W-140*u.Sc-nx, 13, false), nx, r.Y+24*u.Sc, 13, colTextDim, alignLeft)
	if u.button(dst, rect{r.X + r.W - 130*u.Sc, r.Y + 12*u.Sc, 110 * u.Sc, 34 * u.Sc}, "닫기", true) {
		h.diploOn = false
		return
	}
	cols := []float64{24, 230, 380, 470, 760, 880, 960}
	hy := r.Y + 66*u.Sc
	for i, t := range []string{"플레이어", "진영", "팀", "나의 태도", "상대의 태도", "상태", "공물 (100씩)"} {
		u.text(dst, t, r.X+cols[i]*u.Sc, hy, 13, colTextDim, alignLeft)
	}
	y := hy + 30*u.Sc
	for _, p := range g.P {
		rowR := rect{r.X + 16*u.Sc, y - 6*u.Sc, r.W - 32*u.Sc, 50 * u.Sc}
		if p.ID == g.Human {
			vector.FillRect(dst, float32(rowR.X), float32(rowR.Y), float32(rowR.W), float32(rowR.H), color.NRGBA{255, 230, 160, 18}, false)
		}
		vector.FillRect(dst, float32(r.X+cols[0]*u.Sc), float32(y+4*u.Sc), float32(16*u.Sc), float32(16*u.Sc), rgba(p.Color, 255), false)
		name := p.Name
		if p.ID == g.Human {
			name += " (나)"
		}
		u.textB(dst, u.clip(name, 175*u.Sc, 15, true), r.X+(cols[0]+24)*u.Sc, y+2*u.Sc, 15, colText, alignLeft)
		u.text(dst, p.Civ.Name, r.X+cols[1]*u.Sc, y+3*u.Sc, 14, colText, alignLeft)
		team := "-"
		if p.Team > 0 {
			team = fmt.Sprintf("팀 %d", p.Team)
		}
		u.text(dst, team, r.X+cols[2]*u.Sc, y+3*u.Sc, 14, colText, alignLeft)
		status := "생존"
		if p.Defeated {
			status = "패배"
		}
		u.text(dst, status, r.X+cols[5]*u.Sc, y+3*u.Sc, 14, colText, alignLeft)
		if p.ID == g.Human {
			u.text(dst, "-", r.X+cols[3]*u.Sc, y+3*u.Sc, 14, colTextDim, alignLeft)
			y += 58 * u.Sc
			continue
		}

		mine := me.Diplomacy[p.ID]
		canChange := !locked && teamOf(me) != teamOf(p) && !p.Defeated
		bx := r.X + cols[3]*u.Sc
		for _, st := range []int{1, 2, 0} {
			br := rect{bx, y - 2*u.Sc, 88 * u.Sc, 32 * u.Sc}
			if st == mine {
				c := stanceColor(st)
				vector.FillRect(dst, float32(br.X-3), float32(br.Y-3), float32(br.W+6), float32(br.H+6), c, false)
			}
			if u.button(dst, br, stanceNames[st], canChange || st == mine) && canChange && st != mine {
				me.Diplomacy[p.ID] = st
				g.msg(fmt.Sprintf("%s에 대한 태도를 '%s'(으)로 바꿨습니다.", p.Name, stanceNames[st]), hexc(0xe0d090))
			}
			bx += 94 * u.Sc
		}
		theirs := p.Diplomacy[g.Human]
		u.textB(dst, stanceNames[theirs], r.X+cols[4]*u.Sc, y+3*u.Sc, 15, stanceColor(theirs), alignLeft)

		tx := r.X + cols[6]*u.Sc
		for k := 0; k < 4; k++ {
			br := rect{tx, y - 2*u.Sc, 32 * u.Sc, 32 * u.Sc}
			ok := !p.Defeated && me.Res[k] >= 125
			if u.button(dst, br, "", ok) && ok {
				me.Res[k] -= 125
				p.Res[k] += 100
				g.msg(fmt.Sprintf("%s에게 %s 100을 보냈습니다.", p.Name, resNames[k]), hexc(0xe0d090))
			}
			u.resIcon(dst, k, br.X+5*u.Sc, br.Y+5*u.Sc, 22*u.Sc)
			tx += 36 * u.Sc
		}
		y += 58 * u.Sc
	}
}

func (h *HUD) drawStats(dst *ebiten.Image, u *UI) {
	g := h.g
	r := h.centerPanel(dst, u, 1000, 600)
	u.textB(dst, "통계", r.X+24*u.Sc, r.Y+16*u.Sc, 22, colGold, alignLeft)
	titleW, _ := u.measure("통계", 22, true)
	t := int(g.Time)
	u.text(dst, fmt.Sprintf("게임 시간 %02d:%02d:%02d · %s · %s", t/3600, t/60%60, t%60, modeName(g.S.Mode), mapName(g.S.MapType)), r.X+24*u.Sc+math.Max(96*u.Sc, titleW+14*u.Sc), r.Y+22*u.Sc, 13, colTextDim, alignLeft)
	if u.button(dst, rect{r.X + r.W - 130*u.Sc, r.Y + 12*u.Sc, 110 * u.Sc, 34 * u.Sc}, "닫기", true) {
		h.statsOn = false
		return
	}
	tabs := []string{"요약", "군사", "경제", "기술", "사회", "시간대"}
	tw := 118 * u.Sc
	for i, name := range tabs {
		br := rect{r.X + 24*u.Sc + float64(i)*(tw+6*u.Sc), r.Y + 58*u.Sc, tw, 34 * u.Sc}
		if i == h.statTab {
			vector.FillRect(dst, float32(br.X-3), float32(br.Y-3), float32(br.W+6), float32(br.H+6), colGold, false)
		}
		if u.button(dst, br, name, true) {
			h.statTab = i
		}
	}
	body := rect{r.X + 24*u.Sc, r.Y + 108*u.Sc, r.W - 48*u.Sc, r.H - 130*u.Sc}
	if h.statTab == 5 {
		h.drawTimeline(dst, u, body)
		return
	}
	type col struct {
		name string
		val  func(p *Player) string
	}
	num := func(f float64) string { return itoa(int(math.Round(f))) }
	ageAt := func(p *Player, a int) string {
		if p.Age < a || p.AgeT[a] == 0 {
			return "—"
		}
		s := int(p.AgeT[a])
		return fmt.Sprintf("%02d:%02d", s/60, s%60)
	}
	var cols []col
	switch h.statTab {
	case 0:
		cols = []col{
			{"점수", func(p *Player) string { return num(g.ScoreOf(p)) }},
			{"군사", func(p *Player) string { a, _, _, _ := g.ScoreParts(p); return num(a) }},
			{"경제", func(p *Player) string { _, b, _, _ := g.ScoreParts(p); return num(b) }},
			{"기술", func(p *Player) string { _, _, c, _ := g.ScoreParts(p); return num(c) }},
			{"사회", func(p *Player) string { _, _, _, d := g.ScoreParts(p); return num(d) }},
			{"기술 레벨", func(p *Player) string { return p.AgeName(p.Age) }},
		}
	case 1:
		cols = []col{
			{"처치", func(p *Player) string { return itoa(p.Kills) }},
			{"손실", func(p *Player) string { return itoa(p.Lost) }},
			{"파괴한 건물", func(p *Player) string { return itoa(p.Razed) }},
			{"잃은 건물", func(p *Player) string { return itoa(p.BldLost) }},
			{"생산한 유닛", func(p *Player) string { return itoa(p.Trained) }},
			{"현재 군사", func(p *Player) string {
				return itoa(g.count(p.ID, func(e *Ent) bool { return e.T == EUnit && e.IsMilitary() }))
			}},
		}
	case 2:
		cols = []col{
			{"식량", func(p *Player) string { return num(p.Gathered[0]) }},
			{"섬유", func(p *Player) string { return num(p.Gathered[1]) }},
			{"에테르", func(p *Player) string { return num(p.Gathered[2]) }},
			{"광석", func(p *Player) string { return num(p.Gathered[3]) }},
			{"일꾼", func(p *Player) string { return itoa(g.count(p.ID, func(e *Ent) bool { return e.IsVillager() })) }},
			{"인구", func(p *Player) string { return fmt.Sprintf("%d/%d", p.Pop, p.PopCap) }},
		}
	case 3:
		cols = []col{
			{"연구한 기술", func(p *Player) string { return itoa(p.TechCount) }},
			{"기술 레벨 2", func(p *Player) string { return ageAt(p, 1) }},
			{"기술 레벨 3", func(p *Player) string { return ageAt(p, 2) }},
			{"기술 레벨 4", func(p *Player) string { return ageAt(p, 3) }},
			{"지은 건물", func(p *Player) string { return itoa(p.Built) }},
		}
	case 4:
		cols = []col{
			{"유물", func(p *Player) string {
				n := 0
				for _, e := range g.Kuli {
					if !e.Dead && e.Owner == p.ID && e.T == EBuilding && g.g8IsRelicStore(e) {
						n += len(e.Garrison)
					}
				}
				return itoa(n)
			}},
			{"기념물", func(p *Player) string {
				return itoa(g.count(p.ID, func(e *Ent) bool { return e.T == EBuilding && e.BK == BWonder && e.Built }))
			}},
			{"요새", func(p *Player) string {
				return itoa(g.count(p.ID, func(e *Ent) bool { return e.T == EBuilding && e.BK == BCastle && e.Built }))
			}},
			{"가축", func(p *Player) string { return itoa(g.count(p.ID, func(e *Ent) bool { return e.IsHerd() })) }},
			{"상태", func(p *Player) string {
				if p.Defeated {
					return "패배"
				}
				return "진행 중"
			}},
		}
	}
	nameW := 260 * u.Sc
	cw := (body.W - nameW) / float64(len(cols))
	y := body.Y
	u.textB(dst, "플레이어", body.X, y, 13, colTextDim, alignLeft)
	for i, c := range cols {
		u.textB(dst, c.name, body.X+nameW+cw*float64(i)+cw-8*u.Sc, y, 13, colTextDim, alignRight)
	}
	y += 30 * u.Sc

	order := append([]*Player(nil), g.P...)
	sort.SliceStable(order, func(i, j int) bool { return g.ScoreOf(order[i]) > g.ScoreOf(order[j]) })
	for _, p := range order {
		vector.StrokeLine(dst, float32(body.X), float32(y-6*u.Sc), float32(body.X+body.W), float32(y-6*u.Sc), 1, colGoldDim, false)
		vector.FillRect(dst, float32(body.X), float32(y), float32(10*u.Sc), float32(18*u.Sc), rgba(p.Color, 255), false)
		u.textB(dst, p.Name, body.X+18*u.Sc, y-1*u.Sc, 14, colText, alignLeft)
		u.text(dst, p.Civ.Name, body.X+130*u.Sc, y, 13, colTextDim, alignLeft)
		for i, c := range cols {
			u.text(dst, c.val(p), body.X+nameW+cw*float64(i)+cw-8*u.Sc, y, 14, colText, alignRight)
		}
		y += 36 * u.Sc
	}
}

func (h *HUD) drawTimeline(dst *ebiten.Image, u *UI, r rect) {
	g := h.g
	modes := []string{"점수", "인구", "군사", "일꾼"}
	for i, m := range modes {
		br := rect{r.X + float64(i)*96*u.Sc, r.Y, 90 * u.Sc, 28 * u.Sc}
		if i == h.statLine {
			vector.FillRect(dst, float32(br.X-2), float32(br.Y-2), float32(br.W+4), float32(br.H+4), colGoldDim, false)
		}
		if u.button(dst, br, m, true) {
			h.statLine = i
		}
	}
	val := func(s Snap) float64 {
		switch h.statLine {
		case 1:
			return float64(s.Pop)
		case 2:
			return float64(s.Mil)
		case 3:
			return float64(s.Vil)
		}
		return s.Score
	}
	ch := rect{r.X + 50*u.Sc, r.Y + 44*u.Sc, r.W - 60*u.Sc, r.H - 80*u.Sc}
	u.inset(dst, ch)
	maxT, maxV := 60.0, 10.0
	for _, p := range g.P {
		for _, s := range p.Hist {
			maxT = math.Max(maxT, s.T)
			maxV = math.Max(maxV, val(s))
		}
	}

	step := math.Pow(10, math.Floor(math.Log10(maxV/4)))
	for _, m := range []float64{1, 2, 5, 10} {
		if maxV/(step*m) <= 5 {
			step *= m
			break
		}
	}
	top := math.Ceil(maxV/step) * step
	for v := 0.0; v <= top+1e-6; v += step {
		y := ch.Y + ch.H - v/top*ch.H
		vector.StrokeLine(dst, float32(ch.X), float32(y), float32(ch.X+ch.W), float32(y), 1, color.NRGBA{120, 100, 60, 70}, false)
		u.text(dst, itoa(int(v)), ch.X-8*u.Sc, y-9*u.Sc, 11, colTextDim, alignRight)
	}
	mins := maxT / 60
	mstep := math.Max(1, math.Ceil(mins/8))
	for m := 0.0; m <= mins+1e-6; m += mstep {
		x := ch.X + m*60/maxT*ch.W
		u.text(dst, fmt.Sprintf("%d분", int(m)), x, ch.Y+ch.H+6*u.Sc, 11, colTextDim, alignCenter)
	}
	for _, p := range g.P {
		var prev [2]float32
		for i, s := range p.Hist {
			x := float32(ch.X + s.T/maxT*ch.W)
			y := float32(ch.Y + ch.H - val(s)/top*ch.H)
			if i > 0 {
				vector.StrokeLine(dst, prev[0], prev[1], x, y, float32(2.2*u.Sc), rgba(p.Color, 255), true)
			}
			prev = [2]float32{x, y}
		}
		if len(p.Hist) > 0 {
			vector.FillCircle(dst, prev[0], prev[1], float32(3.5*u.Sc), rgba(p.Color, 255), true)
		}
	}

	lx := r.X + 420*u.Sc
	for _, p := range g.P {
		vector.FillRect(dst, float32(lx), float32(r.Y+8*u.Sc), float32(12*u.Sc), float32(12*u.Sc), rgba(p.Color, 255), false)
		u.text(dst, p.Name, lx+16*u.Sc, r.Y+3*u.Sc, 12, colText, alignLeft)
		w, _ := u.measure(p.Name, 12, false)
		lx += w + 34*u.Sc
	}
}

func (h *HUD) drawCivInfo(dst *ebiten.Image, u *UI) {
	p := h.g.P[h.g.Human]
	c := p.Civ
	r := h.centerPanel(dst, u, 820, 600)
	u.textB(dst, c.Name+" — "+c.Type, r.X+24*u.Sc, r.Y+18*u.Sc, 20, colGold, alignLeft)
	y := r.Y + 60*u.Sc
	w := r.W - 48*u.Sc
	section := func(title string, lines []string) {
		u.textB(dst, title, r.X+24*u.Sc, y, 15, colGold, alignLeft)
		y += 26 * u.Sc
		for _, l := range lines {
			for _, wl := range u.wrap("· "+l, w, 13) {
				u.text(dst, wl, r.X+30*u.Sc, y, 13, colText, alignLeft)
				y += 20 * u.Sc
			}
		}
		y += 8 * u.Sc
	}
	section("진영 보너스", c.Bonuses)
	var uus []string
	for _, x := range c.UU {
		uus = append(uus, x.Name+" ("+x.Kind+")")
	}
	section("고유 유닛", uus)
	var uts []string
	for i, t := range c.UT {
		uts = append(uts, fmt.Sprintf("[%s] %s: %s", GD.Ages[2+i], t.Name, t.Effect))
	}
	section("고유 기술", uts)
	section("팀 보너스", []string{c.Team})
	section("기념물", []string{c.Wonder.Name})
	if u.button(dst, rect{r.X + r.W - 130*u.Sc, r.Y + 14*u.Sc, 110 * u.Sc, 34 * u.Sc}, "닫기", true) {
		h.civInfo = false
	}
}

func ternB(c bool, a, b bool) bool {
	if c {
		return a
	}
	return b
}
