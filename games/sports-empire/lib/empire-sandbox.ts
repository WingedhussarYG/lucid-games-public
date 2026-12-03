import {z} from 'zod';
import catalog from './data/sandbox-clubs.json';
import thames from './data/thames-club.json';
import type {NativeClub} from './empire-game';
import {footballForms,footballDistributionRate,footballAssetShare,footballLeague} from './football-rules';
import {footballValuation} from './football-finance';

export const ACQUISITION_FORMS=[
 {id:'full',name:'완전 인수',share:100,profit:100,cost:1,weeks:0,description:'지분·손익 100%. 모든 경영 결정을 직접 내리고 손실도 부담합니다.'},
 {id:'majority',name:'경영권 지분 인수',share:67,profit:67,cost:.72,weeks:0,description:'지분 67%로 경영권 확보. 수익·손실은 67%를 배분하며 경영권 프리미엄을 지불합니다.'},
 {id:'minority',name:'소수 지분 투자',share:20,profit:20,cost:.2,weeks:0,description:'지분 20%의 배당 투자. 운영진이 경영하며 시설·관람료·후원은 직접 변경할 수 없습니다.'},
 {id:'consortium',name:'컨소시엄 · 공동 인수',share:50,profit:50,cost:.5,weeks:0,description:'외부 투자자들과 공동 출자. 대규모 시설 투자는 공동 이사회의 주간 의결을 거칩니다.'},
 {id:'holding',name:'지주회사 편입',share:100,profit:100,cost:1.03,weeks:0,description:'공통 지주회사 산하의 자매 구단으로 편입. 그룹 구단이 늘면 상업 시너지 발생.'},
 {id:'subsidiary',name:'직접 자회사 편입',share:100,profit:100,cost:1,weeks:0,description:'기업의 직접 자회사로 전환. 경영권·손익 100%, 본사 공동 구매로 운영비 5% 절감.'},
 {id:'supporters',name:'소시오스 · 회원 공동 소유',share:30,profit:30,cost:.3,weeks:0,description:'그룹 지분 30%, 회원 지분 70%. 대규모 투자는 회원 투표가 필요하고 관람료 상한은 $70입니다.'},
 {id:'management',name:'운영권 · 위탁 경영',share:0,profit:20,cost:.02,weeks:156,description:'3년 운영권. 지분 없이 양의 영업이익의 20%를 수수료로 받습니다. 시설 소유권은 없습니다.'},
 {id:'lease',name:'장기 임차 운영',share:0,profit:80,cost:.08,weeks:260,description:'5년 임차권. 이익·손실 80%와 주간 임차료 부담. 재산 가치는 그룹 자산에 포함되지 않습니다.'},
 {id:'foundation',name:'공익 재단 운영',share:100,profit:0,cost:.8,weeks:0,description:'그룹 배당은 없으며 이익을 구단에 적립합니다. 지역 신뢰·평판을 높이고 손실은 구단 적립금에서 충당합니다.'},
 {id:'franchise',name:'프랜차이즈 경영권',share:75,profit:75,cost:.82,weeks:0,description:'지분 75% 및 프랜차이즈 가입권. 매주 운영 매출의 3%를 공동 사업 분담금으로 냅니다.'},
 {id:'custom',name:'직접 설정',share:100,profit:100,cost:1,weeks:0,description:'개발자 전용. 지분·손익 배분·가격을 직접 설정하고 모든 경영 기능을 사용할 수 있습니다.'}
] as const;
const amount=z.number().finite().min(0).max(1e15);
export const acquisitionSchema=z.object({
 kind:z.enum(['full','majority','minority','consortium','holding','subsidiary','supporters','management','lease','foundation','franchise','custom']),
 share:z.number().finite().min(0).max(100),
 profitShare:z.number().finite().min(0).max(100),
 entity:z.string().trim().min(1).max(80),
 cost:amount,
 terms:z.string().trim().max(300).default('')
});
export type Acquisition=z.infer<typeof acquisitionSchema>&{week:number;expires?:number};
export type AcquisitionInput=z.input<typeof acquisitionSchema>;
export const customClubSchema=z.object({name:z.string().trim().min(2).max(80),city:z.string().trim().min(1).max(60),sport:z.enum(['football','baseball','football-us','racing','basketball','hockey','esports','rugby']),league:z.string().trim().min(1).max(80),price:amount,fans:z.number().int().min(0).max(100000000),strength:z.number().finite().min(1).max(100)});
export type CustomClubInput=z.infer<typeof customClubSchema>;
export const SANDBOX_CLUBS=[...catalog.filter(c=>c.id!==thames.id),thames].map(c=>c.sport==='esports'?{...c,source:'e-champion-manager',sourceId:c.id}:c) as NativeClub[];
export const ownershipLabel=(c:NativeClub)=>c.acquisition?`${ACQUISITION_FORMS.find(f=>f.id===c.acquisition?.kind)?.name} · 지분 ${c.acquisition.share}%`:'완전 인수 · 지분 100%';
export const holdingValue=(c:NativeClub)=>(footballLeague(c)?footballValuation(c):c.price)*footballAssetShare(c)*(1+(c.facilities+c.commercial+c.academy+c.staff-4)*.04);
export const distributionRate=(c:NativeClub)=>footballDistributionRate(c)??(c.acquisition?.profitShare??100)/100;
export function acquisition(raw:unknown,c:NativeClub,week:number,group:string):Acquisition{
 const parsed=acquisitionSchema.safeParse(raw??{kind:'full',share:100,profitShare:100,entity:group,cost:c.price,terms:''});
 if(!parsed.success)throw Error('인수 방식·지분·수익 배분율·인수 금액을 확인하세요.');
 const form=ACQUISITION_FORMS.find(f=>f.id===parsed.data.kind)!;return {...parsed.data,week,...(form.weeks?{expires:week+form.weeks}:{})};
}
export function standardAcquisition(kind:unknown,c:NativeClub,week:number,group:string,premium=0):Acquisition{
 const allowed=footballForms(c);if(allowed&&!allowed.includes(String(kind||'management')))throw Error('회원·지역사회·리그 기반 구단은 운영권·회원 참여·공익 운영만 가능합니다.');
 const form=ACQUISITION_FORMS.find(f=>f.id===(kind||(allowed?'management':'full'))&&f.id!=='custom');if(!form)throw Error('일반 경영의 인수 방식을 선택하세요.');
 if(allowed)return {kind:form.id,share:0,profitShare:form.id==='management'?20:0,entity:group,cost:Math.round(c.price*(form.id==='management'?.02:.03)*(1+premium)),terms:form.id==='management'?'게임상 운영 위탁 계약. 잉여금 배당 없이 양의 운영이익 20%를 위탁 수수료로 정산합니다.':'게임상 회원·공익 참여 계약. 매매 가능한 지분과 배당 없이 구단에 잉여금을 적립합니다.',week,...(form.weeks?{expires:week+form.weeks}:{})};
 return {kind:form.id,share:form.share,profitShare:form.profit,entity:group,cost:Math.round(c.price*form.cost*(1+premium)),terms:form.description,week,...(form.weeks?{expires:week+form.weeks}:{})};
}
export const hasControl=(c:NativeClub,sandbox=false)=>sandbox||!['minority'].includes(c.acquisition?.kind||'full');
export const formDescription=(c:NativeClub)=>c.acquisition?.terms||ACQUISITION_FORMS.find(f=>f.id===(c.acquisition?.kind||'full'))!.description;
export function customClub(raw:unknown):NativeClub{
 const parsed=customClubSchema.safeParse(raw);if(!parsed.success)throw Error('구단 이름·종목·리그와 입력한 수치를 확인하세요.');
 return {...parsed.data,id:'custom:'+crypto.randomUUID(),source:'custom',facilities:1,commercial:1,academy:1,staff:1,ticket:50,sponsor:null,contractWeeks:0,lastProfit:0,wins:0,played:0,morale:65};
}
