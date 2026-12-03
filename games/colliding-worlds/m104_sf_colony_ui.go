package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type colonyUI struct {
	View                                                       ColonyView
	P, R, Tab, Category, Tool, TileX, TileY, Other, RegionPage int
	Zoom, Clock, Elapsed, NoteT, PanX, PanY                    float64
	Pointer                                                    colonyPointer
	Speed                                                      int
	Note                                                       string
}

func colonyClickedTile(u *UI, area rect, size int, zoom float64, pan ...float64) (int, int, bool) {
	if !u.clicked(area) {
		return -1, -1, false
	}
	px, py := 0.0, 0.0
	if len(pan) == 2 {
		px, py = pan[0], pan[1]
	}
	p := colonyCameraProjection(size, int(area.W), int(area.H), zoom, px, py)
	x, y := p.pick(u.clk.x-area.X, u.clk.y-area.Y)
	return x, y, x >= 0 && y >= 0
}

func (a *App) colonyNotice(s string) { a.colu.Note, a.colu.NoteT = s, 8 }

func (a *App) colonySave() bool {
	if a.gx == nil || a.gx.save() != nil {
		if a.gx != nil && a.gx.isContinent() {
			a.gx.saveBlocked = true
		}
		a.colu.Speed = 0
		a.colonyNotice("캠페인을 저장하지 못했습니다. 저장 공간과 접근 권한을 확인하세요.")
		return false
	}
	a.gx.saveBlocked = false
	return true
}

func (a *App) colonyResult(err error) {
	if err != nil {
		a.colonyNotice(err.Error())
		return
	}
	if a.colonySave() {
		a.colonyNotice("변경 사항을 저장했습니다.")
	}
}

func (a *App) openColony(p, r int) {
	gx := a.gx
	if gx == nil || p < 0 || p >= len(gx.Planets) || r < 0 || r >= len(gx.Planets[p].Regions) {
		return
	}
	gx.colonyEnsure()
	if gx.colonyCity(p, r) == nil {
		a.colonyNotice("개척하거나 점령한 구역에 도시를 건설할 수 있습니다.")
		return
	}
	a.colu.P, a.colu.R, a.colu.TileX, a.colu.TileY = p, r, -1, -1
	a.colu.Tool, a.colu.Zoom = 0, colonyZoomStart
	a.colu.PanX, a.colu.PanY, a.colu.Pointer = 0, 0, colonyPointer{}
	gx.SelP, gx.SelR = p, r
	a.scene = sColony
}

func (a *App) updateColonyCampaign() {
	if a.gx == nil {
		a.scene = sMenu
		return
	}
	c, u := &a.colu, &a.ui
	c.Clock += 1.0 / 60
	c.NoteT = math.Max(0, c.NoteT-1.0/60)
	if u.keyPressed(ebiten.KeyEscape) {
		c.Pointer = colonyPointer{}
		if !a.colonySave() {
			return
		}
		if a.scene == sColony {
			a.scene = sGalaxy
		} else {
			a.toMenu()
		}
		return
	}
	if u.keyPressed(ebiten.KeySpace) {
		if c.Speed == 0 {
			c.Speed = 1
		} else {
			c.Speed = 0
		}
	}
	if a.scene == sColony {
		area := colonyViewport(u)
		w, h := int(area.W), int(area.H)
		_, dy := ebiten.Wheel()
		cancelPointer := !ebiten.IsFocused() || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight)
		if dy != 0 && area.In(u.mx, u.my) {
			cancelPointer = true
			c.zoomAt(w, h, c.Zoom+dy*.1, u.mx-area.X, u.my-area.Y)
		}
		if u.keyPressed(ebiten.KeyHome) {
			cancelPointer = true
			c.Zoom, c.PanX, c.PanY = 1, 0, 0
		}
		if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
			cancelPointer = true
			c.PanX += 8 * u.Sc
		}
		if ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
			cancelPointer = true
			c.PanX -= 8 * u.Sc
		}
		if ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
			cancelPointer = true
			c.PanY += 8 * u.Sc
		}
		if ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
			cancelPointer = true
			c.PanY -= 8 * u.Sc
		}
		c.updatePointer(u, area, colonyPointerInput{
			LeftPressed:   inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
			LeftDown:      ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft),
			MiddlePressed: inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonMiddle),
			MiddleDown:    ebiten.IsMouseButtonPressed(ebiten.MouseButtonMiddle),
			Cancel:        cancelPointer,
		})
		c.Zoom = colonyZoom(c.Zoom)
		c.PanX, c.PanY = colonyPan(w, h, c.Zoom, c.PanX, c.PanY)
	}
	if c.Speed > 0 && !a.gx.locked() && len(a.gx.Pending) == 0 && a.gx.Cur == nil {
		c.Elapsed += float64(c.Speed) / 60
		if c.Elapsed >= 12 {
			c.Elapsed = 0
			a.gx.endTurn()
			a.colonySave()
		}
	}
	if len(a.gx.Pending) > 0 {
		c.Speed = 0
		if a.scene == sColony {
			c.Pointer = colonyPointer{}
			a.scene = sGalaxy
			a.colonyNotice("원정군이 접근했습니다. 은하 지도에서 방어 방식을 선택하세요.")
		}
	}
}

