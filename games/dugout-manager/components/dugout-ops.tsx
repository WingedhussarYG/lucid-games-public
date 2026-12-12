'use client';
// Lineup page, second half: left/right plan and depth chart (BB-03), today's exceptions (CM-06), bullpen roles and
// workload (BB-04) and the season review from recorded splits (BB-05).
import {useState} from 'react';
import {RefreshCw} from 'lucide-react';
import {Button} from '@/components/ui/button';
import {Table,TableHeader,TableHead,TableBody,TableRow,TableCell} from '@/components/ui/table';
import {Tabs,TabsList,TabsTrigger} from '@/components/ui/tabs';
import type {Game,Team,Position} from '@/lib/game';
import {roster,userManaged} from '@/lib/roster';
import {isPitcher,ip} from '@/lib/rules';
import {bullpenBoard,setBullpenRole,ROLE_LABEL,bullpenPlan} from '@/lib/bullpen';
import {FIELD_POSITIONS,depthChart,setDepth,setVsLeft,setVsLeftSlot,setVsLeftPosition,setSubsMode,REST_FATIGUE} from '@/lib/lineup-plan';
import {seasonReview,rate,SMALL_PA} from '@/lib/split-records';
import type {Mutate} from './roster-center';
import {Panel,Choice} from './game-ui';

