package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type sheetGame struct {
	path, kind string
	done       bool
	frame      int
}

func (s *sheetGame) Update() error {
	if s.done {
		return ebiten.Termination
	}
	return nil
}

func (s *sheetGame) Layout(w, h int) (int, int) { return 64, 64 }

func (s *sheetGame) Draw(screen *ebiten.Image) {
	s.frame++
	if s.frame < 2 || s.done {
		return
	}
	var cells []*Sprite
	var labels []string
	S := 1.6
	switch s.kind {
	case "wonders":
		S = 1.1
		for i, c := range GD.Civs {
			cells = append(cells, RenderMesh(buildingMesh(BWonder, c, playerColors[i%8], 3), S, true, 0.3))
			labels = append(labels, c.Key)
		}
	case "buildings":
		S = 1.0
		for _, key := range []string{"Britons", "Teutons", "Vikings", "Slavs", "Byzantines", "Romans", "Armenians", "Saracens", "Malians", "Mongols", "Japanese", "Khmer", "Hindustanis", "Aztecs", "Incas"} {
			c := GD.CivByKey[key]
			for _, k := range []BKind{BTownCenter, BHouse, BMill, BBarracks, BMarket, BMonastery, BCastle, BTower} {
				cells = append(cells, RenderMesh(buildingMesh(k, c, playerColors[0], 2), S, true, 0.3))
				labels = append(labels, key)
			}
		}
	case "roster", "aroster":

		var civs []*CivData
		for _, c := range GD.Civs {
			if s.kind == "roster" && c.Ancient != AncientOnly {
				civs = append(civs, c)
			}
			if s.kind == "aroster" && c.Ancient != AncientNone {
				civs = append(civs, playerCiv(c, false, true))
			}
		}
		sort.Slice(civs, func(i, j int) bool { return civs[i].Name < civs[j].Name })
		page, _ := strconv.Atoi(os.Getenv("SHEET_PAGE"))
		per := 14
		lo, hi := page*per, min(len(civs), page*per+per)
		for ci := lo; ci < hi; ci++ {
			c := civs[ci]
			name := c.Name
			if s.kind == "aroster" {
				name = dispCivName(c.Key, true)
			}
			fmt.Println("ROW", ci-lo, name)
			for _, key := range []string{"villager", "longsword", "archer", "knight", "uu", "wgalley"} {
				id := unitID(c, key)
				u := GD.Units[id]
				if u == nil {
					cells = append(cells, &Sprite{Img: ebiten.NewImage(8, 8), W: 8, H: 8})
					continue
				}
				sc := 2.6
				switch {
				case u.Cat == "ship":
					sc = 1.0
				case u.Cat == "siege":
					sc = 1.3
				case u.Cat == "elephant":
					sc = 1.5
				case u.Cat == "cavalry" || u.Cat == "camel" || u.Cat == "horsearcher":
					sc = 2.0
				}
				cells = append(cells, RenderMesh(unitMesh(u, c, playerColors[(ci-lo)%8], 0.6, 0, 0), sc, true, 0.3))
			}
		}
	case "walkgif":

		for _, it := range []struct {
			civ, key string
			sc       float64
		}{{"Britons", "longsword", 4}, {"Saracens", "archer", 4}, {"Franks", "knight", 3}, {"Mongols", "lightcav", 3}} {
			c := GD.CivByKey[it.civ]
			u := GD.Units[unitID(c, it.key)]
			for _, n := range []int{4, 8} {
				walkFrames = n
				for f := 0; f < 8; f++ {
					fr := f
					if n == 4 {
						fr = f / 2
					}
					cells = append(cells, RenderMesh(unitMesh(u, c, playerColors[0], 0.6, 1, fr), it.sc, true, 0.3))
				}
			}
			walkFrames = 8
		}
	case "sfunits", "sfbld", "sfroster", "sfhd", "sfcompare":
		cells = sfSheetCells(s.kind)
	case "sfmega":
		cells = megaSheetCells()
	case "sfnature":
		cells = xteSheetCells()
	case "eaship2":
		for _, key := range []string{"Koreans", "Chinese", "Japanese"} {
			c := GD.CivByKey[key]
			for _, k := range []string{"galley", "wgalley", "galleon", "cgalleon", "uu2"} {
				u := GD.Units[unitID(c, k)]
				if u == nil || u.Cat != "ship" {
					cells = append(cells, &Sprite{Img: ebiten.NewImage(8, 8), W: 8, H: 8})
					continue
				}
				cells = append(cells, RenderMesh(unitMesh(u, c, playerColors[1], -0.35, 0, 0), 1.8, true, 0.3))
			}
		}
	case "civfocus":

		for _, it := range []struct{ civ, key string }{
			{"Britons", "longsword"}, {"Franks", "longsword"}, {"Burgundians", "longsword"}, {"Teutons", "longsword"}, {"Poles", "longsword"}, {"Spanish", "longsword"},
			{"Turks", "longsword"}, {"Berbers", "longsword"}, {"Ethiopians", "spear"}, {"Malians", "spear"}, {"Cumans", "longsword"}, {"Tatars", "longsword"},
			{"Incas", "spear"}, {"Mapuche", "spear"}, {"Muisca", "spear"}, {"Tupi", "spear"}, {"Dravidians", "spear"}, {"Khmer", "spear"},
			{"Vikings", "longsword"}, {"Danes", "longsword"}, {"Celts", "longsword"}, {"Bulgarians", "longsword"}, {"Georgians", "longsword"}, {"Gurjaras", "archer"},
			{"Thracians", "spear"}, {"Greeks", "spear"}, {"Spartans", "spear"}, {"Babylonians", "spear"}, {"Koreans", "villager"}, {"Burmese", "longsword"},
		} {
			c := GD.CivByKey[it.civ]
			if c.Ancient == AncientOnly || it.civ == "Spartans" {
				c = playerCiv(c, false, true)
			}
			u := GD.Units[unitID(c, it.key)]
			if u == nil {
				cells = append(cells, &Sprite{Img: ebiten.NewImage(8, 8), W: 8, H: 8})
				continue
			}
			cells = append(cells, RenderMesh(unitMesh(u, c, playerColors[1], 0.6, 0, 0), 4.2, true, 0.3))
		}
	case "civships":

		for _, c := range GD.Civs {
			u := GD.Units[unitID(c, "wgalley")]
			if u == nil || u.Cat != "ship" {
				u = GD.Units[unitID(c, "galley")]
			}
			if u == nil || u.Cat != "ship" {
				cells = append(cells, &Sprite{Img: ebiten.NewImage(8, 8), W: 8, H: 8})
				continue
			}
			cells = append(cells, RenderMesh(unitMesh(u, c, playerColors[0], -0.35, 0, 0), 0.95, true, 0.3))
		}
	case "eashipbig":

		for _, it := range []struct {
			civ, key string
			dir      float64
		}{{"Koreans", "galleon", -0.35}, {"Koreans", "uu2", -0.35}, {"Koreans", "uu2", 2.6}, {"Chinese", "galleon", -0.35}, {"Japanese", "galleon", -0.35}, {"Japanese", "wgalley", 2.6}} {
			c := GD.CivByKey[it.civ]
			cells = append(cells, RenderMesh(unitMesh(GD.Units[unitID(c, it.key)], c, playerColors[1], it.dir, 0, 0), 3.4, true, 0.3))
		}
	case "eabig":
		civs := []string{"Koreans", "Chinese", "Wei", "Japanese", "Jurchens", "Khitans", "Mongols"}
		for _, key := range civs {
			c := GD.CivByKey[key]
			for _, k := range []string{"villager", "longsword", "spear", "archer", "knight", "uu"} {
				u := GD.Units[unitID(c, k)]
				f := 6.0
				if u.Cat == "cavalry" || u.Cat == "horsearcher" {
					f = 4.2
				}
				cells = append(cells, RenderMesh(unitMesh(u, c, playerColors[1], 0.6, 0, 0), f, true, 0.3))
			}
		}
	case "eaunits", "eaships":

		civs := []string{"Koreans", "Chinese", "Wei", "Japanese", "Jurchens", "Khitans", "Mongols"}
		keys := []string{"villager", "longsword", "spear", "archer", "skirm", "lightcav", "knight", "cavarcher", "uu", "uu2"}
		sc := 3.0
		if s.kind == "eaships" {
			keys = []string{"fishing", "transport", "galley", "wgalley", "galleon", "fireship", "cgalleon", "uu2"}
			sc = 1.1
		}
		for _, key := range civs {
			c := GD.CivByKey[key]
			for _, k := range keys {
				id := unitID(c, k)
				u := GD.Units[id]
				if u == nil || (s.kind == "eaships" && k == "uu2" && u.Cat != "ship") {
					cells = append(cells, &Sprite{Img: ebiten.NewImage(8, 8), W: 8, H: 8})
					continue
				}
				f := sc
				if s.kind == "eaunits" && (u.Cat == "cavalry" || u.Cat == "horsearcher" || u.Cat == "camel") {
					f = sc * 0.75
				}
				cells = append(cells, RenderMesh(unitMesh(u, c, playerColors[1], 0.6, 0, 0), f, true, 0.3))
			}
		}
	case "shipbig":
		for _, it := range []struct{ civ, key string }{{"Britons", "galleon"}, {"Vikings", "uu2"}, {"Japanese", "wgalley"}, {"Portuguese", "galleon"}, {"Chinese", "wgalley"}, {"Saracens", "wgalley"}} {
			c := GD.CivByKey[it.civ]
			cells = append(cells, RenderMesh(unitMesh(GD.Units[unitID(c, it.key)], c, playerColors[0], -0.3, 0, 0), 2.2, true, 0.3))
		}
	case "unitbig":

		for _, it := range []struct {
			civ string
			id  int
		}{{"Britons", 83}, {"Britons", 77}, {"Japanese", 77}, {"Saracens", 4}, {"Franks", 38}, {"Mongols", 546}, {"Aztecs", 751}, {"Koreans", singiID}} {
			c := GD.CivByKey[it.civ]
			sc := 6.0
			if GD.Units[it.id].Cat == "cavalry" {
				sc = 4.5
			}
			cells = append(cells, RenderMesh(unitMesh(GD.Units[it.id], c, playerColors[0], 0.6, 0, 0), sc, true, 0.3))
		}
	case "look":

		S = 1.3
		for _, it := range []struct {
			civ string
			k   BKind
		}{{"Franks", BTownCenter}, {"Italians", BMarket}, {"Britons", BCastle}, {"Mayans", BMonastery}, {"Spanish", BHouse}, {"Japanese", BBarracks}} {
			c := GD.CivByKey[it.civ]
			cells = append(cells, RenderMesh(buildingMesh(it.k, c, playerColors[0], 3), S, true, 0.32))
			labels = append(labels, it.civ)
		}
		for i, id := range []int{83, 77, 4, 38, 329, 36} {
			c := GD.CivByKey[[]string{"Franks", "Teutons", "Britons", "Franks", "Saracens", "Turks"}[i]]
			cells = append(cells, RenderMesh(unitMesh(GD.Units[id], c, playerColors[1], 0.6, 1, 1), 3.2, true, 0.32))
			labels = append(labels, GD.Units[id].Name)
		}
		for _, nk := range []NatKind{NTree, NGold, NBerry} {
			var m *Mesh
			if nk == NTree {
				m = treeMesh(0, 0)
			} else {
				m = natMesh(nk, 0)
			}
			cells = append(cells, RenderMesh(m, 2, true, 0.32))
			labels = append(labels, natNames[nk])
		}
	case "wondersize":
		S = 0.9
		for _, key := range []string{"Britons", "Japanese", "Aztecs", "Saracens"} {
			c := GD.CivByKey[key]
			cells = append(cells, RenderMesh(buildingMesh(BTownCenter, c, playerColors[0], 3), S, true, 0.3))
			labels = append(labels, "tc")
			cells = append(cells, RenderMesh(buildingMesh(BWonder, c, playerColors[0], 3), S, true, 0.3))
			labels = append(labels, "wonder")
		}
	case "sizes":
		S = 2.0
		c := GD.CivByKey["Franks"]
		cells = append(cells, RenderMesh(buildingMesh(BHouse, c, playerColors[0], 1), S, true, 0.3))
		labels = append(labels, "house")
		for i, id := range []int{83, 74, 4, 38, 329, 1132, 1258, 280, 279, 36, 331, 42, 539, hwachaID, singiID, 17} {
			u := GD.Units[id]
			anim := 0
			if i == 10 {
				anim = 3
			}
			cells = append(cells, RenderMesh(unitMesh(u, c, playerColors[0], math.Pi/4, anim, 0), S, true, 0.3))
			labels = append(labels, u.Int)
		}
	case "construct":
		S = 1.2
		for _, key := range []string{"Britons", "Japanese"} {
			c := GD.CivByKey[key]
			st := styleOf(c)
			for _, k := range []BKind{BHouse, BBarracks, BCastle, BTownCenter} {
				for stage := 0; stage < constructStages; stage++ {
					sz := bdefs[k].Size
					cells = append(cells, RenderMesh(constructionMesh(buildingMesh(k, c, playerColors[0], 2), k, st, sz, sz, stage), S, true, 0.3))
					labels = append(labels, fmt.Sprintf("%d %d", k, stage))
				}
				cells = append(cells, RenderMesh(buildingMesh(k, c, playerColors[0], 2), S, true, 0.3))
				labels = append(labels, "done")
			}
			for _, sz := range []int{1, 2, 3, 4} {
				cells = append(cells, RenderMesh(rubbleMesh(sz, sz, st, int64(sz)), S, false, 0.3))
				labels = append(labels, "rubble")
			}
			for _, id := range []int{74, 4, 38, 1258, 1132, 83} {
				cells = append(cells, RenderMesh(deadMesh(GD.Units[id], c, playerColors[0], math.Pi/4), S*1.6, false, 0.3))
				labels = append(labels, "dead")
			}
		}
	case "walls":
		S = 2.2
		for _, key := range []string{"Britons", "Saracens", "Japanese", "Aztecs"} {
			c := GD.CivByKey[key]
			for _, v := range []int{1 | 4, 2 | 8, 1 | 2, 16, 15, 0} {
				cells = append(cells, RenderMesh(buildingMeshV(BPalisade, c, playerColors[0], 1, v), S, true, 0.3))
				labels = append(labels, fmt.Sprintf("pal %d", v))
			}
			for _, v := range []int{1 | 4, 2 | 8, 1 | 2, 16, 15, 1 | 4 | vFort} {
				cells = append(cells, RenderMesh(buildingMeshV(BWall, c, playerColors[0], 2, v), S, true, 0.3))
				labels = append(labels, fmt.Sprintf("wall %d", v))
			}
			for _, v := range []int{0, vGateY, vGateOpen, vGateY | vGateOpen} {
				cells = append(cells, RenderMesh(buildingMeshV(BPalGate, c, playerColors[1], 1, v), S*0.7, true, 0.3))
				labels = append(labels, fmt.Sprintf("palgate %d", v))
				cells = append(cells, RenderMesh(buildingMeshV(BGate, c, playerColors[1], 2, v), S*0.7, true, 0.3))
				labels = append(labels, fmt.Sprintf("gate %d", v))
			}
			cells = append(cells, RenderMesh(buildingMesh(BBombard, c, playerColors[2], 3), S, true, 0.3))
			labels = append(labels, "bombard")
		}
	case "units":
		S = 2.4
		ids := []int{83, 74, 567, 358, 4, 492, 7, 5, 448, 569, 329, 1132, 39, 125, 1258, 280, 279, 331, 13, 442}
		for _, c := range GD.Civs {
			for _, u := range c.UU {
				ids = append(ids, u.ID)
			}
		}
		for i, id := range ids {
			c := GD.Civs[0]
			for _, cc := range GD.Civs {
				if cc.IsUU(id) {
					c = cc
				}
			}
			cells = append(cells, RenderMesh(unitMesh(GD.Units[id], c, playerColors[i%8], 0.3, 2, 1), S, true, 0.3))
			labels = append(labels, GD.Units[id].Int)
		}
	case "idle", "idlewalk":
		S = 3.2
		anim := 0
		if s.kind == "idlewalk" {
			anim = 1
		}
		ids := []int{83, 74, 567, 358, 4, 492, 7, 5, 448, 569, 125, 1258, 280, 13, 38, 291, 40, 46, 1129}
		civs := []string{"Britons", "Franks", "Teutons", "Japanese", "Saracens", "Mongols", "Aztecs", "Vikings"}
		for i, id := range ids {
			if GD.Units[id] == nil {
				continue
			}
			c := GD.CivByKey[civs[i%len(civs)]]
			cells = append(cells, RenderMesh(unitMesh(GD.Units[id], c, playerColors[i%8], 0.6, anim, 1), S, true, 0.3))
		}
		for _, key := range []string{"Britons", "Japanese", "Teutons", "Mongols", "Spanish", "Aztecs", "Vikings", "Persians", "Byzantines", "Koreans", "Malians", "Poles", "Romans"} {
			c := GD.CivByKey[key]
			cells = append(cells, RenderMesh(unitMesh(GD.Units[c.UU[0].ID], c, playerColors[1], 0.6, anim, 1), S, true, 0.3))
		}
	case "ancbld":
		S = 0.62
		for i, d := range ancCivDefs {
			c := GD.CivByKey[d.key]
			for _, ka := range [][2]int{{int(BHouse), 0}, {int(BHouse), 2}, {int(BTownCenter), 2}, {int(BBarracks), 2}, {int(BMonastery), 3}, {int(BTower), 2}, {int(BDock), 2}} {
				cells = append(cells, RenderMesh(buildingMesh(BKind(ka[0]), c, playerColors[i%8], ka[1]), S, true, 0.3))
			}
		}
	case "pasture":
		S = 1.6
		kh, fr := GD.CivByKey["Khitans"], GD.CivByKey["Franks"]
		for _, n := range []int{0, 3, 6, 9} {
			cells = append(cells, RenderMesh(buildingMeshV(BPasture, kh, playerColors[1], 2, n), S, true, 0.3))
		}
		cells = append(cells, RenderMesh(buildingMesh(BFarm, fr, playerColors[0], 2), S, true, 0.3))
		cells = append(cells, RenderMesh(buildingMesh(BMill, kh, playerColors[1], 2), S, true, 0.3))
	case "uniques":
		S = 1.4
		for _, it := range []struct {
			civ string
			k   BKind
		}{{"Portuguese", BFeitoria}, {"Persians", BCaravanserai}, {"Hindustanis", BCaravanserai}, {"Bulgarians", BKrepost},
			{"Sicilians", BTower}, {"Poles", BMill}, {"Incas", BMill}, {"Mapuche", BMill}, {"Armenians", BMonastery},
			{"Georgians", BMonastery}, {"Malay", BDock}} {
			c := GD.CivByKey[it.civ]
			if c == nil {
				continue
			}
			for _, age := range []int{2, 3} {
				cells = append(cells, RenderMesh(buildingMesh(it.k, c, playerColors[age-1], age), S, true, 0.3))
				labels = append(labels, it.civ)
			}
		}
		ko, ar := GD.CivByKey["Koreans"], GD.CivByKey["Armenians"]
		for _, id := range []int{singiID, singiEID} {
			cells = append(cells, RenderMesh(unitMesh(GD.Units[id], ko, playerColors[1], 0.5, 0, 1), 2.4, true, 0.3))
			labels = append(labels, "Koreans")
		}
		cells = append(cells, RenderMesh(unitMesh(GD.Units[goliCartID], ar, playerColors[2], 0.5, 0, 1), 2.4, true, 0.3))
		labels = append(labels, "goli")
		for _, id := range []int{36, 1001, 1709, 4} {
			cells = append(cells, RenderMesh(unitMesh(GD.Units[id], GD.CivByKey["Portuguese"], playerColors[0], 0.5, 0, 1), 2.4, true, 0.3))
			labels = append(labels, GD.Units[id].Name)
		}
	case "ancwonders":
		S = 0.8
		for i, d := range ancCivDefs {
			c := GD.CivByKey[d.key]
			cells = append(cells, RenderMesh(buildingMesh(BWonder, c, playerColors[i%8], 3), S, true, 0.3))
			labels = append(labels, d.key)
		}
	case "ancunits":
		S = 2.2
		for _, key := range []string{"Egyptians", "Greeks", "Hittites", "Sopuvi", "Achaemenids"} {
			c := GD.CivByKey[key]
			for _, d := range ancUnitDefs {
				if d.id >= aUndying || (d.id >= aScoutShip && d.id <= aFireGalley2) {
					continue
				}
				cells = append(cells, RenderMesh(unitMesh(GD.Units[d.id], c, playerColors[1], 0.5, 0, 1), S, true, 0.3))
			}
		}
		for _, d := range ancUnitDefs {
			if d.id >= aUndying && d.id%2 == aUndying%2 {
				c := GD.Civs[0]
				for _, cc := range GD.Civs {
					if cc.IsUU(d.id) {
						c = cc
					}
				}
				cells = append(cells, RenderMesh(unitMesh(GD.Units[d.id], c, playerColors[2], 0.5, 0, 1), S, true, 0.3))
			}
		}
	case "ancships":
		S = 1.3
		for i, key := range []string{"Egyptians", "Greeks", "Phoenicians", "Minoans", "LacViet", "Sopuvi", "Choson"} {
			c := GD.CivByKey[key]
			for _, id := range []int{aScoutShip, aWarGalley, aTrireme, aCatTrireme, aJuggernaut, aFireGalley, 13, 545, 17} {
				cells = append(cells, RenderMesh(unitMesh(GD.Units[id], c, playerColors[i%8], 0.5, 1, 1), S, true, 0.3))
			}
		}
	case "ages":
		S = 0.9
		for _, key := range []string{"Britons", "Teutons", "Japanese", "Persians", "Byzantines", "Aztecs"} {
			c := GD.CivByKey[key]
			for _, k := range []BKind{BHouse, BTownCenter} {
				for age := 0; age < 4; age++ {
					cells = append(cells, RenderMesh(buildingMesh(k, c, playerColors[0], age), S, true, 0.3))
				}
			}
		}
	case "civbld", "civbld2":
		S = 0.75
		k := BTownCenter
		if s.kind == "civbld2" {
			k = BMonastery
		}
		for i, c := range GD.Civs {
			cells = append(cells, RenderMesh(buildingMesh(k, c, playerColors[i%8], 2), S, true, 0.3))
			cells = append(cells, RenderMesh(buildingMesh(BHouse, c, playerColors[i%8], 2), S, true, 0.3))
		}
	case "castles":
		S = 0.9
		for _, key := range []string{"Britons", "Teutons", "Japanese", "Persians", "Khmer", "Aztecs", "Slavs", "Malians"} {
			c := GD.CivByKey[key]
			cells = append(cells, RenderMesh(buildingMesh(BCastle, c, playerColors[0], 2), S, true, 0.3))
			cells = append(cells, RenderMesh(buildingMesh(BCastle, c, playerColors[0], 3), S, true, 0.3))
			for age := 1; age < 4; age++ {
				cells = append(cells, RenderMesh(buildingMesh(BTower, c, playerColors[0], age), S*1.5, true, 0.3))
			}
			cells = append(cells, RenderMesh(buildingMesh(BBarracks, c, playerColors[0], 1), S, true, 0.3))
			cells = append(cells, RenderMesh(buildingMesh(BBarracks, c, playerColors[0], 3), S, true, 0.3))
			cells = append(cells, RenderMesh(buildingMesh(BMarket, c, playerColors[0], 3), S, true, 0.3))
		}
	case "tiers":
		S = 2.6
		c := GD.CivByKey["Franks"]
		byInt := map[string]*UnitData{}
		for _, u := range GD.Units {
			byInt[u.Int] = u
		}
		for _, row := range [][]string{{"h_levy_footman", "h_mailed_footman", "h_sword_footman", "h_greatsword_footman", "h_guard_swordsman"}, {"h_spear_and_shield_footman", "h_long_spear_footman", "h_polearm_footman", "h_bowman", "h_crossbow_soldier", "h_heavy_crossbow_soldier"}, {"h_javelineer", "h_javelineer_v", "h_guard_javelineer", "h_mounted_bowman", "h_armoured_mounted_bowman"}, {"h_outrider", "h_light_horseman", "h_raider_horseman", "h_knight", "h_senior_knight", "h_guard_knight"}, {"h_ram_wagon", "h_plated_ram_wagon", "h_great_ram_wagon", "h_stone_engine", "h_heavy_stone_engine", "h_siege_stone_engine"}, {"h_light_oarship", "h_war_oarship", "h_great_sail_oarship", "h_bolt_engine", "h_heavy_bolt_engine", "h_clan_swordmaster", "h_clan_swordmaster_v"}} {
			for i := 0; i < 8; i++ {
				if i >= len(row) || byInt[row[i]] == nil {
					cells = append(cells, &Sprite{Img: ebiten.NewImage(8, 8), W: 8, H: 8})
					continue
				}
				anim := 0
				if s.frame%2 == 1 {
					anim = 0
				}
				cells = append(cells, RenderMesh(unitMesh(byInt[row[i]], c, playerColors[0], 0.6, anim, 1), S, true, 0.3))
			}
		}
	case "allciv", "allciv2":
		S = 0.6
		civs := GD.Civs[:28]
		if s.kind == "allciv2" {
			civs = GD.Civs[28:]
		}
		for i, c := range civs {
			for age := 0; age < 4; age++ {
				cells = append(cells, RenderMesh(buildingMesh(BHouse, c, playerColors[i%8], age), S*1.3, true, 0.3))
			}
			cells = append(cells, RenderMesh(buildingMesh(BTownCenter, c, playerColors[i%8], 0), S, true, 0.3))
			cells = append(cells, RenderMesh(buildingMesh(BTownCenter, c, playerColors[i%8], 3), S, true, 0.3))
		}
	case "trap":
		S = 1.6
		for _, key := range []string{"Vikings", "Japanese", "Malay"} {
			c := GD.CivByKey[key]
			cells = append(cells, RenderMesh(buildingMeshV(BFishTrap, c, playerColors[0], 1, 0), S, true, 0.3))
			cells = append(cells, RenderMesh(buildingMeshV(BFishTrap, c, playerColors[1], 1, 1), S, true, 0.3))
		}
	case "docks":
		S = 1.3
		for _, key := range []string{"Britons", "Vikings", "Japanese", "Persians", "Malians", "Aztecs", "Byzantines", "Khmer"} {
			c := GD.CivByKey[key]
			for _, age := range []int{0, 3} {
				cells = append(cells, RenderMesh(buildingMesh(BDock, c, playerColors[0], age), S, true, 0.3))
			}
		}
	case "siege":
		S = 2.4
		for _, it := range []struct {
			id   int
			civ  string
			anim int
		}{{280, "Britons", 0}, {550, "Britons", 2}, {588, "Celts", 0}, {hwachaID, "Koreans", 0}, {hwachaID, "Chinese", 2}, {heavyHwachaID, "Japanese", 0}, {heavyHwachaID, "Wu", 2}} {
			cells = append(cells, RenderMesh(unitMesh(GD.Units[it.id], GD.CivByKey[it.civ], playerColors[0], 0.6, it.anim, 2), S, true, 0.3))
		}
	case "civcastle", "civtower":
		S = 0.62
		for i, c := range GD.Civs {
			if s.kind == "civcastle" {
				cells = append(cells, RenderMesh(buildingMesh(BCastle, c, playerColors[i%8], 3), S, true, 0.3))
			} else {
				cells = append(cells, RenderMesh(buildingMesh(BTower, c, playerColors[i%8], 3), S*1.6, true, 0.3))
			}
		}
	case "civunits":
		S = 2.2
		for i, c := range GD.Civs {
			cells = append(cells, RenderMesh(unitMesh(GD.Units[83], c, playerColors[i%8], 0.6, 0, 0), S, true, 0.3))
			cells = append(cells, RenderMesh(unitMesh(GD.Units[75], c, playerColors[i%8], 0.6, 0, 0), S, true, 0.3))
		}
	case "one":

		c := GD.CivByKey[os.Getenv("SHEET_CIV")]
		id, _ := strconv.Atoi(os.Getenv("SHEET_UNIT"))
		for _, d := range []float64{0.4, -0.6, 2.0, 3.6} {
			cells = append(cells, RenderMesh(unitMesh(GD.Units[id], c, playerColors[1], d, 0, 0), 5, true, 0.3))
		}
	case "armor":
		S = 2.3
		for i, key := range []string{"Koreans", "Chinese", "Japanese", "Britons", "Spanish", "Turks", "Persians", "Mongols", "Byzantines", "Hindustanis", "Aztecs", "Incas", "Malians", "Khmer", "Slavs"} {
			c := GD.CivByKey[key]
			for _, id := range []int{74, 75, 77, 93, 4, 38, 569} {
				cells = append(cells, RenderMesh(unitMesh(GD.Units[id], c, playerColors[i%8], 0.4, 0, 0), S, true, 0.3))
			}
		}
	case "turtle":
		S = 1.6
		c := GD.CivByKey["Koreans"]
		for _, dir := range []float64{0, 0.8, 2.4, 3.9} {
			for _, id := range []int{831, 832} {
				cells = append(cells, RenderMesh(unitMesh(GD.Units[id], c, playerColors[0], dir, 0, 0), S, true, 0.3))
			}
		}
	case "ships":
		S = 0.9
		for _, key := range []string{"Britons", "Vikings", "Slavs", "Italians", "Turks", "Portuguese", "Saracens", "Chinese", "Japanese", "Koreans", "Khmer", "Malay", "Hindustanis", "Aztecs", "Incas", "Malians"} {
			c := GD.CivByKey[key]
			for _, id := range []int{13, 17, 539, 21, 442, 529, 420} {
				if GD.Units[id] == nil {
					continue
				}
				cells = append(cells, RenderMesh(unitMesh(GD.Units[id], c, playerColors[0], -0.3, 0, 0), S, true, 0.3))
			}
		}
	case "uships":
		S = 0.9
		for _, it := range []struct {
			civ string
			id  int
		}{{"Vikings", 250}, {"Portuguese", 1004}, {"Dravidians", 1750}, {"Byzantines", 1795}, {"Wu", 1302}, {"Wu", 1948}, {"Wei", 1948}, {"Teutons", 2626}, {"Spanish", 2628}, {"Italians", 2633}} {
			if GD.Units[it.id] == nil {
				continue
			}
			cells = append(cells, RenderMesh(unitMesh(GD.Units[it.id], GD.CivByKey[it.civ], playerColors[0], 0.6, 0, 0), S, true, 0.3))
		}
	case "sea":
		S = 0.7
		for _, key := range []string{"Burmese", "Khmer", "Malay", "Vietnamese"} {
			c := GD.CivByKey[key]
			for _, it := range []struct {
				k   BKind
				age int
			}{{BHouse, 0}, {BHouse, 3}, {BTownCenter, 1}, {BTownCenter, 3}, {BBarracks, 2}, {BMarket, 3}, {BMonastery, 3}, {BCastle, 3}, {BTower, 3}} {
				sc := S
				if bdefs[it.k].Size <= 2 {
					sc = S * 1.4
				}
				cells = append(cells, RenderMesh(buildingMesh(it.k, c, playerColors[0], it.age), sc, true, 0.3))
			}
		}
	case "icons":
		u := &UI{Sc: 1, icons: map[iconKey]*ebiten.Image{}}
		c := GD.CivByKey["Japanese"]
		for _, k := range []BKind{BTownCenter, BHouse, BBarracks, BCastle, BMarket, BWonder} {
			im := u.bldIcon(k, c, 0, 2, 128)
			cells = append(cells, &Sprite{Img: im, W: 128, H: 128})
		}
		for _, id := range []int{83, 4, 38, 291} {
			im := u.unitIcon(id, c, 0, 128)
			cells = append(cells, &Sprite{Img: im, W: 128, H: 128})
		}
		initFonts()
		for _, t := range []int{101, 22, 213, 8, 202, 55, 278, 14, 67, 199, 74, 81, 211, 215, 602, 437, 435, 93, 50, 47, 140, 377, 231, 230, 315, 65, 23, 999} {
			bk := BBlacksmith
			if td := techByID[t]; td != nil {
				bk = td.Bld
			}
			im := u.techIcon(t, bk, 96)
			cells = append(cells, &Sprite{Img: im, W: 96, H: 96})
		}
	case "scales":
		c := GD.CivByKey["Japanese"]
		for _, sc := range []float64{0.25, 0.35, 0.5, 0.7, 1.0} {
			cells = append(cells, RenderMesh(buildingMesh(BTownCenter, c, playerColors[0], 2), sc, false, 0))
		}
	case "scalesflat":
		c := GD.CivByKey["Japanese"]
		for _, sc := range []float64{0.25, 0.35, 0.5, 0.7, 1.0} {
			m := buildingMesh(BTownCenter, c, playerColors[0], 2)
			for _, pt := range m.Parts {
				for i := range pt.F {
					pt.F[i].M = MatFlat
				}
			}
			cells = append(cells, RenderMesh(m, sc, false, 0))
		}
	case "boxes":
		for _, sc := range []float64{0.25, 0.35, 0.5, 0.7, 1.0} {
			m := NewMesh()
			m.Box(0, 0, 0, 4, 4, 0.3, hexc(0xa0a0a0), hexc(0xc0c0c0))
			m.Begin(2)
			m.Box(1, 1, 0.3, 3, 3, 1.5, hexc(0xa08060), hexc(0xc0a080))
			cells = append(cells, RenderMesh(m, sc, false, 0))
		}
	case "units2":
		S = 3.2
		ids := []int{83, 74, 567, 358, 4, 492, 5, 448, 569, 329, 1132, 125, 280, 1258, 331, 36, 13, 442, 420}
		civs := []string{"Britons", "Franks", "Teutons", "Japanese", "Saracens", "Mongols", "Aztecs", "Vikings"}
		for i, id := range ids {
			c := GD.CivByKey[civs[i%len(civs)]]
			cells = append(cells, RenderMesh(unitMesh(GD.Units[id], c, playerColors[i%8], 0.6, 1, 1), S, true, 0.3))
		}
		for _, key := range []string{"Britons", "Japanese", "Teutons", "Mongols", "Spanish", "Aztecs", "Vikings", "Persians", "Byzantines", "Koreans", "Malians", "Poles", "Romans"} {
			c := GD.CivByKey[key]
			cells = append(cells, RenderMesh(unitMesh(GD.Units[c.UU[0].ID], c, playerColors[1], 0.6, 2, 2), S, true, 0.3))
		}
	case "bld2":
		S = 1.0
		for _, key := range []string{"Franks", "Koreans", "Persians", "Mayans"} {
			c := GD.CivByKey[key]
			for _, k := range []BKind{BTownCenter, BHouse, BLumber, BMining, BMill, BBarracks, BMarket, BBlacksmith, BMonastery, BCastle, BDock, BTower, BArchery, BStable, BUniversity, BSiege} {
				cells = append(cells, RenderMesh(buildingMesh(k, c, playerColors[0], 3), S, true, 0.3))
			}
		}
	case "nature":
		S = 2
		for k := 0; k < 4; k++ {
			for v := 0; v < 3; v++ {
				cells = append(cells, RenderMesh(treeMesh(k, v), S, true, 0.3))
			}
		}
		for _, k := range []NatKind{NGold, NStone, NBerry, NSheep, NDeer, NBoar, NRelic} {
			cells = append(cells, RenderMesh(natMesh(k, 0), S, true, 0.3))
		}
	}
	cw, ch := 0, 0
	for _, c := range cells {
		if c.W > cw {
			cw = c.W
		}
		if c.H > ch {
			ch = c.H
		}
	}
	cols := 8
	if s.kind == "bld2" {
		cols = 6
	}
	if s.kind == "sea" {
		cols = 9
	}
	if s.kind == "ships" {
		cols = 7
	}
	if s.kind == "armor" {
		cols = 7
	}
	if s.kind == "turtle" {
		cols = 4
	}
	if s.kind == "civcastle" || s.kind == "civtower" || s.kind == "civunits" {
		cols = 14
	}
	if s.kind == "allciv" || s.kind == "allciv2" {
		cols = 12
	}
	if s.kind == "roster" || s.kind == "aroster" {
		cols = 6
	}
	if s.kind == "shipbig" {
		cols = 6
	}
	if s.kind == "eaunits" {
		cols = 10
	}
	if s.kind == "eabig" {
		cols = 6
	}
	if s.kind == "eaship2" {
		cols = 5
	}
	if s.kind == "eashipbig" {
		cols = 3
	}
	if s.kind == "civships" {
		cols = 11
	}
	if s.kind == "civfocus" {
		cols = 6
	}
	if s.kind == "eaships" {
		cols = 8
	}
	if s.kind == "unitbig" || s.kind == "walkgif" {
		cols = 8
	}
	if s.kind == "civbld" || s.kind == "civbld2" {
		cols = 14
	}
	if s.kind == "sfcompare" || s.kind == "sfunits" || s.kind == "sfbld" || s.kind == "sfhd" || s.kind == "sfnature" {
		cols = sfSheetCols
	}
	if dir := os.Getenv("SHEET_CELLS"); dir != "" {
		os.MkdirAll(dir, 0o755)
		var names []string
		for i, c := range cells {
			ci := image.NewRGBA(image.Rect(0, 0, c.W, c.H))
			c.Img.ReadPixels(ci.Pix)
			if f, err := os.Create(fmt.Sprintf("%s/cell_%03d.png", dir, i)); err == nil {
				png.Encode(f, ci)
				f.Close()
			}
			n := ""
			if i < len(sfSheetLabels) {
				n = sfSheetLabels[i]
			}
			names = append(names, n)
		}
		os.WriteFile(dir+"/names.txt", []byte(strings.Join(names, "\n")+"\n"), 0o644)
	}
	rows := (len(cells) + cols - 1) / cols
	out := ebiten.NewImage(cols*cw, rows*ch)
	out.Fill(color.RGBA{0x6a, 0x8a, 0x48, 0xff})
	for i, c := range cells {
		x, y := (i%cols)*cw, (i/cols)*ch
		vector.StrokeRect(out, float32(x), float32(y), float32(cw), float32(ch), 1, color.RGBA{0, 0, 0, 60}, false)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(x+(cw-c.W)/2), float64(y+(ch-c.H)/2))
		out.DrawImage(c.Img, op)
	}
	_ = labels
	b := out.Bounds()
	img := image.NewRGBA(b)
	out.ReadPixels(img.Pix)
	f, err := os.Create(s.path)
	if err == nil {
		png.Encode(f, img)
		f.Close()
	}
	fmt.Println("saved", s.path, len(cells), "cells", b.Dx(), "x", b.Dy())
	s.done = true
}