func (a *App) colonyTimeControls(dst *ebiten.Image, r rect) {
	u, c := &a.ui, &a.colu
	w := (r.W - 12*u.Sc) / 3
	if u.button(dst, rect{r.X, r.Y, w, r.H}, ternS(c.Speed == 0, "진행 ▶", "일시정지"), !a.gx.locked() && len(a.gx.Pending) == 0) {
		if c.Speed == 0 {
			c.Speed = 1
		} else {
			c.Speed = 0
		}
	}
	if u.button(dst, rect{r.X + w + 6*u.Sc, r.Y, w, r.H}, fmt.Sprintf("속도 %d배", max(1, c.Speed)), true) {
		if c.Speed < 1 {
			c.Speed = 1
		}
		c.Speed *= 2
		if c.Speed > 4 {
			c.Speed = 1
		}
	}
	if u.button(dst, rect{r.X + 2*(w+6*u.Sc), r.Y, w, r.H}, "한 달 진행", !a.gx.locked() && len(a.gx.Pending) == 0) {
		c.Elapsed = 0
		a.gx.endTurn()
		a.colonySave()
	}
}

func (a *App) drawColony(dst *ebiten.Image) {
	u, cu, gx := &a.ui, &a.colu, a.gx
	if gx == nil {
		return
	}
	city := gx.colonyCity(cu.P, cu.R)
	if city == nil {
		a.scene = sGalaxy
		return
	}
	p := &gx.Planets[cu.P]
	region := &p.Regions[cu.R]
	owned := region.Owner == 0 && !gx.locked()
	vector.FillRect(dst, 0, 0, float32(u.W), float32(u.H), colPanel, true)
	title := fmt.Sprintf("%s · %s", p.Name, region.Name)
	if gx.isContinent() {
		title = region.Name
	}
	u.textB(dst, title, 18*u.Sc, 14*u.Sc, 22, colGold, alignLeft)
	for i, b := range []string{"은하 지도", "저장", "메뉴"} {
		w := 100 * u.Sc
		x := float64(u.W) - float64(3-i)*(w+8*u.Sc)
		if u.button(dst, rect{x, 10 * u.Sc, w, 34 * u.Sc}, b, true) {
			if !a.colonySave() {
				return
			}
			switch i {
			case 0:
				a.scene = sGalaxy
			case 1:
				a.colonyNotice("캠페인을 저장했습니다.")
			case 2:
				a.toMenu()
			}
			return
		}
	}
	f := gx.Colony.Factions[0]
	u.text(dst, fmt.Sprintf("%d개월 · 국고 %.0f · 월 수지 %+.0f", gx.Turn, f.Treasury, f.LastIncome-f.LastExpense), 18*u.Sc, 45*u.Sc, 15, colText, alignLeft)
	panelW := math.Max(310*u.Sc, float64(u.W)*.29)
	area := colonyViewport(u)
	metrics := []string{fmt.Sprintf("인구 %.0f", city.Population), fmt.Sprintf("만족 %.0f%%", city.Happiness), fmt.Sprintf("혼잡 %.0f%%", city.Traffic), fmt.Sprintf("오염 %.0f%%", city.Pollution)}
	for i, s := range metrics {
		u.text(dst, s, area.X+float64(i)*area.W/4, 79*u.Sc, 14, colText, alignLeft)
	}
	cu.View.HoverSize = 1
	if owned && cu.Tool > 0 {
		cu.View.HoverSize = colonyFootprint(cu.Tool)
	}
	hx, hy := cu.View.Draw(dst, gx, cu.P, cu.R, area, u.mx, u.my, cu.Zoom, cu.PanX, cu.PanY, cu.Clock)
	if cu.Tab == 4 && !gx.isContinent() {
		cu.View.DrawOrbit(dst, gx, cu.P, rect{area.X + 10*u.Sc, area.Y + 8*u.Sc, math.Min(280*u.Sc, area.W*.45), 110 * u.Sc}, cu.Clock)
	}
	if tx, ty, clicked := colonyClickedTile(u, area, city.Size, cu.Zoom, cu.PanX, cu.PanY); clicked {
		cu.TileX, cu.TileY = tx, ty
		if owned && cu.Tool > 0 {
			a.colonyResult(gx.colonyBuild(0, cu.P, cu.R, tx, ty, cu.Tool))
		}
		if owned && cu.Tool == -1 {
			a.colonyResult(gx.colonyDemolish(0, cu.P, cu.R, tx, ty))
		}
	}
	if u.rclicked(area) {
		cu.Tool = 0
	}
	if hx >= 0 && hy >= 0 && cu.Tool > 0 && owned {
		text := fmt.Sprintf("%s · %.0f", a.colonyDisplayDef(cu.Tool).Name, gx.colonyCost(cu.P, cu.R, hx, hy, cu.Tool))
		if err := gx.colonyCanBuild(0, cu.P, cu.R, hx, hy, cu.Tool); err != nil {
			text = err.Error()
		}
		u.text(dst, text, area.X+8*u.Sc, area.Y+area.H-22*u.Sc, 12, colText, alignLeft)
	}
	r := rect{float64(u.W) - panelW - 10*u.Sc, 65 * u.Sc, panelW, float64(u.H) - 77*u.Sc}
	u.panel(dst, r)
	tabs := []string{"건설", "도시 현황", "연구·정책", "외교", "거대구조물", "교류"}
	for i, s := range tabs {
		bx := r.X + 10*u.Sc + float64(i%3)*(r.W-24*u.Sc)/3
		by := r.Y + 10*u.Sc + float64(i/3)*36*u.Sc
		bw := (r.W - 30*u.Sc) / 3
		if u.button(dst, rect{bx, by, bw, 31 * u.Sc}, s, true) {
			cu.Tab = i
		}
		if cu.Tab == i {
			vector.StrokeRect(dst, float32(bx), float32(by), float32(bw), float32(31*u.Sc), 2, colGold, false)
		}
	}
	body := rect{r.X + 14*u.Sc, r.Y + 89*u.Sc, r.W - 28*u.Sc, r.H - 103*u.Sc}
	switch cu.Tab {
	case 0:
		a.colonyBuildPanel(dst, body, city, owned)
	case 1:
		a.colonyEconomyPanel(dst, body, city)
	case 2:
		a.colonyResearchPanel(dst, body)
	case 3:
		a.colonyDiplomacyPanel(dst, body)
	case 4:
		a.colonyMegaPanel(dst, body)
	case 5:
		a.r24cExchangePanel(dst, body, city)
		a.r24cGateLabels(dst, area, city)
	}
	u.text(dst, "휠: 확대·축소 · 왼쪽/가운데 드래그·방향키: 이동 · Home: 전체 보기", area.X, area.Y+area.H+4*u.Sc, 11, colTextDim, alignLeft)
	a.colonyTimeControls(dst, rect{area.X, float64(u.H) - 64*u.Sc, math.Min(area.W, 440*u.Sc), 38 * u.Sc})
	status := "도로를 창고에 연결한 뒤 주거·생산·서비스 시설을 배치하세요. 우클릭: 건설 선택 취소."
	if !owned {
		status = "다른 세력의 도시입니다. 건설과 철거는 소유한 도시에서 가능합니다."
	}
	if cu.NoteT > 0 {
		status = cu.Note
	}
	for i, line := range u.wrap(status, area.W, 12) {
		if i >= 2 {
			break
		}
		u.text(dst, line, area.X, float64(u.H)-(22-float64(i)*14)*u.Sc, 12, colTextDim, alignLeft)
	}
}

