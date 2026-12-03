'use client';
import Localised from '@/components/i18n/Localised';

import NationFlag from './NationFlag';
import {useEffect,useRef} from 'react';
import {Check,TriangleAlert,Crosshair} from 'lucide-react';
import {type Ship,NATIONS,CLASSES,type ClassId} from '@/lib/naval';
import {CLASS_GUIDES,NATION_GUIDES,hasWeapon,WEAPON_NAMES,type WeaponId} from '@/lib/systems';
import {drawHull,shipModel} from '@/lib/ship-model';
import {drawQuarterHull} from '@/lib/ship-quarter';
export function ClassBadge({classId}:{classId:ClassId}){return <Localised><svg viewBox="0 0 32 28" aria-hidden="true" className="class-badge" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">{classId==='SS'?<><path d="M6 8h20a5 5 0 0 1 0 10H6A5 5 0 0 1 6 8Z"/><path d="M13 8V4h7v4M4 13h24M16 18v5"/></>:classId==='CV'?<><path d="M16 3v23M3 12l13-5 13 5M8 21l8-3 8 3"/><path d="M3 12v5l13-3 13 3v-5"/></>:<><path d="m16 3 11 9-11 12L5 12Z"/>{classId==='BB'?<path d="M10 9h12M9 13h14M12 17h8"/>:classId==='CA'?<path d="M10 10h12M10 15h12"/>:classId==='DD'?<path d="M10 12h12"/>:<path d="M12 12h8M16 9v6"/>}</>}</svg></Localised>;}
export function ShipPreview({ship}:{ship:Ship}){
 const ref=useRef<HTMLCanvasElement>(null);
 useEffect(()=>{const el=ref.current!;const draw=()=>{const {width,height}=el.getBoundingClientRect();el.width=width*devicePixelRatio;el.height=height*devicePixelRatio;const c=el.getContext('2d')!;c.scale(devicePixelRatio,devicePixelRatio);c.clearRect(0,0,width,height);c.strokeStyle='#688e9c20';c.lineWidth=1;for(let x=16;x<width;x+=24){c.beginPath();c.moveTo(x,0);c.lineTo(x,height);c.stroke();}for(let y=8;y<height;y+=24){c.beginPath();c.moveTo(0,y);c.lineTo(width,y);c.stroke();}c.translate(width/2,height/2+(ship.designId?16:0));const scale=Math.min((width-60)/shipModel(ship).length,ship.designId?2.9:3.4);c.scale(scale,scale);if(ship.designId)drawQuarterHull(c,ship,-Math.PI/4,{screenLength:shipModel(ship).length*scale});else drawHull(c,ship);};draw();const ro=new ResizeObserver(draw);ro.observe(el);return()=>ro.disconnect();},[ship]);
 return <Localised><div className="ship-model-preview"><canvas ref={ref} aria-label={`${ship.name}의 갑판·무장 배치를 표현한 게임 모델`}/><span><ClassBadge classId={ship.classId}/>{CLASSES[ship.classId].name} · {ship.english}</span></div></Localised>;
}
export function ShipGuidance({ship}:{ship:Ship}){const cls=CLASS_GUIDES[ship.classId],nation=NATION_GUIDES[ship.nation];return <Localised><section className="ship-guidance"><div className="guidance-heading"><h3>운용 특성</h3><span>게임 내 성능 기준</span></div><div className="guidance-grid"><article><h4><NationFlag nation={ship.nation}/> {NATIONS[ship.nation].name}</h4><p><Check size={15}/><span>{nation.strength}</span></p><p><TriangleAlert size={15}/><span>{nation.weakness}</span></p></article><article><h4><ClassBadge classId={ship.classId}/>{CLASSES[ship.classId].name}</h4><p><Check size={15}/><span>{cls.strength}</span></p><p><TriangleAlert size={15}/><span>{cls.weakness}</span></p></article></div><p className="tactic-note"><Crosshair size={16}/>{cls.tactic}</p><div className="ship-armaments"><span>탑재 무장</span>{WEAPON_NAMES.map((n,w)=>hasWeapon(ship,w as WeaponId)&&<b key={n}>{n}</b>)}</div></section></Localised>;}
