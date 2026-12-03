import {gameCommandSchema} from '@/lib/action-schema';
import {surfaceEnabled} from '@/lib/surface-rules';
import {locales} from '@/lib/i18n/locales';
import {developerAccess,accountScope} from '@/lib/account';
import {refreshSandbox,ensureCommand} from '@/lib/command';
import {headers} from 'next/headers';
import {z} from 'zod';
import {database} from '@/lib/storage';
import {campaignIdentity,existingCampaignKey} from '@/lib/identity';
import {initial,advance,act,type State} from '@/lib/engine';
export const dynamic='force-dynamic';
const command=gameCommandSchema;
const json=(body:unknown,status=200)=>Response.json(body,{status,headers:{'Cache-Control':'no-store'}});
async function scope(req?:Request){const h=await headers(),who=await campaignIdentity(h);if(!who)return null;const developer=developerAccess(h),selected=accountScope(who,req?new URL(req.url).searchParams.get('mode'):null,developer);return {...selected,developer};}
function authorizedState(state:State,mode:string){ensureCommand(state);state.sandbox=mode==='sandbox';return refreshSandbox(state);}

async function saveKey(db:ReturnType<typeof database>,who:NonNullable<Awaited<ReturnType<typeof campaignIdentity>>>){return existingCampaignKey(who,async key=>!!await db.prepare('SELECT user_id FROM campaigns WHERE user_id=?').bind(key).first());}
const unauthenticated=()=>json({code:'AUTH_REQUIRED',error:'플레이어 정보를 확인한 뒤 원정을 다시 불러오세요.'},401);
type SavedCampaign={state:string;revision:number;updated_at:number};
const readSave=(db:ReturnType<typeof database>,id:string)=>db.prepare('SELECT state,revision,updated_at FROM campaigns WHERE user_id=?').bind(id).first<SavedCampaign>();
const envelope=(state:State,row:SavedCampaign,mode:string,developer:boolean,now:number)=>({state,mode,developer,revision:row.revision,syncVersion:row.updated_at,serverNow:now});
const conflict=()=>json({code:'COMMAND_CONFLICT',error:'다른 명령이 먼저 반영되었습니다. 최신 내용을 확인한 뒤 명령을 다시 실행하세요.'},409);

export async function GET(req?:Request){
 try{
  const account=await scope(req);if(!account)return unauthenticated();
  const {mode,developer}=account,db=database(),id=await saveKey(db,account.identity),createdAt=Date.now();
  const seed=crypto.getRandomValues(new Uint32Array(1))[0];
  await db.prepare('INSERT OR IGNORE INTO campaigns (user_id,state,revision,updated_at) VALUES (?,?,0,?)').bind(id,JSON.stringify(authorizedState(initial(createdAt,seed),mode)),createdAt).run();
  for(let n=0;n<5;n++){
   const row=await readSave(db,id);if(!row)throw Error('Save missing');
   const now=Date.now(),state=advance(authorizedState(JSON.parse(row.state) as State,mode),now),body=JSON.stringify(state);
   if(body!==row.state){
    // Polling advances the world, not the player's command revision. The separate
    // monotonic write stamp still prevents concurrent updates from losing progress.
    const stamp=Math.max(now,row.updated_at+1);
    const update=await db.prepare('UPDATE campaigns SET state=?,updated_at=? WHERE user_id=? AND revision=? AND updated_at=?').bind(body,stamp,id,row.revision,row.updated_at).run();
    if(update.meta.changes!==1)continue;
    return json(envelope(state,{...row,updated_at:stamp},mode,developer,now));
   }
   return json(envelope(state,row,mode,developer,now));
  }
  // Another request already saved the newer state. Return it instead of making
  // background refresh contention a blocking error or advancing time twice.
  const row=await readSave(db,id);if(!row)throw Error('Save missing');
  return json(envelope(authorizedState(JSON.parse(row.state) as State,mode),row,mode,developer,Date.now()));
 }catch(e){
  if(e instanceof Error&&/개발자 전용|지원하지 않는 플레이 모드/.test(e.message))return json({error:e.message},403);
  console.error('Campaign load failed',e);return json({error:'원정을 불러오지 못했습니다. 다시 연결하세요.'},503);
 }
}

export async function POST(req:Request){
 try{
  const account=await scope(req);if(!account)return unauthenticated();
  const {mode,developer}=account;
  if(req.headers.get('origin')!==new URL(req.url).origin)return json({error:'허용되지 않은 요청입니다.'},403);
  const text=await req.text();if(text.length>8192)return json({error:'명령이 너무 큽니다.'},413);
  let input:unknown;try{input=JSON.parse(text);}catch{return json({error:'잘못된 명령입니다.'},400);}
  const parsed=command.safeParse(input);if(!parsed.success)return json({error:'잘못된 명령입니다.'},400);
  const {revision,action}=parsed.data;
  if(mode!=='sandbox'&&action.type.startsWith('dev'))return json({error:'개발자 샌드박스에서만 사용할 수 있습니다.'},403);
  if(action.type.startsWith('sector')&&!surfaceEnabled(mode))return json({error:'이 플레이 모드에서는 행성 섹터전을 사용할 수 없습니다.'},403);
  const db=database(),id=await saveKey(db,account.identity);
  for(let n=0;n<5;n++){
   const row=await readSave(db,id);if(!row||row.revision!==revision)return conflict();
   const now=Date.now();let state:State;
   try{state=act(authorizedState(JSON.parse(row.state) as State,mode),action,now);}catch(e){return json({error:e instanceof Error?e.message:'명령을 실행하지 못했습니다.'},e instanceof Error&&/개발자 전용|지원하지 않는 플레이 모드/.test(e.message)?403:400);}
   const stamp=Math.max(now,row.updated_at+1);
   const result=await db.prepare('UPDATE campaigns SET state=?,revision=revision+1,updated_at=? WHERE user_id=? AND revision=? AND updated_at=?').bind(JSON.stringify(state),stamp,id,revision,row.updated_at).run();
   if(result.meta.changes===1)return json(envelope(state,{...row,revision:revision+1,updated_at:stamp},mode,developer,now));
   // Only an uncommitted attempt is retried. A competing player command changes
   // revision and is rejected on the next read, so spending cannot be duplicated.
  }
  return json({code:'SAVE_BUSY',error:'저장 요청이 몰려 있습니다. 잠시 후 다시 시도해 주세요.'},503);
 }catch(e){
  if(e instanceof Error&&/개발자 전용|지원하지 않는 플레이 모드/.test(e.message))return json({error:e.message},403);
  console.error('Campaign command failed',e);return json({error:'명령을 저장하지 못했습니다. 다시 연결해 진행 상황을 확인하세요.'},503);
 }
}
