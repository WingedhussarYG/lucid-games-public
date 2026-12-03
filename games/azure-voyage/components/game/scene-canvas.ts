'use client';
import {useEffect,useRef} from 'react';
import {ANIMATION_FPS,animationResolution} from '../../lib/quarter-view.ts';
export type SceneImage={source:CanvasImageSource;width:number;height:number};
export type SceneImages=(src:string)=>SceneImage|null;
export type SceneDraw=(ctx:CanvasRenderingContext2D,width:number,height:number,images:SceneImages,reduced:boolean)=>void;
// Stop scheduling while hidden/offscreen. Slow devices reduce only rendering,
// never server clocks or game simulation. One bounded surface per encounter.
export function useSceneCanvas(draw:SceneDraw,sources:string[],reduced=false){
 const canvas=useRef<HTMLCanvasElement>(null),live=useRef({draw,reduced});live.current={draw,reduced};
 const assetKey=sources.join('|');
 useEffect(()=>{
  const el=canvas.current,ctx=el?.getContext('2d',{alpha:false});if(!el||!ctx)return;
  let width=800,height=450,ratio=1,frame=0,timer:ReturnType<typeof setTimeout>|undefined,disposed=false,inView=true,slow=0,fps=ANIMATION_FPS;
  const media=matchMedia('(prefers-reduced-motion: reduce)'),images=new Map<string,HTMLImageElement>();
  const stop=()=>{cancelAnimationFrame(frame);frame=0;clearTimeout(timer);timer=undefined;};
  const wake=()=>{if(!disposed&&!document.hidden&&inView&&!frame&&timer===undefined)frame=requestAnimationFrame(render);};
  for(const src of assetKey.split('|').filter(Boolean)){const img=new Image();img.onload=wake;img.src=src;images.set(src,img);}
  const getImage:SceneImages=src=>{const img=images.get(src);return img?.complete&&img.naturalWidth?{source:img,width:img.naturalWidth,height:img.naturalHeight}:null;};
  const resize=()=>{const box=el.getBoundingClientRect();width=Math.max(1,box.width);height=Math.max(1,box.height);const r=animationResolution(width,height,devicePixelRatio||1);ratio=r.ratio;el.width=r.width;el.height=r.height;wake();};
  function render(){frame=0;if(disposed||document.hidden||!inView)return;const start=performance.now(),quiet=media.matches||live.current.reduced;ctx!.setTransform(ratio,0,0,ratio,0,0);live.current.draw(ctx!,width,height,getImage,quiet);const cost=performance.now()-start;slow=cost>14?slow+1:Math.max(0,slow-1);if(slow>=12)fps=15;timer=setTimeout(()=>{timer=undefined;wake();},quiet?1000:Math.max(0,1000/fps-cost));}
  const visibility=()=>{stop();wake();};
  const observer=new ResizeObserver(resize);observer.observe(el);resize();
  const intersection=new IntersectionObserver(([entry])=>{inView=entry.isIntersecting;visibility();});intersection.observe(el);
  document.addEventListener('visibilitychange',visibility);media.addEventListener('change',visibility);wake();
  return()=>{disposed=true;stop();observer.disconnect();intersection.disconnect();document.removeEventListener('visibilitychange',visibility);media.removeEventListener('change',visibility);for(const img of images.values())img.onload=null;images.clear();};
 },[assetKey]);
 return canvas;
}
