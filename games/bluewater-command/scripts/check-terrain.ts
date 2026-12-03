import assert from 'node:assert/strict';
import {MAPS,LEGACY_MAPS,TERRAIN_VERSION,capturePoints} from '../lib/naval';
import {CATALOG} from '../lib/catalog.server';
import {freshState,newBattle,applyAction} from '../lib/state';
import {createSim,onLand} from '../lib/engine';
import {createSim as createLegacySim} from '../lib/engine-legacy';

const summaries=[];
for(const map of MAPS){
 const config=newBattle(freshState(CATALOG),CATALOG,map.id,3,18242,`terrain-${map.id}`);
 assert.equal(config.terrainVersion,TERRAIN_VERSION);
 const sim=createSim(config);
 assert.equal(sim.map,map);
 assert.deepEqual(sim.zones.map(({x,y})=>({x,y})),capturePoints(map),'preview and battle capture points agree');
 for(const u of sim.units)assert.ok(!onLand(map,u.x,u.y,35),`${map.id}: spawn ${u.id} is clear`);
 for(const z of sim.zones){
  assert.ok(z.x>=155&&z.x<=2245&&z.y>=155&&z.y<=1445,`${map.id}: capture area stays in bounds`);
  assert.ok(!onLand(map,z.x,z.y,155),`${map.id}: capture point has room for ships`);
 }
 // Check the same navigation grid used by AI. Every spawn must reach all zones.
 const cell=(x:number,y:number)=>Math.floor(y/60)*40+Math.floor(x/60);
 const queue=[cell(sim.zones[0].x,sim.zones[0].y)],seen=new Set(queue);
 for(let i=0;i<queue.length;i++){
  const n=queue[i],x=n%40,y=Math.floor(n/40);
  for(const [dx,dy] of [[1,0],[-1,0],[0,1],[0,-1]]){
   const nx=x+dx,ny=y+dy,k=ny*40+nx;
   if(nx>=0&&nx<40&&ny>=0&&ny<27&&!sim.grid[k]&&!seen.has(k)){seen.add(k);queue.push(k);}
  }
 }
 for(const u of sim.units)assert.ok(seen.has(cell(u.x,u.y)),`${map.id}: spawn ${u.id} can navigate to objectives`);
 for(const z of sim.zones)assert.ok(seen.has(cell(z.x,z.y)),`${map.id}: all objectives are connected`);
 const previous={...config};delete previous.terrainVersion;
 const legacy=LEGACY_MAPS.find(m=>m.id===map.id)!;
 assert.equal(createSim(previous).map,legacy,'existing v2 battles retain original terrain');
 assert.equal(createLegacySim(previous).map,legacy,'v1 battle replays retain original terrain');
 summaries.push({map:map.id,terrain:map.terrain,landforms:map.islands.length,zones:sim.zones.map(({x,y})=>[x,y])});
}
assert.equal(MAPS.filter((m,i)=>JSON.stringify(m.islands)!==JSON.stringify(LEGACY_MAPS[i].islands)).length,5);
console.log(JSON.stringify({passed:true,checks:['20 safe spawns on every map','capture areas in water','AI routes connect both teams and objectives','terrain versions retain legacy geometry','preview matches battle objectives'],maps:summaries},null,2));

// Tabs opened before an update must continue to request their original terrain.
for(const terrainVersion of [undefined,TERRAIN_VERSION]){
 const state=freshState(CATALOG);
 applyAction(state,{action:'start',mapId:'malacca',difficulty:3,terrainVersion},CATALOG,false);
 assert.equal(state.active?.terrainVersion,terrainVersion);
 applyAction(state,{action:'resume',terrainVersion},CATALOG,false);
 assert.equal(state.active?.terrainVersion,terrainVersion);
}
console.log('Existing and refreshed client tabs receive matching terrain versions.');
