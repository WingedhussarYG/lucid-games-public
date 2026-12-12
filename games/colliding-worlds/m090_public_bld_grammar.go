package main

import "math"

// Faction architecture grammar. Every faction listed in bStyles gets its own
// vocabulary (massing, roof, windows, ornaments, emblem, props, materials) and
// every building kind gets its own programme (hall, works, depot, keep, tower,
// field ...), so no two factions share a silhouette and no two kinds of one
// faction look alike. Designs are built in a unit footprint centred on the
// origin and scaled to the building size at the end.

type bEra int

const (
	eSF bEra = iota
	eIndustrial
	eGothic
	eClassic
	eOrganic
	eCrystal
	eWood
	eTribal
	eAsian
	eMeso
	eMegalith
	eInfernal
	eNecro
	eBone
	eCyber
	eSnow
	eHive
	eCottage
)

type bRoof int

const (
	rFlat bRoof = iota
	rGable
	rHip
	rCurve
	rDome
	rPyramid
	rSpire
	rSaw
	rOnion
	rTent
	rBlob
	rStep
)

type bWin int

const (
	wGrid bWin = iota
	wBand
	wArch
	wSlit
	wRound
	wNone
)

const (
	oButtress = 1 << iota
	oColumns
	oRibs
	oCrenel
	oPipes
	oFins
	oHorns
	oCrystals
	oBanners
	oAntenna
	oDish
	oNeon
	oLantern
	oStatue
	oSkull
	oVines
	oRunes
	oSpikes
	oBrazier
	oObelisk
	oRings
	oStripes
)

const (
	pCrates = 1 << iota
	pBarrels
	pTanks
	pLamps
	pVehicle
	pTotem
	pTrees
	pRocks
	pSandbag
	pBones
	pPots
	pCones
)

type bStyle struct {
	era                                        bEra
	roof, roof2                                bRoof
	win                                        bWin
	orn, props                                 int
	emblem                                     int
	wall, wall2, roofC, trim, win2, glow, pave RGB
	tall, round, spread                        float64
}

func hx(v uint32) RGB { return hexc(v) }

// emblem shapes
const (
	emCircle = iota
	emStar
	emWing
	emEye
	emHex
	emSun
	emShield
	emClaw
	emDragon
	emSkull
	emCross
	emCrown
	emTree
	emGear
	emMoon
	emTriad
)

var bStyles = map[string]*bStyle{
	// similar 27: own designs
	"ibrebel":        {era: eSF, roof: rPyramid, roof2: rFlat, win: wSlit, orn: oFins | oNeon | oSpikes | oAntenna, props: pTanks | pCrates | pCones, emblem: emClaw, wall: hx(0x3a3a40), wall2: hx(0x26262c), roofC: hx(0x5a1a1e), trim: hx(0xc8262e), win2: hx(0xff4a3a), glow: hx(0xff3a2a), pave: hx(0x4a4a50), tall: 1.0, spread: .9},
	"kabilareap":     {era: eOrganic, roof: rSpire, roof2: rBlob, win: wRound, orn: oCrystals | oRings | oFins, props: pRocks | pCones, emblem: emTriad, wall: hx(0x4a5a6a), wall2: hx(0x2e3a48), roofC: hx(0x6a8ab0), trim: hx(0x8ad8e8), win2: hx(0x6af0ff), glow: hx(0x40e0ff), pave: hx(0x3a4048), tall: 1.15, round: 1},
	"exilefleet":     {era: eInfernal, roof: rSpire, roof2: rFlat, win: wSlit, orn: oSpikes | oHorns | oBrazier | oBanners | oButtress, props: pBarrels | pBones | pCrates, emblem: emSkull, wall: hx(0x5a5048), wall2: hx(0x3a322c), roofC: hx(0x6a3a2a), trim: hx(0xd88a3a), win2: hx(0xffa040), glow: hx(0xff8a2a), pave: hx(0x5a5450), tall: 1.05},
	"synod":          {era: eSF, roof: rDome, roof2: rBlob, win: wBand, orn: oFins | oNeon | oRings, props: pLamps | pCones, emblem: emEye, wall: hx(0x2a2f37), wall2: hx(0x3a424c), roofC: hx(0x23272e), trim: hx(0x9aa6b4), win2: hx(0xc89aff), glow: hx(0xb466ff), pave: hx(0x3a3f48), tall: .95, round: 1}, // obsidian 흑요 함대 palette (m760); walls and gates use this grammar
	"blightform":     {era: eOrganic, roof: rBlob, roof2: rBlob, win: wRound, orn: oVines | oSpikes | oHorns, props: pRocks | pBones, emblem: emEye, wall: hx(0x8a8a5a), wall2: hx(0x6a5a3a), roofC: hx(0x9a7a5a), trim: hx(0xb8c060), win2: hx(0xd8ff60), glow: hx(0xb8ff40), pave: hx(0x5a5040), tall: .85, round: 1},
	"cw_vampires":    {era: eGothic, roof: rSpire, roof2: rGable, win: wArch, orn: oButtress | oDish | oAntenna | oBanners | oNeon, props: pTanks | pVehicle | pLamps, emblem: emMoon, wall: hx(0x4a4048), wall2: hx(0x302830), roofC: hx(0x2a2a34), trim: hx(0xa82a3a), win2: hx(0xff3a4a), glow: hx(0xff2a40), pave: hx(0x3a363c), tall: 1.2},
	"irkein":         {era: eCrystal, roof: rDome, roof2: rSpire, win: wBand, orn: oCrystals | oRings | oFins, props: pRocks | pCones, emblem: emTriad, wall: hx(0xe8d8a8), wall2: hx(0xb8985a), roofC: hx(0x4a6ad0), trim: hx(0xd8b048), win2: hx(0x8ad8ff), glow: hx(0x5ac8ff), pave: hx(0x9a8a6a), tall: 1.05, round: 1},
	"leonard":        {era: eIndustrial, roof: rFlat, roof2: rSaw, win: wGrid, orn: oPipes | oStripes | oAntenna | oRibs, props: pTanks | pCrates | pBarrels | pVehicle, emblem: emShield, wall: hx(0x7a828a), wall2: hx(0x50565e), roofC: hx(0x4a4e54), trim: hx(0xd8a830), win2: hx(0xffd88a), glow: hx(0xffb040), pave: hx(0x5a5e62), tall: 1.0},
	"kabilavanguard": {era: eOrganic, roof: rBlob, roof2: rSpire, win: wRound, orn: oSpikes | oHorns | oVines, props: pBones | pRocks, emblem: emClaw, wall: hx(0x7a4a5a), wall2: hx(0x5a3040), roofC: hx(0x9a5a3a), trim: hx(0xc8a060), win2: hx(0xd8ff60), glow: hx(0xb8ff40), pave: hx(0x5a3a3a), tall: .9, round: 1},
	"marchleague":    {era: eSF, roof: rDome, roof2: rFlat, win: wRound, orn: oPipes | oAntenna | oRings | oRibs, props: pTanks | pCones | pCrates, emblem: emGear, wall: hx(0x9a8a6a), wall2: hx(0x6a5e48), roofC: hx(0x5a5040), trim: hx(0x3a6ad8), win2: hx(0x9ad8ff), glow: hx(0x6ab8ff), pave: hx(0x6a6458), tall: .95, round: .6},
	"empire":         {era: eSF, roof: rStep, roof2: rDome, win: wGrid, orn: oColumns | oStatue | oObelisk | oBanners | oRibs, props: pLamps | pTrees, emblem: emCrown, wall: hx(0xe8e4dc), wall2: hx(0xb8b0a0), roofC: hx(0x2a3a6a), trim: hx(0xd8b048), win2: hx(0xffe0a0), glow: hx(0x8ac8ff), pave: hx(0xc8c0b0), tall: 1.15},
	"crownsquad":     {era: eSF, roof: rStep, roof2: rFlat, win: wSlit, orn: oFins | oBanners | oRibs | oAntenna, props: pVehicle | pCrates | pLamps, emblem: emCrown, wall: hx(0x2a2c30), wall2: hx(0xd8d8dc), roofC: hx(0x1e2024), trim: hx(0xc82a2a), win2: hx(0xff6a5a), glow: hx(0xff4a3a), pave: hx(0x4a4c50), tall: 1.1},
	"gavin":          {era: eClassic, roof: rDome, roof2: rHip, win: wArch, orn: oColumns | oStatue | oLantern | oVines, props: pTrees | pLamps | pPots, emblem: emSun, wall: hx(0xe8dcc0), wall2: hx(0xc0ae88), roofC: hx(0x3a8a6a), trim: hx(0xd8b048), win2: hx(0xfff0b0), glow: hx(0xffe080), pave: hx(0xb8ae94), tall: 1.0, round: .7},
	"republic":       {era: eClassic, roof: rDome, roof2: rFlat, win: wBand, orn: oColumns | oFins | oBanners | oAntenna, props: pLamps | pVehicle | pCones, emblem: emStar, wall: hx(0xf0ece4), wall2: hx(0xc8c0b0), roofC: hx(0xc84a3a), trim: hx(0xa83a2a), win2: hx(0xb0e0ff), glow: hx(0x8ad0ff), pave: hx(0xa8a49c), tall: 1.05, round: .6},
	"rebels":         {era: eIndustrial, roof: rTent, roof2: rFlat, win: wSlit, orn: oPipes | oAntenna | oBanners | oStripes, props: pSandbag | pCrates | pBarrels | pVehicle, emblem: emStar, wall: hx(0x7a7a5a), wall2: hx(0x5a5a40), roofC: hx(0x6a7048), trim: hx(0xd86a2a), win2: hx(0xffd88a), glow: hx(0xffb040), pave: hx(0x6a6450), tall: .8},
	"spacecorp":      {era: eSF, roof: rDome, roof2: rFlat, win: wBand, orn: oRings | oPipes | oDish | oAntenna, props: pTanks | pCones | pCrates, emblem: emCircle, wall: hx(0xb89a6a), wall2: hx(0x8a6e48), roofC: hx(0x6a5a40), trim: hx(0x3a8ad8), win2: hx(0xa8e0ff), glow: hx(0x7ac8ff), pave: hx(0x7a7060), tall: 1.0, round: 1},
	"yamin":          {era: eWood, roof: rCurve, roof2: rTent, win: wRound, orn: oVines | oLantern | oBanners | oRunes, props: pTrees | pPots | pRocks, emblem: emTree, wall: hx(0x8a6a44), wall2: hx(0x5a4228), roofC: hx(0x5a7a3a), trim: hx(0xd8b070), win2: hx(0xffd890), glow: hx(0xffc060), pave: hx(0x6a5a3a), tall: 1.1, round: .8},
	"hellhost":       {era: eInfernal, roof: rSpire, roof2: rOnion, win: wArch, orn: oSpikes | oHorns | oBrazier | oRunes | oSkull, props: pBones | pRocks, emblem: emStar, wall: hx(0x5a2a2a), wall2: hx(0x3a1a1a), roofC: hx(0x2a1a1e), trim: hx(0xd84a2a), win2: hx(0xff6a2a), glow: hx(0xff4a1a), pave: hx(0x3a2a28), tall: 1.2},
	"fallenhet":      {era: eGothic, roof: rSpire, roof2: rSpire, win: wSlit, orn: oSpikes | oFins | oNeon | oHorns, props: pBones | pCones, emblem: emClaw, wall: hx(0x3a2a48), wall2: hx(0x241a30), roofC: hx(0x4a2a5a), trim: hx(0x6af0b0), win2: hx(0x8affc0), glow: hx(0x5affa0), pave: hx(0x2e2834), tall: 1.25},
	"hetebozan":      {era: eCrystal, roof: rSpire, roof2: rDome, win: wRound, orn: oFins | oCrystals | oRings | oRunes, props: pTrees | pCones, emblem: emMoon, wall: hx(0xeef0ea), wall2: hx(0xb8c8c0), roofC: hx(0x2a8a8a), trim: hx(0xd8c060), win2: hx(0x8affe8), glow: hx(0x6af0d8), pave: hx(0xa8b0a8), tall: 1.2, round: .8},
	"automata":       {era: eNecro, roof: rPyramid, roof2: rStep, win: wBand, orn: oObelisk | oNeon | oRibs | oRings, props: pRocks | pCones, emblem: emEye, wall: hx(0x2a2e30), wall2: hx(0x1a1c1e), roofC: hx(0x3a4044), trim: hx(0x6ad86a), win2: hx(0x6aff6a), glow: hx(0x4aff5a), pave: hx(0x2e3234), tall: 1.0},
	"kabilafleet":    {era: eOrganic, roof: rSpire, roof2: rBlob, win: wRound, orn: oSpikes | oVines | oHorns | oRibs, props: pBones | pRocks, emblem: emClaw, wall: hx(0x5a3a6a), wall2: hx(0x3a2448), roofC: hx(0x8a5a9a), trim: hx(0xe8c0a0), win2: hx(0xff9ad8), glow: hx(0xff6ac0), pave: hx(0x3a2a3a), tall: 1.0, round: 1},
	"pactguard":      {era: eSF, roof: rDome, roof2: rFlat, win: wBand, orn: oFins | oDish | oAntenna | oStripes, props: pVehicle | pCones | pTanks, emblem: emCircle, wall: hx(0xd8c8a0), wall2: hx(0xa8986e), roofC: hx(0x8a7a5a), trim: hx(0x3a7ad8), win2: hx(0x8ad8ff), glow: hx(0x5ab8ff), pave: hx(0x8a8270), tall: .9, round: .8},
	"kdaux":          {era: eInfernal, roof: rSpire, roof2: rGable, win: wSlit, orn: oSpikes | oSkull | oBrazier | oButtress | oBanners, props: pBones | pBarrels, emblem: emStar, wall: hx(0x3a3434), wall2: hx(0x241e1e), roofC: hx(0x5a1a1a), trim: hx(0xc89a3a), win2: hx(0xff5a2a), glow: hx(0xff3a1a), pave: hx(0x3a3230), tall: 1.15},
	"fva_infernal":   {era: eInfernal, roof: rSpire, roof2: rOnion, win: wSlit, orn: oSpikes | oHorns | oRunes | oCrystals | oBrazier, props: pRocks | pBones, emblem: emEye, wall: hx(0x3a3a2a), wall2: hx(0x24241a), roofC: hx(0x2a3a1a), trim: hx(0x7ad83a), win2: hx(0x9aff4a), glow: hx(0x7aff2a), pave: hx(0x3a3a2e), tall: 1.15},
	"fva_nightwood":  {era: eWood, roof: rCurve, roof2: rSpire, win: wRound, orn: oVines | oLantern | oRunes | oCrystals, props: pTrees | pRocks, emblem: emMoon, wall: hx(0x5a4a6a), wall2: hx(0x3a2e48), roofC: hx(0x3a5a8a), trim: hx(0xa8c8e8), win2: hx(0xb0d8ff), glow: hx(0x8ac0ff), pave: hx(0x4a4a5a), tall: 1.15, round: .9},
	"fva_warlords":   {era: eBone, roof: rStep, roof2: rSpire, win: wSlit, orn: oSkull | oSpikes | oRunes | oObelisk, props: pBones | pRocks, emblem: emSkull, wall: hx(0x6a6670), wall2: hx(0x46424c), roofC: hx(0x3a3048), trim: hx(0x9a6ad8), win2: hx(0xb88aff), glow: hx(0x9a6aff), pave: hx(0x4a4650), tall: 1.0},
	// setting changed 8 (Seonhwan and Orius keep their inherited bases plus the feature layer)
	"amberhivers": {era: eHive, roof: rDome, roof2: rPyramid, win: wNone, orn: oPods | oRibs, props: pRocks | pCones | pTanks, emblem: emHex, wall: hx(0xc8862a), wall2: hx(0xe8d090), roofC: hx(0x5a3e22), trim: hx(0x3a2a1a), win2: hx(0xffb030), glow: hx(0xffa020), pave: hx(0x8a6a40), tall: 1.1},
	"sn_council":  {era: eMegalith, roof: rStep, roof2: rFlat, win: wSlit, orn: oPipes | oRunes | oButtress | oObelisk, props: pTanks | pRocks | pBarrels, emblem: emGear, wall: hx(0x8a8478), wall2: hx(0x6a645a), roofC: hx(0x5a5048), trim: hx(0xc89a40), win2: hx(0x7ad8ff), glow: hx(0x5ac8ff), pave: hx(0x7a7468), tall: 1.0},
	"kakaruku":    {era: eTribal, roof: rTent, roof2: rCurve, win: wRound, orn: oBones | oTotemFlag | oLantern | oVines, props: pBones | pPots | pTrees, emblem: emClaw, wall: hx(0x9a7a4a), wall2: hx(0x6a5030), roofC: hx(0xc8a85a), trim: hx(0x3aa88a), win2: hx(0xffd890), glow: hx(0xffc060), pave: hx(0x8a7a50), tall: .95, round: .6},
	"fhb_giants":  {era: eSnow, roof: rTent, roof2: rGable, win: wNone, orn: oBones | oRunes | oBanners | oBrazier, props: pBones | pRocks | pBarrels, emblem: emWing, wall: hx(0x7a5a3a), wall2: hx(0x8a8e94), roofC: hx(0xb8a890), trim: hx(0x9ac8e8), win2: hx(0xffc070), glow: hx(0xffa040), pave: hx(0xe8ecf0), tall: 1.05},
	"fwc_talons":  {era: eIndustrial, roof: rGable, roof2: rSaw, win: wArch, orn: oPipes | oBanners | oStacks | oProp | oButtress, props: pBarrels | pCrates | pTanks, emblem: emClaw, wall: hx(0x9a4a34), wall2: hx(0x6a3424), roofC: hx(0x4a4a50), trim: hx(0xc89a40), win2: hx(0xffd080), glow: hx(0xffb040), pave: hx(0x6a645a), tall: 1.0},
	"fhb_halfmen": {era: eCottage, roof: rHip, roof2: rHip, win: wGrid, orn: oVines | oLantern | oBanners, props: pBarrels | pPots | pTrees, emblem: emGear, wall: hx(0xb8b0a0), wall2: hx(0x8a8478), roofC: hx(0x5a7a34), trim: hx(0xc8803a), win2: hx(0xffd890), glow: hx(0xffc060), pave: hx(0x8a8060), tall: .8},
	// Cold War pair: concrete, radar, sandbags (allies: blue-grey and roundel; soviets: beige, rust and star)
	"cw_allies":  {era: eIndustrial, roof: rFlat, roof2: rCurve, win: wGrid, orn: oAntenna | oDish | oStripes | oBanners, props: pSandbag | pVehicle | pCrates | pBarrels, emblem: emShield, wall: hx(0x8a949a), wall2: hx(0x5e686e), roofC: hx(0x4a5a48), trim: hx(0x2a5aa8), win2: hx(0xffe8b0), glow: hx(0xffd080), pave: hx(0x6a6e70), tall: .95},
	"cw_soviets": {era: eIndustrial, roof: rGable, roof2: rFlat, win: wSlit, orn: oAntenna | oDish | oPipes | oBanners | oObelisk, props: pSandbag | pTanks | pVehicle | pBarrels, emblem: emStar, wall: hx(0xb0a68e), wall2: hx(0x7a705e), roofC: hx(0x7a3a2a), trim: hx(0xc8282a), win2: hx(0xffd890), glow: hx(0xffb050), pave: hx(0x7a746a), tall: 1.05},
	// web-game city illustration trio: bright, clean, toy-like silhouettes
	"capasia": {era: eClassic, roof: rDome, roof2: rHip, win: wArch, orn: oColumns | oBanners | oLantern | oStatue | oVines, props: pTrees | pPots | pLamps, emblem: emShield, wall: hx(0xf0ead8), wall2: hx(0xc8bc98), roofC: hx(0x2a8a7a), trim: hx(0xe8b840), win2: hx(0xfff0c0), glow: hx(0x7ae0d0), pave: hx(0xd8c8a0), tall: 1.0, round: .7},
	"velokia": {era: eIndustrial, roof: rPyramid, roof2: rSaw, win: wSlit, orn: oSpikes | oPipes | oRibs | oStripes | oBrazier, props: pTanks | pBarrels | pCrates | pVehicle, emblem: emHex, wall: hx(0x3a3a3e), wall2: hx(0x24242a), roofC: hx(0x1e1e22), trim: hx(0xe86a20), win2: hx(0xff8a3a), glow: hx(0xff6a1a), pave: hx(0x4a4846), tall: 1.15},
	"eva":     {era: eClassic, roof: rStep, roof2: rDome, win: wGrid, orn: oColumns | oObelisk | oStatue | oBanners | oRibs, props: pLamps | pTrees | pPots, emblem: emSun, wall: hx(0xe0c890), wall2: hx(0xb09a64), roofC: hx(0x5a3a8a), trim: hx(0xf0c040), win2: hx(0xfff0b0), glow: hx(0xffe070), pave: hx(0xc8b48a), tall: 1.2},
	// Last Knights SF pair: heraldic banners and battlements on armoured SF blocks
	"columbia": {era: eSF, roof: rSpire, roof2: rFlat, win: wSlit, orn: oBanners | oCrenel | oFins | oAntenna | oRibs, props: pVehicle | pLamps | pCrates, emblem: emShield, wall: hx(0xe8eaee), wall2: hx(0xa8b0bc), roofC: hx(0x1e2e5a), trim: hx(0xd8b048), win2: hx(0x9ad8ff), glow: hx(0x6ac0ff), pave: hx(0x8a9098), tall: 1.15},
	"iloin":    {era: eSF, roof: rStep, roof2: rFlat, win: wBand, orn: oBanners | oCrenel | oDish | oRibs | oStripes, props: pVehicle | pSandbag | pCrates | pCones, emblem: emCrown, wall: hx(0x7a8278), wall2: hx(0x50584e), roofC: hx(0x5a5a3a), trim: hx(0xe8c020), win2: hx(0xd8f0a0), glow: hx(0xb8f060), pave: hx(0x5a5e58), tall: 1.05},
	// Pan-Asian League: cyberpunk Joseon with a giant robot hangar
	"cw_panasia": {era: eCyber, roof: rCurve, roof2: rFlat, win: wBand, orn: oNeon | oAntenna | oDish | oLantern | oStripes, props: pVehicle | pLamps | pCones | pCrates, emblem: emTriad, wall: hx(0x5a5e66), wall2: hx(0x3a3e46), roofC: hx(0x2a3038), trim: hx(0xe83a8a), win2: hx(0x5af0ff), glow: hx(0x3ae8ff), pave: hx(0x3e4248), tall: 1.15},
}

