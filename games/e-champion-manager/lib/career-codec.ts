import type {GameState} from './types';

export const CAREER_FILE_LIMIT=30*1024*1024;
const INLINE_LIMIT=1_800_000;
/** Below this, plain JSON is as small as its base64 gzip would be. */
const SMALL=2048;
const GZIP='career-gzip-v1:';
const OBJECT='career-object-v1:';
export type CareerBucket=Pick<R2Bucket,'get'|'put'|'delete'>;

function objectKey(value:string){return value.startsWith(OBJECT)?value.slice(OBJECT.length):undefined;}

export async function encodeCareer(state:GameState,bucket?:CareerBucket):Promise<string>{
 // Compressed unless tiny (about a tenth of the size); rows holding plain JSON from earlier versions still decode below.
 const raw=JSON.stringify(state),source=new Blob([raw]);
 if(source.size<=SMALL)return raw;
 const compressed=new Uint8Array(await new Response(source.stream().pipeThrough(new CompressionStream('gzip'))).arrayBuffer());
 if(GZIP.length+4*Math.ceil(compressed.length/3)<=INLINE_LIMIT){
  let binary='';
  for(let at=0;at<compressed.length;at+=16384)binary+=String.fromCharCode(...compressed.subarray(at,at+16384));
  return GZIP+btoa(binary);
 }
 if(!bucket)throw Error('Career object storage unavailable');
 const key='career-states/'+crypto.randomUUID()+'.json.gz';
 await bucket.put(key,compressed,{httpMetadata:{contentType:'application/json',contentEncoding:'gzip'}});
 return OBJECT+key;
}

/** A missing object can mean a concurrent update superseded the row we just read. */
export async function decodeCareer(value:string,bucket?:CareerBucket):Promise<GameState|null>{
 const key=objectKey(value);
 let compressed:ArrayBuffer;
 if(key){
  if(!bucket)throw Error('Career object storage unavailable');
  const object=await bucket.get(key);
  if(!object)return null;
  compressed=await object.arrayBuffer();
 }else if(value.startsWith(GZIP)){
  compressed=Uint8Array.from(atob(value.slice(GZIP.length)),c=>c.charCodeAt(0)).buffer;
 }else return (JSON.parse(value)) as GameState;
 const stream=new Blob([compressed]).stream().pipeThrough(new DecompressionStream('gzip'));
 return (JSON.parse(await new Response(stream).text())) as GameState;
}

export async function discardCareer(value:string|undefined,bucket?:CareerBucket){
 const key=value&&objectKey(value);
 if(key&&bucket)try{await bucket.delete(key);}catch{console.warn('Superseded career object cleanup failed');}
}
