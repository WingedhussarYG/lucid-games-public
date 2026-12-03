import {accountScope} from '@/lib/empire-access';
import {withAccount,json,body,readProfile,updateStatement,assertRevision,receiptStatement,database,ApiError,signingKey} from '@/lib/empire-store';
import {accountFingerprint,signPacket,verifyPacket,GAMES,type BridgeRequest,type BridgeReceipt} from '@/lib/empire-protocol';
import {entry} from '@/lib/empire-game';
import {assertOperating,reconcileFinance} from '@/lib/empire-finance';
export const dynamic='force-dynamic';
export async function POST(r:Request){return withAccount(r,async u=>{const b=await body(r),scope=await accountScope(u,b.mode),owner=scope.key,db=database(),account=await accountFingerprint(u.email);
 if(b.action==='request'){
  const p=await readProfile(owner,scope.mode==='sandbox');assertRevision(p.revision,b.revision);assertOperating(p.state);if(!GAMES.some(g=>g.id===b.game))throw new ApiError(400,'게임을 선택하세요.');
  if(b.resume){const row=await db.prepare('SELECT packet,status FROM empire_operations WHERE id=? AND owner=? AND game=?').bind(b.resume,owner,b.game).first<{packet:string;status:string}>();if(!row||row.status!=='pending')throw new ApiError(400,'진행 중인 연결 요청이 없습니다.');return json({packet:row.packet,profile:p});}
  if(!['link','refresh','invest','dividend'].includes(b.kind))throw new ApiError(400,'연결 종류가 올바르지 않습니다.');const link=p.state.links.find(l=>l.id===b.linkId&&l.game===b.game);
  if(b.kind!=='link'&&!link)throw new ApiError(404,'연결된 구단이 없습니다.');
  if(['invest','dividend'].includes(b.kind)&&p.state.pending.some(op=>op.linkId===link!.id))throw new ApiError(409,'이 구단에 처리 중인 자금 요청이 있습니다. 먼저 결과를 확인하세요.');
  const request:BridgeRequest={iss:'sports-empire',aud:b.game,id:crypto.randomUUID(),owner:u.userId,account,runId:p.state.runId,kind:b.kind,exp:Date.now()+600000};
  if(link)Object.assign(request,{slot:link.snapshot.slot,sourceOwner:link.snapshot.sourceOwner,revision:link.snapshot.revision,teamId:link.snapshot.teamId});
  if(b.kind==='dividend'){
   if(scope.mode==='sandbox'||link!.snapshot.sandbox)throw new ApiError(400,'일반 경영 구단의 이익만 그룹으로 이전할 수 있습니다.');
   const amount=Math.floor(link!.snapshot.distributable||0);if(!Number.isSafeInteger(amount)||amount<=0)throw new ApiError(400,'수령 가능한 이익이 없습니다. 원본 게임에서 결산 후 저장을 갱신하세요.');
   request.amount=amount;p.state.pending.push({id:request.id,kind:'dividend',game:b.game,linkId:link!.id,amount,cost:0});
  }
  if(b.kind==='invest'){
   if(scope.mode==='sandbox')throw new ApiError(400,'샌드박스의 무제한 자본은 독립 구단 경영에 사용합니다. 연결된 일반 커리어 지원은 일반 경영에서 진행하세요.');
   if(![1000000,5000000,10000000].includes(b.amount))throw new ApiError(400,'지원 금액을 선택하세요.');if(link!.snapshot.sandbox)throw new ApiError(400,'샌드박스 커리어에는 그룹 자금을 지원할 수 없습니다.');
   const cost=Math.round(b.amount*(link!.snapshot.currency==='EUR'?1.1:1));if(p.state.cash<cost)throw new ApiError(400,'그룹 가용 자금이 부족합니다.');request.amount=b.amount;entry(p.state,link!.snapshot.name+' 자금 지원 예약',-cost);p.state.pending.push({id:request.id,game:b.game,linkId:link!.id,amount:b.amount,cost});
  }
  const packet=await signPacket(request,signingKey());const results=await db.batch([await updateStatement(owner,p.revision,p.state,request.id),db.prepare("INSERT INTO empire_operations(id,owner,game,status,request,packet,created_at) SELECT ?,?,?,'pending',?,?,? WHERE EXISTS(SELECT 1 FROM empire_profiles WHERE owner=? AND revision=? AND mutation=?)").bind(request.id,owner,b.game,JSON.stringify(request),packet,new Date().toISOString(),owner,p.revision+1,request.id)]);
  if(!results[0].results.length)throw new ApiError(409,'그룹이 변경됐습니다. 새로고침하세요.');return json({packet,profile:await readProfile(owner,scope.mode==='sandbox')});
 }
 if(b.action==='receipt'){
  const receipt=await verifyPacket<BridgeReceipt>(b.packet,b.game,'sports-empire');if(receipt.owner!==u.userId||receipt.account!==account)throw new ApiError(403,'두 게임을 같은 저장 프로필로 실행하세요.');
  const row=await db.prepare('SELECT request,status FROM empire_operations WHERE id=? AND owner=? AND game=?').bind(receipt.id,owner,b.game).first<{request:string;status:string}>();if(!row)throw new ApiError(404,'연결 요청을 찾을 수 없습니다.');if(row.status!=='pending')return json({...await readProfile(owner,scope.mode==='sandbox'),...(row.status==='cancelled'?{receiptError:'이전 게임의 연결 요청입니다. 새 게임에서 저장을 다시 연결하세요.'}:{})});
  const req=JSON.parse(row.request) as BridgeRequest;if(req.kind!==receipt.kind)throw new ApiError(400,'요청과 응답이 일치하지 않습니다.');const p=await readProfile(owner,scope.mode==='sandbox');assertOperating(p.state);if((req.runId??'legacy')!==p.state.runId)throw new ApiError(409,'이전 게임의 요청입니다. 저장을 새로 연결하세요.');const pending=p.state.pending.find(op=>op.id===receipt.id);
  if(receipt.outcome==='applied'){
   const s=receipt.snapshot;if(!s||s.mode!=='owner'||!Number.isFinite(s.budget))throw new ApiError(400,'구단주 저장만 연결할 수 있습니다.');if(req.slot&&(req.slot!==s.slot||req.sourceOwner!==s.sourceOwner||req.teamId!==s.teamId))throw new ApiError(403,'다른 구단의 저장입니다.');if(req.kind==='invest'&&receipt.amount!==req.amount)throw new ApiError(400,'지원 금액이 일치하지 않습니다.');
   if(req.kind==='dividend'){if(!pending||receipt.amount!==req.amount||!Number.isSafeInteger(receipt.amount)||receipt.amount!<=0||s.sandbox)throw new ApiError(400,'배당 금액이 일치하지 않습니다.');entry(p.state,s.name+' 운영 이익 배당 수령',Math.round(receipt.amount!*(s.currency==='EUR'?1.1:1)));}
   const id=b.game+':'+s.sourceOwner+':'+s.slot;const prior=p.state.links.findIndex(l=>l.id===id),link={id,game:b.game,snapshot:s,syncedAt:receipt.at};if(prior>=0)p.state.links[prior]=link;else {if(p.state.links.length>=20)throw new ApiError(400,'연결은 최대 20개입니다.');p.state.links.push(link);}p.state.reports.unshift({week:p.state.week,text:s.name+(req.kind==='dividend'?' 배당을 수령했습니다. 기업 사업에 재투자할 수 있습니다.':req.kind==='invest'?' 자금 지원이 원본 세이브에 반영되었습니다.':' 구단주 저장을 갱신했습니다.')});
  }else if(receipt.outcome==='rejected'){if(pending)entry(p.state,'미반영 자금 지원 환급',pending.cost);p.state.reports.unshift({week:p.state.week,text:receipt.error||'연결 요청이 반영되지 않았습니다.'});}else throw new ApiError(400,'잘못된 처리 결과입니다.');
  p.state.pending=p.state.pending.filter(op=>op.id!==receipt.id);p.state.reports=p.state.reports.slice(0,100);reconcileFinance(p.state);
  const results=await db.batch([await receiptStatement(owner,p.revision,p.state,receipt.id),db.prepare("UPDATE empire_operations SET status=?,result=? WHERE id=? AND owner=? AND status='pending' AND EXISTS(SELECT 1 FROM empire_profiles WHERE owner=? AND revision=? AND mutation=?)").bind(receipt.outcome,JSON.stringify(receipt),receipt.id,owner,owner,p.revision+1,receipt.id)]);
  if(!results[0].results.length)throw new ApiError(409,'그룹이 변경됐습니다. 연결 결과를 다시 확인하세요.');return json({...await readProfile(owner,scope.mode==='sandbox'),receiptError:receipt.outcome==='rejected'?receipt.error:null});
 }
 throw new ApiError(400,'지원하지 않는 연결 요청입니다.');});}
