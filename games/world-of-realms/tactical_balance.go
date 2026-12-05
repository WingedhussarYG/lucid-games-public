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
	tacHQHPMul     = 5.0  // 기념물 기본 체력 배율
	tacHQArmor     = 10.0 // 근접·원거리 방어 추가
	tacHQDamageMul = 0.45 // 본부가 받는 모든 피해 배율
	// 3차: 고립된 본부(내 편 승리 거점 0, 상대 편 1 이상)
	tacHQIsolatedMul    = 1.6 // 고립된 본부가 받는 피해 배율(평소 tacHQDamageMul)
	tacTowerIsolatedMul = 1.5 // 고립된 본부의 방어탑이 받는 피해 배율(평소 1)
	tacIsolatedFireMul  = 0.1 // 고립된 본부와 그 방어탑의 사격 피해 배율
	tacHQAtk            = 14.0
	tacHQRange          = 9.0
	tacHQArrows         = 4
	tacHQTowers         = 4
	tacTowerHPMul       = 3.0
	tacTowerAtkMul      = 1.8
	tacTowerRangeAdd    = 2.0
	tacTowerArrows      = 2
	tacTowerArmor       = 4.0
	tacBuildRadiusHQ    = 18.0 // 본부 둘레에 건물을 지을 수 있는 거리
	tacBuildRadiusPt    = 9.0  // 점령한 거점 둘레에 지을 수 있는 거리
	tacBuildSec         = 25.0 // 생산 건물 건설 시간
	tacTowerBuildSec    = 20.0
	tacFwdBuildSec      = 40.0
	tacMaxPerBuilding   = 2 // 생산 건물 종류별 최대 수
	tacMaxTowers        = 6 // 직접 짓는 방어탑 최대 수
	tacMaxFwdBases      = 2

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

	// ---- 2차: 사기 ----
	tacMoraleShaken        = 50.0 // 사기가 이 아래로 내려가면 동요(공격 속도·명중이 떨어지기 시작)
	tacMoraleBreak         = 20.0 // 이 아래로 내려가면 붕괴: 스스로 퇴각한다
	tacMoraleRally         = 45.0 // 퇴각을 마친 분대의 사기는 적어도 이만큼으로 돌아온다
	tacMoraleDeath         = 50.0 // 분대원 전원을 잃을 때 깎이는 총량(한 명을 잃으면 이 값 / 정원)
	tacMoraleDamage        = 25.0 // 분대 전체 체력만큼 피해를 받을 때 깎이는 양
	tacMoraleSideMul       = 1.6  // 측면에서 받은 피해가 사기를 깎는 배율
	tacMoraleRearMul       = 2.2  // 후방에서 받은 피해가 사기를 깎는 배율
	tacMoraleOutnumber     = 1.5  // 둘레의 적 전력이 아군의 이 배 이상이면 수적 열세
	tacMoraleOutnumberLoss = 2.0  // 수적 열세로 싸우는 동안 초당 깎이는 사기
	tacMoraleNearRadius    = 9.0  // 수적 열세·이웃 분대 전멸을 따지는 거리(칸)
	tacMoraleCmdDeath      = 18.0 // 지휘관이 쓰러지면 모든 분대가 잃는 사기
	tacMoraleCmdDeathNear  = 32.0 // 지휘관 곁(지휘 반경 안)에 있던 분대가 잃는 사기
	tacMoraleSquadLost     = 12.0 // 가까이 있던 아군 분대가 전멸하면 잃는 사기
	tacMoraleCalmSec       = 5.0  // 이만큼 피해를 받지 않으면 전투 밖으로 본다
	tacMoraleRecover       = 2.5  // 전투 밖에서 초당 회복
	tacMoraleBaseRecover   = 5.0  // 본부·전진기지 근처에서 추가 회복
	tacMoraleCmdRecover    = 2.5  // 지휘관 곁에서 추가 회복
	tacMoraleCmdRadius     = 8.0  // 지휘 반경(칸)
	tacMoraleCmdShield     = 0.75 // 지휘관 곁에서는 사기가 이 배율로 덜 깎인다
	tacMoraleVetShield     = 0.10 // 숙련도 한 단계마다 사기가 덜 깎이는 비율
	tacShakenRate          = 0.25 // 사기가 붕괴 직전일 때 공격 속도 감소(동요 구간에서 0부터 차츰 커진다)
	tacShakenMiss          = 0.20 // 사기가 붕괴 직전일 때 원거리 공격이 추가로 빗나갈 확률

	// ---- 2차: 엄폐(원거리 피해만 줄인다) ----
	tacCoverLightMul   = 0.85 // 가벼운 엄폐: 숲·건물에서 두 칸 안, 또는 굴곡진 땅
	tacCoverHeavyMul   = 0.70 // 든든한 엄폐: 숲·바위·건물 바로 옆
	tacCoverSlope      = 14   // 이웃 칸과 높이 차가 이만큼이면 굴곡진 땅(높이 0~255)
	tacCoverPointBlank = 2.5  // 이 거리 안에서 쏘면 엄폐가 듣지 않는다

	// ---- 2차: 측후방 피해 ----
	tacFlankFrontCos = 0.30  // 분대가 보는 방향과 공격 방향의 코사인이 이 이상이면 정면
	tacFlankRearCos  = -0.50 // 이 이하이면 후방, 그 사이는 측면
	tacFlankSideDmg  = 0.15  // 측면 추가 피해
	tacFlankRearDmg  = 0.30  // 후방 추가 피해
	tacFlankShowSec  = 1.4   // 측후방 피격 표시가 떠 있는 시간

	// ---- 2차: 진형 ----
	tacWallSpeed       = 0.75 // 방패벽: 이동 속도 배율
	tacWallFrontRanged = 0.60 // 방패벽: 정면에서 날아온 원거리 피해 배율
	tacWedgeCharge     = 1.35 // 쐐기: 돌격 중 근접 피해 배율
	tacWedgeChargeSec  = 3.0  // 쐐기: 첫 타격 뒤 돌격 효과가 이어지는 시간
	tacWedgeRearmSec   = 8.0  // 쐐기: 이만큼 근접 공격을 쉬어야 다시 돌격할 수 있다
	tacWedgeFlankMul   = 1.5  // 쐐기: 측후방 추가 피해가 이 배로 커진다
	tacWedgeShock      = 1.5  // 쐐기: 돌격 타격이 상대 사기를 깎는 배율
	tacFormMinAlive    = 2    // 진형 효과는 이 인원 이상 살아 있을 때만
	tacFormSwitchSec   = 1.5  // 진형을 바꾸면 이만큼 공격을 쉰다

	// ---- 2차: 특수 거점 ----
	tacMaxPoints      = 13    // 거점 최대 수(특수 거점 포함)
	tacWatchVision    = 14.0  // 감시탑: 주인 편이 보는 반경(칸)
	tacHospitalRadius = 9.0   // 치료소: 치료 반경(칸)
	tacHospitalHeal   = 0.012 // 치료소: 전투 밖 분대의 초당 회복(최대 체력 대비)
	tacHospitalMorale = 2.0   // 치료소: 전투 밖 분대의 초당 사기 추가 회복

	// ---- 2차: 열세 보정(점수가 크게 뒤진 편) ----
	tacComebackGap       = 100.0 // 선두와 승리 점수 차가 이만큼 벌어지면 보정이 시작된다
	tacComebackFull      = 250.0 // 이만큼 벌어지면 보정이 최대가 된다
	tacComebackDrain     = 0.15  // 최대 보정일 때 점수 감소가 줄어드는 비율
	tacComebackReinforce = 0.25  // 최대 보정일 때 보충 비용이 줄어드는 비율

	// ---- 2차: 컴퓨터 지휘 ----
	tacAIAssaultRatio  = 1.6   // 내 전력이 상대의 이 배 이상이면 본부를 친다(4차: 내 편이 모든 거점을 가졌을 때만)
	tacAIAssaultKeep   = 1.1   // 치던 중에는 이 배 이상이면 계속한다
	tacAIAssaultHQLow  = 0.5   // 상대 본부 체력이 이 비율 아래면 조금만 우세해도(계속 기준) 끝내러 간다
	tacAIAssaultMaxSec = 600.0 // 지금 병력으로 본부를 부수는 데 이보다 오래 걸리면(또는 점수로 이기는 것보다 느리면) 치지 않는다
	tacAISiegeDPS      = 2.5   // 본부에 초당 이만큼 피해를 주는 분대를 공성 분대로 센다
	tacAIAssaultEff    = 0.4   // 본부 공격의 실제 화력 비율(다친 분대가 물러났다 돌아오는 몫을 뺀 어림값)
	tacAISiegeGoal     = 10    // 본부를 칠 만할 때 모으는 공성 분대 수
	tacAISiegeKeepSec  = 150.0 // 한 번 모으기로 하면 이 시간 동안은 계속 모은다
	tacAIFlankSide     = 8.0   // 우회 분대가 거점 옆으로 돌아가는 거리(칸)
	tacAICoverRadius   = 4.0   // 거점을 지킬 때 엄폐 자리를 찾는 반경(칸)
	tacAIMoraleRetreat = 32.0  // 컴퓨터(보통 이상)는 사기가 이 아래로 내려가면 붕괴 전에 물린다

	// ---- 3차: 컴퓨터가 이긴 판을 본부 파괴로 끝내기 ----
	tacAIFinishMinSec    = 300.0 // 이보다 이른 때는 끝내기에 들어가지 않는다(초반에 본부로 달려들지 않게)
	tacAIFinishRatio     = 1.5   // 내 전력이 상대의 이 배 이상이고
	tacAIFinishLead      = 80.0  // 승리 거점이 더 많거나 승리 점수가 이만큼 앞서면 끝내기에 들어간다
	tacAIFinishKeepSec   = 180.0 // 한 번 들어가면 이 시간 동안은(우세가 이어지는 한) 끝내기를 이어 간다
	tacAIFinishMaxSec    = 600.0 // 끝내기에서는 본부를 부수는 어림 시간이 이 안이면 점수 소진과 상관없이 친다
	tacAIPrepSiege       = 4     // 앞서 가기 시작하면 끝내기에 대비해 미리 갖추는 공성 분대 수
	tacAIPrepRatio       = 1.15  // 미리 갖추기: 내 전력이 상대의 이 배 이상일 때
	tacAIPrepLeadSec     = 120.0 // 미리 갖추기는 끝내기에 들어갈 수 있는 때보다 이만큼 일찍 시작할 수 있다
	tacAIFinishRetreatHP = 0.15  // 끝내기에서 들이친 분대는 체력이 이 비율 아래일 때만 물린다
	tacAIFinishSiegeMin  = 3     // 끝내기에서 본부를 치기 시작했으면 공성 분대가 이만큼 남아 있는 한 계속 친다
	tacAIStageDist       = 16.0  // 본부 공격 집결지: 본부 가장자리에서 이만큼 떨어진 곳(본부·방어탑 사거리 밖)
	tacAIStageRadius     = 7.0   // 집결지에서 이 거리 안이면 모인 것으로 본다
	tacAIStageShare      = 0.7   // 공격조의 이 비율이 모이면 출발한다
	tacAIStageMaxSec     = 75.0  // 이만큼 기다리면 절반만 모여도 출발한다
	tacAIRegroupSec      = 45.0  // 출발하고 이만큼 지났는데
	tacAIRegroupShare    = 0.3   // 본부 앞에서 싸우는 분대가 공격조의 이 비율보다 적으면 다시 집결지로 모인다
)

// 진형을 쓸 수 있는 분대 종류
var tacWallCats = map[string]bool{"infantry": true}
var tacWedgeCats = map[string]bool{"infantry": true, "cavalry": true, "camel": true, "elephant": true}

// 컴퓨터가 거점 종류를 얼마나 값지게 보는지(보급, 전략, 승리, 감시탑, 치료소)
var tacKindWeight = [5]float64{1.0, 1.25, 2.0, 0.8, 1.0}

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
