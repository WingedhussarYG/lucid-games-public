import type {State} from './empire-game';

const PREFIX='empire-gzip-v1:';
// Large multi-league careers must stay below D1's individual value limit.
// Existing plain JSON saves remain readable; no database migration or data reset is needed.
export async function encodeEmpireState(state:State){
 const json=JSON.stringify(state);if(json.length<350000)return json;
 const compressed=new Uint8Array(await new Response(new Blob([json]).stream().pipeThrough(new CompressionStream('gzip'))).arrayBuffer());
 let binary='';for(let start=0;start<compressed.length;start+=16384)binary+=String.fromCharCode(...compressed.subarray(start,start+16384));
 return PREFIX+btoa(binary);
}
export async function decodeEmpireState(text:string):Promise<State>{
 if(!text.startsWith(PREFIX))return JSON.parse(text) as State;
 const binary=atob(text.slice(PREFIX.length)),bytes=Uint8Array.from(binary,c=>c.charCodeAt(0));
 return JSON.parse(await new Response(new Blob([bytes]).stream().pipeThrough(new DecompressionStream('gzip'))).text()) as State;
}
