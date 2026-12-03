package main

type fwoU struct {
	F        fwoF
	H        fwoH
	W        string
	WS       float64
	Sh, Emb  int
	ShC, EmC RGB
	X        string
	Steel    RGB
}

var fwoFactions = []string{"fhb_romulia", "fhb_seonhwan", "fhb_silien", "fhb_halfmen"}

var ()

var (
	fwoSteel = hexc(0xb4bac0)
	fwoCream = hexc(0xe6dcc4)
	fwoBlk   = hexc(0x2a2a30)
	fwoBrown = hexc(0x6e4a30)
	fwoGrey  = hexc(0x9a9ea2)
	fwoRedH  = hexc(0xd2642a)
)
