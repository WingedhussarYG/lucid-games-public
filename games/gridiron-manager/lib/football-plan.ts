// AF-01..04: situational game plans, personnel packages with snap rotation, the protection / rush / coverage
// interaction and opponent tendencies. Every rule here is applied the same way to the user's team and to the
// computer teams: a team without a stored plan uses the plan its head coach's style implies.
import type {Game,Match,Player,PlayCall,Position,Team} from './football-types';
import {ADJACENT,available,clamp,rand,readiness} from './football-common';

export const SITUATIONS=['early','short','long','redzone','twoMinute','protect','comeback'] as const;
export type Situation=typeof SITUATIONS[number];
export const SITUATION_NAMES:Record<Situation,string>={early:'1·2번째 다운(일반)',short:'3·4번째 다운 짧은 거리(2야드 이하)',long:'3번째 다운 긴 거리(7야드 이상)',redzone:'레드존(상대 20야드 안)',twoMinute:'전·후반 마지막 2분',protect:'4쿼터 리드 지키기',comeback:'4쿼터 추격'};
export const OFFENSE_PACKAGES=['11','12','21','13','10'] as const;
export type OffensePackage=typeof OFFENSE_PACKAGES[number];
export const DEFENSE_PACKAGES=['base','nickel','dime','goal'] as const;
export type DefensePackage=typeof DEFENSE_PACKAGES[number];
export const PACKAGE_NAMES:Record<OffensePackage|DefensePackage,string>={'11':'11 (RB1·TE1·WR3)','12':'12 (RB1·TE2·WR2)','21':'21 (RB2·TE1·WR2)','13':'13 (RB1·TE3·WR1)','10':'10 (RB1·WR4)',base:'기본(LB 3)',nickel:'니켈(CB 3)',dime:'다임(CB 4)',goal:'골라인(DL 5)'};
export type PlanCall='auto'|'inside'|'outside'|'short'|'deep'|'screen';
export type PlanCoverage='auto'|'zone'|'man'|'blitz';
export type SituationPlan={call:PlanCall;offense:'auto'|OffensePackage;coverage:PlanCoverage;defense:'auto'|DefensePackage};
export type GamePlan={version:1;situations:Partial<Record<Situation,SituationPlan>>};
/** Per side and match: plays by situation and kind, packages used and substitutions, for reports and rotation. */
export type SideTally={snaps:number;dsnaps:number;subs:number;off:number[];def:number[];pkg:number[]};
export type Tendency={games:number;off:number[];def:number[];pkg:number[]};
export type Tendencies={version:1;year:number;league:string;teams:Record<string,Tendency>};
const KINDS=4,COVERS=3;
export const CALL_KIND:Record<string,number>={inside:0,outside:0,short:1,deep:2,screen:3};
const COVER_KIND:Record<string,number>={zone:0,man:1,blitz:2};
export const blankTally=():SideTally=>({snaps:0,dsnaps:0,subs:0,off:Array(SITUATIONS.length*KINDS).fill(0),def:Array(SITUATIONS.length*COVERS).fill(0),pkg:Array(OFFENSE_PACKAGES.length).fill(0)});
export function tallyOf(m:Match):[SideTally,SideTally]{return m.tally??=[blankTally(),blankTally()];}

