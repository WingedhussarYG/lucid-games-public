package main

type DtBP struct {
	Wall, WallD, WallL RGB
	Frame              RGB
	Roof, RoofD        RGB
	Trim               RGB
	Metal, Dark        RGB
	Glass, Glow        RGB
	Team               RGB
	Warn               RGB
	WallMat, RoofMat   Mat
	Age                int
}
