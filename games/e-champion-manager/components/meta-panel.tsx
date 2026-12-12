'use client';
// Backlog AI-02: the fictional balance patch (fixed per series), the meta report of recorded sets with its sample size,
// and scrim reports on the current patch (practice series that are never recorded as results).
import {useState} from 'react';
import {Swords} from 'lucide-react';
import type {GameState} from '@/lib/types';
import {metaReport,seasonPatches,patchNumber,patchId,patchById,canScrim,runScrim,scrimTotals,BASE_PATCH,SMALL_SAMPLE,SCRIM_GAP} from '@/lib/meta-patch';
import {hero} from '@/lib/heroes';
import {CLUBS,nameOf} from '@/lib/catalog';
import {decisionStyle} from '@/lib/draft-plan';
import {dateLabel,lineupFor} from '@/lib/engine';
import {Choice} from './game-ui';
import './work-home.css';
import './season-panels.css';

type Props={game:GameState;change:(fn:(s:GameState)=>void,notice?:string)=>void;disabled?:boolean;pool:string[]};
const heroName=(id:string)=>hero(id)?.name||id;
const pct=(w:number,n:number)=>n?Math.round(w/n*100)+'%':'—';
export function MetaPanel({game:s,change,disabled,pool}:Props){
 const current=patchId(s.year,patchNumber(s.day)),patches=seasonPatches(s),[chosen,setChosen]=useState('');
 const shown=patches.includes(chosen)?chosen:patches[0]||current,report=metaReport(s,shown),notes=patchById(s,current);
 const [test,setTest]=useState<'tempo'|'vision'>('tempo');
 const rivals=CLUBS.filter(c=>c.id!==s.club),[opp,setOpp]=useState(''),target=rivals.find(c=>c.id===opp)||rivals[0];
 const scrims=(s.meta?.scrims||[]).slice(0,6),totals=scrimTotals(s,current);
 const label=(id:string)=>id===BASE_PATCH?'기본 규칙':`패치 ${id}`;
 return <section className="panel season-panel" aria-label="패치·메타·스크림" data-meta-patch={current}>
  <div className="panel-title"><h3><Swords size={17}/> 패치·메타·스크림</h3><span className="tag">{`현재 패치 ${current}`}</span></div>
  <p className="work-note">가상 밸런스 패치는 시즌에 다섯 번 나옵니다. 시리즈는 시작한 날의 패치로 끝까지 치르며, 이미 끝난 경기와 진행 중인 시리즈는 새 패치의 영향을 받지 않습니다.</p>
  {notes?<div className="season-tags">{Object.entries(notes.shifts).sort((a,b)=>b[1]-a[1]).map(([h,v])=><span key={h} className={'tag '+(v>0?'green':'red')}><span>{heroName(h)}</span> {v>0?'상향':'하향'} {(v>0?'+':'')+v}</span>)}</div>:<p className="work-note">현재 패치 노트는 첫 경기 때 확정됩니다.</p>}
  <div className="season-form"><Choice label="패치" value={shown} onChange={setChosen} options={(patches.length?patches:[current]).map(id=>({value:id,label:label(id)}))}/><span>{`표본 ${report.sets}세트`}</span>{report.sets<SMALL_SAMPLE*4&&<span className="tag">표본 부족</span>}</div>
  <table className="season-table"><thead><tr><th>챔피언</th><th>선택</th><th>승률</th><th>금지</th><th>패치 변화</th></tr></thead><tbody>
   {report.rows.slice(0,12).map(r=><tr key={r.hero} data-meta-hero={r.hero}><td>{heroName(r.hero)}</td><td>{r.picks}</td><td>{pct(r.wins,r.picks)}{r.picks<SMALL_SAMPLE&&r.picks>0?' *':''}</td><td>{r.bans}</td><td>{r.shift?(r.shift>0?'+':'')+r.shift:'—'}</td></tr>)}
   {!report.rows.length&&<tr><td colSpan={5}>기록된 세트가 없습니다.</td></tr>}</tbody></table>
  <p className="work-note">{`* 선택 ${SMALL_SAMPLE}회 미만은 표본이 작아 승률을 참고만 하세요. 금지 기록은 우리 경기만 남습니다.`}</p>
  <h4>스크림 보고</h4>
  {s.mode==='manager'&&<div className="season-form"><Choice label="상대 구단" value={target?.id||'none'} onChange={setOpp} options={rivals.map(c=>({value:c.id,label:c.name}))}/>
   <div style={{display:'grid',gap:6}}>
    <p>{lineupFor(s,s.club).map(p=>p.handle+' · '+({lane:'라인 유지',rotate:'선합류',ward:'시야 확보',safe:'위험 회피'})[decisionStyle(p.id)]).join(' / ')}</p>
    <label>같은 밴픽과 진영으로 첫 세트 재시험 · 훈련 2시간
    <select value={test} onChange={e=>setTest(e.target.value==='vision'?'vision':'tempo')}><option value="tempo">템포</option><option value="vision">시야</option></select></label>
   </div>
   <button type="button" disabled={disabled||!canScrim(s)||!target} data-scrim onClick={()=>target&&change(t=>{runScrim(t,target.id,pool,test);},'스크림을 마쳤습니다. 결과는 공식 기록에 남지 않습니다.')}>스크림 3전 2선승</button>
   <span>{`${SCRIM_GAP}일에 한 번 · 선발 컨디션 -2`}</span></div>}
  <p className="work-note">{`현재 패치 스크림 ${totals.count}회 · ${totals.wins}승 ${totals.sets-totals.wins}패 · 표본 ${totals.sets}세트`}</p>
  {scrims.map(x=><div key={x.id} className="offer-row" data-scrim-report={x.patch}><div className="offer-main">
   {x.pair&&<div><b>{x.pair.key==='tempo'?'템포':'시야'} · A/B 각 1세트</b>{x.pair.trials.map((r,i)=><p key={i}>{i?'B':'A'} {r.value} · {r.win?'승':'패'} · 선합류 {r.joins} · 시야 {r.vision} · ΔG {r.gold}</p>)}</div>}
   <strong><span>{nameOf(x.opp)}</span> · <span>{`${x.wins}승 ${x.sets-x.wins}패`}</span> · <span>{label(x.patch)}</span></strong>
   <span>{dateLabel({year:x.y,day:x.d})}</span>
   <span><span>우리 챔피언</span>{[...new Set(x.ours)].slice(0,6).map((h,i)=><span key={h}>{i?', ':' · '}<span>{heroName(h)}</span></span>)}</span>
   <span><span>상대 챔피언</span>{[...new Set(x.theirs)].slice(0,6).map((h,i)=><span key={h}>{i?', ':' · '}<span>{heroName(h)}</span></span>)}</span></div></div>)}
 </section>;
}
