'use client';
import {useUiLocale} from '@/components/i18n/locale-provider';
import {MapFog} from './map-fog';
import {useEffect,useRef,useState} from 'react';
import type {Game} from '@/lib/game';
import {ports} from '@/lib/world';
import {portLabelColor,portLabelOutline} from '@/lib/nations';
import {dualName} from '@/lib/place-names';
import {investmentTier} from '@/lib/economy';
import {SeaLand} from './sea-land';
const constrain=(x:number,y:number,zoom:number)=>({x:Math.max(500/zoom,Math.min(1000-500/zoom,x)),y:Math.max(250/zoom,Math.min(500-250/zoom,y))});
export function InvestmentMap({s}:{s:Game}){
 const {t:uiText,m:uiMessage,locale:uiLocale,n:uiName,f:uiFormat}=useUiLocale();
 const ids=Object.keys(s.invested).map(Number).filter(i=>s.invested[i]>0&&ports[i]);
 const [selected,setSelected]=useState<number|null>(null),[zoom,setZoom]=useState(1),[center,setCenter]=useState({x:500,y:250});
 const svg=useRef<SVGSVGElement>(null),[pixelScale,setPixelScale]=useState(1);
 useEffect(()=>{const el=svg.current;if(!el)return;const resize=()=>setPixelScale(Math.max(1000/Math.max(1,el.clientWidth),500/Math.max(1,el.clientHeight)));const observer=new ResizeObserver(resize);observer.observe(el);resize();return()=>observer.disconnect();},[]);
 const drag=useRef<{id:number;x:number;y:number;cx:number;cy:number;scale:number}|null>(null);
 const p=selected===null?null:ports[selected],scale=pixelScale/zoom,c=constrain(center.x,center.y,zoom),view=`${c.x-500/zoom} ${c.y-250/zoom} ${1000/zoom} ${500/zoom}`;
 function changeZoom(next:number){const z=Math.max(1,Math.min(12,next));setZoom(z);setCenter(constrain(c.x,c.y,z));}
 return <section className="investment-map"><header><h3>{uiMessage("내 투자 항구 지도 · {0}곳",[ids.length])}</h3><div className="investment-map-tools" role="group" aria-label={uiText("투자 지도 배율")}><button type="button" aria-label={uiText("투자 지도 축소")} disabled={zoom<=1} onClick={()=>changeZoom(zoom/1.5)}>−</button><output aria-label={uiText("투자 지도 배율")}>{uiText(Math.round(zoom*100))}%</output><button type="button" aria-label={uiText("투자 지도 확대")} disabled={zoom>=12} onClick={()=>changeZoom(zoom*1.5)}>+</button><button type="button" onClick={()=>{setZoom(1);setCenter({x:500,y:250});}}>{uiText("세계 전체")}</button><button type="button" disabled={!p} onClick={()=>{if(p){setZoom(6);setCenter(constrain(p.x*10,p.y*5,6));}}}>{uiText("선택 항구 확대")}</button></div></header>
 <svg ref={svg} viewBox={view} tabIndex={0} aria-label={uiText("누적 투자 항구의 세계 위치 지도")} className={zoom>1?'can-pan':''} onKeyDown={e=>{if(e.target!==e.currentTarget)return;if(e.key==='+'||e.key==='='){e.preventDefault();changeZoom(zoom*1.5);}else if(e.key==='-'){e.preventDefault();changeZoom(zoom/1.5);}else if(['ArrowLeft','ArrowRight','ArrowUp','ArrowDown'].includes(e.key)){e.preventDefault();setCenter(constrain(c.x+(e.key==='ArrowLeft'?-60:e.key==='ArrowRight'?60:0)/zoom,c.y+(e.key==='ArrowUp'?-60:e.key==='ArrowDown'?60:0)/zoom,zoom));}}} onPointerDown={e=>{if(zoom<=1||e.button!==0||(e.target as Element).closest('[data-investment-port]'))return;const matrix=e.currentTarget.getScreenCTM();if(!matrix)return;drag.current={id:e.pointerId,x:e.clientX,y:e.clientY,cx:c.x,cy:c.y,scale:matrix.a};e.currentTarget.setPointerCapture(e.pointerId);}} onPointerMove={e=>{const d=drag.current;if(!d||d.id!==e.pointerId)return;setCenter(constrain(d.cx-(e.clientX-d.x)/d.scale,d.cy-(e.clientY-d.y)/d.scale,zoom));}} onPointerUp={()=>{drag.current=null;}} onPointerCancel={()=>{drag.current=null;}} onLostPointerCapture={()=>{drag.current=null;}}>
 <rect width="1000" height="500" fill="#12333e"/><SeaLand/>{uiText(!s.sandbox&&<MapFog cells={s.exploredCells}/>)}{ids.map(id=>{const q=ports[id];return <g key={id} data-investment-port={id} role="button" tabIndex={0} aria-pressed={selected===id} aria-label={uiFormat("{0} 투자 {1} 두카트",[dualName(q),s.invested[id].toLocaleString(uiLocale)])} onClick={()=>setSelected(id)} onKeyDown={e=>{if(e.key==='Enter'||e.key===' '){e.preventDefault();setSelected(id);}}}><circle cx={q.x*10} cy={q.y*5} r={(id===selected?9:6)*scale} fill={id===selected?'#8ff3db':'#ebc67d'} stroke="#122f3b" strokeWidth={scale*2}/><circle cx={q.x*10} cy={q.y*5} r={17*scale} fill="transparent"/><text x={q.x*10+8*scale} y={q.y*5-7*scale} fill={portLabelColor(id)} stroke={portLabelOutline(id)} strokeWidth={3*scale} paintOrder="stroke" fontSize={14*scale}>{uiText(dualName(q))}</text></g>;})}</svg>
 {uiText(p?<p><b>{uiText(dualName(p))}</b>{uiMessage(" · {0} · 투자 {1} D · 혜택 {2}단계",[p.region,s.invested[p.id].toLocaleString(uiLocale),investmentTier(s,p.id)])}</p>:<p>{uiText(ids.length?'항구를 선택하면 투자액을 확인합니다. +/−로 확대·축소하고 지도를 드래그해 이동하세요.':'투자한 항구가 생기면 지도에 표시됩니다. +/−로 확대·축소할 수 있습니다.')}</p>)}</section>;
}
