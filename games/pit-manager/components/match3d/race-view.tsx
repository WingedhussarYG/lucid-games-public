'use client';
// 2D / 3D switch for the race screen and the mount point of the 3D view. The 3D code is fetched on demand; when it
// cannot run (no WebGL, too slow, context lost) the screen goes back to the 2D circuit map.
import {memo,useCallback,useEffect,useMemo,useRef,useState} from 'react';
import type {Game,Track} from '@/lib/types';
import {SIM_SECONDS_PER_REAL_SECOND,driverOf,teamOf} from '@/lib/game';
import {localiseText,useLanguage} from '../language-provider';
import {TrackView} from '../track-view';
import {teamLivery} from '@/lib/car-livery';
import {loadRace3D,race3dPrefs,webglSupported,type RaceViewMode} from './loader';
import type {RaceFrame,RaceView as Scene} from './racing/index';
import './match3d.css';

type Notice=''|'unsupported'|'slow'|'lower';
type View={mode:RaceViewMode;camera:string;notice:Notice;choose:(mode:RaceViewMode)=>void;setCamera:(name:string)=>void;fail:(reason:'unsupported'|'slow')=>void;lowered:()=>void};
const CAMERAS:[string,string][]=[['tv','중계 시점'],['chase','내 차량 추적'],['overview','서킷 전체']];
function useRaceView():View{
 const [mode,setMode]=useState<RaceViewMode>('2d'),[camera,setCameraState]=useState('tv'),[notice,setNotice]=useState<Notice>('');
 // the stored choice is read after mounting so that server and first client render agree
 useEffect(()=>{setCameraState(race3dPrefs.camera('tv'));if(race3dPrefs.view()==='3d'){if(webglSupported())setMode('3d');else setNotice('unsupported');}},[]);
 const choose=useCallback((next:RaceViewMode)=>{if(next==='3d'&&!webglSupported()){setNotice('unsupported');setMode('2d');return;}setNotice('');setMode(next);race3dPrefs.setView(next);},[]);
 const setCamera=useCallback((name:string)=>{setCameraState(name);race3dPrefs.setCamera(name);},[]);
 const fail=useCallback((reason:'unsupported'|'slow')=>{setMode('2d');setNotice(reason);race3dPrefs.setView('2d');},[]);
 const lowered=useCallback(()=>setNotice('lower'),[]);
 return useMemo(()=>({mode,camera,notice,choose,setCamera,fail,lowered}),[mode,camera,notice,choose,setCamera,fail,lowered]);
}
/** The race screen's circuit: the 2D map, or (when chosen and a race is on) the 3D view. */
export function RaceScene({g,track}:{g:Game;track:Track}){
 const view=useRaceView(),race=g.weekend?.race,three=view.mode==='3d'&&!!race;
 return <div className="race-scene"><div className="match3d-bar">
  <div className="match3d-seg" role="group" aria-label="레이스 화면 보기 방식"><button type="button" translate="no" aria-pressed={!three} onClick={()=>view.choose('2d')}>2D</button><button type="button" translate="no" aria-pressed={three} disabled={!race} onClick={()=>view.choose('3d')}>3D</button></div>
  {three&&<div className="match3d-seg" role="group" aria-label="카메라">{CAMERAS.map(([id,name])=><button type="button" key={id} data-camera={id} aria-pressed={view.camera===id} onClick={()=>view.setCamera(id)}>{name}</button>)}</div>}
  {!race&&<span className="match3d-note muted">3D 화면은 레이스가 시작되면 고를 수 있습니다.</span>}
  {view.notice==='unsupported'&&<span className="match3d-note" role="status">이 기기에서는 3D 화면(WebGL)을 쓸 수 없어 2D로 표시합니다.</span>}
  {view.notice==='slow'&&<span className="match3d-note" role="status">3D 화면이 느려 2D로 전환했습니다. 3D 버튼으로 다시 시도할 수 있습니다.</span>}
  {view.notice==='lower'&&<span className="match3d-note" role="status">기기 성능에 맞춰 3D 화질을 낮췄습니다.</span>}
 </div>{three?<><Race3D g={g} track={track} view={view}/><p className="match3d-help">3D 화면은 레이스 기록을 바탕으로 연출한 장면입니다. 물리 시뮬레이션이 아니며, 레이스 결과는 2D와 같습니다. 끌기: 회전 · 휠 또는 두 손가락: 확대 · 두 번 누르기: 원래대로</p></>:<TrackView g={g} track={track} enlarged/>}</div>;
}
const Race3D=memo(function Race3D({g,track,view}:{g:Game;track:Track;view:View}){
 const box=useRef<HTMLDivElement|null>(null),latest=useRef(g),received=useRef(Date.now()),scene=useRef<Scene|null>(null),[ready,setReady]=useState(false);
 if(latest.current!==g){latest.current=g;received.current=Date.now();}
 const boardLang=useLanguage().split('-')[0];
 const {fail,lowered,camera}=view,seed=g.weekend?.race?.initialSeed,round=g.round;
 useEffect(()=>{
  const container=box.current;if(!container)return;
  let gone=false,made:Scene|null=null;
  const frame:RaceFrame={key:'',cars:[],wet:0};
  const read=()=>{
   const g=latest.current,r=g.weekend?.race;if(!r)return null;
   frame.key=`${round}:${r.kind}:${r.initialSeed}`;frame.wet=r.weather.wetness;
   const live=!r.paused&&!r.finished&&r.flag!=='red',ahead=live?r.fraction+Math.min(.2,(Date.now()-received.current)/1000)*SIM_SECONDS_PER_REAL_SECOND*r.speed:0;
   frame.cars=r.cars.filter(c=>c.status!=='dns').map(c=>{const running=live&&c.status==='running',pit=c.pit,driver=driverOf(g,c.driver);return {id:c.driver,progress:(c.distance+(running?c.speed*ahead:0))/track.length,line:c.line,pit:pit?Math.sin(Math.min(1,pit.elapsed/pit.duration)*Math.PI):0,livery:teamLivery(teamOf(g,c.team)),number:driver.number,seat:c.seat,tyre:pit?.serviced?pit.tyre:c.tyre,own:c.team===g.teamId,out:c.status==='retired'||c.status==='dsq',label:localiseText(driver.short)};});
   return frame;
  };
  loadRace3D().then(({createRace3D})=>{
   if(gone)return;
   container.dataset.boardLanguage=boardLang;made=scene.current=createRace3D({container,lang:boardLang,camera:race3dPrefs.camera('tv'),tier:race3dPrefs.fixed()?0:race3dPrefs.tier(),giveUp:!race3dPrefs.keep(),adapt:!race3dPrefs.fixed(),points:track.points,length:track.length,read,
    onTier:tier=>{race3dPrefs.setTier(tier);lowered();},onFail:reason=>fail(reason==='slow'?'slow':'unsupported')});
   (window as unknown as {__lucidRace3D?:Scene|null}).__lucidRace3D=made;setReady(true);
  }).catch(error=>{console.warn('3D race view unavailable',error);if(!gone)fail('unsupported');});
  // leaving the screen (or switching back to 2D) frees the renderer and every GPU resource
  return()=>{gone=true;made?.dispose();scene.current=null;(window as unknown as {__lucidRace3D?:Scene|null}).__lucidRace3D=null;setReady(false);};
 },[track,seed,round,fail,lowered,boardLang]);
 useEffect(()=>{if(ready)scene.current?.setCamera(camera);},[camera,ready]);
 return <div ref={box} className="panel race3d-box match3d-box" data-race3d={ready?'ready':'loading'} role="group" aria-label="3D 레이스 화면">{ready&&<ExpandMatch/>}{ready&&<Scorebug g={g}/>}{!ready&&<span className="match3d-wait">3D 화면을 불러오는 중…</span>}</div>;
});

