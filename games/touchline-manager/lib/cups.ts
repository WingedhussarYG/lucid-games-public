import {recordCash} from './accounting';
import {ASIAN_GAMES_GROUPS,PLANNED_NATIONS,COMPETITION_REVISION} from './extra-cup-rules';
import {ensureGoldCup} from './gold-cup-path';
import {nationalRoster,validateNationalRoster} from './national-eligibility';
import {autoXI} from './game';
import {tacticRoles} from './formations';
import {normalizeGenerated,generatedName,generatedAbility} from './people-policy';
import {ensurePolicy,collectCoefficients,associationOf,clubCoefficient,orderByCoefficient} from './competition-policy';
import {accessCandidates,startClubQualification,startNationalQualification,advanceQualification} from './qualification';
import {ensureTournamentLists} from './tournament-registration';
import {ensureDomesticCups,advanceDomesticCup,ensureSeasonTeams} from './domestic-cups';
import {seasonData} from './season-history';
import {domesticRule} from './domestic-rules';
import {ensureNationsLeagues,advanceNationsLeague,isNationsLeague} from './nations-league';
import {type Game,type Team,type Fixture,type Player,hash,reputation,schedule} from './game';
import type {Competition} from './world-types';
import {competitionTable,decideFixture} from './world';
import {trophy} from './records';
import {CUP_RULES,cupRule,type CupRule} from './cup-rules';
import {CONFEDERATIONS,nationConfederation,MORE_NATIONS} from './nation-catalog';
import {youthPlayer,nationalPlayerIds,reserveNationalId} from './player-lifecycle';
import external from './data/external-clubs.json';
import initialSeeds from './data/continental-seeds.json';
const add=(date:string,n:number)=>new Date(Date.parse(date)+86400000*n).toISOString().slice(0,10);
const prefix=(t:Team)=>t.association||t.league.replace('reserve:','').split('.')[0];
const CLUB_CONF:Record<string,string[]>={EUFC:'eng esp ger ita fra por ned sco bel tur aut aze cze gre nor svk ukr arm bul cro cyp hun isr pol svn alb and bih den fin geo gib kaz lva ltu rom srb swe sui'.split(' '),ASFC:'kor jpn chn ksa ind aus irn qat uae uzb irq jor bhr oma tha mas idn vie hkg sin phi tpe cam mya ban nep mdv'.split(' '),AFFC:'egy rsa mor tun alg cod tan ang sud gha nga civ sen zmb uga ken'.split(' '),SAFC:'bra arg uru col ecu par chi per bol ven'.split(' '),NAFC:'usa mex can crc hon gua jam hai pan blz nca slv dom tri sur'.split(' '),OCFC:'nzl fij sol tah ncl van png'.split(' ')};
const EAST=new Set('kor jpn chn aus tha mas idn vie hkg sin phi tpe cam mya'.split(' '));
export const clubConfederation=(t:Team)=>t.id==='new:aus:1f575307'||t.id==='22344'?'OCFC':Object.keys(CLUB_CONF).find(c=>CLUB_CONF[c].includes(prefix(t)))||'EUFC';
const isEast=(g:Game,id:string)=>EAST.has(prefix(g.teams.find(t=>t.id===id)!));
function shuffled<T>(items:T[],seed:string){return [...items].sort((a,b)=>hash(seed+String(a))-hash(seed+String(b)));}
// A legacy repair could append an international prospect with an ID still held by an older player.
export function restoreCupTeams(g:Game):Game{
 const seen=new Set<string>();
 let ids:Set<string>|undefined,repaired:Player[]|undefined;
 for(const [i,p] of g.players.entries()){
  if(!p.id.startsWith('natgen:'))continue;
  if(!seen.has(p.id)){seen.add(p.id);continue;}
  const parts=/^natgen:([^:]+):(\d{4}):(\d+)$/.exec(p.id);
  if(!parts||!p.generated||p.teamId!=='INT-POOL')continue;
  ids??=nationalPlayerIds(g);
  repaired??=g.players.slice();
  repaired[i]={...p,id:reserveNationalId(ids,parts[1],Number(parts[2]),Number(parts[3])+1)};
 }
 return ensureCupTeams(repaired?{...g,players:repaired}:g);
}
export function ensureCupTeams(g:Game):Game{
 // Older saves can contain the original national pool but lack later additions.
 // A single sentinel team does not prove the current registry is complete.
 const known=new Set(g.teams.map(t=>t.id)),nations=[...new Set(Object.values(CONFEDERATIONS).flat())];
 if(known.has('INT-POOL')&&nations.every(code=>known.has('NT:'+code))&&external.every(t=>known.has(t.id))&&['external','international'].every(id=>g.leagues.some(l=>l.id===id)))return g;
 const teams=[...g.teams],players=[...g.players],seen=new Set(players.map(p=>p.name+'|'+p.dob.slice(0,10)));
 for(const raw of external){const t:Team={id:raw.id,name:raw.name,short:raw.short,abbr:raw.abbr,color:raw.color,logo:raw.logo,league:'external',association:raw.country};if(known.has(t.id))continue;known.add(t.id);teams.push(t);
  const roster=players.filter(p=>p.teamId===t.id);
  let index=0;for(const p of raw.players){if(seen.has(p.name+'|'+p.dob))continue;seen.add(p.name+'|'+p.dob);const id='extp:'+raw.id+':'+index++;
   const ability=generatedAbility(id);
   const extra=p as {rating?:number;potential?:number};const rating=Number.isFinite(extra.rating)?extra.rating!:ability.rating;
   const potential=Number.isFinite(extra.potential)?extra.potential!:Math.max(rating,ability.potential);
   const value=Math.max(50000,(rating-35)**3*300);players.push({...p,id,rating,potential,teamId:t.id,nation:p.nation||'UNK',positions:[p.pos],number:index,face:'',fitness:100,sharpness:80,conditionDay:g.day,morale:80,value,wage:Math.max(500,Math.round(value/600)),goals:0,apps:0,injury:0,xp:0,abilityBasis:'estimated',abilitySource:'외부 대회 구단 · 게임 추정치'});roster.push(players[players.length-1]);}
  while(roster.length<25){const p=youthPlayer(g,t.id,g.year,index++,roster);players.push(normalizeGenerated({...p,age:18+index%14,dob:`${g.year-18-index%14}-04-10`,nation:raw.country.toUpperCase()},'football',g.year));roster.push(players[players.length-1]);}
 }
 if(!teams.some(t=>t.id==='INT-POOL'))teams.push({id:'INT-POOL',name:'국가대표 선수 풀',short:'국가대표 선수 풀',abbr:'INT',color:'#748d8e',logo:'',league:'international',inactive:true});
 const aliases:Record<string,string>={KOR:'KORS',SRB:'SBA',CMR:'CRM',COD:'RDC',MNE:'MTG',ZAF:'RSA',SAU:'KSA',ZMB:'ZAM',FJI:'FJI'};
 for(let i=0;i<players.length;i++)if(aliases[players[i].nation])players[i]={...players[i],nation:aliases[players[i].nation]};
 const nationalIds=nationalPlayerIds(g);
 const nationalPool=players.filter(p=>p.teamId==='INT-POOL');
 const nationDepth=new Map<string,{size:number;keeper:boolean}>();
 for(const p of players){
  const depth=nationDepth.get(p.nation)||{size:0,keeper:false};
  depth.size++;depth.keeper||=p.pos==='GK';nationDepth.set(p.nation,depth);
 }
 for(const code of nations){
  // Existing teams, players, call-ups and results remain authoritative.
  if(known.has('NT:'+code))continue;
  teams.push({id:'NT:'+code,name:MORE_NATIONS[code]?.[0]||code,short:MORE_NATIONS[code]?.[0]||code,abbr:code,color:'#6e95b7',logo:'',league:'international',association:code});
  const depth=nationDepth.get(code);let count=Math.max(0,24-(depth?.size||0));if(!depth?.keeper)count=Math.max(1,count);
  for(let j=0;j<count;j++){const p=youthPlayer(g,'INT-POOL',g.year,j+hash(code)%100000,nationalPool);players.push(normalizeGenerated({...p,id:reserveNationalId(nationalIds,code,g.year,j),nation:code,name:`${MORE_NATIONS[code]?.[0]||code} 유망주 ${j+1}`,short:code+' '+(j+1),pos:j===0?'GK':p.pos,positions:[j===0?'GK':p.pos]},'football',g.year));nationalPool.push(players[players.length-1]);}
 }
 const leagues=[...g.leagues.filter(l=>!['external','international'].includes(l.id)),...['external','international'].map(id=>({id,name:id==='external'?'대륙대회 외부 구단':'국가대표',country:'세계',countryEn:'World',flag:'🌐',tier:1,source:'',hidden:true,teams:teams.filter(t=>t.league===id)}))];
 return {...g,teams,players,leagues,schedules:{...g.schedules,external:g.schedules.external||[],international:g.schedules.international||[]}};
}
function rankClubs(g:Game,conf:string){const candidates=g.teams.filter(t=>t.id!=='FREE'&&t.id!=='INT-POOL'&&!t.id.startsWith('NT:')&&!t.inactive&&!t.league.endsWith('.2')&&(conf==='WORLD'||clubConfederation(t)===conf));const rankings=new Map<string,number>();for(const c of Object.values(g.world!.competitions).filter(c=>!c.category&&!c.id.startsWith('bra.camp.'))){const prior=[...g.world!.archive].reverse().find(a=>a.competition===c.id);const ranked=prior?.ranking||competitionTable(g,c.id).filter(r=>r.played).map(r=>r.team.id);for(const [i,id]of ranked.entries())rankings.set(id,i);}
 return candidates.sort((a,b)=>(rankings.get(a.id)??Math.max(0,90-reputation(a)))-(rankings.get(b.id)??Math.max(0,90-reputation(b)))||reputation(b)-reputation(a)||a.id.localeCompare(b.id)).map(t=>t.id);
}
function spreadCountries(g:Game,ids:string[],n:number){const groups=new Map<string,string[]>();for(const id of ids){const key=prefix(g.teams.find(t=>t.id===id)!);groups.set(key,[...(groups.get(key)||[]),id]);}const ordered=[...groups.values()].sort((a,b)=>reputation(g.teams.find(t=>t.id===b[0])!)-reputation(g.teams.find(t=>t.id===a[0])!));const out:string[]=[];for(let k=0;out.length<n&&k<30;k++)for(const list of ordered)if(list[k]&&out.length<n)out.push(list[k]);return out;}
function nationalStrength(g:Game,code:string){const ps=g.players.filter(p=>p.nation===code).sort((a,b)=>b.rating-a.rating).slice(0,18),r=g.records?.teams['NT:'+code];return ps.reduce((s,p)=>s+p.rating,0)/Math.max(1,ps.length)+(r?(r.w-r.l)/Math.max(1,r.w+r.d+r.l)*8:0);}
function nationalEntries(g:Game,rule:CupRule,year:number){const strengths=new Map<string,number>(),power=(c:string)=>{if(!strengths.has(c))strengths.set(c,nationalStrength(g,c));return strengths.get(c)!;};const rank=(c:string)=>[...CONFEDERATIONS[c]].sort((a,b)=>power(b)-power(a)+((hash(a+year)%9)-(hash(b+year)%9))*.15);
 if(rule.id==='asian.games')return ASIAN_GAMES_GROUPS.flat();
 if(rule.allocation)return [...(rule.hosts||[]).map(c=>'NT:'+c),...Object.entries(rule.allocation).flatMap(([conf,n])=>rank(conf).filter(c=>!rule.hosts?.includes(c)).slice(0,n).map(c=>'NT:'+c))];
 if(rule.conf==='WORLD')return Object.entries({EUFC:16,ASFC:8,AFFC:9,SAFC:6,NAFC:6,OCFC:1}).flatMap(([c,n])=>rank(c).slice(0,n)).concat(rank('ASFC').slice(8,9),rank('AFFC').slice(9,10)).map(c=>'NT:'+c);
 if(rule.id==='safc.nations_cup')return [...rank('SAFC'),...rank('NAFC').slice(0,6)].map(c=>'NT:'+c);
 if(rule.id==='nafc.nations_cup'){const a=g.world!.competitions['nafc.nations.A'],b=g.world!.competitions['nafc.nations.B'];if(a&&b){const qualified=[...a.seeds,...a.groups.flatMap(ids=>competitionTable(g,a.id).filter(r=>ids.includes(r.team.id)).slice(0,2).map(r=>r.team.id)),...b.groups.flatMap(ids=>competitionTable(g,b.id).filter(r=>ids.includes(r.team.id)).slice(0,1).map(r=>r.team.id))];return [...new Set([...qualified,...rank('NAFC').map(c=>'NT:'+c)])].slice(0,rule.size);}}
 return rank(rule.conf).slice(0,rule.size).map(c=>'NT:'+c);
}
// Multi-club control is assessed before the season; sporting ranking decides priority.
function ownershipEligible(g:Game,ids:string[],year:number){
 const roots=new Map<string,string>(),root=(id:string):string=>roots.has(id)&&roots.get(id)!==id?root(roots.get(id)!):id;
 for(const a of g.business?.links||[])if(a.kind==='board'&&a.start<=`${year}-03-01`&&a.end>=`${year}-03-01`)roots.set(root(a.b),root(a.a));
 const seen=new Set<string>();return ids.filter(id=>{const key=root(id);if(seen.has(key))return false;seen.add(key);return true;});
}
function cupEntries(g:Game,rule:CupRule,year:number){if(rule.national)return nationalEntries(g,rule,year);const sourced=seasonData.current[rule.id]?.teams;const seed=sourced?.length===rule.size?sourced:(initialSeeds as Record<string,string[]>)[rule.id];if(year===2026&&seed)return seed;
 if(rule.local)return seasonData.current[rule.id].teams;
 if(rule.id==='nafc.masters')return championsCupEntries(g,year);

 const taken=new Set(Object.values(g.world!.competitions).filter(c=>c.category==='club'&&!domesticRule(c.id)&&c.season===year&&cupRule(c.id)?.conf===rule.conf&&c.id!==rule.id).flatMap(c=>c.teams));let ids=rankClubs(g,rule.conf).filter(id=>!taken.has(id));
 if(rule.id==='wfa.club_world'){const result:string[]=[];for(const [conf,count]of Object.entries({EUFC:12,SAFC:6,ASFC:4,AFFC:4,NAFC:4,OCFC:1})){const champions=g.world!.archive.filter(a=>a.year>=year-4&&a.year<year&&['eufc.masters','safc.sun','asfc.masters_elite','affc.masters','nafc.masters','ocfc.pro'].includes(a.competition)&&a.champion&&clubConfederation(g.teams.find(t=>t.id===a.champion)!)===conf).map(a=>a.champion!);const pool=[...new Set([...champions,...(conf==='OCFC'?seasonData.current['ocfc.pro'].teams:rankClubs(g,conf))])],selected:string[]=[];for(const id of pool){if(selected.length===count)break;const country=prefix(g.teams.find(t=>t.id===id)!);if(champions.includes(id)||selected.filter(x=>prefix(g.teams.find(t=>t.id===x)!)===country).length<2)selected.push(id);}for(const id of pool)if(selected.length<count&&!selected.includes(id))selected.push(id);result.push(...selected);}const host=rankClubs(g,'NAFC').find(id=>!result.includes(id));if(host)result.push(host);return result;}
 if(rule.conf==='ASFC'){const east=ids.filter(id=>isEast(g,id)),west=ids.filter(id=>!isEast(g,id));const ne=rule.id==='asfc.challenge'?8:rule.size/2;return [...spreadCountries(g,west,rule.size-ne),...spreadCountries(g,east,ne)];}
 if(rule.conf==='EUFC'){const max=rule.id==='eufc.masters'?5:3,counts:Record<string,number>={};ids=ids.filter(id=>{const country=prefix(g.teams.find(t=>t.id===id)!);return (counts[country]=(counts[country]||0)+1)<=max;});}
 if(rule.id==='nafc.masters'){const by=(country:string,n:number)=>ids.filter(id=>prefix(g.teams.find(t=>t.id===id)!)===country).slice(0,n);return [...by('mex',6),...by('usa',10),...spreadCountries(g,ids.filter(id=>!['mex','usa'].includes(prefix(g.teams.find(t=>t.id===id)!))),11)];}
 return spreadCountries(g,ids,rule.size);
}
function conflicts(g:Game,h:string,a:string,date:string){for(const [key,rounds]of Object.entries(g.schedules))if(!g.world!.competitions[key]?.category)for(const round of rounds)for(let i=0;i<round.length;i++){const f=round[i];if(f.hg===null&&f.date&&[h,a].some(id=>id===f.h||id===f.a)&&Math.abs(Date.parse(f.date)-Date.parse(date))<2*86400000)round[i]={...f,date:add(date,3)};}}
function put(g:Game,c:Competition,rounds:Fixture[][],phase:string,dates:string[],counts:boolean){const offset=g.schedules[c.id]?.length||0;const stamped=rounds.map((r,i)=>r.map((f,j)=>{const date=f.date||dates[i]||add(dates[0],i*7);if(c.category==='club')conflicts(g,f.h,f.a,date);return {...f,id:`${c.id}:${c.season}:${phase}:${offset+i}:${j}`,competition:c.id,date,phase,counts};}));g.schedules[c.id]=[...(g.schedules[c.id]||[]),...stamped];c.phase=phase;c.complete=false;}
const pairs=(ids:string[])=>Array.from({length:Math.floor(ids.length/2)},(_,i)=>[ids[i],ids[ids.length-1-i]]);
function roundDates(c:Competition,phase:string,legs:number){const r=cupRule(c.id)!;const specific:Record<string,Record<string,string[]>>={'asian.games':{quarter:['09-26'],semi:['09-30'],final:['10-03']},'americas.games':{semi:['08-03'],final:['08-06']},'wfa.globalGames':{quarter:['07-20'],semi:['07-24'],final:['07-28']},'nafc.central':{quarter:['09-22','09-29'],semi:['10-20','10-27'],final:['11-26','12-03']},'nafc.caribbean':{semi:['10-13','10-20'],final:['12-01','12-05']},'ocfc.pro':{semi:['05-17'],final:['05-24']}};if(specific[c.id]?.[phase])return specific[c.id][phase].map(d=>`${c.season}-${d}`);if(c.category==='national'){const fs=['round32','round16','quarter','semi','final'];const gap=phase==='final'?0:({semi:4,quarter:8,round16:13,round32:18}[phase]||22);return [add(c.end,-gap)];}
 const endYear=c.end.slice(0,4);if(c.id.startsWith('eufc.')){const offset=c.id==='eufc.masters'?0:2,base:Record<string,string[]>={playoff:[`${endYear}-02-16`,`${endYear}-02-23`],round16:[`${endYear}-03-09`,`${endYear}-03-16`],quarter:[`${endYear}-04-06`,`${endYear}-04-13`],semi:[`${endYear}-04-27`,`${endYear}-05-04`],final:[c.end]};return (base[phase]||[c.start]).map(d=>phase==='final'?d:add(d,offset));}
 if(c.id==='asfc.masters_elite'){const base:Record<string,string[]>={round16:[`${endYear}-03-09`,`${endYear}-03-16`],quarter:[add(c.end,-7)],semi:[add(c.end,-4)],final:[c.end]};return base[phase]||[c.start];}
 const gap:Record<string,number>={playoff:120,round32:120,round16:90,quarter:55,semi:25,final:0};const last=add(c.end,-(gap[phase]||0));return legs===2?[add(last,-7),last]:[last];}
