import {selectionHealthy} from './injury-status';
import {eventPool} from './national-eligibility';
import {canonicalNation} from './nation-catalog';
import {normalizeGenerated} from './people-policy';
import {autoXI,notify,type Game,type Match,type Player} from './game';
import {youthPlayer} from './player-lifecycle';
import {clubUnavailable} from './player-development';
import {autoTournamentList,needsTournamentList,nextClubCompetition,tournamentListKey,tournamentPlayers,tournamentWindow,validateTournamentList} from './tournament-registration';
import {autoRegistration,eligibleXI} from './registration';
import {associationOf} from './competition-policy';
import {FORMATIONS} from './formations';
import {dpCharge,salaryBudget,USD_PER_EUR} from './afd-budget';
import type {Competition} from './world-types';

/** Replenish only missing national-team depth, including old migrated saves. */
export function prepareNationalMatchSquad(g:Game,country:string,competition?:Competition):Game{
 const code=canonicalNation(country),pool=eventPool(g.players.filter(p=>canonicalNation(p.nation)===code&&selectionHealthy(g,p)&&p.lastAppearance!==g.day),competition);
 const keepers=pool.filter(p=>p.pos==='GK').length,fielders=pool.length-keepers;
 if(keepers>=1&&fielders>=10)return g;
 const positions=['LB','CB','CB','RB','DM','CM','AM','LW','RW','ST'],ids=new Set(g.players.map(p=>p.id)),additions:Player[]=[];
 const year=Number(g.day.slice(0,4));let index=0;
 for(const pos of [...(keepers?[]:['GK']),...Array.from({length:Math.max(0,10-fielders)},(_,i)=>positions[(fielders+i)%positions.length])]){
  while(ids.has(`nationalreserve:${code}:${year}:${index}`))index++;
  const id=`nationalreserve:${code}:${year}:${index++}`;
  const p=normalizeGenerated({...youthPlayer(g,'INT-POOL',year,index),id,nation:code,pos,positions:[pos],number:30+index%60},'football',year);
  additions.push(p);ids.add(id);
 }
 const teams=g.teams.some(t=>t.id==='INT-POOL')?g.teams:[...g.teams,{id:'INT-POOL',name:'국가대표 선수 풀',short:'국가대표 선수 풀',abbr:'INT',color:'#748d8e',logo:'',league:'international',inactive:true}];
 return {...g,teams,players:[...g.players,...additions]};
}

/** Repair squads damaged by the old generated-person migration. Never delete real players. */
export function ensureClubSquads(g:Game):Game{
 const counts=new Map<string,Player[]>();for(const p of g.players){const rows=counts.get(p.teamId)||[];rows.push(p);counts.set(p.teamId,rows);}
 let out=g;
 for(const t of g.teams){
  if(t.inactive||t.id===g.teamId||t.id.startsWith('NT:')||['FREE','INT-POOL'].includes(t.id))continue;
  const roster=counts.get(t.id)||[];
  if(roster.length<11||!roster.some(p=>p.pos==='GK'))out=addReserves(out,t.id,roster);
 }
 return out;
}
function addReserves(g:Game,team:string,available:Player[],requiredKeepers=1,positionsNeeded?:string[]):Game{
 const additions:Player[]=[],ids=new Set(g.players.map(p=>p.id)),club=g.teams.find(t=>t.id===team),year=Number(g.day.slice(0,4));
 const positions=['LB','CB','CB','RB','DM','CM','AM','LW','RW','ST'];
 const keepers=available.filter(p=>p.pos==='GK').length,fielders=available.length-keepers;
 const needed=positionsNeeded||[...Array.from({length:Math.max(0,requiredKeepers-keepers)},()=> 'GK'),...Array.from({length:Math.max(0,12-fielders)},(_,i)=>positions[(fielders+i)%positions.length])];
 let index=0;
 for(const pos of needed){
  while(ids.has(`matchreserve:${team}:${year}:${index}`))index++;
  const id=`matchreserve:${team}:${year}:${index++}`;if(ids.has(id))continue;
  const p=youthPlayer(g,team,year,index),age=18+index%3,association=associationOf(club);
  additions.push({...p,id,pos,positions:[pos],age,dob:`${year-age}-01-01`,rating:Math.min(55,p.rating),wage:300,abilitySource:'감독의 긴급 아카데미 콜업',number:30+index%60,nation:canonicalNation(({kor:'KORS',srb:'SBA',cod:'RDC',fij:'FJI'} as Record<string,string>)[association]||association.toUpperCase()||p.nation)});
  ids.add(id);
 }
 return {...g,players:[...g.players,...additions]};
}
export function prepareAiMatchSquad(g:Game,team:string,competition?:Competition,delegated=false):Game{
 if(!delegated&&team===g.teamId&&g.career?.mode!=='owner'||team.startsWith('NT:'))return g;
 const available=g.players.filter(p=>p.teamId===team&&selectionHealthy(g,p)&&!clubUnavailable(g,p,g.day));
 const owner=team===g.teamId&&g.career?.mode==='owner',keepers=available.filter(p=>p.pos==='GK').length,minimum=owner?2:1;
 let out=available.length-keepers<10||keepers<minimum?addReserves(g,team,available,minimum):g;
 if(out.world&&needsTournamentList(competition)){
  const key=tournamentListKey(competition!,team),old=out.world.tournamentLists?.[key],window=tournamentWindow(out,competition!);
  const eligible=tournamentPlayers(out,competition!,team).filter(p=>selectionHealthy(out,p)&&!clubUnavailable(out,p,out.day));
  let invalid=false;if(old)try{validateTournamentList(out,competition!,old);}catch{invalid=true;}
  const registeredKeepers=eligible.filter(p=>p.pos==='GK').length;
  const open=window.period==='main'&&out.day<=window.deadline||!!competition!.qualification&&out.day<=window.normalDeadline!;
  if(!old||invalid||eligible.length-registeredKeepers<10||registeredKeepers<minimum||owner&&open){
   // AI emergency replacements are a game adaptation after the deadline.
   // Keep valid frozen lists otherwise; retain roster/homegrown/B-list limits,
   // real injuries, and tenure instead of bypassing match validation.
   const list=autoTournamentList(out,competition!,team,open?[]:[...(old?.listA||[]),...(old?.listB||[])]);
   if(old&&!open){list.baseline=[...old.baseline];list.additions=[...new Set([...old.additions,...list.listA.filter(id=>!old.baseline.includes(id))])];}
   list.locked=out.day>(window.normalDeadline||window.deadline);
   validateTournamentList(out,competition!,list);
   out={...out,world:{...out.world,tournamentLists:{...out.world.tournamentLists,[key]:list}}};
  }
 }
 return out;
}

