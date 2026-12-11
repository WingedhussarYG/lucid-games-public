// Regression checks for the match and season loop (backlog CM-01..03, FB-01, QA-01).
//
// CM-01 — where each input goes (input → calculation → record):
//   lineup, formation, roles, instructions → strength() and tickMatch() in lib/game.ts → match.events, shots, onTarget, hg/ag
//   mentality, press, passing, team orders → planStrength(), teamEffects(), tacticalRole() for BOTH sides (lib/match-plan.ts)
//   player ability (shooting/defending/keeping) → onTargetChance(), finishEdge() → shots on target, goals, saves
//   fitness, minutes played → strength() fitness term → later minutes of the same match; finishRound() → player fitness
//   result → fixture hg/ag (schedules) → standings(), records, season history
//   result, expectation, cash, wages, fan approval → settleBoardTrust() (lib/board-trust.ts) → boardConfidence, news, dismissal
//   gate/sponsor/wages → recordCash() (lib/accounting.ts) → ledger entries and balance
//   training, transfers, contracts → player rating/morale/teamId → next match strength
import fs from 'node:fs';import path from 'node:path';
import {beginMatch,tickMatch,standings,type Database,type Game,type Player} from '../lib/game';
import {startCareer,completeClubRound,careerOf} from '../lib/career';
import {advanceCareerDays} from '../lib/career-calendar';
import {validateGame} from '../lib/saves';
import {packGame,unpackGame} from '../lib/save-wire';
import {runSavedCommand} from '../lib/saved-command';
import {aiTactics,matchSkills,onTargetChance,finishEdge,planStrength,MATCH_RULES,MATCH_SKILLS} from '../lib/match-plan';
import {ensureBoardTrust} from '../lib/board-trust';

let failed=0;const check=(name:string,ok:boolean,detail='')=>{console.log((ok?'ok   ':'FAIL ')+name+(detail?' — '+detail:''));if(!ok)failed++;};
const root=process.env.GAME_ROOT||process.cwd();
const db=JSON.parse(fs.readFileSync(path.join(root,'public','data','football.json'),'utf8')) as Database;
const league=db.leagues.find(l=>l.id==='eng.1')||db.leagues[0],club=league.teams.filter(t=>(db.rosters[t.id]?.length||0)>=18)[5];
const fresh=()=>startCareer(db,club.id,'Tester','Rules',{mode:'manager',job:'club',nation:'KORS',style:'corporate',wealth:3,sandbox:false} as any);
const play=(g:Game,seed?:number)=>{g=beginMatch(g);if(seed!==undefined)g={...g,match:{...g.match!,seed}};return finish(g);};
const finish=(g:Game)=>{let guard=0;while(!g.match!.finished&&guard++<200){if(g.match!.half)g={...g,match:{...g.match!,half:false}};g=tickMatch(g);}return g;};
const canon=(v:any):any=>Array.isArray(v)?v.map(canon):v&&typeof v==='object'?Object.fromEntries(Object.keys(v).sort().filter(k=>v[k]!==undefined).map(k=>[k,canon(v[k])])):v;
const same=(a:any,b:any)=>JSON.stringify(canon(a))===JSON.stringify(canon(b));