const NONE='__none';
export function DugoutOps({g,team,mutate}:{g:Game;team:Team;mutate:Mutate}){
 const own=userManaged(g,team.id),disabled=!own||!!g.match,ps=roster(g,team.id),names=new Map(g.players.map(p=>[p.id,p.name]));
 const batters=ps.filter(p=>!isPitcher(p)),depth=depthChart(g,team,ps,team.lineup.order),vsL=team.lineup.vsL,note=team.lineup.dayNote;
 const next=g.fixtures.filter(f=>!f.done&&(f.home===team.id||f.away===team.id)).sort((a,b)=>a.date.localeCompare(b.date))[0];
 const board=bullpenBoard(g,team,ps,next&&next.date>g.day?next.date:g.day),plan=bullpenPlan(g,team,ps),pen=board.map(b=>b.p);
 const roleChoice=(role:'closer'|'setup'|'long',index:number,current:string)=><Choice label={`${ROLE_LABEL[role]} ${index+1}`} value={current||NONE} disabled={disabled} onChange={v=>mutate(s=>setBullpenRole(s,team.id,role,index,v===NONE?'':v,roster(s,team.id)),'불펜 역할을 바꿨습니다.')} options={[...(role==='closer'?[]:[{value:NONE,label:'자동 · 비워 두기'}]),...pen.map(p=>({value:p.id,label:p.name}))]}/>;
 return <div className="two-columns mt-5 dugout-ops">
  <div className="space-y-5">
   <Panel title="좌우 플래툰 · 수비 뎁스"><div className="p-5 space-y-4">
    <label className="block"><span className="block mb-2">벤치 운용</span><Choice label="벤치 운용" value={team.lineup.subs==='manual'?'manual':'auto'} disabled={disabled} onChange={v=>mutate(s=>setSubsMode(s,team.id,v as 'auto'|'manual'),'벤치 운용 방식을 바꿨습니다.')} options={[{value:'auto',label:'자동 · 대타와 대수비를 규칙대로'},{value:'manual',label:'수동 · 경기 중 직접 교체'}]}/></label>
    <p className="hint">자동: 7회 이후 동점이거나 3점 차 이내로 뒤질 때 상대 투수와의 좌우 상성·타격 능력이 크게 앞서는 벤치 타자가 대타로 나서고(경기당 최대 3명), 9회 이후 1~3점 앞설 때 수비가 15 이상 나은 백업이 한 번 들어갑니다. 대타가 맡을 수 없는 수비 위치는 다음 수비 때 뎁스 백업으로 바뀝니다. AI 구단도 같은 규칙을 씁니다.</p>
    <div className="lineup-list" data-depth-chart>{FIELD_POSITIONS.map(pos=>{const slot=team.lineup.positions.indexOf(pos),starter=slot>=0?team.lineup.order[slot]:'';return <div className="lineup-row" style={{gridTemplateColumns:'32px minmax(0,1fr) minmax(0,1.4fr)'}} key={pos}><span className="order-number" translate="no">{pos}</span><span>{names.get(starter)||'—'}</span><Choice label={`${pos} 백업`} value={team.lineup.depth?.[pos]&&batters.some(p=>p.id===team.lineup.depth?.[pos])?team.lineup.depth[pos]!:NONE} disabled={disabled} onChange={v=>mutate(s=>setDepth(s,team.id,pos,v===NONE?'':v,roster(s,team.id)),'수비 백업을 지정했습니다.')} options={[{value:NONE,label:`자동 · ${names.get(depth[pos]||'')||'없음'}`},...batters.filter(p=>p.id!==starter).map(p=>({value:p.id,label:`${p.name} · ${p.pos}`}))]}/></div>;})}</div>
    <p className="hint">부상·1군 제외·피로({REST_FATIGUE} 이상)로 나설 수 없는 선발 타자는 그날만 이 백업으로 바뀌고, 저장한 라인업 계획은 그대로 남습니다.</p>
    <div className="flex flex-wrap gap-2 items-center"><b>좌완 선발 상대 라인업</b>{vsL?<><Button size="sm" variant="ghost" disabled={disabled} onClick={()=>mutate(s=>setVsLeft(s,team.id,roster(s,team.id),true),'좌완 상대 라인업을 다시 구성했습니다.')}><RefreshCw size={14}/>자동 구성</Button><Button size="sm" variant="outline" disabled={disabled} onClick={()=>mutate(s=>setVsLeft(s,team.id,[],false),'좌완 상대 라인업을 해제했습니다.')}>해제</Button></>:<Button size="sm" variant="outline" disabled={disabled} onClick={()=>mutate(s=>setVsLeft(s,team.id,roster(s,team.id),true),'좌완 상대 라인업을 만들었습니다.')}>만들기</Button>}</div>
    {vsL?<div className="lineup-list" data-vs-left>{vsL.order.map((id,index)=><div className="lineup-row" key={index}><span className="order-number">{index+1}</span><Choice label={`좌완 상대 ${index+1}번 타자`} value={id} disabled={disabled} onChange={v=>mutate(s=>setVsLeftSlot(s,team.id,index,v,roster(s,team.id)))} options={[...batters,...(!batters.some(p=>p.id===id)&&g.players.find(p=>p.id===id)?[g.players.find(p=>p.id===id)!]:[])].map(p=>({value:p.id,label:`${p.name} · ${p.bats==='L'?'좌타':p.bats==='S'?'양타':'우타'}`}))}/><Choice label={`좌완 상대 ${index+1}번 수비 위치`} value={vsL.positions[index]} disabled={disabled} onChange={v=>mutate(s=>setVsLeftPosition(s,team.id,index,v as Position))} options={['C','1B','2B','3B','SS','LF','CF','RF','DH'].map(v=>({value:v,label:v}))}/></div>)}</div>:<p className="hint">상대 선발이 좌완일 때 쓸 타순입니다. 만들지 않으면 위 선발 타순을 그대로 씁니다. 자동 구성은 좌투수 상대 상성(우타·양타)을 더해 고릅니다.</p>}
   </div></Panel>
   {own&&note&&<Panel title="최근 경기 라인업 예외" aside={<span className="muted">{note.date}</span>}><div className="p-5" data-day-note={note.changes.length}>
    <p className="hint">{note.plan==='vsL'?'좌완 선발 상대 라인업으로 출전했습니다.':'선발 타순 계획으로 출전했습니다.'}</p>
    {note.changes.length?<ul className="hint">{note.changes.map((c,i)=><li key={i}>{c.slot+1}번 {names.get(c.planned)||c.planned} → {names.get(c.used)||c.used} · {c.reason}</li>)}</ul>:<p className="hint">계획에서 바뀐 선수가 없습니다.</p>}
    <p className="hint">예외는 그 경기에만 적용되었고 저장한 계획은 바뀌지 않았습니다.</p>
   </div></Panel>}
  </div>
  <div className="space-y-5">
   <Panel title="불펜 역할 · 투구 부담"><div className="p-5 space-y-4">
    {own&&<div className="grid gap-3 sm:grid-cols-2">
     <label className="block"><span className="block mb-2">마무리</span>{roleChoice('closer',0,plan.closer)}</label>
     {[0,1].map(i=><label className="block" key={'s'+i}><span className="block mb-2">셋업 {i+1}</span>{roleChoice('setup',i,plan.setup[i]||'')}</label>)}
     {[0,1].map(i=><label className="block" key={'l'+i}><span className="block mb-2">롱릴리프 {i+1}</span>{roleChoice('long',i,plan.long[i]||'')}</label>)}
    </div>}
    <Table data-bullpen-board><TableHeader><TableRow>{['투수','역할','최근 3일 투구 수','상태'].map(x=><TableHead key={x}>{x}</TableHead>)}</TableRow></TableHeader><TableBody>{board.map(b=><TableRow key={b.p.id} data-blocked={b.block?'1':'0'}><TableCell>{b.p.name}</TableCell><TableCell>{ROLE_LABEL[b.role]}</TableCell><TableCell translate="no">{b.load.join(' / ')}</TableCell><TableCell>{b.block?<span className="gold">사용 불가 · {b.block}</span>:'가용'}</TableCell></TableRow>)}</TableBody></Table>
    <p className="hint">투입 순서: 9회 이후 1~3점 리드는 마무리, 7회 이후 동점~3점 리드는 셋업, 초반 강판·5점 차 이상은 롱릴리프, 그 밖에는 중간 계투. 그 역할이 사용 불가면 다음 역할로 넘어가며 사유를 경기 기록에 남깁니다. 사용 불가: 2일 연속 등판, 전날 30구 이상, 최근 3일 60구 이상, 50구 이상 선발 등판 후 4일 이내, 피로 70 이상. 직접 교체할 때도 다른 가용 투수가 있으면 같은 규칙이 적용됩니다. 상태는 다음 경기일 기준입니다.</p>
   </div></Panel>
   <SeasonReview g={g} team={team}/>
  </div>
 </div>;
}
function SeasonReview({g,team}:{g:Game;team:Team}){
 const [tab,setTab]=useState('notes'),r=seasonReview(g,team.id);
 const cell=(l:{pa:number;avg:number;obp:number;hr:number;so:number;small:boolean})=>l.pa?<>{rate(l.avg)} / {rate(l.obp)} · {l.hr}HR · {l.so}K <small className="muted">({l.pa}){l.small?' · 표본 적음':''}</small></>:<span className="muted">—</span>;
 return <Panel title="운용 복기 · 분할 기록" aside={<span className="muted">{g.year}</span>}><div className="p-5 space-y-3" data-review={r.batters.length+r.relievers.length}>
  <Tabs value={tab} onValueChange={setTab}><TabsList><TabsTrigger value="notes">복기</TabsTrigger><TabsTrigger value="split">좌우 기록</TabsTrigger><TabsTrigger value="pen">불펜 역할</TabsTrigger></TabsList></Tabs>
  {tab==='notes'&&(r.notes.length?<ul className="hint space-y-1">{r.notes.map((n,i)=><li key={i}>{n.text.replace(/\{(\d+)\}/g,(_,k)=>String(n.values[Number(k)]))}</li>)}</ul>:<p className="hint">아직 근거로 삼을 만한 기록이 없습니다. 좌우 기록은 양쪽 모두 {SMALL_PA}타석 이상일 때만 판단에 씁니다.</p>)}
  {tab==='split'&&<Table><TableHeader><TableRow>{['타자','좌투수 상대 (타율/출루율)','우투수 상대 (타율/출루율)','대타'].map(x=><TableHead key={x}>{x}</TableHead>)}</TableRow></TableHeader><TableBody>{r.batters.slice(0,26).map(b=><TableRow key={b.p.id}><TableCell>{b.p.name} <small className="muted">{b.p.bats==='L'?'좌타':b.p.bats==='S'?'양타':'우타'}</small></TableCell><TableCell>{cell(b.vsL)}</TableCell><TableCell>{cell(b.vsR)}</TableCell><TableCell>{b.ph.pa?`${b.ph.h}/${b.ph.ab} · ${b.ph.bb}BB`:'—'}</TableCell></TableRow>)}</TableBody></Table>}
  {tab==='pen'&&<Table><TableHeader><TableRow>{['투수','역할','경기','이닝','평균자책'].map(x=><TableHead key={x}>{x}</TableHead>)}</TableRow></TableHeader><TableBody>{r.relievers.map((x,i)=><TableRow key={i}><TableCell>{x.p.name}</TableCell><TableCell>{ROLE_LABEL[x.role]}</TableCell><TableCell>{x.games}</TableCell><TableCell>{ip(x.outs)}</TableCell><TableCell>{x.era.toFixed(2)}{x.small?<small className="muted"> · 표본 적음</small>:null}</TableCell></TableRow>)}</TableBody></Table>}
  <p className="hint">이번 시즌 1군 경기에서 실제로 기록된 타석과 박스스코어만 씁니다. 좌우 기록은 {SMALL_PA}타석, 불펜은 10이닝 미만이면 표본 적음으로 표시하고 복기 근거에서 뺍니다.</p>
 </div></Panel>;
}
