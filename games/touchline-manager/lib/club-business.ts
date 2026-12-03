import {recordCash} from './accounting';
import {officeEntry} from './club-office';import {officePort} from './office-adapter';
import {financialEntry} from './financial-fairplay';
import {type Game,hash,reputation,notify,money,uuid,teamName} from './game';
export const AFFILIATION_TYPES={cooperation:{name:'단순 협력',description:'스카우트 정보·훈련 교류·공동 친선 행사',cost:.002,benefit:.003},funding:{name:'자금 지원',description:'후원 구단이 운영비를 지원하고 유소년·사업 정보를 공유',cost:.012,benefit:.005},feeder:{name:'위성 구단',description:'임대 육성 우선권·유소년 관찰·현지 스카우트망',cost:.008,benefit:.007},board:{name:'공통 소유·이사회',description:'구단 네트워크·공동 구매·상업 사업. 공통 소유 구단도 각자 참가 자격을 갖추면 같은 EUFC 대회에 함께 출전',cost:.018,benefit:.012}} as const;
export type AffiliationKind=keyof typeof AFFILIATION_TYPES;
export type Affiliation={id:string;a:string;b:string;kind:AffiliationKind;start:string;end:string;payer:string;annual:number;commercial:number;source?:string};
export type AffiliateReport={id:string;day:string;club:string;partner:string;text:string;income:number;expense:number;balance:number;wages:number;prospects:string[]};
export type Business={version:1;lastMonth:string;links:Affiliation[];reports:AffiliateReport[];commercialTotal:number;supportTotal:number};
export function businessOf(g:Game):Business{return g.business||{version:1,lastMonth:g.day.slice(0,7),links:[],reports:[],commercialTotal:0,supportTotal:0};}
export function affiliationsFor(g:Game,club=g.teamId){return businessOf(g).links.filter(x=>(x.a===club||x.b===club)&&x.start<=g.day&&x.end>=g.day);}
export const affiliatePartner=(a:Affiliation,club:string)=>a.a===club?a.b:a.a;
export function affiliationQuote(g:Game,partner:string,kind:AffiliationKind,years:number,direction:'pay'|'receive'){
 const t=g.teams.find(t=>t.id===partner);if(!t||partner===g.teamId||t.inactive||partner==='FREE'||partner.startsWith('NT:')||partner==='INT-POOL')throw Error('활동 중인 다른 구단을 선택하세요.');
 if(!AFFILIATION_TYPES[kind]||!Number.isInteger(years)||years<1||years>5)throw Error('관계 유형과 1~5년 계약 기간을 선택하세요.');
 const own=g.teams.find(t=>t.id===g.teamId)!,base=(reputation(t)+reputation(own))**2*1000,def=AFFILIATION_TYPES[kind];
 if(direction==='receive'&&reputation(own)>reputation(t)+7)throw Error('이 구단은 더 큰 구단에 운영 자금을 지원할 여력이 없습니다.');
 const annual=Math.round(base*def.cost),commercial=Math.round(base*def.benefit);
 return {annual,commercial,setup:annual*(kind==='board'?2:.25),payer:direction==='pay'?g.teamId:partner};
}
export function signAffiliation(g:Game,partner:string,kind:AffiliationKind,years:number,direction:'pay'|'receive'):Game{
 if(g.career?.mode!=='owner')throw Error('제휴 계약은 구단주만 체결할 수 있습니다.');if(g.match)throw Error('경기 종료 후 계약하세요.');
 const b=businessOf(g),links=affiliationsFor(g);if(links.length>=8)throw Error('구단당 제휴는 최대 8개입니다.');if(links.some(x=>affiliatePartner(x,g.teamId)===partner))throw Error('이미 제휴 중인 구단입니다.');
 const q=affiliationQuote(g,partner,kind,years,direction);if(!g.career.sandbox&&g.balance<q.setup)throw Error('계약 체결 비용을 감당할 잔고가 부족합니다.');
 const end=new Date(g.day+'T12:00:00Z');end.setUTCFullYear(end.getUTCFullYear()+years);
 const link:Affiliation={id:uuid(),a:g.teamId,b:partner,kind,start:g.day,end:end.toISOString().slice(0,10),payer:q.payer,annual:q.annual,commercial:q.commercial};
 recordCash(g,-q.setup,'affiliate','제휴 체결 비용',false);return notify({...financialEntry(g,'other',q.setup),balance:g.career.sandbox?g.balance:g.balance-q.setup,business:{...b,links:[...b.links,link]}},'구단 제휴 체결',`${teamName(g.teams.find(t=>t.id===partner))} · ${AFFILIATION_TYPES[kind].name}. 매월 운영비와 사업 수익을 정산하고 선수·이사회·재정 리포트를 발송합니다.`);
}
export function endAffiliation(g:Game,id:string):Game{
 if(g.career?.mode!=='owner')throw Error('제휴 해지는 구단주만 할 수 있습니다.');const b=businessOf(g),a=b.links.find(x=>x.id===id&&(x.a===g.teamId||x.b===g.teamId));if(!a)throw Error('해당 계약이 없습니다.');
 const cost=a.annual*.25;if(!g.career.sandbox&&g.balance<cost)throw Error('중도 해지 보상금이 부족합니다.');recordCash(g,-cost,'affiliate','제휴 해지 비용',false);return notify({...financialEntry(g,'other',cost),balance:g.career.sandbox?g.balance:g.balance-cost,business:{...b,links:b.links.filter(x=>x.id!==id)}},'제휴 종료',`연간 지원금의 25%인 ${money(cost)}을 정산했습니다.`);
}
export function seedBusiness(g:Game):Game{
 if(g.business)return g;const b=businessOf(g);
 return {...g,business:b};
}
export function settleBusiness(g:Game):Game{
 let b=structuredClone(businessOf(g));if(b.lastMonth>=g.day.slice(0,7))return g;
 let balance=g.balance;const start=new Date(b.lastMonth+'-01T12:00:00Z'),end=g.day.slice(0,7);
 for(let i=0;i<120;i++){start.setUTCMonth(start.getUTCMonth()+1);const day=start.toISOString().slice(0,10);if(day.slice(0,7)>end)break;
  for(const a of b.links.filter(a=>a.start<=day&&a.end>=day&&(a.a===g.teamId||a.b===g.teamId))){
   const partner=affiliatePartner(a,g.teamId),ps=g.players.filter(p=>p.teamId===partner),support=Math.round(a.annual/12)*(a.payer===g.teamId?-1:1),income=Math.round(a.commercial/12),wages=ps.reduce((s,p)=>s+p.wage*52,0),t=g.teams.find(t=>t.id===partner)!;
   if(g.office){officeEntry(g.office,{...officePort(g),day},income,'제휴 수입','제휴 사업 수입',false);if(support)officeEntry(g.office,{...officePort(g),day},support,support>0?'capital':'affiliate','제휴 지원금',false);}g=financialEntry(g,'revenue',income);g=financialEntry(g,support>=0?'contributions':'other',Math.abs(support));if(!g.career?.sandbox)balance+=support+income;b.supportTotal+=support;b.commercialTotal+=income;
   const funds=g.economy?.budgets[partner]??Math.round(reputation(t)**2*5000);
   b.reports.unshift({id:a.id+':'+day,day,club:g.teamId,partner,income:income+Math.max(0,support),expense:Math.max(0,-support),balance:funds,wages,prospects:ps.filter(p=>p.age<=23).sort((a,b)=>b.potential-a.potential).slice(0,5).map(p=>p.id),text:`${teamName(t)}: 선수 ${ps.length}명 · 이사회 ${funds>wages?'투자 여력 유지':'비용 절감 검토'} · ${AFFILIATION_TYPES[a.kind].description}. 재정 수치는 커리어 내 추정 회계입니다.`});
  }
 }
 b.lastMonth=end;b.reports=b.reports.slice(0,120);const out={...g,balance,business:b};return b.reports[0]?.day.slice(0,7)===end?notify(out,'제휴 구단 월간 보고','선수·이사회·재정 리포트와 제휴 사업 수익 정산을 확인하세요.'):out;
}
