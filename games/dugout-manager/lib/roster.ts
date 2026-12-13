import {countsOnFortyMan,setInjuredList} from './forty-man';
import {recordNationalCallups,noteClubPromotion} from './player-event-facts';
import {selectionHealthy} from './injury-status';
import {squadEligible} from './national-squads';
import {youthPitchAllowance,type YouthPitchRule} from './youth-pitching';
import {rosterLimit,pitcherQuota} from './international-calendar';
import {baseballStrategy,coachProfile,coachFit} from './coaching-profiles';
import {fitsActiveRoster42,canParticipate,canRegister,contractOf,optionAssignment,checkMinorAssignment,registerMajor,registeredCount,registrationSpace} from './contracts';
import type {Game,Player,Team,Lineup,Position,LeagueId,Level,Tournament,RotationPolicy} from './baseball-types';
import {isPitcher,overall,DEFAULT_STRATEGY,addDays,activeLimit,rule,daysBetween,clamp} from './rules';
import {selectionScore} from './training';
import {eligibleForNationalTeam,realPersonId} from './player-nationality';
export function tournamentAt(g:Game,team?:string){return g.tournaments.find(t=>t.date<=g.day&&t.end>=g.day&&!t.champion&&(!team||t.teams.includes(team)));}
export function nationalPool(g:Game,team:string,tournament?:Tournament,candidates=g.players){
 const t=g.teams.find(t=>t.id===team);if(!t)return [];const byId=new Map(g.players.map(p=>[p.id,p])),teams=new Map(g.teams.map(t=>[t.id,t])),taken=new Set<string>();
 for(const [other,ids]of Object.entries(tournament?.rosters||{})){if(other===team)continue;const nation=g.teams.find(t=>t.id===other)?.nation;if(!nation)continue;for(const id of ids){const p=byId.get(id);if(p&&eligibleForNationalTeam(p,nation,tournament?.kind))taken.add(realPersonId(p));}}
 if(tournament)for(const other of g.tournaments)if(other.id!==tournament.id&&other.date<=tournament.end&&other.end>=tournament.date)for(const ids of Object.values(other.rosters))for(const id of ids){const p=byId.get(id);if(p)taken.add(realPersonId(p));}
 const selected=new Set(tournament?.rosters[team]||[]),unique=new Map<string,Player>();
 for(const p of candidates){if(!squadEligible(p,t.squad||'SENIOR')||((tournament?.kind==='GLOBALGAMES'||tournament?.kind==='GLOBALGAME_QUAL')&&p.age<18)||!eligibleForNationalTeam(p,t.nation,tournament?.kind)||!canParticipate(p)||taken.has(realPersonId(p))||!selectionHealthy(g,p)||(tournament?.kind==='APDC'&&p.age>29&&(p.draft?g.year-p.draft.year>=3:p.service>3))||(tournament&&tournament.kind!=='WDC'&&teams.get(p.team)?.league==='GLB'&&p.level==='active'))continue;
  const key=realPersonId(p),old=unique.get(key),priority=(q:Player)=>(selected.has(q.id)?2:0)+(q.team.startsWith('NAT_')?0:1);if(!old||priority(p)>priority(old))unique.set(key,p);
 }return [...unique.values()];
}
export function roster(g:Game,team:string,activeOnly=true){
 const t=g.teams.find(t=>t.id===team);if(!t)return [];const tour=tournamentAt(g,team);
 if(t.league==='NAT'){const selected=tour?.rosters[team],ids=selected&&new Set(selected);return ids?g.players.filter(p=>ids.has(p.id)&&squadEligible(p,t.squad||'SENIOR')&&eligibleForNationalTeam(p,t.nation,tour!.kind)&&(!activeOnly||canParticipate(p)&&selectionHealthy(g,p))):nationalPool(g,team,tour);}
 const called=new Set<string>();for(const tour of g.tournaments.filter(t=>t.date<=g.day&&t.end>=g.day&&!t.champion)){const byId=new Map(g.players.map(p=>[p.id,p]));for(const [national,ids]of Object.entries(tour.rosters)){const nation=g.teams.find(t=>t.id===national)?.nation;if(nation)for(const id of ids){const p=byId.get(id);if(p&&eligibleForNationalTeam(p,nation,tour.kind))called.add(realPersonId(p));}}}
 return g.players.filter(p=>p.team===team&&(!activeOnly||(canRegister(p)&&p.level==='active'&&selectionHealthy(g,p)&&!called.has(realPersonId(p))&&!(p.contract?.postseasonBlockedYear===g.year&&g.fixtures.some(f=>!f.done&&f.date===g.day&&f.league===t.league&&f.series&&[f.home,f.away].includes(team))))));
}
export function battingOrder(lineup:Lineup,players:Player[]):Lineup{
 const byId=new Map(players.map(p=>[p.id,p]));const slots=lineup.order.map((id,i)=>({id,pos:lineup.positions[i],p:byId.get(id)}));
 if(slots.length!==9||slots.some(s=>!s.p))return lineup;
 const result:typeof slots=[];
 const choose=(score:(p:Player)=>number)=>{slots.sort((a,b)=>score(b.p!)-score(a.p!)||a.id.localeCompare(b.id));result.push(slots.shift()!);};
 choose(p=>p.contact*.75+p.eye*.15+p.speed*.1);
 choose(p=>p.contact*.65+p.power*.35);
 choose(p=>p.contact*.5+p.power*.5);
 choose(p=>p.power*.75+p.contact*.25);
 choose(p=>p.power*.6+p.contact*.4);
 while(slots.length)choose(p=>p.contact*.6+p.power*.4);
 return {...lineup,order:result.map(s=>s.id),positions:result.map(s=>s.pos)};
}
// `vs`: throwing hand of the opposing starter; batters with the platoon edge are preferred (BB-03).
export function autoLineup(players:Player[],strategy=DEFAULT_STRATEGY(),vs?:'L'|'R'):Lineup{
 const positions:Position[]=['C','SS','CF','2B','3B','1B','LF','RF','DH'];const used=new Set<string>();
 const edge=(p:Player)=>!vs?0:(p.bats==='S'?2:p.bats!==vs?3:-2)*2;
 const order=positions.map(pos=>{const fit=(p:Player)=>(pos==='DH'?0:p.pos===pos?28:p.secondary.includes(pos)?24:0)+selectionScore(p)+edge(p);const p=players.filter(p=>!isPitcher(p)&&!used.has(p.id)).sort((a,b)=>fit(b)-fit(a)||a.id.localeCompare(b.id))[0];if(p)used.add(p.id);return p?.id||'';});
 const score=(p:Player)=>(p.pos==='SP'||p.secondary.includes('SP')?22:0)+p.stamina*.2+selectionScore(p);
 const rotation=players.filter(p=>isPitcher(p)||p.secondary.includes('SP')).sort((a,b)=>score(b)-score(a)).slice(0,6).map(p=>p.id);
 return battingOrder({order,positions,rotation,strategy},players);
}
export function autoSelectLineup(g:Game,team:string,orderOnly=false){
 if(g.match)throw Error('경기 결과를 확정한 후 라인업을 변경하세요.');
 if(g.career.mode==='owner')throw Error('구단주 모드에서는 감독이 라인업을 결정합니다.');
 if(![g.career.clubJob,g.career.nationalJob].includes(team))throw Error('지휘 중인 팀이 아닙니다.');
 const t=g.teams.find(t=>t.id===team)!,ps=roster(g,team);
 if(orderOnly&&t.lineup.order.some(id=>!ps.some(p=>p.id===id)))throw Error('출전 가능한 선수를 먼저 자동 선발하세요.');
 t.lineup=orderOnly?battingOrder(t.lineup,ps):carryPlan({...t.lineup,rotation:[]},autoLineup(ps,t.lineup.strategy),new Set(ps.map(p=>p.id)));return g;
}
export function maintainAIRoster(g:Game,team:string,delegate=false){
 const t=g.teams.find(t=>t.id===team);if(!t||t.league==='NAT'||team===g.career.clubJob&&g.career.mode!=='owner'&&!delegate)return;
 for(const p of g.players.filter(p=>p.team===team&&p.level==='active'&&!selectionHealthy(g,p)))setInjuredList(g,p,t.league==='GLB');
 const head=team===g.teamId?g.office?.staff.find(p=>p.role==='manager'):undefined,profile=coachProfile(head?.name||t.manager,head?.style);
 t.lineup.strategy=baseballStrategy(head?.name||t.manager,head?.style);
 // The September expanded roster contracts again in October. Remove ineligible
 // registrations first, protecting a playable batting order and pitching staff.
 for(let guard=0;guard<80&&registrationIssues(g,team).length;guard++){
  const active=g.players.filter(p=>p.team===team&&p.level==='active'),issues=registrationIssues(g,team).length;
  // An invalid old save can be over the pitching quota by more than
  // one. Removing a single arm then does not reduce the error count.
  const excessArms=t.league==='GLB'&&active.filter(isPitcher).length>(activeLimit(g,'GLB')===28?14:13);
  const candidates=active.filter(p=>excessArms?isPitcher(p):isPitcher(p)?active.filter(isPitcher).length>1:active.filter(q=>!isPitcher(q)).length>9).sort((a,b)=>(overall(a)+coachFit(profile,a))-(overall(b)+coachFit(profile,b)));
  let changed=false;
  for(const p of candidates){if(t.league==='GLB'){try{checkMinorAssignment(g,p);}catch{continue;}}const old=p.level;p.level=t.league==='GLB'?'AAA':'reserve';if(excessArms||registrationIssues(g,team).length<issues||active.length>activeLimit(g,t.league)){if(t.league==='GLB')optionAssignment(g,p);p.returnDate=addDays(g.day,t.league==='GLB'&&isPitcher(p)?15:10);changed=true;break;}p.level=old;}
  if(!changed)break;
 }
 const eligible=g.players.filter(p=>p.team===team&&canRegister(p)&&p.level!=='active'&&selectionHealthy(g,p)&&p.returnDate<=g.day).sort((a,b)=>overall(b)-overall(a));
 for(const p of eligible){const active=roster(g,team);if(active.length>=activeLimit(g,t.league))break;
  if(t.league==='GLB'&&activeLimit(g,'GLB')===28&&!fitsActiveRoster42(g,[...g.players.filter(q=>q.team===team&&q.level==='active'),p],true))continue;
  const prior=p.level,forty=p.forty;p.level='active';if(t.league==='GLB')p.forty=true;if(registrationIssues(g,team).length){p.level=prior;p.forty=forty;}else{noteClubPromotion(g,t,p,prior);const c=contractOf(g,p);c.optionStart='';if(t.league==='GLB')registerMajor(g,p);}}
 // KDL/JDL/TDL have no pitcher cap, so a full active roster could hold nothing but pitchers while batters sat in reserve and the
 // club could not field nine (a throw in createMatch). Swap the weakest surplus pitcher for the best eligible batter.
 for(let guard=0;guard<9;guard++){const active=roster(g,team);if(active.filter(p=>!isPitcher(p)).length>=9)break;const bat=eligible.find(p=>!isPitcher(p)&&p.level!=='active'&&p.team===team);if(!bat)break;
  if(active.length>=activeLimit(g,t.league as LeagueId)){const pitchers=active.filter(isPitcher).sort((a,b)=>overall(a)-overall(b));const out=pitchers.length>10?pitchers.find(p=>{if(t.league!=='GLB')return true;try{checkMinorAssignment(g,p);return true;}catch{return false;}}):undefined;if(!out)break;if(t.league==='GLB')optionAssignment(g,out);out.level=t.league==='GLB'?'AAA':'reserve';out.returnDate=addDays(g.day,10);}
  const prior=bat.level,forty=bat.forty;bat.level='active';if(t.league==='GLB')bat.forty=true;if(registrationIssues(g,team).length){bat.level=prior;bat.forty=forty;break;}noteClubPromotion(g,t,bat,prior);contractOf(g,bat).optionStart='';if(t.league==='GLB')registerMajor(g,bat);}
 {const ps=roster(g,team),built=autoLineup(ps,t.lineup.strategy);t.lineup=userManaged(g,team)?carryPlan(t.lineup,built,new Set(ps.map(p=>p.id))):built;}
}
// Existing careers must preserve 40-man rights. Rebuilding all rosters on a
// staff change or January rollover used to silently clear those protections.
export function refreshContractRoster(g:Game,t:Team){
 const all=g.players.filter(p=>p.team===t.id);
 for(const p of all.filter(p=>p.level==='active'&&(!canRegister(p)||!selectionHealthy(g,p)))){
  if(!selectionHealthy(g,p)){if(t.league==='GLB')setInjuredList(g,p,true);else p.level='IL';}else p.level=t.league==='GLB'?'AAA':'reserve';
 }
 for(const p of all.filter(p=>canRegister(p)&&selectionHealthy(g,p)&&p.contract?.rule5&&!p.contract.rule5.complete&&g.year>p.contract.rule5.year)){
  if(p.level==='active'||p.returnDate>g.day||!countsOnFortyMan(g.day,p)&&registeredCount(g,t)>=40)continue;
  const active=all.filter(x=>x.level==='active'),maxPitchers=activeLimit(g,'GLB')===28?14:13;
  const needPitcher=isPitcher(p)&&active.filter(isPitcher).length>=maxPitchers;
  if(active.length>=activeLimit(g,'GLB')||needPitcher){
   const candidates=active.filter(x=>!x.contract?.rule5||x.contract.rule5.complete).filter(x=>!needPitcher||isPitcher(x)).sort((a,b)=>overall(a)-overall(b));
   const candidate=candidates.find(x=>{try{checkMinorAssignment(g,x);return true;}catch{return false;}});
   if(candidate){optionAssignment(g,candidate);candidate.level='AAA';candidate.returnDate=addDays(g.day,isPitcher(candidate)?15:10);}else continue;
  }
  noteClubPromotion(g,t,p,p.level);p.level='active';registerMajor(g,p);
 }
 const healthy=all.filter(p=>canRegister(p)&&selectionHealthy(g,p)&&p.returnDate<=g.day),chosen=autoLineup(healthy);
 const ranked=[...new Set([...chosen.order,...healthy.filter(isPitcher).sort((a,b)=>overall(b)-overall(a)).slice(0,13).map(p=>p.id),...healthy.sort((a,b)=>overall(b)-overall(a)).map(p=>p.id)])];
 for(const id of ranked){if(all.filter(p=>p.level==='active').length>=activeLimit(g,t.league as LeagueId))break;const p=all.find(p=>p.id===id);if(!p||p.level==='active')continue;const old=p.level,forty=p.forty;p.level='active';if(t.league==='GLB')p.forty=true;if(registrationIssues(g,t.id).length){p.level=old;p.forty=forty;}else{noteClubPromotion(g,t,p,old);if(t.league==='GLB')registerMajor(g,p);}}
 {const ps=roster(g,t.id),built=autoLineup(ps,t.lineup.strategy);t.lineup=userManaged(g,t.id)?carryPlan(t.lineup,built,new Set(ps.map(p=>p.id))):built;}
}
export function repairLineup(g:Game,team:string,available=roster(g,team)){
 const t=g.teams.find(t=>t.id===team)!;const batters=available.filter(p=>!isPitcher(p));
 const built=autoLineup(available,t.lineup.strategy),seen=new Set<string>(),ids=new Set(batters.map(p=>p.id));
 // Reserve valid choices first, then fill every missing slot without duplicates.
 const order=Array.from({length:9},(_,i)=>{const id=t.lineup.order[i];if(ids.has(id)&&!seen.has(id)){seen.add(id);return id;}return '';});
 const positions=t.lineup.positions.length===9?t.lineup.positions.slice():built.positions;
 for(let i=0;i<9;i++)if(!order[i]){const pos=positions[i],fit=(p:Player)=>selectionScore(p)+(pos==='DH'?0:p.pos===pos?28:p.secondary.includes(pos)?24:0);const p=batters.filter(p=>!seen.has(p.id)).sort((a,b)=>fit(b)-fit(a)||a.id.localeCompare(b.id))[0];if(p){order[i]=p.id;seen.add(p.id);}}
 t.lineup.order=order;t.lineup.positions=positions;const pitchers=new Set(available.filter(p=>isPitcher(p)||p.secondary.includes('SP')).map(p=>p.id));t.lineup.rotation=[...new Set(t.lineup.rotation.filter(id=>pitchers.has(id)))];if(t.lineup.rotation.length<3)t.lineup.rotation=built.rotation;
}
// ---- Starter order (BB-02) -------------------------------------------------
// 'fixed'     : the rotation array is the order. The pitcher whose turn it is starts; if he cannot, the next
//               one in order moves up (the reason is recorded) and the order continues after whoever started.
// 'available' : any rotation member who can start, longest rest first.
// AI clubs, owner-mode clubs and assistant-run games of AI clubs always use 'available'.
export type StarterPlan={id:string;planned:string;policy:RotationPolicy;reason:string;skipped:{id:string;reason:string}[];next:string};
export const STARTER_REST_DAYS=5;
export const userManaged=(g:Game,team:string)=>g.career.mode!=='owner'&&(team===g.career.clubJob||team===g.career.nationalJob);
export const rotationPolicy=(g:Game,t:Team):RotationPolicy=>userManaged(g,t.id)?(t.lineup.rotationPolicy||'fixed'):'available';
// Empty string: able to start on that day.
export function starterBlock(g:Game,p:Player,day=g.day,limit?:number,pitchRule?:YouthPitchRule){
 if(!selectionHealthy(g,p))return '부상';
 if((limit||pitchRule)&&!canPitch(g,p,limit,pitchRule))return '대회 의무 휴식';
 const rest=daysBetween(p.lastPitch||'2020-01-01',day),ahead=Math.max(0,daysBetween(g.day,day));
 if(p.lastPitch&&p.lastPitchCount>=50&&rest<STARTER_REST_DAYS)return '휴식일 부족';
 if(p.lastPitch&&p.lastPitchCount>=25&&rest<2)return '연투 제한';
 if(p.fatigue-ahead*11>=45)return '피로 누적';
 return '';
}
export function starterPlan(g:Game,team:string,options:{limit?:number;pitchRule?:YouthPitchRule;day?:string}={}):StarterPlan{
 const t=g.teams.find(t=>t.id===team)!,day=options.day||g.day,user=userManaged(g,team);
 let ps=roster(g,team).filter(p=>isPitcher(p)||p.secondary.includes('SP'));
 // An AI club must always be able to play: borrow from the wider squad rather than stop the calendar.
 if(!ps.length&&!user){const all=roster(g,team,false).filter(p=>selectionHealthy(g,p));ps=all.filter(isPitcher);if(!ps.length)ps=all;}
 const pool=options.limit||options.pitchRule?ps.filter(p=>canPitch(g,p,options.limit,options.pitchRule)):ps;
 if(!pool.length)throw Error('등판 가능한 투수가 없습니다. 콜업 또는 대표팀 명단을 확인하세요.');
 const byId=new Map(ps.map(p=>[p.id,p])),policy=rotationPolicy(g,t),rot=[...new Set(t.lineup.rotation)].filter(id=>byId.has(id));
 const block=(p:Player)=>starterBlock(g,p,day,options.limit,options.pitchRule),rest=(p:Player)=>daysBetween(p.lastPitch||'2020-01-01',day);
 const skipped:StarterPlan['skipped']=[],start=Math.max(0,rot.indexOf(t.lineup.nextStarter||''));
 let chosen='',planned=rot[start]||'',next=rot[start]||'';
 if(policy==='fixed'){for(let i=0;i<rot.length;i++){const id=rot[(start+i)%rot.length],why=block(byId.get(id)!);if(!why){chosen=id;next=rot[(start+i+1)%rot.length];break;}skipped.push({id,reason:why});}}
 else{const open=rot.filter(id=>{const why=block(byId.get(id)!);if(why)skipped.push({id,reason:why});return !why;}).map(id=>byId.get(id)!).sort((a,b)=>rest(b)-rest(a)||starterScore(b,t)-starterScore(a,t)||a.id.localeCompare(b.id));chosen=open[0]?.id||'';planned=chosen;next='';}
 let reason='';
 if(chosen){if(policy==='fixed'&&chosen!==planned)reason=`${byId.get(planned)!.name} ${skipped[0].reason} · 다음 순번 ${byId.get(chosen)!.name} 등판`;}
 else{
  // Nobody in the rotation can go: a spot starter from outside it, and the order itself does not move.
  const rank=(list:Player[])=>list.slice().sort((a,b)=>starterScore(b,t)-starterScore(a,t)||a.id.localeCompare(b.id));
  const spot=rank(pool.filter(p=>!rot.includes(p.id)&&!block(p)))[0];
  const forced=spot||pool.slice().sort((a,b)=>rest(b)-rest(a)||starterScore(b,t)-starterScore(a,t)||a.id.localeCompare(b.id))[0];
  chosen=forced.id;if(!planned)planned=chosen;
  reason=spot?`로테이션 전원 등판 불가 · 임시 선발 ${forced.name}`:`가용 투수 부족 · ${forced.name} 강행 등판`;
 }
 return {id:chosen,planned,policy,reason,skipped,next};
}
export function readyStarter(g:Game,team:string,limit?:number,pitchRule?:YouthPitchRule){
 const t=g.teams.find(t=>t.id===team)!,plan=starterPlan(g,team,{limit,pitchRule}),p=g.players.find(p=>p.id===plan.id)!;
 if(plan.policy==='fixed'&&plan.next)t.lineup.nextStarter=plan.next;else delete t.lineup.nextStarter;
 if(userManaged(g,team)||team===g.career.clubJob)t.lineup.starterNote={date:g.day,id:plan.id,planned:plan.planned,reason:plan.reason};
 return p;
}
// Keep the manager's rotation plan when a lineup is rebuilt (assistant games, roster refresh, auto-select).
export function carryPlan(from:Lineup,to:Lineup,valid?:Set<string>):Lineup{
 const rot=[...new Set(valid?from.rotation.filter(id=>valid.has(id)):from.rotation)];
 return {...to,...(rot.length>=3?{rotation:rot}:{}),...(from.vsL?{vsL:from.vsL}:{}),...(from.depth?{depth:from.depth}:{}),...(from.bullpen?{bullpen:from.bullpen}:{}),...(from.subs?{subs:from.subs}:{}),...(from.dayNote?{dayNote:from.dayNote}:{}),...(from.rotationPolicy?{rotationPolicy:from.rotationPolicy}:{}),...(from.nextStarter?{nextStarter:from.nextStarter}:{}),...(from.starterNote?{starterNote:from.starterNote}:{})};
}
export function setRotationPolicy(g:Game,team:string,policy:RotationPolicy){
 if(g.match)throw Error('경기 결과를 확정한 후 라인업을 변경하세요.');if(g.career.mode==='owner')throw Error('구단주 모드에서는 감독이 라인업을 결정합니다.');
 if(![g.career.clubJob,g.career.nationalJob].includes(team))throw Error('지휘 중인 팀이 아닙니다.');if(!['fixed','available'].includes(policy))throw Error('선발 순서 정책을 선택하세요.');
 const t=g.teams.find(t=>t.id===team)!;t.lineup.rotationPolicy=policy;if(policy==='available')delete t.lineup.nextStarter;return g;
}
export function setNextStarter(g:Game,team:string,id:string){
 if(g.match)throw Error('경기 결과를 확정한 후 라인업을 변경하세요.');if(g.career.mode==='owner')throw Error('구단주 모드에서는 감독이 라인업을 결정합니다.');
 if(![g.career.clubJob,g.career.nationalJob].includes(team))throw Error('지휘 중인 팀이 아닙니다.');
 const t=g.teams.find(t=>t.id===team)!;if(!t.lineup.rotation.includes(id))throw Error('로테이션에 등록된 투수를 선택하세요.');t.lineup.nextStarter=id;return g;
}
// A club the user does not run must field nine: fill gaps from the whole squad instead of throwing.
export function emergencyLineup(g:Game,team:string){
 const t=g.teams.find(t=>t.id===team)!,seen=new Set(t.lineup.order.filter(Boolean));if(seen.size===9&&t.lineup.order.length===9)return;
 const all=roster(g,team,false).filter(p=>selectionHealthy(g,p)),pool=[...all.filter(p=>!isPitcher(p)).sort((a,b)=>overall(b)-overall(a)),...all.filter(isPitcher).sort((a,b)=>overall(b)-overall(a))];
 const order:string[]=[],used=new Set<string>();
 for(let i=0;i<9;i++){let id=t.lineup.order[i];if(!id||used.has(id)){id=pool.find(p=>!used.has(p.id)&&!seen.has(p.id))?.id||pool.find(p=>!used.has(p.id))?.id||'';}if(id)used.add(id);order.push(id);}
 t.lineup.order=order;if(t.lineup.positions.length!==9)t.lineup.positions=['C','SS','CF','2B','3B','1B','LF','RF','DH'];
}
function starterScore(p:Player,t:Team){return selectionScore(p)+(p.pos==='SP'||p.secondary.includes('SP')?16:0)+(t.lineup.rotation.includes(p.id)?10:0)-p.fatigue*.5;}
export function canPitch(g:Game,p:Player,wdcLimit?:number,pitchRule?:YouthPitchRule){if(pitchRule)return selectionHealthy(g,p)&&youthPitchAllowance(p,g.day,pitchRule)>0;if(!selectionHealthy(g,p))return false;if(!wdcLimit)return true;const rest=daysBetween(p.lastPitch||'2020-01-01',g.day);const consecutive=p.previousPitch&&daysBetween(p.previousPitch,p.lastPitch)===1;return rest>(p.lastPitchCount>=50?4:p.lastPitchCount>=30||consecutive?1:0);}
export function registrationIssues(g:Game,team:string,players=roster(g,team,false).filter(p=>p.level==='active')){const t=g.teams.find(t=>t.id===team)!;if(t.league==='NAT')return [];const errors:string[]=[];if(players.length>activeLimit(g,t.league))errors.push(`1군 등록은 최대 ${activeLimit(g,t.league)}명입니다.`);if(t.league==='GLB'){const max=activeLimit(g,'GLB')===28?14:13;if(players.filter(isPitcher).length>max)errors.push(`투수는 최대 ${max}명입니다.`);if(g.players.filter(p=>p.team===team&&countsOnFortyMan(g.day,p)).length>40)errors.push('40인 보호명단에 자리가 없습니다.');}
 const foreigners=players.filter(p=>p.nation!==t.nation&&!(p.nation==='UNK'&&t.league==='JDL'&&p.id.startsWith('jdl_')));if(t.league==='KDL'){const asia=foreigners.filter(p=>['JPN','TPE','CHN','AUS','PHI','HKG','THA'].includes(p.nation));const regular=foreigners.filter(p=>!asia.slice(0,1).includes(p));if(regular.length>3||foreigners.length>4)errors.push('외국인 3명 + 아시아쿼터 1명까지 등록할 수 있습니다.');if(regular.filter(isPitcher).length>2||regular.filter(p=>!isPitcher(p)).length>2)errors.push('일반 외국인은 투수·타자 각각 최대 2명입니다.');}if(t.league==='JDL'&&foreigners.length>5)errors.push('외국인 등록은 최대 5명입니다.');if(t.league==='TDL'&&foreigners.length>3)errors.push('1군 외국인 등록은 최대 3명입니다.');return errors;}
