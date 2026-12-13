'use client';
import {useEffect,useState} from 'react';
/** One presentation clock drives both the field and its commentary cue. */
export function usePlayFrame(stamp:string|number,duration:number,cuesOnly=false){
 const [frame,setFrame]=useState({stamp,progress:0});
 useEffect(()=>{if(cuesOnly){
   const cues=[.22,.6,.62,.88].map(progress=>window.setTimeout(()=>setFrame({stamp,progress}),duration*progress));
   return ()=>cues.forEach(id=>window.clearTimeout(id));
  }
  let raf=0;const start=performance.now();const tick=(now:number)=>{const progress=Math.min(1,(now-start)/Math.max(50,duration));setFrame({stamp,progress});if(progress<1)raf=requestAnimationFrame(tick);};setFrame({stamp,progress:0});raf=requestAnimationFrame(tick);return()=>cancelAnimationFrame(raf);},[stamp,duration,cuesOnly]);
 return frame.stamp===stamp?frame.progress:0;
}
