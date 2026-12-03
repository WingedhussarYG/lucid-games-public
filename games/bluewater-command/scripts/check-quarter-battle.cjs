// Isolated deterministic engine tests; no accounts, network or hosted state.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),ts=require('typescript');
require.extensions['.ts']=(mod,file)=>mod._compile(ts.transpileModule(fs.readFileSync(file,'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022,esModuleInterop:true}}).outputText,file);
const {CATALOG}=require('../lib/catalog.server.ts'),{MAPS}=require('../lib/naval.ts');
const {createSim,step,replay,neutralInput}=require('../lib/engine.ts');
const {PHYSICS_VERSION,hullContact,hullInWater,integrateHulls}=require('../lib/ship-collision.ts');
const {shipGeometry}=require('../lib/ship-geometry.ts');
const {worldToScreen,screenToWorld}=require('../lib/battle-view.ts');
const {pickTarget}=require('../lib/render.ts');
const {freshState,newBattle,applyAction}=require('../lib/state.ts');
const checks=[],command={...neutralInput(),autoMask:0,throttle:1};
for(const scale of [.25,.65,1,1.8,3.5])for(const x of [0,123.45,1200,2400])for(const y of [0,987.6,1600]){const p={x,y},c={x:-600,y:121.2,scale},r=screenToWorld(worldToScreen(p,c),c);assert.ok(Math.hypot(r.x-x,r.y-y)<1e-9);}
checks.push('quarter projection and pointer inverse at five zoom levels');
const models=CATALOG.map(s=>JSON.stringify(shipGeometry(s)));assert.equal(new Set(models).size,200);
for(const s of CATALOG){const g=shipGeometry(s);assert.ok(g.length>40&&g.width>5&&g.bridgeHeight>0);}
checks.push('200 distinct, stable class geometries');
function scene(ids=['historical-BB-20','historical-DD-20']){const config={engineVersion:2,physicsVersion:PHYSICS_VERSION,terrainVersion:2,id:'collision-fixture',seed:121,mapId:'channel',difficulty:3,era:'historical',ships:ids.map(id=>({...CATALOG.find(s=>s.id===id),speed:90})),aa:0,startedAt:0,sandbox:false,allyCount:ids.length/2,mode:'pvp'};const s=createSim(config);s.map={...s.map,islands:[]};return s;}
function clear(s){for(const u of s.units){assert.ok(hullInWater(s.map,u),`hull ${u.id} enters terrain/bounds at ${s.tick}`);for(const v of s.units)if(v.id>u.id&&v.hp>0&&u.hp>0)assert.ok((hullContact(u,v)?.depth??0)<.081,`hulls ${u.id}/${v.id} overlap at ${s.tick}`);}}
for(const [name,a,b,controls] of [
 ['head-on',{x:900,y:800,angle:0,speed:75},{x:1110,y:800,angle:Math.PI,speed:75},[command,command]],
 ['crossing',{x:900,y:800,angle:0,speed:85},{x:1030,y:670,angle:Math.PI/2,speed:85},[command,command]],
 ['overtaking',{x:900,y:800,angle:0,speed:90},{x:1050,y:800,angle:0,speed:15},[command,{...command,throttle:.17}]],
 ['reverse',{x:900,y:800,angle:Math.PI,speed:-30},{x:1090,y:800,angle:0,speed:-30},[{...command,throttle:-.35},{...command,throttle:-.35}]],
 ['turning broadside',{x:1000,y:700,angle:0,speed:25},{x:1000,y:775,angle:Math.PI,speed:25},[{...command,turn:1},{...command,turn:1}]],
]){const s=scene();Object.assign(s.units[0],a);Object.assign(s.units[1],b);let contact=false;for(let t=0;t<150;t++){step(s,command,{0:controls[0],1:controls[1]});clear(s);contact ||= s.effects.some(e=>e.kind==='collision');}if(name==='head-on'){assert.ok(contact);assert.ok(s.units[0].x<s.units[1].x);assert.ok(s.units.some(u=>Math.abs(u.speed)<60));}checks.push(name+' collision');}
const fast=scene(['modern-DD-20','modern-FF-20']);Object.assign(fast.units[0],{x:800,y:800,angle:0,speed:500});Object.assign(fast.units[1],{x:1050,y:800,angle:Math.PI,speed:500});const before=fast.units.map(u=>({x:u.x,y:u.y,angle:u.angle}));fast.units[0].x=1100;fast.units[1].x=750;integrateHulls(fast,before);clear(fast);assert.ok(fast.units[0].x<fast.units[1].x);checks.push('swept hulls cannot tunnel during a large timestep');
const crowded=scene(Array.from({length:8},(_,i)=>i%2?'modern-CV-20':'historical-BB-20'));crowded.units.forEach((u,i)=>{const a=i*Math.PI/4;Object.assign(u,{x:1200+Math.cos(a)*250,y:800+Math.sin(a)*250,angle:a+Math.PI,speed:70});});const controls=Object.fromEntries(crowded.units.map(u=>[u.id,command]));for(let i=0;i<150;i++){step(crowded,command,controls);clear(crowded);}checks.push('eight converging heavy hulls stay separated');
const edge=scene();Object.assign(edge.units[0],{x:80,y:760,angle:Math.PI,speed:80});Object.assign(edge.units[1],{x:200,y:800,angle:Math.PI,speed:80});for(let i=0;i<100;i++){step(edge,command,{0:command,1:command});clear(edge);}checks.push('pushing at a map boundary remains inside water');
const picker=scene();Object.assign(picker.units[0],{x:1000,y:800,angle:0});Object.assign(picker.units[1],{x:1300,y:800,angle:Math.PI/4});const cam={x:-600,y:200,scale:1.5};assert.equal(pickTarget(picker,worldToScreen(picker.units[1],cam,5),cam)?.id,1);assert.equal(pickTarget(picker,{x:0,y:0},cam),undefined);checks.push('quarter-view enemy picking hits hulls, not old top-view coordinates');
for(const era of ['historical','modern'])for(const map of MAPS){const state=freshState(CATALOG);state.era=era;state.progress[era].selected=`${era}-${era==='historical'?'BB':'CV'}-20`;const c=newBattle(state,CATALOG,map.id,3,625,'map-test'),s=createSim(c);clear(s);for(let i=0;i<450&&!s.result;i++){step(s,{...command,auto:true,autopilot:true});clear(s);}}
checks.push('all 8 maps × both eras: T20 fleet spawn, navigation, coasts and collisions');
const c=newBattle(freshState(CATALOG),CATALOG,'channel',3,681,'replay-test'),input={...command,auto:true,autopilot:true},live=createSim(c);for(let i=0;i<600&&!live.result;i++)step(live,input);const playback=replay(c,[input],live.tick);assert.deepEqual(playback.units,live.units);assert.deepEqual(playback.shots,live.shots);checks.push('new collision simulation is identical to server reward replay');
for(const version of [undefined,PHYSICS_VERSION]){const state=freshState(CATALOG);applyAction(state,{action:'start',mapId:'channel',difficulty:3,terrainVersion:2,physicsVersion:version},CATALOG,false);assert.equal(state.active.physicsVersion,version);applyAction(state,{action:'resume',terrainVersion:2,physicsVersion:version},CATALOG,false);assert.equal(state.active.physicsVersion,version);}
checks.push('old client tabs and resumed battles retain their physics version');
console.log(JSON.stringify({passed:true,checks},null,2));