export function movePlayer(g:Game,id:string,to:Level,replacement?:string){if(g.match)throw Error('경기 결과를 확정한 후 선수단을 변경하세요.');const p=g.players.find(p=>p.id===id);if(!p||p.team!==g.career.clubJob)throw Error('내 구단 선수만 이동할 수 있습니다.');const t=g.teams.find(t=>t.id===p.team)!;if(t.league==='NAT')throw Error('대표팀에는 2군이 없습니다.');if(!canParticipate(p))throw Error('공시·제한 상태를 먼저 해결하세요.');if(t.league==='GLB'&&p.level==='IL'&&to!=='IL'&&p.forty&&!countsOnFortyMan(g.day,p)){if(p.returnDate>g.day)throw Error(`${p.returnDate}부터 다시 등록할 수 있습니다.`);registrationSpace(g,t,p);}if(to==='active'){if(!canRegister(p))throw Error('육성 계약 선수를 정식 선수로 전환한 후 콜업하세요.');if(!selectionHealthy(g,p))throw Error('아직 부상에서 회복하지 못했습니다.');const replacing=replacement?g.players.find(x=>x.id===replacement&&x.team===p.team&&x.level==='IL'&&x.injuryUntil>g.day):null;if(p.returnDate>g.day&&!replacing)throw Error(`${p.returnDate}부터 다시 등록할 수 있습니다.`);const proposed=structuredClone(g);const pp=proposed.players.find(x=>x.id===id)!;pp.level='active';if(t.league==='GLB')pp.forty=true;const errors=registrationIssues(proposed,p.team);if(errors.length)throw Error(errors[0]);noteClubPromotion(g,t,p,p.level);p.level='active';contractOf(g,p).optionStart='';if(t.league==='GLB')registerMajor(g,p);}
 else{if(to==='IL'&&selectionHealthy(g,p))throw Error('부상 선수만 부상자 명단에 등록할 수 있습니다.');if(to!=='IL'&&!rule(t.league).reserve.includes(to))throw Error('해당 구단의 육성 단계가 아닙니다.');if(p.level==='active'){if(t.league==='GLB'&&to!=='IL'){optionAssignment(g,p);}p.returnDate=addDays(g.day,t.league==='GLB'&&(isPitcher(p)||p.secondary.includes('SP'))?15:10);}if(to==='IL'&&t.league==='GLB'&&p.level!=='IL')setInjuredList(g,p,true);else p.level=to;}
 repairLineup(g,p.team);g.news.unshift({date:g.day,text:`${p.name} · ${to==='active'?'1군 콜업':to==='IL'?'부상자 명단':to==='reserve'?'2군 이동':to+' 이동'}`});return g;}
