package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const gameTitle = "왕국의 세계 (World of Realms)"

var (
	shotInject                            bool
	pendingClick                          click
	shotPath, shotScene, shotCiv, shotMap string
	shotWarm                              float64
	shotLang                              string
	shotAgeTo                             int
	shotFrames                            int
	shotMouse                             *[2]float64 // 개발용: 스크린샷 장면에서 마우스를 이 자리에 둔다(툴팁 확인)
)

type scene int

const (
	sMenu scene = iota
	sSetup
	sCampaign
	sHelp
	sGame
	sLoad
	sSound
)

// 설정 파일은 실행 파일 옆에 둔다(무설치 휴대용). 쓸 수 없으면 사용자 설정 폴더.
type Config struct {
	Setup             Settings `json:"-"`
	Mode              string
	MapType           string
	MapSize           int
	Difficulty        int
	StartRes          int
	StartAge          int
	PopLimit          int
	Reveal            int
	Speed             float64
	Treaty            int
	AllTech           bool
	Sandbox           bool
	RandStart         bool // 실제 지형: 무작위 시작 위치
	Ancient           bool // 고대 문명 게임
	Players           []PlayerSetup
	Fullscreen        bool
	UIScale           float64
	Done              map[string]bool
	CampaignRewards59 map[string]bool
	Operations        map[string]float64
	// 소리(0~10)
	SoundSet                   bool
	MusicVol, SfxVol, VoiceVol int
	Mute                       bool
	Lang                       string // 화면 언어(ko 기본)
}

func defaultConfig() Config {
	return Config{Mode: "random", MapType: "arabia", MapSize: 120, Difficulty: 1, PopLimit: 200, Speed: 1.7, UIScale: 1.14,
		Players: []PlayerSetup{{CivKey: "england", Human: true, Team: 0, Color: 0}, {CivKey: "francia", Team: 0, Color: 1}}}
}

func loadConfig() Config {
	c := defaultConfig()
	b, err := storageRead(configPath())
	if err == nil && len(b) > 0 {
		json.Unmarshal(b, &c)
	}
	if len(c.Players) < 2 {
		c.Players = defaultConfig().Players
	}
	if c.Speed == 0 {
		c.Speed = 1.7
	}
	if !c.SoundSet {
		c.SoundSet, c.MusicVol, c.SfxVol, c.VoiceVol = true, 6, 8, 8
	}
	if c.UIScale == 0 {
		c.UIScale = 1.14
	}
	if c.Done == nil {
		c.Done = map[string]bool{}
	}
	migrateDone62(c.Done) // 이름이 바뀐 캠페인의 완료 기록
	migrateCampaignNames19(c.Done)
	// 제한 해제는 새 실행마다 명시적으로 선택한다. 저장한 대전의 규칙은 save.go에서 복원한다.
	c.AllTech = false
	if !offeredMode(c.Mode) { // 공개판에서 뺀 모드(retiredModes)가 설정에 남아 있으면 기본 모드로
		c.Mode = "random"
	}
	return c
}

func (c *Config) save() {
	b, _ := json.MarshalIndent(c, "", "  ")
	storageWrite(configPath(), b)
}

type App struct {
	ui      UI
	r       *Renderer
	scene   scene
	game    *Game
	lastSet Settings
	speed   float64
	quit    bool
	cfg     Config
	// 설정 화면
	civPick   int // 문명을 고르는 플레이어 색인(-1 없음)
	mission   int
	campDiff  int
	campExp   int
	campSel   int
	campTop   int
	campGuide bool // 임무 공략을 펼쳐 보는 중
	demo      *Game
	demoT     float64
	frameTime float64
	recorded  bool
	// 불러오기 화면
	saves   []SaveInfo
	loadSel int
	loadTop int
	loadAsk bool
	loadErr string
	// 지도 고르기
	mapPick bool
	mapCat  int
	mapHov  string
	mapPrev map[string]*ebiten.Image
}

func runApp() {
	initFonts()
	initTextures()
	a := &App{civPick: -1, campDiff: 1}
	theApp = a
	a.cfg = loadConfig()
	setLang(a.cfg.Lang)
	if shotLang != "" {
		setLang(shotLang) // 개발·확인용: 설정 파일에는 남기지 않는다
	}
	a.speed = a.cfg.Speed
	if shotPath == "" {
		initSound(&a.cfg)
	}
	a.r = NewRenderer()
	a.ui.icons = map[iconKey]*ebiten.Image{}
	a.ui.r = a.r
	// 원격·가상 디스플레이에서는 초기 모니터 정보가 없을 수도 있다.
	mw, mh := 1600, 900
	if monitor := ebiten.Monitor(); monitor != nil {
		mw, mh = monitor.Size()
	}
	if mw < 2 || mh < 2 {
		mw, mh = 1600, 900
	}
	ebiten.SetWindowSize(int(float64(mw)*0.8), int(float64(mh)*0.8))
	ebiten.SetWindowSizeLimits(800, 520, -1, -1)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle(gameTitle)
	ebiten.SetWindowIcon(windowIcons())
	ebiten.SetFullscreen(a.cfg.Fullscreen)
	ebiten.SetTPS(60)
	a.startDemo()
	if err := ebiten.RunGame(a); err != nil && err != ebiten.Termination {
		// 소리 장치를 열지 못하면 소리 없이 다시 띄운다
		if snd != nil && strings.Contains(err.Error(), "audio") && os.Getenv("REALMS_NOSOUND") == "" {
			a.cfg.save()
			if exe, e2 := os.Executable(); e2 == nil {
				cmd := exec.Command(exe, os.Args[1:]...)
				cmd.Env = append(os.Environ(), "REALMS_NOSOUND=1")
				cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
				if cmd.Start() == nil {
					return
				}
			}
		}
		log.Fatal(err)
	}
}

// 메인 메뉴 뒤에서 도는 컴퓨터끼리의 게임
func (a *App) startDemo() {
	s := Settings{Mode: "random", MapType: "aruen_plain", MapSize: 96, Difficulty: 2, StartAge: 2, StartRes: 2, Reveal: 2, PopLimit: 200,
		Players: []PlayerSetup{{CivKey: "reich", Color: 0}, {CivKey: "nihon", Color: 1}}}
	a.demo = NewGame(s)
	a.demo.P[0].AI.Passive, a.demo.P[1].AI.Passive = 120, 120
	a.r.Reset(a.demo)
	if tc := a.demo.townCenter(0); tc != nil {
		a.r.CenterOn(tc.CX()+6, tc.CY()+6)
	}
	a.demoT = 0
}

func (a *App) Layout(w, h int) (int, int) {
	s := 1.0
	if monitor := ebiten.Monitor(); monitor != nil {
		s = monitor.DeviceScaleFactor()
	}
	if s <= 0 {
		s = 1
	}
	s = platformScale(s)
	return int(math.Ceil(float64(w) * s)), int(math.Ceil(float64(h) * s))
}

func (a *App) Update() error {
	if a.quit {
		dumpMisses()
		a.cfg.save()
		return ebiten.Termination
	}
	u := &a.ui
	x, y := ebiten.CursorPosition()
	u.mx, u.my = platformCursor(x, y, u.W, u.H) // 웹: 마우스 이벤트의 clientX/Y 와 캔버스 표시 크기로 계산
	if shotMouse != nil {
		u.mx, u.my = shotMouse[0], shotMouse[1]
	}
	if pendingClick.ok {
		u.clk, pendingClick = pendingClick, click{}
	}
	for _, b := range []ebiten.MouseButton{ebiten.MouseButtonLeft, ebiten.MouseButtonRight} {
		if inpututil.IsMouseButtonJustPressed(b) {
			u.clk = click{u.mx, u.my, b, true}
		}
	}
	u.keys = inpututil.AppendJustPressedKeys(u.keys)
	// 휠은 틱마다 모아 두고 Draw에서 꺼내 쓴다. 큰 창·전체 화면에서 그리기가 60fps보다 느리면
	// Draw 안에서 ebiten.Wheel()을 직접 읽을 때 그리지 않은 틱의 휠 입력이 사라져 목록이 안 넘어갔다.
	if _, wy := ebiten.Wheel(); wy != 0 {
		u.wheelY += wy
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) || (inpututil.IsKeyJustPressed(ebiten.KeyEnter) && ebiten.IsKeyPressed(ebiten.KeyAlt)) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
		a.cfg.Fullscreen = ebiten.IsFullscreen()
	}
	switch a.scene {
	case sGame:
		h := &u.hud
		h.Update(u)
		if !h.menuOn {
			a.game.Update(1.0 / 60 * a.speed)
		}
		if g := a.game; g.Over && g.S.Campaign != nil && !a.recorded && strings.HasPrefix(g.WinText, "승리") {
			a.recorded = true
			a.cfg.Done[g.S.Campaign.completionKey19()] = true
			a.cfg.recordRagnar59(g)
			a.cfg.recordOperations(g)
			a.cfg.save()
		}
	default:
		if a.demo != nil {
			a.demo.Update(1.0 / 60 * 1.5)
			a.demoT += 1.0 / 60
			if a.demo.Over || a.demoT > 900 {
				a.startDemo()
			}
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			if a.civPick >= 0 {
				a.civPick = -1
			} else if a.mapPick {
				a.mapPick = false
			} else if a.scene == sLoad {
				a.closeLoad()
			} else if a.scene != sMenu {
				a.scene = sMenu
			}
		}
	}
	if snd != nil {
		snd.update(a)
	}
	return nil
}

func (a *App) Draw(screen *ebiten.Image) {
	platformReady()
	u := &a.ui
	b := screen.Bounds()
	u.W, u.H = b.Dx(), b.Dy()
	u.Sc = math.Max(0.7, math.Min(3.2, float64(u.H)/1080)) * a.cfg.UIScale
	screen.Fill(color.Black)
	switch a.scene {
	case sGame:
		u.hud.Draw(screen, u)
	default:
		lb := menuLangRect(u)
		lclk, lheld := langCapture(u, lb)
		a.drawBackdrop(screen)
		switch a.scene {
		case sMenu:
			a.drawMenu(screen)
		case sSetup:
			a.drawSetup(screen)
		case sCampaign:
			a.drawCampaign(screen)
		case sHelp:
			a.drawHelp(screen)
		case sLoad:
			a.drawLoad(screen)
		case sSound:
			a.drawSoundScene(screen)
		}
		if lheld {
			u.clk = lclk
		}
		a.drawLangButton(screen, lb, false)
		a.drawLangList(screen, lb)
		a.drawModMenuBadge(screen)
		a.drawTooltipSimple(screen)
	}
	u.clk.ok = false
	u.keys = u.keys[:0]
	u.wheelY = 0
	if shotPath != "" {
		a.shot(screen)
	}
	if shotInject {
		shotInject = false
		pendingClick = u.clk
		u.clk.ok = false
	}
}

