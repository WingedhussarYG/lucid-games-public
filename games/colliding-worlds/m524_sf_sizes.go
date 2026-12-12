package main

var sfSizeCapital = map[string]bool{
	"khv_gosakav": true,
}

var sfSizeCheatKeep = map[string]bool{"boundless": true}

var sfSizeRole = map[Role]float64{
	RMounted: 1.15, RScout: 1.55, RLightVeh: 1.5, RTank: 1.5, RWalker: 1.5, RAssault: 1.4, RArtillery: 1.6, RMobileAA: 1.9,
	RFighter: 1.85, RBomber: 1.7, RGunship: 1.75, RAirTrans: 1.85, RDetector: 1.25, RHarvester: 1.75, RSuper: 1.3,
}

var sfSizeTab = map[string]float64{

	"obg_destroyer": 1.55, "obg_destroyer_heavy": 1.55, "obg_assault": 1.45, "obg_artillery": 1.7, "obg_artillery_heavy": 1.7, "obg_decimator": 1.4,
	"obg_fighter": 1.95, "obg_fighter_fast": 1.95, "obg_fighter_adv": 1.9, "obg_bomber": 1.75, "obg_bomber_enh": 1.75, "obg_cannon": 1.3,

	"marchleague_artillery": 1.7, "marchleague_artillery_heavy": 1.7, "marchleague_aa_mobile": 1.85, "marchleague_aa_mobile_heavy": 1.85, "marchleague_pummel_heavy": 1.4,
	"marchleague_decimator": 1.55, "marchleague_bomber": 1.8, "marchleague_bomber_enh": 1.75, "marchleague_air_transport": 1.7, "marchleague_cannon": 1.3,
	"marchleague_stap":                    1,
	"marchleague_strike":                  1.3,
	"marchleague_strike_heavy":            1.3,
	"marchleague_destroyer":               1.75,
	"marchleague_destroyer_heavy":         1.75,
	"marchleague_paka":                    1.35,
	"marchleague_fighter":                 2.15,
	"marchleague_fighter_fast":            2.15,
	"marchleague_fighter_adv":             2.15,
	"marchleague_tipilo":                  2.45,
	"marchleague_amberhive_warrior":       1,
	"marchleague_amberhive_warrior_elite": 1,

	"etr_artillery": 1.7, "etr_artillery_heavy": 1.65, "etr_aa_mobile": 1.85, "etr_aa_mobile_heavy": 1.85, "etr_pummel_heavy": 1.45,
	"etr_decimator": 1.55, "etr_cannon": 1.2,
	"etr_scout":           1.3,
	"etr_strike":          1.1,
	"etr_strike_heavy":    1.1,
	"etr_destroyer":       1.8,
	"etr_destroyer_heavy": 1.75,
	"etr_assault":         1.6,
	"etr_assault_heavy":   1.5,
	"etr_fighter":         2.55,
	"etr_fighter_fast":    3.1,
	"etr_fighter_adv":     2.7,
	"etr_bomber":          2.9,
	"etr_bomber_enh":      2.85,
	"etr_bomber_adv":      2.75,
	"etr_air_transport":   2.55,
	"etr_figutu":          1,

	"ecs_artillery": 1.7, "ecs_artillery_heavy": 1.65, "ecs_aa_mobile": 1.85, "ecs_aa_mobile_heavy": 1.85, "ecs_pummel": 1.45, "ecs_pummel_heavy": 1.45,
	"ecs_decimator": 1.45, "ecs_bomber": 2.35, "ecs_bomber_enh": 2.25, "ecs_bomber_adv": 2.15, "ecs_cannon": 1.4,
	"ecs_scout":             1.2,
	"ecs_strike":            2.35,
	"ecs_strike_heavy":      2.3,
	"ecs_assault":           1.55,
	"ecs_assault_heavy":     1.5,
	"ecs_fighter":           2,
	"ecs_fighter_fast":      2,
	"ecs_fighter_adv":       2.65,
	"ecs_air_transport":     1.75,
	"ecs_jet_trooper":       1,
	"ecs_jet_trooper_elite": 1,

	"kdc_destroyer": 1.55, "kdc_destroyer_heavy": 1.55, "kdc_assault": 1.45, "kdc_artillery": 1.7, "kdc_artillery_heavy": 1.7, "kdc_aa_mobile": 1.85,
	"kdc_aa_mobile_heavy": 1.85, "kdc_pummel_heavy": 1.45, "kdc_bomber": 1.75, "kdc_bomber_adv": 1.65, "kdc_air_transport": 1.8, "kdc_cannon": 1.35,
	"kdc_mami": 1.2, "kdc_reek": 1.15,
	"kdc_fighter":           2,
	"kdc_fighter_fast":      1.95,
	"kdc_fighter_adv":       1.9,
	"kdc_amberhive_warrior": 1,
	"kdc_bogenu":            0.95,

	"kkr_tekina": 1.6, "kkr_tekina2": 1.6, "kkr_catapult": 1.55, "kkr_catapult2": 1.45, "kkr_gatara": 1.85, "kkr_gatara2": 1.75,
	"kkr_dinomuv": 1.55, "kkr_dinomuv2": 1.45, "kkr_decimator": 1.65, "kkr_fighter": 1.9, "kkr_fighter2": 1.9, "kkr_bomber": 1.8,
	"kkr_bomber2": 1.75, "kkr_flop": 1.9, "kkr_cannon": 1.55,
	"kkr_badola":  1.05,
	"kkr_badola2": 1,
	"kkr_shield":  1.05,

	"gvn_champion": 1.6, "gvn_champion2": 1.55, "gvn_steadfast2": 1.35, "gvn_catapult": 1.7, "gvn_catapult2": 1.7, "gvn_dibe": 1.95, "gvn_dibe2": 1.95,
	"gvn_pummel": 1.55, "gvn_decimator": 1.5, "gvn_bomber": 1.95, "gvn_bomber2": 1.9, "gvn_bomber3": 1.85, "gvn_cannon": 1.4,
	"gvn_n1l": 1.75,
	"gvn_n1":  1.75,
	"gvn_n1a": 1.65,

	"drc_assault": 1.2, "drc_assault_heavy": 1.2, "drc_artillery": 1.7, "drc_artillery_heavy": 1.7, "drc_aa_mobile": 1.95, "drc_aa_mobile_heavy": 1.95,
	"drc_pummel": 1.45, "drc_pummel_heavy": 1.45, "drc_decimator": 1.35, "drc_bomber_enh": 2, "drc_bomber_adv": 1.9, "drc_air_transport": 1.8,
	"drc_cannon": 1.5, "drc_v_wing_mosarim": 2.1, "drc_v_wing_mosarim_elite": 2.05,
	"drc_fighter":      2.25,
	"drc_fighter_fast": 1.95,
	"drc_fighter_adv":  1.9,
	"drc_bomber":       2.75,

	"elb_destroyer": 1.6, "elb_destroyer_heavy": 1.6, "elb_assault": 1.25, "elb_assault_heavy": 1.25, "elb_artillery": 1.7, "elb_artillery_heavy": 1.65,
	"elb_aa_mobile": 1.95, "elb_aa_mobile_heavy": 1.95, "elb_pummel": 1.45, "elb_pummel_heavy": 1.45, "elb_decimator": 1.45, "elb_cannon": 1.35,
	"elb_fighter":         2.7,
	"elb_fighter_fast":    2.65,
	"elb_fighter_adv":     2.55,
	"elb_a_wing":          2.9,
	"elb_bomber":          2.4,
	"elb_bomber_enh":      2.4,
	"elb_bomber_adv":      2.4,
	"elb_b_wing":          2.6,
	"elb_mosarim":         1.5,
	"elb_mosarim_armored": 1.5,

	"emg_artillery": 1.7, "emg_artillery_heavy": 1.65, "emg_decimator": 1.5, "emg_bomber_enh": 2.25, "emg_bomber_adv": 2.05, "emg_cannon": 1.4,
	"emg_strike":        2.35,
	"emg_strike_heavy":  2.3,
	"emg_assault":       2.1,
	"emg_assault_heavy": 2.05,
	"emg_fighter":       2.55,
	"emg_fighter_fast":  3.75,
	"emg_fighter_adv":   2.55,
	"emg_bomber":        2.55,
	"emg_air_transport": 2.6,

	"dmc_destroyer": 1.6, "dmc_destroyer_heavy": 1.6, "dmc_artillery": 1.65, "dmc_artillery_heavy": 1.65, "dmc_aa_mobile": 1.95,
	"dmc_aa_mobile_heavy": 1.95, "dmc_pummel_heavy": 1.45, "dmc_decimator": 1.45, "dmc_cannon": 1.3,
	"dmc_strike":              1.05,
	"dmc_strike_heavy":        1.05,
	"dmc_assault":             1.85,
	"dmc_assault_heavy":       1.85,
	"dmc_fighter":             2.3,
	"dmc_fighter_fast":        2.3,
	"dmc_fighter_adv":         2.3,
	"dmc_bomber":              2.35,
	"dmc_bomber_enh":          2.2,
	"dmc_bomber_adv":          2.1,
	"dmc_air_transport":       2.25,
	"dmc_duelist_lukemeb":     1.95,
	"dmc_duelist_lukemeb_adv": 1.95,

	"dfs_assault": 1.2, "dfs_assault_heavy": 1.2, "dfs_artillery": 1.7, "dfs_artillery_heavy": 1.55, "dfs_pummel": 1.4, "dfs_pummel_heavy": 1.4,
	"dfs_decimator": 1.3, "dfs_air_transport": 2.1, "dfs_cannon": 1.5,
	"dfs_fighter":      2.2,
	"dfs_fighter_fast": 2.5,
	"dfs_fighter_adv":  2.15,
	"dfs_bomber":       2.45,
	"dfs_bomber_enh":   2.6,
	"dfs_bomber_adv":   2.4,

	"spc_art": 1.7, "spc_art2": 1.7, "spc_dabuno": 1.95, "spc_dabuno2": 1.95, "spc_pummel2": 1.45, "spc_decimator": 1.5, "spc_bomber": 1.65, "spc_bomber2": 1.65,
	"spc_bomber3": 1.6, "spc_cannon": 1.4,
	"spc_scout":   1,
	"spc_stap":    1,
	"spc_paka2":   1.45,
	"spc_bopu":    2.95,
	"spc_bopu2":   2.75,
	"spc_tipilo3": 1.75,
	"spc_lander":  2.1,

	"yam_kas": 1.6, "yam_kas2": 1.6, "yam_scythe2": 1.35, "yam_catapult": 1.7, "yam_catapult2": 1.7, "yam_torpedo": 1.95, "yam_torpedo2": 1.95,
	"yam_pummel": 1.55, "yam_decimator": 1.55, "yam_blade3": 1.8, "yam_bomber": 1.45, "yam_bomber2": 1.45, "yam_bomber3": 1.4, "yam_mover": 1.95,
	"yam_cannon": 1.5,

	"bronzex_destroyer": 1.6, "bronzex_destroyer_heavy": 1.6, "bronzex_assault": 1.35, "bronzex_assault_heavy": 1.3, "bronzex_artillery": 1.7,
	"bronzex_artillery_heavy": 1.7, "bronzex_aa_mobile": 1.95, "bronzex_aa_mobile_heavy": 1.95, "bronzex_decimator": 1.45, "bronzex_fighter_adv": 1.8,
	"bronzex_bomber": 1.85, "bronzex_bomber_enh": 1.8, "bronzex_bomber_adv": 1.75, "bronzex_air_transport": 1.9, "bronzex_cannon": 1.3, "bronzex_nusure": 1.2,

	"iloin_punigal": 1.35, "iloin_punigal2": 1.35, "iloin_apc": 1.45, "iloin_loru": 1.4, "iloin_rig": 1.4, "iloin_slingshot": 1.8, "iloin_gibisip": 1.65,
	"iloin_bulwark": 1.2, "iloin_behemoth": 1.2, "iloin_momo": 1.6, "iloin_gunship": 1.4, "iloin_nazegap": 1.5, "iloin_maka": 1.65, "iloin_giant": 1.3,
	"iloin_vikapag": 1.65, "iloin_lumosu": 1.6,
	"iloin_fadebe":  1.05,
	"iloin_fadebe2": 1.05,
	"iloin_valo":    1.25,

	"ibrebel_scorpion": 1.45, "ibrebel_scorpion2": 1.45, "ibrebel_mesilib": 1.45, "ibrebel_loru": 1.45, "ibrebel_reckoner": 1.4, "ibrebel_specter": 1.45, "ibrebel_venom": 1.8,
	"ibrebel_gereka": 1.5, "ibrebel_stomper": 1.7, "ibrebel_nigufut": 1.2,
	"ibrebel_effigy":   1.35,
	"ibrebel_redeemer": 1.25,

	"khv_gakotom": 1.55, "khv_seduvag": 1.35, "khv_droneship": 1.45, "khv_annihilator": 1.25, "khv_mechazafo": 1.25, "khv_sovokur": 1.7,
	"khv_dumono":  1.2,
	"khv_hexapod": 1.15,

	"cap_repair": 1.75, "cap_tenosuv": 1.5, "cap_sonic": 1.4, "cap_harvester": 1.65, "cap_loru": 1.45, "cap_drone": 2.05, "cap_nipemu": 1.4,
	"cap_netikel": 1.4, "cap_netikel2": 1.3, "cap_stp_hawk": 1.5,
	"cap_scout": 1,

	"evx_artillery_drone": 1.7, "evx_kufupab": 1.4, "evx_harvester": 1.65, "evx_netikel": 1.35, "evx_hammer": 1.3,

	"vel_assault": 1.35, "vel_mesilib": 1.4, "vel_pebudu": 1.45, "vel_missile": 1.6, "vel_gosakav": 1.3, "vel_harvester": 1.65, "vel_loru": 1.45,
	"vel_zini": 1.7, "vel_gunship": 1.3, "vel_netikel": 1.35, "vel_netikel2": 1.1, "vel_stp_harpy": 1.5,
	"vel_scout": 1,

	"irk_phase_relay": 2.1, "irk_undying": 1.6, "irk_shatterer": 1.7, "irk_flamebird": 2.5, "irk_seer": 2.05, "irk_null_lance": 2.05,
	"irk_interceptor": 2.85, "irk_annihilator": 1.6, "irk_vanguard": 1.6, "irk_pefele": 1.7, "irk_dedonul": 1.45, "irk_corsair": 2.45,
	"irk_shimmer": 2.5, "irk_destroyer": 2.05, "irk_scout": 2.4, "irk_tarulu": 1.8, "irk_masede_scout": 2.4, "irk_masede_tarulu": 1.8, "irk_mojo": 2.4,
	"irk_nugeges": 1.6, "irk_bideki": 2.05, "irk_abrogator": 1.7, "irk_null_thrasher": 1.35, "irk_xn_void_array": 2.8, "irk_xn_abductor": 2.6,
	"irk_xn_construct": 1.5,
	"irk_watcher":      1,
	"irk_labudur":      1.2,
	"irk_pugazif":      1.2,
	"irk_gibu":         1.6,
	"irk_xn_watcher":   1,

	"subu_nigoro": 1.95, "subu_tank": 1.6, "subu_tank_siege": 1.5, "subu_divile": 2.05, "subu_semomot": 1.8, "subu_kapide": 1.3, "subu_dufope": 1.9,
	"subu_polasa": 1.95, "subu_kilubun": 1.6, "subu_punigal": 1.2, "subu_girulek": 1.6, "subu_radevon": 1.95, "subu_griffin": 1.75,
	"subu_reromi": 2.05, "subu_bofaran": 2.05, "subu_vessel": 1.3, "subu_sivovok": 1.6, "subu_gobugo": 1.8, "subu_gugubik": 1.9,
	"subu_bekagem": 1.9, "subu_galleon": 1.65, "subu_zetebiz": 2.1, "subu_litigab": 2.05, "subu_lodage": 1.95, "subu_sizerot": 1.6,
	"subu_sitoti":  1.15,
	"subu_dumono":  1,
	"subu_vobi":    2.05,
	"subu_votisel": 2.05,
	"subu_pederim": 1.95,
	"subu_bagurig": 1.95,
	"subu_kopi":    1.95,

	"kvg_matron": 1.7, "kvg_nabofez": 1.75, "kvg_tomogeg": 1.15, "kvg_donoze": 1.7, "kvg_brood_bearer": 1.7, "kvg_shalewing": 1.65, "kvg_meranez": 2.05,
	"kvg_dekudom": 1.35, "kvg_lasher": 1.55, "kvg_carrion_host": 1.7, "kvg_creeper_bearer": 1.7, "kvg_swarm_matron": 1.7, "kvg_bombardwing": 1.65,
	"kvg_seduvag": 1.6, "kvg_inf_kilubun": 1.6, "kvg_inf_siege": 1.7, "kvg_inf_dufope": 2, "kvg_inf_semomot": 1.9, "kvg_clutch_mother": 1.4,
	"kvg_malopup": 1.15, "kvg_primal_bombardwing": 1.7, "kvg_primal_buta": 1.45, "kvg_primal_host": 1.7, "kvg_creeper_host2": 1.7, "kvg_timomik": 1.35,
	"kvg_primal_sune": 1.7, "kvg_mecha_tomogeg": 1.15, "kvg_mecha_meranez": 2.05, "kvg_ruputi": 1.15, "kvg_rosagu": 0.95, "kvg_podevu": 1,
	"kvg_gifefu": 1.15, "kvg_finegi": 1.25,
	"kvg_vegisut":        1,
	"kvg_armourback":     1.85,
	"kvg_noxious_boferi": 1.85,
	"kvg_kubogem":        1.85,
	"kvg_migonuv":        1.75,
	"kvg_plaguehost":     1,
	"kvg_primal_boferi":  2,
	"kvg_mecha_boferi":   1.85,

	"kax_tizuro": 1.45, "kax_niti_talon": 1.4, "kax_norezuf": 2.2, "kax_ponupeb": 1.05, "kax_plague_dumono": 1.35,
	"kax_gagifod":       1.1,
	"kax_neroku":        1.7,
	"kax_punigal":       1.45,
	"kax_kavimi":        1.1,
	"kax_ironhulk":      1.15,
	"kax_bekisaz":       1.7,
	"kax_heavy_carrier": 1.75,
	"kax_fiend_prince":  0.9,
	"kax_zuzo":          1.2,
	"kax_kos":           1.15,
	"kax_loc":           0.9,
	"kax_sesugiv":       1,
	"kax_feral":         1.1,
	"kax_donoze":        1.05,

	"kmf_hound": 1.2, "kmf_fiend": 1.2, "kmf_juggernaut": 1.2, "kmf_mutofer": 1.7, "kmf_gitarod": 1.45, "kmf_scorpion": 1.15,
	"kmf_rift_spawn": 1.2,
	"kmf_fury":       1,
	"kmf_zuzo":       1.2,
	"kmf_kos":        1.15,
	"kmf_loc":        0.9,
	"kmf_prince":     0.9,
	"kmf_vumu":       0.8,
	"kmf_latafi":     0.8,

	"fhr_raider": 1.2, "fhr_donoze": 1.2, "fhr_rotuge": 1.35, "fhr_kapide": 1.5, "fhr_fiend": 1.2, "fhr_buzano": 1.4, "fhr_dumono": 1.45, "fhr_pumifok": 1.35,
	"fhr_gilobes": 1.5, "fhr_fitonuv": 1.4,
	"fhr_tormentor":  1.1,
	"fhr_instigator": 1.1,
	"fhr_agony":      1.05,

	"het_tide_skiff": 1.25, "het_divanum": 1.35, "het_skiff": 1.4, "het_beam_skiff": 1.4, "het_dusk_weaver": 1.5, "het_zodusog": 1.55,
	"het_platform": 1.7, "het_storm_skiff": 1.15, "het_soul_walker": 1.45, "het_divanum_ancient": 1.45, "het_flamebird": 1.45, "het_cobra": 1.35,
	"het_scorpion_tank": 1.35, "het_void_weaver": 1.3,
	"het_effigy":        1.05,
	"het_lemepig":       1.1,
	"het_longstrider":   1,
	"het_spectre_giant": 1.05,

	"enf_modozof": 1.45, "enf_griffon": 1.65, "enf_mafedo": 1.8, "enf_posagiz": 1.65, "enf_laser_destroyer": 1.45, "enf_bovotig": 1.65,
	"enf_vigilant":         0.95,
	"enf_sentinel":         1.65,
	"enf_zidugo":           1.65,
	"enf_pizamif":          1.55,
	"enf_nake":             1.25,
	"enf_negoret":          1,
	"enf_nake_executioner": 1.3,
	"enf_nake_demolisher":  1.35,
	"enf_nake_kanuvig":     1.05,
	"enf_nake_segusod":     1.35,
	"enf_nake_vosifit":     1.35,
	"enf_nake_sufadaf":     1.35,
	"enf_nake_risezum":     1.35,
	"enf_nake_inferno":     1.4,
	"enf_nake_annihilator": 1.3,
	"enf_vadoraf":          1.55,
	"enf_tipilo":           1.55,
	"enf_nitizol":          0.95,
	"enf_sinotut":          1,
	"enf_papapub":          1.1,
	"enf_danupom":          1.05,
	"enf_tobodek":          1.05,
	"enf_gazuvup":          1.05,
	"enf_vefozaf":          1.15,
	"enf_cavalier":         1.55,
	"enf_pefele":           1.45,
	"enf_pefele_cmd":       1.2,
	"enf_furuzig":          1.55,

	"krs_negagel": 1.75, "krs_gekelam": 1.3, "krs_tempest": 1.75,
	"krs_servo_skull":        1,
	"krs_neroku":             1.55,
	"krs_zidugo":             1.55,
	"krs_punigal":            1.3,
	"krs_ironhulk_purgation": 0.95,
	"krs_ironhulk_venerable": 1,
	"krs_lr":                 1.6,
	"krs_hcv_crusader":       1.6,
	"krs_hcv_redeemer":       1.6,
	"krs_vadoraf":            1.55,
	"krs_tipilo":             1.55,
	"krs_lamemog":            1.35,
	"krs_vefozaf":            1.2,
	"krs_sovereign_giant":    1.55,

	"irc_negagel": 1.75, "irc_gogokat": 1.7, "irc_bapabi": 1.75,
	"irc_scout":              1,
	"irc_gagifod":            1.1,
	"irc_gagifod_assault":    1.1,
	"irc_neroku":             1.55,
	"irc_ironhulk":           1,
	"irc_punigal":            1.3,
	"irc_vutokur":            1.6,
	"irc_scan_drone":         1,
	"irc_gunimat":            1.55,
	"irc_bekisaz":            1.45,
	"irc_pred_annihilator":   1.3,
	"irc_pred_executioner":   1.4,
	"irc_ironhulk_hellfire":  1,
	"irc_ironhulk_ironclad":  1,
	"irc_ironhulk_venerable": 1,
	"irc_hcv_crusader":       1.6,
	"irc_hcv_redeemer":       1.6,
	"irc_hcv_sotomuf":        1.6,
	"irc_hcv_ares":           1.45,
	"irc_hcv_terminus":       1.5,
	"irc_sesugiv":            1.2,
	"irc_lamemog":            1.35,
	"irc_vefozaf":            1.2,
	"irc_pefele":             1.55,
	"irc_furuzig":            1.55,

	"sac_tomb_gikuse": 1.4, "sac_dusk_dumono": 1.65, "sac_vault_walker": 1.3, "sac_barge": 1.35, "sac_spirit_barge": 1.2, "sac_pururod_ark": 1.25,
	"sac_pururod_vefebur": 1.15, "sac_vozugim": 1.35, "sac_obelisk": 1.2, "sac_gauss_sagepe": 1.35,
	"sac_vefebur":       1.05,
	"sac_dikepeb":       2.05,
	"sac_vakolas":       1.8,
	"sac_siege_vefebur": 1.2,
	"sac_star_wyrm":     1.2,

	"kmn_harpy": 1.25, "kmn_nifati": 1.2, "kmn_kosagi": 1.7, "kmn_katugo": 1.25, "kmn_temorop": 1.35, "kmn_munipi": 1.1,
	"kmn_stonewing": 1,
	"kmn_zorapot":   0.95,
	"kmn_pazadet":   0.95,
	"kmn_kifiza":    1.1,
	"kmn_nobumap":   1.25,

	"barbarian_kunuban": 1.2, "barbarian_wagongun": 1.5, "barbarian_warcart": 1.35, "barbarian_biteleg": 1.3, "barbarian_zodovim": 1.35, "barbarian_fortress": 1.25,
	"barbarian_panopif": 1.2, "barbarian_arm_wagon": 1.35, "barbarian_arm_fortress": 1.25,
	"barbarian_gotole":        1.25,
	"barbarian_kamuzi":        1.1,
	"barbarian_vekamo":        1.15,
	"barbarian_gikugo":        1.15,
	"barbarian_gofekag":       1,
	"barbarian_rudigu":        0.95,
	"barbarian_dimigug":       0.95,
	"barbarian_naleme":        1.05,
	"barbarian_looted_neroku": 1.55,

	"elt_galanep": 1.55, "elt_lightning": 1.6, "elt_galanep_mk2": 1.55, "elt_nosupeg": 1.45, "elt_lightning_strike": 1.6, "elt_arch_angel": 1.05,
	"elt_neroku":   1.55,
	"elt_voriras":  1.55,
	"elt_bidene":   1,
	"elt_throne":   1,
	"elt_sentinel": 1.8,

	"pactguard_great_tufore": 1.25, "pactguard_carrier_skiff": 1.4, "pactguard_gun_skiff": 1.4, "pactguard_robabo": 1.65, "pactguard_barracuda": 1.45, "pactguard_tufore_rider": 1.2,
	"pactguard_koragon": 1.4, "pactguard_swordfish": 1.35, "pactguard_stingray": 1.45, "pactguard_eel": 1.7, "pactguard_momo": 1.45, "pactguard_mazikad": 1.3, "pactguard_disazo": 1.4,
	"pactguard_mako": 1.2, "pactguard_satellite": 1.25,
	"pactguard_kkr_drone": 1,

	"hxf_modozof": 1.45, "hxf_tasizi": 1.5, "hxf_pefele": 1.35, "hxf_vampire": 1.7, "hxf_gofegak": 1.7, "hxf_polasa": 1.45,
	"hxf_reromi":    1.45,
	"hxf_dufope":    1.65,
	"hxf_lifter":    1.5,
	"hxf_fuduzeb":   1.4,
	"hxf_dropbarge": 1.55,
	"hxf_bogale":    1.15,
	"hxf_tizorak":   1.15,

	"has_tasizi": 1.35, "has_vampire": 1.7,
	"has_bogale": 1.15,
	"has_ghost":  1.35,
	"has_reromi": 1.55,
	"has_dufope": 1.65,
	"has_spirit": 1.45,

	"mut_reromi": 1.55, "mut_thrasher": 1.2, "mut_bomber": 1.9,
	"mut_spore_cloud": 1,
	"mut_ganimu":      1.45,
	"mut_ghost":       1.25,
	"mut_scorpion":    1.7,
	"mut_swarm":       1,
	"mut_seeder":      1,
	"mut_phantom":     1.75,

	"cfw_bison": 1.4, "cfw_brawler": 1.8, "cfw_cobra": 1.55, "cfw_mizuzi": 1.5, "cfw_neroku": 1.45, "cfw_tipilo": 1.5, "cfw_condor": 1.45,
	"cfw_hawk": 1.85, "cfw_tenisun": 1.7, "cfw_retriever": 1.35,
	"cfw_togaful":   1.45,
	"cfw_nofamuk":   1.35,
	"cfw_crawlbase": 1.95,
	"cfw_rotorwing": 2.05,
	"cfw_zivezi":    1.75,
	"cfw_stomper":   1.8,
	"cfw_protector": 1,
	"cfw_fadebe":    2.4,
}

