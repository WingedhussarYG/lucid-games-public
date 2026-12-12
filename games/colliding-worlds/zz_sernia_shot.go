//go:build serniashot

package main

// Development tool, NOT part of the shipped game: it only compiles with the build tag
// "serniashot". It renders the in-game 세르니아 연방 (synod) unit and building meshes, and the
// same-role models of a few other factions, with the game's own renderer for the comparison
// sheets.
//
//	go build -tags serniashot -o <tmp>/cwshot .
//	SERNIA_SHOT_OUT=<dir> xvfb-run -a <tmp>/cwshot
//
// It writes <dir>/cells/*.png and <dir>/cells/index.json (labels, scale, mesh statistics).

import (
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
)

func init() {
	out := os.Getenv("SERNIA_SHOT_OUT")
	if out == "" {
		return
	}
	loadGameData()
	ebiten.SetWindowSize(64, 64)
	if err := ebiten.RunGame(&sshGame{out: out}); err != nil && err != ebiten.Termination {
		fmt.Println("shot:", err)
	}
	os.Exit(0)
}

type sshCell struct {
	File    string  `json:"file"`
	Group   string  `json:"group"`
	Fac     string  `json:"fac"`
	Key     string  `json:"key"`
	Name    string  `json:"name"`
	Role    int     `json:"role"`
	Kind    int     `json:"kind"`
	W       int     `json:"w"`
	H       int     `json:"h"`
	S       float64 `json:"s"`
	Height  float64 `json:"height"`
	Faces   int     `json:"faces"`
	Tris    int     `json:"tris"`
	Parts   int     `json:"parts"`
	Mats    int     `json:"mats"`
	Colours int     `json:"colours"`
}

type sshGame struct {
	out   string
	frame int
	done  bool
}

func (g *sshGame) Update() error {
	if g.done {
		return ebiten.Termination
	}
	return nil
}

func (g *sshGame) Layout(w, h int) (int, int) { return 64, 64 }

func sshStats(m *Mesh) (faces, tris, parts, mats, cols int) {
	ms, cs := map[Mat]bool{}, map[RGB]bool{}
	for _, p := range m.Parts {
		parts++
		for _, f := range p.F {
			faces++
			if len(f.P) >= 3 {
				tris += len(f.P) - 2
			}
			ms[f.M] = true
			cs[f.C] = true
		}
	}
	return faces, tris, parts, len(ms), len(cs)
}

func (g *sshGame) Draw(screen *ebiten.Image) {
	g.frame++
	if g.frame < 2 || g.done {
		return
	}
	dir := filepath.Join(g.out, "cells")
	os.MkdirAll(dir, 0o755)
	var cells []sshCell
	save := func(c sshCell, m *Mesh, S float64) {
		lo, hi := meshBounds(m)
		sp := RenderMesh(m, S, true, .3)
		img := image.NewRGBA(image.Rect(0, 0, sp.W, sp.H))
		sp.Img.ReadPixels(img.Pix)
		if f, err := os.Create(filepath.Join(dir, c.File)); err == nil {
			png.Encode(f, img)
			f.Close()
		}
		c.W, c.H, c.S, c.Height = sp.W, sp.H, S, hi.Z-lo.Z
		c.Faces, c.Tris, c.Parts, c.Mats, c.Colours = sshStats(m)
		cells = append(cells, c)
		fmt.Println("cell", c.File, sp.W, sp.H, c.Tris)
	}
	pc := playerColors[1]
	view := .55
	proj := func(m *Mesh) (float64, float64) {
		minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for _, pt := range m.Parts {
			for _, f := range pt.F {
				for _, p := range f.P {
					x, y := projIso(p)
					minX, minY, maxX, maxY = math.Min(minX, x), math.Min(minY, y), math.Max(maxX, x), math.Max(maxY, y)
				}
			}
		}
		return maxX - minX, maxY - minY
	}
	// one scale for every unit (the reference rifleman 200 px tall) and one for every building
	// (the synod town centre 700 px wide), so sizes compare
	unitS, bldS := 1.0, 1.0
	for _, f := range sfDefs {
		for _, su := range f.Units {
			if f.Key == "cw_allies" && su.Role == RTrooper && su.U != nil && unitS == 1 {
				_, h := proj(sfUnitMesh(su.U, f.civ, pc, view, 0, 0))
				unitS = 200 / h
			}
		}
		if f.Key == "synod" {
			w, _ := proj(sfBuildingMesh(BTownCenter, f.civ, pc, 3, 0))
			bldS = 700 / w
		}
	}
	facs := []string{"synod", "cw_allies", "irkein", "hetebozan", "empire"}
	for _, key := range facs {
		for _, f := range sfDefs {
			if f.Key != key {
				continue
			}
			seen := map[Role]int{}
			for _, su := range f.Units {
				if su.U == nil {
					continue
				}
				if key != "synod" { // other factions: up to two units per role for comparison
					if seen[su.Role] >= 2 {
						continue
					}
					seen[su.Role]++
				}
				m := sfUnitMesh(su.U, f.civ, pc, view, 0, 0)
				save(sshCell{File: "u_" + su.Key + ".png", Group: "unit", Fac: key, Key: su.Key, Name: su.Name, Role: int(su.Role), Kind: -1}, m, unitS)
				if key == "synod" { // a walking and an attacking frame for the animation check
					m = sfUnitMesh(su.U, f.civ, pc, view, 1, walkFrames/4)
					save(sshCell{File: "w_" + su.Key + ".png", Group: "walk", Fac: key, Key: su.Key, Name: su.Name, Role: int(su.Role), Kind: -1}, m, unitS)
				}
			}
			for k := BKind(0); k < NumBKinds; k++ {
				if f.NoBld[k] || isWallK(k) || isGateK(k) {
					continue
				}
				if !f.civ.HasBuilding(sfBldData(k)) && key == "synod" {
					continue
				}
				m := sfBuildingMesh(k, f.civ, pc, 3, 0)
				save(sshCell{File: fmt.Sprintf("b_%s_%02d.png", key, k), Group: "bld", Fac: key, Key: fmt.Sprintf("%s/%d", key, k), Name: sfBldName(f, k), Kind: int(k), Role: -1}, m, bldS)
			}
			if key == "synod" {
				for mask, name := range map[int]string{5: "wall_ns", 10: "wall_ew"} {
					m := sfWallMesh(f, pc, mask, false)
					save(sshCell{File: "b_synod_" + name + ".png", Group: "bld", Fac: key, Key: "synod/" + name, Name: name, Kind: 20, Role: -1}, m, bldS)
				}
			}
		}
	}
	b, _ := json.MarshalIndent(cells, "", " ")
	os.WriteFile(filepath.Join(dir, "index.json"), b, 0o644)
	fmt.Println("cells:", len(cells), "->", dir)
	g.done = true
}
