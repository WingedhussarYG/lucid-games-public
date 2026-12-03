package main

const stvKey = "starvein"

func stvSyncAlt() {
	starkingcit, av := sfCheatUnits["starkingcit"], sfCheatUnits[stvKey]
	if starkingcit != nil && av != nil && starkingcit.U != nil && av.U != nil {
		av.U.Alt = starkingcit.U.Alt
	}
}
