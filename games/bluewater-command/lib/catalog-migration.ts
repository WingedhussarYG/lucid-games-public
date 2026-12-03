import remap from './catalog-migration-data.json';
import {CATALOG_VERSION} from './modern-designs';
import type {GameState} from './state';
import type {Ship} from './naval';

export const modernShipId=(id:string)=>(remap as Record<string,string>)[id]||id;
const rekey=<T,>(values:Record<string,T>|undefined)=>Object.fromEntries(Object.entries(values||{}).map(([id,value])=>[modernShipId(id),value]));

export function migrateCatalog(state:GameState,catalog:Ship[]){
 if((state.catalogVersion||1)>=CATALOG_VERSION)return;
 // Map all keys into a new object at once. Cyclic tier permutations must never
 // overwrite another paid hull, upgrade or loadout.
 for(const fleet of [state.progress,state.devProgress]){
  const p=fleet.modern;
  p.owned=[...new Set([...p.owned.map(modernShipId),...catalog.filter(s=>s.era==='modern'&&s.tier===1).map(s=>s.id)])];
  p.selected=modernShipId(p.selected);
  p.upgrades=rekey(p.upgrades);p.loadouts=rekey(p.loadouts);p.captains=rekey(p.captains);
  p.favorites=(p.favorites||[]).map(modernShipId);
 }
 for(const ledger of Object.values(state.operations||{}))for(const run of ledger.dispatches){
  run.members=run.members.map(m=>({...m,shipId:modernShipId(m.shipId)}));
  if(run.mission.requiredShipId)run.mission.requiredShipId=modernShipId(run.mission.requiredShipId);
 }
 for(const pending of state.pending||[])if(pending.shipIds)pending.shipIds=pending.shipIds.map(modernShipId);
 // Replay inputs use numeric unit IDs, not catalogue IDs. Keep every old ship
 // statistic/name/model snapshot intact; only the reservation key follows its
 // new inventory entry. Existing battle rewards and geometry remain identical.
 if(state.active)state.active={...state.active,ships:state.active.ships.map(s=>({...s,id:modernShipId(s.id)}))};
 state.catalogVersion=CATALOG_VERSION;
}
