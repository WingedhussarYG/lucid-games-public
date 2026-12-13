import {selectionHealthy} from './injury-status';
import {clubUnavailable} from './player-development';
import {nationalRoster,eventPool} from './national-eligibility';
import {advanceDays,beginMatch,tickMatch,nextFixture,roundDate,notify,teamName,type Game} from './game';
import {beginNational,tickNational,finishNational,completeClubRound,changeNational,careerOf,nationName} from './career';
import {autoRegistration,eligibleXI,coverClubAbsences,healthyByMatch} from './registration';
import {autoXI,role} from './game';import {coverToday} from './lineup-plan';
import {tacticRoles} from './formations';
import {settleWorld} from './world';
import {prepareNationalMatchSquad} from './match-squads';

export type MatchScope='club'|'national';
export function nationalDate(g:Game){const f=g.career?.national?.fixtures[g.career.national.index];return f?(f.date||new Date(Date.UTC(f.year,7,8+f.round*4)).toISOString().slice(0,10)):undefined;}
export function upcomingCareer(g:Game){
 const f=nextFixture(g),nd=nationalDate(g);
 return [...(f?[{scope:'club' as const,date:f.date||roundDate(g),label:`${teamName(g.teams.find(t=>t.id===f.h))} · ${teamName(g.teams.find(t=>t.id===f.a))}`}]:[]),...(nd?[{scope:'national' as const,date:nd,label:`${nationName(g.career!.nationalJob!)} 국가대표`}]:[])].sort((a,b)=>a.date.localeCompare(b.date)||Number(b.scope==='national')-Number(a.scope==='national'));
}
function moveDate(g:Game,date:string):Game {
 // Background fixtures are resolved at their own dates before daily recovery.
 g=settleWorld(g,date);
 return advanceDays(g,Math.max(0,Math.round((Date.parse(date)-Date.parse(g.day))/86400000)));
}
/** Last guard before a delegated club match: every starter healthy, registered and free on the match date; else a fresh eleven. */
function fieldableXI(g:Game,target:string):Game{
 const squad=g.players.filter(p=>p.teamId===g.teamId),ok=(id:string)=>squad.some(p=>p.id===id&&selectionHealthy(g,p)&&!clubUnavailable(g,p,target));
 const xi=g.tactics.lineup;if(xi.length===11&&new Set(xi).size===11&&xi.every(ok)&&xi.every((id,i)=>squad.some(p=>p.id===id&&(role(p.pos)==='GK')===(i===0))))return g;
 const fresh=eligibleXI(g);if(fresh.length===11&&fresh.every(ok))return {...g,tactics:{...g.tactics,lineup:fresh}};
 // too few registered players are fit: register the fit ones again and pick from them
 const again={...g,registrations:{...g.registrations,[g.teamId]:autoRegistration({...g,players:g.players.map(p=>p.teamId===g.teamId&&!ok(p.id)?{...p,injury:Math.max(p.injury,1)}:p)})}};
 const last=eligibleXI(again);return last.length===11?{...again,tactics:{...again.tactics,lineup:last}}:g;
}
function coachMatch(g:Game,scope:MatchScope):Game {
 if(scope==='club'){
  const tactics=structuredClone(g.tactics),f=nextFixture(g);if(!f)return g;
  g={...g,registrations:{...g.registrations,[g.teamId]:autoRegistration(g)}};
  {const target=f.date||roundDate(g),cover=coverToday(g,target);g=cover.ok&&cover.game.tactics.lineup.length===11?{...g,tactics:cover.game.tactics}:{...g,tactics:{...g.tactics,lineup:eligibleXI(g)}};}// CM-06: keep the planned eleven, replace only who cannot play
  g=fieldableXI(g,f.date||roundDate(g));
  g=beginMatch(g,false);
  while(!g.match!.finished){if(g.match!.half)g={...g,match:{...g.match!,half:false}};g=tickMatch(g);}
  const m=g.match!;g=completeClubRound(g);
  if(tactics.lineup.length!==11||tactics.lineup.some((id,i)=>!g.players.some(p=>p.id===id&&p.teamId===g.teamId&&(role(p.pos)==='GK')===(i===0))))tactics.lineup=autoXI(g.players.filter(p=>p.teamId===g.teamId),tactics.formation,tacticRoles(tactics),g);
  g={...g,tactics,schedules:Object.fromEntries(Object.entries(g.schedules).map(([key,rows])=>[key,rows.map(row=>row.map(x=>(f.id?x.id===f.id:x.h===f.h&&x.a===f.a&&x.hg===m.hg&&x.ag===m.ag)?{...x,delegated:true}:x))]))};
  return notify(g,'수석코치 대행 · 클럽',`${f.date||g.day} · ${teamName(g.teams.find(t=>t.id===m.home))} ${m.hg} : ${m.ag} ${teamName(g.teams.find(t=>t.id===m.away))}. 수석코치가 체력과 경기 감각을 고려해 선발·지휘했습니다.`);
 }
 g=prepareNationalMatchSquad(g,g.career!.national!.country,g.world?.competitions[g.career!.national!.fixtures[g.career!.national!.index]?.competition||'']);
 const n=g.career!.national!,tactics=structuredClone(n.tactics),f=n.fixtures[n.index];
 const eligible=nationalRoster(g,n.country,f?.competition,n.squad);g=changeNational(g,x=>({...x,squad:eligible}));const pool=g.players.filter(p=>eligible.includes(p.id));
 let lineup=autoXI(pool,n.tactics.formation,tacticRoles(n.tactics),g);
 if(lineup.length<11){const healthy=eventPool(g.players.filter(p=>p.nation===n.country&&selectionHealthy(g,p)&&p.lastAppearance!==g.day),g.world?.competitions[f?.competition||'']);lineup=autoXI(healthy,n.tactics.formation,tacticRoles(n.tactics),g);g=changeNational(g,x=>({...x,squad:[...new Set([...lineup,...x.squad])].slice(0,26)}));}
 g=changeNational(g,x=>({...x,tactics:{...x.tactics,lineup}}));g=beginNational(g,false);
 while(!g.career!.national!.match!.finished){g=changeNational(g,x=>({...x,match:{...x.match!,half:false}}));g=tickNational(g);}
 const m=g.career!.national!.match!;g=finishNational(g);
 g=changeNational(g,x=>({...x,tactics:{...tactics,lineup:tactics.lineup.every(id=>x.squad.includes(id))?tactics.lineup:autoXI(g.players.filter(p=>x.squad.includes(p.id)),tactics.formation,tacticRoles(tactics),g)},fixtures:x.fixtures.map(x=>x.id===f.id?{...x,delegated:true}:x)}));
 return notify(g,'수석코치 대행 · 국가대표',`${f.date||g.day} · ${nationName(f.home)} ${m.hg} : ${m.ag} ${nationName(f.away)}. 수석코치가 국가대표 경기를 지휘했습니다.`);
}
/** Keep healthy manual choices; replace starters who become unavailable during calendar advancement. */
export function replaceUnavailableNationalStarters(g:Game):Game {
 const n=g.career?.national;if(!n||n.tactics.lineup.length!==11)return g;
 const eligible=g.players.filter(p=>n.squad.includes(p.id)&&selectionHealthy(g,p)&&p.lastAppearance!==g.day),ids=new Set(eligible.map(p=>p.id));
 if(n.tactics.lineup.every(id=>ids.has(id)))return g;
 const used=new Set(n.tactics.lineup.filter(id=>ids.has(id))),roles=tacticRoles(n.tactics);
 const lineup=n.tactics.lineup.map((id,index)=>{if(ids.has(id))return id;const replacement=autoXI(eligible.filter(p=>!used.has(p.id)),n.tactics.formation,[roles[index]])[0];if(replacement)used.add(replacement);return replacement||id;});
 return changeNational(g,x=>({...x,tactics:{...x.tactics,lineup}}));
}
function healthyClubStarters(g:Game,scope:MatchScope,matchDate:string){
 const ids=new Set(g.tactics.lineup);
 if(scope!=='club'||g.career?.mode==='owner'||g.career?.clubJob===null||g.tactics.lineup.length!==11||ids.size!==11||ids.has(''))return;
 return new Set(g.players.filter(p=>p.teamId===g.teamId&&ids.has(p.id)&&healthyByMatch(g,p,matchDate)).map(p=>p.id));
}
// One cloud request can advance a few days or coach one match for the other job.
// The requested fixture stays unplayed until kickoff. Each returned state is a normal save.
export function stepTowardMatch(g:Game,scope:MatchScope):Game|undefined {
 if(g.match||g.career?.national?.match)return;
 const target=scope==='national'?nationalDate(g):nextFixture(g)?.date||(!g.world?roundDate(g):undefined);
 if(!target)return;
 const end=new Date(Date.parse(g.day)+4*86400000).toISOString().slice(0,10);
 const other=upcomingCareer(g).find(f=>f.scope!==scope&&f.date<=target&&f.date<=end);
 if(other){
  const healthy=healthyClubStarters(g,scope,target);
  const advanced=coachMatch(moveDate(g,other.date),other.scope);
  return scope==='national'&&advanced.day>=target?replaceUnavailableNationalStarters(advanced):coverClubAbsences(advanced,healthy,target);
 }
 if(target>end){
  const healthy=healthyClubStarters(g,scope,target);
  return coverClubAbsences(moveDate(g,end),healthy,target);
 }
}
export function prepareCareerMatch(g:Game,scope:MatchScope):Game {
 if(g.match||g.career?.national?.match)throw Error('진행 중인 경기의 결과를 먼저 확정하세요.');
 const startingDay=g.day;const target=scope==='club'?(nextFixture(g)?.date||roundDate(g)):nationalDate(g);
 if(!target)return g;
 const healthy=healthyClubStarters(g,scope,target);
 // Choosing a later match delegates the other job's fixtures through that date.
 for(let i=0;i<500;i++){
  const other=upcomingCareer(g).find(f=>f.scope!==scope&&f.date<=target);if(!other)break;
  g=moveDate(g,other.date);g=coachMatch(g,other.scope);
 }
 g=moveDate(g,target);
 if(scope==='national'&&g.day>startingDay)g=replaceUnavailableNationalStarters(g);
 return coverClubAbsences(g,healthy,target);
}
export function advanceCareerDays(g:Game,days=1):Game {
 if(g.match||g.career?.national?.match)throw Error('진행 중인 경기의 결과를 먼저 확정하세요.');
 if(!Number.isInteger(days)||days<1||days>366)throw Error('진행할 날짜를 확인하세요.');
 const target=new Date(Date.parse(g.day)+days*86400000).toISOString().slice(0,10);
 for(let i=0;i<500;i++){
  const next=upcomingCareer(g).find(f=>f.date<=target);
  if(!next)break;
  g=moveDate(g,next.date);g=coachMatch(g,next.scope);
 }
 return moveDate(g,target);
}