func (a *App) colonyBuildPanel(dst *ebiten.Image, r rect, c *ColonyCity, owned bool) {
	u, cu := &a.ui, &a.colu
	groups := [][]int{{cbRoad, cbHome, cbFarm, cbWater, cbPower, cbWarehouse}, {cbMine, cbFactory, cbMarket, cbSpaceport, cbBarracks, cbDefense}, {cbClinic, cbSchool, cbPolice, cbPark, cbResearch, cbTransit, cbRecycle}, {cbMegaTower, cbArcology, cbFusion, cbWorldFair, cbOrbitalLift}, r24cMegaKinds}
	wideName := "광역 거대구조물"
	if a.gx.isContinent() {
		groups[4], wideName = r24cMonumentKinds, "광역 거대 기념물"
		groups[1] = append(append([]int(nil), groups[1]...), cbHarbor)
	}
	cu.Category = u.spinner(dst, rect{r.X, r.Y, r.W, 34 * u.Sc}, "시설", []string{"기반·주거", "산업·군사", "공공서비스", "대역사시설", wideName}, clampi(cu.Category, 0, 4))
	y := r.Y + 44*u.Sc
	w := (r.W - 8*u.Sc) / 2
	for i, k := range groups[cu.Category] {
		d := a.colonyDisplayDef(k)
		br := rect{r.X + float64(i%2)*(w+8*u.Sc), y + float64(i/2)*58*u.Sc, w, 48 * u.Sc}
		if u.button(dst, br, fmt.Sprintf("%s · %.0f", d.Name, d.Cost), owned) {
			cu.Tool = k
		}
		if br.In(u.mx, u.my) {
			u.tooltip = []string{d.Name, d.Desc, fmt.Sprintf("건설비 %.0f · 월 유지비 %.0f", d.Cost, d.Upkeep)}
		}
		if cu.Tool == k {
			vector.StrokeRect(dst, float32(br.X), float32(br.Y), float32(br.W), float32(br.H), 2, colGold, false)
		}
	}
	y += float64((len(groups[cu.Category])+1)/2)*58*u.Sc + 4*u.Sc
	if u.button(dst, rect{r.X, y, w, 32 * u.Sc}, "선택 도구", true) {
		cu.Tool = 0
	}
	if u.button(dst, rect{r.X + w + 8*u.Sc, y, w, 32 * u.Sc}, "철거 도구", owned) {
		cu.Tool = -1
	}
	y += 44 * u.Sc
	if cu.Tool > 0 {
		d := a.colonyDisplayDef(cu.Tool)
		u.textB(dst, d.Name, r.X, y, 17, colGold, alignLeft)
		y += 26 * u.Sc
		for _, l := range u.wrap(d.Desc, r.W, 13) {
			if y > r.Y+r.H-60*u.Sc {
				break
			}
			u.text(dst, l, r.X, y, 13, colText, alignLeft)
			y += 19 * u.Sc
		}
		u.text(dst, fmt.Sprintf("건설비 %.0f · 월 유지비 %.0f", d.Cost, d.Upkeep), r.X, y+8*u.Sc, 13, colTextDim, alignLeft)
	}
	if cu.TileX >= 0 && cu.TileY >= 0 && cu.TileX < c.Size && cu.TileY < c.Size {
		t := c.Tiles[r24cAnchor(c, cu.TileY*c.Size+cu.TileX)]
		if t.Kind > 0 && cu.Tool <= 0 {
			u.textB(dst, fmt.Sprintf("%s · 단계 %d", a.colonyDisplayDef(t.Kind).Name, t.Level), r.X, y, 16, colGold, alignLeft)
			y += 26 * u.Sc
			if t.Work > 0 {
				u.text(dst, fmt.Sprintf("완공까지 %.0f개월", t.Work), r.X, y, 13, colTextDim, alignLeft)
				y += 24 * u.Sc
			}
			if t.Damage > 0 {
				u.text(dst, fmt.Sprintf("피해 %.0f%%", t.Damage*100), r.X, y, 13, colRed, alignLeft)
				y += 24 * u.Sc
			}
			if r24cWide(t.Kind) {
				for _, l := range u.wrap(a.colonyDisplayDef(t.Kind).Desc, r.W, 12) {
					if y > r.Y+r.H-18*u.Sc {
						break
					}
					u.text(dst, l, r.X, y, 12, colTextDim, alignLeft)
					y += 17 * u.Sc
				}
			} else if y+38*u.Sc < r.Y+r.H && u.button(dst, rect{r.X, y, r.W, 36 * u.Sc}, "확장·복구", owned) {
				a.colonyResult(a.gx.colonyUpgrade(0, cu.P, cu.R, cu.TileX, cu.TileY))
			}
		}
	}
}

