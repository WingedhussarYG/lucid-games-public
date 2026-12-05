package main

var g8SingleKeys = map[string]bool{"irk_lance_of_dawn": true, "kvg_leviathan": true}

func init() {
	sfAddUnits("irkein", g8SpearPatch)
}

func g8SpearPatch(f *SFFaction) {
	c := abcMind
	su := publicRegisterUnit(f, 50677, "irk_lance_of_dawn", "")
	su.Abilities = append(su.Abilities,
		&SFAbility{Key: "beso_orbital", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 50, Cool: 20, Range: 14, Radius: 2.5, Dmg: 150, Bld: true, Col: c,
			Desc: ""},
		&SFAbility{Key: "beso_lance", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 75, Cool: 40, Range: 14, Radius: 1.4, Dmg: 260, Dur: 4, Col: hexc(0xffd060),
			Desc: ""},
		&SFAbility{Key: "beso_nigufut", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 125, Cool: 120, Range: 14, Radius: 1.8, Dmg: 600, Dur: 15, Col: hexc(0xff9040),
			Desc: ""},
		&SFAbility{Key: "beso_mesapig", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Energy: 150, Cool: 240, Radius: 16, Stun: 20, Col: hexc(0xa060ff),
			Desc: ""},
	)
	if f.BldDesc == nil {
		f.BldDesc = map[BKind]string{}
	}
	f.BldDesc[BCastle] += ""

}

func (g *Game) g8SingleOK(p *Player, uid int) (bool, string) {
	return g.productionAvailable(p, uid, false, true)
}
