package main

var (
	fwdBone  = hexc(0xd8cfb2)
	fwdBoneD = hexc(0x9c917a)
	fwdWood  = hexc(0x5c4632)
	fwdWoodD = hexc(0x3c2e22)
	fwdIron  = hexc(0x565a61)
	fwdSteel = hexc(0xa2a7b0)
	fwdLeath = hexc(0x4c3828)
	fwdHide  = hexc(0x7c644a)
	fwdVoid  = hexc(0x15131a)
	fwdGold  = hexc(0xd2aa52)
	fwdBrass = hexc(0xa5823c)
	fwdBlood = hexc(0x8c2424)
	fwdRust  = hexc(0x6e4c38)
)

const (
	fwdCloth = iota
	fwdBones
	fwdPlate
	fwdFlesh
	fwdFur
)

var fwdSkullLv = [][4]float64{{-0.085, 0.026, 0.05, 0.004}, {-0.058, 0.036, 0.058, 0.022}, {-0.03, 0.042, 0.06, 0.04}, {-0.005, 0.056, 0.062, 0.06}, {0.035, 0.062, 0.062, 0.072}, {0.068, 0.05, 0.046, 0.064}, {0.09, 0.022, 0.016, 0.03}}
