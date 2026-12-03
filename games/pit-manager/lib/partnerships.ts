import {recordPartnerRetirement} from './player-event-facts';
import {recordCash} from './accounting';
import {officeEntry} from './club-office';import {officePort} from './office-adapter';
import {generatedName,generatedAbility} from './people-policy';
import {EXTRA_PARTNERS,type PartnerDefinition} from './partner-catalog';
import {ownerEffects} from './owner-styles';
import type {Business,Game,Partnership,PartnershipKind,PartnerState} from './types';
import {TEAM_CHOICES,CAP} from './data';
import {TEAM_HISTORY} from './team-history';
import {addDays,clamp,idleOnly,news,teamOf} from './common';
import {currentAbility,generateDriver} from './driver-development';
export const PARTNERSHIP_KINDS:Record<PartnershipKind,{name:string;description:string}>={
 cooperation:{name:'단순 협력',description:'인력 교류·공동 행사와 정보 리포트. 낮은 고정비로 시작합니다.'},
 technical:{name:'기술 협력',description:'허용된 부품·제조·시뮬레이션 협력으로 개발 기간을 줄입니다. 각 GP1 팀의 독자 설계는 유지합니다.'},
 funding:{name:'재정 지원',description:'지원하는 쪽은 비용을 부담하고 사업 수익·육성 효과를, 지원받는 쪽은 현금과 노출 의무를 갖습니다.'},
 academy:{name:'드라이버 육성',description:'주니어·리저브의 기술 성장과 잠재력 평가를 지원합니다.'},
 endurance:{name:'타 종목 협력',description:'내구레이싱·북미 오픈휠 팀과 공동 사업, 신뢰성 연구 및 인력 교류를 진행합니다.'},
 sharedBoard:{name:'공동 이사회',description:'공동 운영위원회와 비용 분담, 보고 의무를 설정합니다. 커리어 내 공동 지배 관계이며 스포츠 엠파이어 연결 시 지주회사 계열 구단으로 집계합니다.'},
 parent:{name:'모기업·그룹 지원',description:'기업집단의 재정 지원을 받고 브랜드 공동 사업을 운영합니다. 새 계약은 커리어 내 가상 그룹 관계입니다.'}
};
export type {PartnerDefinition} from './partner-catalog';
export const PARTNERS:PartnerDefinition[]=[...TEAM_CHOICES.map(t=>({id:t.id,name:t.name,series:'Grand Prix One',group:TEAM_HISTORY[t.id].group,summary:TEAM_HISTORY[t.id].summary,source:TEAM_HISTORY[t.id].source,entity:'team' as const})),
 {id:'piacenza-es',name:'피아첸차 에스 커브',series:'WMF WES · Hyperclass',group:'피아첸차 에스 커브',summary:'',source:'',entity:'team'},
 {id:'cologne',name:'쾰른 드리프트라인',series:'WMF WES · Hyperclass',group:'쾰른 드리프트라인',summary:'',source:'',entity:'team'},
 {id:'bourges',name:'부르주 슬립스트림',series:'WMF WES · Hyperclass',group:'부르주 슬립스트림',summary:'',source:'',entity:'team'},
 {id:'indianapolis',name:'인디애나폴리스 파라볼라',series:'USOW',group:'인디애나폴리스 파라볼라',summary:'',source:'',entity:'team'},
 {id:'gaydon',name:'게이던 크랭크축',series:'WMF WES · Hyperclass',group:'게이던 크랭크축',summary:'',source:'',entity:'team'},
 {id:'redline-group',name:'Redline Instrument Works',series:'모기업',group:'Redline Instrument Works',summary:'',source:'',entity:'company'},
 {id:'rook-group',name:'Rook Power Systems',series:'모기업',group:'Rook Power Systems',summary:'',source:'',entity:'company'},
 {id:'northern-axle',name:'Northern Axle Group',series:'모기업·제조사',group:'Northern Axle Group',summary:'',source:'',entity:'company'},
 ...EXTRA_PARTNERS
];
export const partnerOf=(id:string)=>{const p=PARTNERS.find(p=>p.id===id);if(!p)throw Error('제휴 대상을 찾을 수 없습니다.');return p;};
export function activePartnerships(g:Game){return (g.business?.contracts??[]).filter(p=>p.status==='active'&&p.start<=g.day&&p.end>=g.day);}
export const hasPartnerAccess=(g:Game,id:string)=>id===g.teamId||activePartnerships(g).some(p=>p.partner===id&&!p.suspended);
export function partnershipQuote(kind:PartnershipKind,tier:number,direction:'provide'|'receive',partner?:string,g?:Game){
 if(!Object.hasOwn(PARTNERSHIP_KINDS,kind)||!Number.isInteger(tier)||tier<1||tier>3||!['provide','receive'].includes(direction))throw Error('제휴 조건을 확인하세요.');
 const base={cooperation:[.4,0,.7,0,0],technical:direction==='receive'?[1,5,.5,.025,0]:[5,0,1,.055,0],funding:direction==='receive'?[1.4,6,.5,0,0]:[4,0,1.8,0,.5],academy:[2.2,0,.6,0,1],endurance:[3,0,2.5,.025,.25],sharedBoard:[4,3,2,.03,.3],parent:[2,8,1,0,0]}[kind];
 const profile=partner?partnerOf(partner).bonuses:undefined;
 const weight=kind==='technical'||kind==='parent'?1:kind==='funding'?.45:kind==='cooperation'?.2:0;
 const bonus={developmentDiscount:(profile?.developmentDiscount??0)*tier*weight,researchReduction:(profile?.researchReduction??0)*tier*weight,researchGain:(profile?.researchGain??0)*tier*weight,maintenanceDiscount:(profile?.maintenanceDiscount??0)*tier*weight};
 const extraSupport=profile&&(kind==='parent'||kind==='funding'&&direction==='receive')?profile.funding*tier:0;
 return {...bonus,annualCost:base[0]*tier*1e6,annualSupport:base[1]*tier*1e6+extraSupport,annualRevenue:base[2]*tier*1e6,technicalBoost:base[3]*tier,academyBoost:base[4]*tier,setupFee:({cooperation:.4,technical:2,funding:direction==='receive'?10:1,academy:1,endurance:2,sharedBoard:10,parent:18}[kind])*tier*1e6*(1-(g?ownerEffects(g).setupDiscount:0)),capCost:['technical','academy','endurance'].includes(kind)};
}
function debit(g:Game,amount:number,label:string,cap=false){const t=teamOf(g);if(!g.career.sandbox&&(t.budget+1e-6<amount||(cap&&t.capSpent+amount>CAP+1e-6)))throw Error('제휴 비용을 지불할 현금 또는 비용 상한 잔액이 부족합니다.');if(!g.career.sandbox)t.budget-=amount;recordCash(g,-amount,'affiliate',label,true);if(cap)t.capSpent+=amount;g.business.seasonCosts+=amount;g.ledger.unshift({day:g.day,label,amount:-amount,cap});g.ledger=g.ledger.slice(0,120);}
function credit(g:Game,amount:number,label:string){if(amount<=0)return;teamOf(g).budget+=amount;recordCash(g,amount,'affiliate',label,true);g.business.seasonIncome+=amount;g.ledger.unshift({day:g.day,label,amount,cap:false});g.ledger=g.ledger.slice(0,120);}
function otherBalance(g:Game,id:string,change:number){const t=g.teams.find(t=>t.id===id)??g.business.partners.find(t=>t.id===id);if(t)t.budget=Math.max(0,t.budget+change);}
export function partnerSnapshot(g:Game,id:string):PartnerState{const t=g.teams.find(t=>t.id===id);if(t)return {id,budget:t.budget,revenue:(100+t.reputation)*1e6,expenses:g.drivers.filter(d=>d.team===id).reduce((s,d)=>s+d.salary,0)+g.staff.filter(s=>s.team===id).reduce((s,d)=>s+d.salary,0)+12e6+t.hiredResearch*135000,board:`${t.foundation?t.ownership:TEAM_HISTORY[id].group} / 운영 감독 ${g.staff.find(s=>s.team===id&&s.role==='principal')?.name??'공석'} (게임 운영진)`,drivers:g.drivers.filter(d=>d.team===id&&!d.retiredYear).map(d=>({id:d.id,name:d.name,age:d.age,ability:currentAbility(d),potential:d.potential,salary:d.salary,contractEnd:d.contractEnd,generated:d.generated}))};const p=g.business.partners.find(p=>p.id===id);if(!p)throw Error('제휴 팀 정보가 없습니다.');return structuredClone(p);}
function report(g:Game,p:Partnership){const snapshot=partnerSnapshot(g,p.partner);g.business.reports.unshift({...snapshot,budget:Math.round(snapshot.budget),id:`${p.id}-${g.day}`,partner:p.partner,contract:p.id,kind:p.kind,day:g.day,paid:Math.round(p.paid),received:Math.round(p.received),status:p.suspended?'납부 보류':p.status==='active'?'계약 이행 중':p.status==='expired'?'기간 만료':'중도 해지'});g.business.reports=g.business.reports.slice(0,120);p.lastReport=g.day;}
function newContract(g:Game,partner:string,kind:PartnershipKind,tier:number,direction:'provide'|'receive',years:number,basis:Partnership['basis']):Partnership{
 return {id:`partner-${g.year}-${partner}-${g.business.contracts.length}-${g.day}`,partner,kind,tier,direction,...partnershipQuote(kind,tier,direction,partner,g),start:g.day,end:addDays(`${Number(g.day.slice(0,4))+years}${g.day.slice(4)}`,-1),status:'active',basis,lastReport:g.day,paid:0,received:0,suspended:false};
}
export function ensureBusiness(g:Game){const existing=!!g.business;if(!g.business)g.business={version:1,contracts:[],partners:[],reports:[],lastDay:g.day,commercialBudget:500000,commercialIncome:0,commercialSpent:0,seasonIncome:0,seasonCosts:0,objective:'balanced'};
 for(const [i,p] of PARTNERS.filter(p=>!g.teams.some(t=>t.id===p.id)).entries()){if(g.business.partners.some(x=>x.id===p.id))continue;const drivers=p.entity==='team'&&i%5===0?Array.from({length:1},(_,n)=>({id:`partner-${p.id}-${n}`,name:generatedName(['ENG','ITA','JPN','GER','BRA'][i%5],p.id+n),age:18,ability:generatedAbility(p.id+n).rating,potential:generatedAbility(p.id+n).potential,salary:(.4+n*.3)*1e6,contractEnd:g.year+1,generated:true})):[];g.business.partners.push({id:p.id,budget:(p.entity==='company'?400:40+i*5)*1e6,revenue:(p.entity==='company'?120:28+i)*1e6,expenses:(p.entity==='company'?90:24+i)*1e6,board:`${p.group} / 운영 이사회`,drivers});}
 if(existing)return;
 const references:Record<string,[string,PartnershipKind,'provide'|'receive'][]>={woking:[['brackley','technical','provide'],['indianapolis','sharedBoard','provide']],brackley:[['grove','technical','receive']],maranello:[['piacenza-es','endurance','provide'],['redline-group','parent','receive']],miltonkeynes:[['faenza','sharedBoard','provide'],['rook-group','parent','receive']],faenza:[['miltonkeynes','sharedBoard','receive']],kannapolis:[['maranello','technical','provide'],['cologne','technical','receive']],enstone:[['brackley','technical','provide'],['bourges','endurance','provide']],grove:[['brackley','technical','provide']],northants:[['gaydon','endurance','provide']],fishers:[['maranello','technical','provide'],['northern-axle','parent','receive']],hinwil:[]};
 for(const [id,kind,direction] of references[g.teamId]??[]){const p=newContract(g,id,kind,1,direction,3,'reference');p.setupFee=0;g.business.contracts.push(p);report(g,p);}
}
export function signPartnership(g:Game,partner:string,kind:PartnershipKind,tier:number,direction:'provide'|'receive',years:number){ensureBusiness(g);assertBusinessOwner(g);idleOnly(g);const def=partnerOf(partner);if(partner===g.teamId)throw Error('자기 팀과는 제휴할 수 없습니다.');if(!Number.isInteger(years)||years<1||years>5)throw Error('기간은 1~5년입니다.');if(activePartnerships(g).some(p=>p.partner===partner))throw Error('이미 제휴한 대상입니다. 갱신 또는 해지를 사용하세요.');if(activePartnerships(g).length>=6)throw Error('동시 제휴는 최대 6건입니다.');if(kind==='endurance'&&(def.entity!=='team'||def.series==='Grand Prix One'))throw Error('타 종목 레이싱 팀을 선택하세요.');if(kind==='parent'&&def.entity!=='company')throw Error('모기업·그룹을 선택하세요.');if(def.entity==='company'&&!['parent','funding','cooperation','technical'].includes(kind))throw Error('기업에는 모기업·재정 지원·기술 협력·단순 협력을 선택하세요.');const p=newContract(g,partner,kind,tier,direction,years,'career');
 debit(g,p.setupFee,`${def.name} 제휴 체결비`,p.capCost);otherBalance(g,partner,p.setupFee);p.paid=p.setupFee;g.business.contracts.push(p);report(g,p);news(g,`${def.name} · ${PARTNERSHIP_KINDS[kind].name} ${years}년 계약 체결`);
}
export function assertBusinessOwner(g:Game){if(g.career.mode!=='owner')throw Error('제휴 계약과 경영 방침은 소유주만 설정할 수 있습니다.');}
export function changePartnership(g:Game,id:string,action:'renew'|'cancel',years=1){assertBusinessOwner(g);idleOnly(g);const p=g.business.contracts.find(p=>p.id===id);if(!p||p.status!=='active'||p.end<g.day)throw Error('진행 중인 계약이 없습니다.');if(action==='renew'){if(!Number.isInteger(years)||years<1||years>5)throw Error('갱신 기간은 1~5년입니다.');if(Number(p.end.slice(0,4))+years>g.year+8)throw Error('최대 8년 이내로 갱신하세요.');const fee=Math.max(100000,p.setupFee*.25);debit(g,fee,'제휴 갱신 수수료',p.capCost);otherBalance(g,p.partner,fee);p.paid+=fee;p.end=`${Number(p.end.slice(0,4))+years}${p.end.slice(4)}`;news(g,`${partnerOf(p.partner).name} 제휴를 ${years}년 연장했습니다.`);}else{const fee=cancellationFee(g,p);debit(g,fee,'제휴 중도 해지 합의금',false);otherBalance(g,p.partner,fee);p.paid+=fee;p.status='cancelled';news(g,`${partnerOf(p.partner).name} 제휴를 해지했습니다.`);}report(g,p);}
export function cancellationFee(g:Game,p:Partnership){return Math.max(0,(Date.parse(p.end)-Date.parse(g.day))/86400000)/365*(p.annualCost+p.annualSupport)*.15;}
export function businessEffects(g:Game){const active=activePartnerships(g).filter(p=>!p.suspended);const sum=(key:'developmentDiscount'|'researchReduction'|'researchGain'|'maintenanceDiscount')=>active.reduce((s,p)=>s+(p[key]??0),0);return {technical:Math.min(.3,active.reduce((s,p)=>s+p.technicalBoost,0)),academy:Math.min(3,active.reduce((s,p)=>s+p.academyBoost,0)),developmentDiscount:Math.min(.25,sum('developmentDiscount')),researchReduction:Math.min(.35,sum('researchReduction')),researchGain:Math.min(.20,sum('researchGain')),maintenanceDiscount:Math.min(.30,sum('maintenanceDiscount'))};}
export function businessForecast(g:Game){const active=activePartnerships(g);const costs=active.reduce((s,p)=>s+p.annualCost,0),support=active.reduce((s,p)=>s+p.annualSupport,0),sales=active.reduce((s,p)=>s+p.annualRevenue,0);return {costs,support,sales,net:support+sales-costs};}
export function settleBusiness(g:Game){ensureBusiness(g);const b=g.business,t=teamOf(g);const target=g.day;if(b.lastDay>=target)return;let capPaid=0,otherPaid=0;const beforePaid=b.contracts.reduce((s,p)=>s+p.paid,0),beforeReceived=b.contracts.reduce((s,p)=>s+p.received,0);
 while(b.lastDay<target){b.lastDay=addDays(b.lastDay,1);const day=b.lastDay;
 for(const p of b.contracts.filter(p=>p.status==='active')){if(p.end<day){p.status='expired';const saved=g.day;g.day=day;report(g,p);news(g,`${partnerOf(p.partner).name} 제휴가 만료됐습니다.`);g.day=saved;continue;}if(p.start>day)continue;
 const cost=p.annualCost/365,support=p.annualSupport/365,revenue=p.annualRevenue/365;const other=g.teams.find(x=>x.id===p.partner)??b.partners.find(x=>x.id===p.partner);
 p.suspended=(!g.career.sandbox&&(t.budget<cost||(p.capCost&&t.capSpent+cost>CAP)))||!!(other&&other.budget<support);
 if(p.suspended)continue;if(!g.career.sandbox)t.budget-=cost;if(p.capCost)t.capSpent+=cost;t.budget+=support+revenue;recordCash(g,-cost,p.capCost?'manufacturing':'affiliate','제휴 운영비',true,undefined,day);recordCash(g,support,['parent','sharedBoard','funding'].includes(p.kind)?'capital':'affiliate','제휴 지원금',true,undefined,day);recordCash(g,revenue,'affiliate','기술·제휴 사업 수입',true,undefined,day);b.seasonCosts+=cost;b.seasonIncome+=support+revenue;p.paid+=cost;if(p.capCost)capPaid+=cost;else otherPaid+=cost;p.received+=support+revenue;otherBalance(g,p.partner,cost-support);
 }
 // Exactly once per calendar month, including race and winter date jumps.
 if(day.endsWith('-01')){const saved=g.day;g.day=day;const budget=b.commercialBudget;if(t.budget>=budget||g.career.sandbox){debit(g,budget,'월간 브랜드·스폰서 사업 투자',false);b.commercialSpent+=budget;const active=b.contracts.filter(p=>p.status==='active'&&!p.suspended).length;const income=budget*(.8+t.reputation/150+active*.07)*(b.objective==='profit'?1.15:b.objective==='growth'?.8:1)*(1+ownerEffects(g).commercialBonus);credit(g,income,'월간 스폰서·공동 브랜드 사업');b.commercialIncome+=income;if(budget>0)t.reputation=clamp(t.reputation+(b.objective==='growth'?.35:.08));}g.day=saved;
 for(const p of b.partners){p.budget=Math.max(0,p.budget+(p.revenue-p.expenses)/12);}}
 for(const p of b.contracts.filter(p=>p.status==='active'))if(Date.parse(day)-Date.parse(p.lastReport)>=30*86400000){const saved=g.day;g.day=day;report(g,p);news(g,`${partnerOf(p.partner).name} 정기 리포트 도착 · 재무·이사회·드라이버`);g.day=saved;}
 }
 const paid=b.contracts.reduce((s,p)=>s+p.paid,0)-beforePaid,received=b.contracts.reduce((s,p)=>s+p.received,0)-beforeReceived;if(g.office){if(received)officeEntry(g.office,{...officePort(g),record:undefined},received,'제휴 수입','지원·공동 사업',false);if(paid)officeEntry(g.office,{...officePort(g),record:undefined},-paid,'제휴 지출','기술·육성·공동 운영',false);}if(paid||received){if(received)g.ledger.unshift({day:g.day,label:'제휴 지원·공동 사업 수입',amount:received,cap:false});if(capPaid)g.ledger.unshift({day:g.day,label:'기술·육성 제휴 일할 납부',amount:-capPaid,cap:true});if(otherPaid)g.ledger.unshift({day:g.day,label:'사업·그룹 제휴 일할 납부',amount:-otherPaid,cap:false});g.ledger=g.ledger.slice(0,120);}
}
export function agePartnerDrivers(g:Game){for(const p of g.business.partners)for(let i=0;i<p.drivers.length;i++){let d=p.drivers[i];d.age++;if(d.age>=40){recordPartnerRetirement(g,p.id,d);const n=generateDriver(g);d=p.drivers[i]={id:n.id,name:n.name,age:n.age,ability:currentAbility(n),potential:n.potential,salary:n.salary,contractEnd:g.year+2,generated:true};}else{d.ability=clamp(d.ability+(d.age<28?1:d.age>34?-1:0),0,d.potential);if(d.contractEnd<g.year)d.contractEnd=g.year+2;}}}

export function partnerYouthIntake(g:Game){const teams=g.business.partners.filter(p=>PARTNERS.find(d=>d.id===p.id)?.entity==='team');for(let i=0;i<Math.min(2,teams.length);i++){const p=teams[(g.year*7+i)%teams.length],n=generateDriver(g);p.drivers.push({id:n.id,name:n.name,age:18,ability:currentAbility(n),potential:n.potential,salary:n.salary,contractEnd:g.year+2,generated:true});
 // Partner rosters hold two race seats and two reserves; the weakest surplus driver is released instead of piling up every year.
 if(p.drivers.length>PARTNER_ROSTER){const keep=new Set([...p.drivers].sort((a,b)=>b.ability-a.ability||a.age-b.age).slice(0,PARTNER_ROSTER).map(d=>d.id));p.drivers=p.drivers.filter(d=>keep.has(d.id));}}}
export const PARTNER_ROSTER=4;
