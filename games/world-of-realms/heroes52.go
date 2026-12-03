package main

// 캠페인 전용 유닛: 독립 ID·이름·외형을 가지며 일반 생산 목록에는 넣지 않는다.
type campaignHeroDef struct {
	ID, Base  int
	Name, Key string
}

var campaignHeroes52 = []campaignHeroDef{
	{95100, 38, "잔 다르크", "hero_joan"},
	{95101, 38, "바이바르스", "hero_baybars"},
	{95102, 38, "쿠투즈", "hero_qutuz"},
	{95103, 38, "전 자재", "hero_quanzicai"},
	{95104, 77, "왕견", "hero_wangjian"},
	{95105, 38, "여문환", "hero_luwenhuan"},
	{95106, 38, "가사도", "hero_jiasidao"},
	{95107, 38, "문천상", "hero_wentianxiang"},
	{95108, 21, "장세걸의 기함", "hero_zhangshijie_ship"},
	{95109, 38, "쩐흥다오", "hero_tranhungdao"},
	{95110, 38, "쩐꽝카이", "hero_tranquangkhai"},
	{95111, 38, "양규", "hero_yanggyu"},
	{95112, 38, "강조", "hero_kangjo"},
	{95113, 38, "강감찬", "hero_ganggamchan"},
	{95114, 38, "강민첨", "hero_gangmincheom"},
	{95115, 38, "현종", "hero_hyeonjong"},
	{95116, 38, "악비", "hero_yuefei"},
	{95117, 38, "악운", "hero_yueyun"},
	{95118, 1132, "나레수안", "hero_naresuan"},
	{95119, 1132, "에카톳사롯", "hero_ekathotsarot"},
	{95120, 38, "로버트 브루스", "hero_bruce"},
	{95121, 77, "제임스 더글러스", "hero_douglas"},
	{95122, 77, "토머스 랜돌프", "hero_randolph"},
	{95123, 38, "월터 스튜어트", "hero_walter_stewart"},
	{95124, 38, "에드워드 브루스", "hero_edward_bruce"},
	{95125, aCavalry, "광개토대왕", "hero_gwanggaeto56"},
	{95126, aCavalry, "고구려 원정대장", "hero_gog_general56"},
	{95127, aCavalry, "고구려 수비대장", "hero_gog_defender56"},
	{95128, aLongSword, "요동성주", "hero_liaodong56"},
	{95129, aCavalry, "고건무", "hero_gogeonmu56"},
	{95130, aCavalry, "을지문덕", "hero_eulji56"},
	{95131, aLongSword, "안시성주", "hero_ansi56"},
	{95132, aCavalry, "연개소문", "hero_yeon56"},
	{95133, aCavalry, "김인문", "hero_kiminmun56"},
	{95134, aCavalry, "문무왕", "hero_munmu56"},
	{95135, aTrireme, "아그리파의 기함", "hero_agrippa56"},
	{95136, aCavalry, "안토니우스 프리무스", "hero_primus56"},
	{95137, aLongSword, "로마 호송대장", "hero_roman_escort56"},
	{95138, aCavalry, "아우렐리아누스", "hero_aurelian56"},
	{95139, aPriest, "제갈량", "hero_zhuge56"},
	{95140, aCavalry, "강유", "hero_jiangwei56"},
	{95141, aLongSword, "왕평", "hero_wangping56"},
	{95142, aPriest, "양의", "hero_yangyi56"},
	{95143, aCavalry, "연남건", "hero_namgeon56"},
	{95144, aCavalry, "아신왕", "hero_asin56"},
	{95145, aCavalry, "제노비아", "hero_zenobia56"},
	{95146, aCavalry, "유장", "hero_liuzhang56"},
	{95147, aCavalry, "맹획", "hero_menghuo56"},
	{95148, 692, "라그나르 로드브로크", "hero_ragnar59"},
	{95149, 75, "이바르", "hero_ivar59"},
	{95150, 692, "할프단", "hero_halfdan59"},
	{95151, 75, "구스룸", "hero_guthrum59"},
}

func addCampaignHeroes52() {
	for _, h := range campaignHeroes52 {
		b := GD.Units[h.Base]
		if b == nil {
			continue
		}
		u := *b
		u.ID, u.Name = h.ID, h.Name
		u.Time = 0
		u.Cost = Cost{}
		u.Desc = "캠페인 전용 영웅. 이름과 지휘 깃발로 구분되며 임무의 보호 조건을 확인해야 합니다."
		GD.Units[h.ID] = &u
		unitKeys[h.Key] = h.ID
	}
}
func campaignHeroID(name string) int {
	for _, h := range campaignHeroes52 {
		if h.Name == name {
			return h.ID
		}
	}
	return 0
}
func campaignHeroLook(u *UnitData, l *Look) {
	if u.ID >= 95100 && u.ID <= 95151 {
		l.Cape = true
		l.Elite = true
		l.Plume = true
		if u.ID == 95100 {
			l.Helm = HelmNone
			l.Armor = 1
			l.Shield = 0
			l.Weapon = WSword
		}
	}
	if u.ID == 95139 || u.ID == 95142 {
		l.Helm = HelmNone
		l.Plume = false
		l.Robe = true
		l.Shield = 0
		l.Weapon = WStaff
	}
	if isKrabi(u) {
		l.Mount = MFoot
		l.Weapon = WSword
		l.Shield = 0
		l.Armor = .35
		l.Helm = HelmNone
		l.Cape = false
	}
	if u.ID == elephantGunID || u.ID == elephantGunEliteID {
		l.Mount = MElephant
		l.Howdah = 1
		l.Weapon = WGun
		l.Scale = 1
	}
	if u.ID == sanghaID {
		l.Mount = MElephant
		l.Howdah = 0
		l.Weapon = WStaff
		l.Robe = true
		l.Helm = HelmNone
		l.Scale = .85
	}
}
func campaignHeroDecoration(m *Mesh, u *UnitData, pc RGB) {
	if u.ID >= 95100 && u.ID <= 95151 && u.Cat != "ship" {
		c := pc
		if u.ID == 95100 {
			c = hexc(0xf4eee0)
		}
		z := .78
		if u.Cat == "elephant" {
			z = 1.4
		}
		m.Begin(3)
		m.Flag(-.12, .12, z, .55, c)
		if u.ID == 95100 {
			m.Rod(v3(-.12, .12, z+.42), v3(-.12, .12, z+.66), .008, .008, 4, hexc(0xc5a54a))
		}
	}
	if isKrabi(u) {
		m.Begin(3)
		m.Rod(v3(.07, .13, .3), v3(.30, .17, .65), .009, .004, 4, hexc(0xd9dedc))
	}
}
