package main

func init() {
	for _, key := range []string{"fva_valentine", "fva_tribes", "fva_warlords", "fva_nightwood", "fva_infernal"} {
		sfAddUnits(key, func(f *SFFaction) {

		})
	}
}