func (a *App) colonyEconomyPanel(dst *ebiten.Image, r rect, c *ColonyCity) {
	u := &a.ui
	y := r.Y
	lines := []string{fmt.Sprintf("주민 %.0f / 주거 정원 %.0f", c.Population, c.Capacity), fmt.Sprintf("일자리 %.0f · 만족도 %.0f%%", c.Jobs, c.Happiness), fmt.Sprintf("전력 %.0f / 수요 %.0f", c.Power, c.PowerNeed), fmt.Sprintf("용수 %.0f / 수요 %.0f", c.Water, c.WaterNeed), fmt.Sprintf("식량 %.0f · 소비재 %.0f", c.Food, c.Goods), fmt.Sprintf("광석 %.0f · 합금 %.0f", c.Ore, c.Alloys), fmt.Sprintf("도시 연구 %.0f · 공공서비스 %.0f", c.Science, c.Services), fmt.Sprintf("세금 수입 %.0f", c.TaxIncome), fmt.Sprintf("사업 수입 %.0f", c.BusinessIncome), fmt.Sprintf("월 유지비 %.0f · 수지 %+.0f", c.Expense, c.Income-c.Expense), fmt.Sprintf("지상군 %.0f · 함대 %.0f", c.Army, c.Fleet)}
	for _, l := range lines {
		if y > r.Y+r.H-20*u.Sc {
			break
		}
		if qfCityFaction(colonyOwnerCiv(a.gx, a.colu.P, a.colu.R)) != nil {
			l = strings.ReplaceAll(l, "전력", "마력")
		}
		u.text(dst, l, r.X, y, 14, colText, alignLeft)
		y += 29 * u.Sc
	}
	y += 8 * u.Sc
	for _, l := range u.wrap("식량과 소비재, 전력·용수 및 공공서비스를 공급하면 인구와 건물 밀도가 성장합니다. 물류 혼잡과 오염은 생산·만족도를 낮춥니다.", r.W, 13) {
		if y > r.Y+r.H-20*u.Sc {
			break
		}
		u.text(dst, l, r.X, y, 13, colTextDim, alignLeft)
		y += 19 * u.Sc
	}
}

