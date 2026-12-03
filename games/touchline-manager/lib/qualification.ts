import {type Game,type Fixture,schedule,reputation,hash} from './game';
import type {Competition} from './world-types';
import {type CupRule,cupRule} from './cup-rules';
import {associationRanking,associationOf,auditCandidates,orderByCoefficient} from './competition-policy';
import {competitionTable} from './world';
import {CONFEDERATIONS} from './nation-catalog';
const add=(date:string,n:number)=>new Date(Date.parse(date)+n*86400000).toISOString().slice(0,10);
export const qualifyingRounds=(conf:string)=>conf==='EUFC'?4:conf==='SAFC'?3:conf==='ASFC'||conf==='AFFC'?2:1;
function shell(r:CupRule,year:number,ids:string[]):Competition{return {id:r.id,league:r.id,name:r.name,season:year,start:`${year}-${r.start}`,end:`${year+(r.finish<r.start?1:0)}-${r.finish}`,renewal:`${year+(r.yearCycle||1)}-${r.finish<r.start?'07-01':'01-01'}`,format:r.kind,phase:'qualification-wait',teams:ids,groups:[],seeds:[],regularRounds:0,tableFrom:0,complete:false,champion:null,promoted:[],relegated:[],promotionDone:true,category:r.national?'national':'club'};}
export function accessCandidates(g:Game,r:CupRule,year:number,ids:string[]){
 const associations=associationRanking(g,r.conf,year-(r.conf==='EUFC'?2:1)).map(a=>a.association);
 const groups=new Map<string,string[]>();for(const id of ids){const country=associationOf(g.teams.find(t=>t.id===id));groups.set(country,[...(groups.get(country)||[]),id]);}
 for(const [country,list]of groups){const c=g.world!.competitions[country+'.1'],previous=[...g.world!.archive].reverse().find(a=>a.competition===country+'.1'&&a.year<year)?.ranking;
  const ranked=previous||c&&competitionTable(g,c.id).filter(r=>r.played).map(r=>r.team.id)||[];
  groups.set(country,[...list].sort((a,b)=>(ranked.includes(a)?ranked.indexOf(a):999)-(ranked.includes(b)?ranked.indexOf(b):999)||reputation(g.teams.find(t=>t.id===b)!)-reputation(g.teams.find(t=>t.id===a)!)));
 }
 const order=[...groups.keys()].sort((a,b)=>(associations.includes(a)?associations.indexOf(a):999)-(associations.includes(b)?associations.indexOf(b):999)||a.localeCompare(b));
 const picked:string[]=[];for(const [i,a]of order.entries()){const quota=r.id==='eufc.masters'?(i<4?4:i<6?2:1):i<6?2:1;picked.push(...groups.get(a)!.slice(0,quota));}
 const champions=g.world!.archive.filter(a=>a.year===year-1&&((r.id==='eufc.masters'&&['eufc.masters','eufc.continental'].includes(a.competition))||(r.id==='eufc.continental'&&a.competition==='eufc.frontier'))).map(a=>a.champion).filter((id):id is string=>!!id&&ids.includes(id));
 const target=r.size+Math.min(r.size,32);for(let rank=0;rank<40;rank++)for(const a of order){const id=groups.get(a)![rank];if(id&&!picked.includes(id))picked.push(id);}
 return auditCandidates(g,r.id,year,[...new Set([...champions,...picked])],target);
}
function drawPairs(g:Game,c:Competition,pool:string[],games:number){
 const sorted=orderByCoefficient(g,pool,c.season),byes=sorted.slice(0,Math.max(0,sorted.length-games*2)),playing=sorted.slice(byes.length),seeded=playing.slice(0,games),other=playing.slice(games);
 let visits=0;const match=(i:number,left:string[],strict:boolean):string[][]|null=>{if(i===seeded.length)return [];if(++visits>10000)return null;const h=seeded[i];for(const a of [...left].sort((a,b)=>hash(c.id+c.phase+a+h)-hash(c.id+c.phase+b+h))){if(strict&&associationOf(g.teams.find(t=>t.id===h))===associationOf(g.teams.find(t=>t.id===a)))continue;const rest=match(i+1,left.filter(id=>id!==a),strict);if(rest)return [[h,a],...rest];}return null;};
 let pairs=match(0,other,true);if(!pairs){visits=0;pairs=match(0,other,false);c.drawNote='수록 협회 수 부족으로 이 예선 라운드의 동일 협회 회피 조건을 완화했습니다.';}return {pairs:pairs||seeded.map((id,i)=>[id,other[i]]),byes};
}
function fixtureDate(g:Game,c:Competition,h:string,a:string,wanted:string){
 let date=wanted;for(let i=0;i<30;i++){
  const clashes=Object.entries(g.schedules).filter(([id])=>id!==c.id).flatMap(([,rs])=>rs.flat()).filter(f=>f.hg===null&&f.date===date&&[h,a].some(id=>f.h===id||f.a===id));
  const official=clashes.filter(f=>g.world!.competitions[f.competition!]?.category&&f.competition!=='international.friendlies');if(official.length){date=add(date,1);continue;}
  for(const f of clashes){if(f.competition==='international.friendlies')g.schedules[f.competition]=g.schedules[f.competition].map(row=>row.filter(x=>x.id!==f.id));else f.date=add(date,3);}break;
 }return date;
}
function appendTies(g:Game,c:Competition,pairs:string[][],phase:string,date:string,legs:number){
 c.phase=phase;for(let leg=0;leg<legs;leg++)g.schedules[c.id].push(pairs.map(([h,a],i)=>({id:`${c.id}:${c.season}:${phase}:${leg}:${i}`,competition:c.id,phase,h:leg===0?a:h,a:leg===0?h:a,hg:null,ag:null,date:fixtureDate(g,c,h,a,add(date,leg*7)),counts:false,tie:`${c.id}:${c.season}:${phase}:${i}`,leg:leg+1,...(leg===legs-1?{decider:'extra' as const}:{}),scheduleSource:'game'})));
}
function clubRound(g:Game,c:Competition,pool:string[],index:number){const q=c.qualification!,last=index===q.rounds-1,games=q.eliminate<0?Math.max(0,pool.length-q.slots*2**(q.rounds-index-1)):last?pool.length-q.slots:Math.min(q.eliminate,Math.floor(pool.length/2));c.roundIndex=index;c.phase=last?'qual-playoff':`qual-${index+1}`;const draw=drawPairs(g,c,pool,Math.max(0,games));c.seeds=draw.byes;appendTies(g,c,draw.pairs,c.phase,add(c.start,index*14),2);}
export function startClubQualification(g:Game,r:CupRule,year:number,candidates:string[],region?:string){
 const mainSize=region?(r.id==='asfc.challenge'?(region==='west'?12:8):r.size/2):r.size,extra=candidates.length-mainSize;if(extra<=0){if(region){const previous=g.world!.competitions[r.id];const main=shell(r,year,[...new Set([...(previous?.season===year&&previous.phase==='qualification-wait'?previous.teams:[]),...candidates])]);g.world!.competitions[r.id]=main;g.schedules[r.id]=[];return main;}return undefined;}
 const slots=r.conf==='AFFC'?mainSize:Math.min(r.conf==='EUFC'?r.id==='eufc.masters'?8:12:4,Math.floor(mainSize/2)),direct=candidates.slice(0,mainSize-slots),pool=orderByCoefficient(g,candidates.slice(mainSize-slots),year).reverse();
 const rounds=Math.max(Math.min(qualifyingRounds(r.conf),extra),Math.ceil(Math.log2(pool.length/slots))),eliminate=extra>slots*rounds?-1:Math.max(1,Math.floor(extra/rounds));
 const existing=g.world!.competitions[r.id];const main=shell(r,year,[...new Set([...(region&&existing?.season===year&&existing.phase==='qualification-wait'?existing.teams:[]),...direct])]),id='qual:'+r.id+(region?':'+region:'');const old=g.world!.competitions[id];if(old)g.world!.archive.push({competition:id,name:old.name,year:old.season,champion:null,ranking:old.qualification?.qualified||[],promoted:[],relegated:[]});
 const c:Competition={...shell(r,year,pool),id,league:id,name:r.name+' 예선',format:'qualification',special:region,phase:'qual-1',start:r.conf==='EUFC'?add(`${year}-08-18`,-(rounds-1)*14):add(main.start,-rounds*14-7),end:add(main.start,-7),qualification:{target:r.id,slots,direct,rounds,eliminate},entrants:{}};
 if(eliminate>0)for(let i=1;i<rounds;i++)c.entrants![String(i)]=i===rounds-1?pool.slice(eliminate*(i+1)):pool.slice(eliminate*(i+1),eliminate*(i+2));
 g.world!.competitions[r.id]=main;g.schedules[r.id]=[];g.world!.competitions[id]=c;g.schedules[id]=[];clubRound(g,c,rounds===1||eliminate<0?pool:pool.slice(0,2*eliminate),0);return main;
}
const powerCache=new WeakMap<Game,Map<string,number>>();
function nationalPower(g:Game,id:string){let values=powerCache.get(g);if(!values){const ratings=new Map<string,number[]>();for(const p of g.players){const key='NT:'+p.nation,list=ratings.get(key)||[];list.push(p.rating);ratings.set(key,list);}values=new Map([...ratings].map(([key,list])=>[key,list.sort((a,b)=>b-a).slice(0,18).reduce((a,b)=>a+b,0)]));powerCache.set(g,values);}return values.get(id)||0;}
const qualifiers=(g:Game,c:Competition,phase=c.phase)=>(g.schedules[c.id]||[]).flat().filter(f=>f.phase===phase&&f.decider).map(f=>f.winner!).filter(Boolean);
function groupRank(g:Game,c:Competition,ids:string[]){return competitionTable(g,c.id,'qual-groups').filter(r=>ids.includes(r.team.id));}
export function startNationalQualification(g:Game,r:CupRule,year:number){
 const allocation=r.allocation|| (r.id==='wfa.world'?{EUFC:16,ASFC:8,AFFC:9,SAFC:6,NAFC:6,OCFC:1}:r.id==='safc.nations_cup'?{SAFC:10,NAFC:6}:{[r.conf]:r.size});
 const regions:{conf:string;slots:number;groups:number[]}[]=[],groups:string[][]=[],automatic:string[]=(r.hosts||[]).map(code=>'NT:'+code);
 for(const [conf,slots]of Object.entries(allocation)){
  const ids=[...CONFEDERATIONS[conf]].map(code=>'NT:'+code).filter(id=>g.teams.some(t=>t.id===id)&&!automatic.includes(id)).sort((a,b)=>nationalPower(g,b)-nationalPower(g,a));
  if(ids.length<=slots){automatic.push(...ids);continue;}
  const n=conf==='SAFC'?1:Math.min(conf==='EUFC'?12:conf==='AFFC'?9:conf==='ASFC'?6:conf==='NAFC'?6:2,Math.max(1,Math.floor(ids.length/4)));
  const gs=Array.from({length:n},()=>[] as string[]);ids.forEach((id,i)=>gs[Math.floor(i/n)%2?n-1-i%n:i%n].push(id));const offset=groups.length;groups.push(...gs);regions.push({conf,slots,groups:gs.map((_,i)=>offset+i)});
 }
 const qualifyingYear=r.start<'04-01'?year-1:year;const id='qual:'+r.id,ids=groups.flat(),main=shell(r,year,automatic),c:Competition={...main,id,league:id,name:r.name+' 지역 예선',format:'qualification',phase:'qual-groups',start:`${qualifyingYear-2}-03-23`,end:`${qualifyingYear}-03-28`,teams:ids,groups,qualification:{target:r.id,slots:r.size,direct:automatic,rounds:1,eliminate:0,regions}};
 const old=g.world!.competitions[id];if(old)g.world!.archive.push({competition:id,name:old.name,year:old.season,champion:null,ranking:old.qualification?.qualified||[],promoted:[],relegated:[]});
 if(r.ageLimit){c.start=`${qualifyingYear-1}-03-23`;c.drawNote='연령별 대륙 예선을 대표팀 일정에 통합한 게임 규정입니다. U20/U21/U23 대회별 자격 경로는 축약했습니다.';}
 g.world!.competitions[r.id]=main;g.schedules[r.id]=[];g.world!.competitions[id]=c;g.schedules[id]=[];
 const rounds:Fixture[][]=[];groups.forEach((gr,i)=>(r.ageLimit?schedule(gr).slice(0,schedule(gr).length/2):schedule(gr)).forEach((row,j)=>(rounds[j]||=[]).push(...row.map(f=>({...f,group:String(i)})))));
 const dates=(r.ageLimit?[qualifyingYear-1]:[qualifyingYear-2,qualifyingYear-1]).flatMap(y=>['03-23','03-27','06-04','06-08','09-22','09-26','10-02','10-06','11-13','11-17'].map(md=>`${y}-${md}`));
 rounds.forEach((row,i)=>g.schedules[id].push(row.map((f,j)=>({...f,id:`${id}:${year}:group:${i}:${j}`,competition:id,phase:'qual-groups',date:fixtureDate(g,c,f.h,f.a,dates[i]||add(dates.at(-1)!,i-dates.length+1)),counts:true,scheduleSource:'game'}))));c.regularRounds=rounds.length;return main;
}
export function advanceQualification(g:Game,c:Competition,finalize:(g:Game,r:CupRule,year:number,ids:string[])=>unknown){
 const q=c.qualification!;if(c.complete||(g.schedules[c.id]||[]).flat().some(f=>f.hg===null))return g;
 const finish=(ids:string[])=>{q.qualified=[...new Set(ids)];const expected=c.special?q.slots+q.direct.length:cupRule(q.target)!.size;if(q.qualified.length!==expected)throw Error('예선 진출 인원 불일치: '+q.target);c.complete=true;const all=c.special?[...new Set([...g.world!.competitions[q.target].teams,...Object.values(g.world!.competitions).filter(x=>x.qualification?.target===q.target&&x.season===c.season&&x.complete).flatMap(x=>x.qualification!.qualified||[])])]:q.qualified;if(all.length===cupRule(q.target)!.size)finalize(g,cupRule(q.target)!,c.season,all);return g;};
 if(c.category==='club'){const index=(c.roundIndex||0)+1,pool=[...qualifiers(g,c),...c.seeds,...(c.entrants?.[String(index)]||[])];if(c.entrants)delete c.entrants[String(index)];if(index>=q.rounds)return finish([...q.direct,...pool]);clubRound(g,c,pool,index);return g;}
 if(c.phase==='qual-groups'){
  const pairs:string[][]=[],direct:string[]=[...q.direct],reserves:string[]=[];
  for(const region of q.regions!){
   const tables=region.groups.map(i=>groupRank(g,c,c.groups[i])),ranked=tables.flatMap(t=>t.map((r,i)=>({id:r.team.id,rank:i,points:r.points/Math.max(1,r.played),gd:(r.gf-r.ga)/Math.max(1,r.played)}))).sort((a,b)=>a.rank-b.rank||b.points-a.points||b.gd-a.gd||a.id.localeCompare(b.id));
   let automatic=tables.length===1?region.slots:Math.min(region.slots,tables.length),remaining=region.slots-automatic;
   if(region.slots<tables.length){automatic=0;remaining=region.slots;}automatic=Math.max(automatic,2*region.slots-ranked.length);remaining=region.slots-automatic;
   direct.push(...ranked.slice(0,automatic).map(r=>r.id));const playoff=ranked.slice(automatic,automatic+remaining*2).map(r=>r.id);for(let i=0;i<remaining;i++)pairs.push([playoff[i],playoff[playoff.length-1-i]]);
   reserves.push(...ranked.slice(automatic).map(r=>r.id));
  }
  q.direct=direct;q.reserves=reserves;if(pairs.length){appendTies(g,c,pairs,'regional-playoff',`${c.end.slice(0,4)}-03-01`,1);return g;}
 }
 if(c.phase==='regional-playoff')q.direct.push(...qualifiers(g,c));
 if(c.phase==='qual-groups'||c.phase==='regional-playoff'){
  if(q.target!=='wfa.world')return finish(q.direct);
  const entrants:string[]=[];for(const [conf,count]of Object.entries({ASFC:1,AFFC:1,SAFC:1,NAFC:2,OCFC:1}))entrants.push(...(q.reserves||[]).filter(id=>CONFEDERATIONS[conf].includes(id.slice(3))&&!q.direct.includes(id)).slice(0,count));
  entrants.sort((a,b)=>nationalPower(g,b)-nationalPower(g,a));c.seeds=entrants.slice(0,2);appendTies(g,c,[[entrants[2],entrants[5]],[entrants[3],entrants[4]]],'intercontinental-playoff',`${c.end.slice(0,4)}-03-20`,1);return g;
 }
 if(c.phase==='intercontinental-playoff'){const winners=qualifiers(g,c);appendTies(g,c,c.seeds.map((id,i)=>[id,winners[i]]),'qual-final',`${c.end.slice(0,4)}-03-26`,1);return g;}
 return finish([...q.direct,...qualifiers(g,c)]);
}
