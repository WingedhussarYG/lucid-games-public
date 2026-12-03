import {fleetMode,modePlayerKey,projectFleet} from '@/lib/fleet-mode';
import {CATALOG_VERSION} from '@/lib/modern-designs';
import {CATALOG} from '@/lib/catalog.server';
import {identity,readPlayer,writePlayer,PlayerConflictError} from '@/lib/store.server';
import {applyAction,publicState,settlePending,advanceBattleJobs,recoverInterruptedBattle} from '@/lib/state';
export const dynamic='force-dynamic';
const json=(body:unknown,status=200)=>Response.json(body,{status,headers:{'Cache-Control':'private, no-store'}});
async function accountOperation(user:{userId:string;fullName:string|null},developer:boolean,action?:Record<string,unknown>,mode?:'player'|'sandbox'){
 const key=mode?await modePlayerKey(user.userId,mode):user.userId;
 if(mode&&action?.action==='sandbox')throw Error('런처에서 플레이 모드를 선택하세요.');
 for(let attempt=0;attempt<3;attempt++){
 const {state,revision}=await readPlayer(key);
 if(mode)projectFleet(state,mode);
 else if(!developer){state.sandbox=false;if(state.active?.sandbox)state.active=null;}
 const recovered=!action?recoverInterruptedBattle(state):false;
 const pendingBefore=state.pending?.length||0,settled=settlePending(state),report=action?applyAction(state,action,CATALOG,developer):undefined;
 const advanced=advanceBattleJobs(state);settled.push(...settlePending(state));const changed=recovered||advanced||!!action||settled.length>0||pendingBefore!==(state.pending?.length||0);
 try{if(changed)await writePlayer(key,state,revision);}catch(e){if(e instanceof PlayerConflictError&&attempt<2)continue;throw e;}
 if(action?.action==='checkpoint')return {saved:true,battleId:action.battleId,revision:revision+(changed?1:0)};
 const boot={...publicState(state,CATALOG,developer,user.fullName||'함대 사령관',revision+(changed?1:0)),settled:settled.filter(r=>r.sandbox===state.sandbox)};
 const finalReport=report||state.history.find(r=>r.id===action?.battleId);
 return action?{boot,report:finalReport}:boot;
 }
 throw new Error('계정 저장을 다시 시도하십시오.');
}
export async function GET(req:Request){try{const {user,developer}=await identity();if(!user)return json({error:'플레이어 정보가 필요합니다.'},401);return json(await accountOperation(user,developer,undefined,fleetMode(req)));}catch(e){console.error('game load',e);return json({error:'계정 정보를 불러오지 못했습니다. 다시 시도하십시오.'},503);}}
export async function POST(req:Request){try{const origin=req.headers.get('origin');if(origin&&new URL(origin).host!==new URL(req.url).host)return json({error:'잘못된 요청입니다.'},403);const {user,developer}=await identity();if(!user)return json({error:'플레이어 정보가 필요합니다.'},401);const text=await req.text();if(text.length>1000000)return json({error:'전투 기록이 너무 큽니다.'},413);const body=JSON.parse(text);if(!body||typeof body!=='object'||Array.isArray(body))return json({error:'요청을 확인하십시오.'},400);if(body.catalogVersion!==CATALOG_VERSION&&!['checkpoint','finish','forfeit','returnToPort','resume'].includes(body.action))return json({error:'함선 편성이 갱신됐습니다. 새로고침 후 다시 시도하십시오.'},409);return json(await accountOperation(user,developer,body,fleetMode(req)));}catch(e){return json({error:e instanceof Error?e.message:'요청을 처리하지 못했습니다.'},400);}}
