import {linkedExtras,availableDividend,acceptEmpireCapital,withdrawDividend} from '@/lib/empire-link-state';
import {financialEntry} from '@/lib/financial-fairplay';
import {env} from 'cloudflare:workers';
import {json,slotNumber,withSaveAccount} from '@/lib/save-api';
import {SaveError} from '@/lib/save-store';
import {requireCareerAccess} from '@/lib/account-access';
import {accountFingerprint,verifyPacket,signPacket,type BridgeRequest,type BridgeReceipt,type ClubSnapshot} from '@/lib/empire-protocol';
import type {Game} from '@/lib/game';
import type {CloudSlot} from '@/lib/cloud-types';
export const dynamic='force-dynamic';
const GAME='touchline-manager';
const key=()=>String((env as unknown as Record<string,unknown>).EMPIRE_SIGNING_KEY||'');
function snapshot(g:Game,meta:CloudSlot,owner:string):ClubSnapshot{const t=g.teams.find(t=>t.id===g.teamId)!;return {...linkedExtras(g),sourceOwner:owner,slot:meta.slot,revision:meta.revision,name:meta.teamName,teamId:g.teamId,day:g.day,league:meta.leagueName,budget:g.balance,currency:'EUR',facilities:g.career?.owner?.facilities||{},sandbox:!!g.career?.sandbox,mode:'owner',savedAt:meta.savedAt};}
export async function GET(r:Request){return withSaveAccount(r,async(store,u)=>json({slots:(await store.list(u.userId)).filter(s=>s.mode==='owner'&&(!s.sandbox||u.isDeveloper)),account:u.displayName}));}
export async function POST(r:Request){return withSaveAccount(r,async(store,u)=>{
 const text=await r.text();if(text.length>30000)throw new SaveError(413,'요청이 너무 큽니다.');let b;try{b=JSON.parse(text);}catch{throw new SaveError(400,'잘못된 연결 요청입니다.');}
 let q:BridgeRequest;try{q=await verifyPacket<BridgeRequest>(b.packet,'sports-empire',GAME);}catch{throw new SaveError(403,'연결 요청을 인증하지 못했습니다. 스포츠 엠파이어에서 다시 연결하세요.');}
 if(q.account!==await accountFingerprint(u.email))throw new SaveError(403,'두 게임을 같은 저장 프로필로 실행하세요.');
 if(q.sourceOwner&&q.sourceOwner!==u.userId)throw new SaveError(403,'다른 저장 프로필에는 접근할 수 없습니다.');
 const cached=await store.empireResult(u.userId,q.id);if(cached)return json({packet:cached});
 const receipt=(fields:Partial<BridgeReceipt>):BridgeReceipt=>({iss:GAME,aud:'sports-empire',id:q.id,owner:q.owner,account:q.account,kind:q.kind,outcome:'rejected',at:new Date().toISOString(),...fields});
 try{
  if(!['link','refresh','invest','dividend'].includes(q.kind)||!Number.isFinite(q.exp)||q.exp<Date.now())throw new SaveError(410,'연결 요청이 만료됐습니다. 스포츠 엠파이어에서 다시 시도하세요.');
  const slot=slotNumber(String(q.slot??b.slot)),loaded=await store.load(u.userId,slot),g=loaded.game;
  if(g.career?.sandbox&&!u.isDeveloper)throw new SaveError(403,'샌드박스 커리어의 외부 금융 연동은 개발자 모드 전용입니다.');requireCareerAccess(g,u.isDeveloper);if(g.career?.mode!=='owner')throw new SaveError(403,'감독 모드는 연결할 수 없습니다. 구단주 저장을 선택하세요.');if(!g.career?.clubJob)throw new SaveError(403,'구단을 운영 중인 저장만 연결할 수 있습니다.');
  if(q.teamId&&q.teamId!==g.teamId)throw new SaveError(409,'슬롯의 구단이 바뀌었습니다. 다시 연결하세요.');
  if(q.kind==='dividend'){
   if(g.career?.sandbox)throw new SaveError(403,'샌드박스 구단의 자금은 배당할 수 없습니다.');
   if(g.match||g.career?.national?.match)throw new SaveError(409,'진행 중인 경기 또는 레이스를 먼저 마치세요.');
   if(!Number.isInteger(q.amount)||!q.amount||q.amount<0||q.amount>availableDividend(g))throw new SaveError(400,'수령 가능한 운영 현금 이익이 부족합니다. 저장을 갱신하세요.');
   const amount=q.amount;withdrawDividend(g,amount);
   const packet=await store.updateEmpire(u.userId,slot,q.revision||'',g,q.id,meta=>signPacket(receipt({outcome:'applied',amount,snapshot:snapshot(g,meta,u.userId)}),key()));return json({packet});
  }
  if(q.kind==='invest'){
   if(g.career.sandbox)throw new SaveError(403,'샌드박스에는 그룹 자금을 지원할 수 없습니다.');
   if(g.match||g.career?.national?.match)throw new SaveError(409,'진행 중인 경기 또는 레이스를 먼저 마치세요.');
   if(![1000000,5000000,10000000].includes(q.amount||0))throw new SaveError(400,'지원 금액을 확인하세요.');
   const t=g.teams.find(t=>t.id===g.teamId)!,amount=q.amount!;acceptEmpireCapital(g,amount);if(!g.career?.owner||!g.career.clubJob)throw new SaveError(403,'구단주 저장만 연결할 수 있습니다.');g.fairplay=financialEntry(g,'contributions',amount).fairplay;g.balance+=amount;g.career.owner.invested+=amount;g.career.owner.log.unshift({day:g.day,text:'스포츠 엠파이어에서 자금 '+amount.toLocaleString()+' EUR을 지원했습니다.'});g.career.owner.log=g.career.owner.log.slice(0,50);
   const packet=await store.updateEmpire(u.userId,slot,q.revision||'',g,q.id,meta=>signPacket(receipt({outcome:'applied',amount,snapshot:snapshot(g,meta,u.userId)}),key()));return json({packet});
  }
  const packet=await signPacket(receipt({outcome:'applied',snapshot:snapshot(g,loaded.slot,u.userId)}),key());return json({packet:await store.rememberEmpire(u.userId,q.id,packet)});
 }catch(e){if(!(e instanceof SaveError))throw e;const packet=await signPacket(receipt({error:e.message}),key());return json({packet:await store.rememberEmpire(u.userId,q.id,packet)});}
});}
