package main

const (
	flgWNone = iota
	flgWSword
	flgWElfSword
	flgWGreatSword
	flgWAxe
	flgWAxe2
	flgWHammer
	flgWMattock
	flgWPick
	flgWTool
	flgWHandAxe
	flgWSpear
	flgWSpearW
	flgWPike
	flgWElfPike
	flgWBow
	flgWElfBow
	flgWStaff
	flgWBanner
	flgWStone
	flgWDualAxe
	flgWDualKnif
)

const (
	flgENone = iota
	flgETree
	flgEStar
	flgESun
	flgEHorse
	flgELeaf
	flgERune
	flgESwan
)

func flgIsFigure(shape string) bool {
	switch shape {
	case "goldmarch_sword", "tower_pike", "tosepi_pike", "goldmarch_bow", "ranger", "tobotis", "altarin", "mavren", "zefemo", "gubera", "tibovo", "ghost", "hillkin", "hillkin_bow",
		"worker", "dwarf_worker", "healer", "banner", "merisan", "elf_sword", "elf_bow", "elf_pike", "gloomwood", "defaka", "divero", "vellian", "teraref", "zizave", "elenvar", "amarion",
		"dwarf_axe", "dwarf_pike", "dwarf_throw", "dwarf_royal", "bavuvo", "defato", "durven", "tizu", "vale_bow", "brand",
		"transylv_sword", "transylv_pike", "transylv_bow", "transylv_king", "fufuba", "babivo", "vobelep":
		return true
	}
	return false
}
