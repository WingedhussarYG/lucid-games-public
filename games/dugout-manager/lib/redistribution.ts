import {recordCash} from './accounting';
import type {Game,Player} from './baseball-types';
import type {RedistributionDraft} from './contract-types';
import {contractState,contractOf,canParticipate,registeredCount,reversePriority,contractNote,makeFreeAgent} from './contracts';
import {overall,addDays} from './rules';
import {KRW_PER_GAME_DOLLAR} from './contract-rules';
import {repairLineup} from './roster';
import {rule5ProtectionList} from './forty-man';

export function ensureRedistribution(g:Game){const state=contractState(g);for(const kind of ['rule5','second'] as const){if(kind==='second'&&g.year%2===0)continue;if(state.drafts.some(d=>d.year===g.year&&d.kind===kind))continue;const league=kind==='rule5'?'GLB':'KDL',order=reversePriority(g,league).map(t=>t.id),date=`${g.year}-${kind==='rule5'?'12-10':'11-20'}`;const d:RedistributionDraft={id:`${kind}_${g.year}`,kind,year:g.year,date,protectBy:kind==='rule5'?`${g.year}-11-20`:addDays(date,-10),protected:{},queue:[],cursor:0,started:false,complete:false,picks:[]};for(const team of order)d.protected[team]=kind==='rule5'?[]:g.players.filter(p=>p.team===team&&!secondExempt(g,p)).sort((a,b)=>overall(b)+b.potential*.25-overall(a)-a.potential*.25).slice(0,35).map(p=>p.id);for(let round=1;round<=(kind==='rule5'?40:5);round++)for(const team of kind==='second'&&round>3?order.slice(0,3):order)d.queue.push({team,round});state.drafts.push(d);}return state.drafts.filter(d=>d.year===g.year);}
export function secondExempt(g:Game,p:Player){const c=contractOf(g,p);return g.year-c.signedYear<3||g.year-c.signedYear===3&&c.militaryYears>0||p.nation!=='KOR'||c.faYear===g.year;}
export function redistributionEligible(g:Game,d:RedistributionDraft,team:string){return g.players.filter(p=>{
 const c=contractOf(g,p);if(p.team===team||!canParticipate(p)||!g.teams.some(t=>t.id===p.team&&t.league===(d.kind==='rule5'?'GLB':'KDL'))||d.picks.some(x=>x.player===p.id))return false;
 if(d.kind==='rule5')return !p.forty&&g.year-c.signedYear>=(c.signedAge<=18?4:3)&&!d.protected[p.team]?.includes(p.id);
 return !secondExempt(g,p)&&!d.protected[p.team]?.includes(p.id)&&d.picks.filter(x=>x.from===p.team).length<4;
 }).sort((a,b)=>overall(b)-overall(a));}