export function setBattingOrder(g:Game,team:string,index:number,id:string){if(g.career.mode==='owner')throw Error('구단주 모드에서는 감독이 라인업을 결정합니다.');if(g.match)throw Error('경기 중에는 교체 메뉴를 사용하세요.');const t=g.teams.find(t=>t.id===team)!;if(![g.career.clubJob,g.career.nationalJob].includes(team))throw Error('지휘 중인 팀이 아닙니다.');const p=roster(g,team).find(p=>p.id===id&&!isPitcher(p));if(!p)throw Error('출전 가능한 타자를 선택하세요.');const previous=t.lineup.order.indexOf(id);if(previous>=0)[t.lineup.order[previous],t.lineup.order[index]]=[t.lineup.order[index],id];else t.lineup.order[index]=id;return g;}
export function selectNational(g:Game,team:string,ids:string[]){if(g.match)throw Error('경기를 마친 후 명단을 변경하세요.');const tour=g.tournaments.find(t=>t.teams.includes(team)&&t.date>=g.day)||tournamentAt(g,team);if(!tour)throw Error('선발할 대회가 없습니다.');if(g.day>=tour.date)throw Error('대회 개막 후에는 등록 명단을 바꿀 수 없습니다.');const pool=nationalPool(g,team,tour),max=rosterLimit(tour);const ps=pool.filter(p=>ids.includes(p.id));if(ids.length!==max||new Set(ids).size!==max||ps.length!==max)throw Error(`선발 가능한 선수 ${max}명을 선택하세요.`);if(ps.filter(isPitcher).length<pitcherQuota(tour)||ps.filter(p=>p.pos==='C').length<2)throw Error('투수 정원과 포수 2명을 확보하세요.');if(tour.kind==='APDC'&&ps.filter(p=>p.age>24&&(p.draft?g.year-p.draft.year>=3:p.service>3)).length>3)throw Error('APDC 오버에이지 선수는 29세 이하 최대 3명입니다.');recordNationalCallups(g,tour,team,ps);tour.rosters[team]=ids;const t=g.teams.find(t=>t.id===team)!;t.lineup=autoLineup(ps,t.lineup.strategy);return g;}