func (a *App) shot(screen *ebiten.Image) {
	shotFrames++
	if shotScene == "i18nsweep" {
		a.i18nSweep(screen)
		return
	}
	if shotScene == "civpick" {
		a.civPickTest()
		return
	}
	if shotScene == "civpickshot" {
		a.scene = sSetup
		a.civPick = 1
	}
	if shotFrames == 2 {
		switch shotScene {
		case "settings57":
			a.scene = sSound
		case "setup", "civpickshot":
			a.scene = sSetup
		case "sandboxsetup52":
			a.scene = sSetup
			a.cfg.Sandbox = true
		case "orleans52":
			for i, c := range campData {
				if c.Name != "잔 다르크" {
					continue
				}
				m := buildScn(i, 1)
				a.startGame(m.Settings(1))
				g := a.game
				tc, hero := g.townCenter(m.facPID("오를레앙")), g.byLabel("잔 다르크")
				hero.X, hero.Y = tc.CX()+2, tc.CY()+2
				for g.Time < 5 {
					g.Update(.05)
				}
				tc.Sel = true
				a.r.CenterOn(tc.CX()+2, tc.CY()+2)
			}
		case "campaign":
			a.scene = sCampaign
			if shotCiv != "england" { // -shotciv 로 캠페인 이름을 골라 본다
				for i, c := range campData {
					if c.Name == shotCiv {
						a.campSel, a.campExp, a.mission = i, indexOf(continents, c.Cont), 1
					}
				}
			}
		case "mission":
			for i, c := range campData {
				if c.Name == shotCiv {
					m := buildMission(i, int(shotWarm))
					a.startGame(m.Settings(1))
					g := a.game
					for g.Time < 40 {
						g.Update(0.05)
					}
					if h := m.scn.Heroes; len(h) > 0 {
						if e := g.byLabel(h[0].Name); e != nil {
							a.r.CenterOn(e.X, e.Y)
						}
					}
				}
			}
		case "help":
			a.scene = sHelp
		case "mappick":
			a.scene = sSetup
			a.mapPick, a.mapCat, a.mapHov = true, 4, "britain"
			if shotMap != "" { // -shotmap 으로 미리 볼 지도를 고른다
				a.mapCat, a.mapHov = indexOf(mapCats, mapDefOf(shotMap).Cat), shotMap
			}
		case "load":
			a.startSkirmish()
			for a.game.Time < 60 {
				a.game.Update(0.05)
			}
			SaveGameTo(a.game)
			a.toMenu()
			a.openLoad()
		case "game", "stats", "ford", "walls", "diplo", "target", "fire", "trap", "ageup", "trade", "alltech", "occlude", "dirs", "army", "navy", "seafight", "civinfo", "cmdtip", "mountain", "reserve", "wonder":
			a.cfg.Players[0].CivKey = shotCiv
			if c := GD.CivByKey[shotCiv]; c != nil && c.Ancient == AncientOnly {
				// 고대 전용 문명은 고대 게임으로 찍는다(상대도 고대 문명)
				a.cfg.Ancient = true
				for i := 1; i < len(a.cfg.Players); i++ {
					if o := GD.CivByKey[a.cfg.Players[i].CivKey]; o == nil || o.Ancient == AncientNone {
						a.cfg.Players[i].CivKey = "gojoseon"
					}
				}
			}
			if shotMap != "" {
				a.cfg.MapType = shotMap
			}
			a.cfg.Reveal = 0
			a.cfg.AllTech = shotScene == "alltech"
			a.cfg.Sandbox = shotScene == "alltech"
			if shotScene == "ford" || shotScene == "walls" || shotScene == "wonder" || shotScene == "trap" || shotScene == "trade" || shotScene == "mountain" {
				a.cfg.Reveal = 2
			}
			a.startSkirmish()
			for a.game.Time < shotWarm {
				a.game.Update(0.05)
			}
			if shotScene == "stats" {
				a.ui.hud.statsOn = true
				a.ui.hud.statTab = 5
			}
			// 사람 자리는 컴퓨터가 대신 키운다
			for _, e := range a.game.Ents {
				if e.Owner == a.game.Human && e.T == EBuilding && e.BK == BTownCenter {
					a.r.CenterOn(e.CX()+3, e.CY()+3)
					e.Sel = true
				}
			}
			if shotScene == "walls" {
				a.shotWalls()
			}
			if shotScene == "wonder" {
				a.shotWonder60()
			}
			if shotScene == "diplo" {
				a.ui.hud.diploOn = true
			}
			if shotScene == "civinfo" {
				a.ui.hud.civInfo = true
			}
			if shotScene == "cmdtip" {
				// 중심 회당을 고른 채 명령 칸 두 번째 단추(W)에 마우스를 둔다
				u := &a.ui
				h := &u.hud
				for _, e := range a.game.Ents {
					if e.Owner == a.game.Human && e.T == EBuilding && e.BK == BTownCenter {
						h.sel = []*Ent{e}
					}
				}
				gr := h.gridRect(u)
				shotMouse = &[2]float64{gr.X + 56*u.Sc*1.5, gr.Y + 28*u.Sc}
			}
			if shotScene == "trap" {
				a.shotTrap()
			}
			if shotScene == "trade" {
				a.shotTrade()
			}
			if shotScene == "alltech" {
				// 모든 기술: 통치 개혁기 사격장을 골라 버튼이 다음 줄로 밀리는지 본다
				g := a.game
				p := g.P[g.Human]
				g.quietAge(p, 3)
				tc := g.townCenter(p.ID)
				x, y, _ := g.Map.FreeNear(int(tc.X)+6, int(tc.Y), false)
				for d := 0; d < 30 && !g.CanPlace(p, BArchery, x, y); d++ {
					x++
				}
				b := g.PlaceBuilding(p.ID, BArchery, x, y, true)
				for _, e := range g.Ents {
					e.Sel = false
				}
				b.Sel = true
				a.ui.hud.sel = []*Ent{b}
				a.r.CenterOn(b.CX(), b.CY())
			}
			if shotScene == "ageup" {
				// 마을을 조금 키운 뒤 통치 개혁기로 올려 기존 건물이 바뀌는지 본다
				g := a.game
				if shotAgeTo > g.P[g.Human].Age {
					g.setAge(g.P[g.Human], shotAgeTo)
				}
			}
			if shotScene == "target" {
				a.shotTarget()
			}
			if shotScene == "dirs" {
				// 16방향: 둥글게 세운 기사·궁수가 모두 바깥을 본다(뒤집은 그림 확인)
				g := a.game
				p := g.P[g.Human]
				tc := g.townCenter(p.ID)
				cx, cy := tc.X+9, tc.Y+3
				for i := 0; i < 16; i++ {
					an := float64(i) * math.Pi / 8
					id := 38
					rad := 3.2
					if i%2 == 1 {
						id, rad = 4, 2.0
					}
					u := g.SpawnUnit(p.ID, id, cx+math.Cos(an)*rad, cy+math.Sin(an)*rad)
					u.Dir = an
				}
				a.r.CenterOn(cx, cy)
			}
			if shotScene == "army" || shotScene == "navy" {
				a.shotArmy(shotScene == "navy")
			}
			if shotScene == "seafight" {
				a.shotSeaFight()
			}
			if shotScene == "occlude" {
				// 건물 뒤에 선 유닛(실루엣 확인)과 죽는 유닛
				g := a.game
				p := g.P[g.Human]
				tc := g.townCenter(p.ID)
				x, y, _ := g.Map.FreeNear(int(tc.X)+7, int(tc.Y)-1, false)
				b := g.PlaceBuilding(p.ID, BCastle, x, y, true)
				for i := 0; i < 6; i++ {
					u := g.SpawnUnit(p.ID, 77, b.X+0.5+float64(i)*0.6, b.Y-0.4)
					u.Dir = 0.8
				}
				for i := 0; i < 3; i++ {
					u := g.SpawnUnit(1, 38, b.X-0.5, b.Y+0.5+float64(i)*0.9)
					u.Dir = 0.8
				}
				for i := 0; i < 3; i++ {
					u := g.SpawnUnit(p.ID, 4, b.X+5, b.Y+5+float64(i))
					g.kill(u, 1)
				}
				for k := 0; k < 4; k++ {
					g.Update(0.1)
				}
				a.r.CenterOn(b.CX(), b.CY()+1)
			}
			if shotScene == "fire" {
				a.shotFire()
			}
			if shotScene == "reserve" {
				a.shotReserve()
			}
			if shotScene == "mountain" {
				// 사람 마을에서 가장 가까운 산봉우리와 마을 사이
				hx, hy := float64(a.game.Map.W)/2, float64(a.game.Map.H)/2
				for _, e := range a.game.Ents {
					if e.Owner == a.game.Human && e.T == EBuilding && e.BK == BTownCenter {
						hx, hy = e.CX(), e.CY()
					}
				}
				var best *Ent
				bd := math.Inf(1)
				for _, e := range a.game.Ents {
					if e.T == ENature && e.NK == NPeak {
						if d := math.Hypot(e.X-hx, e.Y-hy); d < bd {
							best, bd = e, d
						}
					}
				}
				if best != nil {
					a.r.CenterOn(hx+(best.X-hx)*0.7, hy+(best.Y-hy)*0.7)
				}
				if z, err := strconv.ParseFloat(os.Getenv("REALMS_SHOTZOOM"), 64); err == nil {
					a.ui.hud.zoom = z
				}
			}
			if shotScene == "ford" {
				// 사람 마을에서 가장 가까운 여울(양쪽이 깊은 물인 얕은 물)
				m := a.game.Map
				hx, hy := float64(m.W)/2, float64(m.H)/2
				for _, e := range a.game.Ents {
					if e.Owner == a.game.Human && e.T == EBuilding && e.BK == BTownCenter {
						hx, hy = e.X, e.Y
					}
				}
				best, bd := Pt{}, math.Inf(1)
				for y := 2; y < m.H-2; y++ {
					for x := 2; x < m.W-2; x++ {
						if m.At(x, y) != TShallow {
							continue
						}
						deep := 0
						for _, d := range dirs8 {
							if m.At(x+d[0]*3, y+d[1]*3) == TWater {
								deep++
							}
						}
						if d := math.Hypot(float64(x)-hx, float64(y)-hy); deep >= 2 && d < bd {
							best, bd = Pt{x, y}, d
						}
					}
				}
				a.r.CenterOn(float64(best.X), float64(best.Y))
			}
		}
	}
	if shotFrames == 40 {
		b := screen.Bounds()
		img := image.NewRGBA(b)
		screen.ReadPixels(img.Pix)
		f, err := os.Create(shotPath)
		if err == nil {
			png.Encode(f, img)
			f.Close()
		}
		a.quit = true
	}
}

func (a *App) drawBackdrop(dst *ebiten.Image) {
	u := &a.ui
	if a.demo != nil {
		r := a.r
		r.OX, r.OY, r.W, r.H = 0, 0, u.W, u.H
		r.S = math.Max(0.7, float64(u.H)/1080*1.4)
		r.CamX += 0.25 * math.Cos(a.demoT*0.05)
		r.CamY += 0.12 * math.Sin(a.demoT*0.04)
		r.Draw(dst, a.demo, nil)
	}
	vector.FillRect(dst, 0, 0, float32(u.W), float32(u.H), color.NRGBA{0, 0, 0, 110}, false)
}

func (a *App) drawTooltipSimple(dst *ebiten.Image) {
	u := &a.ui
	if len(u.tooltip) == 0 {
		return
	}
	w := 460 * u.Sc
	var lines []string
	for _, t := range u.tooltip {
		lines = append(lines, u.wrap(t, w-24*u.Sc, 13)...)
	}
	hh := float64(len(lines))*20*u.Sc + 20*u.Sc
	x := math.Min(u.mx+18*u.Sc, float64(u.W)-w-8)
	y := math.Min(u.my+18*u.Sc, float64(u.H)-hh-8)
	u.panel(dst, rect{x, y, w, hh})
	for i, l := range lines {
		c := colText
		if i == 0 {
			c = colGold
		}
		u.text(dst, l, x+12*u.Sc, y+10*u.Sc+float64(i)*20*u.Sc, 13, c, alignLeft)
	}
	u.tooltip = u.tooltip[:0]
}

// ---- 메인 메뉴 ----

func (a *App) drawMenu(dst *ebiten.Image) {
	u := &a.ui
	cx := float64(u.W) / 2
	u.textB(dst, "왕국의 세계", cx, float64(u.H)*0.16, 56, colGold, alignCenter)
	u.text(dst, Tf("WORLD OF REALMS · 중세·고대 실시간 전략 · %d개 문명 · %d개 캠페인", len(GD.Civs), len(campData)), cx, float64(u.H)*0.16+80*u.Sc, 17, colText, alignCenter)
	bw, bh := 360*u.Sc, 52*u.Sc
	y := float64(u.H) * 0.38
	items := []struct {
		label string
		f     func()
	}{
		{"캠페인", func() { a.scene = sCampaign }},
		{"일반 게임 (스커미시)", func() { a.scene = sSetup }},
		{"저장한 게임 불러오기", func() { a.openLoad() }},
		{"도움말 · 치트키", func() { a.scene = sHelp }},
		{"설정", func() { a.scene = sSound }},
		{"전체 화면 전환 (F11)", func() { ebiten.SetFullscreen(!ebiten.IsFullscreen()); a.cfg.Fullscreen = ebiten.IsFullscreen() }},
		{"끝내기", func() { a.quit = true }},
	}
	for _, it := range items {
		if u.button(dst, rect{cx - bw/2, y, bw, bh}, it.label, true) {
			it.f()
		}
		y += bh + 14*u.Sc
	}
	u.text(dst, "공개판 · 규칙 및 작전 설계: 루시드 게임 · 글꼴: Noto Sans (OFL)", cx, float64(u.H)-34*u.Sc, 12, colTextDim, alignCenter)
}

