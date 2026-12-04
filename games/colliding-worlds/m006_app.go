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
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const gameTitle = "충돌하는 세계 (The Colliding Worlds)"

var (
	shotInject                            bool
	pendingClick                          click
	shotPath, shotScene, shotCiv, shotMap string
	shotWarm                              float64
	shotAgeTo                             int
	shotFrames                            int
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
	sGalaxy
	sGalaxySetup
	sLang
	sColony
	sCampMode
)

type Config struct {
	FactionFamily string
	Setup         Settings `json:"-"`
	Mode          string
	MapType       string
	MapSize       int
	Difficulty    int
	StartRes      int
	StartAge      int
	PopLimit      int
	Reveal        int
	Speed         float64
	Treaty        int
	AllTech       bool
	RandStart     bool
	Ancient       bool
	Sandbox       bool
	Players       []PlayerSetup
	Fullscreen    bool
	UIScale       float64
	Done          map[string]bool

	SoundSet                   bool
	MusicVol, SfxVol, VoiceVol int
	Mute                       bool
	Lang                       string
}

const defaultUIScale = 1.14

func defaultConfig() Config {
	return Config{Mode: "random", MapType: sfDefaultMap, MapSize: 120, Difficulty: 1, PopLimit: 200, Speed: 1.7, UIScale: defaultUIScale,
		Players: []PlayerSetup{{CivKey: sfDefaultCiv(0), Human: true, Team: 0, Color: 0}, {CivKey: sfDefaultCiv(1), Team: 0, Color: 1}}}
}

func loadConfig() Config {
	b, _ := storageRead(configPath())
	return configFromData(b)
}

func configFromData(b []byte) Config {
	c := defaultConfig()
	if len(b) > 0 {
		json.Unmarshal(b, &c)
	}
	if len(c.Players) < 2 {
		c.Players = defaultConfig().Players
	}
	v22NormalizeConfig(&c)
	c.MapType = canonMapKey(c.MapType)
	if mapDefOf(c.MapType).Key != c.MapType {
		c.MapType = sfDefaultMap
	}
	if c.Speed == 0 {
		c.Speed = 1.7
	}
	if !c.SoundSet {
		c.SoundSet, c.MusicVol, c.SfxVol, c.VoiceVol = true, 6, 8, 8
	}
	if c.UIScale <= 0 || math.IsNaN(c.UIScale) || math.IsInf(c.UIScale, 0) {
		c.UIScale = defaultUIScale
	}
	if c.Done == nil {
		c.Done = map[string]bool{}
	}

	for k, v := range c.Done {
		for old, cur := range renamedCamps {
			if strings.HasPrefix(k, old+"/") {
				c.Done[cur+k[len(old):]] = v
			}
		}
	}
	return c
}

var renamedCamps = map[string]string{"코탄 칸": "쾨텐 칸"}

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

	civPick   int
	mission   int
	campDiff  int
	campExp   int
	campSel   int
	campTop   int
	campGuide bool
	demo      *Game
	demoT     float64
	frameTime float64
	recorded  bool

	saves   []SaveInfo
	loadSel int
	loadTop int
	loadAsk bool
	loadErr string

	gx     *Galaxy
	gxu    gxUI
	gxGame *Game
	colu   colonyUI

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
	if l := os.Getenv("CW_LANG"); l != "" {
		setLang(l)
	}
	a.speed = a.cfg.Speed
	if shotPath == "" {
		initSound(&a.cfg)
	}
	a.r = NewRenderer()
	a.ui.icons = map[iconKey]*ebiten.Image{}
	a.ui.r = a.r
	mw, mh := 1600, 900
	if mon := ebiten.Monitor(); mon != nil {
		mw, mh = mon.Size()
	}
	if mw < 2 || mh < 2 {
		mw, mh = 1600, 900
	}
	ebiten.SetWindowSize(int(float64(mw)*0.8), int(float64(mh)*0.8))
	ebiten.SetWindowSizeLimits(800, 520, -1, -1)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle(windowTitle())
	ebiten.SetWindowIcon(windowIcons())
	ebiten.SetFullscreen(a.cfg.Fullscreen)
	ebiten.SetTPS(60)
	a.startDemo()
	if err := ebiten.RunGame(a); err != nil && err != ebiten.Termination {

		if snd != nil && strings.Contains(err.Error(), "audio") && os.Getenv("CW_NOSOUND") == "" {
			a.cfg.save()
			if exe, e2 := os.Executable(); e2 == nil {
				cmd := exec.Command(exe, os.Args[1:]...)
				cmd.Env = append(os.Environ(), "CW_NOSOUND=1")
				cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
				if cmd.Start() == nil {
					return
				}
			}
		}
		log.Fatal(err)
	}
}

func (a *App) startDemo() {
	cs := sfCivs()
	mp := sfPlanets[int(time.Now().Unix())%len(sfPlanets)].Key
	s := Settings{Mode: "random", MapType: mp, MapSize: 96, Difficulty: 2, StartAge: 2, StartRes: 2, Reveal: 2, PopLimit: 200,
		Players: []PlayerSetup{{CivKey: cs[0].Key, Color: 0}, {CivKey: cs[len(cs)-1].Key, Color: 1}}}
	a.demo = NewGame(s)
	a.demo.P[0].AI.Passive, a.demo.P[1].AI.Passive = 120, 120
	a.r.Reset(a.demo)
	if tc := a.demo.townCenter(0); tc != nil {
		a.r.CenterOn(tc.CX()+6, tc.CY()+6)
	}
	a.demoT = 0
}

