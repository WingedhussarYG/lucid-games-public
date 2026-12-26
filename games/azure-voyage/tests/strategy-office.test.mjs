import test from 'node:test';
import assert from 'node:assert/strict';
import {initial,act,schema,advanceVoyage} from '../lib/game.ts';
import {strategyRoles,PLAYER_STATE} from '../lib/grand-strategy-state.ts';
import {leavingSummary,previousOffice} from '../lib/strategy-guidance.ts';
import {startRuler,rulerNations,assertRule,confineRule,splitSave,joinSave} from '../lib/ruler-record.ts';
import {strategyLabels} from '../components/game/strategy-labels.ts';
const T=1900000000000;
const go=(s,strategy,now=T)=>act(s,{type:'strategy',strategy},()=>.5,now);
const start=(sandbox=false)=>{const s=initial();s.sandbox=sandbox;s.seed=4242;return go(s,{kind:'enable'});};
const post=(port,nation,extra={})=>({port,nation,stage:3,supplies:50,unrest:0,investment:0,leaseUntil:12,governor:false,...extra});
const world=s=>{const {commission,previous,events,colonies,...rest}=s.grandStrategy;return {rest,colonies:colonies.map(({governor,...c})=>c),gold:s.gold};};

test('role changes inside one nation are free, immediate and remember one office',()=>{
 let s=start();const before=world(s);
 for(const role of ['privateer','charter','admiral','minister'])s=go(s,{kind:'appoint',nation:'포르투갈',role});
 assert.deepEqual(world(s),before);
 assert.deepEqual(s.grandStrategy.previous,{nation:'포르투갈',role:'admiral',port:null});
 const events=s.grandStrategy.events.length;s=go(s,{kind:'appoint',nation:'포르투갈',role:'minister'});
 assert.deepEqual(s.grandStrategy.previous,{nation:'포르투갈',role:'admiral',port:null},'choosing the current role again keeps the history');
 assert.equal(s.grandStrategy.events.length,events);
});
test('returning swaps the office only and never rolls anything back',()=>{
 let s=start();s=go(s,{kind:'appoint',nation:'포르투갈',role:'minister'});s=go(s,{kind:'appoint',nation:'프랑스',role:'charter',month:0});
 s=go(s,{kind:'mission',work:'accept',mission:'trade'});s=go(s,{kind:'step',months:2});s.gold+=777;
 const before=world(s);s=go(s,{kind:'return',month:2});
 assert.deepEqual(s.grandStrategy.commission,{nation:'포르투갈',role:'minister',port:null});assert.deepEqual(world(s),before);
 assert.deepEqual(s.grandStrategy.previous,{nation:'프랑스',role:'charter',port:null});
 assert.equal(schema.parse(JSON.parse(JSON.stringify(s))).grandStrategy.previous.nation,'프랑스');
});
test('failed commands leave the history untouched and old saves have none',()=>{
 let s=start();assert.equal(s.grandStrategy.previous,undefined);assert.equal(previousOffice(s.grandStrategy),null);
 assert.throws(()=>go(s,{kind:'return'}),/직전 직책이 없습니다/);
 s=go(s,{kind:'appoint',nation:'포르투갈',role:'charter'});const kept=structuredClone(s);
 for(const bad of [{kind:'appoint',nation:'프랑스',role:'sovereign'},{kind:'appoint',nation:'없는 나라',role:'minister'},{kind:'appoint',nation:'포르투갈',role:'governor',port:3},{kind:'appoint',nation:'프랑스',role:'minister',month:5}])assert.throws(()=>go(s,bad));
 assert.deepEqual(s,kept);
});
test('a governor returns to the old post, picks a new one, or is sent to build one',()=>{
 let s=start();s.grandStrategy.colonies=[post(0,'스페인'),post(5,'스페인'),post(7,'포르투갈')];
 s=go(s,{kind:'appoint',nation:'스페인',role:'governor',port:0});s=go(s,{kind:'appoint',nation:'스페인',role:'minister'});
 assert.deepEqual(previousOffice(s.grandStrategy),{nation:'스페인',role:'governor',port:0,issue:''});
 assert.equal(go(s,{kind:'return'}).grandStrategy.commission.port,0,'port 0 is a real port');
 const demoted=structuredClone(s);demoted.grandStrategy.colonies[0].stage=1;
 assert.equal(previousOffice(demoted.grandStrategy).issue,'choose');assert.throws(()=>go(demoted,{kind:'return'}),/새 관할 거점/);
 assert.throws(()=>go(demoted,{kind:'return',port:7}),/새 관할 거점/,'a post of another nation is not a substitute');
 const moved=go(demoted,{kind:'return',port:5});assert.equal(moved.grandStrategy.commission.port,5);assert.equal(moved.grandStrategy.colonies[1].governor,true);
 demoted.grandStrategy.colonies.splice(1,1);assert.equal(previousOffice(demoted.grandStrategy).issue,'post');assert.throws(()=>go(demoted,{kind:'return'}),/먼저 교역 거점/);
});
test('a post demoted and rebuilt under the same governor can be taken again',()=>{
 let s=start();s.grandStrategy.colonies=[post(0,'포르투갈')];s=go(s,{kind:'appoint',nation:'포르투갈',role:'governor',port:0});
 const previous=s.grandStrategy.previous;s.grandStrategy.colonies[0].governor=false;
 s=go(s,{kind:'appoint',nation:'포르투갈',role:'governor',port:0});assert.equal(s.grandStrategy.colonies[0].governor,true);assert.deepEqual(s.grandStrategy.previous,previous);
});
test('leaving summary uses live missions, remaining leases and both sides of a war',()=>{
 const s=start(),g=s.grandStrategy;g.month=10;assert.deepEqual(leavingSummary(g),{missions:0,leases:[],opponents:[]});
 const m=(nation,expires,claimed=false)=>({id:nation+expires+claimed,nation,kind:'trade',start:0,goal:1,reward:1,expires,claimed});
 g.missions=[m('포르투갈',11),m('포르투갈',12),m('포르투갈',10),m('포르투갈',20,true),m('프랑스',20)];
 g.colonies=[post(1,'포르투갈',{leaseUntil:11}),post(2,'포르투갈',{leaseUntil:10}),post(3,'포르투갈',{leaseUntil:9}),post(4,'프랑스')];
 const w=(a,b)=>({id:a+b,a,b,started:0,score:0,target:null});g.wars=[w('포르투갈','오스만'),w('영국','프랑스'),w('프랑스','포르투갈')];
 assert.deepEqual(leavingSummary(g),{missions:2,leases:[{port:1,months:1},{port:2,months:0},{port:3,months:0}],opponents:['오스만','프랑스']});
});
test('a settlement between the summary and the order asks for a new confirmation',()=>{
 const s=start(),later=T+300000;
 assert.throws(()=>go(s,{kind:'appoint',nation:'프랑스',role:'minister',month:0},later),e=>e.status===409);
 assert.equal(go(s,{kind:'appoint',nation:'프랑스',role:'minister',month:0},later-1).grandStrategy.commission.nation,'프랑스');
 assert.equal(go(s,{kind:'appoint',nation:'포르투갈',role:'minister',month:0},later).grandStrategy.commission.role,'minister','same-nation changes never wait');
});
test('independence keeps its conditions, records the old office and allows a return',()=>{
 const ready=()=>{const s=start(),g=s.grandStrategy;const t=Object.values(g.territories).find(t=>t.owner==='스페인');g.colonies=[post(t.port,'포르투갈',{stage:4,governor:true,supplies:50,unrest:19,leaseUntil:12})];g.commission={nation:'포르투갈',role:'governor',port:t.port};const r=g.relations.find(r=>[r.a,r.b].includes('포르투갈')&&[r.a,r.b].includes('스페인'));r.value=60;r.treaty='alliance';g.nations.find(n=>n.id==='포르투갈').treasury=100000000;return {s,port:t.port,r};};
 for(const spoil of [({s})=>s.grandStrategy.colonies[0].supplies=49,({s})=>s.grandStrategy.colonies[0].unrest=20,({s})=>s.grandStrategy.colonies[0].leaseUntil=0,({s})=>s.grandStrategy.colonies[0].governor=false,({s})=>s.grandStrategy.colonies[0].stage=3,({r})=>r.value=59,({r})=>r.treaty='trade',({s})=>s.grandStrategy.nations.find(n=>n.id==='포르투갈').treasury=99999999,({s})=>{s.grandStrategy.commission={nation:'포르투갈',role:'admiral',port:null};}]){
  const f=ready();spoil(f);assert.throws(()=>go(f.s,{kind:'independence',port:f.port}));
 }
 const f=ready();let s=go(f.s,{kind:'independence',port:f.port});
 assert.equal(s.grandStrategy.commission.nation,PLAYER_STATE);assert.deepEqual(s.grandStrategy.previous,{nation:'포르투갈',role:'governor',port:f.port});
 assert.equal(previousOffice(s.grandStrategy).issue,'post','the post became the new state');
 s=go(s,{kind:'appoint',nation:'포르투갈',role:'minister'});s=go(s,{kind:'return'});assert.deepEqual(s.grandStrategy.commission,{nation:PLAYER_STATE,role:'sovereign',port:null});
});
test('only a ruler record can seat the player on an existing throne',()=>{
 for(const sandbox of [false,true])assert.throws(()=>go(start(sandbox),{kind:'appoint',nation:'프랑스',role:'sovereign'}),/독립국 통치자/);
 let s=startRuler('프랑스',T);assert.equal(s.sandbox,true);assert.deepEqual(s.grandStrategy.commission,{nation:'프랑스',role:'sovereign',port:null});
 assert.throws(()=>go(s,{kind:'appoint',nation:'스페인',role:'sovereign'}));
 s=go(s,{kind:'appoint',nation:'스페인',role:'minister'});s=go(s,{kind:'return'});assert.equal(s.grandStrategy.commission.role,'sovereign');
 for(const bad of ['없는 나라',PLAYER_STATE,'집행 전단','동남아시아 현지국',undefined,7])assert.throws(()=>startRuler(bad,T));
 assert.ok(rulerNations(s.grandStrategy).length>=20);
});
test('restored or edited data cannot carry a throne into another record',()=>{
 const ruler=startRuler('프랑스',T);
 assert.throws(()=>assertRule(ruler,'main'));assert.throws(()=>assertRule(ruler,'ruler','스페인'));assert.doesNotThrow(()=>assertRule(ruler,'ruler','프랑스'));
 const forged=start(true);forged.grandStrategy.commission={nation:'프랑스',role:'sovereign',port:null};assert.throws(()=>assertRule(forged,'main'));assert.throws(()=>assertRule(forged,'ruler'));
 const marked=structuredClone(ruler);confineRule(marked,'main');assert.equal(marked.grandStrategy.ruler,undefined);assert.equal(marked.grandStrategy.commission.role,'minister');
 const past=start();past.grandStrategy.previous={nation:'프랑스',role:'sovereign',port:null};confineRule(past,'main');assert.equal(past.grandStrategy.previous,null);
 const main=start(true),round=splitSave(JSON.parse(JSON.stringify(joinSave(main,ruler))));
 assert.equal(JSON.stringify(round.main),JSON.stringify(main));assert.equal(JSON.stringify(round.ruler),JSON.stringify(ruler));
});
test('the AI decides nothing for the player-ruled nation while other nations carry on',()=>{
 const seen={approached:0,trade:0,wars:0,policies:0};
 for(const value of [60,-60])for(let seed=1;seed<=6;seed++){
  let s=startRuler('프랑스',T);const g=s.grandStrategy,own='프랑스',mine=r=>[r.a,r.b].includes(own);
  g.seed=seed;for(const r of g.relations)r.value=value;
  // Neighbours choose the first foreign port of their region: put a French one first, so they do meet the player.
  for(const t of Object.values(g.territories))if(t.port<12)t.owner=own;
  const first=structuredClone(g);
  for(let i=0;i<6;i++){
   const before=s.grandStrategy.nations.find(n=>n.id===own);s=go(s,{kind:'step',months:3});
   const h=s.grandStrategy,f=h.nations.find(n=>n.id===own);
   assert.equal(f.policy,'balanced');assert.ok(!h.wars.some(w=>w.a===own),'no war is declared in the player\'s name');
   assert.ok(h.relations.filter(mine).every(r=>r.treaty==='none'),'no treaty is signed in the player\'s name');
   if(!h.wars.some(w=>w.b===own)){assert.equal(f.army,before.army,'no troops are raised');assert.equal(f.navy,before.navy);}
   assert.ok(f.income>0&&f.treasury!==before.treasury,'the monthly economy still settles');
  }
  const h=s.grandStrategy;
  seen.approached+=h.relations.some((r,i)=>mine(r)&&r.value!==first.relations[i]?.value);
  seen.trade+=h.relations.some(r=>!mine(r)&&r.treaty==='trade');seen.wars+=h.events.some(e=>e.text.includes('전쟁 발발'));
  seen.policies+=h.nations.some((n,i)=>n.active&&n.id!==own&&n.policy!==first.nations[i].policy);
 }
 for(const [what,times] of Object.entries(seen))assert.ok(times>0,what);
});
test('a war of the player-ruled nation ends only by the player, even while serving elsewhere',()=>{
 for(const [a,b] of [['프랑스','오스만'],['오스만','프랑스']]){
  let s=startRuler('프랑스',T);s.seed=s.grandStrategy.seed=1000;const target=Object.values(s.grandStrategy.territories).find(t=>t.owner===b).port;
  s.grandStrategy.wars=[{id:'w',a,b,started:0,score:90,target},{id:'x',a:'스웨덴',b:'러시아',started:0,score:90,target:null}];
  s=go(s,{kind:'appoint',nation:'스페인',role:'merchant'});for(let i=0;i<5;i++)s=go(s,{kind:'step',months:3});
  assert.ok(s.grandStrategy.wars.some(w=>w.id==='w'));assert.ok(!s.grandStrategy.wars.some(w=>w.id==='x'));
  s=go(s,{kind:'return'});s=go(s,{kind:'peace',war:'w',terms:'white'});assert.ok(!s.grandStrategy.wars.some(w=>w.id==='w'));
 }
});
test('normal records keep the previous AI schedule exactly',()=>{
 // A minister already shields the nation from quarterly policy; a merchant does not.
 let s=start();const seen=new Set();for(let i=0;i<8;i++){s=go(s,{kind:'step',months:3});seen.add(s.grandStrategy.nations.find(n=>n.id==='포르투갈').policy);}
 assert.ok(seen.size>1);
});
test('new interface text exists in all seven languages',()=>{
 for(const locale of ['ko-KR','en-GB','es-ES','ja-JP','zh-CN','de-DE','fr-FR'])for(const key of ['back','backNote','backPost','backAuthority','path','free','leaving','openMissions','lease','months','wars','nothing','rule','ruleOpen','ruleManage','ruleLeave','ruleNote','ruleNation','ruleReplace','ruleKept','ruleActive','resume']){
  const text=strategyLabels(locale)(key);assert.ok(text);if(locale!=='ko-KR')assert.ok(!/[가-힣]/.test(text),`${locale} ${key}`);
 }
});