function knockout(g:Game,c:Competition,matchups:string[][],phase:string,legs?:number){const r=cupRule(c.id)!;let count=legs??(phase==='final'?(c.category==='club'&&(c.id.startsWith('affc.')||['nafc.central','nafc.caribbean'].includes(c.id))?2:1):c.id==='asfc.masters_elite'&&phase!=='round16'?1:r.legs);const dates=roundDates(c,phase,count),prior=(g.schedules[c.id]||[]).flat().filter(f=>!['third-place','entry-playin'].includes(f.phase||'')).reduce((d,f)=>f.date!>d?f.date!:d,c.start);if(dates[0]<=prior)for(let i=0;i<dates.length;i++)dates[i]=add(prior,4+i*7);
 const decider=r.id==='safc.nations_cup'&&phase!=='final'||r.id.startsWith('safc.')&&phase!=='final'?'penalties':'extra';
 put(g,c,Array.from({length:count},(_,leg)=>matchups.map(([h,a],i)=>({h:count===2&&leg===0?a:h,a:count===2&&leg===0?h:a,hg:null,ag:null,tie:`${c.id}:${c.season}:${phase}:${i}`,leg:leg+1,...(leg===count-1?{decider:decider as 'extra'|'penalties'}:{}),neutral:phase==='final'||c.category==='national'}))),phase,dates,false);
}
function orientEdges(edges:[string,string][]){const unused=new Set(edges.map((_,i)=>i)),directions=new Map<number,[string,string]>();while(unused.size){let at=edges[[...unused][0]][0];for(;;){const ix=[...unused].find(i=>edges[i].includes(at));if(ix===undefined)break;const [h,a]=edges[ix],next=at===h?a:h;directions.set(ix,[at,next]);unused.delete(ix);at=next;}}return edges.map((_,i)=>directions.get(i)!);}
function pack(edges:[string,string][]){const rs:Fixture[][]=[];for(const [h,a]of edges){let i=rs.findIndex(row=>row.every(f=>![f.h,f.a].includes(h)&&![f.h,f.a].includes(a)));if(i<0)i=rs.length;(rs[i]||=[]).push({h,a,hg:null,ag:null});}return rs;}
function leagueRounds(g:Game,ids:string[],matches:number,seed:string){
 const competition=g.world!.competitions[seed.slice(0,-4)],eufc=seed.startsWith('eufc.'),seeded=orderByCoefficient(g,ids,Number(seed.slice(-4))),potCount=matches===6?6:4,pots=new Map(seeded.map((id,i)=>[id,Math.floor(i/(ids.length/potCount))])),counts=new Map<string,number>(),potCounts=new Map<string,number>();
 const record=(a:string,b:string)=>{for(const [h,v]of [[a,b],[b,a]]){const key=h+':'+country.get(v),pk=h+':'+pots.get(v);counts.set(key,(counts.get(key)||0)+1);potCounts.set(pk,(potCounts.get(pk)||0)+1);}};
 const played=new Set<string>(),rounds:[string,string][][]=[],key=(a:string,b:string)=>[a,b].sort().join('|'),country=new Map(ids.map(id=>[id,prefix(g.teams.find(t=>t.id===id)!)]));
 const source=seed.endsWith('2026')?seasonData.current[seed.slice(0,-4)]?.fixtures||[]:[];
 const available=source.filter(f=>ids.includes(f.h)&&ids.includes(f.a)).sort((a,b)=>a.date.localeCompare(b.date));
 const used=new Set<string>(),first=available.filter(f=>{if(used.has(f.h)||used.has(f.a))return false;used.add(f.h);used.add(f.a);return true;});
 const fixed=first.length===ids.length/2&&used.size===ids.length?first:[];
 if(fixed.length){rounds.push(fixed.map(f=>[f.h,f.a]));for(const f of fixed){played.add(key(f.h,f.a));record(f.h,f.a);}}
 for(let round=rounds.length;round<matches;round++){
  let visits=0,restriction=eufc?3:1;const pair=(left:string[]):[string,string][]|null=>{if(!left.length)return [];if(++visits>6000)return null;
   const allowed=(a:string,b:string)=>a!==b&&country.get(a)!==country.get(b)&&!played.has(key(a,b))&&(restriction<2||((counts.get(a+':'+country.get(b))||0)<2&&(counts.get(b+':'+country.get(a))||0)<2))&&(restriction<3||((potCounts.get(a+':'+pots.get(b))||0)<matches/potCount&&(potCounts.get(b+':'+pots.get(a))||0)<matches/potCount));
   const sorted=[...left].sort((a,b)=>left.filter(x=>allowed(a,x)).length-left.filter(x=>allowed(b,x)).length);const a=sorted[0];
   for(const b of shuffled(left.filter(b=>allowed(a,b)),seed+round+a)){const rest=pair(left.filter(x=>x!==a&&x!==b));if(rest)return [[a,b],...rest];}return null;};
  let edges=pair(ids);while(!edges&&restriction>1){restriction--;visits=0;edges=pair(ids);if(competition)competition.drawNote=restriction===2?'포트별 상대 수를 완화했습니다. 동일 협회 회피·타 협회 최대 2팀·전체 홈/원정 균형은 적용합니다.':'제한된 참가 풀로 포트·타 협회 최대 2팀 조건을 완화했습니다. 동일 협회 회피·중복 상대 금지·전체 홈/원정 균형은 적용합니다.';}if(!edges)throw Error('대륙 대회 추첨 조건을 만족하지 못했습니다: '+seed);
  rounds.push(edges);for(const [a,b]of edges){played.add(key(a,b));record(a,b);}
 }
 const rest=rounds.slice(fixed.length?1:0).flat(),slots=ids.flatMap(id=>Array.from({length:matches/2-fixed.filter(f=>f.h===id).length},()=>id));
 const assignments=new Map<number,number>();
 const assign=(edge:number,seen:Set<number>):boolean=>{for(let slot=0;slot<slots.length;slot++){if(seen.has(slot)||!rest[edge].includes(slots[slot]))continue;seen.add(slot);const prior=assignments.get(slot);if(prior===undefined||assign(prior,seen)){assignments.set(slot,edge);return true;}}return false;};
 for(let i=0;i<rest.length;i++)if(!assign(i,new Set()))throw Error('홈·원정 균형 배정 실패');
 const homes=new Map([...assignments].map(([slot,edge])=>[edge,slots[slot]]));let cursor=0;
 return rounds.map((row,i)=>row.map(([x,y],j)=>{if(i===0&&fixed.length)return {h:x,a:y,hg:null,ag:null,date:fixed[j].date,scheduleSource:'real' as const};const h=homes.get(cursor++)!;return {h,a:h===x?y:x,hg:null,ag:null};}));
}
function grouped(g:Game,c:Competition,ids:string[],count:number){
 const ranked=c.category==='club'?orderByCoefficient(g,ids,c.season):ids,groups=Array.from({length:count},()=>[] as string[]);
 const conf=(id:string)=>nationConfederation(id.slice(3));
 const valid=(id:string,group:string[])=>c.category==='club'?!group.some(x=>associationOf(g.teams.find(t=>t.id===x))===associationOf(g.teams.find(t=>t.id===id))):c.id==='wfa.world'?group.filter(x=>conf(x)===conf(id)).length<(conf(id)==='EUFC'?2:1):true;
 for(let pot=0;pot<Math.ceil(ids.length/count);pot++){const entries=ranked.slice(pot*count,(pot+1)*count);let visits=0;const place=(i:number,free:number[]):boolean=>{if(i===entries.length)return true;if(++visits>6000)return false;for(const index of shuffled(free,c.id+c.season+pot+entries[i]))if(valid(entries[i],groups[index])){groups[index].push(entries[i]);if(place(i+1,free.filter(n=>n!==index)))return true;groups[index].pop();}return false;};if(!place(0,groups.map((_,i)=>i))){c.drawNote='포트별 분산을 적용하며, 참가 풀에서 충돌하는 협회·대륙 회피 조건은 완화했습니다.';entries.forEach((id,i)=>groups[i].push(id));}}
 return groups;
}
function initial(g:Game,r:CupRule,year:number,qualified?:string[]):Competition|undefined{
 if(!qualified&&r.id==='nafc.nations_cup')return ensureGoldCup(g,r,year,initial);
 if(!qualified&&r.national&&!r.skipQualification&&(r.qualificationRequired||year>=2028))return startNationalQualification(g,r,year);
 let ids=qualified||cupEntries(g,r,year);
 if(!qualified&&!r.national&&!r.local&&r.id!=='nafc.masters'&&year>2026&&r.conf!=='WORLD'){
  const taken=new Set(Object.values(g.world!.competitions).filter(c=>c.category==='club'&&c.season===year&&!domesticRule(c.id)&&(cupRule(c.qualification?.target||c.id)?.conf===r.conf)&&c.id!==r.id).flatMap(c=>c.teams));
  const pool=g.teams.filter(t=>t.id!=='FREE'&&t.id!=='INT-POOL'&&!t.id.startsWith('NT:')&&!t.league.endsWith('.2')&&(!t.inactive||t.league==='external')&&clubConfederation(t)===r.conf&&!taken.has(t.id)).map(t=>t.id);
  const candidates=accessCandidates(g,r,year,pool);
  if(r.conf==='ASFC'){
   const needWest=r.id==='asfc.challenge'?12:r.size/2,needEast=r.size-needWest;
   const west=accessCandidates(g,r,year,pool.filter(id=>!isEast(g,id))).slice(0,needWest+4),east=accessCandidates(g,r,year,pool.filter(id=>isEast(g,id))).slice(0,needEast+4);
   if(west.length<needWest||east.length<needEast)return undefined;
   if(west.length>needWest||east.length>needEast){startClubQualification(g,r,year,west,'west');return startClubQualification(g,r,year,east,'east');}
   ids=[...west,...east];
  }else if(candidates.length>r.size)return startClubQualification(g,r,year,candidates);
  else if(candidates.length===r.size)ids=candidates;else return undefined;
 }
 if(ids.length!==r.size){if(r.id==='nafc.masters'&&year>2026){const c:Competition={id:r.id,league:r.id,name:r.name,season:year,start:`${year}-${r.start}`,end:`${year}-${r.finish}`,renewal:`${year+1}-01-01`,format:r.kind,phase:'qualification-wait',teams:[],groups:[],seeds:[],regularRounds:0,tableFrom:0,complete:false,champion:null,promoted:[],relegated:[],promotionDone:true,category:'club'};g.world!.competitions[r.id]=c;g.schedules[r.id]=[];return c;}return undefined;}
 if(r.id==='affc.nations_cup'&&year===2027)r={...r,start:'06-19',finish:'07-17',yearCycle:1};const endYear=r.finish<r.start?year+1:year,c:Competition={id:r.id,league:r.id,name:r.name,season:year,start:`${year}-${r.start}`,end:`${endYear}-${r.finish}`,renewal:r.national?`${endYear+1}-01-01`:`${year+(r.yearCycle||1)}-${r.id.startsWith('eufc.')||r.conf==='ASFC'||r.conf==='AFFC'?'07-01':'01-01'}`,format:r.kind,phase:'groups',teams:ids,groups:[],seeds:[],regularRounds:0,tableFrom:0,complete:false,champion:null,promoted:[],relegated:[],promotionDone:true,category:r.national?'national':'club'};
 g.world!.competitions[c.id]=c;g.schedules[c.id]=[];
 if(r.kind==='knockout'){c.seeds=ids.slice(0,5);knockout(g,c,pairs(ids.slice(5)),'round32',2);return c;}
 if(r.kind==='pro'){const rounds=schedule(ids);put(g,c,rounds,'regular',rounds.map((_,i)=>add(c.start,i*7)),true);c.regularRounds=rounds.length;return c;}
 let rounds:Fixture[][]=[];
 if(r.kind==='league'||r.kind==='regional'){
  c.groups=r.kind==='regional'?[ids.filter(id=>!isEast(g,id)),ids.filter(id=>isEast(g,id))]:[];
  if(c.groups.length)for(const group of c.groups){const rs=leagueRounds(g,group,r.matches,c.id+year);rs.forEach((row,i)=>(rounds[i]||=[]).push(...row));}else rounds=leagueRounds(g,ids,r.matches,c.id+year);
  // Graph fixtures are packed into dates; a club may never play twice on one date.
  const dates=r.id==='eufc.masters'?['09-08','10-13','10-20','11-03','11-24','12-08','01-19','01-27']:r.id==='eufc.continental'?['09-16','10-15','10-22','11-05','11-26','12-10','01-21','01-28']:r.id==='eufc.frontier'?['10-15','10-22','11-05','11-26','12-10','12-17']:['09-15','10-13','10-27','11-03','11-24','12-01','02-09','02-16'];
  // Extra graph colours fall on adjacent dates, preserving competition windows.
  put(g,c,rounds,'league',rounds.map((_,i)=>{const md=dates[Math.min(dates.length-1,Math.floor(i*dates.length/rounds.length))];return add(`${md<r.start?year+1:year}-${md}`,i%Math.ceil(rounds.length/dates.length));}),true);
 }else{
  if(r.conf==='ASFC'&&!r.national){const west=ids.filter(id=>!isEast(g,id)),east=ids.filter(id=>isEast(g,id));c.groups=[...grouped(g,c,west,west.length/4),...grouped(g,c,east,east.length/4)];}else c.groups=r.id==='asian.games'?ASIAN_GAMES_GROUPS.map(gr=>[...gr]):grouped(g,c,ids,ids.length/(r.groupSize||4));
  for(const [i,group]of c.groups.entries()){let rs=schedule(group);if(r.matches<=group.length-1)rs=rs.slice(0,rs.length/2);if(group.length===5&&r.matches===4){const oriented=orientEdges(rs.flat().map(f=>[f.h,f.a]));let ix=0;rs=rs.map(row=>row.map(f=>{const [h,a]=oriented[ix++];return {...f,h,a};}));}rs.forEach((row,j)=>(rounds[j]||=[]).push(...row.map(f=>({...f,group:String(i)}))));}
  const actual=year===2026&&!r.national?seasonData.current[r.id]?.fixtures.filter(f=>f.round==='group-stage'&&ids.includes(f.h)&&ids.includes(f.a))||[]:[];
  if(actual.length===ids.length*r.matches/2){
   const remaining=new Set(ids),groups:string[][]=[];while(remaining.size){const group=new Set([[...remaining][0]]);for(let i=0;i<4;i++)for(const f of actual)if(group.has(f.h)||group.has(f.a)){group.add(f.h);group.add(f.a);}const list=[...group];list.forEach(id=>remaining.delete(id));groups.push(list);}
   if(groups.every(x=>x.length===4)){c.groups=groups;rounds=actual.map(f=>[{h:f.h,a:f.a,hg:null,ag:null,date:f.date,group:String(groups.findIndex(ids=>ids.includes(f.h))),scheduleSource:'real' as const}]);}
  }
  const span=['asian.games','americas.games','wfa.globalGames'].includes(r.id)?6:['nafc.central','nafc.caribbean'].includes(r.id)?42:r.national||r.id==='wfa.club_world'||r.id==='ocfc.champions'?10:r.id==='asfc.challenge'?6:56;
  put(g,c,rounds,'groups',rounds.map((_,i)=>add(c.start,Math.round(i*span/Math.max(1,rounds.length-1)))),true);
 }
 c.regularRounds=rounds.length;return c;
}
export function ensureCups(game:Game,target=game.day):Game{
 if(!game.world)return game;const fresh=!Object.values(game.world.competitions).some(c=>c.category);let g=ensureNationsLeagues(ensurePolicy(ensureCupTeams(game)),target),year=Number(target.slice(0,4));g={...g,teams:[...g.teams],players:[...g.players]};ensureSeasonTeams(g,CUP_RULES.filter(r=>!r.national&&seasonData.current[r.id]?.teams.length===r.size).flatMap(r=>seasonData.current[r.id].teams));
 if(fresh&&!g.contentPacks?.includes(COMPETITION_REVISION))g={...g,contentPacks:[...(g.contentPacks||[]),COMPETITION_REVISION]};
 for(const r of CUP_RULES){if(r.last&&year>r.last&&!g.world!.competitions[r.id])continue;let c:Competition|undefined=g.world!.competitions[r.id];if(c&&c.complete&&c.renewal<=target){g.world!.archive.push({competition:c.id,name:c.name,year:c.season,champion:c.champion,ranking:c.id==='nafc.central'?[...new Set([c.champion!,...(c.incoming||[]),...g.schedules[c.id].flat().filter(f=>f.phase==='entry-playin'&&f.decider).map(f=>f.winner!)])]:c.id==='nafc.caribbean'?regionalTopThree(g,c):competitionTable(g,c.id).map(x=>x.team.id),promoted:[],relegated:[]});delete g.world!.competitions[r.id];c=undefined;}
 if(c){if(c.id==='nafc.nations_cup'&&c.phase==='qualification-wait')ensureGoldCup(g,r,c.season,initial);continue;}if(r.last&&year>r.last)continue;let season=year;if(r.yearCycle){if(r.national&&year>=2026){season=(r.first||2026)+Math.max(0,Math.ceil((year-(r.first||2026))/r.yearCycle))*r.yearCycle;if(season>year+(r.start<'04-01'?3:2))continue;}else if(year<(r.first||2026)||(year-(r.first||2026))%r.yearCycle!==0)continue;}else if(r.finish<r.start&&target.slice(5)<'07-01')season=year-1;if(season<2026)season=2026;
 if(g.world!.archive.some(a=>a.competition===r.id&&a.year===season))continue;initial(g,r,season);
 }
 for(const r of PLANNED_NATIONS)if(!g.world!.competitions[r.id]){g.world!.competitions[r.id]={id:r.id,league:r.id,name:r.name,season:year,start:`${year}-01-01`,end:`${year}-12-31`,renewal:'9999-12-31',format:'announced',phase:'announced',teams:[],groups:[],seeds:[],regularRounds:0,tableFrom:0,complete:true,champion:null,promoted:[],relegated:[],promotionDone:true,category:'national',drawNote:'창설 예정 대회입니다. 참가국·대회 방식·개최일이 정해지면 경기 일정에 반영합니다.'};g.schedules[r.id]=[];}
 return ensureTournamentLists(ensureDomesticCups(addFriendlies(g,year),target),target);
}
function winners(g:Game,c:Competition){return g.schedules[c.id].flat().filter(f=>f.phase===c.phase&&f.decider).map(f=>f.winner||(f.pens?(f.pens[0]>f.pens[1]?f.h:f.a):f.hg!>f.ag!?f.h:f.a));}
function rankedGroup(g:Game,c:Competition,ids:string[]){return competitionTable(g,c.id).filter(r=>ids.includes(r.team.id));}
export function advanceCup(g:Game,c:Competition):Game{
 if(c.complete)return g;
 if(c.format==='gold-qualification'||c.id==='nafc.nations_cup'&&c.phase==='qualification-wait'){ensureGoldCup(g,cupRule('nafc.nations_cup')!,c.season,initial);return g;}
 if(c.qualification)return advanceQualification(g,c,initial);if(c.phase==='qualification-wait'){if(c.id==='nafc.masters')initial(g,cupRule(c.id)!,c.season);return g;}
 if(domesticRule(c.id))return advanceDomesticCup(g,c);if(isNationsLeague(c.id))return advanceNationsLeague(g,c);if(!c.category||c.complete||g.schedules[c.id].flat().some(f=>f.hg===null))return g;const r=cupRule(c.id);if(!r){c.complete=true;return g;}const rows=competitionTable(g,c.id),rank=rows.map(x=>x.team.id);
 if(c.format==='pro')return advanceProLeague(g,c);
 if(c.phase==='league'){
  if(r.kind==='regional'){const seeds=c.groups.map(ids=>rank.filter(id=>ids.includes(id)).slice(0,8));knockout(g,c,seeds.flatMap(pairs),'round16',2);}
  else {c.seeds=rank.slice(0,8);knockout(g,c,pairs(rank.slice(8,24)),'playoff',2);}return g;
 }
 if(c.phase==='groups'){
  const table=c.groups.map(ids=>rankedGroup(g,c,ids));let ids=table.flatMap(t=>t.slice(0,2).map(r=>r.team.id));
  if(r.third){const third=table.map(t=>t[2]).sort((a,b)=>b.points-a.points||(b.gf-b.ga)-(a.gf-a.ga)||b.gf-a.gf||a.team.id.localeCompare(b.team.id)).slice(0,r.third).map(x=>x.team.id);ids.push(...third);}
  if(c.id==='asfc.challenge'){const west=table.slice(0,3),best=west.map(t=>t[1]).sort((a,b)=>b.points-a.points||(b.gf-b.ga)-(a.gf-a.ga))[0];ids=[...west.map(t=>t[0].team.id),best.team.id,...table.slice(3).flatMap(t=>t.slice(0,2).map(r=>r.team.id))];}
  if(c.id==='safc.sea'){const cl=g.world!.competitions['safc.sun'];if(!cl||g.schedules[cl.id].flat().some(f=>f.phase==='groups'&&f.hg===null))return g;c.seeds=table.map(t=>t[0].team.id);const thirds=cl.groups.map(ids=>rankedGroup(g,cl,ids)[2].team.id);knockout(g,c,table.map((t,i)=>[t[1].team.id,thirds[i]]),'playoff',2);c.teams=[...new Set([...c.teams,...thirds])];return g;}
  const phase=ids.length===32?'round32':ids.length===16?'round16':ids.length===8?'quarter':'semi';let matchups=pairs(ids);if(!r.third&&c.id!=='asfc.challenge'){const winners=table.map(t=>t[0].team.id),runners=table.map(t=>t[1].team.id);matchups=winners.map((id,i)=>[id,runners[(i+1)%runners.length]]);}
  if(c.id==='asfc.masters_two')matchups=[false,true].flatMap(east=>{const regional=table.filter(t=>isEast(g,t[0].team.id)===east);return regional.map((t,i)=>[t[0].team.id,regional[(i+1)%regional.length][1].team.id]);});
  knockout(g,c,matchups,phase);return g;
 }
 if(c.phase==='playoff'){const win=winners(g,c);knockout(g,c,c.seeds.map((id,i)=>[id,win[win.length-1-i]]),'round16',2);return g;}
 if(c.phase==='round32'&&r.kind==='knockout'){knockout(g,c,pairs([...c.seeds,...winners(g,c)]),'round16',2);return g;}
 if(c.phase==='final'){
  c.champion=winners(g,c)[0];c.complete=true;g=trophy(g,c.champion,c.id,c.name,c.season);if(c.category==='club'&&c.champion===g.teamId){recordCash(g,10000000,'prize',c.name,false);g={...g,balance:g.balance+10000000,budget:g.budget+5000000};}return g;
 }
 if(c.id==='nafc.central'&&c.phase==='quarter'){const win=winners(g,c),losers=g.schedules[c.id].flat().filter(f=>f.phase==='quarter'&&f.decider).map(f=>f.winner===f.h?f.a:f.h);c.incoming=win;put(g,c,[0,1].map(leg=>pairs(losers).map(([h,a],i)=>({h:leg?a:h,a:leg?h:a,hg:null,ag:null,tie:`${c.id}:${c.season}:entry:${i}`,leg:leg+1,...(leg?{decider:'extra' as const}:{})}))), 'entry-playin',[`${c.season}-10-20`,`${c.season}-10-27`],false);knockout(g,c,pairs(win),'semi',2);return g;}
 const win=winners(g,c),next=win.length===16?'round16':win.length===8?'quarter':win.length===4?'semi':'final';let matchups=pairs(win);
 if(c.id==='asfc.masters_two'&&next!=='final')matchups=[...pairs(win.filter(id=>!isEast(g,id))),...pairs(win.filter(id=>isEast(g,id)))];
 if(c.id==='asfc.masters_elite'&&next==='quarter'){const east=win.filter(id=>isEast(g,id)),west=win.filter(id=>!isEast(g,id));matchups=west.map((id,i)=>[id,east[i]]);}
 if(next==='final'&&r.thirdPlace){const losers=g.schedules[c.id].flat().filter(f=>f.phase==='semi'&&f.decider).map(f=>f.winner===f.h?f.a:f.h);const legs=c.id==='nafc.caribbean'?2:1;put(g,c,Array.from({length:legs},(_,leg)=>[{h:leg?losers[1]:losers[0],a:leg?losers[0]:losers[1],hg:null,ag:null,tie:`${c.id}:${c.season}:third`,leg:leg+1,...(leg===legs-1?{decider:'extra' as const}:{}),neutral:legs===1}]),'third-place',legs===2?[`${c.season}-12-01`,c.end]:[c.id==='asian.games'||c.id==='americas.games'?c.end:add(c.end,-1)],false);}
 knockout(g,c,matchups,next);return g;
}
function addFriendlies(g:Game,year:number){const id='international.friendlies',old=g.world!.competitions[id];if(old?.season===year)return g;if(old&&g.schedules[id]?.flat().some(f=>f.hg===null&&f.date!<=g.day))return g;
 const ids=g.teams.filter(t=>t.id.startsWith('NT:')).map(t=>t.id),c:Competition={id,league:id,name:'국제 친선 경기',season:year,start:`${year}-03-24`,end:`${year}-11-17`,renewal:`${year+1}-01-01`,format:'friendly',phase:'friendly',teams:ids,groups:[],seeds:[],regularRounds:8,tableFrom:0,complete:false,champion:null,promoted:[],relegated:[],promotionDone:true,category:'national'};g.world!.competitions[id]=c;g.schedules[id]=[];
 const dates=['03-24','03-28','09-24','09-28','10-02','10-06','11-13','11-17'].map(d=>year+'-'+d);
 // National friendlies cannot clash with another match inside a two-day window.
 const busy=new Map<string,Set<string>>();
 for(const rounds of Object.values(g.schedules))for(const round of rounds)for(const fixture of round){
  if(!fixture.date||!fixture.h.startsWith('NT:')&&!fixture.a.startsWith('NT:'))continue;
  let teams=busy.get(fixture.date);
  if(!teams){teams=new Set();busy.set(fixture.date,teams);}
  teams.add(fixture.h);teams.add(fixture.a);
 }
 const rounds=schedule(shuffled(ids,String(year))).slice(0,dates.length);
 put(g,c,rounds.map((round,i)=>{
  const blocked=new Set<string>();
  for(let offset=-2;offset<=2;offset++)for(const team of busy.get(add(dates[i],offset))||[])blocked.add(team);
  return round.filter(f=>!blocked.has(f.h)&&!blocked.has(f.a));
 }),'friendly',dates,false);
 return g;
}
export function syncNationalCalendar(g:Game):Game{const n=g.career?.national;if(!n||n.match)return g;const fs=Object.values(g.schedules).flat(2).filter(f=>f.hg===null&&(f.h==='NT:'+n.country||f.a==='NT:'+n.country)).sort((a,b)=>a.date!.localeCompare(b.date!)).slice(0,30);if(!fs.length)return g;let squad=n.squad;try{validateNationalRoster(g,squad,fs[0].competition);}catch{squad=nationalRoster(g,n.country,fs[0].competition,n.squad);}const tactics=squad===n.squad?n.tactics:{...n.tactics,lineup:autoXI(g.players.filter(p=>squad.includes(p.id)),n.tactics.formation,tacticRoles(n.tactics))};return {...g,career:{...g.career!,national:{...n,squad,tactics,index:0,fixtures:fs.map((f,i)=>({id:f.id!,date:f.date,home:f.h.slice(3),away:f.a.slice(3),hg:f.hg,ag:f.ag,round:i,year:Number(f.date!.slice(0,4)),competition:f.competition,phase:f.phase,decider:f.decider}))}}};}

