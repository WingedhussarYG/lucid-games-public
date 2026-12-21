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

// 항해도, 선택 정보, 명령 패드는 각자의 좌표를 그리기와 입력에서 함께 사용한다.

const gridKeys = "QWERTASDFGZXCVB"

var gridKeyCodes = []ebiten.Key{ebiten.KeyQ, ebiten.KeyW, ebiten.KeyE, ebiten.KeyR, ebiten.KeyT, ebiten.KeyA, ebiten.KeyS, ebiten.KeyD, ebiten.KeyF, ebiten.KeyG, ebiten.KeyZ, ebiten.KeyX, ebiten.KeyC, ebiten.KeyV, ebiten.KeyB}

type Cmd struct {
	More  []string // 설명 뒤에 붙는 줄(지휘 효과 등)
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
}

type HUD struct {
	edge                                edgeScroll // 화면 가장자리 스크롤 판정
	productionPage, productionSelection int
	g                                   *Game
	r                                   *Renderer
	sel                                 []*Ent
	dragging                            bool
	dx0, dy0                            float64
	placing                             BKind
	page                                int // 주민 건설 메뉴: 0 기본, 1 경제, 2 군사
	cmdMode                             int // 1 공격 이동
	groups                              [10][]int
	groupT                              [10]float64
	lastClk                             float64
	lastClkID                           int
	chatOn                              bool
	chat                                []rune
	menuOn                              bool
	sndOn                               bool // 게임 메뉴 안의 설정
	guideOn                             bool // 게임 메뉴 안의 임무 공략
	civInfo                             bool
	objOn                               bool
	statsOn                             bool
	diploOn                             bool
	overSeen                            bool
	idleI                               int
	zoom                                float64
	baseS                               float64
	mmDrag                              bool
	mdrag                               bool
	mdx, mdy                            float64
	popWarnT                            float64
	app                                 *App
	clock                               float64
	modBadge                            rect    // 모드 적용 표시(mods_ui.go)
	modNoticeT                          float64 // 모드가 꺼진 저장 파일 안내를 닫을 시각
	modNoticeOff                        bool
	statTab                             int
	statLine                            int
	// 성벽 끌어 놓기·성문 방향
	formation int // 여러 유닛을 옮길 때 쓰는 대형
	markID    int // 방금 공격을 지정한 대상(잠깐 깜박이는 표식)
	markT     float64
	wallDrag  bool
	wx0, wy0  int
	gateAxis  int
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
		for _, e := range g.Ents {
			if e.Owner == g.Human {
				r.CenterOn(e.X, e.Y)
				break
			}
		}
	}
}

// ---- 배치 ----

func (h *HUD) topRect(u *UI) rect { return rect{0, 0, float64(u.W), 34 * u.Sc} }
func (h *HUD) bottomRect(u *UI) rect {
	return rect{0, float64(u.H) - 212*u.Sc, float64(u.W), 212 * u.Sc}
}
func (h *HUD) gridRect(u *UI) rect {
	b := h.bottomRect(u)
	w := math.Min(294*u.Sc, b.W*.31)
	return rect{b.X + b.W - w - 12*u.Sc, b.Y + 14*u.Sc, w, 174 * u.Sc}
}
func (h *HUD) miniRect(u *UI) rect {
	b := h.bottomRect(u)
	w := math.Min(326*u.Sc, b.W*.30)
	return rect{b.X + 14*u.Sc, b.Y + 11*u.Sc, w, w * .5}
}
func (h *HUD) infoRect(u *UI) rect {
	gr, mm := h.gridRect(u), h.miniRect(u)
	b := h.bottomRect(u)
	left := mm.X + mm.W + 55*u.Sc
	return rect{left, b.Y + 13*u.Sc, math.Max(1, gr.X-left-14*u.Sc), b.H - 26*u.Sc}
}

func realmsHudSurface(dst *ebiten.Image, r rect, sc float64, fill, rule color.NRGBA) {
	vector.FillRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), fill, false)
	vector.FillRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(math.Max(1, sc)), rule, false)
}

func (h *HUD) overHUD(u *UI, x, y float64) bool {
	if h.topRect(u).In(x, y) || h.bottomRect(u).In(x, y) {
		return true
	}
	if langOpen && langListRect(u, h.hudLangRect(u)).In(x, y) {
		return true
	}
	if h.menuOn || h.civInfo || (h.g.Over && !h.overSeen) || h.statsOn || h.diploOn {
		return true
	}
	if h.operationRect(u).In(x, y) && h.operationRect(u).W > 0 {
		return true
	}
	if h.objOn && h.objRect(u).In(x, y) {
		return true
	}
	if h.g.Tac != nil && (h.tacPanelRect(u).In(x, y) || h.tacScoreRect(u).In(x, y)) {
		return true
	}
	return false
}

