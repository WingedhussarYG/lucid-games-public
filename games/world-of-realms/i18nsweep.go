package main

import (
	"fmt"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// 개발용 미번역 수집: REALMS_I18N_MISS=miss.txt ./realms -lang en -shot x.png -shotscene i18nsweep
// 화면에 나올 수 있는 글을 한 번씩 그리거나 T로 거쳐, 번역 목록에 없는 한국어 조각을 모은다(lang.go dumpMisses).
//  1) 메뉴·설정·문명/지도 고르기·도움말·소리·캠페인 화면: 마우스를 격자로 옮기며 그려 툴팁까지 거친다.
//  2) 모든 문명(중세·고대) × 암흑·통치 개혁기: 모든 건물·유닛의 명령 단추 글·툴팁·정보 칸, 문명 정보·통계·외교·메뉴 창.
//  3) 모든 캠페인 임무: 소개·목표·세력·영웅·공략·대사·승패 문구.
// 한 프레임에 너무 많이 그리면 그리기 명령이 쌓여 메모리가 넘치므로, 일을 잘게 나눠 프레임마다 조금씩 한다.
// -shotciv 를 주면 그 문명 하나만 돈다(빠른 확인용).

var (
	sweepQ     []func()
	sweepImg   *ebiten.Image
	sweepInit  bool
	sweepDone  int
	sweepSeen  = map[[2]bool]bool{} // 시대 구분(고대 여부)마다 처음 한 번만 모든 유닛
	sweepSaved int
)

// sweepSaveMisses: 지금까지 모은 미번역 조각을 <REALMS_I18N_MISS>.part 에 덮어 쓴다.
func sweepSaveMisses() {
	p := os.Getenv("REALMS_I18N_MISS")
	if p == "" {
		return
	}
	missMu.Lock()
	keys := make([]string, 0, len(missLog))
	for k := range missLog {
		keys = append(keys, strings.ReplaceAll(k, "\n", "\\n"))
	}
	missMu.Unlock()
	sort.Strings(keys)
	os.WriteFile(p+".part", []byte(strings.Join(keys, "\n")+"\n"), 0o644)
}

func (a *App) i18nSweep(screen *ebiten.Image) {
	u := &a.ui
	if shotFrames < 3 {
		a.scene = sMenu
		return
	}
	if !sweepInit {
		sweepInit = true
		sweepImg = ebiten.NewImage(u.W, u.H)
		a.sweepPlan()
	}
	t0 := time.Now()
	for len(sweepQ) > 0 && time.Since(t0) < 40*time.Millisecond {
		f := sweepQ[0]
		sweepQ = sweepQ[1:]
		f()
		sweepDone++
		if sweepDone%100 == 0 { // 그때그때 만든 그림을 풀어 준다(Go 힙이 작아 GC가 늦으면 그래픽 메모리가 쌓인다)
			runtime.GC()
		}
	}
	if sweepDone/500 != sweepSaved { // 도중에 죽어도 남도록 미번역 목록을 그때그때 적는다
		sweepSaved = sweepDone / 500
		sweepSaveMisses()
	}
	if os.Getenv("REALMS_SWEEP_LOG") != "" || sweepDone%2000 < 40 || len(sweepQ) == 0 {
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		rss := ""
		if b, err := os.ReadFile("/proc/self/statm"); err == nil {
			var vs, rs int
			fmt.Sscan(string(b), &vs, &rs)
			rss = fmt.Sprintf(", RSS %d MB", rs*4/1024)
		}
		fmt.Printf("i18nsweep: %d 끝 / %d 남음 (힙 %d MB%s)\n", sweepDone, len(sweepQ), ms.HeapAlloc>>20, rss)
	}
	if len(sweepQ) == 0 {
		missMu.Lock()
		fmt.Printf("i18nsweep: 번역 없는 조각 %d개\n", len(missLog))
		missMu.Unlock()
		a.quit = true
	}
}

func sweepAdd(f ...func()) { sweepQ = append(sweepQ, f...) }

// sweepScan: 마우스를 r 안에서 step 간격으로 옮기며 draw(준비 포함)를 불러 툴팁 글까지 번역을 거친다.
func (a *App) sweepScan(r rect, step float64, draw func()) {
	u := &a.ui
	for y := r.Y + step/2; y < r.Y+r.H; y += step {
		for x := r.X + step/2; x < r.X+r.W; x += step {
			sweepAdd(func() {
				u.mx, u.my = x, y
				if n, err := strconv.Atoi(os.Getenv("REALMS_SWEEP_TRACE")); err == nil && sweepDone >= n {
					fmt.Printf("trace %d: scene %d mouse %.0f,%.0f\n", sweepDone, a.scene, x, y)
				}
				u.tooltip = u.tooltip[:0]
				draw()
				for _, t := range u.tooltip {
					T(t)
				}
				u.tooltip = u.tooltip[:0]
			})
		}
	}
}

func (a *App) sweepPlan() {
	u := &a.ui
	dst := sweepImg
	full := rect{0, 0, float64(u.W), float64(u.H)}
	only := os.Getenv("REALMS_SWEEP_ONLY") // screens·civs·camps 중 하나만(개발용)
	if only == "civs" {
		goto civs
	}
	if only == "camps" {
		goto camps
	}
	// 1) 게임 밖 화면
	for _, sc := range []scene{sMenu, sHelp, sSound, sSetup} {
		for _, anc := range []bool{false, true} {
			if anc && sc != sSetup {
				continue
			}
			a.sweepScan(full, 24, func() {
				a.scene, a.cfg.Ancient, a.civPick, a.mapPick = sc, anc, -1, false
				switch sc {
				case sMenu:
					a.drawMenu(dst)
				case sSetup:
					a.drawSetup(dst)
				case sHelp:
					a.drawHelp(dst)
				case sSound:
					a.drawSoundScene(dst)
				}
			})
		}
	}
	for i := 0; i < 80; i++ { // 도움말은 끝까지 넘겨 가며(drawHelp가 끝에서 멈춰 세우므로 횟수로 센다)
		sweepAdd(func() {
			a.scene = sHelp
			helpScroll = float64(i) * 250
			a.drawHelp(dst)
			helpScroll = 0
		})
	}
	// 문명 고르기: 단추마다 툴팁(문명 설명)
	for _, anc := range []bool{false, true} {
		sweepAdd(func() {
			a.scene, a.cfg.Ancient, a.civPick = sSetup, anc, 1
			for i := range pickerCivs() {
				b := civPickerButton(u, i)
				u.mx, u.my = b.X+b.W/2, b.Y+b.H/2
				u.tooltip = u.tooltip[:0]
				a.drawSetup(dst)
				for _, t := range u.tooltip {
					T(t)
				}
			}
			a.civPick = -1
		})
	}
	// 지도 고르기(분류마다 그리고, 툴팁 글은 아래에서 직접). 미리보기를 만드느라 무거워 분류마다 나눈다.
	for i := range mapCats {
		sweepAdd(func() {
			a.scene, a.cfg.Ancient, a.mapPick, a.mapCat = sSetup, false, true, i
			a.drawSetup(dst)
			a.mapPrev = map[string]*ebiten.Image{}
			runtime.GC()
		})
	}
	sweepAdd(func() {
		a.mapPick, a.cfg.Ancient = false, false
		for _, m := range gameModes {
			T(m.Name)
			T(m.Desc)
		}
		for _, d := range mapDefs {
			T(d.Name + " (" + d.Cat + ")")
			T(d.Desc)
		}
	})
	if only == "screens" {
		return
	}
	// 2) 문명마다 게임
civs:
	for ci, c := range GD.Civs {
		if shotCiv != "" && shotCiv != "all" && c.Key != shotCiv {
			continue
		}
		var part, parts int // REALMS_SWEEP_PART=i/n: n개로 나눠 i번째 몫만(여러 프로세스로 나눠 돌릴 때)
		if _, err := fmt.Sscanf(os.Getenv("REALMS_SWEEP_PART"), "%d/%d", &part, &parts); err == nil && parts > 0 && ci%parts != part {
			continue
		}
		for _, anc := range []bool{false, true} {
			if civAllowed(c, anc) {
				first := !sweepSeen[[2]bool{anc, false}]
				sweepSeen[[2]bool{anc, false}] = true
				a.sweepCiv(c, anc, first)
			}
		}
	}
	if only == "civs" {
		return
	}
	// 3) 캠페인
camps:
	a.sweepCampaigns()
}

// sweepSel: 고른 것의 명령 단추(모든 쪽)·툴팁·정보 칸
func (a *App) sweepSel(sel []*Ent) {
	u := &a.ui
	h := &u.hud
	for _, e := range h.g.Ents {
		e.Sel = false
	}
	for _, e := range sel {
		e.Sel = true
	}
	h.sel = sel
	for page := 0; page < 3; page++ {
		h.page = page
		for _, c := range h.commands(u) {
			T(c.Label)
			hk := ""
			if c.Pos >= 0 && c.Pos < len(gridKeys) {
				hk = string(gridKeys[c.Pos])
			}
			if hk != "" {
				T(c.Name + " (" + hk + ")")
			} else {
				T(c.Name)
			}
			T(c.Desc)
			if c.Why != "" {
				T("※ " + c.Why)
			}
		}
	}
	h.page = 0
	h.drawInfo(sweepImg, u, h.infoRect(u))
}

// sweepCiv: 한 문명으로 게임을 열어 건물·유닛·창을 모두 거친다. first면 모든 유닛·막대 훑기까지.
func (a *App) sweepCiv(civ *CivData, anc, first bool) {
	u := &a.ui
	h := &u.hud
	dst := sweepImg
	var bx, by int
	var ids []int
	sweepAdd(func() {
		a.cfg.Players[0].CivKey = civ.Key
		a.cfg.Ancient = anc
		a.cfg.Reveal = 2
		a.cfg.Mode = "random"
		a.startSkirmish()
		a.scene = sGame
		g := a.game
		tc := g.townCenter(g.Human)
		bx, by = int(tc.X)+8, int(tc.Y)
		units := map[int]bool{83: true}
		for _, id := range civ.Units {
			units[id] = true
		}
		for _, uu := range civ.UU {
			units[uu.ID], units[uu.Elite] = true, true
		}
		if first {
			for id := range GD.Units {
				units[id] = true
			}
		}
		ids = ids[:0]
		for id := range units {
			if GD.Units[id] != nil {
				ids = append(ids, id)
			}
		}
		sort.Ints(ids)
	})
	for _, age := range []int{0, 3} {
		sweepAdd(func() {
			g := a.game
			g.quietAge(g.P[g.Human], age)
			for k := BKind(0); k < NumBKinds; k++ {
				b := g.PlaceBuilding(g.Human, k, bx, by, true)
				a.sweepSel([]*Ent{b})
				b.Dead = true
			}
			b := g.PlaceBuilding(g.Human, BTownCenter, bx, by+6, false) // 짓는 중
			a.sweepSel([]*Ent{b})
			b.Dead = true
		})
		var mil []*Ent
		for c0 := 0; c0 < len(GD.Units)+1; c0 += 25 { // 25개씩 나눠서(그리기 명령이 쌓이지 않게)
			sweepAdd(func() {
				g := a.game
				for i := c0; i < c0+25 && i < len(ids); i++ {
					e := g.SpawnUnit(g.Human, ids[i], float64(bx)-3, float64(by)+3)
					if e == nil {
						continue
					}
					a.sweepSel([]*Ent{e})
					if !e.IsVillager() && len(mil) < 12 {
						mil = append(mil, e)
					} else {
						e.Dead = true
					}
				}
			})
		}
		sweepAdd(func() {
			if len(mil) > 1 { // 여러 유닛(대형 명령)
				a.sweepSel(mil[:2])
				a.sweepSel(mil)
			}
			for _, e := range mil {
				e.Dead = true
			}
			mil = nil
		})
	}
	sweepAdd(func() { // 자연물·다른 플레이어 것(정보 칸)
		g := a.game
		seen := map[string]bool{}
		for _, e := range g.Ents {
			if e.Dead || e.Owner == g.Human {
				continue
			}
			k := fmt.Sprint(e.T, e.BK, e.Owner > 0)
			if e.U != nil {
				k += e.U.Name
			}
			if !seen[k] {
				seen[k] = true
				h.sel = []*Ent{e}
				h.drawInfo(dst, u, h.infoRect(u))
			}
		}
		h.sel = nil
	})
	if first { // 중심 회당을 고른 채 아래·위 막대에 마우스를 대 본다
		a.sweepScan(rect{0, float64(u.H) - 200*u.Sc, float64(u.W), 200 * u.Sc}, 10, func() {
			g := a.game
			h.sel = []*Ent{g.townCenter(g.Human)}
			h.drawBottom(dst, u)
		})
		a.sweepScan(rect{0, 0, float64(u.W), 34 * u.Sc}, 6, func() { h.drawTop(dst, u) })
	}
	sweepAdd(func() { // 창들
		g := a.game
		h.civInfo = true
		h.drawCivInfo(dst, u)
		h.civInfo = false
		h.statsOn = true
		for h.statTab = 0; h.statTab < 6; h.statTab++ {
			h.drawStats(dst, u)
		}
		h.statsOn, h.statTab = false, 0
		h.drawDiplo(dst, u)
		h.menuOn = true
		h.drawMenu(dst, u)
		h.drawSoundPanel(dst, u)
		h.menuOn, h.sndOn = false, false
		for _, w := range []string{"승리! 모든 적을 물리쳤습니다.", "패배. 대기념물이 무너졌습니다.", "패배. 남은 플레이어가 모두 동맹입니다."} {
			g.Over, g.WinText = true, w
			h.drawGameOver(dst, u)
		}
		g.Over, g.WinText = false, ""
		h.drawMessages(dst, u)
	})
}

// sweepCampaigns: 모든 임무의 글과 캠페인 화면
func (a *App) sweepCampaigns() {
	dst := sweepImg
	sweepAdd(func() { a.game, a.scene = nil, sCampaign })
	for ci, c := range campData {
		for mi := range c.Ms {
			sweepAdd(func() {
				a.scene = sCampaign
				a.campExp, a.campSel, a.mission = indexOf(continents, c.Cont), ci, mi
				T(c.Name)
				T(c.Desc)
				T(c.Era)
				for _, gd := range []bool{false, true} {
					a.campGuide = gd
					a.drawCampaign(dst)
				}
				a.campGuide = false
				sweepMission(buildMission(ci, mi))
			})
		}
	}
	sweepAdd(func() { // 캠페인 목록 툴팁(app.go drawCampaign과 같은 꼴)
		for _, c := range campData {
			T(T(c.Name) + " — " + TCiv(dispCivName(c.Civ, c.Cont == ancientCont)) + " · " + c.Era)
			T(c.Desc)
		}
	})
}

// sweepMission: 임무 하나가 화면에 띄울 수 있는 글(게임 중 조립되는 꼴 그대로)
func sweepMission(m *Mission) {
	s := m.scn
	for _, x := range []string{m.Title, m.Campaign, m.Year, s.Title, s.Year, mapName(s.Map)} {
		T(x)
	}
	for _, l := range append(append([]string{}, m.Brief...), m.Guide...) {
		T(l)
	}
	for _, l := range s.Guide {
		T("· " + l)
	}
	for _, o := range m.Obj {
		T(o.Text)
		T("새 목표: " + o.Text)
		T("선택 목표: " + o.Text)
		T("목표 달성: " + o.Text)
		T("(선택) " + o.Text)
	}
	for _, f := range s.Facs {
		T(f.Name)
		T(f.Leader)
	}
	for _, hh := range s.Heroes {
		T(hh.Name)
		T(hh.Name + "이(가) 쓰러졌습니다.")
	}
	T(s.Title + " — 임무 완수!")
	for _, ev := range s.Evs {
		for _, act := range ev.Acts {
			switch act.Kind {
			case "say":
				if who := arg(act.Args, 0); who != "" {
					T(who + ": " + arg(act.Args, 1))
				} else {
					T(arg(act.Args, 1))
				}
			case "win":
				T("승리! " + arg(act.Args, 0))
			case "lose":
				T("패배. " + arg(act.Args, 0))
			case "join", "betray", "ally":
				T(arg(act.Args, 0))
			}
		}
	}
}
