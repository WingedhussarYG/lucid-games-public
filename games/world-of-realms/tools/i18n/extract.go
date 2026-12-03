//go:build ignore

// 한글이 든 Go 문자열 상수를 모두 뽑아 번역 원문 목록을 만든다.
//
//	go run tools/i18n/extract.go > tools/i18n/src_code.json
//
// kind: plain(그대로 그려짐), fmt(Sprintf 서식), cat(+ 로 이어 붙임)
package main

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

type item struct {
	S    string `json:"s"`
	File string `json:"file"`
	Line int    `json:"line"`
	Kind string `json:"kind"`
	Call string `json:"call,omitempty"`
}

func hasHangul(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Hangul, r) {
			return true
		}
	}
	return false
}

func callName(e ast.Expr) string {
	switch f := e.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		if x, ok := f.X.(*ast.Ident); ok {
			return x.Name + "." + f.Sel.Name
		}
		return f.Sel.Name
	}
	return ""
}

func main() {
	files, _ := filepath.Glob("*.go")
	sort.Strings(files)
	fs := token.NewFileSet()
	var out []item
	for _, fn := range files {
		if strings.HasSuffix(fn, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fs, fn, nil, 0)
		if err != nil {
			panic(err)
		}
		kinds := map[*ast.BasicLit]string{}
		calls := map[*ast.BasicLit]string{}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				nm := callName(x.Fun)
				for i, a := range x.Args {
					if bl, ok := a.(*ast.BasicLit); ok {
						calls[bl] = nm
						if i == 0 && (strings.HasSuffix(nm, "printf") || strings.HasSuffix(nm, "Sprintf") || strings.HasSuffix(nm, "Errorf") || nm == "Tf") {
							kinds[bl] = "fmt"
						}
					}
				}
			case *ast.BinaryExpr:
				if x.Op == token.ADD {
					for _, e := range []ast.Expr{x.X, x.Y} {
						if bl, ok := e.(*ast.BasicLit); ok {
							kinds[bl] = "cat"
						}
					}
				}
			}
			return true
		})
		ast.Inspect(f, func(n ast.Node) bool {
			bl, ok := n.(*ast.BasicLit)
			if !ok || bl.Kind != token.STRING {
				return true
			}
			s, err := strconv.Unquote(bl.Value)
			if err != nil || !hasHangul(s) {
				return true
			}
			k := kinds[bl]
			if k == "" {
				k = "plain"
			}
			out = append(out, item{S: s, File: fn, Line: fs.Position(bl.Pos()).Line, Kind: k, Call: calls[bl]})
			return true
		})
	}
	e := json.NewEncoder(os.Stdout)
	e.SetEscapeHTML(false)
	e.SetIndent("", " ")
	e.Encode(out)
}