func (a *App) colonyResearchPanel(dst *ebiten.Image, r rect) {
	u := &a.ui
	f := a.gx.Colony.Factions[0]
	y := r.Y
	u.textB(dst, fmt.Sprintf("연구 자산 %.0f", f.Science), r.X, y, 17, colGold, alignLeft)
	y += 36 * u.Sc
	for i, n := range []string{"산업 기술", "성간 물류", "도시계획"} {
		cost, sci := a.gx.colonyResearchCost(0, i)
		br := rect{r.X, y, r.W, 38 * u.Sc}
		if u.button(dst, br, fmt.Sprintf("%s %d / 3", n, f.Tech[i]), f.Tech[i] < 3 && !a.gx.locked()) {
			a.colonyResult(a.gx.colonyResearch(0, i))
		}
		if br.In(u.mx, u.my) {
			desc := []string{"단계마다 산업 생산과 군사 전력이 18% 증가합니다.", "단계마다 도로 수용량이 2, 우주항 화물 처리량이 25 증가합니다.", "주거·공공시설 확장과 메가타워·아콜로지 건설을 해금합니다."}
			u.tooltip = []string{n, desc[i]}
		}
		y += 42 * u.Sc
		u.text(dst, fmt.Sprintf("비용 %.0f · 연구 %.0f", cost, sci), r.X, y, 12, colTextDim, alignLeft)
		y += 30 * u.Sc
	}
	y += 10 * u.Sc
	u.textB(dst, "행정 정책", r.X, y, 17, colGold, alignLeft)
	y += 30 * u.Sc
	for i, n := range []string{"균형 발전", "산업 우선", "친환경 도시", "상업 진흥"} {
		if y+32*u.Sc > r.Y+r.H {
			break
		}
		label := n
		if f.Policy == i {
			label = fmt.Sprintf("%s · 시행 중", n)
		}
		br := rect{r.X, y, r.W, 32 * u.Sc}
		if u.button(dst, br, label, !a.gx.locked()) {
			a.colonyResult(a.gx.colonySetPolicy(0, i))
		}
		if br.In(u.mx, u.my) {
			desc := []string{"생산·환경·세수를 균형 있게 유지합니다.", "생산 +20%, 오염 +30%.", "생산 -10%, 오염 -45%. 인구당 환경예산 0.025를 지출합니다.", "사업 수입 +25%, 세금 수입 -8%."}
			u.tooltip = []string{n, desc[i]}
		}
		y += 39 * u.Sc
	}
}

