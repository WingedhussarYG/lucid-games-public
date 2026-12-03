package main

type DtFig struct {
	Skin                 RGB
	Shirt, Pants         RGB
	Boots, Gloves, Belt  RGB
	Sleeve               float64
	Bulk                 float64
	Belly                float64
	N                    int
	Hands                [2]int
	NoHead, NoHands      bool
	NoArms, NoLegs       bool
	Head                 DtHead
	Claws                float64
	ArmScale, LegScale   float64
	NeckScale, HeadScale float64
}

type DtBody struct {
	Rig                           HDRig
	S                             float64
	Torso, Neck, Head             *DtSurf
	ArmU, ArmL, Thigh, Shin, Foot [2]*DtSurf
	HandF                         [2]Frame
	Grip                          [2]V3
	HeadF                         Frame
	HeadR                         float64
	fig                           DtFig
	n                             int
}
