package main

import "math"

type publicCulture int

const (
	publicTerrace publicCulture = iota
	publicCourt
	publicArcade
	publicMachine
	publicHive
	publicOutpost
	publicVampire
	publicCanopy
	publicKiln
	publicSpire
	publicGarden
	publicJoseon
	publicSteppe
	publicTundra
	publicMeso
)

type publicArtProfile struct {
	culture publicCulture
	pattern int
}

var publicArtProfiles = map[string]publicArtProfile{
	"Irkein":                                     {publicCourt, 0},
	"ELTHA Alliance":                             {publicArcade, 1},
	"Eva Empire":                                 {publicTerrace, 2},
	"Kingdom of Capasia":                         {publicTerrace, 3},
	"Kingdom of Bellokia":                        {publicTerrace, 4},
	"Legion of Enforcement":                      {publicTerrace, 5},
	"Supernova League":                           {publicMachine, 6},
	"Supernova Rebels":                           {publicMachine, 7},
	"Umar Old Kingdom":                           {publicMachine, 8},
	"Kabila Vanguard":                            {publicHive, 9},
	"Kabila Main Fleet":                          {publicHive, 10},
	"Kabila Harvesters":                          {publicHive, 11},
	"Allied Forces":                              {publicOutpost, 12},
	"Soviet Forces":                              {publicOutpost, 13},
	"4th Vampire Corps of the Iloin Republic":    {publicVampire, 14},
	"Iloin Republican Army":                      {publicOutpost, 15},
	"Columbia Federal Forces":                    {publicOutpost, 16},
	"Krasian Republic":                           {publicTerrace, 17},
	"Kingdom of Leonard":                         {publicTerrace, 18},
	"Gabin Theocratic Kingdom":                   {publicCourt, 19},
	"Fallen Hetebozan Rebels":                    {publicCanopy, 20},
	"Hetebozan Empire":                           {publicCanopy, 21},
	"Etrurian Empire":                            {publicTerrace, 22},
	"Dimensional Council":                        {publicCourt, 23},
	"Space Barbarians":                           {publicKiln, 24},
	"Kingdom Main Fleet":                         {publicSpire, 25},
	"Kingdom Auxiliaries":                        {publicSpire, 26},
	"Hetebozan Pact Guard":                       {publicCanopy, 27},
	"Hetebozan Astral Synod":                     {publicCanopy, 28},
	"Yamin Tribal Confederation":                 {publicCanopy, 29},
	"Mutant Legion":                              {publicHive, 30},
	"Space Corporation":                          {publicMachine, 31},
	"Kakaruku":                                   {publicGarden, 32},
	"Orius Empire":                               {publicMeso, 71},
	"Pan-Asian League":                           {publicJoseon, 33},
	"Valentine Knights":                          {publicArcade, 34},
	"Mutant Barbarian Tribes":                    {publicKiln, 35},
	"Romulian Republican Army":                   {publicArcade, 36},
	"Transylvanian Federal Forces":               {publicArcade, 37},
	"Kingdom Local Cults":                        {publicSpire, 38},
	"Silien Society of Mages":                    {publicCanopy, 39},
	"The Bloody Talons":                          {publicKiln, 40},
	"Aurelian Concord":                           {publicCanopy, 41},
	"Kingdom Undead Sect":                        {publicSpire, 42},
	"Kingdom Undead Warlords":                    {publicSpire, 43},
	"Infernal Legion":                            {publicSpire, 44},
	"Halfmen Mercenaries":                        {publicArcade, 45},
	"Seonhwan Empire":                            {publicSteppe, 46},
	"Hetebozan Exile Fleet":                      {publicCanopy, 48},
	"Obsidian Guild of the Space Corporation":    {publicMachine, 49},
	"Frontier League of the Dimensional Council": {publicCourt, 50},
	"Etrurian Crown Squadron":                    {publicTerrace, 51},
	"Mir Dragon Empire":                          {publicHive, 52},
	"Iron Cohort of Enforcement":                 {publicTerrace, 53},
	"Supernova Automaton Corps":                  {publicMachine, 54},
	"Dimensional Reconstruction Corps":           {publicCourt, 55},
	"Iloin Border Rebellion":                     {publicOutpost, 56},
	"Etrurian Liberation Front":                  {publicTerrace, 57},
	"Etrurian March Guard":                       {publicTerrace, 58},
	"Dimensional Free Squadron":                  {publicCourt, 59},
	"Bronze Exchange of the Space Corporation":   {publicMachine, 60},
	"Silien Nightwood Guard":                     {publicCanopy, 61},
	"Horned Mutant Clans":                        {publicKiln, 62},
	"Wasteland Mutant Clans":                     {publicKiln, 63},
	"Kingdom Deep Cults":                         {publicSpire, 64},
	"Hargrim Snowfield Warbands":                 {publicTundra, 65},
	"Kingdom Northern Warlords":                  {publicSpire, 66},
	"Cavern Mutant Clans":                        {publicKiln, 67},
	"Kingdom Iron Cults":                         {publicSpire, 68},
	"Atlantica Empire":                           {publicSpire, 69},
	"Halfmen Veinguard":                          {publicArcade, 70},
}

