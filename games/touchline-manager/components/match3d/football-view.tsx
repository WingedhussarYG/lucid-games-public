'use client';
import {useLanguage} from '../language-provider';
// 2D / 3D switch for the football match screen and the mount point of the 3D view.
// The 3D code is fetched on demand; when it cannot run (no WebGL, too slow, context lost) the screen goes back to 2D.
import {memo,useCallback,useEffect,useMemo,useRef,useState} from 'react';
import type {Game} from '@/lib/game';
import {clubKit} from '@/lib/thames-identity';
import {matchPlacement} from '@/lib/match-placement';
import {localiseText} from '../language-provider';
import {loadFootball3D,match3dPrefs,webglSupported,type MatchViewMode} from './loader';
import type {FootballFrame,FootballView} from './football/index';
import './match3d.css';
import {boardLanguage} from './core/venue-language';

type Notice=''|'unsupported'|'slow'|'lower';
export type MatchView={mode:MatchViewMode;camera:string;notice:Notice;choose:(mode:MatchViewMode)=>void;setCamera:(name:string)=>void;fail:(reason:'unsupported'|'slow')=>void;lowered:()=>void};
const CAMERAS:[string,string][]=[['broadcast','중계 시점'],['tactical','전술 시점'],['goal','골대 뒤 시점']];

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
 return <><div className="match3d-bar">
  <div className="match3d-seg" role="group" aria-label="경기 화면 보기 방식">
   <button type="button" translate="no" aria-pressed={view.mode==='2d'} onClick={()=>view.choose('2d')}>2D</button>
   <button type="button" translate="no" aria-pressed={view.mode==='3d'} onClick={()=>view.choose('3d')}>3D</button>
  </div>
  {view.mode==='3d'&&<div className="match3d-seg" role="group" aria-label="카메라">{CAMERAS.map(([id,name])=><button type="button" key={id} data-camera={id} aria-pressed={view.camera===id} onClick={()=>view.setCamera(id)}>{name}</button>)}</div>}
  {view.notice==='unsupported'&&<span className="match3d-note" role="status">이 기기에서는 3D 화면(WebGL)을 쓸 수 없어 2D로 표시합니다.</span>}
  {view.notice==='slow'&&<span className="match3d-note" role="status">3D 화면이 느려 2D로 전환했습니다. 3D 버튼으로 다시 시도할 수 있습니다.</span>}
  {view.notice==='lower'&&<span className="match3d-note" role="status">기기 성능에 맞춰 3D 화질을 낮췄습니다.</span>}
 </div></>;
}
export function MatchViewHelp({view}:{view:MatchView}){
 if(view.mode!=='3d')return null;
 return <p className="match3d-help">3D 화면은 경기 기록을 바탕으로 연출한 장면입니다. 물리 시뮬레이션이 아니며, 경기 결과는 2D와 같습니다. 끌기: 회전 · 휠 또는 두 손가락: 확대 · 두 번 누르기: 원래대로</p>;
}

