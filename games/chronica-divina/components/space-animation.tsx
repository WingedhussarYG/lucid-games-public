'use client';
import {Localise,useTranslator} from './localisation';

import {useEffect,useRef} from 'react';
import {positionOnJourney,planetPosition,type State} from '@/lib/engine';
import {DAY_MS,hulls} from '@/lib/cosmos';

import {vesselSprite} from '@/lib/ships';
import {activeFleet} from '@/lib/operations';
import {battleWeapon,renderBattleScene,paintBattleBackground,paintAtlasVessel,BATTLE_WIDTH,BATTLE_HEIGHT,type BattleScene} from '@/lib/battle-scene';
import {pvpTeams,pvpSideName,type PublicRoom} from '@/lib/pvp';
import {worldRace,realmId,usableWorld} from '@/lib/frontier';
const textures=new Map<string,HTMLImageElement>();
function texture(src:string){let image=textures.get(src);if(!image){image=new Image();image.onload=()=>window.dispatchEvent(new Event('ship-art-ready'));image.src=src;textures.set(src,image);}return image;}
function ship(ctx:CanvasRenderingContext2D,x:number,y:number,type:number,heading:number,scale:number,time:number,race:number,moving=true){
 const hull=hulls[type]||hulls[0],sprite=vesselSprite(hull,race,true),image=texture(sprite.src),size=(hull.category==='fortress'?90:hull.category==='fighter'?45:66)*scale;
 ctx.save();ctx.translate(x,y);ctx.rotate(heading);
 if(moving){for(let jet=0;jet<3;jet++){const phase=time*7+jet,wave=Math.sin(phase)*3,tail=-size*.35;const glow=ctx.createLinearGradient(tail,0,tail-size*.7,0);glow.addColorStop(0,race===4?'#91dd69dd':race===8?'#fd6741dd':'#a8e8ffef');glow.addColorStop(1,'#447bff00');ctx.fillStyle=glow;ctx.beginPath();ctx.moveTo(tail,-3-jet*1.2);ctx.bezierCurveTo(tail-size*.22,-7-wave,tail-size*.42,4+wave,tail-size*(.5+jet*.13),Math.sin(phase*.7)*8);ctx.bezierCurveTo(tail-size*.3,4+wave,tail-size*.18,6-wave,tail,3+jet*1.2);ctx.closePath();ctx.fill();}}
 if(image.complete&&image.naturalWidth){ctx.rotate(-sprite.bowAngle*Math.PI/180);const height=size*sprite.h/sprite.w;ctx.drawImage(image,sprite.x,sprite.y,sprite.w,sprite.h,-size/2,-height/2,size,height);}
 ctx.restore();
}
function useAnimation(canvas:React.RefObject<HTMLCanvasElement|null>,draw:(ctx:CanvasRenderingContext2D,time:number)=>void,paused:boolean){
 const drawRef=useRef(draw);useEffect(()=>{drawRef.current=draw;},[draw]);
 useEffect(()=>{const el=canvas.current,ctx=el?.getContext('2d',{alpha:true});if(!el||!ctx)return;let frame=0,visible=true,last=0;const reduced=matchMedia('(prefers-reduced-motion: reduce)').matches;
 const loop=(t:number)=>{frame=0;if(t-last>=33||paused||reduced){ctx.clearRect(0,0,el.width,el.height);drawRef.current(ctx,t/1000);last=t;}if(visible&&!document.hidden&&!paused&&!reduced)frame=requestAnimationFrame(loop);};
 const start=()=>{if(frame)cancelAnimationFrame(frame);frame=0;if(visible&&!document.hidden)frame=requestAnimationFrame(loop);};
 const observer=new IntersectionObserver(entries=>{visible=entries[0].isIntersecting;start();});observer.observe(el);document.addEventListener('visibilitychange',start);window.addEventListener('ship-art-ready',start);start();return()=>{observer.disconnect();document.removeEventListener('visibilitychange',start);window.removeEventListener('ship-art-ready',start);cancelAnimationFrame(frame);};
 },[canvas,paused]);
 // Draw state changes even when the clock or motion preference stops the loop.
 useEffect(()=>{if(paused||matchMedia('(prefers-reduced-motion: reduce)').matches){const el=canvas.current,ctx=el?.getContext('2d');if(el&&ctx){ctx.clearRect(0,0,el.width,el.height);draw(ctx,0);}}},[draw,paused,canvas]);
}
export function MapShip({s,fraction}:{s:State;fraction:number}){
 const ref=useRef<HTMLCanvasElement>(null),sample=useRef({fraction,at:0});useEffect(()=>{sample.current={fraction,at:performance.now()};},[fraction]);
 const fleet=activeFleet(s),at=positionOnJourney(s,fraction);
 useAnimation(ref,(ctx,time)=>{const fractionNow=s.paused?0:Math.min(.999,sample.current.fraction+(performance.now()-sample.current.at)/DAY_MS),p=positionOnJourney(s,fractionNow),next=positionOnJourney(s,fractionNow+.006),heading=s.journey?Math.atan2(next.y-p.y,next.x-p.x):-.45,hull=(fleet.ships.find(u=>u.id===fleet.flagship)||fleet.ships[0]).hull;ctx.beginPath();ctx.arc(p.x,p.y,26,0,Math.PI*2);ctx.strokeStyle=s.journey?.warp?'#bd9feb':'#78d8c355';ctx.lineWidth=1;ctx.stroke();ship(ctx,p.x,p.y,hull,heading,.95,time,s.race,!!s.journey);},s.paused||!s.journey);
 return <Localise><><foreignObject x="0" y="0" width="1000" height="730" pointerEvents="none"><canvas ref={ref} width={1000} height={730} className="map-ship-canvas" aria-label="항로 방향으로 선회하는 기함 일러스트와 곡선 엔진 분사"/></foreignObject><g pointerEvents="none" data-fleet-id={fleet.id} transform={`translate(${at.x},${at.y})`}><title>{fleet.name}</title><text x="10" y="32" fill="#8ebfff" fontSize="10">{fleet.name}</text></g></></Localise>;
}
function BattleViewport({scene,seconds,paused,labels,caption,label}:{scene:BattleScene;seconds:()=>number;paused:boolean;labels:{name:string;color:string}[];caption:string;label:string}){
 const ref=useRef<HTMLCanvasElement>(null),background=useRef<{orbital:boolean;canvas:HTMLCanvasElement}|null>(null);
 useAnimation(ref,ctx=>{
  if(!background.current||background.current.orbital!==!!scene.orbital){const canvas=document.createElement('canvas');canvas.width=BATTLE_WIDTH;canvas.height=BATTLE_HEIGHT;const back=canvas.getContext('2d');if(back)paintBattleBackground(back,scene.orbital);background.current={orbital:!!scene.orbital,canvas};}
  renderBattleScene(ctx,scene,seconds(),(context,u,x,y,heading,size)=>{const sprite=vesselSprite(hulls[u.hull]||hulls[0],u.race,true),image=texture(sprite.src);if(!image.complete||!image.naturalWidth)return false;paintAtlasVessel(context,u,x,y,heading,size,image);return true;},background.current.canvas);
 },paused);
 return <Localise><div className="combat-viewport"><div className="combat-legend">{labels.map((side,i)=><span key={i} style={{color:side.color}}>{side.name}</span>)}</div><canvas ref={ref} width={BATTLE_WIDTH} height={BATTLE_HEIGHT} aria-label={label}/><span className="combat-caption">{caption}</span></div></Localise>;
}
export function BattleAnimation({s,fraction}:{s:State;fraction:number}){
 const c=s.combat,t=useTranslator(),sample=useRef({fraction,at:0});useEffect(()=>{sample.current={fraction,at:performance.now()};},[fraction,s.day,s.paused,c?.id]);
 if(!c)return null;
 const fleet=s.fleets.find(f=>f.id===c.fleet)||activeFleet(s),owner=s.worlds[c.planet].owner,enemyRace=c.kind==='invasion'?worldRace(s,c.planet):c.enemyKind<2?14:c.enemyKind===4?5:c.enemyKind===5?13:4;
 const profile=owner>0?s.realmStates[realmId(s,owner)]:null,defenders=c.kind==='invasion'?profile?.fleets.filter(f=>f.planet===c.planet&&!f.dispatch).flatMap(f=>f.ships).slice(0,10):undefined;
 const enemyUnits=defenders?.length?defenders:Array.from({length:Math.min(10,Math.max(2,Math.ceil(c.enemyPower/100)))},(_,i)=>({hull:Math.min(hulls.length-1,1+c.enemyKind*4+i)}));
 const battery=c.kind==='invasion'&&usableWorld(s,c.planet)&&s.worlds[c.planet].buildings.shield?s.worlds[c.planet].orbitalBattery:null;
 const scene:BattleScene={sides:[{id:'ours',color:'#83e0d1',units:fleet.ships.map(u=>({id:'our-'+u.id,hull:u.hull,race:s.race,weapon:battleWeapon(fleet.weapon),flagship:u.id===fleet.flagship,guard:c.mode==='guard'}))},{id:'enemy',color:'#ef9b9b',units:enemyUnits.map((u,i)=>({id:'enemy-'+i,hull:u.hull,race:enemyRace,weapon:battleWeapon(profile?.weapon??c.enemyKind),flagship:i===0}))}],orbital:c.kind==='invasion',battery:battery?{weapon:battery.weapon,level:battery.level}:undefined,salvo:c.salvo,progress:Math.min(1,(s.day-c.startDay+(s.paused?s.pausedFraction??0:fraction))/Math.max(1,c.doneDay-c.startDay))};
 const seconds=()=>Math.max(0,Math.min((c.doneDay-c.startDay)*DAY_MS/1000,(s.day-c.startDay+(s.paused?s.pausedFraction??0:sample.current.fraction+(performance.now()-sample.current.at)/DAY_MS))*DAY_MS/1000));
 return <BattleViewport key={c.id} scene={scene} seconds={seconds} paused={s.paused} labels={[{name:t('아군 함대')+' · '+fleet.ships.length,color:'#83e0d1'},{name:t(c.enemy),color:'#ef9b9b'}]} caption={s.paused?'시간 정지':'교전 진행 중 · 무장과 전술 적용'} label={`${c.enemy}와 실시간 교전 · 모든 함선 일러스트와 무장별 투사체`}/>;
}
export function PvpBattleAnimation({room,clock}:{room:PublicRoom;clock:number}){
 const sample=useRef({clock,at:0});useEffect(()=>{sample.current={clock,at:performance.now()};},[clock]);const t=useTranslator();
 const teams=pvpTeams(room.layout),weaponFor=(hull:number)=>hulls[hull]?.category==='bomber'?'missile' as const:battleWeapon(hull);
 const scene:BattleScene={sides:teams.map(team=>({id:team.id,color:team.color,units:room.players.filter(p=>p.team===team.id).map(p=>({id:p.id,hull:p.hull,race:p.race,weapon:weaponFor(p.hull),flagship:p.mine,destroyed:p.hp<=0,guard:p.guardUntil>room.tick}))})),progress:room.tick*2/180,shots:room.log.filter(e=>(e.kind==='shot'||e.kind==='skill'&&e.text.includes('집중 사격'))&&e.from&&e.to).map(e=>({from:e.from!,to:e.to!,weapon:weaponFor(room.players.find(p=>p.id===e.from)?.hull??0),at:e.tick*2,salvo:e.text.includes('집중')}))};
 // A short interpolation buffer lets authoritative shot events arrive before playback.
 const seconds=()=>Math.max(0,(sample.current.clock+(performance.now()-sample.current.at)-(room.startedAt??clock))/1000-2.6);
 return <BattleViewport scene={scene} seconds={seconds} paused={room.status!=='active'} labels={teams.map(team=>({name:t(pvpSideName(room,team.id)),color:team.color}))} caption="교전 진행 중 · 무장과 전술 적용" label={t('실시간 교전')}/>;
}
