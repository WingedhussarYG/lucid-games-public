import {saveSource} from '@/lib/portable-save-source';
import {importRevision,importSave} from '@/lib/launcher-save';
import {validatePortableState} from '@/lib/portable-save-validate';
export const dynamic='force-dynamic';
const game="e-champion-manager",headers={'Cache-Control':'private,no-store'};
const answer=(v:unknown,status=200)=>Response.json(v,{status,headers});
const hash=async(v:unknown)=>Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',new TextEncoder().encode(JSON.stringify(v)))),b=>b.toString(16).padStart(2,'0')).join('');
const error=(e:unknown)=>{const s=Number((e as any)?.status)||400;return answer({error:(e as any)?.code||'SAVE_REQUEST_FAILED'},s);};
export async function GET(req:Request){try{
 const source=await saveSource(),id=new URL(req.url).searchParams.get('save');const items=[];
 for(const x of source.items){try{await importRevision(x.id==='legacy-'+x.mode?x.mode:x.id);items.push(x);}catch(e){if((e as any).status!==403)throw e;}}
 if(!id)return answer({items});if(!items.some(x=>x.id===id))return answer({},404);
 const data=await source.load(id),payload={game,exportedAt:new Date().toISOString(),...data};
 return answer({format:'lucid-public-slot',version:1,checksum:await hash(payload),payload});
}catch(e){return error(e);}}
export async function POST(req:Request){try{
 if(Number(req.headers.get('content-length'))>32*1024*1024)return answer({},413);
 const body=await req.json() as Record<string,any>,{type,envelope}=body,p=envelope?.payload;
 if(!['inspect','import'].includes(type)||envelope?.format!=='lucid-public-slot'||envelope.version!==1||p?.game!==game||!['player','sandbox'].includes(p?.mode)||await hash(p)!==envelope.checksum)return answer({},422);
 await validatePortableState(p.state);const id=String(p.slot??p.mode);
 const revision=await importRevision(id);
 if(type==='inspect')return answer(revision);
 if(body.expectedRevision!==revision)return answer({error:'SAVE_CHANGED'},409);
 return answer(await importSave({id,mode:p.mode,state:p.state,expectedRevision:revision}));
}catch(e){return error(e);}}
