package main

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

var colonyFlowShot struct {
	turn           int
	treasury       float64
	clickX, clickY float64
	done           bool
}

func (a *App) shotColonyFlow() {
	if (shotScene != "colonyflow" && shotScene != "continentflow") || shotFrames < 4 || colonyFlowShot.done {
		return
	}
	check := func(ok bool, message string) {
		if !ok {
			if a.gx != nil && a.gx.ID != "" {
				if a.gx.isContinent() {
					deleteContinent(a.gx.ID)
				} else {
					deleteGalaxy(a.gx.ID)
				}
			}
			panic("colonyflow: " + message)
		}
	}
	check(a.gx != nil, "campaign was not initialized")
	u, cu, gx := &a.ui, &a.colu, a.gx
	c := gx.colonyCity(cu.P, cu.R)
	check(c != nil, "selected city is missing")
	i := (10+colonyPad)*c.Size + 11 + colonyPad
	check(i < len(c.Tiles), "target tile is outside the city")
	panelW := math.Max(310*u.Sc, float64(u.W)*.29)
	area := colonyViewport(u)
	panel := rect{float64(u.W) - panelW - 10*u.Sc, 65 * u.Sc, panelW, float64(u.H) - 77*u.Sc}
	body := rect{panel.X + 14*u.Sc, panel.Y + 89*u.Sc, panel.W - 28*u.Sc, panel.H - 103*u.Sc}
	buildW := (body.W - 8*u.Sc) / 2
	home := rect{body.X + buildW + 8*u.Sc, body.Y + 44*u.Sc, buildW, 48 * u.Sc}
	timeW := math.Min(area.W, 440*u.Sc)
	buttonW := (timeW - 12*u.Sc) / 3
	month := rect{area.X + 2*(buttonW+6*u.Sc), float64(u.H) - 64*u.Sc, buttonW, 38 * u.Sc}
	clickAt := func(x, y float64) {
		colonyFlowShot.clickX, colonyFlowShot.clickY = x, y
		u.mx, u.my = x, y
		u.clk = click{x, y, ebiten.MouseButtonLeft, true}
		shotInject = true
	}
	clickRect := func(r rect) { clickAt(r.X+r.W/2, r.Y+r.H/2) }
	switch shotFrames {
	case 4:
		check(a.scene == sColony && cu.Tab == 0 && cu.Category == 0 && cu.Speed == 0, "initial construction panel is not ready")
		check(c.Tiles[i].Kind == cbEmpty, "target tile is occupied before placement")
		colonyFlowShot.turn, colonyFlowShot.treasury = gx.Turn, gx.Colony.Factions[0].Treasury
		clickRect(home)
	case 6:
		check(cu.Tool == cbHome, "housing catalogue click did not select the build tool")
		projection := colonyCameraProjection(c.Size, int(area.W), int(area.H), cu.Zoom, cu.PanX, cu.PanY)
		x, y := projection.project(11.5+colonyPad, 10.5+colonyPad, 0)
		tx, ty := projection.pick(x, y)
		check(tx == 11+colonyPad && ty == 10+colonyPad, "target tile projection did not round-trip before click injection")
		clickAt(area.X+x, area.Y+y)
	case 8:
		check(c.Tiles[i].Kind == cbHome && c.Tiles[i].Work == 2, fmt.Sprintf("tile click did not start two-month housing construction: click=(%.2f,%.2f) hover=(%.2f,%.2f) selected=(%d,%d) kind=%d work=%.2f tool=%d note=%q", colonyFlowShot.clickX, colonyFlowShot.clickY, u.mx, u.my, cu.TileX, cu.TileY, c.Tiles[i].Kind, c.Tiles[i].Work, cu.Tool, cu.Note))
		check(math.Abs(gx.Colony.Factions[0].Treasury-(colonyFlowShot.treasury-colonyBuildDef(cbHome).Cost)) < 1e-7, "placement did not deduct the exact construction cost")
		check(cu.TileX == 11+colonyPad && cu.TileY == 10+colonyPad, "mouse projection selected the wrong tile")
		clickRect(month)
	case 10:
		check(gx.Turn == colonyFlowShot.turn+1 && c.Tiles[i].Work == 1, "first month click did not advance exactly one construction month")
		clickRect(month)
	case 12:
		check(gx.Turn == colonyFlowShot.turn+2 && c.Tiles[i].Work == 0, "second month click did not complete construction")

		gx.Log = append(gx.Log, "campaign_flow_manual_save_probe")
		clickRect(rect{float64(u.W) - 2*108*u.Sc, 10 * u.Sc, 100 * u.Sc, 34 * u.Sc})
	case 14:
		check(cu.Note == "캠페인을 저장했습니다.", "manual save button was not activated")
		restored := readGalaxy(gx.path())
		check(restored != nil, "saved campaign could not be read")
		rc := restored.colonyCity(cu.P, cu.R)
		check(rc != nil && rc.Tiles[i].Kind == cbHome && rc.Tiles[i].Work == 0 && restored.Turn == gx.Turn, "saved housing or construction month did not round-trip")
		check(restored.Colony.Factions[0].Treasury == gx.Colony.Factions[0].Treasury, "saved treasury differs from the displayed campaign")
		check(len(restored.Log) > 0 && restored.Log[len(restored.Log)-1] == "campaign_flow_manual_save_probe", "manual save did not persist the latest state")
		a.gx = restored
		clickRect(rect{panel.X + 10*u.Sc + 2*(panel.W-24*u.Sc)/3, panel.Y + 10*u.Sc, (panel.W - 30*u.Sc) / 3, 31 * u.Sc})
	case 16:
		check(a.scene == sColony && cu.Tab == 2, "research tab click did not open research and policy controls")
		clickRect(rect{float64(u.W) - 3*108*u.Sc, 10 * u.Sc, 100 * u.Sc, 34 * u.Sc})
	case 18:
		check(a.scene == sGalaxy, "galaxy navigation click did not return to the galaxy map")
		if gx.isContinent() {
			deleteContinent(gx.ID)
		} else {
			deleteGalaxy(gx.ID)
		}
		check(readGalaxy(gx.path()) == nil, "temporary campaign save was not removed")
		colonyFlowShot.done = true
		fmt.Printf("{\"check\":\"colonyflow\",\"ok\":true,\"built_kind\":%d,\"months\":%d,\"treasury\":%.2f,\"restored\":true,\"research_tab\":true,\"galaxy_view\":true,\"temporary_save_removed\":true}\n", cbHome, gx.Turn-colonyFlowShot.turn, gx.Colony.Factions[0].Treasury)
	}
}
