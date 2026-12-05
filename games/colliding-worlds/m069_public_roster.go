package main

import "strconv"

var publicRoleTitles = map[Role]string{
	RWorker:     "현장 기술자",
	RTrooper:    "전열 사수",
	RHeavyInf:   "중장 선봉",
	RAntiArmor:  "장갑 관통수",
	RAntiAir:    "대공 척후병",
	RSniper:     "장거리 저격수",
	RMelee:      "근접 돌입병",
	RElite:      "특임 대원",
	RDuelist:    "결투 사범",
	RCaster:     "술식 지휘관",
	RMedic:      "구호 대원",
	RScout:      "길잡이",
	RMounted:    "기동 사수",
	RBeast:      "돌진수",
	RLightVeh:   "경기동대",
	RTank:       "중장 돌파대",
	RWalker:     "보행 척후대",
	RAssault:    "강습 선봉",
	RSuper:      "요새 파쇄대",
	RArtillery:  "곡사 포대",
	RMobileAA:   "기동 방공대",
	RFighter:    "요격 편대",
	RBomber:     "고공 타격대",
	RGunship:    "저공 지원대",
	RAirTrans:   "공수 수송대",
	RCapital:    "기함",
	RNavalLight: "연안 경비선",
	RNaval:      "원양 호위함",
	RNavalHeavy: "중함대 전투함",
	RNavalAA:    "방공 호위함",
	RTransport:  "상륙 수송선",
	RFisher:     "연안 어선",
	RTrader:     "교역 운송대",
	RDetector:   "탐지 관측대",
	RHero:       "특임 지휘관",
	RLeader:     "작전 사령관",
	RHerd:       "방목 가축",
	RSuicide:    "소모성 돌격대",
	RHarvester:  "중량 채집대",
}

var publicCodenames = [...]string{
	"서리",
	"불씨",
	"송곳니",
	"발톱",
	"혜성",
	"유성",
	"천둥",
	"번개",
	"폭풍",
	"회오리",
	"새벽",
	"황혼",
	"자정",
	"정오",
	"강철",
	"흑요",
	"청동",
	"백은",
	"황금",
	"호박",
	"비취",
	"홍옥",
	"청옥",
	"수정",
	"매",
	"독수리",
	"까마귀",
	"올빼미",
	"늑대",
	"곰",
	"멧돼지",
	"황소",
	"사슴",
	"여우",
	"범",
	"표범",
	"살쾡이",
	"독사",
	"전갈",
	"말벌",
	"상어",
	"고래",
	"거북",
	"학",
	"제비",
	"참새",
	"봉화",
	"등불",
	"횃불",
	"방패",
	"망치",
	"도끼",
	"창끝",
	"화살",
	"쐐기",
	"닻",
	"돛",
	"바위",
	"절벽",
	"협곡",
	"화산",
	"빙하",
	"사막",
	"밀림",
	"파도",
	"해일",
	"안개",
	"그림자",
	"메아리",
	"북극성",
	"샛별",
	"은하",
	"성운",
	"태양",
	"달",
	"일식",
	"극광",
	"섬광",
	"화염",
	"용암",
	"가시",
	"덩굴",
	"참나무",
	"소나무",
	"버들",
	"연꽃",
	"매화",
	"국화",
	"장미",
	"엉겅퀴",
	"철쭉",
	"용담",
	"천칭",
	"나침",
	"모루",
	"보루",
	"성문",
	"봉우리",
}

var publicTierMarks = [...]string{"", "", " II", " III", " IV", " V", " VI", " VII", " VIII"}

func publicCodenameOrder(key string) []int {
	h := uint32(2166136261)
	for i := 0; i < len(key); i++ {
		h ^= uint32(key[i])
		h *= 16777619
	}
	order := make([]int, len(publicCodenames))
	for i := range order {
		order[i] = i
	}
	for i := len(order) - 1; i > 0; i-- {
		h = h*1664525 + 1013904223
		j := int(h>>8) % (i + 1)
		order[i], order[j] = order[j], order[i]
	}
	return order
}

