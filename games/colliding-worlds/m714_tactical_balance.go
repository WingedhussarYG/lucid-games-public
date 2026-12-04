package main

// 전술 전투 모드의 조정값. 밸런스를 바꿀 때는 이 파일만 고친다.

const (
	// 승리 점수
	tacScoreStart    = 500.0 // 팀마다 시작 점수
	tacDrainPerVP    = 0.45  // 승리 거점 수 차이 1마다 초당 감소
	tacDrainMajority = 0.12  // 전체 거점 수가 적은 쪽이 추가로 잃는 초당 점수

	// 거점
	tacPointsMin      = 5    // 지도에 놓는 거점 수(최소~최대)
	tacPointsMax      = 9    //
	tacFairTol        = 6.0  // 같은 묶음의 거점이 각자 본부에서 떨어진 거리 차이 허용값(칸)
	tacCaptureRadius  = 6.0  // 점령 판정 반경(칸)
	tacCaptureSec     = 16.0 // 중립 거점을 한 분대가 점령하는 시간
	tacNeutralizeFrac = 0.4  // 적 거점은 이만큼 진행되면 먼저 중립이 된다
	tacEnemyCapMul    = 0.65 // 적 소유 거점은 점령이 느리다
	tacCaptureMaxMul  = 2.0  // 인원이 많을 때 최대 가속
	tacDecaySec       = 30.0 // 아무도 없을 때 진행도가 사라지는 시간

	// 시작 자원: 보급 물자, 전략 물자, 지휘력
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

	// 본부(기념물)와 본부 방어 시설
	tacHQHPMul        = 5.0  // 기념물 기본 체력 배율
	tacHQArmor        = 10.0 // 근접·원거리 방어 추가
	tacHQDamageMul    = 0.45 // 본부가 받는 모든 피해 배율
	tacHQAtk          = 16.0 // 본부 자체 사격(지상·공중 모두)
	tacHQRange        = 9.0
	tacHQShots        = 4
	tacHQTowers       = 4 // 본부 귀퉁이의 대지 방어탑
	tacHQAATowers     = 2 // 본부 옆의 대공 방어 시설
	tacTowerHPMul     = 3.0
	tacTowerAtkMul    = 1.8
	tacTowerRangeAdd  = 2.0
	tacTowerShots     = 2
	tacTowerArmor     = 4.0
	tacBuildRadiusHQ  = 20.0 // 본부 둘레에 건물을 지을 수 있는 거리
	tacBuildRadiusPt  = 9.0  // 점령한 거점 둘레에 지을 수 있는 거리
	tacBuildSec       = 25.0 // 생산 건물 건설 시간
	tacTowerBuildSec  = 20.0
	tacFwdBuildSec    = 40.0
	tacMaxPerBuilding = 2 // 생산 건물 종류별 최대 수
	tacMaxTowers      = 6 // 직접 짓는 방어 시설 최대 수(대지·대공 합계)
	tacMaxFwdBases    = 2

	// 분대
	tacSquadBudget    = 260.0 // 분대 크기 = 이 값 / 유닛 한 기 비용(역할별 범위로 자름)
	tacSquadCostMul   = 0.62  // 분대 비용 = 인원 × 한 기 비용 × 이 값
	tacBigHP          = 400.0 // 한 기 체력이 이 이상이면 분대는 많아야 2기
	tacHugeHP         = 900.0 // 이 이상(초대형)은 1기
	tacHugeRadius     = 1.5   // 몸집이 이 이상이어도 1기
	tacSoloCostMul    = 0.8   // 1기 분대의 비용 배율(분대 할인 대신)
	tacMinSupplyFrac  = 0.35  // 분대 값에서 보급 물자가 차지하는 최소 비율
	tacFreeUnitMin    = 60.0  // 원래 값이 0인 유닛의 한 기 값: 체력 × 아래 값(최소 이 값)
	tacFreeUnitPerHP  = 0.5
	tacMaxHuge        = 2    // 초대형 분대 동시 보유 한도
	tacReinforceMul   = 0.6  // 보충 한 명 비용 = 분대 비용의 인원당 몫 × 이 값
	tacReinforceSec   = 2.0  // 보충 한 명이 도착하는 간격
	tacSquadTrainBase = 10.0 // 분대 생산 시간 = 기본 + 인원 × 인원당 (+ 초대형 추가)
	tacSquadTrainPer  = 2.5
	tacHugeTrainAdd   = 25.0
	tacSquadCapBase   = 6 // 분대 한도 = 기본 + (기술 단계-1)×단계당 + 점령 거점 수
	tacSquadCapTier   = 2
	tacSquadCapMax    = 16
	tacStartSquads    = 2

	// 퇴각·보충
	tacRetreatSpeed  = 1.35 // 퇴각 중 이동 속도 배율
	tacRetreatDamage = 0.6  // 퇴각 중 받는 피해 배율
	tacRetreatMaxSec = 75.0
	tacBaseRadius    = 9.0   // 본부·전진 기지 가장자리에서 이 거리 안이면 보충 가능
	tacBaseHeal      = 0.015 // 본부·전진 기지 근처에서 초당 회복(최대 체력 대비)

	// 숙련도: 4단계(0~3)
	tacVetHP     = 0.07 // 단계마다 체력
	tacVetAtk    = 0.06 // 단계마다 공격력
	tacVetReload = 0.03 // 단계마다 공격 간격 단축
	tacXPBldMul  = 0.3  // 건물에 준 피해는 경험치를 덜 준다

	// 기술 단계
	tacTier2Sec  = 40.0
	tacTier3Sec  = 60.0
	tacHugeTier  = 3 // 초대형·특수 조건(고급 기술 시설·유물) 유닛을 쓸 수 있는 단계
	tacHeavyTier = 2 // 기갑·항공 시설을 지을 수 있는 단계

	// 지휘관
	tacCommanderSec = 30.0
)

