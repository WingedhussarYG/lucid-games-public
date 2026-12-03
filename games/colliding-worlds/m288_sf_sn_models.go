package main

const (
	qgMono = 1 << iota
	qgFin
	qgShield
	qgCannons
	qgWings
	qgBinders
	qgSkirt
	qgClaw
	qgScytheFlag
	qgBigRifle
	qgThrusters
	qgGatling
	qgMaceFlag
	qgRing
	qgBroom
	qgHorn
)

type qgLook struct {
	main, sec, acc uint32
	features       int
	wide, legs     float64
}

var qgLooks = map[string]qgLook{
	"zobe":              {0xd6e0d6, 0xa73e3c, 0x74e3bf, qgShield, 1, 1},
	"zobe_custom":       {0xa9bfb6, 0x435e66, 0x63eac5, qgShield | qgThrusters, 0.92, 1.08},
	"zobe_command":      {0xd3d6c9, 0x444c66, 0x7ae9b8, qgShield | qgHorn, 1, 1},
	"zobe_commando":     {0xc0c8b2, 0x37505a, 0x6fedc6, qgShield | qgThrusters, 1, 1},
	"zobe_sniper":       {0x87a18c, 0x3e5150, 0x69e5a8, qgBigRifle | qgShield, 0.88, 1},
	"arccannon2":        {0x787aa1, 0x3b435d, 0x9adaf4, qgCannons, 1.2, 0.88},
	"arccannon":         {0xbc5b4b, 0x6e4140, 0x83e5d1, qgCannons | qgThrusters, 1.25, 0.92},
	"ground":            {0xdeddd0, 0x42577a, 0xffd750, qgFin | qgShield | qgBigRifle, 1.08, 0.95},
	"kede78":            {0xe1e7de, 0x2c67a6, 0xf6c94f, qgFin | qgShield, 1, 1},
	"poga02":            {0xdedfcf, 0x365e88, 0xf7cf4d, qgFin | qgShield | qgThrusters | qgBigRifle, 1.45, 0.9},
	"poga02_duvanaz":    {0xc9d1c4, 0x3b5363, 0xffd15d, qgFin | qgShield | qgThrusters | qgBigRifle, 1.45, 0.9},
	"varen":             {0x789d66, 0x415846, 0xf85e9b, qgMono | qgShield | qgSkirt, 1.1, 0.95},
	"varen_recon":       {0x74938b, 0x435c5d, 0xf868a4, qgMono | qgHorn | qgThrusters, 0.95, 1.1},
	"varen_command":     {0xb75249, 0x6b2d3a, 0xff67a5, qgMono | qgHorn | qgShield | qgSkirt, 1.1, 0.95},
	"memu":              {0x77718e, 0x302e4b, 0xfd5bb2, qgMono | qgSkirt | qgBigRifle | qgThrusters, 1.5, 0.82},
	"memu_councilguard": {0x8c78a0, 0x393343, 0xff72b9, qgMono | qgSkirt | qgBigRifle, 1.35, 0.9},
	"gakunu":            {0x4c87a4, 0x284c65, 0xf271b5, qgMono | qgThrusters | qgCannons, 1.1, 1.05},
	"livi":              {0x4f7eb9, 0x263e72, 0xff6c9c, qgMono | qgShield | qgHorn | qgSkirt, 1.15, 0.95},
	"livi_flight":       {0x758c70, 0x465c4f, 0xf36ab2, qgMono | qgThrusters | qgWings | qgSkirt, 1.2, 1},
	"bupiko":            {0x9eaf9c, 0x60635c, 0xfa68a2, qgMono | qgShield | qgSkirt, 1.3, 1.1},
	"rusive":            {0x71939c, 0x385466, 0xfa86b2, qgMono | qgRing | qgThrusters, 1.15, 1},
	"drac":              {0x76abc0, 0x3b6d87, 0xfd70ad, qgMono | qgThrusters | qgShield, 0.9, 1.25},
	"getoto":            {0xb5423f, 0x632c34, 0xffc552, qgMono | qgHorn | qgBinders | qgShield | qgSkirt, 1.35, 1},
	"mezude":            {0x8ebdca, 0x4b748c, 0xff6dab, qgMono | qgClaw | qgThrusters, 1.6, 0.7},
	"kazo":              {0xb56a6d, 0x5f4b5b, 0xff7b9d, qgMono | qgClaw, 1.35, 0.8},
	"vevugom":           {0xe1d7c2, 0xe2863e, 0x7deac4, qgShield | qgThrusters | qgBigRifle, 1.15, 1},
	"fivo":              {0x8d9fc8, 0x586ba8, 0xf99ab5, qgMono | qgHorn | qgShield, 1.05, 1.15},
	"tevoze":            {0xb95165, 0x733c55, 0xfda6b1, qgMono | qgThrusters, 1.05, 1.1},
	"pobugo":            {0x38404e, 0x312f67, 0xffca47, qgFin | qgCannons | qgSkirt, 1.45, 0.95},
	"virtue":            {0xe1e0d4, 0x5c5967, 0x8df5bd, qgFin | qgBigRifle | qgSkirt, 1.6, 0.9},
	"subu":              {0x8a9272, 0x575e4c, 0xe6bb69, qgMono, 1.1, 1},
	"zatudov":           {0xdddacf, 0x4a67a0, 0xf2cb4a, qgFin | qgMaceFlag | qgThrusters, 0.86, 1.2},
	"fuvasog":           {0xe2ddd1, 0xb84f43, 0xf2c76c, qgFin | qgGatling | qgCannons, 1.15, 1},
	"mobegul":           {0xd1d4c9, 0x394855, 0x80ef81, qgFin | qgScytheFlag | qgShield, 0.95, 1.12},
	"kupupab":           {0xdfded1, 0x34816b, 0xdabd50, qgFin | qgClaw | qgShield, 1, 1.1},
	"kenogov":           {0xe4dfd4, 0x777983, 0xe1b451, qgHorn | qgThrusters | qgShield | qgBigRifle, 1.05, 1.15},
	"gakodez":           {0xe7e8e2, 0x3c69ae, 0xf0cf57, qgFin | qgWings | qgBigRifle, 1, 1.07},
	"pevuni":            {0xdfe4dc, 0x364e70, 0xf7d953, qgFin | qgCannons | qgWings, 1.1, 1},
	"rotozu":            {0xe3e0d2, 0x496e9b, 0xd8d0bd, qgShield, 1, 1.2},
	"sumo":              {0xcbb36b, 0x6d6145, 0x63dfbb, qgMono | qgSkirt, 1.25, 0.95},
	"vufelof":           {0xe0e3dc, 0x344f94, 0xe9c449, qgFin | qgWings | qgBinders, 1, 1.05},
	"justice":           {0xc67586, 0x704b73, 0xd8c45c, qgFin | qgWings | qgShield, 1, 1.07},
	"destiny":           {0xcddbd5, 0x465882, 0xfbc467, qgFin | qgWings | qgBigRifle, 1.1, 1},
	"meni":              {0xd6e2d8, 0x36649d, 0x64f5b5, qgFin | qgShield, 0.85, 1.2},
	"fotufi":            {0xcbd7c6, 0x3f7955, 0x6aeaae, qgFin | qgShield | qgBigRifle, 0.95, 1.1},
	"dizuri":            {0xe0ded2, 0xdb8040, 0x92edb3, qgFin | qgWings | qgShield, 0.95, 1.1},
	"00raiser":          {0xe0e9e3, 0x3463aa, 0x73efc0, qgFin | qgThrusters | qgWings, 1, 1.12},
	"kuvako":            {0xb1a585, 0x69604a, 0x86e7b0, qgCannons | qgClaw | qgThrusters, 1.35, 0.9},
	"aerial":            {0xe1e4dc, 0x3c72b4, 0x82dfef, qgFin | qgShield | qgBinders, 0.98, 1.1},
	"kugugop":           {0xeae9e1, 0xc8ccd4, 0x82f2d3, qgFin | qgBroom | qgBinders, 0.9, 1.14},
	"nibezaz":           {0xc14f4c, 0x6d343c, 0x64e4c1, qgMono | qgClaw | qgBinders, 1.1, 1},
	"unicorn":           {0xe7e7de, 0x686c7e, 0xff6676, qgHorn | qgShield | qgThrusters, 1, 1.16},
	"tazoru":            {0xc24a46, 0x64303a, 0xe8c065, qgMono | qgHorn | qgWings | qgThrusters, 1.1, 1.1},
	"laridek":           {0x839a70, 0x3e5945, 0xf18cb1, qgMono | qgBinders | qgSkirt, 1.4, 0.85},
	"age1":              {0xe2e5dd, 0x4169a7, 0x71eea0, qgFin | qgShield, 1.04, 0.98},
	"risapu":            {0xe3e7de, 0x73b9d1, 0x7aeffa, qgFin | qgRing | qgWings, 1, 1.08},
	"god":               {0xe4e1d4, 0x3d69a1, 0xf1c44b, qgFin | qgRing | qgWings, 1.03, 1.1},
}