func publicRosterTitles(f *SFFaction) {
	type family struct {
		role Role
		line string
	}
	type series struct{ code, tier int }
	lanes := map[family]series{}
	next := map[Role]int{}
	order := publicCodenameOrder(f.Key)
	cursor := 0
	taken := map[string]bool{}
	pick := func(role Role) string {
		for tries := 0; tries < len(order); tries++ {
			name := publicCodenames[order[cursor%len(order)]] + " " + publicRoleTitles[role]
			cursor++
			if !taken[name] {
				taken[name] = true
				return name
			}
		}
		return publicCodenames[order[0]] + " " + publicRoleTitles[role]
	}
	stems := map[family]string{}
	for _, u := range f.Units {
		if u.U == nil {
			continue
		}
		line := u.Line
		if line == "" {
			line = u.Key
		}
		group := family{u.Role, line}
		entry, ok := lanes[group]
		if !ok {
			next[u.Role]++
			entry.code = next[u.Role]
		}
		entry.tier++
		stem, ok := stems[group]
		if !ok {
			stem = pick(u.Role)
			stems[group] = stem
		}
		title := stem
		if entry.tier < len(publicTierMarks) {
			title += publicTierMarks[entry.tier]
		} else {
			title += " " + strconv.Itoa(entry.tier)
		}
		if special, ok := publicChassisTitles[u.Key]; ok {
			title = special
		}
		u.Name = title
		// 역할 표지(어선·교역·수송선·가축 등)는 규칙과 AI 가 알아보는 공통 이름이라 그대로 둔다.
		// 2.5.2-public.9 이전에는 이것까지 덮어써서 어선이 고기를 못 잡고, 교역이 안 되고, AI 가 수송선을 못 알아봤다.
		if !publicRoleInt[u.U.Int] {
			u.U.Int = "unit-" + strconv.Itoa(u.ID)
		}
		u.U.Name = title
		u.U.Desc = f.Name + " · " + publicRoleTitles[u.Role]
		if d := publicRoleDescs[u.Role]; d != "" {
			u.U.Desc += " — " + d
		}
		u.Desc = u.U.Desc
		u.Note = ""
		u.Src = f.Origin
		lanes[group] = entry
	}
}

var publicRoleInt = map[string]bool{
	"h_fishing_skiff": true, "h_merchant_sailer": true, "h_trade_wagon": true, "h_troop_ferry": true, "h_supply_cart": true, "SHEEP": true,
}

// publicRoleDescs: one short line per role, appended to unit descriptions.
var publicRoleDescs = map[Role]string{
	RWorker:     "건물을 짓고 자원을 모은다.",
	RTrooper:    "값싸고 쓰임새가 넓은 기본 원거리 보병.",
	RHeavyInf:   "단단한 갑옷으로 전열을 버틴다.",
	RAntiArmor:  "기갑과 대형 표적에 강하다.",
	RAntiAir:    "공중 표적을 떨어뜨린다.",
	RSniper:     "먼 거리에서 보병을 저격한다.",
	RMelee:      "가까이 붙어 싸우는 돌격 보병.",
	RElite:      "적은 수로 큰 몫을 하는 정예.",
	RDuelist:    "한 명씩 상대를 쓰러뜨리는 검객.",
	RCaster:     "술식으로 넓은 범위를 다룬다.",
	RMedic:      "다친 아군을 치료한다.",
	RScout:      "빠르게 앞서 나가 정찰한다.",
	RMounted:    "탈것에 올라 빠르게 치고 빠진다.",
	RBeast:      "큰 짐승이 적진을 들이받는다.",
	RLightVeh:   "빠르고 가벼운 기동 차량.",
	RTank:       "두꺼운 장갑의 주력 전투 병기.",
	RWalker:     "걸어서 험지를 넘는 병기.",
	RAssault:    "적 방어선을 정면으로 뚫는다.",
	RSuper:      "전장을 압도하는 초대형 병기.",
	RArtillery:  "먼 거리에서 건물과 진지를 부순다.",
	RMobileAA:   "부대를 따라다니며 하늘을 지킨다.",
	RFighter:    "적 공중 유닛을 요격한다.",
	RBomber:     "하늘에서 지상 목표를 강타한다.",
	RGunship:    "낮게 떠서 지상군을 지원한다.",
	RAirTrans:   "병력을 하늘로 실어 나른다.",
	RCapital:    "함대를 이끄는 거대한 기함.",
	RNavalLight: "해안을 지키는 빠른 경함.",
	RNaval:      "바다에서 싸우는 주력 함선.",
	RNavalHeavy: "강한 화력의 대형 전투함.",
	RNavalAA:    "함대의 하늘을 지킨다.",
	RTransport:  "병력을 바다 건너 실어 나른다.",
	RFisher:     "바다에서 식량을 거둔다.",
	RTrader:     "교역로를 오가며 금을 번다.",
	RDetector:   "숨은 적을 찾아낸다.",
	RHero:       "전투를 이끄는 이름난 영웅.",
	RLeader:     "주변 부대를 지휘한다.",
	RHerd:       "잡아서 식량으로 쓴다.",
	RSuicide:    "몸을 던져 큰 피해를 준다.",
	RHarvester:  "많은 자원을 한 번에 실어 온다.",
}
