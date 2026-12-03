//go:build js && wasm

package main

import (
	"errors"
	"path/filepath"
	"syscall/js"
)

// JS 호스트가 계정별 로컬 캐시와 클라우드 파일을 미리 읽어 둔다.
// 게임은 동기식 메모리 사본을 사용하고, 호스트가 실제 저장 상태를 별도로 표시한다.
func configPath() string { return "config.json" }
func saveDir() string    { return "saves" }
func webStore() js.Value { return js.Global().Get("realmsStorage") }
func storageRead(path string) ([]byte, error) {
	v := webStore().Call("read", filepath.Base(path))
	if v.IsNull() || v.IsUndefined() {
		return nil, errors.New("file not found")
	}
	data := make([]byte, v.Get("byteLength").Int())
	js.CopyBytesToGo(data, v)
	return data, nil
}
func storageWrite(path string, data []byte) error {
	v := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(v, data)
	result := webStore().Call("write", filepath.Base(path), v)
	if result.Type() == js.TypeString && result.String() != "" {
		return errors.New(result.String())
	}
	return nil
}
func storageList(dir string) ([]string, error) {
	v := webStore().Call("list")
	names := make([]string, v.Length())
	for i := range names {
		names[i] = v.Index(i).String()
	}
	return names, nil
}
func storageRemove(path string) error {
	result := webStore().Call("remove", filepath.Base(path))
	if result.Type() == js.TypeString && result.String() != "" {
		return errors.New(result.String())
	}
	return nil
}

// 고해상도 화면에서도 브라우저의 픽셀 수와 메모리 사용을 일정하게 유지한다.
func platformScale(scale float64) float64 { return 1 }

var webReady bool

func platformReady() {
	if webReady {
		return
	}
	webReady = true
	callback := js.Global().Get("realmsReady")
	if callback.Type() == js.TypeFunction {
		callback.Invoke()
	}
}