func publicStyle(f *SFFaction) publicArtProfile {
	if f != nil {
		if p, ok := publicArtProfiles[f.NameEn]; ok {
			return p
		}
	}
	return publicArtProfile{publicTerrace, 0}
}

func publicHull(m *Mesh, xs, widths, depths []float64, y, z float64, paint RGB) {
	sections := make([][][2]float64, len(xs))
	for i := range sections {
		sections[i] = secEll(widths[i], depths[i], z, 8)
		for j := range sections[i] {
			sections[i][j][0] += y
		}
	}
	m.Loft(xs, sections, paint, true)
}
func publicBeam(m *Mesh, a, b V3, r, s float64, paint RGB) { m.Rod(a, b, r, s, 6, paint) }
func publicFin(m *Mesh, a, b, d V3, t float64, paint RGB) {
	e := v3(0, 0, t)
	m.Face(paint, a, b, d)
	m.Face(paint.Scale(.86), d.Add(e), b.Add(e), a.Add(e))
	for _, pair := range [][2]V3{{a, b}, {b, d}, {d, a}} {
		x, y := pair[0], pair[1]
		m.Face(paint, x, x.Add(e), y.Add(e), y)
	}
}
func publicCircle(i, n int, r, z float64) V3 {
	a := 2 * math.Pi * float64(i) / float64(n)
	return v3(math.Cos(a)*r, math.Sin(a)*r, z)
}

var publicFortressLevels = map[string]int{"천랑성채": 1, "성왕성채": 2, "성맥성채": 3, "백겁성채": 4, "공명성채": 5, "무극성채": 6}

func publicOrbitalFortress(m *Mesh, c *SFCtx, level int) {
	metal, deck, glass := hexc(0x655d57), hexc(0xad9b80), hexc(0x6cdde6)
	n := 5 + level
	m.Frustum(0, 0, .12, .42, .56, .44, 12, metal)
	m.Frustum(0, 0, .54, .29, .42, .21, 10, deck)
	m.Frustum(0, 0, .83, .30+.07*float64(level), .11, .014, 8, metal)
	for ring := 0; ring < 1+(level-1)/2; ring++ {
		r := .48 + .18*float64(ring)
		m.Torus(v3(0, 0, .36+.05*float64(ring)), v3(0, 0, 1), r, .054, 18, 5, deck)
	}
	for i := 0; i < n; i++ {
		inner, outer := publicCircle(i, n, .31, .4), publicCircle(i, n, .98, .29)
		publicBeam(m, inner, outer, .102, .075, metal)
		p := publicCircle(i, n, .68, .33)
		m.Frustum(p.X, p.Y, p.Z, .16, .105, .08, 5, deck)
		m.Cone(p.X, p.Y, p.Z+.16, .17+.035*float64((i+level)%4), .068, 5, metal)
		m.Frustum(outer.X, outer.Y, .22, .07, .045, .055, 6, glass)
		if level >= 3 {
			publicFin(m, outer, publicCircle(i+1, n, .82, .38), p, .045, deck)
		}
	}
}

