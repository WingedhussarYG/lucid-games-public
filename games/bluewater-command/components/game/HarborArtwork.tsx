'use client';

import Localised from '@/components/i18n/Localised';
import {useEffect,useMemo,useRef,useState,type CSSProperties} from 'react';
import type {Ship,PORTS} from '@/lib/naval';
import {harborArtwork} from '@/lib/harbor-artwork';
import {drawHarbor,harborPlacement} from '@/lib/harbor-compositor';

type Props={ship:Ship;port:typeof PORTS[number];thumbnail?:boolean};
const imageCache=new Map<string,Promise<HTMLImageElement>>();
function loadArtwork(src:string){
 let promise=imageCache.get(src);
 if(!promise){
  promise=new Promise<HTMLImageElement>((resolve,reject)=>{
   const img=new Image();img.decoding='async';
   img.onload=()=>resolve(img);img.onerror=()=>{imageCache.delete(src);reject(new Error('Harbor artwork unavailable'));};
   img.src=src;
  });
  imageCache.set(src,promise);
  while(imageCache.size>12)imageCache.delete(imageCache.keys().next().value!);
 }
 return promise;
}

export default function HarborArtwork({ship,port,thumbnail=false}:Props){
 const art=useMemo(()=>harborArtwork(ship.id,port.id),[ship.id,port.id]);
 const host=useRef<HTMLDivElement>(null),canvas=useRef<HTMLCanvasElement>(null);
 const [painted,setPainted]=useState('');
 const key=`${ship.id}:${port.id}:${thumbnail}:${art?.atlas.src}:${art?.port.src}`;
 const background=art&&(thumbnail?art.port.thumbnail||art.port.src:art.port.src);
 useEffect(()=>{
  const node=host.current,target=canvas.current;
  if(!art||!node||!target||!background)return;
  let disposed=false,started=false,frame=0;
  let images:[HTMLImageElement,HTMLImageElement]|undefined;
  const draw=()=>{
   if(disposed||!images)return;
   const rect=node.getBoundingClientRect();if(rect.width<1||rect.height<1)return;
   const resolution=Math.min(window.devicePixelRatio||1,2,1920/rect.width);
   const width=Math.round(rect.width*resolution),height=Math.round(rect.height*resolution);
   if(target.width!==width)target.width=width;if(target.height!==height)target.height=height;
   const ctx=target.getContext('2d');if(!ctx)return;
   drawHarbor(ctx,images[0],images[1],art,width,height,(w,h)=>{
    const surface=document.createElement('canvas');surface.width=w;surface.height=h;return surface;
   });
   setPainted(key);
  };
  const schedule=()=>{cancelAnimationFrame(frame);frame=requestAnimationFrame(draw);};
  const start=()=>{
   if(started)return;started=true;
   Promise.all([loadArtwork(background),loadArtwork(art.atlas.src)]).then(loaded=>{
    if(!disposed){images=loaded;schedule();}
   }).catch(()=>{/* A static scene remains visible if canvas or an asset fails. */});
  };
  const resize=typeof ResizeObserver!=='undefined'?new ResizeObserver(schedule):null;
  resize?.observe(node);window.addEventListener('resize',schedule);
  const visible=thumbnail&&typeof IntersectionObserver!=='undefined'?new IntersectionObserver(entries=>{
   if(entries.some(e=>e.isIntersecting)){start();visible?.disconnect();}
  },{rootMargin:'120px'}):null;
  if(visible)visible.observe(node);else start();
  return()=>{disposed=true;cancelAnimationFrame(frame);resize?.disconnect();visible?.disconnect();window.removeEventListener('resize',schedule);};
 },[art,background,key,thumbnail]);
 const className=thumbnail?'harbor-artwork harbor-thumbnail':'harbor-illustration harbor-artwork';
 if(!art)return <Localised><img className={className} src={`/art/${port.art}.webp`} width={1672} height={941} alt={`${port.name} 정박 풍경`} loading={thumbnail?'lazy':'eager'} decoding="async"/></Localised>;
 const [x,y,w,h]=art.ship.frame,p=harborPlacement(art,1672,941);
 const profile=art.ship.waterlineProfile;
 const clipPath=profile?`polygon(0 0,100% 0,${profile.map((value,index)=>`${index/(profile.length-1)*100}% ${value}%`).reverse().join(',')})`:undefined;
 const placement:CSSProperties={width:`${p.shipWidth/1672*100}%`,aspectRatio:`${w}/${h}`,top:`${p.contactY/941*100}%`,transform:`translate(-50%,-${art.ship.waterline}%)`,filter:art.port.light,clipPath};
 const sprite:CSSProperties={width:`${art.atlas.width/w*100}%`,height:`${art.atlas.height/h*100}%`,left:`${-x/w*100}%`,top:`${-y/h*100}%`};
 return <Localised><div ref={host} className={className} role="img" aria-label={`${port.name}에 정박한 ${ship.name}`} data-harbor-ship={ship.id} data-harbor-port={port.id} data-painted={painted===key}>
  <div className="harbor-artboard harbor-static-fallback" aria-hidden="true">
   <img className="harbor-scene-background" src={background!} width={1672} height={941} alt="" loading={thumbnail?'lazy':'eager'} decoding="async"/>
   <div className="harbor-ship-frame" style={placement}>
    <img className="harbor-ship-atlas" src={art.atlas.src} style={sprite} width={art.atlas.width} height={art.atlas.height} alt="" loading={thumbnail?'lazy':'eager'} decoding="async" draggable={false}/>
   </div>
  </div>
  <canvas ref={canvas} className="harbor-composite" aria-hidden="true"/>
 </div></Localised>;
}
