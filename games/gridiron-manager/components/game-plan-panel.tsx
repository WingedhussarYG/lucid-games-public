'use client';
// AF-01/02/04 and CM-06 screens: situational game plan, opponent tendency report and today's lineup exceptions.
import type {Game} from '@/lib/game';
import {nextFixture,teamOf} from '@/lib/game';
import {Button} from '@/components/ui/button';
import {Table,TableBody,TableCell,TableHead,TableHeader,TableRow} from '@/components/ui/table';
import {SITUATIONS,SITUATION_NAMES,OFFENSE_PACKAGES,DEFENSE_PACKAGES,PACKAGE_NAMES,planFor,scoutingReport,tendencyOf,applyCounterPlan,lineupExceptions,emptyPlan,type Situation,type SituationPlan} from '@/lib/football-plan';
import {POSITION_NAMES} from '@/lib/football-common';
import type {Act} from './roster-center';
import {Panel,Pick} from './game-ui';
const CALLS:[string,string][]=[['inside','인사이드 런'],['outside','아웃사이드 런'],['short','짧은 패스'],['deep','딥 패스'],['screen','스크린']];
const COVERS:[string,string][]=[['zone','존 커버리지'],['man','맨투맨'],['blitz','블리츠']];
const label=(list:[string,string][],v:string)=>list.find(x=>x[0]===v)?.[1]??'감독 판단';
/** The next opponent of the user's team (for reports and plan hints). */
export function nextOpponent(g:Game){const f=g.match?g.fixtures.find(f=>f.id===g.match!.fixture):nextFixture(g);if(!f)return null;return f.home===g.teamId?f.away:f.away===g.teamId?f.home:null;}
export function PlanEditor({g,act}:{g:Game;act:Act}){
 const t=teamOf(g),locked=!!g.match||g.career.mode==='owner',coach={...t,tactics:{...t.tactics,plan:undefined}};
 const set=(s:Situation,key:keyof SituationPlan,value:string)=>act(d=>{const tt=teamOf(d);const plan=tt.tactics.plan??={version:1,situations:{}};plan.situations[s]={...(plan.situations[s]??emptyPlan()),[key]:value} as SituationPlan;});
 const opp=nextOpponent(g),report=opp?scoutingReport(tendencyOf(g,opp)):null;
 return <Panel><div className="row justify-between mb-3 flex-wrap gap-3"><div><h2 className="section-title mb-1">상황별 플레이 계획</h2><p className="small muted">다운·거리·시간·점수로 상황을 나눠 우선 플레이와 인원 패키지를 정합니다. 계획한 플레이는 그 상황의 약 3분의 2에서 호출되고, 나머지는 감독이 섞어 상대가 읽기 어렵게 합니다. 한 가지만 반복하면 상대가 읽어 효과가 떨어집니다. 컴퓨터 팀도 같은 규칙으로 감독 성향의 기본 계획을 씁니다.</p></div>{!locked&&t.tactics.plan&&<Button variant="outline" onClick={()=>act(d=>{delete teamOf(d).tactics.plan;},'상황별 계획을 감독 기본값으로 되돌렸습니다.')}>감독 기본값으로</Button>}</div>
  {locked&&<p className="small text-primary mb-3" role="note">{g.match?'경기 중에는 계획을 바꿀 수 없습니다. 경기 화면의 플레이 지시를 사용하세요.':'구단 운영 모드에서는 감독이 계획을 세웁니다.'}</p>}
  <div className="overflow-x-auto"><Table className="compact-table plan-table"><TableHeader><TableRow>{['상황','우선 플레이','공격 인원','수비 방식','수비 인원',...(report?['상대 성향']:[])].map(x=><TableHead key={x}>{x}</TableHead>)}</TableRow></TableHeader><TableBody>{SITUATIONS.map(s=>{const own=t.tactics.plan?.situations[s]??emptyPlan(),def=planFor(coach,s),line=report?.lines.find(l=>l.situation===s);
   return <TableRow key={s} data-situation={s}><TableCell className="min-w-[150px]">{SITUATION_NAMES[s]}</TableCell>
    <TableCell><Pick label="우선 플레이" value={own.call} disabled={locked} options={[{value:'auto',label:`자동 (감독: ${label(CALLS,def.call)})`},...CALLS.map(([value,label])=>({value,label}))]} onChange={v=>set(s,'call',v)}/></TableCell>
    <TableCell><Pick label="공격 인원" value={own.offense} disabled={locked} options={[{value:'auto',label:'자동 (포메이션·플레이에 맞춤)'},...OFFENSE_PACKAGES.map(p=>({value:p,label:PACKAGE_NAMES[p]}))]} onChange={v=>set(s,'offense',v)}/></TableCell>
    <TableCell><Pick label="수비 방식" value={own.coverage} disabled={locked} options={[{value:'auto',label:`자동 (감독: ${label(COVERS,def.coverage==='auto'?t.tactics.coverage:def.coverage)})`},...COVERS.map(([value,label])=>({value,label}))]} onChange={v=>set(s,'coverage',v)}/></TableCell>
    <TableCell><Pick label="수비 인원" value={own.defense} disabled={locked} options={[{value:'auto',label:'자동 (상대 인원에 맞춤)'},...DEFENSE_PACKAGES.map(p=>({value:p,label:PACKAGE_NAMES[p]}))]} onChange={v=>set(s,'defense',v)}/></TableCell>
    {report&&<TableCell className="small">{line&&line.plays>=6?<span>러시 {line.run}% · 패스 {line.short+line.deep+line.screen}% · 블리츠 {line.blitz}%</span>:<span className="muted">표본 부족</span>}</TableCell>}
   </TableRow>;})}</TableBody></Table></div>
 </Panel>;
}
export function ScoutingReport({g,act,onPlan}:{g:Game;act?:Act;onPlan?:()=>void}){
 const opp=nextOpponent(g);if(!opp)return null;const o=teamOf(g,opp),report=scoutingReport(tendencyOf(g,opp)),locked=!!g.match||g.career.mode==='owner';
 return <Panel><span className="eyebrow">SCOUTING</span><h3 className="section-title mt-2">상대 성향 보고서 · {o.name}</h3>
  {!report?<p className="small muted">아직 이 상대의 경기 기록이 없습니다. 같은 리그 경기가 진행되면 플레이 기록으로 보고서를 만듭니다.</p>:<>
  <p className="small muted mb-3">최근 {report.games}경기의 실제 플레이 기록을 상황별로 집계했습니다(지난 시즌 기록은 3분의 1 비중). 표본이 적은 상황은 판단을 보류합니다.</p>
  <div className="overflow-x-auto"><Table className="compact-table"><TableHeader><TableRow>{['상황','표본','러시','짧은 패스','딥','스크린','존','맨','블리츠','대응'].map(x=><TableHead key={x}>{x}</TableHead>)}</TableRow></TableHeader><TableBody>{report.lines.map(l=><TableRow key={l.situation} data-report={l.situation}><TableCell>{SITUATION_NAMES[l.situation]}</TableCell><TableCell>{l.plays}</TableCell><TableCell>{l.run}%</TableCell><TableCell>{l.short}%</TableCell><TableCell>{l.deep}%</TableCell><TableCell>{l.screen}%</TableCell><TableCell>{l.zone}%</TableCell><TableCell>{l.man}%</TableCell><TableCell>{l.blitz}%</TableCell><TableCell className="small">{l.advice}</TableCell></TableRow>)}</TableBody></Table></div>
  <p className="small mt-3">공격 인원 패키지 사용: {report.packages.map(p=>`${p.pkg} ${p.share}%`).join(' · ')}</p>
  <div className="row mt-3">{act&&<Button disabled={locked||!report.lines.some(l=>l.counter!=='auto')} onClick={()=>act(d=>{const n=applyCounterPlan(teamOf(d),report);if(!n)throw Error('뚜렷한 대응이 있는 상황이 없습니다.');},'추천 수비 대응을 상황별 계획에 반영했습니다.')}>추천 수비 대응을 계획에 반영</Button>}{onPlan&&<Button variant="outline" onClick={onPlan}>상황별 계획 열기</Button>}</div></>}
 </Panel>;
}
export function LineupExceptions({g}:{g:Game}){
 const list=lineupExceptions(g);if(!list.length)return null;const name=(id:string)=>g.players.find(p=>p.id===id)?.name??'—';
 return <Panel><h3 className="section-title">오늘 출전 예외</h3><p className="small muted mb-3">뎁스 차트(장기 계획)는 그대로 두고 오늘 경기만 대체합니다. 선수가 회복하면 원래 자리로 돌아갑니다.</p>
  {list.map(x=><p key={x.pos+x.planned} className="small news-item"><strong>{POSITION_NAMES[x.pos]}</strong> · 계획: {name(x.planned)} → 오늘: {x.today?name(x.today):'대체 선수 없음'} · <span>{x.reason==='injury'?'사유: 부상':x.reason==='unavailable'?'사유: 출전 불가 명단':'사유: 체력 저하(출전 시간 조절)'}</span></p>)}
 </Panel>;
}
