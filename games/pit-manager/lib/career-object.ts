// Career objects in the save bucket are stored as gzip-compressed JSON (roughly a tenth of the size). Objects written by
// earlier versions are plain JSON; reads tell the two apart by the gzip magic bytes, so old and new saves both load. The
// launcher, web runtime and desktop exports detect gzip the same way.
export const CAREER_OBJECT_META={httpMetadata:{contentType:'application/json',contentEncoding:'gzip'}};
export function careerObjectKey(){return `careers/${crypto.randomUUID()}.json.gz`;}
export async function packCareerObject(json:string):Promise<ArrayBuffer>{
 return new Response(new Blob([json]).stream().pipeThrough(new CompressionStream('gzip'))).arrayBuffer();
}
export async function readCareerObject<T=unknown>(object:{arrayBuffer():Promise<ArrayBuffer>}):Promise<T>{
 const buffer=await object.arrayBuffer(),bytes=new Uint8Array(buffer);
 const text=bytes.length>1&&bytes[0]===0x1f&&bytes[1]===0x8b?await new Response(new Blob([buffer]).stream().pipeThrough(new DecompressionStream('gzip'))).text():new TextDecoder().decode(bytes);
 return JSON.parse(text) as T;
}
