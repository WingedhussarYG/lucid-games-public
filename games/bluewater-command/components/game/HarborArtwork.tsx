'use client';

import Localised from '@/components/i18n/Localised';
import {useEffect,useMemo,useRef,useState,type CSSProperties} from 'react';
import type {Ship,PORTS} from '@/lib/naval';
import {harborArtwork} from '@/lib/harbor-artwork';
import {composeHarbor,harborPlacement} from '@/lib/harbor-compositor';

type Props={ship:Ship;port:typeof PORTS[number];thumbnail?:boolean};
// Finished pictures, so that returning to the port shows them at once.
const paintings=new Map<string,HTMLCanvasElement>();
function keepPainting(key:string,picture:HTMLCanvasElement){
 paintings.delete(key);paintings.set(key,picture);
 while(paintings.size>4)paintings.delete(paintings.keys().next().value!);
}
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
  let disposed=false,started=false,frame=0,timer=0,wait=0;
  let images:[HTMLImageElement,HTMLImageElement]|undefined;
  const draw=()=>{
   if(disposed||!images)return;
   const rect=node.getBoundingClientRect();if(rect.width<1||rect.height<1)return;
   // The harbour paintings are 1672 pixels wide; more pixels would not add detail.
   const resolution=Math.min(window.devicePixelRatio||1,2,1672/rect.width);
   const width=Math.round(rect.width*resolution),height=Math.round(rect.height*resolution);
   clearTimeout(timer);
   const pictureKey=`${key}:${width}x${height}`,ready=paintings.get(pictureKey);
   const show=(picture:HTMLCanvasElement)=>{
    if(target.width!==width)target.width=width;if(target.height!==height)target.height=height;
    const ctx=target.getContext('2d');if(!ctx)return;
    ctx.clearRect(0,0,width,height);ctx.drawImage(picture,0,0);setPainted(key);
   };
   if(ready){show(ready);return;}
   const surface=(w:number,h:number)=>{const made=document.createElement('canvas');made.width=w;made.height=h;return made;};
   const picture=surface(width,height),ctx=picture.getContext('2d');if(!ctx)return;
   // Painted a few milliseconds at a time: menus stay responsive meanwhile.
   const work=composeHarbor(ctx,images[0],images[1],art,width,height,surface);
   const paint=()=>{
    if(disposed)return;
    try{
     const until=performance.now()+9;let step=work.next();
     while(!step.done&&performance.now()<until)step=work.next();
     if(!step.done){timer=window.setTimeout(paint,0);return;}
    }catch{return;/* The static scene remains visible. */}
    if(!thumbnail)keepPainting(pictureKey,picture);
    show(picture);
   };
   paint();
  };
  const schedule=()=>{cancelAnimationFrame(frame);frame=requestAnimationFrame(draw);};
  // While a window is being dragged, wait until its size settles.
  const resized=()=>{clearTimeout(wait);wait=window.setTimeout(schedule,120);};
  const start=()=>{
   if(started)return;started=true;
   Promise.all([loadArtwork(background),loadArtwork(art.atlas.src)]).then(loaded=>{
    if(!disposed){images=loaded;schedule();}
   }).catch(()=>{/* A static scene remains visible if canvas or an asset fails. */});
  };
  const resize=typeof ResizeObserver!=='undefined'?new ResizeObserver(resized):null;
  resize?.observe(node);window.addEventListener('resize',resized);
  const visible=thumbnail&&typeof IntersectionObserver!=='undefined'?new IntersectionObserver(entries=>{
   if(entries.some(e=>e.isIntersecting)){start();visible?.disconnect();}
  },{rootMargin:'120px'}):null;
  if(visible)visible.observe(node);else start();
  return()=>{disposed=true;cancelAnimationFrame(frame);clearTimeout(timer);clearTimeout(wait);resize?.disconnect();visible?.disconnect();window.removeEventListener('resize',resized);};
 },[art,background,key,thumbnail]);
 const className=thumbnail?'harbor-artwork harbor-thumbnail':'harbor-illustration harbor-artwork';
 if(!art)return <Localised><img className={className} src={`/art/${port.art}.webp`} width={1672} height={941} alt={`${port.name} 정박 풍경`} loading={thumbnail?'lazy':'eager'} decoding="async"/></Localised>;
 const [x,y,w,h]=art.ship.frame,p=harborPlacement(art,1672,941);
 const profile=art.ship.waterlineProfile;
 const clipPath=profile?`polygon(0 0,100% 0,${profile.map((value,index)=>`${index/(profile.length-1)*100}% ${value}%`).reverse().join(',')})`:undefined;
 const placement:CSSProperties={width:`${p.shipWidth/1672*100}%`,aspectRatio:`${w}/${h}`,top:`${p.contactY/941*100+1.4}%`,transform:`translate(-50%,-${art.ship.waterline}%)`,filter:art.port.light,clipPath};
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
