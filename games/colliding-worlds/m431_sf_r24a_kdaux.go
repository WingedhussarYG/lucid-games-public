package main

var r24aKdauxHellhost = [][2]string{
	{"kax_rotezok", "kmf_rotezok"}, {"kax_zuzo", "kmf_zuzo"}, {"kax_kos", "kmf_kos"}, {"kax_loc", "kmf_loc"},
	{"kax_fiend_prince", "kmf_prince"},
	{"kax_nimaved", "kmf_nimaved"}, {"kax_refigof", "kmf_refigof"}, {"kax_pebazug", "kmf_pebazug"},
	{"kax_horror", "kmf_horror"}, {"kax_tidurar", "kmf_tidurar"},
}

func r24aKdauxHellspawnStats() {
	cf, df := sfByKey["kdaux"], sfByKey["hellhost"]
	if cf == nil || df == nil {
		return
	}
	for _, pair := range r24aKdauxHellhost {
		c, d := cf.byKey[pair[0]], df.byKey[pair[1]]
		if c == nil || d == nil || c.U == nil || d.U == nil {
			continue
		}
		cu, du := c.U, d.U
		cu.HP, cu.Atk, cu.MA, cu.PA = du.HP, du.Atk, du.MA, du.PA
		cu.Rng, cu.MinR, cu.Reload, cu.Spd, cu.LOS = du.Rng, du.MinR, du.Reload, du.Spd, du.LOS
		cu.Acc, cu.Blast, cu.AA, cu.Heal = du.Acc, du.Blast, du.AA, du.Heal
		cu.Attacks = append([][2]int(nil), du.Attacks...)
		cu.Armors = append([][2]int(nil), du.Armors...)
		c.Volley = d.Volley
	}
}
