'use client';
import { launchMode, acceptsSlotMode, assureSlotMode } from '@/lib/portable-mode';

import {HttpError,requestJson} from './http-json';
import {useCallback,useEffect,useRef,useState} from 'react';
import type {Command,CreateOptions,Game} from './types';
import type {CloudSlot} from './cloud-types';
import {modView} from './mod-hooks';
type ApiData={error?:string;game:Game;slot:CloudSlot;slots:CloudSlot[];account:Account};
export type Account={displayName:string;isDeveloper:boolean};
async function request(url:string,options:RequestInit={}){return requestJson<ApiData>(url,{...options,headers:{'content-type':'application/json','x-pit-save':'1',...(options.headers??{})}},!options.method||options.method==='GET'||options.method==='POST'&&/^\/api\/saves\/[1-5]\/command$/.test(url)?3:0);}
export async function readCareerConnection(activeSlot?:number,requestedSlot?:number){
 const data=await request('/api/saves');
 const eligible=data.slots.filter(acceptsSlotMode);
 const recent=eligible.find(s=>s.slot===activeSlot)??eligible.find(s=>s.slot===requestedSlot&&s.mode==='owner')??[...eligible].sort((a,b)=>b.savedAt.localeCompare(a.savedAt))[0];
 return {account:data.account,slots:data.slots,loaded:recent?await request(`/api/saves/${recent.slot}`):null};
}
export function useCareers(){
 const [g,setG]=useState<Game|null>(null),[active,setActive]=useState<CloudSlot|null>(null),[slots,setSlots]=useState<CloudSlot[]>([]),[account,setAccount]=useState<Account|null>(null),[ready,setReady]=useState(false),[authRequired,setAuthRequired]=useState(false),[busy,setBusy]=useState(false),[error,setError]=useState(''),[problem,setProblem]=useState('');
 const ref=useRef({g,active});ref.current={g,active};const locked=useRef(false),connection=useRef(0);
 const failure=useCallback((e:unknown)=>{if(e instanceof HttpError&&e.status===401){setAuthRequired(true);setError('');}else setProblem((e as Error).message);},[]);
 const adopt=useCallback((data:{game:Game;slot:CloudSlot})=>{assureSlotMode(data.slot);data={...data,game:modView(data.game)};setG(data.game);setActive(data.slot);ref.current={g:data.game,active:data.slot};setSlots(old=>[...old.filter(s=>s.slot!==data.slot.slot),data.slot].sort((a,b)=>a.slot-b.slot));setProblem('');setError('');setAuthRequired(false);},[]);
 const reconnect=useCallback(async()=>{
  if(locked.current)return;const token=++connection.current;locked.current=true;setBusy(true);setReady(false);setError('');setProblem('');
  try{
   const requested=Number(new URLSearchParams(window.location.search).get('empireSlot'));
   const data=await readCareerConnection(ref.current.active?.slot,requested);
   if(token!==connection.current)return;
   setAccount(data.account);setSlots(data.slots);setAuthRequired(false);
   if(data.loaded)adopt(data.loaded);else{setG(null);setActive(null);ref.current={g:null,active:null};}
  }catch(e){if(token===connection.current){if(e instanceof HttpError&&e.status===401)setAuthRequired(true);else{setAuthRequired(false);setError((e as Error).message);}}}
  finally{if(token===connection.current){locked.current=false;setBusy(false);setReady(true);}}
 },[adopt]);
 useEffect(()=>{void reconnect();return()=>{connection.current++;locked.current=false;};},[reconnect]);
 const load=useCallback(async(slot:number)=>{if(locked.current)return;locked.current=true;setBusy(true);try{adopt(await request(`/api/saves/${slot}`));}catch(e){failure(e);throw e;}finally{locked.current=false;setBusy(false);}},[adopt,failure]);
 const command=useCallback(async(cmd:Command)=>{if(locked.current)throw Error('이전 요청이 처리 중입니다.');const slot=ref.current.active;if(!slot)throw Error('커리어를 선택하세요.');locked.current=true;setBusy(true);try{const data=await request(`/api/saves/${slot.slot}/command`,{method:'POST',headers:{'if-match':slot.revision},body:JSON.stringify(cmd)});adopt(data);return data.game as Game;}catch(e){if(e instanceof HttpError&&e.status===409){try{adopt(await request(`/api/saves/${slot.slot}`));}catch{}}failure(e);throw e;}finally{locked.current=false;setBusy(false);}},[adopt,failure]);
 const create=async(options:CreateOptions,slot?:number)=>{if(locked.current)return;locked.current=true;setBusy(true);try{adopt(await request('/api/saves'+(slot?`?slot=${slot}`:''),{method:'POST',body:JSON.stringify(options)}));}catch(e){failure(e);throw e;}finally{locked.current=false;setBusy(false);}};
 const remove=async(slot:CloudSlot)=>{assureSlotMode(slot);if(locked.current)return;locked.current=true;setBusy(true);try{await request(`/api/saves/${slot.slot}`,{method:'DELETE',headers:{'if-match':slot.revision}});setAuthRequired(false);setSlots(s=>s.filter(x=>x.slot!==slot.slot));if(ref.current.active?.slot===slot.slot){setG(null);setActive(null);ref.current={g:null,active:null};}}catch(e){failure(e);throw e;}finally{locked.current=false;setBusy(false);}};
 return {g,active,slots,account,ready,authRequired,busy,error,problem,command,create,remove,load,reconnect};
}
export type Careers=ReturnType<typeof useCareers>;
