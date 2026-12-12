// Owner careers of the other manager games on this device (read-only). The runtime that hosts the game (website,
// desktop launcher, mobile app) provides env.LOCAL_CAREERS: the other games' saves as unified-save data, read without
// changing them. A runtime without it (or a standalone package) still accepts careers from a unified save file.
import {env} from 'cloudflare:workers';
import {accountScope} from '@/lib/empire-access';
import {withAccount,json,readProfile,writeProfile,assertRevision,ApiError} from '@/lib/empire-store';
import {assertOperating} from '@/lib/empire-finance';
import {SANDBOX_CLUBS} from '@/lib/empire-sandbox';
import {careerCandidates,cleanCandidate,addLinks,syncLinks,type UnifiedGames} from '@/lib/local-careers';
import {reconcileCoupons,creditDividends} from '@/lib/support-coupons';
import {entry,type State} from '@/lib/empire-game';
export const dynamic='force-dynamic';
type Reader=()=>Promise<UnifiedGames|null>;
const reader=()=>{const fn=(env as unknown as Record<string,unknown>).LOCAL_CAREERS;return typeof fn==='function'?fn as Reader:null;};
const nameOf=(game:string,teamId:string)=>{const league=game.endsWith(':league'),c=SANDBOX_CLUBS.find(x=>x.source==='e-champion-manager'&&x.sourceId===teamId);return game.startsWith('e-champion-manager')?league?c?.league:c?.name:undefined;};
async function deviceCareers(sandbox:boolean){const read=reader();if(!read)return {available:false,candidates:[]};try{return {available:true,candidates:careerCandidates(await read(),sandbox,nameOf)};}catch(e){console.error('Local careers unavailable',e instanceof Error?e.message:'unknown');return {available:false,candidates:[]};}}
// Receipts (and the 'check needed' commitments) are settled from the snapshots just read, as before every command.
const settle=(s:State,now:string)=>{if(s.finance?.gameOver)return;const book=(label:string,amount:number)=>entry(s,label,amount);reconcileCoupons(s,book,now);creditDividends(s,book);};
async function payload(r:Request){const t=await r.text();if(t.length>4*1024*1024)throw new ApiError(413,'요청이 너무 큽니다.');try{return JSON.parse(t);}catch{throw new ApiError(400,'요청 형식을 확인하세요.');}}
export async function POST(r:Request){return withAccount(r,async u=>{const b=await payload(r),scope=await accountScope(u,b.mode),owner=scope.key,sandbox=scope.mode==='sandbox';
 let p=await readProfile(owner,sandbox);const device=await deviceCareers(sandbox),now=new Date().toISOString(),seen=p.revision;let own=false;
 // every call also brings device links up to date with the other games' current saves
 if(device.available&&syncLinks(p.state,device.candidates,now)){settle(p.state,now);try{p=await writeProfile(owner,p.revision,p.state);own=true;}catch(e){if(!(e instanceof ApiError))throw e;p=await readProfile(owner,sandbox);}}
 if(b.action==='scan')return json({...device,profile:p});
 if(b.action!=='link')throw new ApiError(400,'지원하지 않는 연결 요청입니다.');
 // The page's revision may be the one this very call replaced with its own sync above: that is not a change from another window.
 if(!(own&&b.revision===seen))assertRevision(p.revision,b.revision);assertOperating(p.state);
 if(b.source==='file'){
  if(!Array.isArray(b.careers)||!b.careers.length||b.careers.length>20)throw new ApiError(400,'연결할 커리어를 선택하세요.');
  const chosen=b.careers.map((c:unknown)=>cleanCandidate(c,sandbox));if(chosen.some((c:unknown)=>!c))throw new ApiError(400,'통합 세이브 파일의 커리어 정보를 읽을 수 없습니다.');
  try{addLinks(p.state,chosen,'file',now);}catch(e){throw new ApiError(400,(e as Error).message);}
 }else{
  if(!device.available)throw new ApiError(409,'이 실행 환경에서는 기기 세이브를 읽을 수 없습니다. 통합 세이브 파일을 선택하세요.');
  if(!Array.isArray(b.ids)||!b.ids.length||b.ids.length>20)throw new ApiError(400,'연결할 커리어를 선택하세요.');
  const chosen=device.candidates.filter(c=>b.ids.includes(c.id));if(chosen.length!==new Set(b.ids).size)throw new ApiError(409,'선택한 커리어를 이 기기의 세이브에서 찾지 못했습니다. 목록을 새로 고치세요.');
  try{addLinks(p.state,chosen,'device',now);}catch(e){throw new ApiError(400,(e as Error).message);}
 }
 settle(p.state,now);
 return json({...device,profile:await writeProfile(owner,p.revision,p.state)});
});}
