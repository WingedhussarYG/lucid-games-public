import {serviceCost as v28Cost,buildPrice as v28Build} from '../lib/nations.ts';
import {gameReady} from './language-fixture.mjs';
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {initial,schema,act,advanceVoyage,price,sailingSpeed} from '../lib/game.ts';
import {ports,portId} from '../lib/world.ts';
import {nationIds,sovereigns,portNation,reputationTier,changeReputation,changeNationality,reputation,tariffs,admiralLevel,averageAdmiralLevel,facilitiesBlocked,WEEK_MS,protectionRemaining,buildPrice} from '../lib/nations.ts';
import {investmentBoard,globalInvestmentBoard,recordNationalInvestment} from '../lib/national-investment.ts';
import {nearbyFleets,seaPosition,ambushProbability,planAmbush,beginEncounter,territorialWaters,AMBUSH_COOLDOWN} from '../lib/encounters.ts';
import {activeFleet,fleetPower} from '../lib/fleets.ts';
import {accountLevel,availableGoods,goodsRestriction,buildRestriction,dividendQuote} from '../lib/economy.ts';
import {marketGoods,specialty} from '../lib/commodities.ts';
import {hullById,hulls} from '../lib/ships.ts';
import {geoKm} from '../lib/sea-route.ts';
import {voyageMotion} from '../lib/wind.ts';
const T=1900000000000,rng=()=>.5;
function at(s,name){s=gameReady(s);s.port=portId(name);activeFleet(s).port=s.port;activeFleet(s).ships.forEach(id=>s.shipPorts[id]=s.port);return schema.parse(s);}
function voyage(){return act({...initial(),knownPorts:[portId('런던')],level:3,hp:140,shipHP:{legacy:140},shipCrew:{legacy:120},seed:127,food:12,water:12},{type:'sail',index:portId('런던')},rng,T);}

