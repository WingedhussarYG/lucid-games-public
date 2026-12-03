package main

const (
	fwoHuman = iota
	fwoElf
	fwoDwarf
	fwoStorm
)

type fwoF struct {
	Race, Pose                      int
	Skin, Cloth, Pants, Boot, Glove RGB
	Arm, Trim                       RGB
	Body                            int
	Sleeve                          int
	Pauld                           int
	Leg                             int
	Skirt                           float64
	SkirtCol                        RGB
	Tasset                          int
	Robe                            bool
	Cloak                           RGB
	Fur                             bool
	Hair                            int
	HairCol                         RGB
	Beard                           int
	Ears                            bool
	Sash                            RGB
	Female                          bool
	Lo                              bool
	helm                            fwoH
}

var (
	fwoSkinH = hexc(0xd2a888)
	fwoSkinE = hexc(0xe6cdb8)
	fwoSkinD = hexc(0xc99878)
	fwoWood  = hexc(0x6a4a2c)
	fwoIron  = hexc(0x8a9096)
	fwoGold  = hexc(0xd8b04a)
	fwoLeath = hexc(0x5a3c26)
)

var fwoTU = []float64{0, 0.12, 0.3, 0.48, 0.72, 0.9, 1}