/** Situation of the side with the ball, from down, distance, field position, clock and score. */
export function situationOf(m:Match,offense:0|1):Situation{
 const diff=m.score[offense]-m.score[1-offense],late=m.quarter>=4;
 if((m.quarter===2||m.quarter===4)&&m.seconds<=120&&(m.quarter===2||diff<=0))return 'twoMinute';
 if(late&&m.seconds<=300&&diff>0&&diff<=16)return 'protect';
 if(late&&m.seconds<=480&&diff<=-4)return 'comeback';
 if(m.yard>=80)return 'redzone';
 if(m.down>=3&&m.toGo<=2)return 'short';
 if(m.down>=3&&m.toGo>=7)return 'long';
 return 'early';
}
const DEFAULTS:Record<string,Partial<Record<Situation,Partial<SituationPlan>>>>={
 air:{long:{call:'deep',offense:'10'},twoMinute:{call:'short',offense:'10'},comeback:{call:'deep',offense:'10'},redzone:{call:'inside',offense:'12'},protect:{call:'inside',offense:'12'},short:{call:'inside',offense:'12'}},
 ground:{early:{call:'inside',offense:'21'},short:{call:'inside',offense:'13'},redzone:{call:'inside',offense:'12'},protect:{call:'inside',offense:'21'},twoMinute:{call:'short',offense:'11'},comeback:{call:'short',offense:'11'},long:{call:'screen'}},
 balanced:{short:{call:'inside',offense:'12'},long:{call:'short',offense:'11'},redzone:{call:'auto',offense:'12'},protect:{call:'inside',offense:'12'},twoMinute:{call:'short',offense:'10'},comeback:{call:'short',offense:'11'}},
};
const DEF_DEFAULTS:Record<string,Partial<Record<Situation,Partial<SituationPlan>>>>={
 zone:{long:{coverage:'zone'},twoMinute:{coverage:'zone'},protect:{coverage:'zone'},short:{coverage:'man'}},
 man:{short:{coverage:'man'},redzone:{coverage:'man'},long:{coverage:'zone'}},
 blitz:{long:{coverage:'blitz'},short:{coverage:'man'},twoMinute:{coverage:'zone'},protect:{coverage:'zone'}},
};
/** The plan a coach of this team would use: the stored plan first, then the head coach's style (computer teams have no stored plan). */
export function planFor(t:Team,s:Situation):SituationPlan{
 const own=t.tactics.plan?.situations?.[s],base={...DEFAULTS[t.tactics.style]?.[s],...DEF_DEFAULTS[t.tactics.coverage]?.[s]};
 return {call:own&&own.call!=='auto'?own.call:base.call??'auto',offense:own&&own.offense!=='auto'?own.offense:base.offense??'auto',coverage:own&&own.coverage!=='auto'?own.coverage:base.coverage??'auto',defense:own&&own.defense!=='auto'?own.defense:base.defense??'auto'};
}
const FORMATION_PACKAGE:Record<string,OffensePackage>={Shotgun:'11','I-Form':'21',Pistol:'11',Singleback:'12',Empty:'10'};
/** A stated plan call is followed most of the time; the rest keeps the offense from being fully predictable. */
export function planCall(t:Team,m:Match,s:Situation,fallback:()=>PlayCall):PlayCall{const p=planFor(t,s);return p.call!=='auto'&&rand(m)<.68?p.call:fallback();}
export function offensePackage(t:Team,s:Situation,call:PlayCall):OffensePackage{
 const p=planFor(t,s);if(p.offense!=='auto')return p.offense;const base=FORMATION_PACKAGE[t.tactics.offense]??'11';
 if((call==='inside'||call==='outside')&&(s==='short'||s==='redzone'||s==='protect'))return base==='21'?'21':'12';
 if((call==='deep'||call==='short')&&(s==='long'||s==='twoMinute'||s==='comeback'))return base==='12'||base==='21'?'11':base;
 return base;
}
/** Defences answer the personnel they see unless the plan fixes a package. */
export function defensePackage(t:Team,s:Situation,offense:OffensePackage):DefensePackage{
 const p=planFor(t,s);if(p.defense!=='auto')return p.defense;
 if(offense==='13'||(s==='short'&&offense!=='10'&&offense!=='11'))return 'goal';
 if(offense==='10')return 'dime';if(offense==='11')return t.tactics.defense==='Dime'?'dime':t.tactics.defense==='4-3'||t.tactics.defense==='3-4'?(s==='long'?'nickel':'base'):'nickel';
 return 'base';
}
export function offenseRoles(pkg:OffensePackage,formation:string):Position[]{
 const r:Position[]=['C','OG','OG','OT','OT','QB','RB'];
 const tail:Record<OffensePackage,Position[]>={'11':['TE','WR','WR','WR'],'12':['TE','WR','WR','TE'],'21':['TE','WR','WR','RB'],'13':['TE','WR','TE','TE'],'10':['WR','WR','WR','WR']};
 // slots 8 and 9 are the outside receivers in the field drawing, so wide receivers go there first
 const t=[...tail[pkg]];if(formation==='Empty'&&pkg==='10')r[6]='RB';return [...r,...t];
}
export function defenseRoles(pkg:DefensePackage,front:string):Position[]{
 if(pkg==='goal')return ['DL','DL','DL','DL','LB','LB','LB','CB','CB','S','DL'];
 if(pkg==='dime')return ['DL','DL','DL','DL','LB','CB','CB','CB','CB','S','S'];
 if(pkg==='nickel')return ['DL','DL','DL','DL','LB','LB','CB','CB','CB','S','S'];
 return front==='3-4'?['DL','DL','DL','LB','LB','LB','LB','CB','CB','S','S']:['DL','DL','DL','DL','LB','LB','LB','CB','CB','S','S'];
}
// Share of a position group's snaps a player of each depth rank is meant to take (fitness lowers it).
const SHARES:Partial<Record<Position,number[]>>={RB:[.66,.34,.12],WR:[.95,.92,.7,.34,.14],TE:[.88,.5,.25],DL:[.76,.74,.7,.68,.34,.3,.22,.18],LB:[.96,.92,.72,.3,.2],CB:[.97,.95,.72,.42,.2],S:[.97,.95,.32,.12]};
type Depth={lists:Record<string,Player[]>;team:Team};
const depthCache=new WeakMap<Match,Depth[]>();
function depthOf(g:Game,m:Match,side:0|1):Depth{
 let cached=depthCache.get(m);if(!cached){cached=[];depthCache.set(m,cached);}
 if(cached[side])return cached[side];
 const team=g.teams.find(t=>t.id===(side===0?m.home:m.away))!;const pool=g.players.filter(p=>p.team===team.id&&available(p,g.day,g));
 const lists:Record<string,Player[]>={};
 for(const pos of ['QB','RB','WR','TE','OT','OG','C','DL','LB','CB','S'] as Position[]){const depth=team.tactics.depth[pos]??[];lists[pos]=pool.filter(p=>p.pos===pos).sort((a,b)=>{const ia=depth.indexOf(a.id),ib=depth.indexOf(b.id);return (ia<0?999:ia)-(ib<0?999:ib)||readiness(b)-readiness(a);});}
 return cached[side]={lists,team};
}
/** Pick the eleven for one play: the package's roles filled from the depth chart, rotating by snap share and fitness. */
export function fillUnit(g:Game,m:Match,side:0|1,roles:Position[],offenseUnit:boolean):string[]{
 const d=depthOf(g,m,side),box=m.box,t=tallyOf(m)[side],n=(offenseUnit?t.snaps:t.dsnaps)+1,used=new Set<string>(),out:string[]=Array(roles.length).fill('');
 const need=new Map<Position,number[]>();roles.forEach((pos,i)=>need.set(pos,[...(need.get(pos)??[]),i]));
 const ok=(p:Player)=>!m.injuries.includes(p.id)&&!used.has(p.id);
 for(const [pos,slots] of need){
  const list=d.lists[pos]?.filter(ok)??[],shares=SHARES[pos];let chosen:Player[];
  if(!shares)chosen=list.slice(0,slots.length);
  else{const pool=list.slice(0,Math.min(list.length,slots.length+3));chosen=pool.map((p,rank)=>({p,rank,due:(shares[rank]??.1)*clamp((p.fitness-35)/55,.55,1.05)*n-(box[p.id]?.snaps??0)})).sort((a,b)=>b.due-a.due||a.rank-b.rank).slice(0,slots.length).sort((a,b)=>a.rank-b.rank).map(x=>x.p);}
  chosen.forEach((p,i)=>{used.add(p.id);out[slots[i]]=p.id;});
 }
 // a short position group borrows from the neighbouring positions, then from anyone left
 roles.forEach((pos,i)=>{if(out[i])return;const alt=[...ADJACENT[pos].flatMap(a=>d.lists[a]??[]),...Object.values(d.lists).flat()].find(ok);if(alt){used.add(alt.id);out[i]=alt.id;}});
 return out.map((id,i)=>id||(offenseUnit?m.lineups[side][i]:m.defenses[side][i]));
}
export function setUnits(g:Game,m:Match,offense:0|1,opk:OffensePackage,dpk:DefensePackage){
 const defense=(1-offense) as 0|1,oTeam=depthOf(g,m,offense).team,dTeam=depthOf(g,m,defense).team,t=tallyOf(m);
 const o=fillUnit(g,m,offense,offenseRoles(opk,oTeam.tactics.offense),true),dd=fillUnit(g,m,defense,defenseRoles(dpk,dTeam.tactics.defense),false);
 t[offense].subs+=o.filter(id=>!m.lineups[offense].includes(id)).length;t[defense].subs+=dd.filter(id=>!m.defenses[defense].includes(id)).length;
 m.lineups[offense]=o;m.defenses[defense]=dd;t[offense].snaps++;t[defense].dsnaps++;t[offense].pkg[OFFENSE_PACKAGES.indexOf(opk)]++;
}
/** Coverage for this snap: the user's live order, else the plan, else a counter to what the offense has shown. */
export function coverageFor(g:Game,m:Match,defTeam:Team,offTeam:Team,s:Situation,live:'auto'|'zone'|'man'|'blitz'):'zone'|'man'|'blitz'{
 if(live!=='auto')return live;const p=planFor(defTeam,s);
 const base=p.coverage!=='auto'?p.coverage:defTeam.tactics.coverage;
 // the same scouting report the user reads lets a coach answer a strong tendency now and then
 const counter=counterCoverage(tendencyOf(g,offTeam.id),s);
 const mixed=rand(m);if(counter&&mixed<.3)return counter;if(mixed>.86){const others=(['zone','man','blitz'] as const).filter(c=>c!==base);return others[rand(m)<(s==='long'||s==='twoMinute'?.5:.75)?0:1];}return base;
}
export type Units={prot:number;rush:number;cover:number;recv:number;runBlock:number;runDef:number;speedGap:number;dbs:number;box:number;heavy:number};
const avg=(xs:number[])=>xs.length?xs.reduce((a,b)=>a+b,0)/xs.length:60;
/** Unit strengths for one snap. Fitness and game readiness discount each player the same way for every team. */
export function unitStrength(at:(id:string)=>Player|undefined,o:string[],d:string[]):Units{
 const P=(ids:string[],f:(p:Player)=>number)=>avg(ids.map(at).filter(Boolean).map(p=>f(p!)*(.72+p!.fitness/360)));
 const op=o.map(at),dp=d.map(at),pos=(list:(Player|undefined)[],ids:string[],set:Position[])=>ids.filter((_,i)=>list[i]&&set.includes(list[i]!.pos));
 const line=o.slice(0,5),skill=o.slice(7),heavy=skill.filter((id,i)=>['TE','RB','OT','OG'].includes(op[i+7]?.pos||'')).length;
 const front=pos(dp,d,['DL','LB']),dl=pos(dp,d,['DL']),dbs=pos(dp,d,['CB','S']),wr=skill.filter((_,i)=>['WR','TE','RB'].includes(op[i+7]?.pos||''));
 // League-average gaps (measured over simulated AGL snaps) are removed so the match-ups shift outcomes around the
 // engine's calibrated averages instead of moving every game's scoring.
 return {prot:P(line,p=>p.rating*.6+p.power*.4)+heavy*1.6-6.6,rush:P(dl.length?dl:front,p=>p.rating*.5+p.power*.3+p.speed*.2),cover:P(dbs.length?dbs:d,p=>p.rating*.5+p.speed*.3+p.skill*.2)+(dbs.length-4)*1.4,recv:P(wr.length?wr:skill,p=>p.rating*.5+p.speed*.3+p.skill*.2)-heavy*1.2+3.4,runBlock:P(line,p=>p.rating*.5+p.power*.5)+heavy*2.2-7.9,runDef:P(front,p=>p.rating*.5+p.power*.5)+(front.length-7)*2.4,speedGap:P(wr.length?wr:skill,p=>p.speed)-P(dbs.length?dbs:d,p=>p.speed)+3.4,dbs:dbs.length,box:front.length,heavy};
}
/** How each coverage meets each kind of pass: completion, yards after the catch and sack chance. Zone gives up the
 * short throw and the run but takes the deep ball away; man smothers short routes unless the receivers are faster;
 * the blitz brings sacks and stops runs, but a screen or a quick throw beats it. No coverage is best against all. */
