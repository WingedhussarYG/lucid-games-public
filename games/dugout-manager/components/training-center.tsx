'use client';
import {useState} from 'react';
import type {Game,Player,Team,TrainingFocus,Position} from '@/lib/game';
import {roster} from '@/lib/roster';
import {energy,sharpness,TRAINING_LABELS,POSITIONS,positionPlan,setTeamTraining,setIndividualTraining} from '@/lib/training';
import {Button} from '@/components/ui/button';
import {Input} from '@/components/ui/input';
import {Progress} from '@/components/ui/progress';
import {Table,TableHeader,TableHead,TableBody,TableRow,TableCell} from '@/components/ui/table';
import {Sheet,SheetContent,SheetHeader,SheetTitle,SheetDescription} from '@/components/ui/sheet';
import {Panel,Choice,EmptyState} from './game-ui';
import type {Mutate} from './roster-center';

export function PlayerCondition({p}:{p:Player}){return <span className="player-condition"><span>체력 <b>{Math.round(energy(p))}%</b></span><span>경기 감각 <b>{Math.round(sharpness(p))}%</b></span></span>;}
export function TeamTraining({g,team,mutate}:{g:Game;team:Team;mutate:Mutate}){
 return <Panel title="팀 훈련" className="mb-5"><div className="p-5 space-y-4"><Choice label="팀 훈련 방식" value={team.training||'recovery'} disabled={!!g.match||g.career.mode==='owner'} onChange={v=>mutate(s=>setTeamTraining(s,team.id,v as 'recovery'|'practice'),'팀 훈련을 변경했습니다.')} options={[{value:'recovery',label:'회복 훈련 · 체력 회복'},{value:'practice',label:'실전 훈련 · 경기 감각 회복'}]}/><p className="training-explanation">출전하면 체력이 소모되고 경기 감각이 올라갑니다. 결장하면 경기 감각이 조금씩 내려갑니다. 훈련은 날짜 진행 시 하루 한 번 적용됩니다.</p><p className="hint">실전 훈련은 체력을 조금 소모합니다. 개별 훈련을 지정한 선수는 그 훈련을 우선합니다. 대표팀에 소집된 선수는 대회 기간에 대표팀 훈련을 따르며 하루에 중복 훈련하지 않습니다.</p></div></Panel>;
}
export function IndividualTrainingControls({g,team,p,mutate}:{g:Game;team:Team;p:Player;mutate:Mutate}){
 const [choosing,setChoosing]=useState(false),[target,setTarget]=useState<Position>(p.training?.position?.target||POSITIONS.find(pos=>pos!==p.pos)!);
 const disabled=!!g.match||g.career.mode==='owner',focus=p.training?.focus||'team',program=p.training?.position,plan=positionPlan(p,target,team);
 return <Panel title="개별 훈련"><div className="p-4 space-y-4"><PlayerCondition p={p}/><Choice label={`${p.name} 개별 훈련`} value={choosing?'position':focus} disabled={disabled} onChange={v=>{if(v==='position'){setChoosing(true);return;}setChoosing(false);mutate(s=>setIndividualTraining(s,team.id,p.id,v as TrainingFocus),'개별 훈련을 변경했습니다.');}} options={Object.entries(TRAINING_LABELS).map(([value,label])=>({value,label}))}/>
 {(choosing||focus==='position')&&<div className="space-y-3"><Choice label="목표 포지션" value={target} disabled={disabled} onChange={v=>setTarget(v as Position)} options={POSITIONS.filter(pos=>pos!==p.pos).map(pos=>({value:pos,label:pos}))}/><div className="detail-grid"><span>필요 훈련일<b>{plan.total}일</b></span><span>예상 성공률<b>{plan.chance}%</b></span></div><Button disabled={disabled||target===p.pos} onClick={()=>{mutate(s=>setIndividualTraining(s,team.id,p.id,'position',target),'포지션 전환 훈련을 설정했습니다.');setChoosing(false);}}>{program?.status==='active'&&program.target===target?'전환 훈련 계속하기':'전환 훈련 시작'}</Button><p className="hint">새 목표를 시작하면 이전 전환 진행률이 초기화됩니다. 다른 종류의 훈련을 선택하면 진행률을 보존한 채 일시정지합니다.</p></div>}
 {program&&<div className="position-progress"><div><b>{program.target} 전환</b><span>{program.status==='succeeded'?'성공':program.status==='failed'?'실패':focus!=='position'?'일시정지':p.injuryUntil>g.day?'부상으로 중단':'훈련 중'}</span></div><Progress aria-label="포지션 전환 진행률" value={program.days/program.total*100}/><p>{program.days} / {program.total}훈련일 · 성공률 {program.chance}%</p>{program.finished&&<p>{program.finished} 완료</p>}</div>}
 <p className="hint">전환에는 수개월이 걸리며 부상·낮은 체력은 완료를 늦춥니다. 성공하면 주 포지션이 변경되고 기존 포지션은 부 포지션으로 유지됩니다. 실패하면 기존 포지션을 유지하며 재도전할 수 있습니다.</p></div></Panel>;
}
export function TrainingCenter({g,team,mutate}:{g:Game;team:Team;mutate:Mutate}){
 const [search,setSearch]=useState(''),[selected,setSelected]=useState('');const players=roster(g,team.id,false).filter(p=>p.name.toLowerCase().includes(search.toLowerCase()));const current=g.players.find(p=>p.id===selected);
 return <><TeamTraining g={g} team={team} mutate={mutate}/><Panel title="선수별 훈련" aside={<Input className="max-w-48" aria-label="훈련 선수 검색" placeholder="선수 검색" value={search} onChange={e=>setSearch(e.target.value)}/>}><Table><TableHeader><TableRow>{['선수','포지션','체력 · 경기 감각','개별 훈련','전환 진행',''].map(s=><TableHead key={s}>{s}</TableHead>)}</TableRow></TableHeader><TableBody>{players.map(p=><TableRow key={p.id}><TableCell><button className="player-name" onClick={()=>setSelected(p.id)}>{p.name}</button></TableCell><TableCell>{p.pos}</TableCell><TableCell><PlayerCondition p={p}/></TableCell><TableCell>{TRAINING_LABELS[p.training?.focus||'team']}</TableCell><TableCell>{p.training?.position?`${p.training.position.target} · ${p.training.position.days}/${p.training.position.total}일`:'—'}</TableCell><TableCell><Button size="sm" variant="outline" onClick={()=>setSelected(p.id)}>훈련 설정</Button></TableCell></TableRow>)}</TableBody></Table>{!players.length&&<EmptyState>조건에 맞는 선수가 없습니다.</EmptyState>}</Panel><Sheet open={!!current} onOpenChange={o=>!o&&setSelected('')}><SheetContent className="overflow-y-auto sm:max-w-lg"><SheetHeader><SheetTitle>{current?.name} · 개별 훈련</SheetTitle><SheetDescription>체력과 경기 감각, 목표 포지션을 관리합니다.</SheetDescription></SheetHeader>{current&&<div className="p-5"><IndividualTrainingControls key={current.id} g={g} team={team} p={current} mutate={mutate}/></div>}</SheetContent></Sheet></>;
}
