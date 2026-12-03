package main

var sfMap27SeaDisplay = map[string]float64{
	"sn_bt_fisher":               1.3908987,
	"sn_bt_transport":            1.3355110,
	"sn_fed_fisher":              1.3909705,
	"sn_fed_transport":           1.3354585,
	"sn_nz_fisher":               1.3911875,
	"sn_nz_transport":            1.3353677,
	"fwc_transylvania_transport": 1.3216746,
	"fwc_veinguard_transport":    1.3216746,
	"fwc_aurelian_transport":     1.3216746,
	"fwc_talons_transport":       1.3216746,
	"irk_ark":                    1.3978114,
	"irk_fisher":                 1.3041968,
	"sofi_kobelo":                2.0567797,
	"sofi_fisher":                2.0867149,
	"cwv_fisher":                 1.3402770,
	"fhb_horned_fisher":          1.4332449,
	"fhb_horned_transport":       1.3903785,
	"fhb_sect_fisher":            1.4127642,
	"fhb_sect_transport":         1.2956767,
	"fhb_cults_fisher":           1.6738032,
}

func sfMap27ShipDisplayMul(su *SFUnit) float64 {
	if su != nil && (su.Role == RFisher || su.Role == RTransport) {
		if factor, ok := sfMap27SeaDisplay[su.Key]; ok {
			return factor
		}
	}
	return 1
}