func colonyUIRelation(v int) string {
	switch v {
	case -1:
		return "전쟁"
	case 1:
		return "교역"
	case 2:
		return "동맹"
	}
	return "중립"
}

func (a *App) colonyDiplomacyPanel(dst *ebiten.Image, r rect) {
	u, cu, gx := &a.ui, &a.colu, a.gx
	y := r.Y
	var names []string
	for i := 1; i < len(gx.Fac); i++ {
		names = append(names, gxFacName(gx, i))
	}
	if len(names) == 0 {
		return
	}
	cu.Other = u.spinner(dst, rect{r.X, y, r.W, 36 * u.Sc}, "상대 세력", names, clampi(cu.Other, 0, len(names)-1))
	other := cu.Other + 1
	y += 52 * u.Sc
	u.textB(dst, colonyUIRelation(gx.Colony.Factions[0].Relations[other]), r.X, y, 18, colGold, alignLeft)
	y += 34 * u.Sc
	n, _ := gx.count(other)
	u.text(dst, fmt.Sprintf("영토 %d구역", n), r.X, y, 14, colText, alignLeft)
	y += 36 * u.Sc
	for i, n := range []string{"선전포고", "평화 협정", "교역 협정", "동맹 제안"} {
		if u.button(dst, rect{r.X, y, r.W, 36 * u.Sc}, n, gx.Fac[other].Alive && !gx.locked()) {
			a.colonyResult(gx.colonyDiplomacy(0, other, i))
		}
		y += 44 * u.Sc
	}
	y += 12 * u.Sc
	for _, l := range u.wrap("교역은 우주항과 연결된 항로를 이용합니다. 동맹국은 공격할 수 없습니다. 원정에는 실제로 양성한 지상군과 함대, 국고가 필요합니다.", r.W, 13) {
		if y > r.Y+r.H-20*u.Sc {
			break
		}
		u.text(dst, l, r.X, y, 13, colTextDim, alignLeft)
		y += 20 * u.Sc
	}
}

func (a *App) colonyMegaPanel(dst *ebiten.Image, r rect) {
	u, cu, gx := &a.ui, &a.colu, a.gx
	y := r.Y
	u.textB(dst, "궤도·우주 개발", r.X, y, 18, colGold, alignLeft)
	y += 34 * u.Sc
	for _, baseDef := range colonyOrbitDefs {
		d := qfCityOrbitDef(colonyOwnerCiv(gx, cu.P, cu.R), baseDef)
		if gx.isContinent() {
			d = continentProjectDef(d)
		}
		label := fmt.Sprintf("%s · %.0f", d.Name, d.Cost)
		for _, p := range gx.Planets[cu.P].Orbital {
			if p.Kind == d.Kind {
				if p.Stage >= 3 {
					label = fmt.Sprintf("%s · 완공", d.Name)
				} else {
					label = fmt.Sprintf("%s · 공정 %d/3", d.Name, p.Stage+1)
				}
			}
		}
		if u.button(dst, rect{r.X, y, r.W, 38 * u.Sc}, label, !gx.locked()) {
			a.colonyResult(gx.colonyOrbitalBuild(0, cu.P, d.Kind))
		}
		y += 44 * u.Sc
		for _, l := range u.wrap(d.Desc, r.W, 12) {
			if y > r.Y+r.H-30*u.Sc {
				break
			}
			u.text(dst, l, r.X, y, 12, colTextDim, alignLeft)
			y += 17 * u.Sc
		}
		y += 12 * u.Sc
		if y > r.Y+r.H-50*u.Sc {
			break
		}
	}
}

