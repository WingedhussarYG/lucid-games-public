import {type Game,type Player} from './game';
export const AFD_CAP=6425000,AFD_CHARGE=803125,USD_PER_EUR=1.1;
export type AfdBudget={designated:Record<string,string[]>;initialized:boolean};
const annual=(p:Player)=>p.wage*52*USD_PER_EUR;
// Older sandbox saves could accumulate more than three automatic DP registrations.
// Repair this derived list only; player contracts, wages and finances stay intact.
export function normalizeAfdBudget(g:Game):Game{
 const b=g?.afdBudget;if(!b||typeof b!=='object'||!b.designated||typeof b.designated!=='object'||Array.isArray(b.designated)||!Array.isArray(g.players)||g.players.length>50000)return g;
 const entries=Object.entries(b.designated);if(entries.some(([,ids])=>!Array.isArray(ids)||!ids.every(id=>typeof id==='string'&&id.length>0&&id.length<=100)))return g;
 const roster=new Map(g.players.filter(p=>p&&typeof p.id==='string'&&typeof p.teamId==='string').map(p=>[p.id,p.teamId]));let changed=false;
 const designated=Object.fromEntries(entries.map(([club,ids])=>{const active=[...new Set(ids)].filter(id=>roster.get(id)===club).slice(0,3);if(active.length!==ids.length||active.some((id,i)=>id!==ids[i]))changed=true;return [club,active];}));
 return changed?{...g,afdBudget:{...b,designated}}:g;
}
export function dpCharge(p:Player){return p.age<=20?150000:p.age<=23?200000:AFD_CHARGE;}
export function salaryBudget(g:Game,club=g.teamId,extra?:Player){
 const ps=[...g.players.filter(p=>p.teamId===club&&p.id!==extra?.id),...(extra?[extra]:[])].sort((a,b)=>annual(b)-annual(a));
 const explicit=[...new Set(g.afdBudget?.designated[club]||[])].filter(id=>ps.some(p=>p.id===id));
 const designated=extra?[...explicit.filter(id=>id!==extra.id),...(annual(extra)>AFD_CHARGE?[extra.id]:[])]:explicit;
 const charges=ps.slice(0,20).map(p=>({p,dp:designated.includes(p.id),charge:designated.includes(p.id)?dpCharge(p):annual(p)}));
 return {designated,charges,total:charges.reduce((s,x)=>s+x.charge,0),cap:AFD_CAP,valid:designated.length<=3&&charges.every(x=>x.dp||x.charge<=AFD_CHARGE)&&charges.reduce((s,x)=>s+x.charge,0)<=AFD_CAP};
}
export function initializeAfdBudget(g:Game):Game{
 if(g.afdBudget)return normalizeAfdBudget(g);const designated:Record<string,string[]>={},updates=new Map<string,Player>();
 for(const t of g.teams.filter(t=>t.league==='usa.1')){const ps=g.players.filter(p=>p.teamId===t.id).sort((a,b)=>b.wage-a.wage);designated[t.id]=ps.slice(0,3).filter(p=>annual(p)>AFD_CHARGE).map(p=>p.id);const normal=ps.filter(p=>!designated[t.id].includes(p.id)),remaining=AFD_CAP-designated[t.id].reduce((s,id)=>s+dpCharge(ps.find(p=>p.id===id)!),0);const total=normal.slice(0,20-designated[t.id].length).reduce((s,p)=>s+Math.min(AFD_CHARGE,annual(p)),0);const scale=Math.min(1,remaining*.92/Math.max(1,total));for(const p of normal)updates.set(p.id,{...p,wage:Math.floor(Math.min(AFD_CHARGE,annual(p))*scale/52/USD_PER_EUR)});}
 return {...g,players:g.players.map(p=>updates.get(p.id)||p),afdBudget:{designated,initialized:true}};
}
export function checkAfdSigning(g:Game,p:Player,wage:number,club=g.teamId){if((g.career?.sandbox&&club===g.career.clubJob)||g.teams.find(t=>t.id===club)?.league!=='usa.1')return;const check=salaryBudget(g,club,{...p,teamId:club,wage});if(!check.valid)throw Error('AFD 샐러리캡 또는 DP 최대 3명 한도를 초과합니다. 등록·급여 화면에서 기존 DP를 조정하거나 선수를 매각하세요.');}
export function registerDP(g:Game,id:string,enabled:boolean):Game{g=normalizeAfdBudget(g);if(g.career?.mode==='owner')throw Error('선수 등록은 감독이 관리합니다.');const p=g.players.find(p=>p.id===id&&p.teamId===g.teamId);if(!p||g.teams.find(t=>t.id===g.teamId)?.league!=='usa.1')throw Error('AFD 구단 선수를 선택하세요.');const designated=[...(g.afdBudget?.designated[g.teamId]||[])].filter(x=>x!==id);if(enabled)designated.push(id);if(designated.length>3)throw Error('DP는 최대 3명입니다.');return {...g,afdBudget:{initialized:true,designated:{...g.afdBudget?.designated,[g.teamId]:designated}}};}
export function attachAfdSigning(g:Game,p:Player,club=g.teamId):Game{g=normalizeAfdBudget(g);if(g.teams.find(t=>t.id===club)?.league!=='usa.1')return g;const ids=[...new Set(g.afdBudget?.designated[club]||[])].filter(id=>g.players.some(p=>p.id===id&&p.teamId===club));if(annual(p)>AFD_CHARGE&&!ids.includes(p.id)&&ids.length<3)ids.push(p.id);return {...g,afdBudget:{initialized:true,designated:{...g.afdBudget?.designated,[club]:ids}}};}
