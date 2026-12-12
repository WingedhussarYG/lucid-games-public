'use client';
import {useState} from 'react';
import {Dumbbell,Heart,Target,Goal,ArrowRight,ClipboardCheck} from 'lucide-react';
import {type Game,type Player,train} from '@/lib/game';
import {adjacentPositions,proficiency,setIndividualTraining,type IndividualTraining} from '@/lib/player-development';
import {advanceCareerDays} from '@/lib/career-calendar';
import {CareerPick} from './career-setup';
import {PlayerCondition} from './player-condition';
import {Table,TableHeader,TableHead,TableBody,TableRow,TableCell} from './ui/table';
import {Progress} from './ui/progress';
import './tactical-readiness.css';
import {nextFixture,teamName} from '@/lib/game';
import {readinessView,READINESS_LABEL,PREP_MAX,TACTICAL_SESSION} from '@/lib/tactical-readiness';
import {GROWTH_GROUPS,GROUP_LABEL,defaultGroup,type GrowthGroup} from '@/lib/player-growth';
import {GrowthPanel} from './growth-panel';
import {ProgrammePanel,PromisePanel} from './development-panels';
/** FB-04: understanding of each part of the current plan, and the preparation for the next opponent. */
export function TacticalReadiness({g}:{g:Game}){
 const v=readinessView(g),f=nextFixture(g),opponent=f?(f.h===g.teamId?f.a:f.h):undefined,prepTeam=v.prep?g.teams.find(t=>t.id===v.prep!.opponent):undefined,stale=!!v.prep&&v.prep.opponent!==opponent;
 return <section className="panel tactical-readiness" aria-label="전술 이해도"><div className="panel-head"><h2>전술 이해도</h2><span className="muted">경기력 영향 −{v.penalty.toFixed(1)}</span></div>
  <p className="readiness-note">전술의 각 부분을 따로 익힙니다. 바꾼 부분만 이해도가 내려가고(최대 40), 나머지는 유지됩니다. 전술 훈련과 경기 출전으로 올라갑니다.</p>
  <ul className="readiness-parts">{v.parts.map(p=><li key={p.id} data-changed={p.changed||undefined}><span>{READINESS_LABEL[p.id]}</span><Progress value={p.value}/><b>{Math.round(p.value)}</b>{p.changed&&<small>변경됨 · 적응 필요</small>}</li>)}</ul>
  {!v.tracked&&<p className="readiness-note">첫 전술 훈련이나 경기부터 이해도를 기록합니다. 그 전에는 경기력에 영향이 없습니다.</p>}
  <p className="readiness-note">{v.prep&&prepTeam&&!stale?`경기 준비: ${teamName(prepTeam)} 상대 ${v.prep.level}/${PREP_MAX}단계 · 그 경기가 끝나면 사라집니다.`:stale?'준비한 상대와 다음 상대가 달라 경기 준비 효과가 없습니다.':'경기 준비 훈련을 하면 다음 상대에게만 효과가 있습니다.'}</p>
 </section>;
}