func (a *App) drawColonyGalaxyPanel(dst *ebiten.Image) {
	u, gx, cu := &a.ui, a.gx, &a.colu
	r := rect{float64(u.W) * .6, 60 * u.Sc, float64(u.W)*.4 - 14*u.Sc, float64(u.H) - 74*u.Sc}
	u.panel(dst, r)
	x, y, w := r.X+16*u.Sc, r.Y+14*u.Sc, r.W-32*u.Sc
	f := gx.Colony.Factions[0]
	u.textB(dst, fmt.Sprintf("국고 %.0f · 월 수지 %+.0f", f.Treasury, f.LastIncome-f.LastExpense), x, y, 16, colGold, alignLeft)
	y += 31 * u.Sc
	if len(gx.Pending) > 0 && !gx.locked() {
		b := gx.Pending[0]
		u.textB(dst, ternS(b.Defense, "방어 요청", "중단된 원정"), x, y, 18, colRed, alignLeft)
		y += 28 * u.Sc
		for _, l := range u.wrap(fmt.Sprintf("%s 원정군 → %s", gxFacName(gx, b.Att), gx.Planets[b.P].Name), w, 13) {
			u.text(dst, l, x, y, 13, colText, alignLeft)
			y += 19 * u.Sc
		}
		if u.button(dst, rect{x, y, w * .49, 34 * u.Sc}, ternS(b.Defense, "직접 방어", "직접 전투"), !gx.saveBlocked) {
			gx.Pending = gx.Pending[1:]
			a.startGxBattle(b)
			return
		}
		if u.button(dst, rect{x + w*.51, y, w * .49, 34 * u.Sc}, ternS(b.Defense, "자동 방어", "자동 결정"), !gx.saveBlocked) {
			gx.Pending = gx.Pending[1:]
			if gx.isContinent() {
				gx.nextContinentBattle(&b)
			}
			gx.completeBattle(b, gx.autoResolve(b))
			a.colonySave()
		}
		y += 48 * u.Sc
	}
	if gx.SelP >= 0 && gx.SelP < len(gx.Planets) {
		p := &gx.Planets[gx.SelP]
		u.textB(dst, p.Name, x, y, 20, colGold, alignLeft)
		y += 30 * u.Sc
		if sp := sfPlanetByKey[p.Env]; sp != nil {
			u.text(dst, sp.Name, x, y, 13, colTextDim, alignLeft)
			y += 26 * u.Sc
		}

		lw, mapBottom := w, y
		if !gx.isContinent() {
			sz := math.Floor(math.Min(w*.46, 320*u.Sc))
			a.gxmSurfacePanel(dst, gx.SelP, x+w-sz, y-4*u.Sc, sz)
			lw, mapBottom = w-sz-10*u.Sc, y+sz
		}
		per := 4
		pages := (len(p.Regions) + per - 1) / per
		cu.RegionPage = clampi(cu.RegionPage, 0, pages-1)
		for i := cu.RegionPage * per; i < len(p.Regions) && i < (cu.RegionPage+1)*per; i++ {
			g := p.Regions[i]
			label := fmt.Sprintf("%s · %s", g.Name, gxFacName(gx, g.Owner))
			br := rect{x, y, lw, 35 * u.Sc}
			if u.button(dst, br, label, true) {
				gx.SelR = i
			}
			if gx.SelR == i {
				vector.StrokeRect(dst, float32(x), float32(y), float32(lw), float32(br.H), 2, colGold, false)
			}
			y += 41 * u.Sc
		}
		if pages > 1 {
			if u.button(dst, rect{x, y, lw * .48, 28 * u.Sc}, "◀", cu.RegionPage > 0) {
				cu.RegionPage--
			}
			if u.button(dst, rect{x + lw*.52, y, lw * .48, 28 * u.Sc}, "▶", cu.RegionPage < pages-1) {
				cu.RegionPage++
			}
			y += 36 * u.Sc
		}
		y = math.Max(y, mapBottom+4*u.Sc)
		if gx.SelR >= 0 && gx.SelR < len(p.Regions) {
			g := p.Regions[gx.SelR]
			if g.City != nil {
				u.text(dst, fmt.Sprintf("인구 %.0f · 만족 %.0f%% · 수지 %+.0f", g.City.Population, g.City.Happiness, g.City.Income-g.City.Expense), x, y, 13, colText, alignLeft)
				y += 25 * u.Sc
				y = a.r24cMapSummary(dst, x, y, w, gx.SelP, gx.SelR)
				if u.button(dst, rect{x, y, w, 36 * u.Sc}, ternS(g.Owner == 0, "도시 관리", "도시 보기"), true) {
					a.openColony(gx.SelP, gx.SelR)
					return
				}
				y += 43 * u.Sc
			}
			if g.Owner != 0 && !gx.locked() {
				can := gx.canAttack(0, gx.SelP, gx.SelR) && len(gx.Pending) == 0
				if !gx.isContinent() && u.button(dst, rect{x, y, w * .49, 36 * u.Sc}, ternS(g.Owner < 0, "식민지 개척", "자동 원정"), can) {
					_, err := gx.colonyAttack(0, gx.SelP, gx.SelR)
					if err == nil {
						gx.endTurn()
					}
					a.colonyResult(err)
				}
				battleRect := rect{x + w*.51, y, w * .49, 36 * u.Sc}
				if gx.isContinent() {
					battleRect = rect{x, y, w, 36 * u.Sc}
				}
				if u.button(dst, battleRect, "직접 전투", can && !gx.saveBlocked) {
					a.startGxBattle(GxBattle{P: gx.SelP, R: gx.SelR, Att: 0, Def: g.Owner})
					return
				}
				y += 43 * u.Sc
			}
		}
	}
	if y+44*u.Sc < r.Y+r.H {
		a.colonyTimeControls(dst, rect{x, y, w, 34 * u.Sc})
		y += 47 * u.Sc
	}
	if cu.NoteT > 0 {
		for _, l := range u.wrap(cu.Note, w, 12) {
			if y > r.Y+r.H-16*u.Sc {
				break
			}
			u.text(dst, l, x, y, 12, colGold, alignLeft)
			y += 17 * u.Sc
		}
	}
	for _, fi := range gx.ranking() {
		if y > r.Y+r.H-18*u.Sc {
			break
		}
		n, _ := gx.count(fi)
		u.text(dst, fmt.Sprintf("%s · %d구역", gxFacName(gx, fi), n), x, y, 12, ternC(gx.Fac[fi].Alive, colTextDim, colRed), alignLeft)
		y += 18 * u.Sc
	}
}

