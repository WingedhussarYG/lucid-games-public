import {prepareCargoNavigation,hydrateCargoNavigation} from '@/lib/cargo-navigation';
import {prepareStoredTradeRoutes,actionTradeRouteOrigins} from '@/lib/trade-route-store';
import {recordEconomyChange} from '@/lib/economy-progress';
import {certifyBackup,verifyBackup,preserveRestoreLimits,backupHash,restorePayload} from '@/lib/verified-backup';
import {experimentBusy} from '@/lib/raids';
import {observeOccupationPresence} from '@/lib/occupations';
import {secretPortReason} from '@/lib/mythic-ports';
import {entryRestriction} from '@/lib/nations';
import {remoteFleetActions} from '@/lib/fleet-availability';
import {maintainOwnerSaves} from '@/lib/owner-maintenance';
import {database} from '@/lib/storage';
import {currentIdentity} from '@/lib/access';
import {gameScope,gameRecord,worldModes,type PlayRecord} from '@/lib/access-policy';
import {splitSave,joinSave,startRuler,rulerSummary,assertRule,confineRule} from '@/lib/ruler-record';
import {initial,restartGame,act,schema,advanceVoyage} from '@/lib/game';
import {overseasCapital,isAntarcticPort} from '@/lib/national-routes';
import {actionFingerprint} from '@/lib/save-control';
import {StrategyChanged} from '@/lib/grand-strategy-actions';
export const dynamic='force-dynamic';
const json=(value:unknown,status=200)=>Response.json(value,{status,headers:{'Cache-Control':'private, no-store','Vary':'Cookie'}});
type SaveRow={state:string;revision:number};
class StorageUnavailable extends Error{}
async function storage<T>(operation:()=>Promise<T>){
 try{return await operation();}catch(error){
  console.error('game_storage_unavailable',{message:error instanceof Error?error.message.slice(0,300):'Unknown storage error'});
  throw new StorageUnavailable('저장 서버에 일시적으로 연결하지 못했습니다. 저장 결과를 다시 확인합니다.');
 }
}
class NoRulerRecord extends Error{}
// `pack` writes the selected record back and leaves the other one exactly as it was read.
function storedGame(row:SaveRow,sandbox:boolean,record:PlayRecord='main'){
 const split=splitSave(JSON.parse(row.state)),raw=record==='ruler'?split.ruler:split.main;
 if(!raw)throw new NoRulerRecord('국가 통치 기록이 없습니다. 새로 시작하세요.');
 // Older saves have no action history. Treat their current revision as an
 // action boundary rather than accepting an arbitrarily old tab's command.
 raw.saveControl??={lastActionRevision:row.revision,resetRevision:0,receipts:[]};
 const state=confineRule(schema.parse({...raw,sandbox}),record);
 // An imported row may carry a lower revision than the ruler record's own action boundary.
 if(record==='ruler')state.saveControl.lastActionRevision=Math.min(state.saveControl.lastActionRevision,row.revision);
 hydrateCargoNavigation(state);
 const ruler=sandbox?split.ruler:null;
 const pack=(next:unknown,nextRuler=ruler)=>record==='ruler'?joinSave(split.main,next as Record<string,unknown>):joinSave(next as Record<string,unknown>,nextRuler);
 return {state,ruler,pack};
}
async function access(req?:Request){
 const identity=await currentIdentity();if(!identity)return {error:json({error:'플레이어 정보가 필요합니다.'},401)};
 try{const query=req?new URL(req.url).searchParams:null,scope=gameScope(identity,query?.get('mode')??null);return {identity,...scope,record:gameRecord(scope.mode,query?.get('record')??null)};}catch(e){return {error:json({error:(e as Error).message},403)};}
}
export async function GET(req?:Request){
 try{
  const a=await access(req);if(a.error)return a.error;const {identity,mode,key,record}=a;
  const db=database(),fresh=initial();fresh.sandbox=mode==='sandbox';
  await db.prepare('INSERT OR IGNORE INTO saves (user_id,state,revision,updated_at) VALUES (?,?,0,?)').bind(key,JSON.stringify(fresh),new Date().toISOString()).run();
  await maintainOwnerSaves(db,identity);
  let playerExploration:number[]|undefined;
  if(mode==='sandbox'){
   const player=await db.prepare('SELECT state,revision FROM saves WHERE user_id=?').bind(identity.id).first<{state:string;revision:number}>();
   // Reading the player overlay never advances or writes the player save.
   playerExploration=player?schema.parse({...JSON.parse(player.state),sandbox:false}).exploredCells:[];
  }
  for(let attempt=0;attempt<3;attempt++){
   const row=await db.prepare('SELECT state,revision FROM saves WHERE user_id=?').bind(key).first<{state:string;revision:number}>();if(!row)throw Error('Missing save');
   const now=Date.now(),{state:before,ruler,pack}=storedGame(row,mode==='sandbox',record);let state=advanceVoyage(before,now);recordEconomyChange(state,before,'clock',now);observeOccupationPresence(state,now);prepareCargoNavigation(state);state=schema.parse(state);const serialized=JSON.stringify(pack(state));
   let revision=row.revision;
   if(serialized!==row.state){
    const update=await db.prepare('UPDATE saves SET state=?,revision=revision+1,updated_at=? WHERE user_id=? AND revision=?').bind(serialized,new Date(now).toISOString(),key,row.revision).run();
    if(update.meta.changes!==1)continue;revision++;
   }
   return json({state,revision,serverNow:now,developer:identity.developer,mode,record,rulerRecord:rulerSummary(record==='ruler'?state:ruler),worldModes,playerExploration});
  }
  return json({error:'다른 창과 동기화 중입니다. 잠시 후 자동으로 다시 연결합니다.',code:'SYNC_BUSY'},503);
 }catch(error){if(error instanceof NoRulerRecord)return json({error:error.message,code:'NO_RULER_RECORD'},404);console.error('game_load_failed',{message:error instanceof Error?error.message.slice(0,300):'Unknown load error'});return json({error:'저장 데이터를 불러오지 못했습니다. 자동으로 다시 연결합니다.'},503);}
}
export async function POST(req:Request){
 try{
  const a=await access(req);if(a.error)return a.error;const {identity,mode,key,record}=a;
  if(req.headers.get('origin')!==new URL(req.url).origin)return json({error:'허용되지 않은 요청입니다.'},403);
  const raw=await req.text();if(raw.length>2000000)return json({error:'요청이 너무 큽니다.'},413);
  const body=JSON.parse(raw);if(!body.action||typeof body.action.type!=='string')return json({error:'행동을 선택하세요.'},400);
  if(!Number.isSafeInteger(body.revision)||body.revision<0)return json({error:'저장 기록을 먼저 불러오세요.'},400);
  const requestId=body.requestId;
  if(requestId!==undefined&&(typeof requestId!=='string'||!(/^[a-zA-Z0-9-]{8,80}$/).test(requestId)))return json({error:'올바르지 않은 저장 요청입니다.'},400);
  const resetting=body.action.type==='reset';
  if(resetting&&body.action.confirmed!==true)return json({error:'게임 초기화를 먼저 확인하세요.'},400);
  const startingRuler=body.action.type==='rulerStart';
  if(startingRuler&&(mode!=='sandbox'||record!=='main'))return json({error:'국가 통치 기록은 샌드박스에서만 시작할 수 있습니다.'},403);
  const strategicAction=body.action.type==='strategy'||body.action.type==='devStrategy';
  const devAction=body.action.type.startsWith('dev')&&!strategicAction;
  if(devAction&&mode!=='sandbox')return json({error:'개발자 모드에서만 사용할 수 있습니다.'},403);
  if(body.action.type==='restore'&&body.state?.sandbox&&mode!=='sandbox')return json({error:'샌드박스 기록을 일반 플레이에 복원할 수 없습니다.'},403);
  const db=await storage(async()=>database());if(!resetting)await storage(()=>maintainOwnerSaves(db,identity));
  const fingerprint=requestId?await actionFingerprint(body.action,body.action.type==='restore'?body.state:undefined):'';
  for(let attempt=0;attempt<4;attempt++){
  const row=await storage(()=>db.prepare('SELECT state,revision FROM saves WHERE user_id=?').bind(key).first<SaveRow>());
  if(!row)return json({error:'저장 기록을 먼저 불러오세요.',code:'SAVE_CHANGED'},409);
  const now=Date.now(),{state:stored,ruler,pack}=storedGame(row,mode==='sandbox',record),control=stored.saveControl;
  const summary=(next:unknown)=>rulerSummary(record==='ruler'?next as Record<string,unknown>:ruler);
  const receipt=requestId?control.receipts.find(item=>item.id===requestId):undefined;
  if(receipt){
   if(receipt.fingerprint!==fingerprint)return json({error:'같은 저장 요청 번호를 다른 행동에 사용할 수 없습니다.',code:'REQUEST_REUSED'},409);
   if(receipt.type==='backupCreate'){const proof=stored.saveControl.backups.find(x=>x.id===stored.backupProof?.id);if(!proof||proof.hash!==await backupHash(stored))return json({error:'백업 생성 후 진행 상황이 바뀌었습니다. 백업 내려받기를 다시 선택하세요.',code:'SAVE_CHANGED'},409);}
   return json({state:stored,revision:row.revision,serverNow:now,developer:identity.developer,mode,record,rulerRecord:summary(stored),worldModes,operation:{id:receipt.id,type:receipt.type,message:receipt.message,replayed:true}});
  }
  if(body.revision>row.revision||body.revision<control.lastActionRevision)return json({error:'다른 창에서 진행 상황이 변경되었습니다. 최신 기록을 반영한 뒤 다시 선택하세요.',code:'SAVE_CHANGED'},409);
  if(startingRuler&&ruler&&body.action.confirmed!==true)return json({error:'국가 통치 기록이 이미 있습니다. 새로 시작하려면 기존 통치 기록의 삭제를 확인하세요.',code:'SAVE_CHANGED'},409);
  // Only clock updates may be rebased. Another action or reset always requires
  // a fresh user choice. The CAS still prevents any concurrent overwrite.
  const current=resetting?stored:advanceVoyage(stored,now);if(!resetting)recordEconomyChange(current,stored,'clock',now);
  const finishingRaid=body.action.type==='raidFinish'&&!!current.raid&&body.action.contactId===current.raid.id;
  if(!resetting&&!startingRuler&&experimentBusy(current)&&!finishingRaid)return json({error:'진행 중인 토벌·해안 공격 종료 후 이용하세요.'},409);
  if(!devAction&&!strategicAction&&!resetting&&!startingRuler&&body.action.type!=='backupCreate'){
   if(current.exploration&&!remoteFleetActions.includes(body.action.type))return json({error:'탐사가 끝나기 전에는 항구 행동이나 복원을 할 수 없습니다.'},409);
   if(current.voyage&&![...remoteFleetActions,'useItem','hunt','combat','redirect','attackPort','occupationDividend'].includes(body.action.type))return json({error:'항해 중에는 항구 행동이나 복원을 할 수 없습니다.'},409);
   if(body.action.type==='restore'&&current.negotiation)return json({error:'가격 협상을 완료하거나 취소한 뒤 복원하세요.'},409);
   if(body.action.type==='restore'&&current.battle)return json({error:'해전 종료 후 복원하세요.'},409);

  }
  if(body.action.type==='restore'&&mode==='player')await verifyBackup(current,body.state);
  if(body.action.type==='restore')assertRule(schema.parse(body.state),record,current.grandStrategy?.ruler);
  const routeOrigins=actionTradeRouteOrigins(current,body.action);
  if(routeOrigins.length&&!await storage(()=>prepareStoredTradeRoutes(db,current.port,routeOrigins))){
   // Commit no game action until all its prices are ready. Each retry prepares
   // at most four new routes; the durable geography cache retains progress.
   return json({error:'거래에 필요한 항로를 준비하고 있습니다. 잠시 후 자동으로 다시 확인합니다.',code:'ROUTES_PREPARING'},503);
  }
  let state=resetting?(record==='ruler'?startRuler(current.grandStrategy?.ruler,now):restartGame(mode==='sandbox',now)):body.action.type==='restore'
   ?advanceVoyage(preserveRestoreLimits(schema.parse(restorePayload(current,body.state)),current),now)
   :body.action.type==='backupCreate'||startingRuler?structuredClone(current):act(current,body.action,Math.random,now);
  recordEconomyChange(state,current,body.action.type,now);
  if(body.action.type==='restore')delete state.cargoNavigation;
  prepareCargoNavigation(state);state=schema.parse(state);
  if(body.action.type==='backupCreate')await certifyBackup(state,now);
  if(resetting)state.ownerSupport27=current.ownerSupport27;
  const message=(resetting?'게임을 초기화했습니다. 제독을 선택해 다시 시작하세요.':body.action.type==='restore'?'백업 시점의 잔액과 자산을 함께 복원했습니다.':body.action.type==='backupCreate'?'이 기기에서 복원할 수 있는 백업을 생성했습니다.':startingRuler?'새 국가 통치 기록을 만들었습니다. 기존 샌드박스 기록은 그대로 유지됩니다.':state.log[0]).slice(0,200);
  state.saveControl={backups:state.saveControl.backups,lastActionRevision:row.revision+1,resetRevision:resetting?row.revision+1:control.resetRevision,receipts:requestId?[...control.receipts,{id:requestId,fingerprint,type:body.action.type,message}].slice(-24):control.receipts};
  let nextRuler=ruler;
  if(startingRuler){const fresh=startRuler(body.action.name,now);fresh.saveControl={...fresh.saveControl,lastActionRevision:row.revision+1,resetRevision:row.revision+1};nextRuler=fresh;}
  // The receipt and state are one atomic row write. A lost response can be
  // retried with the same request ID without spending or rewarding twice.
  const result=await storage(()=>db.prepare('UPDATE saves SET state=?,revision=revision+1,updated_at=? WHERE user_id=? AND revision=?').bind(JSON.stringify(pack(state,nextRuler)),new Date(now).toISOString(),key,row.revision).run());
  if(result.meta.changes!==1)continue;
  return json({state,revision:row.revision+1,serverNow:now,developer:identity.developer,mode,record,rulerRecord:rulerSummary(record==='ruler'?state:nextRuler),worldModes,operation:requestId?{id:requestId,type:body.action.type,message,replayed:false}:undefined});
  }
  return json({error:'저장 요청을 동기화하고 있습니다. 같은 요청으로 다시 확인합니다.',code:'SYNC_BUSY'},503);
 }catch(e){if(e instanceof NoRulerRecord)return json({error:e.message,code:'NO_RULER_RECORD'},404);
  if(e instanceof StrategyChanged)return json({error:e.message,code:e.code},e.status);
  return json({error:e instanceof Error?e.message:'저장에 실패했습니다.'},e instanceof StorageUnavailable?503:400);}
}
