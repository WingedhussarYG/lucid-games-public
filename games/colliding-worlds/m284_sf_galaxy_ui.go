package main

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type gxUI struct {
	continent         bool
	kind, size        int
	seed              int64
	cv                *r24uView
	civ, rivals, diff int
	list              []GxSave
	listOK            bool
	page              int
	del               string
	defaultsSet       bool
	stars             *ebiten.Image
	surf              map[int]*ebiten.Image
	surfKey           map[int]string
	gxm               gxmState
}

func (a *App) openGalaxy() {
	a.gxu.continent = false
	if !a.gxu.defaultsSet {
		a.gxu.rivals, a.gxu.diff, a.gxu.defaultsSet = 4, 1, true
	}
	a.gxu.listOK = false
	a.gxu.del = ""
	a.scene = sGalaxySetup
}

func (a *App) enterGalaxy(gx *Galaxy) {
	if !campaignAllowed(gx) {
		a.scene = sGalaxySetup
		return
	}
	a.gx = gx
	a.gxu.continent = gx.isContinent()
	if a.gxu.cv != nil {
		a.gxu.cv.free()
		a.gxu.cv = nil
	}
	gx.colonyEnsure()
	gx.recoverInterruptedBattle()
	a.colu.View.Reset()
	a.colu = colonyUI{Zoom: 1, TileX: -1, TileY: -1}
	a.gxu.surf = nil
	a.gxu.listOK = false
	a.scene = sGalaxy
}