export const FootballMatch3D=memo(function FootballMatch3D({g,view}:{g:Game;view:MatchView}){
 const box=useRef<HTMLDivElement|null>(null),latest=useRef(g),scene=useRef<FootballView|null>(null),[ready,setReady]=useState(false);
 latest.current=g;
 const boardLang=(()=>{const h=g.teams.find(t=>t.id===g.match?.home);return boardLanguage(h?.league||g.teams.find(t=>t.id===g.teamId)?.league||'',!!(g.match?.home.startsWith('NT:')||g.match?.away.startsWith('NT:')),h?.association);})();
 const {fail,lowered,camera}=view,home=g.match?.home,away=g.match?.away,own=g.teamId;
 useEffect(()=>{
  const container=box.current;if(!container||!home||!away)return;
  let gone=false,made:FootballView|null=null,seen:unknown=null;
  const frame:FootballFrame={key:'',minute:0,finished:false,half:false,running:false,speed:4,ballX:50,ballY:50,owner:0,score:[0,0],targets:new Float32Array(44),events:[],ids:[],numbers:[],names:[]};
  const read=()=>{
   const g=latest.current,m=g.match;if(!m)return null;
   if(m!==seen){
    seen=m;const byId=new Map(g.players.map(p=>[p.id,p]));
    frame.key=`${m.home}:${m.away}:${g.matchCheckpoint?.attempts??0}`;frame.minute=m.minute;frame.finished=m.finished;frame.half=m.half;frame.running=!m.finished&&(m.clock?.running??!m.half);frame.speed=m.clock?.speed||4;
    frame.ballX=Number.isFinite(m.ball[0])?m.ball[0]:50;frame.ballY=Number.isFinite(m.ball[1])?m.ball[1]:50;frame.owner=m.owner;frame.score=[m.hg,m.ag];
    // the newest event is first in the record; the view plays the minute in the order it happened
    frame.events=m.events.filter(e=>e.minute===m.minute).reverse().map(e=>({kind:e.kind,side:e.side,saved:e.kind==='shot'&&e.text.includes('막아'),red:e.kind==='card'&&e.text.includes('퇴장')}));
    frame.ids=[...Array.from({length:11},(_,i)=>m.homeXI[i]||''),...Array.from({length:11},(_,i)=>m.awayXI[i]||'')];
    frame.numbers=frame.ids.map((id,i)=>byId.get(id)?.number||i%11+1);frame.names=frame.ids.map(id=>{const p=byId.get(id);return p?localiseText(p.name):'';});
   }
   const now=performance.now();for(let i=0;i<22;i++){const p=matchPlacement(g,m,i,now);frame.targets[i*2]=p.x;frame.targets[i*2+1]=p.y;}
   return frame;
  };
  const g0=latest.current;
  Promise.all([loadFootball3D(),import('@/lib/kit-colours')]).then(([{createFootballMatch3D},{teamKits,matchKits}])=>{
   if(gone)return;
   // a created club wears the colours chosen at its founding; a fixed club identity (crest kit) wears that kit;
   // every other club its real strips from the table, the visitors changing strip when the shirts clash
   const kits=(id:string)=>{const t=g0.teams.find(t=>t.id===id),k=clubKit(t);return teamKits(t,t&&(t.foundation||k?.crest)?k:undefined);};
   const worn=matchKits(kits(home),kits(away));container.dataset.boardLanguage=boardLang;container.dataset.awayKit=worn.awayChoice;
   made=scene.current=createFootballMatch3D({container,lang:boardLang,camera:match3dPrefs.camera('broadcast'),tier:match3dPrefs.fixed()?0:match3dPrefs.tier(),giveUp:!match3dPrefs.keep(),adapt:!match3dPrefs.fixed(),home:worn.home,away:worn.away,ownEnd:own===away?1:-1,read,
    onTier:tier=>{match3dPrefs.setTier(tier);lowered();},onFail:reason=>fail(reason==='slow'?'slow':'unsupported')});
   (window as unknown as {__lucidMatch3D?:FootballView|null}).__lucidMatch3D=made;setReady(true);
  }).catch(error=>{console.warn('3D match view unavailable',error);if(!gone)fail('unsupported');});
  // leaving the screen (or switching back to 2D) frees the renderer and every GPU resource
  return()=>{gone=true;made?.dispose();scene.current=null;(window as unknown as {__lucidMatch3D?:FootballView|null}).__lucidMatch3D=null;setReady(false);};
 },[home,away,own,fail,lowered,boardLang]);
 useEffect(()=>{if(ready)scene.current?.setCamera(camera);},[camera,ready]);
 return <div ref={box} className="pitch live-pitch match3d-box" data-match3d={ready?'ready':'loading'} role="group" aria-label="3D 경기 화면">{ready&&<ExpandMatch/>}{ready&&<Scorebug g={g}/>}{!ready&&<span className="match3d-wait">3D 화면을 불러오는 중…</span>}</div>;
});

export function Scorebug({g}:{g:Game}){
 const m=g.match;if(!m)return null;
 const a=g.teams.find(x=>x.id===m.home),b=g.teams.find(x=>x.id===m.away);
 const last=m.events[0],status=m.finished?'FT':m.half?'HT':m.minute>90?'ET':m.minute>45?'2H':'1H';
 return <div className="tvscore" data-broadcast="football">
  <div className="tvline"><strong style={{borderColor:a?.color}}>{a?.abbr||a?.short}</strong><b>{m.hg} – {m.ag}</b><strong style={{borderColor:b?.color}}>{b?.abbr||b?.short}</strong>
   <span className="tvclock">{status}　{m.minute}′</span></div>
  {last&&m.minute-last.minute<=2&&<span className="tvmessage" key={last.minute+last.text}>{last.text}</span>}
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
