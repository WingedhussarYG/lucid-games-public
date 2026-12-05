//go:build !(js && wasm)

package main

// The stand-alone desktop builds have no mods: user mods come only through the desktop launcher's web module.
func readModManifest() ([]byte, map[string]*modImage) { return nil, nil }
