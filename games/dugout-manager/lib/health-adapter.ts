import {injuryFor,injuredRoster} from './injury-status';
import {realPersonId} from './player-nationality';
import {absoluteDay,healthDate,newHealth,medicalFactors,sampleInjury,applyInjury,migrateInjury,recoverInjury,recordLoad,unavailable,recovering,pruneHealth,type Sport,type Injury,type Care,type HealthState} from './health';
import {syncMedia} from './media-adapter';
const SPORT:string='baseball';
export const healthToday=(g:any)=>absoluteDay(g.day,g.year);
export const healthId=(p:any):string=>realPersonId(p);
const people=(g:any):any[]=>g.players||g.drivers||[];
const teamMaps=new WeakMap<any[],Map<string,any>>();
function teamOf(g:any,id:string){if(!g.teams)return;let index=teamMaps.get(g.teams);if(!index){index=new Map(g.teams.map((t:any)=>[t.id,t]));teamMaps.set(g.teams,index!);}return index!.get(id);}
export function healthState(g:any):HealthState{const f=g.managerFeatures??={version:1,captains:{},leadership:{},national:{},form:{},affiliations:[]};return f.health??=newHealth(g.seed||1,healthToday(g));}
/** Upgrade legacy saves once, without rolling injuries or consuming a recovery day. */
export function hydrateHealth<T>(g:T):T{const game=g as any;if(game.managerFeatures?.health)return g;healthState(game);for(const p of people(game))mirrorHealth(game,p);return g;}
export function medicalCare(g:any,p?:any):Care{
 const own=g.career?.clubJob||g.career?.job||g.club||g.teamId,team=p?(p.teamId||p.team):own,t=SPORT==='football'||SPORT==='esports'?undefined:teamOf(g,team),isOwn=team===own||team===g.office?.teamId;
 const facility=SPORT==='esports'?(isOwn?g.facilities.wellness:1):SPORT==='football'?(isOwn?(g.career?.owner?.facilities?.medical??g.office?.board?.facilities?.medical??0):1):(t?.facilities?.medical??1);
 const staff=SPORT==='esports'?(g.staff||[]).filter((s:any)=>s.team===team):isOwn?(g.office?.staff||[]):[];
 const head=Math.max(0,...staff.filter((s:any)=>s.role==='medical_head').map((s:any)=>s.rating||0)),medics=staff.filter((s:any)=>s.role==='medic'),rehab=medics.length?medics.reduce((n:number,s:any)=>n+(s.rating||0),0)/medics.length:0;
 return {facility,head,rehab};
}
function legacyUntil(g:any,p:any,day:number){return SPORT==='football'?day+(p.injury||0):SPORT==='esports'?(p.injuredUntil>10000?p.injuredUntil:p.injuredUntil>g.day?absoluteDay(p.injuredUntil,g.year):0):p.injuryUntil?absoluteDay(p.injuryUntil):0;}
export function mirrorHealth(g:any,p:any,day=healthToday(g)){
 const state=healthState(g),id=healthId(p);migrateInjury(state,id,day,legacyUntil(g,p,day));const r=state.records[id];if(!r)return;recoverInjury(r,day,medicalCare(g,p));const out=unavailable(r,day),until=out?r.until:0;
 if(SPORT==='football')p.injury=out?Math.max(1,until-day):0;
 else if(SPORT==='esports')p.injuredUntil=until;
 else if(SPORT!=='racing')p.injuryUntil=until?healthDate(until):'';
}
export function healthCandidate(g:any,p:any,event:string,exposure:number,rate:number,kind:'match'|'training'|'collision'='match',date=g.day):Injury|undefined{
 const state=healthState(g),day=absoluteDay(date,g.year),id=healthId(p);migrateInjury(state,id,day,legacyUntil(g,p,day));const old=state.records[id];if(old)recoverInjury(old,day,medicalCare(g,p));
 return sampleInjury(state,{sport:SPORT as Sport,id,event,day,exposure,rate,care:medicalCare(g,p),fitness:p.fitness??100-(p.fatigue||0),position:p.pos,training:kind==='training'});
}
export function commitHealth(g:any,injuries:Injury[]){const state=healthState(g);for(const r of injuries)applyInjury(state,r);for(const p of people(g))if(injuries.some(r=>r.athlete===healthId(p)))mirrorHealth(g,p);}
export function healthExposure(g:any,p:any,event:string,exposure:number,rate:number,kind:'match'|'training'|'collision'='match',date=g.day){
 const state=healthState(g),day=absoluteDay(date,g.year),id=healthId(p),load=state.loads[id];if(load?.lastEvent===event)return;
 const already=SPORT==='baseball'&&load?.matchDay===day;const r=already?undefined:healthCandidate(g,p,event,exposure,rate,kind,date);recordLoad(state,id,day,exposure,event,kind!=='training');if(r){applyInjury(state,r);if(r.restriction==='limited'&&p.fitness!==undefined)p.fitness=Math.max(35,p.fitness-8);}mirrorHealth(g,p,day);return r;
}
export function healthDay(g:any,date=g.day){
 const state=healthState(g),day=absoluteDay(date,g.year),fresh=day>state.lastDay;
 const weekday=new Date(day*86400000).getUTCDay();
 const matchDate=healthDate(day);
 const playedTeams=new Set<string>();
 if(fresh)for(const fixture of g.fixtures??[]){
  if(fixture.done&&fixture.date===matchDate){playedTeams.add(fixture.home);playedTeams.add(fixture.away);}
 }
 for(const p of people(g)){
  mirrorHealth(g,p,day);if(!fresh||!p.team&&!p.teamId||['FREE','INT-POOL','FA'].includes(p.teamId||p.team)||p.retiredYear)continue;
  const id=healthId(p),load=state.loads[id];if(load?.matchDay===day||unavailable(state.records[id],day))continue;
  if(SPORT==='football'&&weekday>0&&weekday<6&&g.training!=='휴식')healthExposure(g,p,'training:'+day,1.5,.0007,'training',date);
  if(SPORT==='gridiron'&&[2,4].includes(weekday)&&p.status==='active'&&p.training?.focus!=='recovery')healthExposure(g,p,'training:'+day,1,.00035,'training',date);
  if(SPORT==='baseball'&&(p.lastAppearance===matchDate||p.level==='active'&&playedTeams.has(p.team))){const pitches=p.lastPitch===matchDate?p.lastPitchCount||0:0;healthExposure(g,p,'daily:'+day,Math.min(1.6,pitches?Math.max(.75,pitches/85):p.lastAppearance===matchDate?1:.6),.0025,'match',date);}
  if(SPORT==='esports'){const rest=p.team===g.club&&g.tactics?.training==='rest',hours=rest?1:p.observedStarter?6:3;healthExposure(g,p,'training:'+day,hours,.0005,'training',date);}
 }
 if(fresh){state.lastDay=day;pruneHealth(state,day);}
 // Monthly evaluations are captured at the time they are issued, including long auto-advance.
 const month=healthDate(day).slice(0,7),mode=g.mode||g.career?.mode||'manager';
 if(date===g.day&&!g.managerFeatures?.media?.articles.some((a:any)=>a.id===g.year+':review:'+mode+':'+month))syncMedia(g);
}
export function healthAvailable(g:any,p:any){return !!p&&injuryFor(g,p)?.restriction!=='out';}
export function healthSummary(g:any){const care=medicalCare(g);
 return {clubGame:()=>g,care,factors:medicalFactors(care),patients:injuredRoster(g).map(p=>{const r=injuryFor(g,p)!;return {name:p.name,id:p.id,...r,date:healthDate(r.until)};})};
}