func (a *App) drawGalaxySetup(dst *ebiten.Image) {
	u := &a.ui
	gu := &a.gxu
	family := v22Science
	if gu.continent {
		family = v22Fantasy
	}
	cs := v22FamilyCivs(family)
	if len(cs) == 0 {
		return
	}
	if !gu.listOK {
		gu.list, gu.listOK = listGalaxies(), true
		if gu.continent {
			gu.list = listContinents()
		}
	}
	pw, ph := math.Min(1180*u.Sc, float64(u.W)-20*u.Sc), math.Min(640*u.Sc, float64(u.H)-20*u.Sc)
	r := rect{(float64(u.W) - pw) / 2, (float64(u.H) - ph) / 2, pw, ph}
	u.panel(dst, r)
	u.textB(dst, "은하 정복", r.X+24*u.Sc, r.Y+18*u.Sc, 22, colGold, alignLeft)
	intro := "도시를 건설하고 생산·교역·연구로 성장하세요. 행성을 개척하거나 정복하며, 최대 8개 SF 세력이 함께 경쟁합니다."
	if gu.continent {
		intro = "판타지 25진영으로 영지를 정복하고 도시를 경영합니다. 해상 항로는 물류 1 연구와 출발 영지의 항구·수송대가 필요합니다."
	}
	u.text(dst, intro, r.X+24*u.Sc, r.Y+52*u.Sc, 14, colTextDim, alignLeft)

	lw := r.W*0.46 - 24*u.Sc
	x, y, w, h := r.X+24*u.Sc, r.Y+92*u.Sc, lw, 40*u.Sc
	u.textB(dst, "새 은하", x, y, 17, colGold, alignLeft)
	y += 30 * u.Sc
	var names []string
	for _, c := range cs {
		names = append(names, c.Name+" ("+sfFranchiseName(c.SF.Franchise)+")")
	}
	gu.civ = u.spinner(dst, rect{x, y, w, h}, "내 진영", names, clampi(gu.civ, 0, len(names)-1))
	y += 50 * u.Sc
	rv := []string{"1", "2", "3", "4", "5", "6", "7"}
	gu.rivals = u.spinner(dst, rect{x, y, w, h}, "경쟁 진영 수", rv, clampi(gu.rivals, 0, len(rv)-1))
	y += 50 * u.Sc
	gu.diff = u.spinner(dst, rect{x, y, w, h}, "난이도", diffNames, clampi(gu.diff, 0, 3))
	y += 50 * u.Sc
	if gu.continent {
		gu.kind = u.spinner(dst, rect{x, y, w, h}, "대륙 유형", continentKinds, clampi(gu.kind, 0, len(continentKinds)-1))
		y += 48 * u.Sc
		gu.size = u.spinner(dst, rect{x, y, w, h}, "영지 규모", []string{"36개 영지", "60개 영지", "84개 영지"}, clampi(gu.size, 0, 2))
		y += 48 * u.Sc
		if u.button(dst, rect{x, y, w, h}, fmt.Sprintf("시드 %d · 다시 뽑기", gu.seed), true) {
			gu.seed = continentDefaultSeed()
		}
		y += 48 * u.Sc
		u.text(dst, r24vPreview(gu.seed, gu.kind), x, y, 13, colGold, alignLeft)
		y += 26 * u.Sc
	}
	if f := cs[clampi(gu.civ, 0, len(cs)-1)].SF; f != nil {
		for i, l := range u.wrap(f.Desc+" "+strings.Join(f.Bonuses, " · "), w, 13) {
			if y+float64(i)*19*u.Sc > r.Y+r.H-90*u.Sc {
				break
			}
			u.text(dst, l, x, y+float64(i)*19*u.Sc, 13, colText, alignLeft)
		}
	}
	bw, bh := 200*u.Sc, 46*u.Sc
	by := r.Y + r.H - bh - 20*u.Sc
	if u.button(dst, rect{r.X + 24*u.Sc, by, bw, bh}, "뒤로", true) {
		a.openCampaignMode()
	}
	if u.button(dst, rect{x + w - bw, by, bw, bh}, "새 은하 시작", true) {
		var gx *Galaxy
		if gu.continent {
			gx = newContinent(cs[gu.civ].Key, gu.rivals+1, gu.diff, gu.kind, continentSizes[gu.size], gu.seed)
		} else {
			gx = newGalaxy(cs[gu.civ].Key, gu.rivals+1, gu.diff, time.Now().UnixNano())
		}
		if gx == nil {
			return
		}
		err := gx.begin()
		a.enterGalaxy(gx)
		if err != nil {
			a.colonyNotice("캠페인을 저장하지 못했습니다. 저장 공간과 접근 권한을 확인하세요.")
		}
		return
	}

	rx := r.X + r.W*0.46 + 12*u.Sc
	rw := r.X + r.W - 24*u.Sc - rx
	y = r.Y + 92*u.Sc
	u.textB(dst, fmt.Sprintf("지난 캠페인 (%d)", len(gu.list)), rx, y, 17, colGold, alignLeft)
	y += 30 * u.Sc
	if len(gu.list) == 0 {
		u.text(dst, "아직 저장된 캠페인이 없습니다.", rx, y+8*u.Sc, 14, colTextDim, alignLeft)
		return
	}
	rowH := 84 * u.Sc
	per := max(1, int((by-12*u.Sc-y)/rowH))
	pages := (len(gu.list) + per - 1) / per
	gu.page = clampi(gu.page, 0, pages-1)
	for i := gu.page * per; i < len(gu.list) && i < (gu.page+1)*per; i++ {
		sv := gu.list[i]
		gx := sv.Gx
		ry := y + float64(i-gu.page*per)*rowH
		vector.FillRect(dst, float32(rx), float32(ry), float32(rw), float32(rowH-8*u.Sc), color.NRGBA{0, 0, 0, 70}, false)
		nr, _ := gx.count(0)
		st, sc := fmt.Sprintf("진행 중 · %d차례 · 구역 %d/%d", gx.Turn, nr, gx.totalRegions()), colText
		switch {
		case gx.Over && gx.Won:
			st, sc = fmt.Sprintf("승리 · %d차례 · 구역 %d/%d", gx.Turn, nr, gx.totalRegions()), colGold
		case gx.Over:
			st, sc = fmt.Sprintf("패배 · %d차례", gx.Turn), colRed
		}
		u.textB(dst, gx.title(), rx+10*u.Sc, ry+8*u.Sc, 15, colText, alignLeft)
		u.text(dst, st, rx+10*u.Sc, ry+32*u.Sc, 13, sc, alignLeft)
		compatible := campaignAllowed(gx)
		when := ""
		if gx.Updated > 0 {
			when = time.Unix(gx.Updated, 0).Format("2006-01-02 15:04")
		}
		if !compatible {
			when = "판타지 진영이 포함된 이전 캠페인 · 저장 보관"
		}
		u.text(dst, when, rx+10*u.Sc, ry+52*u.Sc, 12, colTextDim, alignLeft)
		b3 := 96 * u.Sc
		bx := rx + rw - 3*b3 - 20*u.Sc
		open := "이어 하기"
		if gx.Over {
			open = "지도 보기"
		}
		if u.button(dst, rect{bx, ry + 18*u.Sc, b3, 38 * u.Sc}, open, compatible) {
			a.enterGalaxy(gx)
			return
		}
		if u.button(dst, rect{bx + b3 + 6*u.Sc, ry + 18*u.Sc, b3, 38 * u.Sc}, "처음부터", sv.HasStart && compatible) {
			restart := restartGalaxy
			if gu.continent {
				restart = restartContinent
			}
			if ng := restart(sv.ID); ng != nil {
				a.enterGalaxy(ng)
				return
			}
		}
		dl := "삭제"
		if gu.del == sv.ID {
			dl = "정말 삭제?"
		}
		if u.button(dst, rect{bx + 2*(b3+6*u.Sc), ry + 18*u.Sc, b3, 38 * u.Sc}, dl, true) {
			if gu.del == sv.ID {
				if gu.continent {
					deleteContinent(sv.ID)
				} else {
					deleteGalaxy(sv.ID)
				}
				gu.del, gu.listOK = "", false
				if a.gx != nil && a.gx.ID == sv.ID {
					a.gx = nil
				}
				return
			}
			gu.del = sv.ID
		}
	}
	if pages > 1 {
		u.text(dst, fmt.Sprintf("%d / %d", gu.page+1, pages), rx+rw/2, by+14*u.Sc, 14, colText, alignCenter)
		if u.button(dst, rect{rx, by, 90 * u.Sc, bh}, "◀", gu.page > 0) {
			gu.page--
		}
		if u.button(dst, rect{rx + rw - 90*u.Sc, by, 90 * u.Sc, bh}, "▶", gu.page < pages-1) {
			gu.page++
		}
	}
}

