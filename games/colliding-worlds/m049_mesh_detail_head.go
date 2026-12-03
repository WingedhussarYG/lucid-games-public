package main

const (
	DtHumanR = iota
	DtElfR
	DtDwarfR
	DtOrcR
	DtGoblinR
	DtDeepcultR
	DtLizardR
	DtFrostkinR
	DtUndeadR
	DtHellspawnR
)

type DtHead struct {
	Race                   int
	Skin, HairCol, Eye     RGB
	Hair                   int
	Beard                  int
	Jaw, Brow, Nose, Ear   float64
	Snout, Cranium         float64
	Tusk, Horn             float64
	HornCol                RGB
	NoEars, NoHair, NoFace bool
	EyeGlow                bool
}

type dtRaceDef struct{ jaw, chin, brow, nose, noseW, ear, snout, cran, tusk, horn, wide float64 }

var dtRaces = [...]dtRaceDef{
	DtHumanR:     {1, 1, 1, 1, 1, 1, 0, 1, 0, 0, 1},
	DtElfR:       {0.84, 0.95, 0.75, 0.9, 0.8, 2.8, 0, 1.02, 0, 0, 0.94},
	DtDwarfR:     {1.14, 0.95, 1.35, 1.5, 1.5, 1.15, 0, 1, 0, 0, 1.12},
	DtOrcR:       {1.34, 1.18, 1.7, 0.7, 1.5, 1.7, 0, 0.9, 1, 0, 1.1},
	DtGoblinR:    {0.8, 0.85, 1.2, 2.1, 0.9, 3.2, 0, 1.04, 0.35, 0, 1.05},
	DtDeepcultR:  {0.7, 0.6, 0.8, 0, 0, 1.3, 1.5, 0.95, 0, 0, 0.92},
	DtLizardR:    {0.9, 0.7, 1.3, 0, 0, 0, 1.7, 0.85, 0, 0, 1.05},
	DtFrostkinR:  {1.55, 1.25, 1.4, 1.2, 1.5, 0.8, 0, 0.8, 0.5, 0, 1.15},
	DtUndeadR:    {0.82, 0.9, 1.1, 0, 0, 0, 0, 1, 0, 0, 0.96},
	DtHellspawnR: {1.1, 1.1, 1.9, 0.9, 1.2, 1.9, 0, 0.98, 0.4, 1.4, 1.04},
}