// oBones / oTotemFlag are aliases kept readable in the table.
const (
	oBones     = oSkull
	oTotemFlag = oBanners
)

type bg struct {
	bKit
	st   *bStyle
	k    BKind
	seed uint32
	age  int
	z0   float64
}

func (g *bg) rnd() float64 {
	g.seed = g.seed*1664525 + 1013904223
	return float64(g.seed>>8) / float64(1<<24)
}

func (g *bg) tech() bool {
	switch g.st.era {
	case eSF, eIndustrial, eOrganic, eCrystal, eNecro, eCyber, eClassic, eHive:
		return true
	}
	return false
}

// publicGrammarBuilding draws the faction-grammar model when the faction has a style.
func publicGrammarBuilding(m *Mesh, k BKind, c *SFBCtx) bool {
	if c.F == nil {
		return false
	}
	st := bStyles[c.F.Key]
	if st == nil {
		return false
	}
	m.ZBuf = true
	h := uint32(2166136261)
	for _, ch := range c.F.Key {
		h = (h ^ uint32(ch)) * 16777619
	}
	p := bPal{pave: st.pave, pave2: st.pave.Scale(.82), wall: st.wall, wall2: st.wall2, roof: st.roofC, roof2: st.roofC.Scale(.8), trim: st.trim, win: st.win2, dark: st.wall2.Scale(.5), wood: hx(0x6a4a30), pc: c.PC}
	g := &bg{bKit: bKit{m: m, p: p, c: c}, st: st, k: k, seed: h ^ uint32(k)*2654435761, age: c.Age}
	switch k {
	case BTownCenter, BCastle, BWonder, BKrepost:
		g.keep()
	case BTower, BBombard, BDefInf, BDefVeh, BDefAir:
		g.tower()
	case BFarm, BPasture, BFishTrap:
		g.field()
	case BLumber, BMining, BMill:
		g.depot()
	case BStable, BSiege, BBlacksmith, BAirbase, BDock, BSpecB, BPowerGen, BShieldGen, BRANuclear, BRAVacuum:
		g.works()
	case BWall, BPalisade:
		g.wallSeg(5, false)
	case BGate, BPalGate:
		g.gateSeg(0, false)
	default:
		g.hall()
	}
	s := c.S
	if s <= 0 {
		s = 1
	}
	bFaceMats(m, st)
	m.Transform(func(v V3) V3 { return v3(-v.X, -v.Y, v.Z).Mul(s * 1.02).Add(v3(s/2, s/2, 0)) })
	return true
}

// ---------------------------------------------------------------- pieces

func (g *bg) ground(r float64) {
	b := &g.bKit
	b.plaza(r, 6+int(g.rnd()*4))
	m := g.m
	m.dtBegin(2, DtFacet)
	// decals: emblem inlay and paths
	switch g.st.era {
	case eSF, eCyber, eIndustrial, eNecro:
		for i := 0; i < 6; i++ {
			t := -r + .06 + float64(i)*(2*r-.12)/5
			m.Groove(v3(t, -r+.03, .042), v3(t+.03, -r+.03, .042), v3(0, 0, 1), .012, g.st.trim)
			m.Groove(v3(-r+.03, t, .042), v3(-r+.03, t+.03, .042), v3(0, 0, 1), .012, g.st.trim)
		}
	case eOrganic:
		for i := 0; i < 7; i++ {
			a := g.rnd() * 6.28
			d := r * (.6 + .3*g.rnd())
			dtBlobAt(m, v3(d*math.Cos(a), d*math.Sin(a), .04), .04, .03, .012, 6, g.st.wall2)
		}
	}
}

