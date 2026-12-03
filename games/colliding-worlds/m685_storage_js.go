//go:build js && wasm

package main

import (
	"errors"
	"path/filepath"
	"sort"
	"strings"
	"syscall/js"
)

func configPath() string { return "config.json" }
func saveDir() string    { return "saves" }
func webStore() (js.Value, error) {
	host := js.Global().Get("collidingStorage")
	if host.IsNull() || host.IsUndefined() {
		return host, errors.New("저장 공간이 연결되지 않았습니다.")
	}
	return host, nil
}

func webStorageKey(path string) string {
	name := filepath.Base(path)
	if filepath.Base(filepath.Dir(path)) == "fantasy-campaigns" {
		return "continent-" + name
	}
	if filepath.Base(filepath.Dir(path)) == "galactic-campaigns" {
		return "galaxy-" + name
	}
	return name
}
func storageRead(path string) ([]byte, error) {
	host, err := webStore()
	if err != nil {
		return nil, err
	}
	v := host.Call("read", webStorageKey(path))
	if v.IsNull() || v.IsUndefined() {
		return nil, errors.New("file not found")
	}
	data := make([]byte, v.Get("byteLength").Int())
	js.CopyBytesToGo(data, v)
	return data, nil
}
func storageWrite(path string, data []byte) error {
	host, err := webStore()
	if err != nil {
		return err
	}
	v := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(v, data)
	result := host.Call("write", webStorageKey(path), v)
	if result.Type() == js.TypeString && result.String() != "" {
		return errors.New(result.String())
	}
	return nil
}
func storageList(dir string) ([]string, error) {
	host, err := webStore()
	if err != nil {
		return nil, err
	}
	v := host.Call("listAll")
	var names []string
	for i := 0; i < v.Length(); i++ {
		name := v.Index(i).String()
		switch filepath.Base(dir) {
		case "saves":
			if strings.HasSuffix(name, ".rsav") {
				names = append(names, name)
			}
		case "fantasy-campaigns":
			if strings.HasPrefix(name, "continent-") {
				names = append(names, strings.TrimPrefix(name, "continent-"))
			}
		case "galactic-campaigns":
			if strings.HasPrefix(name, "galaxy-") {
				names = append(names, strings.TrimPrefix(name, "galaxy-"))
			}
		default:
			if !strings.HasPrefix(name, "galaxy-") && !strings.HasPrefix(name, "continent-") && !strings.HasSuffix(name, ".rsav") {
				names = append(names, name)
			}
		}
	}
	sort.Strings(names)
	return names, nil
}
func storageRemove(path string) error {
	host, err := webStore()
	if err != nil {
		return err
	}
	result := host.Call("remove", webStorageKey(path))
	if result.Type() == js.TypeString && result.String() != "" {
		return errors.New(result.String())
	}
	return nil
}

func platformScale(scale float64) float64 { return 1 }

var webReady bool

func platformReady() {
	if webReady {
		return
	}
	webReady = true
	callback := js.Global().Get("collidingReady")
	if callback.Type() == js.TypeFunction {
		callback.Invoke()
	}
}
