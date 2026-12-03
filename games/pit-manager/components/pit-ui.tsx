'use client';
import {useId} from 'react';
import {Select,SelectContent,SelectItem,SelectTrigger,SelectValue} from '@/components/ui/select';
import {AlertDialog,AlertDialogAction,AlertDialogCancel,AlertDialogContent,AlertDialogDescription,AlertDialogFooter,AlertDialogHeader,AlertDialogTitle,AlertDialogTrigger} from '@/components/ui/alert-dialog';
import {Button} from '@/components/ui/button';
import {Progress} from '@/components/ui/progress';
import {TYRES} from '@/lib/data';
import type {Command,Tyre} from '@/lib/types';
export type Act=(cmd:Command,message?:string)=>void;
export function Panel({children,className=''}:{children:React.ReactNode;className?:string}){return <section className={`panel ${className}`}>{children}</section>;}
export function Pick({label,value,options,onChange,disabled=false}:{label:string;value:string;options:{value:string;label:string}[];onChange:(value:string)=>void;disabled?:boolean}){const id=useId();return <div className="space-y-2 min-w-0"><label htmlFor={id} className="small muted">{label}</label><Select value={value} onValueChange={onChange} disabled={disabled}><SelectTrigger id={id} aria-label={label} className="w-full h-10"><SelectValue/></SelectTrigger><SelectContent>{options.map(o=><SelectItem value={o.value} key={o.value}>{o.label}</SelectItem>)}</SelectContent></Select></div>;}
export function Stat({label,value,sub}:{label:string;value:React.ReactNode;sub?:string}){return <div className="stat"><span className="small muted">{label}</span><strong>{value}</strong>{sub&&<span className="small muted">{sub}</span>}</div>;}
export function Meter({label,value}:{label:string;value:number}){return <div className="space-y-2"><div className="row justify-between small"><span className="muted">{label}</span><b className="mono">{value.toFixed(0)}</b></div><Progress value={value} className="h-1.5"/></div>;}
export function TyreBadge({tyre}:{tyre:Tyre}){return <span className="tyre" style={{color:TYRES[tyre].color}} title={TYRES[tyre].name}>{tyre}</span>;}
export function Confirm({label,title,description,onConfirm,disabled=false,destructive=false}:{label:string;title:string;description:string;onConfirm:()=>void;disabled?:boolean;destructive?:boolean}){return <AlertDialog><AlertDialogTrigger asChild><Button variant={destructive?'destructive':'outline'} disabled={disabled}>{label}</Button></AlertDialogTrigger><AlertDialogContent><AlertDialogHeader><AlertDialogTitle>{title}</AlertDialogTitle><AlertDialogDescription>{description}</AlertDialogDescription></AlertDialogHeader><AlertDialogFooter><AlertDialogCancel>취소</AlertDialogCancel><AlertDialogAction onClick={onConfirm}>확인</AlertDialogAction></AlertDialogFooter></AlertDialogContent></AlertDialog>;}
