'use client';
import {galaxyOf} from '@/lib/galaxy-data';
import {Localise} from './localisation';

import {useState} from 'react';
import {Navigation,Clock,Fuel} from 'lucide-react';

import {shipStats,journeyElapsed,journeyFuel,type State} from '@/lib/engine';
import {Bar,Btn,num} from './game-ui';
export function VoyageConsole({s,fraction,go}:{s:State;fraction:number;go:(tab:string)=>void}){const {planets,systems}=galaxyOf(s);const [open,setOpen]=useState(false),j=s.journey;if(!j)return null;const elapsed=journeyElapsed(s,fraction),left=Math.max(0,Math.ceil((j.days-elapsed)*10)),h=shipStats(s);return <Localise><section className="voyage-console"><div className="voyage-console-head"><Navigation size={23}/><div><b>{j.start?'항로 변경 지점':planets[j.from].name} → {planets[j.to].name}</b><span>{j.warp?'관문 도약':'성간 항해'} · {s.paused?'시간 정지':`${left}초 후 도착`}</span></div><Btn kind="secondary" onClick={()=>go('galaxy')}>행선지 변경</Btn><button className="text-button" onClick={()=>setOpen(!open)}>{open?'접기':'항해 상세'}</button></div><Bar label="항해 진행" value={elapsed} max={j.days}/>{open&&<div className="voyage-detail"><span><Clock size={16}/> 총 {Math.ceil(j.days*10)}초 · {j.distance} ly</span><span><Fuel size={16}/> 도착 시 연료 {num(Math.max(0,s.fuel-journeyFuel(s,j)))}</span><span>기함 {h.name} · 선체 {num(s.hp)}/{num(h.hp)}</span><p>{j.start?'항로 변경 지점 → ':''}{j.path.map(id=>systems[id].name).join(' → ')}</p></div>}</section></Localise>;}
