export const OWNER_STYLE_DESCRIPTIONS:Record<string,string>={
  "부동산 재벌": "부동산 사업가 출신으로 구장과 훈련 시설에 대한 장기 투자를 중시하는 유형입니다.",
  "대기업 오너": "모기업을 배경으로 구단을 운영하며 사업 규모와 브랜드 가치를 중시하는 유형입니다.",
  "중동 왕족": "대규모 자산을 배경으로 명문 구단 육성과 국제적 위상을 추구하는 유형입니다.",
  "스포츠 제국": "여러 스포츠 구단의 경영과 제휴 관계에 관심을 두는 유형입니다.",
  "컨소시엄": "여러 투자자가 공동으로 자금을 마련해 구단을 운영하는 유형입니다.",
  "서포터 조합": "팬과 지역사회의 참여, 구단의 정체성과 장기 존속을 중시하는 유형입니다."
};
export const ownerBudgetMultiplier=(wealth:number)=>.7+wealth*.65;
export const ownerInvestmentAmount=(wealth:number)=>(wealth+1)**2*2500000;
