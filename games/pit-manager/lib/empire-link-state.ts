import {PARTNERS} from './partnerships';
import type {Game} from './game';
import {ensureGameOffice,officePort} from './office-adapter';
import {officeEntry} from './club-office';
import type {ClubSnapshot} from './empire-protocol';
export function availableDividend(g:Game){const o=ensureGameOffice(g),p=officePort(g);o.capitalBasis??=p.balance;return Math.floor(Math.max(0,Math.min(p.balance,p.balance-o.capitalBasis)));}
export function linkedExtras(g:Game):Pick<ClubSnapshot,'founded'|'affiliates'|'distributable'>{const a=g as any,t=a.teams.find((t:any)=>t.id===a.teamId),rows=[...(a.business?.links||[]),...(a.world?.affiliations||[]),...(a.management?.affiliations||[]),...(a.business?.contracts||[])];const affiliates:NonNullable<ClubSnapshot['affiliates']>=[];
 for(const r of rows){if(!['board','ownership','sharedBoard'].includes(r.kind)||r.status&&r.status!=='active'||r.suspended||r.start>a.day||r.end<a.day)continue;const left=r.a||r.from||r.club||a.teamId,right=r.b||r.to||r.partner;if(left!==a.teamId&&right!==a.teamId)continue;const id=left===a.teamId?right:left,other=a.teams.find((t:any)=>t.id===id)||a.business?.partners?.find((t:any)=>t.id===id);if(!id||affiliates.some(p=>p.teamId===id))continue;affiliates.push({teamId:id,name:other?.name||PARTNERS.find(p=>p.id===id)?.name||id,league:other?.league||other?.series||PARTNERS.find(p=>p.id===id)?.series||'',ownership:r.ownership||'holding',share:100});}
 return {founded:!!t?.foundation,affiliates:affiliates.slice(0,30),distributable:availableDividend(g)};
}
export function acceptEmpireCapital(g:Game,amount:number){const o=ensureGameOffice(g),p=officePort(g);o.capitalBasis=(o.capitalBasis??p.balance)+amount;officeEntry(o,p,amount,'모기업 자본 지원','스포츠 엠파이어 증자',false);}
export function withdrawDividend(g:Game,amount:number){if(!Number.isInteger(amount)||amount<=0||amount>availableDividend(g))throw Error('배당 가능한 누적 현금 이익이 부족합니다. 저장을 갱신하세요.');const o=ensureGameOffice(g),p=officePort(g);officeEntry(o,p,-amount,'그룹 배당','스포츠 엠파이어로 운영 현금 이익 이전');}
