import type {Game} from './game';
import {reputation} from './game';
import {affiliationsFor,affiliatePartner,affiliationQuote,signAffiliation,AFFILIATION_TYPES,type AffiliationKind} from './club-business';
import {rankAffiliationCandidates,type AffiliationCandidate} from './manager-features';
export function seekAffiliation(g:Game){
 if(!g.career?.clubJob||g.career.clubJob!==g.teamId)throw Error('클럽에 부임한 뒤 제휴를 요청하세요.');
 const own=g.teams.find(t=>t.id===g.teamId)!,pool=g.players.filter(p=>p.teamId===own.id),nation=(id:string)=>g.leagues.find(l=>l.id===id)?.countryEn||id,existing=affiliationsFor(g).map(a=>affiliatePartner(a,own.id)),candidates:AffiliationCandidate[]=[];
 for(const t of g.teams.filter(t=>t.id!==own.id&&!existing.includes(t.id)))for(const kind of Object.keys(AFFILIATION_TYPES) as AffiliationKind[])for(const direction of (kind==='funding'?['pay','receive']:['pay']) as ('pay'|'receive')[]){try{const q=affiliationQuote(g,t.id,kind,2,direction),players=g.players.filter(p=>p.teamId===t.id);candidates.push({id:t.id,name:t.name,nation:nation(t.league),strength:reputation(t),youth:players.filter(p=>p.age<23).length,facilities:Math.max(1,reputation(t)/25),kind,direction,cost:q.setup,annual:direction==='receive'?-q.annual:q.annual,fit:kind==='board'&&reputation(own)>80?12:0});}catch{}}
 const best=rankAffiliationCandidates({nation:nation(own.league),strength:reputation(own),cash:g.balance,payroll:pool.reduce((n,p)=>n+p.wage*52,0),youth:pool.filter(p=>p.age<23).length,facilities:g.career.owner?.facilities.academy||1},candidates)[0];if(!best)throw Error('운영 준비금과 기존 제휴를 고려하면 적합한 구단이 없습니다.');
 const mode=g.career.mode;try{g.career.mode='owner';Object.assign(g,signAffiliation(g,best.id,best.kind as AffiliationKind,2,best.direction as 'pay'|'receive'));}finally{g.career!.mode=mode;}
 return {name:best.name,reason:`${best.name} · ${AFFILIATION_TYPES[best.kind as AffiliationKind].name} · 2년. 재정·선수층·육성 여건을 비교해 이사회가 계약했습니다.`};
}
