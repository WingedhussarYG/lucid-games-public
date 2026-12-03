//go:build !js

package main

import (
	"os"
	"path/filepath"
)

func configPath() string {
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		p := filepath.Join(dir, "realms-public-config.json")
		if f, err := os.OpenFile(p, os.O_RDWR|os.O_CREATE, 0o644); err == nil {
			f.Close()
			return p
		}
	}
	if d, err := os.UserConfigDir(); err == nil {
		os.MkdirAll(filepath.Join(d, "realms-public"), 0o755)
		return filepath.Join(d, "realms-public", "config.json")
	}
	return "realms-public-config.json"
}

func saveDir() string {
	d := filepath.Join(filepath.Dir(configPath()), "public-saves")
	os.MkdirAll(d, 0o755)
	return d
}

func storageRead(path string) ([]byte, error) { return os.ReadFile(path) }
func storageWrite(path string, data []byte) error {
	// 임시 파일을 같은 폴더에 쓴 뒤 교체하여 중단 시 기존 저장 파일을 보존한다.
	f, err := os.CreateTemp(filepath.Dir(path), ".realms-save-*")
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
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return names, nil
}
func storageRemove(path string) error     { return os.Remove(path) }
func platformScale(scale float64) float64 { return scale }

func platformReady() {}
