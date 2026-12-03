import {normalizeGenerated} from './people-policy';
import {type Game,type Fixture,hash,teamName} from './game';
import {DOMESTIC_RULES,domesticRule,type DomesticRule} from './domestic-rules';
import {seasonData,previousSeason} from './season-history';
import {competitionTable} from './world';
import type {Competition} from './world-types';
import {trophy} from './records';
import {youthPlayer} from './player-lifecycle';
import {afdConference} from './afd';
const add=(d:string,n:number)=>new Date(Date.parse(d)+n*86400000).toISOString().slice(0,10);
const unique=(ids:string[])=>[...new Set(ids)];
const country=(g:Game,id:string)=>{const t=g.teams.find(t=>t.id===id);return t?.association||t?.league.split('.')[0];};
const ranked=(g:Game,id:string)=>[...g.world!.archive].reverse().find(a=>a.competition===id)?.ranking||previousSeason(id)?.rows.map(r=>r.id)||g.world!.competitions[id]?.teams||[];
function champion(g:Game,id:string,year:number){return g.world!.competitions[id]?.season===year-1&&g.world!.competitions[id].champion||[...g.world!.archive].reverse().find(a=>a.competition===id&&a.year<year)?.champion||(year===2026?previousSeason(id)?.champion:undefined);}
const isCanadian=(g:Game,id:string)=>/Toronto|Montréal|Montreal|Vancouver/.test(g.teams.find(t=>t.id===id)?.name||'');
function entries(g:Game,r:DomesticRule,year:number){
 const actual=year===2026?seasonData.current[r.id]?.teams:undefined;
 const active=g.teams.filter(t=>!t.inactive&&t.league!=='external'&&country(g,t.id)===r.country&&!(r.id==='aus.cup'&&/Auckland|Wellington/.test(t.name))).map(t=>t.id);
 const order=ranked(g,r.country+'.1').filter(id=>active.includes(id));
 if(r.mode==='intercontinental')return actual?.length?actual:['asfc.masters_elite','ocfc.pro','affc.masters','nafc.masters','eufc.masters'].map(id=>['ocfc.pro','nafc.masters'].includes(id)?(g.world!.competitions[id]?.season===year?g.world!.competitions[id].champion:[...g.world!.archive].reverse().find(a=>a.competition===id&&a.year===year)?.champion):champion(g,id,year)).filter(Boolean) as string[];
 if(r.mode==='leagues'){
  const afd=actual?.filter(id=>g.teams.find(t=>t.id===id)?.league==='usa.1');
  const us=afd?.length===18?afd:['east','west'].flatMap(c=>ranked(g,'usa.1').filter(id=>{const t=g.teams.find(t=>t.id===id);return t&&afdConference(t)===c;}).slice(0,9));
  return unique([...us,...g.teams.filter(t=>t.league==='mex.1'&&!t.inactive).map(t=>t.id)]);
 }
 if(r.mode==='canadian')return unique([...active.filter(id=>isCanadian(g,id)),...(actual||[])]);
 if(r.mode==='open')return actual?.length?actual:order.filter(id=>!isCanadian(g,id)&&!g.world!.competitions['nafc.masters']?.teams.includes(id)).slice(0,year>2026?27:16);
 if(r.mode==='campeones')return actual?.length?actual:unique([champion(g,'usa.1',year),champion(g,'mex.1',year)].filter(Boolean) as string[]);
 if(r.mode==='eight')return actual?.length===8?actual:order.slice(0,8);
 if(r.mode==='four'||r.mode==='super'){
  const size=r.mode==='four'?4:2;if(actual?.length===size)return actual;
  if(r.country==='eufc')return unique([champion(g,'eufc.masters',year),champion(g,'eufc.continental',year)].filter(Boolean) as string[]);
  if(r.country==='caf')return unique([champion(g,'affc.masters',year),champion(g,'affc.continental',year)].filter(Boolean) as string[]);
  if(r.country==='safc')return unique([champion(g,'safc.sun',year),champion(g,'safc.sea',year)].filter(Boolean) as string[]);
  const champs=[champion(g,r.country+'.1',year),r.cup?champion(g,r.cup,year):undefined,...(r.country==='egy'?[champion(g,'egy.league_cup',year)]:[])].filter(Boolean) as string[];
  // Unknown first-season cup winners must not be fabricated from club reputation.
  if(year===2026&&(r.cup&&champs.length<2||r.mode==='super'&&!r.cup&&champs.length<1))return [];
  const runner=r.mode==='four'&&r.cup&&year===2026?previousSeason(r.cup)?.rows.find(x=>x.result==='준우승')?.id:undefined;
  return unique([...champs,...(runner?[runner]:[]),...order]).slice(0,size);
 }
 const pool=unique([...active,...(actual||[]),...(!actual?.length?g.teams.filter(t=>t.inactive&&country(g,t.id)===r.country).map(t=>t.id):[])]);
 if(r.id==='eng.cup')for(const row of previousSeason(r.id)?.rows||[])if(pool.length<64&&!pool.includes(row.id))pool.push(row.id);
 return pool.slice(0,r.id==='eng.league_cup'?92:Math.max(active.length,64));
}
export function ensureSeasonTeams(g:Game,ids:string[]){
 for(const id of ids){if(g.teams.some(t=>t.id===id))continue;const t=seasonData.teams[id];if(!t)continue;
  g.teams.push({...t,color:'#758892',logo:'',league:'external',association:t.country,inactive:true});
  for(let i=0;i<22;i++){const p=youthPlayer({...g,players:[]},id,2026,i);g.players.push(normalizeGenerated({...p,id:`cupp:${id}:${i}`,age:18+i%13,dob:`${2026-18-i%13}-03-12`},'football',g.year));}
 }
 return ids.filter(id=>g.teams.some(t=>t.id===id));
}
function clashDate(g:Game,h:string,a:string,wanted:string,own:string){
 let date=wanted;
 for(let i=0;i<28;i++){
  const clashes=Object.entries(g.schedules).filter(([id])=>id!==own).flatMap(([,rs])=>rs.flat()).filter(f=>f.hg===null&&f.date===date&&(f.h===h||f.a===h||f.h===a||f.a===a));
  if(!clashes.length)break;
  const cups=clashes.filter(f=>g.world!.competitions[f.competition!]?.category);
  if(cups.length){date=add(date,1);continue;}
  for(const f of clashes){const rounds=g.schedules[f.competition!];for(const row of rounds){const ix=row.indexOf(f);if(ix>=0)row[ix]={...f,date:clashDate(g,f.h,f.a,add(date,2),f.competition!)};}}break;
 }
 return date;
}
function stageDate(c:Competition,r:DomesticRule,index:number,total:number){
 if(r.dates){const md=r.dates[Math.min(index,r.dates.length-1)];return `${c.season+(md<r.start||r.start<'07-01'&&!r.calendar?1:0)}-${md}`;}
 return add(c.start,Math.round((Date.parse(c.end)-Date.parse(c.start))/86400000*index/Math.max(1,total-1)));
}
function placeRound(g:Game,c:Competition,pool:string[],index:number){
 const r=domesticRule(c.id)!,late=c.entrants||{},future=Object.keys(late).map(Number).filter(i=>i>index),remaining=pool.length+future.reduce((n,i)=>n+late[i].length,0);
 if(pool.length===1&&!future.length){c.champion=pool[0];c.complete=true;return;}
 const total=c.roundCount||Math.ceil(Math.log2(Math.max(2,remaining)));
 const desired=Math.max(1,2**(total-index-1)-future.reduce((n,i)=>n+late[String(i)].length*2**(i-index-1),0));
 const games=Math.max(0,Math.min(Math.floor(pool.length/2),pool.length-desired));
 const shuffled=[...pool].sort((a,b)=>(g.teams.find(t=>t.id===a)?.inactive?1:0)-(g.teams.find(t=>t.id===b)?.inactive?1:0)||hash(c.id+c.season+index+a)-hash(c.id+c.season+index+b));
 const pairs:string[][]=[],used=new Set<string>();
 const actual=c.season===2026&&!seasonData.current[c.id]?.provisional?seasonData.current[c.id]?.fixtures||[]:[];
 const date=stageDate(c,r,index,total);
 for(const f of actual){if(pairs.length>=games)break;if(Math.abs(Date.parse(f.date)-Date.parse(date))>10*86400000||!pool.includes(f.h)||!pool.includes(f.a)||used.has(f.h)||used.has(f.a))continue;pairs.push([f.h,f.a]);used.add(f.h);used.add(f.a);}
 const left=shuffled.filter(id=>!used.has(id));while(pairs.length<games){const h=left.shift()!,a=left.shift()!;pairs.push([h,a]);used.add(h);used.add(a);}
 c.seeds=pool.filter(id=>!used.has(id));c.roundIndex=index;
 const phase=remaining<=2&&!future.length?'final':remaining<=4&&!future.length?'semi':remaining<=8&&!future.length?'quarter':`round${2**(total-index)}`;c.phase=phase;
 const legs=phase==='semi'?r.semiLegs||r.legs||1:phase==='final'?r.finalLegs||1:r.legs||1;
 const prev=(g.schedules[c.id]||[]).flat().reduce((d,f)=>f.date!>d?f.date!:d,add(c.start,-1));
 for(let leg=0;leg<legs;leg++){
  const row:Fixture[]=pairs.map(([h,a],i)=>{
   const source=actual.find(f=>f.h===h&&f.a===a&&Math.abs(Date.parse(f.date)-Date.parse(date))<=10*86400000);
   const wanted=source?.date||date;const day=add(wanted,(legs===2?leg*7:0));
   return {id:`${c.id}:${c.season}:${phase}:${leg}:${i}`,competition:c.id,phase,date:clashDate(g,h,a,day<=prev?add(prev,3+leg*7):day,c.id),h:leg===1?a:h,a:leg===1?h:a,hg:null,ag:null,counts:false,tie:`${c.id}:${c.season}:${index}:${i}`,leg:leg+1,...(leg===legs-1?{decider:(r.penalties&&!(c.id==='eng.league_cup'&&phase==='final')?'penalties':'extra') as 'penalties'|'extra'}:{}),neutral:phase==='final'&&legs===1&&c.id!=='kor.super_cup',scheduleSource:source?'real':'game'};
  });
  if(row.length)(g.schedules[c.id]||=[]).push(row);
 }
 if(!games&&future.length){const next=Math.min(...future);const more=late[String(next)]||[];delete late[String(next)];placeRound(g,c,[...pool,...more],next);}
}
function initialize(g:Game,r:DomesticRule,year:number){
 if(r.id==='tur.super_cup'&&year>2026)r={...r,mode:'super'};
 let ids=ensureSeasonTeams(g,entries(g,r,year));if(ids.length<2)return;
 if(r.mode==='intercontinental'&&ids.length!==5)return;
 const startYear=year+(!r.calendar&&r.start<'07-01'?1:0),endYear=startYear+(r.finish<r.start?1:0);
 const c:Competition={category:'club',id:r.id,league:r.id,name:r.name,season:year,start:`${startYear}-${r.start}`,end:`${endYear}-${r.finish}`,renewal:`${year+1}-${r.calendar?'01-01':'07-01'}`,format:r.mode==='leagues'?'leagues-cup':'domestic-cup',phase:'round1',teams:ids,groups:[],seeds:[],regularRounds:0,tableFrom:0,complete:false,champion:null,promoted:[],relegated:[],promotionDone:true,entrants:{}};
 if(year===2026&&seasonData.current[c.id]?.provisional)c.drawNote='참가 자격·일정 일부는 잠정 게임 설정입니다.';
 g.world!.competitions[c.id]=c;g.schedules[c.id]=[];
 if(r.mode==='intercontinental'){c.challengers=ids;c.roundCount=5;c.entrants={'1':[ids[2]],'2':[ids[3]],'4':[ids[4]]};intercontinentalMatch(g,c,ids[0],ids[1],0,'africa-pacific');return;}
 if(r.mode==='leagues'){
  c.phase='league';c.groups=[ids.filter(id=>country(g,id)==='usa'),ids.filter(id=>country(g,id)==='mex')];
  const [us,mx]=c.groups;if(us.length!==18||mx.length!==18){delete g.world!.competitions[c.id];delete g.schedules[c.id];return;}
  g.schedules[c.id]=[0,1,2].map((n)=>us.map((h,i)=>({id:`${c.id}:${year}:league:${n}:${i}`,competition:c.id,phase:'league',date:clashDate(g,h,mx[(i+n)%18],add(c.start,n*4),c.id),h,a:mx[(i+n)%18],hg:null,ag:null,counts:true,decider:'penalties',scheduleSource:'game'})));
  c.regularRounds=3;return;
 }
 if(c.id==='eng.league_cup'){
  const european=new Set(Object.values(g.world!.competitions).filter(x=>x.id.startsWith('eufc.')&&x.id!=='eufc.super_cup').flatMap(x=>x.teams));
  c.entrants={'1':ids.filter(id=>g.teams.find(t=>t.id===id)?.league==='eng.1'&&!european.has(id)),'2':ids.filter(id=>g.teams.find(t=>t.id===id)?.league==='eng.1'&&european.has(id))};
  ids=ids.filter(id=>!Object.values(c.entrants!).flat().includes(id));
  const firstRound=year===2026?new Set((seasonData.current[c.id]?.fixtures||[]).filter(f=>f.round==='first-round').flatMap(f=>[f.h,f.a])):undefined;
  if(firstRound?.size)ids=ids.filter(id=>firstRound.has(id));else ids=ids.slice(0,70);
  c.roundCount=7;
 }else c.roundCount=Math.ceil(Math.log2(ids.length));
 placeRound(g,c,ids,0);
}
export function ensureDomesticCups(g:Game,target=g.day){
 if(!g.world)return g;
 g={...g,teams:[...g.teams],players:[...g.players]};
 for(const r of DOMESTIC_RULES){
  let c=g.world!.competitions[r.id];let year=Number(target.slice(0,4));if(!r.calendar&&target.slice(5)<'07-01')year--;year=Math.max(2026,year);
  if(c?.complete&&c.renewal<=target){g.world!.archive.push({competition:c.id,name:c.name,year:c.season,champion:c.champion,ranking:c.champion?[c.champion,...c.teams.filter(id=>id!==c.champion)]:c.teams,promoted:[],relegated:[]});delete g.world!.competitions[r.id];c=undefined as unknown as Competition;}
  if(!c&&!g.world!.archive.some(x=>x.competition===r.id&&x.year===year))initialize(g,r,year);
 }
 return g;
}
export function advanceDomesticCup(g:Game,c:Competition){
 if(c.complete||(g.schedules[c.id]||[]).flat().some(f=>f.hg===null))return g;
 const r=domesticRule(c.id)!;
 if(r.mode==='intercontinental')return advanceIntercontinental(g,c);
 if(c.phase==='league'){
  const table=competitionTable(g,c.id),groups=c.groups.map(ids=>table.filter(x=>ids.includes(x.team.id)).slice(0,4).map(x=>x.team.id));
  c.roundCount=6;c.entrants={};c.start=`${c.season}-08-04`;c.phase='quarter';c.seeds=[];
  const ids=groups.flat();placeRound(g,c,ids,3);return g;
 }
 const fs=(g.schedules[c.id]||[]).flat().filter(f=>f.phase===c.phase&&f.decider);
 const winners=fs.map(f=>f.winner||(f.pens?(f.pens[0]>f.pens[1]?f.h:f.a):f.hg!>f.ag!?f.h:f.a));
 if(c.phase==='final'){c.champion=winners[0]||c.champion;c.complete=true;if(c.champion)g=trophy(g,c.champion,c.id,c.name,c.season);return g;}
 const next=(c.roundIndex||0)+1,extra=c.entrants?.[String(next)]||[];if(c.entrants)delete c.entrants[String(next)];
 placeRound(g,c,unique([...winners,...c.seeds,...extra]),next);return g;
}
function intercontinentalMatch(g:Game,c:Competition,h:string,a:string,index:number,phase:string){
 const date=stageDate(c,domesticRule(c.id)!,index,5),source=c.season===2026&&seasonData.current[c.id]?.fixtures.some(f=>f.h===h&&f.a===a&&f.date===date);
 c.phase=phase;c.roundIndex=index;for(const [key,ids]of Object.entries(c.entrants||{}))c.entrants![key]=ids.filter(id=>id!==h&&id!==a);
 (g.schedules[c.id]||=[]).push([{id:`${c.id}:${c.season}:${phase}`,competition:c.id,phase,date:clashDate(g,h,a,date,c.id),h,a,hg:null,ag:null,counts:false,decider:'extra',neutral:index>=2,scheduleSource:source?'real':'game'}]);
}
function advanceIntercontinental(g:Game,c:Competition){
 const roles=c.challengers!,last=g.schedules[c.id].flat().at(-1),winner=last?.winner;
 if(c.phase==='africa-pacific'){intercontinentalMatch(g,c,roles[2],winner!,1,'africa-asia');return g;}
 if(c.phase==='africa-asia'){c.seeds=[winner!];c.phase='americas-waiting';}
 if(c.phase==='americas-waiting'){
  const cup=g.world!.competitions['safc.sun'],winner=cup?.season===c.season?cup.champion:g.world!.archive.find(a=>a.competition==='safc.sun'&&a.year===c.season)?.champion;if(!winner)return g;
  if(!c.teams.includes(winner))c.teams.push(winner);intercontinentalMatch(g,c,roles[3],winner,2,'americas');return g;
 }
 if(c.phase==='americas'){intercontinentalMatch(g,c,c.seeds[0],winner!,3,'semi');return g;}
 if(c.phase==='semi'){intercontinentalMatch(g,c,roles[4],winner!,4,'final');return g;}
 if(c.phase==='final'){c.champion=winner!;c.complete=true;return trophy(g,winner!,c.id,c.name,c.season);}return g;
}
export function teamCompetitionStatus(g:Game,c:Competition,id:string){
 const fixtures=(g.schedules[c.id]||[]).flat().filter(f=>f.h===id||f.a===id).sort((a,b)=>a.date!.localeCompare(b.date!));
 const first=fixtures[0],next=fixtures.find(f=>f.hg===null),waiting=Object.entries(c.entrants||{}).find(([,ids])=>ids.includes(id));
 const r=domesticRule(c.id),expected=c.qualification&&c.category==='club'&&(waiting||c.seeds.includes(id))?new Date(Date.parse(c.start)+14*(waiting?Number(waiting[0]):(c.roundIndex||0)+1)*86400000).toISOString().slice(0,10):waiting&&r?stageDate(c,r,Number(waiting[0]),c.roundCount||1):c.seeds.includes(id)&&r?stageDate(c,r,(c.roundIndex||0)+1,c.roundCount||1):c.start;
 const reference=!fixtures.length&&c.season===2026?(seasonData.current[c.id]?.fixtures||[]).filter(f=>f.h===id||f.a===id).sort((a,b)=>a.date.localeCompare(b.date))[0]:undefined;
 const lost=fixtures.some(f=>f.decider&&f.winner&&f.winner!==id&&f.phase!=='league');
 return {first,next,reference:!!reference,date:next?.date||reference?.date||(!fixtures.length?expected:undefined),opponent:next?teamName(g.teams.find(t=>t.id===(next.h===id?next.a:next.h))):reference?teamName(g.teams.find(t=>t.id===(reference.h===id?reference.a:reference.h))):undefined,status:c.champion===id?'우승':c.complete?'대회 종료':next?first?.hg===null?'참가 예정':'진행 중':lost?'탈락':waiting||c.seeds.includes(id)?'대진 대기':fixtures.length?'후속 대진 대기':'참가 예정'};
}
