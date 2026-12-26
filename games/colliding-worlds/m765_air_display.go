package main

import "math"

// This multiplier applies to the final visual model, never to the simulation,
// weapon origins, production rules or collision/selection radius.
func airDisplay41(u *SFUnit) float64 {
	if u == nil || u.U == nil || u.f == nil || u.f.Key == "amberhivers" {
		return 1
	}
	if u.f == sfCheatFac {
		if publicSummonSpan(u) > 0 {
			return 1 // sized by its row in publicSummons
		}
		if u.Role == RCapital && u.U.SFH >= 10 {
			return .60
		}
		return .70
	}
	if !u.U.Fly {
		return 1
	}
	if productionLimited(nil, u.ID) {
		return .60
	}
	if u.Age >= 3 || u.Role == RCapital || u.Role == RSuper {
		return .70
	}
	return 1
}

// capitalScale44: flagships that the general rule would draw smaller than their own faction's
// fighters. The factor is for the undrawn model; spans in tiles, before and after.
var capitalScale44 = map[string]float64{
	"sac_eon_orb":          1.122, // automata 2.62 → 4.20
	"mut_zogu":             1.295, // blightform 2.81 → 5.20
	"cfw_fekazaf":          1.644, // columbia 2.15 → 5.90
	"cfw_frigate":          1.466, // columbia 2.39 → 5.00
	"kabu_giga_air":        1.507, // cw_panasia 2.31 → 5.80
	"elt_arch_angel":       0.924, // eltha 2.27 → 3.50
	"hxf_conviction":       1.790, // exilefleet 2.28 → 6.80
	"hxf_frostwight":       1.406, // exilefleet 2.59 → 5.20
	"hxf_cruiser":          1.495, // exilefleet 2.72 → 5.80
	"fhb_halfmen_ironclad": 2.846, // fhb_halfmen 0.69 → 2.80
	"gvn_fasipat":          1.013, // gavin 3.59 → 5.20
	"het_vampire":          0.876, // hetebozan 2.88 → 3.60
	"iloin_mizuzi":         0.921, // iloin 3.06 → 4.70
	"irk_squall":           0.973, // irkein 2.81 → 3.90
	"irk_nigufut_squall":   0.998, // irkein 2.81 → 4.00
	"irk_sanemev":          0.714, // irkein 3.53 → 4.20
	"kvg_mecha_lamabi":     1.096, // kabilavanguard 3.00 → 4.70
	"kvg_firozan":          1.142, // kabilavanguard 3.00 → 4.90
	"subu_fituzam":         1.009, // leonard 2.59 → 4.35
	"subu_sovereign":       0.997, // leonard 3.02 → 4.30
	"subu_bc":              0.924, // leonard 3.10 → 4.10
	"subu_pride":           0.929, // leonard 3.39 → 4.50
	"subu_vibo":            0.734, // leonard 3.92 → 4.80
	"subu_nivotav":         0.680, // leonard 4.94 → 5.60
	"pactguard_manta":      0.999, // pactguard 2.73 → 3.90
	"sn_bt_pobugo_ma":      0.881, // sn_council 3.10 → 3.90
	"has_zogu":             1.202, // synod 2.89 → 5.80
	"has_lize":             0.974, // synod 3.38 → 4.70
}

// Softly compress extreme outliers while retaining the silhouette of each class.
func fleetScale41(u *SFUnit) float64 {
	ratio := airDisplay41(u)
	if ratio != 1 && capitalScale44[u.Key] > 0 {
		return capitalScale44[u.Key]
	}
	if ratio == 1 || u.U.SFH <= 0 {
		return ratio
	}
	ceiling := 8.0
	if ratio == .60 {
		ceiling = 9.5
	}
	return math.Max(ratio-.06, math.Min(ratio, ceiling/u.U.SFH))
}
