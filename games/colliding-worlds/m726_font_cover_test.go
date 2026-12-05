package main

import (
	"bytes"
	"encoding/json"
	"path"
	"strings"
	"testing"

	gofont "github.com/go-text/typesetting/font"
)

// 번역 목록(assets/lang/*.json)에 쓰인 글자가 게임 글꼴(한국어·간체·일본어 사슬) 가운데 하나에는 들어 있는지 본다.
// 글꼴은 쓰인 글자만 남긴 부분 글꼴이라, 새 번역을 넣고 글꼴을 다시 만들지 않으면 빈 네모(□)로 보인다.
func TestFontCoversTranslations(t *testing.T) {
	for _, w := range []string{"regular", "bold"} {
		var faces []*gofont.Face
		for _, name := range []string{"font-" + w, "font-zh-" + w, "font-ja-" + w} {
			b, err := fontFS.ReadFile("assets/" + name + ".ttf")
			if err != nil {
				t.Fatal(err)
			}
			f, err := gofont.ParseTTF(bytes.NewReader(b))
			if err != nil {
				t.Fatal(name, err)
			}
			faces = append(faces, f)
		}
		has := func(r rune) bool {
			for _, f := range faces {
				if _, ok := f.NominalGlyph(r); ok {
					return true
				}
			}
			return false
		}
		ents, err := langFS.ReadDir("assets/lang")
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range ents {
			b, err := langFS.ReadFile(path.Join("assets/lang", e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			var d map[string]string
			if err := json.Unmarshal(b, &d); err != nil {
				t.Fatal(e.Name(), err)
			}
			seen := map[rune]bool{}
			var miss strings.Builder
			for _, v := range d {
				for _, r := range v {
					if r > 127 && r != '\n' && !seen[r] {
						seen[r] = true
						if !has(r) {
							miss.WriteRune(r)
						}
					}
				}
			}
			if miss.Len() > 0 {
				t.Errorf("%s (%s): %d glyphs missing from the game fonts: %s", e.Name(), w, len([]rune(miss.String())), miss.String())
			}
		}
	}
}
