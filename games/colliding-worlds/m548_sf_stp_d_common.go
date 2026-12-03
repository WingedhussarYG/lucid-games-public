package main

const qsDOrigin = ""

const (
	qsDZ = iota
	qsDB
	qsDG
)

func qsDU(f *SFFaction, key string, name string, r Role, b BKind, age int, line string, h float64, pow float64, desc string) *SFUnit {
	u := qsAU(f, key, name, r, b, age, line, h, pow, desc)
	u.Src = "mod"
	return u
}

func qsDBldNames(temple, wonder string) map[BKind]string { return qsABldNames(temple, wonder) }
