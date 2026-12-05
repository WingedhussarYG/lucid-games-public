package main

import (
	"flag"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	sheet := flag.String("sheet", "", "개발용: 모형 견본 PNG 저장 경로")
	sheetKind := flag.String("sheetkind", "wonders", "견본 종류")
	flag.StringVar(&shotPath, "shot", "", "개발용: 화면을 PNG로 저장하고 끝낸다")
	flag.StringVar(&shotScene, "shotscene", "game", "개발용: menu|setup|campaign|game")
	flag.Float64Var(&shotWarm, "shotwarm", 300, "개발용: 저장 전 진행할 게임 시간(초)")
	flag.StringVar(&shotCiv, "shotciv", "england", "개발용: 문명")
	flag.StringVar(&shotMap, "shotmap", "", "개발용: 지도")
	flag.IntVar(&shotAgeTo, "shotage", 3, "개발용: ageup 장면에서 올릴 시대")
	flag.StringVar(&shotLang, "lang", "", "화면 언어(ko en es ja zh fr de)")
	icons := flag.String("icons", "", "개발용: 아이콘 PNG들을 이 폴더에 저장하고 끝낸다")
	modTemplatePath := flag.String("mod-template", "", "빌드용: 사용자 모드가 쓰는 기본 id 목록(JSON)을 저장하고 끝낸다")
	flag.Parse()
	if *icons != "" {
		if err := writeIcons(*icons); err != nil {
			log.Fatal(err)
		}
		return
	}
	loadGameData()
	if *modTemplatePath != "" {
		if err := writeModTemplate(*modTemplatePath); err != nil {
			log.Fatal(err)
		}
		return
	}
	// 데스크톱 런처가 넘긴 사용자 모드(웹판에는 없다). docs/MODDING.md, mods.go
	applyMods(readModManifest())
	if *sheet != "" {
		ebiten.SetWindowSize(64, 64)
		if err := ebiten.RunGame(&sheetGame{path: *sheet, kind: *sheetKind}); err != nil {
			log.Fatal(err)
		}
		return
	}
	runApp()
}
