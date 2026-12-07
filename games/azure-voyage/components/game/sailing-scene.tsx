'use client';
import {useUiLocale} from '@/components/i18n/locale-provider';
import {useEffect,useRef} from 'react';
import {activeHull,type Game} from '@/lib/game';
import {voyageMotion} from '@/lib/wind';
import type {GeoPoint} from '@/lib/sea-route';
import {knownPortIds} from '@/lib/port-knowledge';
import {SAILING_FPS,sailingResolution} from '@/lib/sailing-view';
import {sailingTrack,sternPosition,WAKE_LIFE_MS,WAKE_LIMIT,type WakeMark} from '@/lib/sailing-motion';
import {quarterBearing,quarterProject} from '@/lib/quarter-view';
import {drawShipModel} from './ship-model';
import {createSailingChart} from './sailing-chart';

// One geographic pose drives the bow, camera, water and wake. Only the faint
// wave shimmer varies with time; the sea surface never drifts across the land.
export function SailingScene({s,serverOffset,paused=false}:{s:Game;serverOffset:number;paused?:boolean}){
 const {t:uiText,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 const canvas=useRef<HTMLCanvasElement>(null),live=useRef({s,serverOffset,paused,uiText});live.current={s,serverOffset,paused,uiText};
 useEffect(()=>{
  const el=canvas.current,ctx=el?.getContext('2d',{alpha:false});if(!el||!ctx)return;
  let width=800,height=430,ratio=1,disposed=false,inView=true,timer:ReturnType<typeof setTimeout>|undefined,frame=0,visual=0,last=0,slowFrames=0,fps=SAILING_FPS;
  let track:ReturnType<typeof sailingTrack>|undefined,routeKey='',journeyKey='',lastState:Game|undefined,known:ReadonlySet<number>=new Set();
  let previousPosition:GeoPoint|undefined,lastEmission:GeoPoint|undefined,lastEmissionAt=0,marks:WakeMark[]=[],waterX=0,waterY=0;
  let gradient:CanvasGradient|undefined,ocean:CanvasPattern|null=null;
  const media=matchMedia('(prefers-reduced-motion: reduce)');
  const stop=()=>{clearTimeout(timer);timer=undefined;cancelAnimationFrame(frame);frame=0;};
  const wake=()=>{if(disposed||document.hidden||!inView||timer!==undefined||frame)return;frame=requestAnimationFrame(render);};
  const chart=createSailingChart(wake),effects=new Image();
  // The ocean tile is redrawn whenever a mobile browser may have discarded it.
  const makeOcean=()=>{if(disposed||!effects.complete||!effects.naturalWidth)return;const tile=document.createElement('canvas');tile.width=tile.height=220;tile.getContext('2d',{willReadFrequently:true})!.drawImage(effects,effects.width*.75,effects.height*.5,effects.width*.25,effects.height*.5,0,0,220,220);ocean=ctx.createPattern(tile,'repeat');wake();};effects.onload=makeOcean;effects.src='/images/sea-effects.webp';
  function resize(){const box=el!.getBoundingClientRect();width=Math.max(1,box.width);height=Math.max(1,box.height);const r=sailingResolution(width,height,devicePixelRatio||1);ratio=r.ratio;el!.width=r.width;el!.height=r.height;gradient=ctx!.createLinearGradient(0,0,width,height);gradient.addColorStop(0,'#23566b');gradient.addColorStop(.52,'#286b7b');gradient.addColorStop(1,'#15485e');previousPosition=undefined;wake();}
  const observer=new ResizeObserver(resize);observer.observe(el);resize();
  const visibility=()=>{stop();last=0;if(!document.hidden)wake();};const shown=()=>{if(!document.hidden)makeOcean();visibility();};document.addEventListener('visibilitychange',shown);
  const restored=()=>{makeOcean();previousPosition=undefined;wake();};el.addEventListener('contextrestored',restored);
  const intersection=new IntersectionObserver(([entry])=>{inView=entry.isIntersecting;visibility();},{threshold:0});intersection.observe(el);media.addEventListener('change',visibility);

  function render(stamp:number){
   frame=0;if(disposed||document.hidden||!inView)return;
   const started=performance.now(),{s,serverOffset,paused}=live.current,v=s.voyage;if(!v)return;
   const now=Date.now()+serverOffset,reduced=media.matches||paused,dt=last?Math.min(.1,(stamp-last)/1000):0;last=stamp;if(!reduced)visual+=dt;
   const motion=voyageMotion(v,now),identity=`${v.from}:${v.to}:${v.redirectedAt??0}:${v.windSeed??0}`;
   if(lastState!==s){
    const nextRoute=v.points.map(p=>p.join(',')).join(';');if(nextRoute!==routeKey){track=sailingTrack(v.points);routeKey=nextRoute;}
    const next=knownPortIds(s);if(next.size!==known.size||[...next].some(id=>!known.has(id)))known=next;lastState=s;
   }
   if(identity!==journeyKey){journeyKey=identity;marks=[];lastEmission=previousPosition=undefined;lastEmissionAt=0;}
   const center=track!.pose(motion.fraction,1).position,view=chart.prepare({center,width,height,from:v.from,to:v.to,knownPorts:known,translate:live.current.uiText});
   const pose=track!.pose(motion.fraction,view.longitudeScale),point=view.project(pose.position),hull=activeHull(s);
   const length=.6*Math.min(116,Math.max(82,width*.135))*(.82+Math.min(21,hull.tier)*.01),beam=length*.25,screenHeading=quarterBearing(pose.heading),screenLength=length*Math.hypot(...quarterProject(Math.cos(pose.heading),Math.sin(pose.heading)));
   const previous=previousPosition?view.project(previousPosition):point,pan=[previous[0]-point[0],previous[1]-point[1]];
   // Camera and sea use the same displacement, even at a turn or the date line.
   waterX=(waterX+pan[0])%220;waterY=(waterY+pan[1])%220;
   const distance=Math.hypot(pan[0],pan[1]),moving=!v.pausedAt&&motion.fraction<1&&distance>.001;
   const strength=Math.max(.3,Math.min(1,motion.speed/550));
   marks=marks.filter(m=>now-m.born<WAKE_LIFE_MS&&now>=m.born);
   if(distance>Math.max(width,height)*.6){marks=[];lastEmission=undefined;}
   if(moving&&now-lastEmissionAt>=85){
    const stern=sternPosition(pose.position,pose.heading,length*.48,view.scale,view.longitudeScale);
    const separation=lastEmission?view.project(lastEmission):null,at=view.project(stern);
    if(!separation||Math.hypot(separation[0]-at[0],separation[1]-at[1])>1){marks.push({point:stern,heading:pose.heading,born:now,strength});marks=marks.slice(-WAKE_LIMIT);lastEmission=stern;lastEmissionAt=now;}
   }
   previousPosition=pose.position;
   ctx!.setTransform(ratio,0,0,ratio,0,0);ctx!.fillStyle=gradient??'#23566b';ctx!.fillRect(0,0,width,height);
   if(ocean){ctx!.save();ctx!.translate(waterX,waterY);ctx!.globalAlpha=.17+Math.sin(visual*.7)*.009;ctx!.fillStyle=ocean;ctx!.fillRect(-220,-220,width+440,height+440);ctx!.restore();}

   // Foam is left in world space at the actual stern position and slowly
   // disperses. Turning the ship cannot rotate previously emitted water.
   ctx!.save();ctx!.globalCompositeOperation='screen';ctx!.lineCap='round';
   for(let i=1;i<marks.length;i++){
    const m=marks[i],age=(now-m.born)/WAKE_LIFE_MS,fade=(1-age)**1.7,a=view.project(marks[i-1].point),b=view.project(m.point);
    ctx!.strokeStyle=`rgba(170,216,206,${.13*fade*m.strength})`;ctx!.lineWidth=beam*(.18+age*.65);ctx!.beginPath();ctx!.moveTo(...a);ctx!.lineTo(...b);ctx!.stroke();
    if(i%2===0&&effects.complete&&effects.naturalWidth){ctx!.save();ctx!.translate(...b);ctx!.rotate(quarterBearing(m.heading));ctx!.globalAlpha=.2*fade*m.strength;ctx!.drawImage(effects,effects.width*.5,effects.height*.5,effects.width*.25,effects.height*.5,-12,-beam*(.45+age*.45),24,beam*(.9+age*.9));ctx!.restore();}
   }
   if(moving&&effects.complete&&effects.naturalWidth){ctx!.save();ctx!.translate(...point);ctx!.rotate(screenHeading);ctx!.globalAlpha=.25*strength;ctx!.drawImage(effects,0,0,effects.width/4,effects.height/2,-screenLength*.8,-beam*.85,screenLength*1.35,beam*1.7);ctx!.restore();}
   ctx!.restore();
   // Land occludes foam; harbors retain their existing map coordinates.
   view.draw(ctx!);
   drawShipModel(ctx!,hull,point[0],point[1],length,pose.heading,visual);
   ctx!.font='600 13px Lucid Noto Sans, Lucid Noto Sans SC, sans-serif';ctx!.fillStyle='#e3edde';ctx!.textAlign='right';ctx!.strokeStyle='#092731cc';ctx!.lineWidth=3;ctx!.strokeText('↗ '+live.current.uiText('북'),width-16,height-18);ctx!.fillText('↗ '+live.current.uiText('북'),width-16,height-18);ctx!.textAlign='start';
   if(performance.now()-started>14)slowFrames++;else slowFrames=Math.max(0,slowFrames-1);if(slowFrames>=12)fps=15;
   timer=setTimeout(()=>{timer=undefined;wake();},reduced?1000:Math.max(0,1000/fps-(performance.now()-started)));
  }
  wake();return()=>{disposed=true;stop();observer.disconnect();intersection.disconnect();document.removeEventListener('visibilitychange',shown);el.removeEventListener('contextrestored',restored);media.removeEventListener('change',visibility);effects.onload=null;chart.dispose();};
 },[]);
 return <canvas ref={canvas} className="maritime-canvas sailing-canvas" role="img" aria-label={uiText("쿼터뷰 항해 화면. 기함의 선수·선미와 측면이 실제 운항 방향에 따라 회전하며 지형과 같은 시점을 따릅니다. 지나온 물 위에 선미 항적이 남습니다.")}/>;
}
