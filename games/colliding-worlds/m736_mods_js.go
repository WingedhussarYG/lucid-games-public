//go:build js && wasm

package main

import "syscall/js"

// readModManifest: the enabled user mods that game/index.html fetched from the desktop launcher
// (window.collidingMods: manifest text; window.collidingModImages: {url: {w, h, data: RGBA bytes}}). On the website these
// are never set.
func readModManifest() ([]byte, map[string]*modImage) {
	w := js.Global()
	v := w.Get("collidingMods")
	if v.Type() != js.TypeString {
		return nil, nil
	}
	raw := []byte(v.String())
	images := map[string]*modImage{}
	o := w.Get("collidingModImages")
	if o.Type() == js.TypeObject {
		keys := w.Get("Object").Call("keys", o)
		total := 0
		for i := 0; i < keys.Length(); i++ {
			k := keys.Index(i).String()
			it := o.Get(k)
			if it.Type() != js.TypeObject {
				continue
			}
			wd, ht, d := it.Get("w"), it.Get("h"), it.Get("data")
			if wd.Type() != js.TypeNumber || ht.Type() != js.TypeNumber || d.Type() != js.TypeObject || !d.InstanceOf(w.Get("Uint8Array")) {
				continue
			}
			iw, ih := wd.Int(), ht.Int()
			if iw <= 0 || ih <= 0 || iw > 4096 || ih > 4096 || d.Get("byteLength").Int() != iw*ih*4 || total+iw*ih > 48<<20 {
				continue
			}
			total += iw * ih
			pix := make([]byte, iw*ih*4)
			js.CopyBytesToGo(pix, d)
			images[k] = &modImage{W: iw, H: ih, Pix: pix}
		}
	}
	w.Set("collidingModImages", js.Null())
	return raw, images
}
