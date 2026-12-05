package main

func init() {
	H, C, E, D := "fhb_romulia_", "fhb_seonhwan_", "fhb_silien_", "fhb_halfmen_"
	art := func(key string, kind int) {}
	art(H+"great_cannon", 0)
	art(H+"mortar", 1)
	art(H+"mufofel", 7)
	art(C+"grand_cannon", 2)
	art(C+"fire_rain", 8)
	art(E+"dezedun", 9)
	art(D+"cannon", 3)
	art(D+"flame_cannon", 4)
	art(D+"magma_cannon", 5)
	art(D+"volley_gun", 6)
	art(D+"fifafek", 10)

	lion := func(key string, col, mane RGB) {

	}
	lion(C+"heaven_lion", hexc(0xe8e0d0), hexc(0xd8b04a))
	lion(C+"verdant_lion", hexc(0x4f9a80), hexc(0xd8b04a))
	lion(C+"jet_lion", hexc(0x34383f), hexc(0xb8443a))

	centaur := func(key string, iron bool) {

	}
	centaur(D+"bull_centaur", false)
	centaur(D+"goruvo", true)

	winged := func(key string, mk func(c *SFCtx) fwoU, kind int, col, col2 RGB, glow bool) {

	}
	winged(H+"prosecutor", nil, 1, hexc(0xf0f4ff), hexc(0x9ad8ff), true)
	winged(E+"tebafep", nil, 0, hexc(0x4a3a44), hexc(0x7a3a4a), false)
	winged(C+"onyx_dezupu", nil, 1, hexc(0x24262e), hexc(0x3a3e4a), false)

	rig := func(key string, hero bool) {

	}
	rig(D+"larupeb", false)
	rig(D+"daditi", true)

}