func (a *App) gxMapRect() rect {
	u := &a.ui
	return rect{14 * u.Sc, 60 * u.Sc, float64(u.W)*0.6 - 20*u.Sc, float64(u.H) - 74*u.Sc}
}

func (a *App) gxPlanetPos(i int) (float64, float64, float64) {
	mr := a.gxMapRect()
	p := a.gx.Planets[i]
	rad := (14 + 3*float64(len(p.Regions))) * a.ui.Sc
	return mr.X + p.X*mr.W, mr.Y + p.Y*mr.H, rad
}

func (a *App) drawGalaxy(dst *ebiten.Image) {
	if a.gx.isContinent() {
		a.drawContinent(dst)
		return
	}
	u := &a.ui
	gx := a.gx
	gu := &a.gxu

	a.gxmGalaxyBack(dst)

	nr, _ := gx.count(0)
	u.textB(dst, fmt.Sprintf("은하 정복 — %d개월", gx.Turn), 18*u.Sc, 14*u.Sc, 22, colGold, alignLeft)
	u.text(dst, fmt.Sprintf("%s · 구역 %d / %d", gxFacName(gx, 0), nr, gx.totalRegions()), 300*u.Sc, 20*u.Sc, 15, colText, alignLeft)
	if u.button(dst, rect{float64(u.W) - 170*u.Sc, 10 * u.Sc, 156 * u.Sc, 38 * u.Sc}, "메인 메뉴", true) {
		if a.colonySave() {
			a.scene = sMenu
		}
	}
	if u.button(dst, rect{float64(u.W) - 340*u.Sc, 10 * u.Sc, 156 * u.Sc, 38 * u.Sc}, "캠페인 목록", true) {
		if a.colonySave() {
			a.openGalaxy()
		}
	}
	a.r24cGalaxyOverlay(dst)

	clock := gxmClock()
	for i, p := range gx.Planets {
		x, y, rad := a.gxPlanetPos(i)

		n := len(p.Regions)
		for k, g := range p.Regions {
			a0 := float64(k)/float64(n)*2*math.Pi - math.Pi/2
			a1 := float64(k+1)/float64(n)*2*math.Pi - math.Pi/2
			c := color.NRGBA{90, 90, 90, 200}
			if g.Owner >= 0 {
				c = rgba(playerColors[gx.Fac[g.Owner].Color%8], 230)
			}
			var path vector.Path
			path.Arc(float32(x), float32(y), float32(rad+5*u.Sc), float32(a0+0.05), float32(a1-0.05), vector.Clockwise)
			vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: float32(4 * u.Sc)}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleOf(c)})
		}
		a.gxmPlanet(dst, &gu.gxm, i, x, y, rad, clock)
		DrawOrbitMarker(dst, gx, i, x, y, rad, a.colu.Clock)
		if i == gx.SelP {
			vector.StrokeCircle(dst, float32(x), float32(y), float32(rad+11*u.Sc), float32(2*u.Sc), colGold, true)
		}
		for _, g := range p.Regions {
			if g.Capital && g.Owner >= 0 {
				u.textB(dst, "★", x+rad*0.7, y-rad-14*u.Sc, 14, rgba(playerColors[gx.Fac[g.Owner].Color%8], 255), alignCenter)
			}
		}
		u.text(dst, p.Name, x+1.2*u.Sc, y+rad+10.2*u.Sc, 13, color.NRGBA{0, 0, 0, 220}, alignCenter)
		u.text(dst, p.Name, x, y+rad+9*u.Sc, 13, colText, alignCenter)
		if u.clicked(rect{x - rad, y - rad, rad * 2, rad * 2}) {
			gx.SelP, gx.SelR = i, -1
		}
	}
	if gx.Colony != nil {
		a.drawColonyGalaxyPanel(dst)
	} else {
		a.drawGalaxyPanel(dst)
	}
}