// face windows by style on the four faces of a box
func (g *bg) facade(x0, y0, x1, y1, z0, z1 float64) {
	b := &g.bKit
	w, d, h := x1-x0, y1-y0, z1-z0
	nz := int(math.Max(1, math.Round(h/.11)))
	nx := int(math.Max(1, math.Round(w/.075)))
	ny := int(math.Max(1, math.Round(d/.075)))
	m := g.m
	switch g.st.win {
	case wGrid:
		b.windows(x0, y0, x1, y1, z0+.02, z1-.02, nx, ny, nz, .03, h/float64(nz)*.45, false)
	case wArch:
		b.windows(x0, y0, x1, y1, z0+.02, z1-.03, nx, ny, nz, .028, h/float64(nz)*.42, true)
	case wSlit:
		b.windows(x0, y0, x1, y1, z0+.02, z1-.02, nx+1, ny+1, nz, .012, h/float64(nz)*.6, false)
	case wRound:
		m.dtBegin(2, DtArmor)
		for j := 0; j < nz; j++ {
			z := z0 + h*(float64(j)+.55)/float64(nz)
			for i := 0; i < nx; i++ {
				x := x0 + w*(float64(i)+.5)/float64(nx)
				m.Stud(v3(x, y0-.001, z), v3(0, -1, 0), .016, .006, g.st.trim)
				m.GlowDot(g.st.win2, v3(x, y0-.008, z), .01)
				m.Stud(v3(x, y1+.001, z), v3(0, 1, 0), .016, .006, g.st.trim)
			}
			for i := 0; i < ny; i++ {
				y := y0 + d*(float64(i)+.5)/float64(ny)
				m.Stud(v3(x0-.001, y, z), v3(-1, 0, 0), .016, .006, g.st.trim)
				m.GlowDot(g.st.win2, v3(x0-.008, y, z), .01)
				m.Stud(v3(x1+.001, y, z), v3(1, 0, 0), .016, .006, g.st.trim)
			}
		}
	case wBand:
		m.dtBegin(2, DtArmor)
		for j := 0; j < nz; j++ {
			z := z0 + h*(float64(j)+.4)/float64(nz)
			hh := h / float64(nz) * .28
			e := .003
			m.Glow(g.st.win2, v3(x0+.01, y0-e, z), v3(x1-.01, y0-e, z), v3(x1-.01, y0-e, z+hh), v3(x0+.01, y0-e, z+hh))
			m.Glow(g.st.win2, v3(x0-e, y1-.01, z), v3(x0-e, y0+.01, z), v3(x0-e, y0+.01, z+hh), v3(x0-e, y1-.01, z+hh))
			m.Glow(g.st.win2, v3(x1-.01, y1+e, z), v3(x0+.01, y1+e, z), v3(x0+.01, y1+e, z+hh), v3(x1-.01, y1+e, z+hh))
			m.Glow(g.st.win2, v3(x1+e, y0+.01, z), v3(x1+e, y1-.01, z), v3(x1+e, y1-.01, z+hh), v3(x1+e, y0+.01, z+hh))
			// mullions
			for i := 1; i < nx; i++ {
				x := x0 + w*float64(i)/float64(nx)
				m.Box(x-.002, y0-.006, z, x+.002, y0-.002, z+hh, g.st.wall2, g.st.wall2)
			}
			for i := 1; i < ny; i++ {
				y := y0 + d*float64(i)/float64(ny)
				m.Box(x0-.006, y-.002, z, x0-.002, y+.002, z+hh, g.st.wall2, g.st.wall2)
			}
		}
	}
	// panel lines / courses
	m.dtBegin(2, DtArmor)
	for j := 1; j < nz; j++ {
		z := z0 + h*float64(j)/float64(nz) - .004
		m.Box(x0-.004, y0-.004, z, x1+.004, y1+.004, z+.006, g.st.wall2, g.st.wall2)
	}
}

func (g *bg) ornaments(x0, y0, x1, y1, z0, z1 float64) {
	m, st := g.m, g.st
	o := st.orn
	w, d := x1-x0, y1-y0
	m.dtBegin(2, DtArmor)
	if o&oRibs != 0 {
		n := int(w / .07)
		for i := 0; i <= n; i++ {
			x := x0 + w*float64(i)/float64(maxI(n, 1))
			m.Box(x-.006, y0-.01, z0, x+.006, y0, z1, st.wall2, st.wall2.Scale(1.1))
		}
		n = int(d / .07)
		for i := 0; i <= n; i++ {
			y := y0 + d*float64(i)/float64(maxI(n, 1))
			m.Box(x0-.01, y-.006, z0, x0, y+.006, z1, st.wall2, st.wall2.Scale(1.1))
		}
	}
	if o&oButtress != 0 {
		for _, x := range []float64{x0 + .03, (x0 + x1) / 2, x1 - .03} {
			m.Face(st.wall2, v3(x-.012, y0, z1*.8), v3(x+.012, y0, z1*.8), v3(x+.012, y0-.07, z0), v3(x-.012, y0-.07, z0))
			m.Face(st.wall2.Scale(.8), v3(x-.012, y0, z1*.8), v3(x-.012, y0-.07, z0), v3(x-.012, y0, z0))
			m.Face(st.wall2.Scale(.8), v3(x+.012, y0, z1*.8), v3(x+.012, y0, z0), v3(x+.012, y0-.07, z0))
		}
		for _, y := range []float64{y0 + .03, y1 - .03} {
			m.Face(st.wall2, v3(x0, y-.012, z1*.8), v3(x0, y+.012, z1*.8), v3(x0-.07, y+.012, z0), v3(x0-.07, y-.012, z0))
		}
	}
	if o&oColumns != 0 {
		n := maxI(3, int(w/.06))
		for i := 0; i < n; i++ {
			x := x0 + .02 + (w-.04)*float64(i)/float64(n-1)
			m.Lathe(x, y0-.05, z0, (z1-z0)*.8, [][2]float64{{0, .016}, {.06, .012}, {.94, .011}, {1, .016}}, 8, st.wall, true)
		}
		m.Box(x0-.01, y0-.07, z0+(z1-z0)*.8, x1+.01, y0, z0+(z1-z0)*.8+.03, st.trim, st.wall)
		m.Box(x0-.01, y0-.08, z0, x1+.01, y0, z0+.02, st.wall2, st.wall)
	}
	if o&oPipes != 0 {
		for i := 0; i < 3; i++ {
			y := y0 + d*(float64(i)+.5)/3
			m.Rod(v3(x1+.012, y, z0), v3(x1+.012, y, z1+.02), .008, .008, 6, st.trim.Mix(st.wall2, .5))
			m.Rod(v3(x1+.012, y, z1+.02), v3(x1-.03, y, z1+.04), .008, .008, 6, st.trim.Mix(st.wall2, .5))
		}
		m.Rod(v3(x0+.02, y0-.012, z0+.05), v3(x1-.02, y0-.012, z0+.05), .007, .007, 6, st.trim.Mix(st.wall2, .4))
	}
	if o&oStripes != 0 {
		for i := 0; i < int(w/.04); i++ {
			x := x0 + float64(i)*.04
			c := hx(0xe8c020)
			if i%2 == 1 {
				c = hx(0x202020)
			}
			m.Face(c, v3(x, y0-.002, z0+.02), v3(x+.04, y0-.002, z0+.02), v3(x+.04, y0-.002, z0+.045), v3(x, y0-.002, z0+.045))
		}
	}
	if o&oNeon != 0 {
		m.Glow(st.glow, v3(x0, y0-.004, z1-.03), v3(x1, y0-.004, z1-.03), v3(x1, y0-.004, z1-.02), v3(x0, y0-.004, z1-.02))
		m.Glow(st.glow, v3(x0-.004, y1, z1-.03), v3(x0-.004, y0, z1-.03), v3(x0-.004, y0, z1-.02), v3(x0-.004, y1, z1-.02))
		// vertical sign
		x := x0 + w*.8
		m.Box(x-.012, y0-.03, z0+(z1-z0)*.3, x+.012, y0-.01, z1, st.wall2, st.wall2)
		for j := 0; j < 4; j++ {
			z := z0 + (z1-z0)*(.35+.15*float64(j))
			m.Glow(st.trim, v3(x-.009, y0-.032, z), v3(x+.009, y0-.032, z), v3(x+.009, y0-.032, z+.05), v3(x-.009, y0-.032, z+.05))
		}
	}
	if o&oSpikes != 0 {
		for i := 0; i < 5; i++ {
			x := x0 + w*(float64(i)+.5)/5
			m.Cone(x, y0+.01, z1, .07+.03*g.rnd(), .012, 5, st.wall2)
			m.Cone(x, y1-.01, z1, .07+.03*g.rnd(), .012, 5, st.wall2)
		}
	}
	if o&oHorns != 0 {
		for _, sd := range []float64{-1, 1} {
			cx := (x0+x1)/2 + sd*w*.45
			pts := []V3{v3(cx, y0+d*.2, z1), v3(cx+sd*.04, y0+d*.15, z1+.06), v3(cx+sd*.05, y0+d*.25, z1+.12), v3(cx+sd*.02, y0+d*.4, z1+.16)}
			m.TubePath(pts, .018, .003, 6, hx(0xe8dcc0))
		}
	}
	if o&oCrenel != 0 {
		m.Crenel(x0, y0, x1, y1, z1, .02, st.wall)
	}
	if o&oRunes != 0 {
		for i := 0; i < 4; i++ {
			x := x0 + w*(float64(i)+.5)/4
			m.GlowDot(st.glow, v3(x, y0-.004, z0+(z1-z0)*.5), .008)
		}
	}
	if o&oVines != 0 {
		for i := 0; i < 4; i++ {
			x := x0 + w*g.rnd()
			pts := []V3{v3(x, y0-.006, z0), v3(x+.01, y0-.008, z0+(z1-z0)*.4), v3(x-.01, y0-.006, z0+(z1-z0)*.8)}
			m.TubePath(pts, .005, .003, 4, hx(0x4a7a3a))
			dtBlobAt(m, pts[2], .014, .008, .012, 5, hx(0x5a8a3a))
		}
	}
}

