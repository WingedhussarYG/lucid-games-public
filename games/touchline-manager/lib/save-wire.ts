import {compactHealth} from './health';
import type {Game} from './game';
import {applyPublicRenames} from './public-renames';
// Repeated player property names dominated the save payload. Column encoding is
// lossless, keeps every career field and requires no external database version.
export function packGame(game:Game){
 const names=new Set<string>();for(const player of game.players)for(const key of Object.keys(player))names.add(key);const keys=[...names];
 return {format:'touchline-columns-1',game:{...compactHealth(game),players:{keys,rows:game.players.map(p=>keys.map(k=>(p as unknown as Record<string,unknown>)[k]??null))}}};
}
export function unpackGame(input:unknown):unknown{return applyPublicRenames(unpackColumns(input));}
function unpackColumns(input:unknown):unknown{
 const v=input as {format?:string;game?:Record<string,unknown>};
 if(v?.format!=='touchline-columns-1')return input;
 const game=v.game,table=game?.players as {keys?:unknown;rows?:unknown};
 if(!game||!table||!Array.isArray(table.keys)||table.keys.length>100||!table.keys.every(k=>typeof k==='string'&&k.length<=80&&!['__proto__','constructor','prototype'].includes(k))||new Set(table.keys).size!==table.keys.length||!Array.isArray(table.rows)||table.rows.length>200000)throw Error('압축 저장 형식이 손상되었습니다.');
 const h=(game as unknown as Game).managerFeatures?.health;
 if(h?.loads){
  const expanded=Object.fromEntries(Object.entries(h.loads).map(([key,v])=>{
   if(!Array.isArray(v)||v.length!==6)return [key,v];
   const [day,short,long,matchDay,lastEvent,trainingDay]=v;
   return [key,{day,short,long,matchDay,lastEvent,trainingDay}];
  }));
  const mf=(game as unknown as Game).managerFeatures!;
  return expandPlayers({...game,managerFeatures:{...mf,health:{...h,loads:expanded}}},table.keys,table.rows);
 }
 return expandPlayers(game,table.keys,table.rows);
}
function expandPlayers(game:Record<string,unknown>,names:unknown[],rows:unknown[]){
 const keys=names as string[];
 return {...game,players:rows.map(row=>{if(!Array.isArray(row)||row.length!==keys.length)throw Error('선수 저장 형식이 손상되었습니다.');return Object.fromEntries(keys.flatMap((k,i)=>row[i]===null?[]:[[k,row[i]]]));})};
}
export async function saveBody(game:Game):Promise<{body:BodyInit;headers:Record<string,string>}>{
 const raw=JSON.stringify(packGame(game));
 if(typeof CompressionStream==='undefined')return {body:raw,headers:{'Content-Type':'application/json'}};
 const compressed=await new Response(new Blob([raw]).stream().pipeThrough(new CompressionStream('gzip'))).blob();
 return {body:compressed,headers:{'Content-Type':'application/json','X-Touchline-Encoding':'gzip'}};
}
