//go:build js && wasm

package main

import "syscall/js"

func orch() js.Value { return js.Global().Get("lucidSound") }

func orchScene(name string) bool {
	o := orch()
	return o.Truthy() && o.Call("scene", name).Truthy()
}

func orchSay(lang, key string, vol, pan, pitch float64) bool {
	o := orch()
	return o.Truthy() && o.Call("say", lang, key, vol, pan, pitch).Truthy()
}

func orchVoices(lang string) bool {
	o := orch()
	if !o.Truthy() {
		return false
	}
	o.Call("voices", lang)
	return true
}

func orchVolume(music, voice float64) {
	if o := orch(); o.Truthy() {
		o.Call("volume", music, voice)
	}
}
