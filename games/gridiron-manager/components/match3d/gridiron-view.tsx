'use client';
// 2D / 3D switch for the match screen and the mount point of the 3D view. The 3D code is fetched on demand; when it
// cannot run (no WebGL, too slow, context lost) the screen goes back to the 2D field.
import {memo,useCallback,useEffect,useMemo,useRef,useState} from 'react';
import type {Game} from '@/lib/game';
import {PLAY_MS} from '@/lib/match-clock';
import {playPlacement} from '../play-placement';
import {localiseText,useLanguage} from '../language-provider';
import {loadGridiron3D,match3dPrefs,webglSupported,type MatchViewMode} from './loader';
import type {GridironFrame,GridironView} from './gridiron/index';
import './match3d.css';

type Notice=''|'unsupported'|'slow'|'lower';
export type MatchView={mode:MatchViewMode;camera:string;notice:Notice;choose:(mode:MatchViewMode)=>void;setCamera:(name:string)=>void;fail:(reason:'unsupported'|'slow')=>void;lowered:()=>void};
const CAMERAS:[string,string][]=[['broadcast','중계 시점'],['tactical','전술 시점'],['endzone','엔드존 시점']];
export function useMatchView():MatchView{
 const [mode,setMode]=useState<MatchViewMode>('2d'),[camera,setCameraState]=useState('broadcast'),[notice,setNotice]=useState<Notice>('');
 // the stored choice is read after mounting so that server and first client render agree
 useEffect(()=>{setCameraState(match3dPrefs.camera('broadcast'));if(match3dPrefs.view()==='3d'){if(webglSupported())setMode('3d');else setNotice('unsupported');}},[]);
 const choose=useCallback((next:MatchViewMode)=>{if(next==='3d'&&!webglSupported()){setNotice('unsupported');setMode('2d');return;}setNotice('');setMode(next);match3dPrefs.setView(next);},[]);
 const setCamera=useCallback((name:string)=>{setCameraState(name);match3dPrefs.setCamera(name);},[]);
 const fail=useCallback((reason:'unsupported'|'slow')=>{setMode('2d');setNotice(reason);match3dPrefs.setView('2d');},[]);
 const lowered=useCallback(()=>setNotice('lower'),[]);
 return useMemo(()=>({mode,camera,notice,choose,setCamera,fail,lowered}),[mode,camera,notice,choose,setCamera,fail,lowered]);
}
export function MatchViewSwitch({view}:{view:MatchView}){
 return <div className="match3d-bar">
  <div className="match3d-seg" role="group" aria-label="경기 화면 보기 방식"><button type="button" translate="no" aria-pressed={view.mode==='2d'} onClick={()=>view.choose('2d')}>2D</button><button type="button" translate="no" aria-pressed={view.mode==='3d'} onClick={()=>view.choose('3d')}>3D</button></div>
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
export const GridironMatch3D=memo(function GridironMatch3D({g,view}:{g:Game;view:MatchView}){
 const box=useRef<HTMLDivElement|null>(null),latest=useRef(g),scene=useRef<GridironView|null>(null),[ready,setReady]=useState(false);
 latest.current=g;
 const boardLang=useLanguage().split('-')[0];
 const {fail,lowered,camera}=view,home=g.match?.home,away=g.match?.away;
 useEffect(()=>{
  const container=box.current;if(!container||!home||!away)return;
  let gone=false,made:GridironView|null=null,lastSeq=-1,seqAt=0,players=new Map(latest.current.players.map(p=>[p.id,p]));
  const frame:GridironFrame={key:'',seq:0,points:new Float32Array(44),ball:[60,26.65,0],homeBall:true,attackRight:true,los:45,firstDown:55,live:false,finished:false,touchdown:false,carrier:-1,ids:[],numbers:[],names:[]};
  const read=()=>{
   const g=latest.current,m=g.match;if(!m)return null;
   const now=performance.now();if(m.sequence!==lastSeq){lastSeq=m.sequence;seqAt=now;}
   const progress=!m.sequence?0:Math.min(1,(now-seqAt)/(PLAY_MS/(m.clock.speed||4)*.94));
   const p=playPlacement(g,m,progress,players);const flip=(x:number)=>p.attackRight?x:120-x;
   frame.key=`${m.fixture}:${m.restart}`;frame.seq=m.sequence;frame.homeBall=p.offense===0;frame.attackRight=p.attackRight;frame.los=flip(p.los);frame.firstDown=flip(p.firstDown);
   [...p.offensePoints,...p.defensePoints].forEach(([x,y],i)=>{frame.points[i*2]=flip(Math.max(1,Math.min(119,x)));frame.points[i*2+1]=y;});
   frame.ball=[flip(p.ball[0]),p.ball[1],p.height];frame.live=!m.finished;frame.finished=m.finished;frame.touchdown=m.play.kind==='touchdown'&&progress>.8;
   const ids=[...p.offenseIDs.slice(0,11),...p.defIDs.slice(0,11)];if(ids.some((id,i)=>id!==frame.ids[i])){if(ids.some(id=>!players.has(id)))players=new Map(g.players.map(x=>[x.id,x]));frame.ids=ids;frame.numbers=ids.map((id,i)=>players.get(id)?.number??i%11+1);frame.names=ids.map(id=>{const pl=players.get(id);return pl?localiseText(pl.name):'';});}
   // the label follows the ball carrier: the receiver after the catch, else the runner or quarterback
   const target=m.play.target?ids.indexOf(m.play.target):-1,actor=ids.indexOf(m.play.actor);frame.carrier=progress<.17?-1:target>=0&&progress>.6?target:actor;
   return frame;
  };
  const team=(id:string)=>latest.current.teams.find(t=>t.id===id);
  Promise.all([loadGridiron3D(),import('@/lib/kit-colours')]).then(([{createGridironMatch3D},{teamUniforms,matchUniforms}])=>{
   if(gone)return;
   // real club uniforms (a created club: the colours chosen at its founding); hosts dark, visitors white unless that clashes
   const worn=matchUniforms(teamUniforms(team(home)),teamUniforms(team(away)));container.dataset.boardLanguage=boardLang;container.dataset.awayKit=worn.awayChoice;
   made=scene.current=createGridironMatch3D({container,lang:boardLang,camera:match3dPrefs.camera('broadcast'),tier:match3dPrefs.fixed()?0:match3dPrefs.tier(),giveUp:!match3dPrefs.keep(),adapt:!match3dPrefs.fixed(),home:worn.home,away:worn.away,read,
    onTier:tier=>{match3dPrefs.setTier(tier);lowered();},onFail:reason=>fail(reason==='slow'?'slow':'unsupported')});
   (window as unknown as {__lucidMatch3D?:GridironView|null}).__lucidMatch3D=made;setReady(true);
  }).catch(error=>{console.warn('3D match view unavailable',error);if(!gone)fail('unsupported');});
  // leaving the screen (or switching back to 2D) frees the renderer and every GPU resource
  return()=>{gone=true;made?.dispose();scene.current=null;(window as unknown as {__lucidMatch3D?:GridironView|null}).__lucidMatch3D=null;setReady(false);};
 },[home,away,fail,lowered,boardLang]);
 useEffect(()=>{if(ready)scene.current?.setCamera(camera);},[camera,ready]);
 return <div ref={box} className="field-wrap match3d-box" data-match3d={ready?'ready':'loading'} role="img" aria-label="3D 경기 화면" style={{position:'relative',aspectRatio:'1200 / 573'}}>{ready&&<Scorebug g={g}/>}{!ready&&<span className="match3d-wait">3D 화면을 불러오는 중…</span>}</div>;
});

export function Scorebug({g}:{g:Game}){
 const m=g.match;if(!m)return null;
 const a=g.teams.find(x=>x.id===m.home),b=g.teams.find(x=>x.id===m.away);
 const time=Math.max(0,Math.floor(m.seconds)),period=m.finished?'FINAL':m.quarter>4?'OT':'Q'+m.quarter;
 const call=m.phase==='scrimmage'?(m.down+['','st','nd','rd','th'][m.down]+' & '+m.toGo):m.phase.toUpperCase();
 return <div className="tvscore" translate="no" data-broadcast="gridiron">
  <div className="tvline"><strong style={{borderColor:a?.color}}>{!m.possession?'◆ ':''}{a?.short}</strong><b>{m.score[0]} – {m.score[1]}</b>
   <strong style={{borderColor:b?.color}}>{m.possession?'◆ ':''}{b?.short}</strong><span className="tvclock">{period}　{Math.floor(time/60)}:{String(time%60).padStart(2,'0')}</span></div>
  <div className="tvnote"><span>TO {m.timeouts[0]}</span><b>{call} · {m.yard} YD</b><span>TO {m.timeouts[1]}</span></div>
  {m.play?.label&&m.play.kind!=='ready'&&<span className="tvmessage" key={'play-'+m.sequence}>{m.play.label}</span>}
 </div>;
}
