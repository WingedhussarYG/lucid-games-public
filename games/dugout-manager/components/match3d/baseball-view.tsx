'use client';
// 2D / 3D switch for the baseball game screen and the mount point of the 3D view.
// The 3D code is fetched on demand; when it cannot run (no WebGL, too slow, context lost) the screen goes back to 2D.
import {memo,useCallback,useEffect,useMemo,useRef,useState} from 'react';
import type {Game,Match} from '@/lib/game';
import {PITCH_MS} from '@/lib/match-clock';
import {loadBaseball3D,match3dPrefs,webglSupported,type MatchViewMode} from './loader';
import type {BaseballFrame,BaseballView} from './baseball/index';
import './match3d.css';
import {boardLanguage} from './core/venue-language';

type Notice=''|'unsupported'|'slow'|'lower';
export type MatchView={mode:MatchViewMode;camera:string;notice:Notice;choose:(mode:MatchViewMode)=>void;setCamera:(name:string)=>void;fail:(reason:'unsupported'|'slow')=>void;lowered:()=>void};
const CAMERAS:[string,string][]=[['broadcast','중계 시점'],['center','중견수 뒤 시점'],['overhead','전체 시점']];

export function useMatchView():MatchView{
 const [mode,setMode]=useState<MatchViewMode>('2d'),[camera,setCameraState]=useState('broadcast'),[notice,setNotice]=useState<Notice>('');
 // the stored choice is read after mounting so that server and first client render agree
 useEffect(()=>{let live=true;queueMicrotask(()=>{if(!live)return;setCameraState(match3dPrefs.camera('broadcast'));if(match3dPrefs.view()==='3d'){if(webglSupported())setMode('3d');else setNotice('unsupported');}});return()=>{live=false;};},[]);
 const choose=useCallback((next:MatchViewMode)=>{if(next==='3d'&&!webglSupported()){setNotice('unsupported');setMode('2d');return;}setNotice('');setMode(next);match3dPrefs.setView(next);},[]);
 const setCamera=useCallback((name:string)=>{setCameraState(name);match3dPrefs.setCamera(name);},[]);
 const fail=useCallback((reason:'unsupported'|'slow')=>{setMode('2d');setNotice(reason);match3dPrefs.setView('2d');},[]);
 const lowered=useCallback(()=>setNotice('lower'),[]);
 return useMemo(()=>({mode,camera,notice,choose,setCamera,fail,lowered}),[mode,camera,notice,choose,setCamera,fail,lowered]);
}
export function MatchViewSwitch({view}:{view:MatchView}){
 return <div className="match3d-bar">
  <div className="match3d-seg" role="group" aria-label="경기 화면 보기 방식">
   <button type="button" translate="no" aria-pressed={view.mode==='2d'} onClick={()=>view.choose('2d')}>2D</button>
   <button type="button" translate="no" aria-pressed={view.mode==='3d'} onClick={()=>view.choose('3d')}>3D</button>
  </div>
  {view.mode==='3d'&&<div className="match3d-seg" role="group" aria-label="카메라">{CAMERAS.map(([id,name])=><button type="button" key={id} data-camera={id} aria-pressed={view.camera===id} onClick={()=>view.setCamera(id)}>{name}</button>)}</div>}
  {view.notice==='unsupported'&&<span className="match3d-note" role="status">이 기기에서는 3D 화면(WebGL)을 쓸 수 없어 2D로 표시합니다.</span>}
  {view.notice==='slow'&&<span className="match3d-note" role="status">3D 화면이 느려 2D로 전환했습니다. 3D 버튼으로 다시 시도할 수 있습니다.</span>}
  {view.notice==='lower'&&<span className="match3d-note" role="status">기기 성능에 맞춰 3D 화질을 낮췄습니다.</span>}
 </div>;
}
export function MatchViewHelp({view}:{view:MatchView}){
 if(view.mode!=='3d')return null;
 return <p className="match3d-help">3D 화면은 경기 기록을 바탕으로 연출한 장면입니다. 물리 시뮬레이션이 아니며, 경기 결과는 2D와 같습니다. 끌기: 회전 · 휠 또는 두 손가락: 확대 · 두 번 누르기: 원래대로</p>;
}
export const BaseballMatch3D=memo(function BaseballMatch3D({g,m,view}:{g:Game;m:Match;view:MatchView}){
 const box=useRef<HTMLDivElement|null>(null),latest=useRef({g,m}),scene=useRef<BaseballView|null>(null),[ready,setReady]=useState(false);
 useEffect(()=>{latest.current={g,m};});
 const boardLang=boardLanguage(g.teams.find(t=>t.id===m.home)?.league||'',m.scope==='national');
 const {fail,lowered,camera}=view,home=m.home,away=m.away;
 useEffect(()=>{
  const container=box.current;if(!container)return;
  let gone=false,made:BaseballView|null=null;
  const frame:BaseballFrame={key:'',stamp:0,duration:1,kind:'ready',field:1,bottom:false,startBases:[null,null,null],paths:[],bases:[null,null,null],batter:'',nextBatter:'',finished:false};
  let lastDress='';
  const read=()=>{
   const m=latest.current.m;if(!m)return null;const a=m.animation,off=m.bottom?0:1;
   frame.key=`${m.fixture}:${m.restart}`;frame.stamp=m.sequence;frame.duration=Math.max(.06,PITCH_MS/(m.clock.speed||4)*.92/1000);
   frame.score=m.score;frame.inning=m.inning;frame.kind=a.kind;frame.field=a.field;frame.bottom=a.bottom??m.bottom;frame.startBases=a.startBases;frame.paths=a.paths;frame.batter=a.batter;
   const def=frame.bottom?1:0,signature=[def,m.pitchers[def],...m.orders[0],...m.orders[1],...m.positions[def]].join('|');
   if(lastDress!==signature){
    lastDress=signature;
    frame.fieldIds=[m.pitchers[def],...(['C','1B','2B','3B','SS','LF','CF','RF'] as const).map(pos=>m.orders[def][m.positions[def].indexOf(pos)]||'')];
    const ids=new Set([...frame.fieldIds,...m.orders[1-def]]);
    frame.numbers=new Map(latest.current.g.players.filter(p=>ids.has(p.id)).map(p=>[p.id,p.number]));
   }
   frame.bases=m.bases.map(r=>r?.id||null);frame.nextBatter=m.orders[off][m.next[off]]||'';frame.finished=m.finished;
   return frame;
  };
  Promise.all([loadBaseball3D(),import('@/lib/kit-colours')]).then(([{createBaseballMatch3D},{teamUniforms,matchUniforms}])=>{
   if(gone)return;
   // real club uniforms from the table (a created club: the colours chosen at its founding); visitors change top on a clash
   const team=(id:string)=>latest.current.g.teams.find(t=>t.id===id),worn=matchUniforms(teamUniforms(team(home)),teamUniforms(team(away)));
   container.dataset.boardLanguage=boardLang;container.dataset.awayKit=worn.awayChoice;
   made=scene.current=createBaseballMatch3D({container,lang:boardLang,camera:match3dPrefs.camera('broadcast'),tier:match3dPrefs.fixed()?0:match3dPrefs.tier(),giveUp:!match3dPrefs.keep(),adapt:!match3dPrefs.fixed(),home:worn.home,away:worn.away,read,
    onTier:tier=>{match3dPrefs.setTier(tier);lowered();},onFail:reason=>fail(reason==='slow'?'slow':'unsupported')});
   (window as unknown as {__lucidMatch3D?:BaseballView|null}).__lucidMatch3D=made;setReady(true);
  }).catch(error=>{console.warn('3D game view unavailable',error);if(!gone)fail('unsupported');});
  // leaving the screen (or switching back to 2D) frees the renderer and every GPU resource
  return()=>{gone=true;made?.dispose();scene.current=null;(window as unknown as {__lucidMatch3D?:BaseballView|null}).__lucidMatch3D=null;setReady(false);};
 },[home,away,fail,lowered,boardLang]);
 useEffect(()=>{if(ready)scene.current?.setCamera(camera);},[camera,ready]);
 return <div ref={box} className="match3d-box" data-match3d={ready?'ready':'loading'} role="img" aria-label="3D 경기 화면">{ready&&<Scorebug g={g} m={m}/>}{!ready&&<span className="match3d-wait">3D 화면을 불러오는 중…</span>}</div>;
});

