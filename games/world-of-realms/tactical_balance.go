package main

// 전술 전투 모드의 조정값. 밸런스를 바꿀 때는 이 파일만 고친다.

const (
	// 승리 점수
	tacScoreStart    = 500.0 // 팀마다 시작 점수
	tacDrainPerVP    = 0.45  // 승리 거점 수 차이 1마다 초당 감소
	tacDrainMajority = 0.12  // 전체 거점 수가 적은 쪽이 추가로 잃는 초당 점수

	// 거점
	tacCaptureRadius  = 6.0  // 점령 판정 반경(칸)
	tacCaptureSec     = 16.0 // 중립 거점을 한 분대가 점령하는 시간
	tacNeutralizeFrac = 0.4  // 적 거점은 이만큼 진행되면 먼저 중립이 된다
	tacEnemyCapMul    = 0.65 // 적 소유 거점은 점령이 느리다
	tacCaptureMaxMul  = 2.0  // 인원이 많을 때 최대 가속
	tacDecaySec       = 30.0 // 아무도 없을 때 진행도가 사라지는 시간

	// 시작 자원: 보급, 전략 물자, 지휘력
	tacStartSupply    = 420.0
	tacStartStrategic = 120.0
	tacStartCommand   = 20.0

	// 초당 수입
	tacBaseSupply     = 2.2
	tacPointSupply    = 1.0 // 보급 거점 하나
	tacVPSupply       = 0.3 // 승리 거점 하나
	tacBaseStrategic  = 0.6
	tacPointStrategic = 0.7 // 전략 거점 하나
	tacBaseCommand    = 0.10
	tacPointCommand   = 0.03 // 거점 하나(종류 무관)

	// 본부(기념물)와 본부 방어탑
	tacHQHPMul        = 5.0  // 기념물 기본 체력 배율
	tacHQArmor        = 10.0 // 근접·원거리 방어 추가
	tacHQDamageMul    = 0.45 // 본부가 받는 모든 피해 배율
	tacHQAtk          = 14.0
	tacHQRange        = 9.0
	tacHQArrows       = 4
	tacHQTowers       = 4
	tacTowerHPMul     = 3.0
	tacTowerAtkMul    = 1.8
	tacTowerRangeAdd  = 2.0
	tacTowerArrows    = 2
	tacTowerArmor     = 4.0
	tacBuildRadiusHQ  = 18.0 // 본부 둘레에 건물을 지을 수 있는 거리
	tacBuildRadiusPt  = 9.0  // 점령한 거점 둘레에 지을 수 있는 거리
	tacBuildSec       = 25.0 // 생산 건물 건설 시간
	tacTowerBuildSec  = 20.0
	tacFwdBuildSec    = 40.0
	tacMaxPerBuilding = 2 // 생산 건물 종류별 최대 수
	tacMaxTowers      = 6 // 직접 짓는 방어탑 최대 수
	tacMaxFwdBases    = 2

	// 분대
	tacSquadBudget    = 260.0 // 분대 크기 = 이 값 / 유닛 한 기 비용(역할별 범위로 자름)
	tacSquadCostMul   = 0.62  // 분대 비용 = 인원 × 한 기 비용 × 이 값
	tacReinforceMul   = 0.6   // 보충 한 명 비용 = 분대 비용의 인원당 몫 × 이 값
	tacReinforceSec   = 2.0   // 보충 한 명이 도착하는 간격
	tacSquadTrainBase = 10.0  // 분대 생산 시간 = 기본 + 인원 × 인원당
	tacSquadTrainPer  = 2.5
	tacSquadCapBase   = 6 // 분대 한도 = 기본 + (기술 단계-1)×단계당 + 점령 거점 수
	tacSquadCapTier   = 2
	tacSquadCapMax    = 16
	tacStartSquads    = 2

	// 퇴각·보충
	tacRetreatSpeed  = 1.35 // 퇴각 중 이동 속도 배율
	tacRetreatDamage = 0.6  // 퇴각 중 받는 피해 배율
	tacRetreatMaxSec = 75.0
	tacBaseRadius    = 9.0   // 본부·전진기지 가장자리에서 이 거리 안이면 보충 가능
	tacBaseHeal      = 0.015 // 본부·전진기지 근처에서 초당 회복(최대 체력 대비)

	// 숙련도: 4단계(0~3)
	tacVetHP     = 0.07 // 단계마다 체력
	tacVetAtk    = 0.06 // 단계마다 공격력
	tacVetReload = 0.03 // 단계마다 공격 간격 단축
	tacXPBldMul  = 0.3  // 건물에 준 피해는 경험치를 덜 준다

	// 기술 단계
	tacTier2Sec = 40.0
	tacTier3Sec = 60.0

	// 지휘관
	tacCommanderSec = 30.0
)

// 숙련도 단계에 필요한 누적 경험치(분대가 준 피해)
var tacVetXP = [3]float64{350, 1000, 2200}

var tacVetNames = [4]string{"신병", "숙련", "정예", "최정예"}

// 기술 단계 올리기 비용(보급, 전략 물자, 지휘력)
var tacTierCost = [2]Cost{{F: 260, G: 160, S: 40}, {F: 450, G: 340, S: 90}}

var tacCommanderCost = Cost{F: 150, G: 60, S: 40}

// 전술 전투에서 지을 수 있는 건물과 비용
var tacBuildMenu = []BKind{BBarracks, BArchery, BStable, BSiege, BTower, BTownCenter}

var tacBldCost = map[BKind]Cost{
	BBarracks:   {F: 150},
	BArchery:    {F: 160, G: 20},
	BStable:     {F: 180, G: 40},
	BSiege:      {F: 200, G: 120},
	BTower:      {F: 120, G: 40},
	BTownCenter: {F: 250, G: 80, S: 30}, // 전진기지
}

// 건물을 지을 수 있는 기술 단계(1~3)
var tacBldTier = map[BKind]int{BBarracks: 1, BArchery: 1, BStable: 1, BSiege: 2, BTower: 1, BTownCenter: 1}

// 난이도별 컴퓨터 수입 배율
var tacAIIncome = [4]float64{0.7, 0.9, 1.0, 1.15}
