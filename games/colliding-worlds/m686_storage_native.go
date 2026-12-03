//go:build !js

package main

import (
	"os"
	"path/filepath"
)

func configPath() string {
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Join(filepath.Dir(exe), "colliding-worlds-public")
		_ = os.MkdirAll(dir, 0755)
		p := filepath.Join(dir, "config.json")
		if f, err := os.OpenFile(p, os.O_RDWR|os.O_CREATE, 0o644); err == nil {
			f.Close()
			return p
		}
	}
	if d, err := os.UserConfigDir(); err == nil {
		os.MkdirAll(filepath.Join(d, "colliding-worlds-public"), 0o755)
		return filepath.Join(d, "colliding-worlds-public", "config.json")
	}
	return filepath.Join("colliding-worlds-public", "config.json")
}

func saveDir() string {
	d := filepath.Join(filepath.Dir(configPath()), "saves")
	os.MkdirAll(d, 0o755)
	return d
}

func storageRead(path string) ([]byte, error) { return os.ReadFile(path) }
func storageWrite(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	f, err := os.CreateTemp(filepath.Dir(path), ".cw-save-*")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}
func storageList(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}
func storageRemove(path string) error     { return os.Remove(path) }
func platformScale(scale float64) float64 { return scale }
func platformReady()                      {}