// ---- 스커미시 설정 ----

var diffNames = []string{"쉬움", "보통", "어려움", "매우 어려움"}
var resNamesSet = []string{"표준", "중간", "높음"}
var revealNames = []string{"보통", "탐색됨", "모두 공개"}
var popVals = []int{75, 100, 150, 200, 250, 300, 500}
var speedVals = []float64{1, 1.5, 1.7, 2, 3}
var treatyVals = []int{0, 5, 10, 15, 20, 30, 40}

func indexOf[T comparable](list []T, v T) int {
	for i, x := range list {
		if x == v {
			return i
		}
	}
	return 0
}

func (a *App) drawSetup(dst *ebiten.Image) {
	u := &a.ui
	c := &a.cfg
	// 문명 선택 창이 열려 있으면 클릭·키는 그 창만 받는다(아래 화면의 버튼이 가로채지 않게)
	var held click
	var heldKeys []ebiten.Key
	if a.civPick >= 0 || a.mapPick {
		held, heldKeys = u.clk, append([]ebiten.Key(nil), u.keys...)
		u.clk.ok = false
		u.keys = u.keys[:0]
	}
	pw := math.Min(float64(u.W)-40*u.Sc, 1500*u.Sc)
	ph := math.Min(float64(u.H)-40*u.Sc, 860*u.Sc)
	r := rect{(float64(u.W) - pw) / 2, (float64(u.H) - ph) / 2, pw, ph}
	u.panel(dst, r)
	u.textB(dst, "일반 게임 설정", r.X+24*u.Sc, r.Y+18*u.Sc, 22, colGold, alignLeft)
	// 플레이어
	lx := r.X + 24*u.Sc
	ly := r.Y + 70*u.Sc
	rowH := 46 * u.Sc
	lw := r.W*0.56 - 30*u.Sc
	u.text(dst, "플레이어", lx, ly-24*u.Sc, 14, colTextDim, alignLeft)
	remove := -1
	for i := range c.Players {
		ps := &c.Players[i]
		y := ly + float64(i)*rowH
		sw := rect{lx, y + 4*u.Sc, 30 * u.Sc, rowH - 12*u.Sc}
		vector.FillRect(dst, float32(sw.X), float32(sw.Y), float32(sw.W), float32(sw.H), rgba(playerColors[ps.Color%8], 255), false)
		if u.clicked(sw) {
			ps.Color = (ps.Color + 1) % 8
		}
		kind := "컴퓨터"
		if ps.Human {
			kind = "플레이어(나)"
		}
		if u.button(dst, rect{lx + 40*u.Sc, y, 150 * u.Sc, rowH - 8*u.Sc}, kind, true) {
			if !ps.Human {
				for j := range c.Players {
					c.Players[j].Human = false
				}
			}
			ps.Human = !ps.Human
		}
		civName := "무작위"
		if cv := GD.CivByKey[ps.CivKey]; cv != nil {
			civName = TCiv(cv.Name)
		}
		if u.button(dst, rect{lx + 200*u.Sc, y, 220 * u.Sc, rowH - 8*u.Sc}, civName, true) {
			a.civPick = i
		}
		teams := []string{"팀 없음", "팀 1", "팀 2", "팀 3", "팀 4"}
		ps.Team = u.spinner(dst, rect{lx + 430*u.Sc, y, lw - 430*u.Sc - 50*u.Sc, rowH - 8*u.Sc}, "", teams, clampi(ps.Team, 0, 4))
		if len(c.Players) > 2 && u.button(dst, rect{lx + lw - 40*u.Sc, y, 38 * u.Sc, rowH - 8*u.Sc}, "×", true) {
			remove = i
		}
	}
	if remove >= 0 {
		c.Players = append(c.Players[:remove], c.Players[remove+1:]...)
	}
	{
		// 문명 묶음: 일반 / 고대 문명
		y := ly + float64(len(c.Players))*rowH
		br := rect{lx + 230*u.Sc, y, 260 * u.Sc, rowH - 8*u.Sc}
		if u.button(dst, br, ternS(c.Ancient, "문명: 고대 문명 ▶", "문명: 일반 ▶"), true) {
			c.Ancient = !c.Ancient
			for i := range c.Players {
				if cv := GD.CivByKey[c.Players[i].CivKey]; cv != nil && !civAllowed(cv, c.Ancient) {
					if c.Players[i].Human {
						c.Players[i].CivKey = ternS(c.Ancient, "hellas", "england")
					} else {
						c.Players[i].CivKey = ""
					}
				}
			}
		}
		modeRect := rect{lx, y + rowH, lw - 20*u.Sc, rowH - 8*u.Sc}
		c.Sandbox = u.spinner(dst, modeRect, "지휘 모드", []string{"일반", "샌드박스: 모든 진영"}, boolInt(c.Sandbox)) == 1
		if u.hover(modeRect) {
			u.tooltip = append(u.tooltip[:0], "샌드박스", "모든 진영을 직접 지휘합니다. AI와 자동 승패가 꺼지며, Tab으로 지휘 진영을 바꿉니다. 기술 트리를 '문명 제한 해제'로 바꾸면 문명별 건설·생산·연구 제한이 풀립니다.")
		}
		if u.hover(br) {
			u.tooltip = append(u.tooltip[:0], "문명 묶음",
				regularRosterTip, ancientRosterTip)
		}
	}
	if len(c.Players) < 8 {
		y := ly + float64(len(c.Players))*rowH
		if u.button(dst, rect{lx, y, 220 * u.Sc, rowH - 8*u.Sc}, "+ 컴퓨터 추가", true) {
			used := map[int]bool{}
			for _, p := range c.Players {
				used[p.Color] = true
			}
			col := 0
			for used[col] {
				col++
			}
			pool := pickerCivs()
			civ := pool[(len(c.Players)*7+3)%len(pool)].Key
			c.Players = append(c.Players, PlayerSetup{CivKey: civ, Color: col})
		}
	}
	// 오른쪽: 게임 옵션
	ox := r.X + r.W*0.58
	ow := r.W*0.42 - 30*u.Sc
	oy := r.Y + 50*u.Sc
	sh := 40 * u.Sc
	gap := sh + 10*u.Sc
	realMap := mapDefOf(c.MapType).Mask != nil
	// '시작 위치' 줄이 하나 더 있다
	sh = 37 * u.Sc
	gap = sh + 8*u.Sc
	if !offeredMode(c.Mode) {
		c.Mode = "random"
	}
	var modeNames, modeKeys []string
	for _, m := range gameModes {
		modeNames = append(modeNames, m.Name)
		modeKeys = append(modeKeys, m.Key)
	}
	mi := u.spinner(dst, rect{ox, oy, ow, sh}, "게임 모드", modeNames, indexOf(modeKeys, c.Mode))
	c.Mode = modeKeys[mi]
	if u.hover(rect{ox, oy, ow, sh}) {
		u.tooltip = append(u.tooltip[:0], gameModes[mi].Name, gameModes[mi].Desc)
	}
	oy += gap
	var mapNames, mapKeys []string
	tac := c.Mode == tacMode
	mapList := mapPickTypes
	if mapDefOf(c.MapType).Legacy || indexOf(mapKeysOf(mapPickTypes), c.MapType) < 0 {
		c.MapType = "arabia" // 이전 공개판 지도가 설정에 남아 있으면 기본 지도로
	}
	if tac {
		// 전술 전투: 육지 위주의 지도만
		mapList = tacMaps()
		if !tacMapOK(c.MapType) {
			c.MapType = mapList[0].Key
		}
		c.Sandbox = false
	}
	for _, m := range mapList {
		mapNames = append(mapNames, m.Name)
		mapKeys = append(mapKeys, m.Key)
	}
	lb := 92 * u.Sc
	c.MapType = mapKeys[u.spinner(dst, rect{ox, oy, ow - lb - 6*u.Sc, sh}, "지도", mapNames, indexOf(mapKeys, c.MapType))]
	if u.hover(rect{ox, oy, ow - lb, sh}) {
		d := mapDefOf(c.MapType)
		u.tooltip = append(u.tooltip[:0], d.Name+" ("+d.Cat+")", d.Desc)
	}
	if u.button(dst, rect{ox + ow - lb, oy, lb, sh}, "목록…", !tac) {
		a.mapPick = true
		a.mapCat = indexOf(mapCats, mapDefOf(c.MapType).Cat)
	}
	oy += gap
	{
		fixed := ternS(realMap, "고정 (역사 속 자리)", "고정 (고른 원형 배치)")
		c.RandStart = u.spinner(dst, rect{ox, oy, ow, sh}, "시작 위치", []string{fixed, "무작위"}, boolInt(c.RandStart)) == 1
		if u.hover(rect{ox, oy, ow, sh}) {
			u.tooltip = append(u.tooltip[:0], "시작 위치",
				ternS(realMap, "고정: 지도에 정해진 역사 속 자리에서 플레이어 순서대로 시작합니다.", "고정: 지도 가운데를 둘러싼 원 위에 고른 간격으로 시작합니다(같은 팀은 이웃하게)."),
				"무작위: 매 게임 지도 위 아무 곳이나 새로 골라 시작합니다. 팀전이면 같은 팀은 서로 가까이 모입니다.")
		}
		oy += gap
	}
	var sizeNames []string
	var sizeVals []int
	for _, s := range mapSizes {
		sizeNames = append(sizeNames, s.Name)
		sizeVals = append(sizeVals, s.N)
	}
	c.MapSize = sizeVals[u.spinner(dst, rect{ox, oy, ow, sh}, "지도 크기", sizeNames, indexOf(sizeVals, c.MapSize))]
	oy += gap
	c.Difficulty = u.spinner(dst, rect{ox, oy, ow, sh}, "난이도", diffNames, clampi(c.Difficulty, 0, 3))
	oy += gap
	if tac {
		// 시작 자원·시작 시대·인구 한도는 쓰지 않는다: 그 자리에 규칙을 적는다
		a.drawTacSetupNote(dst, rect{ox, oy, ow, gap*3 - 8*u.Sc})
		oy += gap * 3
	} else {
		c.StartRes = u.spinner(dst, rect{ox, oy, ow, sh}, "시작 자원", resNamesSet, clampi(c.StartRes, 0, 2))
		oy += gap
		c.StartAge = u.spinner(dst, rect{ox, oy, ow, sh}, "시작 시대", ternSS(c.Ancient, ancientAges, GD.Ages), clampi(c.StartAge, 0, 3))
		oy += gap
		var popNames []string
		for _, p := range popVals {
			popNames = append(popNames, itoa(p))
		}
		c.PopLimit = popVals[u.spinner(dst, rect{ox, oy, ow, sh}, "인구 한도", popNames, indexOf(popVals, c.PopLimit))]
		oy += gap
	}
	c.Reveal = u.spinner(dst, rect{ox, oy, ow, sh}, "지도 공개", revealNames, clampi(c.Reveal, 0, 2))
	oy += gap
	var spNames []string
	for _, s := range speedVals {
		spNames = append(spNames, fmt.Sprintf("×%.1f", s))
	}
	c.Speed = speedVals[u.spinner(dst, rect{ox, oy, ow, sh}, "게임 속도", spNames, indexOf(speedVals, c.Speed))]
	oy += gap
	var trNames []string
	for _, t := range treatyVals {
		if t == 0 {
			trNames = append(trNames, "없음")
		} else {
			trNames = append(trNames, Tf("%d분", t))
		}
	}
	c.Treaty = treatyVals[u.spinner(dst, rect{ox, oy, ow, sh}, "휴전", trNames, indexOf(treatyVals, c.Treaty))]
	oy += gap
	if c.Sandbox {
		c.AllTech = u.spinner(dst, rect{ox, oy, ow, sh}, "기술 트리", []string{"문명별", "문명 제한 해제"}, boolInt(c.AllTech)) == 1
	} else {
		c.AllTech = false
		u.spinner(dst, rect{ox, oy, ow, sh}, "기술 트리", []string{"문명별"}, 0)
	}
	oy += gap
	// 아래 버튼
	bw, bh := 220*u.Sc, 50*u.Sc
	by := r.Y + r.H - bh - 22*u.Sc
	if u.button(dst, rect{r.X + 24*u.Sc, by, bw, bh}, "뒤로", true) {
		a.scene = sMenu
	}
	if u.button(dst, rect{r.X + r.W - bw - 24*u.Sc, by, bw, bh}, "게임 시작", true) {
		a.cfg.save()
		a.startSkirmish()
	}
	if a.civPick >= 0 {
		u.clk, u.keys = held, heldKeys
		u.tooltip = u.tooltip[:0]
		a.drawCivPicker(dst)
	} else if a.mapPick {
		u.clk, u.keys = held, heldKeys
		u.tooltip = u.tooltip[:0]
		a.drawMapPicker(dst)
	}
}