func (a *App) Layout(w, h int) (int, int) {
	s := platformScale(ebiten.Monitor().DeviceScaleFactor())
	if s <= 0 {
		s = 1
	}
	return int(math.Ceil(float64(w) * s)), int(math.Ceil(float64(h) * s))
}

func (a *App) Update() error {
	if a.quit {
		a.cfg.save()
		return ebiten.Termination
	}
	u := &a.ui
	x, y := ebiten.CursorPosition()
	u.mx, u.my = float64(x), float64(y)
	if shotMouse != nil {
		u.mx, u.my = a.r.ToScreen(shotMouse[0], shotMouse[1], 0)
	}
	if x, y, ok := a.shotTipAt(); ok {
		u.mx, u.my = x, y
	}
	if pendingClick.ok {
		u.clk, pendingClick = pendingClick, click{}
		u.mx, u.my = u.clk.x, u.clk.y
	}
	for _, b := range []ebiten.MouseButton{ebiten.MouseButtonLeft, ebiten.MouseButtonRight} {
		if inpututil.IsMouseButtonJustPressed(b) {
			u.clk = click{u.mx, u.my, b, true}
		}
	}
	u.keys = inpututil.AppendJustPressedKeys(u.keys)
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) || (inpututil.IsKeyJustPressed(ebiten.KeyEnter) && ebiten.IsKeyPressed(ebiten.KeyAlt)) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
		a.cfg.Fullscreen = ebiten.IsFullscreen()
	}
	switch a.scene {
	case sGalaxy, sColony:
		a.updateColonyCampaign()
	case sGame:
		h := &u.hud
		h.Update(u)
		if !h.menuOn {
			a.game.Update(1.0 / 60 * a.speed)
		}
		if g := a.game; g.Over && g.S.Campaign != nil && !a.recorded && strings.HasPrefix(g.WinText, "승리") {
			a.recorded = true
			a.cfg.Done[missionKey(g.S.Campaign.CI, g.S.Campaign.MI)] = true
			a.cfg.save()
		}
		if g := a.game; g.Over && a.gx != nil && a.gx.Cur != nil && !a.recorded {
			a.recorded = true
			a.gxBattleOver(strings.HasPrefix(g.WinText, "승리"))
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
			} else if a.scene == sGalaxySetup {
				a.scene = sCampMode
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
	a.ui.fantasyCampaign = (a.scene == sGalaxySetup && a.gxu.continent) || ((a.scene == sGalaxy || a.scene == sColony) && a.gx.isContinent())
	u := &a.ui
	b := screen.Bounds()
	u.W, u.H = b.Dx(), b.Dy()
	u.Sc = math.Max(0.7, math.Min(3.2, float64(u.H)/1080)) * a.cfg.UIScale
	screen.Fill(color.Black)
	switch a.scene {
	case sGame:
		u.hud.Draw(screen, u)
	case sColony:
		a.drawColony(screen)
		a.drawTooltipSimple(screen)
	case sGalaxy:
		a.drawGalaxy(screen)
		a.drawTooltipSimple(screen)
	default:
		a.drawBackdrop(screen)
		switch a.scene {
		case sMenu:
			a.drawMenu(screen)
		case sSetup:
			a.drawSetup(screen)
		case sCampaign:
			a.drawCampaignMode(screen)
		case sHelp:
			a.drawHelp(screen)
		case sLoad:
			a.drawLoad(screen)
		case sSound:
			a.drawSoundScene(screen)
		case sGalaxySetup:
			a.drawGalaxySetup(screen)
		case sLang:
			a.drawLangScene(screen)
		case sCampMode:
			a.drawCampaignMode(screen)
		}
		a.drawTooltipSimple(screen)
	}
	u.clk.ok = false
	u.keys = u.keys[:0]
	if shotPath != "" {
		a.shot(screen)
	}
	if shotInject {
		shotInject = false
		pendingClick = u.clk
		u.clk.ok = false
	}
	platformReady()
}

func (a *App) shot(screen *ebiten.Image) {
	shotFrames++
	a.shotG1Frame()
	a.shotG7Frame()
	a.shotG9Frame()
	a.shotG8Frame()
	a.r24zShotFrame()
	if shotScene == "civpick" {
		a.civPickTest()
		return
	}
	if shotScene == "colonyflow" || shotScene == "continentflow" {
		a.shotColonyFlow()
	}
	if shotScene == "civpickshot" {
		a.scene = sSetup
		a.civPick = 1
	}
	if shotFrames == 2 {
		switch shotScene {
		case "setup", "civpickshot":
			a.scene = sSetup
		case "campaign":
			a.scene = sCampaign
			if shotCiv != "Britons" {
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
		case "galaxy", "colony", "colonyadvanced", "colonyflow":
			civ := shotCiv
			if c := GD.CivByKey[civ]; c == nil || c.SF == nil {
				civ = sfCivs()[0].Key
			}
			a.gx = newGalaxy(civ, 4, 1, 42)
			a.gx.SelR = 0
			a.gxmShot()
			if os.Getenv("SHOT_GXSAVE") != "" {
				a.gx.save()
			}
			a.scene = sGalaxy
			if shotScene == "colony" || shotScene == "colonyadvanced" || shotScene == "colonyflow" {
				a.shotColony(shotScene == "colonyadvanced")
			}
		case "continent", "continentcity", "continentadvanced", "continentflow":
			civ := shotCiv
			if !v22FamilyAllowed(GD.CivByKey[civ], v22Fantasy) {
				civ = "sf_fva_valentine"
			}
			ck, cn, cseed := r24uShotWorld()
			a.gx = newContinent(civ, 5, 1, ck, cn, cseed)
			a.gxu.continent = true
			a.scene = sGalaxy
			a.r24uShotView()
			if shotScene != "continent" {
				a.shotColony(shotScene == "continentadvanced")
			}
		case "continentsetup":
			a.openContinent()
		case "campmode":
			a.openCampaignMode()
		case "galaxysetup":
			a.scene = sGalaxySetup
		case "lang":
			a.scene = sLang
		case "help":
			a.scene = sHelp
		case "mappick":
			a.scene = sSetup
			a.mapPick, a.mapCat, a.mapHov = true, indexOf(mapCats, mapDefOf("britain").Cat), "britain"
			if shotMap != "" {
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
		case "game", "stats", "ford", "walls", "diplo", "target", "fire", "trap", "ageup", "trade", "alltech", "occlude", "dirs", "army", "navy", "sfbattle", "cheats":
			a.cfg.Players[0].CivKey = shotCiv
			if shotMap != "" {
				a.cfg.MapType = shotMap
			}
			a.cfg.Reveal = 0
			a.cfg.AllTech = shotScene == "alltech"
			if shotScene == "ford" || shotScene == "walls" || shotScene == "trap" || shotScene == "trade" || os.Getenv("SHOT_REVEAL") != "" {
				a.cfg.Reveal = 2
			}
			mode0 := a.cfg.Mode
			if m := shotG1Mode(); m != "" {
				a.cfg.Mode = m
			}
			a.startSkirmish()
			a.cfg.Mode = mode0
			for a.game.Time < shotWarm {
				a.game.Update(0.05)
			}
			if shotScene == "stats" {
				a.ui.hud.statsOn = true
				a.ui.hud.statTab = 5
			}

			for _, e := range a.game.Kuli {
				if e.Owner == a.game.Human && e.T == EBuilding && e.BK == BTownCenter {
					a.r.CenterOn(e.CX()+3, e.CY()+3)
					e.Sel = true
				}
			}

			a.shotG1()
			if v := os.Getenv("SHOT_AT"); v != "" {
				var fx, fy float64
				fmt.Sscanf(v, "%f,%f", &fx, &fy)
				a.r.CenterOn(fx*float64(a.game.Map.W), fy*float64(a.game.Map.H))
			}
			if v, err := strconv.Atoi(os.Getenv("SHOT_MEGA")); err == nil {
				if x, y, ok := megaShotCenter(a.game, v); ok {
					a.r.CenterOn(x, y)
				}
			}
			if z, err := strconv.ParseFloat(os.Getenv("SHOT_ZOOM"), 64); err == nil && shotScene == "game" {
				a.ui.hud.zoom = z
			}
			if shotScene == "walls" {
				a.shotWalls()
			}
			if shotScene == "diplo" {
				a.ui.hud.diploOn = true
			}
			if shotScene == "trap" {
				a.shotTrap()
			}
			if shotScene == "trade" {
				a.shotTrade()
			}
			if shotScene == "alltech" {

				g := a.game
				p := g.P[g.Human]

				bk, age := BArchery, 3
				if v, err := strconv.Atoi(os.Getenv("SHOT_BK")); err == nil {
					bk = BKind(v)
				}
				if v, err := strconv.Atoi(os.Getenv("SHOT_AGE")); err == nil {
					age = v
				}
				g.quietAge(p, age)
				tc := g.townCenter(p.ID)
				x, y, _ := g.Map.FreeNear(int(tc.X)+6, int(tc.Y), false)
				for d := 0; d < 30 && !g.CanPlace(p, bk, x, y); d++ {
					x++
				}
				b := g.PlaceBuilding(p.ID, bk, x, y, true)
				for _, e := range g.Kuli {
					e.Sel = false
				}
				b.Sel = true
				a.ui.hud.sel = []*Ent{b}
				a.r.CenterOn(b.CX(), b.CY())
			}
			if shotScene == "ageup" {

				g := a.game
				if shotAgeTo > g.P[g.Human].Age {
					g.setAge(g.P[g.Human], shotAgeTo)
				}
			}
			if shotScene == "target" {
				a.shotTarget()
			}
			if shotScene == "dirs" {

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
			if shotScene == "occlude" {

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
			if shotScene == "sfbattle" {
				a.shotSFBattle()
			}
			if shotScene == "cheats" {
				a.ui.hud.cheatOn = true
			}
			a.shotG3()
			a.shotG6()
			a.shotG8()
			if shotScene == "ford" {

				m := a.game.Map
				hx, hy := float64(m.W)/2, float64(m.H)/2
				for _, e := range a.game.Kuli {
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
				if p := a.game.P[a.game.Human]; voidMap() && p.Civ.SF != nil {

					var ids []int
					for _, su := range p.Civ.SF.Units {
						if su.U != nil && su.U.Atk > 0 && su.Role != RWorker && su.H < 3.5 {
							ids = append(ids, su.ID)
						}
					}
					k := 0
					for dy := -7; dy <= 7 && len(ids) > 0; dy++ {
						for dx := -7; dx <= 7 && k < 10; dx++ {
							if m.At(best.X+dx, best.Y+dy) == TShallow && (dx+dy)%3 == 0 {
								a.game.SpawnUnit(p.ID, ids[k*5%len(ids)], float64(best.X+dx)+0.5, float64(best.Y+dy)+0.5)
								k++
							}
						}
					}
				}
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
		if p := os.Getenv("CW_TRDUMP"); p != "" {
			if f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
				for _, s := range trMissing() {
					fmt.Fprintf(f, "%q\n", s)
				}
				f.Close()
			}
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

func (a *App) drawMenu(dst *ebiten.Image) {
	u := &a.ui
	cx := float64(u.W) / 2
	u.textB(dst, "충돌하는 세계", cx, float64(u.H)*0.16, 56, colGold, alignCenter)
	u.text(dst, fmt.Sprintf("THE COLLIDING WORLDS · SF·판타지 실시간 전략 · %d개 진영 · %d종 유닛", len(sfCivs()), len(sfUnitByID)), cx, float64(u.H)*0.16+80*u.Sc, 17, colText, alignCenter)
	bw, bh := 360*u.Sc, 52*u.Sc
	y := float64(u.H) * 0.38
	items := []struct {
		label string
		f     func()
	}{
		{"캠페인", func() { a.openCampaignMode() }},
		{"일반 게임 (스커미시)", func() { a.scene = sSetup }},
		{"저장한 게임 불러오기", func() { a.openLoad() }},
		{"도움말 · 치트키", func() { a.scene = sHelp }},
		{"설정", func() { a.scene = sSound }},
		{"언어 · Language", func() { a.scene = sLang }},
		{"전체 화면 전환 (F11)", func() { ebiten.SetFullscreen(!ebiten.IsFullscreen()); a.cfg.Fullscreen = ebiten.IsFullscreen() }},
		{"끝내기", func() { a.quit = true }},
	}
	for _, it := range items {
		if u.button(dst, rect{cx - bw/2, y, bw, bh}, it.label, true) {
			it.f()
		}
		y += bh + 14*u.Sc
	}
	u.text(dst, "소설 시리즈(신성 연대기/마지막 기사단) 원작, 그 외는 타 작품에서 모티브를 얻은 독자 설정 · 글꼴: Noto Sans KR·JP·SC (OFL)", cx, float64(u.H)-34*u.Sc, 12, colTextDim, alignCenter)
}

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
	v22NormalizeConfig(c)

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
	familyRect := rect{r.X + 245*u.Sc, r.Y + 12*u.Sc, math.Min(370*u.Sc, r.W-270*u.Sc), 34 * u.Sc}
	fi := u.spinner(dst, familyRect, "진영 계열", []string{"SF", "판타지"}, boolInt(c.FactionFamily == v22Fantasy))
	nextFamily := ternS(fi == 1, v22Fantasy, v22Science)
	if nextFamily != c.FactionFamily {
		c.FactionFamily = nextFamily
		v22NormalizeConfig(c)
	}
	if u.hover(familyRect) {
		u.tooltip = append(u.tooltip[:0], "SF와 판타지는 별도로 대전합니다. 킹덤 본 함대는 양쪽에서 선택할 수 있습니다.", "모든 지도를 선택할 수 있으며, 통합 진영의 모든 병종을 함께 생산할 수 있습니다.")
	}

	lx := r.X + 24*u.Sc
	ly := r.Y + 70*u.Sc
	rowH := 46 * u.Sc
	lw := r.W*0.56 - 30*u.Sc
	u.text(dst, "플레이어", lx, ly-24*u.Sc, 14, colTextDim, alignLeft)
	remove := -1
	for i := range c.Players {
		ps := &c.Players[i]
		y := ly + float64(i)*rowH
		qs := rect{lx, y + 4*u.Sc, 30 * u.Sc, rowH - 12*u.Sc}
		vector.FillRect(dst, float32(qs.X), float32(qs.Y), float32(qs.W), float32(qs.H), rgba(playerColors[ps.Color%8], 255), false)
		if u.clicked(qs) {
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
		civName := "무작위 진영"
		if cv := GD.CivByKey[ps.CivKey]; cv != nil {
			civName = cv.Name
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

	ox := r.X + r.W*0.58
	ow := r.W*0.42 - 30*u.Sc
	oy := r.Y + 50*u.Sc
	sh := 40 * u.Sc
	gap := sh + 10*u.Sc
	realMap := mapDefOf(c.MapType).Mask != nil

	sh = 37 * u.Sc
	gap = sh + 8*u.Sc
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
	tac := c.Mode == tacMode // 전술 전투: 쓸 수 있는 지도만 보이고, 쓰지 않는 설정 대신 규칙을 적는다
	var mapNames, mapKeys []string
	for _, m := range mapTypes {
		if tac && !tacMapOK(m.Key) {
			continue
		}
		mapNames = append(mapNames, m.Name)
		mapKeys = append(mapKeys, m.Key)
	}
	lb := 92 * u.Sc
	c.MapType = mapKeys[u.spinner(dst, rect{ox, oy, ow - lb - 6*u.Sc, sh}, "지도", mapNames, indexOf(mapKeys, c.MapType))]
	if u.hover(rect{ox, oy, ow - lb, sh}) {
		d := mapDefOf(c.MapType)
		u.tooltip = append(u.tooltip[:0], d.Name+" ("+d.Cat+")", d.Desc)
	}
	if u.button(dst, rect{ox + ow - lb, oy, lb, sh}, "목록…", true) {
		a.mapPick = true
		a.mapCat = indexOf(mapCats, mapDefOf(c.MapType).Cat)
	}
	oy += gap
	if !tac {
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
	if !tac {
		c.StartRes = u.spinner(dst, rect{ox, oy, ow, sh}, "시작 자원", resNamesSet, clampi(c.StartRes, 0, 2))
		oy += gap
		c.StartAge = u.spinner(dst, rect{ox, oy, ow, sh}, "시작 기술 레벨", sfAgeNames, clampi(c.StartAge, 0, 3))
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
			trNames = append(trNames, fmt.Sprintf("%d분", t))
		}
	}
	c.Treaty = treatyVals[u.spinner(dst, rect{ox, oy, ow, sh}, "휴전", trNames, indexOf(treatyVals, c.Treaty))]
	oy += gap
	if tac {
		a.drawTacSetupNote(dst, rect{ox, oy, ow, 5*gap - 8*u.Sc})
	} else if c.Sandbox = u.spinner(dst, rect{ox, oy, ow, sh}, "샌드박스 모드", []string{"끔", "켬"}, boolInt(c.Sandbox)) == 1; u.hover(rect{ox, oy, ow, sh}) {
		u.tooltip = append(u.tooltip[:0], "샌드박스 모드",
			"컴퓨터가 끼어들지 않습니다. 모든 진영을 내가 조종합니다.",
			"게임 중 위쪽 '진영 전환' 단추(또는 Tab)로 조종할 진영을 바꿉니다.")
	}
	oy += gap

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

		bh = math.Max(18, (float64(u.H)-20-80*u.Sc)/float64(rows)-6*u.Sc)
		h = float64(rows)*(bh+6*u.Sc) + 80*u.Sc
	}
	r = rect{(float64(u.W) - w) / 2, (float64(u.H) - h) / 2, w, h}
	return
}

func pickerCivs() []*CivData {
	if sfOnly {
		family := v22Science
		if theApp != nil {
			family = theApp.cfg.FactionFamily
		}
		return v22FamilyCivs(family)
	}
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
	u.textB(dst, fmt.Sprintf("진영 선택 · %s", v22FamilyName(a.cfg.FactionFamily)), r.X+18*u.Sc, r.Y+14*u.Sc, 18, colGold, alignLeft)
	civs := pickerCivs()
	for i := 0; i < n; i++ {
		br := civPickerButton(u, i)
		name, key := "무작위", ""
		if i < len(civs) {
			name, key = civs[i].Name, civs[i].Key
		}
		if u.button(dst, br, name, true) {
			a.cfg.Players[a.civPick].CivKey = key
			a.civPick = -1
			return
		}
		if i < len(civs) && u.hover(br) {
			cv := civs[i]
			tip := []string{cv.Name + " — " + cv.Type}
			if f := cv.SF; f != nil {
				tip = append(tip, sfFranchiseName(f.Franchise)+" · "+f.Origin, f.Desc)
				tip = append(tip, "진영 보너스")
				tip = append(tip, cv.Bonuses...)
				tip = append(tip, "팀 보너스: "+cv.Team, "자신과 상호 동맹에 적용 · 동일 진영 팀 보너스는 중복되지 않음")
				tip = append(tip, fmt.Sprintf("유닛 %d종 · 기념물: %s", len(f.Units), cv.Wonder.Name))
				u.tooltip = append(u.tooltip[:0], tip...)
				continue
			}
			tip = append(tip, cv.Bonuses...)
			var uu string
			for j, x := range cv.UU {
				if j > 0 {
					uu += ", "
				}
				uu += x.Name
			}
			tip = append(tip, "고유 유닛: "+uu, "기념물: "+cv.Wonder.Name)
			u.tooltip = append(u.tooltip[:0], tip...)
		}
	}
	if u.clk.ok {
		a.civPick = -1
	}
}

func (a *App) startSkirmish() {
	c := a.cfg
	s := Settings{FactionFamily: c.FactionFamily, Mode: c.Mode, MapType: c.MapType, MapSize: c.MapSize, Difficulty: c.Difficulty, StartRes: c.StartRes, StartAge: c.StartAge,
		PopLimit: c.PopLimit, Reveal: c.Reveal, Speed: c.Speed, Treaty: float64(c.Treaty) * 60, RandStart: c.RandStart, Sandbox: c.Sandbox}
	s.Players = append([]PlayerSetup(nil), c.Players...)
	a.speed = c.Speed
	a.startGame(s)
}

func (a *App) startGame(s Settings) {
	s = v22PrepareSettings(s)
	a.lastSet = s
	a.game = NewGame(s)
	a.recorded = false
	a.ui.hud.init(a, a.game, a.r)
	a.scene = sGame
	a.demo = nil
}

func (a *App) loadGame(file string) error {
	g, err := LoadGameFrom(file)
	if err != nil {
		return err
	}
	a.game = g
	a.lastSet = g.S
	a.speed = g.S.Speed
	if a.speed <= 0 {
		a.speed = 1
	}
	a.recorded = g.Over
	a.ui.hud.init(a, g, a.r)
	a.scene = sGame
	a.demo = nil
	// LoadGameFrom already posts the "loaded" message
	if migLastDropped >= 0 {
		// converted once: keep it as a public save and drop the old file
		g.msg(migNotice(migLastDropped), hexc(0xf0d890))
		if _, err := SaveGameTo(g); err == nil {
			_ = DeleteSave(file)
		}
		migLastDropped = -1
	}
	return nil
}

func (a *App) restart() {
	s := a.lastSet
	if s.Campaign == nil {
		s.Seed = 0
	} else {
		s.Campaign = buildMission(s.Campaign.CI, s.Campaign.MI)
	}
	a.startGame(s)
}

func (a *App) toMenu() {
	if a.gx != nil && a.gx.Cur != nil {

		a.gxBattleOver(false)
		a.game = nil
		a.scene = sGalaxy
		return
	}
	if a.gx != nil && a.game != nil && a.gxGame == a.game {
		openCity := a.gx.isContinent() && a.game.Over && strings.HasPrefix(a.game.WinText, "승리") && len(a.gx.Pending) == 0
		a.game = nil
		a.scene = sGalaxy
		if openCity {
			a.openColony(a.gx.SelP, a.gx.SelR)
		}
		return
	}
	a.game = nil
	a.scene = sMenu
	a.startDemo()
}

func (a *App) nextMission() bool {
	m := a.game.S.Campaign
	if m == nil {
		return false
	}
	ci, mi := m.CI, m.MI+1
	if mi >= len(campData[ci].Ms) {
		return false
	}
	a.campSel, a.mission = ci, mi
	a.startGame(buildMission(ci, mi).Settings(a.campDiff))
	return true
}

var helpLines = []string{
	"[조작] 왼쪽 클릭/끌기: 선택 · 두 번 클릭: 같은 유닛 모두 · 오른쪽 클릭: 이동/공격/채집/건설/집결지",
	"[카메라] 화살표·화면 가장자리·가운데 버튼 끌기: 이동 · 휠: 확대/축소 · 미니맵 클릭: 이동",
	"[명령 칸] Q W E R T / A S D F G / Z X C V B 가 명령 칸 위치와 같습니다. Shift+생산: 5개씩",
	"[단축키] H 마을 회관 · . 노는 주민 · , 노는 군사 · Ctrl+숫자 부대 지정 · 숫자 부대 선택(두 번: 이동)",
	"Space 공격받는 곳으로 · Del 삭제 · F1 문명 정보 · F2 통계 · F3 일시 정지 · F4 목표 · F5 저장 · F6 외교 · F10/Esc 메뉴 · F11 전체 화면",
	"[주둔] 군사·주민을 고르고 성·탑·마을 회관 등에 Alt+오른쪽 클릭(또는 '주둔' 명령). 마을 종: 주민 모두 대피 · 수송선: 오른쪽 클릭으로 태우고 땅을 눌러 내리기",
	"[가축] 양 근처로 유닛을 보내면 내 것이 됩니다. 주민으로 내 양을 오른쪽 클릭하면 잡아서 식량을 모읍니다.",
	"[지형] 깊은 물은 배만, 땅은 땅 유닛만 다닙니다. 얕은 여울(밝은 청록색 물)은 걸어서 건널 수 있고 배는 지나가지 못합니다.",
	"[저장] 게임 중 F5 또는 메뉴 → 게임 저장. 메인 메뉴 '저장한 게임 불러오기'에서 이어 합니다.",
	"[성벽] 성벽은 누른 채 끌어 한 줄로 짓습니다. 성문은 R로 방향을 바꾸고 내 성벽 위에 놓을 수 있으며, 아군만 지나갑니다(잠그기 가능).",
	"[대형·외교] 여러 군사 유닛을 고르면 명령 칸에서 횡대·엇갈린 대형·방진·측면 대형을 고릅니다. F6: 외교(동맹·중립·적, 공물).",
	"[공성] 트레뷰셋은 설치해야 공격합니다(약 4초). 공성추에는 보병 5기까지 태울 수 있고 태운 수만큼 빨라집니다.",
	"[공성] 동아시아 문명은 망고넬 대신 신기전 화차를 만듭니다. 일반 군사 건물에서도 지역 유닛(경장 투창 기병·계약 용병 보병·화창 기병 등)이 나오고, 베르베르·이탈리아·베트남의 동맹은 그 팀 보너스 유닛을 함께 씁니다.",
	"[국왕 시해] 왕은 성 안에서 시작하고, 성이 무너지면 다른 건물로 달아나 숨습니다. [모든 기술] 일반 게임 설정에서 고르면 모든 문명이 일반 유닛·기술을 모두 씁니다.",
	"[교역] 시장에서 교역 마차, 부두에서 교역선(봉건 시대)을 만들고 다른 플레이어(동맹·중립·적 모두)의 시장(부두)을 오른쪽 클릭하면 내 시장(부두)과 오가며 금을 나릅니다. 멀수록 한 번에 많이 법니다. 시장의 '대상' 연구로 교역 유닛이 빨라집니다.",
	"[어획 장치] 어선을 고르고 '어획 장치'(목재 100, 부두 필요)를 물 위에 지으면 바다 농장처럼 식량 710을 냅니다. 고갈되면 남아 있으니 어선으로 오른쪽 클릭하거나 '수리'를 눌러 목재 100으로 고쳐 다시 씁니다('자동 수리' 가능).",
	"[소리] 효과음·대사·배경음악은 모두 실행 중에 합성합니다. 메인 메뉴 또는 게임 메뉴(F10)의 '설정'에서 음량과 화면 글자 크기를 조절합니다.",
	"[캠페인] 모든 캠페인은 실제 역사를 바탕으로 새로 쓴 시리즈입니다(같은 인물의 이야기는 한 캠페인에). 임무 소개 화면의 '공략 보기', 게임 메뉴의 '임무 공략'에서 공략을 봅니다. [시작 위치] 일반 게임 설정의 '시작 위치'에서 고정(실제 지형은 역사 속 자리, 그 밖의 지도는 고른 원형 배치)·무작위를 고릅니다. 무작위는 매 게임 새 자리에서 시작하고, 팀전이면 같은 팀이 서로 가까이 모입니다.",
	"[전투] 군사 유닛의 '제자리 지키기'를 켜면 쫓아가지 않고 사거리 안의 적만 칩니다. [경제] 제분소·부두의 '자동 재건설'로 고갈된 농장·어획 장치를 저절로 다시 짓습니다(켜고 끌 수 있음).",
	"[고대 문명] 일반 게임 설정의 '문명: 고대 문명 ▶'으로 고대 게임(석기·도구·청동기·철기 시대, 화약 없음)을 고릅니다. 캠페인의 '고대 문명' 탭은 대륙별 캠페인과 따로 묶은 고대 캠페인 16개입니다.",
	"[고유 건물] 해외 상관(포르투갈)·대상 숙소(힌두스탄·페르시아)·변경 보루(불가리아)는 따로 짓고, 장원 농가(폴란드)·정착지(잉카 등)·주탑(시칠리아)·성벽 교회(아르메니아·조지아)·항구(말레이)는 일반 건물 대신 짓습니다. 짐수레는 움직이는 하차 장소입니다.",
	"[화면] 건물 뒤에 가린 유닛은 가린 부분만 플레이어 색 실루엣으로 보입니다. 유닛은 16방향·걷기 8장으로 움직입니다. 성주 시대부터 마을 중심 건물 둘레에 돌 포장이 깔립니다.",
	"[고유 유닛] 신기전 궁병(조선)의 화살은 반드시 맞고 3초 동안 불태웁니다. 팔라 왕실 근위 전차는 명령 단추로 근접·원거리 모드를 바꾸고(컴퓨터는 상대에 맞춰 스스로 바꿈), 차르 기마 근위대는 말이 쓰러지면 도보로 다시 일어섭니다.",
	"[요나라 목장] 요나라는 농장 대신 목장(4×4칸, 목재 110, 가축 3마리×식량 115, 목동 2명)을 짓습니다. 제분소의 가축화·유목·계절 이동 방목으로 가축이 늘어납니다.",
	"[치트] Enter로 채팅창을 열고 입력합니다.",
	"grant food — 식량 +10000 · grant wood — 나무 +10000 · grant gold — 금 +10000 · grant stone — 석재 +10000",
	"grant all — 모든 자원 +100000 · reveal map — 지도 밝히기 · lift fog — 전장의 안개 제거 · instant work — 즉시 건설·채집·생산",
	"무적 (또는 invincible) — 내 유닛·건물 무적 · age up — 시대 발전",
	"win now — 즉시 승리 · resign — 항복 · self destruct — 자폭 · clear enemies — 모든 적 제거 · remove player # — #번 플레이어 제거",
	"[충돌하는 세계 치트] supply food / supply fiber / supply aether / supply ore — 자원 +10000 · instant ops — 즉시 건설·훈련·연구 · scan sector — 지도 탐색 · clear fog — 안개 제거",
	"claim victory — 승리 · order surrender — 모든 적 파괴 · boost firepower · focus forward batteries · free energy · fast interceptors · dismiss rival # — #번 플레이어 제거",
	"daybreak wing · silverwing trader · boundless citadel · star king citadel · sirius citadel · first light storm · azure dragon — 신성 연대기 함선·기동 요새 소환",
}

var helpScroll float64

func (a *App) drawHelp(dst *ebiten.Image) {
	u := &a.ui
	pw := math.Min(float64(u.W)-40*u.Sc, 1300*u.Sc)
	ph := math.Min(float64(u.H)-40*u.Sc, 720*u.Sc)
	r := rect{(float64(u.W) - pw) / 2, (float64(u.H) - ph) / 2, pw, ph}
	u.panel(dst, r)
	u.textB(dst, "도움말 · 치트키", r.X+24*u.Sc, r.Y+18*u.Sc, 22, colGold, alignLeft)

	top, bottom := r.Y+62*u.Sc, r.Y+r.H-86*u.Sc
	fs := 15.0
	var lines []string
	var gaps []bool
	total := 0.0
	for ; fs >= 12; fs-- {
		lines, gaps, total = nil, nil, 0
		for _, l := range helpLines {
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
	if _, wy := ebiten.Wheel(); wy != 0 {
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

	a.cfg.Players[1].CivKey = "Britons"
	if civTestI == 0 {
		a.cfg.Players[1].CivKey = "Franks"
	}
	a.civPick = 1
	b := civPickerButton(u, civTestI)
	u.clk = click{b.X + b.W/2, b.Y + b.H/2, ebiten.MouseButtonLeft, true}
	shotInject = true
}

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
	u.text(dst, "저장 위치: "+saveDir(), r.X+r.W-24*u.Sc, r.Y+26*u.Sc, 12, colTextDim, alignRight)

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
	if _, wy := ebiten.Wheel(); wy != 0 && u.mx >= r.X && u.mx < r.X+listW+24*u.Sc {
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
		sub := modeName(s.Meta.Mode) + " · " + mapName(s.Meta.MapType) + " · " + s.Meta.Civ + " · " + fmtClock(s.Meta.GameTime)
		if s.Meta.Campaign != "" {
			sub = s.Meta.Campaign + " · " + fmtClock(s.Meta.GameTime)
		}
		u.textB(dst, title, br.X+14*u.Sc, br.Y+6*u.Sc, 15, colText, alignLeft)
		u.text(dst, u.clip(sub, br.W-28*u.Sc, 12, false), br.X+14*u.Sc, br.Y+28*u.Sc, 12, colTextDim, alignLeft)
	}
	if len(a.saves) > rows {
		u.text(dst, fmt.Sprintf("%d–%d / %d (마우스 휠로 넘기기)", a.loadTop+1, min(len(a.saves), a.loadTop+rows), len(a.saves)),
			r.X+24*u.Sc, top+float64(rows)*rowH+4*u.Sc, 12, colTextDim, alignLeft)
	}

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
		line("내 문명", s.Meta.Civ)
		line("게임 시간", fmtClock(s.Meta.GameTime))
		u.text(dst, "참가자", dx, y, 14, colTextDim, alignLeft)
		for j, p := range s.Meta.Players {
			u.text(dst, fmt.Sprintf("%d. %s", j+1, p), dx+130*u.Sc, y+float64(j)*22*u.Sc, 14, colText, alignLeft)
		}
	}
	if a.loadErr != "" {
		u.text(dst, a.loadErr, r.X+24*u.Sc, r.Y+r.H-96*u.Sc, 14, colRed, alignLeft)
	}
	bw, bh := 200*u.Sc, 46*u.Sc
	by := r.Y + r.H - bh - 22*u.Sc
	if u.button(dst, rect{r.X + r.W - bw - 24*u.Sc, by, bw, bh}, "불러오기", len(a.saves) > 0) {
		if err := a.loadGame(a.saves[a.loadSel].File); err != nil {
			a.loadErr = "불러오지 못했습니다: " + err.Error()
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
				a.loadErr = "지우지 못했습니다: " + err.Error()
			}
			a.saves = ListSaves()
			a.loadAsk = false
		}
		if u.button(dst, rect{cr.X + cw - qb - 30*u.Sc, cr.Y + ch - 66*u.Sc, qb, 44 * u.Sc}, "취소", true) {
			a.loadAsk = false
		}
	}
}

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
		c := sfTerrainMini(t)
		if len(m.Relief) > 0 {
			x, y := float64(i%m.W), float64(i/m.W)
			c = c.Scale(1 + .40*(m.groundZ(x+1, y+1)-m.groundZ(x, y)))
			if m.Occ[i] == megaOcc {
				c = c.Scale(.45)
			}
		}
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

	// Category tabs: one row while they fit at full width, otherwise two rows.
	tabX0 := r.X + 150*u.Sc
	if tw0, _ := u.measure("지도 선택", 20, true); r.X+34*u.Sc+tw0 > tabX0 {
		tabX0 = r.X + 34*u.Sc + tw0 // longer titles in other languages
	}
	tabRows, perRow := 1, len(mapCats)
	tabGap := 8 * u.Sc
	tw := 150 * u.Sc
	if float64(perRow)*(tw+tabGap) > r.X+r.W-20*u.Sc-tabX0 {
		tabRows, perRow = 2, (len(mapCats)+1)/2
		tw = (r.X + r.W - 20*u.Sc - tabX0 - float64(perRow-1)*tabGap) / float64(perRow)
	}
	tabH := 36 * u.Sc
	if tabRows > 1 {
		tabH = 30 * u.Sc
	}
	for i, cat := range mapCats {
		n := 0
		for _, d := range mapDefs {
			if d.Cat == cat && tacPickOK(c.Mode, d.Key) {
				n++
			}
		}
		tr := rect{tabX0 + float64(i%perRow)*(tw+tabGap), r.Y + 12*u.Sc + float64(i/perRow)*(tabH+tabGap), tw, tabH}
		if i == a.mapCat {
			vector.FillRect(dst, float32(tr.X-3), float32(tr.Y-3), float32(tr.W+6), float32(tr.H+6), colGoldDim, false)
		}
		if u.button(dst, tr, fmt.Sprintf("%s (%d)", cat, n), true) {
			a.mapCat = i
		}
	}

	gx, gy := r.X+20*u.Sc, r.Y+20*u.Sc+float64(tabRows)*(tabH+tabGap)+4*u.Sc
	gw := r.W*0.6 - 30*u.Sc
	cols := 3
	bw := (gw - float64(cols-1)*8*u.Sc) / float64(cols)
	bh := 40 * u.Sc
	var list []*MapDef
	for i := range mapDefs {
		if mapDefs[i].Cat == mapCats[a.mapCat] && tacPickOK(c.Mode, mapDefs[i].Key) {
			list = append(list, &mapDefs[i])
		}
	}
	rows := (len(list) + cols - 1) / cols
	if avail := r.Y + r.H - 72*u.Sc - gy; float64(rows)*(bh+8*u.Sc) > avail {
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
	if d.Mask != nil {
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

func (a *App) shotArmy(navy bool) {
	g := a.game
	p := g.P[g.Human]
	g.quietAge(p, 3)
	tc := g.townCenter(p.ID)
	if navy {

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
		keys := []string{"wgalley", "galleon", "uu2", "galley"}
		if ks := os.Getenv("SHOT_UNITS"); ks != "" && p.Civ.SF != nil {
			keys = strings.Split(ks, ",")
		}
		for i, k := range keys {
			id := unitID(p.Civ, k)
			if f := p.Civ.SF; f != nil && f.byKey[k] != nil {
				id = f.byKey[k].ID
			}
			if u := GD.Units[id]; u == nil || u.Cat != "ship" {
				continue
			}
			e := g.SpawnUnit(p.ID, id, cx-2.6+float64(i%2)*5.2, cy-2.4+float64(i/2)*4.6)
			e.Dir = -0.35
		}
		a.r.CenterOn(cx, cy+0.5)
		return
	}
	cx, cy := tc.X+7, tc.Y-1
	for i, k := range []string{"villager", "longsword", "spear", "archer", "skirm", "knight", "cavarcher", "uu"} {
		id := unitID(p.Civ, k)
		if GD.Units[id] == nil {
			continue
		}
		for j := 0; j < 3; j++ {
			x, y := cx+float64(j)*0.9+float64(i%2)*0.45, cy+float64(i)*0.85
			if k == "knight" || k == "cavarcher" {
				x += float64(j) * 0.4
			}
			e := g.SpawnUnit(p.ID, id, x, y)
			e.Dir = 0.6
		}
	}
	a.r.CenterOn(cx+1.5, cy+3.5)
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
	for _, e := range g.Kuli {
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
	for _, e := range g.Kuli {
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

func (a *App) shotWalls() {
	g := a.game
	p := g.P[g.Human]
	g.quietAge(p, 3)
	for _, id := range []int{47, 64} {
		p.Techs[id] = true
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