import {raceOrder as broadcastOrder} from '@/lib/race';
export function Scorebug({g}:{g:Game}){
 const r=g.weekend?.race;if(!r)return null;
 const order=broadcastOrder(r),top=order.filter((c,i)=>i<3||c.team===g.teamId);
 return <div className="tvscore tvranking" translate="no" data-broadcast="racing">
 <div className="tvhead"><b>{r.finished?'FINISH':'LAP '+Math.min(r.targetLaps,r.leaderLaps+1)+' / '+r.targetLaps}</b><span data-flag={r.flag}>{r.flag.toUpperCase()}</span></div>
 {top.map(c=><div className="tvdriver" data-own={c.team===g.teamId} key={c.driver}>
  <b style={{borderColor:teamOf(g,c.team).color}}>{order.indexOf(c)+1}</b><strong>{driverOf(g,c.driver).short}</strong>
  <span>{c.pit?'PIT':c.status==='running'?c.tyre:c.status.toUpperCase()}</span></div>)}
 {r.events[0]&&r.elapsed-r.events[0].time<12&&<span className="tvmessage" key={'race-'+r.events[0].time}>{r.events[0].text}</span>}
 </div>;
}

// The match surface owns the scoreboard and the rendering canvas together.
function ExpandMatch(){
 const button=useRef<HTMLButtonElement>(null),[open,change]=useState(false);
 const [fallback,setFallback]=useState(false);
 const lang=useLanguage().split('-')[0];
 const labels:Record<string,string[]>={ko:['전체 화면','전체 화면 종료'],en:['Full screen','Exit full screen'],ja:['全画面','全画面を終了'],zh:['全屏','退出全屏'],de:['Vollbild','Vollbild verlassen'],fr:['Plein écran','Quitter le plein écran'],es:['Pantalla completa','Salir de pantalla completa']};
 const title=(labels[lang]||labels.en)[Number(open)];
 useEffect(()=>{
  const root=button.current?.parentElement;if(!root)return;
  const sync=()=>{change(document.fullscreenElement===root||fallback);requestAnimationFrame(()=>window.dispatchEvent(new Event('resize')));};
  document.addEventListener('fullscreenchange',sync);sync();
  const close=(e:KeyboardEvent)=>{if(e.key==='Escape')setFallback(false);};
  const before=document.body.style.overflow;
  if(fallback){document.body.style.overflow='hidden';root.classList.add('tv-expand');window.addEventListener('keydown',close);}
  return ()=>{document.removeEventListener('fullscreenchange',sync);if(fallback){root.classList.remove('tv-expand');document.body.style.overflow=before;window.removeEventListener('keydown',close);}};
 },[fallback]);
 async function toggle(){
  const root=button.current?.parentElement;if(!root)return;
  if(fallback){setFallback(false);return;}
  if(document.fullscreenElement===root){await document.exitFullscreen().catch(()=>{});return;}
  try{await root.requestFullscreen();}catch{if(root.isConnected)setFallback(true);}
 }
 return <button ref={button} type="button" className="tv-expand-key" aria-label={title} title={title} aria-pressed={open} onClick={toggle}>
  <svg width="20" height="20" fill="none" viewBox="0 0 24 24" aria-hidden="true"><path stroke="currentColor" strokeWidth="2" strokeLinecap="round" d={open?'M3 8h5V3M16 3v5h5M3 16h5v5M16 21v-5h5':'M8 3H3v5M16 3h5v5M3 16v5h5M21 16v5h-5'}/></svg>
 </button>;
}
