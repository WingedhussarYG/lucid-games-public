package main

import "math"

const (
	rocketCarrierID = 90020
	mortarCarrierID = 90021
	laserTID        = 90022
	nukeTID         = 90023
	airDefenceID    = 90024
	strikePlaneID   = 90025
	hoverCarrierID  = 90026
	projRocket      = 7
	projLaser       = 8
	projNuke        = 9
	projBlaster     = 10
)

type reserveDesign struct {
	id                                            int
	name, code, kind                              string
	hp, damage, reach, delay, speed, sight, blast float64
	projectile                                    int
}

var reserveUnits = []reserveDesign{
	{lineTankID, "전열 전차", "line tank", "TANK", 720, 48, 7, 2.1, 1.6, 8, 0, 2},
	{breachTankID, "공병 돌파차", "breaching tank", "BREACH", 840, 98, 4, 3.4, 1.15, 7, 1.2, 2},
	{scoutCarrierID, "정찰 장갑차", "recon carrier", "RECON", 290, 18, 7, 0.8, 2.5, 13, 0, 2},
	{gunshipID, "호위 헬기", "escort helicopter", "GUNSHIP", 420, 32, 8, 1.5, 2.7, 10, 0, 7},
	{patrolCarrierID, "순찰 장갑차", "patrol carrier", "PATROL", 380, 24, 6, 1.1, 2.2, 10, 0, 2},
	{rocketCarrierID, "다연장 지원차", "rocket carrier", "ROCKET", 460, 57, 11, 3.6, 1.45, 11, 1.2, 7},
	{mortarCarrierID, "기동 박격포차", "mortar carrier", "MORTAR", 410, 82, 10, 4.3, 1.7, 10, 1.4, 2},
	{laserTID, "광선 소총병", "ray infantry", "LASERT", 145, 19, 11, 0.55, 1.3, 12, 0, 8},
	{nukeTID, "핵탄 지원병", "atomic infantry", "NUKET", 155, 350, 18, 7.5, 1.02, 13, 1.5, 9},
	{airDefenceID, "방공 궤도차", "air defence carrier", "AIRDEF", 510, 34, 9, 1.25, 1.5, 12, 0, 10},
	{strikePlaneID, "근접 지원기", "support aircraft", "STRIKE", 410, 65, 10, 2.8, 3.1, 13, 0.75, 7},
	{hoverCarrierID, "상륙 지원정", "landing craft", "HOVER", 590, 42, 7, 2, 1.85, 9, 0, 2},
}
var reserveCodes = map[string]int{}

func addReserveUnits() {
	for _, r := range reserveUnits {
		GD.Units[r.id] = &UnitData{ID: r.id, Name: r.name, Int: r.kind, Desc: r.code, Cat: "other", HP: r.hp, Atk: r.damage, Rng: r.reach, Reload: r.delay, Spd: r.speed, LOS: r.sight, Blast: r.blast, Acc: 100, Attacks: [][2]int{{3, int(r.damage)}}, Armors: [][2]int{{4, 4}, {3, 5}}, Amphib: r.kind == "STRIKE" || r.kind == "GUNSHIP" || r.kind == "HOVER"}
		reserveCodes[r.code] = r.id
	}
}
func reserveProjectile(u *UnitData) (int, bool) {
	for _, r := range reserveUnits {
		if r.id == u.ID {
			return r.projectile, true
		}
	}
	return 0, false
}
func reserveMesh(u *UnitData, st *ArtStyle, pc RGB, walk, atk float64, fight bool) *Mesh {
	if u.ID < 90001 || u.ID > 90026 {
		return nil
	}
	m := NewMesh()
	switch u.Int {
	case "LASERT", "NUKET":
		spaceTrooperMesh(m, st, pc, walk, atk, fight, u.Int == "NUKET")
	case "STRIKE", "GUNSHIP":
		reserveAircraft(m, pc, u.Int == "GUNSHIP", walk)
	case "TANK", "BREACH", "RECON", "PATROL", "ROCKET", "MORTAR", "AIRDEF", "HOVER":
		reserveCarrier(m, pc, u.Int, walk, atk)
	default:
		return nil
	}
	return m
}
func spaceTrooperMesh(m *Mesh, st *ArtStyle, pc RGB, walk, atk float64, fight, nuke bool) {
	s2 := *st
	suit := hexc(0xeceef0)
	if nuke {
		suit = hexc(0xd8dcc8)
	}
	s2.Cloth, s2.Pants, s2.Tunic, s2.Skin = suit, suit.Scale(0.95), RGB{}, hexc(0xd8b090)
	l := Look{Weapon: WGun, Helm: HelmNone, Scale: 1, Gun: ternInt(nuke, 2, 1), Suit: true}
	humanMesh(m, &s2, l, suit.Mix(pc, 0.12), v3(0, 0, 0), humanPose{walk: walk, attack: atk, fight: fight})
	head := v3(0.005, 0, 0.695)
	m.Begin(3)
	// 헬멧: 머리를 감싼 둥근 껍질 + 앞 차양(금빛 반사) + 목 고리
	m.SetMat(MatMetal)
	m.Ellipsoid(head.Add(v3(-0.004, 0, -0.064)), head.Add(v3(-0.004, 0, 0.084)), 0.084, 14, suit.Scale(1.02))
	m.SetMat(MatFlat)
	vz0, vz1 := -0.035, 0.035
	for i := 0; i < 6; i++ {
		a0 := -0.9 + 1.8*float64(i)/6
		a1 := -0.9 + 1.8*float64(i+1)/6
		p := func(a, z float64) V3 { return head.Add(v3(math.Cos(a)*0.086-0.004, math.Sin(a)*0.086, z)) }
		vis := ternRGB(nuke, hexc(0x3a4a2a), hexc(0xb89030))
		m.Face(vis.Scale(0.9+0.1*float64(i%2)), p(a0, vz0), p(a1, vz0), p(a1, vz1), p(a0, vz1))
	}
	m.SetMat(MatMetal)
	m.Lathe(head.X, head.Y, head.Z-0.085, 0.02, [][2]float64{{0, 0.07}, {1, 0.065}}, 14, hexc(0xa8acb0), false)
	// 생명 유지 배낭과 관, 가슴 조종판(플레이어 색 단추)
	m.Box(-0.13, -0.075, 0.42, -0.06, 0.075, 0.6, suit.Scale(0.9), suit)
	m.Rod(v3(-0.08, 0.06, 0.6), head.Add(v3(-0.05, 0.04, -0.07)), 0.008, 0.008, 5, hexc(0x8a8e94))
	m.SetMat(MatFlat)
	cz := 0.52
	m.Face(hexc(0x3a3e44), v3(0.082, -0.04, cz-0.03), v3(0.082, 0.04, cz-0.03), v3(0.082, 0.04, cz+0.03), v3(0.082, -0.04, cz+0.03))
	for i, c := range []RGB{pc, hexc(0x40d060), hexc(0xd04030)} {
		y := -0.025 + 0.025*float64(i)
		m.Glow(c, v3(0.084, y-0.007, cz), v3(0.084, y+0.007, cz), v3(0.084, y, cz+0.012))
	}
	// 어깨 띠(플레이어 색)
	for _, y := range []float64{-0.09, 0.09} {
		m.SetMat(MatCloth)
		m.Lathe(0, y, 0.585, 0.03, [][2]float64{{0, 0.032}, {1, 0.03}}, 10, pc, false)
	}
	if nuke {
		// 방사능 표지 배낭 띠
		m.SetMat(MatFlat)
		m.Face(hexc(0xf0c820), v3(-0.131, -0.04, 0.48), v3(-0.131, 0.04, 0.48), v3(-0.131, 0.04, 0.55), v3(-0.131, -0.04, 0.55))
		m.Sphere(-0.132, 0, 0.515, 0.012, 6, hexc(0x141414))
	}
}

