'use client';
// Backlog SC-01 / SC-02 / CM-08 (baseball): the scouting desk. Choose complete information or report-based play;
// observe players of other clubs and free agents within the week's capacity; search and sort only on what the reports
// say; read each report with its day, scope, observer, confidence and age; compare up to three players side by side.
import {useState} from 'react';
import {Binoculars,Scale} from 'lucide-react';
import type {Game,Player} from '@/lib/game';
import {allocation,interval,fund,SECTORS} from '@/lib/scouting';
import {money,isPitcher,overall} from '@/lib/rules';
import {infoMode,setInfoMode,scoutPlayer,knowledge,ratingText,potentialText,priceText,sortKey,advice,reportFor,reportAge,weeklyAllowance,usedThisWeek,SCOPE_LABEL,SCOPE_COST,MODE_LABEL,ATTR_LABEL,type Scope} from '@/lib/scouting';
import {GROUP_LABEL,groupOf,ROLE_GROUPS,type RoleGroup} from '@/lib/player-market-value';
import {Panel,EmptyState} from './game-ui';
import type {Mutate} from './roster-center';
import './club-desk.css';

const SCOPES:Scope[]=['video','live','full'];
export function ScoutDesk({g,mutate}:{g:Game;mutate:Mutate}){
 const [split,setSplit]=useState(()=>allocation(g));
 const club=g.career.clubJob,[search,setSearch]=useState(''),[group,setGroup]=useState<RoleGroup|''>(''),[scope,setScope]=useState<Scope>('video'),[pick,setPick]=useState<string[]>([]),[known,setKnown]=useState(false),owner=g.career.mode==='owner';
 if(!club)return <EmptyState>클럽에 부임하면 스카우트 보고서를 쓸 수 있습니다.</EmptyState>;
 const mode=infoMode(g),used=usedThisWeek(g),allow=weeklyAllowance(g);
 const pool=g.players.filter(p=>p.team!==club&&!p.team.startsWith('NT')&&(!search||p.name.toLowerCase().includes(search.toLowerCase()))&&(!group||groupOf(p.pos)===group)&&(!known||!!reportFor(g,p.id)));
 const list=pool.sort((a,b)=>sortKey(g,b)-sortKey(g,a)||a.name.localeCompare(b.name)).slice(0,60);
 const toggle=(id:string)=>setPick(pick.includes(id)?pick.filter(x=>x!==id):pick.length<3?[...pick,id]:pick);
 const team=(p:Player)=>p.team==='FA'?'자유계약':g.teams.find(t=>t.id===p.team)?.short||p.team;
 const compared=pick.map(id=>g.players.find(p=>p.id===id)).filter((p):p is Player=>!!p);
 return <>
  <Panel title="스카우트 예산 배분" className="club-desk"><div className="p-5">
    <p>주간 총액 100% · 기존 보고서 자동 갱신은 하루 1건까지 관찰 여력을 사용합니다.</p>
    <div style={{display:'flex',flexWrap:'wrap',gap:16}}>{SECTORS.map((x,i)=><label key={x}>{x} {split[i]}% · {interval(split[i])||'—'}일<br/>
    <input type="range" min={0} max={100} step={5} value={split[i]} onChange={e=>setSplit(split.map((n,j)=>j===i?Number(e.target.value):n))}/></label>)}</div>
    <button type="button" disabled={owner||split.reduce((a,b)=>a+b,0)!==100} onClick={()=>mutate(s=>fund(s,split),'배분 완료')}>적용 · {split.reduce((a,b)=>a+b,0)}%</button>
    <details><summary>지명 당시 즉시 전력과 성장 평가 · 2년 후 비교</summary>
    {g.desk?.coverage?.picks.map(x=>{const p=g.players.find(q=>q.id===x.id);return <p key={x.id}>{x.year} · {x.name} · {x.now} / {x.ceiling} → {p&&p.team===club?overall(p):'—'}</p>;})}</details>
  </div></Panel>
  <Panel title="정보 방식"  className="club-desk" aside={<Binoculars size={18}/>}><div className="p-5 desk-mode">
   <div role="group" aria-label="정보 방식" className="desk-seg">{(['full','reports'] as const).map(m=><button key={m} type="button" aria-pressed={mode===m} className={mode===m?'active':''} disabled={owner} onClick={()=>mutate(s=>setInfoMode(s,m),'정보 방식을 바꿨습니다.')}>{MODE_LABEL[m]}</button>)}</div>
   <p className="hint">{mode==='full'?'모든 선수의 실제 능력과 가격이 보입니다(기존 방식).':'다른 구단 선수와 자유계약 선수는 관찰 보고서의 추정 범위로만 보이고, 정렬·가격·추천도 보고서를 따릅니다. 내 구단과 제휴 구단 선수는 그대로 보입니다.'}</p>
   <p className="hint">이번 주 관찰 여력 {used}/{allow} · 영상 분석 1 · 경기 관찰 2 · 집중 관찰 3. 관찰은 능력을 바꾸지 않고, 같은 보고서는 다시 열어도 같은 값입니다. 관찰을 거듭하면 범위가 좁아집니다.</p>
  </div></Panel>
  <Panel title="선수 찾기 · 관찰" className="mt-5 club-desk"><div className="p-5 desk-filters">
   <label>선수 검색<input value={search} onChange={e=>setSearch(e.target.value)} placeholder="선수 이름"/></label>
   <label>포지션<select value={group} onChange={e=>setGroup(e.target.value as RoleGroup|'')}><option value="">전체</option>{ROLE_GROUPS.map(r=><option key={r} value={r}>{GROUP_LABEL[r]}</option>)}</select></label>
   <label>관찰 방식<select value={scope} onChange={e=>setScope(e.target.value as Scope)}>{SCOPES.map(s=><option key={s} value={s}>{SCOPE_LABEL[s]} · {SCOPE_COST[s]}</option>)}</select></label>
   <label className="desk-check"><input type="checkbox" checked={known} onChange={e=>setKnown(e.target.checked)}/><span>보고서 있는 선수만</span></label>
  </div>
   <div className="desk-scroll"><table className="desk-table"><thead><tr><th>비교</th><th>선수</th><th>소속</th><th>현재</th><th>잠재</th><th>추정 가치</th><th>판단</th><th></th></tr></thead><tbody>
    {list.map(p=>{const r=reportFor(g,p.id),a=advice(g,p),age=r?reportAge(r,g.day):null;return <tr key={p.id}>
     <td><input type="checkbox" aria-label={p.name+' 비교'} checked={pick.includes(p.id)} onChange={()=>toggle(p.id)}/></td>
     <td><b>{p.name}</b><small className="block muted">{p.pos} · {p.age}세</small></td><td>{team(p)}</td>
     <td>{ratingText(g,p)}</td><td>{potentialText(g,p)}</td><td>{priceText(g,p)}</td>
     <td>{a.label}{r&&age&&<small className="block muted">{r.day} · {SCOPE_LABEL[r.scope]} · 확신 {age.confidence}%{age.stale?' · 오래된 보고서':''}</small>}</td>
     <td><button type="button" className="desk-btn" disabled={owner||used+SCOPE_COST[scope]>allow} onClick={()=>mutate(s=>scoutPlayer(s,p.id,scope),'관찰 보고서를 받았습니다.')}>관찰</button></td></tr>;})}
   </tbody></table></div>
   {!list.length&&<EmptyState>조건에 맞는 선수가 없습니다.</EmptyState>}
   <p className="hint p-5">정렬은 보고서의 추정치 순이며, 보고서가 없는 선수는 뒤로 갑니다. 판단은 내 구단 해당 포지션 주전 가운데 가장 낮은 선수와 비교합니다.</p>
  </Panel>
  <Panel title="선수 비교" className="mt-5 club-desk" aside={<Scale size={18}/>}>{compared.length?<div className="desk-scroll"><table className="desk-table desk-compare"><thead><tr><th>항목</th>{compared.map(p=><th key={p.id}>{p.name}</th>)}</tr></thead><tbody>
   <tr><th scope="row">소속 · 포지션</th>{compared.map(p=><td key={p.id}>{team(p)} · {p.pos}</td>)}</tr>
   <tr><th scope="row">나이</th>{compared.map(p=><td key={p.id}>{p.age}</td>)}</tr>
   <tr><th scope="row">현재 · 잠재</th>{compared.map(p=><td key={p.id}>{ratingText(g,p)} · {potentialText(g,p)}</td>)}</tr>
   {(['contact','power','eye','speed','fielding','stuff','control','stamina'] as const).map(k=><tr key={k}><th scope="row">{ATTR_LABEL[k]}</th>{compared.map(p=>{const kn=knowledge(g,p),r=reportFor(g,p.id),rel=isPitcher(p)===['stuff','control','stamina'].includes(k);return <td key={p.id}>{!rel?'—':kn.source==='true'?Math.round(p[k]):r?.attrs?.[k]?`${Math.round(r.attrs[k][0])}–${Math.round(r.attrs[k][1])}`:'?'}</td>;})}</tr>)}
   <tr><th scope="row">연봉 · 계약</th>{compared.map(p=><td key={p.id}>{money(p.salary)} · {p.team==='FA'?'자유계약':p.contractEnd}</td>)}</tr>
   <tr><th scope="row">추정 가치</th>{compared.map(p=><td key={p.id}>{priceText(g,p)}</td>)}</tr>
   <tr><th scope="row">판단</th>{compared.map(p=><td key={p.id}>{advice(g,p).label}</td>)}</tr>
  </tbody></table></div>:<EmptyState>목록에서 최대 3명을 골라 비교하세요.</EmptyState>}</Panel>
 </>;
}
