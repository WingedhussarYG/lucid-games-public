'use client';
import {CompetitionBrowser} from './competition-browser';
import {NationalSelectionPanel} from './national-selection-panel';
import {nationalSelection,nationalSelectionAction} from '@/lib/national-selection';
import {MatchScene} from './match-scene';
import {BroadcastStrip} from '@/components/broadcast-strip';
import {TacticsEditor} from './tactics-editor';
import {PlayerCondition} from './player-condition';
import {MatchControls} from './match-controls';
import type {MatchCommand} from '@/lib/match-clock';
import { useEffect, useState, type ReactNode } from 'react';
import { Flag, Play, Pause, RefreshCw } from 'lucide-react';
import { CareerPick } from './career-setup';
import { autoNational, beginNational, callupPlayer, careerOf, changeNational, finishNational, nationFlag, nationName, nationalProjection, subNational, tickNational } from '@/lib/career';
import { autoXI, FORMATIONS, role, type Game, type Player } from '@/lib/game';
export function NationalTeamPanel({g,act,locked,run,renderPitch,renderFace,onJobs}:{g:Game;act:(fn:(g:Game)=>Game,success?:string)=>void;locked:boolean;run:(cmd:MatchCommand)=>void;renderPitch:(g:Game,live:boolean)=>ReactNode;renderFace:(p:Player)=>ReactNode;onJobs:()=>void}){
 const n=careerOf(g).national;const running=!!n?.match?.clock?.running;const [query,setQuery]=useState(''),[onlySquad,setOnlySquad]=useState(true),[out,setOut]=useState(''),[into,setInto]=useState(''),[page,setPage]=useState(0);
 const m=n?.match;
 useEffect(()=>setPage(0),[query,onlySquad,n?.country]);
 if(!n)return <section className="panel empty-state"><Flag size={34}/><h2>국가대표 감독직에 지원하세요.</h2><p>프로팀 감독을 맡고 있어도 겸임할 수 있습니다.</p><button className="primary" onClick={onJobs}>직책·오퍼 열기</button></section>;
 const projection=nationalProjection(g),next=n.fixtures[n.index],xi=m?(m.home===projection.teamId?m.homeXI:m.awayXI):n.tactics.lineup;
 const pool=g.players.filter(p=>p.nation===n.country&&(!onlySquad||n.squad.includes(p.id))&&p.name.toLowerCase().includes(query.toLowerCase())).sort((a,b)=>b.rating-a.rating);
 function tactic(key:string,value:string){act(x=>changeNational(x,n=>({...n,tactics:{...n.tactics,[key]:value,...(key==='formation'&&!m?{lineup:autoXI(x.players.filter(p=>n.squad.includes(p.id)),value)}:{})}})));}
 return <><section className="panel national-header"><div><span className="eyebrow">NATIONAL TEAM</span><h2>{nationFlag(n.country)} {nationName(n.country)} 국가대표</h2><p>감독 {g.manager} · 협회 신뢰도 {n.confidence}% · 소집 {n.squad.length}명</p></div><button className="secondary" onClick={onJobs}>직책·오퍼</button></section>
 {m?<><section className="panel national-score"><strong>{nationName(m.home.slice(3))}</strong><div><b>{m.hg} : {m.ag}</b><span>{m.minute}′ · {m.finished?'경기 종료':m.half?'전반 종료':running?'LIVE':'일시정지'}</span></div><strong>{nationName(m.away.slice(3))}</strong></section><section className="panel national-match"><MatchScene g={projection}/><MatchControls g={g} scope="national" run={run} disabled={locked} onFinish={()=>act(finishNational,'국가대표 경기 결과를 기록했습니다.')}/><div className="national-commentary">{m.events.slice(0,8).map((e,i)=><p key={i}><b>{e.minute}′</b>{e.text}</p>)}</div></section><section className="panel career-section"><h2>국가대표 선수 교체</h2><div className="career-actions"><CareerPick label="국가대표 나가는 선수" value={out} onChange={setOut} options={xi.map(id=>({value:id,label:g.players.find(p=>p.id===id)!.short}))}/><CareerPick label="국가대표 들어오는 선수" value={into} onChange={setInto} options={g.players.filter(p=>n.squad.includes(p.id)&&!xi.includes(p.id)&&!m.off.includes(p.id)&&!p.injury).map(p=>({value:p.id,label:p.short}))}/><button className="secondary" disabled={!out||!into||m.finished||m.subs>=5} onClick={()=>{act(x=>subNational(x,out,into));setOut('');setInto('');}}>교체</button></div></section></>:<section className="panel career-section"><div className="career-section-head"><div><h2>{next?`${nationName(next.home)} vs ${nationName(next.away)}`:'이번 시즌 국가대표 일정 완료'}</h2><p className="career-hint">{next?`${next.date||new Date(Date.UTC(g.year,7,8+next.round*4)).toISOString().slice(0,10)} · ${g.world?.competitions[next.competition||'']?.name||'국제 경기'} · ${next.phase||''}`:'다음 시즌에 새 국제 경기 일정이 편성됩니다.'}</p></div>{next&&<MatchControls g={g} scope="national" run={run} disabled={locked||!!g.match}/> }</div>{next&&!next.date&&next.round>g.round&&<p className="career-hint">상단 ‘날짜 진행’ 또는 프로팀 경기를 통해 {next.round+1}라운드까지 진행하세요.</p>}</section>}
 <TacticsEditor g={g} scope="national" act={act}/>
 {(()=>{const selection=nationalSelection(g);return <NationalSelectionPanel game={g} selection={selection.selection} players={selection.pool} max={selection.limit} locked={!!m||g.career?.mode!=='manager'} rule={selection.rule} onAction={(action,id)=>act(x=>nationalSelectionAction(x,action,id))} onRefresh={()=>act(x=>nationalSelectionAction(x,'refresh'))} onConfirm={()=>act(x=>nationalSelectionAction(x,'confirm'),'대표팀 명단을 확정했습니다.')}/>;})()}

 <CompetitionBrowser g={g} national/><section className="panel career-section"><h2>국제 경기 일정·결과</h2>{n.fixtures.map((f,i)=><div className="international-fixture" key={f.id}><span>{f.date||`${f.round+1}R`}</span><span>{nationName(f.home)} · {nationName(f.away)}</span><b>{f.hg===null?(i===n.index?'다음 경기':'예정'):`${f.hg} : ${f.ag}${f.delegated?' · 수석코치 대행':''}`}</b></div>)}<p className="career-hint">본선 대회 형식과 국제 경기 창을 반영합니다. 대표 자격은 수록 국적으로 판단하며, 전체 예선은 전력·최근 대표팀 성적에 따른 자격 심사로 축약합니다. 자료가 부족한 국가는 생성 선수로 보충합니다.</p></section>
 </>;
}