func maxI(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// roof by kind on a box top
func (g *bg) roofOn(x0, y0, x1, y1, z float64, rk bRoof) float64 {
	b, m, st := &g.bKit, g.m, g.st
	w, d := x1-x0, y1-y0
	cx, cy := (x0+x1)/2, (y0+y1)/2
	r := math.Min(w, d) / 2
	switch rk {
	case rFlat:
		m.dtBegin(2, DtArmor)
		m.Box(x0, y0, z, x1, y1, z+.012, st.wall2, st.roofC)
		m.Box(x0-.004, y0-.004, z+.012, x1+.004, y0+.008, z+.03, st.wall2, st.wall)
		m.Box(x0-.004, y1-.008, z+.012, x1+.004, y1+.004, z+.03, st.wall2, st.wall)
		m.Box(x0-.004, y0, z+.012, x0+.008, y1, z+.03, st.wall2, st.wall)
		m.Box(x1-.008, y0, z+.012, x1+.004, y1, z+.03, st.wall2, st.wall)
		// roof plant
		n := maxI(1, int(w*d/.02))
		for i := 0; i < n && i < 5; i++ {
			px, py := x0+.04+(w-.08)*g.rnd(), y0+.04+(d-.08)*g.rnd()
			m.BevelBox(axisFrame(v3(px, py, z+.03)), .018, .014, .016, .003, st.wall2.Scale(1.1), st.wall)
			m.Groove(v3(px-.014, py-.0145, z+.04), v3(px+.014, py-.0145, z+.04), v3(0, -1, 0), .004, st.wall2.Scale(.6))
		}
		return z + .03
	case rGable:
		if w >= d {
			b.gable(x0, y0, x1, y1, z, d*.45, .02, st.roofC, st.wall2, 6)
		} else {
			m.dtBegin(1, DtFacet)
			m.GableY(x0, y0, x1, y1, z, w*.45, .02, st.roofC, st.wall2)
		}
		return z + r*.9
	case rHip:
		b.hipRoof(x0, y0, x1, y1, z, r*.8, .025, st.roofC, 5)
		return z + r*.8
	case rCurve:
		if st.era == eAsian || st.era == eCyber {
			return g.giwa(x0, y0, x1, y1, z, r*.9)
		}
		m.dtBegin(1, DtFacet)
		m.CurvedHip(x0, y0, x1, y1, z, r*.9, .03, st.roofC)
		m.dtBegin(2, DtFacet)
		m.Rod(v3(cx-w*.3, cy, z+r*.9), v3(cx+w*.3, cy, z+r*.9), .01, .01, 6, st.roofC.Scale(.7))
		for _, sd := range []float64{-1, 1} {
			dtBlobAt(m, v3(cx+sd*w*.32, cy, z+r*.93), .014, .01, .02, 6, st.trim)
		}
		// eave brackets
		for i := 0; i < 6; i++ {
			x := x0 + w*(float64(i)+.5)/6
			m.Box(x-.005, y0-.03, z-.012, x+.005, y0, z, st.trim, st.trim)
			m.Box(x-.005, y1, z-.012, x+.005, y1+.03, z, st.trim, st.trim)
		}
		return z + r*.9
	case rDome:
		m.dtBegin(1, DtFacet)
		m.Box(cx-r*.9, cy-r*.9, z, cx+r*.9, cy+r*.9, z+.025, st.wall2, st.wall)
		m.Dome(cx, cy, z+.025, r*.85, r*.75, 16, st.roofC)
		m.dtBegin(2, DtFacet)
		m.Torus(v3(cx, cy, z+.03), v3(0, 0, 1), r*.86, .008, 16, 4, st.trim)
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			m.Rod(v3(cx+r*.84*math.Cos(a), cy+r*.84*math.Sin(a), z+.03), v3(cx+r*.3*math.Cos(a), cy+r*.3*math.Sin(a), z+r*.68), .004, .004, 4, st.trim)
		}
		dtBlobAt(m, v3(cx, cy, z+r*.8), .02, .02, .025, 6, st.trim)
		return z + r*.8
	case rPyramid:
		m.dtBegin(1, DtFacet)
		m.Pyramid(x0, y0, x1, y1, z, r*1.1, st.roofC)
		m.dtBegin(2, DtFacet)
		for i := 1; i < 4; i++ {
			t := float64(i) / 4
			ix, iy := w/2*(1-t), d/2*(1-t)
			zz := z + r*1.1*t + .002
			c := []V3{v3(cx-ix, cy-iy, zz), v3(cx+ix, cy-iy, zz), v3(cx+ix, cy+iy, zz), v3(cx-ix, cy+iy, zz)}
			for j := 0; j < 4; j++ {
				m.Rod(c[j], c[(j+1)%4], .004, .004, 4, st.trim)
			}
		}
		m.GlowDot(st.glow, v3(cx, cy, z+r*1.12), .015)
		return z + r*1.1
	case rSpire:
		m.dtBegin(1, DtFacet)
		m.Hip(x0, y0, x1, y1, z, r*.6, .015, .2, st.roofC)
		h := r * (2.2 + g.rnd())
		m.Lathe(cx, cy, z+r*.3, h, [][2]float64{{0, r * .32}, {.15, r * .26}, {.6, r * .1}, {1, 0}}, 8, st.roofC.Scale(.85), false)
		for _, p := range [][2]float64{{x0 + .02, y0 + .02}, {x1 - .02, y0 + .02}, {x0 + .02, y1 - .02}, {x1 - .02, y1 - .02}} {
			m.Lathe(p[0], p[1], z, r*.9, [][2]float64{{0, .018}, {.3, .014}, {1, 0}}, 6, st.roofC, false)
		}
		return z + r*.3 + h
	case rSaw:
		m.dtBegin(1, DtFacet)
		n := maxI(3, int(w/.08))
		for i := 0; i < n; i++ {
			xa := x0 + w*float64(i)/float64(n)
			xb := x0 + w*float64(i+1)/float64(n)
			m.Face(st.roofC, v3(xa, y0, z), v3(xb, y0, z+.06), v3(xb, y1, z+.06), v3(xa, y1, z))
			m.Glow(st.win2, v3(xb, y0, z), v3(xb, y1, z), v3(xb, y1, z+.06), v3(xb, y0, z+.06))
			m.Face(st.wall2, v3(xa, y0, z), v3(xb, y0, z), v3(xb, y0, z+.06))
		}
		return z + .06
	case rOnion:
		m.dtBegin(1, DtFacet)
		m.Box(x0, y0, z, x1, y1, z+.02, st.wall2, st.wall)
		m.Onion(cx, cy, z+.02, r*.75, r*1.4, 12, st.roofC)
		m.Rod(v3(cx, cy, z+r*1.4), v3(cx, cy, z+r*1.4+.06), .004, .002, 4, st.trim)
		return z + r*1.4
	case rTent:
		m.dtBegin(1, DtFacet)
		m.Lathe(cx, cy, z, r*1.2, [][2]float64{{0, r * 1.15}, {.3, r * .8}, {.85, r * .15}, {1, .01}}, 9, st.roofC, false)
		m.dtBegin(2, DtFacet)
		for i := 0; i < 9; i++ {
			a := float64(i) / 9 * 2 * math.Pi
			m.Rod(v3(cx+r*1.1*math.Cos(a), cy+r*1.1*math.Sin(a), z+.01), v3(cx+r*.05*math.Cos(a), cy+r*.05*math.Sin(a), z+r*1.3), .004, .003, 4, st.wall2)
		}
		return z + r*1.2
	case rBlob:
		m.dtBegin(1, DtFacet)
		dtBlobAt(m, v3(cx, cy, z+r*.2), r*.95, r*.9, r*.6, 12, st.roofC)
		m.dtBegin(2, DtFacet)
		for i := 0; i < 6; i++ {
			a := float64(i) / 6 * 2 * math.Pi
			dtBlobAt(m, v3(cx+r*.6*math.Cos(a), cy+r*.6*math.Sin(a), z+r*.55), r*.18, r*.18, r*.14, 7, st.glow.Mix(st.roofC, .4))
			phGlowLast(m, 30)
		}
		return z + r*.8
	case rStep:
		m.dtBegin(1, DtFacet)
		zz := z
		for i := 0; i < 3; i++ {
			s := 1 - float64(i)*.22
			m.BevelBox(axisFrame(v3(cx, cy, zz+.022)), w/2*s, d/2*s, .022, .004, st.wall2, st.roofC)
			m.Box(cx-w/2*s-.003, cy-d/2*s-.003, zz+.04, cx+w/2*s+.003, cy+d/2*s+.003, zz+.046, st.trim, st.trim)
			zz += .046
		}
		return zz
	}
	return z
}

// wing: one building volume with facade, ornaments and roof; returns top height.
func (g *bg) wing(x0, y0, x1, y1, h float64, rk bRoof) float64 {
	m, st := g.m, g.st
	h *= st.tall
	z0 := .04 + g.z0
	switch st.era {
	case eHive:
		return g.hiveWing(x0, y0, x1, y1, h, rk)
	case eSnow:
		return g.giantWing(x0, y0, x1, y1, h, rk)
	case eCottage:
		return g.cottageWing(x0, y0, x1, y1, h, rk)
	case eTribal:
		return g.jungleWing(x0, y0, x1, y1, h, rk)
	case eOrganic:
		cx, cy := (x0+x1)/2, (y0+y1)/2
		rx, ry := (x1-x0)/2, (y1-y0)/2
		m.dtBegin(1, DtFacet)
		dtBlobAt(m, v3(cx, cy, z0+h*.45), rx*1.05, ry*1.05, h*.55, 14, st.wall)
		m.dtBegin(2, DtFacet)
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			p0 := v3(cx+rx*1.0*math.Cos(a), cy+ry*1.0*math.Sin(a), z0)
			p1 := v3(cx+rx*.7*math.Cos(a), cy+ry*.7*math.Sin(a), z0+h*.85)
			m.TubePath([]V3{p0, lerp3(p0, p1, .5).Add(v3(math.Cos(a)*.02, math.Sin(a)*.02, 0)), p1}, .014, .006, 6, st.wall2)
		}
		for i := 0; i < 5; i++ {
			a := float64(i)/5*2*math.Pi + .4
			dtBlobAt(m, v3(cx+rx*.92*math.Cos(a), cy+ry*.92*math.Sin(a), z0+h*.5), .022, .022, .03, 6, st.win2)
			phGlowLast(m, 30)
		}
		g.ornaments(x0+rx*.3, y0+ry*.3, x1-rx*.3, y1-ry*.3, z0+h*.3, z0+h*.8)
		return g.roofOn(x0+rx*.2, y0+ry*.2, x1-rx*.2, y1-ry*.2, z0+h*.85, rk)
	case eCrystal:
		cx, cy := (x0+x1)/2, (y0+y1)/2
		r := math.Min(x1-x0, y1-y0) / 2
		m.dtBegin(1, DtArmor)
		m.Lathe(cx, cy, z0, h, [][2]float64{{0, r * 1.05}, {.1, r * .95}, {.85, r * .82}, {1, r * .9}}, 8, st.wall, true)
		m.dtBegin(2, DtArmor)
		for i := 0; i < 8; i++ {
			a := float64(i)/8*2*math.Pi + math.Pi/8
			m.Rod(v3(cx+r*.97*math.Cos(a), cy+r*.97*math.Sin(a), z0), v3(cx+r*.85*math.Cos(a), cy+r*.85*math.Sin(a), z0+h), .008, .008, 4, st.trim)
			m.Glow(st.win2, v3(cx+r*.96*math.Cos(a-.25), cy+r*.96*math.Sin(a-.25), z0+h*.35), v3(cx+r*.96*math.Cos(a+.25), cy+r*.96*math.Sin(a+.25), z0+h*.35),
				v3(cx+r*.88*math.Cos(a+.2), cy+r*.88*math.Sin(a+.2), z0+h*.75), v3(cx+r*.88*math.Cos(a-.2), cy+r*.88*math.Sin(a-.2), z0+h*.75))
		}
		m.Torus(v3(cx, cy, z0+h*.2), v3(0, 0, 1), r*.97, .01, 16, 4, st.trim)
		m.Torus(v3(cx, cy, z0+h), v3(0, 0, 1), r*.9, .012, 16, 4, st.trim)
		g.ornaments(cx-r*.6, cy-r*.6, cx+r*.6, cy+r*.6, z0, z0+h)
		return g.roofOn(cx-r*.8, cy-r*.8, cx+r*.8, cy+r*.8, z0+h, rk)
	}
	b := &g.bKit
	wall := st.wall
	if st.era == eSnow || st.era == eTribal {
		wall = st.wall
	}
	b.block(x0, y0, x1, y1, z0, z0+h, wall, st.trim)
	if st.era == eWood || st.era == eTribal || st.era == eSnow {
		// log or timber courses
		m.dtBegin(2, DtArmor)
		for z := z0 + .03; z < z0+h-.01; z += .03 {
			m.Rod(v3(x0-.004, y0-.004, z), v3(x1+.004, y0-.004, z), .007, .007, 5, st.wall2)
			m.Rod(v3(x0-.004, y0-.004, z), v3(x0-.004, y1+.004, z), .007, .007, 5, st.wall2)
			m.Rod(v3(x1+.004, y0-.004, z), v3(x1+.004, y1+.004, z), .007, .007, 5, st.wall2.Scale(.9))
			m.Rod(v3(x0-.004, y1+.004, z), v3(x1+.004, y1+.004, z), .007, .007, 5, st.wall2.Scale(.9))
		}
	}
	if st.era == eMegalith || st.era == eMeso {
		m.dtBegin(2, DtArmor)
		for z := z0 + .05; z < z0+h; z += .05 {
			for x := x0; x < x1-.02; x += .07 {
				m.Groove(v3(x+.035*float64(int((z-z0)/.05)%2), y0-.001, z-.025), v3(x+.035*float64(int((z-z0)/.05)%2), y0-.001, z+.025), v3(0, -1, 0), .004, st.wall2)
			}
			m.Groove(v3(x0, y0-.001, z), v3(x1, y0-.001, z), v3(0, -1, 0), .004, st.wall2)
			m.Groove(v3(x0-.001, y0, z), v3(x0-.001, y1, z), v3(-1, 0, 0), .004, st.wall2)
		}
	}
	g.facade(x0, y0, x1, y1, z0, z0+h)
	g.ornaments(x0, y0, x1, y1, z0, z0+h)
	g.steamDetails(x0, y0, x1, y1, z0, z0+h)
	// door on the front
	b.door((x0+x1)/2, y0, z0, math.Min(.08, (x1-x0)*.3), math.Min(.1, h*.45), v3(0, -1, 0))
	return g.roofOn(x0, y0, x1, y1, z0+h, rk)
}