var sfExtraUnits = map[string][]func(f *SFFaction){}

var sfDropUnits = map[string]map[string]bool{}

func sfAddUnits(faction string, add func(f *SFFaction)) {
	sfExtraUnits[faction] = append(sfExtraUnits[faction], add)
}

var sfLastUnits = map[string][]func(f *SFFaction){}

func sfAddUnitsLast(faction string, add func(f *SFFaction)) {
	sfLastUnits[faction] = append(sfLastUnits[faction], add)
}

func sfBuildUnits(f *SFFaction) {
	if f == nil || f.Build == nil || len(f.Units) != 0 {
		return
	}
	f.Build(f)
	for _, add := range sfExtraUnits[f.Key] {
		add(f)
	}
	if rm := sfDropUnits[f.Key]; len(rm) > 0 {
		keep := f.Units[:0]
		for _, su := range f.Units {
			if !rm[su.Key] {
				keep = append(keep, su)
			}
		}
		f.Units = keep
	}
	for _, add := range sfLastUnits[f.Key] {
		add(f)
	}
}

func sfDropUnit(faction string, keys ...string) {
	if sfDropUnits[faction] == nil {
		sfDropUnits[faction] = map[string]bool{}
	}
	for _, k := range keys {
		sfDropUnits[faction][k] = true
	}
}

