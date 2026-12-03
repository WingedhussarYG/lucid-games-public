'use client';
import { useState } from 'react';
import { Trophy } from 'lucide-react';
import { type Game, type Fixture, standings, teamName } from '@/lib/game';
import { afdConference, sortAfdRows, AFD_STAGE, fixtureWinner, type AfdStage } from '@/lib/afd';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

export const fixtureLabel = (f?: Fixture) => f?.stage ? AFD_STAGE[f.stage] + (f.stage === 'round1' ? ` · ${f.leg}차전` : '') : '정규 리그';
export const fixtureScore = (f: Fixture) => f.hg === null ? 'VS' : `${f.hg} : ${f.ag}${f.pens ? ` (PK ${f.pens[0]}–${f.pens[1]})` : ''}`;
export function AfdCenter({g}: {g: Game}) {
  const [conference, setConference] = useState<'east'|'west'|'all'>('east');
  const m = g.afd!;
  const rows = sortAfdRows(g, standings(g, 'usa.1').filter(r => conference === 'all' || afdConference(r.team) === conference));
  const name = (id: string | null) => id ? teamName(g.teams.find(t => t.id === id)) : '미정';
  const phases: AfdStage[] = ['wildcard','round1','semifinal','conference-final','cup'];
  const fixtures = g.schedules['usa.1'].flat().filter(f => f.stage);
  return <>
    <section className="afd-summary">
      <div className="panel"><span className="eyebrow">REGULAR SEASON</span><strong>34경기</strong><p>동·서부 각 15개 구단 · 홈 17 / 원정 17</p><small>같은 컨퍼런스 28경기 + 반대 컨퍼런스 6경기</small></div>
      <div className="panel"><span className="eyebrow">SUPPORTERS’ SHIELD</span><strong>{m.shield ? name(m.shield) : '정규시즌 진행 중'}</strong><p>동·서부 통합 정규시즌 1위</p><small>플레이오프 경기는 순위표에 합산하지 않습니다.</small></div>
      <div className="panel"><span className="eyebrow">AFD CUP</span><strong>{m.champion ? name(m.champion) : m.phase === 'regular' ? '플레이오프 대기' : AFD_STAGE[m.phase as AfdStage]}</strong><p>{m.champion ? 'AFD 컵 우승' : '각 컨퍼런스 상위 9개 구단 진출'}</p><small>승격·강등 없음</small></div>
    </section>
    <section className="panel">
      <div className="panel-head"><h2>AFD 정규시즌 순위</h2><span className="muted">승점 → 승수 → 득실차 → 득점</span></div>
      <div className="afd-tabs" role="group" aria-label="AFD 순위 구분">{([{id:'east',label:'동부 컨퍼런스'},{id:'west',label:'서부 컨퍼런스'},{id:'all',label:'통합 순위'}] as const).map(t=><button key={t.id} className={conference===t.id?'selected':''} aria-pressed={conference===t.id} onClick={()=>setConference(t.id)}>{t.label}</button>)}</div>
      <Table><TableHeader><TableRow><TableHead>순위</TableHead><TableHead>구단</TableHead><TableHead>경기</TableHead><TableHead>승</TableHead><TableHead>무</TableHead><TableHead>패</TableHead><TableHead>득실</TableHead><TableHead>승점</TableHead><TableHead>진출 구간</TableHead></TableRow></TableHeader><TableBody>{rows.map((r,i)=><TableRow key={r.team.id} className={g.career?.clubJob!==null&&r.team.id===g.teamId?'own-team':''}><TableCell><span className={'rank-marker '+(conference!=='all'&&i<7?'top':'')}>{i+1}</span></TableCell><TableCell><b>{teamName(r.team)}</b></TableCell><TableCell>{r.played}</TableCell><TableCell>{r.w}</TableCell><TableCell>{r.d}</TableCell><TableCell>{r.l}</TableCell><TableCell>{r.gf-r.ga}</TableCell><TableCell><b>{r.points}</b></TableCell><TableCell><span className={conference!=='all'&&i<9?'lime-text':'muted'}>{conference==='all'?(afdConference(r.team)==='east'?'동부':'서부'):i<7?'라운드 1':i<9?'와일드카드':'—'}</span></TableCell></TableRow>)}</TableBody></Table>
      <p className="afd-footnote">컨퍼런스 1–7위는 라운드 1에 직행하며, 8위와 9위는 와일드카드를 치릅니다. 시즌 중 진출 구간은 현재 순위 기준입니다.</p>
    </section>
    <section className="panel afd-playoffs"><div className="panel-head"><h2><Trophy size={19}/> AFD 컵 플레이오프</h2><span className="muted">정규시즌 종료 후 대진 확정</span></div>
      <div className="afd-bracket">{phases.map(phase=><section key={phase} className="afd-stage"><h3>{AFD_STAGE[phase]}</h3><p>{phase==='wildcard'?'8위 홈 · 9위 원정':phase==='round1'?'3전 2선승 · 상위 시드 홈/원정/홈':phase==='cup'?'정규시즌 통합 순위가 높은 구단 홈':'정규시즌 상위 시드 홈 · 단판'}</p>{fixtures.filter(f=>f.stage===phase).length?fixtures.filter(f=>f.stage===phase).map((f,i)=><div className="afd-fixture" key={f.tie+'-'+f.leg+'-'+i}><small>{f.tie?.startsWith('E')?'동부':f.tie?.startsWith('W')?'서부':'AFD 컵'}{phase==='round1'?` · ${f.leg}차전`:''} · {f.hg===null?'예정':'종료'}</small><div className={fixtureWinner(f)===f.h?'winner':''}><span>{name(f.h)}</span><b>{f.hg??'–'}</b></div><div className={fixtureWinner(f)===f.a?'winner':''}><span>{name(f.a)}</span><b>{f.ag??'–'}</b></div>{f.pens&&<small>승부차기 {f.pens[0]}–{f.pens[1]}</small>}</div>):<div className="afd-pending">{phase==='wildcard'?'동·서부 8위 vs 9위':phase==='round1'?'1위 vs WC 승자 · 4위 vs 5위\n3위 vs 6위 · 2위 vs 7위':'이전 단계 승자 대기'}</div>}</section>)}</div>
      <p className="afd-footnote">와일드카드와 라운드 1은 90분 무승부 시 바로 승부차기. 컨퍼런스 준결승부터는 연장 30분 후 승부차기를 진행합니다. 라운드 1은 합산 득점 대신 경기별 승수로 결정합니다.</p>
    </section>
    <p className="data-note">2026 AFD 대회 규정을 적용합니다. 이후 시즌도 같은 방식으로 생성합니다. 경기 날짜는 게임 공통 달력이며, 2027 전환 시즌·DP/GAM/TAM 선수 등록 제도는 단순화했습니다. 연봉과 이적료는 게임 추정치입니다.</p>
  </>;
}
