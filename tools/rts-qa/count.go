package main

import (
	"compress/gzip"
	"encoding/gob"
	"fmt"
	"os"
)

type unit struct {
	UID int
	E   struct {
		T          uint8
		Owner      int
		HP, Shield float64
		Dead       bool
		Tgt        int
		Moving     bool
		Cool       float64
	}
}
type save struct {
	Time       float64
	Over       bool
	MapKind    string
	Ents, Kuli []unit
	Players    []struct{ Kills, Lost int }
}

func read(path string) error {
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		return e
	}
	defer z.Close()
	d := gob.NewDecoder(z)
	var m struct{ Ver int }
	if e = d.Decode(&m); e != nil {
		return e
	}
	var s save
	if e = d.Decode(&s); e != nil {
		return e
	}
	n, targets, moving, cool, hp := 0, 0, 0, 0, 0.0
	for _, v := range append(s.Ents, s.Kuli...) {
		u := v.E
		if v.UID == 0 || u.Dead || u.Owner < 0 || u.T != 0 {
			continue
		}
		n++
		if u.Tgt > 0 {
			targets++
		}
		if u.Moving {
			moving++
		}
		if u.Cool > 0 {
			cool++
		}
		hp += u.HP + u.Shield
	}
	fmt.Printf("%s map=%s time=%.4fs units=%d hp+shield=%.2f targets=%d moving=%d cooldown=%d kills/lost=%v over=%t\n", path, s.MapKind, s.Time, n, hp, targets, moving, cool, s.Players, s.Over)
	return nil
}
func main() {
	for _, p := range os.Args[1:] {
		if e := read(p); e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
	}
}