// laserGunMesh: weaponMesh(WGun)에서 부른다. kind 1 레이저 소총, 2 핵탄 발사기
func laserGunMesh(m *Mesh, kind int, c, d V3, s, swing float64) {
	m.SetMat(MatMetal)
	if kind == 2 {
		// 굵은 통에 원뿔 포구, 위에 조준경, 아래 손잡이
		m.Rod(c.Add(d.Mul(-0.14*s)), c.Add(d.Mul(0.26*s)), 0.03*s, 0.03*s, 12, hexc(0x5a6248))
		m.LatheAxis(c.Add(d.Mul(0.26*s)), d, 0.06*s, [][2]float64{{0, 0.032 * s}, {1, 0.045 * s}}, 12, hexc(0x4a5238), false)
		m.Rod(c.Add(d.Mul(-0.02*s)).Add(v3(0, 0, 0.04*s)), c.Add(d.Mul(0.1*s)).Add(v3(0, 0, 0.04*s)), 0.01*s, 0.01*s, 6, hexc(0x2a2a2a))
		m.SetMat(MatFlat)
		m.Face(hexc(0xf0c820), c.Add(d.Mul(0.0)).Add(v3(0, -0.031*s, 0)), c.Add(d.Mul(0.12*s)).Add(v3(0, -0.031*s, 0)), c.Add(d.Mul(0.12*s)).Add(v3(0, -0.031*s, 0.02*s)), c.Add(d.Mul(0.0)).Add(v3(0, -0.031*s, 0.02*s)))
		if swing > 0.6 {
			mz := c.Add(d.Mul(0.33 * s))
			m.Glow(hexc(0x9aff60), mz.Add(v3(0, -0.03*s, 0)), mz.Add(v3(0, 0.03*s, 0)), mz.Add(d.Mul(0.08*s)))
		}
		return
	}
	// 레이저 소총: 각진 몸통, 냉각 고리, 빛나는 방사구
	m.Box(c.X-0.05*s, c.Y-0.014*s, c.Z-0.016*s, c.X+0.08*s, c.Y+0.014*s, c.Z+0.02*s, hexc(0xe0e2e6), hexc(0xf0f2f4))
	m.Rod(c.Add(d.Mul(0.06*s)), c.Add(d.Mul(0.3*s)), 0.012*s, 0.009*s, 8, hexc(0x8a9098))
	for i := 0; i < 3; i++ {
		p := c.Add(d.Mul((0.12 + 0.05*float64(i)) * s))
		m.LatheAxis(p, d, 0.012*s, [][2]float64{{0, 0.018 * s}, {1, 0.018 * s}}, 10, hexc(0x3a3e44), false)
	}
	m.SetMat(MatFlat)
	tip := c.Add(d.Mul(0.31 * s))
	m.Glow(hexc(0xff4030), tip.Add(v3(0, -0.01*s, 0)), tip.Add(v3(0, 0.01*s, 0)), tip.Add(d.Mul(0.02*s)))
	if swing > 0.6 {
		m.Glow(hexc(0xff6050), tip.Add(v3(0, -0.03*s, 0)), tip.Add(v3(0, 0.03*s, 0)), tip.Add(d.Mul(0.1*s)))
	}
}

// zugMesh: 두 다리(무릎이 뒤로 굽는) 육중한 로봇, 넓은 몸통, 양팔 쌍열 블래스터, 플레이어 색 줄