// emblem: faction sign on a plate, normal n, radius r
func (g *bg) emblem(c, n V3, r float64) {
	m, st := g.m, g.st
	n = n.Norm()
	u := v3(-n.Y, n.X, 0)
	if u.Len() < .1 {
		u = v3(1, 0, 0)
	}
	u = u.Norm()
	v := n.Cross(u).Mul(-1)
	if v.Z < 0 {
		v = v.Mul(-1)
	}
	m.dtBegin(2, DtArmor)
	at := func(x, y float64) V3 { return c.Add(u.Mul(x * r)).Add(v.Mul(y * r)).Add(n.Mul(.004)) }
	// backing disc
	var disc []V3
	for i := 0; i < 12; i++ {
		a := float64(i) / 12 * 2 * math.Pi
		disc = append(disc, c.Add(u.Mul(math.Cos(a)*r*1.1)).Add(v.Mul(math.Sin(a)*r*1.1)).Add(n.Mul(.002)))
	}
	m.Face(st.wall2.Scale(.7), disc...)
	col, col2 := st.trim, c.Add(v3(0, 0, 0))
	_ = col2
	pc := g.c.PC
	switch st.emblem {
	case emStar:
		var pts []V3
		for i := 0; i < 10; i++ {
			a := float64(i)/10*2*math.Pi + math.Pi/2
			rr := 1.0
			if i%2 == 1 {
				rr = .42
			}
			pts = append(pts, at(rr*math.Cos(a), rr*math.Sin(a)))
		}
		m.Face(col, pts...)
	case emWing:
		for _, sd := range []float64{-1, 1} {
			m.Face(col, at(0, -.2), at(sd*1, .5), at(sd*.8, .1), at(sd*.6, .2), at(sd*.4, -.1))
		}
		m.Face(pc, at(-.15, -.6), at(.15, -.6), at(.15, .3), at(-.15, .3))
	case emEye:
		m.Face(col, at(-1, 0), at(-.5, .45), at(.5, .45), at(1, 0), at(.5, -.45), at(-.5, -.45))
		m.Glow(st.glow, at(-.25, 0), at(0, .25), at(.25, 0), at(0, -.25))
	case emHex, emGear:
		var pts []V3
		nn := 6
		if st.emblem == emGear {
			nn = 16
		}
		for i := 0; i < nn; i++ {
			a := float64(i) / float64(nn) * 2 * math.Pi
			rr := 1.0
			if st.emblem == emGear && i%2 == 1 {
				rr = .78
			}
			pts = append(pts, at(rr*math.Cos(a), rr*math.Sin(a)))
		}
		m.Face(col, pts...)
		m.Face(pc, at(-.3, -.3), at(.3, -.3), at(.3, .3), at(-.3, .3))
	case emSun:
		m.Face(col, at(-.45, 0), at(0, .45), at(.45, 0), at(0, -.45))
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			m.Face(col, at(.5*math.Cos(a-.15), .5*math.Sin(a-.15)), at(1.0*math.Cos(a), 1.0*math.Sin(a)), at(.5*math.Cos(a+.15), .5*math.Sin(a+.15)))
		}
	case emShield:
		m.Face(col, at(-.8, .8), at(.8, .8), at(.8, 0), at(0, -1), at(-.8, 0))
		m.Face(pc, at(-.15, .6), at(.15, .6), at(.15, -.6), at(-.15, -.6))
	case emClaw:
		for i := -1; i <= 1; i++ {
			x := float64(i) * .45
			m.Face(col, at(x-.12, .9), at(x+.05, .9), at(x+.18, -.9), at(x+.02, -.9))
		}
	case emDragon:
		var pts []V3
		for i := 0; i <= 10; i++ {
			t := float64(i) / 10
			pts = append(pts, at(-.9+1.8*t, .45*math.Sin(t*2*math.Pi)+.12))
		}
		for i := 10; i >= 0; i-- {
			t := float64(i) / 10
			pts = append(pts, at(-.9+1.8*t, .45*math.Sin(t*2*math.Pi)-.12))
		}
		m.Face(col, pts...)
		m.Glow(st.glow, at(.8, .1), at(.95, .2), at(.9, .0))
	case emSkull:
		m.Face(hx(0xe8e0d0), at(-.6, .1), at(-.5, .7), at(0, .9), at(.5, .7), at(.6, .1), at(.3, -.3), at(.3, -.7), at(-.3, -.7), at(-.3, -.3))
		m.Glow(st.glow, at(-.35, .15), at(-.1, .15), at(-.1, .4), at(-.35, .4))
		m.Glow(st.glow, at(.1, .15), at(.35, .15), at(.35, .4), at(.1, .4))
	case emCross:
		m.Face(col, at(-.2, 1), at(.2, 1), at(.2, -1), at(-.2, -1))
		m.Face(col, at(-.8, .4), at(.8, .4), at(.8, .05), at(-.8, .05))
	case emCrown:
		m.Face(col, at(-.8, -.5), at(.8, -.5), at(.8, .5), at(.45, .1), at(0, .8), at(-.45, .1), at(-.8, .5))
		m.Face(pc, at(-.8, -.5), at(.8, -.5), at(.8, -.3), at(-.8, -.3))
	case emTree:
		m.Face(col, at(-.1, -1), at(.1, -1), at(.1, 0), at(-.1, 0))
		m.Face(col, at(-.8, -.1), at(0, 1), at(.8, -.1))
	case emMoon:
		var pts []V3
		for i := 0; i <= 10; i++ {
			a := -math.Pi/2 + float64(i)/10*math.Pi
			pts = append(pts, at(math.Cos(a), math.Sin(a)))
		}
		for i := 10; i >= 0; i-- {
			a := -math.Pi/2 + float64(i)/10*math.Pi
			pts = append(pts, at(.45*math.Cos(a)+.2, .8*math.Sin(a)))
		}
		m.Face(col, pts...)
	case emTriad:
		for i := 0; i < 3; i++ {
			a := float64(i)/3*2*math.Pi + math.Pi/2
			cx, cy := .45*math.Cos(a), .45*math.Sin(a)
			m.Face(col, at(cx, cy+.4), at(cx+.35, cy-.2), at(cx-.35, cy-.2))
		}
		m.Glow(st.glow, at(-.12, -.07), at(.12, -.07), at(0, .14))
	default:
		var pts []V3
		for i := 0; i < 12; i++ {
			a := float64(i) / 12 * 2 * math.Pi
			pts = append(pts, at(.8*math.Cos(a), .8*math.Sin(a)))
		}
		m.Face(col, pts...)
		m.Face(pc, at(-.3, -.3), at(.3, -.3), at(.3, .3), at(-.3, .3))
	}
}

