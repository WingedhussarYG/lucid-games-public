package main

import "strings"

func v17LimitedArmour(su *SFUnit) bool {
	if su == nil || su.f == nil || su.f.Franchise != "exu" {
		return false
	}
	if su.Key == "irc_vutokur" || su.Key == "kax_heavy_carrier" || strings.HasPrefix(su.Key, "irc_hcv_") {
		return true
	}
	switch su.Key {
	case "enf_negoret", "enf_nitizol", "enf_sinotut", "enf_papapub", "enf_danupom", "enf_tobodek", "enf_gazuvup", "enf_fenutud":
		return true
	}
	return false
}
