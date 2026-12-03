'use client';
import {useEffect,useRef} from 'react';
import {cityCulture,paintCityTraffic,type CityQuality} from '@/lib/city-scene';
// A single shared sprite atlas. A hidden tab, offscreen panel, still preference or
// reduced-motion setting owns no running animation frame loop.
let residents:Promise<HTMLImageElement>|undefined;
const loadResidents=()=>residents??=new Promise((resolve,reject)=>{const img=new Image();img.onload=()=>resolve(img);img.onerror=()=>{residents=undefined;reject(Error('City sprites unavailable'));};img.src='/surface/residents.webp';});
export function AnimatedCity({race,paused,quality}:{race:number;paused:boolean;quality:CityQuality}){
 const ref=useRef<HTMLCanvasElement>(null),culture=cityCulture(race);
 useEffect(()=>{
  const canvas=ref.current;if(!canvas)return;const ctx=canvas.getContext('2d');if(!ctx)return;
  let disposed=false,frame=0,last=0,elapsed=0,visible=true,atlas:HTMLImageElement|undefined;
  const reduced=matchMedia('(prefers-reduced-motion: reduce)'),width=()=>canvas.clientWidth,height=()=>canvas.clientHeight;
  const draw=()=>{if(!atlas||!width())return;ctx.clearRect(0,0,canvas.width,canvas.height);ctx.save();ctx.scale(canvas.width/width(),canvas.height/height());paintCityTraffic(ctx,atlas,culture,elapsed,quality,width(),height());ctx.restore();};
  const allowed=()=>!disposed&&!paused&&quality!=='still'&&!reduced.matches&&visible&&!document.hidden;
  const tick=(time:number)=>{frame=0;if(!allowed())return;const interval=quality==='economy'?1000/15:1000/24;if(time-last>=interval){elapsed+=last?Math.min(.1,(time-last)/1000):0;last=time;draw();}frame=requestAnimationFrame(tick);};
  const sync=()=>{cancelAnimationFrame(frame);frame=0;last=0;draw();if(allowed()&&atlas)frame=requestAnimationFrame(tick);};
  const resize=()=>{const ratio=Math.min(devicePixelRatio||1,quality==='economy'?1:1.5,1400/Math.max(1,width()));canvas.width=Math.max(1,Math.round(width()*ratio));canvas.height=Math.max(1,Math.round(height()*ratio));draw();};
  const observer=new IntersectionObserver(entries=>{visible=entries[0].isIntersecting;sync();},{threshold:.01});observer.observe(canvas);
  const dimensions=new ResizeObserver(resize);dimensions.observe(canvas);
  reduced.addEventListener('change',sync);document.addEventListener('visibilitychange',sync);
  void loadResidents().then(img=>{if(disposed)return;atlas=img;resize();sync();}).catch(()=>{/* The static city and all facility controls remain available. */});
  return()=>{disposed=true;cancelAnimationFrame(frame);observer.disconnect();dimensions.disconnect();reduced.removeEventListener('change',sync);document.removeEventListener('visibilitychange',sync);};
 },[culture,paused,quality]);
 return <div className="animated-city" aria-hidden="true" style={{backgroundImage:`url(/surface/${culture}.webp)`}}><canvas ref={ref}/></div>;
}
