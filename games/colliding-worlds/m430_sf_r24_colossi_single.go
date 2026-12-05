package main

var r24GiantSingleKeys = []string{
	"kmn_nobumap",
	"pactguard_mako",
	"het_longstrider", "het_spectre_giant",
	"fhr_tormentor", "fhr_instigator", "fhr_agony",
	"kax_feral", "kax_donoze",
	"barbarian_naleme", "barbarian_befedav",
	"barbarian_rudigu", "barbarian_dimigug",
	"fhb_sect_gipides",
}

func init() {
	for _, k := range r24GiantSingleKeys {
		g8SingleKeys[k] = true
	}
}