func sfFitAltitudes() {
	var civ0 *CivData
	if cs := sfCivs(); len(cs) > 0 {
		civ0 = cs[0]
	}
	for _, su := range sfUnitByID {
		ud := su.U
		if ud == nil || !ud.Fly || ud.Alt <= 0 || hwacSpecRef(su) != nil {
			continue
		}
		sz := sfDisplaySize(su)
		if sz <= 1 {
			continue
		}
		civ := civ0
		if su.f != nil && su.f.civ != nil {
			civ = su.f.civ
		}
		if loZ := sfUnitLoZ(su, civ) * publicRealismScale(su); loZ < 0 { // the bounds table predates m759
			ud.Alt -= loZ * (1 - 1/sz)
		}
	}
	hwacFitAltitudes()
}

var sfTopCache = map[int]float64{}

func sfUnitTop(u *UnitData, civ *CivData) float64 {
	if u == nil || sfUnitByID[u.ID] == nil {
		return 0
	}
	if v, ok := sfTopCache[u.ID]; ok {
		return v
	}
	_, hi := meshBounds(unitMesh(u, civ, RGB{}, 0, 0, 0))
	sfTopCache[u.ID] = hi.Z
	return hi.Z
}

func sfSizeBase(su *SFUnit) float64 {
	if su == nil {
		return 1
	}
	if su.Size > 0 {
		return su.Size
	}
	if su.f == sfCheatFac {
		if (su.Fly || roleTmpls[su.Role].fly) && !sfSizeCheatKeep[su.Key] {
			return 1.5
		}
		return 1
	}
	switch {
	case su.Bld == BDock:
		return 3
	case su.Role == RTrader:
		return 2
	case su.Role == RCapital || sfSizeCapital[su.Key]:
		return 2
	}
	if v := sfSizeTab[su.Key]; v > 0 {
		return v
	}
	if v := sfSizeRole[su.Role]; v > 0 {
		return v
	}
	return 1
}
