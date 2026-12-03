'use client';

import {useMemo,useState} from 'react';
import {careerOf,prepareOwnerMatch} from '@/lib/career';
import type {Game} from '@/lib/game';
import {tacticRoles} from '@/lib/formations';
import {positionLabel} from '@/lib/player-development';
import {DEFAULT_TEAM,tacticalRole} from '@/lib/tactical-roles';
import {defaultInstruction} from '@/lib/tactic-presets';
import {Pitch} from './pitch';
import {PlayerCondition} from './player-condition';

/** Reuse the manager's kickoff plan without committing registrations or tactics. */
export function ownerTacticsProjection(g:Game):Game|null {
 if(g.match)return g;
 return careerOf(g).owner?.staff.some(s=>s.role==='manager')?prepareOwnerMatch(g):null;
}

export function OwnerTactics({g}:{g:Game}){
 const [slot,setSlot]=useState(1);
 const projection=useMemo(()=>ownerTacticsProjection(g),[g]);
 const manager=careerOf(g).owner?.staff.find(s=>s.role==='manager');
 if(!projection)return <section className="panel empty-state"><h2>감독 선임을 기다리고 있습니다.</h2><p>구단주실에서 감독을 채용하면 선발 명단과 전술을 확인할 수 있습니다.</p></section>;

 const t=projection.tactics,m=projection.match,roles=tacticRoles(t);
 const xi=m?(m.home===g.teamId?m.homeXI:m.awayXI):t.lineup;
 const selected=projection.players.find(p=>p.id===xi[slot]);
 const role=selected?tacticalRole(t,selected.id,slot):null;
 const orders={...DEFAULT_TEAM,...t.team};
 const instruction={...defaultInstruction,...(selected?t.instructions?.[selected.id]:undefined)};
 const teamFacts=[
  ['경기 성향',t.mentality],['압박 강도',t.press],['패스 방식',t.passing],
  ['공격 폭',{narrow:'좁게',standard:'보통',wide:'넓게'}[orders.width]],
  ['전개 속도',{slow:'천천히',normal:'보통',fast:'빠르게'}[orders.tempo]],
  ['수비 라인',{deep:'낮게',standard:'보통',high:'높게'}[orders.line]],
  ['공수 전환',{hold:'대형 유지',counter:'빠른 역습',counterpress:'즉시 재압박'}[orders.transition]],
  ['공격 방향',{mixed:'혼합',central:'중앙',wings:'측면'}[orders.focus]],
 ];
 return <>
  <section className="panel career-section owner-tactics-intro">
   <div className="career-section-head"><h2>{manager?.name||'담당 감독'}의 전술</h2><span className="career-tag">읽기 전용</span></div>
   <p className="career-hint">{m?`${m.minute}분 기준 ${m.finished?'경기 종료 시':'현재'} 배치입니다. 감독의 선수 교체와 전술 결정이 반영됩니다.`:'다음 경기에 사용할 감독의 선발 계획입니다. 선수의 체력·부상·출전 자격이 바뀌면 경기 전 명단도 갱신됩니다.'}</p>
  </section>
  <div className="tactics-layout owner-tactics">
   <section className="panel tactics-main">
    <div className="panel-head"><h2>포메이션 · {t.formation}</h2><span className="muted">감독 결정</span></div>
    <Pitch g={{...projection,tactics:{...t,lineup:xi}}} selectedSlot={slot}/>
    <div className="owner-tactics-orders"><h3>선발진 전체 지시</h3><dl className="owner-tactics-facts">{teamFacts.map(([label,value])=><div key={label}><dt>{label}</dt><dd>{value}</dd></div>)}</dl></div>
    <section className="individual-orders" aria-label="선수 세부 전술">
     {selected&&role?<><h3>{selected.name} · {roles[slot]} / {role.name}</h3><p className="data-note">{role.description}</p><dl className="owner-tactics-facts">
      <div><dt>가능 포지션</dt><dd>{positionLabel(selected)}</dd></div>
      <div><dt>움직임</dt><dd>{{hold:'위치 유지',balanced:'균형',attack:'공격 가담'}[instruction.duty]}</dd></div>
      <div><dt>패스 위험도</dt><dd>{{safe:'안전하게',balanced:'균형',risk:'위험 감수'}[instruction.passing]}</dd></div>
      <div><dt>개별 압박</dt><dd>{{low:'약하게',normal:'보통',high:'강하게'}[instruction.press]}</dd></div>
     </dl></>:<p className="career-hint">선택한 위치에 배치된 선수가 없습니다.</p>}
    </section>
   </section>
   <section className="panel selection-panel">
    <div className="panel-head"><h2>{m?(m.finished?'종료 시 명단':'현재 출전 명단'):'예상 선발 11명'}</h2><span className="muted">{xi.filter(id=>projection.players.some(p=>p.id===id)).length}/11</span></div>
    <p className="selection-note">선수를 선택하면 세부 역할과 개별 지시를 확인할 수 있습니다.</p>
    {roles.map((pos,i)=>{
     const p=projection.players.find(p=>p.id===xi[i]);
     return <div className={'selection-row '+(slot===i?'selected':'')} key={i}>
      <span className="position-badge">{pos}</span>
      <div><button type="button" className="owner-tactics-player" onClick={()=>setSlot(i)} aria-pressed={slot===i} aria-label={`${i+1}번 ${pos} ${p?.name||'빈 자리'} 세부 전술 보기`}>
       <b>{p?.short||'미배정'}</b><small>{p?`${pos} / ${tacticalRole(t,p.id,i).name}`:'출전 가능한 선수 확인 필요'}</small>
      </button>{p&&<PlayerCondition p={m?{...p,fitness:Math.max(0,p.fitness-(m.minutes?.[p.id]||0)*(t.press==='강하게'?.28:t.press==='약하게'?.16:.2))}:p}/>}</div>
     </div>;
    })}
   </section>
  </div>
 </>;
}