// prop scatter around the edge of the plaza
func (g *bg) props(r float64, n int) {
	b, m, st := &g.bKit, g.m, g.st
	spots := [][2]float64{{-r + .06, -r + .06}, {r - .1, -r + .06}, {-r + .06, r - .1}, {r - .1, r - .1}, {0, -r + .05}, {-r + .05, 0}, {r - .08, 0}, {-r * .5, -r + .05}, {r * .5, -r + .05}, {0, r - .07}}
	n += 3
	pr := st.props
	k := 0
	for i := 0; i < len(spots) && k < n; i++ {
		x, y := spots[i][0], spots[i][1]
		switch {
		case pr&pCrates != 0 && k%5 == 0:
			b.crates(x, y, 4)
		case pr&pBarrels != 0 && k%5 == 1:
			b.barrels(x, y, 3)
		case pr&pTanks != 0 && k%5 == 2:
			m.dtBegin(2, DtArmor)
			for j := 0; j < 2; j++ {
				px := x + .045*float64(j)
				m.Lathe(px, y, .04, .07, [][2]float64{{0, .02}, {.1, .022}, {.9, .022}, {1, .014}}, 10, st.wall2.Mix(st.trim, .2), true)
				m.Torus(v3(px, y, .07), v3(0, 0, 1), .0225, .003, 10, 3, st.trim)
			}
		case pr&pLamps != 0 && k%5 == 3:
			b.lamp(x, y)
			b.lamp(x+.05, y)
		case pr&pTrees != 0:
			m.dtBegin(2, DtFacet)
			m.Rod(v3(x, y, .04), v3(x, y, .1), .006, .005, 5, hx(0x5a4028))
			dtBlobAt(m, v3(x, y, .12), .035, .035, .04, 8, hx(0x4a7a3a).Mix(st.roofC, .15))
		case pr&pRocks != 0:
			m.dtBegin(2, DtFacet)
			for j := 0; j < 3; j++ {
				dtBlobAt(m, v3(x+.03*float64(j), y+.01*float64(j%2), .05), .02, .016, .014, 6, st.pave.Scale(.8))
			}
		case pr&pSandbag != 0:
			m.dtBegin(2, DtArmor)
			for j := 0; j < 5; j++ {
				dtBlobAt(m, v3(x+.022*float64(j), y, .05+.015*float64(j%2)), .014, .009, .008, 6, hx(0xa89a70))
			}
		case pr&pBones != 0:
			m.dtBegin(2, DtArmor)
			m.TubePath([]V3{v3(x, y, .04), v3(x+.02, y+.01, .1), v3(x+.05, y, .14)}, .008, .003, 5, hx(0xe8e0cc))
			m.TubePath([]V3{v3(x+.06, y, .04), v3(x+.04, y+.01, .1), v3(x+.01, y, .14)}, .008, .003, 5, hx(0xe8e0cc))
			dtBlobAt(m, v3(x+.03, y, .05), .016, .014, .012, 6, hx(0xe8e0cc))
		case pr&pPots != 0:
			m.dtBegin(2, DtArmor)
			for j := 0; j < 3; j++ {
				m.Lathe(x+.03*float64(j), y, .04, .04, [][2]float64{{0, .008}, {.4, .016}, {.85, .01}, {1, .012}}, 8, hx(0xb86a3a), true)
			}
		case pr&pCones != 0:
			m.dtBegin(2, DtArmor)
			for j := 0; j < 3; j++ {
				m.Cone(x+.025*float64(j), y, .04, .03, .008, 6, hx(0xe86a20))
			}
		case pr&pVehicle != 0:
			m.dtBegin(2, DtArmor)
			m.BevelBox(axisFrame(v3(x+.03, y, .06)), .04, .022, .016, .004, st.wall2, st.wall)
			m.BevelBox(axisFrame(v3(x+.045, y, .085)), .018, .018, .01, .003, st.wall2, st.trim)
			for _, sx := range []float64{-.025, .025} {
				for _, sy := range []float64{-.022, .022} {
					m.Wheel(Frame{v3(x+.03+sx, y+sy, .052), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, v3(0, 0, 0), .012, .006, 8, hx(0x2a2a2a), hx(0x6a6a6a))
				}
			}
		default:
			b.crates(x, y, 3)
		}
		k++
	}
	// lamp posts or braziers at the plaza corners
	for _, p := range [][2]float64{{-r + .02, -r + .02}, {r - .02, -r + .02}} {
		if st.orn&oBrazier != 0 {
			m.dtBegin(2, DtArmor)
			m.Lathe(p[0], p[1], .04, .07, [][2]float64{{0, .012}, {.6, .008}, {.8, .02}, {1, .022}}, 8, st.wall2, true)
			dtBlobAt(m, v3(p[0], p[1], .12), .014, .014, .02, 6, st.glow)
			phGlowLast(m, 50)
		} else if st.orn&oLantern != 0 {
			m.dtBegin(2, DtArmor)
			m.Rod(v3(p[0], p[1], .04), v3(p[0], p[1], .13), .004, .003, 5, st.wall2)
			dtBlobAt(m, v3(p[0], p[1], .14), .012, .012, .018, 6, st.win2)
			phGlowLast(m, 40)
		}
	}
}

func (g *bg) bannerPair(x, y, z, h float64) {
	if g.st.orn&oBanners == 0 {
		return
	}
	g.banner(x, y, z, h, g.c.PC)
	g.banner(x+.06, y, z, h, g.st.trim)
}

func (g *bg) antenna(x, y, z float64) {
	m, st := g.m, g.st
	m.dtBegin(2, DtArmor)
	if st.orn&oAntenna != 0 {
		h := .14 + .06*g.rnd()
		m.Rod(v3(x, y, z), v3(x, y, z+h), .005, .003, 5, st.wall2)
		for i := 1; i < 4; i++ {
			zz := z + h*float64(i)/4
			m.Rod(v3(x-.02, y, zz), v3(x+.02, y, zz), .002, .002, 4, st.wall2)
		}
		m.GlowDot(st.glow, v3(x, y, z+h), .006)
	}
	if st.orn&oDish != 0 {
		m.Rod(v3(x+.05, y, z), v3(x+.05, y, z+.05), .006, .006, 6, st.wall2)
		m.LatheAxis(v3(x+.05, y, z+.05), v3(.5, -.4, .75).Norm(), .025, [][2]float64{{0, .005}, {.5, .03}, {1, .045}}, 12, st.wall, false)
	}
	if st.orn&oObelisk != 0 {
		m.dtBegin(1, DtFacet)
		m.Prism(x-.04, y, z, .16, .018, 4, st.wall2)
		m.Pyramid(x-.055, y-.015, x-.025, y+.015, z+.16, .03, st.trim)
	}
	if st.orn&oCrystals != 0 {
		m.dtBegin(2, DtFacet)
		for i := 0; i < 3; i++ {
			a := float64(i) * 2.1
			m.Prism(x+.025*math.Cos(a), y+.025*math.Sin(a), z, .06+.03*float64(i), .012, 5, st.glow.Mix(st.wall, .3))
		}
	}
	if st.orn&oRings != 0 {
		m.dtBegin(2, DtArmor)
		m.Torus(v3(x, y-.06, z+.08), v3(0, 1, 0), .04, .005, 16, 4, st.trim)
		m.GlowDot(st.glow, v3(x, y-.06, z+.08), .012)
	}
	if st.orn&oStatue != 0 {
		m.dtBegin(2, DtArmor)
		px, py := x-.08, y-.02
		m.Box(px-.02, py-.02, z, px+.02, py+.02, z+.03, st.wall2, st.wall)
		m.Lathe(px, py, z+.03, .06, [][2]float64{{0, .012}, {.3, .015}, {.7, .01}, {.85, .006}, {1, .008}}, 8, st.trim, true)
		dtBlobAt(m, v3(px, py, z+.1), .009, .009, .011, 6, st.trim)
	}
}

// ---------------------------------------------------------------- programmes

// keep: town centre, fortress, wonder: big composed complex
func (g *bg) keep() {
	g.forecourt(-.465, 9)
	g.rail(-.48, -.48, .48, .48, .04)
	for y := -.3; y < .35; y += .15 {
		g.statuette(-.455, y, .04)
		g.statuette(.455, y, .04)
	}
	if g.c.F.Key == "cw_panasia" {
		g.palaceTower()
		return
	}
	switch g.st.era {
	case eSnow:
		g.longhall()
		return
	case eCottage:
		g.village()
		return
	case eTribal:
		g.jungleKeep()
		return
	case eHive:
		g.ringKeep()
		return
	case eAsian, eClassic, eWood:
		g.courtyard()
		return
	case eSF, eGothic, eInfernal, eNecro, eCyber:
		g.towerCluster()
		return
	case eOrganic, eCrystal:
		g.ringKeep()
		return
	case eMegalith, eMeso, eBone:
		g.stepped()
		return
	}
	g.campus()
}

func (g *bg) campus() {
	st := g.st
	g.ground(.48)
	big := g.k == BWonder || g.k == BCastle
	hMain := .42 + .06*float64(g.age)
	if big {
		hMain += .1
	}
	r2 := g.st.roof2
	top := g.wing(-.18, -.16, .18, .18, hMain, st.roof)
	// side wings
	g.wing(-.42, -.3, -.18, .1, hMain*.55, r2)
	g.wing(.18, -.3, .42, .1, hMain*.55, r2)
	g.wing(-.3, .18, .3, .42, hMain*.45, st.roof)
	// corner towers
	for _, p := range [][2]float64{{-.4, .36}, {.4, .36}} {
		if st.era == eOrganic || st.era == eCrystal {
			g.wing(p[0]-.06, p[1]-.06, p[0]+.06, p[1]+.06, hMain*.8, rSpire)
		} else {
			g.roundTower(p[0], p[1], .04, hMain*.75*st.tall, .055, st.wall, st.roofC, st.orn&oCrenel != 0 || st.era == eGothic, .08)
		}
	}
	g.emblem(v3(0, -.16-.01, .04+hMain*st.tall*.62), v3(0, -1, 0), .06)
	g.emblem(v3(-.19, 0, .04+hMain*st.tall*.62), v3(-1, 0, 0), .05)
	g.antenna(.08, .05, top)
	g.bannerPair(-.12, -.36, .04, .22)
	g.props(.46, 5)
	if big {
		// monument in the forecourt
		m := g.m
		m.dtBegin(1, DtArmor)
		m.Box(-.05, -.47, .04, .05, -.37, .07, st.wall2, st.wall)
		m.Lathe(0, -.42, .07, .14, [][2]float64{{0, .02}, {.7, .015}, {1, 0}}, 8, st.trim, false)
	}
	g.stairs(0, -.17, .1)
}

func (g *bg) stairs(x, y, w float64) {
	m, st := g.m, g.st
	m.dtBegin(2, DtArmor)
	for i := 0; i < 4; i++ {
		m.Box(x-w/2, y-.02*float64(i+1), .04, x+w/2, y-.02*float64(i), .04+.012*float64(4-i), st.pave.Scale(.9), st.pave)
	}
}

// hall: barracks and civic buildings — the kind decides the programme
func (g *bg) hall() {
	st := g.st
	g.ground(.47)
	m := g.m
	switch g.k {
	case BHouse:
		g.wing(-.3, -.22, .12, .2, .2, st.roof)
		g.wing(.12, -.1, .34, .2, .15, st.roof2)
		g.garden(-.36, .26, .3, .1)
	case BMarket, BCaravanserai, BFeitoria:
		g.wing(-.38, .1, .38, .38, .22, st.roof)
		for i := 0; i < 4; i++ {
			g.stall(-.33+float64(i)*.2, -.18)
		}
		g.emblem(v3(0, .09, .2), v3(0, -1, 0), .05)
	case BMonastery:
		g.wing(-.25, -.3, .25, .28, .28, st.roof)
		top := g.wing(-.08, .16, .08, .32, .52, rSpire)
		_ = top
		g.garden(-.42, -.42, .3, .1)
	case BUniversity:
		g.wing(-.38, -.28, .38, .1, .24, rFlat)
		g.roofOn(-.14, .1, .14, .38, .04, rDome)
		g.wing(-.14, .1, .14, .38, .2, rDome)
	case BTech:
		g.wing(-.3, -.3, .3, .3, .26, rFlat)
		g.antenna(-.15, -.1, .04+.26*st.tall+.03)
		g.antenna(.12, .15, .04+.26*st.tall+.03)
		m.dtBegin(2, DtArmor)
		m.LatheAxis(v3(.2, -.2, .04+.26*st.tall+.03), v3(.4, -.5, .8).Norm(), .04, [][2]float64{{0, .01}, {.5, .05}, {1, .07}}, 14, st.wall, false)
	case BNursery:
		g.wing(-.38, .12, .0, .38, .18, st.roof)
		g.pens(-.4, -.4, .4, .08)
	case BArchery:
		g.wing(-.36, .0, .36, .32, .26, st.roof)
		for i := 0; i < 3; i++ {
			g.target(-.25+float64(i)*.25, -.32)
		}
	case BSpecA:
		g.wing(-.34, -.3, .34, .3, .3, st.roof2)
		g.wing(-.12, -.12, .12, .12, .5, st.roof)
	default: // barracks
		g.barracks()
	}
	g.bannerPair(.28, -.4, .04, .2)
	g.forecourt(-.465, 7)
	if g.tech() {
		g.rail(-.47, -.47, .47, .47, .04)
	}
	g.emblem(v3(-.1, -.081, .04+.22*st.tall), v3(0, -1, 0), .045)
	g.props(.45, 4)
}

func (g *bg) garden(x, y, w, d float64) {
	m := g.m
	m.dtBegin(2, DtFacet)
	m.Box(x, y, .04, x+w, y+d, .05, hx(0x5a4030), hx(0x4a7a3a))
	for i := 0; i < 5; i++ {
		dtBlobAt(m, v3(x+.03+(w-.06)*float64(i)/4, y+d/2, .065), .018, .018, .02, 6, hx(0x5a9a44).Mix(g.st.roofC, .1))
	}
}

func (g *bg) stall(x, y float64) {
	m, st := g.m, g.st
	m.dtBegin(2, DtArmor)
	m.Box(x-.06, y-.05, .04, x+.06, y+.05, .08, st.wall2, hx(0x8a6a44))
	for _, sx := range []float64{-.055, .055} {
		for _, sy := range []float64{-.045, .045} {
			m.Rod(v3(x+sx, y+sy, .04), v3(x+sx, y+sy, .16), .004, .004, 4, st.wall2)
		}
	}
	col := g.c.PC
	if int(x*10)%2 == 0 {
		col = st.trim
	}
	m.Face(col, v3(x-.07, y-.07, .15), v3(x+.07, y-.07, .15), v3(x+.07, y+.05, .18), v3(x-.07, y+.05, .18))
	for i := 0; i < 3; i++ {
		dtBlobAt(m, v3(x-.03+.03*float64(i), y, .09), .012, .012, .01, 6, []RGB{hx(0xd84a3a), hx(0xe8c040), hx(0x6aa040)}[i])
	}
}

func (g *bg) pens(x0, y0, x1, y1 float64) {
	b, m := &g.bKit, g.m
	b.fence(x0, y0, x1, y0, 10, g.st.wall2)
	b.fence(x0, y0, x0, y1, 6, g.st.wall2)
	b.fence(x1, y0, x1, y1, 6, g.st.wall2)
	m.dtBegin(2, DtFacet)
	for i := 0; i < 5; i++ {
		x := x0 + .08 + (x1-x0-.16)*g.rnd()
		y := y0 + .05 + (y1-y0-.1)*g.rnd()
		dtBlobAt(m, v3(x, y, .07), .03, .016, .018, 7, hx(0xd8ccb0))
		dtBlobAt(m, v3(x+.03, y, .085), .012, .01, .012, 6, hx(0xc8bca0))
	}
	m.Box(x0+.02, y1-.06, .04, x0+.12, y1-.02, .07, hx(0x6a4a30), hx(0xd8c060))
}

func (g *bg) target(x, y float64) {
	m := g.m
	m.dtBegin(2, DtArmor)
	m.Rod(v3(x, y, .04), v3(x, y, .12), .004, .004, 4, hx(0x5a4028))
	m.LatheAxis(v3(x, y-.005, .14), v3(0, -1, 0), .01, [][2]float64{{0, .04}, {1, .04}}, 12, hx(0xe8e0c8), true)
	m.GlowDot(g.c.PC, v3(x, y-.017, .14), .012)
}

func (g *bg) yard(x, y, w float64) {
	m, st := g.m, g.st
	m.dtBegin(2, DtArmor)
	for i := 0; i < 3; i++ {
		px := x - w/2 + w*(float64(i)+.5)/3
		m.Rod(v3(px, y, .04), v3(px, y, .11), .005, .005, 5, st.wall2)
		m.Rod(v3(px-.03, y, .1), v3(px+.03, y, .1), .004, .004, 4, st.wall2)
		dtBlobAt(m, v3(px, y, .12), .01, .01, .012, 6, st.trim)
	}
}

// works: factories, docks, airfields, generators
func (g *bg) works() {
	st := g.st
	g.ground(.48)
	m := g.m
	switch g.k {
	case BAirbase:
		g.wing(-.42, .12, .1, .42, .22, rDome)
		g.runway(-.44, -.44, .44, .02)
		g.wing(.18, .14, .4, .4, .32, rFlat)
	case BDock:
		m.dtBegin(1, DtFacet)
		m.Box(-.48, -.48, 0, .48, -.12, .03, hx(0x2a5a7a), hx(0x3a7aa0))
		for i := 0; i < 3; i++ {
			x := -.36 + float64(i)*.3
			m.Box(x-.04, -.46, .03, x+.04, -.12, .05, st.wall2, hx(0x7a6a50))
		}
		g.wing(-.4, -.08, .4, .4, .24, st.roof2)
		g.crane(.3, -.2, .34)
	case BPowerGen, BRANuclear:
		for i, p := range [][2]float64{{-.2, .1}, {.15, .15}} {
			m.dtBegin(1, DtArmor)
			h := .3 + .05*float64(i)
			m.Lathe(p[0], p[1], .04, h*st.tall, [][2]float64{{0, .14}, {.5, .09}, {1, .11}}, 16, st.wall, false)
			m.dtBegin(2, DtArmor)
			m.Torus(v3(p[0], p[1], .04+h*st.tall), v3(0, 0, 1), .11, .008, 16, 4, st.trim)
			m.Glow(st.glow, v3(p[0]-.05, p[1]-.11, .1), v3(p[0]+.05, p[1]-.11, .1), v3(p[0]+.04, p[1]-.1, .14), v3(p[0]-.04, p[1]-.1, .14))
		}
		g.wing(-.38, -.42, .38, -.12, .16, rFlat)
	case BShieldGen, BRAVacuum:
		g.wing(-.3, -.3, .3, .3, .16, rFlat)
		m.dtBegin(1, DtFacet)
		m.Dome(0, 0, .04+.16*st.tall+.03, .22, .2, 18, st.glow.Mix(st.wall, .5))
		phGlowLast(m, 25)
		m.dtBegin(2, DtArmor)
		for i := 0; i < 4; i++ {
			a := float64(i)/4*2*math.Pi + math.Pi/4
			x, y := .38*math.Cos(a), .38*math.Sin(a)
			m.Lathe(x, y, .04, .26, [][2]float64{{0, .03}, {.8, .018}, {1, .03}}, 8, st.wall2, true)
			m.GlowDot(st.glow, v3(x, y, .31), .015)
		}
	case BBlacksmith:
		top := g.wing(-.34, -.1, .3, .32, .24, st.roof)
		g.chimney(.2, .2, top, .18)
		g.chimney(-.2, .2, top, .14)
		g.anvil(-.2, -.3)
		g.anvil(.05, -.3)
	case BStable:
		g.vehicleBay()
	case BSiege:
		g.heavyWorks()
	default: // special works
		top := g.wing(-.42, -.1, .42, .4, .32, st.roof2)
		if g.k == BSiege || g.k == BSpecB {
			g.wing(-.42, -.42, -.05, -.1, .22, st.roof)
		}
		g.hangarDoor(-.0, -.1, .3, .26)
		g.chimney(.32, .3, top, .2)
		g.crane(.32, -.3, .3)
		if st.era == eCyber && g.k == BSiege {
			g.robot(.22, -.28)
		}
	}
	g.emblem(v3(-.3, -.101, .04+.24*st.tall), v3(0, -1, 0), .045)
	g.props(.46, 4)
}

func (g *bg) runway(x0, y0, x1, w float64) {
	m, st := g.m, g.st
	m.dtBegin(2, DtFacet)
	m.Box(x0, y0, .04, x1, y0+.24, .046, hx(0x3a3c40), hx(0x4a4c50))
	for x := x0 + .04; x < x1-.04; x += .08 {
		m.Groove(v3(x, y0+.12, .047), v3(x+.04, y0+.12, .047), v3(0, 0, 1), .006, hx(0xe8e8e0))
	}
	for x := x0 + .02; x < x1; x += .06 {
		m.GlowDot(st.glow, v3(x, y0+.01, .05), .004)
		m.GlowDot(st.glow, v3(x, y0+.23, .05), .004)
	}
}

func (g *bg) hangarDoor(x, y, w, h float64) {
	m, st := g.m, g.st
	m.dtBegin(2, DtArmor)
	h *= st.tall
	m.Face(st.wall2.Scale(.6), v3(x-w/2, y-.003, .04), v3(x+w/2, y-.003, .04), v3(x+w/2, y-.003, .04+h), v3(x-w/2, y-.003, .04+h))
	n := 8
	for i := 1; i < n; i++ {
		z := .04 + h*float64(i)/float64(n)
		m.Box(x-w/2, y-.008, z-.003, x+w/2, y-.003, z+.003, st.wall2, st.wall2)
	}
	m.Box(x-w/2-.02, y-.02, .04, x-w/2, y, .04+h+.02, st.trim, st.trim)
	m.Box(x+w/2, y-.02, .04, x+w/2+.02, y, .04+h+.02, st.trim, st.trim)
	m.Box(x-w/2-.02, y-.02, .04+h, x+w/2+.02, y, .04+h+.025, st.trim, st.trim)
	for i := 0; i < 6; i++ {
		c := hx(0xe8c020)
		if i%2 == 1 {
			c = hx(0x202020)
		}
		xx := x - w/2 + w*float64(i)/6
		m.Face(c, v3(xx, y-.009, .04), v3(xx+w/6, y-.009, .04), v3(xx+w/6, y-.009, .055), v3(xx, y-.009, .055))
	}
}

func (g *bg) chimney(x, y, z, h float64) {
	m, st := g.m, g.st
	m.dtBegin(1, DtArmor)
	m.Lathe(x, y, z-.05, h+.05, [][2]float64{{0, .03}, {.85, .024}, {.9, .03}, {1, .028}}, 10, st.wall2.Mix(hx(0x8a4a34), .3), true)
	m.dtBegin(2, DtArmor)
	m.Torus(v3(x, y, z+h*.5), v3(0, 0, 1), .025, .004, 10, 3, st.trim)
	dtBlobAt(m, v3(x+.01, y, z+h+.03), .025, .022, .02, 7, hx(0x8a8a8a))
	dtBlobAt(m, v3(x+.03, y+.01, z+h+.06), .02, .018, .016, 7, hx(0x9a9a9a))
}

func (g *bg) crane(x, y, h float64) {
	m, st := g.m, g.st
	m.dtBegin(2, DtArmor)
	c := hx(0xd8a830)
	if st.era != eSF && st.era != eIndustrial && st.era != eCyber {
		c = hx(0x7a5a3a)
	}
	for i := 0; i < 4; i++ {
		ox, oy := []float64{-.015, .015, .015, -.015}[i], []float64{-.015, -.015, .015, .015}[i]
		m.Rod(v3(x+ox, y+oy, .04), v3(x+ox, y+oy, .04+h), .004, .004, 4, c)
	}
	for z := .08; z < h; z += .05 {
		m.Rod(v3(x-.015, y-.015, .04+z-.04), v3(x+.015, y+.015, .04+z), .002, .002, 3, c)
	}
	m.Rod(v3(x-.18, y, .04+h), v3(x+.06, y, .04+h), .006, .006, 4, c)
	m.Rod(v3(x-.15, y, .04+h), v3(x-.15, y, .04+h*.55), .002, .002, 3, hx(0x303030))
	m.Box(x-.17, y-.015, .04+h*.5, x-.13, y+.015, .04+h*.55, st.wall2, st.trim)
}

func (g *bg) anvil(x, y float64) {
	m := g.m
	m.dtBegin(2, DtArmor)
	m.Box(x-.02, y-.015, .04, x+.02, y+.015, .07, hx(0x5a4030), hx(0x6a5040))
	m.Box(x-.03, y-.012, .07, x+.03, y+.012, .085, hx(0x3a3a3e), hx(0x5a5a60))
	dtBlobAt(m, v3(x+.06, y, .06), .02, .02, .02, 6, g.st.glow)
	phGlowLast(m, 50)
}

// robot: giant robot in the hangar apron (Pan-Asian League)
func (g *bg) robot(x, y float64) {
	m, st := g.m, g.st
	m.dtBegin(1, DtArmor)
	body, dk := hx(0xd8dce0), hx(0x3a3e46)
	for _, sd := range []float64{-1, 1} {
		m.BevelBox(axisFrame(v3(x+sd*.03, y, .1)), .016, .02, .06, .004, dk, body)
		m.BevelBox(axisFrame(v3(x+sd*.03, y-.004, .045)), .02, .028, .01, .003, dk, dk)
		m.BevelBox(axisFrame(v3(x+sd*.075, y, .23)), .014, .016, .05, .004, dk, body)
		m.BevelBox(axisFrame(v3(x+sd*.075, y, .285)), .022, .022, .018, .004, st.trim, body)
	}
	m.BevelBox(axisFrame(v3(x, y, .22)), .055, .035, .06, .006, dk, body)
	m.BevelBox(axisFrame(v3(x, y-.01, .3)), .02, .02, .018, .004, dk, body)
	m.Glow(st.glow, v3(x-.014, y-.031, .302), v3(x+.014, y-.031, .302), v3(x+.014, y-.031, .31), v3(x-.014, y-.031, .31))
	m.Cone(x+.012, y-.01, .318, .04, .004, 4, st.trim)
	m.Cone(x-.012, y-.01, .318, .04, .004, 4, st.trim)
	// gantry
	m.dtBegin(2, DtArmor)
	for _, sd := range []float64{-1, 1} {
		m.Box(x+sd*.11-.01, y+.04, .04, x+sd*.11+.01, y+.06, .36, st.wall2, st.wall)
	}
	m.Box(x-.12, y+.04, .34, x+.12, y+.06, .36, st.wall2, st.trim)
	g.emblem(v3(x, y-.036, .23), v3(0, -1, 0), .022)
}

// depot: lumber, mining, mill — resource drop-off with its machinery
func (g *bg) depot() {
	st := g.st
	g.ground(.46)
	m := g.m
	switch g.k {
	case BLumber:
		g.wing(-.38, .06, .1, .38, .2, st.roof)
		m.dtBegin(2, DtArmor)
		for j := 0; j < 3; j++ {
			for i := 0; i < 4-j; i++ {
				y := -.32 + float64(i)*.045 + float64(j)*.022
				m.Rod(v3(-.05, y, .06+float64(j)*.04), v3(.35, y, .06+float64(j)*.04), .02, .02, 7, hx(0x8a6a44))
			}
		}
		m.Lathe(.25, .2, .04, .04, [][2]float64{{0, .05}, {1, .05}}, 12, hx(0x6a5030), true)
	case BMining:
		g.wing(-.38, .08, .05, .38, .22, rFlat)
		g.headframe(.25, .2)
		m.dtBegin(1, DtFacet)
		for i := 0; i < 3; i++ {
			dtBlobAt(m, v3(-.25+float64(i)*.15, -.28, .05), .07, .06, .05, 8, hx(0x7a7a80).Mix(st.glow, .15))
		}
		for i := 0; i < 6; i++ {
			m.Prism(-.3+.1*float64(i), -.18, .04, .05, .012, 5, st.glow)
			phGlowLast(m, 25)
		}
	default: // mill / granary
		g.wing(-.38, -.05, .02, .38, .2, st.roof)
		for i := 0; i < 3; i++ {
			x := .1 + float64(i)*.11
			m.dtBegin(1, DtArmor)
			m.Lathe(x, .2, .04, .3*st.tall, [][2]float64{{0, .05}, {.85, .05}, {1, .01}}, 12, st.wall.Mix(st.trim, .15), true)
			m.dtBegin(2, DtArmor)
			m.Torus(v3(x, .2, .14), v3(0, 0, 1), .051, .003, 12, 3, st.trim)
			m.Torus(v3(x, .2, .24), v3(0, 0, 1), .051, .003, 12, 3, st.trim)
		}
		m.dtBegin(2, DtArmor)
		for i := 0; i < 5; i++ {
			dtBlobAt(m, v3(-.3+float64(i)*.07, -.3, .06), .03, .025, .022, 6, hx(0xd8b860))
		}
	}
	g.emblem(v3(-.2, -.051, .16), v3(0, -1, 0), .04)
	g.props(.44, 3)
}

func (g *bg) headframe(x, y float64) {
	m, st := g.m, g.st
	m.dtBegin(2, DtArmor)
	c := st.wall2.Mix(st.trim, .3)
	for _, p := range [][2]float64{{-.06, -.06}, {.06, -.06}, {.06, .06}, {-.06, .06}} {
		m.Rod(v3(x+p[0], y+p[1], .04), v3(x+p[0]*.3, y+p[1]*.3, .36), .006, .005, 4, c)
	}
	for z := .1; z < .34; z += .06 {
		s := 1 - (z-.04)/.32*.7
		q := []V3{v3(x-.06*s, y-.06*s, z), v3(x+.06*s, y-.06*s, z), v3(x+.06*s, y+.06*s, z), v3(x-.06*s, y+.06*s, z)}
		for i := 0; i < 4; i++ {
			m.Rod(q[i], q[(i+1)%4], .003, .003, 3, c)
		}
	}
	m.Torus(v3(x, y, .38), v3(1, 0, 0), .035, .006, 14, 4, st.trim)
}

// field: farm plots with crop rows, a shed and irrigation
func (g *bg) field() {
	switch g.st.era {
	case eHive:
		g.hexFarm()
		return
	case eAsian:
		g.paddy()
		return
	case eSF, eCyber, eCrystal, eNecro:
		g.hydro()
		return
	case eOrganic, eTribal:
		g.roundField()
		return
	}
	g.rows()
}

func (g *bg) rows() {
	st := g.st
	m := g.m
	m.dtBegin(1, DtFacet)
	m.BevelBox(axisFrame(v3(0, 0, .02)), .48, .48, .02, .006, hx(0x5a4630), hx(0x6a5434))
	m.dtBegin(2, DtFacet)
	crop := hx(0x6aa040).Mix(st.roofC, .12)
	if st.era == eOrganic {
		crop = st.wall.Mix(st.glow, .25)
	}
	if st.era == eSnow {
		crop = hx(0x8aa070)
	}
	for i := 0; i < 8; i++ {
		y := -.4 + float64(i)*.1
		m.Box(-.42, y, .04, .14, y+.06, .055, hx(0x4a3a24), crop.Scale(.9+.1*float64(i%2)))
		for x := -.4; x < .12; x += .03 {
			if st.era == eOrganic {
				dtBlobAt(m, v3(x+.02, y+.03, .07), .016, .016, .02, 6, crop)
			} else {
				m.Cone(x+.02, y+.018, .055, .035, .011, 4, crop.Scale(1.1))
				m.Cone(x+.035, y+.042, .055, .03, .01, 4, crop)
			}
		}
	}
	g.wing(.2, .1, .44, .42, .16, st.roof)
	if g.tech() {
		m.dtBegin(2, DtArmor)
		m.Rod(v3(-.44, .4, .1), v3(.14, .4, .1), .006, .006, 6, st.wall2)
		for x := -.4; x < .14; x += .08 {
			m.Rod(v3(x, .4, .04), v3(x, .4, .1), .004, .004, 4, st.wall2)
			m.GlowDot(st.glow, v3(x, .4, .09), .005)
		}
		m.Lathe(.32, -.25, .04, .2, [][2]float64{{0, .05}, {.9, .05}, {1, .02}}, 12, st.wall, true)
	} else {
		g.fence(-.46, -.46, .16, -.46, 12, st.wall2)
		g.fence(.16, -.46, .16, .44, 12, st.wall2)
		m.dtBegin(2, DtFacet)
		for i := 0; i < 4; i++ {
			dtBlobAt(m, v3(.28+.05*float64(i%2), -.3+.07*float64(i), .07), .03, .03, .028, 7, hx(0xd8c060))
		}
	}
	g.emblem(v3(.3, .099, .14), v3(0, -1, 0), .035)
	g.farmExtras()
	if st.era == eCottage {
		g.windmill(.38, -.3, .28)
	}
}

// tower: defence towers by kind
func (g *bg) tower() {
	st := g.st
	m := g.m
	g.ground(.3)
	h := .5 + .05*float64(g.age)
	switch st.era {
	case eAsian, eCyber:
		g.pagoda(h)
	case eTribal, eWood:
		g.stiltTower(h)
	case eMegalith, eBone, eMeso, eSnow:
		g.obeliskTower(h)
	case eOrganic, eCrystal, eHive:
		top := g.wing(-.14, -.14, .14, .14, h, st.roof)
		g.turretHead(0, 0, top)
	default:
		m.dtBegin(1, DtArmor)
		r := .13
		n := 12
		if st.era == eSF || st.era == eNecro || st.era == eCyber || st.era == eIndustrial {
			n = 8
		}
		m.Lathe(0, 0, .04, h*st.tall, [][2]float64{{0, r * 1.25}, {.1, r}, {.85, r * .9}, {.92, r * 1.15}, {1, r * 1.15}}, n, st.wall, true)
		m.dtBegin(2, DtArmor)
		for j := 1; j < 4; j++ {
			m.Torus(v3(0, 0, .04+h*st.tall*float64(j)/4), v3(0, 0, 1), r*.97, .007, n, 4, st.wall2)
		}
		for i := 0; i < n; i++ {
			a := float64(i)/float64(n)*2*math.Pi + .3
			for j := 0; j < 2; j++ {
				z := .04 + h*st.tall*(.35+.3*float64(j))
				p := v3(r*.93*math.Cos(a), r*.93*math.Sin(a), z)
				t := v3(-math.Sin(a), math.Cos(a), 0).Mul(.012)
				m.Glow(st.win2, p.Sub(t), p.Add(t), p.Add(t).Add(v3(0, 0, .04)), p.Sub(t).Add(v3(0, 0, .04)))
			}
		}
		g.ornaments(-r*.7, -r*.7, r*.7, r*.7, .04, .04+h*st.tall)
		top := .04 + h*st.tall
		// balcony with brackets
		m.dtBegin(2, DtArmor)
		zb := .04 + h*st.tall*.62
		m.Lathe(0, 0, zb, .012, [][2]float64{{0, r * 1.25}, {1, r * 1.25}}, n, st.wall2, true)
		for i := 0; i < n; i++ {
			a := float64(i) / float64(n) * 2 * math.Pi
			m.Rod(v3(r*.95*math.Cos(a), r*.95*math.Sin(a), zb-.04), v3(r*1.2*math.Cos(a), r*1.2*math.Sin(a), zb), .004, .004, 3, st.wall2)
			m.Rod(v3(r*1.22*math.Cos(a), r*1.22*math.Sin(a), zb+.012), v3(r*1.22*math.Cos(a), r*1.22*math.Sin(a), zb+.04), .003, .003, 3, st.trim)
		}
		m.Torus(v3(0, 0, zb+.04), v3(0, 0, 1), r*1.22, .004, n, 3, st.trim)
		if st.era == eGothic || st.era == eClassic || st.era == eWood || st.era == eSnow || st.era == eAsian || st.era == eMegalith || st.era == eInfernal || st.era == eBone {
			m.Crenel(-r*1.1, -r*1.1, r*1.1, r*1.1, top, .025, st.wall)
		}
		g.turretHead(0, 0, top)
	}
	g.emblem(v3(0, -.135, .04+h*st.tall*.5), v3(0, -1, 0), .035)
	g.towerBase()
	for _, c := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		g.statuette(c[0]*.2, c[1]*.2, .04)
	}
	if g.tech() {
		g.antenna(.1, .1, .04+h*st.tall*.62)
	}
	g.props(.28, 2)
}