export function coverageEffect(cover:string,call:string,u:Units):{cmp:number;gain:number;sack:number}{
 if(cover==='zone')return call==='short'?{cmp:.04,gain:0,sack:0}:call==='deep'?{cmp:-.18,gain:-4,sack:0}:call==='screen'?{cmp:0,gain:-1.5,sack:0}:{cmp:0,gain:0,sack:0};
 if(cover==='man')return call==='short'?{cmp:-.07,gain:-1,sack:0}:call==='deep'?{cmp:.02+u.speedGap*.006,gain:2,sack:0}:call==='screen'?{cmp:.02,gain:1,sack:0}:{cmp:0,gain:0,sack:0};
 return call==='short'?{cmp:.02,gain:1,sack:.02}:call==='deep'?{cmp:.02,gain:1,sack:.13}:call==='screen'?{cmp:.1,gain:6,sack:-.03}:{cmp:0,gain:0,sack:.04};
}
/** Within a match, a side that keeps repeating one kind of play (or one coverage) is read by the other side. */
export function predictability(t:SideTally,offense:boolean):number{
 const rows=offense?t.off:t.def,width=offense?KINDS:COVERS,sums=Array(width).fill(0);for(let i=0;i<rows.length;i++)sums[i%width]+=rows[i];const total=sums.reduce((a,b)=>a+b,0);
 if(total<12)return 0;const top=Math.max(...sums)/total,limit=offense?.62:.58;return Math.max(0,top-limit);
}
export function recordSnap(m:Match,offense:0|1,s:Situation,call:PlayCall,cover:'zone'|'man'|'blitz'){
 const t=tallyOf(m),si=SITUATIONS.indexOf(s),k=CALL_KIND[call];if(k!==undefined)t[offense].off[si*KINDS+k]++;t[1-offense].def[si*COVERS+COVER_KIND[cover]]++;
}
export function tendencyOf(g:Game,team:string):Tendency|undefined{return g.tendencies?.teams[team];}
/** Fold a finished match into both teams' tendencies. Only the user's league is kept; a new season keeps a third of the old weight. */
export function recordTendencies(g:Game,m:Match){
 const league=g.teams.find(t=>t.id===g.teamId)?.league;if(!league||!m.tally||m.league!==league)return;
 let book=g.tendencies;if(!book||book.league!==league){book=g.tendencies={version:1,year:g.year,league,teams:{}};}
 if(book.year!==g.year){for(const row of Object.values(book.teams)){row.games=Math.round(row.games/3);row.off=row.off.map(v=>Math.round(v/3));row.def=row.def.map(v=>Math.round(v/3));row.pkg=row.pkg.map(v=>Math.round(v/3));}book.year=g.year;}
 [m.home,m.away].forEach((team,side)=>{const t=m.tally![side],row=book!.teams[team]??={games:0,off:Array(SITUATIONS.length*KINDS).fill(0),def:Array(SITUATIONS.length*COVERS).fill(0),pkg:Array(OFFENSE_PACKAGES.length).fill(0)};row.games++;t.off.forEach((v,i)=>row.off[i]+=v);t.def.forEach((v,i)=>row.def[i]+=v);t.pkg.forEach((v,i)=>row.pkg[i]+=v);});
}
export type ReportLine={situation:Situation;plays:number;run:number;short:number;deep:number;screen:number;covers:number;zone:number;man:number;blitz:number;counter:PlanCoverage;advice:string};
/** AF-04 scouting report built only from recorded plays: shares by situation and a suggested answer. */
export function scoutingReport(t:Tendency|undefined):{games:number;lines:ReportLine[];packages:{pkg:OffensePackage;share:number}[]}|null{
 if(!t||!t.games)return null;const pk=t.pkg.reduce((a,b)=>a+b,0)||1;
 const lines=SITUATIONS.map((s,si)=>{const o=t.off.slice(si*KINDS,si*KINDS+KINDS),d=t.def.slice(si*COVERS,si*COVERS+COVERS),plays=o.reduce((a,b)=>a+b,0),covers=d.reduce((a,b)=>a+b,0),r=(v:number,n:number)=>n?Math.round(v/n*100):0;const counter:PlanCoverage=counterCoverage(t,s)??'auto';
  const advice=plays<6?'표본이 적어 판단을 보류합니다.':counter==='man'?'러시 비중이 높습니다. 맨투맨과 기본 패키지로 박스 인원을 늘리세요.':counter==='zone'?'패스 비중이 높습니다. 존 커버리지로 깊은 지역을 막으세요.':counter==='blitz'?'짧은 패스 위주입니다. 블리츠로 시간을 줄이되 스크린에 주의하세요.':'뚜렷한 성향이 없습니다. 기본 계획을 유지하세요.';
  return {situation:s,plays,run:r(o[0],plays),short:r(o[1],plays),deep:r(o[2],plays),screen:r(o[3],plays),covers,zone:r(d[0],covers),man:r(d[1],covers),blitz:r(d[2],covers),counter,advice};});
 return {games:t.games,lines,packages:OFFENSE_PACKAGES.map((pkg,i)=>({pkg,share:Math.round(t.pkg[i]/pk*100)}))};
}
export function counterCoverage(t:Tendency|undefined,s:Situation):'zone'|'man'|'blitz'|undefined{
 if(!t)return;const si=SITUATIONS.indexOf(s),o=t.off.slice(si*KINDS,si*KINDS+KINDS),n=o.reduce((a,b)=>a+b,0);if(n<6)return;
 const run=o[0]/n,deep=o[2]/n,short=(o[1]+o[3])/n;
 if(run>=.58)return 'man';if(deep>=.3)return 'zone';if(short>=.55&&o[3]/n<.15)return 'blitz';return;
}
/** Apply the report's suggested coverages to the stored plan (only where the report has a clear answer). */
export function applyCounterPlan(t:Team,report:NonNullable<ReturnType<typeof scoutingReport>>){
 const plan:GamePlan=t.tactics.plan??{version:1,situations:{}};let changed=0;
 for(const line of report.lines){if(line.counter==='auto')continue;const old=plan.situations[line.situation]??{call:'auto',offense:'auto',coverage:'auto',defense:'auto'};plan.situations[line.situation]={...old,coverage:line.counter,defense:line.counter==='man'&&line.run>=58?'base':old.defense};changed++;}
 t.tactics.plan=plan;return changed;
}
export const emptyPlan=():SituationPlan=>({call:'auto',offense:'auto',coverage:'auto',defense:'auto'});
export type LineupException={pos:Position;planned:string;today:string;reason:'injury'|'unavailable'|'fitness'};
/** CM-06: today's departures from the depth chart. The chart itself is never rewritten, so a recovered player
 *  returns to his planned place on his own; each change carries its reason. */
