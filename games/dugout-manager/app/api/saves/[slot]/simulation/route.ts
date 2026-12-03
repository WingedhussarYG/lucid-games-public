import {json,slotNumber,withSaveAccount} from '@/lib/save-api';
import {SaveError} from '@/lib/save-store';
import {SimulationStore} from '@/lib/simulation-store';
import type {SimPeriod} from '@/lib/simulation-types';
export const dynamic='force-dynamic';
type Context={params:Promise<{slot:string}>};
export async function GET(request:Request,context:Context){return withSaveAccount(request,async(store,user)=>json({simulation:await new SimulationStore(store,user.userId,slotNumber((await context.params).slot),user.isDeveloper).status()}));}
export async function POST(request:Request,context:Context){return withSaveAccount(request,async(store,user)=>{
 const reader=request.body?.getReader();if(!reader)throw new SaveError(400,'진행 요청이 비어 있습니다.');let body='',size=0;const decoder=new TextDecoder();try{for(;;){const {done,value}=await reader.read();if(done)break;size+=value.length;if(size>2000){await reader.cancel();throw new SaveError(413,'진행 요청이 너무 큽니다.');}body+=decoder.decode(value,{stream:true});}body+=decoder.decode();}finally{reader.releaseLock();}
 let raw:{action?:string;period?:SimPeriod;id?:string;revision?:string};try{raw=JSON.parse(body);}catch{throw new SaveError(400,'진행 요청 형식을 확인하세요.');}
 if(!raw||typeof raw.action!=='string')throw new SaveError(400,'진행 명령을 확인하세요.');
 const sim=new SimulationStore(store,user.userId,slotNumber((await context.params).slot),user.isDeveloper);
 try{return json({simulation:raw.action==='start'?await sim.start(raw.period!):await sim.action(raw.action,raw.id||'',raw.revision||'')});}catch(e){if(e instanceof SaveError)throw e;throw new SaveError(422,e instanceof Error?e.message:'자동 진행 중 문제가 발생했습니다. 원본 저장은 보존되어 있습니다.');}
 });}
