// CM-03: confirming a result twice must not apply stats, record, reputation or the round twice,
// and a stale finished match for an already settled fixture is cleared instead of blocking the career.
// Run: esbuild portable/commit-result.test.ts --bundle --platform=node --format=esm --alias:@=. | node --input-type=module
import fs from 'node:fs';
import path from 'node:path';
import {createGame,advanceToNext,advanceCalendar,nextFixture,record} from '../lib/game';
import {createMatch,finishMatch,commitResult} from '../lib/football-match';
import {commandMatch} from '../lib/match-clock';
const root=process.env.GAME_ROOT||path.resolve(process.cwd());
const db=JSON.parse(fs.readFileSync(root+'/public/data/football.json','utf8'));
let fail=0;const check=(ok:boolean,msg:string)=>{if(!ok){fail++;console.log('FAIL',msg);}};
const team=db.teams.find((t:any)=>t.league==='AGL'&&t.playable).id;
let g=createGame(db,{manager:'테스트',team,mode:'manager',title:'t'});
// Skip the preseason so the result counts for the record.
while(nextFixture(g)?.stage==='preseason'){g=advanceToNext(g);const f=nextFixture(g)!;const m=createMatch(g,f,0);finishMatch(g,m);commitResult(g,m);}
g=advanceToNext(g);const f=nextFixture(g)!;check(f.stage==='regular','reached the regular season');
const m=createMatch(g,f,0);finishMatch(g,m);g.match=m;const copy=structuredClone(m);
const snap=()=>JSON.stringify({r:record(g,team),round:g.round,rep:g.career.reputation,h:g.career.history,stats:g.players.filter(p=>p.team===team).map(p=>[p.id,p.stats,p.fitness]),score:f.score,cash:g.teams.find(t=>t.id===team)!.budget});
commitResult(g,m);const once=snap();check(f.done&&g.match===null,'first confirm settles the fixture');
commitResult(g,copy);check(snap()===once,'second confirm of the same match changes nothing');
// A stale finished match left in the save (crash between commit and save) is cleared by confirm, not thrown.
g.match=structuredClone(copy);let threw=false;let after=g;try{after=commandMatch(g,{type:'confirm'} as any,0);}catch(e){threw=true;console.log(String(e));}
check(!threw&&after.match===null,'confirm on a stale match clears it');
const r=record(after,team);check(r.w+r.l+r.t===1,'one regular game on the record: '+JSON.stringify(r));
// CM-02: the same state and the same steps give the same world (the seed lives in the save, no clock or Math.random in the rules).
{const strip=(x:typeof g)=>JSON.stringify({...x,updated:''});const day=new Date(Date.parse(after.day+'T12:00:00Z')+21*86400000).toISOString().slice(0,10);
 const a=advanceCalendar(after,day),b=advanceCalendar(structuredClone(after),day);check(strip(a)===strip(b),'three weeks of calendar are reproducible from the same save');
 check(a.fixtures.filter(f=>f.done).length>after.fixtures.filter(f=>f.done).length,'the reproducibility window contains games');}
console.log(fail?`FAILED ${fail}`:'commit-result: ALL OK');process.exit(fail?1:0);
