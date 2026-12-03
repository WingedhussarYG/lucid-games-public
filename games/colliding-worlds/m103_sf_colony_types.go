package main

const colonySide = 32
const colonyLegacySide = 20
const colonyPad = (colonySide - colonyLegacySide) / 2

const (
	cbEmpty = iota
	cbRoad
	cbHome
	cbFarm
	cbMine
	cbFactory
	cbMarket
	cbPower
	cbWater
	cbClinic
	cbSchool
	cbPolice
	cbPark
	cbWarehouse
	cbSpaceport
	cbResearch
	cbBarracks
	cbDefense
	cbTransit
	cbRecycle
	cbMegaTower
	cbArcology
	cbFusion
	cbWorldFair
	cbOrbitalLift

	cbPart
	cbSpaceCenter
	cbHyperGate
	cbRingPort
	cbMonFaction
	cbMonTomb
	cbMonTree
	cbMonPalace
	cbMonLibrary
	cbMonColossus
	cbMonLighthouse
	cbHarbor
	cbCount
)

type ColonyTile struct {
	Kind   int     `json:",omitempty"`
	Level  int     `json:",omitempty"`
	Work   float64 `json:",omitempty"`
	Damage float64 `json:",omitempty"`
	Anchor int     `json:",omitempty"`
}

type ColonyExchange struct {
	In, Out                                [4]float64
	CommuteIn, CommuteOut, MigrIn, MigrOut float64
	Gate                                   []float64
}

type ColonyCity struct {
	Size                                                         int
	Tiles                                                        []ColonyTile
	Terrain                                                      []uint8
	Revision                                                     int
	Population, Happiness, Pollution, Traffic                    float64
	Food, Ore, Alloys, Goods, Science                            float64
	Power, PowerNeed, Water, WaterNeed, Jobs, Services, Capacity float64
	Income, Expense, Army, Fleet                                 float64
	TaxIncome, BusinessIncome                                    float64
	Connected                                                    []bool          `json:"-"`
	Exch                                                         *ColonyExchange `json:",omitempty"`
	Caravan                                                      *r24tLog        `json:",omitempty"`
	gates                                                        []r24cGate
	gatesReady                                                   bool
}

type ColonyFaction struct {
	Treasury, Science, LastIncome, LastExpense float64
	Tech                                       [3]int
	Policy                                     int
	Relations                                  []int
}

type ColonyProject struct {
	Kind, Owner, Stage int
	Progress           float64
}

type ColonyWorld struct {
	Version  int
	Factions []ColonyFaction
	FreePlay bool
	ready    bool
	wide     r24cWideCache
}

type ColonyBuildDef struct {
	Kind         int
	Name, Desc   string
	Cost, Upkeep float64
	Model        BKind
	Unlock       int
}
