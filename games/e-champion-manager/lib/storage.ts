import {env} from 'cloudflare:workers';
import {decodeCareer,discardCareer,encodeCareer,type CareerBucket} from './career-codec';
import type {GameState} from './types';
export function database(){const db=(env as unknown as {DB?:D1Database}).DB;if(!db)throw Error('저장 서버 연결을 사용할 수 없습니다.');return db;}
const bucket=()=>(env as unknown as {BUCKET?:CareerBucket}).BUCKET;
export type CareerRow={slot:number;name:string;state:string;revision:number;updated_at:string;mutation:string|null};
export async function careerRow(owner:string,slot:number){
 return database().prepare('SELECT slot,name,state,revision,updated_at,mutation FROM careers WHERE user_id=? AND slot=?').bind(owner,slot).first<CareerRow>();
}
export async function careerRows(owner:string){
 const {results}=await database().prepare('SELECT slot,name,state,revision,updated_at,mutation FROM careers WHERE user_id=? ORDER BY slot').bind(owner).all<CareerRow>();
 return results;
}
export async function readCareer(owner:string,slot:number,initial?:CareerRow){
 let row=initial??await careerRow(owner,slot);
 for(let attempt=0;row&&attempt<3;attempt++){
  const state=await decodeCareer(row.state,bucket());
  if(state)return {row,state};
  const current=await careerRow(owner,slot);
  if(current?.state===row.state)throw Error('Career object missing');
  row=current;
 }
 if(row)throw Error('Career changed during read');
 return null;
}
/** Only release the superseded version once D1 confirms which write won. */
export async function writeCareer(state:GameState,previous:string|undefined,commit:(value:string)=>Promise<boolean>){
 const storage=bucket(),value=await encodeCareer(state,storage);
 const committed=await commit(value);
 await discardCareer(committed?previous:value,storage);
 return committed;
}
