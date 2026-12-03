import test from 'node:test';
import assert from 'node:assert/strict';
import {GameConnection,GameRequestError} from '../lib/game-connection.ts';

const snap=(revision,gold=8000)=>({state:{gold,saveControl:{lastActionRevision:revision,resetRevision:0,receipts:[]}},revision,serverNow:Date.now()});
const deferred=()=>{let resolve;const promise=new Promise(r=>{resolve=r;});return {promise,resolve};};
const options={retryDelayMs:0,timeoutMs:1000,newId:()=> 'test-request-0001'};

test('a pending poll finishes before the action and supplies its latest revision',async()=>{
 const poll=deferred(),requests=[];let getCount=0;
 const connection=new GameConnection('/api/game',{...options,request:async(_url,init)=>{
  requests.push(init.method);
  if(init.method==='GET')return ++getCount===1?Response.json(snap(1)):poll.promise;
  assert.equal(JSON.parse(init.body).revision,2);return Response.json(snap(3,7500));
 }});
 await connection.refresh();const first=connection.refresh(),coalesced=connection.refresh();assert.equal(first,coalesced);
 const action=connection.act({type:'bank',mode:'deposit',qty:500});
 assert.deepEqual(requests,['GET','GET']);poll.resolve(Response.json(snap(2)));await first;await action;
 assert.deepEqual(requests,['GET','GET','POST']);assert.equal(connection.snapshot.state.gold,7500);
});

test('lost or non-JSON responses retry the exact same command instead of a second purchase',async()=>{
 let posts=0,balance=8000;const bodies=[];
 const connection=new GameConnection('/api/game',{...options,request:async(_url,init)=>{
  if(init.method==='GET')return Response.json(snap(1,balance));
  posts++;bodies.push(init.body);
  if(posts===1){balance-=500;throw new TypeError('response lost after commit');}
  return Response.json({...snap(2,balance),operation:{id:JSON.parse(init.body).requestId,type:'bank',message:'500 두카트 예금',replayed:true}});
 }});
 await connection.refresh();const saved=await connection.act({type:'bank',mode:'deposit',qty:500});
 assert.equal(posts,2);assert.equal(bodies[0],bodies[1]);assert.equal(saved.state.gold,7500);assert.equal(saved.operation.replayed,true);assert.equal(connection.hasPendingAction,false);
 let reads=0;const recovering=new GameConnection('/api/game',{...options,request:async()=>++reads===1?new Response('<html>temporary gateway error</html>',{status:502}):Response.json(snap(8))});
 assert.equal((await recovering.refresh()).revision,8);assert.equal(reads,2);
});

test('uncertain writes stay pending, block new actions and recover using their original ID',async()=>{
 let online=false;const bodies=[];
 const connection=new GameConnection('/api/game',{...options,request:async(_url,init)=>{
  if(init.method==='GET')return Response.json(snap(3));
  bodies.push(init.body);if(!online)throw new TypeError('offline');return Response.json(snap(4,7500));
 }});
 await connection.refresh();await assert.rejects(connection.act({type:'bank',mode:'deposit',qty:500}),GameRequestError);
 assert.equal(connection.hasPendingAction,true);await assert.rejects(connection.act({type:'bank',mode:'deposit',qty:500}));assert.equal(bodies.length,2);
 online=true;await connection.refresh();assert.equal(bodies.length,3);assert.ok(bodies.every(b=>b===bodies[0]));assert.equal(connection.hasPendingAction,false);assert.equal(connection.snapshot.revision,4);
});

test('another tab action is never blindly retried and stale read responses cannot rewind state',async()=>{
 let revision=5,posts=0;
 const connection=new GameConnection('/api/game',{...options,request:async(_url,init)=>{
  if(init.method==='GET')return Response.json(snap(revision));
  posts++;return Response.json({error:'다른 창에서 변경됨',code:'SAVE_CHANGED'},{status:409});
 }});
 await connection.refresh();await assert.rejects(connection.act({type:'reset',confirmed:true}),e=>e.status===409&&!e.retryable);
 assert.equal(posts,1);assert.equal(connection.hasPendingAction,false);
 revision=8;await connection.refresh();revision=6;assert.equal((await connection.refresh()).revision,8);
});

test('timeouts release the connection and authentication errors are not retried',async()=>{
 let attempts=0;
 const connection=new GameConnection('/api/game',{...options,timeoutMs:5,request:async(_url,init)=>{
  attempts++;return new Promise((_resolve,reject)=>init.signal.addEventListener('abort',()=>reject(new DOMException('Timed out','AbortError'))));
 }});
 await assert.rejects(connection.refresh(),GameRequestError);assert.equal(attempts,2);
 let authCalls=0;const auth=new GameConnection('/api/game',{...options,request:async()=>{authCalls++;return Response.json({error:'계정 로그인이 필요합니다.'},{status:401});}});
 await assert.rejects(auth.refresh(),e=>e.status===401&&!e.retryable);assert.equal(authCalls,1);
});

test('route preparation stays distinct from a connection failure and retries only the original action',async()=>{
 let ready=false;const bodies=[];
 const connection=new GameConnection('/api/game',{...options,request:async(_url,init)=>{
  if(init.method==='GET')return Response.json(snap(7));
  bodies.push(init.body);
  return ready?Response.json(snap(8)):Response.json({error:'Preparing routes',code:'ROUTES_PREPARING'},{status:503});
 }});
 await connection.refresh();
 await assert.rejects(connection.act({type:'sellCargo'}),e=>e.code==='ROUTES_PREPARING'&&e.retryable);
 assert.equal(connection.hasPendingAction,true);ready=true;await connection.refresh();
 assert.equal(bodies.length,3);assert.ok(bodies.every(body=>body===bodies[0]));assert.equal(connection.hasPendingAction,false);
});

test('a slow write has its own deadline and does not start an overlapping retry',async()=>{
 let posts=0;
 const connection=new GameConnection('/api/game',{...options,timeoutMs:5,writeTimeoutMs:200,request:async(_url,init)=>{
  if(init.method==='GET')return Response.json(snap(1));
  posts++;await new Promise((resolve,reject)=>{const timer=setTimeout(resolve,30);init.signal.addEventListener('abort',()=>{clearTimeout(timer);reject(Error('aborted'));});});
  return Response.json(snap(2));
 }});
 await connection.refresh();await connection.act({type:'supplies'});assert.equal(posts,1);assert.equal(connection.hasPendingAction,false);
});
