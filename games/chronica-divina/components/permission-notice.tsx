'use client';
import {useEffect,useRef,useState} from 'react';
import {CheckCircle2,Clock3,ShieldAlert} from 'lucide-react';
import type {State} from '@/lib/engine';
import {permissionLabel,subjectPermissions,type Permission} from '@/lib/frontier';
import {Localise,UserText} from './localisation';
import {Btn} from './game-ui';
import {AlertDialog,AlertDialogContent,AlertDialogHeader,AlertDialogTitle,AlertDialogDescription,AlertDialogFooter,AlertDialogAction} from './ui/alert-dialog';

const noticeTitle=(status:Permission['status'])=>status==='approved'?'지배국 승인 완료':status==='denied'?'지배국이 요청을 거절했습니다':'지배국 허가를 기다리는 중입니다';
const NoticeIcon=({status}:{status:Permission['status']})=>status==='approved'?<CheckCircle2 size={36}/>:status==='denied'?<ShieldAlert size={36}/>:<Clock3 size={36}/>;

export function PermissionNoticeBody({s,request}:{s:State;request:Permission}){
 const overlord=s.factions.find(f=>f.id===request.overlord)?.name||s.realmStates[request.overlord]?.name||'지배국';
 return <Localise><div className="approval-details">
  <p className="approval-summary">{request.status==='pending'?'아직 실행되지 않았습니다. 지배국이 승인하기 전에는 이 활동을 진행할 수 없습니다.':request.status==='approved'?'허가를 받았습니다. 원래 화면에서 같은 명령을 다시 실행하세요.': '허가를 받지 못해 활동이 실행되지 않았습니다. 필요한 경우 다시 요청하세요.'}</p>
  <dl><div><dt>승인권자</dt><dd><UserText>{overlord}</UserText></dd></div><div><dt>요청 활동</dt><dd>{request.category} · {permissionLabel(request)}</dd></div>{request.targetName&&<div><dt>대상</dt><dd><UserText>{request.targetName}</UserText></dd></div>}</dl>
  <p>허가는 요청한 활동에 한 번만 적용됩니다. 승인 후에도 자동으로 실행되지는 않습니다.</p>
  {request.status==='pending'&&<p>창을 닫아도 요청은 유지되며, 화면 상단에서 승인 상태를 다시 확인할 수 있습니다.</p>}
  {request.status==='pending'&&s.sandbox&&!s.multiplayer&&<p className="approval-help">지배국으로 세력을 전환한 뒤 제국·외교의 속국 허가 요청에서 승인할 수 있습니다.</p>}
  {request.status==='pending'&&!s.multiplayer?.players[request.overlord]?.human&&<p>AI 지배국은 게임 시간 1일 후 요청을 심사합니다.</p>}
  {request.status==='pending'&&(s.aiPaused||s.paused)&&<p className="approval-help">시간 또는 AI가 정지되어 있으면 AI 지배국의 심사도 정지됩니다.</p>}
 </div></Localise>;
}

export function PermissionBanner({requests,open}:{requests:Permission[];open:(id:number)=>void}){
 const pending=requests.filter(r=>r.status==='pending'),approved=requests.filter(r=>r.status==='approved');
 if(!pending.length&&!approved.length)return null;
 return <Localise><section className="approval-banner" aria-label="지배국 승인 상태">
  <div role="status" aria-live="polite"><Clock3 size={28}/><div><strong>{pending.length?'지배국 승인 대기':'지배국 승인 완료'}</strong><p>{pending.length?'허가를 받기 전에는 요청한 활동이 실행되지 않습니다.':'원래 화면에서 승인된 명령을 다시 실행하세요.'}</p></div></div>
  <div className="approval-request-list">{[...pending,...approved].map(r=><Btn key={r.id} kind="secondary" onClick={()=>open(r.id)}>{r.status==='approved'?'승인 완료':'승인 대기'} · {permissionLabel(r)}{r.targetName&&<> · <UserText>{r.targetName}</UserText></>}</Btn>)}</div>
 </section></Localise>;
}

export function PermissionNotices({s,prompt}:{s:State;prompt:{id:number;version:number}|null}){
 const requests=subjectPermissions(s),signature=requests.map(r=>`${r.id}:${r.status}`).join('|');
 const [shown,setShown]=useState<number|null>(null),seen=useRef(new Set<string>()),booted=useRef(false),latest=useRef(requests);latest.current=requests;
 useEffect(()=>{
  const changed=latest.current.filter(r=>!seen.current.has(`${r.id}:${r.status}`)&&(booted.current||r.status!=='denied'));
  for(const r of latest.current)seen.current.add(`${r.id}:${r.status}`);
  booted.current=true;
  const next=changed.at(-1);if(next)setShown(next.id);
 },[signature]);
 useEffect(()=>{if(prompt&&latest.current.some(r=>r.id===prompt.id))setShown(prompt.id);},[prompt]);
 const request=requests.find(r=>r.id===shown);
 return <Localise><><PermissionBanner requests={requests} open={setShown}/>
  <AlertDialog open={!!request} onOpenChange={open=>{if(!open)setShown(null);}}><AlertDialogContent className={`approval-dialog approval-${request?.status||'pending'}`}>
   <AlertDialogHeader><div className="approval-icon"><NoticeIcon status={request?.status||'pending'}/></div><AlertDialogTitle>{noticeTitle(request?.status||'pending')}</AlertDialogTitle><AlertDialogDescription asChild><div>{request&&<PermissionNoticeBody s={s} request={request}/>}</div></AlertDialogDescription></AlertDialogHeader>
   <AlertDialogFooter><AlertDialogAction>확인</AlertDialogAction></AlertDialogFooter>
  </AlertDialogContent></AlertDialog>
 </></Localise>;
}
