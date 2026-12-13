import assert from 'node:assert/strict';
import {createGame} from '../lib/game';
import {TEAM_CHOICES} from '../lib/data';
import {teamOf,trackOf} from '../lib/common';
import {prepareWeekend,practice,qualify,startRace,instantRace,queueDelay} from '../lib/race';
import {scenarioPlan,strategyOutlook,projectPlan} from '../lib/strategy-outlook';
assert.equal(queueDelay(2,3),1);assert.equal(queueDelay(5,3),0);
let N=0,err=0,hit=0;
for(const seed of [17,42,99,11,29,34,52,60,79,105,141,157,169,187,200]){
 const g=createGame({manager:'Test',team:TEAM_CHOICES[0].id,mode:'manager'},seed);g.calendar[0].sprint=false;
 prepareWeekend(g);practice(g);qualify(g);
 const [one,two]=teamOf(g).drivers,w=g.weekend!;
 w.wet=false;
 const saved=JSON.stringify(g),out=strategyOutlook(g,two)!;
 assert.equal(JSON.stringify(g)===saved,true,'forecast mutated race');
 const x=out.options[0];assert(x);assert.equal(projectPlan(g,two,x.start,x.plan).time,x.time);
 w.strategies[one].plan=x.plan;w.strategies[two].plan=x.plan;w.strategies[two].startTyre=x.start;
 const trial=(gap:number)=>scenarioPlan(g,two,x.start,x.plan,{gap});
 assert(trial(0).wait>trial(8).wait);assert.equal(trial(8).wait,0);
 const rain=scenarioPlan(g,two,x.start,x.plan,{rain:[4,14,.85]});
 assert(rain.stops.some(s=>s.tyre==='W'));assert(rain.stops.some(s=>s.lap>14&&s.tyre!=='W'));
 startRace(g,0,seed);instantRace(g);
 const actual=w.race!.cars.find(c=>c.driver===two)!.finishTime;
 if(actual){N++;err+=Math.abs(actual-x.time);hit+=Number(actual>=x.low&&actual<=x.high);}
 console.log({seed,actual,time:x.time,low:x.low,high:x.high});
}
assert(N);console.log('PASS: timing, wet transition, queue, RNG', {N,MAE:err/N,coverage:hit/N});
