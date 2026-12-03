import {OFFICERS,type Era,type FleetProgress,type Ship} from './naval';
import {applyPublicRenames} from './public-renames';
import {migrateCatalog} from './catalog-migration';
import type {GameState} from './state';
const eras:Era[]=['historical','modern'];
// JSON save migration: preserve paid officers and old IDs, share recruitment
// across eras, and keep normal/sandbox ownership completely separate.
export function normalizeProgress(state:GameState,catalog:Ship[]){
 applyPublicRenames(state);
 migrateCatalog(state,catalog);
 for(const mode of ['normal','sandbox'] as const){
  const fleet=mode==='sandbox'?state.devProgress:state.progress;
  const hired=mode==='sandbox'?OFFICERS.map(o=>o.id):[...new Set(eras.flatMap(era=>fleet[era].officers))];
  const validCaptains=new Set(OFFICERS.filter(o=>o.type==='captain').map(o=>o.id));
  const assignments=eras.flatMap(era=>Object.entries(fleet[era].captains).map(([shipId,id])=>({era,shipId,id})));
  const selected=new Set(eras.map(era=>fleet[era].selected));
  assignments.sort((a,b)=>Number(selected.has(b.shipId))-Number(selected.has(a.shipId)));
  const seen=new Set<string>();
  for(const {era,shipId,id} of assignments){if(seen.has(id)||!validCaptains.has(id)||!hired.includes(id))delete fleet[era].captains[shipId];else seen.add(id);}
  for(const era of eras){const p=fleet[era];p.officers=[...hired];p.favorites=[...new Set(p.favorites||[])].filter(id=>p.owned.includes(id)&&catalog.some(sh=>sh.id===id&&sh.era===era));}
 }
 return state;
}
export function recruitOfficer(fleet:Record<Era,FleetProgress>,payer:FleetProgress,id:string){
 const o=OFFICERS.find(o=>o.id===id)!;
 if(Object.values(fleet).some(p=>p.officers.includes(id)))return;
 if(payer.dollars<o.price)throw new Error('달러가 부족합니다.');
 payer.dollars-=o.price;for(const p of Object.values(fleet))p.officers.push(id);
}