const focuses=[{value:'team',label:'팀 훈련 따르기'},{value:'recovery',label:'회복 훈련'},{value:'sharpness',label:'실전 훈련'},{value:'technique',label:'기술 훈련'}];
export function IndividualPlan({g,p,act}:{g:Game;p:Player;act:(fn:(g:Game)=>Game,success?:string)=>void}){
 const targets=adjacentPositions(p),plan=p.individualTraining;
 const locked=!!g.match||!!g.career?.national?.match;
 return <div className="individual-plan"><CareerPick label={p.name+' 개별 훈련'} value={plan?.focus||'team'} onChange={v=>act(x=>setIndividualTraining(x,p.id,v as IndividualTraining['focus']|'team',v==='position'?targets[0]:undefined))} options={[...focuses,...(targets.length?[{value:'position',label:'포지션 전환'}]:[])]}/>{plan?.focus==='technique'&&<CareerPick label={p.name+' 기술 훈련 분야'} value={plan.group||defaultGroup(p)} onChange={v=>act(x=>setIndividualTraining(x,p.id,'technique',undefined,v as GrowthGroup))} options={GROWTH_GROUPS.filter(x=>x!=='keeping'||p.pos==='GK').map(value=>({value,label:GROUP_LABEL[value]}))}/>}{plan?.focus==='position'&&<><CareerPick label={p.name+' 전환 포지션'} value={plan.target!} onChange={target=>act(x=>setIndividualTraining(x,p.id,'position',target))} options={targets.map(value=>({value,label:`${p.pos} → ${value}`}))}/><span className="position-progress">{plan.target} 숙련도 {proficiency(p,plan.target!).toFixed(1)}% / 90%</span><Progress value={proficiency(p,plan.target!)/90*100}/><small>현재 주 포지션 {p.pos} · {proficiency(p,p.pos).toFixed(1)}%</small></>}{locked&&<small>경기 종료 후 변경 가능</small>}</div>;
}
export function TrainingCenter({g,act}:{g:Game;act:(fn:(g:Game)=>Game,success?:string)=>void}){
 const [query,setQuery]=useState('');const squad=g.players.filter(p=>p.teamId===g.teamId&&p.name.toLowerCase().includes(query.toLowerCase()));const locked=!!g.match||!!g.career?.national?.match;
 return <><div className="training-grid">{[{name:'전술',icon:Target,desc:'현재 전술의 이해도를 높입니다. 선수 능력은 오르지 않습니다.',effect:`전술 이해도 +${TACTICAL_SESSION} · 체력 −2 · 1.5시간`},{name:'기술',icon:Goal,desc:'볼 터치와 패스, 슈팅을 훈련합니다. 전술 이해도는 오르지 않습니다.',effect:'경험 +1 · 체력 −3 · 2시간'},{name:'실전',icon:Dumbbell,desc:'연습 경기로 부족한 경기 감각을 회복합니다.',effect:'경기 감각 +6 · 체력 −4 · 1.5시간'},{name:'회복',icon:Heart,desc:'출전으로 소모된 체력을 회복합니다.',effect:'체력 +8 · 0.5시간'},{name:'경기 준비',icon:ClipboardCheck,desc:'다음 상대를 분석해 준비합니다. 그 경기에만 효과가 있습니다.',effect:'다음 상대 대비 +1단계 · 체력 −1 · 1시간'}].map(t=><button key={t.name} className={'training-card panel '+(g.training===t.name?'active':'')} disabled={locked} onClick={()=>act(x=>({...x,training:t.name}))}><t.icon size={26}/><h2>{t.name} 훈련</h2><p>{t.desc}</p><small>{t.effect}</small></button>)}</div>
 <TacticalReadiness g={g}/><section className="panel training-summary"><div><h2>오늘의 {g.training} 훈련</h2><p>개별 계획이 있는 선수에게는 해당 훈련을 우선 적용합니다. 부상·당일 출전·국가대표 차출 선수는 쉽니다.</p></div><button className="primary" disabled={locked||g.trainedDay===g.day} onClick={()=>act(train,'오늘 훈련을 마쳤습니다.')}><Dumbbell size={16}/>{g.trainedDay===g.day?'오늘 훈련 완료':'훈련 진행'}</button></section>
 <section className="panel individual-training"><div className="panel-head"><h2>선수 개별 훈련</h2><button className="secondary" disabled={locked} onClick={()=>act(x=>advanceCareerDays(x,1),'하루를 진행했습니다. 예정 경기는 수석코치가 대행합니다.')} >하루 진행<ArrowRight size={15}/></button></div><div className="training-guidance"><p>개별 계획은 날짜가 진행될 때 하루 한 번 적용됩니다. 오늘 훈련을 마친 선수는 중복 훈련하지 않습니다.</p><p>미출전 시 경기 감각이 하루 0.65 하락합니다. 휴식으로 체력이 하루 3 회복되며, 출전 시간에 비례해 체력이 줄고 경기 감각이 오릅니다.</p><p>인접 포지션 2~3개로만 전환할 수 있습니다. 훈련당 대상 숙련도 +1.5, 기존 주 포지션 −0.4(최저 50). 대상 숙련도 90에 도달하면 주 포지션이 바뀌고 훈련을 마칩니다. 골키퍼는 전환 대상에서 제외됩니다.</p><p>원본에 세부 포지션이 없는 선수는 수비수 CB, 미드필더 CM, 공격수 ST를 초기 주 포지션으로 사용합니다.</p><input className="text-input" aria-label="개별 훈련 선수 검색" placeholder="선수 검색" value={query} onChange={e=>setQuery(e.target.value)}/></div><Table><TableHeader><TableRow><TableHead>선수 / 주 포지션</TableHead><TableHead>체력 · 경기 감각</TableHead><TableHead>개별 계획</TableHead><TableHead>상태</TableHead></TableRow></TableHeader><TableBody>{squad.map(p=><TableRow key={p.id}><TableCell><b>{p.name}</b><small className="training-player-position">{p.pos} · 숙련도 {proficiency(p,p.pos).toFixed(1)}%</small></TableCell><TableCell><PlayerCondition p={p}/></TableCell><TableCell><IndividualPlan g={g} p={p} act={act}/></TableCell><TableCell>{p.injury?`부상 ${p.injury}일`:p.trainedDay===g.day?'오늘 완료':p.individualTraining?'매일 진행':'팀 훈련 대기'}</TableCell></TableRow>)}</TableBody></Table>{!squad.length&&<p className="empty-state">조건에 맞는 선수가 없습니다.</p>}</section><GrowthPanel g={g}/><ProgrammePanel g={g} act={act}/><PromisePanel g={g} act={act}/></>;
}
