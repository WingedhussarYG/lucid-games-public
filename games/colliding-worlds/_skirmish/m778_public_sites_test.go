package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"testing"
)

// 2.5.2-public.25 (602e0e6)의 공개판 전용 지형과 배치.
// 적갈빛 연안만 .31의 본토와 해안선을 적용한다. .29의 시작 지점은 별도로 대조한다.
func TestSkirmishPublicCartography(t *testing.T) {
	tacLoad()
	prev := curPlanet
	defer func() { curPlanet = prev }()
	expected := map[string]string{
		"p_fogarof": "989100c796c3b710668e301117c7bb8f91a4adcf59c9950bcb1beca31e1aaebd",
		"p_supidar": "2a9b10d7e1d5e5f4144e3d3d7a0fe082eec72e8668e4622224600f69185ed233",
		"p_tegokeb": "c849eaa3df1fd389df2acde0da8423607fa58e4c2d5cc4483db21c570195d05d",
		"p_gabosil": "3b4bffe5a5538d3723842a9c511e45682ba71dd8cb60eb8e8f70e541f2959df0",
		"p_buturov": "2b38d6500918f83d52547b7c2c508c13bc16902fae8f2ae0d513c50e17e354d4",
		"p_fepesep": "16a1e333465b9391394a8f737eab2bba5798fe65f4db2c19e179da2c032bb888",
		"p_podugap": "00f8501054f16061163ea2b5244c9d386e15ada7edf64b5e7cb25153dbf3269a",
		"p_vorlisk": "d9f6c6eed0e8861d15c0204bb28482f50622c1c548ecbdd792bc556f92f01c7f",
	}
	for _, world := range skirmishWorlds {
		if world.key == "p_kolari" {
			continue
		}
		s := Settings{Mode: "random", FactionFamily: v22Science, MapType: world.key, MapSize: 144, Difficulty: 1, Seed: 2027}
		for i := 0; i < 4; i++ {
			s.Players = append(s.Players, PlayerSetup{CivKey: v22FamilyCivs(v22Science)[0].Key, Color: i})
		}
		g := NewGame(s)
		m := g.Map
		var homes []Pt
		for _, p := range g.P {
			if tc := g.townCenter(p.ID); tc != nil {
				homes = append(homes, Pt{int(tc.CX()), int(tc.CY())})
			}
		}
		h := sha256.New()
		for _, v := range []any{curPlanet, m.T, m.Relief, m.Occ, g.megas, homes} {
			raw, e := json.Marshal(v)
			if e != nil {
				t.Fatal(e)
			}
			part := sha256.Sum256(raw)
			h.Write(part[:])
		}
		if got := fmt.Sprintf("%x", h.Sum(nil)); got != expected[world.key] {
			t.Errorf("public terrain or layout changed: %s %s", world.key, got)
		}
		if world.key == "p_fogarof" {
			water := 0
			for _, tile := range m.T {
				if tile == TWater {
					water++
				}
			}
			if water != 1014 || curPlanet.Lava || g.megas[0].K != mkDeremevCrag251 || g.megas[1].K != mkDeremevPorubul251 || g.megas[1].V != 0 {
				t.Error("lake, island fort or summit changed")
			}
			for i, o := range g.megas[:2] {
				want := []int{6000, 2128}[i]
				if n := meshFaces(megaMesh(curPlanet, o)); n < want {
					t.Errorf("landmark %d only has %d faces", i, n)
				}
			}
		}
	}
}
