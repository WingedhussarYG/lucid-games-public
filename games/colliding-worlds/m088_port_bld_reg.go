package main

var pvHDBld = map[string]func(m *Mesh, k BKind, c *SFBCtx) bool{}
var pvHDWall = map[string]func(f *SFFaction, pc RGB, mask int, fort bool) *Mesh{}
var pvHDGate = map[string]func(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh{}
var pvStyleMesh = map[string]func(m *Mesh, k BKind, c *SFBCtx) bool{}
var pvBldMesh = map[string]func(m *Mesh, k BKind, c *SFBCtx) bool{}

func pvBldMeshOf(f *SFFaction) func(m *Mesh, k BKind, c *SFBCtx) bool {
	if f == nil {
		return nil
	}
	return pvBldMesh[f.Key]
}

var pvPorted = map[string]bool{"barbarians": true, "bronzex": true, "capasia": true, "columbia": true, "cw_allies": true, "cw_panasia": true, "cw_soviets": true, "eltha": true, "eva": true, "fhb_cults": true, "fhb_deep": true, "fhb_horned": true, "fhb_orius": true, "fhb_romulia": true, "fhb_sect": true, "fhb_seonhwan": true, "fhb_silien": true, "fhb_wasteland": true, "fva_tribes": true, "fva_valentine": true, "fwc_atlantica": true, "fwc_aurelian": true, "fwc_cavern": true, "fwc_iron": true, "fwc_north": true, "fwc_transylvania": true, "fwc_veinguard": true, "guard": true, "iloin": true, "ironcohort": true, "krasia": true, "obsidianguild": true, "reconcorps": true, "remnant": true, "resistance": true, "sn_league": true, "sn_rebels": true, "velokia": true}

func pvRegister() {
	pvInitBM()
	pvInit011()
	pvInit016()
	pvInit019()
	pvInit020()
	pvInit029()
	pvInit030()
	pvInit031()
	pvInit040()
	pvInit052()
	pvInit064()
	pvInit066()
	pvInit072()
	pvInit076()
	pvInit077()
	pvInit078()
	pvInit079()
	pvInit080()
	pvInit081()
	pvInit084()
	pvInit088()
	pvInit093()
	pvInit094()
	pvInit096()
	pvInit097()
	pvInit098()
	pvInit101()
	pvInit102()
	pvInit110()
	pvInit117()
	pvInit120()
	pvInit136()
	pvInit151()
	pvInit152()
	pvInit157()
	pvInit175()
	pvInit176()
	pvInit178()
	pvInit179()
	pvInit203()
	pvInit206()
	pvInit209()
	pvInit251()
	pvInit252()
	pvInit253()
	pvInit261()
	pvInit278()
	pvInit282()
	pvInit300()
	pvInit301()
	pvInit304()
	pvInit305()
	pvInit306()
	pvInit311()
	pvInit312()
	pvInit336()
	pvInit341()
	pvInit345()
	pvInit350()
	pvInit353()
	pvInit359()
	pvInit377()
	pvInit379()
	pvInit426()
	pvInit437()
	pvInit445()
	pvInit447()
	pvInit449()
	pvTables01()
	pvInit425()
}
