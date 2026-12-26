import {test} from 'node:test';
import assert from 'node:assert/strict';
import {strategyChoices,colonyStep,independenceIssue,strategyBusyReason} from '../lib/strategy-guidance.ts';
import {strategyLabels} from '../components/game/strategy-labels.ts';
const fixture=()=>({
  nations:['A','B','C'].map(id=>({id})),commission:{nation:'A',role:'merchant',port:null},
  territories:{0:{port:0,owner:'A'},1:{port:1,owner:'B'},2:{port:2,owner:'C'}},
  colonies:[{port:0,nation:'B',stage:4},{port:1,nation:'A',stage:2},{port:2,nation:'A',stage:3}]
});
test('only visits to foreign strategic ports count, including in sandbox',()=>{
 const s=fixture();s.sandbox=true;
 assert.deepEqual(strategyChoices(s,[0,99],'A',0,'').overseas,[]);
 assert.deepEqual(strategyChoices(s,[0,1,1,2,99],'A',0,'').overseas.map(x=>x.port),[1,2]);
});
test('editing a nation cannot change a valid diplomatic target or mutate a save',()=>{
 const s=fixture(),before=structuredClone(s);
 assert.equal(strategyChoices(s,[0],'B',0,'C').counterpart.id,'C');
 assert.deepEqual(before,s);
});
test('self or stale diplomatic target falls back to a visited foreign sovereign',()=>{
 for(const partner of ['A','missing',''])assert.equal(strategyChoices(fixture(),[0,2],'A',0,partner).counterpart.id,'C');
});
test('governor scope follows draft nation, stage and port zero',()=>{
 const s=fixture();
 assert.equal(strategyChoices(s,[],'A',1,'').governorPort.port,2);
 assert.equal(strategyChoices(s,[],'B',2,'').governorPort.port,0);
 assert.equal(strategyChoices(s,[],'C',0,'').governorPort,undefined);
 s.colonies[2].stage=1;assert.equal(strategyChoices(s,[],'A',2,'').governorPort,undefined);
});
test('trade rights require relations and an agreement, exploration does not',()=>{
 assert.deepEqual(colonyStep(undefined),{cost:0,issue:''});
 assert.deepEqual(colonyStep({stage:0}),{cost:10000000,issue:''});
 for(const r of [undefined,{value:19,treaty:'access'},{value:20,treaty:'none'}])assert.equal(colonyStep({stage:1},r).issue,'access');
 for(const treaty of ['access','trade','alliance'])assert.deepEqual(colonyStep({stage:1},{value:20,treaty}),{cost:20000000,issue:''});
});
test('autonomy needs governor, at least 30 supplies and unrest below 30',()=>{
 const c={stage:3,governor:true,supplies:30,unrest:29},r={value:20,treaty:'trade'};
 assert.deepEqual(colonyStep(c,r),{cost:40000000,issue:''});
 for(const [change,why] of [[{governor:false},'governor'],[{supplies:29},'supplies'],[{unrest:30},'unrest'],[{stage:4},'maximum']])assert.equal(colonyStep({...c,...change},r).issue,why);
});
test('independence requires governor or minister and a live lease',()=>{
 const c={stage:4,governor:true,supplies:50,unrest:19,leaseUntil:12},r={value:60,treaty:'alliance'};
 for(const role of ['governor','minister'])assert.equal(independenceIssue(c,role,r,11,false),'');
 for(const role of ['merchant','privateer','charter','admiral'])assert.equal(independenceIssue(c,role,r,11,false),'governor');
 for(const [changes,why] of [[{leaseUntil:11},'renew'],[{supplies:49},'supplies'],[{unrest:20},'unrest'],[{governor:false},'governor'],[{stage:3},'autonomy']])assert.equal(independenceIssue({...c,...changes},'minister',r,11,false),why);
 for(const changes of [{value:59},{treaty:'trade'}])assert.equal(independenceIssue(c,'minister',{...r,...changes},11,false),'alliance');
 assert.equal(independenceIssue(c,'minister',r,11,true),'established');
});
test('global lock status is separate from rank and from strategy time',()=>{
 const f=strategyBusyReason;
 assert.equal(f(true,false,false,true,false),'raid');assert.equal(f(false,true,false,true,false),'siege');
 assert.equal(f(false,false,true,true,true),'pending');assert.equal(f(false,false,false,false,true),'connecting');
 assert.equal(f(false,false,false,true,true),'saving');assert.equal(f(false,false,false,true,false),'');
});
test('new high-priority messages are available in every game language',()=>{
 for(const locale of ['ko-KR','en-GB','es-ES','ja-JP','zh-CN','de-DE','fr-FR']){
  for(const key of ['change','start','visit','local','noOffice','blocked','pending','saving','connecting','raid','siege'])assert.ok(strategyLabels(locale)(key).length>0);
 }
});