export function protectPlayer(g:Game,kind:RedistributionDraft['kind'],id:string){if(g.match)throw Error('경기를 먼저 확정하세요.');const d=ensureRedistribution(g).find(d=>d.kind===kind),p=g.players.find(p=>p.id===id&&p.team===g.career.clubJob);if(!d||!p||g.teams.find(t=>t.id===p.team)?.league!==(kind==='rule5'?'GLB':'KDL')||g.day>=d.protectBy||d.started)throw Error('보호명단 제출 기한이 지났거나 대상 선수가 아닙니다.');if(kind==='rule5'){const t=g.teams.find(t=>t.id===p.team)!;if(p.forty)throw Error('40인 해제는 DFA·웨이버 절차를 이용하세요.');if(registeredCount(g,t)>=40)throw Error('40인 명단에 빈자리가 필요합니다.');p.forty=true;p.majorContract=true;contractOf(g,p).kind='major';contractNote(g,p,'Rule 5 보호를 위해 40인 명단 등록');}else{const list=d.protected[p.team]||=[];if(list.includes(id))d.protected[p.team]=list.filter(x=>x!==id);else{if(list.length>=35)throw Error('보호선수는 최대 35명입니다. 먼저 다른 선수를 해제하세요.');list.push(id);}}return g;}
export function pendingRedistribution(g:Game){return ensureRedistribution(g).find(d=>!d.complete&&g.day>=d.date&&g.teams.find(t=>t.id===g.career.clubJob)?.league===(d.kind==='rule5'?'GLB':'KDL'));}
function pick(g:Game,d:RedistributionDraft,id?:string){const q=d.queue[d.cursor],t=g.teams.find(t=>t.id===q.team)!;if(!id){d.cursor++;if(d.kind==='rule5')d.queue=d.queue.filter((x,i)=>i<d.cursor||x.team!==q.team);return;}const p=redistributionEligible(g,d,q.team).find(p=>p.id===id);if(!p)throw Error('지명 대상이 아닙니다.');const c=contractOf(g,p),fee=d.kind==='rule5'?100000:[4e8,3e8,2e8,1e8,1e8][q.round-1]/KRW_PER_GAME_DOLLAR;if(t.budget<fee)throw Error('양도금을 지급할 예산이 부족합니다.');if(d.kind==='rule5'&&registeredCount(g,t)>=40)throw Error('Rule 5 지명을 위한 40인 명단 자리가 없습니다.');if(d.kind==='second'&&registeredCount(g,t)>=68&&c.kind==='standard')throw Error('KDL 소속선수 정원 68명에 빈자리가 필요합니다.');const from=p.team;const original=g.teams.find(t=>t.id===from)!;t.budget-=fee;original.budget+=fee;recordCash(g,-fee,'playerPurchases',p.name,true,t.id);recordCash(g,fee,'playerSales',p.name,true,original.id);p.team=t.id;p.returnDate='';p.level=d.kind==='rule5'?'AAA':'reserve';p.contractEnd=Math.max(p.contractEnd,g.year+(d.kind==='rule5'?1:2));if(d.kind==='rule5'){p.forty=true;p.majorContract=true;c.kind='major';c.guaranteed=true;c.rule5={from,year:g.year,activeDays:0,complete:false};p.salary=Math.max(p.salary,780000);}else c.second={from,year:g.year,round:q.round,fee,days:{},injuryDays:{},pausedDays:0,complete:q.round>=3};d.picks.push({team:t.id,from,player:p.id,round:q.round,fee});d.cursor++;contractNote(g,p,`${d.kind==='rule5'?'Rule 5':'2차 드래프트'} ${q.round}라운드 지명 · 양도금 $${Math.round(fee).toLocaleString()}`);repairLineup(g,from);}
export function advanceRedistribution(g:Game,kind:RedistributionDraft['kind'],id?:string,delegate=false,pass=false){if(g.match)throw Error('경기를 먼저 확정하세요.');const d=ensureRedistribution(g).find(d=>d.kind===kind);if(!d||g.day<d.date)throw Error('아직 재분배 드래프트가 열리지 않았습니다.');if(d.complete)return g;d.started=true;
 if((id||pass)&&d.queue[d.cursor]?.team!==g.career.clubJob)throw Error('내 지명 차례가 아닙니다.');
 for(let guard=0;guard<1500&&d.cursor<d.queue.length;guard++){
  const q=d.queue[d.cursor];if(q.team===g.career.clubJob&&!delegate&&!id&&!pass)break;
  if(q.team===g.career.clubJob&&(id||pass)){pick(g,d,pass?undefined:id);id=undefined;pass=false;continue;}
  const t=g.teams.find(t=>t.id===q.team)!,own=g.players.filter(p=>p.team===q.team),candidate=redistributionEligible(g,d,q.team).find(p=>overall(p)>=(kind==='rule5'?62:53)&&own.filter(x=>x.pos===p.pos&&overall(x)>=overall(p)).length<(p.pos==='SP'?5:p.pos==='RP'?7:2));
  try{pick(g,d,candidate?.id);}catch{pick(g,d);}
 }
 if(d.cursor>=d.queue.length){d.complete=true;g.news.unshift({date:g.day,text:`${d.year} ${d.kind==='rule5'?'Rule 5':'KDL 2차 드래프트'} 종료 · ${d.picks.length}명 이동`});}return g;
}
export function processRedistributionDay(g:Game){for(const d of ensureRedistribution(g)){if(d.kind==='rule5'&&!d.started&&!d.protectionLocked&&g.day>=d.protectBy){
  // A filled snapshot without the lock belongs to an older save.
  if(!Object.values(d.protected).some(ids=>ids.length))for(const t of g.teams.filter(t=>t.league==='GLB'))d.protected[t.id]=rule5ProtectionList(g,t.id);
  d.protectionLocked=true;
 }if(!d.complete&&g.day>=d.date)advanceRedistribution(g,d.kind,undefined,g.career.mode==='owner'||!g.career.clubJob||g.teams.find(t=>t.id===g.career.clubJob)?.league!==(d.kind==='rule5'?'GLB':'KDL'));}
 for(const p of g.players){const c=contractOf(g,p),s=c.second;if(!s||s.complete||g.day<addDays(`${s.year+2}-11-01`,s.pausedDays))continue;const old=g.teams.find(t=>t.id===s.from),current=g.teams.find(t=>t.id===p.team);s.complete=true;if(old&&current&&old.budget>=s.fee*.5&&registeredCount(g,old)<68&&overall(p)>=45){old.budget-=s.fee*.5;current.budget+=s.fee*.5;recordCash(g,-s.fee*.5,'playerPurchases',p.name,true,old.id);recordCash(g,s.fee*.5,'playerSales',p.name,true,current.id);p.team=old.id;p.level='reserve';contractNote(g,p,'2차 드래프트 의무 등록 미달 · 원소속팀 복귀 · 양도금 50% 반환');repairLineup(g,current.id);}else{contractNote(g,p,'2차 드래프트 의무 등록 미달 · 원소속팀 복귀 포기');makeFreeAgent(g,p);}}
 contractState(g).drafts=contractState(g).drafts.filter(d=>d.year>=g.year-2);return g;
}