// 문명 선택 창 배치(그리기와 시험이 같은 계산을 쓴다)
func civPickerGeom(u *UI) (r rect, bw, bh float64, cols, n int) {
	cols = 7
	bw, bh = 180*u.Sc, 40*u.Sc
	n = len(pickerCivs()) + 1
	rows := (n + cols - 1) / cols
	w := float64(cols)*(bw+6*u.Sc) + 30*u.Sc
	h := float64(rows)*(bh+6*u.Sc) + 80*u.Sc
	if w > float64(u.W)-20 {
		bw = (float64(u.W) - 50*u.Sc) / float64(cols)
		w = float64(cols)*(bw+6*u.Sc) + 30*u.Sc
	}
	if h > float64(u.H)-20 {
		// 작은 창: 버튼 높이를 줄여 모든 문명이 화면 안에 들어오게
		bh = math.Max(18, (float64(u.H)-20-80*u.Sc)/float64(rows)-6*u.Sc)
		h = float64(rows)*(bh+6*u.Sc) + 80*u.Sc
	}
	r = rect{(float64(u.W) - w) / 2, (float64(u.H) - h) / 2, w, h}
	return
}

// pickerCivs: 문명 선택 창에 보일 문명(한국어 이름 가나다순)
func pickerCivs() []*CivData {
	ancient := theApp != nil && theApp.cfg.Ancient
	var out []*CivData
	for _, c := range GD.Civs {
		if civAllowed(c, ancient) {
			out = append(out, c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func civPickerPanel(u *UI) (rect, int) {
	r, _, _, _, n := civPickerGeom(u)
	return r, n
}

func civPickerButton(u *UI, i int) rect {
	r, bw, bh, cols, _ := civPickerGeom(u)
	return rect{r.X + 15*u.Sc + float64(i%cols)*(bw+6*u.Sc), r.Y + 56*u.Sc + float64(i/cols)*(bh+6*u.Sc), bw, bh}
}

func (a *App) drawCivPicker(dst *ebiten.Image) {
	u := &a.ui
	vector.FillRect(dst, 0, 0, float32(u.W), float32(u.H), color.NRGBA{0, 0, 0, 150}, false)
	r, n := civPickerPanel(u)
	u.panel(dst, r)
	u.textB(dst, "문명 선택", r.X+18*u.Sc, r.Y+14*u.Sc, 18, colGold, alignLeft)
	civs := pickerCivs()
	for i := 0; i < n; i++ {
		br := civPickerButton(u, i)
		name, key := "무작위", ""
		if i < len(civs) {
			name, key = TCiv(civs[i].Name), civID(civs[i])
		}
		clicked := u.button(dst, br, name, true)
		if i < len(civs) {
			if _, emblem := modCivDesc(civs[i]); emblem != "" { // a user mod's faction emblem
				if im := modPicture(emblem, 64); im != nil {
					s := br.H - 6*u.Sc
					op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
					op.GeoM.Scale(s/64, s/64)
					op.GeoM.Translate(br.X+3*u.Sc, br.Y+3*u.Sc)
					dst.DrawImage(im, op)
				}
			}
		}
		if clicked {
			a.cfg.Players[a.civPick].CivKey = key
			a.civPick = -1
			return
		}
		if i < len(civs) && u.hover(br) {
			cv := civs[i]
			tip := []string{TCiv(cv.Name) + " — " + T(cv.Type)}
			if desc, _ := modCivDesc(cv); desc != "" {
				tip = append(tip, desc)
			}
			tip = append(tip, T("문명 보너스"))
			tip = append(tip, cv.Bonuses...)
			tip = append(tip, T("팀 보너스"), T(cv.Team), T("자신과 동맹에 적용됩니다. 같은 문명의 팀 보너스는 중복 적용되지 않습니다."))
			var uu string
			for j, x := range cv.UU {
				if j > 0 {
					uu += ", "
				}
				uu += T(x.Name)
			}
			tip = append(tip, Tf("고유 유닛: %s", uu), Tf("대기념물: %s", cv.Wonder.Name))
			u.tooltip = append(u.tooltip[:0], tip...)
		}
	}
	if u.clk.ok {
		a.civPick = -1
	}
}

func (a *App) startSkirmish() {
	c := a.cfg
	s := Settings{Mode: c.Mode, MapType: c.MapType, MapSize: c.MapSize, Difficulty: c.Difficulty, StartRes: c.StartRes, StartAge: c.StartAge,
		PopLimit: c.PopLimit, Reveal: c.Reveal, Speed: c.Speed, Treaty: float64(c.Treaty) * 60, AllTech: c.AllTech, RandStart: c.RandStart, Ancient: c.Ancient, Sandbox: c.Sandbox}
	s.Players = append([]PlayerSetup(nil), c.Players...)
	a.speed = c.Speed
	a.startGame(s)
}

func (a *App) startGame(s Settings) {
	s.CampaignRewards59 = cloneRewards59(a.cfg.CampaignRewards59)
	s.Operations = operationHistory(a.cfg.Operations, s.Campaign)
	a.lastSet = s
	a.game = NewGame(s)
	a.recorded = false
	a.ui.hud.init(a, a.game, a.r)
	a.scene = sGame
	a.demo = nil
}

// loadGame은 저장 파일로 게임을 이어 한다.
func (a *App) loadGame(file string) error {
	g, err := LoadGameFrom(file)
	if err != nil {
		return err
	}
	a.game = g
	a.lastSet = g.S
	if g.S.Campaign != nil {
		a.campDiff = clampi(g.S.Difficulty, 0, len(diffNames)-1)
	}
	a.speed = g.S.Speed
	if a.speed <= 0 {
		a.speed = 1
	}
	a.recorded = g.Over
	a.ui.hud.init(a, g, a.r)
	a.scene = sGame
	a.demo = nil
	g.msg("저장한 게임을 불러왔습니다.", hexc(0xa0e0ff))
	return nil
}

func (a *App) restart() {
	s := a.lastSet
	if s.Campaign == nil {
		s.Seed = 0
		if !offeredMode(s.Mode) { // 뺀 모드로 저장한 게임을 다시 시작하면 랜덤 맵으로(새로 고를 수 없는 모드)
			s.Mode, s.Turbo = "random", false
		}
	} else if m := s.Campaign; m.legacyGoguryeo19 {
		s.Campaign = legacyGoguryeoMission19(m.CI, m.MI, m.classicOps)
	} else {
		s.Campaign = buildMission(s.Campaign.CI, s.Campaign.MI)
	}
	a.startGame(s)
}

func (a *App) toMenu() {
	a.game = nil
	a.scene = sMenu
	a.startDemo()
}

// ---- 캠페인 ----

func (a *App) drawCampaign(dst *ebiten.Image) {
	u := &a.ui
	pw := math.Min(float64(u.W)-40*u.Sc, 1600*u.Sc)
	ph := math.Min(float64(u.H)-40*u.Sc, 900*u.Sc)
	r := rect{(float64(u.W) - pw) / 2, (float64(u.H) - ph) / 2, pw, ph}
	u.panel(dst, r)
	u.textB(dst, "캠페인", r.X+24*u.Sc, r.Y+18*u.Sc, 22, colGold, alignLeft)
	// 대륙 탭
	a.campExp = clampi(a.campExp, 0, len(continents)-1)
	ttw, _ := u.measure("캠페인", 22, true)
	tabX := r.X + math.Max(160*u.Sc, 24*u.Sc+ttw+20*u.Sc)
	for i, ct := range continents {
		n := 0
		for _, c := range campData {
			if c.Cont == ct {
				n++
			}
		}
		// 탭 폭은 글 길이에 맞춘다(번역문이 길어도 글자가 작아지지 않게)
		label := fmt.Sprintf("%s (%d)", T(ct), n)
		lw, _ := u.measure(label, 16, true)
		tr := rect{tabX, r.Y + 14*u.Sc, math.Max(140*u.Sc, lw+28*u.Sc), 38 * u.Sc}
		tabX += tr.W + 10*u.Sc
		if i == a.campExp {
			vector.FillRect(dst, float32(tr.X-3), float32(tr.Y-3), float32(tr.W+6), float32(tr.H+6), colGold, false)
		}
		if u.button(dst, tr, label, true) && i != a.campExp {
			a.campExp, a.campTop = i, 0
		}
	}
	cont := continents[a.campExp]
	var list []int
	for i, c := range campData {
		if c.Cont == cont {
			list = append(list, i)
		}
	}
	sort.SliceStable(list, func(i, j int) bool {
		return campaignStartYear(campData[list[i]]) < campaignStartYear(campData[list[j]])
	})
	found := false
	for _, i := range list {
		if i == a.campSel {
			found = true
		}
	}
	if !found && len(list) > 0 {
		a.campSel, a.mission = list[0], 0
	}
	// 왼쪽: 캠페인 목록(휠로 넘긴다)
	colW := 300 * u.Sc
	top := r.Y + 70*u.Sc
	rowH := 52 * u.Sc
	rows := int((r.H - 170*u.Sc) / rowH)
	lr := rect{r.X + 20*u.Sc, top, colW + 8*u.Sc, float64(rows) * rowH}
	if wy := u.takeWheel(); wy != 0 && lr.In(u.mx, u.my) {
		if wy > 0 {
			a.campTop--
		} else {
			a.campTop++
		}
	}
	a.campTop = clampi(a.campTop, 0, max(0, len(list)-rows))
	for k := a.campTop; k < len(list) && k < a.campTop+rows; k++ {
		i := list[k]
		c := campData[i]
		done := 0
		for mi := range c.Ms {
			if a.cfg.Done[missionKey(i, mi)] {
				done++
			}
		}
		br := rect{r.X + 24*u.Sc, top + float64(k-a.campTop)*rowH, colW, rowH - 8*u.Sc}
		if i == a.campSel {
			vector.FillRect(dst, float32(br.X-4), float32(br.Y-4), float32(br.W+8), float32(br.H+8), colGoldDim, false)
		}
		label := fmt.Sprintf("%s (%d/%d)", T(c.Name), done, len(c.Ms))
		if u.button(dst, br, label, true) {
			a.campSel, a.mission = i, 0
		}
		if u.hover(br) {
			civ := campaignCivName56(c.Name, c.Civ, c.Cont == ancientCont)
			u.tooltip = append(u.tooltip[:0], T(c.Name)+" — "+TCiv(civ)+" · "+c.Era, c.Desc)
		}
	}
	if len(list) > rows {
		u.text(dst, Tf("%d–%d / %d · 휠로 넘기기", a.campTop+1, min(len(list), a.campTop+rows), len(list)), r.X+24*u.Sc, top+float64(rows)*rowH, 12, colTextDim, alignLeft)
	}
	c := campData[a.campSel]
	// 가운데: 임무 목록
	mx := r.X + colW + 48*u.Sc
	y := top
	// 소개가 길면 오른쪽 설명 칸을 침범하지 않게 자른다(전체는 왼쪽 목록 툴팁에)
	u.text(dst, u.clip(c.Era+" · "+T(c.Desc), colW+40*u.Sc, 12, false), mx, y-4*u.Sc, 12, colTextDim, alignLeft)
	y += 22 * u.Sc
	// 임무가 많으면 아래 버튼 줄을 침범하지 않게 줄 간격을 줄인다
	step := 50 * u.Sc
	if avail := r.Y + r.H - 96*u.Sc - y; len(c.Ms) > 0 && avail/float64(len(c.Ms)) < step {
		step = math.Max(30*u.Sc, avail/float64(len(c.Ms)))
	}
	for displayIndex, mi := range missionOrder56(c) {
		s := c.Ms[mi]
		br := rect{mx, y, colW + 40*u.Sc, step - 8*u.Sc}
		if mi == a.mission {
			vector.FillRect(dst, float32(br.X-4), float32(br.Y-4), float32(br.W+8), float32(br.H+8), colGoldDim, false)
		}
		mark := "  "
		if a.cfg.Done[missionKey(a.campSel, mi)] {
			mark = "✓ "
		}
		if u.button(dst, br, u.clip(fmt.Sprintf("%s%d. %s", mark, displayIndex+1, T(s.Title)), br.W-16*u.Sc, 15, true), true) {
			a.mission = mi
		}
		y += step
	}
	a.mission = clampi(a.mission, 0, len(c.Ms)-1)
	m := buildMission(a.campSel, a.mission)
	// 오른쪽: 소개
	tx := mx + colW + 90*u.Sc
	tw := r.X + r.W - tx - 24*u.Sc
	ty := top
	cv := GD.CivByKey[m.Civ]
	u.textB(dst, m.Title, tx, ty, 24, colGold, alignLeft)
	ty += 40 * u.Sc
	_ = cv
	civName := campaignCivName56(m.Campaign, m.Civ, m.Ancient)
	yr := m.Year
	if yr != "" && yr[len(yr)-1] >= '0' && yr[len(yr)-1] <= '9' {
		yr = Tf("%s년", yr)
	}
	u.text(dst, Tf("%s · %s · 문명: %s · 지도: %s", c.Name, yr, TCiv(civName), mapName(m.Map)), tx, ty, 14, colTextDim, alignLeft)
	if len(m.Guide) > 0 {
		gw := 130 * u.Sc
		if u.button(dst, rect{tx + tw - gw, top, gw, 34 * u.Sc}, ternS(a.campGuide, "소개 보기", "공략 보기"), true) {
			a.campGuide = !a.campGuide
		}
	} else {
		a.campGuide = false
	}
	ty += 36 * u.Sc
	if a.campGuide {
		u.textB(dst, "공략", tx, ty, 16, colGold, alignLeft)
		ty += 28 * u.Sc
		for _, b := range m.Guide {
			for i, l := range u.wrap("· "+b, tw, 14) {
				if i > 0 {
					l = "  " + l
				}
				u.text(dst, l, tx, ty, 14, colText, alignLeft)
				ty += 22 * u.Sc
			}
			ty += 6 * u.Sc
		}
	}
	for _, b := range m.Brief {
		if a.campGuide {
			break
		}
		for _, l := range u.wrap(b, tw, 15) {
			u.text(dst, l, tx, ty, 15, colText, alignLeft)
			ty += 24 * u.Sc
		}
		ty += 6 * u.Sc
	}
	ty += 12 * u.Sc
	if !a.campGuide {
		a.drawCampObjs(dst, m, tx, ty, tw)
	}
	bw, bh := 220*u.Sc, 50*u.Sc
	by := r.Y + r.H - bh - 22*u.Sc
	a.campDiff = u.spinner(dst, rect{tx, by, 420 * u.Sc, bh}, "난이도", diffNames, a.campDiff)
	if u.button(dst, rect{r.X + 24*u.Sc, by, bw, bh}, "뒤로", true) {
		a.scene = sMenu
	}
	a.drawCampTail(dst, r, m, bw, bh, by)
}

// drawCampObjs: 임무의 목표와 등장 세력
func (a *App) drawCampObjs(dst *ebiten.Image, m *Mission, tx, ty, tw float64) {
	u := &a.ui
	u.textB(dst, "목표", tx, ty, 16, colGold, alignLeft)
	ty += 28 * u.Sc
	hidden := 0
	for _, o := range m.Obj {
		if o.Hidden {
			hidden++
			continue
		}
		t := "□ " + T(o.Text)
		col := colText
		if o.Optional {
			t, col = "◇ "+Tf("(선택) %s", o.Text), colTextDim
		}
		for _, l := range u.wrap(t, tw, 14) {
			u.text(dst, l, tx, ty, 14, col, alignLeft)
			ty += 22 * u.Sc
		}
	}
	if hidden > 0 {
		u.text(dst, Tf("… 임무가 진행되면 목표 %d개가 더 나타납니다.", hidden), tx, ty, 13, colTextDim, alignLeft)
		ty += 22 * u.Sc
	}
	ty += 12 * u.Sc
	// 등장 세력
	u.textB(dst, "등장 세력", tx, ty, 16, colGold, alignLeft)
	ty += 28 * u.Sc
	for _, f := range m.facs {
		cn := TCiv(campaignCivName56(m.Campaign, f.Civ, m.Ancient))
		st, col := "적", colRed
		switch f.Stance {
		case 1:
			st, col = "동맹", colGreen
		case 2:
			st, col = "중립", colGold
		}
		line := fmt.Sprintf("[%s] %s (%s)", T(st), T(f.Name), cn)
		if f.Leader != "" {
			line += Tf(" — 지휘관 %s", f.Leader)
		}
		u.text(dst, u.clip(line, tw, 13, false), tx, ty, 13, col, alignLeft)
		ty += 21 * u.Sc
	}
}

func (a *App) drawCampTail(dst *ebiten.Image, r rect, m *Mission, bw, bh, by float64) {
	u := &a.ui
	if u.button(dst, rect{r.X + r.W - bw - 24*u.Sc, by, bw, bh}, "임무 시작", true) {
		a.speed = a.cfg.Speed
		a.startGame(m.Settings(a.campDiff))
	}
}

// nextMission: 캠페인 다음 임무로
func (a *App) nextMission() bool {
	m := a.game.S.Campaign
	if m == nil {
		return false
	}
	ci, mi := m.CI, m.nextIndex19()
	if mi < 0 || mi >= len(campData[ci].Ms) {
		return false
	}
	a.campSel, a.mission = ci, mi
	a.startGame(buildMission(ci, mi).Settings(a.campDiff))
	return true
}

// ---- 도움말 ----

var helpLines = []string{
	"[조작] 왼쪽 클릭/끌기: 선택 · 두 번 클릭: 같은 유닛 모두 · 오른쪽 클릭: 이동/공격/채집/건설/집결지",
	"[카메라] 화살표·화면 가장자리·가운데 버튼 끌기: 이동 · 휠: 확대/축소 · 미니맵 클릭: 이동",
	"[명령 칸] Q W E R T / A S D F G / Z X C V B 가 명령 칸 위치와 같습니다. Shift+생산: 5개씩",
	"[단축키] H 중심 회당 · . 노는 주민 · , 노는 군사 · Ctrl+숫자 부대 지정 · 숫자 부대 선택(두 번: 이동)",
	"Space 공격받는 곳으로 · Del 삭제 · F1 문명 정보 · F2 통계 · F3 일시 정지 · F4 목표 · F5 저장 · F6 외교 · F10/Esc 메뉴 · F11 전체 화면",
	"[주둔] 군사·주민을 고르고 성·탑·중심 회당 등에 Alt+오른쪽 클릭(또는 '주둔' 명령). 마을 종: 주민 모두 대피 · 수송선: 오른쪽 클릭으로 태우고 땅을 눌러 내리기",
	"[가축] 양 근처로 유닛을 보내면 내 것이 됩니다. 주민으로 내 양을 오른쪽 클릭하면 잡아서 식량을 모읍니다.",
	"[지형] 깊은 물은 배만, 땅은 땅 유닛만 다닙니다. 얕은 여울(밝은 청록색 물)은 걸어서 건널 수 있고 배는 지나가지 못합니다.",
	"[저장] 게임 중 F5 또는 메뉴 → 게임 저장. 메인 메뉴 '저장한 게임 불러오기'에서 이어 합니다.",
	"[성벽] 성벽은 누른 채 끌어 한 줄로 짓습니다. 성문은 R로 방향을 바꾸고 내 성벽 위에 놓을 수 있으며, 아군만 지나갑니다(잠그기 가능).",
	"[대형·외교] 여러 군사 유닛을 고르면 명령 칸에서 횡대·엇갈린 대형·방진·측면 대형을 고릅니다. F6: 외교(동맹·중립·적, 공물).",
	"[공성] 트레뷰셋 투석기는 설치해야 공격합니다(약 4초). 충차에는 보병 5기까지 태울 수 있고 태운 수만큼 빨라집니다.",
	"각 문명은 두 전문 분야를 익힙니다. 주 전문 분야의 최종 연구에는 부 전문 분야의 기초 연구가 필요합니다.",
	"시장에서 상단 수레를, 선착장에서 무역 범선을 생산합니다. 다른 시장이나 선착장을 지정하여 금을 운송합니다.",
	"[어살] 고깃배를 고르고 '어살'(목재 100, 선착장 필요)를 물 위에 지으면 바다 경작지처럼 식량 710을 냅니다. 고갈되면 남아 있으니 고깃배로 오른쪽 클릭하거나 '수리'를 눌러 목재 100으로 고쳐 다시 씁니다('자동 수리' 가능).",
	"[소리] 효과음·대사·배경음악은 모두 실행 중에 합성합니다. 메인 메뉴 또는 게임 메뉴(F10)의 '설정'에서 음량을 따로 조절합니다.",
	"[캠페인] 모든 캠페인은 실제 역사를 바탕으로 새로 쓴 시리즈입니다(같은 인물의 이야기는 한 캠페인에). 임무 소개 화면의 '공략 보기', 게임 메뉴의 '임무 공략'에서 공략을 봅니다. [시작 위치] 일반 게임 설정의 '시작 위치'에서 고정(실제 지형은 역사 속 자리, 그 밖의 지도는 고른 원형 배치)·무작위를 고릅니다. 무작위는 매 게임 새 자리에서 시작하고, 팀전이면 같은 팀이 서로 가까이 모입니다.",
	"[전투] 군사 유닛의 '제자리 지키기'를 켜면 쫓아가지 않고 사거리 안의 적만 칩니다. [경제] 방앗간·선착장의 '자동 재건설'로 고갈된 경작지·어살을 저절로 다시 짓습니다(켜고 끌 수 있음).",
	ancientCampaignHelp,
	"[고유 건물] 해외 상관(포르투갈)·대상 숙소(힌두스탄·페르시아)·변경 보루(불가리아)는 따로 짓고, 장원 농가(폴란드)·정착지(잉카 등)·주탑(시칠리아)·성벽 교회(아르메니아·조지아)·항구(말레이)는 일반 건물 대신 짓습니다. 짐수레는 움직이는 하차 장소입니다.",
	"[고유 유닛] 신기전 궁병(조선)의 화살은 반드시 맞고 3초 동안 불태웁니다. 팔라 왕실 근위 전차는 명령 단추로 근접·원거리 모드를 바꾸고(컴퓨터는 상대에 맞춰 스스로 바꿈), 콘니크는 말이 쓰러지면 도보로 다시 일어섭니다.",
	"두 목동이 방목지를 함께 돌봅니다. 창고 표찰을 연구하면 다음 계절에 가축 두 마리가 더 들어옵니다.",
	commandHelpLine,
}

var helpScroll float64

func (a *App) drawHelp(dst *ebiten.Image) {
	u := &a.ui
	pw := math.Min(float64(u.W)-40*u.Sc, 1300*u.Sc)
	ph := math.Min(float64(u.H)-40*u.Sc, 720*u.Sc)
	r := rect{(float64(u.W) - pw) / 2, (float64(u.H) - ph) / 2, pw, ph}
	u.panel(dst, r)
	u.textB(dst, "도움말 · 치트키", r.X+24*u.Sc, r.Y+18*u.Sc, 22, colGold, alignLeft)
	// 글이 넘치면 글자를 조금 줄이고, 그래도 넘치면 마우스 휠로 스크롤한다
	top, bottom := r.Y+62*u.Sc, r.Y+r.H-86*u.Sc
	fs := 15.0
	var lines []string
	var gaps []bool
	total := 0.0
	for ; fs >= 12; fs-- {
		lines, gaps, total = nil, nil, 0
		for _, l := range helpText() {
			wl := u.wrap(l, r.W-60*u.Sc, fs)
			for i, x := range wl {
				lines = append(lines, x)
				gaps = append(gaps, i == len(wl)-1)
				total += fs * 1.65 * u.Sc
				if i == len(wl)-1 {
					total += 5 * u.Sc
				}
			}
		}
		if total <= bottom-top {
			break
		}
	}
	if fs < 12 {
		fs = 12
	}
	maxScroll := math.Max(0, total-(bottom-top))
	if wy := u.takeWheel(); wy != 0 {
		helpScroll -= wy * 40 * u.Sc
	}
	helpScroll = math.Max(0, math.Min(maxScroll, helpScroll))
	y := top - helpScroll
	for i, wl := range lines {
		lh := fs * 1.65 * u.Sc
		if y >= top-1 && y+lh <= bottom+1 {
			u.text(dst, wl, r.X+24*u.Sc, y, fs, colText, alignLeft)
		}
		y += lh
		if gaps[i] {
			y += 5 * u.Sc
		}
	}
	if maxScroll > 0 {
		// 스크롤 막대
		bh := (bottom - top) * (bottom - top) / total
		by := top + (bottom-top-bh)*helpScroll/maxScroll
		vector.FillRect(dst, float32(r.X+r.W-14*u.Sc), float32(top), float32(4*u.Sc), float32(bottom-top), color.NRGBA{60, 50, 40, 200}, false)
		vector.FillRect(dst, float32(r.X+r.W-14*u.Sc), float32(by), float32(4*u.Sc), float32(bh), color.NRGBA{200, 170, 110, 230}, false)
		u.text(dst, "마우스 휠로 스크롤", r.X+r.W-24*u.Sc, r.Y+24*u.Sc, 12, colTextDim, alignRight)
	}
	if u.button(dst, rect{r.X + 24*u.Sc, r.Y + r.H - 72*u.Sc, 200 * u.Sc, 50 * u.Sc}, "뒤로", true) {
		a.scene = sMenu
	}
}

// civPickTest: 개발용. 컴퓨터 자리(2번)에 모든 문명을 하나씩 눌러 지정되는지 확인한다.
var civTestI = -1
var civTestFail []string

func (a *App) civPickTest() {
	u := &a.ui
	if shotFrames < 3 {
		a.scene = sSetup
		return
	}
	n := len(pickerCivs()) + 1
	if civTestI >= 0 {
		want := ""
		if civTestI < len(pickerCivs()) {
			want = pickerCivs()[civTestI].Key
		}
		if a.cfg.Players[1].CivKey != want || a.civPick != -1 {
			civTestFail = append(civTestFail, fmt.Sprintf("%d:%s(got %q)", civTestI, want, a.cfg.Players[1].CivKey))
		}
	}
	civTestI++
	if civTestI >= n {
		fmt.Printf("civpick test: %d civs (+무작위), %d failures %v (window %dx%d)\n", len(pickerCivs()), len(civTestFail), civTestFail, u.W, u.H)
		a.quit = true
		return
	}
	// 다음 프레임에 이 문명 버튼을 누른다
	a.cfg.Players[1].CivKey = "england"
	if civTestI == 0 {
		a.cfg.Players[1].CivKey = "francia"
	}
	a.civPick = 1
	b := civPickerButton(u, civTestI)
	u.clk = click{b.X + b.W/2, b.Y + b.H/2, ebiten.MouseButtonLeft, true}
	shotInject = true
}

// ---- 불러오기 ----

func (a *App) openLoad() {
	a.saves = ListSaves()
	a.loadSel, a.loadTop, a.loadAsk, a.loadErr = 0, 0, false, ""
	a.scene = sLoad
}

func (a *App) closeLoad() {
	if a.game != nil {
		a.scene = sGame
	} else {
		a.scene = sMenu
	}
}

func fmtClock(t float64) string {
	s := int(t)
	return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
}

func (a *App) drawLoad(dst *ebiten.Image) {
	u := &a.ui
	pw := math.Min(float64(u.W)-40*u.Sc, 1200*u.Sc)
	ph := math.Min(float64(u.H)-40*u.Sc, 820*u.Sc)
	r := rect{(float64(u.W) - pw) / 2, (float64(u.H) - ph) / 2, pw, ph}
	u.panel(dst, r)
	u.textB(dst, "저장한 게임 불러오기", r.X+24*u.Sc, r.Y+18*u.Sc, 22, colGold, alignLeft)
	u.text(dst, Tf("저장 위치: %s", saveDir()), r.X+r.W-24*u.Sc, r.Y+26*u.Sc, 12, colTextDim, alignRight)
	// 확인 창이 떠 있으면 아래 목록은 클릭을 받지 않는다
	var held click
	if a.loadAsk {
		held = u.clk
		u.clk.ok = false
	}
	listW := r.W * 0.48
	rowH := 58 * u.Sc
	top := r.Y + 70*u.Sc
	rows := int((r.H - 160*u.Sc) / rowH)
	if rows < 1 {
		rows = 1
	}
	if len(a.saves) == 0 {
		u.text(dst, "저장한 게임이 없습니다. 게임 중 F5 또는 메뉴(F10) → 게임 저장으로 저장할 수 있습니다.", r.X+24*u.Sc, top+10*u.Sc, 15, colText, alignLeft)
	}
	if wy := u.takeWheel(); wy != 0 && u.mx >= r.X && u.mx < r.X+listW+24*u.Sc {
		if wy > 0 {
			a.loadTop--
		} else {
			a.loadTop++
		}
	}
	a.loadTop = clampi(a.loadTop, 0, max(0, len(a.saves)-rows))
	a.loadSel = clampi(a.loadSel, 0, max(0, len(a.saves)-1))
	for i := a.loadTop; i < len(a.saves) && i < a.loadTop+rows; i++ {
		s := a.saves[i]
		br := rect{r.X + 24*u.Sc, top + float64(i-a.loadTop)*rowH, listW, rowH - 8*u.Sc}
		if i == a.loadSel {
			vector.FillRect(dst, float32(br.X-4), float32(br.Y-4), float32(br.W+8), float32(br.H+8), colGoldDim, false)
		}
		if u.button(dst, br, "", true) {
			a.loadSel = i
		}
		title := s.Meta.Saved.Format("2006-01-02 15:04:05")
		sub := T(modeName(s.Meta.Mode)) + " · " + T(mapName(s.Meta.MapType)) + " · " + TCiv(s.Meta.Civ) + " · " + fmtClock(s.Meta.GameTime)
		if s.Meta.Campaign != "" {
			sub = T(s.Meta.Campaign) + " · " + fmtClock(s.Meta.GameTime)
		}
		u.textB(dst, title, br.X+14*u.Sc, br.Y+6*u.Sc, 15, colText, alignLeft)
		u.text(dst, u.clip(sub, br.W-28*u.Sc, 12, false), br.X+14*u.Sc, br.Y+28*u.Sc, 12, colTextDim, alignLeft)
	}
	if len(a.saves) > rows {
		u.text(dst, Tf("%d–%d / %d (마우스 휠로 넘기기)", a.loadTop+1, min(len(a.saves), a.loadTop+rows), len(a.saves)),
			r.X+24*u.Sc, top+float64(rows)*rowH+4*u.Sc, 12, colTextDim, alignLeft)
	}
	// 오른쪽: 자세히
	dx := r.X + listW + 56*u.Sc
	if len(a.saves) > 0 {
		s := a.saves[a.loadSel]
		y := top
		line := func(k, v string) {
			u.text(dst, k, dx, y, 14, colTextDim, alignLeft)
			for j, l := range u.wrap(v, r.X+r.W-dx-150*u.Sc, 14) {
				u.text(dst, l, dx+130*u.Sc, y+float64(j)*22*u.Sc, 14, colText, alignLeft)
				if j > 0 {
					y += 22 * u.Sc
				}
			}
			y += 30 * u.Sc
		}
		line("저장 시각", s.Meta.Saved.Format("2006-01-02 15:04:05"))
		if s.Meta.Campaign != "" {
			line("캠페인", s.Meta.Campaign)
		} else {
			line("게임 방식", modeName(s.Meta.Mode))
			line("지도", mapName(s.Meta.MapType))
		}
		line("내 문명", TCiv(s.Meta.Civ))
		line("게임 시간", fmtClock(s.Meta.GameTime))
		u.text(dst, "참가자", dx, y, 14, colTextDim, alignLeft)
		for j, p := range s.Meta.Players {
			u.text(dst, fmt.Sprintf("%d. %s", j+1, T(p)), dx+130*u.Sc, y+float64(j)*22*u.Sc, 14, colText, alignLeft)
		}
	}
	if a.loadErr != "" {
		u.text(dst, a.loadErr, r.X+24*u.Sc, r.Y+r.H-96*u.Sc, 14, colRed, alignLeft)
	}
	bw, bh := 200*u.Sc, 46*u.Sc
	by := r.Y + r.H - bh - 22*u.Sc
	if u.button(dst, rect{r.X + r.W - bw - 24*u.Sc, by, bw, bh}, "불러오기", len(a.saves) > 0) {
		if err := a.loadGame(a.saves[a.loadSel].File); err != nil {
			a.loadErr = Tf("불러오지 못했습니다: %s", err.Error())
		}
		return
	}
	if u.button(dst, rect{r.X + r.W - 2*bw - 40*u.Sc, by, bw, bh}, "지우기", len(a.saves) > 0) {
		a.loadAsk = true
	}
	back := "메인 메뉴로"
	if a.game != nil {
		back = "게임으로 돌아가기"
	}
	if u.button(dst, rect{r.X + 24*u.Sc, by, bw, bh}, back, true) {
		a.closeLoad()
	}
	if a.loadAsk {
		u.clk = held
		cw, ch := 460*u.Sc, 180*u.Sc
		cr := rect{(float64(u.W) - cw) / 2, (float64(u.H) - ch) / 2, cw, ch}
		vector.FillRect(dst, 0, 0, float32(u.W), float32(u.H), color.NRGBA{0, 0, 0, 120}, false)
		u.panel(dst, cr)
		u.textB(dst, "이 저장 파일을 지울까요?", cr.X+cw/2, cr.Y+24*u.Sc, 18, colGold, alignCenter)
		u.text(dst, a.saves[a.loadSel].File, cr.X+cw/2, cr.Y+62*u.Sc, 13, colTextDim, alignCenter)
		qb := 160 * u.Sc
		if u.button(dst, rect{cr.X + 30*u.Sc, cr.Y + ch - 66*u.Sc, qb, 44 * u.Sc}, "지우기", true) {
			if err := DeleteSave(a.saves[a.loadSel].File); err != nil {
				a.loadErr = Tf("지우지 못했습니다: %s", err.Error())
			}
			a.saves = ListSaves()
			a.loadAsk = false
		}
		if u.button(dst, rect{cr.X + cw - qb - 30*u.Sc, cr.Y + ch - 66*u.Sc, qb, 44 * u.Sc}, "취소", true) {
			a.loadAsk = false
		}
	}
}

// ---- 지도 고르기 ----

// mapPreview: 지도를 한 번 만들어 작은 그림으로 남겨 둔다.
func (a *App) mapPreview(key string) *ebiten.Image {
	if img, ok := a.mapPrev[key]; ok {
		return img
	}
	if a.mapPrev == nil {
		a.mapPrev = map[string]*ebiten.Image{}
	}
	if strings.HasPrefix(key, "random") {
		a.mapPrev[key] = nil
		return nil
	}
	s := Settings{Mode: "random", MapType: key, MapSize: 120, Difficulty: 1, Seed: 4242}
	for i := 0; i < 4; i++ {
		s.Players = append(s.Players, PlayerSetup{CivKey: GD.Civs[i*5].Key, Team: 1 + i%2, Color: i})
	}
	g := NewGame(s)
	m := g.Map
	pix := make([]byte, m.W*m.H*4)
	for i, t := range m.T {
		c := terrainMini[t]
		r, gg, b := c.R, c.G, c.B
		if id := m.Occ[i]; id != 0 {
			if e := g.byID[int(id)]; e != nil {
				switch {
				case e.T == EBuilding:
					r, gg, b = 0.95, 0.2, 0.15
				case e.NK == NGold:
					r, gg, b = 0.98, 0.82, 0.2
				case e.NK == NStone:
					r, gg, b = 0.7, 0.7, 0.7
				case e.NK == NTree:
					r, gg, b = r*0.55, gg*0.7, b*0.5
				}
			}
		}
		pix[i*4], pix[i*4+1], pix[i*4+2], pix[i*4+3] = uint8(r*255), uint8(gg*255), uint8(b*255), 255
	}
	img := ebiten.NewImage(m.W, m.H)
	img.WritePixels(pix)
	a.mapPrev[key] = img
	return img
}

func drawDiamond(dst, img *ebiten.Image, x, y, w, h float64) {
	n := float64(img.Bounds().Dx())
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.SetElement(0, 0, w/2/n)
	op.GeoM.SetElement(0, 1, -w/2/n)
	op.GeoM.SetElement(1, 0, h/2/n)
	op.GeoM.SetElement(1, 1, h/2/n)
	op.GeoM.SetElement(0, 2, x+w/2)
	op.GeoM.SetElement(1, 2, y)
	dst.DrawImage(img, op)
}

func (a *App) drawMapPicker(dst *ebiten.Image) {
	u := &a.ui
	c := &a.cfg
	vector.FillRect(dst, 0, 0, float32(u.W), float32(u.H), color.NRGBA{0, 0, 0, 150}, false)
	pw := math.Min(float64(u.W)-30*u.Sc, 1400*u.Sc)
	ph := math.Min(float64(u.H)-30*u.Sc, 800*u.Sc)
	r := rect{(float64(u.W) - pw) / 2, (float64(u.H) - ph) / 2, pw, ph}
	u.panel(dst, r)
	u.textB(dst, "지도 선택", r.X+20*u.Sc, r.Y+16*u.Sc, 20, colGold, alignLeft)
	// 분류 탭
	tx := r.X + 150*u.Sc
	for i, cat := range mapCats {
		n := 0
		for _, d := range mapDefs {
			if d.Cat == cat && !d.Legacy {
				n++
			}
		}
		tw := 150 * u.Sc
		tr := rect{tx, r.Y + 12*u.Sc, tw, 36 * u.Sc}
		if i == a.mapCat {
			vector.FillRect(dst, float32(tr.X-3), float32(tr.Y-3), float32(tr.W+6), float32(tr.H+6), colGoldDim, false)
		}
		if u.button(dst, tr, fmt.Sprintf("%s (%d)", T(cat), n), true) {
			a.mapCat = i
		}
		tx += tw + 8*u.Sc
	}
	// 지도 단추
	gx, gy := r.X+20*u.Sc, r.Y+68*u.Sc
	gw := r.W*0.6 - 30*u.Sc
	cols := 3
	bw := (gw - float64(cols-1)*8*u.Sc) / float64(cols)
	bh := 40 * u.Sc
	var list []*MapDef
	for i := range mapDefs {
		if mapDefs[i].Cat == mapCats[a.mapCat] && !mapDefs[i].Legacy {
			list = append(list, &mapDefs[i])
		}
	}
	rows := (len(list) + cols - 1) / cols
	if avail := r.H - 140*u.Sc; float64(rows)*(bh+8*u.Sc) > avail {
		bh = math.Max(22, avail/float64(rows)-8*u.Sc)
	}
	hov := ""
	for k, d := range list {
		br := rect{gx + float64(k%cols)*(bw+8*u.Sc), gy + float64(k/cols)*(bh+8*u.Sc), bw, bh}
		if d.Key == c.MapType {
			vector.FillRect(dst, float32(br.X-3), float32(br.Y-3), float32(br.W+6), float32(br.H+6), colGold, false)
		}
		if u.hover(br) {
			hov = d.Key
		}
		if u.button(dst, br, d.Name, true) {
			c.MapType = d.Key
			a.mapPick = false
			return
		}
	}
	if hov != "" {
		a.mapHov = hov
	}
	show := a.mapHov
	if show == "" || mapDefOf(show).Cat != mapCats[a.mapCat] {
		show = c.MapType
	}
	// 오른쪽: 미리 보기
	d := mapDefOf(show)
	px := r.X + r.W*0.6 + 10*u.Sc
	pw2 := r.X + r.W - px - 20*u.Sc
	u.textB(dst, d.Name, px, gy, 18, colGold, alignLeft)
	dw := math.Min(pw2, (r.H-260*u.Sc)*2)
	dy := gy + 36*u.Sc
	if img := a.mapPreview(d.Key); img != nil {
		drawDiamond(dst, img, px+(pw2-dw)/2, dy, dw, dw/2)
	} else {
		u.textB(dst, "?", px+pw2/2, dy+dw/4-20*u.Sc, 40, colTextDim, alignCenter)
	}
	ty := dy + dw/2 + 16*u.Sc
	for _, l := range u.wrap(d.Desc, pw2, 14) {
		u.text(dst, l, px, ty, 14, colText, alignLeft)
		ty += 22 * u.Sc
	}
	if d.Cat == "실제 지형" {
		u.text(dst, "위쪽(북쪽)이 화면 오른쪽 위로 놓입니다.", px, ty+6*u.Sc, 12, colTextDim, alignLeft)
	}
	if u.button(dst, rect{r.X + r.W - 160*u.Sc, r.Y + r.H - 56*u.Sc, 140 * u.Sc, 40 * u.Sc}, "닫기", true) {
		a.mapPick = false
	}
	if u.clk.ok && !r.In(u.clk.x, u.clk.y) {
		a.mapPick = false
	}
	u.clk.ok = false
}

// shotTrap: 개발용. 사람 마을에서 가장 가까운 바다에 선착장과 어살(가득·고갈)를 짓고 고깃배를 붙인다.
// shotArmy: 문명 병사(또는 배)를 마을 옆에 줄지어 세운다(고증 검수 화면)
func (a *App) shotArmy(navy bool) {
	g := a.game
	p := g.P[g.Human]
	g.quietAge(p, 3)
	tc := g.townCenter(p.ID)
	if navy {
		// 마을에서 가장 가까운 넓은 깊은 물
		m := g.Map
		best, bd := Pt{}, math.Inf(1)
		for y := 4; y < m.H-4; y++ {
			for x := 4; x < m.W-4; x++ {
				ok := true
				for dy := -5; dy <= 5 && ok; dy++ {
					for dx := -7; dx <= 7 && ok; dx++ {
						ok = m.At(x+dx, y+dy) == TWater
					}
				}
				if d := math.Hypot(float64(x)-tc.X, float64(y)-tc.Y); ok && d < bd {
					best, bd = Pt{x, y}, d
				}
			}
		}
		if math.IsInf(bd, 1) {
			return
		}
		cx, cy := float64(best.X), float64(best.Y)
		for i, k := range []string{"waroar", "sailoar", "uu2", "galley"} {
			id := unitID(p.Civ, k)
			if u := GD.Units[id]; u == nil || u.Cat != "ship" {
				continue
			}
			e := g.SpawnUnit(p.ID, id, cx-2.6+float64(i%2)*5.2, cy-2.4+float64(i/2)*4.6)
			e.Dir = -0.35
		}
		a.r.CenterOn(cx, cy+0.5)
		return
	}
	a.ui.hud.zoom = 1.6
	cx, cy := tc.X+7, tc.Y-1
	for i, k := range []string{"villager", "swordfoot", "spear", "archer", "javelin", "knight", "mountedbow", "uu"} {
		id := unitID(p.Civ, k)
		if GD.Units[id] == nil {
			continue
		}
		for j := 0; j < 3; j++ {
			x, y := cx+float64(j)*0.9+float64(i%2)*0.45, cy+float64(i)*0.85
			if k == "knight" || k == "mountedbow" {
				x += float64(j) * 0.4
			}
			e := g.SpawnUnit(p.ID, id, x, y)
			e.Dir = 0.6
		}
	}
	a.r.CenterOn(cx+1.5, cy+3.5)
}

// shotSeaFight: 거북선과 적 갤리선이 맞붙어 포탄이 날아가는 순간을 찍는다
func (a *App) shotSeaFight() {
	g := a.game
	p := g.P[g.Human]
	g.quietAge(p, 3)
	tc := g.townCenter(p.ID)
	m := g.Map
	best, bd := Pt{}, math.Inf(1)
	for y := 6; y < m.H-6; y++ {
		for x := 8; x < m.W-8; x++ {
			ok := true
			for dy := -5; dy <= 5 && ok; dy++ {
				for dx := -8; dx <= 8 && ok; dx++ {
					ok = m.At(x+dx, y+dy) == TWater
				}
			}
			if d := math.Hypot(float64(x)-tc.X, float64(y)-tc.Y); ok && d < bd {
				best, bd = Pt{x, y}, d
			}
		}
	}
	if math.IsInf(bd, 1) {
		return
	}
	cx, cy := float64(best.X), float64(best.Y)
	foe := (g.Human + 1) % len(g.P)
	tid := unitID(p.Civ, "uu2")
	if u := GD.Units[tid]; u == nil || u.Cat != "ship" {
		return
	}
	for i := 0; i < 3; i++ {
		e := g.SpawnUnit(p.ID, tid, cx-2.4, cy-2+float64(i)*2)
		e.Dir = 0
	}
	for i := 0; i < 3; i++ {
		e := g.SpawnUnit(foe, unitID(g.P[foe].Civ, "galley"), cx+2.2, cy-1.6+float64(i)*2)
		e.Dir = math.Pi
	}
	for t := 0.0; t < 6; t += 0.05 {
		g.Update(0.05)
		n := 0
		for _, pr := range g.Proj {
			if pr.Kind == 6 && pr.T > pr.Dur*0.55 && pr.T < pr.Dur*0.85 {
				n++
			}
		}
		if n >= 2 && t > 1 {
			g.Paused = true // 날아가는 포탄이 보이게 멈춘다(표시 없이)
			break
		}
	}
	a.ui.hud.zoom = 1.9
	a.r.CenterOn(cx, cy+0.3)
}

func (a *App) shotTrap() {
	g := a.game
	p := g.P[g.Human]
	g.quietAge(p, 1)
	tc := g.townCenter(g.Human)
	best, bd := Pt{-1, -1}, 1e9
	for y := 0; y < g.Map.H-3; y++ {
		for x := 0; x < g.Map.W-3; x++ {
			if d := math.Hypot(float64(x)-tc.X, float64(y)-tc.Y); d < bd && g.CanPlace(p, BDock, x, y) {
				best, bd = Pt{x, y}, d
			}
		}
	}
	if best.X < 0 {
		return
	}
	g.PlaceBuilding(g.Human, BDock, best.X, best.Y, true)
	var traps []*Ent
	for r := 4; r < 14 && len(traps) < 3; r++ {
		for k := 0; k < 16 && len(traps) < 3; k++ {
			ang := float64(k) / 16 * 2 * math.Pi
			x, y := best.X+int(math.Cos(ang)*float64(r)), best.Y+int(math.Sin(ang)*float64(r))
			if g.CanPlace(p, BFishTrap, x, y) {
				traps = append(traps, g.PlaceBuilding(g.Human, BFishTrap, x, y, true))
			}
		}
	}
	h := &a.ui.hud
	h.sel = nil
	for _, e := range g.Ents {
		e.Sel = false
	}
	for i, t := range traps {
		f := g.SpawnUnit(g.Human, 13, t.CX(), t.CY())
		switch i {
		case 0:
			g.CmdGather(f, t)
		case 1:
			t.FoodLeft = 0
			t.AutoRe = true
			t.Sel = true
			h.sel = append(h.sel, t)
		case 2:
			t.FoodLeft = 0
			g.RepairTrap(p, t)
			g.CmdBuild(f, t)
		}
	}
	// 비교용 전투선·무역 범선
	for i, uid := range []int{539, 17, 442} {
		if x, y, ok := g.Map.FreeNear(best.X+5+i*2, best.Y-3, true); ok {
			g.SpawnUnit(g.Human, uid, float64(x)+0.5, float64(y)+0.5)
		}
	}
	for i := 0; i < 40; i++ {
		g.Update(0.05)
	}
	if len(traps) > 0 {
		a.r.CenterOn(traps[0].CX(), traps[0].CY())
	}
}

// shotTrade: 개발용. 이웃과 중립을 맺고 시장 사이에 상단 수레를 오가게 한다.
func (a *App) shotTrade() {
	g := a.game
	p := g.P[g.Human]
	g.quietAge(p, 2)
	other := g.P[(g.Human+1)%len(g.P)]
	g.quietAge(other, 2)
	p.Diplomacy[other.ID], other.Diplomacy[p.ID] = 2, 2
	tc, otc := g.townCenter(p.ID), g.townCenter(other.ID)
	if tc == nil || otc == nil {
		return
	}
	place := func(owner int, c *Ent, toward *Ent) *Ent {
		dx, dy := toward.CX()-c.CX(), toward.CY()-c.CY()
		base := math.Atan2(dy, dx)
		for r := 6.0; r < 24; r++ {
			for k := 0; k < 24; k++ {
				ang := base + float64((k+1)/2)*0.26*float64(1-2*(k%2))
				x, y := int(c.CX()+math.Cos(ang)*r)-2, int(c.CY()+math.Sin(ang)*r)-2
				if g.CanPlace(g.P[owner], BMarket, x, y) {
					return g.PlaceBuilding(owner, BMarket, x, y, true)
				}
			}
		}
		return nil
	}
	m1, m2 := place(p.ID, tc, otc), place(other.ID, otc, tc)
	if m1 == nil || m2 == nil {
		return
	}
	h := &a.ui.hud
	h.sel = nil
	for _, e := range g.Ents {
		e.Sel = false
	}
	var carts []*Ent
	for i := 0; i < 5; i++ {
		c := g.SpawnUnit(p.ID, 128, m1.CX()+3+float64(i%2), m1.CY()+float64(i))
		g.CmdTrade(c, m2)
		carts = append(carts, c)
	}
	for i := 0; i < 400; i++ {
		g.Update(0.05)
	}
	carts[0].Sel = true
	h.sel = append(h.sel, carts[0])
	a.r.CenterOn(carts[0].X, carts[0].Y)
}

// shotWalls: 개발용. 사람 마을 둘레에 석벽·성문·목책·화포 망루를 지어 둔다.
// shotWonder60: 개발용 촬영 장면. 중심 회당 곁의 빈 터에 완성된 대기념물을 세운다
func (a *App) shotWonder60() {
	g := a.game
	p := g.P[g.Human]
	g.quietAge(p, 3)
	tc := g.townCenter(g.Human)
	cx, cy := int(tc.X), int(tc.Y)
	sz := bdefs[BWonder].Size
	for r := 6; r < 30; r++ {
		for _, d := range [][2]int{{r, 0}, {0, r}, {r, r}, {-r - sz, 0}, {0, -r - sz}} {
			x, y := cx+d[0], cy+d[1]
			if g.canPlaceFree(x, y, sz) {
				g.PlaceBuilding(g.Human, BWonder, x, y, true)
				g.rebuildGrid()
				a.r.CenterOn(float64(x+cx)/2+3, float64(y+cy)/2+3)
				return
			}
		}
	}
}

func (a *App) shotWalls() {
	g := a.game
	p := g.P[g.Human]
	g.quietAge(p, 3)
	for _, id := range []int{47, 64} {
		if !p.Civ.ancientArms() {
			p.Techs[id] = true
		}
	}
	g.refreshStats(p)
	tc := g.townCenter(g.Human)
	cx, cy := int(tc.X)+2, int(tc.Y)+2
	R := 8
	for i := -R; i <= R; i++ {
		for _, pt := range []Pt{{cx + i, cy - R}, {cx + i, cy + R}, {cx - R, cy + i}, {cx + R, cy + i}} {
			if g.Map.In(pt.X, pt.Y) && g.Map.Occ[g.Map.I(pt.X, pt.Y)] == 0 && g.Map.T[g.Map.I(pt.X, pt.Y)] != TWater {
				g.PlaceBuilding(g.Human, BWall, pt.X, pt.Y, true)
			}
		}
	}
	if b := g.PlaceGateOrder(p, BGate, cx-2, cy+R, 0, nil); b != nil {
		b.Built, b.HP, b.Progress = true, b.St.HP, 1
		g.occupy(b, true)
	}
	if b := g.PlaceGateOrder(p, BGate, cx+R, cy-2, 1, nil); b != nil {
		b.Built, b.HP, b.Progress = true, b.St.HP, 1
		g.occupy(b, true)
	}
	for i := -R - 3; i <= R+3; i++ {
		x, y := cx+i, cy+R+3
		if g.Map.In(x, y) && g.Map.Occ[g.Map.I(x, y)] == 0 && g.Map.T[g.Map.I(x, y)] != TWater {
			g.PlaceBuilding(g.Human, BPalisade, x, y, true)
		}
	}
	for _, d := range [][2]int{{-R - 2, -R - 2}, {R + 1, R + 1}} {
		x, y, _ := g.Map.FreeNear(cx+d[0], cy+d[1], false)
		g.PlaceBuilding(g.Human, BBombard, x, y, true)
	}
	for i := 0; i < 6; i++ {
		u := g.SpawnUnit(g.Human, 74, float64(cx-1+i%3)+0.5, float64(cy+R+1+i/3)+0.5)
		g.CmdMove(u, float64(cx), float64(cy+R-3))
	}
	g.rebuildGrid()
	a.r.CenterOn(float64(cx), float64(cy+3))
}

// shotTarget: 개발용. 내 군대가 적 유닛과 건물을 공격하도록 지정한 모습.
func (a *App) shotTarget() {
	g := a.game
	h := &a.ui.hud
	tc := g.townCenter(g.Human)
	cx, cy := tc.X+6, tc.Y+6
	h.sel = nil
	for i := 0; i < 5; i++ {
		u := g.SpawnUnit(g.Human, 38, cx+float64(i), cy)
		u.Sel = true
		h.sel = append(h.sel, u)
	}
	foe := (g.Human + 1) % len(g.P)
	en := g.SpawnUnit(foe, 77, cx+2, cy+6)
	en.Ord = OIdle
	b := g.PlaceBuilding(foe, BHouse, int(cx)+6, int(cy)+2, true)
	for i, u := range h.sel {
		if i < 3 {
			g.CmdAttack(u, en)
		} else {
			g.CmdAttack(u, b)
		}
	}
	h.markID, h.markT = b.ID, h.clock
	g.rebuildGrid()
	a.r.CenterOn(cx+3, cy+3)
}

// shotFire: 개발용. 불타는 건물, 쓰러진 유닛, 무너진 건물 잔해, 짓고 있는 건물.
// shotReserve: 기계화 예비대를 명령으로 불러 줄 세우고 적을 쏘게 한다(REALMS_SHOTT초 뒤 찍음)
func (a *App) shotReserve() {
	g := a.game
	tc := g.townCenter(g.Human)
	cx, cy := tc.X+6, tc.Y+3
	foe := (g.Human + 1) % len(g.P)
	codes := []string{"line tank", "breaching tank", "support aircraft", "rocket carrier", "mortar carrier", "escort helicopter", "ray infantry", "atomic infantry"}
	for i, c := range codes {
		g.Cheat(g.Human, c)
		e := g.Ents[len(g.Ents)-1]
		e.X, e.Y, e.Dir = cx+float64(i%4)*1.1, cy+float64(i/4)*1.6, 0.5
	}
	var foes []*Ent
	x, y, _ := g.Map.FreeNear(int(cx)+8, int(cy)+5, false)
	foes = append(foes, g.PlaceBuilding(foe, BCastle, x, y, true))
	for i := 0; i < 10; i++ {
		u := g.SpawnUnit(foe, []int{77, 4, 38, 74}[i%4], cx+7+float64(i%5)*0.8, cy-1+float64(i/5)*0.9)
		u.HP = 5000 // 찍는 동안 버티게
		foes = append(foes, u)
	}
	for i, e := range g.Ents {
		if e.Owner == g.Human && e.CheatUnit != "" {
			g.CmdAttack(e, foes[i%len(foes)])
		}
	}
	t := 1.2
	if v, err := strconv.ParseFloat(os.Getenv("REALMS_SHOTT"), 64); err == nil {
		t = v
	}
	for k := 0.0; k < t; k += 0.05 {
		g.Update(0.05)
	}
	if v, err := strconv.ParseFloat(os.Getenv("REALMS_SHOTNUKE"), 64); err == nil {
		// 핵 폭발 효과 확인용: 진행도 v(0~1)에서 멈춘 모습
		g.FX = append(g.FX, &FX{X: cx + 6, Y: cy + 4, Dur: 1000, T: v * 1000, Kind: 5}) // 길게 늘여 찍는 동안 멈춘 듯이
	}
	a.r.CenterOn(cx+3, cy+2.5)
	if z, err := strconv.ParseFloat(os.Getenv("REALMS_SHOTZOOM"), 64); err == nil {
		a.ui.hud.zoom = z
	}
}

func (a *App) shotFire() {
	g := a.game
	tc := g.townCenter(g.Human)
	cx, cy := int(tc.X)+2, int(tc.Y)+2
	tc.HP = tc.St.HP * 0.25
	foe := (g.Human + 1) % len(g.P)
	for i, k := range []BKind{BBarracks, BHouse, BMill} {
		x, y, _ := g.Map.FreeNear(cx+6+i*4, cy-6, false)
		b := g.PlaceBuilding(g.Human, k, x, y, true)
		b.HP = b.St.HP * (0.2 + 0.15*float64(i))
	}
	for i, prog := range []float64{0.05, 0.3, 0.55, 0.85} {
		x, y, _ := g.Map.FreeNear(cx-8+i*3, cy+7, false)
		b := g.PlaceBuilding(g.Human, BHouse, x, y, false)
		b.Progress, b.HP = prog, b.St.HP*prog
	}
	x, y, _ := g.Map.FreeNear(cx+7, cy+6, false)
	r := g.PlaceBuilding(foe, BBlacksmith, x, y, true)
	g.kill(r, g.Human)
	for i := 0; i < 8; i++ {
		id := []int{74, 4, 38, 77}[i%4]
		u := g.SpawnUnit(foe, id, float64(cx)+3+float64(i%4)*0.9, float64(cy)+4+float64(i/4)*0.9)
		u.Dir = float64(i) * 0.8
		g.kill(u, g.Human)
	}
	for t := 0.0; t < 3; t += 0.05 {
		g.Update(0.05)
	}
	g.rebuildGrid()
	a.r.CenterOn(float64(cx)+2, float64(cy)+1)
}
