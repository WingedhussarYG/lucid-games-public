'use client';
import {Localise} from './localisation';

import {Button} from '@/components/ui/button';
import {Select,SelectContent,SelectItem,SelectTrigger,SelectValue} from '@/components/ui/select';
import {Progress} from '@/components/ui/progress';
import type {ReactNode} from 'react';
import type {Action,State} from '@/lib/engine';
import {factionsFor,realmColor} from '@/lib/polity';
export type Run=(a:Action)=>Promise<boolean>;
export type PlayProps={s:State;run:Run;busy:boolean};
export const num=(n:number)=>Math.floor(n).toLocaleString('ko-KR');
export const ownerName=(s:State,owner:number)=>owner<0?'독립 행성':owner===0?s.name:factionsFor(s)[owner-1]?.name||'소멸한 세력';
export const ownerColor=realmColor;
export function Btn({children,onClick,disabled=false,kind='',className=''}:{children:ReactNode;onClick:()=>void;disabled?:boolean;kind?:string;className?:string}){return <Localise><Button className={`action ${kind} ${className}`} disabled={disabled} onClick={onClick}>{children}</Button></Localise>}
export function Choice({value,onChange,options,label,className=''}:{value:string;onChange:(value:string)=>void;options:{value:string;label:string}[];label:string;className?:string}){return <Localise><Select value={value} onValueChange={onChange}><SelectTrigger aria-label={label} className={`choice ${className}`}><SelectValue placeholder={label}/></SelectTrigger><SelectContent position="popper">{options.map(o=><SelectItem key={o.value} value={o.value}>{o.label}</SelectItem>)}</SelectContent></Select></Localise>}
export function Bar({value,max,label}:{value:number;max:number;label:string}){return <Localise><div className="bar-wrap"><div><span>{label}</span><b>{num(value)} / {num(max)}</b></div><Progress aria-label={label} value={Math.min(100,Math.max(0,value/Math.max(1,max)*100))}/></div></Localise>}
export function Panel({children,title,extra,className=''}:{children:ReactNode;title?:ReactNode;extra?:ReactNode;className?:string}){return <Localise><section className={`panel ${className}`}>{title&&<header className="panel-head"><h2>{title}</h2>{extra}</header>}{children}</section></Localise>}
export function Metric({label,value,note}:{label:string;value:ReactNode;note?:string}){return <Localise><div className="metric"><span>{label}</span><strong>{value}</strong>{note&&<small>{note}</small>}</div></Localise>}