func (g *bg) turretHead(x, y, z float64) {
	m, st := g.m, g.st
	m.dtBegin(1, DtArmor)
	switch g.k {
	case BDefAir:
		m.Cylinder(x, y, z, .04, .07, 10, st.wall2)
		for _, sd := range []float64{-1, 1} {
			m.Rod(v3(x+sd*.03, y, z+.07), v3(x+sd*.03+.02, y-.12, z+.18), .009, .007, 6, st.wall2)
			m.Rod(v3(x+sd*.05, y, z+.07), v3(x+sd*.05+.02, y-.12, z+.18), .009, .007, 6, st.wall2)
		}
		m.BevelBox(axisFrame(v3(x, y, z+.07)), .06, .04, .03, .006, st.wall, st.trim)
	case BDefVeh:
		m.Cylinder(x, y, z, .03, .08, 10, st.wall2)
		m.BevelBox(axisFrame(v3(x, y, z+.06)), .065, .055, .032, .008, st.wall, st.wall2)
		m.Rod(v3(x, y-.05, z+.065), v3(x, y-.2, z+.07), .014, .012, 8, st.wall2)
		m.Rod(v3(x, y-.19, z+.07), v3(x, y-.22, z+.07), .018, .018, 8, st.trim)
	case BBombard:
		m.Cylinder(x, y, z, .04, .09, 10, st.wall2)
		m.LatheAxis(v3(x, y, z+.08), v3(0, -.8, .6).Norm(), .2, [][2]float64{{0, .04}, {.2, .035}, {.9, .028}, {1, .034}}, 10, hx(0x4a4a50), true)
	default:
		if g.tech() {
			m.Cylinder(x, y, z, .03, .07, 10, st.wall2)
			m.BevelBox(axisFrame(v3(x, y, z+.055)), .05, .045, .025, .006, st.wall, st.trim)
			for _, sd := range []float64{-1, 1} {
				m.Rod(v3(x+sd*.02, y-.04, z+.06), v3(x+sd*.02, y-.15, z+.06), .007, .006, 6, st.wall2)
			}
			m.GlowDot(st.glow, v3(x, y-.046, z+.065), .01)
		} else {
			// roofed lookout with a brazier
			for _, p := range [][2]float64{{-.09, -.09}, {.09, -.09}, {.09, .09}, {-.09, .09}} {
				m.Rod(v3(x+p[0], y+p[1], z), v3(x+p[0], y+p[1], z+.1), .008, .008, 5, st.wall2)
			}
			g.roofOn(x-.11, y-.11, x+.11, y+.11, z+.1, g.st.roof)
			dtBlobAt(m, v3(x, y, z+.03), .02, .02, .025, 6, st.glow)
			phGlowLast(m, 50)
		}
	}
}

