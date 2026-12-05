package main

import (
	"math"
	"strings"
	"sync"
)

var sfV17SizeExplicit = map[string]float64{
	"eternityhall": 1.5, "astroforgeship": 1.5, "celestialsea": 1.5,

	"iloin_mizuzi": .37,

	"subu_sitoti":   .584,
	"kvg_leviathan": .7,

	"irk_semavir": 1, "irk_tafidar_semavir": 1,
	"irk_lance_of_dawn": 1, "irk_carrier": 1, "irk_sanemev": 1,

	"khv_semavir": .54,

	"subu_bc": .72, "subu_sovereign": .72, "subu_pride": .72,
	"subu_nivotav": .72, "subu_fituzam": .72, "subu_vibo": .72,
	"subu_kopi": .48, "subu_bagurig": .48,
	"sofi_carrier": 1.5, "sofi_koragon": .7,
	"kvg_omega_burrower": .5,
	"kvg_armourback":     .7, "kvg_noxious_boferi": .7, "kvg_kubogem": .7,
	"kvg_migonuv": .7, "kvg_malopup": .7, "kvg_primal_boferi": .7, "kvg_mecha_boferi": .7,
	"subu_cruiser": .7, "subu_cruiser_heavy": .7,
	"cap_stp_kraken": .5, "vel_stp_nabofez": .5, "evx_buzano": .5,
	"iloin_valo": .7, "ibrebel_redeemer": .7, "khv_hexapod": .7,

	"khv_annihilator": .7, "khv_dumono": .7, "ibrebel_effigy": .7, "ibrebel_nigufut": .7,
}

var sfV17CapitalKeys = map[string]bool{
	"khv_pac": true, "khv_gosakav": true,
	"irk_squall": true, "irk_nigufut_squall": true,
	"kvg_firozan": true, "kvg_mecha_lamabi": true,
	"cfw_fekazaf": true, "cfw_frigate": true,
	"has_lize": true, "has_zogu": true,
	"hxf_cruiser": true, "hxf_frostwight": true, "hxf_conviction": true, "mut_zogu": true,
	"het_vampire": true, "sac_eon_orb": true, "pactguard_manta": true,
	"kabu_giga_air": true,
}

var sfV17GroundKeys = map[string]bool{
	"cfw_retriever": true, "cfw_fadebe": true, "has_bogale": true,
	"hxf_bogale": true, "hxf_tizorak": true, "mut_stitchbrute": true,
	"sofi_sovizog": true, "kabu_executioner": true,
	"irk_fused_behemoth": true, "irk_gibu": true, "kvg_ruputi": true,
}

const (
	sfV17CapitalFootprint = 3.49
	sfV17GroundSpan       = 4.0
)

type sfV17Footprint struct{ X, Y float64 }

var sfV17FootCache sync.Map

func sfV17RawFootprint(su *SFUnit) sfV17Footprint {
	if cached, ok := sfV17FootCache.Load(su.Key); ok {
		return cached.(sfV17Footprint)
	}
	if foot, ok := unitFootLookup(su.Key); ok {
		sfV17FootCache.Store(su.Key, foot)
		return foot
	}
	foot := sfV17MeasureFootprint(su)
	sfV17FootCache.Store(su.Key, foot)
	return foot
}

// sfV17MeasureFootprint builds the unit's model in every pose and measures it.
func sfV17MeasureFootprint(su *SFUnit) sfV17Footprint {
	var foot sfV17Footprint
	for anim := 0; anim < 3; anim++ {
		n := 1
		if anim == 1 {
			n = walkFrames
		} else if anim == 2 {
			n = 4
		}
		for frame := 0; frame < n; frame++ {
			c := &SFCtx{U: su, F: su.f, PC: playerColors[0], Anim: anim, Frame: frame, Fight: anim == 2}
			if su.f != nil {
				p := su.f.Pal
				c.Main, c.Sec, c.Acc, c.Metal, c.Glow, c.Dark = p.Main, p.Sec, p.Acc, p.Metal, p.Glow, p.Dark
			}
			if anim == 1 {
				c.Walk = math.Sin(float64(frame) / float64(walkFrames) * 2 * math.Pi)
			} else if anim == 2 {
				c.Atk = []float64{0, .5, 1, .5}[frame]
			}
			m := NewMesh()
			m.Unit = true
			if !publicKakarukuGround(m, c) {
				publicUnitModel(m, c)
			}
			lo, hi := meshBounds(m)
			foot.X = math.Max(foot.X, (hi.X-lo.X)*sfH)
			foot.Y = math.Max(foot.Y, (hi.Y-lo.Y)*sfH)
		}
	}
	return foot
}