export function Scorebug({g,m}:{g:Game;m:Match}){
 const batting=m.bottom?0:1,def=1-batting,arm=m.pitchers[def],at=m.orders[batting][m.next[batting]];
 const bat=g.players.find(x=>x.id===at),pitcher=g.players.find(x=>x.id===arm);
 const away=g.teams.find(x=>x.id===m.away),home=g.teams.find(x=>x.id===m.home);
 return <div className="tvscore" translate="no" data-broadcast="baseball">
  <div className="tvhead"><b>{m.finished?'FINAL':'LIVE'}</b><span>{m.bottom?'▼':'▲'} {m.inning}</span>
  <span className="tvbases">{[2,1,0].map(i=><i key={i} data-lit={!!m.bases[i]}/>)}</span>
  <span>{m.outs} OUT</span></div>
  <div className="tvline"><strong style={{borderColor:away?.color}}>{away?.short}</strong><b>{m.score[1]}</b>
  <span className="tvclock">{m.balls} – {m.strikes}</span><b>{m.score[0]}</b><strong style={{borderColor:home?.color}}>{home?.short}</strong></div>
  <div className="tvnote"><span>P · {pitcher?.name}　{m.pitchCounts[arm]||0}</span><span>#{m.next[batting]+1} · {bat?.name}</span></div>
  {m.animation?.label&&m.animation.kind!=='ready'&&<span className="tvmessage" key={'play-'+m.sequence}>{m.animation.label}</span>}
 </div>;
}
