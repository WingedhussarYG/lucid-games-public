'use client';
// 2D / 3D switch for the esports match screen and the mount point of the 3D map view.
// The 3D code is fetched on demand; when it cannot run (no WebGL, too slow, context lost) the screen goes back to 2D.
import {memo,useCallback,useEffect,useMemo,useRef,useState} from 'react';
import type {Battle,GameState} from '@/lib/types';
import {loadEsports3D,match3dPrefs,webglSupported,type MatchViewMode} from './loader';
import type {ArenaPoint,EsportsFrame,EsportsView} from './esports/index';
import './match3d.css';

type Notice=''|'unsupported'|'slow'|'lower';
export type MatchView={mode:MatchViewMode;camera:string;notice:Notice;choose:(mode:MatchViewMode)=>void;setCamera:(name:string)=>void;fail:(reason:'unsupported'|'slow')=>void;lowered:()=>void};
const CAMERAS:[string,string][]=[['overview','전체 지도'],['team','우리 팀 추적'],['low','낮은 시점']];
const DEFAULT_CAMERA='overview';
/** Arena looks for the 3D ground, by the 2D map id (anything else gets the first). */
export type Arena3D={palette:{surface:string;lane:string;river:string};pits:[ArenaPoint,ArenaPoint];bases:[ArenaPoint,ArenaPoint]};

export function useMatchView():MatchView{
 const [mode,setMode]=useState<MatchViewMode>('2d'),[camera,setCameraState]=useState(DEFAULT_CAMERA),[notice,setNotice]=useState<Notice>('');
 // the stored choice is read after mounting so that server and first client render agree
 useEffect(()=>{const c=match3dPrefs.camera(DEFAULT_CAMERA);setCameraState(CAMERAS.some(([id])=>id===c)?c:DEFAULT_CAMERA);if(match3dPrefs.view()==='3d'){if(webglSupported())setMode('3d');else setNotice('unsupported');}},[]);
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
 return <p className="match3d-help">3D 화면은 경기 기록을 바탕으로 연출한 전장 지도입니다. 경기 결과는 2D와 같습니다. 끌기: 회전 · 휠 또는 두 손가락: 확대 · 두 번 누르기: 원래대로</p>;
}

/** The 3D map. `battle` is read every frame through a ref, so the scene is built once per set. */
export const EsportsMatch3D=memo(function EsportsMatch3D({game,battle,arena,own,className,view}:{game:GameState;battle:Battle;arena:Arena3D;own:number;className?:string;view:MatchView}){
 const box=useRef<HTMLDivElement|null>(null),latest=useRef(battle),gameRef=useRef(game),scene=useRef<EsportsView|null>(null),[ready,setReady]=useState(false);
 latest.current=battle;gameRef.current=game;
 const {fail,lowered,camera}=view,setKey=battle.fixtureId+':'+battle.game;
 useEffect(()=>{
  const container=box.current;if(!container)return;
  let gone=false,made:EsportsView|null=null;const handles=new Map<string,string>();
  const frame:EsportsFrame={key:'',units:[],towers:[0,0],core:[100,100],running:false};
  const read=()=>{const b=latest.current;if(!b)return null;frame.key=b.fixtureId+':'+b.game;
   frame.units=b.units.map(u=>{const known=handles.get(u.player),label:string=known??(gameRef.current.players.find(p=>p.id===u.player)?.handle||'');if(known===undefined)handles.set(u.player,label);return {id:u.player,label,side:u.side,x:u.x,y:u.y,hp:u.maxHp?u.hp/u.maxHp:1,dead:u.respawn>0};});
   frame.towers=[b.towers[0],b.towers[1]];frame.core=[b.core[0],b.core[1]];frame.running=b.phase==='live';return frame;};
  loadEsports3D().then(({createEsportsMatch3D})=>{
   if(gone)return;
   try{made=scene.current=createEsportsMatch3D({container,camera:match3dPrefs.camera(DEFAULT_CAMERA),tier:match3dPrefs.fixed()?0:match3dPrefs.tier(),giveUp:!match3dPrefs.keep(),adapt:!match3dPrefs.fixed(),...arena,own,read,
    onTier:tier=>{match3dPrefs.setTier(tier);lowered();},onFail:reason=>fail(reason==='slow'?'slow':'unsupported')});}
   catch(error){console.warn('3D match view unavailable',error);fail('unsupported');return;}
   (window as unknown as {__lucidMatch3D?:EsportsView|null}).__lucidMatch3D=made;setReady(true);
  }).catch(error=>{console.warn('3D match view unavailable',error);if(!gone)fail('unsupported');});
  // leaving the screen (or switching back to 2D) frees the renderer and every GPU resource
  return()=>{gone=true;made?.dispose();scene.current=null;(window as unknown as {__lucidMatch3D?:EsportsView|null}).__lucidMatch3D=null;setReady(false);};
  // eslint-disable-next-line react-hooks/exhaustive-deps
 },[setKey,own,fail,lowered]);
 useEffect(()=>{if(ready)scene.current?.setCamera(camera);},[camera,ready]);
 return <div ref={box} className={'match3d-box '+(className||'')} data-match3d={ready?'ready':'loading'} role="img" aria-label="3D 경기 화면">{!ready&&<span className="match3d-wait">3D 화면을 불러오는 중…</span>}</div>;
});
