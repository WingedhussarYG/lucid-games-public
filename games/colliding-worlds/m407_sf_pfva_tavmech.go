package main

func digeMechReg(f *SFFaction) {

}

func init() {
	for _, k := range digeFactions5 {
		sfAddUnitsLast(k, digeMechReg)
	}
}

var digeFactions5 = []string{"fva_valentine", "fva_tribes", "fva_warlords", "fva_nightwood", "fva_infernal"}
