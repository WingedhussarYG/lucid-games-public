package main

// Fuller sides for narrow hulls with a large distance between the keel and
// masthead. Keep all six extrema of the resting mesh, its original deck,
// paint and rigging. Work in local coordinates, before final fitting.
func publicDeckVolume(m *Mesh, s *SFUnit, pc RGB, lo, hi V3) {
	if s == nil || s.f == nil {
		return
	}
	beam, lift, body := .64, .72, .0
	switch s.Key {
	case "bronzex_destroyer_ship", "bronzex_destroyer_ship_heavy", "bronzex_frigate_adv", "bronzex_frigate_med":
		beam, lift = .80, .92
	case "dmc_destroyer_ship", "dmc_destroyer_ship_heavy", "obg_destroyer_ship", "obg_destroyer_ship_heavy":
		beam, lift = .73, .77
	case "dmc_frigate", "dmc_frigate_med", "gvn_destroyer2", "spc_destroyer2", "spc_destroyer", "gvn_destroyer", "yam_destroyer2":
		beam, lift = .63, .57
	case "kdc_frigate", "kdc_aa_destroyer", "kdc_aa_destroyer_heavy", "kdc_destroyer_ship", "kdc_destroyer_ship_heavy":
		beam, lift, body = .80, .78, .25
	case "kdc_transport_ship":
		beam, lift, body = .95, .94, .41
	case "has_lander", "fhb_sect_transport":
		beam, lift, body = .54, .54, .16
	case "kkr_transport", "kkr_valatun", "kkr_bongo", "kkr_rizudi", "kkr_trawler":
		beam, lift, body = .93, .36, .36
	case "elb_frigate_adv", "elb_frigate_med", "spc_frigate2", "spc_frigate3", "bronzex_trawler":
		beam, lift, body = .74, .37, .13
	default:
		return
	}
	d := hi.Sub(lo)
	// Odd, monotone warp about the beam center. Endpoints remain fixed,
	// including on the flipper tips of organic vessels. Leave moving
	// appendages outside the resting range alone.
	fill := func(p, start, span, amount float64) float64 {
		if amount == 0 || span <= 0 || p <= start || p >= start+span {
			return p
		}
		t := 2*(p-start)/span - 1
		return p + .5*span*amount*t*(1-t*t)/(1+amount*t*t)
	}
	m.Transform(func(p V3) V3 {
		p.X = fill(p.X, lo.X, d.X, body)
		p.Y = fill(p.Y, lo.Y, d.Y, beam)
		if p.Z > lo.Z && p.Z < hi.Z {
			t := (p.Z - lo.Z) / d.Z
			p.Z += d.Z * lift * t * (1 - t)
		}
		return p
	})
}
