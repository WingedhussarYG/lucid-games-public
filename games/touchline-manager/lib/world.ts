import {recordCash} from './accounting';
import {recordPromiseMatch} from './playing-promises';
import {eventPool} from './national-eligibility';
import {prepareNationalMatchSquad} from './match-squads';
import {healthExposure,mirrorHealth} from './health-adapter';
import {commitFootballHealth} from './football-health';
import {financialEntry} from './financial-fairplay';
import {teamEffects} from './tactical-roles';
import {collectCoefficients} from './competition-policy';
import {ensureTournamentLists,needsTournamentList,tournamentPlayers} from './tournament-registration';
import {ensureCups,advanceCup,syncNationalCalendar} from './cups';
import {abilityFor} from './player-abilities';
import {canonicalPosition} from './formations';
import {appearanceCondition,matchMinutes,recoverCondition,clubUnavailable} from './player-development';
import {ARGENTINA_POINTS} from './argentina';
import {settleFinance} from './transfers';
import {schedule,hash,reputation,autoXI,advanceDays,notify,teamName,leagueName,type Game,type Fixture,type Database,type Team,type Player} from './game';
import {afdSchedule,initialAfd,advanceAfd,afdConference,sortAfdRows,shootout} from './afd';
import {ruleFor} from './competition-rules';
import {recordResult,trophy,syncManagers} from './records';
import type {Competition,World,Background} from './world-types';
import seedsJson from './competition-seeds.json';
import {seasonData} from './season-history';
const SEEDS=seedsJson as Record<string,{id:string;league:string;name:string;start:string;end:string;renewal:string;format:string;teams:string[];groups:string[][]}>;
const addDays=(d:string,n:number)=>new Date(Date.parse(d)+n*86400000).toISOString().slice(0,10);
const shift=(d:string,n:number)=>String(Number(d.slice(0,4))+n)+d.slice(4);
const f=(h:string,a:string):Fixture=>({h,a,hg:null,ag:null});
const single=(ids:string[])=>{const r=schedule(ids),n=ids.length%2?ids.length:ids.length+1;return r.slice(0,r.length/2).map(row=>row.map(x=>(ids.indexOf(x.a)-ids.indexOf(x.h)+n)%n<=Math.floor(n/2)?x:f(x.a,x.h)));};
function merge(a:Fixture[][],b:Fixture[][]){return Array.from({length:Math.max(a.length,b.length)},(_,i)=>[...(a[i]||[]),...(b[i]||[])]);}
function cross(a:string[],b:string[]){return Array.from({length:b.length},(_,r)=>a.map((x,i)=>r%2?f(b[(i+r)%b.length],x):f(x,b[(i+r)%b.length])));}
function pack(fixtures:Fixture[]){const rounds:Fixture[][]=[];for(const x of fixtures){let i=rounds.findIndex(r=>r.every(y=>![x.h,x.a].some(t=>y.h===t||y.a===t)));if(i<0)i=rounds.length;(rounds[i]||= []).push(x);}return rounds;}
function blocked(day:string,id:string){const md=day.slice(5),y=Number(day.slice(0,4));if(id.startsWith('bra.camp.'))return false;if(y===2026&&md>='05-25'&&md<='07-19')return true;if((md>='09-21'&&md<='10-06')||(md>='11-09'&&md<='11-17')||(md>='03-22'&&md<='03-30'))return true;if(id.startsWith('ger.')&& (md>='12-21'||md<='01-08'))return true;if(id==='jpn.1'&&(md>='12-13'||md<='02-12'))return true;return false;}
function stamp(c:Competition,rounds:Fixture[][],phase:string,counts=true,start=c.start,end=c.end,offset=0){const dates:string[]=[];for(let d=start;d<=end;d=addDays(d,1))if(!blocked(d,c.id))dates.push(d);return rounds.map((r,i)=>r.map((x,j)=>({...x,id:`${c.id}:${c.season}:${phase}:${offset+i}:${j}`,competition:c.id,date:dates[Math.round(i*Math.max(0,dates.length-1)/Math.max(1,rounds.length-1))]||addDays(start,i*3),phase,counts})));}
function makeCompetition(id:string,ids:string[],year:number):Competition{const s=SEEDS[id]||{id,league:id,name:id,start:'2026-08-15',end:'2027-05-15',renewal:'2027-07-01',format:'double',teams:ids,groups:[]};const c:Competition={id,league:s.league,name:s.name,season:year,start:shift(s.start,year-2026),end:shift(s.end,year-2026),renewal:shift(s.renewal,year-2026),format:s.format,teams:ids,groups:[],seeds:[],regularRounds:0,tableFrom:0,phase:'regular',complete:false,champion:null,promoted:[],relegated:[],promotionDone:false};if(id==='egy.1'&&year>2026){c.format='double';c.end=`${year+1}-05-30`;}if(id==='usa.1'&&year===2027){c.format='sprint';c.special='sprint';c.start='2027-02-20';c.end='2027-04-17';c.renewal='2027-07-01';}if(id==='usa.1'&&year>2027){c.start=`${year}-07-17`;c.end=`${year+1}-04-30`;c.renewal=`${year+1}-07-01`;}if(id==='arg.1'||id==='mex.1')c.special='apertura';return c;}
function regular(g:Game,c:Competition):Fixture[][]{let ids=c.teams;const n=ids.length;let r:Fixture[][];
// Preserve the round-robin structure while anchoring the opening round to the published draw.
const opening:typeof seasonData.current[string]['fixtures']=[];
if(c.season===2026&&n%2===0&&['double','split','australia'].includes(c.format)){
 const source=(seasonData.current[c.id]?.fixtures||[]).filter(f=>ids.includes(f.h)&&ids.includes(f.a));const used=new Set<string>();
 for(const f of source){if(Date.parse(f.date)-Date.parse(source[0].date)>7*86400000)break;if(!used.has(f.h)&&!used.has(f.a)){opening.push(f);used.add(f.h);used.add(f.a);}}
 if(opening.length===n/2){const ordered=new Array<string>(n);opening.forEach((f,i)=>{ordered[i]=i%2?f.a:f.h;ordered[n-1-i]=i%2?f.h:f.a;});ids=ordered;c.start=opening[0].date;}else opening.length=0;
}
if(c.format==='afd')r=afdSchedule(ids.map(id=>g.teams.find(t=>t.id===id)!),schedule);
else if(c.format==='sprint'){c.groups=['east','west'].map(x=>ids.filter(id=>afdConference(g.teams.find(t=>t.id===id)!)===x));r=merge(single(c.groups[0]),single(c.groups[1]));}
else if(c.format==='split'){const two=schedule(ids);r=c.id==='kor.1'&&n===14?two:[...two,...single(ids)];}
else if(c.format==='egypt'||c.format==='mexico'||c.format==='baiano')r=single(ids);
else if(c.format==='argentina'){const known=SEEDS[c.id]?.groups||[];const a=known[0]?.filter(id=>ids.includes(id))||[];for(const id of ids)if(!a.includes(id)&&!known[1]?.includes(id)&&a.length<15)a.push(id);for(const id of ids)if(a.length<15&&!a.includes(id))a.push(id);c.groups=[a.slice(0,15),ids.filter(id=>!a.includes(id))];r=merge(single(c.groups[0]),single(c.groups[1]));r.push(...[0,1].map(o=>c.groups[0].map((id,i)=>o?f(c.groups[1][(i+1)%15],id):f(id,c.groups[1][i]))));}
else if(c.format==='australia'){r=schedule(ids);if(c.id==='aus.1'){// Four extra matches per club, two home and two away.
const extra:Fixture[]=[];for(let i=0;i<n;i++){extra.push(f(ids[i],ids[(i+1)%n]),f(ids[i],ids[(i+2)%n]));}r.push(...pack(extra));}}
else if(c.id.startsWith('bra.camp.')){const gs=SEEDS[c.id]?.groups||[];if(c.format==='paulista'){c.groups=Array.from({length:4},(_,i)=>ids.slice(i*4,i*4+4));r=c.groups.map(single).reduce(merge,[]);for(const [pairs,count]of [[[[0,1],[2,3]],2],[[[0,2],[1,3]],2],[[[0,3],[1,2]],1]] as [number[][],number][]){for(let k=0;k<count;k++)r.push(pairs.flatMap(([a,b])=>c.groups[a].map((id,i)=>f(id,c.groups[b][(i+k)%4]))));}const edges=r.flat(),unused=new Set(edges.map((_,i)=>i)),directions=new Map<number,[string,string]>();while(unused.size){let at=edges[[...unused][0]].h;for(;;){const i=[...unused].find(i=>edges[i].h===at||edges[i].a===at);if(i===undefined)break;const next=edges[i].h===at?edges[i].a:edges[i].h;directions.set(i,[at,next]);unused.delete(i);at=next;}}let cursor=0;r=r.map(row=>row.map(()=>{const [h,a]=directions.get(cursor++)!;return f(h,a);}));}

else if(c.format==='mineiro'){c.groups=gs.length?gs: [ids.slice(0,4),ids.slice(4,8),ids.slice(8)];r=pack(c.groups.flatMap((a,i)=>c.groups.slice(i+1).flatMap(b=>cross(a,b).flat())));}
else{c.groups=gs.length?gs:[ids.slice(0,n/2),ids.slice(n/2)];r=cross(c.groups[0],c.groups[1]);}}
else r=schedule(ids);c.regularRounds=r.length;const result=stamp(c,r,'regular',true,c.start,c.end,c.tableFrom);if(opening.length)result[0]=result[0].map((f,i)=>({...f,date:opening[i].date,scheduleSource:'real'}));return result;}
function toPlayer(raw:Background['players'][number],t:Team):Player{const h=hash(raw.id),rating=Math.max(43,Math.min(85,reputation(t)-13+h%12));return {...raw,...abilityFor(raw,t),fitness:100,sharpness:80,morale:80,value:Math.max(100000,Math.round((rating-38)**3*300/100000)*100000),wage:Math.max(1000,(rating-45)*500),goals:0,apps:0,injury:0,xp:0};}
function materialize(g:Game,entry:Background,parent:string):Game{let teams=g.teams,players=g.players;if(!teams.some(t=>t.id===entry.team.id))teams=[...teams,{...entry.team,league:parent,inactive:true}];const seen=new Set([...players.map(p=>p.id),...(g.lifecycle?.retired||[]).map(p=>p.id)]);const ps=entry.players.filter(p=>!seen.has(p.id)).map(p=>toPlayer(p,entry.team));return {...g,teams,players:[...players,...ps]};}
// A promotion pool entry is read only for its team: the players stay in g.players. Copies of every player of every relegated
// club were stored here as well (about 2 MB after three seasons) and validated on every load.
function compactPools(pools:Record<string,Background[]>){return Object.fromEntries(Object.entries(pools).map(([id,rows])=>[id,rows.map(row=>row.players.length?{...row,players:[]}:row)]));}
/** Drop the player copies from saves made before the pools kept only teams. */
export function compactWorldPools(g:Game):Game{return g.world&&Object.values(g.world.pools).some(rows=>rows.some(row=>row.players.length))?{...g,world:{...g.world,pools:compactPools(g.world.pools)}}:g;}
export function createWorld(g:Game,db:Database):Game{let world:World={version:1,competitions:{},pools:compactPools(structuredClone(db.background||{})),archive:[],averages:{}};if(g.year===2026)for(const [id,[a,b]]of Object.entries(ARGENTINA_POINTS))world.averages[id]=[...(a===null?[]:[{year:2024,points:a,played:41}]),{year:2025,points:b,played:32}];g={...g,world,afd:initialAfd(),schedules:{},records:g.records||{since:g.day,teams:{},managers:[]}};for(const [parent,entries]of Object.entries(db.background||{}))for(const e of entries)g=materialize(g,e,parent);for(const state of db.stateLeagues||[])for(const t of state.teams)g=materialize(g,{team:t,players:db.rosters[t.id]||[]},'bra.1');
for(const l of g.leagues.filter(l=>!l.hidden)){const c=makeCompetition(l.id,l.teams.map(t=>t.id),g.year);world.competitions[c.id]=c;g.schedules[c.id]=regular(g,c);}for(const state of db.stateLeagues||[]){const c=makeCompetition(state.id,state.teams.map(t=>t.id),g.year);world.competitions[c.id]=c;g.schedules[c.id]=regular(g,c);}const own=Object.values(g.schedules).flat(2).filter(x=>x.h===g.teamId||x.a===g.teamId).sort((a,b)=>a.date!.localeCompare(b.date!))[0];g={...g,day:own?addDays(own.date!,-14):g.day};if(g.day<'2026-01-01')g.day='2026-01-01';g.year=Number(g.day.slice(0,4));g=ensureCups(g);const first=worldFixtures(g).find(f=>f.h===g.teamId||f.a===g.teamId);if(first&&first.date!<g.day)g={...g,day:first.date!<'2026-01-15'?'2026-01-01':addDays(first.date!,-14)};g.year=Number(g.day.slice(0,4));g=syncManagers(g);return settleWorld(g,g.day);}
export function worldFixtures(g:Game){return Object.values(g.schedules).flat(2).sort((a,b)=>(a.date||'').localeCompare(b.date||'')||(a.id||'').localeCompare(b.id||''));}
export function worldNextFixture(g:Game){
 if(g.career?.clubJob===null||g.teamId.startsWith('NT:'))return undefined;
 // The next fixture needs a minimum, not a global sort on every match tick.
 let next:Fixture|undefined;
 for(const rounds of Object.values(g.schedules))for(const row of rounds)for(const f of row){
  if(f.hg!==null||f.h!==g.teamId&&f.a!==g.teamId)continue;
  if(!next||(f.date||'')<(next.date||'')||f.date===next.date&&(f.id||'')<(next.id||''))next=f;
 }
 return next;
}
export function competitionTable(g:Game,id:string,phase?:string){const c=g.world!.competitions[id];if(!c)return [];const rows=c.teams.map(id=>({team:g.teams.find(t=>t.id===id)!,played:0,w:0,d:0,l:0,gf:0,ga:0,points:0,form:[] as string[]})).filter(x=>x.team);const map=new Map(rows.map(r=>[r.team.id,r]));const fixtures=(g.schedules[id]||[]).slice(phase?0:c.tableFrom).flat().filter(f=>phase?f.phase===phase:f.counts!==false&&!f.stage);for(const f of fixtures){if(f.hg===null||f.ag===null)continue;for(const [id,x,y]of [[f.h,f.hg,f.ag],[f.a,f.ag,f.hg]]as const){const r=map.get(id);if(!r)continue;r.played++;r.gf+=x;r.ga+=y;r.w+=x>y?1:0;r.d+=x===y?1:0;r.l+=x<y?1:0;r.points+=f.competition==='nafc.interleague'&&x===y&&f.pens?(f.winner===r.team.id?2:1):x>y?3:x===y?1:0;r.form.push(x>y?'W':x<y?'L':'D');}}
if(id==='usa.1')return sortAfdRows(g,rows);const h2h=['esp','ita','por','tur','arg'].includes(id.split('.')[0])||['eufc.nations_cup','asfc.nations_cup','affc.nations_cup','safc.nations_cup','asfc.masters_two','asfc.challenge','affc.masters','affc.continental'].includes(id)||id.startsWith('eufc.nations.');const mini=(id:string,pts:number)=>{const tied=rows.filter(x=>x.points===pts).map(x=>x.team.id);let p=0,d=0;for(const f of fixtures)if(f.hg!==null&&f.ag!==null&&tied.includes(f.h)&&tied.includes(f.a)&&(f.h===id||f.a===id)){const a=(f.h===id?f.hg:f.ag)!,b=(f.h===id?f.ag:f.hg)!;p+=a>b?3:a===b?1:0;d+=a-b;}return [p,d];};rows.sort((a,b)=>{let tie=0;if(h2h&&a.points===b.points){const x=mini(a.team.id,a.points),y=mini(b.team.id,b.points);tie=y[0]-x[0]||y[1]-x[1];}return b.points-a.points||tie||(id==='bra.1'?b.w-a.w:0)||(id.startsWith('kor.')?b.gf-a.gf:0)||(b.gf-b.ga)-(a.gf-a.ga)||b.gf-a.gf||b.w-a.w||a.team.id.localeCompare(b.team.id);});if(c.phase==='split'||c.format==='egypt'&&c.groups.length)rows.sort((a,b)=>c.groups.findIndex(x=>x.includes(a.team.id))-c.groups.findIndex(x=>x.includes(b.team.id)));return rows;}
export function aggregateBefore(g:Game,f:Fixture){let h=0,a=0;if(f.tie&&f.leg===2)for(const x of(g.schedules[f.competition!]||[]).flat())if(x.tie===f.tie&&x.leg===1&&x.hg!==null){h+=x.h===f.h?x.hg:x.ag!;a+=x.h===f.a?x.hg:x.ag!;}return [h,a];}
export function decideFixture(g:Game,f:Fixture,rnd:()=>number):Fixture{if(!f.decider||f.hg===null)return f;const [h,a]=aggregateBefore(g,f);const d=f.hg+h-f.ag!-a;if(d)return {...f,winner:d>0?f.h:f.a};if(f.decider==='seed'||f.decider==='extra-seed')return {...f,winner:f.preferred||f.h};const pens=shootout(rnd);return {...f,pens,winner:pens[0]>pens[1]?f.h:f.a};}
export function finishWorldMinute(g:Game,m:NonNullable<Game['match']>,f:Fixture,rnd:()=>number){if(!f.decider||m.minute<90)return;const [h,a]=aggregateBefore(g,f),tied=m.hg+h===m.ag+a;const extra=f.decider==='extra'||f.decider==='extra-seed';if(m.minute===90&&tied&&extra){m.finished=false;m.events.unshift({minute:90,text:'합산 동률 · 연장전 시작',kind:'info'});return;}if(m.minute>90&&m.minute<120){m.finished=false;return;}if(m.finished&&tied&&!['seed','extra-seed'].includes(f.decider)){m.pens=shootout(rnd);m.events.unshift({minute:m.minute,text:`승부차기 ${m.pens[0]} : ${m.pens[1]}`,kind:'info'});}}
function winner(g:Game,f:Fixture){return f.winner||(f.hg!==null?(f.pens?(f.pens[0]>f.pens[1]?f.h:f.a):(()=>{const [h,a]=aggregateBefore(g,f);return f.hg!+h>f.ag!+a?f.h:f.hg!+h<f.ag!+a?f.a:f.preferred||null;})()):null);}
function phaseWinners(g:Game,c:Competition){return (g.schedules[c.id]||[]).slice(c.tableFrom).flat().filter(f=>f.phase===c.phase&&f.decider).map(f=>winner(g,f)!).filter(Boolean);}
function append(g:Game,c:Competition,rounds:Fixture[][],phase:string,counts=false,days=4){const prior=g.schedules[c.id]||[],last=prior.flat().reduce((d,f)=>f.date!>d?f.date!:d,c.start),start=addDays(last,days);g.schedules[c.id]=[...prior,...stamp(c,rounds,phase,counts,start,addDays(start,Math.max(0,rounds.length-1)*days),prior.length)];c.phase=phase;c.complete=false;}
function ko(g:Game,c:Competition,pairs:string[][],phase:string,legs=1,decider:Fixture['decider']='extra'){pairs=pairs.filter(x=>x.length===2&&x[0]&&x[1]&&x[0]!==x[1]);if(!pairs.length)throw Error(c.id+' 대진 생성 실패');const rounds=Array.from({length:legs},(_,l)=>pairs.map(([h,a],i)=>({...f(legs===2&&l===0?a:h,legs===2&&l===0?h:a),tie:`${c.id}:${c.season}:${c.special||''}:${phase}:${i}`,leg:l+1,preferred:h,...(l===legs-1?{decider}:{})})));append(g,c,rounds,phase);}
function complete(g:Game,c:Competition,champion?:string):Game{c.complete=true;c.champion=champion||c.champion||competitionTable(g,c.id)[0]?.team.id||null;if(c.champion)g=trophy(g,c.champion,c.id+(c.special?':'+c.special:''),c.name+(c.special==='apertura'?' 아페르투라':c.special==='clausura'?' 클라우수라':''),c.season);return g;}
function ranked(g:Game,c:Competition){return competitionTable(g,c.id).map(r=>r.team.id);}
function stage(g:Game,c:Competition):Game{if(c.category)return advanceCup(g,c);if(c.complete||(g.schedules[c.id]||[]).flat().some(f=>f.hg===null))return g;const r=ranked(g,c),win=()=>phaseWinners(g,c),pair=(ids:string[])=>Array.from({length:ids.length/2},(_,i)=>[ids[i],ids[ids.length-1-i]]);
if(c.phase==='promotion-bar'){const w=win()[0],challenger=c.challengers![0],inc=c.seeds[0];if(w===challenger){if(c.id.endsWith('.2'))c.incoming=[...(c.incoming||[]),challenger];else c.promoted.push(challenger);c.relegated.push(inc);}c.complete=true;c.promotionDone=true;return g;}
if(c.phase==='bar-league'){const fs=g.schedules[c.id].flat().filter(x=>x.phase==='bar-league');const ids=[...new Set(fs.flatMap(x=>[x.h,x.a]))];const rank=ids.map(id=>({id,p:fs.reduce((s,x)=>s+(x.h===id?(x.hg!>x.ag!?3:x.hg===x.ag?1:0):x.a===id?(x.ag!>x.hg!?3:x.ag===x.hg?1:0):0),0),gd:fs.reduce((s,x)=>s+(x.h===id?x.hg!-x.ag!:x.a===id?x.ag!-x.hg!:0),0)})).sort((a,b)=>b.p-a.p||b.gd-a.gd);if(rank[0].id!==c.seeds[0]){c.relegated.push(c.seeds[0]);c.promoted.push(rank[0].id);}c.complete=true;c.promotionDone=true;return g;}
if(c.phase==='ned-bar1'){ko(g,c,[[c.challengers![0],win()[0]],[c.challengers![1],win()[1]]],'ned-bar2',2);return g;}
if(c.phase==='ned-bar2'){ko(g,c,[[win()[0],win()[1]]],'ned-bar3',2);return g;}
if(c.phase==='ned-bar3'){c.challengers=[win()[0]];ko(g,c,[[c.seeds[0],win()[0]]],'promotion-bar',2);return g;}
if(c.phase==='sco-bar1'){ko(g,c,[[c.challengers![0],win()[0]]],'sco-bar2',2);return g;}
if(c.phase==='sco-bar2'){c.challengers=[win()[0]];ko(g,c,[[c.seeds[0],win()[0]]],'promotion-bar',2);return g;}
if(c.phase==='europe-sf'){ko(g,c,[win()],'europe-final');return g;}if(c.phase==='europe-final'){c.special='europe-complete';c.complete=true;return g;}
if(c.phase==='italy-title'){c.champion=win()[0];return complete(g,c,c.champion);}if(c.phase==='italy-down'){c.relegated.push(c.seeds.find(x=>x!==win()[0])!);c.complete=true;return g;}
if(c.phase==='lower-playout'){const w=win()[0];c.relegated.push(c.seeds.find(x=>x!==w)!);c.complete=true;return g;}
if(c.phase==='prom-pre'){let pairs:string[][];if(c.id==='fra.2')pairs=[[c.seeds[2],win()[0]]];else {const qualified=win().sort((a,b)=>c.seeds.indexOf(a)-c.seeds.indexOf(b));pairs=[[c.seeds[2],qualified[1]],[c.seeds[3],qualified[0]]];}ko(g,c,pairs,'prom-sf',c.id==='fra.2'?1:2,c.id==='ita.2'?'seed':'extra');return g;}
if(c.phase==='prom-sf'){if(c.id==='fra.2'){c.promotionCandidate=win()[0];return complete(g,c);}const winners=win().sort((a,b)=>c.seeds.indexOf(a)-c.seeds.indexOf(b));let legs=c.id==='eng.2'?1:2,dec:Fixture['decider']=c.id==='esp.2'?'extra-seed':c.id==='ita.2'?'seed':'extra';if(c.id==='kor.2'){const top=g.world!.competitions['kor.1'],bottom=ranked(g,top).at(-1);legs=bottom==='kd-351474c4'?2:1;dec=legs===1?'seed':'extra';}ko(g,c,[winners],'prom-final',legs,dec);return g;}
if(c.phase==='prom-final'){c.promoted.push(win()[0]);if(c.id==='kor.2'){const finalists=g.schedules[c.id].flat().filter(x=>x.phase==='prom-final').flatMap(x=>[x.h,x.a]);c.challengers=[...new Set(finalists)].filter(x=>x!==win()[0]);}return complete(g,c);}
if(c.format==='afd'){const savedRound=g.round;const prev=g.schedules[c.id].length;const proxy={...g,round:prev};g=advanceAfd(proxy,competitionTable);g.round=savedRound;const extra=g.schedules[c.id].slice(prev);if(extra.length){g.schedules[c.id]=g.schedules[c.id].slice(0,prev);append(g,c,extra.map(r=>r.map(f=>({...f,decider:['wildcard','round1'].includes(f.stage!)?'penalties':'extra'}))),g.afd!.phase);if(g.afd!.phase==='wildcard'&&g.afd!.shield)g=trophy(g,g.afd!.shield,c.id+':shield','서포터스 실드',c.season);return g;}return complete(g,c,g.afd!.champion||undefined);}
if(c.phase==='regular'){if(c.id==='ger.2')c.promoted=r.slice(0,2);
if(c.format==='split'||c.format==='egypt'){const n=c.format==='egypt'?6:r.length/2;c.groups=[r.slice(0,n),r.slice(n)];let rs=merge(c.format==='split'&&r.length===14?schedule(c.groups[0]):single(c.groups[0]),c.format==='split'&&r.length===14?schedule(c.groups[1]):single(c.groups[1]));append(g,c,rs,'split',true,c.id==='sco.1'?4:3);return g;}
if(c.format==='argentina'){c.seeds=c.groups.flatMap(ids=>r.filter(id=>ids.includes(id)).slice(0,8));const a=c.seeds.slice(0,8),b=c.seeds.slice(8);ko(g,c,a.map((id,i)=>i<4?[id,b[7-i]]:[b[7-i],id]),'round16',1,'penalties');return g;}
if(c.format==='mexico'){c.seeds=r.slice(0,8);ko(g,c,pair(c.seeds),'quarter',2,'seed');return g;}
if(c.format==='australia'){g=trophy(g,r[0],c.id+':premiers',c.name+' 정규리그',c.season);c.seeds=r.slice(0,6);ko(g,c,[[r[2],r[5]],[r[3],r[4]]],'elimination');return g;}
if(c.format==='sprint'){c.seeds=c.groups.flatMap(ids=>r.filter(x=>ids.includes(x)).slice(0,8));ko(g,c,[...pair(c.seeds.slice(0,8)),...pair(c.seeds.slice(8))],'round16');return g;}
if(c.id.startsWith('bra.camp.')){let ids:string[];if(c.format==='mineiro'){ids=c.groups.map(group=>r.find(x=>group.includes(x))!);ids.push(r.find(x=>!ids.includes(x))!);}else if(c.format==='baiano')ids=r.slice(0,4);else if(['carioca','gaucho','paranaense','catarinense'].includes(c.format))ids=c.groups.flatMap(gr=>r.filter(x=>gr.includes(x)).slice(0,4));else ids=r.slice(0,8);c.seeds=r;const pairs=c.format==='carioca'?[[ids[0],ids[3]],[ids[1],ids[2]],[ids[4],ids[7]],[ids[5],ids[6]]]:pair(ids);ko(g,c,pairs,ids.length===4?'semi':'quarter',['paranaense','catarinense'].includes(c.format)?2:1,'penalties');return g;}
if(['eng.2','esp.2','ita.2','fra.2','kor.2'].includes(c.id)){c.seeds=r;c.promoted=r.slice(0,2);if(c.id==='ita.2'&&competitionTable(g,c.id)[2].points-competitionTable(g,c.id)[3].points>=14){c.promoted.push(r[2]);return complete(g,c);}if(c.id==='eng.2'||c.id==='ita.2'){ko(g,c,[[r[4],r[7]],[r[5],r[6]]],'prom-pre',1,c.id==='ita.2'?'extra-seed':'extra');return g;}if(c.id==='fra.2'){ko(g,c,[[r[3],r[4]]],'prom-pre');return g;}ko(g,c,[[r[2],r[5]],[r[3],r[4]]],'prom-sf',c.id==='kor.2'?1:2,c.id==='kor.2'?'seed':'extra-seed');return g;}
if(c.id==='ned.1'){g=complete(g,c,r[0]);ko(g,c,[[r[4],r[7]],[r[5],r[6]]],'europe-sf');return g;}
if(c.id==='ita.1'){const table=competitionTable(g,c.id);if(table[0].points===table[1].points){ko(g,c,[[r[0],r[1]]],'italy-title',1,'penalties');return g;}}
}
if(['elimination','round16','quarter','semi'].includes(c.phase)){let ids=win();if(c.phase==='elimination'){ids.sort((a,b)=>c.seeds.indexOf(a)-c.seeds.indexOf(b));ko(g,c,[[c.seeds[0],ids[1]],[c.seeds[1],ids[0]]],'semi',2);return g;}if(c.format==='mexico')ids.sort((a,b)=>c.seeds.indexOf(a)-c.seeds.indexOf(b));const next=ids.length===2?'final':ids.length===4?'semi':'quarter';let legs=c.format==='mexico'?2:c.id.startsWith('bra.camp.')?(['paranaense','catarinense'].includes(c.format)||next==='final'&&['paulista','gaucho'].includes(c.format)||next==='semi'&&['carioca','mineiro','gaucho'].includes(c.format)?2:1):1;const pairs=c.format==='sprint'&&ids.length>2?['east','west'].flatMap(conf=>pair(ids.filter(id=>afdConference(g.teams.find(t=>t.id===id)!)===conf))):pair(ids);ko(g,c,pairs,next,legs,c.id.startsWith('bra.camp.')?'penalties':c.format==='mexico'&&next!=='final'?'seed':c.format==='argentina'&&next!=='final'?'penalties':'extra');return g;}
if(c.phase==='final'){g=complete(g,c,win()[0]);if(['argentina','mexico'].includes(c.format)&&c.special==='apertura'){c.special='clausura';c.champion=null;c.tableFrom=g.schedules[c.id].length;c.start=c.format==='argentina'?`${c.season}-07-17`:`${c.season+1}-01-08`;c.end=c.format==='argentina'?`${c.season}-11-01`:`${c.season+1}-04-25`;c.complete=false;c.phase='regular';g.schedules[c.id].push(...regular(g,c));return g;}return g;}
return complete(g,c);}
// An entry in a background pool is historical. A club can have climbed
// more than one tier since its first registration in that pool.
export function promotionPool(g:Game,parent:string){
 const links=g.world!.competitions,base=parent.replace(/\.[12]$/,'');
 const inLeague=new Set([parent,base+'.1',base+'.2'].flatMap(id=>links[id]?.teams||[]));
 return [...new Set((g.world!.pools[parent]||[]).map(e=>e.team.id))].filter(id=>!inLeague.has(id));
}
function promote(g:Game,c:Competition):Game{if(c.category||!c.complete||c.promotionDone||c.id.startsWith('bra.camp.'))return g;const rule=ruleFor(c.id),r=ranked(g,c);const lower=g.world!.competitions[c.id.replace('.1','.2')];if(c.id.endsWith('.1')&&lower&&lower!==c){if(!lower.complete||lower.season!==c.season)return g;c.relegated=r.slice(-(c.id==='kor.1'&&c.season>2026?3:rule.down));const ladder=ranked(g,lower).filter(id=>!c.teams.includes(id));
c.promoted=[...new Set([...lower.promoted,...ladder].filter(id=>ladder.includes(id)))].slice(0,lower.promoted.length);
if(c.id==='kor.1'&&c.season===2026){const gim=r.find(id=>g.teams.find(t=>t.id===id)?.name.includes('김천')||id==='kd-351474c4')||'kd-351474c4';c.relegated=[gim];if(r.at(-1)!==gim){c.seeds=[r.at(-1)!];c.challengers=[lower.challengers![0]];ko(g,c,[[c.seeds[0],c.challengers[0]]],'promotion-bar',2);return g;}}
else if(['ger.1','fra.1'].includes(c.id)){c.seeds=[r[r.length-3]];const candidate=[lower.promotionCandidate,...ladder].find((x):x is string=>!!x&&ladder.includes(x)&&!c.promoted.includes(x)&&!lower.relegated.includes(x));
 if(!candidate||!c.seeds[0]){c.relegated=r.slice(r.length-c.promoted.length);c.promotionDone=true;return g;}
 c.challengers=[candidate];ko(g,c,[[c.seeds[0],c.challengers[0]]],'promotion-bar',2);return g;}if(c.id==='ita.1'){const t=competitionTable(g,c.id);if(t[r.length-4].points===t[r.length-3].points){c.relegated=r.slice(-2);c.seeds=[r[r.length-4],r[r.length-3]];ko(g,c,[c.seeds],'italy-down',1,'penalties');c.promotionDone=true;return g;}}c.promotionDone=true;return g;}
// Lower leagues outside the selectable catalogue provide promotion candidates.
const continuation=g.world!.competitions['reserve:'+c.id];const pool=promotionPool(g,c.id).sort((a,b)=>continuation?.complete?ranked(g,continuation).indexOf(a)-ranked(g,continuation).indexOf(b):hash(a+c.season)-hash(b+c.season));if(!pool.length){c.promotionDone=true;return g;}
let down=rule.down,up=down;if(c.id==='egy.1'){down=c.season===2026?4:3;up=c.season===2026?2:3;}if(c.id==='ind.1'){down=c.season===2026?0:1;up=1;}c.incoming=pool.slice(0,up);c.relegated=down?r.slice(-down):[];
if(c.id==='arg.1'){const table=competitionTable({...g,world:{...g.world!,competitions:{...g.world!.competitions,[c.id]:{...c,tableFrom:0}}}},c.id);const avg=table.map(row=>{const previous=(g.world!.averages[row.team.id]||[]).filter(x=>x.year>=c.season-2&&x.year<c.season);return {id:row.team.id,avg:(row.points+previous.reduce((s,x)=>s+x.points,0))/(row.played+previous.reduce((s,x)=>s+x.played,0)||1)};}).sort((a,b)=>a.avg-b.avg);c.relegated=[table.at(-1)!.team.id,avg[0].id];if(c.relegated[0]===c.relegated[1])c.relegated[1]=table.at(-2)!.team.id;g=trophy(g,table[0].team.id,c.id+':annual',c.name+' 연간 순위',c.season);}
if(c.id==='ita.2'){const table=competitionTable(g,c.id);if(table[15].points-table[16].points<=4){c.seeds=[r[15],r[16]];ko(g,c,[[r[15],r[16]]],'lower-playout',2,'seed');c.promotionDone=true;c.incoming=pool.slice(0,4);return g;}c.relegated=r.slice(-4);c.incoming=pool.slice(0,4);}
if(c.id==='ita.1'&&r.length>=18){const table=competitionTable(g,c.id);if(table[r.length-4].points===table[r.length-3].points){c.relegated=r.slice(-2);c.seeds=[r[r.length-4],r[r.length-3]];ko(g,c,[c.seeds],'italy-down',1,'penalties');c.promotionDone=true;return g;}}
if(rule.bar){const inc=r[r.length-down-1];c.seeds=[inc];if(c.id==='rsa.1'&&pool.length>=3){c.challengers=pool.slice(1,3);append(g,c,schedule([inc,...c.challengers]),'bar-league',false);return g;}if(c.id==='ned.1'&&pool.length>=8){c.challengers=pool.slice(2,4);ko(g,c,[[pool[4],pool[7]],[pool[5],pool[6]]],'ned-bar1',2);return g;}if(c.id==='sco.1'&&pool.length>=4){c.challengers=[pool[1]];ko(g,c,[[pool[2],pool[3]]],'sco-bar1',2);return g;}c.challengers=[pool[up]];if(c.challengers[0]){ko(g,c,[[inc,c.challengers[0]]],'promotion-bar',2);return g;}}
c.promotionDone=true;return g;}
function cloneForUpdate(g:Game):Game{return {...g,world:structuredClone(g.world!),schedules:Object.fromEntries(Object.entries(g.schedules).map(([id,rs])=>[id,rs.map(r=>r.map(f=>({...f})))]))};}
function apply(g:Game,f:Fixture):Game{g.schedules[f.competition!]=g.schedules[f.competition!].map(r=>r.map(x=>x.id===f.id?f:x));return recordResult(g,f);}
function simulate(g:Game,f:Fixture,strengths:Map<string,number>){let s=hash(g.id+f.id);const rnd=()=>{s=(Math.imul(s,1664525)+1013904223)>>>0;return s/4294967296;};const poisson=(lambda:number)=>{let p=1,k=0;do{k++;p*=rnd();}while(p>Math.exp(-lambda)&&k<9);return k-1;};const h=g.teams.find(t=>t.id===f.h)!,a=g.teams.find(t=>t.id===f.a)!,hs=strengths.get(f.h)||reputation(h),as=strengths.get(f.a)||reputation(a);let out={...f,hg:poisson(Math.max(.3,1.4+(hs-as)/22)),ag:poisson(Math.max(.2,1.1+(as-hs)/22)),discipline:[8+Math.floor(rnd()*15),8+Math.floor(rnd()*15)] as [number,number]};if(f.decider?.startsWith('extra')){const [ah,aa]=aggregateBefore(g,f);if(out.hg+ah===out.ag+aa){out.hg+=poisson(.45);out.ag+=poisson(.35);}}if(f.stage&&out.hg===out.ag)out={...out,pens:shootout(rnd)} as typeof out;return decideFixture(g,out,rnd);}
function renew(g:Game,c:Competition,target:string):Game{if(c.category||g.world!.competitions[c.id]!==c||!c.complete||!c.promotionDone||c.renewal>target)return g;const upper=c.id.endsWith('.2')?g.world!.competitions[c.id.replace('.2','.1')]:undefined;if(upper&&upper.season===c.season)return g;const lower=c.id.endsWith('.1')?g.world!.competitions[c.id.replace('.1','.2')]:undefined;if(lower&&lower!==c&&(!lower.complete||!lower.promotionDone||lower.season!==c.season))return g;
const archive=(x:Competition)=>{const ranking=ranked(g,x);g.world!.archive.push({competition:x.id,name:x.name,year:x.season,champion:x.champion,ranking,promoted:x.promoted,relegated:x.relegated});if(x.id==='arg.1'){const all=competitionTable({...g,world:{...g.world!,competitions:{...g.world!.competitions,[x.id]:{...x,tableFrom:0}}}},x.id);for(const r of all)g.world!.averages[r.team.id]=[...(g.world!.averages[r.team.id]||[]).filter(a=>a.year>=x.season-1),{year:x.season,points:r.points,played:r.played}];}if(x.teams.includes(g.teamId)&&g.career?.clubJob!==null)g.history=[...g.history,{year:x.season,league:x.id,rank:ranking.indexOf(g.teamId)+1,points:competitionTable(g,x.id).find(r=>r.team.id===g.teamId)?.points||0}].slice(-100);};
archive(c);const removed=new Set(c.relegated),add=[...new Set([...c.promoted,...(c.incoming||[])])].filter(id=>!c.teams.includes(id));let newIds=[...c.teams.filter(id=>!removed.has(id)),...add];if(c.id.startsWith('bra.camp.'))newIds=c.teams;
const move=(ids:string[],league:string,inactive=false)=>{g.teams=g.teams.map(t=>ids.includes(t.id)?{...t,league,inactive}:t);};move(newIds,c.id.startsWith('bra.camp.')?'bra.1':c.id);if(lower&&lower!==c){archive(lower);const up=new Set(c.promoted);const occupied=new Set(newIds);
 const lowIds=[...new Set([...lower.teams.filter(id=>!up.has(id)&&!lower.relegated.includes(id)),...c.relegated,...(lower.incoming||[])])].filter(id=>!occupied.has(id));
 // Restore vacancies left by overlapping tier lists in older saves at the season boundary.
 const count=SEEDS[lower.id]?.teams.length||lower.teams.length;
 for(const id of promotionPool(g,lower.id)){if(lowIds.length>=count)break;if(!occupied.has(id)&&!lowIds.includes(id))lowIds.push(id);}
 move(lowIds,lower.id);const nc=makeCompetition(lower.id,lowIds,lower.season+1);g.world!.competitions[lower.id]=nc;g.schedules[lower.id]=regular(g,nc);for(const id of lower.relegated)if(!occupied.has(id)&&!lowIds.includes(id))move([id],lower.id,true);}
else if(!c.id.startsWith('bra.camp.'))for(const id of c.relegated)move([id],c.id,true);
// Keep relegated real clubs in the background promotion pool.
for(const old of [c,...(lower&&lower!==c?[lower]:[])]){const entries=g.world!.pools[old.id]||[];for(const id of old.relegated)if(!entries.some(e=>e.team.id===id)){const team=g.teams.find(t=>t.id===id)!;entries.push({team,players:[]});}g.world!.pools[old.id]=entries;}
let nextYear=c.season+1;const nc=makeCompetition(c.id,newIds,nextYear);if(c.id==='usa.1'&&c.format==='sprint'){nc.season=2027;nc.format='afd';nc.start='2027-07-17';nc.end='2028-04-30';nc.renewal='2028-07-01';}g.world!.competitions[c.id]=nc;if(c.id==='usa.1')g.afd=initialAfd();g.schedules[c.id]=regular(g,nc);
// A relegated managed club remains playable in a small background competition.
const active=g.teams.find(t=>t.id===g.teamId);if(active?.inactive&&g.career?.clubJob!==null){const parent=active.league,id='reserve:'+parent;const ids=promotionPool(g,parent);if(!ids.includes(g.teamId))ids.push(g.teamId);if(ids.length>=2){const lc=makeCompetition(id,ids,nc.season);lc.parent=parent;lc.name=leagueName(g.leagues.find(l=>l.id===parent))+' 하부리그';lc.start=nc.start;lc.end=nc.end;lc.renewal=nc.renewal;g.world!.competitions[id]=lc;g.schedules[id]=regular(g,lc);move(ids,id);if(!g.leagues.some(l=>l.id===id)){const base=g.leagues.find(l=>l.id===parent)!;g.leagues=[...g.leagues,{...base,id,name:lc.name,hidden:true,teams:ids.map(x=>g.teams.find(t=>t.id===x)!)}];}}}
g.leagues=g.leagues.map(l=>({...l,teams:(g.world!.competitions[l.id]?.teams||l.teams.map(t=>t.id)).map(id=>g.teams.find(t=>t.id===id)!)}));return g;}
export function settleWorld(game:Game,target:string):Game{
 if(!game.world)return game;const existing=new Set(Object.keys(game.world.competitions));let g=ensureCups(collectCoefficients(cloneForUpdate(game)),target);const added=new Set(Object.keys(g.world!.competitions).filter(id=>!existing.has(id)));
 const roster=new Map<string,Player[]>(),updates=new Map<string,Player>();
 for(const p of g.players){for(const id of [p.teamId,'NT:'+p.nation]){const ps=roster.get(id)||[];ps.push(p);roster.set(id,ps);}}const strengths=new Map([...roster].map(([id,ps])=>{const top=[...ps].sort((a,b)=>b.rating-a.rating).slice(0,16);return [id,top.reduce((s,p)=>s+p.rating,0)/Math.max(1,top.length)];}));
 const tournamentRosters=new Map<string,Player[]>();const matchRoster=(f:Fixture,id:string)=>{const c=g.world!.competitions[f.competition!];if(id.startsWith('NT:')){const key=c.id+':'+c.season+':'+id;if(!tournamentRosters.has(key)){const next=prepareNationalMatchSquad(g,id.slice(3),c);if(next!==g){g=next;roster.set(id,g.players.filter(p=>p.nation===id.slice(3)));}tournamentRosters.set(key,eventPool(roster.get(id)||[],c));}return tournamentRosters.get(key)!;}if(!needsTournamentList(c))return roster.get(id)||[];const key=c.id+':'+c.season+':'+c.phase+':'+id;if(!tournamentRosters.has(key))tournamentRosters.set(key,tournamentPlayers(g,c,id));return tournamentRosters.get(key)!;};
 for(let step=0;step<45;step++){
  let changed=false;
  const fs=worldFixtures(g).filter(f=>f.hg===null&&f.date!<=target&&((added.has(f.competition!)&&f.date!<game.day)||((g.career?.clubJob===null||f.h!==g.teamId&&f.a!==g.teamId)&&(!g.career?.nationalJob||f.h!=='NT:'+g.career.nationalJob&&f.a!=='NT:'+g.career.nationalJob))));
  for(const f of fs){
   for(const id of [f.h,f.a]){const ps=matchRoster(f,id),top=[...ps].sort((a,b)=>b.rating-a.rating).slice(0,16);strengths.set(id,top.reduce((s,p)=>s+p.rating,0)/Math.max(1,top.length));}g=apply(g,simulate(g,f,strengths));changed=true;
   for(const id of [f.h,f.a]){
    const ps=matchRoster(f,id).map(p=>{const q=recoverCondition(updates.get(p.id)||p,f.date!,game.day);mirrorHealth(g,q,Math.floor(Date.parse(f.date!)/86400000));return q;});
    const xi=new Set(autoXI(ps.filter(p=>!clubUnavailable(g,p,f.date!))));
    for(const p of ps)if(xi.has(p.id)&&(!p.conditionDay||p.conditionDay<=f.date!)){const q=appearanceCondition(p,90,f.date!);healthExposure(g,q,'ai:'+f.id,1.5,.012,'match',f.date!);updates.set(p.id,q);}
   }
  }
  for(const c of Object.values(g.world!.competitions)){const before=JSON.stringify(c);g=stage(g,c);g=promote(g,c);if(c.id.startsWith('bra.camp.')&&c.complete)c.promotionDone=true;if(c.parent&&c.complete)c.promotionDone=true;if(JSON.stringify(c)!==before)changed=true;}
  for(const c of [...Object.values(g.world!.competitions)]){const old=g.world!.competitions[c.id];g=renew(g,c,target);if(g.world!.competitions[c.id]!==old)changed=true;}
  if(!changed)break;
 }
 if(updates.size)g={...g,players:g.players.map(p=>updates.get(p.id)||p)};
 return syncNationalCalendar(ensureTournamentLists(collectCoefficients(g),target));
}
export function finishWorldRound(g:Game):Game{const own=worldNextFixture(g),m=g.match;if(own&&(!m||!m.finished))throw Error('경기를 먼저 마쳐 주세요.');if(m?.finished)g=recordPromiseMatch(g,m);g=syncManagers(g);g=cloneForUpdate(g);let day=own?.date||addDays(g.day,7);if(day<g.day)day=g.day;if(m&&own){let f={...own,hg:m.hg,ag:m.ag,pens:m.pens,discipline:m.discipline};const [h,a]=aggregateBefore(g,f);f={...f,winner:m.pens?(m.pens[0]>m.pens[1]?f.h:f.a):m.hg+h>m.ag+a?f.h:m.hg+h<m.ag+a?f.a:f.decider?f.preferred:undefined};g=apply(g,f);const minutes=matchMinutes(m);g.players=g.players.map(p=>({...appearanceCondition(p,Math.min(120,Math.round((minutes[p.id]||0)*(p.teamId===g.teamId?teamEffects(g.tactics).fatigue:1))),g.day,p.teamId===g.teamId?g.tactics.press:'보통'),apps:p.apps+(minutes[p.id]>0?1:0),goals:p.goals+m.scorers.filter(id=>id===p.id).length}));g=financialEntry(g,'revenue',m.home===g.teamId?650000:120000);g.balance+=m.home===g.teamId?650000:120000;recordCash(g,m.home===g.teamId?650000:120000,m.home===g.teamId?'tickets':'central','경기 수입',true);g.seed=m.seed;commitFootballHealth(g,m);}
g={...g,match:null,matchCheckpoint:undefined,round:g.round+1};g=advanceDays(g,Math.max(0,Math.ceil((Date.parse(day)-Date.parse(g.day))/86400000)));g=settleFinance(settleWorld(g,day));if(m)g=notify(g,`${teamName(g.teams.find(t=>t.id===m.home))} ${m.hg} : ${m.ag} ${teamName(g.teams.find(t=>t.id===m.away))}`,'경기 결과와 대회 진행을 기록했습니다.');return g;}

// Used only after a manually confirmed match; period simulations retain their exact target date.
export function bridgePostseason(g:Game):Game{
 if(!g.world||g.match||g.career?.clubJob===null)return g;
 const relevant=Object.values(g.world.competitions).filter(c=>!c.complete&&c.teams.includes(g.teamId)&&['afd','sprint','split','egypt','argentina','mexico','australia'].includes(c.format));
 if(!relevant.length)return g;
 const stop=addDays(g.day,60);
 for(let step=0;step<30;step++){
  const current=relevant.map(c=>g.world!.competitions[c.id]).filter(c=>c&&!c.complete);
  const pending=current.flatMap(c=>(g.schedules[c.id]||[]).flat()).filter(f=>f.hg===null);
  if(pending.some(f=>f.h===g.teamId||f.a===g.teamId)||!pending.length)break;
  const next=pending.reduce((d,f)=>!d||f.date!<d?f.date!:d,'');
  if(!next||next>stop)break;
  const national=g.career?.national?.fixtures[g.career.national.index]?.date;if(national&&national<=next)break;
  g=settleWorld(g,next);g=advanceDays(g,Math.max(0,Math.round((Date.parse(next)-Date.parse(g.day))/86400000)));
 }
 return g;
}
