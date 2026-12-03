'use client';
import {useState} from 'react';
import type {Game} from '@/lib/game';
import {teamOf} from '@/lib/football-common';
import {allowedRoles,deletePlaybook,loadPlaybook,savePlaybook,setAssignment} from '@/lib/football-playbooks';
import type {Assignment} from '@/lib/management-types';
import {Button} from './ui/button';
import {Input} from './ui/input';
import {Panel,Pick,Confirm} from './game-ui';
import type {Act} from './roster-center';
const roles:Record<Assignment['role'],string>={balanced:'기본 역할',block:'블로킹 우선',short:'짧은 패스 루트',deep:'깊은 패스 루트',contain:'외곽·커버 유지',rush:'패스 러시'};
export function PlaybookLibrary({g,act}:{g:Game;act:Act}){
 const t=teamOf(g),locked=!!g.match||g.career.mode!=='manager'||g.career.job!==t.id;
 const [name,setName]=useState('내 플레이북'),[selected,setSelected]=useState('');
 const roster=g.players.filter(p=>p.team===t.id),p=roster.find(p=>p.id===selected)??roster[0];
 const assignment=p?(t.tactics.assignments?.[p.id]??{role:'balanced',usage:2,aggression:'normal'}):null;
 return <><Panel><div className="row justify-between mb-4"><div><div className="eyebrow">TEAM PLAYBOOKS</div><h2 className="section-title mt-2 mb-1">플레이북 보관함</h2><p className="small muted">{t.name} 전용 3개 슬롯 · 포메이션, 뎁스 차트, 선수별 지시를 함께 저장합니다.</p></div><Input className="max-w-xs" aria-label="플레이북 이름" maxLength={40} value={name} disabled={locked} onChange={e=>setName(e.target.value)}/></div><div className="grid md:grid-cols-3 gap-4">{[1,2,3].map(slot=>{const saved=t.playbooks?.find(p=>p.slot===slot);return <div className="panel stack" key={slot}><div className="row justify-between"><span className="eyebrow">SLOT 0{slot}</span><span className="small muted">{saved?.savedAt}</span></div><h3 className="font-bold">{saved?.name??'비어 있는 슬롯'}</h3><p className="small muted">{saved?`${saved.tactics.offense} / ${saved.tactics.defense} · 선수 지시 ${Object.keys(saved.tactics.assignments??{}).length}개`:'현재 설정을 저장하세요.'}</p><div className="row">{saved?<Confirm title={`${slot}번 슬롯을 덮어쓸까요?`} description="현재 포메이션과 선수 지시로 기존 플레이북을 교체합니다." disabled={locked} onConfirm={()=>act(d=>savePlaybook(d,slot,name),'플레이북을 저장했습니다.')}>덮어쓰기</Confirm>:<Button disabled={locked} onClick={()=>act(d=>savePlaybook(d,slot,name),'플레이북을 저장했습니다.')}>저장</Button>}<Button variant="outline" disabled={locked||!saved} onClick={()=>act(d=>loadPlaybook(d,slot),'플레이북을 적용했습니다. 팀을 떠난 선수는 자동 선발로 대체됩니다.')}>불러오기</Button>{saved&&<Confirm title="저장한 플레이북을 삭제할까요?" description="현재 적용된 전술은 유지됩니다." disabled={locked} onConfirm={()=>act(d=>deletePlaybook(d,slot))}>삭제</Confirm>}</div></div>;})}</div></Panel>
 {p&&assignment&&<Panel><h3 className="section-title">선수별 세부 지시</h3><div className="grid md:grid-cols-4 gap-4"><Pick label="선수" value={p.id} options={roster.map(p=>({value:p.id,label:`${p.pos} · ${p.name}`}))} onChange={setSelected}/><Pick label="역할" value={assignment.role} options={allowedRoles(p.pos).map(value=>({value,label:roles[value]}))} disabled={locked} onChange={role=>act(d=>setAssignment(d,p.id,{...assignment,role:role as Assignment['role']}))}/><Pick label="타깃 우선도" value={String(assignment.usage)} options={[{value:'1',label:'낮음'},{value:'2',label:'표준'},{value:'3',label:'높음'}]} disabled={locked} onChange={v=>act(d=>setAssignment(d,p.id,{...assignment,usage:Number(v) as 1|2|3}))}/><Pick label="플레이 위험 감수" value={assignment.aggression} options={[{value:'safe',label:'안전하게'},{value:'normal',label:'균형'},{value:'aggressive',label:'적극적으로'}]} disabled={locked} onChange={v=>act(d=>setAssignment(d,p.id,{...assignment,aggression:v as Assignment['aggression']}))}/></div><p className="small muted mt-4">루트·우선도는 패스 타깃에, 블로킹과 러시는 색 확률에, 외곽 유지는 바깥 러시에 영향을 줍니다. 안전한 플레이는 추가 진루와 실책 위험을 함께 줄입니다.</p></Panel>}</>;
}
