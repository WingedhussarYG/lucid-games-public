'use client';
import {useEffect,useRef,useState,type PointerEvent as ReactPointerEvent,type KeyboardEvent as ReactKeyboardEvent} from 'react';
import {clampMapView,zoomMapAt,type MapView} from '@/lib/map-view';

export function useMapView(){
 const svg=useRef<SVGSVGElement>(null),[view,setView]=useState<MapView>({zoom:1,focus:{x:500,y:365}}),current=useRef(view),pointers=useRef(new Map<number,{x:number;y:number}>()),dragged=useRef(false);
 const change=(next:MapView)=>{current.current=clampMapView(next);setView(current.current);};
 const toWorld=(x:number,y:number)=>{const matrix=svg.current?.getScreenCTM();return matrix?new DOMPoint(x,y).matrixTransform(matrix.inverse()):current.current.focus;};
 const zoomAt=(factor:number,x?:number,y?:number)=>change(zoomMapAt(current.current,current.current.zoom*factor,x===undefined?current.current.focus:toWorld(x,y!)));
 useEffect(()=>{
  const node=svg.current;if(!node)return;
  const wheel=(e:WheelEvent)=>{e.preventDefault();zoomAt(Math.exp(-Math.max(-200,Math.min(200,e.deltaY))*.0025),e.clientX,e.clientY);};
  node.addEventListener('wheel',wheel,{passive:false});return()=>node.removeEventListener('wheel',wheel);
 },[]);
 const centre=()=>{const p=[...pointers.current.values()];return {x:p.reduce((n,v)=>n+v.x,0)/p.length,y:p.reduce((n,v)=>n+v.y,0)/p.length,d:p.length===2?Math.hypot(p[0].x-p[1].x,p[0].y-p[1].y):0};};
 const down=(e:ReactPointerEvent<SVGSVGElement>)=>{if(e.pointerType==='mouse'&&e.button!==0)return;if(!pointers.current.size)dragged.current=false;pointers.current.set(e.pointerId,{x:e.clientX,y:e.clientY});};
 const move=(e:ReactPointerEvent<SVGSVGElement>)=>{
  if(!pointers.current.has(e.pointerId))return;
  const before=centre(),old=pointers.current.get(e.pointerId)!;
  if(!dragged.current&&pointers.current.size===1&&Math.hypot(old.x-e.clientX,old.y-e.clientY)<5)return;
  dragged.current=true;e.currentTarget.setPointerCapture(e.pointerId);e.preventDefault();
  pointers.current.set(e.pointerId,{x:e.clientX,y:e.clientY});const after=centre(),matrix=e.currentTarget.getScreenCTM();if(!matrix)return;
  const focus={x:current.current.focus.x-(after.x-before.x)/matrix.a,y:current.current.focus.y-(after.y-before.y)/matrix.d};
  change({...current.current,focus});if(before.d>0&&after.d>0)zoomAt(after.d/before.d,after.x,after.y);
 };
 const up=(e:ReactPointerEvent<SVGSVGElement>)=>{pointers.current.delete(e.pointerId);if(e.currentTarget.hasPointerCapture(e.pointerId))e.currentTarget.releasePointerCapture(e.pointerId);};
 const key=(e:ReactKeyboardEvent<SVGSVGElement>)=>{
  if(['+','=','-','Home','ArrowLeft','ArrowRight','ArrowUp','ArrowDown'].includes(e.key))e.preventDefault();
  if(e.key==='+'||e.key==='=')zoomAt(1.25);else if(e.key==='-')zoomAt(.8);else if(e.key==='Home')change({zoom:1,focus:{x:500,y:365}});
  else {const step=80/current.current.zoom,delta:Record<string,number[]>={ArrowLeft:[-step,0],ArrowRight:[step,0],ArrowUp:[0,-step],ArrowDown:[0,step]};if(delta[e.key])change({...current.current,focus:{x:current.current.focus.x+delta[e.key][0],y:current.current.focus.y+delta[e.key][1]}});}
 };
 return {...view,setFocus:(focus:MapView['focus'])=>change({...current.current,focus}),zoomBy:zoomAt,fit:()=>change({zoom:1,focus:{x:500,y:365}}),props:{ref:svg,tabIndex:0,onPointerDown:down,onPointerMove:move,onPointerUp:up,onPointerCancel:up,onLostPointerCapture:up,onKeyDown:key,onClickCapture:(e:React.MouseEvent)=>{if(dragged.current){e.preventDefault();e.stopPropagation();}},onDoubleClick:(e:React.MouseEvent)=>zoomAt(1.5,e.clientX,e.clientY)}};
}
