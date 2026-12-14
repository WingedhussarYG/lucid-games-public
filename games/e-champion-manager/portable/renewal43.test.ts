import fs from 'node:fs';
import assert from 'node:assert/strict';
import {review43,pending43} from '../lib/market-offers';
import {rulesOf} from '../lib/mandate';
import {respond} from '../lib/staff-desk';
import {assignNumber as assign} from '../lib/squad-number';import {createCareer} from '../lib/engine';
import {CLUBS} from '../lib/catalog';
const g:any=createCareer({club:CLUBS[3].id,mode:'manager',manager:'QA',national:null,sandbox:true,slot:1});
const own=g.players.filter((p:any)=>p.team===g.club);
own.forEach((p:any)=>p.contractEnd=new Date(Date.UTC(g.year,0,20+g.day)).toISOString().slice(0,10));

assert.ok(own.length>1);
const [a,b]=own;a.number=25;b.number=26;
assign(g,a.id,26);assert.equal(a.number,26);assert.equal(b.number,25);
assert.throws(()=>assign(g,a.id,100));assert.throws(()=>assign(g,'outsider',3));
g.balance=1e12;g.cash=1e12;g.teams?.forEach((t:any)=>t.budget=1e12);
const rule={mode:'approve',agent:'director',years:3,raise:5000,total:1e13};
g.delegation={v:1,cashFloor:0,rules:rulesOf({renew:rule})};
assert.equal(g.delegation.rules.renew.agent,'director');
assert.ok(!g.delegation.rules.sign);
const pending=pending43(g);assert.ok(pending.length>0);
const first=pending[0];review43(g);assert.ok(!g.delegation.decisions);
respond(g,{id:first.id,allow:false});assert.equal(g.delegation.decisions[0].reason,'declined');
assert.ok(!pending43(g).some(x=>x.id===first.id));
const next=pending43(g)[0];if(next){
 const approval=structuredClone(g);respond(approval,{id:next.id,allow:true});
 assert.ok(['sent','auto'].includes(approval.delegation.decisions[0].reason),JSON.stringify(approval.delegation.decisions[0]));
 const copy=JSON.stringify(approval.delegation);respond(approval,{id:next.id,allow:true});assert.equal(JSON.stringify(approval.delegation),copy);
}
g.delegation.rules.renew={...rule,agent:'scout',mode:'auto',total:0};
review43(g);assert.equal(g.delegation.decisions[0].reason,'limit');
g.delegation.rules.renew.total=1e13;review43(g);
assert.ok(['sent','auto'].includes(g.delegation.decisions[0].reason),JSON.stringify(g.delegation.decisions[0]));
const saved=JSON.parse(JSON.stringify(g));
assert.equal((saved.players||saved.drivers).find((p:any)=>p.id===a.id).number,26);
assert.equal(rulesOf(saved.delegation.rules).renew?.agent,'scout');
console.log('PASS assignment, swap, invalid, delegated, decline, duplicate, limits, approval, auto, reload');