// ── CM-02: same state + same seed + same commands → same result
const base=fresh(),begun=beginMatch(base);
{const at=(seed:number)=>finish({...begun,match:{...begun.match!,seed}}),a=at(1234),b=at(1234),c=at(99);
 check('CM-02 same seed gives the same match',same(a.match,b.match));
 check('CM-02 another seed gives another match',!same(a.match!.events,c.match!.events));
 const ra=completeClubRound(a),rb=completeClubRound(b);
 // ids and timestamps are created per call; everything the rules produce must match
 const strip=(g:Game)=>({schedules:g.schedules,players:g.players,balance:g.balance,confidence:g.confidence,board:g.boardConfidence,day:g.day,round:g.round});
 check('CM-02 same round result after the same match',same(strip(ra),strip(rb)));
 check('CM-02 rules version is stamped on new careers and after each round',base.rules===MATCH_RULES&&ra.rules===MATCH_RULES&&validateGame(unpackGame(JSON.parse(JSON.stringify(packGame(ra))))).rules===MATCH_RULES);
 check('CM-02 old save without a rules stamp loads and is stamped at its next round',validateGame(unpackGame(JSON.parse(JSON.stringify(packGame({...a,rules:undefined}))))).rules===undefined&&completeClubRound({...a,rules:undefined}).rules===MATCH_RULES);
}
// ── FB-01: both sides are driven by a plan and by the abilities of the players involved
{const g=begun,m=g.match!,byId=new Map(g.players.map(p=>[p.id,p] as const)),userHome=m.home===g.teamId;
 const ai=userHome?m.away:m.home,aiIds=userHome?m.awayXI:m.homeXI,myIds=userHome?m.homeXI:m.awayXI;
 const plan=aiTactics(g,ai,aiIds,myIds,byId);
 check('FB-01 opponent plan has every field the user plan has',!!plan.formation&&!!plan.mentality&&!!plan.press&&!!plan.passing&&plan.lineup.length===11&&!!plan.team?.line&&!!plan.team?.tempo&&!!plan.team?.transition,JSON.stringify({...plan,lineup:undefined}));
 check('FB-01 opponent plan is stable',same(plan,aiTactics(g,ai,aiIds,myIds,byId)));
 const weak=new Map([...byId].map(([id,p])=>[id,aiIds.includes(id)?{...p,rating:p.rating-20}:p] as const)),strong=new Map([...byId].map(([id,p])=>[id,aiIds.includes(id)?{...p,rating:p.rating+20}:p] as const));
 const w=aiTactics(g,ai,aiIds,myIds,weak),s=aiTactics(g,ai,aiIds,myIds,strong);
 check('FB-01 weaker opponent defends, stronger attacks',w.mentality==='수비'&&s.mentality==='공격',w.mentality+' / '+s.mentality);
 check('FB-01 one plan, one effect whichever side uses it',same(planStrength(plan),planStrength({...plan,lineup:myIds})));
 const press=planStrength({...plan,press:'강하게'}),calm=planStrength({...plan,press:'보통'});
 check('FB-01 pressing gives strength and costs fitness',press.bonus>calm.bonus&&press.drain>calm.drain);
 const st=g.players.find(p=>p.pos==='ST'&&p.teamId===g.teamId)||byId.get(myIds[10])!,gk=byId.get(aiIds[0])!,defs=aiIds.slice(1).map(id=>byId.get(id)!);
 const sk=matchSkills(st);
 check('FB-01 every match skill is 1–99',MATCH_SKILLS.every(k=>sk[k]>=1&&sk[k]<=99),JSON.stringify(sk));
 check('FB-01 skills are fixed for a player',same(sk,matchSkills({...st})));
 const better={...st,generatedSkills:undefined,rating:st.rating+15} as Player,worse={...st,rating:st.rating-15} as Player;
 check('FB-01 better shooter is on target more often',onTargetChance(better,defs)>onTargetChance(worse,defs));
 check('FB-01 better defenders reduce shots on target',onTargetChance(st,defs.map(p=>({...p,rating:p.rating+15})))<onTargetChance(st,defs.map(p=>({...p,rating:p.rating-15}))));
 check('FB-01 better keeper concedes less from the same shot',finishEdge(st,{...gk,rating:gk.rating+15})<finishEdge(st,{...gk,rating:gk.rating-15}));
 // whole matches: the linked abilities move the totals in the expected direction
 const run=(change:(g:Game)=>Game,n:number)=>{let goalsFor=0,goalsAgainst=0,shotsFor=0,shotsAgainst=0,onFor=0;const start=change(begun);for(let i=0;i<n;i++){const r=finish({...start,match:{...start.match!,seed:7000+i*31}}).match!,h=r.home===start.teamId;goalsFor+=h?r.hg:r.ag;goalsAgainst+=h?r.ag:r.hg;shotsFor+=r.shots[h?0:1];shotsAgainst+=r.shots[h?1:0];onFor+=r.onTarget[h?0:1];}return {goalsFor,goalsAgainst,shotsFor,shotsAgainst,onFor,total:(goalsFor+goalsAgainst)/n};};
 const N=Number(process.env.MATCH_SAMPLES||120);
 const normal=run(x=>x,N);
 check('FB-01 goals per match stay in a football range',normal.total>2&&normal.total<3.6,normal.total.toFixed(2)+' per match, '+((normal.shotsFor+normal.shotsAgainst)/N).toFixed(1)+' shots');
 const mine=new Set(myIds.slice(1));
 const sharp=run(x=>({...x,players:x.players.map(p=>mine.has(p.id)?{...p,generatedSkills:{...(p as any).generatedSkills,shooting:95,passing:70,defending:60,goalkeeping:10}}:p)}) as Game,N);
 const blunt=run(x=>({...x,players:x.players.map(p=>mine.has(p.id)?{...p,generatedSkills:{...(p as any).generatedSkills,shooting:35,passing:70,defending:60,goalkeeping:10}}:p)}) as Game,N);
 check('FB-01 shooting ability changes shots on target and goals',sharp.onFor>blunt.onFor&&sharp.goalsFor>blunt.goalsFor,`on target ${sharp.onFor} vs ${blunt.onFor}, goals ${sharp.goalsFor} vs ${blunt.goalsFor}`);
 const wall=run(x=>({...x,players:x.players.map(p=>p.id===aiIds[0]?{...p,generatedSkills:{shooting:10,passing:40,defending:20,goalkeeping:99}}:p)}) as Game,N);
 const sieve=run(x=>({...x,players:x.players.map(p=>p.id===aiIds[0]?{...p,generatedSkills:{shooting:10,passing:40,defending:20,goalkeeping:30}}:p)}) as Game,N);
 check('FB-01 opposing keeper ability changes goals scored',wall.goalsFor<sieve.goalsFor,`${wall.goalsFor} vs ${sieve.goalsFor}`);
 const attack=run(x=>({...x,tactics:{...x.tactics,mentality:'공격'}}),N),defend=run(x=>({...x,tactics:{...x.tactics,mentality:'수비'}}),N);
 check('FB-01 mentality changes own shots',attack.shotsFor>defend.shotsFor,`${attack.shotsFor} vs ${defend.shotsFor}`);
 // the opponent's mentality works the same way: a much weaker user side makes the opponent attack
 const feeble=run(x=>({...x,players:x.players.map(p=>p.teamId===x.teamId?{...p,rating:p.rating-25}:p)}),N),mighty=run(x=>({...x,players:x.players.map(p=>p.teamId===x.teamId?{...p,rating:p.rating+25}:p)}),N);
 check('FB-01 opponent mentality changes opponent shots',feeble.shotsAgainst>mighty.shotsAgainst,`${feeble.shotsAgainst} vs ${mighty.shotsAgainst}`);
}
// ── CM-03: confirming or retrying does not apply a result twice
{const done=finish({...begun,match:{...begun.match!,seed:4321}}),after=completeClubRound(done);
 const table=(g:Game)=>standings(g,league.id).find((r:any)=>(r.id||r.team?.id||r.teamId)===g.teamId) as any;
 const games=(g:Game)=>Object.values(g.schedules).flat(2).filter(f=>(f.h===g.teamId||f.a===g.teamId)&&f.hg!==null).length;
 check('CM-03 round result is recorded once',games(after)===games(base)+1&&!after.match,'played '+games(after));
 let again:Game|undefined,error='';try{again=completeClubRound(after);}catch(e){error=(e as Error).message;}
 check('CM-03 confirming again without a new match adds no result',again?games(again)===games(after):!!error,error||'no change');
 // server retry of the same command returns the stored state and does not run it again
 let stored:{game:Game;slot:{revision:string}}={game:done,slot:{revision:'r1'}},runs=0;
 const store={load:async()=>stored,updateResult:async(_o:string,_s:number,_r:string,game:Game,operation:string)=>{stored={game,slot:{revision:operation}};return {slot:stored.slot,replayed:false};}} as any;
 const exec=(g:Game)=>{runs++;return completeClubRound(g);};
 const first=await runSavedCommand(store,'owner',1,'r1',{type:'continue'},()=>{},exec),retry=await runSavedCommand(store,'owner',1,'r1',{type:'continue'},()=>{},exec);
 check('CM-03 retried command runs once',runs===1&&games(retry.game)===games(first.game)&&retry.game.balance===first.game.balance,'runs '+runs);
 let stale='';try{await runSavedCommand(store,'owner',1,'r1',{type:'other'},()=>{},exec);}catch(e){stale=(e as Error).message;}
 check('CM-03 a different command on the old revision is refused',!!stale&&runs===1,stale);
 void table;
}
// ── QA-01: save round trip, old saves, cash and records over a stretch of the season
{let g=base;const roundTrip=(x:Game)=>validateGame(unpackGame(JSON.parse(JSON.stringify(packGame(x)))));
 for(let i=0;i<45;i++)g=advanceCareerDays(g,1);
 const back=roundTrip(g);
 check('QA-01 save round trip keeps the game',same(back.schedules,g.schedules)&&back.balance===g.balance&&same(back.boardConfidence,g.boardConfidence)&&back.players.length===g.players.length&&back.day===g.day);
 const next=(x:Game)=>{let y=x;for(let i=0;i<10;i++)y=advanceCareerDays(y,1);return {schedules:y.schedules,balance:y.balance,board:y.boardConfidence,day:y.day};};
 check('QA-01 a loaded save continues exactly like the original',same(next(g),next(back)));
 const old=roundTrip({...g,boardConfidence:undefined} as Game);check('QA-01 old save without board data loads',!old.boardConfidence);
 const moved=ensureBoardTrust(old),b=moved.boardConfidence!;
 check('QA-01 old save starts from its current confidence with a grace period',!!b&&Math.round(b.score)===g.confidence&&b.stage==='stable'&&!!b.graceUntil&&b.graceUntil>g.day,b?`${b.score} until ${b.graceUntil}`:'');
 const fixtures=Object.values(g.schedules).flat(2).filter(f=>f.hg!==null);
 check('QA-01 every played fixture has a whole, non-negative score',fixtures.length>0&&fixtures.every(f=>Number.isInteger(f.hg)&&Number.isInteger(f.ag)&&f.hg!>=0&&f.ag!>=0),fixtures.length+' fixtures');
 const rows=standings(g,league.id) as any[],sum=(k:string)=>rows.reduce((a,r)=>a+(r[k]||0),0);
 check('QA-01 league table is consistent',sum('gf')===sum('ga')&&sum('w')===sum('l'),JSON.stringify(Object.keys(rows[0]||{})));
 check('QA-01 money stays finite',Number.isFinite(g.balance)&&Number.isFinite(g.budget)&&g.players.every(p=>Number.isFinite(p.rating)&&p.rating>0));
 check('QA-01 still employed after six quiet weeks',careerOf(g).clubJob!==null&&g.boardConfidence!.stage!=='dismissed');
}
if(failed){console.error(failed+' check(s) failed');process.exit(1);}console.log('all checks passed');
