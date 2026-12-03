package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"runtime/pprof"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// 개발용: 모형을 한 장에 모아 PNG로 저장한다. (-sheet 파일명 -sheetkind wonders|buildings|units)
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
	t0 := time.Now()
	switch s.kind {
	case "revision58models", "revision58barns", "revision58barnages":
		cells, labels = revision58Sheet(s.kind)
	case "revision57units", "revision57fortresses", "revision57wonder":
		cells, labels = revision57Sheet(s.kind)
	case "siamages", "siamworkshops":
		c := GD.CivByKey["siam_realm"]
		kinds := []BKind{BTownCenter, BHouse, BMonastery, BCastle}
		if s.kind == "siamworkshops" {
			kinds = []BKind{BBarracks, BArchery, BStable, BBlacksmith, BMarket, BUniversity, BSiege, BLumber, BMining, BMill, BDock, BTower}
		}
		for _, k := range kinds {
			for age := 0; age < 4; age++ {
				cells = append(cells, RenderMesh(buildingMesh(k, c, playerColors[0], age), 1.5, true, .3))
			}
		}
	case "siamtiers":
		c := GD.CivByKey["siam_realm"]
		for _, row := range [][]int{{74, 75, 77, 473, 567}, {93, 358, 359}, {4, 24, 492}, {448, 546, 441}, {38, 283}, {krabiID, krabiEliteID}, {1132, 1134}, {elephantGunID, elephantGunEliteID}, {873, 875}} {
			for i := 0; i < 5; i++ {
				m := NewMesh()
				sc := 4.8
				if i < len(row) {
					u := GD.Units[row[i]]
					m = unitMesh(u, c, playerColors[0], .6, 0, 0)
					if baseLook(u, styleOf(c)).Mount == MElephant {
						sc = 2.4
					}
				}
				cells = append(cells, RenderMesh(m, sc, true, .3))
			}
		}
	case "units52":
		for _, it := range []struct {
			civ string
			id  int
		}{{"francia", 95100}, {"caliphate", 95101}, {"daiviet", 95109}, {"haedong", 95113}, {"zhongyuan", 95116}, {"siam_realm", 95118}, {"siam_realm", 95200}, {"siam_realm", 95202}, {"siam_realm", 95204}, {"francia", 1105}, {"haedong", 9101}, {"armenia", 1800}} {
			c, u := GD.CivByKey[it.civ], GD.Units[it.id]
			sc := 3.3
			if u.Cat == "elephant" || u.Cat == "siege" {
				sc = 1.6
			}
			cells = append(cells, RenderMesh(unitMesh(u, c, playerColors[0], .6, 0, 0), sc, true, .3))
			labels = append(labels, u.Name)
		}
	case "siam52":
		c := GD.CivByKey["siam_realm"]
		for _, k := range []BKind{BTownCenter, BHouse, BMill, BBarracks, BArchery, BStable, BMarket, BMonastery, BUniversity, BCastle, BTower, BWonder} {
			cells = append(cells, RenderMesh(buildingMesh(k, c, playerColors[0], 2), S, true, .3))
			labels = append(labels, fmt.Sprint(k))
		}
	case "wonders":
		S = 1.1
		if v, err := strconv.ParseFloat(os.Getenv("SHEET_SCALE"), 64); err == nil {
			S = v
		}
		for i, c := range GD.Civs {
			if v := os.Getenv("SHEET_CIVS"); v != "" && !strings.Contains(","+v+",", ","+c.Key+",") {
				continue
			}
			cells = append(cells, RenderMesh(buildingMesh(BWonder, c, playerColors[i%8], 3), S, true, 0.3))
			labels = append(labels, c.Key)
		}
	case "buildings":
		S = 1.0
		if pf := os.Getenv("REALMS_CPUPROF"); pf != "" {
			if f, err := os.Create(pf); err == nil {
				pprof.StartCPUProfile(f)
				defer pprof.StopCPUProfile()
			}
		}
		for _, key := range []string{"england", "reich", "norse", "slavia", "eastrome", "roma", "armenia", "caliphate", "manden", "ulus", "nihon", "angkor_realm", "hindsultan", "mexica", "tawantin"} {
			c := GD.CivByKey[key]
			for _, k := range []BKind{BTownCenter, BHouse, BMill, BBarracks, BMarket, BMonastery, BCastle, BTower} {
				cells = append(cells, RenderMesh(buildingMesh(k, c, playerColors[0], 2), S, true, 0.3))
				labels = append(labels, key)
			}
		}
	case "vil60":
		// 전 문명 주민(남·여) 비교: 이름표는 CELL 줄 순서
		keys := civKeysSorted()
		for _, key := range keys {
			c := GD.CivByKey[key]
			if c == nil {
				continue
			}
			pc := playerCiv(c, false, c.Ancient == AncientOnly)
			fmt.Println("CELL", key)
			for _, id := range []int{83, 293} {
				u := GD.Units[id]
				if u == nil {
					u = GD.Units[83]
				}
				cells = append(cells, RenderMesh(unitMesh(u, pc, playerColors[0], 0.6, 0, 0), 3.4, true, 0.3))
			}
		}
	case "samguk60":
		// 6.0.0 삼국·촉 병사 견본: 문명마다 한 줄(주민·궁수·단양정병·창병·기병·고유 유닛·정예·전투선·특수 배)
		for _, key := range []string{"goguryeo", "baekje", "silla", "shuhan"} {
			c := playerCiv(GD.CivByKey[key], false, true)
			ids := []int{83, aCompBowman, aLegion, aPhalanx, aCataphract}
			for _, uu := range c.UU {
				if !strings.Contains(uu.Kind, "영웅") {
					ids = append(ids, uu.ID)
					if uu.Elite != 0 {
						ids = append(ids, uu.Elite)
					}
				}
			}
			ids = append(ids, aTrireme)
			for len(ids) < 11 {
				ids = append(ids, 0)
			}
			for _, id := range ids[:11] {
				u := GD.Units[id]
				if u == nil {
					cells = append(cells, &Sprite{Img: ebiten.NewImage(8, 8), W: 8, H: 8})
					continue
				}
				sc := 3.4
				if u.Cat == "ship" {
					sc = 2.2
				} else if u.Cat == "cavalry" {
					sc = 2.8
				}
				cells = append(cells, RenderMesh(unitMesh(u, c, playerColors[0], 0.6, 0, 0), sc, true, 0.3))
			}
		}
	case "roster", "aroster":
		// 문명별 유닛 견본: 한 줄에 한 문명(주민·보병·궁수·기병·고유 유닛·전투선). SHEET_PAGE로 14문명씩.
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
			for _, key := range []string{"villager", "swordfoot", "archer", "knight", "uu", "waroar"} {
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
		// 걷기 4장 대 8장 비교(줄마다: 4장을 두 번씩 반복한 줄, 8장 줄)
		for _, it := range []struct {
			civ, key string
			sc       float64
		}{{"england", "swordfoot", 4}, {"caliphate", "archer", 4}, {"francia", "knight", 3}, {"ulus", "lighthorse", 3}} {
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
	case "eaship2":
		for _, key := range []string{"haedong", "zhongyuan", "nihon"} {
			c := GD.CivByKey[key]
			for _, k := range []string{"galley", "waroar", "sailoar", "cannonsail", "uu2"} {
				u := GD.Units[unitID(c, k)]
				if u == nil || u.Cat != "ship" {
					cells = append(cells, &Sprite{Img: ebiten.NewImage(8, 8), W: 8, H: 8})
					continue
				}
				cells = append(cells, RenderMesh(unitMesh(u, c, playerColors[1], -0.35, 0, 0), 1.8, true, 0.3))
			}
		}
	case "civfocus":
		// 사료 반영 검수: 바뀐 문명 병사 확대
		for _, it := range []struct{ civ, key string }{
			{"england", "swordfoot"}, {"francia", "swordfoot"}, {"burgundy", "swordfoot"}, {"reich", "swordfoot"}, {"poland", "swordfoot"}, {"castile", "swordfoot"},
			{"osman", "swordfoot"}, {"maghreb", "swordfoot"}, {"abyssinia", "spear"}, {"manden", "spear"}, {"kipchaks", "swordfoot"}, {"timurid", "swordfoot"},
			{"tawantin", "spear"}, {"arauco", "spear"}, {"zipa", "spear"}, {"tupinamba", "spear"}, {"tamil", "spear"}, {"angkor_realm", "spear"},
			{"norse", "swordfoot"}, {"denmark", "swordfoot"}, {"gaels", "swordfoot"}, {"bulgaria", "swordfoot"}, {"georgia", "swordfoot"}, {"rajput", "archer"},
			{"thracia", "spear"}, {"hellas", "spear"}, {"lakedaimon", "spear"}, {"babylon", "spear"}, {"haedong", "villager"}, {"irrawaddy", "swordfoot"},
		} {
			c := GD.CivByKey[it.civ]
			if c.Ancient == AncientOnly || it.civ == "lakedaimon" {
				c = playerCiv(c, false, true)
			}
			u := GD.Units[unitID(c, it.key)]
			if u == nil {
				cells = append(cells, &Sprite{Img: ebiten.NewImage(8, 8), W: 8, H: 8})
				continue
			}
			cells = append(cells, RenderMesh(unitMesh(u, c, playerColors[1], 0.6, 0, 0), 4.2, true, 0.3))
		}
	case "body", "bodysmall":
		// 사람 몸 전후 비교: 한 줄에 한 문명(주민·검병·창병·궁병·화포병·성직자·기사·기마 궁병)
		sc := 4.2
		if s.kind == "bodysmall" {
			sc = 1.25
		}
		for _, key := range []string{"england", "francia", "nihon", "caliphate", "ulus", "mexica", "manden", "roma"} {
			c := GD.CivByKey[key]
			if c.Ancient == AncientOnly {
				c = playerCiv(c, false, true)
			}
			for _, id := range []int{83, 77, 93, 4, 5, 125, 38, 39} {
				cells = append(cells, RenderMesh(unitMesh(GD.Units[id], c, playerColors[1], 0.6, 0, 0), sc, true, 0.3))
			}
		}
	case "ancbody":
		// 고대 문명 사람 몸 확인: 한 줄에 한 문명
		for _, key := range []string{"kemet", "hellas", "hatti", "yamato_court", "achaemenid", "roma", "babylon", "thracia"} {
			c := GD.CivByKey[key]
			if c == nil {
				continue
			}
			c = playerCiv(c, false, true)
			for _, k := range []string{"villager", "spear", "swordfoot", "archer", "uu", "monk"} {
				u := GD.Units[unitID(c, k)]
				if k == "monk" {
					u = GD.Units[125]
				}
				if u == nil {
					cells = append(cells, &Sprite{Img: ebiten.NewImage(8, 8), W: 8, H: 8})
					continue
				}
				cells = append(cells, RenderMesh(unitMesh(u, c, playerColors[2], 0.6, 0, 0), 4.2, true, 0.3))
			}
		}
	case "bldone", "bldset":
		// 건물 확인: SHEET_CIV 문명, bldone은 SHEET_B 하나를 시대 1~3으로, bldset은 주요 건물 8종(시대 3)
		c := GD.CivByKey[os.Getenv("SHEET_CIV")]
		if c == nil {
			c = GD.CivByKey["francia"]
		}
		sc := 2.0
		if v, err := strconv.ParseFloat(os.Getenv("SHEET_SCALE"), 64); err == nil {
			sc = v
		}
		if s.kind == "bldone" && os.Getenv("SHEET_B") == "wonder" {
			cells = append(cells, RenderMesh(buildingMesh(BWonder, c, playerColors[0], 3), sc, true, 0.3))
		} else if s.kind == "bldone" {
			b, _ := strconv.Atoi(os.Getenv("SHEET_B"))
			for age := 1; age <= 3; age++ {
				cells = append(cells, RenderMesh(buildingMesh(BKind(b), c, playerColors[0], age), sc, true, 0.3))
			}
		} else {
			for _, k := range []BKind{BTownCenter, BHouse, BBarracks, BMarket, BMonastery, BCastle, BTower, BBlacksmith} {
				cells = append(cells, RenderMesh(buildingMesh(k, c, playerColors[0], 3), sc, true, 0.3))
			}
		}
	case "archsample", "roofs":
		// 건축 견본(archsample.go): 게임 건물에는 아직 쓰지 않는다
		cells = archSampleCells(s.kind)
	case "region":
		// 권역 비교: SHEET_CIVS(쉼표로 구분) 문명마다 한 줄, 주요 건물 8종(시대 3)
		sc := 1.3
		if v, err := strconv.ParseFloat(os.Getenv("SHEET_SCALE"), 64); err == nil {
			sc = v
		}
		for _, key := range strings.Split(os.Getenv("SHEET_CIVS"), ",") {
			c := GD.CivByKey[key]
			if c == nil {
				continue
			}
			if c.Ancient == AncientOnly {
				c = playerCiv(c, false, true)
			}
			for _, k := range []BKind{BTownCenter, BHouse, BBarracks, BMarket, BMonastery, BCastle, BTower, BBlacksmith} {
				cells = append(cells, RenderMesh(buildingMesh(k, c, playerColors[0], 3), sc, true, 0.3))
			}
		}
	case "kitrow":
		// 견본 꾸러미 건물(sample_kit.go): 문명마다 한 줄(연맹기). SHEET_AGE로 시대
		sc := 1.0
		if v, err := strconv.ParseFloat(os.Getenv("SHEET_SCALE"), 64); err == nil {
			sc = v
		}
		age := 2
		if v, err := strconv.Atoi(os.Getenv("SHEET_AGE")); err == nil {
			age = v
		}
		for _, key := range strings.Split(os.Getenv("SHEET_CIVS"), ",") {
			c := GD.CivByKey[key]
			if c == nil {
				continue
			}
			if c.Ancient == AncientOnly {
				c = playerCiv(c, false, true)
			}
			for _, k := range []BKind{BBarracks, BArchery, BStable, BBlacksmith, BMarket, BUniversity, BSiege, BLumber, BMining, BMill, BDock} {
				cells = append(cells, RenderMesh(buildingMesh(k, c, playerColors[0], age), sc, true, 0.3))
			}
		}
	case "age60":
		// 6.0.0 시대 변화 검사: 문명마다 한 줄(중심 회당·병영·대장간 암흑~제국)
		for _, key := range strings.Split(os.Getenv("SHEET_CIVS"), ",") {
			c := GD.CivByKey[key]
			if c == nil {
				continue
			}
			if c.Ancient == AncientOnly {
				c = playerCiv(c, false, true)
			}
			for _, k := range []BKind{BTownCenter, BBarracks, BBlacksmith} {
				for age := 0; age < 4; age++ {
					cells = append(cells, RenderMesh(buildingMesh(k, c, playerColors[0], age), .9, true, 0.3))
				}
			}
		}
	case "agerow":
		// 시대 변화와 나머지 건물: 문명마다 한 줄(중심 회당 암흑~제국, 집 암흑·제국, 궁술장·기마 훈련장·대학·공성·방앗간·벌목)
		sc := 1.1
		if v, err := strconv.ParseFloat(os.Getenv("SHEET_SCALE"), 64); err == nil {
			sc = v
		}
		for _, key := range strings.Split(os.Getenv("SHEET_CIVS"), ",") {
			c := GD.CivByKey[key]
			if c == nil {
				continue
			}
			if c.Ancient == AncientOnly {
				c = playerCiv(c, false, true)
			}
			for _, it := range []struct {
				k   BKind
				age int
			}{{BTownCenter, 0}, {BTownCenter, 1}, {BTownCenter, 2}, {BTownCenter, 3}, {BHouse, 0}, {BHouse, 3}, {BArchery, 1}, {BStable, 1}, {BUniversity, 2}, {BSiege, 2}, {BMill, 0}, {BLumber, 0}} {
				cells = append(cells, RenderMesh(buildingMesh(it.k, c, playerColors[0], it.age), sc, true, 0.3))
			}
		}
	case "tcfam":
		// 계열별 중심 회당: 계열 대표 문명 하나씩, 시대 1·3
		keys := []string{"england", "reich", "comuni", "eastrome", "norse", "slavia", "osman", "eranshahr", "caliphate", "maghreb", "hindsultan", "tamil", "rajput", "zhongyuan", "nihon", "haedong", "manden", "abyssinia", "armenia", "georgia"}
		if os.Getenv("SHEET_ANC") != "" {
			keys = []string{"hellas", "roma", "kemet", "babylon", "ashur", "hatti", "achaemenid", "palmyra", "phoenicia", "knossos", "yamato_court", "aulac", "yinshang", "paurava", "thracia", "sumer"}
		}
		for _, key := range keys {
			c := GD.CivByKey[key]
			if c.Ancient == AncientOnly {
				c = playerCiv(c, false, true)
			}
			for _, age := range []int{1, 3} {
				cells = append(cells, RenderMesh(buildingMesh(BTownCenter, c, playerColors[0], age), 0.9, true, 0.3))
			}
		}
	case "mounts":
		// 탈것 비교: 척후 기병·기사·기마 궁병·낙타병·전상병·상궁병·왕실 전투상
		for _, it := range []struct {
			civ string
			id  int
		}{{"england", 448}, {"francia", 38}, {"ulus", 39}, {"caliphate", 329}, {"angkor_realm", 1132}, {"hindsultan", 873}, {"eranshahr", 239}, {"haedong", 569}} {
			c := GD.CivByKey[it.civ]
			if c == nil || GD.Units[it.id] == nil {
				continue
			}
			for _, d := range []float64{0.6, 2.2} {
				cells = append(cells, RenderMesh(unitMesh(GD.Units[it.id], c, playerColors[1], d, 0, 0), 3, true, 0.3))
			}
		}
	case "bodypose":
		// 걷기 4장·공격 4장
		for _, it := range []struct {
			civ string
			id  int
		}{{"england", 83}, {"england", 77}, {"nihon", 4}, {"francia", 38}} {
			c := GD.CivByKey[it.civ]
			for f := 0; f < 8; f += 2 {
				cells = append(cells, RenderMesh(unitMesh(GD.Units[it.id], c, playerColors[1], 0.6, 1, f), 3.4, true, 0.3))
			}
			for f := 0; f < 4; f++ {
				cells = append(cells, RenderMesh(unitMesh(GD.Units[it.id], c, playerColors[1], 0.6, 2, f), 3.4, true, 0.3))
			}
		}
	case "bakebench":
		// 굽는 시간 재기: 게임 배율(1.25)로 유닛 64장
		nf, np := 0, 0
		if pf := os.Getenv("REALMS_CPUPROF"); pf != "" {
			if f, err := os.Create(pf); err == nil {
				pprof.StartCPUProfile(f)
				defer pprof.StopCPUProfile()
			}
		}
		tb := time.Now()
		for _, key := range []string{"england", "nihon", "caliphate", "mexica"} {
			c := GD.CivByKey[key]
			for _, id := range []int{83, 77, 4, 38} {
				for f := 0; f < 4; f++ {
					m := unitMesh(GD.Units[id], c, playerColors[1], 0.6+float64(f), 1, f*2)
					for _, pt := range m.Parts {
						nf += len(pt.F)
					}
					np++
					RenderMesh(m, 1.25, true, 0.3)
				}
			}
		}
		fmt.Printf("bakebench %d sprites, %.2f ms/sprite, %d faces/sprite, raster %.2f ms/sprite\n", np, float64(time.Since(tb).Microseconds())/1000/float64(np), nf/np, float64(swSpent.Microseconds())/1000/float64(np))
		cells = append(cells, &Sprite{Img: ebiten.NewImage(8, 8), W: 8, H: 8})
	case "civships":
		// 문명마다 전투 노배 하나(돛 색·무늬·선체 띠 검수)
		for _, c := range GD.Civs {
			u := GD.Units[unitID(c, "waroar")]
			if u == nil || u.Cat != "ship" {
				u = GD.Units[unitID(c, "galley")]
			}
			if u == nil || u.Cat != "ship" {
				cells = append(cells, &Sprite{Img: ebiten.NewImage(8, 8), W: 8, H: 8})
				continue
			}
			cells = append(cells, RenderMesh(unitMesh(u, c, playerColors[0], -0.35, 0, 0), 0.95, true, 0.3))
		}
	case "chariots":
		// 고대 전차 검수: 문명별 전차·병거 사수·낫날 병거(문명마다 한 줄)
		S = 2.4
		for _, key := range []string{"kemet", "hatti", "ashur", "babylon", "sumer", "achaemenid", "AncPersians", "paurava", "yinshang", "gojoseon", "gaels"} {
			c := playerCiv(GD.CivByKey[key], false, true)
			for i, id := range []int{aChariot, aChariotArcher, aScythe, aChariot} {
				dir := -0.45
				if i == 3 {
					dir = 0.7
				}
				cells = append(cells, RenderMesh(unitMesh(GD.Units[id], c, playerColors[1], dir, 0, 0), S, true, 0.3))
			}
		}
	case "ancfleet":
		// 고대 문명 배 검수: 문명마다 전투선·수송선·고깃배
		var civs []*CivData
		for _, c := range GD.Civs {
			if c.Ancient != AncientNone {
				civs = append(civs, playerCiv(c, false, true))
			}
		}
		sort.Slice(civs, func(i, j int) bool { return civs[i].Key < civs[j].Key })
		for ci, c := range civs {
			fmt.Println("ROW", ci, c.Key)
			for _, key := range []string{"waroar", "transport", "fishing"} {
				u := GD.Units[unitID(c, key)]
				if u == nil || u.Cat != "ship" {
					cells = append(cells, &Sprite{Img: ebiten.NewImage(8, 8), W: 8, H: 8})
					continue
				}
				cells = append(cells, RenderMesh(unitMesh(u, c, playerColors[ci%8], -0.35, 0, 0), 0.9, true, 0.3))
			}
		}
	case "rams":
		// 충차 크기 검수: 보병 옆에 충차 세 단계
		c := GD.CivByKey["francia"]
		for _, id := range []int{77, 1258, 422, 548} {
			cells = append(cells, RenderMesh(unitMesh(GD.Units[id], c, playerColors[0], 0.6, 0, 0), 1.6, true, 0.3))
		}
	case "eashipbig":
		// 동북아 큰 배 검수: 판옥선·철갑 귀선 / 정크 / 아타케부네
		for _, it := range []struct {
			civ, key string
			dir      float64
		}{{"haedong", "sailoar", -0.35}, {"haedong", "uu2", -0.35}, {"haedong", "uu2", 2.6}, {"zhongyuan", "sailoar", -0.35}, {"nihon", "sailoar", -0.35}, {"nihon", "waroar", 2.6}} {
			c := GD.CivByKey[it.civ]
			cells = append(cells, RenderMesh(unitMesh(GD.Units[unitID(c, it.key)], c, playerColors[1], it.dir, 0, 0), 3.4, true, 0.3))
		}
	case "eabig":
		civs := []string{"haedong", "zhongyuan", "caowei", "nihon", "jurchen_jin", "khitan_liao", "ulus"}
		for _, key := range civs {
			c := GD.CivByKey[key]
			for _, k := range []string{"villager", "swordfoot", "spear", "archer", "knight", "uu"} {
				u := GD.Units[unitID(c, k)]
				f := 6.0
				if u.Cat == "cavalry" || u.Cat == "horsearcher" {
					f = 4.2
				}
				cells = append(cells, RenderMesh(unitMesh(u, c, playerColors[1], 0.6, 0, 0), f, true, 0.3))
			}
		}
	case "eaunits", "eaships":
		// 동북아 문명 유닛·배 검수(줄마다 한 문명)
		civs := []string{"haedong", "zhongyuan", "caowei", "nihon", "jurchen_jin", "khitan_liao", "ulus"}
		keys := []string{"villager", "swordfoot", "spear", "archer", "javelin", "lighthorse", "knight", "mountedbow", "uu", "uu2"}
		sc := 3.0
		if s.kind == "eaships" {
			keys = []string{"fishing", "transport", "galley", "waroar", "sailoar", "flameship", "cannonsail", "uu2"}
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
		for _, it := range []struct{ civ, key string }{{"england", "sailoar"}, {"norse", "uu2"}, {"nihon", "waroar"}, {"portugal", "sailoar"}, {"zhongyuan", "waroar"}, {"caliphate", "waroar"}} {
			c := GD.CivByKey[it.civ]
			cells = append(cells, RenderMesh(unitMesh(GD.Units[unitID(c, it.key)], c, playerColors[0], -0.3, 0, 0), 2.2, true, 0.3))
		}
	case "monks":
		// 문명별 종교인(clergy.go): 중세 성직자·고대 사제. SHEET_CIVS로 고를 수 있다
		keys := []string{}
		for _, c := range GD.Civs {
			keys = append(keys, c.Key)
		}
		if v := os.Getenv("SHEET_CIVS"); v != "" {
			keys = strings.Split(v, ",")
		}
		sc := 3.2
		if v, err := strconv.ParseFloat(os.Getenv("SHEET_SCALE"), 64); err == nil {
			sc = v
		}
		for _, k := range keys {
			c := GD.CivByKey[k]
			if c == nil {
				continue
			}
			u := GD.Units[125]
			if c.Ancient == AncientOnly {
				u = GD.Units[aPriest]
			}
			cells = append(cells, RenderMesh(unitMesh(u, c, playerColors[0], 0.6, 0, 0), sc, true, 0.3))
			labels = append(labels, k)
		}
	case "cheatunits":
		// 치트 유닛(cheat_mesh.go): 서 있기·걷기·공격
		for _, id := range []int{lineTankID, breachTankID, scoutCarrierID, gunshipID, patrolCarrierID} {
			for _, a := range [][2]int{{0, 0}, {1, 2}, {2, 2}} {
				cells = append(cells, RenderMesh(unitMesh(GD.Units[id], GD.CivByKey["england"], playerColors[0], 0.6, a[0], a[1]), 5, true, 0.3))
			}
		}
	case "shipcmp":
		// 배 크기 견주기: 같은 배율로 전함들·상륙 지원정·궁병
		for _, in := range []string{"great_sail_oarship", "war_oarship", "armoured_tortoise_ship", "fire_siphon_ship", "A_colossus_stone_ship", "FLYDUT", "bowman"} {
			for id, u := range GD.Units {
				if u.Int == in && (id < 90000 || in == "FLYDUT") {
					cells = append(cells, RenderMesh(unitMesh(u, GD.CivByKey["england"], playerColors[0], 0.6, 0, 0), 1.6, true, 0.3))
					break
				}
			}
		}
	case "reserveunits":
		// 예비대 유닛: 서 있기·걷기·공격, 크게
		for _, id := range []int{rocketCarrierID, mortarCarrierID, laserTID, nukeTID, airDefenceID, strikePlaneID, hoverCarrierID} {
			for _, a := range [][2]int{{0, 0}, {1, 2}, {2, 2}} {
				cells = append(cells, RenderMesh(unitMesh(GD.Units[id], GD.CivByKey["england"], playerColors[0], 0.6, a[0], a[1]), reserveSheetScale(id), true, 0.3))
			}
		}
	case "unitbig":
		// 유닛 크게(시안 비교용)
		for _, it := range []struct {
			civ string
			id  int
		}{{"england", 83}, {"england", 77}, {"nihon", 77}, {"caliphate", 4}, {"francia", 38}, {"ulus", 546}, {"mexica", 751}, {"haedong", singiID}} {
			c := GD.CivByKey[it.civ]
			sc := 6.0
			if GD.Units[it.id].Cat == "cavalry" {
				sc = 4.5
			}
			cells = append(cells, RenderMesh(unitMesh(GD.Units[it.id], c, playerColors[0], 0.6, 0, 0), sc, true, 0.3))
		}
	case "look":
		// 그래픽 비교용: 대표 건물·유닛·자연물
		S = 1.3
		for _, it := range []struct {
			civ string
			k   BKind
		}{{"francia", BTownCenter}, {"comuni", BMarket}, {"england", BCastle}, {"maya_cities", BMonastery}, {"castile", BHouse}, {"nihon", BBarracks}} {
			c := GD.CivByKey[it.civ]
			cells = append(cells, RenderMesh(buildingMesh(it.k, c, playerColors[0], 3), S, true, 0.32))
			labels = append(labels, it.civ)
		}
		for i, id := range []int{83, 77, 4, 38, 329, 36} {
			c := GD.CivByKey[[]string{"francia", "reich", "england", "francia", "caliphate", "osman"}[i]]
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
		for _, key := range []string{"england", "nihon", "mexica", "caliphate"} {
			c := GD.CivByKey[key]
			cells = append(cells, RenderMesh(buildingMesh(BTownCenter, c, playerColors[0], 3), S, true, 0.3))
			labels = append(labels, "tc")
			cells = append(cells, RenderMesh(buildingMesh(BWonder, c, playerColors[0], 3), S, true, 0.3))
			labels = append(labels, "wonder")
		}
	case "sizes":
		S = 2.0
		c := GD.CivByKey["francia"]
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
		for _, key := range []string{"england", "nihon"} {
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
		wkeys := []string{"england", "caliphate", "nihon", "mexica"}
		if v := os.Getenv("SHEET_CIVS"); v != "" {
			wkeys = strings.Split(v, ",")
		}
		for _, key := range wkeys {
			c := GD.CivByKey[key]
			if c.Ancient == AncientOnly {
				c = playerCiv(c, false, true)
			}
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
			labels = append(labels, "siegegun")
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
		civs := []string{"england", "francia", "reich", "nihon", "caliphate", "ulus", "mexica", "norse"}
		for i, id := range ids {
			if GD.Units[id] == nil {
				continue
			}
			c := GD.CivByKey[civs[i%len(civs)]]
			cells = append(cells, RenderMesh(unitMesh(GD.Units[id], c, playerColors[i%8], 0.6, anim, 1), S, true, 0.3))
		}
		for _, key := range []string{"england", "nihon", "reich", "ulus", "castile", "mexica", "norse", "eranshahr", "eastrome", "haedong", "manden", "poland", "roma"} {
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
		kh, fr := GD.CivByKey["khitan_liao"], GD.CivByKey["francia"]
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
		}{{"portugal", BFeitoria}, {"eranshahr", BCaravanserai}, {"hindsultan", BCaravanserai}, {"bulgaria", BKrepost},
			{"sicily", BTower}, {"poland", BMill}, {"tawantin", BMill}, {"arauco", BMill}, {"armenia", BMonastery},
			{"georgia", BMonastery}, {"nusantara", BDock}} {
			c := GD.CivByKey[it.civ]
			if c == nil {
				continue
			}
			for _, age := range []int{2, 3} {
				cells = append(cells, RenderMesh(buildingMesh(it.k, c, playerColors[age-1], age), S, true, 0.3))
				labels = append(labels, it.civ)
			}
		}
		ko, ar := GD.CivByKey["haedong"], GD.CivByKey["armenia"]
		for _, id := range []int{singiID, singiEID} {
			cells = append(cells, RenderMesh(unitMesh(GD.Units[id], ko, playerColors[1], 0.5, 0, 1), 2.4, true, 0.3))
			labels = append(labels, "haedong")
		}
		cells = append(cells, RenderMesh(unitMesh(GD.Units[muleCartID], ar, playerColors[2], 0.5, 0, 1), 2.4, true, 0.3))
		labels = append(labels, "mule")
		for _, id := range []int{36, 1001, 1709, 4} {
			cells = append(cells, RenderMesh(unitMesh(GD.Units[id], GD.CivByKey["portugal"], playerColors[0], 0.5, 0, 1), 2.4, true, 0.3))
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
		for _, key := range []string{"kemet", "hellas", "hatti", "yamato_court", "achaemenid"} {
			c := GD.CivByKey[key]
			for _, d := range ancUnitDefs {
				if d.id >= aImmortal || (d.id >= aScoutShip && d.id <= aFireGalley2) {
					continue
				}
				cells = append(cells, RenderMesh(unitMesh(GD.Units[d.id], c, playerColors[1], 0.5, 0, 1), S, true, 0.3))
			}
		}
		for _, d := range ancUnitDefs {
			if d.id >= aImmortal && d.id%2 == aImmortal%2 {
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
		for i, key := range []string{"kemet", "hellas", "phoenicia", "knossos", "aulac", "yamato_court", "gojoseon"} {
			c := GD.CivByKey[key]
			for _, id := range []int{aScoutShip, aWarGalley, aTrireme, aCatTrireme, aJuggernaut, aFireGalley, 13, 545, 17} {
				cells = append(cells, RenderMesh(unitMesh(GD.Units[id], c, playerColors[i%8], 0.5, 1, 1), S, true, 0.3))
			}
		}
	case "ages":
		S = 0.9
		for _, key := range []string{"england", "reich", "nihon", "eranshahr", "eastrome", "mexica"} {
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
		for _, key := range []string{"england", "reich", "nihon", "eranshahr", "angkor_realm", "mexica", "slavia", "manden"} {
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
		c := GD.CivByKey["francia"]
		byInt := map[string]*UnitData{}
		for _, u := range GD.Units {
			byInt[u.Int] = u
		}
		for _, row := range [][]string{{"levy_footman", "mailed_footman", "sword_footman", "greatsword_footman", "guard_swordsman"}, {"spear_and_shield_footman", "long_spear_footman", "polearm_footman", "bowman", "crossbow_soldier", "heavy_crossbow_soldier"}, {"javelineer", "javelineer_v", "guard_javelineer", "mounted_bowman", "armoured_mounted_bowman"}, {"outrider", "light_horseman", "raider_horseman", "knight", "senior_knight", "guard_knight"}, {"ram_wagon", "plated_ram_wagon", "great_ram_wagon", "stone_engine", "heavy_stone_engine", "siege_stone_engine"}, {"light_oarship", "war_oarship", "great_sail_oarship", "bolt_engine", "heavy_bolt_engine", "clan_swordmaster", "clan_swordmaster_v"}} {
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
		for _, key := range []string{"norse", "nihon", "nusantara"} {
			c := GD.CivByKey[key]
			cells = append(cells, RenderMesh(buildingMeshV(BFishTrap, c, playerColors[0], 1, 0), S, true, 0.3))
			cells = append(cells, RenderMesh(buildingMeshV(BFishTrap, c, playerColors[1], 1, 1), S, true, 0.3))
		}
	case "docks":
		S = 1.3
		for _, key := range []string{"england", "norse", "nihon", "eranshahr", "manden", "mexica", "eastrome", "angkor_realm"} {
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
		}{{280, "england", 0}, {550, "england", 2}, {588, "gaels", 0}, {hwachaID, "haedong", 0}, {hwachaID, "zhongyuan", 2}, {heavyHwachaID, "nihon", 0}, {heavyHwachaID, "dongwu", 2}} {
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
		// 개발용: SHEET_CIV, SHEET_UNIT 하나를 네 방향으로 크게
		c := GD.CivByKey[os.Getenv("SHEET_CIV")]
		id, _ := strconv.Atoi(os.Getenv("SHEET_UNIT"))
		sc := 5.0
		if v, err := strconv.ParseFloat(os.Getenv("SHEET_SCALE"), 64); err == nil {
			sc = v
		}
		for _, d := range []float64{0.4, -0.6, 2.0, 3.6} {
			cells = append(cells, RenderMesh(unitMesh(GD.Units[id], c, playerColors[1], d, 0, 0), sc, false, 0.3))
		}
	case "armor":
		S = 2.3
		if v, err := strconv.ParseFloat(os.Getenv("SHEET_SCALE"), 64); err == nil {
			S = v
		}
		for i, key := range []string{"haedong", "zhongyuan", "nihon", "england", "castile", "osman", "eranshahr", "ulus", "eastrome", "hindsultan", "mexica", "tawantin", "manden", "angkor_realm", "slavia"} {
			c := GD.CivByKey[key]
			for _, id := range []int{74, 75, 77, 93, 4, 38, 569} {
				cells = append(cells, RenderMesh(unitMesh(GD.Units[id], c, playerColors[i%8], 0.4, 0, 0), S, true, 0.3))
			}
		}
	case "turtle":
		S = 1.6
		c := GD.CivByKey["haedong"]
		for _, dir := range []float64{0, 0.8, 2.4, 3.9} {
			for _, id := range []int{831, 832} {
				cells = append(cells, RenderMesh(unitMesh(GD.Units[id], c, playerColors[0], dir, 0, 0), S, true, 0.3))
			}
		}
		// 같은 용머리를 쓰는 중국 용선
		zc := GD.CivByKey["zhongyuan"]
		for _, dir := range []float64{-0.35, 0.8, 2.4, 3.9} {
			cells = append(cells, RenderMesh(unitMesh(GD.Units[1302], zc, playerColors[1], dir, 0, 0), S, true, 0.3))
		}
	case "ships":
		S = 0.9
		for _, key := range []string{"england", "norse", "slavia", "comuni", "osman", "portugal", "caliphate", "zhongyuan", "nihon", "haedong", "angkor_realm", "nusantara", "hindsultan", "mexica", "tawantin", "manden"} {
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
		}{{"norse", 250}, {"portugal", 1004}, {"tamil", 1750}, {"eastrome", 1795}, {"dongwu", 1302}, {"dongwu", 1948}, {"caowei", 1948}, {"reich", 2626}, {"castile", 2628}, {"comuni", 2633}} {
			if GD.Units[it.id] == nil {
				continue
			}
			cells = append(cells, RenderMesh(unitMesh(GD.Units[it.id], GD.CivByKey[it.civ], playerColors[0], 0.6, 0, 0), S, true, 0.3))
		}
	case "sea":
		S = 0.7
		for _, key := range []string{"irrawaddy", "angkor_realm", "nusantara", "daiviet"} {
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
		c := GD.CivByKey["nihon"]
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
		c := GD.CivByKey["nihon"]
		for _, sc := range []float64{0.25, 0.35, 0.5, 0.7, 1.0} {
			cells = append(cells, RenderMesh(buildingMesh(BTownCenter, c, playerColors[0], 2), sc, false, 0))
		}
	case "scalesflat":
		c := GD.CivByKey["nihon"]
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
		civs := []string{"england", "francia", "reich", "nihon", "caliphate", "ulus", "mexica", "norse"}
		for i, id := range ids {
			c := GD.CivByKey[civs[i%len(civs)]]
			cells = append(cells, RenderMesh(unitMesh(GD.Units[id], c, playerColors[i%8], 0.6, 1, 1), S, true, 0.3))
		}
		for _, key := range []string{"england", "nihon", "reich", "ulus", "castile", "mexica", "norse", "eranshahr", "eastrome", "haedong", "manden", "poland", "roma"} {
			c := GD.CivByKey[key]
			cells = append(cells, RenderMesh(unitMesh(GD.Units[c.UU[0].ID], c, playerColors[1], 0.6, 2, 2), S, true, 0.3))
		}
	case "bld2":
		S = 1.0
		for _, key := range []string{"francia", "haedong", "eranshahr", "maya_cities"} {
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
	if strings.HasPrefix(s.kind, "revision58") {
		cols = 4
		cw = max(cw+12, 240)
		ch += 30
	}
	if strings.HasPrefix(s.kind, "revision57") {
		cols = 4
		if s.kind == "revision57wonder" {
			cols = 2
		}
		cw = max(cw+12, 240)
		ch += 30
	}
	if s.kind == "siamages" || s.kind == "siamworkshops" {
		cols = 4
	}
	if s.kind == "siamtiers" {
		cols = 5
	}
	if s.kind == "units52" || s.kind == "siam52" {
		cols = 4
	}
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
	if s.kind == "turtle" || s.kind == "rams" {
		cols = 4
	}
	if s.kind == "chariots" {
		cols = 4
	}
	if s.kind == "ancfleet" {
		cols = 6
	}
	if s.kind == "civcastle" || s.kind == "civtower" || s.kind == "civunits" {
		cols = 14
	}
	if s.kind == "monks" {
		cols = 13
	}
	if s.kind == "agerow" {
		cols = 12
	}
	if s.kind == "kitrow" {
		cols = 11
	}
	if s.kind == "shipcmp" {
		cols = 7
	}
	if s.kind == "cheatunits" || s.kind == "reserveunits" {
		cols = 6
	}
	if s.kind == "allciv" || s.kind == "allciv2" {
		cols = 12
	}
	if s.kind == "age60" {
		cols = 12
	}
	if s.kind == "vil60" {
		cols = 16
	}
	if s.kind == "samguk60" {
		cols = 11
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
	if s.kind == "bodypose" {
		cols = 8
	}
	if s.kind == "ancbody" {
		cols = 6
	}
	if s.kind == "tcfam" {
		cols = 8
	}
	if s.kind == "mounts" || s.kind == "bldset" {
		cols = 4
	}
	if s.kind == "region" || s.kind == "archsample" {
		cols = 8
	}
	if s.kind == "roofs" {
		cols = 6
	}
	if s.kind == "bldone" {
		cols = 3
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
	rows := (len(cells) + cols - 1) / cols
	out := ebiten.NewImage(cols*cw, rows*ch)
	out.Fill(color.RGBA{0x6a, 0x8a, 0x48, 0xff})
	for i, c := range cells {
		x, y := (i%cols)*cw, (i/cols)*ch
		vector.StrokeRect(out, float32(x), float32(y), float32(cw), float32(ch), 1, color.RGBA{0, 0, 0, 60}, false)
		op := &ebiten.DrawImageOptions{}
		imageH := ch
		if strings.HasPrefix(s.kind, "revision57") || strings.HasPrefix(s.kind, "revision58") {
			imageH -= 30
		}
		op.GeoM.Translate(float64(x+(cw-c.W)/2), float64(y+(imageH-c.H)/2))
		out.DrawImage(c.Img, op)
		if (strings.HasPrefix(s.kind, "revision57") || strings.HasPrefix(s.kind, "revision58")) && i < len(labels) {
			(&UI{Sc: 1}).text(out, labels[i], float64(x+cw/2), float64(y+ch-23), 13, colText, alignCenter)
		}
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
	fmt.Println("saved", s.path, len(cells), "cells", b.Dx(), "x", b.Dy(), "bake", time.Since(t0).Round(time.Millisecond))
	s.done = true
}

// reserveSheetScale: 1편 치트 유닛 시트 배율(크게 키운 차·로봇·배는 칸에 맞게 줄여 그린다)
func reserveSheetScale(id int) float64 {
	switch id {
	case rocketCarrierID, mortarCarrierID:
		return 3.4
	case airDefenceID:
		return 4.2
	case hoverCarrierID:
		return 1.6
	}
	return 7
}