export function lineupExceptions(g:Game,teamId=g.teamId):LineupException[]{
 const t=g.teams.find(t=>t.id===teamId);if(!t)return [];const base=FORMATION_PACKAGE[t.tactics.offense]??'11';
 const need=new Map<Position,number>();for(const pos of [...offenseRoles(base,t.tactics.offense),...defenseRoles('base',t.tactics.defense)])need.set(pos,(need.get(pos)??0)+1);
 const byId=new Map(g.players.filter(p=>p.team===teamId).map(p=>[p.id,p])),out:LineupException[]=[];
 for(const [pos,k] of need){const depth=(t.tactics.depth[pos]??[]).filter(id=>byId.get(id)?.pos===pos);if(!depth.length)continue;
  const usable=depth.filter(id=>available(byId.get(id)!,g.day,g));const fresh=usable.filter(id=>byId.get(id)!.fitness>=55);const today=[...fresh,...usable.filter(id=>!fresh.includes(id))].slice(0,k);
  depth.slice(0,k).forEach((id,i)=>{if(today.includes(id))return;const p=byId.get(id)!,sub=today.find(x=>!depth.slice(0,k).includes(x)&&!out.some(o=>o.today===x))??'';
   out.push({pos,planned:id,today:sub,reason:p.injuryUntil>g.day||p.status==='IR'?'injury':!available(p,g.day,g)?'unavailable':'fitness'});void i;});}
 return out;
}
