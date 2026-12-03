// Navigation outcome tests: actual routes must complete, not merely avoid overlap.
const assert=require('node:assert/strict'),fs=require('fs'),root=require('node:path').resolve(__dirname,'..'),ts=require(root+'/node_modules/typescript');require.extensions['.ts']=(m,f)=>m._compile(ts.transpileModule(fs.readFileSync(f,'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022,esModuleInterop:true}}).outputText,f);
const {CATALOG}=require(root+'/lib/catalog.server.ts'),{createSim,step,neutralInput}=require(root+'/lib/engine.ts'),{hullContact,hullInWater}=require(root+'/lib/ship-collision.ts');
const checks=[];
const idle={...neutralInput(),autoMask:0},auto={...idle,autopilot:true};
function scene(n=2,map='bering'){const ship=CATALOG.find(s=>s.id==='historical-BB-20');const s=createSim({engineVersion:2,physicsVersion:2,terrainVersion:2,id:'nav-fixture',seed:625,mapId:map,difficulty:3,era:'historical',ships:Array.from({length:n+1},()=>({...ship,speed:80,damage:0,gear:{detection:.01}})),aa:0,startedAt:0,sandbox:false,allyCount:n,mode:'pvp'});s.map={...s.map,islands:[]};Object.assign(s.units[n],{x:2200,y:100,speed:0});return s;}
function zone(s,goals){s.zones=goals.map((g,i)=>{const slot=((i*7)%11-5);return {x:g.x-slot*12,y:g.y-slot*14,owner:-1,progress:0,capture:-1};});while(s.zones.length<3)s.zones.push({x:1200,y:300,owner:-1,progress:0,capture:-1});}
function run(name,s,goals,controls,done,limit=900){zone(s,goals);let hits=0,min=Infinity,finished=false,reversed=false;for(let t=0;t<limit;t++){step(s,auto,controls);reversed ||= s.units[0].speed < -2;for(const z of s.zones){z.owner=-1;z.progress=0;}s.result=null;for(const u of s.units){assert.ok(hullInWater(s.map,u),name+' land '+u.id);for(const v of s.units)if(v.id>u.id)assert.ok((hullContact(u,v)?.depth??0)<.081,name+' overlap');}hits+=s.effects.filter(e=>e.kind==='collision'&&e.age<.11).length;min=Math.min(min,Math.hypot(s.units[0].x-s.units[1].x,s.units[0].y-s.units[1].y));if(done(s)){finished=true;break;}}assert.ok(finished,name+' did not make progress');assert.equal(hits,0,name+' should avoid impact');checks.push({name,seconds:s.tick/10,impacts:hits,reversed});}
for(const name of ['head-on','crossing','overtaking']){const s=scene();let goals,done;if(name==='head-on'){Object.assign(s.units[0],{x:700,y:800,angle:0});Object.assign(s.units[1],{x:1700,y:800,angle:Math.PI});goals=[{x:1800,y:800},{x:600,y:800}];done=s=>s.units[0].x>1550&&s.units[1].x<850;}if(name==='crossing'){Object.assign(s.units[0],{x:750,y:800,angle:0});Object.assign(s.units[1],{x:1200,y:350,angle:Math.PI/2});goals=[{x:1800,y:800},{x:1200,y:1350}];done=s=>s.units[0].x>1550&&s.units[1].y>1100;}if(name==='overtaking'){Object.assign(s.units[0],{x:700,y:800,angle:0});Object.assign(s.units[1],{x:1000,y:800,angle:0});s.units[1].ship.speed=25;goals=[{x:2100,y:800},{x:2100,y:820}];done=s=>s.units[0].x>s.units[1].x+140;}run(name,s,goals,{0:auto,1:auto,2:idle},done);}
const shore=scene(1);shore.map.islands=[{x:1200,y:800,rx:250,ry:300,angle:0,seed:7}];Object.assign(shore.units[0],{x:750,y:800,angle:0});while(hullInWater(shore.map,shore.units[0]))shore.units[0].x++;shore.units[0].x-=2;run('bow against island',shore,[{x:1750,y:800}],{0:auto,1:idle},s=>s.units[0].x>1650,1200);
const crowd=scene(6);Object.assign(crowd.units[0],{x:600,y:800,angle:0});for(let i=1;i<=5;i++)Object.assign(crowd.units[i],{x:1100,y:350+i*150,angle:Math.PI/2});run('stationary allied screen',crowd,[{x:1900,y:800}],Object.fromEntries(crowd.units.map((u,i)=>[i,i===0?auto:idle])),s=>s.units[0].x>1650,800);
const chase=scene(1);Object.assign(chase.units[0],{x:400,y:800,angle:0});Object.assign(chase.units[1],{x:1900,y:800,angle:Math.PI});chase.units[0].ship.range=300;chase.units[0].ship.gear.detection=3;run('distant last enemy',chase,[{x:350,y:400}],{0:auto,1:idle},s=>Math.hypot(s.units[0].x-1900,s.units[0].y-800)<300,650);
const tight=scene(1);tight.map.islands=[{x:1100,y:630,rx:400,ry:150,angle:0,seed:3},{x:1100,y:970,rx:400,ry:150,angle:0,seed:3}];Object.assign(tight.units[0],{x:1100,y:800,angle:0});Object.assign(tight.units[1],{x:400,y:800,angle:0});tight.units[0].ship.range=150;tight.units[0].ship.gear.detection=3;assert.ok(hullInWater(tight.map,tight.units[0]));run('reverse out of narrow pocket',tight,[{x:400,y:800}],{0:auto,1:idle},s=>s.units[0].x<700,900);
// A distant contact remains a destination after it leaves the shared sighting.
const memory=scene(1);Object.assign(memory.units[0],{x:400,y:800,angle:0});Object.assign(memory.units[1],{x:1500,y:800,angle:Math.PI});memory.units[0].ship.gear.detection=3;
step(memory,auto,{0:auto,1:idle});const lastSeen={...memory.units[0].nav.contact};memory.units[0].ship.gear.detection=.01;memory.units[1].x=2100;memory.units[1].y=1300;
for(let i=0;i<60;i++)step(memory,auto,{0:auto,1:idle});assert.equal(memory.units[0].nav.mode,'pursuit');assert.deepEqual(memory.units[0].nav.contact,lastSeen);assert.equal(memory.units[0].nav.goal.x,lastSeen.x);assert.ok(memory.units[0].x>600);checks.push({name:'last-known contact pursuit without hidden-position updates'});
// Even a never-spotted final enemy is found by a sweep beyond owned zones.
const search=scene(1);Object.assign(search.units[0],{x:450,y:800,angle:0});Object.assign(search.units[1],{x:2250,y:1400,angle:Math.PI});search.units[0].ship.gear.detection=1;search.units[0].ship.range=350;
run('search remaining enemy across the chart',search,[{x:550,y:800}],{0:auto,1:idle},s=>s.units[0].target===1&&Math.hypot(s.units[0].x-2250,s.units[0].y-1400)<350,1000);
// Shared visibility behind an island must cause a detour, not a stop at range.
const cover=scene(2);cover.map.islands=[{x:1200,y:800,rx:250,ry:300,angle:0,seed:7}];Object.assign(cover.units[0],{x:700,y:800,angle:0});Object.assign(cover.units[1],{x:1800,y:1100,angle:0});Object.assign(cover.units[2],{x:1800,y:800,angle:0});cover.units[0].ship.gear.detection=1;cover.units[1].ship.gear.detection=1;cover.units[0].ship.range=350;
run('pursue team sighting around an island',cover,[{x:750,y:800}],{0:auto,1:idle,2:idle},s=>Math.hypot(s.units[0].x-1800,s.units[0].y-800)<350,850);
// Navigation state, contacts and selected controls must survive a PvP JSON save.
const {freshState,newBattle,applyAction}=require(root+'/lib/state.ts'),{replay}=require(root+'/lib/engine.ts');
const config=newBattle(freshState(CATALOG),CATALOG,'lofoten',3,821,'nav-replay'),original=createSim(config);
for(let i=0;i<280;i++)step(original,auto);const restored=JSON.parse(JSON.stringify(original));restored.sight=new Map();restored.sightTick=-1;
for(let i=0;i<280;i++){step(original,auto);step(restored,auto);}assert.deepEqual(restored.units,JSON.parse(JSON.stringify(original.units)));assert.deepEqual(restored.shots,original.shots);assert.deepEqual(replay(config,[auto],560).units,original.units);checks.push({name:'deterministic replay and persisted PvP continuation'});
// Existing v15 records are deliberately frozen, including their old navigator.
const Module=require('node:module'),child=require('node:child_process');
const oldSource=child.execFileSync('git',['show','bff14408c93d6c256c660381e4b6c0c48aa1974c:lib/engine.ts'],{cwd:root,encoding:'utf8'}).replace('PHYSICS_VERSION,integrateHulls','integrateHulls').replaceAll('===PHYSICS_VERSION','===1');
const legacy=new Module(root+'/lib/navigation-legacy-check.ts');legacy.filename=root+'/lib/navigation-legacy-check.ts';legacy.paths=module.paths;legacy._compile(ts.transpileModule(oldSource,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022,esModuleInterop:true}}).outputText,legacy.filename);
const oldConfig={...config,physicsVersion:1};delete oldConfig.commandVersion;assert.deepEqual(replay(oldConfig,[auto],600).units,legacy.exports.replay(oldConfig,[auto],600).units);
for(const version of [undefined,1,2]){const st=freshState(CATALOG);applyAction(st,{action:'start',mapId:'lofoten',difficulty:3,terrainVersion:2,physicsVersion:version},CATALOG,false);assert.equal(st.active.physicsVersion,version);applyAction(st,{action:'resume',terrainVersion:2,physicsVersion:version},CATALOG,false);assert.equal(st.active.physicsVersion,version);}checks.push({name:'v15 reward replay and old/new client compatibility'});
// Reproduce v15's whole-fleet freeze, then verify the same fleet can progress.
const jamState=freshState(CATALOG);jamState.progress.historical.selected='historical-BB-20';
const jamConfig={...newBattle(jamState,CATALOG,'caribbean',3,625,'global-freeze'),physicsVersion:1},jam=legacy.exports.createSim(jamConfig);let reproduced=false;
for(let tick=0;tick<1000&&!jam.result;tick++){
 const before=structuredClone(jam);legacy.exports.step(jam,{...auto,auto:true});
 if(jam.units.filter(u=>u.hp>0).every(u=>u.x===before.units[u.id].x&&u.y===before.units[u.id].y)&&before.units.some(u=>u.hp>0&&Math.abs(u.speed)>10)){
  const repaired=before;repaired.config.physicsVersion=2;step(repaired,{...auto,auto:true});
  assert.ok(repaired.units.some(u=>u.hp>0&&Math.hypot(u.x-jam.units[u.id].x,u.y-jam.units[u.id].y)>.25),'unrelated ships freeze with jammed contact');
  for(const u of repaired.units)if(u.hp>0){assert.ok(hullInWater(repaired.map,u));for(const v of repaired.units)if(v.id>u.id&&v.hp>0)assert.ok((hullContact(u,v)?.depth??0)<.081);}
  reproduced=true;break;
 }
}
assert.ok(reproduced,'v15 whole-fleet freeze fixture no longer reproduces');checks.push({name:'jammed contact does not freeze the whole fleet'});
if(process.argv.includes('--fleet')){
 const {MAPS}=require(root+'/lib/naval.ts');
 for(const era of ['historical','modern'])for(const map of MAPS){
  const st=freshState(CATALOG);st.era=era;st.progress[era].selected=`${era}-${era==='historical'?'BB':'CV'}-20`;
  const s=createSim(newBattle(st,CATALOG,map.id,3,625,'fleet-progress'));
  const travel=s.units.map(()=>0),stall=s.units.map(()=>0),maxStall=s.units.map(()=>0);
  for(let t=0;t<1000&&!s.result;t++){
   const previous=s.units.map(u=>({x:u.x,y:u.y}));step(s,{...auto,auto:true});
   for(const u of s.units){
    const moved=Math.hypot(u.x-previous[u.id].x,u.y-previous[u.id].y);travel[u.id]+=moved;
    stall[u.id]=u.hp>0&&moved<.05&&u.nav?.mode!=='hold'?stall[u.id]+1:0;maxStall[u.id]=Math.max(maxStall[u.id],stall[u.id]);
    if(u.hp<=0)continue;assert.ok(hullInWater(s.map,u),`${era} ${map.id} coast ${u.id} at ${t}`);
    for(const v of s.units)if(v.id>u.id&&v.hp>0)assert.ok((hullContact(u,v)?.depth??0)<.081,`${era} ${map.id} overlap ${u.id}/${v.id}`);
   }
  }
  assert.ok(travel.every(d=>d>350),`${era} ${map.id} failed to leave spawn: ${travel.map(Math.round)}`);
  assert.ok(maxStall.every(t=>t<150),`${era} ${map.id} prolonged navigation stall: ${maxStall}`);
  assert.ok(s.units.some(u=>u.damage>0));
  const row={name:`${era} ${map.id} T20 fleet`,minimumTravel:Math.round(Math.min(...travel)),maximumStallSeconds:Math.max(...maxStall)/10};checks.push(row);console.log(JSON.stringify(row));
 }
}
console.log(JSON.stringify({passed:true,checks},null,2));