func (h *HUD) objRect(u *UI) rect {
	return rect{float64(u.W) - 380*u.Sc, 44 * u.Sc, 370 * u.Sc, 60*u.Sc + float64(len(h.objectives()))*24*u.Sc + float64(len(h.g.S.Campaign.choicesRagnar59(h.g)))*30*u.Sc}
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

// ---- 선택 ----

func (h *HUD) refreshSel() {
	h.sel = h.sel[:0]
	for _, e := range h.g.Ents {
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

// pick은 화면 좌표 아래의 개체를 찾는다(유닛 > 건물 > 자연물).
func (h *HUD) pick(sx, sy float64) *Ent {
	g, r := h.g, h.r
	hp := g.P[g.Human]
	var best *Ent
	bestP, bestD := -1, math.Inf(1)
	for _, e := range g.Ents {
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
			if e.T == EUnit && !hp.Visible[i] && !g.Allied(e.Owner, g.Human) {
				continue
			}
			if e.T != EUnit && !hp.Explored[i] {
				continue
			}
		}
		switch e.T {
		case EUnit:
			px, py := r.ToScreen(e.X, e.Y, 0)
			hw, top := 13*r.S, 36*r.S
			if e.U.Cat == "cavalry" || e.U.Cat == "camel" {
				hw, top = 22*r.S, 46*r.S
			}
			if e.U.Cat == "elephant" || e.U.Cat == "siege" || e.U.Int == "armoured_war_wagon" || e.U.Int == "armoured_war_wagon_v" {
				hw, top = 38*r.S, 72*r.S
			}
			if e.IsShip() {
				hw, top = 48*r.S, 84*r.S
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

// ---- 입력 ----

func (h *HUD) Update(u *UI) {
	h.edge.tick(1.0 / 60)
	if h.g.S.Sandbox && !h.chatOn && inpututil.IsKeyJustPressed(ebiten.KeyTab) {
		h.switchSandboxFaction()
	}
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
				if res, ok := g.Cheat(g.Human, s); ok {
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
	// 메뉴·창
	if inpututil.IsKeyJustPressed(ebiten.KeyF10) {
		h.menuOn = !h.menuOn
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		switch {
		case h.civInfo:
			h.civInfo = false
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
		h.civInfo = !h.civInfo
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
	if h.civInfo {
		return
	}
	// 카메라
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
		inside: cursorInside(mx, my, u.W, u.H), out: edgeOut(u.W, u.H), topBar: edgeTopBar(h.topRect(u).H), overHUD: h.overHUD(u, mx, my), overBtn: h.overTopButtons(u, mx, my),
		focused: ebiten.IsFocused() && !ebiten.IsKeyPressed(ebiten.KeyAlt), pressed: btn, justPressed: btnJust})
	r.CamX += float64(ex) * spd
	r.CamY += float64(ey) * spd
	// 가운데 버튼 끌기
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
	// 확대·축소(커서 기준)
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
	// 단축키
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
				if e.TacRole != tacRoleHQ {
					g.kill(e, -1)
				}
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
			g.msg(Tf("부대 %d 지정 (%d)", d, len(h.groups[d])), hexc(0xd0d0d0))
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
	// 미니맵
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
	// 건물 배치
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
			}
			u.clk.ok = false
		}
		return
	}
	// 지면 공격: 나무나 유닛을 고르지 않고 커서의 지도 좌표를 지정한다.
	if h.cmdMode == 5 && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && !over {
		x, y := r.ToWorld(mx, my)
		for _, e := range h.ownSel() {
			g.CmdAttackGround58(e, x, y)
		}
		g.FX = append(g.FX, &FX{X: x, Y: y, Dur: .7, Kind: 3})
		h.cmdMode, u.clk.ok = 0, false
		return
	}
	// 공격 이동
	if h.cmdMode == 1 && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && !over {
		wx, wy := r.ToWorld(mx, my)
		for _, e := range h.ownSel() {
			if e.T == EUnit {
				g.CmdAttackMove(e, wx, wy)
			}
		}
		h.cmdMode = 0
		g.FX = append(g.FX, &FX{X: wx, Y: wy, Dur: 0.5, Kind: 3})
		u.clk.ok = false
		return
	}
	// 수리 대상 고르기. 우클릭 문맥 명령과 같은 검사를 사용한다.
	if h.cmdMode == 4 && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && !over {
		if target := h.pick(mx, my); target != nil {
			for _, worker := range h.ownSel() {
				if g.CmdRepairSiege58(worker, target) {
					continue
				}
				if worker.IsVillager() && target.T == EBuilding && target.Owner == worker.Owner && target.Built && target.HP < target.St.HP {
					g.CmdBuild(worker, target)
				}
			}
		}
		h.cmdMode, u.clk.ok = 0, false
		return
	}
	// 주둔 대상 고르기 / 수송선 내릴 곳 고르기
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
	// 왼쪽: 선택
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && !over {
		h.dragging, h.dx0, h.dy0 = true, mx, my
		u.clk.ok = false
	}
	if h.dragging && !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		h.dragging = false
		if math.Abs(mx-h.dx0) < 6 && math.Abs(my-h.dy0) < 6 {
			e := h.pick(mx, my)
			if e != nil && h.clock-h.lastClk < 0.35 && h.lastClkID == e.ID && e.T == EUnit && e.Owner == g.Human {
				// 두 번 누르기: 화면 안의 같은 종류 모두
				h.clearSel()
				for _, o := range g.Ents {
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
			for _, e := range g.Ents {
				if e.Dead || e.T != EUnit || e.Owner != g.Human || cnt >= 60 || e.In != 0 {
					continue
				}
				sx, sy := r.ToScreen(e.X, e.Y, 0.3)
				if sx >= x0 && sx <= x1 && sy >= y0 && sy <= y1 {
					if e.IsHerd() {
						herds = append(herds, e)
						continue
					}
					e.Sel = true
					cnt++
				}
			}
			// 다른 유닛이 없을 때만 가축을 고른다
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
	// 오른쪽: 명령
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) && !over {
		wx, wy := r.ToWorld(mx, my)
		t := h.pick(mx, my)
		h.commandAt(wx, wy, t, shift)
	}
	// 명령 칸 단축키는 Draw에서 처리(u.keys)
}

// placeWallOrGate: 성벽은 눌러 끌었다 놓아 한 줄로, 성문은 R로 방향을 바꿔 놓는다.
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
	// 성문: R로 방향 바꾸기(명령 칸 단축키보다 먼저 가로챈다)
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

// gatePlace: 커서 칸을 가운데로 둔 성문 자리(밑에 성벽이 있으면 그 방향을 따른다)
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
	for _, e := range g.Ents {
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

// commandAt: 오른쪽 클릭 명령(문맥 명령)
func (h *HUD) commandAt(wx, wy float64, t *Ent, shift bool) {
	g := h.g
	sel := h.ownSel()
	if len(sel) == 0 {
		return
	}
	units := []*Ent{}
	for _, e := range sel {
		if e.T == EUnit && e.tacRet {
			continue // 퇴각 중인 분대는 도착할 때까지 명령을 받지 않는다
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
		if isSiegeTower(e) && t != nil && g.CmdCrossWall(e, t) {
			continue
		}
		// 수송선: 땅을 누르면 그 근처 물가에 내려 준다
		if len(e.Inside) > 0 && e.IsShip() && t == nil && !g.Map.Passable(int(wx), int(wy), true) {
			g.CmdUnload(e, wx, wy)
			continue
		}
		// Alt+오른쪽 클릭: 무조건 주둔
		if alt && t != nil && t.Owner == g.Human && g.CmdGarrison(e, t) {
			continue
		}
		if t != nil && t.IsHerd() && t.Owner == g.Human && e.IsVillager() {
			// 자기 양을 잡아 식량으로
			if c := g.slaughter(t); c != nil {
				g.CmdGather(e, c)
				t = c
				continue
			}
		}
		if t != nil && t.T == EUnit && t.Owner == g.Human && (isTransport60(t) || isSiegeTower(t) || isRam(t) && isFoot(e)) && !e.IsShip() && !g.canRepairSiege58(e, t) {
			if g.CmdGarrison(e, t) {
				continue
			}
		}
		if t != nil {
			switch {
			case e.IsTrader() && t.T == EBuilding && t.BK == tradeBld(e) && t.Owner >= 0:
				// 교역: 상대 시장(선착장)이면 교역 시작, 내 것이면 돌아올 곳으로 정한다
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
				case e.IsMonk() && t.NK == NRelic:
					e.Ord, e.Tgt, e.Path = OPickRelic, t.ID, nil
					done = true
				case e.IsMilitary() && (t.NK == NDeer || t.NK == NBoar):
					g.CmdAttack(e, t)
					done = true
				}
			case t.Owner >= 0 && g.canAimAt(g.Human, t):
				// 공격할 수 있는 대상에만 공격·개종 명령을 낸다.
				if e.IsMonk() && (t.T == EUnit || t.T == EBuilding) {
					e.Ord, e.Tgt, e.Path, e.ConvT = OConvert, t.ID, nil, 0
					done = true
				} else if e.St.Atk > 0 || len(e.St.Attacks) > 0 {
					g.CmdAttack(e, t)
					done = true
				}
				if done {
					h.markID, h.markT = t.ID, h.clock
				}
			case g.canRepairSiege58(e, t):
				done = g.CmdRepairSiege58(e, t)
			case t.T == EBuilding && t.Owner == g.Human && t.BK == BFishTrap && e.Fisher():
				// 고깃배: 짓던 것은 마저 짓고, 고갈된 것은 목재로 수리하고, 아니면 고기를 잡는다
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
				} else if e.IsMonk() && e.HasRelic && t.BK == BMonastery {
					e.Ord, e.Tgt, e.Path = ODeliverRelic, t.ID, nil
					done = true
				}
				// 군사 유닛은 성·탑·중심 회당·생산 건물에, 주민은 성·탑에 들어간다
				if !done && (!e.IsVillager() || t.BK == BTower || t.BK == BCastle) && g.CmdGarrison(e, t) {
					done = true
				}
			case t.T == EUnit && g.Allied(t.Owner, g.Human):
				if e.IsMonk() && t.HP < t.St.HP && t.ID != e.ID {
					e.Ord, e.Tgt = OHeal, t.ID
					done = true
				} else if e.IsVillager() && t.U.Cat == "siege" && t.HP < t.St.HP {
					// 공성 무기 수리(근사: 이동)
				}
			}
		}
		if !done {
			moved = append(moved, e)
		}
	}
	h.cmdSound(units)
	// 대형 이동(선택한 대형으로, 배와 땅 유닛은 따로)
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
			g.tacMove(land, wx, wy, h.formation) // 전술 전투: 방패벽·쐐기를 친 분대는 제 진형으로
		} else {
			g.CmdFormationMove(land, wx, wy, h.formation)
		}
		g.CmdFormationMove(sea, wx, wy, h.formation)
		g.FX = append(g.FX, &FX{X: wx, Y: wy, Dur: 0.5, Kind: 3})
	}
}

// ---- 그리기 ----

func (h *HUD) drawWorld(dst *ebiten.Image, u *UI) {
	r := h.r
	r.OX, r.OY, r.W, r.H = 0, 0, u.W, u.H
	h.baseS = math.Max(0.7, float64(u.H)/1080*1.3)
	r.S = h.baseS * h.zoom
	r.Draw(dst, h.g, u)
	h.drawTargetMarks(dst, u, false)
	if h.g.Tac != nil {
		h.drawTacLabels(dst, u)
	}
}

// attackTargets: 선택한 내 유닛이 공격하도록 지정된 대상(+방금 지정한 대상)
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

// drawTargetMarks: 공격 대상 표식. ground이면 발밑 테두리, 아니면 머리 위 빨간 화살표.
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

// drawGroundOverlay: 배치 미리보기·집결지·끌기 상자(지형 위, 개체 아래)
func (u *UI) drawGroundOverlay(dst *ebiten.Image, g *Game, r *Renderer) {
	h := &u.hud
	p := g.P[g.Human]
	if g.Tac != nil && h.g == g {
		h.drawTacGround(dst, r)
	}
	h.drawTargetMarks(dst, u, true)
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
			txt += Tf("  나무 %.0f", c.W*float64(n))
		}
		if c.S > 0 {
			txt += Tf("  석재 %.0f", c.S*float64(n))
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
	}
}

func (h *HUD) Draw(dst *ebiten.Image, u *UI) {
	g := h.g
	h.drawWorld(dst, u)
	// 끌기 상자
	if h.dragging {
		x0, x1 := math.Min(h.dx0, u.mx), math.Max(h.dx0, u.mx)
		y0, y1 := math.Min(h.dy0, u.my), math.Max(h.dy0, u.my)
		vector.StrokeRect(dst, float32(x0), float32(y0), float32(x1-x0), float32(y1-y0), 1.5, color.NRGBA{255, 255, 255, 220}, false)
		vector.FillRect(dst, float32(x0), float32(y0), float32(x1-x0), float32(y1-y0), color.NRGBA{255, 255, 255, 20}, false)
	}
	u.tipHas = false
	u.tooltip = u.tooltip[:0]
	tacIcons = g.Tac != nil
	// 언어 단추·목록 위 클릭은 아래 위젯보다 먼저 잡아 둔다
	lclk, lheld := langCapture(u, h.hudLangRect(u))
	// 팝업 창이 열려 있으면 아래 막대·명령 칸이 클릭과 단축키를 가로채지 않게 한다
	modal := h.civInfo || (g.Over && !h.overSeen) || h.statsOn || h.menuOn || h.diploOn
	var held click
	var heldKeys []ebiten.Key
	if modal {
		held, heldKeys = u.clk, append([]ebiten.Key(nil), u.keys...)
		u.clk.ok = false
		u.keys = u.keys[:0]
	}
	// 위 막대 단추는 창이 열려 있어도 누를 수 있다(결과 화면만 빼고): 같은 단추로 닫고 다른 단추로 바꾼다(topbar.go)
	top := topBarTakes(modal, g.Over && !h.overSeen, held, h.topRect(u))
	if top {
		u.clk = held
	}
	h.drawTop(dst, u)
	if top {
		if !u.clk.ok {
			held.ok = false // 위 막대 단추가 받았다
		}
		u.clk.ok = false
	}
	h.drawBottom(dst, u)
	if modal {
		u.clk, u.keys = held, heldKeys
		u.tooltip = u.tooltip[:0]
	}
	// 언어 고르기(위 막대 오른쪽 끝): 팝업이 열려 있어도 쓸 수 있다
	if lheld {
		u.clk = lclk
	}
	if h.app != nil {
		lb := h.hudLangRect(u)
		h.app.drawLangButton(dst, lb, true)
		defer h.app.drawLangList(dst, lb)
	}
	if g.S.Sandbox {
		r := rect{12 * u.Sc, 70 * u.Sc, 360 * u.Sc, 32 * u.Sc}
		if u.button(dst, r, Tf("지휘 진영: %s", g.P[g.Human].Name)+" [Tab]", true) {
			h.switchSandboxFaction()
		}
	}
	if g.Tac != nil {
		h.drawTacScore(dst, u)
		h.drawTacPanel(dst, u)
	}
	h.drawMessages(dst, u)
	if !modal && !h.chatOn {
		h.drawOperation(dst, u)
	}
	h.drawModInfo(dst, u)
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
		u.text(dst, T("채팅/치트: ")+string(h.chat)+cur, r.X+8*u.Sc, r.Y+6*u.Sc, 14, colText, alignLeft)
	}
	if g.Paused && shotScene != "seafight" {
		u.textB(dst, "일시 정지 (F3)", float64(u.W)/2, float64(u.H)*0.35, 30, colGold, alignCenter)
	}
	if h.cmdMode == 1 {
		u.text(dst, "공격 이동: 목표 지점을 클릭하세요", u.mx+16*u.Sc, u.my+12*u.Sc, 13, colText, alignLeft)
	}
	if h.civInfo {
		h.drawCivInfo(dst, u)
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
	realmsHudSurface(dst, tr, u.Sc, color.NRGBA{23, 45, 54, 250}, color.NRGBA{113, 165, 158, 255})
	x := 12 * u.Sc
	ic := 22 * u.Sc
	order := []int{1, 0, 2, 3}
	if g.Tac != nil {
		order = nil
		h.drawTacTop(dst, u, tr)
	}
	for _, k := range order {
		vector.FillRect(dst, float32(x-4*u.Sc), float32(tr.H-3*u.Sc), float32(68*u.Sc), float32(2*u.Sc), []color.NRGBA{{191, 125, 96, 255}, {117, 166, 143, 255}, {209, 172, 100, 255}, {144, 161, 174, 255}}[k], false)
		u.resIcon(dst, k, x, tr.Y+6*u.Sc, ic)
		u.textB(dst, itoa(int(p.Res[k])), x+ic+6*u.Sc, tr.Y+7*u.Sc, 15, colText, alignLeft)
		x += 108 * u.Sc
	}
	if g.Tac == nil {
		u.resIcon(dst, 4, x, tr.Y+6*u.Sc, ic)
		pc := colText
		if p.Pop >= p.PopCap && p.PopCap < p.PopMax {
			pc = colRed
		}
		u.textB(dst, fmt.Sprintf("%d/%d", p.Pop, p.PopCap), x+ic+6*u.Sc, tr.Y+7*u.Sc, 15, pc, alignLeft)
		x += 120 * u.Sc
		nv := g.count(g.Human, func(e *Ent) bool { return e.IsVillager() })
		vt := Tf("주민 %d", nv)
		u.text(dst, vt, x, tr.Y+8*u.Sc, 14, colTextDim, alignLeft)
	}
	// 오른쪽 단추. 자리는 topBtnLayout, 누르는 곳은 막대 높이 전체와 틈의 절반(topButton, topbar.go)
	for _, b := range h.topBtnLayout(u) {
		label := b.label
		if b.key == "speed" {
			label = Tf("속도 ×%.1f", h.app.speed)
		}
		if !h.topButton(dst, u, b.r, label) {
			continue
		}
		switch b.key {
		case "menu":
			h.topWindow(&h.menuOn)
		case "civ":
			h.topWindow(&h.civInfo)
		case "stats":
			h.topWindow(&h.statsOn)
		case "diplo":
			h.topWindow(&h.diploOn)
		case "obj":
			h.objOn = !h.objOn
		case "speed":
			sp := []float64{1, 1.5, 1.7, 2, 3}
			for i, s := range sp {
				if math.Abs(s-h.app.speed) < 0.01 {
					h.app.speed = sp[(i+1)%len(sp)]
					break
				}
			}
		}
	}
}

func (h *HUD) drawMapCaption(dst *ebiten.Image, u *UI, mm rect) {
	p := h.g.P[h.g.Human]
	age := p.AgeName(p.Age)
	if p.Age < 3 && p.Busy[ageTechs[clampi(p.Age, 0, 2)]] {
		age += " → " + p.AgeName(p.Age+1)
	}
	if h.g.Tac != nil {
		age = Tf("기술 %d단계", p.Age)
	}
	t := int(h.g.Time)
	clock := fmt.Sprintf("%02d:%02d:%02d", t/3600, t/60%60, t%60)
	cw, _ := u.measure(clock, 13, false)
	y := h.bottomRect(u).Y + h.bottomRect(u).H - 29*u.Sc
	u.textB(dst, age, mm.X, y, u.fitSize(age, math.Max(1, mm.W-cw-14*u.Sc), 14, true), color.NRGBA{182, 217, 202, 255}, alignLeft)
	u.text(dst, clock, mm.X+mm.W, y, 13, colTextDim, alignRight)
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
	// 점수(플레이어별 색)
	for _, p := range h.g.P {
		st := ""
		if p.Defeated {
			st = " (패배)"
		}
		u.text(dst, fmt.Sprintf("%s · %s%s", T(p.Name), TCiv(p.Civ.Name), T(st)), float64(u.W)-16*u.Sc, y, 13, rgba(p.Color.Mix(RGB{1, 1, 1}, 0.25), 255), alignRight)
		y += 19 * u.Sc
	}
}

func (h *HUD) drawObjectives(dst *ebiten.Image, u *UI) {
	r := h.objRect(u)
	u.panel(dst, r)
	m := h.g.S.Campaign
	title := T(m.Campaign) + " — " + T(m.Title)
	u.textB(dst, title, r.X+14*u.Sc, r.Y+10*u.Sc, u.fitSize(title, r.W-28*u.Sc, 15, true), colGold, alignLeft)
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
	for _, c := range m.choicesRagnar59(h.g) {
		if u.button(dst, rect{r.X + 12*u.Sc, y, r.W - 24*u.Sc, 27 * u.Sc}, c.Text, c.OK) {
			m.chooseRagnar59(h.g, c.ID)
		}
		y += 30 * u.Sc
	}
}

func (h *HUD) drawBottom(dst *ebiten.Image, u *UI) {
	g := h.g
	br := h.bottomRect(u)
	realmsHudSurface(dst, br, u.Sc, color.NRGBA{20, 37, 45, 248}, color.NRGBA{109, 154, 148, 255})
	// 명령 칸
	gr := h.gridRect(u)
	realmsHudSurface(dst, rect{gr.X - 4*u.Sc, gr.Y - 4*u.Sc, gr.W + 8*u.Sc, gr.H + 8*u.Sc}, u.Sc, color.NRGBA{29, 51, 58, 255}, color.NRGBA{80, 125, 126, 255})
	cmds := h.commands(u)
	cell := math.Min(56*u.Sc, (gr.W-4*u.Sc)/5)
	// 버튼이 15칸을 넘으면 줄을 늘려 다음 줄로 밀어낸다(칸은 작아진다)
	maxPos := 14
	for _, c := range cmds {
		maxPos = max(maxPos, c.Pos)
	}
	rows := (maxPos + 5) / 5
	if rows > 3 {
		cell = math.Min(cell, (3*(56+1)*u.Sc-float64(rows)*u.Sc)/float64(rows))
	}
	for i := 0; i < rows*5; i++ {
		x := gr.X + float64(i%5)*(cell+1*u.Sc)
		y := gr.Y + float64(i/5)*(cell+1*u.Sc)
		vector.FillRect(dst, float32(x), float32(y), float32(cell), float32(cell), color.NRGBA{20, 39, 46, 255}, false)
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
			u.tooltip = append(u.tooltip, c.More...)
			if c.Why != "" {
				u.tooltip = append(u.tooltip, "※ "+c.Why)
			}
			u.tipCost, u.tipHas = c.Cost, true
		}
	}
	// 정보
	ir := h.infoRect(u)
	realmsHudSurface(dst, ir, u.Sc, color.NRGBA{29, 51, 58, 255}, color.NRGBA{80, 125, 126, 255})
	h.drawInfo(dst, u, ir)
	// 미니맵
	mm := h.miniRect(u)
	realmsHudSurface(dst, rect{mm.X - 6*u.Sc, mm.Y - 6*u.Sc, mm.W + 12*u.Sc, mm.H + 12*u.Sc}, u.Sc, color.NRGBA{29, 51, 58, 255}, color.NRGBA{80, 125, 126, 255})
	h.r.DrawMinimap(dst, g, mm.X, mm.Y, mm.W, mm.H)
	if g.Tac != nil {
		h.drawTacMinimap(dst, u, mm)
	}
	h.drawMapCaption(dst, u, mm)
	// 노는 주민 버튼
	idle := g.count(g.Human, func(e *Ent) bool { return e.T == EUnit && (e.IsVillager() || e.Fisher()) && e.Ord == OIdle })
	ib := rect{mm.X + mm.W + 8*u.Sc, br.Y + br.H - 58*u.Sc, 38 * u.Sc, 38 * u.Sc}
	icon := u.unitIcon(83, g.P[g.Human].Civ, g.P[g.Human].ColorIdx, 64)
	if g.Tac != nil {
		// 전술 전투에는 주민이 없다
	} else if u.iconButton(dst, ib, icon, "", "", true, itoa(idle)) {
		h.cycleIdle(true)
	}
	if g.Tac == nil && u.hover(ib) {
		u.tooltip = append(u.tooltip[:0], "노는 주민 선택 (.)")
	}
	// 남은 키 입력 버리기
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

// ---- 명령 목록 ----

func (h *HUD) commands(u *UI) []Cmd {
	g := h.g
	p := g.P[g.Human]
	sel := h.ownSel()
	if len(sel) == 0 {
		return nil
	}
	e := sel[0]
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
				add(Cmd{Name: "수리", Label: "수리", OK: true, Pos: 2, Desc: "주민을 선택한 뒤 손상된 아군 공성 유닛을 오른쪽 클릭하면 수리합니다. 수리에는 자원이 소모됩니다.", Do: func() { h.cmdMode = 4 }})
				add(Cmd{Name: "경제 건물 짓기", Icon: u.bldIcon(BHouse, p.Civ, p.ColorIdx, p.Age, icon), OK: true, Pos: 0, Do: func() { h.page = 1 }})
				add(Cmd{Name: "군사 건물 짓기", Icon: u.bldIcon(BBarracks, p.Civ, p.ColorIdx, p.Age, icon), OK: true, Pos: 1, Do: func() { h.page = 2 }})
			case 1, 2:
				menu := ecoBuildMenu
				if h.page == 2 {
					menu = milBuildMenu
				}
				pos := 0
				for _, k := range menu {
					if k == BFarm {
						k = farmKindOf(p) // 요나라는 경작지 자리에 목장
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
						desc = Tf("대기념물: %s. %s", p.Civ.Wonder.Name, desc)
					}
					add(Cmd{Name: bldNameFor(p, k), Icon: u.bldIcon(k, p.Civ, p.ColorIdx, p.Age, icon), Cost: c, OK: ok, Why: why, Desc: desc, Pos: pos, Do: func() { h.placing = k }})
					pos++
				}
				add(Cmd{Name: "뒤로", Label: "뒤로", OK: true, Pos: 14, Do: func() { h.page = 0 }})
				return out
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
				Desc: Tf("물 위에 어살을 짓습니다. 식량 %.0f을 낸 뒤 고갈되며, 목재 100으로 수리하면 다시 씁니다. (선착장 필요)", trapFood),
				Do:   func() { h.placing = k }})
		}
		if e.St.Atk > 0 || len(e.St.Attacks) > 0 {
			add(Cmd{Name: "공격 이동", Label: "공격 이동", OK: true, Pos: 5, Desc: "가는 길에 만나는 적을 공격합니다.", Do: func() { h.cmdMode = 1 }})
		}
		if groundSiege58(e) {
			add(Cmd{Name: "지면 공격", Label: "지면 공격", OK: true, Pos: 3, Desc: "지점을 선택하면 반복 사격합니다. 1회 명중하면 타격 범위의 나무가 그루터기로 바뀌며, 그 자리는 이동과 건설이 가능합니다.", Do: func() { h.cmdMode = 5 }})
		}
		add(Cmd{Name: "정지", Label: "정지", OK: true, Pos: 6, Do: func() {
			for _, s := range h.ownSel() {
				if s.T == EUnit {
					s.Ord, s.Path, s.Tgt = OIdle, nil, 0
				}
			}
		}})
		// 제자리 지키기 / 추격 허용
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
		// 대형: 군사 유닛을 둘 이상 골랐을 때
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
		if unitID57(e, 1751, 1753) {
			name := "방패 방어 모드"
			if e.ShieldMode57 {
				name = "공격 모드"
			}
			add(Cmd{Name: name, Label: name, OK: true, Pos: 8, Desc: "방어 모드: 근접·원거리 방어 +10, 공격 불가, 대열 최선두. 전환 후 공격 대기시간 1.5초.", Do: func() {
				defend := !e.ShieldMode57
				for _, s := range h.ownSel() {
					g.switchShield57(s, defend)
				}
			}})
		}
		if _, ok := rathaPair[e.U.ID]; ok {
			name, desc := "원거리 모드", "활을 쏘는 원거리 모드로 바꿉니다(바꾸는 동안 1.5초 쉼)."
			if e.U.Int == "pala_royal_guard_chariot_2" || e.U.Int == "pala_royal_guard_chariot_v_2" {
				name, desc = "근접 모드", "창으로 싸우는 근접 모드로 바꿉니다(바꾸는 동안 1.5초 쉼)."
			}
			add(Cmd{Name: name, Label: name, OK: true, Pos: 8, Desc: desc, Do: func() {
				to := e.U.Int == "pala_royal_guard_chariot" || e.U.Int == "pala_royal_guard_chariot_v" // 고른 첫 유닛의 반대 모드로 모두 맞춘다
				for _, s := range h.ownSel() {
					if _, ok := rathaPair[s.U.ID]; ok && (s.U.Int == "pala_royal_guard_chariot" || s.U.Int == "pala_royal_guard_chariot_v") == to {
						g.switchRatha(s)
					}
				}
			}})
		}
		if g.Tac != nil {
			h.tacUnitCmds(add)
		} else if !e.IsShip() && !e.IsHerd() {
			add(Cmd{Name: "주둔", Label: "주둔", OK: true, Pos: 9, Desc: "건물·수송선·충차를 눌러 안으로 들여보냅니다. 걸어 다니는 유닛은 주둔할 수 있는 건물 어디에나 들어갑니다. (Alt+오른쪽 클릭도 가능)", Do: func() { h.cmdMode = 2 }})
		}
		if len(e.Inside) > 0 && (isRam(e) || isSiegeTower(e)) {
			add(Cmd{Name: "내리기", Label: "내리기", OK: true, Pos: 8, Desc: Tf("태운 유닛 %d기를 그 자리에 내립니다.", len(e.Inside)), Do: func() {
				for _, s := range h.ownSel() {
					if isRam(s) || isSiegeTower(s) {
						g.eject(s, 0)
					}
				}
			}})
		} else if len(e.Inside) > 0 {
			add(Cmd{Name: "내리기", Label: "내리기", OK: true, Pos: 8, Desc: Tf("태운 유닛 %d기를 내릴 곳을 누르세요.", len(e.Inside)), Do: func() { h.cmdMode = 3 }})
		}
		if e.IsMonk() && e.HasRelic {
			add(Cmd{Name: "유물 내려놓기", Label: "유물 놓기", OK: true, Pos: 8, Do: func() {
				for _, s := range h.ownSel() {
					if s.HasRelic {
						s.HasRelic = false
						g.AddNature(NRelic, int(s.X), int(s.Y), 0)
					}
				}
			}})
		}
		add(del)
	case EBuilding:
		b := e
		if !b.Built {
			add(del)
			return out
		}
		if b.BK == BFishTrap && b.Owner == g.Human {
			add(Cmd{Name: "수리", Label: "수리", Cost: p.BldCost(BFishTrap), OK: b.FoodLeft <= 0 && p.CanAfford(p.BldCost(BFishTrap)), Pos: 0,
				Why:  ternS(b.FoodLeft > 0, "아직 고갈되지 않음", "자원 부족"),
				Desc: "고갈된 어살을 목재로 다시 짓기 시작합니다. 가까운 고깃배가 마저 짓고 고기를 잡습니다.", Do: func() {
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
			add(Cmd{Name: label, Label: label, OK: true, Pos: 1, Desc: "켜 두면 고갈될 때 목재가 있으면 바로 수리합니다. (선착장의 '자동 재건설'이 켜져 있으면 모든 장치가 저절로 수리됩니다)", Do: func() {
				for _, s := range h.ownSel() {
					if s.BK == BFishTrap {
						s.AutoRe = !b.AutoRe
					}
				}
			}})
			add(del)
			return out
		}
		// 생산
		pos := 0
		pk := tacProdKind(p, b)
		for _, l := range LinesFor(p.Civ) {
			if !lineAtB(p.Civ, l, pk) || g.Tac != nil && !tacLineOK(l) {
				continue
			}
			t := p.Tier[l.Key]
			age, at := productionAge551(p.Civ, l, t, pk)
			if g.Tac != nil && l.Hero {
				age = 0
			}
			if p.RagnarChapter59 == 1 && l.Tiers[t][0] == 250 && b.BK == BDock {
				age, at = 1, true
			}
			if !at || p.Age < age {
				continue
			}
			uid := p.LineUnit(l)
			un := GD.Units[uid]
			hero := l.Hero
			ok, why := true, ""
			if ready, reason := productionReady551(p, l, t, pk); !ready {
				ok, why = false, reason
			}
			c := p.UnitCost(un)
			if !p.CanAfford(c) {
				why = "자원 부족"
			}
			if hero && g.heroPresent58(p.ID, uid) {
				ok, why = false, "영웅은 하나만"
			}
			if p.Pop >= p.PopCap && !hero && un.Cat != "herdable" {
				why = "인구 한도: 집을 더 지으세요"
			}
			cname, cdesc := serviceName(p.Civ, un), g.commanderDesc(p.Civ, uid, unitDescForArms(p.Civ, un))
			if g.Tac != nil {
				if hero {
					cname, cdesc = Tf("%s 소환", cname), "지휘관은 한 명뿐입니다. 쓰러지면 본부에서 다시 부를 수 있습니다."
				} else {
					cname = Tf("%s 분대 (%d명)", cname, tacSquadSize(un))
					if g.tacSquadCount(p.ID)+g.tacQueued(p.ID) >= g.tacSquadCap(p) {
						ok, why = false, "분대 한도에 도달했습니다"
					}
				}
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
			add(Cmd{Name: cname, Icon: u.unitIcon(uid, p.Civ, p.ColorIdx, icon), Cost: c, OK: ok, Why: why, Badge: badge, Desc: cdesc, More: g.commanderTipLines(p.Civ, uid), Pos: pos, Do: func() {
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
		// 성문 잠금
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
		// 주둔: 내보내기, 마을 종
		if len(b.Inside) > 0 {
			add(Cmd{Name: "모두 내보내기", Label: "내보내기", OK: true, Pos: 13, Desc: Tf("주둔한 유닛 %d기를 밖으로 내보냅니다.", len(b.Inside)), Do: func() { g.eject(b, 0) }})
		}
		if g.Tac != nil {
			h.tacHQCmds(u, b, add)
		}
		if b.BK == BTownCenter && g.Tac == nil {
			inside := 0
			for _, x := range g.Ents {
				if !x.Dead && x.Owner == g.Human && x.IsVillager() && x.In != 0 {
					inside++
				}
			}
			if inside > 0 {
				add(Cmd{Name: "다시 일하러", Label: "다시 일하러", OK: true, Pos: 12, Desc: "대피한 주민을 모두 내보내 하던 일로 돌려보냅니다.", Do: func() { g.allClear(g.Human) }})
			} else {
				add(Cmd{Name: "마을 종", Label: "마을 종", OK: true, Pos: 12, Desc: "주변 주민을 가까운 중심 회당·성·탑으로 대피시킵니다. 주둔한 주민 수만큼 화살이 늘어납니다.", Do: func() {
					n := g.townBell(b)
					g.msg(Tf("마을 종: 주민 %d명 대피", n), hexc(0xf0d070))
				}})
			}
		}
		// 연구
		for _, o := range g.TechOptions(p, b) {
			o := o
			name := o.Name
			var ic *ebiten.Image
			if o.ID < 0 {
				ic = u.unitIcon(-o.ID, p.Civ, p.ColorIdx, icon)
			} else {
				ic = u.techIcon(o.ID, b.BK, icon)
			}
			why := o.Why
			if o.OK && !p.CanAfford(o.Cost) {
				why = "자원 부족"
			}
			add(Cmd{Name: name, Icon: ic, Cost: o.Cost, OK: o.OK, Why: why, Desc: o.Desc, Pos: -1, Do: func() {
				if !g.CmdResearch(p, b, o) {
					g.msg("자원이 부족합니다.", hexc(0xff9070))
				}
			}})
		}
		if b.BK == BMill || b.BK == BDock {
			// 자동 재건설 토글(플레이어 전체에 적용)
			mill := b.BK == BMill
			on := ternB(mill, !p.NoFarmRe, !p.NoTrapRe)
			what := ternS(mill, "경작지", "어살")
			cost := ternS(mill, "목재 60", "목재 100")
			label := ternS(on, "▶자동 재건설", "자동 재건설 꺼짐")
			add(Cmd{Name: what + " 자동 재건설: " + ternS(on, "켜짐", "꺼짐"), Label: label, OK: true, Pos: 13,
				Desc: Tf("켜 두면 %s이(가) 고갈될 때 %s를 들여 저절로 다시 짓습니다. 누를 때마다 켜고 끕니다.", what, cost), Do: func() {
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
				add(Cmd{Name: resNames[r] + " 100 사기", Label: resNames[r] + " 사기", Cost: Cost{G: math.Round(p.Price[r] * (1 + marketFee(p)))}, OK: true, Pos: 10 + i,
					Do: func() { p.MarketBuy(r) }})
				add(Cmd{Name: resNames[r] + " 100 팔기", Label: resNames[r] + " 팔기", Desc: Tf("금 %d을 받습니다.", int(p.Price[r]*(1-marketFee(p)))), OK: p.Res[r] >= 100, Pos: 5 + i + 0,
					Do: func() { p.MarketSell(r) }})
			}
		}
		if h.productionSelection != b.ID {
			h.productionPage = 0
			h.productionSelection = b.ID
		}
		out = h.pageCmds(out, del)
		if b.TacRole == tacRoleHQ {
			// 본부는 스스로 없앨 수 없다
			keep := out[:0]
			for _, c := range out {
				if c.Name != del.Name {
					keep = append(keep, c)
				}
			}
			out = keep
		}
	}
	return out
}

// pageCmds: 버튼 자리가 겹치거나 비었으면(-1) 빈칸에 넣고, 14칸(삭제 제외)이 다 차면 다음 줄(15번 칸부터)로 밀어낸다.
func (h *HUD) pageCmds(out []Cmd, del Cmd) []Cmd {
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
	fits := len(fixed) <= 14
	for _, c := range fixed {
		if c.Pos > 13 {
			fits = false
			break
		}
	}
	if fits {
		h.productionPage = 0
		return append(fixed, del)
	}
	if len(fixed) <= 14 {
		for i := range fixed {
			fixed[i].Pos = i
		}
		h.productionPage = 0
		return append(fixed, del)
	}
	sort.SliceStable(fixed, func(i, j int) bool { return fixed[i].Pos < fixed[j].Pos })
	const count = 13
	pages := (len(fixed) + count - 1) / count
	if h.productionPage >= pages {
		h.productionPage = 0
	}
	start := h.productionPage * count
	visible := fixed[start:min(start+count, len(fixed))]
	for i := range visible {
		visible[i].Pos = i
	}
	label := itoa(h.productionPage+1) + " / " + itoa(pages) + " ›"
	return append(visible, Cmd{Name: label, Label: label, Pos: 13, OK: true, Do: func() { h.productionPage = (h.productionPage + 1) % pages }}, del)
}

func shortName(s string) string {
	s = strings.TrimSuffix(s, "(으)로 발전")
	return s
}

// ---- 정보 칸 ----

func (h *HUD) drawInfo(dst *ebiten.Image, u *UI, ir rect) {
	g := h.g
	if len(h.sel) == 0 {
		u.text(dst, TCiv(g.P[g.Human].Civ.Name)+" — "+T(modeName(g.S.Mode)), ir.X+14*u.Sc, ir.Y+12*u.Sc, 14, colTextDim, alignLeft)
		if g.Tac != nil {
			u.text(dst, "왼쪽 클릭: 분대 선택 · 오른쪽 클릭: 명령 · H: 본부 · T: 퇴각 · G: 보충", ir.X+14*u.Sc, ir.Y+40*u.Sc, 12, colTextDim, alignLeft)
		} else {
			u.text(dst, "왼쪽 클릭: 선택 · 오른쪽 클릭: 명령 · H: 중심 회당 · .: 노는 주민", ir.X+14*u.Sc, ir.Y+40*u.Sc, 12, colTextDim, alignLeft)
		}
		u.text(dst, "Enter: 채팅/치트 · F1: 문명 정보 · F3: 일시 정지 · F5: 저장 · F10: 메뉴", ir.X+14*u.Sc, ir.Y+62*u.Sc, 12, colTextDim, alignLeft)
		return
	}
	if len(h.sel) > 1 {
		cell := 40 * u.Sc
		cols := int((ir.W - 16*u.Sc) / (cell + 2*u.Sc))
		head := 0.0
		if g.Tac != nil {
			head = h.drawTacInfo(dst, u, ir)
		}
		for i, e := range h.sel {
			if i >= cols*4 || head > 0 && i >= cols*3 {
				break
			}
			x := ir.X + 8*u.Sc + float64(i%cols)*(cell+2*u.Sc)
			y := ir.Y + 8*u.Sc + head + float64(i/cols)*(cell+6*u.Sc)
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
			if e.T == EUnit && e.HasRelic {
				// 유물을 든 성직자: 칸 오른쪽 위 금빛 상자
				vector.FillRect(dst, float32(x+cell-11*u.Sc), float32(y+2*u.Sc), float32(9*u.Sc), float32(7*u.Sc), color.NRGBA{20, 14, 8, 230}, false)
				vector.FillRect(dst, float32(x+cell-10*u.Sc), float32(y+3*u.Sc), float32(7*u.Sc), float32(5*u.Sc), color.NRGBA{235, 195, 70, 255}, false)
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
		ic = u.natIcon(realmNatureKey(u.r.realmTerrain(g), e, 0, 0), 128)
	}
	if e.Owner >= 0 {
		owner = T(g.P[e.Owner].Name) + " (" + TCiv(g.P[e.Owner].Civ.Name) + ")"
	}
	// 초상화를 누르면 그 유닛(건물)이 있는 곳으로 화면을 옮긴다(주둔 중이면 들어 있는 건물로)
	pr := rect{ir.X + 10*u.Sc, ir.Y + 10*u.Sc, pic, pic}
	if u.iconButton(dst, pr, ic, "", "", true, "") {
		at := e
		if host := g.E(e.In); host != nil {
			at = host
		}
		if at.T == EBuilding {
			h.r.CenterOn(at.CX(), at.CY())
		} else {
			h.r.CenterOn(at.X, at.Y)
		}
	}
	if u.hover(pr) && e.T != ENature {
		u.tooltip = append(u.tooltip[:0], "눌러서 화면을 이 위치로 옮기기")
	}
	tx := ir.X + pic + 24*u.Sc
	u.textB(dst, e.Name(), tx, ir.Y+10*u.Sc, 17, colGold, alignLeft)
	u.text(dst, owner, tx, ir.Y+36*u.Sc, 13, colTextDim, alignLeft)
	if e.T == EUnit && modRT != nil {
		ow, _ := u.measure(owner, 13, false)
		drawModAbilities(dst, u, e.U, tx+ow+14*u.Sc, ir.Y+36*u.Sc)
	}
	if e.T == EUnit && e.HasRelic {
		// 유물 운반 중 표시(초상화 위 금빛 띠)
		vector.FillRect(dst, float32(pr.X), float32(pr.Y+pr.H-16*u.Sc), float32(pr.W), float32(16*u.Sc), color.NRGBA{40, 30, 10, 220}, false)
		u.text(dst, "유물 운반 중", pr.X+pr.W/2, pr.Y+pr.H-15*u.Sc, 11, colGold, alignCenter)
	}
	y := ir.Y + 60*u.Sc
	if e.St != nil && e.T != ENature {
		w := 160 * u.Sc
		vector.FillRect(dst, float32(tx), float32(y), float32(w), float32(10*u.Sc), color.NRGBA{60, 10, 10, 255}, false)
		vector.FillRect(dst, float32(tx), float32(y), float32(w*clamp01(e.HP/e.St.HP)), float32(10*u.Sc), colGreen, false)
		u.text(dst, fmt.Sprintf("%d/%d", int(math.Ceil(e.HP)), int(e.St.HP)), tx+w+8*u.Sc, y-4*u.Sc, 13, colText, alignLeft)
		y += 22 * u.Sc
		st := e.St
		stats := ""
		arrows, extra := 0, 0
		if e.T == EBuilding && e.Owner >= 0 && st.Atk > 0 && e.BK != BBombard {
			// 화살을 쏘는 건물: 주둔한 보병·궁수·주민 하나마다 화살이 하나 는다
			arrows, extra = g.baseArrows(e), g.garrisonedArrows(e)
		}
		if st.Atk > 0 {
			if extra > 0 {
				stats += Tf("공격 %.0f (+%.0f)   ", st.Atk*float64(arrows), st.Atk*float64(extra))
			} else if arrows > 1 {
				stats += Tf("공격 %.0f   ", st.Atk*float64(arrows))
			} else {
				stats += Tf("공격 %.0f   ", st.Atk)
			}
		}
		stats += Tf("방어 %.0f/%.0f", st.MA, st.PA)
		if st.Rng >= 1.5 {
			stats += Tf("   사거리 %.0f", st.Rng)
		}
		if arrows > 0 {
			stats += Tf("   화살 %d (+%d)", arrows, extra)
		}
		u.text(dst, stats, tx, y, 13, colText, alignLeft)
		y += 22 * u.Sc
		if line := g.commandInfoLine(e); line != "" { // 지휘 효과(commander_aura.go)
			u.text(dst, line, tx, y, 12, colGold, alignLeft)
			y += 20 * u.Sc
		}
	}
	// 주둔한 유닛(오른쪽 칸): 누르면 하나씩 내보낸다
	if gc := g.garrisonCap(e); gc > 0 && e.Owner == g.Human {
		gx := ir.X + ir.W*0.56
		u.text(dst, Tf("주둔 %d/%d", len(e.Inside), gc), gx, ir.Y+10*u.Sc, 13, colTextDim, alignLeft)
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
			if u.iconButton(dst, r, u.unitIcon(in.U.ID, g.P[in.Owner].Civ, g.P[in.Owner].ColorIdx, 64), "", "", true, "") {
				g.eject(e, id)
				return
			}
			if u.hover(r) {
				u.tooltip = append(u.tooltip[:0], Tf("%s — 눌러서 내보내기", in.Name()))
			}
		}
	}
	switch e.T {
	case EUnit:
		if e.IsVillager() || e.Fisher() {
			job := map[Order]string{OIdle: "노는 중", OMove: "이동 중", OGather: "채집 중", OReturn: "운반 중", OBuild: "건설 중", ORepair: "수리 중", OAttackGround: "지면 공격"}[e.Ord]
			if e.Ord == OGather {
				job = resNames[e.Task] + " 채집 중"
			}
			u.text(dst, Tf("%s · 운반 %s %.0f", job, resNames[e.CarryK], e.Carry), tx, y, 13, colTextDim, alignLeft)
		} else if e.IsTrader() {
			home, away := g.E(e.THome), g.E(e.TAway)
			if e.Ord == OTrade && home != nil && away != nil {
				who := g.P[away.Owner].Name
				u.text(dst, Tf("교역 중: %s의 %s ↔ 내 %s", who, away.BK.Name(), home.BK.Name()), tx, y, 13, colText, alignLeft)
				y += 18 * u.Sc
				u.text(dst, Tf("한 번에 금 %.0f · 지금 싣고 있는 금 %.0f", g.tradeGold(home, away), e.Carry), tx, y, 13, colGold, alignLeft)
			} else {
				u.text(dst, Tf("다른 플레이어(적 포함)의 %s을(를) 오른쪽 클릭하면 교역합니다.", tradeBld(e).Name()), tx, y, 12, colTextDim, alignLeft)
			}
			y += 18 * u.Sc
			u.text(dst, Tf("교역으로 번 금(누적) %.0f", g.P[e.Owner].TradeGold), tx, y, 12, colTextDim, alignLeft)
		} else if e.U.Desc != "" {
			for i, l := range u.wrap(unitDescForArms(g.P[e.Owner].Civ, e.U), ir.X+ir.W-tx-10*u.Sc, 12) {
				if i >= 3 {
					break
				}
				u.text(dst, l, tx, y, 12, colTextDim, alignLeft)
				y += 18 * u.Sc
			}
		}
	case EBuilding:
		if !e.Built {
			u.text(dst, Tf("건설 %d%%", int(e.Progress*100)), tx, y, 13, colText, alignLeft)
		}
		if e.BK == BFarm {
			u.text(dst, Tf("남은 식량 %.0f", e.FoodLeft), tx, y, 13, colText, alignLeft)
		}
		if e.BK == BPasture {
			u.text(dst, Tf("가축 %d마리 · 남은 식량 %.0f · 목동 %d/2", pastureAnimals(e), e.FoodLeft, g.fieldWorking(e, nil)), tx, y, 13, colText, alignLeft)
		}
		if e.BK == BFishTrap && e.Built {
			if e.FoodLeft <= 0 {
				u.text(dst, "고갈됨 — 고깃배로 수리(목재 100)", tx, y, 13, color.NRGBA{224, 176, 96, 255}, alignLeft)
			} else {
				u.text(dst, Tf("남은 식량 %.0f / %.0f", e.FoodLeft, trapFood), tx, y, 13, colText, alignLeft)
			}
		}
		if e.BK == BMonastery && len(e.Garrison) > 0 {
			u.text(dst, Tf("보관한 유물 %d", len(e.Garrison)), tx, y, 13, colText, alignLeft)
		}
		if e.BK == BWonder && e.Owner >= 0 && e.Built {
			p := g.P[e.Owner]
			u.text(dst, p.Civ.Wonder.Name, tx, y, 13, colGold, alignLeft)
		}
		// 생산 대기열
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
			u.text(dst, Tf("남은 %s %.0f", resNames[e.ResK], e.Amount), tx, y, 13, colText, alignLeft)
		}
		if e.NK == NRelic {
			u.text(dst, "성직자가 수도원으로 옮기면 금이 들어옵니다.", tx, y, 13, colTextDim, alignLeft)
		}
	}
}

// ---- 창 ----

func (h *HUD) centerPanel(dst *ebiten.Image, u *UI, w, hh float64) rect {
	vector.FillRect(dst, 0, 0, float32(u.W), float32(u.H), color.NRGBA{0, 0, 0, 120}, false)
	r := rect{(float64(u.W) - w*u.Sc) / 2, (float64(u.H) - hh*u.Sc) / 2, w * u.Sc, hh * u.Sc}
	u.panel(dst, r)
	return r
}

func (h *HUD) drawMenu(dst *ebiten.Image, u *UI) {
	hasGuide := h.g.S.Campaign != nil && len(h.g.S.Campaign.Guide) > 0
	r := h.centerPanel(dst, u, 360, ternF(hasGuide, 538, 486))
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
		h.g.msg(Tf("저장 실패: %s", err.Error()), hexc(0xff9070))
		return
	}
	h.g.msg(Tf("게임을 저장했습니다: %s", name), hexc(0xa0e0ff))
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
	if g.S.Campaign != nil && c != colRed && g.S.Campaign.nextIndex19() >= 0 {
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

// ---- 외교 ----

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
	note := "같은 팀은 바꿀 수 없습니다. 중립인 상대는 자동으로 공격하지 않습니다. 공물 수수료는 주화·은행업 연구로 줄일 수 있습니다."
	if locked {
		note = "이 게임에서는 외교 관계가 고정되어 있습니다."
	}
	u.text(dst, note, r.X+110*u.Sc, r.Y+24*u.Sc, 13, colTextDim, alignLeft)
	if u.button(dst, rect{r.X + r.W - 130*u.Sc, r.Y + 12*u.Sc, 110 * u.Sc, 34 * u.Sc}, "닫기", true) {
		h.diploOn = false
		return
	}
	cols := []float64{24, 230, 380, 470, 760, 880, 960}
	hy := r.Y + 66*u.Sc
	for i, t := range []string{"플레이어", "문명", "팀", "나의 태도", "상대의 태도", "상태", "공물 (100씩)"} {
		u.text(dst, t, r.X+cols[i]*u.Sc, hy, 13, colTextDim, alignLeft)
	}
	y := hy + 30*u.Sc
	for _, p := range g.P {
		rowR := rect{r.X + 16*u.Sc, y - 6*u.Sc, r.W - 32*u.Sc, 50 * u.Sc}
		if p.ID == g.Human {
			vector.FillRect(dst, float32(rowR.X), float32(rowR.Y), float32(rowR.W), float32(rowR.H), color.NRGBA{255, 230, 160, 18}, false)
		}
		vector.FillRect(dst, float32(r.X+cols[0]*u.Sc), float32(y+4*u.Sc), float32(16*u.Sc), float32(16*u.Sc), rgba(p.Color, 255), false)
		name := T(p.Name)
		if p.ID == g.Human {
			name += T(" (나)")
		}
		u.textB(dst, u.clip(name, 175*u.Sc, 15, true), r.X+(cols[0]+24)*u.Sc, y+2*u.Sc, 15, colText, alignLeft)
		u.text(dst, TCiv(p.Civ.Name), r.X+cols[1]*u.Sc, y+3*u.Sc, 14, colText, alignLeft)
		team := "-"
		if p.Team > 0 {
			team = Tf("팀 %d", p.Team)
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
		// 나의 태도: 같은 팀이거나 고정된 게임이면 바꿀 수 없다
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
				g.msg(Tf("%s에 대한 태도를 '%s'(으)로 바꿨습니다.", p.Name, stanceNames[st]), hexc(0xe0d090))
			}
			bx += 94 * u.Sc
		}
		theirs := p.Diplomacy[g.Human]
		u.textB(dst, stanceNames[theirs], r.X+cols[4]*u.Sc, y+3*u.Sc, 15, stanceColor(theirs), alignLeft)
		// 공물
		tx := r.X + cols[6]*u.Sc
		for k := 0; k < 4; k++ {
			br := rect{tx, y - 2*u.Sc, 32 * u.Sc, 32 * u.Sc}
			ok := !p.Defeated && me.Res[k] >= tributeCost(me)
			if u.button(dst, br, "", ok) && ok {
				me.Res[k] -= tributeCost(me)
				p.Res[k] += 100
				g.msg(Tf("%s에게 %s 100을 보냈습니다.", p.Name, resNames[k]), hexc(0xe0d090))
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
	t := int(g.Time)
	u.text(dst, Tf("게임 시간 %02d:%02d:%02d · %s · %s", t/3600, t/60%60, t%60, modeName(g.S.Mode), mapName(g.S.MapType)), r.X+120*u.Sc, r.Y+22*u.Sc, 13, colTextDim, alignLeft)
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
			{"시대", func(p *Player) string { return p.AgeName(p.Age) }},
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
			{"나무", func(p *Player) string { return num(p.Gathered[1]) }},
			{"금", func(p *Player) string { return num(p.Gathered[2]) }},
			{"석재", func(p *Player) string { return num(p.Gathered[3]) }},
			{"주민", func(p *Player) string { return itoa(g.count(p.ID, func(e *Ent) bool { return e.IsVillager() })) }},
			{"인구", func(p *Player) string { return fmt.Sprintf("%d/%d", p.Pop, p.PopCap) }},
		}
	case 3:
		cols = []col{
			{"연구한 기술", func(p *Player) string { return itoa(p.TechCount) }},
			{"도시 성장기", func(p *Player) string { return ageAt(p, 1) }},
			{"연맹기", func(p *Player) string { return ageAt(p, 2) }},
			{"통치 개혁기", func(p *Player) string { return ageAt(p, 3) }},
			{"지은 건물", func(p *Player) string { return itoa(p.Built) }},
		}
	case 4:
		cols = []col{
			{"유물", func(p *Player) string {
				n := 0
				for _, e := range g.Ents {
					if !e.Dead && e.Owner == p.ID && e.T == EBuilding && e.BK == BMonastery {
						n += len(e.Garrison)
					}
				}
				return itoa(n)
			}},
			{"대기념물", func(p *Player) string {
				return itoa(g.count(p.ID, func(e *Ent) bool { return e.T == EBuilding && e.BK == BWonder && e.Built }))
			}},
			{"성", func(p *Player) string {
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
	// 점수 순으로
	order := append([]*Player(nil), g.P...)
	sort.SliceStable(order, func(i, j int) bool { return g.ScoreOf(order[i]) > g.ScoreOf(order[j]) })
	for _, p := range order {
		vector.StrokeLine(dst, float32(body.X), float32(y-6*u.Sc), float32(body.X+body.W), float32(y-6*u.Sc), 1, colGoldDim, false)
		vector.FillRect(dst, float32(body.X), float32(y), float32(10*u.Sc), float32(18*u.Sc), rgba(p.Color, 255), false)
		u.textB(dst, p.Name, body.X+18*u.Sc, y-1*u.Sc, 14, colText, alignLeft)
		u.text(dst, TCiv(p.Civ.Name), body.X+130*u.Sc, y, 13, colTextDim, alignLeft)
		for i, c := range cols {
			u.text(dst, c.val(p), body.X+nameW+cw*float64(i)+cw-8*u.Sc, y, 14, colText, alignRight)
		}
		y += 36 * u.Sc
	}
}

// drawTimeline: 시간에 따른 점수·인구 그래프(플레이어 색)
func (h *HUD) drawTimeline(dst *ebiten.Image, u *UI, r rect) {
	g := h.g
	modes := []string{"점수", "인구", "군사", "주민"}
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
	// 눈금: 세로 4칸, 가로 분 단위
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
		u.text(dst, Tf("%d분", int(m)), x, ch.Y+ch.H+6*u.Sc, 11, colTextDim, alignCenter)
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
	// 범례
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
	u.textB(dst, TCiv(c.Name)+" — "+T(c.Type), r.X+24*u.Sc, r.Y+18*u.Sc, 20, colGold, alignLeft)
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
	section("문명 보너스", c.Bonuses)
	var uus []string
	for _, x := range c.UU {
		uus = append(uus, x.Name+" ("+x.Kind+")")
	}
	section("고유 유닛", uus)
	var uts []string
	for i, t := range c.UT {
		uts = append(uts, fmt.Sprintf("[%s] %s: %s", GD.Ages[2+i], t.Name, t.Effect))
	}
	if len(uts) > 0 {
		section("고유 기술", uts)
	}
	section("팀 보너스", []string{c.Team})
	section("대기념물", []string{T(c.Wonder.Name) + heritageCaption(c)})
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
