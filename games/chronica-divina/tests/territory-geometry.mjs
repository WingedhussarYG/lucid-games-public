import assert from 'node:assert/strict';
import {readFileSync,writeFileSync,mkdtempSync,rmSync,mkdirSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join,resolve} from 'node:path';
import {pathToFileURL} from 'node:url';
import ts from 'typescript';
const tmp=mkdtempSync(join(tmpdir(),'chronica-footprint-'));
for(const name of ['territory','galaxy-data','cosmos','species','frontier-data','ships'])writeFileSync(join(tmp,name+'.mjs'),ts.transpileModule(readFileSync(new URL(`../lib/${name}.ts`,import.meta.url),'utf8'),{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022}}).outputText.replace(/from ['"]\.\/([\w\/-]+)['"]/g,"from './$1.mjs'"));
const T=await import(pathToFileURL(join(tmp,'territory.mjs'))),G=await import(pathToFileURL(join(tmp,'galaxy-data.mjs')));
const stars=points=>points.map(([x,y],id)=>({id,x,y}));
const cross=(a,b,p)=>(b.x-a.x)*(p.y-a.y)-(b.y-a.y)*(p.x-a.x);
const contains=(polygon,p)=>polygon.length>=3&&polygon.every((a,i)=>cross(a,polygon[(i+1)%polygon.length],p)>=-1e-5);
const covers=(territory,p)=>territory.regions.some(r=>r.pieces.some(c=>contains(c.polygon,p)));
const area=t=>t.regions.reduce((sum,r)=>sum+r.pieces.reduce((n,p)=>n+T.polygonArea(p.polygon),0),0);
const all=systems=>T.buildTerritories(Array(systems.length*3).fill(0),systems);
let passed=0;
function test(name,fn){try{fn();passed++;console.log('PASS',name);}catch(e){process.exitCode=1;console.error('FAIL',name,e.stack);}}
try{
 test('all six galaxy forms bound every claim to the current stars across 72 maps',()=>{
  for(const kind of G.galaxyKinds)for(let seed=1;seed<=12;seed++){
   const galaxy=G.generateGalaxy(seed*719,'ko',kind),systems=galaxy.systems;
   const owners=systems.flatMap(st=>Array(3).fill(st.id%7===0?-1:(st.x<500?0:1)+(st.y<365?0:2)));
   const t=T.buildTerritories(owners,systems);assert.ok(t.radius>0&&t.radius<=72);
   assert.equal(t.regions.flatMap(r=>r.pieces).length,systems.filter(st=>owners[st.id*3]>=0).length);
   for(const region of t.regions){
    assert.ok(!/NaN|Infinity/.test(region.path+region.border));
    for(const piece of region.pieces){
     const st=systems[piece.system];assert.ok(contains(piece.polygon,st));assert.ok(T.polygonArea(piece.polygon)>0);
     for(const p of piece.polygon){
      assert.ok(p.x>=-1e-6&&p.x<=1000+1e-6&&p.y>=-1e-6&&p.y<=730+1e-6);
      const distance=Math.hypot(p.x-st.x,p.y-st.y);assert.ok(distance<=t.radius+1e-6);
      for(const other of systems)assert.ok(distance<=Math.hypot(p.x-other.x,p.y-other.y)+1e-5,'claim crossed a nearer star');
     }
    }
    assert.ok(region.labels.every(label=>region.pieces.some(p=>contains(p.polygon,label))));
   }
   for(const st of systems.filter(st=>owners[st.id*3]<0))assert.ok(!covers(t,st),'neutral star was claimed');
  }
 });
 test('a ring keeps its empty centre and outer space unclaimed',()=>{
  const systems=stars(Array.from({length:32},(_,i)=>[500+240*Math.cos(i*Math.PI/16),365+240*Math.sin(i*Math.PI/16)])),t=all(systems);
  for(const p of [{x:500,y:365},{x:600,y:365},{x:500,y:465},{x:20,y:365}])assert.ok(!covers(t,p));
  systems.forEach(st=>assert.ok(covers(t,st)));
 });
 test('thin and disconnected stellar distributions do not fill an old ellipse or bridge empty gaps',()=>{
  const disc=stars(Array.from({length:24},(_,i)=>[200+i*25,365+(i%2)*20])),t=all(disc);
  assert.ok(!covers(t,{x:500,y:250}));assert.ok(!covers(t,{x:500,y:500}));
  const islands=stars([[170,200],[200,200],[170,230],[200,230],[800,500],[830,500],[800,530],[830,530]]),split=all(islands);
  assert.ok(!covers(split,{x:500,y:365}));assert.equal(split.regions[0].labels.length,2);
 });
 test('territory translates and scales with the actual map geometry',()=>{
  const original=stars(Array.from({length:16},(_,i)=>[200+(i%4)*30,200+Math.floor(i/4)*30]));
  const shifted=original.map(st=>({...st,x:st.x+370,y:st.y+200}));
  const smaller=original.map(st=>({...st,x:500+(st.x-200)*.5,y:400+(st.y-200)*.5}));
  const a=all(original),b=all(shifted),c=all(smaller);
  assert.ok(Math.abs(area(a)-area(b))<1e-6);assert.ok(Math.abs(area(c)/area(a)-.25)<1e-8);
  assert.equal(c.radius,a.radius*.5);assert.ok(!covers(b,original[0]));
  assert.notEqual(T.territoryGeometryKey(original),T.territoryGeometryKey(shifted));
 });
 test('adjacent claims merge their common border and mixed systems preserve exact areas',()=>{
  const systems=stars([[300,365],[360,365]]),t=all(systems);
  assert.equal(t.regions[0].labels.length,1);
  const segments=[...t.regions[0].border.matchAll(/M([\d.]+),([\d.]+)L([\d.]+),([\d.]+)/g)];
  assert.ok(segments.length);assert.ok(!segments.some(m=>+m[1]===330&&+m[3]===330),'shared border was rendered');
  const owned=T.buildTerritories([0,0,0,-1,-1,-1],systems),mixed=T.buildTerritories([0,1,2,-1,-1,-1],systems);
  assert.equal(mixed.regions.length,3);assert.ok(Math.abs(area(owned)-area(mixed))<1e-6);
  const neutral=T.buildTerritories([0,1,-1,-1,-1,-1],systems);assert.ok(area(neutral)<area(owned));
 });
 test('edge systems retain territory inside the viewport and zero-area pieces never make invalid labels',()=>{
  const systems=stars([[5,5],[995,725],[5,725],[995,5]]),t=all(systems);
  assert.equal(t.regions[0].pieces.length,4);
  for(const piece of t.regions[0].pieces){assert.ok(contains(piece.polygon,systems[piece.system]));assert.ok(piece.polygon.every(p=>p.x>=-1e-6&&p.y>=-1e-6&&p.x<=1000+1e-6&&p.y<=730+1e-6));}
  const empty=T.buildTerritories([],[]);assert.deepEqual(empty.regions,[]);
 });
 test('serialized maps, legacy saves, conquest and interleaved accounts keep independent geometry',()=>{
  const galaxy=G.generateGalaxy(77),owners=Array(192).fill(0),before=T.buildTerritories(owners,galaxy.systems),snapshot=JSON.stringify(before);
  assert.deepEqual(T.buildTerritories(owners,JSON.parse(JSON.stringify(galaxy.systems))),before);
  for(let seed=0;seed<12;seed++)all(G.generateGalaxy(seed).systems);
  assert.deepEqual(T.buildTerritories(owners,galaxy.systems),before);
  owners[0]=1;owners[1]=1;owners[2]=1;const conquered=T.buildTerritories(owners,galaxy.systems);
  assert.deepEqual(conquered.regions.find(r=>r.owner===1).pieces[0].polygon,before.regions[0].pieces.find(p=>p.system===0).polygon);
  assert.equal(JSON.stringify(before),snapshot);const legacy=all(G.legacyGalaxy.systems);assert.equal(legacy.regions[0].pieces.length,64);
 });
 const renderAt=process.argv.indexOf('--render-dir');
 if(renderAt>=0){
  const directory=resolve(process.argv[renderAt+1]);mkdirSync(directory,{recursive:true});const colours=['#77cfb5','#d5a4f4','#e6b36d','#76b8e8'];
  for(const kind of G.galaxyKinds){
   const galaxy=G.generateGalaxy(719,'ko',kind),systems=galaxy.systems;
   const owners=systems.flatMap(st=>Array(3).fill((st.x<500?0:1)+(st.y<365?0:2))),t=T.buildTerritories(owners,systems);
   const svg=`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1000 730" width="1000" height="730"><rect width="1000" height="730" fill="#060d18"/><text x="24" y="36" fill="#dbe9fa" font-family="sans-serif" font-size="24">${kind} · current stellar footprint</text>${t.regions.map(r=>`<path d="${r.path}" fill="${colours[r.owner]}" fill-opacity=".24"/><path d="${r.border}" fill="none" stroke="${colours[r.owner]}" stroke-width="1.35"/>`).join('')}${galaxy.lanes.map(([a,b])=>`<path d="M${systems[a].x},${systems[a].y}L${systems[b].x},${systems[b].y}" stroke="#9aaec6" opacity=".22"/>`).join('')}${systems.map(st=>`<circle cx="${st.x}" cy="${st.y}" r="4" fill="${colours[owners[st.id*3]]}"/>`).join('')}</svg>`;
   writeFileSync(join(directory,kind+'.svg'),svg);
  }
  console.log('Rendered six galaxy territory SVGs:',directory);
 }
 console.log(`${passed} territory geometry regression checks passed.`);
}finally{rmSync(tmp,{recursive:true,force:true});}
