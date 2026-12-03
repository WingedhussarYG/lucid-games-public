package main

var r24TitanSingleKeys = []string{
	"kmn_nobumap",
	"pactguard_mako",
	"het_revenant", "het_phantom",
	"fhr_tormentor", "fhr_instigator", "fhr_agony",
	"kax_feral", "kax_donoze",
	"barbarian_naleme", "barbarian_befedav",
	"barbarian_rudigu", "barbarian_dimigug",
	"fhb_sect_gipides",
}

func init() {
	for _, k := range r24TitanSingleKeys {
		g8SingleKeys[k] = true
	}
}
