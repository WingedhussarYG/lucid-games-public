import test from 'node:test';
import assert from 'node:assert/strict';
import {initial,schema,act} from '../lib/game.ts';
import {gameReady} from './language-fixture.mjs';
import {createGrandStrategy,advanceGrandStrategy,relationFor} from '../lib/grand-strategy.ts';
import {grandStrategySchema} from '../lib/grand-strategy-state.ts';
import {STRATEGY_SCALE,WEEKLY_GIFT,strategyCosts,developmentCost,colonyCost,officeCosts,officeVolumes,officeLevel,giftLeft,worksRevenue,outpostRevenue,outpostUpkeep,convertStrategyEconomy} from '../lib/strategy-costs.ts';
import {nextWeeklyReset} from '../lib/weekly-reset.ts';
import {REPARATION_RATES,reparationQuote} from '../lib/nations.ts';
import {goodsRestriction} from '../lib/economy.ts';
import {marketGoods,products} from '../lib/commodities.ts';
import {ports} from '../lib/world.ts';
const now=1900000000000,spain='스페인';
function world(role='minister',seed=71){
 const s=gameReady(initial());s.seed=seed;const g=s.grandStrategy=createGrandStrategy(s,now);
 g.commission={nation:spain,role,port:null};return {s,g,n:g.nations.find(n=>n.id===spain)};
}
const command=(s,strategy,at=now)=>act(s,{type:'strategy',strategy},()=>.9,at);
const own=s=>s.grandStrategy.nations.find(n=>n.id===spain);
const json=x=>JSON.parse(JSON.stringify(x));
// What a save written before this economy looks like.
function older(s){
 const v=json(s),g=v.grandStrategy;delete g.raids.scale;
 for(const n of g.nations)for(const k of ['treasury','tradeIncome','income','expense'])if(n[k]!==undefined)n[k]=Math.floor(n[k]/STRATEGY_SCALE);
 return v;
}
test('an older save is converted once and never again',()=>{
 const {s}=world(),old=older(s);old.grandStrategy.colonies=[{port:3,nation:spain,stage:2,supplies:50,unrest:0,investment:60000,leaseUntil:12,governor:false}];
 const levels=Object.values(old.grandStrategy.territories).map(t=>t.development),gold=old.gold;
 const first=schema.parse(old);assert.equal(own(first).treasury,60000000);assert.equal(first.grandStrategy.colonies[0].investment,6000000);
 assert.equal(first.gold,gold);assert.deepEqual(Object.values(first.grandStrategy.territories).map(t=>t.development),levels);
 let again=first;for(let i=0;i<4;i++)again=schema.parse(json(again));assert.deepEqual(again,first);
 const rich=older(s);rich.grandStrategy.nations[0].treasury=9e12;assert.equal(schema.parse(rich).grandStrategy.nations[0].treasury,9e12);
 for(const bad of [undefined,null,{},{raids:null}])assert.doesNotThrow(()=>convertStrategyEconomy(bad));
});
test('a visit to an older launcher neither converts twice nor loses gifts and offices',()=>{
 let {s,g}=world();s.gold=1e8;s=command(s,{kind:'donate',amount:1e7});s.grandStrategy.raids['office:c1']=2;
 // Older releases validate the same shape and drop every key they do not know, except inside this record.
 const visited=json(s);visited.grandStrategy=grandStrategySchema.parse({...visited.grandStrategy,somethingNew:1});
 assert.equal('somethingNew' in visited.grandStrategy,false);const back=schema.parse(visited);
 assert.equal(own(back).treasury,own(s).treasury);assert.equal(giftLeft(back.grandStrategy,now),WEEKLY_GIFT-1e7);assert.equal(officeLevel(back.grandStrategy,'c1'),2);
});
test('orders charge the listed amounts to the treasury and nothing to the player',()=>{
 const {s,n}=world(),gold=s.gold;n.treasury=1e9;n.army=n.navy=20;const g=s.grandStrategy,spent=(order,cost)=>{const after=command(s,order);assert.equal(1e9-own(after).treasury,cost,JSON.stringify(order));assert.equal(after.gold,gold);};
 const t=Object.values(g.territories).find(t=>t.owner===spain);t.supply=t.unrest=50;
 for(let level=1;level<5;level++){t.development=level;spent({kind:'develop',port:t.port,work:'infrastructure'},level*1e7);}
 spent({kind:'develop',port:t.port,work:'supply'},1e6);spent({kind:'develop',port:t.port,work:'order'},1.5e6);
 spent({kind:'policy',policy:n.policy==='commerce'?'naval':'commerce'},5e6);g.commission.role='admiral';spent({kind:'recruit',unit:'army'},1.5e6);g.commission.role='minister';
 spent({kind:'diplomacy',nation:'프랑스',treaty:'improve'},1e6);const r=relationFor(g,spain,'프랑스');r.value=80;r.truceUntil=0;
 for(const treaty of ['access','trade','alliance'])spent({kind:'diplomacy',nation:'프랑스',treaty},2e6);
 n.treasury=9999999;t.development=1;assert.throws(()=>command(s,{kind:'develop',port:t.port,work:'infrastructure'}),/국고/);
 assert.deepEqual([0,1,2,3].map(colonyCost),[1e7,2e7,3e7,4e7]);assert.equal(developmentCost(4),4e7);assert.equal(strategyCosts.independence,1e8);
});
test('the weekly donation limit holds for the player, across nations, until Monday',()=>{
 let {s}=world('merchant');s.gold=2e8;assert.equal(giftLeft(s.grandStrategy,now),3e7);
 s=command(s,{kind:'donate',amount:1e7});s=command(s,{kind:'donate',amount:19999999});assert.equal(giftLeft(s.grandStrategy,now),1);
 assert.throws(()=>command(s,{kind:'donate',amount:2}),/한도/);const held=s.gold;
 s=command(s,{kind:'appoint',nation:'프랑스',role:'merchant'});assert.throws(()=>command(s,{kind:'donate',amount:2}),/한도/);assert.equal(s.gold,held);
 s=command(s,{kind:'donate',amount:1});assert.equal(giftLeft(s.grandStrategy,now),0);
 const monday=nextWeeklyReset(now);assert.throws(()=>command(s,{kind:'donate',amount:1},monday-1),/한도/);
 s=schema.parse(json(s));assert.equal(giftLeft(s.grandStrategy,monday),3e7);s=command(s,{kind:'donate',amount:3e7},monday);assert.equal(giftLeft(s.grandStrategy,monday),0);
 assert.throws(()=>command(s,{kind:'donate',amount:1},monday),/한도/);
});
test('half a percent of the money spent on development returns every month',()=>{
 const {s,g,n}=world();n.treasury=1e9;const t=Object.values(g.territories).find(t=>t.owner===spain&&t.development<4);assert.equal(worksRevenue(g,t),0,'the size of a town earns nothing extra');
 const from=t.development,after=command(s,{kind:'develop',port:t.port,work:'infrastructure'}),u=after.grandStrategy.territories[t.port];
 assert.equal(worksRevenue(after.grandStrategy,u),from*50000);assert.equal(worksRevenue(after.grandStrategy,{...u,unrest:90}),0);
 const twin=structuredClone(after);delete twin.grandStrategy.raids[`works:${t.port}`];twin.grandStrategy.territories[t.port].development=from;
 advanceGrandStrategy(after,now,1);advanceGrandStrategy(twin,now,1);assert.ok(own(after).income-own(twin).income>=from*50000);
 const past=structuredClone(g);past.territories[t.port].development=from+1;assert.equal(worksRevenue(past,past.territories[t.port]),from*10000,'levels bought in the old economy count at their old price');
 assert.equal(outpostRevenue({stage:2,investment:3e7},3),0);for(const stage of [3,4])assert.ok(outpostRevenue({stage,investment:stage*(stage+1)*5e6},3)>outpostUpkeep(stage));
});
test('a new company needs the unlocks of its owner, an existing one keeps trading',()=>{
 const {s,g}=world('charter');s.gold=1e9;s.sandbox=false;s.fleets.push({...structuredClone(s.fleets[0]),id:'fleet-2',name:'제2함대',ships:['west-caravel'],flagship:'west-caravel',dispatch:null});s.ownedHulls=['west-caravel'];s.shipPorts['west-caravel']=s.port;s.shipHP['west-caravel']=999;s.shipCrew={...s.shipCrew,'west-caravel':60};
 const from=ports.find(p=>g.territories[p.id]&&marketGoods(p).some(i=>!products[i].sandboxOnly&&/50,000,000/.test(goodsRestriction({...s,port:p.id},i))));
 const good=marketGoods(from).find(i=>/50,000,000/.test(goodsRestriction({...s,port:from.id},i))),to=Object.values(g.territories).find(t=>t.port!==from.id).port;
 assert.throws(()=>command(s,{kind:'companyCreate',fleetId:'fleet-2',from:from.id,to,good,capital:100000}),/고가 교역품/);
 g.companies=[{id:'c1',name:'회사',fleetId:'fleet-2',nation:spain,from:from.id,to,good,capital:5e5,stock:0,basis:0,location:from.id,target:to,arrives:0,km:500,running:false,recall:false,profit:0,trips:0,status:'귀항 완료',ledger:[]}];
 assert.equal(command(s,{kind:'companyManage',company:'c1',work:'resume'}).grandStrategy.companies[0].running,true);
 let after=s;for(let level=1;level<=3;level++){const gold=after.gold;after=command(after,{kind:'companyManage',company:'c1',work:'expand'});assert.equal(gold-after.gold,officeCosts[level-1]);assert.equal(officeLevel(after.grandStrategy,'c1'),level);}
 assert.throws(()=>command(after,{kind:'companyManage',company:'c1',work:'expand'}),/최고 단계/);assert.equal(Math.max(...officeVolumes),2);assert.equal(own(after).treasury,own(s).treasury);
 s.gold=officeCosts[0]-1;assert.throws(()=>command(s,{kind:'companyManage',company:'c1',work:'expand'}),/두카트/);
 assert.equal(officeLevel(command(after,{kind:'companyManage',company:'c1',work:'close'}).grandStrategy,'c1'),0);
});
test('reparations rise with the depth of the enmity, the last step stays affordable',()=>{
 assert.deepEqual([...REPARATION_RATES],[10000000,3000000,1500000,200000]);
 const s=gameReady(initial());let total=0;for(let points=-10000;points<0;points+=1000){s.reputations={'프랑스':points};total+=reparationQuote(s,'프랑스').rate;}assert.equal(total,24100000);
});
