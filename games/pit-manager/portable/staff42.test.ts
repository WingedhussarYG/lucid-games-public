import assert from 'node:assert/strict';
import {applyStaff,proposals} from '../lib/staff-desk';
import {setDelegation} from '../lib/delegation';
import {DEFAULT_DELEGATION} from '../lib/delegation';
const date='2028-01-13';
function make(mode:string,total:number){
 const r={mode,total,years:0,raise:0};
 const media={season:2028,dispatch:{date,club:'c',items:[],tag:'ok'},press:{active:[{id:'q1',topic:'League',seed:7,year:2028,date,national:false,result:'loss',replies:[]}],fans:40,room:40,budget:4,press:-6,past:[]},articles:['opening','roundup','finance','operation'].map((template,i)=>({id:'a'+i,template,date,read:false,category:['league','world','finance','operations'][i]}))};
 return {career:{mode:'manager'},day:date,teamId:'c',boardTrust:{score:50},managerFeatures:{media},delegation:{...DEFAULT_DELEGATION,rules:{press:r,digest:r}}} as any;
}
const send=(g:any,id:string,allow:boolean)=>setDelegation(g,{response:{id,allow}})??g;
const g=make('manual',10),before=JSON.stringify(g);applyStaff(g);assert.equal(JSON.stringify(g),before);
const h=make('auto',3);applyStaff(h);assert.equal(h.managerFeatures.media.press.active[0].replies.length,0);assert.deepEqual(h.managerFeatures.media.articles.map((a:any)=>a.read),[true,true,false,false]);
h.delegation.rules.press.total=4;applyStaff(h);assert.equal(h.managerFeatures.media.press.active[0].replies.length,4);
const saved=JSON.stringify(h);applyStaff(h);assert.equal(JSON.stringify(h),saved);
for(const change of ['national','pledge','pre','owner','started','expired','changed']){
 const x=make('approve',0),p=proposals(x)[0],q=x.managerFeatures.media.press.active[0];
 if(change==='national'||change==='pledge')q[change]=true;
 if(change==='pre')q.result='pre';if(change==='owner')x.career.mode='owner';if(change==='started')q.replies.push({choice:1});if(change==='expired')x.day='2028-01-14';if(change==='changed')q.topic='other';
 const old=JSON.stringify(x);assert.equal(JSON.stringify(send(x,p.id,true)),old);
}
let a=make('approve',0);const [q,d]=proposals(a);
a=send(a,q.id,true);assert.equal(a.managerFeatures.media.press.active[0].replies.length,4);
a=send(JSON.parse(JSON.stringify(a)),d.id,false);
const frozen=JSON.stringify(a);assert(!proposals(a).length);assert(!a.managerFeatures.media.articles[0].read);
assert.equal(JSON.stringify(send(send(a,q.id,true),d.id,true)),frozen);
assert.equal(a.delegation.decisions.length,2);
console.log('PASS manual, limits, approval, decline, recovery, date, ownership, protected messages');
