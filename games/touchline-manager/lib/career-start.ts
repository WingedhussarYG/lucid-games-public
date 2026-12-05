
import { launchMode, acceptsSlotMode, assureSlotMode } from '@/lib/portable-mode';
import {thamesDatabase} from './thames-identity';
import type {Database,Game} from './game';
import type {CloudSlot} from './cloud-types';
import {HttpError,requestJson} from './http-json';
import {unpackGame} from './save-wire';
import {validateGame} from './saves';
import {modDatabase} from './mod-hooks';

export type CareerAccount={displayName:string;isDeveloper:boolean};
export type StartStage='account'|'database'|'career';
const headers={'X-Touchline-Save':'1','X-Touchline-Format':'columns'};
export type CareerStart={authRequired:true}|{
 authRequired:false;db:Database;slots:CloudSlot[];account:CareerAccount;
 loaded?:{game:Game;slot:CloudSlot};warning?:string;
};

/** Read-only startup: a failed recent slot must not lock the other careers out. */
export async function loadCareerStart(signal:AbortSignal,onStage:(stage:StartStage)=>void,requestedSlot=0,skipRecent=false):Promise<CareerStart>{
 onStage('account');
 let result:{slots:CloudSlot[];account:CareerAccount};
 try{result=await requestJson('/api/saves',{headers,signal},1,{timeoutMs:10_000});}
 catch(error){if(error instanceof HttpError&&error.status===401)return {authRequired:true};throw error;}
 if(!Array.isArray(result.slots)||!result.account)throw Error('저장 목록을 불러오지 못했습니다. 다시 시도하세요.');
 onStage('database');
 // Login works even if the larger football asset is slow or temporarily unavailable.
 const source=await requestJson<Database>('/data/football.json',{signal,cache:'default'},1,{timeoutMs:20_000});
 if(!Array.isArray(source.leagues)||!source.rosters||typeof source.rosters!=='object')throw Error('선수단 데이터를 불러오지 못했습니다.');
 const db=modDatabase(thamesDatabase(source));
 if(!Array.isArray(db.leagues)||!db.rosters||typeof db.rosters!=='object')throw Error('선수단 데이터를 불러오지 못했습니다.');
 const base={authRequired:false as const,db,...result};
const eligible=result.slots.filter(acceptsSlotMode);
 const latest=(requestedSlot?eligible.find(s=>s.slot===requestedSlot&&s.mode==='owner'):undefined)??[...eligible].sort((a,b)=>b.savedAt.localeCompare(a.savedAt))[0];
 if(!latest||skipRecent)return base;
 onStage('career');
 try{
  const loaded=await requestJson<{game:Game;slot:CloudSlot}>(`/api/saves/${latest.slot}`,{headers,signal},1,{timeoutMs:25_000});
  if(signal.aborted)throw new DOMException('The request was cancelled.','AbortError');
  return {...base,loaded:{game:validateGame(unpackGame(loaded.game)),slot:loaded.slot}};
 }catch(error){
  if(signal.aborted)throw error;
  if(error instanceof HttpError&&error.status===401)return {authRequired:true};
  return {...base,warning:'최근 커리어를 자동으로 불러오지 못했습니다. 보관함에서 다시 선택하세요.'};
 }
}
