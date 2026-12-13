import assert from 'node:assert/strict';
import fs from 'node:fs';
import {createGame} from '../lib/game';
import {exchangeContracts,fitsActiveRoster42} from '../lib/contracts';
import {registrationIssues,maintainAIRoster} from '../lib/roster';
import {isPitcher} from '../lib/rules';
const db=JSON.parse(fs.readFileSync('public/data/baseball.json','utf8'));
const g=createGame(db,{manager:'QA',title:'QA',teamId:db.teams[0].id,mode:'owner',sandbox:false,job:'club',nation:'KOR',wealth:2,ownerStyle:'대기업 오너'} as any,1000);
const [a,b]=g.teams.filter(t=>t.league==='GLB');
const squad=()=>g.players.filter(p=>p.team===a.id&&p.level==='active');
const arms=squad().filter(isPitcher),field=squad().filter(p=>!isPitcher(p));
const send=g.players.find(p=>p.team===b.id&&p.level==='active'&&isPitcher(p))!;
assert(send&&arms.length&&field.length);
const locked=Array.from({length:14},(_,i)=>({...arms[0],id:'test'+i,service:7,contract:{...arms[0].contract,consentUntil:''}}));
g.day='2026-09-15';
assert(!fitsActiveRoster42(g,locked as any,true));assert(fitsActiveRoster42(g,locked as any,false));
const ready=structuredClone(locked);Object.assign(ready[0],{service:1,options:2,demotions:0,contract:{...ready[0].contract,status:'normal',rule5:undefined}});
assert(fitsActiveRoster42(g,ready as any,true));
g.day='2026-10-01';assert(!fitsActiveRoster42(g,ready as any,false));
const pool=g.players.filter(p=>p.team===a.id&&isPitcher(p));
assert(pool.length>=15);
for(const p of squad())p.level='AAA';
for(const p of [...pool.slice(0,13),...field.slice(0,10)]){
 Object.assign(p,{level:'active',service:1,demotions:0,options:3,returnDate:'',forty:true,injuryUntil:'2025-12-31'});
 Object.assign(p.contract!,{rule5:undefined,status:'normal',kind:'major'});
}
for(const p of g.players.filter(p=>p.team===a.id&&p.level!=='active'))p.forty=false;
g.day='2026-06-21';
const before=JSON.stringify([a.budget,b.budget,send.team,field[0].team]);
assert.throws(()=>exchangeContracts(g,[[[send],a],[[field[0]],b]]),/1군/);
assert.equal(before,JSON.stringify([a.budget,b.budget,send.team,field[0].team]));
for(const p of pool.slice(13,15)){Object.assign(p,{level:'active',service:1,options:2,demotions:0,forty:true});Object.assign(p.contract!,{status:'normal',kind:'major',rule5:undefined});}
assert(squad().filter(isPitcher).length===15&&registrationIssues(g,a.id).length);
maintainAIRoster(g,a.id,true);
assert(squad().filter(isPitcher).length<=13);
assert.deepEqual(registrationIssues(g,a.id),[]);
console.log('PASS active pitcher limits, protected players in September, trade rollback, multi-pitcher recovery');
