'use client';
import { launchMode, acceptsSlotMode, assureSlotMode } from '@/lib/portable-mode';

import {portableSandbox,isPortable} from '@/lib/portable-mode';
import {FoundingSetup} from './team-design';
import {defaultDesign} from '@/lib/team-design';
import { useMemo, useState } from 'react';
import { ArrowRight, BriefcaseBusiness, Building2, Flag, FlaskConical, Globe2 } from 'lucide-react';
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { availableNations, OWNER_STYLES, WEALTH_LEVELS, startCareer } from '@/lib/career';
import { leagueName, teamName, money, type Database, type Game } from '@/lib/game';
import type { CareerSetup, OwnerStyle } from '@/lib/career-types';
import {BOARD_DIFFICULTIES,BOARD_DIFFICULTY_LABEL,type BoardDifficulty} from '@/lib/board-confidence';
export function CareerPick({value,onChange,options,label}:{value:string;onChange:(value:string)=>void;options:{value:string;label:string}[];label:string}){return <Select value={value} onValueChange={onChange}><SelectTrigger className="pick" aria-label={label}><SelectValue placeholder={label}/></SelectTrigger><SelectContent position="popper" align="start">{options.map(o=><SelectItem value={o.value} key={o.value}>{o.label}</SelectItem>)}</SelectContent></Select>;}
export function CareerSetupDialog({db,open,onOpenChange,busy,isDeveloper,onCreate}:{db:Database;open:boolean;onOpenChange:(value:boolean)=>void;busy:boolean;isDeveloper:boolean;onCreate:(g:Game)=>Promise<void>}){
 const [founding,setFounding]=useState(false),[design,setDesign]=useState(defaultDesign);
 const [name,setName]=useState('감독'),[title,setTitle]=useState('나의 첫 번째 시즌'),[mode,setMode]=useState<'manager'|'owner'>('manager'),[job,setJob]=useState<CareerSetup['job']>('club');
 const [league,setLeague]=useState('eng.1'),[club,setClub]=useState('359'),[nation,setNation]=useState('KORS'),[style,setStyle]=useState<OwnerStyle>('corporate'),[wealth,setWealth]=useState(3),[sandbox,setSandbox]=useState(portableSandbox),[error,setError]=useState(''),[board,setBoard]=useState<BoardDifficulty>('standard');
 const nations=useMemo(()=>availableNations(Object.values(db.rosters).flat()),[db]);const clubs=(db.leagues.find(l=>l.id===league)?.teams||[]).filter(t=>(db.rosters[t.id]?.length||0)>=11);
 const selectedStyle=OWNER_STYLES.find(s=>s.id===style)!;
 async function submit(){setError('');try{await onCreate(startCareer(db,club,name,title,{mode,job,nation,style,wealth,board,sandbox:portableSandbox(sandbox),founding:mode==='owner'&&founding?design:undefined}));}catch(e){setError((e as Error).message);}}
 return <Dialog open={open} onOpenChange={onOpenChange}><DialogContent className="new-career-dialog expanded-career"><DialogHeader><div className="eyebrow">NEW CAREER · 26/27</div><DialogTitle>어떤 자리에서 시작할까요?</DialogTitle><DialogDescription>빈 슬롯에 새 커리어를 만듭니다. 기존 진행과 독립적으로 저장됩니다. 새 리그 구성은 새 커리어부터 적용됩니다.</DialogDescription></DialogHeader>
 <div className="career-two"><label>{mode==='owner'?'구단주·회장 이름':'감독 이름'}<input className="text-input" value={name} onChange={e=>setName(e.target.value)} maxLength={40}/></label><label>커리어 이름<input className="text-input" value={title} onChange={e=>setTitle(e.target.value)} maxLength={60}/></label></div>
 <div className="career-mode-grid">{([{id:'manager',label:'감독',Icon:BriefcaseBusiness,desc:'선수단·전술·경기 지휘'},{id:'owner',label:'구단주',Icon:Building2,desc:'인사·예산·시설·구단 경영'}] as const).map(m=><button className={'career-choice '+(mode===m.id?'selected':'')} key={m.id} aria-pressed={mode===m.id} onClick={()=>{setMode(m.id);if(name==='감독'||name==='구단주')setName(m.id==='owner'?'구단주':'감독');}}><m.Icon size={22}/><b>{m.label}</b><span>{m.desc}</span></button>)}</div>
 {mode==='manager'&&<><label>시작 감독직</label><div className="career-job-grid">{([{id:'club',label:'프로팀 감독',Icon:BriefcaseBusiness},{id:'national',label:'국가대표 감독',Icon:Flag},{id:'dual',label:'프로팀 + 국가대표',Icon:Globe2}] as const).map(j=><button key={j.id} className={'career-choice '+(job===j.id?'selected':'')} aria-pressed={job===j.id} onClick={()=>setJob(j.id)}><j.Icon size={19}/><b>{j.label}</b></button>)}</div><p className="career-hint">시작 후에도 두 직책에 각각 지원·부임·사임할 수 있습니다. 겸임 계약은 서로 영향을 주지 않습니다.</p></>}
 {(mode==='owner'||job!=='national')&&<div className="career-two"><label>국가 · 리그<CareerPick label="새 커리어 리그" value={league} onChange={id=>{setLeague(id);setClub(db.leagues.find(l=>l.id===id)?.teams.find(t=>(db.rosters[t.id]?.length||0)>=11)?.id||'');}} options={db.leagues.map(l=>({value:l.id,label:l.flag+' '+leagueName(l)}))}/></label><label>프로 구단<CareerPick label="새 커리어 구단" value={club} onChange={setClub} options={clubs.map(t=>({value:t.id,label:teamName(t)}))}/></label></div>}
 {(mode==='owner'||job!=='national')&&league==='usa.1'&&<p className="career-setup-note">AFD 2026 · 동·서부 컨퍼런스 · 34경기 · 와일드카드 · 3전 2선승 라운드 1 · AFD 컵 · 승강 없음</p>}
 {mode==='manager'&&job!=='club'&&<label>국가대표<CareerPick label="새 커리어 국가대표" value={nation} onChange={setNation} options={nations.map(n=>({value:n.code,label:n.flag+' '+n.name+' · 후보 '+n.count+'명'}))}/></label>}
 {mode==='owner'&&<><div className="career-two"><label>구단주 유형<CareerPick label="구단주 유형" value={style} onChange={v=>setStyle(v as OwnerStyle)} options={OWNER_STYLES.map(s=>({value:s.id,label:s.name}))}/></label><label>재산 수준<CareerPick label="재산 수준" value={String(wealth)} onChange={v=>setWealth(Number(v))} options={WEALTH_LEVELS.map(w=>({value:String(w.level),label:w.level+'단계 · '+w.name+' / '+money(w.reserve)}))}/></label></div><div className="career-setup-note"><b>{selectedStyle.description}</b><p>{selectedStyle.benefit}</p><p>{style==='socios'?'재산 단계는 조합의 출자 여력을 의미합니다. ':''}자산과 운영 효과는 게임 설정입니다.</p></div></>}
 {(mode==='owner'||job!=='national')&&<label>이사회 평가 난이도<CareerPick label="이사회 평가 난이도" value={board} onChange={v=>setBoard(v as BoardDifficulty)} options={BOARD_DIFFICULTIES.map(d=>({value:d,label:BOARD_DIFFICULTY_LABEL[d]}))}/><small className="career-hint">{mode==='owner'?'구단주는 경질되지 않습니다. 마지막 단계는 재정 위기입니다. 시작 후에도 바꿀 수 있습니다.':'성적이 기대에 못 미치면 관찰 → 신임 투표 → 최후통첩 → 경질 순서로 예고됩니다. 시작 후에도 바꿀 수 있습니다.'}</small></label>}
 {mode==='owner'&&<FoundingSetup enabled={founding} onToggle={setFounding} value={design} onChange={setDesign}/>}
 {!launchMode()&&<label className="sandbox-toggle"><input type="checkbox" disabled={isPortable()} checked={sandbox} onChange={e=>setSandbox(e.target.checked)}/><FlaskConical size={20}/><span><b>개발자 샌드박스</b><small>무제한 자본 · 프로팀 감독은 원하는 선수 즉시 영입 · 구단주의 선수 거래는 지원진이 담당</small></span></label>}
 {error&&<p role="alert" className="red-text">{error}</p>}<button className="primary full" disabled={busy||!club} onClick={()=>void submit()}>{busy?'웹에 저장 중…':mode==='owner'?'구단 경영 시작':'감독으로 부임하기'}<ArrowRight size={17}/></button>
 </DialogContent></Dialog>;
}