test('nationality migration preserves account XP, independent investments and admiral history',()=>{
 const old=initial();old.admiral=4;old.ownedAdmirals=[4,0];old.xp=25000;old.invested={0:40000};old.gold=6000;old.bank=1234;delete old.nationality;delete old.admiralXp;delete old.nationalInvestments;
 const s=schema.parse(old);assert.equal(s.nationality,'독립');assert.equal(s.xp,25000);assert.equal(s.admiralXp[4],25000);assert.equal(admiralLevel(s,0),1);assert.equal(s.bank,1234);assert.deepEqual(s.nationalInvestments[0],{'독립':40000});assert.equal(s.reputations['독립'],undefined);assert.deepEqual(schema.parse(s),s);
});
test('all twelve nationalities and nine reputation tiers have exact inclusive boundaries',()=>{
 assert.equal(nationIds.length,12);assert.equal(sovereigns.length,11);
 for(const [v,t] of [[-10000,0],[-9001,0],[-9000,1],[-6001,1],[-6000,2],[-3001,2],[-3000,3],[-2000,3],[-1000,3],[-999,4],[0,4],[999,4],[1000,5],[2999,5],[3000,6],[6000,7],[8999,7],[9000,8],[10000,8]])assert.equal(reputationTier(v),t,String(v));
});
test('nationality changes use a server-time week, departure floor, joining cap and homeland betrayal exception',()=>{
 let s=act(initial(),{type:'nationality',index:3},rng,T);assert.equal(s.nationality,'스페인');assert.equal(reputation(s,'스페인'),1500);
 assert.throws(()=>act(s,{type:'nationality',index:4},rng,T+WEEK_MS-1),/7일/);s.reputations['포르투갈']=8500;
 s=act(s,{type:'nationality',index:4},rng,T+WEEK_MS);assert.equal(reputation(s,'스페인'),0);assert.equal(reputation(s,'포르투갈'),8999);
 changeReputation(s,'포르투갈',-10000,'의뢰 취소');assert.equal(reputation(s,'포르투갈'),0);
 changeReputation(s,'포르투갈',-3500,'자국 공격',true);assert.equal(reputation(s,'포르투갈'),-3500);
 changeReputation(s,'포르투갈',-180,'의뢰 취소');assert.equal(reputation(s,'포르투갈'),-3500,'ordinary losses do not deepen betrayal below neutral');
 s=act(s,{type:'nationality',index:0},rng,T+2*WEEK_MS);assert.equal(reputation(s,'포르투갈'),-3500,'leaving cannot wash away a betrayal');assert.equal(s.nationality,'독립');
});
test('only selectable historic nations own territories, with three pirate strongholds',()=>{
 for(const [name,n] of [['베네치아','베네치아'],['리스본','포르투갈'],['고아','포르투갈'],['마카오','포르투갈'],['세비야','스페인'],['마닐라','스페인'],['런던','잉글랜드'],['나소','해적'],['포트로열','해적'],['베이징','중국'],['한양','한국'],['나가사키','일본'],['바그다드','오스만'],['암스테르담','네덜란드'],['퀘벡','프랑스'],['제노바','독립'],['팀북투','독립'],['아르한겔스크','독립']])assert.equal(portNation(portId(name)),n,name);
 assert.equal(ports.filter(p=>portNation(p.id)==='해적').length,4);assert.ok(ports.some(p=>portNation(p.id)==='독립'));
});
test('tariffs materially change both prices with nationality and reputation without buy-sell arbitrage',()=>{
 const foreign=initial(),home={...foreign,nationality:'포르투갈'};assert.equal(tariffs(foreign).rate,.30);assert.equal(tariffs(home).rate,.10);assert.ok(price(foreign,0)>price(home,0)*1.15);assert.ok(price(home,0,true)>price(foreign,0,true)*1.2);
 const ally={...foreign,reputations:{'포르투갈':9000}};assert.ok(price(ally,0)<price(foreign,0));
 for(const n of nationIds)for(const rep of [-10000,0,1000,3000,6000,10000])for(const money of [0,100000])for(const admiral of [null,1,9]){const s={...foreign,nationality:n,admiral,invested:{0:money},reputations:{'포르투갈':rep},crew:[1]};for(const i of marketGoods(ports[0]))assert.ok(price(s,i,true)<price(s,i));}
});
test('reputation unlocks commodities and foreign high-tier ships; hostile facilities cannot be bypassed',()=>{
 let s={...initial(),gold:1e8,xp:1e6};const local=marketGoods(ports[0]),h=hulls.find(h=>h.tier===7&&!h.id.startsWith('charter-'));
 assert.ok(goodsRestriction(s,local[3]));assert.ok(buildRestriction(s,h));s.reputations={'포르투갈':1000};assert.ok(availableGoods(s).includes(local[3]));s.reputations['포르투갈']=3000;assert.equal(buildRestriction(s,h),'');s.reputations['포르투갈']=6000;s.invested[s.port]=50000000;assert.ok(availableGoods(s).includes(specialty(ports[0])));
 s.reputations['포르투갈']=-1000;assert.ok(facilitiesBlocked(s));for(const action of [{type:'trade',index:0},{type:'bank',qty:1,mode:'deposit'},{type:'work'},{type:'invest',qty:200000},{type:'repairFleet'}])assert.throws(()=>act(s,action,rng,T),/평판/);
 assert.ok(act({...s,food:0},{type:'supply'},rng,T).food>0);assert.ok(act(s,{type:'sail',index:portId('세비야')},rng,T).voyage,'hostile ports never trap a fleet');
});
test('base national effects apply from level one and mastery is not granted early',()=>{
 const base={...initial(),hp:50,shipHP:{legacy:50},xp:0},foreign=tariffs(base).rate;
 for(const n of ['베네치아','네덜란드','중국','오스만'])assert.equal(tariffs({...base,nationality:n}).rate,foreign,n);
 assert.ok(sailingSpeed({...base,nationality:'포르투갈'})>sailingSpeed(base));
 assert.equal(sailingSpeed({...base,nationality:'잉글랜드'}),sailingSpeed(base));
 for(const n of ['스페인','잉글랜드','일본','한국'])assert.ok(fleetPower({...base,nationality:n})>fleetPower(base),n);
 for(const n of ['프랑스','네덜란드'])assert.ok(buildPrice({...base,nationality:n},10000)<buildPrice(base,10000),n);
 assert.equal(buildPrice({...base,nationality:'오스만'},10000),buildPrice(base,10000));
});
test('investment and trade grow the commanding admiral while reserve officers receive no XP',()=>{
 let s=act(initial(),{type:'admiral',index:0},rng,T);s.ownedAdmirals.push(4);s.gold=1e7;const before=s.admiralXp[0]||0;s=act(s,{type:'invest',qty:200000},rng,T);assert.equal(s.admiralXp[0]||0,before+Math.floor(200000/15));const investedXp=s.admiralXp[0];assert.ok(accountLevel(s)>1);
 s=act(s,{type:'trade',index:0,qty:10},rng,T);s=act(s,{type:'trade',index:0,qty:10,mode:'sell'},rng,T);assert.equal(s.admiralXp[0],investedXp+10);assert.equal(s.admiralXp[4]||0,0);
 s=act(s,{type:'switchadmiral',index:4},rng,T);s=act(s,{type:'trade',index:0,qty:5},rng,T);s=act(s,{type:'trade',index:0,qty:5,mode:'sell'},rng,T);assert.equal(s.admiralXp[4],5);assert.equal(s.admiralXp[0],investedXp+12);
});
test('trade, repeatable guild contracts, cancellations and daily plaza work alter territorial reputation',()=>{
 let s=gameReady();s=act(s,{type:'guildAccept',mode:'trade'},rng,T);s.tradeVolume+=20000;s=act(s,{type:'guildClaim'},rng,T);assert.equal(reputation(s,'포르투갈'),250);assert.equal(s.guildJob,null);assert.throws(()=>act(s,{type:'guildClaim'},rng,T),/발급/);
 s=act(s,{type:'guildAccept',mode:'hunt'},rng,T+60000);s=act(s,{type:'guildCancel'},rng,T+60000);assert.equal(reputation(s,'포르투갈'),70);
 s=act(s,{type:'work'},rng,T+60000);assert.equal(reputation(s,'포르투갈'),105);assert.throws(()=>act(s,{type:'work'},rng,T+60000),/24시간/);assert.equal(reputation(s,'포르투갈'),105);
 s=act(s,{type:'cancelQuest',index:0},rng,T);assert.equal(s.questContracts[0].status,'cancelled');s.visited=[0,1,2];assert.throws(()=>act(s,{type:'claim',index:0},rng,T),/다시 수락/);s=act(s,{type:'acceptQuest',index:0},rng,T);s=act(s,{type:'claim',index:0},rng,T);assert.equal(s.claimed.includes(0),true);
});
test('AI aggregate stays within 70%, updates by wall time and cannot affect player unlocks/dividends',()=>{
 let s=at({...initial(),gold:1e9},'팀북투');s=act(s,{type:'invest',qty:1e8},rng,T);const snapshot=JSON.stringify(s),q=dividendQuote({...s,day:s.day+30},s.port);let changed=false,prev='';
 for(const elapsed of [0,60000,120000,86400000,86400000*100]){const b=investmentBoard(s,s.port,T+elapsed);assert.equal(b.rows.reduce((v,r)=>v+r.ai,0),b.budget);assert.ok(b.budget<=s.invested[s.port]*.7);const allocation=JSON.stringify(b.rows);if(prev&&prev!==allocation)changed=true;prev=allocation;assert.deepEqual(dividendQuote({...s,day:s.day+30},s.port),q);}
 assert.ok(changed);assert.equal(JSON.stringify(s),snapshot);assert.ok(investmentBoard(s,portId('제노바'),T+86400000).budget>0);assert.ok(investmentBoard(s,0,T+86400000).budget>0);assert.equal(globalInvestmentBoard(s,T).length,11);
});
test('national investment credit stays with its original nationality and territorial gain is half competitive loss',()=>{
 let s=at({...initial(),gold:1e9,nationality:'프랑스',nationalityStartGranted:true},'팀북투');s=act(s,{type:'invest',qty:1e8},rng,T);s=act(s,{type:'nationality',index:4},rng,T);s=act(s,{type:'invest',qty:1e6},rng,T);assert.equal(s.nationalInvestments[s.port]['프랑스'],1e8);assert.equal(s.nationalInvestments[s.port]['포르투갈'],1e6);assert.equal(reputation(s,'프랑스'),-10);
 let home=initial();home.invested[0]=1e8;recordNationalInvestment(home,1e6,T);assert.equal(reputation(home,'포르투갈'),5);
});
test('incoming attack probability is bounded and decreases with power, account level and average admiral level',()=>{
 const s=initial(),p=ambushProbability(s);assert.ok(p>0&&p<=.2);assert.ok(ambushProbability({...s,xp:1e6})<p);assert.ok(ambushProbability({...s,admiral:0,ownedAdmirals:[0],admiralXp:{0:1e6}})<p);assert.ok(ambushProbability({...s,level:5})<p);
 for(const hp of [1,10,100])for(const xp of [0,250,1e9])assert.ok(ambushProbability({...s,hp,xp})<=.2);
 let calls=0;assert.equal(planAmbush({...s,lastAmbushAt:T},10,()=>{calls++;return 0;},T+AMBUSH_COOLDOWN-1),null);assert.equal(calls,0);
});
test('nearby contacts move with real route position, persist through polling, and include national fleets',()=>{
 const s=voyage(),a=nearbyFleets(s,T+1000),same=nearbyFleets(schema.parse(s),T+1000),later=advanceVoyage(s,T+30000),b=nearbyFleets(later,T+30000);assert.deepEqual(a,same);assert.ok(a.length);assert.notDeepEqual(a,b);assert.ok(a.some(c=>c.nation==='해적'));assert.ok(a.some(c=>c.nation==='포르투갈'));assert.ok(a.every(c=>c.distance<=550));assert.throws(()=>act(s,{type:'hunt',contactId:'invented'},rng,T+1000),/포착 목록/);
});
test('manual at-sea battle pauses position and supplies, then resumes without backwards movement',()=>{
 let s=voyage();const atTime=T+4500,c=nearbyFleets(s,atTime).find(c=>c.nation==='해적'),before=seaPosition(s,atTime),food=s.food,day=s.day;
 s=act(s,{type:'hunt',contactId:c.id},rng,atTime);assert.ok(s.battle);assert.equal(s.voyage.pausedAt,atTime);s=advanceVoyage(s,atTime+10000);assert.ok(geoKm(before,seaPosition(s,atTime+10000))<1e-6);assert.equal(s.food,food);assert.equal(s.day,day);
 const ends=s.battle.endsAt;s=advanceVoyage(s,ends);assert.equal(s.battle,null);assert.ok(geoKm(before,seaPosition(s,ends))<1e-6);assert.equal(s.food,food);const resume=s.voyage;s=advanceVoyage(s,ends+6000);assert.equal(s.food,food-1);assert.ok(voyageMotion(s.voyage,ends+6000).fraction>voyageMotion(resume,ends).fraction);
});
test('own-national fleet attacks break homeland protection, while pirates have no pirate reputation penalty',()=>{
 let s=voyage();s.nationality='포르투갈';s.reputations={'포르투갈':1000};const c=nearbyFleets(s,T+1000).find(c=>c.nation==='포르투갈');s=act(s,{type:'hunt',contactId:c.id},rng,T+1000);assert.equal(reputation(s,'포르투갈'),-2500);s=act(s,{type:'combat',mode:'escape'},rng,T+2000);assert.equal(reputation(s,'포르투갈'),-2500);
 let pirate={...initial(),nationality:'해적',reputations:{'해적':1500}};pirate=act(pirate,{type:'hunt',index:0},()=>0,T);pirate=advanceVoyage(pirate,T+24000);assert.equal(reputation(pirate,'해적'),1500);assert.equal(reputation(pirate,'포르투갈'),180);
});
test('ambush is processed once, refusal consumes one charge, toggling never refills, and UTC daily reset works',()=>{
 let s=voyage();s.voyage.ambush={trigger:1,handled:false,seed:0};s=act(s,{type:'protection',mode:'on'},rng,T);const food=s.food;s=advanceVoyage(s,T+10000);assert.equal(s.battle,null);assert.equal(s.protectionUsed,1);assert.equal(s.food,food-1);const again=advanceVoyage(s,T+10000);assert.equal(again.protectionUsed,1);s=act(s,{type:'protection',mode:'off'},rng,T+11000);s=act(s,{type:'protection',mode:'on'},rng,T+11000);assert.equal(s.protectionUsed,1);assert.throws(()=>act(s,{type:'hunt',contactId:nearbyFleets(s,T+11000)[0].id},rng,T+11000),/거부권/);assert.equal(protectionRemaining(s,s.protectionResetAt),10);
 s=advanceVoyage(s,s.protectionResetAt);assert.equal(s.protectionUsed,0);
});
test('offline and repeated polling resolve the same saved ambush and losses with no duplicated battle rewards',()=>{
 const s=voyage();s.voyage.ambush={trigger:1,handled:false,seed:17};const end=T+70000;
 const offline=advanceVoyage(s,end);let online=s;for(let t=T+1000;t<=end;t+=1000)online=advanceVoyage(online,t);
 for(const key of ['gold','hp','food','water','xp','wins','day','reputations','shipCrew','pendingLoss'])assert.deepEqual(offline[key],online[key],key);
 // Independently started encounters receive unique replay-protection IDs; their results must match.
 assert.ok(offline.lastBattle.id);assert.ok(online.lastBattle.id);
 assert.deepEqual({...offline.lastBattle,id:null},{...online.lastBattle,id:null});
 const again=advanceVoyage(offline,end);assert.equal(again.lastBattle.id,offline.lastBattle.id);assert.equal(again.gold,offline.gold);assert.equal(offline.voyage?.ambush.handled,true);
});