/** Owner careers delegate registration as well as tactics to their hired coach. */
export function prepareOwnerRegistration(g:Game,delegated=false):Game{
 if((!delegated&&g.career?.mode!=='owner')||g.match)return g;
 const before=g,cup=nextClubCompetition(g),key=cup?tournamentListKey(cup,g.teamId):'',oldList=g.world?.tournamentLists?.[key];
 let out=prepareAiMatchSquad(g,g.teamId,cup,delegated);
 const register=(game:Game)=>({...game,registrations:{...game.registrations,[game.teamId]:autoRegistration(game)}});
 out=register(out);
 if(!needsTournamentList(cup)){
  const lineup=eligibleXI(out),players=new Map(out.players.map(p=>[p.id,p]));
  const keepers=lineup.filter(id=>players.get(id)?.pos==='GK').length,fielders=lineup.length-keepers;
  if(!keepers||fielders<10){
   // Foreign-player/senior limits can leave a large squad with fewer than 11
   // legal starters. Local academy players fill only that measured shortfall.
   const roles=(FORMATIONS[out.tactics.formation]||FORMATIONS['4-3-3']).slice(1);
   const needed=[...(!keepers?['GK']:[]),...roles.slice(fielders,10)];
   out=register(addReserves(out,out.teamId,[],1,needed));
  }
 }
 // Repair stale DP selections without changing contracts or waiving the cap.
 if(out.teams.find(t=>t.id===out.teamId)?.league==='usa.1'&&!salaryBudget(out).valid){
  const designated=out.players.filter(p=>p.teamId===out.teamId).sort((a,b)=>(b.wage*52*USD_PER_EUR-dpCharge(b))-(a.wage*52*USD_PER_EUR-dpCharge(a))).slice(0,3).filter(p=>p.wage*52*USD_PER_EUR>dpCharge(p)).map(p=>p.id);
  out={...out,afdBudget:{initialized:true,designated:{...out.afdBudget?.designated,[out.teamId]:designated}}};
 }
 const added=out.players.length-before.players.length,list=out.world?.tournamentLists?.[key];
 const changed=!!list&&(JSON.stringify(list.listA)!==JSON.stringify(oldList?.listA)||JSON.stringify(list.listB)!==JSON.stringify(oldList?.listB));
 if(added||changed)out=notify(out,'감독의 경기 준비 보고',`${cup?.name||'다음 경기'} 출전 자격을 점검했습니다. ${changed?'대회 등록 명단과 골키퍼 구성을 자동으로 정비했습니다. ':''}${added?`부상·차출·등록 한도로 부족한 자리에 아카데미 선수 ${added}명을 콜업했습니다. `:''}${changed&&list?.locked?'등록 마감 후 출전 불가 상황에는 게임 내 긴급 대체 등록을 적용했습니다. ':''}선발과 교체 명단은 감독이 구성합니다.`);
 return out;
}
export function repairSavedMatchSquads(g:Game):Game{
 if(!g.match)return g;
 let out=g;
 const match:Match={...g.match};
 for(const side of ['home','away'] as const){
  const key=side==='home'?'homeXI':'awayXI',old=match[key];
  const valid=[...new Set(old)].filter(id=>out.players.some(p=>p.id===id));
  if(valid.length===11||match.healthEvents?.length)continue;
  // Preserve participants and match progress; append missing slots only.
  out=prepareAiMatchSquad(out,match[side]);
  const pool=out.players.filter(p=>p.teamId===match[side]&&selectionHealthy(out,p)&&!match.off.includes(p.id));
  match[key]=[...valid,...autoXI(pool).filter(id=>!valid.includes(id))].slice(0,11);
 }
 return {...out,match};
}
