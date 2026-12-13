'use client';
// Circuit character (GP-02), practice programmes (GP-03) and the strategy outlook (GP-04) on the race screen.
import {Button} from '@/components/ui/button';
import type {Component,Game,PracticeProgram} from '@/lib/types';
import {COMPONENTS,TYRES} from '@/lib/data';
import {PRACTICE,PRACTICE_PROGRAMS,driverOf,insightOf,teamOf,teamRanking,trackOf,wearSpread} from '@/lib/game';
import {areaValue,carScore,characterLabel,trackCharacter} from '@/lib/circuit';
import {useLanguage} from './language-provider';
import {strategyOutlook} from '@/lib/strategy-outlook';
import {Panel,TyreBadge,type Act} from './pit-ui';
const PROGRAM_NAME:Record<PracticeProgram,string>={balanced:'균형 프로그램',setup:'세팅 집중',longRun:'롱런 데이터',qualifying:'예선 시뮬레이션'};
const PROGRAM_NOTE:Record<PracticeProgram,string>={balanced:'세팅과 타이어 자료를 고르게 모읍니다.',setup:'세팅을 더 다듬지만 타이어 마모 자료는 적습니다.',longRun:'긴 주행으로 마모를 정확히 재지만 세팅 시간이 줄고 미디엄 1세트를 더 씁니다.',qualifying:'경기 감각을 끌어올리지만 소프트 1세트를 더 쓰고 마모 자료는 거의 없습니다.'};
const pct=(v:number)=>`${Math.round(v*100)}%`;
const sec=(v:number)=>`${v>=0?'+':''}${v.toFixed(1)}초`;
function Bar({label,value}:{label:string;value:number}){return <div className="space-y-1"><div className="row justify-between small"><span className="muted">{label}</span><b className="mono">{pct(value)}</b></div><div className="progress-line"><span style={{width:pct(value)}}/></div></div>;}
export function CircuitCard({g}:{g:Game}){
 const tr=trackOf(g),c=trackCharacter(tr),v=areaValue(tr),t=teamOf(g);
 const ranked=[...g.teams].sort((a,b)=>carScore(b.car,tr)-carScore(a.car,tr)),rank=ranked.findIndex(x=>x.id===t.id)+1,season=teamRanking(g).findIndex(x=>x.id===t.id)+1;
 return <Panel><h3 className="panel-title">서킷 특성 · {characterLabel(c)}</h3><div className="space-y-3"><Bar label="직선 비중 (파워유닛)" value={c.power}/><Bar label="저속 코너 (다운포스)" value={c.downforce}/><Bar label="노면 마모 (기계적 그립)" value={c.mechanical}/></div>
  <p className="small muted mt-4">부문 1점당 랩타임 단축</p><div className="grid2 small mt-1">{(Object.keys(COMPONENTS) as Component[]).map(a=><p key={a} className="row justify-between"><span className="muted">{COMPONENTS[a]}</span><b className="mono">{(v[a]).toFixed(3)}초</b></p>)}</div>
  <p className="small mt-4">이 서킷 차량 경쟁력 {rank}위 / {g.teams.length}팀 · 시즌 순위 {season}위</p><p className="small muted mt-1">모든 팀에 같은 기준을 적용합니다. 같은 개발 점수라도 서킷에 따라 이득이 달라집니다.</p></Panel>;
}
import {pairOutlook,crewStats} from '@/lib/crew';
import {pitStopLoss} from '@/lib/race';
export function PairPlan({g}:{g:Game}){
 const t=teamOf(g),d=t.crewDrill,s=crewStats(g,t),plans=pairOutlook(g,pitStopLoss(g,t.id));
 return <Panel><h3 className="panel-title">두 차량 정차 예상 · 2바퀴 기준</h3>
 <p className="small">피로 {Math.round(d?.fatigue||0)}% · 실수 {(s.risk*100).toFixed(1)}% · 긴 정차 {d?.slow||0}/{d?.count||0} · 평균 증감 {((d?.sum||0)/(d?.count||1)).toFixed(2)}s</p>
 <p className="small muted">노면·마모·손상 반영 · 두 차량의 정비 비용 포함</p>
 {plans.map(x=><div key={x.i} className="row justify-between small"><span>{['동시 진입','1번 차 우선 · 1랩 차','2번 차 우선 · 1랩 차','1번 차만 진입','2번 차만 진입'][x.i]}</span><b>{x.total.toFixed(1)}s ({x.low.toFixed(1)}–{x.high.toFixed(1)})</b></div>)}
 {!!d?.reserve&&<small>지난 시즌 장기 운영 적립 {d.reserve.toLocaleString()}</small>}</Panel>;
}
export function PracticePlanner({g,act,busy}:{g:Game;act:Act;busy:boolean}){
 const w=g.weekend!,done=w.practiceDone,mine=w.insight?.[g.teamId],chosen=w.practicePlan??'balanced';
 if(done&&mine){const spread=wearSpread(mine.tyreConfidence);return <Panel><h3 className="panel-title">연습 결과 · {PROGRAM_NAME[mine.program]}</h3><p className="small">타이어 마모 추정: 기준 대비 {Math.round(mine.wearEstimate*100)}% (±{Math.round(spread*mine.wearEstimate*100)}%p)</p><p className="small mt-1">정보 확신도 {pct(mine.tyreConfidence)} · 두 차량 세팅 {w.setup.join(' / ')}%</p><p className="small muted mt-3">추정치는 주말 동안 바뀌지 않습니다. 다른 팀도 같은 규칙으로 프로그램을 고르고 같은 비용을 치릅니다.</p></Panel>;}
 return <Panel><h3 className="panel-title">피트 크루 일정</h3>
 <div className="row">{(['speed','precision','rest'] as const).map((mode,i)=><Button key={mode} disabled={busy||(teamOf(g).crewDrill?.mode||'precision')===mode} onClick={()=>act({type:'crewDrill',mode})}>{['속도','정확도','휴식'][i]}</Button>)}</div>
 <p className="small muted">속도 훈련은 피로가 빠르게 쌓입니다. 연전에서는 휴식으로 실수를 줄일 수 있습니다.</p>
 <h3 className="panel-title">연습 프로그램</h3><div className="grid2">{PRACTICE_PROGRAMS.map(p=>{const x=PRACTICE[p],extra=Object.entries(x.extra).map(([tyre,n])=>`추가 타이어 ${TYRES[tyre as keyof typeof TYRES].name} ${n}세트`).join(', ');return <button type="button" key={p} className={`partner-choice ${chosen===p?'selected':''}`} aria-pressed={chosen===p} disabled={busy} onClick={()=>act({type:'practiceProgram',program:p})}><span className="block"><b>{PROGRAM_NAME[p]}</b><span className="block small muted mt-1">{PROGRAM_NOTE[p]}</span><span className="block small mt-1">마모 정보 확신도 {pct(x.confidence)} · 세팅 {x.setup>0?'+':''}{x.setup}</span><span className="block small muted">체력 −{x.fitness} · 차량 상태 −{x.condition}</span>{extra&&<span className="block small muted">{extra}</span>}</span></button>;})}</div><p className="small muted mt-2">선택: {PROGRAM_NAME[chosen]} · 연습 주행 버튼을 누르면 적용됩니다.</p></Panel>;
}
export function StrategyOutlookPanel({g,id,act,disabled}:{g:Game;id:string;act:Act;disabled:boolean}){
 const labels:Record<string,string>={ko:'우천|대기|두 차량 정차 손실|같은 랩 1초 간격 가정',en:'Rain|Queue|Combined pit loss|Assumes a 1 s gap on the same lap',ja:'雨天|待機|2台のピット損失|同一周で1秒差を想定',zh:'降雨|等候|双车进站损失|假设同圈相隔1秒',de:'Regen|Wartezeit|Boxenverlust beider Autos|1 s Abstand in derselben Runde',es:'Lluvia|Espera|Pérdida conjunta|1 s de separación en la misma vuelta',fr:'Pluie|Attente|Perte cumulée|Écart de 1 s au même tour'};
 const lang=useLanguage().slice(0,2),a=(labels[lang]||labels.en).split('|');
 const copy:Record<string,string>={
 ko:'예상 완주|건조 노면|기상·교통을 반영한 32회 추정의 중앙값 순서입니다. 두 차량의 정차 손실에는 팀 동료의 계획도 포함됩니다.|두 차량의 정차 손실 최소|우천·중립화 차이는 건조 노면 기준',
 en:'Finish estimate|Dry track|Ranked by median finish time over 32 weather and traffic simulations. Combined pit loss includes the other car’s plan.|Lowest combined pit loss|Rain and flag differences from dry pace',
 ja:'予想完走時間|ドライ|天候と混雑を考慮した32回の中央値順。合計損失には僚車の予定も含みます。|2台の損失が最小|雨天・中立化とドライとの差',
 zh:'预计完赛|干地|按天气和车流模拟32次的中位数排序。总进站损失包括队友计划。|双车进站损失最少|雨天及安全车相对干地的差值',
 de:'Zielzeit|Trocken|Median aus 32 Simulationen mit Wetter und Verkehr. Die Boxenverluste berücksichtigen beide Autos.|Kleinster gemeinsamer Boxenverlust|Regen und Neutralisierung gegenüber trockener Strecke',
 es:'Tiempo estimado|En seco|Mediana de 32 simulaciones de clima y tráfico. Las pérdidas de boxes incluyen el plan del compañero.|Menor pérdida conjunta en boxes|Diferencias por lluvia y banderas respecto al tiempo en seco',
 fr:'Temps estimé|Sur le sec|Médiane de 32 simulations avec météo et trafic. Les pertes aux stands incluent le plan du coéquipier.|Perte cumulée minimale|Écarts sous la pluie et sous neutralisation par rapport au sec'};
 const b=(copy[lang]||copy.en).split('|');
 const clock=(n:number)=>{const ds=Math.round(n*10);return Math.floor(ds/600)+':'+String(Math.floor(ds%600/10)).padStart(2,'0')+'.'+ds%10;};
 const delta=(v:number)=>(v>0?'+':'')+v.toFixed(1)+'s';
 const o=strategyOutlook(g,id);if(!o||!o.options.length)return null;const d=driverOf(g,id),s=g.weekend!.strategies[id],info=insightOf(g.weekend!,d.team!);
 const options=[...o.options].sort((l,r)=>Number(r.valid)-Number(l.valid)||l.expected!-r.expected!);
 const best=options[0].expected!;
 const joint=options.filter(x=>x.valid).sort((l,r)=>l.joint!-r.joint!)[0];
 const current=o.options.find(x=>x.start===s?.startTyre&&JSON.stringify(x.plan)===JSON.stringify(s.plan));
 return <Panel><h3 className="panel-title">전략 전망 · {d.name}</h3>{o.wet&&<p className="small text-amber-300 mb-2">젖은 노면이 예상됩니다. 아래 건조 전략은 노면이 마른 뒤의 참고값입니다.</p>}
  <p className="small">{b[2]}</p>
  <div className="scroll-x"><table className="data-table w-full"><thead><tr><th className="text-left">타이어 순서</th><th className="text-left">피트 랩</th><th className="text-right">{b[0]}</th><th className="text-right">범위</th><th className="text-right">최저 타이어</th><th/></tr></thead><tbody>{options.map((x,i)=><tr key={x.key} className={current?.key===x.key?'bg-accent':''}><td><span className="row gap-1">{[x.start,...x.plan.map(p=>p.tyre)].map((t,j)=><TyreBadge key={j} tyre={t}/>)}</span></td><td className="mono">{x.plan.map(p=>p.lap).join(' · ')}</td><td className="mono text-right">{clock(x.expected!)}<small className="block">{i===0&&x.valid?'추천':delta(x.expected!-best)}</small></td><td className="mono text-right">{clock(x.low)} – {clock(x.high)}</td><td className={`mono text-right ${x.minWear<24?'text-amber-300':''}`}>{Math.round(x.minWear)}%{!x.valid&&<span className="block small">추가 정차 예상</span>}</td><td className="text-right"><Button size="sm" variant={i===0?'default':'outline'} disabled={disabled||current?.key===x.key} onClick={()=>act({type:'strategy',driver:id,field:'startPlan',value:{start:x.start,plan:x.plan}},'전략을 적용했습니다.')}>{current?.key===x.key?'적용됨':'적용'}</Button></td></tr>)}</tbody></table></div>
  <details><summary>{a[0]} · SC / VSC · {a[1]} (s)</summary>
  <p>{b[4]} · {a[3]}</p>{options.map(x=><p key={x.key} style={{overflowWrap:'anywhere',marginBlock:8}}><strong>{x.key}</strong> · {b[1]} {clock(x.time)} · {a[0]} {delta(x.rainTime!-x.time)} · SC {delta(x.scTime!-x.time)} · VSC {delta(x.vscTime!-x.time)}<br/>{a[1]} {x.queue!.toFixed(1)}s · {a[2]} {x.joint!.toFixed(1)}s {x===joint&&<strong>· {b[3]}</strong>}</p>)}</details>
  <p className="small mt-3">마모 추정 {Math.round(o.wearEstimate*100)}% · 정보 확신도 {pct(info.tyreConfidence)} · 정차 손실 {o.pitLoss.toFixed(1)}초 · 추월 난도에 따른 정차당 교통 손실 약 {o.traffic.toFixed(1)}초</p>
  <p className="small muted mt-1">비 확률 {pct(o.rain)} · 세이프티카 가능성 약 {pct(o.safetyCar)}. 범위는 마모 추정 오차, 세이프티카 중 정차, 교통 체증, 비를 함께 반영한 값이며 순위를 약속하지 않습니다.</p>
  <p className="small muted mt-1">레이스와 같은 랩타임·마모·자동 피트 규칙으로 계산합니다. 타이어가 24% 밑으로 떨어지면 자동 피트가 계획에 없는 정차를 지시합니다.</p></Panel>;
}