func publicChronicaFleet(m *Mesh, c *SFCtx) bool {
	if c.U == nil {
		return false
	}
	name := c.U.Name
	if k := publicFortressLevels[name]; k != 0 {
		publicOrbitalFortress(m, c, k)
		return true
	}
	grey, plate, glass := hexc(0x65676a), hexc(0xaf9e87), hexc(0x77dbee)
	switch name {
	case "심연포식자", "영원의 전당":
		organic := name == "심연포식자"
		if organic {
			grey, plate, glass = hexc(0x563627), hexc(0x964d35), hexc(0xff9850)
		} else {
			grey, plate = hexc(0x605652), hexc(0xcab28f)
		}
		publicHull(m, []float64{-1, -.52, .17, .69, .99}, []float64{.04, .4, .52, .19, .015}, []float64{.04, .27, .39, .12, .02}, 0, .34, grey)
		for i := 0; i < 4; i++ {
			x := -.71 + float64(i)*.33
			m.Frustum(x, 0, .39, .14, .18, .11, 7, plate)
			m.Cone(x, 0, .53, .16+.05*float64(3-i), .08, 6, plate)
			for _, s := range []float64{-1, 1} {
				p, q, r := v3(x, .13*s, .39), v3(x-.2, (.40+.06*float64(i%2))*s, .48), v3(x+.22, .64*s, .20)
				publicBeam(m, p, q, .1, .058, plate)
				publicBeam(m, q, r, .058, .009, plate)
				if organic {
					publicFin(m, p, q, r, .013, grey)
				} else {
					publicBeam(m, v3(x+.18, .17*s, .36), r, .039, .012, glass)
				}
			}
		}
	case "새벽익", "서광폭풍":
		bomber := name == "서광폭풍"
		w := .70
		if bomber {
			w = .89
		}
		publicHull(m, []float64{-.7, -.37, .34, 1}, []float64{.18, .4, .22, .017}, []float64{.15, .26, .17, .018}, 0, .3, plate)
		for _, s := range []float64{-1, 1} {
			publicFin(m, v3(.54, .067*s, .32), v3(-.69, w*s, .27), v3(-.35, .11*s, .31), .035, grey)
			publicFin(m, v3(-.53, .12*s, .36), v3(-.74, .28*s, .59), v3(-.22, .11*s, .35), .025, plate)
			publicBeam(m, v3(-.76, .12*s, .30), v3(-.54, .12*s, .30), .05, .062, glass)
			if bomber {
				publicHull(m, []float64{-.60, -.32, .27}, []float64{.10, .18, .08}, []float64{.09, .18, .07}, s*.39, .28, plate)
			}
		}
	case "은익상단", "청룡", "천해", "성왕", "연성":
		cargo := name == "은익상단"
		wide := name == "성왕" || name == "연성"
		long := name == "천해" || name == "연성"
		w := .4
		if wide {
			w = .59
		}
		length := 1.
		if long {
			length = 1.19
		}
		publicHull(m, []float64{-1, -.66, .48, length}, []float64{w * .7, w, w * .68, .085}, []float64{.19, .31, .24, .08}, 0, .35, grey)
		m.Box(-.61, -w*.26, .44, -.14, w*.26, .57, plate, plate)
		m.Box(-.48, -.08, .55, -.3, .08, .71, grey, plate)
		for _, s := range []float64{-1, 1} {
			for i := 0; i < 3; i++ {
				x := -.73 + .35*float64(i)
				if cargo {
					y := s * .27
					m.Box(x, y-.12, .20, x+.28, y+.12, .51, grey, plate)
					m.Box(x+.04, y-.13, .49, x+.08, y+.13, .53, plate, grey)
				} else {
					y := s * w * .45
					m.Cylinder(x, y, .44, .10, .083, 8, plate)
					publicBeam(m, v3(x, y, .53), v3(x+.27+.08*float64(i%2), y, .55+c.Atk*.035), .03, .02, grey)
				}
			}
			if wide {
				publicHull(m, []float64{-.94, -.62, .25, .63}, []float64{.13, .23, .18, .035}, []float64{.10, .24, .19, .03}, s*.31, .29, plate)
			}
			publicBeam(m, v3(-1.05, .11*s, .35), v3(-.91, .11*s, .35), .066, .08, glass)
		}
	default:
		return false
	}
	return true
}