// ---------------------------------------------------------------- walls

func (g *bg) wallSeg(mask int, fort bool) {
	m, st := g.m, g.st
	h := .22 * st.tall
	if fort {
		h *= 1.3
	}
	seg := func(dx, dy float64) {
		x1, y1 := dx*.5, dy*.5
		w := .09
		ox, oy := -dy*w, dx*w
		x0, y0 := 0.0, 0.0
		if g.wallRun(x1, y1, ox, oy, h) {
			return
		}
		m.dtBegin(1, DtArmor)
		pts := []V3{v3(x0+ox, y0+oy, .0), v3(x1+ox, y1+oy, .0), v3(x1-ox, y1-oy, .0), v3(x0-ox, y0-oy, .0)}
		top := func(p V3) V3 { return p.Add(v3(0, 0, h)) }
		m.Face(st.wall, pts[0], pts[1], top(pts[1]), top(pts[0]))
		m.Face(st.wall, pts[2], pts[3], top(pts[3]), top(pts[2]))
		m.Face(st.wall.Scale(1.05), top(pts[0]), top(pts[1]), top(pts[2]), top(pts[3]))
		m.dtBegin(2, DtArmor)
		n := 8
		for i := 0; i < n; i++ {
			t0, t1 := (float64(i)+.15)/float64(n), (float64(i)+.6)/float64(n)
			for _, sd := range []float64{1, -1} {
				a := v3(x1*t0+ox*sd, y1*t0+oy*sd, h)
				b := v3(x1*t1+ox*sd, y1*t1+oy*sd, h)
				switch st.era {
				case eSF, eCyber, eNecro, eCrystal:
					m.Glow(st.glow, a.Add(v3(0, 0, -.06)), b.Add(v3(0, 0, -.06)), b.Add(v3(0, 0, -.05)), a.Add(v3(0, 0, -.05)))
				case eOrganic:
					dtBlobAt(m, a.Add(v3(0, 0, .005)), .02, .02, .02, 6, st.wall2)
				default:
					inw := v3(-ox*sd, -oy*sd, 0).Norm().Mul(.03)
					c := lerp3(a, b, .5).Add(inw.Mul(.5))
					m.OBox(c.Add(v3(0, 0, .018)), b.Sub(a).Norm(), a.Sub(b).Len()/2, .015, .018, st.wall.Scale(.9), st.wall.Scale(1.05))
					// pilaster below each merlon
					p := lerp3(a, b, .5)
					m.OBox(v3(p.X, p.Y, h*.45), b.Sub(a).Norm(), .012, .014, h*.45, st.wall2, st.wall)
				}
			}
			// courses
			for _, sd := range []float64{1, -1} {
				z := h * (float64(i%3) + 1) / 4
				a := v3(x1*float64(i)/float64(n)+ox*sd*1.01, y1*float64(i)/float64(n)+oy*sd*1.01, z)
				b := v3(x1*float64(i+1)/float64(n)+ox*sd*1.01, y1*float64(i+1)/float64(n)+oy*sd*1.01, z)
				m.Groove(a, b, v3(ox*sd, oy*sd, 0), .004, st.wall2)
			}
		}
		m.dtBegin(2, DtArmor)
		dir := v3(dx, dy, 0)
		for i := 0; i < 4; i++ {
			t := (float64(i) + .5) / 4
			for _, sd := range []float64{1, -1} {
				c := v3(x1*t+ox*sd*1.005, y1*t+oy*sd*1.005, h*.6)
				m.Face(st.wall2.Scale(.4), c.Add(dir.Mul(-.006)), c.Add(dir.Mul(.006)), c.Add(dir.Mul(.006)).Add(v3(0, 0, .04)), c.Add(dir.Mul(-.006)).Add(v3(0, 0, .04)))
			}
		}
		m.OBox(v3(x1/2, y1/2, .018), dir, .25, w*1.18, .018, st.wall2, st.wall2.Scale(1.1))
		for i := 1; i <= 2; i++ {
			t := float64(i) / 2.5
			for _, sd := range []float64{1, -1} {
				m.OBox(v3(x1*t+ox*sd*1.12, y1*t+oy*sd*1.12, h*.35), dir, .018, .015, h*.35, st.wall2, st.wall)
			}
		}
		if st.orn&oSpikes != 0 || st.orn&oHorns != 0 {
			for i := 0; i < 3; i++ {
				t := (float64(i) + .5) / 3
				m.Cone(x1*t, y1*t, h, .05, .01, 5, st.wall2)
			}
		}
	}
	dirs := [][2]float64{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	any := false
	for i, d := range dirs {
		if mask&(1<<i) != 0 {
			seg(d[0], d[1])
			any = true
		}
	}
	if !any {
		seg(1, 0)
		seg(-1, 0)
	}
	// post
	m.dtBegin(1, DtArmor)
	m.BevelBox(axisFrame(v3(0, 0, h*.55)), .11, .11, h*.55, .01, st.wall2, st.wall)
	m.dtBegin(2, DtArmor)
	m.BevelBox(axisFrame(v3(0, 0, h*1.1+.012)), .125, .125, .012, .004, st.trim, st.trim)
	if st.orn&oBanners != 0 {
		g.banner(0, -.11, h*1.1, .12, g.c.PC)
	} else {
		m.GlowDot(st.glow, v3(0, 0, h*1.1+.03), .015)
	}
	g.emblem(v3(0, -.115, h*.6), v3(0, -1, 0), .04)
}

func (g *bg) gateSeg(axis int, open bool) {
	m, st := g.m, g.st
	h := .3 * st.tall
	for _, sd := range []float64{-1, 1} {
		x := sd * .36
		m.dtBegin(1, DtArmor)
		m.BevelBox(axisFrame(v3(x, 0, h*.5+.02)), .11, .13, h*.5+.02, .01, st.wall2, st.wall)
		g.facade(x-.11, -.13, x+.11, .13, .04, h)
		g.roofOn(x-.12, -.14, x+.12, .14, h+.04, st.roof2)
		g.emblem(v3(x, -.135, h*.6), v3(0, -1, 0), .035)
	}
	m.dtBegin(1, DtArmor)
	m.Box(-.26, -.09, h*.75, .26, .09, h+.04, st.wall2, st.wall)
	g.ornaments(-.25, -.09, .25, .09, h*.75, h+.04)
	m.dtBegin(2, DtArmor)
	door := st.wall2.Scale(.6)
	if g.tech() {
		door = st.wall2.Scale(.8)
	}
	if !open {
		m.Box(-.24, -.02, .02, .24, .02, h*.75, door, door)
		for i := 0; i < 6; i++ {
			x := -.22 + .088*float64(i)
			m.Box(x-.004, -.026, .03, x+.004, -.02, h*.73, st.trim, st.trim)
		}
	}
	g.bannerPair(-.28, -.15, h+.04, .14)
	if axis == 1 {
		m.Transform(func(v V3) V3 { return v3(-v.Y, v.X, v.Z) })
	}
}

// publicGrammarWall / Gate: walls and gates of the grammar factions
func publicGrammarWall(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
	return publicGrammarSeg(f, pc, func(g *bg) { g.wallSeg(mask, fort) })
}

func publicGrammarGate(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
	return publicGrammarSeg(f, pc, func(g *bg) { g.gateSeg(axis, open) })
}

func publicGrammarSeg(f *SFFaction, pc RGB, draw func(g *bg)) *Mesh {
	if f == nil || bStyles[f.Key] == nil {
		return nil
	}
	st := bStyles[f.Key]
	m := NewMesh()
	m.Edges = true
	m.SetMat(MatMetal)
	m.ZBuf = true
	c := sfBCtx(f, BWall, pc, 3, 0)
	p := bPal{pave: st.pave, pave2: st.pave.Scale(.82), wall: st.wall, wall2: st.wall2, roof: st.roofC, roof2: st.roofC.Scale(.8), trim: st.trim, win: st.win2, dark: st.wall2.Scale(.5), wood: hx(0x6a4a30), pc: pc}
	g := &bg{bKit: bKit{m: m, p: p, c: c}, st: st, k: BWall, seed: 7, age: 3}
	draw(g)
	bFaceMats(m, st)
	m.Transform(func(v V3) V3 { return v3(.5-v.X, .5-v.Y, v.Z) })
	return m
}
