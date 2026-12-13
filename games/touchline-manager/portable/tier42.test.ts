import assert from 'node:assert/strict';
import {promotionPool} from '../lib/world';
const ids=(...keys:string[])=>keys.map(id=>({team:{id}}));
for(const league of ['eng','ger','fra','ita','esp','kor']){
 const upper=league+'.1',lower=league+'.2';
 const g:any={world:{pools:{[lower]:ids('top','promoted','low','bg','bg','next')},competitions:{[upper]:{teams:['top','promoted']},[lower]:{teams:['low']}}}};
 assert.deepEqual(promotionPool(g,lower),['bg','next']);
 g.world.competitions[upper].teams=['top'];g.world.competitions[lower].teams=['promoted'];
 assert.deepEqual(promotionPool(JSON.parse(JSON.stringify(g)),lower),['low','bg','next']);
}
console.log('PASS tier exclusion, relegation and unique candidate lists');
// Split eligibility on the day two starters return.
import {registrationOf,validateLineup} from '../lib/registration';
import {coverToday,restorePlan} from "../lib/lineup-plan";
import fs from 'node:fs';import path from 'node:path';
import {type Database,type Game} from '../lib/game';
import {startCareer} from '../lib/career';
import {advanceCareerDays} from '../lib/career-calendar';
import {playingClub} from '../lib/football-career-market';
const root=process.env.GAME_ROOT||process.cwd(),args=process.argv.slice(2),SEEDS=Number(args[0]||3),SEASONS=Number(args[1]||3);
const db=JSON.parse(fs.readFileSync(path.join(root,'public','data','football.json'),'utf8')) as Database;
const leagues=['eng.1','esp.1','ger.1','ita.1','fra.1'].map(id=>db.leagues.find(l=>l.id===id)).filter(Boolean);
for(let s=0;s<1;s++){
 const league=leagues[s%leagues.length]!,teams=league.teams.filter(t=>(db.rosters[t.id]?.length||0)>=18),club=teams[(s*7+3)%teams.length];
 let g=startCareer(db,club.id,'Balance '+s,'Seed '+s,{mode:'manager',job:'club',nation:'KORS',style:'corporate',wealth:3} as any) as Game;

const orig=[...g.tactics.lineup];const p=(id:string)=>g.players.find(x=>x.id===id)!;
p(orig[3]).injury=3;p(orig[7]).fitness=20;
const a=coverToday(g);assert(a.ok);assert(a.changes.some(x=>x.reason==='injury'));assert(a.changes.some(x=>x.reason==='fatigue'));
g=JSON.parse(JSON.stringify(a.game));p(orig[3]).injury=0;p(orig[7]).fitness=100;
const manual=structuredClone(g);
[manual.tactics.lineup[3],manual.tactics.lineup[7]]=[manual.tactics.lineup[7],manual.tactics.lineup[3]];
const after=restorePlan(manual);assert.deepEqual(after.tactics.lineup,manual.tactics.lineup);
assert.deepEqual(restorePlan(g).tactics.lineup,orig);
const a2=structuredClone(g);const base=registrationOf(a2);a2.registrations={...a2.registrations,[a2.teamId]:{...base,players:base.players.filter(id=>id!==orig[3])}};
validateLineup(a2);
const restored=restorePlan(a2);
console.log('mixed',restored.tactics.lineup[3]===a2.tactics.lineup[3],restored.tactics.lineup[7]===orig[7]);
assert.equal(restored.tactics.lineup[3],a2.tactics.lineup[3]);
assert.equal(restored.tactics.lineup[7],orig[7]);
const departed=structuredClone(g);
departed.players.find(p=>p.id===orig[3])!.teamId='FREE';
const out=restorePlan(departed);assert(!out.tactics.lineup.includes(orig[3]));assert.equal(out.tactics.lineup[7],orig[7]);

console.log('PASS simultaneous fatigue and injury, recovery and manual override')
}
