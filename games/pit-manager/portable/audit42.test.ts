import assert from 'node:assert/strict';
import {createGame} from '../lib/game';
import {TEAM_CHOICES} from '../lib/data';
import {teamOf,trackOf} from '../lib/common';
import {prepareWeekend,practice,qualify,startRace,instantRace,raceTick} from '../lib/race';
import {strategyOutlook} from '../lib/strategy-outlook';
let dry=0,err=0,finished=0,inside=0;
for(let i=0;i<35;i++){
 const old=[17,42,99,11,29,34,52,60,79,105,141,157,169,187,200],seed=old[i]??(807+i*37);
 const t=i<15?0:(i-15)%TEAM_CHOICES.length;
 const g=createGame({manager:'Test',team:TEAM_CHOICES[t].id,mode:'manager'},seed);
 g.round=i<15?0:(i-14)%g.calendar.length;g.calendar[g.round].sprint=false;
 prepareWeekend(g);practice(g);qualify(g);
 const [one,two]=teamOf(g).drivers,w=g.weekend!;
 if(i<15)w.wet=false;
 const saved=JSON.stringify(g),out=strategyOutlook(g,two)!;
 assert(JSON.stringify(g)===saved,'forecast mutated race');
 const x=out.options[0],tr=trackOf(g);
 if(i<15)w.strategies[one].plan=x.plan;
 w.strategies[two].plan=x.plan;w.strategies[two].startTyre=x.start;
 startRace(g,0,seed);instantRace(g);
 const c=w.race!.cars.find(c=>c.driver===two)!,a=c.finishTime;
 for(const o of out.options){assert(Number.isFinite(o.expected)&&o.low<=o.expected!&&o.expected!<=o.high);assert(Number.isFinite(o.joint)&&o.queue!>=0)}
 if(a){dry+=Math.abs(a-x.time);err+=Math.abs(a-x.expected!);finished++;inside+=Number(a>=x.low&&a<=x.high)}
 const r=(n:number)=>+n.toFixed(2);
 console.log('race42',i,JSON.stringify({a:a?r(a):0,dry:r(x.time),p:r(x.expected!),l:r(x.low),h:r(x.high)}));
}
assert(finished>=25&&err<dry);
console.log('PASS forecasts',finished,inside,dry/finished,err/finished);
const g=createGame({manager:'Test',team:TEAM_CHOICES[0].id,mode:'manager'},17);
g.calendar[0].sprint=false;prepareWeekend(g);practice(g);qualify(g);startRace(g,0,17);
const storm=g.weekend!.race!;
storm.seed=634785765;Object.assign(storm.weather,{wetness:1,target:1,nextChange:4000});raceTick(g);
assert.equal(storm.flag,'red');assert.equal(storm.weather.interrupted,true);
const saved=JSON.parse(JSON.stringify(g));
for(const h of [g,saved]){
 const r=h.weekend!.race!;
 for(let k=0;k<1000;k++){if(k===149||k===300)r.seed=634785765;raceTick(h)}
 assert.equal(r.redTotal,150);
 r.weather.wetness=0;r.weather.target=0;raceTick(h);assert(!r.weather.interrupted);
}
assert.equal(JSON.stringify(g),JSON.stringify(saved));
console.log('PASS one continuous storm, interruption and deterministic recovery');
