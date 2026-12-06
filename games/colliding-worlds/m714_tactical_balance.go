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

	// ---- 2차: 제압(분대마다 0~100, 높을수록 몰린 상태) ----
	tacSupPinned       = 50.0 // 제압이 이 이상이면 위축: 공격 속도·명중이 떨어지기 시작한다
	tacSupBroken       = 80.0 // 이 이상이면 와해: 스스로 퇴각한다
	tacSupRally        = 55.0 // 퇴각을 마친 분대의 제압은 많아야 이만큼으로 내려온다
	tacSupDeath        = 50.0 // 분대원 전원을 잃을 때 오르는 총량(한 기를 잃으면 이 값 / 정원)
	tacSupDamage       = 25.0 // 분대 전체 체력(보호막 포함)만큼 피해를 받을 때 오르는 양
	tacSupSideMul      = 1.6  // 측면에서 받은 피해가 제압을 올리는 배율
	tacSupRearMul      = 2.2  // 후방에서 받은 피해가 제압을 올리는 배율
	tacSupOutnumber    = 1.5  // 둘레의 적 전력이 아군의 이 배 이상이면 수적 열세
	tacSupOutnumberSec = 2.0  // 수적 열세로 싸우는 동안 초당 오르는 양
	tacSupNearRadius   = 9.0  // 수적 열세·이웃 분대 전멸을 따지는 거리(칸)
	tacSupCmdDeath     = 18.0 // 지휘관이 쓰러지면 모든 분대에 오르는 양
	tacSupCmdDeathNear = 32.0 // 지휘관 곁(지휘 반경 안)에 있던 분대에 오르는 양
	tacSupSquadLost    = 12.0 // 가까이 있던 아군 분대가 전멸하면 오르는 양
	tacSupCalmSec      = 5.0  // 이만큼 피해를 받지 않으면 전투 밖으로 본다
	tacSupRecover      = 2.5  // 전투 밖에서 초당 내려가는 양
	tacSupBaseRecover  = 5.0  // 본부·전진 기지 근처에서 추가로 내려가는 양
	tacSupCmdRecover   = 2.5  // 지휘관 곁에서 추가로 내려가는 양
	tacSupCmdRadius    = 8.0  // 지휘 반경(칸)
	tacSupCmdShield    = 0.75 // 지휘관 곁에서는 제압이 이 배율로 덜 오른다
	tacSupVetShield    = 0.10 // 숙련도 한 단계마다 제압이 덜 오르는 비율
	tacSupHugeMul      = 0.5  // 초대형 분대는 제압이 이 배율로 덜 오른다
	tacSupAAMul        = 1.5  // 대공 무기에 맞은 비행 분대는 제압이 이 배율로 더 오른다
	tacPinnedRate      = 0.25 // 와해 직전일 때 공격 속도 감소(위축 구간에서 0부터 차츰 커진다)
	tacPinnedMiss      = 0.20 // 와해 직전일 때 원거리 공격이 추가로 빗나갈 확률

	// ---- 2차: 엄폐(원거리 피해만 줄인다) ----
	tacCoverLightMul   = 0.85 // 가벼운 엄폐: 숲·구조물·건물에서 두 칸 안, 또는 비탈
	tacCoverHeavyMul   = 0.70 // 든든한 엄폐: 숲·거대 구조물·다 지은 건물 바로 옆
	tacCoverSlope      = 0.3  // 이웃 칸과 땅 높이 차가 이만큼(칸)이면 비탈(높낮이가 있는 도시·지형 지도에서만)
	tacCoverPointBlank = 2.5  // 이 거리 안에서 쏘면 엄폐가 듣지 않는다
	tacCoverRange      = 1.5  // 사거리가 이 이상인 공격을 원거리로 본다

	// ---- 2차: 측후방 피해 ----
	tacFlankFrontCos = 0.30  // 분대가 보는 방향과 공격 방향의 코사인이 이 이상이면 정면
	tacFlankRearCos  = -0.50 // 이 이하이면 후방, 그 사이는 측면
	tacFlankSideDmg  = 0.15  // 측면 추가 피해
	tacFlankRearDmg  = 0.30  // 후방 추가 피해
	tacFlankShowSec  = 1.4   // 측후방 피격 표시가 떠 있는 시간

	// ---- 2차: 대열 ----
	tacWallSpeed       = 0.75 // 방벽 대열: 이동 속도 배율
	tacWallFrontRanged = 0.60 // 방벽 대열: 정면에서 날아온 원거리 피해 배율
	tacWedgeCharge     = 1.35 // 돌파 쐐기: 돌격 중 근접 피해 배율
	tacWedgeChargeShot = 1.15 // 돌파 쐐기: 돌격 중 원거리 피해 배율(가까이 붙어 쏘는 몫)
	tacWedgeChargeSec  = 3.0  // 돌파 쐐기: 첫 타격 뒤 돌격 효과가 이어지는 시간
	tacWedgeRearmSec   = 8.0  // 돌파 쐐기: 이만큼 공격을 쉬어야 다시 돌격할 수 있다
	tacWedgeFlankMul   = 1.5  // 돌파 쐐기: 측후방 추가 피해가 이 배로 커진다
	tacWedgeShock      = 1.5  // 돌파 쐐기: 돌격 타격이 상대 제압을 올리는 배율
	tacFormMinAlive    = 2    // 대열 효과는 이 인원 이상 살아 있을 때만
	tacFormSwitchSec   = 1.5  // 대열을 바꾸면 이만큼 공격을 쉰다

	// ---- 2차: 특수 거점 ----
	tacMaxPoints      = 13    // 거점 최대 수(특수 거점 포함)
	tacWatchVision    = 14.0  // 관측소: 주인 편이 보는 반경(칸)
	tacHospitalRadius = 9.0   // 야전 구호소: 치료·수리 반경(칸)
	tacHospitalHeal   = 0.012 // 야전 구호소: 전투 밖 분대의 초당 회복(최대 체력 대비, 생체·기계 모두)
	tacHospitalSup    = 2.0   // 야전 구호소: 전투 밖 분대의 제압이 초당 추가로 내려가는 양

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
	tacAISiegeDPS      = 4.0   // 본부에 초당 이만큼 피해를 주는 분대를 공성 분대로 센다(3차: 2.5 → 4, 중장 보병을 공성 분대로 세어 포대를 뽑지 않았다)
	tacAIAssaultEff    = 0.4   // 본부 공격의 실제 화력 비율(다친 분대가 물러났다 돌아오는 몫을 뺀 어림값)
	tacAISiegeGoal     = 8     // 본부를 칠 만할 때 모으는 공성 분대 수
	tacAISiegeKeepSec  = 150.0 // 한 번 모으기로 하면 이 시간 동안은 계속 모은다
	tacAIFlankSide     = 8.0   // 우회 분대가 거점 옆으로 돌아가는 거리(칸)
	tacAICoverRadius   = 4.0   // 거점을 지킬 때 엄폐 자리를 찾는 반경(칸)
	tacAISupRetreat    = 68.0  // 컴퓨터(보통 이상)는 제압이 이 이상이면 와해 전에 물린다
	tacAIDeployRange   = 10.0  // 전개해야 쏘는 포는 적이 이 거리 안에 들어오면 전개한다

	// ---- 2차: 고립된 본부(이 게임만의 규칙) ----
	// 승리 거점을 하나도 갖지 못했는데 상대 편은 하나 이상 가진 편의 본부와 본부 방어탑은 보급이 끊겨 더 쉽게 부서진다.
	// (1차·2차 컴퓨터 대전에서 본부 파괴로 끝난 판이 80판에 1~2판뿐이어서, 크게 이긴 쪽이 판을 끝낼 길을 조금 넓힌다.)
	tacHQIsolatedMul    = 0.65 // 고립된 본부가 받는 피해 배율(평소 tacHQDamageMul)
	tacTowerIsolatedMul = 1.3  // 고립된 본부 방어탑이 받는 피해 배율(평소 1)
	tacIsolatedFireMul  = 0.1  // 3차: 고립된 본부와 그 방어탑의 사격 피해 배율
	tacSiegeHQMul       = 2.0  // 3차: 포대·공성 무기가 본부와 본부 방어탑에 주는 피해 배율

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

// 컴퓨터가 거점 종류를 얼마나 값지게 보는지(보급, 전략, 승리, 관측소, 야전 구호소)
var tacKindWeight = [5]float64{1.0, 1.25, 2.0, 0.8, 1.0}

// 특수 거점 자리(앞, 옆, 종류). 일반 거점을 모두 놓은 뒤 같은 방식으로 플레이어마다 하나씩 놓는다.
var tacSpecialSlots = []struct {
	Fwd, Side float64
	Kind      int
}{
	{0.66, 0.12, tacWatch},
	{0.42, -0.24, tacHospital},
}

// 특수 거점을 위 자리에 놓지 못했을 때 차례로 써 보는 자리(앞, 옆)
var tacSpecialSpare = [][2]float64{{0.55, -0.12}, {0.3, 0.12}, {0.48, 0.42}, {0.48, -0.42}, {0.25, -0.6}, {0.25, 0.6}, {0.7, 0.32}, {0.7, -0.32}}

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
