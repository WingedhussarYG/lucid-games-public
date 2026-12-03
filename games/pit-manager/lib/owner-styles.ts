import type {Game} from './types';

const neutral={vehicleDiscount:0,facilityDiscount:0,researchReduction:0,researchGain:0,commercialBonus:0,setupDiscount:0,investmentMultiplier:1,facilityReduction:0,academy:0};
export const OWNER_STYLES={
 '자동차 제조사':{...neutral,vehicleDiscount:.12,facilityDiscount:.10,benefits:['차량 제작·업그레이드·연구비 12% 할인','시설 확충비 10% 할인']},
 '기술·에너지 기업':{...neutral,researchReduction:.18,researchGain:.08,benefits:['차기 시즌 연구 기간 18% 단축','차기 시즌 연구 성과 8% 증가']},
 '개인 투자자':{...neutral,commercialBonus:.20,setupDiscount:.15,benefits:['월간 브랜드·스폰서 사업 매출 20% 증가','신규 제휴 체결비 15% 할인']},
 '중동 왕실 자본':{...neutral,investmentMultiplier:1.5,facilityReduction:.20,benefits:['추가 자본 투입 한도 50% 증가 (시즌·1회)','시설 확충 기간 20% 단축']},
 '스포츠 투자 그룹':{...neutral,commercialBonus:.15,academy:.5,benefits:['월간 브랜드·스폰서 사업 매출 15% 증가','28세 미만 드라이버 육성 지원 +0.5단계']},
 '컨소시엄':{...neutral,vehicleDiscount:.08,facilityDiscount:.15,setupDiscount:.20,benefits:['차량 제작·업그레이드·연구비 8% 할인','시설 확충비 15% · 신규 제휴 체결비 20% 할인']},
};
export function ownerBenefits(style:string){return Object.hasOwn(OWNER_STYLES,style)?OWNER_STYLES[style as keyof typeof OWNER_STYLES]:{...neutral,benefits:['별도 스타일 보너스 없음']};}
export function ownerEffects(g:Game){return g.career.mode==='owner'?ownerBenefits(g.career.style):{...neutral,benefits:[]};}
export function investmentLimits(g:Game){const m=ownerEffects(g).investmentMultiplier;return {perAction:g.career.wealth*10e6*m,perSeason:g.career.wealth*20e6*m};}
