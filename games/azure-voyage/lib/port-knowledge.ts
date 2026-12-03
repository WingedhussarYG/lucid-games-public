import {ancientPorts,isSecretPort,secretPortReason} from './mythic-ports.ts';
import {serviceCost} from './nations.ts';
import {z} from 'zod';
import {activePorts,admirals,canonicalPort,ports} from './world.ts';
import {fogCell} from './fog.ts';
import {geoKm} from './sea-route.ts';
import type {Game} from './game.ts';
import {capitalNation,nationalTerritories,migrateNationalRoutes,overseasCapital} from './national-routes.ts';

const portIds=z.array(z.number().int().min(0).max(ports.length-1)).max(ports.length);
export const knowledgeFields={ancientCharters:portIds.default([]),ancientQuestDone:portIds.default([]),knowledgeVersion:z.literal(2).default(2),antarcticCharter:z.boolean().default(false),antarcticQuestDone:z.boolean().default(false),knownPorts:portIds.default([]),researchedPorts:portIds.default([])};
const distance=(a:number,b:number)=>geoKm([ports[a].lon,ports[a].lat],[ports[b].lon,ports[b].lat]);
export const regularPorts=activePorts.filter(p=>!isSecretPort(p.id));
const libraries=regularPorts.filter(p=>p.facilities.includes('library')).map(p=>p.id);
// A minimal network of neighbouring libraries keeps ocean/island regions reachable.
// Each document grants only its local catchment and next connected library, not an entire region.
let libraryLinks:Map<number,Set<number>>|undefined;
// Build the research network on first use, not during Worker startup.
function researchLinks(){
 if(libraryLinks)return libraryLinks;
const links=new Map<number,Set<number>>(libraries.map(id=>[id,new Set<number>()]));
const nearest=new Map(libraries.slice(1).map(id=>[id,{from:libraries[0],km:distance(id,libraries[0])}]));
while(nearest.size){
 const [to,edge]=[...nearest].sort((a,b)=>a[1].km-b[1].km||a[0]-b[0])[0];
 links.get(to)!.add(edge.from);links.get(edge.from)!.add(to);nearest.delete(to);
 for(const [id,best] of nearest){const km=distance(id,to);if(km<best.km)nearest.set(id,{from:to,km});}
}
const freeLibraries=libraries.filter(id=>overseasCapital(id)===null),reached=new Set([freeLibraries[0]]);
while(reached.size<freeLibraries.length){let best={from:0,to:0,km:Infinity};for(const from of reached)for(const to of freeLibraries)if(!reached.has(to)){const km=distance(from,to);if(km<best.km)best={from,to,km};}links.get(best.from)!.add(best.to);links.get(best.to)!.add(best.from);reached.add(best.to);}
for(const [from,to]of [['레이캬비크','누크'],['나하','청람도'],['청람도','하갓냐']]){const a=ports.find(p=>p.name===from)!.id,b=ports.find(p=>p.name===to)!.id;links.get(a)?.add(b);}
for(const p of regularPorts){const nearestLibrary=libraries.reduce((a,b)=>distance(p.id,a)<=distance(p.id,b)?a:b);links.get(nearestLibrary)!.add(p.id);}
 return libraryLinks=links;
}
// Local documents reveal a bounded neighbourhood, never the whole continent.
export function chartNeighbours(id:number,research=false){
 const p=ports[canonicalPort(id)];if(!p)return [];
 const ranked=regularPorts.map(q=>({id:q.id,km:geoKm([p.lon,p.lat],[q.lon,q.lat])})).sort((a,b)=>a.km-b.km||a.id-b.id);
 const nation=research?capitalNation(p.id):undefined;
 return [...new Set([...ranked.filter((q,i)=>q.km<=900||i<3).map(q=>q.id),...(research?[...(researchLinks().get(p.id)??[])]:[]),...(nation?nationalTerritories(nation):[])])];
}
export function learnChart(s:Pick<Game,'knownPorts'>,id:number,research=false){const before=new Set(s.knownPorts);const added=chartNeighbours(id,research).filter(p=>!before.has(p));s.knownPorts=[...new Set([...s.knownPorts,...added])];return added;}
export function knownPortIds(s:Pick<Game,'knownPorts'|'visited'|'exploredCells'|'sandbox'|'port'>&Partial<Pick<Game,'antarcticCharter'|'ancientCharters'>>){
 if(s.sandbox)return new Set(activePorts.filter(p=>!secretPortReason(s,p.id)).map(p=>p.id));
 const cells=new Set(s.exploredCells),ids=new Set([...s.knownPorts,...s.visited,s.port]);
 for(const p of regularPorts)if(cells.has(fogCell(p.lon,p.lat)))ids.add(p.id);
 const secret=ports.find(p=>p.name==='집행 전단 임시 주둔 기지')!.id;if(s.antarcticCharter)ids.add(secret);else ids.delete(secret);for(const p of ancientPorts)if(s.ancientCharters?.includes(p.id))ids.add(p.id);else ids.delete(p.id);return ids;
}
export const knowsPort=(s:Game,id:number)=>knownPortIds(s).has(id);
export function migrateKnowledge(v:Record<string,any>){
 if(v.knowledgeVersion!==1&&v.knowledgeVersion!==2){
  v.knownPorts=[...new Set([...(v.visited??[]),v.port??0].map(canonicalPort))];v.researchedPorts=[];
  if(v.admiral!=null&&admirals[v.admiral])learnChart(v as Game,admirals[v.admiral].start);
  if(v.admiral!=null)learnChart(v as Game,v.port??0);
 }
 if(v.knowledgeVersion!==2){
  for(const id of v.researchedPorts??[])if(capitalNation(id))learnChart(v as Game,id,true);
  v.knowledgeVersion=2;
 }
 return migrateNationalRoutes(v);
}
export function chartResearchQuote(s:Game){const known=knownPortIds(s),nation=capitalNation(s.port);return {cost:serviceCost(s,500),nation,ports:chartNeighbours(s.port,true).filter(id=>!known.has(id)),done:s.researchedPorts.includes(s.port)&&!chartNeighbours(s.port,true).some(id=>!known.has(id))};}
