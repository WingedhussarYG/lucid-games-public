'use client';
import {Localise} from './localisation';

import {useEffect,useState} from 'react';
import {Btn,Choice} from './game-ui';
import {arrangePvpPlayers,defaultPvpLayout,pvpCapacity,pvpFormat,pvpTeams,validatePvpLayout,type PublicRoom,type PvpAction,type PvpAssignment,type PvpLayout,type Team} from '@/lib/pvp';

export function PvpLayoutFields({layout,onChange,disabled=false,minimum=1}:{layout:PvpLayout;onChange:(layout:PvpLayout)=>void;disabled?:boolean;minimum?:number}){
 const distribute=(count:number,total:number)=>Array.from({length:count},(_,i)=>Math.floor(total/count)+(i<total%count?1:0));
 const total=pvpCapacity(layout);
 return <Localise><fieldset className="pvp-layout-fields" disabled={disabled}><legend>대전 방식과 진영별 자리</legend>
  <div className="pvp-presets"><Btn kind="secondary" disabled={disabled} onClick={()=>onChange(defaultPvpLayout())}>5대5 기본</Btn><Btn kind="secondary" disabled={disabled||minimum>2} onClick={()=>onChange({mode:'teams',capacities:[1,1]})}>1대1</Btn><Btn kind="secondary" disabled={disabled} onClick={()=>onChange({mode:'ffa',capacities:Array(10).fill(1)})}>개인전</Btn></div>
  <div className="pvp-config"><Choice label="대전 방식" value={layout.mode} onChange={mode=>onChange({mode:mode as PvpLayout['mode'],capacities:mode==='ffa'?Array(Math.min(10,Math.max(minimum,total))).fill(1):distribute(2,Math.min(10,Math.max(2,total)))})} options={[{value:'teams',label:'팀전 · 자유 팀 구성'},{value:'ffa',label:'개인전 · 각자 독립 진영'}]}/><Choice label={layout.mode==='ffa'?'개인전 참가 슬롯 수':'참가 진영 수'} value={String(layout.capacities.length)} onChange={v=>onChange({mode:layout.mode,capacities:layout.mode==='ffa'?Array(+v).fill(1):distribute(+v,Math.min(10,Math.max(+v,total,minimum)))})} options={Array.from({length:9},(_,i)=>i+2).filter(n=>layout.mode!=='ffa'||n>=minimum).map(n=>({value:String(n),label:layout.mode==='ffa'?`${n}인 개인전`:`${n}개 진영`}))}/></div>
  {layout.mode==='teams'&&<div className="pvp-capacities">{pvpTeams(layout).map(t=><label key={t.id}><span style={{color:t.color}}>{t.name}</span><Choice label={`${t.name} 자리 수`} value={String(t.capacity)} onChange={v=>onChange({...layout,capacities:layout.capacities.map((c,i)=>i===pvpTeams(layout).findIndex(x=>x.id===t.id)?+v:c)})} options={Array.from({length:9},(_,i)=>({value:String(i+1),label:`${i+1}자리`}))}/></label>)}</div>}
  <p className={total>10||total<minimum?'pvp-layout-error':'micro'}>{pvpFormat(layout)} · 총 {total} / 10자리{total>10?' · 총 자리를 10 이하로 줄이세요.':total<minimum?` · 현재 참가자 ${minimum}명보다 적게 설정할 수 없습니다.`:' · 빈자리는 AI가 채웁니다.'}</p>
 </fieldset></Localise>;
}
export function PvpRoomSetup({room,busy,onCommand,onDirtyChange}:{room:PublicRoom;busy:boolean;onCommand:(a:PvpAction)=>void;onDirtyChange?:(dirty:boolean)=>void}){
 const [layout,setLayout]=useState<PvpLayout>(()=>structuredClone(room.layout)),[assignments,setAssignments]=useState<PvpAssignment[]>(()=>room.players.map(p=>({seat:p.id,team:p.team}))),[delegate,setDelegate]=useState('');
 const teams=pvpTeams(layout),total=pvpCapacity(layout);
 let error='';try{validatePvpLayout(layout);}catch(e){error=(e as Error).message;}
 if(total<room.players.length)error=`현재 참가자 ${room.players.length}명을 배치할 자리가 필요합니다.`;
 if(!error&&teams.some(t=>assignments.filter(a=>a.team===t.id).length>t.capacity))error='인원이 초과된 진영이 있습니다. 다른 참가자를 옮겨 자리를 맞추세요.';
 if(!error&&assignments.some(a=>!teams.some(t=>t.id===a.team)))error='모든 참가자를 현재 진영에 배치하세요.';
 const changeLayout=(next:PvpLayout)=>{setLayout(next);if(pvpCapacity(next)>=room.players.length)setAssignments(arrangePvpPlayers(assignments.map(a=>({id:a.seat,team:a.team})),next));};
 const changed=JSON.stringify(layout)!==JSON.stringify(room.layout)||assignments.some(a=>room.players.find(p=>p.id===a.seat)?.team!==a.team);
 useEffect(()=>{onDirtyChange?.(changed);return()=>onDirtyChange?.(false);},[changed,onDirtyChange]);
 return <Localise><section className="pvp-panel pvp-host-setup"><div className="pvp-section-title"><h2>방장 · 진영 구성</h2><span className="micro">기함 최대 10척</span></div><PvpLayoutFields layout={layout} onChange={changeLayout} disabled={busy} minimum={room.players.length}/>
  <fieldset disabled={busy} className="pvp-assignment-grid">{room.players.map(p=><label key={p.id}><span>{p.name}{p.mine?' · 나':''}</span><Choice label={`${p.name} 진영 배치`} value={assignments.find(a=>a.seat===p.id)?.team??''} onChange={v=>setAssignments(a=>a.map(x=>x.seat===p.id?{...x,team:v as Team}:x))} options={teams.map(t=>({value:t.id,label:`${t.name} · ${assignments.filter(a=>a.team===t.id).length}/${t.capacity}`}))}/></label>)}</fieldset>
  {error&&<p className="pvp-layout-error" role="status">{error}</p>}
  {changed&&<p className="pvp-layout-pending" role="status">변경 내용이 아직 적용되지 않았습니다. 적용하거나 되돌린 뒤 대전을 시작하세요.</p>}
  <div className="action-row"><Btn disabled={busy||!!error||!changed} onClick={()=>onCommand({type:'layout',layout,assignments,setupVersion:room.setupVersion,rosterVersion:room.rosterVersion})}>진영 구성 적용</Btn><Btn kind="secondary" disabled={busy||total<room.players.length||total>10} onClick={()=>setAssignments(arrangePvpPlayers(assignments.map(a=>({id:a.seat,team:a.team})),layout))}>빈자리 자동 배치</Btn>{changed&&<Btn kind="secondary" disabled={busy} onClick={()=>{setLayout(structuredClone(room.layout));setAssignments(room.players.map(p=>({seat:p.id,team:p.team})));}}>현재 구성으로 되돌리기</Btn>}</div>
  <p className="micro">팀이 가득 차도 참가자 둘의 진영을 바꾼 뒤 함께 적용할 수 있습니다. 구성을 적용하면 모든 참가자의 준비가 해제됩니다.</p>
  {room.players.length>1&&<div className="pvp-delegate"><Choice label="방장 권한을 받을 참가자" value={delegate} onChange={setDelegate} options={room.players.filter(p=>p.id!==room.hostSeat).map(p=>({value:p.id,label:p.name}))}/><Btn kind="secondary" disabled={busy||!delegate||!room.players.some(p=>p.id===delegate&&p.id!==room.hostSeat)} onClick={()=>onCommand({type:'transferHost',target:delegate,setupVersion:room.setupVersion,rosterVersion:room.rosterVersion})}>방장 권한 넘기기</Btn></div>}
 </section></Localise>;
}