var sfR24SizeScale = map[string]float64{
	"mut_proto_tefures": .3,
	"kabu_pudi":         .8,
	"kabu_executioner":  1.2,

	"kabu_fisher": 2, "kabu_niza": 2, "kabu_dugiru": 2, "kabu_vapove": 2,

	"gvn_fasipat": .5, "elt_capitol": .5,
}

var sfR24SizeMatch = map[string]string{
	"iloin_harvester": "iloin/iloin_punigal", "iloin_timeza": "iloin/iloin_punigal", "iloin_finetad": "iloin/iloin_punigal",
	"ibrebel_harvester": "ibrebel/ibrebel_scorpion",
	"khv_harvester":     "kabilareap/khv_seduvag",
	"sac_vefebur":       "iloin/iloin_valo",

	"kabu_pesinu":  "cw_panasia/kabu_keteki",
	"kabu_chopper": "cw_panasia/kabu_striker",
	"kabu_bezaba":  "cw_panasia/kabu_dugiru",
	"kabu_giga":    "cw_panasia/kabu_giga_air",
	"kabu_sudden":  "cw_panasia/kabu_vapove",
	"kvg_tomogeg":  "kabilavanguard/kvg_nabofez",
}

func sfR24AutomatonCore(su *SFUnit) bool {
	return su.f != nil && su.f.Key == "automata" && su.Bld == BSiege && su.Key != "sac_vefebur"
}

func sfR24Span(su *SFUnit) float64 {
	foot := sfV17RawFootprint(su)
	return math.Sqrt(foot.X * foot.Y)
}

func sfV17SizeMul(su *SFUnit) float64 {
	if su == nil {
		return 1
	}
	if ref := sfR24SizeMatch[su.Key]; ref != "" && su.f != nil && su.f != sfCheatFac {
		if i := strings.IndexByte(ref, '/'); i > 0 {
			rf := sfByKey[ref[:i]]
			sfBuildUnits(rf)
			if rf != nil && rf.byKey[ref[i+1:]] != nil {
				ru := rf.byKey[ref[i+1:]]
				own := sfR24Span(su) * sfSizeBase(su) * g8NavalSizeMul(su)
				if want := sfR24Span(ru) * sfSizeOf(ru); own > 0 && want > 0 {
					return want / own
				}
			}
		}
	}
	mul := sfV17SizeMulBase(su)
	if k, ok := sfR24SizeScale[su.Key]; ok && su.f != nil && su.f != sfCheatFac {
		mul *= k
	} else if sfR24AutomatonCore(su) {
		mul *= 2
	}
	if sfR24Infantry(su) {
		mul *= sfR24InfantryMul
	}
	return mul
}

func sfV17SizeMulBase(su *SFUnit) float64 {
	if su == nil {
		return 1
	}
	if mul, ok := sfV17SizeExplicit[su.Key]; ok {
		return mul
	}
	if su.f == nil || su.f == sfCheatFac {
		return 1
	}

	if !su.Fly && (su.Role == RFisher || su.Role == RTransport) {
		return 1.0 / 3
	}
	oldSize := sfSizeBase(su) * g8NavalSizeMul(su)
	if sfV17CapitalKeys[su.Key] {
		foot := sfV17RawFootprint(su)
		span := math.Sqrt(foot.X*foot.Y) * oldSize
		if span > sfV17CapitalFootprint {
			return sfV17CapitalFootprint / span
		}
	}
	if sfV17GroundKeys[su.Key] {
		foot := sfV17RawFootprint(su)
		span := math.Max(foot.X, foot.Y) * oldSize
		if span > sfV17GroundSpan {
			return sfV17GroundSpan / span
		}
	}
	return 1
}

func init() {
	for _, fac := range []string{"kabilareap", "ibrebel"} {
		sfAddUnits(fac, func(f *SFFaction) {
			for _, su := range f.Units {
				switch su.Key {
				case "khv_annihilator", "khv_dumono", "ibrebel_effigy", "ibrebel_nigufut":
					oldTune := su.Tune
					fixedRadius := su.R != 0
					su.Tune = func(u *UnitData) {
						if !fixedRadius {
							u.Radius /= .7
						}
						if oldTune != nil {
							oldTune(u)
						}
					}
				}
			}
		})
	}
}

func sfV21CollisionSize(su *SFUnit) float64 {
	switch su.Key {
	case "khv_annihilator", "khv_dumono", "ibrebel_effigy", "ibrebel_nigufut":
		return sfSizeBase(su) * g8NavalSizeMul(su)
	}
	if sfR24Infantry(su) {
		return sfSizeOf(su) / sfR24InfantryMul
	}
	return sfSizeOf(su)
}
