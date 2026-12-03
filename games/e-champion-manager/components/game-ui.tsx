"use client";
import {currentLocale} from './language-provider';
import {UserRound} from 'lucide-react';
import {Select,SelectContent,SelectItem,SelectTrigger,SelectValue} from '@/components/ui/select';
import {club,shortOf} from '@/lib/catalog';
import {hero,HERO_SHEETS} from '@/lib/heroes';
import type {Player} from '@/lib/types';
export function Choice({value,onChange,options,label,disabled=false}:{value:string;onChange:(v:string)=>void;options:{value:string;label:string}[];label:string;disabled?:boolean}){return <Select value={value||'none'} onValueChange={onChange} disabled={disabled}><SelectTrigger aria-label={label} className="choice"><SelectValue placeholder={label}/></SelectTrigger><SelectContent>{options.map(o=><SelectItem key={o.value} value={o.value||'none'}>{o.label}</SelectItem>)}</SelectContent></Select>}
export function Badge({children,tone=''}:{children:React.ReactNode;tone?:string}){return <span className={'tag '+tone}>{children}</span>}
export function Emblem({id,size=36}:{id:string;size?:number}){const c=club(id);return c?.logo?<img className="emblem" src={c.logo} alt={c.short} width={size} height={size}/>:<span className="national-emblem" style={{width:size,height:size}}>{shortOf(id)}</span>}
export function Portrait({p,large=false}:{p?:Player;large?:boolean}){return <div className={'portrait '+(large?'large':'')}><UserRound aria-label={p?.handle||'선수'}/></div>;}
export function HeroIcon({id,size=44}:{id:string;size?:number}){const h=hero(id);if(!h)return <span className="hero-icon empty" style={{width:size,height:size}}>?</span>;const sheet=HERO_SHEETS[h.sheet||'original'];return <span role="img" aria-label={h.name} className="hero-icon" style={{width:size,height:size,backgroundImage:`url(${sheet.src})`,backgroundSize:`${sheet.columns*100}% ${sheet.rows*100}%`,backgroundPosition:`${h.icon%sheet.columns/(sheet.columns-1)*100}% ${Math.floor(h.icon/sheet.columns)/(sheet.rows-1)*100}%`}}/>}
export function Rating({n}:{n:number}){return <b className={'rating '+(n>=75?'high':n>=65?'mid':'low')}>{Math.round(n)}</b>}
export const usd=(n:number)=>new Intl.NumberFormat(currentLocale(),{style:'currency',currency:'USD',maximumFractionDigits:0}).format(n);
export const compact=(n:number)=>n>=1000000?'$'+(n/1000000).toFixed(2)+'M':n>=1000?'$'+(n/1000).toFixed(0)+'K':usd(n);
export const clock=(n:number)=>Math.floor(n/60).toString().padStart(2,'0')+':'+(n%60).toString().padStart(2,'0');
export function Empty({children}:{children:React.ReactNode}){return <div className="empty-state">{children}</div>}