func (a *App) shotColony(advanced bool) {
	gx := a.gx
	p := gx.Fac[0].Home
	r := 0
	for i, g := range gx.Planets[p].Regions {
		if g.Owner == 0 {
			r = i
			break
		}
	}
	if env := os.Getenv("SHOT_COLONY_ENV"); sfPlanetByKey[env] != nil {
		gx.Planets[p].Env = env
	}
	if advanced {
		c := gx.colonyCity(p, r)
		for y := 2; y < c.Size-2; y++ {
			for x := 2; x < c.Size-2; x++ {
				i := y*c.Size + x
				c.Terrain[i] = 0
				if x%4 == 0 || y%4 == 0 {
					c.Tiles[i] = ColonyTile{Kind: cbRoad, Level: 2}
				} else {
					k := []int{cbHome, cbHome, cbMarket, cbFactory, cbPark, cbResearch}[(x*7+y*3)%6]
					c.Tiles[i] = ColonyTile{Kind: k, Level: 2 + (x+y)%2}
				}
			}
		}
		for i, k := range []int{cbMegaTower, cbArcology, cbFusion, cbWorldFair, cbOrbitalLift} {
			c.Tiles[(5+i*2)*c.Size+7] = ColonyTile{Kind: k, Level: 3}
		}
		c.Population, c.Happiness, c.Traffic, c.Revision = 8400, 86, 58, c.Revision+1
		gx.Planets[p].Orbital = []ColonyProject{{Kind: 0, Owner: 0, Stage: 3}, {Kind: 2, Owner: 0, Stage: 3}}
	}
	a.openColony(p, r)
	a.colu.Speed = 0
	if os.Getenv("SHOT_R24C") != "" {
		a.colu.Zoom = 1
	}
	if z, err := strconv.ParseFloat(os.Getenv("SHOT_COLONY_ZOOM"), 64); err == nil {
		a.colu.Zoom = colonyZoom(z)
	}
	if advanced {
		a.colu.Tab = 4
	}
	a.r24cShot(p, r)
	a.r24tShot()
}