func colorScaleOf(c color.NRGBA) ebiten.ColorScale {
	var cs ebiten.ColorScale
	cs.ScaleWithColor(c)
	return cs
}

func (a *App) drawGalaxyPanel(dst *ebiten.Image) {
	u := &a.ui
	gx := a.gx
	x0 := float64(u.W) * 0.6
	r := rect{x0, 60 * u.Sc, float64(u.W) - x0 - 14*u.Sc, float64(u.H) - 74*u.Sc}
	u.panel(dst, r)
	x, y, w := r.X+16*u.Sc, r.Y+14*u.Sc, r.W-32*u.Sc
	if gx.Over {
		t := "패배"
		c := colRed
		if gx.Won {
			t, c = "은하 통일!", colGold
		}
		u.textB(dst, t, x+w/2, y, 26, c, alignCenter)
		y += 40 * u.Sc
		if gx.Won {
			u.text(dst, "차지한 영토는 이 성계 지도에 남습니다. 남은 구역을 계속 정복할 수 있습니다.", x+w/2, y, 12, colTextDim, alignCenter)
			y += 24 * u.Sc
		}
	}

	if len(gx.Pending) > 0 && !gx.locked() {
		b := gx.Pending[0]
		pl := gx.Planets[b.P]
		u.textB(dst, "방어 전투!", x, y, 18, colRed, alignLeft)
		y += 28 * u.Sc
		for _, l := range u.wrap(fmt.Sprintf("%s이(가) %s의 %s을(를) 공격합니다.", gxFacName(gx, b.Att), pl.Name, pl.Regions[b.R].Name), w, 14) {
			u.text(dst, l, x, y, 14, colText, alignLeft)
			y += 20 * u.Sc
		}
		bw := (w - 10*u.Sc) / 2
		if u.button(dst, rect{x, y + 4*u.Sc, bw, 40 * u.Sc}, "직접 싸우기", true) {
			gx.Pending = gx.Pending[1:]
			a.startGxBattle(b)
			return
		}
		if u.button(dst, rect{x + bw + 10*u.Sc, y + 4*u.Sc, bw, 40 * u.Sc}, "자동 결정", true) {
			gx.Pending = gx.Pending[1:]
			won := gx.autoResolve(b)
			gx.completeBattle(b, won)
			a.colonySave()
		}
		y += 56 * u.Sc
	}
	if gx.SelP >= 0 && gx.SelP < len(gx.Planets) {
		pi := gx.SelP
		pl := gx.Planets[pi]
		sp := sfPlanetByKey[pl.Env]
		env := ""
		if sp != nil {
			env = sp.Name
			if sp.Cat != "행성 환경" {
				env = sp.Cat + " · " + sp.Name
			}
		}
		u.textB(dst, pl.Name, x, y, 20, colGold, alignLeft)
		u.text(dst, env, x+w, y+4*u.Sc, 13, colTextDim, alignRight)
		y += 30 * u.Sc
		if sp != nil {
			for _, l := range u.wrap(sp.Desc, w, 13) {
				u.text(dst, l, x, y, 13, colTextDim, alignLeft)
				y += 18 * u.Sc
			}
		}

		sz := math.Min(w*0.62, r.H*0.36)
		sz = math.Floor(sz)
		a.gxmSurfacePanel(dst, pi, x, y+6*u.Sc, sz)

		ix := x + sz + 12*u.Sc
		iw := w - sz - 12*u.Sc
		iy := y + 6*u.Sc
		if gx.SelR >= 0 && gx.SelR < len(pl.Regions) {
			g := pl.Regions[gx.SelR]
			u.textB(dst, g.Name, ix, iy, 16, colText, alignLeft)
			iy += 24 * u.Sc
			u.text(dst, "주인: "+gxFacName(gx, g.Owner), ix, iy, 13, colTextDim, alignLeft)
			iy += 20 * u.Sc
			u.text(dst, fmt.Sprintf("자원 등급 %d%s", g.Value, ternS(g.Capital, " · 수도", "")), ix, iy, 13, colTextDim, alignLeft)
			iy += 28 * u.Sc
			can := gx.canAttack(0, pi, gx.SelR) && len(gx.Pending) == 0 && !gx.locked()
			if u.button(dst, rect{ix, iy, iw, 44 * u.Sc}, "공격 — 전투 시작", can) {
				a.startGxBattle(GxBattle{P: pi, R: gx.SelR, Att: 0, Def: g.Owner})
				return
			}
			if !can && g.Owner != 0 && !gx.locked() {
				iy += 50 * u.Sc
				for _, l := range u.wrap("이웃 구역이나 항로로 이어진 행성에 내 구역이 있어야 공격할 수 있습니다.", iw, 12) {
					u.text(dst, l, ix, iy, 12, colTextDim, alignLeft)
					iy += 16 * u.Sc
				}
			}
		} else {
			for _, l := range u.wrap("표면의 구역을 눌러 고르세요.", iw, 13) {
				u.text(dst, l, ix, iy, 13, colTextDim, alignLeft)
				iy += 18 * u.Sc
			}
		}
		y += sz + 18*u.Sc
	}

	if !gx.locked() && len(gx.Pending) == 0 {
		if u.button(dst, rect{x, y, w, 40 * u.Sc}, "차례 넘기기 (공격하지 않음)", true) {
			gx.endTurn()
			a.colonySave()
		}
		y += 50 * u.Sc
	}

	u.textB(dst, "진영", x, y, 15, colGold, alignLeft)
	y += 22 * u.Sc
	for _, fi := range gx.ranking() {
		f := gx.Fac[fi]
		n, caps := gx.count(fi)
		vector.FillRect(dst, float32(x), float32(y+3*u.Sc), float32(12*u.Sc), float32(12*u.Sc), rgba(playerColors[f.Color%8], 255), false)
		st := fmt.Sprintf("%s — 구역 %d, 수도 %d", gxFacName(gx, fi), n, caps)
		if !f.Alive {
			st = gxFacName(gx, fi) + " — 멸망"
		}
		u.text(dst, st, x+18*u.Sc, y, 13, ternC(f.Alive, colText, colTextDim), alignLeft)
		y += 19 * u.Sc
	}

	y += 8 * u.Sc
	u.textB(dst, "기록", x, y, 15, colGold, alignLeft)
	y += 22 * u.Sc
	for i := len(gx.Log) - 1; i >= 0 && y < r.Y+r.H-20*u.Sc; i-- {
		for _, l := range u.wrap(gx.Log[i], w, 12) {
			if y >= r.Y+r.H-20*u.Sc {
				break
			}
			u.text(dst, l, x, y, 12, colTextDim, alignLeft)
			y += 16 * u.Sc
		}
	}
}

func ternC(c bool, a, b color.NRGBA) color.NRGBA {
	if c {
		return a
	}
	return b
}

func (a *App) startGxBattle(b GxBattle) {
	gx := a.gx
	if err := gx.prepareBattle(&b); err != nil {
		a.colonyNotice(err.Error())
		return
	}
	gx.Cur = &b
	if !a.colonySave() {
		gx.Cur = nil
		gx.Pending = append([]GxBattle{b}, gx.Pending...)
		return
	}
	s := gx.battleSettings(b)
	a.speed = a.cfg.Speed
	a.startGame(s)
	a.gxGame = a.game
}

func (a *App) gxBattleOver(won bool) {
	gx := a.gx
	if gx == nil || gx.Cur == nil {
		return
	}
	b := *gx.Cur
	gx.completeBattle(b, won)
	a.colonySave()
}

func (a *App) gxFromBattle(g *Game) bool { return a.gxGame == g }