function regionalTopThree(g:Game,c:Competition){const finals=g.schedules[c.id].flat().filter(f=>f.decider),final=finals.find(f=>f.phase==='final'),third=finals.find(f=>f.phase==='third-place');return [c.champion,final&&(final.winner===final.h?final.a:final.h),third?.winner].filter((id):id is string=>!!id);}
function championsCupEntries(g:Game,year:number){
 if(['nafc.central','nafc.caribbean','nafc.interleague','usa.1','mex.1'].some(id=>{const c=g.world!.competitions[id];return c?.season===year-1&&!c.complete;}))return [];
 const prior=(id:string)=>{const c=g.world!.competitions[id];if(c?.season===year-1&&c.complete)return c.id==='nafc.central'?[...new Set([c.champion!,...(c.incoming||[]),...g.schedules[id].flat().filter(f=>f.phase==='entry-playin'&&f.decider).map(f=>f.winner!)])]:c.id==='nafc.caribbean'?regionalTopThree(g,c):[c.champion!,...competitionTable(g,id).map(r=>r.team.id)];return [...g.world!.archive].reverse().find(a=>a.competition===id&&a.year===year-1)?.ranking||[];};
 const champion=(id:string)=>{const c=g.world!.competitions[id];return c?.season===year-1&&c.complete?c.champion:[...g.world!.archive].reverse().find(a=>a.competition===id&&a.year===year-1)?.champion;};
 const central=prior('nafc.central').slice(0,6),caribbean=prior('nafc.caribbean').slice(0,3),leagues=prior('nafc.interleague').slice(0,3);
 const ranked=rankClubs(g,'NAFC'),by=(country:string)=>ranked.filter(id=>prefix(g.teams.find(t=>t.id===id)!)===country);
 const unique=(ids:(string|null|undefined)[])=>[...new Set(ids.filter((id):id is string=>!!id))];
 const seeds=unique([champion('mex.1'),champion('usa.1'),champion('nafc.interleague'),champion('nafc.central'),champion('nafc.caribbean')]);
 const pool=unique([...seeds,...central,...caribbean,...leagues,champion('can.cup'),champion('usa.cup'),...by('mex').slice(0,6),...by('usa').slice(0,10),...ranked]);
 return pool.slice(0,27);
}
function advanceProLeague(g:Game,c:Competition):Game{
 if(c.phase==='regular'){const ids=competitionTable(g,c.id).map(r=>r.team.id);c.groups=[ids.slice(0,4),ids.slice(4)];const rounds:Fixture[][]=[];c.groups.forEach((group,index)=>schedule(group).slice(0,3).forEach((row,i)=>(rounds[i]||=[]).push(...row.map(f=>({...f,group:String(index)})))));put(g,c,rounds,'split',[`${c.season}-04-25`,`${c.season}-05-02`,`${c.season}-05-09`],true);return g;}
 if(c.phase==='split'){const top=rankedGroup(g,c,c.groups[0]),bottom=rankedGroup(g,c,c.groups[1]);c.seeds=top.slice(0,3).map(r=>r.team.id);put(g,c,[[{h:top[3].team.id,a:bottom[0].team.id,hg:null,ag:null,decider:'extra',neutral:true}]],'pro-playoff',[`${c.season}-05-13`],false);return g;}
 if(c.phase==='pro-playoff'){knockout(g,c,[[c.seeds[0],winners(g,c)[0]],[c.seeds[1],c.seeds[2]]],'semi',1);return g;}
 if(c.phase==='semi'){knockout(g,c,[winners(g,c)],'final',1);return g;}
 if(c.phase==='final'){c.champion=winners(g,c)[0];c.complete=true;return trophy(g,c.champion,c.id,c.name,c.season);}return g;
}
