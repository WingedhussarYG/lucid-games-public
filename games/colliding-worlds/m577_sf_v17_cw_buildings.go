package main

func init() {
	sfAddUnits("cw_allies", func(f *SFFaction) {
		f.BldDesc[BCastle] = ""
	})
	sfAddUnits("cw_vampires", func(f *SFFaction) {
		f.BldDesc[BCastle] = ""
	})
	sfAddUnits("cw_soviets", func(f *SFFaction) {
		f.BldName[BRANuclear], f.BldName[BRAVacuum] = "핵 원자로", "진공 붕괴 장치"
		f.BldDesc[BRANuclear] = ""
		f.BldDesc[BRAVacuum] = ""
		f.BldDesc[BHouse] = ""
		f.BldDesc[BSpecB] = ""
		f.BldDesc[BCastle] = ""
		f.BldDesc[BSpecA] = ""
		f.BldDesc[BMonastery] = ""
		f.BldDesc[BAirbase] = ""
		f.BldDesc[BStable] = ""
		f.BldReq[BRANuclear], f.BldReq[BRAVacuum] = BUniversity, BUniversity
	})

}
