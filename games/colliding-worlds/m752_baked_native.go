//go:build !(js && wasm)

package main

import (
	"os"
	"path/filepath"
)

// bakedFetch (desktop/dev build): read the pack from CW_MESH_DIR, or web/game/meshes beside the
// working directory or the executable.
func bakedFetch(pack string, done func([]byte)) {
	dirs := []string{os.Getenv("CW_MESH_DIR"), "web/game/meshes", "meshes"}
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Join(filepath.Dir(exe), "web/game/meshes"), filepath.Join(filepath.Dir(exe), "meshes"))
	}
	for _, d := range dirs {
		if d == "" {
			continue
		}
		if b, err := os.ReadFile(filepath.Join(d, "u_"+pack+".cwm")); err == nil {
			done(b)
			return
		}
	}
	done(nil)
}