// 숙련도 단계에 필요한 누적 경험치(분대가 준 피해)
var tacVetXP = [3]float64{350, 1000, 2200}

var tacVetNames = [4]string{"신병", "숙련", "정예", "최정예"}

// 기술 단계 올리기 비용(보급 물자, 전략 물자, 지휘력)
var tacTierCost = [2]Cost{{F: 260, G: 160, S: 40}, {F: 450, G: 340, S: 90}}

var tacCommanderCost = Cost{F: 150, G: 60, S: 40}

// 전술 전투에서 지을 수 있는 건물(진영 계열과 상관없이 같다)과 비용.
// 생산 건물 넷은 유닛 역할로 나눈다: 보병 / 기동(기병·경차량) / 기갑·포병(대형 괴수 포함) / 항공(비행 유닛).
var tacBuildMenu = []BKind{BBarracks, BStable, BSiege, BAirbase, BTower, BDefAir, BTownCenter}

var tacBldCost = map[BKind]Cost{
	BBarracks:   {F: 150},
	BStable:     {F: 180, G: 40},
	BSiege:      {F: 220, G: 120},
	BAirbase:    {F: 220, G: 140},
	BTower:      {F: 120, G: 40},
	BDefAir:     {F: 120, G: 50},
	BTownCenter: {F: 250, G: 80, S: 30}, // 전진 기지
}

// 건물을 지을 수 있는 기술 단계(1~3)
var tacBldTier = map[BKind]int{BBarracks: 1, BStable: 1, BSiege: tacHeavyTier, BAirbase: tacHeavyTier, BTower: 1, BDefAir: 1, BTownCenter: 1}

// 난이도별 컴퓨터 수입 배율
var tacAIIncome = [4]float64{0.7, 0.9, 1.0, 1.15}

// 거점 자리: 본부→지도 가운데 방향(앞)과 그 왼쪽(옆) 거리, 본부~가운데 거리에 대한 비율. 플레이어마다 같은 상대 위치에 놓는다.
var tacSlots = []struct {
	Fwd, Side float64
	Kind      int
}{
	{0.34, 0.26, tacSupply},
	{0.80, -0.50, tacStrategic},
	{0.62, 0.62, tacVictory},
	{0.12, -0.42, tacSupply},
}

// 위 자리에 놓지 못해 거점이 모자랄 때 차례로 써 보는 자리(앞, 옆)
var tacSpareSlots = [][2]float64{{0.5, 0.3}, {0.5, -0.3}, {0.22, 0.3}, {0.22, -0.3}, {0.75, 0.18}, {0.75, -0.18}, {0.38, 0}, {0.66, 0}, {0.3, 0.55}, {0.3, -0.55}}
