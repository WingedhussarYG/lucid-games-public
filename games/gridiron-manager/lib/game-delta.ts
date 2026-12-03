import type {Game} from './football-types';

const collections=['players','teams','fixtures'] as const;
type Collection=typeof collections[number];
type Row={id:string;[key:string]:unknown};
type RowChange={id:string;set:Record<string,unknown>;unset:string[]};
type CollectionDelta={changes:RowChange[];removed:string[];order?:string[]};
export type GameDelta={format:'gridiron-delta-1';baseRevision:string;fields:Record<string,unknown>;unset:string[];collections:Record<Collection,CollectionDelta>};
const equal=(a:unknown,b:unknown)=>a===b||(typeof a==='object'&&typeof b==='object'&&JSON.stringify(a)===JSON.stringify(b));

function diffRows(before:readonly Row[],after:readonly Row[]):CollectionDelta{
 if(before===after)return {changes:[],removed:[]};
 const old=new Map(before.map(row=>[row.id,row])),changes:RowChange[]=[];
 for(const row of after){
  const previous=old.get(row.id);old.delete(row.id);
  if(previous===row)continue;
  const set:Record<string,unknown>={},unset:string[]=[];
  for(const key of Object.keys(row))if(row[key]!==undefined&&(!previous||!equal(previous[key],row[key])))set[key]=row[key];
  if(previous)for(const key of Object.keys(previous))if(row[key]===undefined)unset.push(key);
  if(Object.keys(set).length||unset.length)changes.push({id:row.id,set,unset});
 }
 const reordered=before.length!==after.length||before.some((row,i)=>row.id!==after[i]?.id);
 return {changes,removed:[...old.keys()],...(reordered?{order:after.map(row=>row.id)}:{})};
}

export function createGameDelta(before:Game,after:Game,baseRevision:string):GameDelta{
 const fields=Object.fromEntries(Object.entries(after).filter(([key])=>!collections.includes(key as Collection)));
 const unset=Object.keys(before).filter(key=>(after as unknown as Record<string,unknown>)[key]===undefined);
 return {format:'gridiron-delta-1',baseRevision,fields,unset,collections:Object.fromEntries(collections.map(key=>[key,diffRows(before[key] as unknown as Row[],after[key] as unknown as Row[])])) as Record<Collection,CollectionDelta>};
}

function applyRows(before:readonly Row[],delta:CollectionDelta):Row[]{
 if(!delta.changes.length&&!delta.removed.length&&!delta.order)return before as Row[];
 const rows=new Map(before.map(row=>[row.id,row]));
 for(const id of delta.removed)rows.delete(id);
 for(const change of delta.changes){
  const row={...rows.get(change.id),...change.set} as Row;
  for(const key of change.unset)delete row[key];
  if(row.id!==change.id)throw Error('Invalid game delta');
  rows.set(change.id,row);
 }
 if(!delta.order)return [...rows.values()];
 if(delta.order.length!==rows.size||new Set(delta.order).size!==rows.size)throw Error('Invalid game delta order');
 return delta.order.map(id=>{const row=rows.get(id);if(!row)throw Error('Missing game delta row');return row;});
}

export function applyGameDelta(base:Game,revision:string,delta:GameDelta):Game{
 if(delta.format!=='gridiron-delta-1'||delta.baseRevision!==revision)throw Error('Game delta revision mismatch');
 const result={...base,...delta.fields} as unknown as Record<string,unknown>;
 for(const key of delta.unset)delete result[key];
 for(const key of collections)result[key]=applyRows(base[key] as unknown as Row[],delta.collections[key]);
 return result as unknown as Game;
}
